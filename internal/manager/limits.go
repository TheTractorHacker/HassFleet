package manager

// Limits on what one home and one customer may take of a HassFleet that they
// share with others. The defaults are far above normal use, and an admin
// changes them under Settings. Nothing that is there is removed because of
// them: they only stop new copies, and new homes added by staff.

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
)

// Limits as they apply now.
type Limits struct {
	CopyGBHome        int `json:"copy_gb_home"`        // copies of one home
	CopyGBCustomer    int `json:"copy_gb_customer"`    // copies of one customer's homes together
	HomesPerCustomer  int `json:"homes_per_customer"`  // that staff may add to
	DirectPerCustomer int `json:"direct_per_customer"` // of those, direct connections
}

var defaultLimits = Limits{CopyGBHome: 100, CopyGBCustomer: 500, HomesPerCustomer: 100, DirectPerCustomer: 25}

const (
	maxCopyGB = 1_000_000
	maxHomes  = 10_000
)

// gigabyte is a variable so tests can fill a limit with a few bytes.
var gigabyte int64 = 1 << 30

func (l Limits) copyBytesHome() int64     { return int64(l.CopyGBHome) * gigabyte }
func (l Limits) copyBytesCustomer() int64 { return int64(l.CopyGBCustomer) * gigabyte }

// limits are the settings over the defaults.
func (d *Data) limits() Limits {
	l := defaultLimits
	if d.CopyGBHome > 0 {
		l.CopyGBHome = d.CopyGBHome
	}
	if d.CopyGBCustomer > 0 {
		l.CopyGBCustomer = d.CopyGBCustomer
	}
	if d.HomesPerCustomer != nil {
		l.HomesPerCustomer = *d.HomesPerCustomer
	}
	if d.DirectPerCustomer != nil {
		l.DirectPerCustomer = *d.DirectPerCustomer
	}
	return l
}

func (m *Manager) limits() (l Limits) {
	m.store.View(func(d *Data) { l = d.limits() })
	return l
}

// roomForHome says why u may not add another home to a customer. Admins set
// the limits and are not held to them.
func (d *Data) roomForHome(u *User, group, mode string) error {
	if u == nil || u.Role == "admin" || group == "" {
		return nil
	}
	l := d.limits()
	homes, direct := 0, 0
	for _, in := range d.Instances {
		if in.Group != group {
			continue
		}
		homes++
		if in.Mode == "direct" {
			direct++
		}
	}
	switch {
	case homes >= l.HomesPerCustomer:
		return fmt.Errorf("this customer has %d homes and staff may add up to %d; ask an admin", homes, l.HomesPerCustomer)
	case mode == "direct" && l.DirectPerCustomer == 0:
		return errDirectAdminOnly
	case mode == "direct" && direct >= l.DirectPerCustomer:
		return fmt.Errorf("this customer has %d direct connections and staff may add up to %d; ask an admin", direct, l.DirectPerCustomer)
	}
	return nil
}

var errDirectAdminOnly = errors.New("only an admin can add direct connections or change their address here")

// reserveCopy checks that a copy of b stays within the limits and counts it
// until release is called, when it is among the copies or did not become one.
// Call release with m.mu held; calling it again does nothing.
func (m *Manager) reserveCopy(in Instance, b ha.BackupEntry) (release func(), err error) {
	var l Limits
	var others []string // the customer's other homes
	m.store.View(func(d *Data) {
		l = d.limits()
		group := in.Group
		if x := d.instance(in.ID); x != nil {
			group = x.Group
		}
		if group == "" {
			return
		}
		for _, x := range d.Instances {
			if x.Group == group && x.ID != in.ID {
				others = append(others, x.ID)
			}
		}
	})
	keep := m.keepCopiesOf(in.ID)
	m.mu.Lock()
	defer m.mu.Unlock()
	// What this home would hold with the new copy, after the old ones that it
	// replaces are removed.
	list := slices.DeleteFunc(slices.Clone(m.copies[in.ID]), func(c Copy) bool { return c.ID == b.ID })
	list = append(list, Copy{ID: b.ID, Date: b.Date, Automatic: b.Automatic, Size: b.Size, CopiedAt: time.Now().UTC()})
	sortCopies(list)
	kept, _ := splitCopies(list, keep)
	// Damaged copies make way for it (see trimDamaged), so they never keep a
	// home from getting a good one.
	kept, _ = trimDamaged(kept, l.copyBytesHome()-m.reserved[in.ID], b.ID)
	home := copiesSize(kept) + m.reserved[in.ID]
	if b.Size > l.copyBytesHome() || home > l.copyBytesHome() {
		return nil, fmt.Errorf("not copied: with it the copies of %s would take %s, and HassFleet keeps at most %d GB per home (Settings › Backups)",
			in.Name, sizeText(home), l.CopyGBHome)
	}
	all := home
	for _, id := range others {
		all += copiesSize(m.copies[id]) + m.reserved[id]
	}
	if len(others) > 0 && all > l.copyBytesCustomer() {
		return nil, fmt.Errorf("not copied: with it the copies of this customer's homes would take %s, and HassFleet keeps at most %d GB per customer (Settings › Backups)",
			sizeText(all), l.CopyGBCustomer)
	}
	m.reserved[in.ID] += b.Size
	released := false
	return func() {
		if released {
			return
		}
		released = true
		if m.reserved[in.ID] -= b.Size; m.reserved[in.ID] <= 0 {
			delete(m.reserved, in.ID)
		}
	}, nil
}

func copiesSize(list []Copy) (n int64) {
	for _, c := range list {
		n += c.Size
	}
	return n
}

// trimDamaged removes the oldest damaged copies while a home is over its
// limit: a damaged one replaces no good one, so they are what goes to make
// room. newest stays, or it would be fetched again.
func trimDamaged(list []Copy, limit int64, newest string) (kept, drop []Copy) {
	kept = slices.Clone(list)
	for i := len(kept) - 1; i >= 0 && copiesSize(kept) > limit; i-- {
		if c := kept[i]; c.Problem != "" && c.ID != newest {
			drop = append(drop, c)
			kept = slices.Delete(kept, i, i+1)
		}
	}
	return kept, drop
}
