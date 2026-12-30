package manager

// Users, customers (groups of instances), rights and invite links.
//
// An admin can do everything. Staff (role "user") get a level per customer or
// per instance: view, update (install updates, check now) or manage (also
// rename, connection keys, remove, add instances to the customer). The highest
// level that applies to an instance wins. Instances a user has no level for
// do not exist as far as that user can tell. Customer accounts have one right,
// view or update on their own customer: see customer.go.

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	lvlNone = iota
	lvlView
	lvlUpdate
	lvlManage
)

var levelName = [...]string{"", "view", "update", "manage"}

func parseLevel(s string) int {
	for i, n := range levelName {
		if i > 0 && n == s {
			return i
		}
	}
	return lvlNone
}

// Group is a customer: a set of instances, e.g. "Family" or "Jansen BV". An
// instance is in at most one. The code and the API still say group.
type Group struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Created time.Time `json:"created"`
	// ExternalID is what another system calls this customer.
	ExternalID string `json:"external_id,omitempty"`
	// SSOGroup is the group at the identity provider whose members are this
	// customer's people, and SSOLevel what they get: view ("") or update.
	SSOGroup string `json:"sso_group,omitempty"`
	SSOLevel string `json:"sso_level,omitempty"`
	// AllowOpen lets the customer's people open their homes through HassFleet.
	AllowOpen bool `json:"allow_open,omitempty"`
	// AlertEmails get the offline and backup alerts of this customer's homes.
	AlertEmails []string `json:"alert_emails,omitempty"`
	// What this customer has of its own, see tenancy.go. 0 or left out means
	// as for everyone.
	OfflineMinutes int    `json:"offline_minutes,omitempty"`
	BackupDays     int    `json:"backup_days,omitempty"`
	KeepCopies     int    `json:"keep_copies,omitempty"`
	TimeZone       string `json:"time_zone,omitempty"`
	// NotifyKinds are what the IT team is told of this customer's homes; nil
	// means as for everyone.
	NotifyKinds *[]string `json:"notify_kinds,omitempty"`
	// AlertOff are the alerts AlertEmails do not get.
	AlertOff []string `json:"alert_off,omitempty"`
}

// Grant gives a level on one group, one instance, or (All) on every group
// there is and will be.
type Grant struct {
	Group    string `json:"group,omitempty"`
	Instance string `json:"instance,omitempty"`
	All      bool   `json:"all,omitempty"`
	Level    string `json:"level"`
}

// Invite is a one-time link to create an account, or (with UserID) to set a
// new password and authenticator for an existing account.
type Invite struct {
	ID        string    `json:"id"`
	TokenHash string    `json:"token_hash"`
	UserID    string    `json:"user_id,omitempty"`
	Role      string    `json:"role,omitempty"`
	Access    []Grant   `json:"access,omitempty"`
	Created   time.Time `json:"created"`
	Expires   time.Time `json:"expires"`
	By        string    `json:"by"`
	// ByID is who made the link; it works while that user is an admin.
	ByID string `json:"by_id,omitempty"`
	// Taken counts the usernames tried with it that are someone's already.
	Taken int `json:"taken,omitempty"`
}

const inviteTTL = 48 * time.Hour

// maxTakenNames is how often a link may be tried with a username that is taken
// before it is closed: the answer tells that the name exists.
const maxTakenNames = 5

func (d *Data) group(id string) *Group {
	for _, g := range d.Groups {
		if g.ID == id {
			return g
		}
	}
	return nil
}

// level is what u may do with in.
func (d *Data) level(u *User, in *Instance) int {
	if u == nil || u.disabled() || in == nil {
		return lvlNone
	}
	if u.Role == "admin" {
		return lvlManage
	}
	if u.Role == roleCustomer {
		if id, lv := u.customerGrant(); id != "" && id == in.Group {
			return lv
		}
		return lvlNone
	}
	best := lvlNone
	for _, g := range u.Access {
		if (g.Instance != "" && g.Instance == in.ID) || (g.Group != "" && g.Group == in.Group) || (g.All && in.Group != "") {
			best = max(best, parseLevel(g.Level))
		}
	}
	return best
}

// groupLevel is the level u has on a whole group.
func (d *Data) groupLevel(u *User, groupID string) int {
	if u == nil || u.disabled() {
		return lvlNone
	}
	if u.Role == "admin" {
		return lvlManage
	}
	if u.Role == roleCustomer {
		if id, lv := u.customerGrant(); id != "" && id == groupID {
			return lv
		}
		return lvlNone
	}
	best := lvlNone
	for _, g := range u.Access {
		if (g.Group != "" && g.Group == groupID) || (g.All && groupID != "") {
			best = max(best, parseLevel(g.Level))
		}
	}
	return best
}

// inviteLive tells whether a link still works: it has not expired, and whoever
// made it is still an admin. Removing, demoting or disabling someone ends their
// links. A link to a new customer account also needs that customer, and one to
// a disabled account does nothing.
func (d *Data) inviteLive(iv *Invite, now time.Time) bool {
	by := d.userByID(iv.ByID)
	if iv.UserID == "" && iv.Role == roleCustomer && (len(iv.Access) != 1 || d.group(iv.Access[0].Group) == nil) {
		return false
	}
	return now.Before(iv.Expires) && by != nil && by.Role == "admin" && !by.disabled() && !d.userByID(iv.UserID).disabled()
}

func (d *Data) pruneInvites(now time.Time) {
	keep := d.Invites[:0]
	for _, iv := range d.Invites {
		if d.inviteLive(iv, now) {
			keep = append(keep, iv)
		}
	}
	d.Invites = keep
}

// cleanAccess checks grants against existing groups and instances, drops
// empty ones and keeps the highest level per target.
func (d *Data) cleanAccess(in []Grant) ([]Grant, error) {
	best := map[Grant]int{}
	for _, g := range in {
		lv := parseLevel(g.Level)
		if g.Level == "" || g.Level == "none" {
			continue
		}
		if lv == lvlNone {
			return nil, fmt.Errorf("unknown level %q", g.Level)
		}
		key := Grant{Group: g.Group, Instance: g.Instance, All: g.All}
		switch {
		case g.All && g.Group == "" && g.Instance == "":
		case g.All:
			return nil, errors.New("each right is for one customer or one home")
		case g.Group != "" && g.Instance == "":
			if d.group(g.Group) == nil {
				return nil, errors.New("unknown customer")
			}
		case g.Instance != "" && g.Group == "":
			if d.instance(g.Instance) == nil {
				return nil, errors.New("unknown home")
			}
		default:
			return nil, errors.New("each right is for one customer or one home")
		}
		best[key] = max(best[key], lv)
	}
	out := make([]Grant, 0, len(best))
	for k, lv := range best {
		k.Level = levelName[lv]
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].All != out[j].All {
			return out[i].All
		}
		if out[i].Group != out[j].Group {
			return out[i].Group > out[j].Group // groups first
		}
		return out[i].Instance < out[j].Instance
	})
	return out, nil
}

// ---- request helpers ----------------------------------------------------

// admin wraps a handler that only admins may use.
func (m *Manager) admin(h http.HandlerFunc) http.HandlerFunc {
	return m.guard(func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r).Role != "admin" {
			writeErr(w, http.StatusForbidden, "only an admin can do this")
			return
		}
		h(w, r)
	})
}

func (m *Manager) isAdmin(r *http.Request) bool { return currentUser(r).Role == "admin" }

// need loads the instance in the path and checks the caller's level. An
// instance the caller may not see answers as unknown.
func (m *Manager) need(w http.ResponseWriter, r *http.Request, want int) (Instance, int, bool) {
	in, _, days, ok := m.needAsked(w, r, want)
	return in, days, ok
}

// needAsked is need for what is then asked of the home: by is of the same
// reading as the rights, so a move is before or after both.
func (m *Manager) needAsked(w http.ResponseWriter, r *http.Request, want int) (in Instance, by origin, days int, ok bool) {
	id := r.PathValue("id")
	var lv int
	m.store.View(func(d *Data) {
		days = d.BackupDays
		if in, by, ok = d.asked(id); ok {
			lv, days = d.level(d.userByID(currentUser(r).ID), d.instance(id)), d.backupDaysFor(in.Group)
		}
	})
	if lv == lvlNone {
		writeErr(w, http.StatusNotFound, "unknown home")
		return in, by, days, false
	}
	if lv < want {
		writeErr(w, http.StatusForbidden, "you may not do this for "+in.Name)
		return in, by, days, false
	}
	return in, by, days, true
}

// stepUpOK checks the caller's password and code again and answers 403
// when they are wrong.
func (m *Manager) stepUpOK(w http.ResponseWriter, r *http.Request, password, code string) bool {
	if err := m.stepUp(r, password, code); err != nil {
		writeStepUpErr(w, err)
		return false
	}
	return true
}

func validUsername(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > maxUsername || !utf8.ValidString(s) || strings.IndexFunc(s, breaksLine) >= 0 {
		return "", errors.New("choose a username of 1 to 40 characters")
	}
	return s, nil
}

// ---- customers (groups) -------------------------------------------------

type groupView struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Access string `json:"access,omitempty"` // the caller's level on the whole group
	*groupSettings
}

// groupSettings is what only admins are told about a customer.
type groupSettings struct {
	ExternalID  string   `json:"external_id"`
	SSOGroup    string   `json:"sso_group"`
	SSOLevel    string   `json:"sso_level"`
	AllowOpen   bool     `json:"allow_open"`
	AlertEmails []string `json:"alert_emails"`
	// What this customer has of its own; 0, "" and null are as for everyone.
	OfflineMinutes int       `json:"offline_minutes"`
	BackupDays     int       `json:"backup_days"`
	KeepCopies     int       `json:"keep_copies"`
	TimeZone       string    `json:"time_zone"`
	NotifyKinds    *[]string `json:"notify_kinds"`
	AlertKinds     []string  `json:"alert_kinds"` // what the alert addresses get
}

func settingsOf(g *Group) *groupSettings {
	level := g.SSOLevel
	if level == "" {
		level = levelName[lvlView]
	}
	s := &groupSettings{ExternalID: g.ExternalID, SSOGroup: g.SSOGroup, SSOLevel: level,
		AllowOpen: g.AllowOpen, AlertEmails: append([]string{}, g.AlertEmails...),
		OfflineMinutes: g.OfflineMinutes, BackupDays: g.BackupDays, KeepCopies: g.KeepCopies, TimeZone: g.TimeZone,
		NotifyKinds: g.NotifyKinds, AlertKinds: []string{}}
	for _, k := range alertKinds {
		if g.alerts(k) {
			s.AlertKinds = append(s.AlertKinds, k)
		}
	}
	return s
}

func (m *Manager) apiListGroups(w http.ResponseWriter, r *http.Request) {
	out := []groupView{}
	m.store.View(func(d *Data) {
		u := d.userByID(currentUser(r).ID)
		for _, g := range d.Groups {
			lv := d.groupLevel(u, g.ID)
			visible := lv > lvlNone
			for _, in := range d.Instances {
				if !visible && in.Group == g.ID && d.level(u, in) > lvlNone {
					visible = true
				}
			}
			if !visible {
				continue
			}
			v := groupView{ID: g.ID, Name: g.Name, Access: levelName[lv]}
			if u.Role == "admin" {
				v.groupSettings = settingsOf(g)
			}
			out = append(out, v)
		}
	})
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	writeJSON(w, http.StatusOK, out)
}

func groupName(s string) (string, error) {
	s = cleanName(s)
	if s == "" || len(s) > 40 {
		return "", errors.New("give the customer a name of 1 to 40 characters")
	}
	return s, nil
}

const (
	maxExternalID  = 100
	maxSSOGroup    = 200
	maxAlertEmails = 20
)

// groupReq changes a customer. A field that is left out stays as it is.
type groupReq struct {
	Name        *string   `json:"name"`
	ExternalID  *string   `json:"external_id"`
	SSOGroup    *string   `json:"sso_group"`
	SSOLevel    *string   `json:"sso_level"`
	AllowOpen   *bool     `json:"allow_open"`
	AlertEmails *[]string `json:"alert_emails"`
	// Of its own, see tenancy.go.
	OfflineMinutes *int       `json:"offline_minutes"`
	BackupDays     *int       `json:"backup_days"`
	KeepCopies     *int       `json:"keep_copies"`
	TimeZone       *string    `json:"time_zone"`
	NotifyKinds    *ownNotify `json:"notify_kinds"`
	AlertKinds     *[]string  `json:"alert_kinds"`
	// To confirm a change of who is this customer's and who hears of it.
	Password string `json:"password"`
	Code     string `json:"code"`
}

// apply puts the fields that are there into g, a customer of d or one about to
// be. g is left alone when one of them is not right.
func (req *groupReq) apply(d *Data, g *Group) error {
	next := *g
	if req.Name != nil {
		name, err := groupName(*req.Name)
		if err != nil {
			return err
		}
		next.Name = name
	}
	if req.ExternalID != nil {
		next.ExternalID = cleanName(*req.ExternalID)
		if len(next.ExternalID) > maxExternalID {
			return fmt.Errorf("the external ID is at most %d characters", maxExternalID)
		}
	}
	if req.SSOGroup != nil {
		next.SSOGroup = cleanName(*req.SSOGroup)
		if len(next.SSOGroup) > maxSSOGroup {
			return fmt.Errorf("the sign-in group is at most %d characters", maxSSOGroup)
		}
		if d.SSO != nil && next.SSOGroup != "" && strings.EqualFold(next.SSOGroup, d.SSO.AdminGroup) {
			return errors.New("this is the group of the admins; a customer needs a group of its own")
		}
	}
	if req.SSOLevel != nil {
		switch *req.SSOLevel {
		case "", levelName[lvlView]:
			next.SSOLevel = ""
		case levelName[lvlUpdate]:
			next.SSOLevel = *req.SSOLevel
		default:
			return errors.New("a customer's people can view, or view and update")
		}
	}
	if req.AllowOpen != nil {
		next.AllowOpen = *req.AllowOpen
	}
	if req.AlertEmails != nil {
		var list []string
		for _, t := range *req.AlertEmails {
			if t = strings.TrimSpace(t); t == "" {
				continue
			}
			a, err := mail.ParseAddress(t)
			if err != nil || len(a.Address) > 254 || strings.IndexFunc(a.Address, breaksLine) >= 0 {
				return fmt.Errorf("%q is not an e-mail address", trimTo(t, 100))
			}
			if !slices.ContainsFunc(list, func(x string) bool { return strings.EqualFold(x, a.Address) }) {
				list = append(list, a.Address)
			}
		}
		if len(list) > maxAlertEmails {
			return fmt.Errorf("at most %d alert addresses", maxAlertEmails)
		}
		next.AlertEmails = list
	}
	if err := req.applyOwn(&next); err != nil {
		return err
	}
	for _, o := range d.Groups {
		switch {
		case o.ID == next.ID:
		case strings.EqualFold(o.Name, next.Name):
			return errors.New("another customer already has that name")
		case next.ExternalID != "" && o.ExternalID == next.ExternalID:
			return errors.New("another customer already has that external ID")
		case next.SSOGroup != "" && strings.EqualFold(o.SSOGroup, next.SSOGroup):
			return errors.New("another customer already has that sign-in group")
		}
	}
	*g = next
	return nil
}

func (m *Manager) apiAddGroup(w http.ResponseWriter, r *http.Request) {
	var req groupReq
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == nil {
		req.Name = new(string) // refused below, as an empty name
	}
	g := &Group{ID: randomToken(9), Created: time.Now().UTC()}
	var out groupView
	ok, err := m.updateConfirmed(w, r, req.Password, req.Code, func(d *Data, may bool) error {
		if err := req.apply(d, g); err != nil {
			return err
		}
		if (g.SSOGroup != "" || len(g.AlertEmails) > 0) && !may {
			return errUnconfirmed
		}
		d.Groups = append(d.Groups, g)
		out = groupView{ID: g.ID, Name: g.Name, groupSettings: settingsOf(g)}
		return nil
	})
	if !ok {
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	m.audit(r, "info", nil, fmt.Sprintf("Customer %q created", out.Name))
	writeJSON(w, http.StatusOK, out)
}

// apiRenameGroup changes a customer's name and settings.
func (m *Manager) apiRenameGroup(w http.ResponseWriter, r *http.Request) {
	var req groupReq
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var old, now Group
	ok, err := m.updateConfirmed(w, r, req.Password, req.Code, func(d *Data, may bool) error {
		g := d.group(r.PathValue("id"))
		if g == nil {
			return errors.New("unknown customer")
		}
		old, now = *g, *g
		if err := req.apply(d, &now); err != nil {
			return err
		}
		// Fewer copies to keep removes some for good.
		had := d.keepCopiesFor(g.ID)
		keep := now.KeepCopies
		if keep == 0 {
			keep = d.keepCopiesFor("")
		}
		if (old.SSOGroup != now.SSOGroup || old.SSOLevel != now.SSOLevel || !slices.Equal(old.AlertEmails, now.AlertEmails) || keep < had) && !may {
			return errUnconfirmed
		}
		*g = now
		return nil
	})
	if !ok {
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if old.Name != now.Name {
		m.audit(r, "info", nil, fmt.Sprintf("Customer %q renamed to %q", old.Name, now.Name))
	}
	if old.ExternalID != now.ExternalID || old.SSOGroup != now.SSOGroup || old.SSOLevel != now.SSOLevel ||
		old.AllowOpen != now.AllowOpen || !slices.Equal(old.AlertEmails, now.AlertEmails) || !sameOwn(old, now) {
		m.audit(r, "info", nil, fmt.Sprintf("Settings of customer %q changed", now.Name))
	}
	if old.KeepCopies != now.KeepCopies {
		m.pruneCopies(m.keepCopies())
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// apiDeleteGroup removes a customer with its accounts and invites. Its homes
// stay, with no customer, unless erase asks to remove them and what was kept
// of this customer, see customerdata.go.
func (m *Manager) apiDeleteGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password, Code string
		Erase          bool `json:"erase"`
	}
	if r.ContentLength != 0 {
		if err := readJSON(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	id := r.PathValue("id")
	var name string
	var people, homes, former []string
	var gone []Instance
	ok, err := m.updateConfirmed(w, r, req.Password, req.Code, func(d *Data, may bool) error {
		g := d.group(id)
		if g == nil {
			return errors.New("unknown customer")
		}
		if !may {
			return errUnconfirmed
		}
		name, people, homes, former, gone = g.Name, nil, nil, nil, nil
		d.Groups = slices.DeleteFunc(d.Groups, func(o *Group) bool { return o == g })
		if req.Erase {
			d.Instances = slices.DeleteFunc(d.Instances, func(in *Instance) bool {
				if in.Group != id {
					if slices.ContainsFunc(in.Former, func(f Former) bool { return f.Group == id }) {
						former = append(former, in.ID)
					}
					return false
				}
				if in.OpenName != "" {
					d.RetiredNames = append(d.RetiredNames, in.OpenName)
				}
				homes, gone = append(homes, in.ID), append(gone, *in)
				return true
			})
		} else {
			for _, in := range d.Instances {
				if in.Group == id {
					in.moveTo("", time.Now().UTC())
					// Among the homes without a customer the name must be its own.
					in.Name = d.freeName(in, g.Name)
					homes = append(homes, in.ID)
				}
			}
		}
		d.dropHomeGrants(homes)
		theirs := func(role string, gs []Grant) bool {
			return role == roleCustomer && slices.ContainsFunc(gs, func(gr Grant) bool { return gr.Group == id })
		}
		d.Users = slices.DeleteFunc(d.Users, func(u *User) bool {
			left := u.Role == roleCustomer && len(u.Access) == 0 && u.LeftCustomer == id
			if !theirs(u.Role, u.Access) && !left {
				return false
			}
			people = append(people, u.ID)
			return true
		})
		d.Invites = slices.DeleteFunc(d.Invites, func(iv *Invite) bool {
			return theirs(iv.Role, iv.Access) || slices.Contains(people, iv.UserID)
		})
		strip := func(gs []Grant) []Grant {
			out := gs[:0]
			for _, gr := range gs {
				if gr.Group != id {
					out = append(out, gr)
				}
			}
			return out
		}
		for _, u := range d.Users {
			u.Access = strip(u.Access)
		}
		for _, iv := range d.Invites {
			iv.Access = strip(iv.Access)
		}
		return nil
	})
	if !ok {
		return
	}
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	for _, u := range people {
		m.dropUser(u, "")
	}
	m.endOpen(homes)
	note := ""
	if len(people) > 0 {
		note = " with " + plural(len(people), "account", "accounts")
	}
	if !req.Erase {
		m.audit(r, "info", nil, fmt.Sprintf("Customer %q removed%s; its homes have no customer now", name, note))
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	m.eraseCustomer(id, gone, former, people)
	m.audit(r, "info", nil, fmt.Sprintf("Customer %q removed%s, and erased: %s, their backup copies, history and activity", name, note, plural(len(gone), "home", "homes")))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---- users --------------------------------------------------------------

type userView struct {
	ID        string     `json:"id"`
	Username  string     `json:"username"`
	Role      string     `json:"role"`
	Access    []Grant    `json:"access"`
	TwoFactor bool       `json:"two_factor"`
	Passkeys  int        `json:"passkeys"`
	Created   time.Time  `json:"created"`
	LastLogin *time.Time `json:"last_login,omitempty"`
	You       bool       `json:"you"`
	Disabled  bool       `json:"disabled"`
	Sessions  int        `json:"sessions"` // signed in now
	// Of a customer account: its customer and level there.
	Customer     string `json:"customer,omitempty"`
	Level        string `json:"level,omitempty"`
	SSO          bool   `json:"sso"`
	ManagedBySSO bool   `json:"managed_by_sso"`
}

type inviteView struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"` // new, reset
	Username string    `json:"username,omitempty"`
	Role     string    `json:"role,omitempty"`
	Access   []Grant   `json:"access"`
	Customer string    `json:"customer,omitempty"`
	Level    string    `json:"level,omitempty"`
	Created  time.Time `json:"created"`
	Expires  time.Time `json:"expires"`
	By       string    `json:"by"`
}

func (m *Manager) apiListUsers(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{}
	_ = m.store.Update(func(d *Data) error {
		d.pruneInvites(time.Now())
		users := make([]userView, 0, len(d.Users))
		for _, u := range d.Users {
			id, lv := u.customerGrant()
			users = append(users, userView{ID: u.ID, Username: u.Username, Role: u.Role, Access: orEmpty(u.Access),
				TwoFactor: u.TOTPSecret != "", Passkeys: len(u.Passkeys), Created: u.Created, LastLogin: u.LastLogin,
				You: u.ID == currentUser(r).ID, Customer: id, Level: levelName[lv],
				SSO: u.SSOSubject != "", ManagedBySSO: u.ManagedBySSO, Disabled: u.disabled(), Sessions: m.sessions.count(u.ID)})
		}
		invites := make([]inviteView, 0, len(d.Invites))
		for _, iv := range d.Invites {
			v := inviteView{ID: iv.ID, Kind: "new", Role: iv.Role, Access: orEmpty(iv.Access), Created: iv.Created, Expires: iv.Expires, By: iv.By}
			if iv.Role == roleCustomer && len(iv.Access) == 1 {
				v.Customer, v.Level = iv.Access[0].Group, iv.Access[0].Level
			}
			if iv.UserID != "" {
				v.Kind = "reset"
				if u := d.userByID(iv.UserID); u != nil {
					v.Username = u.Username
					id, lv := u.customerGrant()
					v.Customer, v.Level = id, levelName[lv]
				}
			}
			invites = append(invites, v)
		}
		out["users"], out["invites"] = users, invites
		return nil
	})
	writeJSON(w, http.StatusOK, out)
}

func orEmpty(g []Grant) []Grant {
	if g == nil {
		return []Grant{}
	}
	return g
}

type accessReq struct {
	Role     string  `json:"role"`
	Access   []Grant `json:"access"`   // of staff
	Customer string  `json:"customer"` // of a customer account
	Level    string  `json:"level"`    // view or update, there
	Password string  `json:"password"`
	Code     string  `json:"code"`
}

func validRole(s string) bool { return s == "admin" || s == "user" || s == roleCustomer }

// apiCreateInvite makes a one-time link for a new account. Inviting an
// admin asks for the password and a code again.
func (m *Manager) apiCreateInvite(w http.ResponseWriter, r *http.Request) {
	var req accessReq
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !validRole(req.Role) {
		writeErr(w, http.StatusBadRequest, "choose admin, user or customer")
		return
	}
	if req.Role == "admin" && !m.stepUpOK(w, r, req.Password, req.Code) {
		return
	}
	// A link that lets someone manage, or see every customer there will be,
	// needs the person to confirm.
	manages := req.Role == "user" && slices.ContainsFunc(req.Access, func(g Grant) bool { return parseLevel(g.Level) == lvlManage || g.All && parseLevel(g.Level) > lvlNone })
	if manages && !m.confirmFor(w, r, req.Password, req.Code) {
		return
	}
	token := randomToken(24)
	iv := &Invite{ID: randomToken(9), TokenHash: hashToken(token), Role: req.Role, Created: time.Now().UTC(), By: currentUser(r).Name, ByID: currentUser(r).ID}
	iv.Expires = iv.Created.Add(inviteTTL)
	what := "a new " + req.Role
	err := m.store.Update(func(d *Data) error {
		switch req.Role {
		case "user":
			acc, err := d.cleanAccess(req.Access)
			if err != nil {
				return err
			}
			iv.Access = acc
		case roleCustomer:
			acc, err := d.customerAccess(&req)
			if err != nil {
				return err
			}
			iv.Access = acc
			what = fmt.Sprintf("a new account of customer %q", d.group(req.Customer).Name)
		}
		d.pruneInvites(time.Now())
		if len(d.Invites) >= 50 {
			return errors.New("too many open invites; remove some first")
		}
		d.Invites = append(d.Invites, iv)
		return nil
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	m.audit(r, "info", nil, fmt.Sprintf("Invite link made for %s (valid 48 hours)", what))
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "expires": iv.Expires})
}

func (m *Manager) apiDeleteInvite(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	found := false
	err := m.store.Update(func(d *Data) error {
		for i, iv := range d.Invites {
			if iv.ID == id {
				d.Invites = append(d.Invites[:i], d.Invites[i+1:]...)
				found = true
				break
			}
		}
		return nil
	})
	if !found {
		writeErr(w, http.StatusNotFound, "unknown invite")
		return
	}
	if err != nil {
		writeNotSaved(w, err)
		return
	}
	m.audit(r, "info", nil, "Invite link withdrawn")
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Manager) apiUpdateUser(w http.ResponseWriter, r *http.Request) {
	var req accessReq
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !validRole(req.Role) {
		writeErr(w, http.StatusBadRequest, "choose admin, user or customer")
		return
	}
	id := r.PathValue("id")
	var wasAdmin, managed bool
	var name string
	m.store.View(func(d *Data) {
		if u := d.userByID(id); u != nil {
			wasAdmin, managed, name = u.Role == "admin", u.ManagedBySSO, u.Username
		}
	})
	if name == "" {
		writeErr(w, http.StatusNotFound, "unknown user")
		return
	}
	if managed {
		writeErr(w, http.StatusBadRequest, "what this account may do comes from its groups at the sign-in provider; change them there")
		return
	}
	// Making an admin asks for password and code each time.
	promoted := req.Role == "admin" && !wasAdmin
	if promoted && !m.stepUpOK(w, r, req.Password, req.Code) {
		return
	}
	changed := false
	ok, err := m.updateConfirmed(w, r, req.Password, req.Code, func(d *Data, may bool) error {
		u := d.userByID(id)
		if u == nil {
			return errors.New("unknown user")
		}
		if u.Role == "admin" && req.Role != "admin" {
			if u.ID == currentUser(r).ID {
				return errors.New("you cannot take away your own admin role; ask another admin")
			}
			if err := d.adminNeeded(u); err != nil {
				return err
			}
		}
		var acc []Grant
		var err error
		if req.Role == roleCustomer {
			acc, err = d.customerAccess(&req)
		} else {
			acc, err = d.cleanAccess(req.Access)
		}
		if err != nil {
			return err
		}
		if req.Role == "admin" {
			acc = nil
		}
		if u.Role == req.Role && slices.Equal(u.Access, acc) {
			return nil
		}
		if !may && !promoted {
			return errUnconfirmed
		}
		changed = true
		u.Role, u.Access = req.Role, acc
		d.pruneInvites(time.Now()) // links of someone who is no longer an admin
		return nil
	})
	if !ok {
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if changed {
		m.audit(r, "info", nil, fmt.Sprintf("Rights of %q changed (%s)", name, req.Role))
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Manager) apiDeleteUser(w http.ResponseWriter, r *http.Request) {
	password, code, good := confirmFields(w, r)
	if !good {
		return
	}
	id := r.PathValue("id")
	var name string
	ok, err := m.updateConfirmed(w, r, password, code, func(d *Data, may bool) error {
		u := d.userByID(id)
		if u == nil {
			return errors.New("unknown user")
		}
		if u.ID == currentUser(r).ID {
			return errors.New("you cannot remove your own account")
		}
		if u.Role == "admin" {
			if err := d.adminNeeded(u); err != nil {
				return err
			}
		}
		if !may {
			return errUnconfirmed
		}
		name = u.Username
		for i, o := range d.Users {
			if o == u {
				d.Users = append(d.Users[:i], d.Users[i+1:]...)
				break
			}
		}
		keep := d.Invites[:0]
		for _, iv := range d.Invites {
			if iv.UserID != id {
				keep = append(keep, iv)
			}
		}
		d.Invites = keep
		d.pruneInvites(time.Now()) // and the links this user made
		return nil
	})
	if !ok {
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	m.dropUser(id, "")
	m.audit(r, "info", nil, fmt.Sprintf("User %q removed", name))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// apiResetUser makes a one-time link with which a user who lost their
// password or phone sets a new password and authenticator. Asks for the
// admin's password and a code, since the link takes over the account.
func (m *Manager) apiResetUser(w http.ResponseWriter, r *http.Request) {
	var req struct{ Password, Code string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	id := r.PathValue("id")
	if id == currentUser(r).ID {
		writeErr(w, http.StatusBadRequest, "change your own password and authenticator under Settings")
		return
	}
	if m.managedBySSO(id) {
		writeErr(w, http.StatusBadRequest, "this account signs in with single sign-on; there is nothing to reset here")
		return
	}
	disabled := false
	m.store.View(func(d *Data) { disabled = d.userByID(id).disabled() })
	if disabled {
		writeErr(w, http.StatusBadRequest, "this account is disabled; enable it first")
		return
	}
	if !m.stepUpOK(w, r, req.Password, req.Code) {
		return
	}
	token := randomToken(24)
	var name string
	err := m.store.Update(func(d *Data) error {
		u := d.userByID(id)
		if u == nil {
			return errors.New("unknown user")
		}
		name = u.Username
		u.KnownSources = nil
		keep := d.Invites[:0]
		for _, iv := range d.Invites {
			if iv.UserID != id {
				keep = append(keep, iv)
			}
		}
		now := time.Now().UTC()
		d.Invites = append(keep, &Invite{ID: randomToken(9), TokenHash: hashToken(token), UserID: id, Created: now, Expires: now.Add(inviteTTL), By: currentUser(r).Name, ByID: currentUser(r).ID})
		return nil
	})
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	// Whoever is signed in to it now may be why it is reset.
	m.dropUser(id, "")
	m.audit(r, "info", nil, fmt.Sprintf("Sign-in reset link made for %q (valid 48 hours)", name))
	writeJSON(w, http.StatusOK, map[string]any{"token": token})
}

// ---- accepting an invite (not signed in) ---------------------------------

func (m *Manager) findInvite(d *Data, token string) *Invite {
	if token == "" {
		return nil
	}
	h := hashToken(token)
	now := time.Now()
	for _, iv := range d.Invites {
		if subtle.ConstantTimeCompare([]byte(iv.TokenHash), []byte(h)) == 1 && d.inviteLive(iv, now) {
			return iv
		}
	}
	return nil
}

func (m *Manager) apiInviteCheck(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-HassFleet") != "1" {
		writeErr(w, http.StatusForbidden, "missing request header")
		return
	}
	var req struct{ Token string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	ip := clientIP(r)
	if m.tooManyAttempts(ip) {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; wait a few minutes")
		return
	}
	out := map[string]any{}
	m.store.View(func(d *Data) {
		if iv := m.findInvite(d, req.Token); iv != nil {
			out["kind"], out["role"], out["by"], out["expires"] = "new", iv.Role, iv.By, iv.Expires
			role := iv.Role
			if u := d.userByID(iv.UserID); u != nil {
				out["kind"], out["username"], role = "reset", u.Username, u.Role
			}
			if role == roleCustomer {
				out["by"] = itTeam
			}
		}
	})
	if out["kind"] == nil {
		m.sessions.fail(lockKeysIP(ip))
		writeErr(w, http.StatusNotFound, "this link was already used, was withdrawn or has expired; ask an admin for a new one")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Manager) apiInviteAccept(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-HassFleet") != "1" {
		writeErr(w, http.StatusForbidden, "missing request header")
		return
	}
	var req struct{ Token, Username, Password string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	ip := clientIP(r)
	if m.tooManyAttempts(ip) {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; wait a few minutes")
		return
	}
	if err := validPassword(req.Password); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	// The link is checked before the password is hashed, and the try counts
	// while it runs, so that guesses made at once cannot all get through.
	release, ok := m.sessions.reserve(limit{lockKeysIP(ip), maxAttempts})
	if !ok {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; wait a few minutes")
		return
	}
	live := false
	m.store.View(func(d *Data) { live = m.findInvite(d, req.Token) != nil })
	if !live {
		writeErr(w, http.StatusNotFound, errInvalidInvite.Error())
		return // the try stays counted
	}
	// Given back at the end, unless the try found out that a username exists.
	taken, closed := false, false
	defer func() {
		if !taken {
			release()
		}
	}()
	done, ok := m.bcryptTurn(r.Context())
	if !ok {
		writeErr(w, http.StatusServiceUnavailable, errBusy)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	done()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var u *User
	var by string
	reset := false
	err = m.store.Update(func(d *Data) error {
		iv := m.findInvite(d, req.Token)
		if iv == nil {
			return errInvalidInvite
		}
		by = iv.By
		if iv.UserID != "" {
			u = d.userByID(iv.UserID)
			if u == nil {
				return errInvalidInvite
			}
			reset = true
			u.PasswordHash, u.TOTPSecret, u.TOTPLastStep, u.RecoveryHashes, u.Passkeys = string(hash), "", 0, nil, nil
			u.SSOIssuer, u.SSOSubject = "", "" // a way in too
		} else {
			name, err := validUsername(req.Username)
			if err != nil {
				return err
			}
			if d.userByName(name) != nil {
				// Saved, so that the count holds: no error.
				taken, u = true, nil
				if iv.Taken++; iv.Taken >= maxTakenNames {
					closed = true
					d.Invites = slices.DeleteFunc(d.Invites, func(o *Invite) bool { return o == iv })
				}
				return nil
			}
			u = newUser(name, string(hash), iv.Role)
			u.Access = iv.Access
			d.Users = append(d.Users, u)
		}
		for i, o := range d.Invites {
			if o == iv {
				d.Invites = append(d.Invites[:i], d.Invites[i+1:]...)
				break
			}
		}
		return nil
	})
	if errors.Is(err, errInvalidInvite) {
		m.sessions.fail(lockKeysIP(ip))
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if closed {
		m.addEvent(Event{Level: "warning", Text: fmt.Sprintf("Invite link from %s closed: tried with %d usernames that are taken", by, maxTakenNames), IP: ip, Kind: kindSecurity, Unauth: true})
		writeErr(w, http.StatusBadRequest, "that username is taken too, so this link is closed now; ask an admin for a new one")
		return
	}
	if taken {
		writeErr(w, http.StatusBadRequest, "that username is taken; choose another")
		return
	}
	text := fmt.Sprintf("Account created with an invite from %s", by)
	if reset {
		m.dropUser(u.ID, "")
		text = fmt.Sprintf("New password set with a reset link from %s; two-factor and passkeys cleared", by)
	}
	next, ok := m.newSession(u.ID, stateEnroll, ip, samePassword(string(hash)))
	if !ok {
		writeErr(w, http.StatusConflict, "the account was changed meanwhile; log in")
		return
	}
	if old := sessionToken(r); old != "" {
		m.replaceSession(old, next, u.ID)
	}
	setSessionCookie(w, r, next)
	m.addEvent(Event{Level: "info", Text: text, User: u.Username, UserID: u.ID, IP: ip})
	writeJSON(w, http.StatusOK, map[string]string{"next": "enroll"})
}

var errInvalidInvite = errors.New("this link was already used, was withdrawn or has expired; ask an admin for a new one")
