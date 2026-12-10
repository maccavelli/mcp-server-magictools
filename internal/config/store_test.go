package config

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestStore_SetAndRemove(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	initialYAML := `# Header Comment
configuration:
  logLevel: INFO
  intelligence:
    provider: gemini
    model: gemini-2.5-flash
    thinking_provider: claude
    thinking_api_key: sk-old-key
`
	if err := os.WriteFile(configPath, []byte(initialYAML), 0600); err != nil {
		t.Fatal(err)
	}

	paths, err := ResolvePaths(configPath)
	if err != nil {
		t.Fatal(err)
	}

	store := NewStore(paths)

	// Patch: Change logLevel to DEBUG and remove thinking_api_key
	patch := ConfigurationPatch{
		Runtime: RuntimeConfigPatch{
			LogLevel: Set("DEBUG"),
		},
		Thinking: ThinkingTierPatch{
			ThinkingAPIKey: Remove[string](),
		},
	}

	res, err := store.Apply(context.Background(), patch)
	if err != nil {
		t.Fatalf("store.Apply failed: %v", err)
	}

	if !res.Changed {
		t.Fatal("expected res.Changed == true")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}

	strData := string(data)
	if !strings.Contains(strData, "# Header Comment") {
		t.Errorf("expected header comment to be preserved:\n%s", strData)
	}
	if !strings.Contains(strData, "logLevel: DEBUG") {
		t.Errorf("expected logLevel: DEBUG:\n%s", strData)
	}
	if strings.Contains(strData, "thinking_api_key:") {
		t.Errorf("expected thinking_api_key to be removed:\n%s", strData)
	}
}

func TestStore_NoOpDoesNotTouchFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	initialYAML := `configuration:
  logLevel: WARN
`
	if err := os.WriteFile(configPath, []byte(initialYAML), 0600); err != nil {
		t.Fatal(err)
	}

	paths, err := ResolvePaths(configPath)
	if err != nil {
		t.Fatal(err)
	}

	store := NewStore(paths)
	res, err := store.Apply(context.Background(), ConfigurationPatch{})
	if err != nil {
		t.Fatalf("store.Apply failed: %v", err)
	}

	if res.Changed {
		t.Fatal("expected res.Changed == false for empty patch")
	}
}

func TestStore_ConcurrentWriters(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	initialYAML := `configuration:
  logLevel: INFO
`
	if err := os.WriteFile(configPath, []byte(initialYAML), 0600); err != nil {
		t.Fatal(err)
	}

	paths, err := ResolvePaths(configPath)
	if err != nil {
		t.Fatal(err)
	}

	store := NewStore(paths)

	var wg sync.WaitGroup
	for i := range 5 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			p := ConfigurationPatch{
				Fast: FastTierPatch{
					RetryCount: Set(idx + 1),
				},
			}
			_, _ = store.Apply(context.Background(), p)
		}(i)
	}
	wg.Wait()

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}

	if len(data) == 0 {
		t.Fatal("file was corrupted during concurrent apply")
	}
}

// TestPatch_UnknownKeysAndCommentsPreserved pins CL1a: an accepted patch keeps
// comments, scalar and flow styles, and unknown keys outside the patched path.
func TestPatch_UnknownKeysAndCommentsPreserved(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	initial := "# file header\n" +
		"configuration:\n" +
		"  logLevel: INFO # keep-level-comment\n" +
		"  logFormat: \"json\" # keep-format-comment\n" +
		"  pinnedServers: [alpha, beta] # keep-flow\n" +
		"  custom_knob: keep-unknown\n" +
		"extra_root: stay\n"
	if err := os.WriteFile(configPath, []byte(initial), 0600); err != nil {
		t.Fatal(err)
	}

	paths, err := ResolvePaths(configPath)
	if err != nil {
		t.Fatal(err)
	}
	res, err := NewStore(paths).Apply(context.Background(), ConfigurationPatch{
		Runtime: RuntimeConfigPatch{LogLevel: Set("DEBUG")},
	})
	if err != nil {
		t.Fatalf("store.Apply failed: %v", err)
	}
	if !res.Changed {
		t.Fatal("expected Changed=true")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	golden := "# file header\n" +
		"configuration:\n" +
		"    logLevel: DEBUG # keep-level-comment\n" +
		"    logFormat: \"json\" # keep-format-comment\n" +
		"    pinnedServers: [alpha, beta] # keep-flow\n" +
		"    custom_knob: keep-unknown\n" +
		"extra_root: stay\n"
	if string(data) != golden {
		t.Fatalf("patched config:\n%s\nwant:\n%s", data, golden)
	}
}

// TestPatch_NoOpDoesNotWrite pins CL1b: an all-unchanged patch reports
// Changed=false and leaves the file bytes and mtime untouched.
func TestPatch_NoOpDoesNotWrite(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	initial := []byte("configuration:\n  logLevel: WARN\n  custom_knob: keep\n")
	if err := os.WriteFile(configPath, initial, 0600); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(configPath, past, past); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(configPath)
	if err != nil {
		t.Fatal(err)
	}

	paths, err := ResolvePaths(configPath)
	if err != nil {
		t.Fatal(err)
	}
	res, err := NewStore(paths).Apply(context.Background(), ConfigurationPatch{})
	if err != nil {
		t.Fatalf("store.Apply failed: %v", err)
	}
	if res.Changed {
		t.Fatal("expected Changed=false")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, initial) {
		t.Fatalf("bytes changed:\n%s", data)
	}
	after, err := os.Stat(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !after.ModTime().Equal(before.ModTime()) {
		t.Fatalf("mtime changed: %s -> %s", before.ModTime(), after.ModTime())
	}
}

// TestStore_RenameFailurePreservesTarget pins CL2: a failed rename leaves the
// previous target readable and byte-identical, and leaves no temp file behind.
func TestStore_RenameFailurePreservesTarget(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	initial := []byte("# keep\nconfiguration:\n  logLevel: INFO\n")
	if err := os.WriteFile(configPath, initial, 0600); err != nil {
		t.Fatal(err)
	}

	prev := renamePath
	renamePath = func(string, string) error {
		return fmt.Errorf("simulated rename failure")
	}
	t.Cleanup(func() { renamePath = prev })

	paths, err := ResolvePaths(configPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = NewStore(paths).Apply(context.Background(), ConfigurationPatch{
		Runtime: RuntimeConfigPatch{LogLevel: Set("DEBUG")},
	})
	if err == nil {
		t.Fatal("expected rename failure")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("target not readable: %v", err)
	}
	if !bytes.Equal(data, initial) {
		t.Fatalf("target changed:\n%s", data)
	}

	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.Contains(name, ".tmp") || strings.HasPrefix(name, ".config-") {
			t.Fatalf("temp file left behind: %s", name)
		}
	}
}
