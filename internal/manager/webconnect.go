package manager

// Connectors that come in through a web proxy. They open a WebSocket on the
// dashboard port and run the same TLS inside it as on the connector port, so
// the connector still accepts only this HassFleet's certificate and the proxy
// cannot read or change what passes.

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/gorilla/websocket"

	"github.com/TheTractorHacker/HassFleet/internal/wsconn"
)

func (m *Manager) serveConnect(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		HandshakeTimeout: 10 * time.Second,
		// A connector sends no Origin; a page in a browser always does.
		CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == "" },
	}
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // Upgrade has answered
	}
	// Behind a trusted proxy this is the connector's own address, see proxy.go.
	remote := &net.TCPAddr{}
	if ap, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		remote = net.TCPAddrFromAddrPort(ap)
	}
	conn := wsconn.New(ws, remote)
	closeConn := func() { conn.Close() }
	var done func()
	var ok bool
	if ip := clientIP(r); unlistedProxy(r) {
		// Every connector arrives under the proxy's address, and so does any
		// stranger: refusing at the limit for one address would let one lock
		// the connectors out. The oldest makes room instead.
		m.strangers.note("connectors come in through a proxy at " + ip + " that is not trusted, so they all count as that one address: add it to HASSFLEET_TRUSTED_PROXIES")
		done = m.strangers.hold("proxy "+sourceOf(r.RemoteAddr), closeConn)
	} else if done, ok = m.strangers.add(sourceOf(r.RemoteAddr), closeConn); !ok {
		conn.Close()
		return
	}
	m.handleConnector(tls.Server(conn, m.controlTLS()), done)
}

// unlistedProxy tells whether r was passed on by a proxy whose word for the
// sender was not taken: it says it forwards for someone, and the address was
// not replaced. A replaced one has no port, see proxy.go.
func unlistedProxy(r *http.Request) bool {
	_, port, err := net.SplitHostPort(r.RemoteAddr)
	return r.Header.Get("X-Forwarded-For") != "" && err == nil && port != "0"
}
