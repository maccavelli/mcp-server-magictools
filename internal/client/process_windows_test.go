//go:build windows

package client

import (
	"os/exec"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

// 0026-MADR D12, amended 2026-12-03: a sub-server starts in its own process
// group and with no console window. A serve that freed its console (the
// task-started service) would otherwise give every console child a visible
// window of its own. The command is built, never started.
func TestPrepareCommandStartsChildrenWithoutAWindow(t *testing.T) {
	cmd := &exec.Cmd{}
	prepareCommand(cmd)
	if cmd.SysProcAttr == nil {
		t.Fatal("no SysProcAttr set")
	}
	flags := cmd.SysProcAttr.CreationFlags
	if flags&windows.CREATE_NO_WINDOW == 0 {
		t.Errorf("CreationFlags = %#x, want CREATE_NO_WINDOW", flags)
	}
	if flags&syscall.CREATE_NEW_PROCESS_GROUP == 0 {
		t.Errorf("CreationFlags = %#x, want CREATE_NEW_PROCESS_GROUP kept", flags)
	}
}
