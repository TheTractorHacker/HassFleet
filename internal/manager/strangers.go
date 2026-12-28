package manager

// Limits on what the control port does for connections that have not signed
// in. It is meant to be reachable from other sites, so anyone may try.

import (
	"errors"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

const (
	maxPending       = 256      // connections signing in at once
	maxPendingSource = 32       // of those, from one address
	maxPreAuth       = 16 << 10 // bytes read from one before it signed in
	maxRefusalsList  = 20       // refused connectors listed per hour
)

// pendingConns counts the connections that have not signed in yet.
type pendingConns struct {
	mu     sync.Mutex
	total  int
	source map[string]int
	logged time.Time
}

// add counts a new connection, unless there are too many already.
func (p *pendingConns) add(source string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.total >= maxPending || p.source[source] >= maxPendingSource {
		if time.Since(p.logged) > time.Minute {
			p.logged = time.Now()
			log.Printf("too many connections signing in at once, closing one from %s", source)
		}
		return false
	}
	if p.source == nil {
		p.source = map[string]int{}
	}
	p.total++
	p.source[source]++
	return true
}

func (p *pendingConns) done(source string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.total--
	if p.source[source]--; p.source[source] <= 0 {
		delete(p.source, source)
	}
}

// preAuthConn limits how much is read until the connector signed in. That
// bounds what yamux buffers for it, in however many streams it is sent.
type preAuthConn struct {
	net.Conn
	signedIn atomic.Bool
	left     int // only used by the one goroutine that reads
}

func (c *preAuthConn) Read(p []byte) (int, error) {
	if c.signedIn.Load() {
		return c.Conn.Read(p)
	}
	if c.left <= 0 {
		return 0, errors.New("too much sent before signing in")
	}
	if len(p) > c.left {
		p = p[:c.left]
	}
	n, err := c.Conn.Read(p)
	c.left -= n
	return n, err
}

// refusalLog picks which refused connectors go into the activity log: one
// per address per hour, and only so many in all.
type refusalLog struct {
	mu     sync.Mutex
	listed map[string]time.Time
}

func (r *refusalLog) list(source string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, t := range r.listed {
		if now.Sub(t) >= time.Hour {
			delete(r.listed, k)
		}
	}
	if _, ok := r.listed[source]; ok || len(r.listed) >= maxRefusalsList {
		return false
	}
	if r.listed == nil {
		r.listed = map[string]time.Time{}
	}
	r.listed[source] = now
	return true
}

func hostOfAddr(addr string) string {
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return addr
}
