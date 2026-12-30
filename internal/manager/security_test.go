package manager

// Regression tests for the findings about signing in, invite links, reverse
// proxies and direct connections.

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/TheTractorHacker/HassFleet/internal/hatest"
)

const testPassword = "long-enough-pw"

var testSecret = []byte("12345678901234567890")

// from sends a request as if it came from addr. headers are name, value pairs.
func from(h http.Handler, addr, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = addr + ":5000"
	r.Header.Set("X-HassFleet", "1")
	for i := 0; i+1 < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// addUser adds a user with testPassword, and with testSecret when enrolled.
func addUser(t *testing.T, m *Manager, name, role string, enrolled bool) *User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	u := newUser(name, string(hash), role)
	if enrolled {
		u.TOTPSecret = m.store.seal(string(testSecret))
	}
	_ = m.store.Update(func(d *Data) error { d.Users = append(d.Users, u); return nil })
	return u
}

// testSession signs a user in as the handlers do.
func testSession(m *Manager, userID, state, ip string) string {
	token, ok := m.newSession(userID, state, ip, func(*User) bool { return true })
	if !ok {
		panic("no such user: " + userID)
	}
	return token
}

func cookieOf(m *Manager, u *User, state string) string {
	return cookiePlain + "=" + testSession(m, u.ID, state, "192.0.2.1")
}

func login(h http.Handler, addr, user, password string) int {
	body, _ := json.Marshal(map[string]string{"username": user, "password": password})
	return from(h, addr, "POST", "/api/login", string(body)).Code
}

func stepUpBody(code string) string {
	return `{"password":"` + testPassword + `","code":"` + code + `"}`
}

func nowCode() string { return totpAt(testSecret, time.Now().Unix()/30) }

func TestLoginLimitCountsEverySpelling(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	addUser(t, m, "sam", "admin", true)
	names := []string{"sam", " sam", "sam ", "  sam", "sam\t", "SAM", "Sam ", "\u017fam", "sam\n", "\tsam"}
	for i, name := range names {
		if code := login(h, fmt.Sprintf("198.51.100.%d", i+1), name, "wrong-password"); code != 401 {
			t.Fatalf("%q: %d", name, code)
		}
	}
	// After ten wrong passwords a new address gets three tries, however the
	// name is spelled.
	for i, name := range names[:maxAttemptsNew] {
		if code := login(h, "198.51.100.99", name, "wrong-password"); code != 401 {
			t.Fatalf("try %d: %d", i+1, code)
		}
	}
	if code := login(h, "198.51.100.99", "sam", testPassword); code != 429 {
		t.Fatalf("the account limit was avoided with other spellings: %d", code)
	}
}

func TestOneAddressCannotLockAnAccount(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	u := addUser(t, m, "admin", "admin", true)
	for i := 0; i < 12; i++ {
		login(h, "198.51.100.1", "admin", "wrong-password")
	}
	if code := login(h, "198.51.100.1", "admin", testPassword); code != 429 {
		t.Fatalf("the guessing address is not limited: %d", code)
	}
	if code := login(h, "198.51.100.2", "admin", testPassword); code != 200 {
		t.Fatalf("one address locked the account: %d", code)
	}
	// Nor can two or three together: whoever has not guessed yet still gets in.
	for _, addr := range []string{"198.51.100.3", "198.51.100.5"} {
		for i := 0; i < 5; i++ {
			login(h, addr, "admin", "wrong-password")
		}
	}
	if code := login(h, "198.51.100.4", "admin", testPassword); code != 200 {
		t.Fatalf("strangers locked the account: %d", code)
	}
	w := from(h, "198.51.100.1", "POST", "/api/security/recovery", stepUpBody(nowCode()), "Cookie", cookieOf(m, u, stateFull))
	if w.Code != 200 {
		t.Fatalf("failed sign-ins blocked a sensitive change: %d %s", w.Code, w.Body)
	}
}

// Guessing from ever more addresses stays limited, and the owner of the
// account is still not locked out where they signed in before.
func TestGuessingFromManyAddressesIsLimited(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	addUser(t, m, "admin", "admin", true)
	// The second factor is what makes an address known.
	w := from(h, "192.0.2.50", "POST", "/api/login", `{"username":"admin","password":"`+testPassword+`"}`)
	name, value, _ := strings.Cut(strings.Split(w.Header().Get("Set-Cookie"), ";")[0], "=")
	if w := from(h, "192.0.2.50", "POST", "/api/login/mfa", `{"code":"`+nowCode()+`"}`, "Cookie", name+"="+value); w.Code != 200 {
		t.Fatalf("sign in: %d %s", w.Code, w.Body)
	}
	tried := 0
	for i := range 80 {
		addr := fmt.Sprintf("198.51.100.%d", i+1)
		for login(h, addr, "admin", "wrong-password") != 429 {
			if tried++; tried > maxAttemptsAll {
				t.Fatalf("no end to the guessing: %d tries", tried)
			}
		}
	}
	if tried != maxAttemptsAll {
		t.Fatalf("tries: %d", tried)
	}
	if code := login(h, "203.0.113.9", "admin", testPassword); code != 429 {
		t.Fatalf("a new address after %d wrong passwords: %d", tried, code)
	}
	if code := login(h, "192.0.2.50", "admin", testPassword); code != 200 {
		t.Fatalf("where the owner signed in before: %d", code)
	}
}

// Attempts made at the same time count before any of them is checked.
func TestParallelAttemptsAreLimited(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	u := addUser(t, m, "admin", "admin", true)
	slow, _ := bcrypt.GenerateFromPassword([]byte(testPassword), 10)
	_ = m.store.Update(func(d *Data) error { d.userByID(u.ID).PasswordHash = string(slow); return nil })
	// together makes n tries at once and counts those not refused with 429.
	together := func(n int, try func() int) int {
		var wg sync.WaitGroup
		var count atomic.Int32
		start := make(chan struct{})
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if try() != 429 {
					count.Add(1)
				}
			}()
		}
		close(start)
		wg.Wait()
		return int(count.Load())
	}
	if n := together(40, func() int { return login(h, "198.51.100.1", "admin", "wrong-password") }); n != maxAttemptsBoth {
		t.Fatalf("%d passwords tried at once, want %d", n, maxAttemptsBoth)
	}
	cookie := cookieOf(m, u, stateFull)
	// Confirming a change answers 403 either way; what was checked is logged.
	together(40, func() int {
		return from(h, "198.51.100.2", "POST", "/api/security/recovery", `{"password":"wrong-password"}`, "Cookie", cookie).Code
	})
	m.mu.Lock()
	defer m.mu.Unlock()
	wrong := 0
	for _, e := range m.events {
		if e.Text == "Wrong password or code for a sensitive change" && e.User == "admin" && e.IP == "198.51.100.2" {
			wrong++
		}
	}
	if wrong != maxAttempts {
		t.Fatalf("%d confirmations checked and logged, want %d", wrong, maxAttempts)
	}
}

func TestHalfSignedInSessionsAreLimited(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	addUser(t, m, "admin", "admin", true)
	last := ""
	for i := 0; i < maxHalfSignedIn+5; i++ {
		w := from(h, "198.51.100.1", "POST", "/api/login", `{"username":"admin","password":"`+testPassword+`"}`)
		if w.Code != 200 { // right passwords do not count against the limit
			t.Fatalf("login %d: %d", i, w.Code)
		}
		last = w.Result().Cookies()[0].Value
	}
	m.sessions.mu.Lock()
	n := len(m.sessions.byToken)
	m.sessions.mu.Unlock()
	if n != maxHalfSignedIn || m.sessions.get(last, false) == nil {
		t.Fatalf("%d sessions that miss a second factor, want %d with the newest", n, maxHalfSignedIn)
	}
}

func TestLongNamesAndOldFailuresAreNotKept(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	if code := login(h, "198.51.100.1", strings.Repeat("x", 100_000), "wrong-password"); code != 401 {
		t.Fatalf("long name: %d", code)
	}
	m.sessions.mu.Lock()
	kept := len(m.sessions.failures)
	m.sessions.failures["name:gone"] = []time.Time{time.Now().Add(-time.Hour)}
	m.sessions.swept = time.Time{}
	m.sessions.mu.Unlock()
	if kept != 0 {
		t.Fatalf("a long name was remembered (%d entries)", kept)
	}
	m.sessions.fail("ip:198.51.100.2")
	m.sessions.mu.Lock()
	defer m.sessions.mu.Unlock()
	if _, ok := m.sessions.failures["name:gone"]; ok {
		t.Fatal("an expired entry stays")
	}
}

// Anyone may ask for a passkey challenge, so asking must not cancel the
// sign-in of someone else, such as of all the others behind one proxy.
func TestStrangersCannotCancelPasskeySignIns(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	begin := func() string {
		w := from(h, "198.51.100.1", "POST", "http://hf.example.test/api/login/passkey/begin", "", "X-Forwarded-Proto", "https")
		var out struct{ Token string }
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		if w.Code != 200 || out.Token == "" {
			t.Fatalf("begin: %d %s", w.Code, w.Body)
		}
		return out.Token
	}
	first := begin()
	for i := 0; i < 1100; i++ {
		begin()
	}
	pl := m.sessions.openPasskeyLogin(first)
	if pl == nil {
		t.Fatal("the flood cancelled an earlier sign-in")
	}
	if !m.sessions.usePasskeyLogin(pl) || m.sessions.usePasskeyLogin(pl) {
		t.Fatal("a challenge must work exactly once")
	}
	changed := []byte(first)
	changed[len(changed)/2] ^= 1
	for _, bad := range []string{"", "x", string(changed)} {
		if m.sessions.openPasskeyLogin(bad) != nil {
			t.Fatalf("%q accepted", bad)
		}
	}
	if newSessions().openPasskeyLogin(first) != nil {
		t.Fatal("a challenge of another run accepted")
	}

	// A challenge can be tried more than once, so wrong answers are limited.
	finish := func() int {
		return from(h, "198.51.100.1", "POST", "http://hf.example.test/api/login/passkey/finish?token="+first, "{}", "X-Forwarded-Proto", "https").Code
	}
	for i := 0; i < maxAttempts; i++ {
		if code := finish(); code != 401 {
			t.Fatalf("wrong answer %d: %d", i, code)
		}
	}
	if code := finish(); code != 429 {
		t.Fatalf("wrong answers are not limited: %d", code)
	}
}

// Links made before HassFleet kept who made them by ID keep working after the
// upgrade.
func TestInviteLinksFromBeforeTheUpgrade(t *testing.T) {
	m := newTestManager(t)
	boss := addUser(t, m, "Boss", "admin", true)
	later := addUser(t, m, "later", "admin", true)
	now := time.Now().UTC()
	old := func(token, by string, created time.Time) *Invite {
		return &Invite{ID: token, TokenHash: hashToken(token), Role: "user", By: by, Created: created, Expires: now.Add(time.Hour)}
	}
	_ = m.store.Update(func(d *Data) error {
		d.userByID(boss.ID).Created = now.Add(-time.Hour)
		d.userByID(later.ID).Created = now
		d.Invites = []*Invite{old("boss", "Boss", now.Add(-time.Minute)), old("gone", "gone", now), old("taken", "later", now.Add(-time.Minute))}
		return nil
	})
	upgraded, err := New(Config{DataDir: m.cfg.DataDir})
	if err != nil {
		t.Fatal(err)
	}
	h := upgraded.Handler()
	check := func(token string) int {
		return from(h, "192.0.2.1", "POST", "/api/invite/check", `{"token":"`+token+`"}`).Code
	}
	if code := check("boss"); code != 200 {
		t.Fatalf("link of an admin: %d", code)
	}
	for _, token := range []string{"gone", "taken"} {
		if code := check(token); code != 404 {
			t.Fatalf("link %q: %d", token, code)
		}
	}
	upgraded.store.View(func(d *Data) {
		d.pruneInvites(time.Now())
		if len(d.Invites) != 1 || d.Invites[0].ByID != boss.ID {
			t.Fatalf("links left: %+v", d.Invites)
		}
	})
}

func TestInviteLinksEndWithTheirMaker(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	bossCookie := cookieOf(m, boss, stateFull)
	unlockSession(m, bossCookie)
	for _, how := range []string{"demoted", "removed"} {
		leaver := addUser(t, m, how, "admin", true)
		w := from(h, "192.0.2.1", "POST", "/api/invites", `{"role":"user"}`, "Cookie", cookieOf(m, leaver, stateFull))
		var out struct{ Token string }
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		token := `{"token":"` + out.Token + `","username":"back-` + how + `","password":"` + testPassword + `"}`
		if code := from(h, "192.0.2.2", "POST", "/api/invite/check", token).Code; code != 200 {
			t.Fatalf("%s: fresh link: %d", how, code)
		}
		if how == "demoted" {
			w = from(h, "192.0.2.1", "PATCH", "/api/users/"+leaver.ID, `{"role":"user"}`, "Cookie", bossCookie)
		} else {
			w = from(h, "192.0.2.1", "DELETE", "/api/users/"+leaver.ID, "", "Cookie", bossCookie)
		}
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", how, w.Code, w.Body)
		}
		m.store.View(func(d *Data) {
			if len(d.Invites) != 0 {
				t.Fatalf("%s: the link is still listed", how)
			}
		})
		if code := from(h, "192.0.2.2", "POST", "/api/invite/accept", token).Code; code != 404 {
			t.Fatalf("%s: link still works: %d", how, code)
		}
	}
	// Accepting checks the maker too, also when the link was not removed.
	_ = m.store.Update(func(d *Data) error {
		d.Invites = append(d.Invites, &Invite{ID: "x", TokenHash: hashToken("left"), Role: "admin", ByID: "nobody", Expires: time.Now().Add(time.Hour)})
		return nil
	})
	if code := from(h, "192.0.2.3", "POST", "/api/invite/accept", `{"token":"left","username":"eve","password":"`+testPassword+`"}`).Code; code != 404 {
		t.Fatalf("link of someone who is not an admin: %d", code)
	}
}

func TestOldEnrollmentSessionCannotReplaceTheAuthenticator(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	u := addUser(t, m, "admin", "admin", false)
	first, second := cookieOf(m, u, stateEnroll), cookieOf(m, u, stateEnroll)
	enroll := func(cookie string) int {
		w := from(h, "192.0.2.1", "POST", "/api/2fa/begin", "{}", "Cookie", cookie)
		var out struct{ Secret string }
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		secret, _ := b32.DecodeString(out.Secret)
		return from(h, "192.0.2.1", "POST", "/api/2fa/confirm", `{"code":"`+totpAt(secret, time.Now().Unix()/30)+`"}`, "Cookie", cookie).Code
	}
	if code := enroll(first); code != 200 {
		t.Fatalf("enroll: %d", code)
	}
	stored := func() (s string) {
		m.store.View(func(d *Data) { s = d.userByID(u.ID).TOTPSecret })
		return s
	}
	before := stored()
	if code := enroll(second); code != 401 || stored() != before {
		t.Fatalf("an older sign-in replaced the authenticator: %d", code)
	}
}

func TestMailPasswordStaysWithItsServer(t *testing.T) {
	m := newTestManager(t)
	api := newAPI(t, m)
	unlockSession(m, api.cookie)
	put := func(host, user, password string) int {
		code, _ := api.send("PUT", "/api/notify", fmt.Sprintf(`{"offline_minutes":5,"mail_security":"starttls","mail_port":587,"mail_host":%q,"mail_user":%q,"mail_password":%q}`, host, user, password))
		return code
	}
	stored := func() (host, password string) {
		m.store.View(func(d *Data) { n := d.notify(); host, password = n.MailHost, n.MailPassword })
		return
	}
	if code := put("mail.example.com", "fleet", "s3cret"); code != 200 {
		t.Fatalf("save: %d", code)
	}
	if code := put("MAIL.example.com", "fleet", ""); code != 200 {
		t.Fatalf("same server: %d", code)
	}
	if code := put("evil.example.net", "fleet", ""); code != 400 {
		t.Fatalf("the password went to another server: %d", code)
	}
	if host, pw := stored(); host != "MAIL.example.com" || pw == "" {
		t.Fatalf("stored %q %q after a refusal", host, pw)
	}
	if code := put("relay.example.org", "", ""); code != 200 {
		t.Fatalf("a server without sign-in: %d", code)
	}
	if _, pw := stored(); pw != "" {
		t.Fatal("password kept for another server")
	}
	if code := put("mail.example.com", "fleet", "new"); code != 200 {
		t.Fatalf("new password: %d", code)
	}
}

func TestConnectorAddressChangeIsLogged(t *testing.T) {
	m := newTestManager(t)
	api := newAPI(t, m)
	if code, _ := api.send("POST", "/api/setup/address", `{"public_address":"elsewhere.example.com:7443"}`); code != 200 {
		t.Fatalf("save: %d", code)
	}
	if !m.hasEvent("", "Connector address set to elsewhere.example.com:7443") {
		t.Fatal("not in the activity log")
	}
}

// The browser must not keep an idle session alive by itself.
func TestWizardPollsAsBackgroundRefresh(t *testing.T) {
	raw, err := fs.ReadFile(webFS, "web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(raw)
	if !strings.Contains(js, "await api(\"GET\", `/api/instances/${W.id}`, undefined, true);") {
		t.Fatal("the add instance wizard polls as if a person did something")
	}
	if !strings.Contains(js, "closeDialog(); // also stops") {
		t.Fatal("an ended session leaves dialogs and their polling")
	}
}

func TestTrustedProxies(t *testing.T) {
	for _, bad := range []string{"proxy.local", "10.0.0.0/33"} {
		if _, err := New(Config{DataDir: t.TempDir(), TrustedProxies: bad}); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	list, err := parseProxies("test", "10.0.0.1, 172.16.0.0/12 fd00::1")
	if err != nil || len(list) != 3 {
		t.Fatalf("parse: %v %v", list, err)
	}
	for _, c := range []struct {
		remote, forwarded, want string
	}{
		{"10.0.0.1:1", "203.0.113.5", "203.0.113.5"},
		{"10.0.0.1:1", "1.2.3.4, 203.0.113.5", "203.0.113.5"}, // the first was made up
		{"10.0.0.1:1", "203.0.113.5, 172.16.3.3", "203.0.113.5"},
		{"[fd00::1]:1", "[2001:db8::7]:443", "2001:db8::7"},
		{"[::ffff:10.0.0.1]:1", "203.0.113.5:80", "203.0.113.5"},
		{"10.0.0.1:1", "203.0.113.5, rubbish", ""},
		{"10.0.0.1:1", "", ""},
		{"10.0.0.2:1", "203.0.113.5", ""}, // not a trusted proxy
	} {
		var header []string
		if c.forwarded != "" {
			header = []string{c.forwarded}
		}
		got := ""
		if a, ok := forwardedClient(list, c.remote, header); ok {
			got = a.String()
		}
		if got != c.want {
			t.Errorf("%s %q: %q, want %q", c.remote, c.forwarded, got, c.want)
		}
	}

	// tries returns the answer to a person after ten failures of another one.
	tries := func(proxies string) int {
		m, err := New(Config{DataDir: t.TempDir(), TrustedProxies: proxies})
		if err != nil {
			t.Fatal(err)
		}
		h := m.Handler()
		check := func(client string) int {
			return from(h, "10.0.0.1", "POST", "/api/invite/check", `{"token":"no"}`, "X-Forwarded-For", client).Code
		}
		for i := 0; i < maxAttempts; i++ {
			check("203.0.113.5")
		}
		return check("203.0.113.6")
	}
	if code := tries(""); code != 429 {
		t.Fatalf("X-Forwarded-For believed by default: %d", code)
	}
	if code := tries("10.0.0.1"); code != 404 {
		t.Fatalf("people behind a trusted proxy share one limit: %d", code)
	}
}

func TestDirectConnectionCannotLookAround(t *testing.T) {
	m := newTestManager(t)
	var reached atomic.Int32
	inside := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached.Add(1)
		http.Error(w, "TOP-SECRET", http.StatusInternalServerError)
	}))
	defer inside.Close()
	away := httptest.NewServer(http.RedirectHandler(inside.URL+"/admin", http.StatusFound))
	defer away.Close()

	group := &Group{ID: "g", Name: "Customers"}
	_ = m.store.Update(func(d *Data) error { d.Groups = append(d.Groups, group); return nil })
	api := newAPI(t, m)
	customer := addUser(t, m, "customer", "user", true)
	_ = m.store.Update(func(d *Data) error {
		d.userByID(customer.ID).Access = []Grant{{Group: "g", Level: "manage"}}
		return nil
	})
	theirs := apiClient{t, api.url, cookieOf(m, customer, stateFull)}
	add := func(c apiClient, name, url, token string) (int, string) {
		code, out := c.send("POST", "/api/instances", fmt.Sprintf(`{"name":%q,"mode":"direct","group":"g","url":%q,"token":%q}`, name, url, token))
		return code, fmt.Sprint(out["error"])
	}

	for _, url := range []string{inside.URL + "/status?x=", inside.URL + "/status#", "http://user:pw@" + strings.TrimPrefix(inside.URL, "http://")} {
		if code, why := add(theirs, "Probe", url, "t"); code != 400 || !strings.Contains(why, "without") {
			t.Fatalf("%s: %d %s", url, code, why)
		}
	}
	if code, why := add(theirs, "Probe", away.URL, "t"); code != 400 || reached.Load() != 0 {
		t.Fatalf("redirect followed: %d %s", code, why)
	}
	code, why := add(theirs, "Probe", inside.URL, "t")
	if code != 400 || strings.Contains(why, "TOP-SECRET") || strings.Contains(why, "500") || strings.Contains(why, inside.URL) {
		t.Fatalf("a group manager is told what is there: %d %s", code, why)
	}
	if code, why := add(api, "Probe", inside.URL, "t"); code != 400 || strings.Contains(why, "TOP-SECRET") || !strings.Contains(why, "500") {
		t.Fatalf("answer to an admin: %d %s", code, why)
	}
	if !m.hasEvent("", `Could not add "Probe" as a direct connection to `+inside.URL) {
		t.Fatal("the failed attempt is not in the activity log")
	}

	// A group manager still adds direct instances.
	fake := hatest.New(t)
	if code, why := add(theirs, "Shop", fake.URL, hatest.Token); code != 200 {
		t.Fatalf("add direct: %d %s", code, why)
	}
	var id string
	m.store.View(func(d *Data) { id = d.Instances[0].ID })
	waitFor(t, "online", func() bool { return m.testView(id).Online })

	// Replacing the token does not pass on what the server says either.
	_ = m.store.Update(func(d *Data) error { d.instance(id).URL = inside.URL; return nil })
	for _, c := range []apiClient{theirs, api} {
		code, out := c.send("PUT", "/api/instances/"+id+"/token", `{"token":"t"}`)
		if code != 400 || strings.Contains(fmt.Sprint(out["error"]), "TOP-SECRET") {
			t.Fatalf("token replace: %d %v", code, out)
		}
	}
}

// A name can point to Home Assistant when it is added and elsewhere later.
// What the server there says must not reach the people who see the instance.
func TestDirectInstanceDoesNotShowWhatTheServerSays(t *testing.T) {
	m := newTestManager(t)
	fake := hatest.NewFake()
	var moved atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if moved.Load() {
			http.Error(w, "TOP-SECRET", http.StatusInternalServerError)
			return
		}
		fake.ServeHTTP(w, r)
	}))
	defer srv.Close()
	api := newAPI(t, m)
	id := addDirect(t, m, api, "Kantoor", srv.URL)
	moved.Store(true)

	m.refresh(id)
	if why := m.testView(id).LastError; !strings.Contains(why, "500") || strings.Contains(why, "TOP-SECRET") {
		t.Fatalf("last error: %q", why)
	}
	code, out := api.send("POST", "/api/instances/"+id+"/refresh", "")
	if note, _ := out["check_note"].(string); code != 200 || !strings.Contains(note, "500") || strings.Contains(fmt.Sprint(out), "TOP-SECRET") {
		t.Fatalf("check now: %d %v", code, out)
	}
	code, out = api.send("POST", "/api/instances/"+id+"/skip", `{"entity_ids":["update.zigbee2mqtt_update"]}`)
	if code != 400 || strings.Contains(fmt.Sprint(out), "TOP-SECRET") {
		t.Fatalf("skip: %d %v", code, out)
	}
}

// The address of a direct instance can be changed, such as when it redirects,
// which HassFleet followed before.
func TestDirectAddressCanBeChanged(t *testing.T) {
	m := newTestManager(t)
	fake := hatest.New(t)
	api := newAPI(t, m)
	id := addDirect(t, m, api, "Kantoor", fake.URL)
	away := httptest.NewServer(http.RedirectHandler(fake.URL, http.StatusMovedPermanently))
	defer away.Close()
	_ = m.store.Update(func(d *Data) error { d.instance(id).URL = away.URL; return nil })
	m.refresh(id)
	if why := m.testView(id).LastError; !strings.Contains(why, "redirects") {
		t.Fatalf("last error: %q", why)
	}

	var sent atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent.Add(1)
		fake.Config.Handler.ServeHTTP(w, r)
	}))
	defer other.Close()
	put := func(c apiClient, url, token string) int {
		code, _ := c.send("PUT", "/api/instances/"+id+"/token", fmt.Sprintf(`{"url":%q,"token":%q}`, url, token))
		return code
	}
	address := func() (s string) {
		m.store.View(func(d *Data) { s = d.instance(id).URL })
		return s
	}
	// The stored token never goes to a new address.
	if code := put(api, other.URL, ""); code != 400 || sent.Load() != 0 {
		t.Fatalf("without a token: %d, %d requests", code, sent.Load())
	}
	// Managing this one instance is not enough to choose addresses.
	one := addUser(t, m, "one", "user", true)
	_ = m.store.Update(func(d *Data) error {
		d.userByID(one.ID).Access = []Grant{{Instance: id, Level: "manage"}}
		return nil
	})
	if code := put(apiClient{t, api.url, cookieOf(m, one, stateFull)}, other.URL, hatest.Token); code != 403 || sent.Load() != 0 {
		t.Fatalf("manager of one instance: %d, %d requests", code, sent.Load())
	}
	if code := put(api, other.URL, "wrong"); code != 400 || address() != away.URL {
		t.Fatalf("a token that does not work: %d, address %s", code, address())
	}
	if code := put(api, other.URL+"/", hatest.Token); code != 200 || address() != other.URL {
		t.Fatalf("new address: %d, %s", code, address())
	}
	if v := m.testView(id); !v.Online || v.LastError != "" {
		t.Fatalf("not online at the new address: %q", v.LastError)
	}
	if !m.hasEvent("Kantoor", "Address changed to "+other.URL) {
		t.Fatal("not in the activity log")
	}
}

// Instance pages can set the plain cookie for the whole domain, so over HTTPS
// it does not sign anyone in.
func TestPlainCookieIsIgnoredOverHTTPS(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	token := testSession(m, addUser(t, m, "admin", "admin", true).ID, stateFull, "192.0.2.1")
	for _, x := range []struct {
		cookie, proto string
		want          int
	}{
		{cookiePlain, "http", 200},
		{cookiePlain, "https", 401},
		{cookieSecure, "https", 200},
	} {
		w := from(h, "192.0.2.1", "GET", "/api/instances", "", "Cookie", x.cookie+"="+token, "X-Forwarded-Proto", x.proto)
		if w.Code != x.want {
			t.Errorf("%s over %s: %d, want %d", x.cookie, x.proto, w.Code, x.want)
		}
	}
}

// A form on an instance's page can post to the dashboard, but cannot send the
// request header.
func TestLogoutNeedsTheRequestHeader(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	token := testSession(m, addUser(t, m, "admin", "admin", true).ID, stateFull, "192.0.2.1")
	for _, cookie := range []string{cookiePlain + "=" + token, ""} {
		r := httptest.NewRequest("POST", "/api/logout", nil)
		r.Header.Set("Cookie", cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 || len(w.Result().Cookies()) != 0 || m.sessions.get(token, false) == nil {
			t.Fatalf("logout without the header (cookie %q): %d %v", cookie, w.Code, w.Result().Cookies())
		}
	}
}

// The backup dialog reads the first instance of its list, which is empty when
// no instance can make backups. There is no JavaScript test runner, so this
// looks at the source.
func TestBackupDialogWithNoInstances(t *testing.T) {
	js, err := fs.ReadFile(webFS, "web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(js), "function backupDialog(list) {\n  if (!list.length) return toast(") {
		t.Fatal("backupDialog does not stop on an empty list")
	}
}
