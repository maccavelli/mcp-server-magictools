package learning

import "time"

// Clock is learning's only source of the current time (D36(c)). Production passes a clock built outside this
// package; tests and the replay harness pass a manual one.
type Clock interface {
	Now() time.Time
}

// Ticker delivers the flusher's ticks (D11; PLAN-stage decision 6). Like Clock it is injected: production wraps a
// real ticker outside this package, tests drive a manual one.
type Ticker interface {
	// C is the channel the ticks arrive on.
	C() <-chan time.Time
	// Stop ends the ticks; no tick is sent after it returns.
	Stop()
}
