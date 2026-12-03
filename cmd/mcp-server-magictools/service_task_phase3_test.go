package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/go-selfupdate-lib/selfupdate"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service/taskscheduler"
)

// useFakeWindowsRefresh adds, to useFakeWindowsTask, the binary refresh
// renders the definition for.
func useFakeWindowsRefresh(t *testing.T, f *fakeWindowsTask) {
	t.Helper()
	useFakeWindowsTask(t, f)
	old := windowsRefreshBinaryFn
	windowsRefreshBinaryFn = func() (string, error) { return testTaskBin, nil }
	t.Cleanup(func() { windowsRefreshBinaryFn = old })
}

// D8: the task's one Exec command is read from its definition.
func TestTaskExecCommandReadsTheOneExec(t *testing.T) {
	got, err := taskExecCommand(wantTaskXML(t))
	if err != nil || got != testTaskBin {
		t.Fatalf("command = %q, %v, want %s", got, err, testTaskBin)
	}
	if _, err := taskExecCommand(twoExecDefinition(t)); !errors.Is(err, errNotOneExec) {
		t.Errorf("two Exec actions: err = %v, want errNotOneExec", err)
	}
	comHandler := strings.Replace(wantTaskXML(t), "</Exec>", "</Exec><ComHandler><ClassId>{00000000-0000-0000-0000-000000000000}</ClassId></ComHandler>", 1)
	if _, err := taskExecCommand(comHandler); !errors.Is(err, errNotOneExec) {
		t.Errorf("an Exec and a ComHandler: err = %v, want errNotOneExec", err)
	}
	if _, err := taskExecCommand("<Task>"); err == nil || errors.Is(err, errNotOneExec) {
		t.Errorf("malformed XML: err = %v, want a read error", err)
	}
}

// Review (Phase 3) critical: Task Scheduler returns a stored definition with
// a UTF-16 declaration (the library's testdata/definitions/consumer.stored.xml,
// copied as testdata/task-consumer.stored.xml with its placeholder
// identifiers). Its command is read all the same.
func TestTaskExecCommandReadsStoredForm(t *testing.T) {
	stored, err := os.ReadFile(filepath.Join("testdata", "task-consumer.stored.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(stored), `<?xml version="1.0" encoding="UTF-16"?>`) {
		t.Fatal("the stored sample has lost its declaration")
	}
	got, err := taskExecCommand(string(stored))
	if err != nil || got != `C:\Windows\System32\timeout.exe` {
		t.Fatalf("command = %q, %v, want the sample's", got, err)
	}
}

// olderTaskXML is an earlier definition of this binary's task: the same
// command, one compared setting different (an ExecutionTimeLimit of PT72H).
func olderTaskXML(t *testing.T) string {
	t.Helper()
	return strings.Replace(wantTaskXML(t), "<ExecutionTimeLimit>PT0S</ExecutionTimeLimit>", "<ExecutionTimeLimit>PT72H</ExecutionTimeLimit>", 1)
}

// Q6 (a), MADR A3: refresh changes nothing when the task runs another binary,
// and says which, and how to repoint it.
func TestWindowsRefreshRefusesAForeignTask(t *testing.T) {
	foreign := strings.Replace(olderTaskXML(t), testTaskBin, `C:\elsewhere\mcp-server-magictools.exe`, 1)
	for name, stored := range map[string]string{"another binary": foreign, "not one Exec": twoExecDefinition(t)} {
		f := &fakeWindowsTask{installed: true, enabled: true, xml: stored}
		useFakeWindowsRefresh(t, f)
		_, err := refreshWindowsService()
		if err == nil {
			t.Errorf("%s: refresh succeeded", name)
			continue
		}
		if slices.Contains(f.calls, "register") {
			t.Errorf("%s: calls = %v, refresh registered over a task it does not own", name, f.calls)
		}
		if !strings.Contains(err.Error(), "service install --force") {
			t.Errorf("%s: err = %q, want it to say how to repoint the task", name, err)
		}
	}
	f := &fakeWindowsTask{installed: true, enabled: true, xml: foreign}
	useFakeWindowsRefresh(t, f)
	if _, err := refreshWindowsService(); err == nil || !strings.Contains(err.Error(), `C:\elsewhere\mcp-server-magictools.exe`) {
		t.Errorf("err = %v, want it to name the binary the task runs", err)
	}
}

// twoExecDefinition is the rendered definition with a second Exec action.
func twoExecDefinition(t *testing.T) string {
	t.Helper()
	return strings.Replace(wantTaskXML(t), "</Exec>", "</Exec><Exec><Command>C:\\second.exe</Command></Exec>", 1)
}

// D8: installed means the task exists and its command is this target, by
// Windows path rules (case-insensitive, either separator).
func TestWindowsTaskTargets(t *testing.T) {
	f := &fakeWindowsTask{installed: true, xml: wantTaskXML(t)}
	useFakeWindowsTask(t, f)
	cases := []struct {
		target string
		want   bool
	}{
		{testTaskBin, true},
		{strings.ToUpper(testTaskBin), true},
		{`C:/bin/mcp-server-magictools.exe`, true},
		{`C:\elsewhere\mcp-server-magictools.exe`, false},
	}
	for _, c := range cases {
		got, err := windowsTaskTargets(context.Background(), c.target)
		if err != nil || got != c.want {
			t.Errorf("target %s: %t, %v, want %t", c.target, got, err, c.want)
		}
	}
	// D8: a task that is not one Exec action is not this binary's: absent.
	f.xml = twoExecDefinition(t)
	if got, err := windowsTaskTargets(context.Background(), testTaskBin); err != nil || got {
		t.Errorf("two Exec actions: %t, %v, want false and no error", got, err)
	}
	f.installed = false
	if got, err := windowsTaskTargets(context.Background(), testTaskBin); err != nil || got {
		t.Errorf("absent task: %t, %v, want false", got, err)
	}
}

// D8, state table "update, binary moved": update's Reconcile and Restore are
// the task's, and Restore gets back the receipt Reconcile gave.
func TestWindowsUpdateRewriteAndRestore(t *testing.T) {
	receipt := selfupdate.ReconcileResult{Changed: true, Detail: "rewritten", State: taskscheduler.DefinitionBackup{Name: cmdName, XML: "<Task/>"}}
	f := &fakeWindowsTask{installed: true, xml: wantTaskXML(t), reconcileResult: receipt}
	l := &updateLifecycle{target: testTaskBin, job: f}
	got, err := l.Reconcile(context.Background(), cmdName, testTaskBin)
	if err != nil || !reflect.DeepEqual(got, receipt) {
		t.Fatalf("reconcile = %+v, %v, want the task's receipt", got, err)
	}
	if err := l.Restore(context.Background(), cmdName, got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.restored, []selfupdate.ReconcileResult{receipt}) {
		t.Fatalf("restored = %+v, want the receipt", f.restored)
	}
}

// D9: a stored definition that equals the rendered one is left alone.
func TestWindowsRefreshNoDiff(t *testing.T) {
	f := &fakeWindowsTask{installed: true, xml: wantTaskXML(t)}
	useFakeWindowsRefresh(t, f)
	receipt, err := refreshWindowsService()
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Changed || slices.Contains(f.calls, "register") {
		t.Fatalf("receipt = %+v calls = %v, want no change", receipt, f.calls)
	}
}

// D9: a stored definition that differs is replaced, the stored text kept in
// the receipt, and restore registers it again.
func TestWindowsRefreshRewritesAndRestores(t *testing.T) {
	stored := olderTaskXML(t)
	f := &fakeWindowsTask{installed: true, enabled: true, xml: stored}
	useFakeWindowsRefresh(t, f)
	receipt, err := refreshWindowsService()
	if err != nil {
		t.Fatal(err)
	}
	if !receipt.Changed || receipt.BackupDefinition != storedForm(stored) {
		t.Fatalf("receipt = %+v, want changed with the stored definition kept", receipt)
	}
	if want := []string{wantTaskXML(t)}; !reflect.DeepEqual(f.registered, want) {
		t.Fatalf("registered = %q, want the rendered definition", f.registered)
	}
	if err := restoreServiceDefinition(receipt); err != nil {
		t.Fatal(err)
	}
	if f.xml != storedForm(stored) {
		t.Fatalf("after restore the task holds %q, want %q", f.xml, storedForm(stored))
	}
}

// D9 with D5: Register sets the task's switch from the definition, so a
// refresh of a task `service stop` disabled registers it disabled; it is never
// enabled, not even between two calls, so no trigger starts it.
func TestWindowsRefreshKeepsADisabledTaskDisabled(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: false, xml: olderTaskXML(t)}
	useFakeWindowsRefresh(t, f)
	if _, err := refreshWindowsService(); err != nil {
		t.Fatal(err)
	}
	if f.enabled {
		t.Fatalf("calls = %v: refresh left a stopped task enabled", f.calls)
	}
	if len(f.registered) != 1 || !strings.Contains(f.registered[0], settingsDisabledLine) {
		t.Fatalf("registered = %q, want the definition registered with its switch off", f.registered)
	}
}

// D9: refresh never creates a task.
func TestWindowsRefreshAbsentCreatesNothing(t *testing.T) {
	f := &fakeWindowsTask{}
	useFakeWindowsRefresh(t, f)
	receipt, err := refreshWindowsService()
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Changed || f.installed || slices.Contains(f.calls, "register") {
		t.Fatalf("receipt = %+v calls = %v, want nothing created", receipt, f.calls)
	}
}

// D10: status fields come from the task's status.
func TestWindowsStatusFromTaskStatus(t *testing.T) {
	running := windowsManagerObservation(taskscheduler.Status{Installed: true, Enabled: true, Running: true, PIDs: []uint32{4242, 7}})
	want := managerObservation{Registered: true, Loaded: true, Enabled: "true", Process: "4242"}
	if running != want {
		t.Errorf("running = %+v, want %+v", running, want)
	}
	stopped := windowsManagerObservation(taskscheduler.Status{Installed: true, Disabled: true})
	want = managerObservation{Registered: true, Enabled: "false", Process: "stopped"}
	if stopped != want {
		t.Errorf("stopped = %+v, want %+v", stopped, want)
	}
	if absent := windowsManagerObservation(taskscheduler.Status{}); absent.Registered {
		t.Errorf("absent = %+v, want not registered", absent)
	}
	// D10: the manager process is the first PID or "stopped", nothing else.
	if noPID := windowsManagerObservation(taskscheduler.Status{Installed: true, Running: true}); noPID.Process != managerStopped {
		t.Errorf("running with no instance listed = %+v, want process %q", noPID, managerStopped)
	}
}

// D10: doctor reports the task, its switch, its last result and whether it
// runs this binary, all from Task Scheduler as the user.
func TestWindowsDoctorNeedsNoAdmin(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: false, xml: wantTaskXML(t), lastResult: 1}
	useFakeWindowsTask(t, f)
	lines, issues := windowsDoctorReport(context.Background(), testTaskBin)
	text := strings.Join(lines, "\n")
	for _, want := range []string{windowsTaskPath, "disabled", "last result 0x1", "runs this binary"} {
		if !strings.Contains(text, want) {
			t.Errorf("report lacks %q:\n%s", want, text)
		}
	}
	if issues != 2 {
		t.Errorf("issues = %d, want 2 (disabled, last result 0x1)\n%s", issues, text)
	}
	_, foreign := windowsDoctorReport(context.Background(), `C:\elsewhere\m.exe`)
	if foreign != 3 {
		t.Errorf("issues for another binary = %d, want 3", foreign)
	}
	// A failure HRESULT reads as Windows shows it, in hex.
	f.lastResult = int32(-2147024629) // 0x8007010B
	if lines, _ := windowsDoctorReport(context.Background(), testTaskBin); !strings.Contains(strings.Join(lines, "\n"), "0x8007010b") {
		t.Errorf("an HRESULT last result is not shown in hex:\n%s", strings.Join(lines, "\n"))
	}
	f.installed = false
	if lines, issues := windowsDoctorReport(context.Background(), testTaskBin); issues != 1 || !strings.Contains(strings.Join(lines, "\n"), "not installed") {
		t.Errorf("absent task: issues = %d lines = %q", issues, lines)
	}
}

// D14: a service-environment value holding %NAME% of a set variable is
// refused, naming the key and never the value; an unset name and
// percent-encoding are accepted.
func TestWindowsInstallRefusesExpandedServiceEnv(t *testing.T) {
	lookup := func(name string) (string, bool) {
		if strings.EqualFold(name, "SET_0026") {
			return "x", true
		}
		return "", false
	}
	cases := []struct {
		value   string
		refused bool
	}{
		{"http://localhost:47779/%SET_0026%/mcp", true},
		{"http://localhost:47779/%set_0026%/mcp", true},
		{"http://localhost:47779/%UNSET_0026%/mcp", false},
		{"http://localhost:47779/a%20b%20c/mcp", false},
		{"http://localhost:47779/%UNSET%SET_0026%/mcp", true},
		{"http://localhost:47779/mcp", false},
		// F25, as measured: %% is no escape, so %%NAME%% expands NAME.
		{"http://localhost:47779/%%SET_0026%%/mcp", true},
	}
	for _, c := range cases {
		args := []string{serveSubcommand, "--service-env", "MCP_SOC_URL=" + c.value}
		err := refuseExpandedServiceEnv(args, lookup)
		if (err != nil) != c.refused {
			t.Errorf("%s: err = %v, want refused %t", c.value, err, c.refused)
			continue
		}
		if err != nil && (!strings.Contains(err.Error(), "MCP_SOC_URL") || strings.Contains(err.Error(), "localhost")) {
			t.Errorf("%s: err = %q, want the key named and the value left out", c.value, err)
		}
	}

	f := &fakeWindowsTask{}
	useFakeWindowsTask(t, f)
	t.Setenv("ZZ_SET_0026", "x")
	t.Setenv("MCP_SOC_URL", "http://localhost:47779/%ZZ_SET_0026%/mcp")
	if err := installWindows(testTaskBin); err == nil || !strings.Contains(err.Error(), "MCP_SOC_URL") {
		t.Fatalf("install err = %v, want the expanded MCP_SOC_URL refused", err)
	}
	if slices.Contains(f.calls, "register") {
		t.Fatalf("calls = %v: install registered a definition it refused", f.calls)
	}
}

func TestWindowsRefreshRefusesExpandedServiceEnv(t *testing.T) {
	f := &fakeWindowsTask{installed: true, xml: olderTaskXML(t)}
	useFakeWindowsRefresh(t, f)
	t.Setenv("ZZ_SET_0026", "x")
	t.Setenv("MCP_REC_URL", "http://localhost:47669/%ZZ_SET_0026%/mcp")
	if _, err := refreshWindowsService(); err == nil || !strings.Contains(err.Error(), "MCP_REC_URL") {
		t.Fatalf("refresh err = %v, want the expanded MCP_REC_URL refused", err)
	}
	if slices.Contains(f.calls, "register") {
		t.Fatalf("calls = %v: refresh registered a definition it refused", f.calls)
	}
}

// State table "Install, task exists, no --force" with D14: an existing task
// without --force is left alone and install exits 0, whatever the
// environment holds; the refusal applies only to what would be registered.
func TestInstallWindowsExistingTaskWithoutForceIgnoresExpandedEnv(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: true, xml: wantTaskXML(t)}
	useFakeWindowsTask(t, f)
	t.Setenv("ZZ_SET_0026", "x")
	t.Setenv("MCP_SOC_URL", "http://localhost:47779/%ZZ_SET_0026%/mcp")
	if err := installWindows(testTaskBin); err != nil {
		t.Fatalf("install without --force over an existing task: %v, want exit 0", err)
	}
	if want := []string{"definition"}; !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls = %v, want %v", f.calls, want)
	}
}
