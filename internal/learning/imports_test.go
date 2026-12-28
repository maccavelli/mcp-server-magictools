package learning

// D1 of 0057-MADR-tool-call-learning-intelligence.md: the package imports, inside this module, only the five
// packages the row allows, and nothing outside the standard library.

import (
	"bufio"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// d1Allowed are the module-relative packages a non-test file may import (D1 as amended 2026-12-24).
var d1Allowed = []string{
	"internal/db",
	"internal/vector",
	"internal/telemetry",
	"internal/config",
	"internal/intelligence",
}

// modulePath reads the module path from the go.mod two directories up.
func modulePath(t *testing.T) string {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "module "); ok {
			return strings.TrimSpace(rest)
		}
	}
	t.Fatal("go.mod names no module")
	return ""
}

// packageSources reads every non-test .go file of this directory, whatever its build constraint.
func packageSources(t *testing.T) map[string][]byte {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = data
	}
	return files
}

// importViolations lists, sorted, each import of files that D1 refuses: a package of module outside d1Allowed, or
// a module outside the standard library.
func importViolations(module string, files map[string][]byte) ([]string, error) {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	fset := token.NewFileSet()
	var out []string
	for _, name := range names {
		f, err := parser.ParseFile(fset, name, files[name], parser.ImportsOnly)
		if err != nil {
			return nil, err
		}
		for _, imp := range f.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return nil, err
			}
			switch {
			case path == module || strings.HasPrefix(path, module+"/"):
				if rel := strings.TrimPrefix(path, module+"/"); !slices.Contains(d1Allowed, rel) {
					out = append(out, fmt.Sprintf("%s imports %s: not one of %s", name, path, strings.Join(d1Allowed, ", ")))
				}
			case !standardLibrary(path):
				out = append(out, fmt.Sprintf("%s imports %s: a module outside the standard library", name, path))
			}
		}
	}
	return out, nil
}

// standardLibrary reports whether path is a standard-library import path: its first element has no dot.
func standardLibrary(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

// TestLearningImportsAllowlist runs the D1 check on this package's non-test files (no violation) and on synthetic
// files, two-sided: an import of internal/handler or of a third-party module is refused, one of
// internal/intelligence or of the standard library is allowed.
func TestLearningImportsAllowlist(t *testing.T) {
	module := modulePath(t)
	files := packageSources(t)
	for _, want := range []string{"doc.go", "clock.go", "gate.go"} {
		if _, ok := files[want]; !ok {
			t.Errorf("FAIL the scan did not read %s: the check would pass vacuously", want)
		}
	}
	got, err := importViolations(module, files)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range got {
		t.Errorf("FAIL [D1] %s", v)
	}

	cases := []struct {
		name    string
		imports string
		refused bool
	}{
		{"internal/handler", `_ "` + module + `/internal/handler"`, true},
		{"internal/handler aliased", `h "` + module + `/internal/handler"`, true},
		{"internal/configtest", `_ "` + module + `/internal/configtest"`, true},
		{"the module root", `_ "` + module + `"`, true},
		{"third-party module", `_ "github.com/spf13/viper"`, true},
		{"golang.org/x module", `_ "golang.org/x/sync/singleflight"`, true},
		{"internal/intelligence", `_ "` + module + `/internal/intelligence"`, false},
		{"internal/db", `_ "` + module + `/internal/db"`, false},
		{"internal/vector", `_ "` + module + `/internal/vector"`, false},
		{"internal/telemetry", `_ "` + module + `/internal/telemetry"`, false},
		{"internal/config", `_ "` + module + `/internal/config"`, false},
		{"standard library", `_ "encoding/json"`, false},
	}
	for _, tc := range cases {
		src := fmt.Sprintf("package learning\n\nimport (\n\t%s\n)\n", tc.imports)
		v, err := importViolations(module, map[string][]byte{"synthetic.go": []byte(src)})
		if err != nil {
			t.Errorf("FAIL %s: %v", tc.name, err)
			continue
		}
		if refused := len(v) > 0; refused != tc.refused {
			t.Errorf("FAIL [D1] %s: refused = %v (%v), want %v", tc.name, refused, v, tc.refused)
		}
	}
}
