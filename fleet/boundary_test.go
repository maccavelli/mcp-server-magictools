package fleet_test

import (
	"encoding/json"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestImportBoundaries(t *testing.T) {
	root := moduleRoot(t)
	args := []string{"list", "-deps", "-test", "-json", "./internal/ipc", "./internal/frame", "./internal/handshake"}
	if st, err := os.Stat(filepath.Join(root, "hfsc")); err == nil && st.IsDir() {
		args = append(args, "./hfsc/...")
	}
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=readonly")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("import boundary: go list: %v: %s", err, out)
	}
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for dec.More() {
		var pkg struct {
			ImportPath string
			Imports    []string
			ForTest    string
		}
		if err := dec.Decode(&pkg); err != nil {
			t.Fatalf("import boundary: %v", err)
		}
		if !scoped(pkg.ImportPath) && !scoped(pkg.ForTest) {
			continue
		}
		name := pkg.ImportPath
		if pkg.ForTest != "" {
			name = pkg.ForTest
		}
		// A test variant or test main may import what only test files may;
		// the source pass below holds each file to its own kind.
		base, _, _ := strings.Cut(pkg.ImportPath, " ")
		testOnly := pkg.ForTest != "" || strings.HasSuffix(base, ".test")
		for _, imp := range pkg.Imports {
			if why := importRefused(scopeOf(name), imp, true, testOnly); why != "" {
				t.Errorf("import boundary: %s imports %s: %s", name, imp, why)
			}
		}
	}
	checkSourceImports(t, root)
}

// checkSourceImports parses every .go file of the scoped directories, for
// every GOOS and test files included, so a file the host GOOS does not build
// is still checked, and go-winio is allowed only in a file built for Windows
// alone (MADR section 2).
func checkSourceImports(t *testing.T, root string) {
	t.Helper()
	dirs := []string{"internal/ipc", "internal/frame", "internal/handshake"}
	if st, err := os.Stat(filepath.Join(root, "hfsc")); err == nil && st.IsDir() {
		err := filepath.WalkDir(filepath.Join(root, "hfsc"), func(path string, d os.DirEntry, err error) error {
			if err != nil || !d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			dirs = append(dirs, filepath.ToSlash(rel))
			return nil
		})
		if err != nil {
			t.Fatalf("import boundary: %v", err)
		}
	}
	for _, dir := range dirs {
		entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
		if err != nil {
			t.Fatalf("import boundary: %v", err)
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
				continue
			}
			path := filepath.Join(root, filepath.FromSlash(dir), e.Name())
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly|parser.ParseComments)
			if err != nil {
				t.Fatalf("import boundary: %v", err)
			}
			windowsOnly := builtOnlyFor(t, filepath.Dir(path), e.Name(), "windows")
			testOnly := strings.HasSuffix(e.Name(), "_test.go")
			for _, spec := range f.Imports {
				imp, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					t.Fatalf("import boundary: %s: %v", path, err)
				}
				if why := importRefused(dir, imp, windowsOnly, testOnly); why != "" {
					t.Errorf("import boundary: %s/%s imports %s: %s", dir, e.Name(), imp, why)
				}
			}
		}
	}
}

// knownGOOS is every GOOS a file could be built for; a file is Windows-only
// when, of these, it matches windows alone.
var knownGOOS = []string{
	"aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "js",
	"linux", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows", "zos",
}

func builtOnlyFor(t *testing.T, dir, name, goos string) bool {
	t.Helper()
	for _, g := range knownGOOS {
		ctx := build.Default
		ctx.GOOS = g
		ctx.GOARCH = "amd64"
		ok, err := ctx.MatchFile(dir, name)
		if err != nil {
			t.Fatalf("import boundary: %s: %v", name, err)
		}
		if ok != (g == goos) {
			return false
		}
	}
	return true
}

// indirectExempt is the one named exemption of the indirect-requirement
// comparison (0044 MADR row G14): fleet carries go-sdk v1.8.0 as an indirect
// requirement because go-mcp-lib v0.1.0 requires it, while the root requires
// v1.6.1 directly. It ends when the root moves onto go-mcp-lib (0053), when
// this entry is deleted. TestIndirectExemptionIsGoSDKOnly holds its width.
var indirectExempt = []string{"github.com/modelcontextprotocol/go-sdk"}

// exemptIndirect reports whether the comparison skips path: an exact match of
// an indirectExempt entry, never a prefix.
func exemptIndirect(path string) bool {
	for _, e := range indirectExempt {
		if path == e {
			return true
		}
	}
	return false
}

func TestRequirementsNotAboveRoot(t *testing.T) {
	root := moduleRoot(t)
	parent := filepath.Join(root, "..", "go.mod")
	if _, err := os.Stat(parent); err != nil {
		t.Skip("no parent go.mod; module cache")
	}
	fleetDirect, fleetIndirect := requires(t, filepath.Join(root, "go.mod"))
	rootDirect, rootIndirect := requires(t, parent)
	rootReq := map[string]string{}
	for p, v := range rootIndirect {
		rootReq[p] = v
	}
	for p, v := range rootDirect {
		rootReq[p] = v
	}
	check := func(fleetReq map[string]string, kind string) {
		for path, fleetVer := range fleetReq {
			rootVer, ok := rootReq[path]
			if !ok {
				continue
			}
			if exemptIndirect(path) {
				continue // row G14, indirectExempt
			}
			if versionHigher(fleetVer, rootVer) {
				t.Errorf("%s %s (%s) is above the root's %s", path, fleetVer, kind, rootVer)
			}
		}
	}
	check(fleetDirect, "direct")
	check(fleetIndirect, "indirect")
}

// TestImportRefusedGoMCPLib (row G62): go-mcp-lib, the module and its
// packages, is allowed in fleet/hfsc/hfscmcp and in the test files of
// fleet/hfsc/hfsctest only: refused in hfsctest's package code and in any
// other scoped package's code or tests.
func TestImportRefusedGoMCPLib(t *testing.T) {
	cases := []struct {
		rel, imp string
		testOnly bool
		allowed  bool
	}{
		{"hfsc/hfscmcp", "github.com/maccavelli/go-mcp-lib/mcp", false, true},
		{"hfsc/hfscmcp", "github.com/maccavelli/go-mcp-lib/transport", true, true},
		{"hfsc/hfsctest", "github.com/maccavelli/go-mcp-lib/mcp", true, true},
		{"hfsc/hfsctest", "github.com/maccavelli/go-mcp-lib/protocol", true, true},
		{"hfsc/hfsctest", "github.com/maccavelli/go-mcp-lib/mcp", false, false},
		{"hfsc/hfsctest", "github.com/maccavelli/go-mcp-lib", false, false},
		{"hfsc/media", "github.com/maccavelli/go-mcp-lib/mcp", true, false},
		{"hfsc/media", "github.com/maccavelli/go-mcp-lib/mcp", false, false},
		{"hfsc", "github.com/maccavelli/go-mcp-lib/protocol", true, false},
		{"internal/frame", "github.com/maccavelli/go-mcp-lib/mcp", false, false},
		{"hfsc/hfscmcp", "github.com/maccavelli/go-mcp-lib-fork/mcp", false, false},
	}
	for _, c := range cases {
		why := importRefused(c.rel, c.imp, false, c.testOnly)
		if (why == "") != c.allowed {
			t.Errorf("importRefused(%q, %q, testOnly %v) = %q, want allowed %v", c.rel, c.imp, c.testOnly, why, c.allowed)
		}
	}
}

// TestIndirectExemptionIsGoSDKOnly fails when the exemption covers anything but
// the exact go-sdk module path (row G14): a second entry, a prefix match, or a
// path that merely contains go-sdk.
func TestIndirectExemptionIsGoSDKOnly(t *testing.T) {
	const goSDK = "github.com/modelcontextprotocol/go-sdk"
	if len(indirectExempt) != 1 || indirectExempt[0] != goSDK {
		t.Fatalf("indirectExempt = %q, want exactly [%q]", indirectExempt, goSDK)
	}
	if !exemptIndirect(goSDK) {
		t.Errorf("exemptIndirect(%q) = false, want true", goSDK)
	}
	for _, p := range []string{
		goSDK + "/v2", goSDK + "/mcp", goSDK + "x", goSDK[:len(goSDK)-1],
		"github.com/modelcontextprotocol", "golang.org/x/sync", "golang.org/x/sys",
		"github.com/Microsoft/go-winio", "github.com/maccavelli/go-mcp-lib", "",
	} {
		if exemptIndirect(p) {
			t.Errorf("exemptIndirect(%q) = true, want false", p)
		}
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
}

const fleetModule = "github.com/maccavelli/mcp-server-magictools/fleet"

// scopeOf returns the fleet-relative directory of a package path, with go
// list's test suffixes removed ("internal/ipc" for ".../internal/ipc_test"
// and ".../internal/ipc.test"), or "" outside the fleet module.
func scopeOf(path string) string {
	path, _, _ = strings.Cut(path, " ") // go list's " [pkg.test]" variant suffix
	rest, ok := strings.CutPrefix(path, fleetModule+"/")
	if !ok {
		return ""
	}
	rest = strings.TrimSuffix(rest, ".test")
	return strings.TrimSuffix(rest, "_test")
}

// inScope is L3's scope: fleet/hfsc/... and fleet/internal/{ipc,frame,handshake}.
func inScope(rel string) bool {
	switch rel {
	case "internal/ipc", "internal/frame", "internal/handshake", "hfsc":
		return true
	}
	return strings.HasPrefix(rel, "hfsc/")
}

func scoped(path string) bool { return inScope(scopeOf(path)) }

// importRefused applies MADR section 2's direct dependencies to one import of
// a scoped package (rel is its fleet-relative directory). It returns why the
// import is refused, or "". A fleet import is allowed only when the imported
// package is itself in scope, so nothing outside the scope (fleet/stdio, which
// imports go-mcp-lib, for one) is reached through it. golang.org/x/sys is for
// hfsc and internal/ipc; github.com/Microsoft/go-winio for internal/ipc, in
// files built only for Windows; golang.org/x/sync and, of golang.org/x/text,
// only golang.org/x/text/unicode/norm for hfsc (row G1); of golang.org/x/image,
// only its webp and draw packages, for hfsc/media (MADR section 2, P4);
// github.com/google/jsonschema-go for hfsc/wire's test files only, which hold
// the schema generator and the golden test (0044 PLAN, Phase P2);
// github.com/maccavelli/go-mcp-lib for hfsc/hfscmcp, and for hfsc/hfsctest's
// test files only, never its package code (row G62).
func importRefused(rel, imp string, windowsOnly, testOnly bool) string {
	imp, _, _ = strings.Cut(imp, " ") // go list's " [pkg.test]" variant suffix
	switch {
	case isStdlib(imp):
		return ""
	case imp == fleetModule || strings.HasPrefix(imp, fleetModule+"/"):
		if inScope(scopeOf(imp)) {
			return ""
		}
		return "a fleet package outside L3's scope"
	case imp == "golang.org/x/sys" || strings.HasPrefix(imp, "golang.org/x/sys/"):
		if rel == "internal/ipc" || rel == "hfsc" {
			return ""
		}
		return "golang.org/x/sys is named for hfsc and internal/ipc only"
	case imp == "github.com/Microsoft/go-winio" || strings.HasPrefix(imp, "github.com/Microsoft/go-winio/"):
		if rel == "internal/ipc" && windowsOnly {
			return ""
		}
		return "go-winio is named for internal/ipc files built only for Windows"
	case imp == "golang.org/x/sync" || strings.HasPrefix(imp, "golang.org/x/sync/"):
		if rel == "hfsc" {
			return ""
		}
		return "golang.org/x/sync is named for hfsc only"
	case imp == "golang.org/x/text/unicode/norm":
		if rel == "hfsc" {
			return ""
		}
		return "golang.org/x/text/unicode/norm is named for hfsc only (row G1)"
	case imp == "golang.org/x/image/webp" || imp == "golang.org/x/image/draw":
		if rel == "hfsc/media" {
			return ""
		}
		return "golang.org/x/image is named for hfsc/media only (webp and draw; P4)"
	case imp == "github.com/google/jsonschema-go" || strings.HasPrefix(imp, "github.com/google/jsonschema-go/"):
		if rel == "hfsc/wire" && testOnly {
			return ""
		}
		return "github.com/google/jsonschema-go is named for hfsc/wire's schema generator and golden test only"
	case imp == "github.com/maccavelli/go-mcp-lib" || strings.HasPrefix(imp, "github.com/maccavelli/go-mcp-lib/"):
		if rel == "hfsc/hfscmcp" || rel == "hfsc/hfsctest" && testOnly {
			return ""
		}
		return "go-mcp-lib is named for hfsc/hfscmcp and hfsc/hfsctest's test files only (row G62)"
	}
	return "not a direct dependency MADR section 2 names for this package"
}

func isStdlib(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

func requires(t *testing.T, path string) (direct, indirect map[string]string) {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	direct, indirect = map[string]string{}, map[string]string{}
	inside := false
	for _, raw := range strings.Split(string(text), "\n") {
		out := direct
		if strings.Contains(raw, "// indirect") {
			out = indirect
		}
		line := strings.TrimSpace(strings.SplitN(raw, "//", 2)[0])
		if line == "" {
			continue
		}
		if inside {
			if line == ")" {
				inside = false
				continue
			}
			addRequire(out, line)
			continue
		}
		if line == "require (" {
			inside = true
			continue
		}
		if strings.HasPrefix(line, "require ") {
			addRequire(out, strings.TrimPrefix(line, "require "))
		}
	}
	return direct, indirect
}

func addRequire(out map[string]string, line string) {
	fields := strings.Fields(line)
	if len(fields) >= 2 {
		out[fields[0]] = fields[1]
	}
}

func versionHigher(a, b string) bool {
	ap := versionParts(a)
	bp := versionParts(b)
	for i := 0; i < 3; i++ {
		if ap[i] != bp[i] {
			return ap[i] > bp[i]
		}
	}
	return false
}

func versionParts(v string) [3]int {
	v = strings.TrimPrefix(v, "v")
	v, _, _ = strings.Cut(v, "-")
	var out [3]int
	for i, p := range strings.Split(v, ".") {
		if i >= 3 {
			break
		}
		n, _ := strconv.Atoi(p)
		out[i] = n
	}
	return out
}
