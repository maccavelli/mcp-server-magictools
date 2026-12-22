package runtimemetrics

import "syscall"

// hostCPU holds nothing on macOS: x/sys has no host_statistics (row C3).
type hostCPU struct{}

// utilization is unsupported on macOS (row C3).
func (*hostCPU) utilization() (float64, error) { return 0, errUnsupported }

// residentBytes is unsupported on macOS: x/sys has no task_info (row C3).
func residentBytes() (int64, error) { return 0, errUnsupported }

// processCPUSeconds is the process's user plus system CPU time.
func processCPUSeconds() (float64, error) {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0, err
	}
	return float64(ru.Utime.Nano()+ru.Stime.Nano()) / 1e9, nil
}
