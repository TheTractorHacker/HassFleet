package manager

// What comes from a connector or a Home Assistant is up to the other end. It
// is cut to size and stripped of control characters before HassFleet keeps,
// shows, logs or sends it. The limits are far above what a real Home
// Assistant says. Names that people type lose their control characters too: a
// newline would add a line of its own to a notification.

import (
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
)

const (
	maxEventText = 2000 // bytes
	maxError     = 1000 // of a refusal by a connector
	maxURL       = 2000

	maxUpdates     = 1000
	maxUpdatesOff  = 5000
	maxRepairs     = 200 // and failed integrations
	maxRepairLogs  = 5
	maxBackups     = 20
	maxWarnings    = 10
	maxDevices     = 100 // as ha sends at most, per list
	maxRecentLogs  = 3
	maxLogs        = 500
	maxServices    = 500
	maxEntityID    = 255
	maxLogMessage  = 4000 // and traceback, and repair description
	maxBackupRefID = 128  // more than a valid one, so a longer one stays invalid
)

// breaksLine tells whether r is a control character or ends a line.
func breaksLine(r rune) bool {
	return unicode.IsControl(r) || r == '\u2028' || r == '\u2029'
}

// plain replaces what would break a line by a space.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if breaksLine(r) {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(s, "\uFFFD"))
}

// oneLine is s as one line of at most n bytes.
func oneLine(s string, n int) string {
	if len(s) > n {
		s = s[:runeStart(s, n+utf8.UTFMax)] // no need to read all of a huge one
	}
	return cut(plain(s), n)
}

// textBlock is oneLine for text that has lines of its own, such as a log
// message: newlines and tabs stay.
func textBlock(s string, n int) string {
	if len(s) > n {
		s = s[:runeStart(s, n+utf8.UTFMax)]
	}
	return cut(strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && breaksLine(r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, "\uFFFD")), n)
}

// runeStart is the last place at or before i where s can be cut.
func runeStart(s string, i int) int {
	if i >= len(s) {
		return len(s)
	}
	for i > 0 && !utf8.RuneStart(s[i]) {
		i--
	}
	return i
}

// cut shortens s to at most n bytes.
func cut(s string, n int) string {
	const more = "…"
	if len(s) <= n {
		return s
	}
	return s[:runeStart(s, n-len(more))] + more
}

// cleanURL drops an address that is too long or odd: a shortened one would
// lead elsewhere. A user name and password in it go: they are a secret, and
// can disguise where it leads.
func cleanURL(s string) string {
	if len(s) > maxURL || strings.IndexFunc(s, breaksLine) >= 0 {
		return ""
	}
	if strings.Contains(s, "@") {
		if u, err := url.Parse(s); err == nil && u.User != nil {
			u.User = nil
			return u.String()
		}
	}
	return s
}

// shownLine is oneLine, and shownBlock textBlock, for text that may quote a
// secret, such as an error message.
func shownLine(s string, n int) string  { return oneLine(redactHead(s, n), n) }
func shownBlock(s string, n int) string { return textBlock(redactHead(s, n), n) }

// first is the start of a list, at most n long. A nil list stays nil. A copy,
// so that what was cut off is not kept in memory.
func first[T any](list []T, n int) []T {
	if len(list) > n {
		return slices.Clone(list[:n])
	}
	return list
}

// cleanStatus bounds every string and list of a status that was just read.
func cleanStatus(st *ha.Status) {
	if st == nil {
		return
	}
	for _, s := range []*string{&st.Version, &st.LocationName, &st.InstallType, &st.Machine, &st.TimeZone, &st.OSVersion, &st.SupervisorVersion, &st.User} {
		*s = oneLine(*s, 200)
	}
	for _, s := range []*string{&st.ExternalURL, &st.InternalURL, &st.RemoteURL, &st.LocalURL} {
		*s = cleanURL(*s)
	}
	st.Updates = first(st.Updates, maxUpdates)
	for i := range st.Updates {
		u := &st.Updates[i]
		u.EntityID, u.Title, u.Kind = oneLine(u.EntityID, maxEntityID), oneLine(u.Title, 300), oneLine(u.Kind, 20)
		u.Installed, u.Latest, u.DeviceName = oneLine(u.Installed, 200), oneLine(u.Latest, 200), oneLine(u.DeviceName, 200)
		u.ReleaseURL, u.DeviceURL = cleanURL(u.ReleaseURL), cleanURL(u.DeviceURL)
		u.Percent = cleanPercent(u.InProgress, u.Percent)
	}
	st.UpdatesOff = first(st.UpdatesOff, maxUpdatesOff)
	for i := range st.UpdatesOff {
		st.UpdatesOff[i] = oneLine(st.UpdatesOff[i], maxEntityID)
	}
	st.Issues = first(st.Issues, maxRepairs)
	for i := range st.Issues {
		is := &st.Issues[i]
		is.Domain, is.IssueID = oneLine(is.Domain, 100), oneLine(is.IssueID, 300)
		is.Title, is.Severity = shownLine(is.Title, 500), oneLine(is.Severity, 20)
		is.Description, is.LearnMoreURL = shownBlock(is.Description, maxLogMessage), cleanURL(is.LearnMoreURL)
		is.Logs = cleanLogs(is.Logs, maxRepairLogs)
	}
	st.FailedEntries = first(st.FailedEntries, maxRepairs)
	for i := range st.FailedEntries {
		e := &st.FailedEntries[i]
		e.EntryID, e.Domain, e.State = oneLine(e.EntryID, 100), oneLine(e.Domain, 100), oneLine(e.State, 50)
		e.Title, e.Reason = shownLine(e.Title, 300), shownLine(e.Reason, 1000)
		e.Logs = cleanLogs(e.Logs, maxRepairLogs)
	}
	st.Backup.Backups = first(st.Backup.Backups, maxBackups)
	for i := range st.Backup.Backups {
		cleanBackup(&st.Backup.Backups[i])
	}
	st.Backup.LastFailed = shownLine(st.Backup.LastFailed, 500)
	st.Warnings = first(st.Warnings, maxWarnings)
	for i := range st.Warnings {
		st.Warnings[i] = shownLine(st.Warnings[i], maxError)
	}
	if h := st.Host; h != nil {
		h.Hostname, h.OS = oneLine(h.Hostname, 200), oneLine(h.OS, 200)
	}
	if h := st.Health; h != nil {
		h.Unavailable, h.LowBattery = first(h.Unavailable, maxDevices), first(h.LowBattery, maxDevices)
		for i := range h.Unavailable {
			d := &h.Unavailable[i]
			d.Name, d.Integration = oneLine(d.Name, 200), oneLine(d.Integration, 200)
		}
		for i := range h.LowBattery {
			b := &h.LowBattery[i]
			b.Name, b.Integration = oneLine(b.Name, 200), oneLine(b.Integration, 200)
		}
	}
	if st.Log != nil {
		st.Log.Recent = cleanLogs(st.Log.Recent, maxRecentLogs)
	}
}

// cleanPercent keeps how far an installation is only while one runs and when
// it can be true.
func cleanPercent(running bool, p *int) *int {
	if !running || p == nil || *p < 0 || *p > 100 {
		return nil
	}
	return p
}

// cleanProgress bounds what a progress read says.
func cleanProgress(list []ha.UpdateState) []ha.UpdateState {
	list = first(list, maxUpdates+maxUpdatesOff)
	for i := range list {
		u := &list[i]
		u.EntityID = oneLine(u.EntityID, maxEntityID)
		u.Percent = cleanPercent(u.InProgress, u.Percent)
	}
	return list
}

// cleanLogs bounds log entries. A traceback keeps its end, which says what
// went wrong.
func cleanLogs(list []ha.LogEntry, n int) []ha.LogEntry {
	list = first(list, n)
	for i := range list {
		e := &list[i]
		e.Level, e.Logger, e.Source = oneLine(e.Level, 20), oneLine(e.Logger, 300), oneLine(e.Source, 500)
		e.Message = shownBlock(e.Message, maxLogMessage)
		x := e.Exception
		if len(x) > maxLogMessage+4096 {
			x = x[runeStart(x, len(x)-maxLogMessage-4096):]
		}
		// Hidden before the cut, which could take the name off a value.
		if x = redact(x); len(x) > maxLogMessage {
			x = "…" + x[runeStart(x, len(x)-maxLogMessage+8):]
		}
		e.Exception = textBlock(x, maxLogMessage)
	}
	return list
}

func cleanBackup(b *ha.BackupEntry) {
	if b == nil {
		return
	}
	b.ID, b.Agent, b.Name = oneLine(b.ID, maxBackupRefID), oneLine(b.Agent, 130), oneLine(b.Name, 300)
}

// cleanServices keeps the names that are notify services.
func cleanServices(list []string) []string {
	out := []string{}
	for _, s := range list {
		if len(out) < maxServices && ha.NotifyServicePattern.MatchString(s) {
			out = append(out, s)
		}
	}
	return out
}

// cleanEvent bounds what an event says, which often quotes an instance.
func cleanEvent(e *Event) {
	e.Text, e.Instance, e.User = shownLine(e.Text, maxEventText), oneLine(e.Instance, 200), oneLine(e.User, 100)
}

// cleanName is a name that someone typed for an instance or a group.
func cleanName(s string) string { return strings.TrimSpace(plain(s)) }
