package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// D11: install refuses while the legacy LocalSystem service exists, names the
// two elevated commands that remove it, and registers nothing.
func TestInstallWindowsRefusesWhileLegacySCMExists(t *testing.T) {
	f := &fakeWindowsTask{}
	useFakeWindowsTask(t, f)
	useLegacySCM(t, &fakeLegacySCM{present: true})
	err := installWindows(testTaskBin)
	if !errors.Is(err, errLegacySCMPresent) {
		t.Fatalf("err = %v, want errLegacySCMPresent", err)
	}
	for _, want := range []string{"sc.exe stop MagicToolsService", "sc.exe delete MagicToolsService"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %q, want it to name %q", err, want)
		}
	}
	if len(f.calls) != 0 {
		t.Fatalf("calls = %v: install touched the task while the legacy service exists", f.calls)
	}
}

// D11: a detection error other than "does not exist" is reported, not taken
// for absent: install stops there.
func TestLegacySCMDetectionErrorIsNotAbsent(t *testing.T) {
	f := &fakeWindowsTask{}
	useFakeWindowsTask(t, f)
	probe := errors.New("open the service: access denied")
	useLegacySCM(t, &fakeLegacySCM{err: probe})
	if err := installWindows(testTaskBin); !errors.Is(err, probe) {
		t.Fatalf("err = %v, want the detection error", err)
	}
	if slices.Contains(f.calls, "register") {
		t.Fatalf("calls = %v: install went on after a failed detection", f.calls)
	}
}

// D11: not elevated, uninstall removes the task, prints the commands, and
// exits nonzero; the legacy service is left for the elevated shell.
func TestUninstallWindowsLegacyNotElevated(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: true, running: true, xml: wantTaskXML(t)}
	useFakeWindowsTask(t, f)
	legacy := &fakeLegacySCM{present: true}
	useLegacySCM(t, legacy)
	err := uninstallWindows()
	if !errors.Is(err, errLegacySCMPresent) || !strings.Contains(err.Error(), "sc.exe delete MagicToolsService") {
		t.Fatalf("err = %v, want errLegacySCMPresent with the commands", err)
	}
	if f.installed || legacy.removed {
		t.Fatalf("task installed = %t, legacy removed = %t: want the task removed and the legacy service left", f.installed, legacy.removed)
	}
}

// D11, state table: elevated, uninstall stops and deletes the legacy
// service, then removes the task.
func TestUninstallWindowsLegacyElevatedRemoves(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: true, xml: wantTaskXML(t)}
	useFakeWindowsTask(t, f)
	legacy := &fakeLegacySCM{present: true, elevated: true, log: &f.calls}
	useLegacySCM(t, legacy)
	if err := uninstallWindows(); err != nil {
		t.Fatal(err)
	}
	if f.installed || !legacy.removed {
		t.Fatalf("task installed = %t, legacy removed = %t: want both removed", f.installed, legacy.removed)
	}
	if i, j := slices.Index(f.calls, "legacy-remove"), slices.Index(f.calls, "delete"); i < 0 || j < 0 || i > j {
		t.Fatalf("calls = %v, want the legacy service removed before the task", f.calls)
	}
}

// Phase 4 review: a failed elevated removal is an error, and nothing claims
// the legacy service was removed; the task is still removed.
func TestUninstallWindowsLegacyRemoveFails(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: true, xml: wantTaskXML(t)}
	useFakeWindowsTask(t, f)
	boom := errors.New("the service cannot be deleted")
	legacy := &fakeLegacySCM{present: true, elevated: true, removeErr: boom}
	useLegacySCM(t, legacy)
	err := uninstallWindows()
	if !errors.Is(err, boom) || legacy.removed {
		t.Fatalf("err = %v removed = %t, want the removal error and nothing removed", err, legacy.removed)
	}
	if f.installed {
		t.Fatal("the task was left installed after the legacy removal failed")
	}
}

// Phase 4 review: a task removal that fails still reports the legacy
// service, so the elevated step is not lost.
func TestUninstallWindowsTaskErrorStillReportsLegacy(t *testing.T) {
	taskErr := errors.New("task scheduler: query failed")
	useFakeWindowsTask(t, &fakeWindowsTask{installedErr: taskErr})
	useLegacySCM(t, &fakeLegacySCM{present: true})
	err := uninstallWindows()
	if !errors.Is(err, taskErr) || !errors.Is(err, errLegacySCMPresent) {
		t.Fatalf("err = %v, want both the task error and errLegacySCMPresent", err)
	}
}

// D11: with no task, uninstall still deals with the legacy service.
func TestUninstallWindowsLegacyWithoutTask(t *testing.T) {
	useFakeWindowsTask(t, &fakeWindowsTask{})
	useLegacySCM(t, &fakeLegacySCM{present: true})
	if err := uninstallWindows(); !errors.Is(err, errLegacySCMPresent) {
		t.Fatalf("err = %v, want errLegacySCMPresent", err)
	}
}

// D11: doctor reports the legacy service and where its data was left, and
// deletes nothing.
func TestDoctorReportsLegacySCM(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: true, xml: wantTaskXML(t)}
	useFakeWindowsTask(t, f)
	legacy := &fakeLegacySCM{present: true}
	useLegacySCM(t, legacy)
	lines, issues := windowsDoctorReport(context.Background(), testTaskBin)
	text := strings.Join(lines, "\n")
	for _, want := range []string{"MagicToolsService", "sc.exe delete MagicToolsService", legacySystemProfileData} {
		if !strings.Contains(text, want) {
			t.Errorf("report lacks %q:\n%s", want, text)
		}
	}
	if issues != 1 || legacy.removed {
		t.Errorf("issues = %d removed = %t, want 1 issue and nothing deleted\n%s", issues, legacy.removed, text)
	}
	legacy.present = false
	if _, issues := windowsDoctorReport(context.Background(), testTaskBin); issues != 0 {
		t.Errorf("issues with no legacy service = %d, want 0", issues)
	}
	legacy.err = errors.New("access denied")
	if lines, issues := windowsDoctorReport(context.Background(), testTaskBin); issues != 1 || !strings.Contains(strings.Join(lines, "\n"), "access denied") {
		t.Errorf("a detection error: issues = %d lines = %q, want it reported", issues, lines)
	}
}
