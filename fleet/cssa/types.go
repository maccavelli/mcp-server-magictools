package cssa

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/schema"
)

// Source is the record source (A.7). InstanceID is set by New; a caller
// value is rejected.
type Source struct {
	ServiceName    string `json:"serviceName"`
	ServiceVersion string `json:"serviceVersion"`
	InstanceID     string `json:"instanceId"`
}

// Scope is the instrumentation component.
type Scope struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// DescriptorID, SchemaID and ManifestID are A.1 identifiers.
type (
	DescriptorID string
	SchemaID     string
	ManifestID   string
)

// Kind is a record's kind: a closed enum with exactly one matching body.
type Kind string

// Record kinds.
const (
	KindLog    Kind = "log"
	KindEvent  Kind = "event"
	KindMetric Kind = "metric"
	KindSpan   Kind = "span"
	KindState  Kind = "state"
)

// ValueKind tags a Value.
type ValueKind int

// Value kinds.
const (
	KindString ValueKind = iota + 1
	KindBool
	KindInt64
	KindFloat64
	KindGroup
)

// Value is a tagged scalar, or a group of attributes (logs only).
type Value struct {
	kind  ValueKind
	s     string
	n     int64
	f     float64
	b     bool
	group Attributes
}

// Kind returns the value's kind.
func (v Value) Kind() ValueKind { return v.kind }

// Str returns a string value's text, or the value formatted.
func (v Value) Str() string {
	switch v.kind {
	case KindString:
		return v.s
	case KindBool:
		return strconv.FormatBool(v.b)
	case KindInt64:
		return strconv.FormatInt(v.n, 10)
	case KindFloat64:
		return strconv.FormatFloat(v.f, 'g', -1, 64)
	}
	return ""
}

// Int64Value returns an integer value.
func (v Value) Int64Value() int64 { return v.n }

// Float64Value returns a double value.
func (v Value) Float64Value() float64 { return v.f }

// BoolValue returns a bool value.
func (v Value) BoolValue() bool { return v.b }

// GroupValue returns a group's attributes.
func (v Value) GroupValue() Attributes { return v.group }

// Attribute is a key and a value (A.7).
type Attribute struct {
	Key   string
	Value Value
}

// String, Bool, Int64, Float64 and Group construct attributes.
func String(k, v string) Attribute    { return Attribute{k, Value{kind: KindString, s: v}} }
func Bool(k string, v bool) Attribute { return Attribute{k, Value{kind: KindBool, b: v}} }
func Int64(k string, v int64) Attribute {
	return Attribute{k, Value{kind: KindInt64, n: v}}
}
func Float64(k string, v float64) Attribute {
	return Attribute{k, Value{kind: KindFloat64, f: v}}
}

// Group nests attributes under key (log records only).
func Group(k string, attrs ...Attribute) Attribute {
	return Attribute{k, Value{kind: KindGroup, group: attrs}}
}

// Attributes is an ordered attribute list, encoded as a JSON object.
type Attributes []Attribute

// MarshalJSONTo encodes the list as an object, in order.
func (a Attributes) MarshalJSONTo(enc *jsontext.Encoder) error {
	if err := enc.WriteToken(jsontext.BeginObject); err != nil {
		return err
	}
	for _, at := range a {
		if err := enc.WriteToken(jsontext.String(at.Key)); err != nil {
			return err
		}
		if err := at.Value.MarshalJSONTo(enc); err != nil {
			return err
		}
	}
	return enc.WriteToken(jsontext.EndObject)
}

// UnmarshalJSONFrom decodes an object into the list, in order.
func (a *Attributes) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	if tok.Kind() != '{' {
		return fmt.Errorf("attributes: want an object")
	}
	*a = nil
	for dec.PeekKind() != '}' {
		tok, err := dec.ReadToken()
		if err != nil {
			return err
		}
		k := tok.String() // a token is voided by the next read
		var v Value
		if err := v.UnmarshalJSONFrom(dec); err != nil {
			return err
		}
		*a = append(*a, Attribute{Key: k, Value: v})
	}
	_, err = dec.ReadToken()
	return err
}

// MarshalJSONTo encodes the value as its JSON scalar or object.
func (v Value) MarshalJSONTo(enc *jsontext.Encoder) error {
	switch v.kind {
	case KindString:
		return enc.WriteToken(jsontext.String(v.s))
	case KindBool:
		return enc.WriteToken(jsontext.Bool(v.b))
	case KindInt64:
		return enc.WriteToken(jsontext.Int(v.n))
	case KindFloat64:
		if math.IsNaN(v.f) || math.IsInf(v.f, 0) {
			return fmt.Errorf("value: non-finite double")
		}
		return enc.WriteToken(jsontext.Float(v.f))
	case KindGroup:
		return v.group.MarshalJSONTo(enc)
	}
	return enc.WriteToken(jsontext.Null)
}

// UnmarshalJSONFrom decodes a scalar or a group.
func (v *Value) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if dec.PeekKind() == '{' {
		var g Attributes
		if err := g.UnmarshalJSONFrom(dec); err != nil {
			return err
		}
		*v = Value{kind: KindGroup, group: g}
		return nil
	}
	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	switch tok.Kind() {
	case '"':
		*v = Value{kind: KindString, s: tok.String()}
	case 't', 'f':
		*v = Value{kind: KindBool, b: tok.Bool()}
	case '0':
		raw := tok.String()
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
			*v = Value{kind: KindInt64, n: n}
		} else {
			f, err := tok.Float()
			if err != nil {
				return err
			}
			*v = Value{kind: KindFloat64, f: f}
		}
	default:
		return fmt.Errorf("value: unsupported JSON %v", tok.Kind())
	}
	return nil
}

// Num is a metric value: an integer or a double, as the descriptor declares.
type Num struct {
	I      int64
	F      float64
	Double bool
}

// IntNum and DoubleNum construct metric values.
func IntNum(i int64) Num      { return Num{I: i} }
func DoubleNum(f float64) Num { return Num{F: f, Double: true} }

// Float returns the value as a float64.
func (n Num) Float() float64 {
	if n.Double {
		return n.F
	}
	return float64(n.I)
}

// MarshalJSONTo encodes the value as a JSON number of its type.
func (n Num) MarshalJSONTo(enc *jsontext.Encoder) error {
	if n.Double {
		return enc.WriteToken(jsontext.Float(n.F))
	}
	return enc.WriteToken(jsontext.Int(n.I))
}

// UnmarshalJSONFrom reads an integer when the text is one, else a double.
func (n *Num) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	if tok.Kind() != '0' {
		return fmt.Errorf("num: want a number")
	}
	if i, err := strconv.ParseInt(tok.String(), 10, 64); err == nil {
		*n = Num{I: i}
		return nil
	}
	f, err := tok.Float()
	if err != nil {
		return err
	}
	*n = Num{F: f, Double: true}
	return nil
}

// ErrorInfo is a log record's bounded error.
type ErrorInfo struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// LogBody is a log record's body (A.2).
type LogBody struct {
	SeverityNumber    int        `json:"severityNumber"`
	SeverityText      string     `json:"severityText"`
	Body              string     `json:"body"`
	EventName         string     `json:"eventName,omitempty"`
	Error             *ErrorInfo `json:"error,omitempty"`
	Truncated         bool       `json:"truncated,omitempty"`
	OriginalLength    int        `json:"originalLength,omitempty"`
	DroppedAttributes int        `json:"droppedAttributes,omitempty"`
}

// EventBody is an event's name and schema-validated payload.
type EventBody struct {
	Name    string         `json:"name"`
	Payload jsontext.Value `json:"payload"`
}

// GaugePoint is a gauge's value, or its status (row S2).
type GaugePoint struct {
	Value  *Num   `json:"value,omitempty"`
	Status string `json:"status,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// SumPoint is a cumulative sum's value.
type SumPoint struct {
	Value Num `json:"value"`
}

// Exemplar is a histogram exemplar.
type Exemplar struct {
	Value   float64   `json:"value"`
	Time    time.Time `json:"time"`
	TraceID string    `json:"traceId,omitempty"`
	SpanID  string    `json:"spanId,omitempty"`
}

// HistogramPoint is a cumulative histogram point: per-interval counts.
type HistogramPoint struct {
	Count        uint64     `json:"count"`
	Sum          *float64   `json:"sum,omitempty"`
	Bounds       []float64  `json:"bounds"`
	BucketCounts []uint64   `json:"bucketCounts"`
	Min          *float64   `json:"min,omitempty"`
	Max          *float64   `json:"max,omitempty"`
	Exemplars    []Exemplar `json:"exemplars"`
}

// MetricBody is a metric record's body.
type MetricBody struct {
	DescriptorID DescriptorID    `json:"descriptorId"`
	Attributes   Attributes      `json:"attributes,omitempty"`
	StartTime    time.Time       `json:"startTime,omitzero"`
	Gauge        *GaugePoint     `json:"gauge,omitempty"`
	Sum          *SumPoint       `json:"sum,omitempty"`
	Histogram    *HistogramPoint `json:"histogram,omitempty"`
}

// SpanBody is a completed span.
type SpanBody struct {
	Name            string    `json:"name"`
	SpanKind        string    `json:"spanKind"`
	Start           time.Time `json:"start"`
	End             time.Time `json:"end"`
	DurationSeconds float64   `json:"durationSeconds"`
	Status          string    `json:"status"`
	StatusMessage   string    `json:"statusMessage,omitempty"`
}

// StateBody is an entity's state, or its tombstone.
type StateBody struct {
	Entity    string         `json:"entity"`
	SchemaID  SchemaID       `json:"schemaId"`
	Revision  uint64         `json:"revision"`
	Payload   jsontext.Value `json:"payload"`
	Tombstone bool           `json:"tombstone,omitempty"`
	ExpiresAt time.Time      `json:"expiresAt"`
}

// Record is the A.2 wire record: common members and exactly one body. Seq is
// assigned by Emit.
type Record struct {
	Seq          uint64      `json:"seq"`
	Time         time.Time   `json:"time,omitzero"`
	Scope        Scope       `json:"scope"`
	Kind         Kind        `json:"kind"`
	TraceID      string      `json:"traceId,omitempty"`
	SpanID       string      `json:"spanId,omitempty"`
	ParentSpanID string      `json:"parentSpanId,omitempty"`
	TraceFlags   string      `json:"traceFlags,omitempty"`
	SessionID    string      `json:"sessionId,omitempty"`
	OperationID  string      `json:"operationId,omitempty"`
	Attributes   Attributes  `json:"attributes,omitempty"`
	Log          *LogBody    `json:"log,omitempty"`
	Event        *EventBody  `json:"event,omitempty"`
	Metric       *MetricBody `json:"metric,omitempty"`
	Span         *SpanBody   `json:"span,omitempty"`
	State        *StateBody  `json:"state,omitempty"`
}

// Encode returns the record's JSON encoding.
func (r *Record) Encode() ([]byte, error) { return jsonv2.Marshal(r) }

// DecodeRecord decodes a record encoded by Encode. It is strict: an unknown
// member (A.2's records are closed), a duplicate member name or invalid UTF-8
// is an error.
func DecodeRecord(b []byte) (Record, error) {
	var r Record
	err := jsonv2.Unmarshal(b, &r, jsonv2.RejectUnknownMembers(true))
	return r, err
}

// Dimension is an allowed metric dimension, with optional values.
type Dimension struct {
	Name   string   `json:"name"`
	Values []string `json:"values,omitempty"`
}

// Descriptor is a metric descriptor (A.3).
type Descriptor struct {
	ID          DescriptorID `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Instrument  string       `json:"instrument"`
	Unit        string       `json:"unit"`
	ValueType   string       `json:"valueType"`
	Monotonic   bool         `json:"monotonic,omitempty"`
	Temporality string       `json:"temporality"`
	Dimensions  []Dimension  `json:"dimensions"`
	Owner       string       `json:"owner"`
	Buckets     []float64    `json:"buckets,omitempty"`
}

// Schema is an event or state schema: its name and its JSON Schema 2020-12
// document in the catalog dialect (section 3; A.7 as amended by record pass 9).
type Schema struct {
	ID       SchemaID       `json:"id"`
	Document jsontext.Value `json:"schema"`
}

// ParseSchema checks a document against the catalog dialect, the union rules
// (row S23) and the construction bound (row S17). A refusal is an *Error
// with Code 3005 whose message names the JSON pointer.
func ParseSchema(id SchemaID, doc []byte) (Schema, error) {
	if _, err := parseDoc(id, doc); err != nil {
		return Schema{}, err
	}
	return Schema{ID: id, Document: bytes.Clone(doc)}, nil
}

func parseDoc(id SchemaID, doc []byte) (*schema.Doc, error) {
	if !descriptorIDPattern.MatchString(string(id)) {
		return nil, fail(opCatalogPut, ErrInvalid, "schema id %q does not match the descriptor-ID pattern", id)
	}
	d, err := schema.Parse(doc, schema.Options{
		Rewrites:       defaultPolicy().Rewrites,
		EnvelopeBytes:  envelopeBytes(),
		MaxRecordBytes: MaxRecordBytes,
	})
	if err != nil {
		return nil, &Error{Op: opCatalogPut, Code: CodeInvalidRecord, Err: fmt.Errorf("%w: schema %s: %w", ErrInvalid, id, err)}
	}
	return d, nil
}

// Catalog is what Register takes (A.7).
type Catalog struct {
	Descriptors  []Descriptor
	EventSchemas []Schema
	StateSchemas []Schema
	Manifests    []jsontext.Value
}

// ManifestValidator validates a manifest against its catalog;
// dashboard.Validator returns the fleet implementation.
type ManifestValidator interface {
	Validate(raw jsontext.Value, c *Catalog) error
}

// Sink is a host sink. Each runs on its own bounded worker.
type Sink interface {
	Name() string
	Write(ctx context.Context, records []Record) error
	Close(ctx context.Context) error
}

// Clock is the engine's clock seam (0038 C7).
type Clock interface {
	Now() time.Time
	NewTimer(d time.Duration) Timer
}

// Timer is a Clock's timer.
type Timer interface {
	C() <-chan time.Time
	Stop() bool
	Reset(d time.Duration) bool
}

// QueueHealth is one queue's depth and capacity.
type QueueHealth struct {
	Depth, Capacity int
	Dropped         int64
}

// UpstreamState is the exporter's state.
type UpstreamState string

// Upstream states.
const (
	UpstreamDisabled    UpstreamState = "disabled"
	UpstreamConnecting  UpstreamState = "connecting"
	UpstreamLive        UpstreamState = "live"
	UpstreamUnavailable UpstreamState = "unavailable"
)

// Health is the engine's health (A.7).
type Health struct {
	Queues            map[string]QueueHealth
	Dropped           map[string]int64
	Upstream          UpstreamState
	LastExportSuccess time.Time
	Generation        string
	Samples           int64
	ClosedEmits       int64
	DiagnosticBypass  int64
	Redacted          int64
	DroppedFields     int64
	Truncated         int64
}
