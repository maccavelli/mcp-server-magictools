package main

// Update, refresh, status and doctor on the Windows logon task
// (docs/decisions/0026-MADR-run-the-windows-service-as-the-logged-in-user.md
// D8 to D10, D14). Like service_task.go it compiles on every OS; the GOOS
// dispatch into it is in update_service.go, service_identity.go,
// service_status.go and service.go.

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service/taskscheduler"
)

// taskActions is the part of a task definition taskExecCommand reads.
type taskActions struct {
	Actions struct {
		Exec []struct {
			Command string `xml:"Command"`
		} `xml:"Exec"`
		Other []struct {
			XMLName xml.Name
		} `xml:",any"`
	} `xml:"Actions"`
}

// errNotOneExec marks a task definition that is not one Exec action, which
// this program does not manage (D8).
var errNotOneExec = errors.New("the task is not one Exec action, which is the only kind managed")

// taskExecCommand returns the command of the definition's one Exec action,
// without surrounding quotes. A definition with any other action, or more
// than one, is refused, as the library refuses it (D8).
func taskExecCommand(definition string) (string, error) {
	// Task Scheduler returns a stored definition with an XML declaration that
	// says UTF-16 (the library's testdata/definitions/*.stored.xml), though
	// the COM API hands over decoded text; the library reads it the same way
	// (definition.go, flatten).
	d := xml.NewDecoder(strings.NewReader(definition))
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	var t taskActions
	if err := d.Decode(&t); err != nil {
		return "", fmt.Errorf("read the task definition: %w", err)
	}
	if len(t.Actions.Exec) != 1 || len(t.Actions.Other) != 0 {
		return "", fmt.Errorf("%w: the task %s has %d Exec and %d other actions",
			errNotOneExec, windowsTaskPath, len(t.Actions.Exec), len(t.Actions.Other))
	}
	cmd := strings.TrimSpace(t.Actions.Exec[0].Command)
	if len(cmd) > 1 && strings.HasPrefix(cmd, `"`) && strings.HasSuffix(cmd, `"`) {
		cmd = cmd[1 : len(cmd)-1]
	}
	return cmd, nil
}

// sameWindowsPath compares two Windows paths as the library's Reconcile
// does: case-insensitively with either separator, then by file identity.
func sameWindowsPath(a, b string) bool {
	norm := func(p string) string { return strings.TrimRight(strings.ReplaceAll(p, "/", `\`), `\`) }
	return strings.EqualFold(norm(a), norm(b)) || service.SameExecutable(a, b)
}

// windowsTaskCommand is the task's Exec command: on Windows, the service's
// expected executable, as the plist's program is on darwin (Phase 3 step 6).
func windowsTaskCommand(ctx context.Context) (string, error) {
	task, err := newWindowsTaskFn("")
	if err != nil {
		return "", err
	}
	definition, err := task.Definition(ctx, cmdName)
	if err != nil {
		return "", err
	}
	return taskExecCommand(definition)
}

// windowsTaskTargets reports whether the task exists and runs target (D8):
// a task that runs another binary is absent to an update.
func windowsTaskTargets(ctx context.Context, target string) (bool, error) {
	cmd, err := windowsTaskCommand(ctx)
	if errors.Is(err, service.ErrNotInstalled) || errors.Is(err, errNotOneExec) {
		// Absent, or not one Exec action, so not this binary's task (D8).
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return sameWindowsPath(cmd, target), nil
}

// windowsRefreshBinaryFn is the binary refresh renders the definition for:
// this executable. Tests replace it.
var windowsRefreshBinaryFn = func() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve executable: %w", err)
	}
	if resolved, rerr := filepath.EvalSymlinks(self); rerr == nil {
		self = resolved
	}
	return self, nil
}

// refreshWindowsService renders the definition this binary ships, compares it
// with the stored one, and on a difference registers it, keeping the stored
// text in the receipt for restore (D9). An absent task is never created. A
// task `service stop` disabled is disabled again after the registration,
// which enables it.
func refreshWindowsService() (refreshReceipt, error) {
	ctx, cancel := serviceActionContext(context.Background())
	defer cancel()
	task, err := newWindowsTaskFn("")
	if err != nil {
		return refreshReceipt{}, err
	}
	stored, err := task.Definition(ctx, cmdName)
	if errors.Is(err, service.ErrNotInstalled) {
		return refreshReceipt{Changed: false, Detail: "no installed task"}, nil
	}
	if err != nil {
		return refreshReceipt{}, taskPermissionError("read", err)
	}
	bin, err := windowsRefreshBinaryFn()
	if err != nil {
		return refreshReceipt{}, err
	}
	if err := refuseForeignTask(stored, bin); err != nil {
		return refreshReceipt{}, err
	}
	logonUser, workDir, err := windowsTaskTargetFn()
	if err != nil {
		return refreshReceipt{}, err
	}
	def := defaultWindowsTaskDefinition(windowsTaskOptions{BinPath: strings.ReplaceAll(bin, "/", `\`), User: logonUser, WorkDir: workDir})
	if err := refuseExpandedServiceEnv(def.Args, os.LookupEnv); err != nil {
		return refreshReceipt{}, err
	}
	desired, err := renderWindowsTaskDefinition(def)
	if err != nil {
		return refreshReceipt{}, err
	}
	diffs, err := taskscheduler.DiffDefinitions(stored, desired)
	if err != nil {
		return refreshReceipt{}, fmt.Errorf("compare the task's definition: %w", err)
	}
	if len(diffs) == 0 {
		return refreshReceipt{Changed: false, Path: windowsTaskPath, Detail: "already current"}, nil
	}
	st, err := task.Status(ctx, cmdName)
	if err != nil {
		return refreshReceipt{}, taskPermissionError("read", err)
	}
	if st.Disabled {
		// Register sets the switch from the definition: render it off, so a
		// stopped task is never enabled, not even for a moment
		// (DiffDefinitions does not compare the switch).
		def.Disabled = true
		if desired, err = renderWindowsTaskDefinition(def); err != nil {
			return refreshReceipt{}, err
		}
	}
	if err := task.Register(ctx, cmdName, desired); err != nil {
		return refreshReceipt{}, taskPermissionError("register", err)
	}
	return refreshReceipt{
		Changed: true, Path: windowsTaskPath, BackupDefinition: stored,
		Detail: fmt.Sprintf("definition rewritten (%d differences)", len(diffs)),
	}, nil
}

// refuseForeignTask refuses a refresh of a task that does not run bin, the
// binary refreshing it: refresh rewrites only its own binary's task, as
// update reconciles only its own (D8; Q6 (a), MADR A3). The error names the
// binary the task runs and how to repoint it.
func refuseForeignTask(stored, bin string) error {
	cmd, err := taskExecCommand(stored)
	switch {
	case errors.Is(err, errNotOneExec):
		return fmt.Errorf("refresh changes nothing: %w; to replace it, run `service install --force` from the copy the "+
			"task should run", err)
	case err != nil:
		return err
	case !sameWindowsPath(cmd, bin):
		return fmt.Errorf("refresh changes nothing: the task %s runs %s, not this binary %s; to point it here, run "+
			"`service install --force` from this copy", windowsTaskPath, cmd, bin)
	}
	return nil
}

// restoreWindowsDefinition registers a stored definition again. The stored
// text carries the task's switch as it was, so it needs no Disable.
func restoreWindowsDefinition(ctx context.Context, task windowsTask, stored string) error {
	if err := task.Register(ctx, cmdName, stored); err != nil {
		return fmt.Errorf("restore the task's definition: %w", err)
	}
	return nil
}

// restoreWindowsReceipt is restoreServiceDefinition for a Windows receipt.
func restoreWindowsReceipt(r refreshReceipt) error {
	if !r.Changed {
		return nil
	}
	ctx, cancel := serviceActionContext(context.Background())
	defer cancel()
	task, err := newWindowsTaskFn("")
	if err != nil {
		return err
	}
	return restoreWindowsDefinition(ctx, task, r.BackupDefinition)
}

// windowsManagerObservation maps the task's status to `service status`'s
// fields (D10): registration is Installed, enabled is Enabled, the manager
// process is the first instance or "stopped", and loaded is whether Task
// Scheduler runs an instance.
func windowsManagerObservation(st taskscheduler.Status) managerObservation {
	process := managerStopped
	if len(st.PIDs) > 0 {
		process = strconv.FormatUint(uint64(st.PIDs[0]), 10)
	}
	return managerObservation{
		Registered: st.Installed, Loaded: st.Installed && st.Running,
		Enabled: strconv.FormatBool(st.Enabled), Process: process,
	}
}

func observeWindowsTask(ctx context.Context) managerObservation {
	task, err := newWindowsTaskFn("")
	if err != nil {
		return unknownManager(err)
	}
	st, err := task.Status(ctx, cmdName)
	if err != nil {
		return unknownManager(taskPermissionError("read", err))
	}
	return windowsManagerObservation(st)
}

// Last results that are not a failure: success, running now, never run.
const (
	taskResultRunning   = 0x41301
	taskResultNeverRuns = 0x41303
)

// windowsDoctorReport is `service doctor`'s Windows check: the task (D10)
// and the legacy SCM service (D11). Nothing needs elevation, and nothing is
// deleted.
func windowsDoctorReport(ctx context.Context, self string) ([]string, int) {
	lines, issues := windowsTaskDoctorReport(ctx, self)
	legacy, found := legacyDoctorReport()
	return append(lines, legacy...), issues + found
}

// windowsTaskDoctorReport checks the task (D10): its switch, its last result,
// and whether it runs self. Everything is read from Task Scheduler as the
// user.
func windowsTaskDoctorReport(ctx context.Context, self string) (lines []string, issues int) {
	task, err := newWindowsTaskFn("")
	if err != nil {
		return []string{fmt.Sprintf("  ✗ Could not query Task Scheduler: %v", err)}, 1
	}
	st, err := task.Status(ctx, cmdName)
	if err != nil {
		return []string{fmt.Sprintf("  ✗ Could not query Task Scheduler: %v", taskPermissionError("read", err))}, 1
	}
	if !st.Installed {
		return []string{fmt.Sprintf("  ✗ Windows logon task %s is not installed", windowsTaskPath)}, 1
	}
	lines = append(lines, fmt.Sprintf("  ✓ Windows logon task %s is installed", windowsTaskPath))
	if st.Disabled {
		issues++
		lines = append(lines, "  ✗ The task is disabled: `service stop` disables it, `service start` enables it")
	} else {
		lines = append(lines, "  ✓ The task is enabled")
	}
	// Shown as Windows shows a result: unsigned, in hex (an HRESULT such as
	// 0x8007010b is negative as an int32).
	result := uint32(st.LastResult) //nolint:gosec // G115: a reinterpretation of the same 32 bits, as Windows prints them
	switch result {
	case 0, taskResultRunning, taskResultNeverRuns:
		lines = append(lines, fmt.Sprintf("  ✓ The task's last result %#x is not a failure", result))
	default:
		issues++
		lines = append(lines, fmt.Sprintf("  ✗ The task's last run ended with last result %#x", result))
	}
	definition, err := task.Definition(ctx, cmdName)
	cmd := ""
	if err == nil {
		cmd, err = taskExecCommand(definition)
	}
	switch {
	case err != nil:
		issues++
		lines = append(lines, fmt.Sprintf("  ✗ Could not read the task's command: %v", err))
	case sameWindowsPath(cmd, self):
		lines = append(lines, fmt.Sprintf("  ✓ The task runs this binary (%s)", cmd))
	default:
		issues++
		lines = append(lines, fmt.Sprintf("  ✗ The task runs %s, not this binary %s", cmd, self))
	}
	return lines, issues
}

// refuseExpandedServiceEnv refuses a --service-env value holding %NAME% of a
// variable set in this environment: Task Scheduler expands it in the action's
// arguments, and %% does not escape it (MADR F25, D14). The error names the
// key and the variable, never the value.
func refuseExpandedServiceEnv(args []string, lookup func(string) (string, bool)) error {
	for i := 0; i+1 < len(args); i++ {
		if args[i] != serviceEnvArg {
			continue
		}
		key, value, _ := strings.Cut(args[i+1], "=")
		if name, ok := setVariableIn(value, lookup); ok {
			return fmt.Errorf("%s holds %%%s%%, a variable set in this environment, which Task Scheduler would "+
				"replace when it starts the task; set %s without it", key, name, key)
		}
	}
	return nil
}

// setVariableIn finds the first %NAME% in value whose NAME lookup reports
// set. Like the expansion, an unset name's closing % may open the next one.
func setVariableIn(value string, lookup func(string) (string, bool)) (string, bool) {
	start := strings.IndexByte(value, '%')
	for start >= 0 {
		end := strings.IndexByte(value[start+1:], '%')
		if end < 0 {
			return "", false
		}
		name := value[start+1 : start+1+end]
		if name != "" {
			if _, ok := lookup(name); ok {
				return name, true
			}
		}
		start += 1 + end
	}
	return "", false
}
