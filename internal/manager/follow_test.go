package manager

import (
	"context"
	"encoding/json"
	"net"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/connector"
	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

const z2mID = "update.zigbee2mqtt_update"

// followManager is a manager that reads a home that installs many times a
// second.
func followManager(t *testing.T) *Manager {
	t.Helper()
	m := newTestManager(t)
	m.progressPoll, m.progressFull = 20*time.Millisecond, 200*time.Millisecond
	return m
}

// longAgo puts the start of a running update, and of the quiet after it, far
// enough back that they can be judged now.
func longAgo(m *Manager, id string, ago time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if l := m.live[id]; l != nil && !l.updating.IsZero() {
		l.updating = time.Now().Add(-ago)
		if !l.updQuiet.IsZero() {
			l.updQuiet = time.Now().Add(-ago)
		}
	}
}

// percentOf is how far one update of a view is, or -1.
func percentOf(v instanceView, id string) int {
	if v.Status != nil {
		for _, u := range v.Status.Updates {
			if u.EntityID == id && u.InProgress && u.Percent != nil {
				return *u.Percent
			}
		}
	}
	return -1
}

func TestCleanPercent(t *testing.T) {
	n := func(v int) *int { return &v }
	st := &ha.Status{Updates: []ha.Update{
		{EntityID: "update.a", InProgress: true, Percent: n(55)},
		{EntityID: "update.b", InProgress: true, Percent: n(101)},
		{EntityID: "update.c", InProgress: true, Percent: n(-1)},
		{EntityID: "update.d", Percent: n(50)},
	}}
	cleanStatus(st)
	if p := st.Updates[0].Percent; p == nil || *p != 55 {
		t.Fatal("a sound percentage was dropped")
	}
	for _, u := range st.Updates[1:] {
		if u.Percent != nil {
			t.Fatalf("%s kept %d", u.EntityID, *u.Percent)
		}
	}
	// A connector from before says nothing about percentages.
	old := &ha.Status{}
	if err := json.Unmarshal([]byte(`{"updates":[{"entity_id":"update.a","in_progress":true}]}`), old); err != nil {
		t.Fatal(err)
	}
	cleanStatus(old)
	if !old.Updates[0].InProgress || old.Updates[0].Percent != nil {
		t.Fatalf("old status: %+v", old.Updates[0])
	}
}

func TestApplyProgress(t *testing.T) {
	n := func(v int) *int { return &v }
	st := &ha.Status{Updates: []ha.Update{{EntityID: "update.a", InProgress: true, Percent: n(10)}, {EntityID: "update.b"}}}

	next, changed := applyProgress(st, []ha.UpdateState{{EntityID: "update.a", Pending: true, InProgress: true, Percent: n(40)}})
	if changed || next == nil || *next.Updates[0].Percent != 40 || *st.Updates[0].Percent != 10 {
		t.Fatalf("moving on: %v %+v (before %+v)", changed, next, st)
	}
	// The same again, and a home that does not list an update for a moment.
	for _, list := range [][]ha.UpdateState{{{EntityID: "update.a", Pending: true, InProgress: true, Percent: n(10)}}, nil} {
		if next, changed := applyProgress(st, list); next != nil || changed {
			t.Fatalf("nothing moved: %v %+v", changed, next)
		}
	}
	// Ended: the whole status says how, so it is left as it is.
	for _, s := range []ha.UpdateState{{EntityID: "update.a"}, {EntityID: "update.a", Pending: true}} {
		if next, changed := applyProgress(st, []ha.UpdateState{s}); next != nil || !changed {
			t.Fatalf("ended %+v: %v %+v", s, changed, next)
		}
	}
}

// A running update is read often: the progress shows, and so does the end.
func TestFollowUpdate(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"direct", "app"} {
		t.Run(mode, func(t *testing.T) {
			m := followManager(t)
			fake := hatest.New(t)
			var id string
			if mode == "direct" {
				id = addDirect(t, m, newAPI(t, m), "Kantoor", fake.URL)
			} else {
				var keyText string
				id, keyText = addInstance(t, m, "Kantoor")
				key, err := enroll.Decode(keyText)
				if err != nil {
					t.Fatal(err)
				}
				ctx, cancel := context.WithCancel(context.Background())
				t.Cleanup(cancel)
				c := &connector.Connector{Key: key, Client: ha.New(fake.URL, hatest.Token), Mode: "app", StatePath: filepath.Join(t.TempDir(), "s.json"), Version: "test"}
				go func() { _ = c.Run(ctx) }()
				waitFor(t, "online", func() bool { v := m.testView(id); return v.Online && v.Status != nil })
			}
			const core = "update.home_assistant_core_update"
			if err := m.install(id, []string{z2mID, core}, false); err != nil {
				t.Fatal(err)
			}
			if v := m.testView(id); !v.Updating || len(v.Run) != 2 || v.Run[0].Done || v.Outcome != nil {
				t.Fatalf("started: %+v", v.Run)
			}
			longAgo(m, id, time.Minute) // past the grace period
			for _, p := range []int{12, 58} {
				fake.SetUpdateAttrs(z2mID, map[string]any{"in_progress": true, "update_percentage": p})
				waitFor(t, "progress", func() bool { return percentOf(m.testView(id), z2mID) == p })
			}
			// One done, the other one busy without a number.
			fake.SetUpdateState(z2mID, "off")
			fake.SetUpdateAttrs(core, map[string]any{"in_progress": true})
			waitFor(t, "first done", func() bool {
				v := m.testView(id)
				for _, r := range v.Run {
					if r.EntityID == z2mID {
						return r.Done && v.Updating
					}
				}
				return false
			})
			if p := percentOf(m.testView(id), core); p != -1 {
				t.Fatalf("made up %d percent", p)
			}
			// The other one ends without having installed.
			fake.SetUpdateAttrs(core, nil)
			waitFor(t, "outcome", func() bool {
				longAgo(m, id, time.Minute)
				return m.testView(id).Outcome != nil
			})
			v := m.testView(id)
			o := v.Outcome
			if v.Updating || v.Run != nil || o.Kind != "update" || o.OK || len(o.Failed) != 1 || o.Failed[0] != core ||
				!strings.Contains(o.Text, "Not updated: Home Assistant Core") || !strings.Contains(o.Text, "Updated: Zigbee2MQTT 2.7.0") {
				t.Fatalf("outcome: %+v", o)
			}
			waitFor(t, "follower gone", func() bool {
				m.mu.Lock()
				defer m.mu.Unlock()
				return !m.live[id].following
			})
		})
	}
}

// An update started in Home Assistant itself is followed too.
func TestFollowForeignUpdate(t *testing.T) {
	t.Parallel()
	m := followManager(t)
	m.progressFull = time.Hour // only the progress reads may move it
	fake := hatest.New(t)
	fake.SetUpdateAttrs(z2mID, map[string]any{"in_progress": true, "update_percentage": 5})
	id := addDirect(t, m, newAPI(t, m), "Kantoor", fake.URL)
	fake.SetUpdateAttrs(z2mID, map[string]any{"in_progress": 70})
	waitFor(t, "progress", func() bool { return percentOf(m.testView(id), z2mID) == 70 })
	fake.SetUpdateState(z2mID, "off")
	waitFor(t, "gone", func() bool {
		v := m.testView(id)
		return !anyInProgress(v.Status) && len(v.Status.Updates) == 3 && v.Outcome == nil
	})
}

// A connector from before cannot tell the progress alone: the whole status is
// read more often instead.
func TestFollowOldConnector(t *testing.T) {
	t.Parallel()
	m := followManager(t)
	id, keyText := addInstance(t, m, "Oud")
	var running atomic.Bool
	var asked atomic.Int32
	rawConnector(t, m, keyText, func(req proto.Request, s net.Conn) {
		switch req.Op {
		case proto.OpStatus:
			_ = proto.Write(s, proto.Response{OK: true, Status: &ha.Status{Updates: []ha.Update{
				{EntityID: z2mID, Title: "Zigbee2MQTT", Installed: "1", Latest: "2", CanInstall: true, InProgress: running.Load()},
			}}})
		case proto.OpInstall:
			_ = proto.Write(s, proto.Response{OK: true})
		default:
			if req.Op == proto.OpProgress {
				asked.Add(1)
			}
			_ = proto.Write(s, proto.Response{Error: "operation not allowed"})
		}
	})
	waitFor(t, "status", func() bool { return m.testView(id).Status != nil })
	if err := m.install(id, []string{z2mID}, false); err != nil {
		t.Fatal(err)
	}
	running.Store(true)
	longAgo(m, id, time.Minute)
	waitFor(t, "in progress", func() bool { return anyInProgress(m.testView(id).Status) })
	time.Sleep(3 * m.progressFull)
	if v := m.testView(id); !v.Updating || percentOf(v, z2mID) != -1 {
		t.Fatalf("view: %+v", v)
	}
	running.Store(false)
	waitFor(t, "outcome", func() bool {
		longAgo(m, id, time.Minute)
		o := m.testView(id).Outcome
		return o != nil && !o.OK
	})
	if n := asked.Load(); n != 1 {
		t.Fatalf("asked an old connector for the progress %d times", n)
	}
}

// An update that says for ever that it is installing is let go of: the home is
// marked, so that pages show the rest of it again, and it is not followed anew.
func TestFollowStuckUpdate(t *testing.T) {
	t.Parallel()
	m := followManager(t)
	m.followMax = 200 * time.Millisecond
	fake := hatest.New(t)
	fake.SetUpdateAttrs(z2mID, map[string]any{"in_progress": true})
	id := addDirect(t, m, newAPI(t, m), "Kantoor", fake.URL)
	following := func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return m.live[id].following
	}
	waitFor(t, "stalled", func() bool { return m.testView(id).Stalled && !following() })
	m.refresh(id)
	if !m.testView(id).Stalled || following() {
		t.Fatal("followed again")
	}
	// An update started from here counts again.
	if err := m.install(id, []string{"update.home_assistant_core_update"}, false); err != nil {
		t.Fatal(err)
	}
	if v := m.testView(id); v.Stalled || !v.Updating {
		t.Fatalf("view: stalled %v, updating %v", v.Stalled, v.Updating)
	}
	longAgo(m, id, updateWait+time.Second)
	waitFor(t, "stalled again", func() bool { return m.testView(id).Stalled && !following() })
	// And it is over once Home Assistant says so.
	fake.SetUpdateAttrs(z2mID, nil)
	m.refresh(id)
	if v := m.testView(id); v.Stalled || anyInProgress(v.Status) {
		t.Fatalf("view: %+v", v)
	}
}

// A connector may say anything in a progress read.
func TestCleanProgress(t *testing.T) {
	n := func(v int) *int { return &v }
	list := make([]ha.UpdateState, maxUpdates+maxUpdatesOff+10)
	list[0] = ha.UpdateState{EntityID: "update.\x00" + strings.Repeat("x", 100_000), InProgress: true, Percent: n(1 << 40)}
	list[1] = ha.UpdateState{EntityID: "update.b", InProgress: true, Percent: n(-5)}
	list[2] = ha.UpdateState{EntityID: "update.c", Percent: n(50)}
	got := cleanProgress(list)
	if len(got) != maxUpdates+maxUpdatesOff || len(got[0].EntityID) > maxEntityID || strings.Contains(got[0].EntityID, "\x00") {
		t.Fatalf("%d entries, the first %d long", len(got), len(got[0].EntityID))
	}
	for _, u := range got[:3] {
		if u.Percent != nil {
			t.Fatalf("%.20s kept %d", u.EntityID, *u.Percent)
		}
	}
}

// Without an end in sight HassFleet stops waiting and says so.
func TestFollowGivesUp(t *testing.T) {
	t.Parallel()
	m := followManager(t)
	fake := hatest.New(t)
	id := addDirect(t, m, newAPI(t, m), "Kantoor", fake.URL)
	if err := m.install(id, []string{z2mID}, false); err != nil {
		t.Fatal(err)
	}
	fake.SetUpdateAttrs(z2mID, map[string]any{"in_progress": true, "update_percentage": 3})
	longAgo(m, id, updateWait+time.Second)
	waitFor(t, "outcome", func() bool { o := m.testView(id).Outcome; return o != nil && !o.OK })
	if v := m.testView(id); v.Updating || !m.hasEvent("Kantoor", "No word on the update after 24 minutes") {
		t.Fatalf("view: %+v", v)
	}
}

// Nothing in progress for a moment is not yet a failure, however often the
// status is read.
func TestUpdateQuietTime(t *testing.T) {
	start := time.Now()
	from := ha.Update{EntityID: z2mID, Title: "Zigbee2MQTT", Installed: "1", Latest: "2"}
	l := &live{updating: start, updFrom: map[string]ha.Update{z2mID: from}}
	st := &ha.Status{Updates: []ha.Update{from}}
	for i := range 6 {
		if done, _, _ := l.updateProgress(st, start.Add(time.Minute+time.Duration(i)*5*time.Second)); done {
			t.Fatalf("gave up after %d seconds", i*5)
		}
	}
	if done, _, failed := l.updateProgress(st, start.Add(2*time.Minute)); !done || len(failed) != 1 {
		t.Fatalf("done=%v failed=%v", done, failed)
	}
}

// A restart and a backup say how they ended.
func TestOutcomeOfBackup(t *testing.T) {
	fastBackups(t)
	m := newTestManager(t)
	fake := hatest.New(t)
	id := addDirect(t, m, newAPI(t, m), "Kantoor", fake.URL)
	in, _, _ := m.findInstance(id)
	if !m.runBackup(origin{}, in, ha.BackupAuto, false) {
		t.Fatal("no backup")
	}
	if o := m.testView(id).Outcome; o == nil || o.Kind != "backup" || !o.OK {
		t.Fatalf("outcome: %+v", o)
	}
	fake.FailNextBackup("disk full")
	m.runBackup(origin{}, in, ha.BackupAuto, false)
	if o := m.testView(id).Outcome; o == nil || o.OK || strings.Contains(o.Text, "disk full") {
		t.Fatalf("outcome: %+v", o)
	}
	// It goes by itself after a while.
	m.mu.Lock()
	m.live[id].outcome.At = time.Now().Add(-outcomeFor - time.Second)
	m.mu.Unlock()
	if o := m.testView(id).Outcome; o != nil {
		t.Fatalf("still shown: %+v", o)
	}
}

// A customer is told no addresses, and nothing of a home from before it was
// theirs.
func TestOutcomeForACustomer(t *testing.T) {
	now := time.Now().UTC()
	since, made := now.Add(-time.Hour), now.Add(-2*time.Hour)
	in := Instance{Group: "g", GroupSince: &since, Created: made}
	view := func(at time.Time) instanceView {
		return instanceView{Run: []runItem{{EntityID: "update.a", Title: "Bridge 192.168.1.20"}},
			Outcome: &outcome{Kind: "update", At: at, Text: "Updated: Bridge 192.168.1.20 2.0."}}
	}
	v := view(now)
	redactView(&v, in)
	if v.Outcome == nil || strings.Contains(v.Outcome.Text+v.Run[0].Title, "192.168") {
		t.Fatalf("redacted: %+v %+v", v.Outcome, v.Run)
	}
	v = view(now.Add(-90 * time.Minute))
	redactView(&v, in)
	if v.Outcome != nil {
		t.Fatalf("from before it was theirs: %+v", v.Outcome)
	}
}

// The copy that follows the backup of an update leaves its outcome alone.
func TestCopyKeepsTheUpdateOutcome(t *testing.T) {
	l := &live{}
	l.copied(origin{}, true, "Backup copied.")
	if l.outcome == nil || l.outcome.Kind != "copy" {
		t.Fatalf("outcome: %+v", l.outcome)
	}
	l.finishUpdate(nil, []string{"Zigbee2MQTT (still 1)"})
	l.copied(origin{}, true, "Backup copied.")
	if l.outcome.Kind != "update" || l.outcome.OK {
		t.Fatalf("outcome: %+v", l.outcome)
	}
}
