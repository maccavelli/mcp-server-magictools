//go:build magictoolstestseam

package main

import (
	"bytes"
	"fmt"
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

const absentRPMConfigYAML = "configuration:\n  intelligence:\n    provider: gemini\n    model: gemini-2.5-flash\n    api_key: fake-key\n    shared_llm_enabled: true\n"

const explicitZeroRPMConfigYAML = absentRPMConfigYAML + "    max_rpm: 0\n"

// TestBackplaneAbsentRPMDefaults60 pins row R2.
// An absent max_rpm loads as 60 and the pool runs at 1 token per second.
// An explicit max_rpm: 0 still loads as 0.
func TestBackplaneAbsentRPMDefaults60(t *testing.T) {
	t.Run("absent key", func(t *testing.T) {
		cfg, pool := loadRPMConfig(t, absentRPMConfigYAML)
		if cfg.Intelligence.MaxRPM != 60 {
			t.Fatalf("MaxRPM = %d, want 60", cfg.Intelligence.MaxRPM)
		}
		if got := llm.LimiterLimit(pool); got != rate.Limit(1) {
			t.Fatalf("limiter limit = %v, want 1 token/sec", got)
		}
	})

	t.Run("explicit zero", func(t *testing.T) {
		cfg, pool := loadRPMConfig(t, explicitZeroRPMConfigYAML)
		if cfg.Intelligence.MaxRPM != 0 {
			t.Fatalf("MaxRPM = %d, want 0", cfg.Intelligence.MaxRPM)
		}
		if got := llm.LimiterLimit(pool); got != rate.Inf {
			t.Fatalf("limiter limit = %v, want rate.Inf", got)
		}
	})
}

// TestBackplaneNegativeRPMDefaults60 pins row R3.
// A negative max_rpm builds the limiter at 60 requests per minute.
func TestBackplaneNegativeRPMDefaults60(t *testing.T) {
	for _, rpm := range []int{-1, -5} {
		t.Run(fmt.Sprintf("rpm %d", rpm), func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Intelligence.Provider = "gemini"
			cfg.Intelligence.Model = "gemini-2.5-flash"
			cfg.Intelligence.APIKey = "fake-key"
			cfg.Intelligence.MaxRPM = rpm

			pool, err := llm.NewPool(cfg)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { pool.Close() })
			if got := llm.LimiterLimit(pool); got != rate.Limit(1) {
				t.Fatalf("limiter limit = %v, want 1 token/sec", got)
			}
		})
	}
}

func loadRPMConfig(t *testing.T, body string) (*config.Config, *llm.Pool) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(config.EnvDBPath, filepath.Join(dir, "db"))
	t.Setenv(config.EnvConfigDir, filepath.Join(dir, "cfgdir"))
	t.Setenv(config.EnvConfigPath, "")
	const envKey = "MAGIC_TOOLS_CONFIGURATION_INTELLIGENCE_MAX_RPM"
	prev, had := os.LookupEnv(envKey)
	if err := os.Unsetenv(envKey); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if had {
			_ = os.Setenv(envKey, prev)
		}
	})

	path := filepath.Join(dir, "config.yaml")
	raw := []byte(body)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.New("test", path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, raw) {
		t.Fatalf("config.New wrote config.yaml:\n%s", got)
	}
	pool, err := llm.NewPool(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	return cfg, pool
}
