package media

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// policyOf returns the default policy of class.
func policyOf(t *testing.T, class hfsc.MediaClass) hfsc.Policy {
	t.Helper()
	for _, p := range hfsc.DefaultPolicies() {
		if p.Class == class {
			return p
		}
	}
	t.Fatalf("no policy for %q", class)
	return hfsc.Policy{}
}

// classOf returns the class whose default allowlist names mediaType.
func classOf(mediaType string) hfsc.MediaClass {
	for _, p := range hfsc.DefaultPolicies() {
		for _, a := range p.AllowTypes {
			if a == mediaType {
				return p.Class
			}
		}
	}
	return hfsc.ClassBinary
}

func validate(t *testing.T, declared string, data []byte) (hfsc.Probe, error) {
	t.Helper()
	return Validator{}.Validate(context.Background(), policyOf(t, classOf(essence(declared))), declared, bytes.NewReader(data), int64(len(data)))
}

// eventLog collects observer events in delivery order.
type eventLog struct {
	mu  sync.Mutex
	evs []hfsc.Event
}

func (l *eventLog) add(ev hfsc.Event) {
	l.mu.Lock()
	l.evs = append(l.evs, ev)
	l.mu.Unlock()
}

func (l *eventLog) count(kind hfsc.EventKind) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, ev := range l.evs {
		if ev.Kind == kind {
			n++
		}
	}
	return n
}

// waitFor waits until n events of kind have arrived; the bound detects a
// hang, it never measures timing.
func (l *eventLog) waitFor(t *testing.T, kind hfsc.EventKind, n int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for l.count(kind) < n {
		if time.Now().After(deadline) {
			t.Fatalf("%d %s events never arrived", n, kind)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// newStore opens an hfsc.Store under t.TempDir() with Default's validator and
// derivers; the free-space floor is off so a full test host does not refuse.
func newStore(t *testing.T, log *eventLog) *hfsc.Store {
	t.Helper()
	q := hfsc.DefaultQuota()
	q.FreeFloorBytes, q.FreeFloorPercent = 0, 0
	v, d := Default()
	opts := hfsc.Options{Root: filepath.Join(t.TempDir(), "root"), Namespace: "media-test", Quota: &q, Validator: v, Derivers: d}
	if log != nil {
		opts.Observer = log.add
	}
	s, err := hfsc.New(context.Background(), opts)
	if err != nil {
		t.Fatalf("hfsc.New: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return s
}

func opKey(t *testing.T) hfsc.OperationKey {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	return hfsc.OperationKey(hex.EncodeToString(b[:]))
}

func spec(t *testing.T, name, mediaType string, size int) hfsc.IngestSpec {
	return hfsc.IngestSpec{Name: name, MediaType: mediaType, Size: int64(size), OperationKey: opKey(t), Audience: "aud-a"}
}

func store(t *testing.T, s *hfsc.Store, name, mediaType string, data []byte) *hfsc.Receipt {
	t.Helper()
	r, err := s.Ingest(context.Background(), bytes.NewReader(data), spec(t, name, mediaType, len(data)))
	if err != nil {
		t.Fatalf("Ingest %s: %v", mediaType, err)
	}
	return r
}

func readAll(t *testing.T, s *hfsc.Store, id hfsc.PublicationID) []byte {
	t.Helper()
	o, err := s.Open(context.Background(), id)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer func() {
		if err := o.Close(); err != nil {
			t.Errorf("object Close: %v", err)
		}
	}()
	b, err := io.ReadAll(o)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return b
}

// halves is a w×h image, left half red and right half blue.
func halves(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.NRGBA{R: 255, A: 255}
			if x >= w/2 {
				c = color.NRGBA{B: 255, A: 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

func pngOf(t testing.TB, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func jpegOf(t testing.TB, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func gifOf(t testing.TB, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := gif.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// withExif inserts an APP1 EXIF segment holding IFD0 Orientation after SOI.
func withExif(t testing.TB, jpg []byte, orientation uint16) []byte {
	t.Helper()
	tiff := []byte{'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0}
	entry := make([]byte, 12)
	binary.LittleEndian.PutUint16(entry[0:2], 0x0112)
	binary.LittleEndian.PutUint16(entry[2:4], 3)
	binary.LittleEndian.PutUint32(entry[4:8], 1)
	binary.LittleEndian.PutUint16(entry[8:10], orientation)
	tiff = append(append(tiff, entry...), 0, 0, 0, 0)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	seg := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:4], uint16(len(payload)+2)) //nolint:gosec // G115: a few dozen bytes
	out := append([]byte{}, jpg[:2]...)
	out = append(append(out, seg...), payload...)
	return append(out, jpg[2:]...)
}

// pngHeader is a PNG signature and an IHDR chunk with a correct CRC, and no
// image data: DecodeConfig reads it, Decode fails.
func pngHeader(w, h uint32, corruptCRC bool) []byte {
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], w)
	binary.BigEndian.PutUint32(ihdr[4:8], h)
	ihdr[8], ihdr[9] = 8, 6 // 8-bit RGBA
	chunk := append([]byte("IHDR"), ihdr...)
	crc := crc32.ChecksumIEEE(chunk)
	if corruptCRC {
		crc++
	}
	out := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0d")
	out = append(out, chunk...)
	return binary.BigEndian.AppendUint32(out, crc)
}

// The smallest WebP files of the Modernizr feature tests: a 1×1 lossless
// still and a 1×1 animated one (VP8X with its animation flag).
const (
	webpStillB64    = "UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA=="
	webpAnimatedB64 = "UklGRlIAAABXRUJQVlA4WAoAAAASAAAAAAAAAAAAQU5JTQYAAAD/////AABBTk1GJgAAAAAAAAAAAAAAAAAAAGQAAABWUDhMDQAAAC8AAAAQBxAREYiI/gcA"
)

func b64(t testing.TB, s string) []byte {
	t.Helper()
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// isoBox builds one ISO-BMFF box.
func isoBox(typ string, body ...[]byte) []byte {
	b := bytes.Join(body, nil)
	out := binary.BigEndian.AppendUint32(nil, uint32(8+len(b))) //nolint:gosec // G115: test boxes are small
	return append(append(out, typ...), b...)
}

func ftyp(major string, compat ...string) []byte {
	return isoBox("ftyp", []byte(major), []byte{0, 0, 0, 0}, []byte(strings.Join(compat, "")))
}

// mp4Sample is an ftyp, then a moov with a 5 s movie header and one 640×360
// avc1 video track.
func mp4Sample() []byte {
	mvhd := make([]byte, 100)
	binary.BigEndian.PutUint32(mvhd[12:16], 1000)
	binary.BigEndian.PutUint32(mvhd[16:20], 5000)
	tkhd := make([]byte, 84)
	binary.BigEndian.PutUint32(tkhd[76:80], 640<<16)
	binary.BigEndian.PutUint32(tkhd[80:84], 360<<16)
	stsd := append([]byte{0, 0, 0, 0, 0, 0, 0, 1}, isoBox("avc1", make([]byte, 78))...)
	trak := isoBox("trak", isoBox("tkhd", tkhd), isoBox("mdia", isoBox("minf", isoBox("stbl", isoBox("stsd", stsd)))))
	return append(ftyp("isom", "isom", "mp41"), isoBox("moov", isoBox("mvhd", mvhd), trak)...)
}

// ebml builds one EBML element with a one-byte or eight-byte size.
func ebml(id uint32, body ...[]byte) []byte {
	b := bytes.Join(body, nil)
	idb := binary.BigEndian.AppendUint32(nil, id)
	for len(idb) > 1 && idb[0] == 0 {
		idb = idb[1:]
	}
	if len(b) < 127 {
		return append(append(idb, 0x80|byte(len(b))), b...)
	}
	size := binary.BigEndian.AppendUint64(nil, uint64(len(b)))
	size[0] = 0x01
	return append(append(idb, size...), b...)
}

// webmSample is an EBML header with DocType webm, then a Segment of unknown
// size holding a 2.5 s Info and one 640×360 V_VP9 track.
func webmSample() []byte {
	header := ebml(0x1A45DFA3, ebml(0x4286, []byte{1}), ebml(0x4282, []byte("webm")))
	dur := binary.BigEndian.AppendUint32(nil, math.Float32bits(2500))
	info := ebml(0x1549A966, ebml(0x2AD7B1, []byte{0x0F, 0x42, 0x40}), ebml(0x4489, dur))
	video := ebml(0xE0, ebml(0xB0, []byte{0x02, 0x80}), ebml(0xBA, []byte{0x01, 0x68}))
	tracks := ebml(0x1654AE6B, ebml(0xAE, ebml(0x86, []byte("V_VP9")), video))
	segment := append([]byte{0x18, 0x53, 0x80, 0x67, 0x01, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}, info...)
	return append(header, append(segment, tracks...)...)
}

const pdfSample = "%PDF-1.4\n1 0 obj << /Type /Catalog /Pages 2 0 R >> endobj\n" +
	"2 0 obj << /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n"

// mpegAfterJunk is a valid MPEG-1 Layer III frame header (128 kbit/s,
// 44.1 kHz) after 100 zero bytes, so only the frame-sync search finds it.
func mpegAfterJunk(header []byte) []byte {
	b := make([]byte, 100, 600)
	b = append(b, header...)
	return append(b, make([]byte, 400)...)
}

func nested(depth int) []byte {
	return []byte(strings.Repeat("[", depth) + strings.Repeat("]", depth))
}
