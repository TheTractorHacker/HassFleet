package ha

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestRestartThatWasNotSentFails(t *testing.T) {
	ctx := context.Background()
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	if err := New(gone.URL, "t").Restart(ctx, RestartCore); err == nil {
		t.Fatal("refused connection counted as a restart")
	}
	untrusted := httptest.NewTLSServer(http.NotFoundHandler())
	defer untrusted.Close()
	if err := New(untrusted.URL, "t").Restart(ctx, RestartCore); err == nil {
		t.Fatal("certificate that is not trusted counted as a restart")
	}
	// Going down after the request arrived is a restart under way.
	dropping := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }))
	defer dropping.Close()
	if err := New(dropping.URL, "t").Restart(ctx, RestartCore); err != nil {
		t.Fatalf("dropped connection: %v", err)
	}
}

func TestLargeAnswersRefused(t *testing.T) {
	old := maxResponse
	maxResponse = 1 << 10
	t.Cleanup(func() { maxResponse = old })
	big := strings.Repeat("x", 4<<10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/websocket" {
			_, _ = w.Write([]byte(`{"version":"` + big + `"}`))
			return
		}
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		var msg map[string]any
		_ = ws.WriteJSON(map[string]string{"type": "auth_required"})
		_ = ws.ReadJSON(&msg)
		_ = ws.WriteJSON(map[string]string{"type": "auth_ok"})
		_ = ws.ReadJSON(&msg)
		_ = ws.WriteJSON(map[string]any{"id": 1, "type": "result", "success": true, "result": map[string]any{"name": big, "is_admin": true}})
		_ = ws.ReadJSON(&msg)
	}))
	defer srv.Close()
	c := New(srv.URL, "t")
	if _, err := c.Check(context.Background()); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("large answer: %v", err)
	}
	if _, err := c.IsAdmin(context.Background()); err == nil {
		t.Fatal("large websocket message accepted")
	}
}

func TestAnswersOfTooManyValuesRefused(t *testing.T) {
	old := maxValues
	maxValues = 100
	t.Cleanup(func() { maxValues = old })
	many := "[" + strings.Repeat("{},", 200) + "{}]"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/websocket" {
			_, _ = w.Write([]byte(`{"version":"1","components":` + many + `}`))
			return
		}
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		var msg map[string]any
		_ = ws.WriteJSON(map[string]string{"type": "auth_required"})
		_ = ws.ReadJSON(&msg)
		_ = ws.WriteJSON(map[string]string{"type": "auth_ok"})
		_ = ws.ReadJSON(&msg)
		_ = ws.WriteMessage(websocket.TextMessage, []byte(`{"id":1,"type":"result","success":true,"result":`+many+`}`))
		_ = ws.ReadJSON(&msg)
	}))
	defer srv.Close()
	c := New(srv.URL, "t")
	if _, err := c.Check(context.Background()); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("over HTTP: %v", err)
	}
	ws, err := c.dialWS(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer ws.c.Close()
	var out []struct{}
	if err := ws.call(map[string]any{"type": "x"}, &out); err == nil || !strings.Contains(err.Error(), "too many values") {
		t.Fatalf("over the websocket: %v, %d read", err, len(out))
	}
}
