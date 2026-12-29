package manager

// Confirming it's you before a step that hands out or deletes what HassFleet
// holds of a home: with password and code, with a passkey, or for an account
// without a password by signing in at the provider again. It counts for a few
// minutes, for this session only.

import (
	"encoding/base64"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

const unlockLife = ssoConfirmLife

// justConfirmed tells whether the caller confirmed a moment ago.
func (m *Manager) justConfirmed(r *http.Request) bool {
	u := currentUser(r)
	managed := m.managedBySSO(u.ID)
	ok := false
	m.sessions.with(u.Token, func(s *session) {
		if managed {
			ok = time.Since(s.confirmed) < ssoConfirmLife
		} else {
			ok = time.Since(s.unlocked) < unlockLife
		}
	})
	return ok
}

// confirmFor lets a step go ahead when the caller confirmed a moment ago, or
// sends password and code with it. Otherwise it answers 403 and says so.
func (m *Manager) confirmFor(w http.ResponseWriter, r *http.Request, password, code string) bool {
	return m.justConfirmed(r) || m.confirmNow(w, r, password, code)
}

// confirmNow checks what was sent now, whatever was confirmed before. Otherwise
// it answers 403 and says so.
func (m *Manager) confirmNow(w http.ResponseWriter, r *http.Request, password, code string) bool {
	// With nothing to check there is no wrong attempt to count or record.
	if password == "" && code == "" && !m.managedBySSO(currentUser(r).ID) {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "confirm it's you first", "confirm": true})
		return false
	}
	return m.stepUpOK(w, r, password, code)
}

func (m *Manager) unlock(r *http.Request) {
	m.sessions.with(currentUser(r).Token, func(s *session) { s.unlocked = time.Now() })
}

// apiConfirm confirms with password and code.
func (m *Manager) apiConfirm(w http.ResponseWriter, r *http.Request) {
	var req struct{ Password, Code string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	// Only what was checked just now opens a new window: an open one must not
	// renew itself on a request that proves nothing.
	if !m.justConfirmed(r) {
		if !m.confirmNow(w, r, req.Password, req.Code) {
			return
		}
		m.unlock(r)
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// passkeyUser is the caller with the passkeys of this address.
func (m *Manager) passkeyUser(id, rpid string) (user waUser, ok bool) {
	m.store.View(func(d *Data) {
		if u := d.userByID(id); u != nil && !u.ManagedBySSO {
			cp := *u
			cp.Passkeys = slices.Clone(u.Passkeys)
			user = waUser{u: &cp, rpid: rpid}
		}
	})
	return user, user.u != nil && len(user.WebAuthnCredentials()) > 0
}

var errNoPasskey = errors.New("you have no passkey for this address; use your password and code")

// apiConfirmPasskeyBegin asks for one of the caller's own passkeys.
func (m *Manager) apiConfirmPasskeyBegin(w http.ResponseWriter, r *http.Request) {
	wa, rpid, err := m.relyingParty(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	u := currentUser(r)
	user, ok := m.passkeyUser(u.ID, rpid)
	if !ok {
		writeErr(w, http.StatusBadRequest, errNoPasskey.Error())
		return
	}
	opts, data, err := wa.BeginLogin(user, webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	m.sessions.with(u.Token, func(s *session) { s.waConfirm = data })
	writeJSON(w, http.StatusOK, opts)
}

func (m *Manager) apiConfirmPasskeyFinish(w http.ResponseWriter, r *http.Request) {
	wa, rpid, err := m.relyingParty(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	u := currentUser(r)
	var data *webauthn.SessionData
	// Each challenge is answered once.
	m.sessions.with(u.Token, func(s *session) { data, s.waConfirm = s.waConfirm, nil })
	user, ok := m.passkeyUser(u.ID, rpid)
	if data == nil || !ok {
		writeErr(w, http.StatusBadRequest, "that took too long; try again")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	cred, err := wa.FinishLogin(user, *data, r)
	if err != nil || cred == nil || cred.Authenticator.CloneWarning {
		m.addEvent(Event{Level: "warning", Text: "Passkey not accepted for a sensitive change", User: u.Name, UserID: u.ID, IP: clientIP(r), Kind: kindSecurity})
		writeErr(w, http.StatusForbidden, "the passkey was not accepted")
		return
	}
	now := time.Now().UTC()
	id := base64.RawURLEncoding.EncodeToString(cred.ID)
	_ = m.store.UpdateKeep(func(d *Data) error {
		if x := d.userByID(u.ID); x != nil {
			for i := range x.Passkeys {
				if x.Passkeys[i].ID == id {
					x.Passkeys[i].Credential.Authenticator = cred.Authenticator
					x.Passkeys[i].LastUsed = &now
				}
			}
		}
		return nil
	})
	m.unlock(r)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
