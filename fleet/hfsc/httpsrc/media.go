package httpsrc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// check applies section 12 to the response headers and the sniffed head,
// before any byte reaches the caller, and returns the Response.
func (f *Fetcher) check(ctx context.Context, resp *http.Response, b *body, pol hfsc.Policy) (*Response, error) {
	br := b.head
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w %d", ErrStatus, resp.StatusCode)
	}
	if err := checkEncoding(resp.Header); err != nil {
		return nil, err
	}
	essence, err := mediaEssence(resp.Header.Get("Content-Type"), pol)
	if err != nil {
		return nil, err
	}
	if resp.ContentLength > pol.MaxSize {
		return nil, fmt.Errorf("%w: content length over %d bytes", hfsc.ErrTooLarge, pol.MaxSize)
	}
	head, err := br.Peek(sniffLen)
	if err != nil && !errors.Is(err, io.EOF) && ctx.Err() != nil {
		return nil, scrub(ctx, err)
	}
	if len(head) > 0 && strings.HasPrefix(http.DetectContentType(head), "text/html") {
		return nil, fmt.Errorf("%w: response refused: sniffed as text/html", hfsc.ErrNotMedia)
	}
	b.start(resp)
	return &Response{
		Body:      hfsc.ContextReader(ctx, b),
		MediaType: essence,
		Name:      nameOf(resp, pol.Class, essence),
		Length:    resp.ContentLength,
	}, nil
}

// checkEncoding refuses every Content-Encoding but identity (row N14).
func checkEncoding(h http.Header) error {
	for _, v := range h.Values("Content-Encoding") {
		for _, tok := range strings.Split(v, ",") {
			if t := strings.ToLower(strings.TrimSpace(tok)); t != "" && t != "identity" {
				return ErrEncoding
			}
		}
	}
	return nil
}

// mediaEssence is the declared type's essence, checked against the class
// (section 11; rows N6 and N18): HTML is not media; an image or video with
// application/octet-stream or no type is refused, whatever it would sniff
// as; binary takes a missing type as application/octet-stream.
func mediaEssence(contentType string, pol hfsc.Policy) (string, error) {
	essence := ""
	if contentType != "" {
		e, _, err := mime.ParseMediaType(contentType)
		if err != nil {
			return "", fmt.Errorf("%w: response refused: content type", hfsc.ErrMediaType)
		}
		essence = e
	}
	if essence == "text/html" || essence == "application/xhtml+xml" {
		return "", fmt.Errorf("%w: response refused: text/html", hfsc.ErrNotMedia)
	}
	if essence == "" && pol.Class == hfsc.ClassBinary {
		essence = "application/octet-stream"
	}
	if !slices.Contains(pol.AllowTypes, essence) {
		return "", fmt.Errorf("%w: response refused: media type", hfsc.ErrMediaType)
	}
	return essence, nil
}

// nameOf is row G47: Content-Disposition's filename* or filename, else the
// URL path's last segment, percent-decoded, always through NameFromOrigin.
func nameOf(resp *http.Response, class hfsc.MediaClass, essence string) string {
	raw := ""
	if _, params, err := mime.ParseMediaType(resp.Header.Get("Content-Disposition")); err == nil {
		raw = params["filename"]
	}
	if raw == "" && resp.Request != nil && resp.Request.URL != nil {
		p := resp.Request.URL.EscapedPath()
		seg := p[strings.LastIndex(p, "/")+1:]
		raw = seg
		if dec, err := url.PathUnescape(seg); err == nil {
			raw = dec
		}
	}
	return hfsc.NameFromOrigin(raw, class, essence)
}
