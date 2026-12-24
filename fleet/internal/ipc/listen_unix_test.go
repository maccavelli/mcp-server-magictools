//go:build linux || darwin

package ipc

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// kernelPathLimit is the longest Unix socket path name the platform binds:
// sun_path less its terminating NUL. Go refuses a longer name with EINVAL
// (syscall_linux.go: n == len(Path) for a non-abstract name; syscall_bsd.go:
// n >= len(Path)). Written here independently of pathLimit.
var kernelPathLimit = map[string]int{"linux": 107, "darwin": 103}

// unixPathLimits is, for every Unix GOOS, the longest socket path name Go's
// syscall package binds, written from its sources independently of
// pathLimitFor (go1.27.5): sun_path is [104]int8 on darwin, dragonfly,
// freebsd, netbsd and openbsd (ztypes_*.go), and syscall_bsd.go refuses
// n >= 104; ios is darwin. It is [108]int8 on linux and solaris; Linux refuses
// a non-abstract name of 108 (syscall_linux.go), Solaris n >= 108
// (syscall_solaris.go); android is linux and illumos is solaris. AIX's is
// [1023]uint8 and syscall_aix.go refuses only n > 1023.
var unixPathLimits = map[string]int{
	"darwin": 103, "ios": 103, "dragonfly": 103, "freebsd": 103, "netbsd": 103, "openbsd": 103,
	"linux": 107, "android": 107, "solaris": 107, "illumos": 107, "aix": 1023,
}

// TestPathLimitPerGOOS (0044 rows G66, G72): every Unix GOOS's limit is one
// Go binds, so a path at the limit never fails with EINVAL, and it is exactly
// that limit wherever the limit is short, so the temp fallback is not taken
// for a path that binds. AIX, whose limit is long, only has to be no higher.
func TestPathLimitPerGOOS(t *testing.T) {
	for goos, want := range unixPathLimits {
		got := pathLimitFor(goos)
		switch {
		case got > want:
			t.Errorf("FAIL %s: pathLimitFor is %d, above the %d bytes Go binds", goos, got, want)
		case goos != "aix" && got != want:
			t.Errorf("FAIL %s: pathLimitFor is %d, want %d", goos, got, want)
		}
	}
}

// TestSocketPathAtPlatformLimit (0044 row G66): a socket path of exactly the
// platform's limit binds where it is, and one byte more takes section 7's temp
// fallback; neither fails to bind.
//
// 0044 row G79 (record pass 30): a named endpoint's limit is checked on the
// path its name gives, so the cssa leg binds run/cssa.sock at the limit and
// takes a cssa- temp directory holding cssa.sock one byte over it.
func TestSocketPathAtPlatformLimit(t *testing.T) {
	limit, ok := kernelPathLimit[runtime.GOOS]
	if !ok {
		t.Fatalf("no recorded socket path limit for %s", runtime.GOOS)
	}
	for _, leg := range []struct{ name, sock, prefix string }{{"", "broker.sock", "hfsc-"}, {"cssa", "cssa.sock", "cssa-"}} {
		t.Run("name="+leg.name, func(t *testing.T) { socketPathAtLimit(t, limit, leg.name, leg.sock, leg.prefix) })
	}
}

func socketPathAtLimit(t *testing.T, limit int, name, sockName, prefix string) {
	tail := "/run/" + sockName
	for _, n := range []int{limit, limit + 1} {
		// A short base, so the padded instance directory can reach the
		// length; os.TempDir is short on both platforms, t.TempDir is not.
		base, err := os.MkdirTemp("", "g66-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(base) })
		pad := n - len(tail) - len(base) - 1
		if pad < 1 || pad > 255 {
			t.Fatalf("FAIL path of %d bytes: the base %q (%d bytes) leaves %d for the instance directory's name",
				n, base, len(base), pad)
		}
		dir := filepath.Join(base, strings.Repeat("d", pad))
		sock := dir + tail
		if len(sock) != n {
			t.Fatalf("FAIL the planned socket path is %d bytes, want %d", len(sock), n)
		}
		cfg := HFSC(dir, "g66", strings.Repeat("6a", 16))
		cfg.EndpointName = name
		ln, err := Listen(cfg)
		if err != nil {
			t.Errorf("FAIL a socket path of %d bytes (the limit is %d): %v (%T)", n, limit, err, err)
			continue
		}
		if bd := ln.BoundDir(); bd != filepath.Join(dir, "run") {
			t.Cleanup(func() { _ = os.RemoveAll(bd) })
		}
		addr, bound := ln.Addr(), ln.BoundDir()
		_ = ln.Close()
		switch {
		case n <= limit && addr != sock:
			t.Errorf("FAIL a socket path of %d bytes moved to %q; it fits the limit of %d", n, addr, limit)
		case n > limit && (bound == filepath.Join(dir, "run") || len(addr) > limit):
			t.Errorf("FAIL a socket path of %d bytes bound at %q (%d bytes), not in the temp fallback", n, addr, len(addr))
		case n > limit && (!strings.HasPrefix(filepath.Base(bound), prefix) || filepath.Base(addr) != sockName):
			t.Errorf("FAIL the temp fallback is %q holding %q, want a %s directory holding %s", bound, addr, prefix, sockName)
		}
	}
}

// endpointLegs binds a listener named name in a short instance directory,
// where it must take run/<sockName>, and in one whose run/<sockName> is over
// the platform's limit, where it must take a <prefix> temp directory holding
// <sockName> (0044 row G78).
func endpointLegs(t *testing.T, name, sockName, prefix string) {
	t.Helper()
	cfg := HFSC(shortDir(t), "ns", "inst")
	cfg.EndpointName = name
	ln := listenOne(t, cfg)
	if want := filepath.Join(cfg.Dir, "run", sockName); ln.Addr() != want || ln.BoundDir() != filepath.Join(cfg.Dir, "run") {
		t.Errorf("FAIL name %q bound %q in %q, want %q", name, ln.Addr(), ln.BoundDir(), want)
	}
	dir := shortDir(t)
	for len(filepath.Join(dir, "run", sockName)) <= pathLimit() {
		dir = filepath.Join(dir, strings.Repeat("p", 24))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	long := HFSC(dir, "ns", "inst")
	long.EndpointName = name
	ln = listenOne(t, long)
	if bd := ln.BoundDir(); bd != filepath.Join(dir, "run") {
		t.Cleanup(func() { _ = os.RemoveAll(bd) })
	}
	if bd := filepath.Base(ln.BoundDir()); !strings.HasPrefix(bd, prefix) || filepath.Base(ln.Addr()) != sockName ||
		filepath.Dir(ln.Addr()) != ln.BoundDir() {
		t.Errorf("FAIL name %q: temp fallback %q holding %q, want a %s directory holding %s", name, ln.BoundDir(), ln.Addr(), prefix, sockName)
	}
}

// TestEndpointNameDefaultsAreHFSC (0044 row G78): HFSC's config leaves the
// name empty, and an empty name keeps HFSC's names byte for byte.
func TestEndpointNameDefaultsAreHFSC(t *testing.T) {
	if n := HFSC("d", "ns", "inst").EndpointName; n != "" {
		t.Errorf("FAIL HFSC() sets EndpointName %q", n)
	}
	endpointLegs(t, "", "broker.sock", "hfsc-")
}

// TestEndpointNamed (0044 row G78): the name cssa gives run/cssa.sock and a
// cssa- temp directory holding cssa.sock.
func TestEndpointNamed(t *testing.T) {
	endpointLegs(t, "cssa", "cssa.sock", "cssa-")
}
