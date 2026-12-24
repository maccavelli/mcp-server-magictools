package collect

import (
	"context"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/lock"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// boundNothing reports a FAIL when a refused start bound an endpoint: an
// Endpoint, or PS's run/endpoint record, which Listen writes at bind.
func boundNothing(t *testing.T, name string, c *Collector) {
	t.Helper()
	if ep := c.Endpoint(); ep != "" {
		t.Errorf("FAIL %s: the refused start bound %s", name, ep)
	}
	if _, err := os.Stat(filepath.Join(c.runDir(), "endpoint")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("FAIL %s: run/endpoint exists after the refused start (%v)", name, err)
	}
}

// lockedEngine is a running engine whose LOCK is held.
func lockedEngine(t *testing.T) *cssa.Engine {
	t.Helper()
	e, _ := newEngine(t)
	runEngine(t, e)
	st := e.Stores(core.Mint())
	<-st.LockReady
	if err := st.LockErr(); err != nil {
		t.Fatal(err)
	}
	return e
}

// TestCSSAProtocolComplete is row A28: the protocol the collector builds has
// every hook and SelectEcho; the start check, given it with each of the five
// hooks nilled in turn and with SelectIntersect, returns an error naming it,
// and a start refused by it binds nothing.
func TestCSSAProtocolComplete(t *testing.T) {
	base, err := wire.CSSAProtocol()
	if err != nil {
		t.Fatal(err)
	}
	if base.DecodeHello == nil || base.PreLookup == nil || base.UsableHello == nil || base.Extend == nil || base.Selection != handshake.SelectEcho {
		t.Errorf("FAIL CSSAProtocol() lacks a setting: %+v", base)
	}
	r := newRig(t, nil)
	if err := checkProtocol(r.c.proto); err != nil || r.c.proto.Authorize == nil {
		t.Errorf("FAIL the collector's protocol: %v", err)
	}
	type edit struct {
		name string
		mod  func(*handshake.Protocol)
	}
	edits := []edit{
		{"DecodeHello", func(p *handshake.Protocol) { p.DecodeHello = nil }},
		{"PreLookup", func(p *handshake.Protocol) { p.PreLookup = nil }},
		{"UsableHello", func(p *handshake.Protocol) { p.UsableHello = nil }},
		{"Extend", func(p *handshake.Protocol) { p.Extend = nil }},
		{"Authorize", func(p *handshake.Protocol) { p.Authorize = nil }},
		{"SelectEcho", func(p *handshake.Protocol) { p.Selection = handshake.SelectIntersect }},
	}
	for _, ed := range edits {
		p := r.c.proto
		ed.mod(&p)
		if err := checkProtocol(p); err == nil || !strings.Contains(err.Error(), ed.name) {
			t.Errorf("FAIL the start check with %s unset: %v, want an error naming it", ed.name, err)
		}
		if ed.name == "Authorize" {
			continue // the collector sets Authorize itself
		}
		e := lockedEngine(t)
		c, err := New(e, Options{Namespace: "mcp-test"})
		if err != nil {
			t.Fatal(err)
		}
		c.protocol = func() (handshake.Protocol, error) {
			p, err := wire.CSSAProtocol()
			ed.mod(&p)
			return p, err
		}
		if err := c.Start(context.Background()); err == nil || !strings.Contains(err.Error(), ed.name) {
			t.Errorf("FAIL a start on a protocol without %s: %v, want an error naming it", ed.name, err)
			_ = c.Shutdown(context.Background())
		}
		boundNothing(t, ed.name, c)
	}
}

// TestInstanceLockAbsent is row A31's collector start: on an engine whose
// LOCK Run could not take, the start returns the error naming the LOCK and
// binds nothing. (The pointer legs are A13's read, pass 4.)
func TestInstanceLockAbsent(t *testing.T) {
	e, _ := newEngine(t)
	st := e.Stores(core.Mint())
	if err := os.MkdirAll(st.InstanceDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(st.InstanceDir, lock.NewName), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	runEngine(t, e)
	c, err := New(e, Options{Namespace: "mcp-test"})
	if err != nil {
		t.Fatal(err)
	}
	err = c.Start(context.Background())
	if !errors.Is(err, ErrNoLock) || !strings.Contains(err.Error(), "LOCK") {
		t.Errorf("FAIL a start on an engine with no LOCK: %v, want ErrNoLock naming the LOCK", err)
		_ = c.Shutdown(context.Background())
	}
	boundNothing(t, "no LOCK", c)
}

// TestCollectWaitsForLock is row A36, under -race -count=50: a start during
// Run's pause before the lock waits and binds nothing until the LOCK is
// held; a start whose ctx ends during the pause returns ctx's error and
// binds nothing; on an engine shut down before Run, ErrClosed. Each leg is
// decided by the order of events, never by a deadline.
func TestCollectWaitsForLock(t *testing.T) {
	t.Run("waits", func(t *testing.T) { waitsLeg(t, false) })
	t.Run("ctx", func(t *testing.T) { waitsLeg(t, true) })
	t.Run("shutdown before Run", func(t *testing.T) {
		e, _ := newEngine(t)
		if err := e.Close(); err != nil {
			t.Fatal(err)
		}
		c, err := New(e, Options{Namespace: "mcp-test"})
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Start(context.Background()); !errors.Is(err, ErrNoLock) || !errors.Is(err, cssa.ErrClosed) {
			t.Errorf("FAIL a start on an engine shut down before Run: %v, want ErrNoLock and ErrClosed", err)
		}
		boundNothing(t, "shutdown before Run", c)
	})
}

// waitsLeg pauses Run inside lock.Take, starts the collector, and reads
// which comes first: the start waiting (right) or the start binding (the
// plants: no wait, or LockReady closed before the lock).
func waitsLeg(t *testing.T, cancelCtx bool) {
	paused, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	restore := lock.SetStepHookForTest(func(step string) {
		if step == lock.StepCreated {
			once.Do(func() { close(paused); <-release })
		}
	})
	defer restore()
	e, _ := newEngine(t)
	runEngine(t, e)
	<-paused
	c, err := New(e, Options{Namespace: "mcp-test"})
	if err != nil {
		t.Fatal(err)
	}
	events := make(chan string, 2)
	c.lockWaiting = func() { events <- "waiting" }
	c.onListen = func() { events <- "listen" }
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan error, 1)
	go func() { started <- c.Start(ctx) }()
	t.Cleanup(func() { _ = c.Shutdown(context.Background()) })
	if ev := <-events; ev != "waiting" {
		t.Errorf("FAIL the start went to %s during Run's pause, before the LOCK was held", ev)
		close(release)
		<-started
		return
	}
	boundNothing(t, "during the pause", c)
	if cancelCtx {
		cancel()
		if err := <-started; !errors.Is(err, context.Canceled) {
			t.Errorf("FAIL a ctx ended during the pause: %v, want context.Canceled", err)
		}
		boundNothing(t, "ctx ended", c)
		close(release)
		return
	}
	close(release)
	if err := <-started; err != nil {
		t.Fatalf("FAIL the start after the pause: %v", err)
	}
	if c.Endpoint() == "" {
		t.Errorf("FAIL no endpoint after the LOCK was held")
	}
}

// TestRunFilesCreatedPrivate is row A20: reader.json and control.json are
// created private at open (0600 with O_CREAT|O_EXCL; a user-private DACL on
// Windows) before the endpoint accepts, and their credentials authenticate;
// a file that exists, or a run directory that is not private, fails the start
// closed: nothing bound, the existing file and the directory unchanged.
func TestRunFilesCreatedPrivate(t *testing.T) {
	var mu sync.Mutex
	atOpen := map[string]string{}
	r := newRig(t, func(c *Collector) {
		c.onCreate = func(path string) {
			mu.Lock()
			defer mu.Unlock()
			atOpen[filepath.Base(path)] = notPrivate(path)
		}
	})
	for _, name := range []string{"reader.json", "control.json"} {
		mu.Lock()
		why, seen := atOpen[name]
		mu.Unlock()
		if !seen || why != "" {
			t.Errorf("FAIL %s as opened: seen %v, %s", name, seen, why)
		}
		if why := notPrivate(filepath.Join(r.c.runDir(), name)); why != "" {
			t.Errorf("FAIL %s after the start: %s", name, why)
		}
	}
	if _, ar := r.session(readerHello(r.reader())); ar.SessionID == "" {
		t.Errorf("FAIL reader.json's credential")
	}
	if _, ar := r.session(readerHello(r.control())); ar.SessionID == "" {
		t.Errorf("FAIL control.json's credential")
	}

	for _, name := range []string{"reader.json", "control.json"} {
		e := lockedEngine(t)
		c, err := New(e, Options{Namespace: "mcp-test"})
		if err != nil {
			t.Fatal(err)
		}
		if err := ensureRunDir(c.runDir()); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(c.runDir(), name)
		if err := os.WriteFile(path, []byte("squatted"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := c.Start(context.Background()); err == nil {
			t.Errorf("FAIL a start over an existing %s succeeded", name)
			_ = c.Shutdown(context.Background())
		}
		boundNothing(t, "existing "+name, c)
		if b, err := os.ReadFile(path); err != nil || string(b) != "squatted" {
			t.Errorf("FAIL the existing %s was overwritten: %q %v", name, b, err)
		}
	}
	runDirNotPrivate(t)
}

// TestSharedPrimitivesKeepHFSCVectors is row S9: with CSSA's listener
// configured and running beside an HFSC listener, HFSC's A.6 vector V1, its
// frame ceilings and its pre-auth settings are HFSC's own, and CSSA's
// listener has CSSA's.
func TestSharedPrimitivesKeepHFSCVectors(t *testing.T) {
	r := newRig(t, nil)
	dir := t.TempDir()
	hl, err := ipc.Listen(ipc.HFSC(dir, "mcp-test", "hfscinst"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hl.Close() }()
	if got := hl.NewCodec().Ceilings(); got != frame.HFSCCeilings() || got != (frame.Ceilings{PreAuth: 4 << 10, Authed: 2 << 20}) {
		t.Errorf("FAIL HFSC's listener ceilings %+v", got)
	}
	if got := r.c.ln.NewCodec().Ceilings(); got != (frame.Ceilings{PreAuth: 4 << 10, Authed: 256 << 10}) {
		t.Errorf("FAIL CSSA's listener ceilings %+v", got)
	}
	codec := hl.NewCodec()
	over := make([]byte, 4+(4<<10)+1)
	over[1], over[2], over[3] = 0, 0x10, 0x01 // 4097
	if _, err := codec.Read(strings.NewReader(string(over))); !errors.Is(err, frame.ErrCeiling) {
		t.Errorf("FAIL HFSC's pre-auth codec read a 4097-byte frame: %v", err)
	}
	cfg := ipc.HFSC(dir, "mcp-test", "hfscinst")
	if cfg.Admission != (ipc.Admission{Slots: 8}) || cfg.FirstFrame != 2*time.Second || cfg.Handshake != 10*time.Second || cfg.EndpointName != "" {
		t.Errorf("FAIL HFSC's listener settings %+v", cfg)
	}
	hp := handshake.HFSCProtocol()
	if hp.PreAuth != 4<<10 || hp.MaxSessions != 4 || !hp.CloseOnNotification || hp.Selection != handshake.SelectIntersect ||
		hp.DecodeHello != nil || hp.PreLookup != nil || hp.UsableHello != nil || hp.Authorize != nil || hp.Extend != nil {
		t.Errorf("FAIL HFSC's protocol settings changed: %+v", hp)
	}
	// V1, through HFSC's labels as the package gives them now.
	v1 := handshake.Hello{Protocols: []string{"hfsc/1"}, Profiles: []string{"jsonrpc", "spool"}, Encodings: []string{"identity"},
		GrantID: "00112233445566778899aabbccddeeff", ClientNonce: strings.Repeat("aa", 32)}
	res := handshake.Result{Protocol: "hfsc/1", Profiles: []string{"jsonrpc", "spool"}, Encodings: []string{"identity"},
		ServerNonce: strings.Repeat("bb", 32)}
	tr, err := handshake.Transcript(handshake.HFSCLabels(), v1, res, nil)
	if err != nil {
		t.Fatal(err)
	}
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	server, _ := handshake.MAC(key, handshake.HFSCLabels().ServerProof, tr)
	if len(tr) != 297 || hex.EncodeToString(handshake.TH(tr)) != "f09c4d67b0d38355907092c16ed793ec6b4b77527fce3fe55e7ae2df349dd7dc" ||
		hex.EncodeToString(server) != "9cc6446b450c561afa0e31c6a3475b33130c68a4ae495604b752cbdef38bf3d9" {
		t.Errorf("FAIL V1 differs beside CSSA's listener: len %d, TH %x", len(tr), handshake.TH(tr))
	}
}

// TestPreAuthQueueEvictOldest is row A19 on CSSA's settings over PS's queue
// (0044 G10, whose timer PS tests in TestPreAuthQueue): 16 slots, a queue of
// 64 and the 10 s queue wait; with the slots busy and the queue full, the
// oldest queued connection is closed for the new one; a queued connection's
// timers start when it takes a slot, not when it arrived.
func TestPreAuthQueueEvictOldest(t *testing.T) {
	slots := make(chan ipc.Peer, 256)
	r := newRig(t, func(c *Collector) { c.onSlot = func(p ipc.Peer) { slots <- p } })
	cfg := r.c.listenerConfig()
	if cfg.Admission != (ipc.Admission{Slots: 16, Queue: 64, QueueWait: 10 * time.Second}) || cfg.FirstFrame != 2*time.Second || cfg.Handshake != 10*time.Second {
		t.Errorf("FAIL CSSA's pre-auth settings %+v", cfg)
	}
	hello := helloSpec{cred: unknownCred(t), profile: wire.ProfileDefault, ext: readerExt()}
	open := func() *client {
		cl := r.dial()
		_, p := hello.hello()
		cl.sendJSON(map[string]any{"jsonrpc": "2.0", "id": "hello", "method": wire.MethodHello, "params": p})
		return cl
	}
	var held []*client
	for range preAuthSlots {
		held = append(held, open())
	}
	for range preAuthSlots {
		<-slots
	}
	var queued []*client
	for range preAuthQueue {
		queued = append(queued, open())
	}
	newest := open()
	first := make(chan string, 2)
	go func() { _, err := queued[0].read(); first <- "oldest queued: " + errText(err) }()
	go func() { _, err := newest.read(); first <- "newest: " + errText(err) }()
	if got := <-first; !strings.HasPrefix(got, "oldest queued: ") || !strings.HasSuffix(got, "closed") {
		t.Fatalf("FAIL with the queue full the first closed was %s, want the oldest queued", got)
	}
	freed := time.Now()
	_ = held[0].nc.Close()
	p := <-slots
	if p.AcceptedAt.Before(freed) {
		t.Errorf("FAIL a queued connection's timers start at %v, before the slot freed at %v", p.AcceptedAt, freed)
	}
}

// errText is "closed" for a read the collector ended, else the frame's
// arrival.
func errText(err error) string {
	if err != nil {
		return "closed"
	}
	return "a frame"
}
