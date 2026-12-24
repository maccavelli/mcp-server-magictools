//go:build unix

package collect

import (
	"os"
	"path/filepath"
	"testing"
)

// absentEndpoint is a socket path nothing listens on.
func absentEndpoint(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "cssa.sock")
}

// unopenable makes path one the probe cannot open: mode 000 (row A37). The
// mode is restored at cleanup, so the temporary directory can be removed.
func unopenable(t *testing.T, path string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("a mode-000 file opens for root; row A37's Unix leg needs an unprivileged user")
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
	if f, err := os.OpenFile(path, os.O_RDWR, 0); err == nil {
		_ = f.Close()
		t.Fatalf("%s opens at mode 000", path)
	}
}
