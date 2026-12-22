package schema

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
)

// Vector is one generated instance and the verdict it is built to have.
type Vector struct {
	Name     string
	Instance map[string]any
	Valid    bool
}

// Vectors builds one minimal valid instance per live variant combination,
// and plants from each: a required member removed, a forbidden member added,
// a bound broken, a pattern broken by one, a tag value outside its variant,
// and an undeclared member (row S23, TestCatalogUnionVectors). An optional
// tag removed is a tag value (absent), judged by the model (row S27).
func Vectors(d *Doc) []Vector {
	var out []Vector
	for _, combo := range d.combos() {
		inst, ok := d.minimal(combo)
		if !ok {
			continue
		}
		label := comboLabel(combo)
		out = append(out, Vector{Name: label + "/valid", Instance: inst, Valid: true})
		out = append(out, d.plants(label, combo, inst)...)
	}
	return out
}

// CheckVector compares jsonschema-go's verdict with the reference model's
// and with the vector's own; it returns "" when all three agree.
func CheckVector(d *Doc, v Vector) string {
	b, err := json.Marshal(v.Instance)
	if err != nil {
		return err.Error()
	}
	var inst any
	if err := json.Unmarshal(b, &inst); err != nil {
		return err.Error()
	}
	jsErr := d.full.Validate(inst)
	model := d.diagnose(inst, true)
	switch {
	case (jsErr == nil) != (model == nil):
		return fmt.Sprintf("jsonschema-go says %v, the model says %v, for %s", jsErr, model, b)
	case v.Valid && jsErr != nil:
		return fmt.Sprintf("built valid, refused: %v (%s)", jsErr, b)
	case !v.Valid && jsErr == nil && !strings.Contains(v.Name, "tag-outside"):
		return fmt.Sprintf("built as a plant, accepted (%s)", b)
	}
	return ""
}

func comboLabel(c []*variant) string {
	var parts []string
	for _, v := range c {
		parts = append(parts, v.title)
	}
	if len(parts) == 0 {
		return "root"
	}
	return strings.Join(parts, "+")
}

func (d *Doc) combos() [][]*variant {
	out := [][]*variant{{}}
	for _, f := range d.facets {
		var next [][]*variant
		for _, c := range out {
			for _, v := range f.variants {
				ok := true
				for _, u := range c {
					if !d.join(u, v) {
						ok = false
					}
				}
				if ok {
					next = append(next, append(slices.Clone(c), v))
				}
			}
		}
		out = next
	}
	return out
}

// need is what a combination asks of one member.
func (d *Doc) need(combo []*variant, m string) (required, forbidden bool, a allows) {
	mb := d.members[m]
	a = allows{present: true, lo: math.Inf(-1), hi: math.Inf(1), values: slices.Clone(mb.enum)}
	if mb.min != nil {
		a.lo = *mb.min
	}
	if mb.max != nil {
		a.hi = *mb.max
	}
	required = d.required[m]
	for _, v := range combo {
		x := d.allowsOf(v, m)
		required = required || !x.absent
		forbidden = forbidden || !x.present
		a.lo, a.hi = math.Max(a.lo, x.lo), math.Min(a.hi, x.hi)
		if x.values != nil && a.values != nil {
			var keep []string
			for _, s := range a.values {
				if slices.Contains(x.values, s) {
					keep = append(keep, s)
				}
			}
			a.values = keep
		}
	}
	return required, forbidden, a
}

func (d *Doc) minimal(combo []*variant) (map[string]any, bool) {
	inst := map[string]any{}
	for _, m := range d.names {
		req, forb, a := d.need(combo, m)
		if req && forb {
			return nil, false
		}
		if !req {
			continue
		}
		v, ok := pick(d.members[m], a)
		if !ok {
			return nil, false
		}
		inst[m] = v
	}
	return inst, true
}

func pick(m *member, a allows) (any, bool) {
	switch m.typ {
	case typeString:
		if m.enum != nil {
			if len(a.values) == 0 {
				return nil, false
			}
			return a.values[0], true
		}
		if m.pattern != "" {
			return minimalMatch(m.pattern), true
		}
		return strings.Repeat("a", m.minLen), true
	case typeInteger, typeNumber:
		if a.lo > a.hi {
			return nil, false
		}
		v := 0.0
		if v < a.lo {
			v = math.Ceil(a.lo)
		}
		if v > a.hi {
			v = math.Floor(a.hi)
		}
		return v, true
	case typeBoolean:
		return false, true
	case typeArray:
		var items []any
		for i := range m.minItems {
			it, ok := pick(m.items, allows{present: true, lo: math.Inf(-1), hi: math.Inf(1), values: m.items.enum})
			if !ok {
				return nil, false
			}
			if s, isStr := it.(string); isStr && m.uniqueItems {
				it = s + strings.Repeat("a", i)
			}
			items = append(items, it)
		}
		if items == nil {
			items = []any{}
		}
		return items, true
	}
	return nil, false
}

func clone(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (d *Doc) plants(label string, combo []*variant, inst map[string]any) []Vector {
	var out []Vector
	add := func(kind, member string, i map[string]any, valid bool) {
		out = append(out, Vector{Name: fmt.Sprintf("%s/%s/%s", label, kind, member), Instance: i, Valid: valid})
	}
	for _, m := range d.names {
		req, forb, a := d.need(combo, m)
		mb := d.members[m]
		if req {
			i := clone(inst)
			delete(i, m)
			if d.optionalTag(m) {
				add("tag-absent", m, i, d.diagnose(roundTrip(i), true) == nil)
			} else {
				add("required-removed", m, i, false)
			}
		}
		if forb {
			if v, ok := pick(mb, allows{present: true, lo: rootLo(mb), hi: rootHi(mb), values: mb.enum}); ok {
				i := clone(inst)
				i[m] = v
				add("forbidden-added", m, i, false)
			}
		}
		if _, present := inst[m]; !present {
			continue
		}
		if (mb.typ == typeInteger || mb.typ == typeNumber) && !math.IsInf(a.hi, 1) {
			i := clone(inst)
			i[m] = math.Floor(a.hi) + 1
			add("bound-broken", m, i, false)
		}
		if s, isStr := inst[m].(string); isStr && mb.re != nil {
			if broken, ok := breakPattern(mb, s); ok {
				i := clone(inst)
				i[m] = broken
				add("pattern-broken", m, i, false)
			}
		}
		if mb.enum != nil && len(a.values) < len(mb.enum) {
			for _, x := range mb.enum {
				if slices.Contains(a.values, x) {
					continue
				}
				i := clone(inst)
				i[m] = x
				model := d.diagnose(roundTrip(i), true)
				add("tag-outside", m, i, model == nil)
				break
			}
		}
	}
	i := clone(inst)
	i["zz_undeclared"] = 1
	add("undeclared", "zz_undeclared", i, false)
	return out
}

// optionalTag reports whether m is a tag of some facet and the root does not
// require it. Its absence is one of its values (row S23), so removing it
// selects a variant rather than breaking one: the vector's verdict is the
// reference model's (row S27).
func (d *Doc) optionalTag(m string) bool {
	if d.required[m] {
		return false
	}
	return slices.ContainsFunc(d.facets, func(f *facet) bool { return slices.Contains(f.tags, m) })
}

// roundTrip is m as JSON decodes it (numbers as float64); m itself if it
// does not encode.
func roundTrip(m map[string]any) any {
	b, err := json.Marshal(m)
	if err != nil {
		return m
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return m
	}
	return v
}

func rootLo(m *member) float64 {
	if m.min != nil {
		return *m.min
	}
	return math.Inf(-1)
}

func rootHi(m *member) float64 {
	if m.max != nil {
		return *m.max
	}
	return math.Inf(1)
}

// breakPattern changes s by one character so the pattern no longer matches,
// staying within maxLength.
func breakPattern(m *member, s string) (string, bool) {
	for _, c := range []string{"!", "~", " ", "Z", "0", "a"} {
		var cand string
		if len(s) < m.maxLen || s == "" {
			cand = s + c
		} else {
			cand = s[:len(s)-1] + c
		}
		if !m.re.MatchString(cand) && len([]rune(cand)) <= m.maxLen {
			return cand, true
		}
	}
	return "", false
}

// CheckAdditive reports whether next changes prev only additively (row S24,
// owner ruling Q32): a new tag value with its variants, a new member at the
// root true in every variant of its owning facet, or a variant widened.
func CheckAdditive(prev, next *Doc) error {
	if e := checkMembersKept(prev, next); e != nil {
		return e
	}
	if e := checkNewMembers(prev, next); e != nil {
		return e
	}
	for _, of := range prev.facets {
		if e := checkFacetAdditive(prev, next, of); e != nil {
			return e
		}
	}
	for _, v := range Vectors(prev) {
		if !v.Valid {
			continue
		}
		if err := next.full.Validate(roundTrip(v.Instance)); err != nil {
			return refuse("", "the previous document's vector %s is invalid under the new one: %v", v.Name, err)
		}
	}
	return nil
}

// checkMembersKept refuses a member of prev removed, narrowed or made
// required in next.
func checkMembersKept(prev, next *Doc) *Error {
	for _, name := range prev.names {
		om, nm := prev.members[name], next.members[name]
		ptr := "/properties/" + esc(name)
		if nm == nil {
			return refuse(ptr, "member %q removed", name)
		}
		if why := narrowed(om, nm); why != "" {
			return refuse(ptr, "member %q: %s", name, why)
		}
		if next.required[name] && !prev.required[name] {
			return refuse("/required", "member %q made required", name)
		}
	}
	return nil
}

// checkNewMembers refuses a new member that is required, or not true in
// every variant of its owning facet.
func checkNewMembers(prev, next *Doc) *Error {
	for _, name := range next.names {
		if prev.members[name] != nil {
			continue
		}
		if next.required[name] {
			return refuse("/required", "new member %q is required", name)
		}
		for _, f := range next.facets {
			if !slices.Contains(f.owned, name) {
				continue
			}
			for _, v := range f.variants {
				if c, ok := v.props[name]; !ok || c.kind != cAny || v.required[name] {
					return refuse(v.ptr, "new member %q is not true in variant %q", name, v.title)
				}
			}
		}
	}
	return nil
}

// checkFacetAdditive refuses facet of of prev removed in next, a variant of
// it removed or narrowed, or a new variant that carries no new tag value.
func checkFacetAdditive(prev, next *Doc, of *facet) *Error {
	nf := findFacet(next, of.title)
	if nf == nil {
		return refuse("/allOf", "facet %q removed", of.title)
	}
	for _, ov := range of.variants {
		nv := findVariant(nf, ov.title)
		if nv == nil {
			return refuse(nf.ptr, "variant %q removed", ov.title)
		}
		if e := checkVariantWidened(prev, next, ov, nv); e != nil {
			return e
		}
	}
	for _, nv := range nf.variants {
		if findVariant(of, nv.title) != nil {
			continue
		}
		if !freshTagValue(prev, next, nf, nv) {
			return refuse(nv.ptr, "new variant %q carries no new tag value", nv.title)
		}
	}
	return nil
}

// findFacet is the last facet of d titled title, or nil.
func findFacet(d *Doc, title string) *facet {
	var out *facet
	for _, f := range d.facets {
		if f.title == title {
			out = f
		}
	}
	return out
}

// findVariant is the last variant of f titled title, or nil.
func findVariant(f *facet, title string) *variant {
	var out *variant
	for _, v := range f.variants {
		if v.title == title {
			out = v
		}
	}
	return out
}

// checkVariantWidened refuses a member that nv admits less of than ov.
func checkVariantWidened(prev, next *Doc, ov, nv *variant) *Error {
	for _, m := range prev.names {
		oa, na := prev.allowsOf(ov, m), next.allowsOf(nv, m)
		if (oa.absent && !na.absent) || (oa.present && !na.present) || na.lo > oa.lo || na.hi < oa.hi {
			return refuse(nv.ptr, "member %q narrowed in variant %q", m, ov.title)
		}
		for _, x := range oa.values {
			if na.values != nil && !slices.Contains(na.values, x) {
				return refuse(nv.ptr, "value %q of %q no longer admitted in variant %q", x, m, ov.title)
			}
		}
	}
	return nil
}

// freshTagValue reports whether the new variant nv of nf admits a tag value
// that prev does not declare.
func freshTagValue(prev, next *Doc, nf *facet, nv *variant) bool {
	for _, t := range nf.tags {
		for _, x := range next.allowsOf(nv, t).values {
			if pm := prev.members[t]; pm == nil || !slices.Contains(pm.enum, x) {
				return true
			}
		}
	}
	return false
}

func narrowed(o, n *member) string {
	switch {
	case o.typ != n.typ:
		return "retyped"
	case o.hasMaxLen && (!n.hasMaxLen && n.enum != nil || n.hasMaxLen && n.maxLen < o.maxLen):
		return "maxLength lowered"
	case n.minLen > o.minLen:
		return "minLength raised"
	case n.pattern != "" && n.pattern != o.pattern:
		return "pattern changed"
	case o.enum == nil && n.enum != nil:
		return "enum added"
	case o.format != n.format && n.format != "":
		return "format added"
	case n.min != nil && (o.min == nil || *n.min > *o.min), n.max != nil && (o.max == nil || *n.max < *o.max):
		return "bound narrowed"
	case o.typ == typeArray && (n.maxItems < o.maxItems || n.minItems > o.minItems || n.uniqueItems && !o.uniqueItems):
		return "items narrowed"
	case o.typ == typeArray:
		return narrowed(o.items, n.items)
	}
	for _, x := range o.enum {
		if !slices.Contains(n.enum, x) {
			return fmt.Sprintf("enum value %q removed", x)
		}
	}
	return ""
}
