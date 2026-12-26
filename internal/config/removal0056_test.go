package config

import (
	"testing"
)

// This file is on 0056 D43's exclusion list: it is the one place in the
// package that may name the configuration keys the removal deleted.

// forgetUnknownKeyWarnings clears the once-per-process warning memory for the
// given source and keys, so the test sees its own warnings under -count=N.
func forgetUnknownKeyWarnings(t *testing.T, source string, keys ...string) {
	t.Helper()
	unknownMu.Lock()
	defer unknownMu.Unlock()
	for _, key := range keys {
		delete(unknownWarned, source+"\x00"+key)
	}
}

// TestLegacyConfigSynthesisBiasKeysIgnored pins 0056 D30 as amended on
// 2026-12-26: a config naming the three deleted synthesis-bias keys still
// loads with its other values, logs one "config: unknown key" warning for each
// key, and lists the three in LatestUnknownKeys, the list self_check returns.
func TestLegacyConfigSynthesisBiasKeysIgnored(t *testing.T) {
	cases := []struct {
		name   string
		file   string
		body   string
		source string
		keys   []string
	}{
		{
			name: "config.yaml",
			file: "config.yaml",
			body: "configuration:\n  logLevel: INFO\n  scoreFusionAlpha: 0.25\n" +
				"  synthesisBiasVector: 0.7\n  synthesisBiasSynergy: 0.3\n  synthesisBiasRole: 0.0\n",
			source: unknownSourceConfigYAML,
			keys: []string{
				"configuration.synthesisbiasrole",
				"configuration.synthesisbiassynergy",
				"configuration.synthesisbiasvector",
			},
		},
		{
			name: "ide overlay",
			file: "mcp_config.json",
			body: `{"configuration": {"logLevel": "INFO", "scoreFusionAlpha": 0.25,
				"synthesisBiasVector": 0.7, "synthesisBiasSynergy": 0.3, "synthesisBiasRole": 0.0}}`,
			source: unknownSourceIDEOverlay,
			keys:   []string{"synthesisBiasRole", "synthesisBiasSynergy", "synthesisBiasVector"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			forgetUnknownKeyWarnings(t, c.source, c.keys...)
			buf := captureUnknownKeyLog(t)

			cfg, err := Load(writeTokensFixture(t, c.file, c.body))
			if err != nil {
				t.Fatalf("a config naming the removed keys must still load, got %v", err)
			}
			if cfg.LogLevel != "INFO" || cfg.ScoreFusionAlpha != 0.25 {
				t.Errorf("other values = logLevel %q scoreFusionAlpha %v, want INFO and 0.25", cfg.LogLevel, cfg.ScoreFusionAlpha)
			}

			warned := map[string]int{}
			for _, w := range parseUnknownKeyWarnings(buf.String()) {
				if w.Source == c.source {
					warned[w.Key]++
				}
			}
			for _, key := range c.keys {
				if warned[key] != 1 {
					t.Errorf("warnings for %s from %s = %d, want 1 (log:\n%s)", key, c.source, warned[key], buf.String())
				}
			}

			listed := map[string]bool{}
			for _, k := range LatestUnknownKeys() {
				if k.Source == c.source {
					listed[k.Key] = true
				}
			}
			for _, key := range c.keys {
				if !listed[key] {
					t.Errorf("LatestUnknownKeys() = %v, want %s from %s listed for self_check", LatestUnknownKeys(), key, c.source)
				}
			}
		})
	}
}
