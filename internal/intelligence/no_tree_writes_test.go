package intelligence

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// 0037 row W3: no test in this package gives NewStore a literal, relative
// path. Such a path creates a database directory inside the source tree, and
// the walk in internal/db sees it appear and vanish while go test runs both
// packages in parallel. A test uses t.TempDir().
func TestNoTestOpensStoreInSourceTree(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no test files found: %v", err)
	}
	for _, name := range files {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			literals := map[string]bool{}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.AssignStmt:
					for i, rhs := range node.Rhs {
						if i >= len(node.Lhs) {
							break
						}
						id, isID := node.Lhs[i].(*ast.Ident)
						if lit, isLit := rhs.(*ast.BasicLit); isID && isLit && lit.Kind == token.STRING {
							literals[id.Name] = true
						}
					}
				case *ast.CallExpr:
					sel, ok := node.Fun.(*ast.SelectorExpr)
					if !ok || sel.Sel.Name != "NewStore" || len(node.Args) == 0 {
						return true
					}
					switch arg := node.Args[0].(type) {
					case *ast.BasicLit:
						t.Errorf("%s:%d: NewStore with literal path %s", name, fset.Position(arg.Pos()).Line, arg.Value)
					case *ast.Ident:
						if literals[arg.Name] {
							t.Errorf("%s:%d: NewStore with %s, assigned from a string literal", name, fset.Position(arg.Pos()).Line, arg.Name)
						}
					}
				}
				return true
			})
		}
	}
}
