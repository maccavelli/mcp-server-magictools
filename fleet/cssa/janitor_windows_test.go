package cssa_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/lock"
)

// TestDeadInstanceReclaimedWindowsRefusedRemove is rows A35 and K8, the
// Windows leg: a file a reader holds open refuses its removal, so the
// janitor's removal stops before LOCK and the directory stays with its LOCK;
// once the reader closes, the next pass reclaims it.
func TestDeadInstanceReclaimedWindowsRefusedRemove(t *testing.T) {
	j := &janitorRig{t: t, root: t.TempDir(), clock: newFakeClock()}
	d := j.make("held-open", []string{"VERSION", lock.Name, "busy"}, time.Time{})
	f, err := os.Open(filepath.Join(d, "busy")) // shares read and write, not delete
	if err != nil {
		t.Fatal(err)
	}
	j.runJanitor()
	if !exists(d) || !exists(filepath.Join(d, lock.Name)) {
		t.Fatalf("FAIL a refused remove left the directory without its LOCK (directory %v)", exists(d))
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	j.runJanitor()
	if exists(d) {
		t.Error("FAIL the directory left by a refused remove was not reclaimed at the next pass")
	}
}
