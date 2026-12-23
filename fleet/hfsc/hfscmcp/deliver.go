package hfscmcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"slices"
	"unicode/utf8"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/remote"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
)

// Mode is how Deliver returns an object (section 10).
type Mode int

// The delivery modes. The names carry a Mode prefix because Link is the
// function that builds a link.
const (
	// ModeAuto inlines the original only when it is within the class
	// InlineMax and, for an image, the class inline long-edge limit;
	// otherwise it links.
	ModeAuto Mode = iota
	// ModeLink always links.
	ModeLink
	// ModeInline always inlines, and is an isError when the object is over
	// the frame budget or has no inline form.
	ModeInline
)

// DeliveryPolicy is a tool's choice of delivery. Video and audio always link.
type DeliveryPolicy struct {
	Mode Mode
	// Preview, for an image delivered as a link from this process's own
	// store, adds an inline fit-512 view next to the link. Off by default. A
	// preview that cannot be made is a text note naming why, never an
	// isError; on the broker route none is made (row G68).
	Preview bool
}

// opDeliver is the operation a delivery's own refusals name.
const opDeliver = "deliver"

// progressStep is how many bytes pass between two progress notifications.
const progressStep = 256 << 10

// route is where one delivery goes: the broker under the call's grant, or
// this process's own store, and whether it may end in a link.
type route struct {
	ing      hfsc.Ingester
	opener   hfsc.Opener
	release  func() error
	linkable bool
	local    bool
}

func noRelease() error { return nil }

// choose picks the ingester for a request (sections 7 and 9). Under a broker
// endpoint, a call's grant selects the broker, and a dial or handshake that
// fails is an error, never a fallback (row A8). Under an endpoint with no
// grant, only the inline path is open: no link to the own store (row M14).
// With no endpoint, every grant is ignored and the own store serves (rows
// A11, P5). Under an endpoint, a grant sent but malformed is row A8's failure,
// not "no grant" (row G69).
func choose(ctx context.Context, o *Options) (route, error) {
	g, granted := grantFrom(ctx)
	switch {
	case o.BrokerEndpoint != "" && !granted && grantSent(ctx):
		return route{}, errMalformedGrant
	case o.BrokerEndpoint != "" && granted:
		rg, err := g.remoteGrant()
		if err != nil {
			return route{}, errMalformedGrant
		}
		c, err := remote.Dial(ctx, o.BrokerEndpoint, rg)
		if err != nil {
			return route{}, err
		}
		return route{ing: c, opener: c, release: c.Close, linkable: true}, nil
	case o.Store == nil:
		return route{}, &hfsc.Error{Op: opDeliver, Code: hfsc.CodeUnavailable, Err: hfsc.ErrUnavailable}
	case o.BrokerEndpoint != "":
		return route{ing: o.Store, opener: o.Store, release: noRelease, local: true}, nil
	default:
		return route{ing: o.Store, opener: o.Store, release: noRelease, linkable: true, local: true}, nil
	}
}

// IngesterFor returns the ingester a tool's own transfer should use: the
// broker under the call's grant, or, with no endpoint, the server's own
// Store (ErrUnavailable when it has none). A child under a broker that got no
// grant has no ingester to link from (row M14). Call release when done; it
// closes the broker session. A request that carries no Live options is
// ErrNotLive (row G60).
func IngesterFor(ctx context.Context) (hfsc.Ingester, func() error, error) {
	o, ok := optionsFrom(ctx)
	if !ok {
		return nil, nil, ErrNotLive
	}
	rt, err := choose(ctx, o)
	if err != nil {
		return nil, nil, err
	}
	if !rt.linkable {
		return nil, nil, &hfsc.Error{Op: opDeliver, Code: hfsc.CodeUnavailable, Err: hfsc.ErrUnavailable}
	}
	return rt.ing, rt.release, nil
}

// failure is the isError a failed delivery or read answers: the catalog name
// of the error, never the engine's own text, which may name a path.
func failure(err error) *p.CallToolResult {
	if we, ok := wire.FromError(err); ok {
		return mcp.ErrorResult("hfsc: " + we.Message)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return mcp.ErrorResult("hfsc: cancelled")
	}
	return mcp.ErrorResult("hfsc: delivery failed")
}

// policyOf returns the policy of a class: the own Store's merged set, or the
// defaults when the broker serves (its set is its own).
func policyOf(o *Options, class hfsc.MediaClass) hfsc.Policy {
	set := hfsc.DefaultPolicies()
	if o.Store != nil {
		set = o.Store.Policies()
	}
	for _, pol := range set {
		if pol.Class == class {
			return pol
		}
	}
	return hfsc.Policy{Class: class}
}

// classOfType finds the class whose allowlist names a media type's essence.
func classOfType(o *Options, spec hfsc.IngestSpec) (hfsc.MediaClass, bool) {
	if spec.Class != "" {
		return spec.Class, true
	}
	set := hfsc.DefaultPolicies()
	if o.Store != nil {
		set = o.Store.Policies()
	}
	ess := essence(spec.MediaType)
	for _, pol := range set {
		if slices.Contains(pol.AllowTypes, ess) {
			return pol.Class, true
		}
	}
	return "", false
}

func essence(mediaType string) string {
	for i := 0; i < len(mediaType); i++ {
		if mediaType[i] == ';' || mediaType[i] == ' ' {
			return mediaType[:i]
		}
	}
	return mediaType
}

// progressReader counts the bytes a transfer reads and reports them to the
// client against the request's progressToken (row M12).
type progressReader struct {
	ctx     context.Context
	src     io.Reader
	session *mcp.ServerSession
	token   any
	total   float64
	n       int64
	sent    int64
}

func (r *progressReader) Read(b []byte) (int, error) {
	n, err := r.src.Read(b)
	r.n += int64(n)
	if r.n-r.sent >= progressStep || (errors.Is(err, io.EOF) && r.n > r.sent) {
		r.sent = r.n
		params := &p.ProgressNotificationParams{ProgressToken: r.token, Progress: float64(r.n)}
		if r.total > 0 {
			params.Total = r.total
		}
		// A notification that cannot be sent does not fail the transfer; the
		// call's own result still reaches the client or fails with it.
		discard(r.session.NotifyProgressWithParams(r.ctx, params))
	}
	return n, err
}

// withProgress wraps src when the request carries a progressToken.
func withProgress(ctx context.Context, req *mcp.ToolRequest, src io.Reader, size int64) io.Reader {
	if req == nil || req.Params == nil || req.Session() == nil {
		return src
	}
	tok, ok := req.Params.Meta.ProgressToken.Get()
	if !ok {
		return src
	}
	var token any
	if s, err := tok.AsString(); err == nil {
		token = s
	} else if n, err := tok.AsInteger(); err == nil {
		token = n
	} else {
		return src
	}
	return &progressReader{ctx: ctx, src: src, session: req.Session(), token: token, total: float64(size)}
}

// Deliver is the one call a tool makes to return an object (section 10). It
// picks the ingester (the broker under the call's grant, or the own store),
// streams src under ctx, sending progress when the request carries a
// progressToken, and returns a link or the inline content per d. A host that
// cancels the call cancels the transfer, which is aborted, and no link is
// made (row M13). A failure is an isError result; an error is returned only
// for a request with no Live options (ErrNotLive, row G60).
func Deliver(ctx context.Context, req *mcp.ToolRequest, src io.Reader, spec hfsc.IngestSpec, d DeliveryPolicy) (*p.CallToolResult, error) {
	o, ok := optionsFrom(ctx)
	if !ok {
		return nil, ErrNotLive
	}
	rt, err := choose(ctx, o)
	if err != nil {
		return failure(err), nil
	}
	defer func() { discard(rt.release()) }()
	if !rt.linkable {
		// Row M14: only what fits inline is taken, and never more of the
		// source than the class InlineMax and one byte.
		class, known := classOfType(o, spec)
		pol := policyOf(o, class)
		if !known || pol.InlineMax <= 0 || d.Mode == ModeLink {
			return mcp.ErrorResult("hfsc: unavailable: no broker grant for a link"), nil
		}
		head, err := io.ReadAll(io.LimitReader(src, pol.InlineMax+1))
		if err != nil {
			return failure(err), nil
		}
		if int64(len(head)) > pol.InlineMax {
			return mcp.ErrorResult("hfsc: too_large: over the inline limit, and no broker grant for a link"), nil
		}
		src = bytes.NewReader(head)
	}
	if rt.local && spec.Audience == "" {
		// The own store's publication is for the reader of this request, so its
		// link reads back under the same principal (rows A6, P5). A broker sets
		// the audience from the grant instead.
		spec.Audience = o.principal(ctx)
	}
	r, err := rt.ing.Ingest(ctx, withProgress(ctx, req, src, spec.Size), spec)
	if err != nil {
		return failure(err), nil
	}
	if rt.local {
		if o.Authority == "" {
			return mcp.ErrorResult("hfsc: unavailable: no authority configured"), nil
		}
		r.URI = objectURI(o.Authority, r.Publication.ID)
		r.ReadMax = readMaxOf(o.frame())
	}
	desc := r.Publication.Descriptor
	inline := false
	switch {
	case desc.Class == hfsc.ClassVideo || desc.Class == hfsc.ClassAudio:
	case d.Mode == ModeInline:
		inline = true
	case d.Mode == ModeAuto:
		inline = withinInline(desc, policyOf(o, desc.Class))
	}
	if !inline {
		return linkResult(ctx, o, rt, r, d)
	}
	res, ok := inlineResult(ctx, rt.opener, o, r)
	if ok || d.Mode == ModeInline || !rt.linkable {
		return res, nil
	}
	return linkResult(ctx, o, rt, r, d)
}

// withinInline is Auto's rule (row M8): within the class InlineMax and, for
// an image, its long edge within the class limit and its view exportable.
func withinInline(desc hfsc.Descriptor, pol hfsc.Policy) bool {
	if desc.Size > pol.InlineMax {
		return false
	}
	if desc.Class != hfsc.ClassImage {
		return true
	}
	edge := max(desc.Width, desc.Height)
	return edge > 0 && edge <= pol.InlineMaxEdge && slices.Contains(desc.Exports, exportImage)
}

// inlineResult reads the object back and returns it as one content block,
// or false with the isError that says why it cannot be inline.
func inlineResult(ctx context.Context, opener hfsc.Opener, o *Options, r *hfsc.Receipt) (*p.CallToolResult, bool) {
	desc := r.Publication.Descriptor
	textual := desc.Class == hfsc.ClassText || desc.Class == hfsc.ClassJSON
	if desc.Class != hfsc.ClassImage && !textual {
		return mcp.ErrorResult("hfsc: no inline form for a " + string(desc.Class) + " object"), false
	}
	if desc.Size > readMaxOf(o.frame()) {
		return mcp.ErrorResult("hfsc: too_large: over the inline budget"), false
	}
	data, err := readAll(ctx, opener, r.Publication.ID)
	if err != nil {
		return failure(err), false
	}
	if textual {
		if !utf8.Valid(data) || escapedLen(data) > o.frame()-envelope {
			return mcp.ErrorResult("hfsc: the text has no inline form"), false
		}
		return mcp.TextResult(string(data)), true
	}
	res, err := mcp.ImageResult(desc.MediaType, base64.StdEncoding.EncodeToString(data))
	if err != nil {
		return mcp.ErrorResult("hfsc: media_type: no inline image form"), false
	}
	return res, true
}

func readAll(ctx context.Context, opener hfsc.Opener, id hfsc.PublicationID) ([]byte, error) {
	obj, err := opener.Open(ctx, id)
	if err != nil {
		return nil, err
	}
	defer func() { discard(obj.Close()) }()
	size := obj.Descriptor().Size
	buf := make([]byte, size)
	if size == 0 {
		return buf, nil
	}
	n, err := obj.ReadAt(buf, 0)
	if int64(n) == size && (err == nil || errors.Is(err, io.EOF)) {
		return buf, nil
	}
	if err == nil {
		err = io.ErrUnexpectedEOF
	}
	return nil, err
}

// linkResult is mcp.ResourceLinkResult with Link's block, and, on request,
// an inline fit-512 preview made in the own store.
func linkResult(ctx context.Context, o *Options, rt route, r *hfsc.Receipt, d DeliveryPolicy) (*p.CallToolResult, error) {
	if !rt.linkable {
		return mcp.ErrorResult("hfsc: unavailable: no broker grant for a link"), nil
	}
	link, err := Link(r)
	if err != nil {
		return failure(err), nil
	}
	res, err := mcp.ResourceLinkResult(link, description(r.Publication.Descriptor))
	if err != nil {
		return failure(err), nil
	}
	// Row G68: a preview only from the own store; on the broker route none is
	// made. A failure is a text note, never isError, and the whole result,
	// preview included, fits the frame.
	if d.Preview && r.Publication.Descriptor.Class == hfsc.ClassImage {
		if !rt.local {
			// Row G73: one record, with no URI, digest or publication.
			o.logSkip(ctx, "hfscmcp: preview skipped: the delivery goes through the broker")
		} else {
			res.Content = append(res.Content, preview(ctx, o, r))
			if !fitsFrame(o.frame(), res) {
				res.Content[len(res.Content)-1] = noteBlock("preview unavailable: too_large")
			}
		}
	}
	return res, nil
}

// noteBlock is a text block; a text that cannot be one is an empty block.
func noteBlock(s string) p.ContentBlock {
	b, err := p.ContentBlockFromTextContent(p.TextContent{Type: "text", Text: s})
	if err != nil {
		return p.ContentBlock{}
	}
	return b
}

// preview derives the fit-512 view in the own store and returns it as an
// image block, or a text block naming why there is none; the link stands
// either way (row G68).
func preview(ctx context.Context, o *Options, r *hfsc.Receipt) p.ContentBlock {
	text := noteBlock
	pub, err := o.Store.Derive(ctx, r.Publication.ID, "fit-512", hfsc.PublishSpec{Name: r.Publication.Descriptor.Name})
	if err != nil {
		return text("preview unavailable: " + reasonOf(err))
	}
	if pub.Descriptor.Size > readMaxOf(o.frame()) {
		return text("preview unavailable: too_large")
	}
	data, err := readAll(ctx, o.Store, pub.ID)
	if err != nil {
		return text("preview unavailable: " + reasonOf(err))
	}
	b, err := p.ContentBlockFromImageContent(p.ImageContent{Type: "image", MIMEType: pub.Descriptor.MediaType,
		Data: base64.StdEncoding.EncodeToString(data)})
	if err != nil {
		return text("preview unavailable: media_type")
	}
	return b
}

// reasonOf is an error's catalog name, never its text.
func reasonOf(err error) string {
	if we, ok := wire.FromError(err); ok {
		return we.Message
	}
	return "failed"
}
