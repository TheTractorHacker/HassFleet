package manager

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
)

func TestQueuedRestartUsesTheInstanceAndRightsOfThatMoment(t *testing.T) {
	fastRestarts(t)
	m := newTestManager(t)
	api := newAPI(t, m)
	fake := hatest.New(t)
	fake.SetDowntime(time.Second)
	id := addDirect(t, m, api, "Een", fake.URL)
	admin := addUser(t, m, "second", "admin", true)
	nobody := addUser(t, m, "nobody", "user", true)
	// What the queue holds is out of date.
	stale, _, _ := m.findInstance(id)
	stale.URL = "http://127.0.0.1:1"

	m.restartOneByOne([]asking{{in: stale}}, ha.RestartCore, nobody.ID)
	if n := len(fake.Restarts()); n != 0 || !m.hasEvent("Een", "Not restarted") {
		t.Fatalf("restarted %d times without the right", n)
	}
	m.restartOneByOne([]asking{{in: stale}}, ha.RestartCore, admin.ID)
	if n := len(fake.Restarts()); n != 1 {
		t.Fatalf("restarted %d times at the current address", n)
	}
}

func TestTokenIsNotSavedForAnotherAddress(t *testing.T) {
	m := newTestManager(t)
	fake := hatest.NewFake()
	var id string
	var move atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Someone else changes the address while this token is checked.
		if move.Swap(false) {
			_ = m.store.Update(func(d *Data) error { d.instance(id).URL = "http://elsewhere:8123"; return nil })
		}
		fake.ServeHTTP(w, r)
	}))
	defer srv.Close()
	api := newAPI(t, m)
	id = addDirect(t, m, api, "Kantoor", srv.URL)
	token := func() (s string) {
		m.store.View(func(d *Data) { s = d.instance(id).EncToken })
		return s
	}
	before := token()

	if code, out := api.send("PUT", "/api/instances/"+id+"/token", `{"token":"`+hatest.Token+`","was":"http://old:8123"}`); code != 409 {
		t.Fatalf("stale page: %d %v", code, out)
	}
	move.Store(true)
	if code, out := api.send("PUT", "/api/instances/"+id+"/token", `{"token":"`+hatest.Token+`"}`); code != 409 {
		t.Fatalf("changed meanwhile: %d %v", code, out)
	}
	if token() != before {
		t.Fatal("the token was saved")
	}
}

func TestExpiredPasskeyChallengeIsNotTaken(t *testing.T) {
	s := newSessions()
	pl := &passkeyLogin{Data: webauthn.SessionData{Challenge: "c"}, Expires: time.Now().Add(50 * time.Millisecond)}
	if !s.usePasskeyLogin(pl) {
		t.Fatal("not taken")
	}
	time.Sleep(100 * time.Millisecond)
	if s.usePasskeyLogin(pl) {
		t.Fatal("taken again once it had expired")
	}
}
