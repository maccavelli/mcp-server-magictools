package collect

import (
	"context"
	jsonv2 "encoding/json/v2"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/lock"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// countingDial is ipc.Dial, counted.
func countingDial(n *atomic.Int32) func(context.Context, string) (net.Conn, error) {
	return func(ctx context.Context, ep string) (net.Conn, error) {
		n.Add(1)
		return ipc.Dial(ctx, ep)
	}
}

// pointerAt writes a current.json under root naming instance id with an
// endpoint nothing listens on.
func pointerAt(t *testing.T, root, id string) {
	t.Helper()
	p := Pointer{InstanceID: id, Endpoint: absentEndpoint(t), ReaderCredentialPath: filepath.Join(root, "r.json"), ControlCredentialPath: filepath.Join(root, "c.json")}
	b, err := jsonv2.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, pointerName), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// instanceDir makes root/instances/id and returns it.
func instanceDir(t *testing.T, root, id string) string {
	t.Helper()
	dir := filepath.Join(root, "instances", id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

const deadID = "0123456789abcdef0123456789abcdef"

// unavailableNoDial runs discover and reports a FAIL unless it answered
// ErrUnavailable without dialing.
func unavailableNoDial(t *testing.T, name, root string) {
	t.Helper()
	var dials atomic.Int32
	if p, err := discoverWith(context.Background(), root, countingDial(&dials)); !errors.Is(err, ErrUnavailable) {
		t.Errorf("FAIL %s: %+v %v, want ErrUnavailable", name, p, err)
	}
	if n := dials.Load(); n != 0 {
		t.Errorf("FAIL %s: %d dials, want none", name, n)
	}
}

// unavailableAfterDial reports a FAIL unless discover dialed once and then
// answered ErrUnavailable.
func unavailableAfterDial(t *testing.T, name, root string) {
	t.Helper()
	var dials atomic.Int32
	if p, err := discoverWith(context.Background(), root, countingDial(&dials)); !errors.Is(err, ErrUnavailable) {
		t.Errorf("FAIL %s: %+v %v, want ErrUnavailable after the dial", name, p, err)
	}
	if n := dials.Load(); n != 1 {
		t.Errorf("FAIL %s: %d dials, want 1 (judged live)", name, n)
	}
}

// TestDiscoveryPointerContents is row A22: the primary collector writes
// <root>/current.json atomically (a temporary file beside it, then a
// rename), private, holding instanceId, endpoint and both credential paths;
// the paths name the run files.
func TestDiscoveryPointerContents(t *testing.T) {
	var created []string
	r := newRig(t, func(c *Collector) { c.onPointer = func(p string) { created = append(created, p) } })
	root := r.e.Root()
	final := filepath.Join(root, pointerName)
	if len(created) != 1 || filepath.Dir(created[0]) != root || created[0] == final {
		t.Errorf("FAIL the pointer was opened as %v, want one temporary file beside %s", created, final)
	} else if _, err := os.Stat(created[0]); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("FAIL the temporary file %s remains (%v), want it renamed", created[0], err)
	}
	b, err := os.ReadFile(final)
	if err != nil {
		t.Fatal(err)
	}
	var p Pointer
	if err := jsonv2.Unmarshal(b, &p, jsonv2.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	st := r.e.Stores(core.Mint())
	if p.InstanceID != filepath.Base(st.InstanceDir) || p.Endpoint != r.c.Endpoint() ||
		p.ReaderCredentialPath != filepath.Join(r.c.runDir(), "reader.json") || p.ControlCredentialPath != filepath.Join(r.c.runDir(), "control.json") {
		t.Errorf("FAIL the pointer %+v", p)
	}
	for _, path := range []string{p.ReaderCredentialPath, p.ControlCredentialPath} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("FAIL the pointer names %s: %v", path, err)
		}
	}
	if why := notPrivate(final); why != "" {
		t.Errorf("FAIL current.json is not private: %s", why)
	}
}

// TestDashboardDiscoveryPointer is row A13: a dashboard follows a live
// collector's pointer; a pointer naming a dead instance (its LOCK free) is
// ignored, with no dial, and the collector reported unavailable.
func TestDashboardDiscoveryPointer(t *testing.T) {
	r := newRig(t, nil)
	var dials atomic.Int32
	p, err := discoverWith(context.Background(), r.e.Root(), countingDial(&dials))
	if err != nil || p.Endpoint != r.c.Endpoint() || dials.Load() != 1 {
		t.Errorf("FAIL the live collector's pointer: %+v %v (%d dials)", p, err, dials.Load())
	}
	root := t.TempDir()
	dir := instanceDir(t, root, deadID)
	if err := os.WriteFile(filepath.Join(dir, lock.Name), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	pointerAt(t, root, deadID)
	unavailableNoDial(t, "a dead instance", root)
	unavailableNoDial(t, "no pointer", t.TempDir())
}

// TestInstanceLockHeld is row A32: a pointer whose instance's LOCK is held is
// live: the read dials it, and a live collector's reader is reached through
// the credential the pointer names; a held LOCK with no listener is reported
// unavailable once the dial fails. The probe never waits.
func TestInstanceLockHeld(t *testing.T) {
	r := newRig(t, nil)
	p, err := Discover(context.Background(), r.e.Root())
	if err != nil {
		t.Fatalf("FAIL Discover: %v", err)
	}
	b, err := os.ReadFile(p.ReaderCredentialPath)
	if err != nil {
		t.Fatal(err)
	}
	var f runFile
	if err := jsonv2.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if out := r.dial().handshake(readerHello(credOf(t, f.CredentialID, f.Secret))); out.result == nil {
		t.Errorf("FAIL the reader through the pointer's credential: %+v", out)
	}
	root := t.TempDir()
	held, err := lock.Take(instanceDir(t, root, deadID))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = held.Release() })
	pointerAt(t, root, deadID)
	unavailableAfterDial(t, "a held LOCK with no listener", root)
}

// TestInstanceLockStale is row A33: a pointer whose instance's LOCK exists
// and is free is dead: no dial, unavailable; the LOCK and the directory stay;
// a second read gives the same answer (the probe released its lock).
func TestInstanceLockStale(t *testing.T) {
	root := t.TempDir()
	dir := instanceDir(t, root, deadID)
	held, err := lock.Take(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := held.Release(); err != nil {
		t.Fatal(err)
	}
	pointerAt(t, root, deadID)
	for _, leg := range []string{"the first read", "the second read"} {
		unavailableNoDial(t, leg, root)
		if _, err := os.Stat(filepath.Join(dir, lock.Name)); err != nil {
			t.Errorf("FAIL after %s the LOCK is gone: %v", leg, err)
		}
	}
}

// TestInstanceLockAbsentPointer is row A31's pointer legs: a pointer to a
// removed instance directory, and to one with no LOCK, is unavailable with
// no dial.
func TestInstanceLockAbsentPointer(t *testing.T) {
	root := t.TempDir()
	pointerAt(t, root, deadID)
	unavailableNoDial(t, "a removed instance directory", root)
	instanceDir(t, root, deadID)
	unavailableNoDial(t, "an instance with no LOCK", root)
}

// TestProbeOpenFailsLive is row A37: a LOCK the probe cannot open (mode 000
// on Linux and macOS; held open without sharing on Windows) is judged live,
// so the read dials, and with no listener reports unavailable.
func TestProbeOpenFailsLive(t *testing.T) {
	root := t.TempDir()
	dir := instanceDir(t, root, deadID)
	path := filepath.Join(dir, lock.Name)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	unopenable(t, path)
	pointerAt(t, root, deadID)
	unavailableAfterDial(t, "a LOCK the probe cannot open", root)
}
