package hfscmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// stubDeriver is a test Deriver for images, since newStore has none and the
// test images are not real (imageOf): it lists section 10's three views, and
// its view is a PNG-typed object of size bytes (2,000 when 0) that begins with
// the preset's name. fit-1568 fails with ErrTooLarge, as a view over the pixel
// bound does (row X9). A non-nil hold blocks fit-512 until it is closed, after
// a send on entered.
type stubDeriver struct {
	size    int
	entered chan struct{}
	hold    chan struct{}
}

func (d *stubDeriver) Presets(class hfsc.MediaClass) []string {
	if class == hfsc.ClassImage {
		return []string{"fit-512", "fit-1024", "fit-1568"}
	}
	return nil
}

func (d *stubDeriver) Derive(_ context.Context, _ hfsc.Object, preset string) (io.ReadCloser, hfsc.IngestSpec, error) {
	if preset == "fit-1568" {
		return nil, hfsc.IngestSpec{}, hfsc.ErrTooLarge
	}
	if d.hold != nil && preset == "fit-512" {
		d.entered <- struct{}{}
		<-d.hold
	}
	return io.NopCloser(bytes.NewReader(d.view(preset))), hfsc.IngestSpec{MediaType: "image/png"}, nil
}

func (d *stubDeriver) view(preset string) []byte {
	n := d.size
	if n == 0 {
		n = 2000
	}
	b := bytes.Repeat([]byte{'v'}, n)
	copy(b, preset)
	return b
}

type exportOut struct {
	Descriptor struct {
		Digest      string `json:"digest"`
		DerivedFrom string `json:"derivedFrom"`
		Size        int64  `json:"size"`
	} `json:"descriptor"`
}

// TestExportView (row G71): hfsc_export with a view opens the view into its
// own variable, so a refused open is an isError and never a panic. A view in
// the serving store returns its image; a view asked for under one audience's
// publication succeeds while another audience's publication of the same bytes
// expires later (row G67); a busy view open, a Derive failure, no serving
// Store and a non-image object are each an isError naming why.
func TestExportView(t *testing.T) {
	d := &stubDeriver{}
	s := serve(t, 4<<20, storeOpts{derivers: []hfsc.Deriver{d}, leases: 2}, Options{})
	export := func(uri, mode, view string) toolResult {
		t.Helper()
		return decodeTool(t, "hfsc_export", s.raw.tool(t, "hfsc_export", map[string]any{"uri": uri, "mode": mode, "view": view}, ""))
	}
	wantView := func(leg string, res toolResult, src *hfsc.Receipt, preset string) {
		t.Helper()
		if res.IsError || len(res.Content) != 1 || res.Content[0].Type != "image" || res.Content[0].MIMEType != "image/png" {
			t.Errorf("FAIL %s: isError %v %q, %d blocks; want the view's image", leg, res.IsError, errText(res), len(res.Content))
			return
		}
		if got, err := decodeB64(res.Content[0].Data); err != nil || !bytes.Equal(got, d.view(preset)) {
			t.Errorf("FAIL %s: the image is not the %s view", leg, preset)
		}
		var out exportOut
		if err := json.Unmarshal(res.StructuredContent, &out); err != nil || out.Descriptor.DerivedFrom != string(src.Publication.Descriptor.Digest) {
			t.Errorf("FAIL %s: descriptor %s, want derivedFrom %s", leg, res.StructuredContent, src.Publication.Descriptor.Digest)
		}
	}

	// A view in the serving store.
	r, uri := s.put(t, randomBytes(5000), "image/png")
	wantView("success", export(uri, "image", "fit-512"), r, "fit-512")

	// A view asked for under aud-a's publication while aud-b's publication of
	// the same bytes expires later: the view is aud-a's (G67), so it reads.
	img := randomBytes(6000)
	ra, urib := s.put(t, img, "image/png")
	other := spec("obj", "image/png", "aud-b")
	other.TTL = 3 * time.Hour
	put(t, s.store, img, other)
	wantView("a foreign audience's later publication", export(urib, "image", "fit-512"), ra, "fit-512")

	// A busy lease on the view's open: the view is cached by a first export,
	// and a lease held elsewhere leaves this audience no lease for the view
	// while the tool holds its source.
	rb, uric := s.put(t, randomBytes(7000), "image/png")
	wantView("the first export of fit-1024", export(uric, "image", "fit-1024"), rb, "fit-1024")
	held, err := s.store.Open(deadline(t), rb.Publication.ID)
	mustf(t, err, "hold a lease")
	res := export(uric, "image", "fit-1024")
	if !res.IsError || !strings.Contains(errText(res), "busy") {
		t.Errorf("FAIL busy view open: isError %v %q, want an isError naming busy", res.IsError, errText(res))
	}
	mustf(t, held.Close(), "release the lease")

	// Derive fails (the stub's fit-1568, as a view over the pixel bound).
	if res := export(uri, "image", "fit-1568"); !res.IsError || !strings.Contains(errText(res), "too_large") {
		t.Errorf("FAIL Derive failure: isError %v %q, want an isError naming too_large", res.IsError, errText(res))
	}

	// A non-image object.
	_, aud := s.put(t, randomBytes(3000), "audio/mpeg")
	if res := export(aud, "audio", "fit-512"); !res.IsError || !strings.Contains(errText(res), "views are made only for images") {
		t.Errorf("FAIL a non-image view: isError %v %q", res.IsError, errText(res))
	}

	// No serving Store: RegisterTools over the store as an opener only.
	store := newStore(t, storeOpts{derivers: []hfsc.Deriver{d}})
	server := newServer(t, nil)
	mustf(t, RegisterTools(server, store, Options{Authority: testAuthority, Audience: "aud-a"}), "RegisterTools")
	rc := rawServer(t, server)
	rn := put(t, store, randomBytes(5000), spec("obj", "image/png", "aud-a"))
	res = decodeTool(t, "no Store", rc.tool(t, "hfsc_export", map[string]any{"uri": objURI(testAuthority, rn.Publication.ID),
		"mode": "image", "view": "fit-512"}, ""))
	if !res.IsError || !strings.Contains(errText(res), "views are made only for images in the serving store") {
		t.Errorf("FAIL no Store: isError %v %q", res.IsError, errText(res))
	}
}

// TestDeliverPreview (row G68): Preview adds the own store's fit-512 view after
// the link; a preview that cannot be made (no deriver, ErrBusy, a result over
// the frame) is a text note naming why, never an isError, and the link stands;
// on the broker route no preview is made.
func TestDeliverPreview(t *testing.T) {
	linkThenNote := func(leg string, res toolResult, reason string) {
		t.Helper()
		if res.IsError || !hasLink(res) || len(res.Content) != 3 || res.Content[2].Type != "text" ||
			res.Content[2].Text != "preview unavailable: "+reason {
			t.Errorf("FAIL %s: isError %v, link %v, blocks %d (%q); want the link, its summary and %q", leg, res.IsError,
				hasLink(res), len(res.Content), errText(res), "preview unavailable: "+reason)
		}
	}
	preview := DeliveryPolicy{Mode: ModeLink, Preview: true}

	// Success, then a held derivation: ErrBusy.
	d := &stubDeriver{}
	f := newStandalone(t, storeOpts{derivers: []hfsc.Deriver{d}}, Options{})
	cs := connect(t, f.server, nil, nil, nil)
	res := f.deliver(t, cs, randomBytes(5000), spec("p.png", "image/png", ""), preview)
	if res.IsError || !hasLink(res) || len(res.Content) != 3 || res.Content[2].Type != "image" || res.Content[2].MIMEType != "image/png" {
		t.Fatalf("FAIL success: isError %v, link %v, %d blocks; want the link, its summary and the preview image", res.IsError,
			hasLink(res), len(res.Content))
	}
	if got, err := decodeB64(res.Content[2].Data); err != nil || !bytes.Equal(got, d.view("fit-512")) {
		t.Error("FAIL success: the preview is not the fit-512 view")
	}
	other := put(t, f.store, randomBytes(4000), spec("o.png", "image/png", ""))
	d.entered, d.hold = make(chan struct{}, 1), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := f.store.Derive(context.Background(), other.Publication.ID, "fit-512", hfsc.PublishSpec{})
		done <- err
	}()
	select {
	case <-d.entered:
	case <-time.After(30 * time.Second): // a hang detector, not a timing measure
		close(d.hold)
		t.Fatal("FAIL the held derivation never reached the deriver")
	}
	linkThenNote("ErrBusy", f.deliver(t, cs, randomBytes(5100), spec("b.png", "image/png", ""), preview), "busy")
	close(d.hold)
	select {
	case err := <-done:
		mustf(t, err, "the held derivation")
	case <-time.After(30 * time.Second): // a hang detector, not a timing measure
		t.Fatal("FAIL the held derivation did not return within 30 s of its release")
	}

	// No deriver.
	nd := newStandalone(t, storeOpts{}, Options{})
	ncs := connect(t, nd.server, nil, nil, nil)
	res = nd.deliver(t, ncs, randomBytes(5000), spec("n.png", "image/png", ""), preview)
	if res.IsError || !hasLink(res) || len(res.Content) != 3 || !strings.HasPrefix(res.Content[2].Text, "preview unavailable: ") {
		t.Errorf("FAIL no deriver: isError %v, link %v, %d blocks %q", res.IsError, hasLink(res), len(res.Content), errText(res))
	}

	// A view of exactly readMax bytes: within the read budget, but its result
	// is over the frame once encoded.
	big := &stubDeriver{size: int(wantReadMax(oneMiB))}
	bf := newStandalone(t, storeOpts{frame: oneMiB, derivers: []hfsc.Deriver{big}}, Options{FrameBytes: oneMiB})
	bcs := connect(t, bf.server, nil, nil, nil)
	linkThenNote("a view over the frame", bf.deliver(t, bcs, randomBytes(5000), spec("t.png", "image/png", ""), preview), "too_large")

	// The broker route: a child with its own Store and a grant makes none.
	b := startBroker(t, newStore(t, storeOpts{}), 0, nil)
	own := newStore(t, storeOpts{derivers: []hfsc.Deriver{&stubDeriver{}}})
	child := newServer(t, nil)
	mustf(t, Live(child, Options{Authority: "hfsc-child", BrokerEndpoint: b.endpoint, Store: own}), "Live")
	data := randomBytes(5000)
	producerTool(t, child, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(data), spec("c.png", "image/png", ""), preview)
	})
	_, g := b.grantMeta(t, "aud-a")
	cres, err := connect(t, child, nil, nil, nil).CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
		Meta: p.RequestMetaObject{Additional: grantAdditional(g)}})
	mustf(t, err, "brokered produce")
	tr := toolOf(t, cres)
	if tr.IsError || !hasLink(tr) || len(tr.Content) != 2 {
		t.Errorf("FAIL broker route: isError %v, link %v, %d blocks (%q); want the link and its summary only", tr.IsError,
			hasLink(tr), len(tr.Content), errText(tr))
	}
}
