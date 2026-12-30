package manager

// The security log. The Activity page keeps a number of lines, so whoever does
// enough can push older ones off it, their own too. Security matters are also
// appended to a log in the data folder that HassFleet never edits: it starts a
// new file when one is full and keeps many of those. How fast a person can
// cause such lines is limited, so that filling it takes months, not minutes.

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	fileSecurityLog = "security.log" // one event as JSON per line
	securityLogKeep = 20             // full files that are kept
)

// securityLogMax is the size at which a new file is started; a variable so
// tests can fill one.
var securityLogMax int64 = 8 << 20

// forSecurityLog: what people did to accounts, rights and settings, the
// sign-in problems of accounts, and warnings about connection keys. Not what
// strangers cause, which they could fill it with.
func (e Event) forSecurityLog() bool {
	return !e.Unauth && (e.Kind == kindSecurity || e.Text == textOpened)
}

// writeSecurityLog appends the events that belong in it. Call with m.eventsMu
// held.
func (m *Manager) writeSecurityLog(events ...Event) {
	var lines []byte
	for _, e := range events {
		if e.forSecurityLog() {
			raw, _ := json.Marshal(e)
			lines = append(append(lines, raw...), '\n')
		}
	}
	if len(lines) == 0 {
		return
	}
	path := filepath.Join(m.cfg.DataDir, fileSecurityLog)
	if fi, err := os.Stat(path); err == nil && fi.Size() >= securityLogMax {
		full := filepath.Join(m.cfg.DataDir, "security-"+time.Now().UTC().Format("20060102-150405.000000000")+".log")
		if err := os.Rename(path, full); err != nil {
			log.Printf("security log: no new file started: %v", err)
		}
		old := m.fullSecurityLogs()
		for _, f := range old[:max(0, len(old)-securityLogKeep)] {
			if err := os.Remove(f); err != nil {
				log.Printf("security log: old file not removed: %v", err)
			}
		}
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err == nil {
		_, err = f.Write(lines)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		log.Printf("security log not written: %v", err)
	}
}

// fullSecurityLogs are the files that are full, oldest first.
func (m *Manager) fullSecurityLogs() []string {
	list, _ := filepath.Glob(filepath.Join(m.cfg.DataDir, "security-*.log"))
	slices.Sort(list)
	return list
}

// startSecurityLog puts what the Activity log of an older version still has
// into a new security log.
func (m *Manager) startSecurityLog() {
	if _, err := os.Stat(filepath.Join(m.cfg.DataDir, fileSecurityLog)); !os.IsNotExist(err) || len(m.fullSecurityLogs()) > 0 {
		return
	}
	m.eventsMu.Lock()
	defer m.eventsMu.Unlock()
	m.writeSecurityLog(m.events...)
}

// csvText keeps a spreadsheet from reading a name as a formula.
func csvText(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// apiSecurityLog sends the whole security log, oldest first, as CSV.
func (m *Manager) apiSecurityLog(w http.ResponseWriter, r *http.Request) {
	// It can be long, and the connection slow.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(10 * time.Minute))
	m.eventsMu.Lock()
	// Opened while no new file can be started; read after.
	var files []*os.File
	for _, name := range append(m.fullSecurityLogs(), filepath.Join(m.cfg.DataDir, fileSecurityLog)) {
		if f, err := os.Open(name); err == nil {
			files = append(files, f)
		}
	}
	m.eventsMu.Unlock()
	defer func() {
		for _, f := range files {
			f.Close()
		}
	}()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="security-log_`+time.Now().Format("2006-01-02")+`.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	out := csv.NewWriter(w)
	defer out.Flush()
	_ = out.Write([]string{"time (UTC)", "level", "person", "address", "home", "what", "customer"})
	brand := m.theBrand()
	// Homes of different customers may have the same name.
	customers := map[string]string{}
	m.store.View(func(d *Data) {
		for _, g := range d.Groups {
			customers[g.ID] = g.Name
		}
	})
	for _, f := range files {
		lines := bufio.NewReader(f)
		for {
			line, err := lines.ReadBytes('\n')
			var e Event
			if json.Unmarshal(line, &e) == nil {
				_ = out.Write([]string{e.At.UTC().Format(time.DateTime), e.Level, csvText(e.User), e.IP, csvText(e.Instance), csvText(brand.line(redact(e.Text))), csvText(customers[e.Customer])})
			}
			if err != nil {
				if err != io.EOF {
					log.Printf("security log not read: %v", err)
				}
				break
			}
		}
	}
}

// ---- how fast a person may change things --------------------------------------

// changeRoutes are those whose lines go into the security log. Each person has
// a number of them at once, then one in a while.
var changeRoutes = map[string]bool{
	"PATCH /api/users/{id}": true, "DELETE /api/users/{id}": true, "POST /api/users/{id}/reset": true,
	"PUT /api/users/{id}/disabled": true, "POST /api/users/{id}/logout": true,
	"POST /api/invites": true, "DELETE /api/invites/{id}": true,
	"POST /api/groups": true, "PATCH /api/groups/{id}": true, "DELETE /api/groups/{id}": true, "GET /api/groups/{id}/export": true,
	"PUT /api/settings": true, "PUT /api/settings/open": true, "PUT /api/settings/sso": true, "PUT /api/settings/https": true,
	"PUT /api/settings/brand": true, "DELETE /api/settings/brand": true,
	"PUT /api/notify": true, "PUT /api/notify/weekly": true, "POST /api/setup/address": true, "POST /api/self-backup": true,
	"POST /api/instances/{id}/key": true, "POST /api/instances/{id}/revoke": true,
	"PUT /api/instances/{id}/copy-backups": true, "GET /api/instances/{id}/copies/{backup}": true,
	"PUT /api/instances/{id}/open": true, "POST /api/instances/{id}/open": true, "DELETE /api/instances/{id}/open": true,
	"POST /api/password": true, "POST /api/security/recovery": true, "POST /api/security/logout-all": true,
	"POST /api/passkeys/finish": true, "DELETE /api/passkeys/{id}": true,
	"POST /api/sso/link": true, "DELETE /api/sso/link": true,
	"POST /api/marketplace/accept": true,
}

var (
	changeBurst = 100
	changeEvery = 10 * time.Second
)

const errTooManyChanges = "that is a lot of changes in a short time; wait a minute and try again"

// takeChange takes one of a person's changes; false when none is left.
func (m *Manager) takeChange(userID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	b := m.changes[userID]
	if b == nil {
		b = &eventBudget{left: float64(changeBurst), at: now}
		m.changes[userID] = b
	}
	b.left = min(float64(changeBurst), b.left+float64(max(0, now.Sub(b.at)))/float64(changeEvery))
	b.at = now
	if b.left < 1 {
		return false
	}
	b.left--
	return true
}
