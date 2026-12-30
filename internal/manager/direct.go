package manager

// Trying the address of a direct connection. The manager connects to what is
// typed in, so what staff who are not admins can do with that is bounded: no
// address that leads back to HassFleet's own machine (see ha.LocalTarget), and
// only so many tries.

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
)

var (
	// A person who is not an admin can try this many addresses or tokens at
	// once, then one in a while.
	tryBurst = 10
	tryEvery = 10 * time.Second
)

const errTooManyTries = "that is a lot of connection attempts in a short time; wait a minute and try again"

var errLocalAddress = errors.New("that address leads back to HassFleet's own machine, or only to its own network link; use the address of Home Assistant on the network, such as http://192.168.1.10:8123")

// takeTry takes one of a person's connection attempts; false when none is
// left.
func (m *Manager) takeTry(userID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	b := m.tries[userID]
	if b == nil {
		b = &eventBudget{left: float64(tryBurst), at: now}
		m.tries[userID] = b
	}
	b.left = min(float64(tryBurst), b.left+float64(max(0, now.Sub(b.at)))/float64(tryEvery))
	b.at = now
	if b.left < 1 {
		return false
	}
	b.left--
	return true
}

// mayTry answers for the caller when they have tried too often.
func (m *Manager) mayTry(w http.ResponseWriter, r *http.Request) bool {
	if m.isAdmin(r) || m.takeTry(currentUser(r).ID) {
		return true
	}
	writeErr(w, http.StatusTooManyRequests, errTooManyTries)
	return false
}

// writeLocalAddress refuses an address that leads back here. An admin also
// reads how the operator can allow it.
func (m *Manager) writeLocalAddress(w http.ResponseWriter, r *http.Request, err error) {
	why := err.Error()
	if m.isAdmin(r) {
		why += ". For a Home Assistant on this machine, set HASSFLEET_ALLOW_LOCAL_DIRECT=true"
	}
	writeErr(w, http.StatusBadRequest, why)
}

// guardAddress makes c refuse addresses that lead back here, and says so
// right away when that is all the address has.
func (m *Manager) guardAddress(ctx context.Context, c *ha.Client) error {
	if m.cfg.AllowLocalDirect {
		return nil
	}
	c.Guard()
	base := c.BaseURL
	if u, err := url.Parse(base); err != nil || u.Host == "" {
		base = "http://" + base
	}
	u, err := url.Parse(base)
	if err != nil {
		return nil // NewDirect took it; connecting says what is wrong
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if ha.OnlyLocalTargets(ctx, u.Hostname()) {
		return errLocalAddress
	}
	return nil
}
