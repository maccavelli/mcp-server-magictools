//go:build windows

package collect

import (
	"os"
	"path/filepath"
	"testing"
)

// TestPointerRenameRetries is row K9, its Windows legs: with the rename's
// POSIX semantics (2026-12-27), a pointer handle opened as Discover opens it
// (with FILE_SHARE_DELETE) and held across a pointer write does not refuse
// the rename, so the write needs no retry and no fallback; a foreign handle
// opened without the share flag (as os.Open opens it) and held throughout
// still makes the write retry to its bound of 20 attempts and fail. The
// attempt count decides, never a deadline.
func TestPointerRenameRetries(t *testing.T) {
	r := newRig(t, nil)
	final := filepath.Join(r.e.Root(), pointerName)
	retries, fallbacks := 0, 0
	r.c.onRenameRetry = func() { retries++ }
	r.c.onRenameFallback = func() { fallbacks++ }

	shared, err := openPointer(final)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.c.writePointer(); err != nil {
		t.Errorf("FAIL a Discover handle held open refused the pointer write: %v", err)
	}
	if retries != 0 || fallbacks != 0 {
		t.Errorf("FAIL a Discover handle held open made the rename retry %d times and fall back %d times, want 0 and 0", retries, fallbacks)
	}
	if err := shared.Close(); err != nil {
		t.Fatal(err)
	}
	if b, err := readPointerFile(final); err != nil || len(b) == 0 {
		t.Errorf("FAIL Discover's read after the write: %q %v", b, err)
	}

	retries = 0
	foreign, err := os.Open(final) // shares read and write, not delete
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = foreign.Close() })
	if err := r.c.writePointer(); err == nil {
		t.Error("FAIL the write succeeded over a foreign handle held throughout")
	}
	if retries != renameAttempts {
		t.Errorf("FAIL the write retried %d times over a foreign handle, want the bound %d", retries, renameAttempts)
	}
	if fallbacks != 0 {
		t.Errorf("FAIL a foreign handle's refusal was taken for a refusal of POSIX semantics: %d fallbacks", fallbacks)
	}
}

// TestPointerRenamePosixFallback is row K9's fallback (2026-12-27): when the
// OS refuses the POSIX-semantics rename (seen here by passing an information
// class this Windows does not know, which it refuses with
// ERROR_INVALID_PARAMETER as a Windows without FileRenameInfoEx does), the
// write falls back to the plain rename: it succeeds with no reader, and with
// a Discover handle held the plain rename is refused and the bounded retry
// applies, 20 attempts, then the write fails. Counts decide, never a
// deadline.
func TestPointerRenamePosixFallback(t *testing.T) {
	r := newRig(t, nil)
	final := filepath.Join(r.e.Root(), pointerName)
	saved := renameInfoClass
	renameInfoClass = 0xffff
	t.Cleanup(func() { renameInfoClass = saved })
	retries, fallbacks := 0, 0
	r.c.onRenameRetry = func() { retries++ }
	r.c.onRenameFallback = func() { fallbacks++ }

	if err := r.c.writePointer(); err != nil {
		t.Errorf("FAIL the fallback rename with no reader: %v", err)
	}
	if fallbacks != 1 || retries != 0 {
		t.Errorf("FAIL the write with no reader fell back %d times and retried %d times, want 1 and 0", fallbacks, retries)
	}
	if b, err := readPointerFile(final); err != nil || len(b) == 0 {
		t.Errorf("FAIL Discover's read after the fallback write: %q %v", b, err)
	}

	retries, fallbacks = 0, 0
	shared, err := openPointer(final)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = shared.Close() })
	if err := r.c.writePointer(); err == nil {
		t.Error("FAIL the plain rename replaced a pointer a Discover handle holds open")
	}
	if retries != renameAttempts || fallbacks != renameAttempts {
		t.Errorf("FAIL the fallback over a held Discover handle retried %d times and fell back %d times, want %d each", retries, fallbacks, renameAttempts)
	}
}
