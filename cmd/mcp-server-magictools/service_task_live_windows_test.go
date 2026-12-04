//go:build windows

package main

import (
	"context"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"testing"
	"time"

	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service/taskscheduler"
	"golang.org/x/sys/windows"
)

// liveTaskEnv opts in to the live Task Scheduler test.
const liveTaskEnv = "MAGICTOOLS_LIVE_TASK_TEST"

// TestLiveTaskRegistersWithoutElevation registers, on the real Task
// Scheduler, a scratch task rendered by this program's renderer
// (docs/decisions/0026-MADR-run-the-windows-service-as-the-logged-in-user.md,
// Confirmation), as a standard user: it reads it back, compares it, reads its
// command from the stored form, starts it, reads its status, stops it, and
// deletes it. The scratch task is never \mcp-server-magictools, and its action
// is Windows' own timeout.exe, never this module's binary. It calls
// taskscheduler.New directly, past the TestMain guard, because it is opt-in:
// set MAGICTOOLS_LIVE_TASK_TEST=1 and run it from a non-elevated process.
func TestLiveTaskRegistersWithoutElevation(t *testing.T) {
	if os.Getenv(liveTaskEnv) != "1" {
		t.Skipf("set %s=1 and run from a non-elevated process to run the live Task Scheduler test", liveTaskEnv)
	}
	if windows.GetCurrentProcessToken().IsElevated() {
		t.Fatal("this process is elevated; the test proves registration without elevation, so run it non-elevated")
	}
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("%s-live-%d", cmdName, os.Getpid())
	helper := filepath.Join(os.Getenv("SystemRoot"), "System32", "timeout.exe")
	definition, err := renderWindowsTaskDefinition(windowsTaskDefinition{
		User: u.Username, Command: helper, Args: []string{"/t", "120", "/nobreak"}, WorkDir: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := taskscheduler.New(taskscheduler.Options{
		Name: name, Poll: service.PollOptions{Interval: 250 * time.Millisecond, Timeout: 40 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	t.Cleanup(func() {
		_ = task.Stop(ctx, name) //nolint:errcheck // best effort before the delete; the delete is checked
		if err := task.Delete(ctx, name); err != nil {
			t.Errorf("delete the scratch task %s: %v", name, err)
		}
	})

	if err := task.Register(ctx, name, definition); err != nil {
		t.Fatalf("register as a standard user: %v", err)
	}
	stored, err := task.Definition(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	diffs, err := taskscheduler.DiffDefinitions(stored, definition)
	if err != nil || len(diffs) != 0 {
		t.Fatalf("stored definition differs from the rendered one: %v %+v", err, diffs)
	}
	cmd, err := taskExecCommand(stored)
	if err != nil || !sameWindowsPath(cmd, helper) {
		t.Fatalf("command read from the stored form = %q, %v, want %s", cmd, err, helper)
	}

	if err := task.Start(ctx, name); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := task.WaitHealthy(ctx, name); err != nil {
		t.Fatalf("wait healthy: %v", err)
	}
	st, err := task.Status(ctx, name)
	if err != nil || !st.Installed || !st.Running || len(st.PIDs) == 0 {
		t.Fatalf("status while running = %+v, %v", st, err)
	}
	if err := task.Stop(ctx, name); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if st, err = task.Status(ctx, name); err != nil || st.Running || !st.Disabled {
		t.Fatalf("status after stop = %+v, %v, want stopped and disabled", st, err)
	}
}
