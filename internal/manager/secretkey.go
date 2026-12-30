package manager

// The key that seals tokens and secrets in the data folder. It is kept there
// too, unless HASSFLEET_SECRET_KEY_FILE names a file elsewhere, such as a
// Docker secret, so that a copy of the data folder does not hold it.

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// secretKey reads the key from keyFile, or from the data folder dir, where it
// is made when there is none.
func secretKey(dir, keyFile string) ([]byte, error) {
	inData := filepath.Join(dir, fileKey)
	if keyFile == "" {
		return loadOrCreateFile(inData, func() ([]byte, error) {
			k := make([]byte, 32)
			_, err := rand.Read(k)
			return k, err
		})
	}
	// Never made here: a key that is not the one of the data locks everyone out.
	raw, err := os.ReadFile(keyFile)
	if err != nil {
		return nil, fmt.Errorf("HASSFLEET_SECRET_KEY_FILE: %w", err)
	}
	key, err := parseKey(raw)
	if err != nil {
		return nil, err
	}
	if other, err := os.ReadFile(inData); err == nil && bytes.Equal(other, key) {
		log.Printf("the key is also still in %s; remove it there, after keeping a copy somewhere safe", inData)
	}
	return key, nil
}

// parseKey takes a key as it is in secret.key, or written as hex or base64.
func parseKey(raw []byte) ([]byte, error) {
	if len(raw) == 32 {
		return raw, nil
	}
	text := strings.TrimSpace(string(raw))
	for _, decode := range []func(string) ([]byte, error){hex.DecodeString, base64.StdEncoding.DecodeString} {
		if k, err := decode(text); err == nil && len(k) == 32 {
			return k, nil
		}
	}
	return nil, errors.New("HASSFLEET_SECRET_KEY_FILE does not hold a key of 32 bytes")
}

// checkKey tries the key on one thing that was sealed, if there is any.
func (s *Store) checkKey() error {
	sealed := ""
	s.View(func(d *Data) {
		for _, u := range d.Users {
			sealed += firstOf(sealed, u.TOTPSecret)
		}
		for _, in := range d.Instances {
			sealed += firstOf(sealed, in.EncToken)
		}
		if d.SSO != nil {
			sealed += firstOf(sealed, d.SSO.EncSecret)
		}
		if d.Notify != nil {
			sealed += firstOf(sealed, d.Notify.MailPassword)
		}
	})
	if sealed == "" {
		return nil
	}
	if _, err := s.open(sealed); err != nil {
		return errors.New("the key in HASSFLEET_SECRET_KEY_FILE is not the one this data was made with")
	}
	return nil
}

// firstOf is next when there is nothing yet, and "" otherwise.
func firstOf(have, next string) string {
	if have != "" {
		return ""
	}
	return next
}
