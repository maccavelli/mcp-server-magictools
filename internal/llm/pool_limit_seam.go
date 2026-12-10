//go:build magictoolstestseam

package llm

import "golang.org/x/time/rate"

// LimiterLimit reports the pool limiter's rate. Test seam only: the field is
// not part of the pool's production API.
func LimiterLimit(p *Pool) rate.Limit {
	return p.limiter.Limit()
}
