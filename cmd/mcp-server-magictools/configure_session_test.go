package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/wizard"
	"github.com/maccavelli/mcp-server-magictools/internal/config"
)

const sessionConfigYAML = "configuration:\n  intelligence:\n    thinking_provider: claude\n    thinking_model: claude-sonnet\n    shared_llm_enabled: true\n"

const (
	promptSelect  = "select"
	promptConfirm = "confirm"
)

type promptStep struct {
	kind  string
	match string
	yes   bool
	err   error
}

// scriptedPrompter answers the configure menu and init --force confirmation.
type scriptedPrompter struct {
	t      *testing.T
	steps  []promptStep
	used   int
	before func()
}

func (p *scriptedPrompter) take(kind string) promptStep {
	p.t.Helper()
	if p.before != nil {
		p.before()
	}
	if p.used >= len(p.steps) {
		p.t.Fatalf("unexpected %s: script ended after %d steps", kind, p.used)
	}
	step := p.steps[p.used]
	p.used++
	if step.kind != kind {
		p.t.Fatalf("prompt %d = %s, want %s", p.used, kind, step.kind)
	}
	return step
}

func (p *scriptedPrompter) Select(title string, choices []wizard.Choice, _ int) (int, error) {
	step := p.take(promptSelect)
	if step.err != nil {
		return 0, step.err
	}
	for i, c := range choices {
		if strings.Contains(c.Label, step.match) {
			return i, nil
		}
	}
	p.t.Fatalf("select %q: no choice contains %q", title, step.match)
	return 0, nil
}

func (p *scriptedPrompter) Confirm(string, bool) (bool, error) {
	step := p.take(promptConfirm)
	if step.err != nil {
		return false, step.err
	}
	return step.yes, nil
}

func (p *scriptedPrompter) MultiSelect(string, []wizard.Choice, []int) ([]int, error) {
	p.t.Fatal("unexpected MultiSelect")
	return nil, nil
}

func (p *scriptedPrompter) Input(string, string) (string, error) {
	p.t.Fatal("unexpected Input")
	return "", nil
}

func (p *scriptedPrompter) Secret(string) (string, error) {
	p.t.Fatal("unexpected Secret")
	return "", nil
}

func (p *scriptedPrompter) Notify(wizard.Level, string, ...any) {}

func installWizardSeam(t *testing.T, prompter wizard.Prompter, apply func(context.Context, config.Paths, config.ConfigurationPatch) (config.ApplyResult, error)) {
	t.Helper()
	prevPrompter := wizardPrompter
	prevTerm := stdinIsTerminal
	prevApply := applyStagedPatch
	wizardPrompter = prompter
	stdinIsTerminal = func(int) bool { return true }
	if apply != nil {
		applyStagedPatch = apply
	}
	t.Cleanup(func() {
		wizardPrompter = prevPrompter
		stdinIsTerminal = prevTerm
		applyStagedPatch = prevApply
	})
}

func writeSessionConfig(t *testing.T) (path string, before []byte, mtime time.Time) {
	t.Helper()
	dir := t.TempDir()
	path = filepath.Join(dir, "config.yaml")
	before = []byte(sessionConfigYAML)
	if err := os.WriteFile(path, before, 0o600); err != nil {
		t.Fatal(err)
	}
	past := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(path, past, past); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return path, before, info.ModTime()
}

func assertConfigUntouched(t *testing.T, path string, before []byte, mtime time.Time) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, before) {
		t.Fatalf("config.yaml changed before the session committed:\n%s", data)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(mtime) {
		t.Fatalf("mtime = %s, want %s", info.ModTime(), mtime)
	}
}

func countApplies(t *testing.T, applies *[]config.ConfigurationPatch) func(context.Context, config.Paths, config.ConfigurationPatch) (config.ApplyResult, error) {
	t.Helper()
	return func(ctx context.Context, paths config.Paths, patch config.ConfigurationPatch) (config.ApplyResult, error) {
		*applies = append(*applies, patch)
		return config.NewStore(paths).Apply(ctx, patch)
	}
}

// TestSaveAndExitCommitsOnce pins row S1: several accepted menu changes are
// written by one store.Apply when the user chooses Save and Exit.
func TestSaveAndExitCommitsOnce(t *testing.T) {
	path, before, mtime := writeSessionConfig(t)
	configureGlobals(t, path)
	var applies []config.ConfigurationPatch
	prompter := &scriptedPrompter{
		t:      t,
		before: func() { assertConfigUntouched(t, path, before, mtime) },
		steps: []promptStep{
			{kind: promptSelect, match: "2) Thinking"},
			{kind: promptConfirm, yes: false},
			{kind: promptSelect, match: "4) Shared"},
			{kind: promptSelect, match: "Disable shared"},
			{kind: promptSelect, match: "6) Save"},
		},
	}
	installWizardSeam(t, prompter, countApplies(t, &applies))

	if err := runConfigure(configureCmd, nil); err != nil {
		t.Fatal(err)
	}
	if len(applies) != 1 {
		t.Fatalf("store.Apply calls = %d, want 1", len(applies))
	}
	got := applies[0]
	if got.Thinking.ThinkingProvider.State != config.PatchRemove {
		t.Fatalf("thinking provider state = %v, want remove", got.Thinking.ThinkingProvider.State)
	}
	if got.Backplane.SharedLLMEnabled.State != config.PatchSet || got.Backplane.SharedLLMEnabled.Value {
		t.Fatalf("shared LLM field = %+v, want set false", got.Backplane.SharedLLMEnabled)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, "claude") {
		t.Fatalf("saved config still names claude:\n%s", text)
	}
	if !strings.Contains(text, "shared_llm_enabled: false") {
		t.Fatalf("saved config missing disabled backplane:\n%s", text)
	}
}

// TestCancelledPromptKeepsDraft pins row S2: a cancelled prompt leaves earlier
// accepted changes in the draft and writes nothing until Save and Exit.
func TestCancelledPromptKeepsDraft(t *testing.T) {
	path, before, mtime := writeSessionConfig(t)
	configureGlobals(t, path)
	var applies []config.ConfigurationPatch
	prompter := &scriptedPrompter{
		t:      t,
		before: func() { assertConfigUntouched(t, path, before, mtime) },
		steps: []promptStep{
			{kind: promptSelect, match: "2) Thinking"},
			{kind: promptConfirm, yes: false},
			{kind: promptSelect, match: "4) Shared"},
			{kind: promptSelect, err: errors.New("wizard: cancelled")},
			{kind: promptSelect, match: "6) Save"},
		},
	}
	installWizardSeam(t, prompter, countApplies(t, &applies))

	if err := runConfigure(configureCmd, nil); err != nil {
		t.Fatal(err)
	}
	if len(applies) != 1 {
		t.Fatalf("store.Apply calls = %d, want 1", len(applies))
	}
	got := applies[0]
	if got.Thinking.ThinkingProvider.State != config.PatchRemove {
		t.Fatalf("draft lost the thinking change: state = %v", got.Thinking.ThinkingProvider.State)
	}
	if got.Backplane.SharedLLMEnabled.State != config.PatchUnchanged {
		t.Fatalf("cancelled backplane change was staged: %+v", got.Backplane.SharedLLMEnabled)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, "claude") {
		t.Fatalf("saved config still names claude:\n%s", text)
	}
	if !strings.Contains(text, "shared_llm_enabled: true") {
		t.Fatalf("saved config lost the unchanged backplane:\n%s", text)
	}
}

// TestExitWithoutSavingWritesNothing pins row S3: Exit without saving leaves
// bytes and mtime unchanged.
func TestExitWithoutSavingWritesNothing(t *testing.T) {
	path, before, mtime := writeSessionConfig(t)
	configureGlobals(t, path)
	var applies []config.ConfigurationPatch
	prompter := &scriptedPrompter{
		t: t,
		steps: []promptStep{
			{kind: promptSelect, match: "4) Shared"},
			{kind: promptSelect, match: "Disable shared"},
			{kind: promptSelect, match: "0) Exit"},
		},
	}
	installWizardSeam(t, prompter, countApplies(t, &applies))

	if err := runConfigure(configureCmd, nil); err != nil {
		t.Fatal(err)
	}
	if len(applies) != 0 {
		t.Fatalf("store.Apply calls = %d, want 0", len(applies))
	}
	assertConfigUntouched(t, path, before, mtime)
}

// TestMenuPromptErrorExitsWithoutWriting pins row S4: an error from the main
// menu's own prompt ends the wizard, returns that error, and writes nothing.
// A sub-prompt error stays a cancel (S2). Extra prompts fail the test in
// scriptedPrompter.take, so a restored continue cannot spin the menu.
func TestMenuPromptErrorExitsWithoutWriting(t *testing.T) {
	path, before, mtime := writeSessionConfig(t)
	configureGlobals(t, path)
	var applies []config.ConfigurationPatch
	menuErr := fmt.Errorf("menu read: %w", io.EOF)
	prompter := &scriptedPrompter{
		t: t,
		steps: []promptStep{
			{kind: promptSelect, match: "2) Thinking"},
			{kind: promptConfirm, yes: false},
			{kind: promptSelect, err: menuErr},
		},
	}
	installWizardSeam(t, prompter, countApplies(t, &applies))

	err := runConfigure(configureCmd, nil)
	if !errors.Is(err, io.EOF) {
		t.Fatalf("runConfigure error = %v, want io.EOF", err)
	}
	if len(applies) != 0 {
		t.Fatalf("store.Apply calls = %d, want 0", len(applies))
	}
	assertConfigUntouched(t, path, before, mtime)
}
