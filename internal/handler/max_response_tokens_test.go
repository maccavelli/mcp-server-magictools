package handler

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/config"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestUpdateConfigSchemaHasNoSqueezeLevel(t *testing.T) {
	props := updateConfigProperties(t)
	for _, item := range props["key"].(map[string]any)["enum"].([]any) {
		if item == "squeezeLevel" {
			t.Fatal("update_config enum still lists squeezeLevel")
		}
	}
}

func TestUpdateConfigMaxResponseTokens(t *testing.T) {
	props := updateConfigProperties(t)
	var keys []string
	for _, item := range props["key"].(map[string]any)["enum"].([]any) {
		keys = append(keys, item.(string))
	}
	if !strings.Contains(strings.Join(keys, ","), "maxResponseTokens") {
		t.Fatalf("enum = %v, want maxResponseTokens", keys)
	}
	value := props["value"].(map[string]any)
	desc, _ := value["description"].(string)
	if !strings.Contains(desc, "maxResponseTokens") {
		t.Fatalf("description missing maxResponseTokens: %s", desc)
	}
	if value["minimum"] != float64(0) || value["maximum"] != float64(6000) {
		t.Fatalf("minimum=%v maximum=%v, want 0 and 6000", value["minimum"], value["maximum"])
	}
	cfg := &config.Config{}
	if _, err := cfg.UpdateConfigValue("maxResponseTokens", "5000"); err != nil {
		t.Fatal(err)
	}
	if cfg.MaxResponseTokens != 5000 {
		t.Fatalf("setting 5000 stored %d", cfg.MaxResponseTokens)
	}
}

func TestOptimisationOffBypassesEveryResponse(t *testing.T) {
	h, store, _, tmpDir := newTestHandler(t)
	defer os.RemoveAll(tmpDir)
	defer store.Close()
	h.Config.MaxResponseTokens = 0
	h.Config.NoOptimize = true
	ps := &ProxyService{Handler: h}
	res := &mcp.CallToolResult{
		StructuredContent: map[string]any{"payload": strings.Repeat("y", 80)},
		Content:           []mcp.Content{&mcp.TextContent{Text: "keep-me"}},
	}
	out, _ := ps.applyMinificationStage(context.Background(), res, "server", "tool", false, 0, 100, nil)
	if out.Meta == nil || out.Meta["bypass_minification"] != true {
		t.Fatalf("off did not bypass the response stage: %#v", out.Meta)
	}
	if out.StructuredContent == nil {
		t.Fatal("off still minified the call")
	}

	budget := transformToHybrid([]byte(`{"payload":"`+strings.Repeat("y", 450)+`"}`), 100)
	if strings.Contains(budget, "```json:data") {
		t.Fatal("a 100-token budget still inlined a payload above 400 characters")
	}
}

func updateConfigProperties(t *testing.T) map[string]any {
	t.Helper()
	var tools []map[string]any
	if err := json.Unmarshal(InternalToolsInventoryJSON, &tools); err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools {
		if tool["name"] != "update_config" {
			continue
		}
		schema := tool["inputSchema"].(map[string]any)
		return schema["properties"].(map[string]any)
	}
	t.Fatal("update_config missing")
	return nil
}

func TestTransformToHybridZeroDoesNotUseFallback(t *testing.T) {
	raw := []byte(`{"payload":"` + strings.Repeat("y", 80) + `"}`)
	if md := transformToHybrid(raw, 0); strings.Contains(md, "```json:data") {
		t.Fatal("token limit 0 still inlines json:data; the 1000 fallback is present")
	}
}

func TestMaxResponseTokensBootBudgetReachesHybrid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("configuration:\n  maxResponseTokens: 100\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxResponseTokens != 100 {
		t.Fatalf("boot stored %d, want 100", cfg.MaxResponseTokens)
	}
	over := transformToHybrid([]byte(`{"payload":"`+strings.Repeat("y", 450)+`"}`), cfg.MaxResponseTokens)
	if strings.Contains(over, "```json:data") {
		t.Fatal("boot budget was stored but a payload above 400 characters was still inlined")
	}
}
