package manager

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func (m *Manager) countEvents(match func(e Event) bool) (n int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.events {
		if match(e) {
			n++
		}
	}
	return n
}

func TestStrangersCannotEraseTheActivityLog(t *testing.T) {
	m := newTestManager(t)
	m.addEvent(Event{Level: "info", Text: "Rights changed", User: "admin"})
	m.addEvent(Event{Level: "info", Instance: "Thuis", Text: "Connector connected"})
	for i := 0; i < 600; i++ {
		m.addEvent(Event{Level: "warning", Text: "Failed login", Unauth: true})
	}
	rights := func(e Event) bool { return e.Text == "Rights changed" }
	connected := func(e Event) bool { return e.Text == "Connector connected" }
	if m.countEvents(rights) != 1 || m.countEvents(connected) != 1 {
		t.Fatal("events from strangers pushed out others")
	}
	if n := m.countEvents(func(e Event) bool { return e.Unauth }); n != keepUnauth {
		t.Fatalf("%d events from strangers kept, want %d", n, keepUnauth)
	}
	// What happens by itself does not push out what people did.
	for i := 0; i < keepSystem+10; i++ {
		m.addEvent(Event{Level: "info", Text: "Connector disconnected"})
	}
	if m.countEvents(rights) != 1 || m.countEvents(connected) != 0 {
		t.Fatal("the audit trail is not kept apart")
	}
}

func TestFailedLoginCountsAsStranger(t *testing.T) {
	m := newTestManager(t)
	api := newAPI(t, m)
	api.send("POST", "/api/login", `{"username":"admin","password":"wrong-password"}`)
	if m.countEvents(func(e Event) bool { return e.Unauth && strings.HasPrefix(e.Text, "Failed login") }) != 1 {
		t.Fatal("failed login not kept apart")
	}
}

func TestActivityLogSavedWhole(t *testing.T) {
	m := newTestManager(t)
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				m.event("info", "", fmt.Sprintf("event %d-%d %s", i, j, strings.Repeat("x", (i*j)%97)))
			}
		}()
	}
	wg.Wait()
	raw, err := os.ReadFile(filepath.Join(m.cfg.DataDir, fileEvents))
	if err != nil {
		t.Fatal(err)
	}
	var saved []Event
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatalf("events.json is damaged: %v", err)
	}
	if len(saved) != 400 {
		t.Fatalf("%d events saved, want 400", len(saved))
	}
}

// A slow write of an older list must not replace a newer one.
func TestSlowSaveDoesNotLoseEvents(t *testing.T) {
	m := newTestManager(t)
	write := writeEvents
	t.Cleanup(func() { writeEvents = write })
	entered, release := make(chan struct{}), make(chan struct{})
	var first sync.Once
	writeEvents = func(path string, raw []byte) error {
		slow := false
		first.Do(func() { slow = true })
		if slow {
			close(entered)
			<-release
		}
		return write(path, raw)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); m.event("info", "", "first") }()
	<-entered
	go func() { defer wg.Done(); m.event("info", "", "second") }()
	time.Sleep(200 * time.Millisecond)
	close(release)
	wg.Wait()
	raw, err := os.ReadFile(filepath.Join(m.cfg.DataDir, fileEvents))
	if err != nil || !strings.Contains(string(raw), "second") {
		t.Fatalf("the newer event is lost: %s %v", raw, err)
	}
}

func TestDamagedActivityLogIsKept(t *testing.T) {
	dir := t.TempDir()
	const damaged = `[{"text":"Logged in"}]"}]`
	if err := os.WriteFile(filepath.Join(dir, fileEvents), []byte(damaged), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := New(Config{DataDir: dir, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	m.event("info", "", "something new")
	aside, _ := filepath.Glob(filepath.Join(dir, fileEvents+".damaged-*"))
	if len(aside) != 1 {
		t.Fatalf("damaged files kept: %v", aside)
	}
	if raw, _ := os.ReadFile(aside[0]); string(raw) != damaged {
		t.Fatalf("kept %q", raw)
	}
	if !m.hasEvent("", "The activity log was damaged") {
		t.Fatal("nothing said about it")
	}
}
