package manager

// Single sign-on through an OpenID Connect provider, such as Authentik: the
// authorization code flow with PKCE, state and nonce.
//
// An account is matched by the provider's issuer and subject only, never by a
// name or an e-mail address. An account that single sign-on made has no
// password, passkey or second factor of HassFleet's own: the provider is the
// only way in, and its groups say at every sign-in what the account is. An
// account with a password that was connected afterwards keeps its own rights.
// Connecting and disconnecting ask for its password and a code, and changing
// the password disconnects.
//
// The way back from the provider takes a while, and much can change in it. What
// it brought is only applied, in the same locked step, while single sign-on is
// still set up as it was (ssoStill) and, to connect, while the password is still
// the one that was given.
//
// What the provider says is logged here and never put into a page; the browser
// only learns one of the codes of ssoFail.

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	// Over HTTPS only the __Host- cookie counts, as for sessions. Both names
	// start as ownCookies says, so instances never see them.
	ssoCookiePlain  = "hassfleet_sso"
	ssoCookieSecure = "__Host-hassfleet-sso"

	ssoCallbackPath = "/api/sso/callback"
	ssoConfirmPath  = "/api/sso/start?purpose=confirm"

	ssoFlowLife    = 10 * time.Minute // from leaving for the provider to coming back
	ssoConfirmLife = 5 * time.Minute  // how long a confirmation counts
	ssoCacheLife   = 10 * time.Minute // of what discovery said
	ssoSkew        = time.Minute      // between the provider's clock and ours

	// Anyone may start a sign-in, so there is a limit to what is kept of them.
	maxFlows          = 2000
	maxFlowsPerSource = 50
	maxSSOFailures    = 30 // failed ways back per address, in attemptWindow

	purposeLogin   = "login"
	purposeLink    = "link"
	purposeConfirm = "confirm"

	defaultGroupsClaim = "groups"
)

// ssoScopes are always asked for.
var ssoScopes = []string{oidc.ScopeOpenID, "profile", "email"}

// ssoAlgs are the signatures that are accepted: only those made with a key of
// which HassFleet has the public half. Not HS256, and never none.
var ssoAlgs = []string{oidc.RS256, oidc.RS384, oidc.RS512, oidc.ES256, oidc.ES384, oidc.ES512,
	oidc.PS256, oidc.PS384, oidc.PS512, oidc.EdDSA}

var errSSOConfirm = errors.New("confirm it's you: sign in with your sign-in provider once more, then do this again")

// ssoProblem is what is wrong with a provider, in words an admin can act on.
// Nothing of what the provider said is in it.
type ssoProblem string

func (p ssoProblem) Error() string { return string(p) }

const problemHS256 = ssoProblem("the provider signs with HS256, which HassFleet does not accept; give it a signing key (in Authentik: choose a Signing Key on the provider)")

// ---- state ------------------------------------------------------------------

// ssoFlow is a sign-in that left for the provider. It is used once.
type ssoFlow struct {
	purpose          string
	binding          string // hash of the cookie of the browser that started it
	nonce, verifier  string
	issuer, clientID string // the settings it was started with
	session          string // the session of that browser then, if any
	userID           string // whose it is, to link and to confirm
	pwHash           string // to link: the password that was given for it
	epoch            int    // to link: see callOff
	source           string
	created          time.Time
}

// ssoProvider is what discovery said of an issuer.
type ssoProvider struct {
	oidc      *oidc.Provider
	issuer    string
	authStyle oauth2.AuthStyle
	at        time.Time
}

type ssoState struct {
	mu       sync.Mutex
	flows    map[string]*ssoFlow // by state
	provider *ssoProvider
	epochs   map[string]int // by user: how often connecting was called off
}

// epoch and callOff end what was asked for before an account was disconnected,
// also a way back that is being handled right now.
func (s *ssoState) epoch(userID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.epochs[userID]
}

func (s *ssoState) callOff(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.epochs == nil {
		s.epochs = map[string]int{}
	}
	s.epochs[userID]++
}

// add keeps a flow. Flows that are over are dropped, and when there are too
// many, the oldest of the same address or else of all.
func (s *ssoState) add(state string, f *ssoFlow) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flows == nil {
		s.flows = map[string]*ssoFlow{}
	}
	mine, oldest, oldestMine := 0, "", ""
	for k, x := range s.flows {
		if time.Since(x.created) > ssoFlowLife {
			delete(s.flows, k)
			continue
		}
		if oldest == "" || x.created.Before(s.flows[oldest].created) {
			oldest = k
		}
		if x.source == f.source {
			mine++
			if oldestMine == "" || x.created.Before(s.flows[oldestMine].created) {
				oldestMine = k
			}
		}
	}
	switch {
	case mine >= maxFlowsPerSource:
		delete(s.flows, oldestMine)
	case len(s.flows) >= maxFlows:
		delete(s.flows, oldest)
	}
	s.flows[state] = f
}

// take hands out a flow once, and only to the browser that started it.
func (s *ssoState) take(state, binding string) *ssoFlow {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.flows[state]
	if f == nil || subtle.ConstantTimeCompare([]byte(f.binding), []byte(binding)) != 1 {
		return nil
	}
	delete(s.flows, state)
	if time.Since(f.created) > ssoFlowLife {
		return nil
	}
	return f
}

func (s *ssoState) forget() { s.mu.Lock(); s.provider = nil; s.mu.Unlock() }

// ---- the provider -------------------------------------------------------------

// secureAddress tells whether secrets may go to u: HTTPS, or this machine.
func secureAddress(u *url.URL) bool {
	if u.Host == "" {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	a, err := netip.ParseAddr(u.Hostname())
	return u.Scheme == "http" && (u.Hostname() == "localhost" || err == nil && a.IsLoopback())
}

var ssoClient = &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if len(via) >= 5 || !secureAddress(r.URL) {
		return errors.New("redirect not followed")
	}
	return nil
}}

func validIssuer(s string) (string, error) {
	s = strings.TrimSpace(s)
	u, err := url.Parse(s)
	switch {
	case err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || len(s) > 500:
		return "", ssoProblem("enter the issuer address of the provider, such as https://auth.example.com/application/o/hassfleet/")
	case !secureAddress(u):
		return "", ssoProblem("the issuer must be an https:// address")
	case strings.Contains(u.Path, "/.well-known/"):
		return "", ssoProblem("enter the issuer itself, not the address of its configuration")
	}
	return s, nil
}

// discover asks an issuer what it can do, and checks that a sign-in there can
// be trusted.
func discover(issuer string) (*ssoProvider, error) {
	ctx := oidc.ClientContext(context.Background(), ssoClient)
	p, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, err
	}
	var meta struct {
		Auth        string   `json:"authorization_endpoint"`
		Token       string   `json:"token_endpoint"`
		Keys        string   `json:"jwks_uri"`
		UserInfo    string   `json:"userinfo_endpoint"`
		Algorithms  []string `json:"id_token_signing_alg_values_supported"`
		AuthMethods []string `json:"token_endpoint_auth_methods_supported"`
	}
	if err := p.Claims(&meta); err != nil {
		return nil, err
	}
	addresses := []string{meta.Auth, meta.Token, meta.Keys}
	if meta.UserInfo != "" { // optional
		addresses = append(addresses, meta.UserInfo)
	}
	for _, a := range addresses {
		if u, err := url.Parse(a); err != nil || !secureAddress(u) {
			return nil, ssoProblem("the provider names an address that is not https://; a reverse proxy in front of it may not be telling it that it uses HTTPS (X-Forwarded-Proto)")
		}
	}
	if len(meta.Algorithms) > 0 && !slices.ContainsFunc(meta.Algorithms, func(a string) bool { return slices.Contains(ssoAlgs, a) }) {
		if slices.ContainsFunc(meta.Algorithms, func(a string) bool { return strings.HasPrefix(a, "HS") }) {
			return nil, problemHS256
		}
		return nil, ssoProblem("the provider signs in a way HassFleet does not accept; let it use RS256")
	}
	if err := checkKeys(ctx, meta.Keys); err != nil {
		return nil, err
	}
	style := oauth2.AuthStyleInHeader
	if !slices.Contains(meta.AuthMethods, "client_secret_basic") && slices.Contains(meta.AuthMethods, "client_secret_post") {
		style = oauth2.AuthStyleInParams
	}
	return &ssoProvider{oidc: p, issuer: issuer, authStyle: style, at: time.Now()}, nil
}

// checkKeys wants a public key at the provider's key address. A provider
// without a signing key has none there.
func checkKeys(ctx context.Context, address string) error {
	const none = ssoProblem("the provider publishes no signing key; give it one (in Authentik: choose a Signing Key on the provider)")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	res, err := ssoClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var set struct {
		Keys []struct {
			Type string `json:"kty"`
		} `json:"keys"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&set) != nil {
		return ssoProblem("the provider's signing keys could not be read")
	}
	for _, k := range set.Keys {
		if k.Type != "" && k.Type != "oct" {
			return nil
		}
	}
	return none
}

// ssoDiscover is discover, remembered for a while when it went well.
func (m *Manager) ssoDiscover(issuer string) (*ssoProvider, error) {
	m.sso.mu.Lock()
	p := m.sso.provider
	m.sso.mu.Unlock()
	if p != nil && p.issuer == issuer && time.Since(p.at) < ssoCacheLife {
		return p, nil
	}
	p, err := discover(issuer)
	if err != nil {
		return nil, err
	}
	m.sso.mu.Lock()
	m.sso.provider = p
	m.sso.mu.Unlock()
	return p, nil
}

// whyNot words an error of discover for an admin.
func whyNot(issuer string, err error) string {
	var own ssoProblem
	var other *oidc.IssuerMismatchError
	var unknown x509.UnknownAuthorityError
	var cert *tls.CertificateVerificationError
	var unreachable *url.Error
	switch {
	case errors.As(err, &own):
		return own.Error()
	case errors.As(err, &other):
		if other.Discovered == issuer+"/" {
			return "the issuer needs a / at the end; add it"
		}
		if other.Discovered+"/" == issuer {
			return "the issuer has no / at the end; take it off"
		}
		return "the provider calls itself by another address; copy the issuer exactly as the provider shows it (behind a reverse proxy it must pass on the host name and X-Forwarded-Proto)"
	case errors.As(err, &unknown), errors.As(err, &cert):
		return "HassFleet does not trust the provider's certificate"
	case errors.As(err, &unreachable):
		return "HassFleet could not reach the provider; check the address, and that this machine can resolve and connect to it"
	case strings.HasPrefix(err.Error(), "404 "):
		return "there is no OpenID configuration below this address; copy the issuer exactly as the provider shows it"
	}
	return "this address did not answer as an OpenID Connect provider; the HassFleet log says more"
}

// ---- who it is ------------------------------------------------------------------

// ssoIdentity is what a verified ID token says.
type ssoIdentity struct {
	issuer, subject string
	username        string
	groups          []string
	authTime        time.Time // of the ID token; zero when it does not say
}

func (m *Manager) ssoOAuth(c SSOSettings, p *ssoProvider) (*oauth2.Config, error) {
	secret, err := m.store.open(c.EncSecret)
	if err != nil {
		return nil, fmt.Errorf("the stored client secret cannot be read; enter it again: %w", err)
	}
	end := p.oidc.Endpoint()
	end.AuthStyle = p.authStyle
	return &oauth2.Config{ClientID: c.ClientID, ClientSecret: secret, Endpoint: end, RedirectURL: c.callbackURL(),
		Scopes: append(slices.Clone(ssoScopes), c.ExtraScopes...)}, nil
}

// checkHeader refuses, with words of its own, the tokens that are refused
// anyway but whose reason is not clear from the library's error.
func checkHeader(token string) error {
	parts := strings.Split(token, ".")
	if len(parts) == 5 {
		return ssoProblem("the ID token is encrypted; take the Encryption Key off the provider")
	}
	var h struct {
		Alg string `json:"alg"`
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || len(parts) != 3 || json.Unmarshal(raw, &h) != nil {
		return ssoProblem("the ID token cannot be read")
	}
	if strings.HasPrefix(h.Alg, "HS") {
		return problemHS256
	}
	if !slices.Contains(ssoAlgs, h.Alg) {
		return fmt.Errorf("the ID token has the algorithm %q, which is not accepted", h.Alg)
	}
	return nil
}

// ssoIdentity trades the code for an ID token and checks it: signature,
// issuer, audience, expiry and nonce.
func (m *Manager) ssoIdentity(ctx context.Context, c SSOSettings, f *ssoFlow, code string) (*ssoIdentity, error) {
	p, err := m.ssoDiscover(c.Issuer)
	if err != nil {
		return nil, err
	}
	conf, err := m.ssoOAuth(c, p)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(oidc.ClientContext(ctx, ssoClient), 30*time.Second)
	defer cancel()
	token, err := conf.Exchange(ctx, code, oauth2.VerifierOption(f.verifier))
	if err != nil {
		return nil, fmt.Errorf("the provider did not take the code: %w", err)
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, errors.New("the provider sent no ID token")
	}
	if err := checkHeader(raw); err != nil {
		return nil, err
	}
	idt, err := p.oidc.Verifier(&oidc.Config{ClientID: c.ClientID, SupportedSigningAlgs: ssoAlgs}).Verify(ctx, raw)
	if err != nil {
		return nil, err
	}
	if subtle.ConstantTimeCompare([]byte(idt.Nonce), []byte(f.nonce)) != 1 {
		return nil, errors.New("the ID token has another nonce")
	}
	if idt.Subject == "" || len(idt.Subject) > 255 {
		return nil, errors.New("the ID token has no usable subject")
	}
	if idt.AccessTokenHash != "" {
		if err := idt.VerifyAccessToken(token.AccessToken); err != nil {
			return nil, err
		}
	}
	claims := map[string]any{}
	if err := idt.Claims(&claims); err != nil {
		return nil, err
	}
	// A token for more than this client must say it was made for this one.
	if azp, ok := claims["azp"].(string); (ok || len(idt.Audience) > 1) && azp != c.ClientID {
		return nil, errors.New("the ID token was made for another client")
	}
	// When the person signed in only counts from the signed ID token, so it is
	// read before user info is added to the claims.
	var authTime time.Time // zero when the token does not say
	if t, ok := claims["auth_time"].(float64); ok {
		authTime = time.Unix(int64(t), 0)
	}
	// Some providers keep the groups out of the ID token.
	if _, ok := claims[c.groupsClaim()]; !ok && p.oidc.UserInfoEndpoint() != "" {
		info, err := p.oidc.UserInfo(ctx, oauth2.StaticTokenSource(token))
		more := map[string]any{}
		if err == nil && info.Subject != idt.Subject {
			err = errors.New("it is about someone else")
		}
		if err == nil {
			err = info.Claims(&more)
		}
		// Going on would read as being in no group, which takes rights away.
		if err != nil {
			return nil, fmt.Errorf("the groups could not be read from user info: %w", err)
		}
		for k, v := range more {
			if _, ok := claims[k]; !ok {
				claims[k] = v
			}
		}
	}
	return &ssoIdentity{issuer: idt.Issuer, subject: idt.Subject, authTime: authTime,
		username: ssoUsername(claims, idt.Subject), groups: claimStrings(claims[c.groupsClaim()])}, nil
}

// claimStrings reads a claim that lists names; a single one may come alone.
func claimStrings(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		var out []string
		for _, e := range x {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// ssoUsername is what a new account is called. It only names the account:
// which one it is, is told by issuer and subject.
func ssoUsername(claims map[string]any, subject string) string {
	for _, key := range []string{"preferred_username", "email", "name"} {
		s, _ := claims[key].(string)
		s = cleanName(s)
		if len(s) > maxUsername {
			s = strings.TrimSpace(s[:runeStart(s, maxUsername)])
		}
		if s != "" {
			return s
		}
	}
	return "sso-" + hashToken(subject)[:12]
}

func (d *Data) userBySSO(issuer, subject string) *User {
	for _, u := range d.Users {
		if u.SSOSubject == subject && u.SSOIssuer == issuer && subject != "" {
			return u
		}
	}
	return nil
}

// canSignIn tells whether there is a way in for u.
func (d *Data) canSignIn(u *User) bool {
	return !u.disabled() && (u.PasswordHash != "" || d.SSO != nil && d.SSO.Enabled && u.SSOSubject != "" && u.SSOIssuer == d.SSO.Issuer)
}

// otherAdminCanSignIn tells whether HassFleet keeps an admin without this one.
func (d *Data) otherAdminCanSignIn(id string) bool {
	return slices.ContainsFunc(d.Users, func(u *User) bool { return u.ID != id && u.Role == "admin" && d.canSignIn(u) })
}

// otherPasswordAdmin tells whether there is an admin with a password besides
// this one. Only that way in is sure to work: HassFleet cannot know whether
// someone is still there at the provider, or whether its settings are right.
func (d *Data) otherPasswordAdmin(id string) bool {
	return slices.ContainsFunc(d.Users, func(u *User) bool { return u.ID != id && u.Role == "admin" && u.PasswordHash != "" && !u.disabled() })
}

// adminNeeded says why u, an admin, must stay one; nil when it need not.
func (d *Data) adminNeeded(u *User) error {
	switch {
	case !d.otherAdminCanSignIn(u.ID):
		return errors.New("HassFleet needs at least one admin who can sign in")
	case u.PasswordHash != "" && !u.disabled() && !d.otherPasswordAdmin(u.ID):
		return errors.New("HassFleet needs at least one admin with a password: it is the way in when single sign-on does not work")
	}
	return nil
}

// ssoRole is what the provider's groups make of someone: an admin, or the
// person of one customer. ok is false for no group that may use HassFleet, or
// those of more than one customer. Names must be written exactly.
func (d *Data) ssoRole(groups []string) (role string, access []Grant, ok bool) {
	if d.SSO != nil && d.SSO.AdminGroup != "" && slices.Contains(groups, d.SSO.AdminGroup) {
		return "admin", nil, true
	}
	var of []*Group
	for _, g := range d.Groups {
		if g.SSOGroup != "" && slices.Contains(groups, g.SSOGroup) {
			of = append(of, g)
		}
	}
	if len(of) != 1 {
		return "", nil, false
	}
	level := of[0].SSOLevel
	if level == "" {
		level = levelName[lvlView]
	}
	return roleCustomer, []Grant{{Group: of[0].ID, Level: level}}, true
}

var (
	errSSODenied    = errors.New("not in a group that may use HassFleet, or in those of more than one customer")
	errSSONameTaken = errors.New("a HassFleet account with that username already exists")
	errSSOElsewhere = errors.New("that sign-in is connected to another account")
	errSSOChanged   = errors.New("single sign-on was switched off or set up anew during the sign-in")
	errSSOCalledOff = errors.New("the password or the connection changed since connecting was asked for")
	errSSODisabled  = errors.New("that account is disabled")
)

// ssoStill tells whether single sign-on is still on, with the provider and
// client that f left for. An admin may change that while the code is traded.
func (d *Data) ssoStill(f *ssoFlow) bool {
	return d.SSO != nil && d.SSO.Enabled && d.SSO.Issuer == f.issuer && d.SSO.ClientID == f.clientID
}

// ssoAccount is what became of an account at a sign-in.
type ssoAccount struct {
	id, name, role           string
	created, changed, denied bool
	kept                     bool // an admin although the groups do not say so
}

// signInSSO finds or makes the account of id, and brings one that single
// sign-on manages up to date with the groups.
func (m *Manager) signInSSO(f *ssoFlow, id *ssoIdentity) (ssoAccount, error) {
	var out ssoAccount
	err := m.store.Update(func(d *Data) error {
		out = ssoAccount{}
		if !d.ssoStill(f) {
			return errSSOChanged
		}
		u := d.userBySSO(id.issuer, id.subject)
		if u.disabled() || u == nil && d.userBySSO(id.issuer, offMark+id.subject) != nil {
			return errSSODisabled
		}
		if u == nil {
			role, access, ok := d.ssoRole(id.groups)
			if !ok {
				return errSSODenied
			}
			if d.userByName(id.username) != nil {
				return errSSONameTaken
			}
			u = newUser(id.username, "", role)
			u.Access, u.SSOIssuer, u.SSOSubject, u.ManagedBySSO = access, id.issuer, id.subject, true
			d.Users = append(d.Users, u)
			out.created = true
		} else if u.ManagedBySSO {
			role, access, ok := d.ssoRole(id.groups)
			switch {
			case u.Role == "admin" && role != "admin" && !d.otherPasswordAdmin(u.ID):
				// A mistake in the groups must not lock everyone out.
				out.kept = true
			case !ok:
				// Without rights, so that nothing it made goes on working.
				if u.Role == "admin" {
					u.Role = "user"
				}
				if was, _ := u.customerGrant(); was != "" {
					u.LeftCustomer = was
				}
				u.Access, out.denied = nil, true
			case role != u.Role || !slices.Equal(access, u.Access):
				u.Role, u.Access, out.changed = role, access, true
			}
			d.pruneInvites(time.Now())
		}
		out.id, out.name, out.role = u.ID, u.Username, u.Role
		return nil
	})
	return out, err
}

// ---- handlers: the way there and back ---------------------------------------------

// ssoConfig is a copy of the settings; ok is false when single sign-on is off.
func (m *Manager) ssoConfig() (c SSOSettings, ok bool) {
	m.store.View(func(d *Data) {
		if d.SSO != nil {
			c = *d.SSO
		}
	})
	return c, c.Enabled && c.Issuer != "" && c.ClientID != "" && c.BaseURL != ""
}

func (c SSOSettings) callbackURL() string {
	if c.BaseURL == "" {
		return ""
	}
	return c.BaseURL + ssoCallbackPath
}

func (c SSOSettings) groupsClaim() string {
	if c.GroupsClaim == "" {
		return defaultGroupsClaim
	}
	return c.GroupsClaim
}

// ssoFail sends the browser back to the page with why: off, provider, state,
// denied, name_taken, linked_elsewhere or no_auth_time.
func ssoFail(w http.ResponseWriter, r *http.Request, code string) {
	http.Redirect(w, r, "/?sso_error="+code, http.StatusFound)
}

func logSSO(what string, err error) {
	log.Printf("single sign-on: %s: %s", what, oneLine(err.Error(), 600))
}

func ssoCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	// Lax, not Strict: the browser comes back from another site.
	c := &http.Cookie{Name: ssoCookiePlain, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: maxAge}
	if secureRequest(r) {
		c.Name, c.Secure = ssoCookieSecure, true
	}
	http.SetCookie(w, c)
}

// apiSSOStart sends the browser to the provider: to sign in, to connect the
// provider to the account that is signed in, or to confirm that it is still
// the same person.
func (m *Manager) apiSSOStart(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	c, on := m.ssoConfig()
	if !on {
		ssoFail(w, r, "off")
		return
	}
	f := &ssoFlow{purpose: r.URL.Query().Get("purpose"), issuer: c.Issuer, clientID: c.ClientID,
		source: sourceOf(clientIP(r)), created: time.Now()}
	switch f.purpose {
	case purposeLogin:
		// The session cookie does not come along on the way back.
		f.session = sessionToken(r)
	case purposeLink, purposeConfirm:
		// Only from HassFleet's own pages: an instance's address is on the
		// same site, so its pages could send the browser here too.
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
			ssoFail(w, r, "state")
			return
		}
		ss, tok := m.sessionFor(r)
		if ss == nil || ss.state != stateFull {
			ssoFail(w, r, "state")
			return
		}
		fits := false
		m.store.View(func(d *Data) {
			// Connect an account with a password; confirm one without.
			u := d.userByID(ss.userID)
			fits = u != nil && (u.PasswordHash != "") == (f.purpose == purposeLink)
		})
		if !fits {
			ssoFail(w, r, "denied")
			return
		}
		if f.purpose == purposeLink {
			// Password and code, given just before (apiSSOLink). Good once.
			asked := false
			m.sessions.with(tok, func(s *session) {
				asked, s.linkAsked = time.Since(s.linkAsked) < ssoConfirmLife, time.Time{}
				f.pwHash, f.epoch = s.linkHash, s.linkEpoch
			})
			if !asked {
				ssoFail(w, r, "state")
				return
			}
		}
		f.session, f.userID = tok, ss.userID
	default:
		ssoFail(w, r, "state")
		return
	}
	p, err := m.ssoDiscover(c.Issuer)
	var conf *oauth2.Config
	if err == nil {
		conf, err = m.ssoOAuth(c, p)
	}
	if err != nil {
		logSSO("the provider cannot be used", err)
		ssoFail(w, r, "provider")
		return
	}
	state, binding := randomToken(32), randomToken(32)
	f.binding, f.nonce, f.verifier = hashToken(binding), randomToken(32), oauth2.GenerateVerifier()
	m.sso.add(state, f)
	ssoCookie(w, r, binding, int(ssoFlowLife/time.Second))
	opts := []oauth2.AuthCodeOption{oidc.Nonce(f.nonce), oauth2.S256ChallengeOption(f.verifier)}
	if f.purpose == purposeConfirm {
		opts = append(opts, oauth2.SetAuthURLParam("prompt", "login"), oauth2.SetAuthURLParam("max_age", "0"))
	}
	http.Redirect(w, r, conf.AuthCodeURL(state, opts...), http.StatusFound)
}

// apiSSOCallback is where the provider sends the browser back to.
func (m *Manager) apiSSOCallback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	c, on := m.ssoConfig()
	if !on {
		ssoFail(w, r, "off")
		return
	}
	q := r.URL.Query()
	name := ssoCookiePlain
	if secureRequest(r) {
		name = ssoCookieSecure
	}
	var f *ssoFlow
	if cookie, err := r.Cookie(name); err == nil && cookie.Value != "" {
		f = m.sso.take(q.Get("state"), hashToken(cookie.Value))
	}
	if f == nil || f.issuer != c.Issuer || f.clientID != c.ClientID {
		log.Print("single sign-on: a way back that was not started in that browser, was used already or took too long; " +
			"if it happens every time, open HassFleet at the address set for single sign-on")
		ssoFail(w, r, "state")
		return
	}
	ssoCookie(w, r, "", -1)
	ip := clientIP(r)
	if e := q.Get("error"); e != "" {
		logSSO("the provider refused", fmt.Errorf("%q %q", trimTo(e, 100), trimTo(q.Get("error_description"), 300)))
		if e == "access_denied" {
			ssoFail(w, r, "denied")
		} else {
			ssoFail(w, r, "provider")
		}
		return
	}
	release, ok := m.sessions.reserve(limit{"sso:" + sourceOf(ip), maxSSOFailures})
	if !ok {
		ssoFail(w, r, "provider")
		return
	}
	id, err := m.ssoIdentity(r.Context(), c, f, q.Get("code"))
	if err != nil {
		logSSO("the sign-in was not accepted", err)
		m.addEvent(Event{Level: "warning", Text: "Failed single sign-on; the HassFleet log says why", IP: ip, Kind: kindSecurity, Unauth: true})
		ssoFail(w, r, "provider")
		return
	}
	release()
	switch f.purpose {
	case purposeLink:
		m.ssoLink(w, r, f, id)
	case purposeConfirm:
		m.ssoConfirm(w, r, f, id)
	default:
		m.ssoLogin(w, r, f, id)
	}
}

// ssoRefused answers a sign-in of someone the provider knows that HassFleet
// does not let in.
func (m *Manager) ssoRefused(w http.ResponseWriter, r *http.Request, id *ssoIdentity, err error) {
	code, why := "provider", ""
	switch {
	case errors.Is(err, errSSOChanged):
		m.ssoOutdated(w, r)
		return
	case errors.Is(err, errSSODenied):
		code, why = "denied", "not in a group that may use HassFleet"
	case errors.Is(err, errSSODisabled):
		code, why = "denied", "the account is disabled"
	case errors.Is(err, errSSONameTaken):
		code, why = "name_taken", "there is an account with that username already"
	default:
		logSSO("not saved", err)
		ssoFail(w, r, code)
		return
	}
	logSSO(fmt.Sprintf("refused %q (subject %q, groups %q)", id.username, id.subject, id.groups), err)
	m.addEvent(Event{Level: "warning", Text: fmt.Sprintf("Single sign-on refused for %q: %s", id.username, why), IP: clientIP(r), Kind: kindSecurity, Unauth: true})
	ssoFail(w, r, code)
}

// ssoOutdated answers a way back that the settings no longer allow.
func (m *Manager) ssoOutdated(w http.ResponseWriter, r *http.Request) {
	logSSO("nothing was done", errSSOChanged)
	if _, on := m.ssoConfig(); !on {
		ssoFail(w, r, "off")
		return
	}
	ssoFail(w, r, "state")
}

// ssoAccountFor signs id in to its account, records what that changed and ends
// what a refused one had open. ok is false when it answered the request.
func (m *Manager) ssoAccountFor(w http.ResponseWriter, r *http.Request, f *ssoFlow, id *ssoIdentity) (ssoAccount, bool) {
	a, err := m.signInSSO(f, id)
	if err != nil {
		m.ssoRefused(w, r, id, err)
		return a, false
	}
	ip := clientIP(r)
	// Unauth keeps a line out of the security log: see the refusal below.
	repeated := a.denied && !m.wrongCodes.list("sso:"+a.id, time.Now())
	note := func(level, text string) {
		m.addEvent(Event{Level: level, Text: text, User: a.name, UserID: a.id, IP: ip, Kind: kindSecurity, Unauth: repeated})
	}
	switch {
	case a.denied:
		m.dropUser(a.id, "")
		note("warning", "Single sign-on refused: no longer in a group that may use HassFleet; the account has no rights now")
		ssoFail(w, r, "denied")
		return a, false
	case a.created:
		note("info", "Account created by single sign-on ("+a.role+")")
	case a.changed:
		note("info", fmt.Sprintf("Rights of %q changed by single sign-on (%s)", a.name, a.role))
	case a.kept:
		note("warning", fmt.Sprintf("%q stays admin although the groups at the sign-in provider do not say so: there is no admin with a password", a.name))
	}
	m.sweepOpen(time.Now()) // the groups may have taken rights away
	return a, true
}

func (m *Manager) ssoLogin(w http.ResponseWriter, r *http.Request, f *ssoFlow, id *ssoIdentity) {
	a, ok := m.ssoAccountFor(w, r, f, id)
	if !ok {
		return
	}
	ip := clientIP(r)
	token, ok := m.ssoSession(f, id, a, ip)
	if !ok {
		ssoFail(w, r, "state")
		return
	}
	if f.session != "" {
		m.replaceSession(f.session, token, a.id)
	}
	setSessionCookie(w, r, token)
	m.signedIn(a.id, ip)
	m.addEvent(Event{Level: "info", Text: "Logged in with single sign-on", User: a.name, UserID: a.id, IP: ip})
	http.Redirect(w, r, "/", http.StatusFound)
}

// ssoSession signs a in, unless the account or the settings changed since
// signInSSO. It is checked while the store is locked, as newSession says: a
// change made later ends the session.
func (m *Manager) ssoSession(f *ssoFlow, id *ssoIdentity, a ssoAccount, ip string) (string, bool) {
	return m.newSessionIf(a.id, stateFull, ip, func(d *Data, u *User) bool {
		return d.ssoStill(f) && u.SSOIssuer == id.issuer && u.SSOSubject == id.subject && u.Role == a.role
	})
}

// flowSession tells whether the session a flow was started from is still
// there and signed in.
func (m *Manager) flowSession(f *ssoFlow) bool {
	ss := m.sessions.get(f.session, true)
	return ss != nil && ss.state == stateFull && ss.userID == f.userID
}

// ssoLink connects the sign-in at the provider to the account that asked.
func (m *Manager) ssoLink(w http.ResponseWriter, r *http.Request, f *ssoFlow, id *ssoIdentity) {
	if !m.flowSession(f) {
		ssoFail(w, r, "state")
		return
	}
	var name string
	replaced := false
	err := m.store.Update(func(d *Data) error {
		if !d.ssoStill(f) {
			return errSSOChanged
		}
		u := d.userByID(f.userID)
		if u == nil || u.PasswordHash == "" {
			return errSessionEnded
		}
		// The session's own password follows a change made in it, so what was
		// given to connect is compared as well.
		if u.PasswordHash != f.pwHash || m.sso.epoch(u.ID) != f.epoch {
			return errSSOCalledOff
		}
		if err := m.stillValid(f.session, u); err != nil {
			return err
		}
		if other := d.userBySSO(id.issuer, id.subject); other != nil && other != u || d.userBySSO(id.issuer, offMark+id.subject) != nil {
			return errSSOElsewhere
		}
		replaced = u.SSOSubject != "" && (u.SSOIssuer != id.issuer || u.SSOSubject != id.subject)
		u.SSOIssuer, u.SSOSubject, name = id.issuer, id.subject, u.Username
		return nil
	})
	switch {
	case errors.Is(err, errSSOChanged):
		m.ssoOutdated(w, r)
	case errors.Is(err, errSSOCalledOff):
		logSSO("not connected", err)
		ssoFail(w, r, "state")
	case errors.Is(err, errSSOElsewhere):
		logSSO("not connected", err)
		ssoFail(w, r, "linked_elsewhere")
	case errors.Is(err, errSessionEnded), errors.Is(err, errPasswordChanged):
		ssoFail(w, r, "state")
	case err != nil:
		logSSO("not saved", err)
		ssoFail(w, r, "provider")
	default:
		text := fmt.Sprintf("Single sign-on connected to the account (%q at the provider)", id.username)
		if replaced {
			// Who got in through the one before is not to stay.
			m.dropUser(f.userID, f.session)
			text = fmt.Sprintf("Single sign-on connected to the account (%q at the provider) in place of another (other sessions logged out)", id.username)
		}
		m.addEvent(Event{Level: "info", Text: text, User: name, UserID: f.userID, IP: clientIP(r), Kind: kindSecurity})
		http.Redirect(w, r, "/", http.StatusFound)
	}
}

// ssoConfirm marks the session of an account without a password as confirmed,
// which stands in for the password and code of a sensitive change.
func (m *Manager) ssoConfirm(w http.ResponseWriter, r *http.Request, f *ssoFlow, id *ssoIdentity) {
	if !m.flowSession(f) {
		ssoFail(w, r, "state")
		return
	}
	same := false
	m.store.View(func(d *Data) {
		u := d.userBySSO(id.issuer, id.subject)
		same = u != nil && u.ID == f.userID
	})
	if !same {
		log.Print("single sign-on: confirmation by someone other than the one signed in")
		ssoFail(w, r, "denied")
		return
	}
	// The provider was asked for a new sign-in with max_age=0, so it has to say
	// when that was (OpenID Connect Core, auth_time). Without it an old sign-in
	// that it simply passed on would look the same.
	if id.authTime.IsZero() {
		logSSO("not confirmed", errors.New("the ID token has no auth_time, so there is no telling whether the person signed in again; "+
			"the provider has to send it when asked with max_age (Authentik does, Dex does not)"))
		ssoFail(w, r, "no_auth_time")
		return
	}
	if id.authTime.Before(f.created.Add(-ssoSkew)) {
		logSSO("not confirmed", fmt.Errorf("the provider did not ask to sign in again: that was at %s", id.authTime.UTC().Format(time.RFC3339)))
		ssoFail(w, r, "provider")
		return
	}
	if _, ok := m.ssoAccountFor(w, r, f, id); !ok {
		return
	}
	if !m.markConfirmed(f, id) {
		ssoFail(w, r, "state")
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

// markConfirmed marks the session of f as confirmed, unless the account or the
// settings changed meanwhile.
func (m *Manager) markConfirmed(f *ssoFlow, id *ssoIdentity) (done bool) {
	m.store.View(func(d *Data) {
		u := d.userByID(f.userID)
		if u == nil || !d.ssoStill(f) || u.PasswordHash != "" || u.SSOIssuer != id.issuer || u.SSOSubject != id.subject {
			return
		}
		done = m.sessions.with(f.session, func(s *session) { s.confirmed = time.Now() })
	})
	return done
}

// apiSSOLink checks the password and a code before the provider can be
// connected: whoever is connected gets in without either. The session then may
// leave for the provider once, within ssoConfirmLife.
func (m *Manager) apiSSOLink(w http.ResponseWriter, r *http.Request) {
	var req struct{ Password, Code string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	// Read before the password is checked: whatever changes from here on calls
	// the connecting off.
	u := currentUser(r)
	var hash string
	m.store.View(func(d *Data) {
		if x := d.userByID(u.ID); x != nil {
			hash = x.PasswordHash
		}
	})
	epoch := m.sso.epoch(u.ID)
	if !m.stepUpOK(w, r, req.Password, req.Code) {
		return
	}
	m.sessions.with(u.Token, func(s *session) { s.linkAsked, s.linkHash, s.linkEpoch = time.Now(), hash, epoch })
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// apiSSOUnlink disconnects the provider from the caller's account, which then
// has only its password. The account's other sessions end: any of them may have
// come in that way.
func (m *Manager) apiSSOUnlink(w http.ResponseWriter, r *http.Request) {
	var req struct{ Password, Code string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !m.stepUpOK(w, r, req.Password, req.Code) {
		return
	}
	u := currentUser(r)
	had := false
	err := m.store.Update(func(d *Data) error {
		x := d.userByID(u.ID)
		if x == nil {
			return errSessionEnded
		}
		if x.PasswordHash == "" {
			return errNoOwnPassword
		}
		if err := m.stillValid(u.Token, x); err != nil {
			return err
		}
		had = x.SSOSubject != ""
		x.SSOIssuer, x.SSOSubject = "", ""
		m.sso.callOff(x.ID)
		return nil
	})
	switch {
	case errors.Is(err, errNoOwnPassword):
		writeErr(w, http.StatusBadRequest, "this account has no password, so single sign-on is its only way in")
	case err != nil:
		writeCredentialError(w, err)
	default:
		if had {
			m.dropUser(u.ID, u.Token)
			m.audit(r, "info", nil, "Single sign-on disconnected from the account (other sessions logged out)")
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

// ---- accounts without a password ------------------------------------------------

var errNoOwnPassword = errors.New("this account signs in with single sign-on; it has no password or second factor of its own")

// managedBySSO tells whether the account signs in only through the provider.
func (m *Manager) managedBySSO(userID string) bool {
	managed := false
	m.store.View(func(d *Data) {
		u := d.userByID(userID)
		managed = u != nil && u.ManagedBySSO
	})
	return managed
}

// ownPassword wraps a handler that gives an account a way in of its own. One
// that the provider manages may not have that: it would outlast its groups.
func (m *Manager) ownPassword(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if m.managedBySSO(currentUser(r).ID) {
			writeErr(w, http.StatusBadRequest, errNoOwnPassword.Error())
			return
		}
		h(w, r)
	}
}

// writeStepUpErr answers a sensitive change that was not confirmed, and says
// how an account without a password confirms one.
func writeStepUpErr(w http.ResponseWriter, err error) {
	out := map[string]string{"error": err.Error()}
	if errors.Is(err, errSSOConfirm) {
		out["sso_confirm"] = ssoConfirmPath
	}
	writeJSON(w, http.StatusForbidden, out)
}
