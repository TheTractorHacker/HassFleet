package manager

// What HassFleet does on a home takes a while. While updates install, the home
// is read often so that the dashboard moves along, and how an update, restart,
// backup or copy ended is shown on the home for a few minutes.

import (
	"context"
	"errors"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// How often a home is read while something installs on it. Tests shorten them.
const (
	progressPoll = 5 * time.Second  // how often a running update is looked at
	progressFull = 20 * time.Second // and how often the whole status is read
)

const (
	updateQuiet  = 40 * time.Second // nothing in progress this long: what is missing failed
	updateWait   = 24 * time.Minute // no end in sight: stop waiting
	progressSlow = 10 * time.Minute // after this, three times less often
	followMax    = 30 * time.Minute // for updates HassFleet did not start
	outcomeFor   = 5 * time.Minute  // how long an outcome is shown
)

// outcome is how the last thing HassFleet did on a home ended.
type outcome struct {
	Kind   string    `json:"kind"` // update, restart, backup, copy
	OK     bool      `json:"ok"`
	At     time.Time `json:"at"`
	Text   string    `json:"text,omitempty"`
	Failed []string  `json:"failed,omitempty"` // update entities not installed
	// Of an update that did not finish: each one that is missing and why, and
	// what did install.
	Errors  []updateError `json:"errors,omitempty"`
	Updated []string      `json:"updated,omitempty"`
	// Why the ones without a reason have none.
	NoReason string `json:"no_reason,omitempty"`
	// What is to be said besides Errors, when those are not all that is wrong.
	Note string `json:"note,omitempty"`
	// Of an installation: when it was asked for, and whose the home was then.
	began time.Time
	group string
	name  string
}

// since is the start of the time that o tells about.
func (o *outcome) since() time.Time {
	if o.began.IsZero() {
		return o.At
	}
	return o.began
}

// runItem is one of the updates of a running installation.
type runItem struct {
	EntityID string `json:"entity_id"`
	Title    string `json:"title"`
	Latest   string `json:"latest,omitempty"`
	Done     bool   `json:"done,omitempty"`
	// Home Assistant answered it with an error.
	Failed          bool   `json:"failed,omitempty"`
	Reason          string `json:"reason,omitempty"`
	NeedsAcceptance bool   `json:"needs_acceptance,omitempty"`
}

// ended records how something ended. Call with m.mu held.
func (l *live) ended(kind string, ok bool, text string) {
	l.outcome = &outcome{Kind: kind, OK: ok, At: time.Now().UTC(), Text: oneLine(text, maxError)}
}

// copied records a copy that was made by itself. One follows the backup of an
// update, so it does not replace how an update or restart ended. Call with
// m.mu held.
func (l *live) copied(ok bool, text string) {
	if o := l.outcome; o != nil && time.Since(o.At) < outcomeFor && (o.Kind == "update" || o.Kind == "restart") {
		return
	}
	l.ended("copy", ok, text)
}

// finishUpdate ends a running update with what was and was not installed, as
// updateProgress tells it. Call with m.mu held.
func (l *live) finishUpdate(updated, notUpdated []string) {
	var text, failed []string
	var missing []updateError
	if len(notUpdated) > 0 {
		missing = l.failures()
		for _, e := range missing {
			failed = append(failed, e.EntityID)
		}
		if len(missing) > 0 {
			text = notUpdatedLines(missing, l.noReason())
		} else {
			text = []string{"Not updated: " + strings.Join(notUpdated, ", ") + "."}
		}
	}
	if len(updated) > 0 {
		text = append(text, "Updated: "+strings.Join(updated, ", ")+".")
	}
	l.ended("update", len(notUpdated) == 0, "")
	l.outcome.began, l.outcome.group, l.outcome.name = l.updBegan, l.updGroup, l.updName
	l.outcome.Text = oneLine(strings.Join(text, " "), maxEventText)
	l.outcome.Failed, l.outcome.Errors = failed, missing
	if missing != nil {
		l.outcome.Updated, l.outcome.NoReason = updated, l.noReason()
	}
	l.endRun()
}

// run lists the updates of the running installation and which of them are
// installed, judged like updateProgress does. Call with m.mu held.
func (l *live) run() []runItem {
	if l.updating.IsZero() {
		return nil
	}
	var out []runItem
	for id, from := range l.updFrom {
		r := runItem{EntityID: id, Title: from.Title, Latest: from.Latest}
		// Still at it, whatever a call for it was answered: Home Assistant
		// refuses a second one while the first installs.
		installing := false
		if st := l.status; st != nil && !st.NotRunning {
			n := slices.IndexFunc(st.Updates, func(u ha.Update) bool { return u.EntityID == id })
			if n >= 0 {
				r.Done = st.Updates[n].Installed != from.Installed
				installing = st.Updates[n].InProgress
			} else {
				_, failed := l.updFailed[id]
				r.Done = st.UpdatesOff == nil && !failed || slices.Contains(st.UpdatesOff, id)
			}
		}
		if f, ok := l.updFailed[id]; ok && !r.Done && !installing {
			r.Failed, r.Reason, r.NeedsAcceptance = true, f.Reason, f.NeedsAcceptance
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out
}

func anyInProgress(st *ha.Status) bool {
	return st != nil && slices.ContainsFunc(st.Updates, func(u ha.Update) bool { return u.InProgress })
}

// errNoProgress says that the connector is too old to tell only the progress.
var errNoProgress = errors.New("the connector cannot tell the progress by itself")

// applyProgress puts what a progress read says into a copy of st; st itself
// may be on its way to a browser. changed tells that something ended, which
// only a whole status can tell more about. next is nil when nothing moved.
func applyProgress(st *ha.Status, list []ha.UpdateState) (next *ha.Status, changed bool) {
	byID := map[string]ha.UpdateState{}
	for _, s := range list {
		byID[s.EntityID] = s
	}
	updates := slices.Clone(st.Updates)
	moved := false
	for i := range updates {
		u := &updates[i]
		s, ok := byID[u.EntityID]
		switch {
		case !ok:
		case !s.Pending || u.InProgress && !s.InProgress:
			changed = true
		case s.InProgress:
			same := u.InProgress && (u.Percent == nil && s.Percent == nil || u.Percent != nil && s.Percent != nil && *u.Percent == *s.Percent)
			if !same {
				u.InProgress, u.Percent, moved = true, s.Percent, true
			}
		}
	}
	if !moved {
		return nil, changed
	}
	out := *st
	out.Updates = updates
	return &out, changed
}

// readProgress reads how far the updates of one home are.
func (m *Manager) readProgress(in Instance) (changed bool, err error) {
	var list []ha.UpdateState
	var report *proto.InstallReport
	if in.Mode == "direct" {
		var c *ha.Client
		if c, err = m.directClient(in); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			list, err = c.Progress(ctx)
			cancel()
		}
	} else {
		var resp *proto.Response
		resp, err = m.call(in.ID, proto.Request{Op: proto.OpProgress}, 30*time.Second)
		if err == nil {
			report = resp.Install
		}
		if resp != nil && resp.Error == "operation not allowed" {
			return false, errNoProgress
		}
		if err == nil {
			list = resp.Progress
		}
	}
	if err != nil {
		return false, err
	}
	list = cleanProgress(list)
	m.mu.Lock()
	defer m.mu.Unlock()
	l := m.live[in.ID]
	if l == nil {
		return false, nil
	}
	// A new failure is something that ended: the whole status is read for it.
	news := in.Mode != "direct" && l.applyReport(report)
	if l.status == nil || l.notRunning {
		return news, nil
	}
	next, changed := applyProgress(l.status, list)
	if next != nil {
		l.status = next
	}
	return changed || news, nil
}

// follow reads a home often while something installs on it. There is one at a
// time for a home, marked by live.following, and it ends by itself.
func (m *Manager) follow(id string) {
	start := time.Now()
	full := start // when the whole status was last read
	short := true // the connector can tell the progress by itself
	ended := false
	for {
		every := m.progressPoll
		if time.Since(start) > progressSlow {
			every *= 3
		}
		time.Sleep(every)
		var in Instance
		var found bool
		m.store.View(func(d *Data) {
			if p := d.instance(id); p != nil {
				in, found = *p, true
			}
		})
		m.mu.Lock()
		l := m.live[id]
		if l == nil {
			m.mu.Unlock()
			return
		}
		ran := l.updating
		if over := time.Since(start) > m.followMax; !found || ran.IsZero() && (over || !anyInProgress(l.status)) {
			l.following, l.followedOut = false, over
			m.mu.Unlock()
			return
		}
		late := !ran.IsZero() && time.Since(ran) > updateWait
		var known []updateError // what did say why
		var gaveUp outcome
		if late {
			for _, e := range l.failures() {
				if e.Reason != "" {
					known = append(known, e)
				}
			}
			text := "No word on the update after " + shortDuration(updateWait) + "; check the home."
			l.ended("update", false, strings.Join(append(notUpdatedLines(known, ""), text), " "))
			l.outcome.Errors = known
			l.outcome.began, l.outcome.group, l.outcome.name = l.updBegan, l.updGroup, l.updName
			gaveUp = *l.outcome
			for _, e := range known {
				l.outcome.Failed = append(l.outcome.Failed, e.EntityID)
			}
			if known != nil {
				l.outcome.Note = text
			}
			l.endRun()
		}
		m.mu.Unlock()
		if late {
			for _, e := range failureEvents(in, gaveUp, "") {
				m.addEvent(e)
			}
			m.addEvent(Event{Level: "warning", Instance: in.Name, InstID: id, Text: "No word on the update after " + shortDuration(updateWait) + "; check the home", Kind: kindUpdateDone})
			continue
		}
		changed := false
		if short {
			var err error
			changed, err = m.readProgress(in)
			short = !errors.Is(err, errNoProgress)
		}
		// An older connector can only be asked for everything, so that is
		// done less often once the update takes long.
		whole := m.progressFull
		if !short && time.Since(start) > progressSlow/2 {
			whole *= 3
		}
		// Right away when something has just ended; while it stays that way,
		// such as while Home Assistant starts, not at every look.
		if since := time.Since(full); since >= whole || changed && (!ended || since >= 2*m.progressPoll) {
			m.refresh(id)
			full = time.Now()
		}
		ended = changed
	}
}
