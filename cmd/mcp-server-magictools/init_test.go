package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"golang.org/x/term"
)

func TestInitPreservesExisting(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	serversPath := filepath.Join(tmpDir, "servers.yaml")
	overridesPath := filepath.Join(tmpDir, "overrides.yaml")

	sentinel := []byte("sentinel: true\n")
	os.WriteFile(configPath, sentinel, 0600)
	os.WriteFile(serversPath, sentinel, 0600)
	os.WriteFile(overridesPath, sentinel, 0600)

	err := ensureInitialized(tmpDir, configPath, serversPath, overridesPath, false)
	if err != nil {
		t.Fatalf("ensureInitialized failed: %v", err)
	}

	for _, p := range []string{configPath, serversPath, overridesPath} {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != string(sentinel) {
			t.Errorf("file %s was modified under non-forced init", p)
		}
	}
}

// TestInitForceRequiresConfirmation documents row CL6.
// init --force --yes replaces sentinel bytes. init --force without --yes,
// when stdin is not a terminal, returns an error and leaves those bytes unchanged.
func TestInitForceRequiresConfirmation(t *testing.T) {
	const sentinelText = "SENTINEL-INIT-FORCE\n"

	writeSentinels := func(t *testing.T) (configPath, serversPath, overridesPath string) {
		t.Helper()
		dir := t.TempDir()
		configPath = filepath.Join(dir, "config.yaml")
		serversPath = filepath.Join(dir, "servers.yaml")
		overridesPath = filepath.Join(dir, "tool_overrides.yaml")
		sentinel := []byte(sentinelText)
		for _, p := range []string{configPath, serversPath, overridesPath} {
			if err := os.WriteFile(p, sentinel, 0600); err != nil {
				t.Fatal(err)
			}
		}
		return configPath, serversPath, overridesPath
	}

	restoreFlags := func(cfg string) {
		CfgPath = cfg
		forceReset = false
		yesPrompt = false
	}

	t.Run("yes replaces sentinel", func(t *testing.T) {
		configPath, serversPath, overridesPath := writeSentinels(t)
		prevCfg := CfgPath
		t.Cleanup(func() { restoreFlags(prevCfg) })
		CfgPath = configPath
		forceReset = true
		yesPrompt = true

		if err := runInit(initCmd, nil); err != nil {
			t.Fatalf("init --force --yes: %v", err)
		}

		want := map[string]string{
			configPath:    config.DefaultConfigTemplate(),
			serversPath:   config.DefaultServersTemplate(),
			overridesPath: config.DefaultToolOverridesTemplate(),
		}
		for p, template := range want {
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) == sentinelText {
				t.Fatalf("%s still holds sentinel bytes after init --force --yes", p)
			}
			if string(data) != template {
				t.Fatalf("%s was not replaced with the default template", p)
			}
		}
	})

	t.Run("declined non-terminal writes nothing", func(t *testing.T) {
		configPath, serversPath, overridesPath := writeSentinels(t)
		before := map[string]string{}
		for _, p := range []string{configPath, serversPath, overridesPath} {
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			before[p] = string(data)
		}

		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		if term.IsTerminal(int(r.Fd())) {
			t.Fatal("confirmation pipe is a terminal; declined force cannot be driven without a seam")
		}
		if _, err := w.Write([]byte("n\n")); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}

		oldStdin := os.Stdin
		os.Stdin = r
		prevCfg := CfgPath
		t.Cleanup(func() {
			os.Stdin = oldStdin
			r.Close()
			restoreFlags(prevCfg)
		})
		CfgPath = configPath
		forceReset = true
		yesPrompt = false

		err = runInit(initCmd, nil)
		if err == nil || !strings.Contains(err.Error(), "pass --yes") {
			t.Fatalf("declined init --force: %v", err)
		}
		for p, want := range before {
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != want {
				t.Fatalf("%s changed under declined init --force", p)
			}
		}
	})
}

func TestConfigureRejectsLegacyJSON(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "mcp_config.json")
	CfgPath = jsonPath
	defer func() { CfgPath = "" }()

	err := runConfigure(configureCmd, nil)
	if err == nil {
		t.Fatal("expected runConfigure to reject .json target, got nil")
	}
	if !strings.Contains(err.Error(), ".json") {
		t.Errorf("unexpected error message: %v", err)
	}
}
