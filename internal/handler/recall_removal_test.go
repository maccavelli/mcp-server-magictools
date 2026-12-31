package handler

// Gates for docs/decisions/0062-MADR-remove-recall-from-magictools.md: static scans of the root module's own files.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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

// recallText is G1's rule (row RC49): it matches anywhere in a line, so every word and identifier that embeds the
// term fails, in any sense of it. There is no allowed list.
var (
	recallText          = regexp.MustCompile(`(?i)recall|mcp_rec_url`)
	recallScanExcludes  = []string{"fleet", "internal/forks", "docs/decisions", "docs/reports", "scripts/plants"}
	recallFileExcludes  = []string{"docs/README.md", "CHANGELOG.md", "internal/handler/recall_removal_test.go"}
	recallScanKnownPath = []string{"docs/guides/configuration.md", "internal/config/templates.go",
		"internal/handler/removal0056_test.go", ".github/workflows", "Makefile"}
)

// recallScanSkips reports a path, relative to root with slashes, that G1 does not scan.
func recallScanSkips(rel string, d fs.DirEntry) bool {
	if d.IsDir() {
		if strings.HasPrefix(d.Name(), ".") && rel != ".github" {
			return true
		}
		return rel == "dist" || slices.Contains(recallScanExcludes, rel)
	}
	if strings.HasPrefix(rel, "scripts/fleet_copy_diff_check") && strings.HasSuffix(rel, ".py") {
		return true
	}
	return slices.Contains(recallFileExcludes, rel)
}

// recallHits lists the lines of one file that match recallText.
func recallHits(rel, content string) []string {
	var out []string
	for i, line := range strings.Split(content, "\n") {
		if recallText.MatchString(line) {
			out = append(out, rel+":"+strconv.Itoa(i+1)+": "+strings.TrimSpace(line))
		}
	}
	return out
}

// TestNoRecallInRoot is G1 (rows RC1 to RC29, RC44, RC49): no file of the root module's repository, production or
// test, names Recall or MCP_REC_URL, in any word or identifier. This file is the one exemption (D2, 2026-12-30).
func TestNoRecallInRoot(t *testing.T) {
	root := moduleRoot(t)
	scanned := map[string]bool{}
	var findings []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root {
			return nil
		}
		rel := filepath.ToSlash(mustRel(root, path))
		if recallScanSkips(rel, d) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.IndexByte(string(data), 0) >= 0 {
			return nil // a binary file
		}
		scanned[rel] = true
		findings = append(findings, recallHits(rel, string(data))...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, known := range recallScanKnownPath {
		found := scanned[known]
		for rel := range scanned {
			found = found || strings.HasPrefix(rel, known+"/")
		}
		if !found {
			t.Errorf("FAIL G1: the scan did not reach %s", known)
		}
	}
	for _, f := range findings {
		t.Errorf("FAIL G1: %s", f)
	}
}

// removedSection returns the "### Removed" subsection inside "## Unreleased", or "" when there is none.
func removedSection(changelog string) string {
	var section []string
	unreleased, removed := false, false
	for _, line := range strings.Split(changelog, "\n") {
		switch {
		case strings.HasPrefix(line, "## "):
			unreleased, removed = strings.TrimSpace(line) == "## Unreleased", false
		case strings.HasPrefix(line, "### "):
			removed = unreleased && strings.TrimSpace(line) == "### Removed"
		case removed:
			section = append(section, line)
		}
	}
	return strings.Join(strings.Fields(strings.Join(section, "\n")), " ")
}

// TestChangelogNamesRecallRemoval is rows RC27, RC30 and RC42: the unreleased "Removed" entry tells a user what
// went and what to do, names no command that does not exist, and the guides hold RC29's sentence.
func TestChangelogNamesRecallRemoval(t *testing.T) {
	root := moduleRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		t.Fatalf("FAIL [RC30] %v", err)
	}
	section := removedSection(string(data))
	if section == "" {
		t.Fatal("FAIL [RC30] CHANGELOG.md has no ### Removed subsection under ## Unreleased")
	}
	for _, want := range []string{"MCP_REC_URL", "servers[].env", "brainstorm", "go-modernizer", "socratic-thinker",
		"magicdev", "evolve-plan", "service refresh", "service reinstall"} {
		if !strings.Contains(section, want) {
			t.Errorf("FAIL [RC27] the Removed entry does not name %q", want)
		}
	}
	if strings.Contains(strings.Join(strings.Fields(string(data)), " "), "service update") {
		t.Error("FAIL [RC42] CHANGELOG.md names \"service update\", a command that does not exist")
	}
	guide, err := os.ReadFile(filepath.Join(root, "docs", "guides", "configuration.md"))
	if err != nil {
		t.Fatal(err)
	}
	const sentence = "A sub-server that needs another service's URL reads it from its own environment: " +
		"set it in that server's `servers[].env`."
	if !strings.Contains(strings.Join(strings.Fields(string(guide)), " "), sentence) {
		t.Errorf("FAIL [RC29] docs/guides/configuration.md lacks the sentence %q", sentence)
	}
}
