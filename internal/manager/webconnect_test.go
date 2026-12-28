package manager

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/TheTractorHacker/HassFleet/internal/connector"
	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
	"github.com/TheTractorHacker/HassFleet/internal/wsconn"
)

// webProxy stands for a reverse proxy that opens TLS with its own certificate
// and passes the request on to the dashboard.
func webProxy(t *testing.T, m *Manager, client string) (*httptest.Server, *x509.CertPool) {
	t.Helper()
	dashboard := httptest.NewServer(m.Handler())
	t.Cleanup(dashboard.Close)
	target, err := url.Parse(dashboard.URL)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httptest.NewTLSServer(&httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) {
		if agent := p.In.UserAgent(); !strings.HasPrefix(agent, "HassFleet-Connector/") && !strings.HasPrefix(agent, "Go-http-client") {
			t.Errorf("user agent %q", agent)
		}
		p.SetURL(target)
		p.Out.Header.Set("X-Forwarded-For", client)
	}})
	t.Cleanup(proxy.Close)
	roots := x509.NewCertPool()
	roots.AddCert(proxy.Certificate())
	return proxy, roots
}

func webConnector(t *testing.T, m *Manager, address string, roots *x509.CertPool) (string, *connector.Connector) {
	t.Helper()
	fake := hatest.New(t)
	id, keyText := addInstance(t, m, "Thuis")
	key, err := enroll.Decode(keyText)
	if err != nil {
		t.Fatal(err)
	}
	key.Address = address
	return id, &connector.Connector{Key: key, Client: ha.New(fake.URL, hatest.Token), Mode: "app",
		StatePath: filepath.Join(t.TempDir(), "state.json"), Version: "test", RootCAs: roots}
}

func run(t *testing.T, c *connector.Connector) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = c.Run(ctx) }()
}

func TestConnectThroughAWebProxy(t *testing.T) {
	m := newTestManagerWith(t, Config{TrustedProxies: "127.0.0.1"})
	proxy, roots := webProxy(t, m, "203.0.113.7")
	id, c := webConnector(t, m, proxy.URL, roots)
	run(t, c)
	waitFor(t, "online with status", func() bool {
		v := m.testView(id)
		return v.Online && v.Status != nil
	})
	if got := remoteOf(m, id); got != "203.0.113.7" {
		t.Fatalf("remote %q", got)
	}
}

// The proxy opens the outer TLS, so the pin inside is what keeps a connector
// from talking to anyone else.
func TestWebProxyCannotPoseAsTheManager(t *testing.T) {
	m := newTestManager(t)
	other := newTestManager(t)
	proxy, roots := webProxy(t, other, "203.0.113.7")
	_, c := webConnector(t, m, proxy.URL, roots)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := c.RunOnce(ctx); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("got %v", err)
	}
}

func TestWebProxyCertificateMustBeValid(t *testing.T) {
	m := newTestManager(t)
	proxy, _ := webProxy(t, m, "203.0.113.7")
	_, c := webConnector(t, m, proxy.URL, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := c.RunOnce(ctx); err == nil || !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("got %v", err)
	}
}

func TestConnectRefusesBrowsersAndLimitsStrangers(t *testing.T) {
	m := newTestManager(t)
	dashboard := httptest.NewServer(m.Handler())
	t.Cleanup(dashboard.Close)
	address := "ws" + strings.TrimPrefix(dashboard.URL, "http") + wsconn.Path
	_, resp, err := websocket.DefaultDialer.Dial(address, http.Header{"Origin": {dashboard.URL}})
	if err == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a page in a browser got in: %v", err)
	}
	dial := func() (*tls.Conn, error) {
		ws, _, err := websocket.DefaultDialer.Dial(address, nil)
		if err != nil {
			return nil, err
		}
		conn := tls.Client(wsconn.New(ws, ws.RemoteAddr()), &tls.Config{InsecureSkipVerify: true})
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		t.Cleanup(func() { conn.Close() })
		return conn, conn.Handshake()
	}
	for i := 0; i < maxPendingSource; i++ {
		if _, err := dial(); err != nil {
			t.Fatalf("connection %d: %v", i, err)
		}
	}
	if _, err := dial(); err == nil {
		t.Fatal("more than the limit from one source")
	}
}

func TestStrangerOnTheWebRouteCannotSendMuch(t *testing.T) {
	m := newTestManager(t)
	dashboard := httptest.NewServer(m.Handler())
	t.Cleanup(dashboard.Close)
	ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(dashboard.URL, "http")+wsconn.Path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	_ = ws.WriteMessage(websocket.BinaryMessage, make([]byte, 1<<20))
	_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		if _, _, err := ws.ReadMessage(); err != nil {
			if strings.Contains(err.Error(), "timeout") {
				t.Fatal("the manager kept the connection")
			}
			return
		}
	}
}

func TestWebAddress(t *testing.T) {
	for in, want := range map[string]string{
		"https://hassfleet.example.com":      "https://hassfleet.example.com",
		"HTTPS://hassfleet.example.com/x?y":  "https://hassfleet.example.com",
		"https://hassfleet.example.com:8443": "https://hassfleet.example.com:8443",
		"https://[2001:db8::1]":              "https://[2001:db8::1]",
		"http://hassfleet.example.com":       "hassfleet.example.com:7443",
		"hassfleet.example.com":              "hassfleet.example.com:7443",
		"https://user@hassfleet.example.com": "",
		"https://":                           "",
		"https://hass fleet.example.com":     "",
	} {
		got, err := validAddress(in, "7443")
		if got != want || (want == "") != (err != nil) {
			t.Errorf("validAddress(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

// Without the proxy listed as trusted everyone shares its address. Strangers
// who stay half signed in must not keep a connector out.
func TestStrangersBehindAnUnlistedProxyCannotLockConnectorsOut(t *testing.T) {
	m := newTestManager(t)
	proxy, roots := webProxy(t, m, "203.0.113.7")
	dialer := &websocket.Dialer{TLSClientConfig: &tls.Config{RootCAs: roots}}
	address := "ws" + strings.TrimPrefix(proxy.URL, "http") + wsconn.Path
	for i := 0; i < maxPendingSource+8; i++ {
		ws, _, err := dialer.Dial(address, nil)
		if err != nil {
			t.Fatalf("connection %d: %v", i, err)
		}
		t.Cleanup(func() { ws.Close() })
	}
	id, c := webConnector(t, m, proxy.URL, roots)
	run(t, c)
	waitFor(t, "the connector gets in", func() bool { return m.testView(id).Online })
}
