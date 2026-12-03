//go:build windows

package main

import (
	"errors"
	"fmt"
	"testing"

	"golang.org/x/sys/windows"
)

// D11: only "does not exist" reads as absent. Access denied, or any other
// error opening the service, is an error, never absent; no error is present.
func TestLegacySCMLookupResult(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		present bool
		wantErr bool
	}{
		{"opened", nil, true, false},
		{"does not exist", windows.ERROR_SERVICE_DOES_NOT_EXIST, false, false},
		{"wrapped does not exist", fmt.Errorf("open: %w", windows.ERROR_SERVICE_DOES_NOT_EXIST), false, false},
		{"access denied", windows.ERROR_ACCESS_DENIED, false, true},
		{"invalid name", windows.ERROR_INVALID_NAME, false, true},
	}
	for _, c := range cases {
		present, err := legacyLookupResult(c.err)
		if present != c.present || (err != nil) != c.wantErr {
			t.Errorf("%s: present = %t err = %v, want present %t error %t", c.name, present, err, c.present, c.wantErr)
		}
	}
}

// Phase 4 review important: a stop control the service cannot take now
// (pending start or stop, or a control it refuses) does not end the removal;
// the delete still follows. Any other error does.
func TestLegacyStopControlTolerated(t *testing.T) {
	for _, err := range []error{nil, windows.ERROR_SERVICE_NOT_ACTIVE, windows.ERROR_SERVICE_CANNOT_ACCEPT_CTRL, windows.ERROR_INVALID_SERVICE_CONTROL} {
		if !legacyStopControlTolerated(err) {
			t.Errorf("%v ends the removal, want it to go on to the delete", err)
		}
	}
	if legacyStopControlTolerated(windows.ERROR_ACCESS_DENIED) {
		t.Error("access denied was tolerated")
	}
}

// Phase 4 review: a delete of a service that has not stopped, or one already
// marked for deletion, is reported as pending, never as removed.
func TestLegacyDeleteOutcome(t *testing.T) {
	cases := []struct {
		name      string
		deleteErr error
		stopped   bool
		pending   bool
		fails     bool
	}{
		{"stopped and deleted", nil, true, false, false},
		{"deleted while still running", nil, false, true, true},
		{"already marked for deletion", windows.ERROR_SERVICE_MARKED_FOR_DELETE, false, true, true},
		{"delete refused", windows.ERROR_ACCESS_DENIED, true, false, true},
	}
	for _, c := range cases {
		err := legacyDeleteOutcome(c.deleteErr, c.stopped)
		if (err != nil) != c.fails || errors.Is(err, errLegacyDeletePending) != c.pending {
			t.Errorf("%s: err = %v, want fails %t pending %t", c.name, err, c.fails, c.pending)
		}
	}
}
