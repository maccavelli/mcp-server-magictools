//go:build windows

package main

import (
	"log/slog"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Loaded lazily from kernel32 (D12).
var (
	kernel32Console           = windows.NewLazySystemDLL("kernel32.dll")
	procGetConsoleProcessList = kernel32Console.NewProc("GetConsoleProcessList")
	procFreeConsole           = kernel32Console.NewProc("FreeConsole")
)

// consoleProcessCount is GetConsoleProcessList's count of the processes
// attached to this process's console; it fails when there is no console.
func consoleProcessCount() (uint64, error) {
	if err := procGetConsoleProcessList.Find(); err != nil {
		return 0, err
	}
	var list [2]uint32
	r, _, err := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&list[0])), uintptr(len(list))) //nolint:gosec // G103: the documented call shape of a Win32 procedure
	if r == 0 {
		return 0, err
	}
	return uint64(r), nil
}

func freeConsole() error {
	if err := procFreeConsole.Find(); err != nil {
		return err
	}
	if r, _, err := procFreeConsole.Call(); r == 0 {
		return err
	}
	return nil
}

// detachTaskConsole frees the console a task-started serve was given (D12).
func detachTaskConsole() {
	freed, err := detachConsoleIfSole(consoleProcessCount, freeConsole)
	if err != nil {
		slog.Debug("serve: console not freed", "error", err)
		return
	}
	if freed {
		slog.Debug("serve: freed the console this process alone was attached to")
	}
}
