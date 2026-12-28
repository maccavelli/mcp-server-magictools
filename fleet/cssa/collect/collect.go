package collect

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// The collector's settings (sections 6, 7 and 9; A.9).
const (
	// endpointName names the endpoint run/cssa.sock and the pipe
	// <namespace>-cssa-<instance>-<nonce> (0044 rows G78 to G80).
	endpointName = "cssa"
	// preAuthSlots, preAuthQueue and queueWait are section 9's pre-auth
	// admission (owner ruling Q14; row A19), set on PS's queue (0044 G10).
	preAuthSlots = 16
	preAuthQueue = 64
	queueWait    = 10 * time.Second
	// preAuthFrame and frameBytes are A.6's 4 KiB pre-auth frame and CSSA's
	// 256 KiB frame (section 9).
	preAuthFrame = 4 << 10
	frameBytes   = 256 << 10
	// firstFrame and handshakeTimer are A.6's timers, started at the slot
	// (A.9 step 0).
	firstFrame     = 2 * time.Second
	handshakeTimer = 10 * time.Second
	// readerSessions and controlSessions are A.9 step 5's caps (rows A11,
	// A21); producerAdmissions in admissionWindow is A10's rate.
	readerSessions     = 8
	controlSessions    = 2
	producerAdmissions = 10
	admissionWindow    = 60 * time.Second
	// readerRetry is the retryAfterMs of a reader's or a control session's
	// 3001; a session's end frees the slot, so no window decides it.
	readerRetry = time.Second
	// The session limits of A.4's AuthResult (section 9's sizes).
	maxBatchRecords  = 256
	dedupWindow      = 8192
	maxOutboxRecords = 4096
	maxOutboxBytes   = 2 << 20
	// writeDeadline bounds one frame write, as HFSC's broker's does.
	writeDeadline = 10 * time.Second
	// maxDepth is the nesting pre-scan limit of section 6's profile (row W1).
	maxDepth = 32
	// readerIdle closes a reader session that sends nothing for 3 idle
	// heartbeat intervals at section 9's default of 10 s, a reader declaring
	// none (row A39).
	defaultHeartbeat = 10 * time.Second
	readerIdle       = 3 * defaultHeartbeat
	// controlIdle closes a control session that sends nothing for 60 s, so
	// a silent one frees its credential's slot (row A40).
	controlIdle = 60 * time.Second
)

// ErrClosed is returned once the collector has shut down.
var ErrClosed = errors.New("collect: closed")

// ErrNoLock is the start refused on an engine that holds no instance LOCK
// (rows A31, A36): nothing is bound.
var ErrNoLock = errors.New("collect: the engine holds no instance LOCK")

// Options configures a Collector.
type Options struct {
	// Namespace is the host's namespace, the first part of the Windows pipe
	// name (section 6). The listener refuses an empty one on Windows.
	Namespace string
	// Logger receives the collector's diagnostics and, at trace level, its
	// frame tap, redacted before formatting (row A9). Nil discards.
	Logger *slog.Logger
}

// Collector is the gateway's CSSA collector: the listener, the A.9 handshake
// server, the credential table and the sessions. Build one with New and start
// it with Start, once the engine is running.
type Collector struct {
	e     *cssa.Engine
	st    *core.Stores
	clock cssa.Clock // the engine's (Options.Clock): A39's idle timers
	opts  Options
	log   *slog.Logger
	tap   *tap

	// Test seams, nil in production. protocol replaces wire.CSSAProtocol
	// (row A28); onSlot sees each connection's slot (row A19); authPause runs
	// as Authorize begins (row A29); onCreate runs as each run file is opened
	// (row A20); onClose names why a connection closed (row A26); lockWaiting
	// runs as Start begins to wait for the LOCK, and onListen as it binds
	// (row A36); lookups counts credential lookups (rows A24, A26); onEnd
	// runs once a connection's session has left the table (row A11).
	protocol    func() (handshake.Protocol, error)
	onSlot      func(ipc.Peer)
	authPause   func()
	onCreate    func(path string)
	onClose     func(reason string)
	lockWaiting func()
	onListen    func()
	lookups     func()
	onEnd       func()
	// idleChecked is told each reader idle check's outcome: whether the
	// session was closed idle (row A39).
	idleChecked func(closed bool)

	// onPointer runs as current.json's temporary file is opened (row A22);
	// onRenameRetry after each rename over it that a reader's open handle
	// refused, before the next attempt (Windows); onRenameFallback each time
	// the OS or file system refused the POSIX-semantics rename and the plain
	// rename was tried instead (Windows, row K9).
	onPointer        func(path string)
	onRenameRetry    func()
	onRenameFallback func()

	mu         sync.Mutex
	started    bool
	closed     bool
	proto      handshake.Protocol
	generation string
	creds      map[string]*credential
	ingresses  map[string]*cssa.Ingress
	// sources holds each managed server's latest ingress, open or closed,
	// while its stores are kept (row D26); states its liveness (rows D6,
	// D12, D14).
	sources   map[string]*cssa.Ingress
	states    map[string]*sourceState
	ln        *ipc.Listener
	conns     map[*conn]struct{}
	endpoint  string
	bound     string
	runFiles  []string
	connWG    sync.WaitGroup
	serveDone chan struct{}

	// smu guards streams, the dedup windows of the receiver generation (rows
	// D1 to D3, D15), and gaps, the gap labels (rows W13, W17).
	smu     sync.Mutex
	streams map[streamKey]*stream
	gaps    map[gapKey]*gapLog
	// watermark counts stored batches: cssa.changed's hint (row P5).
	watermark atomic.Uint64

	// tmu serializes the gateway's trims (row D29). It is taken after a
	// batch's stream lock and before mu, never under a store lock.
	tmu sync.Mutex
	// ringTotal is a test seam: the gateway's total, 0 for GatewayRingTotal
	// (rows D13, D27, D29).
	ringTotal int

	// 0047's plumbing (rows LP1 to LP4), guarded by mu: the host's
	// cssa.control.setLevel function, its log-session open hook, and each
	// managed server's cut-over state.
	control  ControlFunc
	openHook LogSessionHook
	cutover  map[string]*cutoverState
}

// New returns a collector for e. It starts nothing. A nil engine is an error.
func New(e *cssa.Engine, o Options) (*Collector, error) {
	if e == nil {
		return nil, errors.New("collect: nil engine")
	}
	st := e.Stores(core.Mint())
	if st == nil {
		return nil, errors.New("collect: the engine gave no stores")
	}
	clock, ok := st.Clock.(cssa.Clock)
	if !ok {
		return nil, errors.New("collect: the engine gave no clock")
	}
	log := o.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	c := &Collector{e: e, st: st, clock: clock, opts: o, log: log, protocol: wire.CSSAProtocol,
		creds: map[string]*credential{}, ingresses: map[string]*cssa.Ingress{}, conns: map[*conn]struct{}{},
		sources: map[string]*cssa.Ingress{}, states: map[string]*sourceState{}, streams: map[streamKey]*stream{},
		gaps: map[gapKey]*gapLog{}, cutover: map[string]*cutoverState{}}
	c.tap = newTap(log, c.secrets)
	return c, nil
}

// now is the engine's clock (Options.Clock): the reconnect window and the
// sessions' liveness read it.
func (c *Collector) now() time.Time { return c.st.Now() }

// Endpoint returns the socket path or pipe name Start bound, or "" before.
// The gateway passes it to each child as MCP_CSSA_ENDPOINT.
func (c *Collector) Endpoint() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.endpoint
}

// Start waits until the engine's Run holds its instance LOCK, or ctx ends,
// then builds the handshake settings, mints the reader and control
// credentials into run/reader.json and run/control.json, binds the endpoint
// and writes the discovery pointer <root>/current.json (rows A20, A22, A28,
// A31, A36). Each refusal before the bind binds nothing: an engine
// without its LOCK is ErrNoLock; an incomplete protocol names the missing
// setting; a run file that exists, or a run directory that is not private,
// fails closed. Start returns once the endpoint accepts.
func (c *Collector) Start(ctx context.Context) error {
	c.mu.Lock()
	switch {
	case c.closed:
		c.mu.Unlock()
		return ErrClosed
	case c.started:
		c.mu.Unlock()
		return errors.New("collect: already started")
	}
	c.started = true
	c.mu.Unlock()
	if err := c.waitLock(ctx); err != nil {
		c.unstart()
		return err
	}
	p, err := c.protocol()
	if err != nil {
		c.unstart()
		return err
	}
	p.Authorize = func(handshake.AuthContext) (handshake.Admission, error) {
		return handshake.Admission{}, errors.New("collect: no connection")
	}
	if err := checkProtocol(p); err != nil {
		c.unstart()
		return err
	}
	if err := c.registerEvents(); err != nil {
		c.unstart()
		return err
	}
	gen, err := randomHex(16)
	if err != nil {
		c.unstart()
		return err
	}
	c.mu.Lock()
	c.proto, c.generation = p, gen
	c.mu.Unlock()
	if err := c.writeRunFiles(); err != nil {
		c.unstart()
		return err
	}
	if c.onListen != nil {
		c.onListen()
	}
	ln, err := ipc.Listen(c.listenerConfig())
	if err != nil {
		c.removeRunFiles()
		c.unstart()
		return err
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		discard(ln.Close())
		return ErrClosed
	}
	c.ln = ln
	c.endpoint = ln.Addr()
	if bd := ln.BoundDir(); bd != "" && filepath.Clean(bd) != filepath.Clean(c.runDir()) {
		c.bound = bd
	}
	c.serveDone = make(chan struct{})
	c.mu.Unlock()
	c.e.OnShutdown("cssa collect", c.Shutdown)
	go c.serve(ln)
	// Row A22: the discovery pointer, once the LOCK is held and the endpoint
	// accepts.
	if err := c.writePointer(); err != nil {
		discard(c.Shutdown(context.Background()))
		c.removeRunFiles()
		return err
	}
	return nil
}

// unstart lets a refused Start be retried.
func (c *Collector) unstart() {
	c.mu.Lock()
	c.started = false
	c.mu.Unlock()
}

// waitLock is A36: it waits for LockReady under ctx, then refuses an engine
// whose LOCK was not taken (A31).
func (c *Collector) waitLock(ctx context.Context) error {
	select {
	case <-c.st.LockReady:
	default:
		if c.lockWaiting != nil {
			c.lockWaiting()
		}
		select {
		case <-c.st.LockReady:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err := c.st.LockErr(); err != nil {
		return fmt.Errorf("%w: %w", ErrNoLock, err)
	}
	return nil
}

// checkProtocol is A28's start check: CSSA's five hooks set and SelectEcho,
// or an error naming the missing setting.
func checkProtocol(p handshake.Protocol) error {
	missing := ""
	switch {
	case p.DecodeHello == nil:
		missing = "DecodeHello"
	case p.PreLookup == nil:
		missing = "PreLookup"
	case p.UsableHello == nil:
		missing = "UsableHello"
	case p.Extend == nil:
		missing = "Extend"
	case p.Authorize == nil:
		missing = "Authorize"
	case p.Selection != handshake.SelectEcho:
		missing = "Selection SelectEcho"
	}
	if missing != "" {
		return fmt.Errorf("collect: the CSSA protocol lacks %s (row A28)", missing)
	}
	return nil
}

// registerEvents registers the fleet event the collector emits, as
// export.New registers its own (A.8): cssa.session.superseded (row A10).
func (c *Collector) registerEvents() error {
	docs, err := wire.FleetEventSchemas()
	if err != nil {
		return err
	}
	for _, s := range docs {
		if s.ID == wire.EventSessionSuperseded {
			return c.e.Register(context.Background(), cssa.Catalog{EventSchemas: []cssa.Schema{s}})
		}
	}
	return fmt.Errorf("collect: wire has no %s document", wire.EventSessionSuperseded)
}

// runDir is the instance's run directory.
func (c *Collector) runDir() string { return filepath.Join(c.st.InstanceDir, "run") }

// listenerConfig is the collector's listener on PS (sections 6 and 9; rows
// A19, S9): CSSA's endpoint name, frame ceilings, timers and admission.
func (c *Collector) listenerConfig() ipc.Config {
	return ipc.Config{
		Dir:          c.st.InstanceDir,
		Namespace:    c.opts.Namespace,
		Instance:     filepath.Base(c.st.InstanceDir),
		Admission:    ipc.Admission{Slots: preAuthSlots, Queue: preAuthQueue, QueueWait: queueWait},
		Ceilings:     frame.Ceilings{PreAuth: preAuthFrame, Authed: frameBytes},
		FirstFrame:   firstFrame,
		Handshake:    handshakeTimer,
		EndpointName: endpointName,
	}
}

// serve accepts connections until the listener closes.
func (c *Collector) serve(ln *ipc.Listener) {
	defer close(c.serveDone)
	for {
		nc, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) || c.isClosed() {
				return
			}
			continue // a refused peer; the listener backs off on its own
		}
		cn := c.newConn(nc, ln)
		if cn == nil {
			continue
		}
		go cn.serve()
	}
}

func (c *Collector) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// Shutdown stops accepting, sends every session cssa.closing with reason
// shutdown and closes it, all at once, until ctx ends, when the rest are
// closed with no notification (row A38); closes the ingresses (their stores
// are kept, row D26), waits for the connections until ctx ends, and removes
// a temp-fallback socket directory it bound. It returns ctx's error when ctx
// ended first. The engine calls it among its flushers.
func (c *Collector) Shutdown(ctx context.Context) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	ln := c.ln
	conns := make([]*conn, 0, len(c.conns))
	for cn := range c.conns {
		conns = append(conns, cn)
	}
	ins := c.ingresses
	c.ingresses = map[string]*cssa.Ingress{}
	bound := c.bound
	done := c.serveDone
	c.mu.Unlock()
	if ln != nil {
		discard(ln.Close())
	}
	err := closeAll(ctx, conns, reasonShutdown)
	for _, in := range ins {
		discard(in.Close())
	}
	waited := make(chan struct{})
	go func() {
		c.connWG.Wait()
		if done != nil {
			<-done
		}
		close(waited)
	}()
	select {
	case <-waited:
	case <-ctx.Done():
		err = ctx.Err()
	}
	removeFallback(bound)
	return err
}

// removeFallback removes a temp-fallback socket directory: its socket, after
// an Lstat that shows one, then the directory (as HFSC's broker does).
func removeFallback(dir string) {
	if dir == "" {
		return
	}
	sock := filepath.Join(dir, endpointName+".sock")
	if fi, err := os.Lstat(sock); err == nil && fi.Mode()&fs.ModeSocket != 0 {
		discard(os.Remove(sock))
	}
	discard(os.Remove(dir))
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// discard drops an error whose failure changes nothing the caller does: a
// close or a deadline on a connection being given up.
func discard(error) {}
