package manager

// Why an update did not install. Home Assistant answers update/install with its
// reason; a connector passes it on with the status and the progress, the manager
// itself hears it of a direct connection. Like everything from a home it is
// bounded and stripped, and what looks like a secret is taken out.

import (
	"context"
	"strings"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// reasonsSince is the first connector that passes the reason on.
const reasonsSince = "0.17.1"

// updateError is one update that was not installed.
type updateError struct {
	EntityID  string `json:"entity_id"`
	Title     string `json:"title"`
	Installed string `json:"installed,omitempty"` // the version it still has
	Reason    string `json:"reason,omitempty"`    // "" when none was given
	// NeedsAcceptance: its Marketplace warning was not accepted.
	NeedsAcceptance bool `json:"needs_acceptance,omitempty"`
}

func (e updateError) name() string {
	if e.Installed == "" {
		return e.Title
	}
	return e.Title + " (still " + e.Installed + ")"
}

// applyReport takes in what is told about the running installation. It tells
// whether a failure is new. Call with m.mu held.
func (l *live) applyReport(r *proto.InstallReport) (news bool) {
	if l.updating.IsZero() {
		return false
	}
	// None, or one about another installation, such as after the connector
	// restarted: nothing is known to be running.
	if r == nil || r.Run != l.updRun {
		l.updRunning = ""
		return false
	}
	l.updRunning = ""
	if _, asked := l.updFrom[r.Running]; asked {
		l.updRunning = r.Running
	}
	for _, f := range first(r.Failed, maxUpdates) {
		if _, asked := l.updFrom[f.EntityID]; !asked {
			continue
		}
		if _, known := l.updFailed[f.EntityID]; known {
			continue
		}
		if l.updFailed == nil {
			l.updFailed = map[string]ha.InstallFailure{}
		}
		f.Reason = strings.TrimSpace(shownLine(f.Reason, maxError))
		l.updFailed[f.EntityID] = f
		news = true
	}
	return news
}

// endRun forgets the running installation. Call with m.mu held.
func (l *live) endRun() {
	l.updating, l.updFrom, l.updChecks, l.updQuiet = time.Time{}, nil, 0, time.Time{}
	l.updRun, l.updRunning, l.updFailed = "", "", nil
	l.upd, l.updBackup, l.updHad = origin{}, false, nil
}

// runBegan is when the running installation was asked for. What it says is of
// that time: the home may change customer while the home is asked or while it
// installs. Call with m.mu held.
func (l *live) runBegan() time.Time {
	if l.upd.at.IsZero() {
		return l.updating
	}
	return l.upd.at
}

// failures are the updates of the running installation that are not in. Call
// with m.mu held.
func (l *live) failures() []updateError {
	var out []updateError
	for _, r := range l.run() {
		if r.Done {
			continue
		}
		f := l.updFailed[r.EntityID]
		out = append(out, updateError{EntityID: r.EntityID, Title: r.Title, Installed: l.updFrom[r.EntityID].Installed,
			Reason: f.Reason, NeedsAcceptance: f.NeedsAcceptance})
	}
	return out
}

// noReason says why there is none, and where to look.
func (l *live) noReason() string {
	if semverLess(l.connectorVersion, reasonsSince) {
		return "The connector on this home does not pass on why; " + reasonsSince + " does."
	}
	// Or it was never asked, such as after the connector restarted.
	return "No reason was given."
}

// sentenceEnd puts a full stop after s when it has no end of its own.
func sentenceEnd(s string) string {
	if s == "" || strings.ContainsRune(".!?", rune(s[len(s)-1])) || strings.HasSuffix(s, "…") {
		return s
	}
	return s + "."
}

// notUpdatedLines says what was not installed and why: a line for each update
// that has a reason, and one for those that have none.
func notUpdatedLines(list []updateError, noReason string) (lines []string) {
	var silent []string
	for _, e := range list {
		if e.Reason == "" {
			silent = append(silent, e.name())
			continue
		}
		lines = append(lines, "Not updated: "+e.name()+". Reason: "+sentenceEnd(e.Reason))
	}
	if len(silent) > 0 {
		lines = append(lines, "Not updated: "+strings.Join(silent, ", ")+". Check the home's logs. "+noReason)
	}
	return lines
}

// installDirect installs on a direct connection and keeps track of what fails.
func (m *Manager) installDirect(by origin, c *ha.Client, in Instance, run string, entityIDs []string, backup bool) {
	failures := 0
	err := c.Install(context.Background(), entityIDs, backup, func(running string, failed *ha.InstallFailure) {
		report := &proto.InstallReport{Run: run, Running: running}
		if failed != nil {
			failures++
			report.Failed = []ha.InstallFailure{*failed}
		}
		m.mu.Lock()
		news := false
		// Another installation may have begun meanwhile.
		if l := m.live[in.ID]; l != nil && l.updRun == run {
			news = l.applyReport(report)
		}
		m.mu.Unlock()
		if news {
			go m.refresh(in.ID)
		}
	})
	if err != nil && failures == 0 {
		m.addEvent(by.file(Event{Level: "error", Instance: in.Name, InstID: in.ID, Text: "Update failed: " + err.Error(), Kind: kindUpdateDone}))
	}
}
