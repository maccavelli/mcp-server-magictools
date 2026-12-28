package cssa_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/lock"
)

// janitorRig is a root holding instance directories in known states.
type janitorRig struct {
	t     *testing.T
	root  string
	clock *fakeClock
}

func (j *janitorRig) dir(name string) string {
	return filepath.Join(j.root, "instances", name)
}

// make creates an instance directory with the given files; mtime, when not
// zero, is set on the directory and every file.
func (j *janitorRig) make(name string, files []string, mtime time.Time) string {
	j.t.Helper()
	d := j.dir(name)
	if err := os.MkdirAll(filepath.Join(d, "run"), 0o700); err != nil {
		j.t.Fatal(err)
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(d, f), []byte("x"), 0o600); err != nil {
			j.t.Fatal(err)
		}
	}
	if !mtime.IsZero() {
		for _, p := range append([]string{filepath.Join(d, "run"), d}, func() []string {
			var ps []string
			for _, f := range files {
				ps = append(ps, filepath.Join(d, f))
			}
			return ps
		}()...) {
			if err := os.Chtimes(p, mtime, mtime); err != nil {
				j.t.Fatal(err)
			}
		}
	}
	return d
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

// runJanitor runs an engine on the rig's root until its janitor pass ends,
// then shuts it down; it returns the engine.
func (j *janitorRig) runJanitor() *cssa.Engine {
	j.t.Helper()
	e := newEngine(j.t, func(o *cssa.Options) { o.Root = j.root; o.Clock = j.clock })
	done := make(chan struct{})
	cssa.SetJanitorDone(e, func() { close(done) })
	ran := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	go func() { _ = e.Run(ctx); close(ran) }()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		j.t.Fatal("FAIL the janitor never ran")
	}
	if !exists(filepath.Join(j.root, "instances", e.Source().InstanceID)) {
		j.t.Error("FAIL the engine's own instance directory is gone while it runs")
	}
	cancel()
	<-ran
	return e
}

// janitorDiags is the engine's own diagnostic log lines that name the
// janitor, read from the logs ring after its Run ended.
func janitorDiags(t *testing.T, e *cssa.Engine) []string {
	t.Helper()
	var out []string
	for _, r := range ringRecords(t, e, "logs") {
		if r.Log != nil && r.Scope.Name == "cssa" && strings.HasPrefix(r.Log.Body, "janitor") {
			out = append(out, r.Log.Body)
		}
	}
	return out
}

// TestJanitorLockFailureLogged is row A35's lock step (CS3 pass 2, the pass 1
// review): when janitor.lock cannot be taken for a reason other than another
// engine holding it, the pass ends with one diagnostic line; contention ends
// it silently, since the holder does the pass.
func TestJanitorLockFailureLogged(t *testing.T) {
	// Contention: another party holds janitor.lock.
	j := &janitorRig{t: t, root: t.TempDir(), clock: newFakeClock()}
	held, err := lock.TakeFile(filepath.Join(j.root, "janitor.lock"))
	if err != nil {
		t.Fatal(err)
	}
	dead := j.make("dead", []string{"VERSION", lock.Name}, time.Time{})
	e := j.runJanitor()
	if err := held.Release(); err != nil {
		t.Fatal(err)
	}
	if d := janitorDiags(t, e); len(d) != 0 {
		t.Errorf("FAIL contention logged: %q", d)
	}
	if !exists(dead) {
		t.Error("FAIL a janitor without the lock reclaimed a directory")
	}

	// Failure: janitor.lock is a directory, so the open fails.
	j2 := &janitorRig{t: t, root: t.TempDir(), clock: newFakeClock()}
	if err := os.MkdirAll(filepath.Join(j2.root, "janitor.lock"), 0o700); err != nil {
		t.Fatal(err)
	}
	e2 := j2.runJanitor()
	d := janitorDiags(t, e2)
	if len(d) != 1 || !strings.Contains(d[0], "janitor lock") {
		t.Errorf("FAIL a lock failure gave %d janitor diagnostic lines, want 1 naming the janitor lock: %q", len(d), d)
	}
	if n := cssa.JanitorRuns(e2); n != 1 {
		t.Errorf("FAIL the failed janitor pass counted %d runs, want 1", n)
	}
}

// TestDeadInstanceReclaimed is rows A35 and K8: once per Run, with its own
// LOCK held, an engine reclaims each instance directory whose LOCK is free,
// and the temp-fallback directory its run/endpoint names when that is a
// cssa- directory directly under the temp directory; it reclaims a lockless
// directory older than 10 minutes whose LOCK.new is absent or free; it never
// touches a held LOCK, a held LOCK.new, a younger lockless directory, an
// endpoint outside the temp directory, or its own directory; and removal
// takes LOCK last, so a removal cut short leaves LOCK for the next pass. The
// temp-fallback case runs off Windows only; on Windows the case asserts that
// no cssa- temp directory is followed (row A35's note, 2026-12-27).
func TestDeadInstanceReclaimed(t *testing.T) {
	j := &janitorRig{t: t, root: t.TempDir(), clock: newFakeClock()}
	now := j.clock.Now()
	old, young := now.Add(-11*time.Minute), now.Add(-time.Minute)

	dead := j.make("dead", []string{"VERSION", lock.Name}, time.Time{})
	live := j.make("live", []string{"VERSION"}, time.Time{})
	held, err := lock.Take(live)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = held.Release() })
	starting := j.make("starting", []string{"VERSION"}, old)
	newHeld, err := lock.TakeFile(filepath.Join(starting, lock.NewName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = newHeld.Release() })
	// Old on every entry, so only the held LOCK.new, not the age guard, spares
	// the starting instance.
	for _, p := range []string{filepath.Join(starting, lock.NewName), starting} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	locklessOld := j.make("lockless-old", []string{"VERSION"}, old)
	locklessFreeNew := j.make("lockless-free-new", []string{"VERSION", lock.NewName}, old)
	locklessYoung := j.make("lockless-young", []string{"VERSION"}, young)
	leftover := j.make("leftover", []string{lock.Name}, time.Time{})

	temp, err := os.MkdirTemp(os.TempDir(), "cssa-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(temp) })
	withTemp := j.make("with-temp", []string{"VERSION", lock.Name}, time.Time{})
	if err := os.WriteFile(filepath.Join(withTemp, "run", "endpoint"), []byte(temp), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "cssa-outside")
	if err := os.MkdirAll(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	withOutside := j.make("with-outside", []string{"VERSION", lock.Name}, time.Time{})
	if err := os.WriteFile(filepath.Join(withOutside, "run", "endpoint"), []byte(outside), 0o600); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var order []string
	restore := cssa.SetRemoveHook(func(p string) {
		if strings.HasPrefix(p, j.root) || p == temp {
			mu.Lock()
			order = append(order, p)
			mu.Unlock()
		}
	})
	t.Cleanup(restore)
	var visited []string
	restoreVisit := cssa.SetReclaimHook(func(d string) {
		mu.Lock()
		visited = append(visited, d)
		mu.Unlock()
	})
	t.Cleanup(restoreVisit)

	e := j.runJanitor()
	mu.Lock()
	for _, d := range visited {
		if filepath.Base(d) == e.Source().InstanceID {
			t.Errorf("FAIL the janitor considered its own directory %s", d)
		}
	}
	if len(visited) == 0 {
		t.Error("FAIL the janitor considered no directory: the self-skip check is vacuous")
	}
	mu.Unlock()
	if n := cssa.JanitorRuns(e); n != 1 {
		t.Errorf("FAIL the janitor ran %d times in one Run, want 1", n)
	}
	for name, d := range map[string]string{"dead": dead, "lockless-old": locklessOld, "lockless-free-new": locklessFreeNew, "leftover": leftover, "with-temp": withTemp, "with-outside": withOutside} {
		if exists(d) {
			t.Errorf("FAIL %s was not reclaimed", name)
		}
	}
	for name, d := range map[string]string{"live": live, "starting": starting, "lockless-young": locklessYoung} {
		if !exists(d) {
			t.Errorf("FAIL %s was reclaimed", name)
		}
	}
	// The temp-fallback leg is split by OS (row A35's note, 2026-12-27): off
	// Windows the cssa- directory run/endpoint names is reclaimed; on Windows
	// the endpoint is a named pipe and ownedByUser is false, so no cssa- temp
	// directory is ever followed, and it is neither removed nor offered to
	// the remove hook.
	if runtime.GOOS == "windows" {
		if !exists(temp) {
			t.Error("FAIL a cssa- temp directory was followed on Windows")
		}
		mu.Lock()
		if slices.Contains(order, temp) {
			t.Error("FAIL a cssa- temp directory was removed on Windows")
		}
		mu.Unlock()
	} else if exists(temp) {
		t.Error("FAIL the temp-fallback directory was left behind")
	}
	if !exists(outside) {
		t.Error("FAIL an endpoint outside the temp directory was followed")
	}
	// LOCK last: in every removed directory, LOCK goes after every other
	// entry and before the directory.
	mu.Lock()
	got := slices.Clone(order)
	mu.Unlock()
	for _, d := range []string{dead, withTemp, leftover} {
		lockAt := slices.Index(got, filepath.Join(d, lock.Name))
		dirAt := slices.Index(got, d)
		if lockAt < 0 || dirAt != lockAt+1 {
			t.Errorf("FAIL %s: LOCK removed at %d, the directory at %d; want LOCK just before the directory (%v)", filepath.Base(d), lockAt, dirAt, got)
			continue
		}
		for i, p := range got {
			if filepath.Dir(p) == d && p != filepath.Join(d, lock.Name) && i > lockAt {
				t.Errorf("FAIL %s: %s removed after LOCK", filepath.Base(d), filepath.Base(p))
			}
		}
	}
	// The engine's own directory went at its Shutdown, LOCK last too.
	own := filepath.Join(j.root, "instances", e.Source().InstanceID)
	if exists(own) {
		t.Error("FAIL the engine's own directory survived its Shutdown")
	}
	if lockAt, dirAt := slices.Index(got, filepath.Join(own, lock.Name)), slices.Index(got, own); lockAt < 0 || dirAt != lockAt+1 {
		t.Errorf("FAIL Shutdown's drain: LOCK at %d, the directory at %d; want LOCK just before it", lockAt, dirAt)
	}

	// A second engine on the same root: one janitor pass, the young
	// directory still kept, the held ones still kept.
	e2 := j.runJanitor()
	if n := cssa.JanitorRuns(e2); n != 1 {
		t.Errorf("FAIL the second engine's janitor ran %d times, want 1", n)
	}
	if !exists(live) || !exists(starting) || !exists(locklessYoung) {
		t.Error("FAIL a second pass reclaimed a live, starting or young directory")
	}
}
