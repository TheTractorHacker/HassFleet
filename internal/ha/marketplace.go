package ha

// Home Assistant 2026.11 replaced HACS with its own Marketplace. Nothing from
// it installs or updates for a user who has not accepted its warning, and that
// is kept per user: what a person accepted in Home Assistant does not count for
// the app connector, which acts as the Supervisor's user.

import (
	"context"
	"errors"
	"strconv"
	"strings"
)

// marketplacePlatform is the platform of the update entities of the Marketplace.
const marketplacePlatform = "marketplace"

// release is the year and month of a Home Assistant version such as
// "2026.11.3".
func release(version string) (year, month int, ok bool) {
	parts := strings.Split(version, ".")
	if len(parts) < 3 {
		return 0, 0, false
	}
	year, err1 := strconv.Atoi(parts[0])
	month, err2 := strconv.Atoi(parts[1])
	return year, month, err1 == nil && err2 == nil
}

// HasMarketplace tells whether that version has the Marketplace.
func HasMarketplace(version string) bool {
	year, month, ok := release(version)
	return ok && (year > 2026 || year == 2026 && month >= 11)
}

// WarningKnown tells whether HassFleet shows the Marketplace warning of that
// version. Home Assistant's API gives neither the text nor its version, so these
// are only the releases it was compared with: a newer warning is accepted in
// Home Assistant itself.
func WarningKnown(version string) bool {
	year, month, ok := release(version)
	return ok && year == 2026 && (month == 11 || month == 12)
}

// ErrWarningUnknown is why the warning is not accepted from here.
var ErrWarningUnknown = errors.New("HassFleet does not know the Marketplace warning of this version of Home Assistant; accept it in Home Assistant itself")

// marketplaceUpdates tells which of the update entities are the Marketplace's.
func marketplaceUpdates(ws *wsConn, ids []string) (map[string]bool, error) {
	var entries map[string]*struct {
		Platform string `json:"platform"`
	}
	if err := ws.call(map[string]any{"type": "config/entity_registry/get_entries", "entity_ids": ids}, &entries); err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for id, e := range entries {
		if e != nil && e.Platform == marketplacePlatform {
			out[id] = true
		}
	}
	return out, nil
}

// warningAccepted tells whether the user of the token accepted the warning.
func warningAccepted(ws *wsConn) (bool, error) {
	var info struct {
		Accepted *bool `json:"warning_accepted"`
	}
	if err := ws.call(map[string]any{"type": "marketplace/info"}, &info); err != nil {
		return false, err
	}
	if info.Accepted == nil {
		return false, errors.New("Home Assistant did not say whether the warning is accepted")
	}
	return *info.Accepted, nil
}

// readMarketplace marks the updates that come from the Marketplace and, when
// there are any, says whether its warning is accepted. What cannot be read is
// left unsaid.
func readMarketplace(ws *wsConn, st *Status) {
	var ids []string
	for _, u := range st.Updates {
		if entityPattern.MatchString(u.EntityID) {
			ids = append(ids, u.EntityID)
		}
	}
	if len(ids) == 0 || !HasMarketplace(st.Version) {
		return
	}
	theirs, err := marketplaceUpdates(ws, ids)
	if err != nil || len(theirs) == 0 {
		return
	}
	for i := range st.Updates {
		st.Updates[i].Marketplace = theirs[st.Updates[i].EntityID]
	}
	if accepted, err := warningAccepted(ws); err == nil {
		st.MarketplaceAccepted = &accepted
	}
}

// needsAcceptance tells whether the update is one of the Marketplace whose
// warning is not accepted.
func (c *Client) needsAcceptance(ctx context.Context, entityID string) bool {
	ctx, cancel := context.WithTimeout(ctx, shortCall)
	defer cancel()
	ws, err := c.dialWS(ctx)
	if err != nil {
		return false
	}
	defer ws.c.Close()
	theirs, err := marketplaceUpdates(ws, []string{entityID})
	if err != nil || !theirs[entityID] {
		return false
	}
	accepted, err := warningAccepted(ws)
	return err == nil && !accepted
}

// AcceptMarketplace accepts the Marketplace warning for the user of the token,
// with Home Assistant's own command. Only call it for a person who was shown
// the warning and agreed to it.
func (c *Client) AcceptMarketplace(ctx context.Context) error {
	version, err := c.Check(ctx)
	if err != nil {
		return err
	}
	if !WarningKnown(version) {
		return ErrWarningUnknown
	}
	ws, err := c.dialWS(ctx)
	if err != nil {
		return err
	}
	defer ws.c.Close()
	if err := ws.call(map[string]any{"type": "marketplace/warning/accept"}, nil); err != nil {
		return err
	}
	accepted, err := warningAccepted(ws)
	if err != nil {
		return err
	}
	if !accepted {
		return errors.New("Home Assistant still says the warning is not accepted")
	}
	return nil
}
