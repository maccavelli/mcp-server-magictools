//go:build windows

package lock

import (
	"errors"
	"os"
	"sync"
	"syscall"
	"unsafe"
)

// LockFileEx and UnlockFileEx through the standard library, since
// golang.org/x/sys is for runtimemetrics and collect only (row X3). They are
// resolved at first use, so nothing runs at import (row X1).
var (
	procsOnce        sync.Once
	procLockFileEx   *syscall.LazyProc
	procUnlockFileEx *syscall.LazyProc
)

func procs() (lockProc, unlockProc *syscall.LazyProc) {
	procsOnce.Do(func() {
		k := syscall.NewLazyDLL("kernel32.dll")
		procLockFileEx, procUnlockFileEx = k.NewProc("LockFileEx"), k.NewProc("UnlockFileEx")
	})
	return procLockFileEx, procUnlockFileEx
}

const (
	lockfileFailImmediately = 0x1
	lockfileExclusiveLock   = 0x2
)

// lockFile takes an exclusive LockFileEx lock without waiting.
func lockFile(f *os.File) error {
	ol := new(syscall.Overlapped)
	p, _ := procs()
	r, _, err := p.Call(f.Fd(), lockfileExclusiveLock|lockfileFailImmediately, 0, 1, 0, uintptr(unsafe.Pointer(ol))) //nolint:gosec // G103: LockFileEx and UnlockFileEx take the OVERLAPPED by address
	if r == 0 {
		return err
	}
	return nil
}

// Windows error numbers of another party's hold.
const (
	errorSharingViolation = syscall.Errno(32) // ERROR_SHARING_VIOLATION, at open
	errorLockViolation    = syscall.Errno(33) // ERROR_LOCK_VIOLATION, LockFileEx failing immediately
)

// contended reports whether err is another party's hold.
func contended(err error) bool {
	return errors.Is(err, errorLockViolation) || errors.Is(err, errorSharingViolation)
}

func unlockFile(f *os.File) error {
	ol := new(syscall.Overlapped)
	_, p := procs()
	r, _, err := p.Call(f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(ol))) //nolint:gosec // G103: LockFileEx and UnlockFileEx take the OVERLAPPED by address
	if r == 0 {
		return err
	}
	return nil
}
