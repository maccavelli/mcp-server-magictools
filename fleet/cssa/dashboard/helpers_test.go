package dashboard_test

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

const stateDoc = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/peer.connection",` +
	`"type":"object","additionalProperties":false,"required":["peer","status"],"properties":{` +
	`"peer":{"type":"string","maxLength":128},"status":{"type":"string","enum":["connecting","connected","degraded","disconnected"]},` +
	`"lastError":{"type":"string","maxLength":1024}}}`

// wideStateDoc has thirteen members, one more than a stateTable may show.
func wideStateDoc() string {
	var props []string
	for i := range 13 {
		props = append(props, fmt.Sprintf(`"p%d":{"type":"integer"}`, i))
	}
	return `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/wide.state",` +
		`"type":"object","additionalProperties":false,"properties":{` + strings.Join(props, ",") + `}}`
}

func dims(names ...string) []cssa.Dimension {
	out := make([]cssa.Dimension, len(names))
	for i, n := range names {
		out[i] = cssa.Dimension{Name: n}
	}
	return out
}

func values(prefix string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("%s%d", prefix, i)
	}
	return out
}

func desc(id, instrument, unit, valueType string, d []cssa.Dimension) cssa.Descriptor {
	return cssa.Descriptor{ID: cssa.DescriptorID(id), Name: id, Instrument: instrument, Unit: unit, ValueType: valueType,
		Monotonic: instrument == "sum", Temporality: "cumulative", Dimensions: d}
}

// recorder is a cssa.ManifestValidator that keeps the catalog Register hands
// it and accepts.
type recorder struct{ got *cssa.Catalog }

func (r *recorder) Validate(_ jsontext.Value, c *cssa.Catalog) error {
	r.got = c
	return nil
}

// handedTemplates is what Register hands a validator for a source that
// declares nothing: the fleet templates (A.3) alone. It is read from the
// engine, so the tests cannot drift from it.
var handedTemplates = sync.OnceValues(func() ([]cssa.Descriptor, error) {
	rec := &recorder{}
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc"}, Root: "unused", Manifests: rec})
	if err != nil {
		return nil, err
	}
	if err := e.Register(context.Background(), cssa.Catalog{Manifests: []jsontext.Value{jsontext.Value(`{}`)}}); err != nil {
		return nil, err
	}
	if rec.got == nil || len(rec.got.Descriptors) == 0 {
		return nil, errors.New("Register handed the validator no fleet template")
	}
	return rec.got.Descriptors, nil
})

// fixture is what the engine hands the validator: the source's registered
// catalog (source) and the fleet templates (cssa's checkManifests adds them).
func fixture() *cssa.Catalog {
	templates, err := handedTemplates()
	if err != nil {
		panic("fixture: " + err.Error())
	}
	c := source()
	c.Descriptors = append(c.Descriptors, templates...)
	return c
}

// source is the catalog the source registers: its own descriptors and state
// schemas, no template.
func source() *cssa.Catalog {
	depth := desc("svc.depth", "gauge", "1", "int", []cssa.Dimension{{Name: "queue", Values: []string{"a", "b", "c"}}})
	wide := desc("svc.wide", "sum", "1", "int", []cssa.Dimension{{Name: "a", Values: values("a", 20)}, {Name: "b", Values: values("b", 20)}})
	narrow := desc("svc.narrow", "sum", "1", "int", []cssa.Dimension{{Name: "a", Values: values("a", 10)}, {Name: "b", Values: values("b", 10)}})
	outcomes := desc("svc.outcomes", "sum", "1", "int", []cssa.Dimension{{Name: "outcome", Values: []string{"ok", "cancelled"}}})
	// Record pass 14 (rows B5 and B6): groupBy reads only dimensions that
	// declare their values, so svc.requests declares its tools; svc.three
	// has three declared dimensions; svc.updown is a sum that is not
	// monotonic.
	requests := desc("svc.requests", "sum", "1", "int", []cssa.Dimension{{Name: "tool", Values: []string{"t0", "t1", "t2"}}, {Name: "outcome"}})
	three := desc("svc.three", "sum", "1", "int", []cssa.Dimension{{Name: "x", Values: values("x", 2)}, {Name: "y", Values: values("y", 2)}, {Name: "z", Values: values("z", 2)}})
	updown := desc("svc.updown", "sum", "1", "int", []cssa.Dimension{{Name: "pool", Values: values("p", 2)}})
	updown.Monotonic = false
	return &cssa.Catalog{
		Descriptors: []cssa.Descriptor{
			requests,
			desc("svc.hits", "sum", "1", "int", nil),
			desc("svc.latency", "histogram", "s", "double", dims("tool")),
			depth, wide, narrow, outcomes, three, updown,
		},
		StateSchemas: []cssa.Schema{
			{ID: "peer.connection", Document: jsontext.Value(stateDoc)},
			{ID: "wide.state", Document: jsontext.Value(wideStateDoc())},
		},
	}
}

type obj = map[string]any

// base is a manifest of one panel of each view over fixture, plus two
// derived series. Cases mutate it in place.
func base() obj {
	return obj{
		"dashboardId": "svc-overview",
		"title":       "Service overview",
		"derived": []any{
			obj{"id": "svc.error_rate", "expression": "errorRate", "numerator": "svc.requests"},
			obj{"id": "svc.hit_ratio", "expression": "ratio", "numerator": "svc.hits", "denominator": "svc.requests"},
		},
		"panels": []any{
			obj{"id": "reqs", "title": "Requests", "view": "timeseries", "query": obj{
				"metric": "svc.requests", "transform": "rate", "windowSeconds": 300, "groupBy": []any{"tool"}, "filters": obj{"outcome": "ok"}}},
			obj{"id": "errors", "title": "Error rate", "view": "stat", "query": obj{
				"derived": "svc.error_rate", "transform": "value", "windowSeconds": 3600}},
			obj{"id": "latency", "title": "Latency", "view": "histogram", "query": obj{
				"metric": "svc.latency", "quantiles": []any{0.5, 0.99}, "windowSeconds": 300}},
			obj{"id": "peers", "title": "Peers", "view": "stateTable", "query": obj{
				"schemaId": "peer.connection", "columns": []any{"entity", "peer", "status"}, "limit": 50}},
			obj{"id": "logs", "title": "Logs", "view": "logs", "query": obj{"severityMin": 13, "limit": 100}},
			obj{"id": "depth", "title": "Depth", "view": "stat", "description": "queue depth", "query": obj{
				"metric": "svc.depth", "transform": "value", "windowSeconds": 60}},
		},
	}
}

func panelOf(m obj, i int) obj   { return m["panels"].([]any)[i].(obj) }
func queryOf(m obj, i int) obj   { return panelOf(m, i)["query"].(obj) }
func derivedOf(m obj, i int) obj { return m["derived"].([]any)[i].(obj) }

func marshal(t testing.TB, m obj) jsontext.Value {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return jsontext.Value(b)
}
