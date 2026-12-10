//go:build !windows

package main

import (
	"os"
	"testing"
)

// denyRead makes path unreadable with mode 0 and registers a restore to
// mode 0600 with t.Cleanup. Row A3: the uid-0 skip stays in the test.
func denyRead(t *testing.T, path string) {
	t.Helper()
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(path, 0o600); err != nil {
			t.Errorf("restore mode: %v", err)
		}
	})
}

// restoreRead lifts the deny before the test reads the sentinel back.
func restoreRead(t *testing.T, path string) {
	t.Helper()
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
}
