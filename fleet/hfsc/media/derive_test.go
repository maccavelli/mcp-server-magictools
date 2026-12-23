package media

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"log/slog"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

func viewOf(t *testing.T, s *hfsc.Store, p hfsc.Publication) image.Image {
	t.Helper()
	b := readAll(t, s, p.ID)
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("decode view %s: %v", p.Descriptor.MediaType, err)
	}
	return img
}

// TestOriginalUnchanged (row X5): the stored original keeps every byte,
// EXIF included, before and after a view is derived from it.
func TestOriginalUnchanged(t *testing.T) {
	s := newStore(t, nil)
	orig := withExif(t, jpegOf(t, halves(40, 20)), 6)
	r := store(t, s, "photo.jpg", "image/jpeg", orig)
	sum := sha256.Sum256(orig)
	if r.Publication.Descriptor.Digest != hfsc.Digest("sha256:"+hex.EncodeToString(sum[:])) {
		t.Fatalf("stored digest %s is not the original's", r.Publication.Descriptor.Digest)
	}
	if got := readAll(t, s, r.Publication.ID); !bytes.Equal(got, orig) {
		t.Fatalf("stored bytes differ from the original (%d vs %d bytes)", len(got), len(orig))
	}
	if _, err := s.Derive(context.Background(), r.Publication.ID, PresetFit512, hfsc.PublishSpec{Audience: "aud-a"}); err != nil {
		t.Fatalf("Derive: %v", err)
	}
	if got := readAll(t, s, r.Publication.ID); !bytes.Equal(got, orig) {
		t.Fatal("the original changed after a derivation")
	}
}

// TestDerivationCached (row X7): a view asked for twice is derived once and
// published again with the same digest and DerivedFrom; another preset of the
// same source is another view.
func TestDerivationCached(t *testing.T) {
	log := &eventLog{}
	s := newStore(t, log)
	src := store(t, s, "wide.png", "image/png", pngOf(t, halves(600, 300)))
	ctx, ps := context.Background(), hfsc.PublishSpec{Audience: "aud-a"}
	v1, err := s.Derive(ctx, src.Publication.ID, PresetFit512, ps)
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}
	v2, err := s.Derive(ctx, src.Publication.ID, PresetFit512, ps)
	if err != nil {
		t.Fatalf("second Derive: %v", err)
	}
	if v1.Descriptor.Digest != v2.Descriptor.Digest || v1.ID == v2.ID || v2.Descriptor.DerivedFrom != src.Publication.Descriptor.Digest {
		t.Fatalf("views %s/%s (ids equal %v), derived from %s", v1.Descriptor.Digest, v2.Descriptor.Digest, v1.ID == v2.ID, v2.Descriptor.DerivedFrom)
	}
	if b := viewOf(t, s, v1).Bounds(); b.Dx() != 512 || b.Dy() != 256 {
		t.Fatalf("fit-512 is %dx%d, want 512x256", b.Dx(), b.Dy())
	}
	v3, err := s.Derive(ctx, src.Publication.ID, PresetFit1568, ps)
	if err != nil {
		t.Fatalf("Derive view: %v", err)
	}
	if b := viewOf(t, s, v3).Bounds(); v3.Descriptor.Digest == v1.Descriptor.Digest || b.Dx() != 600 || b.Dy() != 300 {
		t.Fatalf("fit-1568: digest equal to fit-512's %v, %dx%d (want 600x300, never enlarged)", v3.Descriptor.Digest == v1.Descriptor.Digest, b.Dx(), b.Dy())
	}
	store(t, s, "sentinel.txt", "text/plain", []byte("sentinel"))
	log.waitFor(t, hfsc.EventCommitted, 2)
	if n := log.count(hfsc.EventDerived); n != 2 {
		t.Fatalf("EventDerived %d times for two derivations and one cached view", n)
	}
}

// TestExifOrientationApplied (row X8): a JPEG with EXIF Orientation 6 gives
// an upright view: 40×20 left-red, right-blue becomes 20×40, red on top.
func TestExifOrientationApplied(t *testing.T) {
	s := newStore(t, nil)
	src := store(t, s, "rotated.jpg", "image/jpeg", withExif(t, jpegOf(t, halves(40, 20)), 6))
	v, err := s.Derive(context.Background(), src.Publication.ID, PresetFit512, hfsc.PublishSpec{Audience: "aud-a"})
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}
	img := viewOf(t, s, v)
	if b := img.Bounds(); b.Dx() != 20 || b.Dy() != 40 {
		t.Fatalf("view is %dx%d, want 20x40 (rotated)", b.Dx(), b.Dy())
	}
	top, bottom := img.At(10, 5), img.At(10, 35)
	tr, _, tb, _ := top.RGBA()
	br, _, bb, _ := bottom.RGBA()
	if tr < tb || bb < br {
		t.Fatalf("view not upright: top %v, bottom %v; want red on top, blue below", top, bottom)
	}
}

// TestDerivationBounds (row X9): a derivation over 256 MiB of pixels at 8
// bytes a pixel is ErrTooLarge, and an animated WebP has no view; the
// original stays linkable either way.
func TestDerivationBounds(t *testing.T) {
	s := newStore(t, nil)
	ctx, ps := context.Background(), hfsc.PublishSpec{Audience: "aud-a"}
	big := store(t, s, "big.png", "image/png", pngHeader(6000, 6000, false))
	_, err := s.Derive(ctx, big.Publication.ID, PresetFit512, ps)
	var he *hfsc.Error
	if !errors.Is(err, hfsc.ErrTooLarge) || !errors.As(err, &he) || he.Code != hfsc.CodeTooLarge {
		t.Fatalf("6000x6000 view: %v, want too_large", err)
	}
	anim := store(t, s, "anim.webp", "image/webp", b64(t, webpAnimatedB64))
	if _, err := s.Derive(ctx, anim.Publication.ID, PresetFit512, ps); !errors.Is(err, errAnimated) {
		t.Fatalf("animated WebP view: %v, want the animated refusal", err)
	}
	for _, id := range []hfsc.PublicationID{big.Publication.ID, anim.Publication.ID} {
		if _, err := s.Stat(ctx, id); err != nil {
			t.Fatalf("original not linkable after a refused view: %v", err)
		}
	}
	still := store(t, s, "still.webp", "image/webp", b64(t, webpStillB64))
	if _, err := s.Derive(ctx, still.Publication.ID, PresetFit512, ps); err != nil {
		t.Fatalf("still WebP view: %v", err)
	}
}

// TestImagePresets (row G53): the image presets are hfsc_export's views,
// fit-512, fit-1024 and fit-1568, each bounding the longer side and never
// enlarging; any other name is ErrInvalid.
func TestImagePresets(t *testing.T) {
	want := []string{"fit-512", "fit-1024", "fit-1568"}
	if got := (ImageDeriver{}).Presets(hfsc.ClassImage); !slices.Equal(got, want) {
		t.Fatalf("image presets %v; want %v", got, want)
	}
	s := newStore(t, nil)
	ctx, ps := context.Background(), hfsc.PublishSpec{Audience: "aud-a"}
	wide := store(t, s, "wide.png", "image/png", pngOf(t, halves(2000, 1000)))
	for _, c := range []struct {
		preset string
		w, h   int
	}{{"fit-512", 512, 256}, {"fit-1024", 1024, 512}, {"fit-1568", 1568, 784}} {
		v, err := s.Derive(ctx, wide.Publication.ID, c.preset, ps)
		if err != nil {
			t.Fatalf("%s: %v", c.preset, err)
		}
		if b := viewOf(t, s, v).Bounds(); b.Dx() != c.w || b.Dy() != c.h {
			t.Fatalf("%s of 2000x1000 is %dx%d; want %dx%d", c.preset, b.Dx(), b.Dy(), c.w, c.h)
		}
	}
	small := store(t, s, "small.png", "image/png", pngOf(t, halves(600, 300)))
	v, err := s.Derive(ctx, small.Publication.ID, "fit-1024", ps)
	if err != nil {
		t.Fatalf("fit-1024 of 600x300: %v", err)
	}
	if b := viewOf(t, s, v).Bounds(); b.Dx() != 600 || b.Dy() != 300 {
		t.Fatalf("fit-1024 of 600x300 is %dx%d; want it never enlarged", b.Dx(), b.Dy())
	}
	if _, err := s.Derive(ctx, small.Publication.ID, "thumb-256", ps); !errors.Is(err, hfsc.ErrInvalid) {
		t.Fatalf("thumb-256: %v; want ErrInvalid", err)
	}
}

// syncBuf is a log sink safe for the store's goroutines.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (w *syncBuf) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.Write(p)
}

func (w *syncBuf) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.String()
}

// TestDerivePanicRecovered (row G57): a panic in the image deriver's decode
// path is recovered as not_media; the error carries neither the panic value
// nor any byte, and the engine's warning record names the source's digest.
func TestDerivePanicRecovered(t *testing.T) {
	logs := &syncBuf{}
	q := hfsc.DefaultQuota()
	q.FreeFloorBytes, q.FreeFloorPercent = 0, 0
	v, _ := Default()
	panicking := ImageDeriver{decode: func(string, io.Reader) (image.Image, error) { panic("canarypanic") }}
	s, err := hfsc.New(context.Background(), hfsc.Options{Root: filepath.Join(t.TempDir(), "root"), Namespace: "media-test",
		Quota: &q, Validator: v, Derivers: []hfsc.Deriver{panicking},
		Logger: slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))})
	if err != nil {
		t.Fatalf("hfsc.New: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	src := store(t, s, "p.png", "image/png", pngOf(t, halves(40, 20)))
	_, err = s.Derive(context.Background(), src.Publication.ID, PresetFit512, hfsc.PublishSpec{Audience: "aud-a"})
	var he *hfsc.Error
	if !errors.Is(err, hfsc.ErrNotMedia) || !errors.As(err, &he) || he.Code != hfsc.CodeNotMedia {
		t.Fatalf("Derive with a panicking decoder: %v; want not_media", err)
	}
	if strings.Contains(err.Error(), "canarypanic") {
		t.Fatalf("the error carries the panic value: %v", err)
	}
	// Row O1 (owner ruling 2026-12-22, "Class and preset only (Recommended)"):
	// the warning record names the class and the preset, and carries no
	// digest, no hex run of digest length and no panic value.
	out := logs.String()
	if !strings.Contains(out, "hfsc: derive: the source did not decode") ||
		!strings.Contains(out, "class=image") || !strings.Contains(out, "preset="+PresetFit512) {
		t.Fatalf("the log has no warning record naming the class and the preset:\n%s", out)
	}
	digest := string(src.Publication.Descriptor.Digest)
	if strings.Contains(out, digest) || strings.Contains(out, strings.TrimPrefix(digest, "sha256:")) ||
		hexRun.MatchString(out) || strings.Contains(out, "canarypanic") {
		t.Fatalf("the log carries a digest, a hex run or the panic value:\n%s", out)
	}
}

// hexRun is a run of 64 hex digits, the length of a SHA-256 digest.
var hexRun = regexp.MustCompile(`[0-9a-fA-F]{64}`)

// fakeObject is an hfsc.Object over a byte slice, for FuzzDerive.
type fakeObject struct {
	*bytes.Reader
	d hfsc.Descriptor
}

func (o fakeObject) Close() error                { return nil }
func (o fakeObject) Descriptor() hfsc.Descriptor { return o.d }

// FuzzDerive (row G57): the image deriver never panics, recovered or not, on
// any input of the four still types, and a view it makes is an image of at
// most 512 pixels a side. Inputs over a megapixel are skipped; the pixel bound
// is row X9's test.
func FuzzDerive(f *testing.F) {
	types := []string{typeJPEG, typePNG, typeGIF, typeWebP}
	img := halves(8, 4)
	seeds := [][]byte{pngOf(f, img), jpegOf(f, img), gifOf(f, img), b64(f, webpStillB64), b64(f, webpAnimatedB64),
		withExif(f, jpegOf(f, img), 6)}
	for _, seed := range seeds {
		for i := range types {
			f.Add(uint8(i), seed) //nolint:gosec // G115: four types
		}
	}
	f.Fuzz(func(t *testing.T, which uint8, data []byte) {
		ess := types[int(which)%len(types)]
		if cfg, err := decodeConfig(ess, bytes.NewReader(data)); err == nil && int64(cfg.Width)*int64(cfg.Height) > 1<<20 {
			t.Skip("over a megapixel")
		}
		obj := fakeObject{bytes.NewReader(data), hfsc.Descriptor{MediaType: ess, Size: int64(len(data))}}
		rc, spec, err := ImageDeriver{}.Derive(context.Background(), obj, PresetFit512)
		if errors.Is(err, errDecoderPanic) {
			t.Fatalf("a decoder panicked on this %s input (recovered as not_media): %v", ess, err)
		}
		if err != nil {
			return
		}
		view, rerr := io.ReadAll(rc)
		if rerr != nil || int64(len(view)) != spec.Size {
			t.Fatalf("view read: %v, %d bytes, spec size %d", rerr, len(view), spec.Size)
		}
		got, format, derr := image.Decode(bytes.NewReader(view))
		if derr != nil || "image/"+format != spec.MediaType {
			t.Fatalf("view does not decode as its declared %s: %v (%s)", spec.MediaType, derr, format)
		}
		if b := got.Bounds(); b.Dx() > 512 || b.Dy() > 512 {
			t.Fatalf("fit-512 view is %dx%d", b.Dx(), b.Dy())
		}
	})
}

// fakeVideoDeriver is a video deriver for the contract test: its output for
// each preset is out (an image unless a case says otherwise), declared as
// mediaType.
type fakeVideoDeriver struct {
	presets   []string
	mediaType string
	out       []byte
}

func (d fakeVideoDeriver) Presets(class hfsc.MediaClass) []string {
	if class == hfsc.ClassVideo {
		return d.presets
	}
	return nil
}

func (d fakeVideoDeriver) Derive(context.Context, hfsc.Object, string) (io.ReadCloser, hfsc.IngestSpec, error) {
	return io.NopCloser(bytes.NewReader(d.out)), hfsc.IngestSpec{MediaType: d.mediaType}, nil
}

// TestVideoDeriverContract (row P7): a deriver listing the three video
// presets whose output is an image meets the contract; one that omits a
// preset, or whose output is not an image, does not.
func TestVideoDeriverContract(t *testing.T) {
	s := newStore(t, nil)
	clip := store(t, s, "clip.mp4", "video/mp4", mp4Sample())
	if clip.Publication.Descriptor.Exports != nil {
		t.Fatalf("a video is exported to a model: %v", clip.Publication.Descriptor.Exports)
	}
	obj, err := s.Open(context.Background(), clip.Publication.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := obj.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	}()
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, halves(4, 4), nil); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		d    fakeVideoDeriver
		ok   bool
	}{
		{"keyframes as JPEG", fakeVideoDeriver{VideoPresets(), "image/jpeg", jpg.Bytes()}, true},
		{"missing contact-sheet", fakeVideoDeriver{VideoPresets()[:2], "image/jpeg", jpg.Bytes()}, false},
		{"output is video", fakeVideoDeriver{VideoPresets(), "video/mp4", mp4Sample()}, false},
		{"declared image, bytes video", fakeVideoDeriver{VideoPresets(), "image/jpeg", mp4Sample()}, false},
	} {
		err := CheckVideoDeriver(context.Background(), c.d, obj)
		if (err == nil) != c.ok {
			t.Errorf("%s: CheckVideoDeriver = %v, want ok %v", c.name, err, c.ok)
		}
	}
	if presets := (ImageDeriver{}).Presets(hfsc.ClassVideo); presets != nil {
		t.Fatalf("the image deriver lists video presets %v", presets)
	}
}
