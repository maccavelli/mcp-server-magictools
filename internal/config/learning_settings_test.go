package config

// Tests for the learning settings of 0057-MADR-tool-call-learning-intelligence.md (D2's keys, D15's restart rule,
// D39's fail-safe rules) and their save path (0058).

import (
	"bytes"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// learningGetter serves raw values from m the way loadLearningSettings serves viper's.
func learningGetter(m map[string]any) func(string) (any, bool) {
	return func(key string) (any, bool) {
		v, ok := m[key]
		return v, ok
	}
}

func fallback(setting, written, used string) LearningFallback {
	return LearningFallback{Setting: setting, Written: written, Used: used}
}

// withLearning returns the defaults with the given fields replaced.
func withLearning(edit func(*LearningSettings)) LearningSettings {
	s := DefaultLearningSettings()
	edit(&s)
	return s
}

// TestLearningInvalidSettingsFailSafe pins D39's rules: an invalid value falls back to off or the default (or is
// clamped) and is listed; a valid value is used as written and lists nothing.
func TestLearningInvalidSettingsFailSafe(t *testing.T) {
	const (
		m = LearningKeyMode
		e = LearningKeyMaxEvents
		r = LearningKeyRetentionDays
		b = LearningKeyBoost
	)
	cases := []struct {
		name string
		raw  map[string]any
		want LearningSettings
	}{
		{"absent", map[string]any{}, DefaultLearningSettings()},
		{"null values are absent", map[string]any{m: nil, e: nil, r: nil, b: nil}, DefaultLearningSettings()},
		{"valid values used as written", map[string]any{m: "on", e: 500, r: 30, b: 0.05},
			withLearning(func(s *LearningSettings) { s.Mode, s.MaxEvents, s.RetentionDays, s.Boost = "on", 500, 30, 0.05 })},
		{"mode off", map[string]any{m: "off"}, withLearning(func(s *LearningSettings) { s.Mode = "off" })},
		{"mode case and spaces folded", map[string]any{m: " Shadow "}, DefaultLearningSettings()},
		{"unknown mode is off", map[string]any{m: "enabled"}, withLearning(func(s *LearningSettings) {
			s.Mode = "off"
			s.Fallbacks = []LearningFallback{fallback(m, "enabled", "off")}
		})},
		{"empty mode is off", map[string]any{m: ""}, withLearning(func(s *LearningSettings) {
			s.Mode = "off"
			s.Fallbacks = []LearningFallback{fallback(m, "", "off")}
		})},
		{"mode not a string is off", map[string]any{m: true}, withLearning(func(s *LearningSettings) {
			s.Mode = "off"
			s.Fallbacks = []LearningFallback{fallback(m, "true", "off")}
		})},
		{"max events zero", map[string]any{e: 0}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(e, "0", "20000")}
		})},
		{"max events negative", map[string]any{e: -5}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(e, "-5", "20000")}
		})},
		{"max events fractional", map[string]any{e: 12.5}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(e, "12.5", "20000")}
		})},
		{"max events not a number", map[string]any{e: "lots"}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(e, "lots", "20000")}
		})},
		{"max events boolean", map[string]any{e: true}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(e, "true", "20000")}
		})},
		{"max events NaN", map[string]any{e: math.NaN()}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(e, "NaN", "20000")}
		})},
		{"max events whole float accepted", map[string]any{e: 300.0}, withLearning(func(s *LearningSettings) { s.MaxEvents = 300 })},
		{"max events numeric string accepted", map[string]any{e: " 400 "}, withLearning(func(s *LearningSettings) { s.MaxEvents = 400 })},
		{"retention zero", map[string]any{r: 0}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(r, "0", "90")}
		})},
		{"retention not a number", map[string]any{r: "never"}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(r, "never", "90")}
		})},
		{"retention valid", map[string]any{r: 7}, withLearning(func(s *LearningSettings) { s.RetentionDays = 7 })},
		{"retention at the cap", map[string]any{r: 3650}, withLearning(func(s *LearningSettings) { s.RetentionDays = 3650 })},
		{"retention one above the cap takes the default", map[string]any{r: 3651}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(r, "3651", "90")}
		})},
		{"retention MaxInt32 takes the default", map[string]any{r: math.MaxInt32}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(r, "2147483647", "90")}
		})},
		{"max events above the retention cap accepted", map[string]any{e: 3651}, withLearning(func(s *LearningSettings) { s.MaxEvents = 3651 })},
		{"boost negative is 0", map[string]any{b: -0.2}, withLearning(func(s *LearningSettings) {
			s.Boost = 0
			s.Fallbacks = []LearningFallback{fallback(b, "-0.2", "0")}
		})},
		{"boost above the cap is the cap", map[string]any{b: 0.5}, withLearning(func(s *LearningSettings) {
			s.Boost = 0.15
			s.Fallbacks = []LearningFallback{fallback(b, "0.5", "0.15")}
		})},
		{"boost integer above the cap", map[string]any{b: 1}, withLearning(func(s *LearningSettings) {
			s.Boost = 0.15
			s.Fallbacks = []LearningFallback{fallback(b, "1", "0.15")}
		})},
		{"boost +Inf is the cap", map[string]any{b: math.Inf(1)}, withLearning(func(s *LearningSettings) {
			s.Boost = 0.15
			s.Fallbacks = []LearningFallback{fallback(b, "+Inf", "0.15")}
		})},
		{"boost -Inf is 0", map[string]any{b: math.Inf(-1)}, withLearning(func(s *LearningSettings) {
			s.Boost = 0
			s.Fallbacks = []LearningFallback{fallback(b, "-Inf", "0")}
		})},
		{"boost NaN takes the default", map[string]any{b: math.NaN()}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(b, "NaN", "0.1")}
		})},
		{"boost not a number takes the default", map[string]any{b: "high"}, withLearning(func(s *LearningSettings) {
			s.Fallbacks = []LearningFallback{fallback(b, "high", "0.1")}
		})},
		{"boost at the cap", map[string]any{b: 0.15}, withLearning(func(s *LearningSettings) { s.Boost = 0.15 })},
		{"boost zero", map[string]any{b: 0}, withLearning(func(s *LearningSettings) { s.Boost = 0 })},
		{"boost numeric string accepted", map[string]any{b: "0.12"}, withLearning(func(s *LearningSettings) { s.Boost = 0.12 })},
		{"all four invalid, listed in key order", map[string]any{b: "x", r: -1, e: "y", m: "maybe"},
			withLearning(func(s *LearningSettings) {
				s.Mode = "off"
				s.Fallbacks = []LearningFallback{
					fallback(m, "maybe", "off"), fallback(e, "y", "20000"), fallback(r, "-1", "90"), fallback(b, "x", "0.1"),
				}
			})},
	}
	for _, tc := range cases {
		got := normalizeLearningSettings(learningGetter(tc.raw))
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("FAIL %s: normalizeLearningSettings = %+v, want %+v", tc.name, got, tc.want)
		}
		// Whatever was written, the retention turns into a positive duration of at most the cap (no overflow).
		if d := time.Duration(got.RetentionDays) * 24 * time.Hour; d <= 0 || d > 3650*24*time.Hour {
			t.Errorf("FAIL %s: retention of %d days is the duration %v, want above 0 and at most 3650 days", tc.name, got.RetentionDays, d)
		}
	}
}

// resetLearningWarned forgets the fallbacks this process has logged.
func resetLearningWarned(t *testing.T) {
	t.Helper()
	learningWarnedMu.Lock()
	learningWarned = map[LearningFallback]struct{}{}
	learningWarnedMu.Unlock()
}

// captureSlog sends the default logger to a buffer until the test ends.
func captureSlog(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return buf
}

// writeLearningConfig writes a config.yaml whose intelligence block holds learning, and an empty servers.yaml.
func writeLearningConfig(t *testing.T, dir, learning string) string {
	t.Helper()
	body := "configuration:\n  logLevel: INFO\n  intelligence:\n    provider: ollama\n" + learning
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "servers.yaml"), []byte("servers: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tool_overrides.yaml"), []byte("overrides: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const learningWarningText = "invalid learning setting"

// TestInvalidLearningSettingsLoadsAndWarnsOnce pins D39 at the load: a configuration with invalid learning values
// loads, its settings are the fallbacks, each fallback is logged exactly once per process however often the file is
// loaded, and the learning keys are never reported as unknown keys. A valid file (with YAML's bare on) loads with
// no fallback and no warning.
func TestInvalidLearningSettingsLoadsAndWarnsOnce(t *testing.T) {
	t.Run("invalid", func(t *testing.T) {
		resetLearningWarned(t)
		path := writeLearningConfig(t, t.TempDir(), "    learning_mode: enabled\n    learning_max_events: 0\n"+
			"    learning_retention_days: never\n    learning_boost: 0.9\n")
		logs := captureSlog(t)
		var cfg *Config
		for i := range 2 {
			loaded, err := Load(path)
			if err != nil {
				t.Fatalf("FAIL load %d refused a configuration with invalid learning values: %v", i+1, err)
			}
			cfg = loaded
		}
		want := LearningSettings{Mode: "off", MaxEvents: 20000, RetentionDays: 90, Boost: 0.15, Fallbacks: []LearningFallback{
			fallback(LearningKeyMode, "enabled", "off"),
			fallback(LearningKeyMaxEvents, "0", "20000"),
			fallback(LearningKeyRetentionDays, "never", "90"),
			fallback(LearningKeyBoost, "0.9", "0.15"),
		}}
		if got := cfg.GetLearningSettings(); !reflect.DeepEqual(got, want) {
			t.Errorf("FAIL loaded learning settings = %+v, want %+v", got, want)
		}
		text := logs.String()
		if n := strings.Count(text, learningWarningText); n != 4 {
			t.Errorf("FAIL %d %q warnings over two loads, want 4 (one per fallback, once per process):\n%s", n, learningWarningText, text)
		}
		for _, key := range []string{LearningKeyMode, LearningKeyMaxEvents, LearningKeyRetentionDays, LearningKeyBoost} {
			if n := strings.Count(text, "setting="+key); n != 1 {
				t.Errorf("FAIL setting %s warned %d times, want 1", key, n)
			}
		}
		assertNoLearningUnknownKeys(t, text)
	})
	t.Run("retention above the cap", func(t *testing.T) {
		resetLearningWarned(t)
		path := writeLearningConfig(t, t.TempDir(), "    learning_retention_days: 3651\n")
		logs := captureSlog(t)
		for i := range 2 {
			cfg, err := Load(path)
			if err != nil {
				t.Fatalf("FAIL load %d refused a configuration with a retention above the cap: %v", i+1, err)
			}
			if got := cfg.GetLearningSettings().RetentionDays; got != 90 {
				t.Errorf("FAIL load %d: retention days = %d, want the default 90", i+1, got)
			}
		}
		if n := strings.Count(logs.String(), learningWarningText); n != 1 {
			t.Errorf("FAIL %d %q warnings over two loads, want 1:\n%s", n, learningWarningText, logs.String())
		}
	})
	t.Run("valid", func(t *testing.T) {
		resetLearningWarned(t)
		path := writeLearningConfig(t, t.TempDir(), "    learning_mode: on\n    learning_max_events: 1000\n"+
			"    learning_retention_days: 30\n    learning_boost: 0.05\n")
		logs := captureSlog(t)
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("FAIL valid learning configuration refused: %v", err)
		}
		want := LearningSettings{Mode: "on", MaxEvents: 1000, RetentionDays: 30, Boost: 0.05}
		if got := cfg.GetLearningSettings(); !reflect.DeepEqual(got, want) {
			t.Errorf("FAIL loaded learning settings = %+v, want %+v", got, want)
		}
		if strings.Contains(logs.String(), learningWarningText) {
			t.Errorf("FAIL a valid configuration logged a learning warning:\n%s", logs.String())
		}
		assertNoLearningUnknownKeys(t, logs.String())
	})
	t.Run("absent", func(t *testing.T) {
		resetLearningWarned(t)
		path := writeLearningConfig(t, t.TempDir(), "")
		cfg, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := cfg.GetLearningSettings(); !reflect.DeepEqual(got, DefaultLearningSettings()) {
			t.Errorf("FAIL absent learning keys loaded as %+v, want the defaults %+v", got, DefaultLearningSettings())
		}
	})
}

func assertNoLearningUnknownKeys(t *testing.T, logText string) {
	t.Helper()
	for _, k := range LatestUnknownKeys() {
		if strings.Contains(k.Key, "learning_") {
			t.Errorf("FAIL learning key %q reported as unknown", k.Key)
		}
	}
	for _, line := range strings.Split(logText, "\n") {
		if strings.Contains(line, "unknown key") && strings.Contains(line, "learning_") {
			t.Errorf("FAIL learning key logged as unknown: %s", line)
		}
	}
}

// TestLearningChangeWarnsRestartRequired pins D15's restart rule for the learning keys: a reload that changes one
// warns "restart required" and the running settings stay as booted; a reload that changes only a live key does not
// warn about learning.
func TestLearningChangeWarnsRestartRequired(t *testing.T) {
	dir := t.TempDir()
	booted := "    learning_mode: shadow\n    learning_boost: 0.1\n"
	path := writeLearningConfig(t, dir, booted)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Paths = Paths{Dir: dir, Config: path, Servers: filepath.Join(dir, "servers.yaml"),
		Overrides: filepath.Join(dir, "tool_overrides.yaml")}
	w := NewWatcher(cfg.Viper(), cfg, &mockHandler{})
	reload := func(learning, logLevel string) string {
		t.Helper()
		body := "configuration:\n  logLevel: " + logLevel + "\n  intelligence:\n    provider: ollama\n" + learning
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := cfg.Viper().ReadInConfig(); err != nil {
			t.Fatal(err)
		}
		logs := captureSlog(t)
		w.Reload()
		return logs.String()
	}
	const phrase = "learning configuration differs from the running process; restart required"
	if got := reload(booted, "INFO"); strings.Contains(got, phrase) {
		t.Fatalf("FAIL the booted file asked for a restart:\n%s", got)
	}
	if got := reload(booted, "DEBUG"); strings.Contains(got, phrase) {
		t.Errorf("FAIL a live-key change warned about learning:\n%s", got)
	}
	got := reload("    learning_mode: on\n    learning_boost: 0.05\n", "DEBUG")
	if !strings.Contains(got, phrase) {
		t.Errorf("FAIL a learning change did not warn %q:\n%s", phrase, got)
	}
	if s := cfg.GetLearningSettings(); s.Mode != "shadow" || s.Boost != 0.1 {
		t.Errorf("FAIL running learning settings followed the file: mode %q boost %v, want shadow 0.1", s.Mode, s.Boost)
	}
}

// TestLearningPatchSplicesByteForByte: the learning keys go through 0058's save path, so setting them changes only
// their value tokens, appends a missing one at the block's indentation, and leaves every other byte.
func TestLearningPatchSplicesByteForByte(t *testing.T) {
	initial := "configuration:\n  intelligence:\n    provider: ollama # p\n    learning_mode: shadow # soak first\n"
	want := "configuration:\n  intelligence:\n    provider: ollama # p\n    learning_mode: on # soak first\n" +
		"    learning_max_events: 500\n    learning_retention_days: 30\n    learning_boost: 0.05\n"
	mustSplice(t, initial, ConfigurationPatch{Learning: LearningPatch{
		Mode: Set("on"), MaxEvents: Set(500), RetentionDays: Set(30), Boost: Set(0.05),
	}}, want)
	if (ConfigurationPatch{Learning: LearningPatch{Boost: Set(0.05)}}).IsEmpty() {
		t.Errorf("FAIL a patch setting learning_boost reports IsEmpty")
	}
}
