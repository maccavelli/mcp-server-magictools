package schema

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// maxFuzzVectors bounds the vectors checked per accepted document, so one
// execution stays short.
const maxFuzzVectors = 64

// FuzzCatalog is Confirmation's catalog fuzz target (0046-PLAN rows-to-tests
// map, CS1): whatever the bytes, Parse never panics and refuses with an
// *Error that says why. A document it accepts is within row S17's
// construction bound, parses again from its kept bytes to the same bound, and
// every vector the generator builds from it is judged by jsonschema-go and
// the reference model as it was built (rows S13, S23).
func FuzzCatalog(f *testing.F) {
	// Four strings at the dialect's 1,024-byte maxLength encode, at six bytes
	// a character, over the 16 KiB record bound: a seed Parse must refuse.
	var wide []string
	for i := range 4 {
		wide = append(wide, fmt.Sprintf(`"s%d":{"type":"string","maxLength":1024}`, i))
	}
	for _, s := range []string{
		doc(okProps, `"required":["tool","outcome"]`),
		unionDoc(goodFacets),
		doc(strings.Join(wide, ",")),
		doc(`"t":{"type":"string","maxLength":30,"format":"date-time","pattern":"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z$"}`),
		doc(okProps, `"$ref":"#/x"`),
		`{}`, `null`, `[]`, ``, `{"type":"object"}`,
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		d, err := Parse(b, opts)
		if err != nil {
			var e *Error
			if !errors.As(err, &e) || e.Msg == "" {
				t.Fatalf("FAIL refusal %v is not an *Error with a reason", err)
			}
			return
		}
		if d.MaxEncoded > opts.MaxRecordBytes {
			t.Fatalf("FAIL accepted a document whose event encodes to %d bytes, over %d (row S17): %q", d.MaxEncoded, opts.MaxRecordBytes, b)
		}
		again, err := Parse(d.Raw, opts)
		if err != nil || again.MaxEncoded != d.MaxEncoded {
			t.Fatalf("FAIL the kept document does not parse to the same bound: %v (%q)", err, b)
		}
		for i, v := range Vectors(d) {
			if i == maxFuzzVectors {
				break
			}
			if failure := CheckVector(d, v); failure != "" {
				t.Fatalf("FAIL vector %s: %s (document %q)", v.Name, failure, b)
			}
		}
	})
}
