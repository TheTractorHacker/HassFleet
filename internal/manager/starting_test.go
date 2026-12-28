package manager

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/connector"
	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
)

// falseAlerts counts the events that a half loaded Home Assistant caused.
func (m *Manager) falseAlerts() int {
	return m.countEvents(func(e Event) bool {
		for _, p := range []string{"New updates", "No backup in the last", "A new backup was made", "Battery low", "Integration "} {
			if strings.HasPrefix(e.Text, p) {
				return true
			}
		}
		return false
	})
}

// measured is how often disk and memory went into the history of today.
func (m *Manager) measured(id string) (n int) {
	m.history.mu.Lock()
	defer m.history.mu.Unlock()
	if s := m.history.inst[id]; s != nil {
		for _, b := range s.Days {
			n += b.N
		}
	}
	return n
}

// What Home Assistant says while it is not running is not compared with,
// does not replace the last complete status and is not kept in the history.
func TestStartingRaisesNoAlerts(t *testing.T) {
	m := newTestManager(t)
	fake := hatest.New(t)
	fake.SetState("RUNNING")
	fake.SetNewestBackup(time.Now())
	id, keyText := addInstance(t, m, "Thuis")
	key, _ := enroll.Decode(keyText)
	client := ha.New(fake.URL, hatest.Token)
	client.SupervisorURL = fake.URL + "/sv"
	runConnector(t, &connector.Connector{Key: key, Client: client, Mode: "app", StatePath: filepath.Join(t.TempDir(), "s.json"), Version: "test"})
	waitFor(t, "online", func() bool { v := m.testView(id); return v.Online && v.Status != nil })
	m.refresh(id)
	before, measured := m.testView(id), m.measured(id)
	if before.NotRunning || before.BackupOverdue || len(before.Status.Updates) == 0 || measured == 0 {
		t.Fatalf("before: %+v, measured %d", before, measured)
	}

	for _, state := range []string{"STOPPING", "NOT_RUNNING", "STARTING"} {
		fake.SetState(state)
		m.refresh(id)
		v := m.testView(id)
		if !v.Online || !v.NotRunning || v.LastError != "" || !v.LastOK.After(*before.LastOK) {
			t.Fatalf("%s: online %v, not running %v, error %q", state, v.Online, v.NotRunning, v.LastError)
		}
		if v.Status.NotRunning || len(v.Status.Updates) != len(before.Status.Updates) || v.BackupOverdue {
			t.Fatalf("%s: the complete status was replaced: %+v", state, v.Status)
		}
		if n := m.measured(id); n != measured {
			t.Fatalf("%s: kept in the history (%d, was %d)", state, n, measured)
		}
		in, _, _ := m.findInstance(id)
		m.mu.Lock()
		backup, restart := canBackup(in, m.getLive(id), ha.BackupAuto), canRestart(in, m.getLive(id), ha.RestartCore)
		install := canInstall(in, m.getLive(id))
		m.mu.Unlock()
		if !strings.Contains(backup, "not running yet") || !strings.Contains(install, "not running yet") || restart != "" {
			t.Fatalf("%s: backup %q, install %q, restart %q", state, backup, install, restart)
		}
	}

	fake.SetState("RUNNING")
	m.refresh(id)
	if v := m.testView(id); v.NotRunning || m.measured(id) <= measured {
		t.Fatalf("running again: not running %v", v.NotRunning)
	}
	if n := m.falseAlerts(); n != 0 {
		t.Fatalf("%d false alerts: %+v", n, m.events)
	}
}

// The first status of all may be of a Home Assistant that is not running, and
// stay so: it is shown, the instance counts as reached and can be restarted,
// and the first complete status is what later ones are compared with.
func TestFirstStatusWhileStarting(t *testing.T) {
	m := newTestManager(t)
	fake := hatest.New(t)
	fake.SetState("NOT_RUNNING")
	api := newAPI(t, m)
	id := addDirect(t, m, api, "Kelder", fake.URL)
	v := m.testView(id)
	if !v.NotRunning || !v.Status.NotRunning || v.Status.Version == "" || v.BackupOverdue {
		t.Fatalf("first: %+v", v)
	}
	in, _, _ := m.findInstance(id)
	m.mu.Lock()
	why := canRestart(in, m.getLive(id), ha.RestartCore)
	m.mu.Unlock()
	if why != "" {
		t.Fatalf("cannot restart: %s", why)
	}
	m.refresh(id)
	if again := m.testView(id); !again.Status.CheckedAt.After(v.Status.CheckedAt) {
		t.Fatal("an instance that stays like this looks frozen")
	}

	fake.SetState("RUNNING")
	m.refresh(id)
	if v := m.testView(id); v.NotRunning || v.Status.NotRunning || len(v.Status.Updates) == 0 {
		t.Fatalf("running: %+v", v.Status)
	}
	if n := m.falseAlerts(); n != 0 {
		t.Fatalf("%d false alerts: %+v", n, m.events)
	}
}

// A restart is done when Home Assistant runs, not as soon as it answers; one
// that does not get that far is reported as answering.
func TestRestartWaitsUntilRunning(t *testing.T) {
	fastRestarts(t)
	m := newTestManager(t)
	fake := hatest.New(t)
	fake.SetDowntime(500 * time.Millisecond)
	api := newAPI(t, m)
	id := addDirect(t, m, api, "Schuur", fake.URL)
	restart := func() {
		t.Helper()
		if code, out := api.send("POST", "/api/instances/"+id+"/restart", `{"kind":"core"}`); code != 200 {
			t.Fatalf("restart: %d %v", code, out)
		}
		fake.SetState("STARTING")
	}

	restart()
	// Longer than restartMinDown: answering is not enough.
	time.Sleep(restartMinDown + time.Second)
	if v := m.testView(id); v.Restarting == nil || !v.Online || !v.NotRunning {
		t.Fatalf("while starting: restarting %+v, online %v", v.Restarting, v.Online)
	}
	fake.SetState("RUNNING")
	waitFor(t, "back", func() bool { return m.hasEvent("Schuur", "Home Assistant restarted, back after") })

	restartWait = map[string]time.Duration{ha.RestartCore: 2 * time.Second}
	restart()
	waitFor(t, "reported", func() bool { return m.hasEvent("Schuur", "Answers, but still not running") })
	if v := m.testView(id); v.Restarting != nil || !v.Online || !v.NotRunning {
		t.Fatalf("stuck: restarting %+v, online %v", v.Restarting, v.Online)
	}
}
