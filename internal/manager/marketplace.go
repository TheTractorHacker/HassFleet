package manager

// Home Assistant's Marketplace installs and updates nothing for a user who has
// not accepted its warning. A person who may install updates on a home can
// accept it from HassFleet, for the user HassFleet acts as there, after being
// shown the warning. It is never done by itself, also not by installing.

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// What can be done about the Marketplace warning of a home.
const (
	marketAccept    = "accept"    // it needs accepting, and HassFleet can
	marketOpen      = "open"      // needs it, in Home Assistant: HassFleet does not know this warning
	marketDenied    = "denied"    // needs it, and the owner switched installing updates off
	marketConnector = "connector" // an older connector cannot tell
)

// marketplaceState says which of them holds, or "" when nothing is to be done.
// Call with m.mu held.
func marketplaceState(in Instance, l *live) string {
	st := l.status
	if st == nil || st.NotRunning || l.notRunning || !ha.HasMarketplace(st.Version) {
		return ""
	}
	if in.Mode != "direct" && semverLess(l.connectorVersion, reasonsSince) {
		// Which updates are the Marketplace's it does not say.
		if slices.ContainsFunc(st.Updates, func(u ha.Update) bool { return u.Kind == "other" && u.CanInstall }) {
			return marketConnector
		}
		return ""
	}
	switch {
	case st.MarketplaceAccepted == nil || *st.MarketplaceAccepted:
		return ""
	case !slices.ContainsFunc(st.Updates, func(u ha.Update) bool { return u.Marketplace }):
		return ""
	case l.denies(proto.DeniedInstall):
		return marketDenied
	case !ha.WarningKnown(st.Version):
		return marketOpen
	}
	return marketAccept
}

// canAccept says why the warning of a home cannot be accepted now, or "". Call
// with m.mu held.
func canAccept(in Instance, l *live) string {
	switch {
	case !l.isOnline(in.Mode) || l.status == nil:
		return in.Name + " is offline"
	case l.denies(proto.DeniedInstall):
		return ownerDenies(in, "installing updates")
	}
	switch marketplaceState(in, l) {
	case marketAccept:
		return ""
	case marketOpen:
		return ha.ErrWarningUnknown.Error()
	case marketConnector:
		return "update the HassFleet Connector on " + in.Name + " to " + reasonsSince + " to accept the warning from here"
	}
	return in.Name + " has no Marketplace update that waits for the warning"
}

// acceptMarketplace accepts the warning on one home. tried is false when it was
// refused before the home was asked. user is the Home Assistant user it was
// accepted for.
func (m *Manager) acceptMarketplace(in Instance) (user string, tried bool, err error) {
	m.mu.Lock()
	l := m.getLive(in.ID)
	why := canAccept(in, l)
	if why == "" {
		user = l.status.User
	}
	m.mu.Unlock()
	if why != "" {
		return "", false, errors.New(why)
	}
	if in.Mode == "direct" {
		var c *ha.Client
		if c, err = m.directClient(in); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			err = c.AcceptMarketplace(ctx)
		}
	} else {
		var resp *proto.Response
		resp, err = m.call(in.ID, proto.Request{Op: proto.OpAcceptMarketplace}, 40*time.Second)
		if resp != nil && resp.Error == "operation not allowed" {
			return user, true, errors.New("update the HassFleet Connector on " + in.Name + " to " + reasonsSince + " to accept the warning from here")
		}
	}
	switch {
	case err == nil:
		return user, true, nil
	case strings.HasPrefix(err.Error(), "unauthorized"):
		return user, true, errors.New("only an administrator of Home Assistant may accept it, and the user HassFleet acts as is not one")
	}
	return user, true, outside(errors.New(shownLine(err.Error(), maxError)))
}

type notAccepted struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Error string `json:"error"`
}

// apiAcceptMarketplace accepts the warning on the homes a person ticked. It
// takes their agreement and, like other sensitive changes, confirming it's
// them.
func (m *Manager) apiAcceptMarketplace(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs            []string `json:"ids"`
		Agreed         bool     `json:"agreed"`
		Password, Code string
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(req.IDs) == 0 || len(req.IDs) > 200 {
		writeErr(w, http.StatusBadRequest, "choose the homes")
		return
	}
	var list []asking
	seen := map[string]bool{}
	for _, id := range req.IDs {
		in, by, level := m.askedBy(currentUser(r).ID, id)
		if level < lvlUpdate {
			writeErr(w, http.StatusForbidden, "you may not install updates on one of these homes")
			return
		}
		if !seen[id] {
			seen[id] = true
			list = append(list, asking{in, by})
		}
	}
	if !req.Agreed {
		writeErr(w, http.StatusBadRequest, "read the warning and tick that you agree")
		return
	}
	if !m.confirmFor(w, r, req.Password, req.Code) {
		return
	}
	// Many homes, some slow to answer, can take longer than other answers.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(20 * time.Minute))
	u := currentUser(r)
	accepted, failed := []string{}, []notAccepted{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
	for _, q := range list {
		in, by := q.in, q.by
		slots <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() { <-slots; wg.Done() }()
			var user string
			var tried bool
			err := errors.New(in.Name + " was removed, or the right to update it was")
			// Rights can change while the homes before it are asked.
			cur, ok := m.stillMay(u.ID, in.ID, lvlUpdate)
			if ok {
				user, tried, err = m.acceptMarketplace(by.named(cur))
			}
			if err == nil {
				text := "Marketplace warning accepted"
				if user != "" {
					text += " for the Home Assistant user " + user
				}
				m.auditAsOf(r, "info", cur, by, text)
				m.noteAccepted(in.ID)
			} else if tried {
				m.auditAsOf(r, "warning", cur, by, "Marketplace warning not accepted: "+err.Error())
			}
			if tried {
				// Also after an error: an answer that got lost may have been a yes.
				// Not waited for: a slow home would hold up the others.
				go m.refresh(in.ID)
			}
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				accepted = append(accepted, in.ID)
				return
			}
			why := err.Error()
			var out outsideError
			if u.Role == roleCustomer && errors.As(err, &out) {
				why = "Home Assistant did not accept it; your IT team can see why"
			}
			failed = append(failed, notAccepted{ID: in.ID, Name: in.Name, Error: why})
		}()
	}
	wg.Wait()
	writeJSON(w, http.StatusOK, map[string]any{"accepted": accepted, "failed": failed})
}

// noteAccepted shows the warning of a home as accepted, which Home Assistant has
// just confirmed, without waiting for the status to be read.
func (m *Manager) noteAccepted(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if l := m.live[id]; l != nil && l.status != nil && l.status.MarketplaceAccepted != nil {
		// A new one: the old may be being sent to someone.
		next, yes := *l.status, true
		next.MarketplaceAccepted = &yes
		l.status = &next
	}
}

// forgetReasons takes the errors out of a running update, for someone who may
// not know of it.
func forgetReasons(run []runItem) {
	for i := range run {
		run[i].Failed, run[i].Reason, run[i].NeedsAcceptance = false, "", false
	}
}
