package ipc

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// recConn records what the listener does to a server-side connection: reads,
// read deadlines and Close. Its fields are written by the accept loop and read
// by the test, so they sit behind a mutex.
type recConn struct {
	net.Conn
	mu        sync.Mutex
	closed    bool
	reads     int
	deadlines []time.Time
}

func (c *recConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.mu.Lock()
	c.reads += n
	c.mu.Unlock()
	return n, err
}

func (c *recConn) Close() error {
	c.mu.Lock()
	c.closed = true
	c.mu.Unlock()
	return c.Conn.Close()
}

func (c *recConn) SetReadDeadline(t time.Time) error {
	c.mu.Lock()
	c.deadlines = append(c.deadlines, t)
	c.mu.Unlock()
	return c.Conn.SetReadDeadline(t)
}

func (c *recConn) state() (closed bool, reads int, deadlines []time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed, c.reads, append([]time.Time(nil), c.deadlines...)
}

// fakeClock drives the listener's clock and queue-wait timers, so no
// wall-clock deadline decides an outcome. Advance fires due timers in the
// calling goroutine.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
}

type fakeTimer struct {
	clock   *fakeClock
	at      time.Time
	f       func()
	stopped bool
	fired   bool
}

func (t *fakeTimer) Stop() bool {
	t.clock.mu.Lock()
	defer t.clock.mu.Unlock()
	live := !t.stopped && !t.fired
	t.stopped = true
	return live
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) AfterFunc(d time.Duration, f func()) stopper {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &fakeTimer{clock: c, at: c.now.Add(d), f: f}
	c.timers = append(c.timers, t)
	return t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	var due []func()
	for _, t := range c.timers {
		if !t.stopped && !t.fired && !c.now.Before(t.at) {
			t.fired = true
			due = append(due, t.f)
		}
	}
	c.mu.Unlock()
	for _, f := range due {
		f()
	}
}

type admitted struct {
	ev admitEvent
	c  net.Conn
}

// queueRig is one listener under test: a fake clock, a recConn per accepted
// connection in arrival order, every admission event, and a consumer that
// calls Accept so slot holders are returned.
type queueRig struct {
	t        *testing.T
	ln       *Listener
	clock    *fakeClock
	mu       sync.Mutex
	conns    []*recConn
	events   chan admitted
	returned chan net.Conn
	seen     []admitted
}

func newQueueRig(t *testing.T, cfg Config) *queueRig {
	t.Helper()
	ln := listenOne(t, cfg)
	r := &queueRig{
		t:        t,
		ln:       ln,
		clock:    &fakeClock{now: time.Now()},
		events:   make(chan admitted, 256),
		returned: make(chan net.Conn, 64),
	}
	ln.now = r.clock.Now
	ln.afterFunc = r.clock.AfterFunc
	ln.wrap = func(c net.Conn) net.Conn {
		rc := &recConn{Conn: c}
		r.mu.Lock()
		r.conns = append(r.conns, rc)
		r.mu.Unlock()
		return rc
	}
	ln.observe = func(ev admitEvent, c net.Conn) { r.events <- admitted{ev, c} }
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			r.returned <- c
		}
	}()
	return r
}

// dial connects one client, writes one byte, and waits until the listener has
// finished admitting it. It returns the client and the server-side recConn.
func (r *queueRig) dial() (net.Conn, *recConn) {
	r.t.Helper()
	client, err := Dial(context.Background(), r.ln.Addr())
	if err != nil {
		r.t.Fatal(err)
	}
	r.t.Cleanup(func() { _ = client.Close() })
	if _, err := client.Write([]byte{1}); err != nil {
		r.t.Fatal(err)
	}
	for {
		e := r.next()
		if e.ev == evHandled {
			rc, ok := e.c.(*recConn)
			if !ok {
				r.t.Fatalf("handled event carries %T, want *recConn", e.c)
			}
			return client, rc
		}
	}
}

// next returns the next admission event. The bound only turns a hang into a
// failure; it never makes a case pass.
func (r *queueRig) next() admitted {
	r.t.Helper()
	select {
	case e := <-r.events:
		r.mu.Lock()
		r.seen = append(r.seen, e)
		r.mu.Unlock()
		return e
	case <-time.After(5 * time.Second):
		r.t.Fatal("no admission event within 5s")
		return admitted{}
	}
}

// drain records events already emitted without waiting for more.
func (r *queueRig) drain() {
	for {
		select {
		case e := <-r.events:
			r.mu.Lock()
			r.seen = append(r.seen, e)
			r.mu.Unlock()
		default:
			return
		}
	}
}

func (r *queueRig) saw(ev admitEvent, c *recConn) bool {
	r.drain()
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.seen {
		if e.ev == ev && e.c == net.Conn(c) {
			return true
		}
	}
	return false
}

// accepted waits for the next connection Accept returns.
func (r *queueRig) accepted() net.Conn {
	r.t.Helper()
	select {
	case c := <-r.returned:
		return c
	case <-time.After(5 * time.Second):
		r.t.Fatal("Accept returned nothing within 5s")
		return nil
	}
}

func serverConn(t *testing.T, c net.Conn) *recConn {
	t.Helper()
	a, ok := c.(*accepted)
	if !ok {
		t.Fatalf("Accept returned %T", c)
	}
	rc, ok := a.Conn.(*recConn)
	if !ok {
		t.Fatalf("accepted wraps %T", a.Conn)
	}
	return rc
}

func queuedConfig(t *testing.T) Config {
	cfg := HFSC(shortDir(t), "ns", "q")
	cfg.Admission = Admission{Slots: 1, Queue: 2, QueueWait: 10 * time.Second}
	cfg.FirstFrame = 2 * time.Second
	cfg.Handshake = 10 * time.Second
	return cfg
}

func assertOpen(t *testing.T, name string, c *recConn) {
	t.Helper()
	if closed, _, _ := c.state(); closed {
		t.Fatalf("%s was closed", name)
	}
}

func assertClosed(t *testing.T, name string, c *recConn) {
	t.Helper()
	if closed, _, _ := c.state(); !closed {
		t.Fatalf("%s was not closed", name)
	}
}

func TestPreAuthQueue(t *testing.T) {
	t.Run("queue full closes the oldest queued", queueFullClosesOldest)
	t.Run("queued connection closed at the queue wait", queueWaitCloses)
	t.Run("freed slot goes to the oldest queued", freedSlotToOldest)
	t.Run("timers start at the slot", timersStartAtSlot)
	t.Run("invalid queue settings refused", invalidQueueRefused)
}

// queueFullClosesOldest is the G10 subtestqueue full closes the oldest queued.
func queueFullClosesOldest(t *testing.T) {
	r := newQueueRig(t, queuedConfig(t))
	_, s1 := r.dial()
	_, q2 := r.dial()
	_, q3 := r.dial()
	_, q4 := r.dial()
	assertOpen(t, "the slot holder", s1)
	assertClosed(t, "the oldest queued connection", q2)
	assertOpen(t, "the second queued connection", q3)
	assertOpen(t, "the newest connection", q4)
	if !r.saw(evQueued, q4) {
		t.Fatal("the newest connection was not queued")
	}
	if !r.saw(evQueueFull, q2) {
		t.Fatal("the oldest queued connection was not closed for the full queue")
	}
	// The closed connection left the queue, so the queue length holds: a
	// second overflow closes the next oldest, q3, not q2 again (review
	// finding I4).
	_, q5 := r.dial()
	assertClosed(t, "the oldest queued connection at the second overflow", q3)
	assertOpen(t, "the queued connection after the second overflow", q4)
	assertOpen(t, "the newest connection after the second overflow", q5)
	if !r.saw(evQueueFull, q3) {
		t.Fatal("the second overflow did not close the oldest still-queued connection")
	}
	assertOpen(t, "the slot holder after the second overflow", s1)
	// (5) No byte is read from a queued connection, though each client wrote one.
	for name, c := range map[string]*recConn{"q2": q2, "q3": q3, "q4": q4, "q5": q5} {
		if _, reads, _ := c.state(); reads != 0 {
			t.Fatalf("%s: %d bytes read while queued", name, reads)
		}
	}
}

// queueWaitCloses is the G10 subtestqueued connection closed at the queue wait.
func queueWaitCloses(t *testing.T) {
	cfg := queuedConfig(t)
	r := newQueueRig(t, cfg)
	_, s1 := r.dial()
	_, q2 := r.dial()
	r.clock.Advance(cfg.Admission.QueueWait - time.Nanosecond)
	assertOpen(t, "a connection queued for less than the queue wait", q2)
	r.clock.Advance(time.Nanosecond)
	assertClosed(t, "a connection queued for the queue wait", q2)
	if !r.saw(evQueueWait, q2) {
		t.Fatal("no queue-wait event for the expired connection")
	}
	assertOpen(t, "the slot holder", s1)
	// The expired connection left the queue: when the slot frees, it goes
	// to the connection queued after it, never to the closed one (review
	// finding I4).
	_, q3 := r.dial()
	first := r.accepted()
	if serverConn(t, first) != s1 {
		t.Fatal("Accept did not return the slot holder first")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	next := r.accepted()
	if got := serverConn(t, next); got == q2 {
		t.Fatal("the freed slot went to the connection closed at its queue wait")
	} else if got != q3 {
		t.Fatal("the freed slot went to an unknown connection")
	}
	_ = next.Close()
}

// freedSlotToOldest is the G10 subtestfreed slot goes to the oldest queued.
func freedSlotToOldest(t *testing.T) {
	r := newQueueRig(t, queuedConfig(t))
	r.dial()
	_, q2 := r.dial()
	_, q3 := r.dial()
	first := r.accepted()
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second := r.accepted()
	if got := serverConn(t, second); got != q2 {
		t.Fatal("the slot freed by Close went to a newer queued connection")
	}
	assertOpen(t, "the queued connection still waiting", q3)
	r.ln.Release(second)
	third := r.accepted()
	if got := serverConn(t, third); got != q3 {
		t.Fatal("the slot freed by Release did not go to the next queued connection")
	}
	_ = second.Close()
	_ = third.Close()
}

// timersStartAtSlot is the G10 subtesttimers start at the slot.
func timersStartAtSlot(t *testing.T) {
	cfg := queuedConfig(t)
	r := newQueueRig(t, cfg)
	r.dial()
	_, q2 := r.dial()
	queuedAt := r.clock.Now()
	r.clock.Advance(cfg.FirstFrame + time.Second)
	closed, _, deadlines := q2.state()
	if closed {
		t.Fatal("a queued connection was closed for the first-frame time")
	}
	if len(deadlines) != 0 {
		t.Fatalf("a queued connection has a read deadline: %v", deadlines)
	}
	first := r.accepted()
	slotAt := r.clock.Now()
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second := r.accepted()
	if serverConn(t, second) != q2 {
		t.Fatal("the freed slot went elsewhere")
	}
	_, _, deadlines = q2.state()
	if len(deadlines) != 1 || !deadlines[0].Equal(slotAt.Add(cfg.FirstFrame)) {
		t.Fatalf("first-frame deadline = %v, want [%v] (slot time + %v; queued at %v)", deadlines, slotAt.Add(cfg.FirstFrame), cfg.FirstFrame, queuedAt)
	}
	peer, ok := PeerOf(second)
	if !ok || !peer.AcceptedAt.Equal(slotAt) {
		t.Fatalf("AcceptedAt = %v, want the slot time %v (queued at %v)", peer.AcceptedAt, slotAt, queuedAt)
	}
	_ = second.Close()
}

// invalidQueueRefused is the G10 subtestinvalid queue settings refused.
func invalidQueueRefused(t *testing.T) {
	for _, tc := range []struct {
		name string
		adm  Admission
	}{
		{"negative queue", Admission{Slots: 1, Queue: -1, QueueWait: time.Second}},
		{"queue with zero wait", Admission{Slots: 1, Queue: 1}},
		{"queue with negative wait", Admission{Slots: 1, Queue: 1, QueueWait: -time.Second}},
	} {
		dir := shortDir(t)
		cfg := HFSC(dir, "ns", "refused")
		cfg.Generation = []byte("fedcba9876543210")
		cfg.Admission = tc.adm
		if ln, err := Listen(cfg); err == nil {
			_ = ln.Close()
			t.Fatalf("%s: Listen accepted %+v", tc.name, tc.adm)
		}
		if _, err := os.Lstat(filepath.Join(dir, "run")); !os.IsNotExist(err) {
			t.Fatalf("%s: Listen created the run directory before refusing (%v)", tc.name, err)
		}
		cfg.Admission = Admission{Slots: 1}
		ln, err := Listen(cfg)
		if err != nil {
			t.Fatalf("%s: the endpoint was left bound: %v", tc.name, err)
		}
		if err := ln.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
