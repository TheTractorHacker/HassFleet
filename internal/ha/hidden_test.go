package ha

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Whether a port is closed or speaks something else is not told to who sees a
// direct instance.
func TestDirectFailuresDoNotSayHow(t *testing.T) {
	ctx := context.Background()
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html>"))
	}))
	defer other.Close()
	for _, url := range []string{gone.URL, other.URL} {
		c, err := NewDirect(url, "t")
		if err != nil {
			t.Fatal(err)
		}
		_, err = c.Check(ctx)
		if err == nil {
			t.Fatal("no error")
		}
		for _, tell := range []string{"refused", "invalid character", url} {
			if strings.Contains(err.Error(), tell) {
				t.Fatalf("says how: %v", err)
			}
		}
		if Reason(err) == err.Error() {
			t.Fatalf("no detail for an admin: %v", err)
		}
	}
	c, _ := NewDirect(gone.URL, "t")
	if err := c.Restart(ctx, RestartCore); err == nil || strings.Contains(err.Error(), "refused") {
		t.Fatalf("restart: %v", err)
	}
}
