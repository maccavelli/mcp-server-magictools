package wire

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// paramTypes are the request params DTOs, in a fixed order the fuzzer's
// selector byte indexes.
func paramTypes() []string {
	return []string{"HelloParams", "AuthParams", "BeginParams", "WriteParams", "StatusParams",
		"CommitParams", "AbortParams", "StatParams", "ReadParams", "ReleaseParams"}
}

// FuzzWireParams: Decode never panics; a refusal is always -32602 with a
// reason and a bounded message; anything Decode accepts, Encode writes, and
// Decode accepts again as an equal value.
func FuzzWireParams(f *testing.F) {
	types := paramTypes()
	for _, kind := range []string{"valid", "invalid"} {
		for _, fx := range readFixtures(f, kind) {
			for i, n := range types {
				if n == fx.typ {
					f.Add(uint8(i), fx.data)
				}
			}
		}
	}
	f.Fuzz(func(t *testing.T, sel uint8, data []byte) {
		typ := types[int(sel)%len(types)]
		m := newMessage(typ)
		err := Decode(data, m)
		if err != nil {
			var we *Error
			if !errors.As(err, &we) || we.Code != CodeInvalidParams || we.Data == nil || we.Data.Reason == "" {
				t.Fatalf("%s: refusal %v is not -32602 with a reason", typ, err)
			}
			if len(we.Message) > MaxMessageBytes || !strings.HasPrefix(we.Message, "invalid params: ") {
				t.Fatalf("%s: message %q", typ, we.Message)
			}
			return
		}
		out, err := Encode(m)
		if err != nil {
			t.Fatalf("%s: Encode of a decoded value: %v", typ, err)
		}
		m2 := newMessage(typ)
		if err := Decode(out, m2); err != nil {
			t.Fatalf("%s: Decode(Encode) = %v for %s", typ, err, out)
		}
		if !reflect.DeepEqual(m, m2) {
			t.Fatalf("%s: round trip changed the value: %+v != %+v", typ, m, m2)
		}
	})
}
