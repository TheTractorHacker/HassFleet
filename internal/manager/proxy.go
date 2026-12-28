package manager

// Reverse proxies. Behind one, every request comes from the proxy's address,
// which would make all people share one sign-in limit. A proxy tells the real
// address in X-Forwarded-For, but so can anyone else, so the header is only
// read from addresses that the owner listed as trusted. None by default.

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

// parseProxies reads a list of addresses and networks, such as
// "192.168.1.5, 172.30.32.0/23", separated by commas or spaces.
// what names the list in an error.
func parseProxies(what, list string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, s := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' || r == '\n' }) {
		p, err := netip.ParsePrefix(s)
		if err != nil {
			a, aerr := netip.ParseAddr(s)
			if aerr != nil || a.Zone() != "" {
				return nil, fmt.Errorf("%s: %q is not an IP address or network", what, s)
			}
			a = a.Unmap()
			p = netip.PrefixFrom(a, a.BitLen())
		}
		out = append(out, p)
	}
	return out, nil
}

// hop reads one address of X-Forwarded-For or a connection, with or without
// a port.
func hop(s string) (netip.Addr, bool) {
	s = strings.TrimSpace(s)
	a, err := netip.ParseAddr(s)
	if err != nil {
		ap, perr := netip.ParseAddrPort(s)
		if perr != nil {
			return netip.Addr{}, false
		}
		a = ap.Addr()
	}
	return a.Unmap().WithZone(""), true
}

// forwardedClient is who a request from remote is from. For a trusted proxy
// that is the last address in X-Forwarded-For that is not a trusted proxy
// itself; what stands before it was written by someone we do not trust.
func forwardedClient(trusted []netip.Prefix, remote string, forwarded []string) (netip.Addr, bool) {
	isProxy := func(a netip.Addr) bool {
		return slices.ContainsFunc(trusted, func(p netip.Prefix) bool { return p.Contains(a) })
	}
	peer, ok := hop(remote)
	if !ok || !isProxy(peer) || len(forwarded) == 0 {
		return netip.Addr{}, false
	}
	var client netip.Addr
	list := strings.Split(strings.Join(forwarded, ","), ",")
	for i := len(list) - 1; i >= 0; i-- {
		a, ok := hop(list[i])
		if !ok {
			break
		}
		client = a
		if !isProxy(a) {
			break
		}
	}
	return client, client.IsValid()
}

// clientAddress puts the person's address in the place of a trusted proxy's,
// so that limits and the activity log use it.
func (m *Manager) clientAddress(next http.Handler) http.Handler {
	if len(m.proxies) == 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a, ok := forwardedClient(m.proxies, r.RemoteAddr, r.Header.Values("X-Forwarded-For")); ok {
			r2 := *r
			r2.RemoteAddr = net.JoinHostPort(a.String(), "0")
			r = &r2
		}
		next.ServeHTTP(w, r)
	})
}
