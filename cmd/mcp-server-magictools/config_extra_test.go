package main

import (
	"os"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/redact"
)

func TestConfigHelpers(t *testing.T) {
	// Credential display is redact.MaskSecret now, not a local maskKey. The
	// formats differ substantively: maskKey("short") returned "****hort",
	// revealing four of five characters, where MaskSecret reveals none below
	// its eight-rune threshold. See PLAN 0004 deviation D4.
	if got := redact.MaskSecret("123456789"); got != "••••••••6789" {
		t.Errorf("MaskSecret(\"123456789\") = %q", got)
	}
	if got := redact.MaskSecret("short"); got != "••••••••" {
		t.Errorf("MaskSecret(\"short\") = %q, want no revealed characters", got)
	}

	models := staticModelsForProvider("claude")
	if len(models) == 0 {
		t.Error("staticModelsForProvider failed")
	}

	if valOrDefault(10, 5) != 10 {
		t.Error("valOrDefault failed")
	}
	if valOrDefault(0, 5) != 5 {
		t.Error("valOrDefault failed")
	}

	if fileExists("/this/file/does/not/exist/ever") {
		t.Error("fileExists failed")
	}
}

// TestShowCurrentConfig exercises the display path with a configured tier,
// including the credential-kind fields, without a terminal.
func TestShowCurrentConfig(t *testing.T) {
	cfg := &config.Config{}
	cfg.Intelligence.Provider = "gemini"
	cfg.Intelligence.Model = "gemini-2.5-flash"
	cfg.Intelligence.APIKey = "123456789"
	cfg.Intelligence.ThinkingProvider = "ollama"
	cfg.Intelligence.ThinkingModel = "llama3.2"
	showCurrentConfig(cfg)
}

func TestEnsureInitialized(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "config-init-test")
	defer os.RemoveAll(tmpDir)

	err := ensureInitialized(tmpDir, tmpDir+"/config.yaml", tmpDir+"/servers.yaml", tmpDir+"/overrides.yaml", true)
	if err != nil {
		t.Error(err)
	}
}
