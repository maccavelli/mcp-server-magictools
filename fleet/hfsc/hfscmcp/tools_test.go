package hfscmcp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

// recordEscaped is section 10's escaping rule, computed here on its own:
// control characters 6 bytes, " and \ 2, <, >, &, U+2028 and U+2029 6, any
// other rune its UTF-8 length.
func recordEscaped(s string) int {
	n := 0
	for _, r := range s {
		switch {
		case r < 0x20, r == '<', r == '>', r == '&', r == '\u2028', r == '\u2029':
			n += 6
		case r == '"', r == '\\':
			n += 2
		default:
			n += utf8.RuneLen(r)
		}
	}
	return n
}

type readOut struct {
	Offset     int64 `json:"offset"`
	Length     int64 `json:"length"`
	NextOffset int64 `json:"next_offset"`
	Size       int64 `json:"size"`
	EOF        bool  `json:"eof"`
}

// TestReadToolEncodedBound (row M6): hfsc_read returns the raw text slice,
// cut at UTF-8 boundaries and shortened until its escaped form is at most
// 20,000 bytes, in a whole result under 24,000 bytes; structuredContent
// carries only the five numbers.
func TestReadToolEncodedBound(t *testing.T) {
	s := serve(t, 4<<20, storeOpts{}, Options{})
	cases := []struct {
		name string
		data []byte
	}{
		{"plain", bytes.Repeat([]byte("a"), 30_000)},
		{"<", bytes.Repeat([]byte("<"), 30_000)},
		{"&", bytes.Repeat([]byte("&"), 30_000)},
		{"U+2028", bytes.Repeat([]byte("\u2028"), 10_000)},
		{"quotes", bytes.Repeat([]byte(`"`), 30_000)},
		{"controls", bytes.Repeat([]byte{0x01}, 30_000)},
		{"mixed runes", bytes.Repeat([]byte("é<\u2028x"), 6_000)},
	}
	for _, c := range cases {
		_, uri := s.put(t, c.data, "text/plain")
		r := s.raw.tool(t, "hfsc_read", map[string]any{"uri": uri, "offset": 0, "length": 20_000}, "")
		res := decodeTool(t, c.name, r)
		if res.IsError || len(res.Content) != 1 || res.Content[0].Type != "text" {
			t.Fatalf("FAIL %s: isError %v, %d blocks", c.name, res.IsError, len(res.Content))
		}
		slice := res.Content[0].Text
		if !utf8.ValidString(slice) || !bytes.HasPrefix(c.data, []byte(slice)) || len(slice) == 0 {
			t.Errorf("FAIL %s: the slice is not a prefix of the object cut at a boundary", c.name)
		}
		if e := recordEscaped(slice); e > 20_000 {
			t.Errorf("FAIL %s: the slice escapes to %d bytes, over 20,000", c.name, e)
		}
		if r.ResultLen >= 24_000 {
			t.Errorf("FAIL %s: the encoded result is %d bytes, not under 24,000", c.name, r.ResultLen)
		}
		var out readOut
		if err := json.Unmarshal(res.StructuredContent, &out); err != nil {
			t.Fatalf("FAIL %s: structured %v", c.name, err)
		}
		want := readOut{Offset: 0, Length: int64(len(slice)), NextOffset: int64(len(slice)), Size: int64(len(c.data)), EOF: len(slice) == len(c.data)}
		if out != want {
			t.Errorf("FAIL %s: structured %+v, want %+v", c.name, out, want)
		}
		if strings.Contains(string(res.StructuredContent), slice[:min(len(slice), 16)]) && c.name == "plain" {
			t.Errorf("FAIL %s: the slice is duplicated in structuredContent", c.name)
		}
	}
	// A whole small object: eof.
	_, uri := s.put(t, []byte("short"), "text/plain")
	res := decodeTool(t, "short", s.raw.tool(t, "hfsc_read", map[string]any{"uri": uri}, ""))
	var out readOut
	_ = json.Unmarshal(res.StructuredContent, &out)
	if res.IsError || res.Content[0].Text != "short" || !out.EOF || out.NextOffset != 5 {
		t.Errorf("FAIL short read: %+v %+v", res, out)
	}
}

type findOut struct {
	Matches []struct {
		Offset  int64  `json:"offset"`
		Length  int64  `json:"length"`
		Snippet string `json:"snippet"`
	} `json:"matches"`
	Truncated    bool  `json:"truncated"`
	ScannedBytes int64 `json:"scanned_bytes"`
}

// TestFindBounds (row M11): hfsc_find runs RE2 in linear time with bounded
// pattern, match count and context: max_matches above 100, a pattern over 256
// bytes and context_bytes above 400 are refused; matches stop at max_matches
// (truncated); a pathological pattern returns; a snippet is at most twice the
// context plus the match.
func TestFindBounds(t *testing.T) {
	s := serve(t, 4<<20, storeOpts{}, Options{})
	text := bytes.Repeat([]byte("hay hay needle hay "), 300)
	_, uri := s.put(t, text, "text/plain")
	find := func(args map[string]any) toolResult {
		args["uri"] = uri
		return decodeTool(t, "hfsc_find", s.raw.tool(t, "hfsc_find", args, ""))
	}
	for name, args := range map[string]map[string]any{
		"max_matches 101":   {"pattern": "needle", "max_matches": 101},
		"pattern 257 bytes": {"pattern": strings.Repeat("a", 257)},
		"context_bytes 401": {"pattern": "needle", "context_bytes": 401},
		"empty pattern":     {"pattern": ""},
		"invalid RE2":       {"pattern": "(a"},
	} {
		if res := find(args); !res.IsError {
			t.Errorf("FAIL %s: accepted", name)
		}
	}
	for _, c := range []struct {
		max, want int
	}{{100, 100}, {0, 20}} {
		args := map[string]any{"pattern": "needle", "context_bytes": 4}
		if c.max > 0 {
			args["max_matches"] = c.max
		}
		res := find(args)
		var out findOut
		if res.IsError || json.Unmarshal(res.StructuredContent, &out) != nil {
			t.Fatalf("FAIL max %d: isError %v %s", c.max, res.IsError, errText(res))
		}
		if len(out.Matches) != c.want || !out.Truncated {
			t.Errorf("FAIL max %d: %d matches, truncated %v; want %d, true", c.max, len(out.Matches), out.Truncated, c.want)
		}
		for _, m := range out.Matches {
			if string(text[m.Offset:m.Offset+m.Length]) != "needle" || len(m.Snippet) > 2*4+int(m.Length) ||
				!strings.Contains(m.Snippet, "needle") {
				t.Errorf("FAIL match %+v", m)
			}
		}
	}
	patho := append(bytes.Repeat([]byte("a"), 100_000), 'b')
	_, puri := s.put(t, patho, "text/plain")
	res := decodeTool(t, "pathological", s.raw.tool(t, "hfsc_find", map[string]any{"uri": puri, "pattern": "(a+)+$"}, ""))
	var out findOut
	if res.IsError || json.Unmarshal(res.StructuredContent, &out) != nil || len(out.Matches) != 0 || out.Truncated ||
		out.ScannedBytes != int64(len(patho)) {
		t.Errorf("FAIL pathological pattern: isError %v %+v", res.IsError, out)
	}
}

// TestExportOversizeNamesViews (row M7): hfsc_export of an image over the
// budget, with no view, is an isError that names the available views; within
// the budget it returns the image; audio is an audio block; video is an
// isError.
func TestExportOversizeNamesViews(t *testing.T) {
	s := serve(t, oneMiB, storeOpts{}, Options{})
	_, big := s.put(t, randomBytes(800_000), "image/png")
	res := decodeTool(t, "oversize", s.raw.tool(t, "hfsc_export", map[string]any{"uri": big, "mode": "image"}, ""))
	if !res.IsError {
		t.Fatal("FAIL an oversize export was not refused")
	}
	for _, view := range []string{"fit-512", "fit-1024", "fit-1568"} {
		if !strings.Contains(errText(res), view) {
			t.Errorf("FAIL the refusal %q does not name %s", errText(res), view)
		}
	}
	small := randomBytes(5000)
	_, img := s.put(t, small, "image/png")
	res = decodeTool(t, "image", s.raw.tool(t, "hfsc_export", map[string]any{"uri": img, "mode": "image"}, ""))
	if res.IsError || len(res.Content) == 0 || res.Content[0].Type != "image" || res.Content[0].MIMEType != "image/png" {
		t.Fatalf("FAIL image export: %+v", res)
	}
	if got, err := decodeB64(res.Content[0].Data); err != nil || !bytes.Equal(got, small) {
		t.Error("FAIL the exported image differs")
	}
	_, aud := s.put(t, small, "audio/mpeg")
	res = decodeTool(t, "audio", s.raw.tool(t, "hfsc_export", map[string]any{"uri": aud, "mode": "audio"}, ""))
	if res.IsError || len(res.Content) == 0 || res.Content[0].Type != "audio" || res.Content[0].MIMEType != "audio/mpeg" {
		t.Errorf("FAIL audio export: %+v", res)
	}
	_, vid := s.put(t, small, "video/mp4")
	res = decodeTool(t, "video", s.raw.tool(t, "hfsc_export", map[string]any{"uri": vid, "mode": "image"}, ""))
	if !res.IsError || !strings.Contains(errText(res), "no MCP video content type") {
		t.Errorf("FAIL video export: %q", errText(res))
	}
}
