package db

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestProxyCallHistoryWriterRetired fails when production code under cmd/ or
// internal/ still names the retired proxy-call history writer or builds a
// proxy:call: key. A walk that finds no Go file fails instead of passing empty.
func TestProxyCallHistoryWriterRetired(t *testing.T) {
	root := moduleRootFromTest(t)
	var files int
	for _, dir := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			files++
			return reportRetiredProxyCall(t, root, path)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if files == 0 {
		t.Fatal("walked no Go files; the module root is wrong")
	}
}

func moduleRootFromTest(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("module root: %v", err)
	}
	return root
}

func reportRetiredProxyCall(t *testing.T, root, path string) error {
	t.Helper()
	src, err := os.ReadFile(path) //nolint:gosec // path is a Go file under the module's cmd/ or internal/
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return err
	}
	rel = filepath.ToSlash(rel)
	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.BasicLit:
			if node.Kind == token.STRING && strings.Contains(node.Value, "proxy:call:") {
				t.Errorf("%s:%d: string literal contains proxy:call:", rel, fset.Position(node.Pos()).Line)
			}
		case *ast.Ident:
			if node.Name == "FlushProxyCall" || node.Name == "ProxyCallRecord" {
				t.Errorf("%s:%d: identifier %s", rel, fset.Position(node.Pos()).Line, node.Name)
			}
		}
		return true
	})
	return nil
}
