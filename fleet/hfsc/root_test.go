package hfsc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
)

// TestNewExplicitRoot (row S1): Options.Root is used only after an ownership
// and permission check.
func TestNewExplicitRoot(t *testing.T) {
	t.Run("created 0700 and used", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "root")
		s, err := newStore(context.Background(), Options{Root: root}, testHooks(), "")
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		defer s.Close()
		st, err := os.Stat(root)
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && st.Mode().Perm() != 0o700 {
			t.Errorf("root mode = %o, want 0700", st.Mode().Perm())
		}
	})
	if runtime.GOOS == "windows" {
		t.Log("mode and owner cases: Windows roots inherit the user-private LocalAppData ACL (section 4)")
		return
	}
	t.Run("0755 refused", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "root")
		if err := os.Mkdir(root, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(root, 0o755); err != nil {
			t.Fatal(err)
		}
		if s, err := newStore(context.Background(), Options{Root: root}, testHooks(), ""); err == nil {
			s.Close()
			t.Fatal("New accepted a 0755 root")
		}
		if entries, _ := os.ReadDir(root); len(entries) != 0 {
			t.Errorf("refused root was written: %d entries", len(entries))
		}
	})
	t.Run("foreign owner refused", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "root")
		h := testHooks()
		h.ownUID = func() int { return os.Getuid() + 1 }
		if s, err := newStore(context.Background(), Options{Root: root}, h, ""); err == nil {
			s.Close()
			t.Fatal("New accepted a root owned by another UID")
		}
	})
}

// TestDefaultRootPerOS (row S2, native on each OS): the default root is
// <UserCacheDir>/<namespace>/hfsc with process durability.
func TestDefaultRootPerOS(t *testing.T) {
	isolateEnv(t)
	const ns = "mcp-server-hfsc-test"
	var base string
	switch runtime.GOOS {
	case "darwin":
		base = filepath.Join(os.Getenv("HOME"), "Library", "Caches")
	case "windows":
		base = os.Getenv("LOCALAPPDATA")
	default:
		base = os.Getenv("XDG_CACHE_HOME")
	}
	root, d, err := DefaultRoot(ns)
	if err != nil {
		t.Fatalf("DefaultRoot: %v", err)
	}
	if want := filepath.Join(base, ns, "hfsc"); root != want {
		t.Errorf("root = %q, want %q", root, want)
	}
	if d != DurabilityProcess {
		t.Errorf("durability = %q, want process", d)
	}
	if _, _, err := DefaultRoot("Bad_Namespace"); err == nil {
		t.Error("DefaultRoot accepted a namespace outside ^[a-z0-9][a-z0-9-]{0,62}$")
	}
}

func fakeEnv(t *testing.T) rootEnv {
	base := t.TempDir()
	return rootEnv{
		cacheDir: func() (string, error) { return filepath.Join(base, "cache"), nil },
		homeDir:  func() (string, error) { return filepath.Join(base, "home"), nil },
		tempDir:  func() string { return filepath.Join(base, "tmp") },
		current:  func() (*user.User, error) { return &user.User{Uid: "1234", Username: "alice"}, nil },
		probe:    probeWritable,
	}
}

// TestRootFallbackChain (row S3): UserCacheDir failing falls back to
// ~/.cache; a missing home falls back to the temp directory with userTag and
// ephemeral durability.
func TestRootFallbackChain(t *testing.T) {
	isolateEnv(t)
	env := fakeEnv(t)
	env.cacheDir = func() (string, error) { return "", errors.New("no cache dir") }
	home, _ := env.homeDir()
	root, d, err := resolveRoot("ns", env)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".cache", "ns", "hfsc"); root != want || d != DurabilityProcess {
		t.Errorf("home fallback = %q %q, want %q process", root, d, want)
	}
	env.homeDir = func() (string, error) { return "", errors.New("no home") }
	root, d, err = resolveRoot("ns", env)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("1234"))
	tag := hex.EncodeToString(sum[:])[:12]
	if want := filepath.Join(env.tempDir(), "ns-"+tag, "hfsc"); root != want {
		t.Errorf("temp fallback = %q, want %q", root, want)
	}
	if d != DurabilityEphemeral {
		t.Errorf("temp fallback durability = %q, want ephemeral", d)
	}
}

// TestUnwritableRootFallsBack (row S9): a resolved root that exists but is
// not writable gives way to the next fallback; the write probe decides.
func TestUnwritableRootFallsBack(t *testing.T) {
	isolateEnv(t)
	t.Run("a file where the directory belongs", func(t *testing.T) {
		env := fakeEnv(t)
		cache, _ := env.cacheDir()
		blocked := filepath.Join(cache, "ns", "hfsc")
		if err := os.MkdirAll(filepath.Dir(blocked), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(blocked, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		wantNextFallback(t, env)
	})
	t.Run("a read-only directory", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("precondition: a directory the owner cannot write; Windows ignores the directory mode bits")
		}
		if os.Getuid() == 0 {
			t.Skip("precondition: a non-root user; root writes a 0500 directory")
		}
		env := fakeEnv(t)
		cache, _ := env.cacheDir()
		locked := filepath.Join(cache, "ns", "hfsc")
		if err := os.MkdirAll(locked, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(locked, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
		wantNextFallback(t, env)
	})
}

func wantNextFallback(t *testing.T, env rootEnv) {
	t.Helper()
	home, _ := env.homeDir()
	root, _, err := resolveRoot("ns", env)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".cache", "ns", "hfsc"); root != want {
		t.Errorf("root = %q, want the next fallback %q", root, want)
	}
}

// TestLayoutVersionGate (row S11): a newer or unknown VERSION fails New
// without touching the tree; a missing VERSION on an empty root is written.
func TestLayoutVersionGate(t *testing.T) {
	for _, v := range []string{"2", "banana"} {
		root := filepath.Join(t.TempDir(), "root")
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte(v), 0o600); err != nil {
			t.Fatal(err)
		}
		if s, err := newStore(context.Background(), Options{Root: root}, testHooks(), ""); err == nil {
			s.Close()
			t.Fatalf("VERSION %q accepted", v)
		}
		if names := listDir(t, root); len(names) != 1 || names[0] != "VERSION" {
			t.Errorf("VERSION %q: tree touched: %v", v, names)
		}
	}
	root := filepath.Join(t.TempDir(), "root")
	s, err := newStore(context.Background(), Options{Root: root}, testHooks(), "")
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	got, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil || string(got) != "1\n" {
		t.Errorf("VERSION = %q, %v; want \"1\\n\"", got, err)
	}
}

func listDir(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}
