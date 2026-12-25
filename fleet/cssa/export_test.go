package cssa

import (
	"context"
	"sort"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/window"
)

// SetStoreHook sets the seam an ingress's Store of a metric record calls
// between its descriptor read and its series' record (row D28). Set it
// before any Store; nil removes it.
func SetStoreHook(e *Engine, f func()) { e.storeHook = f }

// KeptHashes lists, sorted, the hashes of the descriptors in's source keeps
// after a replacement (rows D26, S11).
func KeptHashes(in *Ingress) []string {
	c := in.src.cat
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]string, 0, len(c.kept))
	for h := range c.kept {
		out = append(out, h)
	}
	sort.Strings(out)
	return out
}

// IngressSweeps is how many times D12's sweep has run past its 10 s limit at
// in's source.
func IngressSweeps(in *Ingress) int {
	in.src.mu.Lock()
	defer in.src.mu.Unlock()
	return in.src.sweeps
}

// SetIngressRingBytes sets the ring bytes of the ingress sources e makes
// from now on: a test seam for row R14's case at ingress (row S31), whose
// records cannot outgrow section 9's 8 MiB.
func SetIngressRingBytes(e *Engine, n int) { e.ingressRingBytes = n }

// SetGatewayWindowBudget sets the gateway's window total to n bytes before
// any source is opened: a test seam for row D26's release, whose bytes must
// come back to it.
func SetGatewayWindowBudget(e *Engine, n int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.gwBudget = window.NewBudget(n, nil)
}

// GatewayWindowExhausted is how many window charges the gateway's total has
// refused.
func GatewayWindowExhausted(e *Engine) int64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.gwBudget == nil {
		return 0
	}
	return e.gwBudget.Exhausted()
}

// SetLatestBudgets sets the latest-record budgets (row S35) of the ingress
// sources e makes from now on, before any is opened: source bytes a source
// and gateway bytes over them, as SetGatewayWindowBudget sets D27's test
// total. The engine's own table keeps row S35's 2 MiB.
func SetLatestBudgets(e *Engine, source, gateway int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.latestSourceBytes, e.latestGatewayBytes, e.gwLatest = source, gateway, nil
}

// LatestGatewayBytes is the gateway's latest-record total (row S35).
func LatestGatewayBytes(e *Engine) int64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.gwLatest.Used()
}

// LateSamples is e's count of samples its stores refused as late (row D8).
func LateSamples(e *Engine) int64 { return e.late.Load() }

// CollectLate runs the sampler's collector of row D8's count, as registered
// on e, at now.
func CollectLate(e *Engine, now time.Time) []Record {
	e.mu.Lock()
	c := e.colls[0]
	e.mu.Unlock()
	if c == nil {
		return nil
	}
	return c.Collect(context.Background(), now)
}

// IngressCount is the number of sources e holds, open or kept (row D26).
func IngressCount(e *Engine) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.ingresses)
}
