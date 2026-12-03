//go:build windows

package main

import (
	"fmt"
	"testing"

	"golang.org/x/sys/windows"
)

// 0026-PLAN Phase 2 step 11 (the errorlint finding): a lock violation is
// recognised when it arrives wrapped, and no other error is taken for one.
func TestServiceLockBusyMatchesWrappedViolation(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"bare violation", windows.ERROR_LOCK_VIOLATION, true},
		{"wrapped violation", fmt.Errorf("lock: %w", windows.ERROR_LOCK_VIOLATION), true},
		{"access denied", windows.ERROR_ACCESS_DENIED, false},
		{"wrapped access denied", fmt.Errorf("lock: %w", windows.ERROR_ACCESS_DENIED), false},
	}
	for _, c := range cases {
		if got := serviceLockBusy(c.err); got != c.want {
			t.Errorf("%s: serviceLockBusy = %t, want %t", c.name, got, c.want)
		}
	}
}
