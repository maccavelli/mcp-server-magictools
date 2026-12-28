// Package hfsccssa maps HFSC's observer events to CSSA (0046-MADR section 13,
// row T4): each hfsc.Event becomes artifact.transfer.bytes and
// artifact.transfer.duration points with the dimensions operation (the
// event's kind), outcome and class (its media class). An Event carries no
// digest, URI, name, path, grant or content, and nothing here adds one: no
// artifact byte, digest, URI or name becomes a CSSA value.
//
// It is the only fleet/cssa package that imports fleet/hfsc (row X3).
package hfsccssa

import (
	"context"
	"errors"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/metric"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// scope is the instrumentation scope of the points this package records.
var scope = cssa.Scope{Name: "cssa.hfsc"}

// The outcome values (A.3's outcome dimension): a refused, aborted or
// uncertain transfer, or one that carries an HFSC error code, is a tool
// error; any other is ok.
const (
	outcomeOK        = "ok"
	outcomeToolError = "tool_error"
)

func outcomeOf(ev hfsc.Event) string {
	switch {
	case ev.Code != 0, ev.Kind == hfsc.EventRefused, ev.Kind == hfsc.EventAborted, ev.Kind == hfsc.EventUncertain:
		return outcomeToolError
	}
	return outcomeOK
}

// Observer returns a function for hfsc.Options.Observer that records each
// event into e. It never blocks: it only adds to in-memory instruments, which
// e's sampler collects. A nil engine is an error.
func Observer(e *cssa.Engine) (func(hfsc.Event), error) {
	if e == nil {
		return nil, errors.New("hfsccssa: engine is required")
	}
	m := metric.NewMeter(e, scope)
	bytes, err := m.Int64Counter("artifact.transfer.bytes")
	if err != nil {
		return nil, err
	}
	duration, err := m.Histogram("artifact.transfer.duration")
	if err != nil {
		return nil, err
	}
	return func(ev hfsc.Event) {
		ctx := context.Background()
		attrs := []cssa.Attribute{
			cssa.String("operation", string(ev.Kind)),
			cssa.String("outcome", outcomeOf(ev)),
			cssa.String("class", string(ev.Class)),
		}
		if ev.Bytes > 0 {
			bytes.Add(ctx, ev.Bytes, attrs...)
		}
		if ev.Duration > 0 {
			duration.Record(ctx, ev.Duration.Seconds(), attrs...)
		}
	}, nil
}
