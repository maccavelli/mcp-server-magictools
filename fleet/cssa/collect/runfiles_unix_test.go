//go:build unix

package collect

import (
	"context"
	"fmt"
	"os"
	"testing"
)

// notPrivate is "" for a file of mode 0600, else why not (row A20).
func notPrivate(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		return err.Error()
	}
	if fi.Mode().Perm() != 0o600 {
		return fmt.Sprintf("mode %o, want 0600", fi.Mode().Perm())
	}
	return ""
}

// runDirNotPrivate is row A20's directory leg: a run directory that is not
// 0700 fails the start closed, and its mode is not changed.
func runDirNotPrivate(t *testing.T) {
	t.Helper()
	e := lockedEngine(t)
	c, err := New(e, Options{Namespace: "mcp-test"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(c.runDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(c.runDir(), 0o755); err != nil { //nolint:gosec // G302: the test's widened directory
		t.Fatal(err)
	}
	if err := c.Start(context.Background()); err == nil {
		t.Errorf("FAIL a start in a 0755 run directory succeeded")
		_ = c.Shutdown(context.Background())
	}
	boundNothing(t, "a 0755 run directory", c)
	if fi, err := os.Stat(c.runDir()); err != nil || fi.Mode().Perm() != 0o755 {
		t.Errorf("FAIL the run directory's mode was changed: %v %v", fi.Mode().Perm(), err)
	}
}
