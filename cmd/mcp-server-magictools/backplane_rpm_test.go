//go:build magictoolstestseam

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/time/rate"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/llm"
)

const zeroRPMConfigYAML = "configuration:\n  intelligence:\n    shared_llm_enabled: true\n    max_rpm: 30\n"

// TestBackplaneZeroRPMUnlimited pins row R1.
// A typed 0 in the backplane step is stored as max_rpm: 0.
// A pool built with that 0 uses an unlimited limiter.
func TestBackplaneZeroRPMUnlimited(t *testing.T) {
	t.Run("typed zero persisted", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "config.yaml")
		if err := os.WriteFile(path, []byte(zeroRPMConfigYAML), 0o600); err != nil {
			t.Fatal(err)
		}
		configureGlobals(t, path)

		prev := promptLine
		promptLine = func(text, preset string) (string, error) {
			if strings.Contains(text, "Max RPM") {
				return "0", nil
			}
			return preset, nil
		}
		t.Cleanup(func() { promptLine = prev })

		prompter := &scriptedPrompter{
			t: t,
			steps: []promptStep{
				{kind: promptSelect, match: "4) Shared"},
				{kind: promptSelect, match: "Keep current"},
				{kind: promptSelect, match: "6) Save"},
			},
		}
		installWizardSeam(t, prompter, nil)
		if err := runConfigure(configureCmd, nil); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "max_rpm: 0\n") {
			t.Fatalf("config.yaml = %s, want a max_rpm: 0 line", data)
		}
		decoded, err := config.DecodeConfiguration(data)
		if err != nil {
			t.Fatal(err)
		}
		if decoded.Intelligence.MaxRPM != 0 {
			t.Fatalf("MaxRPM = %d, want 0", decoded.Intelligence.MaxRPM)
		}
	})

	t.Run("pool unlimited", func(t *testing.T) {
		cfg := &config.Config{}
		cfg.Intelligence.Provider = "gemini"
		cfg.Intelligence.Model = "gemini-2.5-flash"
		cfg.Intelligence.APIKey = "fake-key"
		cfg.Intelligence.MaxRPM = 0

		pool, err := llm.NewPool(cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { pool.Close() })
		if got := llm.LimiterLimit(pool); got != rate.Inf {
			t.Fatalf("limiter limit = %v, want rate.Inf", got)
		}
	})
}
