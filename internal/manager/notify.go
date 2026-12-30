package manager

// Notifications: events of chosen kinds are bundled for a short moment and
// sent through Home Assistant's notify service on a chosen instance, and/or
// by e-mail. A customer's alert addresses get the offline and backup alerts of
// that customer's homes by e-mail, and nothing else.

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// Kinds of events that can be sent as a notification.
const (
	kindOffline     = "offline"       // offline for a while, and back
	kindIntegration = "integration"   // integration failed to set up, and works again
	kindUpdates     = "updates"       // new updates available
	kindUpdateDone  = "update_result" // an update finished or did not work
	kindBackup      = "backup"        // last backup became too old, or a backup failed
	kindSecurity    = "security"      // sign-in and account changes
	kindHealth      = "health"        // disk almost full, batteries low
)

var notifyKinds = []string{kindOffline, kindIntegration, kindUpdates, kindUpdateDone, kindBackup, kindHealth, kindSecurity}

// NotifySettings is stored in hassfleet.json.
type NotifySettings struct {
	Kinds          map[string]bool `json:"kinds"`
	OfflineMinutes int             `json:"offline_minutes"`

	HAEnabled  bool   `json:"ha_enabled"`
	HAInstance string `json:"ha_instance,omitempty"`
	HAService  string `json:"ha_service,omitempty"`

	MailEnabled  bool     `json:"mail_enabled"`
	MailHost     string   `json:"mail_host,omitempty"`
	MailPort     int      `json:"mail_port,omitempty"`
	MailSecurity string   `json:"mail_security,omitempty"` // starttls, tls, none
	MailUser     string   `json:"mail_user,omitempty"`
	MailPassword string   `json:"mail_password,omitempty"` // sealed
	MailFrom     string   `json:"mail_from,omitempty"`
	MailTo       []string `json:"mail_to,omitempty"`

	Weekly *WeeklySettings `json:"weekly,omitempty"` // see weekly.go
}

func defaultNotify() *NotifySettings {
	return &NotifySettings{
		Kinds:          map[string]bool{kindOffline: true, kindIntegration: true, kindUpdateDone: true, kindBackup: true, kindHealth: true, kindSecurity: true},
		OfflineMinutes: 5, MailPort: 587, MailSecurity: "starttls",
	}
}

func (d *Data) notify() *NotifySettings {
	if d.Notify == nil {
		d.Notify = defaultNotify()
	}
	return d.Notify
}

// What one bundle holds, so that whoever causes many events cannot grow it
// without end or crowd out what others have to say.
const (
	maxAlertsPerSource = 20   // of one instance or person
	maxAlerts          = 300  // to the owner
	maxTheirAlerts     = 2000 // to all customers together
	maxAlertLine       = 600  // bytes of a line of a bundle
)

// notifier bundles events and sends them.
type notifier struct {
	mu      sync.Mutex
	pending []Event
	theirs  []Event // for the alert addresses of customers
	// What did not fit: of the owner's, and per instance of the customers'.
	more       int
	theirsMore map[string]int
	timer      *time.Timer
	lastErr    map[string]string // channel -> last error, for the settings page
	lastSent   map[string]time.Time
}

var bundleDelay = 20 * time.Second // a var so tests can shorten it

// queue is called for every event. Events without a kind are not sent. Which
// kinds go out on the owner's channels is chosen; what a customer's alert
// addresses get is fixed, and needs the e-mail channel.
func (m *Manager) queueNotify(e Event) {
	if e.Kind == "" {
		return
	}
	on, theirs := false, false
	m.store.View(func(d *Data) {
		n := d.Notify
		if n == nil {
			n = defaultNotify()
		}
		on = d.ownerWants(n, e.Customer, e.Kind) && (n.HAEnabled || n.MailEnabled)
		g := d.group(e.Customer)
		theirs = n.MailEnabled && e.InstID != "" && g != nil && g.alerts(e.Kind) && len(g.AlertEmails) > 0
	})
	if !on && !theirs {
		return
	}
	nt := &m.notifier
	nt.mu.Lock()
	defer nt.mu.Unlock()
	if on {
		if alertFits(nt.pending, e, maxAlerts) {
			nt.pending = append(nt.pending, e)
		} else {
			nt.more++
		}
	}
	if theirs {
		if alertFits(nt.theirs, e, maxTheirAlerts) {
			nt.theirs = append(nt.theirs, e)
		} else {
			if nt.theirsMore == nil {
				nt.theirsMore = map[string]int{}
			}
			nt.theirsMore[e.InstID]++
		}
	}
	if nt.timer == nil {
		nt.timer = time.AfterFunc(bundleDelay, m.flushNotify)
	}
}

// alertFits tells whether a bundle of at most max events has room for e.
func alertFits(list []Event, e Event, max int) bool {
	source := func(e Event) string {
		switch {
		case e.InstID != "":
			return e.InstID
		case e.Unauth:
			return "strangers"
		}
		return "user " + e.UserID
	}
	n := 0
	for _, x := range list {
		if source(x) == source(e) {
			n++
		}
	}
	return n < maxAlertsPerSource && len(list) < max
}

func (m *Manager) flushNotify() {
	nt := &m.notifier
	nt.mu.Lock()
	list, theirs, more, theirsMore := nt.pending, nt.theirs, nt.more, nt.theirsMore
	nt.pending, nt.theirs, nt.more, nt.theirsMore, nt.timer = nil, nil, 0, nil, nil
	nt.mu.Unlock()
	if len(list) > 0 {
		m.addCustomers(list)
		title, body := composeNotify(m.theBrand(), list, more)
		m.sendNotify(title, body, "")
	}
	m.sendCustomerAlerts(theirs, theirsMore)
}

func customerFooter(b *brandState) string {
	return "Sent by " + b.name() + " for your " + itTeam + "."
}

// sendCustomerAlerts mails each customer what concerns their homes, one mail
// per customer.
func (m *Manager) sendCustomerAlerts(events []Event, left map[string]int) {
	if len(events) == 0 {
		return
	}
	var n NotifySettings
	lines, to := map[string][]Event{}, map[string][]string{}
	more := map[string]int{} // per customer, what did not fit
	var order []string
	m.store.View(func(d *Data) {
		n = *d.notify()
		for _, e := range events {
			g, in := d.group(e.Customer), d.instance(e.InstID)
			// The home may have been moved since: then it is nobody's news.
			if g == nil || in == nil || in.Group != g.ID || len(g.AlertEmails) == 0 || !g.alerts(e.Kind) {
				continue
			}
			var ok bool
			if e.Text, ok = customerText(e.Text); !ok {
				continue
			}
			if lines[g.ID] == nil {
				order, to[g.ID] = append(order, g.ID), slices.Clone(g.AlertEmails)
			}
			lines[g.ID] = append(lines[g.ID], e)
		}
		for id, n := range left {
			if in := d.instance(id); in != nil {
				more[in.Group] += n
			}
		}
	})
	if !n.MailEnabled {
		return
	}
	for _, id := range order {
		brand := m.theBrand()
		title, body := composeNotify(brand, lines[id], more[id])
		n.MailTo = to[id]
		if err := m.sendMail(n, message{title: title, body: body, footer: customerFooter(brand)}); err != nil {
			log.Printf("alerts for customer %s not sent: %v", id, err)
			m.notifier.mu.Lock()
			if m.notifier.lastErr == nil {
				m.notifier.lastErr, m.notifier.lastSent = map[string]string{}, map[string]time.Time{}
			}
			m.notifier.lastErr["mail"] = "alerts to a customer: " + err.Error()
			m.notifier.mu.Unlock()
		}
	}
}

// addCustomers puts the customer's name behind a home's name in list where
// another home has the same name.
func (m *Manager) addCustomers(list []Event) {
	m.store.View(func(d *Data) {
		shared := d.sharedNames()
		for i, e := range list {
			if c := d.customerName(e.Customer); c != "" && shared[strings.ToLower(e.Instance)] {
				list[i].Instance += " (" + c + ")"
			}
		}
	})
}

// composeNotify turns events into one title and message. more counts those
// that there was no room for.
func composeNotify(b *brandState, list []Event, more int) (string, string) {
	name := b.name()
	line := func(e Event) string {
		if e.Instance != "" {
			return e.Instance + ": " + b.line(e.Text)
		}
		return b.line(e.Text)
	}
	if len(list) == 1 && more == 0 {
		e := list[0]
		if e.Instance != "" {
			return name + " · " + e.Instance, b.line(e.Text)
		}
		return name, b.line(e.Text)
	}
	lines := make([]string, 0, len(list))
	for _, e := range list {
		lines = append(lines, "• "+cut(line(e), maxAlertLine))
	}
	if more > 0 {
		lines = append(lines, fmt.Sprintf("… and %d more; see Activity in %s", more, name))
	}
	return fmt.Sprintf("%s · %d alerts", name, len(list)+more), strings.Join(lines, "\n")
}

// message is what is sent. The mail gets mailText and mailHTML when set, and
// body otherwise; footer is the line under it when it is not for the owner.
// logo is the picture mailHTML shows as cid:brandlogo.
type message struct {
	title, body, mailText, mailHTML, footer string
	logo                                    []byte
}

func (m *Manager) sendNotify(title, body, only string) map[string]error {
	return m.sendMessage(message{title: title, body: body}, only)
}

// sendMessage sends to every enabled channel, or only to one ("ha", "mail").
func (m *Manager) sendMessage(msg message, only string) map[string]error {
	var n NotifySettings
	m.store.View(func(d *Data) { n = *d.notify() })
	out := map[string]error{}
	if n.HAEnabled && (only == "" || only == "ha") {
		out["ha"] = m.sendHA(n, msg.title, msg.body)
	}
	if n.MailEnabled && (only == "" || only == "mail") {
		out["mail"] = m.sendMail(n, msg)
	}
	nt := &m.notifier
	nt.mu.Lock()
	if nt.lastErr == nil {
		nt.lastErr, nt.lastSent = map[string]string{}, map[string]time.Time{}
	}
	for ch, err := range out {
		if err != nil {
			nt.lastErr[ch] = err.Error()
			log.Printf("notification via %s failed: %v", ch, err)
		} else {
			nt.lastErr[ch] = ""
			nt.lastSent[ch] = time.Now().UTC()
		}
	}
	nt.mu.Unlock()
	return out
}

func (m *Manager) sendHA(n NotifySettings, title, body string) error {
	if n.HAInstance == "" || n.HAService == "" {
		return errors.New("choose a home and a notify service")
	}
	if len(body) > 3900 {
		body = body[:3900] + "…"
	}
	in, _, ok := m.findInstance(n.HAInstance)
	if !ok {
		return errors.New("the home for notifications no longer exists")
	}
	// The team's notifications name all customers' homes: they never go to a
	// customer's.
	if in.Group != "" {
		return errCustomerTarget
	}
	if in.Mode == "direct" {
		c, err := m.directClient(in)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return c.Notify(ctx, n.HAService, title, body)
	}
	resp, err := m.call(in.ID, proto.Request{Op: proto.OpNotify, Service: n.HAService, Title: title, Message: body}, 40*time.Second)
	if resp != nil && !resp.OK {
		return connectorErr(resp.Error)
	}
	return err
}

func connectorErr(msg string) error {
	if msg == "operation not allowed" {
		return errors.New("update the HassFleet Connector on this home to 0.5.0 or later")
	}
	return errors.New(msg)
}

// errCustomerTarget: the home chosen for the team's notifications belongs to a
// customer.
var errCustomerTarget = errors.New("the home for the team's notifications belongs to a customer, so nothing is sent there. Choose a home without a customer under Settings › Notifications")

// haBlocked tells whether notifications through Home Assistant are on but go
// to a home of a customer, and so are not sent.
func (d *Data) haBlocked() bool {
	n := d.Notify
	if n == nil || !n.HAEnabled {
		return false
	}
	in := d.instance(n.HAInstance)
	return in != nil && in.Group != ""
}

// notifyServices lists notify services on an instance.
func (m *Manager) notifyServices(id string) ([]string, error) {
	in, _, ok := m.findInstance(id)
	if !ok {
		return nil, errors.New("unknown home")
	}
	if in.Mode == "direct" {
		c, err := m.directClient(in)
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		list, err := c.NotifyServices(ctx)
		if err != nil {
			return nil, err
		}
		return cleanServices(list), nil
	}
	resp, err := m.call(id, proto.Request{Op: proto.OpNotifyServices}, 40*time.Second)
	if resp != nil && !resp.OK {
		return nil, connectorErr(resp.Error)
	}
	if err != nil {
		return nil, err
	}
	return cleanServices(resp.Services), nil
}

// ---- e-mail -------------------------------------------------------------------

func (m *Manager) sendMail(n NotifySettings, msg message) error {
	if n.MailHost == "" || n.MailFrom == "" || len(n.MailTo) == 0 {
		return errors.New("fill in the mail server, sender and at least one recipient")
	}
	pass := ""
	if n.MailPassword != "" {
		var err error
		if pass, err = m.store.open(n.MailPassword); err != nil {
			return err
		}
	}
	text := msg.body
	if msg.mailText != "" {
		text = msg.mailText
	}
	footer := msg.footer
	if footer == "" {
		footer = "Sent by " + m.brandName() + ". Choose what is sent under Settings › Notifications."
	}
	return sendMail(n, pass, msg.title, text+"\n\n--\n"+footer+"\n", msg.mailHTML, msg.logo...)
}

func sendMail(n NotifySettings, pass, subject, body, html string, logo ...byte) error {
	from, err := mail.ParseAddress(n.MailFrom)
	if err != nil {
		return fmt.Errorf("sender address: %v", err)
	}
	var to []*mail.Address
	for _, t := range n.MailTo {
		a, err := mail.ParseAddress(t)
		if err != nil {
			return fmt.Errorf("recipient %q: %v", t, err)
		}
		to = append(to, a)
	}
	addr := net.JoinHostPort(n.MailHost, strconv.Itoa(n.MailPort))
	tcfg := &tls.Config{ServerName: n.MailHost, MinVersion: tls.VersionTLS12}
	var conn net.Conn
	d := &net.Dialer{Timeout: 20 * time.Second}
	if n.MailSecurity == "tls" {
		conn, err = tls.DialWithDialer(d, "tcp", addr, tcfg)
	} else {
		conn, err = d.Dial("tcp", addr)
	}
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(60 * time.Second))
	c, err := smtp.NewClient(conn, n.MailHost)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if n.MailSecurity == "starttls" {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("the mail server does not offer STARTTLS")
		}
		if err := c.StartTLS(tcfg); err != nil {
			return err
		}
	}
	if n.MailUser != "" {
		// net/smtp only sends the password over TLS or to localhost.
		if err := c.Auth(smtp.PlainAuth("", n.MailUser, pass, n.MailHost)); err != nil {
			return fmt.Errorf("sign-in at the mail server: %v", err)
		}
	}
	if err := c.Mail(from.Address); err != nil {
		return err
	}
	var toHdr []string
	for _, a := range to {
		if err := c.Rcpt(a.Address); err != nil {
			return fmt.Errorf("recipient %s: %v", a.Address, err)
		}
		toHdr = append(toHdr, a.String())
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	subject = strings.NewReplacer("\r", " ", "\n", " ").Replace(subject)
	msg := "From: " + from.String() + "\r\n" +
		"To: " + strings.Join(toHdr, ", ") + "\r\n" +
		"Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n" +
		"Date: " + time.Now().Format(time.RFC1123Z) + "\r\n" +
		"Message-ID: <" + randomToken(16) + "@" + from.Address[strings.LastIndexByte(from.Address, '@')+1:] + ">\r\n" +
		"MIME-Version: 1.0\r\n" + mailBody(body, html, logo)
	if _, err := w.Write([]byte(msg)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// mailBody returns the content headers and the content: plain text, or both
// plain text and HTML, the latter with the logo it shows.
func mailBody(text, html string, logo []byte) string {
	part := func(kind, s string) string {
		var b strings.Builder
		b.WriteString("Content-Type: " + kind + "; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
		w := quotedprintable.NewWriter(&b)
		_, _ = w.Write([]byte(strings.ReplaceAll(s, "\r\n", "\n")))
		_ = w.Close()
		return b.String()
	}
	if html == "" {
		return part("text/plain", text)
	}
	sep := "part-" + randomToken(18)
	rich := part("text/html", html)
	if len(logo) > 0 {
		rel := "rel-" + randomToken(18)
		enc := base64.StdEncoding.EncodeToString(logo)
		var pic strings.Builder
		for len(enc) > 76 {
			pic.WriteString(enc[:76] + "\r\n")
			enc = enc[76:]
		}
		pic.WriteString(enc)
		rich = "Content-Type: multipart/related; boundary=\"" + rel + "\"\r\n\r\n" +
			"--" + rel + "\r\n" + rich +
			"\r\n--" + rel + "\r\nContent-Type: image/png\r\nContent-Transfer-Encoding: base64\r\nContent-ID: <brandlogo>\r\n" +
			"Content-Disposition: inline; filename=\"logo.png\"\r\n\r\n" + pic.String() +
			"\r\n--" + rel + "--\r\n"
	}
	return "Content-Type: multipart/alternative; boundary=\"" + sep + "\"\r\n\r\n" +
		"--" + sep + "\r\n" + part("text/plain", text) +
		"\r\n--" + sep + "\r\n" + rich +
		"\r\n--" + sep + "--\r\n"
}

// ---- offline watch --------------------------------------------------------------

// watchOffline notices instances that stay offline for the configured
// minutes, and tells when they are back.
func (m *Manager) watchOffline() {
	for {
		time.Sleep(30 * time.Second)
		now := time.Now()
		m.checkOffline(now)
		m.sampleOnline(now)
		m.checkWeekly(now)
		m.sweepOpen(now)
	}
}

func (m *Manager) checkOffline(now time.Time) {
	type inst struct {
		id, name, mode string
		joined         time.Time // its customer, if it has one
		minutes        int
	}
	var list []inst
	m.store.View(func(d *Data) {
		for _, in := range d.Instances {
			if in.Enrolled || in.Mode == "direct" {
				i := inst{id: in.ID, name: in.Name, mode: in.Mode, minutes: d.offlineMinutesFor(in.Group)}
				if in.GroupSince != nil {
					i.joined = *in.GroupSince
				}
				list = append(list, i)
			}
		}
	})
	var events []Event
	m.mu.Lock()
	for _, in := range list {
		l := m.getLive(in.id)
		online := l.isOnline(in.mode)
		// What was seen before it joined its customer is not theirs to hear
		// of: the watch starts anew.
		if l.offlineSince.Before(in.joined) {
			l.offlineSince, l.offlineNotified = time.Time{}, false
		}
		switch {
		case !l.restartAt.IsZero():
			// Restarting: being away for a while is expected, and
			// waitRestart reports when it does not come back.
			l.offlineSince = time.Time{}
		case online:
			if l.offlineNotified {
				events = append(events, Event{Level: "info", Kind: kindOffline, Instance: in.name, InstID: in.id,
					Text: "Online again after " + roughDuration(now.Sub(l.offlineSince))})
			}
			l.offlineSince, l.offlineNotified = time.Time{}, false
		case l.offlineSince.IsZero():
			l.offlineSince = now
		case !l.offlineNotified && now.Sub(l.offlineSince) >= time.Duration(in.minutes)*time.Minute:
			l.offlineNotified = true
			events = append(events, Event{Level: "warning", Kind: kindOffline, Instance: in.name, InstID: in.id,
				Text: "Offline for " + roughDuration(now.Sub(l.offlineSince))})
		}
	}
	m.mu.Unlock()
	for _, e := range events {
		m.addEvent(e)
	}
}

func roughDuration(d time.Duration) string {
	switch {
	case d < 2*time.Minute:
		return "a minute"
	case d < time.Hour:
		return strconv.Itoa(int(d.Minutes())) + " minutes"
	case d < 2*time.Hour:
		return "an hour"
	case d < 48*time.Hour:
		return strconv.Itoa(int(d.Hours())) + " hours"
	}
	return strconv.Itoa(int(d.Hours()/24)) + " days"
}

// ---- API (admin) ----------------------------------------------------------------

type notifyView struct {
	Kinds          map[string]bool      `json:"kinds"`
	OfflineMinutes int                  `json:"offline_minutes"`
	HAEnabled      bool                 `json:"ha_enabled"`
	HAInstance     string               `json:"ha_instance"`
	HAService      string               `json:"ha_service"`
	HABlocked      bool                 `json:"ha_blocked,omitempty"` // that home belongs to a customer
	MailEnabled    bool                 `json:"mail_enabled"`
	MailHost       string               `json:"mail_host"`
	MailPort       int                  `json:"mail_port"`
	MailSecurity   string               `json:"mail_security"`
	MailUser       string               `json:"mail_user"`
	MailPassword   string               `json:"mail_password,omitempty"` // only in requests
	HasPassword    bool                 `json:"has_password"`
	MailFrom       string               `json:"mail_from"`
	MailTo         []string             `json:"mail_to"`
	LastError      map[string]string    `json:"last_error,omitempty"`
	LastSent       map[string]time.Time `json:"last_sent,omitempty"`
	Weekly         *weeklyView          `json:"weekly,omitempty"` // changed with PUT /api/notify/weekly
	// Only in requests: send without encryption to a server elsewhere.
	MailPlainOK bool `json:"mail_plain_ok,omitempty"`
	// Only in requests: to confirm a change of where notifications go.
	Password string `json:"password,omitempty"`
	Code     string `json:"code,omitempty"`
}

type weeklyView struct {
	WeeklySettings
	Next *time.Time `json:"next,omitempty"`
	Zone string     `json:"zone"`
}

func (m *Manager) apiGetNotify(w http.ResponseWriter, r *http.Request) {
	var v notifyView
	m.store.View(func(d *Data) {
		n := d.notify()
		v = notifyView{Kinds: map[string]bool{}, OfflineMinutes: n.OfflineMinutes, HAEnabled: n.HAEnabled, HAInstance: n.HAInstance, HAService: n.HAService,
			MailEnabled: n.MailEnabled, MailHost: n.MailHost, MailPort: n.MailPort, MailSecurity: n.MailSecurity, MailUser: n.MailUser,
			HasPassword: n.MailPassword != "", MailFrom: n.MailFrom, MailTo: append([]string{}, n.MailTo...)}
		v.HABlocked = d.haBlocked()
		for _, k := range notifyKinds {
			v.Kinds[k] = n.Kinds[k]
		}
		wk := n.Weekly
		if wk == nil {
			wk = defaultWeekly()
		}
		v.Weekly = &weeklyView{WeeklySettings: *wk, Zone: d.TimeZone}
	})
	if wk := v.Weekly; wk.On {
		slot := lastSlot(time.Now().In(m.zone()), wk.Day, wk.Hour).AddDate(0, 0, 7)
		wk.Next = &slot
	}
	nt := &m.notifier
	nt.mu.Lock()
	v.LastError, v.LastSent = map[string]string{}, map[string]time.Time{}
	for k, e := range nt.lastErr {
		v.LastError[k] = e
	}
	for k, t := range nt.lastSent {
		v.LastSent[k] = t
	}
	nt.mu.Unlock()
	writeJSON(w, http.StatusOK, v)
}

func (m *Manager) apiPutNotify(w http.ResponseWriter, r *http.Request) {
	var v notifyView
	if err := readJSON(r, &v); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if v.OfflineMinutes < 1 || v.OfflineMinutes > 1440 {
		writeErr(w, http.StatusBadRequest, "offline time must be between 1 and 1440 minutes")
		return
	}
	if v.HAService != "" && !ha.NotifyServicePattern.MatchString(v.HAService) {
		writeErr(w, http.StatusBadRequest, "choose a notify service from the list")
		return
	}
	if v.HAEnabled && (v.HAInstance == "" || v.HAService == "") {
		writeErr(w, http.StatusBadRequest, "choose a home and a notify service")
		return
	}
	switch v.MailSecurity {
	case "starttls", "tls", "none":
	default:
		writeErr(w, http.StatusBadRequest, "choose STARTTLS, TLS or none")
		return
	}
	v.MailHost = strings.TrimSpace(v.MailHost)
	var to []string
	for _, t := range v.MailTo {
		if t = strings.TrimSpace(t); t == "" {
			continue
		}
		if _, err := mail.ParseAddress(t); err != nil {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("recipient %q is not an e-mail address", t))
			return
		}
		to = append(to, t)
	}
	if v.MailFrom = strings.TrimSpace(v.MailFrom); v.MailFrom != "" {
		if _, err := mail.ParseAddress(v.MailFrom); err != nil {
			writeErr(w, http.StatusBadRequest, "the sender is not an e-mail address")
			return
		}
	}
	if v.MailEnabled && (v.MailHost == "" || v.MailFrom == "" || len(to) == 0) {
		writeErr(w, http.StatusBadRequest, "fill in the mail server, sender and at least one recipient")
		return
	}
	if v.MailPort < 1 || v.MailPort > 65535 {
		writeErr(w, http.StatusBadRequest, "the mail port must be between 1 and 65535")
		return
	}
	if v.MailSecurity == "none" && v.MailUser != "" && !isLoopbackHost(v.MailHost) {
		writeErr(w, http.StatusBadRequest, "a password is only sent over an encrypted connection; choose STARTTLS or TLS")
		return
	}
	ok, err := m.updateConfirmed(w, r, v.Password, v.Code, func(d *Data, may bool) error {
		if v.HAInstance != "" && d.instance(v.HAInstance) == nil {
			return errors.New("unknown home")
		}
		n := d.notify()
		// A choice saved before stays, so that the rest can still be saved;
		// nothing is sent through it, see sendHA.
		kept := n.HAEnabled && n.HAInstance == v.HAInstance && n.HAService == v.HAService
		if v.HAEnabled && !kept && d.instance(v.HAInstance).Group != "" {
			return errors.New("that home belongs to a customer. The team's notifications name other customers' homes, so choose a home without a customer")
		}
		// Without encryption to another machine only when asked for by name.
		// What was set up like that before keeps sending.
		if v.MailSecurity == "none" && v.MailHost != "" && !isLoopbackHost(v.MailHost) && !v.MailPlainOK &&
			!(n.MailSecurity == "none" && strings.EqualFold(n.MailHost, v.MailHost)) {
			return errors.New("without encryption, alerts with names and addresses of homes can be read on the way to that mail server. Choose STARTTLS or TLS, or tick Send without encryption")
		}
		// Where notifications go, and whether sign-in problems are among them.
		if !may && (n.HAEnabled != v.HAEnabled || n.HAInstance != v.HAInstance || n.HAService != v.HAService ||
			n.MailEnabled != v.MailEnabled || n.MailHost != v.MailHost || n.MailPort != v.MailPort || n.MailSecurity != v.MailSecurity ||
			n.MailUser != strings.TrimSpace(v.MailUser) || !slices.Equal(n.MailTo, to) || v.MailPassword != "" ||
			n.Kinds[kindSecurity] && !v.Kinds[kindSecurity]) {
			return errUnconfirmed
		}
		// The stored password goes to the server it was entered for only.
		if v.MailPassword == "" && n.MailPassword != "" && !strings.EqualFold(n.MailHost, v.MailHost) {
			if strings.TrimSpace(v.MailUser) != "" {
				return errors.New("enter the mail password again: the saved one is only used for the mail server it was entered for")
			}
			v.MailPassword = "-" // no sign-in there, so no password to keep
		}
		n.Kinds = map[string]bool{}
		for _, k := range notifyKinds {
			n.Kinds[k] = v.Kinds[k]
		}
		n.OfflineMinutes = v.OfflineMinutes
		n.HAEnabled, n.HAInstance, n.HAService = v.HAEnabled, v.HAInstance, v.HAService
		n.MailEnabled, n.MailHost, n.MailPort, n.MailSecurity, n.MailUser = v.MailEnabled, v.MailHost, v.MailPort, v.MailSecurity, strings.TrimSpace(v.MailUser)
		n.MailFrom, n.MailTo = v.MailFrom, to
		// An empty password keeps the stored one; "-" removes it.
		switch v.MailPassword {
		case "":
		case "-":
			n.MailPassword = ""
		default:
			n.MailPassword = m.store.seal(v.MailPassword)
		}
		return nil
	})
	if !ok {
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	m.audit(r, "info", nil, "Notification settings changed")
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func isLoopbackHost(h string) bool {
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func (m *Manager) apiTestNotify(w http.ResponseWriter, r *http.Request) {
	var req struct{ Channel string }
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Channel != "ha" && req.Channel != "mail" {
		writeErr(w, http.StatusBadRequest, "unknown channel")
		return
	}
	name := m.brandName()
	res := m.sendNotify(name+" · Test", "This is a test from "+name+", sent by "+currentUser(r).Name+". Notifications work.", req.Channel)
	err, tried := res[req.Channel]
	if !tried {
		writeErr(w, http.StatusBadRequest, "switch this channel on and save first")
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Manager) apiNotifyServices(w http.ResponseWriter, r *http.Request) {
	list, err := m.notifyServices(r.URL.Query().Get("instance"))
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// ---- status changes ---------------------------------------------------------------

// newUpdates names updates in cur that were not offered in old. The first
// status of an instance only sets the baseline.
func newUpdates(old, cur *ha.Status) []string {
	if old == nil || cur == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, u := range old.Updates {
		seen[u.EntityID+"@"+u.Latest] = true
	}
	var out []string
	for _, u := range cur.Updates {
		if u.Latest != "" && u.Latest != u.Installed && !seen[u.EntityID+"@"+u.Latest] {
			out = append(out, u.Title+" "+u.Latest)
		}
	}
	return out
}

// backupChange tells whether the last backup was too old when the status
// before was read, at oldAt, and whether it is now. When no new backup is
// made, only the time that passed in between makes the difference.
func backupChange(old, cur *ha.Status, days int, oldAt, now time.Time) (was, is, known bool) {
	overdue := func(s *ha.Status, at time.Time) (bool, bool) {
		if s == nil || !s.Backup.Available {
			return false, false
		}
		return s.Backup.LastBackup == nil || at.Sub(*s.Backup.LastBackup) > time.Duration(days)*24*time.Hour, true
	}
	was, k1 := overdue(old, oldAt)
	is, k2 := overdue(cur, now)
	return was, is, k1 && k2
}

// backupFailure is why the last backup failed, when that is news since old.
// The first status of an instance only sets the baseline.
func backupFailure(old, cur *ha.Status) string {
	if old == nil || !cur.Backup.Available || cur.Backup.LastFailed == old.Backup.LastFailed {
		return ""
	}
	return cur.Backup.LastFailed
}

// diskFull is the share of the disk in use, in percent, from which
// HassFleet warns.
const diskFull = 90

func diskPercent(s *ha.Status) (int, bool) {
	if s == nil || s.Host == nil || s.Host.DiskTotal <= 0 {
		return 0, false
	}
	return int(s.Host.DiskUsed / s.Host.DiskTotal * 100), true
}

// healthChanges reports a disk that fills up or has room again, and
// batteries that ran low since the last status.
func healthChanges(old, cur *ha.Status, name, id string) []Event {
	var out []Event
	if was, ok1 := diskPercent(old); ok1 {
		if now, ok2 := diskPercent(cur); ok2 {
			switch {
			case was < diskFull && now >= diskFull:
				out = append(out, Event{Level: "warning", Instance: name, InstID: id, Kind: kindHealth,
					Text: fmt.Sprintf("Disk almost full: %d%% used, %.1f GB free", now, cur.Host.DiskTotal-cur.Host.DiskUsed)})
			case was >= diskFull && now < diskFull:
				out = append(out, Event{Level: "info", Instance: name, InstID: id, Kind: kindHealth,
					Text: fmt.Sprintf("Disk has room again: %d%% used", now)})
			}
		}
	}
	if old != nil && old.Health != nil && cur != nil && cur.Health != nil && old.Health.LowBattery != nil {
		was := map[string]bool{}
		for _, b := range old.Health.LowBattery {
			was[b.Name] = true
		}
		var low []string
		for _, b := range cur.Health.LowBattery {
			if !was[b.Name] {
				if b.Level >= 0 {
					low = append(low, fmt.Sprintf("%s (%d%%)", b.Name, b.Level))
				} else {
					low = append(low, b.Name)
				}
			}
		}
		if len(low) > 0 {
			out = append(out, Event{Level: "warning", Instance: name, InstID: id, Kind: kindHealth, Text: "Battery low: " + joinNames(low)})
		}
	}
	return out
}
