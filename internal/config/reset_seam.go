//go:build magictoolstestseam

package config

import "time"

// SetAtomicRenameForTest installs fn as the atomic rename and returns a restore.
func SetAtomicRenameForTest(fn func(oldPath, newPath string) error) func() {
	prev := renamePath
	renamePath = fn
	return func() { renamePath = prev }
}

// SetResetClockForTest installs fn as the backup-name clock and returns a restore.
func SetResetClockForTest(fn func() time.Time) func() {
	prev := resetClock
	resetClock = fn
	return func() { resetClock = prev }
}
