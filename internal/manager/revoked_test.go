package manager

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
)

// onRead calls f when the body is first read, which is after a handler has
// looked up the session.
type onRead struct {
	f func()
	r io.Reader
}

func (o *onRead) Read(p []byte) (int, error) {
	if o.f != nil {
		o.f()
		o.f = nil
	}
	return o.r.Read(p)
}

func TestSessionEndedDuringSecondFactorStaysEnded(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	addUser(t, m, "admin", "admin", true)
	w := from(h, "198.51.100.1", "POST", "/api/login", `{"username":"admin","password":"`+testPassword+`"}`)
	if w.Code != 200 {
		t.Fatalf("login: %d", w.Code)
	}
	cookie := w.Result().Cookies()[0]
	var id string
	m.store.View(func(d *Data) { id = d.userByName("admin").ID })
	// A recovery code, so the test does not depend on the clock.
	codes, hashes := newRecoveryCodes()
	if err := m.store.Update(func(d *Data) error { d.userByID(id).RecoveryHashes = hashes; return nil }); err != nil {
		t.Fatal(err)
	}

	body := &onRead{f: func() { m.sessions.drop(cookie.Value) }, r: strings.NewReader(`{"code":"` + codes[0] + `"}`)}
	r := httptest.NewRequest("POST", "/api/login/mfa", body)
	r.Header.Set("X-HassFleet", "1")
	r.AddCookie(cookie)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, r)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
	for _, c := range res.Result().Cookies() {
		if c.Value != "" {
			t.Fatalf("cookie set: %s", c.Name)
		}
	}
	if m.countEvents(func(e Event) bool { return strings.HasPrefix(e.Text, "Logged in") }) != 0 {
		t.Fatal("logged a sign-in")
	}
}

func TestFirstWrongCodeIsKeptWithTheAuditTrail(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	addUser(t, m, "admin", "admin", true)
	w := from(h, "198.51.100.1", "POST", "/api/login", `{"username":"admin","password":"`+testPassword+`"}`)
	cookie := w.Result().Cookies()[0]
	for i := 0; i < 3; i++ {
		r := httptest.NewRequest("POST", "/api/login/mfa", strings.NewReader(`{"code":"wrong"}`))
		r.RemoteAddr = "198.51.100.1:1234"
		r.Header.Set("X-HassFleet", "1")
		r.AddCookie(cookie)
		h.ServeHTTP(httptest.NewRecorder(), r)
	}
	wrong := func(unauth bool) int {
		return m.countEvents(func(e Event) bool { return e.Text == "Wrong two-factor code" && e.Unauth == unauth })
	}
	if wrong(false) != 1 || wrong(true) != 2 {
		t.Fatalf("audit %d, strangers %d", wrong(false), wrong(true))
	}
}

// An empty list from a connector must arrive as one, or the manager takes it
// for an older connector and never says that an integration works again.
func TestRecoveredIntegrationSurvivesTheWire(t *testing.T) {
	send := func(st ha.Status) *ha.Status {
		b, err := json.Marshal(st)
		if err != nil {
			t.Fatal(err)
		}
		out := &ha.Status{}
		if err := json.Unmarshal(b, out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	old := send(ha.Status{FailedEntries: []ha.FailedEntry{{EntryID: "a", Title: "X"}}})
	if _, fixed := failedChanges(old, send(ha.Status{FailedEntries: []ha.FailedEntry{}})); len(fixed) != 1 {
		t.Fatalf("fixed = %v", fixed)
	}
	// Not read, as from an older connector: says nothing.
	if _, fixed := failedChanges(old, send(ha.Status{})); len(fixed) != 0 {
		t.Fatalf("fixed = %v", fixed)
	}
}

// A session that is revoked, or a password that is reset, while a new
// authenticator is confirmed must not leave that authenticator behind.
func TestRevokedSessionCannotSetAnAuthenticator(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	id := addUser(t, m, "admin", "admin", true).ID
	secretNow := func() (s string) {
		m.store.View(func(d *Data) { s = d.userByID(id).TOTPSecret })
		return s
	}
	before := secretNow()
	secret := []byte("12345678901234567890")
	for _, x := range []struct {
		name   string
		revoke func(token string)
		want   int
	}{
		{"session ended", func(token string) { m.sessions.drop(token) }, http.StatusUnauthorized},
		// As a reset does it: the store first, the sessions after.
		{"password reset", func(string) {
			_ = m.store.Update(func(d *Data) error { d.userByID(id).PasswordHash += "x"; return nil })
		}, http.StatusConflict},
	} {
		token := testSession(m, id, stateFull, "198.51.100.1")
		m.sessions.with(token, func(s *session) { s.totpPending = secret })
		code := totpAt(secret, time.Now().Unix()/30)
		body := &onRead{f: func() { x.revoke(token) }, r: strings.NewReader(`{"code":"` + code + `"}`)}
		r := httptest.NewRequest("POST", "/api/2fa/confirm", body)
		r.Header.Set("X-HassFleet", "1")
		r.AddCookie(&http.Cookie{Name: cookiePlain, Value: token})
		res := httptest.NewRecorder()
		h.ServeHTTP(res, r)
		if res.Code != x.want {
			t.Fatalf("%s: %d %s", x.name, res.Code, res.Body)
		}
		if secretNow() != before {
			t.Fatalf("%s: the authenticator was saved", x.name)
		}
	}
}

// A sign-in that was being checked while the password was reset gets no
// session, and one that slipped in before the reset cannot change anything.
func TestSignInDoesNotOutliveAReset(t *testing.T) {
	m := newTestManager(t)
	id := addUser(t, m, "admin", "admin", true).ID
	var old string
	m.store.View(func(d *Data) { old = d.userByID(id).PasswordHash })
	before := testSession(m, id, stateFull, "")
	// As a reset does it: the store first, the sessions after.
	_ = m.store.Update(func(d *Data) error { d.userByID(id).PasswordHash += "x"; return nil })
	if _, ok := m.newSession(id, stateFull, "", samePassword(old)); ok {
		t.Fatal("signed in with the old password")
	}
	var err error
	m.store.View(func(d *Data) { err = m.stillValid(before, d.userByID(id)) })
	if err != errPasswordChanged {
		t.Fatalf("the older session may still change how to sign in: %v", err)
	}
}

func TestOnlyAnAdminMovesTheNotificationInstance(t *testing.T) {
	d := &Data{}
	g := &Group{ID: "g", Name: "Family"}
	d.Groups = []*Group{g}
	admin := newUser("admin", "h", "admin")
	manager := newUser("manager", "h", "user")
	manager.Access = []Grant{{Group: "g", Level: "manage"}}
	d.Users = []*User{admin, manager}
	in := &Instance{ID: "i", Group: "g", Mode: "direct"}
	d.Instances = []*Instance{in}
	if err := mayReconnect(d, manager.ID, in, true); err != nil {
		t.Fatalf("an ordinary instance: %v", err)
	}
	d.Notify = &NotifySettings{HAInstance: "i"}
	if mayReconnect(d, manager.ID, in, true) == nil {
		t.Fatal("a group manager may redirect the notifications")
	}
	if err := mayReconnect(d, manager.ID, in, false); err != nil {
		t.Fatalf("replacing the token: %v", err)
	}
	if err := mayReconnect(d, admin.ID, in, true); err != nil {
		t.Fatalf("admin: %v", err)
	}
	manager.Access = nil
	if mayReconnect(d, manager.ID, in, false) == nil {
		t.Fatal("allowed without rights")
	}
}

// A new connection key puts another Home Assistant in the instance's place, so
// for the one that sends notifications only an admin makes one.
func TestOnlyAnAdminRekeysTheNotificationInstance(t *testing.T) {
	m := newTestManager(t)
	_ = m.store.Update(func(d *Data) error {
		d.PublicAddress = "fleet.example.com:7443"
		d.Instances = append(d.Instances, &Instance{ID: "i", Name: "Home", Mode: "app"})
		d.Notify = &NotifySettings{HAInstance: "i"}
		return nil
	})
	api := newAPI(t, m)
	u := addUser(t, m, "manager", "user", true)
	_ = m.store.Update(func(d *Data) error {
		d.userByID(u.ID).Access = []Grant{{Instance: "i", Level: "manage"}}
		return nil
	})
	theirs := apiClient{t, api.url, cookieOf(m, u, stateFull)}
	if code, out := theirs.send("POST", "/api/instances/i/key", ""); code != 403 || out["connection_key"] != nil {
		t.Fatalf("manager: %d %v", code, out)
	}
	if code, out := api.send("POST", "/api/instances/i/key", ""); code != 200 {
		t.Fatalf("admin: %d %v", code, out)
	}
}

// A key made before an instance was chosen for notifications must not let its
// maker take that place afterwards.
func TestChoosingTheNotificationInstanceEndsOthersKeys(t *testing.T) {
	m := newTestManager(t)
	_ = m.store.Update(func(d *Data) error {
		d.PublicAddress = "fleet.example.com:7443"
		d.Instances = append(d.Instances, &Instance{ID: "theirs", Name: "Theirs", Mode: "app"},
			&Instance{ID: "ours", Name: "Ours", Mode: "app"})
		return nil
	})
	api := newAPI(t, m)
	u := addUser(t, m, "manager", "user", true)
	_ = m.store.Update(func(d *Data) error {
		d.userByID(u.ID).Access = []Grant{{Instance: "theirs", Level: "manage"}}
		return nil
	})
	theirs := apiClient{t, api.url, cookieOf(m, u, stateFull)}
	if code, out := theirs.send("POST", "/api/instances/theirs/key", ""); code != 200 {
		t.Fatalf("manager: %d %v", code, out)
	}
	if code, out := api.send("POST", "/api/instances/ours/key", ""); code != 200 {
		t.Fatalf("admin: %d %v", code, out)
	}
	open := func(id string) (is bool) {
		m.store.View(func(d *Data) { is = d.instance(id).CodeHash != "" })
		return is
	}
	choose := func(id string) {
		body := `{"offline_minutes":5,"mail_security":"none","mail_port":25,"ha_enabled":true,"ha_instance":"` + id + `","ha_service":"mobile_app_phone"}`
		if code, out := api.send("PUT", "/api/notify", body); code != 200 {
			t.Fatalf("choose %s: %d %v", id, code, out)
		}
	}
	for _, id := range []string{"theirs", "ours"} {
		choose(id)
		if open(id) {
			t.Fatalf("%s: the key is still open", id)
		}
	}

	// An admin's key for the chosen instance ends with their admin role.
	second := addUser(t, m, "second", "admin", true)
	other := apiClient{t, api.url, cookieOf(m, second, stateFull)}
	for _, end := range []struct{ method, body string }{
		{"PATCH", `{"role":"user"}`},
		{"DELETE", ""},
	} {
		_ = m.store.Update(func(d *Data) error { d.userByID(second.ID).Role = "admin"; return nil })
		if code, out := other.send("POST", "/api/instances/ours/key", ""); code != 200 || !open("ours") {
			t.Fatalf("second admin: %d %v", code, out)
		}
		// Saving the settings again keeps it.
		choose("ours")
		if !open("ours") {
			t.Fatal("the key ended without a change")
		}
		if code, out := api.send(end.method, "/api/users/"+second.ID, end.body); code != 200 {
			t.Fatalf("%s: %d %v", end.method, code, out)
		}
		if open("ours") {
			t.Fatalf("%s: the key outlives the admin", end.method)
		}
	}
}
