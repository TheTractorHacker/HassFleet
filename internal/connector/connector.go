// Package connector is the part that runs next to one Home Assistant. It dials
// out to the HassFleet manager and answers only the operations in package
// proto. What reaches further, copying backups and opening Home Assistant in
// the browser, works only when the owner of the instance switched it on here.
package connector

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hashicorp/yamux"

	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
	"github.com/TheTractorHacker/HassFleet/internal/wsconn"
)

// ErrKeyRejected means the connection key itself was refused; retrying with
// the same key will not help.
var ErrKeyRejected = errors.New("connection key rejected")

type state struct {
	InstanceID string `json:"instance_id"`
	Code       string `json:"code"` // the enrollment code this token came from
	Token      string `json:"token"`
}

// Connector holds one connector's configuration.
type Connector struct {
	Key       enroll.Key
	Client    *ha.Client
	Mode      string // "app" or "docker"
	StatePath string
	Version   string
	// RootCAs checks the certificate of a web proxy; nil uses the system's.
	RootCAs *x509.CertPool
	// AllowBackupCopies lets the manager download backups. The owner of the
	// instance switches it on in the connector's own configuration, so a
	// manager cannot.
	AllowBackupCopies bool
	// AllowOpening lets people open this Home Assistant through the manager,
	// switched on in the same place. See open.go.
	AllowOpening bool
	// The owner can also switch these off there, so a manager cannot do
	// them. Allowed unless set.
	NoRestart, NoInstall, NoNotify, NoBackup bool

	mu         sync.Mutex
	installing bool
	report     *proto.InstallReport // of the last installation, see OpStatus
	openOnce   sync.Once
	opener     *opener
}

// Run keeps the connection to the manager up until ctx ends or the key is
// rejected.
func (c *Connector) Run(ctx context.Context) error {
	backoff := 2 * time.Second
	for ctx.Err() == nil {
		start := time.Now()
		err := c.RunOnce(ctx)
		if errors.Is(err, ErrKeyRejected) {
			return err
		}
		log.Printf("disconnected: %v", err)
		if time.Since(start) > time.Minute {
			backoff = 2 * time.Second
		}
		select {
		case <-ctx.Done():
		case <-time.After(backoff):
		}
		if backoff < 60*time.Second {
			backoff *= 2
		}
	}
	return ctx.Err()
}

func (c *Connector) loadState() state {
	var s state
	if raw, err := os.ReadFile(c.StatePath); err == nil {
		_ = json.Unmarshal(raw, &s)
	}
	return s
}

func (c *Connector) saveState(s state) error {
	raw, _ := json.MarshalIndent(s, "", "  ")
	tmp := c.StatePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, c.StatePath)
}

// webURL gives the WebSocket address when the key names a web address, which
// means the manager is behind a web proxy.
func webURL(address string) (string, bool) {
	if host, ok := strings.CutPrefix(address, "https://"); ok {
		return "wss://" + host + wsconn.Path, true
	}
	// Plain HTTP is as safe: what matters is encrypted inside.
	if host, ok := strings.CutPrefix(address, "http://"); ok {
		return "ws://" + host + wsconn.Path, true
	}
	return "", false
}

// dial connects to the manager: to its connector port, or through a web proxy
// to its dashboard port. Either way the connector talks TLS with the manager
// itself and accepts only the certificate its key names.
func (c *Connector) dial(ctx context.Context) (net.Conn, error) {
	pinned := enroll.PinnedTLS(c.Key.Fingerprint)
	netDialer := &net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}
	address, web := webURL(c.Key.Address)
	if !web {
		return (&tls.Dialer{NetDialer: netDialer, Config: pinned}).DialContext(ctx, "tcp", c.Key.Address)
	}
	dialer := &websocket.Dialer{
		HandshakeTimeout: 15 * time.Second,
		Proxy:            http.ProxyFromEnvironment,
		NetDialContext:   netDialer.DialContext,
		// The proxy's certificate is checked like any web site's.
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: c.RootCAs},
	}
	// Named, since web proxies may turn away unnamed programs as bots.
	ws, resp, err := dialer.DialContext(ctx, address, http.Header{"User-Agent": {"HassFleet-Connector/" + c.Version}})
	if err != nil {
		if resp != nil {
			return nil, fmt.Errorf("%s answered %s instead of connecting; check that it leads to HassFleet's dashboard: %w", c.Key.Address, resp.Status, err)
		}
		return nil, err
	}
	conn := tls.Client(wsconn.New(ws, ws.RemoteAddr()), pinned)
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if err := conn.HandshakeContext(ctx); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

// RunOnce connects, authenticates and serves requests until the link drops.
func (c *Connector) RunOnce(ctx context.Context) error {
	conn, err := c.dial(ctx)
	if err != nil {
		return err
	}
	sess, err := yamux.Client(conn, yamux.DefaultConfig())
	if err != nil {
		conn.Close()
		return err
	}
	defer sess.Close()
	go func() {
		select {
		case <-ctx.Done():
			sess.Close()
		case <-sess.CloseChan():
		}
	}()

	st := c.loadState()
	hello := proto.Hello{
		Protocol: proto.ProtocolVersion, Version: c.Version,
		InstanceID: c.Key.InstanceID, Mode: c.Mode, BackupCopies: c.AllowBackupCopies, Opening: c.AllowOpening,
		Denied: c.denied(),
	}
	hello.Hostname, _ = os.Hostname()
	// A new key (different code or instance) means enrolling again.
	if st.Token != "" && st.InstanceID == c.Key.InstanceID && st.Code == c.Key.Code {
		hello.Token = st.Token
	} else {
		hello.Code = c.Key.Code
	}

	auth, err := sess.Open()
	if err != nil {
		return err
	}
	_ = auth.SetDeadline(time.Now().Add(20 * time.Second))
	if err := proto.Write(auth, hello); err != nil {
		return err
	}
	var w proto.Welcome
	if err := proto.Read(auth, &w); err != nil {
		return fmt.Errorf("no answer from the manager (its log may say why): %w", err)
	}
	auth.Close()
	if !w.OK {
		if w.Reason == proto.ReasonVersion {
			return errors.New(w.Error)
		}
		if hello.Code != "" {
			return errors.Join(ErrKeyRejected, errors.New(w.Error+" (create a new key in HassFleet: Add instance or New connection key)"))
		}
		// Only a revoked token is thrown away: any other refusal may pass,
		// and the key's code works only once.
		if !revoked(w) {
			return errors.New("manager refused the connection: " + w.Error)
		}
		// The next attempt uses the key's code.
		_ = os.Remove(c.StatePath)
		return errors.New("manager rejected the stored token: " + w.Error)
	}
	if w.Token != "" {
		if err := c.saveState(state{InstanceID: c.Key.InstanceID, Code: c.Key.Code, Token: w.Token}); err != nil {
			return err
		}
		log.Printf("enrolled as %q", w.Name)
	}
	log.Printf("connected to manager at %s as %q", c.Key.Address, w.Name)

	for {
		stream, err := sess.Accept()
		if err != nil {
			return err
		}
		go c.handle(stream)
	}
}

// revoked tells whether a refusal means the stored token is gone for good.
// Older managers say so only in words.
func revoked(w proto.Welcome) bool {
	return w.Reason == proto.ReasonRevoked ||
		w.Error == "token revoked; create a new connection key" ||
		w.Error == "unknown instance (was it removed?)"
}

func (c *Connector) handle(stream net.Conn) {
	taken := false
	defer func() {
		if !taken {
			stream.Close()
		}
	}()
	_ = stream.SetDeadline(time.Now().Add(2 * time.Minute))
	var req proto.Request
	if err := proto.Read(stream, &req); err != nil {
		return
	}
	switch req.Op {
	case proto.OpBackup:
		_ = stream.SetDeadline(time.Now().Add(backupWait + time.Minute))
	case proto.OpBackupDownload:
		_ = stream.SetDeadline(time.Now().Add(downloadWait))
		c.sendBackup(stream, req)
		return
	case proto.OpOpen:
		taken = c.takeOpen(stream)
		return
	}
	_ = proto.Write(stream, c.serve(req))
}

// How long a backup and a download may take.
const (
	backupWait   = 60 * time.Minute
	downloadWait = 6 * time.Hour
)

// maxFailed bounds the report on an installation.
const maxFailed = 200

// installStep keeps what Install says for the manager to read.
func (c *Connector) installStep(running string, failed *ha.InstallFailure) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.report == nil {
		return
	}
	c.report.Running = running
	if failed != nil && len(c.report.Failed) < maxFailed {
		c.report.Failed = append(c.report.Failed, *failed)
	}
}

// installReport is a copy of the report, to send.
func (c *Connector) installReport() *proto.InstallReport {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.report == nil {
		return nil
	}
	r := *c.report
	r.Failed = slices.Clone(r.Failed)
	return &r
}

// sendBackup answers OpBackupDownload: a Response, then the backup itself.
func (c *Connector) sendBackup(stream net.Conn, req proto.Request) {
	if !c.AllowBackupCopies {
		_ = proto.Write(stream, proto.Response{Error: errCopiesOff})
		return
	}
	if !ha.ValidBackupRef(req.BackupID, req.Agent) {
		_ = proto.Write(stream, proto.Response{Error: "unknown backup"})
		return
	}
	log.Printf("sending backup %s to the manager", req.BackupID)
	// The answer goes out with the first bytes, so a refusal from Home
	// Assistant can still be told.
	w := &startWriter{stream: stream}
	ctx, cancel := context.WithTimeout(context.Background(), downloadWait)
	defer cancel()
	n, err := c.Client.DownloadBackup(ctx, req.BackupID, req.Agent, w)
	if err != nil {
		if !w.started {
			_ = proto.Write(stream, proto.Response{Error: err.Error()})
		}
		log.Printf("sending backup %s: %v", req.BackupID, err)
		return
	}
	if !w.started {
		_ = proto.Write(stream, proto.Response{OK: true})
	}
	log.Printf("sent backup %s (%d bytes)", req.BackupID, n)
}

// errCopiesOff is the answer when the owner did not allow backup copies.
const errCopiesOff = "copying backups is switched off in the HassFleet Connector on this instance"

// startWriter writes the OK answer before the first bytes of the backup.
type startWriter struct {
	stream  net.Conn
	started bool
}

func (w *startWriter) Write(p []byte) (int, error) {
	if !w.started {
		w.started = true
		if err := proto.Write(w.stream, proto.Response{OK: true}); err != nil {
			return 0, err
		}
	}
	return w.stream.Write(p)
}

// denied lists what the owner switched off.
func (c *Connector) denied() []string {
	var out []string
	for _, d := range []struct {
		off  bool
		name string
	}{{c.NoRestart, proto.DeniedRestart}, {c.NoInstall, proto.DeniedInstall}, {c.NoNotify, proto.DeniedNotify}, {c.NoBackup, proto.DeniedBackup}} {
		if d.off {
			out = append(out, d.name)
		}
	}
	return out
}

// refused says why the owner's settings do not allow req, or "".
func (c *Connector) refused(req proto.Request) string {
	const off = " is switched off in the HassFleet Connector on this instance"
	switch {
	case req.Op == proto.OpRestart && c.NoRestart:
		return "restarting" + off
	case (req.Op == proto.OpInstall || req.Op == proto.OpSkip || req.Op == proto.OpAcceptMarketplace) && c.NoInstall:
		return "installing updates" + off
	case req.Op == proto.OpInstall && req.Backup && c.NoBackup:
		return "making a backup" + off + "; install the update with Back up first off"
	case req.Op == proto.OpNotify && c.NoNotify:
		return "sending notifications" + off
	case req.Op == proto.OpBackup && c.NoBackup:
		return "making a backup" + off
	}
	return ""
}

func (c *Connector) serve(req proto.Request) proto.Response {
	if why := c.refused(req); why != "" {
		log.Printf("refused: %s", why)
		return proto.Response{Error: why}
	}
	switch req.Op {
	case proto.OpPing:
		return proto.Response{OK: true}
	case proto.OpStatus:
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		st, err := c.Client.Status(ctx)
		if err != nil {
			return proto.Response{Error: err.Error()}
		}
		return proto.Response{OK: true, Status: st, Install: c.installReport()}
	case proto.OpProgress:
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		list, err := c.Client.Progress(ctx)
		if err != nil {
			return proto.Response{Error: err.Error()}
		}
		return proto.Response{OK: true, Progress: list, Install: c.installReport()}
	case proto.OpInstall:
		c.mu.Lock()
		if c.installing {
			c.mu.Unlock()
			return proto.Response{Error: "an update is already running on this instance"}
		}
		c.installing = true
		c.report = &proto.InstallReport{Run: req.Run}
		c.mu.Unlock()
		ids, backup := req.EntityIDs, req.Backup
		go func() {
			defer func() { c.mu.Lock(); c.installing = false; c.mu.Unlock() }()
			log.Printf("installing %v (backup first: %v)", ids, backup)
			if err := c.Client.Install(context.Background(), ids, backup, c.installStep); err != nil {
				log.Printf("install: %v", err)
				return
			}
			log.Printf("install finished")
		}()
		return proto.Response{OK: true}
	case proto.OpNotifyServices:
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		list, err := c.Client.NotifyServices(ctx)
		if err != nil {
			return proto.Response{Error: err.Error()}
		}
		return proto.Response{OK: true, Services: list}
	case proto.OpNotify:
		// Only notify.<service>, with a bounded title and message.
		if len(req.Title) > 200 || len(req.Message) > 4000 {
			return proto.Response{Error: "message too long"}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.Client.Notify(ctx, req.Service, req.Title, req.Message); err != nil {
			return proto.Response{Error: err.Error()}
		}
		return proto.Response{OK: true}
	case proto.OpCheckUpdates:
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()
		if err := c.Client.CheckUpdates(ctx); err != nil {
			return proto.Response{Error: err.Error()}
		}
		return proto.Response{OK: true}
	case proto.OpRestart:
		if !ha.ValidRestart(req.Restart) {
			return proto.Response{Error: "unknown kind of restart"}
		}
		log.Printf("restarting: %s", req.Restart)
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		if err := c.Client.Restart(ctx, req.Restart); err != nil {
			return proto.Response{Error: err.Error()}
		}
		return proto.Response{OK: true}
	case proto.OpLogs:
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		logs, err := c.Client.Logs(ctx)
		if err != nil {
			return proto.Response{Error: err.Error()}
		}
		return proto.Response{OK: true, Logs: logs}
	case proto.OpBackup:
		if !ha.ValidBackup(req.BackupKind) {
			return proto.Response{Error: "unknown kind of backup"}
		}
		log.Printf("making a backup: %s", req.BackupKind)
		ctx, cancel := context.WithTimeout(context.Background(), backupWait)
		defer cancel()
		b, err := c.Client.Backup(ctx, req.BackupKind)
		if err != nil {
			log.Printf("backup: %v", err)
			return proto.Response{Error: err.Error()}
		}
		log.Printf("backup %s made", b.ID)
		return proto.Response{OK: true, Backup: b}
	case proto.OpAcceptMarketplace:
		log.Printf("accepting the Marketplace warning, asked by a person in HassFleet")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.Client.AcceptMarketplace(ctx); err != nil {
			log.Printf("Marketplace warning: %v", err)
			return proto.Response{Error: err.Error()}
		}
		return proto.Response{OK: true}
	case proto.OpSkip:
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.Client.Skip(ctx, req.EntityIDs); err != nil {
			return proto.Response{Error: err.Error()}
		}
		return proto.Response{OK: true}
	}
	// Anything not listed above is refused: this is the allowlist.
	return proto.Response{Error: "operation not allowed"}
}
