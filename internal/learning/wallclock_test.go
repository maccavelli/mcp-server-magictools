package learning

// D36(c) of 0057-MADR-tool-call-learning-intelligence.md: no non-test file of the package reads the wall clock or
// imports a global random source; the clock, the ticker and any random reader are injected.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// bannedFuncs are, by import path, the functions that read the wall clock, sleep on it or arm a real timer: package
// time's, and package context's deadline constructors (they start a timer).
var bannedFuncs = map[string][]string{
	"time":    {"Now", "Since", "Until", "After", "AfterFunc", "Tick", "NewTimer", "NewTicker", "Sleep"},
	"context": {"WithTimeout", "WithDeadline", "WithTimeoutCause", "WithDeadlineCause"},
}

// bannedImports are the global random sources (maphash's MakeSeed draws one).
var bannedImports = []string{"math/rand", "math/rand/v2", "crypto/rand", "hash/maphash"}

// wallClockViolations lists, sorted, each use in files of a banned function (through any name the file gives
// package time or package context, or a dot import of either), each banned import, and each //go:linkname
// directive (it reaches the runtime's clock without importing it).
func wallClockViolations(files map[string][]byte) ([]string, error) {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	fset := token.NewFileSet()
	var out []string
	for _, name := range names {
		f, err := parser.ParseFile(fset, name, files[name], parser.ParseComments)
		if err != nil {
			return nil, err
		}
		// pkgNames maps each name the file gives a package with banned functions to its import path.
		pkgNames := map[string]string{}
		for _, imp := range f.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return nil, err
			}
			pos := fset.Position(imp.Pos())
			if slices.Contains(bannedImports, path) {
				out = append(out, fmt.Sprintf("%s imports %s, a global random source", pos, path))
			}
			if _, ok := bannedFuncs[path]; !ok {
				continue
			}
			switch {
			case imp.Name == nil:
				pkgNames[path] = path
			case imp.Name.Name == ".":
				out = append(out, fmt.Sprintf("%s dot-imports %s, so its wall-clock functions cannot be told apart", pos, path))
			case imp.Name.Name != "_":
				pkgNames[imp.Name.Name] = path
			}
		}
		for _, group := range f.Comments {
			for _, c := range group.List {
				if strings.HasPrefix(c.Text, "//go:linkname") {
					out = append(out, fmt.Sprintf("%s has a //go:linkname directive, which reaches the runtime clock unseen", fset.Position(c.Pos())))
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); ok {
				if path, ok := pkgNames[pkg.Name]; ok && slices.Contains(bannedFuncs[path], sel.Sel.Name) {
					out = append(out, fmt.Sprintf("%s uses %s.%s, the wall clock or a real timer", fset.Position(sel.Pos()), path, sel.Sel.Name))
				}
			}
			return true
		})
	}
	return out, nil
}

// TestNoWallClockInLearning runs the D36(c) scan on this package's non-test files (no violation) and on synthetic
// files: each banned function, an aliased time or context import, a dot import of either, each banned import and a
// //go:linkname directive are refused; time's types and pure functions, context's non-timer functions, and an
// injected clock's Now, are allowed.
func TestNoWallClockInLearning(t *testing.T) {
	files := packageSources(t)
	if _, ok := files["clock.go"]; !ok {
		t.Fatal("FAIL the scan did not read clock.go: the check would pass vacuously")
	}
	got, err := wallClockViolations(files)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range got {
		t.Errorf("FAIL [D36] %s", v)
	}

	cases := []struct {
		name    string
		src     string
		refused bool
	}{
		{"time.Now", "import \"time\"\n\nvar _ = time.Now()\n", true},
		{"time.Since", "import \"time\"\n\nfunc f(t time.Time) time.Duration { return time.Since(t) }\n", true},
		{"time.Until", "import \"time\"\n\nfunc f(t time.Time) time.Duration { return time.Until(t) }\n", true},
		{"time.After", "import \"time\"\n\nvar _ = time.After(1)\n", true},
		{"time.AfterFunc", "import \"time\"\n\nvar _ = time.AfterFunc(1, func() {})\n", true},
		{"time.Tick", "import \"time\"\n\nvar _ = time.Tick(1)\n", true},
		{"time.NewTimer", "import \"time\"\n\nvar _ = time.NewTimer(1)\n", true},
		{"time.NewTicker", "import \"time\"\n\nvar _ = time.NewTicker(1)\n", true},
		{"time.Now as a value", "import \"time\"\n\nvar now = time.Now\n", true},
		{"aliased time import", "import wall \"time\"\n\nvar _ = wall.Now()\n", true},
		{"dot import of time", "import . \"time\"\n\nvar _ = Now()\n", true},
		{"time.Sleep", "import \"time\"\n\nfunc f() { time.Sleep(1) }\n", true},
		{"context.WithTimeout", "import \"context\"\n\nvar _, _ = context.WithTimeout(context.Background(), 1)\n", true},
		{"context.WithDeadline", "import (\n\t\"context\"\n\t\"time\"\n)\n\nvar _, _ = context.WithDeadline(context.Background(), time.Unix(0, 0))\n", true},
		{"context.WithTimeoutCause", "import \"context\"\n\nvar _, _ = context.WithTimeoutCause(context.Background(), 1, nil)\n", true},
		{"context.WithDeadlineCause", "import (\n\t\"context\"\n\t\"time\"\n)\n\nvar _, _ = context.WithDeadlineCause(context.Background(), time.Unix(0, 0), nil)\n", true},
		{"aliased context import", "import ctx \"context\"\n\nvar _, _ = ctx.WithTimeout(ctx.Background(), 1)\n", true},
		{"dot import of context", "import . \"context\"\n\nvar _, _ = WithTimeout(Background(), 1)\n", true},
		{"hash/maphash", "import \"hash/maphash\"\n\nvar _ = maphash.MakeSeed()\n", true},
		{"go:linkname", "import _ \"unsafe\"\n\n//go:linkname now time.now\nfunc now() (int64, int32, int64)\n", true},
		{"context without a timer", "import \"context\"\n\nfunc f(c context.Context) (context.Context, context.CancelFunc) { return context.WithCancel(c) }\n", false},
		{"a go:linkname word in a string", "var _ = \"//go:linkname\"\n", false},
		{"math/rand", "import \"math/rand\"\n\nvar _ = rand.Int()\n", true},
		{"math/rand/v2", "import \"math/rand/v2\"\n\nvar _ = rand.Int()\n", true},
		{"crypto/rand", "import \"crypto/rand\"\n\nvar _ = rand.Reader\n", true},
		{"time types and pure functions", "import \"time\"\n\nvar _ time.Duration = time.Second\nvar _ = time.Unix(0, 0)\nvar _ time.Ticker\n", false},
		{"an injected clock", "import \"time\"\n\ntype clock interface{ Now() time.Time }\n\nfunc f(c clock) time.Time { return c.Now() }\n", false},
		{"a time word in a comment or string", "// time.Now is banned\nvar _ = \"time.Now\"\n", false},
	}
	for _, tc := range cases {
		src := "package learning\n\n" + tc.src
		v, err := wallClockViolations(map[string][]byte{"synthetic.go": []byte(src)})
		if err != nil {
			t.Errorf("FAIL %s: %v", tc.name, err)
			continue
		}
		if refused := len(v) > 0; refused != tc.refused {
			t.Errorf("FAIL [D36] %s: refused = %v (%v), want %v", tc.name, refused, v, tc.refused)
		}
	}
}
