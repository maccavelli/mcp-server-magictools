package media

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"

	"golang.org/x/image/draw"
	"golang.org/x/image/webp"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// The image deriver's presets, the views hfsc_export names (section 10, row
// G53): each bounds the view's longer side, and never enlarges it.
const (
	PresetFit512  = "fit-512"
	PresetFit1024 = "fit-1024"
	PresetFit1568 = "fit-1568"
)

// presetEdge is a preset's longest side in pixels, 0 for an unknown preset.
func presetEdge(preset string) int {
	switch preset {
	case PresetFit512:
		return 512
	case PresetFit1024:
		return 1024
	case PresetFit1568:
		return 1568
	}
	return 0
}

const (
	maxViewBytes = 256 << 20 // width × height × 8 (section 11, row X9)
	jpegQuality  = 85
	exifScan     = 64 << 10
)

var (
	errAnimated     = errors.New("media: an animated WebP has no still view")
	errNoView       = errors.New("media: no view of this media type")
	errPreset       = errors.New("media: unknown preset")
	errDecoderPanic = errors.New("media: the image did not decode")
)

// ImageDeriver makes upright, scaled views of still images: stdlib decoders
// and x/image/webp, JPEG EXIF Orientation applied, Catmull-Rom scaling, JPEG
// at quality 85 or PNG when the view has alpha, a GIF's first frame (section
// 11, rows X7 to X9). The engine's Derive caches and publishes its views.
type ImageDeriver struct {
	// decode is row G57's test seam: nil (decodeImage) in production, set
	// only by this package's tests.
	decode func(ess string, r io.Reader) (image.Image, error)
}

var _ hfsc.Deriver = ImageDeriver{}

// Presets lists the image presets for the image class only.
func (ImageDeriver) Presets(class hfsc.MediaClass) []string {
	if class == hfsc.ClassImage {
		return []string{PresetFit512, PresetFit1024, PresetFit1568}
	}
	return nil
}

// Derive decodes src, applies its EXIF orientation, scales it to the preset
// and encodes the view. An image whose decoded pixels would exceed 256 MiB at
// 8 bytes a pixel is refused with hfsc.ErrTooLarge before any decode; an
// animated WebP is refused. A panic anywhere on the way is recovered as an
// error wrapping hfsc.ErrNotMedia that carries neither the panic value nor
// any byte (row G57).
func (dv ImageDeriver) Derive(ctx context.Context, src hfsc.Object, preset string) (rc io.ReadCloser, spec hfsc.IngestSpec, err error) {
	edge := presetEdge(preset)
	if edge == 0 {
		return nil, hfsc.IngestSpec{}, fmt.Errorf("%w %q: %w", errPreset, preset, hfsc.ErrInvalid)
	}
	defer func() {
		if recover() != nil {
			rc, spec, err = nil, hfsc.IngestSpec{}, fmt.Errorf("%w: %w", errDecoderPanic, hfsc.ErrNotMedia)
		}
	}()
	return dv.render(ctx, src, edge)
}

// render is Derive's work for a known preset's edge.
func (dv ImageDeriver) render(ctx context.Context, src hfsc.Object, edge int) (io.ReadCloser, hfsc.IngestSpec, error) {
	decode := dv.decode
	if decode == nil {
		decode = decodeImage
	}
	d := src.Descriptor()
	ess := essence(d.MediaType)
	switch ess {
	case typeJPEG, typePNG, typeGIF, typeWebP:
	default:
		return nil, hfsc.IngestSpec{}, errNoView
	}
	cfg, err := decodeConfig(ess, io.NewSectionReader(src, 0, d.Size))
	if err != nil {
		return nil, hfsc.IngestSpec{}, fmt.Errorf("media: image header: %w", err)
	}
	if int64(cfg.Width)*int64(cfg.Height)*8 > maxViewBytes {
		return nil, hfsc.IngestSpec{}, fmt.Errorf("media: %dx%d pixels: %w", cfg.Width, cfg.Height, hfsc.ErrTooLarge)
	}
	if ess == typeWebP && animatedWebP(src) {
		return nil, hfsc.IngestSpec{}, errAnimated
	}
	if err := ctx.Err(); err != nil {
		return nil, hfsc.IngestSpec{}, err
	}
	img, err := decode(ess, io.NewSectionReader(src, 0, d.Size))
	if err != nil {
		return nil, hfsc.IngestSpec{}, fmt.Errorf("media: decode: %w", err)
	}
	view := orient(scale(img, edge), exifOrientation(ess, src))
	var buf bytes.Buffer
	spec := hfsc.IngestSpec{MediaType: typeJPEG}
	if view.Opaque() {
		err = jpeg.Encode(&buf, view, &jpeg.Options{Quality: jpegQuality})
	} else {
		spec.MediaType = typePNG
		err = png.Encode(&buf, view)
	}
	if err != nil {
		return nil, hfsc.IngestSpec{}, fmt.Errorf("media: encode: %w", err)
	}
	spec.Size = int64(buf.Len())
	return io.NopCloser(bytes.NewReader(buf.Bytes())), spec, nil
}

func jpegConfig(r io.Reader) (image.Config, error) { return jpeg.DecodeConfig(r) }
func pngConfig(r io.Reader) (image.Config, error)  { return png.DecodeConfig(r) }
func gifConfig(r io.Reader) (image.Config, error)  { return gif.DecodeConfig(r) }
func webpConfig(r io.Reader) (image.Config, error) { return webp.DecodeConfig(r) }

// decodeImage decodes a still image; a GIF gives its first frame.
func decodeImage(ess string, r io.Reader) (image.Image, error) {
	switch ess {
	case typeJPEG:
		return jpeg.Decode(r)
	case typePNG:
		return png.Decode(r)
	case typeGIF:
		return gif.Decode(r)
	case typeWebP:
		return webp.Decode(r)
	}
	return nil, errNoView
}

// animatedWebP reports a VP8X header with its animation flag set.
func animatedWebP(r io.ReaderAt) bool {
	var h [21]byte
	if _, err := r.ReadAt(h[:], 0); err != nil {
		return false
	}
	return string(h[0:4]) == "RIFF" && string(h[8:12]) == "WEBP" && string(h[12:16]) == "VP8X" && h[20]&0x02 != 0
}

// scale fits img inside edge × edge with Catmull-Rom, never enlarging it.
func scale(img image.Image, edge int) *image.RGBA {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w > edge || h > edge {
		if w >= h {
			w, h = edge, max(1, h*edge/w)
		} else {
			w, h = max(1, w*edge/h), edge
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}

// orient applies an EXIF Orientation (1 to 8) to src.
func orient(src *image.RGBA, o int) *image.RGBA {
	if o < 2 || o > 8 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := w, h
	if o >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			var sx, sy int
			switch o {
			case 2:
				sx, sy = w-1-x, y
			case 3:
				sx, sy = w-1-x, h-1-y
			case 4:
				sx, sy = x, h-1-y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, h-1-x
			case 7:
				sx, sy = w-1-y, h-1-x
			case 8:
				sx, sy = w-1-y, x
			}
			copy(dst.Pix[dst.PixOffset(x, y):dst.PixOffset(x, y)+4], src.Pix[src.PixOffset(sx, sy):src.PixOffset(sx, sy)+4])
		}
	}
	return dst
}

// exifOrientation reads tag 0x0112 of a JPEG's EXIF IFD0 with a bounded
// parser over the first 64 KiB; 1 (upright) when there is none.
func exifOrientation(ess string, r io.ReaderAt) int {
	if ess != typeJPEG {
		return 1
	}
	buf := make([]byte, exifScan)
	n, err := r.ReadAt(buf, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return 1
	}
	buf = buf[:n]
	if len(buf) < 4 || buf[0] != 0xFF || buf[1] != 0xD8 {
		return 1
	}
	for i := 2; i+4 <= len(buf) && buf[i] == 0xFF; {
		marker, size := buf[i+1], int(binary.BigEndian.Uint16(buf[i+2:i+4]))
		if marker == 0xDA || size < 2 || i+2+size > len(buf) {
			return 1
		}
		seg := buf[i+4 : i+2+size]
		if marker == 0xE1 && len(seg) > 6 && string(seg[:6]) == "Exif\x00\x00" {
			return tiffOrientation(seg[6:])
		}
		i += 2 + size
	}
	return 1
}

// tiffOrientation reads Orientation from a TIFF header's IFD0.
func tiffOrientation(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 1
	}
	ifd := int(bo.Uint32(t[4:8]))
	if ifd < 8 || ifd+2 > len(t) {
		return 1
	}
	count := int(bo.Uint16(t[ifd : ifd+2]))
	for k := 0; k < count; k++ {
		e := ifd + 2 + 12*k
		if e+12 > len(t) {
			return 1
		}
		if bo.Uint16(t[e:e+2]) == 0x0112 && bo.Uint16(t[e+2:e+4]) == 3 {
			if v := int(bo.Uint16(t[e+8 : e+10])); v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}
