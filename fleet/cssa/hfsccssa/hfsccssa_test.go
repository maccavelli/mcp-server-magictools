package hfsccssa_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/cssatest"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/hfsccssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

var t0 = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

const hangGuard = 30 * time.Second

func waitArmed(t *testing.T, c *cssatest.Clock) {
	t.Helper()
	select {
	case <-c.Armed():
	case <-time.After(hangGuard):
		t.Fatal("FAIL the sampler never armed its timer")
	}
}

// TestHFSCObserverMapping is row T4: HFSC observer events map to
// artifact.transfer.bytes and artifact.transfer.duration with exactly the
// dimensions operation, outcome and class; no digest, URI, name or byte value
// becomes a dimension or any other CSSA value.
func TestHFSCObserverMapping(t *testing.T) {
	clock := cssatest.NewClock(t0)
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Clock: clock, CloseTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = e.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	waitArmed(t, clock)

	observe, err := hfsccssa.Observer(e)
	if err != nil {
		t.Fatal(err)
	}
	observe(hfsc.Event{Kind: hfsc.EventCommitted, Class: hfsc.ClassImage, Bytes: 4096, Duration: 250 * time.Millisecond})
	observe(hfsc.Event{Kind: hfsc.EventCommitted, Class: hfsc.ClassImage, Bytes: 1024, Duration: time.Second})
	observe(hfsc.Event{Kind: hfsc.EventRefused, Class: hfsc.ClassVideo, Code: 2001})
	observe(hfsc.Event{Kind: hfsc.EventRead, Class: hfsc.ClassText, Bytes: 77})
	observe(hfsc.Event{Kind: hfsc.EventExported, Class: hfsc.ClassDocument, Bytes: -5, Duration: -time.Second})

	clock.Advance(time.Hour)
	waitArmed(t, clock)
	page, err := e.Stores(core.Mint()).Rings[core.ChannelDefault].Read(0, false, 100000, nil)
	if err != nil {
		t.Fatal(err)
	}
	type key struct{ id, op, outcome, class string }
	got := map[key]cssa.MetricBody{}
	for _, pr := range page.Records {
		r, err := cssa.DecodeRecord(pr.Body)
		if err != nil {
			t.Fatal(err)
		}
		m := r.Metric
		if m == nil || !strings.HasPrefix(string(m.DescriptorID), "artifact.transfer.") {
			continue
		}
		var names []string
		vals := map[string]string{}
		for _, a := range m.Attributes {
			names = append(names, a.Key)
			vals[a.Key] = a.Value.Str()
		}
		slices.Sort(names)
		if !slices.Equal(names, []string{"class", "operation", "outcome"}) {
			t.Errorf("FAIL %s carries dimensions %v, want exactly class, operation, outcome", m.DescriptorID, names)
		}
		if len(r.Attributes) != 0 {
			t.Errorf("FAIL %s carries record attributes %v", m.DescriptorID, r.Attributes)
		}
		got[key{string(m.DescriptorID), vals["operation"], vals["outcome"], vals["class"]}] = *m
	}
	bytes := got[key{"artifact.transfer.bytes", "committed", "ok", "image"}]
	if bytes.Sum == nil || bytes.Sum.Value.I != 5120 {
		t.Errorf("FAIL committed image bytes: %+v, want 5120", bytes.Sum)
	}
	dur := got[key{"artifact.transfer.duration", "committed", "ok", "image"}]
	if dur.Histogram == nil || dur.Histogram.Count != 2 || dur.Histogram.Sum == nil || *dur.Histogram.Sum != 1.25 {
		t.Errorf("FAIL committed image duration: %+v, want count 2 sum 1.25", dur.Histogram)
	}
	if read := got[key{"artifact.transfer.bytes", "read", "ok", "text"}]; read.Sum == nil || read.Sum.Value.I != 77 {
		t.Errorf("FAIL read text bytes: %+v", read.Sum)
	}
	for k := range got {
		if k.op == "refused" || k.op == "exported" {
			t.Errorf("FAIL an event with no bytes or duration recorded a point: %+v", k)
		}
	}
	// A refused event with a code is a tool error, though it records nothing.
	for k := range got {
		if k.outcome != "ok" && k.outcome != "tool_error" {
			t.Errorf("FAIL outcome %q outside the mapping", k.outcome)
		}
	}
	if _, err := hfsccssa.Observer(nil); err == nil {
		t.Error("FAIL a nil engine accepted")
	}
}
