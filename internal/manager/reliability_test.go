package manager

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
)

// Backups that simply stop are noticed: the last one stays the same, and only
// time passes.
func TestBackupGoingTooOldIsReported(t *testing.T) {
	m := newTestManager(t)
	fake := hatest.New(t)
	api := newAPI(t, m)
	// Seven days old in a few seconds.
	late := time.Now().Add(5 * time.Second)
	fake.SetNewestBackup(late.Add(-7 * 24 * time.Hour))
	id := addDirect(t, m, api, "Kantoor", fake.URL)
	tooOld := func(e Event) bool { return e.Text == "No backup in the last 7 days" && e.Kind == kindBackup }
	m.refresh(id)
	if m.countEvents(tooOld) != 0 {
		t.Fatal("told too early")
	}
	time.Sleep(time.Until(late) + 100*time.Millisecond)
	m.refresh(id)
	m.refresh(id)
	if n := m.countEvents(tooOld); n != 1 {
		t.Fatalf("told %d times", n)
	}
}

// A backup that Home Assistant made by itself and that failed is told, once.
// One that HassFleet asked for is not told twice.
func TestFailedBackupIsReportedOnce(t *testing.T) {
	fastBackups(t)
	m := newTestManager(t)
	fake := hatest.New(t)
	api := newAPI(t, m)
	id := addDirect(t, m, api, "Zolder", fake.URL)
	failed := func(e Event) bool {
		return strings.HasPrefix(e.Text, "Backup failed in Home Assistant") && e.Kind == kindBackup
	}

	fake.FailNextBackup("upload_failed")
	if _, err := ha.New(fake.URL, hatest.Token).Backup(context.Background(), ha.BackupAuto); err == nil {
		t.Fatal("the backup did not fail")
	}
	m.refresh(id)
	m.refresh(id)
	if n := m.countEvents(failed); n != 1 || !m.hasEvent("Zolder", "Backup failed in Home Assistant: upload failed") {
		t.Fatalf("told %d times", n)
	}

	fake.FailNextBackup("no_space")
	if code, out := api.send("POST", "/api/instances/"+id+"/backup", `{"kind":"auto"}`); code != 200 {
		t.Fatalf("backup: %d %v", code, out)
	}
	waitFor(t, "failure reported", func() bool { return m.hasEvent("Zolder", "Backup not made: the backup failed: no space") })
	m.refresh(id)
	if n := m.countEvents(failed); n != 1 {
		t.Fatalf("HassFleet's own backup was told twice: %d", n)
	}

	// One that fails while HassFleet copies the backup it made is another one.
	m.mu.Lock()
	m.getLive(id).backupAt, m.getLive(id).copying = time.Now(), "b"
	m.mu.Unlock()
	fake.FailNextBackup("upload_failed")
	if _, err := ha.New(fake.URL, hatest.Token).Backup(context.Background(), ha.BackupAuto); err == nil {
		t.Fatal("the backup did not fail")
	}
	m.refresh(id)
	if n := m.countEvents(failed); n != 2 {
		t.Fatalf("a failure during a copy was not told: %d", n)
	}
}

// Manual backups of Home Assistant only must not push out the last full one.
func TestNewestAutomaticCopyIsKept(t *testing.T) {
	list := []Copy{{ID: "1"}, {ID: "2"}, {ID: "3", Automatic: true, Problem: "x"}, {ID: "4", Automatic: true}, {ID: "5", Automatic: true}}
	ids := func(l []Copy) (s string) {
		for _, c := range l {
			s += c.ID
		}
		return s
	}
	if kept, drop := splitCopies(list, 2); ids(kept) != "124" || ids(drop) != "35" {
		t.Fatalf("kept %s, dropped %s", ids(kept), ids(drop))
	}
	// It counts for the number to keep when it is among the newest.
	list = []Copy{{ID: "1", Automatic: true}, {ID: "2"}, {ID: "3"}}
	if kept, drop := splitCopies(list, 2); ids(kept) != "12" || ids(drop) != "3" {
		t.Fatalf("kept %s, dropped %s", ids(kept), ids(drop))
	}
}

// An automatic backup is copied also when there are enough newer manual
// copies, as it is kept beside them.
func TestAutomaticBackupIsCopiedBesideManualOnes(t *testing.T) {
	m := newTestManager(t)
	fake := hatest.New(t)
	api := newAPI(t, m)
	id := addDirect(t, m, api, "Kantoor", fake.URL)
	_ = m.store.Update(func(d *Data) error { d.KeepCopies, d.instance(id).CopyBackups = 1, true; return nil })
	m.mu.Lock()
	m.copies[id] = []Copy{{ID: "manual", Date: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}}
	m.mu.Unlock()
	m.refresh(id)
	waitFor(t, "copied", func() bool { return m.hasEvent("Kantoor", "Backup copied to HassFleet") })
	if c := m.copiesOf(id); len(c) != 2 || c[1].ID != "b" {
		t.Fatalf("copies: %+v", c)
	}
}

// A large copy takes longer to send than the server's WriteTimeout.
func TestSlowCopyDownloadIsNotCutOff(t *testing.T) {
	m := newTestManager(t)
	srv := httptest.NewUnstartedServer(m.Handler())
	srv.Config.ReadTimeout, srv.Config.WriteTimeout = 300*time.Millisecond, 300*time.Millisecond
	srv.Start()
	t.Cleanup(srv.Close)
	api := apiClient{t, srv.URL, signedIn(t, m)}
	id, _ := addInstance(t, m, "Thuis")
	const size = 64 << 20 // more than the buffers of a connection take
	dir := m.copyDir(id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "big.tar"), make([]byte, size), 0o600); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.copies[id] = []Copy{{ID: "big", Size: size}}
	m.mu.Unlock()

	unlockSession(m, api.cookie)
	req, _ := http.NewRequest("GET", api.url+"/api/instances/"+id+"/copies/big", nil)
	req.Header.Set("Cookie", api.cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	time.Sleep(900 * time.Millisecond)
	if n, err := io.Copy(io.Discard, resp.Body); err != nil || n != size {
		t.Fatalf("got %d of %d bytes: %v", n, size, err)
	}
}

// An update entity that is unavailable, as while a device reboots, or not
// loaded yet is not an update that went well.
func TestUnavailableUpdateIsNotDone(t *testing.T) {
	fake := hatest.New(t)
	c := ha.New(fake.URL, hatest.Token)
	const id = "update.zigbee2mqtt_update"
	// The status as it arrives from a connector.
	status := func() *ha.Status {
		st, err := c.Status(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(st)
		out := &ha.Status{}
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	start := time.Now()
	l := &live{updating: start, updFrom: map[string]ha.Update{id: {EntityID: id, Title: "Zigbee2MQTT", Installed: "2.6.1", Latest: "2.7.0"}}}
	for _, state := range []string{"unavailable", "unknown", ""} {
		fake.SetUpdateState(id, state)
		st := status()
		for range 4 {
			if done, ok, failed := l.updateProgress(st, start.Add(time.Minute)); done {
				t.Fatalf("done while the entity is %q: %v %v", state, ok, failed)
			}
		}
	}
	fake.SetUpdateState(id, "off")
	if done, ok, _ := l.updateProgress(status(), start.Add(time.Minute)); !done || len(ok) != 1 {
		t.Fatalf("finished update not seen: %v %v", done, ok)
	}
}

// No restart, reboot or update while a backup or restore runs.
func TestNoRestartOrUpdateDuringBackup(t *testing.T) {
	fastBackups(t)
	hatest.BackupTime = 2 * time.Second
	m := newTestManager(t)
	fake := hatest.New(t)
	api := newAPI(t, m)
	id := addDirect(t, m, api, "Kantoor", fake.URL)
	refused := func(what string) {
		t.Helper()
		for path, body := range map[string]string{
			"/restart": `{"kind":"host"}`,
			"/install": `{"entity_ids":["update.zigbee2mqtt_update"]}`,
		} {
			code, out := api.send("POST", "/api/instances/"+id+path, body)
			if msg, _ := out["error"].(string); code != 400 || !strings.Contains(msg, "busy with a backup") {
				t.Fatalf("%s %s: %d %v", path, what, code, out)
			}
		}
		if len(fake.Restarts()) != 0 || len(fake.Installed()) != 0 {
			t.Fatalf("%s: restarted %v, installed %v", what, fake.Restarts(), fake.Installed())
		}
	}

	if code, out := api.send("POST", "/api/instances/"+id+"/backup", `{"kind":"core"}`); code != 200 {
		t.Fatalf("backup: %d %v", code, out)
	}
	refused("while HassFleet makes a backup")
	waitFor(t, "made", func() bool { return m.hasEvent("Kantoor", "Backup made in ") })
	waitFor(t, "done", func() bool { v := m.testView(id); return v.BackingUp == nil && !v.Status.Backup.Busy })

	// One that Home Assistant makes by itself.
	done := make(chan error, 1)
	go func() {
		_, err := ha.New(fake.URL, hatest.Token).Backup(context.Background(), ha.BackupAuto)
		done <- err
	}()
	waitFor(t, "busy", func() bool { m.refresh(id); return m.testView(id).Status.Backup.Busy })
	refused("while Home Assistant makes a backup")
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// While an update is being asked for, nothing else starts.
func TestNoRestartWhileAnUpdateIsAskedFor(t *testing.T) {
	in := Instance{ID: "x", Name: "Thuis", Mode: "direct"}
	l := &live{lastOK: time.Now(), installing: 1, status: &ha.Status{Backup: ha.BackupInfo{Available: true}}}
	if why := canRestart(in, l, ha.RestartCore); !strings.Contains(why, "updating") {
		t.Fatalf("restart: %q", why)
	}
	if why := canBackup(in, l, ha.BackupAuto); !strings.Contains(why, "updating") {
		t.Fatalf("backup: %q", why)
	}
	l.installing, l.restartQueued = 0, true
	if why := canInstall(in, l); !strings.Contains(why, "restarting") {
		t.Fatalf("update of one that waits to restart: %q", why)
	}
}

// A copy whose details are lost or cut off is still there after a start.
func TestLostCopyDetailsAreRebuilt(t *testing.T) {
	m := newTestManager(t)
	dir := m.copyDir("x")
	_ = os.MkdirAll(dir, 0o700)
	_ = os.WriteFile(filepath.Join(dir, "b.tar"), hatest.BackupContent("b"), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "b.json"), nil, 0o600)
	_ = os.WriteFile(filepath.Join(dir, "a.tar"), hatest.BackupContent("a"), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "a.json.tmp"), []byte(`{"id":`), 0o600)
	m.loadCopies()
	c := m.copiesOf("x")
	if len(c) != 2 {
		t.Fatalf("copies: %+v", c)
	}
	for _, x := range c {
		if x.Name != "Backup "+x.ID || x.Size != int64(len(hatest.BackupContent(x.ID))) ||
			!x.Date.Equal(time.Date(2026, 12, 9, 3, 0, 0, 0, time.UTC)) {
			t.Fatalf("rebuilt: %+v", x)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "a.json.tmp")); !os.IsNotExist(err) {
		t.Fatal("half written details kept")
	}
	if !m.hasEvent("", "The details of a backup copy were lost") {
		t.Fatal("nothing said about it")
	}
	m.checkCopies()
	m.loadCopies()
	if c := m.copiesOf("x"); len(c) != 2 || c[0].SHA256 == "" || c[0].Problem != "" {
		t.Fatalf("after the check: %+v", c)
	}
}

// The details are replaced whole, never emptied first: a second name for the
// old file still reads as it was.
func TestCopyDetailsAreReplacedWhole(t *testing.T) {
	m := newTestManager(t)
	fake := hatest.New(t)
	dir := m.copyDir("x")
	_ = os.MkdirAll(dir, 0o700)
	const old = `{"id":"b","date":"2026-12-09T03:00:00Z"}`
	details, other := filepath.Join(dir, "b.json"), filepath.Join(t.TempDir(), "old.json")
	unchanged := func(after string) {
		t.Helper()
		if raw, _ := os.ReadFile(other); string(raw) != old {
			t.Fatalf("%s wrote over the file: %q", after, raw)
		}
		if raw, _ := os.ReadFile(details); string(raw) == old {
			t.Fatalf("%s did not write", after)
		}
	}
	link := func() {
		t.Helper()
		_ = os.Remove(details)
		_ = os.Remove(other)
		if err := os.WriteFile(details, []byte(old), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(details, other); err != nil {
			t.Fatal(err)
		}
	}

	_ = os.WriteFile(filepath.Join(dir, "b.tar"), hatest.BackupContent("b"), 0o600)
	link()
	m.loadCopies()
	m.checkCopies()
	unchanged("the check")

	link()
	in := Instance{ID: "x", Name: "Kantoor", Mode: "direct", URL: fake.URL, EncToken: m.store.seal(hatest.Token)}
	if err := m.copyBackup(origin{}, in, ha.BackupEntry{ID: "b", Agent: "hassio.local", Size: int64(len(hatest.BackupContent("b")))}); err != nil {
		t.Fatal(err)
	}
	unchanged("a new copy")
}
