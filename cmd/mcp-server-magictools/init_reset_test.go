//go:build magictoolstestseam

package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
)

// TestInitResetBackupsRollbackRefusesSymlink pins row RB1.
// Backup names are {base}.{UTC second}.{seq}.bak. seq starts at 0 and
// increases while that name exists, so a second reset in the same second
// does not overwrite an earlier backup. Replacement order is config.yaml,
// servers.yaml, then tool_overrides.yaml.
func TestInitResetBackupsRollbackRefusesSymlink(t *testing.T) {
	fixed := time.Date(2026, 12, 10, 19, 34, 5, 0, time.UTC)
	restoreClock := config.SetResetClockForTest(func() time.Time { return fixed })
	t.Cleanup(restoreClock)

	t.Run("one backup per file", rb1OneBackup)
	t.Run("second reset keeps earlier backups", rb1SecondResetKeepsBackups)
	t.Run("second replace failure restores", rb1SecondReplaceRestores)
	t.Run("third replace failure restores", rb1ThirdReplaceRestores)
	t.Run("symlink refused", rb1SymlinkRefused)
	t.Run("directory refused", rb1DirectoryRefused)
}

func rb1OneBackup(t *testing.T) {
	paths := writeRB1Files(t)
	useForceYes(t, paths.config)
	if err := runInit(initCmd, nil); err != nil {
		t.Fatalf("init --force --yes: %v", err)
	}
	for _, spec := range paths.specs() {
		assertRB1Replaced(t, spec)
		names := rb1Backups(t, paths.dir, spec.base, "")
		if len(names) != 1 {
			t.Fatalf("%s backups = %d, want 1", spec.base, len(names))
		}
		assertRB1Backup(t, paths.dir, names[0], spec.base, spec.sentinel)
	}
	if _, err := os.Lstat(filepath.Join(paths.dir, "reset.lock")); err != nil {
		t.Fatalf("reset lock: %v", err)
	}
}

func rb1SecondResetKeepsBackups(t *testing.T) {
	paths := writeRB1Files(t)
	useForceYes(t, paths.config)
	if err := runInit(initCmd, nil); err != nil {
		t.Fatalf("first reset: %v", err)
	}
	if err := runInit(initCmd, nil); err != nil {
		t.Fatalf("second reset: %v", err)
	}
	for _, spec := range paths.specs() {
		assertRB1SecondBackups(t, paths.dir, spec)
	}
}

func assertRB1SecondBackups(t *testing.T, dir string, spec rb1Spec) {
	t.Helper()
	names := rb1Backups(t, dir, spec.base, "")
	if len(names) != 2 {
		t.Fatalf("%s backups = %d, want 2 distinct backups", spec.base, len(names))
	}
	if names[0] == names[1] {
		t.Fatalf("%s backup name %s was reused", spec.base, names[0])
	}
	var sawSentinel, sawTemplate bool
	for _, name := range names {
		if !strings.Contains(name, rb1Stamp) {
			t.Fatalf("backup %s does not keep the same-second stamp %s", name, rb1Stamp)
		}
		data := readRB1(t, filepath.Join(dir, name))
		switch {
		case bytes.Equal(data, spec.sentinel):
			sawSentinel = true
		case bytes.Equal(data, spec.template):
			sawTemplate = true
		default:
			t.Fatalf("backup %s matches neither the original nor the first reset", name)
		}
		assertOwnerOnly(t, filepath.Join(dir, name))
	}
	if !sawSentinel || !sawTemplate {
		t.Fatalf("%s backups sentinel=%t template=%t, want both", spec.base, sawSentinel, sawTemplate)
	}
}

func rb1SecondReplaceRestores(t *testing.T) {
	paths := writeRB1Files(t)
	useForceYes(t, paths.config)
	failRenameOn(t, 2)
	err := runInit(initCmd, nil)
	if err == nil {
		t.Fatal("second replace failure returned nil")
	}
	for _, spec := range paths.specs() {
		if !bytes.Equal(readRB1(t, spec.path), spec.sentinel) {
			t.Fatalf("%s does not match the original sentinel after a failed second replace", spec.base)
		}
		names := rb1Backups(t, paths.dir, spec.base, "")
		if len(names) != 1 {
			t.Fatalf("%s backups = %d, want 1", spec.base, len(names))
		}
		assertRB1Backup(t, paths.dir, names[0], spec.base, spec.sentinel)
	}
}

func rb1ThirdReplaceRestores(t *testing.T) {
	paths := writeRB1Files(t)
	useForceYes(t, paths.config)
	failRenameOn(t, 3)
	err := runInit(initCmd, nil)
	if err == nil {
		t.Fatal("third replace failure returned nil")
	}
	for _, spec := range paths.specs() {
		if !bytes.Equal(readRB1(t, spec.path), spec.sentinel) {
			t.Fatalf("%s does not match the original sentinel after a failed third replace", spec.base)
		}
	}
}

func rb1SymlinkRefused(t *testing.T) {
	paths := writeRB1Files(t)
	destDir := t.TempDir()
	dest := filepath.Join(destDir, "real-overrides.yaml")
	if err := os.WriteFile(dest, rb1OverridesSentinel, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(paths.overrides); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dest, paths.overrides); err != nil {
		t.Fatal(err)
	}
	useForceYes(t, paths.config)
	err := runInit(initCmd, nil)
	got := readRB1(t, dest)
	if !bytes.Equal(got, rb1OverridesSentinel) {
		t.Fatalf("symlink destination changed (%d bytes)", len(got))
	}
	info, lerr := os.Lstat(paths.overrides)
	if lerr != nil {
		t.Fatal(lerr)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("tool_overrides.yaml is no longer a symlink")
	}
	if !bytes.Equal(readRB1(t, paths.config), rb1ConfigSentinel) {
		t.Fatal("config.yaml changed under a symlink reset target")
	}
	if !bytes.Equal(readRB1(t, paths.servers), rb1ServersSentinel) {
		t.Fatal("servers.yaml changed under a symlink reset target")
	}
	if err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("symlink reset: %v", err)
	}
	assertNoBackups(t, paths.dir)
	assertNoBackups(t, destDir)
}

func rb1DirectoryRefused(t *testing.T) {
	paths := writeRB1Files(t)
	if err := os.Remove(paths.overrides); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(paths.overrides, 0o700); err != nil {
		t.Fatal(err)
	}
	useForceYes(t, paths.config)
	err := runInit(initCmd, nil)
	if !bytes.Equal(readRB1(t, paths.config), rb1ConfigSentinel) {
		t.Fatal("config.yaml changed under a directory reset target")
	}
	if !bytes.Equal(readRB1(t, paths.servers), rb1ServersSentinel) {
		t.Fatal("servers.yaml changed under a directory reset target")
	}
	info, lerr := os.Lstat(paths.overrides)
	if lerr != nil {
		t.Fatal(lerr)
	}
	if !info.IsDir() {
		t.Fatal("tool_overrides.yaml is no longer a directory")
	}
	if err == nil || !strings.Contains(err.Error(), "directory") {
		t.Fatalf("directory reset: %v", err)
	}
	assertNoBackups(t, paths.dir)
}

const rb1Stamp = "20261210T193405Z"

var (
	rb1ConfigSentinel    = []byte("RB1-CONFIG-SENTINEL\n")
	rb1ServersSentinel   = []byte("RB1-SERVERS-SENTINEL\n")
	rb1OverridesSentinel = []byte("RB1-OVERRIDES-SENTINEL\n")
)

type rb1Spec struct {
	path     string
	base     string
	sentinel []byte
	template []byte
}

type rb1Paths struct {
	dir       string
	config    string
	servers   string
	overrides string
}

func (p rb1Paths) specs() []rb1Spec {
	return []rb1Spec{
		{p.config, "config.yaml", rb1ConfigSentinel, []byte(config.DefaultConfigTemplate())},
		{p.servers, "servers.yaml", rb1ServersSentinel, []byte(config.DefaultServersTemplate())},
		{p.overrides, "tool_overrides.yaml", rb1OverridesSentinel, []byte(config.DefaultToolOverridesTemplate())},
	}
}

func writeRB1Files(t *testing.T) rb1Paths {
	t.Helper()
	dir := t.TempDir()
	paths := rb1Paths{
		dir:       dir,
		config:    filepath.Join(dir, "config.yaml"),
		servers:   filepath.Join(dir, "servers.yaml"),
		overrides: filepath.Join(dir, "tool_overrides.yaml"),
	}
	for _, spec := range paths.specs() {
		if err := os.WriteFile(spec.path, spec.sentinel, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return paths
}

func useForceYes(t *testing.T, configPath string) {
	t.Helper()
	prevCfg, prevForce, prevYes := CfgPath, forceReset, yesPrompt
	t.Cleanup(func() {
		CfgPath, forceReset, yesPrompt = prevCfg, prevForce, prevYes
	})
	CfgPath = configPath
	forceReset = true
	yesPrompt = true
}

func failRenameOn(t *testing.T, n int) {
	t.Helper()
	calls := 0
	restore := config.SetAtomicRenameForTest(func(oldPath, newPath string) error {
		calls++
		if calls == n {
			return errors.New("injected replace failure")
		}
		return os.Rename(oldPath, newPath)
	})
	t.Cleanup(restore)
}

func rb1Backups(t *testing.T, dir, base, stamp string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	prefix := base + "."
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".bak") {
			continue
		}
		if stamp != "" && !strings.Contains(name, stamp) {
			continue
		}
		names = append(names, name)
	}
	return names
}

func assertRB1Replaced(t *testing.T, spec rb1Spec) {
	t.Helper()
	if !bytes.Equal(readRB1(t, spec.path), spec.template) {
		t.Fatalf("%s was not replaced with the default template", spec.base)
	}
}

func assertRB1Backup(t *testing.T, dir, name, base string, want []byte) {
	t.Helper()
	if !strings.HasPrefix(name, base+".") || !strings.HasSuffix(name, ".bak") {
		t.Fatalf("backup %s does not recover original name %s", name, base)
	}
	path := filepath.Join(dir, name)
	if !bytes.Equal(readRB1(t, path), want) {
		t.Fatalf("backup %s is not byte-identical to the original", name)
	}
	assertOwnerOnly(t, path)
}

func assertOwnerOnly(t *testing.T, path string) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("%s is not a regular file", filepath.Base(path))
	}
	// Row RB1 amendment (2026-12-10): Chmod cannot express owner-only POSIX
	// modes on Windows; Go reports 666 for a writable file. The mode
	// assertion is skipped there, as service_definition_test.go does.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("%s mode %o, want 0600", filepath.Base(path), info.Mode().Perm())
	}
}

func assertNoBackups(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".bak") {
			t.Fatalf("backup written: %s", entry.Name())
		}
	}
}

func readRB1(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", filepath.Base(path), err)
	}
	return data
}
