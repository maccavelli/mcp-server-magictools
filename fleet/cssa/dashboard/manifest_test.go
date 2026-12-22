package dashboard_test

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/dashboard"
)

// reject is one manifest the validator must refuse, naming the field.
type reject struct {
	name string
	mut  func(m obj)
	path string // the dashboard.Error's Path, exactly
}

func runRejects(t *testing.T, cases []reject) {
	t.Helper()
	cat := fixture()
	for _, c := range cases {
		m := base()
		c.mut(m)
		_, err := dashboard.Parse(marshal(t, m), cat)
		expectRefusal(t, c.name, err, c.path)
		// Validate is Parse's refusal, whatever the validator.
		if verr := dashboard.Validator().Validate(marshal(t, m), cat); (verr == nil) != (err == nil) {
			t.Errorf("FAIL %s: Validator().Validate = %v but Parse = %v", c.name, verr, err)
		}
	}
}

func expectRefusal(t *testing.T, name string, err error, path string) {
	t.Helper()
	var de *dashboard.Error
	switch {
	case err == nil:
		t.Errorf("FAIL %s: accepted, want a refusal at %q", name, path)
	case !errors.As(err, &de):
		t.Errorf("FAIL %s: error %v is not a *dashboard.Error", name, err)
	case de.Path != path:
		t.Errorf("FAIL %s: refused at %q (%s), want %q", name, de.Path, de.Reason, path)
	}
}

func str(n int) string { return strings.Repeat("x", n) }

// TestManifestValidation is row B1: a manifest with an invalid reference, an
// incompatible transform, or a result cardinality over the bound is refused,
// with the field it was refused at.
func TestManifestValidation(t *testing.T) {
	runRejects(t, []reject{
		{"rate on a gauge", func(m obj) { queryOf(m, 5)["transform"] = "rate" }, "panels[5].query.transform"},
		{"increase on a gauge", func(m obj) { queryOf(m, 5)["transform"] = "increase" }, "panels[5].query.transform"},
		{"rate on a histogram", func(m obj) {
			queryOf(m, 0)["metric"] = "svc.latency"
			delete(queryOf(m, 0), "groupBy")
			delete(queryOf(m, 0), "filters")
		}, "panels[0].query.metric"},
		{"rate on state", func(m obj) { queryOf(m, 0)["metric"] = "peer.connection" }, "panels[0].query.metric"},
		{"unresolved metric", func(m obj) { queryOf(m, 0)["metric"] = "svc.nope" }, "panels[0].query.metric"},
		{"malformed metric ID", func(m obj) { queryOf(m, 0)["metric"] = "Svc Requests" }, "panels[0].query.metric"},
		{"unresolved derived", func(m obj) { queryOf(m, 1)["derived"] = "svc.nope" }, "panels[1].query.derived"},
		{"metric and derived", func(m obj) { queryOf(m, 1)["metric"] = "svc.requests" }, "panels[1].query"},
		{"neither metric nor derived", func(m obj) { delete(queryOf(m, 1), "derived") }, "panels[1].query"},
		{"derived with groupBy", func(m obj) { queryOf(m, 1)["groupBy"] = []any{"tool"} }, "panels[1].query.groupBy"},
		{"derived with filters", func(m obj) { queryOf(m, 1)["filters"] = obj{"tool": "x"} }, "panels[1].query.filters"},
		{"rate of a derived series", func(m obj) { queryOf(m, 1)["transform"] = "rate" }, "panels[1].query.transform"},
		{"unknown transform", func(m obj) { queryOf(m, 0)["transform"] = "quantile" }, "panels[0].query.transform"},
		{"missing transform", func(m obj) { delete(queryOf(m, 0), "transform") }, "panels[0].query.transform"},
		{"groupBy a dimension the descriptor lacks", func(m obj) { queryOf(m, 0)["groupBy"] = []any{"nope"} }, "panels[0].query.groupBy[0]"},
		{"groupBy a dimension twice", func(m obj) { queryOf(m, 0)["groupBy"] = []any{"tool", "tool"} }, "panels[0].query.groupBy[1]"},
		{"groupBy four dimensions", func(m obj) {
			queryOf(m, 0)["metric"] = "llm.requests"
			queryOf(m, 0)["groupBy"] = []any{"provider", "model", "tier", "outcome"}
			delete(queryOf(m, 0), "filters")
		}, "panels[0].query.groupBy"},
		{"groupBy not a list", func(m obj) { queryOf(m, 0)["groupBy"] = "tool" }, "panels[0].query.groupBy"},
		// Row B5 (record pass 14): a dimension that declares no values.
		{"groupBy a dimension with no declared values", func(m obj) { queryOf(m, 0)["groupBy"] = []any{"tool", "outcome"} }, "panels[0].query.groupBy[1]"},
		{"groupBy a fleet template dimension with no declared values", func(m obj) {
			queryOf(m, 0)["metric"] = "rpc.server.requests"
			queryOf(m, 0)["groupBy"] = []any{"tool"}
			delete(queryOf(m, 0), "filters")
		}, "panels[0].query.groupBy[0]"},
		// Row B6 (record pass 14): rate and increase only over a monotonic sum.
		{"rate on a non-monotonic sum", func(m obj) {
			queryOf(m, 0)["metric"] = "svc.updown"
			delete(queryOf(m, 0), "groupBy")
			delete(queryOf(m, 0), "filters")
		}, "panels[0].query.transform"},
		{"increase on a non-monotonic sum", func(m obj) {
			queryOf(m, 0)["metric"] = "svc.updown"
			queryOf(m, 0)["transform"] = "increase"
			delete(queryOf(m, 0), "groupBy")
			delete(queryOf(m, 0), "filters")
		}, "panels[0].query.transform"},
		{"a derived numerator that is not monotonic", func(m obj) { derivedOf(m, 1)["numerator"] = "svc.updown" }, "derived[1].numerator"},
		{"a derived denominator that is not monotonic", func(m obj) { derivedOf(m, 1)["denominator"] = "svc.updown" }, "derived[1].denominator"},
		{"filter on a dimension the descriptor lacks", func(m obj) { queryOf(m, 0)["filters"] = obj{"nope": "x"} }, "panels[0].query.filters.nope"},
		{"filter value outside the declared values", func(m obj) { queryOf(m, 5)["filters"] = obj{"queue": "zzz"} }, "panels[5].query.filters.queue"},
		{"filter value not a string", func(m obj) { queryOf(m, 0)["filters"] = obj{"outcome": 7} }, "panels[0].query.filters.outcome"},
		{"filter value over 256 bytes", func(m obj) { queryOf(m, 0)["filters"] = obj{"outcome": str(257)} }, "panels[0].query.filters.outcome"},
		{"window of 9 s", func(m obj) { queryOf(m, 0)["windowSeconds"] = 9 }, "panels[0].query.windowSeconds"},
		{"window over 24 h", func(m obj) { queryOf(m, 0)["windowSeconds"] = 86401 }, "panels[0].query.windowSeconds"},
		{"window of zero", func(m obj) { queryOf(m, 0)["windowSeconds"] = 0 }, "panels[0].query.windowSeconds"},
		{"window negative", func(m obj) { queryOf(m, 0)["windowSeconds"] = -60 }, "panels[0].query.windowSeconds"},
		{"window fractional", func(m obj) { queryOf(m, 0)["windowSeconds"] = 60.5 }, "panels[0].query.windowSeconds"},
		{"window a string", func(m obj) { queryOf(m, 0)["windowSeconds"] = "60" }, "panels[0].query.windowSeconds"},
		{"window missing", func(m obj) { delete(queryOf(m, 0), "windowSeconds") }, "panels[0].query.windowSeconds"},
		{"cardinality over the bound", func(m obj) {
			queryOf(m, 0)["metric"] = "svc.wide"
			queryOf(m, 0)["groupBy"] = []any{"a", "b"}
			delete(queryOf(m, 0), "filters")
		}, "panels[0].query.groupBy"},
		{"histogram over a sum", func(m obj) { queryOf(m, 2)["metric"] = "svc.requests" }, "panels[2].query.metric"},
		{"histogram over a gauge", func(m obj) { queryOf(m, 2)["metric"] = "svc.depth" }, "panels[2].query.metric"},
		{"six quantiles", func(m obj) { queryOf(m, 2)["quantiles"] = []any{0.1, 0.2, 0.3, 0.4, 0.5, 0.6} }, "panels[2].query.quantiles"},
		{"no quantiles in a list", func(m obj) { queryOf(m, 2)["quantiles"] = []any{} }, "panels[2].query.quantiles"},
		{"quantile of zero", func(m obj) { queryOf(m, 2)["quantiles"] = []any{0} }, "panels[2].query.quantiles[0]"},
		{"quantile of one", func(m obj) { queryOf(m, 2)["quantiles"] = []any{0.5, 1} }, "panels[2].query.quantiles[1]"},
		{"quantile negative", func(m obj) { queryOf(m, 2)["quantiles"] = []any{-0.5} }, "panels[2].query.quantiles[0]"},
		{"quantile repeated", func(m obj) { queryOf(m, 2)["quantiles"] = []any{0.5, 0.5} }, "panels[2].query.quantiles[1]"},
		{"quantile a string", func(m obj) { queryOf(m, 2)["quantiles"] = []any{"p99"} }, "panels[2].query.quantiles[0]"},
		{"histogram with a transform", func(m obj) { queryOf(m, 2)["transform"] = "rate" }, "panels[2].query.transform"},
		{"stateTable of an undeclared schema", func(m obj) { queryOf(m, 3)["schemaId"] = "nope.state" }, "panels[3].query.schemaId"},
		{"stateTable of thirteen columns", func(m obj) {
			queryOf(m, 3)["schemaId"] = "wide.state"
			queryOf(m, 3)["columns"] = []any{"p0", "p1", "p2", "p3", "p4", "p5", "p6", "p7", "p8", "p9", "p10", "p11", "p12"}
		}, "panels[3].query.columns"},
		{"stateTable with no columns", func(m obj) { queryOf(m, 3)["columns"] = []any{} }, "panels[3].query.columns"},
		{"stateTable column the schema lacks", func(m obj) { queryOf(m, 3)["columns"] = []any{"peer", "nope"} }, "panels[3].query.columns[1]"},
		{"stateTable column twice", func(m obj) { queryOf(m, 3)["columns"] = []any{"peer", "peer"} }, "panels[3].query.columns[1]"},
		{"stateTable limit of zero", func(m obj) { queryOf(m, 3)["limit"] = 0 }, "panels[3].query.limit"},
		{"stateTable limit of 201", func(m obj) { queryOf(m, 3)["limit"] = 201 }, "panels[3].query.limit"},
		{"logs severityMin of zero", func(m obj) { queryOf(m, 4)["severityMin"] = 0 }, "panels[4].query.severityMin"},
		{"logs severityMin of 25", func(m obj) { queryOf(m, 4)["severityMin"] = 25 }, "panels[4].query.severityMin"},
		{"logs severityMin missing", func(m obj) { delete(queryOf(m, 4), "severityMin") }, "panels[4].query.severityMin"},
		{"logs limit of zero", func(m obj) { queryOf(m, 4)["limit"] = 0 }, "panels[4].query.limit"},
		{"logs limit of 201", func(m obj) { queryOf(m, 4)["limit"] = 201 }, "panels[4].query.limit"},
		{"no panels", func(m obj) { m["panels"] = []any{} }, "panels"},
		{"panels missing", func(m obj) { delete(m, "panels") }, "panels"},
		{"twenty-five panels", func(m obj) {
			var ps []any
			for i := range 25 {
				ps = append(ps, obj{"id": "p" + string(rune('a'+i)), "title": "t", "view": "logs", "query": obj{"severityMin": 9, "limit": 10}})
			}
			m["panels"] = ps
		}, "panels"},
		{"panel ID twice", func(m obj) { panelOf(m, 1)["id"] = "reqs" }, "panels[1].id"},
		{"panel ID malformed", func(m obj) { panelOf(m, 0)["id"] = "Bad Id" }, "panels[0].id"},
		{"panel ID missing", func(m obj) { delete(panelOf(m, 2), "id") }, "panels[2].id"},
		{"panel title empty", func(m obj) { panelOf(m, 0)["title"] = "" }, "panels[0].title"},
		{"panel title of 129 bytes", func(m obj) { panelOf(m, 0)["title"] = str(129) }, "panels[0].title"},
		{"panel description of 513 bytes", func(m obj) { panelOf(m, 5)["description"] = str(513) }, "panels[5].description"},
		{"panel query missing", func(m obj) { delete(panelOf(m, 0), "query") }, "panels[0].query"},
		{"panel query not an object", func(m obj) { panelOf(m, 0)["query"] = "x" }, "panels[0].query"},
		{"panel view missing", func(m obj) { delete(panelOf(m, 0), "view") }, "panels[0].view"},
		{"panel not an object", func(m obj) { m["panels"] = []any{"x"} }, "panels[0]"},
		{"dashboardId malformed", func(m obj) { m["dashboardId"] = "Bad_ID" }, "dashboardId"},
		{"dashboardId missing", func(m obj) { delete(m, "dashboardId") }, "dashboardId"},
		{"dashboard title missing", func(m obj) { delete(m, "title") }, "title"},
		{"dashboard title of 129 bytes", func(m obj) { m["title"] = str(129) }, "title"},
		{"derived ID twice", func(m obj) { derivedOf(m, 1)["id"] = "svc.error_rate" }, "derived[1].id"},
		{"derived ID malformed", func(m obj) { derivedOf(m, 0)["id"] = "Err Rate" }, "derived[0].id"},
		{"derived expression unknown", func(m obj) { derivedOf(m, 0)["expression"] = "p99" }, "derived[0].expression"},
		{"ratio without a denominator", func(m obj) { delete(derivedOf(m, 1), "denominator") }, "derived[1].denominator"},
		{"errorRate with another denominator", func(m obj) { derivedOf(m, 0)["denominator"] = "svc.hits" }, "derived[0].denominator"},
		{"derived numerator undeclared", func(m obj) { derivedOf(m, 0)["numerator"] = "svc.nope" }, "derived[0].numerator"},
		{"derived denominator undeclared", func(m obj) { derivedOf(m, 1)["denominator"] = "svc.nope" }, "derived[1].denominator"},
		{"derived over a gauge", func(m obj) { derivedOf(m, 1)["numerator"] = "svc.depth" }, "derived[1].numerator"},
		{"derived over a histogram", func(m obj) { derivedOf(m, 1)["denominator"] = "svc.latency" }, "derived[1].denominator"},
		{"errorRate without an outcome dimension", func(m obj) { derivedOf(m, 0)["numerator"] = "svc.hits" }, "derived[0].numerator"},
		{"errorRate whose outcome values lack the errors", func(m obj) { derivedOf(m, 0)["numerator"] = "svc.outcomes" }, "derived[0].numerator"},
		{"availability over a gauge", func(m obj) {
			derivedOf(m, 0)["expression"] = "availability"
			derivedOf(m, 0)["numerator"] = "svc.depth"
		}, "derived[0].numerator"},
	})
}

// TestManifestValid: manifests the rules allow are accepted, and the typed
// model reads back what the manifest said.
func TestManifestValid(t *testing.T) {
	cat := fixture()
	m, err := dashboard.Parse(marshal(t, base()), cat)
	if err != nil {
		t.Fatalf("FAIL base manifest refused: %v", err)
	}
	if m.DashboardID != "svc-overview" || m.Title != "Service overview" || len(m.Panels) != 6 || len(m.Derived) != 2 {
		t.Fatalf("FAIL model %+v", m)
	}
	p := m.Panels[0]
	if !p.Supported || p.View != "timeseries" || p.Series == nil || p.Series.Metric != "svc.requests" || p.Series.Transform != "rate" ||
		p.Series.WindowSeconds != 300 || len(p.Series.GroupBy) != 1 || p.Series.GroupBy[0] != "tool" || p.Series.Filters["outcome"] != "ok" {
		t.Errorf("FAIL timeseries panel %+v series %+v", p, p.Series)
	}
	if h := m.Panels[2].Histogram; h == nil || h.Metric != "svc.latency" || len(h.Quantiles) != 2 || h.Quantiles[1] != 0.99 || h.WindowSeconds != 300 {
		t.Errorf("FAIL histogram panel %+v", h)
	}
	if s := m.Panels[3].StateTable; s == nil || s.SchemaID != "peer.connection" || len(s.Columns) != 3 || s.Limit != 50 {
		t.Errorf("FAIL stateTable panel %+v", s)
	}
	if l := m.Panels[4].Logs; l == nil || l.SeverityMin != 13 || l.Limit != 100 {
		t.Errorf("FAIL logs panel %+v", l)
	}
	if m.Panels[5].Description != "queue depth" {
		t.Errorf("FAIL description %q", m.Panels[5].Description)
	}
	ok := []reject{ // reused as accepted cases: path is unused
		{"window of 10 s", func(m obj) { queryOf(m, 0)["windowSeconds"] = 10 }, ""},
		{"window of 24 h", func(m obj) { queryOf(m, 0)["windowSeconds"] = 86400 }, ""},
		{"a fleet template metric, not declared by the source", func(m obj) {
			queryOf(m, 0)["metric"] = "rpc.server.requests"
			queryOf(m, 0)["groupBy"] = []any{"outcome"} // record pass 14, row B5: outcome declares its values, tool does not
			delete(queryOf(m, 0), "filters")
		}, ""},
		{"a fleet template histogram", func(m obj) { queryOf(m, 2)["metric"] = "rpc.server.duration" }, ""},
		{"three groupBy dimensions", func(m obj) {
			queryOf(m, 0)["metric"] = "svc.three" // record pass 14, row B5: three declared dimensions
			queryOf(m, 0)["groupBy"] = []any{"x", "y", "z"}
			delete(queryOf(m, 0), "filters")
		}, ""},
		{"value over a non-monotonic sum", func(m obj) { // row B6
			queryOf(m, 0)["metric"] = "svc.updown"
			queryOf(m, 0)["transform"] = "value"
			queryOf(m, 0)["groupBy"] = []any{"pool"}
			delete(queryOf(m, 0), "filters")
		}, ""},
		{"cardinality at the bound", func(m obj) {
			queryOf(m, 0)["metric"] = "svc.narrow"
			queryOf(m, 0)["groupBy"] = []any{"a", "b"}
			delete(queryOf(m, 0), "filters")
		}, ""},
		{"filter inside the declared values", func(m obj) { queryOf(m, 5)["filters"] = obj{"queue": "b"} }, ""},
		{"errorRate over a declared outcome set holding the errors", func(m obj) { derivedOf(m, 0)["numerator"] = "rpc.server.requests" }, ""},
		{"availability", func(m obj) { derivedOf(m, 0)["expression"] = "availability" }, ""},
		{"errorRate with the denominator named as the numerator", func(m obj) { derivedOf(m, 0)["denominator"] = "svc.requests" }, ""},
		{"five quantiles", func(m obj) { queryOf(m, 2)["quantiles"] = []any{0.1, 0.25, 0.5, 0.9, 0.99} }, ""},
		{"histogram without quantiles", func(m obj) { delete(queryOf(m, 2), "quantiles") }, ""},
		{"twelve stateTable columns", func(m obj) {
			queryOf(m, 3)["schemaId"] = "wide.state"
			queryOf(m, 3)["columns"] = []any{"p0", "p1", "p2", "p3", "p4", "p5", "p6", "p7", "p8", "p9", "p10", "p11"}
			queryOf(m, 3)["limit"] = 200
		}, ""},
		{"logs at their bounds", func(m obj) { queryOf(m, 4)["severityMin"] = 1; queryOf(m, 4)["limit"] = 200 }, ""},
		{"no derived list", func(m obj) {
			delete(m, "derived")
			panelOf(m, 1)["query"] = obj{"metric": "svc.requests", "transform": "increase", "windowSeconds": 600}
		}, ""},
		{"a title of 128 bytes", func(m obj) { m["title"] = str(128); panelOf(m, 0)["title"] = str(128) }, ""},
		{"a description of 512 bytes", func(m obj) { panelOf(m, 0)["description"] = str(512) }, ""},
		{"twenty-four panels", func(m obj) {
			var ps []any
			for i := range 24 {
				ps = append(ps, obj{"id": "p" + string(rune('a'+i)), "title": "t", "view": "logs", "query": obj{"severityMin": 9, "limit": 10}})
			}
			m["panels"] = ps
			delete(m, "derived")
		}, ""},
	}
	for _, c := range ok {
		mm := base()
		c.mut(mm)
		if _, err := dashboard.Parse(marshal(t, mm), cat); err != nil {
			t.Errorf("FAIL %s: refused: %v", c.name, err)
		}
	}
}

// TestManifestSyntax: input that is not one strict JSON object is refused,
// never half-read.
func TestManifestSyntax(t *testing.T) {
	cat := fixture()
	good := string(marshal(t, base()))
	for name, raw := range map[string]string{
		"not JSON":              `not json`,
		"empty":                 ``,
		"an array":              `[]`,
		"null":                  `null`,
		"a string":              `"x"`,
		"trailing data":         good + ` {}`,
		"duplicate member name": strings.Replace(good, `"title":"Service overview"`, `"title":"a","title":"b"`, 1),
		"invalid UTF-8":         strings.Replace(good, `Service overview`, "Service \xff overview", 1),
		"truncated":             good[:len(good)-1],
	} {
		var de *dashboard.Error
		if _, err := dashboard.Parse(jsontext.Value(raw), cat); !errors.As(err, &de) {
			t.Errorf("FAIL %s: err = %v, want a *dashboard.Error", name, err)
		}
	}
	if _, err := dashboard.Parse(jsontext.Value(good), nil); err == nil {
		t.Errorf("FAIL a nil catalog resolved the base manifest's references")
	}
}

// TestManifestScope is row B2: a manifest reads only its authenticated
// source, and cannot run scripts, templates, SQL or PromQL, load plugins,
// fetch URLs or render HTML: the grammar is closed, and a name outside the
// source's catalog and the fleet templates is not a reference.
func TestManifestScope(t *testing.T) {
	runRejects(t, []reject{
		{"another source named on the manifest", func(m obj) { m["source"] = "other" }, "source"},
		{"another managed server named on the manifest", func(m obj) { m["managedServer"] = "other" }, "managedServer"},
		{"another source named on a panel", func(m obj) { panelOf(m, 0)["source"] = "other" }, "panels[0].source"},
		{"another source named in a query", func(m obj) { queryOf(m, 0)["source"] = "other" }, "panels[0].query.source"},
		{"another source named in a histogram query", func(m obj) { queryOf(m, 2)["source"] = "other" }, "panels[2].query.source"},
		{"another source named in a logs query", func(m obj) { queryOf(m, 4)["managedServer"] = "other" }, "panels[4].query.managedServer"},
		{"another source named in a derived series", func(m obj) { derivedOf(m, 0)["source"] = "other" }, "derived[0].source"},
		{"a descriptor of another source", func(m obj) { queryOf(m, 0)["metric"] = "other.requests" }, "panels[0].query.metric"},
		{"a descriptor qualified by another source", func(m obj) { queryOf(m, 0)["metric"] = "other/svc.requests" }, "panels[0].query.metric"},
		{"a derived series over another source's descriptor", func(m obj) { derivedOf(m, 1)["numerator"] = "other.hits" }, "derived[1].numerator"},
		{"a state schema of another source", func(m obj) { queryOf(m, 3)["schemaId"] = "other.state" }, "panels[3].query.schemaId"},
		{"a script in a query", func(m obj) { queryOf(m, 0)["script"] = "1+1" }, "panels[0].query.script"},
		{"a template in a query", func(m obj) { queryOf(m, 0)["template"] = "{{.x}}" }, "panels[0].query.template"},
		{"SQL in a query", func(m obj) { queryOf(m, 0)["sql"] = "select 1" }, "panels[0].query.sql"},
		{"PromQL in a query", func(m obj) { queryOf(m, 0)["promql"] = "up" }, "panels[0].query.promql"},
		{"an expression in a query", func(m obj) { queryOf(m, 0)["expression"] = "a/b" }, "panels[0].query.expression"},
		{"a URL in a query", func(m obj) { queryOf(m, 0)["url"] = "http://example.invalid" }, "panels[0].query.url"},
		{"HTML on a panel", func(m obj) { panelOf(m, 0)["html"] = "<b>x</b>" }, "panels[0].html"},
		{"a plugin on the manifest", func(m obj) { m["plugin"] = "x" }, "plugin"},
		{"a script in a logs query", func(m obj) { queryOf(m, 4)["script"] = "x" }, "panels[4].query.script"},
		{"a script in a stateTable query", func(m obj) { queryOf(m, 3)["script"] = "x" }, "panels[3].query.script"},
		{"an inline derived definition in a query", func(m obj) {
			queryOf(m, 1)["derived"] = obj{"expression": "errorRate", "numerator": "svc.requests"}
		}, "panels[1].query.derived"},
	})
	// A name outside A.1's pattern is refused as malformed, before any lookup.
	m := base()
	queryOf(m, 0)["metric"] = "other/svc.requests"
	var de *dashboard.Error
	if _, err := dashboard.Parse(marshal(t, m), fixture()); !errors.As(err, &de) || !strings.Contains(de.Reason, "does not match") {
		t.Errorf("FAIL a descriptor qualified by another source: err = %v, want a pattern refusal", err)
	}
	// A fleet template is global: a source uses one without declaring it.
	m = base()
	queryOf(m, 0)["metric"] = "rpc.server.requests"
	delete(queryOf(m, 0), "filters")
	queryOf(m, 0)["groupBy"] = []any{"outcome"} // record pass 14, row B5: the template's tool declares no values
	if _, err := dashboard.Parse(marshal(t, m), fixture()); err != nil {
		t.Errorf("FAIL a fleet template was refused: %v", err)
	}
	// Source-declared descriptors are not template names: a manifest cannot
	// reach a descriptor the catalog lacks by spelling a template's id.
	m = base()
	queryOf(m, 0)["metric"] = "rpc.server.nope"
	if _, err := dashboard.Parse(marshal(t, m), fixture()); err == nil {
		t.Errorf("FAIL an undeclared name in a template's namespace was accepted")
	}
}

// TestUnsupportedPanel is row B3: a panel type this dashboard does not know
// is a bounded explanatory card, and its fields are not reinterpreted as
// those of another type. The rest of the manifest is unaffected.
func TestUnsupportedPanel(t *testing.T) {
	cat := fixture()
	m := base()
	m["panels"] = append(m["panels"].([]any), obj{"id": "future", "title": "Sankey", "view": "sankey",
		"query": obj{"metric": "other.requests", "transform": "rate", "windowSeconds": 1, "flows": []any{"a", "b"}}})
	got, err := dashboard.Parse(marshal(t, m), cat)
	if err != nil {
		t.Fatalf("FAIL an unknown panel type refused the manifest: %v", err)
	}
	p := got.Panels[6]
	if p.Supported || p.View != "sankey" || p.ID != "future" || p.Title != "Sankey" {
		t.Errorf("FAIL unsupported panel %+v", p)
	}
	if p.Series != nil || p.Histogram != nil || p.StateTable != nil || p.Logs != nil {
		t.Errorf("FAIL an unsupported panel's fields were read as a known type: %+v", p)
	}
	if p.Card == "" || len(p.Card) > dashboard.MaxCard || !strings.Contains(p.Card, "sankey") {
		t.Errorf("FAIL card %q, want a bounded text naming the type", p.Card)
	}
	for i := range 6 {
		if !got.Panels[i].Supported || got.Panels[i].Card != "" {
			t.Errorf("FAIL panel %d lost its type: %+v", i, got.Panels[i])
		}
	}
	runRejects(t, []reject{
		{"a view of markup", func(m obj) { panelOf(m, 0)["view"] = "<script>" }, "panels[0].view"},
		{"a view of 33 bytes", func(m obj) { panelOf(m, 0)["view"] = "a" + str(32) }, "panels[0].view"},
		{"an unsupported panel with a non-object query", func(m obj) {
			panelOf(m, 0)["view"] = "sankey"
			panelOf(m, 0)["query"] = "x"
		}, "panels[0].query"},
		{"an unsupported panel with an unbounded title", func(m obj) {
			panelOf(m, 0)["view"] = "sankey"
			panelOf(m, 0)["title"] = str(129)
		}, "panels[0].title"},
	})
}

// TestManifestDerivedDefinedOnce is the manifest half of row B4: a derived
// series is defined once, in the manifest's derived list, and every panel
// that names it holds that one definition; no panel carries an expression of
// its own. (The numbers are computed once by the engine's query package.)
func TestManifestDerivedDefinedOnce(t *testing.T) {
	cat := fixture()
	m := base()
	panelOf(m, 5)["query"] = obj{"derived": "svc.error_rate", "transform": "value", "windowSeconds": 60}
	got, err := dashboard.Parse(marshal(t, m), cat)
	if err != nil {
		t.Fatal(err)
	}
	a, b := got.Panels[1].Series, got.Panels[5].Series
	if a == nil || b == nil || a.Derived == nil || a.Derived != b.Derived || a.Derived != got.Derived[0] {
		t.Errorf("FAIL panels 1 and 5 do not share the manifest's one definition: %+v %+v", a, b)
	}
	if d := got.Derived[0]; d.ID != "svc.error_rate" || d.Expression != "errorRate" || d.Numerator != "svc.requests" || d.Denominator != "svc.requests" {
		t.Errorf("FAIL derived %+v", d)
	}
	if d := got.Derived[1]; d.Expression != "ratio" || d.Numerator != "svc.hits" || d.Denominator != "svc.requests" {
		t.Errorf("FAIL ratio %+v", d)
	}
}

// TestValidatorThroughEngine checks the validator where the engine calls it,
// under the catalog lock (PLAN follow-up 3): a validator that called back
// into the engine would deadlock here. A refusal leaves nothing registered.
func TestValidatorThroughEngine(t *testing.T) {
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc", ServiceVersion: "1"},
		Root: t.TempDir(), Manifests: dashboard.Validator()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	cat := source()
	register := func(c cssa.Catalog) error {
		done := make(chan error, 1)
		go func() { done <- e.Register(context.Background(), c) }()
		select {
		case err := <-done:
			return err
		case <-time.After(30 * time.Second):
			t.Fatal("Register did not return: the validator called back into the engine?")
			return nil
		}
	}
	bad := base()
	queryOf(bad, 0)["metric"] = "svc.nope"
	err = register(cssa.Catalog{Descriptors: cat.Descriptors, StateSchemas: cat.StateSchemas, Manifests: []jsontext.Value{marshal(t, bad)}})
	var ce *cssa.Error
	if !errors.Is(err, cssa.ErrInvalid) || !errors.As(err, &ce) || ce.Code != cssa.CodeInvalidRecord || !strings.Contains(err.Error(), "panels[0].query.metric") {
		t.Fatalf("FAIL a bad manifest: err = %v, want ErrInvalid naming panels[0].query.metric", err)
	}
	if _, found := e.Descriptor("svc.requests"); found {
		t.Errorf("FAIL a refused catalog registered a descriptor")
	}
	if err := register(cssa.Catalog{Descriptors: cat.Descriptors, StateSchemas: cat.StateSchemas, Manifests: []jsontext.Value{marshal(t, base())}}); err != nil {
		t.Fatalf("FAIL a valid manifest: %v", err)
	}
	if _, found := e.Descriptor("svc.requests"); !found {
		t.Errorf("FAIL the accepted catalog did not register")
	}
	// A manifest naming a fleet template needs no declaration by the source.
	m := base()
	queryOf(m, 0)["metric"] = "rpc.server.requests"
	delete(queryOf(m, 0), "filters")
	queryOf(m, 0)["groupBy"] = []any{"outcome"} // record pass 14, row B5: the template's tool declares no values
	if err := register(cssa.Catalog{Manifests: []jsontext.Value{marshal(t, m)}}); err != nil {
		t.Fatalf("FAIL a template manifest: %v", err)
	}
}
