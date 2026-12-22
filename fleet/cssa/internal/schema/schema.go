// Package schema parses and checks CSSA catalog schema documents (0046 MADR
// section 3, "Catalog schema dialect"; rows S13, S17, S22, S23, S24) and
// validates payloads against them with github.com/google/jsonschema-go, the
// one fleet/cssa package allowed to import it (row X3, owner ruling Q31). It
// holds no cssa type (row X5), so no exported fleet API names a jsonschema-go
// type.
//
// A document is a JSON Schema 2020-12 document in a closed subset: every
// keyword not listed is refused, at any depth, with the JSON pointer of the
// offence. Parse checks the subset, the union rules over facets, and the
// construction bound; Validate checks a payload against the whole document
// (the producer, before redaction, row S22) and ValidatePatternFree against
// the document with every pattern removed (collector ingress, row S22).
package schema

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"regexp"
	"regexp/syntax"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

// JSON Schema types and keywords the dialect names more than once.
const (
	typeString    = "string"
	typeInteger   = "integer"
	typeNumber    = "number"
	typeBoolean   = "boolean"
	typeArray     = "array"
	kwPattern     = "pattern"
	kwDescription = "description"
	kwMaximum     = "maximum"
	kwMinimum     = "minimum"
	kwTitle       = "title"
)

// Dialect is the only accepted $schema.
const Dialect = "https://json-schema.org/draft/2020-12/schema"

// TimestampPattern is A.1's timestamp pattern, required beside format
// date-time.
const TimestampPattern = `^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}([.][0-9]{1,9})?Z$`

// Limits of the dialect (section 3).
const (
	MaxProperties   = 32
	MaxFacets       = 4
	MaxTags         = 5
	MaxEnum         = 64
	MaxEnumValue    = 64
	MaxStringLength = 1024
	MaxText         = 1024
	MaxID           = 256
	MaxItems        = 64
	MaxPattern      = 256
	MaxRepeat       = 1000
	IJSONMax        = 9007199254740991
)

// CodeInvalid is A.5's invalid_record, the code every refusal carries.
const CodeInvalid = 3005

// Error is a refused document: Code 3005 and the JSON pointer of the offence.
type Error struct {
	Code    int
	Pointer string
	Msg     string
}

func (e *Error) Error() string { return fmt.Sprintf("schema: %s: %s", e.Pointer, e.Msg) }

func refuse(ptr, format string, a ...any) *Error {
	return &Error{Code: CodeInvalid, Pointer: ptr, Msg: fmt.Sprintf(format, a...)}
}

// ValidationError is a payload that breaks its document, naming the facet,
// the variant its tags select and the member where the model finds them.
type ValidationError struct {
	Facet, Variant, Member string
	Msg                    string
}

func (e *ValidationError) Error() string {
	var b strings.Builder
	b.WriteString("schema: payload invalid")
	if e.Facet != "" {
		fmt.Fprintf(&b, ": facet %q", e.Facet)
	}
	if e.Variant != "" {
		fmt.Fprintf(&b, ", variant %q", e.Variant)
	}
	if e.Member != "" {
		fmt.Fprintf(&b, ": member %q", e.Member)
	}
	return b.String() + ": " + e.Msg
}

// Options are Parse's inputs from the engine.
type Options struct {
	// Rewrites reports whether the redaction policy would change a string
	// (row S23's redaction-safe rule). Nil means no value is rewritten.
	Rewrites func(string) bool
	// EnvelopeBytes is the encoded size of the largest record envelope the
	// A.1 and A.2 caps allow, with the payload "{}" (row S17).
	EnvelopeBytes int
	// MaxRecordBytes is the encoded record bound, 16 KiB.
	MaxRecordBytes int
}

type member struct {
	name        string
	typ         string
	enum        []string
	maxLen      int
	hasMaxLen   bool
	minLen      int
	pattern     string
	re          *regexp.Regexp
	format      string
	min, max    *float64
	items       *member
	maxItems    int
	minItems    int
	uniqueItems bool
}

// itemsEnum is an array member's items.enum, or nil.
func itemsEnum(m *member) []string {
	if m.items == nil {
		return nil
	}
	return m.items.enum
}

type ckind int

const (
	cAny ckind = iota // true, or mentioned only in required
	cFalse
	cConst
	cEnum
	cRange
)

type constraint struct {
	kind     ckind
	values   []string
	min, max *float64
}

type variant struct {
	title    string
	required map[string]bool
	props    map[string]constraint
	ptr      string
}

type facet struct {
	title    string
	variants []*variant
	tags     []string
	owned    []string
	ptr      string
}

// Doc is a parsed, checked document.
type Doc struct {
	Raw         []byte
	MaxEncoded  int
	members     map[string]*member
	names       []string
	required    map[string]bool
	facets      []*facet
	full        *jsonschema.Resolved
	patternFree *jsonschema.Resolved
}

type obj = map[string]any

func keysOf(m obj) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func esc(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}

func allowOnly(m obj, ptr string, allowed ...string) *Error {
	for _, k := range keysOf(m) {
		if !slices.Contains(allowed, k) {
			return refuse(ptr+"/"+esc(k), "keyword %q is not in the catalog dialect", k)
		}
	}
	return nil
}

func text(m obj, key, ptr string, limit int, required bool) (string, *Error) {
	v, ok := m[key]
	if !ok {
		if required {
			return "", refuse(ptr+"/"+key, "required")
		}
		return "", nil
	}
	s, isStr := v.(string)
	if !isStr || len(s) > limit {
		return "", refuse(ptr+"/"+key, "must be a string of at most %d bytes", limit)
	}
	return s, nil
}

func integer(v any, ptr string, lo, hi int) (int, *Error) {
	f, ok := v.(float64)
	if !ok || f != math.Trunc(f) || f < float64(lo) || f > float64(hi) {
		return 0, refuse(ptr, "must be an integer in [%d, %d]", lo, hi)
	}
	return int(f), nil
}

// Parse checks doc against the catalog dialect, the union rules and the
// construction bound.
func Parse(doc []byte, o Options) (*Doc, error) {
	var root obj
	if err := jsonv2.Unmarshal(doc, &root); err != nil {
		return nil, refuse("", "not a JSON object: %v", err)
	}
	d := &Doc{Raw: bytes.Clone(doc), members: map[string]*member{}, required: map[string]bool{}}
	if e := d.parseRoot(root, o); e != nil {
		return nil, e
	}
	if e := d.checkUnion(); e != nil {
		return nil, e
	}
	if e := d.bound(o); e != nil {
		return nil, e
	}
	var err error
	if d.full, err = resolve(doc); err != nil {
		return nil, refuse("", "jsonschema-go refused the document: %v", err)
	}
	stripped := stripPatterns(root)
	b, err := json.Marshal(stripped)
	if err != nil {
		return nil, refuse("", "the pattern-free document: %v", err)
	}
	if d.patternFree, err = resolve(b); err != nil {
		return nil, refuse("", "jsonschema-go refused the pattern-free document: %v", err)
	}
	return d, nil
}

func resolve(doc []byte) (*jsonschema.Resolved, error) {
	var s jsonschema.Schema
	if err := json.Unmarshal(doc, &s); err != nil {
		return nil, err
	}
	return s.Resolve(nil)
}

func stripPatterns(v any) any {
	switch t := v.(type) {
	case obj:
		out := obj{}
		for k, x := range t {
			if k == kwPattern {
				if _, ok := x.(string); ok {
					continue
				}
			}
			out[k] = stripPatterns(x)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, x := range t {
			out[i] = stripPatterns(x)
		}
		return out
	}
	return v
}

func (d *Doc) parseRoot(root obj, o Options) *Error {
	if e := allowOnly(root, "", "$schema", "$id", kwTitle, kwDescription, "type", "properties", "required", "additionalProperties", "allOf"); e != nil {
		return e
	}
	if s, ok := root["$schema"].(string); !ok || s != Dialect {
		return refuse("/$schema", "must be exactly %q", Dialect)
	}
	id, ok := root["$id"].(string)
	if u, err := url.Parse(id); !ok || len(id) > MaxID || err != nil || !u.IsAbs() {
		return refuse("/$id", "must be an absolute URI of at most %d bytes", MaxID)
	}
	for _, k := range []string{kwTitle, kwDescription} {
		if _, e := text(root, k, "", MaxText, false); e != nil {
			return e
		}
	}
	if root["type"] != "object" {
		return refuse("/type", `must be "object"`)
	}
	if v, ok := root["additionalProperties"]; !ok || v != false {
		return refuse("/additionalProperties", "must be false")
	}
	props, ok := root["properties"].(obj)
	if !ok {
		return refuse("/properties", "required, an object")
	}
	if len(props) > MaxProperties {
		return refuse("/properties", "at most %d members, got %d", MaxProperties, len(props))
	}
	for _, name := range keysOf(props) {
		ptr := "/properties/" + esc(name)
		m, e := parseMember(name, props[name], ptr, false)
		if e != nil {
			return e
		}
		// Row S23's redaction-safe rule, over a member's enum and an array
		// member's items.enum alike (record pass 14, the second CS1 review).
		for _, en := range []struct {
			at   string
			vals []string
		}{{ptr, m.enum}, {ptr + "/items", itemsEnum(m)}} {
			for i, v := range en.vals {
				if o.Rewrites != nil && o.Rewrites(v) {
					return refuse(fmt.Sprintf("%s/enum/%d", en.at, i), "the redaction policy rewrites %q", v)
				}
			}
		}
		d.members[name] = m
		d.names = append(d.names, name)
	}
	if req, ok := root["required"]; ok {
		list, ok := req.([]any)
		if !ok {
			return refuse("/required", "must be an array of member names")
		}
		for i, x := range list {
			s, ok := x.(string)
			if !ok || d.members[s] == nil || d.required[s] {
				return refuse(fmt.Sprintf("/required/%d", i), "must name a declared member once")
			}
			d.required[s] = true
		}
	}
	if all, ok := root["allOf"]; ok {
		list, ok := all.([]any)
		if !ok || len(list) > MaxFacets {
			return refuse("/allOf", "at most %d facets", MaxFacets)
		}
		titles := map[string]bool{}
		for i, x := range list {
			f, e := d.parseFacet(x, fmt.Sprintf("/allOf/%d", i))
			if e != nil {
				return e
			}
			if titles[f.title] {
				return refuse(f.ptr+"/title", "facet title %q repeated", f.title)
			}
			titles[f.title] = true
			d.facets = append(d.facets, f)
		}
	}
	return nil
}

var memberTypes = []string{typeString, typeInteger, typeNumber, typeBoolean, typeArray}

// memberKeywords are the keywords a member schema may hold, with the types
// each is allowed on (nil: every type).
var memberKeywords = []struct {
	key   string
	types []string
}{
	{"type", nil}, {kwTitle, nil}, {kwDescription, nil},
	{"enum", []string{typeString}}, {"maxLength", []string{typeString}}, {"minLength", []string{typeString}},
	{kwPattern, []string{typeString}}, {"format", []string{typeString}},
	{kwMinimum, []string{typeInteger, typeNumber}}, {kwMaximum, []string{typeInteger, typeNumber}},
	{"items", []string{typeArray}}, {"maxItems", []string{typeArray}}, {"minItems", []string{typeArray}}, {"uniqueItems", []string{typeArray}},
}

func parseMember(name string, v any, ptr string, item bool) (*member, *Error) {
	m, ok := v.(obj)
	if !ok {
		return nil, refuse(ptr, "a member schema must be an object")
	}
	allowed := make([]string, 0, len(memberKeywords))
	for _, k := range memberKeywords {
		allowed = append(allowed, k.key)
	}
	if e := allowOnly(m, ptr, allowed...); e != nil {
		return nil, e
	}
	mb := &member{name: name}
	typ, ok := m["type"].(string)
	if !ok || !slices.Contains(memberTypes, typ) || (item && typ == typeArray) {
		return nil, refuse(ptr+"/type", "must be one of string, integer, number, boolean, array (no nested object or array of arrays)")
	}
	mb.typ = typ
	for _, k := range []string{kwTitle, kwDescription} {
		if _, e := text(m, k, ptr, MaxText, false); e != nil {
			return nil, e
		}
	}
	for _, k := range memberKeywords {
		if _, has := m[k.key]; has && k.types != nil && !slices.Contains(k.types, typ) {
			return nil, refuse(ptr+"/"+k.key, "not allowed on type %s", typ)
		}
	}
	for _, step := range []func(*member, obj, string) *Error{parseEnum, parseStringKeywords, parseBounds} {
		if e := step(mb, m, ptr); e != nil {
			return nil, e
		}
	}
	if typ == typeArray {
		if e := parseArray(mb, m, ptr); e != nil {
			return nil, e
		}
	}
	return mb, nil
}

// parseEnum reads a string member's enum: 1 to MaxEnum distinct strings.
func parseEnum(mb *member, m obj, ptr string) *Error {
	raw, has := m["enum"]
	if !has {
		return nil
	}
	list, ok := raw.([]any)
	if !ok || len(list) < 1 || len(list) > MaxEnum {
		return refuse(ptr+"/enum", "1 to %d values", MaxEnum)
	}
	for i, x := range list {
		s, ok := x.(string)
		if !ok || len(s) > MaxEnumValue || slices.Contains(mb.enum, s) {
			return refuse(fmt.Sprintf("%s/enum/%d", ptr, i), "distinct strings of at most %d bytes", MaxEnumValue)
		}
		mb.enum = append(mb.enum, s)
	}
	return nil
}

// parseStringKeywords reads maxLength, minLength, pattern and format.
func parseStringKeywords(mb *member, m obj, ptr string) *Error {
	if raw, has := m["maxLength"]; has {
		n, e := integer(raw, ptr+"/maxLength", 0, MaxStringLength)
		if e != nil {
			return e
		}
		mb.maxLen, mb.hasMaxLen = n, true
	}
	if mb.typ == typeString && mb.enum == nil && !mb.hasMaxLen {
		return refuse(ptr, "a string without enum needs maxLength")
	}
	if raw, has := m["minLength"]; has {
		if f, ok := raw.(float64); !ok || f != 1 {
			return refuse(ptr+"/minLength", "only 1 is allowed")
		}
		mb.minLen = 1
	}
	if raw, has := m[kwPattern]; has {
		s, ok := raw.(string)
		if !ok || mb.enum != nil {
			return refuse(ptr+"/pattern", "a pattern is a string, on a string without enum")
		}
		re, why := checkPattern(s)
		if why != "" {
			return refuse(ptr+"/pattern", "%s", why)
		}
		if mb.hasMaxLen {
			if tree, err := syntax.Parse(s, syntax.Perl); err == nil {
				if n := shortestMatch(tree); n > mb.maxLen {
					return refuse(ptr+"/pattern", "the pattern needs at least %d characters, over maxLength %d (row S26)", n, mb.maxLen)
				}
			}
		}
		mb.pattern, mb.re = s, re
	}
	if raw, has := m["format"]; has {
		if raw != "date-time" || mb.pattern != TimestampPattern || mb.maxLen != 30 {
			return refuse(ptr+"/format", "only date-time, beside A.1's timestamp pattern and maxLength 30")
		}
		mb.format = "date-time"
	}
	return nil
}

// parseBounds reads a number's minimum and maximum, within the I-JSON bound.
func parseBounds(mb *member, m obj, ptr string) *Error {
	for _, k := range []string{kwMinimum, kwMaximum} {
		raw, has := m[k]
		if !has {
			continue
		}
		f, ok := raw.(float64)
		if !ok || math.Abs(f) > IJSONMax || (mb.typ == typeInteger && f != math.Trunc(f)) {
			return refuse(ptr+"/"+k, "within the I-JSON bound")
		}
		if k == kwMinimum {
			mb.min = &f
		} else {
			mb.max = &f
		}
	}
	if mb.min != nil && mb.max != nil && *mb.min > *mb.max {
		return refuse(ptr+"/minimum", "above maximum")
	}
	return nil
}

// parseArray reads an array's maxItems, minItems, uniqueItems and items.
func parseArray(mb *member, m obj, ptr string) *Error {
	raw, has := m["maxItems"]
	if !has {
		return refuse(ptr, "an array needs maxItems")
	}
	n, e := integer(raw, ptr+"/maxItems", 0, MaxItems)
	if e != nil {
		return e
	}
	mb.maxItems = n
	if raw, has := m["minItems"]; has {
		if mb.minItems, e = integer(raw, ptr+"/minItems", 0, n); e != nil {
			return e
		}
	}
	if raw, has := m["uniqueItems"]; has {
		b, ok := raw.(bool)
		if !ok {
			return refuse(ptr+"/uniqueItems", "must be a boolean")
		}
		mb.uniqueItems = b
	}
	it, has := m["items"]
	if !has {
		return refuse(ptr, "an array needs items")
	}
	mb.items, e = parseMember(mb.name, it, ptr+"/items", true)
	return e
}

var variantTitle = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

func (d *Doc) parseFacet(v any, ptr string) (*facet, *Error) {
	m, ok := v.(obj)
	if !ok {
		return nil, refuse(ptr, "a facet is an object")
	}
	if e := allowOnly(m, ptr, kwTitle, "oneOf"); e != nil {
		return nil, e
	}
	title, e := text(m, kwTitle, ptr, MaxText, true)
	if e != nil {
		return nil, e
	}
	list, ok := m["oneOf"].([]any)
	if !ok || len(list) == 0 {
		return nil, refuse(ptr+"/oneOf", "required, at least one variant")
	}
	f := &facet{title: title, ptr: ptr}
	seen := map[string]bool{}
	for i, x := range list {
		vptr := fmt.Sprintf("%s/oneOf/%d", ptr, i)
		vr, e := d.parseVariant(x, vptr)
		if e != nil {
			return nil, e
		}
		if seen[vr.title] {
			return nil, refuse(vptr+"/title", "variant title %q repeated in its facet", vr.title)
		}
		seen[vr.title] = true
		f.variants = append(f.variants, vr)
	}
	return f, nil
}

func (d *Doc) parseVariant(v any, ptr string) (*variant, *Error) {
	m, ok := v.(obj)
	if !ok {
		return nil, refuse(ptr, "a variant is an object")
	}
	if e := allowOnly(m, ptr, kwTitle, "required", "properties"); e != nil {
		return nil, e
	}
	title, ok := m[kwTitle].(string)
	if !ok || !variantTitle.MatchString(title) {
		return nil, refuse(ptr+"/title", "required, matching %s", variantTitle)
	}
	vr := &variant{title: title, required: map[string]bool{}, props: map[string]constraint{}, ptr: ptr}
	if req, has := m["required"]; has {
		list, ok := req.([]any)
		if !ok {
			return nil, refuse(ptr+"/required", "an array of member names")
		}
		for i, x := range list {
			s, ok := x.(string)
			if !ok || d.members[s] == nil || vr.required[s] {
				return nil, refuse(fmt.Sprintf("%s/required/%d", ptr, i), "must name a root member once")
			}
			vr.required[s] = true
		}
	}
	props, ok := m["properties"].(obj)
	if !ok {
		return nil, refuse(ptr+"/properties", "required, an object")
	}
	for _, name := range keysOf(props) {
		pp := ptr + "/properties/" + esc(name)
		mb := d.members[name]
		if mb == nil {
			return nil, refuse(pp, "names a member outside the root")
		}
		c, e := parseConstraint(mb, props[name], pp)
		if e != nil {
			return nil, e
		}
		if c.kind == cFalse && d.required[name] {
			return nil, refuse(pp, "a root-required member cannot be false in a variant")
		}
		if c.kind == cFalse && vr.required[name] {
			return nil, refuse(ptr, "member %q is both required and false: the variant can never match", name)
		}
		vr.props[name] = c
	}
	return vr, nil
}

func parseConstraint(mb *member, v any, ptr string) (constraint, *Error) {
	switch t := v.(type) {
	case bool:
		if t {
			return constraint{kind: cAny}, nil
		}
		return constraint{kind: cFalse}, nil
	case obj:
		if _, has := t["const"]; has {
			return parseConstConstraint(mb, t, ptr)
		}
		if _, has := t["enum"]; has {
			return parseEnumConstraint(mb, t, ptr)
		}
		return parseRangeConstraint(mb, t, ptr)
	}
	return constraint{}, refuse(ptr, "a variant property is true, false, const, enum or a bound narrowing")
}

// parseConstConstraint reads {"const": v}, a value of the root member's enum.
func parseConstConstraint(mb *member, t obj, ptr string) (constraint, *Error) {
	if e := allowOnly(t, ptr, "const"); e != nil {
		return constraint{}, e
	}
	s, ok := t["const"].(string)
	if mb.enum == nil || !ok || !slices.Contains(mb.enum, s) {
		return constraint{}, refuse(ptr+"/const", "const is a value of the root member's enum")
	}
	return constraint{kind: cConst, values: []string{s}}, nil
}

// parseEnumConstraint reads {"enum": [...]}, a non-empty subset of the root
// member's enum.
func parseEnumConstraint(mb *member, t obj, ptr string) (constraint, *Error) {
	if e := allowOnly(t, ptr, "enum"); e != nil {
		return constraint{}, e
	}
	list, ok := t["enum"].([]any)
	if mb.enum == nil || !ok || len(list) == 0 {
		return constraint{}, refuse(ptr+"/enum", "enum is a non-empty subset of the root member's enum")
	}
	c := constraint{kind: cEnum}
	for i, x := range list {
		s, ok := x.(string)
		if !ok || !slices.Contains(mb.enum, s) || slices.Contains(c.values, s) {
			return constraint{}, refuse(fmt.Sprintf("%s/enum/%d", ptr, i), "a distinct value of the root member's enum")
		}
		c.values = append(c.values, s)
	}
	return c, nil
}

// parseRangeConstraint reads a bound narrowing, inside the root member's
// declared bounds.
func parseRangeConstraint(mb *member, t obj, ptr string) (constraint, *Error) {
	if e := allowOnly(t, ptr, kwMinimum, kwMaximum); e != nil {
		return constraint{}, e
	}
	if mb.typ != typeInteger && mb.typ != typeNumber || len(t) == 0 {
		return constraint{}, refuse(ptr, "a bound narrowing applies to an integer or number member")
	}
	c := constraint{kind: cRange}
	for _, k := range []string{kwMinimum, kwMaximum} {
		raw, has := t[k]
		if !has {
			continue
		}
		f, ok := raw.(float64)
		if !ok || (mb.min != nil && f < *mb.min) || (mb.max != nil && f > *mb.max) || math.Abs(f) > IJSONMax {
			return constraint{}, refuse(ptr+"/"+k, "inside the root member's declared bounds")
		}
		if k == kwMinimum {
			c.min = &f
		} else {
			c.max = &f
		}
	}
	return c, nil
}

// bound computes the largest encoded record an event at every cap of the
// document makes (row S17) and refuses one over MaxRecordBytes, naming the
// member that contributes most.
func (d *Doc) bound(o Options) *Error {
	payload := 2
	biggest, biggestName := -1, ""
	for i, name := range d.names {
		k, err := json.Marshal(name)
		if err != nil {
			return refuse("/properties", "member name %q: %v", name, err)
		}
		v := maxValue(d.members[name])
		payload += len(k) + 1 + v
		if i > 0 {
			payload++
		}
		if v > biggest {
			biggest, biggestName = v, name
		}
	}
	d.MaxEncoded = o.EnvelopeBytes - 2 + payload
	if o.MaxRecordBytes > 0 && d.MaxEncoded > o.MaxRecordBytes {
		ptr := "/properties"
		if biggestName != "" {
			ptr += "/" + esc(biggestName)
		}
		return refuse(ptr, "an event at every cap encodes to %d bytes, over the %d-byte record bound", d.MaxEncoded, o.MaxRecordBytes)
	}
	return nil
}

func maxValue(m *member) int {
	switch m.typ {
	case typeString:
		if m.enum != nil {
			best := 0
			for _, v := range m.enum {
				b, err := json.Marshal(v)
				if err != nil {
					return math.MaxInt32 // unmeasurable: fail closed, so the bound refuses
				}
				best = max(best, len(b))
			}
			return best
		}
		return 2 + 6*m.maxLen
	case typeInteger:
		lim := float64(IJSONMax)
		if m.min != nil && m.max != nil {
			lim = math.Max(math.Abs(*m.min), math.Abs(*m.max))
		}
		n := len(strconv.FormatInt(int64(lim), 10))
		if m.min == nil || *m.min < 0 {
			n++
		}
		return n
	case typeNumber:
		return 24 // -1.2345678901234567e-308
	case typeBoolean:
		return 5
	case typeArray:
		if m.maxItems == 0 {
			return 2
		}
		return 2 + m.maxItems*maxValue(m.items) + m.maxItems - 1
	}
	return 0
}

// Validate checks a payload against the whole document, pattern included
// (Emit, before redaction; row S22).
func (d *Doc) Validate(payload []byte) error { return d.checkPayload(payload, d.full, true) }

// ValidatePatternFree checks a payload against the document with every
// pattern removed (collector ingress; row S22).
func (d *Doc) ValidatePatternFree(payload []byte) error {
	return d.checkPayload(payload, d.patternFree, false)
}

// strictJSON checks that payload is one JSON value with unique member names
// and valid UTF-8, which encoding/json would otherwise accept silently, the
// last duplicate winning and a bad byte becoming U+FFFD (0046-PLAN Phase CS1,
// pass 2, finding I2).
func strictJSON(payload []byte) error {
	dec := jsontext.NewDecoder(bytes.NewReader(payload))
	if _, err := dec.ReadValue(); err != nil {
		return err
	}
	if _, err := dec.ReadToken(); !errors.Is(err, io.EOF) {
		return fmt.Errorf("data after the top-level value")
	}
	return nil
}

func (d *Doc) checkPayload(payload []byte, r *jsonschema.Resolved, patterns bool) error {
	if err := strictJSON(payload); err != nil {
		return &ValidationError{Msg: "not strict JSON: " + err.Error()}
	}
	var inst any
	if err := json.Unmarshal(payload, &inst); err != nil {
		return &ValidationError{Msg: "not JSON: " + err.Error()}
	}
	if err := r.Validate(inst); err != nil {
		if ve := d.diagnose(inst, patterns); ve != nil {
			return ve
		}
		return &ValidationError{Msg: err.Error()}
	}
	return nil
}
