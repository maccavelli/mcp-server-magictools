package cssa

import (
	"bytes"
	"encoding/json/jsontext"
	"slices"
)

// cloneRecord returns a copy of r that shares no memory with the caller's:
// every body, attribute list, group, payload and slice is copied, so a
// caller that changes its record after Emit cannot reach the engine's copy,
// which redaction rewrites and the sinks read on their own goroutines
// (0046-PLAN Phase CS1, pass 2, finding C1). Strings are immutable and are
// shared.
func cloneRecord(r Record) Record {
	r.Attributes = cloneAttrs(r.Attributes)
	if r.Log != nil {
		l := *r.Log
		if l.Error != nil {
			e := *l.Error
			l.Error = &e
		}
		r.Log = &l
	}
	if r.Event != nil {
		ev := *r.Event
		ev.Payload = clonePayload(ev.Payload)
		r.Event = &ev
	}
	if r.Metric != nil {
		r.Metric = cloneMetric(r.Metric)
	}
	if r.Span != nil {
		s := *r.Span
		r.Span = &s
	}
	if r.State != nil {
		s := *r.State
		s.Payload = clonePayload(s.Payload)
		r.State = &s
	}
	return r
}

func clonePayload(p jsontext.Value) jsontext.Value {
	if p == nil {
		return nil
	}
	return jsontext.Value(bytes.Clone(p))
}

// cloneAttrs copies an attribute list and every group in it.
func cloneAttrs(a Attributes) Attributes {
	if a == nil {
		return nil
	}
	out := make(Attributes, len(a))
	for i, at := range a {
		if at.Value.kind == KindGroup {
			at.Value.group = cloneAttrs(at.Value.group)
		}
		out[i] = at
	}
	return out
}

func cloneMetric(m *MetricBody) *MetricBody {
	c := *m
	c.Attributes = cloneAttrs(m.Attributes)
	if m.Gauge != nil {
		g := *m.Gauge
		if g.Value != nil {
			v := *g.Value
			g.Value = &v
		}
		c.Gauge = &g
	}
	if m.Sum != nil {
		s := *m.Sum
		c.Sum = &s
	}
	if m.Histogram != nil {
		h := *m.Histogram
		h.Bounds = slices.Clone(h.Bounds)
		h.BucketCounts = slices.Clone(h.BucketCounts)
		h.Exemplars = slices.Clone(h.Exemplars)
		for _, p := range []**float64{&h.Sum, &h.Min, &h.Max} {
			if *p != nil {
				v := **p
				*p = &v
			}
		}
		c.Histogram = &h
	}
	return &c
}
