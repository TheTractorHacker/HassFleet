package ha

// A direct connection's address is typed in, possibly by someone who only
// manages a customer's homes. It must not lead back to the machine HassFleet
// runs on, or to what only that machine's own network link reaches, such as
// the metadata service of a cloud. Addresses of a local network are what a
// direct connection is for, and stay allowed.

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

// ErrLocalTarget is why a guarded client does not connect.
var ErrLocalTarget = errors.New("that address leads back to the machine HassFleet runs on, or only to its own network link")

// LocalTarget tells whether a is an address a guarded client does not connect
// to: loopback, link-local, unspecified or multicast.
func LocalTarget(a netip.Addr) bool {
	a = a.Unmap()
	return !a.IsValid() || a.IsLoopback() || a.IsUnspecified() || a.IsLinkLocalUnicast() || a.IsMulticast() || a.Is4() && a.As4()[0] == 0
}

// OnlyLocalTargets looks up host and tells whether every address it has is
// one a guarded client does not connect to. A name that cannot be looked up is
// not: connecting will say so.
func OnlyLocalTargets(ctx context.Context, host string) bool {
	if a, err := netip.ParseAddr(host); err == nil {
		return LocalTarget(a)
	}
	list, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(list) == 0 {
		return false
	}
	for _, a := range list {
		if !LocalTarget(a) {
			return false
		}
	}
	return true
}

// guardedDialer checks the address it is about to connect to, after the name
// was looked up, so that a name cannot be pointed elsewhere in between.
var guardedDialer = &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second,
	Control: func(_, address string, _ syscall.RawConn) error {
		ap, err := netip.ParseAddrPort(address)
		if err != nil || LocalTarget(ap.Addr()) {
			return ErrLocalTarget
		}
		return nil
	}}

var (
	guardedOnce      sync.Once
	guardedTransport *http.Transport
	// ownProxies are the addresses of the web proxies the environment names:
	// the operator's choice, which may well be on this machine.
	ownProxies sync.Map
)

func guarded() *http.Transport {
	guardedOnce.Do(func() {
		t := http.DefaultTransport.(*http.Transport).Clone()
		t.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
			if _, ok := ownProxies.Load(address); ok {
				return (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}).DialContext(ctx, network, address)
			}
			return guardedDialer.DialContext(ctx, network, address)
		}
		t.Proxy = func(r *http.Request) (*url.URL, error) {
			p, err := http.ProxyFromEnvironment(r)
			if p == nil || err != nil {
				return p, err
			}
			// The proxy looks the name up, so it is checked here.
			if OnlyLocalTargets(r.Context(), r.URL.Hostname()) {
				return nil, ErrLocalTarget
			}
			port := p.Port()
			if port == "" {
				port = map[string]string{"https": "443", "socks5": "1080", "socks5h": "1080"}[p.Scheme]
				if port == "" {
					port = "80"
				}
			}
			ownProxies.Store(net.JoinHostPort(p.Hostname(), port), true)
			return p, nil
		}
		guardedTransport = t
	})
	return guardedTransport
}

// Guard makes c refuse loopback, link-local and like addresses, however it
// comes to them.
func (c *Client) Guard() {
	c.guard = true
	c.http.Transport, c.install.Transport = guarded(), guarded()
}

// webSocketDialer is how c opens its WebSocket.
func (c *Client) webSocketDialer() *websocket.Dialer {
	d := &websocket.Dialer{HandshakeTimeout: 15 * time.Second}
	if c.guard {
		d.NetDialContext = guardedDialer.DialContext
	}
	return d
}
