package hostcpu

import (
	"context"
	"errors"
	"sync"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/metric"
)

// idHostCPU is the fleet template this package reports.
const idHostCPU cssa.DescriptorID = "host.cpu.utilization"

// Status reasons of A.1 the sampler may give (row C5).
const (
	reasonUnsupported = "unsupported_os"
	reasonNotReady    = "not_ready"
)

// errUnsupported is what readHost returns on a GOOS gopsutil is not used on.
var errUnsupported = errors.New("hostcpu: not supported on this OS")

// errNotReady is a figure that needs a second reading.
var errNotReady = errors.New("hostcpu: host CPU needs two readings")

var scope = cssa.Scope{Name: "cssa.runtime"}

// reading is one aggregate host CPU reading: idle and total time, in
// seconds.
type reading struct{ idle, total float64 }

// sampler holds the previous reading, so the figure is a difference.
type sampler struct {
	read func() (reading, error)
	mu   sync.Mutex
	have bool
	prev reading
}

// utilization is the host's busy share since the previous reading, clamped
// to [0, 1]; the first reading, one with no time elapsed, and one whose idle
// time went backwards are not ready.
func (s *sampler) utilization() (float64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.read()
	if err != nil {
		return 0, err
	}
	// A reading whose total has not grown, or whose idle time went backwards
	// while the total grew (iowait can), is skipped and becomes the baseline
	// (rows C8, C9).
	if !s.have || r.total <= s.prev.total || r.idle < s.prev.idle {
		s.have, s.prev = true, r
		return 0, errNotReady
	}
	dt, di := r.total-s.prev.total, r.idle-s.prev.idle
	s.prev = r
	return min(max(1-di/dt, 0), 1), nil
}

// observe is the observable gauge's callback: a value, an unavailable
// reason, or the read error, which the engine records as collector_error
// (row C2).
func (s *sampler) observe(_ context.Context, o metric.Observer) error {
	u, err := s.utilization()
	switch {
	case err == nil:
		o.ObserveFloat64(u)
	case errors.Is(err, errUnsupported):
		o.ObserveUnavailable(reasonUnsupported)
	case errors.Is(err, errNotReady):
		o.ObserveUnavailable(reasonNotReady)
	default:
		return err
	}
	return nil
}

// Register adds host.cpu.utilization to e's sampler: one observable gauge on
// a meter of scope cssa.runtime (row C7), the shape of
// runtimemetrics.Register. A nil engine is ErrInvalid; a second Register on
// one engine is ErrConflict until the first is unregistered (row C5).
func Register(e *cssa.Engine) (metric.Registration, error) {
	if e == nil {
		return nil, &cssa.Error{Op: "hostcpu", Code: cssa.CodeInvalidRecord, Err: errors.Join(cssa.ErrInvalid, errors.New("nil engine"))}
	}
	s := &sampler{read: readHost}
	return metric.NewMeter(e, scope).ObservableGauge(idHostCPU, s.observe)
}
