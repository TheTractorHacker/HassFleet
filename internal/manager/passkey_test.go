package manager

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/go-webauthn/webauthn/webauthn"
	"golang.org/x/crypto/bcrypt"
)

// softKey is a minimal software passkey (ES256, "none" attestation).
type softKey struct {
	priv   *ecdsa.PrivateKey
	id     []byte
	handle []byte
	count  uint32
}

var b64u = base64.RawURLEncoding

func newSoftKey(t *testing.T) *softKey {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 16)
	_, _ = rand.Read(id)
	return &softKey{priv: priv, id: id}
}

func clientData(typ, challenge, origin string) []byte {
	b, _ := json.Marshal(map[string]any{"type": typ, "challenge": challenge, "origin": origin, "crossOrigin": false})
	return b
}

func authData(rpID string, flags byte, count uint32, attested []byte) []byte {
	h := sha256.Sum256([]byte(rpID))
	var c [4]byte
	binary.BigEndian.PutUint32(c[:], count)
	out := append(h[:], flags)
	out = append(out, c[:]...)
	return append(out, attested...)
}

func (k *softKey) register(t *testing.T, rpID, origin string, opts map[string]any) []byte {
	pk := opts["publicKey"].(map[string]any)
	k.handle, _ = b64u.DecodeString(pk["user"].(map[string]any)["id"].(string))
	x, y := k.priv.PublicKey.X.FillBytes(make([]byte, 32)), k.priv.PublicKey.Y.FillBytes(make([]byte, 32))
	cose, _ := cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: x, -3: y})
	attested := make([]byte, 16) // AAGUID
	var l [2]byte
	binary.BigEndian.PutUint16(l[:], uint16(len(k.id)))
	attested = append(append(append(attested, l[:]...), k.id...), cose...)
	ad := authData(rpID, 0x01|0x04|0x40, 0, attested) // user present, verified, attested data
	att, _ := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": ad})
	body, _ := json.Marshal(map[string]any{
		"id": b64u.EncodeToString(k.id), "rawId": b64u.EncodeToString(k.id), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    b64u.EncodeToString(clientData("webauthn.create", pk["challenge"].(string), origin)),
			"attestationObject": b64u.EncodeToString(att),
		},
	})
	return body
}

func (k *softKey) assert(t *testing.T, rpID, origin, challenge string, flags byte) []byte {
	k.count++
	ad := authData(rpID, flags, k.count, nil)
	cd := clientData("webauthn.get", challenge, origin)
	cdh := sha256.Sum256(cd)
	digest := sha256.Sum256(append(append([]byte{}, ad...), cdh[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, k.priv, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{
		"id": b64u.EncodeToString(k.id), "rawId": b64u.EncodeToString(k.id), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    b64u.EncodeToString(cd),
			"authenticatorData": b64u.EncodeToString(ad),
			"signature":         b64u.EncodeToString(sig),
			"userHandle":        b64u.EncodeToString(k.handle),
		},
	})
	return body
}

func TestPasskeys(t *testing.T) {
	m := newTestManager(t)
	srv := httptest.NewServer(m.Handler())
	defer srv.Close()

	// A signed-in user with a password and an authenticator.
	hash, _ := bcrypt.GenerateFromPassword([]byte("pw-123456789"), bcrypt.MinCost)
	secret := []byte("0123456789abcdefghij")
	u := newUser("admin", string(hash), "admin")
	u.TOTPSecret = m.store.seal(string(secret))
	_ = m.store.Update(func(d *Data) error { d.Users = append(d.Users, u); return nil })
	cookie := cookieSecure + "=" + testSession(m, u.ID, stateFull, "127.0.0.1")
	step := time.Now().Unix() / 30

	const rp, origin = "hf.example.test", "https://hf.example.test"
	call := func(method, path, host string, https bool, body []byte, cookie string) (*http.Response, map[string]any) {
		req, _ := http.NewRequest(method, srv.URL+path, bytes.NewReader(body))
		req.Host = host
		req.Header.Set("X-HassFleet", "1")
		req.Header.Set("Content-Type", "application/json")
		if https {
			req.Header.Set("X-Forwarded-Proto", "https")
		}
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp, out
	}
	stepUp := func(s int64) []byte {
		b, _ := json.Marshal(map[string]string{"password": "pw-123456789", "code": totpAt(secret, s)})
		return b
	}

	// Plain HTTP on a LAN address: refused.
	if r, _ := call("POST", "/api/passkeys/begin", "192.168.1.20:8080", false, stepUp(step), cookie); r.StatusCode != 400 {
		t.Fatalf("passkey over plain http: %d", r.StatusCode)
	}
	// Without the right password and code: refused.
	bad, _ := json.Marshal(map[string]string{"password": "wrong", "code": totpAt(secret, step)})
	if r, _ := call("POST", "/api/passkeys/begin", rp, true, bad, cookie); r.StatusCode != 403 {
		t.Fatalf("passkey without step-up: %d", r.StatusCode)
	}

	key := newSoftKey(t)
	r, opts := call("POST", "/api/passkeys/begin", rp, true, stepUp(step), cookie)
	if r.StatusCode != 200 {
		t.Fatalf("register begin: %d %v", r.StatusCode, opts)
	}
	if sel := opts["publicKey"].(map[string]any)["authenticatorSelection"].(map[string]any); sel["userVerification"] != "required" || sel["residentKey"] != "required" {
		t.Fatalf("registration must require user verification and a discoverable key: %v", sel)
	}
	if r, out := call("POST", "/api/passkeys/finish?name=Laptop", rp, true, key.register(t, rp, origin, opts), cookie); r.StatusCode != 200 {
		t.Fatalf("register finish: %d %v", r.StatusCode, out)
	}

	last := "" // the challenge the last login used
	login := func(host, orig string, flags byte, cookie ...string) (*http.Response, []byte) {
		r, begin := call("POST", "/api/login/passkey/begin", host, true, nil, "")
		if r.StatusCode != 200 {
			t.Fatalf("login begin: %d %v", r.StatusCode, begin)
		}
		ch := begin["options"].(map[string]any)["publicKey"].(map[string]any)["challenge"].(string)
		body := key.assert(t, rp, orig, ch, flags)
		// Others asking for challenges in between change nothing.
		for i := 0; i < 25; i++ {
			call("POST", "/api/login/passkey/begin", host, true, nil, "")
		}
		last = begin["token"].(string)
		resp, _ := call("POST", "/api/login/passkey/finish?token="+last, host, true, body, strings.Join(cookie, ""))
		return resp, body
	}

	// Signed by the key but collected on another site: refused.
	if r, _ := login(rp, "https://evil.example.test", 0x05); r.StatusCode != 401 {
		t.Fatalf("assertion from another origin accepted: %d", r.StatusCode)
	}
	// Without user verification (no PIN/biometrics): refused.
	if r, _ := login(rp, origin, 0x01); r.StatusCode != 401 {
		t.Fatalf("assertion without user verification accepted: %d", r.StatusCode)
	}
	// The real thing works and gives a full session. An instance opened from
	// the session it replaces now belongs to the new one.
	before := cookieSecure + "=" + testSession(m, u.ID, stateFull, "127.0.0.1")
	opened := &openSession{user: u.ID, parent: strings.TrimPrefix(before, cookieSecure+"="), end: func() {}}
	m.opener.byKey["x"] = opened
	r, body := login(rp, origin, 0x05, before)
	if r.StatusCode != 200 {
		t.Fatalf("passkey login: %d", r.StatusCode)
	}
	var session string
	for _, c := range r.Cookies() {
		if c.Value != "" {
			session = c.Name + "=" + c.Value
		}
	}
	if !strings.HasPrefix(session, cookieSecure+"=") {
		t.Fatalf("session over https must use the __Host- cookie: %q", session)
	}
	m.opener.mu.Lock()
	if opened.parent != strings.TrimPrefix(session, cookieSecure+"=") {
		t.Error("the opened instance was not handed to the new session")
	}
	delete(m.opener.byKey, "x")
	m.opener.mu.Unlock()
	if r, _ := call("GET", "/api/instances", rp, true, nil, session); r.StatusCode != 200 {
		t.Fatalf("session after passkey login: %d", r.StatusCode)
	}
	// The challenge and its response work once.
	if r, _ := call("POST", "/api/login/passkey/finish?token="+last, rp, true, body, ""); r.StatusCode != 400 {
		t.Fatalf("challenge used twice: %d", r.StatusCode)
	}
	// The same response cannot be replayed.
	r2, begin := call("POST", "/api/login/passkey/begin", rp, true, nil, "")
	_ = r2
	if r, _ := call("POST", "/api/login/passkey/finish?token="+begin["token"].(string), rp, true, body, ""); r.StatusCode != 401 {
		t.Fatalf("replayed assertion accepted: %d", r.StatusCode)
	}

	// It also confirms a download, for the session that used it.
	_ = m.store.Update(func(d *Data) error {
		d.Instances = append(d.Instances, &Instance{ID: "h", Name: "Thuis", Mode: "app"})
		return nil
	})
	_ = os.MkdirAll(m.copyDir("h"), 0o700)
	_ = os.WriteFile(filepath.Join(m.copyDir("h"), "abc.tar"), []byte("secret"), 0o600)
	m.mu.Lock()
	m.copies["h"] = []Copy{{ID: "abc"}}
	m.mu.Unlock()
	if r, out := call("GET", "/api/instances/h/copies/abc", rp, true, nil, session); r.StatusCode != 403 || out["confirm"] != true {
		t.Fatalf("download before confirming: %d %v", r.StatusCode, out)
	}
	confirm := func(flags byte) int {
		r, begin := call("POST", "/api/security/confirm/passkey/begin", rp, true, nil, session)
		if r.StatusCode != 200 {
			t.Fatalf("confirm begin: %d %v", r.StatusCode, begin)
		}
		ch := begin["publicKey"].(map[string]any)["challenge"].(string)
		r, _ = call("POST", "/api/security/confirm/passkey/finish", rp, true, key.assert(t, rp, origin, ch, flags), session)
		return r.StatusCode
	}
	if code := confirm(0x01); code != 403 {
		t.Fatalf("confirmed without user verification: %d", code)
	}
	if code := confirm(0x05); code != 200 {
		t.Fatalf("confirm with a passkey: %d", code)
	}
	if r, _ := call("GET", "/api/instances/h/copies/abc", rp, true, nil, session); r.StatusCode != 200 {
		t.Fatalf("download after confirming: %d", r.StatusCode)
	}

	// A counter that goes backwards can be tried over and over: the security
	// log gets one line of it.
	count := key.count
	for range 3 {
		key.count = 0
		if r, _ := login(rp, origin, 0x05); r.StatusCode != 401 {
			t.Fatalf("a counter that went backwards: %d", r.StatusCode)
		}
	}
	key.count = count
	if n := securityLines(m, "counter went backwards"); n != 1 {
		t.Errorf("%d lines in the security log", n)
	}

	// Removing it needs the password and a fresh code.
	var id string
	m.store.View(func(d *Data) { id = d.userByID(u.ID).Passkeys[0].ID })
	if r, _ := call("DELETE", "/api/passkeys/"+id, rp, true, stepUp(step+1), cookie); r.StatusCode != 200 {
		t.Fatalf("delete passkey: %d", r.StatusCode)
	}
	m.store.View(func(d *Data) {
		if len(d.userByID(u.ID).Passkeys) != 0 {
			t.Fatal("passkey not removed")
		}
	})
}

// securityLines counts the lines of the security log that hold text.
func securityLines(m *Manager, text string) int {
	raw, _ := os.ReadFile(filepath.Join(m.cfg.DataDir, fileSecurityLog))
	return strings.Count(string(raw), text)
}

func TestRefusedPasskeyConfirmationsAreLimited(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	boss := addUser(t, m, "boss", "admin", true)
	_ = m.store.Update(func(d *Data) error {
		d.userByID(boss.ID).Passkeys = []Passkey{{ID: "cGs", RPID: "example.com", Credential: webauthn.Credential{ID: []byte("pk")}}}
		return nil
	})
	cookie := cookieSecure + "=" + testSession(m, boss.ID, stateFull, "192.0.2.1")
	call := func(path string) int {
		return from(h, "192.0.2.1", "POST", "/api/security/confirm/passkey/"+path, "{}", "Cookie", cookie, "X-Forwarded-Proto", "https").Code
	}
	for i := range 3 * maxAttempts {
		if code := call("begin"); code != 200 {
			t.Fatalf("begin: %d", code)
		}
		want := 403
		if i >= maxAttempts {
			want = 429
		}
		if code := call("finish"); code != want {
			t.Fatalf("try %d: %d, not %d", i+1, code, want)
		}
	}
	if n := securityLines(m, "Passkey not accepted"); n != maxAttempts {
		t.Errorf("%d lines in the security log", n)
	}
}
