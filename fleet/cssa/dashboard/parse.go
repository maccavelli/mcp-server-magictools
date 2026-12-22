package dashboard

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"regexp"
	"slices"
	"sort"
	"strconv"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

var (
	// dashboardIDPattern is A.6's dashboardId; panel IDs use it too, which
	// the record leaves open.
	dashboardIDPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)
	// descriptorIDPattern is A.1's descriptor ID, which a derived series' ID
	// follows (A.4 names it where a series read takes it).
	descriptorIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_.]{0,127}$`)
	// viewPattern bounds an unsupported panel's type name, which the card
	// repeats.
	viewPattern = regexp.MustCompile(`^[a-z][A-Za-z0-9_-]{0,31}$`)
)

// instrumentSum is A.3's sum instrument, the one rate, increase and a
// derived series need monotonic (row B6).
const instrumentSum = "sum"

type parser struct {
	c       *cssa.Catalog
	derived map[string]*Derived
}

// Parse validates a manifest against the catalog of the source that puts it
// and returns its model. A refusal is a *Error naming the field.
func Parse(raw jsontext.Value, c *cssa.Catalog) (*Manifest, error) {
	if c == nil {
		c = &cssa.Catalog{}
	}
	p := &parser{c: c, derived: map[string]*Derived{}}
	top, err := object(bytes.TrimSpace(raw), "", "dashboardId", "title", "panels", "derived")
	if err != nil {
		return nil, err
	}
	m := &Manifest{}
	if m.DashboardID, err = text(top, "", "dashboardId", 64, true); err != nil {
		return nil, err
	}
	if !dashboardIDPattern.MatchString(m.DashboardID) {
		return nil, refuse("dashboardId", "%q does not match %s", m.DashboardID, dashboardIDPattern)
	}
	if m.Title, err = text(top, "", "title", MaxTitle, true); err != nil {
		return nil, err
	}
	if m.Derived, err = p.parseDerivedList(top); err != nil {
		return nil, err
	}
	if m.Panels, err = p.parsePanels(top); err != nil {
		return nil, err
	}
	return m, nil
}

func joinPath(parent, name string) string {
	if parent == "" {
		return name
	}
	return parent + "." + name
}

func at(parent string, i int) string { return parent + "[" + strconv.Itoa(i) + "]" }

// object decodes raw as one JSON object whose members are among allowed. A
// duplicate member name, a member outside allowed, and anything that is not
// one object are refused.
func object(raw jsontext.Value, path string, allowed ...string) (map[string]jsontext.Value, error) {
	if raw.Kind() != '{' {
		return nil, refuse(path, "must be an object")
	}
	var m map[string]jsontext.Value
	if err := jsonv2.Unmarshal(raw, &m); err != nil {
		return nil, refuse(path, "not strict JSON: %v", err)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !slices.Contains(allowed, k) {
			return nil, refuse(joinPath(path, k), "is not a member of this object; the manifest grammar is closed")
		}
	}
	return m, nil
}

// text reads a string member of at most max bytes, empty only when it is not
// required.
func text(m map[string]jsontext.Value, path, key string, limit int, required bool) (string, error) {
	raw, ok := m[key]
	if !ok {
		if required {
			return "", refuse(joinPath(path, key), "is required")
		}
		return "", nil
	}
	var s string
	if raw.Kind() != '"' || jsonv2.Unmarshal(raw, &s) != nil {
		return "", refuse(joinPath(path, key), "must be a string")
	}
	if s == "" && required || len(s) > limit {
		return "", refuse(joinPath(path, key), "must be 1 to %d bytes", limit)
	}
	return s, nil
}

// integer reads an integer member within [lo, hi]; it is required.
func integer(m map[string]jsontext.Value, path, key string, lo, hi int) (int, error) {
	raw, ok := m[key]
	if !ok {
		return 0, refuse(joinPath(path, key), "is required")
	}
	var n int64
	if raw.Kind() != '0' || jsonv2.Unmarshal(raw, &n) != nil {
		return 0, refuse(joinPath(path, key), "must be an integer")
	}
	if n < int64(lo) || n > int64(hi) {
		return 0, refuse(joinPath(path, key), "must be %d to %d", lo, hi)
	}
	return int(n), nil
}

// list decodes raw as an array of between lo and hi elements.
func list(raw jsontext.Value, path string, lo, hi int) ([]jsontext.Value, error) {
	var out []jsontext.Value
	if raw.Kind() != '[' || jsonv2.Unmarshal(raw, &out) != nil {
		return nil, refuse(path, "must be an array")
	}
	if len(out) < lo || len(out) > hi {
		return nil, refuse(path, "must hold %d to %d elements, not %d", lo, hi, len(out))
	}
	return out, nil
}

// strings decodes raw as an array of between lo and hi distinct strings.
func stringList(raw jsontext.Value, path string, lo, hi int) ([]string, error) {
	els, err := list(raw, path, lo, hi)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(els))
	for i, el := range els {
		if el.Kind() != '"' || jsonv2.Unmarshal(el, &out[i]) != nil {
			return nil, refuse(at(path, i), "must be a string")
		}
		if slices.Contains(out[:i], out[i]) {
			return nil, refuse(at(path, i), "%q is named twice", out[i])
		}
	}
	return out, nil
}

// lookup resolves a descriptor in the catalog the validator was handed. The
// engine's Register hands it the source's catalog merged with the fleet
// templates (A.3), which a source uses without declaring them, so a template
// resolves here and nothing outside that catalog does.
func (p *parser) lookup(id cssa.DescriptorID) (cssa.Descriptor, bool) {
	for _, d := range p.c.Descriptors {
		if d.ID == id {
			return d, true
		}
	}
	return cssa.Descriptor{}, false
}

// resolve reads a descriptor reference member and finds its descriptor.
func (p *parser) resolve(m map[string]jsontext.Value, path, key string) (cssa.Descriptor, error) {
	s, err := text(m, path, key, 128, true)
	if err != nil {
		return cssa.Descriptor{}, err
	}
	at := joinPath(path, key)
	if !descriptorIDPattern.MatchString(s) {
		return cssa.Descriptor{}, refuse(at, "%q does not match %s", s, descriptorIDPattern)
	}
	d, ok := p.lookup(cssa.DescriptorID(s))
	if !ok {
		return cssa.Descriptor{}, refuse(at, "%q is not declared by this source or a fleet template", s)
	}
	return d, nil
}

func dimension(d cssa.Descriptor, name string) (cssa.Dimension, bool) {
	for _, dim := range d.Dimensions {
		if dim.Name == name {
			return dim, true
		}
	}
	return cssa.Dimension{}, false
}

func (p *parser) parseDerivedList(top map[string]jsontext.Value) ([]*Derived, error) {
	raw, ok := top["derived"]
	if !ok {
		return nil, nil
	}
	els, err := list(raw, "derived", 0, MaxDerived)
	if err != nil {
		return nil, err
	}
	out := make([]*Derived, 0, len(els))
	for i, el := range els {
		d, err := p.parseDerived(el, at("derived", i))
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func (p *parser) parseDerived(raw jsontext.Value, path string) (*Derived, error) {
	m, err := object(raw, path, "id", "expression", "numerator", "denominator")
	if err != nil {
		return nil, err
	}
	d := &Derived{}
	if d.ID, err = text(m, path, "id", 128, true); err != nil {
		return nil, err
	}
	if !descriptorIDPattern.MatchString(d.ID) {
		return nil, refuse(joinPath(path, "id"), "%q does not match %s", d.ID, descriptorIDPattern)
	}
	if p.derived[d.ID] != nil {
		return nil, refuse(joinPath(path, "id"), "%q is defined twice", d.ID)
	}
	if d.Expression, err = text(m, path, "expression", 32, true); err != nil {
		return nil, err
	}
	if !slices.Contains([]string{ExprRatio, ExprErrorRate, ExprAvailability}, d.Expression) {
		return nil, refuse(joinPath(path, "expression"), "%q is not ratio, errorRate or availability", d.Expression)
	}
	num, err := p.resolve(m, path, "numerator")
	if err != nil {
		return nil, err
	}
	if err := requireSum(num, joinPath(path, "numerator")); err != nil {
		return nil, err
	}
	d.Numerator, d.Denominator = num.ID, num.ID
	if d.Expression == ExprRatio {
		den, err := p.resolve(m, path, "denominator")
		if err != nil {
			return nil, err
		}
		if err := requireSum(den, joinPath(path, "denominator")); err != nil {
			return nil, err
		}
		d.Denominator = den.ID
	} else {
		if err := requestsOutcome(num, joinPath(path, "numerator")); err != nil {
			return nil, err
		}
		if _, given := m["denominator"]; given {
			den, err := p.resolve(m, path, "denominator")
			if err != nil {
				return nil, err
			}
			if den.ID != num.ID {
				return nil, refuse(joinPath(path, "denominator"), "an %s is over one requests descriptor: omit the denominator or name the numerator", d.Expression)
			}
		}
	}
	p.derived[d.ID] = d
	return d, nil
}

// requireSum: a derived series is a ratio of reset-aware differences, which
// only a sum has (A.8).
func requireSum(d cssa.Descriptor, path string) error {
	if d.Instrument != "sum" {
		return refuse(path, "%s is a %s: a derived series is over sums", d.ID, d.Instrument)
	}
	if d.Instrument == instrumentSum && !d.Monotonic {
		return refuse(path, "%s is a sum that is not monotonic: a derived series is over monotonic sums (row B6)", d.ID)
	}
	return nil
}

// requestsOutcome: errorRate and availability count requests by outcome
// (A.8), so the descriptor needs that dimension, and where it declares the
// values, the two error outcomes among them.
func requestsOutcome(d cssa.Descriptor, path string) error {
	dim, ok := dimension(d, "outcome")
	if !ok {
		return refuse(path, "%s has no outcome dimension", d.ID)
	}
	if dim.Values != nil && (!slices.Contains(dim.Values, "tool_error") || !slices.Contains(dim.Values, "protocol_error")) {
		return refuse(path, "%s's outcome values omit tool_error or protocol_error", d.ID)
	}
	return nil
}

func (p *parser) parsePanels(top map[string]jsontext.Value) ([]Panel, error) {
	raw, ok := top["panels"]
	if !ok {
		return nil, refuse("panels", "is required")
	}
	els, err := list(raw, "panels", 1, MaxPanels)
	if err != nil {
		return nil, err
	}
	out := make([]Panel, 0, len(els))
	ids := map[string]bool{}
	for i, el := range els {
		pn, err := p.parsePanel(el, at("panels", i), ids)
		if err != nil {
			return nil, err
		}
		out = append(out, pn)
	}
	return out, nil
}

func (p *parser) parsePanel(raw jsontext.Value, path string, ids map[string]bool) (Panel, error) {
	m, err := object(raw, path, "id", "title", "description", "view", "query")
	if err != nil {
		return Panel{}, err
	}
	var pn Panel
	if pn.ID, err = text(m, path, "id", 64, true); err != nil {
		return pn, err
	}
	if !dashboardIDPattern.MatchString(pn.ID) {
		return pn, refuse(joinPath(path, "id"), "%q does not match %s", pn.ID, dashboardIDPattern)
	}
	if ids[pn.ID] {
		return pn, refuse(joinPath(path, "id"), "%q names two panels", pn.ID)
	}
	ids[pn.ID] = true
	if pn.Title, err = text(m, path, "title", MaxTitle, true); err != nil {
		return pn, err
	}
	if pn.Description, err = text(m, path, "description", MaxDescription, false); err != nil {
		return pn, err
	}
	if pn.View, err = text(m, path, "view", 32, true); err != nil {
		return pn, err
	}
	if !viewPattern.MatchString(pn.View) {
		return pn, refuse(joinPath(path, "view"), "%q does not match %s", pn.View, viewPattern)
	}
	q, ok := m["query"]
	if !ok {
		return pn, refuse(joinPath(path, "query"), "is required")
	}
	qpath := joinPath(path, "query")
	pn.Supported = true
	switch pn.View {
	case ViewTimeseries, ViewStat:
		pn.Series, err = p.parseSeries(q, qpath)
	case ViewHistogram:
		pn.Histogram, err = p.parseHistogram(q, qpath)
	case ViewStateTable:
		pn.StateTable, err = p.parseStateTable(q, qpath)
	case ViewLogs:
		pn.Logs, err = parseLogs(q, qpath)
	default:
		// A type this dashboard does not know: a card, and the query is read
		// as nothing (row B3). It must still be one object.
		pn.Supported = false
		pn.Card = "Panel type " + strconv.Quote(pn.View) + " is not supported by this dashboard."
		if q.Kind() != '{' {
			err = refuse(qpath, "must be an object")
		}
	}
	return pn, err
}

func (p *parser) parseSeries(raw jsontext.Value, path string) (*SeriesQuery, error) {
	m, err := object(raw, path, "metric", "derived", "transform", "windowSeconds", "groupBy", "filters")
	if err != nil {
		return nil, err
	}
	_, hasMetric := m["metric"]
	_, hasDerived := m["derived"]
	if hasMetric == hasDerived {
		return nil, refuse(path, "names exactly one of metric and derived")
	}
	q := &SeriesQuery{}
	if q.Transform, err = text(m, path, "transform", 16, true); err != nil {
		return nil, err
	}
	if !slices.Contains([]string{TransformValue, TransformRate, TransformIncrease}, q.Transform) {
		return nil, refuse(joinPath(path, "transform"), "%q is not value, rate or increase", q.Transform)
	}
	if q.WindowSeconds, err = integer(m, path, "windowSeconds", MinWindowSeconds, MaxWindowSeconds); err != nil {
		return nil, err
	}
	if hasDerived {
		return q, p.seriesOfDerived(q, m, path)
	}
	d, err := p.resolve(m, path, "metric")
	if err != nil {
		return nil, err
	}
	q.Metric = d.ID
	switch {
	case d.Instrument == "histogram":
		return nil, refuse(joinPath(path, "metric"), "%s is a histogram: a histogram panel reads it", d.ID)
	case d.Instrument == "gauge" && q.Transform != TransformValue:
		return nil, refuse(joinPath(path, "transform"), "%s on a gauge: only value", q.Transform)
	case d.Instrument == instrumentSum && !d.Monotonic && q.Transform != TransformValue:
		return nil, refuse(joinPath(path, "transform"), "%s on %s, a sum that is not monotonic: only value (row B6)", q.Transform, d.ID)
	}
	if err := groupBy(q, m, d, path); err != nil {
		return nil, err
	}
	return q, filters(q, m, d, path)
}

func (p *parser) seriesOfDerived(q *SeriesQuery, m map[string]jsontext.Value, path string) error {
	id, err := text(m, path, "derived", 128, true)
	if err != nil {
		return err
	}
	d := p.derived[id]
	if d == nil {
		return refuse(joinPath(path, "derived"), "%q is not a derived series of this manifest; define it in the derived list", id)
	}
	if q.Transform != TransformValue {
		return refuse(joinPath(path, "transform"), "a derived series is read as value, not %s", q.Transform)
	}
	for _, k := range []string{"groupBy", "filters"} {
		if _, ok := m[k]; ok {
			return refuse(joinPath(path, k), "a derived series is computed once for the source: no %s", k)
		}
	}
	q.Derived = d
	return nil
}

// groupBy reads the groupBy member: dimensions of the descriptor, at most
// MaxGroupBy, whose declared value sets multiply to at most MaxPanelSeries.
func groupBy(q *SeriesQuery, m map[string]jsontext.Value, d cssa.Descriptor, path string) error {
	raw, ok := m["groupBy"]
	if !ok {
		return nil
	}
	gpath := joinPath(path, "groupBy")
	names, err := stringList(raw, gpath, 0, MaxGroupBy)
	if err != nil {
		return err
	}
	groups := 1
	for i, n := range names {
		dim, ok := dimension(d, n)
		if !ok {
			return refuse(at(gpath, i), "%q is not a dimension of %s", n, d.ID)
		}
		if len(dim.Values) == 0 {
			return refuse(at(gpath, i), "%q declares no values, so grouping %s by it is unbounded (row B5)", n, d.ID)
		}
		groups *= len(dim.Values)
		if groups > MaxPanelSeries {
			return refuse(gpath, "grouping %s by these dimensions can show over %d series (result cardinality)", d.ID, MaxPanelSeries)
		}
	}
	q.GroupBy = names
	return nil
}

// filters reads the filters member: a dimension of the descriptor to one of
// its declared values, or to any string when it declares none.
func filters(q *SeriesQuery, m map[string]jsontext.Value, d cssa.Descriptor, path string) error {
	raw, ok := m["filters"]
	if !ok {
		return nil
	}
	fpath := joinPath(path, "filters")
	fm, err := object(raw, fpath, dimensionNames(d)...)
	if err != nil {
		return err
	}
	q.Filters = map[string]string{}
	for k, v := range fm {
		var s string
		if v.Kind() != '"' || jsonv2.Unmarshal(v, &s) != nil || len(s) > MaxFilterValue {
			return refuse(joinPath(fpath, k), "must be a string of at most %d bytes", MaxFilterValue)
		}
		dim, _ := dimension(d, k)
		if dim.Values != nil && !slices.Contains(dim.Values, s) {
			return refuse(joinPath(fpath, k), "%q is not a declared value of %s", s, k)
		}
		q.Filters[k] = s
	}
	return nil
}

func dimensionNames(d cssa.Descriptor) []string {
	out := make([]string, len(d.Dimensions))
	for i, dim := range d.Dimensions {
		out[i] = dim.Name
	}
	return out
}

func (p *parser) parseHistogram(raw jsontext.Value, path string) (*HistogramQuery, error) {
	m, err := object(raw, path, "metric", "quantiles", "windowSeconds")
	if err != nil {
		return nil, err
	}
	d, err := p.resolve(m, path, "metric")
	if err != nil {
		return nil, err
	}
	if d.Instrument != "histogram" {
		return nil, refuse(joinPath(path, "metric"), "%s is a %s: quantiles need a histogram", d.ID, d.Instrument)
	}
	q := &HistogramQuery{Metric: d.ID}
	if q.WindowSeconds, err = integer(m, path, "windowSeconds", MinWindowSeconds, MaxWindowSeconds); err != nil {
		return nil, err
	}
	if rawQ, ok := m["quantiles"]; ok {
		qpath := joinPath(path, "quantiles")
		els, err := list(rawQ, qpath, 1, MaxQuantiles)
		if err != nil {
			return nil, err
		}
		for i, el := range els {
			var f float64
			if el.Kind() != '0' || jsonv2.Unmarshal(el, &f) != nil {
				return nil, refuse(at(qpath, i), "must be a number")
			}
			if f <= 0 || f >= 1 {
				return nil, refuse(at(qpath, i), "%v is not between 0 and 1, exclusive", f)
			}
			if slices.Contains(q.Quantiles, f) {
				return nil, refuse(at(qpath, i), "%v is named twice", f)
			}
			q.Quantiles = append(q.Quantiles, f)
		}
	}
	return q, nil
}

// stateColumns are the members a stateTable may show of a schema: the
// document's root properties (the bound of row S17) and the entity.
func stateColumns(doc jsontext.Value) ([]string, error) {
	var root struct {
		Properties map[string]jsontext.Value `json:"properties"`
	}
	if err := jsonv2.Unmarshal(doc, &root); err != nil {
		return nil, err
	}
	out := []string{"entity"}
	for k := range root.Properties {
		out = append(out, k)
	}
	return out, nil
}

func (p *parser) parseStateTable(raw jsontext.Value, path string) (*StateTableQuery, error) {
	m, err := object(raw, path, "schemaId", "columns", "limit")
	if err != nil {
		return nil, err
	}
	id, err := text(m, path, "schemaId", 128, true)
	if err != nil {
		return nil, err
	}
	var doc jsontext.Value
	for _, s := range p.c.StateSchemas {
		if string(s.ID) == id {
			doc = s.Document
		}
	}
	if doc == nil {
		return nil, refuse(joinPath(path, "schemaId"), "%q is not a state schema of this source", id)
	}
	q := &StateTableQuery{SchemaID: cssa.SchemaID(id)}
	cpath := joinPath(path, "columns")
	rawCols, ok := m["columns"]
	if !ok {
		return nil, refuse(cpath, "is required")
	}
	if q.Columns, err = stringList(rawCols, cpath, 1, MaxColumns); err != nil {
		return nil, err
	}
	allowed, err := stateColumns(doc)
	if err != nil {
		return nil, refuse(joinPath(path, "schemaId"), "the schema's document is not readable: %v", err)
	}
	for i, c := range q.Columns {
		if !slices.Contains(allowed, c) {
			return nil, refuse(at(cpath, i), "%q is not a member of %s", c, id)
		}
	}
	if q.Limit, err = integer(m, path, "limit", 1, MaxRows); err != nil {
		return nil, err
	}
	return q, nil
}

func parseLogs(raw jsontext.Value, path string) (*LogsQuery, error) {
	m, err := object(raw, path, "severityMin", "limit")
	if err != nil {
		return nil, err
	}
	q := &LogsQuery{}
	if q.SeverityMin, err = integer(m, path, "severityMin", 1, 24); err != nil {
		return nil, err
	}
	if q.Limit, err = integer(m, path, "limit", 1, MaxRows); err != nil {
		return nil, err
	}
	return q, nil
}
