package connector

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hashicorp/yamux"

	"github.com/TheTractorHacker/HassFleet/internal/enroll"
	"github.com/TheTractorHacker/HassFleet/internal/proto"
)

// answering is a manager that gives every connector the same Welcome.
func answering(t *testing.T, w proto.Welcome) enroll.Key {
	t.Helper()
	s := httptest.NewTLSServer(nil)
	cert := s.TLS.Certificates[0]
	s.Close()
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				sess, err := yamux.Server(conn, yamux.DefaultConfig())
				if err != nil {
					return
				}
				defer sess.Close()
				stream, err := sess.Accept()
				if err != nil {
					return
				}
				var hello proto.Hello
				if proto.Read(stream, &hello) != nil {
					return
				}
				_ = proto.Write(stream, w)
				stream.Close()
				<-sess.CloseChan()
			}()
		}
	}()
	return enroll.Key{Address: ln.Addr().String(), Fingerprint: enroll.Fingerprint(cert.Certificate[0]), InstanceID: "inst", Code: "code"}
}

func TestOnlyARevokedTokenIsThrownAway(t *testing.T) {
	for _, tc := range []struct {
		name    string
		welcome proto.Welcome
		kept    bool
	}{
		{"manager cannot save", proto.Welcome{Error: "write /data/hassfleet.json.tmp: no space left on device"}, true},
		{"other version", proto.Welcome{Error: "connector and manager versions do not match; update both", Reason: proto.ReasonVersion}, true},
		{"other version, older manager", proto.Welcome{Error: "connector and manager versions do not match; update both"}, true},
		{"revoked", proto.Welcome{Error: "no longer welcome", Reason: proto.ReasonRevoked}, false},
		{"revoked, older manager", proto.Welcome{Error: "token revoked; create a new connection key"}, false},
		{"removed, older manager", proto.Welcome{Error: "unknown instance (was it removed?)"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &Connector{Key: answering(t, tc.welcome), StatePath: filepath.Join(t.TempDir(), "state.json")}
			if err := c.saveState(state{InstanceID: "inst", Code: "code", Token: "tok"}); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := c.RunOnce(ctx); err == nil || errors.Is(err, ErrKeyRejected) {
				t.Fatalf("got %v, want an error that is tried again", err)
			}
			_, err := os.Stat(c.StatePath)
			if kept := err == nil; kept != tc.kept {
				t.Fatalf("token kept = %v, want %v", kept, tc.kept)
			}
		})
	}
}

// Enrolling with another protocol version does not use up the key.
func TestVersionMismatchDoesNotRejectTheKey(t *testing.T) {
	c := &Connector{Key: answering(t, proto.Welcome{Error: "versions do not match", Reason: proto.ReasonVersion}), StatePath: filepath.Join(t.TempDir(), "state.json")}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.RunOnce(ctx); err == nil || errors.Is(err, ErrKeyRejected) {
		t.Fatalf("got %v, want an error that is tried again", err)
	}
}
