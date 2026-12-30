package manager

// Single sign-on against a provider of the tests' own: what gets in, as what,
// and what does not.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type ssoFixture struct {
	m    *Manager
	h    http.Handler
	idp  *fakeIDP
	a, b string // customers: a views, b updates
	boss *User  // a local admin
}

func newSSO(t *testing.T) *ssoFixture {
	t.Helper()
	m := newTestManager(t)
	f := &ssoFixture{m: m, h: m.Handler(), idp: newFakeIDP(t)}
	f.a, f.b = addGroup(m, "Customer A"), addGroup(m, "Customer B")
	f.boss = addUser(t, m, "boss", "admin", true)
	_ = m.store.Update(func(d *Data) error {
		d.group(f.a).SSOGroup = "cust-a"
		d.group(f.b).SSOGroup, d.group(f.b).SSOLevel = "cust-b", "update"
		d.SSO = &SSOSettings{Enabled: true, Label: "Authentik", AdminGroup: "it-admins", Issuer: f.idp.issuer(),
			ClientID: fakeClient, EncSecret: m.store.seal(fakeSecret), BaseURL: fakeBase}
		return nil
	})
	return f
}

// go_ takes a browser to the provider and back, and returns the answer to the
// way back.
func (f *ssoFixture) goThrough(t *testing.T, b *webBrowser, purpose string, claims map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	w := b.do("GET", "/api/sso/start?purpose="+purpose, "")
	if w.Code != 302 {
		t.Fatalf("start: %d %s", w.Code, w.Body)
	}
	to := w.Header().Get("Location")
	if strings.HasPrefix(to, "/") {
		return w // refused before leaving
	}
	return b.do("GET", f.idp.authorize(t, to, claims), "")
}

// signIn signs claims in with a new browser and returns it with where it was
// sent: "/" or "/?sso_error=…".
func (f *ssoFixture) signIn(t *testing.T, claims map[string]any) (*webBrowser, string) {
	t.Helper()
	b := newWebBrowser(f.h)
	return b, f.goThrough(t, b, "login", claims).Header().Get("Location")
}

type stateAnswer struct {
	LoggedIn bool `json:"logged_in"`
	User     struct {
		Username string `json:"username"`
		Role     string `json:"role"`
		Level    string `json:"level"`
		Customer struct {
			ID string `json:"id"`
		} `json:"customer"`
	} `json:"user"`
}

func stateOf(b *webBrowser) (s stateAnswer) {
	_ = json.Unmarshal(b.do("GET", "/api/state", "").Body.Bytes(), &s)
	return s
}

func (f *ssoFixture) account(name string) (u User, ok bool) {
	f.m.store.View(func(d *Data) {
		if x := d.userByName(name); x != nil {
			u, ok = *x, true
		}
	})
	return u, ok
}

func (f *ssoFixture) users() (n int) {
	f.m.store.View(func(d *Data) { n = len(d.Users) })
	return n
}

// local signs a password account in, as apiLoginMFA does.
func (f *ssoFixture) local(u *User) *webBrowser {
	b := newWebBrowser(f.h)
	b.cookies[cookiePlain] = testSession(f.m, u.ID, stateFull, "192.0.2.7")
	return b
}

// ask gives u's password and a code in b, as connecting asks for.
func (f *ssoFixture) ask(t *testing.T, b *webBrowser, u *User) {
	t.Helper()
	f.fresh(u)
	if w := b.do("POST", "/api/sso/link", stepUpBody(nowCode())); w.Code != 200 {
		t.Fatalf("password and code: %d %s", w.Code, w.Body)
	}
}

// fresh lets u use a code again.
func (f *ssoFixture) fresh(u *User) {
	_ = f.m.store.Update(func(d *Data) error { d.userByID(u.ID).TOTPLastStep = 0; return nil })
}

func TestSSOMakesAccountsFromGroups(t *testing.T) {
	f := newSSO(t)
	for _, tc := range []struct {
		name, to, role, customer, level string
		groups                          []string
	}{
		{"ada", "/", "admin", "", "", []string{"it-admins"}},
		{"anna", "/", "customer", f.a, "view", []string{"cust-a", "staff"}},
		{"bert", "/", "customer", f.b, "update", []string{"cust-b"}},
		{"both", "/", "admin", "", "", []string{"cust-a", "cust-b", "it-admins"}},
		{"two", "/?sso_error=denied", "", "", "", []string{"cust-a", "cust-b"}},
		{"none", "/?sso_error=denied", "", "", "", []string{"other"}},
		{"nogroups", "/?sso_error=denied", "", "", "", nil},
		{"case", "/?sso_error=denied", "", "", "", []string{"IT-Admins", "Cust-A"}},
	} {
		b, to := f.signIn(t, person("sub-"+tc.name, tc.name, tc.groups...))
		if to != tc.to {
			t.Fatalf("%s: sent to %q, want %q", tc.name, to, tc.to)
		}
		u, ok := f.account(tc.name)
		s := stateOf(b)
		if tc.role == "" {
			if ok || s.LoggedIn || b.cookies[cookiePlain] != "" {
				t.Errorf("%s: an account or a session was made", tc.name)
			}
			continue
		}
		if !ok || u.Role != tc.role || !u.ManagedBySSO || u.PasswordHash != "" || u.SSOIssuer != f.idp.issuer() || u.SSOSubject != "sub-"+tc.name || u.LastLogin == nil {
			t.Errorf("%s: account %+v", tc.name, u)
		}
		if !s.LoggedIn || s.User.Role != tc.role || s.User.Customer.ID != tc.customer || s.User.Level != tc.level {
			t.Errorf("%s: state %+v", tc.name, s)
		}
		if tc.role == "admin" && len(u.Access) != 0 {
			t.Errorf("%s: an admin with grants %+v", tc.name, u.Access)
		}
	}

	// The provider renames her: it is the subject that says who she is.
	before := f.users()
	b, to := f.signIn(t, person("sub-anna", "anna.renamed", "cust-a"))
	if to != "/" || f.users() != before || stateOf(b).User.Username != "anna" {
		t.Fatalf("another account for the same subject: %q", to)
	}
	// A customer signing in that way is stopped where a customer is.
	if w := b.do("GET", "/api/users", ""); w.Code != 403 {
		t.Fatalf("customer lists users: %d", w.Code)
	}
}

func TestSSOTakesGroupsFromUserInfo(t *testing.T) {
	f := newSSO(t)
	claims := map[string]any{"sub": "s1", "userinfo": map[string]any{"preferred_username": "ina", "groups": []any{"cust-a"}}}
	b, to := f.signIn(t, claims)
	if to != "/" || stateOf(b).User.Username != "ina" || stateOf(b).User.Customer.ID != f.a {
		t.Fatalf("%q %+v", to, stateOf(b))
	}
	// A single group may come as a string, under a claim of another name.
	_ = f.m.store.Update(func(d *Data) error { d.SSO.GroupsClaim = "roles"; return nil })
	_, to = f.signIn(t, map[string]any{"sub": "s2", "preferred_username": "iris", "roles": "it-admins"})
	if u, _ := f.account("iris"); to != "/" || u.Role != "admin" {
		t.Fatalf("%q %+v", to, u)
	}
}

func TestSSOFollowsTheGroupsAtEverySignIn(t *testing.T) {
	f := newSSO(t)
	b, _ := f.signIn(t, person("s", "kim", "cust-a"))
	// Moved to the other customer.
	b2, to := f.signIn(t, person("s", "kim", "cust-b"))
	if s := stateOf(b2); to != "/" || s.User.Customer.ID != f.b || s.User.Level != "update" {
		t.Fatalf("not moved: %q %+v", to, s)
	}
	if s := stateOf(b); s.User.Customer.ID != f.b {
		t.Fatalf("an older session keeps the old rights: %+v", s)
	}
	// Promoted, then removed from every group.
	if _, to = f.signIn(t, person("s", "kim", "it-admins")); to != "/" {
		t.Fatal(to)
	}
	if u, _ := f.account("kim"); u.Role != "admin" || len(u.Access) != 0 {
		t.Fatalf("%+v", u)
	}
	b3, to := f.signIn(t, person("s", "kim"))
	if to != "/?sso_error=denied" || stateOf(b3).LoggedIn || stateOf(b).LoggedIn || stateOf(b2).LoggedIn {
		t.Fatalf("still in: %q", to)
	}
	if u, _ := f.account("kim"); u.Role != "user" || len(u.Access) != 0 {
		t.Fatalf("keeps rights: %+v", u)
	}
	// And back.
	if b4, to := f.signIn(t, person("s", "kim", "cust-a")); to != "/" || stateOf(b4).User.Customer.ID != f.a {
		t.Fatal(to)
	}
	// A customer who drops out of the group.
	if _, to = f.signIn(t, person("s", "kim", "gone")); to != "/?sso_error=denied" {
		t.Fatal(to)
	}
	if u, _ := f.account("kim"); u.Role != roleCustomer || len(u.Access) != 0 {
		t.Fatalf("keeps rights: %+v", u)
	}
	// Refused again and again, it is in the security log once.
	f.signIn(t, person("s", "kim"))
	if n := securityLines(f.m, "no longer in a group"); n != 1 {
		t.Errorf("%d refusals in the security log", n)
	}
}

func TestSSONeverDemotesTheLastAdmin(t *testing.T) {
	f := newSSO(t)
	f.signIn(t, person("s", "sso-admin", "it-admins"))
	f.signIn(t, person("s2", "sso-admin2", "it-admins"))
	// With an admin who has a password, the groups are followed.
	if _, to := f.signIn(t, person("s", "sso-admin")); to != "/?sso_error=denied" {
		t.Fatal(to)
	}
	// Without one, an admin of the provider stays: the other may long be gone
	// there, and then nobody would get in.
	f.signIn(t, person("s", "sso-admin", "it-admins"))
	_ = f.m.store.Update(func(d *Data) error {
		d.Users = slices.DeleteFunc(d.Users, func(u *User) bool { return u.Username == "boss" })
		return nil
	})
	for _, groups := range [][]string{nil, {"cust-a"}} {
		b, to := f.signIn(t, person("s2", "sso-admin2", groups...))
		if u, _ := f.account("sso-admin2"); to != "/" || u.Role != "admin" || stateOf(b).User.Role != "admin" {
			t.Fatalf("%v: the last admin was demoted: %q %+v", groups, to, u)
		}
	}
	if f.m.countEvents(func(e Event) bool { return strings.Contains(e.Text, "stays admin") }) != 2 {
		t.Error("not recorded")
	}
}

func TestSSONameCollisionAndLinking(t *testing.T) {
	f := newSSO(t)
	sam := addUser(t, f.m, "Sam", "user", true)
	claims := person("sub-sam", "sam", "it-admins")
	// A local account has the name: nothing is taken over.
	b, to := f.signIn(t, claims)
	if to != "/?sso_error=name_taken" || stateOf(b).LoggedIn || f.users() != 2 {
		t.Fatal(to)
	}

	mine := f.local(sam)
	f.ask(t, mine, sam)
	if w := f.goThrough(t, mine, "link", claims); w.Header().Get("Location") != "/" {
		t.Fatalf("link: %s", w.Header().Get("Location"))
	}
	u, _ := f.account("sam")
	if u.SSOSubject != "sub-sam" || u.ManagedBySSO || u.Role != "user" || u.PasswordHash == "" {
		t.Fatalf("linking changed the account: %+v", u)
	}
	var sec struct {
		SSO struct {
			Available, Linked bool
			HasPassword       bool `json:"has_password"`
			Label             string
		}
	}
	_ = json.Unmarshal(mine.do("GET", "/api/security", "").Body.Bytes(), &sec)
	if !sec.SSO.Available || !sec.SSO.Linked || !sec.SSO.HasPassword || sec.SSO.Label != "Authentik" {
		t.Fatalf("%+v", sec)
	}
	// Signing in that way gives the account its own rights, whatever the
	// groups say, and no second factor of HassFleet's is asked.
	b, to = f.signIn(t, claims)
	if s := stateOf(b); to != "/" || !s.LoggedIn || s.User.Username != "Sam" || s.User.Role != "user" {
		t.Fatalf("%q %+v", to, s)
	}

	// The same identity cannot be connected to a second account.
	eve := addUser(t, f.m, "eve", "user", true)
	hers := f.local(eve)
	f.ask(t, hers, eve)
	if w := f.goThrough(t, hers, "link", claims); w.Header().Get("Location") != "/?sso_error=linked_elsewhere" {
		t.Fatalf("%s", w.Header().Get("Location"))
	}
	if u, _ := f.account("eve"); u.SSOSubject != "" {
		t.Fatal("eve took it")
	}

	f.fresh(sam)
	if w := mine.do("DELETE", "/api/sso/link", stepUpBody(nowCode())); w.Code != 200 {
		t.Fatalf("unlink: %d %s", w.Code, w.Body)
	}
	if u, _ := f.account("sam"); u.SSOSubject != "" || u.SSOIssuer != "" {
		t.Fatalf("still connected: %+v", u)
	}
	// An account the provider made cannot be disconnected from it.
	ada, _ := f.signIn(t, person("sub-ada", "ada", "it-admins"))
	if w := ada.do("DELETE", "/api/sso/link", ""); w.Code != 400 {
		t.Fatalf("unlink of a managed account: %d", w.Code)
	}
	// Another subject with the name of an account the provider made.
	if _, to := f.signIn(t, person("sub-imposter", "ADA", "it-admins")); to != "/?sso_error=name_taken" {
		t.Fatal(to)
	}
}

func TestSSOLinkNeedsTheSessionItStartedIn(t *testing.T) {
	f := newSSO(t)
	sam := addUser(t, f.m, "sam", "user", true)
	// Not signed in.
	if w := f.goThrough(t, newWebBrowser(f.h), "link", nil); w.Header().Get("Location") != "/?sso_error=state" {
		t.Fatal(w.Header().Get("Location"))
	}
	// Sent here by a page of another address on the same site.
	b := f.local(sam)
	for _, site := range []string{"same-site", "cross-site"} {
		for _, purpose := range []string{"link", "confirm"} {
			if w := b.do("GET", "/api/sso/start?purpose="+purpose, "", "Sec-Fetch-Site", site); w.Header().Get("Location") != "/?sso_error=state" {
				t.Fatalf("%s %s: %s", site, purpose, w.Header().Get("Location"))
			}
		}
	}
	// Logged out on the way.
	f.ask(t, b, sam)
	w := b.do("GET", "/api/sso/start?purpose=link", "")
	back := f.idp.authorize(t, w.Header().Get("Location"), person("s", "sam"))
	b.do("POST", "/api/logout", "")
	if got := b.do("GET", back, "").Header().Get("Location"); got != "/?sso_error=state" {
		t.Fatal(got)
	}
	if u, _ := f.account("sam"); u.SSOSubject != "" {
		t.Fatal("connected without a session")
	}
}

// Every way a token or a way back can be wrong: no account and no session.
func TestSSORefusesWhatIsNotRight(t *testing.T) {
	past := time.Now().Add(-time.Hour).Unix()
	for name, spoil := range map[string]func(p *fakeIDP){
		"nonce":          func(p *fakeIDP) { p.mangle = func(c map[string]any) { c["nonce"] = "another" } },
		"no nonce":       func(p *fakeIDP) { p.mangle = func(c map[string]any) { delete(c, "nonce") } },
		"audience":       func(p *fakeIDP) { p.mangle = func(c map[string]any) { c["aud"] = "another-client" } },
		"extra audience": func(p *fakeIDP) { p.mangle = func(c map[string]any) { c["aud"] = []string{fakeClient, "x"} } },
		"azp":            func(p *fakeIDP) { p.mangle = func(c map[string]any) { c["azp"] = "another-client" } },
		"issuer":         func(p *fakeIDP) { p.mangle = func(c map[string]any) { c["iss"] = p.URL + "/application/o/other/" } },
		"expired":        func(p *fakeIDP) { p.mangle = func(c map[string]any) { c["exp"] = past } },
		"no expiry":      func(p *fakeIDP) { p.mangle = func(c map[string]any) { delete(c, "exp") } },
		"no subject":     func(p *fakeIDP) { p.mangle = func(c map[string]any) { delete(c, "sub") } },
		"at_hash":        func(p *fakeIDP) { p.mangle = func(c map[string]any) { c["at_hash"] = "AAAAAAAAAAAAAAAAAAAAAA" } },
		"signature":      func(p *fakeIDP) { p.wrongKey = true },
		"alg none":       func(p *fakeIDP) { p.alg = "none" },
		"alg HS256":      func(p *fakeIDP) { p.alg = "HS256" },
	} {
		t.Run(name, func(t *testing.T) {
			f := newSSO(t)
			spoil(f.idp)
			b, to := f.signIn(t, person("s", "mal", "it-admins"))
			if to != "/?sso_error=provider" {
				t.Fatalf("sent to %q", to)
			}
			if f.users() != 1 || stateOf(b).LoggedIn || b.cookies[cookiePlain] != "" {
				t.Fatal("got in")
			}
			if f.idp.issued != 1 {
				t.Fatalf("the token was not what was refused: %d issued", f.idp.issued)
			}
		})
	}
}

func TestSSOStateIsOneTimeAndBoundToTheBrowser(t *testing.T) {
	f := newSSO(t)
	claims := person("s", "ada", "it-admins")
	start := func() (*webBrowser, string) {
		b := newWebBrowser(f.h)
		w := b.do("GET", "/api/sso/start?purpose=login", "")
		return b, f.idp.authorize(t, w.Header().Get("Location"), claims)
	}
	expect := func(w *httptest.ResponseRecorder, to string) {
		t.Helper()
		if got := w.Header().Get("Location"); got != to {
			t.Fatalf("sent to %q, want %q", got, to)
		}
	}
	const refused = "/?sso_error=state"

	// The flow cookie: HttpOnly and Lax, for the way back from another site.
	w := newWebBrowser(f.h).do("GET", "/api/sso/start?purpose=login", "")
	if c := w.Result().Cookies(); len(c) != 1 || c[0].Name != ssoCookiePlain || !c[0].HttpOnly || c[0].SameSite != http.SameSiteLaxMode || !ownCookie(c[0].Name) {
		t.Fatalf("flow cookie: %+v", c)
	}
	w = from(f.h, "192.0.2.7", "GET", "/api/sso/start?purpose=login", "", "X-Forwarded-Proto", "https")
	if c := w.Result().Cookies(); len(c) != 1 || c[0].Name != ssoCookieSecure || !c[0].Secure || !ownCookie(c[0].Name) {
		t.Fatalf("flow cookie over HTTPS: %+v", c)
	}

	b, back := start()
	other, otherBack := start()
	// Someone else's browser, and none at all.
	expect(other.do("GET", back, ""), refused)
	expect(newWebBrowser(f.h).do("GET", back, ""), refused)
	// A state nobody made.
	u, _ := url.Parse(back)
	q := u.Query()
	q.Set("state", "made-up")
	expect(b.do("GET", "/api/sso/callback?"+q.Encode(), ""), refused)
	// The right one works once.
	cookie := b.cookies[ssoCookiePlain]
	expect(b.do("GET", back, ""), "/")
	b.cookies[ssoCookiePlain] = cookie
	expect(b.do("GET", back, ""), refused)

	// A code used before, with a new state: the provider refuses it, and if
	// it did not, the nonce would not fit.
	code := u.Query().Get("code")
	for _, reuse := range []bool{false, true} {
		f.idp.reuseCode = reuse
		if reuse {
			x, first := start()
			fu, _ := url.Parse(first)
			code = fu.Query().Get("code")
			expect(x.do("GET", first, ""), "/")
		}
		y, again := start()
		au, _ := url.Parse(again)
		aq := au.Query()
		aq.Set("code", code)
		expect(y.do("GET", "/api/sso/callback?"+aq.Encode(), ""), "/?sso_error=provider")
		if stateOf(y).LoggedIn {
			t.Fatal("a replayed code got in")
		}
	}

	// Too late.
	f.m.sso.mu.Lock()
	for _, fl := range f.m.sso.flows {
		fl.created = time.Now().Add(-ssoFlowLife - time.Second)
	}
	f.m.sso.mu.Unlock()
	expect(other.do("GET", otherBack, ""), refused)

	// The settings changed in between.
	b, back = start()
	_ = f.m.store.Update(func(d *Data) error { d.SSO.ClientID = "new-client"; return nil })
	expect(b.do("GET", back, ""), refused)
}

func TestSSOFlowsAreLimited(t *testing.T) {
	s := &ssoState{}
	for i := 0; i < maxFlowsPerSource+10; i++ {
		s.add(randomToken(12), &ssoFlow{source: "one", created: time.Now()})
	}
	if len(s.flows) != maxFlowsPerSource {
		t.Fatalf("%d flows of one address", len(s.flows))
	}
	for i := 0; i < maxFlows+10; i++ {
		s.add(randomToken(12), &ssoFlow{source: randomToken(8), created: time.Now()})
	}
	if len(s.flows) != maxFlows {
		t.Fatalf("%d flows", len(s.flows))
	}
}

func TestSSOProviderRefusalsAndSwitchedOff(t *testing.T) {
	f := newSSO(t)
	for code, want := range map[string]string{"access_denied": "denied", "server_error": "provider", "<script>": "provider"} {
		b := newWebBrowser(f.h)
		w := b.do("GET", "/api/sso/start?purpose=login", "")
		u, _ := url.Parse(w.Header().Get("Location"))
		w = b.do("GET", "/api/sso/callback?"+url.Values{"state": {u.Query().Get("state")}, "error": {code},
			"error_description": {"<img src=x>"}}.Encode(), "")
		if got := w.Header().Get("Location"); got != "/?sso_error="+want {
			t.Errorf("%s: %q", code, got)
		}
		if strings.Contains(w.Body.String(), "img") {
			t.Error("the provider's words are in the page")
		}
	}
	if got := newWebBrowser(f.h).do("GET", "/api/sso/start?purpose=nonsense", "").Header().Get("Location"); got != "/?sso_error=state" {
		t.Error(got)
	}
	_ = f.m.store.Update(func(d *Data) error { d.SSO.Enabled = false; return nil })
	for _, path := range []string{"/api/sso/start?purpose=login", "/api/sso/callback?state=x&code=y"} {
		if got := newWebBrowser(f.h).do("GET", path, "").Header().Get("Location"); got != "/?sso_error=off" {
			t.Errorf("%s: %q", path, got)
		}
	}
}

func TestSSOConfirmStandsInForThePassword(t *testing.T) {
	f := newSSO(t)
	claims := person("s", "ada", "it-admins")
	ada, _ := f.signIn(t, claims)
	const invite = `{"role":"admin","password":"","code":""}`
	refused := func() {
		t.Helper()
		w := ada.do("POST", "/api/invites", invite)
		var out struct {
			Confirm string `json:"sso_confirm"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		if w.Code != 403 || out.Confirm != "/api/sso/start?purpose=confirm" {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}
	refused()

	// Asked to sign in anew.
	w := ada.do("GET", "/api/sso/start?purpose=confirm", "", "Sec-Fetch-Site", "same-origin")
	to := w.Header().Get("Location")
	u, _ := url.Parse(to)
	if u.Query().Get("prompt") != "login" || u.Query().Get("max_age") != "0" {
		t.Fatalf("not asked to sign in again: %s", to)
	}
	// Someone else signs in at the provider.
	if got := ada.do("GET", f.idp.authorize(t, to, person("other", "eve", "it-admins")), "").Header().Get("Location"); got != "/?sso_error=denied" {
		t.Fatal(got)
	}
	refused()
	// The provider did not ask and says the sign-in is an hour old.
	old := person("s", "ada", "it-admins")
	old["auth_time"] = time.Now().Add(-time.Hour).Unix()
	if got := f.goThrough(t, ada, "confirm", old).Header().Get("Location"); got != "/?sso_error=provider" {
		t.Fatal(got)
	}
	refused()

	now := person("s", "ada", "it-admins")
	now["auth_time"] = time.Now().Unix()
	if got := f.goThrough(t, ada, "confirm", now).Header().Get("Location"); got != "/" {
		t.Fatal(got)
	}
	if w := ada.do("POST", "/api/invites", invite); w.Code != 200 {
		t.Fatalf("not confirmed: %d %s", w.Code, w.Body)
	}
	// Only for this session, and only for a while.
	second, _ := f.signIn(t, claims)
	if w := second.do("POST", "/api/invites", invite); w.Code != 403 {
		t.Fatalf("another session is confirmed too: %d", w.Code)
	}
	f.m.sessions.with(ada.cookies[cookiePlain], func(s *session) { s.confirmed = time.Now().Add(-ssoConfirmLife - time.Second) })
	refused()

	// Confirming follows the groups too.
	if got := f.goThrough(t, ada, "confirm", signedInNow(person("s", "ada"))).Header().Get("Location"); got != "/?sso_error=denied" {
		t.Fatal(got)
	}
	if stateOf(ada).LoggedIn || stateOf(second).LoggedIn {
		t.Fatal("sessions of a refused account go on")
	}
	// A password account confirms with its password.
	if got := f.goThrough(t, f.local(f.boss), "confirm", claims).Header().Get("Location"); got != "/?sso_error=denied" {
		t.Fatal(got)
	}
	if w := f.local(f.boss).do("POST", "/api/invites", invite); w.Code != 403 || strings.Contains(w.Body.String(), "sso_confirm") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

// An account without a password confirms a download or a removal at the
// provider.
func TestSSOConfirmBeforeDownloadAndRemoval(t *testing.T) {
	f := newSSO(t)
	claims := person("s", "ada", "it-admins")
	ada, _ := f.signIn(t, claims)
	id := addHome(f.m, "Kantoor", "app", "")
	_ = os.MkdirAll(f.m.copyDir(id), 0o700)
	_ = os.WriteFile(filepath.Join(f.m.copyDir(id), "abc.tar"), []byte("secret"), 0o600)
	f.m.mu.Lock()
	f.m.copies[id] = []Copy{{ID: "abc"}}
	f.m.mu.Unlock()
	for _, c := range [][3]string{
		{"GET", "/api/instances/" + id + "/copies/abc", ""},
		{"DELETE", "/api/instances/" + id, ""},
		{"POST", "/api/security/confirm", `{}`},
	} {
		w := ada.do(c[0], c[1], c[2])
		if w.Code != 403 || !strings.Contains(w.Body.String(), `"sso_confirm":"/api/sso/start?purpose=confirm"`) {
			t.Fatalf("%s %s before confirming: %d %s", c[0], c[1], w.Code, w.Body)
		}
	}
	if got := f.goThrough(t, ada, "confirm", signedInNow(claims)).Header().Get("Location"); got != "/" {
		t.Fatal(got)
	}
	if w := ada.do("GET", "/api/instances/"+id+"/copies/abc", ""); w.Code != 200 || w.Body.String() != "secret" {
		t.Fatalf("download after confirming: %d %s", w.Code, w.Body)
	}
	if w := ada.do("DELETE", "/api/instances/"+id, ""); w.Code != 200 {
		t.Fatalf("removal after confirming: %d %s", w.Code, w.Body)
	}
}

func TestSSOAccountsHaveNoWayInOfTheirOwn(t *testing.T) {
	f := newSSO(t)
	ada, _ := f.signIn(t, person("s", "ada", "it-admins"))
	kim, _ := f.signIn(t, person("k", "kim", "cust-a"))
	// Even right after confirming.
	if got := f.goThrough(t, ada, "confirm", signedInNow(person("s", "ada", "it-admins"))).Header().Get("Location"); got != "/" {
		t.Fatal(got)
	}
	for _, b := range []*webBrowser{ada, kim} {
		for _, c := range []struct{ method, path string }{{"POST", "/api/password"}, {"POST", "/api/passkeys/begin"},
			{"POST", "/api/passkeys/finish"}, {"POST", "/api/security/recovery"}, {"POST", "/api/2fa/begin"},
			{"POST", "/api/sso/link"}, {"DELETE", "/api/sso/link"}} {
			w := b.do(c.method, c.path, `{"current":"","new":"a-new-long-password","code":""}`)
			if w.Code != 400 || errorOf(w) != errNoOwnPassword.Error() {
				t.Errorf("%s: %d %s", c.path, w.Code, w.Body)
			}
		}
	}
	if u, _ := f.account("kim"); u.PasswordHash != "" || u.TOTPSecret != "" {
		t.Fatalf("%+v", u)
	}
	for _, password := range []string{"", "a-new-long-password"} {
		if code := login(f.h, "192.0.2.9", "kim", password); code != 401 {
			t.Errorf("signed in with %q: %d", password, code)
		}
	}
	// An admin cannot give one a password or other rights either.
	boss, u := f.local(f.boss), User{}
	u, _ = f.account("kim")
	if w := boss.do("POST", "/api/users/"+u.ID+"/reset", stepUpBody(nowCode())); w.Code != 400 {
		t.Errorf("reset link for a managed account: %d %s", w.Code, w.Body)
	}
	if w := boss.do("PATCH", "/api/users/"+u.ID, `{"role":"user","access":[]}`); w.Code != 400 {
		t.Errorf("rights of a managed account changed: %d %s", w.Code, w.Body)
	}
	var list struct {
		Users []userView `json:"users"`
	}
	_ = json.Unmarshal(boss.do("GET", "/api/users", "").Body.Bytes(), &list)
	for _, v := range list.Users {
		if v.Username == "kim" && (!v.SSO || !v.ManagedBySSO || v.Customer != f.a || v.Level != "view") {
			t.Errorf("%+v", v)
		}
	}
	// Removing it is possible, once the admin has confirmed it is them.
	unlockSession(f.m, cookiePlain+"="+boss.cookies[cookiePlain])
	if w := boss.do("DELETE", "/api/users/"+u.ID, ""); w.Code != 200 || stateOf(kim).LoggedIn {
		t.Errorf("remove: %d %s", w.Code, w.Body)
	}
}

func TestSSOResetLinkEndsTheConnection(t *testing.T) {
	f := newSSO(t)
	sam := addUser(t, f.m, "sam", "user", true)
	mine := f.local(sam)
	f.ask(t, mine, sam)
	f.goThrough(t, mine, "link", person("s", "sam"))
	if u, _ := f.account("sam"); u.SSOSubject != "s" {
		t.Fatal("not connected")
	}
	w := f.local(f.boss).do("POST", "/api/users/"+sam.ID+"/reset", stepUpBody(nowCode()))
	var out struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if w := newWebBrowser(f.h).do("POST", "/api/invite/accept", `{"token":"`+out.Token+`","password":"another-long-password"}`); w.Code != 200 {
		t.Fatalf("reset: %d %s", w.Code, w.Body)
	}
	if u, _ := f.account("sam"); u.SSOSubject != "" {
		t.Fatal("still connected after a reset")
	}
}

// ssoBody is the form of the settings, with what differs.
func (f *ssoFixture) ssoBody(t *testing.T, code string, change map[string]any) string {
	t.Helper()
	body := map[string]any{"enabled": true, "issuer": f.idp.issuer(), "client_id": fakeClient, "client_secret": "", "label": "Authentik",
		"admin_group": "it-admins", "groups_claim": "", "base_url": fakeBase + "/", "password": testPassword, "code": code}
	for k, v := range change {
		body[k] = v
	}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestSSOSettings(t *testing.T) {
	f := newSSO(t)
	_ = f.m.store.Update(func(d *Data) error { d.SSO = nil; return nil })
	boss := f.local(f.boss)
	get := func() (v ssoView) {
		w := boss.do("GET", "/api/settings/sso", "")
		if w.Code != 200 || strings.Contains(w.Body.String(), fakeSecret) || strings.Contains(w.Body.String(), "enc_secret") {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		_ = json.Unmarshal(w.Body.Bytes(), &v)
		return v
	}
	if v := get(); v.Enabled || v.HasSecret || v.GroupsClaim != "groups" || v.CallbackURL != "" || v.ExtraScopes == nil {
		t.Fatalf("%+v", v)
	}
	// reset lets the next change use a code again.
	put := func(change map[string]any) *httptest.ResponseRecorder {
		_ = f.m.store.Update(func(d *Data) error { d.userByID(f.boss.ID).TOTPLastStep = 0; return nil })
		return boss.do("PUT", "/api/settings/sso", f.ssoBody(t, nowCode(), change))
	}
	for name, change := range map[string]map[string]any{
		"no secret":         {},
		"http issuer":       {"client_secret": fakeSecret, "issuer": "http://auth.example.com/application/o/x/"},
		"discovery address": {"client_secret": fakeSecret, "issuer": "https://auth.example.com/.well-known/openid-configuration"},
		"base with a path":  {"client_secret": fakeSecret, "base_url": "https://example.com/hassfleet"},
		"no base":           {"client_secret": fakeSecret, "base_url": ""},
		"customer's group":  {"client_secret": fakeSecret, "admin_group": "CUST-A"},
		"bad scope":         {"client_secret": fakeSecret, "extra_scopes": []string{"a b"}},
	} {
		if w := put(change); w.Code != 400 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	// Without the password and code nothing is saved.
	if w := boss.do("PUT", "/api/settings/sso", f.ssoBody(t, "000000", map[string]any{"client_secret": fakeSecret, "password": "wrong-password"})); w.Code != 403 {
		t.Fatalf("no step-up: %d %s", w.Code, w.Body)
	}
	if get().Issuer != "" {
		t.Fatal("saved")
	}

	if w := put(map[string]any{"client_secret": fakeSecret, "extra_scopes": []string{"groups", "openid", "groups", ""}}); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	v := get()
	if !v.Enabled || !v.HasSecret || v.BaseURL != fakeBase || v.CallbackURL != fakeBase+"/api/sso/callback" || !slices.Equal(v.ExtraScopes, []string{"groups"}) {
		t.Fatalf("%+v", v)
	}
	raw, _ := json.Marshal(&f.m.store.d)
	if strings.Contains(string(raw), fakeSecret) {
		t.Fatal("the secret is stored in the clear")
	}
	// Left blank it stays; scopes left out stay.
	if w := put(nil); w.Code != 200 || !get().HasSecret || len(get().ExtraScopes) != 1 {
		t.Fatalf("%d %s %+v", w.Code, w.Body, get())
	}
	// The redirect address is the one set, whatever the request says it is.
	w := newWebBrowser(f.h).do("GET", "/api/sso/start?purpose=login", "", "X-Forwarded-Host", "evil.example")
	r := httptest.NewRequest("GET", "http://evil.example/api/sso/start?purpose=login", nil)
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, r)
	for _, to := range []string{w.Header().Get("Location"), rec.Header().Get("Location")} {
		u, _ := url.Parse(to)
		if u.Query().Get("redirect_uri") != fakeBase+"/api/sso/callback" || u.Query().Get("scope") != "openid profile email groups" {
			t.Fatalf("%s", to)
		}
	}
	// The secret goes to the provider it was typed for only.
	if w := put(map[string]any{"issuer": "https://elsewhere.example.com/"}); w.Code != 400 {
		t.Fatalf("the secret follows the issuer: %d %s", w.Code, w.Body)
	}
	// A customer cannot take the admins' group.
	if w := boss.do("PATCH", "/api/groups/"+f.a, `{"sso_group":"it-admins"}`); w.Code != 400 {
		t.Fatalf("%d", w.Code)
	}

	// Switching off ends the sessions that came through it.
	ada, _ := f.signIn(t, person("s", "ada", "it-admins"))
	if w := put(map[string]any{"enabled": false}); w.Code != 200 || stateOf(ada).LoggedIn || !stateOf(boss).LoggedIn {
		t.Fatalf("off: %d %s", w.Code, w.Body)
	}
	// Not without an admin who has a password.
	put(nil)
	ada, _ = f.signIn(t, person("s", "ada", "it-admins"))
	_ = f.m.store.Update(func(d *Data) error {
		d.Users = slices.DeleteFunc(d.Users, func(u *User) bool { return u.Username == "boss" })
		return nil
	})
	f.goThrough(t, ada, "confirm", signedInNow(person("s", "ada", "it-admins")))
	for _, change := range []map[string]any{{"enabled": false}, {"issuer": "https://elsewhere.example.com/", "client_secret": "x"},
		{"client_id": "typo"}, {"client_secret": "typo"}, {"base_url": "https://typo.example.com"}, {"admin_group": "typo"},
		{"groups_claim": "typo"}, {"extra_scopes": []string{"typo"}}} {
		if w := ada.do("PUT", "/api/settings/sso", f.ssoBody(t, "", change)); w.Code != 400 || !strings.Contains(w.Body.String(), "admin with a password") {
			t.Fatalf("%v: %d %s", change, w.Code, w.Body)
		}
	}
	// She cannot remove herself, and nothing else would leave no admin.
	if w := ada.do("PUT", "/api/settings/sso", f.ssoBody(t, "", nil)); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestLastAdminWhoCanSignIn(t *testing.T) {
	f := newSSO(t)
	f.signIn(t, person("s", "ada", "it-admins"))
	// With single sign-on off, ada is no way in: boss is the only admin.
	_ = f.m.store.Update(func(d *Data) error { d.SSO.Enabled = false; return nil })
	f.m.store.View(func(d *Data) {
		if d.otherAdminCanSignIn(f.boss.ID) {
			t.Error("an account without a way in counts")
		}
	})
	_ = f.m.store.Update(func(d *Data) error { d.SSO.Enabled = true; return nil })
	f.m.store.View(func(d *Data) {
		if !d.otherAdminCanSignIn(f.boss.ID) {
			t.Error("an admin through single sign-on does not count")
		}
	})
}

func TestSSOTestSaysWhatIsWrong(t *testing.T) {
	f := newSSO(t)
	boss := f.local(f.boss)
	try := func(issuer string) (ok bool, problem string) {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"issuer": issuer})
		w := boss.do("POST", "/api/settings/sso/test", string(body))
		var out struct {
			OK      bool   `json:"ok"`
			Problem string `json:"problem"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		return out.OK, out.Problem
	}
	wrong := func(issuer, want string) {
		t.Helper()
		if ok, problem := try(issuer); ok || !strings.Contains(problem, want) {
			t.Errorf("%s: %v %q, want %q", issuer, ok, problem, want)
		}
	}
	if ok, problem := try(f.idp.issuer()); !ok || problem != "" {
		t.Fatalf("%v %q", ok, problem)
	}
	wrong(strings.TrimSuffix(f.idp.issuer(), "/"), "/ at the end; add it")
	wrong("http://auth.example.com/", "https://")
	wrong("not an address", "issuer address")
	wrong(f.idp.URL+"/nothing/", "no OpenID configuration")
	wrong("http://127.0.0.1:1/", "could not reach")

	f.idp.algs = []string{"HS256"}
	wrong(f.idp.issuer(), "HS256")
	// Starting a sign-in there does not work either.
	f.m.sso.forget()
	if got := newWebBrowser(f.h).do("GET", "/api/sso/start?purpose=login", "").Header().Get("Location"); got != "/?sso_error=provider" {
		t.Error(got)
	}
	f.idp.algs, f.idp.noKeys = []string{"RS256"}, true
	wrong(f.idp.issuer(), "no signing key")
}

func TestSSOConnectingNeedsPasswordAndCode(t *testing.T) {
	f := newSSO(t)
	// Someone at the unlocked browser of an admin, with an account of their
	// own at the provider that is in no group of HassFleet's.
	boss := f.local(f.boss)
	mallory := person("sub-mallory", "mallory", "some-other-group")
	linked := func() bool { u, _ := f.account("boss"); return u.SSOSubject != "" }
	refused := func(what string) {
		t.Helper()
		if got := boss.do("GET", "/api/sso/start?purpose=link", "").Header().Get("Location"); got != "/?sso_error=state" {
			t.Fatalf("%s: left for %q", what, got)
		}
	}
	refused("nothing asked")
	f.fresh(f.boss)
	for _, body := range []string{`{"password":"","code":""}`, `{"password":"wrong-password","code":"` + nowCode() + `"}`} {
		if w := boss.do("POST", "/api/sso/link", body); w.Code != 403 {
			t.Fatalf("%s: %d %s", body, w.Code, w.Body)
		}
	}
	refused("wrong password")
	f.ask(t, boss, f.boss)
	// Only for this session, and only for a while.
	if got := f.local(f.boss).do("GET", "/api/sso/start?purpose=link", "").Header().Get("Location"); got != "/?sso_error=state" {
		t.Fatalf("another session: %q", got)
	}
	f.m.sessions.with(boss.cookies[cookiePlain], func(s *session) { s.linkAsked = time.Now().Add(-ssoConfirmLife - time.Second) })
	refused("too late")
	if linked() {
		t.Fatal("connected")
	}

	f.ask(t, boss, f.boss)
	if got := f.goThrough(t, boss, "link", mallory).Header().Get("Location"); got != "/" || !linked() {
		t.Fatalf("%q", got)
	}
	refused("used already")
	if f.m.countEvents(func(e Event) bool {
		return e.Kind == kindSecurity && strings.Contains(e.Text, `"mallory" at the provider`)
	}) != 1 {
		t.Error("the notification does not say who was connected")
	}

	// Disconnecting asks too, so it cannot be replaced unseen.
	for _, body := range []string{"", `{}`, `{"password":"wrong-password","code":"000000"}`} {
		if w := boss.do("DELETE", "/api/sso/link", body); w.Code == 200 || !linked() {
			t.Fatalf("%q: disconnected: %d %s", body, w.Code, w.Body)
		}
	}
}

func TestPasswordChangeDisconnectsSSO(t *testing.T) {
	f := newSSO(t)
	boss := f.local(f.boss)
	mallory := person("sub-mallory", "mallory", "some-other-group")
	f.ask(t, boss, f.boss)
	f.goThrough(t, boss, "link", mallory)
	if b, to := f.signIn(t, mallory); to != "/" || !stateOf(b).LoggedIn {
		t.Fatalf("not connected: %q", to)
	}
	f.fresh(f.boss)
	// Asked for before the password changed: that does not count after it.
	f.ask(t, boss, f.boss)
	f.fresh(f.boss)
	if w := boss.do("POST", "/api/password", `{"current":"`+testPassword+`","code":"`+nowCode()+`","new":"a-new-long-password"}`); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if u, _ := f.account("boss"); u.SSOSubject != "" || u.SSOIssuer != "" {
		t.Fatalf("still connected: %+v", u)
	}
	if b, to := f.signIn(t, mallory); to != "/?sso_error=denied" || stateOf(b).LoggedIn {
		t.Fatalf("still gets in: %q", to)
	}
	if got := boss.do("GET", "/api/sso/start?purpose=link", "").Header().Get("Location"); got != "/?sso_error=state" {
		t.Fatalf("connects with the old password: %q", got)
	}
	if f.m.countEvents(func(e Event) bool { return strings.Contains(e.Text, "single sign-on disconnected") }) != 1 {
		t.Error("not recorded")
	}
}

func TestTheLastAdminWithAPasswordStays(t *testing.T) {
	f := newSSO(t)
	claims := person("s", "ada", "it-admins")
	ada, _ := f.signIn(t, claims)
	f.goThrough(t, ada, "confirm", signedInNow(claims))
	for _, c := range []struct{ method, body string }{{"DELETE", ""}, {"PATCH", `{"role":"user","access":[]}`}} {
		w := ada.do(c.method, "/api/users/"+f.boss.ID, c.body)
		if w.Code != 400 || !strings.Contains(errorOf(w), "admin with a password") {
			t.Fatalf("%s: %d %s", c.method, w.Code, w.Body)
		}
	}
	// With a second one, either may go.
	addUser(t, f.m, "second", "admin", true)
	if w := ada.do("DELETE", "/api/users/"+f.boss.ID, ""); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestSSOUserInfoFailureChangesNothing(t *testing.T) {
	f := newSSO(t)
	claims := map[string]any{"sub": "s", "userinfo": map[string]any{"preferred_username": "ada", "groups": []any{"it-admins"}}}
	ada, to := f.signIn(t, claims)
	if u, _ := f.account("ada"); to != "/" || u.Role != "admin" {
		t.Fatalf("%q %+v", to, u)
	}
	u, _ := f.account("ada")
	_ = f.m.store.Update(func(d *Data) error {
		d.Invites = append(d.Invites, &Invite{ID: "i1", TokenHash: "x", Role: "user", By: "ada", ByID: u.ID, Expires: time.Now().Add(time.Hour)})
		return nil
	})
	unchanged := func(what string) {
		t.Helper()
		b, to := f.signIn(t, claims)
		if to != "/?sso_error=provider" || stateOf(b).LoggedIn {
			t.Fatalf("%s: %q", what, to)
		}
		invites := 0
		f.m.store.View(func(d *Data) { invites = len(d.Invites) })
		if u, _ := f.account("ada"); u.Role != "admin" || invites != 1 || !stateOf(ada).LoggedIn {
			t.Fatalf("%s: the account was changed: %s, %d invites", what, u.Role, invites)
		}
	}
	f.idp.noInfo = true
	unchanged("an error")
	f.idp.noInfo = false
	claims["userinfo"].(map[string]any)["sub"] = "someone-else"
	unchanged("another subject")
}

// signedInNow adds that the person signed in just now, as a provider says when
// it was asked with max_age.
func signedInNow(claims map[string]any) map[string]any {
	claims["auth_time"] = time.Now().Unix()
	return claims
}

func TestSSOConfirmNeedsAuthTime(t *testing.T) {
	f := newSSO(t)
	claims := person("s", "ada", "it-admins")
	ada, _ := f.signIn(t, claims)
	confirmed := func() bool {
		var sec struct {
			SSO struct{ Confirmed bool }
		}
		_ = json.Unmarshal(ada.do("GET", "/api/security", "").Body.Bytes(), &sec)
		return sec.SSO.Confirmed
	}
	const invite = `{"role":"admin","password":"","code":""}`
	// max_age=0 was asked for: a provider that does not say when the sign-in
	// was may have passed an old one on.
	if got := f.goThrough(t, ada, "confirm", claims).Header().Get("Location"); got != "/?sso_error=no_auth_time" {
		t.Fatal(got)
	}
	if w := ada.do("POST", "/api/invites", invite); w.Code != 403 || confirmed() {
		t.Fatalf("confirmed without auth_time: %d %s", w.Code, w.Body)
	}
	if got := f.goThrough(t, ada, "confirm", signedInNow(claims)).Header().Get("Location"); got != "/" || !confirmed() {
		t.Fatal(got)
	}
	if w := ada.do("POST", "/api/invites", invite); w.Code != 200 {
		t.Fatalf("not confirmed: %d %s", w.Code, w.Body)
	}
}

// The groups may come from user info, the time of the sign-in may not.
func TestSSOConfirmTakesAuthTimeFromTheIDTokenOnly(t *testing.T) {
	f := newSSO(t)
	info := map[string]any{"preferred_username": "ada", "groups": []any{"it-admins"}}
	claims := map[string]any{"sub": "s", "userinfo": info}
	ada, to := f.signIn(t, claims)
	if u, _ := f.account("ada"); to != "/" || u.Role != "admin" {
		t.Fatalf("%q %+v", to, u)
	}
	const invite = `{"role":"admin","password":"","code":""}`
	info["auth_time"] = time.Now().Unix()
	if got := f.goThrough(t, ada, "confirm", claims).Header().Get("Location"); got != "/?sso_error=no_auth_time" {
		t.Fatal(got)
	}
	if w := ada.do("POST", "/api/invites", invite); w.Code != 403 {
		t.Fatalf("confirmed by the auth_time of user info: %d %s", w.Code, w.Body)
	}
	// In the ID token it counts, with the groups still from user info.
	if got := f.goThrough(t, ada, "confirm", signedInNow(claims)).Header().Get("Location"); got != "/" {
		t.Fatal(got)
	}
	if w := ada.do("POST", "/api/invites", invite); w.Code != 200 {
		t.Fatalf("not confirmed: %d %s", w.Code, w.Body)
	}
}

// ssoChanges are what an admin can do while a code is being traded.
var ssoChanges = map[string]struct {
	change func(c *SSOSettings)
	to     string
}{
	"switched off":   {func(c *SSOSettings) { c.Enabled = false }, "/?sso_error=off"},
	"another issuer": {func(c *SSOSettings) { c.Issuer = "https://other.example.com/" }, "/?sso_error=state"},
	"another client": {func(c *SSOSettings) { c.ClientID = "another-client" }, "/?sso_error=state"},
}

func TestSSOSettingsChangedDuringTheExchange(t *testing.T) {
	for name, tc := range ssoChanges {
		t.Run(name, func(t *testing.T) {
			f := newSSO(t)
			change := func() {
				_ = f.m.store.Update(func(d *Data) error { tc.change(d.SSO); return nil })
			}
			restore := func() {
				_ = f.m.store.Update(func(d *Data) error {
					d.SSO.Enabled, d.SSO.Issuer, d.SSO.ClientID = true, f.idp.issuer(), fakeClient
					return nil
				})
			}
			// The change is made while the provider answers.
			during := func(on bool) {
				f.idp.mu.Lock()
				defer f.idp.mu.Unlock()
				f.idp.mangle = nil
				if on {
					f.idp.mangle = func(map[string]any) { change() }
				}
			}
			claims := person("s", "ada", "it-admins")

			during(true)
			b, to := f.signIn(t, claims)
			if _, ok := f.account("ada"); to != tc.to || ok || b.cookies[cookiePlain] != "" {
				t.Fatalf("new account: %q, made: %v", to, ok)
			}

			restore()
			during(false)
			ada, _ := f.signIn(t, claims)
			during(true)
			if got := f.goThrough(t, ada, "confirm", signedInNow(person("s", "ada"))).Header().Get("Location"); got != tc.to {
				t.Fatalf("confirm: %q", got)
			}
			confirmed := true
			f.m.sessions.with(ada.cookies[cookiePlain], func(s *session) { confirmed = !s.confirmed.IsZero() })
			if u, _ := f.account("ada"); confirmed || u.Role != "admin" {
				t.Fatalf("confirmed: %v, role %q", confirmed, u.Role)
			}

			restore()
			mine := f.local(f.boss)
			f.ask(t, mine, f.boss)
			if got := f.goThrough(t, mine, "link", person("b", "boss")).Header().Get("Location"); got != tc.to {
				t.Fatalf("link: %q", got)
			}
			if u, _ := f.account("boss"); u.SSOSubject != "" {
				t.Fatal("connected all the same")
			}
		})
	}
}

// A change between applying what the provider said and acting on it.
func TestSSOSessionAndConfirmationCheckTheSettings(t *testing.T) {
	for name, tc := range ssoChanges {
		t.Run(name, func(t *testing.T) {
			f := newSSO(t)
			ada, _ := f.signIn(t, person("s", "ada", "it-admins"))
			u, _ := f.account("ada")
			flow := &ssoFlow{issuer: f.idp.issuer(), clientID: fakeClient, userID: u.ID, session: ada.cookies[cookiePlain]}
			id := &ssoIdentity{issuer: f.idp.issuer(), subject: "s"}
			a, err := f.m.signInSSO(flow, id)
			if err != nil {
				t.Fatal(err)
			}
			_ = f.m.store.Update(func(d *Data) error { tc.change(d.SSO); return nil })
			if _, ok := f.m.ssoSession(flow, id, a, "192.0.2.7"); ok {
				t.Error("a session was made")
			}
			if f.m.markConfirmed(flow, id) {
				t.Error("confirmed")
			}
		})
	}
}

// startLink gives password and code and leaves for the provider; the path
// returned is the way back, not yet taken.
func (f *ssoFixture) startLink(t *testing.T, b *webBrowser, u *User, claims map[string]any) string {
	t.Helper()
	f.ask(t, b, u)
	w := b.do("GET", "/api/sso/start?purpose=link", "")
	return f.idp.authorize(t, w.Header().Get("Location"), claims)
}

func TestSSOConnectStartedBeforeAPasswordChangeIsOff(t *testing.T) {
	f := newSSO(t)
	boss := f.local(f.boss)
	back := f.startLink(t, boss, f.boss, person("sub-mallory", "mallory"))
	f.fresh(f.boss)
	if w := boss.do("POST", "/api/password", `{"current":"`+testPassword+`","code":"`+nowCode()+`","new":"a-new-long-password"}`); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if got := boss.do("GET", back, "").Header().Get("Location"); got != "/?sso_error=state" {
		t.Fatal(got)
	}
	if u, _ := f.account("boss"); u.SSOSubject != "" {
		t.Fatal("connected after the password change")
	}
}

func TestSSOConnectStartedBeforeADisconnectIsOff(t *testing.T) {
	f := newSSO(t)
	boss := f.local(f.boss)
	f.goThroughLink(t, boss, f.boss, person("one", "one"))
	back := f.startLink(t, boss, f.boss, person("two", "two"))
	f.fresh(f.boss)
	if w := boss.do("DELETE", "/api/sso/link", stepUpBody(nowCode())); w.Code != 200 {
		t.Fatalf("unlink: %d %s", w.Code, w.Body)
	}
	if got := boss.do("GET", back, "").Header().Get("Location"); got != "/?sso_error=state" {
		t.Fatal(got)
	}
	if u, _ := f.account("boss"); u.SSOSubject != "" {
		t.Fatal("connected again after disconnecting")
	}
	// Asked for afterwards it works.
	f.goThroughLink(t, boss, f.boss, person("two", "two"))
}

// goThroughLink connects u, signed in in b, to claims.
func (f *ssoFixture) goThroughLink(t *testing.T, b *webBrowser, u *User, claims map[string]any) {
	t.Helper()
	back := f.startLink(t, b, u, claims)
	if got := b.do("GET", back, "").Header().Get("Location"); got != "/" {
		t.Fatalf("link: %q", got)
	}
}

// elsewhere signs u in a second time and opens a home from there and from
// here. The function tells what of both is left.
func (f *ssoFixture) elsewhere(t *testing.T, here *webBrowser, u *User) func() (otherOn, otherOpen, hereOn, hereOpen bool) {
	t.Helper()
	other := f.local(u)
	home := addHome(f.m, "thuis-"+randomToken(4), "connector", f.a)
	_ = f.m.store.Update(func(d *Data) error {
		in := d.instance(home)
		d.OpenDomain, in.OpenOn, in.OpenName = "ha.example.test", true, in.Name
		return nil
	})
	open := func(parent string) string {
		key := randomToken(12)
		s := &openSession{inst: home, user: u.ID, parent: parent, started: time.Now(), seen: time.Now()}
		s.ctx, s.end = context.WithCancel(context.Background())
		f.m.opener.mu.Lock()
		defer f.m.opener.mu.Unlock()
		f.m.opener.byKey[key] = s
		return key
	}
	there, mine := open(other.cookies[cookiePlain]), open(here.cookies[cookiePlain])
	return func() (bool, bool, bool, bool) {
		f.m.opener.mu.Lock()
		defer f.m.opener.mu.Unlock()
		return f.m.sessions.get(other.cookies[cookiePlain], false) != nil, f.m.opener.byKey[there] != nil,
			f.m.sessions.get(here.cookies[cookiePlain], false) != nil, f.m.opener.byKey[mine] != nil
	}
}

func TestDisconnectingSSOEndsOtherSessions(t *testing.T) {
	f := newSSO(t)
	boss := f.local(f.boss)
	unlink := func() {
		t.Helper()
		f.fresh(f.boss)
		if w := boss.do("DELETE", "/api/sso/link", stepUpBody(nowCode())); w.Code != 200 {
			t.Fatalf("unlink: %d %s", w.Code, w.Body)
		}
	}
	// Nothing was connected: nothing to end.
	left := f.elsewhere(t, boss, f.boss)
	unlink()
	if a, b, c, d := left(); !a || !b || !c || !d {
		t.Fatal("ended without a connection", a, b, c, d)
	}

	f.goThroughLink(t, boss, f.boss, person("one", "one"))
	left = f.elsewhere(t, boss, f.boss)
	unlink()
	if a, b, c, d := left(); a || b || !c || !d {
		t.Fatal("other session, its home, this session, its home:", a, b, c, d)
	}
	if f.m.countEvents(func(e Event) bool {
		return e.Kind == kindSecurity && e.Text == "Single sign-on disconnected from the account (other sessions logged out)"
	}) != 1 {
		t.Error("not recorded")
	}
}

func TestConnectingAnotherIdentityEndsOtherSessions(t *testing.T) {
	f := newSSO(t)
	boss := f.local(f.boss)
	replaced := func(e Event) bool {
		return e.Kind == kindSecurity && strings.Contains(e.Text, "in place of another (other sessions logged out)")
	}
	f.goThroughLink(t, boss, f.boss, person("one", "one"))
	left := f.elsewhere(t, boss, f.boss)
	// The same one again is no replacement.
	f.goThroughLink(t, boss, f.boss, person("one", "one"))
	if a, b, c, d := left(); !a || !b || !c || !d || f.m.countEvents(replaced) != 0 {
		t.Fatal("ended for the same identity", a, b, c, d)
	}
	f.goThroughLink(t, boss, f.boss, person("two", "two"))
	if a, b, c, d := left(); a || b || !c || !d {
		t.Fatal("other session, its home, this session, its home:", a, b, c, d)
	}
	if f.m.countEvents(replaced) != 1 {
		t.Error("not recorded")
	}
}
