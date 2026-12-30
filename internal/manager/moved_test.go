package manager

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// A home can change customer while something that was asked of it waits, runs
// or is still to be seen. What comes of it stays with the customer it was asked
// for: these tests move a home of A to B in the middle of things.

type movers struct {
	*customers
	sam *User // staff for B only
}

// movingHome is a home of A on a fake Home Assistant.
type movingHome struct {
	w      *movers
	id     string
	name   string
	fake   *hatest.Fake
	url    string
	during atomic.Pointer[hook]
	down   atomic.Bool // answers nothing new
}

type hook struct {
	path string
	do   func()
}

func newMovers(t *testing.T) *movers {
	t.Helper()
	w := &movers{customers: newCustomers(t)}
	w.sam = addUser(t, w.m, "sam", "user", true)
	_ = w.m.store.Update(func(d *Data) error {
		d.userByID(w.sam.ID).Access = []Grant{{Group: w.b, Level: "manage"}}
		return nil
	})
	return w
}

func (w *movers) home(t *testing.T, name string) *movingHome {
	t.Helper()
	h := &movingHome{w: w, name: name, fake: hatest.NewFake()}
	h.fake.SetDowntime(time.Second)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if h.down.Load() {
			rw.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if k := h.during.Load(); k != nil && strings.Contains(r.URL.Path, k.path) && h.during.CompareAndSwap(k, nil) {
			k.do()
		}
		h.fake.ServeHTTP(rw, r)
	}))
	t.Cleanup(srv.Close)
	h.url = srv.URL
	res := w.as(w.boss, "POST", "/api/instances", `{"name":"`+name+`","mode":"direct","url":"`+srv.URL+`","token":"`+hatest.Token+`","group":"`+w.a+`"}`)
	var out struct {
		ID string `json:"id"`
	}
	if _ = json.Unmarshal(res.Body.Bytes(), &out); res.Code != 200 || out.ID == "" {
		t.Fatalf("add: %d %s", res.Code, res.Body)
	}
	h.id = out.ID
	waitFor(t, name+" read", func() bool {
		w.m.mu.Lock()
		defer w.m.mu.Unlock()
		l := w.m.live[h.id]
		return l != nil && l.backupStatus != nil && l.lastError == ""
	})
	return h
}

// move gives the home to B, as an admin does.
func (h *movingHome) move() { h.moveTo(h.w.b) }

func (h *movingHome) moveTo(group string) {
	_ = h.w.m.store.Update(func(d *Data) error {
		d.instance(h.id).moveTo(group, time.Now().UTC())
		d.dropHomeGrants([]string{h.id})
		return nil
	})
}

// line waits for the line that begins with start.
func (h *movingHome) line(t *testing.T, start string) (e Event) {
	t.Helper()
	waitFor(t, start, func() bool {
		h.w.m.mu.Lock()
		defer h.w.m.mu.Unlock()
		for _, x := range h.w.m.events {
			if x.InstID == h.id && strings.HasPrefix(x.Text, start) {
				e = x
				return true
			}
		}
		return false
	})
	return e
}

// ofA checks that a line was filed for A, under the name the home had there.
func (h *movingHome) ofA(t *testing.T, start string) {
	t.Helper()
	if e := h.line(t, start); e.Customer != h.w.a || e.Instance != h.name {
		t.Errorf("%q is filed for %q as %q", e.Text, e.Customer, e.Instance)
	}
}

// read is what u reads of the home: its view and its lines of the activity log.
func (h *movingHome) read(t *testing.T, u *User) (instanceView, string) {
	t.Helper()
	var v instanceView
	view := h.w.seen(t, u, "/api/instances/"+h.id)
	if err := json.Unmarshal([]byte(view), &v); err != nil {
		t.Fatal(err)
	}
	var list []Event
	_ = json.Unmarshal([]byte(h.w.seen(t, u, "/api/events")), &list)
	list = slices.DeleteFunc(list, func(e Event) bool { return e.InstID != h.id })
	raw, _ := json.Marshal(list)
	return v, view + string(raw)
}

// unseen checks that B's staff and customer read none of words, and no outcome.
func (h *movingHome) unseen(t *testing.T, words ...string) {
	t.Helper()
	for _, u := range []*User{h.w.sam, h.w.bert} {
		v, all := h.read(t, u)
		if v.Outcome != nil {
			t.Errorf("%s sees how it ended: %+v", u.Username, *v.Outcome)
		}
		for _, word := range words {
			if strings.Contains(all, word) {
				t.Errorf("%s reads %q", u.Username, word)
			}
		}
	}
}

func (h *movingHome) post(t *testing.T, u *User, path, body string) {
	t.Helper()
	if res := h.w.as(u, "POST", path, body); res.Code != 200 {
		t.Fatalf("POST %s: %d %s", path, res.Code, res.Body)
	}
}

// idle waits until nothing runs on the home any more.
func (h *movingHome) idle(t *testing.T) {
	t.Helper()
	waitFor(t, h.name+" idle", func() bool {
		v := h.w.m.testView(h.id)
		return v.BackingUp == nil && v.Restarting == nil && !v.Updating && !v.Copying
	})
}

func slowBackups(t *testing.T) {
	fastBackups(t)
	ha.BackupPoll, hatest.BackupTime = 50*time.Millisecond, time.Second
}

func fullDisk(t *testing.T) {
	was := freeSpace
	freeSpace = func(string) (int64, int64, error) { return 0, 1 << 40, nil }
	t.Cleanup(func() { freeSpace = was })
}

// homeBackup has Home Assistant make a backup by itself.
func (h *movingHome) homeBackup(t *testing.T) error {
	t.Helper()
	_, err := ha.New(h.url, hatest.Token).Backup(context.Background(), ha.BackupAuto)
	return err
}

func TestMovedBackupFailureStays(t *testing.T) {
	slowBackups(t)
	w := newMovers(t)
	h := w.home(t, "Cabin")
	h.fake.FailNextBackup("upload_failed")
	h.post(t, w.boss, "/api/instances/"+h.id+"/backup", `{"kind":"auto"}`)
	h.move()
	h.ofA(t, "Backup not made: the backup failed: upload failed")
	h.idle(t)
	h.unseen(t, "upload failed", "Backup not made", "Backup failed")
	if v, all := h.read(t, w.boss); v.Outcome == nil || v.Status.Backup.LastFailed == "" || !strings.Contains(all, "upload failed") {
		t.Errorf("the admin lost it: %+v", v.Outcome)
	}

	// What B asks next is B's to see, also when it fails for the same reason.
	for _, c := range []struct{ reason, shown string }{{"upload_failed", "upload failed"}, {"disk_full", "disk full"}} {
		h.fake.FailNextBackup(c.reason)
		h.post(t, w.sam, "/api/instances/"+h.id+"/backup", `{"kind":"auto"}`)
		h.idle(t)
		waitFor(t, "B's line", func() bool {
			_, all := h.read(t, w.sam)
			return strings.Contains(all, "Backup not made: the backup failed: "+c.shown)
		})
		for _, u := range []*User{w.sam, w.bert} {
			if v, _ := h.read(t, u); v.Status.Backup.LastFailed != c.shown {
				t.Errorf("%s misses B's own failure: %q", u.Username, v.Status.Backup.LastFailed)
			}
		}
	}
}

// A backup of several homes, with a copy: the second one moves while it waits.
func TestMovedQueuedBackupAndCopyStay(t *testing.T) {
	slowBackups(t)
	fullDisk(t)
	w := newMovers(t)
	first, h := w.home(t, "Shed"), w.home(t, "Cabin")
	w.as(w.boss, "POST", "/api/backup", `{"kind":"core","copy":true,"ids":["`+first.id+`","`+h.id+`"]}`)
	h.move()
	h.ofA(t, "Back up Home Assistant only")
	h.ofA(t, "Backup made in ")
	h.ofA(t, "Backup copy failed: ")
	h.idle(t)
	h.unseen(t, "Backup made in", "Backup copy failed", "not enough room")
}

func TestMovedCopyByItselfStays(t *testing.T) {
	fullDisk(t)
	w := newMovers(t)
	h := w.home(t, "Cabin")
	h.move()
	// The newest backup was made while the home was A's.
	if res := w.as(w.sam, "PUT", "/api/instances/"+h.id+"/copy-backups", `{"on":true}`); res.Code != 200 {
		t.Fatalf("copies on: %d %s", res.Code, res.Body)
	}
	h.ofA(t, "Backup copy failed: ")
	h.idle(t)
	h.unseen(t, "Backup copy failed", "not enough room")
}

// The backup of an update can be made, and copied, after the move.
func TestMovedUpdateBackupCopyStays(t *testing.T) {
	slowBackups(t)
	w := newMovers(t)
	h := w.home(t, "Cabin")
	_ = w.m.store.Update(func(d *Data) error { d.instance(h.id).CopyBackups = true; return nil })
	w.m.refresh(h.id) // copies what there is
	h.idle(t)
	h.post(t, w.boss, "/api/instances/"+h.id+"/install", `{"entity_ids":["update.zigbee2mqtt_update"],"backup":true}`)
	h.move()
	w.m.mu.Lock()
	before := len(w.m.events)
	w.m.mu.Unlock()
	if err := h.homeBackup(t); err != nil {
		t.Fatal(err)
	}
	w.m.refresh(h.id)
	// The lines said since the move about the new backup.
	since := func(start string) (e Event, ok bool) {
		w.m.mu.Lock()
		defer w.m.mu.Unlock()
		for _, x := range w.m.events[before:] {
			if x.InstID == h.id && strings.HasPrefix(x.Text, start) {
				return x, true
			}
		}
		return e, false
	}
	for _, start := range []string{"A new backup was made", "Backup copied to HassFleet: "} {
		waitFor(t, start, func() bool { _, ok := since(start); return ok })
		if e, _ := since(start); e.Customer != w.a {
			t.Errorf("%q is filed for %q", e.Text, e.Customer)
		}
	}
	waitFor(t, "copy done", func() bool { return !w.m.testView(h.id).Copying })
	if _, all := h.read(t, w.sam); strings.Contains(all, "Backup copied") || strings.Contains(all, "A new backup was made") {
		t.Error("B's staff read about the backup of A's update")
	}
}

func TestMovedQueuedRestartStays(t *testing.T) {
	fastRestarts(t)
	w := newMovers(t)
	first, h := w.home(t, "Shed"), w.home(t, "Cabin")
	h.fake.SetBadConfig(true)
	w.as(w.boss, "POST", "/api/restart", `{"kind":"core","ids":["`+first.id+`","`+h.id+`"]}`)
	h.move()
	h.ofA(t, "Restart Home Assistant (one by one")
	h.ofA(t, "Could not restart Home Assistant: ")
	h.idle(t)
	h.unseen(t, "Could not restart", "not valid")
	if v, _ := h.read(t, w.boss); v.Outcome == nil || v.Outcome.OK {
		t.Errorf("the admin lost it: %+v", v.Outcome)
	}
}

// Rights on A do not reach a home that is B's by the time its turn comes.
func TestMovedQueuedRestartNeedsRightsOfNow(t *testing.T) {
	fastRestarts(t)
	w := newMovers(t)
	first, h := w.home(t, "Shed"), w.home(t, "Cabin")
	ann := addUser(t, w.m, "ann", "user", true)
	_ = w.m.store.Update(func(d *Data) error {
		d.userByID(ann.ID).Access = []Grant{{Group: w.a, Level: "manage"}}
		return nil
	})
	w.as(ann, "POST", "/api/restart", `{"kind":"core","ids":["`+first.id+`","`+h.id+`"]}`)
	h.move()
	h.ofA(t, "Not restarted: Cabin was removed, or the right")
	if n := len(h.fake.Restarts()); n != 0 {
		t.Errorf("restarted %d times", n)
	}
	h.unseen(t, "Not restarted")
}

// The home changes customer while it is asked to restart.
func TestMovedRestartStays(t *testing.T) {
	for _, c := range []struct {
		name, line string
		down       time.Duration
	}{
		{"back", "Home Assistant restarted, back after", time.Second},
		{"not back", "Still not back ", time.Minute},
	} {
		t.Run(c.name, func(t *testing.T) {
			fastRestarts(t)
			restartWait = map[string]time.Duration{ha.RestartCore: 5 * time.Second}
			w := newMovers(t)
			h := w.home(t, "Cabin")
			h.fake.SetDowntime(c.down)
			h.during.Store(&hook{"homeassistant/restart", h.move})
			h.post(t, w.boss, "/api/instances/"+h.id+"/restart", `{"kind":"core"}`)
			h.ofA(t, "Restart Home Assistant")
			h.ofA(t, c.line)
			h.idle(t)
			h.unseen(t, c.line, "Still not back")
			if v, _ := h.read(t, w.boss); v.Outcome == nil || v.Outcome.Kind != "restart" {
				t.Errorf("the admin lost it: %+v", v.Outcome)
			}
		})
	}
}

func TestMovedUpdateStays(t *testing.T) {
	w := newMovers(t)
	w.m.progressPoll, w.m.progressFull = 20*time.Millisecond, 100*time.Millisecond
	h := w.home(t, "Cabin")
	h.post(t, w.boss, "/api/instances/"+h.id+"/install", `{"entity_ids":["update.zigbee2mqtt_update"]}`)
	h.move()
	// As if it was asked two hours ago, and moved half an hour after that.
	asked := time.Now().Add(-2 * time.Hour).UTC()
	w.m.mu.Lock()
	w.m.live[h.id].upd.at = asked
	w.m.mu.Unlock()
	_ = w.m.store.Update(func(d *Data) error {
		in, until := d.instance(h.id), asked.Add(30*time.Minute)
		in.Created, in.Former[0].Until, in.GroupSince = asked.Add(-time.Hour), until, &until
		return nil
	})
	h.fake.SetUpdateState("update.zigbee2mqtt_update", "off") // installed
	longAgo(w.m, h.id, updateGrace+time.Second)
	h.ofA(t, "Started 1 update")
	h.ofA(t, "Updated: Zigbee2MQTT")
	h.idle(t)
	h.unseen(t, "Updated: ", "Started ")
	// The trends count it in the hour it was asked for, which is A's.
	var then, all int
	for _, b := range w.m.history.get(h.id).Hours {
		all += b.Updates
		if start := time.Unix(b.T, 0); !start.After(asked) && asked.Before(start.Add(time.Hour)) {
			then += b.Updates
		}
	}
	if then != 1 || all != 1 {
		t.Errorf("counted %d updates, %d of them when it was asked", all, then)
	}
}

// Why a backup failed is in the status, without saying when it happened: it is
// of whoever had the home since the status was read before.
func TestMovedBackupFailureInStatusStays(t *testing.T) {
	slowBackups(t)
	w := newMovers(t)
	h := w.home(t, "Cabin")
	h.fake.FailNextBackup("upload_failed")
	if err := h.homeBackup(t); err == nil {
		t.Fatal("it did not fail")
	}
	h.move()
	w.m.refresh(h.id)
	h.ofA(t, "Backup failed in Home Assistant: upload failed")
	h.unseen(t, "upload failed", "Backup failed")
	if v, _ := h.read(t, w.boss); v.Status.Backup.LastFailed != "upload failed" {
		t.Errorf("the admin lost it: %q", v.Status.Backup.LastFailed)
	}

	// One that happens after a reading in B's time is B's.
	h.fake.FailNextBackup("disk_full")
	_ = h.homeBackup(t)
	w.m.refresh(h.id)
	if v, all := h.read(t, w.sam); v.Status.Backup.LastFailed != "disk full" || !strings.Contains(all, "Backup failed in Home Assistant: disk full") {
		t.Errorf("B misses its own: %q", v.Status.Backup.LastFailed)
	}
}

// Skipping and checking for updates are answered by the home too.
func TestMovedSkipAndCheckStay(t *testing.T) {
	w := newMovers(t)
	h := w.home(t, "Cabin")
	h.during.Store(&hook{"update/skip", h.move})
	h.post(t, w.boss, "/api/instances/"+h.id+"/skip", `{"entity_ids":["update.zigbee2mqtt_update"]}`)
	h.ofA(t, "Skipped ")

	h2 := w.home(t, "Barn")
	h2.during.Store(&hook{"update_entity", h2.move})
	h2.post(t, w.boss, "/api/instances/"+h2.id+"/refresh", "")
	h2.ofA(t, "Checked for updates")
}

// A log that was asked for by A's staff is not handed to them once the home is
// B's.
func TestMovedLogIsNotHandedOver(t *testing.T) {
	w := newMovers(t)
	h := w.home(t, "Cabin")
	ann := addUser(t, w.m, "ann", "user", true)
	_ = w.m.store.Update(func(d *Data) error {
		d.userByID(ann.ID).Access = []Grant{{Group: w.a, Level: "manage"}}
		return nil
	})
	h.during.Store(&hook{"/api/websocket", h.move})
	if res := w.as(ann, "GET", "/api/instances/"+h.id+"/logs", ""); res.Code != 404 {
		t.Errorf("logs: %d %s", res.Code, res.Body)
	}
}

// What a later check says about a copy from before is not for B.
func TestMovedCopyCheckStays(t *testing.T) {
	w := newMovers(t)
	h := w.home(t, "Cabin")
	old := Copy{ID: "0ld", Date: time.Now().UTC(), CopiedAt: time.Now().UTC()}
	w.m.mu.Lock()
	w.m.copies[h.id] = []Copy{old}
	w.m.mu.Unlock()
	h.move()
	old.SHA256, old.Unfinished = "x", maxUnfinished
	w.m.recheck(h.id, old)
	h.ofA(t, "Backup copy damaged")
	h.unseen(t, "Backup copy damaged")
}

// Home Assistant can still be busy with a backup when HassFleet gives up on it.
// How that ends is still of whoever asked, also after listings in between.
func TestMovedGivenUpBackupStays(t *testing.T) {
	slowBackups(t)
	hatest.BackupTime = 7 * time.Second
	was := backupWait
	backupWait = 2 * time.Second // long enough to start it, also with -race
	t.Cleanup(func() { backupWait = was })
	w := newMovers(t)
	h := w.home(t, "Cabin")
	h.fake.FailNextBackup("upload_failed")
	h.post(t, w.boss, "/api/instances/"+h.id+"/backup", `{"kind":"auto"}`)
	// Whether the wait or the read in it ends first, it says one or the other.
	h.ofA(t, "Backup not made: ")
	h.idle(t)
	h.move()
	w.m.refresh(h.id) // still busy, in B's time
	if v := w.m.testView(h.id); !v.Status.Backup.Busy {
		t.Fatal("the backup is done already")
	}
	waitFor(t, "failed", func() bool {
		w.m.refresh(h.id)
		return w.m.testView(h.id).Status.Backup.LastFailed != ""
	})
	h.ofA(t, "Backup failed in Home Assistant: upload failed")
	h.unseen(t, "upload failed", "Backup failed", "Backup not made")
}

// A backup HassFleet asked for fails while the home cannot be read after it.
func TestMovedUnreadBackupFailureStays(t *testing.T) {
	slowBackups(t)
	w := newMovers(t)
	h := w.home(t, "Cabin")
	h.fake.FailNextBackup("upload_failed")
	h.during.Store(&hook{"/api/websocket", func() { h.down.Store(true) }})
	h.post(t, w.boss, "/api/instances/"+h.id+"/backup", `{"kind":"auto"}`)
	h.ofA(t, "Backup not made: the backup failed: upload failed")
	h.idle(t)
	h.move()
	h.down.Store(false)
	w.m.refresh(h.id)
	h.ofA(t, "Backup failed in Home Assistant: upload failed")
	h.unseen(t, "upload failed", "Backup failed")
}

// A failure that happened while the home was B's, and is first read when it is
// back with A, is nobody's: neither's to read.
func TestMovedThereAndBackIsNobodys(t *testing.T) {
	slowBackups(t)
	w := newMovers(t)
	h := w.home(t, "Cabin")
	ann := addUser(t, w.m, "ann", "user", true)
	_ = w.m.store.Update(func(d *Data) error {
		d.userByID(ann.ID).Access = []Grant{{Group: w.a, Level: "manage"}}
		return nil
	})
	h.move()
	h.fake.FailNextBackup("upload_failed")
	_ = h.homeBackup(t)
	h.moveTo(w.a)
	w.m.refresh(h.id)
	if e := h.line(t, "Backup failed in Home Assistant: upload failed"); e.Customer != nobody {
		t.Errorf("filed for %q", e.Customer)
	}
	for _, u := range []*User{ann, w.anna} {
		if _, all := h.read(t, u); strings.Contains(all, "upload failed") || strings.Contains(all, "Backup failed") {
			t.Errorf("%s reads it", u.Username)
		}
	}
	if v, all := h.read(t, w.boss); v.Status.Backup.LastFailed != "upload failed" || !strings.Contains(all, "Backup failed in Home Assistant") {
		t.Errorf("the admin lost it: %q", v.Status.Backup.LastFailed)
	}
	h.moveTo(w.b)
	h.unseen(t, "upload failed", "Backup failed")

	// It may quote what was A's, so it goes with what is erased of A.
	w.m.eraseCustomer(w.a, nil, []string{h.id}, nil)
	if _, all := h.read(t, w.boss); strings.Contains(all, "Backup failed in Home Assistant") {
		t.Error("still there after A was erased")
	}
}

// restart is HassFleet started again on the same data.
func (w *movers) restart(t *testing.T) {
	t.Helper()
	m, err := New(w.m.cfg)
	if err != nil {
		t.Fatal(err)
	}
	w.m, w.h = m, m.Handler()
}

// When a backup failed is kept over a restart of HassFleet: its customer still
// reads why, and another one still does not.
func TestMovedBackupFailureAfterRestart(t *testing.T) {
	slowBackups(t)
	w := newMovers(t)
	before, after := w.home(t, "Shed"), w.home(t, "Cabin")
	fail := func(h *movingHome) {
		h.fake.FailNextBackup("upload_failed")
		_ = h.homeBackup(t)
		w.m.refresh(h.id)
	}
	fail(before)
	before.move()
	after.move()
	w.m.refresh(after.id)
	fail(after)
	shown := func(h *movingHome, u *User) string {
		v, _ := h.read(t, u)
		return v.Status.Backup.LastFailed
	}
	for _, restarted := range []bool{false, true} {
		if restarted {
			w.restart(t)
			w.m.refresh(before.id)
			w.m.refresh(after.id)
		}
		for _, u := range []*User{w.sam, w.bert} {
			if got := shown(before, u); got != "" {
				t.Errorf("restarted %v: %s reads A's failure: %q", restarted, u.Username, got)
			}
			if got := shown(after, u); got != "upload failed" {
				t.Errorf("restarted %v: %s misses B's failure: %q", restarted, u.Username, got)
			}
		}
		if got := shown(before, w.boss); got != "upload failed" {
			t.Errorf("restarted %v: the admin lost it: %q", restarted, got)
		}
	}

	// A backup that succeeds leaves nothing to keep.
	if err := after.homeBackup(t); err != nil {
		t.Fatal(err)
	}
	w.m.refresh(after.id)
	w.m.store.View(func(d *Data) {
		if f := d.instance(after.id).BackupFailed; f != nil {
			t.Errorf("still kept: %+v", *f)
		}
	})
}

// HassFleet restarts while a backup runs that began in A's time: when it failed
// is not known, so it is not B's to read.
func TestMovedBackupRunningOverARestart(t *testing.T) {
	slowBackups(t)
	hatest.BackupTime = 8 * time.Second
	w := newMovers(t)
	h := w.home(t, "Cabin")
	h.fake.FailNextBackup("upload_failed")
	done := make(chan error)
	go func() { done <- h.homeBackup(t) }()
	waitFor(t, "busy", func() bool { w.m.refresh(h.id); return w.m.testView(h.id).Status.Backup.Busy })
	h.move()
	w.restart(t)
	w.m.refresh(h.id)
	if !w.m.testView(h.id).Status.Backup.Busy {
		t.Fatal("the backup is done already")
	}
	if err := <-done; err == nil {
		t.Fatal("it did not fail")
	}
	w.m.refresh(h.id)
	if e := h.line(t, "Backup failed in Home Assistant: upload failed"); e.Customer != nobody {
		t.Errorf("filed for %q", e.Customer)
	}
	h.unseen(t, "upload failed", "Backup failed")
}

// A backup made for A is A's also when it is first copied after the move, and
// is dated after it.
func TestMovedBackupCopiedLaterStays(t *testing.T) {
	slowBackups(t)
	fullDisk(t)
	w := newMovers(t)
	h := w.home(t, "Cabin")
	h.post(t, w.boss, "/api/instances/"+h.id+"/backup", `{"kind":"auto"}`)
	h.move()
	h.ofA(t, "Backup made in ")
	h.idle(t)
	if res := w.as(w.sam, "PUT", "/api/instances/"+h.id+"/copy-backups", `{"on":true}`); res.Code != 200 {
		t.Fatalf("copies on: %d %s", res.Code, res.Body)
	}
	h.ofA(t, "Backup copy failed: ")
	h.idle(t)
	h.unseen(t, "Backup copy failed", "not enough room")
}

// What waited its turn is refused under the name the home had with A, not the
// one B gave it meanwhile.
func TestMovedAndRenamedQueuedStays(t *testing.T) {
	for _, c := range []struct{ path, denied, line string }{
		{"/api/restart", proto.DeniedRestart, "Could not restart Home Assistant: Cabin does not allow"},
		{"/api/backup", proto.DeniedBackup, "Backup not made: Cabin does not allow"},
	} {
		t.Run(c.path, func(t *testing.T) {
			fastRestarts(t)
			slowBackups(t)
			w := newMovers(t)
			first, h := w.home(t, "Shed"), w.home(t, "Cabin")
			w.as(w.boss, "POST", c.path, `{"kind":"core","ids":["`+first.id+`","`+h.id+`"]}`)
			h.move()
			_ = w.m.store.Update(func(d *Data) error { d.instance(h.id).Name = "Bravo"; return nil })
			w.m.mu.Lock()
			w.m.live[h.id].denied = []string{c.denied}
			w.m.mu.Unlock()
			h.ofA(t, c.line)
			h.idle(t)
			first.idle(t)
			w.m.mu.Lock()
			defer w.m.mu.Unlock()
			for _, e := range w.m.events {
				if e.InstID == h.id && e.Customer == w.a && strings.Contains(e.Text+e.Instance, "Bravo") {
					t.Errorf("A reads B's name: %q %q", e.Instance, e.Text)
				}
			}
		})
	}
}

// What was asked, and still runs, is from before what was listed since.
func TestChangedByWhatStillRuns(t *testing.T) {
	now := time.Now()
	asked := origin{now, "a", "Cabin"}
	listed := origin{now.Add(2 * time.Second), "b", "Cabin"}
	in := Instance{Group: "b", Former: []Former{{Group: "a", Until: now.Add(time.Second)}}}
	for what, l := range map[string]*live{
		"a backup":            {listed: listed, backupBy: asked, backupAt: now},
		"a failed backup":     {listed: listed, failedBy: asked, failedAt: now},
		"an update backed up": {listed: listed, upd: asked, updating: now, updBackup: true},
	} {
		if got := l.changedBy(in); got != asked {
			t.Errorf("%s: %+v", what, got)
		}
	}
}

// A reading that was asked for before another, and arrives after it, is not
// taken over: it would forget what was seen since it was asked.
func TestMovedLateReadingChangesNothing(t *testing.T) {
	slowBackups(t)
	w := newMovers(t)
	h := w.home(t, "Cabin")

	var hold atomic.Bool
	var n atomic.Int32
	held, release := make(chan struct{}), make(chan struct{})
	// In front of the fake, holds the second answer about one reading back.
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if hold.Load() && r.URL.Path == "/api/config" && n.Add(1) == 2 {
			hold.Store(false)
			close(held)
			<-release
		}
		h.fake.ServeHTTP(rw, r)
	}))
	t.Cleanup(srv.Close)
	_ = w.m.store.Update(func(d *Data) error { d.instance(h.id).URL = srv.URL; return nil })

	h.fake.FailNextBackup("upload_failed")
	h.post(t, w.boss, "/api/instances/"+h.id+"/backup", `{"kind":"auto"}`)
	waitFor(t, "busy", func() bool { w.m.refresh(h.id); return w.m.testView(h.id).Status.Backup.Busy })
	hold.Store(true)
	done := make(chan struct{})
	go func() { w.m.refresh(h.id); close(done) }()
	<-held
	h.move()
	h.ofA(t, "Backup not made: the backup failed: upload failed")
	h.idle(t)
	close(release)
	<-done
	w.m.refresh(h.id) // the next poll
	h.unseen(t, "upload failed", "Backup failed")
}

// What is kept of a failed backup does not hold its words.
func TestMovedKeptFailureHoldsNoWords(t *testing.T) {
	slowBackups(t)
	w := newMovers(t)
	h := w.home(t, "Cabin")
	h.fake.FailNextBackup("upload_failed")
	_ = h.homeBackup(t)
	w.m.refresh(h.id)
	w.m.store.View(func(d *Data) {
		f := d.instance(h.id).BackupFailed
		if f == nil {
			t.Fatal("nothing kept")
		}
		if raw, _ := json.Marshal(f); strings.Contains(string(raw), "upload") {
			t.Errorf("kept: %s", raw)
		}
	})
}
