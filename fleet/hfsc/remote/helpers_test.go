package remote

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/broker"
)

// Compile-time checks that the Client is what section 3 says.
var (
	_ hfsc.Ingester = (*Client)(nil)
	_ hfsc.Opener   = (*Client)(nil)
)

type pipeListener struct {
	ch     chan net.Conn
	once   sync.Once
	closed chan struct{}
}

func newPipeListener() *pipeListener {
	return &pipeListener{ch: make(chan net.Conn), closed: make(chan struct{})}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

type pipeAddr struct{}

func (pipeAddr) Network() string { return "pipe" }
func (pipeAddr) String() string  { return "pipe" }

func (l *pipeListener) Addr() net.Addr { return pipeAddr{} }

func (l *pipeListener) dial(ctx context.Context) (net.Conn, error) {
	client, server := net.Pipe()
	select {
	case l.ch <- server:
		return client, nil
	case <-l.closed:
		return nil, net.ErrClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

// newClock starts at the current second, as the wire's timestamps have
// second precision.
func newClock() *clock { return &clock{t: time.Now().Truncate(time.Second)} }

func (c *clock) set(t time.Time) {
	c.mu.Lock()
	c.t = t
	c.mu.Unlock()
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func newStore(t *testing.T) *hfsc.Store {
	t.Helper()
	s, err := hfsc.New(context.Background(), hfsc.Options{Root: filepath.Join(t.TempDir(), "root"),
		Namespace: "hfsc-test", PartSize: 64 << 10, Quota: noFloor()})
	if err != nil {
		t.Fatalf("hfsc.New: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// serve runs a broker for store over an in-process listener.
func serve(t *testing.T, store *hfsc.Store, opts broker.Options) (*broker.Server, *pipeListener) {
	t.Helper()
	srv := broker.New(store, opts)
	ln := newPipeListener()
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	t.Cleanup(func() {
		_ = srv.Close()
		if err := <-done; !errors.Is(err, broker.ErrServerClosed) {
			t.Errorf("Serve: %v", err)
		}
	})
	return srv, ln
}

func mint(t *testing.T, srv *broker.Server) Grant {
	t.Helper()
	g, err := srv.Mint(broker.GrantSpec{Audience: "aud-a", Classes: []hfsc.MediaClass{hfsc.ClassText,
		hfsc.ClassImage, hfsc.ClassAudio, hfsc.ClassVideo, hfsc.ClassBinary}, CallTimeout: time.Hour})
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}
	return Grant{ID: g.ID, Secret: g.Secret, ExpiresAt: g.ExpiresAt}
}

func opKey() hfsc.OperationKey {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hfsc.OperationKey(hex.EncodeToString(b[:]))
}

func spec(mediaType string, size int64) hfsc.IngestSpec {
	return hfsc.IngestSpec{Name: "obj", MediaType: mediaType, Size: size, OperationKey: opKey()}
}

func data(n int, seed byte) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = seed + byte(i%247)
	}
	return b
}

// dropOnCommit is a connection that loses the reply to a commit: once a frame
// holding "hfsc.commit" has been written, the broker's reply is read here and
// thrown away, so the broker has finished the commit, and the connection is
// closed; the client never sees the reply.
type dropOnCommit struct {
	net.Conn
}

func (d *dropOnCommit) Write(p []byte) (int, error) {
	n, err := d.Conn.Write(p)
	if err == nil && bytes.Contains(p, []byte(`"hfsc.commit"`)) {
		var prefix [4]byte
		if _, rerr := io.ReadFull(d.Conn, prefix[:]); rerr == nil {
			_, _ = io.CopyN(io.Discard, d.Conn, int64(binary.BigEndian.Uint32(prefix[:])))
		}
		_ = d.Close()
	}
	return n, err
}

// frameCounter counts frames written: one Write of the 4-byte length and one
// of the body each.
type frameCounter struct {
	net.Conn
	mu     sync.Mutex
	writes int
}

func (f *frameCounter) Write(p []byte) (int, error) {
	f.mu.Lock()
	f.writes++
	f.mu.Unlock()
	return f.Conn.Write(p)
}

func (f *frameCounter) frames() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.writes / 2
}

// noFloor is the default quota without the free-space floor, so a test does
// not depend on the host's free disk space.
func noFloor() *hfsc.Quota {
	q := hfsc.DefaultQuota()
	q.FreeFloorBytes, q.FreeFloorPercent = 0, 0
	return &q
}
