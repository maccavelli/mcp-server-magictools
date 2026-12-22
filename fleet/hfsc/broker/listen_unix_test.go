//go:build unix

package broker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// TestDeadInstanceTempSocketReclaimed (row S14, P3's live case; row G18):
// ListenAndServe binds in the Store's RunDir, records its temp-fallback socket
// directory in RunDir/endpoint, and Shutdown removes that directory.
func TestDeadInstanceTempSocketReclaimed(t *testing.T) {
	tmp, err := os.MkdirTemp("/tmp", "s14b")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tmp) })
	t.Setenv("TMPDIR", tmp)
	// A root deep enough that <instance>/run/broker.sock exceeds the platform
	// limit, so the temp fallback is taken on Linux as on macOS.
	root := filepath.Join(t.TempDir(), strings.Repeat("r", 60), "root")
	store, err := hfsc.New(context.Background(), hfsc.Options{Root: root, Namespace: "hfsc-test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	srv := New(store, Options{Namespace: "hfsc-test"})
	bound := make(chan string, 1)
	srv.opts.OnListen = func(ep string) { bound <- ep }
	served := make(chan error, 1)
	go func() { served <- srv.ListenAndServe(context.Background()) }()
	var endpoint string
	select {
	case endpoint = <-bound:
	case err := <-served:
		t.Fatalf("ListenAndServe: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("ListenAndServe did not bind")
	}
	recorded, err := os.ReadFile(filepath.Join(store.RunDir(), "endpoint"))
	if err != nil {
		t.Fatalf("RunDir/endpoint: %v", err)
	}
	dir := strings.TrimSpace(string(recorded))
	if filepath.Dir(dir) != filepath.Clean(tmp) || !strings.HasPrefix(filepath.Base(dir), "hfsc-") {
		t.Fatalf("recorded socket directory %q is not a temp fallback under %q", dir, tmp)
	}
	if filepath.Dir(endpoint) != dir {
		t.Fatalf("endpoint %q is not in the recorded directory %q", endpoint, dir)
	}
	if err := srv.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if err := <-served; !errors.Is(err, ErrServerClosed) {
		t.Fatalf("ListenAndServe returned %v, want ErrServerClosed", err)
	}
	if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Shutdown left its temp-fallback directory %q: %v", dir, err)
	}
}
