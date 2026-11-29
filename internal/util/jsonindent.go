package util

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
)

// MarshalIndent renders v with two-space indentation, byte-identical
// to v1 json.MarshalIndent(v, "", "  "). Record 0023: the v2 engine
// carries the standard library's own v1 semantics option set
// (json.DefaultOptionsV1 — deterministic ordering, nil-as-null,
// HTML/JS escaping, legacy method-call semantics), so indented
// artifacts keep their exact shape. TestMarshalIndentV2_ByteIdentical
// pins this against goldens captured from v1 before the swap.
func MarshalIndent(v any) ([]byte, error) {
	return jsonv2.Marshal(v, json.DefaultOptionsV1(), jsontext.WithIndent("  "))
}
