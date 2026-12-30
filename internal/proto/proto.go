// Package proto holds the messages the manager and the connectors exchange
// over the control link, and the framing used to send them.
//
// Every message is one JSON document preceded by a 4-byte big-endian length.
// The manager can only ask for the operations defined here. None of them
// controls devices or changes configuration. OpOpen passes a person's browser
// on to Home Assistant's own web interface; the connector refuses it unless
// the owner of the instance switched that on, and Home Assistant still asks
// for a login.
package proto

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/jsonlimit"
)

// ProtocolVersion is bumped when messages change incompatibly.
const ProtocolVersion = 1

const maxFrame = 8 << 20

// maxValues is the most values, such as list items, one message may hold. The
// status of a large Home Assistant has a small part of it.
const maxValues = 200_000

// MaxHello is the largest Hello a manager reads: it comes from someone who
// has not signed in yet.
const MaxHello = 4 << 10

// Operations a manager may request from a connector.
const (
	OpPing    = "ping"
	OpStatus  = "status"
	OpInstall = "install"
	// Since connector 0.5.0: list notify services, and send a message with
	// one of them. Nothing else in the notify domain or elsewhere.
	OpNotifyServices = "notify_services"
	OpNotify         = "notify"
	// Since connector 0.6.0: look for new versions now (reload the app
	// store, refresh update entities).
	OpCheckUpdates = "check_updates"
	// Since connector 0.7.0: skip the current version of updates.
	OpSkip = "skip"
	// Since connector 0.8.0: restart Home Assistant (also in safe mode) or
	// reboot the machine; Request.Restart says which.
	OpRestart = "restart"
	// Since connector 0.9.0: read the system log; make a backup and wait
	// for it (Request.BackupKind); and send a backup as Home Assistant
	// stores it (Request.BackupID and Agent). A download is answered with a
	// Response and then the backup's bytes on the same stream; the connector
	// only sends backups when its owner switched that on.
	OpLogs           = "logs"
	OpBackup         = "backup"
	OpBackupDownload = "backup_download"
	// Since connector 0.12.0: open Home Assistant's web interface. After an
	// OK Response the stream carries HTTP/1.1 requests from the manager,
	// which the connector passes on to its Home Assistant.
	OpOpen = "open"
	// Since 0.17.0:
	// read only how far the update entities are. It changes nothing.
	OpProgress = "progress"
	// Since 0.17.1: accept Home Assistant's Marketplace warning for the user
	// the connector acts as, for a person who was shown it and agreed.
	// Nothing else of the Marketplace can be asked for.
	OpAcceptMarketplace = "marketplace_accept"
)

// OpenErrorHeader is set on an answer over an OpOpen stream that comes from
// the connector instead of Home Assistant, and says what is wrong.
const OpenErrorHeader = "X-Hassfleet-Error"

// OpenNoAnswer is what a connector says there when it passed the request on and
// got no answer: Home Assistant may have acted on it. What it refuses to pass on
// is said otherwise. An older connector also says this when Home Assistant does
// not answer beforehand, which only records an opening too many.
const OpenNoAnswer = "Home Assistant does not answer"

// Hello is the first message a connector sends after the TLS handshake.
// A new connector sends the one-time Code from its connection key; after
// that it authenticates with the Token the manager handed out.
type Hello struct {
	Protocol   int    `json:"protocol"`
	Version    string `json:"version"`
	InstanceID string `json:"instance_id"`
	Code       string `json:"code,omitempty"`
	Token      string `json:"token,omitempty"`
	Hostname   string `json:"hostname,omitempty"`
	Mode       string `json:"mode,omitempty"` // "app" or "docker"
	// BackupCopies is set when the connector's owner allows HassFleet to
	// copy backups (since 0.9.0).
	BackupCopies bool `json:"backup_copies,omitempty"`
	// Opening is set when the owner allows people to open Home Assistant
	// through HassFleet (since 0.12.0).
	Opening bool `json:"opening,omitempty"`
	// Denied is what the owner switched off in the connector: Denied…
	// below. The connector refuses it itself; this only lets the manager say
	// so beforehand. Older managers ignore it.
	Denied []string `json:"denied,omitempty"`
}

// What the owner of an instance can switch off in the connector. All of it is
// allowed until they do.
const (
	DeniedRestart = "restart" // restart, safe mode and reboot
	DeniedInstall = "install" // install and skip updates
	DeniedNotify  = "notify"  // send messages through its notify services
	DeniedBackup  = "backup"  // make a backup
)

// Welcome is the manager's answer to Hello.
type Welcome struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	Name  string `json:"name,omitempty"`
	// Token is only set on first enrollment; the connector must store it.
	Token string `json:"token,omitempty"`
	// Reason says what sort of refusal Error is, when the connector acts on
	// it: ReasonRevoked or ReasonVersion. Older managers leave it empty.
	Reason string `json:"reason,omitempty"`
}

// Values of Welcome.Reason.
const (
	// ReasonRevoked: the stored token is no good and never will be again.
	ReasonRevoked = "revoked"
	// ReasonVersion: the two do not speak the same protocol. Nothing is
	// wrong with the key or the token.
	ReasonVersion = "version"
)

// Request is sent by the manager on a new stream.
type Request struct {
	Op        string   `json:"op"`
	EntityIDs []string `json:"entity_ids,omitempty"`
	Backup    bool     `json:"backup,omitempty"`
	Service   string   `json:"service,omitempty"` // OpNotify: notify service name
	Title     string   `json:"title,omitempty"`
	Message   string   `json:"message,omitempty"`
	Restart   string   `json:"restart,omitempty"` // OpRestart: core, safe_mode or host
	// OpBackup: auto or core. OpBackupDownload: which backup, from where.
	BackupKind string `json:"backup_kind,omitempty"`
	BackupID   string `json:"backup_id,omitempty"`
	Agent      string `json:"agent,omitempty"`
	// OpInstall, since 0.17.1: names this installation, so that the report on
	// it is not taken for one on another.
	Run string `json:"run,omitempty"`
}

// Response answers one Request.
type Response struct {
	OK     bool       `json:"ok"`
	Error  string     `json:"error,omitempty"`
	Status *ha.Status `json:"status,omitempty"`
	// OpNotifyServices
	Services []string `json:"services,omitempty"`
	// OpLogs
	Logs []ha.LogEntry `json:"logs,omitempty"`
	// OpBackup: the backup that was made.
	Backup   *ha.BackupEntry  `json:"backup,omitempty"`
	Progress []ha.UpdateState `json:"progress,omitempty"` // OpProgress
	// OpStatus and OpProgress, since 0.17.1: how the last installation that
	// was asked for goes.
	Install *InstallReport `json:"install,omitempty"`
}

// InstallReport is what a connector tells about an installation.
type InstallReport struct {
	Run     string              `json:"run"`               // Request.Run
	Running string              `json:"running,omitempty"` // the update being asked for now
	Failed  []ha.InstallFailure `json:"failed,omitempty"`
}

// Write sends v as one length-prefixed JSON frame.
func Write(w io.Writer, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(raw) > maxFrame {
		return errors.New("proto: message too large")
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(raw)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err = w.Write(raw)
	return err
}

// Read receives one frame into v.
func Read(r io.Reader, v any) error {
	return ReadLimit(r, v, maxFrame)
}

// ReadLimit is Read for a frame of at most limit bytes.
func ReadLimit(r io.Reader, v any, limit uint32) error {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n == 0 || n > limit {
		return errors.New("proto: bad frame size")
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return err
	}
	if err := jsonlimit.Check(buf, maxValues); err != nil {
		return err
	}
	return json.Unmarshal(buf, v)
}
