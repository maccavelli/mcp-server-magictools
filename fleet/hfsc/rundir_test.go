package hfsc_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// TestRunDir (row G18): RunDir names this instance's run/ directory, where a
// broker puts broker.sock and endpoint and the janitor reads them; it is
// absolute, under <root>/instances/<32 hex>/, a 0700 directory on Unix, and
// different for two Stores on one root.
func TestRunDir(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root")
	open := func() *hfsc.Store {
		s, err := hfsc.New(context.Background(), hfsc.Options{Root: root, Namespace: "hfsc-test"})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		t.Cleanup(func() { _ = s.Close() })
		return s
	}
	a, b := open(), open()
	absRoot, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	want := regexp.MustCompile(`^` + regexp.QuoteMeta(filepath.Join(absRoot, "instances")+string(filepath.Separator)) +
		`[0-9a-f]{32}` + regexp.QuoteMeta(string(filepath.Separator)+"run") + `$`)
	for _, s := range []*hfsc.Store{a, b} {
		dir := s.RunDir()
		if !filepath.IsAbs(dir) {
			t.Errorf("RunDir %q is not absolute", dir)
		}
		if !want.MatchString(dir) {
			t.Errorf("RunDir %q is not <root>/instances/<32 hex>/run", dir)
		}
		fi, err := os.Lstat(dir)
		if err != nil || !fi.IsDir() {
			t.Fatalf("RunDir %q is not a directory: %v", dir, err)
		}
		if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o700 {
			t.Errorf("RunDir mode %o, want 0700", fi.Mode().Perm())
		}
	}
	if a.RunDir() == b.RunDir() {
		t.Errorf("two Stores on one root share RunDir %q", a.RunDir())
	}
}
