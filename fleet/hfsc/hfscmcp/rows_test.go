package hfscmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// TestDeliverInline (row M8, record pass 28): Inline inlines a text, JSON or
// image object within readMax whatever the class InlineMax; over readMax, with
// no inline form, or when the read-back fails it is an isError and never a
// link; video links under every mode. Auto delivers as a link when its
// read-back or inline form fails.
func TestDeliverInline(t *testing.T) {
	f := newStandalone(t, storeOpts{validator: dimValidator{}, leases: 1}, Options{Audience: "aud-i"})
	cs := connect(t, f.server, nil, nil, nil)
	inline := DeliveryPolicy{Mode: ModeInline}
	img := imageOf(2*oneMiB, 100, 100)
	res := f.deliver(t, cs, img, spec("big.png", "image/png", ""), inline)
	if res.IsError || len(res.Content) != 1 || res.Content[0].Type != "image" {
		t.Errorf("FAIL Inline, an image over InlineMax: isError %v %q, %d blocks; want it inline", res.IsError, errText(res), len(res.Content))
	} else if got, err := decodeB64(res.Content[0].Data); err != nil || !bytes.Equal(got, img) {
		t.Error("FAIL Inline, an image over InlineMax: the inline bytes differ")
	}
	text := textSource(20_000)
	if res := f.deliver(t, cs, text, spec("t.txt", "text/plain", ""), inline); res.IsError || len(res.Content) != 1 ||
		res.Content[0].Text != string(text) {
		t.Errorf("FAIL Inline, a text over InlineMax: isError %v, %d blocks; want it inline", res.IsError, len(res.Content))
	}
	refused := []struct {
		name, mediaType, reason string
		data                    []byte
	}{
		{"an image over readMax", "image/png", "over the inline budget", imageOf(int(wantReadMax(4<<20))+1, 100, 100)},
		{"a document", "application/pdf", "no inline form for a document", []byte("%PDF-1.7 small")},
		{"a binary", "application/octet-stream", "no inline form for a binary", randomBytes(100)},
		{"a text that is not UTF-8", "text/plain", "the text has no inline form", []byte{'a', 0xff, 0xfe, 'b'}},
		{"an empty image", "image/png", "no inline image form", nil},
	}
	for _, c := range refused {
		res := f.deliver(t, cs, c.data, spec("r", c.mediaType, ""), inline)
		if !res.IsError || hasLink(res) || !strings.Contains(errText(res), c.reason) {
			t.Errorf("FAIL Inline, %s: isError %v, link %v, %q; want an isError naming %q and no link", c.name, res.IsError,
				hasLink(res), errText(res), c.reason)
		}
	}
	if res := f.deliver(t, cs, randomBytes(1000), spec("v.mp4", "video/mp4", ""), inline); res.IsError || !hasLink(res) {
		t.Errorf("FAIL Inline, a video: isError %v, link %v; want a link (video always links)", res.IsError, hasLink(res))
	}
	if res := f.deliver(t, cs, randomBytes(1000), spec("a.mp3", "audio/mpeg", ""), inline); res.IsError || !hasLink(res) {
		t.Errorf("FAIL Inline, an audio: isError %v %q, link %v; want a link (audio always links, row G77)", res.IsError,
			errText(res), hasLink(res))
	}
	if res := f.deliver(t, cs, []byte{'a', 0xff, 'b'}, spec("u.txt", "text/plain", ""), DeliveryPolicy{Mode: ModeAuto}); res.IsError ||
		!hasLink(res) {
		t.Errorf("FAIL Auto, a text within InlineMax that is not UTF-8: isError %v %q, link %v; want a link", res.IsError,
			errText(res), hasLink(res))
	}

	// A busy lease refuses the read-back: one lease per audience, held here.
	other := put(t, f.store, textSource(10), spec("h.txt", "text/plain", "aud-i"))
	held, err := f.store.Open(deadline(t), other.Publication.ID)
	mustf(t, err, "hold the audience's lease")
	defer func() { _ = held.Close() }()
	if res := f.deliver(t, cs, textSource(100), spec("a.txt", "text/plain", ""), DeliveryPolicy{Mode: ModeAuto}); res.IsError || !hasLink(res) {
		t.Errorf("FAIL Auto, a busy read-back: isError %v %q, link %v; want a link", res.IsError, errText(res), hasLink(res))
	}
	if res := f.deliver(t, cs, textSource(100), spec("i.txt", "text/plain", ""), inline); !res.IsError || hasLink(res) ||
		!strings.Contains(errText(res), "busy") {
		t.Errorf("FAIL Inline, a busy read-back: isError %v %q, link %v; want an isError naming busy", res.IsError, errText(res),
			hasLink(res))
	}
}

// malformedGrants are grant values the broker never sends (row G69).
func malformedGrants(t *testing.T, b *testBroker) map[string]jsontext.Value {
	t.Helper()
	_, g := b.grantMeta(t, "aud-a")
	return map[string]jsontext.Value{
		"a number for the secret": jsontext.Value(`{"grantId":` + quote(g.ID) + `,"secret":5,"expiresAt":` +
			quote(g.ExpiresAt.UTC().Format(time.RFC3339)) + `}`),
		"no grantId": jsontext.Value(`{"secret":` + quote(g.Secret) + `,"expiresAt":` + quote(g.ExpiresAt.UTC().Format(time.RFC3339)) + `}`),
		"an expiresAt that does not parse": jsontext.Value(`{"grantId":` + quote(g.ID) + `,"secret":` + quote(g.Secret) +
			`,"expiresAt":"tomorrow"}`),
	}
}

// TestMalformedGrantRefused (rows G69, A8, A11): under a broker endpoint a grant
// that is present but malformed is an isError: no dial, no inline bytes,
// nothing stored; IngesterFor errors. With no endpoint it is ignored.
func TestMalformedGrantRefused(t *testing.T) {
	b := startBroker(t, newStore(t, storeOpts{}), 0, nil)
	own := newStore(t, storeOpts{})
	server := newServer(t, nil)
	mustf(t, Live(server, Options{Authority: testAuthority, BrokerEndpoint: b.endpoint, Store: own}), "Live")
	var mu sync.Mutex
	var ingErr error
	producerTool(t, server, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		_, release, err := IngesterFor(ctx)
		if release != nil {
			_ = release()
		}
		mu.Lock()
		ingErr = err
		mu.Unlock()
		return Deliver(ctx, req, bytes.NewReader(textSource(100)), spec("a.txt", "text/plain", ""), DeliveryPolicy{Mode: ModeAuto})
	})
	cs := connect(t, server, nil, nil, nil)
	grants := malformedGrants(t, b)
	for name, value := range grants {
		res, err := cs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
			Meta: p.RequestMetaObject{Additional: map[string]jsontext.Value{grantKey: value}}})
		mustf(t, err, "produce")
		tr := toolOf(t, res)
		if !tr.IsError || hasLink(tr) || strings.Contains(errText(tr), "ttttt") {
			t.Errorf("FAIL %s: isError %v, link %v, %q; want an isError with no content", name, tr.IsError, hasLink(tr), errText(tr))
		}
		mu.Lock()
		if ingErr == nil {
			t.Errorf("FAIL %s: IngesterFor returned no error", name)
		}
		mu.Unlock()
	}
	if u := own.Usage(); u.Objects != 0 {
		t.Errorf("FAIL the own store holds %d objects", u.Objects)
	}
	if u := b.store.Usage(); u.Objects != 0 {
		t.Errorf("FAIL the broker's store holds %d objects", u.Objects)
	}

	// With no endpoint every grant is ignored (A11): the own store links.
	alone := newStore(t, storeOpts{})
	standalone := newServer(t, nil)
	mustf(t, RegisterTools(standalone, alone, Options{Authority: testAuthority, Store: alone}), "RegisterTools")
	producerTool(t, standalone, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(textSource(100)), spec("a.txt", "text/plain", ""), DeliveryPolicy{Mode: ModeLink})
	})
	scs := connect(t, standalone, nil, nil, nil)
	for name, value := range grants {
		res, err := scs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
			Meta: p.RequestMetaObject{Additional: map[string]jsontext.Value{grantKey: value}}})
		mustf(t, err, "standalone produce")
		if tr := toolOf(t, res); tr.IsError || !hasLink(tr) {
			t.Errorf("FAIL no endpoint, %s: isError %v %q; want the own store's link", name, tr.IsError, errText(tr))
		}
	}
}

// TestFindSingleScan (row G70): hfsc_find's matches are those of one scan of
// the whole object, as regexp.FindAllIndex gives over its bytes: anchors and
// \b see the real preceding text, and an empty match advances a whole rune.
func TestFindSingleScan(t *testing.T) {
	s := serve(t, 4<<20, storeOpts{}, Options{})
	cases := []struct{ pattern, text string }{
		{`^a`, "aaa\n"},
		{`\Aa`, "aaa"},
		{`(?m)^a`, "a\nba\na"},
		{`\ba`, "a aa ba a"},
		{`\bwörld\b`, "wörld wörlds hellowörld wörld"},
		{`x*`, "éé"},
		{`a*`, "baaab"},
		{`(?m)$`, "a\nbb\n"},
		{`\B`, "ab é"},
		// An unterminated \Q is valid RE2 and quotes to the end of the pattern; the
		// restart's wrapper must not be swallowed by it.
		{`\Qa`, "aaa"},
		{`b\Qa)`, "ba)xba)"},
	}
	for _, c := range cases {
		want := regexp.MustCompile(c.pattern).FindAllIndex([]byte(c.text), -1)
		_, uri := s.put(t, []byte(c.text), "text/plain")
		res := decodeTool(t, c.pattern, s.raw.tool(t, "hfsc_find", map[string]any{"uri": uri, "pattern": c.pattern,
			"max_matches": 100, "context_bytes": 0}, ""))
		var out findOut
		if res.IsError || json.Unmarshal(res.StructuredContent, &out) != nil {
			t.Errorf("FAIL %q over %q: isError %v %q", c.pattern, c.text, res.IsError, errText(res))
			continue
		}
		got := make([][]int, 0, len(out.Matches))
		for _, m := range out.Matches {
			got = append(got, []int{int(m.Offset), int(m.Offset + m.Length)})
		}
		if fmt.Sprint(got) != fmt.Sprint(want) || out.Truncated || out.ScannedBytes != int64(len(c.text)) {
			t.Errorf("FAIL %q over %q: matches %v (truncated %v, scanned %d), want regexp.FindAllIndex's %v", c.pattern, c.text,
				got, out.Truncated, out.ScannedBytes, want)
		}
	}
}

// cancelOpener ends the call's context right after a successful Open, so a
// tool meets the cancellation after its object is open.
type cancelOpener struct {
	hfsc.Opener
	cancel context.CancelFunc
}

func (c cancelOpener) Open(ctx context.Context, id hfsc.PublicationID) (hfsc.Object, error) {
	obj, err := c.Opener.Open(ctx, id)
	c.cancel()
	return obj, err
}

// TestFindEdges (row M11, record pass 28): hfsc_find refuses an image; a call
// whose context ends after the open is an isError "cancelled"; a snippet whose
// window starts inside a rune starts at the next one, valid UTF-8; matches
// over the result budget are an isError "too_large".
func TestFindEdges(t *testing.T) {
	s := serve(t, 4<<20, storeOpts{}, Options{})
	_, img := s.put(t, randomBytes(500), "image/png")
	res := decodeTool(t, "image", s.raw.tool(t, "hfsc_find", map[string]any{"uri": img, "pattern": "a"}, ""))
	if !res.IsError || !strings.Contains(errText(res), "serves text and json objects only") {
		t.Errorf("FAIL an image: isError %v %q", res.IsError, errText(res))
	}
	_, mid := s.put(t, []byte("éneedleé"), "text/plain")
	res = decodeTool(t, "mid-rune", s.raw.tool(t, "hfsc_find", map[string]any{"uri": mid, "pattern": "needle", "context_bytes": 1}, ""))
	var out findOut
	if res.IsError || json.Unmarshal(res.StructuredContent, &out) != nil || len(out.Matches) != 1 ||
		out.Matches[0].Snippet != "needle" || !utf8.ValidString(out.Matches[0].Snippet) {
		t.Errorf("FAIL a window inside a rune: isError %v %q %+v; want the one snippet \"needle\"", res.IsError, errText(res), out)
	}

	// The context ends after the open.
	_, uri := s.put(t, textSource(5000), "text/plain")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sf := &surface{opener: cancelOpener{Opener: s.store, cancel: cancel}, o: Options{Authority: testAuthority, Audience: "aud-a"}}
	got, _, err := sf.find(ctx, nil, findInput{URI: uri, Pattern: "t"})
	if err != nil || got == nil || !toolOf(t, got).IsError || !strings.Contains(errText(toolOf(t, got)), "cancelled") {
		t.Errorf("FAIL a context that ends after the open: %v, %+v; want an isError naming cancelled", err, got)
	}

	// Over the result budget at a small frame.
	const small = 160_000
	sm := serve(t, small, storeOpts{}, Options{})
	hay := bytes.Repeat(append(bytes.Repeat([]byte("x"), 400), "needle"...), 100)
	_, huri := sm.put(t, hay, "text/plain")
	res = decodeTool(t, "over budget", sm.raw.tool(t, "hfsc_find", map[string]any{"uri": huri, "pattern": "needle",
		"max_matches": 100, "context_bytes": 400}, ""))
	if !res.IsError || !strings.Contains(errText(res), "too_large") {
		t.Errorf("FAIL matches over the result budget: isError %v %q", res.IsError, errText(res))
	}
}

// TestToolTargetsAndBusyOpen (rows M9, A6, record pass 28): a tool given a
// manifest or a part URI is an isError "unavailable"; one whose open fails
// other than by absence (a busy lease) names that failure.
func TestToolTargetsAndBusyOpen(t *testing.T) {
	s := serve(t, 4<<20, storeOpts{leases: 1}, Options{})
	r, uri := s.put(t, textSource(100), "text/plain")
	for _, target := range []string{uri + "/manifest", uri + "/parts/0"} {
		res := decodeTool(t, target, s.raw.tool(t, "hfsc_describe", map[string]any{"uri": target}, ""))
		if !res.IsError || errText(res) != "hfsc: unavailable" {
			t.Errorf("FAIL hfsc_describe of %s: isError %v %q; want \"hfsc: unavailable\"", target, res.IsError, errText(res))
		}
	}
	held, err := s.store.Open(deadline(t), r.Publication.ID)
	mustf(t, err, "hold the audience's lease")
	defer func() { _ = held.Close() }()
	res := decodeTool(t, "busy", s.raw.tool(t, "hfsc_describe", map[string]any{"uri": uri}, ""))
	if !res.IsError || !strings.Contains(errText(res), "busy") {
		t.Errorf("FAIL a busy open: isError %v %q; want an isError naming busy", res.IsError, errText(res))
	}
}

// TestURIParseRejects (row M9, record pass 28): an unknown tail and an
// uppercase publication ID are not HFSC URIs; an uppercase ID's read is the
// uniform -32602.
func TestURIParseRejects(t *testing.T) {
	id := strings.Repeat("ab", 16)
	base := objURI(testAuthority, hfsc.PublicationID(id))
	if _, ok := parseURI(testAuthority, base); !ok {
		t.Fatal("FAIL a lowercase object URI does not parse")
	}
	for _, uri := range []string{base + "/other", base + "/manifest/x", base + "/parts", objURI(testAuthority, hfsc.PublicationID(strings.ToUpper(id)))} {
		if tg, ok := parseURI(testAuthority, uri); ok {
			t.Errorf("FAIL %s parses as %+v", uri, tg)
		}
	}
	s := serve(t, 4<<20, storeOpts{}, Options{})
	upper := objURI(testAuthority, hfsc.PublicationID(strings.ToUpper(id)))
	wantResourceError(t, "an uppercase ID", upper, s.raw.read(t, upper))
}

// TestReadToolEdges (row M6, record pass 28): hfsc_read refuses an image; an
// offset inside a rune starts the slice at the next rune; an object that is
// not valid UTF-8 at the offset is an isError.
func TestReadToolEdges(t *testing.T) {
	s := serve(t, 4<<20, storeOpts{}, Options{})
	_, img := s.put(t, randomBytes(500), "image/png")
	if res := decodeTool(t, "image", s.raw.tool(t, "hfsc_read", map[string]any{"uri": img}, "")); !res.IsError ||
		!strings.Contains(errText(res), "serves text and json objects only") {
		t.Errorf("FAIL an image: isError %v %q", res.IsError, errText(res))
	}
	_, uri := s.put(t, []byte("éabc"), "text/plain")
	res := decodeTool(t, "mid-rune", s.raw.tool(t, "hfsc_read", map[string]any{"uri": uri, "offset": 1}, ""))
	var out readOut
	if res.IsError || json.Unmarshal(res.StructuredContent, &out) != nil || len(res.Content) != 1 || res.Content[0].Text != "abc" ||
		out.Offset != 2 || out.NextOffset != 5 || !out.EOF {
		t.Errorf("FAIL an offset inside a rune: isError %v %q %+v; want \"abc\" from offset 2", res.IsError, errText(res), out)
	}
	_, bad := s.put(t, []byte{'a', 0xff, 'b'}, "text/plain")
	if res := decodeTool(t, "invalid", s.raw.tool(t, "hfsc_read", map[string]any{"uri": bad}, "")); !res.IsError ||
		!strings.Contains(errText(res), "not valid UTF-8") {
		t.Errorf("FAIL an object that is not UTF-8: isError %v %q", res.IsError, errText(res))
	}
}

// downloadOnlyValidator marks every object download-only, as row G56's
// unreadable header does.
type downloadOnlyValidator struct{}

func (downloadOnlyValidator) Validate(_ context.Context, _ hfsc.Policy, declared string, _ io.ReaderAt, _ int64) (hfsc.Probe, error) {
	return hfsc.Probe{MediaType: declared, DownloadOnly: true}, nil
}

// TestExportRefusals (rows M7, G56, record pass 28): hfsc_export refuses a mode
// that does not match the object's class, a download-only object, and an
// image within readMax whose encoded result is over the frame.
func TestExportRefusals(t *testing.T) {
	s := serve(t, oneMiB, storeOpts{}, Options{})
	_, img := s.put(t, randomBytes(500), "image/png")
	if res := decodeTool(t, "mode", s.raw.tool(t, "hfsc_export", map[string]any{"uri": img, "mode": "audio"}, "")); !res.IsError ||
		!strings.Contains(errText(res), "does not match") {
		t.Errorf("FAIL mode audio on an image: isError %v %q", res.IsError, errText(res))
	}
	_, edge := s.put(t, randomBytes(int(wantReadMax(oneMiB))), "image/png")
	if res := decodeTool(t, "frame", s.raw.tool(t, "hfsc_export", map[string]any{"uri": edge, "mode": "image"}, "")); !res.IsError ||
		!strings.Contains(errText(res), "over the export budget") {
		t.Errorf("FAIL an image of readMax bytes, over the frame encoded: isError %v %q", res.IsError, errText(res))
	}
	d := serve(t, 4<<20, storeOpts{validator: downloadOnlyValidator{}}, Options{})
	_, dl := d.put(t, randomBytes(500), "image/png")
	if res := decodeTool(t, "download-only", d.raw.tool(t, "hfsc_export", map[string]any{"uri": dl, "mode": "image"}, "")); !res.IsError ||
		!strings.Contains(errText(res), "download-only") {
		t.Errorf("FAIL a download-only image: isError %v %q", res.IsError, errText(res))
	}
}

// TestLinkTitles (row M1, record pass 28): section 10's titles for a document
// and a JSON object.
func TestLinkTitles(t *testing.T) {
	for class, want := range map[hfsc.MediaClass]string{hfsc.ClassDocument: "Document", hfsc.ClassJSON: "JSON"} {
		id := hfsc.PublicationID(strings.Repeat("0b", 16))
		l, err := Link(&hfsc.Receipt{URI: objURI(testAuthority, id), ReadMax: 1000, PartSize: 65536,
			Publication: hfsc.Publication{ID: id, ExpiresAt: time.Now().Add(time.Hour), Descriptor: hfsc.Descriptor{MediaType: "application/pdf",
				Digest: hfsc.Digest("sha256:" + strings.Repeat("0", 64)), Size: 10, Name: "x", Class: class}}})
		mustf(t, err, "Link")
		if got, _ := l.Title.Get(); got != want {
			t.Errorf("FAIL %s: title %q, want %q", class, got, want)
		}
	}
}

// TestParseManifestRejects (row M4, record pass 28): parseManifest refuses a
// part size outside the engine's, a size outside 0 to 2^53, a wrong part
// template, a time that is not RFC 3339 UTC, an empty media type, a digest
// that is not sha256, and a URI that is not an HFSC object.
func TestParseManifestRejects(t *testing.T) {
	uri := objURI(testAuthority, hfsc.PublicationID(strings.Repeat("0c", 16)))
	d := hfsc.Descriptor{MediaType: "text/plain", Digest: hfsc.Digest("sha256:" + strings.Repeat("1", 64)), Size: 200_000, Name: "m.txt",
		Class: hfsc.ClassText, CreatedAt: time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC), ExpiresAt: time.Date(2026, 12, 23, 11, 0, 0, 0, time.UTC)}
	base, err := newManifest(uri, d, 65536).encode()
	mustf(t, err, "encode")
	if _, err := parseManifest([]byte(base)); err != nil {
		t.Fatalf("FAIL the base manifest is refused: %v", err)
	}
	count := func(size, part int64) int64 { return (size + part - 1) / part }
	cases := map[string]func(m map[string]any){
		"part size not a power of two": func(m map[string]any) { m["partSize"] = 65537; m["partCount"] = count(200_000, 65537) },
		"part size above 8 MiB":        func(m map[string]any) { m["partSize"] = 16 << 20; m["partCount"] = count(200_000, 16<<20) },
		"a negative size": func(m map[string]any) {
			m["descriptor"].(map[string]any)["size"] = -1
			m["partCount"] = count(-1, 65536)
		},
		"a size of 2^53": func(m map[string]any) {
			m["descriptor"].(map[string]any)["size"] = int64(1) << 53
			m["partCount"] = count(1<<53, 65536)
		},
		"a wrong part template": func(m map[string]any) { m["partTemplate"] = uri + "/part/{index}" },
		"a time not in UTC":     func(m map[string]any) { m["expiresAt"] = "2026-12-23T12:00:00+01:00" },
		"an empty media type":   func(m map[string]any) { m["descriptor"].(map[string]any)["mediaType"] = "" },
		"a digest that is not sha256": func(m map[string]any) {
			m["descriptor"].(map[string]any)["digest"] = "md5:" + strings.Repeat("1", 32)
		},
		"a URI with no mcp:// scheme": func(m map[string]any) {
			bad := testAuthority + "/hfsc/" + strings.Repeat("0c", 16)
			m["uri"], m["partTemplate"] = bad, bad+"/parts/{index}"
		},
	}
	for name, mutate := range cases {
		var m map[string]any
		dec := json.NewDecoder(strings.NewReader(base))
		dec.UseNumber()
		mustf(t, dec.Decode(&m), "decode")
		mutate(m)
		body, err := json.Marshal(m)
		mustf(t, err, "marshal")
		if _, err := parseManifest(body); err == nil {
			t.Errorf("FAIL %s: accepted", name)
		}
	}
}

// TestOptionsValidate (rows G4, G7, record pass 28): Live refuses FrameBytes
// below 0 or above 16 MiB, a frame whose part is below 64 KiB, and an Authority
// that is not a lowercase host name.
func TestOptionsValidate(t *testing.T) {
	for name, o := range map[string]Options{
		"FrameBytes -1":             {FrameBytes: -1},
		"FrameBytes 16 MiB + 1":     {FrameBytes: 16<<20 + 1},
		"a part below 64 KiB":       {FrameBytes: 100_000},
		"an uppercase Authority":    {Authority: "HFSC-Test"},
		"an Authority with a colon": {Authority: "hfsc:1"},
	} {
		if err := Live(newServer(t, nil), o); err == nil {
			t.Errorf("FAIL %s: Live accepted it", name)
		}
	}
	if err := Live(newServer(t, nil), Options{Authority: "hfsc-test.local", FrameBytes: 16 << 20}); err != nil {
		t.Errorf("FAIL valid options refused: %v", err)
	}
}

// TestRegisterToolsNeedsAuthority (row G60, record pass 28): RegisterTools
// with no Authority is an error.
func TestRegisterToolsNeedsAuthority(t *testing.T) {
	store := newStore(t, storeOpts{})
	if err := RegisterTools(newServer(t, nil), store, Options{Store: store}); err == nil {
		t.Error("FAIL RegisterTools with no Authority returned no error")
	}
}

// TestDeliverNoAuthority (row G60, record pass 28): Live with a Store and no
// Authority: Deliver is an isError and makes no link.
func TestDeliverNoAuthority(t *testing.T) {
	store := newStore(t, storeOpts{})
	server := newServer(t, nil)
	mustf(t, Live(server, Options{Store: store}), "Live")
	producerTool(t, server, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(textSource(100)), spec("a.txt", "text/plain", ""), DeliveryPolicy{Mode: ModeLink})
	})
	res, err := connect(t, server, nil, nil, nil).CallTool(deadline(t), "produce", nil)
	mustf(t, err, "produce")
	if tr := toolOf(t, res); !tr.IsError || hasLink(tr) || !strings.Contains(errText(tr), "no authority configured") {
		t.Errorf("FAIL no Authority: isError %v, link %v, %q", tr.IsError, hasLink(tr), errText(tr))
	}
}

// TestIngesterForRoutes (rows G60, M14, record pass 28): IngesterFor returns
// the own Store with no endpoint; ErrUnavailable with no Store, and under an
// endpoint with no grant; a broker client under a grant, whose ingest lands
// in the broker's store.
func TestIngesterForRoutes(t *testing.T) {
	b := startBroker(t, newStore(t, storeOpts{}), 0, nil)
	own := newStore(t, storeOpts{})
	type got struct {
		ing hfsc.Ingester
		err error
		r   *hfsc.Receipt
	}
	run := func(leg string, o Options, meta map[string]jsontext.Value, ingest bool) got {
		t.Helper()
		server := newServer(t, nil)
		mustf(t, Live(server, o), "Live")
		var g got
		producerTool(t, server, "produce", func(ctx context.Context, _ *mcp.ToolRequest) (*p.CallToolResult, error) {
			ing, release, err := IngesterFor(ctx)
			g.ing, g.err = ing, err
			if err == nil && ingest {
				g.r, g.err = ing.Ingest(ctx, bytes.NewReader(textSource(500)), spec("i.txt", "text/plain", ""))
			}
			if release != nil {
				_ = release()
			}
			return mcp.TextResult("ok"), nil
		})
		_, err := connect(t, server, nil, nil, nil).CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
			Meta: p.RequestMetaObject{Additional: meta}})
		mustf(t, err, "%s: produce", leg)
		return g
	}
	if g := run("standalone", Options{Authority: testAuthority, Store: own}, nil, false); g.err != nil || g.ing != hfsc.Ingester(own) {
		t.Errorf("FAIL standalone: %v, %T; want the own Store", g.err, g.ing)
	}
	if g := run("no Store", Options{Authority: testAuthority}, nil, false); !errors.Is(g.err, hfsc.ErrUnavailable) || g.ing != nil {
		t.Errorf("FAIL no Store: %v, %T; want ErrUnavailable", g.err, g.ing)
	}
	under := Options{Authority: testAuthority, BrokerEndpoint: b.endpoint, Store: own}
	if g := run("an endpoint, no grant", under, nil, false); !errors.Is(g.err, hfsc.ErrUnavailable) || g.ing != nil {
		t.Errorf("FAIL an endpoint with no grant: %v, %T; want ErrUnavailable", g.err, g.ing)
	}
	_, grant := b.grantMeta(t, "aud-a")
	g := run("an endpoint and a grant", under, grantAdditional(grant), true)
	if g.err != nil || g.r == nil || g.ing == hfsc.Ingester(own) {
		t.Errorf("FAIL an endpoint and a grant: %v, %T; want a broker client that ingests", g.err, g.ing)
	}
	if u := b.store.Usage(); u.Objects != 1 {
		t.Errorf("FAIL the broker's store holds %d objects, want 1", u.Objects)
	}
	if u := own.Usage(); u.Objects != 0 {
		t.Errorf("FAIL the own store holds %d objects, want 0", u.Objects)
	}
}

// noGrantChild is a child under a broker endpoint with an own store and no
// grant (row M14).
func noGrantChild(t *testing.T) func(data []byte, sp hfsc.IngestSpec, d DeliveryPolicy) toolResult {
	t.Helper()
	own := newStore(t, storeOpts{validator: dimValidator{}})
	server := newServer(t, nil)
	mustf(t, Live(server, Options{Authority: testAuthority, BrokerEndpoint: "hfsc-test-endpoint", Store: own}), "Live")
	var mu sync.Mutex
	var next func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error)
	producerTool(t, server, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		mu.Lock()
		run := next
		mu.Unlock()
		return run(ctx, req)
	})
	cs := connect(t, server, nil, nil, nil)
	return func(data []byte, sp hfsc.IngestSpec, d DeliveryPolicy) toolResult {
		mu.Lock()
		next = func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
			return Deliver(ctx, req, bytes.NewReader(data), sp, d)
		}
		mu.Unlock()
		res, err := cs.CallTool(deadline(t), "produce", nil)
		mustf(t, err, "produce")
		return toolOf(t, res)
	}
}

// TestOwnedNoGrantEdgeOver (row M14, record pass 28): with no grant, Auto with
// an image within InlineMax but over the inline edge is an isError, never a
// link to the own store.
func TestOwnedNoGrantEdgeOver(t *testing.T) {
	call := noGrantChild(t)
	res := call(imageOf(1000, 2000, 10), spec("e.png", "image/png", ""), DeliveryPolicy{Mode: ModeAuto})
	if !res.IsError || hasLink(res) {
		t.Errorf("FAIL an image over the inline edge with no grant: isError %v, link %v", res.IsError, hasLink(res))
	}
}

// TestNoGrantInlineClassChoice (row M14, record pass 28): with no grant, the
// inline limit is the class spec.Class names, and a media type's class is
// found from its essence, before any parameter.
func TestNoGrantInlineClassChoice(t *testing.T) {
	call := noGrantChild(t)
	classed := spec("c.bin", "image/png", "")
	classed.Class = hfsc.ClassText
	for name, sp := range map[string]hfsc.IngestSpec{
		"spec.Class text over a type of another class": classed,
		"a text type with a parameter":                 spec("p.txt", "text/plain; charset=utf-8", ""),
	} {
		res := call(textSource(20_000), sp, DeliveryPolicy{Mode: ModeAuto})
		if !res.IsError || !strings.Contains(errText(res), "over the inline limit") {
			t.Errorf("FAIL %s: isError %v %q; want the text class's inline limit", name, res.IsError, errText(res))
		}
	}
}

// TestDeliverProgressTotalAndIntegerToken (row M12, record pass 28): a known
// spec.Size is each notification's total, and an integer progressToken is
// carried as that integer.
func TestDeliverProgressTotalAndIntegerToken(t *testing.T) {
	f := newStandalone(t, storeOpts{}, Options{})
	var mu sync.Mutex
	var got []*p.ProgressNotificationParams
	cs := connect(t, f.server, nil, nil, &mcp.ClientOptions{Progress: func(_ context.Context, n *p.ProgressNotificationParams) {
		mu.Lock()
		got = append(got, n)
		mu.Unlock()
	}})
	data := randomBytes(oneMiB)
	sp := spec("s.bin", "application/octet-stream", "")
	sp.Size = int64(len(data))
	f.next = func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(data), sp, DeliveryPolicy{Mode: ModeLink})
	}
	n, err := p.NewNumber("7")
	mustf(t, err, "number")
	token, err := p.ProgressTokenFromInteger(n)
	mustf(t, err, "token")
	res, err := cs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
		Meta: p.RequestMetaObject{ProgressToken: p.Present(token)}})
	mustf(t, err, "produce")
	linkOf(t, "an integer token", toolOf(t, res))
	mu.Lock()
	defer mu.Unlock()
	if len(got) == 0 {
		t.Fatal("FAIL no progress notification for an integer progressToken")
	}
	for _, note := range got {
		body, _ := json.Marshal(note)
		var wire struct {
			ProgressToken json.RawMessage `json:"progressToken"`
			Total         float64         `json:"total"`
		}
		_ = json.Unmarshal(body, &wire)
		if string(wire.ProgressToken) != "7" || wire.Total != float64(len(data)) {
			t.Errorf("FAIL notification %s: want progressToken 7 and total %d", body, len(data))
		}
	}
}
