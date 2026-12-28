package ha

// Direct connections: the manager connects to an address that someone typed
// in, possibly someone who only manages a group. That must not let them use
// the manager to look around the network it is in.

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// NewDirect returns a client for a direct connection. The address may have no
// query, fragment or user name, which could take the place of the API paths,
// and redirects are not followed, which could lead anywhere.
func NewDirect(baseURL, token string) (*Client, error) {
	raw := strings.TrimSpace(baseURL)
	bad := errors.New("enter the address of Home Assistant, such as http://192.168.1.10:8123: without a user name and without ? or #")
	if raw == "" || strings.ContainsAny(raw, "?#") ||
		strings.Contains(raw, "://") && !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		return nil, bad
	}
	full := raw
	if !strings.Contains(full, "://") {
		full = "http://" + full
	}
	if u, err := url.Parse(full); err != nil || u.Hostname() == "" || u.User != nil {
		return nil, bad
	}
	c := New(raw, token)
	stay := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	c.http.CheckRedirect, c.install.CheckRedirect = stay, stay
	return c, nil
}

// StatusError is an answer from Home Assistant other than success.
type StatusError struct {
	Method, URL string
	Status      int
	Body        string // the start of the answer
}

func (e *StatusError) Error() string {
	if e.Status >= 300 && e.Status < 400 {
		return fmt.Sprintf("%s %s: %d, the address redirects elsewhere; use the address it leads to", e.Method, e.URL, e.Status)
	}
	return fmt.Sprintf("%s %s: %d %s", e.Method, e.URL, e.Status, e.Body)
}

// Reason is err without what the server at the address said, for showing to
// someone who is trying an address.
func Reason(err error) string {
	var se *StatusError
	if errors.As(err, &se) {
		short := *se
		short.Body = ""
		return strings.TrimSpace(short.Error())
	}
	return err.Error()
}
