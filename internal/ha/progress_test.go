package ha

import (
	"context"
	"testing"

	"github.com/TheTractorHacker/HassFleet/internal/hatest"
)

func TestInstalling(t *testing.T) {
	for _, c := range []struct {
		name    string
		attr    map[string]any
		running bool
		percent int // -1 for unknown
	}{
		{"idle", map[string]any{"in_progress": false, "update_percentage": nil}, false, -1},
		{"idle with a left over number", map[string]any{"in_progress": false, "update_percentage": 40.0}, false, -1},
		{"nothing said", map[string]any{}, false, -1},
		{"unknown", map[string]any{"in_progress": true}, true, -1},
		{"null", map[string]any{"in_progress": true, "update_percentage": nil}, true, -1},
		{"newer", map[string]any{"in_progress": true, "update_percentage": 42.0}, true, 42},
		{"rounded down", map[string]any{"in_progress": true, "update_percentage": 99.8}, true, 99},
		{"older", map[string]any{"in_progress": 37.0}, true, 37},
		{"older, just begun", map[string]any{"in_progress": 0.0}, true, 0},
		{"too high", map[string]any{"in_progress": true, "update_percentage": 140.0}, true, -1},
		{"negative", map[string]any{"in_progress": -3.0}, true, -1},
		{"text", map[string]any{"in_progress": true, "update_percentage": "50"}, true, -1},
	} {
		running, p := installing(c.attr)
		got := -1
		if p != nil {
			got = *p
		}
		if running != c.running || got != c.percent {
			t.Errorf("%s: running %v at %d, want %v at %d", c.name, running, got, c.running, c.percent)
		}
	}
}

func TestProgress(t *testing.T) {
	fake := hatest.New(t)
	const z2m = "update.zigbee2mqtt_update"
	fake.SetUpdateAttrs(z2m, map[string]any{"in_progress": true, "update_percentage": 64})
	fake.SetUpdateState("update.home_assistant_core_update", "unavailable")
	list, err := New(fake.URL, hatest.Token).Progress(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]UpdateState{}
	for _, u := range list {
		seen[u.EntityID] = u
	}
	if u := seen[z2m]; !u.Pending || !u.InProgress || u.Percent == nil || *u.Percent != 64 {
		t.Fatalf("zigbee2mqtt: %+v", u)
	}
	if u, ok := seen["update.mushroom_update"]; !ok || u.Pending || u.InProgress {
		t.Fatalf("mushroom: %+v %v", u, ok)
	}
	if _, ok := seen["update.home_assistant_core_update"]; ok {
		t.Fatal("an unavailable entity says nothing")
	}
	st, err := New(fake.URL, hatest.Token).Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range st.Updates {
		if u.EntityID == z2m && (u.Percent == nil || *u.Percent != 64) {
			t.Fatalf("status: %+v", u)
		}
		if u.EntityID != z2m && u.Percent != nil {
			t.Fatalf("a percentage out of nowhere: %+v", u)
		}
	}
}
