// Package runtimemetrics is the shared Go runtime and process sampler (0046
// MADR section 10, rows C3 and C6): heap, Go runtime memory, goroutines, GC
// and process CPU time, each supplied on every OS.
//
// Go runtime memory, runtime.go.memory.used, is runtime/metrics'
// /memory/classes/total:bytes less /memory/classes/heap/released:bytes
// (OpenTelemetry's go.memory.used). It is not the resident set size, which
// this package does not report. Process CPU time comes from getrusage on
// Linux and macOS and from GetProcessTimes (x/sys) on Windows. No /proc
// file is read.
//
// Host CPU utilization is not here: package runtimemetrics/hostcpu reports
// it, and a host that wants it registers that package too (row C7). Only
// hostcpu links gopsutil, so importing this package runs no gopsutil init
// (rows X1, X8).
//
// Register adds one observable instrument per runtime template, on a meter
// of scope cssa.runtime, to the engine's one sampler (section 10). A figure
// whose read fails is that instrument's collector_error alone (rows C2,
// C5). A second Register on one engine is ErrConflict (row C5).
package runtimemetrics
