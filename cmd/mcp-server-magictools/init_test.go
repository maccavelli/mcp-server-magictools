package main

import (
	"errors"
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

	t.Run("interactive decline writes nothing", func(t *testing.T) {
		assertInteractiveDeclineWritesNothing(t)
	})
}

func assertInteractiveDeclineWritesNothing(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")
	serversPath := filepath.Join(dir, "servers.yaml")
	overridesPath := filepath.Join(dir, "tool_overrides.yaml")
	sentinel := []byte("SENTINEL-INIT-FORCE\n")
	for _, p := range []string{configPath, serversPath, overridesPath} {
		if err := os.WriteFile(p, sentinel, 0600); err != nil {
			t.Fatal(err)
		}
	}
	before := map[string]string{}
	for _, p := range []string{configPath, serversPath, overridesPath} {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		before[p] = string(data)
	}

	prevCfg := CfgPath
	t.Cleanup(func() {
		CfgPath = prevCfg
		forceReset = false
		yesPrompt = false
	})
	CfgPath = configPath
	forceReset = true
	yesPrompt = false

	prompter := &scriptedPrompter{t: t, steps: []promptStep{{kind: promptConfirm, yes: false}}}
	installWizardSeam(t, prompter, nil)

	err := runInit(initCmd, nil)
	if err != nil {
		t.Fatalf("interactive decline: %v", err)
	}
	if prompter.used != 1 {
		t.Fatalf("interactive confirm calls = %d, want 1", prompter.used)
	}
	for _, p := range []string{configPath, serversPath, overridesPath} {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != before[p] {
			t.Fatalf("%s changed under interactive decline of init --force", filepath.Base(p))
		}
	}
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

func restoreConfigureGlobals(cfg string, force, nonInteractiveFlag bool) {
	CfgPath = cfg
	forceInit = force
	nonInteractive = nonInteractiveFlag
}

func configureGlobals(t *testing.T, cfg string) {
	t.Helper()
	prevCfg, prevForce, prevNon := CfgPath, forceInit, nonInteractive
	t.Cleanup(func() { restoreConfigureGlobals(prevCfg, prevForce, prevNon) })
	CfgPath = cfg
	forceInit = false
	nonInteractive = false
}

func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func assertDirNames(t *testing.T, dir string, want []string) {
	t.Helper()
	got := dirNames(t, dir)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("directory entries = %q, want %q", got, want)
	}
}

// TestConfigureAbsentPathWritesNothing pins row A1: an absent target returns
// an error naming the path and init, and creates no file beside it.
func TestConfigureAbsentPathWritesNothing(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")
	configureGlobals(t, configPath)

	err := runConfigure(configureCmd, nil)
	assertDirNames(t, dir, nil)
	if err == nil || !strings.Contains(err.Error(), configPath) || !strings.Contains(err.Error(), "init") {
		t.Fatalf("absent configure: %v", err)
	}
}

// TestConfigureSymlinkWritesNothing pins row A2: a symlink is refused and
// neither the link nor its target is written.
func TestConfigureSymlinkWritesNothing(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.yaml")
	const sentinel = "configuration: {}\n"
	if err := os.WriteFile(target, []byte(sentinel), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "config.yaml")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	configureGlobals(t, link)

	err := runConfigure(configureCmd, nil)
	assertDirNames(t, dir, []string{"config.yaml", "real.yaml"})
	data, readErr := os.ReadFile(target)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(data) != sentinel {
		t.Fatalf("symlink target changed: %q", data)
	}
	info, statErr := os.Lstat(link)
	if statErr != nil {
		t.Fatal(statErr)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("config path is no longer a symlink")
	}
	if err == nil || !strings.Contains(err.Error(), "symlink") || !strings.Contains(err.Error(), link) {
		t.Fatalf("symlink configure: %v", err)
	}
}

// TestConfigureEACCESWritesNothing pins row A3: a permission error returns
// and leaves the sentinel and the directory unchanged.
func TestConfigureEACCESWritesNothing(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("EACCES is not enforced for uid 0")
	}
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")
	const sentinel = "SENTINEL-EACCES\n"
	if err := os.WriteFile(configPath, []byte(sentinel), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(configPath, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(configPath, 0o600); err != nil {
			t.Errorf("restore mode: %v", err)
		}
	})
	configureGlobals(t, configPath)

	err := runConfigure(configureCmd, nil)
	assertDirNames(t, dir, []string{"config.yaml"})
	if err == nil || !errors.Is(err, os.ErrPermission) || !strings.Contains(err.Error(), configPath) {
		t.Fatalf("eacces configure: %v", err)
	}
	if err := os.Chmod(configPath, 0o600); err != nil {
		t.Fatal(err)
	}
	data, readErr := os.ReadFile(configPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(data) != sentinel {
		t.Fatalf("config bytes changed under EACCES: %q", data)
	}
}

// TestConfigureNonInteractiveErrors pins row CL8: the flag returns the
// existing actionable error and writes nothing.
func TestConfigureNonInteractiveErrors(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")
	configureGlobals(t, configPath)
	nonInteractive = true

	err := runConfigure(configureCmd, nil)
	if err == nil || !strings.Contains(err.Error(), "--non-interactive") {
		t.Fatalf("non-interactive configure: %v", err)
	}
	assertDirNames(t, dir, nil)
}
