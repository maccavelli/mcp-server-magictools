package broker

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// ErrServerClosed is returned by Serve and ListenAndServe after Shutdown or
// Close.
var ErrServerClosed = errors.New("broker: server closed")

// Options configures a Server.
type Options struct {
	// Namespace is the host's namespace (MADR section 4), used in the Windows
	// pipe name; ListenAndServe needs it there.
	Namespace string
	// FrameMemory bounds the post-authentication frame bodies held at once
	// across every connection, in bytes. It has no default: 0 takes no
	// reservation, so the aggregate is unbounded until it is set (row G21).
	FrameMemory int64
	// Link, when set, gives a receipt the broker-issued URI and ReadMax
	// before it is sent (MADR section 10).
	Link func(r *hfsc.Receipt)
	// OnListen, when set, is called by ListenAndServe with the bound endpoint
	// before the first connection is accepted.
	OnListen func(endpoint string)
	Logger   *slog.Logger
	// Clock of nil means time.Now. Grant expiry and upload deadlines use it.
	Clock func() time.Time
}

// Server serves one Store. Create one with New.
type Server struct {
	store    *hfsc.Store
	opts     Options
	now      func() time.Time
	log      *slog.Logger
	proto    handshake.Protocol
	policies map[hfsc.MediaClass]hfsc.Policy
	byType   map[string]hfsc.MediaClass
	mem      *framePool

	// memWaiting is a test seam, called when a frame waits for frame memory.
	memWaiting func()
	// noProgress bounds one post-authentication frame body's read (section
	// 7, row G28); New sets it to the 30-second constant. A test seam.
	noProgress time.Duration
	// spoolCommitting is a test seam, called with the commit's context just
	// before Spool.Commit (row G30).
	spoolCommitting func(ctx context.Context)
	// statusSeam, when set, answers the broker's resolution of an uncertain
	// spool commit in place of Store.Status (rows G32, G43). A test seam, nil
	// in production.
	statusSeam func(ctx context.Context, op hfsc.OperationKey) (*hfsc.Status, error)

	mu        sync.Mutex
	closed    bool
	grants    map[string]*grant
	listeners map[net.Listener]struct{}
	conns     map[*conn]struct{}
	endpoint  string
	boundDir  string
	connWG    sync.WaitGroup
	done      chan struct{}
}

// New returns a Server for store. It starts nothing. The class policies,
// for the frame plan, the media types, grant classes and class deadlines,
// are the Store's own merged set (row G23).
func New(store *hfsc.Store, opts Options) *Server {
	s := &Server{store: store, opts: opts, now: opts.Clock, log: opts.Logger, proto: handshake.HFSCProtocol(),
		policies: map[hfsc.MediaClass]hfsc.Policy{}, byType: map[string]hfsc.MediaClass{},
		mem: newFramePool(opts.FrameMemory), grants: map[string]*grant{}, listeners: map[net.Listener]struct{}{},
		conns: map[*conn]struct{}{}, done: make(chan struct{}), noProgress: noProgress}
	if s.now == nil {
		s.now = time.Now
	}
	if s.log == nil {
		s.log = slog.New(slog.DiscardHandler)
	}
	for _, p := range store.Policies() {
		s.policies[p.Class] = p
		for _, t := range p.AllowTypes {
			s.byType[t] = p.Class
		}
	}
	return s
}

// Endpoint returns the address ListenAndServe bound, or "" before it has.
// The host passes it to the children it spawns as MCP_HFSC_ENDPOINT.
func (s *Server) Endpoint() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.endpoint
}

// releaser is a listener that frees a connection's pre-auth slot once it has
// authenticated (fleet/internal/ipc's Listener).
type releaser interface{ Release(net.Conn) }

// Serve accepts connections on ln until Shutdown or Close, and serves each.
// It returns ErrServerClosed after them.
func (s *Server) Serve(ln net.Listener) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrServerClosed
	}
	s.listeners[ln] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.listeners, ln)
		s.mu.Unlock()
	}()
	var rel releaser
	if r, ok := ln.(releaser); ok {
		rel = r
	}
	_, isIPC := ln.(*ipcListener)
	for {
		nc, err := ln.Accept()
		if err != nil {
			if s.isClosed() {
				return ErrServerClosed
			}
			if isIPC && !errors.Is(err, net.ErrClosed) {
				continue // a refused peer; the listener backs off on its own
			}
			return err
		}
		c := s.newConn(nc, rel)
		if c == nil {
			continue
		}
		go c.serve()
	}
}

func (s *Server) isClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

// ipcListener adapts fleet/internal/ipc's Listener to net.Listener.
type ipcListener struct{ l *ipc.Listener }

type endpointAddr string

func (a endpointAddr) Network() string { return "hfsc" }
func (a endpointAddr) String() string  { return string(a) }

func (i *ipcListener) Accept() (net.Conn, error) { return i.l.Accept() }
func (i *ipcListener) Close() error              { return i.l.Close() }
func (i *ipcListener) Addr() net.Addr            { return endpointAddr(i.l.Addr()) }
func (i *ipcListener) Release(c net.Conn)        { i.l.Release(c) }

// ListenAndServe binds HFSC's local endpoint in the Store's RunDir (row G18):
// a Unix socket, or its temp fallback recorded in run/endpoint, on Linux and
// macOS, and a named pipe on Windows. It serves until ctx ends, Shutdown or
// Close, and returns ErrServerClosed then.
func (s *Server) ListenAndServe(ctx context.Context) error {
	if s.isClosed() {
		return ErrServerClosed
	}
	inst := filepath.Dir(s.store.RunDir())
	l, err := ipc.Listen(ipc.HFSC(inst, s.opts.Namespace, filepath.Base(inst)))
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.endpoint = l.Addr()
	if bd := l.BoundDir(); bd != "" && filepath.Clean(bd) != filepath.Clean(s.store.RunDir()) {
		s.boundDir = bd
	}
	s.mu.Unlock()
	if s.opts.OnListen != nil {
		s.opts.OnListen(l.Addr())
	}
	stop := context.AfterFunc(ctx, func() { discard(s.Close()) })
	defer stop()
	return s.Serve(&ipcListener{l: l})
}

// Shutdown stops accepting, closes every connection, aborts every
// uncommitted upload, waits for the connections' goroutines until ctx is
// done, and removes the temp-fallback socket directory it bound (row S14).
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	close(s.done)
	lns := make([]net.Listener, 0, len(s.listeners))
	for ln := range s.listeners {
		lns = append(lns, ln)
	}
	conns := make([]*conn, 0, len(s.conns))
	for c := range s.conns {
		conns = append(conns, c)
	}
	grants := make([]*grant, 0, len(s.grants))
	for _, g := range s.grants {
		grants = append(grants, g)
	}
	bound := s.boundDir
	s.mu.Unlock()
	for _, ln := range lns {
		if err := ln.Close(); err != nil {
			s.log.Debug("hfsc broker: listener close", "err", err)
		}
	}
	for _, c := range conns {
		c.close()
	}
	for _, g := range grants {
		g.abortAll()
	}
	waited := make(chan struct{})
	go func() {
		s.connWG.Wait()
		close(waited)
	}()
	var err error
	select {
	case <-waited:
	case <-ctx.Done():
		err = ctx.Err()
	}
	removeFallback(bound)
	return err
}

// removeFallback removes a temp-fallback socket directory: its socket, after
// an Lstat that shows one, then the directory (row S14).
func removeFallback(dir string) {
	if dir == "" {
		return
	}
	sock := filepath.Join(dir, "broker.sock")
	if fi, err := os.Lstat(sock); err == nil && fi.Mode()&fs.ModeSocket != 0 {
		discard(os.Remove(sock))
	}
	discard(os.Remove(dir))
}

// Close is Shutdown with an already-expired context. It is safe to call more
// than once.
func (s *Server) Close() error {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.Shutdown(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
