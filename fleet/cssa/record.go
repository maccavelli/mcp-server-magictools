package cssa

import (
	"slices"
	"unicode/utf8"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
)

// fieldCounts are the counts redaction and bounding keep: never the values.
type fieldCounts struct {
	redacted, dropped, truncated int64
}

// redactAttrs drops deny-listed keys (row L9) and redacts string values
// (row L2), recursively in groups. Descriptor dimensions never pass here.
// redactStr is the string rewrite: the marker for a log record's attributes,
// which boundAttrs bounds afterwards (row L3); the bounded replacement for
// the other kinds, whose values A.1 caps at 256 bytes and nothing re-bounds
// (record pass 14).
func redactAttrs(attrs Attributes, pol *redact.Policy, c *fieldCounts, redactStr func(*string, *redact.Policy, *fieldCounts)) (Attributes, int) {
	if len(attrs) == 0 {
		return attrs, 0
	}
	out := make(Attributes, 0, len(attrs))
	dropped := 0
	for _, a := range attrs {
		if pol.Denied(a.Key) {
			dropped++
			c.dropped++
			continue
		}
		switch a.Value.kind {
		case KindString:
			redactStr(&a.Value.s, pol, c)
		case KindGroup:
			var d int
			a.Value.group, d = redactAttrs(a.Value.group, pol, c, redactStr)
			dropped += d
		}
		out = append(out, a)
	}
	return out, dropped
}

func redactString(s *string, pol *redact.Policy, c *fieldCounts) {
	if out, ok := pol.String(*s); ok {
		*s = out
		c.redacted++
	}
}

// redactBounded is redactString for a member with a byte cap: the
// replacement never lengthens it (row S19's rule).
func redactBounded(s *string, pol *redact.Policy, c *fieldCounts) {
	if out, ok := pol.Bounded(*s); ok {
		*s = out
		c.redacted++
	}
}

// declaresValues reports whether the descriptor's dimension key lists its
// allowed values.
func declaresValues(dims []Dimension, key string) bool {
	i := slices.IndexFunc(dims, func(d Dimension) bool { return d.Name == key })
	return i >= 0 && dims[i].Values != nil
}

// redactRecord runs the policy over every free-text member of a validated
// record (section 5; row L2): the marker for a log's body, attributes and
// error message, which boundLog bounds afterwards (row L3); the bounded
// replacement for event and state payloads, which have already been
// validated (rows S19, S22), and for every member A.1 or A.2 caps (record
// pass 14). Identifier members that A.1's
// patterns, the catalog or an enumeration constrain (scope.name, kind,
// trace identifiers, event names, descriptor and schema IDs, dimension keys,
// span kind and status, gauge status and reason) carry no free text. A
// payload that is not strict JSON fails, with no partial output.
func redactRecord(r *Record, dims []Dimension, pol *redact.Policy, c *fieldCounts) error {
	// Every member A.1 or A.2 caps takes the bounded replacement, so a record
	// within its caps before redaction is within them after it (row L2,
	// record pass 14); only what row L3 bounds afterwards keeps the marker.
	redactBounded(&r.SessionID, pol, c)
	redactBounded(&r.OperationID, pol, c)
	redactBounded(&r.Scope.Version, pol, c)
	attrRewrite := redactBounded
	if r.Log != nil {
		attrRewrite = redactString // boundAttrs cuts a log's attributes after this
	}
	var dropped int
	r.Attributes, dropped = redactAttrs(r.Attributes, pol, c, attrRewrite)
	switch {
	case r.Log != nil:
		l := r.Log
		redactString(&l.Body, pol, c)
		redactBounded(&l.EventName, pol, c)
		redactBounded(&l.SeverityText, pol, c)
		if l.Error != nil {
			redactBounded(&l.Error.Type, pol, c)
			redactString(&l.Error.Message, pol, c)
		}
		l.DroppedAttributes += dropped
	case r.Event != nil:
		p, n, err := redactPayload(r.Event.Payload, pol)
		if err != nil {
			return err
		}
		r.Event.Payload = p
		c.redacted += int64(n)
	case r.Metric != nil:
		for i := range r.Metric.Attributes {
			a := &r.Metric.Attributes[i]
			if a.Value.kind != KindString {
				continue
			}
			if declaresValues(dims, a.Key) {
				// A declared list holds this value (validated before this
				// pass), so a rewrite of it is the reserved marker, whole,
				// which every list accepts (row L23).
				if _, changed := pol.Bounded(a.Value.s); changed {
					a.Value.s = redact.Marker
					c.redacted++
				}
				continue
			}
			redactBounded(&a.Value.s, pol, c)
		}
	case r.Span != nil:
		redactBounded(&r.Span.Name, pol, c)
		redactBounded(&r.Span.StatusMessage, pol, c)
	case r.State != nil:
		redactBounded(&r.State.Entity, pol, c)
		if !r.State.Tombstone {
			p, n, err := redactPayload(r.State.Payload, pol)
			if err != nil {
				return err
			}
			r.State.Payload = p
			c.redacted += int64(n)
		}
	}
	return nil
}

// boundAttrs keeps at most MaxAttributes leaves, groups at most
// MaxGroupDepth deep, keys of 1-64 bytes and string values of at most 256
// bytes, cut at a UTF-8 boundary. It returns the leaves dropped.
func boundAttrs(attrs Attributes, depth int, budget *int, c *fieldCounts) (Attributes, int) {
	out := attrs[:0:0]
	dropped := 0
	for _, a := range attrs {
		if a.Key == "" || len(a.Key) > MaxAttrKey || !utf8.ValidString(a.Key) {
			dropped += leaves(a)
			continue
		}
		if a.Value.kind == KindGroup {
			if depth >= MaxGroupDepth {
				dropped += leaves(a)
				continue
			}
			var d int
			a.Value.group, d = boundAttrs(a.Value.group, depth+1, budget, c)
			dropped += d
			if len(a.Value.group) == 0 {
				continue
			}
			out = append(out, a)
			continue
		}
		if *budget == 0 {
			dropped++
			continue
		}
		*budget--
		if a.Value.kind == KindString && len(a.Value.s) > MaxAttrString {
			a.Value.s = cutUTF8(a.Value.s, MaxAttrString)
			c.truncated++
		}
		out = append(out, a)
	}
	return out, dropped
}

func leaves(a Attribute) int {
	if a.Value.kind != KindGroup {
		return 1
	}
	n := 0
	for _, g := range a.Value.group {
		n += leaves(g)
	}
	return n
}

func encodedLen(r *Record) int {
	seq := r.Seq
	r.Seq = IJSONMax
	b, err := r.Encode()
	r.Seq = seq
	if err != nil {
		return MaxRecordBytes + 1
	}
	return len(b)
}

// boundLog bounds a log record so its encoding is at most 16 KiB (row L3):
// attributes, then the error message, then the body, cut at UTF-8
// boundaries with structured truncation; then, if the record still does not
// fit with an empty body, attributes dropped from the last, then the error
// message cut.
func boundLog(r *Record, c *fieldCounts) {
	l := r.Log
	budget := MaxAttributes
	var dropped int
	r.Attributes, dropped = boundAttrs(r.Attributes, 1, &budget, c)
	l.DroppedAttributes += dropped
	if l.Error != nil && len(l.Error.Message) > MaxErrorMessage {
		l.Error.Message = cutUTF8(l.Error.Message, MaxErrorMessage)
		c.truncated++
	}
	if encodedLen(r) <= MaxRecordBytes {
		return
	}
	orig := len(l.Body)
	body := l.Body
	lo, hi := 0, len(body)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		l.Body = cutUTF8(body, mid)
		l.Truncated, l.OriginalLength = true, orig
		if encodedLen(r) <= MaxRecordBytes {
			lo = mid // cutUTF8 is monotone in its bound, so the search advances
		} else {
			hi = mid - 1
		}
	}
	l.Body = cutUTF8(body, lo)
	l.Truncated, l.OriginalLength = true, orig
	c.truncated++
	for encodedLen(r) > MaxRecordBytes && len(r.Attributes) > 0 {
		last := r.Attributes[len(r.Attributes)-1]
		r.Attributes = r.Attributes[:len(r.Attributes)-1]
		l.DroppedAttributes += leaves(last)
	}
	if encodedLen(r) > MaxRecordBytes && l.Error != nil {
		msg := l.Error.Message
		lo, hi := 0, len(msg)
		for lo < hi {
			mid := (lo + hi + 1) / 2
			l.Error.Message = cutUTF8(msg, mid)
			if encodedLen(r) <= MaxRecordBytes {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		l.Error.Message = cutUTF8(msg, lo)
	}
	if len(r.Attributes) == 0 {
		r.Attributes = nil
	}
}
