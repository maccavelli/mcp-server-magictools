package runtimemetrics

import "golang.org/x/sys/windows"

// hostCPU holds nothing on Windows: x/sys has no GetSystemTimes (row C3).
type hostCPU struct{}

// utilization is unsupported on Windows (row C3).
func (*hostCPU) utilization() (float64, error) { return 0, errUnsupported }

// residentBytes is unsupported on Windows: x/sys has no
// GetProcessMemoryInfo (row C3).
func residentBytes() (int64, error) { return 0, errUnsupported }

// filetime100ns is a FILETIME duration in 100 ns units.
func filetime100ns(ft windows.Filetime) uint64 {
	return uint64(ft.HighDateTime)<<32 | uint64(ft.LowDateTime)
}

// processCPUSeconds is the process's kernel plus user CPU time, from
// GetProcessTimes in x/sys (row Y2: x/sys is already a direct requirement of
// the fleet module).
func processCPUSeconds() (float64, error) {
	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(windows.CurrentProcess(), &creation, &exit, &kernel, &user); err != nil {
		return 0, err
	}
	return float64(filetime100ns(kernel)+filetime100ns(user)) / 1e7, nil
}
