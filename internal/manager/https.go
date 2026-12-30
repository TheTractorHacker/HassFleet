package manager

// HTTPS. HassFleet serves plain HTTP and a reverse proxy adds the encryption.
// An admin can have the dashboard refuse to work without it, which is off
// unless switched on: HASSFLEET_REQUIRE_HTTPS overrides the setting, also to
// get back in when the proxy is gone. Connectors are not concerned: they bring
// their own encryption.

import (
	"net/http"
	"strings"
)

const errNeedsHTTPS = "this dashboard only works over HTTPS; open it at its https:// address"

func (m *Manager) httpsRequired() bool {
	switch m.cfg.RequireHTTPS {
	case "true":
		return true
	case "false":
		return false
	}
	on := false
	m.store.View(func(d *Data) { on = d.RequireHTTPS })
	return on
}

// refusedPlain tells whether r is turned away for not coming over HTTPS. At
// localhost a browser is on this machine, or comes through a tunnel.
func (m *Manager) refusedPlain(r *http.Request) bool {
	return !secureRequest(r) && !isLocalName(hostOnly(r.Host)) && m.httpsRequired()
}

// httpsOnly refuses everything of the API but the state, which says why.
func (m *Manager) httpsOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/api/state" && m.refusedPlain(r) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": errNeedsHTTPS, "https_required": true})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (m *Manager) apiPutHTTPS(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Require        bool `json:"require"`
		Password, Code string
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if m.cfg.RequireHTTPS != "" {
		writeErr(w, http.StatusBadRequest, "this is set by HASSFLEET_REQUIRE_HTTPS on the server")
		return
	}
	// Only from a connection that would still work after.
	if req.Require && !secureRequest(r) {
		writeErr(w, http.StatusBadRequest, "open the dashboard over https:// first, then switch this on; otherwise you would lock yourself out")
		return
	}
	changed := false
	ok, err := m.updateConfirmed(w, r, req.Password, req.Code, func(d *Data, may bool) error {
		if d.RequireHTTPS == req.Require {
			return nil
		}
		if !may {
			return errUnconfirmed
		}
		d.RequireHTTPS, changed = req.Require, true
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
		state := "off"
		if req.Require {
			state = "on"
		}
		m.audit(r, "info", nil, "Require HTTPS switched "+state)
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// untrustedForwarder is the address of whoever passed r on and said so, when
// that is not a proxy the owner listed: then everyone who comes through it
// counts as that one address. "" otherwise.
func (m *Manager) untrustedForwarder(r *http.Request) string {
	said := false
	for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Proto", "X-Real-IP", "Forwarded"} {
		said = said || r.Header.Get(h) != ""
	}
	// An address put in the place of a proxy's has no port, see proxy.go.
	peer, ok := hop(r.RemoteAddr)
	if !said || !ok || strings.HasSuffix(r.RemoteAddr, ":0") {
		return ""
	}
	for _, p := range m.proxies {
		if p.Contains(peer) {
			return ""
		}
	}
	return peer.String()
}
