package manager

// Limits on what the control port does for connections that have not signed
// in. It is meant to be reachable from other sites, so anyone may try.

import (
	"errors"
	"log"
	"net"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

const (
	maxPending       = 256      // connections signing in at once
	maxPendingSource = 32       // of those, from one source, see sourceOf
	maxPreAuth       = 16 << 10 // bytes read from one before it signed in
	maxRefusalsList  = 20       // refused connectors listed per hour
)

// pendingConns holds the connections that have not signed in yet.
type pendingConns struct {
	mu     sync.Mutex
	total  int
	source map[string][]*pendingConn // per source, the oldest first
	logged time.Time
	next   uint64 // counts the connections, to tell which is older
}

type pendingConn struct {
	close func()
	since uint64
}

// sourceOf names where a connection comes from: an IPv4 address, or the /64
// of an IPv6 one, since one machine usually has all of that.
func sourceOf(addr string) string {
	a, ok := hop(addr)
	if !ok {
		return addr
	}
	if a.Is4() {
		return a.String()
	}
	p, _ := a.Prefix(64)
	return p.String()
}

// add counts a new connection, which close would end. A source with too many
// already is refused. When there are too many in all, the oldest of the
// source with the most makes room, so that connections left idle cannot keep
// connectors out. The returned function takes the connection off the list.
func (p *pendingConns) add(source string, close func()) (done func(), ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.source[source]) >= maxPendingSource {
		p.log("too many connections signing in at once, closing one from " + source)
		return nil, false
	}
	return p.insert(source, close), true
}

// hold counts a connection toward the total only, not against its source.
func (p *pendingConns) hold(source string, close func()) (done func()) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.insert(source, close)
}

// note logs like the refusals, at most once a minute.
func (p *pendingConns) note(text string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.log(text)
}

// insert puts a connection on the list. Call with p.mu held.
func (p *pendingConns) insert(source string, close func()) (done func()) {
	if p.total >= maxPending {
		p.evict()
	}
	if p.source == nil {
		p.source = map[string][]*pendingConn{}
	}
	p.next++
	c := &pendingConn{close: close, since: p.next}
	p.source[source] = append(p.source[source], c)
	p.total++
	return func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.remove(source, c)
	}
}

// evict closes the oldest connection of the source with the most; among
// equals the oldest of all. Call with p.mu held.
func (p *pendingConns) evict() {
	from, most := "", []*pendingConn(nil)
	for source, list := range p.source {
		if len(list) > len(most) || len(list) == len(most) && list[0].since < most[0].since {
			from, most = source, list
		}
	}
	if most == nil {
		return
	}
	c := most[0]
	p.remove(from, c)
	p.log("too many connections signing in at once, closing the oldest from " + from)
	go c.close() // may write to the connection
}

// remove takes a connection off the list, unless it was before. Call with
// p.mu held.
func (p *pendingConns) remove(source string, c *pendingConn) {
	i := slices.Index(p.source[source], c)
	if i < 0 {
		return
	}
	p.total--
	if p.source[source] = slices.Delete(p.source[source], i, i+1); len(p.source[source]) == 0 {
		delete(p.source, source)
	}
}

// log writes at most one line a minute. Call with p.mu held.
func (p *pendingConns) log(text string) {
	if time.Since(p.logged) > time.Minute {
		p.logged = time.Now()
		log.Print(text)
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
