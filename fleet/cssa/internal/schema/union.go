package schema

import (
	"fmt"
	"math"
	"slices"
	"sort"
)

// absent stands for a member's absence in a value set.
const absent = "\x00absent"

// mentions reports whether the variant names m in required or properties.
func (v *variant) mentions(m string) bool {
	_, p := v.props[m]
	return p || v.required[m]
}

func (d *Doc) mentioned(f *facet) []string {
	set := map[string]bool{}
	for _, v := range f.variants {
		for m := range v.props {
			set[m] = true
		}
		for m := range v.required {
			set[m] = true
		}
	}
	out := make([]string, 0, len(set))
	for m := range set {
		out = append(out, m)
	}
	sort.Strings(out)
	return out
}

// allows is what a variant admits for one member: absence, presence, and,
// for an enum member, the values; for a number, the interval.
type allows struct {
	absent, present bool
	values          []string // nil: any value of the member's type
	lo, hi          float64
}

func (d *Doc) allowsOf(v *variant, m string) allows {
	mb := d.members[m]
	a := allows{absent: !d.required[m] && !v.required[m], present: true, lo: math.Inf(-1), hi: math.Inf(1)}
	if mb.min != nil {
		a.lo = *mb.min
	}
	if mb.max != nil {
		a.hi = *mb.max
	}
	if mb.enum != nil {
		a.values = slices.Clone(mb.enum)
	}
	c, has := v.props[m]
	if !has {
		return a
	}
	switch c.kind {
	case cFalse:
		a.present = false
	case cConst, cEnum:
		a.values = slices.Clone(c.values)
	case cRange:
		if c.min != nil {
			a.lo = *c.min
		}
		if c.max != nil {
			a.hi = *c.max
		}
	}
	return a
}

// set is the value set of an enum member, absence included as a value.
func (a allows) set() []string {
	var out []string
	if a.present {
		out = append(out, a.values...)
	}
	if a.absent {
		out = append(out, absent)
	}
	return out
}

func meets(a, b allows) bool {
	if a.absent && b.absent {
		return true
	}
	if !a.present || !b.present {
		return false
	}
	if a.values != nil && b.values != nil {
		for _, x := range a.values {
			if slices.Contains(b.values, x) {
				return true
			}
		}
		return false
	}
	return a.lo <= b.hi && b.lo <= a.hi
}

// checkUnion applies row S23's union rules over the facets.
func (d *Doc) checkUnion() *Error {
	for _, f := range d.facets {
		if e := d.classify(f); e != nil {
			return e
		}
	}
	owner := map[string]string{}
	for _, f := range d.facets {
		for _, m := range f.owned {
			if prev, ok := owner[m]; ok {
				return refuse(f.ptr, "member %q is owned by facets %q and %q", m, prev, f.title)
			}
			owner[m] = f.title
		}
	}
	for _, f := range d.facets {
		if e := d.checkFacet(f); e != nil {
			return e
		}
	}
	for _, f := range d.facets {
		for _, v := range f.variants {
			if e := d.checkJoins(f, v); e != nil {
				return e
			}
		}
	}
	return nil
}

// isTag reports whether member m is a tag of facet f: an enum member that
// some variant narrows with const or enum.
func (d *Doc) isTag(f *facet, m string) bool {
	if d.members[m].enum == nil {
		return false
	}
	for _, v := range f.variants {
		if c, ok := v.props[m]; ok && (c.kind == cConst || c.kind == cEnum) {
			return true
		}
	}
	return false
}

// classify splits the members f mentions into its tags and the members it
// owns, and applies the tag cap.
func (d *Doc) classify(f *facet) *Error {
	for _, m := range d.mentioned(f) {
		if d.isTag(f, m) {
			f.tags = append(f.tags, m)
		} else {
			f.owned = append(f.owned, m)
		}
	}
	if len(f.tags) > MaxTags {
		return refuse(f.ptr, "facet %q has %d tags, more than %d", f.title, len(f.tags), MaxTags)
	}
	return nil
}

// checkFacet applies the rules within one facet: every variant mentions each
// owned member, no two variants can match one payload, and every tag value
// (and absence, for an optional tag) is admitted by some variant.
func (d *Doc) checkFacet(f *facet) *Error {
	for _, v := range f.variants {
		for _, m := range f.owned {
			if !v.mentions(m) {
				return refuse(v.ptr, "owned member %q is not required, true or false in variant %q", m, v.title)
			}
		}
	}
	for i, a := range f.variants {
		for _, b := range f.variants[i+1:] {
			if !d.disjoint(f, a, b) {
				return refuse(b.ptr, "variants %q and %q of facet %q can match one payload", a.title, b.title, f.title)
			}
		}
	}
	for _, t := range f.tags {
		if e := d.checkTagCovered(f, t); e != nil {
			return e
		}
	}
	return nil
}

// checkTagCovered refuses a value of tag t, or its absence, that no variant
// of f admits.
func (d *Doc) checkTagCovered(f *facet, t string) *Error {
	domain := slices.Clone(d.members[t].enum)
	if !d.required[t] {
		domain = append(domain, absent)
	}
	for _, x := range domain {
		hit := slices.ContainsFunc(f.variants, func(v *variant) bool { return slices.Contains(d.allowsOf(v, t).set(), x) })
		if !hit {
			what := fmt.Sprintf("value %q", x)
			if x == absent {
				what = "absence"
			}
			return refuse(f.ptr, "%s of tag %q is admitted by no variant of facet %q", what, t, f.title)
		}
	}
	return nil
}

// checkJoins refuses a variant v of f that joins no variant of some other
// facet: a dead variant.
func (d *Doc) checkJoins(f *facet, v *variant) *Error {
	for _, g := range d.facets {
		if g == f {
			continue
		}
		if !slices.ContainsFunc(g.variants, func(w *variant) bool { return d.join(v, w) }) {
			return refuse(v.ptr, "variant %q of facet %q joins no variant of facet %q", v.title, f.title, g.title)
		}
	}
	return nil
}

func (d *Doc) disjoint(f *facet, a, b *variant) bool {
	for _, t := range f.tags {
		sa, sb := d.allowsOf(a, t).set(), d.allowsOf(b, t).set()
		meet := false
		for _, x := range sa {
			if slices.Contains(sb, x) {
				meet = true
			}
		}
		if !meet {
			return true
		}
	}
	return false
}

// join reports whether two variants of different facets can hold at once:
// every member both mention admits a common value or absence.
func (d *Doc) join(v, w *variant) bool {
	for _, m := range d.names {
		if v.mentions(m) && w.mentions(m) && !meets(d.allowsOf(v, m), d.allowsOf(w, m)) {
			return false
		}
	}
	return true
}

// selectVariant returns the variant of f whose tag value sets hold the
// payload's tag values: unique when the document is valid (row S23).
func (d *Doc) selectVariant(f *facet, inst map[string]any) *variant {
	for _, v := range f.variants {
		ok := true
		for _, t := range f.tags {
			x := absent
			if s, has := inst[t].(string); has {
				x = s
			} else if _, has := inst[t]; has {
				ok = false
				break
			}
			if !slices.Contains(d.allowsOf(v, t).set(), x) {
				ok = false
				break
			}
		}
		if ok {
			return v
		}
	}
	return nil
}

// diagnose is the reference model: it names the facet, variant and member a
// payload breaks, or returns nil when the model finds it valid.
func (d *Doc) diagnose(v any, patterns bool) *ValidationError {
	inst, ok := v.(map[string]any)
	if !ok {
		return &ValidationError{Msg: "the payload is not an object"}
	}
	keys := make([]string, 0, len(inst))
	for k := range inst {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if d.members[k] == nil {
			return &ValidationError{Member: k, Msg: "not declared by the document"}
		}
	}
	for _, name := range d.names {
		x, has := inst[name]
		if !has {
			if d.required[name] {
				return &ValidationError{Member: name, Msg: "required"}
			}
			continue
		}
		if why := checkValue(d.members[name], x, patterns); why != "" {
			return &ValidationError{Member: name, Msg: why}
		}
	}
	for _, f := range d.facets {
		vr := d.selectVariant(f, inst)
		if vr == nil {
			return &ValidationError{Facet: f.title, Msg: "the payload's tags select no variant"}
		}
		for _, name := range d.names {
			a := d.allowsOf(vr, name)
			x, has := inst[name]
			switch {
			case !has && !a.absent:
				return &ValidationError{Facet: f.title, Variant: vr.title, Member: name, Msg: "required"}
			case has && !a.present:
				return &ValidationError{Facet: f.title, Variant: vr.title, Member: name, Msg: "must be absent"}
			case has && a.values != nil:
				if s, isStr := x.(string); !isStr || !slices.Contains(a.values, s) {
					return &ValidationError{Facet: f.title, Variant: vr.title, Member: name, Msg: fmt.Sprintf("value %q not admitted", s)}
				}
			case has:
				if n, isNum := x.(float64); isNum && (n < a.lo || n > a.hi) {
					return &ValidationError{Facet: f.title, Variant: vr.title, Member: name, Msg: fmt.Sprintf("%v outside [%v, %v]", n, a.lo, a.hi)}
				}
			}
		}
	}
	return nil
}

func checkValue(m *member, x any, patterns bool) string {
	switch m.typ {
	case typeString:
		s, ok := x.(string)
		if !ok {
			return "must be a string"
		}
		if m.enum != nil && !slices.Contains(m.enum, s) {
			return fmt.Sprintf("value %q not in the enum", s)
		}
		n := len([]rune(s))
		if m.hasMaxLen && n > m.maxLen {
			return fmt.Sprintf("longer than %d", m.maxLen)
		}
		if n < m.minLen {
			return "empty"
		}
		if patterns && m.re != nil && !m.re.MatchString(s) {
			return "does not match its pattern"
		}
	case typeInteger, typeNumber:
		f, ok := x.(float64)
		if !ok || (m.typ == typeInteger && f != math.Trunc(f)) {
			return "must be an " + m.typ
		}
		if (m.min != nil && f < *m.min) || (m.max != nil && f > *m.max) {
			return "outside its bounds"
		}
	case typeBoolean:
		if _, ok := x.(bool); !ok {
			return "must be a boolean"
		}
	case typeArray:
		list, ok := x.([]any)
		if !ok {
			return "must be an array"
		}
		if len(list) > m.maxItems || len(list) < m.minItems {
			return "item count outside its bounds"
		}
		for i, it := range list {
			if why := checkValue(m.items, it, patterns); why != "" {
				return fmt.Sprintf("item %d: %s", i, why)
			}
			if m.uniqueItems {
				for _, prev := range list[:i] {
					if fmt.Sprint(prev) == fmt.Sprint(it) {
						return "items not unique"
					}
				}
			}
		}
	}
	return ""
}
