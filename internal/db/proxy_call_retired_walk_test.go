package db

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeTree(t *testing.T, root string, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		p := filepath.Join(root, "internal", rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("package x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// 0037 row W2: a directory removed after its parent was listed must not fail
// the walk.
func TestWalkSkipsEntryThatVanishesMidWalk(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, "a/x.go", "b/y.go")
	victim := filepath.Join(root, "internal", "b")
	onEntry := func(path string) {
		if filepath.Base(path) == "x.go" {
			if err := os.RemoveAll(victim); err != nil {
				t.Fatal(err)
			}
		}
	}
	files, err := walkProductionGoFiles(root, []string{"internal"}, onEntry, func(string) error { return nil })
	if err != nil {
		t.Fatalf("walk failed on a vanished directory: %v", err)
	}
	if files != 1 {
		t.Fatalf("files = %d, want 1 (a/x.go)", files)
	}
}

// 0037 row W2: every other error still fails the walk.
func TestWalkStillFailsOnOtherErrors(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, "a/x.go")
	want := errors.New("visit failed")
	if _, err := walkProductionGoFiles(root, []string{"internal"}, nil, func(string) error { return want }); !errors.Is(err, want) {
		t.Fatalf("visit error not propagated: %v", err)
	}
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		locked := filepath.Join(root, "internal", "a")
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
		if _, err := walkProductionGoFiles(root, []string{"internal"}, nil, func(string) error { return nil }); err == nil {
			t.Fatal("walk passed over an unreadable directory")
		}
	}
}
