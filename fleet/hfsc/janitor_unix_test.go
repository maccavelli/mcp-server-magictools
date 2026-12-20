//go:build unix

package hfsc

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// shortTemp makes a temporary directory with a path short enough for a Unix
// socket below it, and points os.TempDir at it.
func shortTemp(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "s14")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	t.Setenv("TMPDIR", dir)
	return dir
}

func socketDir(t *testing.T, parent, name string, mode os.FileMode) string {
	t.Helper()
	dir := filepath.Join(parent, name)
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", filepath.Join(dir, "broker.sock"))
	if err != nil {
		t.Fatal(err)
	}
	ln.(*net.UnixListener).SetUnlinkOnClose(false)
	ln.Close()
	if err := os.Chmod(dir, mode); err != nil {
		t.Fatal(err)
	}
	return dir
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// TestDeadInstanceTempSocketReclaimed (row S14, P1's dead-instance cases): the
// janitor removes a dead instance's temp-fallback socket directory only after
// its path, name, symbolic-link, owner and mode checks, and leaves and counts
// one that fails any of them or holds more than the socket.
func TestDeadInstanceTempSocketReclaimed(t *testing.T) {
	isolateEnv(t)
	tmp := shortTemp(t)
	s, env := newTestStore(t, nil)
	now := env.clock.now()
	type tc struct {
		name    string
		target  func() string // the path recorded in run/endpoint
		removed bool
		keep    string // a path that must survive
	}
	var target string
	other, err := os.MkdirTemp("/tmp", "s14o")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(other) })
	cases := []tc{
		{name: "valid", target: func() string { target = socketDir(t, tmp, "hfsc-100", 0o700); return target }, removed: true},
		{name: "outside TempDir", target: func() string { target = socketDir(t, other, "hfsc-101", 0o700); return target }},
		{name: "not the hfsc- pattern", target: func() string { target = socketDir(t, tmp, "other-102", 0o700); return target }},
		{name: "symbolic link", target: func() string {
			real := socketDir(t, other, "real-103", 0o700)
			target = filepath.Join(tmp, "hfsc-103")
			if err := os.Symlink(real, target); err != nil {
				t.Fatal(err)
			}
			return target
		}, keep: filepath.Join(other, "real-103", "broker.sock")},
		{name: "mode 0755", target: func() string { target = socketDir(t, tmp, "hfsc-104", 0o755); return target }},
		{name: "more than the socket", target: func() string {
			target = socketDir(t, tmp, "hfsc-105", 0o700)
			if err := os.WriteFile(filepath.Join(target, "extra"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			return target
		}, keep: filepath.Join(tmp, "hfsc-105", "extra")},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			id := "00000000000000000000000000000e0" + string(rune('0'+i))
			dir := deadInstance(t, env.opts.Root, id, now.Add(-time.Minute))
			path := c.target()
			if err := os.WriteFile(filepath.Join(dir, "run", "endpoint"), []byte(path), 0o600); err != nil {
				t.Fatal(err)
			}
			left := s.janitorLeft.Load()
			s.reclaimDead()
			if exists(dir) {
				t.Errorf("dead instance not reclaimed")
			}
			if c.removed {
				if exists(path) {
					t.Errorf("socket directory %s left in place", path)
				}
				if s.janitorLeft.Load() != left {
					t.Errorf("a removed directory was counted as left")
				}
				return
			}
			if !exists(path) {
				t.Errorf("socket directory %s removed although a check fails", path)
			}
			if c.keep != "" && !exists(c.keep) {
				t.Errorf("%s removed", c.keep)
			}
			if s.janitorLeft.Load() != left+1 {
				t.Errorf("left-in-place count moved by %d, want 1", s.janitorLeft.Load()-left)
			}
		})
	}
	t.Run("foreign owner", func(t *testing.T) {
		env.hooks.ownUID = func() int { return os.Getuid() + 1 }
		defer func() { env.hooks.ownUID = os.Getuid }()
		dir := deadInstance(t, env.opts.Root, "00000000000000000000000000000ef0", now.Add(-time.Minute))
		path := socketDir(t, tmp, "hfsc-106", 0o700)
		if err := os.WriteFile(filepath.Join(dir, "run", "endpoint"), []byte(path), 0o600); err != nil {
			t.Fatal(err)
		}
		s.reclaimDead()
		if !exists(filepath.Join(path, "broker.sock")) {
			t.Error("a socket directory with another owner was removed")
		}
	})
}
