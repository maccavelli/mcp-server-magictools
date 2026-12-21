package wire

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

// fixtureDir holds the shared wire fixtures (MADR section 8), one instance
// per file, named <Type>.<case>.json under valid/ and invalid/. An invalid
// fixture whose case starts with "syntax-" is refused below the JSON value
// model (a duplicate member, invalid UTF-8), which a schema validator never
// sees; one whose case starts with "runtime-" breaks a rule only the runtime
// checks (section 8: byte lengths, base64 padding and length, calendar
// dates, the annotation total). Only Decode is held to either.
const fixtureDir = "../hfsctest/testdata/wire"

func newMessage(name string) Message {
	switch name {
	case "HelloParams":
		return &HelloParams{}
	case "HelloResult":
		return &HelloResult{}
	case "AuthParams":
		return &AuthParams{}
	case "AuthResult":
		return &AuthResult{}
	case "Limits":
		return &Limits{}
	case "BeginParams":
		return &BeginParams{}
	case "BeginResult":
		return &BeginResult{}
	case "WriteParams":
		return &WriteParams{}
	case "WriteResult":
		return &WriteResult{}
	case "StatusParams":
		return &StatusParams{}
	case "StatusResult":
		return &StatusResult{}
	case "CommitParams":
		return &CommitParams{}
	case "CommitResult":
		return &CommitResult{}
	case "AbortParams":
		return &AbortParams{}
	case "AbortResult":
		return &AbortResult{}
	case "StatParams":
		return &StatParams{}
	case "ReleaseParams":
		return &ReleaseParams{}
	case "StatResult":
		return &StatResult{}
	case "ReadParams":
		return &ReadParams{}
	case "ReadResult":
		return &ReadResult{}
	case "ReleaseResult":
		return &ReleaseResult{}
	case "WireDescriptor":
		return &WireDescriptor{}
	case "WireReceipt":
		return &WireReceipt{}
	}
	return nil
}

type fixture struct {
	typ, name string
	data      []byte
}

func readFixtures(t testing.TB, kind string) []fixture {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(fixtureDir, kind, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	var out []fixture
	for _, f := range files {
		base := strings.TrimSuffix(filepath.Base(f), ".json")
		typ, name, ok := strings.Cut(base, ".")
		if !ok || newMessage(typ) == nil {
			t.Fatalf("%s: the name is not <Type>.<case>.json for a wire type", f)
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, fixture{typ, name, b})
	}
	return out
}

func resolved(t *testing.T, typ string) *jsonschema.Resolved {
	t.Helper()
	b, err := Schema(typ)
	if err != nil {
		t.Fatalf("%s: %v", typ, err)
	}
	var s jsonschema.Schema
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatalf("%s: %v", typ, err)
	}
	r, err := s.Resolve(nil)
	if err != nil {
		t.Fatalf("%s: resolve: %v", typ, err)
	}
	return r
}

// TestWireFixtures: every valid fixture is accepted by Decode and by its
// embedded schema, and round-trips through Encode; every invalid fixture is
// refused by Decode with -32602 and, unless it is a syntax case, by its
// schema too, so the schemas and the runtime checks agree on them.
func TestWireFixtures(t *testing.T) {
	valid := readFixtures(t, "valid")
	invalid := readFixtures(t, "invalid")
	if len(valid) == 0 || len(invalid) == 0 {
		t.Fatalf("fixtures: %d valid, %d invalid; want both", len(valid), len(invalid))
	}
	seen := map[string]bool{}
	for _, f := range valid {
		seen[f.typ] = true
		t.Run("valid/"+f.typ+"."+f.name, func(t *testing.T) {
			m := newMessage(f.typ)
			if err := Decode(f.data, m); err != nil {
				t.Fatalf("Decode: %v", err)
			}
			out, err := Encode(m)
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if err := Decode(out, newMessage(f.typ)); err != nil {
				t.Fatalf("Decode(Encode): %v", err)
			}
			var inst any
			if err := json.Unmarshal(f.data, &inst); err != nil {
				t.Fatal(err)
			}
			if err := resolved(t, f.typ).Validate(inst); err != nil {
				t.Fatalf("schema refused a valid fixture: %v", err)
			}
		})
	}
	for _, n := range SchemaNames() {
		if !seen[n] {
			t.Errorf("no valid fixture for %s", n)
		}
	}
	for _, f := range invalid {
		t.Run("invalid/"+f.typ+"."+f.name, func(t *testing.T) {
			err := Decode(f.data, newMessage(f.typ))
			if err == nil {
				t.Fatal("Decode accepted an invalid fixture")
			}
			if we := (*Error)(nil); !errors.As(err, &we) || we.Code != CodeInvalidParams {
				t.Fatalf("Decode error %v, want -32602", err)
			}
			if strings.HasPrefix(f.name, "syntax-") || strings.HasPrefix(f.name, "runtime-") {
				return
			}
			var inst any
			if err := json.Unmarshal(f.data, &inst); err != nil {
				t.Fatalf("not a JSON value; name it syntax-: %v", err)
			}
			if err := resolved(t, f.typ).Validate(inst); err == nil {
				t.Fatal("schema accepted an invalid fixture")
			}
		})
	}
}
