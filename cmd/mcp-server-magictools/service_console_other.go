//go:build !windows

package main

// detachTaskConsole is Windows-only (D12); elsewhere serve keeps its terminal.
func detachTaskConsole() {}
