package manager

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pires/go-proxyproto"

	"github.com/TheTractorHacker/HassFleet/internal/connector"
	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
)

// relay stands for a TCP proxy in front of the connector port. With a version
// it sends the PROXY header, as a proxy does that passes source on.
func relay(t *testing.T, m *Manager, version byte, source string) string {
	t.Helper()
	var target string
	m.store.View(func(d *Data) { target = d.PublicAddress })
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			in, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer in.Close()
				out, err := net.Dial("tcp", target)
				if err != nil {
					return
				}
				defer out.Close()
				if version != 0 {
					h := proxyproto.Header{Version: version, Command: proxyproto.PROXY, TransportProtocol: proxyproto.TCPv4,
						SourceAddr:      &net.TCPAddr{IP: net.ParseIP(source), Port: 40000},
						DestinationAddr: in.LocalAddr()}
					if _, err := h.WriteTo(out); err != nil {
						return
					}
				}
				go func() {
					_, _ = io.Copy(out, in)
					out.Close()
				}()
				_, _ = io.Copy(in, out)
			}()
		}
	}()
	return ln.Addr().String()
}

// through runs a connector of a new instance that dials address.
func through(t *testing.T, m *Manager, address string) string {
	t.Helper()
	fake := hatest.New(t)
	id, keyText := addInstance(t, m, "Thuis")
	key, err := enroll.Decode(keyText)
	if err != nil {
		t.Fatal(err)
	}
	key.Address = address
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	c := &connector.Connector{Key: key, Client: ha.New(fake.URL, hatest.Token), Mode: "app",
		StatePath: filepath.Join(t.TempDir(), "state.json"), Version: "test"}
	go func() { _ = c.Run(ctx) }()
	return id
}

func remoteOf(m *Manager, id string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if l := m.live[id]; l != nil && l.sess != nil {
		return l.remote
	}
	return ""
}

func TestProxyProtocolGivesTheConnectorsAddress(t *testing.T) {
	for _, version := range []byte{1, 2} {
		m := newTestManagerWith(t, Config{ProxyProtocolFrom: "127.0.0.1"})
		id := through(t, m, relay(t, m, version, "203.0.113.7"))
		waitFor(t, "connected through the proxy", func() bool { return remoteOf(m, id) != "" })
		if got := remoteOf(m, id); got != "203.0.113.7:40000" {
			t.Fatalf("version %d: remote %q", version, got)
		}
	}
}

// refused fails when a TLS handshake with address succeeds.
func refused(t *testing.T, address string) {
	t.Helper()
	d := &net.Dialer{Timeout: 10 * time.Second}
	conn, err := tls.DialWithDialer(d, "tcp", address, &tls.Config{InsecureSkipVerify: true})
	if err == nil {
		conn.Close()
		t.Fatal("the manager accepted the connection")
	}
}

func TestProxyProtocolHeaderIsRequired(t *testing.T) {
	m := newTestManagerWith(t, Config{ProxyProtocolFrom: "127.0.0.1"})
	// The proxy does not send it.
	refused(t, relay(t, m, 0, ""))
}

func TestProxyProtocolHeaderOfOthersIsNotRead(t *testing.T) {
	for _, list := range []string{"", "192.0.2.1"} {
		m := newTestManagerWith(t, Config{ProxyProtocolFrom: list})
		refused(t, relay(t, m, 2, "203.0.113.7"))
		refused(t, relay(t, m, 1, "203.0.113.7"))
	}
}

func TestProxyProtocolLimitsBySource(t *testing.T) {
	m := newTestManagerWith(t, Config{ProxyProtocolFrom: "127.0.0.1"})
	// Connections of one source that never sign in, and one more than allowed.
	address := relay(t, m, 2, "203.0.113.7")
	dial := func(a string) (net.Conn, error) {
		return tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp", a, &tls.Config{InsecureSkipVerify: true})
	}
	for i := 0; i < maxPendingSource; i++ {
		conn, err := dial(address)
		if err != nil {
			t.Fatalf("connection %d: %v", i, err)
		}
		t.Cleanup(func() { conn.Close() })
	}
	if conn, err := dial(address); err == nil {
		conn.Close()
		t.Fatal("more than the limit from one source")
	}
	// Someone else behind the same proxy still gets in.
	conn, err := dial(relay(t, m, 2, "203.0.113.8"))
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
}

func TestProxyProtocolListMustBeAddresses(t *testing.T) {
	_, err := New(Config{DataDir: t.TempDir(), ProxyProtocolFrom: "my-proxy"})
	if err == nil || !strings.Contains(err.Error(), "PROXY protocol") {
		t.Fatalf("got %v", err)
	}
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// Proxies check the port by connecting and closing. That is no fault to report.
func TestProxyHealthCheckIsQuiet(t *testing.T) {
	m := newTestManagerWith(t, Config{ProxyProtocolFrom: "127.0.0.1"})
	var out syncBuffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	var address string
	m.store.View(func(d *Data) { address = d.PublicAddress })
	for i := 0; i < 3; i++ {
		conn, err := net.Dial("tcp", address)
		if err != nil {
			t.Fatal(err)
		}
		conn.Close()
	}
	time.Sleep(500 * time.Millisecond)
	if strings.Contains(out.String(), "PROXY header") {
		t.Fatalf("warned about a health check: %s", out.String())
	}
}
