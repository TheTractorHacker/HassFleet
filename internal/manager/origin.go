package manager

// A home can change customer at any moment, also while something that was asked
// of it waits, runs or is still to be seen in its status. So that is noted as
// it was when it was asked, and every line and outcome that comes of it is
// filed and hidden by that. Views judge an outcome by origin.at, the activity
// log by the customer and name a line was given.

import (
	"slices"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
)

// origin is what was asked of a home: when, and whose the home was and its name
// then. The zero value stands for nothing in particular: what it files is of
// whoever has the home when it is said.
type origin struct {
	at          time.Time
	group, name string
}

// asked reads a home and notes that something is asked of it now. The two are
// one reading, so a move is either before or after both.
func (d *Data) asked(id string) (in Instance, by origin, ok bool) {
	if p := d.instance(id); p != nil {
		return *p, origin{time.Now().UTC(), p.Group, p.Name}, true
	}
	return in, by, false
}

func (m *Manager) asked(id string) (in Instance, by origin, ok bool) {
	m.store.View(func(d *Data) { in, by, ok = d.asked(id) })
	return in, by, ok
}

// askedBy is asked together with what userID may do with the home.
func (m *Manager) askedBy(userID, id string) (in Instance, by origin, level int) {
	level = lvlNone
	m.store.View(func(d *Data) {
		var ok bool
		if in, by, ok = d.asked(id); ok {
			level = d.level(d.userByID(userID), d.instance(id))
		}
	})
	return in, by, level
}

// nobody is the customer of a line that may be of one of several: only those
// who may see every customer's read it. It is not the ID of any.
const nobody = "-"

// asking is a home and what was asked of it, for what waits its turn.
type asking struct {
	in Instance
	by origin
}

// file gives a line to the customer it was asked for, under the name the home
// had with them.
func (o origin) file(e Event) Event {
	if o != (origin{}) {
		e.Instance, e.Customer, e.keepCustomer = o.name, o.group, true
	}
	return e
}

// named is in as what was asked calls it: after a move, texts must not say the
// name its new customer gave it.
func (o origin) named(in Instance) Instance {
	if !o.at.IsZero() && in.Group != o.group && o.name != "" {
		in.Name = o.name
	}
	return in
}

// originAt is whose the home was at t, for what is only found later, such as a
// backup on it: now when that is its customer of now.
func (in Instance) originAt(t time.Time, now origin) origin {
	if t.IsZero() {
		return now
	}
	for _, f := range in.Former {
		if t.Before(f.Until) && (f.From == nil || !t.Before(*f.From)) {
			return origin{t, f.Group, f.Name}
		}
	}
	if from, ok := in.ownSince(); ok && t.Before(from) {
		return origin{t, "", in.Name} // it had no customer
	}
	return now
}

// originIn is whose a kept copy is: of the earliest it holds anything of.
func (c Copy) originIn(in Instance) origin {
	t := c.Date
	if t.IsZero() || !c.CopiedAt.IsZero() && c.CopiedAt.Before(t) {
		t = c.CopiedAt
	}
	return in.originAt(t, origin{})
}

// changedBy is from when, and whose, a change in the backups since the last
// listing can be: it was asked for, or happened after that listing was. When
// that does not say whose, because the home was someone else's since and is
// back, or because it was not listed since HassFleet started and has been
// someone else's, it is nobody's. in is the home as it is now. Call with m.mu
// held.
func (l *live) changedBy(in Instance) origin {
	by := l.listed
	earlier := func(o origin) {
		if !o.at.IsZero() && (by.at.IsZero() || o.at.Before(by.at)) {
			by = o
		}
	}
	if l.makingBackup() {
		earlier(l.backupBy)
	}
	if !l.failedAt.IsZero() {
		earlier(l.failedBy)
	}
	if !l.updating.IsZero() && l.updBackup {
		earlier(l.upd)
	}
	unknown := by.at.IsZero() && len(in.Former) > 0
	if !by.at.IsZero() && by.group == in.Group {
		unknown = slices.ContainsFunc(in.Former, func(f Former) bool { return f.Until.After(by.at) })
	}
	if unknown {
		by.group, by.name = nobody, in.Name
	}
	return by
}

// makingBackup tells whether a backup HassFleet asked for is being made, not
// copied. Call with m.mu held.
func (l *live) makingBackup() bool { return !l.backupAt.IsZero() && l.copying == "" }

// noteRunBackup takes a backup that appears while an update runs that backs up
// first for one of that update. Call with m.mu held.
func (l *live) noteRunBackup(list []ha.BackupEntry) {
	if l.updating.IsZero() || !l.updBackup || l.updHad == nil {
		return
	}
	for _, b := range list { // newest first
		if b.Agent != "" && !l.updHad[b.ID] {
			l.madeID, l.madeBy = b.ID, l.upd
			return
		}
	}
}

// backupOrigin is whom a backup on the home is of: what was asked that made it,
// or else whoever had the home when it was made. in and now are of this moment.
// Call with m.mu held.
func (l *live) backupOrigin(in Instance, now origin, id string, made time.Time) origin {
	switch {
	case id != "" && id == l.madeID:
		return l.madeBy
	case l.makingBackup():
		return l.backupBy
	}
	return in.originAt(made, now)
}
