//go:build linux || darwin || windows

package hostcpu

import (
	"errors"
	"testing"

	"github.com/shirou/gopsutil/v4/cpu"
)

// TestHostCPUFields is row C8's reading: the total sums the eight fields
// the replaced /proc/stat reader summed, never Guest or GuestNice (which
// Linux already counts in User and Nice); idle is Idle plus Iowait; an
// error, and an empty slice with a nil error (gopsutil's Linux read
// failure), are read errors, never a zero reading.
func TestHostCPUFields(t *testing.T) {
	full := cpu.TimesStat{CPU: "cpu-total", User: 1, Nice: 2, System: 4, Idle: 8, Iowait: 16, Irq: 32, Softirq: 64, Steal: 128, Guest: 256, GuestNice: 512}
	r, err := fromTimes([]cpu.TimesStat{full}, nil)
	if err != nil || r.total != 255 || r.idle != 24 {
		t.Errorf("FAIL eight fields: %+v, %v; want total 255 (guest left out), idle 24 (idle plus iowait)", r, err)
	}
	if _, err := fromTimes([]cpu.TimesStat{}, nil); err == nil {
		t.Errorf("FAIL an empty slice with a nil error read as a reading")
	}
	if _, err := fromTimes(nil, nil); err == nil {
		t.Errorf("FAIL a nil slice with a nil error read as a reading")
	}
	planted := errors.New("planted")
	if _, err := fromTimes([]cpu.TimesStat{full}, planted); !errors.Is(err, planted) {
		t.Errorf("FAIL gopsutil's error not returned: %v", err)
	}
	live, err := readHost()
	if err != nil || live.total <= 0 || live.idle < 0 || live.idle > live.total {
		t.Errorf("FAIL this host's reading: %+v, %v; want 0 <= idle <= total, total > 0", live, err)
	}
}
