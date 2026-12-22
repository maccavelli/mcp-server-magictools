package logs

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

// volumeDescriptor is A.3's cssa.log.records, a fleet template.
const volumeDescriptor cssa.DescriptorID = "cssa.log.records"

// severities are the six severity ranges of row L11, in number order: range i
// holds severity numbers 4i+1 to 4i+4.
const severities = 6

// volumeKey is the key of an engine's counters in its core.Stores.Attached,
// so any number of handlers on one engine share a single cumulative series
// per severity, and the counters live exactly as long as the engine: no
// package-level map keeps a closed engine reachable (row X7, record pass 14).
type volumeKey struct{}

// volume counts the handler's records by severity (row L6). It is the
// engine's collector: the sampler turns the counts into cumulative sum
// records, never a read (row C4).
type volume struct {
	start  time.Time
	counts [severities]atomic.Int64
}

// volumeFor returns the engine's counters, registering them with its sampler
// the first time. After Shutdown has begun the engine adds no collector, and
// the counters, kept with the engine, go with it.
func volumeFor(e *cssa.Engine) *volume {
	st := e.Stores(core.Mint())
	if v, ok := st.Attached.Load(volumeKey{}); ok {
		if vol, ok := v.(*volume); ok {
			return vol
		}
	}
	nv := &volume{start: st.Now()}
	actual, loaded := st.Attached.LoadOrStore(volumeKey{}, nv)
	if loaded {
		if vol, ok := actual.(*volume); ok {
			return vol
		}
	}
	e.AddCollector(core.Mint(), nv)
	return nv
}

// count adds one record of severity number n.
func (v *volume) count(n int) { v.counts[(n-1)/4].Add(1) }

// Collect returns one cumulative sum record per severity seen so far.
func (v *volume) Collect(_ context.Context, now time.Time) []cssa.Record {
	var out []cssa.Record
	for i := range v.counts {
		n := v.counts[i].Load()
		if n == 0 {
			continue
		}
		out = append(out, cssa.Record{
			Time:  now,
			Scope: cssa.Scope{Name: "cssa"},
			Kind:  cssa.KindMetric,
			Metric: &cssa.MetricBody{
				DescriptorID: volumeDescriptor,
				Attributes:   cssa.Attributes{cssa.String("severity", cssa.SeverityText(4*i+1))},
				StartTime:    v.start,
				Sum:          &cssa.SumPoint{Value: cssa.IntNum(n)},
			},
		})
	}
	return out
}
