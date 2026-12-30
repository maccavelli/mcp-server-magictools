package config

// 0057 Phase 3, pass 7, rows W28-W38: a provider URL carrying a credential is refused when the configuration loads,
// and the error never shows it. Every credential here is synthetic and begins "zz".

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var providerURLKeys = []string{"api_url", "thinking_api_url", "embedding_api_url"}

func intelligenceYAML(values map[string]string) string {
	var b strings.Builder
	b.WriteString("configuration:\n  logLevel: INFO\n  intelligence:\n    provider: openai\n")
	for _, key := range providerURLKeys {
		if value, ok := values[key]; ok {
			b.WriteString("    " + key + ": \"" + value + "\"\n")
		}
	}
	return b.String()
}

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertNoSecret(t *testing.T, row, text string) {
	t.Helper()
	if strings.Contains(text, "zz") {
		t.Errorf("FAIL [%s] the text holds part of the URL: %s", row, text)
	}
}

func TestProviderURLCredentialRefused(t *testing.T) {
	cases := []struct{ row, name, url string }{
		{"W28", "user only", "http://zzuser@llm.invalid/v1"},
		{"W28", "user and password", "https://zzuser:zzpass@llm.invalid/v1"},
		{"W28", "no scheme", "zzuser:zzpass@llm.invalid:11434"},
		{"W28", "scheme-relative", "//zzuser:zzpass@llm.invalid"},
		{"W28", "one slash", "http:/zzuser@llm.invalid"},
		{"W28", "unparseable password", "http://zzuser:zz pass@llm.invalid"},
		{"W28", "padded", "  http://zzuser:zzpass@llm.invalid  "},
		{"W28", "padded scheme-relative", "  //zzuser:zzpass@llm.invalid"},
		{"W29", "empty userinfo", "http://@zzhost.invalid/v1"},
		{"W29", "empty user and password", "http://:@zzhost.invalid/v1"},
		{"W30", "encoded at in the user", "http://zzuser%40corp.invalid/v1"},
		{"W30", "encoded at before the host", "http://zzuser:zzpass%40llm.invalid"},
		{"W31", "digits then a slash", "http://zzuser:12/zzpass@llm.invalid"},
		{"W31", "a slash in the password", "http://zzuser:zz/pass@llm.invalid"},
		{"W31", "a hash in the password", "http://zzuser:zz#pass@llm.invalid"},
		{"W31", "port and at in the path", "http://zzhost.invalid:8080/a@b"},
		{"W32", "key", "https://llm.invalid/v1?key=zzkey"},
		{"W32", "api_key", "https://llm.invalid/v1?api_key=zzkey"},
		{"W32", "token", "https://llm.invalid/v1?token=zzkey"},
		{"W32", "unlisted name", "https://llm.invalid/v1?zz=1"},
		{"W32", "bare question mark", "https://zzhost.invalid/v1?"},
		{"W32", "no scheme query", "zzhost.invalid?key=zzkey"},
	}
	for _, tc := range cases {
		t.Run(tc.row+" "+tc.name, func(t *testing.T) {
			_, err := Load(writeConfigFile(t, intelligenceYAML(map[string]string{"api_url": tc.url})))
			if err == nil {
				t.Errorf("FAIL [%s] %s: the configuration loaded", tc.row, tc.name)
				return
			}
			assertNoSecret(t, tc.row, strings.ReplaceAll(err.Error(), os.TempDir(), ""))
		})
	}
}

// TestProviderURLAtInPathSaysWhat is W31's message for a URL that need hold no credential: it names what was refused
// and how to write it.
func TestProviderURLAtInPathSaysWhat(t *testing.T) {
	_, err := Load(writeConfigFile(t, intelligenceYAML(map[string]string{"api_url": "http://zzhost.invalid:8080/a@b"})))
	if err == nil || !strings.Contains(err.Error(), `an "@" in its path`) || !strings.Contains(err.Error(), "%40") ||
		strings.Contains(err.Error(), "user information") {
		t.Errorf("FAIL [W31] the refusal does not say what was refused: %v", err)
	}
}

func TestProviderURLAccepted(t *testing.T) {
	for name, url := range map[string]string{
		"empty":                  "",
		"host and port":          "http://localhost:11434",
		"path":                   "https://llm.invalid/v1/",
		"IPv6":                   "http://[::1]:11434/v1",
		"no scheme":              "localhost:11434",
		"at in the path":         "http://llm.invalid/a@b",
		"encoded at in the path": "http://llm.invalid/a%40b",
		"encoded question mark":  "http://llm.invalid/a%3Fb",
	} {
		t.Run(name, func(t *testing.T) {
			values := map[string]string{"api_url": url, "thinking_api_url": url, "embedding_api_url": url}
			cfg, err := Load(writeConfigFile(t, intelligenceYAML(values)))
			if err != nil {
				t.Errorf("FAIL [W33] %s: refused: %v", name, err)
				return
			}
			ie := cfg.Intelligence
			if ie.APIURL != url || ie.ThinkingAPIURL != url || ie.EmbeddingAPIURL != url {
				t.Errorf("FAIL [W33] %s: changed to %q %q %q", name, ie.APIURL, ie.ThinkingAPIURL, ie.EmbeddingAPIURL)
			}
		})
	}
}

func TestProviderURLEveryFieldNamed(t *testing.T) {
	keyFields := map[string]string{"api_url": "intelligence.api_key", "thinking_api_url": "intelligence.thinking_api_key",
		"embedding_api_url": "intelligence.embedding_api_key"}
	const bad = "http://zzuser:zzpass@llm.invalid"
	check := func(t *testing.T, fields ...string) {
		t.Helper()
		values := map[string]string{}
		for _, field := range fields {
			values[field] = bad
		}
		path := writeConfigFile(t, intelligenceYAML(values))
		_, err := Load(path)
		if err == nil {
			t.Errorf("FAIL [W34] %v: the configuration loaded", fields)
			return
		}
		msg := err.Error()
		if !strings.Contains(msg, path) {
			t.Errorf("FAIL [W34] %v: the file is not named: %s", fields, msg)
		}
		for _, field := range fields {
			if !strings.Contains(msg, "configuration.intelligence."+field+" ") || !strings.Contains(msg, keyFields[field]) {
				t.Errorf("FAIL [W34] %s or its key field is not named: %s", field, msg)
			}
		}
		assertNoSecret(t, "W34", strings.ReplaceAll(msg, path, ""))
	}
	for _, field := range providerURLKeys {
		t.Run(field, func(t *testing.T) { check(t, field) })
	}
	t.Run("all", func(t *testing.T) { check(t, providerURLKeys...) })
}

func TestProviderURLFromEnvironment(t *testing.T) {
	load := func(t *testing.T, content string) (*Config, error) {
		t.Helper()
		t.Setenv(EnvDBPath, t.TempDir())
		return New("test", writeConfigFile(t, content))
	}
	for _, key := range providerURLKeys {
		variable := "MAGIC_TOOLS_CONFIGURATION_INTELLIGENCE_" + strings.ToUpper(key)
		t.Run("override "+key, func(t *testing.T) {
			t.Setenv(variable, "http://zzuser:zzpass@llm.invalid")
			_, err := load(t, intelligenceYAML(map[string]string{key: "http://llm.invalid"}))
			if err == nil {
				t.Errorf("FAIL [W35] %s: the configuration loaded", variable)
				return
			}
			if !strings.Contains(err.Error(), variable) {
				t.Errorf("FAIL [W35] the variable is not named: %v", err)
			}
			if strings.Contains(err.Error(), "zzuser") || strings.Contains(err.Error(), "zzpass") {
				t.Errorf("FAIL [W35] the error holds the credential: %v", err)
			}
		})
	}
	t.Run("a key the file lacks", func(t *testing.T) {
		t.Setenv("MAGIC_TOOLS_CONFIGURATION_INTELLIGENCE_API_URL", "http://zzuser:zzpass@llm.invalid")
		cfg, err := load(t, intelligenceYAML(nil))
		if err != nil || cfg.Intelligence.APIURL != "" {
			t.Errorf("FAIL [W35] an unread variable changed the load: %v", err)
		}
	})
	t.Run("the file at upgrade", func(t *testing.T) {
		_, err := load(t, intelligenceYAML(map[string]string{"api_url": "http://zzuser:zzkey@llm.invalid"}))
		if err == nil || strings.Contains(err.Error(), "zzkey") {
			t.Errorf("FAIL [W36] New with the file's URL: %v", err)
		}
	})
}

// reloadForbidden is the watcher's handler; a refused reload must not reach OnConfigReloaded.
type reloadForbidden struct {
	ConfigChangeHandler
	t *testing.T
}

func (h reloadForbidden) OnConfigReloaded(*Config) {
	h.t.Error("FAIL [W37] the refused reload was applied")
}
func (h reloadForbidden) OnMCPLogLevelChanged(string, string) {}
func (h reloadForbidden) OnOverridesUpdated([]string)         {}
func (h reloadForbidden) OnServerPromoted(string)             {}
func (h reloadForbidden) OnServerDemoted(string)              {}
func (h reloadForbidden) OnServerUpdated(string)              {}

func TestProviderURLHotReloadKeepsRunning(t *testing.T) {
	path := writeConfigFile(t, intelligenceYAML(map[string]string{"api_url": "http://llm.invalid"}))
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(intelligenceYAML(map[string]string{"api_url": "http://zzuser:zzpass@llm.invalid"}),
		"logLevel: INFO", "logLevel: DEBUG", 1)
	if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	if reloaded, err := cfg.Reload(); err == nil {
		t.Errorf("FAIL [W37] Reload accepted the URL: %v", reloaded != nil)
	} else if strings.Contains(err.Error(), "zzpass") {
		t.Errorf("FAIL [W37] Reload's error holds the credential: %v", err)
	}
	NewWatcher(cfg.Viper(), cfg, reloadForbidden{t: t}).Reload()

	if cfg.Intelligence.APIURL != "http://llm.invalid" || cfg.LogLevel != "INFO" {
		t.Errorf("FAIL [W37] the running configuration changed: logLevel %q", cfg.LogLevel)
	}
	if !strings.Contains(logged.String(), "failed to reload config") {
		t.Errorf("FAIL [W37] the failed reload is not logged: %s", logged.String())
	}
	if strings.Contains(logged.String(), "zzuser") || strings.Contains(logged.String(), "zzpass") {
		t.Errorf("FAIL [W37] a log record holds the credential: %s", logged.String())
	}
}

func TestProviderURLNeverSaved(t *testing.T) {
	const bad = "http://zzuser:zzpass@llm.invalid"
	patches := map[string]ConfigurationPatch{
		"api_url":           {Fast: FastTierPatch{APIURL: Set(bad)}},
		"thinking_api_url":  {Thinking: ThinkingTierPatch{ThinkingAPIURL: Set(bad)}},
		"embedding_api_url": {Embedding: EmbeddingPatch{EmbeddingAPIURL: Set(bad)}},
	}
	for name, patch := range patches {
		t.Run(name, func(t *testing.T) {
			content := intelligenceYAML(nil)
			path := writeConfigFile(t, content)
			_, err := NewStore(Paths{Config: path}).Apply(context.Background(), patch)
			if err == nil {
				t.Errorf("FAIL [W38] %s was saved", name)
			} else if strings.Contains(err.Error(), "zzpass") {
				t.Errorf("FAIL [W38] the error holds the credential: %v", err)
			}
			after, readErr := os.ReadFile(path)
			if readErr != nil || string(after) != content {
				t.Errorf("FAIL [W38] the file changed (%v)", readErr)
			}
		})
	}
}
