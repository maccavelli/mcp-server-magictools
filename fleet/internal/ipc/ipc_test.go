package ipc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
)

type countingConn struct {
	net.Conn
	reads int
}

func (c *countingConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.reads += n
	return n, err
}

func shortDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp(os.TempDir(), "ipc-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func TestPeerUIDMismatchRefused(t *testing.T) {
	ln := listenOne(t, HFSC(shortDir(t), "ns", "inst"))
	var got *countingConn
	ln.wrap = func(c net.Conn) net.Conn {
		got = &countingConn{Conn: c}
		return got
	}
	// The credential check waits until the client has written. A planted read
	// before that check then sees the byte; the production check does not read.
	wrote := make(chan struct{})
	ln.creds = func(net.Conn) (creds, error) {
		<-wrote
		return creds{UID: currentUID() + 1, PID: os.Getpid()}, nil
	}
	done := acceptAsync(ln)
	client, err := Dial(context.Background(), ln.Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if _, err := client.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	close(wrote)
	gotAccept := waitAccept(t, done)
	if !errors.Is(gotAccept.err, ErrForeignPeer) {
		t.Fatalf("Accept err = %v, want ErrForeignPeer", gotAccept.err)
	}
	if got == nil || got.reads != 0 {
		t.Fatalf("UID check read a byte: %+v", got)
	}
}

func TestPeerPIDNotAuthorization(t *testing.T) {
	ln := listenOne(t, HFSC(shortDir(t), "ns", "inst"))
	ln.creds = func(net.Conn) (creds, error) {
		return creds{UID: currentUID(), PID: os.Getpid() + 1}, nil
	}
	done := acceptAsync(ln)
	client, err := Dial(context.Background(), ln.Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	gotAccept := waitAccept(t, done)
	if gotAccept.err != nil {
		t.Fatal(gotAccept.err)
	}
	defer gotAccept.c.Close()
	peer, ok := PeerOf(gotAccept.c)
	if !ok || peer.PID == 0 {
		t.Fatalf("peer = %+v ok=%v", peer, ok)
	}
}

func TestPreAuthEvictOldest(t *testing.T) {
	cfg := HFSC(shortDir(t), "ns", "inst")
	cfg.Admission.Slots = 2
	ln := listenOne(t, cfg)
	var clients []net.Conn
	for i := 0; i < 3; i++ {
		done := acceptAsync(ln)
		c, err := Dial(context.Background(), ln.Addr())
		if err != nil {
			t.Fatal(err)
		}
		clients = append(clients, c)
		gotAccept := waitAccept(t, done)
		if gotAccept.err != nil {
			t.Fatalf("accept %d: %v", i, gotAccept.err)
		}
		t.Cleanup(func() { _ = gotAccept.c.Close() })
	}
	_ = clients[0].SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 1)
	if _, err := clients[0].Read(buf); err == nil || isTimeout(err) {
		t.Fatalf("oldest pending connection was kept: %v", err)
	}
	_ = clients[2].SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	_, err := clients[2].Read(buf)
	if err == nil || !isTimeout(err) {
		t.Fatalf("newest connection was refused: %v", err)
	}
	for _, c := range clients {
		_ = c.Close()
	}
}

// TestListenerSettingsIndependent runs a queued listener beside HFSC's in one
// process. The queued listener is configured first, so a setting held in a
// package variable would be overwritten by HFSC's (G10, P9).
func TestListenerSettingsIndependent(t *testing.T) {
	queuedCfg := Config{
		Dir: shortDir(t), Namespace: "ns", Instance: "b",
		Admission:  Admission{Slots: 1, Queue: 1, QueueWait: time.Hour},
		Ceilings:   frame.Ceilings{PreAuth: 1024, Authed: 2048},
		FirstFrame: 3 * time.Second, Handshake: 9 * time.Second,
	}
	queued := newQueueRig(t, queuedCfg)
	hfsc := newQueueRig(t, HFSC(shortDir(t), "ns", "a"))

	body := bytes.Repeat([]byte{1}, 2000)
	var buf bytes.Buffer
	if err := hfsc.ln.NewCodec().Write(&buf, body); err != nil {
		t.Fatalf("HFSC's listener lost its 4 KiB pre-auth ceiling: %v", err)
	}
	buf.Reset()
	if err := queued.ln.NewCodec().Write(&buf, body); err == nil {
		t.Fatal("the queued listener took HFSC's pre-auth ceiling")
	}
	if hfsc.ln.cfg.Admission != (Admission{Slots: HFSCSlots}) || hfsc.ln.cfg.FirstFrame != HFSCFirstFrame || hfsc.ln.cfg.Handshake != HFSCHandshake {
		t.Fatalf("HFSC's settings changed: %+v", hfsc.ln.cfg)
	}

	// The queued listener queues its second connection; it does not evict.
	_, s1 := queued.dial()
	_, q2 := queued.dial()
	assertOpen(t, "the queued listener's slot holder", s1)
	assertOpen(t, "the queued listener's waiting connection", q2)
	if !queued.saw(evQueued, q2) {
		t.Fatal("the queued listener did not queue at its slot cap")
	}

	// HFSC's listener still evicts the oldest at 8 and queues nothing.
	var hfscConns []*recConn
	for i := 0; i <= HFSCSlots; i++ {
		_, c := hfsc.dial()
		hfscConns = append(hfscConns, c)
	}
	assertClosed(t, "HFSC's oldest pending connection at the cap", hfscConns[0])
	if !hfsc.saw(evEvicted, hfscConns[0]) {
		t.Fatal("HFSC's listener did not evict the oldest at its cap")
	}
	if hfsc.saw(evQueued, hfscConns[HFSCSlots]) {
		t.Fatal("HFSC's listener queued a connection")
	}
	assertOpen(t, "HFSC's newest connection", hfscConns[HFSCSlots])
}

// TestCodecPerConnection is review finding I6: each connection's codec is its
// own, so authenticating one connection does not raise the pre-auth ceiling of
// another on the same listener, and connections' codecs share no mutable state
// (run under -race, the goroutines below race on a shared codec).
func TestCodecPerConnection(t *testing.T) {
	ln := listenOne(t, HFSC(shortDir(t), "ns", "codec"))
	body := bytes.Repeat([]byte{1}, frame.HFSCPreAuth+1)

	const conns = 8
	var wg sync.WaitGroup
	problems := make(chan string, conns)
	for i := range conns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := ln.NewCodec()
			c.SetAuthenticated(i%2 == 0)
			var out bytes.Buffer
			err := c.Write(&out, body)
			if i%2 == 0 && err != nil {
				problems <- fmt.Sprintf("connection %d (authenticated): %v", i, err)
			}
			if i%2 == 1 && !errors.Is(err, frame.ErrCeiling) {
				problems <- fmt.Sprintf("connection %d (pending): err = %v, want ErrCeiling", i, err)
			}
		}()
	}
	wg.Wait()
	close(problems)
	for p := range problems {
		t.Error(p)
	}

	authed, pending := ln.NewCodec(), ln.NewCodec()
	authed.SetAuthenticated(true)
	var buf bytes.Buffer
	if err := authed.Write(&buf, body); err != nil {
		t.Fatalf("the authenticated connection kept the pre-auth ceiling: %v", err)
	}
	buf.Reset()
	if err := pending.Write(&buf, body); !errors.Is(err, frame.ErrCeiling) {
		t.Fatalf("a pending connection took another connection's authenticated ceiling: err = %v", err)
	}
	if fresh := ln.NewCodec(); fresh.Write(&buf, body) == nil {
		t.Fatal("a new connection's codec starts authenticated")
	}
}

type acceptResult struct {
	c   net.Conn
	err error
}

// acceptAsync starts Accept before Dial. A Windows named pipe does not complete
// a client open until Accept is waiting; a Unix socket does not care.
func acceptAsync(ln *Listener) <-chan acceptResult {
	ch := make(chan acceptResult, 1)
	go func() {
		c, err := ln.Accept()
		ch <- acceptResult{c, err}
	}()
	return ch
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

func waitAccept(t *testing.T, ch <-chan acceptResult) acceptResult {
	t.Helper()
	select {
	case got := <-ch:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("Accept did not return")
		return acceptResult{}
	}
}

// TestEndpointNameRefused (0044 row G80, record passes 30 and 31): a name
// outside ^[a-z][a-z0-9]{0,15}$, or a reserved one, is refused with
// ErrEndpointName before any directory is made or anything binds.
func TestEndpointNameRefused(t *testing.T) {
	for _, name := range []string{"a/b", `a\b`, ".", "..", "Cssa", "a234567890123456b", "hfsc", "broker", "9a", "a-b"} {
		dir := shortDir(t)
		cfg := HFSC(dir, "ns", "inst")
		cfg.EndpointName = name
		ln, err := Listen(cfg)
		if err == nil {
			_ = ln.Close()
		}
		if !errors.Is(err, ErrEndpointName) {
			t.Errorf("FAIL name %q: Listen = %v, want ErrEndpointName", name, err)
		}
		if _, serr := os.Stat(filepath.Join(dir, "run")); !os.IsNotExist(serr) {
			t.Errorf("FAIL name %q: run/ was made (%v)", name, serr)
		}
	}
	ok := HFSC(shortDir(t), "ns", "inst")
	ok.EndpointName = "a234567890123456"
	listenOne(t, ok)
}

func listenOne(t *testing.T, cfg Config) *Listener {
	t.Helper()
	ln, err := Listen(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	return ln
}
