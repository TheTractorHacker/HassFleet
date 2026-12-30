package ha

import (
	"context"
	"net/netip"
	"testing"
)

func TestLocalTarget(t *testing.T) {
	for addr, local := range map[string]bool{
		"127.0.0.1": true, "127.8.9.1": true, "::1": true, "0.0.0.0": true, "::": true, "169.254.169.254": true, "fe80::1": true,
		"224.0.0.1": true, "::ffff:127.0.0.1": true,
		// Home networks, VPNs and the internet.
		"10.1.2.3": false, "172.16.0.9": false, "192.168.1.10": false, "100.64.0.7": false, "fd00::5": false, "203.0.113.7": false,
	} {
		if got := LocalTarget(netip.MustParseAddr(addr)); got != local {
			t.Errorf("LocalTarget(%s) = %v", addr, got)
		}
	}
	for host, only := range map[string]bool{"localhost": true, "127.0.0.1": true, "192.168.1.10": false} {
		if got := OnlyLocalTargets(context.Background(), host); got != only {
			t.Errorf("OnlyLocalTargets(%s) = %v", host, got)
		}
	}
}
