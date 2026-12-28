package wire

// The generator of audit_constructors.go and audit_constructors_table_test.go
// (0047 PLAN step 3; MADR row U50, 2026-12-27).
//
// It reads only the committed cssa.control.audit document and CS1's vector
// generator (schema.Vectors), whose minimal valid instances name every live
// variant combination, one each. For each combination it writes one
// constructor over ControlAudit: a tag the combination pins to one value is
// set by the constructor; every other member the combination admits is a
// parameter, in ControlAudit's field order. A parameter the combination
// requires is a value, which the constructor points a pointer member at; an
// optional one is the member's own pointer (or slice), nil absent, as
// ControlAudit's omitzero members are (MADR row U50's amendment of
// 2026-12-27, the owner's "Pointer members + omitzero"); a member the
// combination forbids has no parameter. The table file holds one call per
// value of each tag parameter, with sample values inside the combination's
// bounds.
// TestAuditConstructorsGenerated regenerates both files and fails on any
// difference from the committed ones, naming the first differing line.
//
// Regenerate, from fleet/ with GOWORK=off, after a change to the document:
//
//	go test ./cssa/wire -run '^TestAuditConstructorsGenerated$' -count=1 -args -update-audit

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"flag"
	"fmt"
	"go/format"
	"math"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/schema"
)

var updateAudit = flag.Bool("update-audit", false, "rewrite audit_constructors.go and its table from the committed cssa.control.audit document")

const (
	auditConstructorsFile = "audit_constructors.go"
	auditTableFile        = "audit_constructors_table_test.go"
)

// auditRule is one member's rule in a variant (or at the root): absent from
// the variant's properties is any value; false forbids the member; an enum or
// const narrows its values; a minimum and maximum its range.
type auditRule struct {
	forbidden bool
	values    []string
	lo, hi    float64
}

type auditVariant struct {
	title    string
	required []string
	rules    map[string]auditRule
}

type auditMember struct {
	name    string // the JSON member
	field   string // ControlAudit's field
	goType  string // the value's type: string, int, uint32, []string
	pointer bool   // the field is a pointer to goType
	enum    []string
	pattern string
	lo, hi  float64
	items   []string
}

type auditDocument struct {
	required []string
	members  map[string]auditMember
	order    []string // ControlAudit's field order, by JSON member
	facets   [][]auditVariant
}

func parseRule(raw jsontext.Value) (auditRule, error) {
	r := auditRule{lo: math.Inf(-1), hi: math.Inf(1)}
	switch strings.TrimSpace(string(raw)) {
	case "true":
		return r, nil
	case "false":
		r.forbidden = true
		return r, nil
	}
	var o struct {
		Enum    []string `json:"enum"`
		Const   *string  `json:"const"`
		Minimum *float64 `json:"minimum"`
		Maximum *float64 `json:"maximum"`
	}
	if err := jsonv2.Unmarshal(raw, &o, jsonv2.RejectUnknownMembers(true)); err != nil {
		return r, err
	}
	r.values = o.Enum
	if o.Const != nil {
		r.values = []string{*o.Const}
	}
	if o.Minimum != nil {
		r.lo = *o.Minimum
	}
	if o.Maximum != nil {
		r.hi = *o.Maximum
	}
	return r, nil
}

// readAuditDocument parses the committed document's root members, its facets
// and their variants' rules, and ControlAudit's fields.
func readAuditDocument(raw []byte) (*auditDocument, error) {
	var doc struct {
		Required   []string `json:"required"`
		Properties map[string]struct {
			Type      string   `json:"type"`
			Enum      []string `json:"enum"`
			Pattern   string   `json:"pattern"`
			Minimum   *float64 `json:"minimum"`
			Maximum   *float64 `json:"maximum"`
			MaxLength *int     `json:"maxLength"`
			MinLength *int     `json:"minLength"`
			Items     *struct {
				Enum []string `json:"enum"`
			} `json:"items"`
		} `json:"properties"`
		AllOf []struct {
			OneOf []struct {
				Title      string                    `json:"title"`
				Required   []string                  `json:"required"`
				Properties map[string]jsontext.Value `json:"properties"`
			} `json:"oneOf"`
		} `json:"allOf"`
	}
	if err := jsonv2.Unmarshal(raw, &doc, jsonv2.RejectUnknownMembers(false)); err != nil {
		return nil, err
	}
	d := &auditDocument{required: doc.Required, members: map[string]auditMember{}}
	typ := reflect.TypeFor[ControlAudit]()
	for i := range typ.NumField() {
		f := typ.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		p, ok := doc.Properties[name]
		if !ok {
			return nil, fmt.Errorf("ControlAudit.%s (%s) is not a document property", f.Name, name)
		}
		m := auditMember{name: name, field: f.Name, goType: f.Type.String(), enum: p.Enum, pattern: p.Pattern,
			lo: math.Inf(-1), hi: math.Inf(1)}
		if f.Type.Kind() == reflect.Pointer {
			m.goType, m.pointer = f.Type.Elem().String(), true
		}
		if p.Minimum != nil {
			m.lo = *p.Minimum
		}
		if p.Maximum != nil {
			m.hi = *p.Maximum
		}
		if p.Items != nil {
			m.items = p.Items.Enum
		}
		d.members[name] = m
		d.order = append(d.order, name)
	}
	if len(d.order) != len(doc.Properties) {
		return nil, fmt.Errorf("ControlAudit has %d fields, the document %d properties", len(d.order), len(doc.Properties))
	}
	for _, f := range doc.AllOf {
		var vs []auditVariant
		for _, v := range f.OneOf {
			av := auditVariant{title: v.Title, required: v.Required, rules: map[string]auditRule{}}
			for m, rr := range v.Properties {
				r, err := parseRule(rr)
				if err != nil {
					return nil, fmt.Errorf("variant %s member %s: %w", v.Title, m, err)
				}
				av.rules[m] = r
			}
			vs = append(vs, av)
		}
		d.facets = append(d.facets, vs)
	}
	return d, nil
}

// combination is the variants a live combination names, one per facet.
func (d *auditDocument) combination(label string) ([]auditVariant, error) {
	titles := strings.Split(label, "+")
	if len(titles) != len(d.facets) {
		return nil, fmt.Errorf("combination %q names %d variants, the document has %d facets", label, len(titles), len(d.facets))
	}
	var out []auditVariant
	for i, t := range titles {
		j := slices.IndexFunc(d.facets[i], func(v auditVariant) bool { return v.title == t })
		if j < 0 {
			return nil, fmt.Errorf("combination %q: facet %d has no variant %s", label, i, t)
		}
		out = append(out, d.facets[i][j])
	}
	return out, nil
}

// need is what a combination asks of one member: required, forbidden, the
// values it admits (nil for any) and its range.
func (d *auditDocument) need(combo []auditVariant, name string) (req, forb bool, values []string, lo, hi float64) {
	m := d.members[name]
	req = slices.Contains(d.required, name)
	values = slices.Clone(m.enum)
	lo, hi = m.lo, m.hi
	for _, v := range combo {
		req = req || slices.Contains(v.required, name)
		r, ok := v.rules[name]
		if !ok {
			continue
		}
		forb = forb || r.forbidden
		lo, hi = math.Max(lo, r.lo), math.Min(hi, r.hi)
		if r.values != nil {
			if values == nil {
				values = slices.Clone(r.values)
			} else {
				values = slices.DeleteFunc(values, func(s string) bool { return !slices.Contains(r.values, s) })
			}
		}
	}
	return req, forb, values, lo, hi
}

// auditLiveCombinations is the label of every minimal valid instance
// schema.Vectors builds: one per live variant combination.
func auditLiveCombinations(raw []byte) ([]string, error) {
	sd, err := schema.Parse(raw, schema.Options{})
	if err != nil {
		return nil, err
	}
	var out []string
	for _, v := range schema.Vectors(sd) {
		if label, ok := strings.CutSuffix(v.Name, "/valid"); ok && v.Valid {
			out = append(out, label)
		}
	}
	return out, nil
}

// goName is a combination's constructor name: NewAudit and each variant
// title in CamelCase.
func goName(label string) string {
	var b strings.Builder
	b.WriteString("NewAudit")
	for _, w := range strings.FieldsFunc(label, func(r rune) bool { return r == '+' || r == '-' }) {
		b.WriteString(strings.ToUpper(w[:1]) + w[1:])
	}
	return b.String()
}

// paramName is a field's parameter name: its leading capital run lowered,
// keeping the run's last capital when a lower-case letter follows
// (AuditID auditID, TTLSeconds ttlSeconds, PeerPID peerPID).
func paramName(field string) string {
	r := []rune(field)
	n := 0
	for n < len(r) && unicode.IsUpper(r[n]) {
		n++
	}
	if n > 1 && n < len(r) {
		n--
	}
	for i := range n {
		r[i] = unicode.ToLower(r[i])
	}
	return string(r)
}

// auditParam is one constructor parameter.
type auditParam struct {
	member   auditMember
	required bool
	values   []string // a tag parameter's admitted values
	lo, hi   float64
}

// auditConstructor is one combination's constructor.
type auditConstructor struct {
	label  string
	name   string
	pinned [][2]string // member, value
	params []auditParam
}

func (d *auditDocument) constructor(label string) (auditConstructor, error) {
	combo, err := d.combination(label)
	if err != nil {
		return auditConstructor{}, err
	}
	c := auditConstructor{label: label, name: goName(label)}
	for _, name := range d.order {
		req, forb, values, lo, hi := d.need(combo, name)
		m := d.members[name]
		switch {
		case req && forb:
			return c, fmt.Errorf("%s: %s is required and forbidden: not a live combination", label, name)
		case forb:
			continue
		case m.enum != nil && len(values) == 0:
			if req {
				return c, fmt.Errorf("%s: %s admits no value", label, name)
			}
			continue
		case m.enum != nil && len(values) == 1 && req:
			c.pinned = append(c.pinned, [2]string{name, values[0]})
			continue
		case m.enum != nil && len(values) == 1:
			return c, fmt.Errorf("%s: %s is optional with one value; the generator has no form for it", label, name)
		}
		if m.enum == nil {
			values = nil
		}
		c.params = append(c.params, auditParam{member: m, required: req, values: values, lo: lo, hi: hi})
	}
	return c, nil
}

func quoteList(vs []string) string {
	q := make([]string, len(vs))
	for i, v := range vs {
		q[i] = strconv.Quote(v)
	}
	return strings.Join(q, ", ")
}

func (c auditConstructor) comment() string {
	var b strings.Builder
	fmt.Fprintf(&b, "// %s builds the cssa.control.audit event of the live\n// variant combination %s", c.name, strings.ReplaceAll(c.label, "+", " + "))
	var pins []string
	for _, p := range c.pinned {
		pins = append(pins, fmt.Sprintf("%s %q", p[0], p[1]))
	}
	fmt.Fprintf(&b, ": %s.", strings.Join(pins, ", "))
	var tags, opt []string
	for _, p := range c.params {
		if p.values != nil {
			tags = append(tags, fmt.Sprintf("%s one of %s", paramName(p.member.field), quoteList(p.values)))
		}
		if !p.required {
			opt = append(opt, paramName(p.member.field))
		}
	}
	if len(tags) > 0 {
		fmt.Fprintf(&b, " The parameter %s.", strings.Join(tags, "; "))
	}
	if len(opt) > 0 {
		fmt.Fprintf(&b, " Optional, nil absent: %s. Every other parameter is required;", strings.Join(opt, ", "))
	} else {
		b.WriteString(" Every parameter is required;")
	}
	b.WriteString(" Emit validates the event against the document.")
	return wrapComment(b.String())
}

// wrapComment re-flows a // comment to 78 columns.
func wrapComment(s string) string {
	words := strings.Fields(strings.ReplaceAll(s, "//", ""))
	var lines []string
	line := "//"
	for _, w := range words {
		if len(line)+1+len(w) > 78 && line != "//" {
			lines = append(lines, line)
			line = "//"
		}
		line += " " + w
	}
	return strings.Join(append(lines, line), "\n")
}

// sampleValue is a table call's value for one parameter, inside the
// combination's bounds.
func sampleValue(p auditParam, tag string) string {
	switch p.member.goType {
	case "string":
		switch {
		case p.values != nil:
			return strconv.Quote(tag)
		case p.member.name == "auditId":
			return "sampleAuditID"
		case p.member.name == "priorAuditId":
			return "samplePriorAuditID"
		case p.member.name == "sessionId":
			return "sampleSessionID"
		default:
			return strconv.Quote("sample " + p.member.name)
		}
	case "[]string":
		return "[]string{" + strconv.Quote(p.member.items[0]) + "}"
	default:
		want := map[string]float64{"requestedSeverity": 5, "fromSeverity": 9, "toSeverity": 5, "configuredSeverity": 9,
			"ttlSeconds": 600, "refusedCode": 3010, "peerPid": 4242}[p.member.name]
		return strconv.FormatFloat(math.Min(math.Max(want, p.lo), p.hi), 'f', -1, 64)
	}
}

// calls is one assignment per value of each tag parameter.
func (c auditConstructor) calls() []map[string]string {
	out := []map[string]string{{}}
	for _, p := range c.params {
		if p.values == nil {
			continue
		}
		var next []map[string]string
		for _, a := range out {
			for _, v := range p.values {
				b := map[string]string{}
				for k, x := range a {
					b[k] = x
				}
				b[p.member.name] = v
				next = append(next, b)
			}
		}
		out = next
	}
	return out
}

// generateAudit renders both files from the document and the live
// combinations.
func generateAudit(raw []byte) (constructors, table []byte, err error) {
	d, err := readAuditDocument(raw)
	if err != nil {
		return nil, nil, err
	}
	labels, err := auditLiveCombinations(raw)
	if err != nil {
		return nil, nil, err
	}
	var cs, ts bytes.Buffer
	cs.WriteString("// Code generated by TestAuditConstructorsGenerated (audit_gen_test.go); DO NOT EDIT.\n\n")
	cs.WriteString("package wire\n\n")
	fmt.Fprintf(&cs, "// The constructors of cssa.control.audit (0047 A.4, row U50): one per live variant\n")
	fmt.Fprintf(&cs, "// combination of the committed document, %d in all.\n\n", len(labels))
	ts.WriteString("// Code generated by TestAuditConstructorsGenerated (audit_gen_test.go); DO NOT EDIT.\n\n")
	ts.WriteString("package wire\n\n")
	ts.WriteString("// auditConstructorCases is one call per constructor and value of each of its\n")
	ts.WriteString("// tag parameters; opt false passes nil, an absent member, for every optional\n")
	ts.WriteString("// parameter.\n")
	ts.WriteString("var auditConstructorCases = []auditConstructorCase{\n")
	for _, label := range labels {
		c, err := d.constructor(label)
		if err != nil {
			return nil, nil, err
		}
		var params, fields []string
		fieldOf := map[string]string{}
		for _, p := range c.pinned {
			fieldOf[p[0]] = strconv.Quote(p[1])
			if d.members[p[0]].pointer {
				fieldOf[p[0]] = "new(" + fieldOf[p[0]] + ")"
			}
		}
		for _, p := range c.params {
			pn := paramName(p.member.field)
			switch {
			case p.member.pointer && p.required:
				params = append(params, pn+" "+p.member.goType)
				fieldOf[p.member.name] = "new(" + pn + ")"
			case p.member.pointer:
				params = append(params, pn+" *"+p.member.goType)
				fieldOf[p.member.name] = pn
			default:
				params = append(params, pn+" "+p.member.goType)
				fieldOf[p.member.name] = pn
			}
		}
		for _, name := range d.order {
			if v, ok := fieldOf[name]; ok {
				fields = append(fields, d.members[name].field+": "+v)
			}
		}
		fmt.Fprintf(&cs, "%s\nfunc %s(%s) ControlAudit {\n\treturn ControlAudit{%s}\n}\n\n",
			c.comment(), c.name, strings.Join(params, ", "), strings.Join(fields, ", "))
		for _, call := range c.calls() {
			var args []string
			for _, p := range c.params {
				v := sampleValue(p, call[p.member.name])
				if !p.required {
					helper := "optional"
					if p.member.pointer {
						helper = "optionalPtr"
					}
					v = helper + "[" + p.member.goType + "](opt, " + v + ")"
				}
				args = append(args, v)
			}
			tags := slices.Sorted(func(yield func(string) bool) {
				for k := range call {
					if !yield(k) {
						return
					}
				}
			})
			var tagLits []string
			for _, k := range tags {
				tagLits = append(tagLits, fmt.Sprintf("%q: %q", k, call[k]))
			}
			fmt.Fprintf(&ts, "\t{combo: %q, tags: map[string]string{%s}, build: func(opt bool) ControlAudit {\n\t\treturn %s(%s)\n\t}},\n",
				label, strings.Join(tagLits, ", "), c.name, strings.Join(args, ", "))
		}
	}
	ts.WriteString("}\n")
	if constructors, err = format.Source(cs.Bytes()); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", auditConstructorsFile, err)
	}
	if table, err = format.Source(ts.Bytes()); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", auditTableFile, err)
	}
	return constructors, table, nil
}

// TestAuditConstructorsGenerated (row U50): the committed constructors and
// their table are exactly what the generator makes of the committed document.
func TestAuditConstructorsGenerated(t *testing.T) {
	raw, ok := catalogDocs(t)["events/"+EventControlAudit]
	if !ok {
		t.Fatalf("FAIL no committed %s document", EventControlAudit)
	}
	cons, table, err := generateAudit(raw)
	if err != nil {
		t.Fatalf("FAIL generate: %v", err)
	}
	for _, f := range []struct {
		name string
		want []byte
	}{{auditConstructorsFile, cons}, {auditTableFile, table}} {
		if *updateAudit {
			if err := os.WriteFile(f.name, f.want, 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("rewrote %s; review its diff", f.name)
			continue
		}
		got, err := os.ReadFile(f.name)
		if err != nil {
			t.Errorf("FAIL %s: %v", f.name, err)
			continue
		}
		gl, wl := strings.Split(string(lf(got)), "\n"), strings.Split(string(f.want), "\n")
		for i := range max(len(gl), len(wl)) {
			var g, w string
			if i < len(gl) {
				g = gl[i]
			}
			if i < len(wl) {
				w = wl[i]
			}
			if g != w {
				t.Errorf("FAIL %s line %d differs from the regenerated file:\n got  %q\n want %q\n(regenerate: see audit_gen_test.go)", f.name, i+1, g, w)
				break
			}
		}
	}
}

// lf normalizes line endings, so a checkout with CRLF compares equal.
func lf(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }
