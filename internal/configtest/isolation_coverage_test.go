package configtest

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// guardedPackages are the module's packages whose code resolves the
// operator's real configuration, data or cache directory: config resolves the
// locations, client writes the sub-servers' stderr logs and the debug log
// there, logging opens the debug log, handler and vector call config.New, and
// the command does all of it (owner ruling 2026-12-27, "Static check + narrow
// guard (Recommended)").
var guardedPackages = []string{
	"internal/config",
	"internal/client",
	"internal/logging",
	"internal/handler",
	"internal/vector",
	"cmd/mcp-server-magictools",
}

// ownIsolation are the packages that reach a guarded package but cannot call
// Isolate, each with its reason; each must still have a TestMain.
var ownIsolation = map[string]string{
	"internal/config": "configtest imports it, so its tests cannot import configtest; internal/config/main_test.go isolates it the same way",
}

// pkgFiles is what the scan keeps of one package directory.
type pkgFiles struct {
	dir       string
	imports   []string // module-relative imports of its non-test files
	testDeps  []string // module-relative imports of its test files
	testFiles []string // file names of its _test.go files
}

// TestEveryReachingPackageIsolates: every package of this module whose test
// binary reaches a guarded package, through its own code, its tests' imports
// or anything they import, has a TestMain that calls configtest.Isolate. The
// package set comes from an import scan of the source tree, not a list, so a
// new package, or a test import that newly reaches one, is covered without an
// edit here. The scan reads every .go file whatever its build constraint (a
// file excluded only by the conventional "ignore" tag aside), so the set is a
// superset of what any one GOOS builds; the TestMain must be in a file built
// on darwin, linux and windows with no tags. The test reads source files
// only, never the cache or configuration directories, live or redirected
// (0056-PLAN deviation 16, pass 5).
func TestEveryReachingPackageIsolates(t *testing.T) {
	root, module, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := scanModule(root, module)
	if err != nil {
		t.Fatal(err)
	}
	reaching := reachingPackages(pkgs, true)
	t.Logf("packages whose tests reach %s: %s", strings.Join(guardedPackages, ", "), strings.Join(reaching, ", "))

	// A scan that finds nothing would pass vacuously: every guarded package
	// that has tests must be in the set. Every guarded package matches itself,
	// though, so that alone does not exercise the import scan: at least one
	// package that is not guarded must be found through the imports. Today every
	// such package imports a guarded one directly, so the transitive step finds
	// nothing the direct scan does not; it is proved on a synthetic module by
	// TestTransitiveStepOnDisk, and the packages it adds here are logged.
	for _, g := range guardedPackages {
		if p, ok := pkgs[g]; ok && len(p.testFiles) > 0 && !slices.Contains(reaching, g) {
			t.Errorf("FAIL the import scan did not find %s, a guarded package with tests: the scan is broken", g)
		}
	}
	if !slices.ContainsFunc(reachingPackages(pkgs, false), func(rel string) bool { return !slices.Contains(guardedPackages, rel) }) {
		t.Errorf("FAIL the import scan found no package that is not itself guarded: the scan is broken")
	}
	if only := transitiveOnly(pkgs); len(only) > 0 {
		t.Logf("found only through the transitive step: %s", strings.Join(only, ", "))
	}

	for _, rel := range reaching {
		p := pkgs[rel]
		file, calls, finishes, err := findTestMain(p, rel == "internal/configtest")
		if err != nil {
			t.Errorf("FAIL %s: %v", rel, err)
			continue
		}
		if reason, ok := ownIsolation[rel]; ok {
			if file == "" {
				t.Errorf("FAIL %s reaches the operator's real configuration and has no TestMain (it isolates itself: %s)", rel, reason)
			}
			continue
		}
		switch {
		case file == "":
			t.Errorf("FAIL %s: its tests reach the operator's real configuration, data or cache, and it has no TestMain calling configtest.Isolate; add a main_test.go as internal/client/main_test.go does", rel)
		case !calls:
			t.Errorf("FAIL %s: its TestMain (%s) does not call configtest.Isolate", rel, file)
		case !finishes:
			t.Errorf("FAIL %s: its TestMain (%s) calls configtest.Isolate but never the guard's Finish: the redirect is never checked and the temporary directory is never removed", rel, file)
		default:
			for _, goos := range []string{"darwin", "linux", "windows"} {
				ok, err := builtOn(goos, filepath.Join(root, filepath.FromSlash(rel)), file)
				if err != nil {
					t.Errorf("FAIL %s: %v", rel, err)
				} else if !ok {
					t.Errorf("FAIL %s: its TestMain (%s) is not built on %s with no tags", rel, file, goos)
				}
			}
		}
	}
}

// moduleRoot walks up from the working directory, the package's own during
// go test, to the directory holding go.mod, and returns it with the module
// path.
func moduleRoot() (root, module string, err error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod")) //nolint:gosec // G304: the repository's own go.mod, read only
		if err == nil {
			for line := range strings.Lines(string(data)) {
				if m, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
					return dir, strings.Trim(strings.TrimSpace(m), `"`), nil
				}
			}
			return "", "", fmt.Errorf("%s has no module line", filepath.Join(dir, "go.mod"))
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", "", errors.New("no go.mod above the working directory")
		}
		dir = parent
	}
}

// scanModule reads the imports of every .go file of the module under root,
// keyed by the module-relative package path ("internal/client"). Directories
// that hold another module, testdata, vendor, and hidden or underscore
// directories are skipped, as the go command skips them.
func scanModule(root, module string) (map[string]*pkgFiles, error) {
	pkgs := map[string]*pkgFiles{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if p != root && (name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
				return filepath.SkipDir
			}
			if p != root {
				if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, parser.ImportsOnly|parser.ParseComments)
		if err != nil {
			return fmt.Errorf("parse %s: %w", p, err)
		}
		if ignored(f) {
			return nil
		}
		relDir, err := filepath.Rel(root, filepath.Dir(p))
		if err != nil {
			return err
		}
		rel := filepath.ToSlash(relDir)
		pf := pkgs[rel]
		if pf == nil {
			pf = &pkgFiles{dir: filepath.Dir(p)}
			pkgs[rel] = pf
		}
		isTest := strings.HasSuffix(p, "_test.go")
		if isTest {
			pf.testFiles = append(pf.testFiles, filepath.Base(p))
		}
		for _, imp := range f.Imports {
			ip, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return fmt.Errorf("%s: import %s: %w", p, imp.Path.Value, err)
			}
			r, ok := strings.CutPrefix(ip, module+"/")
			if !ok {
				continue
			}
			if isTest {
				pf.testDeps = append(pf.testDeps, r)
			} else {
				pf.imports = append(pf.imports, r)
			}
		}
		return nil
	})
	return pkgs, err
}

// ignored reports whether a file is excluded by the conventional
// "//go:build ignore" line, which no build selects.
func ignored(f *ast.File) bool {
	for _, cg := range f.Comments {
		if cg.Pos() >= f.Package {
			break
		}
		for _, c := range cg.List {
			if strings.TrimSpace(c.Text) == "//go:build ignore" {
				return true
			}
		}
	}
	return false
}

// reachingPackages lists, sorted, the packages with tests whose test binary
// contains a guarded package: the package itself, or anything its code or its
// tests import, followed through the imports of the non-test files.
//
// With transitive false the imports of the imported packages are not followed:
// the result is the packages that are guarded or import a guarded package
// directly. The difference between the two sets is what only the transitive
// step finds, which the test requires to be non-empty (pass 6).
func reachingPackages(pkgs map[string]*pkgFiles, transitive bool) []string {
	var out []string
	for rel, p := range pkgs {
		if len(p.testFiles) == 0 {
			continue
		}
		seen := map[string]bool{rel: true}
		queue := append(slices.Clone(p.imports), p.testDeps...)
		for len(queue) > 0 {
			q := queue[0]
			queue = queue[1:]
			if seen[q] {
				continue
			}
			seen[q] = true
			if dep := pkgs[q]; dep != nil && transitive {
				queue = append(queue, dep.imports...)
			}
		}
		for _, g := range guardedPackages {
			if seen[g] {
				out = append(out, rel)
				break
			}
		}
	}
	slices.Sort(out)
	return out
}

// transitiveOnly lists, sorted, the packages that reachingPackages finds with
// the transitive step and not without it.
func transitiveOnly(pkgs map[string]*pkgFiles) []string {
	direct := reachingPackages(pkgs, false)
	var out []string
	for _, rel := range reachingPackages(pkgs, true) {
		if !slices.Contains(direct, rel) {
			out = append(out, rel)
		}
	}
	return out
}

// findTestMain returns the test file of p that declares TestMain, if any,
// whether that TestMain calls configtest.Isolate (Isolate unqualified when
// self is set: configtest's own tests), and whether it calls a Finish method,
// the guard's, directly or deferred.
func findTestMain(p *pkgFiles, self bool) (file string, calls, finishes bool, err error) {
	fset := token.NewFileSet()
	names := slices.Clone(p.testFiles)
	slices.Sort(names)
	for _, name := range names {
		f, err := parser.ParseFile(fset, filepath.Join(p.dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return "", false, false, fmt.Errorf("parse %s: %w", name, err)
		}
		local := ""
		for _, imp := range f.Imports {
			if ip, _ := strconv.Unquote(imp.Path.Value); strings.HasSuffix(ip, "/internal/configtest") {
				local = path.Base(ip)
				if imp.Name != nil {
					local = imp.Name.Name
				}
			}
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != "TestMain" || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch fun := call.Fun.(type) {
				case *ast.SelectorExpr:
					if x, ok := fun.X.(*ast.Ident); ok && local != "" && x.Name == local && fun.Sel.Name == "Isolate" {
						calls = true
					}
					if fun.Sel.Name == "Finish" {
						finishes = true
					}
				case *ast.Ident:
					if self && fun.Name == "Isolate" {
						calls = true
					}
				}
				return true
			})
			return name, calls, finishes, nil
		}
	}
	return "", false, false, nil
}

// builtOn reports whether the file name in dir is built on goos (amd64) with
// no build tags: its name's GOOS suffix and its build constraint both allow
// it.
func builtOn(goos, dir, name string) (bool, error) {
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.BuildTags, ctx.CgoEnabled = goos, "amd64", nil, false
	return ctx.MatchFile(dir, name)
}

// TestTransitiveOnlyPlant: on a synthetic module a package that reaches a
// guarded one only through an intermediate package is in transitiveOnly, and
// one that imports it directly is not; the step is what finds the first
// (pass 6).
func TestTransitiveOnlyPlant(t *testing.T) {
	pkgs := map[string]*pkgFiles{
		"internal/client": {testFiles: []string{"a_test.go"}},
		"mid":             {imports: []string{"internal/client"}},
		"far":             {imports: []string{"mid"}, testFiles: []string{"b_test.go"}},
		"near":            {imports: []string{"internal/client"}, testFiles: []string{"c_test.go"}},
		"unrelated":       {testFiles: []string{"d_test.go"}},
	}
	if got := transitiveOnly(pkgs); !slices.Equal(got, []string{"far"}) {
		t.Errorf("FAIL transitiveOnly = %v, want [far]", got)
	}
	if got := reachingPackages(pkgs, false); slices.Contains(got, "far") {
		t.Errorf("FAIL without the transitive step far is still found: %v", got)
	}
	delete(pkgs, "far")
	if got := transitiveOnly(pkgs); len(got) != 0 {
		t.Errorf("FAIL transitiveOnly = %v with no transitive package, want none", got)
	}
}

// TestTransitiveStepOnDisk: the whole scan, scanModule then reachingPackages,
// on a synthetic module whose package far imports mid, which imports a guarded
// package, finds far only through the transitive step; far then has no
// TestMain, which the main check would report. This is the proof of the step
// the real module cannot give, since each package reaching a guarded one
// there imports it directly (pass 6).
func TestTransitiveStepOnDisk(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"go.mod":                    "module example.com/m\n\ngo 1.22\n",
		"internal/client/client.go": "package client\n",
		"internal/client/c_test.go": "package client\n",
		"mid/mid.go":                "package mid\n\nimport _ \"example.com/m/internal/client\"\n",
		"far/far.go":                "package far\n\nimport _ \"example.com/m/mid\"\n",
		"far/far_test.go":           "package far\n",
	}
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	pkgs, err := scanModule(root, "example.com/m")
	if err != nil {
		t.Fatal(err)
	}
	if got := transitiveOnly(pkgs); !slices.Equal(got, []string{"far"}) {
		t.Errorf("FAIL transitiveOnly on the synthetic module = %v, want [far]", got)
	}
	if got := reachingPackages(pkgs, false); slices.Contains(got, "far") {
		t.Errorf("FAIL the direct scan finds far, which only reaches the guarded package through mid: %v", got)
	}
}

// TestFindTestMainPlants: a TestMain that calls Isolate and Finish is
// accepted; one that never calls Finish is reported as not finishing, whether
// Finish is called directly, deferred or missing (pass 6).
func TestFindTestMainPlants(t *testing.T) {
	const head = "package p\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/m/internal/configtest\"\n)\n\n"
	cases := []struct {
		name, body        string
		wantCalls, wantFn bool
	}{
		{"finish", "func TestMain(m *testing.M) {\n\tg, _ := configtest.Isolate()\n\tos.Exit(g.Finish(m.Run()))\n}\n", true, true},
		{"deferred finish", "func TestMain(m *testing.M) {\n\tg, _ := configtest.Isolate()\n\tdefer g.Finish(0)\n\tos.Exit(m.Run())\n}\n", true, true},
		{"no finish", "func TestMain(m *testing.M) {\n\t_, _ = configtest.Isolate()\n\tos.Exit(m.Run())\n}\n", true, false},
		{"neither", "func TestMain(m *testing.M) {\n\tos.Exit(m.Run())\n}\n", false, false},
	}
	for _, c := range cases {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "main_test.go"), []byte(head+c.body), 0o600); err != nil {
			t.Fatal(err)
		}
		file, calls, finishes, err := findTestMain(&pkgFiles{dir: dir, testFiles: []string{"main_test.go"}}, false)
		if err != nil || file != "main_test.go" || calls != c.wantCalls || finishes != c.wantFn {
			t.Errorf("FAIL %s: findTestMain = %q, calls %v, finishes %v, err %v; want calls %v, finishes %v", c.name, file, calls, finishes, err, c.wantCalls, c.wantFn)
		}
	}
}
