package hfscmcp

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/jsontext"
	"errors"
	"io"
	"unicode/utf8"

	jsonv2 "encoding/json/v2"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// errReadFailed is a read that cannot be answered for a reason other than
// absence: a part that fails its digest above all (row G63). go-mcp-lib sends
// it as its internal error, -32603, with no byte of the object.
var errReadFailed = errors.New("hfscmcp: read failed")

// errForeign stands for a reader whose principal is not the publication's
// audience; it is refused exactly as an unknown publication is (row A6).
var errForeign = errors.New("hfscmcp: foreign")

// surface serves one Opener's reads under one set of options.
type surface struct {
	opener hfsc.Opener
	o      Options
}

// open returns a read handle only when the reader's principal equals the
// publication's audience (rows A6, G61). An empty audience restricts no
// reader; a remote.Client's descriptors carry none (row G65).
func (s *surface) open(ctx context.Context, id hfsc.PublicationID) (hfsc.Object, error) {
	obj, err := s.opener.Open(ctx, id)
	if err != nil {
		return nil, err
	}
	if aud := obj.Descriptor().Audience; aud != "" && aud != s.o.principal(ctx) {
		discard(obj.Close())
		return nil, errForeign
	}
	return obj, nil
}

// absent reports the refusals that read as "not found", uniformly (row M9).
func absent(err error) bool {
	return errors.Is(err, errForeign) || errors.Is(err, hfsc.ErrUnavailable) || errors.Is(err, hfsc.ErrExpired)
}

// refusal maps a failed read: absence is mcp.ResourceError(uri), -32602 with
// data exactly {"uri"} (rows M9, G5); anything else, an integrity failure
// first, is -32603 with no byte (row G63).
func refusal(uri string, err error) error {
	if absent(err) {
		return mcp.ResourceError(uri)
	}
	return errReadFailed
}

func (s *surface) frame() int64    { return s.o.frame() }
func (s *surface) readMax() int64  { return readMaxOf(s.frame()) }
func (s *surface) partSize() int64 { return partSizeOf(s.frame()) }

func textual(d hfsc.Descriptor) bool { return d.Class == hfsc.ClassText || d.Class == hfsc.ClassJSON }

// readAt reads exactly len(b) bytes at off; a short read or any error, an
// integrity failure above all, is an error.
func readAt(obj hfsc.Object, b []byte, off int64) error {
	n, err := obj.ReadAt(b, off)
	if n == len(b) && (err == nil || errors.Is(err, io.EOF)) {
		return nil
	}
	if err == nil {
		err = io.ErrUnexpectedEOF
	}
	return err
}

func resourceResult(items ...p.ReadResourceResultFieldsContentsItem) *p.ReadResourceResult {
	return &p.ReadResourceResult{CacheScope: "private", ResultType: "complete", TTLMs: "0", Contents: items}
}

func textItem(uri, mediaType, text string) (p.ReadResourceResultFieldsContentsItem, error) {
	return p.ReadResourceResultFieldsContentsItemFromTextResourceContents(p.TextResourceContents{URI: uri,
		MIMEType: p.Present(mediaType), Text: text})
}

func blobItem(uri, mediaType string, b []byte, meta map[string]jsontext.Value) (p.ReadResourceResultFieldsContentsItem, error) {
	c := p.BlobResourceContents{URI: uri, MIMEType: p.Present(mediaType), Blob: base64.StdEncoding.EncodeToString(b)}
	if meta != nil {
		c.Meta = p.Present(p.MetaObject{Additional: meta})
	}
	return p.ReadResourceResultFieldsContentsItemFromBlobResourceContents(c)
}

// read serves the three resource forms of section 10.
func (s *surface) read(ctx context.Context, req *mcp.ResourceRequest) (*p.ReadResourceResult, error) {
	uri := req.Params.URI
	tg, ok := parseURI(s.o.Authority, uri)
	if !ok {
		return nil, mcp.ResourceError(uri)
	}
	obj, err := s.open(ctx, tg.id)
	if err != nil {
		return nil, refusal(uri, err)
	}
	defer func() { discard(obj.Close()) }()
	d := obj.Descriptor()
	object := objectURI(s.o.Authority, tg.id)
	var item p.ReadResourceResultFieldsContentsItem
	switch tg.kind {
	case kindManifest:
		item, err = s.manifestItem(object, d)
	case kindPart:
		item, err = s.partItem(obj, uri, d, tg.index)
	default:
		item, err = s.objectItem(obj, object, d)
	}
	if err != nil {
		return nil, refusal(uri, err)
	}
	return resourceResult(item), nil
}

func (s *surface) manifestItem(object string, d hfsc.Descriptor) (p.ReadResourceResultFieldsContentsItem, error) {
	text, err := newManifest(object, d, s.partSize()).encode()
	if err != nil {
		return p.ReadResourceResultFieldsContentsItem{}, err
	}
	return textItem(object+"/manifest", ManifestType, text)
}

// partMeta is A.4's part _meta["io.github.maccavelli/hfsc"].
type partMeta struct {
	Index  int64  `json:"index"`
	Offset int64  `json:"offset"`
	Length int64  `json:"length"`
	SHA256 string `json:"sha256"`
}

// partItem reads one part, which the engine verifies against .parts before a
// byte is returned (rows M5, S13, G63).
func (s *surface) partItem(obj hfsc.Object, uri string, d hfsc.Descriptor, index int64) (p.ReadResourceResultFieldsContentsItem, error) {
	ps := s.partSize()
	if index >= partCount(d.Size, ps) {
		return p.ReadResourceResultFieldsContentsItem{}, hfsc.ErrUnavailable
	}
	off := index * ps
	b := make([]byte, min(ps, d.Size-off))
	if err := readAt(obj, b, off); err != nil {
		return p.ReadResourceResultFieldsContentsItem{}, err
	}
	sum := sha256.Sum256(b)
	meta, err := jsonv2.Marshal(partMeta{Index: index, Offset: off, Length: int64(len(b)), SHA256: hex.EncodeToString(sum[:])})
	if err != nil {
		return p.ReadResourceResultFieldsContentsItem{}, err
	}
	return blobItem(uri, "application/octet-stream", b, map[string]jsontext.Value{metaKey: jsontext.Value(meta)})
}

// objectItem is the object read: text under the escaping rule, else a blob
// within readMax, else the manifest under its own URI (rows M2, M3).
func (s *surface) objectItem(obj hfsc.Object, object string, d hfsc.Descriptor) (p.ReadResourceResultFieldsContentsItem, error) {
	budget := s.frame() - envelope
	var data []byte
	if textual(d) && d.Size <= budget || d.Size <= s.readMax() {
		data = make([]byte, d.Size)
		if err := readAt(obj, data, 0); err != nil {
			return p.ReadResourceResultFieldsContentsItem{}, err
		}
	}
	switch {
	case data != nil && textual(d) && utf8.Valid(data) && escapedLen(data) <= budget:
		return textItem(object, d.MediaType, string(data))
	case data != nil && d.Size <= s.readMax():
		return blobItem(object, d.MediaType, data, nil)
	}
	return s.manifestItem(object, d)
}
