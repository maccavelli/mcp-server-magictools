package wire

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

// SchemaIDBase prefixes every document's $id: a DTO's is SchemaIDBase +
// "<Type>.json", a catalog document's SchemaIDBase + "events/<name>.json" or
// "states/<name>.json" (section 6, "Schema identity").
const SchemaIDBase = "https://github.com/maccavelli/mcp-server-magictools/fleet/cssa/schema/1/"

//go:embed schema/1/*.json schema/1/events/*.json schema/1/states/*.json
var documentsFS embed.FS

// Canonical returns the RFC 8785 (JCS) form of one JSON value, through
// jsontext.Value.Canonicalize: the form of the schema hash, the catalog hash
// and the dedup content hash (section 6; review R39). in is not changed.
// Invalid JSON, a duplicate member name, invalid UTF-8 or trailing data is an
// error.
func Canonical(in []byte) ([]byte, error) {
	v := jsontext.Value(bytes.Clone(in))
	if err := v.Canonicalize(); err != nil {
		return nil, fmt.Errorf("wire: canonical form: %w", err)
	}
	return v, nil
}

// bundle builds the schema bundle once, on first use.
var bundle = sync.OnceValues(buildBundle)

func buildBundle() ([]byte, error) {
	files, err := fs.Glob(documentsFS, "schema/1/*.json")
	if err != nil {
		return nil, err
	}
	members := map[string][]byte{}
	for _, f := range files {
		raw, err := documentsFS.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var head struct {
			ID string `json:"$id"`
		}
		if err := jsonv2.Unmarshal(raw, &head, jsonv2.RejectUnknownMembers(false)); err != nil {
			return nil, fmt.Errorf("wire: %s: %w", f, err)
		}
		if head.ID == "" {
			return nil, fmt.Errorf("wire: %s has no $id", f)
		}
		if _, dup := members[head.ID]; dup {
			return nil, fmt.Errorf("wire: $id %s twice", head.ID)
		}
		members[head.ID] = raw
	}
	ids := make([]string, 0, len(members))
	for id := range members {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var b bytes.Buffer
	enc := jsontext.NewEncoder(&b)
	if err := enc.WriteToken(jsontext.BeginObject); err != nil {
		return nil, err
	}
	for _, id := range ids {
		if err := enc.WriteToken(jsontext.String(id)); err != nil {
			return nil, err
		}
		if err := enc.WriteValue(members[id]); err != nil {
			return nil, fmt.Errorf("wire: %s: %w", id, err)
		}
	}
	if err := enc.WriteToken(jsontext.EndObject); err != nil {
		return nil, err
	}
	return Canonical(b.Bytes())
}

// SchemaBundle returns the schema bundle in canonical form: one JSON object
// whose members are the embedded DTO documents, keyed by their $id.
func SchemaBundle() ([]byte, error) {
	b, err := bundle()
	if err != nil {
		return nil, err
	}
	return bytes.Clone(b), nil
}

// SchemaHash returns the lowercase hex SHA-256 of the canonical schema
// bundle: the schemaHash a hello offers (A.4, A.9).
func SchemaHash() (string, error) {
	b, err := bundle()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// FleetEventSchemas returns the committed fleet event documents (A.8, 0047
// A.4) as catalog schemas, sorted by ID.
func FleetEventSchemas() ([]cssa.Schema, error) { return catalogSchemas("events") }

// FleetStateSchemas returns the committed fleet state documents (A.8) as
// catalog schemas, sorted by ID.
func FleetStateSchemas() ([]cssa.Schema, error) { return catalogSchemas("states") }

func catalogSchemas(kind string) ([]cssa.Schema, error) {
	files, err := fs.Glob(documentsFS, "schema/1/"+kind+"/*.json")
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	out := make([]cssa.Schema, 0, len(files))
	for _, f := range files {
		raw, err := documentsFS.ReadFile(f)
		if err != nil {
			return nil, err
		}
		out = append(out, cssa.Schema{ID: cssa.SchemaID(strings.TrimSuffix(path.Base(f), ".json")), Document: raw})
	}
	return out, nil
}
