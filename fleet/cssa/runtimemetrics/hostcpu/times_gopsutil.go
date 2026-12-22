//go:build linux || darwin || windows

package hostcpu

import (
	"errors"

	"github.com/shirou/gopsutil/v4/cpu"
)

// readHost is one aggregate host CPU reading through gopsutil (row C8).
func readHost() (reading, error) {
	return fromTimes(cpu.Times(false))
}

// fromTimes turns gopsutil's aggregate entry into a reading. The total sums
// the eight fields the replaced /proc/stat reader summed; TimesStat.Total
// would add Guest and GuestNice, which Linux already counts in User and
// Nice. An empty slice with a nil error is gopsutil's Linux read failure
// (cpu/cpu_linux.go, TimesWithContext), so it is an error, never a zero.
func fromTimes(ts []cpu.TimesStat, err error) (reading, error) {
	if err != nil {
		return reading{}, err
	}
	if len(ts) == 0 {
		return reading{}, errors.New("hostcpu: gopsutil returned no CPU times")
	}
	t := ts[0]
	return reading{
		idle:  t.Idle + t.Iowait,
		total: t.User + t.Nice + t.System + t.Idle + t.Iowait + t.Irq + t.Softirq + t.Steal,
	}, nil
}
