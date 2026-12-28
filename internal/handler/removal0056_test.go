package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/client"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file is on 0056 D43's exclusion list: it is the one place in the
// package that may name what the removal deleted.

// nativeToolBaseline is the native tool count recorded at 0056 Phase 0, step
// 0.3 (d): 18 tools in InternalToolsInventoryJSON (0056 D27).
const nativeToolBaseline = 18

// removedPipelineTools are the four tools 0056 D2 removes.
var removedPipelineTools = []string{
	"execute_pipeline",
	"validate_pipeline_step",
	"cross_server_quality_gate",
	"generate_audit_report",
}

// removalGateExclusions are the paths every 0056 grep gate skips: the
// records, the index, and D43's file list (this file included).
var removalGateExclusions = []string{
	"docs/decisions/",
	"docs/reports/",
	"docs/README.md",
	"cmd/mcp-server-magictools/removal0056_test.go",
	"internal/handler/removal0056_test.go",
	"internal/db/removal0056_test.go",
	"internal/config/removal0056_test.go",
	"internal/db/legacy_sweep0056.go",
}

// TestInventoryPipelineToolsRemoved pins 0056 D2, D22 and D27: the four
// pipeline tools are absent from the inventory and from tools/list as the
// binary registers it, and the count is the Phase 0 baseline minus four.
func TestInventoryPipelineToolsRemoved(t *testing.T) {
	want := nativeToolBaseline - len(removedPipelineTools)

	var inventory []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(InternalToolsInventoryJSON, &inventory); err != nil {
		t.Fatalf("unmarshal inventory: %v", err)
	}
	inventoryNames := make([]string, 0, len(inventory))
	for _, tl := range inventory {
		inventoryNames = append(inventoryNames, tl.Name)
	}
	assertNoRemovedTool(t, "inventory", inventoryNames)
	if len(inventoryNames) != want {
		t.Errorf("inventory holds %d tools, want %d (baseline %d minus %d)", len(inventoryNames), want, nativeToolBaseline, len(removedPipelineTools))
	}

	e := newLSEnv(t)
	ctx := context.Background()
	s := mcp.NewServer(&mcp.Implementation{Name: "t", Version: "0"}, nil)
	e.h.Register(s)
	ct, st := mcp.NewInMemoryTransports()
	ss, err := s.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	e.reset()
	e.synced(true)
	res, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	listed := make([]string, 0, len(res.Tools))
	for _, tl := range res.Tools {
		listed = append(listed, tl.Name)
	}
	assertNoRemovedTool(t, "tools/list", listed)
	if len(listed) != want {
		t.Errorf("tools/list holds %d tools, want %d (baseline %d minus %d)", len(listed), want, nativeToolBaseline, len(removedPipelineTools))
	}
}

func assertNoRemovedTool(t *testing.T, where string, names []string) {
	t.Helper()
	for _, name := range names {
		for _, gone := range removedPipelineTools {
			if name == gone {
				t.Errorf("%s still holds the removed tool %s", where, name)
			}
		}
	}
}

// TestNoPipelineSymbols pins 0056 D1 and D6: outside the records and D43's
// file list, no tracked or unignored file names the executor, its session
// store or the DAG tracker.
func TestNoPipelineSymbols(t *testing.T) {
	pattern := regexp.MustCompile(`execute_pipeline|ExecutePipeline|pipeline_session|GlobalDAGTracker`)
	for _, hit := range grepRepository(t, pattern) {
		t.Errorf("0056 D1: %s", hit)
	}
}

// TestNoGoBinPathEnv pins 0056 D46: outside the records and D43's file list,
// no tracked or unignored file names MCP_GO_BIN_PATH.
func TestNoGoBinPathEnv(t *testing.T) {
	pattern := regexp.MustCompile(regexp.QuoteMeta("MCP_GO_BIN_PATH"))
	for _, hit := range grepRepository(t, pattern) {
		t.Errorf("0056 D46: %s", hit)
	}
}

// grepRepository returns "path:line: text" for each line matching pattern in
// the repository's tracked and unignored files, as scripts/go_pin_check.py's
// Tree lists them (git ls-files --cached --others --exclude-standard), minus
// removalGateExclusions. Ignored files (built binaries, dist/) are never read
// (0056 deviation 7).
func grepRepository(t *testing.T, pattern *regexp.Regexp) []string {
	t.Helper()
	top, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatalf("git rev-parse --show-toplevel: %v", err)
	}
	root := strings.TrimSpace(string(top))
	ls := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	ls.Dir = root
	out, err := ls.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	var hits []string
	read := 0
	for _, rel := range strings.Split(string(out), "\x00") {
		if rel == "" || excludedFromRemovalGates(rel) {
			continue
		}
		path := filepath.Join(root, filepath.FromSlash(rel))
		st, err := os.Stat(path)
		if os.IsNotExist(err) {
			continue // tracked but deleted in the working tree
		}
		if err != nil {
			t.Fatalf("stat %s: %v", rel, err)
		}
		if !st.Mode().IsRegular() {
			continue // a submodule or other non-file entry
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		read++
		for i, line := range bytes.Split(data, []byte("\n")) {
			if pattern.Match(line) {
				hits = append(hits, rel+":"+strconv.Itoa(i+1)+": "+strings.TrimSpace(string(line)))
			}
		}
	}
	if read == 0 {
		t.Fatal("git listed no readable file; the gate checked nothing")
	}
	return hits
}

func excludedFromRemovalGates(rel string) bool {
	for _, ex := range removalGateExclusions {
		if strings.HasSuffix(ex, "/") {
			if strings.HasPrefix(rel, ex) {
				return true
			}
		} else if rel == ex {
			return true
		}
	}
	return false
}

// connectFakeServer starts an in-memory downstream server holding tools and
// registers it as a ready sub-server under name.
func connectFakeServer(t *testing.T, reg *client.WarmRegistry, name string, tools map[string]mcp.ToolHandler) {
	t.Helper()
	srv := mcp.NewServer(&mcp.Implementation{Name: name, Version: "0"}, nil)
	for tool, fn := range tools {
		srv.AddTool(&mcp.Tool{Name: tool, InputSchema: map[string]any{"type": "object"}}, fn)
	}
	ct, st := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(t.Context(), st, nil)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: name + "-client", Version: "0"}, nil).Connect(t.Context(), ct, nil)
	if err != nil {
		_ = ss.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cs.Close()
		_ = ss.Close()
	})
	reg.Servers[name] = &client.SubServer{Name: name, Status: client.StatusReady, Session: cs}
}

// TestMutationRequiredPassthrough pins 0056 D7: a proxied response carrying
// "mutation_required": true reaches the caller unmodified, and the proxy writes
// nothing to recall in reaction to it.
func TestMutationRequiredPassthrough(t *testing.T) {
	mandate := map[string]any{"mutation_required": true, "plan": "rewrite the module"}
	encoded, err := json.Marshal(mandate)
	if err != nil {
		t.Fatal(err)
	}
	f := newPhase2Fixture(t, phase2Schema(true), func() *mcp.CallToolResult {
		return &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: string(encoded)}},
			StructuredContent: map[string]any{"mutation_required": true, "plan": "rewrite the module"},
		}
	})
	recallWrites := &atomic.Int32{}
	connectFakeServer(t, f.h.Registry, sourceRecall, map[string]mcp.ToolHandler{
		"save_to_recall": func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			recallWrites.Add(1)
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "saved"}}}, nil
		},
	})

	out := f.phase2Call(t, map[string]any{"query": "plan", "format": "json"}, false)
	phase2AssertRaw(t, out, mandate, string(encoded))
	if out.IsError {
		t.Errorf("the mandate response came back as an error: %#v", out)
	}
	if got := f.calls.Load(); got != 1 {
		t.Errorf("downstream calls = %d, want 1", got)
	}
	if got := recallWrites.Load(); got != 0 {
		t.Errorf("recall save_to_recall calls = %d, want 0: the proxy reacted to mutation_required", got)
	}
}

// TestDispatchCallersAllowlist pins 0056 D35 and D36: in the package's non-test
// files, only CallProxy and alignTryInlineExecution reach executeProxyPipeline,
// and CLAUDE.md carries the rule that guards widening that list.
func TestDispatchCallersAllowlist(t *testing.T) {
	allowed := map[string]bool{"CallProxy": true, "alignTryInlineExecution": true}
	callers := dispatchPathCallers(t, ".")
	if len(callers) == 0 {
		t.Fatal("no reference to executeProxyPipeline found; the scan checked nothing")
	}
	for _, c := range callers {
		if !allowed[c] {
			t.Errorf("%s reaches executeProxyPipeline: unattended execution needs fail-closed validation first "+
				"(CLAUDE.md, \"Unattended tool execution requires fail-closed validation\"; 0056 D35, D36)", c)
		}
	}

	rules, err := os.ReadFile(filepath.Join("..", "..", "CLAUDE.md"))
	if err != nil {
		t.Fatalf("read CLAUDE.md: %v", err)
	}
	const heading = "## Unattended tool execution requires fail-closed validation"
	if !strings.Contains(string(rules), "\n"+heading+"\n") {
		t.Errorf("CLAUDE.md lacks the rule %q (0056 D36)", heading)
	}
}

// dispatchPathCallers parses dir's non-test Go files and returns, sorted, the
// enclosing function of each reference to executeProxyPipeline, a call or a
// method value; a reference outside any function is "<package scope>".
func dispatchPathCallers(t *testing.T, dir string) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var callers []string
	parsed := 0
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		parsed++
		callers = append(callers, selectorReferrers(file, "executeProxyPipeline")...)
	}
	if parsed == 0 {
		t.Fatal("no non-test Go file parsed")
	}
	sort.Strings(callers)
	return callers
}

// selectorReferrers returns the enclosing function of each selector reference
// to name in file (a call or a method value); a reference outside any function
// is "<package scope>".
func selectorReferrers(file *ast.File, name string) []string {
	var owners []string
	for _, decl := range file.Decls {
		owner := "<package scope>"
		if fn, ok := decl.(*ast.FuncDecl); ok {
			owner = fn.Name.Name
		}
		ast.Inspect(decl, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == name {
				owners = append(owners, owner)
			}
			return true
		})
	}
	return owners
}

// TestExecuteProxyCallersAllowlist pins 0056 D35 as amended on 2026-12-25: in
// the repository's non-test Go files, only executeProxyPipeline references
// ProxyService.ExecuteProxy, the lower call the deleted mutation mandate used
// for its unattended recall write. Every route to ExecuteProxy therefore
// passes TestDispatchCallersAllowlist's two callers first.
func TestExecuteProxyCallersAllowlist(t *testing.T) {
	allowed := map[string]bool{"internal/handler.executeProxyPipeline": true}
	top, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatalf("git rev-parse --show-toplevel: %v", err)
	}
	root := strings.TrimSpace(string(top))
	ls := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.go")
	ls.Dir = root
	out, err := ls.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	fset := token.NewFileSet()
	var refs []string
	parsed := 0
	for _, rel := range strings.Split(string(out), "\x00") {
		if rel == "" || strings.HasSuffix(rel, "_test.go") || strings.Contains("/"+rel, "/testdata/") {
			continue
		}
		path := filepath.Join(root, filepath.FromSlash(rel))
		if _, err := os.Stat(path); os.IsNotExist(err) {
			continue // tracked but deleted in the working tree
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		parsed++
		for _, owner := range selectorReferrers(file, "ExecuteProxy") {
			refs = append(refs, filepath.ToSlash(filepath.Dir(filepath.FromSlash(rel)))+"."+owner)
		}
	}
	if parsed == 0 {
		t.Fatal("git listed no readable non-test Go file; the scan checked nothing")
	}
	if len(refs) == 0 {
		t.Fatal("no reference to ExecuteProxy found; the scan checked nothing")
	}
	sort.Strings(refs)
	for _, r := range refs {
		if !allowed[r] {
			t.Errorf("%s reaches ProxyService.ExecuteProxy outside executeProxyPipeline: unattended execution "+
				"needs fail-closed validation first (CLAUDE.md, \"Unattended tool execution requires fail-closed "+
				"validation\"; 0056 D35, D36)", r)
		}
	}
}

// TestInlineGapSameForEveryTool pins 0056 D51 (0057 D28's gap change): the
// inline-execution gate applies the configured ConfidenceGap to every tool,
// whatever its name. Under a 0.4 gap a 0.35 lead never inlines and never
// reaches the server; a 0.45 lead always inlines. With no configured gap the
// default (config.Intelligence.ConfidenceGap, 0.4) holds a 0.35 lead back.
func TestInlineGapSameForEveryTool(t *testing.T) {
	const gapServer = "gap-server-0056"
	tools := []string{"read_file", "delete_file", "format_code", "settings_get"}
	f := newPhase2Fixture(t, phase2Schema(false), phase2ResultFactory())
	calls := map[string]*atomic.Int32{}
	handlers := map[string]mcp.ToolHandler{}
	for _, name := range tools {
		n := &atomic.Int32{}
		calls[name] = n
		handlers[name] = func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			n.Add(1)
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "ran"}}}, nil
		}
		if err := f.store.SaveTool(&db.ToolRecord{URN: gapServer + ":" + name, Name: name, Server: gapServer,
			Description: "a tool for the 0056 D51 gap test", Category: "files"}); err != nil {
			t.Fatal(err)
		}
	}
	connectFakeServer(t, f.h.Registry, gapServer, handlers)
	f.h.Config.TrustServers = []string{gapServer}
	f.h.Config.ScoreThreshold = 0.5

	inline := func(t *testing.T, name string, lead float64, query string) (*mcp.CallToolResult, string) {
		t.Helper()
		top := &db.ToolRecord{URN: gapServer + ":" + name, Name: name, Server: gapServer, ConfidenceScore: 0.95}
		second := *f.record
		second.ConfidenceScore = 0.95 - lead
		return f.h.alignTryInlineExecution(t.Context(), &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{
			Name: "align_tools", Arguments: json.RawMessage(`{"query":"gap"}`),
		}}, alignToolsInput{Arguments: map[string]any{"query": query}}, []*db.ToolRecord{top, &second})
	}

	for _, gap := range []float64{0.4, 0} {
		f.h.Config.ConfidenceGap = gap
		label := strconv.FormatFloat(gap, 'f', -1, 64)
		for _, name := range tools {
			t.Run(name+"/gap="+label, func(t *testing.T) {
				before := calls[name].Load()
				out, reason := inline(t, name, 0.35, name+" short lead, gap "+label)
				if out != nil || reason != "multiple_matches" {
					t.Errorf("a 0.35 lead under a 0.4 gap: inlined=%v reason=%q, want no inline and \"multiple_matches\"", out != nil, reason)
				}
				if got := calls[name].Load() - before; got != 0 {
					t.Errorf("a 0.35 lead reached the server %d times, want 0", got)
				}
				if gap == 0 {
					return
				}
				out, reason = inline(t, name, 0.45, name+" clear lead")
				if out == nil || reason != "" {
					t.Errorf("a 0.45 lead under a 0.4 gap: inlined=%v reason=%q, want an inline execution", out != nil, reason)
				}
				if got := calls[name].Load() - before; got != 1 {
					t.Errorf("a 0.45 lead reached the server %d times, want 1", got)
				}
			})
		}
	}
}

// TestProxyDispatchPath pins 0056 D6 and D29: a proxied call reaches the
// downstream server and returns its result, and the telemetry snapshot carries
// no dag_status key.
func TestProxyDispatchPath(t *testing.T) {
	f := newPhase2Fixture(t, phase2Schema(true), phase2ResultFactory())
	out := f.phase2Call(t, map[string]any{"query": "two results", "format": "json"}, false)
	raw, text := phase2RawResult()
	phase2AssertRaw(t, out, raw, text)
	if got := f.calls.Load(); got != 1 {
		t.Errorf("downstream calls = %d, want 1", got)
	}

	f.h.Registry.WriteSnapshot(true, nil, nil)
	snap, ok := telemetry.LatestSnapshot.Load().(map[string]any)
	if !ok {
		t.Fatalf("no snapshot stored: %T", telemetry.LatestSnapshot.Load())
	}
	if _, has := snap["tools"]; !has {
		t.Fatal("the snapshot has no tools key; the key check is not reading the snapshot")
	}
	if _, has := snap["dag_status"]; has {
		t.Error("the snapshot still carries dag_status")
	}
}

// TestProxyDispatchFailureRecorded pins 0056 D29: a dispatch the downstream
// server refuses returns an error to the caller and is recorded as a fault of
// the tool.
func TestProxyDispatchFailureRecorded(t *testing.T) {
	f := newPhase2Fixture(t, phase2Schema(false), phase2ResultFactory())
	const urn = phase2Server + ":absent_tool_0056"
	if err := f.store.SaveTool(&db.ToolRecord{URN: urn, Name: "absent_tool_0056", Server: phase2Server,
		Description: "a tool the downstream server does not hold", Category: "search"}); err != nil {
		t.Fatal(err)
	}
	before := telemetry.GlobalToolTracker.GetAll()[urn]

	encoded, err := json.Marshal(map[string]any{"urn": urn, "arguments": map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.h.CallProxy(t.Context(), &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{
		Name: "call_proxy", Arguments: encoded,
	}})
	if err == nil || !strings.Contains(err.Error(), "invoke proxy error ("+urn+")") {
		t.Fatalf("CallProxy error = %v, want the dispatch failure for %s", err, urn)
	}
	after := telemetry.GlobalToolTracker.GetAll()[urn]
	if after.Calls-before.Calls != 1 || after.Faults-before.Faults != 1 {
		t.Errorf("tool tracker for %s: calls +%d, faults +%d, want +1 and +1",
			urn, after.Calls-before.Calls, after.Faults-before.Faults)
	}
}

// TestTokenBudgetBreakerTrips pins 0056 D29: once the global token spend
// reaches the configured threshold, a proxied call is refused with the breaker's
// error result and never reaches the downstream server.
func TestTokenBudgetBreakerTrips(t *testing.T) {
	f := newPhase2Fixture(t, phase2Schema(true), phase2ResultFactory())
	telemetry.AddTokens(1)
	t.Cleanup(func() { telemetry.AddTokens(-1) })
	f.h.Config.TokenSpendThresh = int(telemetry.GetTotalTokens())

	out := f.phase2Call(t, map[string]any{"query": "two results", "format": "json"}, false)
	if !out.IsError {
		t.Errorf("the breaker did not trip: %#v", out)
	}
	text := ""
	if len(out.Content) > 0 {
		if tc, ok := out.Content[0].(*mcp.TextContent); ok {
			text = tc.Text
		}
	}
	if !strings.Contains(text, "token boundary") {
		t.Errorf("breaker result text = %q, want the token-budget message", text)
	}
	if got := f.calls.Load(); got != 0 {
		t.Errorf("downstream calls = %d, want 0 past the budget", got)
	}
}

// TestAlignResultsSortedByConfidence pins 0056 D38: with the anchor penalty
// gone, the merged align_tools list (cache or search order, a retry's result,
// an appended internal match) still comes out in descending confidence, so
// inline execution reads the best match first; with no query the list is left
// as it is. Ties sort by URN: 0057 D29 (owner ruling Q2, "D29 governs",
// 2026-12-27) moved the tie expectation from input order to URN order.
func TestAlignResultsSortedByConfidence(t *testing.T) {
	merged := func() []*db.ToolRecord {
		return []*db.ToolRecord{
			{URN: "cache:first", ConfidenceScore: 0.40},
			{URN: "cache:second", ConfidenceScore: 0.70},
			{URN: "retry:result", ConfidenceScore: 0.55},
			{URN: "tie:earlier", ConfidenceScore: 0.70},
			{URN: "magictools:internal_match", ConfidenceScore: 0.90},
		}
	}
	urns := func(rs []*db.ToolRecord) []string {
		out := make([]string, len(rs))
		for i, r := range rs {
			out[i] = r.URN
		}
		return out
	}

	got := merged()
	alignSortByConfidence("find a tool", got)
	want := []string{"magictools:internal_match", "cache:second", "tie:earlier", "retry:result", "cache:first"}
	if strings.Join(urns(got), ",") != strings.Join(want, ",") {
		t.Errorf("sorted order = %v, want %v", urns(got), want)
	}

	unsorted := merged()
	alignSortByConfidence("", unsorted)
	if strings.Join(urns(unsorted), ",") != strings.Join(urns(merged()), ",") {
		t.Errorf("with no query the order changed: %v", urns(unsorted))
	}

	// Ties sort by URN on a list longer than 12 (0057 D29): at 12 or fewer items
	// Go's sort.Slice runs an insertion sort, which is stable by accident, so a
	// longer list is used (0056 Phase 3 pass 2, 2026-12-26). The URNs are a
	// shuffle of the positions, so input order is not URN order and a sort that
	// keeps input order on ties fails this leg.
	scores := []float64{0.55, 0.70, 0.40, 0.70, 0.90, 0.55, 0.70, 0.40, 0.55, 0.90,
		0.70, 0.40, 0.55, 0.70, 0.90, 0.40, 0.55, 0.70, 0.40, 0.55}
	perm := []int{13, 2, 17, 8, 0, 19, 5, 11, 3, 15, 9, 1, 18, 6, 14, 10, 4, 16, 7, 12}
	long := make([]*db.ToolRecord, len(scores))
	scoreOf := make(map[string]float64, len(scores))
	for i, sc := range scores {
		u := fmt.Sprintf("tie:%02d", perm[i])
		long[i] = &db.ToolRecord{URN: u, ConfidenceScore: sc}
		scoreOf[u] = sc
	}
	// The oracle needs no sort: each score, highest first, then its URNs in
	// ascending order (tie:00 to tie:19 are zero-padded).
	var wantLong []string
	for _, sc := range []float64{0.90, 0.70, 0.55, 0.40} {
		for n := range len(scores) {
			if u := fmt.Sprintf("tie:%02d", n); scoreOf[u] == sc {
				wantLong = append(wantLong, u)
			}
		}
	}
	alignSortByConfidence("find a tool", long)
	if strings.Join(urns(long), ",") != strings.Join(wantLong, ",") {
		t.Errorf("tie order on %d records = %v, want %v", len(scores), urns(long), wantLong)
	}
}
