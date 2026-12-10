package config

import (
	"bytes"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func TestUnknownYAMLKeyWarnedOnce(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	buf := captureUnknownKeyLog(t)
	body := "configuration:\n  squeezeLevel: 3\n"
	path := writeTokensFixture(t, "config.yaml", body)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "squeezeLevel:") {
		t.Fatalf("file dropped squeezeLevel:\n%s", data)
	}
	if cfg.MaxResponseTokens != 5000 || cfg.NoOptimize {
		t.Fatalf("squeezeLevel resolved to %d noOptimize=%v, want 5000 and not an alias", cfg.MaxResponseTokens, cfg.NoOptimize)
	}
	got := parseUnknownKeyWarnings(buf.String())
	if len(got) != 1 || got[0].Key != "configuration.squeezelevel" || got[0].Source != "config.yaml" {
		t.Fatalf("warnings = %#v, want one configuration.squeezelevel from config.yaml", got)
	}
}

func TestUnknownOverlayKeyWarnedOnce(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	buf := captureUnknownKeyLog(t)
	body := `{
		"ideOnlyTopLevelMarker": true,
		"mcpServers": {"demo": {"command": "true", "mcpServerOnlyMarker": true}},
		"configuration": {"LogLevel": "INFO", "maxResponseTokens": 222, "overlayUnknownMarker": 1}
	}`
	cfg := loadTokensFixture(t, "mcp_config.json", body)
	if cfg.MaxResponseTokens != 222 || cfg.LogLevel != "INFO" {
		t.Fatalf("overlay known keys = tokens %d log %q, want 222 and INFO", cfg.MaxResponseTokens, cfg.LogLevel)
	}
	log := buf.String()
	if strings.Contains(log, "ideOnlyTopLevelMarker") || strings.Contains(log, "mcpServerOnlyMarker") {
		t.Fatalf("overlay scan warned about keys outside configuration:\n%s", log)
	}
	got := parseUnknownKeyWarnings(log)
	if len(got) != 1 || got[0].Key != "overlayUnknownMarker" || got[0].Source != "ide_overlay" {
		t.Fatalf("warnings = %#v, want one overlayUnknownMarker from ide_overlay", got)
	}
}

func TestUnknownKeyWarnsOncePerProcess(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	buf := captureUnknownKeyLog(t)
	body := "configuration:\n  logLevel: INFO\n  reloadedUnknown: 1\n"
	path := writeTokensFixture(t, "config.yaml", body)
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
	got := parseUnknownKeyWarnings(buf.String())
	if len(got) != 1 || got[0].Key != "configuration.reloadedunknown" || got[0].Source != "config.yaml" {
		t.Fatalf("two loads warnings = %#v, want one configuration.reloadedunknown from config.yaml", got)
	}
	fresh := writeTokensFixture(t, "config.yaml", "configuration:\n  logLevel: INFO\n  freshUnknown: 2\n")
	if _, err := Load(fresh); err != nil {
		t.Fatal(err)
	}
	freshCount := 0
	for _, warning := range parseUnknownKeyWarnings(buf.String()) {
		if warning.Key == "configuration.freshunknown" && warning.Source == "config.yaml" {
			freshCount++
		}
	}
	if freshCount != 1 {
		t.Fatalf("fresh key warnings = %d, want 1", freshCount)
	}
}

func captureUnknownKeyLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return buf
}

type loggedUnknownKey struct {
	Key    string
	Source string
}

func parseUnknownKeyWarnings(log string) []loggedUnknownKey {
	var got []loggedUnknownKey
	for _, line := range strings.Split(log, "\n") {
		if !strings.Contains(line, "level=WARN") || !strings.Contains(line, "unknown key") {
			continue
		}
		got = append(got, loggedUnknownKey{Key: slogAttr(line, "key"), Source: slogAttr(line, "source")})
	}
	return got
}

func slogAttr(line, name string) string {
	token := name + "="
	i := strings.Index(line, token)
	if i < 0 {
		return ""
	}
	rest := line[i+len(token):]
	if strings.HasPrefix(rest, `"`) {
		rest = rest[1:]
		if end := strings.Index(rest, `"`); end >= 0 {
			return rest[:end]
		}
	}
	if end := strings.IndexAny(rest, " \t"); end >= 0 {
		return rest[:end]
	}
	return rest
}
