package runtimemetrics

import (
	"runtime/metrics"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

// TestGoMemoryUsed is row C6: runtime.go.memory.used is runtime/metrics'
// total mapped bytes less the heap bytes released to the operating system,
// bounded to A.1's integers; released bytes above the total, and a key that
// is not a uint64, are read errors (the instrument's collector_error), never
// a value.
func TestGoMemoryUsed(t *testing.T) {
	cases := []struct {
		name            string
		total, released uint64
		want            int64
		wantErr         bool
	}{
		{"released subtracted", 100 << 20, 30 << 20, 70 << 20, false},
		{"nothing released", 64 << 20, 0, 64 << 20, false},
		{"all released", 8 << 20, 8 << 20, 0, false},
		{"released above total", 30, 100, 0, true},
		{"bounded to I-JSON", 1 << 63, 0, cssa.IJSONMax, false},
	}
	for _, c := range cases {
		got, err := usedBytes(c.total, c.released)
		if (err != nil) != c.wantErr || got != c.want {
			t.Errorf("FAIL %s: usedBytes(%d, %d) = %d, %v; want %d (error %v)", c.name, c.total, c.released, got, err, c.want, c.wantErr)
		}
	}

	got, err := memoryUsed(metrics.Read)
	if err != nil || got <= 0 {
		t.Errorf("FAIL this process: memoryUsed = %d, %v; want a positive value", got, err)
	}

	for i, name := range []string{rmTotal, rmReleased} {
		bad := func(s []metrics.Sample) {
			s[i].Name = "/no/such/metric:bytes" // read back as KindBad
			metrics.Read(s)
		}
		if v, err := memoryUsed(bad); err == nil {
			t.Errorf("FAIL %s not a uint64: memoryUsed = %d, nil; want an error", name, v)
		}
	}
}
