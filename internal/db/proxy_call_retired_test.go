package db

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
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
	files, err := walkProductionGoFiles(root, []string{"cmd", "internal"}, nil, func(path string) error {
		return reportRetiredProxyCall(t, root, path)
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("walked no Go files; the module root is wrong")
	}
}

// walkProductionGoFiles visits every non-test Go file under root/dirs and
// returns how many it visited. An entry that vanishes during the walk, such as
// a scratch directory another package's test deletes, is skipped (0037 row W2);
// every other error stops the walk. onEntry, when non-nil, runs before each
// entry is handled; it is the seam the vanished-entry test uses.
func walkProductionGoFiles(root string, dirs []string, onEntry func(path string), visit func(path string) error) (int, error) {
	var files int
	for _, dir := range dirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
			if onEntry != nil {
				onEntry(path)
			}
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					return nil
				}
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			files++
			return visit(path)
		})
		if err != nil {
			return files, err
		}
	}
	return files, nil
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
