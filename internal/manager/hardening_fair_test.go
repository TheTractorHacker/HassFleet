package manager

import (
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
)

// One instance that keeps failing pushes out its own lines, not another's.
func TestAFailingInstancePushesOutOnlyItsOwnLines(t *testing.T) {
	t.Parallel()
	list := []Event{{InstID: "other", Text: "Offline for 10 minutes"}}
	for range keepSystem + 20 {
		list = trimEvents(append(list, Event{InstID: "noisy", Text: "Update failed: nope"}))
	}
	if len(list) != keepSystem || list[0].InstID != "other" {
		t.Fatalf("%d kept, the first %+v", len(list), list[0])
	}
	// Also when the lines all differ, as from a connector that makes them up.
	for i := range keepSystem {
		list = trimEvents(append(list, Event{InstID: "noisy", Text: fmt.Sprintf("Backup failed in Home Assistant: %d", i)}))
	}
	if list[0].InstID != "other" {
		t.Fatalf("pushed out: the first is %+v", list[0])
	}
}

// Whoever repeats an action, as someone who took over an account may, does not
// erase what that account did before.
func TestRepeatingAnActionKeepsTheRestOfTheTrail(t *testing.T) {
	t.Parallel()
	var list []Event
	add := func(text string) {
		list = trimEvents(append(list, Event{User: "u", UserID: "u", InstID: "i", Text: text, Kind: auditKind(text)}))
	}
	has := func(text string) {
		t.Helper()
		for _, e := range list {
			if e.Text == text {
				return
			}
		}
		t.Fatalf("pushed out: %q", text)
	}
	const (
		skipped    = "Skipped an update"
		downloaded = "Backup copy downloaded: 1 Dec 2026 03:00"
		password   = "Password changed (other sessions logged out)"
	)
	add(skipped)
	add(downloaded)
	add(password)
	add(textOpened)
	for range keepAudit + 10 {
		add("Checked for updates")
	}
	has(skipped)
	// Routine actions that all differ push out no security matter.
	for i := range keepAudit + 10 {
		add(fmt.Sprintf(`Renamed from "x%d"`, i))
	}
	has(downloaded)
	has(password)
	has(textOpened)
	// Nor does repeating one security matter push out another.
	for range keepAudit + 10 {
		add("Backup copy downloaded: 2 Dec 2026 03:00")
	}
	has(downloaded)
	has(password)
	has(textOpened)
	if len(list) != 2*keepAudit {
		t.Fatalf("%d kept", len(list))
	}
}

func TestOnlyListedUpdatesAreStartedAndOneAtATime(t *testing.T) {
	m := newTestManager(t)
	fake := hatest.New(t)
	api := newAPI(t, m)
	id := addDirect(t, m, api, "Kantoor", fake.URL)
	install := func(body string) (int, string) {
		code, out := api.send("POST", "/api/instances/"+id+"/install", body)
		msg, _ := out["error"].(string)
		return code, msg
	}
	lines := func() int {
		return m.countEvents(func(e Event) bool { return strings.HasPrefix(e.Text, "Started ") || e.Kind == kindUpdateDone })
	}
	for _, body := range []string{
		`{"entity_ids":["update.nope"]}`,
		`{"entity_ids":["update.zigbee2mqtt_update","update.nope"]}`,
		// Installed already, so not listed.
		`{"entity_ids":["update.mushroom_update"]}`,
	} {
		if code, msg := install(body); code != 400 || !strings.Contains(msg, "not listed") {
			t.Fatalf("%s: %d %q", body, code, msg)
		}
	}
	if n := lines(); n != 0 || len(fake.Installed()) != 0 {
		t.Fatalf("%d lines, installed %v", n, fake.Installed())
	}
	if code, msg := install(`{"entity_ids":["update.zigbee2mqtt_update","update.zigbee2mqtt_update"]}`); code != 200 {
		t.Fatalf("install: %d %q", code, msg)
	}
	if code, msg := install(`{"entity_ids":["update.zigbee2mqtt_update"]}`); code != 400 || !strings.Contains(msg, "already updating") {
		t.Fatalf("a second one: %d %q", code, msg)
	}
	waitFor(t, "install call", func() bool { return len(fake.Installed()) > 0 })
	if !m.hasEvent("Kantoor", "Started 1 update") || lines() != 1 || len(fake.Installed()) != 1 {
		t.Fatalf("%d lines, installed %v", lines(), fake.Installed())
	}
}

// Nor while the one before is still being asked for.
func TestNoUpdateWhileAnotherIsAskedFor(t *testing.T) {
	in := Instance{ID: "x", Name: "Thuis"}
	for _, l := range []*live{{installing: 1}, {updating: time.Now()}} {
		l.status = &ha.Status{}
		if why := canInstall(in, l); !strings.Contains(why, "already updating") {
			t.Fatalf("%q", why)
		}
	}
}

// There is no JavaScript test runner, so these look at the source.
func TestBackupDialogAsksNoCopyThatIsRefused(t *testing.T) {
	raw, err := fs.ReadFile(webFS, "web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(raw)
	for _, want := range []string{
		`sel.filter((i) => !can(i, "manage") && !i.copy_backups)`, // as mayKeepCopy
		`sel.filter((i) => !i.copies_allowed)`,
		"const why = noCopyWhy(picked);\n    box.disabled = !!why;\n    if (why) box.checked = false;",
		"picked = homes;",
		`root.addEventListener("change", sync);`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("app.js lacks %q", want)
		}
	}
}

func TestInstancePageLinksActivityByIDOnly(t *testing.T) {
	raw, err := fs.ReadFile(webFS, "web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(raw)
	if !strings.Contains(js, "S.events.filter((e) => e.instance_id === i.id)") || strings.Contains(js, "e.instance === i.name") {
		t.Fatal("the instance page links activity by name")
	}
}
