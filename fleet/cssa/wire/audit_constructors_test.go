package wire

import (
	jsonv2 "encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/schema"
)

// auditConstructorCase is one generated call of one constructor.
type auditConstructorCase struct {
	combo string
	tags  map[string]string
	build func(opt bool) ControlAudit
}

const (
	sampleAuditID      = "0123456789abcdef0123456789abcdef"
	samplePriorAuditID = "fedcba9876543210fedcba9876543210"
	sampleSessionID    = "00112233445566778899aabbccddeeff"
)

// optional is v when on, and T's zero value (an absent member: a nil slice)
// otherwise.
func optional[T any](on bool, v T) T {
	if on {
		return v
	}
	var zero T
	return zero
}

// optionalPtr points at v when on, and is nil (an absent member) otherwise.
func optionalPtr[T any](on bool, v T) *T {
	if on {
		return &v
	}
	return nil
}

// TestControlAuditOptionalMembers pins ControlAudit's pointer form (0047 row
// U50's and 0046 row S8's amendments of 2026-12-27, the owner's ruling
// "Pointer members + omitzero"). Every member the document's root leaves
// optional is a pointer (a slice for an array) tagged omitzero, never
// omitempty, and every required member is a plain value with no option. An
// event with only its required members set encodes exactly those, so no
// absent member is ever encoded, as 0 or otherwise. Each optional member set
// to its type's zero value (a pointer to 0 or "", an empty slice) is encoded,
// at that value: presence is the pointer's, never the value's. Every failure
// is one FAIL line naming its member; the run goes on.
func TestControlAuditOptionalMembers(t *testing.T) {
	raw, ok := catalogDocs(t)["events/"+EventControlAudit]
	if !ok {
		t.Fatalf("FAIL no committed %s document", EventControlAudit)
	}
	var doc struct {
		Required []string `json:"required"`
	}
	if err := jsonv2.Unmarshal(raw, &doc, jsonv2.RejectUnknownMembers(false)); err != nil {
		t.Fatalf("FAIL %v", err)
	}
	typ := reflect.TypeFor[ControlAudit]()
	var optional []field
	for _, f := range fields(typ) {
		_, opts, _ := strings.Cut(f.sf.Tag.Get("json"), ",")
		kind := f.sf.Type.Kind()
		if slices.Contains(doc.Required, f.name) {
			if kind == reflect.Pointer || opts != "" {
				t.Errorf("FAIL %s (%s): required by the document, yet a %s tagged %q", f.name, f.sf.Name, f.sf.Type, opts)
			}
			continue
		}
		optional = append(optional, f)
		list := strings.Split(opts, ",")
		switch {
		case kind != reflect.Pointer && kind != reflect.Slice:
			t.Errorf("FAIL %s (%s): optional in the document, yet a %s, whose zero value is encoded", f.name, f.sf.Name, f.sf.Type)
		case !slices.Contains(list, "omitzero") || slices.Contains(list, "omitempty"):
			t.Errorf("FAIL %s (%s): optional, tagged %q, want omitzero and not omitempty", f.name, f.sf.Name, opts)
		}
	}
	if len(optional)+len(doc.Required) != typ.NumField() {
		t.Errorf("FAIL ControlAudit has %d fields, the document %d required and %d optional members", typ.NumField(), len(doc.Required), len(optional))
	}

	base := ControlAudit{AuditID: sampleAuditID, Cause: "dial", Surface: "tool", Target: "sample target"}
	encode := func(ev ControlAudit) map[string]any {
		b, err := jsonv2.Marshal(ev)
		if err != nil {
			t.Fatalf("FAIL marshal: %v", err)
		}
		var inst map[string]any
		if err := jsonv2.Unmarshal(b, &inst); err != nil {
			t.Fatalf("FAIL unmarshal %s: %v", b, err)
		}
		return inst
	}
	if got, want := slices.Sorted(maps.Keys(encode(base))), slices.Sorted(slices.Values(doc.Required)); !slices.Equal(got, want) {
		t.Errorf("FAIL an event with only its required members set encodes %v, want %v", got, want)
	}
	for _, f := range optional {
		ev := base
		v := reflect.ValueOf(&ev).Elem().FieldByIndex(f.sf.Index)
		switch v.Kind() {
		case reflect.Pointer:
			v.Set(reflect.New(f.sf.Type.Elem()))
		case reflect.Slice:
			v.Set(reflect.MakeSlice(f.sf.Type, 0, 0))
		default:
			continue // reported above
		}
		inst := encode(ev)
		got, present := inst[f.name]
		zero := map[reflect.Kind]any{reflect.String: "", reflect.Int: float64(0), reflect.Uint32: float64(0)}[f.sf.Type.Elem().Kind()]
		switch {
		case !present:
			t.Errorf("FAIL %s set to its zero value is not encoded", f.name)
		case v.Kind() == reflect.Slice && !reflect.DeepEqual(got, []any{}):
			t.Errorf("FAIL %s set to an empty slice encodes %v, want []", f.name, got)
		case v.Kind() == reflect.Pointer && got != zero:
			t.Errorf("FAIL %s set to a pointer at its zero value encodes %v, want %v", f.name, got, zero)
		}
		if len(inst) != len(doc.Required)+1 {
			t.Errorf("FAIL %s set encodes %d members, want %d", f.name, len(inst), len(doc.Required)+1)
		}
	}
	t.Logf("%d required members, %d optional members", len(doc.Required), len(optional))
}

// satisfies reports whether inst meets one variant: its required members
// present, its forbidden ones absent, and every present member inside the
// variant's values and range.
func satisfies(v auditVariant, inst map[string]any) bool {
	for _, m := range v.required {
		if _, ok := inst[m]; !ok {
			return false
		}
	}
	for m, r := range v.rules {
		x, ok := inst[m]
		if !ok {
			continue
		}
		if r.forbidden {
			return false
		}
		if r.values != nil {
			s, isStr := x.(string)
			if !isStr || !slices.Contains(r.values, s) {
				return false
			}
		}
		if f, isNum := x.(float64); isNum && (f < r.lo || f > r.hi) {
			return false
		}
	}
	return true
}

// selected is the combination inst meets: exactly one variant per facet, or
// an error naming the facet that has none or several.
func (d *auditDocument) selected(inst map[string]any) (string, error) {
	var titles []string
	for i, f := range d.facets {
		var hit []string
		for _, v := range f {
			if satisfies(v, inst) {
				hit = append(hit, v.title)
			}
		}
		if len(hit) != 1 {
			return "", fmt.Errorf("facet %d: variants %v", i, hit)
		}
		titles = append(titles, hit[0])
	}
	return strings.Join(titles, "+"), nil
}

// candidates is every value tried for a member a constructor did not set:
// each enum or items value, a pattern-shaped string, and each bound any rule
// of the document gives the member.
func (d *auditDocument) candidates(name string) []any {
	m := d.members[name]
	switch {
	case m.goType == "[]string":
		out := []any{}
		for _, it := range m.items {
			out = append(out, []any{it})
		}
		return append(out, toAny(m.items))
	case m.enum != nil:
		out := []any{}
		for _, e := range m.enum {
			out = append(out, e)
		}
		return out
	case m.goType == "string" && m.pattern != "":
		return []any{sampleAuditID}
	case m.goType == "string":
		return []any{"x"}
	}
	bounds := map[float64]bool{m.lo: true, m.hi: true}
	for _, f := range d.facets {
		for _, v := range f {
			if r, ok := v.rules[name]; ok {
				for _, b := range []float64{r.lo, r.hi} {
					if !math.IsInf(b, 0) {
						bounds[b] = true
					}
				}
			}
		}
	}
	var out []any
	for _, b := range slices.Sorted(maps.Keys(bounds)) {
		if !math.IsInf(b, 0) {
			out = append(out, b)
		}
	}
	return out
}

func toAny(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// TestAuditConstructors is row U50 (0047, 2026-12-27): every generated call
// of every constructor, with its optional members set and with them nil,
// builds an event jsonschema-go accepts and that meets exactly the variant
// combination the constructor is named for, with the tag values the call
// passed. With its optional members nil, no member it sets can be removed
// keeping that combination valid (the constructor sets no optional member it
// was not given); with them set, no member it left absent can be added, at
// any value the document names, keeping that combination valid (every member
// the combination admits has a parameter). The constructors' combinations
// are exactly the live ones schema.Vectors builds, and every valid vector it
// generates (45: one per live combination, and the tag-outside vectors the
// model judges valid) meets a combination that has a constructor. Every
// failure is one FAIL line naming its case; the run goes on.
func TestAuditConstructors(t *testing.T) {
	raw, ok := catalogDocs(t)["events/"+EventControlAudit]
	if !ok {
		t.Fatalf("FAIL no committed %s document", EventControlAudit)
	}
	d, err := readAuditDocument(raw)
	if err != nil {
		t.Fatalf("FAIL %v", err)
	}
	sd, err := schema.Parse(raw, schema.Options{})
	if err != nil {
		t.Fatalf("FAIL schema.Parse: %v", err)
	}
	ck := auditChecker{t: t, d: d, sd: sd}

	built := map[string]bool{}
	for i, c := range auditConstructorCases {
		built[c.combo] = true
		for _, opt := range []bool{false, true} {
			ck.checkCall(fmt.Sprintf("case %d %s %v optional=%v", i, c.combo, c.tags, opt), c, opt)
		}
	}

	live, err := auditLiveCombinations(raw)
	if err != nil {
		t.Fatalf("FAIL %v", err)
	}
	if got, want := slices.Sorted(maps.Keys(built)), slices.Sorted(slices.Values(live)); !slices.Equal(got, want) {
		t.Errorf("FAIL the constructors' combinations (%d) are not the live ones (%d):\n got  %v\n want %v", len(got), len(want), got, want)
	}
	valid := 0
	for _, v := range schema.Vectors(sd) {
		if !v.Valid {
			continue
		}
		valid++
		inst, _ := ck.decode(v.Instance)
		combo, err := d.selected(inst)
		if err != nil || !built[combo] {
			t.Errorf("FAIL valid vector %s meets %q (%v), which has no constructor", v.Name, combo, err)
		}
	}
	t.Logf("%d constructors, %d calls, %d live combinations, %d valid vectors", len(built), len(auditConstructorCases), len(live), valid)
	if len(live) == 0 || valid < len(live) {
		t.Errorf("FAIL %d live combinations and %d valid vectors", len(live), valid)
	}
}

// auditChecker holds what TestAuditConstructors checks each call against:
// the document's members and facets, and its jsonschema-go validator.
type auditChecker struct {
	t  *testing.T
	d  *auditDocument
	sd *schema.Doc
}

// decode is ev's encoding and the instance it decodes to.
func (ck auditChecker) decode(ev any) (map[string]any, []byte) {
	b, err := jsonv2.Marshal(ev)
	if err != nil {
		ck.t.Fatal(err)
	}
	var inst map[string]any
	if err := jsonv2.Unmarshal(b, &inst); err != nil {
		ck.t.Fatal(err)
	}
	return inst, b
}

// keeps reports whether inst is valid and still meets combo.
func (ck auditChecker) keeps(inst map[string]any, combo string) bool {
	b, err := jsonv2.Marshal(inst)
	if err != nil {
		ck.t.Fatal(err)
	}
	if ck.sd.Validate(b) != nil {
		return false
	}
	got, err := ck.d.selected(inst)
	return err == nil && got == combo
}

// checkCall checks one call: valid, its combination and tag values, then
// minimal (optional members nil) or complete (optional members set).
func (ck auditChecker) checkCall(name string, c auditConstructorCase, opt bool) {
	t := ck.t
	inst, b := ck.decode(c.build(opt))
	if err := ck.sd.Validate(b); err != nil {
		t.Errorf("FAIL %s: refused: %v (%s)", name, err, b)
		return
	}
	got, err := ck.d.selected(inst)
	if err != nil || got != c.combo {
		t.Errorf("FAIL %s: meets %q (%v), want %q (%s)", name, got, err, c.combo, b)
		return
	}
	for k, v := range c.tags {
		if inst[k] != v {
			t.Errorf("FAIL %s: %s is %v, the call passed %q", name, k, inst[k], v)
		}
	}
	if !opt {
		ck.checkMinimal(name, c.combo, inst)
		return
	}
	ck.checkComplete(name, c.combo, inst)
}

// checkMinimal: with optional members nil, no member set can be removed
// keeping the combination valid.
func (ck auditChecker) checkMinimal(name, combo string, inst map[string]any) {
	for m := range inst {
		less := maps.Clone(inst)
		delete(less, m)
		if ck.keeps(less, combo) {
			ck.t.Errorf("FAIL %s: %s set with optional members nil, yet the combination holds without it", name, m)
		}
	}
}

// checkComplete: with optional members set, no absent member can be added,
// at any value the document names, keeping the combination valid.
func (ck auditChecker) checkComplete(name, combo string, inst map[string]any) {
	for _, m := range ck.d.order {
		if _, present := inst[m]; present {
			continue
		}
		for _, v := range ck.d.candidates(m) {
			more := maps.Clone(inst)
			more[m] = v
			if ck.keeps(more, combo) {
				ck.t.Errorf("FAIL %s: the combination admits %s (%v), and the constructor has no parameter for it", name, m, v)
				break
			}
		}
	}
}
