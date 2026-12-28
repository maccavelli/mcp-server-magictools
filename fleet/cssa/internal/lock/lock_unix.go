//go:build unix

package lock

import (
	"errors"
	"os"
	"syscall"
)

// lockFile takes an exclusive advisory lock without waiting: flock with
// LOCK_EX|LOCK_NB, 0044 section 4's mechanism, through the standard library,
// since golang.org/x/sys is for runtimemetrics and collect only (row X3).
func lockFile(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) } //nolint:gosec // G115: a file descriptor fits an int

func unlockFile(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_UN) } //nolint:gosec // G115: a file descriptor fits an int

// contended reports whether err is another party's hold: flock's
// EWOULDBLOCK (EAGAIN on Linux, the same value).
func contended(err error) bool {
	return errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN)
}
