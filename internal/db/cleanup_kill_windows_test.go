//go:build windows

package db

import (
	"bytes"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// cleanupKillHelperEnv selects the helper role when this test binary is started as a child: "wait" stays alive for
// 30 s, "exit" exits at once. Either way the child's executable is this test binary, so the cleanup's executable
// check (0016) matches it.
const cleanupKillHelperEnv = "CLEANUP_KILL_HELPER"

func init() {
	switch os.Getenv(cleanupKillHelperEnv) {
	case "wait":
		time.Sleep(30 * time.Second)
		os.Exit(0)
	case "exit":
		os.Exit(0)
	}
}

// startOwnChild starts cmd, waits for it in the background, and returns its pid and a channel that closes when it
// exits. It gives the child 100 ms to start and fails if it has already exited. The test's cleanup ends the child if
// it is still running and waits for it. Every process these tests act on is one they started (0010).
func startOwnChild(t *testing.T, cmd *exec.Cmd) (int, <-chan struct{}) {
	t.Helper()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	t.Cleanup(func() {
		select {
		case <-exited:
		default:
			_ = cmd.Process.Kill()
			<-exited
		}
	})
	select {
	case <-exited:
		t.Fatal("the child exited before the cleanup ran")
	case <-time.After(100 * time.Millisecond):
	}
	return cmd.Process.Pid, exited
}

// helperChild returns a command that re-runs this test binary in the given helper role.
func helperChild(role string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), cleanupKillHelperEnv+"="+role)
	return cmd
}

func writeTestPIDFile(t *testing.T, dir string, pid int) string {
	t.Helper()
	pidFile := filepath.Join(dir, "server.pid")
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(pid)), 0o600); err != nil {
		t.Fatal(err)
	}
	return pidFile
}

// captureLog sends slog's default output to a buffer for the rest of the test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

// TestCleanupEndsStaleInstance_0029 pins 0029 R22: a live process running this binary, not this process, with the
// store lock free, is ended through its handle and seen to exit; server.pid is removed.
func TestCleanupEndsStaleInstance_0029(t *testing.T) {
	tmpDir := t.TempDir()
	pid, exited := startOwnChild(t, helperChild("wait"))
	pidFile := writeTestPIDFile(t, tmpDir, pid)

	if err := cleanupStaleProcess(tmpDir); err != nil {
		t.Fatalf("cleanupStaleProcess: %v", err)
	}
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("the stale instance (the test's own child running this binary) was not ended within 5 s")
	}
	if _, err := os.Stat(pidFile); !os.IsNotExist(err) {
		t.Fatalf("server.pid was not removed after the stale instance was ended: %v", err)
	}
}

// TestCleanupLeavesForeignProgram_0029 pins 0029 R20: a live process running another program is not ended, and
// server.pid is removed (0016).
func TestCleanupLeavesForeignProgram_0029(t *testing.T) {
	tmpDir := t.TempDir()
	pid, exited := startOwnChild(t, exec.Command("ping", "-n", "30", "127.0.0.1"))
	pidFile := writeTestPIDFile(t, tmpDir, pid)

	if err := cleanupStaleProcess(tmpDir); err != nil {
		t.Fatalf("cleanupStaleProcess: %v", err)
	}
	select {
	case <-exited:
		t.Fatal("the cleanup ended a process running another program")
	case <-time.After(500 * time.Millisecond):
	}
	if _, err := os.Stat(pidFile); !os.IsNotExist(err) {
		t.Fatalf("server.pid of a foreign program was left in place: %v", err)
	}
}

// TestCleanupExitedProcessNotEnded_0029 pins 0029 R19: a process that has exited, while a handle to it is still open
// (here the test's own), is not alive. server.pid is removed and nothing is ended.
func TestCleanupExitedProcessNotEnded_0029(t *testing.T) {
	tmpDir := t.TempDir()
	cmd := helperChild("exit")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	// The test's own handle keeps the exited process object, and its pid, from being reused (MADR F8).
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid)) //nolint:gosec // a pid from our own child
	if err != nil {
		_ = cmd.Wait()
		t.Fatalf("opening the test's own child: %v", err)
	}
	t.Cleanup(func() { _ = windows.CloseHandle(h) })
	if ev, err := windows.WaitForSingleObject(h, 5000); err != nil || ev != windows.WAIT_OBJECT_0 {
		_ = cmd.Wait()
		t.Fatalf("the helper did not exit: event %d, %v", ev, err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("the helper exited with an error: %v", err)
	}
	logs := captureLog(t)
	pidFile := writeTestPIDFile(t, tmpDir, pid)

	if err := cleanupStaleProcess(tmpDir); err != nil {
		t.Fatalf("cleanupStaleProcess: %v", err)
	}
	if _, err := os.Stat(pidFile); !os.IsNotExist(err) {
		t.Fatalf("server.pid of an exited process was left in place: %v", err)
	}
	if strings.Contains(logs.String(), "Stale instance") {
		t.Fatalf("the cleanup treated an exited process as a stale instance:\n%s", logs.String())
	}
}
