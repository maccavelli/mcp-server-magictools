package hfsc

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const maxName = 255

// ErrInvalid is an invalid argument: a host-supplied name that is not NFC or
// breaks Appendix A.1, an operation key, size, digest, annotation or audience
// that breaks A.1, a SourceKey given to Ingest, a nil Source, an unusable root
// or part size. Every such refusal wraps it, so callers match it with
// errors.Is. It has no catalog code; a broker answers it with JSON-RPC -32602
// (row G15).
var ErrInvalid = errors.New("hfsc: invalid argument")

// forbiddenRune reports the runes Appendix A.1 refuses in a display name: C0
// and C1 controls (NUL included), '/', '\' and ':'.
func forbiddenRune(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || r == '/' || r == '\\' || r == ':'
}

// reservedDevice reports a Windows reserved device name, with or without an
// extension, compared case-insensitively.
func reservedDevice(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	base = strings.TrimRight(strings.ToUpper(base), " ")
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) {
		c := base[3]
		return c >= '0' && c <= '9'
	}
	if (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && len(base) > 3 {
		switch base[3:] {
		case "\u00b9", "\u00b2", "\u00b3":
			return true
		}
	}
	return false
}

// checkName validates a host-supplied display name (Appendix A.1, row G1). It
// is refused, never rewritten.
func checkName(name string) error {
	switch {
	case name == "" || len(name) > maxName:
		return fmt.Errorf("%w: name length %d outside 1-%d bytes", ErrInvalid, len(name), maxName)
	case !utf8.ValidString(name):
		return fmt.Errorf("%w: name is not UTF-8", ErrInvalid)
	case name == "." || name == "..":
		return fmt.Errorf("%w: name is a dot segment", ErrInvalid)
	case strings.ContainsFunc(name, forbiddenRune):
		return fmt.Errorf("%w: name holds a control character or separator", ErrInvalid)
	case reservedDevice(name):
		return fmt.Errorf("%w: name is a Windows reserved device name", ErrInvalid)
	case !norm.NFC.IsNormalString(name):
		return fmt.Errorf("%w: name is not NFC", ErrInvalid)
	}
	return nil
}

// NameFromOrigin derives a display name from an origin-controlled string (a
// URL path or a Content-Disposition file name): the final path segment,
// NFC-normalized, then sanitized per Appendix A.1; an empty result becomes
// <class>.<ext> (rows X10, G1, G47).
func NameFromOrigin(raw string, class MediaClass, mediaType string) string {
	if i := strings.LastIndexAny(raw, `/\`); i >= 0 {
		raw = raw[i+1:]
	}
	raw = strings.ToValidUTF8(raw, "_")
	raw = norm.NFC.String(raw)
	raw = strings.Map(func(r rune) rune {
		if forbiddenRune(r) {
			return '_'
		}
		return r
	}, raw)
	if raw == "." || raw == ".." {
		raw = ""
	}
	if reservedDevice(raw) {
		raw = "_" + raw
	}
	for len(raw) > maxName {
		_, size := utf8.DecodeLastRuneInString(raw)
		raw = raw[:len(raw)-size]
	}
	if raw == "" {
		return string(class) + "." + extOf(mediaType)
	}
	return raw
}

func extOf(mediaType string) string {
	switch mediaType {
	case "image/jpeg":
		return "jpg"
	case "image/png", "image/gif", "image/webp", "image/avif", "image/heic", "video/mp4", "video/webm",
		"audio/wav", "audio/ogg", "application/pdf", "text/csv", "application/json":
		_, sub, _ := strings.Cut(mediaType, "/")
		return sub
	case "audio/mpeg":
		return "mp3"
	case "audio/wave", "audio/x-wav":
		return "wav"
	case "audio/mp4":
		return "m4a"
	case "text/plain":
		return "txt"
	case "text/markdown":
		return "md"
	case "application/x-ndjson":
		return "ndjson"
	}
	return "bin"
}
