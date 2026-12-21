package wire

import (
	"embed"
	"errors"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// SchemaIDBase is the prefix of every schema's $id (section 8); a schema's
// $id is SchemaIDBase + <Type> + ".json".
const SchemaIDBase = "https://github.com/maccavelli/mcp-server-magictools/fleet/hfsc/schema/1/"

// ErrNoSchema means no embedded schema has the requested name.
var ErrNoSchema = errors.New("wire: no such schema")

// schemas are the generated JSON Schema 2020-12 documents, one per DTO.
//
//go:embed schema/*.json
var schemas embed.FS

// Schema returns the embedded schema of one DTO, by its Go type name.
func Schema(name string) ([]byte, error) {
	if name == "" || strings.ContainsAny(name, `/\.`) {
		return nil, ErrNoSchema
	}
	b, err := schemas.ReadFile(path.Join("schema", name+".json"))
	if err != nil {
		return nil, ErrNoSchema
	}
	return b, nil
}

// SchemaNames lists the embedded schemas' type names, sorted.
func SchemaNames() []string {
	entries, err := fs.ReadDir(schemas, "schema")
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if n, ok := strings.CutSuffix(e.Name(), ".json"); ok {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}
