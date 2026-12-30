package manager

import (
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/connector"
	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// The lists to restart or back up several homes start with nothing ticked.
func TestBulkListsStartUnticked(t *testing.T) {
	raw, err := fs.ReadFile(webFS, "web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	boxes := regexp.MustCompile(`<input type="checkbox" name="inst"[^>]*>`).FindAllString(string(raw), -1)
	if len(boxes) == 0 {
		t.Fatal("no list of homes to tick found")
	}
	for _, b := range boxes {
		if strings.Contains(b, "checked") {
			t.Errorf("a home is ticked from the start: %s", b)
		}
	}
}

func TestDomainOnTheDashboardsSite(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	cookie := signedIn(t, m)
	open := func(domain string) *httptest.ResponseRecorder {
		unlockSession(m, cookie)
		return from(h, "192.0.2.1", "PUT", "http://hassfleet.example.com/api/settings/open", `{"domain":"`+domain+`"}`, "Cookie", cookie)
	}
	if w := open("example-homes.net"); w.Code != 200 {
		t.Fatalf("a separate domain: %d %s", w.Code, w.Body)
	}
	for _, domain := range []string{"ha.example.com", "homes.ha.example.com", "ha.example.com:8443"} {
		if w := open(domain); w.Code != 400 || !strings.Contains(w.Body.String(), "separate domain") {
			t.Errorf("%s next to hassfleet.example.com: %d %s", domain, w.Code, w.Body)
		}
	}
	// One that is there already keeps working, and the settings say so.
	_ = m.store.Update(func(d *Data) error { d.OpenDomain = "ha.example.com"; return nil })
	if w := open("ha.example.com"); w.Code != 200 {
		t.Fatalf("saving the domain that is there: %d %s", w.Code, w.Body)
	}
	w := from(h, "192.0.2.1", "GET", "http://hassfleet.example.com/api/settings", "", "Cookie", cookie)
	if !strings.Contains(w.Body.String(), `"open_domain_shares":"hassfleet.example.com"`) {
		t.Fatalf("no warning: %s", w.Body)
	}
}

func TestDirectAddressNotOnThisMachine(t *testing.T) {
	m := newTestManager(t)
	m.cfg.AllowLocalDirect = false
	fake := hatest.New(t) // listens on loopback
	h := m.Handler()
	cookie := signedIn(t, m)
	add := func(url string) *httptest.ResponseRecorder {
		return from(h, "192.0.2.1", "POST", "/api/instances", `{"name":"`+randomToken(6)+`","mode":"direct","url":"`+url+`","token":"`+hatest.Token+`"}`, "Cookie", cookie)
	}
	_, port, _ := strings.Cut(strings.TrimPrefix(fake.URL, "http://"), ":")
	for _, url := range []string{fake.URL, "http://localhost:" + port, "http://[::1]:" + port, "http://169.254.169.254", "http://0.0.0.0:" + port} {
		if w := add(url); w.Code == 200 || !strings.Contains(w.Body.String(), "HASSFLEET_ALLOW_LOCAL_DIRECT") {
			t.Errorf("%s: %d %s", url, w.Code, w.Body)
		}
	}
	// A connection saved before keeps working.
	old := addHome(m, "Old", "direct", "")
	var in Instance
	_ = m.store.Update(func(d *Data) error {
		x := d.instance(old)
		x.URL, x.EncToken = fake.URL, m.store.seal(hatest.Token)
		in = *x
		return nil
	})
	status := func() error {
		client, err := m.directClient(in)
		if err != nil {
			t.Fatal(err)
		}
		_, err = client.Status(context.Background())
		return err
	}
	if err := status(); err != nil {
		t.Fatalf("a connection from before: %v", err)
	}
	// One saved by this version is not led back to this machine by its name.
	in.Guard = true
	if err := status(); err == nil {
		t.Fatal("a checked connection reached this machine")
	}
}

func TestDirectAddressTriesAreLimited(t *testing.T) {
	c := newCustomers(t)
	c.m.cfg.AllowLocalDirect = false
	try := func(u *User) int {
		return c.as(u, "POST", "/api/instances", `{"name":"Probe","mode":"direct","group":"`+c.a+`","url":"http://127.0.0.1:1","token":"t"}`).Code
	}
	limited := 0
	for range tryBurst + 3 {
		if try(c.tech) == http.StatusTooManyRequests {
			limited++
		}
	}
	if limited != 3 {
		t.Errorf("%d of %d tries refused, want 3", limited, tryBurst+3)
	}
	for range tryBurst + 3 {
		if try(c.boss) == http.StatusTooManyRequests {
			t.Fatal("an admin is held back")
		}
	}
}

func TestConnectorSwitches(t *testing.T) {
	m := newTestManager(t)
	fake := hatest.New(t)
	id, keyText := addInstance(t, m, "Thuis")
	key, err := enroll.Decode(keyText)
	if err != nil {
		t.Fatal(err)
	}
	runConnector(t, &connector.Connector{Key: key, Client: ha.New(fake.URL, hatest.Token), Mode: "app",
		StatePath: filepath.Join(t.TempDir(), "state.json"), Version: "test", NoRestart: true, NoInstall: true, NoBackup: true})
	waitFor(t, "online with status", func() bool {
		v := m.testView(id)
		return v.Online && v.Status != nil
	})
	want := []string{proto.DeniedRestart, proto.DeniedInstall, proto.DeniedBackup}
	if got := m.testView(id).Denied; !slices.Equal(got, want) {
		t.Fatalf("denied = %v, want %v", got, want)
	}
	// The connector refuses, whatever the manager thinks.
	for _, req := range []proto.Request{{Op: proto.OpRestart, Restart: "core"}, {Op: proto.OpInstall, EntityIDs: []string{"update.home_assistant_core_update"}},
		{Op: proto.OpSkip, EntityIDs: []string{"update.home_assistant_core_update"}}, {Op: proto.OpBackup}} {
		if _, err := m.call(id, req, 5*time.Second); err == nil || !strings.Contains(err.Error(), "switched off") {
			t.Errorf("%s: %v", req.Op, err)
		}
	}
	if err := m.install(id, []string{"update.home_assistant_core_update"}, false); err == nil || !strings.Contains(err.Error(), "switched that off") {
		t.Errorf("install: %v", err)
	}
	if len(fake.Installed()) != 0 {
		t.Errorf("something was installed: %v", fake.Installed())
	}
}

func TestMailWithoutEncryptionIsAskedFor(t *testing.T) {
	c := newCustomers(t)
	body := func(host, more string) string {
		return `{"kinds":{},"offline_minutes":5,"mail_enabled":true,"mail_host":"` + host + `","mail_port":25,"mail_security":"none","mail_from":"a@example.com","mail_to":["b@example.com"]` + more + `}`
	}
	put := func(b string) *httptest.ResponseRecorder { return c.sure(c.boss, "PUT", "/api/notify", b) }
	if w := put(body("mail.example.net", "")); w.Code != 400 || !strings.Contains(w.Body.String(), "without encryption") {
		t.Fatalf("not asked for: %d %s", w.Code, w.Body)
	}
	if w := put(body("mail.example.net", `,"mail_plain_ok":true`)); w.Code != 200 {
		t.Fatalf("asked for: %d %s", w.Code, w.Body)
	}
	if w := put(body("mail.example.net", "")); w.Code != 200 {
		t.Fatalf("saved before: %d %s", w.Code, w.Body)
	}
	if w := put(body("127.0.0.1", "")); w.Code != 200 {
		t.Fatalf("this machine: %d %s", w.Code, w.Body)
	}
}
