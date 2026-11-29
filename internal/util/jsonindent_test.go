package util

import (
	"encoding/json"
	"strconv"
	"testing"
)

// Record 0023 J0: byte-comparison fixtures captured from v1
// json.MarshalIndent before the jsonv2 helper lands. J1's
// TestMarshalIndentV2_ByteIdentical compares the helper against these
// exact bytes. Do not regenerate them from the helper.

type indentFixtureStruct struct {
	Name  string `json:"name"`
	Count int    `json:"count,omitempty,omitzero"`
	Note  string `json:"note,omitempty,omitzero"`
}

// indentFixtureMarshaler exercises v1 custom-method call semantics
// (CallMethodsWithLegacySemantics in DefaultOptionsV1).
type indentFixtureMarshaler struct {
	V int
}

func (m indentFixtureMarshaler) MarshalJSON() ([]byte, error) {
	return []byte(`{"wrapped":` + strconv.Itoa(m.V) + `}`), nil
}

// v1IndentGoldens returns the fixture values and the exact bytes v1
// json.MarshalIndent(v, "", "  ") produced for each, captured at HEAD
// f82ea37 on go1.27.4 (record 0023 J0).
func v1IndentGoldens(t *testing.T) []struct {
	name string
	v    any
	want string
} {
	t.Helper()
	var nilMap map[string]string
	var nilSlice []int
	return []struct {
		name string
		v    any
		want string
	}{
		{
			name: "sorted_map",
			v:    map[string]any{"b": 2, "a": 1, "c": 3},
			want: "{\n  \"a\": 1,\n  \"b\": 2,\n  \"c\": 3\n}",
		},
		{
			name: "nested",
			v:    map[string]any{"outer": map[string]any{"k": "v"}, "list": []int{1, 2}},
			want: "{\n  \"list\": [\n    1,\n    2\n  ],\n  \"outer\": {\n    \"k\": \"v\"\n  }\n}",
		},
		{
			name: "empty_collections",
			v:    map[string]any{"empty": map[string]string{}, "list": []int{}},
			want: "{\n  \"empty\": {},\n  \"list\": []\n}",
		},
		{
			name: "nil_map",
			v:    nilMap,
			want: "null",
		},
		{
			name: "nil_slice",
			v:    nilSlice,
			want: "null",
		},
		{
			name: "struct_omitzero",
			v:    indentFixtureStruct{Name: "x"},
			want: "{\n  \"name\": \"x\"\n}",
		},
		{
			name: "html_sensitive",
			v:    map[string]any{"code": "if a < b && c > d { x = \"<tag>\" }"},
			want: "{\n  \"code\": \"if a \\u003c b \\u0026\\u0026 c \\u003e d { x = \\\"\\u003ctag\\u003e\\\" }\"\n}",
		},
		{
			name: "custom_marshaler",
			v:    map[string]any{"m": indentFixtureMarshaler{V: 7}},
			want: "{\n  \"m\": {\n    \"wrapped\": 7\n  }\n}",
		},
	}
}

// TestV1IndentGoldens pins the fixtures against the v1 encoder itself,
// so a toolchain change that alters v1 output fails here first.
func TestV1IndentGoldens(t *testing.T) {
	for _, f := range v1IndentGoldens(t) {
		t.Run(f.name, func(t *testing.T) {
			got, err := json.MarshalIndent(f.v, "", "  ")
			if err != nil {
				t.Fatalf("v1 MarshalIndent: %v", err)
			}
			if string(got) != f.want {
				t.Fatalf("v1 output drifted from golden\n got: %s\nwant: %s", got, f.want)
			}
		})
	}
}

// TestMarshalIndentV2_ByteIdentical compares the jsonv2 helper against
// the v1 goldens captured in J0 (record 0023 J1 exit gate).
func TestMarshalIndentV2_ByteIdentical(t *testing.T) {
	for _, f := range v1IndentGoldens(t) {
		t.Run(f.name, func(t *testing.T) {
			got, err := MarshalIndent(f.v)
			if err != nil {
				t.Fatalf("MarshalIndent: %v", err)
			}
			if string(got) != f.want {
				t.Fatalf("helper output differs from v1 golden\n got: %s\nwant: %s", got, f.want)
			}
		})
	}
}
