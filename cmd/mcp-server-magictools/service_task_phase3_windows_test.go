//go:build windows

// The Windows dispatch of D8 and Phase 3 step 6 exists only on Windows, so
// these tests run there, against the fake task.

package main

import (
	"context"
	"slices"
	"testing"

	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service"
)

// D8: update sees a task that runs this binary as installed.
func TestWindowsUpdateSamePath(t *testing.T) {
	f := &fakeWindowsTask{installed: true, xml: wantTaskXML(t)}
	useFakeWindowsTask(t, f)
	l := &updateLifecycle{target: testTaskBin, job: f}
	installed, err := l.Installed(context.Background(), cmdName)
	if err != nil || !installed {
		t.Fatalf("installed = %t, %v, want true for a task that runs the target", installed, err)
	}
}

// D8: a task that runs another binary is absent to update. What leaves it
// untouched after that is the library updater's contract for an absent
// service (it neither stops nor reconciles one); this pins the answer it acts
// on.
func TestWindowsUpdateForeignTaskIsAbsent(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: true, running: true, xml: wantTaskXML(t)}
	useFakeWindowsTask(t, f)
	l := &updateLifecycle{target: `C:\elsewhere\mcp-server-magictools.exe`, job: f}
	installed, err := l.Installed(context.Background(), cmdName)
	if err != nil || installed {
		t.Fatalf("installed = %t, %v, want false for a task that runs another binary", installed, err)
	}
}

// Review (Phase 3) important: `service stop` must not depend on reading the
// task's definition. A task whose definition this code cannot reduce to one
// Exec is still stopped.
func TestWindowsStopNeedsNoDefinition(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: true, running: true, xml: twoExecDefinition(t)}
	useFakeWindowsTask(t, f)
	if err := runSharedServiceAction(context.Background(), serviceActionStop); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if f.running || slices.Contains(f.calls, "definition") {
		t.Fatalf("calls = %v running = %t, want stopped without reading the definition", f.calls, f.running)
	}
}

// D8: an update run inside the service hands off, because the task is seen.
func TestWindowsHandOffSeesTask(t *testing.T) {
	f := &fakeWindowsTask{installed: true, xml: wantTaskXML(t)}
	useFakeWindowsTask(t, f)
	old := handOffIfInside
	t.Cleanup(func() { handOffIfInside = old })
	asked := false
	handOffIfInside = func(context.Context, service.Detacher, service.HandOff) (service.Detached, bool, error) {
		asked = true
		return service.Detached{}, false, nil
	}
	if _, err := handOffUpdate(context.Background(), testTaskBin, []string{"update"}); err != nil {
		t.Fatal(err)
	}
	if !asked {
		t.Fatal("handOffUpdate did not offer the handoff for an installed task")
	}
}

// Phase 3 step 6: on Windows the service's expected executable, which the
// shared start, restart and health probe use, is the task's command.
func TestWindowsExpectedExecutableIsTheTaskCommand(t *testing.T) {
	f := &fakeWindowsTask{installed: true, xml: wantTaskXML(t)}
	useFakeWindowsTask(t, f)
	got, err := expectedServiceExecutable()
	if err != nil || got != testTaskBin {
		t.Fatalf("expected executable = %q, %v, want %s", got, err, testTaskBin)
	}
}

// D10: `service status` on Windows reads the task.
func TestWindowsObserveManagerReadsTask(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: true, running: true, pids: []uint32{4242}, xml: wantTaskXML(t)}
	useFakeWindowsTask(t, f)
	got := observeManagerStatus(context.Background())
	if !got.Registered || got.Process != "4242" || got.Err != nil {
		t.Fatalf("observation = %+v, want registered with process 4242", got)
	}
}
