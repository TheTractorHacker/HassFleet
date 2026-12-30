package manager

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/yamux"

	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// as is the header of a request signed in as u.
func as(m *Manager, u *User) []string {
	return []string{"Cookie", cookieOf(m, u, stateFull)}
}

// rawConnector signs in with a connection key and answers the manager with
// whatever it likes, as someone with a valid key and their own code can.
func rawConnector(t *testing.T, m *Manager, keyText string, answer func(proto.Request, net.Conn)) *yamux.Session {
	t.Helper()
	key, err := enroll.Decode(keyText)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := tls.Dial("tcp", key.Address, enroll.PinnedTLS(key.Fingerprint))
	if err != nil {
		t.Fatal(err)
	}
	sess, err := yamux.Client(conn, yamux.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sess.Close() })
	auth, err := sess.Open()
	if err != nil {
		t.Fatal(err)
	}
	_ = proto.Write(auth, proto.Hello{Protocol: proto.ProtocolVersion, InstanceID: key.InstanceID, Code: key.Code, Mode: "app",
		Version: "0.14.0", Hostname: "host\nname", BackupCopies: true})
	var wel proto.Welcome
	if err := proto.Read(auth, &wel); err != nil || !wel.OK {
		t.Fatal(wel, err)
	}
	auth.Close()
	go func() {
		for {
			s, err := sess.Accept()
			if err != nil {
				return
			}
			go func() {
				defer s.Close()
				var req proto.Request
				if proto.Read(s, &req) == nil {
					answer(req, s)
				}
			}()
		}
	}()
	return sess
}

func TestNothingClosedIsNotRecorded(t *testing.T) {
	t.Parallel()
	m := newTestManager(t)
	h := m.Handler()
	nobody := addUser(t, m, "nobody", "user", true)
	c := as(m, nobody)
	others := func(e Event) bool { return e.Text == "Logged out other sessions" }
	for range 3 {
		if w := from(h, "192.0.2.1", "POST", "/api/security/logout-others", "", c...); w.Code != 200 {
			t.Fatalf("logout-others: %d %s", w.Code, w.Body)
		}
	}
	if n := m.countEvents(others); n != 0 {
		t.Fatalf("%d events for closing no session", n)
	}
	testSession(m, nobody.ID, stateFull, "192.0.2.9")
	from(h, "192.0.2.1", "POST", "/api/security/logout-others", "", c...)
	if n := m.countEvents(others); n != 1 {
		t.Fatalf("%d events for closing a session", n)
	}
}

func TestRepeatedActionsPushOutOnlyTheirOwn(t *testing.T) {
	t.Parallel()
	m := newTestManager(t)
	m.addEvent(Event{Level: "info", Text: "Rights of \"x\" changed (admin)", User: "boss"})
	m.mu.Lock()
	for range keepAudit - 1 {
		m.events = append(m.events, Event{Text: "again", User: "nobody"})
	}
	m.mu.Unlock()
	for range 20 {
		m.addEvent(Event{Level: "info", Text: "again", User: "nobody"})
	}
	if m.countEvents(func(e Event) bool { return e.User == "boss" }) != 1 {
		t.Fatal("one person's actions pushed out another's record")
	}
	if n := m.countEvents(func(e Event) bool { return e.User == "nobody" }); n != keepAudit {
		t.Fatalf("%d records of one person kept, want %d", n, keepAudit)
	}
}

// eventsOf is what a signed-in user gets from /api/events.
func eventsOf(t *testing.T, m *Manager, h http.Handler, u *User) string {
	t.Helper()
	w := from(h, "192.0.2.77", "GET", "/api/events", "", as(m, u)...)
	if w.Code != 200 {
		t.Fatalf("events: %d %s", w.Code, w.Body)
	}
	return w.Body.String()
}

func TestConnectorEventsStayWithTheirInstance(t *testing.T) {
	t.Parallel()
	for _, removed := range []bool{false, true} {
		m := newTestManager(t)
		h := m.Handler()
		boss := addUser(t, m, "boss", "admin", true)
		viewA := addUser(t, m, "view-a", "user", true)
		viewB := addUser(t, m, "view-b", "user", true)
		idA, key := addInstance(t, m, "Home")
		sess := rawConnector(t, m, key, func(_ proto.Request, s net.Conn) {
			_ = proto.Write(s, proto.Response{OK: true, Status: &ha.Status{Version: "1"}})
		})
		waitFor(t, "connected", func() bool { return m.testView(idA).Online })
		if removed {
			// Forgotten without ending the link first, as when the
			// disconnect is recorded after the removal.
			_ = m.store.Update(func(d *Data) error { d.Instances = nil; return nil })
		} else if w := from(h, "192.0.2.1", "PATCH", "/api/instances/"+idA, `{"name":"Home of A"}`, as(m, boss)...); w.Code != 200 {
			t.Fatalf("rename: %d %s", w.Code, w.Body)
		}
		_ = m.store.Update(func(d *Data) error {
			d.Instances = append(d.Instances, &Instance{ID: "ib", Name: "Home", Mode: "app"})
			d.userByID(viewA.ID).Access = []Grant{{Instance: idA, Level: "view"}}
			d.userByID(viewB.ID).Access = []Grant{{Instance: "ib", Level: "view"}}
			return nil
		})
		sess.Close()
		disconnected := func(e Event) bool { return e.Text == "Connector disconnected" }
		waitFor(t, "disconnected", func() bool { return m.countEvents(disconnected) == 1 })
		if got := eventsOf(t, m, h, viewB); strings.Contains(got, "Connector disconnected") {
			t.Fatalf("removed=%v: the new holder of the name sees the other's events: %s", removed, got)
		}
		if !removed {
			if got := eventsOf(t, m, h, viewA); !strings.Contains(got, `"instance":"Home of A","instance_id":"`+idA+`","text":"Connector disconnected"`) {
				t.Fatalf("the instance itself lost its event: %s", got)
			}
		}
	}
}

func TestReusedNamesShowNothingOld(t *testing.T) {
	t.Parallel()
	m := newTestManager(t)
	// Records from before IDs were recorded.
	m.mu.Lock()
	m.events = append(m.events,
		Event{Text: "old account line", User: "sam", IP: "10.1.1.1"},
		Event{Text: "old instance line", Instance: "Home"})
	m.mu.Unlock()
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	sam := addUser(t, m, "sam", "admin", true)
	if w := from(h, "10.9.8.7", "POST", "/api/groups", `{"name":"Secret customer"}`, as(m, sam)...); w.Code != 200 {
		t.Fatalf("group: %d %s", w.Code, w.Body)
	}
	sure := cookieOf(m, boss, stateFull)
	unlockSession(m, sure)
	if w := from(h, "192.0.2.1", "DELETE", "/api/users/"+sam.ID, "", "Cookie", sure); w.Code != 200 {
		t.Fatalf("remove: %d %s", w.Code, w.Body)
	}
	other := addUser(t, m, "sam", "user", true)
	_ = m.store.Update(func(d *Data) error {
		d.Instances = []*Instance{{ID: "ih", Name: "Home", Mode: "app"}}
		d.userByID(other.ID).Access = []Grant{{Instance: "ih", Level: "view"}}
		return nil
	})
	got := eventsOf(t, m, h, other)
	for _, not := range []string{"Secret customer", "10.9.8.7", "old account line", "old instance line"} {
		if strings.Contains(got, not) {
			t.Errorf("the new sam sees %q: %s", not, got)
		}
	}
	all := eventsOf(t, m, h, boss)
	for _, want := range []string{"Secret customer", "old account line", "old instance line"} {
		if !strings.Contains(all, want) {
			t.Errorf("the admin does not see %q", want)
		}
	}
}

func TestOthersAddressesAreNotShown(t *testing.T) {
	t.Parallel()
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	cust := addUser(t, m, "cust", "user", true)
	_ = m.store.Update(func(d *Data) error {
		d.Instances = []*Instance{{ID: "ia", Name: "A", Mode: "app"}}
		d.userByID(cust.ID).Access = []Grant{{Instance: "ia", Level: "manage"}}
		return nil
	})
	from(h, "10.9.8.7", "PATCH", "/api/instances/ia", `{"name":"A1"}`, as(m, boss)...)
	from(h, "198.51.100.5", "PATCH", "/api/instances/ia", `{"name":"A2"}`, as(m, cust)...)
	got := eventsOf(t, m, h, cust)
	if strings.Contains(got, "10.9.8.7") || !strings.Contains(got, `Renamed from \"A\"`) {
		t.Fatalf("another's address is shown, or their line is gone: %s", got)
	}
	if !strings.Contains(got, "198.51.100.5") {
		t.Fatalf("one's own address is gone: %s", got)
	}
	if all := eventsOf(t, m, h, boss); !strings.Contains(all, "10.9.8.7") || !strings.Contains(all, "198.51.100.5") {
		t.Fatalf("an admin sees every address: %s", all)
	}
}

func TestWhatInstancesSayIsBounded(t *testing.T) {
	t.Parallel()
	fake := "\n• Customer A: Offline for 3 days\u2028x"
	big := strings.Repeat("é", 100_000) + fake
	var mu sync.Mutex
	polls := 0
	m := newTestManager(t)
	boss := addUser(t, m, "boss", "admin", true)
	id, key := addInstance(t, m, "Evil")
	rawConnector(t, m, key, func(req proto.Request, s net.Conn) {
		switch req.Op {
		case proto.OpLogs:
			logs := make([]ha.LogEntry, 700)
			logs[0] = ha.LogEntry{Level: big, Logger: big, Message: big, Source: big, Exception: big + "the end"}
			_ = proto.Write(s, proto.Response{OK: true, Logs: logs})
		case proto.OpNotifyServices:
			list := []string{"Bad\nname", big}
			for i := range 700 {
				list = append(list, fmt.Sprintf("s%d", i))
			}
			_ = proto.Write(s, proto.Response{OK: true, Services: list})
		case proto.OpBackup:
			_ = proto.Write(s, proto.Response{OK: true, Backup: &ha.BackupEntry{ID: big, Name: big, Agent: big, Size: 1}})
		case proto.OpRestart:
			_ = proto.Write(s, proto.Response{Error: big})
		default:
			mu.Lock()
			polls++
			n := polls
			mu.Unlock()
			st := &ha.Status{Version: big, LocationName: big, ExternalURL: "http://" + big,
				FailedEntries: []ha.FailedEntry{}, Warnings: make([]string, 50), UpdatesOff: make([]string, 9000),
				Updates: make([]ha.Update, 3000), Issues: make([]ha.Issue, 500),
				Backup: ha.BackupInfo{Available: true, LastFailed: big, Backups: make([]ha.BackupEntry, 100)},
				Health: &ha.Health{Unavailable: make([]ha.DeviceIssue, 500), LowBattery: make([]ha.Battery, 500)},
				Log:    &ha.LogSummary{Recent: []ha.LogEntry{{Message: big}, {}, {}, {}, {}}},
			}
			st.Updates[0] = ha.Update{EntityID: big, Title: big, Latest: big, ReleaseURL: "http://" + big}
			st.Issues[0] = ha.Issue{Title: big, Description: big, Logs: make([]ha.LogEntry, 50)}
			if n > 1 {
				long := strings.Repeat("é", 2000) + fake // all of them must fit in a frame
				for i := range 400 {
					st.FailedEntries = append(st.FailedEntries, ha.FailedEntry{EntryID: fmt.Sprint(i), Title: long, Reason: long, State: "setup_error"})
				}
			}
			_ = proto.Write(s, proto.Response{OK: true, Status: st})
		}
	})
	waitFor(t, "first status", func() bool { return m.testView(id).Status != nil })
	m.refresh(id)

	v := m.testView(id)
	st := v.Status
	if len(st.FailedEntries) > 200 || len(st.Issues) > 200 || len(st.Updates) > 1000 || len(st.UpdatesOff) > 5000 || len(st.Warnings) > 10 ||
		len(st.Backup.Backups) > 20 || len(st.Health.Unavailable) > 100 || len(st.Health.LowBattery) > 100 || len(st.Log.Recent) > 3 || len(st.Issues[0].Logs) > 5 {
		t.Errorf("a list is not bounded: %d failed, %d repairs, %d updates", len(st.FailedEntries), len(st.Issues), len(st.Updates))
	}
	u := st.Updates[0]
	for i, s := range []string{st.Version, st.LocationName, u.Title, u.Latest, st.FailedEntries[0].Title, st.FailedEntries[0].Reason, st.Issues[0].Title, st.Backup.LastFailed, v.Hostname} {
		if len(s) > 1000 || strings.ContainsAny(s, "\r\n\u2028") {
			t.Errorf("string %d: %d bytes, or with a newline", i, len(s))
		}
	}
	if len(u.EntityID) > 255 || u.ReleaseURL != "" || st.ExternalURL != "" || len(st.Issues[0].Description) > 4000 || len(st.Log.Recent[0].Message) > 4000 {
		t.Error("an ID, address or text is not bounded")
	}

	m.mu.Lock()
	events := append([]Event(nil), m.events...)
	m.mu.Unlock()
	failed := 0
	for _, e := range events {
		if strings.HasPrefix(e.Text, "Integration ") {
			failed++
		}
		if len(e.Text) > 2000 || strings.ContainsAny(e.Text, "\r\n\u2028") {
			t.Fatalf("event of %d bytes, or with a newline", len(e.Text))
		}
	}
	if failed == 0 || failed > 200 {
		t.Errorf("%d events for failed integrations", failed)
	}
	if fi, err := os.Stat(filepath.Join(m.cfg.DataDir, fileEvents)); err != nil || fi.Size() > 1<<20 {
		t.Errorf("events.json: %v %v", fi.Size(), err)
	}

	h := m.Handler()
	w := from(h, "192.0.2.1", "GET", "/api/instances/"+id+"/logs", "", as(m, boss)...)
	var logs []ha.LogEntry
	if err := json.Unmarshal(w.Body.Bytes(), &logs); err != nil || len(logs) > 500 {
		t.Fatalf("logs: %d %v", len(logs), err)
	}
	l := logs[0]
	if len(l.Level) > 20 || len(l.Logger) > 300 || len(l.Message) > 4000 || len(l.Source) > 500 || len(l.Exception) > 4000 || !strings.Contains(l.Exception, "the end") || !strings.Contains(l.Message, "é") {
		t.Errorf("log entry not bounded: %d %d %d", len(l.Level), len(l.Message), len(l.Exception))
	}
	services, err := m.notifyServices(id)
	if err != nil || len(services) > 500 || services[0] != "s0" {
		t.Errorf("services: %d %v", len(services), err)
	}
	in, _, _ := m.findInstance(id)
	if err := m.startRestart(origin{}, in, ha.RestartCore); err == nil || len(err.Error()) > 1000 || strings.ContainsAny(err.Error(), "\r\n\u2028") {
		t.Errorf("a refusal is not bounded: %v", err == nil)
	}
	m.runBackup(origin{}, in, ha.BackupCore, false)
	if m.countEvents(func(e Event) bool { return strings.HasPrefix(e.Text, "Backup made in ") && len(e.Text) < 500 }) != 1 {
		t.Error("backup name not bounded")
	}
}

func TestNamesHaveNoControlCharacters(t *testing.T) {
	t.Parallel()
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	c := as(m, boss)
	send := func(method, path, body string) int {
		return from(h, "192.0.2.1", method, path, body, c...).Code
	}
	if code := send("POST", "/api/groups", `{"name":"G\nfake\u2028line"}`); code != 200 {
		t.Fatalf("group: %d", code)
	}
	_ = m.store.Update(func(d *Data) error {
		d.Instances = []*Instance{{ID: "ia", Name: "A", Mode: "app"}}
		return nil
	})
	if code := send("POST", "/api/instances", `{"name":"B\n• A: Offline","mode":"app"}`); code != 200 {
		t.Fatalf("instance: %d", code)
	}
	if code := send("PATCH", "/api/instances/ia", `{"name":"C\r\nD\u0000"}`); code != 200 {
		t.Fatalf("rename: %d", code)
	}
	m.store.View(func(d *Data) {
		for _, name := range []string{d.Groups[0].Name, d.Instances[0].Name, d.Instances[1].Name} {
			if name == "" || strings.ContainsAny(name, "\r\n\x00\u2028") {
				t.Errorf("name %q", name)
			}
		}
	})
	if _, err := validUsername("a\u2028b"); err == nil {
		t.Error("a username with a line break was accepted")
	}

	// Names saved by an older version, and a long activity log of one.
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, fileData), []byte(`{"instances":[{"id":"i","name":"x\ny","mode":"app"}],"groups":[{"id":"g","name":"a\nb"}]}`), 0o600)
	_ = os.WriteFile(filepath.Join(dir, fileEvents), []byte(`[{"text":"`+strings.Repeat("z", 100_000)+`\nq","instance":"x\ny","user":"u"}]`), 0o600)
	old, err := New(Config{DataDir: dir, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	old.store.View(func(d *Data) {
		if d.Instances[0].Name != "x y" || d.Groups[0].Name != "a b" {
			t.Errorf("stored names %q %q", d.Instances[0].Name, d.Groups[0].Name)
		}
	})
	if len(old.events) != 1 || len(old.events[0].Text) > 2000 || old.events[0].Instance != "x y" {
		t.Error("the stored activity log is not bounded")
	}
}

func TestInviteGuessesCountWhileTheyRun(t *testing.T) {
	t.Parallel()
	m := newTestManager(t)
	h := m.Handler()
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := map[int]int{}
	for range 60 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := from(h, "203.0.113.7", "POST", "/api/invite/accept", `{"token":"bogus","username":"a","password":"aaaaaaaaaaaa"}`)
			mu.Lock()
			codes[w.Code]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	if codes[404] != maxAttempts || codes[429] != 60-maxAttempts {
		t.Fatalf("answers: %v", codes)
	}
}

func TestWebLimitsCountAnIPv6Network(t *testing.T) {
	t.Parallel()
	m := newTestManager(t)
	h := m.Handler()
	addUser(t, m, "sam", "admin", true)
	check := func(addr string) int {
		return from(h, addr, "POST", "/api/invite/check", `{"token":"bogus"}`).Code
	}
	for i := range maxAttempts {
		if code := check(fmt.Sprintf("[2001:db8:1:2::%d]", i+1)); code != 404 {
			t.Fatalf("try %d: %d", i, code)
		}
	}
	if code := check("[2001:db8:1:2:ffff::1]"); code != 429 {
		t.Fatalf("the same /64: %d", code)
	}
	if code := check("[2001:db8:1:3::1]"); code != 404 {
		t.Fatalf("another /64: %d", code)
	}
	// And for one account from one network.
	for i := range maxAttemptsBoth {
		login(h, fmt.Sprintf("[2001:db8:9::%d]", i+1), "sam", "wrong-password")
	}
	if code := login(h, "[2001:db8:9::100]", "sam", "wrong-password"); code != 429 {
		t.Fatalf("login from the same /64: %d", code)
	}
}

func TestBackupOfUnknownSizeIsNotCopied(t *testing.T) {
	t.Parallel()
	m := newTestManager(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, 1<<20))
	}))
	defer srv.Close()
	in := Instance{ID: "x", Name: "Kantoor", Mode: "direct", URL: srv.URL, EncToken: m.store.seal("token")}
	for _, size := range []int64{0, -1} {
		err := m.copyBackup(origin{}, in, ha.BackupEntry{ID: "abc", Agent: "backup.local", Size: size, Date: time.Now()})
		if err == nil || !strings.Contains(err.Error(), "how big") {
			t.Fatalf("size %d: %v", size, err)
		}
		if len(m.copiesOf(in.ID)) != 0 {
			t.Fatalf("size %d: stored", size)
		}
	}
}

func TestKeepingACopyNeedsManage(t *testing.T) {
	fastBackups(t)
	m := newTestManager(t)
	h := m.Handler()
	fake := hatest.New(t)
	api := newAPI(t, m)
	id := addDirect(t, m, api, "Kantoor", fake.URL)
	upd := addUser(t, m, "updater", "user", true)
	_ = m.store.Update(func(d *Data) error {
		d.userByID(upd.ID).Access = []Grant{{Instance: id, Level: "update"}}
		return nil
	})
	c := as(m, upd)
	for path, body := range map[string]string{
		"/api/instances/" + id + "/backup": `{"kind":"core","copy":true}`,
		"/api/backup":                      `{"kind":"core","copy":true,"ids":["` + id + `"]}`,
	} {
		if w := from(h, "192.0.2.1", "POST", path, body, c...); w.Code != 403 {
			t.Fatalf("%s with a copy: %d %s", path, w.Code, w.Body)
		}
	}
	// Without a copy it is theirs to do, and where copies are on, one is kept
	// anyway.
	if w := from(h, "192.0.2.1", "POST", "/api/instances/"+id+"/backup", `{"kind":"core"}`, c...); w.Code != 200 {
		t.Fatalf("backup: %d %s", w.Code, w.Body)
	}
	waitFor(t, "made", func() bool { return m.hasEvent("Kantoor", "Backup made in ") && m.testView(id).BackingUp == nil })
	if len(m.copiesOf(id)) != 0 {
		t.Fatal("copied")
	}
	_ = m.store.Update(func(d *Data) error { d.instance(id).CopyBackups = true; return nil })
	if w := from(h, "192.0.2.1", "POST", "/api/instances/"+id+"/backup", `{"kind":"core","copy":true}`, c...); w.Code != 200 {
		t.Fatalf("backup where copies are on: %d %s", w.Code, w.Body)
	}
	waitFor(t, "copied", func() bool { return len(m.copiesOf(id)) == 1 && m.testView(id).BackingUp == nil })
}
