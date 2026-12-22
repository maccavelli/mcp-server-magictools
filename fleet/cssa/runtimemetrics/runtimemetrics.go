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

// The fleet templates this package reports. host.cpu.utilization is
// runtimemetrics/hostcpu's (row C7).
const (
	idHeap       cssa.DescriptorID = "process.memory.heap_alloc"
	idMemory     cssa.DescriptorID = "runtime.go.memory.used"
	idGoroutines cssa.DescriptorID = "runtime.go.goroutines"
	idGC         cssa.DescriptorID = "runtime.go.gc.collections"
	idCPU        cssa.DescriptorID = "process.cpu.time"
)

var scope = cssa.Scope{Name: "cssa.runtime"}

// Runtime metric names (runtime/metrics).
const (
	rmHeap       = "/memory/classes/heap/objects:bytes"
	rmGoroutines = "/sched/goroutines:goroutines"
	rmGC         = "/gc/cycles/total:gc-cycles"
	rmTotal      = "/memory/classes/total:bytes"
	rmReleased   = "/memory/classes/heap/released:bytes"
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

// usedBytes is the Go runtime's mapped memory less the heap memory it has
// released to the operating system, bounded to A.1's integers (row C6).
func usedBytes(total, released uint64) (int64, error) {
	if released > total {
		return 0, fmt.Errorf("runtimemetrics: %s %d above %s %d", rmReleased, released, rmTotal, total)
	}
	return int64(min(total-released, uint64(cssa.IJSONMax))), nil
}

// memoryUsed is runtime.go.memory.used (row C6), OpenTelemetry's
// go.memory.used: runtime/metrics' /memory/classes/total:bytes less
// /memory/classes/heap/released:bytes, read through read (metrics.Read).
// Memory mapped by cgo or syscall code is not in it, and it is not the
// resident set size.
func memoryUsed(read func([]metrics.Sample)) (int64, error) {
	s := []metrics.Sample{{Name: rmTotal}, {Name: rmReleased}}
	read(s)
	for _, x := range s {
		if x.Value.Kind() != metrics.KindUint64 {
			return 0, fmt.Errorf("runtimemetrics: %s is not available from runtime/metrics", x.Name)
		}
	}
	return usedBytes(s[0].Value.Uint64(), s[1].Value.Uint64())
}

func goMemory(_ context.Context, o metric.Observer) error {
	v, err := memoryUsed(metrics.Read)
	if err != nil {
		return err
	}
	o.ObserveInt64(v)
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

// Register adds the runtime and process sampler to e's sampler: one
// observable instrument per runtime template, on a meter of scope
// cssa.runtime, so one figure's failure is that figure's alone. Cumulative
// figures (GC cycles, CPU time) start at the registration time. A second
// Register on one engine is ErrConflict (row C5), as is any instrument
// already observing one of these templates. Host CPU is not among them: a
// host that wants it also calls hostcpu.Register (row C7).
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
		{idMemory, m.ObservableGauge, goMemory},
		{idCPU, m.ObservableCounter, cpuTime},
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
