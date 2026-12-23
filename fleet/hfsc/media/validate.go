package media

import (
	"context"
	"encoding/binary"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"image"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

const (
	sniffLen   = 512     // what net/http's sniffer reads
	syncScan   = 4 << 10 // the MPEG frame-sync search (section 11)
	probeHead  = 1 << 20 // the ISO-BMFF, EBML and PDF probes' bound (section 11)
	jsonDepth  = 64      // the JSON token scan's depth bound (section 11)
	maxSide    = 16384   // row X4
	maxPixels  = 40_000_000
	scanChunk  = 64 << 10
	typeJPEG   = "image/jpeg"
	typePNG    = "image/png"
	typeGIF    = "image/gif"
	typeWebP   = "image/webp"
	typeMP4    = "video/mp4"
	typeWebM   = "video/webm"
	typeOctets = "application/octet-stream"
	typePDF    = "application/pdf"
)

// Validator implements hfsc.Validator with section 11's allowlist and
// sniff-compatibility table (rows X1, X2, X4, X6, X11, G45).
type Validator struct{}

var _ hfsc.Validator = Validator{}

// Validate checks the declared type against the class allowlist and the
// table, reading the staged object; it returns the probe of what it found.
// An HTML page, whatever was declared, is hfsc.ErrNotMedia; any other refusal
// wraps hfsc.ErrMediaType. A probe that fails leaves its field absent.
func (Validator) Validate(ctx context.Context, p hfsc.Policy, declared string, staged io.ReaderAt, size int64) (hfsc.Probe, error) {
	ess := essence(declared)
	if !slices.Contains(p.AllowTypes, ess) {
		return hfsc.Probe{}, fmt.Errorf("%w: %s is not allowed for the %s class", hfsc.ErrMediaType, ess, p.Class)
	}
	head, err := readHead(staged, size, syncScan)
	if err != nil {
		return hfsc.Probe{}, err
	}
	sniffed := essence(http.DetectContentType(head[:min(len(head), sniffLen)]))
	if sniffed == "text/html" {
		return hfsc.Probe{}, fmt.Errorf("media: the content is an HTML page: %w", hfsc.ErrNotMedia)
	}
	probe := hfsc.Probe{MediaType: ess}
	if err := accept(ctx, ess, sniffed, head, staged, size, &probe); err != nil {
		return hfsc.Probe{}, fmt.Errorf("%w: %s: %w", hfsc.ErrMediaType, ess, err)
	}
	fillProbe(ess, staged, size, &probe)
	return probe, nil
}

// essence is a media type without its parameters, lower-cased.
func essence(mediaType string) string {
	if t, _, err := mime.ParseMediaType(mediaType); err == nil {
		return t
	}
	t, _, _ := strings.Cut(mediaType, ";")
	return strings.ToLower(strings.TrimSpace(t))
}

// readHead reads up to n bytes from the start of the staged object.
func readHead(r io.ReaderAt, size int64, n int) ([]byte, error) {
	buf := make([]byte, min(int64(n), size))
	if _, err := r.ReadAt(buf, 0); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("media: read staged object: %w", err)
	}
	return buf, nil
}

var (
	errSniff   = errors.New("the content does not match the declared type")
	errPixels  = errors.New("the image is over 40 megapixels or 16,384 pixels on a side")
	errNoRow   = errors.New("no row of section 11 accepts this type")
	errUTF8    = errors.New("the content is not valid UTF-8")
	errJSONEnd = errors.New("the JSON content is not exactly one value")
	errDepth   = errors.New("the JSON content is nested deeper than 64")
)

// accept applies the row of section 11's table for the declared essence.
func accept(ctx context.Context, ess, sniffed string, head []byte, staged io.ReaderAt, size int64, probe *hfsc.Probe) error {
	switch ess {
	case typeJPEG, typePNG, typeGIF, typeWebP:
		if sniffed != ess {
			return errSniff
		}
		return checkPixels(ess, staged, size, probe)
	case "image/avif", "image/heic":
		probe.DownloadOnly = true
		return want(ftypAny(head, avifBrands[:]))
	case typeMP4, "audio/mp4":
		return want(sniffed == typeMP4 || ftypAny(head, mp4Brands[:]))
	case typeWebM:
		return want(sniffed == typeWebM || ebmlDocType(head) == "webm")
	case "audio/mpeg":
		return want(sniffed == "audio/mpeg" || mpegFrameSync(head))
	case "audio/wav", "audio/wave", "audio/x-wav":
		return want(sniffed == "audio/wave")
	case "audio/ogg":
		return want(sniffed == "application/ogg")
	case typePDF:
		return want(sniffed == typePDF)
	case "text/plain", "text/markdown", "text/csv":
		if sniffed != "text/plain" {
			return errSniff
		}
		probe.Charset = "utf-8"
		return validUTF8(ctx, staged, size)
	case "application/json", "application/x-ndjson":
		probe.Charset = "utf-8"
		return jsonScan(ctx, staged, size, ess == "application/x-ndjson")
	case typeOctets:
		probe.DownloadOnly = true
		return nil
	}
	return errNoRow
}

func want(ok bool) error {
	if ok {
		return nil
	}
	return errSniff
}

// checkPixels refuses an image over the pixel bound from its header alone,
// before any decode (row X4), and records its size. A header that does not
// decode leaves the size absent (row X11) and cannot be held to the bound, so
// the image fails closed: stored download-only, never derived or exported
// (row G56).
func checkPixels(ess string, staged io.ReaderAt, size int64, probe *hfsc.Probe) error {
	cfg, err := decodeConfig(ess, io.NewSectionReader(staged, 0, size))
	if err == nil && (cfg.Width > maxSide || cfg.Height > maxSide || int64(cfg.Width)*int64(cfg.Height) > maxPixels) {
		return errPixels
	}
	if err == nil {
		probe.Width, probe.Height = cfg.Width, cfg.Height
	}
	probe.DownloadOnly = err != nil
	return nil
}

// avifBrands are the ISO-BMFF brands section 11 accepts for AVIF and HEIC.
var avifBrands = [...]string{"avif", "avis", "heic", "heix", "mif1"}

// mp4Brands are the ISO-BMFF compatible brands accepted for video/mp4 and
// audio/mp4 when the sniffer does not say video/mp4.
var mp4Brands = [...]string{"isom", "iso2", "iso3", "iso4", "iso5", "iso6", "iso8", "mp41", "mp42", "mp71", "avc1",
	"dash", "M4V ", "M4A ", "M4B ", "M4P ", "f4v ", "f4a ", "3gp4", "3gp5", "3gp6", "3g2a"}

// ftypAny reports whether an ISO-BMFF head opens with an ftyp box whose
// major or compatible brands include one of brands.
func ftypAny(head []byte, brands []string) bool {
	if len(head) < 16 || string(head[4:8]) != "ftyp" {
		return false
	}
	end := min(int(binary.BigEndian.Uint32(head[0:4])), len(head))
	if slices.Contains(brands, string(head[8:12])) {
		return true
	}
	for i := 16; i+4 <= end; i += 4 {
		if slices.Contains(brands, string(head[i:i+4])) {
			return true
		}
	}
	return false
}

// mpegFrameSync reports a valid MPEG audio frame header in head: 11 set sync
// bits, a version other than the reserved one, a layer other than the
// reserved one, and a bitrate index other than free (0) and bad (15).
func mpegFrameSync(head []byte) bool {
	for i := 0; i+3 <= len(head); i++ {
		b1, b2 := head[i+1], head[i+2]
		if head[i] != 0xFF || b1&0xE0 != 0xE0 {
			continue
		}
		version, layer, bitrate := (b1>>3)&3, (b1>>1)&3, b2>>4
		if version != 1 && layer != 0 && bitrate != 0 && bitrate != 15 {
			return true
		}
	}
	return false
}

// validUTF8 reads the whole object and reports whether it is valid UTF-8; a
// rune split across reads is carried to the next.
func validUTF8(ctx context.Context, r io.ReaderAt, size int64) error {
	var carry []byte
	buf := make([]byte, scanChunk)
	for off := int64(0); off < size; {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := r.ReadAt(buf[:min(int64(len(buf)), size-off)], off)
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if n == 0 {
			return io.ErrUnexpectedEOF
		}
		off += int64(n)
		data := make([]byte, 0, len(carry)+n)
		data = append(append(data, carry...), buf[:n]...)
		cut := len(data)
		for back := 1; back <= utf8.UTFMax-1 && back <= len(data); back++ {
			if utf8.RuneStart(data[len(data)-back]) {
				if !utf8.FullRune(data[len(data)-back:]) {
					cut = len(data) - back
				}
				break
			}
		}
		if !utf8.Valid(data[:cut]) {
			return errUTF8
		}
		carry = append([]byte(nil), data[cut:]...)
	}
	if len(carry) > 0 {
		return errUTF8
	}
	return nil
}

// jsonScan tokenizes the whole object with jsontext: valid UTF-8, nesting at
// most jsonDepth, and exactly one value (application/json) or any number of
// values (application/x-ndjson). Duplicate names are not its concern.
func jsonScan(ctx context.Context, r io.ReaderAt, size int64, many bool) error {
	dec := jsontext.NewDecoder(io.NewSectionReader(r, 0, size), jsontext.AllowDuplicateNames(true))
	values := 0
	for i := 0; ; i++ {
		if i%4096 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		_, err := dec.ReadToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("the JSON content does not scan: %w", err)
		}
		if dec.StackDepth() > jsonDepth {
			return errDepth
		}
		if dec.StackDepth() == 0 {
			values++ // a top-level value just ended
		}
	}
	if values == 1 || many {
		return nil
	}
	return errJSONEnd
}

// decodeConfig reads an image header of a type the table accepts.
func decodeConfig(ess string, r io.Reader) (image.Config, error) {
	switch ess {
	case typeJPEG:
		return jpegConfig(r)
	case typePNG:
		return pngConfig(r)
	case typeGIF:
		return gifConfig(r)
	case typeWebP:
		return webpConfig(r)
	}
	return image.Config{}, errNoRow
}
