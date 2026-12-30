package manager

import (
	"bytes"
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/wsconn"
)

//go:embed web
var webFS embed.FS

// ---- helpers ------------------------------------------------------------

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func readJSON(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return errors.New("invalid request")
	}
	return nil
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// writeNotSaved answers a change that could not be written to disk.
func writeNotSaved(w http.ResponseWriter, err error) {
	log.Printf("not saved: %v", err)
	writeErr(w, http.StatusInternalServerError, "HassFleet could not save this, so nothing changed. Check that its data folder is writable and has free space")
}

// writeActionErr answers an action on an instance that did not work. What Home
// Assistant or the connector said can name addresses; a customer is not told.
func writeActionErr(w http.ResponseWriter, r *http.Request, err error) {
	msg := err.Error()
	var from outsideError
	if currentUser(r).Role == roleCustomer && errors.As(err, &from) {
		log.Printf("action of a customer failed: %q", msg)
		msg = "Home Assistant did not do this; ask your IT team"
	}
	writeErr(w, http.StatusBadRequest, redact(msg))
}

// ---- HTTP server --------------------------------------------------------

func (m *Manager) serveHTTP() error {
	srv := &http.Server{Addr: m.cfg.HTTPAddr, Handler: m.Handler(), ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 120 * time.Second, MaxHeaderBytes: 1 << 16}
	return srv.ListenAndServe()
}

// Handler returns the dashboard and API handler.
// staticTag changes each time HassFleet starts, so a new program never
// serves files the browser kept from the one before.
var staticTag = strconv.FormatInt(time.Now().UnixNano(), 36)

func (m *Manager) Handler() http.Handler {
	mux := http.NewServeMux()
	for _, rt := range m.routes() {
		mux.HandleFunc(rt.pattern, rt.handler)
	}
	return m.clientAddress(m.byHost(securityHeaders(m.httpsOnly(mux))))
}

// route is one pattern of the dashboard's mux.
type route struct {
	pattern string
	handler http.HandlerFunc
}

// routes is every route there is. What a signed-in customer may call of them
// is in customerRoutes; a test wants a decision on each.
func (m *Manager) routes() []route {
	static, _ := fs.Sub(webFS, "web")
	files := http.FileServer(http.FS(static))
	index := template.Must(template.ParseFS(static, "index.html"))
	page := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !strings.Contains(r.URL.Path, ".") {
			r.URL.Path = "/"
		}
		// The browser checks with HassFleet before it uses a stored copy, so
		// the page is never older than the running program.
		w.Header().Set("Cache-Control", "no-cache")
		if r.URL.Path == "/" {
			m.serveIndex(w, r, index)
			return
		}
		w.Header().Set("ETag", `"`+staticTag+r.URL.Path+`"`)
		files.ServeHTTP(w, r)
	}

	return []route{
		{"GET /", page},
		{"GET /brand.css", m.serveBrandCSS},
		{"GET /brand/logo.png", m.serveBrandLogo},
		{"GET /brand/icon.svg", m.serveBrandIcon},
		{"GET /api/state", m.apiState},
		{"POST /api/setup/admin", m.apiSetupAdmin},
		{"POST /api/setup/restore", m.apiSetupRestore},
		{"POST /api/login", m.apiLogin},
		{"POST /api/login/mfa", m.apiLoginMFA},
		{"POST /api/login/passkey/begin", m.apiPasskeyLoginBegin},
		{"POST /api/login/passkey/finish", m.apiPasskeyLoginFinish},
		{"POST /api/logout", m.apiLogout},
		{"POST /api/2fa/begin", m.apiTOTPBegin},
		{"POST /api/2fa/confirm", m.apiTOTPConfirm},

		{"GET /api/sso/start", m.apiSSOStart},
		{"GET /api/sso/callback", m.apiSSOCallback},
		{"POST /api/sso/link", m.guard(m.ownPassword(m.apiSSOLink))},
		{"DELETE /api/sso/link", m.guard(m.ownPassword(m.apiSSOUnlink))},
		{"GET /api/settings/sso", m.admin(m.apiGetSSO)},
		{"PUT /api/settings/sso", m.admin(m.apiPutSSO)},
		{"POST /api/settings/sso/test", m.admin(m.apiTestSSO)},

		{"GET /api/security", m.guard(m.apiSecurity)},
		{"POST /api/security/recovery", m.guard(m.ownPassword(m.apiRecoveryCodes))},
		{"POST /api/security/logout-others", m.guard(m.apiLogoutOthers)},
		{"POST /api/security/logout-all", m.guard(m.apiLogoutAll)},
		{"POST /api/security/confirm", m.guard(m.apiConfirm)},
		{"POST /api/security/confirm/passkey/begin", m.guard(m.apiConfirmPasskeyBegin)},
		{"POST /api/security/confirm/passkey/finish", m.guard(m.apiConfirmPasskeyFinish)},
		{"POST /api/passkeys/begin", m.guard(m.ownPassword(m.apiPasskeyRegisterBegin))},
		{"POST /api/passkeys/finish", m.guard(m.ownPassword(m.apiPasskeyRegisterFinish))},
		{"DELETE /api/passkeys/{id}", m.guard(m.apiPasskeyDelete)},

		{"POST /api/invite/check", m.apiInviteCheck},
		{"POST /api/invite/accept", m.apiInviteAccept},

		{"POST /api/setup/address", m.admin(m.apiSetupAddress)},
		{"POST /api/setup/finish", m.admin(m.apiSetupFinish)},
		{"GET /api/settings", m.guard(m.apiGetSettings)},
		{"PUT /api/settings", m.admin(m.apiPutSettings)},
		{"PUT /api/settings/open", m.admin(m.apiOpenDomain)},
		{"PUT /api/settings/https", m.admin(m.apiPutHTTPS)},
		{"POST /api/self-backup", m.admin(m.apiSelfBackup)},
		{"GET /api/settings/brand", m.admin(m.apiGetBrand)},
		{"PUT /api/settings/brand", m.admin(m.apiPutBrand)},
		{"DELETE /api/settings/brand", m.admin(m.apiResetBrand)},
		{"GET /api/settings/brand/preview", m.admin(m.apiBrandPreview)},
		{"GET /api/notify", m.admin(m.apiGetNotify)},
		{"PUT /api/notify", m.admin(m.apiPutNotify)},
		{"POST /api/notify/test", m.admin(m.apiTestNotify)},
		{"PUT /api/notify/weekly", m.admin(m.apiPutWeekly)},
		{"POST /api/notify/weekly", m.admin(m.apiSendWeekly)},
		{"GET /api/notify/services", m.admin(m.apiNotifyServices)},

		{"GET /api/users", m.admin(m.apiListUsers)},
		{"PATCH /api/users/{id}", m.admin(m.apiUpdateUser)},
		{"DELETE /api/users/{id}", m.admin(m.apiDeleteUser)},
		{"POST /api/users/{id}/reset", m.admin(m.apiResetUser)},
		{"PUT /api/users/{id}/disabled", m.admin(m.apiDisableUser)},
		{"POST /api/users/{id}/logout", m.admin(m.apiEndSessions)},
		{"POST /api/invites", m.admin(m.apiCreateInvite)},
		{"DELETE /api/invites/{id}", m.admin(m.apiDeleteInvite)},
		{"GET /api/groups", m.guard(m.apiListGroups)},
		{"POST /api/groups", m.admin(m.apiAddGroup)},
		{"PATCH /api/groups/{id}", m.admin(m.apiRenameGroup)},
		{"DELETE /api/groups/{id}", m.admin(m.apiDeleteGroup)},
		{"GET /api/groups/{id}/export", m.admin(m.apiExportGroup)},
		{"POST /api/password", m.guard(m.ownPassword(m.apiPassword))},
		{"GET /api/events", m.guard(m.apiEvents)},
		{"GET /api/security-log", m.admin(m.apiSecurityLog)},

		{"GET /api/instances", m.guard(m.apiListInstances)},
		{"POST /api/instances", m.guard(m.apiAddInstance)},
		{"GET /api/instances/{id}", m.guard(m.apiGetInstance)},
		{"PATCH /api/instances/{id}", m.guard(m.apiRenameInstance)},
		{"POST /api/instances/{id}/skip", m.guard(m.apiSkip)},
		{"PUT /api/instances/{id}/token", m.guard(m.apiInstanceToken)},
		{"POST /api/instances/{id}/restart", m.guard(m.apiRestart)},
		{"POST /api/restart", m.guard(m.apiRestartMany)},
		{"POST /api/instances/{id}/backup", m.guard(m.apiBackup)},
		{"POST /api/backup", m.guard(m.apiBackupMany)},
		{"PUT /api/instances/{id}/copy-backups", m.guard(m.apiCopyBackups)},
		{"GET /api/instances/{id}/copies/{backup}", m.guard(m.apiDownloadCopy)},
		{"GET /api/instances/{id}/logs", m.guard(m.apiLogs)},
		{"GET /api/instances/{id}/history", m.guard(m.apiHistory)},
		{"POST /api/instances/{id}/open", m.guard(m.apiOpen)},
		{"PUT /api/instances/{id}/open", m.guard(m.apiOpenSwitch)},
		{"DELETE /api/instances/{id}/open", m.guard(m.apiOpenClose)},
		{"DELETE /api/instances/{id}", m.guard(m.apiDeleteInstance)},
		{"POST /api/instances/{id}/key", m.guard(m.apiNewKey)},
		{"POST /api/instances/{id}/revoke", m.guard(m.apiRevokeKey)},
		{"POST /api/instances/{id}/refresh", m.guard(m.apiRefresh)},
		{"POST /api/instances/{id}/install", m.guard(m.apiInstall)},
		{"POST /api/marketplace/accept", m.guard(m.apiAcceptMarketplace)},

		{"GET " + wsconn.Path, m.serveConnect},
	}
}

// serveIndex writes index.html with the install's name, icon and header colour,
// so that the page never shows another first.
func (m *Manager) serveIndex(w http.ResponseWriter, r *http.Request, index *template.Template) {
	s := m.theBrand()
	head := stdHead
	if c, ok := s.light["--head"]; ok {
		head = c
	}
	icon, kind := s.iconURL()
	var b bytes.Buffer
	if err := index.Execute(&b, struct{ Name, Theme, Icon, IconType, Rev string }{s.name(), head, icon, kind, s.rev}); err != nil {
		writeErr(w, http.StatusInternalServerError, "the page could not be made")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("ETag", `"`+staticTag+"/"+s.rev+`"`)
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(b.Bytes()))
}

// securityHeaders adds browser protections to every response.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; object-src 'none'")
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		if secureRequest(r) {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

// ---- setup & login ------------------------------------------------------

func (m *Manager) apiState(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"version": m.cfg.Version}
	// Nothing about anyone over a connection that is not to be used.
	if m.refusedPlain(r) {
		out["brand"], out["https_required"] = m.theBrand().publicBrand(), true
		writeJSON(w, http.StatusOK, out)
		return
	}
	out["secure"] = secureRequest(r)
	m.store.View(func(d *Data) {
		out["setup_done"] = d.SetupDone
		out["setup_step"] = d.SetupStep
		out["has_admin"] = len(d.Users) > 0
	})
	ss, _ := m.sessionFor(r)
	in := ss != nil && ss.state == stateFull
	out["logged_in"] = in
	brand := m.theBrand()
	out["brand"] = brand.publicBrand()
	if c := brand.support(); in && c != nil {
		out["support"] = c
	}
	sso := map[string]any{"enabled": false, "label": ""}
	customer := false
	m.store.View(func(d *Data) {
		if s := d.SSO; s != nil {
			sso["enabled"], sso["label"] = s.Enabled, s.Label
		}
		if ss == nil {
			return
		}
		if u := d.userByID(ss.userID); u != nil {
			user := map[string]any{"username": u.Username, "role": u.Role}
			if via := m.untrustedForwarder(r); via != "" && in && u.Role == "admin" {
				out["untrusted_proxy"] = via
			}
			customer = u.Role == roleCustomer
			if id, lv := u.customerGrant(); d.group(id) != nil {
				user["customer"] = map[string]string{"id": id, "name": d.group(id).Name}
				user["level"] = levelName[lv]
			}
			out["user"] = user
		}
	})
	out["sso"] = sso
	if ss != nil {
		out["auth_state"] = ss.state
	}
	// How connectors reach HassFleet is for staff.
	if in && !customer {
		m.store.View(func(d *Data) { out["public_address"] = d.PublicAddress })
		out["fingerprint"] = m.identity.Load().fingerprint
		_, port, _ := net.SplitHostPort(m.cfg.ControlAddr)
		out["control_port"] = port
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Manager) apiSetupAdmin(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-HassFleet") != "1" {
		writeErr(w, http.StatusForbidden, "missing request header")
		return
	}
	var req struct {
		SetupCode string `json:"setup_code"`
		Username  string `json:"username"`
		Password  string `json:"password"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	ip := clientIP(r)
	if m.tooManyAttempts(ip) {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; wait a few minutes")
		return
	}
	if m.setupCode == "" || subtle.ConstantTimeCompare([]byte(normCode(req.SetupCode)), []byte(normCode(m.setupCode))) != 1 {
		m.sessions.fail(lockKeysIP(ip))
		writeErr(w, http.StatusUnauthorized, "the setup code is not right; find it in the HassFleet log")
		return
	}
	username, err := validUsername(req.Username)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Username = username
	if err := validPassword(req.Password); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var u *User
	err = m.store.Update(func(d *Data) error {
		if len(d.Users) > 0 {
			return errors.New("an account already exists; log in instead")
		}
		u = newUser(req.Username, string(hash), "admin")
		d.Users, d.SetupStep = []*User{u}, 1
		return nil
	})
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	m.setupCode = ""
	token, ok := m.newSession(u.ID, stateEnroll, ip, samePassword(string(hash)))
	if !ok {
		writeErr(w, http.StatusConflict, "the account was changed meanwhile; log in")
		return
	}
	setSessionCookie(w, r, token)
	m.addEvent(Event{Level: "info", Text: "Admin account created", User: u.Username, UserID: u.ID, IP: ip})
	writeJSON(w, http.StatusOK, map[string]string{"next": "enroll"})
}

// validAddress cleans up the address connectors dial. A missing port gets
// defaultPort, and a pasted URL loses its path. https:// in front means that
// connectors come in through a web proxy and is kept; any other scheme is
// dropped.
func validAddress(a, defaultPort string) (string, error) {
	a = strings.TrimSpace(a)
	web := len(a) > 8 && strings.EqualFold(a[:8], "https://")
	if web {
		a, defaultPort = a[8:], ""
	}
	a = strings.TrimPrefix(strings.TrimPrefix(a, "https://"), "http://")
	if i := strings.IndexAny(a, "/?#"); i >= 0 {
		a = a[:i]
	}
	if web {
		u, err := url.Parse("https://" + a)
		if err != nil || u.Host != a || u.User != nil || u.Hostname() == "" || strings.ContainsAny(a, " \t") {
			return "", errors.New("enter a web address, e.g. https://hassfleet.example.com")
		}
		return "https://" + a, nil
	}
	if a == "" {
		return "", errors.New("enter a domain or IP address, e.g. hassfleet.example.com")
	}
	if _, _, err := net.SplitHostPort(a); err != nil && defaultPort != "" {
		a = net.JoinHostPort(strings.Trim(a, "[]"), defaultPort)
	}
	host, port, err := net.SplitHostPort(a)
	if err != nil || host == "" || port == "" || strings.ContainsAny(host, " \t") {
		return "", errors.New("enter a domain or IP address, optionally with a port, e.g. hassfleet.example.com:7443")
	}
	return a, nil
}

func (m *Manager) controlPort() string {
	_, port, _ := net.SplitHostPort(m.cfg.ControlAddr)
	return port
}

func (m *Manager) apiSetupAddress(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PublicAddress  string `json:"public_address"`
		Password, Code string
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	addr, err := validAddress(req.PublicAddress, m.controlPort())
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	changed := false
	ok, err := m.updateConfirmed(w, r, req.Password, req.Code, func(d *Data, may bool) error {
		// Part of the setup the first time round.
		if d.SetupDone && d.PublicAddress != addr && !may {
			return errUnconfirmed
		}
		changed, d.PublicAddress = d.PublicAddress != addr, addr
		if d.SetupStep < 2 {
			d.SetupStep = 2
		}
		return nil
	})
	if !ok {
		return
	}
	if err != nil {
		writeNotSaved(w, err)
		return
	}
	if changed {
		m.audit(r, "info", nil, "Connector address set to "+addr)
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Manager) apiSetupFinish(w http.ResponseWriter, r *http.Request) {
	if err := m.store.Update(func(d *Data) error { d.SetupDone, d.SetupStep = true, 3; return nil }); err != nil {
		writeNotSaved(w, err)
		return
	}
	m.audit(r, "info", nil, "Setup finished")
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Manager) apiGetSettings(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"version": m.cfg.Version, "username": currentUser(r).Name}
	if m.isAdmin(r) {
		out["fingerprint"] = m.identity.Load().fingerprint
		out["require_https"] = m.httpsRequired()
		out["require_https_env"] = m.cfg.RequireHTTPS != ""
		out["secure"] = secureRequest(r)
		m.store.View(func(d *Data) {
			out["public_address"] = d.PublicAddress
			out["poll_seconds"] = d.PollSeconds
			out["backup_days"] = d.BackupDays
			out["keep_copies"] = d.KeepCopies
			out["self_backup_at"] = d.SelfBackupAt
			out["limits"] = d.limits()
			out["encrypted_copies_only"] = d.EncryptedCopiesOnly
			out["open_domain"] = d.OpenDomain
			out["open_tidy_cookies"] = d.OpenTidyCookies
			out["open_domain_shares"] = dashboardSharing(d, d.OpenDomain, r.Host)
			if d.OpenDomain != "" {
				out["open_test"] = openAddress(d.OpenDomain, openTestName) + openPath + "test"
			}
		})
		count, plain, size := 0, 0, int64(0)
		m.mu.Lock()
		for _, list := range m.copies {
			for _, c := range list {
				count, size = count+1, size+c.Size
				if !c.Protected {
					plain++
				}
			}
		}
		m.mu.Unlock()
		out["copies"], out["copies_size"], out["copies_plain"] = count, size, plain
		if free, total, err := diskSpace(m.cfg.DataDir); err == nil {
			out["disk_free"], out["disk_total"] = free, total
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Manager) apiPutSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PublicAddress string `json:"public_address"`
		PollSeconds   int    `json:"poll_seconds"`
		BackupDays    int    `json:"backup_days"`
		KeepCopies    int    `json:"keep_copies"`
		// Left out: stays as it is.
		CopyGBHome          *int  `json:"copy_gb_home"`
		CopyGBCustomer      *int  `json:"copy_gb_customer"`
		HomesPerCustomer    *int  `json:"homes_per_customer"`
		DirectPerCustomer   *int  `json:"direct_per_customer"`
		EncryptedCopiesOnly *bool `json:"encrypted_copies_only"`
		// To confirm a change of the connector address, or fewer copies.
		Password, Code string
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	addr, err := validAddress(req.PublicAddress, m.controlPort())
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.PollSeconds < 30 || req.PollSeconds > 3600 {
		writeErr(w, http.StatusBadRequest, "check interval must be between 30 and 3600 seconds")
		return
	}
	if req.BackupDays < 1 || req.BackupDays > 90 {
		writeErr(w, http.StatusBadRequest, "backup warning must be between 1 and 90 days")
		return
	}
	if req.KeepCopies == 0 {
		req.KeepCopies = m.keepCopies()
	}
	if req.KeepCopies < 1 || req.KeepCopies > maxKeepCopies {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("keep between 1 and %d backup copies per home", maxKeepCopies))
		return
	}
	between := func(v *int, low, high int) bool { return v == nil || *v >= low && *v <= high }
	if !between(req.CopyGBHome, 1, maxCopyGB) || !between(req.CopyGBCustomer, 1, maxCopyGB) {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("space for copies must be between 1 and %d GB", maxCopyGB))
		return
	}
	if !between(req.HomesPerCustomer, 0, maxHomes) || !between(req.DirectPerCustomer, 0, maxHomes) {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("the number of homes per customer must be between 0 and %d", maxHomes))
		return
	}
	var limited []string // what of the limits changed
	moved := false       // the connector address changed
	ok, err := m.updateConfirmed(w, r, req.Password, req.Code, func(d *Data, may bool) error {
		limited, moved = nil, d.PublicAddress != addr
		// Fewer copies to keep removes some for good, as for one customer.
		if (moved && d.SetupDone || req.KeepCopies < d.keepCopiesFor("")) && !may {
			return errUnconfirmed
		}
		d.PublicAddress, d.PollSeconds, d.BackupDays, d.KeepCopies = addr, req.PollSeconds, req.BackupDays, req.KeepCopies
		was, only := d.limits(), d.EncryptedCopiesOnly
		if v := req.CopyGBHome; v != nil && *v != was.CopyGBHome {
			d.CopyGBHome = *v
		}
		if v := req.CopyGBCustomer; v != nil && *v != was.CopyGBCustomer {
			d.CopyGBCustomer = *v
		}
		if v := req.HomesPerCustomer; v != nil && *v != was.HomesPerCustomer {
			d.HomesPerCustomer = v
		}
		if v := req.DirectPerCustomer; v != nil && *v != was.DirectPerCustomer {
			d.DirectPerCustomer = v
		}
		if v := req.EncryptedCopiesOnly; v != nil {
			d.EncryptedCopiesOnly = *v
		}
		if now := d.limits(); now != was {
			limited = append(limited, fmt.Sprintf("copies up to %d GB per home and %d GB per customer, staff add up to %d homes per customer (%d direct)",
				now.CopyGBHome, now.CopyGBCustomer, now.HomesPerCustomer, now.DirectPerCustomer))
		}
		if d.EncryptedCopiesOnly != only {
			state := "off"
			if d.EncryptedCopiesOnly {
				state = "on"
			}
			limited = append(limited, "only encrypted backup copies switched "+state)
		}
		return nil
	})
	if !ok {
		return
	}
	if err != nil {
		writeNotSaved(w, err)
		return
	}
	m.pruneCopies(req.KeepCopies)
	if moved {
		m.audit(r, "info", nil, "Connector address set to "+addr)
	}
	m.audit(r, "info", nil, fmt.Sprintf("Settings changed: connector address %s, check every %ds, backup warning after %d days, keep %d backup copies", addr, req.PollSeconds, req.BackupDays, req.KeepCopies))
	if len(limited) > 0 {
		m.audit(r, "info", nil, "Limits changed: "+strings.Join(limited, "; "))
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Manager) apiEvents(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	if u.Role == roleCustomer {
		writeJSON(w, http.StatusOK, m.customerEvents(u.ID))
		return
	}
	// The homes the caller sees, and what of each was another customer's.
	type seen struct {
		group  string
		hidden []span
	}
	visible := map[string]seen{}
	rights, everyCustomer := map[string]bool{}, false
	if u.Role != "admin" {
		m.store.View(func(d *Data) {
			me := d.userByID(u.ID)
			for _, in := range d.Instances {
				if d.level(me, in) > lvlNone {
					visible[in.ID] = seen{in.Group, d.hiddenTimes(me, in)}
				}
			}
			for _, g := range d.Groups {
				rights[g.ID] = d.groupLevel(me, g.ID) > lvlNone
			}
			everyCustomer = me != nil && slices.ContainsFunc(me.Access, func(g Grant) bool { return g.All })
		})
	}
	m.mu.Lock()
	out := make([]Event, 0, len(m.events))
	for i := len(m.events) - 1; i >= 0; i-- {
		e := m.events[i]
		// Others see events of their instances and their own actions, by ID:
		// an instance's or a person's name may have been another's before.
		// Events without an ID are for admins only. Nor do others learn where
		// someone else signed in from.
		if u.Role != "admin" {
			own := e.UserID == u.ID
			in, ok := visible[e.InstID]
			if !(e.InstID != "" && ok) && !(e.InstID == "" && e.Instance == "" && own) {
				continue
			}
			// What happened while the home was with a customer the caller
			// has no rights on stays with that customer.
			other := e.Customer != "" && e.Customer != in.group && !everyCustomer && !rights[e.Customer]
			if ok && !own && (other || hidden(in.hidden, e.At, e.At)) {
				continue
			}
			if !own {
				e.IP, e.UserID = "", ""
			}
		}
		e.Text = m.theBrand().line(e.Text)
		out = append(out, e)
	}
	m.mu.Unlock()
	writeJSON(w, http.StatusOK, out)
}

// ---- instances ----------------------------------------------------------

type instanceView struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Mode          string       `json:"mode"`
	Enrolled      bool         `json:"enrolled"`
	URL           string       `json:"url,omitempty"`
	OpenURL       string       `json:"open_url,omitempty"`
	Online        bool         `json:"online"`
	Since         *time.Time   `json:"since,omitempty"`
	LastOK        *time.Time   `json:"last_ok,omitempty"`
	LastError     string       `json:"last_error,omitempty"`
	Updating      bool         `json:"updating"`
	Run           []runItem    `json:"run,omitempty"`     // the updates being installed
	Stalled       bool         `json:"stalled,omitempty"` // still "installing" after HassFleet gave up following
	Outcome       *outcome     `json:"outcome,omitempty"` // how the last action ended
	Restarting    *restartView `json:"restarting,omitempty"`
	BackingUp     *backupView  `json:"backing_up,omitempty"`
	Copying       bool         `json:"copying,omitempty"`
	CopyBackups   bool         `json:"copy_backups"`
	CopiesAllowed bool         `json:"copies_allowed"`    // the connector's owner allows copies
	Revoked       bool         `json:"revoked,omitempty"` // its connection key was revoked
	Copies        []Copy       `json:"copies"`
	// Denied is what the connector's owner switched off: restart, install,
	// notify, backup.
	Denied           []string   `json:"denied,omitempty"`
	ConnectorVersion string     `json:"connector_version,omitempty"`
	Hostname         string     `json:"hostname,omitempty"`
	Remote           string     `json:"remote,omitempty"`
	Status           *ha.Status `json:"status,omitempty"`
	NotRunning       bool       `json:"not_running,omitempty"` // answers, but Home Assistant is not running
	BackupOverdue    bool       `json:"backup_overdue"`
	Open             *openView  `json:"open,omitempty"` // for people who may manage it
	Group            string     `json:"group,omitempty"`
	KeepCopies       int        `json:"keep_copies,omitempty"` // for people who may manage it
	Access           string     `json:"access"`                // the caller's level: view, update, manage
	CanOpen          bool       `json:"can_open"`              // the caller may open it through HassFleet now
	// OpenBlocker is why not: no_domain, not_connector, owner_off,
	// switch_off, offline or not_allowed.
	OpenBlocker string `json:"open_blocker"`
	// Marketplace is what can be done about its Marketplace warning:
	// accept, open, denied, connector or nothing, see marketplace.go.
	Marketplace string `json:"marketplace,omitempty"`

	runAt time.Time // when the running update began
	// Between when the failed backup of the status happened, see live.
	failFrom, failSeen time.Time
}

func (m *Manager) view(in Instance, backupDays, level int) instanceView {
	v := instanceView{ID: in.ID, Name: in.Name, Mode: in.Mode, Enrolled: in.Enrolled, URL: in.URL, OpenURL: in.OpenURL, Group: in.Group, Access: levelName[level],
		CopyBackups: in.CopyBackups, CopiesAllowed: in.Mode == "direct",
		Revoked: in.Mode != "direct" && in.Enrolled && in.TokenHash == ""}
	m.mu.Lock()
	defer m.mu.Unlock()
	v.Copies = append([]Copy{}, m.copies[in.ID]...)
	l := m.live[in.ID]
	if level >= lvlManage && in.Mode != "direct" {
		v.Open = m.openViewOf(in, l != nil && l.sess != nil && l.opening)
	}
	if l == nil {
		return v
	}
	if in.Mode == "direct" {
		v.Online = !l.lastOK.IsZero() && l.lastError == ""
	} else {
		v.Online = l.sess != nil
		if !l.since.IsZero() {
			t := l.since
			v.Since = &t
		}
	}
	if !l.lastOK.IsZero() {
		t := l.lastOK
		v.LastOK = &t
	}
	v.LastError, v.Status = redact(l.lastError), l.status
	v.failFrom, v.failSeen = l.failFrom, l.failSeen
	if v.failSeen.IsZero() {
		v.failSeen = time.Now()
	}
	for i := range v.Copies {
		v.Copies[i].Problem = redact(v.Copies[i].Problem)
	}
	v.NotRunning = l.notRunning && v.Online
	v.Updating = !l.updating.IsZero()
	v.Run, v.runAt = l.run(), l.runBegan()
	v.Marketplace = marketplaceState(in, l)
	// An update entity can stay in progress for ever. That must not hide what
	// else is wrong with the home, or keep open pages reading every few seconds.
	v.Stalled = l.followedOut && !v.Updating && anyInProgress(l.status)
	if !l.restartAt.IsZero() || l.restartQueued {
		v.Restarting = &restartView{Kind: l.restartKind, Since: l.restartAt, Queued: l.restartQueued}
	}
	if !l.backupAt.IsZero() || l.backupQueued {
		v.BackingUp = &backupView{Kind: l.backupKind, Since: l.backupAt, Queued: l.backupQueued, Copy: l.backupCopy}
	}
	v.Copying = l.copying != ""
	if o := l.outcome; o != nil && time.Since(o.At) < outcomeFor && !v.Updating && v.Restarting == nil && v.BackingUp == nil {
		c := *o
		v.Outcome = &c
	}
	if in.Mode != "direct" {
		v.CopiesAllowed = l.backupCopies
		v.Denied = slices.Clone(l.denied)
	}
	v.ConnectorVersion, v.Hostname, v.Remote = l.connectorVersion, l.hostname, l.remote
	if s := l.status; s != nil && !s.NotRunning && s.Backup.Available {
		v.BackupOverdue = s.Backup.LastBackup == nil || time.Since(*s.Backup.LastBackup) > time.Duration(backupDays)*24*time.Hour
	}
	return v
}

// viewFor is an instance as a user sees it now; ok is false when they may not
// see it. Everything an API answer says about an instance comes through here.
func (m *Manager) viewFor(userID, id string) (instanceView, bool) {
	var in Instance
	var days, lv, keep int
	var customer, allowed, domain bool
	var spans []span
	m.store.View(func(d *Data) {
		u, p := d.userByID(userID), d.instance(id)
		if u == nil || p == nil {
			return
		}
		in, lv, days = *p, d.level(u, p), d.backupDaysFor(p.Group)
		customer, allowed, domain = u.Role == roleCustomer, d.mayOpenBy(u, p), d.OpenDomain != ""
		if lv >= lvlManage {
			keep = d.keepCopiesFor(p.Group)
		}
		if !customer {
			spans = d.hiddenTimes(u, p)
		}
	})
	if lv == lvlNone {
		return instanceView{}, false
	}
	v := m.view(in, days, lv)
	v.KeepCopies = keep
	if len(spans) > 0 {
		v.Copies = slices.DeleteFunc(v.Copies, func(c Copy) bool { return copyHidden(spans, c) })
		// How something ended names what was done, so it stays behind too.
		if o := v.Outcome; o != nil && hidden(spans, o.since(), o.At) {
			v.Outcome = nil
		}
		if !v.runAt.IsZero() && hidden(spans, v.runAt, v.runAt) {
			forgetReasons(v.Run)
		}
		if hidden(spans, v.failFrom, v.failSeen) {
			forgetFailedBackup(&v)
		}
	}
	v.OpenBlocker = m.openBlocker(in, allowed, domain)
	v.CanOpen = v.OpenBlocker == ""
	if customer {
		redactView(&v, in)
	}
	return v, true
}

func (m *Manager) apiListInstances(w http.ResponseWriter, r *http.Request) {
	var ids []string
	m.store.View(func(d *Data) {
		me := d.userByID(currentUser(r).ID)
		for _, in := range d.Instances {
			if d.level(me, in) > lvlNone {
				ids = append(ids, in.ID)
			}
		}
	})
	out := make([]instanceView, 0, len(ids))
	for _, id := range ids {
		if v, ok := m.viewFor(currentUser(r).ID, id); ok {
			out = append(out, v)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Manager) findInstance(id string) (Instance, int, bool) {
	var in Instance
	var days int
	var ok bool
	m.store.View(func(d *Data) {
		days = d.BackupDays
		if p := d.instance(id); p != nil {
			in, days, ok = *p, d.backupDaysFor(p.Group), true
		}
	})
	return in, days, ok
}

// levelOf is the caller's current level on an instance.
func (m *Manager) levelOf(r *http.Request, id string) int {
	lv := lvlNone
	m.store.View(func(d *Data) { lv = d.level(d.userByID(currentUser(r).ID), d.instance(id)) })
	return lv
}

func (m *Manager) apiGetInstance(w http.ResponseWriter, r *http.Request) {
	in, _, ok := m.need(w, r, lvlView)
	if !ok {
		return
	}
	v, ok := m.viewFor(currentUser(r).ID, in.ID)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown home")
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// newCode gives the instance a fresh one-time enrollment code and returns
// the connection key, or an error when no public address is set yet.
func (m *Manager) newCode(d *Data, in *Instance, userID string) (string, error) {
	if d.PublicAddress == "" {
		return "", errors.New("set the connector address first (Settings)")
	}
	code := randomToken(24)
	in.CodeHash, in.CodeExpires, in.CodeBy = hashToken(code), time.Now().Add(7*24*time.Hour), userID
	return enroll.Key{Address: d.PublicAddress, Fingerprint: m.identity.Load().fingerprint, InstanceID: in.ID, Code: code}.Encode(), nil
}

var errMoved = errors.New("the address was changed meanwhile; reload the page and try again")

// stillMay reads an instance anew before a queued action: waiting for the ones
// before it can take long, and its address, its token and the person's rights
// may have changed.
func (m *Manager) stillMay(userID, id string, level int) (in Instance, ok bool) {
	m.store.View(func(d *Data) {
		u, p := d.userByID(userID), d.instance(id)
		if u != nil && p != nil && d.level(u, p) >= level {
			in, ok = *p, true
		}
	})
	return in, ok
}

var errNotAllowed = errors.New("you may not make this change")

// mayReconnect says why a user may not give a direct instance a new token or,
// when moved, a new address.
func mayReconnect(d *Data, userID string, in *Instance, moved bool) error {
	u := d.userByID(userID)
	switch {
	case u == nil || in == nil || d.level(u, in) < lvlManage:
		return errNotAllowed
	case !moved:
		return nil
	case !mayAddTo(d, u, in.Group):
		return fmt.Errorf("%w: only someone who may add homes here can change the address", errNotAllowed)
	}
	return mayRepoint(d, u, in)
}

// mayRepoint guards the ways to put another Home Assistant in an instance's
// place: a new address, or a new connection key. Whoever does that to the
// instance that sends the notifications receives them.
func mayRepoint(d *Data, u *User, in *Instance) error {
	if u == nil || in == nil || d.level(u, in) < lvlManage {
		return errNotAllowed
	}
	if u.Role != "admin" && d.Notify != nil && d.Notify.HAInstance == in.ID {
		return fmt.Errorf("%w: notifications are sent through this home, so only an admin can connect it elsewhere", errNotAllowed)
	}
	return nil
}

func mayAddTo(d *Data, u *User, group string) bool {
	return u != nil && (u.Role == "admin" || (group != "" && d.group(group) != nil && d.groupLevel(u, group) >= lvlManage))
}

// mayAdd tells whether the caller may add instances to a group, and so choose
// the address of a direct connection there.
func (m *Manager) mayAdd(r *http.Request, group string) bool {
	allowed := false
	m.store.View(func(d *Data) { allowed = mayAddTo(d, d.userByID(currentUser(r).ID), group) })
	return allowed
}

func (m *Manager) apiAddInstance(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string `json:"name"`
		Mode  string `json:"mode"`
		URL   string `json:"url"`
		Token string `json:"token"`
		Group string `json:"group"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Name = cleanName(req.Name)
	if req.Name == "" || len(req.Name) > 60 {
		writeErr(w, http.StatusBadRequest, "give the home a name (up to 60 characters)")
		return
	}
	if !m.mayAdd(r, req.Group) {
		writeErr(w, http.StatusForbidden, "you may only add homes to a customer you manage")
		return
	}
	// Before anything is tried at the address.
	var full error
	m.store.View(func(d *Data) { full = d.roomForHome(d.userByID(currentUser(r).ID), req.Group, req.Mode) })
	if full != nil {
		writeErr(w, http.StatusForbidden, full.Error())
		return
	}
	in := &Instance{ID: randomToken(9), Name: req.Name, Mode: req.Mode, Created: time.Now().UTC(), Group: req.Group}
	if in.Group != "" {
		in.GroupSince = &in.Created // nothing of it is from before
	}
	switch req.Mode {
	case "app", "docker":
	case "direct":
		c, err := ha.NewDirect(req.URL, strings.TrimSpace(req.Token))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		if !m.mayTry(w, r) {
			return
		}
		if err := m.guardAddress(r.Context(), c); err != nil {
			m.audit(r, "warning", nil, fmt.Sprintf("Could not add %q as a direct connection to %s", req.Name, trimTo(c.BaseURL, 200)))
			m.writeLocalAddress(w, r, err)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		_, err = c.Check(ctx)
		cancel()
		if err != nil {
			m.audit(r, "warning", nil, fmt.Sprintf("Could not add %q as a direct connection to %s", req.Name, trimTo(c.BaseURL, 200)))
			m.writeNoConnection(w, r, c.BaseURL, err)
			return
		}
		if err := needAdminToken(r.Context(), c); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		in.URL, in.EncToken, in.Enrolled, in.Guard = c.BaseURL, m.store.seal(strings.TrimSpace(req.Token)), true, true
	default:
		writeErr(w, http.StatusBadRequest, "choose how this home connects")
		return
	}
	var key string
	err := m.store.Update(func(d *Data) error {
		if in.Group != "" && d.group(in.Group) == nil {
			return errors.New("unknown customer")
		}
		if !mayAddTo(d, d.userByID(currentUser(r).ID), in.Group) {
			return errors.New("you may only add homes to a customer you manage")
		}
		if err := d.roomForHome(d.userByID(currentUser(r).ID), in.Group, in.Mode); err != nil {
			return err
		}
		if d.nameTaken(in.Name, in.Group, nil) {
			return errors.New("a home with this name already exists for this customer")
		}
		if in.Mode != "direct" {
			var err error
			if key, err = m.newCode(d, in, currentUser(r).ID); err != nil {
				return err
			}
		}
		d.Instances = append(d.Instances, in)
		return nil
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	m.audit(r, "info", in, "Home added ("+in.Mode+")")
	if in.Mode == "direct" {
		go m.refresh(in.ID)
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": in.ID, "connection_key": key})
}

func (m *Manager) apiNewKey(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := m.need(w, r, lvlManage); !ok {
		return
	}
	id := r.PathValue("id")
	var key, name string
	err := m.store.Update(func(d *Data) error {
		in := d.instance(id)
		if in == nil {
			return errors.New("unknown home")
		}
		name = in.Name
		if in.Mode == "direct" {
			return errors.New("direct homes do not use a connection key")
		}
		u := d.userByID(currentUser(r).ID)
		if err := mayRepoint(d, u, in); err != nil {
			return err
		}
		var err error
		key, err = m.newCode(d, in, u.ID)
		return err
	})
	if errors.Is(err, errNotAllowed) {
		writeErr(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	m.audit(r, "info", &Instance{ID: id, Name: name}, "New connection key made")
	writeJSON(w, http.StatusOK, map[string]string{"connection_key": key})
}

// unfollowedText begins like the other line for an update without an end,
// which is one a customer reads.
const unfollowedText = "No word on the update: the home is no longer connected. Check it"

// apiRevokeKey ends what the connector of an instance signs in with: its token
// and a key that was not used yet. It stays offline until it gets a new key.
func (m *Manager) apiRevokeKey(w http.ResponseWriter, r *http.Request) {
	password, code, good := confirmFields(w, r)
	if !good {
		return
	}
	if _, _, ok := m.need(w, r, lvlManage); !ok {
		return
	}
	id := r.PathValue("id")
	var name string
	ok, err := m.updateConfirmed(w, r, password, code, func(d *Data, may bool) error {
		in := d.instance(id)
		if in == nil {
			return errors.New("unknown home")
		}
		name = in.Name
		if in.Mode == "direct" {
			return errors.New("direct homes do not use a connection key; delete the token in Home Assistant")
		}
		if err := mayRepoint(d, d.userByID(currentUser(r).ID), in); err != nil {
			return err
		}
		if !may {
			return errUnconfirmed
		}
		in.TokenHash, in.CodeHash, in.CodeBy, in.CodeExpires = "", "", "", time.Time{}
		return nil
	})
	switch {
	case !ok:
		return
	case errors.Is(err, errNotAllowed):
		writeErr(w, http.StatusForbidden, err.Error())
		return
	case err != nil:
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	m.audit(r, "info", &Instance{ID: id, Name: name}, "Connection key revoked")
	m.endOpen([]string{id})
	unfollowed := false
	var run origin // of the update that is no longer followed
	m.mu.Lock()
	if l := m.live[id]; l != nil {
		l.lastSource = ""
		if l.sess != nil {
			l.sess.Close()
		}
		// Nothing more is heard from there, so a running update is not left
		// showing as running.
		if !l.updating.IsZero() {
			run = l.upd
			l.ended(run, "update", false, unfollowedText+".")
			l.endRun()
			unfollowed = true
		}
	}
	m.mu.Unlock()
	if unfollowed {
		m.addEvent(run.file(Event{Level: "warning", Instance: name, InstID: id, Text: unfollowedText, Kind: kindUpdateDone}))
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// apiRenameInstance renames an instance (manage) and/or moves it to
// another customer (admin only, since that changes who can see it).
func (m *Manager) apiRenameInstance(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    *string `json:"name"`
		Group   *string `json:"group"`
		OpenURL *string `json:"open_url"`
		// With a move: "delete" removes the trends and backup copies, so
		// that nothing of them goes along. They stay otherwise, for those
		// with rights on the customer it leaves.
		History string `json:"history"`
		// To confirm that.
		Password, Code string
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, _, ok := m.need(w, r, lvlManage); !ok {
		return
	}
	if req.Group != nil && !m.isAdmin(r) {
		writeErr(w, http.StatusForbidden, "only an admin can move homes between customers")
		return
	}
	var name string
	if req.Name != nil {
		name = cleanName(*req.Name)
		if name == "" || len(name) > 60 {
			writeErr(w, http.StatusBadRequest, "name must be 1 to 60 characters")
			return
		}
	}
	if req.OpenURL != nil {
		u := strings.TrimRight(strings.TrimSpace(*req.OpenURL), "/")
		if u != "" && !validOpenURL(u) {
			writeErr(w, http.StatusBadRequest, "enter an address that starts with http:// or https://")
			return
		}
		req.OpenURL = &u
	}
	if req.History != "" && req.History != "keep" && req.History != "delete" {
		writeErr(w, http.StatusBadRequest, "choose to keep or delete the history")
		return
	}
	wipe := false
	if cur, _, found := m.findInstance(r.PathValue("id")); found && req.History == "delete" && req.Group != nil && *req.Group != cur.Group {
		wipe = true
		// Copies and history are gone for good, so it is asked who it is.
		if m.hasRecords(cur.ID) && !m.confirmFor(w, r, req.Password, req.Code) {
			return
		}
	}
	var old, oldGroup, newGroup, leftID string
	var renamed Instance
	moved, opened := false, false
	err := m.store.Update(func(d *Data) error {
		in := d.instance(r.PathValue("id"))
		if in == nil {
			return errors.New("unknown home")
		}
		if req.Group != nil && *req.Group != "" && d.group(*req.Group) == nil {
			return errors.New("unknown customer")
		}
		old = in.Name
		// Names are unique within a customer, so both the name and where the
		// home goes are looked at together.
		dest, next := in.Group, in.Name
		if req.Group != nil {
			dest = *req.Group
		}
		if req.Name != nil {
			next = name
		}
		if (dest != in.Group || !strings.EqualFold(next, in.Name)) && d.nameTaken(next, dest, in) {
			if dest != in.Group {
				return errors.New("that customer already has a home with this name; rename this one first")
			}
			return errors.New("another home of this customer already has that name")
		}
		if dest != in.Group && dest != "" && d.Notify != nil && d.Notify.HAEnabled && d.Notify.HAInstance == in.ID {
			return errors.New("this home sends your team's notifications, so it cannot belong to a customer. Choose another home under Settings › Notifications first")
		}
		if req.Group != nil && *req.Group != in.Group {
			leftID = in.Group
			if g := d.group(in.Group); g != nil {
				oldGroup = g.Name
			}
			if g := d.group(*req.Group); g != nil {
				newGroup = g.Name
			}
			in.moveTo(*req.Group, time.Now().UTC())
			moved = true
			// Rights on the home itself were given for where it was.
			if leftID != "" {
				d.dropHomeGrants([]string{in.ID})
			}
		}
		// After the move, which notes the name it had until now.
		in.Name = next
		if req.OpenURL != nil && *req.OpenURL != in.OpenURL {
			in.OpenURL, opened = *req.OpenURL, true
		}
		name, renamed = in.Name, *in
		return nil
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if moved {
		m.endOpen([]string{renamed.ID})
	}
	if wipe && moved {
		m.removeCopies(renamed.ID)
		m.history.remove(renamed.ID)
	}
	if opened {
		m.audit(r, "info", &renamed, "Home Assistant address set to "+orNone(*req.OpenURL))
	}
	// The old name and the move are for those of the customer it was with.
	note := func(text string) {
		u := currentUser(r)
		m.addEvent(Event{Level: "info", Instance: renamed.Name, InstID: renamed.ID, Text: text, User: u.Name, UserID: u.ID, IP: clientIP(r),
			Customer: leftID, keepCustomer: leftID != ""})
	}
	if old != name {
		note(fmt.Sprintf("Renamed from %q", old))
	}
	if moved {
		label := func(s string) string {
			if s == "" {
				return "no customer"
			}
			return fmt.Sprintf("%q", s)
		}
		note(fmt.Sprintf("Moved from %s to %s", label(oldGroup), label(newGroup)))
		if wipe {
			m.audit(r, "info", &renamed, "History and backup copies deleted when it was moved")
		}
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// hasRecords tells whether removing an instance deletes something of it.
func (m *Manager) hasRecords(id string) bool {
	m.mu.Lock()
	copies := len(m.copies[id]) > 0 || m.live[id] != nil && m.live[id].copying != ""
	m.mu.Unlock()
	s := m.history.get(id)
	return copies || len(s.Hours) > 0 || len(s.Days) > 0
}

func (m *Manager) apiDeleteInstance(w http.ResponseWriter, r *http.Request) {
	var req struct{ Password, Code string }
	if r.ContentLength != 0 {
		if err := readJSON(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	if _, _, ok := m.need(w, r, lvlManage); !ok {
		return
	}
	id := r.PathValue("id")
	// Copies and history are gone for good, so it is asked who it is.
	if m.hasRecords(id) && !m.confirmFor(w, r, req.Password, req.Code) {
		return
	}
	var name, customer string
	err := m.store.Update(func(d *Data) error {
		for i, in := range d.Instances {
			if in.ID == id {
				name, customer = in.Name, in.Group
				if in.OpenName != "" {
					d.RetiredNames = append(d.RetiredNames, in.OpenName)
				}
				d.Instances = append(d.Instances[:i], d.Instances[i+1:]...)
				return nil
			}
		}
		return errors.New("unknown home")
	})
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	m.forget(id)
	u := currentUser(r)
	m.addEvent(Event{Level: "info", Instance: name, InstID: id, Customer: customer, Text: "Home removed", User: u.Name, UserID: u.ID, IP: clientIP(r)})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// forget drops what HassFleet holds of a removed instance: its connection,
// copies and history.
func (m *Manager) forget(id string) {
	m.mu.Lock()
	if l := m.live[id]; l != nil && l.sess != nil {
		l.sess.Close()
	}
	delete(m.live, id)
	for _, share := range []string{"alerts", "status", "other"} {
		delete(m.budgets, id+"/"+share)
	}
	m.mu.Unlock()
	m.removeCopies(id)
	m.history.remove(id)
}

func (m *Manager) apiRefresh(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	in, by, _, ok := m.needAsked(w, r, lvlUpdate)
	if !ok {
		return
	}
	// Ask Home Assistant to look for new versions first; a failure there
	// still lets the status be read.
	note := ""
	if err := m.checkUpdates(id); err != nil {
		note = err.Error()
	}
	m.refresh(id)
	m.refreshSoon(id)
	m.auditAsOf(r, "info", in, by, "Checked for updates")
	// That took a while: the rights may be gone by now.
	u := currentUser(r)
	v, ok := m.viewFor(u.ID, id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown home")
		return
	}
	if u.Role == roleCustomer {
		note = "" // about the connector or its token
	}
	writeJSON(w, http.StatusOK, struct {
		instanceView
		CheckNote string `json:"check_note,omitempty"`
	}{v, note})
}

// writeNoConnection answers a direct connection that did not work. What the
// server there said is never passed on, and only an admin is told how it
// failed: others could use that to look around the manager's network.
func (m *Manager) writeNoConnection(w http.ResponseWriter, r *http.Request, address string, err error) {
	log.Printf("direct connection to %q failed: %q", address, err.Error())
	why := "no Home Assistant answered there with this token. Check the token and the address, and use the address it ends up on (such as https://). The HassFleet log says more"
	if m.isAdmin(r) {
		why = ha.Reason(err)
	}
	writeErr(w, http.StatusBadRequest, "could not connect: "+why)
}

// errNotAdminToken is the answer to a token of a user who is not an
// administrator.
var errNotAdminToken = errors.New("this token belongs to a Home Assistant user who is not an administrator. Log in to Home Assistant as an administrator, create the token there and paste that one: without that, Home Assistant does not show HassFleet the repairs and the logs")

// needAdminToken refuses a token whose user is not an administrator. When
// Home Assistant cannot be asked, the token is accepted.
func needAdminToken(ctx context.Context, c *ha.Client) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if admin, err := c.IsAdmin(ctx); err == nil && !admin {
		return errNotAdminToken
	}
	return nil
}

// apiInstanceToken replaces the access token of a direct instance, and with
// url its address too, after checking that the token works there and belongs
// to an administrator. The stored token is never sent to a new address.
func (m *Manager) apiInstanceToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
		URL   string `json:"url"`
		Was   string `json:"was"` // the address the person was looking at
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	in, by, _, ok := m.needAsked(w, r, lvlManage)
	if !ok {
		return
	}
	if in.Mode != "direct" {
		writeErr(w, http.StatusBadRequest, "only a direct connection has its token in HassFleet; a connector has its own")
		return
	}
	tok := strings.TrimSpace(req.Token)
	if tok == "" || len(tok) > 1000 {
		writeErr(w, http.StatusBadRequest, "paste a long-lived access token")
		return
	}
	if req.Was != "" && req.Was != in.URL {
		writeErr(w, http.StatusConflict, errMoved.Error())
		return
	}
	address := strings.TrimSpace(req.URL)
	if address == "" {
		address = in.URL
	}
	c, err := ha.NewDirect(address, tok)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	moved := address != in.URL && c.BaseURL != in.URL
	m.store.View(func(d *Data) {
		err = mayReconnect(d, currentUser(r).ID, d.instance(in.ID), moved)
		if u := d.userByID(currentUser(r).ID); err == nil && moved && d.limits().DirectPerCustomer == 0 && u.Role != "admin" {
			err = errDirectAdminOnly
		}
	})
	if err != nil {
		writeErr(w, http.StatusForbidden, err.Error())
		return
	}
	if !m.mayTry(w, r) {
		return
	}
	switch {
	case moved:
		if err := m.guardAddress(r.Context(), c); err != nil {
			m.auditAsOf(r, "warning", in, by, "A new address did not work: "+trimTo(c.BaseURL, 200))
			m.writeLocalAddress(w, r, err)
			return
		}
	case in.Guard && !m.cfg.AllowLocalDirect:
		c.Guard()
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	_, err = c.Check(ctx)
	cancel()
	if err != nil {
		what := "A new access token did not work"
		if moved {
			what = "A new address did not work: " + trimTo(c.BaseURL, 200)
		}
		m.auditAsOf(r, "warning", in, by, what)
		m.writeNoConnection(w, r, c.BaseURL, err)
		return
	}
	if err := needAdminToken(r.Context(), c); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := m.store.Update(func(d *Data) error {
		x := d.instance(in.ID)
		if x == nil {
			return errors.New("unknown home")
		}
		if x.URL != in.URL {
			return errMoved
		}
		// Checking took a while; the rights may be gone.
		if err := mayReconnect(d, currentUser(r).ID, x, moved); err != nil {
			return err
		}
		x.EncToken = m.store.seal(tok)
		if moved {
			x.URL, x.Guard = c.BaseURL, true
		}
		return nil
	}); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errMoved) {
			status = http.StatusConflict
		} else if errors.Is(err, errNotAllowed) {
			status = http.StatusForbidden
		}
		writeErr(w, status, err.Error())
		return
	}
	m.auditAsOf(r, "info", in, by, "Access token replaced")
	if moved {
		m.auditAsOf(r, "info", in, by, "Address changed to "+trimTo(c.BaseURL, 200))
	}
	m.refresh(in.ID)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func validOpenURL(u string) bool {
	p, err := url.Parse(u)
	return err == nil && len(u) <= 300 && (p.Scheme == "http" || p.Scheme == "https") && p.Host != "" && p.User == nil
}

func orNone(s string) string {
	if s == "" {
		return "automatic"
	}
	return s
}

func (m *Manager) apiSkip(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EntityIDs []string `json:"entity_ids"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	in, by, _, ok := m.needAsked(w, r, lvlUpdate)
	if !ok {
		return
	}
	if err := m.skip(by.named(in), req.EntityIDs); err != nil {
		writeActionErr(w, r, err)
		return
	}
	what := "an update"
	if len(req.EntityIDs) > 1 {
		what = itoa(len(req.EntityIDs)) + " updates"
	}
	m.auditAsOf(r, "info", in, by, "Skipped "+what)
	m.refresh(in.ID)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Manager) apiInstall(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EntityIDs []string `json:"entity_ids"`
		Backup    bool     `json:"backup"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	in, by, _, ok := m.needAsked(w, r, lvlUpdate)
	if !ok {
		return
	}
	u := currentUser(r)
	if err := m.installAsked(by, in, req.EntityIDs, req.Backup, u.Name, u.ID, clientIP(r)); err != nil {
		writeActionErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
