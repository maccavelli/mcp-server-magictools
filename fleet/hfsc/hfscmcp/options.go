package hfscmcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/maccavelli/go-mcp-lib/mcp"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

const (
	// grantKey is the params _meta key of the per-call grant (Appendix A.3).
	grantKey = "io.github.maccavelli/hfscGrant"
	// metaKey is the _meta key of a link's and a part's HFSC members (A.4).
	metaKey = "io.github.maccavelli/hfsc"
	// ManifestType is the media type of an object's manifest (A.4).
	ManifestType = "application/vnd.maccavelli.hfsc.manifest+json"

	envelope     = 65_536   // reserved for JSON-RPC and result overhead (section 10)
	defaultFrame = 4 << 20  // go-mcp-lib's default frame
	maxFrame     = 16 << 20 // the explicit frame the budgets follow up to (row G4)
	minPartSize  = 64 << 10 // the engine's smallest part size
)

var (
	// ErrNotLive is returned by Deliver and IngesterFor on a request that
	// carries no options from Live (row G60).
	ErrNotLive = errors.New("hfscmcp: the request carries no Live options")
	// ErrBrokered is returned by RegisterTools under a broker endpoint: a
	// child under a broker serves no reads, and calls Live only (row M16).
	ErrBrokered = errors.New("hfscmcp: RegisterTools under a broker endpoint")
	// errLiveTwice fails a request on a server where Live ran twice (row G64).
	errLiveTwice = errors.New("hfscmcp: Live was called more than once on this server")
)

// Options configures Live and RegisterTools. The host fills it; the package
// reads no environment.
type Options struct {
	// Authority is the URI authority of the process that serves the reads:
	// mcp://<Authority>/hfsc/<publication> (section 10). A process that links
	// to its own store or registers the tools must set it.
	Authority string
	// BrokerEndpoint is the broker's endpoint, as the host that spawned this
	// process passed it (MCP_HFSC_ENDPOINT, section 7). Empty means no broker:
	// every grant is ignored (row A11). Set, this process is a child under a
	// broker: it delivers through the broker under a call's grant and never
	// links to its own store (row M14).
	BrokerEndpoint string
	// FrameBytes is the go-mcp-lib frame this process's transport is
	// configured with; the budgets follow it (section 10, rows G4, G7). 0
	// means the 4 MiB default; at most 16 MiB. The reader's frame must be at
	// least this large.
	FrameBytes int64
	// Store is this process's own store: the one IngesterFor returns with no
	// grant and no endpoint, and the one hfsc_export derives views in. Nil
	// means none (row M14). Its PartSize must be this frame's part size.
	Store *hfsc.Store
	// Principal returns the reader's principal for a request (an
	// authenticated HTTP principal, for one); nil means Audience, the local
	// stdio trust scope (row G61). A read succeeds only when the principal
	// equals the publication's audience (row A6).
	Principal func(context.Context) string
	// Audience is the principal of every reader when Principal is nil.
	Audience string
	// Logger receives the package's one operational record: a Preview skipped
	// on the broker route (row G73). The record names no URI, digest or
	// publication. Nil logs nothing, not even through slog.Default.
	Logger *slog.Logger
}

func (o *Options) validate() error {
	if o.FrameBytes < 0 || o.FrameBytes > maxFrame {
		return fmt.Errorf("hfscmcp: FrameBytes %d is outside 0 to %d", o.FrameBytes, maxFrame)
	}
	if o.FrameBytes != 0 && partSizeOf(o.FrameBytes) < minPartSize {
		return fmt.Errorf("hfscmcp: FrameBytes %d leaves a part below %d bytes", o.FrameBytes, minPartSize)
	}
	for _, r := range o.Authority {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '.' && r != '-' {
			return fmt.Errorf("hfscmcp: Authority %q is not a lowercase host name", o.Authority)
		}
	}
	return nil
}

// logSkip writes msg at Info to Logger; a nil Logger writes nothing (row G73).
func (o *Options) logSkip(ctx context.Context, msg string) {
	if o.Logger == nil {
		return
	}
	o.Logger.LogAttrs(ctx, slog.LevelInfo, msg)
}

// principal is a request's reader principal: Principal(ctx), or Audience
// when Principal is nil (row G61).
func (o *Options) principal(ctx context.Context) string {
	if o.Principal != nil {
		return o.Principal(ctx)
	}
	return o.Audience
}

// frame returns the configured frame, 0 meaning the default.
func (o *Options) frame() int64 {
	if o.FrameBytes == 0 {
		return defaultFrame
	}
	return o.FrameBytes
}

// readMaxOf is section 10's readMax for a frame: ⌊(frame − envelope)·3/4⌋
// decoded bytes. 0 is the default frame.
func readMaxOf(frame int64) int64 {
	if frame == 0 {
		frame = defaultFrame
	}
	return (frame - envelope) * 3 / 4
}

// partSizeOf is the largest power of two at most readMaxOf(frame).
func partSizeOf(frame int64) int64 {
	r, n := readMaxOf(frame), int64(1)
	for n*2 <= r {
		n *= 2
	}
	return n
}

type optionsKey struct{}

// optionsFrom returns the options Live put in the request's context.
func optionsFrom(ctx context.Context) (*Options, bool) {
	o, ok := ctx.Value(optionsKey{}).(*Options)
	return o, ok
}

// Live is the one setup call a producer makes, once per server (row G60). It
// registers the grant key with server.RedactMeta, so go-mcp-lib removes the
// grant before every layer and log and only the delivery path reads it (row
// G8), and adds one user link that puts opts in each request's context, where
// Deliver and IngesterFor read them. It registers no tool or resource (row
// M16). A second Live on one server, or RegisterTools after Live, makes every
// request to that server fail with an internal error (row G64); Live itself
// cannot see the earlier call, because the package keeps no state.
func Live(server *mcp.Server, opts Options) error {
	if server == nil {
		return errors.New("hfscmcp: nil server")
	}
	if err := opts.validate(); err != nil {
		return err
	}
	if err := server.RedactMeta(grantKey); err != nil {
		return err
	}
	o := opts
	return server.UseMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (any, error) {
			if _, ok := optionsFrom(ctx); ok {
				return nil, errLiveTwice
			}
			return next(context.WithValue(ctx, optionsKey{}, &o), method, req)
		}
	})
}
