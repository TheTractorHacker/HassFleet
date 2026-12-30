// Package ha talks to one Home Assistant instance: it reads versions,
// pending updates, Repairs and backups, and installs updates. It is used by
// the connector (inside an instance) and by the manager for direct mode.
package ha

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/gorilla/websocket"

	"github.com/TheTractorHacker/HassFleet/internal/jsonlimit"
)

// Update feature flags from Home Assistant's UpdateEntityFeature.
const (
	featureInstall = 1
	featureBackup  = 8
)

// maxResponse is the most read of one answer. A direct instance's address
// can point at any server. A variable so tests can shorten it.
var maxResponse int64 = 32 << 20

// maxValues is the most values, such as list items, of one answer: decoded,
// each takes far more memory than its bytes did.
var maxValues = 2_000_000

// Client is a small Home Assistant API client.
type Client struct {
	BaseURL string // http://supervisor/core inside an app, else http(s)://host:8123
	WSURL   string
	Token   string
	// SupervisorURL is set inside an app ("http://supervisor"); it adds
	// install type and machine details. Empty outside an app.
	SupervisorURL string

	http    *http.Client
	install *http.Client
	direct  bool // made by NewDirect: errors leave out what was answered
	guard   bool // see Guard
}

// Update is one available update.
type Update struct {
	EntityID   string `json:"entity_id"`
	Title      string `json:"title"`
	Installed  string `json:"installed"`
	Latest     string `json:"latest"`
	ReleaseURL string `json:"release_url,omitempty"`
	Kind       string `json:"kind"` // core, os, supervisor, app, other
	InProgress bool   `json:"in_progress"`
	// How far the installation is, 0 to 100, when Home Assistant says so.
	Percent        *int `json:"percent,omitempty"`
	SupportsBackup bool `json:"supports_backup"`
	CanInstall     bool `json:"can_install"`

	// For updates Home Assistant cannot install: the device's own page
	// (its configuration URL), where the update is installed instead.
	DeviceName string `json:"device_name,omitempty"`
	DeviceURL  string `json:"device_url,omitempty"`

	// Marketplace is set for an update of Home Assistant's Marketplace.
	// Since connector 0.17.1.
	Marketplace bool `json:"marketplace,omitempty"`
}

// UpdateState is where one update entity is, read while something installs.
type UpdateState struct {
	EntityID   string `json:"entity_id"`
	Pending    bool   `json:"pending"` // there is still a version to install
	InProgress bool   `json:"in_progress"`
	Percent    *int   `json:"percent,omitempty"`
}

// installing reads how far an update is. Home Assistant 2024.11 and newer say
// it in update_percentage, older ones with a number as in_progress. Without a
// number there is none: nothing is guessed.
func installing(attr map[string]any) (bool, *int) {
	var n any
	switch v := attr["in_progress"].(type) {
	case bool:
		if !v {
			return false, nil
		}
		n = attr["update_percentage"]
	case float64:
		n = v
	default:
		return false, nil
	}
	if f, ok := n.(float64); ok && f >= 0 && f <= 100 {
		p := int(f) // rounded down, so that it is not full before it is
		return true, &p
	}
	return true, nil
}

// Progress reads only how far the update entities are: much less work for
// Home Assistant than a whole Status, so it can be asked often.
func (c *Client) Progress(ctx context.Context) ([]UpdateState, error) {
	var states []stateObj
	if err := c.do(ctx, c.http, "GET", c.BaseURL+"/api/states", nil, &states); err != nil {
		return nil, err
	}
	out := []UpdateState{}
	for _, s := range states {
		if !strings.HasPrefix(s.EntityID, "update.") || s.State != "on" && s.State != "off" {
			continue
		}
		u := UpdateState{EntityID: s.EntityID, Pending: s.State == "on"}
		u.InProgress, u.Percent = installing(s.Attributes)
		out = append(out, u)
	}
	return out, nil
}

// Issue is one open repair.
type Issue struct {
	Domain       string `json:"domain"`
	IssueID      string `json:"issue_id"`
	Title        string `json:"title"`
	Severity     string `json:"severity"`
	LearnMoreURL string `json:"learn_more_url,omitempty"`
	Description  string `json:"description,omitempty"`
	Fixable      bool   `json:"fixable,omitempty"`
	// Recent warnings and errors that Home Assistant logged for the
	// integration, newest first.
	Logs []LogEntry `json:"logs,omitempty"`
}

// LogEntry is one warning or error from Home Assistant's system log.
type LogEntry struct {
	Level     string    `json:"level"`
	Logger    string    `json:"logger"`
	Message   string    `json:"message"`
	Source    string    `json:"source,omitempty"`
	Time      time.Time `json:"time"`
	Count     int       `json:"count,omitempty"`
	Exception string    `json:"exception,omitempty"`
}

// BackupInfo summarises the backups Home Assistant knows about.
type BackupInfo struct {
	Available  bool       `json:"available"`
	Count      int        `json:"count"`
	LastBackup *time.Time `json:"last_backup,omitempty"`
	// Since connector 0.9.0: the backups, newest first (at most 20), whether
	// Home Assistant is busy with one, and why the last one failed.
	Backups    []BackupEntry `json:"backups,omitempty"`
	Busy       bool          `json:"busy,omitempty"`
	LastFailed string        `json:"last_failed,omitempty"`
}

// Status is everything the dashboard shows for one instance.
type Status struct {
	Version      string   `json:"version"`
	LocationName string   `json:"location_name"`
	InstallType  string   `json:"install_type"`
	Machine      string   `json:"machine,omitempty"`
	Updates      []Update `json:"updates"`
	// Update entities that are off: up to date, or the version was skipped.
	// One that is neither here nor in Updates is unavailable or not loaded
	// yet. Nil from older connectors, so it is sent also when empty.
	UpdatesOff []string   `json:"updates_off"`
	Issues     []Issue    `json:"issues"`
	Backup     BackupInfo `json:"backup"`
	CheckedAt  time.Time  `json:"checked_at"`
	Warnings   []string   `json:"warnings,omitempty"`
	// NotRunning is set when Home Assistant answered while it was not running:
	// starting, stopping or stuck. Entities, updates and backups can then be
	// missing. Since connector 0.13.0.
	NotRunning bool `json:"not_running,omitempty"`

	// Details for the instance page. Older connectors leave them empty.
	ExternalURL       string    `json:"external_url,omitempty"`
	InternalURL       string    `json:"internal_url,omitempty"`
	TimeZone          string    `json:"time_zone,omitempty"`
	Integrations      int       `json:"integrations,omitempty"`
	Entities          int       `json:"entities,omitempty"`
	OSVersion         string    `json:"os_version,omitempty"`
	SupervisorVersion string    `json:"supervisor_version,omitempty"`
	Host              *HostInfo `json:"host,omitempty"`

	// Integrations that failed to set up. Nil from older connectors.
	FailedEntries []FailedEntry `json:"failed_entries,omitzero"`

	// LogsRead is set when the system log was read for repairs, so an empty
	// Logs list means "nothing logged" rather than "an older connector".
	LogsRead bool `json:"logs_read,omitempty"`
	// RemoteURL is the Home Assistant Cloud address when remote access is on.
	RemoteURL string `json:"remote_url,omitempty"`
	// LocalURL is the address on the local network, from the Supervisor.
	LocalURL string `json:"local_url,omitempty"`
	// NotAdmin is set when the token's user is not an administrator: Home
	// Assistant then refuses Repairs and the system log.
	NotAdmin bool `json:"not_admin,omitempty"`
	// User is the name of the Home Assistant user HassFleet acts as, such as
	// "Supervisor" for the app connector.
	User string `json:"user,omitempty"`
	// Since connector 0.9.0: devices, batteries and resource use, and the
	// system log. Nil from older connectors.
	Health *Health     `json:"health,omitempty"`
	Log    *LogSummary `json:"log,omitempty"`
	// Whether the Marketplace warning is accepted by the user HassFleet acts
	// as. Nil when there is no Marketplace update, when it cannot be read, and
	// from connectors before 0.17.1.
	MarketplaceAccepted *bool `json:"marketplace_accepted,omitempty"`
}

// FailedEntry is a configured integration that is not running because
// setting it up failed.
type FailedEntry struct {
	EntryID string     `json:"entry_id"`
	Domain  string     `json:"domain"`
	Title   string     `json:"title"`
	State   string     `json:"state"` // setup_error, setup_retry, migration_error, failed_unload
	Reason  string     `json:"reason,omitempty"`
	Logs    []LogEntry `json:"logs,omitempty"`
}

// failedStates are config entry states that mean an integration is not
// working. Disabled entries are "not_loaded" and do not count.
var failedStates = map[string]bool{"setup_error": true, "setup_retry": true, "migration_error": true, "failed_unload": true}

// HostInfo comes from the Supervisor; only on OS and Supervised installs.
type HostInfo struct {
	Hostname  string  `json:"hostname,omitempty"`
	OS        string  `json:"os,omitempty"`
	DiskTotal float64 `json:"disk_total,omitempty"` // GB
	DiskUsed  float64 `json:"disk_used,omitempty"`  // GB
}

// New returns a client for baseURL using a long-lived or Supervisor token.
func New(baseURL, token string) *Client {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	base = strings.TrimSuffix(base, "/api")
	var ws string
	if base == "http://supervisor/core" {
		ws = "ws://supervisor/core/websocket"
	} else {
		switch {
		case strings.HasPrefix(base, "https://"):
			ws = "wss://" + strings.TrimPrefix(base, "https://")
		case strings.HasPrefix(base, "http://"):
			ws = "ws://" + strings.TrimPrefix(base, "http://")
		default:
			ws = "ws://" + base
			base = "http://" + base
		}
		ws += "/api/websocket"
	}
	return &Client{
		BaseURL: base,
		WSURL:   ws,
		Token:   token,
		http:    &http.Client{Timeout: 30 * time.Second},
		// Installing can take a long time and Core restarts mid-call.
		install: &http.Client{Timeout: 60 * time.Minute},
	}
}

func (c *Client) do(ctx context.Context, hc *http.Client, method, url string, body any, out any) error {
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		return c.hide(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("%w (%d)", errTokenRefused, resp.StatusCode)
	}
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		return &StatusError{Method: method, URL: url, Status: resp.StatusCode, Message: c.told(message(resp.Header, raw)),
			Body: c.said(method, url, resp.StatusCode, string(raw[:min(len(raw), 512)]))}
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	lr := &io.LimitedReader{R: resp.Body, N: maxResponse + 1}
	err = json.NewDecoder(jsonlimit.Reader(lr, maxValues)).Decode(out)
	if lr.N <= 0 || errors.Is(err, jsonlimit.ErrTooMany) {
		return fmt.Errorf("%s %s: the answer is too large", method, url)
	}
	return c.hide(err)
}

var errTokenRefused = errors.New("home assistant refused the token")

// message is what Home Assistant says in an answer such as
// {"message": "..."}, or "".
func message(h http.Header, raw []byte) string {
	if !strings.HasPrefix(h.Get("Content-Type"), "application/json") {
		return ""
	}
	var m struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &m) != nil {
		return ""
	}
	return m.Message
}

type stateObj struct {
	EntityID    string         `json:"entity_id"`
	State       string         `json:"state"`
	Attributes  map[string]any `json:"attributes"`
	LastChanged time.Time      `json:"last_changed"`
}

func str(m map[string]any, k string) string {
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}

// Check verifies the URL and token by reading /api/config.
func (c *Client) Check(ctx context.Context) (version string, err error) {
	var cfg struct {
		Version string `json:"version"`
	}
	if err := c.do(ctx, c.http, "GET", c.BaseURL+"/api/config", nil, &cfg); err != nil {
		return "", err
	}
	if cfg.Version == "" {
		return "", errors.New("this does not look like a Home Assistant API")
	}
	return cfg.Version, nil
}

// IsAdmin reports whether the token's user is an administrator.
func (c *Client) IsAdmin(ctx context.Context) (bool, error) {
	ws, err := c.dialWS(ctx)
	if err != nil {
		return false, err
	}
	defer ws.c.Close()
	_, admin, err := currentUser(ws)
	return admin, err
}

func currentUser(ws *wsConn) (name string, admin bool, err error) {
	var u struct {
		Name    string `json:"name"`
		IsAdmin bool   `json:"is_admin"`
	}
	if err := ws.call(map[string]any{"type": "auth/current_user"}, &u); err != nil {
		return "", false, err
	}
	return clip(u.Name, 100), u.IsAdmin, nil
}

// NotifyServicePattern is what a notify service name may look like. Only
// these services can be called to send a message.
var NotifyServicePattern = regexp.MustCompile(`^[a-z0-9_]{1,100}$`)

// NotifyServices lists the instance's notify services, e.g. "mobile_app_pixel".
func (c *Client) NotifyServices(ctx context.Context) ([]string, error) {
	var domains []struct {
		Domain   string                     `json:"domain"`
		Services map[string]json.RawMessage `json:"services"`
	}
	if err := c.do(ctx, c.http, "GET", c.BaseURL+"/api/services", nil, &domains); err != nil {
		return nil, err
	}
	out := []string{}
	for _, d := range domains {
		if d.Domain != "notify" {
			continue
		}
		for name := range d.Services {
			if NotifyServicePattern.MatchString(name) {
				out = append(out, name)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

// Notify sends a message with notify.<service>.
func (c *Client) Notify(ctx context.Context, service, title, message string) error {
	if !NotifyServicePattern.MatchString(service) {
		return fmt.Errorf("not a notify service: %q", service)
	}
	body := map[string]any{"title": title, "message": message}
	return c.do(ctx, c.http, "POST", c.BaseURL+"/api/services/notify/"+service, body, nil)
}

// CheckUpdates asks Home Assistant to look for new versions now by
// refreshing every update entity. On HA OS and Supervised, Home Assistant
// then reloads the app store itself, with its own rights: an app may not ask
// the Supervisor for that through Home Assistant, and needs no admin token.
func (c *Client) CheckUpdates(ctx context.Context) error {
	var states []struct {
		EntityID string `json:"entity_id"`
	}
	if err := c.do(ctx, c.http, "GET", c.BaseURL+"/api/states", nil, &states); err != nil {
		return err
	}
	var ids []string
	for _, s := range states {
		if strings.HasPrefix(s.EntityID, "update.") {
			ids = append(ids, s.EntityID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	body := map[string]any{"entity_id": ids}
	return c.do(ctx, c.http, "POST", c.BaseURL+"/api/services/homeassistant/update_entity", body, nil)
}

// Status gathers the full status of the instance.
func (c *Client) Status(ctx context.Context) (*Status, error) {
	st := &Status{CheckedAt: time.Now().UTC(), Updates: []Update{}, UpdatesOff: []string{}, Issues: []Issue{}}

	var cfg struct {
		Version      string   `json:"version"`
		LocationName string   `json:"location_name"`
		ExternalURL  *string  `json:"external_url"`
		InternalURL  *string  `json:"internal_url"`
		TimeZone     string   `json:"time_zone"`
		Components   []string `json:"components"`
		State        string   `json:"state"`
	}
	if err := c.do(ctx, c.http, "GET", c.BaseURL+"/api/config", nil, &cfg); err != nil {
		return nil, err
	}
	st.Version, st.LocationName, st.TimeZone = cfg.Version, cfg.LocationName, cfg.TimeZone
	st.NotRunning = notRunning(cfg.State)
	if cfg.ExternalURL != nil {
		st.ExternalURL = *cfg.ExternalURL
	}
	if cfg.InternalURL != nil {
		st.InternalURL = *cfg.InternalURL
	}
	// Count integrations, not platforms ("sensor.template" belongs to "template").
	domains := map[string]bool{}
	for _, comp := range cfg.Components {
		if i := strings.IndexByte(comp, '.'); i >= 0 {
			comp = comp[i+1:]
		}
		domains[comp] = true
	}
	st.Integrations = len(domains)

	var states []stateObj
	if err := c.do(ctx, c.http, "GET", c.BaseURL+"/api/states", nil, &states); err != nil {
		return nil, err
	}
	st.Entities = len(states)
	hasOS, hasSupervisor := false, false
	for _, s := range states {
		if !strings.HasPrefix(s.EntityID, "update.") {
			continue
		}
		kind := classify(s)
		if kind == "os" {
			hasOS = true
		}
		if kind == "supervisor" {
			hasSupervisor = true
		}
		if s.State != "on" {
			if s.State == "off" {
				st.UpdatesOff = append(st.UpdatesOff, s.EntityID)
			}
			continue
		}
		feat := 0
		if f, ok := s.Attributes["supported_features"].(float64); ok {
			feat = int(f)
		}
		title := str(s.Attributes, "title")
		if title == "" {
			title = str(s.Attributes, "friendly_name")
		}
		inProgress, percent := installing(s.Attributes)
		st.Updates = append(st.Updates, Update{
			EntityID:       s.EntityID,
			Title:          title,
			Installed:      str(s.Attributes, "installed_version"),
			Latest:         str(s.Attributes, "latest_version"),
			ReleaseURL:     str(s.Attributes, "release_url"),
			Kind:           kind,
			InProgress:     inProgress,
			Percent:        percent,
			SupportsBackup: feat&featureBackup != 0,
			CanInstall:     feat&featureInstall != 0,
		})
	}
	sort.Slice(st.Updates, func(i, j int) bool {
		if kindOrder(st.Updates[i].Kind) != kindOrder(st.Updates[j].Kind) {
			return kindOrder(st.Updates[i].Kind) > kindOrder(st.Updates[j].Kind)
		}
		return st.Updates[i].Title < st.Updates[j].Title
	})
	c.deviceLinks(ctx, st.Updates)

	var stats *CoreStats
	switch {
	case hasOS:
		st.InstallType = "Home Assistant OS"
	case hasSupervisor:
		st.InstallType = "Supervised"
	default:
		st.InstallType = "Container"
	}
	if c.SupervisorURL != "" {
		var info struct {
			Data struct {
				HassOS     *string `json:"hassos"`
				Machine    string  `json:"machine"`
				Supervisor string  `json:"supervisor"`
			} `json:"data"`
		}
		if err := c.do(ctx, c.http, "GET", c.SupervisorURL+"/info", nil, &info); err == nil {
			if info.Data.HassOS != nil {
				st.InstallType = "Home Assistant OS"
				st.OSVersion = *info.Data.HassOS
			} else {
				st.InstallType = "Supervised"
			}
			st.Machine, st.SupervisorVersion = info.Data.Machine, info.Data.Supervisor
		}
		var host struct {
			Data struct {
				Hostname  string  `json:"hostname"`
				OS        string  `json:"operating_system"`
				DiskTotal float64 `json:"disk_total"`
				DiskUsed  float64 `json:"disk_used"`
			} `json:"data"`
		}
		if err := c.do(ctx, c.http, "GET", c.SupervisorURL+"/host/info", nil, &host); err == nil {
			st.Host = &HostInfo{Hostname: host.Data.Hostname, OS: host.Data.OS, DiskTotal: host.Data.DiskTotal, DiskUsed: host.Data.DiskUsed}
		}
		st.LocalURL = c.localURL(ctx)
		stats = c.coreStats(ctx)
	}

	if err := c.wsDetails(ctx, st, states); err != nil {
		st.Warnings = append(st.Warnings, "Repairs and backups unavailable: "+err.Error())
	}
	if stats != nil {
		if st.Health == nil {
			st.Health = &Health{}
		}
		st.Health.Stats = stats
	}
	// It may have begun to stop while all this was read, which leaves out as
	// much as starting does, so the state is asked once more.
	if !st.NotRunning {
		cfg.State = ""
		if err := c.do(ctx, c.http, "GET", c.BaseURL+"/api/config", nil, &cfg); err != nil {
			return nil, err
		}
		st.NotRunning = notRunning(cfg.State)
	}
	return st, nil
}

// notRunning tells whether the state /api/config reports is one in which not
// everything is loaded. Without a state it counts as running.
func notRunning(state string) bool { return state != "" && state != "RUNNING" }

func classify(s stateObj) string {
	switch s.EntityID {
	case "update.home_assistant_core_update":
		return "core"
	case "update.home_assistant_operating_system_update":
		return "os"
	case "update.home_assistant_supervisor_update":
		return "supervisor"
	}
	if strings.HasPrefix(str(s.Attributes, "entity_picture"), "/api/hassio/addons/") {
		return "app"
	}
	return "other"
}

// kindOrder: higher sorts first in the list and installs last.
func kindOrder(k string) int {
	switch k {
	case "os":
		return 4
	case "core":
		return 3
	case "supervisor":
		return 2
	case "app":
		return 1
	}
	return 0
}

type wsConn struct {
	c      *websocket.Conn
	id     int
	client *Client
}

func (w *wsConn) call(msg map[string]any, out any) error {
	w.id++
	msg["id"] = w.id
	if err := w.c.WriteJSON(msg); err != nil {
		return w.client.hide(err)
	}
	for {
		var resp struct {
			ID      int             `json:"id"`
			Type    string          `json:"type"`
			Success bool            `json:"success"`
			Result  json.RawMessage `json:"result"`
			Error   *struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		_, r, err := w.c.NextReader()
		if err != nil {
			return w.client.hide(err)
		}
		if err := json.NewDecoder(jsonlimit.Reader(r, maxValues)).Decode(&resp); err != nil {
			return w.client.hide(err)
		}
		if resp.ID != w.id || resp.Type != "result" {
			continue
		}
		if !resp.Success {
			if resp.Error != nil {
				return w.client.refused(resp.Error.Code, resp.Error.Message)
			}
			return errors.New("command failed")
		}
		if out == nil {
			return nil
		}
		return w.client.hide(json.Unmarshal(resp.Result, out))
	}
}

func (c *Client) dialWS(ctx context.Context) (*wsConn, error) {
	conn, _, err := c.webSocketDialer().DialContext(ctx, c.WSURL, nil)
	if err != nil {
		return nil, c.hide(err)
	}
	conn.SetReadLimit(maxResponse)
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetReadDeadline(dl)
	} else {
		_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	}
	var hello struct {
		Type string `json:"type"`
	}
	if err := conn.ReadJSON(&hello); err != nil || hello.Type != "auth_required" {
		conn.Close()
		return nil, errors.New("unexpected websocket greeting")
	}
	if err := conn.WriteJSON(map[string]string{"type": "auth", "access_token": c.Token}); err != nil {
		conn.Close()
		return nil, c.hide(err)
	}
	if err := conn.ReadJSON(&hello); err != nil || hello.Type != "auth_ok" {
		conn.Close()
		return nil, errors.New("websocket authentication failed")
	}
	return &wsConn{c: conn, client: c}, nil
}

func (c *Client) wsDetails(ctx context.Context, st *Status, states []stateObj) error {
	ws, err := c.dialWS(ctx)
	if err != nil {
		return err
	}
	defer ws.c.Close()

	if name, admin, err := currentUser(ws); err == nil {
		st.User, st.NotAdmin = name, !admin
	}
	readMarketplace(ws, st)

	var issues struct {
		Issues []struct {
			Domain         string            `json:"domain"`
			IssueID        string            `json:"issue_id"`
			TranslationKey string            `json:"translation_key"`
			Placeholders   map[string]string `json:"translation_placeholders"`
			Severity       string            `json:"severity"`
			Ignored        bool              `json:"ignored"`
			LearnMoreURL   string            `json:"learn_more_url"`
			IssueDomain    string            `json:"issue_domain"`
			Fixable        bool              `json:"is_fixable"`
		} `json:"issues"`
	}
	if err := ws.call(map[string]any{"type": "repairs/list_issues"}, &issues); err != nil {
		return err
	}
	domains := map[string]bool{}
	for _, is := range issues.Issues {
		if !is.Ignored {
			domains[is.Domain] = true
		}
	}
	titles := map[string]string{}
	if len(domains) > 0 {
		list := make([]string, 0, len(domains))
		for d := range domains {
			list = append(list, d)
		}
		var tr struct {
			Resources map[string]string `json:"resources"`
		}
		if err := ws.call(map[string]any{
			"type": "frontend/get_translations", "language": "en",
			"category": "issues", "integration": list,
		}, &tr); err == nil {
			titles = tr.Resources
		}
	}
	for _, is := range issues.Issues {
		if is.Ignored {
			continue
		}
		key := is.TranslationKey
		if key == "" {
			key = is.IssueID
		}
		prefix := "component." + is.Domain + ".issues." + key
		title := titles[prefix+".title"]
		desc := issueDescription(titles, prefix)
		if title == "" {
			title = strings.ReplaceAll(key, "_", " ")
			if title != "" {
				title = strings.ToUpper(title[:1]) + title[1:]
			}
		}
		for k, v := range is.Placeholders {
			title = strings.ReplaceAll(title, "{"+k+"}", v)
			desc = strings.ReplaceAll(desc, "{"+k+"}", v)
		}
		logDomain := is.Domain
		if is.IssueDomain != "" {
			logDomain = is.IssueDomain
		}
		st.Issues = append(st.Issues, Issue{
			Domain: logDomain, IssueID: is.IssueID, Title: title,
			Severity: is.Severity, LearnMoreURL: is.LearnMoreURL,
			Description: clip(desc, 2000), Fixable: is.Fixable,
		})
	}

	var entries []struct {
		EntryID    string  `json:"entry_id"`
		Domain     string  `json:"domain"`
		Title      string  `json:"title"`
		State      string  `json:"state"`
		Reason     *string `json:"reason"`
		DisabledBy *string `json:"disabled_by"`
	}
	if err := ws.call(map[string]any{"type": "config_entries/get"}, &entries); err == nil {
		st.FailedEntries = []FailedEntry{}
		for _, e := range entries {
			if e.DisabledBy != nil || !failedStates[e.State] {
				continue
			}
			fe := FailedEntry{EntryID: e.EntryID, Domain: e.Domain, Title: e.Title, State: e.State}
			if e.Reason != nil {
				fe.Reason = *e.Reason
			}
			st.FailedEntries = append(st.FailedEntries, fe)
		}
		sort.Slice(st.FailedEntries, func(i, j int) bool { return st.FailedEntries[i].Title < st.FailedEntries[j].Title })
	}

	var raw []logRecord
	if err := ws.call(map[string]any{"type": "system_log/list"}, &raw); err == nil {
		st.LogsRead = true
		st.Log = summarizeLogs(raw)
		if len(st.Issues) > 0 || len(st.FailedEntries) > 0 {
			for i := range st.Issues {
				st.Issues[i].Logs = matchLogs(raw, st.Issues[i].Domain, "")
			}
			for i := range st.FailedEntries {
				st.FailedEntries[i].Logs = matchLogs(raw, st.FailedEntries[i].Domain, st.FailedEntries[i].Title)
			}
		}
	}

	var cloud struct {
		LoggedIn     bool   `json:"logged_in"`
		RemoteDomain string `json:"remote_domain"`
		Prefs        struct {
			RemoteEnabled bool `json:"remote_enabled"`
		} `json:"prefs"`
	}
	if err := ws.call(map[string]any{"type": "cloud/status"}, &cloud); err == nil &&
		cloud.LoggedIn && cloud.Prefs.RemoteEnabled && hostPattern.MatchString(cloud.RemoteDomain) {
		st.RemoteURL = "https://" + cloud.RemoteDomain
	}

	if bi, err := readBackupInfo(ws); err == nil {
		list := bi.entries()
		st.Backup.Available = true
		st.Backup.Count = len(list)
		if len(list) > 0 {
			d := list[0].Date
			st.Backup.LastBackup = &d
		}
		if len(list) > 20 {
			list = list[:20]
		}
		st.Backup.Backups = list
		st.Backup.Busy = bi.State != "" && bi.State != "idle"
		st.Backup.LastFailed = bi.lastFailure()
	}

	if h, err := deviceHealth(ws, states); err == nil {
		st.Health = h
	}
	return nil
}

// What Restart can do.
const (
	RestartCore     = "core"      // restart Home Assistant
	RestartSafeMode = "safe_mode" // restart without custom integrations
	RestartHost     = "host"      // reboot the machine (HA OS and Supervised)
)

// ValidRestart tells whether kind is one of the Restart kinds.
func ValidRestart(kind string) bool {
	return kind == RestartCore || kind == RestartSafeMode || kind == RestartHost
}

// Restart restarts Home Assistant or reboots the machine. Home Assistant
// checks its configuration before a restart and refuses when it is not
// valid; before a reboot HassFleet asks for that check itself. When Home
// Assistant goes down while answering, the restart is under way. When the
// request could not be sent at all, that is an error.
func (c *Client) Restart(ctx context.Context, kind string) error {
	var path string
	body := map[string]any{}
	switch kind {
	case RestartCore:
		path = "/api/services/homeassistant/restart"
	case RestartSafeMode:
		path, body["safe_mode"] = "/api/services/homeassistant/restart", true
	case RestartHost:
		var res struct {
			Result string  `json:"result"`
			Errors *string `json:"errors"`
		}
		if err := c.do(ctx, c.http, "POST", c.BaseURL+"/api/config/core/check_config", nil, &res); err != nil {
			return fmt.Errorf("check the configuration: %v", err)
		}
		if res.Result != "valid" {
			msg := "no details"
			if res.Errors != nil {
				msg = clip(*res.Errors, 1000)
			}
			return fmt.Errorf("the configuration is not valid, so the machine was not rebooted: %s", msg)
		}
		path = "/api/services/hassio/host_reboot"
	default:
		return errors.New("unknown kind of restart")
	}
	var sent atomic.Bool
	trace := &httptrace.ClientTrace{WroteRequest: func(i httptrace.WroteRequestInfo) {
		if i.Err == nil {
			sent.Store(true)
		}
	}}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), "POST", c.BaseURL+path, jsonBody(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		if sent.Load() {
			return nil // the connection dropped: Home Assistant is going down
		}
		return fmt.Errorf("the restart could not be sent to Home Assistant: %w", c.hide(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode < 300 || resp.StatusCode == http.StatusBadGateway || resp.StatusCode == http.StatusServiceUnavailable {
		return nil
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	var msg struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &msg) != nil || msg.Message == "" {
		msg.Message = strings.TrimSpace(string(raw))
	}
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return errors.New("Home Assistant only lets an administrator restart it")
	}
	// Home Assistant's own reason for not restarting is passed on: people
	// need it, and it starts the same every time.
	if !strings.HasPrefix(msg.Message, "The system cannot restart") {
		if msg.Message = c.said("POST", c.BaseURL+path, resp.StatusCode, msg.Message); msg.Message == "" {
			return fmt.Errorf("Home Assistant refused (%d)", resp.StatusCode)
		}
	}
	return fmt.Errorf("Home Assistant refused: %s", clip(msg.Message, 1000))
}

// Skip hides the current version of the given updates until a newer one
// comes out, like "Skip" in Home Assistant.
func (c *Client) Skip(ctx context.Context, entityIDs []string) error {
	if len(entityIDs) == 0 {
		return errors.New("nothing to skip")
	}
	for _, id := range entityIDs {
		if !strings.HasPrefix(id, "update.") || !entityPattern.MatchString(id) {
			return fmt.Errorf("unknown update %q", id)
		}
	}
	return c.do(ctx, c.http, "POST", c.BaseURL+"/api/services/update/skip", map[string]any{"entity_id": entityIDs}, nil)
}

var (
	entityPattern = regexp.MustCompile(`^[a-z0-9_]+\.[a-z0-9_]+$`)
	hostPattern   = regexp.MustCompile(`^[a-zA-Z0-9.-]{1,253}$`)
)

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return strings.TrimSpace(s[:n]) + "…"
}

// issueDescription is the text Home Assistant shows for a repair: its
// description, or for a repair with a fix flow, the flow's first step.
func issueDescription(tr map[string]string, prefix string) string {
	if d := tr[prefix+".description"]; d != "" {
		return d
	}
	keys := make([]string, 0, 4)
	for k := range tr {
		if strings.HasPrefix(k, prefix+".fix_flow.step.") && strings.HasSuffix(k, ".description") {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		if strings.Contains(k, ".step.init.") || strings.Contains(k, ".step.confirm.") {
			return tr[k]
		}
	}
	if len(keys) > 0 {
		return tr[keys[0]]
	}
	return ""
}

// logRecord is an entry of the websocket command system_log/list.
type logRecord struct {
	Name      string   `json:"name"`
	Message   []string `json:"message"`
	Level     string   `json:"level"`
	Source    []any    `json:"source"`
	Timestamp float64  `json:"timestamp"`
	Exception string   `json:"exception"`
	Count     int      `json:"count"`
}

// matchLogs picks the log entries that belong to an integration: from its
// own loggers or files, or Home Assistant's setup messages that name it.
func matchLogs(raw []logRecord, domain, title string) []LogEntry {
	if domain == "" {
		return nil
	}
	own := []string{"homeassistant.components." + domain, "custom_components." + domain}
	files := []string{"components/" + domain + "/", "custom_components/" + domain + "/"}
	var out []LogEntry
	for _, r := range raw {
		msg := strings.Join(r.Message, "\n")
		src := ""
		if len(r.Source) >= 1 {
			if f, ok := r.Source[0].(string); ok {
				src = f
				if len(r.Source) >= 2 {
					if n, ok := r.Source[1].(float64); ok {
						src = fmt.Sprintf("%s:%d", f, int(n))
					}
				}
			}
		}
		match := false
		for _, p := range own {
			if r.Name == p || strings.HasPrefix(r.Name, p+".") {
				match = true
			}
		}
		for _, f := range files {
			if strings.Contains(src, f) {
				match = true
			}
		}
		if !match && (r.Name == "homeassistant.config_entries" || r.Name == "homeassistant.setup" || r.Name == "homeassistant.loader") {
			match = strings.Contains(msg, "'"+domain+"'") || strings.Contains(msg, " for "+domain) ||
				strings.Contains(msg, "integration "+domain) || (title != "" && strings.Contains(msg, title))
		}
		if !match {
			continue
		}
		e := logEntry(r, 2000, 3000)
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	if len(out) > 5 {
		out = out[:5]
	}
	return out
}

// deviceLinks fills in the device page of updates Home Assistant cannot
// install, with one template call.
func (c *Client) deviceLinks(ctx context.Context, ups []Update) {
	var ids []string
	for _, u := range ups {
		if !u.CanInstall && entityPattern.MatchString(u.EntityID) {
			ids = append(ids, u.EntityID)
		}
	}
	if len(ids) == 0 {
		return
	}
	const tpl = `{% for e in ids %}{% set d = device_id(e) %}{{ e }}|{{ (device_attr(d, 'configuration_url') or '') | string | replace('|', '') | replace('\n', '') }}|{{ (device_attr(d, 'name_by_user') or device_attr(d, 'name') or '') | replace('|', '') | replace('\n', ' ') }}
{% endfor %}`
	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/api/template", jsonBody(map[string]any{"template": tpl, "variables": map[string]any{"ids": ids}}))
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	links := map[string][2]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), "|", 3)
		if len(parts) != 3 {
			continue
		}
		u := strings.TrimSpace(parts[1])
		if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
			u = ""
		}
		links[parts[0]] = [2]string{clip(parts[2], 100), u}
	}
	for i := range ups {
		if l, ok := links[ups[i].EntityID]; ok {
			ups[i].DeviceName, ups[i].DeviceURL = l[0], l[1]
		}
	}
}

func jsonBody(v any) io.Reader {
	raw, _ := json.Marshal(v)
	return bytes.NewReader(raw)
}

// CoreURL is where Home Assistant's own web interface is, as seen from here.
// Inside an app the Supervisor's address passes on only the API.
func (c *Client) CoreURL(ctx context.Context) (*url.URL, error) {
	if c.SupervisorURL == "" {
		u, err := url.Parse(c.BaseURL)
		if err != nil {
			return nil, err
		}
		return &url.URL{Scheme: u.Scheme, Host: u.Host}, nil
	}
	var core struct {
		Data struct {
			Port int  `json:"port"`
			SSL  bool `json:"ssl"`
		} `json:"data"`
	}
	if err := c.do(ctx, c.http, "GET", c.SupervisorURL+"/core/info", nil, &core); err != nil {
		return nil, fmt.Errorf("the Supervisor did not say where Home Assistant is: %w", err)
	}
	u := &url.URL{Scheme: "http", Host: "homeassistant:8123"}
	if p := core.Data.Port; p > 0 && p < 65536 {
		u.Host = fmt.Sprintf("homeassistant:%d", p)
	}
	if core.Data.SSL {
		u.Scheme = "https"
	}
	return u, nil
}

// localURL is the address of Home Assistant on the local network: the
// primary interface's IPv4 address and Core's port, from the Supervisor.
func (c *Client) localURL(ctx context.Context) string {
	var core struct {
		Data struct {
			Port int  `json:"port"`
			SSL  bool `json:"ssl"`
		} `json:"data"`
	}
	var nw struct {
		Data struct {
			Interfaces []struct {
				Primary bool `json:"primary"`
				IPv4    *struct {
					Address []string `json:"address"`
				} `json:"ipv4"`
			} `json:"interfaces"`
		} `json:"data"`
	}
	if c.do(ctx, c.http, "GET", c.SupervisorURL+"/core/info", nil, &core) != nil ||
		c.do(ctx, c.http, "GET", c.SupervisorURL+"/network/info", nil, &nw) != nil {
		return ""
	}
	port := core.Data.Port
	if port <= 0 || port > 65535 {
		port = 8123
	}
	scheme := "http"
	if core.Data.SSL {
		scheme = "https"
	}
	for _, it := range nw.Data.Interfaces {
		if !it.Primary || it.IPv4 == nil {
			continue
		}
		for _, a := range it.IPv4.Address {
			ip := net.ParseIP(strings.SplitN(a, "/", 2)[0])
			if ip != nil && ip.To4() != nil {
				return fmt.Sprintf("%s://%s:%d", scheme, ip.String(), port)
			}
		}
	}
	return ""
}

// InstallFailure is an update that Home Assistant answered with an error.
type InstallFailure struct {
	EntityID string `json:"entity_id"`
	// Reason is what Home Assistant said, or "" when it gave none.
	Reason string `json:"reason,omitempty"`
	// NeedsAcceptance: it is an update of the Marketplace, whose warning the
	// user HassFleet acts as has not accepted.
	NeedsAcceptance bool `json:"needs_acceptance,omitempty"`
}

const (
	// Bytes of a reason. More than the manager shows: it looks for secrets
	// before it cuts, and one cut in half here would not be found.
	maxReason = 2500
	shortCall = 20 * time.Second // for what is asked after a failure
)

// reasonLine is s as one line of bounded length.
func reasonLine(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, s)
	return strings.ToValidUTF8(clip(s, maxReason), "")
}

// installFailed tells whether err of update/install means that Home Assistant
// did not install it, and what it said. A call that was dropped or timed out on
// the way says nothing: the installation may go on. That is how Core, the
// Supervisor and the OS restart, so of those only an error that Home Assistant
// put in words counts.
func installFailed(err error, restarts bool) (reason string, failed bool) {
	if errors.Is(err, errTokenRefused) {
		return "Only an administrator may install updates, and Home Assistant refused the user HassFleet acts as", true
	}
	var se *StatusError
	if !errors.As(err, &se) || se.Status != http.StatusBadRequest && se.Status != http.StatusInternalServerError {
		return "", false
	}
	reason = reasonLine(se.Message)
	return reason, reason != "" || !restarts
}

// Install installs the given updates one by one: apps and other updates
// first, then Supervisor, Core and finally the OS (which reboots). When
// backup is true, Home Assistant takes a backup before each update that
// supports it. Install blocks until all calls have returned; one that fails
// does not stop the others. report, when given, hears which update is being
// asked for ("" when none) and which one failed.
func (c *Client) Install(ctx context.Context, entityIDs []string, backup bool, report func(running string, failed *InstallFailure)) error {
	if report == nil {
		report = func(string, *InstallFailure) {}
	}
	for _, id := range entityIDs {
		if !strings.HasPrefix(id, "update.") {
			return fmt.Errorf("unknown update %q", id)
		}
	}
	var states []stateObj
	if err := c.do(ctx, c.http, "GET", c.BaseURL+"/api/states", nil, &states); err != nil {
		for _, id := range entityIDs {
			report("", &InstallFailure{EntityID: id, Reason: "Home Assistant could not be read, so nothing was installed"})
		}
		return err
	}
	byID := map[string]stateObj{}
	for _, s := range states {
		byID[s.EntityID] = s
	}
	type job struct {
		id     string
		kind   string
		backup bool
	}
	var jobs []job
	var errs []string
	for _, id := range entityIDs {
		s, ok := byID[id]
		if !ok {
			errs = append(errs, fmt.Sprintf("unknown update %q", id))
			report("", &InstallFailure{EntityID: id, Reason: "Home Assistant no longer has this update"})
			continue
		}
		feat := 0
		if f, ok := s.Attributes["supported_features"].(float64); ok {
			feat = int(f)
		}
		jobs = append(jobs, job{id: id, kind: classify(s), backup: backup && feat&featureBackup != 0})
	}
	// Installing the connector's own update restarts the connector, so it
	// goes after the other apps.
	order := func(j job) int {
		if strings.Contains(j.id, "hassfleet_connector") {
			return 15
		}
		return kindOrder(j.kind) * 10
	}
	sort.SliceStable(jobs, func(i, j int) bool { return order(jobs[i]) < order(jobs[j]) })
	for _, j := range jobs {
		body := map[string]any{"entity_id": j.id}
		if j.backup {
			body["backup"] = true
		}
		report(j.id, nil)
		err := c.do(ctx, c.install, "POST", c.BaseURL+"/api/services/update/install", body, nil)
		var failed *InstallFailure
		if err != nil {
			// Core and OS updates restart Home Assistant, which drops the call.
			restarts := j.kind == "core" || j.kind == "os" || j.kind == "supervisor"
			if reason, ok := installFailed(err, restarts); ok {
				failed = &InstallFailure{EntityID: j.id, Reason: reason, NeedsAcceptance: c.needsAcceptance(ctx, j.id)}
			}
			if !restarts || failed != nil {
				why := err.Error()
				if failed != nil && failed.Reason != "" && !c.direct {
					why = failed.Reason
				}
				errs = append(errs, j.id+": "+why)
			}
		}
		report("", failed)
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}
