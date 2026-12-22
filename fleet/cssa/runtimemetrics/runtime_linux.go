package runtimemetrics

import (
	"bytes"
	"errors"
	"os"
	"strconv"
	"syscall"
)

// hostCPU is the previous /proc/stat reading: busy share is a difference.
type hostCPU struct {
	have        bool
	idle, total uint64
}

// readStat returns the idle (idle plus iowait) and total jiffies of the
// first line of /proc/stat.
func readStat() (idle, total uint64, err error) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, 0, err
	}
	line, _, _ := bytes.Cut(b, []byte("\n"))
	f := bytes.Fields(line)
	if len(f) < 9 || string(f[0]) != "cpu" {
		return 0, 0, errors.New("runtimemetrics: /proc/stat has no cpu line")
	}
	for i := 1; i <= 8; i++ { // user nice system idle iowait irq softirq steal
		v, err := strconv.ParseUint(string(f[i]), 10, 64)
		if err != nil {
			return 0, 0, err
		}
		total += v
		if i == 4 || i == 5 {
			idle += v
		}
	}
	return idle, total, nil
}

// utilization is the host's busy share since the previous reading; the
// first reading, or one with no time elapsed, is not ready.
func (h *hostCPU) utilization() (float64, error) {
	idle, total, err := readStat()
	if err != nil {
		return 0, err
	}
	if !h.have || total <= h.total {
		h.have, h.idle, h.total = true, idle, total
		return 0, errNotReady
	}
	dt, di := float64(total-h.total), float64(idle-h.idle)
	h.idle, h.total = idle, total
	return min(max(1-di/dt, 0), 1), nil
}

// residentBytes is the resident set size from /proc/self/statm.
func residentBytes() (int64, error) {
	b, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return 0, err
	}
	f := bytes.Fields(b)
	if len(f) < 2 {
		return 0, errors.New("runtimemetrics: /proc/self/statm is short")
	}
	pages, err := strconv.ParseInt(string(f[1]), 10, 64)
	if err != nil {
		return 0, err
	}
	return pages * int64(os.Getpagesize()), nil
}

// processCPUSeconds is the process's user plus system CPU time.
func processCPUSeconds() (float64, error) {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0, err
	}
	return float64(ru.Utime.Nano()+ru.Stime.Nano()) / 1e9, nil
}
