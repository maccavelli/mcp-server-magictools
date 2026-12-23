package broker

import (
	"context"
	"encoding/binary"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
)

// TestStalledBodyClosed (row G28): a session that sends a frame's length and
// stalls mid-body is closed at the no-progress bound, releasing its frame
// memory, so another session's request waiting for that memory is answered;
// an idle session, waiting for its next frame's first byte, is not closed.
func TestStalledBodyClosed(t *testing.T) {
	const bound = 200 * time.Millisecond
	e := newEnv(t, func(o *Options) { o.FrameMemory = 1 << 20 })
	e.srv.noProgress = bound
	stalled := e.session(t, e.mint(t))
	other := e.session(t, e.mint(t))
	var prefix [4]byte
	binary.BigEndian.PutUint32(prefix[:], 1<<20)
	// net.Pipe writes return once the broker has read them, so after the body
	// byte the broker holds the whole reservation for the stalled frame.
	if _, err := stalled.nc.Write(prefix[:]); err != nil {
		t.Fatal(err)
	}
	if _, err := stalled.nc.Write([]byte("{")); err != nil {
		t.Fatal(err)
	}
	wantCode(t, "a request behind the stalled frame", other.call("hfsc.status",
		map[string]string{"operationKey": randHex(16)}, nil), int(hfsc.CodeUnavailable))
	if !stalled.closed() {
		t.Fatal("the session stalled mid-body was not closed")
	}
	time.Sleep(3 * bound) // idle between frames: no frame has started
	wantCode(t, "a request after an idle wait", other.call("hfsc.status",
		map[string]string{"operationKey": randHex(16)}, nil), int(hfsc.CodeUnavailable))
}

// TestRevokeDuringSpoolCommit (row G30): RevokeGrant while a spool commit is
// in progress cancels the commit's context, returns, and nothing is
// committed.
func TestRevokeDuringSpoolCommit(t *testing.T) {
	e := newEnv(t, nil)
	g := e.mint(t)
	revoked := make(chan struct{})
	e.srv.spoolCommitting = func(ctx context.Context) {
		go func() {
			e.srv.RevokeGrant(g.ID)
			close(revoked)
		}()
		select {
		case <-ctx.Done():
		case <-time.After(10 * time.Second):
			t.Error("the spool commit's context was not cancelled by RevokeGrant")
		}
	}
	c := e.session(t, g)
	var br wire.BeginResult
	noErr(t, "begin", c.call("hfsc.begin", beginParams(randHex(16), "application/octet-stream", 0, "spool"), &br))
	if br.SpoolPath == "" {
		t.Fatal("no spool path for a binary upload of unknown size")
	}
	data := bytesOf(512<<10, 5)
	produceSpool(t, br.SpoolPath, data)
	if we := c.call("hfsc.commit", map[string]any{"uploadId": br.UploadID, "epoch": br.Epoch, "size": len(data),
		"digest": digest(data)}, nil); we == nil {
		t.Fatal("a spool commit whose grant was revoked during it succeeded")
	}
	select {
	case <-revoked:
	case <-time.After(10 * time.Second):
		t.Fatal("RevokeGrant did not return while a spool commit was in progress")
	}
	if u := e.store.Usage(); u.Objects != 0 || u.Publications != 0 || u.Uploads != 0 || u.Staging != 0 {
		t.Fatalf("after RevokeGrant during a spool commit, usage = %+v, want nothing committed or held", u)
	}
}

// pausingValidator accepts every declared type. On its first call, which the
// engine makes inside its commit after the spool copy, it signals reached and
// waits for proceed.
type pausingValidator struct {
	once    sync.Once
	reached chan struct{}
	proceed chan struct{}
}

func (v *pausingValidator) Validate(_ context.Context, _ hfsc.Policy, declared string, _ io.ReaderAt, _ int64) (hfsc.Probe, error) {
	v.once.Do(func() {
		close(v.reached)
		<-v.proceed
	})
	return hfsc.Probe{MediaType: declared}, nil
}

// grantUsed is the bytes charged under a grant.
func (e *env) grantUsed(t *testing.T, id string) int64 {
	t.Helper()
	e.srv.mu.Lock()
	g := e.srv.grants[id]
	e.srv.mu.Unlock()
	if g == nil {
		t.Fatal("the grant is not in the table")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.used
}

// TestUncertainSpoolCommitKeepsCharge (rows G32, T17): a spool commit whose
// session ends after the copy is committed by the engine, which answers
// ErrUncertain; the broker resolves it from the engine and keeps the charge,
// the operation key and the publication, so the grant's ceiling holds.
func TestUncertainSpoolCommitKeepsCharge(t *testing.T) {
	v := &pausingValidator{reached: make(chan struct{}), proceed: make(chan struct{})}
	e := newEnvWith(t, func(o *hfsc.Options) { o.Validator = v }, nil)
	var release sync.Once
	proceed := func() { release.Do(func() { close(v.proceed) }) }
	t.Cleanup(proceed) // before the server's Close, so a failed test does not leave the commit waiting
	g, err := e.srv.Mint(GrantSpec{Audience: "aud-a", Classes: []hfsc.MediaClass{hfsc.ClassBinary},
		CallTimeout: time.Hour, MaxBytes: 1000})
	if err != nil {
		t.Fatal(err)
	}
	first := e.session(t, g)
	key := randHex(16)
	var b wire.BeginResult
	noErr(t, "begin", first.call("hfsc.begin", beginParams(key, "application/octet-stream", 0, "spool"), &b))
	if b.SpoolPath == "" {
		t.Fatal("no spool path for a binary upload of unknown size")
	}
	data := bytesOf(1000, 4)
	produceSpool(t, b.SpoolPath, data)
	commitParams := map[string]any{"uploadId": b.UploadID, "epoch": b.Epoch, "size": len(data), "digest": digest(data)}
	committed := make(chan *wire.Error, 1)
	go func() {
		var cr wire.CommitResult
		committed <- first.call("hfsc.commit", commitParams, &cr)
	}()
	select {
	case <-v.reached:
	case <-time.After(10 * time.Second):
		t.Fatal("the engine's commit did not reach its validator")
	}
	// The newest session wins: authenticating it closes the first session,
	// which ends the first commit's context after its copy.
	second := e.session(t, g)
	proceed()
	select {
	case we := <-committed:
		if we == nil {
			t.Fatal("the first session's commit returned a receipt after its session was closed")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the first session's commit did not return")
	}
	// The client saw its connection close at once; status takes the grant's
	// lock, so it is answered after the broker's commit has returned.
	var st wire.StatusResult
	statusErr := second.call("hfsc.status", map[string]string{"operationKey": key}, &st)
	if u := e.store.Usage(); u.Objects != 1 || u.Publications != 1 {
		t.Fatalf("after the uncertain commit, usage = %+v, want the object committed", u)
	}
	if used := e.grantUsed(t, g.ID); used != 1000 {
		t.Errorf("after the uncertain commit the grant is charged %d bytes, want 1000", used)
	}
	noErr(t, "status of the first key", statusErr)
	if st.State != hfsc.StateCommitted || st.Receipt == nil || st.Receipt.Publication == "" ||
		st.Receipt.UploadID != b.UploadID {
		t.Fatalf("status of the first key = %+v, want committed with the receipt under upload ID %q", st, b.UploadID)
	}
	var retry wire.CommitResult
	noErr(t, "commit retry under the new epoch", second.call("hfsc.commit", map[string]any{"uploadId": b.UploadID,
		"epoch": st.Epoch, "size": len(data), "digest": digest(data)}, &retry))
	if retry.Receipt.Publication != st.Receipt.Publication {
		t.Fatalf("commit retry receipt %q, want the resolved receipt %q", retry.Receipt.Publication, st.Receipt.Publication)
	}
	var sr wire.StatResult
	noErr(t, "stat of the resolved publication", second.call("hfsc.stat",
		map[string]string{"publication": st.Receipt.Publication}, &sr))
	var b2 wire.BeginResult
	noErr(t, "begin 2", second.call("hfsc.begin", beginParams(randHex(16), "application/octet-stream", 0, "spool"), &b2))
	data2 := bytesOf(1000, 5)
	produceSpool(t, b2.SpoolPath, data2)
	wantCode(t, "a second 1,000-byte spool commit under the 1,000-byte grant", second.call("hfsc.commit",
		map[string]any{"uploadId": b2.UploadID, "epoch": b2.Epoch, "size": len(data2), "digest": digest(data2)}, nil),
		int(hfsc.CodeTooLarge))
	if u := e.store.Usage(); u.Objects != 1 {
		t.Fatalf("after the refused second commit, usage = %+v, want one object", u)
	}
}
