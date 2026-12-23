package hfscmcp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-mcp-lib/mcp"
	"github.com/maccavelli/go-mcp-lib/transport"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/remote"
)

// served is a standalone server at a given frame, over a raw connection.
type served struct {
	store *hfsc.Store
	raw   *raw
	frame int64
}

func serve(t *testing.T, frame int64, so storeOpts, opts Options) *served {
	t.Helper()
	so.frame = frame
	store := newStore(t, so)
	server := newServer(t, nil)
	opts.Authority, opts.Store, opts.FrameBytes = testAuthority, store, frame
	if opts.Audience == "" && opts.Principal == nil {
		opts.Audience = "aud-a"
	}
	mustf(t, RegisterTools(server, store, opts), "RegisterTools")
	var limits *transport.Limits
	if frame > 4<<20 {
		limits = frameLimits(int(frame)) // the sender's transport frame is the one its budgets follow
	}
	return &served{store: store, raw: rawServerLimits(t, server, limits), frame: frame}
}

func (s *served) put(t *testing.T, data []byte, mediaType string) (*hfsc.Receipt, string) {
	t.Helper()
	r := put(t, s.store, data, spec("obj", mediaType, "aud-a"))
	return r, objURI(testAuthority, r.Publication.ID)
}

// TestBlobReadExact (row M2): an object within readMax reads as one blob with
// its exact bytes and true media type, up to readMax itself.
func TestBlobReadExact(t *testing.T) {
	s := serve(t, oneMiB, storeOpts{}, Options{})
	for _, n := range []int{1, 700_000, int(wantReadMax(oneMiB))} {
		data := randomBytes(n)
		_, uri := s.put(t, data, "application/octet-stream")
		rr := decodeRead(t, "blob read", s.raw.read(t, uri))
		if len(rr.Contents) != 1 {
			t.Fatalf("FAIL %d bytes: %d contents", n, len(rr.Contents))
		}
		c := rr.Contents[0]
		if c.URI != uri || c.MIMEType != "application/octet-stream" || !bytes.Equal(blobOf(t, "blob", c), data) {
			t.Errorf("FAIL %d bytes: uri %q mimeType %q or bytes differ", n, c.URI, c.MIMEType)
		}
	}
}

// TestTextReadEscapingBudget (row M2): a valid UTF-8 text object is served as
// text only when its JSON-escaped length, with <, >, &, U+2028 and U+2029 at
// 6 bytes, fits FrameBytes - envelope; one of <, of &, or of U+2028 within the
// budget raw and over it escaped is served as a blob.
func TestTextReadEscapingBudget(t *testing.T) {
	s := serve(t, oneMiB, storeOpts{}, Options{})
	budget := oneMiB - 65536
	cases := []struct {
		name string
		data []byte
		text bool
	}{
		{"plain text", bytes.Repeat([]byte("a"), 600_000), true},
		{"<", bytes.Repeat([]byte("<"), 600_000), false},
		{"&", bytes.Repeat([]byte("&"), 600_000), false},
		{">", bytes.Repeat([]byte(">"), 600_000), false},
		{"U+2028", bytes.Repeat([]byte("\u2028"), 200_000), false},
		{"U+2029", bytes.Repeat([]byte("\u2029"), 200_000), false},
	}
	for _, c := range cases {
		if len(c.data) > budget {
			t.Fatalf("case %s is over the budget raw", c.name)
		}
		_, uri := s.put(t, c.data, "text/plain")
		rr := decodeRead(t, c.name, s.raw.read(t, uri))
		if len(rr.Contents) != 1 {
			t.Fatalf("FAIL %s: %d contents", c.name, len(rr.Contents))
		}
		got := rr.Contents[0]
		switch {
		case c.text && (got.Text == nil || *got.Text != string(c.data) || got.MIMEType != "text/plain"):
			t.Errorf("FAIL %s: not served as its text", c.name)
		case !c.text && got.Text != nil:
			t.Errorf("FAIL %s: served as text though its escaped form is over the budget", c.name)
		case !c.text && !bytes.Equal(blobOf(t, c.name, got), c.data):
			t.Errorf("FAIL %s: the blob differs", c.name)
		}
	}
}

func manifestOf(t *testing.T, what string, c contentItem) map[string]json.RawMessage {
	t.Helper()
	if c.Text == nil {
		t.Fatalf("FAIL %s: the manifest is not text", what)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(*c.Text), &m); err != nil {
		t.Fatalf("FAIL %s: %v", what, err)
	}
	return m
}

// TestOversizeReadReturnsManifest (row M3): an object over budget is not an
// error: its contents are one text item, the manifest under its own URI and
// media type; nothing is truncated.
func TestOversizeReadReturnsManifest(t *testing.T) {
	s := serve(t, oneMiB, storeOpts{}, Options{})
	for _, c := range []struct {
		name      string
		data      []byte
		mediaType string
	}{
		{"binary over readMax", randomBytes(int(wantReadMax(oneMiB)) + 1), "application/octet-stream"},
		{"text over the budget", bytes.Repeat([]byte("a"), oneMiB), "text/plain"},
	} {
		_, uri := s.put(t, c.data, c.mediaType)
		rr := decodeRead(t, c.name, s.raw.read(t, uri))
		if len(rr.Contents) != 1 {
			t.Fatalf("FAIL %s: %d contents", c.name, len(rr.Contents))
		}
		got := rr.Contents[0]
		if got.URI != uri+"/manifest" || got.MIMEType != ManifestType || got.Blob != nil {
			t.Errorf("FAIL %s: uri %q mimeType %q blob %v, want the manifest", c.name, got.URI, got.MIMEType, got.Blob != nil)
			continue
		}
		var objURIField string
		_ = json.Unmarshal(manifestOf(t, c.name, got)["uri"], &objURIField)
		if objURIField != uri {
			t.Errorf("FAIL %s: the manifest names %q", c.name, objURIField)
		}
	}
}

// TestManifestShape (row M4): the manifest has exactly Appendix A.4's members
// and never lists its parts; parseManifest reads it back.
func TestManifestShape(t *testing.T) {
	s := serve(t, oneMiB, storeOpts{}, Options{})
	data := randomBytes(2_000_000)
	r, uri := s.put(t, data, "application/octet-stream")
	rr := decodeRead(t, "manifest", s.raw.read(t, uri+"/manifest"))
	if len(rr.Contents) != 1 || rr.Contents[0].URI != uri+"/manifest" || rr.Contents[0].MIMEType != ManifestType {
		t.Fatalf("FAIL manifest contents %+v", rr.Contents)
	}
	m := manifestOf(t, "manifest", rr.Contents[0])
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if got := strings.Join(keys, ","); got != "descriptor,expiresAt,manifestVersion,partCount,partSize,partTemplate,uri" {
		t.Errorf("FAIL manifest members %s", got)
	}
	sum := sha256.Sum256(data)
	want := map[string]string{
		"manifestVersion": "1",
		"uri":             quote(uri),
		"partSize":        strconv.FormatInt(wantPartSize(oneMiB), 10),
		"partCount":       "4",
		"partTemplate":    quote(uri + "/parts/{index}"),
		"expiresAt":       quote(r.Publication.ExpiresAt.UTC().Format(time.RFC3339)),
	}
	for k, v := range want {
		if string(m[k]) != v {
			t.Errorf("FAIL manifest %s = %s, want %s", k, m[k], v)
		}
	}
	var d struct {
		Digest    string `json:"digest"`
		Size      int64  `json:"size"`
		Class     string `json:"class"`
		MediaType string `json:"mediaType"`
	}
	if err := json.Unmarshal(m["descriptor"], &d); err != nil || d.Digest != "sha256:"+hex.EncodeToString(sum[:]) ||
		d.Size != 2_000_000 || d.Class != "binary" || d.MediaType != "application/octet-stream" {
		t.Errorf("FAIL manifest descriptor %s", m["descriptor"])
	}
	parsed, err := parseManifest([]byte(*rr.Contents[0].Text))
	if err != nil || parsed.URI != uri || parsed.PartCount != 4 {
		t.Errorf("FAIL parseManifest: %+v, %v", parsed, err)
	}
}

type gotPartMeta struct {
	Index  int64  `json:"index"`
	Offset int64  `json:"offset"`
	Length int64  `json:"length"`
	SHA256 string `json:"sha256"`
}

// TestPartsConcatenate (row M5): every part reads as one blob with its index,
// offset, length and digest; the parts concatenate to the object; a part whose
// bytes fail their digest is never sent.
func TestPartsConcatenate(t *testing.T) {
	s := serve(t, oneMiB, storeOpts{}, Options{})
	data := randomBytes(2_000_000)
	_, uri := s.put(t, data, "application/octet-stream")
	partSize := wantPartSize(oneMiB)
	var whole []byte
	for i := int64(0); i < 4; i++ {
		rr := decodeRead(t, "part", s.raw.read(t, uri+"/parts/"+strconv.FormatInt(i, 10)))
		if len(rr.Contents) != 1 || rr.Contents[0].MIMEType != "application/octet-stream" {
			t.Fatalf("FAIL part %d: contents %+v", i, rr.Contents)
		}
		b := blobOf(t, "part", rr.Contents[0])
		var pm gotPartMeta
		if err := json.Unmarshal(rr.Contents[0].Meta[metaKey], &pm); err != nil {
			t.Fatalf("FAIL part %d _meta: %v", i, err)
		}
		sum := sha256.Sum256(b)
		if pm.Index != i || pm.Offset != i*partSize || pm.Length != int64(len(b)) || pm.SHA256 != hex.EncodeToString(sum[:]) {
			t.Errorf("FAIL part %d _meta %+v", i, pm)
		}
		whole = append(whole, b...)
	}
	if !bytes.Equal(whole, data) {
		t.Error("FAIL the parts do not concatenate to the object")
	}
	corrupt := randomBytes(2_000_000)
	r, curi := s.put(t, corrupt, "application/octet-stream")
	overwrite(t, s.store, r, partSize+10)
	wantInternal(t, "a corrupt part", s.raw.read(t, curi+"/parts/1"))
}

// TestResourceNotFoundUniform (rows M9, G5): an unknown, expired, revoked,
// foreign-authority, malformed or out-of-range read is -32602 with data
// exactly {"uri": <requested uri>}. Every read of a URI the templates match
// (the publication cases) gets an otherwise identical error. A URI no
// template matches is refused by go-mcp-lib before hfscmcp runs, with the
// same code and data and go-mcp-lib's own message.
func TestResourceNotFoundUniform(t *testing.T) {
	clock := newTestClock()
	s := serve(t, oneMiB, storeOpts{clock: clock.now}, Options{})
	s.put(t, randomBytes(2_000_000), "application/octet-stream")
	_, expiring := s.put(t, randomBytes(100), "application/octet-stream")
	rv, revoked := s.put(t, randomBytes(101), "application/octet-stream")
	mustf(t, s.store.Revoke(context.Background(), rv.Publication.ID), "Revoke")
	unknown := objURI(testAuthority, hfsc.PublicationID(strings.Repeat("ab", 16)))
	clock.advance(2 * time.Hour)
	_, live := s.put(t, randomBytes(2_000_000), "application/octet-stream")
	cases := map[string]string{
		"unknown":           unknown,
		"unknown manifest":  unknown + "/manifest",
		"unknown part":      unknown + "/parts/0",
		"expired":           expiring,
		"expired manifest":  expiring + "/manifest",
		"revoked":           revoked,
		"part out of range": live + "/parts/4",
		"negative part":     live + "/parts/-1",
		"leading-zero part": live + "/parts/01",
		"malformed id":      "mcp://" + testAuthority + "/hfsc/XYZ",
	}
	unmatched := map[string]string{
		"another authority":    strings.Replace(live, testAuthority, "elsewhere", 1),
		"unknown suffix":       live + "/other",
		"not an hfsc resource": "mcp://" + testAuthority + "/raw/" + strings.Repeat("ab", 16),
	}
	for name, uri := range unmatched {
		wantResourceError(t, name, uri, s.raw.read(t, uri))
	}
	var first *wireErr
	for name, uri := range cases {
		r := s.raw.read(t, uri)
		wantResourceError(t, name, uri, r)
		if r.Error == nil {
			continue
		}
		if first == nil {
			first = r.Error
		} else if r.Error.Code != first.Code || r.Error.Message != first.Message {
			t.Errorf("FAIL %s: %d %q differs from %d %q", name, r.Error.Code, r.Error.Message, first.Code, first.Message)
		}
	}
	decodeRead(t, "the live object's last part", s.raw.read(t, live+"/parts/3"))
}

// audienceFixture serves one store, with publications for audiences a and b,
// on servers with different principals.
type audienceFixture struct {
	store                        *hfsc.Store
	aText, aImage, bText, bImage string
	textData, imageData          []byte
	unknown                      string
}

func newAudienceFixture(t *testing.T) *audienceFixture {
	t.Helper()
	f := &audienceFixture{store: newStore(t, storeOpts{frame: oneMiB}), textData: []byte("find the needle here"),
		imageData: randomBytes(3000)}
	put := func(data []byte, mediaType, aud string) string {
		r := put(t, f.store, data, spec("o", mediaType, aud))
		return objURI(testAuthority, r.Publication.ID)
	}
	f.aText, f.aImage = put(f.textData, "text/plain", "a"), put(f.imageData, "image/png", "a")
	f.bText, f.bImage = put(f.textData, "text/plain", "b"), put(f.imageData, "image/png", "b")
	f.unknown = objURI(testAuthority, hfsc.PublicationID(strings.Repeat("cd", 16)))
	return f
}

func (f *audienceFixture) server(t *testing.T, opts Options) *raw {
	t.Helper()
	server := newServer(t, nil)
	opts.Authority, opts.Store, opts.FrameBytes = testAuthority, f.store, oneMiB
	mustf(t, RegisterTools(server, f.store, opts), "RegisterTools")
	return rawServer(t, server)
}

// readable reports what a reader gets for text and image URIs: every read
// form served, or every one refused as an unknown publication is.
func (f *audienceFixture) check(t *testing.T, leg string, rc *raw, text, image string, served bool) {
	t.Helper()
	reads := []string{text, text + "/manifest", text + "/parts/0", image}
	tools := []struct {
		name string
		args map[string]any
	}{
		{"hfsc_describe", map[string]any{"uri": text}},
		{"hfsc_read", map[string]any{"uri": text}},
		{"hfsc_find", map[string]any{"uri": text, "pattern": "needle"}},
		{"hfsc_export", map[string]any{"uri": image, "mode": "image"}},
	}
	for _, uri := range reads {
		r := rc.read(t, uri)
		if served {
			if r.Error != nil {
				t.Errorf("FAIL %s: %s refused (%d)", leg, uri, r.Error.Code)
			}
			continue
		}
		wantResourceError(t, leg+": "+uri, uri, r)
	}
	for _, tool := range tools {
		res := decodeTool(t, leg+": "+tool.name, rc.tool(t, tool.name, tool.args, ""))
		if served {
			if res.IsError {
				t.Errorf("FAIL %s: %s isError %s", leg, tool.name, errText(res))
			}
			continue
		}
		if !res.IsError {
			t.Errorf("FAIL %s: %s served a foreign publication", leg, tool.name)
			continue
		}
		unknownArgs := map[string]any{}
		for k, v := range tool.args {
			unknownArgs[k] = v
		}
		unknownArgs["uri"] = f.unknown
		ref := decodeTool(t, leg+": unknown", rc.tool(t, tool.name, unknownArgs, ""))
		if errText(ref) != errText(res) {
			t.Errorf("FAIL %s: %s on a foreign publication says %q, on an unknown one %q", leg, tool.name, errText(res), errText(ref))
		}
	}
}

// TestForeignAudienceUnavailable (rows A6, G61, G5): a read succeeds only when
// the reader's principal equals the publication's audience. With Principal
// nil the principal is Options.Audience; with Principal set, its answer
// decides and Options.Audience is ignored. A mismatch is -32602 with the
// uniform data on every read form and an isError identical to an unknown
// publication's on every tool.
func TestForeignAudienceUnavailable(t *testing.T) {
	f := newAudienceFixture(t)
	fixed := f.server(t, Options{Audience: "a"})
	f.check(t, "fixed a, own", fixed, f.aText, f.aImage, true)
	f.check(t, "fixed a, foreign", fixed, f.bText, f.bImage, false)
	principal := f.server(t, Options{Audience: "a", Principal: func(context.Context) string { return "b" }})
	f.check(t, "principal b, own", principal, f.bText, f.bImage, true)
	f.check(t, "principal b, foreign", principal, f.aText, f.aImage, false)
}

// TestCorruptPartReadFails (row G63): a read whose part fails its digest is
// -32603 with no byte of the object: a part read, an object read within
// budget, and hfsc_read over that part (isError with no slice). The engine
// marks a corrupt object, so each read kind gets its own corrupt object. A
// sound object still reads.
func TestCorruptPartReadFails(t *testing.T) {
	s := serve(t, oneMiB, storeOpts{}, Options{})
	partSize := wantPartSize(oneMiB)
	a, aURI := s.put(t, randomBytes(2_000_000), "application/octet-stream")
	overwrite(t, s.store, a, partSize+1)
	wantInternal(t, "part read", s.raw.read(t, aURI+"/parts/1"))

	b, bURI := s.put(t, randomBytes(700_000), "application/octet-stream")
	overwrite(t, s.store, b, partSize+1)
	wantInternal(t, "object read within budget", s.raw.read(t, bURI))

	text := bytes.Repeat([]byte("abcdefgh"), 100_000)
	c, cURI := s.put(t, text, "text/plain")
	overwrite(t, s.store, c, 100)
	res := decodeTool(t, "hfsc_read", s.raw.tool(t, "hfsc_read", map[string]any{"uri": cURI, "offset": 0, "length": 1000}, ""))
	if !res.IsError || len(res.StructuredContent) != 0 || strings.Contains(errText(res), "abcdefgh") {
		t.Errorf("FAIL hfsc_read over a corrupt part: isError %v, structured %s", res.IsError, res.StructuredContent)
	}

	sound := randomBytes(700_000)
	_, dURI := s.put(t, sound, "application/octet-stream")
	rr := decodeRead(t, "sound object", s.raw.read(t, dURI))
	if len(rr.Contents) != 1 || !bytes.Equal(blobOf(t, "sound", rr.Contents[0]), sound) {
		t.Error("FAIL the sound object does not read")
	}
}

// TestReadCacheFields (row M15): every read result carries cacheScope
// "private" and ttlMs 0 from go-mcp-lib, and no per-result cache override.
func TestReadCacheFields(t *testing.T) {
	s := serve(t, oneMiB, storeOpts{}, Options{})
	_, uri := s.put(t, randomBytes(2_000_000), "application/octet-stream")
	for _, u := range []string{uri, uri + "/manifest", uri + "/parts/0"} {
		r := s.raw.read(t, u)
		rr := decodeRead(t, u, r)
		if rr.CacheScope != "private" || rr.TTLMs.String() != "0" {
			t.Errorf("FAIL %s: cacheScope %q ttlMs %q", u, rr.CacheScope, rr.TTLMs)
		}
		for k := range rr.Meta {
			if k != "io.modelcontextprotocol/serverInfo" { // the protocol's own member, set by go-mcp-lib
				t.Errorf("FAIL %s: a per-result _meta member %q", u, k)
			}
		}
	}
}

// FuzzManifestParse (row M4): parseManifest never panics; what it accepts
// keeps A.4's invariants and survives a round trip.
func FuzzManifestParse(f *testing.F) {
	id := strings.Repeat("0f", 16)
	good := `{"manifestVersion":1,"uri":"mcp://a/hfsc/` + id + `","descriptor":{"mediaType":"application/octet-stream",` +
		`"digest":"sha256:` + strings.Repeat("ab", 32) + `","size":2000000,"name":"o","class":"binary",` +
		`"createdAt":"2026-12-22T10:00:00Z","expiresAt":"2026-12-22T11:00:00Z"},"partSize":524288,"partCount":4,` +
		`"partTemplate":"mcp://a/hfsc/` + id + `/parts/{index}","expiresAt":"2026-12-22T11:00:00Z"}`
	f.Add([]byte(good))
	f.Add([]byte(strings.Replace(good, `"partCount":4`, `"partCount":5`, 1)))
	f.Add([]byte(strings.Replace(good, `"manifestVersion":1`, `"manifestVersion":2`, 1)))
	f.Add([]byte(`{"manifestVersion":1}`))
	f.Add([]byte(`[]`))
	f.Fuzz(func(t *testing.T, data []byte) {
		m, err := parseManifest(data)
		if err != nil {
			return
		}
		if m.ManifestVersion != 1 || m.PartSize <= 0 || m.PartCount != (m.Descriptor.Size+m.PartSize-1)/m.PartSize ||
			m.PartTemplate != m.URI+"/parts/{index}" || !uriShape.MatchString(m.URI) {
			t.Fatalf("accepted a manifest that breaks A.4: %+v", m)
		}
		again, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		back, err := parseManifest(again)
		if err != nil {
			t.Fatalf("a re-encoded manifest does not parse: %v", err)
		}
		if b1, _ := json.Marshal(back); !bytes.Equal(b1, again) {
			t.Fatalf("round trip differs: %s vs %s", b1, again)
		}
	})
}

var _ = mcp.ErrInternal

// TestEmptyAudienceUnrestricted (row G65): a publication whose audience is
// empty restricts no reader. It reads on every read form and tool for a fixed
// Options.Audience, for a Principal that answers another principal and for the
// zero options; a publication whose audience is set still reads only for an
// equal principal, the empty one refused. A remote.Client's descriptors carry
// no audience (wire.WireDescriptor has none, row G61), so an object made
// through one under a grant for "a" reads for any principal.
func TestEmptyAudienceUnrestricted(t *testing.T) {
	f := newAudienceFixture(t)
	put := func(data []byte, mediaType string) string {
		r := put(t, f.store, data, spec("o", mediaType, ""))
		return objURI(testAuthority, r.Publication.ID)
	}
	eText, eImage := put(f.textData, "text/plain"), put(f.imageData, "image/png")
	f.check(t, "fixed a, empty audience", f.server(t, Options{Audience: "a"}), eText, eImage, true)
	f.check(t, "principal b, empty audience", f.server(t, Options{Audience: "a",
		Principal: func(context.Context) string { return "b" }}), eText, eImage, true)
	zero := f.server(t, Options{})
	f.check(t, "zero options, empty audience", zero, eText, eImage, true)
	f.check(t, "zero options, audience b", zero, f.bText, f.bImage, false)

	// Remote: an object made through a remote.Client under a grant for "a".
	b := startBroker(t, newStore(t, storeOpts{}), 0, nil)
	_, g := b.grantMeta(t, "a")
	c, err := remote.Dial(deadline(t), b.endpoint, remote.Grant{ID: g.ID, Secret: g.Secret, ExpiresAt: g.ExpiresAt})
	mustf(t, err, "remote.Dial")
	t.Cleanup(func() { _ = c.Close() })
	data := randomBytes(5000)
	sp := spec("r.bin", "application/octet-stream", "")
	sp.Size = int64(len(data))
	rec, err := c.Ingest(deadline(t), bytes.NewReader(data), sp)
	mustf(t, err, "remote Ingest")
	d, err := c.Stat(deadline(t), rec.Publication.ID)
	mustf(t, err, "remote Stat")
	if d.Audience != "" {
		t.Errorf("FAIL a remote descriptor carries the audience %q; G61 says it carries none", d.Audience)
	}
	server := newServer(t, nil)
	mustf(t, RegisterTools(server, c, Options{Authority: testAuthority, Audience: "z"}), "RegisterTools")
	rr := decodeRead(t, "remote object, principal z", rawServer(t, server).read(t, objURI(testAuthority, rec.Publication.ID)))
	if len(rr.Contents) != 1 || !bytes.Equal(blobOf(t, "remote object", rr.Contents[0]), data) {
		t.Error("FAIL the remote object does not read for principal z")
	}
}

// TestCorruptPartFindFails (row G63): hfsc_find over a text object with a
// part that fails its digest is an isError with no structured content and no
// byte of the object.
func TestCorruptPartFindFails(t *testing.T) {
	s := serve(t, oneMiB, storeOpts{}, Options{})
	text := bytes.Repeat([]byte("abcdefgh"), 100_000)
	r, uri := s.put(t, text, "text/plain")
	overwrite(t, s.store, r, 100)
	res := decodeTool(t, "hfsc_find", s.raw.tool(t, "hfsc_find", map[string]any{"uri": uri, "pattern": "abc"}, ""))
	if !res.IsError || len(res.StructuredContent) != 0 || strings.Contains(errText(res), "abcdefgh") {
		t.Errorf("FAIL hfsc_find over a corrupt part: isError %v, structured %s, text %q", res.IsError,
			res.StructuredContent, errText(res))
	}
}

// TestCorruptPartExportFails (row G63): hfsc_export over an image object with
// a part that fails its digest is an isError with no image block and no byte
// of the object.
func TestCorruptPartExportFails(t *testing.T) {
	s := serve(t, oneMiB, storeOpts{}, Options{})
	img := randomBytes(3000)
	r, uri := s.put(t, img, "image/png")
	overwrite(t, s.store, r, 100)
	res := decodeTool(t, "hfsc_export", s.raw.tool(t, "hfsc_export", map[string]any{"uri": uri, "mode": "image"}, ""))
	if !res.IsError || len(res.StructuredContent) != 0 {
		t.Errorf("FAIL hfsc_export over a corrupt part: isError %v, structured %s", res.IsError, res.StructuredContent)
	}
	for _, b := range res.Content {
		if b.Type != "text" || b.Data != "" {
			t.Errorf("FAIL hfsc_export over a corrupt part sent a %s block", b.Type)
		}
	}
}
