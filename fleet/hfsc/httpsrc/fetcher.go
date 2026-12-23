// Package httpsrc is the safe HTTP source of MADR 0044 section 12. It opens a
// URL for an hfsc ingest and refuses anything that could reach a private or
// special-purpose address, carry a credential into an error or a log, or
// deliver something other than the media the caller asked for.
package httpsrc

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

const (
	maxURL         = 4 << 10  // row N9
	maxHeaderBytes = 64 << 10 // row N9
	maxRedirects   = 5        // row N2
	sniffLen       = 512      // the http.DetectContentType window
)

// Options configures New. No field changes the dial guard, the resolver, the
// transport, the dialer or TLS, and none may (row N17).
type Options struct {
	// Ports lists the ports allowed besides 80 and 443 (row N9).
	Ports []uint16
	// Policies replaces the class policies, by class; a class it does not
	// name keeps hfsc.DefaultPolicies(). Open uses a policy's AllowTypes,
	// MaxSize and Deadline.
	Policies []hfsc.Policy
	// Logger receives debug records of refusals; nil discards them. No record
	// carries a URL or any part of one (row N16).
	Logger *slog.Logger
}

// timeouts are row N12's bounds.
type timeouts struct {
	dial, tls, headers, noProgress time.Duration
}

// Fetcher opens URLs. It is safe for concurrent use.
type Fetcher struct {
	ports    map[uint16]bool
	policies map[hfsc.MediaClass]hfsc.Policy
	log      *slog.Logger
	special  []netip.Prefix

	// The test seams of section 12: unexported, set only by this package's
	// tests, and nil (the production behaviour) otherwise. New sets timeouts.
	lookup    func(ctx context.Context, host string) ([]netip.Addr, error)
	dialGuard func(netip.AddrPort) bool
	rootCAs   *x509.CertPool
	timeouts  timeouts
}

// Response is an opened fetch whose headers passed every check.
type Response struct {
	// Body is the content, wrapped in hfsc.ContextReader; close it. A read
	// fails with an error wrapping hfsc.ErrTooLarge at byte MaxSize+1,
	// hfsc.ErrIntegrity when a Repr-Digest does not match at EOF, or
	// ErrRestart.
	Body io.ReadCloser
	// MediaType is the declared media type's essence, on the class
	// allowlist.
	MediaType string
	// Name is the display name, from Content-Disposition or else the URL
	// path, through hfsc.NameFromOrigin (row G47).
	Name string
	// Length is the declared Content-Length, or -1 when unknown.
	Length int64
}

// ErrRestart is a resumed fetch whose server answered the Range request with
// the whole object (200) rather than the rest of it (row N4). The bytes
// already read cannot be taken back, so the body read fails with an error
// wrapping ErrRestart, and the upload it fed must abort with nothing
// committed. The caller's contract: retry the whole fetch and ingest once,
// with a new operation key, inside the same class deadline; a second
// ErrRestart is final.
var ErrRestart = errors.New("httpsrc: the server restarted the transfer")

// The refusal classes an adopter tells apart with errors.Is, to decide
// whether a retry can help (row G58). None carries a URL (row N16).
var (
	// ErrBlocked is the dial guard's refusal of a private or special-purpose
	// address, by name, literal, rebinding or redirect (rows N1, N10, N17).
	// No retry can fix it.
	ErrBlocked = errors.New("dial refused: special-purpose address")
	// ErrTLS is a server certificate that did not verify (row N15).
	ErrTLS = errors.New("tls refused: certificate not verified")
	// ErrStalled is a read that waited on the network longer than the
	// no-progress bound (rows N12, G59). A retry may help.
	ErrStalled = errors.New("body stalled: no progress")
	// ErrDowngrade is a redirect from https to http (row N2).
	ErrDowngrade = errors.New("redirect refused: https to http")
	// ErrEncoding is a Content-Encoding other than identity (row N14).
	ErrEncoding = errors.New("response refused: content encoding")
	// ErrStatus is a response status other than 200; the error names the
	// status code.
	ErrStatus = errors.New("response refused: status")
)

// The refusals no row names a sentinel for. None carries a URL (row N16).
var (
	errLookup        = errors.New("dial refused: lookup failed")
	errRedirectCount = errors.New("redirect refused: more than 5")
	errResume        = errors.New("resume refused")
	errClosed        = errors.New("body closed")
)

// New returns a Fetcher with section 12's bounds. A policy whose MaxSize or
// Deadline is zero or less is refused with an error wrapping hfsc.ErrInvalid,
// as hfsc.New refuses it (row G55).
func New(opts Options) (*Fetcher, error) {
	for _, p := range opts.Policies {
		if p.MaxSize <= 0 || p.Deadline <= 0 {
			return nil, fmt.Errorf("httpsrc: %w: the policy for %q needs a positive MaxSize and Deadline", hfsc.ErrInvalid, p.Class)
		}
	}
	f := &Fetcher{
		ports:    map[uint16]bool{80: true, 443: true},
		policies: map[hfsc.MediaClass]hfsc.Policy{},
		log:      opts.Logger,
		special:  parseSpecial(),
		timeouts: timeouts{dial: 10 * time.Second, tls: 10 * time.Second, headers: 30 * time.Second, noProgress: 30 * time.Second},
	}
	for _, p := range opts.Ports {
		f.ports[p] = true
	}
	for _, p := range hfsc.DefaultPolicies() {
		f.policies[p.Class] = p
	}
	for _, p := range opts.Policies {
		f.policies[p.Class] = p
	}
	if f.log == nil {
		f.log = slog.New(slog.DiscardHandler)
	}
	return f, nil
}

// Open fetches rawURL for the class accept. It returns a Response only when
// the URL, every redirect, every dial and the response headers pass section
// 12's checks; the body is checked as it is read. The fetch is bounded by the
// class deadline and by ctx.
func (f *Fetcher) Open(ctx context.Context, rawURL string, accept hfsc.MediaClass) (*Response, error) {
	pol, ok := f.policies[accept]
	if !ok {
		return nil, f.refuse("url", invalid("url", "class"))
	}
	if len(rawURL) > maxURL {
		return nil, f.refuse("url", invalid("url", "length"))
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, f.refuse("url", invalid("url", "syntax"))
	}
	if err := f.checkURL(u, "url"); err != nil {
		return nil, f.refuse("url", err)
	}
	dctx, dcancel := context.WithTimeout(ctx, pol.Deadline)
	fctx, fcancel := context.WithCancelCause(dctx)
	tr := f.transport()
	client := &http.Client{Transport: tr, CheckRedirect: f.checkRedirect}
	resp, err := f.get(fctx, client, u, nil) //nolint:bodyclose // the body is b's; b.Close closes it
	if err != nil {
		fcancel(errClosed)
		dcancel()
		tr.CloseIdleConnections()
		return nil, f.refuse("request", err)
	}
	b := newBody(fctx, f, fcancel, dcancel, tr, client, resp, pol.MaxSize)
	r, err := f.check(fctx, resp, b, pol)
	if err != nil {
		discard(b.Close())
		return nil, f.refuse("response", err)
	}
	return r, nil
}

// transport is a fresh transport for one fetch, so the seams are read when
// the fetch starts: no proxy, the guarded dialer, verified TLS 1.2 or later,
// identity encoding, and row N12's bounds. There is no cookie jar and no
// http.Client.Timeout (0039 F9).
func (f *Fetcher) transport() *http.Transport {
	return &http.Transport{
		Proxy:                  nil,
		DialContext:            f.dial,
		TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: f.rootCAs},
		TLSHandshakeTimeout:    f.timeouts.tls,
		ResponseHeaderTimeout:  f.timeouts.headers,
		MaxResponseHeaderBytes: maxHeaderBytes,
		DisableCompression:     true,
	}
}

// get sends one GET, with extra headers, and returns its response or a
// scrubbed error.
func (f *Fetcher) get(ctx context.Context, c *http.Client, u *url.URL, extra http.Header) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return nil, invalid("url", "request")
	}
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("Want-Repr-Digest", "sha-256=10")
	for k, v := range extra {
		req.Header[k] = v
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, scrub(ctx, err)
	}
	return resp, nil
}

// checkURL applies row N9 to a URL Open is given or a redirect names.
func (f *Fetcher) checkURL(u *url.URL, step string) error {
	switch {
	case len(u.String()) > maxURL:
		return invalid(step, "length")
	case u.Scheme != "http" && u.Scheme != "https":
		return invalid(step, "scheme")
	case u.Opaque != "":
		return invalid(step, "opaque")
	case u.User != nil:
		return invalid(step, "userinfo")
	case u.Hostname() == "":
		return invalid(step, "host")
	}
	port := u.Port()
	if port == "" {
		return nil
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || !f.ports[uint16(n)] { //nolint:gosec // G115: ParseUint's bitSize 16 bounds n
		return invalid(step, "port")
	}
	return nil
}

// checkRedirect is rows N2 and N10: at most five redirects, no https to http
// downgrade, and N9 on every target; N1 applies at the target's dial.
func (f *Fetcher) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > maxRedirects {
		return errRedirectCount
	}
	if req.URL.Scheme == "http" {
		for _, v := range via {
			if v.URL.Scheme == "https" {
				return ErrDowngrade
			}
		}
	}
	return f.checkURL(req.URL, "redirect")
}

func invalid(step, rule string) error {
	return fmt.Errorf("%w: %s refused: %s", hfsc.ErrInvalid, step, rule)
}

// refuse names the step, logs the refusal, and returns it. err is already
// scrubbed (row N16).
func (f *Fetcher) refuse(step string, err error) error {
	err = fmt.Errorf("httpsrc: %s: %w", step, err)
	f.log.Debug("httpsrc: fetch refused", "step", step, "error", err.Error())
	return err
}

// scrub removes every URL and address from err (row N16): a *url.Error is
// unwrapped to its Err and a *net.OpError to its Err; a redirect Location that
// does not parse, which net/http quotes whole, becomes the refusal
// "redirect refused: location"; a certificate failure, which can name the
// host, becomes ErrTLS; a lookup failure, which names it, becomes errLookup;
// an error after the fetch's context ended
// becomes that context's cause (a stall, the deadline, or the caller's
// cancellation).
func scrub(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	return scrubErr(err)
}

func discard(error) {}
