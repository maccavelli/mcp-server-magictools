// Package runtimemetrics is the shared Go runtime and process sampler (0046
// MADR section 10, row C3): heap, goroutines, GC, process CPU time and
// resident memory, with each value the platform cannot supply reported as
// unavailable with unsupported_os, never as 0.
//
// What each OS supplies with the standard library and x/sys only (row C3):
// Linux reads resident memory and host CPU from /proc; macOS and Windows
// have no binding for them, so process.memory.resident and
// host.cpu.utilization report status "unavailable" with reason
// "unsupported_os". Process CPU time comes from getrusage on Linux and macOS
// and from GetProcessTimes (x/sys) on Windows.
//
// Register adds one observable instrument per runtime template, on a meter
// of scope cssa.runtime, to the engine's one sampler (section 10). An
// unsupported or not-yet-ready figure is observed with
// metric.Observer.ObserveUnavailable; a figure whose read fails is that
// instrument's collector_error alone (rows C2, C5). A second Register on one
// engine is ErrConflict (row C5).
package runtimemetrics
