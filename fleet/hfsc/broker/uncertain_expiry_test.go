package broker

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
)

// uncertainEnv is an uncertain spool commit whose first resolution said "not
// committed" (the fallback of row G32, which the engine cannot reach today,
// so the status seam forces it), left allocated under a 1,000-byte grant.
type uncertainEnv struct {
	e      *env
	g      Grant
	second *rawClient
	key    string
	b      wire.BeginResult
	data   []byte

	mu    sync.Mutex
	calls int
	later func(ctx context.Context, op hfsc.OperationKey) (*hfsc.Status, error)
}

func newUncertainEnv(t *testing.T) *uncertainEnv {
	t.Helper()
	v := &pausingValidator{reached: make(chan struct{}), proceed: make(chan struct{})}
	e := newEnvWith(t, func(o *hfsc.Options) { o.Validator = v }, nil)
	var release sync.Once
	proceed := func() { release.Do(func() { close(v.proceed) }) }
	t.Cleanup(proceed)
	u := &uncertainEnv{e: e}
	// The first resolution, inside the commit, says not committed; every later
	// one is the test's.
	e.srv.statusSeam = func(ctx context.Context, op hfsc.OperationKey) (*hfsc.Status, error) {
		u.mu.Lock()
		u.calls++
		first, later := u.calls == 1, u.later
		u.mu.Unlock()
		if first || later == nil {
			return &hfsc.Status{State: hfsc.StateReceiving}, nil
		}
		return later(ctx, op)
	}
	g, err := e.srv.Mint(GrantSpec{Audience: "aud-a", Classes: []hfsc.MediaClass{hfsc.ClassText, hfsc.ClassVideo, hfsc.ClassBinary},
		CallTimeout: 10000 * time.Hour, MaxBytes: 1000})
	if err != nil {
		t.Fatal(err)
	}
	u.g = g
	first := e.session(t, g)
	u.key = randHex(16)
	noErr(t, "begin", first.call("hfsc.begin", beginParams(u.key, "application/octet-stream", 0, "spool"), &u.b))
	u.data = bytesOf(1000, 6)
	produceSpool(t, u.b.SpoolPath, u.data)
	committed := make(chan *wire.Error, 1)
	go func() {
		var cr wire.CommitResult
		committed <- first.call("hfsc.commit", map[string]any{"uploadId": u.b.UploadID, "epoch": u.b.Epoch,
			"size": len(u.data), "digest": digest(u.data)}, &cr)
	}()
	select {
	case <-v.reached:
	case <-time.After(10 * time.Second):
		t.Fatal("the engine's commit did not reach its validator")
	}
	u.second = e.session(t, g)
	proceed()
	select {
	case we := <-committed:
		if we == nil {
			t.Fatal("the first session's commit returned a receipt after its session was closed")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the first session's commit did not return")
	}
	return u
}

// beforeExpiry checks the fallback as G32 states it: the allocation is kept,
// receiving, with its charge, and the seam was asked once.
func (u *uncertainEnv) beforeExpiry(t *testing.T) string {
	t.Helper()
	var st wire.StatusResult
	noErr(t, "status before the deadline", u.second.call("hfsc.status", map[string]string{"operationKey": u.key}, &st))
	if st.State != hfsc.StateReceiving {
		t.Fatalf("status before the deadline = %+v, want the allocation kept receiving", st)
	}
	if used := u.e.grantUsed(t, u.g.ID); used != 1000 {
		t.Fatalf("before the deadline the grant is charged %d bytes, want 1000", used)
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.calls != 1 {
		t.Fatalf("the engine was asked %d times before the deadline, want 1", u.calls)
	}
	return st.Epoch
}

func (u *uncertainEnv) setLater(f func(ctx context.Context, op hfsc.OperationKey) (*hfsc.Status, error)) {
	u.mu.Lock()
	u.later = f
	u.mu.Unlock()
}

// pastDeadline moves the clock just past the binary allocation's class
// deadline, while the grant, which lives as long as its longest class, is
// still valid.
func (u *uncertainEnv) pastDeadline(t *testing.T) {
	t.Helper()
	at, err := time.Parse(time.RFC3339, u.b.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	u.e.clock.mu.Lock()
	u.e.clock.t = at.Add(2 * time.Second)
	u.e.clock.mu.Unlock()
}

func (u *uncertainEnv) asked() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.calls
}

// TestUncertainExpiryRechecksEngine (row G43): an allocation left by an
// uncertain spool commit is asked of the engine once more when its class
// deadline passes. Committed, it is recorded with its receipt and keeps its
// charge; not committed, it is dropped and refunded; when the engine cannot
// say, it is kept, charge and key held, and asked again at the next call.
func TestUncertainExpiryRechecksEngine(t *testing.T) {
	t.Run("committed at expiry", func(t *testing.T) {
		u := newUncertainEnv(t)
		u.beforeExpiry(t)
		u.setLater(func(ctx context.Context, op hfsc.OperationKey) (*hfsc.Status, error) {
			return u.e.store.Status(ctx, op)
		})
		u.pastDeadline(t)
		var st wire.StatusResult
		noErr(t, "status past the deadline", u.second.call("hfsc.status", map[string]string{"operationKey": u.key}, &st))
		if st.State != hfsc.StateCommitted || st.Receipt == nil || st.Receipt.Publication == "" ||
			st.Receipt.UploadID != u.b.UploadID {
			t.Fatalf("status past the deadline = %+v, want committed with the receipt under upload ID %q", st, u.b.UploadID)
		}
		if used := u.e.grantUsed(t, u.g.ID); used != 1000 {
			t.Errorf("after the re-check the grant is charged %d bytes, want 1000 kept", used)
		}
		if n := u.asked(); n != 2 {
			t.Errorf("the engine was asked %d times, want 2 (the commit's, and one at expiry)", n)
		}
		var sr wire.StatResult
		noErr(t, "stat of the recorded publication", u.second.call("hfsc.stat",
			map[string]string{"publication": st.Receipt.Publication}, &sr))
		var retry wire.CommitResult
		noErr(t, "commit retry", u.second.call("hfsc.commit", map[string]any{"uploadId": u.b.UploadID, "epoch": st.Epoch,
			"size": len(u.data), "digest": digest(u.data)}, &retry))
		if retry.Receipt.Publication != st.Receipt.Publication {
			t.Errorf("commit retry receipt %q, want %q", retry.Receipt.Publication, st.Receipt.Publication)
		}
	})

	t.Run("committed at expiry, found by a commit retry", func(t *testing.T) {
		u := newUncertainEnv(t)
		epoch := u.beforeExpiry(t)
		u.setLater(func(ctx context.Context, op hfsc.OperationKey) (*hfsc.Status, error) {
			return u.e.store.Status(ctx, op)
		})
		u.pastDeadline(t)
		var cr wire.CommitResult
		noErr(t, "commit retry past the deadline", u.second.call("hfsc.commit", map[string]any{"uploadId": u.b.UploadID,
			"epoch": epoch, "size": len(u.data), "digest": digest(u.data)}, &cr))
		if cr.Receipt.Publication == "" || cr.Receipt.UploadID != u.b.UploadID {
			t.Fatalf("commit retry receipt = %+v, want the recorded receipt", cr.Receipt)
		}
		if used := u.e.grantUsed(t, u.g.ID); used != 1000 {
			t.Errorf("after the re-check the grant is charged %d bytes, want 1000 kept", used)
		}
	})

	t.Run("not committed at expiry", func(t *testing.T) {
		u := newUncertainEnv(t)
		u.beforeExpiry(t)
		u.setLater(func(context.Context, hfsc.OperationKey) (*hfsc.Status, error) {
			return &hfsc.Status{State: hfsc.StateAborted}, nil
		})
		u.pastDeadline(t)
		wantCode(t, "status past the deadline, engine says not committed", u.second.call("hfsc.status",
			map[string]string{"operationKey": u.key}, nil), int(hfsc.CodeExpired))
		if used := u.e.grantUsed(t, u.g.ID); used != 0 {
			t.Errorf("after the drop the grant is charged %d bytes, want 0 refunded", used)
		}
		wantCode(t, "status after the drop", u.second.call("hfsc.status",
			map[string]string{"operationKey": u.key}, nil), int(hfsc.CodeUnavailable))
	})

	t.Run("status fails at expiry", func(t *testing.T) {
		u := newUncertainEnv(t)
		u.beforeExpiry(t)
		errStatus := errors.New("status lookup failed")
		u.setLater(func(context.Context, hfsc.OperationKey) (*hfsc.Status, error) { return nil, errStatus })
		u.pastDeadline(t)
		wantCode(t, "status past the deadline, engine cannot say", u.second.call("hfsc.status",
			map[string]string{"operationKey": u.key}, nil), int(hfsc.CodeStateConflict))
		if used := u.e.grantUsed(t, u.g.ID); used != 1000 {
			t.Errorf("after the failed re-check the grant is charged %d bytes, want 1000 kept", used)
		}
		// Kept, so the next call asks again, and now the engine says committed.
		u.setLater(func(ctx context.Context, op hfsc.OperationKey) (*hfsc.Status, error) {
			return u.e.store.Status(ctx, op)
		})
		var st wire.StatusResult
		noErr(t, "status after the engine can say", u.second.call("hfsc.status", map[string]string{"operationKey": u.key}, &st))
		if st.State != hfsc.StateCommitted || st.Receipt == nil {
			t.Fatalf("status after the engine can say = %+v, want committed with a receipt", st)
		}
		if used := u.e.grantUsed(t, u.g.ID); used != 1000 {
			t.Errorf("the grant is charged %d bytes, want 1000 kept", used)
		}
	})
}

// commitDeclared reads the declaration an allocation retained (row T7).
func (u *uncertainEnv) commitDeclared(t *testing.T) wire.CommitParams {
	t.Helper()
	u.e.srv.mu.Lock()
	g := u.e.srv.grants[u.g.ID]
	u.e.srv.mu.Unlock()
	g.mu.Lock()
	defer g.mu.Unlock()
	a := g.allocs[u.key]
	if a == nil {
		t.Fatal("the allocation is not held")
	}
	return a.commit
}

// TestUncertainExpiryCommittedRetryHoldsT7 (rows G43, T7): a commit retry
// that meets the deadline and finds the allocation committed by the expiry
// re-check is compared with the retained declaration like any retry of a
// committed one: another declaration, of whatever size, is operation_conflict
// and leaves the charge, the key and the receipt as they were.
func TestUncertainExpiryCommittedRetryHoldsT7(t *testing.T) {
	cases := []struct {
		name string
		size int
		dig  func(*uncertainEnv) string
	}{
		{"same size, another digest", 1000, func(*uncertainEnv) string { return digest(bytesOf(1000, 7)) }},
		{"oversized", 1001, func(u *uncertainEnv) string { return digest(u.data) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := newUncertainEnv(t)
			epoch := u.beforeExpiry(t)
			u.setLater(func(ctx context.Context, op hfsc.OperationKey) (*hfsc.Status, error) {
				return u.e.store.Status(ctx, op)
			})
			u.pastDeadline(t)
			wantCode(t, "mismatched commit retry past the deadline", u.second.call("hfsc.commit", map[string]any{
				"uploadId": u.b.UploadID, "epoch": epoch, "size": tc.size, "digest": tc.dig(u)}, nil),
				int(hfsc.CodeOperationConflict))
			if used := u.e.grantUsed(t, u.g.ID); used != 1000 {
				t.Errorf("after the refused retry the grant is charged %d bytes, want 1000 kept", used)
			}
			if d := u.commitDeclared(t); d.Size != int64(len(u.data)) || d.Digest != digest(u.data) {
				t.Errorf("retained declaration = size %d digest %s, want the original", d.Size, d.Digest)
			}
			var st wire.StatusResult
			noErr(t, "status after the refused retry", u.second.call("hfsc.status", map[string]string{"operationKey": u.key}, &st))
			if st.State != hfsc.StateCommitted || st.Receipt == nil {
				t.Fatalf("status after the refused retry = %+v, want committed with its receipt", st)
			}
			var cr wire.CommitResult
			noErr(t, "matching retry", u.second.call("hfsc.commit", map[string]any{"uploadId": u.b.UploadID, "epoch": epoch,
				"size": len(u.data), "digest": digest(u.data)}, &cr))
			if cr.Receipt.Publication != st.Receipt.Publication {
				t.Errorf("matching retry receipt %q, want %q", cr.Receipt.Publication, st.Receipt.Publication)
			}
		})
	}
}

// TestPlainExpiryNeverAsksEngine (row G43): an allocation that did not come
// from an uncertain commit is refunded at its deadline without a call to the
// engine's status.
func TestPlainExpiryNeverAsksEngine(t *testing.T) {
	e := newEnvWith(t, nil, nil)
	var mu sync.Mutex
	calls := 0
	e.srv.statusSeam = func(context.Context, hfsc.OperationKey) (*hfsc.Status, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		return &hfsc.Status{State: hfsc.StateCommitted}, nil
	}
	g, err := e.srv.Mint(GrantSpec{Audience: "aud-a", Classes: []hfsc.MediaClass{hfsc.ClassText, hfsc.ClassVideo, hfsc.ClassBinary},
		CallTimeout: 10000 * time.Hour, MaxBytes: 1000})
	if err != nil {
		t.Fatal(err)
	}
	c := e.session(t, g)
	key := randHex(16)
	var b wire.BeginResult
	noErr(t, "begin", c.call("hfsc.begin", beginParams(key, "application/octet-stream", 0, "spool"), &b))
	at, err := time.Parse(time.RFC3339, b.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	e.clock.mu.Lock()
	e.clock.t = at.Add(2 * time.Second)
	e.clock.mu.Unlock()
	wantCode(t, "status past the deadline", c.call("hfsc.status", map[string]string{"operationKey": key}, nil),
		int(hfsc.CodeExpired))
	mu.Lock()
	defer mu.Unlock()
	if calls != 0 {
		t.Errorf("the engine's status was asked %d times for a plain expiry, want 0", calls)
	}
}
