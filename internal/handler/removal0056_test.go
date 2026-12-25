package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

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

// TestNoPipelineSymbols pins 0056 D1: outside the records and D43's file
// list, no tracked or unignored file names the executor or its session store.
func TestNoPipelineSymbols(t *testing.T) {
	pattern := regexp.MustCompile(`execute_pipeline|ExecutePipeline|pipeline_session`)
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
