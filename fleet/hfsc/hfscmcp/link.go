package hfscmcp

import (
	"encoding/json/jsontext"
	"errors"
	"strconv"
	"strings"

	jsonv2 "encoding/json/v2"

	p "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// linkMeta is A.4's link _meta["io.github.maccavelli/hfsc"].
type linkMeta struct {
	Digest     string   `json:"digest"`
	Class      string   `json:"class"`
	ExpiresAt  string   `json:"expiresAt"`
	ReadMax    int64    `json:"readMax"`
	PartSize   int64    `json:"partSize"`
	Manifest   string   `json:"manifest"`
	Exports    []string `json:"exports"`
	Width      int64    `json:"width,omitzero"`
	Height     int64    `json:"height,omitzero"`
	DurationMs int64    `json:"durationMs,omitzero"`
	Pages      int64    `json:"pages,omitzero"`
	Codec      string   `json:"codec,omitzero"`
}

// classTitles are section 10's fixed per-class titles.
func classTitle(c hfsc.MediaClass) string {
	switch c {
	case hfsc.ClassImage:
		return "Image"
	case hfsc.ClassVideo:
		return "Video"
	case hfsc.ClassAudio:
		return "Audio"
	case hfsc.ClassDocument:
		return "Document"
	case hfsc.ClassText:
		return "Text"
	case hfsc.ClassJSON:
		return "JSON"
	}
	return "File"
}

// grouped writes n with a comma every three digits.
func grouped(n int64) string {
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// description is generated: no origin text but the sanitized name, which it
// does not even repeat, and never a path (section 10).
func description(d hfsc.Descriptor) string {
	how := "Read it."
	if len(d.Exports) > 0 {
		how = "Read it, or call hfsc_export to view it."
	}
	return classTitle(d.Class) + ", " + grouped(d.Size) + " bytes, available until " + stamp(d.ExpiresAt) + ". " + how
}

// Link returns the resource_link for a receipt: its URI, ReadMax and part size
// are always the receipt's, so a link never names local settings for a
// brokered object (section 10, rows M1, P6). Its _meta is Appendix A.4's.
func Link(r *hfsc.Receipt) (p.ResourceLink, error) {
	if r == nil || r.URI == "" || r.ReadMax <= 0 || r.PartSize <= 0 {
		return p.ResourceLink{}, errors.New("hfscmcp: the receipt carries no URI, ReadMax or part size")
	}
	d := r.Publication.Descriptor
	exports := d.Exports
	if exports == nil {
		exports = []string{}
	}
	meta, err := jsonv2.Marshal(linkMeta{Digest: string(d.Digest), Class: string(d.Class), ExpiresAt: stamp(r.Publication.ExpiresAt),
		ReadMax: r.ReadMax, PartSize: r.PartSize, Manifest: r.URI + "/manifest", Exports: exports, Width: int64(d.Width),
		Height: int64(d.Height), DurationMs: d.Duration.Milliseconds(), Pages: int64(d.Pages), Codec: d.Codec})
	if err != nil {
		return p.ResourceLink{}, err
	}
	size, err := p.NewNumber(strconv.FormatInt(d.Size, 10))
	if err != nil {
		return p.ResourceLink{}, err
	}
	modified := r.Committed
	if modified.IsZero() {
		modified = d.CreatedAt
	}
	return p.ResourceLink{
		Type:        "resource_link",
		URI:         r.URI,
		Name:        d.Name,
		Title:       p.Present(classTitle(d.Class)),
		MIMEType:    p.Present(d.MediaType),
		Size:        p.Present(size),
		Description: p.Present(description(d)),
		Annotations: p.Present(p.Annotations{Audience: []p.Role{"user", "assistant"}, Priority: 0.5, LastModified: stamp(modified)}),
		Meta:        p.Present(p.MetaObject{Additional: map[string]jsontext.Value{metaKey: jsontext.Value(meta)}}),
	}, nil
}
