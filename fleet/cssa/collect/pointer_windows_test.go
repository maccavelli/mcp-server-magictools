//go:build windows

package collect

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// TestPointerRenameWhileRead is row A22's Windows leg: a dashboard reading
// current.json (os.ReadFile opens it without FILE_SHARE_DELETE) makes the
// rename over it fail with a sharing violation; the write retries, and once
// the reader closes the pointer is replaced. The reader closes at the
// collector's first failed attempt, so the order of events decides, never a
// deadline.
func TestPointerRenameWhileRead(t *testing.T) {
	r := newRig(t, nil)
	final := filepath.Join(r.e.Root(), pointerName)
	f, err := os.Open(final) // as os.ReadFile opens it
	if err != nil {
		t.Fatal(err)
	}
	var once sync.Once
	retries := 0
	r.c.onRenameRetry = func() {
		retries++
		once.Do(func() { _ = f.Close() })
	}
	t.Cleanup(func() { once.Do(func() { _ = f.Close() }) })
	if err := r.c.writePointer(); err != nil {
		t.Fatalf("FAIL the pointer's rename while a reader holds it: %v, want it retried until the reader closed", err)
	}
	if retries == 0 {
		t.Fatalf("FAIL the rename never met the reader's handle, so the leg proves nothing")
	}
	b, err := os.ReadFile(final)
	if err != nil || len(b) == 0 {
		t.Errorf("FAIL current.json after the retried rename: %q %v", b, err)
	}
}
