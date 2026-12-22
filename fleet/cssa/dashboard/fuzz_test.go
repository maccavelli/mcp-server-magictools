package dashboard_test

import (
	"encoding/json/jsontext"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/dashboard"
)

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// declared reports whether id is in the catalog the validator was handed,
// which holds the fleet templates (fixture).
func declared(c *cssa.Catalog, id cssa.DescriptorID) bool {
	return slices.ContainsFunc(c.Descriptors, func(d cssa.Descriptor) bool { return d.ID == id })
}

// checkModel asserts every bound A.6 and section 11 give, over an accepted
// manifest's model.
func checkModel(t *testing.T, c *cssa.Catalog, m *dashboard.Manifest) {
	t.Helper()
	if !idPattern.MatchString(m.DashboardID) || m.Title == "" || len(m.Title) > 128 {
		t.Errorf("FAIL dashboard header %q %q", m.DashboardID, m.Title)
	}
	if len(m.Panels) < 1 || len(m.Panels) > 24 || len(m.Derived) > 24 {
		t.Errorf("FAIL %d panels, %d derived", len(m.Panels), len(m.Derived))
	}
	seen := map[string]bool{}
	for i, p := range m.Panels {
		if seen[p.ID] || !idPattern.MatchString(p.ID) || p.Title == "" || len(p.Title) > 128 || len(p.Description) > 512 {
			t.Errorf("FAIL panel %d header %+v", i, p)
		}
		seen[p.ID] = true
		checkPanel(t, c, m, p)
	}
}

func checkPanel(t *testing.T, c *cssa.Catalog, m *dashboard.Manifest, p dashboard.Panel) {
	t.Helper()
	queries := 0
	for _, set := range []bool{p.Series != nil, p.Histogram != nil, p.StateTable != nil, p.Logs != nil} {
		if set {
			queries++
		}
	}
	if !p.Supported {
		if queries != 0 || p.Card == "" || len(p.Card) > dashboard.MaxCard {
			t.Errorf("FAIL unsupported panel %+v", p)
		}
		return
	}
	if queries != 1 || p.Card != "" {
		t.Errorf("FAIL supported panel with %d queries: %+v", queries, p)
	}
	switch {
	case p.Series != nil:
		s := p.Series
		if (s.Metric == "") == (s.Derived == nil) || s.WindowSeconds < 10 || s.WindowSeconds > 86400 || len(s.GroupBy) > 3 {
			t.Errorf("FAIL series query %+v", s)
		}
		if s.Metric != "" && !declared(c, s.Metric) {
			t.Errorf("FAIL series metric %q resolves nowhere", s.Metric)
		}
		if s.Derived != nil && !slices.Contains(m.Derived, s.Derived) {
			t.Errorf("FAIL series derived %+v is not the manifest's", s.Derived)
		}
	case p.Histogram != nil:
		h := p.Histogram
		if !declared(c, h.Metric) || h.WindowSeconds < 10 || h.WindowSeconds > 86400 || len(h.Quantiles) > 5 {
			t.Errorf("FAIL histogram query %+v", h)
		}
		for _, q := range h.Quantiles {
			if q <= 0 || q >= 1 {
				t.Errorf("FAIL quantile %v", q)
			}
		}
	case p.StateTable != nil:
		s := p.StateTable
		if len(s.Columns) < 1 || len(s.Columns) > 12 || s.Limit < 1 || s.Limit > 200 {
			t.Errorf("FAIL stateTable query %+v", s)
		}
	case p.Logs != nil:
		if l := p.Logs; l.SeverityMin < 1 || l.SeverityMin > 24 || l.Limit < 1 || l.Limit > 200 {
			t.Errorf("FAIL logs query %+v", l)
		}
	}
}

// FuzzManifest: whatever the bytes, Parse never panics, always agrees with
// Validate, refuses with a *dashboard.Error, and an accepted manifest's model
// holds every bound.
func FuzzManifest(f *testing.F) {
	cat := fixture()
	add := func(m obj) { f.Add([]byte(marshal(f, m))) }
	add(base())
	m := base()
	m["panels"] = append(m["panels"].([]any), obj{"id": "future", "title": "Sankey", "view": "sankey", "query": obj{"flows": []any{1}}})
	add(m)
	m = base()
	queryOf(m, 0)["metric"] = "rpc.server.requests"
	add(m)
	m = base()
	m["panels"] = []any{}
	add(m)
	m = base()
	panelOf(m, 0)["title"] = strings.Repeat("x", 129)
	add(m)
	m = base()
	queryOf(m, 0)["windowSeconds"] = 5
	add(m)
	for _, s := range []string{``, `null`, `[]`, `{}`, `{"panels":[null]}`, `{"dashboardId":"a","title":"t","panels":[{"id":"a","title":"t","view":"logs","query":null}]}`,
		`{"dashboardId":"a","dashboardId":"b"}`, `{"panels":[{"id":"a"}]}`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		got, err := dashboard.Parse(jsontext.Value(raw), cat)
		verr := dashboard.Validator().Validate(jsontext.Value(raw), cat)
		if (err == nil) != (verr == nil) {
			t.Fatalf("FAIL Parse = %v, Validate = %v", err, verr)
		}
		if err != nil {
			var de *dashboard.Error
			if !errors.As(err, &de) || de.Reason == "" {
				t.Fatalf("FAIL refusal %v is not a *dashboard.Error with a reason", err)
			}
			return
		}
		checkModel(t, cat, got)
	})
}
