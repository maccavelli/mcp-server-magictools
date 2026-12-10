package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateConfigRejectsSqueezeLevel(t *testing.T) {
	cfg := &Config{}
	_, err := cfg.UpdateConfigValue("squeezeLevel", "3")
	if err == nil || !strings.Contains(err.Error(), "unsupported config key") {
		t.Fatalf("squeezeLevel error = %v, want unsupported config key", err)
	}
}

func TestMaxResponseTokensDefault(t *testing.T) {
	t.Run("viper", func(t *testing.T) {
		cfg := loadTokensFixture(t, "config.yaml", "configuration:\n  logLevel: INFO\n")
		if cfg.MaxResponseTokens != 5000 || cfg.NoOptimize {
			t.Fatalf("absent viper maxResponseTokens = %d noOptimize=%v, want 5000 and optimisation on", cfg.MaxResponseTokens, cfg.NoOptimize)
		}
	})
	t.Run("json overlay", func(t *testing.T) {
		cfg := loadTokensFixture(t, "mcp_config.json", `{"mcpServers":{},"configuration":{"logLevel":"INFO"}}`)
		if cfg.MaxResponseTokens != 5000 || cfg.NoOptimize {
			t.Fatalf("absent overlay maxResponseTokens = %d noOptimize=%v, want 5000 and optimisation on", cfg.MaxResponseTokens, cfg.NoOptimize)
		}
	})
}

func TestAbsentDiffersFromZero(t *testing.T) {
	absent := loadTokensFixture(t, "config.yaml", "configuration:\n  logLevel: INFO\n")
	zero := loadTokensFixture(t, "config.yaml", "configuration:\n  maxResponseTokens: 0\n")
	if absent.MaxResponseTokens == zero.MaxResponseTokens {
		t.Fatalf("absent and zero both resolved to %d", absent.MaxResponseTokens)
	}
	if absent.MaxResponseTokens != 5000 || absent.NoOptimize {
		t.Fatalf("absent = %d noOptimize=%v, want 5000 on", absent.MaxResponseTokens, absent.NoOptimize)
	}
	if zero.MaxResponseTokens != 0 || !zero.NoOptimize {
		t.Fatalf("zero = %d noOptimize=%v, want 0 off", zero.MaxResponseTokens, zero.NoOptimize)
	}
}

func TestMaxResponseTokensBootEqualsRuntime(t *testing.T) {
	boot := loadTokensFixture(t, "config.yaml", "configuration:\n  maxResponseTokens: 1234\n")
	runtime := &Config{}
	if _, err := runtime.UpdateConfigValue("maxResponseTokens", "1234"); err != nil {
		t.Fatalf("runtime: %v", err)
	}
	if boot.MaxResponseTokens != 1234 || runtime.MaxResponseTokens != 1234 {
		t.Fatalf("boot %d runtime %d, want 1234", boot.MaxResponseTokens, runtime.MaxResponseTokens)
	}
	if boot.NoOptimize || runtime.NoOptimize {
		t.Fatalf("budget must leave optimisation on (boot %v runtime %v)", boot.NoOptimize, runtime.NoOptimize)
	}
}

func TestMaxResponseTokensSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("configuration:\n  logLevel: INFO\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.UpdateConfigValue("maxResponseTokens", "1234"); err != nil {
		t.Fatal(err)
	}
	cfg.ConfigPath = path
	if err := cfg.SaveConfiguration(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "maxResponseTokens: 1234") {
		t.Fatalf("saved config missing budget:\n%s", data)
	}
	reloaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.MaxResponseTokens != 1234 {
		t.Fatalf("reloaded %d, want 1234", reloaded.MaxResponseTokens)
	}
}

func TestMaxResponseTokensInvalid(t *testing.T) {
	for _, raw := range []string{"-1", "2.5", "abc"} {
		t.Run(raw, func(t *testing.T) {
			bootPath := filepath.Join(t.TempDir(), "config.yaml")
			body := "configuration:\n  maxResponseTokens: " + raw + "\n"
			if raw == "abc" {
				body = "configuration:\n  maxResponseTokens: \"abc\"\n"
			}
			if err := os.WriteFile(bootPath, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			_, bootErr := Load(bootPath)
			_, runtimeErr := (&Config{}).UpdateConfigValue("maxResponseTokens", raw)
			if bootErr == nil || runtimeErr == nil {
				t.Fatalf("boot %v runtime %v, want both to reject %s", bootErr, runtimeErr, raw)
			}
			if !strings.Contains(bootErr.Error(), "maxResponseTokens") || bootErr.Error() != runtimeErr.Error() {
				t.Fatalf("boot %q runtime %q, want the same message naming maxResponseTokens", bootErr.Error(), runtimeErr.Error())
			}
		})
	}
}

func TestOptimisationOffSameAtBootAndRuntime(t *testing.T) {
	boot := loadTokensFixture(t, "config.yaml", "configuration:\n  maxResponseTokens: 0\n")
	runtime := &Config{MaxResponseTokens: 5000}
	if _, err := runtime.UpdateConfigValue("maxResponseTokens", "0"); err != nil {
		t.Fatalf("runtime: %v", err)
	}
	if boot.MaxResponseTokens != 0 || !boot.NoOptimize {
		t.Fatalf("boot = %d noOptimize=%v, want 0 off", boot.MaxResponseTokens, boot.NoOptimize)
	}
	if runtime.MaxResponseTokens != 0 || !runtime.NoOptimize {
		t.Fatalf("runtime = %d noOptimize=%v, want 0 off", runtime.MaxResponseTokens, runtime.NoOptimize)
	}
}

func TestMaxResponseTokensAboveCapRejected(t *testing.T) {
	_, bootErr := Load(writeTokensFixture(t, "config.yaml", "configuration:\n  maxResponseTokens: 6001\n"))
	_, runtimeErr := (&Config{}).UpdateConfigValue("maxResponseTokens", "6001")
	if bootErr == nil || runtimeErr == nil {
		t.Fatalf("boot %v runtime %v, want both to reject 6001", bootErr, runtimeErr)
	}
	if bootErr.Error() != runtimeErr.Error() {
		t.Fatalf("boot %q runtime %q", bootErr.Error(), runtimeErr.Error())
	}
	msg := bootErr.Error()
	if !strings.Contains(msg, "maxResponseTokens") || !strings.Contains(msg, "6000") || !strings.Contains(msg, "24,000") {
		t.Fatalf("message %q must name the key and the 6000-token / 24,000-byte cap", msg)
	}
	accepted := loadTokensFixture(t, "config.yaml", "configuration:\n  maxResponseTokens: 6000\n")
	if accepted.MaxResponseTokens != 6000 || accepted.NoOptimize {
		t.Fatalf("6000 resolved to %d noOptimize=%v", accepted.MaxResponseTokens, accepted.NoOptimize)
	}
}

func TestTemplateDescribesMaxResponseTokens(t *testing.T) {
	docs, err := os.ReadFile(filepath.Join("..", "..", "docs", "guides", "configuration.md"))
	if err != nil {
		t.Fatal(err)
	}
	inventory, err := os.ReadFile(filepath.Join("..", "handler", "inventory.go"))
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"template":      defaultConfigTemplate,
		"configuration": string(docs),
		"update_config": string(inventory),
	} {
		for _, phrase := range []string{"maxResponseTokens", "json:data", "5000 tokens", "6000", "optimisation off", "unknown key", "format enum"} {
			if !strings.Contains(text, phrase) {
				t.Errorf("%s missing %q", name, phrase)
			}
		}
		if strings.Contains(text, "maximum concurrent sub-server") {
			t.Errorf("%s still describes squeezeLevel as concurrency", name)
		}
	}
}

func loadTokensFixture(t *testing.T, name, body string) *Config {
	t.Helper()
	cfg, err := Load(writeTokensFixture(t, name, body))
	if err != nil {
		t.Fatalf("load %s: %v", name, err)
	}
	return cfg
}

func writeTokensFixture(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
