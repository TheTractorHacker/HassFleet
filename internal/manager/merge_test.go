package manager

// Where how work ends meets who may read it, and revoked keys.

import (
	"strings"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
)

// A customer's Activity gives no reasons, so how something ended does not send
// them there for one.
func TestCustomerOutcomeDoesNotPointAtActivity(t *testing.T) {
	c := newCustomers(t)
	c.m.mu.Lock()
	c.m.getLive(c.mine).ended(origin{}, "backup", false, "The backup was not made. Activity says why.")
	c.m.mu.Unlock()
	if s := c.seen(t, c.anna, "/api/instances/"+c.mine); strings.Contains(s, "Activity says why") || !strings.Contains(s, "Your IT team can see why.") {
		t.Errorf("customer: %s", s)
	}
	if s := c.seen(t, c.boss, "/api/instances/"+c.mine); !strings.Contains(s, "Activity says why.") {
		t.Errorf("staff: %s", s)
	}
}

// Nothing more is heard of a home whose key is revoked, so an update that ran
// there is not left showing as running.
func TestRevokedKeyEndsTheUpdate(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	id, _ := addInstance(t, m, "Thuis")
	_ = m.store.Update(func(d *Data) error {
		in := d.instance(id)
		in.TokenHash, in.Enrolled = hashToken("a-token"), true
		return nil
	})
	m.mu.Lock()
	l := m.getLive(id)
	l.updating, l.updFrom = time.Now(), map[string]ha.Update{"update.a": {EntityID: "update.a", Title: "A"}}
	m.mu.Unlock()
	if w := from(h, "192.0.2.1", "POST", "/api/instances/"+id+"/revoke", "", sureCookie(m, boss)...); w.Code != 200 {
		t.Fatalf("revoke: %d %s", w.Code, w.Body)
	}
	body := from(h, "192.0.2.1", "GET", "/api/instances/"+id, "", as(m, boss)...).Body.String()
	if !strings.Contains(body, `"updating":false`) || strings.Contains(body, `"run":`) || !strings.Contains(body, unfollowedText) {
		t.Errorf("%s", body)
	}
	if !m.hasEvent("Thuis", unfollowedText) {
		t.Error("not in the activity log")
	}
	// A customer reads that line too.
	if text, ok := customerText(unfollowedText); !ok || text != unfollowedText {
		t.Errorf("customer line: %q %v", text, ok)
	}
}
