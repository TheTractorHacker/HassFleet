package manager

// Connectors behind a TCP proxy, such as a stream rule in Dunree, HAProxy or
// nginx. The proxy opens the connection to the connector port itself, so every
// connector would seem to come from it and share one sign-in limit. With the
// PROXY protocol it says whom it passes on, in a header before the TLS.
//
// That header is only read from addresses that the owner listed, and from
// those it must be there: if a listed proxy did not send one, a stranger could
// write one through it and pass for any address.

import (
	"bufio"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/pires/go-proxyproto"

	"github.com/TheTractorHacker/HassFleet/internal/wsconn"
)

// proxyHeaderTime is how long a listed proxy has to send its header, which it
// does as soon as it connects.
const proxyHeaderTime = 5 * time.Second

// proxiedConn is a connection after its PROXY header.
type proxiedConn struct {
	net.Conn
	r      *bufio.Reader // may hold the start of the TLS already
	remote net.Addr
}

func (c *proxiedConn) Read(p []byte) (int, error) { return c.r.Read(p) }
func (c *proxiedConn) RemoteAddr() net.Addr       { return c.remote }

// errNothingSent is a connection closed without a byte, which is how proxies
// check that the port answers.
var errNothingSent = errors.New("nothing was sent")

// readProxyHeader reads the header of a listed proxy and returns the
// connection with the address of whom it passes on.
func readProxyHeader(conn net.Conn) (net.Conn, error) {
	r := bufio.NewReader(conn)
	_ = conn.SetReadDeadline(time.Now().Add(proxyHeaderTime))
	if _, err := r.Peek(1); err != nil {
		return nil, errNothingSent
	}
	h, err := proxyproto.Read(r)
	if err != nil {
		return nil, err
	}
	_ = conn.SetReadDeadline(time.Time{})
	c := &proxiedConn{Conn: conn, r: r, remote: conn.RemoteAddr()}
	// A proxy that checks on us by itself says LOCAL and names no one.
	if a, ok := h.SourceAddr.(*net.TCPAddr); ok && h.Command.IsProxy() {
		c.remote = a
	}
	return c, nil
}

// sendsProxyHeader tells whether the owner listed addr as a proxy that sends
// the PROXY protocol.
func (m *Manager) sendsProxyHeader(addr string) bool {
	a, ok := hop(addr)
	return ok && slices.ContainsFunc(m.proxyProtocol, func(p netip.Prefix) bool { return p.Contains(a) })
}

// handleProxied serves a connection of a listed proxy. held takes it off the
// list, where it stands under the proxy until the header is read.
func (m *Manager) handleProxied(conn net.Conn, config *tls.Config, held func()) {
	peer := conn.RemoteAddr().String()
	from, err := readProxyHeader(conn)
	held()
	if errors.Is(err, errNothingSent) {
		conn.Close()
		return
	}
	if err != nil {
		m.strangers.note(fmt.Sprintf("closed a connection from %s without a PROXY header (%v): switch on the PROXY protocol there, or take it off HASSFLEET_PROXY_PROTOCOL_FROM", peer, err))
		conn.Close()
		return
	}
	done, ok := m.strangers.add(sourceOf(from.RemoteAddr().String()), func() { conn.Close() })
	if !ok {
		conn.Close()
		return
	}
	m.handleConnector(tls.Server(from, config), done)
}

// unexpectedProxyHeader tells whether conn failed because it started with a
// PROXY header where none is read.
func unexpectedProxyHeader(conn net.Conn) bool {
	// Only the connector port reads that header, not the dashboard's route.
	tc, ok := conn.(*tls.Conn)
	if !ok {
		return false
	}
	if _, web := tc.NetConn().(*wsconn.Conn); web {
		return false
	}
	var bad tls.RecordHeaderError
	if !errors.As(tc.Handshake(), &bad) {
		return false
	}
	start := string(bad.RecordHeader[:])
	return start == "PROXY" || strings.HasPrefix(start, "\r\n\r\n\x00")
}
