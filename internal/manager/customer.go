package manager

// Customer accounts.
//
// A customer is a Group: the people of one, with the role "customer", see the
// homes that are in it now and nothing else. What they may call and what they
// are told are both lists of what is allowed, so a new route or a new field is
// closed to them until it is added here. Staff names, network addresses and
// the state of keys and tokens never go to them.

import (
	"errors"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
)

const roleCustomer = "customer"

// itTeam is what a customer is told instead of the name of someone of the
// staff.
const itTeam = "IT team"

// customerRoutes is all that a signed-in customer may call, of the routes that
// need a sign-in. See guard.
var customerRoutes = map[string]bool{
	"GET /api/security":                true,
	"POST /api/security/recovery":      true,
	"POST /api/security/logout-others": true,
	"POST /api/security/logout-all":    true,
	"POST /api/passkeys/begin":         true,
	"POST /api/passkeys/finish":        true,
	"DELETE /api/passkeys/{id}":        true,
	"POST /api/password":               true,
	"POST /api/sso/link":               true,
	"DELETE /api/sso/link":             true,

	"GET /api/groups":                  true, // their own only
	"GET /api/events":                  true,
	"GET /api/instances":               true,
	"GET /api/instances/{id}":          true,
	"GET /api/instances/{id}/history":  true,
	"POST /api/instances/{id}/open":    true, // when the customer may open
	"POST /api/instances/{id}/install": true, // these need update
	"POST /api/instances/{id}/skip":    true,
	"POST /api/marketplace/accept":     true, // needs update
	"POST /api/instances/{id}/refresh": true,
	"POST /api/instances/{id}/backup":  true,
	"POST /api/backup":                 true,
}

// customerGrant is the customer a customer account belongs to and its level
// there: view or update. An account that holds anything but that one right has
// none at all.
func (u *User) customerGrant() (id string, level int) {
	if u == nil || u.Role != roleCustomer || len(u.Access) != 1 {
		return "", lvlNone
	}
	g := u.Access[0]
	lv := parseLevel(g.Level)
	if g.Group == "" || g.Instance != "" || g.All || lv == lvlNone {
		return "", lvlNone
	}
	return g.Group, min(lv, lvlUpdate)
}

// customerAccess is the one right of a customer account.
func (d *Data) customerAccess(req *accessReq) ([]Grant, error) {
	if len(req.Access) > 0 {
		return nil, errors.New("a customer account has no rights besides those on its own customer")
	}
	if req.Customer == "" || d.group(req.Customer) == nil {
		return nil, errors.New("choose the customer")
	}
	switch req.Level {
	case "":
		return []Grant{{Group: req.Customer, Level: levelName[lvlView]}}, nil
	case levelName[lvlView], levelName[lvlUpdate]:
		return []Grant{{Group: req.Customer, Level: req.Level}}, nil
	}
	return nil, errors.New("a customer account can view, or view and update")
}

// mayOpenBy tells whether u is someone who may open in through HassFleet:
// staff who manage it, and the customer's own people when that is allowed for
// the customer. Whether it can be opened now is another matter, see
// openBlocker.
func (d *Data) mayOpenBy(u *User, in *Instance) bool {
	if u == nil || in == nil {
		return false
	}
	if u.Role == roleCustomer {
		g := d.group(in.Group)
		return g != nil && g.AllowOpen && d.level(u, in) >= lvlView
	}
	return d.level(u, in) >= lvlManage
}

// moveTo puts in with another customer, or with none (""). A connection key
// that was not used yet does not follow it out of a customer, and the time
// with that customer is noted in Former.
func (in *Instance) moveTo(group string, now time.Time) {
	if in.Group != "" {
		in.CodeHash, in.CodeBy, in.CodeExpires = "", "", time.Time{}
		if in.Group != group {
			f := Former{Group: in.Group, Name: in.Name, Until: now}
			if from, ok := in.ownSince(); ok && !from.IsZero() {
				f.From = &from
			}
			in.Former = append(slices.Clone(in.Former), f)
		}
	}
	in.Group, in.GroupSince = group, nil
	if group != "" {
		in.GroupSince = &now
	}
}

// endOpen closes what people have open of instances that were moved, and the
// tickets for them that were not used yet.
func (m *Manager) endOpen(ids []string) {
	if len(ids) == 0 {
		return
	}
	o := m.opener
	o.mu.Lock()
	for k, t := range o.tickets {
		if slices.Contains(ids, t.inst) {
			delete(o.tickets, k)
		}
	}
	o.mu.Unlock()
	m.closeOpen(func(s *openSession) bool { return slices.Contains(ids, s.inst) })
}

// ---- what a customer is told ----------------------------------------------------

// addresses finds web addresses, IPv4 addresses and what may be IPv6 ones.
var addresses = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^\s"'<>()\]]+` +
	`|[0-9A-Fa-f]*(?::[0-9A-Fa-f]*){2,}(?:\.[0-9]{1,3}){0,3}(?:%[0-9A-Za-z]+)?` +
	`|(?:[0-9]{1,3}\.){3}[0-9]{1,3}(?::[0-9]+)?`)

// noAddresses takes network addresses, and secrets, out of text that others
// wrote, such as the title of an integration or an error from Home Assistant.
func noAddresses(s string) string {
	// What redact hid counts as part of the address around it, so that all
	// of that address goes.
	const mark = "\ue000"
	s = strings.ReplaceAll(redact(s), redacted, mark)
	s = addresses.ReplaceAllStringFunc(s, func(a string) string {
		if strings.Contains(a, "://") || strings.Count(a, ":") < 2 {
			return "…"
		}
		// Colons alone do not make an address: a time of day has them too.
		bare := a
		if !strings.HasSuffix(bare, "::") {
			bare = strings.TrimSuffix(bare, ":")
		}
		if _, err := netip.ParseAddr(bare); err == nil {
			return "…"
		}
		// The end of a label may have come along, as in host:fe80::1 and
		// IPv6:2001:db8::1: what is before the first colon stays.
		if label, rest, ok := strings.Cut(bare, ":"); ok {
			if _, err := netip.ParseAddr(rest); err == nil {
				return label + ":…"
			}
		}
		return a
	})
	return strings.ReplaceAll(s, mark, redacted)
}

// publicLink keeps a link to a public web site, such as release notes. One to
// an address or a name of a local network is dropped.
func publicLink(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if _, err := netip.ParseAddr(host); err == nil || !strings.Contains(host, ".") {
		return ""
	}
	for _, local := range []string{".local", ".lan", ".internal", ".home.arpa", ".localhost"} {
		if strings.HasSuffix(host, local) {
			return ""
		}
	}
	return s
}

// customerStatus is the part of a status a customer sees. It is made anew: the
// addresses, the log and its lines, and who the token belongs to stay behind.
func customerStatus(s *ha.Status) *ha.Status {
	if s == nil {
		return nil
	}
	out := &ha.Status{
		Version: s.Version, LocationName: noAddresses(s.LocationName), InstallType: s.InstallType, Machine: s.Machine,
		MarketplaceAccepted: s.MarketplaceAccepted,
		TimeZone:            s.TimeZone, OSVersion: s.OSVersion, SupervisorVersion: s.SupervisorVersion,
		Integrations: s.Integrations, Entities: s.Entities, CheckedAt: s.CheckedAt, NotRunning: s.NotRunning,
		Updates: slices.Clone(s.Updates), UpdatesOff: s.UpdatesOff, Issues: slices.Clone(s.Issues),
		FailedEntries: slices.Clone(s.FailedEntries), Backup: s.Backup,
	}
	for i := range out.Updates {
		u := &out.Updates[i]
		u.Title, u.DeviceName = noAddresses(u.Title), noAddresses(u.DeviceName)
		u.ReleaseURL, u.DeviceURL = publicLink(u.ReleaseURL), ""
	}
	for i := range out.Issues {
		is := &out.Issues[i]
		is.IssueID, is.Title, is.Description = noAddresses(is.IssueID), noAddresses(is.Title), noAddresses(is.Description)
		is.LearnMoreURL, is.Logs = publicLink(is.LearnMoreURL), nil
	}
	for i := range out.FailedEntries {
		e := &out.FailedEntries[i]
		e.Title, e.Reason, e.Logs = noAddresses(e.Title), noAddresses(e.Reason), nil
	}
	out.Backup.LastFailed = noAddresses(out.Backup.LastFailed)
	out.Backup.Backups = slices.Clone(out.Backup.Backups)
	for i := range out.Backup.Backups {
		out.Backup.Backups[i].Name = noAddresses(out.Backup.Backups[i].Name)
	}
	if h := s.Host; h != nil {
		out.Host = &ha.HostInfo{OS: h.OS, DiskTotal: h.DiskTotal, DiskUsed: h.DiskUsed}
	}
	if h := s.Health; h != nil {
		c := ha.Health{Stats: h.Stats, Unavailable: slices.Clone(h.Unavailable), LowBattery: slices.Clone(h.LowBattery)}
		for i := range c.Unavailable {
			c.Unavailable[i].Name = noAddresses(c.Unavailable[i].Name)
		}
		for i := range c.LowBattery {
			c.LowBattery[i].Name = noAddresses(c.LowBattery[i].Name)
		}
		out.Health = &c
	}
	return out
}

// redactView takes out of an instance's view what a customer is not told. in
// says since when it is theirs.
func redactView(v *instanceView, in Instance) {
	v.URL, v.OpenURL, v.Remote, v.Hostname, v.ConnectorVersion, v.Open = "", "", "", "", "", nil
	v.Revoked = false // the state of its key is for staff
	if v.LastError != "" {
		v.LastError = "HassFleet cannot reach it"
	}
	v.Status = customerStatus(v.Status)
	// Why a backup from before failed is theirs not to read either.
	if from, ok := in.ownSince(); !ok || !from.IsZero() && v.failFrom.Before(from) {
		forgetFailedBackup(v)
	}
	// A running update that began before the home was theirs keeps its errors.
	if from, ok := in.ownSince(); !ok || !from.IsZero() && v.runAt.Before(from) {
		forgetReasons(v.Run)
	}
	for i := range v.Run {
		v.Run[i].Title, v.Run[i].Reason = noAddresses(v.Run[i].Title), noAddresses(v.Run[i].Reason)
	}
	if o := v.Outcome; o != nil {
		// Like a copy: not what happened while it was someone else's.
		if from, ok := in.ownSince(); !ok || !from.IsZero() && o.since().Before(from) {
			v.Outcome = nil
		} else {
			// Their Activity leaves the reason out, so it is not sent there.
			o.Text = strings.ReplaceAll(noAddresses(o.Text), "Activity says why.", "Your IT team can see why.")
			// Copies: these are still the lists of the home itself.
			o.Errors, o.Updated = slices.Clone(o.Errors), slices.Clone(o.Updated)
			for i := range o.Errors {
				o.Errors[i].Title, o.Errors[i].Reason = noAddresses(o.Errors[i].Title), noAddresses(o.Errors[i].Reason)
			}
			for i := range o.Updated {
				o.Updated[i] = noAddresses(o.Updated[i])
			}
		}
	}
	copies := []Copy{}
	for _, c := range v.Copies {
		// A copy from before holds what was there then, of someone else.
		if from, ok := in.ownSince(); !ok || (!from.IsZero() && (c.Date.Before(from) || c.CopiedAt.Before(from))) {
			continue
		}
		c.Name, c.SHA256 = noAddresses(c.Name), ""
		if c.Problem != "" {
			c.Problem = "damaged"
		}
		copies = append(copies, c)
	}
	v.Copies = copies
}

// forgetFailedBackup takes why the last backup failed out of a view.
func forgetFailedBackup(v *instanceView) {
	if v.Status == nil || v.Status.Backup.LastFailed == "" {
		return
	}
	st := *v.Status // the home's own is shared
	st.Backup.LastFailed = ""
	v.Status = &st
}

// ownSince is from when what is known of in belongs to its customer. The zero
// time means all of it: it has been with them from the start. ok is false when
// it is not known, or there is no customer.
func (in Instance) ownSince() (from time.Time, ok bool) {
	switch {
	case in.Group == "" || in.GroupSince == nil:
		return time.Time{}, false
	case !in.GroupSince.After(in.Created):
		return time.Time{}, true
	}
	return *in.GroupSince, true
}

// customerHistory drops the hours and days that began before in was the
// customer's.
func customerHistory(s series, in Instance) series {
	from, ok := in.ownSince()
	switch {
	case !ok:
		return series{}
	case from.IsZero():
		return s
	}
	// A bucket holds what happened after its start, so one that started
	// before holds a part of the time before.
	if from.Nanosecond() > 0 {
		from = from.Truncate(time.Second).Add(time.Second)
	}
	return series{Hours: since(s.Hours, from), Days: since(s.Days, from)}
}

// customerLines are the lines of the activity log a customer reads, by how
// they begin; what is not listed, such as connection keys, addresses, renames
// and moves, is for staff. show replaces the whole line, for one that quotes
// an error or names someone.
var customerLines = []struct{ start, show string }{
	{start: "Connector connected from ", show: "Connector connected"},
	{start: "Connector disconnected"},
	{start: "Home added"},
	{start: "Home removed"},
	{start: "Instance added"}, // as the log was written before
	{start: "Instance removed"},
	{start: textLeftOut},
	{start: "Checked for updates"},
	{start: "Skipped "},
	{start: "Marketplace warning accepted", show: "Marketplace warning accepted"},
	{start: "Marketplace warning not accepted", show: "Accepting the Marketplace warning did not work"},
	{start: "Opening through HassFleet switched "},
	{start: "Home Assistant opened through HassFleet"},
	{start: "Home Assistant closed for everyone"},

	{start: "Back up "},
	{start: "Backup made in "},
	{start: "Backup copied to HassFleet: "},
	{start: "Backup copy failed", show: "Backup copy failed"},
	{start: "Backup not made", show: "Backup not made"},
	{start: "Backup failed in Home Assistant", show: "Backup failed in Home Assistant"},
	{start: "No backup in the last "},
	{start: "A new backup was made"},

	{start: "Restart Home Assistant"},
	{start: "Reboot the machine"},
	{start: "Home Assistant restarted"},
	{start: "Machine rebooted"},
	{start: "Still not back "},
	{start: "Answers, but still not running "},
	{start: "Not restarted", show: "Not restarted"},
	{start: "Could not restart", show: "The restart did not work"},
	{start: "Could not reboot", show: "The reboot did not work"},

	{start: "New updates: "},
	{start: "Started "},
	{start: "Updated: "},
	{start: "Not updated: "},
	{start: "Update failed", show: "Update failed"},
	{start: "No word on the update"},
	{start: "Offline for "},
	{start: "Online again after "},
	{start: "Disk almost full"},
	{start: "Disk has room again"},
	{start: "Battery low: "},

	// Of their own account.
	{start: "Logged in"},
	{start: "Logged out"},
	{start: "Signed out everywhere"},
	{start: "Password accepted"},
	{start: "Wrong two-factor code"},
	{start: "Wrong password or code"},
	{start: "Two-factor sign-in set up"},
	{start: "Authenticator app "},
	{start: "New recovery codes"},
	{start: "Passkey "},
	{start: "Password changed"},
	{start: "Single sign-on connected"},
	{start: "Single sign-on disconnected"},
	{start: "Account created by single sign-on", show: "Account created by single sign-on"},
	{start: "Account created with an invite", show: "Account created with an invite from the " + itTeam},
	{start: "New password set with a reset link", show: "New password set with a reset link; two-factor and passkeys cleared"},
}

// customerText is how a line of the activity log reads for a customer; ok is
// false for one they do not get.
func customerText(text string) (string, bool) {
	// "Integration X failed to set up (state): why": why is Home Assistant's
	// own error.
	if rest, ok := strings.CutPrefix(text, "Integration "); ok {
		if i := strings.Index(rest, " failed to set up ("); i >= 0 {
			if j := strings.Index(rest[i:], "): "); j >= 0 {
				text = text[:len(text)-len(rest)+i+j+1]
			}
		}
		return noAddresses(text), true
	}
	for _, l := range customerLines {
		if strings.HasPrefix(text, l.start) {
			if l.show != "" {
				return l.show, true
			}
			return noAddresses(text), true
		}
	}
	return "", false
}

// customerEvents is the activity log as a customer sees it, newest first: what
// happened to their homes while these were theirs, and what they did with
// their own account.
func (m *Manager) customerEvents(userID string) []Event {
	mine := ""
	homes, people := map[string]bool{}, map[string]bool{}
	m.store.View(func(d *Data) {
		me := d.userByID(userID)
		mine, _ = me.customerGrant()
		for _, in := range d.Instances {
			if d.level(me, in) > lvlNone {
				homes[in.ID] = true
			}
		}
		for _, u := range d.Users {
			if id, _ := u.customerGrant(); id == mine {
				people[u.ID] = true
			}
		}
	})
	out := []Event{}
	if mine == "" {
		return out
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.events) - 1; i >= 0; i-- {
		e := m.events[i]
		own := e.UserID == userID
		switch {
		case e.Customer != mine: // of another time, or from before lines said so
			continue
		case e.InstID != "" && !homes[e.InstID]:
			continue
		case e.InstID == "" && (e.Instance != "" || !own):
			continue
		}
		text, ok := customerText(e.Text)
		if !ok {
			continue
		}
		// Built anew, so that nothing else of the line goes along.
		c := Event{At: e.At, Level: e.Level, Instance: e.Instance, InstID: e.InstID, Text: m.theBrand().line(text), Kind: e.Kind}
		if e.User != "" {
			c.User = itTeam
			if people[e.UserID] {
				c.User = e.User
			}
		}
		if own {
			c.UserID = userID
		}
		out = append(out, c)
	}
	return out
}

// outsideError is an error that Home Assistant or the connector gave. It can
// name addresses, so a customer is not shown what it says.
type outsideError struct{ error }

func (e outsideError) Unwrap() error { return e.error }

// outside marks err, if there is one, as an outsideError.
func outside(err error) error {
	if err == nil {
		return nil
	}
	return outsideError{err}
}
