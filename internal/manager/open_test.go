package manager

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/TheTractorHacker/HassFleet/internal/connector"
	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
)

// browser reaches every name at the test server and keeps cookies.
type browser struct {
	t    *testing.T
	c    *http.Client
	addr string
}

func newBrowser(t *testing.T, addr string) *browser {
	jar, _ := cookiejar.New(nil)
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	}}
	t.Cleanup(tr.CloseIdleConnections)
	return &browser{t: t, addr: addr, c: &http.Client{Transport: tr, Jar: jar}}
}

func (b *browser) do(method, u string, body io.Reader, headers ...string) (int, string, http.Header) {
	b.t.Helper()
	req, err := http.NewRequest(method, u, body)
	if err != nil {
		b.t.Fatal(err)
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := b.c.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		b.t.Fatalf("%s %s: %v after %d bytes", method, u, err, len(raw))
	}
	return resp.StatusCode, string(raw), resp.Header
}

// enter does what the page behind an Open link does.
func (b *browser) enter(link string) (int, string) {
	b.t.Helper()
	page, ticket, _ := strings.Cut(link, "#")
	u, _ := url.Parse(page)
	code, body, _ := b.do("POST", page, strings.NewReader(`{"ticket":"`+ticket+`"}`), "Content-Type", "application/json", "Origin", u.Scheme+"://"+u.Host)
	return code, body
}

// socket connects to the fake Home Assistant's websocket and logs in there.
func (b *browser) socket(base string) (*websocket.Conn, error) { return b.socketFrom(base, base) }

func (b *browser) socketFrom(base, origin string) (*websocket.Conn, error) {
	u, _ := url.Parse(base)
	d := websocket.Dialer{Jar: b.c.Jar, HandshakeTimeout: 5 * time.Second, NetDial: func(string, string) (net.Conn, error) { return net.Dial("tcp", b.addr) }}
	c, _, err := d.Dial("ws://"+u.Host+"/api/websocket", http.Header{"Origin": {origin}})
	if err != nil {
		return nil, err
	}
	b.t.Cleanup(func() { c.Close() })
	var msg map[string]any
	_ = c.ReadJSON(&msg)
	_ = c.WriteJSON(map[string]string{"type": "auth", "access_token": hatest.Token})
	_ = c.ReadJSON(&msg)
	if msg["type"] != "auth_ok" {
		b.t.Fatalf("websocket: %v", msg)
	}
	return c, nil
}

// closes tells whether the other side ends the websocket within a few seconds.
func closes(c *websocket.Conn) bool {
	_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, _, err := c.ReadMessage()
	ne, ok := err.(net.Error)
	return err != nil && !(ok && ne.Timeout())
}

type openFleet struct {
	m    *Manager
	fake *hatest.Server
	api  apiClient
	addr string
	id   string
	base string
}

func newOpenFleet(t *testing.T, allow bool) openFleet {
	m := newTestManager(t)
	fake := hatest.New(t)
	// The same kind of limits as the real server has, but short.
	srv := httptest.NewUnstartedServer(m.Handler())
	srv.Config.ReadTimeout, srv.Config.WriteTimeout = 500*time.Millisecond, 500*time.Millisecond
	srv.Start()
	t.Cleanup(srv.Close)
	api := apiClient{t, srv.URL, signedIn(t, m)}
	unlockSession(m, api.cookie) // changing the domain needs confirming
	id, keyText := addInstance(t, m, "Thuis & Zo")
	key, _ := enroll.Decode(keyText)
	runConnector(t, &connector.Connector{Key: key, Client: ha.New(fake.URL, hatest.Token), Mode: "docker", StatePath: filepath.Join(t.TempDir(), "s.json"), Version: "test", AllowOpening: allow})
	waitFor(t, "online", func() bool { v := m.testView(id); return v.Online && v.Status != nil })
	return openFleet{m, fake, api, strings.TrimPrefix(srv.URL, "http://"), id, "http://thuis-zo.ha.localhost"}
}

func (f openFleet) on(t *testing.T) {
	t.Helper()
	if code, out := f.api.send("PUT", "/api/settings/open", `{"domain":"*.ha.localhost"}`); code != 200 || out["domain"] != "ha.localhost" || out["test"] != "http://test.ha.localhost/.hassfleet/test" {
		t.Fatalf("domain: %d %v", code, out)
	}
	if code, out := f.api.send("PUT", "/api/instances/"+f.id+"/open", `{"on":true}`); code != 200 {
		t.Fatalf("on: %d %v", code, out)
	}
}

func (f openFleet) link(t *testing.T) string {
	t.Helper()
	code, out := f.api.send("POST", "/api/instances/"+f.id+"/open", "")
	if code != 200 {
		t.Fatalf("ticket: %d %v", code, out)
	}
	return out["url"].(string)
}

func TestOpenThroughHassFleet(t *testing.T) {
	f := newOpenFleet(t, true)
	if code, out := f.api.send("PUT", "/api/instances/"+f.id+"/open", `{"on":true}`); code != 400 {
		t.Fatalf("switched on without a domain: %d %v", code, out)
	}
	f.on(t)
	link := f.link(t)
	if !strings.HasPrefix(link, f.base+"/.hassfleet/enter#") {
		t.Fatal(link)
	}
	b := newBrowser(t, f.addr)
	if code, body, _ := b.do("GET", f.base+"/", nil, "Accept", "text/html"); code != 403 || !strings.Contains(body, "Open it from HassFleet") {
		t.Fatalf("without a session: %d %s", code, body)
	}
	if code, body, h := b.do("GET", strings.Split(link, "#")[0], nil); code != 200 || !strings.Contains(body, "location.hash") || !strings.Contains(h.Get("Content-Security-Policy"), "script-src 'nonce-") {
		t.Fatalf("enter page: %d %s", code, body)
	}
	if code, body := b.enter(link); code != 200 {
		t.Fatalf("enter: %d %s", code, body)
	}

	// Home Assistant has had nothing yet, so it is not open.
	if v := f.m.testView(f.id).Open; len(v.Now) != 0 || f.opened() != 0 {
		t.Fatalf("open before the first answer: %+v, %d in the activity", v.Now, f.opened())
	}

	// The instance's own page, not the dashboard and not HassFleet's API.
	if code, body, h := b.do("GET", f.base+"/", nil); code != 200 || !strings.Contains(body, "Welcome home!") || h.Get("Content-Security-Policy") != "" {
		t.Fatalf("home: %d %v %s", code, h, body)
	}
	if code, _, _ := b.do("GET", f.base+"/api/state", nil); code != 404 {
		t.Fatalf("HassFleet's own API answers on an instance's address: %d", code)
	}

	// What Home Assistant gets: the request as it is, without HassFleet's
	// cookies, tokens or anything about where the browser is.
	u, _ := url.Parse(f.base)
	b.c.Jar.SetCookies(u, []*http.Cookie{{Name: "ingress", Value: "x"}, {Name: "hassfleet_session", Value: "secret"}})
	big := bytes.Repeat([]byte("x"), 3<<20)
	code, body, h := b.do("POST", f.base+"/echo?a=1;b=%2F&c", bytes.NewReader(big), "X-Forwarded-For", "192.168.1.2", "X-Forwarded-Proto", "http", "X-Real-Ip", "192.168.1.2", "Forwarded", "for=1.2.3.4", "X-Forwarded-Foo", "x", "X-Remote-User-Id", "1", "X-Supervisor-Token", "x")
	var got struct {
		Method, Host, Query string
		Headers             http.Header
		Size                int
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil || code != 200 {
		t.Fatalf("echo: %d %s", code, body)
	}
	if got.Method != "POST" || got.Query != "a=1;b=%2F&c" || got.Size != len(big) || got.Host != strings.TrimPrefix(f.fake.URL, "http://") {
		t.Errorf("arrived as %s %s ?%s %d bytes", got.Method, got.Host, got.Query, got.Size)
	}
	for k := range got.Headers {
		switch k {
		case "Accept-Encoding", "Content-Length", "User-Agent", "Cookie":
		default:
			t.Errorf("extra header %s: %v", k, got.Headers[k])
		}
	}
	if c := got.Headers.Get("Cookie"); c != "ingress=x" {
		t.Errorf("cookies %q", c)
	}
	if c := h.Values("Set-Cookie"); len(c) != 1 || c[0] != "ha=1; Path=/; HttpOnly" {
		t.Errorf("cookies set: %q", c)
	}
	if c := h.Get("Clear-Site-Data"); c != "" {
		t.Errorf("an instance can clear the whole domain: %s", c)
	}

	// Longer than the dashboard's own limits, and no service worker.
	if code, body, _ := b.do("GET", f.base+"/slow", nil); code != 200 || body != "ab" {
		t.Fatalf("slow answer: %d %q", code, body)
	}
	if code, _, _ := b.do("GET", f.base+"/service_worker.js", nil, "Service-Worker", "script"); code != 404 {
		t.Fatalf("service worker: %d", code)
	}

	// A page of another instance is on the same site, so its requests carry
	// the cookie too. Only a link may lead here.
	other := "http://other.ha.localhost"
	for _, x := range []struct {
		method string
		want   int
		h      []string
	}{
		{"GET", 200, []string{"Sec-Fetch-Site", "same-origin", "Sec-Fetch-Mode", "cors", "Origin", f.base}},
		{"POST", 200, []string{"Sec-Fetch-Site", "same-origin", "Sec-Fetch-Mode", "navigate", "Origin", "null"}},
		{"POST", 200, []string{"Origin", f.base}},
		{"GET", 200, []string{"Sec-Fetch-Site", "cross-site", "Sec-Fetch-Mode", "navigate", "Sec-Fetch-Dest", "document"}},
		{"GET", 503, []string{"Sec-Fetch-Site", "same-site", "Sec-Fetch-Mode", "navigate", "Sec-Fetch-Dest", "iframe"}},
		{"GET", 503, []string{"Sec-Fetch-Site", "same-site", "Sec-Fetch-Mode", "no-cors", "Sec-Fetch-Dest", "image"}},
		{"POST", 503, []string{"Sec-Fetch-Site", "same-site", "Sec-Fetch-Mode", "navigate", "Sec-Fetch-Dest", "document", "Origin", other}},
		{"POST", 503, []string{"Origin", other}},
		{"POST", 503, []string{"Origin", "null"}},
	} {
		if code, _, _ := b.do(x.method, f.base+"/echo", nil, x.h...); code != x.want {
			t.Errorf("%s %v: %d, want %d", x.method, x.h, code, x.want)
		}
	}
	if _, err := b.socketFrom(f.base, other); err == nil {
		t.Error("a page of another instance can use the websocket")
	}

	ws, err := b.socket(f.base)
	if err != nil {
		t.Fatal(err)
	}
	v := f.m.testView(f.id).Open
	if v == nil || !v.Allowed || !v.On || v.Address != f.base || len(v.Now) != 1 || v.Now[0].Name != "admin" {
		t.Fatalf("view: %+v", v)
	}
	// Once, however many requests there were.
	if f.opened() != 1 || !f.m.hasEvent("Thuis & Zo", "Home Assistant opened through HassFleet") || !f.m.hasEvent("Thuis & Zo", "Opening through HassFleet switched on") {
		t.Fatalf("activity: opened %d times", f.opened())
	}
	// Opening again in the same browser is the same session.
	if code, _ := b.enter(f.link(t)); code != 200 || len(f.m.testView(f.id).Open.Now) != 1 {
		t.Fatalf("again: %d %+v", code, f.m.testView(f.id).Open.Now)
	}

	if code, out := f.api.send("DELETE", "/api/instances/"+f.id+"/open", ""); code != 200 || out["closed"] != 1.0 {
		t.Fatalf("close all: %d %v", code, out)
	}
	if !closes(ws) {
		t.Fatal("the websocket stays open after Close all")
	}
	// Not 401 or 403: Home Assistant's page would throw away its login.
	if code, _, _ := b.do("GET", f.base+"/echo", nil); code != 503 {
		t.Fatalf("after Close all: %d", code)
	}
}

func TestOpenTickets(t *testing.T) {
	f := newOpenFleet(t, true)
	f.on(t)
	link := f.link(t)
	page, ticket, _ := strings.Cut(link, "#")
	b := newBrowser(t, f.addr)
	body := `{"ticket":"` + ticket + `"}`
	for _, h := range [][]string{
		{"Content-Type", "application/json"},
		{"Content-Type", "application/json", "Origin", "http://evil.example"},
		{"Content-Type", "application/json", "Origin", "null"},
		{"Content-Type", "text/plain", "Origin", f.base},
	} {
		if code, _, _ := b.do("POST", page, strings.NewReader(body), h...); code != 403 {
			t.Fatalf("%v: %d", h, code)
		}
	}
	if code, _ := b.enter(link); code != 200 {
		t.Fatal("the ticket was used up by requests that were refused")
	}
	if code, _ := newBrowser(t, f.addr).enter(link); code != 403 {
		t.Fatalf("a ticket works twice: %d", code)
	}
	other := strings.Replace(f.link(t), "thuis-zo.", "other.", 1)
	if code, _ := newBrowser(t, f.addr).enter(other); code != 403 {
		t.Fatalf("a ticket works on another address: %d", code)
	}
	late := f.link(t)
	f.m.opener.mu.Lock()
	for k, x := range f.m.opener.tickets {
		x.expires = time.Now().Add(-time.Second)
		f.m.opener.tickets[k] = x
	}
	f.m.opener.mu.Unlock()
	if code, _ := newBrowser(t, f.addr).enter(late); code != 403 {
		t.Fatalf("an old ticket works: %d", code)
	}
	// On a real domain the cookie needs HTTPS, and is bound to the address.
	_ = f.m.store.Update(func(d *Data) error { d.OpenDomain = "ha.example.com"; return nil })
	link = f.link(t)
	if !strings.HasPrefix(link, "https://thuis-zo.ha.example.com/.hassfleet/enter#") {
		t.Fatal(link)
	}
	plain := strings.Replace(link, "https:", "http:", 1)
	if code, _ := b.enter(plain); code != 403 {
		t.Fatalf("works without HTTPS: %d", code)
	}
	page, ticket, _ = strings.Cut(plain, "#")
	code, _, h := b.do("POST", page, strings.NewReader(`{"ticket":"`+ticket+`"}`), "Content-Type", "application/json", "Origin", "https://thuis-zo.ha.example.com", "X-Forwarded-Proto", "https")
	if c := h.Get("Set-Cookie"); code != 200 || !strings.HasPrefix(c, "__Host-hassfleet-open=") || !strings.Contains(c, "; Secure") || !strings.Contains(c, "; HttpOnly") || strings.Contains(c, "Domain") {
		t.Fatalf("https: %d %q", code, c)
	}
	if code, body, _ := b.do("GET", "http://test.ha.example.com/.hassfleet/test", nil, "X-Forwarded-Proto", "https"); code != 200 || !strings.Contains(body, "It works") || !strings.Contains(body, "below ha.example.com") {
		t.Fatalf("test page: %d %s", code, body)
	}
	if code, body, _ := b.do("GET", "http://test.ha.example.com/.hassfleet/test", nil); code != 200 || !strings.Contains(body, "without HTTPS") {
		t.Fatalf("test page without HTTPS: %d %s", code, body)
	}
}

// What ends a session: rights, the switch, logging out, and time.
func TestOpenEnds(t *testing.T) {
	f := newOpenFleet(t, true)
	f.on(t)
	user := newUser("Sanne", "x", "user")
	user.Access = []Grant{{Instance: f.id, Level: "manage"}}
	_ = f.m.store.Update(func(d *Data) error { d.Users = append(d.Users, user); return nil })
	start := func() (*browser, *websocket.Conn, apiClient) {
		t.Helper()
		tok := testSession(f.m, user.ID, stateFull, "")
		api := apiClient{t, f.api.url, cookiePlain + "=" + tok}
		code, out := api.send("POST", "/api/instances/"+f.id+"/open", "")
		if code != 200 {
			t.Fatalf("ticket: %d %v", code, out)
		}
		b := newBrowser(t, f.addr)
		if code, body := b.enter(out["url"].(string)); code != 200 {
			t.Fatalf("enter: %d %s", code, body)
		}
		ws, err := b.socket(f.base)
		if err != nil {
			t.Fatal(err)
		}
		return b, ws, api
	}
	gone := func(what string, b *browser, ws *websocket.Conn) {
		t.Helper()
		if !closes(ws) {
			t.Fatalf("%s: the websocket stays open", what)
		}
		if code, _, _ := b.do("GET", f.base+"/echo", nil); code != 503 {
			t.Fatalf("%s: %d", what, code)
		}
	}

	b, ws, api := start()
	if code, _ := api.send("POST", "/api/logout", ""); code != 200 {
		t.Fatal("logout")
	}
	gone("logout", b, ws)

	b, ws, api = start()
	if code, _ := f.api.send("PATCH", "/api/users/"+user.ID, `{"role":"user","access":[{"instance":"`+f.id+`","level":"update"}]}`); code != 200 {
		t.Fatal("rights")
	}
	gone("fewer rights", b, ws)
	if code, _ := api.send("POST", "/api/instances/"+f.id+"/open", ""); code != 403 {
		t.Fatalf("a ticket without the right: %d", code)
	}
	if code, out := api.send("GET", "/api/instances/"+f.id, ""); code != 200 || out["open"] != nil {
		t.Fatalf("shown without the right: %d %v", code, out["open"])
	}
	_ = f.m.store.Update(func(d *Data) error {
		d.userByID(user.ID).Access = []Grant{{Instance: f.id, Level: "manage"}}
		return nil
	})

	b, ws, _ = start()
	if code, _ := f.api.send("PUT", "/api/instances/"+f.id+"/open", `{"on":false}`); code != 200 {
		t.Fatal("off")
	}
	gone("switched off", b, ws)
	f.on(t)

	// In use it stays; half an hour after the last request it ends.
	b, ws, _ = start()
	now := time.Now()
	f.m.sweepOpen(now.Add(2 * time.Hour))
	if code, _, _ := b.do("GET", f.base+"/echo", nil); code != 200 {
		t.Fatalf("ended while in use: %d", code)
	}
	f.m.sweepOpen(now.Add(12*time.Hour + time.Minute))
	gone("12 hours", b, ws)
	b, ws, _ = start()
	ws.Close()
	waitFor(t, "end by itself", func() bool {
		f.m.sweepOpen(time.Now().Add(31 * time.Minute))
		return len(f.m.testView(f.id).Open.Now) == 0
	})
	_ = b
}

func TestOpenNotAllowed(t *testing.T) {
	f := newOpenFleet(t, false)
	f.on(t)
	if v := f.m.testView(f.id).Open; v == nil || v.Allowed {
		t.Fatalf("view: %+v", v)
	}
	if code, out := f.api.send("POST", "/api/instances/"+f.id+"/open", ""); code != 409 || !strings.Contains(out["error"].(string), "does not allow") {
		t.Fatalf("ticket: %d %v", code, out)
	}
	// The connector refuses on its own, whatever the manager believes.
	_, err := f.m.dialInstance(context.Background(), "tcp", net.JoinHostPort(hex.EncodeToString([]byte(f.id)), "80"))
	if err == nil || !strings.Contains(err.Error(), "switched off in the HassFleet Connector") {
		t.Fatalf("connector: %v", err)
	}
}

// A Home Assistant that lets the connector's address in without a password is
// not opened.
func TestOpenTrustedNetworks(t *testing.T) {
	f := newOpenFleet(t, true)
	f.fake.SetTrusted(true)
	f.on(t)
	b := newBrowser(t, f.addr)
	if code, body := b.enter(f.link(t)); code != 200 {
		t.Fatalf("enter: %d %s", code, body)
	}
	code, body, _ := b.do("GET", f.base+"/", nil, "Accept", "text/html")
	if code != 502 || !strings.Contains(body, "trusted_networks") || strings.Contains(body, "Welcome home") {
		t.Fatalf("%d %s", code, body)
	}
	if _, err := b.socket(f.base); err == nil {
		t.Fatal("the websocket works")
	}
	// What the connector refused was never open.
	if v := f.m.testView(f.id).Open; len(v.Now) != 0 || f.opened() != 0 {
		t.Fatalf("refused, but open: %+v, %d in the activity", v.Now, f.opened())
	}
	// It is once the connector, which asks again, lets it through.
	f.fake.SetTrusted(false)
	waitFor(t, "opened after all", func() bool {
		code, _, _ := b.do("GET", f.base+"/", nil)
		return code == 200
	})
	if v := f.m.testView(f.id).Open; len(v.Now) != 1 || f.opened() != 1 {
		t.Fatalf("open: %+v, %d in the activity", v.Now, f.opened())
	}
}

// Closing what never reached Home Assistant closes nothing that was open.
func TestOpenCloseBeforeReached(t *testing.T) {
	f := newOpenFleet(t, true)
	f.fake.SetTrusted(true)
	f.on(t)
	b := newBrowser(t, f.addr)
	if code, body := b.enter(f.link(t)); code != 200 {
		t.Fatalf("enter: %d %s", code, body)
	}
	b.do("GET", f.base+"/", nil)
	if code, out := f.api.send("DELETE", "/api/instances/"+f.id+"/open", ""); code != 200 || out["closed"] != 0.0 {
		t.Fatalf("close all: %d %v", code, out)
	}
	if f.m.hasEvent("Thuis & Zo", "Home Assistant closed for everyone") {
		t.Fatal("in the activity")
	}
	// The session itself is gone all the same.
	if code, body, _ := b.do("GET", f.base+"/", nil, "Accept", "text/html"); code != 403 {
		t.Fatalf("after: %d %s", code, body)
	}
}

// A request that was passed on but not answered may have done something, so it
// counts: else giving up early would leave no trace.
func TestOpenGivenUpBeforeTheAnswer(t *testing.T) {
	f := newOpenFleet(t, true)
	f.on(t)
	b := newBrowser(t, f.addr)
	if code, body := b.enter(f.link(t)); code != 200 {
		t.Fatalf("enter: %d %s", code, body)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "POST", f.base+"/hang", strings.NewReader("x"))
	done := make(chan struct{})
	go func() {
		defer close(done)
		if resp, err := b.c.Do(req); err == nil {
			resp.Body.Close()
		}
	}()
	waitFor(t, "request at Home Assistant", func() bool { return f.fake.Hanging() > 0 })
	if f.opened() != 0 {
		t.Fatal("recorded before there was an outcome")
	}
	cancel()
	<-done
	waitFor(t, "in the activity", func() bool { return f.opened() == 1 })
	if v := f.m.testView(f.id).Open; len(v.Now) != 1 {
		t.Fatalf("open now: %+v", v.Now)
	}
}

// Home Assistant had the request and hung up: that counts too.
func TestOpenRequestNotAnswered(t *testing.T) {
	f := newOpenFleet(t, true)
	f.on(t)
	b := newBrowser(t, f.addr)
	if code, body := b.enter(f.link(t)); code != 200 {
		t.Fatalf("enter: %d %s", code, body)
	}
	b.do("POST", f.base+"/drop", strings.NewReader("x"))
	waitFor(t, "in the activity", func() bool { return f.opened() == 1 })
}

// Home Assistant cannot pass its own answer off as the connector's refusal,
// which would leave the opening out of the activity.
func TestOpenHomeAssistantCannotPretendToBeRefused(t *testing.T) {
	f := newOpenFleet(t, true)
	f.on(t)
	b := newBrowser(t, f.addr)
	if code, body := b.enter(f.link(t)); code != 200 {
		t.Fatalf("enter: %d %s", code, body)
	}
	if code, body, _ := b.do("GET", f.base+"/pretend", nil); code != 200 || body != "from Home Assistant" {
		t.Fatalf("%d %s", code, body)
	}
	if f.opened() != 1 {
		t.Fatal("not in the activity")
	}
}

// opened counts the lines of the activity log that say it was opened.
func (f openFleet) opened() (n int) {
	f.m.mu.Lock()
	defer f.m.mu.Unlock()
	for _, e := range f.m.events {
		if e.Text == textOpened && e.InstID == f.id && e.User == "admin" && e.IP == "127.0.0.1" {
			n++
		}
	}
	return n
}

func TestOpenDomain(t *testing.T) {
	for in, want := range map[string]string{
		"ha.example.com": "ha.example.com", " https://*.HA.Example.com/ ": "ha.example.com", "ha.localhost:8080": "ha.localhost:8080", "": "",
		"example.com": "!", "fleet.example.com": "!", "localhost": "!", "192.168.1.5": "!", "ha example.com": "!", "ha..com": "!", "ha.example.com:99999": "!", "ha.example.com/path": "!",
	} {
		got, err := cleanDomain(in, "fleet.example.com:443")
		if (err != nil) != (want == "!") || err == nil && got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	d := &Data{Instances: []*Instance{{Name: "Oma's huis", OpenName: "omas-huis"}, {Name: "Omas huis"}, {Name: "Test"}, {Name: "日本"}, {Name: "Café Zoë"}}}
	for i, want := range []string{"omas-huis", "omas-huis-2", "test-2", "instance", "cafe-zoe"} {
		if got := openName(d, d.Instances[i]); got != want {
			t.Errorf("%s: %s, want %s", d.Instances[i].Name, got, want)
		}
	}
}

// Logging out closes what was opened under an earlier sign-in of the same
// browser, and someone else signing in there closes it right away.
func TestOpenFollowsSigningInAgain(t *testing.T) {
	f := newOpenFleet(t, true)
	f.on(t)
	manager := func(name string) *User {
		u := addUser(t, f.m, name, "user", true)
		_ = f.m.store.Update(func(d *Data) error {
			d.userByID(u.ID).Access = []Grant{{Instance: f.id, Level: "manage"}}
			return nil
		})
		return u
	}
	sanne, kim := manager("sanne"), manager("kim")

	dash := newBrowser(t, f.addr)
	post := func(path, body string) (int, string, http.Header) {
		t.Helper()
		return dash.do("POST", "http://hf.test"+path, strings.NewReader(body), "X-HassFleet", "1")
	}
	password := func(u *User) {
		t.Helper()
		code, body, h := post("/api/login", `{"username":"`+u.Username+`","password":"`+testPassword+`"}`)
		if code != 200 {
			t.Fatalf("password: %d %s", code, body)
		}
		// Long enough that the next sign-in still knows the session it replaces.
		if c := h.Get("Set-Cookie"); !strings.Contains(c, fmt.Sprintf("Max-Age=%d;", int(2*absTimeout/time.Second))) {
			t.Fatalf("cookie: %q", c)
		}
	}
	signIn := func(u *User) {
		t.Helper()
		password(u)
		_ = f.m.store.Update(func(d *Data) error { d.userByID(u.ID).TOTPLastStep = 0; return nil })
		if code, body, _ := post("/api/login/mfa", `{"code":"`+nowCode()+`"}`); code != 200 {
			t.Fatalf("code: %d %s", code, body)
		}
	}
	link := func() string {
		t.Helper()
		code, body, _ := post("/api/instances/"+f.id+"/open", "")
		var out struct{ URL string }
		if err := json.Unmarshal([]byte(body), &out); err != nil || code != 200 {
			t.Fatalf("ticket: %d %s", code, body)
		}
		return out.URL
	}
	start := func() (*browser, *websocket.Conn) {
		t.Helper()
		b := newBrowser(t, f.addr)
		if code, body := b.enter(link()); code != 200 {
			t.Fatalf("enter: %d %s", code, body)
		}
		ws, err := b.socket(f.base)
		if err != nil {
			t.Fatal(err)
		}
		return b, ws
	}
	gone := func(what string, b *browser, ws *websocket.Conn) {
		t.Helper()
		if !closes(ws) {
			t.Fatalf("%s: the websocket stays open", what)
		}
		if code, _, _ := b.do("GET", f.base+"/echo", nil); code != 503 {
			t.Fatalf("%s: %d", what, code)
		}
	}
	// idleOut ends the dashboard sessions of u, as half an hour in the
	// instance's tab does.
	idleOut := func(u *User) {
		f.m.sessions.mu.Lock()
		defer f.m.sessions.mu.Unlock()
		for _, ss := range f.m.sessions.byToken {
			if ss.userID == u.ID {
				ss.seen = time.Now().Add(-idleTimeout - time.Minute)
			}
		}
	}

	// The same person signs in again: it stays, and ends with that sign-in.
	signIn(sanne)
	b, ws := start()
	idleOut(sanne)
	if code, _, _ := post("/api/instances/"+f.id+"/open", ""); code != 401 {
		t.Fatalf("the dashboard session did not idle out: %d", code)
	}
	signIn(sanne)
	if code, _, _ := b.do("GET", f.base+"/echo", nil); code != 200 {
		t.Fatalf("signing in again closed it: %d", code)
	}
	if code, _, _ := post("/api/logout", ""); code != 200 {
		t.Fatal("logout")
	}
	gone("logout after signing in again", b, ws)

	// Opening it once more after signing in again keeps the other tabs.
	signIn(sanne)
	b, ws = start()
	signIn(sanne)
	before := f.m.testView(f.id).Open.Now
	if code, _ := b.enter(link()); code != 200 || len(before) != 1 || !slices.Equal(f.m.testView(f.id).Open.Now, before) {
		t.Fatalf("opening again is another session: %d %+v", code, f.m.testView(f.id).Open.Now)
	}
	post("/api/logout", "")
	gone("logout", b, ws)

	// A link from before logging out no longer works.
	signIn(sanne)
	old := link()
	post("/api/logout", "")
	if code, body := newBrowser(t, f.addr).enter(old); code != 403 {
		t.Fatalf("a link works after logout: %d %s", code, body)
	}

	// Too many wrong codes end the sign-in, and what was handed to it.
	signIn(sanne)
	b, ws = start()
	password(sanne)
	for i := 0; i < 5; i++ {
		post("/api/login/mfa", `{"code":"000000x"}`)
	}
	gone("wrong codes", b, ws)
	f.m.sessions.mu.Lock()
	clear(f.m.sessions.failures) // the limit on wrong codes is not what is tested
	f.m.sessions.mu.Unlock()

	// Someone else signs in on the same computer.
	signIn(kim)
	b, ws = start()
	signIn(sanne)
	gone("another person", b, ws)

	// Or accepts an invite there.
	b, ws = start()
	admin := apiClient{t, f.api.url, cookieOf(f.m, addUser(t, f.m, "boss", "admin", true), stateFull)}
	code, out := admin.send("POST", "/api/invites", `{"role":"user"}`)
	if code != 200 {
		t.Fatalf("invite: %d %v", code, out)
	}
	// Not through the server: its short timeouts are over before the password
	// is hashed.
	u, _ := url.Parse("http://hf.test")
	cookie := dash.c.Jar.Cookies(u)[0]
	if w := from(f.m.Handler(), "127.0.0.1", "POST", "/api/invite/accept", `{"token":"`+out["token"].(string)+`","username":"new","password":"`+testPassword+`"}`, "Cookie", cookie.Name+"="+cookie.Value); w.Code != 200 {
		t.Fatalf("accept: %d %s", w.Code, w.Body)
	}
	gone("an accepted invite", b, ws)

	// The cookie of a session that is replaced is overwritten, so it ends.
	other := func() string {
		t.Helper()
		api := apiClient{t, f.api.url, cookieOf(f.m, kim, stateFull)}
		code, out := api.send("POST", "/api/instances/"+f.id+"/open", "")
		if code != 200 {
			t.Fatalf("ticket: %d %v", code, out)
		}
		return out["url"].(string)
	}
	b = newBrowser(t, f.addr)
	if code, _ := b.enter(other()); code != 200 {
		t.Fatal("enter")
	}
	ws, err := b.socket(f.base)
	if err != nil {
		t.Fatal(err)
	}
	// The new one is not listed before Home Assistant answers it.
	if code, _ := b.enter(other()); code != 200 || !closes(ws) || len(f.m.testView(f.id).Open.Now) != 0 {
		t.Fatalf("the replaced session goes on: %d %+v", code, f.m.testView(f.id).Open.Now)
	}
	if code, _, _ := b.do("GET", f.base+"/echo", nil); code != 200 || len(f.m.testView(f.id).Open.Now) != 1 {
		t.Fatalf("the new session: %d %+v", code, f.m.testView(f.id).Open.Now)
	}
}

// A removed instance's address holds its login in the browser.
func TestRemovedNamesAreNotReused(t *testing.T) {
	m := newTestManager(t)
	api := newAPI(t, m)
	unlockSession(m, api.cookie)
	if code, out := api.send("PUT", "/api/settings/open", `{"domain":"ha.example.com"}`); code != 200 {
		t.Fatalf("domain: %d %v", code, out)
	}
	open := func() (string, string) {
		t.Helper()
		id, _ := addInstance(t, m, "Julian")
		if code, out := api.send("PUT", "/api/instances/"+id+"/open", `{"on":true}`); code != 200 {
			t.Fatalf("on: %d %v", code, out)
		}
		return id, m.testView(id).Open.Address
	}
	for _, want := range []string{"julian", "julian-2", "julian-3"} {
		id, address := open()
		if address != "https://"+want+".ha.example.com" {
			t.Fatalf("%s, want %s", address, want)
		}
		if code, out := api.send("DELETE", "/api/instances/"+id, ""); code != 200 {
			t.Fatalf("remove: %d %v", code, out)
		}
	}
	// It is kept on disk.
	again, err := openStore(m.cfg.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	again.View(func(d *Data) {
		if len(d.RetiredNames) != 3 {
			t.Fatalf("saved: %q", d.RetiredNames)
		}
	})
}
