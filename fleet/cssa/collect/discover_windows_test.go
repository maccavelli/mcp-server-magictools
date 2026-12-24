//go:build windows

package collect

import (
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// absentEndpoint is a pipe name nothing listens on.
func absentEndpoint(t *testing.T) string {
	t.Helper()
	suffix, err := randomHex(16)
	if err != nil {
		t.Fatal(err)
	}
	return `\\.\pipe\mcp-test-cssa-absent-` + suffix
}

// unopenable holds path open with no sharing, so the probe's open fails
// with a sharing violation (row A37). The handle is closed at cleanup.
func unopenable(t *testing.T, path string) {
	t.Helper()
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = windows.CloseHandle(h) })
	if f, err := os.OpenFile(path, os.O_RDWR, 0); err == nil {
		_ = f.Close()
		t.Fatalf("%s opens while held without sharing", path)
	}
}
