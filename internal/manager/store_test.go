package manager

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/TheTractorHacker/HassFleet/internal/connector"
	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
)

// breakSaving makes writing the settings fail, as on a full disk, until the
// returned function is called.
func breakSaving(t *testing.T, m *Manager) func() {
	t.Helper()
	tmp := m.store.path + ".tmp"
	if err := os.Mkdir(tmp, 0o700); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Remove(tmp); err != nil {
			t.Fatal(err)
		}
	}
}

func TestConnectorSurvivesAFailedSave(t *testing.T) {
	m := newTestManager(t)
	fake := hatest.New(t)
	id, keyText := addInstance(t, m, "Thuis")
	key, err := enroll.Decode(keyText)
	if err != nil {
		t.Fatal(err)
	}
	c := &connector.Connector{Key: key, Client: ha.New(fake.URL, hatest.Token), Mode: "app", StatePath: filepath.Join(t.TempDir(), "state.json"), Version: "test"}

	// Enrolling: the key is not used up, and the connector tries again.
	repair := breakSaving(t, m)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.RunOnce(ctx); err == nil || errors.Is(err, connector.ErrKeyRejected) {
		t.Fatalf("enrolling while nothing can be saved: %v", err)
	}
	m.store.View(func(d *Data) {
		if in := d.instance(id); in.CodeHash == "" || in.TokenHash != "" {
			t.Fatalf("the failed enrollment is in effect: %+v", in)
		}
	})
	repair()

	run := func() (stop func()) {
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() { _ = c.Run(ctx); close(done) }()
		waitFor(t, "online", func() bool { return m.testView(id).Online })
		return func() { cancel(); <-done }
	}
	run()()
	waitFor(t, "offline", func() bool { return !m.testView(id).Online })

	// Reconnecting saves nothing, so it works while saving does not.
	defer breakSaving(t, m)()
	run()()
	if _, err := os.Stat(c.StatePath); err != nil {
		t.Fatalf("the connector lost its token: %v", err)
	}
}

func TestUnsavedChangesAreNotReportedAsDone(t *testing.T) {
	m := newTestManager(t)
	api := newAPI(t, m)
	const pw = "long-enough-pw"
	hash, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.MinCost)
	codes, hashes := newRecoveryCodes()
	_ = m.store.Update(func(d *Data) error {
		u := d.Users[0]
		u.PasswordHash, u.TOTPSecret, u.RecoveryHashes = string(hash), m.store.seal("12345678901234567890"), slices.Clone(hashes)
		return nil
	})
	user := func() (u User) {
		m.store.View(func(d *Data) { u = *d.Users[0] })
		return u
	}
	before := user()
	// Signed in with the password set above.
	api.cookie = cookieOf(m, &before, stateFull)
	defer breakSaving(t, m)()

	step := func(code string) string { return `"password":"` + pw + `","code":"` + code + `"` }
	change := `{"current":"` + pw + `","code":"` + codes[0] + `","new":"another-long-pw"}`
	if code, out := api.send("POST", "/api/password", change); code != 500 {
		t.Fatalf("password: %d %v", code, out)
	}
	if user().PasswordHash != before.PasswordHash {
		t.Fatal("the unsaved password is in effect")
	}
	// The recovery code that was used stays used.
	if code, _ := api.send("POST", "/api/password", change); code != 403 {
		t.Fatalf("a used recovery code was accepted again: %d", code)
	}
	if code, out := api.send("POST", "/api/security/recovery", `{`+step(codes[1])+`}`); code != 500 || out["recovery_codes"] != nil {
		t.Fatalf("recovery codes: %d %v", code, out)
	}
	if got := user().RecoveryHashes; !slices.Equal(got, hashes[2:]) {
		t.Fatal("unsaved recovery codes are in effect")
	}
	code, out := api.send("POST", "/api/2fa/begin", `{`+step(codes[2])+`}`)
	if code != 200 {
		t.Fatalf("2fa begin: %d %v", code, out)
	}
	secret, err := b32.DecodeString(out["secret"].(string))
	if err != nil {
		t.Fatal(err)
	}
	if code, out := api.send("POST", "/api/2fa/confirm", `{"code":"`+totpAt(secret, time.Now().Unix()/30)+`"}`); code != 500 {
		t.Fatalf("2fa confirm: %d %v", code, out)
	}
	if user().TOTPSecret != before.TOTPSecret {
		t.Fatal("the unsaved authenticator is in effect")
	}
	if code, _ := api.send("PUT", "/api/settings", `{"public_address":"h.example.com:7443","poll_seconds":600,"backup_days":3,"keep_copies":4}`); code != 500 {
		t.Fatalf("settings: %d", code)
	}
	m.store.View(func(d *Data) {
		if d.PollSeconds == 600 {
			t.Fatal("unsaved settings are in effect")
		}
	})
}
