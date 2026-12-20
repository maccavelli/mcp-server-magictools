package hfsc

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// isolateEnv sets 0044 MADR K3's fourteen variables to t.TempDir() values, so
// no test resolves the live cache, configuration, socket or store (K3, G3).
func isolateEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"TMPDIR", "HOME", "USERPROFILE", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "XDG_RUNTIME_DIR",
		"LOCALAPPDATA", "APPDATA", "TMP", "TEMP", "MCP_MAGIC_TOOLS_PIPE_NAME",
		"MCP_MAGIC_TOOLS_CONFIG_DIR", "MCP_MAGIC_TOOLS_DB_PATH",
	} {
		t.Setenv(name, t.TempDir())
	}
	t.Setenv("MCP_MAGIC_TOOLS_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
}

type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func newTestClock() *testClock {
	return &testClock{t: time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)}
}

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *testClock) advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func (c *testClock) set(t time.Time) {
	c.mu.Lock()
	c.t = t
	c.mu.Unlock()
}

const plentyFree = uint64(1) << 40

func testHooks() *hooks {
	h := defaultHooks()
	h.diskFree = func(string) (uint64, uint64, error) { return plentyFree, plentyFree * 2, nil }
	return h
}

type storeEnv struct {
	opts  Options
	hooks *hooks
	clock *testClock
}

// newTestStore opens a Store on a fresh root under t.TempDir(), with an
// injected clock and plenty of free space; mod adjusts the options and hooks
// before New.
func newTestStore(t *testing.T, mod func(*storeEnv)) (*Store, *storeEnv) {
	t.Helper()
	env := &storeEnv{clock: newTestClock(), hooks: testHooks()}
	env.opts = Options{Root: filepath.Join(t.TempDir(), "root"), Namespace: "hfsc-test", Clock: env.clock.now}
	if mod != nil {
		mod(env)
	}
	s, err := newStore(context.Background(), env.opts, env.hooks, "")
	if err != nil {
		t.Fatalf("newStore: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, env
}

func reopen(t *testing.T, env *storeEnv, instance string) *Store {
	t.Helper()
	s, err := newStore(context.Background(), env.opts, env.hooks, instance)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func newOpKey(t *testing.T) OperationKey {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	return OperationKey(hex.EncodeToString(b[:]))
}

func textSpec(t *testing.T) IngestSpec {
	return IngestSpec{Name: "a.txt", MediaType: "text/plain", OperationKey: newOpKey(t), Audience: "aud-a"}
}

func ingest(t *testing.T, s *Store, data []byte, spec IngestSpec) *Receipt {
	t.Helper()
	r, err := s.Ingest(context.Background(), bytes.NewReader(data), spec)
	if err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	return r
}

// crash abandons a Store as a process death would: files are closed and the
// instance lock is released, and nothing is aborted, deleted or finished.
func crash(s *Store) {
	s.mu.Lock()
	for _, u := range s.uploads {
		if u.f != nil {
			_ = u.f.Close()
		}
	}
	for o := range s.leases {
		_ = o.f.Close()
	}
	s.closed = true
	s.mu.Unlock()
	_ = unlockFile(s.lock)
	_ = s.lock.Close()
	_ = s.r.Close()
	_ = s.ns.Close()
}

func wantCode(t *testing.T, err error, sentinel error, code Code) {
	t.Helper()
	if !errors.Is(err, sentinel) {
		t.Fatalf("err = %v, want %v", err, sentinel)
	}
	if code != 0 && codeOf(err) != code {
		t.Fatalf("code = %d, want %d (%v)", codeOf(err), code, err)
	}
}

// within fails the test if f does not return within the bound. The bound
// detects a hang; it never measures timing.
func within(t *testing.T, bound time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(bound):
		t.Fatalf("%s did not return within %v", what, bound)
	}
}
