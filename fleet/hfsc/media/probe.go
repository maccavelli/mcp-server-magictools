package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"regexp"
	"strconv"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// fillProbe adds what the bounded probes of section 11 find: ISO-BMFF and
// EBML duration, size and codec, and a PDF's page count. Images and text are
// probed while they are checked. A probe that fails leaves its fields absent
// (row X11).
func fillProbe(ess string, staged io.ReaderAt, size int64, probe *hfsc.Probe) {
	switch ess {
	case typeMP4, "audio/mp4":
		if head, err := readHead(staged, size, probeHead); err == nil {
			isoProbe(head, probe)
		}
	case typeWebM:
		if head, err := readHead(staged, size, probeHead); err == nil {
			ebmlProbe(head, probe)
		}
	case typePDF:
		probe.Pages = pdfPages(staged, size)
	}
}

// box is one ISO-BMFF box inside a bounded buffer.
type box struct {
	typ  string
	body []byte
}

// boxes splits buf into its boxes; a box that runs past buf ends the list.
func boxes(buf []byte) []box {
	var out []box
	for len(buf) >= 8 {
		size := uint64(binary.BigEndian.Uint32(buf[0:4]))
		typ, hdr := string(buf[4:8]), uint64(8)
		switch size {
		case 0:
			size = uint64(len(buf))
		case 1:
			if len(buf) < 16 {
				return out
			}
			size, hdr = binary.BigEndian.Uint64(buf[8:16]), 16
		}
		if size < hdr || size > uint64(len(buf)) {
			return out
		}
		out = append(out, box{typ, buf[hdr:size]})
		buf = buf[size:]
	}
	return out
}

func child(b []byte, typ string) []byte {
	for _, c := range boxes(b) {
		if c.typ == typ {
			return c.body
		}
	}
	return nil
}

// isoProbe reads the movie header's duration, and the first video track's
// width, height and sample-entry codec (else the first track's codec), from
// a moov box inside the head.
func isoProbe(head []byte, probe *hfsc.Probe) {
	moov := child(head, "moov")
	if moov == nil {
		return
	}
	if d, ok := mvhdDuration(child(moov, "mvhd")); ok {
		probe.Duration = d
	}
	for _, t := range boxes(moov) {
		if t.typ != "trak" {
			continue
		}
		codec := stsdCodec(child(child(child(child(t.body, "mdia"), "minf"), "stbl"), "stsd"))
		if probe.Codec == "" {
			probe.Codec = codec
		}
		if w, h := tkhdSize(child(t.body, "tkhd")); w > 0 && h > 0 {
			probe.Width, probe.Height, probe.Codec = w, h, codec
			return
		}
	}
}

func mvhdDuration(b []byte) (time.Duration, bool) {
	var scale, dur uint64
	switch {
	case len(b) >= 20 && b[0] == 0:
		scale, dur = uint64(binary.BigEndian.Uint32(b[12:16])), uint64(binary.BigEndian.Uint32(b[16:20]))
	case len(b) >= 32 && b[0] == 1:
		scale, dur = uint64(binary.BigEndian.Uint32(b[20:24])), binary.BigEndian.Uint64(b[24:32])
	default:
		return 0, false
	}
	return scaled(dur, scale)
}

// scaled converts dur units of 1/scale seconds, refusing an overflow.
func scaled(dur, scale uint64) (time.Duration, bool) {
	if scale == 0 || dur/scale > uint64(math.MaxInt64/int64(time.Second)) {
		return 0, false
	}
	secs, rem := dur/scale, dur%scale
	return time.Duration(secs)*time.Second + time.Duration(rem*uint64(time.Second)/scale), true //nolint:gosec // G115: secs is bounded above
}

func tkhdSize(b []byte) (int, int) {
	off := 76
	if len(b) > 0 && b[0] == 1 {
		off = 88
	}
	if len(b) < off+8 {
		return 0, 0
	}
	return int(binary.BigEndian.Uint32(b[off:off+4]) >> 16), int(binary.BigEndian.Uint32(b[off+4:off+8]) >> 16)
}

func stsdCodec(b []byte) string {
	if len(b) < 16 {
		return ""
	}
	return string(bytes.TrimRight(b[12:16], " \x00"))
}

// EBML element IDs (with their length markers) that the WebM probe reads.
const (
	ebmlHeader   = 0x1A45DFA3
	ebmlDocTypeE = 0x4282
	ebmlSegment  = 0x18538067
	ebmlInfo     = 0x1549A966
	ebmlScale    = 0x2AD7B1
	ebmlDuration = 0x4489
	ebmlTracks   = 0x1654AE6B
	ebmlTrack    = 0xAE
	ebmlCodecID  = 0x86
	ebmlVideo    = 0xE0
	ebmlWidth    = 0xB0
	ebmlHeight   = 0xBA
)

// element is one EBML element inside a bounded buffer.
type element struct {
	id   uint32
	body []byte
}

// vint reads an EBML variable-length integer; keep leaves the length marker
// in (an ID). An all-ones size is unknown and reported as -1.
func vint(b []byte, keep bool) (uint64, int) {
	if len(b) == 0 || b[0] == 0 {
		return 0, 0
	}
	n := 1
	for mask := byte(0x80); b[0]&mask == 0; mask >>= 1 {
		n++
	}
	if n > 8 || len(b) < n {
		return 0, 0
	}
	v := uint64(b[0])
	if !keep {
		v &= uint64(0xFF >> n)
	}
	ones := v == uint64(0xFF>>n)
	for _, c := range b[1:n] {
		v = v<<8 | uint64(c)
		ones = ones && c == 0xFF
	}
	if !keep && ones {
		return math.MaxUint64, n
	}
	return v, n
}

// elements splits buf into its EBML elements; an unknown size runs to the
// end of buf, and an element that runs past buf is cut at its end.
func elements(buf []byte) []element {
	var out []element
	for len(buf) > 0 {
		id, n := vint(buf, true)
		if n == 0 || n > 4 {
			return out
		}
		size, m := vint(buf[n:], false)
		if m == 0 {
			return out
		}
		start := n + m
		end := uint64(len(buf))
		if size != math.MaxUint64 && size <= end-uint64(start) { //nolint:gosec // G115: start is a header length, 2 to 12
			end = uint64(start) + size //nolint:gosec // G115: as above
		}
		out = append(out, element{uint32(id), buf[start:end]}) //nolint:gosec // G115: an ID is at most 4 bytes
		buf = buf[end:]
	}
	return out
}

func ebmlChild(b []byte, id uint32) []byte {
	for _, e := range elements(b) {
		if e.id == id {
			return e.body
		}
	}
	return nil
}

// ebmlDocType returns the DocType of an EBML header at the start of head.
func ebmlDocType(head []byte) string {
	els := elements(head)
	if len(els) == 0 || els[0].id != ebmlHeader {
		return ""
	}
	return string(ebmlChild(els[0].body, ebmlDocTypeE))
}

func ebmlUint(b []byte) uint64 {
	var v uint64
	for _, c := range b[:min(len(b), 8)] {
		v = v<<8 | uint64(c)
	}
	return v
}

// ebmlProbe reads Segment/Info's duration and the first video track's pixel
// size and codec ID.
func ebmlProbe(head []byte, probe *hfsc.Probe) {
	seg := ebmlChild(head, ebmlSegment)
	if seg == nil {
		return
	}
	if info := ebmlChild(seg, ebmlInfo); info != nil {
		scale := uint64(1_000_000)
		if s := ebmlChild(info, ebmlScale); len(s) > 0 {
			scale = ebmlUint(s)
		}
		var units float64
		switch d := ebmlChild(info, ebmlDuration); len(d) {
		case 4:
			units = float64(math.Float32frombits(binary.BigEndian.Uint32(d)))
		case 8:
			units = math.Float64frombits(binary.BigEndian.Uint64(d))
		}
		if ns := units * float64(scale); ns > 0 && ns < math.MaxInt64 {
			probe.Duration = time.Duration(ns)
		}
	}
	for _, t := range elements(ebmlChild(seg, ebmlTracks)) {
		if t.id != ebmlTrack {
			continue
		}
		codec := string(ebmlChild(t.body, ebmlCodecID))
		if probe.Codec == "" {
			probe.Codec = codec
		}
		if v := ebmlChild(t.body, ebmlVideo); v != nil {
			w, h := ebmlUint(ebmlChild(v, ebmlWidth)), ebmlUint(ebmlChild(v, ebmlHeight))
			if w > 0 && h > 0 && w <= maxSide*4 && h <= maxSide*4 {
				probe.Width, probe.Height, probe.Codec = int(w), int(h), codec
				return
			}
		}
	}
}

// pdfPages returns the largest /Count of a /Type /Pages dictionary in the
// first and last MiB of a PDF, the page tree's root; 0 when none is found
// there (a compressed object stream, for one).
func pdfPages(staged io.ReaderAt, size int64) int {
	pagesRe := regexp.MustCompile(`/Type\s*/Pages\b`)
	countRe := regexp.MustCompile(`/Count\s+(\d{1,9})`)
	best := 0
	for _, off := range []int64{0, max(size-probeHead, 0)} {
		buf := make([]byte, min(size-off, probeHead))
		if _, err := staged.ReadAt(buf, off); err != nil && !errors.Is(err, io.EOF) {
			continue
		}
		for _, loc := range pagesRe.FindAllIndex(buf, -1) {
			window := buf[max(loc[0]-512, 0):min(loc[1]+512, len(buf))]
			for _, m := range countRe.FindAllSubmatch(window, -1) {
				if n, err := strconv.Atoi(string(m[1])); err == nil && n > best {
					best = n
				}
			}
		}
	}
	return best
}
