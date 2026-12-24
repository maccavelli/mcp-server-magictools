package cssa_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/lock"
)

// waitLock waits for the engine's lock attempt (row A36) and returns its
// result. The wait is bounded by the test's own deadline only.
func waitLock(t *testing.T, st *core.Stores) error {
	t.Helper()
	<-st.LockReady
	return st.LockErr()
}

// TestInstanceLockConcurrent (0046 row A34, record passes 30 and 31), the
// engine's half: a probe loop beside 50 Run and Shutdown cycles never finds
// the LOCK free while the engine runs; a flusher, which runs before the
// LOCK is released, finds it held; after Shutdown the directory is gone, or,
// where a probe holding LOCK open made the remove fail (Windows), the LOCK is
// free and a probe reports dead. Run under -race -count=50.
func TestInstanceLockConcurrent(t *testing.T) {
	root := t.TempDir()
	for i := range 50 {
		e := newEngine(t, func(o *cssa.Options) { o.Root = root })
		st := e.Stores(core.Mint())
		dir := st.InstanceDir
		var flusher atomic.Int32 // 1 live, 2 dead
		e.OnShutdown("probe", func(context.Context) error {
			if lock.Dead(dir) {
				flusher.Store(2)
			} else {
				flusher.Store(1)
			}
			return nil
		})
		ctx, cancel := context.WithCancel(context.Background())
		ran := make(chan error, 1)
		go func() { ran <- e.Run(ctx) }()
		if err := waitLock(t, st); err != nil {
			t.Fatalf("cycle %d: the LOCK was not taken: %v", i, err)
		}
		var hold *os.File
		if i == 49 {
			// The last cycle's probe holds LOCK open across Shutdown.
			f, err := os.OpenFile(filepath.Join(dir, lock.Name), os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			hold = f
		}
		var bad atomic.Int64
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() {
				for range 25 {
					if lock.Dead(dir) {
						bad.Add(1)
					}
				}
			})
		}
		wg.Wait()
		if bad.Load() != 0 {
			t.Errorf("FAIL cycle %d: %d probes judged the running engine's LOCK dead", i, bad.Load())
		}
		sctx, scancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := e.Shutdown(sctx); err != nil {
			t.Errorf("cycle %d: Shutdown: %v", i, err)
		}
		scancel()
		cancel()
		<-ran
		if flusher.Load() != 1 {
			t.Errorf("FAIL cycle %d: a flusher found the LOCK free (%d): it was released before the flushers ran", i, flusher.Load())
		}
		_, serr := os.Stat(dir)
		switch {
		case serr == nil && runtime.GOOS != "windows":
			t.Errorf("FAIL cycle %d: the instance directory is still there after Shutdown", i)
		case serr == nil && !lock.Dead(dir):
			t.Errorf("FAIL cycle %d: a directory left by a refused remove keeps its LOCK held", i)
		case serr != nil && !errors.Is(serr, os.ErrNotExist):
			t.Fatal(serr)
		}
		if hold != nil {
			_ = hold.Close()
			_ = os.RemoveAll(dir)
		}
	}
}

// TestLockReadyBeforeRun (row A36): Shutdown with no Run closes LockReady,
// and LockErr is ErrClosed.
func TestLockReadyBeforeRun(t *testing.T) {
	e := newEngine(t, nil)
	st := e.Stores(core.Mint())
	select {
	case <-st.LockReady:
		t.Fatalf("FAIL LockReady closed before Run or Shutdown")
	default:
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if err := waitLock(t, st); !errors.Is(err, cssa.ErrClosed) {
		t.Errorf("FAIL LockErr after Shutdown with no Run = %v, want ErrClosed", err)
	}
}

// TestLockNotTaken (row A31): a LOCK that Run cannot take ends the attempt
// with its error; the engine runs local.
func TestLockNotTaken(t *testing.T) {
	e := newEngine(t, nil)
	st := e.Stores(core.Mint())
	if err := os.MkdirAll(st.InstanceDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(st.InstanceDir, lock.NewName), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = e.Run(ctx) }()
	if err := waitLock(t, st); err == nil {
		t.Fatalf("FAIL LockErr is nil for a LOCK Run could not take")
	}
	if err := e.Emit(context.Background(), logRec(cssa.LevelInfoNumber, "local")); err != nil {
		t.Errorf("FAIL the engine does not run local: %v", err)
	}
}
