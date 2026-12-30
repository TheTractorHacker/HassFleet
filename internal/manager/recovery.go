package manager

// Recovery codes. A code is short, so what is kept of it is salted and slow to
// compute: who reads the data cannot just try them all. Codes made by older
// versions are a plain SHA-256 and keep working until they are used or made
// anew. An older HassFleet does not accept the codes made here.

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"slices"
	"strings"

	"golang.org/x/crypto/argon2"
)

// recoveryPrefix starts a stored code: argon2id$salt$hash. The cost below
// belongs to it.
const (
	recoveryPrefix = "argon2id$"
	recoveryTime   = 2
	recoveryMemory = 19 << 10 // KiB
)

func newRecoveryCodes() (codes, hashes []string) {
	// One salt for the set, so that checking a code hashes it once.
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	for i := 0; i < 10; i++ {
		c := strings.ToLower(randomCode(2)) // xxxx-xxxx, 40 bits
		codes = append(codes, c)
		hashes = append(hashes, slowRecovery(c, salt))
	}
	return codes, hashes
}

func slowRecovery(code string, salt []byte) string {
	key := argon2.IDKey([]byte(normCode(code)), salt, recoveryTime, recoveryMemory, 1, 32)
	return recoveryPrefix + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key)
}

// hashRecovery is how older versions stored a code.
func hashRecovery(c string) string {
	sum := sha256.Sum256([]byte("hassfleet-recovery:" + normCode(c)))
	return hex.EncodeToString(sum[:])
}

// findRecovery returns the one of the stored codes that code is, or "".
func findRecovery(stored []string, code string) string {
	old := hashRecovery(code)
	made := map[string]string{} // what code gives with each salt
	for _, have := range stored {
		want := old
		if rest, ok := strings.CutPrefix(have, recoveryPrefix); ok {
			saltText, _, _ := strings.Cut(rest, "$")
			if want = made[saltText]; want == "" {
				salt, err := base64.RawStdEncoding.DecodeString(saltText)
				if err != nil || len(salt) == 0 {
					continue
				}
				want = slowRecovery(code, salt)
				made[saltText] = want
			}
		}
		if subtle.ConstantTimeCompare([]byte(have), []byte(want)) == 1 {
			return have
		}
	}
	return ""
}

// spendRecovery removes a code that findRecovery returned, and reports whether
// it was still there.
func spendRecovery(u *User, stored string) bool {
	i := slices.Index(u.RecoveryHashes, stored)
	if stored == "" || i < 0 {
		return false
	}
	u.RecoveryHashes = append(u.RecoveryHashes[:i:i], u.RecoveryHashes[i+1:]...)
	return true
}
