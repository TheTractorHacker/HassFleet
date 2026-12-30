package manager

import (
	"strings"
	"testing"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
)

func TestRedact(t *testing.T) {
	for in, secrets := range map[string][]string{
		"cannot connect to admin:hunter2@nas.lan token=abc123":                    {"hunter2", "abc123"},
		"GET http://bob:s3cretpw@192.168.1.9/api failed":                          {"s3cretpw"},
		"Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.eyJpc3MiOiJ4In0.AbCdEf123456": {"eyJ"},
		`config {"password": "correct horse", "host": "a"}`:                       {"correct horse"},
		"url https://x.example/cb?code=Zz91xQ7p&state=1":                          {"Zz91xQ7p"},
		"post to /api/webhook/9f8e7d6c5b4a39281706 refused":                       {"9f8e7d6c5b4a39281706"},
		"client_secret='p4ss w0rd' rejected":                                      {"p4ss"},
		"key hfk1_AbCdEfGhIjKlMnOpQrStUvWxYz0123456789 used":                      {"AbCdEfGhIjKl"},
		// Passwords with the signs that end an address.
		"rtsp://admin:Pa#ss2024@192.168.1.5:554/stream1 timed out": {"Pa#ss2024", "ss2024"},
		"rtsp://admin:Pa/ss2024@cam.lan:554/stream1 timed out":     {"ss2024"},
		"rtsp://admin:Pa?ss2024@cam.lan/stream1":                   {"ss2024"},
		"http://admin:1234#abc@cam.lan/video":                      {"1234#abc"},
		"Login failed user=admin pass=Hunter2xx":                   {"Hunter2xx"},
		"MQTT_PASS=Hunter2xx rejected":                             {"Hunter2xx"},
		"connect with password=ab,cd1234 failed":                   {"cd1234"},
		"password=abc123,token=zz99xx88":                           {"abc123", "zz99xx88"},
		`config {"password": "ab\"cd1234", "host": "a"}`:           {"cd1234"},
		`password='ab\'cd1234' rejected`:                           {"cd1234"},
		`password="ends in a backslash\" rejected`:                 {"backslash"},
	} {
		out := redact(in)
		for _, secret := range secrets {
			if strings.Contains(out, secret) {
				t.Errorf("redact(%q) = %q, still holds %q", in, out, secret)
			}
		}
		if !strings.Contains(out, redacted) {
			t.Errorf("redact(%q) = %q, says nothing is hidden", in, out)
		}
		if again := redact(out); again != out {
			t.Errorf("a second time changed %q to %q", out, again)
		}
	}
	// What is not a secret stays readable.
	for _, s := range []string{
		"Invalid password",
		"Token expired, please sign in again",
		"Error: authentication: failed",
		"sensor.password_strength is unavailable",
		"no answer from 192.168.1.9:80",
		"Cannot connect to mqtt://broker.lan:1883",
		"contact admin@example.com",
		"GET http://192.168.1.5:8123/api/x?email=a@b.com failed",
		"GET http://nas.lan:8080/share/user@example.com failed",
		"GET http://[fe80::1]:8080/x@y failed",
		"bypass=true, compass=12",
		"token: expired,retrying",
	} {
		if out := redact(s); out != s {
			t.Errorf("redact(%q) = %q", s, out)
		}
	}
}

func TestSecretsNeverShown(t *testing.T) {
	const reason = "cannot connect to admin:hunter2@nas.lan token=abc123"
	// What a home sends is cleaned before it is kept.
	st := &ha.Status{
		FailedEntries: []ha.FailedEntry{{Domain: "nas", Title: "NAS", Reason: reason,
			Logs: []ha.LogEntry{{Level: "ERROR", Message: reason, Exception: "Traceback\n  password = 'tr4ceb4ck'"}}}},
		Issues: []ha.Issue{{Domain: "x", Title: "Broken", Description: reason}},
		Backup: ha.BackupInfo{LastFailed: reason},
		Log:    &ha.LogSummary{Recent: []ha.LogEntry{{Message: reason}}},
	}
	cleanStatus(st)
	e := st.FailedEntries[0]
	for _, s := range []string{e.Reason, e.Logs[0].Message, e.Logs[0].Exception, st.Issues[0].Description, st.Backup.LastFailed, st.Log.Recent[0].Message} {
		if strings.Contains(s, "hunter2") || strings.Contains(s, "abc123") || strings.Contains(s, "tr4ceb4ck") {
			t.Errorf("secret kept: %q", s)
		}
	}

	// What was stored or set before is hidden on the way out too.
	c := newCustomers(t)
	c.m.mu.Lock()
	l := c.m.getLive(c.mine)
	l.status.FailedEntries[0].Reason = reason
	cleanStatus(l.status) // as when it arrives
	l.lastError = reason
	c.m.mu.Unlock()
	c.m.addEvent(Event{Level: "error", InstID: c.mine, Text: "Integration NAS failed to set up (setup retry): " + reason})
	for _, u := range []*User{c.vera, c.anna, c.tech, c.boss} {
		for _, path := range []string{"/api/instances", "/api/events"} {
			body := c.as(u, "GET", path, "").Body.String()
			if strings.Contains(body, "hunter2") || strings.Contains(body, "abc123") {
				t.Errorf("%s reads a secret from %s", u.Username, path)
			}
		}
	}
}
