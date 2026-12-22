package runtimemetrics

import "golang.org/x/sys/windows"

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
