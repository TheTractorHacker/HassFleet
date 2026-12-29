package manager

// The settings of single sign-on, for admins.

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

const (
	maxSSOLabel    = 60
	maxExtraScopes = 10
)

type ssoView struct {
	Enabled     bool     `json:"enabled"`
	Issuer      string   `json:"issuer"`
	ClientID    string   `json:"client_id"`
	HasSecret   bool     `json:"has_secret"`
	Label       string   `json:"label"`
	AdminGroup  string   `json:"admin_group"`
	GroupsClaim string   `json:"groups_claim"`
	ExtraScopes []string `json:"extra_scopes"`
	BaseURL     string   `json:"base_url"`
	CallbackURL string   `json:"callback_url"`
}

func (m *Manager) apiGetSSO(w http.ResponseWriter, r *http.Request) {
	var c SSOSettings
	m.store.View(func(d *Data) {
		if d.SSO != nil {
			c = *d.SSO
		}
	})
	writeJSON(w, http.StatusOK, ssoView{Enabled: c.Enabled, Issuer: c.Issuer, ClientID: c.ClientID, HasSecret: c.EncSecret != "",
		Label: c.Label, AdminGroup: c.AdminGroup, GroupsClaim: c.groupsClaim(), ExtraScopes: append([]string{}, c.ExtraScopes...),
		BaseURL: c.BaseURL, CallbackURL: c.callbackURL()})
}

type ssoReq struct {
	Enabled      bool      `json:"enabled"`
	Issuer       string    `json:"issuer"`
	ClientID     string    `json:"client_id"`
	ClientSecret string    `json:"client_secret"` // blank keeps it
	Label        string    `json:"label"`
	AdminGroup   string    `json:"admin_group"`
	GroupsClaim  string    `json:"groups_claim"`
	ExtraScopes  *[]string `json:"extra_scopes"` // left out: as they are
	BaseURL      string    `json:"base_url"`
	Password     string    `json:"password"`
	Code         string    `json:"code"`
}

// cleanBaseURL checks HassFleet's own address as people use it.
func cleanBaseURL(s string) (string, error) {
	s = strings.TrimRight(strings.TrimSpace(s), "/")
	if s == "" {
		return "", nil
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.Path != "" ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || len(s) > 300 {
		return "", errors.New("the address of HassFleet looks like https://hassfleet.example.com, with nothing after the name")
	}
	return s, nil
}

// validScope is a scope of RFC 6749: printable, without space, " or \.
func validScope(s string) bool {
	return s != "" && len(s) <= 100 && !strings.ContainsFunc(s, func(r rune) bool { return r <= ' ' || r > '~' || r == '"' || r == '\\' })
}

// settings is what the request makes of the settings in d, without the client
// secret, which the caller seals. newSecret tells whether to do so.
func (req *ssoReq) settings(d *Data) (next SSOSettings, newSecret bool, err error) {
	var old SSOSettings
	if d.SSO != nil {
		old = *d.SSO
	}
	next = SSOSettings{Enabled: req.Enabled, Label: cleanName(req.Label), AdminGroup: cleanName(req.AdminGroup),
		ClientID: strings.TrimSpace(req.ClientID), GroupsClaim: strings.TrimSpace(req.GroupsClaim),
		ExtraScopes: old.ExtraScopes, EncSecret: old.EncSecret}
	fail := func(format string, a ...any) (SSOSettings, bool, error) { return next, false, fmt.Errorf(format, a...) }
	if len(next.Label) > maxSSOLabel {
		return fail("the name on the button is at most %d characters", maxSSOLabel)
	}
	if len(next.AdminGroup) > maxSSOGroup {
		return fail("the admin group is at most %d characters", maxSSOGroup)
	}
	if next.AdminGroup != "" && slices.ContainsFunc(d.Groups, func(g *Group) bool { return strings.EqualFold(g.SSOGroup, next.AdminGroup) }) {
		return fail("a customer has this group; the admins need a group of their own")
	}
	if len(next.ClientID) > 200 || len(req.ClientSecret) > 2000 {
		return fail("the client ID or secret is too long")
	}
	if next.GroupsClaim == "" {
		next.GroupsClaim = defaultGroupsClaim
	}
	if len(next.GroupsClaim) > 100 {
		return fail("the groups claim is at most 100 characters")
	}
	if strings.TrimSpace(req.Issuer) != "" {
		if next.Issuer, err = validIssuer(req.Issuer); err != nil {
			return next, false, err
		}
	}
	if next.BaseURL, err = cleanBaseURL(req.BaseURL); err != nil {
		return next, false, err
	}
	if req.ExtraScopes != nil {
		next.ExtraScopes = nil
		for _, s := range *req.ExtraScopes {
			if s = strings.TrimSpace(s); s == "" || slices.Contains(ssoScopes, s) || slices.Contains(next.ExtraScopes, s) {
				continue
			}
			if !validScope(s) {
				return fail("%q is not a scope", trimTo(s, 100))
			}
			next.ExtraScopes = append(next.ExtraScopes, s)
		}
		if len(next.ExtraScopes) > maxExtraScopes {
			return fail("at most %d extra scopes", maxExtraScopes)
		}
	}
	newSecret = req.ClientSecret != ""
	// A stored secret goes to the provider it was entered for, and no other.
	if !newSecret && next.Issuer != old.Issuer {
		if next.Enabled && old.EncSecret != "" {
			return fail("the issuer changed: enter the client secret again")
		}
		next.EncSecret = ""
	}
	if next.Enabled && (next.Issuer == "" || next.ClientID == "" || next.BaseURL == "" || next.EncSecret == "" && !newSecret) {
		return fail("to switch it on, fill in the issuer, client ID, client secret and the address of HassFleet")
	}
	// Accounts that single sign-on made cannot get in once it is off, points
	// elsewhere or is set up wrong.
	changed := !next.Enabled || next.Issuer != old.Issuer || next.ClientID != old.ClientID || newSecret ||
		next.BaseURL != old.BaseURL || next.AdminGroup != old.AdminGroup || next.GroupsClaim != old.groupsClaim() ||
		!slices.Equal(next.ExtraScopes, old.ExtraScopes)
	if old.Enabled && changed && !d.otherPasswordAdmin("") {
		return fail("first invite an admin with a password: without working single sign-on no admin could get in")
	}
	return next, newSecret, nil
}

func (m *Manager) apiPutSSO(w http.ResponseWriter, r *http.Request) {
	var req ssoReq
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	// Checked before the code is used up, and again when it is saved.
	var err error
	m.store.View(func(d *Data) { _, _, err = req.settings(d) })
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !m.stepUpOK(w, r, req.Password, req.Code) {
		return
	}
	var old, next SSOSettings
	var end []string // accounts whose sessions came from the old provider
	invalid := false
	err = m.store.Update(func(d *Data) error {
		if d.SSO != nil {
			old = *d.SSO
		}
		s, newSecret, err := req.settings(d)
		if err != nil {
			invalid = true
			return err
		}
		if newSecret {
			s.EncSecret = m.store.seal(req.ClientSecret)
		}
		next, d.SSO = s, &s
		if old.Enabled && (!s.Enabled || s.Issuer != old.Issuer || s.ClientID != old.ClientID) {
			for _, u := range d.Users {
				if u.SSOSubject != "" {
					end = append(end, u.ID)
				}
			}
		}
		return nil
	})
	if invalid {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeNotSaved(w, err)
		return
	}
	m.sso.forget()
	// The session that changed this goes on, unless it came from there too.
	keep := currentUser(r).Token
	if m.managedBySSO(currentUser(r).ID) {
		keep = ""
	}
	for _, id := range end {
		m.dropUser(id, keep)
	}
	state := "off"
	if next.Enabled {
		state = "on, " + next.Issuer
	}
	m.audit(r, "info", nil, fmt.Sprintf("Single sign-on settings changed (%s, admin group %q)", state, next.AdminGroup))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// apiTestSSO tries whether an issuer can be used.
func (m *Manager) apiTestSSO(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Issuer string `json:"issuer"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	out := map[string]any{"ok": false, "problem": ""}
	issuer, err := validIssuer(req.Issuer)
	var p *ssoProvider
	if err == nil {
		p, err = discover(issuer)
	}
	if err != nil {
		logSSO("test", err)
		out["problem"] = whyNot(issuer, err)
	} else {
		m.sso.mu.Lock()
		m.sso.provider = p
		m.sso.mu.Unlock()
		out["ok"] = true
	}
	writeJSON(w, http.StatusOK, out)
}
