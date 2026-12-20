//go:build unix

package ipc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSocketDirectoryMode(t *testing.T) {
	ln := listenOne(t, HFSC(shortDir(t), "ns", "inst"))
	if ln.BoundDir() == "" {
		t.Fatal("no bound directory")
	}
	info, err := os.Lstat(ln.BoundDir())
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("mode = %o, want 0700", info.Mode().Perm())
	}
	recorded, err := os.ReadFile(ln.EndpointFile())
	if err != nil {
		t.Fatal(err)
	}
	if string(recorded) != ln.BoundDir() {
		t.Fatalf("endpoint = %q, bound = %q", recorded, ln.BoundDir())
	}
}

func TestTempFallbackRecordsEndpoint(t *testing.T) {
	dir := shortDir(t)
	for len(filepath.Join(dir, "run", "broker.sock")) <= pathLimit() {
		dir = filepath.Join(dir, strings.Repeat("p", 24))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if len(dir) > 400 {
			t.Fatal("could not exceed the socket path limit")
		}
	}
	ln := listenOne(t, HFSC(dir, "ns", "inst"))
	if ln.BoundDir() == filepath.Join(dir, "run") {
		t.Fatal("long path did not use the temp fallback")
	}
	if !strings.HasPrefix(filepath.Base(ln.BoundDir()), "hfsc-") {
		t.Fatalf("fallback %s does not match hfsc-", ln.BoundDir())
	}
	recorded, err := os.ReadFile(ln.EndpointFile())
	if err != nil {
		t.Fatal(err)
	}
	if string(recorded) != ln.BoundDir() {
		t.Fatalf("endpoint = %q, want %q", recorded, ln.BoundDir())
	}
}
