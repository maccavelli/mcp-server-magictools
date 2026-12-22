package runtimemetrics

import (
	"context"
	"errors"
	"fmt"
	"runtime/metrics"
	"sync"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/metric"
)

// The fleet templates this package reports.
const (
	idHeap       cssa.DescriptorID = "process.memory.heap_alloc"
	idResident   cssa.DescriptorID = "process.memory.resident"
	idGoroutines cssa.DescriptorID = "runtime.go.goroutines"
	idGC         cssa.DescriptorID = "runtime.go.gc.collections"
	idCPU        cssa.DescriptorID = "process.cpu.time"
	idHostCPU    cssa.DescriptorID = "host.cpu.utilization"
)

// Status reasons of A.1 an observer may give (row C5).
const (
	reasonUnsupported = "unsupported_os"
	reasonNotReady    = "not_ready"
)

// errUnsupported is what a platform reader returns for a figure its OS
// cannot supply.
var errUnsupported = errors.New("runtimemetrics: not supported on this OS")

// errNotReady is a host CPU figure that needs a second reading.
var errNotReady = errors.New("runtimemetrics: host CPU needs two readings")

var scope = cssa.Scope{Name: "cssa.runtime"}

// Runtime metric names (runtime/metrics).
const (
	rmHeap       = "/memory/classes/heap/objects:bytes"
	rmGoroutines = "/sched/goroutines:goroutines"
	rmGC         = "/gc/cycles/total:gc-cycles"
)

// registration holds one observable instrument per runtime template.
type registration struct {
	once sync.Once
	regs []metric.Registration
}

// Unregister removes every instrument from the engine's sampler; later calls
// do nothing.
func (r *registration) Unregister() error {
	var err error
	r.once.Do(func() {
		for _, reg := range r.regs {
			err = errors.Join(err, reg.Unregister())
		}
	})
	return err
}

// readUint64 reads one runtime/metrics value, bounded to A.1's integers.
func readUint64(name string) (int64, error) {
	s := []metrics.Sample{{Name: name}}
	metrics.Read(s)
	if s[0].Value.Kind() != metrics.KindUint64 {
		return 0, fmt.Errorf("runtimemetrics: %s is not available from runtime/metrics", name)
	}
	return int64(min(s[0].Value.Uint64(), uint64(cssa.IJSONMax))), nil
}

// runtimeValue observes a runtime/metrics value as an integer.
func runtimeValue(name string) func(context.Context, metric.Observer) error {
	return func(_ context.Context, o metric.Observer) error {
		v, err := readUint64(name)
		if err != nil {
			return err
		}
		o.ObserveInt64(v)
		return nil
	}
}

// unavailable observes the figure as unavailable when err says the platform
// cannot supply it or it is not ready, and reports whether it did.
func unavailable(o metric.Observer, err error) bool {
	switch {
	case errors.Is(err, errUnsupported):
		o.ObserveUnavailable(reasonUnsupported)
	case errors.Is(err, errNotReady):
		o.ObserveUnavailable(reasonNotReady)
	default:
		return false
	}
	return true
}

func resident(_ context.Context, o metric.Observer) error {
	rss, err := residentBytes()
	switch {
	case err == nil:
		o.ObserveInt64(min(rss, cssa.IJSONMax))
	case !unavailable(o, err):
		return err
	}
	return nil
}

func cpuTime(_ context.Context, o metric.Observer) error {
	cpu, err := processCPUSeconds()
	if err != nil {
		return err
	}
	o.ObserveFloat64(cpu)
	return nil
}

// hostUtilization returns the host CPU callback; the previous /proc/stat
// reading, where supported, is held in its closure.
func hostUtilization() func(context.Context, metric.Observer) error {
	var (
		mu   sync.Mutex
		host hostCPU
	)
	return func(_ context.Context, o metric.Observer) error {
		mu.Lock()
		util, err := host.utilization()
		mu.Unlock()
		switch {
		case err == nil:
			o.ObserveFloat64(util)
		case !unavailable(o, err):
			return err
		}
		return nil
	}
}

// Register adds the runtime and process sampler to e's sampler: one
// observable instrument per runtime template, on a meter of scope
// cssa.runtime, so one figure's failure is that figure's alone. Cumulative
// figures (GC cycles, CPU time) start at the registration time. A second
// Register on one engine is ErrConflict (row C5), as is any instrument
// already observing one of these templates.
func Register(e *cssa.Engine) (metric.Registration, error) {
	if e == nil {
		return nil, &cssa.Error{Op: "runtimemetrics", Code: cssa.CodeInvalidRecord, Err: errors.Join(cssa.ErrInvalid, errors.New("nil engine"))}
	}
	m := metric.NewMeter(e, scope)
	steps := []struct {
		id  cssa.DescriptorID
		add func(cssa.DescriptorID, func(context.Context, metric.Observer) error) (metric.Registration, error)
		f   func(context.Context, metric.Observer) error
	}{
		{idHeap, m.ObservableGauge, runtimeValue(rmHeap)},
		{idGoroutines, m.ObservableGauge, runtimeValue(rmGoroutines)},
		{idGC, m.ObservableCounter, runtimeValue(rmGC)},
		{idResident, m.ObservableGauge, resident},
		{idCPU, m.ObservableCounter, cpuTime},
		{idHostCPU, m.ObservableGauge, hostUtilization()},
	}
	r := &registration{}
	for _, s := range steps {
		reg, err := s.add(s.id, s.f)
		if err != nil {
			return nil, errors.Join(err, r.Unregister())
		}
		r.regs = append(r.regs, reg)
	}
	return r, nil
}
