//go:build unix

package collect

import "os"

// readPointerFile reads the pointer at path. A Unix rename never fails for an
// open reader, so no share mode is needed (row K9's Windows half is
// discover_windows.go).
func readPointerFile(path string) ([]byte, error) {
	return os.ReadFile(path) //nolint:gosec // G304: the user's own CSSA root
}
