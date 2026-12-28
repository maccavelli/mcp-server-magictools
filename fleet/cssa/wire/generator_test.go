package wire

import (
	"encoding/json/jsontext"
	"fmt"
	"maps"
	"path"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

// The standard-library schema generator of row S8 (PLAN PR7, "Stdlib
// generator"): reflection over the Go DTOs, which are the single source of
// truth (MADR section 6, "Schema identity"). A member's JSON name and
// presence come from its json tag (omitempty or omitzero: optional); its
// bounds from its cssa tag, or, for the cssa package's own types, which this
// package does not own, from cssaBounds below.

// dialect is the $schema of every generated document.
const dialect = "https://json-schema.org/draft/2020-12/schema"

// timestampPattern is A.1's timestamp: RFC 3339 UTC, up to nanoseconds.
const timestampPattern = `^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}([.][0-9]{1,9})?Z$`

// patterns are A.1's identifier patterns, by the name a cssa tag uses.
var patterns = map[string]string{
	"hex2":      `^[0-9a-f]{2}$`,
	"hex16":     `^[0-9a-f]{16}$`,
	"hex32":     `^[0-9a-f]{32}$`,
	"hex64":     `^[0-9a-f]{64}$`,
	"name":      `^[a-z0-9][a-z0-9._-]{0,63}$`,
	"id":        `^[a-z][a-z0-9_.]{0,127}$`,
	"attrkey":   `^[a-z][a-z0-9_.]{0,63}$`,
	"timestamp": timestampPattern,
}

// ijsonMax is A.1's integer bound, 2^53-1.
const ijsonMax = 9007199254740991

// cssaBounds are the A.1 to A.3 bounds of the cssa package's DTOs, keyed by
// "<Go type>.<JSON member>", in cssa tag syntax.
var cssaBounds = map[string]string{
	"Source.serviceName":        "pattern=name",
	"Source.serviceVersion":     "maxLength=64",
	"Source.instanceId":         "pattern=hex32",
	"Scope.name":                "pattern=name",
	"Scope.version":             "maxLength=64",
	"Record.kind":               "enum=log|event|metric|span|state",
	"Record.traceId":            "pattern=hex32",
	"Record.spanId":             "pattern=hex16",
	"Record.parentSpanId":       "pattern=hex16",
	"Record.traceFlags":         "pattern=hex2",
	"Record.sessionId":          "maxLength=128",
	"Record.operationId":        "maxLength=128",
	"Record.attributes":         "maxProperties=32",
	"LogBody.severityNumber":    "min=1;max=24",
	"LogBody.severityText":      "maxLength=16",
	"LogBody.eventName":         "maxLength=128",
	"LogBody.originalLength":    "min=0",
	"LogBody.droppedAttributes": "min=1",
	"ErrorInfo.type":            "maxLength=128",
	"ErrorInfo.message":         "maxLength=2048",
	"EventBody.name":            "pattern=id",
	"EventBody.payload":         "type=object",
	"MetricBody.descriptorId":   "pattern=id",
	"MetricBody.attributes":     "maxProperties=8",
	"GaugePoint.status":         "enum=unavailable|lower_bound",
	"GaugePoint.reason":         "enum=unsupported_os|collector_error|not_ready|window_budget|overflow_bucket",
	"HistogramPoint.exemplars":  "maxItems=4",
	"Exemplar.traceId":          "pattern=hex32",
	"Exemplar.spanId":           "pattern=hex16",
	"SpanBody.spanKind":         "enum=internal|server|client",
	"SpanBody.status":           "enum=unset|ok|error",
	"SpanBody.statusMessage":    "maxLength=256",
	"StateBody.entity":          "maxLength=128",
	"StateBody.schemaId":        "pattern=id",
	"Descriptor.id":             "pattern=id",
	"Descriptor.name":           "pattern=id",
	"Descriptor.description":    "maxLength=512",
	"Descriptor.instrument":     "enum=gauge|sum|histogram",
	"Descriptor.valueType":      "enum=int|double",
	"Descriptor.temporality":    "enum=cumulative",
	"Descriptor.dimensions":     "maxItems=8",
	"Dimension.name":            "pattern=attrkey",
	"Schema.id":                 "pattern=id",
	"Schema.schema":             "type=object",
}

// documents are the generated documents: every A.4 type, the A.2 wire and
// stored records, the log entry and the A.5 error data, by title.
var documents = map[string]reflect.Type{
	"HelloParams":       reflect.TypeFor[HelloParams](),
	"HelloResult":       reflect.TypeFor[HelloResult](),
	"AuthParams":        reflect.TypeFor[AuthParams](),
	"AuthResult":        reflect.TypeFor[AuthResult](),
	"CatalogPutParams":  reflect.TypeFor[CatalogPutParams](),
	"CatalogPutResult":  reflect.TypeFor[CatalogPutResult](),
	"ExportParams":      reflect.TypeFor[ExportParams](),
	"ExportResult":      reflect.TypeFor[ExportResult](),
	"HeartbeatParams":   reflect.TypeFor[HeartbeatParams](),
	"SnapshotGetParams": reflect.TypeFor[SnapshotGetParams](),
	"SnapshotGetResult": reflect.TypeFor[SnapshotGetResult](),
	"RecordsReadParams": reflect.TypeFor[RecordsReadParams](),
	"RecordsReadResult": reflect.TypeFor[RecordsReadResult](),
	"SeriesReadParams":  reflect.TypeFor[SeriesReadParams](),
	"SeriesReadResult":  reflect.TypeFor[SeriesReadResult](),
	"SubscribeParams":   reflect.TypeFor[SubscribeParams](),
	"SubscribeResult":   reflect.TypeFor[SubscribeResult](),
	"UnsubscribeParams": reflect.TypeFor[UnsubscribeParams](),
	"UnsubscribeResult": reflect.TypeFor[UnsubscribeResult](),
	"ChangedParams":     reflect.TypeFor[ChangedParams](),
	"ClosingParams":     reflect.TypeFor[ClosingParams](),
	"LogsAppendParams":  reflect.TypeFor[LogsAppendParams](),
	"LogsAppendResult":  reflect.TypeFor[LogsAppendResult](),
	"LogEntry":          reflect.TypeFor[LogEntry](),
	"Record":            reflect.TypeFor[cssa.Record](),
	"StoredRecord":      reflect.TypeFor[StoredRecord](),
	"ErrorData":         reflect.TypeFor[ErrorData](),
	// 0047 Appendix A.1 and A.2 (LV1, inside 0046's CS3).
	"SetLevelParams":     reflect.TypeFor[SetLevelParams](),
	"SetLevelResult":     reflect.TypeFor[SetLevelResult](),
	"LogsSetLevelParams": reflect.TypeFor[LogsSetLevelParams](),
	"LogsSetLevelResult": reflect.TypeFor[LogsSetLevelResult](),
}

// refs are the types other documents name by $ref instead of inlining.
var refs = map[reflect.Type]string{
	reflect.TypeFor[cssa.Record]():  "Record",
	reflect.TypeFor[StoredRecord](): "StoredRecord",
	reflect.TypeFor[LogEntry]():     "LogEntry",
}

var (
	typeTime       = reflect.TypeFor[time.Time]()
	typeValue      = reflect.TypeFor[jsontext.Value]()
	typeAttributes = reflect.TypeFor[cssa.Attributes]()
	typeNum        = reflect.TypeFor[cssa.Num]()
	cssaPkg        = reflect.TypeFor[cssa.Record]().PkgPath()
)

type schemaMap = map[string]any

// generate builds the document titled name.
func generate(name string) (schemaMap, error) {
	t, ok := documents[name]
	if !ok {
		return nil, fmt.Errorf("no document %q", name)
	}
	body, err := object(t)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	doc := schemaMap{"$schema": dialect, "$id": SchemaIDBase + name + ".json", "title": name}
	maps.Copy(doc, body)
	return doc, nil
}

type field struct {
	name     string
	optional bool
	inline   bool
	sf       reflect.StructField
}

// fields lists a struct's JSON members, in declaration order.
func fields(t reflect.Type) []field {
	var out []field
	for i := range t.NumField() {
		sf := t.Field(i)
		if !sf.IsExported() {
			continue
		}
		tag := sf.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		f := field{name: name, sf: sf}
		for _, o := range strings.Split(opts, ",") {
			switch o {
			case "omitempty", "omitzero":
				f.optional = true
			case "inline":
				f.inline = true
			}
		}
		if sf.Anonymous && name == "" {
			f.inline = true
		}
		if f.name == "" {
			f.name = sf.Name
		}
		out = append(out, f)
	}
	return out
}

// object is the schema of a struct: a closed object.
func object(t reflect.Type) (schemaMap, error) {
	props := schemaMap{}
	var required []any
	if err := addFields(t, props, &required); err != nil {
		return nil, err
	}
	s := schemaMap{"type": "object", "additionalProperties": false, "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s, nil
}

func addFields(t reflect.Type, props schemaMap, required *[]any) error {
	return addFieldsShadowed(t, props, required, nil)
}

// addFieldsShadowed is addFields with the member names a shallower struct
// declares: an inlined struct's member of such a name is shadowed, as Go and
// encoding/json/v2 resolve it (StoredRecord's seq; record pass 14).
func addFieldsShadowed(t reflect.Type, props schemaMap, required *[]any, shadow map[string]bool) error {
	own := map[string]bool{}
	for k := range shadow {
		own[k] = true
	}
	for _, f := range fields(t) {
		if !f.inline {
			own[f.name] = true
		}
	}
	for _, f := range fields(t) {
		if f.inline {
			if err := addFieldsShadowed(f.sf.Type, props, required, own); err != nil {
				return err
			}
			continue
		}
		if shadow[f.name] {
			continue
		}
		bounds := f.sf.Tag.Get("cssa")
		if t.PkgPath() == cssaPkg {
			bounds = cssaBounds[t.Name()+"."+f.name]
		}
		c, err := parseBounds(bounds)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", t.Name(), f.name, err)
		}
		s, err := typeSchema(f.sf.Type, c)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", t.Name(), f.name, err)
		}
		if _, dup := props[f.name]; dup {
			return fmt.Errorf("%s: member %q twice", t.Name(), f.name)
		}
		props[f.name] = s
		if !f.optional {
			*required = append(*required, f.name)
		}
	}
	return nil
}

// bounds is a parsed cssa tag: keyword to value.
type bounds map[string]string

// parseBounds reads "k=v;k=v".
func parseBounds(tag string) (bounds, error) {
	b := bounds{}
	if tag == "" {
		return b, nil
	}
	for _, part := range strings.Split(tag, ";") {
		k, v, ok := strings.Cut(part, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("cssa tag %q: %q is not k=v", tag, part)
		}
		if _, dup := b[k]; dup {
			return nil, fmt.Errorf("cssa tag %q: %q twice", tag, k)
		}
		b[k] = v
	}
	return b, nil
}

// item returns the bounds for an array's items: the item-prefixed keys.
func (b bounds) item() bounds {
	out := bounds{}
	for k, v := range b {
		if rest, ok := strings.CutPrefix(k, "item"); ok && rest != "" {
			out[strings.ToLower(rest[:1])+rest[1:]] = v
		}
	}
	return out
}

func numberValue(v string) (any, error) {
	if n, err := strconv.ParseInt(v, 10, 64); err == nil {
		return n, nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return nil, fmt.Errorf("%q is not a number", v)
	}
	return f, nil
}

// apply writes the scalar and array keywords of b, those valid for a
// schema of type typ, into s; any other keyword is an error.
func (b bounds) apply(s schemaMap, typ string) error {
	allowed := map[string][]string{
		"string":  {"minLength", "maxLength", "pattern", "enum", "const", "format"},
		"integer": {"min", "max"},
		"number":  {"min", "max"},
		"array":   {"minItems", "maxItems"},
		"object":  {"maxProperties"},
	}[typ]
	for _, k := range slices.Sorted(maps.Keys(b)) {
		v := b[k]
		if strings.HasPrefix(k, "item") || k == "type" {
			continue
		}
		if !slices.Contains(allowed, k) {
			return fmt.Errorf("keyword %q not allowed on %s", k, typ)
		}
		switch k {
		case "pattern":
			re, ok := patterns[v]
			if !ok {
				return fmt.Errorf("no A.1 pattern %q", v)
			}
			s["pattern"] = re
		case "enum":
			var list []any
			for _, e := range strings.Split(v, "|") {
				list = append(list, e)
			}
			s["enum"] = list
		case "const", "format":
			s[k] = v
		case "min", "max":
			n, err := numberValue(v)
			if err != nil {
				return err
			}
			s[map[string]string{"min": "minimum", "max": "maximum"}[k]] = n
		default:
			n, err := numberValue(v)
			if err != nil {
				return err
			}
			s[k] = n
		}
	}
	return nil
}

// typeSchema is the schema of one Go type under the bounds b.
func typeSchema(t reflect.Type, b bounds) (schemaMap, error) {
	if name, ok := refs[t]; ok {
		return schemaMap{"$ref": SchemaIDBase + name + ".json"}, nil
	}
	switch t {
	case typeTime:
		return schemaMap{"type": "string", "format": "date-time", "pattern": timestampPattern, "maxLength": int64(30)}, nil
	case typeValue:
		if typ := b["type"]; typ != "" {
			return schemaMap{"type": typ}, nil
		}
		return schemaMap{}, nil
	case typeAttributes:
		s := schemaMap{"type": "object"}
		return s, b.apply(s, "object")
	case typeNum:
		return schemaMap{"type": "number"}, nil
	}
	switch t.Kind() {
	case reflect.Pointer:
		return typeSchema(t.Elem(), b)
	case reflect.String:
		s := schemaMap{"type": "string"}
		return s, b.apply(s, "string")
	case reflect.Bool:
		return schemaMap{"type": "boolean"}, nil
	case reflect.Int, reflect.Int32, reflect.Int64:
		s := schemaMap{"type": "integer"}
		return s, b.apply(s, "integer")
	case reflect.Uint32, reflect.Uint64:
		s := schemaMap{"type": "integer", "minimum": int64(0), "maximum": int64(ijsonMax)}
		return s, b.apply(s, "integer")
	case reflect.Float64:
		s := schemaMap{"type": "number"}
		return s, b.apply(s, "number")
	case reflect.Slice, reflect.Array:
		items, err := typeSchema(t.Elem(), b.item())
		if err != nil {
			return nil, err
		}
		s := schemaMap{"type": "array", "items": items}
		if t.Kind() == reflect.Array {
			s["minItems"], s["maxItems"] = int64(t.Len()), int64(t.Len())
		}
		return s, b.apply(s, "array")
	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			return nil, fmt.Errorf("map key %s is not a string", t.Key())
		}
		vals, err := typeSchema(t.Elem(), bounds{})
		if err != nil {
			return nil, err
		}
		return schemaMap{"type": "object", "additionalProperties": vals}, nil
	case reflect.Struct:
		if len(b) > 0 {
			return nil, fmt.Errorf("bounds %v on a struct", b)
		}
		return object(t)
	}
	return nil, fmt.Errorf("no schema for Go type %s", t)
}

// spec renders a member schema in appendixA's compact form.
func spec(s schemaMap) string {
	if ref, ok := s["$ref"].(string); ok {
		return "ref=" + strings.TrimSuffix(path.Base(ref), ".json")
	}
	if s["type"] == "string" && s["format"] == "date-time" && s["pattern"] == timestampPattern && fmt.Sprint(s["maxLength"]) == "30" && len(s) == 4 {
		return "timestamp"
	}
	typ, _ := s["type"].(string)
	if typ == "" {
		typ = "any"
	}
	var parts []string
	for k, v := range s {
		switch k {
		case "type", "properties", "required", "$schema", "$id", "title":
			continue
		case "additionalProperties":
			if sub, ok := v.(schemaMap); ok {
				parts = append(parts, "additionalProperties=("+spec(sub)+")")
			}
			continue
		case "items":
			parts = append(parts, "items=("+spec(v.(schemaMap))+")")
			continue
		case "maximum":
			k = "max"
		case "minimum":
			k = "min"
		}
		parts = append(parts, k+"="+render(k, v))
	}
	slices.Sort(parts)
	return strings.Join(append([]string{typ}, parts...), ";")
}

func render(k string, v any) string {
	switch k {
	case "enum":
		var vals []string
		for _, e := range v.([]any) {
			vals = append(vals, fmt.Sprint(e))
		}
		return strings.Join(vals, "|")
	case "pattern":
		for name, re := range patterns {
			if re == v {
				return name
			}
		}
	}
	return fmt.Sprint(v)
}

type member struct {
	req  bool
	spec string
}

// flatten lists every member of a document by appendixA path.
func flatten(prefix string, s schemaMap, out map[string]member) {
	props, _ := s["properties"].(schemaMap)
	var req []string
	if r, ok := s["required"].([]any); ok {
		for _, x := range r {
			req = append(req, x.(string))
		}
	}
	for name, v := range props {
		sub := v.(schemaMap)
		p := prefix + name
		out[p] = member{req: slices.Contains(req, name), spec: spec(sub)}
		if _, ok := sub["properties"]; ok {
			flatten(p+".", sub, out)
		}
		if items, ok := sub["items"].(schemaMap); ok {
			if _, ok := items["properties"]; ok {
				flatten(p+"[].", items, out)
			}
		}
	}
}
