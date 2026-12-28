package manager

import (
	"crypto/tls"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/yamux"

	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// stranger dials the control port like a connector, without signing in.
func stranger(t *testing.T, m *Manager) *yamux.Session {
	t.Helper()
	var addr string
	m.store.View(func(d *Data) { addr = d.PublicAddress })
	conn, err := tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		t.Fatal(err)
	}
	cfg := yamux.DefaultConfig()
	cfg.LogOutput = io.Discard
	sess, err := yamux.Client(conn, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sess.Close() })
	return sess
}

func TestRefusedConnectorsAreListedOnce(t *testing.T) {
	m := newTestManager(t)
	for i := 0; i < 10; i++ {
		stream, err := stranger(t, m).Open()
		if err != nil {
			t.Fatal(err)
		}
		var w proto.Welcome
		if err := proto.Write(stream, proto.Hello{}); err != nil {
			t.Fatal(err)
		}
		if err := proto.Read(stream, &w); err != nil || w.OK {
			t.Fatalf("welcome %+v, %v", w, err)
		}
	}
	refused := func(e Event) bool { return strings.HasPrefix(e.Text, "Connector refused from") && e.Unauth }
	waitFor(t, "the refusal in the log", func() bool { return m.countEvents(refused) > 0 })
	time.Sleep(300 * time.Millisecond)
	if n := m.countEvents(refused); n != 1 {
		t.Fatalf("%d refusals listed for one address, want 1", n)
	}
}

func TestRefusalLog(t *testing.T) {
	var r refusalLog
	now := time.Now()
	for i := 0; i < maxRefusalsList; i++ {
		if !r.list(strconv.Itoa(i), now) {
			t.Fatalf("address %d not listed", i)
		}
	}
	if r.list("one more", now) || r.list("0", now.Add(time.Minute)) {
		t.Fatal("listed too much")
	}
	if !r.list("0", now.Add(time.Hour)) {
		t.Fatal("not listed again after an hour")
	}
}

// closedSoon fails when the manager still holds the connection after a while,
// well before the 20 seconds a sign-in may take.
func closedSoon(t *testing.T, sess *yamux.Session) {
	t.Helper()
	select {
	case <-sess.CloseChan():
	case <-time.After(5 * time.Second):
		t.Fatal("the manager kept the connection")
	}
}

func TestBigHelloRefused(t *testing.T) {
	m := newTestManager(t)
	sess := stranger(t, m)
	stream, err := sess.Open()
	if err != nil {
		t.Fatal(err)
	}
	// Only the length: the manager must not wait for the megabyte.
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], 1<<20)
	if _, err := stream.Write(hdr[:]); err != nil {
		t.Fatal(err)
	}
	closedSoon(t, sess)
}

func TestStrangerCannotSendMuch(t *testing.T) {
	m := newTestManager(t)
	sess := stranger(t, m)
	// The stream for the Hello stays silent.
	if _, err := sess.Open(); err != nil {
		t.Fatal(err)
	}
	// Streams beside it, which nobody reads.
	go func() {
		for i := 0; i < 20; i++ {
			stream, err := sess.Open()
			if err != nil {
				return
			}
			if _, err := stream.Write(make([]byte, 200<<10)); err != nil {
				return
			}
		}
	}()
	closedSoon(t, sess)
}

func TestConnectionsSigningInAreLimited(t *testing.T) {
	m := newTestManager(t)
	var addr string
	m.store.View(func(d *Data) { addr = d.PublicAddress })
	dial := func() net.Conn {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		return conn
	}
	read := func(conn net.Conn, wait time.Duration) error {
		_ = conn.SetReadDeadline(time.Now().Add(wait))
		_, err := conn.Read(make([]byte, 1))
		return err
	}
	var held []net.Conn
	for i := 0; i < maxPendingSource; i++ {
		held = append(held, dial())
	}
	if err := read(dial(), 5*time.Second); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("one too many was not closed: %v", err)
	}
	if err := read(held[0], 100*time.Millisecond); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("an earlier one was closed: %v", err)
	}
	for _, c := range held {
		c.Close()
	}
	waitFor(t, "the places to come free", func() bool {
		m.strangers.mu.Lock()
		defer m.strangers.mu.Unlock()
		return m.strangers.total == 0
	})
	if err := read(dial(), 200*time.Millisecond); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("not accepted again: %v", err)
	}
}

// Connections left idle must not keep connectors out.
func TestIdleConnectionsCannotKeepConnectorsOut(t *testing.T) {
	m := newTestManager(t)
	var addr string
	m.store.View(func(d *Data) { addr = d.PublicAddress })
	var first net.Conn
	for i := 0; i < maxPending; i++ {
		// From several addresses, each within its own limit.
		d := net.Dialer{LocalAddr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, byte(2+i/maxPendingSource))}}
		conn, err := d.Dial("tcp", addr)
		if err != nil {
			if i == 0 {
				t.Skipf("no second loopback address here: %v", err)
			}
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		if first == nil {
			first = conn
		}
	}
	count := func() int {
		m.strangers.mu.Lock()
		defer m.strangers.mu.Unlock()
		return m.strangers.total
	}
	waitFor(t, "all places taken", func() bool { return count() == maxPending })

	stream, err := stranger(t, m).Open()
	if err != nil {
		t.Fatal(err)
	}
	var w proto.Welcome
	if err := proto.Write(stream, proto.Hello{}); err != nil {
		t.Fatal(err)
	}
	if err := proto.Read(stream, &w); err != nil || w.Error == "" {
		t.Fatalf("no answer to a new connector: %+v, %v", w, err)
	}
	_ = first.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := first.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("the oldest idle connection was not closed: %v", err)
	}
}

func TestPendingConnectionsMakeRoom(t *testing.T) {
	var p pendingConns
	closed := make(chan string, maxPending)
	add := func(source, name string) func() {
		done, ok := p.add(source, func() { closed <- name })
		if !ok {
			t.Fatalf("%s refused", name)
		}
		return done
	}
	early := add("early", "early")
	var busiest []func()
	for i := 0; i < 10; i++ {
		busiest = append(busiest, add("busy", "busy"+strconv.Itoa(i)))
	}
	for i := p.total; i < maxPending; i++ {
		add("other"+strconv.Itoa(i), "other")
	}
	add("new", "new")
	select {
	case name := <-closed:
		if name != "busy0" {
			t.Fatalf("closed %s, want the oldest of the source with the most", name)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("nothing closed")
	}
	// Taking the closed one off again changes nothing.
	busiest[0]()
	if p.total != maxPending {
		t.Fatalf("%d pending, want %d", p.total, maxPending)
	}
	early()
	if p.total != maxPending-1 {
		t.Fatalf("%d pending after one signed in", p.total)
	}
}

func TestSourceOfConnection(t *testing.T) {
	for addr, want := range map[string]string{
		"192.0.2.7:1234":              "192.0.2.7",
		"[::ffff:192.0.2.7]:1234":     "192.0.2.7",
		"[2001:db8:1:2:3:4:5:6]:1234": "2001:db8:1:2::/64",
		"[2001:db8:1:2:ffff::1]:99":   "2001:db8:1:2::/64",
		"[2001:db8:1:3::1]:99":        "2001:db8:1:3::/64",
		"[fe80::1%eth0]:99":           "fe80::/64",
	} {
		if got := sourceOf(addr); got != want {
			t.Errorf("%s: %q, want %q", addr, got, want)
		}
	}
}
