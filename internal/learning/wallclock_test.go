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
	"testing"
)

// bannedTimeFuncs are the package time functions that read the wall clock or arm a real timer.
var bannedTimeFuncs = []string{"Now", "Since", "Until", "After", "AfterFunc", "Tick", "NewTimer", "NewTicker"}

// bannedImports are the global random sources.
var bannedImports = []string{"math/rand", "math/rand/v2", "crypto/rand"}

// wallClockViolations lists, sorted, each use in files of a banned time function (through any name the file gives
// package time, or a dot import of it) and each banned import.
func wallClockViolations(files map[string][]byte) ([]string, error) {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	fset := token.NewFileSet()
	var out []string
	for _, name := range names {
		f, err := parser.ParseFile(fset, name, files[name], 0)
		if err != nil {
			return nil, err
		}
		timeNames := map[string]bool{}
		for _, imp := range f.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return nil, err
			}
			pos := fset.Position(imp.Pos())
			if slices.Contains(bannedImports, path) {
				out = append(out, fmt.Sprintf("%s imports %s, a global random source", pos, path))
			}
			if path != "time" {
				continue
			}
			switch {
			case imp.Name == nil:
				timeNames["time"] = true
			case imp.Name.Name == ".":
				out = append(out, fmt.Sprintf("%s dot-imports time, so its wall-clock functions cannot be told apart", pos))
			case imp.Name.Name != "_":
				timeNames[imp.Name.Name] = true
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); ok && timeNames[pkg.Name] && slices.Contains(bannedTimeFuncs, sel.Sel.Name) {
				out = append(out, fmt.Sprintf("%s uses time.%s, the wall clock", fset.Position(sel.Pos()), sel.Sel.Name))
			}
			return true
		})
	}
	return out, nil
}

// TestNoWallClockInLearning runs the D36(c) scan on this package's non-test files (no violation) and on synthetic
// files: each banned function, an aliased time import, a dot import and each banned import are refused; time's
// types and pure functions, and an injected clock's Now, are allowed.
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
