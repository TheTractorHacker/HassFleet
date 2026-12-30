package ha_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
)

const (
	z2m      = "update.zigbee2mqtt_update"
	mushroom = "update.mushroom_update"
	coreID   = "update.home_assistant_core_update"
)

// failures runs an installation and collects what failed.
func failures(c *ha.Client, ids ...string) (map[string]ha.InstallFailure, error) {
	out := map[string]ha.InstallFailure{}
	err := c.Install(context.Background(), ids, false, func(_ string, f *ha.InstallFailure) {
		if f != nil {
			out[f.EntityID] = *f
		}
	})
	return out, err
}

// The reason Home Assistant answers with is passed on, a direct connection
// says only that there is one, and one failure does not stop the others.
func TestInstallReasons(t *testing.T) {
	srv := hatest.New(t)
	direct, err := ha.NewDirect(srv.URL, hatest.Token)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []*ha.Client{ha.New(srv.URL, hatest.Token), direct} {
		before := len(srv.Installed())
		srv.FailInstall(z2m, 500, "The download failed:\nno\x00 space "+strings.Repeat("x", 6000))
		srv.FailInstall(mushroom, 400, "No update available for "+mushroom)
		got, err := failures(c, z2m, mushroom, "update.gone", coreID)
		if err == nil {
			t.Fatal("no error")
		}
		why, short := got[z2m].Reason, "No update available for "+mushroom
		if c == direct {
			short = "Home Assistant reported an error; the HassFleet log has what it said"
			if why != short {
				t.Fatalf("direct reason: %q", why)
			}
		} else if !strings.HasPrefix(why, "The download failed: no  space xxx") || len(why) > 2503 {
			t.Fatalf("reason: %d %q", len(why), why)
		}
		if got[z2m].NeedsAcceptance || got[mushroom].Reason != short || got["update.gone"].Reason == "" || len(got) != 3 {
			t.Fatalf("failures: %+v", got)
		}
		if n := len(srv.Installed()) - before; n != 3 {
			t.Fatalf("asked %d times", n)
		}
	}
	// An error without words is a failure all the same.
	srv.FailInstall(z2m, 500, "")
	got, _ := failures(ha.New(srv.URL, hatest.Token), z2m)
	if f, ok := got[z2m]; !ok || f.Reason != "" {
		t.Fatalf("failures: %+v", got)
	}
}

// Core restarts while it updates: a call that is dropped or times out on the
// way is no failure, an error that Home Assistant words is.
func TestInstallRestartIsNoFailure(t *testing.T) {
	srv := hatest.New(t)
	c := ha.New(srv.URL, hatest.Token)
	for _, x := range []struct {
		id     string
		status int
		why    string
		failed bool
	}{
		{coreID, 0, "", false},
		{coreID, 502, "Bad gateway", false},
		{coreID, 500, "", false},
		{coreID, 500, "Error updating Home Assistant Core: not enough space", true},
		{z2m, 0, "", false},
		{z2m, 504, "Timeout", false},
	} {
		srv.FailInstall(x.id, x.status, x.why)
		got, _ := failures(c, x.id)
		if _, failed := got[x.id]; failed != x.failed {
			t.Errorf("%s %d %q: %+v", x.id, x.status, x.why, got)
		}
	}
}

// The Marketplace refuses until the user HassFleet acts as accepted, which
// only AcceptMarketplace does.
func TestMarketplaceWarning(t *testing.T) {
	srv := hatest.New(t)
	srv.SetMarketplace(z2m)
	c := ha.New(srv.URL, hatest.Token)
	ctx := context.Background()

	marked := func() (mine, others bool, accepted *bool) {
		st, err := c.Status(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, u := range st.Updates {
			if u.EntityID == z2m {
				mine = u.Marketplace
			} else {
				others = others || u.Marketplace
			}
		}
		return mine, others, st.MarketplaceAccepted
	}
	mine, others, accepted := marked()
	if !mine || others || accepted == nil || *accepted {
		t.Fatalf("status: %v %v %v", mine, others, accepted)
	}
	got, _ := failures(c, z2m)
	if f := got[z2m]; f.Reason != hatest.NotAccepted || !f.NeedsAcceptance {
		t.Fatalf("failure: %+v", f)
	}
	if srv.Accepted(hatest.Token) {
		t.Fatal("installing accepted the warning")
	}

	// A version whose warning HassFleet does not know is left alone.
	srv.SetVersion("2027.1.0")
	if err := c.AcceptMarketplace(ctx); !errors.Is(err, ha.ErrWarningUnknown) || srv.Accepted(hatest.Token) {
		t.Fatalf("2027.1: %v", err)
	}
	srv.SetVersion("2026.12.4")
	if err := ha.New(srv.URL, hatest.UserToken).AcceptMarketplace(ctx); err == nil || !strings.HasPrefix(err.Error(), "unauthorized") {
		t.Fatalf("not an admin: %v", err)
	}
	if err := c.AcceptMarketplace(ctx); err != nil || !srv.Accepted(hatest.Token) {
		t.Fatalf("accept: %v", err)
	}
	if _, _, accepted := marked(); accepted == nil || !*accepted {
		t.Fatalf("after: %v", accepted)
	}
	if got, err := failures(c, z2m); err != nil || len(got) != 0 {
		t.Fatalf("install: %v %+v", err, got)
	}
}

func TestMarketplaceVersions(t *testing.T) {
	for v, want := range map[string][2]bool{
		"2026.10.4": {false, false}, "2026.11.0": {true, true}, "2026.12.4": {true, true},
		"2027.1.0": {true, false}, "": {false, false}, "dev": {false, false},
	} {
		if got := [2]bool{ha.HasMarketplace(v), ha.WarningKnown(v)}; got != want {
			t.Errorf("%q: %v, want %v", v, got, want)
		}
	}
}

// A direct address may lead elsewhere by the time of the install, so only words
// known from Home Assistant are passed on of what it says.
func TestDirectReasonsAreNotPassedOn(t *testing.T) {
	srv := hatest.New(t)
	c, err := ha.NewDirect(srv.URL, hatest.Token)
	if err != nil {
		t.Fatal(err)
	}
	srv.FailInstall(z2m, 500, "secret of an internal service")
	got, err := failures(c, z2m)
	if f := got[z2m]; f.Reason == "" || strings.Contains(f.Reason, "secret") || strings.Contains(fmt.Sprint(err), "secret") {
		t.Fatalf("failure: %+v %v", f, err)
	}
	srv.FailInstall(z2m, 500, hatest.NotAccepted)
	if got, _ := failures(c, z2m); got[z2m].Reason != hatest.NotAccepted {
		t.Fatalf("known words: %+v", got)
	}
}
