package ha

// Direct connections: the manager connects to an address that someone typed
// in, possibly someone who only manages a group. That must not let them use
// the manager to look around the network it is in.

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// NewDirect returns a client for a direct connection. The address may have no
// query, fragment or user name, which could take the place of the API paths,
// redirects are not followed, which could lead anywhere, and its errors leave
// out what the server answered: a name that pointed to Home Assistant when it
// was added can point somewhere else later.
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
	c.direct = true
	return c, nil
}

// StatusError is an answer from Home Assistant other than success.
type StatusError struct {
	Method, URL string
	Status      int
	Body        string // the start of the answer
	// Message is what Home Assistant said in the form it says errors in, as
	// far as told passes it on. It is not part of Error, and only installing an
	// update shows it.
	Message string
}

func (e *StatusError) Error() string {
	if e.Status >= 300 && e.Status < 400 {
		return fmt.Sprintf("%s %s: %d, the address redirects elsewhere; use the address it leads to", e.Method, e.URL, e.Status)
	}
	return strings.TrimSpace(fmt.Sprintf("%s %s: %d %s", e.Method, e.URL, e.Status, e.Body))
}

// said is what an error may tell of an answer other than success. For a
// direct connection that is nothing; the answer goes to the HassFleet log.
func (c *Client) said(method, url string, status int, body string) string {
	body = strings.TrimSpace(body)
	if !c.direct || body == "" {
		return body
	}
	log.Printf("%s %q answered %d: %q", method, url, status, clip(body, 512))
	return ""
}

// notAccepted is how Home Assistant refuses to install from its Marketplace
// before the warning is accepted.
const notAccepted = "Open the Marketplace and read the warning first, installing and updating work once it is accepted"

// told is what may be passed on of Home Assistant's own words. For a direct
// connection only words known from here are: the address may lead elsewhere by
// the time of the call, and what a server there says is not for showing.
func (c *Client) told(message string) string {
	if !c.direct || message == "" || message == notAccepted {
		return message
	}
	return "Home Assistant reported an error; the HassFleet log has what it said"
}

var errorCode = regexp.MustCompile(`^[a-z_]{1,40}$`)

// refused is a command that Home Assistant answered with an error. For a direct
// connection only a plain error code is passed on.
func (c *Client) refused(code, message string) error {
	if !c.direct {
		return fmt.Errorf("%s: %s", code, message)
	}
	log.Printf("direct connection to %q refused a command: %q %q", c.BaseURL, clip(code, 100), clip(message, 512))
	if !errorCode.MatchString(code) {
		return errors.New("command failed")
	}
	return errors.New(code)
}

// unreachable is a failure to talk to a direct connection. How it failed
// (refused, no answer, not a certificate, not Home Assistant) tells what is at
// an address, so only the log says.
type unreachable struct{ cause error }

func (e *unreachable) Error() string {
	return "could not reach Home Assistant; the HassFleet log says why"
}

func (e *unreachable) Unwrap() error { return e.cause }

// hide leaves the cause of err out of its text for a direct connection.
func (c *Client) hide(err error) error {
	if err == nil || !c.direct {
		return err
	}
	log.Printf("direct connection to %q: %v", c.BaseURL, err)
	return &unreachable{err}
}

// Reason is err without what the server at the address said, for showing to
// an admin, or to the log, when trying an address.
func Reason(err error) string {
	var u *unreachable
	if errors.As(err, &u) {
		return u.cause.Error()
	}
	var se *StatusError
	if errors.As(err, &se) {
		short := *se
		short.Body = ""
		return strings.TrimSpace(short.Error())
	}
	return err.Error()
}
