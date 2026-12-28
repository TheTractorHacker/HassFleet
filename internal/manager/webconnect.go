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
	done, ok := m.strangers.add(sourceOf(r.RemoteAddr), func() { conn.Close() })
	if !ok {
		conn.Close()
		return
	}
	m.handleConnector(tls.Server(conn, m.controlTLS()), done)
}
