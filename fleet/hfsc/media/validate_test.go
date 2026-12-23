package media

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json/jsontext"
	"errors"
	"image"
	"net/http"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

type sniffCase struct {
	name     string
	declared string
	data     []byte
	want     error // nil, hfsc.ErrMediaType or hfsc.ErrNotMedia
}

// sniffCases has, for every row of section 11's table, content it accepts
// and content it refuses.
func sniffCases(t testing.TB) []sniffCase {
	img := halves(8, 4)
	png8, jpg8, gif8, webp1 := pngOf(t, img), jpegOf(t, img), gifOf(t, img), b64(t, webpStillB64)
	html := []byte("<!DOCTYPE html><html><head><title>watch</title></head><body>video</body></html>")
	badUTF8 := append(bytes.Repeat([]byte("a"), 5000), 0xff)
	split := append(bytes.Repeat([]byte("a"), scanChunk-1), "é"...)
	return []sniffCase{
		{"jpeg", "image/jpeg", jpg8, nil},
		{"jpeg declared, png bytes", "image/jpeg", png8, hfsc.ErrMediaType},
		{"png", "image/png", png8, nil},
		{"png declared, gif bytes", "image/png", gif8, hfsc.ErrMediaType},
		{"gif", "image/gif", gif8, nil},
		{"gif declared, jpeg bytes", "image/gif", jpg8, hfsc.ErrMediaType},
		{"webp", "image/webp", webp1, nil},
		{"webp declared, png bytes", "image/webp", png8, hfsc.ErrMediaType},
		{"avif brand", "image/avif", append(ftyp("avif", "mif1", "miaf"), 0, 0, 0, 0), nil},
		{"heic brand", "image/heic", append(ftyp("heic", "mif1", "heic"), 0, 0, 0, 0), nil},
		{"avif declared, mp4 brands", "image/avif", mp4Sample(), hfsc.ErrMediaType},
		{"mp4 by sniff", "video/mp4", mp4Sample(), nil},
		{"mp4 by compatible brand", "video/mp4", append(ftyp("M4V ", "isom"), make([]byte, 8)...), nil},
		{"audio mp4 by brand", "audio/mp4", append(ftyp("M4A ", "M4A ", "isom"), make([]byte, 8)...), nil},
		{"mp4 declared, quicktime brand", "video/mp4", append(ftyp("qt  ", "qt  "), make([]byte, 8)...), hfsc.ErrMediaType},
		{"webm", "video/webm", webmSample(), nil},
		{"webm declared, mp4 bytes", "video/webm", mp4Sample(), hfsc.ErrMediaType},
		{"mpeg by id3", "audio/mpeg", append([]byte("ID3\x03\x00\x00\x00\x00\x00\x00"), make([]byte, 64)...), nil},
		{"mpeg by frame sync", "audio/mpeg", mpegAfterJunk([]byte{0xFF, 0xFB, 0x90, 0x64}), nil},
		{"mpeg sync, reserved version, bad bitrate", "audio/mpeg", mpegAfterJunk([]byte{0xFF, 0xE9, 0xF0, 0x00}), hfsc.ErrMediaType},
		{"mpeg sync, free bitrate", "audio/mpeg", mpegAfterJunk([]byte{0xFF, 0xFB, 0x00, 0x00}), hfsc.ErrMediaType},
		{"mpeg sync, reserved layer", "audio/mpeg", mpegAfterJunk([]byte{0xFF, 0xF9, 0x90, 0x00}), hfsc.ErrMediaType},
		{"wav", "audio/wav", append([]byte("RIFF\x24\x00\x00\x00WAVEfmt "), make([]byte, 32)...), nil},
		{"wav alias", "audio/x-wav", append([]byte("RIFF\x24\x00\x00\x00WAVEfmt "), make([]byte, 32)...), nil},
		{"wav declared, ogg bytes", "audio/wave", append([]byte("OggS\x00\x02"), make([]byte, 32)...), hfsc.ErrMediaType},
		{"ogg", "audio/ogg", append([]byte("OggS\x00\x02"), make([]byte, 32)...), nil},
		{"ogg declared, wav bytes", "audio/ogg", append([]byte("RIFF\x24\x00\x00\x00WAVEfmt "), make([]byte, 32)...), hfsc.ErrMediaType},
		{"pdf", "application/pdf", []byte(pdfSample), nil},
		{"pdf declared, text", "application/pdf", []byte("not a pdf"), hfsc.ErrMediaType},
		{"text", "text/plain", []byte("hello, world"), nil},
		{"markdown with charset parameter", "text/markdown; charset=utf-8", []byte("# title"), nil},
		{"csv, rune across a read", "text/csv", split, nil},
		{"text, invalid UTF-8 past the head", "text/plain", badUTF8, hfsc.ErrMediaType},
		{"text declared, png bytes", "text/plain", png8, hfsc.ErrMediaType},
		{"json", "application/json", []byte(`{"a":[1,2,{"b":null}]}`), nil},
		{"json depth 64", "application/json", nested(64), nil},
		{"json depth 65", "application/json", nested(65), hfsc.ErrMediaType},
		{"json truncated", "application/json", []byte(`{"a":`), hfsc.ErrMediaType},
		{"json two values", "application/json", []byte("{}\n{}"), hfsc.ErrMediaType},
		{"ndjson", "application/x-ndjson", []byte("{\"a\":1}\n{\"b\":2}\n"), nil},
		{"ndjson invalid UTF-8", "application/x-ndjson", []byte("{\"a\":\"\xff\"}\n"), hfsc.ErrMediaType},
		{"octet-stream", "application/octet-stream", []byte{0, 1, 2, 3, 0xff}, nil},
		{"html declared png", "image/png", html, hfsc.ErrNotMedia},
		{"html declared text", "text/plain", html, hfsc.ErrNotMedia},
		{"html declared mp4", "video/mp4", html, hfsc.ErrNotMedia},
		{"html declared octet-stream", "application/octet-stream", html, hfsc.ErrNotMedia},
	}
}

// TestSniffCompatibilityTable (row X2): one accepted and one refused case per
// row of section 11's table; an HTML page is ErrNotMedia whatever was
// declared.
func TestSniffCompatibilityTable(t *testing.T) {
	for _, c := range sniffCases(t) {
		t.Run(c.name, func(t *testing.T) {
			p, err := validate(t, c.declared, c.data)
			switch {
			case c.want == nil && err != nil:
				t.Fatalf("refused: %v", err)
			case c.want != nil && !errors.Is(err, c.want):
				t.Fatalf("err = %v, want %v", err, c.want)
			case errors.Is(c.want, hfsc.ErrMediaType) && errors.Is(err, hfsc.ErrNotMedia):
				t.Fatalf("err = %v, want media_type, not not_media", err)
			case c.want == nil && p.MediaType != essence(c.declared):
				t.Fatalf("probe media type %q, want %q", p.MediaType, essence(c.declared))
			}
		})
	}
}

// FuzzSniffTable (row X2): Validate never panics, and what it accepts agrees
// with section 11's table.
func FuzzSniffTable(f *testing.F) {
	types := []string{"image/jpeg", "image/png", "image/gif", "image/webp", "image/avif", "video/mp4", "video/webm",
		"audio/mpeg", "audio/wav", "audio/ogg", "application/pdf", "text/plain", "application/json",
		"application/x-ndjson", "application/octet-stream"}
	for _, c := range sniffCases(f) {
		for i, ty := range types {
			if ty == essence(c.declared) {
				f.Add(uint8(i), c.data) //nolint:gosec // G115: fewer than 256 types
			}
		}
	}
	f.Fuzz(func(t *testing.T, which uint8, data []byte) {
		declared := types[int(which)%len(types)]
		p, err := validate(t, declared, data)
		sniffed := essence(http.DetectContentType(data))
		if sniffed == "text/html" {
			if !errors.Is(err, hfsc.ErrNotMedia) {
				t.Fatalf("HTML declared %s: %v, want ErrNotMedia", declared, err)
			}
			return
		}
		if err != nil {
			if !errors.Is(err, hfsc.ErrMediaType) {
				t.Fatalf("refusal %v wraps neither ErrMediaType nor ErrNotMedia", err)
			}
			return
		}
		if p.MediaType != declared {
			t.Fatalf("accepted as %q, declared %q", p.MediaType, declared)
		}
		switch declared {
		case "image/jpeg", "image/png", "image/gif", "image/webp", "application/pdf":
			if sniffed != declared {
				t.Fatalf("%s accepted on a %q sniff", declared, sniffed)
			}
		case "audio/ogg":
			if sniffed != "application/ogg" {
				t.Fatalf("ogg accepted on a %q sniff", sniffed)
			}
		case "text/plain":
			if sniffed != "text/plain" || !utf8.Valid(data) {
				t.Fatalf("text accepted: sniff %q, UTF-8 %v", sniffed, utf8.Valid(data))
			}
		case "application/json":
			if !jsontext.Value(data).IsValid(jsontext.AllowDuplicateNames(true)) {
				t.Fatalf("invalid JSON accepted: %q", data)
			}
		}
	})
}

// TestAllowlist (row X1): a declared essence the class does not allow is
// media_type at Create, before any byte or admission.
func TestAllowlist(t *testing.T) {
	s := newStore(t, nil)
	for _, c := range []struct {
		mediaType string
		class     hfsc.MediaClass
	}{
		{"video/mp4", hfsc.ClassImage},
		{"image/png", hfsc.ClassText},
		{"text/html", ""},
	} {
		sp := spec(t, "x.bin", c.mediaType, 10)
		sp.Class = c.class
		u, err := s.Create(context.Background(), sp)
		if err == nil {
			if cerr := u.Close(); cerr != nil {
				t.Errorf("Close: %v", cerr)
			}
			t.Fatalf("%s as %q: Create admitted the upload", c.mediaType, c.class)
		}
		var he *hfsc.Error
		if !errors.Is(err, hfsc.ErrMediaType) || !errors.As(err, &he) || he.Code != hfsc.CodeMediaType {
			t.Fatalf("%s as %q: %v, want media_type", c.mediaType, c.class, err)
		}
		if u := s.Usage(); u.Uploads != 0 || u.Staging != 0 {
			t.Fatalf("a refused Create left usage %+v", u)
		}
	}
	_, err := Validator{}.Validate(context.Background(), policyOf(t, hfsc.ClassImage), "video/mp4", bytes.NewReader(nil), 0)
	if !errors.Is(err, hfsc.ErrMediaType) {
		t.Fatalf("validator: video/mp4 for the image class: %v, want ErrMediaType", err)
	}
}

// TestSVGRejected (row X6): SVG declared as an image is refused, at Create and
// by the validator even when an allowlist names it; SVG bytes declared as PNG
// are refused.
func TestSVGRejected(t *testing.T) {
	svg := []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"></svg>`)
	s := newStore(t, nil)
	_, err := s.Ingest(context.Background(), bytes.NewReader(svg), spec(t, "a.svg", "image/svg+xml", len(svg)))
	if !errors.Is(err, hfsc.ErrMediaType) {
		t.Fatalf("Ingest image/svg+xml: %v, want ErrMediaType", err)
	}
	p := policyOf(t, hfsc.ClassImage)
	p.AllowTypes = append(p.AllowTypes, "image/svg+xml")
	if _, err := (Validator{}).Validate(context.Background(), p, "image/svg+xml", bytes.NewReader(svg), int64(len(svg))); !errors.Is(err, hfsc.ErrMediaType) {
		t.Fatalf("validator with svg allowed: %v, want ErrMediaType", err)
	}
	if _, err := validate(t, "image/png", svg); !errors.Is(err, hfsc.ErrMediaType) {
		t.Fatalf("SVG bytes declared PNG: %v, want ErrMediaType", err)
	}
}

// TestPixelBomb (row X4): an image over 40 megapixels or 16,384 pixels on a
// side is refused from its header, before any decode.
func TestPixelBomb(t *testing.T) {
	for _, c := range []struct {
		w, h uint32
		ok   bool
	}{{20000, 1, false}, {1, 16385, false}, {7000, 7000, false}, {6000, 6000, true}, {16384, 2441, true}} {
		data := pngHeader(c.w, c.h, false)
		p, err := validate(t, "image/png", data)
		if c.ok {
			if err != nil || p.Width != int(c.w) || p.Height != int(c.h) {
				t.Fatalf("%dx%d: %v, probe %dx%d", c.w, c.h, err, p.Width, p.Height)
			}
			continue
		}
		if !errors.Is(err, hfsc.ErrMediaType) || !strings.Contains(err.Error(), "megapixels") {
			t.Fatalf("%dx%d: %v, want the pixel-bound refusal", c.w, c.h, err)
		}
	}
	s := newStore(t, nil)
	bomb := pngHeader(20000, 20000, false)
	if _, err := s.Ingest(context.Background(), bytes.NewReader(bomb), spec(t, "bomb.png", "image/png", len(bomb))); !errors.Is(err, hfsc.ErrMediaType) {
		t.Fatalf("Ingest of a pixel bomb: %v, want ErrMediaType", err)
	}
}

// TestProbeFailureNonFatal (row X11): a probe that fails leaves its field
// absent and the object is stored.
func TestProbeFailureNonFatal(t *testing.T) {
	broken := pngHeader(10, 10, true)
	p, err := validate(t, "image/png", broken)
	if err != nil || p.Width != 0 || p.Height != 0 {
		t.Fatalf("PNG with a corrupt header: %v, probe %dx%d; want stored, size absent", err, p.Width, p.Height)
	}
	mp4 := mp4Sample()
	truncated := mp4[:len(mp4)-60]
	if p, err = validate(t, "video/mp4", truncated); err != nil || p.Duration != 0 || p.Width != 0 {
		t.Fatalf("truncated mp4: %v, probe %+v", err, p)
	}
	s := newStore(t, nil)
	r := store(t, s, "broken.png", "image/png", broken)
	if d := r.Publication.Descriptor; d.Width != 0 || d.MediaType != "image/png" {
		t.Fatalf("stored descriptor %+v", d)
	}
}

// jpegSOF is a JPEG of SOI, a JFIF APP0, one frame header (marker, sample
// precision, w×h, three components) and EOI: enough for the sniffer and for a
// DecodeConfig that knows the frame type.
func jpegSOF(marker, precision byte, w, h uint16) []byte {
	seg := func(m byte, body []byte) []byte {
		b := []byte{0xFF, m, 0, 0}
		binary.BigEndian.PutUint16(b[2:], uint16(len(body)+2)) //nolint:gosec // G115: a few bytes
		return append(b, body...)
	}
	sof := []byte{precision, 0, 0, 0, 0, 3, 1, 0x11, 0, 2, 0x11, 1, 3, 0x11, 1}
	binary.BigEndian.PutUint16(sof[1:], h)
	binary.BigEndian.PutUint16(sof[3:], w)
	out := []byte{0xFF, 0xD8}
	out = append(out, seg(0xE0, []byte("JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00"))...)
	out = append(out, seg(marker, sof)...)
	return append(out, 0xFF, 0xD9)
}

// TestUnreadableHeaderDownloadOnly (row G56): an image whose header
// DecodeConfig cannot read (12-bit, lossless and arithmetic-coded JPEGs
// declaring 60,000×60,000; a PNG with a corrupt header CRC; a GIF whose
// logical screen descriptor is cut off; a lossless WebP without its
// signature byte) is stored download-only, with no size and no exports, and is
// never derived. Each sniffs as its declared type (Validate accepts it).
func TestUnreadableHeaderDownloadOnly(t *testing.T) {
	cases := []struct {
		name, mediaType string
		data            []byte
	}{
		{"SOF1 12-bit", "image/jpeg", jpegSOF(0xC1, 12, 60000, 60000)},
		{"SOF3 lossless", "image/jpeg", jpegSOF(0xC3, 8, 60000, 60000)},
		{"SOF9 arithmetic", "image/jpeg", jpegSOF(0xC9, 8, 60000, 60000)},
		{"PNG corrupt CRC", "image/png", pngHeader(60000, 60000, true)},
		{"GIF truncated screen descriptor", "image/gif", []byte("GIF89a\x60\xEA")},
		{"WebP VP8L without its signature byte", "image/webp", append([]byte("RIFF\x1c\x00\x00\x00WEBPVP8L\x10\x00\x00\x00"),
			bytes.Repeat([]byte{0xAB}, 16)...)},
	}
	s := newStore(t, nil)
	for _, c := range cases {
		if _, err := decodeConfig(c.mediaType, bytes.NewReader(c.data)); err == nil {
			t.Fatalf("%s: DecodeConfig reads the header; the case proves nothing", c.name)
		}
		p, err := validate(t, c.mediaType, c.data)
		if err != nil || !p.DownloadOnly || p.Width != 0 || p.Height != 0 {
			t.Errorf("%s: Validate = %v, probe %+v; want accepted, download-only, no size", c.name, err, p)
			continue
		}
		r := store(t, s, "x.img", c.mediaType, c.data)
		if d := r.Publication.Descriptor; d.Exports != nil || d.Width != 0 {
			t.Errorf("%s: stored with exports %v, width %d; want none", c.name, d.Exports, d.Width)
		}
		_, err = s.Derive(context.Background(), r.Publication.ID, "fit-512", hfsc.PublishSpec{Audience: "aud-a"})
		var he *hfsc.Error
		if !errors.Is(err, hfsc.ErrMediaType) || !errors.As(err, &he) || he.Code != hfsc.CodeMediaType {
			t.Errorf("%s: Derive = %v; want media_type, never derived", c.name, err)
		}
	}
}

// TestProbes: the bounded probes of section 11 fill the descriptor.
func TestProbes(t *testing.T) {
	for _, c := range []struct {
		declared string
		data     []byte
		want     hfsc.Probe
	}{
		{"video/mp4", mp4Sample(), hfsc.Probe{MediaType: "video/mp4", Width: 640, Height: 360, Duration: 5 * time.Second, Codec: "avc1"}},
		{"video/webm", webmSample(), hfsc.Probe{MediaType: "video/webm", Width: 640, Height: 360, Duration: 2500 * time.Millisecond, Codec: "V_VP9"}},
		{"application/pdf", []byte(pdfSample), hfsc.Probe{MediaType: "application/pdf", Pages: 3}},
		{"image/png", pngOf(t, image.NewNRGBA(image.Rect(0, 0, 7, 3))), hfsc.Probe{MediaType: "image/png", Width: 7, Height: 3}},
		{"image/avif", append(ftyp("avif", "mif1"), 0, 0, 0, 0), hfsc.Probe{MediaType: "image/avif", DownloadOnly: true}},
		{"text/plain", []byte("plain"), hfsc.Probe{MediaType: "text/plain", Charset: "utf-8"}},
		{"application/octet-stream", []byte{1, 2}, hfsc.Probe{MediaType: "application/octet-stream", DownloadOnly: true}},
	} {
		p, err := validate(t, c.declared, c.data)
		if err != nil || p != c.want {
			t.Errorf("%s: %v, probe %+v, want %+v", c.declared, err, p, c.want)
		}
	}
}
