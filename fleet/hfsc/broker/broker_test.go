package broker

import (
	"context"
	"encoding/binary"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
)

// TestFramePlanTable (row T1): section 6's table, first match wins, with a
// producer's smaller part and window granted as the minimum.
func TestFramePlanTable(t *testing.T) {
	pols := map[hfsc.MediaClass]hfsc.Policy{}
	for _, p := range hfsc.DefaultPolicies() {
		pols[p.Class] = p
	}
	cases := []struct {
		name               string
		spool              bool
		class              hfsc.MediaClass
		size, part, window int64
		want               plan
	}{
		{"spool, video of unknown size", true, hfsc.ClassVideo, 0, 0, 0, plan{profileSpl, largePart, 1}},
		{"spool, binary over 64 MiB", true, hfsc.ClassBinary, 64*mib + 1, 0, 0, plan{profileSpl, largePart, 1}},
		{"spool, small image: row 2", true, hfsc.ClassImage, 1000, 0, 0, plan{profileRPC, 1000, 1}},
		{"no spool, video of unknown size: row 3", false, hfsc.ClassVideo, 0, 0, 0, plan{profileRPC, largePart, 4}},
		{"256 KiB exactly: row 2", false, hfsc.ClassText, 256 * kib, 0, 0, plan{profileRPC, 256 * kib, 1}},
		{"small video, size known: row 2 before row 3", false, hfsc.ClassVideo, 100 * kib, 0, 0, plan{profileRPC, 100 * kib, 1}},
		{"50,000,000-byte image: row 3", false, hfsc.ClassImage, 50_000_000, 0, 0, plan{profileRPC, largePart, 4}},
		{"2 MiB image: row 4", false, hfsc.ClassImage, 2 * mib, 0, 0, plan{profileRPC, smallPart, 2}},
		{"audio: row 3", false, hfsc.ClassAudio, 2 * mib, 0, 0, plan{profileRPC, largePart, 4}},
		{"text of unknown size (100 MB cap): row 3", false, hfsc.ClassText, 0, 0, 0, plan{profileRPC, largePart, 4}},
		{"smaller part and window granted", false, hfsc.ClassBinary, 2 * mib, 64 * kib, 2, plan{profileRPC, 64 * kib, 2}},
		{"larger window not granted", false, hfsc.ClassImage, 2 * mib, 0, 4, plan{profileRPC, smallPart, 2}},
	}
	for _, c := range cases {
		if got := framePlan(c.spool, pols[c.class], c.size, c.part, c.window); got != c.want {
			t.Errorf("%s: plan %+v, want %+v", c.name, got, c.want)
		}
	}
}

func begin(t *testing.T, c *rawClient, key, mediaType string, size int64) wire.BeginResult {
	t.Helper()
	var br wire.BeginResult
	noErr(t, "begin", c.call("hfsc.begin", beginParams(key, mediaType, size, "jsonrpc"), &br))
	return br
}

func status(t *testing.T, c *rawClient, key string) wire.StatusResult {
	t.Helper()
	var sr wire.StatusResult
	noErr(t, "status", c.call("hfsc.status", map[string]string{"operationKey": key}, &sr))
	return sr
}

// TestPartReplayNoop (row T4): a replayed part with the same bytes is a no-op:
// the next offset, the staging bytes and the grant's charge do not move.
func TestPartReplayNoop(t *testing.T) {
	e := newEnv(t, nil)
	c := e.session(t, e.mint(t))
	key := randHex(16)
	br := begin(t, c, key, "application/octet-stream", 0)
	part := bytesOf(1000, 1)
	var wr wire.WriteResult
	noErr(t, "write", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, part), &wr))
	staged := e.store.Usage().Staging
	for range 3 {
		noErr(t, "replay", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, part), &wr))
		if wr.NextOffset != 1000 {
			t.Fatalf("replay moved nextOffset to %d, want 1000", wr.NextOffset)
		}
	}
	if st := status(t, c, key); st.NextOffset != 1000 {
		t.Fatalf("status nextOffset %d after replays, want 1000", st.NextOffset)
	}
	if got := e.store.Usage().Staging; got != staged {
		t.Fatalf("staging moved from %d to %d on replays", staged, got)
	}
	var cr wire.CommitResult
	noErr(t, "commit", c.call("hfsc.commit", map[string]any{"uploadId": br.UploadID, "epoch": br.Epoch,
		"size": 1000, "digest": digest(part)}, &cr))
}

// TestPartConflict (row T5): different bytes at an accepted offset are
// integrity_failure and nothing is appended.
func TestPartConflict(t *testing.T) {
	e := newEnv(t, nil)
	c := e.session(t, e.mint(t))
	key := randHex(16)
	br := begin(t, c, key, "application/octet-stream", 0)
	part := bytesOf(1000, 1)
	noErr(t, "write", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, part), nil))
	wantCode(t, "changed replay", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, bytesOf(1000, 9)), nil),
		int(hfsc.CodeIntegrityFailure))
	wantCode(t, "changed length", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, part[:500]), nil),
		int(hfsc.CodeIntegrityFailure))
	if st := status(t, c, key); st.NextOffset != 1000 {
		t.Fatalf("nextOffset %d after a conflict, want 1000", st.NextOffset)
	}
	var cr wire.CommitResult
	noErr(t, "commit", c.call("hfsc.commit", map[string]any{"uploadId": br.UploadID, "epoch": br.Epoch,
		"size": 1000, "digest": digest(part)}, &cr))
}

// TestOffsetAndEpochFencing (row T6): a gap or a misaligned offset is
// offset_conflict and a stale epoch is stale_epoch; neither mutates.
func TestOffsetAndEpochFencing(t *testing.T) {
	e := newEnv(t, nil)
	c := e.session(t, e.mint(t))
	key := randHex(16)
	br := begin(t, c, key, "application/octet-stream", 0)
	part := bytesOf(1000, 1)
	noErr(t, "write", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, part), nil))
	wantCode(t, "gap", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 2000, part), nil),
		int(hfsc.CodeOffsetConflict))
	wantCode(t, "misaligned", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 10, part), nil),
		int(hfsc.CodeOffsetConflict))
	wantCode(t, "stale epoch", c.call("hfsc.write", writeParams(br.UploadID, randHex(16), 1000, part), nil),
		int(hfsc.CodeStaleEpoch))
	wantCode(t, "stale epoch commit", c.call("hfsc.commit", map[string]any{"uploadId": br.UploadID,
		"epoch": randHex(16), "size": 1000, "digest": digest(part)}, nil), int(hfsc.CodeStaleEpoch))
	if st := status(t, c, key); st.NextOffset != 1000 || st.State != hfsc.StateReceiving {
		t.Fatalf("status %+v after refusals, want receiving at 1000", st)
	}
}

// TestCommitRetrySameReceipt (row T7): a commit retried after a lost response
// returns the same receipt; another declaration is operation_conflict.
func TestCommitRetrySameReceipt(t *testing.T) {
	e := newEnv(t, nil)
	c := e.session(t, e.mint(t))
	key := randHex(16)
	br := begin(t, c, key, "application/octet-stream", 0)
	part := bytesOf(700, 4)
	noErr(t, "write", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, part), nil))
	commit := map[string]any{"uploadId": br.UploadID, "epoch": br.Epoch, "size": 700, "digest": digest(part)}
	var first, again wire.CommitResult
	noErr(t, "commit", c.call("hfsc.commit", commit, &first))
	noErr(t, "commit retry", c.call("hfsc.commit", commit, &again))
	if first.Receipt.Publication != again.Receipt.Publication || first.Receipt.UploadID != again.Receipt.UploadID {
		t.Fatalf("retry receipt %+v differs from %+v", again.Receipt, first.Receipt)
	}
	other := map[string]any{"uploadId": br.UploadID, "epoch": br.Epoch, "size": 699, "digest": digest(part[:699])}
	wantCode(t, "another declaration", c.call("hfsc.commit", other, nil), int(hfsc.CodeOperationConflict))
}

// TestNewestSessionWins (row T9): a second session of one grant closes the
// first; the old epoch is stale on the new session until status issues a new
// one, and the upload continues from the authoritative offset.
func TestNewestSessionWins(t *testing.T) {
	e := newEnv(t, nil)
	g := e.mint(t)
	old := e.session(t, g)
	key := randHex(16)
	br := begin(t, old, key, "application/octet-stream", 0)
	part := bytesOf(500, 2)
	noErr(t, "write", old.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, part), nil))
	fresh := e.session(t, g)
	if !old.closed() {
		t.Fatal("the older session was not closed when a newer one authenticated")
	}
	wantCode(t, "old epoch on the new session", fresh.call("hfsc.write",
		writeParams(br.UploadID, br.Epoch, 500, part), nil), int(hfsc.CodeStaleEpoch))
	st := status(t, fresh, key)
	if st.Epoch == br.Epoch || st.NextOffset != 500 {
		t.Fatalf("status on the new session %+v: want a new epoch at offset 500", st)
	}
	noErr(t, "write under the new epoch", fresh.call("hfsc.write", writeParams(br.UploadID, st.Epoch, 500, part), nil))
	var cr wire.CommitResult
	noErr(t, "commit", fresh.call("hfsc.commit", map[string]any{"uploadId": br.UploadID, "epoch": st.Epoch,
		"size": 1000, "digest": digest(append(append([]byte{}, part...), part...))}, &cr))
}

// TestConcurrentBegin (row T16): identical begins racing on one grant make one
// allocation and one reservation.
func TestConcurrentBegin(t *testing.T) {
	e := newEnv(t, nil)
	g := e.mint(t)
	e.srv.mu.Lock()
	gr := e.srv.grants[g.ID]
	e.srv.mu.Unlock()
	c := &conn{s: e.srv, grant: gr}
	size := int64(4096)
	p := wire.BeginParams{OperationKey: randHex(16), Name: "obj.bin", MediaType: "application/octet-stream",
		Size: &size, Profile: "jsonrpc"}
	const n = 8
	ids := make([]string, n)
	errs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			q := p
			m, err := e.srv.begin(c, &q)
			errs[i] = err
			if err == nil {
				ids[i] = m.(*wire.BeginResult).UploadID
			}
		}()
	}
	close(start)
	wg.Wait()
	for i := range n {
		if errs[i] != nil {
			t.Fatalf("begin %d: %v", i, errs[i])
		}
		if ids[i] != ids[0] {
			t.Fatalf("begin %d allocated %s, begin 0 %s", i, ids[i], ids[0])
		}
	}
	if u := e.store.Usage(); u.Uploads != 1 || u.Staging != size {
		t.Fatalf("usage %d uploads, %d staged; want 1 and %d", u.Uploads, u.Staging, size)
	}
}

// TestBatchRejected (row W5): a batch is answered -32600 with a null id, and
// none of its elements is dispatched.
func TestBatchRejected(t *testing.T) {
	e := newEnv(t, nil)
	c := e.session(t, e.mint(t))
	key := randHex(16)
	elem := c.request("hfsc.begin", beginParams(key, "text/plain", 10, "jsonrpc"))
	batch := append(append([]byte{'['}, elem...), ']')
	if err := c.send(batch); err != nil {
		t.Fatal(err)
	}
	b, err := c.recv()
	if err != nil {
		t.Fatalf("no reply to a batch: %v", err)
	}
	r := parseReply(t, b)
	if r.Error == nil || r.Error.Code != wire.CodeInvalidRequest || string(r.ID) != "null" {
		t.Fatalf("batch reply %s, want -32600 with a null id", b)
	}
	wantCode(t, "status of the batched begin", c.call("hfsc.status", map[string]string{"operationKey": key}, nil),
		int(hfsc.CodeUnavailable))
}

// TestNotificationClosesConnection (row W6): a request without an id closes
// the connection.
func TestNotificationClosesConnection(t *testing.T) {
	e := newEnv(t, nil)
	c := e.session(t, e.mint(t))
	note := []byte(`{"jsonrpc":"2.0","method":"hfsc.status","params":{"operationKey":"` + randHex(16) + `"}}`)
	if err := c.send(note); err != nil {
		t.Fatal(err)
	}
	if !c.closed() {
		t.Fatal("a notification did not close the connection")
	}
}

// TestGrantCeiling (row A4): a grant's byte ceiling refuses too_large at
// begin, or at the first excess byte when the size is unknown.
func TestGrantCeiling(t *testing.T) {
	e := newEnv(t, nil)
	g, err := e.srv.Mint(GrantSpec{Audience: "aud-a", Classes: []hfsc.MediaClass{hfsc.ClassBinary},
		CallTimeout: time.Hour, MaxBytes: 1000})
	if err != nil {
		t.Fatal(err)
	}
	c := e.session(t, g)
	wantCode(t, "declared over the ceiling", c.call("hfsc.begin",
		beginParams(randHex(16), "application/octet-stream", 1001, "jsonrpc"), nil), int(hfsc.CodeTooLarge))
	br := begin(t, c, randHex(16), "application/octet-stream", 0)
	noErr(t, "write within", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, bytesOf(1000, 1)), nil))
	wantCode(t, "the first excess byte", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 1000, []byte{1}), nil),
		int(hfsc.CodeTooLarge))

	// Row G26: a spool upload of unknown size is charged at commit, before
	// Spool.Commit, so its bytes count against the same ceiling.
	gs, err := e.srv.Mint(GrantSpec{Audience: "aud-a", Classes: []hfsc.MediaClass{hfsc.ClassBinary},
		CallTimeout: time.Hour, MaxBytes: 1000})
	if err != nil {
		t.Fatal(err)
	}
	s := e.session(t, gs)
	spoolCommit := func(what string, inFile []byte, size int) *wire.Error {
		t.Helper()
		var b wire.BeginResult
		noErr(t, what+": begin", s.call("hfsc.begin", beginParams(randHex(16), "application/octet-stream", 0, "spool"), &b))
		if b.SpoolPath == "" {
			t.Fatalf("%s: no spool path for a binary upload of unknown size", what)
		}
		produceSpool(t, b.SpoolPath, inFile)
		return s.call("hfsc.commit", map[string]any{"uploadId": b.UploadID, "epoch": b.Epoch, "size": size,
			"digest": digest(inFile)}, nil)
	}
	over := bytesOf(5000, 3)
	wantCode(t, "spool: 5,000 bytes under a 1,000-byte grant", spoolCommit("over", over, len(over)), int(hfsc.CodeTooLarge))
	if u := e.store.Usage(); u.Objects != 0 || u.Publications != 0 || u.Uploads != 0 || u.Staging != 0 {
		t.Fatalf("after the spool commit over the ceiling, usage = %+v, want nothing held", u)
	}
	if we := spoolCommit("under-declared", over, 500); we == nil {
		t.Fatal("spool: a commit declaring 500 bytes with 5,000 in the file was accepted")
	}
	if u := e.store.Usage(); u.Objects != 0 || u.Publications != 0 {
		t.Fatalf("after the under-declared spool commit, usage = %+v, want nothing committed", u)
	}
	fit := bytesOf(1000, 4)
	noErr(t, "spool: 1,000 bytes at the ceiling", spoolCommit("fit", fit, len(fit)))
	wantCode(t, "spool: one byte past a full ceiling", spoolCommit("full", []byte{9}, 1), int(hfsc.CodeTooLarge))
}

// produceSpool writes data to a spool path as a producer does: opened
// write-only without create, written, closed.
func produceSpool(t *testing.T, path string, data []byte) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("producer open: %v", err)
	}
	if _, err := f.Write(data); err != nil {
		t.Fatalf("producer write: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("producer close: %v", err)
	}
}

// TestSessionGrantScope (rows A12, G2): begin, status, stat and read act only
// under the session's grant; attach and route are -32601 and change nothing.
func TestSessionGrantScope(t *testing.T) {
	e := newEnv(t, nil)
	ga, gb := e.mint(t), e.mint(t)
	a, b := e.session(t, ga), e.session(t, gb)
	keyA := randHex(16)
	rec := a.upload(t, keyA, []byte("grant A's object"))
	pending := randHex(16)
	brA := begin(t, a, pending, "application/octet-stream", 0)
	wantCode(t, "status of A's key from B", b.call("hfsc.status", map[string]string{"operationKey": keyA}, nil),
		int(hfsc.CodeUnavailable))
	wantCode(t, "stat of A's publication from B", b.call("hfsc.stat", map[string]string{"publication": rec.Publication}, nil),
		int(hfsc.CodeUnavailable))
	wantCode(t, "read of A's publication from B", b.call("hfsc.read", map[string]any{"publication": rec.Publication,
		"offset": 0, "length": 4}, nil), int(hfsc.CodeUnavailable))
	wantCode(t, "write to A's upload from B", b.call("hfsc.write", writeParams(brA.UploadID, brA.Epoch, 0, []byte{1}), nil),
		int(hfsc.CodeUnavailable))
	var sr wire.StatResult
	noErr(t, "stat of A's own", a.call("hfsc.stat", map[string]string{"publication": rec.Publication}, &sr))
	var rr wire.ReadResult
	noErr(t, "read of A's own", a.call("hfsc.read", map[string]any{"publication": rec.Publication, "offset": 0,
		"length": 1 << 20}, &rr))
	if string(rr.Payload()) != "grant A's object" || !rr.EOF {
		t.Fatalf("read %q eof %v", rr.Payload(), rr.EOF)
	}
	noErr(t, "release", a.call("hfsc.release", map[string]string{"publication": rec.Publication}, &wire.ReleaseResult{}))
	for _, m := range []string{"hfsc.attach", "hfsc.route"} {
		wantCode(t, m, a.call(m, map[string]string{"publication": rec.Publication}, nil), wire.CodeMethodNotFound)
	}
	if st := status(t, a, pending); st.State != hfsc.StateReceiving || st.Epoch != brA.Epoch {
		t.Fatalf("after attach and route, A's upload is %+v, want unchanged", st)
	}
}

// TestGrantRevokedAtCallEnd (row A13, the broker half): revocation closes the
// grant's session, aborts its uncommitted uploads, keeps its committed
// publication, and hello then behaves as for an unknown grant.
func TestGrantRevokedAtCallEnd(t *testing.T) {
	e := newEnv(t, nil)
	g := e.mint(t)
	c := e.session(t, g)
	rec := c.upload(t, randHex(16), []byte("committed before the call ended"))
	begin(t, c, randHex(16), "application/octet-stream", 0)
	if u := e.store.Usage(); u.Uploads != 1 {
		t.Fatalf("%d uploads before revocation, want 1", u.Uploads)
	}
	e.srv.RevokeGrant(g.ID)
	if !c.closed() {
		t.Fatal("revocation left the session open")
	}
	if u := e.store.Usage(); u.Uploads != 0 {
		t.Fatalf("%d uploads after revocation, want 0", u.Uploads)
	}
	if _, err := e.store.Stat(context.Background(), hfsc.PublicationID(rec.Publication)); err != nil {
		t.Fatalf("committed publication lost at revocation: %v", err)
	}
	late := e.dialRaw(t)
	h := helloOffer(g.ID)
	reply := late.hello(h)
	if reply == nil {
		t.Fatal("hello for a revoked grant closed early")
	}
	r := parseReply(t, reply)
	var hr wire.HelloResult
	if err := wire.Decode(r.Result, &hr); err != nil {
		t.Fatalf("hello for a revoked grant: %v", err)
	}
	if err := late.send(late.request("hfsc.auth", map[string]string{"clientProof": randHex(32)})); err == nil && !late.closed() {
		t.Fatal("auth under a revoked grant was answered")
	}
}

// TestGrantExpiryBound (row A14): expiresAt is mint time plus the shorter of
// the call's timeout and the tool's longest class deadline.
func TestGrantExpiryBound(t *testing.T) {
	e := newEnv(t, nil)
	cases := []struct {
		timeout time.Duration
		classes []hfsc.MediaClass
		want    time.Duration
	}{
		{time.Hour, []hfsc.MediaClass{hfsc.ClassImage}, 6 * time.Minute},
		{time.Hour, []hfsc.MediaClass{hfsc.ClassImage, hfsc.ClassVideo}, 30 * time.Minute},
		{time.Minute, []hfsc.MediaClass{hfsc.ClassVideo}, time.Minute},
		{time.Hour, []hfsc.MediaClass{hfsc.ClassAudio}, 10 * time.Minute},
	}
	for _, c := range cases {
		minted := e.clock.now()
		g, err := e.srv.Mint(GrantSpec{Audience: "aud", Classes: c.classes, CallTimeout: c.timeout})
		if err != nil {
			t.Fatal(err)
		}
		if got := g.ExpiresAt.Sub(minted); got != c.want {
			t.Errorf("timeout %v, classes %v: expiry after %v, want %v", c.timeout, c.classes, got, c.want)
		}
	}
	if _, err := e.srv.Mint(GrantSpec{Audience: "aud", Classes: []hfsc.MediaClass{hfsc.ClassImage}}); err == nil {
		t.Error("a grant with no call timeout was minted")
	}
}

// TestAttachCountAfterVerifiedProof (row A16): ten wrong proofs leave the
// grant usable; only a verified proof moves the session count.
func TestAttachCountAfterVerifiedProof(t *testing.T) {
	e := newEnv(t, nil)
	g := e.mint(t)
	for i := range 10 {
		c := e.dialRaw(t)
		if c.hello(helloOffer(g.ID)) == nil {
			t.Fatalf("hello %d closed", i)
		}
		if err := c.send(c.request("hfsc.auth", map[string]string{"clientProof": randHex(32)})); err == nil && !c.closed() {
			t.Fatalf("wrong proof %d was answered", i)
		}
	}
	e.srv.mu.Lock()
	n := e.srv.grants[g.ID].sessions
	e.srv.mu.Unlock()
	if n != 0 {
		t.Fatalf("session count %d after ten wrong proofs, want 0", n)
	}
	e.session(t, g)
	e.srv.mu.Lock()
	n = e.srv.grants[g.ID].sessions
	e.srv.mu.Unlock()
	if n != 1 {
		t.Fatalf("session count %d after a verified proof, want 1", n)
	}
}

// TestInvalidArgumentIsInvalidParams (row G15, the broker half): a begin the
// engine refuses with ErrInvalid (an NFD name) is -32602, reason
// invalid_value.
func TestInvalidArgumentIsInvalidParams(t *testing.T) {
	e := newEnv(t, nil)
	c := e.session(t, e.mint(t))
	p := beginParams(randHex(16), "text/plain", 10, "jsonrpc")
	p["name"] = "cafe\u0301.txt"
	got := c.call("hfsc.begin", p, nil)
	wantCode(t, "NFD name", got, wire.CodeInvalidParams)
	if got.Data == nil || got.Data.Reason != wire.ReasonInvalidValue {
		t.Fatalf("data %+v, want reason %s", got.Data, wire.ReasonInvalidValue)
	}
}

// TestAbortedAllocationFreesKey (row G20): an allocation aborted before its
// commit frees its key, so begin with the same key and another profile is a
// new allocation; a committed allocation keeps it.
func TestAbortedAllocationFreesKey(t *testing.T) {
	e := newEnv(t, nil)
	c := e.session(t, e.mint(t))
	key := randHex(16)
	data := bytesOf(5000, 3)
	var spool wire.BeginResult
	noErr(t, "begin spool", c.call("hfsc.begin", beginParams(key, "video/mp4", int64(len(data)), "spool"), &spool))
	if spool.SpoolPath == "" {
		t.Fatal("a video begin under spool got no spoolPath")
	}
	var ar wire.AbortResult
	noErr(t, "abort", c.call("hfsc.abort", map[string]string{"uploadId": spool.UploadID, "epoch": spool.Epoch,
		"reason": "cancelled"}, &ar))
	if ar.State != hfsc.StateAborted {
		t.Fatalf("abort state %s", ar.State)
	}
	var rpc wire.BeginResult
	noErr(t, "begin again, jsonrpc", c.call("hfsc.begin", beginParams(key, "video/mp4", int64(len(data)), "jsonrpc"), &rpc))
	if rpc.UploadID == spool.UploadID || rpc.SpoolPath != "" {
		t.Fatalf("second begin %+v: want a new jsonrpc allocation", rpc)
	}
	off := int64(0)
	for off < int64(len(data)) {
		end := min(off+rpc.PartBytes, int64(len(data)))
		noErr(t, "write", c.call("hfsc.write", writeParams(rpc.UploadID, rpc.Epoch, off, data[off:end]), nil))
		off = end
	}
	var cr wire.CommitResult
	noErr(t, "commit", c.call("hfsc.commit", map[string]any{"uploadId": rpc.UploadID, "epoch": rpc.Epoch,
		"size": len(data), "digest": digest(data)}, &cr))
	noErr(t, "abort after commit", c.call("hfsc.abort", map[string]string{"uploadId": rpc.UploadID,
		"epoch": rpc.Epoch, "reason": "cancelled"}, &ar))
	if ar.State != hfsc.StateCommitted || ar.Receipt == nil || ar.Receipt.Publication != cr.Receipt.Publication {
		t.Fatalf("abort after commit %+v, want the receipt", ar)
	}
	changed := beginParams(key, "video/mp4", int64(len(data))+1, "jsonrpc")
	wantCode(t, "begin with a changed member after commit", c.call("hfsc.begin", changed, nil),
		int(hfsc.CodeOperationConflict))
}

// TestFrameMemoryReservation (row G21): unset, frames are read; set, a frame
// longer than the reservation closes the connection before its body is read,
// and a frame that fits waits while another holds the reservation.
func TestFrameMemoryReservation(t *testing.T) {
	t.Run("unset", func(t *testing.T) {
		e := newEnv(t, nil)
		c := e.session(t, e.mint(t))
		br := begin(t, c, randHex(16), "application/octet-stream", 0)
		noErr(t, "1 MiB part", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, bytesOf(1<<20, 1)), nil))
	})
	t.Run("over the reservation", func(t *testing.T) {
		const limit = 64 << 10
		e := newEnv(t, func(o *Options) { o.FrameMemory = limit })
		c := e.session(t, e.mint(t))
		var prefix [4]byte
		binary.BigEndian.PutUint32(prefix[:], limit+1)
		if _, err := c.nc.Write(prefix[:]); err != nil {
			t.Fatal(err)
		}
		_ = c.nc.SetWriteDeadline(time.Now().Add(10 * time.Second))
		n, err := c.nc.Write(make([]byte, limit+1))
		if err == nil || n != 0 {
			t.Fatalf("the broker read %d body bytes of a frame over the reservation (err %v)", n, err)
		}
	})
	t.Run("waits for a release", func(t *testing.T) {
		const limit = 64 << 10
		waiting := make(chan struct{}, 1)
		e := newEnv(t, func(o *Options) { o.FrameMemory = limit })
		e.srv.memWaiting = func() { waiting <- struct{}{} }
		holder := e.session(t, e.mint(t))
		waiter := e.session(t, e.mint(t))
		held := make([]byte, 40<<10) // the holder's frame: its body arrives in two writes
		var prefix [4]byte
		binary.BigEndian.PutUint32(prefix[:], uint32(len(held)))
		if _, err := holder.nc.Write(prefix[:]); err != nil {
			t.Fatal(err)
		}
		if _, err := holder.nc.Write(held[:10]); err != nil {
			t.Fatal(err)
		}
		req := waiter.request("hfsc.status", map[string]string{"operationKey": randHex(16)})
		padded := make([]byte, 30<<10)
		copy(padded, req)
		for i := len(req); i < len(padded); i++ {
			padded[i] = ' '
		}
		sent := make(chan error, 1)
		go func() { sent <- waiter.send(padded) }()
		select {
		case <-waiting:
		case <-time.After(10 * time.Second):
			t.Fatal("the second frame did not wait for frame memory")
		}
		if _, err := holder.nc.Write(held[10:]); err != nil {
			t.Fatal(err)
		}
		if err := <-sent; err != nil {
			t.Fatalf("the waiting frame was not read after the release: %v", err)
		}
		b, err := waiter.recv()
		if err != nil {
			t.Fatalf("no reply to the frame that waited: %v", err)
		}
		wantCode(t, "the waited request", parseReply(t, b).Error, int(hfsc.CodeUnavailable))
	})
}
