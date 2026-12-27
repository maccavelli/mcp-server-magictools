package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-selfupdate-lib/selfupdate"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service/taskscheduler"

	"github.com/maccavelli/mcp-server-magictools/internal/configtest"
)

// TestMain keeps every test of this package away from the real Task
// Scheduler: on Windows the service's task is read by update, status, doctor,
// refresh and the expected executable, and a test that has not installed a
// fake gets this error rather than reading the machine's task
// (0026-PLAN Phase 3).
//
// It also isolates the binary from the operator's real configuration and
// data, and fails the run if a test reaches them anyway:
// TestMiddlewaresAndHandlers calls config.New("", ""), which read the
// machine's real config.yaml, or wrote the default template there, before
// this existed (0056-PLAN deviation 16).
func TestMain(m *testing.M) {
	guard, err := configtest.Isolate()
	if err != nil {
		fmt.Fprintf(os.Stderr, "TestMain: %v\n", err)
		os.Exit(1)
	}
	newWindowsTaskFn = func(string) (windowsTask, error) {
		return nil, errors.New("a test reached the real Task Scheduler: install a fake with useFakeWindowsTask")
	}
	// Nor the real Service Control Manager, where the legacy service may
	// really exist (0026-PLAN Phase 4).
	newLegacySCMFn = func() legacySCM { return reachedRealSCM{} }
	os.Exit(guard.Finish(m.Run()))
}

// reachedRealSCM is the guard TestMain installs for the legacy service.
type reachedRealSCM struct{}

func (reachedRealSCM) Present() (bool, error) {
	return false, errors.New("a test reached the real Service Control Manager: install a fake with useLegacySCM")
}
func (reachedRealSCM) Elevated() bool { return false }
func (reachedRealSCM) Remove(context.Context) error {
	return errors.New("a test reached the real Service Control Manager: install a fake with useLegacySCM")
}

// fakeLegacySCM stands in for the legacy LocalSystem service (D11).
type fakeLegacySCM struct {
	present   bool
	err       error
	elevated  bool
	removeErr error
	removed   bool
	// log, when set, records "legacy-remove" in a shared call order.
	log *[]string
}

func (l *fakeLegacySCM) Present() (bool, error) { return l.present, l.err }
func (l *fakeLegacySCM) Elevated() bool         { return l.elevated }
func (l *fakeLegacySCM) Remove(context.Context) error {
	if l.log != nil {
		*l.log = append(*l.log, "legacy-remove")
	}
	if l.removeErr != nil {
		return l.removeErr
	}
	l.removed, l.present = true, false
	return nil
}

// useLegacySCM points the legacy-service check at l.
func useLegacySCM(t *testing.T, l *fakeLegacySCM) {
	t.Helper()
	old := newLegacySCMFn
	newLegacySCMFn = func() legacySCM { return l }
	t.Cleanup(func() { newLegacySCMFn = old })
}

// useWindowsTaskFor installs a fake task whose one Exec command is bin.
func useWindowsTaskFor(t *testing.T, bin string) *fakeWindowsTask {
	t.Helper()
	x, err := renderWindowsTaskDefinition(windowsTaskDefinition{
		User: testTaskUser, Command: bin, Args: []string{serveSubcommand}, WorkDir: testTaskWorkDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeWindowsTask{installed: true, enabled: true, xml: x}
	useFakeWindowsTask(t, f)
	return f
}

// useAbsentWindowsTask installs a fake for a machine with no task.
func useAbsentWindowsTask(t *testing.T) {
	t.Helper()
	useFakeWindowsTask(t, &fakeWindowsTask{})
}

// fakeWindowsTask stands in for *taskscheduler.Task, whose own fakes are
// internal to the library. It follows the library's documented behaviour
// (taskscheduler/lifecycle.go): Stop disables an enabled task and records it,
// Start enables again only a task this Task's Stop disabled and refuses any
// other disabled task, Register enables, Enable clears the record.
type fakeWindowsTask struct {
	calls        []string
	registered   []string
	installed    bool
	enabled      bool
	running      bool
	stopDisabled bool
	xml          string
	failStarts   int
	registerErr  error
	// honourCtx makes Stop, Register and Delete refuse an ended context,
	// as the library's do (lifecycle.go, register.go).
	honourCtx bool
	// onHealth runs at the start of WaitHealthy; unhealthy then fails it.
	onHealth  func()
	unhealthy bool
	// targets records the probe target each construction was given.
	targets []string
	// installedErr fails Installed.
	installedErr error
	// reconcileResult is what Reconcile returns; restored records what
	// Restore was handed.
	reconcileResult selfupdate.ReconcileResult
	restored        []selfupdate.ReconcileResult
	// lastResult and pids feed Status.
	lastResult int32
	pids       []uint32
}

func (f *fakeWindowsTask) call(s string) { f.calls = append(f.calls, s) }

func (f *fakeWindowsTask) notInstalled() error {
	return fmt.Errorf("%w: fake task", service.ErrNotInstalled)
}

func (f *fakeWindowsTask) Installed(context.Context, string) (bool, error) {
	f.call("installed")
	if f.installedErr != nil {
		return false, f.installedErr
	}
	return f.installed, nil
}

func (f *fakeWindowsTask) Running(context.Context, string) (bool, error) { return f.running, nil }

func (f *fakeWindowsTask) Stop(ctx context.Context, _ string) error {
	f.call("stop")
	if f.honourCtx && ctx.Err() != nil {
		return ctx.Err()
	}
	if !f.installed {
		return f.notInstalled()
	}
	if f.enabled {
		f.enabled, f.stopDisabled = false, true
	}
	f.running = false
	return nil
}

func (f *fakeWindowsTask) Start(context.Context, string) error {
	f.call("start")
	if !f.installed {
		return f.notInstalled()
	}
	if f.stopDisabled {
		f.enabled, f.stopDisabled = true, false
	}
	if !f.enabled {
		return fmt.Errorf("%w: fake task", taskscheduler.ErrTaskDisabled)
	}
	if f.failStarts > 0 {
		f.failStarts--
		return errors.New("fake start failure")
	}
	f.running = true
	return nil
}

func (f *fakeWindowsTask) WaitHealthy(context.Context, string) error {
	f.call("health")
	if f.onHealth != nil {
		f.onHealth()
	}
	if f.unhealthy {
		return fmt.Errorf("%w: fake task never became healthy", service.ErrTimeout)
	}
	if !f.running {
		return fmt.Errorf("%w: fake task is not running", service.ErrUnhealthy)
	}
	return nil
}

func (f *fakeWindowsTask) Reconcile(context.Context, string, string) (selfupdate.ReconcileResult, error) {
	f.call("reconcile")
	return f.reconcileResult, nil
}

func (f *fakeWindowsTask) Restore(_ context.Context, _ string, receipt selfupdate.ReconcileResult) error {
	f.call("restore")
	f.restored = append(f.restored, receipt)
	return nil
}

func (f *fakeWindowsTask) Inside(context.Context) (bool, error) { return false, nil }

func (f *fakeWindowsTask) Detach(context.Context, service.HandOff) (service.Detached, error) {
	return service.Detached{}, errors.New("fake task does not detach")
}

func (f *fakeWindowsTask) Register(ctx context.Context, _, definition string) error {
	f.call("register")
	if f.honourCtx && ctx.Err() != nil {
		return ctx.Err()
	}
	if f.registerErr != nil {
		return f.registerErr
	}
	f.registered = append(f.registered, definition)
	// The definition sets the task's switch (register.go): Settings/Enabled
	// false keeps it disabled, anything else enables it.
	f.installed, f.xml = true, definition
	f.enabled = !strings.Contains(definition, settingsDisabledLine)
	return nil
}

// settingsDisabledLine is how the renderer writes a disabled switch.
const settingsDisabledLine = "    <Enabled>false</Enabled>\n"

// storedDeclaration is how Task Scheduler's get_Xml begins a stored
// definition (the library's testdata/definitions/*.stored.xml).
const storedDeclaration = `<?xml version="1.0" encoding="UTF-16"?>` + "\n"

// storedForm is a definition as Definition returns it: with the declaration
// Task Scheduler adds.
func storedForm(definition string) string {
	if strings.HasPrefix(definition, "<?xml") {
		return definition
	}
	return storedDeclaration + definition
}

func (f *fakeWindowsTask) Definition(context.Context, string) (string, error) {
	f.call("definition")
	if !f.installed {
		return "", f.notInstalled()
	}
	return storedForm(f.xml), nil
}

func (f *fakeWindowsTask) Delete(ctx context.Context, _ string) error {
	f.call("delete")
	if f.honourCtx && ctx.Err() != nil {
		return ctx.Err()
	}
	f.installed = false
	return nil
}

func (f *fakeWindowsTask) Enable(context.Context, string) error {
	f.call("enable")
	if !f.installed {
		return f.notInstalled()
	}
	f.enabled, f.stopDisabled = true, false
	return nil
}

func (f *fakeWindowsTask) Status(context.Context, string) (taskscheduler.Status, error) {
	if !f.installed {
		return taskscheduler.Status{}, nil
	}
	return taskscheduler.Status{
		Installed: true, Enabled: f.enabled, Disabled: !f.enabled, Running: f.running,
		PIDs: f.pids, LastResult: f.lastResult,
	}, nil
}

var _ windowsTask = (*fakeWindowsTask)(nil)

const (
	testTaskBin     = `C:\bin\mcp-server-magictools.exe`
	testTaskUser    = `EXAMPLE\user`
	testTaskWorkDir = `C:\Users\user\AppData\Local\mcp-server-magictools`
)

// useFakeWindowsTask points install and uninstall at f, a scratch lock
// directory, a fixed user and working directory, and recorders for the work
// directory and the uninstall cleanup, so no test touches this machine.
func useFakeWindowsTask(t *testing.T, f *fakeWindowsTask) (workDirs *[]string, cleaned *int) {
	t.Helper()
	oldTask, oldTarget, oldEnsure, oldClean := newWindowsTaskFn, windowsTaskTargetFn, ensureTaskWorkDirFn, cleanupWindowsArtifactsFn
	oldLock, oldForce, oldJob := serviceLockDir, forceServiceInstall, newPlatformJobFn
	t.Cleanup(func() {
		newWindowsTaskFn, windowsTaskTargetFn, ensureTaskWorkDirFn, cleanupWindowsArtifactsFn = oldTask, oldTarget, oldEnsure, oldClean
		serviceLockDir, forceServiceInstall, newPlatformJobFn = oldLock, oldForce, oldJob
	})
	dir := t.TempDir()
	serviceLockDir = func() (string, error) { return dir, nil }
	useLegacySCM(t, &fakeLegacySCM{}) // no legacy service unless a test says so
	newWindowsTaskFn = func(target string) (windowsTask, error) {
		f.targets = append(f.targets, target)
		return f, nil
	}
	newPlatformJobFn = func() (selfupdate.Lifecycle, error) { return f, nil }
	windowsTaskTargetFn = func() (string, string, error) { return testTaskUser, testTaskWorkDir, nil }
	workDirs, cleaned = &[]string{}, new(int)
	ensureTaskWorkDirFn = func(dir string) error {
		*workDirs = append(*workDirs, dir)
		f.call("workdir")
		return nil
	}
	cleanupWindowsArtifactsFn = func() { *cleaned++ }
	forceServiceInstall = false
	return workDirs, cleaned
}

func wantTaskXML(t *testing.T) string {
	t.Helper()
	x, err := renderWindowsTaskDefinition(defaultWindowsTaskDefinition(windowsTaskOptions{
		BinPath: testTaskBin, User: testTaskUser, WorkDir: testTaskWorkDir,
	}))
	if err != nil {
		t.Fatal(err)
	}
	return x
}

// D3 and the review's carried case: a fresh install creates the working
// directory before it registers, registers the rendered definition, starts
// the task and waits for it.
func TestInstallWindowsFreshCreatesWorkDirThenRegisters(t *testing.T) {
	f := &fakeWindowsTask{}
	workDirs, _ := useFakeWindowsTask(t, f)
	if err := installWindows(testTaskBin); err != nil {
		t.Fatal(err)
	}
	want := []string{"definition", "workdir", "register", "start", "health"}
	if !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls = %v, want %v", f.calls, want)
	}
	if !reflect.DeepEqual(*workDirs, []string{testTaskWorkDir}) {
		t.Errorf("work dirs = %v, want [%s]", *workDirs, testTaskWorkDir)
	}
	if len(f.registered) != 1 || f.registered[0] != wantTaskXML(t) {
		t.Errorf("registered = %q, want the rendered definition", f.registered)
	}
}

func TestInstallWindowsExistingTaskWithoutForce(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: true, running: true, xml: "<Task>previous</Task>"}
	useFakeWindowsTask(t, f)
	if err := installWindows(testTaskBin); err != nil {
		t.Fatal(err)
	}
	if want := []string{"definition"}; !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls = %v, want %v: an existing task without --force is left alone", f.calls, want)
	}
}

func TestInstallWindowsForceRestoresPreviousOnFailure(t *testing.T) {
	const previous = "<Task>previous</Task>"
	f := &fakeWindowsTask{installed: true, enabled: true, running: true, xml: previous, failStarts: 1}
	useFakeWindowsTask(t, f)
	forceServiceInstall = true
	err := installWindows(testTaskBin)
	if err == nil {
		t.Fatal("install --force succeeded although the new task failed to start")
	}
	// The previous definition is registered again as Definition returned it.
	if want := []string{wantTaskXML(t), storedForm(previous)}; !reflect.DeepEqual(f.registered, want) {
		t.Fatalf("registered = %q, want the new definition then the previous one", f.registered)
	}
	if f.xml != storedForm(previous) || !f.running {
		t.Errorf("after rollback xml = %q running = %t, want the previous definition running", f.xml, f.running)
	}
}

func TestInstallWindowsRollsBack(t *testing.T) {
	f := &fakeWindowsTask{failStarts: 1}
	useFakeWindowsTask(t, f)
	if err := installWindows(testTaskBin); err == nil {
		t.Fatal("install succeeded although the task failed to start")
	}
	if !slices.Contains(f.calls, "delete") || f.installed {
		t.Fatalf("calls = %v installed = %t, want the fresh task deleted", f.calls, f.installed)
	}
}

func TestInstallWindowsPermissionDenied(t *testing.T) {
	f := &fakeWindowsTask{registerErr: fmt.Errorf("%w: access denied", service.ErrPermission)}
	useFakeWindowsTask(t, f)
	err := installWindows(testTaskBin)
	if !errors.Is(err, service.ErrPermission) {
		t.Fatalf("err = %v, want service.ErrPermission", err)
	}
	for _, want := range []string{windowsTaskPath, "no elevation"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %q, want it to name %q", err, want)
		}
	}
	for _, c := range []string{"start", "stop", "delete"} {
		if slices.Contains(f.calls, c) {
			t.Errorf("calls = %v: a denied registration changed something (%s)", f.calls, c)
		}
	}
}

func TestWindowsUninstallStopsThenDeletes(t *testing.T) {
	f := &fakeWindowsTask{installed: true, enabled: true, running: true}
	_, cleaned := useFakeWindowsTask(t, f)
	if err := uninstallWindows(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"installed", "stop", "delete"}; !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls = %v, want %v", f.calls, want)
	}
	if f.installed || f.running || *cleaned != 1 {
		t.Errorf("installed = %t running = %t cleanups = %d, want removed, stopped, cleaned once", f.installed, f.running, *cleaned)
	}
}

func TestWindowsUninstallAbsent(t *testing.T) {
	f := &fakeWindowsTask{}
	_, cleaned := useFakeWindowsTask(t, f)
	if err := uninstallWindows(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"installed"}; !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls = %v, want %v", f.calls, want)
	}
	if *cleaned != 0 {
		t.Errorf("cleanups = %d, want none for an absent task", *cleaned)
	}
}

// Review finding 1: install waits for the binary it registered, not for the
// CLI that runs install, so `--bin-path` naming another copy can succeed.
func TestInstallWindowsProbesTheInstalledBinary(t *testing.T) {
	f := &fakeWindowsTask{}
	useFakeWindowsTask(t, f)
	if err := installWindows(testTaskBin); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.targets, []string{testTaskBin}) {
		t.Fatalf("probe targets = %q, want [%s]", f.targets, testTaskBin)
	}
}

// Review finding 2: rollback still runs when the install's own context has
// ended, so a fresh task that never became healthy is deleted.
func TestInstallWindowsRollsBackAfterTheInstallContextEnds(t *testing.T) {
	f := &fakeWindowsTask{honourCtx: true, unhealthy: true}
	useFakeWindowsTask(t, f)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f.onHealth = cancel // the install's budget runs out during the health wait
	if err := installWindowsLocked(ctx, testTaskBin); err == nil {
		t.Fatal("install succeeded although the task never became healthy")
	}
	if f.installed {
		t.Fatalf("calls = %v: the fresh task was left registered after the install context ended", f.calls)
	}
}

// State table "Install fails after Register (start or health)": an unhealthy
// fresh task is deleted.
func TestInstallWindowsRollsBackWhenUnhealthy(t *testing.T) {
	f := &fakeWindowsTask{unhealthy: true}
	useFakeWindowsTask(t, f)
	if err := installWindows(testTaskBin); err == nil {
		t.Fatal("install succeeded although the task never became healthy")
	}
	if f.installed || !slices.Contains(f.calls, "delete") {
		t.Fatalf("calls = %v installed = %t, want the fresh task deleted", f.calls, f.installed)
	}
}

// Review minor 5: a denied query in uninstall is explained as install's is.
func TestWindowsUninstallPermissionDeniedExplains(t *testing.T) {
	f := &fakeWindowsTask{installedErr: fmt.Errorf("%w: access denied", service.ErrPermission)}
	useFakeWindowsTask(t, f)
	err := uninstallWindows()
	if !errors.Is(err, service.ErrPermission) || !strings.Contains(err.Error(), "no elevation") {
		t.Fatalf("err = %v, want service.ErrPermission explained", err)
	}
}

// D5, D7: the Windows job's options.
func TestWindowsTaskSchedulerOptionsFollowD7(t *testing.T) {
	o := windowsTaskSchedulerOptions("")
	if o.Name != cmdName || !o.RewritePath || o.Probe == nil || o.RequestStop == nil {
		t.Fatalf("options = %+v, want Name %q, RewritePath, a probe and a stop request", o, cmdName)
	}
	if o.Poll.Timeout != 40*time.Second || o.StopGrace != 30*time.Second || o.Poll.Interval != 250*time.Millisecond {
		t.Errorf("poll = %+v grace = %s, want timeout 40s, interval 250ms, grace 30s", o.Poll, o.StopGrace)
	}
	if o.StopGrace >= o.Poll.Timeout {
		t.Errorf("grace %s is not shorter than the timeout %s, which the library refuses", o.StopGrace, o.Poll.Timeout)
	}
}
