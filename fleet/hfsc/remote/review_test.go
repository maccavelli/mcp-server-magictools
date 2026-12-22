package remote

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/broker"
)

// breakAtEOF is a source that fails where its reader would end.
type breakAtEOF struct{ r io.Reader }

var errSourceBroke = errors.New("source broke")

func (b *breakAtEOF) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	if errors.Is(err, io.EOF) {
		return n, errSourceBroke
	}
	return n, err
}

// TestFailedIngestAbortsAtBroker (row G27): an upload that fails on the
// producer's side is aborted at the broker, so the broker's allocation, its
// staging reservation and its upload slot are released.
func TestFailedIngestAbortsAtBroker(t *testing.T) {
	store := newStore(t)
	srv, ln := serve(t, store, broker.Options{})
	c, err := dial(context.Background(), ln.dial, mint(t, srv))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for _, mt := range []string{"application/octet-stream", "text/plain"} {
		_, err := c.Ingest(context.Background(), &breakAtEOF{r: bytes.NewReader(data(300<<10, 1))}, spec(mt, 0))
		if !errors.Is(err, errSourceBroke) {
			t.Fatalf("%s: Ingest from a failing source = %v, want the source's error", mt, err)
		}
		if u := store.Usage(); u.Staging != 0 || u.Uploads != 0 {
			t.Errorf("%s: after the failed Ingest the broker still holds staging %d, uploads %d", mt, u.Staging, u.Uploads)
		}
	}
}

// TestStatusReconnectsAfterBrokerClose (row G31): when the broker has closed
// the session underneath the client (here, a newer session of the same grant
// wins), Status reconnects once and resolves the operation.
func TestStatusReconnectsAfterBrokerClose(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	srv, ln := serve(t, store, broker.Options{})
	g := mint(t, srv)
	first, err := dial(ctx, ln.dial, g)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	sp := spec("text/plain", 0)
	up, err := first.Create(ctx, sp)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	// Closed before the temp directory is removed: on Windows the producer's
	// own spool handle would otherwise keep the spool file (row G29).
	defer func() { _ = up.Close() }()
	if _, err := up.Write(data(100, 3)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	before, err := first.Status(ctx, sp.OperationKey)
	if err != nil {
		t.Fatalf("Status on the live session: %v", err)
	}
	second, err := dial(ctx, ln.dial, g) // the newest session wins: the broker closes the first's
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	st, err := first.Status(ctx, sp.OperationKey)
	if err != nil {
		t.Fatalf("Status after the broker closed the session = %v, want it resolved after one reconnect", err)
	}
	if st.State != hfsc.StateReceiving || st.Epoch == "" || st.Epoch == before.Epoch {
		t.Fatalf("Status = %+v, want receiving under a new epoch (was %q)", st, before.Epoch)
	}
}

// TestConcurrentStatusReconnectsOnce (row G33): when another caller restores
// the lost session between a Status's lost request and its reconnect, that
// Status uses the restored session and dials nothing.
func TestConcurrentStatusReconnectsOnce(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	srv, ln := serve(t, store, broker.Options{})
	g := mint(t, srv)
	var dials atomic.Int64
	counted := func(ctx context.Context) (net.Conn, error) {
		dials.Add(1)
		return ln.dial(ctx)
	}
	first, err := dial(ctx, counted, g)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	sp := spec("text/plain", 0)
	up, err := first.Create(ctx, sp)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer func() { _ = up.Close() }() // the producer's spool handle, before the temp directory goes (row G29)
	if _, err := up.Write(data(100, 3)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	second, err := dial(ctx, ln.dial, g) // the newest session wins: the broker closes the first's
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	before := dials.Load()
	var once sync.Once
	var other *hfsc.Status
	var otherErr error
	first.reconnecting = func() {
		once.Do(func() {
			done := make(chan struct{})
			go func() {
				defer close(done)
				other, otherErr = first.Status(ctx, sp.OperationKey)
			}()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				otherErr = errors.New("the concurrent Status did not return")
			}
		})
	}
	st, err := first.Status(ctx, sp.OperationKey)
	if otherErr != nil || other == nil || other.State != hfsc.StateReceiving {
		t.Fatalf("the concurrent Status = %+v, %v; want receiving", other, otherErr)
	}
	if err != nil || st.State != hfsc.StateReceiving {
		t.Fatalf("Status = %+v, %v; want receiving", st, err)
	}
	if n := dials.Load() - before; n != 1 {
		t.Fatalf("the client dialled %d times after the broker closed its session, want 1", n)
	}
}
