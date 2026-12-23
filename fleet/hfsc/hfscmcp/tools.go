package hfscmcp

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
	"unicode/utf8"

	jsonv2 "encoding/json/v2"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
)

// The tool limits of section 10 and Appendix A.5.
const (
	readDefault    = 16_384
	readMaxLength  = 20_000 // the slice's escaped form is at most this
	findPatternMax = 256
	findDefault    = 20
	findMax        = 100
	contextDefault = 120
	contextMax     = 400
)

// imageViews are the views hfsc_export names; a view makes a derived object
// (section 11).
const imageViews = "fit-512, fit-1024, fit-1568"

const videoRefusal = "hfsc: no MCP video content type; use the link, or a keyframe view if a video deriver is registered"

// RegisterTools registers the resource templates and the four tools that
// serve opener's reads, and calls Live with opts (rows G60, M16). Only the
// process that serves the store's reads calls it: the broker, or a standalone
// server. Under a broker endpoint it registers nothing and returns
// ErrBrokered: a child calls Live alone.
func RegisterTools(server *mcp.Server, opener hfsc.Opener, opts Options) error {
	if server == nil || opener == nil {
		return errors.New("hfscmcp: nil server or opener")
	}
	if opts.BrokerEndpoint != "" {
		return ErrBrokered
	}
	if err := opts.validate(); err != nil {
		return err
	}
	if opts.Authority == "" {
		return errors.New("hfscmcp: RegisterTools needs an Authority")
	}
	if err := Live(server, opts); err != nil {
		return err
	}
	s := &surface{opener: opener, o: opts}
	base := "mcp://" + opts.Authority + "/hfsc/{publication}"
	for _, reg := range []mcp.ResourceTemplateRegistration{
		{Name: "hfsc-object", URITemplate: base, Description: "An HFSC object: its bytes within the read budget, else its manifest."},
		{Name: "hfsc-manifest", URITemplate: base + "/manifest", MIMEType: ManifestType,
			Description: "An HFSC object's manifest: its descriptor, part size, part count and part template."},
		{Name: "hfsc-part", URITemplate: base + "/parts/{index}", MIMEType: "application/octet-stream",
			Description: "One part of an HFSC object, verified against its recorded digest."},
	} {
		if err := mcp.AddResourceTemplate(server, &reg, s.read); err != nil {
			return err
		}
	}
	return s.addTools(server)
}

func object(props map[string]any, required ...string) map[string]any {
	props["uri"] = map[string]any{schemaType: schemaString, "description": "The mcp:// URI of an HFSC object."}
	return map[string]any{schemaType: "object", "properties": props, "required": append([]any{"uri"}, anyOf(required)...),
		"additionalProperties": false}
}

func anyOf(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

func integer(minimum, maximum int) map[string]any {
	m := map[string]any{schemaType: "integer", "minimum": minimum}
	if maximum > 0 {
		m["maximum"] = maximum
	}
	return m
}

type uriInput struct {
	URI string `json:"uri"`
}

type readInput struct {
	URI    string `json:"uri"`
	Offset int64  `json:"offset"`
	Length int64  `json:"length"`
}

type findInput struct {
	URI          string `json:"uri"`
	Pattern      string `json:"pattern"`
	MaxMatches   int    `json:"max_matches"`
	ContextBytes *int   `json:"context_bytes"`
}

type exportInput struct {
	URI  string `json:"uri"`
	Mode string `json:"mode"`
	View string `json:"view"`
}

type describeOutput struct {
	Descriptor wire.WireDescriptor `json:"descriptor"`
	ReadMax    int64               `json:"read_max"`
	PartSize   int64               `json:"part_size"`
	PartCount  int64               `json:"part_count"`
	Manifest   string              `json:"manifest"`
}

type readOutput struct {
	Offset     int64 `json:"offset"`
	Length     int64 `json:"length"`
	NextOffset int64 `json:"next_offset"`
	Size       int64 `json:"size"`
	EOF        bool  `json:"eof"`
}

type findMatch struct {
	Offset  int64  `json:"offset"`
	Length  int64  `json:"length"`
	Snippet string `json:"snippet"`
}

type findOutput struct {
	Matches      []findMatch `json:"matches"`
	Truncated    bool        `json:"truncated"`
	ScannedBytes int64       `json:"scanned_bytes"`
}

type exportOutput struct {
	Descriptor wire.WireDescriptor `json:"descriptor"`
}

func (s *surface) addTools(server *mcp.Server) error {
	if err := mcp.AddTool(server, &mcp.ToolRegistration{Name: "hfsc_describe", Title: "Describe an HFSC object",
		Description: "Describe an HFSC object: its descriptor and read budgets. Never returns its bytes.",
		InputSchema: object(map[string]any{})}, s.describe); err != nil {
		return err
	}
	if err := mcp.AddTool(server, &mcp.ToolRegistration{Name: "hfsc_read", Title: "Read text from an HFSC object",
		Description: "Read a slice of a text or JSON HFSC object, cut at UTF-8 boundaries.",
		InputSchema: object(map[string]any{"offset": integer(0, 0), "length": integer(1, readMaxLength)})}, s.readTool); err != nil {
		return err
	}
	if err := mcp.AddTool(server, &mcp.ToolRegistration{Name: "hfsc_find", Title: "Find in an HFSC object",
		Description: "Find RE2 pattern matches in a text or JSON HFSC object, with bounded snippets.",
		InputSchema: object(map[string]any{
			"pattern":       map[string]any{schemaType: schemaString, "minLength": 1, "maxLength": findPatternMax},
			"max_matches":   integer(1, findMax),
			"context_bytes": map[string]any{schemaType: "integer", "minimum": 0, "maximum": contextMax},
		}, "pattern")}, s.find); err != nil {
		return err
	}
	return mcp.AddTool(server, &mcp.ToolRegistration{Name: "hfsc_export", Title: "Export an HFSC object as media",
		Description: "Return an image or audio HFSC object as MCP content within the frame budget, or one of its views.",
		InputSchema: object(map[string]any{
			"mode": map[string]any{schemaType: schemaString, "enum": []any{exportImage, exportAudio}},
			"view": map[string]any{schemaType: schemaString, "enum": []any{"original", "fit-512", "fit-1024", "fit-1568"}},
		}, "mode")}, s.export)
}

// toolTarget parses a tool's uri: only an object URI names an object.
func (s *surface) toolTarget(uri string) (hfsc.PublicationID, bool) {
	tg, ok := parseURI(s.o.Authority, uri)
	return tg.id, ok && tg.kind == kindObject
}

// toolOpen opens a tool's object; any failure is the tool's isError, the
// same for an unknown, expired or foreign publication (row A6).
func (s *surface) toolOpen(ctx context.Context, uri string) (hfsc.Object, *p.CallToolResult) {
	id, ok := s.toolTarget(uri)
	if !ok {
		return nil, mcp.ErrorResult("hfsc: unavailable")
	}
	obj, err := s.open(ctx, id)
	if err != nil {
		if absent(err) {
			return nil, mcp.ErrorResult("hfsc: unavailable")
		}
		return nil, failure(err)
	}
	return obj, nil
}

func structured[T any](content []p.ContentBlock, out T) (*p.CallToolResult, error) {
	b, err := jsonv2.Marshal(out)
	if err != nil {
		return nil, err
	}
	if content == nil {
		content = []p.ContentBlock{}
	}
	return &p.CallToolResult{ResultType: "complete", Content: content, StructuredContent: p.Present(jsontext.Value(b))}, nil
}

func textBlock(s string) []p.ContentBlock {
	b, err := p.ContentBlockFromTextContent(p.TextContent{Type: "text", Text: s})
	if err != nil {
		return nil
	}
	return []p.ContentBlock{b}
}

// fits is section 10's tool-result check: the encoded result within
// FrameBytes − envelope (review R33).
func (s *surface) fits(res *p.CallToolResult) bool { return fitsFrame(s.frame(), res) }

// fitsFrame is section 10's tool-result check for a frame.
func fitsFrame(frame int64, res *p.CallToolResult) bool {
	b, err := jsonv2.Marshal(res)
	return err == nil && int64(len(b)) <= frame-envelope
}

func (s *surface) describe(ctx context.Context, _ *mcp.ToolRequest, in uriInput) (*p.CallToolResult, describeOutput, error) {
	obj, refused := s.toolOpen(ctx, in.URI)
	if refused != nil {
		return refused, describeOutput{}, nil
	}
	defer func() { discard(obj.Close()) }()
	d := obj.Descriptor()
	ps := s.partSize()
	out := describeOutput{Descriptor: wireDescriptor(d), ReadMax: s.readMax(), PartSize: ps, PartCount: partCount(d.Size, ps),
		Manifest: in.URI + "/manifest"}
	b, err := jsonv2.Marshal(out)
	if err != nil {
		return failure(err), describeOutput{}, nil
	}
	res, err := structured(textBlock(string(b)), out)
	if err != nil {
		return failure(err), describeOutput{}, nil
	}
	return res, out, nil
}

// readTool is hfsc_read (row M6): the raw text slice, cut at UTF-8
// boundaries and shortened until its escaped form is at most 20,000 bytes;
// structuredContent carries only the five numbers.
func (s *surface) readTool(ctx context.Context, _ *mcp.ToolRequest, in readInput) (*p.CallToolResult, readOutput, error) {
	obj, refused := s.toolOpen(ctx, in.URI)
	if refused != nil {
		return refused, readOutput{}, nil
	}
	defer func() { discard(obj.Close()) }()
	d := obj.Descriptor()
	if !textual(d) {
		return mcp.ErrorResult("hfsc: hfsc_read serves text and json objects only"), readOutput{}, nil
	}
	length := in.Length
	if length == 0 {
		length = readDefault
	}
	start := min(in.Offset, d.Size)
	window := make([]byte, min(length+utf8.UTFMax, d.Size-start))
	if err := readAt(obj, window, start); err != nil {
		return failure(err), readOutput{}, nil
	}
	// Start at a rune: skip continuation bytes of a rune begun before offset.
	skip := 0
	for skip < len(window) && skip < utf8.UTFMax-1 && !utf8.RuneStart(window[skip]) {
		skip++
	}
	slice := window[skip:min(int64(len(window)), int64(skip)+length)]
	slice = trimRune(slice)
	for e := escapedLen(slice); e > readMaxLength; e = escapedLen(slice) {
		cut := max(int64(1), (e-readMaxLength)/6)
		slice = trimRune(slice[:max(int64(0), int64(len(slice))-cut)])
	}
	if !utf8.Valid(slice) {
		return mcp.ErrorResult("hfsc: the object is not valid UTF-8 at this offset"), readOutput{}, nil
	}
	off := start + int64(skip)
	out := readOutput{Offset: off, Length: int64(len(slice)), NextOffset: off + int64(len(slice)), Size: d.Size,
		EOF: off+int64(len(slice)) == d.Size}
	res, err := structured(textBlock(string(slice)), out)
	if err != nil {
		return failure(err), readOutput{}, nil
	}
	return res, out, nil
}

// trimRune drops a rune cut short at the end of b.
func trimRune(b []byte) []byte {
	for i := 0; i < utf8.UTFMax && len(b) > 0; i++ {
		r, size := utf8.DecodeLastRune(b)
		if r != utf8.RuneError || size > 1 {
			return b
		}
		b = b[:len(b)-1]
	}
	return b
}

// errReader keeps the first read error a regexp would treat as the end.
type errReader struct {
	r   io.Reader
	err error
}

func (e *errReader) Read(b []byte) (int, error) {
	n, err := e.r.Read(b)
	if err != nil && !errors.Is(err, io.EOF) && e.err == nil {
		e.err = err
	}
	return n, err
}

// find is hfsc_find (row M11): RE2, which runs in linear time over a reader,
// with the pattern, the match count and the context bounded.
func (s *surface) find(ctx context.Context, _ *mcp.ToolRequest, in findInput) (*p.CallToolResult, findOutput, error) {
	if in.Pattern == "" || len(in.Pattern) > findPatternMax {
		return mcp.ErrorResult(fmt.Sprintf("hfsc: pattern must be 1 to %d bytes", findPatternMax)), findOutput{}, nil
	}
	maxMatches := in.MaxMatches
	if maxMatches == 0 {
		maxMatches = findDefault
	}
	if maxMatches < 1 || maxMatches > findMax {
		return mcp.ErrorResult(fmt.Sprintf("hfsc: max_matches must be 1 to %d", findMax)), findOutput{}, nil
	}
	contextBytes := contextDefault
	if in.ContextBytes != nil {
		contextBytes = *in.ContextBytes
	}
	if contextBytes < 0 || contextBytes > contextMax {
		return mcp.ErrorResult(fmt.Sprintf("hfsc: context_bytes must be 0 to %d", contextMax)), findOutput{}, nil
	}
	re, err := regexp.Compile(in.Pattern)
	if err != nil {
		return mcp.ErrorResult("hfsc: pattern is not a valid RE2 expression"), findOutput{}, nil
	}
	// A restart reads the one rune before it, so ^, \A and \b see the real
	// preceding text (row G70).
	// The wrapper is built from the parsed pattern's own text, which never
	// emits \Q, so an unterminated \Q cannot swallow the closing parenthesis.
	parsed, err := syntax.Parse(in.Pattern, syntax.Perl)
	if err != nil {
		return mcp.ErrorResult("hfsc: pattern is not a valid RE2 expression"), findOutput{}, nil
	}
	after, err := regexp.Compile(`(?s:.)(` + parsed.String() + `)`)
	if err != nil {
		return mcp.ErrorResult("hfsc: pattern is not a valid RE2 expression"), findOutput{}, nil
	}
	obj, refused := s.toolOpen(ctx, in.URI)
	if refused != nil {
		return refused, findOutput{}, nil
	}
	defer func() { discard(obj.Close()) }()
	d := obj.Descriptor()
	if !textual(d) {
		return mcp.ErrorResult("hfsc: hfsc_find serves text and json objects only"), findOutput{}, nil
	}
	sc := &scanner{obj: obj, size: d.Size, first: re, after: after}
	out := findOutput{Matches: []findMatch{}, ScannedBytes: d.Size}
	// The loop of regexp.FindAllIndex, over a stream (row G70): an empty match
	// advances one rune, and one at the previous match's end is not reported.
	prevEnd := int64(-1)
	for pos := int64(0); pos <= d.Size; {
		if err := ctx.Err(); err != nil {
			return failure(err), findOutput{}, nil
		}
		start, end, found, err := sc.next(pos)
		if err != nil {
			return failure(err), findOutput{}, nil
		}
		if !found {
			break
		}
		accept := true
		if end == pos {
			accept = start != prevEnd
			w, err := sc.width(pos)
			if err != nil {
				return failure(err), findOutput{}, nil
			}
			pos += w
		} else {
			pos = end
		}
		prevEnd = end
		if !accept {
			continue
		}
		if len(out.Matches) == maxMatches {
			out.Truncated, out.ScannedBytes = true, start
			break
		}
		snip, err := s.snippet(obj, d.Size, start, end, int64(contextBytes))
		if err != nil {
			return failure(err), findOutput{}, nil
		}
		out.Matches = append(out.Matches, findMatch{Offset: start, Length: end - start, Snippet: snip})
	}
	b, err := jsonv2.Marshal(out)
	if err != nil {
		return failure(err), findOutput{}, nil
	}
	res, err := structured(textBlock(string(b)), out)
	if err != nil {
		return failure(err), findOutput{}, nil
	}
	if !s.fits(res) {
		return mcp.ErrorResult("hfsc: too_large: the matches are over the result budget; narrow the pattern"), findOutput{}, nil
	}
	return res, out, nil
}

// scanner finds the matches of one leftmost-first scan of an object, as
// regexp.FindAllIndex does over its bytes, while reading the object as a
// stream (row G70). first is the pattern, for the scan from offset 0; after
// is (?s:.)(pattern), for a restart at pos > 0 from the rune before pos, whose
// group 1 is the match: that rune is the context ^, \A and \b see, and it is
// never part of a match.
type scanner struct {
	obj   hfsc.Object
	size  int64
	first *regexp.Regexp
	after *regexp.Regexp
}

// next returns the first match that starts at or after pos.
func (sc *scanner) next(pos int64) (start, end int64, found bool, err error) {
	if pos == 0 {
		er := &errReader{r: io.NewSectionReader(sc.obj, 0, sc.size)}
		loc := sc.first.FindReaderIndex(bufio.NewReader(er))
		if er.err != nil || loc == nil {
			return 0, 0, false, er.err
		}
		return int64(loc[0]), int64(loc[1]), true, nil
	}
	// The rune before pos, decoded backwards as regexp decodes its context.
	prev := make([]byte, min(pos, utf8.UTFMax))
	if err := readAt(sc.obj, prev, pos-int64(len(prev))); err != nil {
		return 0, 0, false, err
	}
	_, w := utf8.DecodeLastRune(prev)
	from := pos - int64(w)
	er := &errReader{r: io.NewSectionReader(sc.obj, from, sc.size-from)}
	loc := sc.after.FindReaderSubmatchIndex(bufio.NewReader(er))
	if er.err != nil || loc == nil {
		return 0, 0, false, er.err
	}
	return from + int64(loc[2]), from + int64(loc[3]), true, nil
}

// width is the length of the rune at pos, as regexp steps over it; at the end
// it is one, which ends the scan.
func (sc *scanner) width(pos int64) (int64, error) {
	if pos >= sc.size {
		return 1, nil
	}
	b := make([]byte, min(sc.size-pos, utf8.UTFMax))
	if err := readAt(sc.obj, b, pos); err != nil {
		return 0, err
	}
	_, w := utf8.DecodeRune(b)
	return int64(w), nil
}

// snippet reads the match and up to ctx bytes on each side, trimmed to whole
// runes, so it is at most 2·ctx + the match.
func (s *surface) snippet(obj hfsc.Object, size, start, end, ctx int64) (string, error) {
	from, to := max(0, start-ctx), min(size, end+ctx)
	b := make([]byte, to-from)
	if err := readAt(obj, b, from); err != nil {
		return "", err
	}
	for len(b) > 0 && !utf8.RuneStart(b[0]) {
		b = b[1:]
	}
	return strings.ToValidUTF8(string(trimRune(b)), ""), nil
}

// export is hfsc_export (row M7): the original or a view, as image or audio
// content within the frame budget; over it, an isError naming the views.
func (s *surface) export(ctx context.Context, _ *mcp.ToolRequest, in exportInput) (*p.CallToolResult, exportOutput, error) {
	obj, refused := s.toolOpen(ctx, in.URI)
	if refused != nil {
		return refused, exportOutput{}, nil
	}
	defer func() { discard(obj.Close()) }()
	d := obj.Descriptor()
	switch {
	case d.Class == hfsc.ClassVideo:
		return mcp.ErrorResult(videoRefusal), exportOutput{}, nil
	case string(d.Class) != in.Mode:
		return mcp.ErrorResult("hfsc: mode " + in.Mode + " does not match a " + string(d.Class) + " object"), exportOutput{}, nil
	case !slices.Contains(d.Exports, in.Mode):
		return mcp.ErrorResult("hfsc: the object is download-only; use the link"), exportOutput{}, nil
	}
	if in.View != "" && in.View != "original" {
		if in.Mode != exportImage || s.o.Store == nil {
			return mcp.ErrorResult("hfsc: views are made only for images in the serving store"), exportOutput{}, nil
		}
		id, _ := s.toolTarget(in.URI)
		pub, err := s.o.Store.Derive(ctx, id, in.View, hfsc.PublishSpec{Name: d.Name})
		if err != nil {
			return failure(err), exportOutput{}, nil
		}
		// The view opens into its own variable: the source stays open, and is
		// the one the deferred close closes, until the view's open succeeds
		// (row G71).
		view, err := s.open(ctx, pub.ID)
		if err != nil {
			return failure(err), exportOutput{}, nil
		}
		discard(obj.Close())
		obj = view
		d = obj.Descriptor()
	}
	if d.Size > s.readMax() {
		msg := "hfsc: too_large: over the export budget; use the link"
		if in.Mode == exportImage {
			msg = "hfsc: too_large: over the export budget; ask for a view: " + imageViews
		}
		return mcp.ErrorResult(msg), exportOutput{}, nil
	}
	data := make([]byte, d.Size)
	if err := readAt(obj, data, 0); err != nil {
		return failure(err), exportOutput{}, nil
	}
	enc := base64.StdEncoding.EncodeToString(data)
	var block p.ContentBlock
	var err error
	if in.Mode == exportAudio {
		block, err = p.ContentBlockFromAudioContent(p.AudioContent{Type: "audio", MIMEType: d.MediaType, Data: enc})
	} else {
		block, err = p.ContentBlockFromImageContent(p.ImageContent{Type: "image", MIMEType: d.MediaType, Data: enc})
	}
	if err != nil {
		return mcp.ErrorResult("hfsc: media_type: no " + in.Mode + " content form"), exportOutput{}, nil
	}
	out := exportOutput{Descriptor: wireDescriptor(d)}
	res, err := structured([]p.ContentBlock{block}, out)
	if err != nil || !s.fits(res) {
		return mcp.ErrorResult("hfsc: too_large: over the export budget"), exportOutput{}, nil
	}
	return res, out, nil
}
