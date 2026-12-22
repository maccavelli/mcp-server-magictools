package wire

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"

	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
)

// Message is implemented by every DTO of this package.
type Message interface {
	validate(c *checker)
}

// maxDepth is the nesting limit of section 8: json/v2 has no depth option,
// so a token pre-scan enforces it.
const maxDepth = 32

// Decode decodes one hfsc/1 object into m, strictly (section 8, Appendix A):
//
//   - a token pre-scan refuses invalid JSON, duplicate member names, invalid
//     UTF-8, nesting deeper than 32, any null, and anything but one object;
//   - encoding/json/v2 decodes with RejectUnknownMembers;
//   - every required member must be present, and an optional member that is
//     present must not be empty;
//   - the Appendix A.1 patterns and bounds are checked, and part data is
//     strict base64 of exactly the declared length.
//
// A refusal is an *Error with code -32602 whose message names a member of the
// DTO and never quotes the input.
//
// Decode first sets m to its zero value, so a reused target gets replace
// semantics: json/v2 alone merges into a non-zero value and would keep a
// member the new message omits. After a refusal m holds the zero value (row
// G16).
func Decode(data []byte, m Message) error {
	target := reflect.ValueOf(m).Elem()
	target.SetZero()
	if err := decodeInto(data, m); err != nil {
		target.SetZero()
		return err
	}
	return nil
}

// decodeInto is Decode's body, run on a zeroed target.
func decodeInto(data []byte, m Message) error {
	if e := prescan(data); e != nil {
		return e
	}
	if err := jsonv2.Unmarshal(data, m, jsonv2.RejectUnknownMembers(true)); err != nil {
		if errors.Is(err, jsonv2.ErrUnknownName) {
			return invalidParams(ReasonUnknownMember, "unknown member")
		}
		return invalidParams(ReasonInvalidValue, "a member has the wrong JSON type")
	}
	if e := presence(jsontext.Value(data), reflect.ValueOf(m).Elem(), ""); e != nil {
		return e
	}
	c := &checker{}
	m.validate(c)
	if c.err != nil {
		return c.err
	}
	return nil
}

// Encode validates m as Decode would and encodes it. Optional members that
// hold their zero value are omitted.
func Encode(m Message) ([]byte, error) {
	c := &checker{}
	m.validate(c)
	if c.err != nil {
		return nil, c.err
	}
	return jsonv2.Marshal(m, jsonv2.Deterministic(true))
}

// prescan reads every token once. jsontext's defaults already refuse
// duplicate names and invalid UTF-8; the scan adds the depth limit, the
// refusal of null, and exactly one top-level object.
func prescan(data []byte) *Error {
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	first, done := true, false
	for {
		tok, err := dec.ReadToken()
		if errors.Is(err, io.EOF) {
			if first {
				return invalidParams(ReasonMalformed, "no JSON value")
			}
			return nil
		}
		if err != nil {
			if errors.Is(err, jsontext.ErrDuplicateName) {
				return invalidParams(ReasonDuplicateMember, "duplicate member name")
			}
			return invalidParams(ReasonMalformed, "not valid JSON")
		}
		if done {
			return invalidParams(ReasonMalformed, "more than one JSON value")
		}
		if first && tok.Kind() != '{' {
			return invalidParams(ReasonMalformed, "not a JSON object")
		}
		first = false
		if dec.StackDepth() == 0 {
			done = true
		}
		if dec.StackDepth() > maxDepth {
			e := invalidParams(ReasonDepth, "nesting deeper than 32")
			e.Data.Limit = maxDepth
			return e
		}
		if tok.Kind() == 'n' {
			return invalidParams(ReasonNull, "null member")
		}
	}
}

// presence walks the decoded value beside its JSON: every member whose tag
// has no omitzero must be present, and a present omitzero member must not be
// empty (BeginParams.size, a pointer, may be 0). Unknown members are
// json/v2's to refuse, not this walk's.
func presence(raw jsontext.Value, v reflect.Value, path string) *Error {
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Struct:
		var members map[string]jsontext.Value
		if err := jsonv2.Unmarshal(raw, &members); err != nil {
			return invalidParams(ReasonInvalidValue, memberPath(path, "")+"not an object")
		}
		t := v.Type()
		for i := range t.NumField() {
			f := t.Field(i)
			name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
			if !f.IsExported() || name == "" {
				continue
			}
			optional := strings.Contains(opts, "omitzero")
			mraw, present := members[name]
			switch {
			case !present && !optional:
				return invalidParams(ReasonMissingMember, memberPath(path, name)+"missing")
			case !present:
				continue
			case optional && f.Type.Kind() != reflect.Pointer && isEmpty(v.Field(i)):
				return invalidParams(ReasonInvalidValue, memberPath(path, name)+"present but empty")
			}
			if e := presence(mraw, v.Field(i), joinPath(path, name)); e != nil {
				return e
			}
		}
	case reflect.Slice:
		var elems []jsontext.Value
		if err := jsonv2.Unmarshal(raw, &elems); err != nil {
			return invalidParams(ReasonInvalidValue, memberPath(path, "")+"not an array")
		}
		for i := range min(len(elems), v.Len()) {
			if e := presence(elems[i], v.Index(i), path); e != nil {
				return e
			}
		}
	}
	return nil
}

func isEmpty(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Slice, reflect.Map, reflect.String:
		return v.Len() == 0
	}
	return v.IsZero()
}

func joinPath(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

// memberPath renders "a.b: " for a message, or "" at the top level.
func memberPath(path, name string) string {
	p := joinPath(path, name)
	if p == "" {
		return ""
	}
	return p + ": "
}
