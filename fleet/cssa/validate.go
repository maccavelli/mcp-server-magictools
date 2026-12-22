package cssa

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"io"
	"math"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
)

// The instrument and temporality names of A.3.
const (
	instrumentGauge     = "gauge"
	instrumentSum       = "sum"
	instrumentHistogram = "histogram"
	temporalityCumul    = "cumulative"
	opCatalogPut        = "catalog.put"
)

// Bounds of A.1, A.2 and section 5.
const (
	MaxRecordBytes   = 16 << 10
	MaxAttributes    = 32
	MaxAttrString    = 256
	MaxAttrKey       = 64
	MaxGroupDepth    = 4
	MaxErrorMessage  = 2 << 10
	MaxErrorType     = 128
	MaxSeverityText  = 16
	MaxEventName     = 128
	MaxCorrelation   = 128
	MaxVersion       = 64
	MaxEntity        = 128
	MaxStatePayload  = 4 << 10
	MaxStatusMessage = 256
	MaxDimensions    = 8
	MaxExemplars     = 4
	IJSONMax         = 9007199254740991
	spanTolerance    = time.Millisecond
)

var (
	hex32               = regexp.MustCompile(`^[0-9a-f]{32}$`)
	hex16               = regexp.MustCompile(`^[0-9a-f]{16}$`)
	hex2                = regexp.MustCompile(`^[0-9a-f]{2}$`)
	namePattern         = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	descriptorIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_.]{0,127}$`)
	attrKeyPattern      = regexp.MustCompile(`^[a-z][a-z0-9_.]{0,63}$`)
	statusReasons       = []string{"unsupported_os", "collector_error", "not_ready", "window_budget", "overflow_bucket"}
)

// defaultPolicy is the fleet redaction policy, built on first use.
var defaultPolicy = sync.OnceValue(redact.Default)

func notZeroHex(s string) bool { return strings.Trim(s, "0") != "" }

// envelopeBytes is the encoded size of the largest event envelope the A.1
// and A.2 caps allow, with the payload "{}" (row S17).
var envelopeBytes = sync.OnceValue(func() int {
	ctl := strings.Repeat("\x01", MaxCorrelation)
	r := Record{
		Seq:          IJSONMax,
		Time:         time.Date(2026, 12, 31, 23, 59, 59, 999999999, time.UTC),
		Scope:        Scope{Name: strings.Repeat("a", 64), Version: strings.Repeat("\x01", MaxVersion)},
		Kind:         KindEvent,
		TraceID:      strings.Repeat("a", 32),
		SpanID:       strings.Repeat("a", 16),
		ParentSpanID: strings.Repeat("a", 16),
		TraceFlags:   "01",
		SessionID:    ctl,
		OperationID:  ctl,
		Event:        &EventBody{Name: strings.Repeat("a", MaxEventName), Payload: jsontext.Value("{}")},
	}
	b, err := r.Encode()
	if err != nil {
		panic("cssa: envelope: " + err.Error())
	}
	return len(b)
})

func invalid(format string, a ...any) error { return fail("emit", ErrInvalid, format, a...) }

// checkTrace applies row S7.
func checkTrace(r *Record) error {
	if r.TraceID != "" && (!hex32.MatchString(r.TraceID) || !notZeroHex(r.TraceID)) {
		return invalid("traceId must be 32 lowercase hex, not all zeros")
	}
	for _, id := range []struct{ name, v string }{{"spanId", r.SpanID}, {"parentSpanId", r.ParentSpanID}} {
		if id.v == "" {
			continue
		}
		if !hex16.MatchString(id.v) || !notZeroHex(id.v) {
			return invalid("%s must be 16 lowercase hex, not all zeros", id.name)
		}
		if r.TraceID == "" {
			return invalid("%s requires traceId", id.name)
		}
	}
	if r.TraceFlags != "" && (!hex2.MatchString(r.TraceFlags) || r.TraceID == "") {
		return invalid("traceFlags is 2 lowercase hex and requires traceId")
	}
	return nil
}

// checkEnvelope applies rows S1, S7 and S20 and the A.1 caps.
func checkEnvelope(r *Record) error {
	bodies := 0
	for _, set := range []bool{r.Log != nil, r.Event != nil, r.Metric != nil, r.Span != nil, r.State != nil} {
		if set {
			bodies++
		}
	}
	match := map[Kind]bool{KindLog: r.Log != nil, KindEvent: r.Event != nil, KindMetric: r.Metric != nil, KindSpan: r.Span != nil, KindState: r.State != nil}
	if bodies != 1 || !match[r.Kind] {
		return invalid("kind %q needs exactly its one body (%d bodies set)", r.Kind, bodies)
	}
	if r.Time.IsZero() && r.Kind != KindLog {
		return invalid("time is required")
	}
	if !namePattern.MatchString(r.Scope.Name) {
		return invalid("scope.name %q does not match %s", r.Scope.Name, namePattern)
	}
	if len(r.Scope.Version) > MaxVersion {
		return invalid("scope.version is over %d bytes", MaxVersion)
	}
	if len(r.SessionID) > MaxCorrelation || len(r.OperationID) > MaxCorrelation {
		return invalid("sessionId and operationId are at most %d bytes", MaxCorrelation)
	}
	if err := checkTrace(r); err != nil {
		return err
	}
	if r.Kind == KindEvent && len(r.Attributes) > 0 {
		return invalid("an event carries no attributes (row S18)")
	}
	if r.Kind != KindLog && r.Kind != KindEvent {
		if err := checkStrictAttrs(r.Attributes); err != nil {
			return err
		}
	}
	return nil
}

// checkStrictAttrs applies A.1's attribute rule to metric, span and state
// records: strict keys, no groups, at most 32, strings at most 256 bytes.
func checkStrictAttrs(attrs Attributes) error {
	if len(attrs) > MaxAttributes {
		return invalid("at most %d attributes", MaxAttributes)
	}
	for _, a := range attrs {
		if !attrKeyPattern.MatchString(a.Key) {
			return invalid("attribute key %q does not match %s", a.Key, attrKeyPattern)
		}
		if err := checkScalar(a.Value); err != nil {
			return invalid("attribute %q: %v", a.Key, err)
		}
	}
	return nil
}

type strErr string

func (e strErr) Error() string { return string(e) }

func checkScalar(v Value) error {
	switch v.kind {
	case KindGroup:
		return strErr("groups are for log records only")
	case KindString:
		if len(v.s) > MaxAttrString {
			return strErr("string value over 256 bytes")
		}
	case KindInt64:
		if v.n > IJSONMax || v.n < -IJSONMax {
			return strErr("integer outside the I-JSON bound")
		}
	case KindFloat64:
		if math.IsNaN(v.f) || math.IsInf(v.f, 0) {
			return strErr("non-finite double")
		}
	case KindBool:
	default:
		return strErr("no value")
	}
	return nil
}

func checkLog(l *LogBody) error {
	if l.SeverityNumber < 1 || l.SeverityNumber > 24 {
		return invalid("severityNumber %d outside 1-24", l.SeverityNumber)
	}
	if len(l.SeverityText) > MaxSeverityText || len(l.EventName) > MaxEventName {
		return invalid("severityText or eventName over its cap")
	}
	if l.Error != nil && len(l.Error.Type) > MaxErrorType {
		l.Error.Type = cutUTF8(l.Error.Type, MaxErrorType)
	}
	return nil
}

func checkSpan(r *Record) error {
	s := r.Span
	if r.TraceID == "" || r.SpanID == "" {
		return invalid("a span needs traceId and spanId")
	}
	if s.Name == "" || len(s.Name) > 256 {
		return invalid("span name is 1-256 bytes")
	}
	if !slices.Contains([]string{"internal", "server", "client"}, s.SpanKind) {
		return invalid("spanKind %q", s.SpanKind)
	}
	if !slices.Contains([]string{"unset", "ok", "error"}, s.Status) {
		return invalid("span status %q", s.Status)
	}
	if s.StatusMessage != "" && s.Status != "error" {
		return invalid("statusMessage is valid only with status error (row S16)")
	}
	if len(s.StatusMessage) > MaxStatusMessage {
		return invalid("statusMessage over %d bytes", MaxStatusMessage)
	}
	if !r.Time.Equal(s.End) {
		return invalid("a span's time equals its end")
	}
	if s.End.Before(s.Start) || math.IsNaN(s.DurationSeconds) || math.IsInf(s.DurationSeconds, 0) || s.DurationSeconds < 0 {
		return invalid("span times out of order")
	}
	diff := s.End.Sub(s.Start).Seconds() - s.DurationSeconds
	if math.Abs(diff) > spanTolerance.Seconds() {
		return invalid("end - start disagrees with durationSeconds by %.6f s, over 1 ms (row S16)", diff)
	}
	return nil
}

// checkNum applies row S3 to one metric value of the descriptor.
func checkNum(d *Descriptor, n Num) error {
	switch d.ValueType {
	case "int":
		if n.Double {
			return invalid("descriptor %s takes int values", d.ID)
		}
		lo := int64(-IJSONMax)
		if d.Monotonic {
			lo = 0
		}
		if n.I > IJSONMax || n.I < lo {
			return invalid("integer %d outside the I-JSON bound of %s", n.I, d.ID)
		}
	case "double":
		if !n.Double {
			return invalid("descriptor %s takes double values", d.ID)
		}
		if math.IsNaN(n.F) || math.IsInf(n.F, 0) {
			return invalid("non-finite double for %s", d.ID)
		}
		if d.Monotonic && n.F < 0 {
			return invalid("negative value for monotonic %s", d.ID)
		}
	}
	return nil
}

func finite(f float64) bool { return !math.IsNaN(f) && !math.IsInf(f, 0) }

// checkHistogram applies row S5.
func checkHistogram(d *Descriptor, h *HistogramPoint) error {
	for i, b := range h.Bounds {
		if !finite(b) || (i > 0 && b <= h.Bounds[i-1]) {
			return invalid("histogram bounds must be finite and strictly ascending")
		}
	}
	if !slices.Equal(h.Bounds, d.Buckets) {
		return invalid("histogram bounds differ from descriptor %s's", d.ID)
	}
	if len(h.BucketCounts) != len(h.Bounds)+1 {
		return invalid("bucketCounts needs %d entries", len(h.Bounds)+1)
	}
	var total uint64
	for _, c := range h.BucketCounts {
		total += c
	}
	if total != h.Count || h.Count > IJSONMax {
		return invalid("bucketCounts sum to %d, count is %d", total, h.Count)
	}
	for _, p := range []*float64{h.Sum, h.Min, h.Max} {
		if p != nil && !finite(*p) {
			return invalid("non-finite histogram member")
		}
	}
	if h.Min != nil && h.Max != nil && *h.Min > *h.Max {
		return invalid("histogram min above max")
	}
	if len(h.Exemplars) > MaxExemplars {
		return invalid("at most %d exemplars", MaxExemplars)
	}
	for _, x := range h.Exemplars {
		if !finite(x.Value) || (x.TraceID != "" && (!hex32.MatchString(x.TraceID) || !notZeroHex(x.TraceID))) ||
			(x.SpanID != "" && (!hex16.MatchString(x.SpanID) || !notZeroHex(x.SpanID) || x.TraceID == "")) {
			return invalid("exemplar identity or value invalid")
		}
	}
	return nil
}

// checkMetric applies rows S2, S3, S5 and the dimension allowlist.
func checkMetric(d *Descriptor, r *Record) error {
	m := r.Metric
	points := 0
	for _, p := range []bool{m.Gauge != nil, m.Sum != nil, m.Histogram != nil} {
		if p {
			points++
		}
	}
	want := map[string]bool{instrumentGauge: m.Gauge != nil, instrumentSum: m.Sum != nil, instrumentHistogram: m.Histogram != nil}
	if points != 1 || !want[d.Instrument] {
		return invalid("descriptor %s is a %s: exactly that point", d.ID, d.Instrument)
	}
	if len(m.Attributes) > MaxDimensions {
		return invalid("at most %d dimensions", MaxDimensions)
	}
	for _, a := range m.Attributes {
		i := slices.IndexFunc(d.Dimensions, func(x Dimension) bool { return x.Name == a.Key })
		if i < 0 {
			return invalid("dimension %q is not in %s's allowlist", a.Key, d.ID)
		}
		if err := checkScalar(a.Value); err != nil {
			return invalid("dimension %q: %v", a.Key, err)
		}
		// Every list implicitly accepts the reserved marker, which redaction
		// stores in place of a listed value it rewrites (row L23).
		if vals := d.Dimensions[i].Values; vals != nil && a.Value.Str() != redact.Marker && !slices.Contains(vals, a.Value.Str()) {
			return invalid("dimension %q value %q not allowed", a.Key, a.Value.Str())
		}
	}
	if d.Instrument != instrumentGauge {
		if m.StartTime.IsZero() || m.StartTime.After(r.Time) {
			return invalid("a sum or histogram needs startTime at or before time")
		}
	}
	switch {
	case m.Gauge != nil:
		g := m.Gauge
		if (g.Value == nil) == (g.Status == "") {
			return invalid("a gauge carries a value or a status, exactly one (row S2)")
		}
		if g.Status != "" {
			if !slices.Contains([]string{"unavailable", "lower_bound"}, g.Status) || !slices.Contains(statusReasons, g.Reason) {
				return invalid("gauge status %q needs a reason from A.1", g.Status)
			}
			return nil
		}
		if g.Reason != "" {
			return invalid("a reason needs a status")
		}
		return checkNum(d, *g.Value)
	case m.Sum != nil:
		return checkNum(d, m.Sum.Value)
	default:
		return checkHistogram(d, m.Histogram)
	}
}

func checkState(s *StateBody) error {
	if s.Entity == "" || len(s.Entity) > MaxEntity || !utf8.ValidString(s.Entity) {
		return invalid("entity is 1-128 bytes of UTF-8")
	}
	for _, r := range s.Entity {
		if r < 0x20 || r == 0x7f {
			return invalid("entity is printable")
		}
	}
	if s.Revision > IJSONMax {
		return invalid("revision outside the I-JSON bound")
	}
	if s.ExpiresAt.IsZero() {
		return invalid("expiresAt is required")
	}
	isNull := len(s.Payload) == 0 || bytes.Equal(bytes.TrimSpace(s.Payload), []byte("null"))
	if s.Tombstone != isNull {
		return invalid("a tombstone is payload null with tombstone true")
	}
	if len(s.Payload) > MaxStatePayload {
		return fail("emit", ErrTooLarge, "state payload of %d bytes over 4 KiB (row S21)", len(s.Payload))
	}
	return nil
}

// cutUTF8 cuts s to at most n bytes without splitting a UTF-8 sequence.
func cutUTF8(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// redactPayload rewrites every string value of a JSON payload with the
// bounded replacement (row S19), never a member name. The payload is decoded
// strictly (one value; unique member names; valid UTF-8): one that is not
// returns the decoder's error and no output, never a partial payload.
func redactPayload(raw jsontext.Value, pol *redact.Policy) (jsontext.Value, int, error) {
	if len(raw) == 0 {
		return raw, 0, nil
	}
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	var out bytes.Buffer
	enc := jsontext.NewEncoder(&out)
	n := 0
	for {
		tok, err := dec.ReadToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, 0, err
		}
		// A string is a member name when the decoder stands at an odd
		// position inside an object: the name before its value.
		if tok.Kind() == '"' {
			if kind, length := dec.StackIndex(dec.StackDepth()); kind != '{' || length%2 == 0 {
				if s, changed := pol.Bounded(tok.String()); changed {
					n++
					tok = jsontext.String(s)
				}
			}
		}
		if err := enc.WriteToken(tok); err != nil {
			return nil, 0, err
		}
		if dec.StackDepth() == 0 {
			if _, err := dec.ReadToken(); !errors.Is(err, io.EOF) {
				return nil, 0, errors.New("payload: data after the top-level value")
			}
			break
		}
	}
	return jsontext.Value(bytes.TrimSpace(out.Bytes())), n, nil
}
