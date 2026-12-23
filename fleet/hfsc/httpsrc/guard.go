package httpsrc

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"syscall"
)

// specialPrefix is one entry of the generated special-purpose table.
type specialPrefix struct{ cidr, name string }

// parseSpecial parses the generated table; TestSpecialTableMatchesSnapshot
// holds it to the registries, so every entry parses.
func parseSpecial() []netip.Prefix {
	out := make([]netip.Prefix, 0, len(specialTable))
	for _, s := range specialTable {
		out = append(out, netip.MustParsePrefix(s.cidr))
	}
	return out
}

// dial resolves host through the lookup seam (production: the default
// resolver) and dials each address; the guard runs in ControlContext on the
// address actually dialed, never on the name (row N1).
func (f *Fetcher) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, ErrBlocked
	}
	port, err := strconv.ParseUint(portStr, 10, 16)
	if err != nil {
		return nil, ErrBlocked
	}
	ips, err := f.resolve(ctx, host)
	if err != nil {
		return nil, err
	}
	d := &net.Dialer{Timeout: f.timeouts.dial, ControlContext: f.control}
	var first error
	for _, ip := range ips {
		c, err := d.DialContext(ctx, network, netip.AddrPortFrom(ip, uint16(port)).String()) //nolint:gosec // G115: ParseUint's bitSize 16 bounds port
		if err == nil {
			return c, nil
		}
		if first == nil {
			first = err
		}
	}
	return nil, scrubErr(first)
}

func (f *Fetcher) resolve(ctx context.Context, host string) ([]netip.Addr, error) {
	if a, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{a}, nil
	}
	lookup := f.lookup
	if lookup == nil {
		lookup = func(ctx context.Context, host string) ([]netip.Addr, error) {
			return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		}
	}
	ips, err := lookup(ctx, host)
	if err != nil || len(ips) == 0 {
		return nil, errLookup
	}
	return ips, nil
}

// control is the dial guard (row N1): the dialed address, unmapped, must be
// global unicast, not private, and in no special-purpose prefix. The
// dialGuard seam may exempt an address in tests only.
func (f *Fetcher) control(_ context.Context, _, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return ErrBlocked
	}
	ap = netip.AddrPortFrom(ap.Addr().Unmap().WithZone(""), ap.Port())
	if f.dialGuard != nil && f.dialGuard(ap) {
		return nil
	}
	if !f.allowed(ap.Addr()) {
		return ErrBlocked
	}
	return nil
}

func (f *Fetcher) allowed(a netip.Addr) bool {
	if !a.IsGlobalUnicast() || a.IsPrivate() {
		return false
	}
	for _, p := range f.special {
		if p.Contains(a) {
			return false
		}
	}
	return true
}

// locationPrefix begins net/http's error for a redirect Location that does
// not parse, which quotes the whole Location (net/http client.go).
const locationPrefix = "failed to parse Location header"

// scrubErr is scrub without a context: it unwraps *url.Error and
// *net.OpError, and replaces certificate, lookup and redirect-Location
// failures (row N16).
func scrubErr(err error) error {
	var (
		cve *tls.CertificateVerificationError
		he  x509.HostnameError
		ua  x509.UnknownAuthorityError
		ci  x509.CertificateInvalidError
		dns *net.DNSError
	)
	switch {
	case err == nil:
		return nil
	case errors.As(err, &cve), errors.As(err, &he), errors.As(err, &ua), errors.As(err, &ci):
		return ErrTLS
	case errors.As(err, &dns):
		return errLookup
	}
	for {
		var (
			ue *url.Error
			oe *net.OpError
		)
		switch {
		case errors.As(err, &ue) && ue.Err != nil && strings.HasPrefix(ue.Err.Error(), locationPrefix):
			return invalid("redirect", "location")
		case errors.As(err, &ue) && ue.Err != nil:
			err = ue.Err
		case errors.As(err, &oe) && oe.Err != nil:
			err = oe.Err
		default:
			return err
		}
	}
}
