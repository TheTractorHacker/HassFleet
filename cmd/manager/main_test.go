package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The app's configuration sets the trusted proxies; without it, the
// environment or nothing.
func TestTrustedProxiesOption(t *testing.T) {
	dir := t.TempDir()
	if got := trustedProxies(dir, ""); got != "" {
		t.Fatalf("by default: %q", got)
	}
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(dir, "options.json"), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"trusted_proxies":["192.168.1.5","172.30.33.0/24"]}`)
	if got := trustedProxies(dir, ""); got != "192.168.1.5,172.30.33.0/24" {
		t.Fatalf("option: %q", got)
	}
	write(`{"trusted_proxies":[]}`)
	if got := trustedProxies(dir, "10.0.0.1"); got != "10.0.0.1" {
		t.Fatalf("empty option: %q", got)
	}
}

func TestProxyProtocolOption(t *testing.T) {
	dir := t.TempDir()
	raw := `{"trusted_proxies":["192.168.1.5"],"proxy_protocol_from":["10.0.0.2","10.0.1.0/24"]}`
	if err := os.WriteFile(filepath.Join(dir, "options.json"), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := proxyProtocolFrom(dir, ""); got != "10.0.0.2,10.0.1.0/24" {
		t.Fatalf("got %q", got)
	}
	if got := trustedProxies(dir, ""); got != "192.168.1.5" {
		t.Fatalf("trusted proxies: got %q", got)
	}
}
