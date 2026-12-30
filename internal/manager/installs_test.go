package manager

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/connector"
	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// fakeHome adds a home on a fake Home Assistant and waits for its status.
func fakeHome(t *testing.T, m *Manager, mode string, fake *hatest.Server, noInstall bool) string {
	t.Helper()
	if mode == "direct" {
		id := addDirect(t, m, newAPI(t, m), "Kantoor", fake.URL)
		waitFor(t, "status", func() bool { return m.testView(id).Status != nil })
		return id
	}
	id, keyText := addInstance(t, m, "Kantoor")
	key, err := enroll.Decode(keyText)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	c := &connector.Connector{Key: key, Client: ha.New(fake.URL, hatest.Token), Mode: "app", NoInstall: noInstall,
		StatePath: filepath.Join(t.TempDir(), "s.json"), Version: "test"}
	go func() { _ = c.Run(ctx) }()
	waitFor(t, "online", func() bool { v := m.testView(id); return v.Online && v.Status != nil })
	return id
}

func lines(m *Manager, id string) (out []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.events {
		if e.InstID == id {
			out = append(out, e.Text)
		}
	}
	return out
}

// The reason ends a running update right away and is told on the home and in
// Activity. The warning is accepted only when asked for.
func TestInstallReasonAndAccept(t *testing.T) {
	for _, mode := range []string{"app", "direct"} {
		t.Run(mode, func(t *testing.T) {
			m := followManager(t)
			fake := hatest.New(t)
			fake.SetMarketplace(z2mID)
			id := fakeHome(t, m, mode, fake, false)
			if v := m.testView(id); v.Marketplace != marketAccept || v.Status.MarketplaceAccepted == nil {
				t.Fatalf("view: %q %v", v.Marketplace, v.Status.MarketplaceAccepted)
			}
			if err := m.install(id, []string{z2mID}, false); err != nil {
				t.Fatal(err)
			}
			// Well within updateGrace and updateQuiet: the error is enough.
			waitFor(t, "outcome", func() bool { return m.testView(id).Outcome != nil })
			o := m.testView(id).Outcome
			if o.OK || len(o.Errors) != 1 || o.Errors[0].Reason != hatest.NotAccepted || !o.Errors[0].NeedsAcceptance ||
				!strings.Contains(o.Text, "Not updated: Zigbee2MQTT (still 2.6.1). Reason: "+hatest.NotAccepted) {
				t.Fatalf("outcome: %+v", o)
			}
			waitFor(t, "activity", func() bool {
				return strings.Contains(strings.Join(lines(m, id), "\n"), "Reason: "+hatest.NotAccepted)
			})
			if fake.Accepted(hatest.Token) {
				t.Fatal("accepted by itself")
			}
			if _, tried, err := m.acceptMarketplace(func() Instance { in, _, _ := m.findInstance(id); return in }()); !tried || err != nil {
				t.Fatalf("accept: %v %v", tried, err)
			}
			m.refresh(id)
			if v := m.testView(id); !fake.Accepted(hatest.Token) || v.Marketplace != "" {
				t.Fatalf("after: %q", v.Marketplace)
			}
		})
	}
}

// One that fails does not end the others, which are still waited for.
func TestOneFailureLeavesTheRest(t *testing.T) {
	now := time.Now()
	l := &live{updating: now.Add(-time.Minute), updRun: "r", updFrom: map[string]ha.Update{
		"update.a": {Title: "A", Installed: "1"}, "update.b": {Title: "B", Installed: "1"}}}
	st := &ha.Status{UpdatesOff: []string{}, Updates: []ha.Update{{EntityID: "update.a", Installed: "1"}, {EntityID: "update.b", Installed: "1"}}}
	if !l.applyReport(&proto.InstallReport{Run: "r", Running: "update.b", Failed: []ha.InstallFailure{{EntityID: "update.a", Reason: "no\nroom password=hunter22"}}}) {
		t.Fatal("no news")
	}
	if r := l.updFailed["update.a"].Reason; strings.Contains(r, "\n") || strings.Contains(r, "hunter22") {
		t.Fatalf("reason: %q", r)
	}
	// B is being asked for, for as long as that takes.
	for _, at := range []time.Time{now, now.Add(time.Hour), now.Add(2 * time.Hour), now.Add(3 * time.Hour)} {
		if done, _, _ := l.updateProgress(st, at); done {
			t.Fatal("done while B is asked for")
		}
	}
	// A report on another installation says nothing about this one.
	if l.applyReport(&proto.InstallReport{Run: "old", Failed: []ha.InstallFailure{{EntityID: "update.b"}}}) || l.updRunning != "" || len(l.updFailed) != 1 {
		t.Fatalf("another run: %+v", l.updFailed)
	}
	st.Updates, st.UpdatesOff = st.Updates[:1], []string{"update.b"}
	l.status = st
	done, ok, failed := l.updateProgress(st, now)
	if !done || len(ok) != 1 || len(failed) != 1 {
		t.Fatalf("done: %v %v %v", done, ok, failed)
	}
	l.finishUpdate(ok, failed)
	if o := l.outcome; len(o.Errors) != 1 || o.Errors[0].Title != "A" || len(o.Updated) != 1 || l.updFailed != nil {
		t.Fatalf("outcome: %+v", o)
	}
}

// An older connector passes on no reason and cannot accept.
func TestOldConnectorReason(t *testing.T) {
	m := followManager(t)
	id, keyText := addInstance(t, m, "Oud")
	rawConnector(t, m, keyText, func(req proto.Request, s net.Conn) {
		switch req.Op {
		case proto.OpStatus:
			_ = proto.Write(s, proto.Response{OK: true, Status: &ha.Status{Version: "2026.12.4", UpdatesOff: []string{}, Updates: []ha.Update{
				{EntityID: z2mID, Title: "Card", Installed: "1", Latest: "2", Kind: "other", CanInstall: true}}}})
		case proto.OpInstall:
			_ = proto.Write(s, proto.Response{OK: true})
		default:
			_ = proto.Write(s, proto.Response{Error: "operation not allowed"})
		}
	})
	waitFor(t, "status", func() bool { return m.testView(id).Status != nil })
	m.mu.Lock()
	m.live[id].connectorVersion = "0.17.0"
	m.mu.Unlock()
	in, _, _ := m.findInstance(id)
	if v := m.testView(id); v.Marketplace != marketConnector {
		t.Fatalf("view: %q", v.Marketplace)
	}
	if _, tried, err := m.acceptMarketplace(in); tried || err == nil || !strings.Contains(err.Error(), "0.17.1") {
		t.Fatalf("accept: %v %v", tried, err)
	}
	if err := m.install(id, []string{z2mID}, false); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "outcome", func() bool {
		longAgo(m, id, time.Minute)
		return m.testView(id).Outcome != nil
	})
	if o := m.testView(id).Outcome; o.OK || !strings.Contains(o.Text, "Check the home's logs. The connector on this home does not pass on why") {
		t.Fatalf("outcome: %+v", o)
	}
}

func TestAcceptAPI(t *testing.T) {
	c := newCustomers(t)
	m, fake := c.m, hatest.New(t)
	fake.SetMarketplace(z2mID)
	id := c.mine
	m.mu.Lock()
	l := m.getLive(id)
	m.mu.Unlock()
	// The home as a direct one on the fake.
	enc := m.store.seal(hatest.Token)
	_ = m.store.Update(func(d *Data) error {
		in := d.instance(id)
		in.Mode, in.URL, in.EncToken = "direct", fake.URL, enc
		return nil
	})
	m.refresh(id)
	m.mu.Lock()
	ready := marketplaceState(Instance{Mode: "direct"}, l)
	m.mu.Unlock()
	if ready != marketAccept {
		t.Fatalf("state: %q", ready)
	}

	body := func(extra string) string { return `{"ids":["` + id + `"]` + extra + `}` }
	const path = "/api/marketplace/accept"
	if w := c.as(c.vera, "POST", path, body(`,"agreed":true`)); w.Code != 403 {
		t.Fatalf("view only: %d %s", w.Code, w.Body)
	}
	if w := c.as(c.anna, "POST", path, body("")); w.Code != 400 {
		t.Fatalf("not agreed: %d %s", w.Code, w.Body)
	}
	if w := c.as(c.anna, "POST", path, body(`,"agreed":true`)); w.Code != 403 || !strings.Contains(w.Body.String(), `"confirm":true`) {
		t.Fatalf("not confirmed: %d %s", w.Code, w.Body)
	}
	if fake.Accepted(hatest.Token) {
		t.Fatal("accepted already")
	}
	w := c.as(c.anna, "POST", path, body(`,"agreed":true,"password":"`+testPassword+`","code":"`+nowCode()+`"`))
	var out struct {
		Accepted []string
		Failed   []notAccepted
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != 200 || len(out.Accepted) != 1 || len(out.Failed) != 0 {
		t.Fatalf("accept: %d %s", w.Code, w.Body)
	}
	if !fake.Accepted(hatest.Token) {
		t.Fatal("not accepted")
	}
	var found bool
	m.mu.Lock()
	for _, e := range m.events {
		if e.Text == "Marketplace warning accepted for the Home Assistant user Owner" {
			found = e.User == c.anna.Username && e.InstID == id && e.forSecurityLog()
		}
	}
	m.mu.Unlock()
	if !found {
		t.Fatal("not recorded")
	}
	for _, e := range m.customerEvents(c.anna.ID) {
		if strings.Contains(e.Text, "Home Assistant user") {
			t.Fatalf("customer reads %q", e.Text)
		}
	}
}

// A second install that Home Assistant refuses because the first still runs is
// no failure while the update is installing.
func TestFailureWhileStillInstalling(t *testing.T) {
	now := time.Now()
	l := &live{updating: now.Add(-time.Minute), updRun: "r",
		updFrom: map[string]ha.Update{"update.a": {Title: "A", Installed: "1"}}}
	st := &ha.Status{UpdatesOff: []string{}, Updates: []ha.Update{{EntityID: "update.a", Installed: "1", InProgress: true}}}
	l.status = st
	l.applyReport(&proto.InstallReport{Run: "r", Failed: []ha.InstallFailure{{EntityID: "update.a", Reason: "Update installation already in progress for A"}}})
	if run := l.run(); len(run) != 1 || run[0].Failed || run[0].Reason != "" {
		t.Fatalf("run: %+v", run)
	}
	if done, _, _ := l.updateProgress(st, now); done {
		t.Fatal("done while it installs")
	}
	done, ok, failed := l.updateProgress(&ha.Status{UpdatesOff: []string{}, Updates: []ha.Update{{EntityID: "update.a", Installed: "2"}}}, now)
	if !done || len(ok) != 1 || len(failed) != 0 {
		t.Fatalf("done: %v %v %v", done, ok, failed)
	}
}

// What a connector says of an installation is bounded, and a secret that it
// cut off where the manager cuts is still found.
func TestHostileReport(t *testing.T) {
	l := &live{updating: time.Now(), updRun: "r", updFrom: map[string]ha.Update{"update.a": {Title: "A"}}}
	list := []ha.InstallFailure{
		{EntityID: "update.other", Reason: "not asked for"},
		{EntityID: "update.a", Reason: strings.Repeat("x ", 490) + "rtsp://admin:hunter2secret@cam.lan/" + strings.Repeat("y", 100_000)},
	}
	l.applyReport(&proto.InstallReport{Run: "r", Running: strings.Repeat("r", 1<<20), Failed: list})
	f := l.updFailed["update.a"]
	if len(l.updFailed) != 1 || l.updRunning != "" || len(f.Reason) > maxError || strings.Contains(f.Reason, "hunter") {
		t.Fatalf("%d kept, running %d, reason %q", len(l.updFailed), len(l.updRunning), f.Reason[900:])
	}
}

// The connector itself refuses to accept when its owner switched installing
// updates off, whatever the manager asks.
func TestAcceptRefusedByConnector(t *testing.T) {
	m := followManager(t)
	fake := hatest.New(t)
	fake.SetMarketplace(z2mID)
	id := fakeHome(t, m, "app", fake, true)
	if v := m.testView(id); v.Marketplace != marketDenied {
		t.Fatalf("view: %q", v.Marketplace)
	}
	in, _, _ := m.findInstance(id)
	if _, tried, err := m.acceptMarketplace(in); tried || err == nil {
		t.Fatalf("manager: %v %v", tried, err)
	}
	if _, err := m.call(id, proto.Request{Op: proto.OpAcceptMarketplace}, 10*time.Second); err == nil || !strings.Contains(err.Error(), "switched off") {
		t.Fatalf("connector: %v", err)
	}
	if fake.Accepted(hatest.Token) {
		t.Fatal("accepted")
	}
}

// Several homes: each is accepted or says why not, what is accepted shows at
// once, and a request another site could send is refused.
func TestAcceptSeveral(t *testing.T) {
	m := followManager(t)
	fake := hatest.New(t)
	fake.SetMarketplace(z2mID)
	api := newAPI(t, m)
	id := addDirect(t, m, api, "Kantoor", fake.URL)
	off, _ := addInstance(t, m, "Weg")
	body := `{"ids":["` + id + `","` + off + `","` + id + `"],"agreed":true}`
	// As if the person had just confirmed it is them.
	_, token, _ := strings.Cut(api.cookie, "=")
	m.sessions.with(token, func(s *session) { s.unlocked = time.Now() })

	req, _ := http.NewRequest("POST", api.url+"/api/marketplace/accept", strings.NewReader(body))
	req.Header.Set("Cookie", api.cookie) // signed in, but from another site
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden || fake.Accepted(hatest.Token) {
		t.Fatalf("without the header: %d", res.StatusCode)
	}

	code, out := api.send("POST", "/api/marketplace/accept", body)
	accepted, _ := out["accepted"].([]any)
	failed, _ := out["failed"].([]any)
	if code != 200 || len(accepted) != 1 || accepted[0] != id || len(failed) != 1 {
		t.Fatalf("accept: %d %v", code, out)
	}
	// Right away, without waiting for a status read.
	if v := m.testView(id); v.Marketplace != "" {
		t.Fatalf("still %q", v.Marketplace)
	}
}

// When HassFleet stops waiting, the banner still says so beside the reasons
// it has.
func TestLateWithReason(t *testing.T) {
	m := followManager(t)
	fake := hatest.New(t)
	id := fakeHome(t, m, "app", fake, false)
	fake.FailInstall(z2mID, 500, "The download failed")
	fake.FailInstall("update.home_assistant_core_update", 502, "Bad gateway")
	fake.SetUpdateAttrs("update.home_assistant_core_update", map[string]any{"in_progress": true})
	if err := m.install(id, []string{z2mID, "update.home_assistant_core_update"}, false); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the reason", func() bool {
		for _, r := range m.testView(id).Run {
			if r.EntityID == z2mID && r.Reason != "" {
				return true
			}
		}
		return false
	})
	longAgo(m, id, updateWait+time.Second)
	waitFor(t, "outcome", func() bool { return m.testView(id).Outcome != nil })
	o := m.testView(id).Outcome
	if o.OK || len(o.Errors) != 1 || len(o.Failed) != 1 || !strings.HasPrefix(o.Note, "No word on the update") {
		t.Fatalf("outcome: %+v", o)
	}
}

// A home can change customer while HassFleet asks it to install, or while it
// installs. What that run says stays with the customer it began at.
func TestMovedHomeKeepsReasonsToItsCustomer(t *testing.T) {
	c := newCustomers(t)
	sam := addUser(t, c.m, "sam", "user", true)
	_ = c.m.store.Update(func(d *Data) error {
		d.userByID(sam.ID).Access = []Grant{{Group: c.b, Level: "manage"}}
		return nil
	})
	began := time.Now().UTC()
	if w := c.as(c.boss, "PATCH", "/api/instances/"+c.mine, `{"group":"`+c.b+`"}`); w.Code != 200 {
		t.Fatalf("move: %d %s", w.Code, w.Body)
	}
	// Marked as running only now, as when the move fell into the asking.
	c.m.mu.Lock()
	l := c.m.getLive(c.mine)
	l.updating, l.updBegan, l.updGroup, l.updName, l.updRun = time.Now().UTC(), began, c.a, "name-with-A", "r"
	l.updFrom = map[string]ha.Update{"update.a": {Title: "A", Installed: "1"}}
	l.status = &ha.Status{UpdatesOff: []string{}, Updates: []ha.Update{{EntityID: "update.a", Installed: "1"}}}
	l.applyReport(&proto.InstallReport{Run: "r", Failed: []ha.InstallFailure{{EntityID: "update.a", Reason: "what-A-has"}}})
	c.m.mu.Unlock()
	unseen := func(when string) {
		t.Helper()
		for _, u := range []*User{sam, c.bert} {
			for _, path := range []string{"/api/instances/" + c.mine, "/api/events"} {
				if strings.Contains(c.seen(t, u, path), "what-A-has") {
					t.Errorf("%s: %s reads it in %s", when, u.Username, path)
				}
			}
		}
		if !strings.Contains(c.seen(t, c.boss, "/api/instances/"+c.mine), "what-A-has") {
			t.Errorf("%s: the admin lost it", when)
		}
	}
	unseen("running")
	c.m.mu.Lock()
	l.finishUpdate(nil, []string{"A"})
	o := *l.outcome
	c.m.mu.Unlock()
	in, _, _ := c.m.findInstance(c.mine)
	for _, e := range failureEvents(in, o, "") {
		c.m.addEvent(e)
	}
	unseen("ended")
	c.m.mu.Lock()
	last := c.m.events[len(c.m.events)-1]
	c.m.mu.Unlock()
	if last.Customer != c.a || last.Instance != "name-with-A" {
		t.Errorf("recorded as %q of %q", last.Instance, last.Customer)
	}
}

// Accepting the warning can be slow to fail; a home that moved meanwhile does
// not take the error along to its new customer.
func TestSlowAnswerStaysWithItsCustomer(t *testing.T) {
	c := newCustomers(t)
	sam := addUser(t, c.m, "sam", "user", true)
	_ = c.m.store.Update(func(d *Data) error {
		d.userByID(sam.ID).Access = []Grant{{Group: c.b, Level: "manage"}}
		return nil
	})
	asked, _, _ := c.m.findInstance(c.mine)
	if w := c.as(c.boss, "PATCH", "/api/instances/"+c.mine, `{"group":"`+c.b+`"}`); w.Code != 200 {
		t.Fatalf("move: %d %s", w.Code, w.Body)
	}
	r := httptest.NewRequest("POST", "/api/marketplace/accept", nil)
	r = r.WithContext(context.WithValue(r.Context(), userKey, reqUser{ID: c.boss.ID, Name: c.boss.Username, Role: c.boss.Role}))
	c.m.auditAsOf(r, "warning", asked, "Marketplace warning not accepted: what-A-has")
	for _, u := range []*User{sam, c.bert} {
		if strings.Contains(c.seen(t, u, "/api/events"), "Marketplace warning") {
			t.Errorf("%s reads it", u.Username)
		}
	}
	if !strings.Contains(c.seen(t, c.boss, "/api/events"), "what-A-has") {
		t.Error("the admin lost it")
	}
}
