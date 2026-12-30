// Package manager is the HassFleet manager: the control port connectors dial
// into, the status poller, and the web dashboard with its JSON API.
package manager

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/hashicorp/yamux"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// Config is set from flags or environment.
type Config struct {
	DataDir     string
	HTTPAddr    string // dashboard, e.g. :8080
	ControlAddr string // connectors, e.g. :7443
	Version     string
	// TrustedProxies lists reverse proxies whose X-Forwarded-For is believed:
	// addresses and networks, separated by commas. Empty: none.
	TrustedProxies string
	// ProxyProtocolFrom lists TCP proxies in front of the connector port that
	// send the PROXY protocol, written like TrustedProxies. See proxyproto.go.
	ProxyProtocolFrom string
	// RequireHTTPS overrides the setting of that name: "true", "false" or
	// empty. See https.go.
	RequireHTTPS string
	// SecretKeyFile holds the key that seals secrets, when it is not the one
	// in the data folder. See secretkey.go.
	SecretKeyFile string
	// AllowLocalDirect lets direct connections lead to loopback and
	// link-local addresses, for a Home Assistant on the same machine.
	AllowLocalDirect bool
}

// live is what the manager knows right now about one instance.
type live struct {
	sess             *yamux.Session
	since            time.Time
	remote           string
	connectorVersion string
	hostname         string
	denied           []string // what the owner switched off there, see proto.Hello

	status    *ha.Status
	lastOK    time.Time
	lastError string
	// Home Assistant answers but is not running. status then keeps the last
	// complete one; only while there is none yet does it hold an incomplete
	// one (NotRunning), to show.
	notRunning bool

	// A running update: when it started, and per update entity the version
	// installed at that moment, to tell when it is done.
	updating  time.Time
	updFrom   map[string]ha.Update
	updChecks int
	// Since when nothing was in progress while updates were still missing.
	updQuiet time.Time
	// The running update's name, the entity being asked for and those that
	// failed, see installs.go.
	updRun     string
	updRunning string
	updFailed  map[string]ha.InstallFailure
	upd        origin // what was asked, see origin.go
	// Whether it backs up first, and the backups there were when it began.
	updBackup bool
	updHad    map[string]bool
	updWiped  int // Manager.wiped then
	// follow reads this home often; followedOut stops it being started again
	// for something that never ends. See progress.go.
	following   bool
	followedOut bool
	// How the last thing HassFleet did here ended.
	outcome *outcome
	// Updates being asked for, not yet marked as running.
	installing int

	// When the last status that was taken over was asked for. Readings can
	// overlap, and one asked for before it says nothing newer.
	readAt time.Time
	// The last status that listed the backups and when it was read, for the
	// backup alerts.
	backupStatus *ha.Status
	backupRead   time.Time

	// For notifications: since when it is offline, and whether that was told.
	offlineSince    time.Time
	offlineNotified bool

	// When HassFleet last asked it to reload the app store by itself.
	autoChecked time.Time

	// A restart: which kind, when it was asked (zero when none runs), whether
	// the instance was seen down since, and whether it waits for its turn.
	restartKind    string
	restartAt      time.Time
	restartSawDown bool
	restartQueued  bool
	restartBy      origin // what was asked, while one runs

	// A backup: which kind, when it started (zero when none runs), whether
	// it waits for its turn, and whether it is copied after. backupCopies
	// tells whether the connector's owner allows copies.
	backupKind   string
	backupAt     time.Time
	backupQueued bool
	backupCopy   bool
	backupCopies bool
	backupBy     origin // what was asked, while one runs
	// The newest backup made for something that was asked.
	madeID string
	madeBy origin
	// A backup HassFleet asked for that failed, until a listing that was asked
	// for after, with no backup running, has been read. failedWhy is the reason
	// Home Assistant gave for it, until any listing asked for after it.
	failedBy  origin
	failedAt  time.Time
	failedWhy string
	// When the last status that listed the backups with none running was asked
	// for, and whose the home was then. One that is running may yet fail.
	listed origin
	// Between when the failed backup that the status shows happened; a zero
	// failFrom is any time before.
	failFrom, failSeen time.Time
	// Whether the connector's owner allows opening through HassFleet.
	opening bool
	// Where the connector last connected from, and when a second address
	// that used its token was last said.
	lastSource string
	secondTold time.Time
	// The backup being copied into HassFleet, and when copies failed.
	copying    string
	copyFailed map[string]time.Time
}

const updateGrace = 15 * time.Second

// updateProgress looks at a fresh status while an update runs. It reports
// done once nothing is in progress any more, with what was and was not
// updated. Updates that have not started yet get two more checks, and at
// least updateQuiet: a running update is read every few seconds. Those that
// Home Assistant answered with an error need no waiting.
func (l *live) updateProgress(st *ha.Status, now time.Time) (done bool, updated, notUpdated []string) {
	early := now.Sub(l.updating) < updateGrace
	if l.updating.IsZero() || early && len(l.updFailed) == 0 {
		return false, nil, nil
	}
	cur := map[string]ha.Update{}
	for _, u := range st.Updates {
		cur[u.EntityID] = u
	}
	busy, unexplained := false, false
	for id, from := range l.updFrom {
		u, listed := cur[id]
		_, failed := l.updFailed[id]
		switch {
		case !listed && !failed && st.UpdatesOff != nil && !slices.Contains(st.UpdatesOff, id):
			// Unavailable or not loaded yet, such as a device that
			// reboots: wait until it is back.
			busy = true
		case listed && u.Installed != from.Installed || !listed && (!failed || slices.Contains(st.UpdatesOff, id)):
			updated = append(updated, strings.TrimSpace(from.Title+" "+from.Latest))
		case listed && u.InProgress:
			busy = true
		case !failed && l.updRunning == id:
			busy = true // the call for it has not returned
		default:
			notUpdated = append(notUpdated, strings.TrimSpace(from.Title+" (still "+from.Installed+")"))
			unexplained = unexplained || !failed
		}
	}
	if busy {
		l.updChecks, l.updQuiet = 0, time.Time{}
		return false, nil, nil
	}
	// Every missing one has its error: there is nothing to wait for.
	explained := len(notUpdated) > 0 && !unexplained
	if early && !explained {
		return false, nil, nil
	}
	if len(notUpdated) > 0 && !explained {
		if l.updQuiet.IsZero() {
			l.updQuiet = now
		}
		if l.updChecks < 2 || now.Sub(l.updQuiet) < updateQuiet {
			l.updChecks++
			return false, nil, nil
		}
	}
	sort.Strings(updated)
	sort.Strings(notUpdated)
	return true, updated, notUpdated
}

// failedChanges compares failed integrations between two statuses.
// The first status after a start only sets the baseline, so a restart does
// not log every failure again; the instance page shows them anyway.
func failedChanges(old, cur *ha.Status) (broke, fixed []ha.FailedEntry) {
	if old == nil || cur == nil || cur.FailedEntries == nil {
		return nil, nil
	}
	was := map[string]bool{}
	for _, e := range old.FailedEntries {
		was[e.EntryID] = true
	}
	now := map[string]bool{}
	for _, e := range cur.FailedEntries {
		now[e.EntryID] = true
		if !was[e.EntryID] {
			broke = append(broke, e)
		}
	}
	if old.FailedEntries != nil {
		for _, e := range old.FailedEntries {
			if !now[e.EntryID] {
				fixed = append(fixed, e)
			}
		}
	}
	return broke, fixed
}

// Event is one line in the activity log.
type Event struct {
	At       time.Time `json:"at"`
	Level    string    `json:"level"` // info, warning, error
	Instance string    `json:"instance,omitempty"`
	InstID   string    `json:"instance_id,omitempty"`
	Text     string    `json:"text"`
	User     string    `json:"user,omitempty"` // who did it, for actions people take
	// UserID is that account. A name can be given to another one later, so
	// only this says whose event it is. Empty in events of older versions.
	UserID string `json:"user_id,omitempty"`
	IP     string `json:"ip,omitempty"`
	// Kind marks events that can be sent as a notification (see notify.go).
	Kind string `json:"kind,omitempty"`
	// Unauth marks what someone who was not signed in caused.
	Unauth bool `json:"unauth,omitempty"`
	// Customer is the group the instance, or the customer account, was in
	// when this happened. A customer sees only lines that say it is theirs.
	Customer string `json:"customer,omitempty"`
	// keepCustomer: Customer is given, not read from where the home is now.
	keepCustomer bool
}

// The activity log keeps sorts of events apart, so that one cannot push out
// another: what strangers caused, what signed-in people did (the audit trail)
// and what happened by itself. In the audit trail each person has their own
// share, so that whoever repeats an action pushes out only their own. Security
// matters have such shares of their own, which routine actions do not touch.
// What happens by itself is shared out by instance, so that one which keeps
// failing does not push out the others' lines. Before that, the lines that are
// shared by everyone are shared out by customer: one with many homes or people
// does not push out what there is of another. See also securitylog.go.
const (
	keepUnauth   = 100
	keepAudit    = 2000 // per person: of routine actions, and of security matters
	keepAuditAll = 6000 // of everyone together, likewise each
	keepSystem   = 500
)

const (
	sortUnauth   = iota
	sortSecurity // of the audit trail
	sortAudit    // the rest of it
	sortSystem
)

// textOpened is a security matter that is not one to send a notification of.
const textOpened = "Home Assistant opened through HassFleet"

func (e Event) sort() int {
	switch {
	case e.Unauth:
		return sortUnauth
	case e.User == "":
		return sortSystem
	case e.Kind == kindSecurity || e.Text == textOpened:
		return sortSecurity
	}
	return sortAudit
}

// share is whose part of its sort an event counts toward: the person's in the
// audit trail, the instance's of what happened by itself.
func (e Event) share() string {
	switch {
	case e.User == "":
		return e.InstID
	case e.UserID != "":
		return e.UserID
	}
	return "name:" + e.User
}

// trimEvents removes an old event of the sort that was just added to, when
// there are too many of it: of what happened by itself the oldest of the
// customer, and there of the instance, that has the most. In the audit trail it
// is one of the person who added it, or, when everyone together has too many,
// of whoever has the most among the customer with the most lines.
func trimEvents(list []Event) []Event {
	last := list[len(list)-1]
	kind := last.sort()
	type part struct{ customer, share string }
	total := 0
	per := map[string]int{}       // of each share
	customers := map[string]int{} // of each customer
	parts := map[part]int{}       // of each share for each customer
	for _, e := range list {
		if e.sort() != kind {
			continue
		}
		total++
		per[e.share()]++
		customers[e.Customer]++
		parts[part{e.Customer, e.share()}]++
	}
	most, mostThere := 0, 0
	for _, n := range customers {
		most = max(most, n)
	}
	for p, n := range parts {
		if customers[p.customer] == most {
			mostThere = max(mostThere, n)
		}
	}
	largest := func(e Event) bool {
		return e.sort() == kind && customers[e.Customer] == most && parts[part{e.Customer, e.share()}] == mostThere
	}
	var i int
	switch {
	case kind == sortUnauth && total > keepUnauth:
		i = slices.IndexFunc(list, func(e Event) bool { return e.sort() == kind })
	case kind == sortSystem && total > keepSystem:
		i = slices.IndexFunc(list, largest)
	case (kind == sortAudit || kind == sortSecurity) && per[last.share()] > keepAudit:
		i = oldestRepeat(list, func(e Event) bool { return e.sort() == kind && e.share() == last.share() })
	case (kind == sortAudit || kind == sortSecurity) && total > keepAuditAll:
		i = oldestRepeat(list, largest)
	default:
		return list
	}
	return slices.Delete(list, i, i+1)
}

// oldestRepeat finds, among the events that among picks, the oldest of those
// that say what is said most often. So repeating one thing pushes out earlier
// times of that same thing, not the record of something else.
func oldestRepeat(list []Event, among func(Event) bool) int {
	type said struct{ who, inst, text string }
	what := func(e Event) said { return said{e.share(), e.InstID, e.Text} }
	times := map[said]int{}
	most := 0
	for _, e := range list {
		if among(e) {
			times[what(e)]++
			most = max(most, times[what(e)])
		}
	}
	return slices.IndexFunc(list, func(e Event) bool { return among(e) && times[what(e)] == most })
}

// identity is the certificate of the control port, which connectors pin by
// its fingerprint. Restoring a backup replaces it.
type identity struct {
	cert        tls.Certificate
	fingerprint string
}

// Manager ties everything together.
type Manager struct {
	cfg           Config
	proxies       []netip.Prefix // see proxy.go
	proxyProtocol []netip.Prefix // see proxyproto.go
	store         *Store
	identity      atomic.Pointer[identity]
	history       *history
	opener        *opener

	brand   atomic.Pointer[brandState] // the MSP's name, logo and colour, see brand.go
	brandMu sync.Mutex                 // held while brand.json is changed

	started     time.Time
	lastSample  time.Time // when online time was last counted; watchOffline only
	weeklyTried time.Time // when sending the weekly summary was last tried; watchOffline only

	mu     sync.Mutex
	live   map[string]*live
	events []Event
	copies map[string][]Copy // backup copies per instance, newest first
	// reserved is the size of the copies that are being made of an instance.
	reserved map[string]int64
	// wiped counts how often the copies of an instance were deleted, so that a
	// copy that was being made then is not kept after all. Guarded by mu.
	wiped   map[string]int
	budgets map[string]*eventBudget // see takeEvent
	changes map[string]*eventBudget // per person, see takeChange
	tries   map[string]*eventBudget // per person, see takeTry

	eventsMu  sync.Mutex   // held while events.json is written; taken before mu
	strangers pendingConns // connections to the control port not signed in yet
	refusals  refusalLog   // which refused connectors were listed lately
	// wrongCodes: whose wrong two-factor codes, and other refusals that an
	// account can repeat at will, are in the audit trail already.
	wrongCodes refusalLog

	sessions  *sessions
	sso       ssoState
	notifier  notifier
	setupCode string        // printed in the log until the first account exists
	dummyHash []byte        // compared against for unknown usernames
	bcrypting chan struct{} // see bcryptTurn

	// How often a home is read while it installs, and for how long one that
	// HassFleet did not start is followed; see progress.go.
	progressPoll, progressFull, followMax time.Duration
}

// New opens the data directory and prepares the manager.
func New(cfg Config) (*Manager, error) {
	proxies, err := parseProxies("trusted proxies", cfg.TrustedProxies)
	if err != nil {
		return nil, err
	}
	proxyProtocol, err := parseProxies("PROXY protocol", cfg.ProxyProtocolFrom)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return nil, err
	}
	switch cfg.RequireHTTPS {
	case "", "true", "false":
	default:
		return nil, fmt.Errorf("HASSFLEET_REQUIRE_HTTPS is true or false, not %q", cfg.RequireHTTPS)
	}
	st, err := openStoreKey(cfg.DataDir, cfg.SecretKeyFile)
	if err != nil {
		return nil, err
	}
	cert, fp, err := loadOrCreateCert(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	m := &Manager{progressPoll: progressPoll, progressFull: progressFull, followMax: followMax, cfg: cfg, proxies: proxies, proxyProtocol: proxyProtocol, store: st, live: map[string]*live{}, reserved: map[string]int64{}, wiped: map[string]int{}, budgets: map[string]*eventBudget{}, changes: map[string]*eventBudget{}, tries: map[string]*eventBudget{}, sessions: newSessions(), started: time.Now(), bcrypting: bcryptSlots(),
		history: openHistory(filepath.Join(cfg.DataDir, fileHistory))}
	m.opener = m.newOpener()
	m.identity.Store(&identity{cert, fp})
	m.brand.Store(newBrandState(loadBrand(cfg.DataDir)))
	if len(proxies) > 0 {
		log.Printf("trusting X-Forwarded-For from %v", proxies)
	}
	if len(proxyProtocol) > 0 {
		log.Printf("expecting the PROXY protocol on the connector port from %v", proxyProtocol)
	}
	m.loadEvents()
	m.startSecurityLog()
	m.loadCopies()
	m.dummyHash, _ = bcrypt.GenerateFromPassword([]byte(randomToken(16)), bcryptCost)
	noUsers := false
	st.View(func(d *Data) { noUsers = len(d.Users) == 0 })
	if noUsers {
		m.setupCode = randomCode(3)
		log.Printf("First-run setup code: %s (enter it on the welcome screen; a new code is made at every start until setup is done)", m.setupCode)
	}
	// Set up before this was refused: say so instead of going quiet.
	blocked := false
	st.View(func(d *Data) { blocked = d.haBlocked() })
	if blocked {
		m.addEvent(Event{Level: "warning", Kind: kindSecurity, Text: "Notifications through Home Assistant are not sent: " + errCustomerTarget.Error()})
	}
	return m, nil
}

// Run starts the control port, poller and dashboard; it returns on error.
func (m *Manager) Run() error {
	errc := make(chan error, 2)
	go func() { errc <- m.serveControl() }()
	go func() { errc <- m.serveHTTP() }()
	go m.pollLoop()
	go m.watchOffline()
	go m.checkCopiesLoop()
	go m.historyLoop()
	log.Printf("control port %s, certificate fingerprint %s", m.cfg.ControlAddr, m.identity.Load().fingerprint)
	return <-errc
}

func (m *Manager) event(level, instID, text string) {
	m.addEvent(Event{Level: level, InstID: instID, Text: text})
}

// addEvent records an event. An event about an instance or a person must come
// with its ID: a name is never looked up, since it may be another one's by now.
// Callers must not hold the store lock: the instance's name and customer of now
// are read here.
func (m *Manager) addEvent(e Event) {
	e.At = time.Now().UTC()
	m.store.View(func(d *Data) {
		if e.InstID != "" {
			if in := d.instance(e.InstID); in != nil {
				// A line of the customer the home has left keeps the name it was
				// given with: the one of now may be the new customer's.
				if !e.keepCustomer || e.Instance == "" || e.Customer == in.Group {
					e.Instance = in.Name
				}
				if !e.keepCustomer {
					e.Customer = in.Group
				}
			}
		} else if e.Instance == "" {
			e.Customer, _ = d.userByID(e.UserID).customerGrant()
		}
	})
	cleanEvent(&e)
	m.mu.Lock()
	// What happens by itself on an instance follows from what it says.
	if e.User == "" && e.InstID != "" && !e.Unauth {
		ok, tell := m.takeEvent(e)
		if !ok {
			if !tell {
				m.mu.Unlock()
				return
			}
			e.Level, e.Text = "warning", textLeftOut
			if shareOf(e.Kind) != "alerts" {
				e.Kind = "" // only missed alerts are worth a notification
			}
		}
	}
	level, instance, text := e.Level, e.Instance, e.Text
	if e.User != "" {
		text += " (by " + e.User + ")"
	}
	m.events = trimEvents(append(m.events, e))
	m.mu.Unlock()
	m.saveEvents(e)
	log.Printf("[%s] %s %s", level, instance, text)
	m.queueNotify(e)
}

// Lines about an instance that nobody did come from what it says, and it could
// send them without end. Each instance has a share of them: a number at once,
// then one in a while. There are three such shares, so that noise of one sort,
// such as failing integrations, does not use up another: alerts that it is
// offline and about backups, what its status says otherwise, and the rest.
var (
	eventBurst = 60
	eventEvery = 30 * time.Second
)

const (
	textLeftOut  = "Too much is happening on this home: some lines and alerts are left out for now"
	leftOutEvery = time.Hour // how often that is said
)

type eventBudget struct {
	left     float64
	at, told time.Time
}

// shareOf is which of an instance's shares a kind of event counts toward.
func shareOf(kind string) string {
	switch kind {
	case kindOffline, kindBackup:
		return "alerts"
	case kindIntegration, kindUpdates, kindUpdateDone, kindHealth:
		return "status"
	}
	return "other"
}

// takeEvent takes e out of the share of its instance. tell is true when e is
// refused and that is worth a line. Call with m.mu held.
func (m *Manager) takeEvent(e Event) (ok, tell bool) {
	key := e.InstID + "/" + shareOf(e.Kind)
	b := m.budgets[key]
	if b == nil {
		b = &eventBudget{left: float64(eventBurst), at: e.At}
		m.budgets[key] = b
	}
	// The clock can be set back; that takes nothing away.
	b.left = min(float64(eventBurst), b.left+float64(max(0, e.At.Sub(b.at)))/float64(eventEvery))
	b.at = e.At
	if b.left >= 1 {
		b.left--
		return true, false
	}
	if e.At.Sub(b.told) < leftOutEvery {
		return false, false
	}
	b.told = e.At
	return false, true
}

// writeEvents writes events.json; a variable so tests can slow it down.
var writeEvents = writeFile

// saveEvents writes the activity log, and added into the security log. One at
// a time, each with what is there by then, so an older list never replaces a
// newer one.
func (m *Manager) saveEvents(added ...Event) {
	m.eventsMu.Lock()
	defer m.eventsMu.Unlock()
	m.writeSecurityLog(added...)
	m.mu.Lock()
	raw, _ := json.Marshal(m.events)
	m.mu.Unlock()
	if err := writeEvents(filepath.Join(m.cfg.DataDir, fileEvents), raw); err != nil {
		log.Printf("activity log not saved: %v", err)
	}
}

// loadEvents reads the activity log. A file that is damaged is kept aside,
// so that the next event does not overwrite it.
func (m *Manager) loadEvents() {
	path := filepath.Join(m.cfg.DataDir, fileEvents)
	raw, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("activity log not read: %v", err)
		}
		return
	}
	if err := json.Unmarshal(raw, &m.events); err != nil {
		aside := path + ".damaged-" + time.Now().UTC().Format("20060102-150405")
		if rerr := os.Rename(path, aside); rerr != nil {
			log.Printf("damaged activity log not kept aside: %v", rerr)
			return
		}
		m.event("warning", "", "The activity log was damaged and could not be read; it was kept as "+filepath.Base(aside))
	}
	for i := range m.events {
		cleanEvent(&m.events[i]) // older versions kept them of any size
	}
}

func (m *Manager) getLive(id string) *live {
	l := m.live[id]
	if l == nil {
		l = &live{}
		m.live[id] = l
	}
	return l
}

// ---- control port -------------------------------------------------------

func (m *Manager) serveControl() error {
	ln, err := net.Listen("tcp", m.cfg.ControlAddr)
	if err != nil {
		return err
	}
	return m.serveControlOn(ln)
}

func (m *Manager) controlTLS() *tls.Config {
	return &tls.Config{
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) { return &m.identity.Load().cert, nil },
		MinVersion:     tls.VersionTLS12,
	}
}

// serveControlOn accepts connectors on a plain TCP listener; the TLS starts
// here, after the header of a proxy when one is expected.
func (m *Manager) serveControlOn(ln net.Listener) error {
	config := m.controlTLS()
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		peer := conn.RemoteAddr().String()
		closeConn := func() { conn.Close() }
		if m.sendsProxyHeader(peer) {
			// Not limited by address yet: all connectors behind the proxy
			// arrive under this one.
			go m.handleProxied(conn, config, m.strangers.hold("proxy "+sourceOf(peer), closeConn))
			continue
		}
		done, ok := m.strangers.add(sourceOf(peer), closeConn)
		if !ok {
			conn.Close()
			continue
		}
		go m.handleConnector(tls.Server(conn, config), done)
	}
}

// handleConnector serves one connection to the control port. settled is
// called once it no longer counts as one that has not signed in.
func (m *Manager) handleConnector(raw net.Conn, settled func()) {
	defer settled()
	// A proxy tells the address but not the port.
	remote := strings.TrimSuffix(raw.RemoteAddr().String(), ":0")
	_ = raw.SetDeadline(time.Now().Add(20 * time.Second))
	conn := &preAuthConn{Conn: raw, left: maxPreAuth}
	sess, err := yamux.Server(conn, yamux.DefaultConfig())
	if err != nil {
		conn.Close()
		return
	}
	stream, err := sess.Accept()
	if err != nil {
		sess.Close()
		if unexpectedProxyHeader(raw) {
			m.strangers.note("a connection from " + remote + " starts with a PROXY header: if that is your proxy, put its address in HASSFLEET_PROXY_PROTOCOL_FROM")
		}
		return
	}
	var hello proto.Hello
	if err := proto.ReadLimit(stream, &hello, proto.MaxHello); err != nil {
		sess.Close()
		return
	}
	welcome, name, err := m.authorize(hello)
	if err != nil {
		// Not the connector's fault. Without an answer every connector,
		// old ones too, keeps what it has and tries again.
		log.Printf("connector from %s could not be enrolled, saving failed: %v", remote, err)
		sess.Close()
		return
	}
	if welcome.OK {
		conn.signedIn.Store(true)
		settled() // no longer one to close when there are too many
	}
	_ = proto.Write(stream, welcome)
	stream.Close()
	if !welcome.OK {
		text := "Connector refused from " + remote + ": " + welcome.Error
		if m.refusals.list(hostOfAddr(remote), time.Now()) {
			m.addEvent(Event{Level: "warning", Text: text, Unauth: true})
		} else {
			log.Print(text)
		}
		time.Sleep(100 * time.Millisecond)
		sess.Close()
		return
	}
	_ = raw.SetDeadline(time.Time{})

	source := sourceOf(hostOfAddr(remote))
	m.mu.Lock()
	l := m.getLive(hello.InstanceID)
	old := l.sess
	// A token in use from one address while the connector at another is still
	// connected may have been copied.
	second := ""
	if old != nil && hello.Code == "" && l.lastSource != "" && l.lastSource != source && time.Since(l.secondTold) >= time.Hour {
		second, l.secondTold = l.lastSource, time.Now()
	}
	l.lastSource = source
	l.sess, l.since, l.remote = sess, time.Now().UTC(), remote
	l.connectorVersion, l.hostname, l.backupCopies, l.opening = oneLine(hello.Version, 50), oneLine(hello.Hostname, 255), hello.BackupCopies, hello.Opening
	l.denied = knownDenied(hello.Denied)
	m.mu.Unlock()
	if old != nil {
		old.Close()
	}
	m.addEvent(Event{Level: "info", Instance: name, InstID: hello.InstanceID, Text: "Connector connected from " + remote})
	if second != "" {
		m.addEvent(Event{Level: "warning", Instance: name, InstID: hello.InstanceID, Kind: kindSecurity,
			Text: "Its connection token was used from a second address, " + source + ", while connected from " + second + ". If that was not you, revoke its connection key"})
	}
	go m.refresh(hello.InstanceID)

	<-sess.CloseChan()
	m.mu.Lock()
	if l.sess == sess {
		l.sess = nil
		m.mu.Unlock()
		m.addEvent(Event{Level: "warning", Instance: name, InstID: hello.InstanceID, Text: "Connector disconnected"})
		return
	}
	m.mu.Unlock()
}

// authorize checks a connector's Hello. The error is set when the manager
// itself failed, and the connector's key or token may well be good.
func (m *Manager) authorize(h proto.Hello) (proto.Welcome, string, error) {
	if h.Protocol != proto.ProtocolVersion {
		return proto.Welcome{Error: "connector and manager versions do not match; update both", Reason: proto.ReasonVersion}, "", nil
	}
	var w proto.Welcome
	var name string
	if h.Code == "" {
		// Reconnecting changes nothing, so it does not depend on being able
		// to save.
		m.store.View(func(d *Data) { w, name = admit(d, h) })
		return w, name, nil
	}
	err := m.store.Update(func(d *Data) error {
		if w, name = admit(d, h); !w.OK {
			return errRefused
		}
		return nil
	})
	if err != nil && !errors.Is(err, errRefused) {
		return proto.Welcome{}, name, err
	}
	if w.Token != "" {
		m.addEvent(Event{Level: "info", Instance: name, InstID: h.InstanceID, Text: "Connector enrolled"})
	}
	return w, name, nil
}

var errRefused = errors.New("refused")

// admit checks the code or token of a Hello. It changes d only to enroll a
// connector that sent the right code.
func admit(d *Data, h proto.Hello) (proto.Welcome, string) {
	in := d.instance(h.InstanceID)
	if in == nil || in.Mode == "direct" {
		return proto.Welcome{Error: "unknown instance (was it removed?)", Reason: proto.ReasonRevoked}, ""
	}
	w := proto.Welcome{OK: true, Name: in.Name}
	refuse := func(why, reason string) (proto.Welcome, string) {
		return proto.Welcome{Error: why, Reason: reason}, in.Name
	}
	switch {
	case h.Code != "":
		if in.CodeHash == "" || time.Now().After(in.CodeExpires) {
			return refuse("this connection key was already used or has expired", "")
		}
		if subtle.ConstantTimeCompare([]byte(hashToken(h.Code)), []byte(in.CodeHash)) != 1 {
			return refuse("wrong connection key", "")
		}
		// Like an invite link, a key works only while whoever made it may
		// still connect this instance: rights, and which instance sends the
		// notifications, can change before it is used.
		if mayRepoint(d, d.userByID(in.CodeBy), in) != nil {
			return refuse("whoever made this connection key may no longer connect this home; make a new one", "")
		}
		w.Token = randomToken(32)
		in.TokenHash, in.CodeHash, in.Enrolled = hashToken(w.Token), "", true
		if h.Mode == "app" || h.Mode == "docker" {
			in.Mode = h.Mode
		}
	case h.Token != "":
		if in.TokenHash == "" || subtle.ConstantTimeCompare([]byte(hashToken(h.Token)), []byte(in.TokenHash)) != 1 {
			return refuse("token revoked; create a new connection key", proto.ReasonRevoked)
		}
	default:
		return refuse("no credentials", "")
	}
	return w, in.Name
}

// call sends one request to a connected connector.
func (m *Manager) call(id string, req proto.Request, timeout time.Duration) (*proto.Response, error) {
	m.mu.Lock()
	var sess *yamux.Session
	if l := m.live[id]; l != nil {
		sess = l.sess
	}
	m.mu.Unlock()
	if sess == nil {
		return nil, errors.New("the home is offline")
	}
	stream, err := sess.Open()
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	_ = stream.SetDeadline(time.Now().Add(timeout))
	if err := proto.Write(stream, req); err != nil {
		return nil, err
	}
	var resp proto.Response
	if err := proto.Read(stream, &resp); err != nil {
		return nil, err
	}
	resp.Error = oneLine(resp.Error, maxError)
	if !resp.OK {
		return &resp, errors.New(resp.Error)
	}
	return &resp, nil
}

// directClient returns a Home Assistant client for a direct-mode instance.
func (m *Manager) directClient(in Instance) (*ha.Client, error) {
	tok, err := m.store.open(in.EncToken)
	if err != nil {
		return nil, err
	}
	c, err := ha.NewDirect(in.URL, tok)
	if err == nil && in.Guard && !m.cfg.AllowLocalDirect {
		c.Guard()
	}
	return c, err
}

// ---- polling ------------------------------------------------------------

func (m *Manager) pollLoop() {
	for {
		var every int
		var ids []string
		m.store.View(func(d *Data) {
			every = d.PollSeconds
			for _, in := range d.Instances {
				ids = append(ids, in.ID)
			}
		})
		for _, id := range ids {
			go m.refresh(id)
		}
		if every < 30 {
			every = 30
		}
		time.Sleep(time.Duration(every) * time.Second)
	}
}

// refresh fetches the current status of one instance.
func (m *Manager) refresh(id string) {
	// Noted before the home is asked: what is then found to have changed
	// happened since.
	in, read, found := m.asked(id)
	if !found {
		return
	}
	var st *ha.Status
	var report *proto.InstallReport
	var err error
	if in.Mode == "direct" {
		var c *ha.Client
		if c, err = m.directClient(in); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			st, err = c.Status(ctx)
			cancel()
		}
	} else {
		var resp *proto.Response
		if resp, err = m.call(id, proto.Request{Op: proto.OpStatus}, 100*time.Second); err == nil {
			st, report = resp.Status, resp.Install
		}
	}
	cleanStatus(st)
	backupDays, cur := 7, in
	m.store.View(func(d *Data) {
		if p := d.instance(id); p != nil {
			cur = *p // it may have been moved meanwhile
		}
		backupDays = d.backupDaysFor(cur.Group)
	})
	group := cur.Group
	var keep *backupFailed // to be kept for the next start
	listed := false
	now := time.Now().In(m.zoneOf(group))
	if err == nil && st != nil && !st.NotRunning {
		m.history.addStatus(id, now, st)
	}
	var events []Event
	m.mu.Lock()
	l := m.getLive(id)
	if st != nil && read.at.Before(l.readAt) {
		st = nil // a later reading came first
	}
	if err != nil {
		if in.Mode == "direct" || l.sess != nil {
			l.lastError = oneLine(err.Error(), maxError)
		}
	} else if st != nil && st.NotRunning {
		// Reached, but much of it is not loaded: nothing is compared with
		// this status and it does not replace a complete one.
		l.notRunning = true
		if l.status == nil || l.status.NotRunning {
			l.status = st
		}
		l.lastOK, l.lastError = time.Now().UTC(), ""
	} else if st != nil {
		old := l.status
		if old != nil && old.NotRunning {
			old = nil // only shown so far; this one is the baseline
		}
		l.notRunning, l.readAt = false, read.at
		broke, fixed := failedChanges(old, st)
		for _, e := range broke {
			text := fmt.Sprintf("Integration %s failed to set up (%s)", e.Title, strings.ReplaceAll(e.State, "_", " "))
			if e.Reason != "" {
				text += ": " + e.Reason
			}
			events = append(events, Event{Level: "error", Instance: in.Name, InstID: id, Text: text, Kind: kindIntegration})
		}
		for _, e := range fixed {
			events = append(events, Event{Level: "info", Instance: in.Name, InstID: id, Text: fmt.Sprintf("Integration %s works again", e.Title), Kind: kindIntegration})
		}
		if news := newUpdates(old, st); len(news) > 0 {
			events = append(events, Event{Level: "info", Instance: in.Name, InstID: id, Text: "New updates: " + strings.Join(news, ", "), Kind: kindUpdates})
		}
		l.noteRunBackup(st.Backup.Backups)
		since, why := l.changedBy(cur), st.Backup.LastFailed
		// The reason Home Assistant gave for the backup HassFleet asked for:
		// it is that one's, also when the one before failed for the same.
		ours := why != "" && why == l.failedWhy && read.at.After(l.failedAt)
		if ours {
			since = l.failedBy
		}
		if was, now, known := backupChange(l.backupStatus, st, backupDays, l.backupRead, time.Now()); known && was != now {
			if now {
				events = append(events, Event{Level: "warning", Instance: in.Name, InstID: id, Kind: kindBackup,
					Text: fmt.Sprintf("No backup in the last %d days", backupDays)})
			} else {
				by, newest := read, ""
				if len(st.Backup.Backups) > 0 {
					newest = st.Backup.Backups[0].ID
				}
				if home, when, ok := m.asked(id); ok && st.Backup.LastBackup != nil {
					by = l.backupOrigin(home, when, newest, *st.Backup.LastBackup)
				}
				events = append(events, by.file(Event{Level: "info", Instance: in.Name, InstID: id, Text: "A new backup was made", Kind: kindBackup}))
			}
		}
		// runBackup reports the failure of a backup HassFleet asked for. While
		// it copies that backup, a failure is another one's.
		if why := backupFailure(l.backupStatus, st); why != "" && !l.makingBackup() {
			events = append(events, since.file(Event{Level: "error", Instance: in.Name, InstID: id, Text: "Backup failed in Home Assistant: " + why, Kind: kindBackup}))
		}
		if st.Backup.Available {
			switch saved := in.BackupFailed; {
			case why == "":
				l.failFrom, l.failSeen = time.Time{}, time.Time{}
			case ours:
				l.failFrom, l.failSeen = since.at, time.Now()
			case l.listed.at.IsZero() && saved != nil && saved.Sum == reasonSum(why):
				// The one that was there before HassFleet started.
				l.failFrom, l.failSeen = saved.From, saved.Seen
			case l.backupStatus == nil:
				l.failFrom, l.failSeen = time.Time{}, time.Now()
			case why != l.backupStatus.Backup.LastFailed:
				l.failFrom, l.failSeen = since.at, time.Now()
			}
			l.backupStatus, l.backupRead = st, time.Now()
			if read.at.After(l.failedAt) {
				l.failedWhy = ""
			}
			if !st.Backup.Busy {
				l.listed, listed = read, true
				if read.at.After(l.failedAt) {
					l.failedBy, l.failedAt = origin{}, time.Time{}
				}
				if why != "" {
					keep = &backupFailed{reasonSum(why), l.failFrom, l.failSeen}
				}
			}
		}
		events = append(events, healthChanges(old, st, in.Name, id)...)
		l.status, l.lastOK, l.lastError = st, time.Now().UTC(), ""
		m.autoCopy(in, l)
		if in.Mode != "direct" {
			l.applyReport(report)
		}
		if done, ok, failed := l.updateProgress(st, time.Now()); done {
			l.finishUpdate(ok, failed)
			if by := l.outcome.by; len(ok) > 0 {
				// Counted when it ended, or, for a home that moved, when it was
				// asked: that is whose these updates are.
				switch {
				case by.at.IsZero() || by.group == group:
					m.history.addUpdates(id, now, len(ok))
				case m.wiped[id] == l.updWiped: // not deleted with the move
					m.history.addUpdates(id, by.at.In(now.Location()), len(ok))
				}
				events = append(events, by.file(Event{Level: "info", Instance: in.Name, InstID: id, Text: "Updated: " + strings.Join(ok, ", "), Kind: kindUpdateDone}))
			}
			if len(failed) > 0 {
				events = append(events, failureEvents(in, *l.outcome, l.noReason())...)
			}
		}
	}
	if err == nil && st != nil && !st.NotRunning {
		busy := anyInProgress(l.status)
		if !busy {
			l.followedOut = false
		} else if !l.following && !l.followedOut {
			// Also for updates that were started in Home Assistant itself.
			l.following = true
			go m.follow(id)
		}
	}
	autoCheck := false
	if st != nil && !st.NotRunning && connectorBehind(in.Mode, l.connectorVersion, m.cfg.Version, st) && time.Since(l.autoChecked) > autoCheckEvery {
		l.autoChecked, autoCheck = time.Now(), true
	}
	m.mu.Unlock()
	if listed {
		m.keepBackupFailure(id, keep)
	}
	for _, e := range events {
		m.addEvent(e)
	}
	if autoCheck {
		go m.autoCheck(id, in.Name)
	}
}

// keepBackupFailure notes f with the home, when it is not what is noted.
func (m *Manager) keepBackupFailure(id string, f *backupFailed) {
	same := true
	m.store.View(func(d *Data) {
		if p := d.instance(id); p != nil {
			old := p.BackupFailed
			same = old == f || old != nil && f != nil && old.Sum == f.Sum && old.From.Equal(f.From) && old.Seen.Equal(f.Seen)
		}
	})
	if same {
		return
	}
	if err := m.store.Update(func(d *Data) error {
		if p := d.instance(id); p != nil {
			p.BackupFailed = f
		}
		return nil
	}); err != nil {
		log.Printf("when the last backup failed is not saved: %v", err)
	}
}

// canInstall says why updates cannot be started now, or "".
// Call with m.mu held.
func canInstall(in Instance, l *live) string {
	switch {
	case l.denies(proto.DeniedInstall):
		return ownerDenies(in, "installing updates")
	case !l.restartAt.IsZero() || l.restartQueued:
		return in.Name + " is restarting"
	case l.notRunning:
		// The updates shown are from before, and may not be loaded yet.
		return in.Name + " is not running yet; try again when Home Assistant has started"
	case l.backingUp():
		return in.Name + " is busy with a backup or restore"
	case l.installing > 0 || !l.updating.IsZero():
		return in.Name + " is already updating"
	}
	return ""
}

// knownDenied keeps what a connector may say its owner switched off.
func knownDenied(list []string) []string {
	var out []string
	for _, d := range []string{proto.DeniedRestart, proto.DeniedInstall, proto.DeniedNotify, proto.DeniedBackup} {
		if slices.Contains(list, d) {
			out = append(out, d)
		}
	}
	return out
}

func (l *live) denies(what string) bool { return slices.Contains(l.denied, what) }

// ownerDenies is the refusal of what the owner of in switched off.
func ownerDenies(in Instance, what string) string {
	return in.Name + " does not allow " + what + " from HassFleet: its owner switched that off in the connector"
}

// listedUpdates returns the updates asked for, each once. It refuses one that
// the instance does not list: nothing would come of it but lines in the
// activity log. Call with m.mu held.
func listedUpdates(in Instance, l *live, entityIDs []string) ([]string, error) {
	listed := map[string]bool{}
	if l.status != nil {
		for _, u := range l.status.Updates {
			listed[u.EntityID] = true
		}
	}
	taken := map[string]bool{}
	var ids []string
	for _, id := range entityIDs {
		if !listed[id] {
			return nil, errors.New("that update is not listed on " + in.Name + " (any more); check for updates and try again")
		}
		if !taken[id] {
			taken[id] = true
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// backingUp tells whether a backup waits or runs, or Home Assistant itself
// is busy with a backup or restore. While it is not running nothing says so,
// and it can be restarted. Call with m.mu held.
func (l *live) backingUp() bool {
	return !l.backupAt.IsZero() || l.backupQueued || !l.notRunning && l.status != nil && l.status.Backup.Busy
}

// install starts updates on an instance and follows them, see progress.go.
func (m *Manager) install(id string, entityIDs []string, backup bool, who ...string) error {
	in, by, found := m.asked(id)
	if !found {
		return errors.New("unknown home")
	}
	return m.installAsked(by, in, entityIDs, backup, who...)
}

// installAsked is install for a home that was read, and asked, already.
func (m *Manager) installAsked(by origin, in Instance, entityIDs []string, backup bool, who ...string) error {
	id := in.ID
	if len(entityIDs) == 0 {
		return errors.New("select at least one update")
	}
	m.mu.Lock()
	l := m.getLive(id)
	var err error
	if why := canInstall(in, l); why != "" {
		err = errors.New(why)
	} else if backup && l.denies(proto.DeniedBackup) {
		err = errors.New(ownerDenies(in, "making a backup") + ". Switch Back up first off to install without one")
	} else if entityIDs, err = listedUpdates(in, l, entityIDs); err == nil {
		l.installing++ // so no restart, backup or other update starts while this is asked
	}
	m.mu.Unlock()
	if err != nil {
		return err
	}
	defer func() {
		m.mu.Lock()
		l.installing--
		m.mu.Unlock()
	}()
	run := randomToken(9)
	var direct *ha.Client
	if in.Mode == "direct" {
		if direct, err = m.directClient(in); err != nil {
			return outside(err)
		}
	} else if _, err := m.call(id, proto.Request{Op: proto.OpInstall, EntityIDs: entityIDs, Backup: backup, Run: run}, 30*time.Second); err != nil {
		return outside(err)
	}
	m.mu.Lock()
	l.updating, l.updChecks, l.updFrom = time.Now().UTC(), 0, map[string]ha.Update{}
	l.updQuiet, l.outcome, l.followedOut = time.Time{}, nil, false
	l.updRun, l.updRunning, l.updFailed = run, "", nil
	l.upd, l.updBackup, l.updHad, l.updWiped = by, backup, nil, m.wiped[id]
	if st := l.backupStatus; st != nil {
		l.updHad = map[string]bool{}
		for _, b := range st.Backup.Backups {
			l.updHad[b.ID] = true
		}
	}
	for _, eid := range entityIDs {
		from := ha.Update{EntityID: eid, Title: eid}
		if l.status != nil {
			for _, u := range l.status.Updates {
				if u.EntityID == eid {
					from = u
				}
			}
		}
		l.updFrom[eid] = from
	}
	if !l.following {
		l.following = true
		go m.follow(id)
	}
	m.mu.Unlock()
	if direct != nil {
		go m.installDirect(by, direct, in, run, entityIDs, backup)
	}
	what := "update"
	if len(entityIDs) > 1 {
		what = "updates"
	}
	note := ""
	if backup {
		note = ", backup first"
	}
	e := Event{Level: "info", Instance: in.Name, InstID: id, Text: "Started " + itoa(len(entityIDs)) + " " + what + note}
	if len(who) == 3 {
		e.User, e.UserID, e.IP = who[0], who[1], who[2]
	}
	m.addEvent(by.file(e))
	return nil
}

// failureEvents are the lines about the updates that were not installed.
func failureEvents(in Instance, o outcome, noReason string) (out []Event) {
	for _, line := range notUpdatedLines(o.Errors, noReason) {
		out = append(out, o.by.file(Event{Level: "warning", Instance: in.Name, InstID: in.ID, Text: line, Kind: kindUpdateDone}))
	}
	return out
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
