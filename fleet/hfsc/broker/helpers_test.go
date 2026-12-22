package broker

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"net"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
)

// pipeListener is an in-process listener: Dial hands the server end of a
// net.Pipe to Accept.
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

func (l *pipeListener) Addr() net.Addr { return endpointAddr("pipe") }

func (l *pipeListener) Dial() (net.Conn, error) {
	client, server := net.Pipe()
	select {
	case l.ch <- server:
		return client, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

type env struct {
	store *hfsc.Store
	srv   *Server
	ln    *pipeListener
	clock *testClock
}

// newEnv serves a fresh Store over an in-process listener. The clock starts
// at the real time, so grants minted now are live.
func newEnv(t *testing.T, mod func(*Options)) *env {
	t.Helper()
	return newEnvWith(t, nil, mod)
}

// newEnvWith is newEnv with storeMod adjusting the Store's options first.
func newEnvWith(t *testing.T, storeMod func(*hfsc.Options), mod func(*Options)) *env {
	t.Helper()
	so := hfsc.Options{Root: filepath.Join(t.TempDir(), "root"), Namespace: "hfsc-test", PartSize: 64 << 10,
		Quota: noFloor()}
	if storeMod != nil {
		storeMod(&so)
	}
	store, err := hfsc.New(context.Background(), so)
	if err != nil {
		t.Fatalf("hfsc.New: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	clock := &testClock{t: time.Now()}
	opts := Options{Namespace: "hfsc-test", Clock: clock.now}
	if mod != nil {
		mod(&opts)
	}
	srv := New(store, opts)
	ln := newPipeListener()
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	t.Cleanup(func() {
		_ = srv.Close()
		if err := <-served; !errors.Is(err, ErrServerClosed) {
			t.Errorf("Serve returned %v, want ErrServerClosed", err)
		}
	})
	return &env{store: store, srv: srv, ln: ln, clock: clock}
}

func (e *env) mint(t *testing.T, classes ...hfsc.MediaClass) Grant {
	t.Helper()
	if len(classes) == 0 {
		classes = []hfsc.MediaClass{hfsc.ClassText, hfsc.ClassVideo, hfsc.ClassBinary}
	}
	g, err := e.srv.Mint(GrantSpec{Audience: "aud-a", Tool: "tool", Classes: classes, CallTimeout: time.Hour})
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}
	return g
}

// rawClient speaks hfsc/1 frame by frame.
type rawClient struct {
	t     *testing.T
	nc    net.Conn
	codec *frame.Codec
	id    int
}

func (e *env) dialRaw(t *testing.T) *rawClient {
	t.Helper()
	nc, err := e.ln.Dial()
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	codec, err := frame.New(frame.HFSCCeilings())
	if err != nil {
		t.Fatal(err)
	}
	c := &rawClient{t: t, nc: nc, codec: codec}
	t.Cleanup(func() { _ = nc.Close() })
	return c
}

func (c *rawClient) send(body []byte) error {
	_ = c.nc.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return c.codec.Write(c.nc, body)
}

// recv reads one frame; io.EOF or a closed pipe means the broker closed.
func (c *rawClient) recv() ([]byte, error) {
	_ = c.nc.SetReadDeadline(time.Now().Add(10 * time.Second))
	return c.codec.Read(c.nc)
}

func (c *rawClient) closed() bool {
	_, err := c.recv()
	return err != nil && !isTimeout(err)
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func helloOffer(grantID string, profiles ...string) handshake.Hello {
	if len(profiles) == 0 {
		profiles = []string{"jsonrpc", "spool"}
	}
	return handshake.Hello{Protocols: []string{"hfsc/1"}, Profiles: profiles, Encodings: []string{"identity"},
		GrantID: grantID, ClientNonce: randHex(32)}
}

func (c *rawClient) request(method string, params any) []byte {
	c.id++
	body, err := jsonv2.Marshal(map[string]any{"jsonrpc": "2.0", "id": strconv.Itoa(c.id), "method": method,
		"params": params})
	if err != nil {
		c.t.Fatal(err)
	}
	return body
}

// hello sends hello and returns the raw reply frame, or nil if closed.
func (c *rawClient) hello(h handshake.Hello) []byte {
	c.t.Helper()
	if err := c.send(c.request("hfsc.hello", h)); err != nil {
		return nil
	}
	b, err := c.recv()
	if err != nil {
		return nil
	}
	return b
}

type rpcReply struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      jsontext.Value `json:"id"`
	Result  jsontext.Value `json:"result,omitzero"`
	Error   *wire.Error    `json:"error,omitzero"`
}

func parseReply(t *testing.T, b []byte) rpcReply {
	t.Helper()
	var r rpcReply
	if err := jsonv2.Unmarshal(b, &r); err != nil {
		t.Fatalf("reply %q: %v", b, err)
	}
	return r
}

// auth completes the handshake for grant g with a correct client proof.
func (c *rawClient) auth(g Grant, h handshake.Hello, helloReply []byte) bool {
	c.t.Helper()
	r := parseReply(c.t, helloReply)
	var hr wire.HelloResult
	if err := wire.Decode(r.Result, &hr); err != nil {
		c.t.Fatalf("hello result: %v", err)
	}
	key, err := handshake.DecodeSecret(g.Secret)
	if err != nil {
		c.t.Fatal(err)
	}
	hc := handshake.Client{Protocol: handshake.HFSCProtocol(), Key: key, Hello: h}
	result := handshake.Result{Protocol: hr.Protocol, Profiles: hr.Profiles, Encodings: hr.Encodings,
		ServerNonce: hr.ServerNonce}
	var proof []byte
	if err := hc.OnResult(result, hr.ServerProof, func(p []byte) error { proof = p; return nil }); err != nil {
		c.t.Fatalf("server proof: %v", err)
	}
	if err := c.send(c.request("hfsc.auth", map[string]string{"clientProof": string(proof)})); err != nil {
		return false
	}
	b, err := c.recv()
	if err != nil {
		return false
	}
	return parseReply(c.t, b).Error == nil
}

// session dials and authenticates under g.
func (e *env) session(t *testing.T, g Grant) *rawClient {
	t.Helper()
	c := e.dialRaw(t)
	h := helloOffer(g.ID)
	reply := c.hello(h)
	if reply == nil {
		t.Fatal("hello closed")
	}
	if !c.auth(g, h, reply) {
		t.Fatal("auth refused")
	}
	c.codec.SetAuthenticated(true)
	return c
}

// call sends one request and decodes its result into out, or returns the
// wire error. A closed connection is errClosedConn.
func (c *rawClient) call(method string, params any, out wire.Message) *wire.Error {
	c.t.Helper()
	if err := c.send(c.request(method, params)); err != nil {
		return errClosedConn
	}
	b, err := c.recv()
	if err != nil {
		return errClosedConn
	}
	r := parseReply(c.t, b)
	if r.Error != nil {
		return r.Error
	}
	if out != nil {
		if err := wire.Decode(r.Result, out); err != nil {
			c.t.Fatalf("%s result: %v", method, err)
		}
	}
	return nil
}

var errClosedConn = &wire.Error{Code: -1, Message: "connection closed"}

func wantCode(t *testing.T, what string, got *wire.Error, code int) {
	t.Helper()
	if got == nil || got.Code != code {
		t.Fatalf("%s: error %v, want code %d", what, got, code)
	}
}

func noErr(t *testing.T, what string, got *wire.Error) {
	t.Helper()
	if got != nil {
		t.Fatalf("%s: %v", what, got)
	}
}

func beginParams(key, mediaType string, size int64, profile string) map[string]any {
	p := map[string]any{"operationKey": key, "name": "obj.bin", "mediaType": mediaType, "profile": profile}
	if size > 0 {
		p["size"] = size
	}
	return p
}

func writeParams(up, epoch string, off int64, data []byte) map[string]any {
	sum := sha256.Sum256(data)
	return map[string]any{"uploadId": up, "epoch": epoch, "offset": off, "length": len(data),
		"partSha256": hex.EncodeToString(sum[:]), "data": base64.StdEncoding.EncodeToString(data)}
}

func digest(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func bytesOf(n int, seed byte) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = seed + byte(i%249)
	}
	return b
}

// upload begins, writes data in one part and commits under c.
func (c *rawClient) upload(t *testing.T, key string, data []byte) wire.WireReceipt {
	t.Helper()
	var br wire.BeginResult
	noErr(t, "begin", c.call("hfsc.begin", beginParams(key, "text/plain", int64(len(data)), "jsonrpc"), &br))
	var wr wire.WriteResult
	noErr(t, "write", c.call("hfsc.write", writeParams(br.UploadID, br.Epoch, 0, data), &wr))
	var cr wire.CommitResult
	noErr(t, "commit", c.call("hfsc.commit", map[string]any{"uploadId": br.UploadID, "epoch": br.Epoch,
		"size": len(data), "digest": digest(data)}, &cr))
	return cr.Receipt
}

// noFloor is the default quota without the free-space floor, so a test does
// not depend on the host's free disk space.
func noFloor() *hfsc.Quota {
	q := hfsc.DefaultQuota()
	q.FreeFloorBytes, q.FreeFloorPercent = 0, 0
	return &q
}
