package handler

// 0062 rows RC7, RC9, RC10 and RC11: the four diagnostic tools answer with no Recall part.

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/maccavelli/mcp-server-magictools/internal/client"
	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// diagnostics0062Handler is a handler over a fresh store, with the vector engine off for the test's duration.
func diagnostics0062Handler(t *testing.T, cfg *config.Config) *OrchestratorHandler {
	t.Helper()
	saved := vector.GlobalEngine
	vector.GlobalEngine = nil
	t.Cleanup(func() { vector.GlobalEngine = saved })

	dir := t.TempDir()
	store, err := db.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	store.Cache = db.NewRegistryCache(10)
	t.Cleanup(func() { _ = store.Close() })
	alignCache, err := lru.New[string, *AlignCacheEntry](10)
	if err != nil {
		t.Fatal(err)
	}
	return &OrchestratorHandler{
		Config:     cfg,
		Registry:   client.NewWarmRegistry(dir, store, cfg),
		Store:      store,
		Responses:  db.NewResponseCache(10),
		AlignCache: alignCache,
		Telemetry:  telemetry.NewTracker(),
	}
}

func diagnostics0062Call(t *testing.T, args map[string]any) *mcp.CallToolRequest {
	t.Helper()
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	return &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Arguments: raw}}
}

func diagnostics0062Text(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if res == nil || len(res.Content) != 1 {
		t.Fatalf("result %+v: want one content block", res)
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content %T: want text", res.Content[0])
	}
	return tc.Text
}

// TestQueryComplianceVectorOffIsError pins RC7: with vector search off, query_compliance is an error with exactly
// one sentence and no keyword fallback.
func TestQueryComplianceVectorOffIsError(t *testing.T) {
	h := diagnostics0062Handler(t, &config.Config{})
	res, err := h.QueryCompliance(context.Background(), diagnostics0062Call(t, map[string]any{"query": "error handling"}))
	if err != nil {
		t.Fatalf("FAIL [RC7] QueryCompliance: %v", err)
	}
	const want = "Vector Intelligence Offline. Set LLM API Environment Variables securely to unlock Hydrator Database mapping."
	if got := diagnostics0062Text(t, res); !res.IsError || got != want {
		t.Errorf("FAIL [RC7] IsError=%v text %q, want IsError=true and %q", res.IsError, got, want)
	}
}

// TestHealthReportHasNoHistoricalTrends pins RC9: get_health_report carries servers and no historical_trends.
func TestHealthReportHasNoHistoricalTrends(t *testing.T) {
	h := diagnostics0062Handler(t, &config.Config{})
	res, err := h.GetHealthReport(context.Background(), diagnostics0062Call(t, map[string]any{}))
	if err != nil {
		t.Fatalf("FAIL [RC9] GetHealthReport: %v", err)
	}
	var report map[string]any
	if err := json.Unmarshal([]byte(diagnostics0062Text(t, res)), &report); err != nil {
		t.Fatalf("FAIL [RC9] report is not JSON: %v", err)
	}
	if _, ok := report["historical_trends"]; ok {
		t.Errorf("FAIL [RC9] report carries historical_trends: %v", report)
	}
	if _, ok := report["servers"]; !ok || len(report) != 1 {
		t.Errorf("FAIL [RC9] report keys %v, want servers only", report)
	}
}

// TestAnalyzeSystemLogsErrorHasNoHistoricalContext pins RC10: with severity ERROR the answer holds the filtered log
// lines and no "Historical Context" lines.
func TestAnalyzeSystemLogsErrorHasNoHistoricalContext(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "magictools.log")
	lines := "level=INFO msg=started\nlevel=ERROR msg=boom\nlevel=WARN msg=slow\nlevel=ERROR msg=bang\n"
	if err := os.WriteFile(logPath, []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	h := diagnostics0062Handler(t, &config.Config{LogPath: logPath})
	res, err := h.AnalyzeSystemLogs(context.Background(), diagnostics0062Call(t, map[string]any{"severity": "ERROR", "lines": 10}))
	if err != nil {
		t.Fatalf("FAIL [RC10] AnalyzeSystemLogs: %v", err)
	}
	text := diagnostics0062Text(t, res)
	if strings.Contains(text, "Historical Context") {
		t.Errorf("FAIL [RC10] answer carries a Historical Context line:\n%s", text)
	}
	if !strings.HasSuffix(text, "```\n\n```\nlevel=ERROR msg=boom\nlevel=ERROR msg=bang\n```") {
		t.Errorf("FAIL [RC10] answer does not end with exactly the two ERROR lines:\n%s", text)
	}
}

// TestSelfCheckHasNoSessionMemory pins RC11: self_check carries no session_memory key.
func TestSelfCheckHasNoSessionMemory(t *testing.T) {
	h := diagnostics0062Handler(t, &config.Config{})
	res, err := h.SelfCheck(context.Background(), &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "self_check"}})
	if err != nil {
		t.Fatalf("FAIL [RC11] SelfCheck: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(diagnostics0062Text(t, res)), &payload); err != nil {
		t.Fatalf("FAIL [RC11] self_check is not JSON: %v", err)
	}
	if _, ok := payload["session_memory"]; ok {
		t.Errorf("FAIL [RC11] self_check carries session_memory: %v", payload["session_memory"])
	}
	if _, ok := payload["system"]; !ok {
		t.Errorf("FAIL [RC11] self_check lost its system block: %v", payload)
	}
}
