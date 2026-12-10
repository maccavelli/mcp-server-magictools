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

func TestSelfCheckListsUnknownKeys(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	h, store, _, dir := newTestHandler(t)
	t.Cleanup(func() {
		store.Close()
		os.RemoveAll(dir)
	})

	load := func(name, body string) {
		t.Helper()
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := config.Load(path); err != nil {
			t.Fatalf("load %s: %v", name, err)
		}
	}

	load("config.yaml", "configuration:\n  squeezeLevel: 3\n")
	assertUnknownKeys(t, h, []map[string]string{{
		"key": "configuration.squeezelevel", "source": "config.yaml",
	}})

	load("mcp_config.json", `{
		"ideOnlyTopLevelMarker": true,
		"mcpServers": {"demo": {"command": "true", "mcpServerOnlyMarker": true}},
		"configuration": {"logLevel": "INFO", "overlayUnknownMarker": 1}
	}`)
	assertUnknownKeys(t, h, []map[string]string{{
		"key": "overlayUnknownMarker", "source": "ide_overlay",
	}})

	load("config.yaml", "configuration:\n  logLevel: INFO\n")
	assertUnknownKeys(t, h, []map[string]string{})

	mcpTools, err := os.ReadFile(filepath.Join("..", "..", "docs", "guides", "mcp-tools.md"))
	if err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile(filepath.Join("..", "..", "docs", "guides", "configuration.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !containsAll(string(mcpTools), "config.unknown_keys", "ide_overlay") {
		t.Error("mcp-tools.md missing config.unknown_keys or ide_overlay")
	}
	if !containsAll(string(guide), "config.unknown_keys", "ide_overlay") {
		t.Error("configuration.md missing config.unknown_keys or ide_overlay")
	}
}

func containsAll(text string, phrases ...string) bool {
	for _, phrase := range phrases {
		if !strings.Contains(text, phrase) {
			return false
		}
	}
	return true
}

func assertUnknownKeys(t *testing.T, h *OrchestratorHandler, want []map[string]string) {
	t.Helper()
	res, err := h.SelfCheck(context.Background(), &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Name: "self_check"},
	})
	if err != nil {
		t.Fatalf("SelfCheck: %v", err)
	}
	text := ""
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			text = tc.Text
		}
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		t.Fatalf("parse self_check: %v", err)
	}
	block, ok := payload["config"].(map[string]any)
	if !ok {
		t.Fatalf("config block = %#v, want an object with unknown_keys", payload["config"])
	}
	raw, ok := block["unknown_keys"].([]any)
	if !ok {
		t.Fatalf("unknown_keys = %#v, want a list", block["unknown_keys"])
	}
	if len(raw) != len(want) {
		t.Fatalf("unknown_keys = %#v, want %#v", raw, want)
	}
	for i, item := range want {
		got, ok := raw[i].(map[string]any)
		if !ok || got["key"] != item["key"] || got["source"] != item["source"] {
			t.Fatalf("unknown_keys[%d] = %#v, want %#v", i, raw[i], item)
		}
	}
}
