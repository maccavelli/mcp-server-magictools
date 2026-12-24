package cssa

import "github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/window"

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

// IngressCount is the number of sources e holds, open or kept (row D26).
func IngressCount(e *Engine) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.ingresses)
}
