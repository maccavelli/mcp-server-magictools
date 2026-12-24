package collect

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

var t0 = time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

// fakeClock is the engine's clock seam: the collector's reconnect window
// and liveness read it; timers fire only on Advance.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
}

type fakeTimer struct {
	fc     *fakeClock
	c      chan time.Time
	at     time.Time
	active bool
}

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeClock) NewTimer(d time.Duration) cssa.Timer {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := &fakeTimer{fc: f, c: make(chan time.Time, 1), at: f.now.Add(d), active: true}
	f.timers = append(f.timers, t)
	return t
}

func (f *fakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	f.now = f.now.Add(d)
	now := f.now
	var due []*fakeTimer
	for _, t := range f.timers {
		if t.active && !t.at.After(now) {
			t.active = false
			due = append(due, t)
		}
	}
	f.mu.Unlock()
	for _, t := range due {
		select {
		case t.c <- now:
		default:
		}
	}
}

func (t *fakeTimer) C() <-chan time.Time { return t.c }
func (t *fakeTimer) Stop() bool {
	t.fc.mu.Lock()
	defer t.fc.mu.Unlock()
	was := t.active
	t.active = false
	return was
}
func (t *fakeTimer) Reset(d time.Duration) bool {
	t.fc.mu.Lock()
	defer t.fc.mu.Unlock()
	was := t.active
	t.at, t.active = t.fc.now.Add(d), true
	return was
}

// newEngine is a running engine with a fake clock, closed at cleanup.
func newEngine(t *testing.T) (*cssa.Engine, *fakeClock) {
	t.Helper()
	fc := &fakeClock{now: t0}
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "gateway", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Clock: fc, CloseTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	return e, fc
}

// runEngine starts e's Run until cleanup.
func runEngine(t *testing.T, e *cssa.Engine) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = e.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
}

// rig is a running engine and a started collector.
type rig struct {
	t  *testing.T
	e  *cssa.Engine
	fc *fakeClock
	c  *Collector
}

// newRig starts an engine and a collector; mod sets the collector's seams
// before Start.
func newRig(t *testing.T, mod func(*Collector)) *rig {
	t.Helper()
	e, fc := newEngine(t)
	runEngine(t, e)
	c, err := New(e, Options{Namespace: "mcp-test"})
	if err != nil {
		t.Fatal(err)
	}
	if mod != nil {
		mod(c)
	}
	if err := c.Start(context.Background()); err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() { _ = c.Shutdown(context.Background()) })
	return &rig{t: t, e: e, fc: fc, c: c}
}

// cred is a credential as a client holds it.
type cred struct {
	id  string
	key []byte
	raw string // the secret's wire form
}

func credOf(t *testing.T, id, secret string) cred {
	t.Helper()
	key, err := handshake.DecodeSecret(secret)
	if err != nil {
		t.Fatal(err)
	}
	return cred{id: id, key: key, raw: secret}
}

// producer mints a producer credential of managed.
func (r *rig) producer(managed string) cred {
	r.t.Helper()
	m, err := r.c.MintProducer(ProducerSpec{Managed: managed, ChildGeneration: 1, PID: 1})
	if err != nil {
		r.t.Fatal(err)
	}
	id, secret, _ := strings.Cut(m.Env(), ".")
	if id != m.ID {
		r.t.Fatalf("Env %q does not start with the ID", id)
	}
	return credOf(r.t, id, secret)
}

// runCred reads reader.json or control.json.
func (r *rig) runCred(name string) cred {
	r.t.Helper()
	b, err := os.ReadFile(filepath.Join(r.c.runDir(), name))
	if err != nil {
		r.t.Fatal(err)
	}
	var f runFile
	if err := jsonv2.Unmarshal(b, &f, jsonv2.RejectUnknownMembers(true)); err != nil {
		r.t.Fatal(err)
	}
	return credOf(r.t, f.CredentialID, f.Secret)
}

// revoke revokes a credential with no deadline (row A7).
func (r *rig) revoke(id string) {
	r.t.Helper()
	if err := r.c.Revoke(context.Background(), id); err != nil {
		r.t.Fatalf("revoke: %v", err)
	}
}

func (r *rig) reader() cred  { return r.runCred("reader.json") }
func (r *rig) control() cred { return r.runCred("control.json") }

// unknownCred is a well-formed credential the table does not hold.
func unknownCred(t *testing.T) cred {
	t.Helper()
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	id := make([]byte, 16)
	_, _ = rand.Read(id)
	return cred{id: hex.EncodeToString(id), key: b}
}

// instance values for producer hellos.
var (
	instA = strings.Repeat("a1", 16)
	instB = strings.Repeat("b2", 16)
)

// producerExt is a producer's hello members; readerExt a reader's.
func producerExt(instance string, interval int) wire.HelloExt {
	return wire.HelloExt{SchemaHash: schemaHash(), InstanceID: instance, Interval: interval}
}

func readerExt() wire.HelloExt { return wire.HelloExt{SchemaHash: schemaHash()} }

func schemaHash() string {
	h, err := wire.SchemaHash()
	if err != nil {
		panic(err)
	}
	return h
}

// message is any frame the collector sends.
type message struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      jsontext.Value `json:"id,omitzero"`
	Method  string         `json:"method,omitzero"`
	Params  jsontext.Value `json:"params,omitzero"`
	Result  jsontext.Value `json:"result,omitzero"`
	Error   *rpcError      `json:"error,omitzero"`
}

// client is one connection to the collector.
type client struct {
	t     *testing.T
	nc    net.Conn
	codec *frame.Codec
	n     int
}

func (r *rig) dial() *client {
	r.t.Helper()
	nc, err := ipc.Dial(context.Background(), r.c.Endpoint())
	if err != nil {
		r.t.Fatal(err)
	}
	r.t.Cleanup(func() { _ = nc.Close() })
	codec, err := frame.New(frame.Ceilings{PreAuth: preAuthFrame, Authed: frameBytes})
	if err != nil {
		r.t.Fatal(err)
	}
	return &client{t: r.t, nc: nc, codec: codec}
}

// send writes one raw frame.
func (cl *client) send(body []byte) {
	cl.t.Helper()
	if err := cl.codec.Write(cl.nc, body); err != nil {
		cl.t.Fatalf("send: %v", err)
	}
}

// sendJSON writes v as one frame.
func (cl *client) sendJSON(v any) {
	cl.t.Helper()
	b, err := jsonv2.Marshal(v)
	if err != nil {
		cl.t.Fatal(err)
	}
	cl.send(b)
}

// read reads one frame; io.EOF (or another read error) when the collector
// closed the connection.
func (cl *client) read() (message, error) {
	body, err := cl.codec.Read(cl.nc)
	if err != nil {
		return message{}, err
	}
	var m message
	if err := jsonv2.Unmarshal(body, &m); err != nil {
		cl.t.Fatalf("collector frame %q: %v", body, err)
	}
	return m, nil
}

// closed reports whether the next read is the collector's close, with no
// frame first.
func (cl *client) closed() bool {
	_, err := cl.read()
	return err != nil
}

// request sends method with params and an id; it returns the id.
func (cl *client) request(method string, params any) string {
	cl.n++
	id := "r" + strconv.Itoa(cl.n)
	cl.sendJSON(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	return id
}

// call sends a request and reads frames until its reply; notifications on
// the way are returned too.
func (cl *client) call(method string, params any) (message, []message, error) {
	id := cl.request(method, params)
	var notes []message
	for {
		m, err := cl.read()
		if err != nil {
			return message{}, notes, err
		}
		if len(m.ID) == 0 && m.Method != "" {
			notes = append(notes, m)
			continue
		}
		var got string
		if jsonv2.Unmarshal(m.ID, &got) != nil || got != id {
			cl.t.Fatalf("reply id %s, want %s", m.ID, id)
		}
		return m, notes, nil
	}
}

// notify sends a notification.
func (cl *client) notify(method string, params any) {
	cl.sendJSON(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
}

// helloSpec is one hello's offer.
type helloSpec struct {
	cred    cred
	profile string
	ext     wire.HelloExt
}

// hello is the offer as the Machine sees it and as the wire carries it: a
// map, so an absent member is absent (encoding/json/v2's omitempty keeps an
// int 0).
func (h helloSpec) hello() (handshake.Hello, map[string]any) {
	nonce := make([]byte, 32)
	_, _ = rand.Read(nonce)
	hs := handshake.Hello{Protocols: []string{wire.Protocol}, Profiles: []string{h.profile}, Encodings: []string{wire.EncodingIdentity},
		GrantID: h.cred.id, ClientNonce: hex.EncodeToString(nonce), Ext: h.ext}
	p := map[string]any{"protocols": hs.Protocols, "profiles": hs.Profiles, "encodings": hs.Encodings, "credentialId": hs.GrantID,
		"clientNonce": hs.ClientNonce, "schemaHash": h.ext.SchemaHash}
	if h.ext.InstanceID != "" {
		p["instanceId"] = h.ext.InstanceID
	}
	if h.ext.Interval != 0 {
		p["expectedIntervalSeconds"] = h.ext.Interval
	}
	return hs, p
}

// sayHello sends the hello and reads its reply.
func (cl *client) sayHello(h helloSpec) (handshake.Hello, message, error) {
	hs, p := h.hello()
	cl.sendJSON(map[string]any{"jsonrpc": "2.0", "id": "hello", "method": wire.MethodHello, "params": p})
	m, err := cl.read()
	return hs, m, err
}

// authOutcome is how an auth ended.
type authOutcome struct {
	result *wire.AuthResult
	err    *rpcError
	closed bool   // closed with no response
	bad    string // a frame that is neither the result nor an error
}

// proof is the client proof for a hello reply, under key.
func proof(t *testing.T, hs handshake.Hello, hr wire.HelloResult, key []byte) string {
	t.Helper()
	p, err := wire.CSSAProtocol()
	if err != nil {
		t.Fatal(err)
	}
	res := handshake.Result{Protocol: hr.Protocol, Profiles: hr.Profiles, Encodings: hr.Encodings, ServerNonce: hr.ServerNonce}
	tr, err := handshake.Transcript(p.Labels, hs, res, p.Extend)
	if err != nil {
		t.Fatal(err)
	}
	mac, err := handshake.MAC(key, p.Labels.ClientProof, tr)
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(mac)
}

// sendAuth sends the auth with the proof and reads how it ended.
func (cl *client) sendAuth(proofHex string) authOutcome {
	cl.sendJSON(map[string]any{"jsonrpc": "2.0", "id": "auth", "method": wire.MethodAuth, "params": wire.AuthParams{ClientProof: proofHex}})
	m, err := cl.read()
	if err != nil {
		return authOutcome{closed: true}
	}
	if m.Error != nil {
		return authOutcome{err: m.Error}
	}
	var ar wire.AuthResult
	if err := jsonv2.Unmarshal(m.Result, &ar, jsonv2.RejectUnknownMembers(true)); err != nil {
		return authOutcome{bad: "a frame other than the auth result: " + m.Method + string(m.Result)}
	}
	cl.codec.SetAuthenticated(true)
	return authOutcome{result: &ar}
}

// handshake runs hello and auth with the credential's own key.
func (cl *client) handshake(h helloSpec) authOutcome {
	cl.t.Helper()
	hs, m, err := cl.sayHello(h)
	if err != nil || m.Error != nil {
		return authOutcome{closed: err != nil, err: m.Error}
	}
	var hr wire.HelloResult
	if err := jsonv2.Unmarshal(m.Result, &hr, jsonv2.RejectUnknownMembers(true)); err != nil {
		cl.t.Fatalf("hello result %s: %v", m.Result, err)
	}
	return cl.sendAuth(proof(cl.t, hs, hr, h.cred.key))
}

// session dials and authenticates, failing the test unless admitted.
func (r *rig) session(h helloSpec) (*client, wire.AuthResult) {
	r.t.Helper()
	cl := r.dial()
	out := cl.handshake(h)
	if out.result == nil {
		r.t.Fatalf("FAIL session %s/%s not admitted: %+v", h.cred.id, h.profile, out)
	}
	return cl, *out.result
}

func producerHello(c cred, profile, instance string) helloSpec {
	return helloSpec{cred: c, profile: profile, ext: producerExt(instance, 10)}
}

func readerHello(c cred) helloSpec {
	return helloSpec{cred: c, profile: wire.ProfileDefault, ext: readerExt()}
}

// alive reports whether a session answers a request with a reply.
func (cl *client) alive(method string, params any) bool {
	m, _, err := cl.call(method, params)
	return err == nil && (m.Result != nil || m.Error != nil)
}

// ping is a request every role answers: its own allowed method, or 3009.
func (cl *client) ping() bool {
	return cl.alive(wire.MethodSnapshotGet, map[string]any{})
}
