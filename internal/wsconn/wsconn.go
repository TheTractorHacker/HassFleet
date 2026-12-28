// Package wsconn carries a byte stream over a WebSocket, so that the pinned
// TLS between a connector and the manager can run inside a connection that a
// web proxy passes on. The proxy opens the outer TLS; it only ever sees the
// inner one as bytes.
package wsconn

import (
	"errors"
	"io"
	"net"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Path is where the dashboard takes connectors.
const Path = "/connect"

const (
	maxMessage = 64 << 10 // read from the other side in one message
	chunk      = 32 << 10 // written in one, so that it stays below that
)

// Conn is a WebSocket used as a net.Conn.
type Conn struct {
	ws     *websocket.Conn
	remote net.Addr
	r      io.Reader // of the message being read

	writing sync.Mutex // one write at a time
	mu      sync.Mutex
	writeBy time.Time
}

// New wraps ws. remote is who the other side is, which behind a proxy is not
// the other end of the socket.
func New(ws *websocket.Conn, remote net.Addr) *Conn {
	ws.SetReadLimit(maxMessage)
	return &Conn{ws: ws, remote: remote}
}

func (c *Conn) Read(p []byte) (int, error) {
	for {
		if c.r == nil {
			kind, r, err := c.ws.NextReader()
			if err != nil {
				return 0, err
			}
			if kind != websocket.BinaryMessage {
				return 0, errors.New("wsconn: unexpected text message")
			}
			c.r = r
		}
		n, err := c.r.Read(p)
		if err == io.EOF {
			c.r, err = nil, nil
			if n == 0 {
				continue
			}
		}
		return n, err
	}
}

func (c *Conn) Write(p []byte) (int, error) {
	c.writing.Lock()
	defer c.writing.Unlock()
	sent := 0
	for sent < len(p) {
		n := min(len(p)-sent, chunk)
		c.mu.Lock()
		by := c.writeBy
		c.mu.Unlock()
		if err := c.ws.SetWriteDeadline(by); err != nil {
			return sent, err
		}
		if err := c.ws.WriteMessage(websocket.BinaryMessage, p[sent:sent+n]); err != nil {
			return sent, err
		}
		sent += n
	}
	return sent, nil
}

// Close drops the connection; the TLS inside has its own goodbye.
func (c *Conn) Close() error         { return c.ws.Close() }
func (c *Conn) LocalAddr() net.Addr  { return c.ws.LocalAddr() }
func (c *Conn) RemoteAddr() net.Addr { return c.remote }

func (c *Conn) SetDeadline(t time.Time) error {
	return errors.Join(c.SetReadDeadline(t), c.SetWriteDeadline(t))
}

func (c *Conn) SetReadDeadline(t time.Time) error { return c.ws.SetReadDeadline(t) }

// SetWriteDeadline may be called while another goroutine writes, which the
// WebSocket's own setting may not: it is kept for the next write, and set on
// the socket for the one under way.
func (c *Conn) SetWriteDeadline(t time.Time) error {
	c.mu.Lock()
	c.writeBy = t
	c.mu.Unlock()
	return c.ws.NetConn().SetWriteDeadline(t)
}
