package broker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// TestGrantClassAndObjectLimits (row G22): a begin whose class is not among
// the grant's classes is media_type; one past the grant's MaxObjects is
// quota_exceeded, committed uploads counting.
func TestGrantClassAndObjectLimits(t *testing.T) {
	e := newEnv(t, nil)
	g, err := e.srv.Mint(GrantSpec{Audience: "aud-a", Classes: []hfsc.MediaClass{hfsc.ClassText},
		CallTimeout: time.Hour, MaxObjects: 2})
	if err != nil {
		t.Fatal(err)
	}
	c := e.session(t, g)
	wantCode(t, "an image under a text grant", c.call("hfsc.begin",
		beginParams(randHex(16), "image/png", 10, "jsonrpc"), nil), int(hfsc.CodeMediaType))
	if u := e.store.Usage(); u.Uploads != 0 {
		t.Fatalf("%d uploads after a media_type refusal, want 0", u.Uploads)
	}
	c.upload(t, randHex(16), []byte("first object"))
	begin(t, c, randHex(16), "text/plain", 10)
	wantCode(t, "one past MaxObjects", c.call("hfsc.begin",
		beginParams(randHex(16), "text/plain", 10, "jsonrpc"), nil), int(hfsc.CodeQuotaExceeded))
	if u := e.store.Usage(); u.Uploads != 1 {
		t.Fatalf("%d uploads after a quota_exceeded refusal, want the 1 pending", u.Uploads)
	}
}

// TestAbortReturnsCharge (row G22): an aborted allocation gives its charge
// back to the grant's byte ceiling, whether the charge was declared at begin
// or counted at write.
func TestAbortReturnsCharge(t *testing.T) {
	e := newEnv(t, nil)
	g, err := e.srv.Mint(GrantSpec{Audience: "aud-a", Classes: []hfsc.MediaClass{hfsc.ClassBinary},
		CallTimeout: time.Hour, MaxBytes: 1000})
	if err != nil {
		t.Fatal(err)
	}
	c := e.session(t, g)
	const bin = "application/octet-stream"
	declared := begin(t, c, randHex(16), bin, 600)
	wantCode(t, "a second 600 bytes against 1000", c.call("hfsc.begin",
		beginParams(randHex(16), bin, 600, "jsonrpc"), nil), int(hfsc.CodeTooLarge))
	noErr(t, "abort the declared", c.call("hfsc.abort", map[string]string{"uploadId": declared.UploadID,
		"epoch": declared.Epoch, "reason": "cancelled"}, &wire.AbortResult{}))
	counted := begin(t, c, randHex(16), bin, 0)
	noErr(t, "write 600 counted bytes", c.call("hfsc.write",
		writeParams(counted.UploadID, counted.Epoch, 0, bytesOf(600, 1)), nil))
	wantCode(t, "600 declared over 600 counted", c.call("hfsc.begin",
		beginParams(randHex(16), bin, 600, "jsonrpc"), nil), int(hfsc.CodeTooLarge))
	noErr(t, "abort the counted", c.call("hfsc.abort", map[string]string{"uploadId": counted.UploadID,
		"epoch": counted.Epoch, "reason": "cancelled"}, &wire.AbortResult{}))
	begin(t, c, randHex(16), bin, 1000)
}

// TestDefaultPolicies (row G23, as amended by record pass 15): the broker
// takes its class policies from the Store. A Store with no overrides gives
// each default class's deadline to Mint and begin; a Store given one image
// override gives the image class the override and keeps every other class,
// text included, at its default.
func TestDefaultPolicies(t *testing.T) {
	checkClass := func(t *testing.T, e *env, p hfsc.Policy, what string) {
		t.Helper()
		g, err := e.srv.Mint(GrantSpec{Audience: "aud", Classes: []hfsc.MediaClass{p.Class}, CallTimeout: 24 * time.Hour})
		if err != nil {
			t.Fatalf("%s: Mint %s: %v", what, p.Class, err)
		}
		if got := g.ExpiresAt.Sub(e.clock.now()); got != p.Deadline {
			t.Errorf("%s: %s grant expires after %v, want %v", what, p.Class, got, p.Deadline)
		}
		c := e.session(t, g)
		for _, mt := range p.AllowTypes {
			var br wire.BeginResult
			if werr := c.call("hfsc.begin", beginParams(randHex(16), mt, 10, "jsonrpc"), &br); werr != nil {
				t.Errorf("%s: begin %s: %v", what, mt, werr)
				continue
			}
			if br.ExpiresAt != stamp(e.clock.now().Add(p.Deadline)) {
				t.Errorf("%s: %s begin expires %s, want after %v", what, mt, br.ExpiresAt, p.Deadline)
			}
			noErr(t, "abort", c.call("hfsc.abort", map[string]string{"uploadId": br.UploadID, "epoch": br.Epoch,
				"reason": "cancelled"}, &wire.AbortResult{}))
		}
	}
	plain := newEnv(t, nil)
	for _, p := range hfsc.DefaultPolicies() {
		checkClass(t, plain, p, "no overrides")
	}

	var img hfsc.Policy
	for _, p := range hfsc.DefaultPolicies() {
		if p.Class == hfsc.ClassImage {
			img = p
		}
	}
	img.Deadline = 3 * time.Minute
	overridden := newEnvWith(t, func(o *hfsc.Options) { o.Policies = []hfsc.Policy{img} }, nil)
	for _, p := range hfsc.DefaultPolicies() {
		want := p
		if p.Class == hfsc.ClassImage {
			want = img
		}
		checkClass(t, overridden, want, "one image override")
	}
}

// TestLinkSetsReceipt (row G23): Options.Link gives the receipt its URI and
// ReadMax before it is sent, on commit, on a commit retry and on status.
func TestLinkSetsReceipt(t *testing.T) {
	e := newEnv(t, func(o *Options) {
		o.Link = func(r *hfsc.Receipt) {
			r.URI = "hfsc://test/" + string(r.Publication.ID)
			r.ReadMax = 12345
		}
	})
	c := e.session(t, e.mint(t))
	key := randHex(16)
	data := []byte("linked object")
	br := begin(t, c, key, "text/plain", int64(len(data)))
	noErr(t, "write", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, data), nil))
	commit := map[string]any{"uploadId": br.UploadID, "epoch": br.Epoch, "size": len(data), "digest": digest(data)}
	var first, again wire.CommitResult
	noErr(t, "commit", c.call("hfsc.commit", commit, &first))
	noErr(t, "commit retry", c.call("hfsc.commit", commit, &again))
	st := status(t, c, key)
	if st.Receipt == nil {
		t.Fatal("status of a committed upload has no receipt")
	}
	want := "hfsc://test/" + first.Receipt.Publication
	for name, r := range map[string]wire.WireReceipt{"commit": first.Receipt, "retry": again.Receipt, "status": *st.Receipt} {
		if r.URI != want || r.ReadMax != 12345 {
			t.Errorf("%s receipt URI %q ReadMax %d, want %q and 12345", name, r.URI, r.ReadMax, want)
		}
	}
}

// TestEndpointReportsBinding (row G23): Endpoint is "" before ListenAndServe
// binds, then the address OnListen was given, and a client dialling that
// address authenticates.
func TestEndpointReportsBinding(t *testing.T) {
	if runtime.GOOS != "windows" {
		tmp, err := os.MkdirTemp("/tmp", "g23")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(tmp) })
		t.Setenv("TMPDIR", tmp)
	}
	store, err := hfsc.New(context.Background(), hfsc.Options{Root: filepath.Join(t.TempDir(), "root"),
		Namespace: "hfsc-test", Quota: noFloor()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	bound := make(chan string, 1)
	srv := New(store, Options{Namespace: "hfsc-test", OnListen: func(ep string) { bound <- ep }})
	if got := srv.Endpoint(); got != "" {
		t.Fatalf("Endpoint before ListenAndServe = %q, want empty", got)
	}
	served := make(chan error, 1)
	go func() { served <- srv.ListenAndServe(context.Background()) }()
	t.Cleanup(func() {
		_ = srv.Close()
		if err := <-served; !errors.Is(err, ErrServerClosed) {
			t.Errorf("ListenAndServe: %v", err)
		}
	})
	var ep string
	select {
	case ep = <-bound:
	case err := <-served:
		t.Fatalf("ListenAndServe: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("ListenAndServe did not bind")
	}
	if ep == "" || srv.Endpoint() != ep {
		t.Fatalf("Endpoint = %q, OnListen got %q", srv.Endpoint(), ep)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	nc, err := ipc.Dial(ctx, srv.Endpoint())
	if err != nil {
		t.Fatalf("dial Endpoint() %q: %v", srv.Endpoint(), err)
	}
	t.Cleanup(func() { _ = nc.Close() })
	codec, err := frame.New(frame.HFSCCeilings())
	if err != nil {
		t.Fatal(err)
	}
	g, err := srv.Mint(GrantSpec{Audience: "aud", Classes: []hfsc.MediaClass{hfsc.ClassText}, CallTimeout: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	c := &rawClient{t: t, nc: nc, codec: codec}
	h := helloOffer(g.ID)
	reply := c.hello(h)
	if reply == nil || !c.auth(g, h, reply) {
		t.Fatal("a client at Endpoint() did not authenticate")
	}
}

// TestReceiptCarriesBrokerUploadID (row G24): a receipt's uploadId is the one
// begin returned, on commit, on status and on abort after commit, for both
// profiles.
func TestReceiptCarriesBrokerUploadID(t *testing.T) {
	e := newEnv(t, nil)
	c := e.session(t, e.mint(t))
	for _, profile := range []string{"jsonrpc", "spool"} {
		key := randHex(16)
		data := bytesOf(3000, 7)
		var br wire.BeginResult
		noErr(t, profile+" begin", c.call("hfsc.begin", beginParams(key, "video/mp4", int64(len(data)), profile), &br))
		if profile == "spool" {
			if br.SpoolPath == "" {
				t.Fatal("no spoolPath for a video under spool")
			}
			if err := os.WriteFile(br.SpoolPath, data, 0o600); err != nil {
				t.Fatalf("write the spool file: %v", err)
			}
		} else {
			noErr(t, "write", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, data), nil))
		}
		var cr wire.CommitResult
		noErr(t, profile+" commit", c.call("hfsc.commit", map[string]any{"uploadId": br.UploadID, "epoch": br.Epoch,
			"size": len(data), "digest": digest(data)}, &cr))
		st := status(t, c, key)
		var ar wire.AbortResult
		noErr(t, "abort after commit", c.call("hfsc.abort", map[string]string{"uploadId": br.UploadID,
			"epoch": st.Epoch, "reason": "cancelled"}, &ar))
		if st.Receipt == nil || ar.Receipt == nil {
			t.Fatalf("%s: status %+v abort %+v, want receipts", profile, st, ar)
		}
		for name, got := range map[string]string{"commit": cr.Receipt.UploadID, "status": st.Receipt.UploadID,
			"abort": ar.Receipt.UploadID} {
			if got != br.UploadID {
				t.Errorf("%s: %s receipt uploadId %q, want begin's %q", profile, name, got, br.UploadID)
			}
		}
	}
}

// TestMalformedEnvelopeCloses (row G24): a malformed post-authentication
// envelope closes the connection with no response (no -32700).
func TestMalformedEnvelopeCloses(t *testing.T) {
	cases := map[string]string{
		"not JSON":         `{"jsonrpc":"2.0","id":"1","method":`,
		"not an object":    `"hfsc.status"`,
		"jsonrpc 1.0":      `{"jsonrpc":"1.0","id":"1","method":"hfsc.status","params":{}}`,
		"numeric id":       `{"jsonrpc":"2.0","id":1,"method":"hfsc.status","params":{}}`,
		"empty id":         `{"jsonrpc":"2.0","id":"","method":"hfsc.status","params":{}}`,
		"no method":        `{"jsonrpc":"2.0","id":"1","params":{}}`,
		"params array":     `{"jsonrpc":"2.0","id":"1","method":"hfsc.status","params":[]}`,
		"unknown member":   `{"jsonrpc":"2.0","id":"1","method":"hfsc.status","params":{},"extra":1}`,
		"trailing content": `{"jsonrpc":"2.0","id":"1","method":"hfsc.status","params":{}} {}`,
	}
	e := newEnv(t, nil)
	for name, body := range cases {
		c := e.session(t, e.mint(t))
		if err := c.send([]byte(body)); err != nil {
			t.Fatalf("%s: send: %v", name, err)
		}
		b, err := c.recv()
		if err == nil {
			t.Errorf("%s: answered %s, want the connection closed", name, b)
			continue
		}
		if isTimeout(err) {
			t.Errorf("%s: the connection stayed open", name)
		}
	}
}
