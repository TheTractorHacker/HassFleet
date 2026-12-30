package manager

// Tests that try to cross the line between customers, and between a customer
// and the staff.

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
)

// customers is a manager with two customers, a home each, one home of no
// customer, and accounts of all kinds.
type customers struct {
	m                    *Manager
	h                    http.Handler
	a, b                 string // customer IDs
	mine, other, free    string // instance IDs: of a, of b, of none
	boss, tech           *User  // staff: an admin and someone who manages b
	anna, vera, bert     *User  // customer accounts: a update, a view, b view
	invite               string // an open invite's ID
	otherCopy, otherName string
}

func addGroup(m *Manager, name string) string {
	g := &Group{ID: randomToken(9), Name: name, Created: time.Now()}
	_ = m.store.Update(func(d *Data) error { d.Groups = append(d.Groups, g); return nil })
	return g.ID
}

// addHome adds an instance of a customer that has been there from the start.
func addHome(m *Manager, name, mode, group string) string {
	in := &Instance{ID: randomToken(9), Name: name, Mode: mode, Created: time.Now().Add(-90 * 24 * time.Hour).UTC(), Group: group, Enrolled: true}
	if group != "" {
		in.GroupSince = &in.Created
	}
	if mode == "direct" {
		in.URL, in.EncToken = "http://127.0.0.1:1", m.store.seal("a-token")
	}
	_ = m.store.Update(func(d *Data) error { d.Instances = append(d.Instances, in); return nil })
	return in.ID
}

func addCustomerUser(t *testing.T, m *Manager, name, group, level string) *User {
	t.Helper()
	u := addUser(t, m, name, roleCustomer, true)
	_ = m.store.Update(func(d *Data) error {
		d.userByID(u.ID).Access = []Grant{{Group: group, Level: level}}
		return nil
	})
	return u
}

// secretStatus is a status full of what a customer is not to be told.
func secretStatus() *ha.Status {
	lines := []ha.LogEntry{{Level: "ERROR", Logger: "x", Message: "secret-log-line from 10.9.8.7"}}
	when := time.Now().Add(-time.Hour)
	return &ha.Status{
		Version: "2026.12.1", LocationName: "Home", InstallType: "Home Assistant OS",
		ExternalURL: "https://ext.secret.example", InternalURL: "http://10.9.8.7:8123", RemoteURL: "https://secret.ui.nabu.casa", LocalURL: "http://homeassistant.local:8123",
		User: "secret-token-user", Warnings: []string{"secret-warning"}, NotAdmin: true,
		Updates:       []ha.Update{{EntityID: "update.core", Title: "Core", Installed: "1", Latest: "2", DeviceURL: "http://10.9.8.7", ReleaseURL: "http://10.9.8.7/notes"}},
		Issues:        []ha.Issue{{Domain: "x", IssueID: "i", Title: "Broken", Description: "cannot reach http://10.9.8.7/api and fe80::1234", LearnMoreURL: "http://nas.local/help", Logs: lines}},
		FailedEntries: []ha.FailedEntry{{EntryID: "e", Domain: "shelly", Title: "Shelly 10.9.8.7", State: "setup_retry", Reason: "no answer from 10.9.8.7:80", Logs: lines}},
		Backup:        ha.BackupInfo{Available: true, LastBackup: &when, LastFailed: "upload to http://10.9.8.7 failed"},
		Host:          &ha.HostInfo{Hostname: "secret-hostname", DiskTotal: 100, DiskUsed: 10},
		Health:        &ha.Health{LowBattery: []ha.Battery{{Name: "Sensor 10.9.8.7", Level: 5}}},
		Log:           &ha.LogSummary{Errors: 1, Recent: lines},
	}
}

func newCustomers(t *testing.T) *customers {
	t.Helper()
	m := newTestManager(t)
	c := &customers{m: m, h: m.Handler(), otherName: "Other house"}
	c.a, c.b = addGroup(m, "Customer A"), addGroup(m, "Customer B")
	c.mine = addHome(m, "My house", "app", c.a)
	c.other = addHome(m, c.otherName, "app", c.b)
	c.free = addHome(m, "Nobody's shed", "app", "")
	c.boss = addUser(t, m, "boss", "admin", true)
	c.tech = addUser(t, m, "tech", "user", true)
	_ = m.store.Update(func(d *Data) error {
		d.userByID(c.tech.ID).Access = []Grant{{Group: c.b, Level: "manage"}, {Group: c.a, Level: "manage"}}
		d.OpenDomain = "ha.example.com"
		iv := &Invite{ID: "invite1", TokenHash: "x", Role: "user", ByID: c.boss.ID, By: "boss", Expires: time.Now().Add(time.Hour)}
		d.Invites, c.invite = append(d.Invites, iv), iv.ID
		return nil
	})
	c.anna = addCustomerUser(t, m, "anna", c.a, "update")
	c.vera = addCustomerUser(t, m, "vera", c.a, "view")
	c.bert = addCustomerUser(t, m, "bert", c.b, "view")

	m.mu.Lock()
	for _, id := range []string{c.mine, c.other, c.free} {
		l := m.getLive(id)
		l.status, l.lastOK, l.remote, l.hostname = secretStatus(), time.Now(), "10.9.8.7:5555", "secret-hostname"
		l.connectorVersion, l.lastError = "9.9.9-secret", "dial tcp 10.9.8.7:8123: refused"
	}
	c.otherCopy = "deadbeef"
	m.copies[c.other] = []Copy{{ID: c.otherCopy, Name: "secret-other-copy", Date: time.Now(), CopiedAt: time.Now()}}
	m.mu.Unlock()

	// What happened, by staff and by itself.
	for _, id := range []string{c.mine, c.other, c.free} {
		for _, text := range []string{"Connector connected from 10.9.8.7:5555", "New connection key made", "Access token replaced",
			"Address changed to http://10.9.8.7:8123", "Moved from \"Customer B\" to \"Customer A\"", "Renamed from \"Other house\"",
			"Home Assistant address set to http://10.9.8.7", "Backup copy downloaded: 1 Jan", "Backup not made: Get http://10.9.8.7: refused",
			"Update failed: dial tcp 10.9.8.7:80", "Integration Shelly 10.9.8.7 failed to set up (setup retry): no answer from secret-hostname",
			"Restart Home Assistant"} {
			m.addEvent(Event{Level: "info", InstID: id, Text: text, User: "boss", UserID: c.boss.ID, IP: "10.9.8.7"})
		}
		m.history.addOnline(id, time.Now(), true, time.Minute)
	}
	m.addEvent(Event{Level: "info", Text: "Rights of \"anna\" changed (customer)", User: "boss", UserID: c.boss.ID, IP: "10.9.8.7"})
	m.addEvent(Event{Level: "info", Text: "Account created with an invite from boss", User: "anna", UserID: c.anna.ID, IP: "10.9.8.7"})
	m.addEvent(Event{Level: "info", Text: "Logged in", User: "vera", UserID: c.vera.ID, IP: "10.9.8.7"})
	m.addEvent(Event{Level: "info", Text: "Logged in", User: "bert", UserID: c.bert.ID, IP: "10.9.8.7"})
	return c
}

// as sends a request signed in as u, or signed out when u is nil.
func (c *customers) as(u *User, method, path, body string) *httptest.ResponseRecorder {
	if u == nil {
		return from(c.h, "192.0.2.1", method, path, body)
	}
	return from(c.h, "192.0.2.1", method, path, body, "Cookie", cookieOf(c.m, u, stateFull))
}

// sure is as for someone who has just confirmed it is them.
func (c *customers) sure(u *User, method, path, body string) *httptest.ResponseRecorder {
	cookie := cookieOf(c.m, u, stateFull)
	unlockSession(c.m, cookie)
	return from(c.h, "192.0.2.1", method, path, body, "Cookie", cookie)
}

func (c *customers) data(t *testing.T) string {
	t.Helper()
	var raw []byte
	c.m.store.View(func(d *Data) { raw, _ = json.Marshal(d) })
	return string(raw)
}

func errorOf(w *httptest.ResponseRecorder) string {
	var out struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return out.Error
}

// routeDecisions says for every route who it is for: "open" needs no sign-in
// (it has checks of its own), "own" may be called by a customer and only
// reaches what is theirs, "staff" is closed to customers. A new route needs a
// line here.
var routeDecisions = map[string]string{
	"GET /":                          "open",
	"GET /api/state":                 "open",
	"POST /api/setup/admin":          "open",
	"POST /api/setup/restore":        "open",
	"POST /api/login":                "open",
	"POST /api/login/mfa":            "open",
	"POST /api/login/passkey/begin":  "open",
	"POST /api/login/passkey/finish": "open",
	"POST /api/logout":               "open",
	"POST /api/2fa/begin":            "open",
	"POST /api/2fa/confirm":          "open",
	"POST /api/invite/check":         "open",
	"POST /api/invite/accept":        "open",
	"GET /connect":                   "open",
	"GET /api/sso/start":             "open",
	"GET /api/sso/callback":          "open",
	"GET /brand.css":                 "open",
	"GET /brand/logo.png":            "open",
	"GET /brand/icon.svg":            "open",

	"GET /api/security":                "own",
	"POST /api/security/recovery":      "own",
	"POST /api/security/logout-others": "own",
	"POST /api/security/logout-all":    "own",
	"POST /api/passkeys/begin":         "own",
	"POST /api/passkeys/finish":        "own",
	"DELETE /api/passkeys/{id}":        "own",
	"POST /api/password":               "own",
	"POST /api/sso/link":               "own",
	"DELETE /api/sso/link":             "own",
	"GET /api/groups":                  "own",
	"GET /api/events":                  "own",
	"GET /api/instances":               "own",
	"GET /api/instances/{id}":          "own",
	"GET /api/instances/{id}/history":  "own",
	"POST /api/instances/{id}/open":    "own",
	"POST /api/instances/{id}/install": "own",
	"POST /api/instances/{id}/skip":    "own",
	"POST /api/marketplace/accept":     "own",
	"POST /api/instances/{id}/refresh": "own",
	"POST /api/instances/{id}/backup":  "own",
	"POST /api/backup":                 "own",

	"POST /api/setup/address":                   "staff",
	"POST /api/setup/finish":                    "staff",
	"GET /api/settings":                         "staff",
	"PUT /api/settings":                         "staff",
	"PUT /api/settings/open":                    "staff",
	"POST /api/self-backup":                     "staff",
	"GET /api/notify":                           "staff",
	"PUT /api/notify":                           "staff",
	"POST /api/notify/test":                     "staff",
	"PUT /api/notify/weekly":                    "staff",
	"POST /api/notify/weekly":                   "staff",
	"GET /api/notify/services":                  "staff",
	"GET /api/users":                            "staff",
	"PATCH /api/users/{id}":                     "staff",
	"DELETE /api/users/{id}":                    "staff",
	"POST /api/users/{id}/reset":                "staff",
	"POST /api/invites":                         "staff",
	"DELETE /api/invites/{id}":                  "staff",
	"POST /api/groups":                          "staff",
	"PATCH /api/groups/{id}":                    "staff",
	"DELETE /api/groups/{id}":                   "staff",
	"GET /api/groups/{id}/export":               "staff",
	"POST /api/instances":                       "staff",
	"PATCH /api/instances/{id}":                 "staff",
	"PUT /api/instances/{id}/token":             "staff",
	"POST /api/instances/{id}/restart":          "staff",
	"POST /api/restart":                         "staff",
	"PUT /api/instances/{id}/copy-backups":      "staff",
	"GET /api/instances/{id}/copies/{backup}":   "staff",
	"GET /api/instances/{id}/logs":              "staff",
	"PUT /api/instances/{id}/open":              "staff",
	"DELETE /api/instances/{id}/open":           "staff",
	"DELETE /api/instances/{id}":                "staff",
	"POST /api/security/confirm":                "staff",
	"POST /api/security/confirm/passkey/begin":  "staff",
	"POST /api/security/confirm/passkey/finish": "staff",
	"POST /api/instances/{id}/key":              "staff",
	"GET /api/settings/sso":                     "staff",
	"PUT /api/settings/sso":                     "staff",
	"POST /api/settings/sso/test":               "staff",
	"GET /api/settings/brand":                   "staff",
	"PUT /api/settings/brand":                   "staff",
	"DELETE /api/settings/brand":                "staff",
	"GET /api/settings/brand/preview":           "staff",
	"PUT /api/users/{id}/disabled":              "staff",
	"POST /api/users/{id}/logout":               "staff",
	"PUT /api/settings/https":                   "staff",
	"GET /api/security-log":                     "staff",
	"POST /api/instances/{id}/revoke":           "staff",
}

// targets fills in the path of a route with things a customer of a might try.
func (c *customers) targets(path string) []string {
	var ids []string
	switch {
	case strings.HasPrefix(path, "/api/instances/{id}"):
		ids = []string{c.mine, c.other, c.free}
	case strings.HasPrefix(path, "/api/users/{id}"):
		ids = []string{c.anna.ID, c.bert.ID, c.boss.ID}
	case strings.HasPrefix(path, "/api/groups/{id}"):
		ids = []string{c.a, c.b}
	case strings.HasPrefix(path, "/api/invites/{id}"):
		ids = []string{c.invite}
	case strings.Contains(path, "{id}"):
		ids = []string{"x"}
	default:
		return []string{path}
	}
	var out []string
	for _, id := range ids {
		out = append(out, strings.ReplaceAll(strings.ReplaceAll(path, "{id}", id), "{backup}", c.otherCopy))
	}
	return out
}

// routeBody is a request body that gets as far as the check of who may.
func (c *customers) routeBody(id string) string {
	return `{"kind":"auto","ids":["` + id + `"],"entity_ids":["update.core"],"on":true,"name":"Taken over","group":"` + c.a +
		`","role":"admin","url":"http://127.0.0.1:1","token":"t","password":"` + testPassword + `","code":"` + nowCode() + `"}`
}

func TestEveryRouteHasADecision(t *testing.T) {
	c := newCustomers(t)
	seen := map[string]bool{}
	for _, rt := range c.m.routes() {
		seen[rt.pattern] = true
		decision := routeDecisions[rt.pattern]
		if decision == "" {
			t.Errorf("%s: no decision whether customers may call it", rt.pattern)
		}
		if (decision == "own") != customerRoutes[rt.pattern] {
			t.Errorf("%s: decided %q, in customerRoutes: %v", rt.pattern, decision, customerRoutes[rt.pattern])
		}
	}
	for p := range routeDecisions {
		if !seen[p] {
			t.Errorf("%s: decided but no route", p)
		}
	}
	for p := range customerRoutes {
		if !seen[p] {
			t.Errorf("%s: in customerRoutes but no route", p)
		}
	}
	// The table is the whole mux: nothing else registers on it.
	files, _ := filepath.Glob("*.go")
	n := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		n += len(regexp.MustCompile(`\.Handle(Func)?\(`).FindAll(src, -1))
	}
	if n != 1 {
		t.Errorf("%d places register routes; all routes belong in routes()", n)
	}
}

func TestCustomerCannotCrossOnAnyRoute(t *testing.T) {
	c := newCustomers(t)
	each := func(decision string, fn func(pattern, method, path string)) {
		for _, rt := range c.m.routes() {
			if routeDecisions[rt.pattern] != decision {
				continue
			}
			method, path, _ := strings.Cut(rt.pattern, " ")
			for _, p := range c.targets(path) {
				fn(rt.pattern, method, p)
			}
		}
	}
	// Signed out, nothing that needs a sign-in answers.
	for _, decision := range []string{"own", "staff"} {
		each(decision, func(pattern, method, path string) {
			if w := c.as(nil, method, path, c.routeBody(c.mine)); w.Code != 401 {
				t.Errorf("signed out %s %s: %d", method, path, w.Code)
			}
		})
	}

	before, events := c.data(t), c.m.countEvents(func(Event) bool { return true })
	each("staff", func(pattern, method, path string) {
		for _, u := range []*User{c.anna, c.vera} {
			if w := c.as(u, method, path, c.routeBody(c.mine)); w.Code != 403 || errorOf(w) != errStaffOnly {
				t.Errorf("%s as %s: %d %s", path, u.Username, w.Code, w.Body)
			}
		}
	})
	if c.data(t) != before || c.m.countEvents(func(Event) bool { return true }) != events {
		t.Fatal("a refused request changed something")
	}

	// What they may call reaches only their own.
	each("own", func(pattern, method, path string) {
		foreign := strings.Contains(path, c.other) || strings.Contains(path, c.free)
		query := ""
		if strings.HasSuffix(path, "/history") {
			query = "?range=7d"
		}
		for _, u := range []*User{c.anna, c.vera} {
			switch {
			case pattern == "POST /api/backup" || pattern == "POST /api/marketplace/accept":
				for _, ids := range []string{c.other, c.free, c.mine + `","` + c.other, "nothing"} {
					if w := c.as(u, method, path, c.routeBody(ids)); w.Code != 403 {
						t.Errorf("backup of %s as %s: %d %s", ids, u.Username, w.Code, w.Body)
					}
				}
			case foreign:
				if w := c.as(u, method, path+query, c.routeBody(c.mine)); w.Code != 404 {
					t.Errorf("%s %s as %s: %d %s", method, path, u.Username, w.Code, w.Body)
				}
			default:
				w := c.as(u, method, path+query, "{}")
				if errorOf(w) == errStaffOnly || w.Code == 401 {
					t.Errorf("%s %s as %s is closed: %d %s", method, path, u.Username, w.Code, w.Body)
				}
			}
		}
	})
	if c.data(t) != before {
		t.Fatal("trying changed the data")
	}
	c.m.mu.Lock()
	defer c.m.mu.Unlock()
	for _, id := range []string{c.other, c.free} {
		if l := c.m.live[id]; l.backupQueued || l.restartQueued || l.installing > 0 || !l.updating.IsZero() {
			t.Error("something was started on another's instance")
		}
	}
}

var anIP = regexp.MustCompile(`\b\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}\b|fe80::`)

func TestCustomerIsToldOnlyTheirOwn(t *testing.T) {
	c := newCustomers(t)
	forbidden := []string{"Customer B", c.otherName, c.other, c.free, c.b, "Nobody", "boss", "tech", "bert", "secret", "9.9.9", "Moved from", "Renamed",
		"connection key", "Access token", "nas.local", "homeassistant.local", "127.0.0.1", `"url"`, "open_url", "token_hash"}
	for _, path := range []string{"/api/state", "/api/groups", "/api/events", "/api/instances", "/api/instances/" + c.mine,
		"/api/instances/" + c.mine + "/history?range=30d", "/api/security"} {
		w := c.as(c.anna, "GET", path, "")
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		body := w.Body.String()
		for _, f := range forbidden {
			if strings.Contains(body, f) {
				t.Errorf("%s tells %q: %s", path, f, body)
			}
		}
		if ip := anIP.FindString(body); ip != "" {
			t.Errorf("%s tells an address %q: %s", path, ip, body)
		}
	}

	var list []instanceView
	_ = json.Unmarshal(c.as(c.anna, "GET", "/api/instances", "").Body.Bytes(), &list)
	if len(list) != 1 || list[0].ID != c.mine || list[0].Access != "update" || list[0].Status == nil || len(list[0].Status.Updates) != 1 ||
		list[0].Status.Version != "2026.12.1" || list[0].LastError == "" {
		t.Fatalf("own instances: %+v", list)
	}
	// The staff still see it all, and the status kept is untouched.
	full := c.as(c.tech, "GET", "/api/instances/"+c.mine, "").Body.String()
	for _, f := range []string{"secret-token-user", "secret-log-line", "10.9.8.7", "secret-hostname", "secret-warning"} {
		if !strings.Contains(full, f) {
			t.Errorf("staff no longer see %q", f)
		}
	}

	var events []Event
	_ = json.Unmarshal(c.as(c.anna, "GET", "/api/events", "").Body.Bytes(), &events)
	var texts []string
	for _, e := range events {
		texts = append(texts, e.Text+" / "+e.User)
		if e.IP != "" || e.UserID != "" && e.UserID != c.anna.ID {
			t.Errorf("event with another's details: %+v", e)
		}
	}
	for _, want := range []string{"Connector connected / IT team", "Backup not made / IT team", "Update failed / IT team", "Restart Home Assistant / IT team",
		"Integration Shelly … failed to set up (setup retry) / IT team", "Account created with an invite from the IT team / anna"} {
		if !slices.Contains(texts, want) {
			t.Errorf("no %q in %q", want, texts)
		}
	}
	// Colleagues' own sign-ins stay theirs.
	if slices.ContainsFunc(texts, func(s string) bool { return strings.HasPrefix(s, "Logged in") }) {
		t.Errorf("a colleague's sign-in is shown: %q", texts)
	}
	// Events of before lines said whose they were are not shown.
	_ = c.m.store.Update(func(*Data) error { return nil })
	c.m.mu.Lock()
	for i := range c.m.events {
		c.m.events[i].Customer = ""
	}
	c.m.mu.Unlock()
	if got := strings.TrimSpace(c.as(c.anna, "GET", "/api/events", "").Body.String()); got != "[]" {
		t.Errorf("events without a stamp: %s", got)
	}

	var state struct {
		User map[string]any
		SSO  map[string]any
	}
	raw := c.as(c.anna, "GET", "/api/state", "").Body.String()
	_ = json.Unmarshal([]byte(raw), &state)
	cust, _ := state.User["customer"].(map[string]any)
	if state.User["role"] != "customer" || state.User["level"] != "update" || cust["id"] != c.a || cust["name"] != "Customer A" || state.SSO["enabled"] != false {
		t.Errorf("state: %s", raw)
	}
	for _, f := range []string{"fingerprint", "control_port", "public_address"} {
		if strings.Contains(raw, f) {
			t.Errorf("state tells %q", f)
		}
		if !strings.Contains(c.as(c.tech, "GET", "/api/state", "").Body.String(), f) {
			t.Errorf("staff miss %q", f)
		}
	}
	if !strings.Contains(c.as(nil, "GET", "/api/state", "").Body.String(), `"sso":{"enabled":false,"label":""}`) {
		t.Error("no sso in the state when signed out")
	}
}

func TestCustomerLevels(t *testing.T) {
	c := newCustomers(t)
	for _, action := range []string{"install", "skip", "refresh", "backup"} {
		path := "/api/instances/" + c.mine + "/" + action
		if w := c.as(c.vera, "POST", path, c.routeBody(c.mine)); w.Code != 403 {
			t.Errorf("%s at view: %d %s", action, w.Code, w.Body)
		}
		if w := c.as(c.anna, "POST", path, c.routeBody(c.mine)); w.Code == 403 || w.Code == 404 {
			t.Errorf("%s at update: %d %s", action, w.Code, w.Body)
		}
	}
	// Data that gives a customer account more than one right on its customer
	// gives it no more.
	for name, tc := range map[string]struct {
		access []Grant
		mine   int
	}{
		"manage":          {[]Grant{{Group: c.a, Level: "manage"}}, lvlUpdate},
		"an instance":     {[]Grant{{Instance: c.other, Level: "manage"}}, lvlNone},
		"two customers":   {[]Grant{{Group: c.a, Level: "view"}, {Group: c.b, Level: "view"}}, lvlNone},
		"group and other": {[]Grant{{Group: c.a, Instance: c.other, Level: "view"}}, lvlNone},
		"none":            {nil, lvlNone},
	} {
		c.m.store.View(func(d *Data) {
			u := &User{ID: "x", Role: roleCustomer, Access: tc.access}
			if got := d.level(u, d.instance(c.mine)); got != tc.mine {
				t.Errorf("%s: level %d on the own home, want %d", name, got, tc.mine)
			}
			if got := d.level(u, d.instance(c.other)); got != lvlNone {
				t.Errorf("%s: level %d on another's home", name, got)
			}
			if got := d.level(u, d.instance(c.free)); got != lvlNone {
				t.Errorf("%s: level %d on a home of nobody", name, got)
			}
			if mayAddTo(d, u, c.a) {
				t.Errorf("%s: may add instances", name)
			}
		})
	}
}

// What Home Assistant says when an action fails can name addresses.
func TestCustomerIsNotToldErrorsFromOutside(t *testing.T) {
	c := newCustomers(t)
	id := addHome(c.m, "Direct house", "direct", c.a)
	body := `{"entity_ids":["update.core"]}`
	if w := c.as(c.anna, "POST", "/api/instances/"+id+"/skip", body); w.Code != 400 || !strings.Contains(w.Body.String(), "ask your IT team") {
		t.Errorf("customer: %d %s", w.Code, w.Body)
	}
	if w := c.as(c.tech, "POST", "/api/instances/"+id+"/skip", body); w.Code != 400 || !strings.Contains(w.Body.String(), "could not reach Home Assistant") {
		t.Errorf("staff: %d %s", w.Code, w.Body)
	}
}

func TestCustomerSettings(t *testing.T) {
	c := newCustomers(t)
	_ = c.m.store.Update(func(d *Data) error { d.SSO = &SSOSettings{AdminGroup: "fleet-admins"}; return nil })
	w := c.sure(c.boss, "POST", "/api/groups", `{"name":"Jansen","external_id":"crm-7","sso_group":"jansen","sso_level":"update","allow_open":true,"alert_emails":["Jan <jan@example.com>","JAN@example.com"," "]}`)
	var made struct {
		ID          string
		ExternalID  string   `json:"external_id"`
		SSOLevel    string   `json:"sso_level"`
		AlertEmails []string `json:"alert_emails"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &made)
	if w.Code != 200 || made.ExternalID != "crm-7" || made.SSOLevel != "update" || !slices.Equal(made.AlertEmails, []string{"jan@example.com"}) {
		t.Fatalf("add: %d %s", w.Code, w.Body)
	}
	for _, bad := range []string{
		`{"name":"jansen"}`, `{"name":""}`, `{"external_id":"crm-7","name":"X"}`, `{"name":"X","sso_group":"Jansen"}`,
		`{"name":"X","sso_group":"Fleet-Admins"}`, `{"name":"X","sso_level":"manage"}`, `{"name":"X","alert_emails":["not an address"]}`, `{}`,
	} {
		if w := c.as(c.boss, "POST", "/api/groups", bad); w.Code != 400 {
			t.Errorf("add %s: %d %s", bad, w.Code, w.Body)
		}
	}
	for _, bad := range []string{`{"external_id":"crm-7"}`, `{"sso_group":"jansen"}`, `{"name":"Jansen"}`, `{"sso_group":"fleet-admins"}`, `{"name":"Renamed","sso_level":"admin"}`} {
		if w := c.as(c.boss, "PATCH", "/api/groups/"+c.a, bad); w.Code != 400 {
			t.Errorf("patch %s: %d %s", bad, w.Code, w.Body)
		}
	}
	// A change that is refused leaves nothing behind, and one field leaves
	// the others.
	if w := c.as(c.boss, "PATCH", "/api/groups/"+made.ID, `{"allow_open":false}`); w.Code != 200 {
		t.Fatalf("patch: %d %s", w.Code, w.Body)
	}
	c.m.store.View(func(d *Data) {
		if g := d.group(made.ID); g.Name != "Jansen" || g.AllowOpen || g.ExternalID != "crm-7" || g.SSOGroup != "jansen" || g.SSOLevel != "update" || len(g.AlertEmails) != 1 {
			t.Errorf("after one field: %+v", g)
		}
		if g := d.group(c.a); g.Name != "Customer A" {
			t.Errorf("a refused change was made: %+v", g)
		}
	})
	// Only admins are told the settings.
	for u, want := range map[*User]bool{c.boss: true, c.tech: false, c.anna: false} {
		body := c.as(u, "GET", "/api/groups", "").Body.String()
		if got := strings.Contains(body, "sso_group") || strings.Contains(body, "alert_emails") || strings.Contains(body, "external_id") || strings.Contains(body, "allow_open"); got != want {
			t.Errorf("%s is told settings: %v (%s)", u.Username, got, body)
		}
	}
}

func TestCustomerAccounts(t *testing.T) {
	c := newCustomers(t)
	for _, bad := range []string{
		`{"role":"customer"}`, `{"role":"customer","customer":"nothing"}`, `{"role":"customer","customer":"` + c.a + `","level":"manage"}`,
		`{"role":"customer","customer":"` + c.a + `","access":[{"instance":"` + c.other + `","level":"view"}]}`,
	} {
		if w := c.as(c.boss, "POST", "/api/invites", bad); w.Code != 400 {
			t.Errorf("invite %s: %d %s", bad, w.Code, w.Body)
		}
		if w := c.as(c.boss, "PATCH", "/api/users/"+c.tech.ID, bad); w.Code != 400 {
			t.Errorf("change %s: %d %s", bad, w.Code, w.Body)
		}
	}
	invite := func(customer string) string {
		var out struct{ Token string }
		w := c.as(c.boss, "POST", "/api/invites", `{"role":"customer","customer":"`+customer+`","level":"update"}`)
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		if w.Code != 200 || out.Token == "" {
			t.Fatalf("invite: %d %s", w.Code, w.Body)
		}
		return out.Token
	}
	token := invite(c.a)
	if body := c.as(c.boss, "GET", "/api/users", "").Body.String(); !strings.Contains(body, `"customer":"`+c.a+`","level":"update"`) || !strings.Contains(body, `"managed_by_sso":false`) || !strings.Contains(body, `"sso":false`) {
		t.Errorf("users and invites: %s", body)
	}
	if w := c.as(nil, "POST", "/api/invite/check", `{"token":"`+token+`"}`); w.Code != 200 || strings.Contains(w.Body.String(), "boss") || !strings.Contains(w.Body.String(), itTeam) {
		t.Errorf("check: %d %s", w.Code, w.Body)
	}
	if w := c.as(nil, "POST", "/api/invite/accept", `{"token":"`+token+`","username":"carl","password":"`+testPassword+`"}`); w.Code != 200 {
		t.Fatalf("accept: %d %s", w.Code, w.Body)
	}
	c.m.store.View(func(d *Data) {
		u := d.userByName("carl")
		if u == nil || u.Role != roleCustomer || !slices.Equal(u.Access, []Grant{{Group: c.a, Level: "update"}}) {
			t.Errorf("account: %+v", u)
		}
	})

	// Staff who become a customer lose what they had.
	if w := c.sure(c.boss, "PATCH", "/api/users/"+c.tech.ID, `{"role":"customer","customer":"`+c.a+`"}`); w.Code != 200 {
		t.Fatalf("change: %d %s", w.Code, w.Body)
	}
	if w := c.as(c.tech, "GET", "/api/instances/"+c.other, ""); w.Code != 404 {
		t.Errorf("the old right is still there: %d", w.Code)
	}
	if w := c.as(c.boss, "PATCH", "/api/users/"+c.boss.ID, `{"role":"customer","customer":"`+c.a+`"}`); w.Code != 400 {
		t.Errorf("an admin made themselves a customer: %d", w.Code)
	}

	// Removing a customer takes its accounts and invites along.
	pending, sessions := invite(c.a), cookieOf(c.m, c.anna, stateFull)
	keep := invite(c.b)
	if w := c.sure(c.boss, "DELETE", "/api/groups/"+c.a, ""); w.Code != 200 {
		t.Fatalf("delete: %d %s", w.Code, w.Body)
	}
	if w := from(c.h, "192.0.2.1", "GET", "/api/instances", "", "Cookie", sessions); w.Code != 401 {
		t.Errorf("still signed in: %d %s", w.Code, w.Body)
	}
	if w := c.as(nil, "POST", "/api/invite/check", `{"token":"`+pending+`"}`); w.Code != 404 {
		t.Errorf("invite of a removed customer: %d", w.Code)
	}
	if w := c.as(nil, "POST", "/api/invite/check", `{"token":"`+keep+`"}`); w.Code != 200 {
		t.Errorf("invite of another customer: %d", w.Code)
	}
	c.m.store.View(func(d *Data) {
		for _, name := range []string{"anna", "vera", "carl", "tech"} {
			if d.userByName(name) != nil {
				t.Errorf("%s is still there", name)
			}
		}
		if d.userByName("bert") == nil || d.userByName("boss") == nil {
			t.Error("others were removed")
		}
		if in := d.instance(c.mine); in.Group != "" || in.GroupSince != nil {
			t.Errorf("home: %+v", in)
		}
	})
}

// A customer account reads as a user with one right on a group for an older
// HassFleet, and a link to one is kept the same way.
func TestCustomerDataIsNoMoreToOlderVersions(t *testing.T) {
	c := newCustomers(t)
	if w := c.as(c.boss, "POST", "/api/invites", `{"role":"customer","customer":"`+c.a+`"}`); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	c.m.store.View(func(d *Data) {
		iv := d.Invites[len(d.Invites)-1]
		u := d.userByID(c.vera.ID)
		for _, gs := range [][]Grant{iv.Access, u.Access} {
			if !slices.Equal(gs, []Grant{{Group: c.a, Level: "view"}}) {
				t.Errorf("rights: %+v", gs)
			}
		}
	})
}

func TestMovingAHome(t *testing.T) {
	c := newCustomers(t)
	old := time.Now().Add(-10 * 24 * time.Hour)
	c.m.history.addOnline(c.mine, old, false, time.Hour)
	_ = c.m.store.Update(func(d *Data) error {
		_, err := c.m.newCode(d, d.instance(c.mine), c.boss.ID)
		return err
	})
	ended := func() *openSession {
		s := &openSession{inst: c.mine, user: c.boss.ID, started: time.Now(), seen: time.Now()}
		s.ctx, s.end = context.WithCancel(context.Background())
		c.m.opener.mu.Lock()
		defer c.m.opener.mu.Unlock()
		c.m.opener.byKey["k"] = s
		c.m.opener.tickets["t"] = openTicket{inst: c.mine, expires: time.Now().Add(time.Minute)}
		return s
	}()
	var events []Event
	seen := func(u *User) (texts []string) {
		events = nil
		_ = json.Unmarshal(c.as(u, "GET", "/api/events", "").Body.Bytes(), &events)
		for _, e := range events {
			if e.InstID == c.mine {
				texts = append(texts, e.Text)
			}
		}
		return texts
	}
	if len(seen(c.anna)) == 0 || len(seen(c.bert)) != 0 {
		t.Fatal("before the move")
	}

	if w := c.as(c.boss, "PATCH", "/api/instances/"+c.mine, `{"group":"`+c.b+`"}`); w.Code != 200 {
		t.Fatalf("move: %d %s", w.Code, w.Body)
	}
	c.m.store.View(func(d *Data) {
		in := d.instance(c.mine)
		if in.CodeHash != "" || in.CodeBy != "" || !in.CodeExpires.IsZero() {
			t.Error("the connection key is still good")
		}
		if in.GroupSince == nil || time.Since(*in.GroupSince) > time.Minute {
			t.Errorf("since: %v", in.GroupSince)
		}
	})
	c.m.opener.mu.Lock()
	if len(c.m.opener.byKey) != 0 || len(c.m.opener.tickets) != 0 || ended.ctx.Err() == nil {
		t.Error("open sessions of the home were not ended")
	}
	c.m.opener.mu.Unlock()
	for _, path := range []string{"", "/history?range=30d"} {
		if w := c.as(c.anna, "GET", "/api/instances/"+c.mine+path, ""); w.Code != 404 {
			t.Errorf("the old customer still gets %q: %d", path, w.Code)
		}
	}
	if len(seen(c.anna)) != 0 {
		t.Errorf("the old customer still reads: %q", seen(c.anna))
	}
	if got := seen(c.bert); len(got) != 0 {
		t.Errorf("the new customer reads of before: %q", got)
	}
	var h historyView
	_ = json.Unmarshal(c.as(c.bert, "GET", "/api/instances/"+c.mine+"/history?range=30d", "").Body.Bytes(), &h)
	if h.Up != 0 || h.Down != 0 || len(h.Points) != 0 {
		t.Errorf("the new customer sees history of before: %+v", h)
	}
	_ = json.Unmarshal(c.as(c.boss, "GET", "/api/instances/"+c.mine+"/history?range=30d", "").Body.Bytes(), &h)
	if h.Up == 0 || h.Down == 0 {
		t.Errorf("staff lost history: %+v", h)
	}

	c.m.addEvent(Event{Level: "info", InstID: c.mine, Text: "A new backup was made"})
	if got := seen(c.bert); !slices.Equal(got, []string{"A new backup was made"}) {
		t.Errorf("the new customer reads %q", got)
	}
	// Back again: their own time is theirs, the other's is not.
	if w := c.as(c.boss, "PATCH", "/api/instances/"+c.mine, `{"group":"`+c.a+`"}`); w.Code != 200 {
		t.Fatalf("move back: %d", w.Code)
	}
	if got := seen(c.anna); len(got) == 0 || slices.Contains(got, "A new backup was made") {
		t.Errorf("back: %q", got)
	}
}

func TestCustomerHistory(t *testing.T) {
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	joined := time.Date(2026, 3, 10, 12, 30, 0, 500, time.UTC)
	hour := func(t time.Time) bucket { return bucket{T: t.Unix()} }
	s := series{
		Hours: []bucket{hour(joined.Truncate(time.Hour)), hour(joined.Truncate(time.Hour).Add(time.Hour))},
		Days:  []bucket{hour(time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)), hour(time.Date(2026, 3, 11, 0, 0, 0, 0, time.UTC))},
	}
	in := Instance{Created: created, Group: "g", GroupSince: &joined}
	if got := customerHistory(s, in); len(got.Hours) != 1 || len(got.Days) != 1 || got.Hours[0].T != s.Hours[1].T {
		t.Errorf("moved: %+v", got)
	}
	in.GroupSince = &created
	if got := customerHistory(s, in); len(got.Hours) != 2 || len(got.Days) != 2 {
		t.Errorf("from the start: %+v", got)
	}
	in.GroupSince = nil
	if got := customerHistory(s, in); len(got.Hours)+len(got.Days) != 0 {
		t.Errorf("not known: %+v", got)
	}
}

// Data of an older version does not say since when an instance has been in its
// group; it counts from now.
func TestGroupSinceOfOlderData(t *testing.T) {
	d := Data{Instances: []*Instance{{ID: "a", Group: "g", Created: time.Now().Add(-time.Hour)}, {ID: "b"}}}
	d.normalize()
	if s := d.Instances[0].GroupSince; s == nil || time.Since(*s) > time.Minute || d.Instances[1].GroupSince != nil {
		t.Errorf("%+v %+v", d.Instances[0], d.Instances[1])
	}
}

func TestCustomerOpens(t *testing.T) {
	f := newOpenFleet(t, true)
	a := addGroup(f.m, "Customer A")
	_ = f.m.store.Update(func(d *Data) error { d.instance(f.id).Group = a; return nil })
	anna := addCustomerUser(t, f.m, "anna", a, "view")
	as := apiClient{t, f.api.url, cookieOf(f.m, anna, stateFull)}
	view := func(c apiClient) (bool, string) {
		t.Helper()
		_, raw := c.get("/api/instances/" + f.id)
		var v instanceView
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatal(err, string(raw))
		}
		return v.CanOpen, v.OpenBlocker
	}
	blocked := func(c apiClient, want string) {
		t.Helper()
		if can, why := view(c); can != (want == "") || why != want {
			t.Errorf("blocker %q (can %v), want %q", why, can, want)
		}
	}
	blocked(f.api, "no_domain")
	f.on(t)
	// A customer's home gets letters of its own at the end of its address.
	in, _, _ := f.m.findInstance(f.id)
	if !strings.HasPrefix(in.OpenName, "thuis-zo-") {
		t.Fatal(in.OpenName)
	}
	f.base = "http://" + in.OpenName + ".ha.localhost"
	blocked(f.api, "")
	blocked(as, "not_allowed")
	if code, out := as.send("POST", "/api/instances/"+f.id+"/open", ""); code != 403 {
		t.Fatalf("opened without leave: %d %v", code, out)
	}
	if code, _ := f.api.send("PATCH", "/api/groups/"+a, `{"allow_open":true}`); code != 200 {
		t.Fatal("allow")
	}
	blocked(as, "")
	code, out := as.send("POST", "/api/instances/"+f.id+"/open", "")
	if code != 200 {
		t.Fatalf("ticket: %d %v", code, out)
	}
	b := newBrowser(t, f.addr)
	if code, body := b.enter(out["url"].(string)); code != 200 {
		t.Fatalf("enter: %d %s", code, body)
	}
	if code, body, _ := b.do("GET", f.base+"/", nil); code != 200 {
		t.Fatalf("page: %d %s", code, body)
	}
	ws, err := b.socket(f.base)
	if err != nil {
		t.Fatal(err)
	}
	// Why the home does not answer can name its network: not for a customer.
	f.fake.CloseClientConnections()
	f.fake.Listener.Close()
	f.m.opener.proxy.Transport.(*http.Transport).CloseIdleConnections()
	code, body, _ := b.do("GET", f.base+"/", nil, "Accept", "text/html")
	if code != 502 || !strings.Contains(body, "Your IT team can look into it") || strings.Contains(body, "127.0.0.1") {
		t.Errorf("home gone: %d %s", code, body)
	}
	if code, _ := f.api.send("PATCH", "/api/groups/"+a, `{"allow_open":false}`); code != 200 {
		t.Fatal("disallow")
	}
	if !closes(ws) {
		t.Error("the connection stays open")
	}
	if code, _, _ := b.do("GET", f.base+"/", nil); code == 200 {
		t.Error("the page still opens")
	}

	if code, _ := f.api.send("PUT", "/api/instances/"+f.id+"/open", `{"on":false}`); code != 200 {
		t.Fatal("off")
	}
	blocked(f.api, "switch_off")
	// A viewer of the staff may not; a direct connection cannot.
	viewer := addUser(t, f.m, "viewer", "user", true)
	_ = f.m.store.Update(func(d *Data) error {
		d.userByID(viewer.ID).Access = []Grant{{Group: a, Level: "update"}}
		return nil
	})
	blocked(apiClient{t, f.api.url, cookieOf(f.m, viewer, stateFull)}, "not_allowed")
	f.m.store.View(func(d *Data) {
		in := *d.instance(f.id)
		in.Mode = "direct"
		if got := f.m.openBlocker(in, true, true); got != "not_connector" {
			t.Errorf("direct: %q", got)
		}
		in.Mode, in.ID = "app", "gone"
		if got := f.m.openBlocker(in, true, true); got != "offline" {
			t.Errorf("offline: %q", got)
		}
	})
}

func TestOwnerDoesNotAllowOpening(t *testing.T) {
	f := newOpenFleet(t, false)
	f.on(t)
	_, raw := f.api.get("/api/instances/" + f.id)
	if !strings.Contains(string(raw), `"open_blocker":"owner_off"`) || !strings.Contains(string(raw), `"can_open":false`) {
		t.Errorf("%s", raw)
	}
}

// mails accepts plain SMTP conversations and collects each.
func mails(t *testing.T) (int, func() []string) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	var mu sync.Mutex
	var got []string
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			rd, all, data := bufio.NewReader(conn), "", false
			say := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
			say("220 fake")
			for {
				line, err := rd.ReadString('\n')
				if err != nil {
					break
				}
				all += line
				switch {
				case data:
					if line == ".\r\n" {
						data = false
						say("250 queued")
					}
				case strings.HasPrefix(line, "DATA"):
					data = true
					say("354 go")
				case strings.HasPrefix(line, "QUIT"):
					say("221 bye")
					mu.Lock()
					got = append(got, all)
					mu.Unlock()
				default:
					say("250 ok")
				}
			}
			conn.Close()
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(got)
	}
}

func TestCustomerAlerts(t *testing.T) {
	bundleDelay = 50 * time.Millisecond
	c := newCustomers(t)
	port, got := mails(t)
	_ = c.m.store.Update(func(d *Data) error {
		n := d.notify()
		n.MailEnabled, n.MailHost, n.MailPort, n.MailSecurity = true, "127.0.0.1", port, "none"
		n.MailFrom, n.MailTo, n.Kinds = "fleet@example.com", []string{"owner@example.com"}, map[string]bool{}
		d.group(c.a).AlertEmails = []string{"a@example.com"}
		d.group(c.b).AlertEmails = []string{"b@example.com"}
		return nil
	})
	c.m.addEvent(Event{Level: "warning", InstID: c.mine, Kind: kindOffline, Text: "Offline for 6 minutes"})
	c.m.addEvent(Event{Level: "error", InstID: c.mine, Kind: kindBackup, Text: "Backup not made: Get http://10.9.8.7: refused"})
	c.m.addEvent(Event{Level: "error", InstID: c.mine, Kind: kindIntegration, Text: "Integration Hue failed to set up (setup error)"})
	c.m.addEvent(Event{Level: "warning", InstID: c.other, Kind: kindOffline, Text: "Offline for 7 minutes"})
	c.m.addEvent(Event{Level: "warning", InstID: c.free, Kind: kindOffline, Text: "Offline for 8 minutes"})
	c.m.addEvent(Event{Level: "warning", Kind: kindBackup, Text: "Backed up 1 of 2 instances. No backup on My house and Other house"})
	c.m.addEvent(Event{Level: "warning", Kind: kindSecurity, Text: "Password changed", User: "anna", UserID: c.anna.ID})
	waitFor(t, "two mails", func() bool { return len(got()) == 2 })
	time.Sleep(200 * time.Millisecond)
	list := got()
	if len(list) != 2 {
		t.Fatalf("%d mails", len(list))
	}
	for _, mail := range list {
		ofA := strings.Contains(mail, "RCPT TO:<a@example.com>")
		if ofA == strings.Contains(mail, "RCPT TO:<b@example.com>") || strings.Contains(mail, "owner@example.com") {
			t.Fatalf("recipients: %s", mail)
		}
		wants, never := []string{"6 minutes", "Backup not made", "My house"}, []string{"7 minutes", "8 minutes", "Other", "10.9.8.7", "Hue", "Password", "Settings"}
		if !ofA {
			wants, never = []string{"7 minutes", "Other_house"}, []string{"6 minutes", "8 minutes", "My house", "Backup", "Settings"}
		}
		for _, s := range wants {
			if !strings.Contains(mail, s) {
				t.Errorf("missing %q: %s", s, mail)
			}
		}
		for _, s := range never {
			if strings.Contains(mail, s) {
				t.Errorf("has %q: %s", s, mail)
			}
		}
	}
	// Without the e-mail channel nothing is queued.
	_ = c.m.store.Update(func(d *Data) error { d.notify().MailEnabled = false; return nil })
	c.m.addEvent(Event{Level: "warning", InstID: c.mine, Kind: kindOffline, Text: "Offline for 9 minutes"})
	c.m.notifier.mu.Lock()
	defer c.m.notifier.mu.Unlock()
	if len(c.m.notifier.theirs) != 0 {
		t.Error("queued without e-mail")
	}
}

func TestCustomerText(t *testing.T) {
	for in, want := range map[string]string{
		"Connector connected from 203.0.113.7":                                          "Connector connected",
		"Integration Hue failed to set up (setup error): at 10.0.0.1":                   "Integration Hue failed to set up (setup error)",
		"Integration Hue works again":                                                   "Integration Hue works again",
		"Could not restart Home Assistant: Post \"http://ha.lan:8123\": EOF":            "The restart did not work",
		"Not restarted: Home is still busy with a backup or restore":                    "Not restarted",
		"Battery low: Door [2001:db8::1] (5%)":                                          "Battery low: Door […] (5%)",
		"Disk almost full: 91% used, 2.0 GB free":                                       "Disk almost full: 91% used, 2.0 GB free",
		"Updated: Home Assistant Core 2026.12.1":                                        "Updated: Home Assistant Core 2026.12.1",
		"New password set with a reset link from boss; two-factor and passkeys cleared": "New password set with a reset link; two-factor and passkeys cleared",
	} {
		if got, ok := customerText(in); !ok || got != want {
			t.Errorf("%q: %q %v, want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"New connection key made", "Moved from \"A\" to \"B\"", "Settings changed: x", "Backup copies switched on", "Something new"} {
		if got, ok := customerText(in); ok {
			t.Errorf("%q is shown as %q", in, got)
		}
	}
	for in, want := range map[string]string{
		"at 12:30:00 it failed":        "at 12:30:00 it failed",
		"MAC aa:bb:cc:dd:ee:ff":        "MAC aa:bb:cc:dd:ee:ff",
		"host ::ffff:10.0.0.1 is down": "host … is down",
		"see https://u:p@nas/x, ok":    "see … ok",
		"fe80::1%eth0 and 1.2.3.4:80":  "… and …",

		// An address right after a label and a colon.
		"host:fe80::1234":                "host:…",
		"IP:fd12:3456::5":                "IP:…",
		"server:2001:db8::1 down":        "server:… down",
		"gateway:fd00::1":                "gateway:…",
		"IPv6:2001:db8:0:0:0:0:0:1":      "IPv6:…",
		"added:fe80::1%eth0, then":       "added:…, then",
		"addr:::ffff:10.0.0.1":           "addr:…",
		"at:12:30:00 it failed":          "at:12:30:00 it failed",
		"MAC:aa:bb:cc:dd:ee:ff is known": "MAC:aa:bb:cc:dd:ee:ff is known",
	} {
		if got := noAddresses(in); got != want {
			t.Errorf("noAddresses(%q) = %q, want %q", in, got, want)
		}
	}
}
