package lock

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

// TestInstanceLockConcurrent (0046 row A34, record passes 30 and 31): a
// starting instance's LOCK is locked before it has its final name, so a
// probe paused at each step never finds a free LOCK under that name; two
// probes of a free LOCK each answer; and a probe loop beside 50 take and
// release cycles never judges a held LOCK dead. Run under -race -count=50.
func TestInstanceLockConcurrent(t *testing.T) {
	t.Run("steps", lockSteps)
	t.Run("two probes", lockTwoProbes)
	t.Run("cycles", lockCycles)
}

// lockSteps pauses Take at each step and probes.
func lockSteps(t *testing.T) {
	{
		dir := t.TempDir()
		var seen []string
		restore := SetStepHookForTest(func(s string) {
			seen = append(seen, s)
			_, err := os.Lstat(filepath.Join(dir, Name))
			final := err == nil
			dead := Dead(dir)
			switch {
			case final && dead:
				t.Errorf("FAIL at step %s a probe finds a free LOCK under its final name", s)
			case s == StepRenamed && !final:
				t.Errorf("FAIL at step %s there is no LOCK", s)
			case s != StepRenamed && final:
				t.Errorf("FAIL at step %s LOCK already has its final name", s)
			}
		})
		defer restore()
		h, err := Take(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(seen) != 3 || seen[2] != StepRenamed {
			t.Errorf("FAIL steps %v, want created, locked, renamed", seen)
		}
		if Dead(dir) {
			t.Errorf("FAIL a held LOCK judged dead")
		}
		if err := h.Release(); err != nil {
			t.Fatal(err)
		}
		if !Dead(dir) {
			t.Errorf("FAIL a released LOCK judged live")
		}
		if _, err := os.Lstat(filepath.Join(dir, NewName)); err == nil {
			t.Errorf("FAIL LOCK.new left behind")
		}
	}
}

// lockTwoProbes runs two probes of a free LOCK at once.
func lockTwoProbes(t *testing.T) {
	{
		dir := t.TempDir()
		h, err := Take(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := h.Release(); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		var dead, live atomic.Int64
		for range 2 {
			wg.Go(func() {
				for range 200 {
					if Dead(dir) {
						dead.Add(1)
					} else {
						live.Add(1)
					}
				}
			})
		}
		wg.Wait()
		if dead.Load() == 0 || dead.Load()+live.Load() != 400 {
			t.Errorf("FAIL two probes of a free LOCK: %d dead, %d live", dead.Load(), live.Load())
		}
		if !Dead(dir) {
			t.Errorf("FAIL a probe kept its lock")
		}
	}
}

// lockCycles probes beside 50 take and release cycles. The prober loads the
// running directory and probes it while holding probing; each cycle clears
// the running directory while holding probing, so no probe of that
// directory is in flight when the cycle releases and removes it (on
// Windows a probe's open LOCK refuses the remove; 0046 row A34, record pass
// 33).
func lockCycles(t *testing.T) {
	{
		base := t.TempDir()
		var running atomic.Pointer[string]
		var probing sync.Mutex
		stop := make(chan struct{})
		var wg sync.WaitGroup
		var bad atomic.Int64
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				probing.Lock()
				if d := running.Load(); d != nil && Dead(*d) && running.Load() == d {
					bad.Add(1)
				}
				probing.Unlock()
			}
		})
		for i := range 50 {
			dir := filepath.Join(base, "i", string(rune('a'+i%26))+string(rune('a'+i/26)))
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			h, err := Take(dir)
			if err != nil {
				t.Fatal(err)
			}
			running.Store(&dir)
			for range 20 {
				if Dead(dir) {
					bad.Add(1)
				}
			}
			// Clearing dir under probing waits out a probe that loaded it.
			probing.Lock()
			running.Store(nil)
			probing.Unlock()
			if err := h.Release(); err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(dir); err != nil {
				t.Fatal(err)
			}
		}
		close(stop)
		wg.Wait()
		if bad.Load() != 0 {
			t.Errorf("FAIL %d probes judged a held LOCK dead", bad.Load())
		}
	}
}

// TestTakeRefusesExisting (row A31): a LOCK.new that exists already, as a
// second taker's, is refused, and nothing is left locked.
func TestTakeRefusesExisting(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, NewName), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if h, err := Take(dir); err == nil {
		_ = h.Release()
		t.Fatalf("FAIL Take over an existing LOCK.new succeeded")
	}
	if _, err := os.Lstat(filepath.Join(dir, Name)); err == nil {
		t.Errorf("FAIL a refused Take left a LOCK")
	}
}
