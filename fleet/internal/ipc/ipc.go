package ipc

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
)

// HFSC admission and timers.
const (
	HFSCSlots      = 8
	HFSCFirstFrame = 2 * time.Second
	HFSCHandshake  = 10 * time.Second
)

// ErrForeignPeer means the peer UID is not this process's UID. No byte was read.
var ErrForeignPeer = errors.New("ipc: foreign peer")

// Admission is one listener's pre-auth cap, a setting of that listener only.
//
// Slots is the number of connections that may be pending authentication at
// once. With Queue 0 (HFSC's setting) a connection that arrives at the cap
// closes the oldest pending one and takes its place. With a non-zero Queue it
// waits instead, in accept order, for at most QueueWait: when the queue is
// full the oldest queued connection is closed to admit the new one, and a
// freed slot goes to the oldest queued connection. No byte is read from a
// queued connection, and its first-frame and handshake timers start when it
// takes a slot.
type Admission struct {
	Slots     int
	Queue     int
	QueueWait time.Duration
}

// stopper is the part of *time.Timer the listener uses.
type stopper interface{ Stop() bool }

// admitEvent names one admission decision, reported to the test seam.
type admitEvent int

const (
	evSlot      admitEvent = iota + 1 // the connection took a pre-auth slot
	evQueued                          // every slot taken; the connection waits
	evEvicted                         // queue 0: the oldest slot holder closed at the cap
	evQueueFull                       // the oldest queued connection closed for a new one
	evQueueWait                       // a queued connection closed at the queue wait
	evRefused                         // the peer check refused the connection
	evHandled                         // the accept loop finished with the connection
)

// Config is one listener. A zero Generation is filled from crypto/rand on Windows.
type Config struct {
	Dir        string
	Namespace  string
	Instance   string
	Generation []byte
	Admission  Admission
	Ceilings   frame.Ceilings
	FirstFrame time.Duration
	Handshake  time.Duration
	// EndpointName names the endpoint (0044 rows G78 to G80): empty, as HFSC
	// leaves it, keeps HFSC's names byte for byte (run/broker.sock, an hfsc-
	// temp directory holding broker.sock, the pipe
	// <namespace>-hfsc-<instance>-<generation>); a name n gives run/<n>.sock,
	// an <n>- temp directory holding <n>.sock and the pipe
	// <namespace>-<n>-<instance>-<generation>. A non-empty name matches
	// ^[a-z][a-z0-9]{0,15}$ and is neither hfsc nor broker; Listen refuses any
	// other with ErrEndpointName before it makes anything.
	EndpointName string
}

// ErrEndpointName is a Config.EndpointName that is not one lower-case path
// and pipe component, or a reserved name (0044 row G80).
var ErrEndpointName = errors.New("ipc: endpoint name must match ^[a-z][a-z0-9]{0,15}$ and not be hfsc or broker")

// checkEndpointName is G80's rule: empty, or ^[a-z][a-z0-9]{0,15}$ and
// neither hfsc nor broker, which would give HFSC's names.
func checkEndpointName(n string) error {
	if n == "" {
		return nil
	}
	if len(n) > 16 || n == "hfsc" || n == "broker" || n[0] < 'a' || n[0] > 'z' {
		return ErrEndpointName
	}
	for i := 1; i < len(n); i++ {
		if c := n[i]; (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return ErrEndpointName
		}
	}
	return nil
}

// HFSC returns HFSC's listener settings for an instance directory.
func HFSC(dir, namespace, instance string) Config {
	return Config{
		Dir:        dir,
		Namespace:  namespace,
		Instance:   instance,
		Admission:  Admission{Slots: HFSCSlots, Queue: 0},
		Ceilings:   frame.HFSCCeilings(),
		FirstFrame: HFSCFirstFrame,
		Handshake:  HFSCHandshake,
	}
}

// Listener is one local endpoint.
//
// The first Accept starts one accept loop. The loop checks each peer, then
// gives the connection a slot, queues it, or closes it, by this listener's
// Admission. Accept returns connections as they take a slot.
type Listener struct {
	ln       net.Listener
	cfg      Config
	codec    *frame.Codec // template for NewCodec; never handed out or changed
	bound    string
	addr     string
	endpoint string

	start sync.Once
	mu    sync.Mutex
	cond  *sync.Cond
	slots []*accepted     // pending authentication, oldest first
	queue []*accepted     // waiting for a slot, oldest first
	ready []acceptOutcome // taken a slot or refused; not yet returned by Accept
	done  bool
	err   error

	// wrap, creds, now, afterFunc and observe are test seams. Listen sets now
	// and afterFunc; production leaves the others nil.
	wrap      func(net.Conn) net.Conn
	creds     func(net.Conn) (creds, error)
	now       func() time.Time
	afterFunc func(time.Duration, func()) stopper
	observe   func(admitEvent, net.Conn)
}

type creds struct {
	UID int
	PID int
}

type acceptOutcome struct {
	conn *accepted
	err  error
}

// accepted is a connection that passed the peer check. Its listener fields are
// guarded by the listener's mutex.
type accepted struct {
	net.Conn
	l          *Listener
	pid        int
	acceptedAt time.Time // when it took its slot
	inSlot     bool
	timer      stopper // the queue wait, while queued
}

// Close frees the connection's slot, if it holds one, and closes it.
func (a *accepted) Close() error {
	a.l.freeSlot(a)
	return a.Conn.Close()
}

// Peer is diagnostic information about an accepted connection. It is not an
// authorization input.
type Peer struct {
	PID int
	// AcceptedAt is when the connection took its pre-auth slot. The
	// first-frame and handshake timers start there, not at accept.
	AcceptedAt time.Time
}

func realAfterFunc(d time.Duration, f func()) stopper { return time.AfterFunc(d, f) }

// Listen binds one endpoint. The socket directory is created 0700 before bind
// and checked after. The bound directory is written to run/endpoint before
// the listener is returned, so nothing is accepted first. Settings that cannot
// be honoured are refused before anything is bound.
func Listen(cfg Config) (*Listener, error) {
	if err := checkEndpointName(cfg.EndpointName); err != nil {
		return nil, err
	}
	if cfg.Admission.Slots <= 0 {
		return nil, errors.New("ipc: admission slots must be positive")
	}
	if cfg.Admission.Queue < 0 {
		return nil, errors.New("ipc: admission queue must not be negative")
	}
	if cfg.Admission.Queue > 0 && cfg.Admission.QueueWait <= 0 {
		return nil, errors.New("ipc: a non-zero admission queue needs a positive queue wait")
	}
	codec, err := frame.New(cfg.Ceilings)
	if err != nil {
		return nil, err
	}
	ln, err := bindEndpoint(cfg)
	if err != nil {
		return nil, err
	}
	ln.codec = codec
	ln.cond = sync.NewCond(&ln.mu)
	ln.now = time.Now
	ln.afterFunc = realAfterFunc
	return ln, nil
}

// NewCodec returns a new frame codec for one connection, with this listener's
// ceilings and the pre-auth ceiling selected. Call it once per connection:
// SetAuthenticated then changes only that connection's ceiling, and no codec
// state is shared between connections (review finding I6).
func (l *Listener) NewCodec() *frame.Codec {
	c := *l.codec
	return &c
}

// Addr returns the socket path or the pipe name.
func (l *Listener) Addr() string { return l.addr }

// BoundDir returns the directory that holds the socket, which may be a temp
// fallback. On Windows it is empty.
func (l *Listener) BoundDir() string { return l.bound }

// EndpointFile returns the path of the atomic endpoint record. On Windows it
// is empty.
func (l *Listener) EndpointFile() string { return l.endpoint }

// Close closes the listener, every connection still pending authentication
// and every queued connection.
func (l *Listener) Close() error {
	l.mu.Lock()
	l.done = true
	var conns []net.Conn
	for _, a := range l.slots {
		a.inSlot = false
		conns = append(conns, a.Conn)
	}
	for _, a := range l.queue {
		a.timer.Stop()
		conns = append(conns, a.Conn)
	}
	l.slots, l.queue, l.ready = nil, nil, nil
	l.cond.Broadcast()
	l.mu.Unlock()
	var err error
	for _, c := range conns {
		if cerr := c.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}
	if l.ln != nil {
		if cerr := l.ln.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}
	return err
}

// Accept returns the next connection that has taken a pre-auth slot, or the
// error of a refused one. A foreign peer is closed before any read.
func (l *Listener) Accept() (net.Conn, error) {
	l.start.Do(func() { go l.loop() })
	l.mu.Lock()
	defer l.mu.Unlock()
	for len(l.ready) == 0 {
		if l.done {
			if l.err != nil {
				return nil, l.err
			}
			return nil, net.ErrClosed
		}
		l.cond.Wait()
	}
	out := l.ready[0]
	l.ready = l.ready[1:]
	if out.err != nil {
		return nil, out.err
	}
	return out.conn, nil
}

// Release frees conn's pre-auth slot once it has authenticated; the oldest
// queued connection, if any, takes it. Closing conn frees it too. A released
// connection is no longer closed by Close.
func (l *Listener) Release(conn net.Conn) {
	a, ok := conn.(*accepted)
	if !ok || a.l != l {
		return
	}
	l.freeSlot(a)
}

const (
	minAcceptBackoff = 5 * time.Millisecond
	maxAcceptBackoff = time.Second
)

func (l *Listener) loop() {
	backoff := time.Duration(0)
	for {
		raw, err := l.ln.Accept()
		if err != nil {
			l.mu.Lock()
			if l.done || errors.Is(err, net.ErrClosed) {
				l.done = true
				if l.err == nil {
					l.err = err
				}
				l.cond.Broadcast()
				l.mu.Unlock()
				return
			}
			l.pushErrLocked(err)
			l.mu.Unlock()
			backoff = min(max(2*backoff, minAcceptBackoff), maxAcceptBackoff)
			time.Sleep(backoff)
			continue
		}
		backoff = 0
		l.handle(raw)
	}
}

func (l *Listener) handle(raw net.Conn) {
	conn := raw
	if l.wrap != nil {
		conn = l.wrap(raw)
	}
	cr, err := l.peer(raw)
	if err != nil {
		closeConn(conn)
		l.mu.Lock()
		l.pushErrLocked(err)
		l.emitLocked(evHandled, conn)
		l.mu.Unlock()
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if cr.UID >= 0 && cr.UID != currentUID() {
		closeConn(conn)
		l.emitLocked(evRefused, conn)
		l.pushErrLocked(ErrForeignPeer)
		l.emitLocked(evHandled, conn)
		return
	}
	l.admitLocked(&accepted{Conn: conn, l: l, pid: cr.PID})
	l.emitLocked(evHandled, conn)
}

func (l *Listener) peer(conn net.Conn) (creds, error) {
	if l.creds != nil {
		return l.creds(conn)
	}
	return platformCreds(conn)
}

// admitLocked gives a checked connection a slot, queues it, or, with queue 0,
// evicts the oldest slot holder for it. It never refuses the new connection.
func (l *Listener) admitLocked(a *accepted) {
	if l.done {
		closeConn(a.Conn)
		return
	}
	if len(l.slots) < l.cfg.Admission.Slots {
		l.slotLocked(a)
		return
	}
	if l.cfg.Admission.Queue == 0 {
		oldest := l.slots[0]
		l.slots = l.slots[1:]
		oldest.inSlot = false
		l.dropReadyLocked(oldest)
		closeConn(oldest.Conn)
		l.emitLocked(evEvicted, oldest.Conn)
		l.slotLocked(a)
		return
	}
	if len(l.queue) >= l.cfg.Admission.Queue {
		oldest := l.queue[0]
		l.queue = l.queue[1:]
		oldest.timer.Stop()
		closeConn(oldest.Conn)
		l.emitLocked(evQueueFull, oldest.Conn)
	}
	l.queue = append(l.queue, a)
	a.timer = l.afterFunc(l.cfg.Admission.QueueWait, func() { l.expire(a) })
	l.emitLocked(evQueued, a.Conn)
}

// slotLocked starts the connection's timers and hands it to Accept.
func (l *Listener) slotLocked(a *accepted) {
	a.acceptedAt = l.now()
	if l.cfg.FirstFrame > 0 {
		if err := a.SetReadDeadline(a.acceptedAt.Add(l.cfg.FirstFrame)); err != nil {
			closeConn(a.Conn)
			l.pushErrLocked(err)
			l.promoteLocked()
			return
		}
	}
	a.inSlot = true
	l.slots = append(l.slots, a)
	l.ready = append(l.ready, acceptOutcome{conn: a})
	l.emitLocked(evSlot, a.Conn)
	l.cond.Signal()
}

// promoteLocked gives free slots to the oldest queued connections.
func (l *Listener) promoteLocked() {
	for !l.done && len(l.slots) < l.cfg.Admission.Slots && len(l.queue) > 0 {
		next := l.queue[0]
		l.queue = l.queue[1:]
		next.timer.Stop()
		l.slotLocked(next)
	}
}

func (l *Listener) freeSlot(a *accepted) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !a.inSlot {
		return
	}
	a.inSlot = false
	for i, s := range l.slots {
		if s == a {
			l.slots = append(l.slots[:i], l.slots[i+1:]...)
			break
		}
	}
	l.dropReadyLocked(a)
	l.promoteLocked()
}

// expire closes a connection still queued at its queue wait.
func (l *Listener) expire(a *accepted) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, q := range l.queue {
		if q == a {
			l.queue = append(l.queue[:i], l.queue[i+1:]...)
			closeConn(a.Conn)
			l.emitLocked(evQueueWait, a.Conn)
			return
		}
	}
}

func (l *Listener) dropReadyLocked(a *accepted) {
	for i, r := range l.ready {
		if r.conn == a {
			l.ready = append(l.ready[:i], l.ready[i+1:]...)
			return
		}
	}
}

// pushErrLocked hands an error to Accept. At most one error waits at a time,
// so refused peers cannot grow the list while nobody calls Accept.
func (l *Listener) pushErrLocked(err error) {
	if l.done {
		return
	}
	for _, r := range l.ready {
		if r.err != nil {
			return
		}
	}
	l.ready = append(l.ready, acceptOutcome{err: err})
	l.cond.Signal()
}

func (l *Listener) emitLocked(ev admitEvent, c net.Conn) {
	if l.observe != nil {
		l.observe(ev, c)
	}
}

func closeConn(c net.Conn) {
	if c == nil {
		return
	}
	if err := c.Close(); err != nil {
		return
	}
}

// PeerOf returns diagnostic peer data. The PID is not checked against an allow list.
func PeerOf(conn net.Conn) (Peer, bool) {
	a, ok := conn.(*accepted)
	if !ok {
		return Peer{}, false
	}
	a.l.mu.Lock()
	defer a.l.mu.Unlock()
	return Peer{PID: a.pid, AcceptedAt: a.acceptedAt}, true
}

// Dial dials a socket path or a pipe name.
func Dial(ctx context.Context, endpoint string) (net.Conn, error) {
	return dialEndpoint(ctx, endpoint)
}
