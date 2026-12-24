package cssa_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	fleetModule = "github.com/maccavelli/mcp-server-magictools/fleet"
	cssaPath    = fleetModule + "/cssa"

	// gopsutilModule is the named dependency of rows Y2 and X3 (record pass
	// 20), imported by hostcpuRel only.
	gopsutilModule = "github.com/shirou/gopsutil/v4"
	hostcpuRel     = "runtimemetrics/hostcpu"
)

// cssaDir is this package's directory; the module root is its parent.
func cssaDir(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
}

type listedPkg struct {
	ImportPath string
	ForTest    string
	Imports    []string
	Deps       []string
	Error      *struct{ Err string }
	DepsErrors []struct{ Err string }
}

func goList(t *testing.T, args ...string) []listedPkg {
	t.Helper()
	return goListEnv(t, nil, args...)
}

// goListEnv is goList with extra environment, such as a GOOS.
func goListEnv(t *testing.T, env []string, args ...string) []listedPkg {
	t.Helper()
	cmd := exec.Command("go", append([]string{"list", "-e", "-json"}, args...)...)
	cmd.Dir = filepath.Dir(cssaDir(t))
	cmd.Env = append(append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=readonly"), env...)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list %v: %v", args, err)
	}
	var pkgs []listedPkg
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for dec.More() {
		var p listedPkg
		if err := dec.Decode(&p); err != nil {
			t.Fatal(err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

// relOf is a package's directory under fleet/cssa ("" for cssa itself, "-"
// outside it), with go list's test suffixes removed.
func relOf(path string) string {
	path, _, _ = strings.Cut(path, " ")
	path = strings.TrimSuffix(strings.TrimSuffix(path, ".test"), "_test")
	if path == cssaPath {
		return ""
	}
	if rest, ok := strings.CutPrefix(path, cssaPath+"/"); ok {
		return rest
	}
	return "-"
}

// importRefused applies section 2's rules (row X3) to one import of the
// fleet/cssa package rel. It returns why the import is refused, or "".
func importRefused(rel, imp string) string {
	imp, _, _ = strings.Cut(imp, " ")
	if imp == cssaPath+"_test" {
		return "" // the external test package of cssa itself
	}
	first, _, _ := strings.Cut(imp, "/")
	under := func(p string) bool { return imp == p || strings.HasPrefix(imp, p+"/") }
	switch {
	case !strings.Contains(first, "."):
		return ""
	case under(cssaPath):
		return ""
	case imp == fleetModule+"/internal/ipc" || imp == fleetModule+"/internal/frame" || imp == fleetModule+"/internal/handshake":
		return "" // the shared primitives (section 2)
	case under(fleetModule + "/hfsc"):
		if rel == "hfsccssa" {
			return ""
		}
		return "fleet/hfsc is imported by hfsccssa only"
	case under(fleetModule):
		return "a fleet package outside fleet/cssa"
	case under("github.com/maccavelli/go-mcp-lib"):
		if rel == "cssamcp" {
			return ""
		}
		return "go-mcp-lib is imported by cssamcp only"
	case under("github.com/google/jsonschema-go"):
		if rel == "internal/schema" {
			return ""
		}
		return "jsonschema-go is imported by fleet/cssa/internal/schema only (owner ruling Q31)"
	case under("golang.org/x/sys"):
		if rel == "runtimemetrics" || rel == "collect" {
			return ""
		}
		return "golang.org/x/sys is for runtimemetrics and collect only"
	case under(gopsutilModule):
		if rel == hostcpuRel {
			return ""
		}
		return "gopsutil is imported by fleet/cssa/runtimemetrics/hostcpu only (row X3, record pass 20)"
	}
	return "not a dependency section 2 names"
}

// TestCSSAImportBoundaries is row X3: over go list's view of every package
// and test variant, and over the source of every .go file for every GOOS.
func TestCSSAImportBoundaries(t *testing.T) {
	for _, p := range goList(t, "-deps=false", "-test", "./cssa/...") {
		rel := relOf(p.ImportPath)
		if p.ForTest != "" {
			rel = relOf(p.ForTest)
		}
		if rel == "-" {
			continue
		}
		for _, imp := range p.Imports {
			if why := importRefused(rel, imp); why != "" {
				t.Errorf("FAIL %s imports %s: %s", p.ImportPath, imp, why)
			}
		}
	}
	root := cssaDir(t)
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("FAIL %s: %v", path, err)
			return nil
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		rel = filepath.ToSlash(rel)
		if rel == "." {
			rel = ""
		}
		for _, s := range f.Imports {
			imp, _ := strconv.Unquote(s.Path.Value)
			if why := importRefused(rel, imp); why != "" {
				t.Errorf("FAIL %s imports %s: %s", filepath.ToSlash(path[len(root)-4:]), imp, why)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestCSSANoImportCycle is row X5: no package cssa imports, directly or
// not, imports cssa.
func TestCSSANoImportCycle(t *testing.T) {
	pkgs := goList(t, "-deps", "./cssa")
	for _, p := range pkgs {
		if p.Error != nil && strings.Contains(p.Error.Err, "import cycle") {
			t.Errorf("FAIL %s: %s", p.ImportPath, p.Error.Err)
		}
		for _, e := range p.DepsErrors {
			if strings.Contains(e.Err, "import cycle") {
				t.Errorf("FAIL %s: %s", p.ImportPath, e.Err)
			}
		}
		if p.ImportPath == cssaPath || relOf(p.ImportPath) == "-" {
			continue
		}
		for _, imp := range p.Imports {
			if imp == cssaPath {
				t.Errorf("FAIL %s, imported by cssa, imports cssa", p.ImportPath)
			}
		}
	}
	// The source view catches a cycle go list reports only as an error.
	root := cssaDir(t)
	for _, dir := range []string{"redact", "internal/ring", "internal/window", "internal/state", "internal/schema", "internal/core", "internal/lock", "internal/latest"} {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, dir, e.Name()), nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range f.Imports {
				if imp, _ := strconv.Unquote(s.Path.Value); imp == cssaPath {
					t.Errorf("FAIL %s/%s imports cssa", dir, e.Name())
				}
			}
		}
	}
}

// initCallsAllowed are the calls a package-level initializer may make: pure
// constructors that start nothing and read nothing.
var initCallsAllowed = map[string]bool{
	"regexp.MustCompile": true, "errors.New": true, "sync.OnceValue": true, "sync.OnceValues": true,
	"crc32.MakeTable": true, "sync.OnceFunc": true,
}

// envReaders are the environment reads section 2 confines to the host
// helpers, which a host's main calls explicitly.
var envReaders = map[string]bool{"os.Getenv": true, "os.LookupEnv": true, "os.Environ": true, "os.ExpandEnv": true, "os.Setenv": true, "os.Unsetenv": true}

var envHelpers = map[string]bool{"CredentialFromEnv": true, "ExporterOptionsFromEnv": true}

func callName(c *ast.CallExpr) string {
	if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok {
			return id.Name + "." + sel.Sel.Name
		}
	}
	if id, ok := c.Fun.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// checkFuncDecl reports an init function, and an environment read outside
// the host helpers (row X1).
func checkFuncDecl(t *testing.T, name string, d *ast.FuncDecl) {
	t.Helper()
	if d.Name.Name == "init" && d.Recv == nil {
		t.Errorf("FAIL %s: an init function", name)
	}
	ast.Inspect(d, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && envReaders[callName(c)] && !envHelpers[d.Name.Name] {
			t.Errorf("FAIL %s: %s in %s, outside the host helpers", name, callName(c), d.Name.Name)
		}
		return true
	})
}

// checkInitializer reports a package-level initializer that calls anything
// but a pure constructor or a conversion (row X1).
func checkInitializer(t *testing.T, name string, v ast.Expr) {
	t.Helper()
	ast.Inspect(v, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			return false // a function value runs only when called later
		case *ast.CallExpr:
			if _, lit := x.Fun.(*ast.FuncLit); lit {
				t.Errorf("FAIL %s: a package-level initializer calls a function literal", name)
				return false
			}
			if _, paren := x.Fun.(*ast.ParenExpr); paren {
				return true // a conversion such as (*T)(nil)
			}
			if cn := callName(x); !initCallsAllowed[cn] && !isConversion(cn) {
				t.Errorf("FAIL %s: a package-level initializer calls %s", name, cn)
			}
		}
		return true
	})
}

// checkSideEffects applies row X1 to one parsed non-test file.
func checkSideEffects(t *testing.T, name string, f *ast.File) {
	t.Helper()
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			checkFuncDecl(t, name, d)
		case *ast.GenDecl:
			if d.Tok != token.VAR {
				continue
			}
			for _, spec := range d.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, v := range vs.Values {
					checkInitializer(t, name, v)
				}
			}
		}
	}
}

// TestCSSANoImportSideEffects is row X1: importing any fleet/cssa package
// starts no goroutine, replaces no global, opens no listener and reads no
// environment. Every non-test file is read: no init function; a
// package-level initializer calls only pure constructors; an environment
// read sits only in a host helper.
func TestCSSANoImportSideEffects(t *testing.T) {
	root := cssaDir(t)
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		checkSideEffects(t, filepath.ToSlash(path[len(root)-4:]), f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestCSSAGopsutilOnlyInHostCPU is row X8, which row X1's record pass 20
// exception rests on: for linux, darwin and windows, the dependency graph of
// every fleet/cssa package but runtimemetrics/hostcpu holds no gopsutil
// package, so a host that imports runtimemetrics without hostcpu links no
// gopsutil code and runs no gopsutil init. hostcpu's graph holds
// gopsutil/v4/cpu on those three, which shows the check can see it; on
// another GOOS (freebsd) it holds none.
func TestCSSAGopsutilOnlyInHostCPU(t *testing.T) {
	const cpuPkg = gopsutilModule + "/cpu"
	for _, goos := range []string{"linux", "darwin", "windows", "freebsd"} {
		supported := goos != "freebsd"
		seen := false
		for _, p := range goListEnv(t, []string{"GOOS=" + goos, "GOARCH=amd64"}, "./cssa/...") {
			rel := relOf(p.ImportPath)
			if rel == "-" {
				continue
			}
			var linked []string
			for _, d := range p.Deps {
				if strings.HasPrefix(d, "github.com/shirou/gopsutil") { // any major version
					linked = append(linked, d)
				}
			}
			switch {
			case rel == hostcpuRel && supported:
				seen = true
				if !slices.Contains(p.Deps, cpuPkg) {
					t.Errorf("FAIL GOOS=%s: %s does not link %s, so the check cannot see gopsutil", goos, p.ImportPath, cpuPkg)
				}
			case rel == hostcpuRel:
				seen = true
				if len(linked) > 0 {
					t.Errorf("FAIL GOOS=%s: %s links %v; on a GOOS other than linux, darwin and windows it links no gopsutil", goos, p.ImportPath, linked)
				}
			case len(linked) > 0:
				t.Errorf("FAIL GOOS=%s: %s links %v; only %s may (row X8)", goos, p.ImportPath, linked, hostcpuRel)
			}
		}
		if !seen {
			t.Errorf("FAIL GOOS=%s: %s not listed", goos, cssaPath+"/"+hostcpuRel)
		}
	}
}

// forgeMain is the program each run-mode forger case fills in: a package
// main beside fleet/cssa, so it is outside fleet/cssa. call and add are the
// generic forgers of finding C3: a type parameter's zero value is a Key the
// caller never named.
const forgeMain = `package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"reflect"

	"` + cssaPath + `"
	"` + cssaPath + `/query"
)

func call[K, R any](f func(K) R) R { var k K; return f(k) }

func add[K, C, R any](f func(K, C) R, c any) R { var k K; return f(k, c.(C)) }

// open forges a Key for OpenIngress (record pass 30, row S31).
func open[K, R any](f func(K, string) (R, error)) error { var k K; _, err := f(k, "srv"); return err }

// gw forges a Key for NewGatewayReader and hands it a non-nil sources
// function built by reflection, so only the Key can refuse (row S32).
func gw[K, S any](f func(K, S) query.Reader) query.Reader {
	var k K
	st := reflect.TypeFor[S]()
	s := reflect.MakeFunc(st, func([]reflect.Value) []reflect.Value { return []reflect.Value{reflect.Zero(st.Out(0))} }).Interface().(S)
	return f(k, s)
}

type coll struct{}

func (coll) Collect(context.Context, time.Time) []cssa.Record { return nil }

var _, _, _ = context.Background, time.Now, fmt.Sprint

func main() {
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc"}, Root: os.Args[1]})
	if err != nil {
		fmt.Println("setup:", err)
		return
	}
	err = e.Register(context.Background(), cssa.Catalog{Descriptors: []cssa.Descriptor{{ID: "svc.h", Name: "svc.h", Instrument: "histogram",
		Unit: "s", ValueType: "double", Buckets: []float64{1, 2, 3}}}})
	if err != nil {
		fmt.Println("setup:", err)
		return
	}
	%BODY%
}
`

// TestStoresGateUnforgeable: a package outside fleet/cssa cannot reach the
// core.Key-gated methods. Compile cases: neither an untyped struct{}{} nor a
// literal of Key's shape is assignable. Run cases (finding C3, pass 3): a
// generic forger builds a zero Key without naming the type, so the call
// compiles and the methods themselves must refuse it. A control call to an
// open method compiles and answers, so a refusal is the gate's. Each forger
// is a virtual file in a new package beside fleet/cssa, laid over the module
// with -overlay, so the tree is never written.
func TestStoresGateUnforgeable(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("precondition: the go command is on PATH")
	}
	modRoot := filepath.Dir(cssaDir(t))
	tmp := t.TempDir()
	cases := []struct {
		name, body string
		compiles   bool
		want       string // run cases: the program's stdout
	}{
		{"control: an open method", `return len(e.Source().ServiceName)`, true, ""},
		{"Stores(struct{}{})", `return len(e.Stores(struct{}{}).Rings)`, false, ""},
		{"Stores(struct{ _ struct{} }{})", `return len(e.Stores(struct{ _ struct{} }{}).Rings)`, false, ""},
		{"AddCollector(struct{}{}, nil)", `e.AddCollector(struct{}{}, nil); return 0`, false, ""},
		{"Catalog(struct{}{})", `return len(e.Catalog(struct{}{}).Descriptors)`, false, ""},
		{"run control: an open method answers", `_, ok := e.Descriptor("svc.h"); fmt.Println(ok)`, true, "true\n"},
		{"run: Stores by a generic zero-value forger", `if call(e.Stores) == nil { fmt.Println("refused") } else { fmt.Println("forged") }`, true, "refused\n"},
		{"run: Catalog by a generic zero-value forger", `if len(call(e.Catalog).Descriptors) == 0 { fmt.Println("refused") } else { fmt.Println("forged") }`, true, "refused\n"},
		{"run: AddCollector by a generic zero-value forger", `if add(e.AddCollector, coll{}) == nil { fmt.Println("refused") } else { fmt.Println("forged") }`, true, "refused\n"},
		// Record passes 30 and 31 (rows S31, S32).
		{"run: OpenIngress by a generic zero-value forger", `if open(e.OpenIngress) != nil { fmt.Println("refused") } else { fmt.Println("forged") }`, true, "refused\n"},
		{"run: (*Ingress).Stores by a generic zero-value forger", `var in cssa.Ingress; if call(in.Stores) == nil { fmt.Println("refused") } else { fmt.Println("forged") }`, true, "refused\n"},
		{"run: NewGatewayReader by a generic zero-value forger", `if gw(query.NewGatewayReader) == nil { fmt.Println("refused") } else { fmt.Println("forged") }`, true, "refused\n"},
	}
	for i, c := range cases {
		n := strconv.Itoa(i)
		src := filepath.Join(tmp, "forge"+n+".go")
		var code, target string
		var args []string
		if c.want == "" {
			code = "package zzforge\n\nimport \"" + cssaPath + "\"\n\n// Reach is outside fleet/cssa.\nfunc Reach(e *cssa.Engine) int { " + c.body + " }\n"
			target = filepath.Join(modRoot, "zzforge", "forge.go")
			args = []string{"build", "-o", os.DevNull, "./zzforge"}
		} else {
			code = strings.Replace(forgeMain, "%BODY%", c.body, 1)
			target = filepath.Join(modRoot, "zzforge", "main.go")
			args = []string{"run", "./zzforge", t.TempDir()}
		}
		if err := os.WriteFile(src, []byte(code), 0o600); err != nil {
			t.Fatal(err)
		}
		overlay, err := json.Marshal(map[string]map[string]string{"Replace": {target: src}})
		if err != nil {
			t.Fatal(err)
		}
		ov := filepath.Join(tmp, "overlay"+n+".json")
		if err := os.WriteFile(ov, overlay, 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(goBin, append([]string{args[0], "-overlay=" + ov}, args[1:]...)...)
		cmd.Dir = modRoot
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=readonly")
		out, err := cmd.CombinedOutput()
		switch {
		case c.want != "" && (err != nil || string(out) != c.want):
			t.Errorf("FAIL %s: got %q (err %v), want %q", c.name, out, err, c.want)
		case c.want != "":
		case c.compiles && err != nil:
			t.Errorf("FAIL %s: the control did not compile: %v\n%s", c.name, err, out)
		case !c.compiles && err == nil:
			t.Errorf("FAIL %s: a package outside fleet/cssa reached a gated method", c.name)
		case !c.compiles && !strings.Contains(string(out), "cannot use"):
			t.Errorf("FAIL %s: refused for another reason:\n%s", c.name, out)
		}
	}
}

// isConversion reports a call that is a type conversion to a basic type.
func isConversion(name string) bool {
	switch name {
	case "string", "int", "int64", "uint8", "uint64", "float64", "byte", "rune":
		return true
	}
	return false
}
