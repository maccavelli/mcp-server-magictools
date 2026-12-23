package hfsctest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/go-mcp-lib/transport"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/broker"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/hfscmcp"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/hfsctest"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/media"
)

const grantKey = "io.github.maccavelli/hfscGrant"

func deadline(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func noFloor() *hfsc.Quota {
	q := hfsc.DefaultQuota()
	q.FreeFloorBytes, q.FreeFloorPercent = 0, 0
	return &q
}

// mediaStore is a store with section 11's validator, as a producing host
// runs it.
func mediaStore(t *testing.T) *hfsc.Store {
	t.Helper()
	v, derivers := media.Default()
	s, err := hfsc.New(context.Background(), hfsc.Options{Root: filepath.Join(t.TempDir(), "root"), Namespace: "hfsctest",
		Quota: noFloor(), Validator: v, Derivers: derivers})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// startBroker serves store on its real local endpoint.
func startBroker(t *testing.T, store *hfsc.Store) (*broker.Server, string) {
	t.Helper()
	listening := make(chan string, 1)
	srv := broker.New(store, broker.Options{Namespace: "hfsctest",
		Link: func(r *hfsc.Receipt) {
			r.URI = "mcp://broker/hfsc/" + string(r.Publication.ID)
			r.ReadMax = 3_096_576
		},
		OnListen: func(endpoint string) { listening <- endpoint }})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe(ctx) }()
	// ListenAndServe's one result is received exactly once, either here or in
	// the cleanup, which waits for it only once the broker listened: a broker
	// that fails to listen is a FAIL naming its error, never a hang (0044
	// PLAN, P5 pass 6).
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
		return srv, endpoint
	case err := <-done:
		cancel()
		t.Fatalf("broker did not listen: %v (%T)", err, err)
	case <-time.After(30 * time.Second): // a hang detector, not a timing measure
		cancel()
		_ = srv.Close()
		t.Fatal("broker did not listen within 30 s")
	}
	return nil, ""
}

func connect(t *testing.T, server *mcp.Server) *mcp.ClientSession {
	t.Helper()
	serverIn, clientOut := io.Pipe()
	clientIn, serverOut := io.Pipe()
	se, err := transport.IO(serverIn, serverOut, nil)
	if err != nil {
		t.Fatal(err)
	}
	ce, err := transport.IO(clientIn, clientOut, nil)
	if err != nil {
		t.Fatal(err)
	}
	ss, err := server.Connect(deadline(t), se)
	if err != nil {
		t.Fatal(err)
	}
	client, err := mcp.NewClient(&mcp.ClientOptions{Implementation: &p.Implementation{Name: "host", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	cs, err := client.Connect(deadline(t), ce)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close(); _ = ss.Close() })
	return cs
}

func newServer(t *testing.T) *mcp.Server {
	t.Helper()
	s, err := mcp.NewServer(&mcp.ServerOptions{Implementation: &p.Implementation{Name: "ddg-fake", Version: "1"}, DeclareTools: true})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// pngOf encodes a w×h image of noise, so its size grows with its pixels.
func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	seed := uint32(7)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			seed = seed*1664525 + 1013904223
			img.Set(x, y, color.NRGBA{R: byte(seed >> 24), G: byte(seed >> 16), B: byte(seed >> 8), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// mp4Of is an ISO-BMFF ftyp box of brand isom, padded to n bytes.
func mp4Of(n int) []byte {
	b := make([]byte, n)
	copy(b, []byte{0, 0, 0, 0x18})
	copy(b[4:], "ftypisom\x00\x00\x00\x00isommp41")
	return b
}

// fetcher is the fake producer's tool: it plans with hfsctest.Producer and
// delivers through hfscmcp, as a producing server's tool does.
type fetcher struct {
	mu     sync.Mutex
	fetch  hfsctest.Fetch
	body   io.Reader
	before func()
}

func (f *fetcher) set(fetch hfsctest.Fetch, body io.Reader, before func()) {
	f.mu.Lock()
	f.fetch, f.body, f.before = fetch, body, before
	f.mu.Unlock()
}

func (f *fetcher) register(t *testing.T, server *mcp.Server) {
	t.Helper()
	err := mcp.AddTool(server, &mcp.ToolRegistration{Name: "fetch"},
		func(ctx context.Context, req *mcp.ToolRequest, _ map[string]any) (*p.CallToolResult, any, error) {
			f.mu.Lock()
			fetch, body := f.fetch, f.body
			f.mu.Unlock()
			_, granted := mcp.RedactedMeta(ctx, grantKey) // the call's grant, which only a handler reads
			plan, err := hfsctest.Producer{}.Plan(fetch, granted)
			if err != nil {
				return nil, nil, err
			}
			mode := hfscmcp.ModeAuto
			if plan.Mode == hfsctest.ModeLink {
				mode = hfscmcp.ModeLink
			}
			res, err := hfscmcp.Deliver(ctx, req, body, plan.Spec, hfscmcp.DeliveryPolicy{Mode: mode})
			return res, nil, err
		})
	if err != nil {
		t.Fatal(err)
	}
}

type block struct {
	Type string `json:"type"`
	Text string `json:"text"`
	URI  string `json:"uri"`
}

type result struct {
	Content []block `json:"content"`
	IsError bool    `json:"isError"`
}

func decode(t *testing.T, res *p.CallToolResult) result {
	t.Helper()
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var r result
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r result) kinds() string {
	var k []string
	for _, b := range r.Content {
		k = append(k, b.Type)
	}
	return strings.Join(k, ",")
}

func grantMeta(t *testing.T, srv *broker.Server) map[string]jsontext.Value {
	t.Helper()
	g, err := srv.Mint(broker.GrantSpec{Audience: "host", Classes: []hfsc.MediaClass{hfsc.ClassImage, hfsc.ClassVideo},
		CallTimeout: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"grantId":%q,"secret":%q,"expiresAt":%q}`, g.ID, g.Secret, g.ExpiresAt.UTC().Format(time.RFC3339))
	return map[string]jsontext.Value{grantKey: jsontext.Value(body)}
}

// gate blocks the first read until released, after signalling that it began.
type gate struct {
	r       io.Reader
	once    sync.Once
	started chan struct{}
	release chan struct{}
}

func (g *gate) Read(b []byte) (int, error) {
	g.once.Do(func() {
		close(g.started)
		<-g.release
	})
	return g.r.Read(b)
}

// TestDuckDuckGoConsumerContract (row P2): the consumer contract of a
// producing server, held by the fake producer in hfsctest. Under a broker
// grant the mode is Link, even for an image within InlineMax; video uses spool
// when the broker offers it; a watch page gives not_media; standalone, the
// server inlines within InlineMax and links above it to its own store.
func TestDuckDuckGoConsumerContract(t *testing.T) {
	brokerStore := mediaStore(t)
	srv, endpoint := startBroker(t, brokerStore)
	child := newServer(t)
	if err := hfscmcp.Live(child, hfscmcp.Options{Authority: "ddg", BrokerEndpoint: endpoint}); err != nil {
		t.Fatal(err)
	}
	f := &fetcher{}
	f.register(t, child)
	cs := connect(t, child)
	call := func(meta map[string]jsontext.Value) result {
		res, err := cs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "fetch", Meta: p.RequestMetaObject{Additional: meta}})
		if err != nil {
			t.Fatal(err)
		}
		return decode(t, res)
	}

	small := pngOf(t, 64, 64)
	f.set(hfsctest.Fetch{Kind: hfsctest.KindImage, Name: "small.png", MediaType: "image/png"}, bytes.NewReader(small), nil)
	if r := call(grantMeta(t, srv)); r.IsError || r.kinds() != "resource_link,text" || !strings.HasPrefix(r.Content[0].URI, "mcp://broker/") {
		t.Errorf("FAIL image within InlineMax under a grant: %s isError %v, want a link to the broker", r.kinds(), r.IsError)
	}

	const videoSize = 300_000
	g := &gate{r: bytes.NewReader(mp4Of(videoSize)), started: make(chan struct{}), release: make(chan struct{})}
	f.set(hfsctest.Fetch{Kind: hfsctest.KindVideo, Name: "clip.mp4", MediaType: "video/mp4", Size: videoSize}, g, nil)
	// The goroutine only calls and sends; the result is decoded on the test
	// goroutine, so a decode failure FAILs the test instead of ending the
	// goroutine and leaving the receive below waiting (0044 PLAN, P5 pass 6).
	type outcome struct {
		res *p.CallToolResult
		err error
	}
	videoDone := make(chan outcome, 1)
	meta := grantMeta(t, srv)
	videoCtx := deadline(t)
	go func() {
		res, err := cs.CallToolWithParams(videoCtx, &p.CallToolRequestParams{Name: "fetch", Meta: p.RequestMetaObject{Additional: meta}})
		videoDone <- outcome{res: res, err: err}
	}()
	select {
	case <-g.started:
	case o := <-videoDone:
		if o.err != nil {
			t.Fatalf("FAIL video: the call ended before reading its source: %v (%T)", o.err, o.err)
		}
		t.Fatalf("FAIL video: the call ended before reading its source: %+v", decode(t, o.res))
	}
	// With spool, the broker's engine reserves twice the declared size at
	// begin (section 7, row T14); a jsonrpc upload reserves it once.
	if got := brokerStore.Usage().Staging; got != 2*videoSize {
		t.Errorf("FAIL video: the broker's staging holds %d bytes during the transfer, want %d (spool)", got, 2*videoSize)
	}
	close(g.release)
	// The call runs under videoCtx, so this receive ends when the call does.
	if o := <-videoDone; o.err != nil {
		t.Errorf("FAIL video under a grant: %v (%T)", o.err, o.err)
	} else if r := decode(t, o.res); r.IsError || r.kinds() != "resource_link,text" {
		t.Errorf("FAIL video under a grant: %s isError %v", r.kinds(), r.IsError)
	}

	page := []byte("<!DOCTYPE html><html><head><title>watch</title></head><body>a video page</body></html>")
	f.set(hfsctest.Fetch{Kind: hfsctest.KindWatchPage, Name: "watch.mp4", MediaType: "video/mp4", Size: int64(len(page))},
		bytes.NewReader(page), nil)
	if r := call(grantMeta(t, srv)); !r.IsError || !strings.Contains(r.Content[0].Text, "not_media") {
		t.Errorf("FAIL watch page: isError %v %q, want not_media", r.IsError, r.Content)
	}

	// Standalone: no endpoint, the server's own store and its own resources.
	own := mediaStore(t)
	standalone := newServer(t)
	if err := hfscmcp.RegisterTools(standalone, own, hfscmcp.Options{Authority: "ddg", Store: own}); err != nil {
		t.Fatal(err)
	}
	sf := &fetcher{}
	sf.register(t, standalone)
	scs := connect(t, standalone)
	sf.set(hfsctest.Fetch{Kind: hfsctest.KindImage, Name: "small.png", MediaType: "image/png"}, bytes.NewReader(small), nil)
	res, err := scs.CallTool(deadline(t), "fetch", nil)
	if err != nil {
		t.Fatal(err)
	}
	if r := decode(t, res); r.IsError || r.kinds() != "image" {
		t.Errorf("FAIL standalone image within InlineMax: %s, want it inline", r.kinds())
	}
	big := pngOf(t, 700, 700)
	if len(big) <= 1<<20 {
		t.Fatalf("the large image is %d bytes, not over InlineMax", len(big))
	}
	sf.set(hfsctest.Fetch{Kind: hfsctest.KindImage, Name: "big.png", MediaType: "image/png"}, bytes.NewReader(big), nil)
	res, err = scs.CallTool(deadline(t), "fetch", nil)
	if err != nil {
		t.Fatal(err)
	}
	r := decode(t, res)
	if r.IsError || r.kinds() != "resource_link,text" || !strings.HasPrefix(r.Content[0].URI, "mcp://ddg/hfsc/") {
		t.Fatalf("FAIL standalone image above InlineMax: %s, want a link to the own store", r.kinds())
	}
	if _, err := scs.ReadResource(deadline(t), r.Content[0].URI+"/manifest"); err != nil {
		t.Errorf("FAIL the standalone server does not serve its own link: %v", err)
	}
}
