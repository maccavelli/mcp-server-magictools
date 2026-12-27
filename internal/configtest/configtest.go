// Package configtest keeps a test binary away from the operator's real
// magictools configuration and data, and fails the run when a test reaches
// them anyway.
//
// It exists because a test that calls config.New("", "") with no redirect
// reads the machine's real config.yaml, and writes the default template there
// when the file is absent (internal/config/config.go, New). On 2026-12-26 a
// Linux machine whose real config had been reset to vectors on with no
// embedding provider failed TestInitGlobalEngineExtra, a test unchanged since
// July (0056-PLAN deviation 16). internal/config has its own TestMain
// (internal/config/main_test.go), which this package is modelled on; that
// package cannot import this one without an import cycle.
//
// Use it from a package's TestMain:
//
//	func TestMain(m *testing.M) {
//		guard, err := configtest.Isolate()
//		if err != nil {
//			fmt.Fprintf(os.Stderr, "TestMain: %v\n", err)
//			os.Exit(1)
//		}
//		os.Exit(guard.Finish(m.Run()))
//	}
package configtest

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
)

// overridesFile is the tool overrides file beside config.yaml
// (internal/config/paths.go, ResolvePaths).
const overridesFile = "tool_overrides.yaml"

// Location states recorded by snapshot.
const (
	stateAbsent     = "absent"
	stateDirectory  = "directory"
	stateUnreadable = "unreadable"
)

// Guard is the redirect a test binary runs under, and the state of the real
// locations taken before it was set.
type Guard struct {
	tmp    string
	before map[string]string
	// cacheDir is the real cache directory, config.DefaultCacheDir resolved
	// before the redirect, and cacheFixtures the size and modification time of
	// each test-fixture entry in it then (see fixtureServers).
	cacheDir      string
	cacheFixtures map[string]string
}

// fixtureServers are the sub-server names the test suite's fixtures run
// under. spawnProcess (internal/client/lifecycle.go) names a sub-server's
// stderr log mcp_<name>_stderr.log in the cache directory, so an entry there
// named for one of these can only have been written by a test. The guard
// watches these entries and no other: a running magictools service owns the
// rest of the cache directory (its debug log, its sub-servers' stderr logs,
// its telemetry ring, internal/hfsc's artifacts/) and creates and grows them
// while the tests run (0056-PLAN deviation 16, pass 5).
var fixtureServers = []string{"fake", "failing-server", "ready-signal-test", "restart-race-test", "test-server", "plant"}

// isFixtureEntry reports whether name, an entry of the cache directory, is a
// test fixture's stderr log.
func isFixtureEntry(name string) bool {
	for _, s := range fixtureServers {
		if strings.HasPrefix(name, "mcp_"+s+"_") {
			return true
		}
	}
	return false
}

// Isolate redirects, for the rest of the process, every location config.New
// and the data-directory migration resolve, the IDE configuration that
// config.LoadFromViper overlays (config.DiscoverIDEConfig), and the cache
// directory (config.DefaultCacheDir) where the debug log, the sub-servers'
// stderr logs and the telemetry ring are written.
// MCP_MAGIC_TOOLS_CONFIG_DIR and MCP_MAGIC_TOOLS_DB_PATH point into a fresh
// temporary directory, and so do the user directories the os package derives
// from the environment: XDG_CONFIG_HOME, XDG_CACHE_HOME and HOME on Linux,
// HOME on macOS, and USERPROFILE, APPDATA and LOCALAPPDATA on Windows.
// MCP_MAGIC_TOOLS_CONFIG and every MAGIC_TOOLS_* variable, which config.New's
// Viper reads through AutomaticEnv, are cleared. The state of the real
// locations is recorded first, from the unredirected environment, so that
// Finish can notice a write that escaped the redirect.
func Isolate() (*Guard, error) {
	before := snapshot(realLocations())
	cacheDir := config.DefaultCacheDir()
	cacheFixtures := fixtureEntries(cacheDir)

	tmp, err := os.MkdirTemp("", "magictools-tests-")
	if err != nil {
		return nil, fmt.Errorf("configtest: cannot create the temporary directory: %w", err)
	}
	g := &Guard{tmp: tmp, before: before, cacheDir: cacheDir, cacheFixtures: cacheFixtures}

	redirects := [][2]string{
		{config.EnvConfigDir, filepath.Join(tmp, "config")},
		{config.EnvDBPath, filepath.Join(tmp, "db")},
	}
	redirects = append(redirects, userDirRedirects(runtime.GOOS, tmp)...)
	for _, r := range redirects {
		if err := os.MkdirAll(r[1], 0o700); err != nil {
			return nil, errors.Join(fmt.Errorf("configtest: cannot create %s: %w", r[1], err), g.removeTemp())
		}
		if err := os.Setenv(r[0], r[1]); err != nil {
			return nil, errors.Join(fmt.Errorf("configtest: cannot set %s: %w", r[0], err), g.removeTemp())
		}
	}
	for _, name := range append([]string{config.EnvConfigPath}, viperEnvNames(runtime.GOOS, os.Environ())...) {
		if err := os.Unsetenv(name); err != nil {
			return nil, errors.Join(fmt.Errorf("configtest: cannot clear %s: %w", name, err), g.removeTemp())
		}
	}
	return g, nil
}

// viperEnvPrefix is the prefix config.New gives Viper's AutomaticEnv
// (internal/config/config.go, New), with its separator.
const viperEnvPrefix = "MAGIC_TOOLS_"

// userDirRedirects lists the variables from which os.UserHomeDir,
// os.UserConfigDir and os.UserCacheDir derive the user's directories on goos,
// each pointed into tmp: on Linux, XDG_CONFIG_HOME and XDG_CACHE_HOME, which
// take precedence over HOME when set, and HOME; on macOS, HOME, under which
// both the config and the cache directory lie; on Windows, USERPROFILE,
// APPDATA (the config directory) and LOCALAPPDATA (the cache directory).
func userDirRedirects(goos, tmp string) [][2]string {
	switch goos {
	case "linux":
		return [][2]string{
			{"XDG_CONFIG_HOME", filepath.Join(tmp, "xdg-config")},
			{"XDG_CACHE_HOME", filepath.Join(tmp, "xdg-cache")},
			{"HOME", filepath.Join(tmp, "home")},
		}
	case "darwin":
		return [][2]string{{"HOME", filepath.Join(tmp, "home")}}
	case "windows":
		return [][2]string{
			{"USERPROFILE", filepath.Join(tmp, "home")},
			{"APPDATA", filepath.Join(tmp, "appdata")},
			{"LOCALAPPDATA", filepath.Join(tmp, "localappdata")},
		}
	}
	return nil
}

// viperEnvNames returns the names in environ, a list of name=value entries,
// that Viper's AutomaticEnv would read: those that begin with MAGIC_TOOLS_,
// in any case on Windows, where variable names are case-insensitive.
func viperEnvNames(goos string, environ []string) []string {
	var names []string
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if name == "" {
			continue // Windows lists per-drive entries such as "=C:=C:\\"
		}
		if strings.HasPrefix(name, viperEnvPrefix) ||
			(goos == "windows" && strings.HasPrefix(strings.ToUpper(name), viperEnvPrefix)) {
			names = append(names, name)
		}
	}
	return names
}

// Finish removes the temporary directory and returns the exit code the test
// binary should use: code, or 1 when a real location changed while the tests
// ran, or a test fixture's entry was created or changed in the real cache
// directory, after printing which.
//
// In the cache directory only the test fixtures' entries are watched
// (fixtureServers): one created, or one whose size or modification time
// changed, fails the run. The service-owned entries are ignored, because a
// running magictools service creates and grows them while the tests run. An
// earlier guard failed on any new entry and compared names only, so it was
// blind to a fixture log left by an earlier escaped test, the very regression
// it was for, and could fail on the service's own new files (0056-PLAN
// deviation 16, pass 5). A test that opens an existing fixture log and writes
// nothing changes neither size nor time and is not seen here; the redirect,
// the resolution checks and TestEveryReachingPackageIsolates cover that.
func (g *Guard) Finish(code int) int {
	paths := make([]string, 0, len(g.before))
	for p := range g.before {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	changed := false
	for _, p := range paths {
		after := state(p)
		if after == g.before[p] {
			continue
		}
		changed = true
		report(p, g.before[p], after)
	}
	for _, c := range g.changedFixtureEntries() {
		changed = true
		report(c.path, c.before, c.after)
	}
	if err := g.removeTemp(); err != nil {
		fmt.Fprintf(os.Stderr, "configtest: %v\n", err)
	}
	if changed && code == 0 {
		return 1
	}
	return code
}

// report prints the banner for one real location a test changed.
func report(path, before, after string) {
	fmt.Fprintf(os.Stderr, `
==========================================================================
THE TEST SUITE CHANGED THE OPERATOR'S REAL MAGICTOOLS CONFIGURATION OR CACHE.

  %s

  before: %s
  after:  %s

A test resolved a real location instead of the temporary directory
configtest.Isolate set. Find the write and give it the resolved path;
do not "fix" this by relaxing the check (0056-PLAN deviation 16).
==========================================================================
`, path, before, after)
}

// fixtureChange is one test-fixture entry of the real cache directory that
// was created or changed while the tests ran.
type fixtureChange struct {
	path, before, after string
}

// changedFixtureEntries lists, sorted by path, the test-fixture entries of the
// real cache directory that were created since Isolate ran, or whose size or
// modification time changed. Service-owned entries are never listed, and a
// fixture entry that went away is not a test's write.
func (g *Guard) changedFixtureEntries() []fixtureChange {
	var changes []fixtureChange
	for name, after := range fixtureEntries(g.cacheDir) {
		before, ok := g.cacheFixtures[name]
		if !ok {
			before = stateAbsent
		}
		if before != after {
			changes = append(changes, fixtureChange{filepath.Join(g.cacheDir, name), before, after})
		}
	}
	slices.SortFunc(changes, func(a, b fixtureChange) int { return strings.Compare(a.path, b.path) })
	return changes
}

// fixtureEntries maps each test-fixture entry in dir to its size and
// modification time; it is empty when dir cannot be read (absent, or not a
// directory). An entry that cannot be examined is recorded as unreadable.
func fixtureEntries(dir string) map[string]string {
	m := map[string]string{}
	des, err := os.ReadDir(dir)
	if err != nil {
		return m
	}
	for _, de := range des {
		if !isFixtureEntry(de.Name()) {
			continue
		}
		info, err := de.Info()
		if err != nil {
			m[de.Name()] = stateUnreadable
			continue
		}
		m[de.Name()] = fmt.Sprintf("size %d, modified %s", info.Size(), info.ModTime().UTC().Format(time.RFC3339Nano))
	}
	return m
}

func (g *Guard) removeTemp() error {
	if err := os.RemoveAll(g.tmp); err != nil {
		return fmt.Errorf("configtest: cannot remove %s: %w", g.tmp, err)
	}
	return nil
}

// realLocations lists what config.New, ResolvePaths and MigrateDataDir would
// reach with no redirect: the directory DefaultConfigDir resolves now (which
// honours an MCP_MAGIC_TOOLS_CONFIG_DIR already set by the operator), the
// platform directory under os.UserConfigDir, the legacy data directory in
// the home directory, and the IDE configuration file DiscoverIDEConfig picks.
func realLocations() []string {
	dirs := []string{config.DefaultConfigDir()}
	if base, err := os.UserConfigDir(); err == nil {
		dirs = append(dirs, filepath.Join(base, config.AppName))
	}
	var paths []string
	for _, d := range dirs {
		for _, name := range []string{config.ToolConfigFile, config.ServersConfigFile, overridesFile, "db"} {
			p := filepath.Join(d, name)
			if !slices.Contains(paths, p) {
				paths = append(paths, p)
			}
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, config.LegacyDBPath))
	}
	if ide, err := config.DiscoverIDEConfig(); err == nil && !slices.Contains(paths, ide) {
		paths = append(paths, ide)
	}
	return paths
}

func snapshot(paths []string) map[string]string {
	m := make(map[string]string, len(paths))
	for _, p := range paths {
		m[p] = state(p)
	}
	return m
}

// state is a file's content hash, or whether the path is absent, a
// directory, or unreadable.
func state(path string) string {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return stateAbsent
	}
	if err != nil {
		return stateUnreadable
	}
	if info.IsDir() {
		return stateDirectory
	}
	data, err := os.ReadFile(path) //nolint:gosec // G304: fixed, operator-owned locations, read only
	if err != nil {
		return stateUnreadable
	}
	return fmt.Sprintf("sha256 %x", sha256.Sum256(data))
}
