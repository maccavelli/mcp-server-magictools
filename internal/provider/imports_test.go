package provider

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoMcplibProviderImports is MADR 0019's import gate: after the SDK
// adoption, no Go file under cmd/ or internal/ may import mcplib's provider,
// wizard or logging packages. Root mcplib (the MCP runtime) is deliberately
// not covered here — its replacement is a separate, gated decision.
func TestNoMcplibProviderImports(t *testing.T) {
	forbidden := []string{
		"github.com/maccavelli/mcplib/llmprovider",
		"github.com/maccavelli/mcplib/wizard",
		"github.com/maccavelli/mcplib/logging",
	}
	repoRoot := filepath.Join("..", "..")
	for _, dir := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, dir), func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "forks" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, src, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, imp := range f.Imports {
				p := strings.Trim(imp.Path.Value, `"`)
				for _, bad := range forbidden {
					if p == bad || strings.HasPrefix(p, bad+"/") {
						t.Errorf("%s imports %s; the SDK adoption (MADR 0019) forbids it", path, p)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
