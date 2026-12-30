package ha

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDirectAddresses(t *testing.T) {
	for _, ok := range []string{"192.168.1.10:8123", "http://ha.local:8123/", "https://example.com/ha/api"} {
		if _, err := NewDirect(ok, "t"); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "http://", "ftp://ha.local", "http://a:b@ha.local", "ha.local/x?y=", "http://ha.local/#", "http://ha.local/?"} {
		if _, err := NewDirect(bad, "t"); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestDirectDoesNotFollowRedirects(t *testing.T) {
	ctx := context.Background()
	var reached atomic.Int32
	inside := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached.Add(1)
		_, _ = w.Write([]byte(`{"version":"1"}`))
	}))
	defer inside.Close()
	away := httptest.NewServer(http.RedirectHandler(inside.URL, http.StatusTemporaryRedirect))
	defer away.Close()
	c, err := NewDirect(away.URL, "t")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Check(ctx); err == nil || !strings.Contains(err.Error(), "redirects") {
		t.Fatalf("check: %v", err)
	}
	if err := c.Install(ctx, []string{"update.x"}, false, nil); err == nil {
		t.Fatal("install followed a redirect")
	}
	if err := c.Restart(ctx, RestartCore); err == nil {
		t.Fatal("restart followed a redirect")
	}
	if _, err := c.DownloadBackup(ctx, "abc", "backup.local", io.Discard); err == nil {
		t.Fatal("download followed a redirect")
	}
	if n := reached.Load(); n != 0 {
		t.Fatalf("%d requests went where the redirect led", n)
	}
}

func TestDirectErrorsLeaveOutTheAnswer(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "TOP-SECRET", http.StatusInternalServerError)
	}))
	defer srv.Close()
	direct, err := NewDirect(srv.URL, "t")
	if err != nil {
		t.Fatal(err)
	}
	calls := map[string]func(c *Client) error{
		"check":    func(c *Client) error { _, err := c.Check(ctx); return err },
		"restart":  func(c *Client) error { return c.Restart(ctx, RestartCore) },
		"download": func(c *Client) error { _, err := c.DownloadBackup(ctx, "abc", "backup.local", io.Discard); return err },
	}
	for name, call := range calls {
		if err := call(direct); err == nil || !strings.Contains(err.Error(), "500") || strings.Contains(err.Error(), "TOP-SECRET") {
			t.Errorf("direct %s: %v", name, err)
		}
		// A connector is next to its Home Assistant and passes it on.
		if err := call(New(srv.URL, "t")); err == nil || !strings.Contains(err.Error(), "TOP-SECRET") {
			t.Errorf("connector %s: %v", name, err)
		}
	}
}
