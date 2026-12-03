package main

// The Windows service is a per-user Task Scheduler task that starts at the
// user's logon and runs as that user, with no elevation for any step
// (docs/decisions/0026-MADR-run-the-windows-service-as-the-logged-in-user.md).
// This file compiles on every OS, so its logic is tested everywhere against a
// fake task; taskscheduler.New answers service.ErrUnsupported off Windows.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"github.com/maccavelli/go-selfupdate-lib/selfupdate"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service/taskscheduler"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
)

// windowsTask is what this package uses of *taskscheduler.Task: the update
// seams plus registration, the switch and status. Tests use a fake, since the
// library's own fakes are internal to it.
type windowsTask interface {
	selfupdate.Lifecycle
	selfupdate.Reconciler
	service.Detacher
	Register(ctx context.Context, product, definition string) error
	Definition(ctx context.Context, product string) (string, error)
	Delete(ctx context.Context, product string) error
	Enable(ctx context.Context, product string) error
	Status(ctx context.Context, product string) (taskscheduler.Status, error)
}

var _ windowsTask = (*taskscheduler.Task)(nil)

// windowsTaskPath is the task's full path in Task Scheduler (D1).
const windowsTaskPath = `\` + cmdName

// The stop and health bounds of D7: the library refuses a stop grace that is
// not shorter than the poll timeout it is spent inside.
const (
	windowsStopGrace   = 30 * time.Second
	windowsPollTimeout = 40 * time.Second
)

// windowsTaskSchedulerOptions are the Windows job's options (D5, D7). The
// health probe expects target's state; empty target means this executable,
// as on Linux.
func windowsTaskSchedulerOptions(target string) taskscheduler.Options {
	probe := service.HealthProbe(probeServiceHealth)
	if target != "" {
		probe = probeServiceHealthAt(target)
	}
	return taskscheduler.Options{
		Name:        cmdName,
		Probe:       probe,
		Poll:        service.PollOptions{Interval: 250 * time.Millisecond, Timeout: windowsPollTimeout},
		RewritePath: true,
		RequestStop: requestServiceShutdown,
		StopGrace:   windowsStopGrace,
	}
}

// newWindowsTaskFn builds the task, its health probe expecting target (see
// windowsTaskSchedulerOptions). Tests replace it with a fake.
var newWindowsTaskFn = func(target string) (windowsTask, error) {
	t, err := taskscheduler.New(windowsTaskSchedulerOptions(target))
	if err != nil {
		return nil, err
	}
	return t, nil
}

// windowsTaskTargetFn resolves the logon user, as DOMAIN\name, and the
// working directory the task is rendered for. Tests replace it, so a run on
// any OS renders a Windows definition without reading this machine's account.
var windowsTaskTargetFn = func() (logonUser, workDir string, err error) {
	u, err := user.Current()
	if err != nil {
		return "", "", fmt.Errorf("resolve the logged-on user: %w", err)
	}
	return u.Username, config.DefaultCacheDir(), nil
}

// ensureTaskWorkDirFn creates the task's working directory, which must exist
// before the task first starts (0026-PLAN Phase 1, carried to Phase 2).
var ensureTaskWorkDirFn = func(dir string) error { return os.MkdirAll(dir, 0o700) }

// cleanupWindowsArtifactsFn removes what a removed task leaves: the
// service.state file, and the .cmd wrapper of versions older than the SCM
// service. Tests replace it so they never touch the operator's files.
var cleanupWindowsArtifactsFn = func() {
	removeFileOrWarn(filepath.Join(config.DefaultConfigDir(), "magictools-service.cmd"))
	cleanupServiceArtifacts()
}

// installWindows registers the logon task for binPath, starts it and waits
// for it (D1 to D5). An existing task is left alone unless --force; with
// --force the stored definition is kept and registered again if the new one
// fails. A fresh task that fails is deleted.
func installWindows(binPath string) error {
	ctx, cancel := serviceActionContext(context.Background())
	defer cancel()
	return withServiceLock(ctx, productionServiceLabel, func(ctx context.Context) error {
		return installWindowsLocked(ctx, strings.ReplaceAll(binPath, "/", `\`))
	})
}

func installWindowsLocked(ctx context.Context, binPath string) error {
	// D11: nothing is registered beside the legacy LocalSystem service, and a
	// failed detection is not taken for its absence.
	if err := refuseWhileLegacySCM(); err != nil {
		return err
	}
	logonUser, workDir, err := windowsTaskTargetFn()
	if err != nil {
		return err
	}
	def := defaultWindowsTaskDefinition(windowsTaskOptions{BinPath: binPath, User: logonUser, WorkDir: workDir})
	definition, err := renderWindowsTaskDefinition(def)
	if err != nil {
		return err
	}
	task, err := newWindowsTaskFn(binPath)
	if err != nil {
		return err
	}
	previous, err := task.Definition(ctx, cmdName)
	existed := err == nil
	if err != nil && !errors.Is(err, service.ErrNotInstalled) {
		return taskPermissionError("read", err)
	}
	if existed && !forceServiceInstall {
		fmt.Printf("Task %s already exists.\nUse --force to overwrite for upgrades.\n", windowsTaskPath)
		return nil
	}
	// D14: refused before anything changes, once install is going to
	// register this definition.
	if err := refuseExpandedServiceEnv(def.Args, os.LookupEnv); err != nil {
		return err
	}
	wasRunning := false
	if existed {
		if wasRunning, err = task.Running(ctx, cmdName); err != nil {
			return err
		}
		if err := task.Stop(ctx, cmdName); err != nil {
			return err
		}
	}
	rollback := func() error { return rollbackWindowsInstall(ctx, task, existed, wasRunning, previous) }
	if err := ensureTaskWorkDirFn(def.WorkDir); err != nil {
		err = fmt.Errorf("create the task's working directory %s: %w", def.WorkDir, err)
		if existed {
			return errors.Join(err, rollback())
		}
		return err
	}
	if err := task.Register(ctx, cmdName, definition); err != nil {
		err = taskPermissionError("register", err)
		if existed {
			return errors.Join(err, rollback())
		}
		return err
	}
	err = task.Start(ctx, cmdName)
	if err == nil {
		err = task.WaitHealthy(ctx, cmdName)
	}
	if err != nil {
		return errors.Join(fmt.Errorf("windows task install failed: %w", err), rollback())
	}
	fmt.Printf("✓ Windows logon task installed and started\n")
	fmt.Printf("  Task:  %s (runs as %s at logon; no elevation)\n", windowsTaskPath, logonUser)
	fmt.Printf("  Check: %s service status\n", cmdName)
	return nil
}

// windowsRollbackTimeout bounds a rollback: a stop and a health wait of the
// previous definition, each up to the 40-second poll timeout, with room for
// the library's settle window and the registrations.
const windowsRollbackTimeout = 3 * windowsPollTimeout

// rollbackWindowsInstall undoes a failed install: it ends what the new
// definition started, then registers the previous definition again and
// starts it when it was running, or deletes a task that did not exist. It
// runs on its own bounded context, because the install's may already have
// ended, and the library acts on no ended context (Phase 2 review finding 2).
func rollbackWindowsInstall(parent context.Context, task windowsTask, existed, wasRunning bool, previous string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), windowsRollbackTimeout)
	defer cancel()
	var errs []error
	if err := task.Stop(ctx, cmdName); err != nil && !errors.Is(err, service.ErrNotInstalled) {
		errs = append(errs, err)
	}
	if !existed {
		if err := task.Delete(ctx, cmdName); err != nil {
			errs = append(errs, err)
		}
		return errors.Join(errs...)
	}
	if err := task.Register(ctx, cmdName, previous); err != nil {
		return errors.Join(append(errs, fmt.Errorf("register the previous definition again: %w", err))...)
	}
	if wasRunning {
		err := task.Start(ctx, cmdName)
		if err == nil {
			err = task.WaitHealthy(ctx, cmdName)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("start the previous definition again: %w", err))
		}
	}
	return errors.Join(errs...)
}

// taskPermissionError explains a denied step: a per-user task needs no
// elevation, so a denial means the task belongs to another account or a
// policy forbids it (state table, "Registration denied").
func taskPermissionError(step string, err error) error {
	if !errors.Is(err, service.ErrPermission) {
		return err
	}
	return fmt.Errorf("%s the task %s: Task Scheduler denied it. A per-user task needs no elevation, so "+
		"check whether another account created %s, or a policy forbids scheduled tasks: %w",
		step, windowsTaskPath, windowsTaskPath, err)
}

// uninstallWindows stops and deletes the task, then removes the service's
// state; an absent task is success and changes nothing (D5, state table).
func uninstallWindows() error {
	ctx, cancel := serviceActionContext(context.Background())
	defer cancel()
	return withServiceLock(ctx, productionServiceLabel, uninstallWindowsLocked)
}

// uninstallWindowsLocked removes the task and deals with the legacy SCM
// service in D11's order (uninstallWithLegacySCM).
func uninstallWindowsLocked(ctx context.Context) error {
	return uninstallWithLegacySCM(ctx, removeWindowsTask)
}

func removeWindowsTask(ctx context.Context) error {
	task, err := newWindowsTaskFn("")
	if err != nil {
		return err
	}
	installed, err := task.Installed(ctx, cmdName)
	if err != nil {
		return taskPermissionError("query", err)
	}
	if !installed {
		fmt.Printf("Task %s is not installed\n", windowsTaskPath)
		return nil
	}
	if err := task.Stop(ctx, cmdName); err != nil && !errors.Is(err, service.ErrNotInstalled) {
		return err
	}
	if err := task.Delete(ctx, cmdName); err != nil {
		return taskPermissionError("delete", err)
	}
	cleanupWindowsArtifactsFn()
	fmt.Println("✓ Windows logon task removed")
	return nil
}

// enableBeforeStart enables the Windows task before `service start` and
// `service restart` (D5): Task Scheduler refuses to run a task an earlier
// `service stop` disabled, and the library re-enables only a task its own
// Stop, in this process, disabled. Other platforms' jobs are left alone.
func enableBeforeStart(ctx context.Context, life serviceLifecycle) error {
	platform, ok := life.(*platformServiceLifecycle)
	if !ok {
		return nil
	}
	task, ok := platform.job.(windowsTask)
	if !ok {
		return nil
	}
	return task.Enable(ctx, cmdName)
}
