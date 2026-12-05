//go:build windows

// Package ui provides cross-platform terminal initialization for the MagicTools dashboard.
package ui

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

// virtualTerminalFlags are the console output modes the dashboard needs for ANSI colours and cursor moves.
const virtualTerminalFlags = windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING |
	windows.ENABLE_PROCESSED_OUTPUT |
	windows.ENABLE_WRAP_AT_EOL_OUTPUT

// EnableVirtualTerminalProcessing enables ANSI escape sequence support on Windows.
// This is required for PowerShell and CMD to correctly render colors and cursor moves.
// A stream that is not a console is skipped; a console that refuses the mode is reported.
func EnableVirtualTerminalProcessing() error {
	handles := []windows.Handle{windows.Handle(os.Stdout.Fd()), windows.Handle(os.Stderr.Fd())}
	return enableVirtualTerminal(handles, windows.GetConsoleMode, windows.SetConsoleMode)
}

// enableVirtualTerminal adds virtualTerminalFlags to each handle whose console mode can be read, and returns every
// set error, joined. get and set are parameters so the error handling can be tested without a console.
func enableVirtualTerminal(
	handles []windows.Handle,
	get func(windows.Handle, *uint32) error,
	set func(windows.Handle, uint32) error,
) error {
	var errs []error
	for _, h := range handles {
		var mode uint32
		if err := get(h, &mode); err != nil {
			continue // not a console
		}
		if err := set(h, mode|virtualTerminalFlags); err != nil {
			errs = append(errs, fmt.Errorf("set console mode on handle %d: %w", h, err))
		}
	}
	return errors.Join(errs...)
}
