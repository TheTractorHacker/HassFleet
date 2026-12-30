package manager

// Restarting Home Assistant (also in safe mode) and rebooting the machine,
// on one instance or on several one after another, and waiting until each
// is back.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// How long a restart may take before HassFleet calls it failed, and how
// often it looks in the meantime. Variables so tests can shorten them.
var (
	restartWait    = map[string]time.Duration{ha.RestartCore: 5 * time.Minute, ha.RestartSafeMode: 5 * time.Minute, ha.RestartHost: 10 * time.Minute}
	restartPoll    = 3 * time.Second
	restartMinDown = 90 * time.Second // back without being seen down: done after this long
	// How long restarting one by one waits for the backup or restore of the
	// instance whose turn it is.
	restartBackupWait = 30 * time.Minute
)

var restartWhat = map[string]string{
	ha.RestartCore:     "Restart Home Assistant",
	ha.RestartSafeMode: "Restart Home Assistant in safe mode",
	ha.RestartHost:     "Reboot the machine",
}

var restartDone = map[string]string{
	ha.RestartCore:     "Home Assistant restarted",
	ha.RestartSafeMode: "Home Assistant restarted in safe mode",
	ha.RestartHost:     "Machine rebooted",
}

var restartAsked = map[string]string{
	ha.RestartCore:     "restarting Home Assistant",
	ha.RestartSafeMode: "restarting Home Assistant in safe mode",
	ha.RestartHost:     "rebooting the machine",
}

// restartView is what the web page shows while a restart runs or waits.
type restartView struct {
	Kind   string    `json:"kind"`
	Since  time.Time `json:"since"`
	Queued bool      `json:"queued,omitempty"`
}

// canRestart says why an instance cannot do this kind of restart now, or "".
// Call with m.mu held.
func canRestart(in Instance, l *live, kind string) string {
	if !ha.ValidRestart(kind) {
		return "unknown kind of restart"
	}
	online := l.sess != nil
	if in.Mode == "direct" {
		online = !l.lastOK.IsZero() && l.lastError == ""
	}
	switch {
	case !online || l.status == nil:
		return in.Name + " is offline"
	case l.denies(proto.DeniedRestart):
		return ownerDenies(in, "restarting")
	case !l.restartAt.IsZero() || l.restartQueued:
		return in.Name + " is already restarting"
	case !l.updating.IsZero() || l.installing > 0:
		return in.Name + " is updating; it restarts by itself when needed"
	case l.backingUp():
		return in.Name + " is busy with a backup or restore"
	case kind == ha.RestartHost && l.status.InstallType != "Home Assistant OS" && l.status.InstallType != "Supervised":
		return in.Name + " runs " + orNone(l.status.InstallType) + "; only Home Assistant OS and Supervised can reboot the machine from Home Assistant"
	}
	return ""
}

// startRestart asks the instance to restart and marks it as restarting. by is
// what was asked.
func (m *Manager) startRestart(by origin, in Instance, kind string) error {
	in = by.named(in)
	m.mu.Lock()
	l := m.getLive(in.ID)
	l.restartQueued = false
	if why := canRestart(in, l, kind); why != "" {
		l.restartKind = ""
		m.mu.Unlock()
		return errors.New(why)
	}
	l.restartKind, l.restartAt, l.restartSawDown, l.restartBy = kind, time.Now().UTC(), false, by
	m.mu.Unlock()
	var err error
	if in.Mode == "direct" {
		var c *ha.Client
		if c, err = m.directClient(in); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			err = c.Restart(ctx, kind)
			cancel()
		}
	} else {
		var resp *proto.Response
		resp, err = m.call(in.ID, proto.Request{Op: proto.OpRestart, Restart: kind}, 100*time.Second)
		if resp != nil && resp.Error == "operation not allowed" {
			err = errors.New("update the HassFleet Connector on " + in.Name + " to 0.8.0 to restart it from here")
		}
	}
	if err != nil {
		m.mu.Lock()
		l.restartKind, l.restartAt, l.restartBy = "", time.Time{}, origin{}
		m.mu.Unlock()
	}
	return err
}

// waitRestart waits until a restarted instance is running again, and records
// how it went. It reports whether the instance came back.
func (m *Manager) waitRestart(in Instance, kind string) bool {
	m.mu.Lock()
	start, by := m.getLive(in.ID).restartAt, m.getLive(in.ID).restartBy
	m.mu.Unlock()
	deadline := start.Add(restartWait[kind])
	for {
		time.Sleep(restartPoll)
		m.refresh(in.ID)
		m.mu.Lock()
		l := m.getLive(in.ID)
		down := l.lastError != "" || (in.Mode != "direct" && l.sess == nil)
		starting := !down && l.notRunning // answers, but not running yet
		if down || starting {
			l.restartSawDown = true
		}
		back := !down && !starting && l.lastOK.After(start) && (l.restartSawDown || time.Since(start) >= restartMinDown)
		late := time.Now().After(deadline)
		if back || late {
			l.restartKind, l.restartAt, l.restartBy = "", time.Time{}, origin{}
			text := restartDone[kind] + "."
			if !back {
				text = "Still not back after " + shortDuration(time.Since(start)) + "."
			}
			l.ended(by, "restart", back, text)
		}
		m.mu.Unlock()
		switch {
		case back:
			m.addEvent(by.file(Event{Level: "info", Instance: in.Name, InstID: in.ID,
				Text: fmt.Sprintf("%s, back after %s", restartDone[kind], shortDuration(time.Since(start)))}))
			return true
		case late:
			text := "Still not back %s after %s. Check it on the spot."
			if starting {
				text = "Answers, but still not running %s after %s. Check it."
			}
			m.addEvent(by.file(Event{Level: "error", Instance: in.Name, InstID: in.ID, Kind: kindOffline,
				Text: fmt.Sprintf(text, shortDuration(time.Since(start)), restartAsked[kind])}))
			return false
		}
	}
}

// shortDuration says how long a restart took: "40 seconds", "3 minutes".
func shortDuration(d time.Duration) string {
	if d < 90*time.Second {
		return fmt.Sprintf("%d seconds", int(d.Round(time.Second).Seconds()))
	}
	return fmt.Sprintf("%d minutes", int(d.Round(time.Minute).Minutes()))
}

func lower(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]+'a'-'A') + s[1:]
}

func (m *Manager) apiRestart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind string `json:"kind"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	in, by, _, ok := m.needAsked(w, r, lvlUpdate)
	if !ok {
		return
	}
	if err := m.startRestart(by, in, req.Kind); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	m.auditAsOf(r, "info", in, by, restartWhat[req.Kind])
	go m.waitRestart(in, req.Kind)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// apiRestartMany restarts several instances one after another: the next
// one starts when the one before is back, and a failure stops the rest. One
// that stays busy with a backup is left out.
func (m *Manager) apiRestartMany(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind string   `json:"kind"`
		IDs  []string `json:"ids"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(req.IDs) == 0 || len(req.IDs) > 200 {
		writeErr(w, http.StatusBadRequest, "choose the homes to restart")
		return
	}
	var list []asking
	seen := map[string]bool{}
	for _, id := range req.IDs {
		in, by, level := m.askedBy(currentUser(r).ID, id)
		if level < lvlUpdate {
			writeErr(w, http.StatusForbidden, "you may not restart one of these homes")
			return
		}
		if !seen[id] {
			seen[id] = true
			list = append(list, asking{in, by})
		}
	}
	m.mu.Lock()
	for _, q := range list {
		if why := canRestart(q.in, m.getLive(q.in.ID), req.Kind); why != "" {
			m.mu.Unlock()
			writeErr(w, http.StatusBadRequest, why)
			return
		}
	}
	for _, q := range list {
		m.getLive(q.in.ID).restartQueued, m.getLive(q.in.ID).restartKind = true, req.Kind
	}
	m.mu.Unlock()
	for _, q := range list {
		m.auditAsOf(r, "info", q.in, q.by, restartWhat[req.Kind]+" (one by one with other homes)")
	}
	go m.restartOneByOne(list, req.Kind, currentUser(r).ID)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Manager) restartOneByOne(list []asking, kind, userID string) {
	for n, q := range list {
		in, by := q.in, q.by
		if !m.waitBackup(in) {
			m.mu.Lock()
			l := m.getLive(in.ID)
			l.restartQueued, l.restartKind = false, ""
			m.mu.Unlock()
			m.addEvent(by.file(Event{Level: "warning", Instance: in.Name, InstID: in.ID,
				Text: "Not restarted: " + in.Name + " is still busy with a backup or restore"}))
			continue
		}
		cur, ok := m.stillMay(userID, in.ID, lvlUpdate)
		if !ok {
			m.mu.Lock()
			l := m.getLive(in.ID)
			l.restartQueued, l.restartKind = false, ""
			m.mu.Unlock()
			m.addEvent(by.file(Event{Level: "warning", Instance: in.Name, InstID: in.ID,
				Text: "Not restarted: " + in.Name + " was removed, or the right to restart it was"}))
			continue
		}
		in = by.named(cur)
		err := m.startRestart(by, in, kind)
		if err == nil && m.waitRestart(in, kind) {
			continue
		}
		if err != nil {
			m.addEvent(by.file(Event{Level: "error", Instance: in.Name, InstID: in.ID, Text: "Could not " + lower(restartWhat[kind]) + ": " + err.Error()}))
		}
		m.mu.Lock()
		if err != nil {
			m.getLive(in.ID).ended(by, "restart", false, "Could not "+lower(restartWhat[kind])+". Activity says why.")
		}
		var rest []string
		var left []Instance
		for _, o := range list[n+1:] {
			l := m.getLive(o.in.ID)
			l.restartQueued, l.restartKind = false, ""
			left = append(left, o.in)
		}
		m.mu.Unlock()
		for _, o := range left {
			rest = append(rest, m.labelOf(o))
		}
		if len(rest) > 0 {
			m.addEvent(Event{Level: "warning", Text: "Stopped restarting one by one after " + m.labelOf(in) + ". Not restarted: " + joinNames(rest)})
		}
		return
	}
}

// waitBackup waits while an instance is busy with a backup or restore, such
// as the scheduled one of Home Assistant. It reports false when that takes
// too long. The status is read anew first: it may be done since the last poll.
func (m *Manager) waitBackup(in Instance) bool {
	deadline := time.Now().Add(restartBackupWait)
	for first := true; ; first = false {
		m.mu.Lock()
		// What an offline instance last said about a backup says nothing now.
		l := m.getLive(in.ID)
		busy := l.backingUp() && l.isOnline(in.Mode)
		m.mu.Unlock()
		if !busy {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		if !first {
			time.Sleep(restartPoll)
		}
		m.refresh(in.ID)
	}
}

func joinNames(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}
