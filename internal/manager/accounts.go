package manager

// Ending sessions and switching accounts off.
//
// A disabled account keeps what it signs in with, marked so that none of it
// works: a "!" before the password hash, before the address of each passkey
// and before who it is at the sign-in provider. There is no field of its own
// for it, so that an older HassFleet, which would drop one, cannot sign the
// account in with them either.

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

const offMark = "!"

func (u *User) disabled() bool { return u != nil && strings.HasPrefix(u.PasswordHash, offMark) }

func (u *User) setDisabled(off bool) {
	if off == u.disabled() {
		return
	}
	mark := func(s string) string {
		if off {
			return offMark + s
		}
		return strings.TrimPrefix(s, offMark)
	}
	u.PasswordHash = mark(u.PasswordHash)
	keys := slices.Clone(u.Passkeys)
	for i := range keys {
		keys[i].RPID = mark(keys[i].RPID)
	}
	u.Passkeys = keys
	if u.SSOSubject != "" {
		u.SSOSubject = mark(u.SSOSubject)
	}
}

// apiLogoutAll ends every session of the caller, this one too.
func (m *Manager) apiLogoutAll(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	m.audit(r, "info", nil, "Signed out everywhere")
	m.dropUser(u.ID, "")
	clearSessionCookies(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// apiEndSessions lets an admin end the sessions of someone else.
func (m *Manager) apiEndSessions(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == currentUser(r).ID {
		writeErr(w, http.StatusBadRequest, "to end your own sessions, use Sign out everywhere under Settings › Security")
		return
	}
	var name string
	m.store.View(func(d *Data) {
		if u := d.userByID(id); u != nil {
			name = u.Username
		}
	})
	if name == "" {
		writeErr(w, http.StatusNotFound, "unknown user")
		return
	}
	n := m.dropUser(id, "")
	if n > 0 {
		m.audit(r, "info", nil, fmt.Sprintf("Sessions of %q ended", name))
	}
	writeJSON(w, http.StatusOK, map[string]int{"ended": n})
}

// apiDisableUser switches an account off, or on again.
func (m *Manager) apiDisableUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Disabled       *bool
		Password, Code string
	}
	if err := readJSON(r, &req); err != nil || req.Disabled == nil {
		writeErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	id, off := r.PathValue("id"), *req.Disabled
	if id == currentUser(r).ID {
		writeErr(w, http.StatusBadRequest, "you cannot disable your own account")
		return
	}
	var name string
	changed, unknown := false, false
	ok, err := m.updateConfirmed(w, r, req.Password, req.Code, func(d *Data, may bool) error {
		u := d.userByID(id)
		if u == nil {
			unknown = true
			return errors.New("unknown user")
		}
		name = u.Username
		if u.disabled() == off {
			return nil
		}
		if off && u.Role == "admin" {
			if err := d.adminNeeded(u); err != nil {
				return err
			}
		}
		if !may {
			return errUnconfirmed
		}
		u.setDisabled(off)
		changed = true
		if off {
			u.KnownSources = nil
			// A reset link would be a way back in.
			d.Invites = slices.DeleteFunc(d.Invites, func(iv *Invite) bool { return iv.UserID == id })
			d.pruneInvites(time.Now()) // and the links this user made
		}
		return nil
	})
	switch {
	case !ok:
		return
	case unknown:
		writeErr(w, http.StatusNotFound, err.Error())
		return
	case err != nil:
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if off {
		m.dropUser(id, "")
	}
	if changed {
		what := "enabled"
		if off {
			what = "disabled"
		}
		m.audit(r, "info", nil, fmt.Sprintf("User %q %s", name, what))
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
