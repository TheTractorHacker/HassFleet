package manager

// Authentication: users, sessions, two-factor sign-in (TOTP with recovery
// codes), passkeys, the first-run setup code and the audit trail.
//
// Rules this file keeps (OWASP ASVS, NIST SP 800-63B):
//   - every account has a second factor; a password alone never gives access.
//     Signing in through an identity provider leaves that to the provider, and
//     an account it manages has no password here at all (sso.go)
//   - sessions end after 30 minutes idle or 12 hours, whichever comes first;
//     background refreshes do not count as activity
//   - the session token changes whenever the session gains rights
//   - changing a password, the authenticator, recovery codes or passkeys needs
//     the password and a current code again; without a password, a new sign-in
//     at the provider stands in for them. So does connecting or disconnecting
//     single sign-on, and a new password disconnects it
//   - TOTP codes can be used once; recovery codes are stored hashed (recovery.go)
//   - passkeys require user verification (PIN or biometrics) and are bound to
//     the HTTPS origin (or localhost) they were made on

import (
	"context"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"golang.org/x/crypto/bcrypt"
	"rsc.io/qr"
)

const (
	cookiePlain  = "hassfleet_session"
	cookieSecure = "__Host-hassfleet"

	idleTimeout    = 30 * time.Minute
	absTimeout     = 12 * time.Hour
	pendingTimeout = 10 * time.Minute
	bcryptCost     = 12

	// Sign-in limits, see reserve.
	attemptWindow   = 15 * time.Minute
	maxAttempts     = 10 // failed tries per address and per account
	maxAttemptsBoth = 5  // of those for one account, from one address
	// What others guess must not keep someone out who has the password. Once
	// an account had maxAttempts wrong passwords, an address still gets
	// maxAttemptsNew of its own, up to maxAttemptsAll from all together.
	maxAttemptsNew = 3
	maxAttemptsAll = 100
	// Addresses an account signed in from lately, which the last of these
	// does not hold back.
	maxKnownAddresses = 8
	maxUsername       = 40
	maxHalfSignedIn   = 10 // sessions per account that still miss a second factor
	passkeyTimeout    = 5 * time.Minute

	stateFull   = "full"   // signed in
	stateMFA    = "mfa"    // password checked, second factor missing
	stateEnroll = "enroll" // password checked, no second factor set up yet
)

// User is someone who can sign in to HassFleet.
type User struct {
	ID             string    `json:"id"`
	Username       string    `json:"username"`
	PasswordHash   string    `json:"password_hash"`
	Role           string    `json:"role"`
	TOTPSecret     string    `json:"totp_secret,omitempty"` // sealed
	TOTPLastStep   int64     `json:"totp_last_step,omitempty"`
	RecoveryHashes []string  `json:"recovery_hashes,omitempty"`
	Handle         string    `json:"handle"` // WebAuthn user handle, base64url
	Passkeys       []Passkey `json:"passkeys,omitempty"`
	Created        time.Time `json:"created"`
	Access         []Grant   `json:"access,omitempty"` // for roles "user" and "customer"
	// LeftCustomer is the customer of a customer account whose groups at the
	// sign-in provider no longer give one, so that removing that customer
	// still removes the account.
	LeftCustomer string `json:"left_customer,omitempty"`
	// An account that is connected to an identity provider: who it is there.
	// One that the provider manages has no password of its own.
	SSOIssuer    string     `json:"sso_issuer,omitempty"`
	SSOSubject   string     `json:"sso_subject,omitempty"`
	ManagedBySSO bool       `json:"managed_by_sso,omitempty"`
	LastLogin    *time.Time `json:"last_login,omitempty"`
	// KnownSources are the addresses it signed in from lately, newest first,
	// see signInAttempt.
	KnownSources []string `json:"known_sources,omitempty"`
}

// signedIn records a completed sign-in from ip.
func (m *Manager) signedIn(userID, ip string) {
	now := time.Now().UTC()
	_ = m.store.Update(func(d *Data) error {
		if u := d.userByID(userID); u != nil {
			u.LastLogin = &now
			u.rememberSource(sourceOf(ip))
		}
		return nil
	})
}

// Passkey is a WebAuthn credential of a user.
type Passkey struct {
	ID         string              `json:"id"` // base64url credential ID
	Name       string              `json:"name"`
	RPID       string              `json:"rp_id"`
	Credential webauthn.Credential `json:"credential"`
	Created    time.Time           `json:"created"`
	LastUsed   *time.Time          `json:"last_used,omitempty"`
}

func newUser(username, hash, role string) *User {
	h := make([]byte, 32)
	_, _ = rand.Read(h)
	return &User{ID: randomToken(9), Username: username, PasswordHash: hash, Role: role,
		Handle: base64.RawURLEncoding.EncodeToString(h), Created: time.Now().UTC()}
}

func (d *Data) userByID(id string) *User {
	for _, u := range d.Users {
		if u.ID == id {
			return u
		}
	}
	return nil
}

func (d *Data) userByName(name string) *User {
	for _, u := range d.Users {
		if strings.EqualFold(u.Username, name) {
			return u
		}
	}
	return nil
}

// ---- sessions ---------------------------------------------------------------

type session struct {
	userID   string
	state    string
	ip       string
	created  time.Time
	seen     time.Time
	mfaFails int

	totpPending []byte                // secret being set up
	waPending   *webauthn.SessionData // passkey registration in progress
	waConfirm   *webauthn.SessionData // passkey confirmation in progress
	unlocked    time.Time             // when password and code or a passkey were last confirmed, see confirm.go
	pwHash      string                // the password it was signed in with: see stillValid
	confirmed   time.Time             // when it was last confirmed at the sign-in provider
	linkAsked   time.Time             // when password and code were given to connect one
	linkHash    string                // the password given then
	linkEpoch   int                   // see ssoState.callOff
}

// passkeyLogin is the challenge of a passkey sign-in. Anyone may ask for one,
// so HassFleet does not keep them: the browser holds it, sealed.
type passkeyLogin struct {
	Data    webauthn.SessionData `json:"data"`
	RPID    string               `json:"rp_id"`
	Expires time.Time            `json:"expires"`
}

type sessions struct {
	mu       sync.Mutex
	byToken  map[string]*session
	failures map[string][]time.Time
	pkKey    cipher.AEAD          // seals passkey challenges; new at every start
	pkUsed   map[string]time.Time // challenges signed in with, and until when
	swept    time.Time            // when expired failures were last removed
}

func newSessions() *sessions {
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	gcm, err := newGCM(key)
	if err != nil {
		panic(err) // the key has the right length
	}
	return &sessions{byToken: map[string]*session{}, failures: map[string][]time.Time{}, pkKey: gcm, pkUsed: map[string]time.Time{}}
}

func (s *sessions) create(userID, state, ip string) string {
	t := randomToken(32)
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if state != stateFull {
		s.makeRoom(userID, now)
	}
	s.byToken[t] = &session{userID: userID, state: state, ip: ip, created: now, seen: now}
	return t
}

// makeRoom removes expired half signed-in sessions, and the oldest ones of
// userID when a new one would be too many: a right password makes one each
// time. Call with s.mu held.
func (s *sessions) makeRoom(userID string, now time.Time) {
	for {
		n, oldest := 0, ""
		for t, ss := range s.byToken {
			switch {
			case ss.state == stateFull:
			case now.Sub(ss.created) > pendingTimeout:
				delete(s.byToken, t)
			case ss.userID == userID:
				n++
				if oldest == "" || ss.created.Before(s.byToken[oldest].created) {
					oldest = t
				}
			}
		}
		if n < maxHalfSignedIn {
			return
		}
		delete(s.byToken, oldest)
	}
}

// get returns the live session for a token. touch marks user activity.
func (s *sessions) get(t string, touch bool) *session {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss := s.byToken[t]
	if ss == nil {
		return nil
	}
	now := time.Now()
	limitIdle, limitAbs := idleTimeout, absTimeout
	if ss.state != stateFull {
		limitIdle, limitAbs = pendingTimeout, pendingTimeout
	}
	if now.Sub(ss.seen) > limitIdle || now.Sub(ss.created) > limitAbs {
		delete(s.byToken, t)
		return nil
	}
	if touch {
		ss.seen = now
	}
	return ss
}

var (
	errSessionEnded    = errors.New("your sign-in ended; log in again")
	errPasswordChanged = errors.New("the password was changed meanwhile; log in again")
)

// newSession signs a user in, unless still says that what was verified no
// longer holds. A reset changes the store before it ends the user's sessions:
// creating the session while the store is locked means it is either refused
// here or ended by the reset.
func (m *Manager) newSession(userID, state, ip string, still func(u *User) bool) (token string, ok bool) {
	return m.newSessionIf(userID, state, ip, func(_ *Data, u *User) bool { return still(u) })
}

// newSessionIf is newSession for a check that needs more than the account.
func (m *Manager) newSessionIf(userID, state, ip string, still func(d *Data, u *User) bool) (token string, ok bool) {
	m.store.View(func(d *Data) {
		u := d.userByID(userID)
		if u == nil || u.disabled() || !still(d, u) {
			return
		}
		token, ok = m.sessions.create(userID, state, ip), true
		m.sessions.with(token, func(s *session) { s.pwHash = u.PasswordHash })
	})
	return token, ok
}

// samePassword is for newSession after checking or setting a password.
func samePassword(hash string) func(u *User) bool {
	return func(u *User) bool { return u.PasswordHash == hash }
}

// stillValid is checked inside every update that changes how a user signs in:
// the session that asked for it must still be there, and the password the one
// it was signed in with.
func (m *Manager) stillValid(token string, u *User) error {
	var signedInWith string
	if !m.sessions.with(token, func(s *session) { signedInWith = s.pwHash }) {
		return errSessionEnded
	}
	if u.PasswordHash != signedInWith {
		return errPasswordChanged
	}
	return nil
}

// writeCredentialError answers a change to how a user signs in that was not made.
func writeCredentialError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errSessionEnded):
		writeErr(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, errPasswordChanged):
		writeErr(w, http.StatusConflict, err.Error())
	default:
		writeNotSaved(w, err)
	}
}

// with runs fn on the session under the lock.
func (s *sessions) with(t string, fn func(ss *session)) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss := s.byToken[t]
	if ss == nil {
		return false
	}
	fn(ss)
	return true
}

// rotate replaces a token by a new one for an upgraded session.
func (s *sessions) rotate(old, state string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss := s.byToken[old]
	delete(s.byToken, old)
	if ss == nil {
		return ""
	}
	t := randomToken(32)
	now := time.Now()
	ns := &session{userID: ss.userID, state: state, ip: ss.ip, created: now, seen: now, pwHash: ss.pwHash}
	s.byToken[t] = ns
	return t
}

func (s *sessions) drop(t string) { s.mu.Lock(); delete(s.byToken, t); s.mu.Unlock() }

// dropUser ends all sessions of a user except keep, and returns how many of
// them were signed in.
func (s *sessions) dropUser(userID, keep string) (ended int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for t, ss := range s.byToken {
		if ss.userID == userID && t != keep {
			if ss.state == stateFull {
				ended++
			}
			delete(s.byToken, t)
		}
	}
	return ended
}

func (s *sessions) count(userID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, ss := range s.byToken {
		if ss.userID == userID && ss.state == stateFull {
			n++
		}
	}
	return n
}

// recent drops the failures of key that are older than the window and counts
// the rest. Call with s.mu held.
func (s *sessions) recent(key string) int {
	var keep []time.Time
	for _, t := range s.failures[key] {
		if time.Since(t) < attemptWindow {
			keep = append(keep, t)
		}
	}
	if len(keep) == 0 {
		delete(s.failures, key)
	} else {
		s.failures[key] = keep
	}
	return len(keep)
}

// sweep removes expired failures of every key, at most once a minute: most
// keys are never asked about again. Call with s.mu held.
func (s *sessions) sweep(now time.Time) {
	if now.Sub(s.swept) < time.Minute {
		return
	}
	s.swept = now
	for k := range s.failures {
		s.recent(k)
	}
}

// locked reports whether key had max failures within the window.
func (s *sessions) locked(key string, max int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.recent(key) >= max
}

func (s *sessions) fail(keys ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.sweep(now)
	for _, k := range keys {
		s.failures[k] = append(s.failures[k], now)
	}
}

type limit struct {
	key string
	max int
}

// reserve admits one try at a password or code, unless one of the limits is
// used up. The try counts as failed from now on, so that tries made at the
// same time cannot all get through; release takes it back when it was right.
func (s *sessions) reserve(limits ...limit) (release func(), ok bool) {
	return s.reserveBy(func() []limit { return limits })
}

// reserveBy is reserve with limits that depend on what was tried before: they
// are asked for with s.mu held, so that nothing is tried in between.
func (s *sessions) reserveBy(set func() []limit) (release func(), ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.sweep(now)
	limits := set()
	for _, l := range limits {
		if s.recent(l.key) >= l.max {
			return nil, false
		}
	}
	for _, l := range limits {
		s.failures[l.key] = append(s.failures[l.key], now)
	}
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, l := range limits {
			if i := slices.IndexFunc(s.failures[l.key], now.Equal); i >= 0 {
				s.failures[l.key] = slices.Delete(s.failures[l.key], i, i+1)
			}
			if len(s.failures[l.key]) == 0 {
				delete(s.failures, l.key)
			}
		}
	}, true
}

// rememberSource notes that the account signed in from source. It is kept
// with the account, so that a restart or update does not forget it.
func (u *User) rememberSource(source string) {
	list := append([]string{source}, slices.DeleteFunc(slices.Clone(u.KnownSources), func(x string) bool { return x == source })...)
	u.KnownSources = list[:min(len(list), maxKnownAddresses)]
}

// sealPasskeyLogin makes the token that carries a challenge to the browser
// and back.
func (s *sessions) sealPasskeyLogin(data *webauthn.SessionData, rpid string) (string, error) {
	raw, err := json.Marshal(passkeyLogin{Data: *data, RPID: rpid, Expires: time.Now().Add(passkeyTimeout)})
	if err != nil {
		return "", err
	}
	nonce := make([]byte, s.pkKey.NonceSize())
	_, _ = rand.Read(nonce)
	return base64.RawURLEncoding.EncodeToString(s.pkKey.Seal(nonce, nonce, raw, nil)), nil
}

// openPasskeyLogin reads such a token; nil when it is not one of this
// HassFleet or has expired.
func (s *sessions) openPasskeyLogin(t string) *passkeyLogin {
	raw, err := base64.RawURLEncoding.DecodeString(t)
	n := s.pkKey.NonceSize()
	if err != nil || len(raw) < n {
		return nil
	}
	plain, err := s.pkKey.Open(nil, raw[:n], raw[n:], nil)
	var pl passkeyLogin
	if err != nil || json.Unmarshal(plain, &pl) != nil || time.Now().After(pl.Expires) {
		return nil
	}
	return &pl
}

// usePasskeyLogin marks a challenge as signed in with; false when it already
// was. Only a right passkey gets here, so strangers cannot fill the list.
func (s *sessions) usePasskeyLogin(pl *passkeyLogin) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	// It may have expired while the answer was read, and then it may already
	// have left the list below.
	if now.After(pl.Expires) {
		return false
	}
	for c, until := range s.pkUsed {
		if now.After(until) {
			delete(s.pkUsed, c)
		}
	}
	if _, used := s.pkUsed[pl.Data.Challenge]; used {
		return false
	}
	s.pkUsed[pl.Data.Challenge] = pl.Expires
	return true
}

// lockKeysIP names an address in the sign-in limits: as on the connector port,
// an IPv6 one by its /64, see sourceOf.
func lockKeysIP(ip string) string { return "ip:" + sourceOf(ip) }

// accountKey names an account in the sign-in limit: by its ID, so that every
// spelling that reaches the account shares one count, and by the name when
// there is no such account.
func accountKey(userID, name string) string {
	if userID != "" {
		return "user:" + userID
	}
	return "name:" + strings.ToLower(name)
}

// tooManyAttempts: 10 failures per address in 15 minutes.
func (m *Manager) tooManyAttempts(ip string) bool {
	return m.sessions.locked(lockKeysIP(ip), maxAttempts)
}

// signInAttempt admits one try at the password of an account: per address and
// per account in 15 minutes, and a few for one account from one address, so
// that a single address cannot use up the tries of an account. When others
// used up those, an address that did not try much itself still gets some, and
// one the account signed in from before is not held back by them.
func (m *Manager) signInAttempt(ip, userID, name string) (release func(), ok bool) {
	s := m.sessions
	source, account := sourceOf(ip), accountKey(userID, name)
	both := account + " from " + source
	// Read first: the store is not asked with s.mu held.
	known := false
	m.store.View(func(d *Data) {
		if u := d.userByID(userID); u != nil {
			known = slices.Contains(u.KnownSources, source)
		}
	})
	return s.reserveBy(func() []limit {
		all := maxAttemptsAll
		switch {
		case known:
			all = math.MaxInt
		case s.recent(account) >= maxAttempts && s.recent(both) >= maxAttemptsNew:
			all = 0
		}
		return []limit{{lockKeysIP(ip), maxAttempts}, {account, all}, {both, maxAttemptsBoth}}
	})
}

// codeAttempt admits one try at the second factor. Only who knows the password
// gets this far, so it is counted apart from the passwords, which anyone can
// guess at, and strictly: a code is short.
func (m *Manager) codeAttempt(ip, userID string) (release func(), ok bool) {
	account := "code:" + userID
	return m.sessions.reserve(limit{lockKeysIP(ip), maxAttempts}, limit{account, maxAttempts},
		limit{account + " from " + sourceOf(ip), maxAttemptsBoth})
}

// bcryptWait is how long a request waits for its turn to hash a password. A
// variable so tests can shorten it.
var bcryptWait = 10 * time.Second

const errBusy = "HassFleet is busy checking passwords; try again in a moment"

// bcryptSlots is how many passwords are hashed at once for people who are not
// signed in: half the processors, so that the rest of HassFleet goes on.
func bcryptSlots() chan struct{} { return make(chan struct{}, max(2, runtime.NumCPU()/2)) }

// bcryptTurn waits for a free slot; done frees it again. Anyone can ask for a
// password to be hashed, and each one takes a good part of a second.
func (m *Manager) bcryptTurn(ctx context.Context) (done func(), ok bool) {
	wait := time.NewTimer(bcryptWait)
	defer wait.Stop()
	select {
	case m.bcrypting <- struct{}{}:
		return func() { <-m.bcrypting }, true
	case <-ctx.Done():
	case <-wait.C:
	}
	return nil, false
}

// ---- request helpers -----------------------------------------------------------

func secureRequest(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// sessionToken returns the token the browser sent. Over HTTPS only the __Host-
// cookie counts: pages on other names of the domain, such as an instance's, can
// set the plain one.
func sessionToken(r *http.Request) string {
	names := []string{cookieSecure, cookiePlain}
	if secureRequest(r) {
		names = names[:1]
	}
	for _, name := range names {
		if c, err := r.Cookie(name); err == nil && c.Value != "" {
			return c.Value
		}
	}
	return ""
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	name := cookiePlain
	if secureRequest(r) {
		name = cookieSecure
	}
	// The browser keeps the cookie longer than the session lasts: an instance
	// opened late in a session outlives it, and the next sign-in has to know
	// which session it replaces.
	http.SetCookie(w, &http.Cookie{Name: name, Value: token, Path: "/", HttpOnly: true,
		Secure: name == cookieSecure, SameSite: http.SameSiteStrictMode, MaxAge: int(2 * absTimeout / time.Second)})
}

func clearSessionCookies(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: cookiePlain, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	if secureRequest(r) {
		http.SetCookie(w, &http.Cookie{Name: cookieSecure, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true})
	}
}

type ctxKey int

const userKey ctxKey = 1

// reqUser is the signed-in user of a guarded request.
type reqUser struct {
	ID, Name, Role, Token string
}

func currentUser(r *http.Request) reqUser {
	u, _ := r.Context().Value(userKey).(reqUser)
	return u
}

// sessionFor returns the session and its token. Background refreshes send
// X-HassFleet-Poll and do not keep an idle session alive.
func (m *Manager) sessionFor(r *http.Request) (*session, string) {
	t := sessionToken(r)
	if t == "" {
		return nil, ""
	}
	ss := m.sessions.get(t, r.Header.Get("X-HassFleet-Poll") != "1")
	if ss == nil {
		return nil, ""
	}
	return ss, t
}

func (m *Manager) loggedIn(r *http.Request) bool {
	ss, _ := m.sessionFor(r)
	return ss != nil && ss.state == stateFull
}

// guard requires a full session, and for changes a custom header so another
// site cannot submit forms on the user's behalf. A customer gets through only
// on the routes in customerRoutes.
func (m *Manager) guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Header.Get("X-HassFleet") != "1" {
			writeErr(w, http.StatusForbidden, "missing request header")
			return
		}
		ss, tok := m.sessionFor(r)
		if ss == nil || ss.state != stateFull {
			writeErr(w, http.StatusUnauthorized, "please log in")
			return
		}
		var ru reqUser
		m.store.View(func(d *Data) {
			if u := d.userByID(ss.userID); u != nil && !u.disabled() {
				ru = reqUser{ID: u.ID, Name: u.Username, Role: u.Role, Token: tok}
			}
		})
		if ru.ID == "" {
			m.sessions.drop(tok)
			writeErr(w, http.StatusUnauthorized, "please log in")
			return
		}
		if ru.Role == roleCustomer && !customerRoutes[r.Pattern] {
			writeErr(w, http.StatusForbidden, errStaffOnly)
			return
		}
		if changeRoutes[r.Pattern] && !m.takeChange(ru.ID) {
			writeErr(w, http.StatusTooManyRequests, errTooManyChanges)
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), userKey, ru)))
		if r.Method != http.MethodGet {
			// The change may mean that someone no longer may have an instance open.
			m.sweepOpen(time.Now())
		}
	}
}

const errStaffOnly = "only your IT team can do this"

// pending allows a request from a session in one of the given states.
func (m *Manager) pending(states ...string) func(r *http.Request) (*session, string, bool) {
	return func(r *http.Request) (*session, string, bool) {
		if r.Header.Get("X-HassFleet") != "1" {
			return nil, "", false
		}
		ss, tok := m.sessionFor(r)
		if ss == nil {
			return nil, "", false
		}
		for _, st := range states {
			if ss.state == st {
				return ss, tok, true
			}
		}
		return nil, "", false
	}
}

// audit records something a person did, with who and from where. in is the
// instance it was done to, or nil.
func (m *Manager) audit(r *http.Request, level string, in *Instance, text string) {
	e := auditLine(r, level, text)
	if in != nil {
		e.Instance, e.InstID = in.Name, in.ID
	}
	m.addEvent(e)
}

// auditAsOf is audit for the answer of a home that was asked as in: the home
// may have changed customer while it was slow to answer, and what it said
// stays with the customer it was asked for.
func (m *Manager) auditAsOf(r *http.Request, level string, in Instance, text string) {
	e := auditLine(r, level, text)
	e.Instance, e.InstID, e.Customer, e.keepCustomer = in.Name, in.ID, in.Group, true
	m.addEvent(e)
}

func auditLine(r *http.Request, level, text string) Event {
	u := currentUser(r)
	return Event{Level: level, Text: text, User: u.Name, UserID: u.ID, IP: clientIP(r), Kind: auditKind(text)}
}

// auditKind marks account and access changes as security notifications.
func auditKind(text string) string {
	for _, p := range []string{"Password changed", "Passkey ", "New recovery codes", "Invite link made", "Rights of ", "Settings of customer ", "User ", "Sign-in reset link", "Single sign-on", "New connection key", "Notification settings", "Backup copies switched", "Opening through HassFleet", "Domain for opening", "Backup copy downloaded", "HassFleet's own backup", "Branding ", "Customer ", "Connector address ", "Invite link ", "Connection key revoked", "Limits changed", "Marketplace warning ", "Sessions of ", "Signed out everywhere", "Require HTTPS "} {
		if strings.HasPrefix(text, p) {
			return kindSecurity
		}
	}
	return ""
}

// ---- first-run setup code ---------------------------------------------------------

// codeAlphabet leaves out characters that look alike (0/O, 1/I/L).
const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// randomCode returns groups of 4 characters, drawn without modulo bias.
func randomCode(groups int) string {
	var sb strings.Builder
	n, buf := 0, make([]byte, 1)
	for n < groups*4 {
		_, _ = rand.Read(buf)
		if int(buf[0]) >= 256-256%len(codeAlphabet) {
			continue
		}
		if n > 0 && n%4 == 0 {
			sb.WriteByte('-')
		}
		sb.WriteByte(codeAlphabet[int(buf[0])%len(codeAlphabet)])
		n++
	}
	return sb.String()
}

func normCode(s string) string {
	s = strings.ToUpper(s)
	return strings.Map(func(r rune) rune {
		if r == '-' || r == ' ' {
			return -1
		}
		return r
	}, s)
}

// ---- TOTP (RFC 6238: SHA-1, 6 digits, 30 seconds) ----------------------------------

func totpAt(secret []byte, step int64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	mac := hmac.New(sha1.New, secret)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	v := (binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff) % 1000000
	return fmt.Sprintf("%06d", v)
}

// totpCheck accepts the current code or one step either side, never a step
// at or before lastStep (a code works once). It returns the step used.
func totpCheck(secret []byte, code string, lastStep int64, now time.Time) (int64, bool) {
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != 6 {
		return 0, false
	}
	cur := now.Unix() / 30
	for _, st := range []int64{cur - 1, cur, cur + 1} {
		if st <= lastStep {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(totpAt(secret, st)), []byte(code)) == 1 {
			return st, true
		}
	}
	return 0, false
}

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// totpURI names the install as the issuer. A colon would split the label, and
// an authenticator app may show a "+" for a space, so neither is written.
func totpURI(secret []byte, username, issuer string) string {
	if issuer = strings.TrimSpace(strings.ReplaceAll(issuer, ":", "")); issuer == "" {
		issuer = productName
	}
	label := url.PathEscape(issuer + ":" + username)
	q := url.Values{"secret": {b32.EncodeToString(secret)}, "issuer": {issuer}, "algorithm": {"SHA1"}, "digits": {"6"}, "period": {"30"}}
	return "otpauth://totp/" + label + "?" + strings.ReplaceAll(q.Encode(), "+", "%20")
}

func qrDataURI(text string) string {
	c, err := qr.Encode(text, qr.M)
	if err != nil {
		return ""
	}
	c.Scale = 6
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(c.PNG())
}

// ---- second factor checks ---------------------------------------------------------

// checkSecondFactor verifies a TOTP or recovery code for user id and saves
// the change (used step or spent recovery code).
func (m *Manager) checkSecondFactor(userID, code string) (recovery bool, left int, ok bool) {
	// Hashing a recovery code takes a while, so it is done before the data is
	// locked for everyone.
	match := ""
	if strings.Contains(code, "-") || len(normCode(code)) == 8 {
		var stored []string
		m.store.View(func(d *Data) {
			if u := d.userByID(userID); u != nil {
				stored = slices.Clone(u.RecoveryHashes)
			}
		})
		match = findRecovery(stored, code)
	}
	_ = m.store.UpdateKeep(func(d *Data) error {
		u := d.userByID(userID)
		if u == nil || u.TOTPSecret == "" {
			return errors.New("no user")
		}
		secret, err := m.store.open(u.TOTPSecret)
		if err != nil {
			return err
		}
		if st, good := totpCheck([]byte(secret), code, u.TOTPLastStep, time.Now()); good {
			u.TOTPLastStep, ok = st, true
			return nil
		}
		// Still there: it may have been used meanwhile.
		if spendRecovery(u, match) {
			ok, recovery, left = true, true, len(u.RecoveryHashes)
			return nil
		}
		return errors.New("wrong code")
	})
	return recovery, left, ok
}

// stepUp checks the password and a second-factor code again before a
// sensitive change. Answer a failure with 403: 401 tells the web page that
// the session ended.
func (m *Manager) stepUp(r *http.Request, password, code string) error {
	u := currentUser(r)
	ip := clientIP(r)
	if m.managedBySSO(u.ID) {
		confirmed := false
		m.sessions.with(u.Token, func(s *session) { confirmed = time.Since(s.confirmed) < ssoConfirmLife })
		if !confirmed {
			return errSSOConfirm
		}
		return nil
	}
	// Counted apart from signing in: wrong passwords on the login page must
	// not keep someone who is signed in from making changes.
	release, ok := m.sessions.reserve(limit{"stepup:" + u.ID, maxAttempts})
	if !ok {
		return errors.New("too many attempts; wait a few minutes")
	}
	wrong := func() error {
		m.addEvent(Event{Level: "warning", Text: "Wrong password or code for a sensitive change", User: u.Name, UserID: u.ID, IP: ip, Kind: kindSecurity})
		return errors.New("password or code is wrong")
	}
	var hash string
	m.store.View(func(d *Data) {
		if x := d.userByID(u.ID); x != nil {
			hash = x.PasswordHash
		}
	})
	if hash == "" || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return wrong()
	}
	if _, _, ok := m.checkSecondFactor(u.ID, code); !ok {
		return wrong()
	}
	release()
	return nil
}

// ---- passkeys -------------------------------------------------------------------

type waUser struct {
	u    *User
	rpid string
}

func (w waUser) WebAuthnID() []byte {
	b, _ := base64.RawURLEncoding.DecodeString(w.u.Handle)
	return b
}
func (w waUser) WebAuthnName() string        { return w.u.Username }
func (w waUser) WebAuthnDisplayName() string { return w.u.Username }
func (w waUser) WebAuthnCredentials() []webauthn.Credential {
	var out []webauthn.Credential
	for _, p := range w.u.Passkeys {
		if p.RPID == w.rpid {
			out = append(out, p.Credential)
		}
	}
	return out
}

// relyingParty returns a WebAuthn instance for the origin this request came
// from. Passkeys need HTTPS, or plain HTTP on localhost.
func (m *Manager) relyingParty(r *http.Request) (*webauthn.WebAuthn, string, error) {
	host := r.Host
	hostname := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		hostname = h
	}
	scheme := "http"
	if secureRequest(r) {
		scheme = "https"
	}
	if scheme == "http" && hostname != "localhost" {
		return nil, "", errors.New("passkeys need HTTPS: open HassFleet through its HTTPS address (for example via your reverse proxy)")
	}
	if net.ParseIP(strings.Trim(hostname, "[]")) != nil {
		return nil, "", errors.New("passkeys need a host name, not an IP address")
	}
	origin := scheme + "://" + host
	wa, err := webauthn.New(&webauthn.Config{RPDisplayName: m.brandName(), RPID: hostname, RPOrigins: []string{origin}})
	return wa, hostname, err
}

// ---- handlers: login ----------------------------------------------------------------

func (m *Manager) apiLogin(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-HassFleet") != "1" {
		writeErr(w, http.StatusForbidden, "missing request header")
		return
	}
	var req struct{ Username, Password string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	ip := clientIP(r)
	req.Username = strings.TrimSpace(req.Username)
	var id, hash, name string
	var hasTOTP, disabled bool
	m.store.View(func(d *Data) {
		if u := d.userByName(req.Username); u != nil {
			id, hash, name, hasTOTP, disabled = u.ID, u.PasswordHash, u.Username, u.TOTPSecret != "", u.disabled()
		}
	})
	// No account has a longer name; nothing is kept of what someone sends.
	if id == "" && len(req.Username) > maxUsername {
		writeErr(w, http.StatusUnauthorized, "wrong username or password")
		return
	}
	release, ok := m.signInAttempt(ip, id, req.Username)
	if !ok {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; wait a few minutes")
		return
	}
	done, ok := m.bcryptTurn(r.Context())
	if !ok {
		release() // no password was tried
		writeErr(w, http.StatusServiceUnavailable, errBusy)
		return
	}
	// Same work when there is no such account, or it is disabled, so timing
	// does not reveal usernames.
	check := []byte(hash)
	if hash == "" || disabled {
		check = m.dummyHash
	}
	wrong := bcrypt.CompareHashAndPassword(check, []byte(req.Password)) != nil
	done()
	if hash == "" || disabled || wrong {
		m.addEvent(Event{Level: "warning", Text: fmt.Sprintf("Failed login for %q", trimTo(req.Username, 40)), IP: ip, Kind: kindSecurity, Unauth: true})
		writeErr(w, http.StatusUnauthorized, "wrong username or password")
		return
	}
	release()
	state, next := stateMFA, "mfa"
	if !hasTOTP {
		state, next = stateEnroll, "enroll"
	}
	tok, ok := m.newSession(id, state, ip, samePassword(hash))
	if !ok {
		writeErr(w, http.StatusUnauthorized, "wrong username or password")
		return
	}
	if old := sessionToken(r); old != "" {
		m.replaceSession(old, tok, id)
	}
	setSessionCookie(w, r, tok)
	if state == stateEnroll {
		m.addEvent(Event{Level: "info", Text: "Password accepted; two-factor setup required", User: name, UserID: id, IP: ip})
	}
	writeJSON(w, http.StatusOK, map[string]string{"next": next})
}

func (m *Manager) apiLoginMFA(w http.ResponseWriter, r *http.Request) {
	ss, tok, ok := m.pending(stateMFA)(r)
	if !ok {
		writeErr(w, http.StatusUnauthorized, "your sign-in expired; start again")
		return
	}
	var req struct{ Code string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	ip := clientIP(r)
	var name string
	m.store.View(func(d *Data) {
		if u := d.userByID(ss.userID); u != nil {
			name = u.Username
		}
	})
	release, ok := m.codeAttempt(ip, ss.userID)
	if !ok {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; wait a few minutes")
		return
	}
	recovery, left, good := m.checkSecondFactor(ss.userID, req.Code)
	if !good {
		fails := 0
		m.sessions.with(tok, func(s *session) { s.mfaFails++; fails = s.mfaFails })
		if fails >= 5 {
			m.endSession(tok)
			clearSessionCookies(w, r)
		}
		// Who gets this far knows the password, so the first wrong code per
		// account and hour is kept with the audit trail, where strangers cannot
		// push it out; repeats cannot fill that up either.
		repeated := !m.wrongCodes.list(ss.userID, time.Now())
		m.addEvent(Event{Level: "warning", Text: "Wrong two-factor code", User: name, UserID: ss.userID, IP: ip, Kind: kindSecurity, Unauth: repeated})
		writeErr(w, http.StatusUnauthorized, "that code is not right")
		return
	}
	release()
	next := m.sessions.rotate(tok, stateFull)
	if next == "" {
		// Ended while the code was checked.
		m.endSession(tok)
		clearSessionCookies(w, r)
		writeErr(w, http.StatusUnauthorized, "your sign-in expired; start again")
		return
	}
	m.replaceSession(tok, next, ss.userID)
	setSessionCookie(w, r, next)
	m.signedIn(ss.userID, ip)
	text := "Logged in"
	if recovery {
		text = fmt.Sprintf("Logged in with a recovery code (%d left)", left)
	}
	m.addEvent(Event{Level: "info", Text: text, User: name, UserID: ss.userID, IP: ip})
	out := map[string]any{"ok": true}
	if recovery {
		out["recovery_left"] = left
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Manager) apiLogout(w http.ResponseWriter, r *http.Request) {
	// Instance pages are on the same site, so their forms send the cookie too.
	if r.Header.Get("X-HassFleet") != "1" {
		writeErr(w, http.StatusForbidden, "missing request header")
		return
	}
	if t := sessionToken(r); t != "" {
		if ss := m.sessions.get(t, false); ss != nil && ss.state == stateFull {
			var name string
			m.store.View(func(d *Data) {
				if u := d.userByID(ss.userID); u != nil {
					name = u.Username
				}
			})
			m.addEvent(Event{Level: "info", Text: "Logged out", User: name, UserID: ss.userID, IP: clientIP(r)})
		}
		m.endSession(t)
	}
	clearSessionCookies(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---- handlers: authenticator app ------------------------------------------------------

// apiTOTPBegin starts setting up an authenticator: during setup and first
// sign-in (enroll state) or, with step-up, to replace it.
func (m *Manager) apiTOTPBegin(w http.ResponseWriter, r *http.Request) {
	ss, tok, ok := m.pending(stateEnroll, stateFull)(r)
	if !ok {
		writeErr(w, http.StatusUnauthorized, "please log in")
		return
	}
	if m.managedBySSO(ss.userID) {
		writeErr(w, http.StatusBadRequest, errNoOwnPassword.Error())
		return
	}
	if ss.state == stateFull {
		var req struct{ Password, Code string }
		if err := readJSON(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		var ru reqUser
		m.store.View(func(d *Data) {
			if u := d.userByID(ss.userID); u != nil {
				ru = reqUser{ID: u.ID, Name: u.Username, Role: u.Role, Token: tok}
			}
		})
		if err := m.stepUp(r.WithContext(context.WithValue(r.Context(), userKey, ru)), req.Password, req.Code); err != nil {
			writeStepUpErr(w, err)
			return
		}
	}
	secret := make([]byte, 20)
	_, _ = rand.Read(secret)
	m.sessions.with(tok, func(s *session) { s.totpPending = secret })
	var name string
	m.store.View(func(d *Data) {
		if u := d.userByID(ss.userID); u != nil {
			name = u.Username
		}
	})
	uri := totpURI(secret, name, m.brandName())
	writeJSON(w, http.StatusOK, map[string]string{"secret": b32.EncodeToString(secret), "uri": uri, "qr": qrDataURI(uri)})
}

var errEnrolled = errors.New("two-factor sign-in was already set up for this account; log in again")

// apiTOTPConfirm checks the first code from the new authenticator, saves it,
// and returns fresh recovery codes.
func (m *Manager) apiTOTPConfirm(w http.ResponseWriter, r *http.Request) {
	ss, tok, ok := m.pending(stateEnroll, stateFull)(r)
	if !ok || ss.totpPending == nil {
		writeErr(w, http.StatusUnauthorized, "start again")
		return
	}
	var req struct{ Code string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	st, good := totpCheck(ss.totpPending, req.Code, 0, time.Now())
	if !good {
		writeErr(w, http.StatusBadRequest, "that code is not right; check the time on your phone and try the next code")
		return
	}
	sealed := m.store.seal(string(ss.totpPending))
	codes, hashes := newRecoveryCodes()
	var name string
	if err := m.store.Update(func(d *Data) error {
		u := d.userByID(ss.userID)
		if u == nil {
			return errors.New("no user")
		}
		// A sign-in from before there was an authenticator may not replace it.
		if ss.state == stateEnroll && u.TOTPSecret != "" {
			return errEnrolled
		}
		if err := m.stillValid(tok, u); err != nil {
			return err
		}
		u.TOTPSecret, u.TOTPLastStep, u.RecoveryHashes, name = sealed, st, hashes, u.Username
		return nil
	}); err != nil {
		if errors.Is(err, errPasswordChanged) {
			writeErr(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, errEnrolled) || errors.Is(err, errSessionEnded) {
			m.endSession(tok)
			clearSessionCookies(w, r)
			writeErr(w, http.StatusUnauthorized, err.Error())
			return
		}
		writeNotSaved(w, err)
		return
	}
	newTok := m.sessions.rotate(tok, stateFull)
	if newTok == "" {
		// Ended just after the authenticator was saved. The user can sign in
		// with it, but this session does not go on.
		m.endSession(tok)
		// Replacing it ends the other sessions, unless a reset has removed it
		// again since: then they are not this one's to end.
		kept := false
		m.store.View(func(d *Data) {
			u := d.userByID(ss.userID)
			kept = u != nil && u.TOTPSecret == sealed
		})
		if ss.state == stateFull && kept {
			m.dropUser(ss.userID, "")
		}
		m.addEvent(Event{Level: "info", Text: "Authenticator app set up by a sign-in that had ended", User: name, UserID: ss.userID, IP: clientIP(r), Kind: kindSecurity})
		clearSessionCookies(w, r)
		writeErr(w, http.StatusUnauthorized, "your sign-in ended; log in again with the new authenticator")
		return
	}
	setSessionCookie(w, r, newTok)
	if ss.state == stateFull {
		m.dropUser(ss.userID, newTok)
		m.addEvent(Event{Level: "info", Text: "Authenticator app replaced", User: name, UserID: ss.userID, IP: clientIP(r), Kind: kindSecurity})
	} else {
		m.replaceSession(tok, newTok, ss.userID)
		m.signedIn(ss.userID, clientIP(r))
		m.addEvent(Event{Level: "info", Text: "Two-factor sign-in set up", User: name, UserID: ss.userID, IP: clientIP(r)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
}

func (m *Manager) apiRecoveryCodes(w http.ResponseWriter, r *http.Request) {
	var req struct{ Password, Code string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := m.stepUp(r, req.Password, req.Code); err != nil {
		writeStepUpErr(w, err)
		return
	}
	codes, hashes := newRecoveryCodes()
	u := currentUser(r)
	if err := m.store.Update(func(d *Data) error {
		x := d.userByID(u.ID)
		if x == nil {
			return errSessionEnded
		}
		if err := m.stillValid(u.Token, x); err != nil {
			return err
		}
		x.RecoveryHashes = hashes
		return nil
	}); err != nil {
		writeCredentialError(w, err)
		return
	}
	m.audit(r, "info", nil, "New recovery codes made (old ones no longer work)")
	writeJSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
}

func (m *Manager) apiSecurity(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	out := map[string]any{"sessions": m.sessions.count(u.ID)}
	confirmed := false // at the sign-in provider, see stepUp
	m.sessions.with(u.Token, func(s *session) { confirmed = time.Since(s.confirmed) < ssoConfirmLife })
	m.store.View(func(d *Data) {
		x := d.userByID(u.ID)
		if x == nil {
			return
		}
		out["username"] = x.Username
		out["totp"] = x.TOTPSecret != ""
		out["recovery_left"] = len(x.RecoveryHashes)
		pks := []map[string]any{}
		for _, p := range x.Passkeys {
			pks = append(pks, map[string]any{"id": p.ID, "name": p.Name, "rp_id": p.RPID, "created": p.Created, "last_used": p.LastUsed})
		}
		out["passkeys"] = pks
		sso := map[string]any{"available": false, "label": "", "linked": x.SSOSubject != "", "has_password": x.PasswordHash != ""}
		if s := d.SSO; s != nil {
			sso["available"], sso["label"] = s.Enabled, s.Label
			// A connection to a provider that was replaced is none.
			sso["linked"] = x.SSOSubject != "" && x.SSOIssuer == s.Issuer
		}
		sso["confirmed"] = confirmed
		out["sso"] = sso
	})
	out["unlocked"] = m.justConfirmed(r)
	writeJSON(w, http.StatusOK, out)
}

func (m *Manager) apiLogoutOthers(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	// Nothing to record when there was nothing to end: anyone could fill the
	// activity log with it.
	if m.dropUser(u.ID, u.Token) > 0 {
		m.audit(r, "info", nil, "Logged out other sessions")
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Manager) apiPassword(w http.ResponseWriter, r *http.Request) {
	var req struct{ Current, Code, New string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validPassword(req.New); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := m.stepUp(r, req.Current, req.Code); err != nil {
		writeStepUpErr(w, err)
		return
	}
	nh, err := bcrypt.GenerateFromPassword([]byte(req.New), bcryptCost)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	u := currentUser(r)
	unlinked := false
	if err := m.store.Update(func(d *Data) error {
		x := d.userByID(u.ID)
		if x == nil {
			return errSessionEnded
		}
		if err := m.stillValid(u.Token, x); err != nil {
			return err
		}
		x.PasswordHash = string(nh)
		// Whoever connected it may be why the password changes.
		unlinked = x.SSOSubject != ""
		x.SSOIssuer, x.SSOSubject = "", ""
		return nil
	}); err != nil {
		writeCredentialError(w, err)
		return
	}
	// This session goes on; anything it had half set up does not.
	m.sessions.with(u.Token, func(s *session) {
		s.pwHash, s.totpPending, s.waPending, s.linkAsked = string(nh), nil, nil, time.Time{}
	})
	m.dropUser(u.ID, u.Token)
	what := "Password changed (other sessions logged out)"
	if unlinked {
		what = "Password changed (other sessions logged out, single sign-on disconnected)"
	}
	m.audit(r, "info", nil, what)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func validPassword(p string) error {
	if len(p) < 10 {
		return errors.New("use a password of at least 10 characters")
	}
	if len(p) > 72 {
		return errors.New("use a password of at most 72 characters")
	}
	return nil
}

func trimTo(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// ---- handlers: passkeys ------------------------------------------------------------

func (m *Manager) apiPasskeyRegisterBegin(w http.ResponseWriter, r *http.Request) {
	var req struct{ Password, Code string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	wa, rpid, err := m.relyingParty(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	u := currentUser(r)
	if err := m.stepUp(r, req.Password, req.Code); err != nil {
		writeStepUpErr(w, err)
		return
	}
	var wu waUser
	m.store.View(func(d *Data) {
		if x := d.userByID(u.ID); x != nil {
			cp := *x
			wu = waUser{u: &cp, rpid: rpid}
		}
	})
	if wu.u == nil {
		writeErr(w, http.StatusUnauthorized, "please log in")
		return
	}
	var exclude []protocol.CredentialDescriptor
	for _, c := range wu.WebAuthnCredentials() {
		exclude = append(exclude, c.Descriptor())
	}
	opts, data, err := wa.BeginRegistration(wu,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementRequired,
			UserVerification: protocol.VerificationRequired,
		}),
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
		webauthn.WithExclusions(exclude),
	)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	m.sessions.with(u.Token, func(s *session) { s.waPending = data })
	writeJSON(w, http.StatusOK, opts)
}

func (m *Manager) apiPasskeyRegisterFinish(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var data *webauthn.SessionData
	m.sessions.with(u.Token, func(s *session) { data, s.waPending = s.waPending, nil })
	if data == nil {
		writeErr(w, http.StatusBadRequest, "start adding the passkey again")
		return
	}
	wa, rpid, err := m.relyingParty(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var wu waUser
	m.store.View(func(d *Data) {
		if x := d.userByID(u.ID); x != nil {
			cp := *x
			wu = waUser{u: &cp, rpid: rpid}
		}
	})
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	cred, err := wa.FinishRegistration(wu, *data, r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "the passkey could not be added: "+protocolMessage(err))
		return
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		name = "Passkey"
	}
	name = trimTo(name, 60)
	if err := m.store.Update(func(d *Data) error {
		x := d.userByID(u.ID)
		if x == nil {
			return errors.New("no user")
		}
		if err := m.stillValid(u.Token, x); err != nil {
			return err
		}
		x.Passkeys = append(x.Passkeys, Passkey{ID: base64.RawURLEncoding.EncodeToString(cred.ID), Name: name, RPID: rpid, Credential: *cred, Created: time.Now().UTC()})
		return nil
	}); err != nil {
		writeCredentialError(w, err)
		return
	}
	m.audit(r, "info", nil, fmt.Sprintf("Passkey %q added for %s", name, rpid))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Manager) apiPasskeyDelete(w http.ResponseWriter, r *http.Request) {
	var req struct{ Password, Code string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := m.stepUp(r, req.Password, req.Code); err != nil {
		writeStepUpErr(w, err)
		return
	}
	u, id := currentUser(r), r.PathValue("id")
	var name string
	err := m.store.Update(func(d *Data) error {
		x := d.userByID(u.ID)
		if x == nil {
			return errors.New("no user")
		}
		for i, p := range x.Passkeys {
			if p.ID == id {
				name = p.Name
				x.Passkeys = append(x.Passkeys[:i:i], x.Passkeys[i+1:]...)
				return nil
			}
		}
		return errors.New("not found")
	})
	if name == "" {
		writeErr(w, http.StatusNotFound, "unknown passkey")
		return
	}
	if err != nil {
		writeNotSaved(w, err)
		return
	}
	m.audit(r, "info", nil, fmt.Sprintf("Passkey %q removed", name))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Manager) apiPasskeyLoginBegin(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-HassFleet") != "1" {
		writeErr(w, http.StatusForbidden, "missing request header")
		return
	}
	if m.tooManyAttempts(clientIP(r)) {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; wait a few minutes")
		return
	}
	wa, rpid, err := m.relyingParty(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	opts, data, err := wa.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	token, err := m.sessions.sealPasskeyLogin(data, rpid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "options": opts})
}

func (m *Manager) apiPasskeyLoginFinish(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-HassFleet") != "1" {
		writeErr(w, http.StatusForbidden, "missing request header")
		return
	}
	ip := clientIP(r)
	if m.tooManyAttempts(ip) {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; wait a few minutes")
		return
	}
	pl := m.sessions.openPasskeyLogin(r.URL.Query().Get("token"))
	if pl == nil {
		writeErr(w, http.StatusBadRequest, "the sign-in expired; try again")
		return
	}
	wa, rpid, err := m.relyingParty(r)
	if err != nil || rpid != pl.RPID {
		writeErr(w, http.StatusBadRequest, "passkeys are not available on this address")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var userID, name string
	handler := func(rawID, userHandle []byte) (webauthn.User, error) {
		var found waUser
		m.store.View(func(d *Data) {
			h := base64.RawURLEncoding.EncodeToString(userHandle)
			for _, u := range d.Users {
				if subtle.ConstantTimeCompare([]byte(u.Handle), []byte(h)) == 1 {
					cp := *u
					found = waUser{u: &cp, rpid: rpid}
				}
			}
		})
		if found.u == nil {
			return nil, errors.New("unknown passkey")
		}
		userID, name = found.u.ID, found.u.Username
		return found, nil
	}
	cred, err := wa.FinishDiscoverableLogin(handler, pl.Data, r)
	if err != nil || cred == nil {
		m.sessions.fail(lockKeysIP(ip))
		m.addEvent(Event{Level: "warning", Text: "Failed passkey sign-in", IP: ip, Kind: kindSecurity, Unauth: true})
		writeErr(w, http.StatusUnauthorized, "the passkey was not accepted")
		return
	}
	if !m.sessions.usePasskeyLogin(pl) {
		writeErr(w, http.StatusBadRequest, "the sign-in expired; try again")
		return
	}
	if cred.Authenticator.CloneWarning {
		m.sessions.fail(lockKeysIP(ip))
		// Whoever holds the passkey can repeat this: as with wrong codes, one
		// per account and hour goes to the security log.
		repeated := !m.wrongCodes.list("passkey:"+userID, time.Now())
		m.addEvent(Event{Level: "error", Text: "Passkey refused: its counter went backwards (possible copy)", User: name, UserID: userID, IP: ip, Kind: kindSecurity, Unauth: repeated})
		writeErr(w, http.StatusUnauthorized, "the passkey was not accepted")
		return
	}
	now := time.Now().UTC()
	id := base64.RawURLEncoding.EncodeToString(cred.ID)
	_ = m.store.UpdateKeep(func(d *Data) error {
		if u := d.userByID(userID); u != nil {
			for i := range u.Passkeys {
				if u.Passkeys[i].ID == id {
					u.Passkeys[i].Credential.Authenticator = cred.Authenticator
					u.Passkeys[i].LastUsed = &now
				}
			}
		}
		return nil
	})
	// The passkey must still be theirs: a reset removes it.
	next, ok := m.newSession(userID, stateFull, ip, func(u *User) bool {
		return !u.ManagedBySSO && slices.ContainsFunc(u.Passkeys, func(p Passkey) bool { return p.ID == id })
	})
	if !ok {
		writeErr(w, http.StatusUnauthorized, "the passkey was not accepted")
		return
	}
	if old := sessionToken(r); old != "" {
		m.replaceSession(old, next, userID)
	}
	setSessionCookie(w, r, next)
	m.signedIn(userID, ip)
	m.addEvent(Event{Level: "info", Text: "Logged in with a passkey", User: name, UserID: userID, IP: ip})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func protocolMessage(err error) string {
	var pe *protocol.Error
	if errors.As(err, &pe) && pe.Details != "" {
		return pe.Details
	}
	return err.Error()
}
