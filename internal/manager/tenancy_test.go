package manager

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func (c *customers) instance(id string) Instance {
	in, _, _ := c.m.findInstance(id)
	return in
}

func (c *customers) user(id string) User {
	var u User
	c.m.store.View(func(d *Data) {
		if p := d.userByID(id); p != nil {
			u = *p
		}
	})
	return u
}

// seen is the text of what u reads of an answer.
func (c *customers) seen(t *testing.T, u *User, path string) string {
	t.Helper()
	w := c.as(u, "GET", path, "")
	if w.Code != 200 {
		t.Fatalf("GET %s: %d %s", path, w.Code, w.Body)
	}
	return w.Body.String()
}

func (c *customers) notifyBody(home string) string {
	raw, _ := json.Marshal(map[string]any{"kinds": map[string]bool{"offline": true, "security": true}, "offline_minutes": 5,
		"ha_enabled": true, "ha_instance": home, "ha_service": "mobile_app_phone", "mail_port": 587, "mail_security": "starttls"})
	return string(raw)
}

func TestNotificationsNeverGoToACustomersHome(t *testing.T) {
	c := newCustomers(t)
	w := c.sure(c.boss, "PUT", "/api/notify", c.notifyBody(c.mine))
	if w.Code != 400 || !strings.Contains(errorOf(w), "belongs to a customer") {
		t.Fatalf("a customer's home as target: %d %s", w.Code, w.Body)
	}
	if w := c.sure(c.boss, "PUT", "/api/notify", c.notifyBody(c.free)); w.Code != 200 {
		t.Fatalf("a home of no customer: %d %s", w.Code, w.Body)
	}
	// Nor does the target become a customer's by a move.
	w = c.as(c.boss, "PATCH", "/api/instances/"+c.free, `{"group":"`+c.a+`"}`)
	if w.Code != 400 || c.instance(c.free).Group != "" {
		t.Fatalf("the target was moved to a customer: %d %s", w.Code, w.Body)
	}
	// Data of an older version may say so all the same.
	_ = c.m.store.Update(func(d *Data) error { d.notify().HAInstance = c.mine; return nil })
	if err := c.m.sendNotify("t", "b", "ha")["ha"]; err != errCustomerTarget {
		t.Fatalf("sent to a customer's home: %v", err)
	}
	if !strings.Contains(c.seen(t, c.boss, "/api/notify"), `"ha_blocked":true`) {
		t.Error("the settings page is not told")
	}
	// The rest can still be saved with that choice left as it is.
	body := strings.Replace(c.notifyBody(c.mine), `"offline_minutes":5`, `"offline_minutes":9`, 1)
	if w := c.sure(c.boss, "PUT", "/api/notify", body); w.Code != 200 {
		t.Fatalf("other settings with the old choice: %d %s", w.Code, w.Body)
	}
	c.m.store.View(func(d *Data) {
		if d.Notify.OfflineMinutes != 9 {
			t.Error("not saved")
		}
	})
	// A new choice on that home is not taken.
	body = strings.Replace(c.notifyBody(c.mine), "mobile_app_phone", "mobile_app_tablet", 1)
	if w := c.sure(c.boss, "PUT", "/api/notify", body); w.Code != 400 {
		t.Fatalf("a new service on a customer's home: %d %s", w.Code, w.Body)
	}
}

func TestWeeklySummaryPerCustomer(t *testing.T) {
	c := newCustomers(t)
	s := c.m.weekly(time.Now())
	var names []string
	for _, g := range s.Groups {
		var homes []string
		for _, r := range g.Rows {
			homes = append(homes, r.Name)
		}
		names = append(names, g.Name+": "+strings.Join(homes, ","))
		for _, i := range g.Items {
			if !slices.Contains(homes, i.Instance) {
				t.Errorf("%s is under %s", i.Instance, g.Name)
			}
		}
	}
	want := []string{"Customer A: My house", "Customer B: Other house", "Without a customer: Nobody's shed"}
	if !slices.Equal(names, want) {
		t.Fatalf("%q", names)
	}
	if text := s.text(); !strings.Contains(text, "== Customer B ==") {
		t.Error(text)
	}
	if html := s.html(); !strings.Contains(html, ">Customer A</div>") || !strings.Contains(html, "</html>") {
		t.Error(html)
	}
	if !strings.Contains(s.short(), "Customer A\n• My house: offline") {
		t.Error(s.short())
	}
}

func TestMovedHomeKeepsItsPastToItsCustomer(t *testing.T) {
	c := newCustomers(t)
	// sam is staff for B, and had the home of A to themselves too.
	sam := addUser(t, c.m, "sam", "user", true)
	_ = c.m.store.Update(func(d *Data) error {
		d.userByID(sam.ID).Access = []Grant{{Group: c.b, Level: "manage"}, {Instance: c.mine, Level: "manage"}}
		d.Invites = append(d.Invites, &Invite{ID: "invite2", TokenHash: "y", Role: "user", Access: []Grant{{Instance: c.mine, Level: "manage"}},
			ByID: c.boss.ID, By: "boss", Expires: time.Now().Add(time.Hour)})
		return nil
	})
	old := Copy{ID: "0ld", Name: "old-secret-copy", Date: time.Now(), CopiedAt: time.Now()}
	c.m.mu.Lock()
	c.m.copies[c.mine] = []Copy{old}
	c.m.mu.Unlock()
	c.m.addEvent(Event{Level: "info", InstID: c.mine, Text: "Updated: what A had"})

	if w := c.as(c.boss, "PATCH", "/api/instances/"+c.mine, `{"group":"`+c.b+`","name":"Their house"}`); w.Code != 200 {
		t.Fatalf("move: %d %s", w.Code, w.Body)
	}
	in := c.instance(c.mine)
	if len(in.Former) != 1 || in.Former[0].Group != c.a || in.Former[0].From != nil {
		t.Fatalf("former: %+v", in.Former)
	}
	// The rights on the home itself went, in the link too.
	if got := c.user(sam.ID).Access; len(got) != 1 || got[0].Group != c.b {
		t.Errorf("sam still has %+v", got)
	}
	c.m.store.View(func(d *Data) {
		for _, iv := range d.Invites {
			if iv.ID == "invite2" && len(iv.Access) != 0 {
				t.Errorf("the link still gives %+v", iv.Access)
			}
		}
	})
	c.m.addEvent(Event{Level: "info", InstID: c.mine, Text: "Updated: what B has"})

	// What u reads of the activity of the home that moved.
	activity := func(u *User) string {
		var list []Event
		_ = json.Unmarshal([]byte(c.seen(t, u, "/api/events")), &list)
		var out []string
		for _, e := range list {
			if e.InstID == c.mine {
				out = append(out, e.Text)
			}
		}
		return strings.Join(out, "\n")
	}
	log := activity(sam)
	for _, secret := range []string{"what A had", "Renamed from", "Moved from", "Restart Home Assistant"} {
		if strings.Contains(log, secret) {
			t.Errorf("staff of the new customer read %q", secret)
		}
	}
	if !strings.Contains(log, "what B has") {
		t.Error("the new lines are missing")
	}
	// Who also looks after the old customer keeps it all, and so does an admin.
	for _, u := range []*User{c.tech, c.boss} {
		if log := activity(u); !strings.Contains(log, "what A had") || !strings.Contains(log, "Moved from") {
			t.Errorf("%s lost the past", u.Username)
		}
	}
	if s := c.seen(t, sam, "/api/instances/"+c.mine); strings.Contains(s, "old-secret-copy") {
		t.Error("the old copy is listed")
	}
	if s := c.seen(t, c.tech, "/api/instances/"+c.mine); !strings.Contains(s, "old-secret-copy") {
		t.Error("the old customer's staff lost the copy")
	}
	if w := c.sure(sam, "GET", "/api/instances/"+c.mine+"/copies/0ld", ""); w.Code != 404 {
		t.Errorf("downloaded the old copy: %d %s", w.Code, w.Body)
	}
	var h historyView
	_ = json.Unmarshal([]byte(c.seen(t, sam, "/api/instances/"+c.mine+"/history?range=7d")), &h)
	if h.Up != 0 {
		t.Errorf("sam sees %d seconds of before", h.Up)
	}
	_ = json.Unmarshal([]byte(c.seen(t, c.tech, "/api/instances/"+c.mine+"/history?range=7d")), &h)
	if h.Up == 0 {
		t.Error("tech lost the history")
	}
}

// How the last action ended is shown for a few minutes, so a home can move
// while it is. It stays with the customer it happened at.
func TestMovedHomeKeepsItsOutcomeToItsCustomer(t *testing.T) {
	c := newCustomers(t)
	sam := addUser(t, c.m, "sam", "user", true)
	_ = c.m.store.Update(func(d *Data) error {
		d.userByID(sam.ID).Access = []Grant{{Group: c.b, Level: "manage"}}
		return nil
	})
	ended := func(text string) {
		c.m.mu.Lock()
		c.m.getLive(c.mine).ended(origin{}, "update", true, text)
		c.m.mu.Unlock()
	}
	ended("Updated: what A had.")
	if w := c.as(c.boss, "PATCH", "/api/instances/"+c.mine, `{"group":"`+c.b+`"}`); w.Code != 200 {
		t.Fatalf("move: %d %s", w.Code, w.Body)
	}
	for _, u := range []*User{sam, c.bert} {
		if s := c.seen(t, u, "/api/instances/"+c.mine); strings.Contains(s, "what A had") {
			t.Errorf("%s reads how an update of the old customer ended", u.Username)
		}
	}
	for _, u := range []*User{c.tech, c.boss} {
		if s := c.seen(t, u, "/api/instances/"+c.mine); !strings.Contains(s, "what A had") {
			t.Errorf("%s lost the outcome", u.Username)
		}
	}
	ended("Updated: what B has.")
	for _, u := range []*User{sam, c.bert} {
		if s := c.seen(t, u, "/api/instances/"+c.mine); !strings.Contains(s, "what B has") {
			t.Errorf("%s misses the new outcome", u.Username)
		}
	}
}

func TestMoveCanDeleteTheHistory(t *testing.T) {
	c := newCustomers(t)
	c.m.mu.Lock()
	c.m.copies[c.mine] = []Copy{{ID: "0ld", Date: time.Now(), CopiedAt: time.Now()}}
	c.m.mu.Unlock()
	body := `{"group":"` + c.b + `","history":"delete"}`
	w := c.as(c.boss, "PATCH", "/api/instances/"+c.mine, body)
	if w.Code != 403 || !strings.Contains(w.Body.String(), `"confirm":true`) || c.instance(c.mine).Group != c.a {
		t.Fatalf("deleted without confirming: %d %s", w.Code, w.Body)
	}
	if w := c.sure(c.boss, "PATCH", "/api/instances/"+c.mine, body); w.Code != 200 {
		t.Fatalf("move: %d %s", w.Code, w.Body)
	}
	if len(c.m.copiesOf(c.mine)) != 0 || len(c.m.history.get(c.mine).Days) != 0 {
		t.Error("copies or history went along")
	}
	if w := c.as(c.boss, "PATCH", "/api/instances/"+c.mine, `{"history":"burn"}`); w.Code != 400 {
		t.Errorf("unknown choice: %d", w.Code)
	}
}

func TestHomeNamesArePerCustomer(t *testing.T) {
	c := newCustomers(t)
	rename := func(id, body string) int {
		return c.as(c.boss, "PATCH", "/api/instances/"+id, body).Code
	}
	second := addHome(c.m, "Second", "app", c.a)
	if rename(c.mine, `{"name":"Home"}`) != 200 || rename(c.other, `{"name":"Home"}`) != 200 || rename(c.free, `{"name":"home"}`) != 200 {
		t.Fatal("two customers cannot both have a home called Home")
	}
	if rename(second, `{"name":"HOME"}`) != 400 {
		t.Error("one customer has two homes of that name")
	}
	if rename(c.other, `{"group":"`+c.a+`"}`) != 400 || c.instance(c.other).Group != c.b {
		t.Error("moved onto a home of the same name")
	}
	if rename(c.other, `{"group":"`+c.a+`","name":"Home too"}`) != 200 {
		t.Error("renamed and moved in one go")
	}
	// Removing a customer puts its homes among those of none.
	if w := c.sure(c.boss, "DELETE", "/api/groups/"+c.a, ""); w.Code != 200 {
		t.Fatalf("remove: %d %s", w.Code, w.Body)
	}
	if got := c.instance(c.mine).Name; got != "Home (Customer A)" {
		t.Errorf("name is now %q", got)
	}
	if got := c.instance(c.free).Name; got != "home" {
		t.Errorf("the other one became %q", got)
	}
}

func TestAllCustomersGrant(t *testing.T) {
	c := newCustomers(t)
	w := c.sure(c.boss, "PATCH", "/api/users/"+c.tech.ID, `{"role":"user","access":[{"all":true,"level":"view"}]}`)
	if w.Code != 200 {
		t.Fatalf("grant: %d %s", w.Code, w.Body)
	}
	later := addHome(c.m, "Later house", "app", addGroup(c.m, "Customer C"))
	list := c.seen(t, c.tech, "/api/instances")
	for _, id := range []string{c.mine, c.other, later} {
		if !strings.Contains(list, id) {
			t.Errorf("home %s is missing", id)
		}
	}
	if strings.Contains(list, c.free) {
		t.Error("a home of no customer is not part of it")
	}
	if w := c.as(c.tech, "PATCH", "/api/instances/"+later, `{"name":"Mine now"}`); w.Code != 403 {
		t.Errorf("view became more: %d", w.Code)
	}
	if w := c.as(c.tech, "GET", "/api/users", ""); w.Code != 403 {
		t.Errorf("not an admin: %d", w.Code)
	}
	w = c.sure(c.boss, "PATCH", "/api/users/"+c.bert.ID, `{"role":"customer","customer":"`+c.b+`","access":[{"all":true,"level":"view"}]}`)
	if w.Code != 400 {
		t.Errorf("a customer account got every customer: %d %s", w.Code, w.Body)
	}
	bad := &User{Role: roleCustomer, Access: []Grant{{Group: c.a, All: true, Level: "view"}}}
	if id, _ := bad.customerGrant(); id != "" {
		t.Error("a customer account with All has a right")
	}
	w = c.as(c.boss, "POST", "/api/invites", `{"role":"user","access":[{"all":true,"level":"view"}]}`)
	if w.Code != 403 || !strings.Contains(w.Body.String(), `"confirm":true`) {
		t.Errorf("a link for every customer without confirming: %d %s", w.Code, w.Body)
	}
}

func TestCustomerHasItsOwnSettings(t *testing.T) {
	c := newCustomers(t)
	two := []Copy{{ID: "aa", Date: time.Now(), CopiedAt: time.Now()}, {ID: "bb", Date: time.Now().Add(-48 * time.Hour), CopiedAt: time.Now().Add(-48 * time.Hour)}}
	c.m.mu.Lock()
	c.m.copies[c.mine], c.m.copies[c.other] = slices.Clone(two), slices.Clone(two)
	c.m.mu.Unlock()
	for _, bad := range []string{`{"offline_minutes":5000}`, `{"backup_days":-1}`, `{"keep_copies":51}`, `{"time_zone":"Local"}`, `{"time_zone":"No/Where"}`} {
		if w := c.sure(c.boss, "PATCH", "/api/groups/"+c.a, bad); w.Code != 400 {
			t.Errorf("%s: %d", bad, w.Code)
		}
	}
	body := `{"offline_minutes":30,"backup_days":30,"keep_copies":1,"time_zone":"Asia/Tokyo","notify_kinds":{"own":true,"kinds":["backup","security","nonsense"]},"alert_kinds":["backup"]}`
	if w := c.as(c.boss, "PATCH", "/api/groups/"+c.a, body); w.Code != 403 || len(c.m.copiesOf(c.mine)) != 2 {
		t.Fatalf("fewer copies without confirming: %d %s", w.Code, w.Body)
	}
	if w := c.sure(c.boss, "PATCH", "/api/groups/"+c.a, body); w.Code != 200 {
		t.Fatalf("settings: %d %s", w.Code, w.Body)
	}
	if len(c.m.copiesOf(c.mine)) != 1 || len(c.m.copiesOf(c.other)) != 2 {
		t.Errorf("copies: %d and %d", len(c.m.copiesOf(c.mine)), len(c.m.copiesOf(c.other)))
	}
	if c.m.keepCopiesOf(c.mine) != 1 || c.m.keepCopiesOf(c.other) != 3 {
		t.Error("copies to keep")
	}
	if c.m.zoneOf(c.a).String() != "Asia/Tokyo" || c.m.zoneOf(c.b) != c.m.zone() {
		t.Error("time zone")
	}
	if !strings.Contains(c.seen(t, c.boss, "/api/instances/"+c.mine), `"keep_copies":1`) {
		t.Error("the page is not told how many are kept")
	}
	c.m.store.View(func(d *Data) {
		n := d.notify()
		if d.ownerWants(n, c.a, kindOffline) || !d.ownerWants(n, c.a, kindBackup) || !d.ownerWants(n, c.a, kindSecurity) || !d.ownerWants(n, c.b, kindOffline) {
			t.Error("notification kinds of the team")
		}
		g := d.group(c.a)
		if g.alerts(kindOffline) || !g.alerts(kindBackup) || !d.group(c.b).alerts(kindOffline) {
			t.Error("alert kinds of the customer")
		}
		if d.backupDaysFor(c.a) != 30 || d.backupDaysFor(c.b) != 7 {
			t.Error("backup warning")
		}
	})
	// Offline is told after each customer's own time.
	told := func(id string) bool {
		return c.m.countEvents(func(e Event) bool { return e.InstID == id && strings.HasPrefix(e.Text, "Offline for ") }) > 0
	}
	now := time.Now()
	c.m.checkOffline(now)
	c.m.checkOffline(now.Add(6 * time.Minute))
	if told(c.mine) || !told(c.other) {
		t.Fatal("after 6 minutes")
	}
	c.m.checkOffline(now.Add(31 * time.Minute))
	if !told(c.mine) {
		t.Fatal("after 31 minutes")
	}
	// Back to what everyone has.
	body = `{"offline_minutes":0,"backup_days":0,"keep_copies":0,"time_zone":"","notify_kinds":{"own":false},"alert_kinds":["offline","backup"]}`
	if w := c.sure(c.boss, "PATCH", "/api/groups/"+c.a, body); w.Code != 200 {
		t.Fatalf("back: %d %s", w.Code, w.Body)
	}
	c.m.store.View(func(d *Data) {
		raw, _ := json.Marshal(d.group(c.a))
		for _, key := range []string{"offline_minutes", "backup_days", "keep_copies", "time_zone", "notify_kinds", "alert_off"} {
			if strings.Contains(string(raw), key) {
				t.Errorf("%s is still stored: %s", key, raw)
			}
		}
	})
}

func unzip(t *testing.T, raw []byte) map[string]string {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		r.Close()
		out[f.Name] = string(data)
	}
	return out
}

func (c *customers) copyFile(t *testing.T, home, id, content string) {
	t.Helper()
	dir := c.m.copyDir(home)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, id+".tar"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	c.m.mu.Lock()
	c.m.copies[home] = append(c.m.copies[home], Copy{ID: id, Name: "copy " + id, Date: time.Now(), CopiedAt: time.Now()})
	c.m.mu.Unlock()
}

func TestCustomerExport(t *testing.T) {
	c := newCustomers(t)
	c.copyFile(t, c.mine, "aa11", "the backup of A")
	path := "/api/groups/" + c.a + "/export"
	if w := c.as(c.boss, "GET", path, ""); w.Code != 403 {
		t.Fatalf("without confirming: %d", w.Code)
	}
	for _, u := range []*User{c.tech, c.anna} {
		if w := c.sure(u, "GET", path, ""); w.Code != 403 {
			t.Fatalf("%s: %d", u.Username, w.Code)
		}
	}
	w := c.sure(c.boss, "GET", path, "")
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("export: %d %s", w.Code, w.Body)
	}
	files := unzip(t, w.Body.Bytes())
	all := files["customer.json"] + files["activity.csv"] + files["history.json"] + files["backup-copies.json"]
	for _, want := range []string{`"Customer A"`, `"anna"`, `"vera"`, c.mine, "copy aa11", "Connector connected"} {
		if !strings.Contains(all, want) {
			t.Errorf("%q is missing", want)
		}
	}
	for _, secret := range []string{`"bert"`, c.other, c.free, "boss", "10.9.8.7", "secret-other-copy", "token_hash", "password", "Moved from"} {
		if strings.Contains(all, secret) {
			t.Errorf("%q is in the export", secret)
		}
	}
	if len(files) != 4 {
		t.Errorf("%d files", len(files))
	}
	w = c.sure(c.boss, "GET", path+"?copies=1", "")
	found := false
	for name, content := range unzip(t, w.Body.Bytes()) {
		found = found || strings.HasPrefix(name, "backups/"+c.mine+"/") && content == "the backup of A"
	}
	if !found {
		t.Error("the copy is not in it")
	}
}

func TestCustomerErase(t *testing.T) {
	c := newCustomers(t)
	// moved was A's before it became B's; what is from then goes too.
	moved := addHome(c.m, "Moved house", "app", c.a)
	c.m.addEvent(Event{Level: "info", InstID: moved, Text: "Updated: what A had"})
	c.copyFile(t, moved, "01d0", "of A")
	c.m.history.addOnline(moved, time.Now(), true, time.Minute)
	if w := c.as(c.boss, "PATCH", "/api/instances/"+moved, `{"group":"`+c.b+`"}`); w.Code != 200 {
		t.Fatalf("move: %d %s", w.Code, w.Body)
	}
	c.m.addEvent(Event{Level: "info", InstID: moved, Text: "Updated: what B has"})
	c.copyFile(t, c.mine, "aa11", "of A")
	stripped := addCustomerUser(t, c.m, "gone", c.a, "view")
	_ = c.m.store.Update(func(d *Data) error {
		u := d.userByID(stripped.ID)
		u.Access, u.LeftCustomer = nil, c.a
		return nil
	})

	path := "/api/groups/" + c.a
	if w := c.as(c.boss, "DELETE", path, `{"erase":true}`); w.Code != 403 || len(c.instance(c.mine).ID) == 0 {
		t.Fatalf("erased without confirming: %d %s", w.Code, w.Body)
	}
	if w := c.sure(c.boss, "DELETE", path, `{"erase":true}`); w.Code != 200 {
		t.Fatalf("erase: %d %s", w.Code, w.Body)
	}
	if c.instance(c.mine).ID != "" {
		t.Error("the home is still there")
	}
	if _, err := os.Stat(c.m.copyDir(c.mine)); !os.IsNotExist(err) {
		t.Error("its copies are still on disk")
	}
	if len(c.m.history.get(c.mine).Days) != 0 {
		t.Error("its history is still there")
	}
	if c.instance(moved).Group != c.b || len(c.m.copiesOf(moved)) != 0 || len(c.m.history.get(moved).Days) != 0 {
		t.Error("what A left on the moved home is still there")
	}
	if _, err := os.Stat(filepath.Join(c.m.copyDir(moved), "01d0.tar")); !os.IsNotExist(err) {
		t.Error("the old copy is still on disk")
	}
	if n := c.m.countEvents(func(e Event) bool { return e.Customer == c.a }); n != 0 {
		t.Errorf("%d lines of A are left", n)
	}
	raw, err := os.ReadFile(filepath.Join(c.m.cfg.DataDir, fileEvents))
	if err != nil || strings.Contains(string(raw), "what A had") || !strings.Contains(string(raw), "what B has") {
		t.Errorf("events.json: %v", err)
	}
	for _, u := range []*User{c.anna, c.vera, stripped} {
		if c.user(u.ID).ID != "" {
			t.Errorf("%s is still there", u.Username)
		}
	}
	if c.user(c.bert.ID).ID == "" || c.instance(c.other).ID == "" {
		t.Error("B lost something")
	}
}

func TestCustomerHomesGetAddressesOfTheirOwn(t *testing.T) {
	d := &Data{Instances: []*Instance{{ID: "1", Name: "Oma", OpenName: "oma"}}, RetiredNames: []string{"opa"}}
	label := regexp.MustCompile(`^(oma|opa)-[a-z][a-z0-9]{3}$`)
	for _, name := range []string{"Oma", "Opa"} {
		if got := openName(d, &Instance{Name: name, Group: "g"}); !label.MatchString(got) {
			t.Errorf("a customer's %s is at %q", name, got)
		}
	}
	if got := openName(d, &Instance{Name: "Oma"}); got != "oma-2" {
		t.Errorf("a home of no customer is at %q", got)
	}
}

func TestParentDomainCookies(t *testing.T) {
	r, _ := http.NewRequest("GET", "http://x/lovelace/home", nil)
	r.Header.Set("Cookie", "evil=1; evil=2; __Host-keep=3; "+openCookiePlain+"=4")
	h := http.Header{}
	expireParentCookies(h, r, "ha.example.com", true)
	got := h.Values("Set-Cookie")
	for _, want := range []string{"evil=; Domain=ha.example.com; Path=/; Max-Age=0; Secure", "evil=; Domain=ha.example.com; Path=/lovelace; Max-Age=0; Secure"} {
		if !slices.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	for _, line := range got {
		if !strings.HasPrefix(line, "evil=;") {
			t.Errorf("also expired: %s", line)
		}
	}
	many := []string{}
	for i := range 100 {
		many = append(many, "c"+itoa(i)+"=1")
	}
	r.Header.Set("Cookie", strings.Join(many, "; "))
	h = http.Header{}
	expireParentCookies(h, r, "ha.example.com", false)
	if n := len(h.Values("Set-Cookie")); n != maxExpired {
		t.Errorf("%d headers", n)
	}

	// Off until an admin switches it on.
	c := newCustomers(t)
	on := func() (on bool) {
		c.m.store.View(func(d *Data) { on = d.OpenTidyCookies })
		return on
	}
	if on() {
		t.Fatal("on from the start")
	}
	if w := c.sure(c.boss, "PUT", "/api/settings/open", `{"domain":"ha.example.com","tidy_cookies":true}`); w.Code != 200 || !on() {
		t.Fatalf("switch on: %d %s", w.Code, w.Body)
	}
	if w := c.sure(c.boss, "PUT", "/api/settings/open", `{"domain":"ha.example.com"}`); w.Code != 200 || !on() {
		t.Fatalf("left out: %d %s", w.Code, w.Body)
	}
}

func TestExportHasNoNameGivenAfterTheHomeLeft(t *testing.T) {
	c := newCustomers(t)
	for _, body := range []string{`{"group":"` + c.b + `","name":"Given on leaving"}`, `{"name":"Secret Newowner 12 Main St"}`} {
		if w := c.as(c.boss, "PATCH", "/api/instances/"+c.mine, body); w.Code != 200 {
			t.Fatalf("%s: %d %s", body, w.Code, w.Body)
		}
	}
	w := c.sure(c.boss, "GET", "/api/groups/"+c.a+"/export", "")
	if w.Code != 200 {
		t.Fatalf("export: %d %s", w.Code, w.Body)
	}
	files := unzip(t, w.Body.Bytes())
	all := files["customer.json"] + files["activity.csv"]
	for _, later := range []string{"Given on leaving", "Secret Newowner"} {
		if strings.Contains(all, later) {
			t.Errorf("%q is in the export", later)
		}
	}
	if !strings.Contains(files["customer.json"], `"name": "My house"`) {
		t.Error("the name it had is missing: " + files["customer.json"])
	}
}
