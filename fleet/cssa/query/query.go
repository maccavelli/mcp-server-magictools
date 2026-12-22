package query

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"
)

// Reader is the read API (section 4).
type Reader interface {
	// Snapshot returns an immutable snapshot: watermark, asOf, freshness,
	// latest state and values.
	Snapshot(ctx context.Context, q SnapshotQuery) (*Snapshot, error)
	// Records returns one bounded page of one ring.
	Records(ctx context.Context, q RecordsQuery) (*Page, error)
	// Series returns a windowed descriptor series or a derived series.
	Series(ctx context.Context, q SeriesQuery) (*SeriesResult, error)
	// Sources returns each source's status.
	Sources(ctx context.Context) ([]SourceStatus, error)
}

// Cursor is an opaque position in one ring (A.1).
type Cursor string

// Channels and source statuses.
const (
	ChannelDefault = core.ChannelDefault
	ChannelLogs    = core.ChannelLogs
	StatusLive     = "live"
)

// SourceStatus is one source's status (A.7).
type SourceStatus struct {
	ManagedServer string      `json:"managedServer,omitempty"`
	Source        cssa.Source `json:"source"`
	Status        string      `json:"status"`
	LastSeen      time.Time   `json:"lastSeen"`
	Skewed        bool        `json:"skewed,omitempty"`
}

// reader is the local Reader over one engine's stores.
type reader struct{ e *cssa.Engine }

// NewReader returns the local read API over e (section 9).
func NewReader(e *cssa.Engine) Reader { return &reader{e: e} }

// stores returns the engine's stores. It is called once per read; reading
// them runs nothing.
func (r *reader) stores() *core.Stores { return r.e.Stores(core.Mint()) }

// Sources returns the local engine's own source, live.
func (r *reader) Sources(ctx context.Context) ([]SourceStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	st := r.stores()
	return []SourceStatus{{Source: r.e.Source(), Status: StatusLive, LastSeen: st.Now()}}, nil
}

// ownSource reports whether name names the local engine's source; empty
// means the engine's own source.
func (r *reader) ownSource(name string) bool { return name == "" || name == r.e.Source().ServiceName }

func qerr(op string, code cssa.Code, sentinel error, format string, a ...any) error {
	return &cssa.Error{Op: op, Code: code, Err: fmt.Errorf("%w: "+format, append([]any{sentinel}, a...)...)}
}

func invalid(op, format string, a ...any) error {
	return qerr(op, cssa.CodeInvalidRecord, cssa.ErrInvalid, format, a...)
}

func unavailable(op, format string, a ...any) error {
	return qerr(op, cssa.CodeUnavailable, cssa.ErrUnavailable, format, a...)
}

// ringID names one ring, its source and channel, compactly enough that a
// cursor stays within A.1's 128 bytes whatever the source name.
func ringID(source, channel string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:8]) + ":" + channel
}

// cursor is a decoded Cursor: <generation>.<ring>.<position>.
type cursor struct {
	generation string
	ring       string
	position   uint64
}

func encodeCursor(generation, rid string, position uint64) Cursor {
	return Cursor(base64.RawURLEncoding.EncodeToString([]byte(generation + "." + rid + "." + strconv.FormatUint(position, 10))))
}

var errCursor = errors.New("not a cursor")

func decodeCursor(c Cursor) (cursor, error) {
	if len(c) > 128 {
		return cursor{}, errCursor
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(string(c))
	if err != nil {
		return cursor{}, errCursor
	}
	s := string(raw)
	first, last := strings.IndexByte(s, '.'), strings.LastIndexByte(s, '.')
	if first <= 0 || last <= first+1 {
		return cursor{}, errCursor
	}
	pos, err := strconv.ParseUint(s[last+1:], 10, 64)
	if err != nil {
		return cursor{}, errCursor
	}
	return cursor{generation: s[:first], ring: s[first+1 : last], position: pos}, nil
}

// ringError maps a ring read error to its A.5 code. A corrupt or
// newer-format record carries the cursor that resumes after it, in an
// otherwise empty page: the error is the only signal, never a flag.
func ringError(err error, generation, rid string) (*Page, error) {
	const op = "records.read"
	var re *ring.ResumeError
	resume := func() *Page {
		if re == nil {
			return nil
		}
		return &Page{Next: encodeCursor(generation, rid, re.Resume)}
	}
	_ = errors.As(err, &re)
	switch {
	case errors.Is(err, ring.ErrUnsupported):
		return resume(), qerr(op, cssa.CodeUnsupported, cssa.ErrUnsupported, "a record of a newer format")
	case errors.Is(err, ring.ErrCorrupt):
		return resume(), qerr(op, cssa.CodeCorruptRecord, cssa.ErrCorruptRecord, "a record failed its checksum")
	case errors.Is(err, ring.ErrExpired):
		return nil, qerr(op, cssa.CodeCursorExpired, cssa.ErrCursorExpired, "the cursor's records were overwritten")
	case errors.Is(err, ring.ErrBadCursor):
		return nil, invalid(op, "the cursor is beyond the ring's writer")
	}
	return nil, unavailable(op, "ring read: %v", err)
}

// newID returns a 128-bit random identifier in hex.
func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// recordKinds are the kinds a default-channel read or a snapshot may select.
var recordKinds = []string{string(cssa.KindEvent), string(cssa.KindMetric), string(cssa.KindSpan), string(cssa.KindState)}

func checkKinds(op string, kinds []string) error {
	for _, k := range kinds {
		if !slices.Contains(recordKinds, k) {
			return invalid(op, "kind %q is not one of %v", k, recordKinds)
		}
	}
	return nil
}
