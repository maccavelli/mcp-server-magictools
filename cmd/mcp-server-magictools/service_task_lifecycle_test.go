//go:build !darwin

// These tests drive `service start`, `stop` and `restart` through the shared
// controller with the fake task. They are excluded on darwin because the
// shared controller sends a darwin stop to launchd (service_lifecycle.go), and
// run on Linux and on Windows, where the Windows path is the one under test.

package main

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service"
)

// D5: a task an earlier `service stop` disabled, in another process, is
// enabled, started and waited for.
func TestWindowsStartEnablesThenWaits(t *testing.T) {
	f := &fakeWindowsTask{xml: wantTaskXML(t), installed: true}
	useFakeWindowsTask(t, f)
	if err := runSharedServiceAction(context.Background(), serviceActionStart); err != nil {
		t.Fatal(err)
	}
	// On Windows the shared controller first reads the definition for the
	// expected executable (Phase 3 step 6); the order pinned here is the rest.
	got := slices.DeleteFunc(slices.Clone(f.calls), func(c string) bool { return c == "definition" })
	if want := []string{"enable", "start", "health"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("calls = %v, want %v", f.calls, want)
	}
}

func TestWindowsStartNotInstalled(t *testing.T) {
	f := &fakeWindowsTask{}
	useFakeWindowsTask(t, f)
	err := runSharedServiceAction(context.Background(), serviceActionStart)
	if !errors.Is(err, service.ErrNotInstalled) {
		t.Fatalf("err = %v, want service.ErrNotInstalled", err)
	}
}

// D5, D13: stop leaves the task disabled, so neither the logon trigger nor
// the repeating trigger starts it again. What this pins is that `service
// stop` reaches the task's own Stop and nothing enables it after; that Stop
// disables, and that a disabled task stays so across logon, is the library's
// documented behaviour (taskscheduler/lifecycle.go), which the fake follows
// and Phase 0 probe P0-6 measured.
func TestWindowsStopDisablesAndPersists(t *testing.T) {
	f := &fakeWindowsTask{xml: wantTaskXML(t), installed: true, enabled: true, running: true}
	useFakeWindowsTask(t, f)
	if err := runSharedServiceAction(context.Background(), serviceActionStop); err != nil {
		t.Fatal(err)
	}
	st, err := f.Status(context.Background(), cmdName)
	if err != nil {
		t.Fatal(err)
	}
	if st.Running || !st.Disabled {
		t.Fatalf("status = %+v, want stopped and disabled", st)
	}
}

// D5: a stop of a task that is not running still reaches its Stop, which
// disables it (the library's behaviour, which the fake follows).
func TestWindowsStopNotRunning(t *testing.T) {
	f := &fakeWindowsTask{xml: wantTaskXML(t), installed: true, enabled: true}
	useFakeWindowsTask(t, f)
	if err := runSharedServiceAction(context.Background(), serviceActionStop); err != nil {
		t.Fatal(err)
	}
	if f.enabled {
		t.Fatal("a stop of a task that was not running left it enabled")
	}
}

// D5: restart ends enabled and running, also after an earlier stop.
func TestWindowsRestartEndsEnabled(t *testing.T) {
	f := &fakeWindowsTask{xml: wantTaskXML(t), installed: true}
	useFakeWindowsTask(t, f)
	if err := runSharedServiceAction(context.Background(), "restart"); err != nil {
		t.Fatal(err)
	}
	if !f.enabled || !f.running {
		t.Fatalf("enabled = %t running = %t, want both after restart", f.enabled, f.running)
	}
}
