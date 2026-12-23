package hfscmcp

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// The three resource forms of section 10.
const (
	kindObject = iota
	kindManifest
	kindPart
)

// target is a parsed HFSC resource URI.
type target struct {
	id    hfsc.PublicationID
	kind  int
	index int64
}

func objectURI(authority string, id hfsc.PublicationID) string {
	return "mcp://" + authority + "/hfsc/" + string(id)
}

// parseURI reads mcp://<authority>/hfsc/<publication>[/manifest|/parts/<n>]
// for this process's authority. Anything else is not found (row M9).
func parseURI(authority, uri string) (target, bool) {
	rest, ok := strings.CutPrefix(uri, "mcp://"+authority+"/hfsc/")
	if !ok || authority == "" {
		return target{}, false
	}
	id, tail, _ := strings.Cut(rest, "/")
	if !isPublicationID(id) {
		return target{}, false
	}
	tg := target{id: hfsc.PublicationID(id)}
	switch {
	case tail == "" && !strings.HasSuffix(rest, "/"):
		tg.kind = kindObject
	case tail == "manifest":
		tg.kind = kindManifest
	case strings.HasPrefix(tail, "parts/"):
		n := strings.TrimPrefix(tail, "parts/")
		if n == "" || len(n) > 15 || (len(n) > 1 && n[0] == '0') || strings.Trim(n, "0123456789") != "" {
			return target{}, false
		}
		v, err := strconv.ParseInt(n, 10, 64)
		if err != nil {
			return target{}, false
		}
		tg.kind, tg.index = kindPart, v
	default:
		return target{}, false
	}
	return tg, true
}

func isPublicationID(s string) bool {
	if len(s) != 32 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// escapedLen is section 10's scan (rows M2, M6): an upper bound of a valid
// UTF-8 string's JSON-escaped length, whatever the encoder does. Control
// characters count 6 bytes, " and \ 2, <, >, &, U+2028 and U+2029 6, and any
// other rune its UTF-8 length.
func escapedLen(b []byte) int64 {
	var n int64
	for i := 0; i < len(b); {
		r, size := utf8.DecodeRune(b[i:])
		i += size
		switch {
		case r < 0x20, r == '<', r == '>', r == '&', r == '\u2028', r == '\u2029':
			n += 6
		case r == '"', r == '\\':
			n += 2
		default:
			n += int64(size)
		}
	}
	return n
}
