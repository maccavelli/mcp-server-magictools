//go:build windows

// Package db provides functionality for the db subsystem.
package db

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// staleProcessAccess is what the cleanup needs on a stale instance's handle: to wait on it (liveness and exit), to
// keep its pid from being reused while it checks the executable, and to end it.
const staleProcessAccess = windows.PROCESS_TERMINATE | windows.SYNCHRONIZE | windows.PROCESS_QUERY_LIMITED_INFORMATION

// staleExitWaitMillis is how long, in milliseconds, the cleanup waits for an ended stale instance to exit, as the Unix
// path waits three seconds.
const staleExitWaitMillis = 3000

var dbLockFile *os.File

// AcquireLock is undocumented but satisfies standard structural requirements.
func AcquireLock(path string) error {
	lockPath := filepath.Join(path, "LOCK.magic")

	// Open exclusively preventing concurrent reads via Windows filesystem bounds natively
	f, err := os.OpenFile(filepath.Clean(lockPath), os.O_CREATE|os.O_RDWR, 0o600) //nolint:gosec // lock path is under controlled database directory
	if err != nil {
		return fmt.Errorf("database is locked by another instance (open error): %w", err)
	}

	h := windows.Handle(f.Fd())
	var overlapped windows.Overlapped
	err = windows.LockFileEx(h, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &overlapped)
	if err != nil {
		closeFileOrWarn(f, "lock")
		return fmt.Errorf("database is locked by another instance: %w", err)
	}

	dbLockFile = f
	return nil
}

func releaseOSLock(f *os.File) error {
	h := windows.Handle(f.Fd())
	var overlapped windows.Overlapped
	return windows.UnlockFileEx(h, 0, 1, 0, &overlapped)
}

// storeLockHeld reports whether another process holds LOCK.magic.
// A lock this process acquires during the probe is released. A probe that
// cannot be made is treated as held, so the caller does not signal.
func storeLockHeld(path string) bool {
	f, err := os.Open(filepath.Join(path, "LOCK.magic")) //nolint:gosec // lock path is under the store directory
	if err != nil {
		return !os.IsNotExist(err)
	}
	defer closeFileOrWarn(f, "lock-probe")
	h := windows.Handle(f.Fd())
	var overlapped windows.Overlapped
	err = windows.LockFileEx(h, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &overlapped)
	if err != nil {
		return true
	}
	if err := windows.UnlockFileEx(h, 0, 1, 0, &overlapped); err != nil {
		slog.Warn("failed to release lock probe", "error", err)
		return true
	}
	return false
}

func cleanupStaleProcess(path string) error {
	pidFile := filepath.Join(path, "server.pid")
	data, err := os.ReadFile(filepath.Clean(pidFile)) //nolint:gosec // pid path is under controlled database directory
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	rec, ok := parsePIDFile(data)
	if !ok {
		return nil
	}

	selfExe, err := selfExecutable()
	if err != nil {
		selfExe = ""
	}
	lockHeld := storeLockHeld(path)

	// One handle for the check and the kill: while it is open, Windows does not give the pid to another process.
	h, err := openStaleProcess(rec.PID)
	if err != nil {
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) { // no process has this pid
			return applyCleanup(decideCleanup(rec.PID, os.Getpid(), lockHeld, false, "", selfExe, nil), pidFile)
		}
		// Refused (another user's or an elevated process, for example): it cannot be checked, so it is left (0016).
		slog.Warn("Cannot open the process recorded in server.pid; leaving it", "pid", rec.PID, "error", err)
		return nil
	}
	defer closeProcessHandle(h, rec.PID)

	alive := processAlive(h)
	exe, exeErr := "", error(nil)
	if alive {
		exe, exeErr = lookupExecutable(rec.PID) // the handle keeps this pid on the process it opened
	}
	decision := decideCleanup(rec.PID, os.Getpid(), lockHeld, alive, exe, selfExe, exeErr)
	if decision != cleanupSignal {
		return applyCleanup(decision, pidFile)
	}

	// Alive, not us, lock not held, executable matches: end that process, through the same handle.
	endStaleProcess(h, rec.PID)
	return removePIDFile(pidFile)
}

// applyCleanup carries out a decision that ends nothing.
func applyCleanup(decision cleanupDecision, pidFile string) error {
	if decision == cleanupRemove {
		return removePIDFile(pidFile)
	}
	return nil
}

// openStaleProcess opens the pid with staleProcessAccess. A pid outside Windows' range is reported as
// ERROR_INVALID_PARAMETER, as OpenProcess reports a pid no process has.
func openStaleProcess(pid int) (windows.Handle, error) {
	if pid <= 0 || uint64(pid) > math.MaxUint32 {
		return 0, windows.ERROR_INVALID_PARAMETER
	}
	return windows.OpenProcess(staleProcessAccess, false, uint32(pid)) //nolint:gosec // range checked above
}

// processAlive reports whether the process behind h is still running. An exited process whose object is held open
// by some handle is not alive.
func processAlive(h windows.Handle) bool {
	ev, err := windows.WaitForSingleObject(h, 0)
	return err == nil && ev == uint32(windows.WAIT_TIMEOUT)
}

// endStaleProcess ends the process behind h and waits up to staleExitWaitMillis for it to exit. Failures are logged; the
// caller removes server.pid either way, as the Unix path does after its last signal.
func endStaleProcess(h windows.Handle, pid int) {
	slog.Warn("Stale instance detected; terminating it", "pid", pid)
	if err := windows.TerminateProcess(h, 1); err != nil {
		slog.Warn("Failed to terminate stale instance", "pid", pid, "error", err)
		return
	}
	ev, err := windows.WaitForSingleObject(h, staleExitWaitMillis)
	if err != nil || ev != windows.WAIT_OBJECT_0 {
		slog.Warn("Stale instance did not exit in time", "pid", pid, "event", ev, "error", err)
		return
	}
	slog.Info("Stale instance terminated", "pid", pid)
}

func closeProcessHandle(h windows.Handle, pid int) {
	if err := windows.CloseHandle(h); err != nil {
		slog.Warn("Failed to close the stale instance's process handle", "pid", pid, "error", err)
	}
}
