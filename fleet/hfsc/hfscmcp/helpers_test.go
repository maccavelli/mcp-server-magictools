package hfscmcp

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/go-mcp-lib/transport"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/broker"
)

// The test authorities: the serving process's, and a broker's, so a test can
// tell which process a link names.
const (
	testAuthority   = "hfsc-test"
	brokerAuthority = "hfsc-broker"
	oneMiB          = 1 << 20
	modernMeta      = `"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}`
)

// The record's budget arithmetic, computed here independently of the package
// (section 10): readMax = floor((frame - 65,536) * 3/4), partSize the largest
// power of two at most readMax.
func wantReadMax(frame int64) int64 { return (frame - 65536) * 3 / 4 }

func wantPartSize(frame int64) int64 {
	r, n := wantReadMax(frame), int64(1)
	for n*2 <= r {
		n *= 2
	}
	return n
}

func deadline(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func noFloor() *hfsc.Quota {
	q := hfsc.DefaultQuota()
	q.FreeFloorBytes, q.FreeFloorPercent = 0, 0
	return &q
}

type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func newTestClock() *testClock { return &testClock{t: time.Now().Truncate(time.Second)} }

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *testClock) advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

// storeOpts configures newStore: frame decides the part size the store
// records, as the serving process's FrameBytes decides it (section 10).
type storeOpts struct {
	frame     int64
	clock     func() time.Time
	validator hfsc.Validator
	// derivers, when set, let the store make views (section 11); leases,
	// when set, is the quota's LeasesPerAudience.
	derivers []hfsc.Deriver
	leases   int
}

func newStore(t *testing.T, o storeOpts) *hfsc.Store {
	t.Helper()
	frame := o.frame
	if frame == 0 {
		frame = 4 << 20
	}
	q := noFloor()
	if o.leases > 0 {
		q.LeasesPerAudience = o.leases
	}
	s, err := hfsc.New(context.Background(), hfsc.Options{Root: filepath.Join(t.TempDir(), "root"), Namespace: "hfsc-test",
		PartSize: wantPartSize(frame), Quota: q, Clock: o.clock, Validator: o.validator, Derivers: o.derivers})
	if err != nil {
		t.Fatalf("hfsc.New: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func newServer(t *testing.T, diagnostics func(context.Context, mcp.Diagnostic)) *mcp.Server {
	t.Helper()
	server, err := mcp.NewServer(&mcp.ServerOptions{Implementation: &p.Implementation{Name: "hfscmcp-test", Version: "1"},
		DeclareTools: true, DeclareResources: true, Diagnostics: diagnostics})
	if err != nil {
		t.Fatal(err)
	}
	return server
}

func opKey() hfsc.OperationKey {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hfsc.OperationKey(hex.EncodeToString(b[:]))
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}

func spec(name, mediaType string, audience string) hfsc.IngestSpec {
	return hfsc.IngestSpec{Name: name, MediaType: mediaType, OperationKey: opKey(), Audience: audience}
}

func put(t *testing.T, s *hfsc.Store, data []byte, sp hfsc.IngestSpec) *hfsc.Receipt {
	t.Helper()
	r, err := s.Ingest(context.Background(), bytes.NewReader(data), sp)
	if err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	return r
}

func objURI(authority string, id hfsc.PublicationID) string {
	return "mcp://" + authority + "/hfsc/" + string(id)
}

// pipeEnds returns a connected server and client transport over io.Pipe,
// each with its own limits (nil is the 4 MiB default).
func pipeEnds(t *testing.T, serverLimits, clientLimits *transport.Limits) (transport.Handle, transport.Handle) {
	t.Helper()
	serverIn, clientOut := io.Pipe()
	clientIn, serverOut := io.Pipe()
	server, err := transport.IO(serverIn, serverOut, serverLimits)
	if err != nil {
		t.Fatal(err)
	}
	client, err := transport.IO(clientIn, clientOut, clientLimits)
	if err != nil {
		t.Fatal(err)
	}
	return server, client
}

func frameLimits(n int) *transport.Limits {
	return &transport.Limits{FrameBytes: &n}
}

// connect serves server over a pipe pair and returns a client session.
func connect(t *testing.T, server *mcp.Server, serverLimits, clientLimits *transport.Limits, opts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	serverEnd, clientEnd := pipeEnds(t, serverLimits, clientLimits)
	ctx := deadline(t)
	session, err := server.Connect(ctx, serverEnd)
	if err != nil {
		t.Fatal(err)
	}
	if opts == nil {
		opts = &mcp.ClientOptions{}
	}
	opts.Implementation = &p.Implementation{Name: "hfscmcp-test-client", Version: "1"}
	client, err := mcp.NewClient(opts)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := client.Connect(ctx, clientEnd)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close(); _ = session.Close() })
	return cs
}

// raw exchanges single JSON-RPC frames with a server, so a test sees the wire:
// error codes and data, cache members, notifications.
type raw struct {
	r      *bufio.Reader
	w      io.WriteCloser
	nextID int
}

func rawServer(t *testing.T, server *mcp.Server) *raw { return rawServerLimits(t, server, nil) }

// rawServerLimits is rawServer with the server's transport limits; the raw
// reader has no frame of its own.
func rawServerLimits(t *testing.T, server *mcp.Server, limits *transport.Limits) *raw {
	t.Helper()
	clientIn, serverOut := io.Pipe()
	serverIn, clientOut := io.Pipe()
	handle, err := transport.IO(serverIn, serverOut, limits)
	if err != nil {
		t.Fatal(err)
	}
	session, err := server.Connect(context.Background(), handle)
	if err != nil {
		t.Fatal(err)
	}
	// Both pipe ends are closed, so a server write no reader takes fails at
	// once, and Shutdown runs under a bound whose error is reported (0044
	// PLAN, P5 pass 6).
	t.Cleanup(func() {
		_ = clientOut.Close()
		_ = clientIn.CloseWithError(io.ErrClosedPipe)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second) // a hang detector
		defer cancel()
		if err := session.Shutdown(ctx); err != nil {
			t.Errorf("server session Shutdown: %v (%T)", err, err)
		}
	})
	return &raw{r: bufio.NewReaderSize(clientIn, 1<<20), w: clientOut}
}

// reply is one JSON-RPC response, with the raw bytes of its result.
type reply struct {
	Result    json.RawMessage `json:"result"`
	Error     *wireErr        `json:"error"`
	ResultLen int             `json:"-"`
}

type wireErr struct {
	Code    int64           `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (c *raw) call(t *testing.T, method, params string) reply {
	t.Helper()
	c.nextID++
	frame := `{"jsonrpc":"2.0","id":` + strconv.Itoa(c.nextID) + `,"method":"` + method + `","params":` + params + "}\n"
	if _, err := io.WriteString(c.w, frame); err != nil {
		t.Fatal(err)
	}
	for skipped := 0; skipped < 4096; skipped++ {
		line, err := c.r.ReadBytes('\n')
		if err != nil {
			t.Fatalf("no response to %s: %v", method, err)
		}
		var head map[string]json.RawMessage
		if err := json.Unmarshal(bytes.TrimSpace(line), &head); err != nil {
			t.Fatalf("unreadable frame: %v", err)
		}
		if _, ok := head["id"]; !ok {
			continue
		}
		var r reply
		if err := json.Unmarshal(bytes.TrimSpace(line), &r); err != nil {
			t.Fatal(err)
		}
		r.ResultLen = len(head["result"])
		return r
	}
	t.Fatalf("no response to %s", method)
	return reply{}
}

func (c *raw) read(t *testing.T, uri string) reply {
	t.Helper()
	params := `{"uri":` + quote(uri) + `,"_meta":{` + modernMeta + `}}`
	return c.call(t, "resources/read", params)
}

func (c *raw) tool(t *testing.T, name string, args map[string]any, meta string) reply {
	t.Helper()
	body, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	m := modernMeta
	if meta != "" {
		m += "," + meta
	}
	params := `{"name":` + quote(name) + `,"arguments":` + string(body) + `,"_meta":{` + m + `}}`
	return c.call(t, "tools/call", params)
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// readResult is a resources/read result as the wire carries it.
type readResult struct {
	Contents   []contentItem              `json:"contents"`
	CacheScope string                     `json:"cacheScope"`
	TTLMs      json.Number                `json:"ttlMs"`
	Meta       map[string]json.RawMessage `json:"_meta"`
}

type contentItem struct {
	URI      string                     `json:"uri"`
	MIMEType string                     `json:"mimeType"`
	Text     *string                    `json:"text"`
	Blob     *string                    `json:"blob"`
	Meta     map[string]json.RawMessage `json:"_meta"`
}

func decodeRead(t *testing.T, what string, r reply) readResult {
	t.Helper()
	if r.Error != nil {
		t.Fatalf("FAIL %s: error %d %q %s", what, r.Error.Code, r.Error.Message, r.Error.Data)
	}
	var out readResult
	if err := json.Unmarshal(r.Result, &out); err != nil {
		t.Fatalf("FAIL %s: %v", what, err)
	}
	return out
}

// toolResult is a tools/call result as the wire carries it.
type toolResult struct {
	Content           []toolBlock     `json:"content"`
	IsError           bool            `json:"isError"`
	StructuredContent json.RawMessage `json:"structuredContent"`
}

type toolBlock struct {
	Type     string                     `json:"type"`
	Text     string                     `json:"text"`
	Data     string                     `json:"data"`
	MIMEType string                     `json:"mimeType"`
	URI      string                     `json:"uri"`
	Name     string                     `json:"name"`
	Title    string                     `json:"title"`
	Size     *int64                     `json:"size"`
	Desc     string                     `json:"description"`
	Annot    json.RawMessage            `json:"annotations"`
	Meta     map[string]json.RawMessage `json:"_meta"`
}

func decodeTool(t *testing.T, what string, r reply) toolResult {
	t.Helper()
	if r.Error != nil {
		t.Fatalf("FAIL %s: JSON-RPC error %d %q", what, r.Error.Code, r.Error.Message)
	}
	var out toolResult
	if err := json.Unmarshal(r.Result, &out); err != nil {
		t.Fatalf("FAIL %s: %v", what, err)
	}
	return out
}

// toolOf converts a client-side result to the wire shape.
func toolOf(t *testing.T, res *p.CallToolResult) toolResult {
	t.Helper()
	body, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var out toolResult
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func blobOf(t *testing.T, what string, c contentItem) []byte {
	t.Helper()
	if c.Blob == nil {
		t.Fatalf("FAIL %s: not a blob (text %v)", what, c.Text != nil)
	}
	b, err := decodeB64(*c.Blob)
	if err != nil {
		t.Fatalf("FAIL %s: %v", what, err)
	}
	return b
}

// wantResourceError checks the uniform refusal: -32602 with data exactly
// {"uri": uri} (rows M9, A6, G5).
func wantResourceError(t *testing.T, what, uri string, r reply) {
	t.Helper()
	if r.Error == nil {
		t.Errorf("FAIL %s: a result, want -32602", what)
		return
	}
	if r.Error.Code != -32602 {
		t.Errorf("FAIL %s: code %d, want -32602", what, r.Error.Code)
	}
	var data map[string]any
	if err := json.Unmarshal(r.Error.Data, &data); err != nil || len(data) != 1 || data["uri"] != uri {
		t.Errorf("FAIL %s: data %s, want exactly {\"uri\":%q}", what, r.Error.Data, uri)
	}
}

// wantInternal checks G63's refusal: -32603 and no result.
func wantInternal(t *testing.T, what string, r reply) {
	t.Helper()
	if r.Error == nil {
		t.Errorf("FAIL %s: a result (%d bytes), want -32603 with no bytes", what, r.ResultLen)
		return
	}
	if r.Error.Code != -32603 {
		t.Errorf("FAIL %s: code %d, want -32603", what, r.Error.Code)
	}
	if len(r.Result) != 0 {
		t.Errorf("FAIL %s: a result beside the error", what)
	}
}

// overwrite corrupts one byte, at off, of the stored object r names, in the
// store's own file (section 4's layout: objects/sha256/<2>/<hex> in the
// instance directory, the parent of RunDir), as a disk fault would.
func overwrite(t *testing.T, s *hfsc.Store, r *hfsc.Receipt, off int64) {
	t.Helper()
	h := strings.TrimPrefix(string(r.Publication.Descriptor.Digest), "sha256:")
	path := filepath.Join(filepath.Dir(s.RunDir()), "objects", "sha256", h[:2], h)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt([]byte{data[off] ^ 0xff}, off); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// testBroker is a broker on a real local endpoint (a Unix socket, or a named
// pipe on Windows), so a child's Deliver dials it as in production.
type testBroker struct {
	srv      *broker.Server
	store    *hfsc.Store
	endpoint string
	frame    int64
}

func startBroker(t *testing.T, store *hfsc.Store, frame int64, logger *bytes.Buffer) *testBroker {
	t.Helper()
	if frame == 0 {
		frame = 4 << 20
	}
	listening := make(chan string, 1)
	opts := broker.Options{Namespace: "hfsc-test",
		Link: func(r *hfsc.Receipt) {
			r.URI = objURI(brokerAuthority, r.Publication.ID)
			r.ReadMax = wantReadMax(frame)
		},
		OnListen: func(endpoint string) { listening <- endpoint }}
	if logger != nil {
		opts.Logger = newTraceLogger(logger)
	}
	srv := broker.New(store, opts)
	endpoint := serveBroker(t, srv, listening)
	return &testBroker{srv: srv, store: store, endpoint: endpoint, frame: frame}
}

// serveBroker runs srv.ListenAndServe and returns the endpoint it listens on.
// A broker that fails to listen is a FAIL naming its error and the error's
// type, never a hang: ListenAndServe's one result is received exactly once,
// either here or in the cleanup, which waits for it only once the broker
// listened (0044 PLAN, P5 pass 6).
func serveBroker(t *testing.T, srv *broker.Server, listening <-chan string) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe(ctx) }()
	select {
	case endpoint := <-listening:
		t.Cleanup(func() {
			cancel()
			_ = srv.Close()
			select {
			case err := <-done:
				if err != nil && !errors.Is(err, broker.ErrServerClosed) {
					t.Errorf("ListenAndServe: %v (%T)", err, err)
				}
			case <-time.After(30 * time.Second): // a hang detector, not a timing measure
				t.Error("ListenAndServe did not return within 30 s of Close")
			}
		})
		return endpoint
	case err := <-done:
		cancel()
		t.Fatalf("broker did not listen: %v (%T)", err, err)
	case <-time.After(30 * time.Second): // a hang detector, not a timing measure
		cancel()
		_ = srv.Close()
		t.Fatal("broker did not listen within 30 s")
	}
	return ""
}

// grantMeta mints a grant and returns its _meta member for a tools/call.
func (b *testBroker) grantMeta(t *testing.T, audience string) (string, broker.Grant) {
	t.Helper()
	g, err := b.srv.Mint(broker.GrantSpec{Audience: audience, Classes: []hfsc.MediaClass{hfsc.ClassImage, hfsc.ClassVideo,
		hfsc.ClassAudio, hfsc.ClassText, hfsc.ClassJSON, hfsc.ClassBinary, hfsc.ClassDocument}, CallTimeout: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	return grantMember(g), g
}

func grantMember(g broker.Grant) string {
	return `"` + grantKey + `":{"grantId":` + quote(g.ID) + `,"secret":` + quote(g.Secret) + `,"expiresAt":` +
		quote(g.ExpiresAt.UTC().Format(time.RFC3339)) + `}`
}

func grantAdditional(g broker.Grant) map[string]jsontext.Value {
	body := strings.TrimPrefix(grantMember(g), `"`+grantKey+`":`)
	return map[string]jsontext.Value{grantKey: jsontext.Value(body)}
}

// producerTool registers a tool, "produce", whose handler runs deliver with
// the handler's own context and request, and records what Deliver returned.
type produced struct {
	calls atomic.Int64
}

func producerTool(t *testing.T, server *mcp.Server, name string,
	run func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error)) *produced {
	t.Helper()
	pr := &produced{}
	err := mcp.AddTool(server, &mcp.ToolRegistration{Name: name},
		func(ctx context.Context, req *mcp.ToolRequest, _ map[string]any) (*p.CallToolResult, any, error) {
			pr.calls.Add(1)
			res, err := run(ctx, req)
			if err != nil {
				res = mcp.ErrorResult("deliver returned an error")
			}
			return res, nil, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	return pr
}

// linkOf returns the resource_link block of a result, failing when there is none.
func linkOf(t *testing.T, what string, res toolResult) toolBlock {
	t.Helper()
	for _, b := range res.Content {
		if b.Type == "resource_link" {
			return b
		}
	}
	t.Fatalf("FAIL %s: no resource_link (isError %v, blocks %d)", what, res.IsError, len(res.Content))
	return toolBlock{}
}

func hasLink(res toolResult) bool {
	for _, b := range res.Content {
		if b.Type == "resource_link" {
			return true
		}
	}
	return false
}

func errText(res toolResult) string {
	var parts []string
	for _, b := range res.Content {
		parts = append(parts, b.Text)
	}
	return strings.Join(parts, " ")
}

func mustf(t *testing.T, err error, format string, args ...any) {
	t.Helper()
	if err != nil {
		t.Fatalf(format+": %v", append(args, err)...)
	}
}

func decodeB64(s string) ([]byte, error) { return base64.StdEncoding.Strict().DecodeString(s) }

// lockedBuffer is a log capture shared by goroutines.
type lockedBuffer struct {
	mu  *sync.Mutex
	buf *bytes.Buffer
}

func (b lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// captureMu guards every buffer newTraceLogger writes.
var captureMu sync.Mutex

func captured(buf *bytes.Buffer) string {
	captureMu.Lock()
	defer captureMu.Unlock()
	return buf.String()
}

// newTraceLogger logs at every level down to trace (-8) into buf.
func newTraceLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(lockedBuffer{mu: &captureMu, buf: buf}, &slog.HandlerOptions{Level: slog.Level(-8)}))
}

var _ = fmt.Sprintf
