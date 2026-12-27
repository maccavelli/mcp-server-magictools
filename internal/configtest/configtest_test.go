package configtest

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
)

// guard is the isolation this package's own test binary runs under.
var guard *Guard

func TestMain(m *testing.M) {
	g, err := Isolate()
	if err != nil {
		fmt.Fprintf(os.Stderr, "TestMain: %v\n", err)
		os.Exit(1)
	}
	guard = g
	os.Exit(g.Finish(m.Run()))
}

// requireInTemp fails unless path lies inside the guard's temporary directory.
func requireInTemp(t *testing.T, what, path string) {
	t.Helper()
	rel, err := filepath.Rel(guard.tmp, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		t.Errorf("%s resolves outside the isolated temporary directory: %s (owner ruling 2026-12-26, \"Extend to macOS + Windows now\")", what, path)
	}
}

// The user directories config.New, DiscoverIDEConfig and DefaultCacheDir
// derive from the environment resolve inside the temporary directory on every
// platform. On Linux os.UserCacheDir derives from XDG_CACHE_HOME when that is
// set, and the debug log, the sub-servers' stderr logs and the telemetry ring
// are written under it, so it is checked there too (0056-PLAN deviation 16,
// pass 4).
func TestIsolateRedirectsUserDirs(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("os.UserHomeDir: %v", err)
	}
	requireInTemp(t, "os.UserHomeDir", home)
	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("os.UserConfigDir: %v", err)
	}
	requireInTemp(t, "os.UserConfigDir", configDir)
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		t.Fatalf("os.UserCacheDir: %v", err)
	}
	requireInTemp(t, "os.UserCacheDir", cacheDir)
	requireInTemp(t, "config.DefaultCacheDir", config.DefaultCacheDir())
	requireInTemp(t, "config.DefaultLogPath", config.DefaultLogPath())
	ide, err := config.DiscoverIDEConfig()
	if err != nil {
		t.Fatalf("config.DiscoverIDEConfig: %v", err)
	}
	requireInTemp(t, "config.DiscoverIDEConfig", ide)
}

// No variable config.New's Viper would read through AutomaticEnv is left set.
// Only names are reported, never values.
func TestIsolateClearsMagicToolsEnv(t *testing.T) {
	if names := viperEnvNames(runtime.GOOS, os.Environ()); len(names) > 0 {
		slices.Sort(names)
		t.Errorf("MAGIC_TOOLS_ variables are still set under the isolation: %s", strings.Join(names, ", "))
	}
	if _, set := os.LookupEnv(config.EnvConfigPath); set {
		t.Errorf("%s is still set under the isolation", config.EnvConfigPath)
	}
}

// config.New under the isolation loads the shipped defaults: no IDE
// configuration overlays maxResponseTokens or the squeeze bypass, and no
// MAGIC_TOOLS_ variable overrides a key.
func TestIsolateHidesOperatorConfig(t *testing.T) {
	cfg, err := config.New("", "")
	if err != nil {
		t.Fatalf("config.New: %v", err)
	}
	if cfg.MaxResponseTokens != 5000 {
		t.Errorf("MaxResponseTokens = %d, want the default 5000: an IDE configuration or a MAGIC_TOOLS_ variable outside the isolation was read", cfg.MaxResponseTokens)
	}
	if len(cfg.SqueezeBypass) != 0 || len(cfg.RingBufferTargets) != 0 {
		t.Errorf("SqueezeBypass = %v, RingBufferTargets = %v, want none: an IDE configuration outside the isolation was overlaid", cfg.SqueezeBypass, cfg.RingBufferTargets)
	}
	if cfg.LRULimit != 2048 {
		t.Errorf("LRULimit = %d, want the default 2048: a MAGIC_TOOLS_ variable outside the isolation was read", cfg.LRULimit)
	}
}

// changedPaths runs the guard's cache check and returns the paths it reports.
func changedPaths(g *Guard) []string {
	var paths []string
	for _, c := range g.changedFixtureEntries() {
		paths = append(paths, c.path)
	}
	return paths
}

// appendTo appends data to the file at path, creating it if absent.
func appendTo(t *testing.T, path, data string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(data); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// The guard watches only the test fixtures' entries in the real cache
// directory: one created, or one whose size or modification time changed, is
// reported, including one that was already there when the run began (the
// stale logs earlier escaped tests left); the service-owned entries are never
// reported, created or grown (owner ruling 2026-12-27, "Static check + narrow
// guard (Recommended)"; 0056-PLAN deviation 16, pass 5).
func TestFixtureCacheEntries(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cache")
	g := &Guard{cacheDir: dir, cacheFixtures: fixtureEntries(dir)}
	if got := changedPaths(g); got != nil {
		t.Errorf("absent before and after: reported %v, want none", got)
	}

	// The service creates the directory and its own entries during the run.
	if err := os.MkdirAll(filepath.Join(dir, "artifacts"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"magictools_debug.log", "mcp_duckduckgo_stderr.log", "telemetry.ring", "mcp_fakeish_stderr.log"} {
		appendTo(t, filepath.Join(dir, name), "service")
	}
	if got := changedPaths(g); got != nil {
		t.Errorf("service-owned entries created: reported %v, want none", got)
	}

	// A host that already holds stale fixture logs from earlier escaped tests.
	stale := filepath.Join(dir, "mcp_fake_stderr.log")
	touched := filepath.Join(dir, "mcp_test-server_stderr.log")
	appendTo(t, stale, "")
	appendTo(t, touched, "old")
	past := time.Date(2026, 7, 30, 17, 17, 0, 0, time.UTC)
	for _, p := range []string{stale, touched} {
		if err := os.Chtimes(p, past, past); err != nil {
			t.Fatal(err)
		}
	}
	g = &Guard{cacheDir: dir, cacheFixtures: fixtureEntries(dir)}
	appendTo(t, filepath.Join(dir, "magictools_debug.log"), ", appended")
	if got := changedPaths(g); got != nil {
		t.Errorf("stale fixture logs unchanged, a service log grown: reported %v, want none", got)
	}

	appendTo(t, stale, "escaped")
	if got, want := changedPaths(g), []string{stale}; !slices.Equal(got, want) {
		t.Errorf("a stale fixture log grown: reported %v, want %v", got, want)
	}
	if cs := g.changedFixtureEntries(); len(cs) != 1 {
		t.Errorf("a stale fixture log grown: %d changes, want 1", len(cs))
	} else if cs[0].before != "size 0, modified 2026-07-30T17:17:00Z" || !strings.HasPrefix(cs[0].after, "size 7, ") {
		t.Errorf("a stale fixture log grown: before %q, after %q, want size 0 at the old time, then size 7", cs[0].before, cs[0].after)
	}

	later := past.Add(time.Hour)
	if err := os.Chtimes(touched, later, later); err != nil {
		t.Fatal(err)
	}
	if got, want := changedPaths(g), []string{stale, touched}; !slices.Equal(got, want) {
		t.Errorf("a stale fixture log's time changed, its size not: reported %v, want %v", got, want)
	}

	added := filepath.Join(dir, "mcp_plant_stderr.log")
	appendTo(t, added, "")
	if got, want := changedPaths(g), []string{stale, added, touched}; !slices.Equal(got, want) {
		t.Errorf("a fixture log created: reported %v, want %v", got, want)
	}
	if cs := g.changedFixtureEntries(); len(cs) != 3 || cs[1].before != stateAbsent {
		t.Errorf("a fixture log created: changes %+v, want %s reported as before %q", cs, added, stateAbsent)
	}

	if err := os.Remove(stale); err != nil {
		t.Fatal(err)
	}
	if got, want := changedPaths(g), []string{added, touched}; !slices.Equal(got, want) {
		t.Errorf("a stale fixture log removed: reported %v, want %v", got, want)
	}
}

// isFixtureEntry matches the fixtures' stderr logs by name, and nothing a
// real sub-server or the service writes.
func TestIsFixtureEntry(t *testing.T) {
	for _, s := range fixtureServers {
		if name := "mcp_" + s + "_stderr.log"; !isFixtureEntry(name) {
			t.Errorf("isFixtureEntry(%q) = false, want true", name)
		}
	}
	for _, name := range []string{"magictools_debug.log", "telemetry.ring", "artifacts", "mcp_duckduckgo_stderr.log", "mcp_fakeish_stderr.log", "mcp_test-server-2_stderr.log", "fake_stderr.log"} {
		if isFixtureEntry(name) {
			t.Errorf("isFixtureEntry(%q) = true, want false", name)
		}
	}
}

func TestViperEnvNames(t *testing.T) {
	environ := []string{
		"MAGIC_TOOLS_A=1", "magic_tools_b=2", "MCP_MAGIC_TOOLS_DB_PATH=x", "PATH=y", "=C:=C:\\", "MAGIC_TOOLSX=3",
	}
	cases := []struct {
		goos string
		want []string
	}{
		{"linux", []string{"MAGIC_TOOLS_A"}},
		{"darwin", []string{"MAGIC_TOOLS_A"}},
		{"windows", []string{"MAGIC_TOOLS_A", "magic_tools_b"}},
	}
	for _, c := range cases {
		if got := viperEnvNames(c.goos, environ); !slices.Equal(got, c.want) {
			t.Errorf("viperEnvNames(%s) = %v, want %v", c.goos, got, c.want)
		}
	}
}
