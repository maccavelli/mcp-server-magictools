package remote

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/broker"
)

// frameStream follows the 4-byte length prefixes of one direction of a
// connection and reports how many frames each chunk starts and ends.
type frameStream struct {
	hdr  []byte
	left int
}

func (f *frameStream) feed(p []byte) (starts, ends int) {
	for len(p) > 0 {
		if f.left == 0 {
			if len(f.hdr) == 0 {
				starts++
			}
			n := min(4-len(f.hdr), len(p))
			f.hdr = append(f.hdr, p[:n]...)
			p = p[n:]
			if len(f.hdr) == 4 {
				f.left = int(binary.BigEndian.Uint32(f.hdr))
				f.hdr = f.hdr[:0]
			}
			continue
		}
		n := min(f.left, len(p))
		f.left -= n
		p = p[n:]
		if f.left == 0 {
			ends++
		}
	}
	return starts, ends
}

// inflight watches a client's connection: a request frame begun while an
// earlier request's reply has not been read whole is a pipelined request. Its
// first read after arm blocks until open is closed.
type inflight struct {
	net.Conn
	mu        sync.Mutex
	out, in   frameStream
	sent      int
	replied   int
	pipelined int
	armed     bool
	entered   chan struct{}
	open      chan struct{}
}

func (w *inflight) Write(p []byte) (int, error) {
	w.mu.Lock()
	starts, _ := w.out.feed(p)
	for range starts {
		if w.sent > w.replied {
			w.pipelined++
		}
		w.sent++
	}
	w.mu.Unlock()
	return w.Conn.Write(p)
}

func (w *inflight) Read(p []byte) (int, error) {
	w.mu.Lock()
	gate := w.armed
	w.armed = false
	w.mu.Unlock()
	if gate {
		close(w.entered)
		<-w.open
	}
	n, err := w.Conn.Read(p)
	w.mu.Lock()
	_, ends := w.in.feed(p[:n])
	w.replied += ends
	w.mu.Unlock()
	return n, err
}

func (w *inflight) arm() {
	w.mu.Lock()
	w.armed = true
	w.mu.Unlock()
}

func (w *inflight) counts() (sent, replied, pipelined int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.sent, w.replied, w.pipelined
}

// TestOneRequestAtATime (row G25): a Client sends one request at a time on its
// session: while one request's reply is outstanding, calls from other
// goroutines wait and send nothing, and every call is answered in turn.
func TestOneRequestAtATime(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	srv, ln := serve(t, store, broker.Options{})
	w := &inflight{entered: make(chan struct{}), open: make(chan struct{})}
	c, err := dial(ctx, func(ctx context.Context) (net.Conn, error) {
		nc, err := ln.dial(ctx)
		if err != nil {
			return nil, err
		}
		w.Conn = nc
		return w, nil
	}, mint(t, srv))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c.Close()
	before, _, _ := w.counts()
	w.arm()
	const others = 8
	errs := make(chan error, others+1)
	go func() {
		_, err := c.Status(ctx, opKey())
		errs <- err
	}()
	select {
	case <-w.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("the first request's reply was never read")
	}
	var started sync.WaitGroup
	for range others {
		started.Add(1)
		go func() {
			started.Done()
			_, err := c.Status(ctx, opKey())
			errs <- err
		}()
	}
	started.Wait()
	if c.mu.TryLock() {
		c.mu.Unlock()
		t.Fatal("the session is free while a request's reply is outstanding")
	}
	close(w.open)
	for range others + 1 {
		if err := <-errs; !errors.Is(err, hfsc.ErrUnavailable) {
			t.Fatalf("Status of an unknown key = %v, want the broker's unavailable", err)
		}
	}
	sent, replied, pipelined := w.counts()
	if pipelined != 0 {
		t.Fatalf("%d requests sent while an earlier reply was outstanding", pipelined)
	}
	if sent-before != others+1 || replied-before != others+1 {
		t.Fatalf("%d requests and %d replies after the handshake, want %d each", sent-before, replied-before, others+1)
	}
}

// TestIngestFromSourceKeyOwnTransfer (row G25): over a broker, IngestFrom with
// a SourceKey makes its own transfer: two concurrent calls with one SourceKey,
// one Client each, both open their source and both commit under their own
// upload ID. Single-flight is the engine's, not the client's.
func TestIngestFromSourceKeyOwnTransfer(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	srv, ln := serve(t, store, broker.Options{})
	body := data(4000, 6)
	var opened sync.WaitGroup
	opened.Add(2)
	both := make(chan struct{})
	go func() {
		opened.Wait()
		close(both)
	}()
	open := func(context.Context) (io.ReadCloser, error) {
		opened.Done()
		select {
		case <-both:
		case <-time.After(10 * time.Second):
			return nil, errors.New("the other call never opened its source")
		}
		return io.NopCloser(bytes.NewReader(body)), nil
	}
	type result struct {
		r   *hfsc.Receipt
		err error
	}
	results := make(chan result, 2)
	for range 2 {
		c, err := dial(ctx, ln.dial, mint(t, srv))
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.Close()
		go func() {
			sp := spec("text/plain", int64(len(body)))
			sp.SourceKey = "shared-source"
			r, err := c.IngestFrom(ctx, open, sp)
			results <- result{r, err}
		}()
	}
	a, b := <-results, <-results
	if a.err != nil || b.err != nil {
		t.Fatalf("IngestFrom with a SourceKey: %v, %v", a.err, b.err)
	}
	if a.r.UploadID == b.r.UploadID {
		t.Fatalf("both calls report upload %s, want one transfer each", a.r.UploadID)
	}
	if a.r.Publication.Descriptor.Digest != b.r.Publication.Descriptor.Digest ||
		a.r.Publication.Descriptor.Size != int64(len(body)) {
		t.Fatalf("receipts %+v and %+v, want the same %d bytes", a.r.Publication.Descriptor, b.r.Publication.Descriptor, len(body))
	}
}
