package manager

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/enroll"
)

// Instance is one Home Assistant the manager looks after.
type Instance struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Mode        string    `json:"mode"` // app, docker, direct
	Created     time.Time `json:"created"`
	Enrolled    bool      `json:"enrolled"`
	TokenHash   string    `json:"token_hash,omitempty"`
	CodeHash    string    `json:"code_hash,omitempty"`
	CodeExpires time.Time `json:"code_expires,omitempty"`
	CodeBy      string    `json:"code_by,omitempty"`   // the user who made that code
	URL         string    `json:"url,omitempty"`       // direct mode
	EncToken    string    `json:"enc_token,omitempty"` // direct mode, AES-GCM
	Group       string    `json:"group,omitempty"`     // Group.ID
	// GroupSince is when it joined that customer: what is known from before
	// is not the customer's to see.
	GroupSince *time.Time `json:"group_since,omitempty"`
	// OpenURL is the address people use to open this Home Assistant, set
	// by hand when HassFleet cannot tell.
	OpenURL string `json:"open_url,omitempty"`
	// CopyBackups keeps a copy of each new backup in HassFleet.
	CopyBackups bool `json:"copy_backups,omitempty"`
	// Opening Home Assistant through HassFleet, see open.go: whether it is
	// on and since when, and the first part of the instance's address there.
	OpenOn    bool       `json:"open_on,omitempty"`
	OpenSince *time.Time `json:"open_since,omitempty"`
	OpenName  string     `json:"open_name,omitempty"`
	// Former are the customers it was with before, oldest first. What is
	// from then stays theirs, see tenancy.go.
	Former []Former `json:"former,omitempty"`
	// BackupFailed is which reason the last backup failed for, as last listed,
	// and between when that happened. Home Assistant does not say when, so it
	// is kept for the next start.
	BackupFailed *backupFailed `json:"backup_failed,omitempty"`
	// Guard: the direct address was entered since HassFleet checks them, so
	// it may not lead back to HassFleet's machine, see direct.go. Addresses
	// saved before keep working as they did.
	Guard bool `json:"guard_address,omitempty"`
}

// backupFailed: see Instance.BackupFailed; From and Seen are live.failFrom and
// failSeen. Sum is of the reason, see reasonSum: its words may name what was a
// former customer's, and are not kept.
type backupFailed struct {
	Sum  string    `json:"sum"`
	From time.Time `json:"from,omitzero"`
	Seen time.Time `json:"seen"`
}

// reasonSum tells one reason from another without keeping it.
func reasonSum(why string) string {
	sum := sha256.Sum256([]byte(why))
	return hex.EncodeToString(sum[:])
}

// Data is everything persisted in hassfleet.json.
type Data struct {
	SetupDone     bool    `json:"setup_done"`
	SetupStep     int     `json:"setup_step"`
	AdminUser     string  `json:"admin_user,omitempty"` // before 0.2.0
	AdminHash     string  `json:"admin_hash,omitempty"` // before 0.2.0
	Users         []*User `json:"users,omitempty"`
	PublicAddress string  `json:"public_address,omitempty"`
	PollSeconds   int     `json:"poll_seconds"`
	BackupDays    int     `json:"backup_days"`
	KeepCopies    int     `json:"keep_copies"`
	// Limits, see limits.go; 0 or left out means the default.
	CopyGBHome        int  `json:"copy_gb_home,omitempty"`
	CopyGBCustomer    int  `json:"copy_gb_customer,omitempty"`
	HomesPerCustomer  *int `json:"homes_per_customer,omitempty"`
	DirectPerCustomer *int `json:"direct_per_customer,omitempty"`
	// EncryptedCopiesOnly refuses to keep backups that are not encrypted.
	EncryptedCopiesOnly bool `json:"encrypted_copies_only,omitempty"`
	// RequireHTTPS refuses the dashboard over plain HTTP, see https.go.
	RequireHTTPS bool   `json:"require_https,omitempty"`
	TimeZone     string `json:"time_zone,omitempty"`   // of the weekly summary and the days in the history
	OpenDomain   string `json:"open_domain,omitempty"` // instances open at <name>.<this>
	// OpenTidyCookies removes cookies for all of OpenDomain that a browser
	// sends to one home, see open.go.
	OpenTidyCookies bool            `json:"open_tidy_cookies,omitempty"`
	SelfBackupAt    *time.Time      `json:"self_backup_at,omitempty"` // when HassFleet's own backup was last downloaded
	Notify          *NotifySettings `json:"notify,omitempty"`
	Instances       []*Instance     `json:"instances"`
	RetiredNames    []string        `json:"retired_names,omitempty"` // open names of removed instances
	Groups          []*Group        `json:"groups,omitempty"`
	Invites         []*Invite       `json:"invites,omitempty"`
	SSO             *SSOSettings    `json:"sso,omitempty"`
}

// SSOSettings is how people sign in through an identity provider. Customers
// have their sign-in group checked against it, and the sign-in page is told
// its name.
type SSOSettings struct {
	Enabled    bool   `json:"enabled"`
	Label      string `json:"label,omitempty"`       // on the sign-in button
	AdminGroup string `json:"admin_group,omitempty"` // whose members are admins
	// The provider and HassFleet's client there, see sso.go.
	Issuer      string   `json:"issuer,omitempty"`
	ClientID    string   `json:"client_id,omitempty"`
	EncSecret   string   `json:"enc_secret,omitempty"`   // the client secret, AES-GCM
	GroupsClaim string   `json:"groups_claim,omitempty"` // "groups" when empty
	ExtraScopes []string `json:"extra_scopes,omitempty"`
	// BaseURL is HassFleet's address as people use it: the provider sends
	// them back below it. It is never taken from a request.
	BaseURL string `json:"base_url,omitempty"`
}

// Store guards Data and writes it atomically.
type Store struct {
	mu   sync.Mutex
	path string
	d    Data
	gcm  atomic.Pointer[cipher.AEAD] // seals tokens; replaced by a restore
	key  atomic.Pointer[[]byte]      // the key of gcm, for HassFleet's own backup
}

func openStore(dir string) (*Store, error) { return openStoreKey(dir, "") }

// openStoreKey is openStore with the key from keyFile when one is named.
func openStoreKey(dir, keyFile string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, "hassfleet.json")}
	if raw, err := os.ReadFile(s.path); err == nil {
		if err := json.Unmarshal(raw, &s.d); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	s.d.normalize()
	key, err := secretKey(dir, keyFile)
	if err != nil {
		return nil, err
	}
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	s.gcm.Store(&gcm)
	s.key.Store(&key)
	if keyFile != "" {
		if err := s.checkKey(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// normalize fills in defaults and moves data from older versions.
func (d *Data) normalize() {
	if d.PollSeconds == 0 {
		d.PollSeconds = 120
	}
	if d.BackupDays == 0 {
		d.BackupDays = 7
	}
	if d.KeepCopies == 0 {
		d.KeepCopies = 3
	}
	// 0.2.0 moved the single admin into the user list; it sets up
	// two-factor sign-in at its next login.
	if d.AdminHash != "" && len(d.Users) == 0 {
		d.Users = []*User{newUser(d.AdminUser, d.AdminHash, "admin")}
		d.AdminUser, d.AdminHash = "", ""
	}
	// Names from before control characters were taken out of them.
	for _, in := range d.Instances {
		in.Name = cleanName(in.Name)
		// Data of an older version does not say since when an instance is in
		// its group, and it may have been in another one before: from now.
		if in.Group == "" {
			in.GroupSince = nil
		} else if in.GroupSince == nil {
			now := time.Now().UTC()
			in.GroupSince = &now
		}
	}
	for _, g := range d.Groups {
		g.Name = cleanName(g.Name)
	}
	// Invite and reset links of before ByID only name who made them. An
	// account newer than the link only took over the name.
	for _, iv := range d.Invites {
		if iv.ByID != "" {
			continue
		}
		if by := d.userByName(iv.By); by != nil && !by.Created.After(iv.Created) {
			iv.ByID = by.ID
		}
	}
}

// replace puts restored data in the place of a store without accounts.
// before runs first, with the store locked.
func (s *Store) replace(d Data, key []byte, before func() error) error {
	gcm, err := newGCM(key)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.d.Users) > 0 {
		return errors.New("an account already exists; log in instead")
	}
	if err := before(); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(&d, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(s.path, raw); err != nil {
		return err
	}
	s.d = d
	s.gcm.Store(&gcm)
	s.key.Store(&key)
	return nil
}

// View runs fn with the data locked, read only.
func (s *Store) View(fn func(d *Data)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.d)
}

// Update runs fn with the data locked and saves when fn returns nil. When
// saving fails the data is put back as it was, so that nothing is in effect
// that would be gone after a restart.
func (s *Store) Update(fn func(d *Data) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	before, err := json.Marshal(&s.d)
	if err != nil {
		return err
	}
	if err := fn(&s.d); err != nil {
		return err
	}
	if err := s.save(); err != nil {
		var old Data
		if uerr := json.Unmarshal(before, &old); uerr != nil {
			return errors.Join(err, uerr)
		}
		s.d = old
		return err
	}
	return nil
}

// UpdateKeep is Update for using something up, such as a one-time code: the
// change stays in memory when it cannot be saved, so it is not used twice.
func (s *Store) UpdateKeep(fn func(d *Data) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := fn(&s.d); err != nil {
		return err
	}
	return s.save()
}

// save writes the data. Call with s.mu held.
func (s *Store) save() error {
	raw, err := json.MarshalIndent(&s.d, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(s.path, raw)
}

func (d *Data) instance(id string) *Instance {
	for _, in := range d.Instances {
		if in.ID == id {
			return in
		}
	}
	return nil
}

func (s *Store) seal(plain string) string {
	gcm := *s.gcm.Load()
	nonce := make([]byte, gcm.NonceSize())
	_, _ = rand.Read(nonce)
	return base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(plain), nil))
}

func (s *Store) open(sealed string) (string, error) {
	gcm := *s.gcm.Load()
	raw, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil || len(raw) < gcm.NonceSize() {
		return "", errors.New("stored token is damaged")
	}
	n := gcm.NonceSize()
	out, err := gcm.Open(nil, raw[:n], raw[n:], nil)
	return string(out), err
}

func randomToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

func loadOrCreateFile(path string, gen func() ([]byte, error)) ([]byte, error) {
	if b, err := os.ReadFile(path); err == nil {
		return b, nil
	}
	b, err := gen()
	if err != nil {
		return nil, err
	}
	return b, os.WriteFile(path, b, 0o600)
}

// loadOrCreateCert returns the control port certificate and its fingerprint.
// The certificate is self-signed; connectors pin its fingerprint.
func loadOrCreateCert(dir string) (tls.Certificate, string, error) {
	certPath, keyPath := filepath.Join(dir, "control-cert.pem"), filepath.Join(dir, "control-key.pem")
	if c, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil && len(c.Certificate) > 0 {
		return c, enroll.Fingerprint(c.Certificate[0]), nil
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "HassFleet manager"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(30, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"hassfleet"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	kder, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		return tls.Certificate{}, "", err
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kder}), 0o600); err != nil {
		return tls.Certificate{}, "", err
	}
	c, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	return c, enroll.Fingerprint(der), nil
}
