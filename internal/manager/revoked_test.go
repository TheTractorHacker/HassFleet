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
		token := m.sessions.create(id, stateFull, "198.51.100.1")
		hash := m.passwordHash(id)
		m.sessions.with(token, func(s *session) { s.totpPending, s.begunUnder = secret, hash })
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
