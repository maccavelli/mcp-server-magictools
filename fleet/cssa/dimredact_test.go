package cssa_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
)

// TestDimensionRedactedStaysAllowed: a metric dimension value that the
// descriptor's declared values allow and that the policy rewrites is stored
// as the reserved "[REDACTED]", which every allowlist accepts (row L23).
func TestDimensionRedactedStaysAllowed(t *testing.T) {
	const long = "Bearer abcDEF123456789xyz" // rewritten to the marker
	const short = "pwd=hunter2"              // the bounded rewrite keeps its length: asterisks
	pol := redact.Default()
	for _, v := range []string{long, short} {
		if !pol.Rewrites(v) {
			t.Fatalf("FAIL test setup: the policy does not rewrite %q", v)
		}
	}
	e := newEngine(t, nil)
	err := e.Register(context.Background(), cssa.Catalog{Descriptors: []cssa.Descriptor{
		{ID: "svc.listed", Name: "svc.listed", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true,
			Dimensions: []cssa.Dimension{{Name: "tool", Values: []string{"alpha", long, short}}}},
		{ID: "svc.free", Name: "svc.free", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true,
			Dimensions: []cssa.Dimension{{Name: "tool"}}},
	}})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	rec := func(id string, i int, v string) cssa.Record {
		r := sumRec(1, t0.Add(-time.Hour), t0.Add(time.Duration(i)*time.Second), cssa.String("tool", v))
		r.Metric.DescriptorID = cssa.DescriptorID(id)
		return r
	}
	for i, v := range []string{"alpha", long, short, redact.Marker} {
		if err := e.Emit(ctx, rec("svc.listed", i, v)); err != nil {
			t.Errorf("FAIL listed value %q refused: %v", v, err)
		}
	}
	wantCode(t, "an undeclared value is still refused", e.Emit(ctx, rec("svc.listed", 9, "gamma")), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	if err := e.Emit(ctx, rec("svc.free", 10, long)); err != nil {
		t.Errorf("FAIL a dimension with no list refused a value: %v", err)
	}
	got := map[string]int{}
	for _, r := range ringRecords(t, e, core.ChannelDefault) {
		if r.Metric == nil {
			continue
		}
		v := r.Metric.Attributes[0].Value.Str()
		got[string(r.Metric.DescriptorID)+"="+v]++
	}
	for _, c := range []struct {
		key  string
		want int
	}{
		{"svc.listed=alpha", 1},
		{"svc.listed=" + redact.Marker, 3}, // the long value, the short one and the marker emitted as is
		{"svc.free=" + redact.Marker, 1},   // no list: the bounded replacement, a 25-byte match is the marker
	} {
		if got[c.key] != c.want {
			t.Errorf("FAIL stored %s: %d records, want %d (all: %s)", c.key, got[c.key], c.want, fmt.Sprint(got))
		}
	}
	if n := got["svc.listed="+short]; n != 0 {
		t.Errorf("FAIL the short value stayed as its partial rewrite %q (%d records)", short, n)
	}
}
