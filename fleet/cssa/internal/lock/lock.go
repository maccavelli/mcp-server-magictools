// Package lock is CSSA's instance LOCK (0046 MADR section 9; rows A31 to
// A34, A37): 0044 section 4's mechanism. A starting instance creates
// LOCK.new with O_EXCL, takes an exclusive advisory lock on it without
// waiting, and only then renames it to LOCK, so no probe finds a free LOCK
// under its final name while the instance runs. It holds no cssa type (row
// X5).
package lock

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync/atomic"
)

// Names of the lock file while it is taken and once it is held.
const (
	Name    = "LOCK"
	NewName = "LOCK.new"
)

// Steps reported to the step hook, after each one is done.
const (
	StepCreated = "created" // LOCK.new exists, not yet locked
	StepLocked  = "locked"  // LOCK.new is locked
	StepRenamed = "renamed" // the locked file is LOCK
)

// step is the unexported step hook (row A34, record pass 31), called after
// each of Take's steps, as HFSC's s.h.step is: a test pauses a starting
// instance inside it. Production leaves it nil.
var step atomic.Pointer[func(string)]

// SetStepHookForTest installs f as the step hook and returns the call that
// removes it. It is a test seam: this package is internal to fleet/cssa, so
// only fleet/cssa's packages and their tests can reach it.
func SetStepHookForTest(f func(step string)) (restore func()) {
	step.Store(&f)
	return func() { step.Store(nil) }
}

func hook(name string) {
	if f := step.Load(); f != nil {
		(*f)(name)
	}
}

// Held is a taken instance LOCK.
type Held struct {
	f    *os.File
	path string
}

// Take creates dir/LOCK.new exclusively, locks it without waiting and renames
// it to dir/LOCK (rows A31, A34). On any failure nothing stays locked and
// LOCK.new is removed.
//
// The steps run through an os.Root of dir, as HFSC's takeLock does: on
// Windows its opens share delete access, so the open LOCK.new can be renamed.
func Take(dir string) (*Held, error) {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("cssa: instance LOCK: %w", err)
	}
	defer func() { discard(r.Close()) }()
	f, err := r.OpenFile(NewName, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, fmt.Errorf("cssa: instance LOCK: %w", err)
	}
	hook(StepCreated)
	if err := lockFile(f); err != nil {
		discard(f.Close())
		discard(r.Remove(NewName))
		return nil, fmt.Errorf("cssa: instance LOCK: %w", err)
	}
	hook(StepLocked)
	if err := r.Rename(NewName, Name); err != nil {
		discard(unlockFile(f))
		discard(f.Close())
		discard(r.Remove(NewName))
		return nil, fmt.Errorf("cssa: instance LOCK: %w", err)
	}
	hook(StepRenamed)
	return &Held{f: f, path: filepath.Join(dir, Name)}, nil
}

// Release unlocks and closes the LOCK. The file stays; the instance
// directory's removal takes it.
func (h *Held) Release() error {
	if h == nil || h.f == nil {
		return nil
	}
	err := errors.Join(unlockFile(h.f), h.f.Close())
	h.f = nil
	return err
}

// Dead reports whether the instance in dir is dead (rows A13, A31 to A33,
// A37): its LOCK is absent, or exists and can be locked. A LOCK held by
// another party, the instance or another probe, is live, and so is one the
// probe cannot open (EACCES; a sharing violation on Windows): the caller's
// dial decides. The probe never waits, never removes anything, and releases
// its own lock before it returns.
func Dead(dir string) bool {
	path := filepath.Join(dir, Name)
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		return errors.Is(err, fs.ErrNotExist)
	}
	defer func() { discard(r.Close()) }()
	f, err := r.OpenFile(Name, os.O_RDWR, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	if err != nil {
		return false
	}
	defer func() { discard(f.Close()) }()
	if lockFile(f) != nil {
		return false
	}
	discard(unlockFile(f))
	return true
}

func discard(error) {}
