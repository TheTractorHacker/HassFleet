package manager

import (
	"archive/tar"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
)

// unlockSession is what confirming with password and code does to the session
// of a cookie.
func unlockSession(m *Manager, cookie string) {
	_, token, _ := strings.Cut(cookie, "=")
	m.sessions.with(token, func(s *session) { s.unlocked = time.Now() })
}

// tarOf makes a tar file of the given entries, in order.
func tarOf(entries ...[2]string) []byte {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, e := range entries {
		_ = w.WriteHeader(&tar.Header{Name: e[0], Size: int64(len(e[1])), Mode: 0o600, Typeflag: tar.TypeReg})
		_, _ = w.Write([]byte(e[1]))
	}
	_ = w.Close()
	return b.Bytes()
}

// secured is a part as Home Assistant encrypts it, as far as can be told
// without the key.
func secured() string {
	b := make([]byte, 48+32)
	copy(b, secureTarMagic)
	b[9] = 2
	binary.BigEndian.PutUint64(b[16:24], 20)
	return string(b)
}

// copiesFrom is a direct instance whose every download is data.
func copiesFrom(t *testing.T, m *Manager, id string, data []byte) (Instance, *int) {
	t.Helper()
	asked := new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*asked++
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return Instance{ID: id, Name: "Kantoor", Mode: "direct", URL: srv.URL, EncToken: m.store.seal("token")}, asked
}

func TestCheckerKeepsLittleOfABackup(t *testing.T) {
	t.Parallel()
	index := [2]string{"backup.json", `{}`}
	many := [][2]string{index}
	for i := range maxTarEntries + 1 {
		many = append(many, [2]string{fmt.Sprintf("x%d", i), ""})
	}
	if err := checkBackup(bytes.NewReader(tarOf(many...))); err != tooManyFiles {
		t.Errorf("many files: %v", err)
	}
	parts := [][2]string{index}
	for i := range maxParts + 1 {
		parts = append(parts, [2]string{fmt.Sprintf("p%d.tar", i), "x"})
	}
	if err := checkBackup(bytes.NewReader(tarOf(parts...))); err != tooManyFiles {
		t.Errorf("many parts: %v", err)
	}
	// A name that no part can have is not kept: here it would be a damaged one.
	long := [2]string{strings.Repeat("n", 5000) + ".tar", ""}
	if err := checkBackup(bytes.NewReader(tarOf(index, long))); err != nil {
		t.Errorf("long name: %v", err)
	}
}

func TestCheckerSaysLittleAboutMissingParts(t *testing.T) {
	t.Parallel()
	check := func(folders []string) string {
		raw, _ := json.Marshal(map[string]any{"folders": folders})
		err := checkBackup(bytes.NewReader(tarOf([2]string{"backup.json", string(raw)})))
		if err == nil {
			t.Fatal("parts missing and no complaint")
		}
		return err.Error()
	}
	var folders []string
	for i := range 500 {
		folders = append(folders, fmt.Sprintf("f%d", i), "share")
	}
	text := check(folders)
	if len(text) > 500 || !strings.Contains(text, "and 491 more are missing") || strings.Count(text, "share") != 1 {
		t.Errorf("%d bytes: %.300s", len(text), text)
	}
	if text := check(make([]string, maxParts+1)); text != string(tooMuchIndex) {
		t.Errorf("too many listed: %.300s", text)
	}
	if text := check(make([]string, maxIndexValues+1)); text != string(tooMuchIndex) {
		t.Errorf("too many values: %.300s", text)
	}
}

func TestUnfinishedCheckIsNotRepeatedForEver(t *testing.T) {
	m := newTestManager(t)
	dir := m.copyDir("x")
	_ = os.MkdirAll(dir, 0o700)
	good := tarOf([2]string{"backup.json", `{}`})
	for id, tries := range map[string]int{"aaa": 1, "bbb": maxUnfinished} {
		raw, _ := json.Marshal(Copy{ID: id, Size: int64(len(good)), Unfinished: tries})
		_ = os.WriteFile(filepath.Join(dir, id+".json"), raw, 0o600)
		_ = os.WriteFile(filepath.Join(dir, id+".tar"), good, 0o600)
	}
	// As a crash during the check of an older HassFleet left it: no details.
	var bad [][2]string
	for i := range maxTarEntries + 1 {
		bad = append(bad, [2]string{fmt.Sprintf("x%d", i), ""})
	}
	_ = os.WriteFile(filepath.Join(dir, "ccc.tar"), tarOf(bad...), 0o600)
	m.loadCopies()
	m.checkCopies()
	got := map[string]Copy{}
	for _, c := range m.copiesOf("x") {
		got[c.ID] = c
	}
	if c := got["aaa"]; c.Problem != "" || c.SHA256 == "" || c.Unfinished != 0 {
		t.Errorf("tried once: %+v", c)
	}
	if c := got["bbb"]; c.Problem != gaveUpChecking || c.SHA256 != "" {
		t.Errorf("tried three times: %+v", c)
	}
	if c := got["ccc"]; c.Problem != string(tooManyFiles) || c.Unfinished != 0 {
		t.Errorf("bad file from before: %+v", c)
	}
}

// Should HassFleet stop while it checks a new copy, the disk says so.
func TestNewCopyIsNotedBeforeItsCheck(t *testing.T) {
	m := newTestManager(t)
	data := tarOf([2]string{"backup.json", `{}`})
	in, _ := copiesFrom(t, m, "x", data)
	var during Copy
	check := checkNewCopy
	t.Cleanup(func() { checkNewCopy = check })
	checkNewCopy = func(file string) (string, error) {
		raw, _ := os.ReadFile(strings.TrimSuffix(file, ".tar") + ".json")
		_ = json.Unmarshal(raw, &during)
		return check(file)
	}
	if err := m.copyBackup(origin{}, in, ha.BackupEntry{ID: "abc", Agent: "backup.local", Size: int64(len(data))}); err != nil {
		t.Fatal(err)
	}
	if during.ID != "abc" || during.Unfinished != 1 {
		t.Fatalf("during the check: %+v", during)
	}
	if c := m.copiesOf("x"); len(c) != 1 || c[0].Unfinished != 0 || c[0].Problem != "" {
		t.Fatalf("after: %+v", c)
	}
}

func TestEncryptedCopiesOnly(t *testing.T) {
	m := newTestManager(t)
	index := [2]string{"backup.json", `{"homeassistant":{"version":"1"}}`}
	plain := tarOf(index, [2]string{"./homeassistant.tar.gz", "\x1f\x8b\x08 not encrypted"})
	plainTar := tarOf(index, [2]string{"homeassistant.tar", string(tarOf([2]string{"secrets.yaml", "password"}))})
	sealed := tarOf(index, [2]string{"./homeassistant.tar.gz", secured()})
	copyIt := func(data []byte, protected bool) (error, int) {
		in, asked := copiesFrom(t, m, "x", data)
		err := m.copyBackup(origin{}, in, ha.BackupEntry{ID: "abc", Agent: "backup.local", Size: int64(len(data)), Protected: protected})
		return err, *asked
	}
	// Off unless it is switched on.
	if err, _ := copyIt(plain, false); err != nil {
		t.Fatalf("off: %v", err)
	}
	m.removeCopies("x")
	_ = m.store.Update(func(d *Data) error { d.EncryptedCopiesOnly = true; return nil })
	if err, asked := copyIt(plain, false); err != errNotEncrypted || asked != 0 {
		t.Fatalf("said to be plain: %v, fetched %d times", err, asked)
	}
	for _, data := range [][]byte{plain, plainTar} {
		if err, _ := copyIt(data, true); err != errNotEncrypted {
			t.Fatalf("plain, but said to be encrypted: %v", err)
		}
		if files, _ := os.ReadDir(m.copyDir("x")); len(files) != 0 || len(m.copiesOf("x")) != 0 {
			t.Fatalf("left behind: %v", files)
		}
	}
	if err, _ := copyIt(sealed, true); err != nil {
		t.Fatalf("encrypted: %v", err)
	}
}

func TestCopyLimits(t *testing.T) {
	m := newTestManager(t)
	unit := gigabyte
	t.Cleanup(func() { gigabyte = unit })
	gigabyte = 1000
	a := addGroup(m, "A")
	one, two, free := addHome(m, "one", "direct", a), addHome(m, "two", "direct", a), addHome(m, "free", "direct", "")
	_ = m.store.Update(func(d *Data) error { d.CopyGBHome, d.CopyGBCustomer = 3, 4; return nil })
	now := time.Now()
	has := func(id string, sizes ...int64) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.copies[id] = nil
		for i, n := range sizes {
			m.copies[id] = append(m.copies[id], Copy{ID: fmt.Sprint(i), Size: n,
				Date: now.Add(-time.Duration(i+1) * 48 * time.Hour), CopiedAt: now.Add(-time.Duration(i+1) * 48 * time.Hour)})
		}
	}
	try := func(id string, size int64) string {
		in, _, _ := m.findInstance(id)
		release, err := m.reserveCopy(in, ha.BackupEntry{ID: "new", Date: now, Size: size})
		if err != nil {
			return err.Error()
		}
		m.mu.Lock()
		release()
		m.mu.Unlock()
		return ""
	}
	if got := try(one, 3001); !strings.Contains(got, "per home") {
		t.Errorf("one too big: %q", got)
	}
	has(one, 1500, 1500)
	if got := try(one, 1000); !strings.Contains(got, "per home") {
		t.Errorf("home full: %q", got)
	}
	// What the new one replaces does not count: three are kept.
	has(one, 900, 900, 1100)
	if got := try(one, 1000); got != "" {
		t.Errorf("replacing the oldest: %q", got)
	}
	has(one, 2000)
	has(two, 1500)
	if got := try(two, 600); !strings.Contains(got, "per customer") {
		t.Errorf("customer full: %q", got)
	}
	if got := try(two, 400); got != "" {
		t.Errorf("room left: %q", got)
	}
	// Damaged copies make way: they do not keep a home from getting a good one.
	has(one, 1500, 1500)
	m.mu.Lock()
	m.copies[one][0].Problem, m.copies[one][1].Problem = "x", "x"
	m.mu.Unlock()
	has(two)
	if got := try(one, 1000); got != "" {
		t.Errorf("only damaged ones in the way: %q", got)
	}
	has(two, 1500)
	// A copy that is being made counts.
	has(one, 1500)
	in, _, _ := m.findInstance(one)
	release, err := m.reserveCopy(in, ha.BackupEntry{ID: "new", Date: now, Size: 900})
	if err != nil {
		t.Fatal(err)
	}
	if got := try(two, 400); !strings.Contains(got, "per customer") {
		t.Errorf("another is under way: %q", got)
	}
	if got := try(one, 700); !strings.Contains(got, "per home") {
		t.Errorf("a second one of this home: %q", got)
	}
	m.mu.Lock()
	release()
	release()
	m.mu.Unlock()
	if len(m.reserved) != 0 {
		t.Errorf("still reserved: %v", m.reserved)
	}
	// A home of no customer only has its own limit.
	has(free, 2000)
	if got := try(free, 900); got != "" {
		t.Errorf("no customer: %q", got)
	}
}

func TestCopyOverTheLimitIsNotFetched(t *testing.T) {
	m := newTestManager(t)
	unit := gigabyte
	t.Cleanup(func() { gigabyte = unit })
	gigabyte = 100
	_ = m.store.Update(func(d *Data) error { d.CopyGBHome = 1; return nil })
	in, asked := copiesFrom(t, m, "x", make([]byte, 101))
	err := m.copyBackup(origin{}, in, ha.BackupEntry{ID: "abc", Agent: "backup.local", Size: 101})
	if err == nil || !strings.Contains(err.Error(), "per home") || *asked != 0 {
		t.Fatalf("%v, fetched %d times", err, *asked)
	}
}

func TestDamagedCopiesMakeRoomFirst(t *testing.T) {
	list := []Copy{{ID: "new", Size: 5, Problem: "x"}, {ID: "good", Size: 5}, {ID: "old", Size: 5, Problem: "x"}}
	kept, drop := trimDamaged(list, 6, "new")
	if len(kept) != 2 || len(drop) != 1 || drop[0].ID != "old" {
		t.Fatalf("kept %+v, dropped %+v", kept, drop)
	}
}

// Many backups in a short time do not push out those of the days before.
func TestRepeatedBackupsKeepOlderDays(t *testing.T) {
	m := newTestManager(t)
	now := time.Now()
	at := func(id string, ago time.Duration) Copy {
		return Copy{ID: id, Automatic: true, Date: now.Add(-ago), CopiedAt: now.Add(-ago)}
	}
	ids := func(l []Copy) (s string) {
		for _, c := range l {
			s += c.ID + " "
		}
		return strings.TrimSpace(s)
	}
	list := []Copy{at("d1", 25*time.Hour), at("d2", 49*time.Hour), at("d3", 73*time.Hour)}
	for i := range 5 {
		list = append(list, at(fmt.Sprintf("n%d", i), time.Duration(5-i)*time.Minute))
		sortCopies(list)
		list, _ = splitCopies(list, m.keepCopies())
	}
	if got := ids(list); got != "n4 d1 d2" {
		t.Errorf("after five in a row: %s", got)
	}
	// Daily backups are not quite a day apart and rotate as before.
	list = []Copy{at("a", 0), at("b", 23*time.Hour), at("c", 47*time.Hour), at("d", 70*time.Hour)}
	if kept, _ := splitCopies(list, 3); ids(kept) != "a b c" {
		t.Errorf("daily: %s", ids(kept))
	}
	// The date is what the other end says, so it does not count here.
	list = []Copy{at("a", 0), at("b", time.Minute), at("c", 48*time.Hour)}
	list[0].Date, list[1].Date = now.Add(1000*time.Hour), now.Add(900*time.Hour)
	if kept, _ := splitCopies(list, 2); ids(kept) != "a c" {
		t.Errorf("made up dates: %s", ids(kept))
	}
}

func TestHomesStaffMayAdd(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	sam := addUser(t, m, "sam", "user", true)
	a := addGroup(m, "A")
	addHome(m, "one", "app", a)
	two := 2
	one := 1
	_ = m.store.Update(func(d *Data) error {
		d.userByID(sam.ID).Access = []Grant{{Group: a, Level: "manage"}}
		d.PublicAddress = "hf.example.com:7443"
		d.HomesPerCustomer, d.DirectPerCustomer = &two, &one
		return nil
	})
	add := func(u *User, name, mode string) (int, string) {
		w := from(h, "192.0.2.1", "POST", "/api/instances", `{"name":"`+name+`","mode":"`+mode+`","group":"`+a+`","url":"http://127.0.0.1:1","token":"x"}`, as(m, u)...)
		return w.Code, w.Body.String()
	}
	if code, out := add(sam, "two", "app"); code != 200 {
		t.Fatalf("within the limit: %d %s", code, out)
	}
	if code, out := add(sam, "three", "app"); code != 403 || !strings.Contains(out, "ask an admin") {
		t.Fatalf("over the limit: %d %s", code, out)
	}
	if code, out := add(boss, "three", "app"); code != 200 {
		t.Fatalf("an admin: %d %s", code, out)
	}
	ten, none := 10, 0
	_ = m.store.Update(func(d *Data) error { d.HomesPerCustomer, d.DirectPerCustomer = &ten, &none; return nil })
	direct := addHome(m, "direct", "direct", a)
	// Refused before anything is tried at the address.
	if code, out := add(sam, "four", "direct"); code != 403 || !strings.Contains(out, errDirectAdminOnly.Error()) {
		t.Fatalf("direct: %d %s", code, out)
	}
	w := from(h, "192.0.2.1", "PUT", "/api/instances/"+direct+"/token", `{"token":"x","url":"http://127.0.0.1:2"}`, as(m, sam)...)
	if w.Code != 403 || !strings.Contains(w.Body.String(), errDirectAdminOnly.Error()) {
		t.Fatalf("another address: %d %s", w.Code, w.Body)
	}
}

func TestLimitSettings(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	put := func(extra string) int {
		return from(h, "192.0.2.1", "PUT", "/api/settings", `{"public_address":"hf.example.com:7443","poll_seconds":60,"backup_days":7`+extra+`}`, as(m, boss)...).Code
	}
	get := func() (out struct {
		Limits Limits `json:"limits"`
		Only   bool   `json:"encrypted_copies_only"`
	}) {
		_ = json.Unmarshal(from(h, "192.0.2.1", "GET", "/api/settings", "", as(m, boss)...).Body.Bytes(), &out)
		return out
	}
	if got := get(); got.Limits != defaultLimits || got.Only {
		t.Fatalf("defaults: %+v", got)
	}
	if code := put(`,"copy_gb_home":7,"direct_per_customer":0,"encrypted_copies_only":true`); code != 200 {
		t.Fatalf("set: %d", code)
	}
	want := defaultLimits
	want.CopyGBHome, want.DirectPerCustomer = 7, 0
	// What a request leaves out stays.
	if code := put(""); code != 200 {
		t.Fatalf("without them: %d", code)
	}
	if got := get(); got.Limits != want || !got.Only {
		t.Fatalf("after: %+v", got)
	}
	for _, bad := range []string{`,"copy_gb_home":0`, `,"copy_gb_customer":-1`, `,"homes_per_customer":-1`, `,"direct_per_customer":99999999`} {
		if code := put(bad); code != 400 {
			t.Errorf("%s: %d", bad, code)
		}
	}
	// Unset limits are not written, so an older HassFleet reads what it did.
	raw, _ := os.ReadFile(filepath.Join(m.cfg.DataDir, fileData))
	if strings.Contains(string(raw), "copy_gb_customer") || strings.Contains(string(raw), "homes_per_customer") {
		t.Errorf("unset limits written: %s", raw)
	}
}

func TestDownloadAndRemovalNeedConfirming(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	id := addHome(m, "Kantoor", "app", "")
	_ = os.MkdirAll(m.copyDir(id), 0o700)
	_ = os.WriteFile(filepath.Join(m.copyDir(id), "abc.tar"), []byte("secret"), 0o600)
	m.copies[id] = []Copy{{ID: "abc"}}
	cookie := as(m, boss)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		return from(h, "192.0.2.1", method, path, body, cookie...)
	}
	asks := func(w *httptest.ResponseRecorder) bool {
		return w.Code == 403 && strings.Contains(w.Body.String(), `"confirm":true`)
	}
	if w := call("GET", "/api/instances/"+id+"/copies/abc", ""); !asks(w) {
		t.Fatalf("download without confirming: %d %s", w.Code, w.Body)
	}
	if w := call("DELETE", "/api/instances/"+id, ""); !asks(w) {
		t.Fatalf("removal without confirming: %d %s", w.Code, w.Body)
	}
	if w := call("DELETE", "/api/instances/"+id, `{"password":"wrong","code":"000000"}`); w.Code != 403 {
		t.Fatalf("removal with a wrong password: %d", w.Code)
	}
	if w := call("POST", "/api/security/confirm", `{"password":"wrong","code":"000000"}`); w.Code != 403 {
		t.Fatalf("confirmed with a wrong password: %d", w.Code)
	}
	if _, ok := m.copies[id]; !ok {
		t.Fatal("removed anyway")
	}
	step := time.Now().Unix() / 30
	if w := call("POST", "/api/security/confirm", stepUpBody(totpAt(testSecret, step))); w.Code != 200 {
		t.Fatalf("confirm: %d %s", w.Code, w.Body)
	}
	if w := call("GET", "/api/instances/"+id+"/copies/abc", ""); w.Code != 200 || w.Body.String() != "secret" {
		t.Fatalf("download after confirming: %d %s", w.Code, w.Body)
	}
	// Another session of the same person has not confirmed anything.
	other := from(h, "192.0.2.1", "GET", "/api/instances/"+id+"/copies/abc", "", as(m, boss)...)
	if !asks(other) {
		t.Fatalf("another session: %d %s", other.Code, other.Body)
	}
	// It ends after a while.
	m.sessions.mu.Lock()
	for _, s := range m.sessions.byToken {
		s.unlocked = s.unlocked.Add(-unlockLife)
	}
	m.sessions.mu.Unlock()
	if w := call("GET", "/api/instances/"+id+"/copies/abc", ""); !asks(w) {
		t.Fatalf("download much later: %d", w.Code)
	}
	// Password and code can also come with the removal itself.
	if w := call("DELETE", "/api/instances/"+id, stepUpBody(totpAt(testSecret, step+1))); w.Code != 200 {
		t.Fatalf("removal: %d %s", w.Code, w.Body)
	}
	// Nothing is lost with one that has no copies and no history.
	empty := addHome(m, "new", "app", "")
	if w := call("DELETE", "/api/instances/"+empty, ""); w.Code != 200 {
		t.Fatalf("remove an empty one: %d %s", w.Code, w.Body)
	}
}

func TestEventsOfOneInstanceAreLimited(t *testing.T) {
	m := newTestManager(t)
	id := addHome(m, "Noisy", "app", "")
	other := addHome(m, "Quiet", "app", "")
	count := func(inst, start string) int {
		return m.countEvents(func(e Event) bool { return e.InstID == inst && strings.HasPrefix(e.Text, start) })
	}
	for i := range 300 {
		m.addEvent(Event{Level: "error", InstID: id, Kind: kindIntegration, Text: fmt.Sprintf("Integration %d failed", i)})
	}
	if n := count(id, "Integration "); n != eventBurst {
		t.Errorf("%d lines of one instance", n)
	}
	if n := count(id, textLeftOut); n != 1 {
		t.Errorf("said %d times that lines are left out", n)
	}
	// Not the alerts, not another instance, and not what people do.
	m.addEvent(Event{Level: "error", InstID: id, Kind: kindBackup, Text: "Backup failed in Home Assistant: x"})
	m.addEvent(Event{Level: "info", InstID: id, Text: "Backup made in a minute"})
	m.addEvent(Event{Level: "info", InstID: other, Kind: kindIntegration, Text: "Integration x works again"})
	m.addEvent(Event{Level: "info", InstID: id, User: "boss", Text: "Checked for updates"})
	if count(id, "Backup failed") != 1 || count(id, "Backup made") != 1 || count(other, "Integration ") != 1 || count(id, "Checked") != 1 {
		t.Error("a line that should be there is left out")
	}
}

func TestNotificationQueueIsLimited(t *testing.T) {
	m := newTestManager(t)
	delay := bundleDelay
	t.Cleanup(func() { bundleDelay = delay })
	bundleDelay = time.Hour
	_ = m.store.Update(func(d *Data) error { n := d.notify(); n.MailEnabled = true; return nil })
	for range 800 {
		m.queueNotify(Event{Kind: kindOffline, InstID: "noisy", Instance: "Noisy", Text: strings.Repeat("x", 2000)})
	}
	m.queueNotify(Event{Kind: kindOffline, InstID: "quiet", Instance: "Quiet", Text: "Offline for an hour"})
	m.notifier.mu.Lock()
	defer m.notifier.mu.Unlock()
	m.notifier.timer.Stop()
	if n := len(m.notifier.pending); n != maxAlertsPerSource+1 {
		t.Fatalf("%d waiting", n)
	}
	title, body := composeNotify(m.theBrand(), m.notifier.pending, m.notifier.more)
	if title != "HassFleet · 801 alerts" || !strings.Contains(body, "Quiet: Offline for an hour") || !strings.Contains(body, "780 more") || len(body) > 20_000 {
		t.Fatalf("%q, %d bytes", title, len(body))
	}
}

// An open confirmation ends when it was going to: asking again with nothing to
// check must not move that.
func TestConfirmationDoesNotRenewItself(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	cookie := as(m, boss)
	_, token, _ := strings.Cut(cookie[1], "=")
	nearlyOver := time.Now().Add(-unlockLife + time.Minute)
	m.sessions.with(token, func(s *session) { s.unlocked = nearlyOver })

	for _, body := range []string{`{}`, `{"password":"wrong","code":"000000"}`} {
		if w := from(h, "192.0.2.1", "POST", "/api/security/confirm", body, cookie...); w.Code != 200 {
			t.Fatalf("asking while confirmed: %d %s", w.Code, w.Body)
		}
		m.sessions.with(token, func(s *session) {
			if !s.unlocked.Equal(nearlyOver) {
				t.Fatalf("%s moved the end of the confirmation by %s", body, s.unlocked.Sub(nearlyOver))
			}
		})
	}
}
