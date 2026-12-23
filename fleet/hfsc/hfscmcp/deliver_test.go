package hfscmcp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// dimValidator reports the dimensions an image's first 12 bytes spell
// ("W01568H00010"), so a test sets the long edge without encoding pixels.
type dimValidator struct{}

func (dimValidator) Validate(_ context.Context, _ hfsc.Policy, declared string, staged io.ReaderAt, _ int64) (hfsc.Probe, error) {
	head := make([]byte, 12)
	n, _ := staged.ReadAt(head, 0)
	var w, h int
	if n == 12 {
		_, _ = fmt.Sscanf(string(head), "W%05dH%05d", &w, &h)
	}
	return hfsc.Probe{MediaType: declared, Width: w, Height: h}, nil
}

func imageOf(size, w, h int) []byte {
	b := bytes.Repeat([]byte{0x5a}, size)
	copy(b, fmt.Sprintf("W%05dH%05d", w, h))
	return b
}

// standalone is a server that serves its own store: RegisterTools with a
// Store, and a producing tool that delivers what the test hands it.
type standaloneFixture struct {
	store  *hfsc.Store
	server *mcp.Server
	next   func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error)
	mu     sync.Mutex
}

func newStandalone(t *testing.T, so storeOpts, opts Options) *standaloneFixture {
	t.Helper()
	f := &standaloneFixture{store: newStore(t, so), server: newServer(t, nil)}
	opts.Store = f.store
	if opts.Authority == "" {
		opts.Authority = testAuthority
	}
	mustf(t, RegisterTools(f.server, f.store, opts), "RegisterTools")
	producerTool(t, f.server, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		f.mu.Lock()
		run := f.next
		f.mu.Unlock()
		return run(ctx, req)
	})
	return f
}

func (f *standaloneFixture) deliver(t *testing.T, cs *mcp.ClientSession, data []byte, sp hfsc.IngestSpec, d DeliveryPolicy) toolResult {
	t.Helper()
	f.mu.Lock()
	f.next = func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(data), sp, d)
	}
	f.mu.Unlock()
	res, err := cs.CallTool(deadline(t), "produce", nil)
	mustf(t, err, "produce")
	return toolOf(t, res)
}

type gotLinkMeta struct {
	Digest    string   `json:"digest"`
	Class     string   `json:"class"`
	ExpiresAt string   `json:"expiresAt"`
	ReadMax   int64    `json:"readMax"`
	PartSize  int64    `json:"partSize"`
	Manifest  string   `json:"manifest"`
	Exports   []string `json:"exports"`
}

func metaOfLink(t *testing.T, link toolBlock) gotLinkMeta {
	t.Helper()
	var m gotLinkMeta
	if err := json.Unmarshal(link.Meta[metaKey], &m); err != nil {
		t.Fatalf("FAIL link _meta: %v (%s)", err, link.Meta[metaKey])
	}
	return m
}

var uriShape = regexp.MustCompile(`^mcp://([a-z0-9.-]+)/hfsc/([0-9a-f]{32})$`)

// TestLinkShape (rows M1, F7): the initial result is mcp.ResourceLinkResult's
// link and summary, with section 10's members and A.4's _meta; a brokered
// link uses the receipt's URI, ReadMax and part size, never local settings.
func TestLinkShape(t *testing.T) {
	f := newStandalone(t, storeOpts{}, Options{})
	cs := connect(t, f.server, nil, nil, nil)
	data := randomBytes(2000)
	res := f.deliver(t, cs, data, spec("pic.png", "image/png", "aud-a"), DeliveryPolicy{Mode: ModeLink})
	if len(res.Content) != 2 || res.Content[1].Type != "text" {
		t.Fatalf("FAIL %d blocks, want a resource_link and its text summary", len(res.Content))
	}
	link := linkOf(t, "standalone", res)
	if !uriShape.MatchString(link.URI) || !strings.HasPrefix(link.URI, "mcp://"+testAuthority+"/") {
		t.Errorf("FAIL uri %q", link.URI)
	}
	if link.Name != "pic.png" || link.Title != "Image" || link.MIMEType != "image/png" || link.Size == nil || *link.Size != 2000 {
		t.Errorf("FAIL name %q title %q mimeType %q size %v", link.Name, link.Title, link.MIMEType, link.Size)
	}
	if !strings.HasPrefix(link.Desc, "Image, 2,000 bytes, available until ") || !strings.Contains(link.Desc, "hfsc_export") ||
		strings.Contains(link.Desc, "file://") || strings.ContainsAny(link.Desc, `\`) {
		t.Errorf("FAIL description %q", link.Desc)
	}
	var annot struct {
		Audience     []string `json:"audience"`
		Priority     float64  `json:"priority"`
		LastModified string   `json:"lastModified"`
	}
	if err := json.Unmarshal(link.Annot, &annot); err != nil || strings.Join(annot.Audience, ",") != "user,assistant" ||
		annot.Priority != 0.5 || annot.LastModified == "" {
		t.Errorf("FAIL annotations %s", link.Annot)
	}
	sum := sha256.Sum256(data)
	m := metaOfLink(t, link)
	want := gotLinkMeta{Digest: "sha256:" + hex.EncodeToString(sum[:]), Class: "image", ReadMax: 3_096_576, PartSize: 2_097_152,
		Manifest: link.URI + "/manifest", Exports: []string{"image"}, ExpiresAt: m.ExpiresAt}
	if fmt.Sprint(m) != fmt.Sprint(want) {
		t.Errorf("FAIL link _meta %+v, want %+v", m, want)
	}
	if _, err := time.Parse(time.RFC3339, m.ExpiresAt); err != nil || !strings.HasSuffix(m.ExpiresAt, "Z") {
		t.Errorf("FAIL expiresAt %q", m.ExpiresAt)
	}

	// Brokered: the broker's frame is 1 MiB, the child's the 4 MiB default.
	b := startBroker(t, newStore(t, storeOpts{frame: oneMiB}), oneMiB, nil)
	child := newServer(t, nil)
	mustf(t, Live(child, Options{Authority: "hfsc-child", BrokerEndpoint: b.endpoint}), "Live")
	producerTool(t, child, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(data), spec("pic.png", "image/png", ""), DeliveryPolicy{Mode: ModeLink})
	})
	_, g := b.grantMeta(t, "aud-a")
	ccs := connect(t, child, nil, nil, nil)
	cres, err := ccs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
		Meta: p.RequestMetaObject{Additional: grantAdditional(g)}})
	mustf(t, err, "brokered produce")
	blink := linkOf(t, "brokered", toolOf(t, cres))
	bm := metaOfLink(t, blink)
	if !strings.HasPrefix(blink.URI, "mcp://"+brokerAuthority+"/hfsc/") || bm.Manifest != blink.URI+"/manifest" {
		t.Errorf("FAIL brokered link %q manifest %q: not the receipt's URI", blink.URI, bm.Manifest)
	}
	if bm.ReadMax != wantReadMax(oneMiB) || bm.PartSize != wantPartSize(oneMiB) {
		t.Errorf("FAIL brokered readMax %d partSize %d, want the receipt's %d and %d", bm.ReadMax, bm.PartSize,
			wantReadMax(oneMiB), wantPartSize(oneMiB))
	}

	// Link itself takes everything from the receipt.
	id := hfsc.PublicationID(strings.Repeat("0a", 16))
	r := &hfsc.Receipt{URI: "mcp://elsewhere/hfsc/" + string(id), ReadMax: 1234, PartSize: 65536,
		Publication: hfsc.Publication{ID: id, Descriptor: hfsc.Descriptor{MediaType: "text/plain", Digest: hfsc.Digest("sha256:" + hex.EncodeToString(sum[:])),
			Size: 10, Name: "a.txt", Class: hfsc.ClassText, ExpiresAt: time.Now().Add(time.Hour)}}}
	l, err := Link(r)
	mustf(t, err, "Link")
	if l.URI != r.URI {
		t.Errorf("FAIL Link uri %q, want the receipt's %q", l.URI, r.URI)
	}
	body, _ := json.Marshal(l)
	if !bytes.Contains(body, []byte(`"readMax":1234`)) || !bytes.Contains(body, []byte(`"manifest":"mcp://elsewhere/hfsc/`)) {
		t.Errorf("FAIL Link _meta %s", body)
	}
	if _, err := Link(&hfsc.Receipt{}); err == nil {
		t.Error("FAIL Link of a receipt with no URI returned no error")
	}
}

// TestDeliverAutoThresholds (rows M8, F7): Auto inlines the original only
// within the class InlineMax and, for an image, the inline long-edge limit;
// otherwise it links. Video and audio always link. The inline image is an
// mcp.ImageResult.
func TestDeliverAutoThresholds(t *testing.T) {
	f := newStandalone(t, storeOpts{validator: dimValidator{}}, Options{})
	cs := connect(t, f.server, nil, nil, nil)
	cases := []struct {
		name      string
		data      []byte
		mediaType string
		inline    string // "image", "text", or "" for a link
	}{
		{"image at 1 MiB and edge 1,568", imageOf(oneMiB, 1568, 10), "image/png", "image"},
		{"image one byte over 1 MiB", imageOf(oneMiB+1, 100, 100), "image/png", ""},
		{"image of edge 1,569", imageOf(1000, 1569, 10), "image/png", ""},
		{"image of height 1,569", imageOf(1000, 10, 1569), "image/png", ""},
		{"text at 16 KiB", textSource(16 << 10), "text/plain", "text"},
		{"text one byte over 16 KiB", textSource(16<<10 + 1), "text/plain", ""},
		{"small video", randomBytes(1000), "video/mp4", ""},
		{"small audio", randomBytes(1000), "audio/mpeg", ""},
	}
	for _, c := range cases {
		res := f.deliver(t, cs, c.data, spec("obj", c.mediaType, ""), DeliveryPolicy{Mode: ModeAuto})
		if res.IsError {
			t.Errorf("FAIL %s: isError %s", c.name, errText(res))
			continue
		}
		switch c.inline {
		case "":
			if !hasLink(res) {
				t.Errorf("FAIL %s: inlined, want a link", c.name)
			}
		case "image":
			if len(res.Content) != 1 || res.Content[0].Type != "image" || res.Content[0].MIMEType != c.mediaType {
				t.Errorf("FAIL %s: want one image block", c.name)
				continue
			}
			got, err := decodeB64(res.Content[0].Data)
			if err != nil || !bytes.Equal(got, c.data) {
				t.Errorf("FAIL %s: inline bytes differ", c.name)
			}
		case "text":
			if len(res.Content) != 1 || res.Content[0].Type != "text" || res.Content[0].Text != string(c.data) {
				t.Errorf("FAIL %s: want the text inline", c.name)
			}
		}
	}
}

// TestDeliverSendsProgress (row M12): while a transfer runs, Deliver sends
// progress notifications carrying the request's progressToken; a request
// with no token gets none.
func TestDeliverSendsProgress(t *testing.T) {
	f := newStandalone(t, storeOpts{}, Options{})
	var mu sync.Mutex
	var got []*p.ProgressNotificationParams
	cs := connect(t, f.server, nil, nil, &mcp.ClientOptions{Progress: func(_ context.Context, n *p.ProgressNotificationParams) {
		mu.Lock()
		got = append(got, n)
		mu.Unlock()
	}})
	data := randomBytes(3 * oneMiB)
	f.next = func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(data), spec("big.bin", "application/octet-stream", ""), DeliveryPolicy{Mode: ModeLink})
	}
	token, err := p.ProgressTokenFromString("hfsc-progress")
	mustf(t, err, "token")
	res, err := cs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
		Meta: p.RequestMetaObject{ProgressToken: p.Present(token)}})
	mustf(t, err, "produce")
	linkOf(t, "with a token", toolOf(t, res))
	mu.Lock()
	seen := got
	got = nil
	mu.Unlock()
	if len(seen) == 0 {
		t.Fatal("FAIL no progress notification for a request with a progressToken")
	}
	last := 0.0
	for _, n := range seen {
		if fmt.Sprint(n.ProgressToken) != "hfsc-progress" || n.Progress < last {
			t.Errorf("FAIL progress %+v after %v", n, last)
		}
		last = n.Progress
	}
	if last != float64(len(data)) {
		t.Errorf("FAIL last progress %v, want %d", last, len(data))
	}
	if _, err := cs.CallTool(deadline(t), "produce", nil); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 0 {
		t.Errorf("FAIL %d progress notifications for a request without a token", len(got))
	}
}

// gatedSource gives one chunk, then blocks until released, then ends.
type gatedSource struct {
	first   []byte
	started chan struct{}
	release chan struct{}
	stage   int
}

func (g *gatedSource) Read(b []byte) (int, error) {
	switch g.stage {
	case 0:
		g.stage = 1
		close(g.started)
		return copy(b, g.first), nil
	case 1:
		<-g.release
		g.stage = 2
		return copy(b, g.first), nil
	}
	return 0, io.EOF
}

// TestHostCancelAbortsUpload (row M13): a host that cancels the tool call
// cancels the upload: it is aborted, and no object, publication or link is
// left, even when the source would have gone on to finish.
func TestHostCancelAbortsUpload(t *testing.T) {
	f := newStandalone(t, storeOpts{}, Options{})
	cs := connect(t, f.server, nil, nil, nil)
	src := &gatedSource{first: textSource(64 << 10), started: make(chan struct{}), release: make(chan struct{})}
	cancelled := make(chan struct{})
	returned := make(chan *p.CallToolResult, 1)
	f.next = func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		context.AfterFunc(ctx, func() { close(cancelled) })
		res, err := Deliver(ctx, req, src, spec("c.txt", "text/plain", ""), DeliveryPolicy{Mode: ModeLink})
		returned <- res
		return res, err
	}
	ctx, cancel := context.WithCancel(deadline(t))
	go func() { _, _ = cs.CallTool(ctx, "produce", nil) }()
	// Each wait is bounded by a 30 s hang detector, not a timing measure: a
	// cancel that never reaches the handler FAILs M13 instead of hanging the
	// test binary (0044 PLAN, P5 pass 6). The source is released before a
	// FAIL, so the handler and the session can end.
	var res *p.CallToolResult
	select {
	case <-src.started:
		cancel()
		select {
		case <-cancelled:
		case <-time.After(30 * time.Second):
			close(src.release)
			t.Fatal("FAIL the host's cancel did not reach the tool handler within 30 s")
		}
		close(src.release)
		select {
		case res = <-returned:
		case <-time.After(30 * time.Second):
			t.Fatal("FAIL Deliver did not return within 30 s of the cancel")
		}
	case res = <-returned:
		cancel()
		t.Fatalf("FAIL Deliver returned without reading the source: %+v", res)
	case <-time.After(30 * time.Second):
		cancel()
		close(src.release)
		t.Fatal("FAIL Deliver neither read its source nor returned within 30 s")
	}
	if res != nil && hasLink(toolOf(t, res)) {
		t.Error("FAIL a cancelled call produced a link")
	}
	u := f.store.Usage()
	if u.Objects != 0 || u.Publications != 0 || u.Staging != 0 || u.Uploads != 0 {
		t.Errorf("FAIL after the cancel: %d objects, %d publications, %d staging bytes, %d uploads", u.Objects, u.Publications,
			u.Staging, u.Uploads)
	}
}

// TestOwnedNoGrantNoLocalLink (row M14): a child under a broker that receives
// no grant never links to its own store: it inlines within InlineMax, or
// answers isError.
func TestOwnedNoGrantNoLocalLink(t *testing.T) {
	own := newStore(t, storeOpts{validator: dimValidator{}})
	server := newServer(t, nil)
	mustf(t, Live(server, Options{Authority: testAuthority, BrokerEndpoint: "hfsc-test-endpoint", Store: own}), "Live")
	var next func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error)
	producerTool(t, server, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return next(ctx, req)
	})
	cs := connect(t, server, nil, nil, nil)
	call := func(data []byte, mediaType string, d DeliveryPolicy) toolResult {
		next = func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
			return Deliver(ctx, req, bytes.NewReader(data), spec("o", mediaType, ""), d)
		}
		res, err := cs.CallTool(deadline(t), "produce", nil)
		mustf(t, err, "produce")
		return toolOf(t, res)
	}
	for _, c := range []struct {
		name string
		res  toolResult
	}{
		{"image over InlineMax, Auto", call(imageOf(2*oneMiB, 10, 10), "image/png", DeliveryPolicy{Mode: ModeAuto})},
		{"text, Link", call(textSource(100), "text/plain", DeliveryPolicy{Mode: ModeLink})},
		{"video, Auto", call(randomBytes(1000), "video/mp4", DeliveryPolicy{Mode: ModeAuto})},
	} {
		if hasLink(c.res) || !c.res.IsError {
			t.Errorf("FAIL %s: link %v isError %v, want isError and no link", c.name, hasLink(c.res), c.res.IsError)
		}
	}
	small := call(textSource(100), "text/plain", DeliveryPolicy{Mode: ModeAuto})
	if small.IsError || len(small.Content) != 1 || small.Content[0].Text != string(textSource(100)) {
		t.Errorf("FAIL small text within InlineMax: isError %v, want it inline", small.IsError)
	}

	// A host that runs Owned() with no endpoint gives Live no Store (row G60: nil means none, row M14): every
	// delivery is an isError, never a link.
	bare := newServer(t, nil)
	mustf(t, Live(bare, Options{Authority: testAuthority}), "Live")
	producerTool(t, bare, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(textSource(100)), spec("o", "text/plain", ""), DeliveryPolicy{Mode: ModeLink})
	})
	res, err := connect(t, bare, nil, nil, nil).CallTool(deadline(t), "produce", nil)
	mustf(t, err, "produce")
	if tr := toolOf(t, res); hasLink(tr) || !tr.IsError {
		t.Errorf("FAIL no Store: link %v isError %v, want isError and no link", hasLink(tr), tr.IsError)
	}
}

// TestStandaloneDeliverLinksAboveInlineMax (row P5): a standalone server
// inlines within InlineMax and the pixel limit, and above them links to its
// own store, whose resources it serves itself; the publication is for the
// reader's principal, so the link reads back (A6).
func TestStandaloneDeliverLinksAboveInlineMax(t *testing.T) {
	f := newStandalone(t, storeOpts{validator: dimValidator{}}, Options{Audience: "local-scope"})
	cs := connect(t, f.server, nil, nil, nil)
	small := f.deliver(t, cs, imageOf(50_000, 200, 200), spec("s.png", "image/png", ""), DeliveryPolicy{})
	if len(small.Content) != 1 || small.Content[0].Type != "image" {
		t.Errorf("FAIL an image within InlineMax was not inlined")
	}
	data := imageOf(oneMiB+10, 200, 200)
	big := f.deliver(t, cs, data, spec("b.png", "image/png", ""), DeliveryPolicy{})
	link := linkOf(t, "an image above InlineMax", big)
	if !strings.HasPrefix(link.URI, "mcp://"+testAuthority+"/hfsc/") {
		t.Errorf("FAIL link %q is not the server's own", link.URI)
	}
	// The publication is for the reader's principal (builder's call 4). An
	// empty audience would read back too, since row G65 makes it unrestricted,
	// so the audience is checked where the store keeps it.
	d, err := f.store.Stat(deadline(t), hfsc.PublicationID(strings.TrimPrefix(link.URI, "mcp://"+testAuthority+"/hfsc/")))
	mustf(t, err, "Stat the own store's publication")
	if d.Audience != "local-scope" {
		t.Errorf("FAIL the own store's publication has audience %q, want the reader's principal %q", d.Audience, "local-scope")
	}
	read, err := cs.ReadResource(deadline(t), link.URI)
	mustf(t, err, "read the link")
	body, _ := json.Marshal(read)
	var rr readResult
	mustf(t, json.Unmarshal(body, &rr), "decode")
	if len(rr.Contents) != 1 || !bytes.Equal(blobOf(t, "own read", rr.Contents[0]), data) {
		t.Error("FAIL the own store's read differs")
	}
}

// TestPublicationURIOpaque (row P6): two deliveries of the same bytes get two
// opaque URIs over one stored object; the digest is carried in _meta only.
func TestPublicationURIOpaque(t *testing.T) {
	f := newStandalone(t, storeOpts{}, Options{})
	cs := connect(t, f.server, nil, nil, nil)
	data := randomBytes(5000)
	sum := sha256.Sum256(data)
	hexSum := hex.EncodeToString(sum[:])
	var uris []string
	for i := 0; i < 2; i++ {
		link := linkOf(t, "delivery", f.deliver(t, cs, data, spec("same.bin", "application/octet-stream", ""), DeliveryPolicy{Mode: ModeLink}))
		if !uriShape.MatchString(link.URI) || strings.Contains(link.URI, hexSum[:32]) || strings.Contains(link.URI, hexSum[32:]) {
			t.Errorf("FAIL uri %q is not an opaque publication ID", link.URI)
		}
		if metaOfLink(t, link).Digest != "sha256:"+hexSum {
			t.Errorf("FAIL _meta digest")
		}
		uris = append(uris, link.URI)
	}
	if uris[0] == uris[1] {
		t.Errorf("FAIL two deliveries share one URI %q", uris[0])
	}
	if u := f.store.Usage(); u.Objects != 1 || u.Publications != 2 {
		t.Errorf("FAIL %d objects and %d publications, want 1 and 2", u.Objects, u.Publications)
	}
}
