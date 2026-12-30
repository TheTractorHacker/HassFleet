package manager

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
)

func TestBackupCopyIsLimited(t *testing.T) {
	m := newTestManager(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		chunk := make([]byte, 64<<10)
		for i := 0; i < 64; i++ {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	defer srv.Close()
	in := Instance{ID: "x", Name: "Kantoor", Mode: "direct", URL: srv.URL, EncToken: m.store.seal("token")}
	copyIt := func(size int64, want string) {
		t.Helper()
		err := m.copyBackup(origin{}, in, ha.BackupEntry{ID: "abc", Agent: "backup.local", Size: size})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("size %d: %v, want %q", size, err, want)
		}
		if files, _ := os.ReadDir(m.copyDir(in.ID)); len(files) != 0 {
			t.Fatalf("left behind: %v", files)
		}
	}

	copyIt(1000, "more arrived than")

	space, reserve, every := freeSpace, copyReserve, spaceCheckEvery
	t.Cleanup(func() { freeSpace, copyReserve, spaceCheckEvery = space, reserve, every })
	copyReserve, spaceCheckEvery = 1<<20, 128<<10
	free := int64(1<<20 + 999)
	freeSpace = func(string) (int64, int64, error) { return free, 1 << 30, nil }
	// Too little room from the start.
	copyIt(1000, "not enough room")
	// The disk fills up while the copy runs.
	looks := 0
	freeSpace = func(string) (int64, int64, error) {
		if looks++; looks > 3 {
			return 1 << 20, 1 << 30, nil
		}
		return 1 << 30, 1 << 30, nil
	}
	copyIt(8<<20, "not enough room")
}
