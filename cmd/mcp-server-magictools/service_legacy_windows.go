//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// legacyStopWait bounds the wait for the legacy service to stop before it is
// deleted; it matches the 35 s stop hint the SCM service gave.
const legacyStopWait = 35 * time.Second

// errLegacyDeletePending marks a legacy service that is marked for deletion
// but not gone: Windows removes it once it has stopped.
var errLegacyDeletePending = errors.New("the legacy service " + windowsServiceName +
	" is marked for deletion and is removed once it stops; until then it may still hold the IDE port")

type systemLegacySCM struct{}

func newSystemLegacySCM() legacySCM { return systemLegacySCM{} }

// Present opens the service manager with SC_MANAGER_CONNECT and the service
// with SERVICE_QUERY_STATUS, which a standard user holds; never mgr.Connect,
// which needs an administrator (MADR F3, D11).
func (systemLegacySCM) Present() (bool, error) {
	m, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return false, fmt.Errorf("open the service manager: %w", err)
	}
	defer func() { _ = windows.CloseServiceHandle(m) }() //nolint:errcheck // a query handle; nothing to flush
	name, err := windows.UTF16PtrFromString(windowsServiceName)
	if err != nil {
		return false, err
	}
	s, err := windows.OpenService(m, name, windows.SERVICE_QUERY_STATUS)
	if err == nil {
		_ = windows.CloseServiceHandle(s) //nolint:errcheck // a query handle; nothing to flush
	}
	return legacyLookupResult(err)
}

// legacyLookupResult maps OpenService's error: none is present, "does not
// exist" is absent, anything else (access denied included) is an error.
func legacyLookupResult(err error) (bool, error) {
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST):
		return false, nil
	}
	return false, fmt.Errorf("open the service %s: %w", windowsServiceName, err)
}

func (systemLegacySCM) Elevated() bool { return windows.GetCurrentProcessToken().IsElevated() }

// Remove stops the legacy service, waits up to legacyStopWait for it to stop,
// and deletes it. It needs an administrator, which Elevated checked.
func (systemLegacySCM) Remove(ctx context.Context) error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect to the service manager: %w", err)
	}
	defer func() { _ = m.Disconnect() }() //nolint:errcheck // closing the manager after the change
	s, err := m.OpenService(windowsServiceName)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = s.Close() }() //nolint:errcheck // closing the service handle after the change
	if _, err := s.Control(svc.Stop); !legacyStopControlTolerated(err) {
		return fmt.Errorf("stop: %w", err)
	}
	stopped := false
	deadline := time.Now().Add(legacyStopWait)
	for !stopped && time.Now().Before(deadline) {
		st, err := s.Query()
		if err != nil {
			break
		}
		if stopped = st.State == svc.Stopped; stopped {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return legacyDeleteOutcome(s.Delete(), stopped)
}

// legacyStopControlTolerated reports whether removal goes on after the stop
// control: a service that is not running, or cannot take the control now
// (a pending start or stop), or refuses it, is still deleted; Windows removes
// it once it stops. mgr's Control returns these errors to its caller.
func legacyStopControlTolerated(err error) bool {
	return err == nil ||
		errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) ||
		errors.Is(err, windows.ERROR_SERVICE_CANNOT_ACCEPT_CTRL) ||
		errors.Is(err, windows.ERROR_INVALID_SERVICE_CONTROL)
}

// legacyDeleteOutcome is the removal's result: a delete of a service that has
// not stopped, or of one already marked for deletion, is pending, never
// reported as removed.
func legacyDeleteOutcome(deleteErr error, stopped bool) error {
	switch {
	case errors.Is(deleteErr, windows.ERROR_SERVICE_MARKED_FOR_DELETE):
		return fmt.Errorf("%w (it was already marked for deletion)", errLegacyDeletePending)
	case deleteErr != nil:
		return fmt.Errorf("delete: %w", deleteErr)
	case !stopped:
		return fmt.Errorf("%w (it had not stopped within %s)", errLegacyDeletePending, legacyStopWait)
	}
	return nil
}
