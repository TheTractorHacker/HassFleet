package manager

import (
	"crypto/tls"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/yamux"

	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// rawHello signs a connector in from a local address, with the code of its key
// or with a token, and returns the token it is to use. It stays connected.
func rawHello(t *testing.T, m *Manager, keyText, token, from string) string {
	t.Helper()
	key, err := enroll.Decode(keyText)
	if err != nil {
		t.Fatal(err)
	}
	dialer := &net.Dialer{LocalAddr: &net.TCPAddr{IP: net.ParseIP(from)}}
	conn, err := tls.DialWithDialer(dialer, "tcp", key.Address, enroll.PinnedTLS(key.Fingerprint))
	if err != nil {
		t.Fatal(err)
	}
	sess, err := yamux.Client(conn, yamux.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sess.Close() })
	auth, err := sess.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer auth.Close()
	hello := proto.Hello{Protocol: proto.ProtocolVersion, InstanceID: key.InstanceID, Token: token, Mode: "app", Version: "test"}
	if token == "" {
		hello.Code = key.Code
	}
	if err := proto.Write(auth, hello); err != nil {
		t.Fatal(err)
	}
	var wel proto.Welcome
	if err := proto.Read(auth, &wel); err != nil || !wel.OK {
		t.Fatal(wel, err)
	}
	return wel.Token
}

// signIn goes through password and code, and returns the session cookie and
// the status of the step that failed.
func signIn(h *Manager, addr, user string) (string, int) {
	handler := h.Handler()
	w := from(handler, addr, "POST", "/api/login", `{"username":"`+user+`","password":"`+testPassword+`"}`)
	if w.Code != 200 {
		return "", w.Code
	}
	cookie := strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	w = from(handler, addr, "POST", "/api/login/mfa", `{"code":"`+nowCode()+`"}`, "Cookie", cookie)
	if w.Code != 200 {
		return "", w.Code
	}
	return strings.Split(w.Header().Get("Set-Cookie"), ";")[0], 200
}

// sureCookie is the cookie of a session that has just confirmed it is them.
func sureCookie(m *Manager, u *User) []string {
	cookie := cookieOf(m, u, stateFull)
	unlockSession(m, cookie)
	return []string{"Cookie", cookie}
}

func TestStrangersGuessingDoNotBlockTheOwner(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	addUser(t, m, "sam", "admin", true)
	for _, addr := range []string{"198.51.100.1", "198.51.100.2", "198.51.100.3"} {
		for range maxAttempts {
			login(h, addr, "sam", "wrong-password")
		}
	}
	if _, code := signIn(m, "203.0.113.5", "sam"); code != 200 {
		t.Fatalf("the right password and code were turned away: %d", code)
	}
}

func TestUntrustedProxyIsReported(t *testing.T) {
	m := newTestManagerWith(t, Config{TrustedProxies: "10.0.0.5"})
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	tech := addUser(t, m, "tech", "user", true)
	state := func(u *User, addr string, headers ...string) string {
		var out struct {
			Proxy string `json:"untrusted_proxy"`
		}
		w := from(h, addr, "GET", "/api/state", "", append(as(m, u), headers...)...)
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return out.Proxy
	}
	// (Saying "https" would make the plain cookie of the test count no more.)
	for header, value := range map[string]string{"X-Forwarded-For": "192.0.2.9", "X-Forwarded-Proto": "http"} {
		if got := state(boss, "172.18.0.2", header, value); got != "172.18.0.2" {
			t.Errorf("%s from an unknown proxy: %q", header, got)
		}
	}
	for name, got := range map[string]string{
		"no headers":    state(boss, "172.18.0.2"),
		"trusted proxy": state(boss, "10.0.0.5", "X-Forwarded-For", "192.0.2.9"),
		"not an admin":  state(tech, "172.18.0.2", "X-Forwarded-For", "192.0.2.9"),
	} {
		if got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestRequireHTTPS(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	sure := sureCookie(m, boss)
	// Off until someone switches it on.
	if w := from(h, "192.0.2.1", "GET", "/api/instances", "", sure...); w.Code != 200 {
		t.Fatalf("plain HTTP: %d %s", w.Code, w.Body)
	}
	if w := from(h, "192.0.2.1", "PUT", "/api/settings/https", `{"require":true}`, sure...); w.Code != 400 {
		t.Fatalf("switched on over plain HTTP: %d %s", w.Code, w.Body)
	}
	// Over HTTPS only the __Host- cookie counts.
	token := testSession(m, boss.ID, stateFull, "192.0.2.1")
	_, plainToken, _ := strings.Cut(sure[1], "=")
	proxied := []string{"Cookie", cookieSecure + "=" + token, "X-Forwarded-Proto", "https"}
	if w := from(h, "192.0.2.1", "PUT", "/api/settings/https", `{"require":true}`, proxied...); w.Code != 403 || !strings.Contains(w.Body.String(), `"confirm":true`) {
		t.Fatalf("without confirming: %d %s", w.Code, w.Body)
	}
	unlockSession(m, cookieSecure+"="+token)
	if w := from(h, "192.0.2.1", "PUT", "/api/settings/https", `{"require":true}`, proxied...); w.Code != 200 {
		t.Fatalf("switch on: %d %s", w.Code, w.Body)
	}
	plain := []string{"Cookie", cookiePlain + "=" + plainToken}
	for _, path := range []string{"/api/instances", "/api/login"} {
		method := "GET"
		if path == "/api/login" {
			method = "POST"
		}
		if w := from(h, "192.0.2.1", method, path, "{}", plain...); w.Code != 403 || !strings.Contains(w.Body.String(), `"https_required":true`) {
			t.Errorf("%s over plain HTTP: %d %s", path, w.Code, w.Body)
		}
	}
	if w := from(h, "192.0.2.1", "GET", "/api/state", "", plain...); w.Code != 200 || !strings.Contains(w.Body.String(), `"https_required":true`) || strings.Contains(w.Body.String(), "boss") {
		t.Errorf("state: %d %s", w.Code, w.Body)
	}
	if w := from(h, "192.0.2.1", "GET", "/api/instances", "", proxied...); w.Code != 200 {
		t.Errorf("behind the proxy: %d %s", w.Code, w.Body)
	}
	if w := from(h, "127.0.0.1", "GET", "http://localhost:8080/api/instances", "", plain...); w.Code != 200 {
		t.Errorf("at localhost: %d %s", w.Code, w.Body)
	}
	// The server's own setting wins, to get back in.
	m.cfg.RequireHTTPS = "false"
	if w := from(h, "192.0.2.1", "GET", "/api/instances", "", plain...); w.Code != 200 {
		t.Errorf("switched off on the server: %d %s", w.Code, w.Body)
	}
	if w := from(h, "192.0.2.1", "PUT", "/api/settings/https", `{"require":false}`, proxied...); w.Code != 400 {
		t.Errorf("changed although the server decides: %d %s", w.Code, w.Body)
	}
}

func TestRiskyChangesNeedConfirming(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	admin := addUser(t, m, "second", "admin", true)
	tech := addUser(t, m, "tech", "user", true)
	group := addGroup(m, "Jansen")
	_ = m.store.Update(func(d *Data) error {
		d.SetupDone, d.PublicAddress = true, "fleet.example.com:7443"
		d.notify()
		return nil
	})
	cases := []struct{ what, method, path, body string }{
		{"invite with manage", "POST", "/api/invites", `{"role":"user","access":[{"group":"` + group + `","level":"manage"}]}`},
		{"demote an admin", "PATCH", "/api/users/" + admin.ID, `{"role":"user"}`},
		{"rights of a user", "PATCH", "/api/users/" + tech.ID, `{"role":"user","access":[{"group":"` + group + `","level":"manage"}]}`},
		{"remove a user", "DELETE", "/api/users/" + tech.ID, ``},
		{"sign-in group of a customer", "PATCH", "/api/groups/" + group, `{"sso_group":"jansen"}`},
		{"alert addresses", "PATCH", "/api/groups/" + group, `{"alert_emails":["eve@example.com"]}`},
		{"connector address", "PUT", "/api/settings", `{"public_address":"evil.example.net:7443","poll_seconds":60,"backup_days":3}`},
		{"connector address at setup", "POST", "/api/setup/address", `{"public_address":"other.example.net:7443"}`},
		{"open domain", "PUT", "/api/settings/open", `{"domain":"example-homes.net"}`},
		{"notification target", "PUT", "/api/notify", `{"offline_minutes":5,"mail_port":587,"mail_security":"starttls","mail_host":"mail.example.net","kinds":{"security":true}}`},
		{"remove a customer", "DELETE", "/api/groups/" + group, ``},
	}
	data := func() (s string) {
		m.store.View(func(d *Data) {
			// Signing in and confirming are recorded on the accounts.
			raw, _ := json.Marshal([]any{d.Groups, d.Invites, d.PublicAddress, d.OpenDomain, d.Notify})
			s = string(raw)
			for _, u := range d.Users {
				s += u.Username + u.Role + fmt.Sprint(u.Access)
			}
		})
		return s
	}
	before := data()
	cookie := cookieOf(m, boss, stateFull)
	for _, c := range cases {
		if w := from(h, "192.0.2.1", c.method, c.path, c.body, "Cookie", cookie); w.Code != 403 || !strings.Contains(w.Body.String(), `"confirm":true`) {
			t.Errorf("%s: %d %s", c.what, w.Code, w.Body)
		}
	}
	if data() != before {
		t.Fatal("something changed without confirming")
	}
	// A confirmation from a while ago counts no more, and asking for one
	// with nothing to check does not start a new one.
	_, token, _ := strings.Cut(cookie, "=")
	m.sessions.with(token, func(s *session) { s.unlocked = time.Now().Add(-unlockLife) })
	if w := from(h, "192.0.2.1", "POST", "/api/security/confirm", `{}`, "Cookie", cookie); w.Code != 403 {
		t.Errorf("confirmed with nothing: %d %s", w.Code, w.Body)
	}
	if w := from(h, "192.0.2.1", "DELETE", "/api/users/"+tech.ID, "", "Cookie", cookie); w.Code != 403 {
		t.Errorf("an old confirmation counts: %d %s", w.Code, w.Body)
	}
	// With password and code sent along.
	if w := from(h, "192.0.2.1", "PATCH", "/api/groups/"+group, `{"sso_group":"jansen","password":"`+testPassword+`","code":"`+nowCode()+`"}`, "Cookie", cookie); w.Code != 200 {
		t.Errorf("with password and code: %d %s", w.Code, w.Body)
	}
	unlockSession(m, cookie)
	for _, c := range cases {
		if w := from(h, "192.0.2.1", c.method, c.path, c.body, "Cookie", cookie); w.Code != 200 {
			t.Errorf("%s, confirmed: %d %s", c.what, w.Code, w.Body)
		}
	}
}

func TestSigningOutAndDisabling(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	tech := addUser(t, m, "tech", "user", true)
	ok := func(cookie string) bool {
		return from(h, "192.0.2.1", "GET", "/api/instances", "", "Cookie", cookie).Code == 200
	}

	// Everywhere, by oneself.
	a, b := cookieOf(m, tech, stateFull), cookieOf(m, tech, stateFull)
	if w := from(h, "192.0.2.1", "POST", "/api/security/logout-all", "", "Cookie", a); w.Code != 200 || ok(a) || ok(b) {
		t.Fatalf("sign out everywhere: %d %s", w.Code, w.Body)
	}

	// By an admin.
	a = cookieOf(m, tech, stateFull)
	bossCookie := cookieOf(m, boss, stateFull)
	if w := from(h, "192.0.2.1", "POST", "/api/users/"+tech.ID+"/logout", "", "Cookie", a); w.Code != 403 {
		t.Fatalf("by a user: %d", w.Code)
	}
	if w := from(h, "192.0.2.1", "POST", "/api/users/"+tech.ID+"/logout", "", "Cookie", bossCookie); w.Code != 200 || ok(a) {
		t.Fatalf("end their sessions: %d %s", w.Code, w.Body)
	}

	// A reset link ends the sessions when it is made, not when it is used.
	a = cookieOf(m, tech, stateFull)
	if w := from(h, "192.0.2.1", "POST", "/api/users/"+tech.ID+"/reset", stepUpBody(nowCode()), "Cookie", bossCookie); w.Code != 200 || ok(a) {
		t.Fatalf("reset link: %d %s", w.Code, w.Body)
	}

	// Disabling.
	path := "/api/users/" + tech.ID + "/disabled"
	a = cookieOf(m, tech, stateFull)
	if w := from(h, "192.0.2.1", "PUT", path, `{"disabled":true}`, "Cookie", bossCookie); w.Code != 403 || !ok(a) {
		t.Fatalf("without confirming: %d %s", w.Code, w.Body)
	}
	if w := from(h, "192.0.2.1", "PUT", "/api/users/"+boss.ID+"/disabled", `{"disabled":true}`, sureCookie(m, boss)...); w.Code != 400 {
		t.Fatalf("oneself: %d %s", w.Code, w.Body)
	}
	if w := from(h, "192.0.2.1", "PUT", path, `{"disabled":true}`, sureCookie(m, boss)...); w.Code != 200 || ok(a) {
		t.Fatalf("disable: %d %s", w.Code, w.Body)
	}
	if code := login(h, "192.0.2.2", "tech", testPassword); code != 401 {
		t.Fatalf("a disabled account signs in: %d", code)
	}
	if _, made := m.newSession(tech.ID, stateFull, "192.0.2.2", func(*User) bool { return true }); made {
		t.Fatal("a session for a disabled account")
	}
	m.store.View(func(d *Data) {
		if len(d.Invites) != 0 {
			t.Error("the reset link is still there")
		}
		// An older HassFleet checks the hash as it is: it must not match.
		if u := d.userByID(tech.ID); !strings.HasPrefix(u.PasswordHash, offMark) {
			t.Error("an older version would accept the password")
		}
	})
	if w := from(h, "192.0.2.1", "POST", "/api/users/"+tech.ID+"/reset", "{}", sureCookie(m, boss)...); w.Code != 400 {
		t.Errorf("reset link for a disabled account: %d %s", w.Code, w.Body)
	}
	if body := from(h, "192.0.2.1", "GET", "/api/users", "", "Cookie", bossCookie).Body.String(); !strings.Contains(body, `"disabled":true`) {
		t.Errorf("list: %s", body)
	}
	if w := from(h, "192.0.2.1", "PUT", path, `{"disabled":false}`, sureCookie(m, boss)...); w.Code != 200 {
		t.Fatalf("enable: %d %s", w.Code, w.Body)
	}
	if _, code := signIn(m, "192.0.2.3", "tech"); code != 200 {
		t.Fatalf("enabled again: %d", code)
	}
	for _, text := range []string{"Signed out everywhere", "Sessions of \"tech\" ended", "User \"tech\" disabled", "User \"tech\" enabled"} {
		if m.countEvents(func(e Event) bool { return e.Text == text }) != 1 {
			t.Errorf("not recorded: %s", text)
		}
	}
}

func TestInviteLinkDoesNotTellManyUsernames(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	for i := range 10 {
		addUser(t, m, fmt.Sprintf("name%d", i), "user", true)
	}
	var out struct{ Token string }
	_ = json.Unmarshal(from(h, "192.0.2.1", "POST", "/api/invites", `{"role":"user"}`, as(m, boss)...).Body.Bytes(), &out)
	try := func(i int) int {
		return from(h, fmt.Sprintf("198.51.100.%d", i+1), "POST", "/api/invite/accept", `{"token":"`+out.Token+`","username":"name`+fmt.Sprint(i)+`","password":"`+testPassword+`"}`).Code
	}
	for i := range maxTakenNames {
		if code := try(i); code != 400 {
			t.Fatalf("try %d: %d", i, code)
		}
	}
	if code := try(maxTakenNames); code != 404 {
		t.Fatalf("the link still answers after %d taken names: %d", maxTakenNames, code)
	}
}

func securityCSV(t *testing.T, m *Manager, admin *User) []string {
	t.Helper()
	w := from(m.Handler(), "192.0.2.1", "GET", "/api/security-log", "", as(m, admin)...)
	if w.Code != 200 {
		t.Fatalf("security log: %d %s", w.Code, w.Body)
	}
	rows, err := csv.NewReader(w.Body).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, row := range rows[1:] {
		out = append(out, row[5])
	}
	return out
}

func TestSecurityLogKeepsWhatIsPushedOut(t *testing.T) {
	was := securityLogMax
	securityLogMax = 64 << 10
	t.Cleanup(func() { securityLogMax = was })
	m := newTestManager(t)
	boss := addUser(t, m, "boss", "admin", true)
	tech := addUser(t, m, "tech", "user", true)
	record := func(text string) {
		m.addEvent(Event{Level: "info", Text: text, User: "boss", UserID: boss.ID, Kind: kindSecurity})
	}
	record("the one to hide")
	for i := range keepAudit + 10 {
		record(fmt.Sprintf("noise %d", i))
	}
	if m.countEvents(func(e Event) bool { return e.Text == "the one to hide" }) != 0 {
		t.Fatal("the Activity log was expected to drop it")
	}
	list := securityCSV(t, m, boss)
	if len(list) != keepAudit+11 || list[0] != "the one to hide" {
		t.Fatalf("security log: %d lines, first %q", len(list), list[0])
	}
	if files := m.fullSecurityLogs(); len(files) == 0 {
		t.Error("no new file was started")
	}
	if w := from(m.Handler(), "192.0.2.1", "GET", "/api/security-log", "", as(m, tech)...); w.Code != 403 {
		t.Errorf("for a user: %d", w.Code)
	}
}

func TestChangesByOnePersonAreLimited(t *testing.T) {
	was := changeBurst
	changeBurst = 3
	t.Cleanup(func() { changeBurst = was })
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	other := addUser(t, m, "other", "admin", true)
	add := func(u *User, i int) int {
		return from(h, "192.0.2.1", "POST", "/api/groups", fmt.Sprintf(`{"name":"g%d"}`, i), as(m, u)...).Code
	}
	for i := range 3 {
		if code := add(boss, i); code != 200 {
			t.Fatalf("change %d: %d", i, code)
		}
	}
	if code := add(boss, 3); code != 429 {
		t.Fatalf("no limit: %d", code)
	}
	if code := add(other, 4); code != 200 {
		t.Fatalf("someone else: %d", code)
	}
}

func TestOneCustomersManyHomesDoNotCutAnothersLog(t *testing.T) {
	var list []Event
	add := func(customer, home string, i int) {
		list = trimEvents(append(list, Event{Customer: customer, InstID: home, Instance: home, Text: fmt.Sprintf("line %d", i)}))
	}
	for i := range 60 {
		add("a", "a-home", i)
	}
	for i := range 6 {
		for h := range 100 {
			add("b", fmt.Sprintf("b-home-%d", h), i)
		}
	}
	got := 0
	for _, e := range list {
		if e.Customer == "a" {
			got++
		}
	}
	if len(list) != keepSystem || got != 60 {
		t.Fatalf("%d lines, %d of customer a", len(list), got)
	}
}

func TestRevokeConnectionKey(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	id, _ := addInstance(t, m, "Thuis")
	_ = m.store.Update(func(d *Data) error {
		in := d.instance(id)
		in.TokenHash, in.Enrolled = hashToken("a-token"), true
		return nil
	})
	path := "/api/instances/" + id + "/revoke"
	if w := from(h, "192.0.2.1", "POST", path, "", as(m, boss)...); w.Code != 403 {
		t.Fatalf("without confirming: %d %s", w.Code, w.Body)
	}
	if w := from(h, "192.0.2.1", "POST", path, "", sureCookie(m, boss)...); w.Code != 200 {
		t.Fatalf("revoke: %d %s", w.Code, w.Body)
	}
	m.store.View(func(d *Data) {
		if in := d.instance(id); in.TokenHash != "" || in.CodeHash != "" {
			t.Error("the key still works")
		}
	})
	if body := from(h, "192.0.2.1", "GET", "/api/instances/"+id, "", as(m, boss)...).Body.String(); !strings.Contains(body, `"revoked":true`) {
		t.Errorf("%s", body)
	}
}

func TestSecondAddressWithOneTokenIsNoted(t *testing.T) {
	m := newTestManager(t)
	_, keyText := addInstance(t, m, "Thuis")
	first := rawHello(t, m, keyText, "", "127.0.0.1")
	rawHello(t, m, keyText, first, "127.0.0.2")
	waitFor(t, "the warning", func() bool {
		return m.hasEvent("Thuis", "Its connection token was used from a second address")
	})
}

func TestNewRecoveryCodesAreSlowAndOldOnesWork(t *testing.T) {
	codes, hashes := newRecoveryCodes()
	for _, have := range hashes {
		if !strings.HasPrefix(have, recoveryPrefix) {
			t.Fatalf("stored as %q", have)
		}
	}
	old := hashRecovery("abcd-efgh")
	u := &User{RecoveryHashes: append(slices.Clone(hashes), old)}
	for _, code := range []string{strings.ToUpper(codes[3]), "abcd-efgh"} {
		stored := findRecovery(u.RecoveryHashes, code)
		if !spendRecovery(u, stored) || spendRecovery(u, stored) || findRecovery(u.RecoveryHashes, code) != "" {
			t.Errorf("%s: not accepted once", code)
		}
	}
	if len(u.RecoveryHashes) != 9 || findRecovery(u.RecoveryHashes, "wrong-code") != "" {
		t.Errorf("left: %d", len(u.RecoveryHashes))
	}
}

func TestSecretKeyFile(t *testing.T) {
	dir, elsewhere := t.TempDir(), t.TempDir()
	keyFile := filepath.Join(elsewhere, "key")
	if _, err := openStoreKey(dir, keyFile); err == nil {
		t.Fatal("started without the named key")
	}
	raw := []byte("0123456789abcdef0123456789abcdef")
	if err := os.WriteFile(keyFile, []byte(hex.EncodeToString(raw)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := openStoreKey(dir, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Update(func(d *Data) error {
		d.Instances = []*Instance{{ID: "i", EncToken: s.seal("a-token")}}
		return nil
	})
	if _, err := os.Stat(filepath.Join(dir, fileKey)); !os.IsNotExist(err) {
		t.Errorf("a key in the data folder: %v", err)
	}
	if _, err := openStoreKey(dir, keyFile); err != nil {
		t.Fatalf("again: %v", err)
	}
	if err := os.WriteFile(keyFile, []byte(strings.Repeat("x", 32)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := openStoreKey(dir, keyFile); err == nil {
		t.Fatal("started with another key")
	}
}

func TestKnownAddressesSurviveARestart(t *testing.T) {
	m := newTestManager(t)
	boss := addUser(t, m, "boss", "admin", true)
	sam := addUser(t, m, "sam", "admin", true)
	if _, code := signIn(m, "203.0.113.5", "sam"); code != 200 {
		t.Fatalf("sign-in: %d", code)
	}
	again, err := New(m.cfg)
	if err != nil {
		t.Fatal(err)
	}
	h := again.Handler()
	// Guesses from many addresses, until the account takes no more.
	for i := range 40 {
		for range maxAttemptsBoth {
			login(h, fmt.Sprintf("198.51.100.%d", i+1), "sam", "wrong-password")
		}
	}
	if code := login(h, "203.0.113.9", "sam", testPassword); code != 429 {
		t.Fatalf("a new address: %d", code)
	}
	if code := login(h, "203.0.113.5", "sam", testPassword); code != 200 {
		t.Fatalf("the address signed in from before: %d", code)
	}
	// Disabling forgets them.
	if w := from(h, "192.0.2.1", "PUT", "/api/users/"+sam.ID+"/disabled", `{"disabled":true}`, sureCookie(again, boss)...); w.Code != 200 {
		t.Fatalf("disable: %d %s", w.Code, w.Body)
	}
	again.store.View(func(d *Data) {
		if got := d.userByID(sam.ID).KnownSources; len(got) != 0 {
			t.Errorf("still known: %q", got)
		}
	})
}

func TestKeepingFewerCopiesForAllNeedsConfirming(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	home := addHome(m, "House", "app", addGroup(m, "Jansen"))
	now := time.Now()
	m.mu.Lock()
	for i, id := range []string{"c", "b", "a"} {
		at := now.Add(-time.Duration(i) * 48 * time.Hour)
		m.copies[home] = append(m.copies[home], Copy{ID: id, Date: at, CopiedAt: at})
	}
	m.mu.Unlock()
	cookie := cookieOf(m, boss, stateFull)
	put := func(keep int) *httptest.ResponseRecorder {
		return from(h, "192.0.2.1", "PUT", "/api/settings",
			fmt.Sprintf(`{"public_address":"hf.example.com:7443","poll_seconds":60,"backup_days":3,"keep_copies":%d}`, keep), "Cookie", cookie)
	}
	for _, keep := range []int{3, 4} {
		if w := put(keep); w.Code != 200 {
			t.Fatalf("keep %d: %d %s", keep, w.Code, w.Body)
		}
	}
	if w := put(1); w.Code != 403 || !strings.Contains(w.Body.String(), `"confirm":true`) {
		t.Fatalf("fewer without confirming: %d %s", w.Code, w.Body)
	}
	if n := len(m.copiesOf(home)); n != 3 || m.keepCopies() != 4 {
		t.Fatalf("%d copies, keeping %d", n, m.keepCopies())
	}
	unlockSession(m, cookie)
	if w := put(1); w.Code != 200 || len(m.copiesOf(home)) != 1 {
		t.Fatalf("confirmed: %d %s, %d copies", w.Code, w.Body, len(m.copiesOf(home)))
	}
}
