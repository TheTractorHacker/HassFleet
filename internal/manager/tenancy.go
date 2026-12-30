package manager

// What keeps customers apart beyond rights: what of a home stays with the
// customer it was with, and what a customer has of its own (offline time,
// backup warning, copies, time zone, notifications).

import (
	"errors"
	"slices"
	"strings"
	"time"
)

// Former is a time a home was with a customer that it has left.
type Former struct {
	Group string `json:"group"` // Group.ID, which may be gone by now
	// Name is what the home was called when it left them; a later name may be
	// about whoever has it now.
	Name string `json:"name,omitempty"`
	// From is when it joined them; nil when it was theirs from the start.
	From  *time.Time `json:"from,omitempty"`
	Until time.Time  `json:"until"`
}

// span is a stretch of time; a zero from is from the start.
type span struct{ from, until time.Time }

// hiddenTimes are the times of in that u, one of the staff, may not see: those
// with a customer it has left that u has no rights on. Rights on the home or
// on its customer of now do not open what was someone else's.
func (d *Data) hiddenTimes(u *User, in *Instance) []span {
	var out []span
	for _, f := range in.Former {
		if d.groupLevel(u, f.Group) > lvlNone {
			continue
		}
		s := span{until: f.Until}
		if f.From != nil {
			s.from = *f.From
		}
		out = append(out, s)
	}
	return out
}

// hidden tells whether any of the time from start up to end is in spans. With
// end equal to start it asks about that one moment.
func hidden(spans []span, start, end time.Time) bool {
	for _, s := range spans {
		if start.Before(s.until) && (s.from.IsZero() || !end.Before(s.from)) {
			return true
		}
	}
	return false
}

// visibleHistory drops the hours and days that hold some of a hidden time.
func visibleHistory(s series, spans []span) series {
	if len(spans) == 0 {
		return s
	}
	keep := func(list []bucket, length time.Duration) []bucket {
		var out []bucket
		for _, b := range list {
			start := time.Unix(b.T, 0)
			if !hidden(spans, start, start.Add(length-time.Second)) {
				out = append(out, b)
			}
		}
		return out
	}
	return series{Hours: keep(s.Hours, time.Hour), Days: keep(s.Days, 24*time.Hour)}
}

func copyHidden(spans []span, c Copy) bool {
	return hidden(spans, c.Date, c.Date) || hidden(spans, c.CopiedAt, c.CopiedAt)
}

// ---- what a customer has of its own -------------------------------------------

func (d *Data) backupDaysFor(groupID string) int {
	if g := d.group(groupID); g != nil && g.BackupDays > 0 {
		return g.BackupDays
	}
	return d.BackupDays
}

func (d *Data) keepCopiesFor(groupID string) int {
	if g := d.group(groupID); g != nil && g.KeepCopies > 0 {
		return g.KeepCopies
	}
	if d.KeepCopies < 1 {
		return 3
	}
	return d.KeepCopies
}

func (d *Data) offlineMinutesFor(groupID string) int {
	if g := d.group(groupID); g != nil && g.OfflineMinutes > 0 {
		return g.OfflineMinutes
	}
	return d.notify().OfflineMinutes
}

// ownerWants tells whether the IT team is notified of an event of kind about
// this customer ("" for none). Security alerts always follow the settings for
// everyone.
func (d *Data) ownerWants(n *NotifySettings, groupID, kind string) bool {
	if g := d.group(groupID); g != nil && g.NotifyKinds != nil && kind != kindSecurity {
		return slices.Contains(*g.NotifyKinds, kind)
	}
	return n.Kinds[kind]
}

// keepCopiesOf is how many copies HassFleet keeps of a home.
func (m *Manager) keepCopiesOf(instID string) int {
	n := 3
	m.store.View(func(d *Data) {
		group := ""
		if in := d.instance(instID); in != nil {
			group = in.Group
		}
		n = d.keepCopiesFor(group)
	})
	return n
}

// zoneOf is the time zone of a customer: its own, or else the one for all.
func (m *Manager) zoneOf(groupID string) *time.Location {
	name := ""
	m.store.View(func(d *Data) {
		if g := d.group(groupID); g != nil {
			name = g.TimeZone
		}
	})
	if name != "" {
		if loc, err := time.LoadLocation(name); err == nil {
			return loc
		}
	}
	return m.zone()
}

// alertKinds are what the alert addresses of a customer can get.
var alertKinds = []string{kindOffline, kindBackup}

func (g *Group) alerts(kind string) bool {
	return slices.Contains(alertKinds, kind) && !slices.Contains(g.AlertOff, kind)
}

// ownNotify is a customer's choice of what the IT team hears of its homes.
type ownNotify struct {
	Own   bool     `json:"own"` // false: as for everyone
	Kinds []string `json:"kinds"`
}

// applyOwn puts the customer's own settings of req into g.
func (req *groupReq) applyOwn(g *Group) error {
	number := func(to *int, v *int, high int, what string) error {
		if v == nil {
			return nil
		}
		if *v < 0 || *v > high {
			return errors.New(what + " must be between 1 and " + itoa(high) + ", or empty for the same as everyone")
		}
		*to = *v
		return nil
	}
	if err := number(&g.OfflineMinutes, req.OfflineMinutes, 1440, "the offline time in minutes"); err != nil {
		return err
	}
	if err := number(&g.BackupDays, req.BackupDays, 90, "the backup warning in days"); err != nil {
		return err
	}
	if err := number(&g.KeepCopies, req.KeepCopies, maxKeepCopies, "the number of copies to keep"); err != nil {
		return err
	}
	if req.TimeZone != nil {
		zone := strings.TrimSpace(*req.TimeZone)
		if zone != "" {
			if len(zone) > 64 || zone == "Local" {
				return errors.New("unknown time zone")
			}
			if _, err := time.LoadLocation(zone); err != nil {
				return errors.New("unknown time zone")
			}
		}
		g.TimeZone = zone
	}
	if req.NotifyKinds != nil {
		g.NotifyKinds = nil
		if req.NotifyKinds.Own {
			list := []string{}
			for _, k := range notifyKinds {
				if k != kindSecurity && slices.Contains(req.NotifyKinds.Kinds, k) {
					list = append(list, k)
				}
			}
			g.NotifyKinds = &list
		}
	}
	if req.AlertKinds != nil {
		g.AlertOff = nil
		for _, k := range alertKinds {
			if !slices.Contains(*req.AlertKinds, k) {
				g.AlertOff = append(g.AlertOff, k)
			}
		}
	}
	return nil
}

// sameOwn tells whether two versions of a customer have the same settings of
// their own.
func sameOwn(a, b Group) bool {
	kinds := func(g Group) string {
		if g.NotifyKinds == nil {
			return "-"
		}
		return strings.Join(*g.NotifyKinds, ",")
	}
	return a.OfflineMinutes == b.OfflineMinutes && a.BackupDays == b.BackupDays && a.KeepCopies == b.KeepCopies &&
		a.TimeZone == b.TimeZone && kinds(a) == kinds(b) && slices.Equal(a.AlertOff, b.AlertOff)
}

// ---- names --------------------------------------------------------------------

// Home names are unique within a customer; homes without one share a space of
// their own.
func (d *Data) nameTaken(name, groupID string, not *Instance) bool {
	return slices.ContainsFunc(d.Instances, func(o *Instance) bool {
		return o != not && o.Group == groupID && strings.EqualFold(o.Name, name)
	})
}

// sharedNames are the names that homes of more than one customer have. Where
// only the name is said, the customer is added to these.
func (d *Data) sharedNames() map[string]bool {
	seen, shared := map[string]bool{}, map[string]bool{}
	for _, in := range d.Instances {
		key := strings.ToLower(in.Name)
		if seen[key] {
			shared[key] = true
		}
		seen[key] = true
	}
	return shared
}

// customerName is the name of a customer, or "" for none or one that is gone.
func (d *Data) customerName(groupID string) string {
	if g := d.group(groupID); g != nil {
		return g.Name
	}
	return ""
}

// longName is the name of a home with that of its customer when another home
// has the same name.
func (d *Data) longName(in *Instance, shared map[string]bool) string {
	if c := d.customerName(in.Group); c != "" && shared[strings.ToLower(in.Name)] {
		return in.Name + " (" + c + ")"
	}
	return in.Name
}

// labelOf is a home's name in a line that only has the name to go by.
func (m *Manager) labelOf(in Instance) string {
	name := in.Name
	m.store.View(func(d *Data) { name = d.longName(&in, d.sharedNames()) })
	return name
}

// freeName is name, or name with what tells it apart, when a home without a
// customer has it already.
func (d *Data) freeName(in *Instance, was string) string {
	if !d.nameTaken(in.Name, in.Group, in) {
		return in.Name
	}
	for n := 1; ; n++ {
		suffix := " (" + was + ")"
		if n > 1 {
			suffix = " (" + was + " " + itoa(n) + ")"
		}
		name := cut(in.Name, max(1, 60-len(suffix))) + suffix
		name = cleanName(cut(name, 60))
		if !d.nameTaken(name, in.Group, in) {
			return name
		}
		if n > len(d.Instances)+1 {
			return cut(in.ID+" "+in.Name, 60)
		}
	}
}

// dropHomeGrants takes away the rights on these homes themselves, also those
// an unused invite link would give. Rights on a customer stay as they are.
func (d *Data) dropHomeGrants(ids []string) {
	strip := func(gs []Grant) []Grant {
		return slices.DeleteFunc(slices.Clone(gs), func(g Grant) bool { return g.Instance != "" && slices.Contains(ids, g.Instance) })
	}
	for _, u := range d.Users {
		u.Access = strip(u.Access)
	}
	for _, iv := range d.Invites {
		iv.Access = strip(iv.Access)
	}
}
