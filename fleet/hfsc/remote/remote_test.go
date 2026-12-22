package remote

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/broker"
)

// switchDialer dials whichever listener it currently points at, wrapping each
// connection when wrap is set.
type switchDialer struct {
	mu   sync.Mutex
	ln   *pipeListener
	wrap func(net.Conn) net.Conn
}

func (d *switchDialer) set(ln *pipeListener, wrap func(net.Conn) net.Conn) {
	d.mu.Lock()
	d.ln, d.wrap = ln, wrap
	d.mu.Unlock()
}

func (d *switchDialer) dial(ctx context.Context) (net.Conn, error) {
	d.mu.Lock()
	ln, wrap := d.ln, d.wrap
	d.mu.Unlock()
	nc, err := ln.dial(ctx)
	if err != nil || wrap == nil {
		return nc, err
	}
	return wrap(nc), nil
}

// TestUncertainBrokerAliveAndRestarted (row T9): a connection lost after
// commit was sent is ErrUncertain. With the broker alive, Status reconnects
// (the newest session wins) and resolves the commit. With the grant gone (a
// broker.Server restarted in process), the server proof fails and Status is
// ErrUncertain; nothing is re-run.
func TestUncertainBrokerAliveAndRestarted(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	srv, ln := serve(t, store, broker.Options{})
	var d switchDialer
	d.set(ln, func(nc net.Conn) net.Conn { return &dropOnCommit{Conn: nc} })
	c, err := dial(ctx, d.dial, mint(t, srv))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c.Close()
	body := data(5000, 1)
	sp := spec("text/plain", int64(len(body)))
	up, err := c.Create(ctx, sp)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := up.Write(body); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if _, err := up.Commit(ctx); !errors.Is(err, hfsc.ErrUncertain) {
		t.Fatalf("Commit with its reply lost = %v, want ErrUncertain", err)
	}
	d.set(ln, nil)
	st, err := c.Status(ctx, sp.OperationKey)
	if err != nil {
		t.Fatalf("Status after reconnecting: %v", err)
	}
	if st.State != hfsc.StateCommitted || st.Receipt == nil || st.Receipt.Publication.Descriptor.Size != int64(len(body)) {
		t.Fatalf("Status %+v, want the committed receipt", st)
	}

	// The grant is gone: a new broker.Server over the same Store.
	_, ln2 := serve(t, store, broker.Options{})
	d.set(ln, func(nc net.Conn) net.Conn { return &dropOnCommit{Conn: nc} })
	c2, err := dial(ctx, d.dial, mint(t, srv))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c2.Close()
	sp2 := spec("text/plain", 10)
	up2, err := c2.Create(ctx, sp2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := up2.Write(data(10, 2)); err != nil {
		t.Fatal(err)
	}
	if _, err := up2.Commit(ctx); !errors.Is(err, hfsc.ErrUncertain) {
		t.Fatalf("Commit with its reply lost = %v, want ErrUncertain", err)
	}
	d.set(ln2, nil)
	if _, err := c2.Status(ctx, sp2.OperationKey); !errors.Is(err, hfsc.ErrUncertain) {
		t.Fatalf("Status against a broker that lost the grant = %v, want ErrUncertain", err)
	}
}

// TestClientFailureMapping (row T9): a server proof that does not verify ends
// the handshake before auth is sent: ErrUnavailable with no commit sent,
// ErrUncertain after one; catalog errors keep their sentinel and -32602 wraps
// hfsc.ErrInvalid.
func TestClientFailureMapping(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	srv, ln := serve(t, store, broker.Options{})
	unknown := Grant{ID: string(opKey()), Secret: mint(t, srv).Secret}
	var counted *frameCounter
	_, err := dial(ctx, func(ctx context.Context) (net.Conn, error) {
		nc, err := ln.dial(ctx)
		if err != nil {
			return nil, err
		}
		counted = &frameCounter{Conn: nc}
		return counted, nil
	}, unknown)
	if !errors.Is(err, hfsc.ErrUnavailable) {
		t.Fatalf("dial under an unknown grant = %v, want ErrUnavailable", err)
	}
	if counted.frames() != 1 {
		t.Fatalf("%d frames sent under an unverified server proof, want only hello", counted.frames())
	}

	var d switchDialer
	d.set(ln, nil)
	c, err := dial(ctx, d.dial, mint(t, srv))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	sent, notSent := opKey(), opKey()
	c.markSent(sent)
	_, other := serve(t, store, broker.Options{})
	d.set(other, nil)
	c.mu.Lock()
	_ = c.nc.Close()
	c.nc = nil
	c.mu.Unlock()
	if _, err := c.Status(ctx, notSent); !errors.Is(err, hfsc.ErrUnavailable) {
		t.Fatalf("Status, no commit sent, grant gone = %v, want ErrUnavailable", err)
	}
	if _, err := c.Status(ctx, sent); !errors.Is(err, hfsc.ErrUncertain) {
		t.Fatalf("Status, commit sent, grant gone = %v, want ErrUncertain", err)
	}

	d.set(ln, nil)
	c3, err := dial(ctx, d.dial, mint(t, srv))
	if err != nil {
		t.Fatal(err)
	}
	defer c3.Close()
	s1 := spec("text/plain", 10)
	if _, err := c3.Create(ctx, s1); err != nil {
		t.Fatal(err)
	}
	s1.Size = 11
	_, err = c3.Create(ctx, s1)
	var he *hfsc.Error
	if !errors.Is(err, hfsc.ErrConflict) || !errors.As(err, &he) || he.Code != hfsc.CodeOperationConflict {
		t.Fatalf("a changed begin = %v, want operation_conflict", err)
	}
	bad := spec("text/plain", 10)
	bad.Name = "cafe\u0301.txt"
	if _, err := c3.Create(ctx, bad); !errors.Is(err, hfsc.ErrInvalid) {
		t.Fatalf("an NFD name = %v, want ErrInvalid", err)
	}
}

// TestClassDeadlines (row T10): the class deadline (6, 10 and 30 minutes)
// bounds an upload at both ends: the broker refuses a write past it with
// expired and aborts, and the client refuses one without sending it.
func TestClassDeadlines(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	bclock, cclock := newClock(), newClock()
	srv, ln := serve(t, store, broker.Options{Clock: bclock.now})
	c, err := dial(ctx, ln.dial, mint(t, srv))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.clock = cclock.now
	for _, k := range []struct {
		mediaType string
		want      time.Duration
	}{{"image/png", 6 * time.Minute}, {"audio/mpeg", 10 * time.Minute}, {"video/mp4", 30 * time.Minute}} {
		up, err := c.Create(ctx, spec(k.mediaType, 1000))
		if err != nil {
			t.Fatalf("%s: %v", k.mediaType, err)
		}
		u := up.(*upload)
		if got := u.expires.Sub(bclock.now()).Round(time.Second); got != k.want {
			t.Errorf("%s: deadline %v, want %v", k.mediaType, got, k.want)
		}
		_ = up.Close()
	}

	brokerSide := spec("audio/mpeg", 2<<20)
	up, err := c.Create(ctx, brokerSide)
	if err != nil {
		t.Fatal(err)
	}
	bclock.advance(10*time.Minute + time.Second)
	if _, err := up.Write(data(1<<20, 3)); !errors.Is(err, hfsc.ErrExpired) {
		t.Fatalf("a part past the broker's deadline = %v, want ErrExpired", err)
	}
	if u := store.Usage(); u.Uploads != 0 {
		t.Fatalf("%d uploads left after the broker's deadline, want 0", u.Uploads)
	}

	clientSide := spec("audio/mpeg", 2<<20)
	up, err = c.Create(ctx, clientSide)
	if err != nil {
		t.Fatal(err)
	}
	cclock.set(bclock.now().Add(10*time.Minute + time.Second))
	if _, err := up.Write([]byte("x")); !errors.Is(err, hfsc.ErrExpired) {
		t.Fatalf("a write past the client's deadline = %v, want ErrExpired", err)
	}
}

// readBack opens a publication through the client and reads it whole.
func readBack(t *testing.T, c *Client, id hfsc.PublicationID) []byte {
	t.Helper()
	o, err := c.Open(context.Background(), id)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer o.Close()
	b, err := io.ReadAll(o)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	return b
}
