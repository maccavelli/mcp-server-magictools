package handler

// Gates for docs/decisions/0062-MADR-remove-recall-from-magictools.md: static scans of the root module's own files.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const mcplibPath = "github.com/maccavelli/mcplib"

// s4McplibUses is every root file that may import mcplib after 0062, with the mcplib names each may use: exactly
// 0053's S4 rows (R7, R9, R10 and the io_test.go helpers), MADR row RC32.
var s4McplibUses = map[string][]string{
	"cmd/mcp-server-magictools/main.go":       {"NewStdioPipeline"},
	"internal/handler/diagnostic_handlers.go": {"RegisterDiagnosticTool"},
	"internal/client/sync_save_helpers.go":    {"IsOptionalTelemetryField"},
	"internal/logging/buffer.go":              {"NewLogBuffer"},
	"internal/util/io_test.go":                {"NewEOFDetector", "NewAutoFlusher", "NopReadCloser", "NopWriteCloser"},
}

// moduleRoot is the root module's directory: two levels above this package.
func moduleRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil || !strings.HasPrefix(string(data), "module github.com/maccavelli/mcp-server-magictools\n") {
		t.Fatalf("module root %s: go.mod is not the root module's (%v)", root, err)
	}
	return root
}

// skippedDir reports a directory the root scans never enter: another module (fleet/, or any directory with its own
// go.mod), the vendored forks, hidden directories and testdata.
func skippedDir(root, path string, d fs.DirEntry) bool {
	if path == root {
		return false
	}
	name := d.Name()
	if strings.HasPrefix(name, ".") || name == "testdata" {
		return true
	}
	rel := filepath.ToSlash(mustRel(root, path))
	if rel == "fleet" || rel == "internal/forks" {
		return true
	}
	_, err := os.Stat(filepath.Join(path, "go.mod"))
	return err == nil
}

func mustRel(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		panic(err)
	}
	return rel
}

// rootGoFiles parses every Go file of the root module under dir (relative to root), keyed by slash path from root.
func rootGoFiles(t *testing.T, root, dir string) map[string]*ast.File {
	t.Helper()
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	start := filepath.Join(root, filepath.FromSlash(dir))
	err := filepath.WalkDir(start, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skippedDir(root, path, d) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, perr := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if perr != nil {
			return perr
		}
		files[filepath.ToSlash(mustRel(root, path))] = f
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("no Go files under %s", start)
	}
	return files
}

// mcplibFindings lists every mcplib use in one file that S4's rows do not hold.
func mcplibFindings(rel string, f *ast.File) []string {
	var out []string
	allowed, isS4 := s4McplibUses[rel]
	var local []string
	for _, imp := range f.Imports {
		p, _ := strconv.Unquote(imp.Path.Value)
		if p != mcplibPath && !strings.HasPrefix(p, mcplibPath+"/") {
			continue
		}
		if !isS4 {
			out = append(out, rel+": imports "+p+", and it is not one of S4's files")
			continue
		}
		if p != mcplibPath {
			out = append(out, rel+": imports "+p+", S4 holds the root package only")
			continue
		}
		name := "mcplib"
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if name == "_" || name == "." {
			out = append(out, rel+": imports mcplib as "+name)
			continue
		}
		local = append(local, name)
	}
	if len(local) == 0 {
		return out
	}
	ast.Inspect(f, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && slices.Contains(local, id.Name) && !slices.Contains(allowed, sel.Sel.Name) {
			out = append(out, rel+": uses mcplib."+sel.Sel.Name+", not one of S4's names "+strings.Join(allowed, ", "))
		}
		return true
	})
	return out
}

// TestMcplibOnlyInS4Files is G2 (rows RC1, RC32): after 0062, the root's mcplib importers are exactly S4's files, and
// each uses only the mcplib names S4's rows name.
func TestMcplibOnlyInS4Files(t *testing.T) {
	root := moduleRoot(t)
	var findings []string
	for rel, f := range rootGoFiles(t, root, ".") {
		findings = append(findings, mcplibFindings(rel, f)...)
	}
	sort.Strings(findings)
	for _, f := range findings {
		t.Errorf("FAIL [RC32] %s", f)
	}
}

// TestBootDoesNotRetune is G3 (row RC3): no non-test file under cmd/mcp-server-magictools assigns TokenSpendThresh or
// LRULimit; they keep the values internal/config and its watcher set.
func TestBootDoesNotRetune(t *testing.T) {
	root := moduleRoot(t)
	retuned := map[string]bool{"TokenSpendThresh": true, "LRULimit": true}
	var findings []string
	for rel, f := range rootGoFiles(t, root, "cmd/mcp-server-magictools") {
		if strings.HasSuffix(rel, "_test.go") {
			continue
		}
		check := func(e ast.Expr) {
			if sel, ok := e.(*ast.SelectorExpr); ok && retuned[sel.Sel.Name] {
				findings = append(findings, rel+": assigns ."+sel.Sel.Name)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch s := n.(type) {
			case *ast.AssignStmt:
				for _, l := range s.Lhs {
					check(l)
				}
			case *ast.IncDecStmt:
				check(s.X)
			}
			return true
		})
	}
	sort.Strings(findings)
	for _, f := range findings {
		t.Errorf("FAIL [RC3] %s", f)
	}
}
