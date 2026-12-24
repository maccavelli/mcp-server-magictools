package collect

import (
	"context"
	jsonv2 "encoding/json/v2"
	"errors"
	"net"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
)

// pipeSession is an authenticated session of cr over an in-memory
// connection, as serve leaves one after its auth result: the collector's
// end and the peer's. Inside a synctest bubble its writes and their
// deadline run on the bubble's clock.
func pipeSession(t *testing.T, c *Collector, cr *credential, profile string) (*conn, net.Conn) {
	t.Helper()
	srv, peer := net.Pipe()
	codec, err := frame.New(frame.Ceilings{PreAuth: preAuthFrame, Authed: frameBytes})
	if err != nil {
		t.Fatal(err)
	}
	codec.SetAuthenticated(true)
	cn := &conn{c: c, nc: srv, codec: codec, ready: make(chan struct{}), done: make(chan struct{})}
	c.mu.Lock()
	s := &session{id: "s" + strconv.Itoa(len(c.conns)), cred: cr, role: cr.role, profile: profile, instance: instA, conn: cn}
	cn.sess = s
	c.conns[cn] = struct{}{}
	cr.sessions[s] = struct{}{}
	c.mu.Unlock()
	cn.markReady()
	return cn, peer
}

// peerFrames reads the peer's frames until its connection closes; the
// channel closes then.
func peerFrames(peer net.Conn) <-chan message {
	out := make(chan message, 8)
	go func() {
		defer close(out)
		codec, err := frame.New(frame.Ceilings{PreAuth: preAuthFrame, Authed: frameBytes})
		if err != nil {
			return
		}
		codec.SetAuthenticated(true)
		for {
			body, err := codec.Read(peer)
			if err != nil {
				return
			}
			var m message
			if jsonv2.Unmarshal(body, &m) != nil {
				return
			}
			out <- m
		}
	}()
	return out
}

// TestSlowPeerCloseBounded is row A38: Shutdown and Revoke send every
// session cssa.closing at once and wait only until their context ends, then
// close the rest with no notification; newest-wins does not wait for the
// older session's notify. One peer reads and one never does; in a synctest
// bubble each write's 10 s deadline runs on the bubble's clock, so one at a
// time would take 10 s.
func TestSlowPeerCloseBounded(t *testing.T) {
	e, _ := newEngine(t)
	runEngine(t, e)
	newBare := func(t *testing.T) (*Collector, *credential) {
		t.Helper()
		c, err := New(e, Options{Namespace: "mcp-test"})
		if err != nil {
			t.Fatal(err)
		}
		cr := &credential{id: "reader-1", role: wire.RoleReader, sessions: map[*session]struct{}{}}
		c.creds[cr.id] = cr
		return c, cr
	}
	legs := []struct {
		name, reason string
		call         func(c *Collector, ctx context.Context) error
	}{
		{"Shutdown", reasonShutdown, func(c *Collector, ctx context.Context) error { return c.Shutdown(ctx) }},
		{"Revoke", reasonRevoked, func(c *Collector, ctx context.Context) error { return c.Revoke(ctx, "reader-1") }},
	}
	for _, leg := range legs {
		t.Run(leg.name, func(t *testing.T) {
			c, cr := newBare(t)
			synctest.Test(t, func(t *testing.T) {
				slow, slowPeer := pipeSession(t, c, cr, wire.ProfileDefault)
				_, fastPeer := pipeSession(t, c, cr, wire.ProfileDefault)
				frames := peerFrames(fastPeer)
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				defer cancel()
				start := time.Now()
				err := leg.call(c, ctx)
				if took := time.Since(start); took != time.Second {
					t.Errorf("FAIL %s returned after %v, want 1s (its context)", leg.name, took)
				}
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("FAIL %s = %v, want the context's deadline", leg.name, err)
				}
				m, ok := <-frames
				var cp wire.ClosingParams
				if !ok || m.Method != wire.MethodClosing || jsonv2.Unmarshal(m.Params, &cp) != nil || cp.Reason != leg.reason {
					t.Errorf("FAIL %s: the reading peer's frame %+v (%v), want cssa.closing %s", leg.name, m, ok, leg.reason)
				}
				if got := slow.closedBy(); got != leg.reason {
					t.Errorf("FAIL %s: the slow peer's connection closed by %q, want %q", leg.name, got, leg.reason)
				}
				_ = slowPeer.Close()
				_ = fastPeer.Close()
			})
		})
	}

	// Newest-wins: supersede returns at once although the older session's
	// peer never reads; that connection closes when its write deadline ends.
	t.Run("newest-wins", func(t *testing.T) {
		c, cr := newBare(t)
		cr.role, cr.managed = wire.RoleProducer, "alpha"
		synctest.Test(t, func(t *testing.T) {
			old, oldPeer := pipeSession(t, c, cr, wire.ProfileDefault)
			start := time.Now()
			c.supersede(old.sess, instB)
			if took := time.Since(start); took != 0 {
				t.Errorf("FAIL supersede waited %v for the older session's notify, want 0", took)
			}
			time.Sleep(writeDeadline)
			synctest.Wait()
			if old.closedBy() == "" {
				t.Errorf("FAIL the older session's connection is open after its write deadline")
			}
			_ = oldPeer.Close()
		})
	})
}

// TestIdleReaderClosed is row A39: a reader session that sends nothing for
// 30 s on the engine's clock is closed with the close reason idle, and its
// slot is freed; a reader that sent a frame within 30 s is kept.
func TestIdleReaderClosed(t *testing.T) {
	checks := make(chan bool, 64)
	reasons := make(chan string, 64)
	ended := make(chan struct{}, 64)
	r := newRig(t, func(c *Collector) {
		c.idleChecked = func(closed bool) { checks <- closed }
		c.onClose = func(reason string) { reasons <- reason }
		c.onEnd = func() { ended <- struct{}{} }
	})
	h := readerHello(r.reader())
	var cls []*client
	for range readerSessions {
		cl, _ := r.session(h)
		cls = append(cls, cl)
	}
	r.fc.Advance(20 * time.Second)
	for i, cl := range cls[1:] {
		if !cl.ping() {
			t.Fatalf("FAIL reader %d closed at 20 s", i+1)
		}
	}
	r.fc.Advance(10 * time.Second) // 30 s: reader 0 has sent nothing since its auth
	closed := 0
	for range readerSessions {
		if <-checks {
			closed++
		}
	}
	if closed != 1 {
		t.Fatalf("FAIL %d readers closed idle at 30 s, want 1 (the silent one)", closed)
	}
	if reason := <-reasons; reason != reasonIdle {
		t.Errorf("FAIL the silent reader closed by %q, want %q", reason, reasonIdle)
	}
	// Record pass 35: cssa.closing with reason idle, then the close.
	expectClosing(t, "the silent reader", cls[0], "idle")
	<-ended // its session has left the table
	if out := r.dial().handshake(h); out.result == nil {
		t.Errorf("FAIL a reader after the idle close: %+v, want admitted (the slot freed)", out)
	}
	for i, cl := range cls[1:] {
		if !cl.ping() {
			t.Errorf("FAIL reader %d, which sent a request at 20 s, closed", i+1)
		}
	}
}
