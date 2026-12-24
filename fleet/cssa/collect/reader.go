package collect

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
)

// genBytes is the receiver generation's size in a cursor: 16 bytes, the 32
// hex digits of A.4's generation.
const genBytes = 16

// Reader returns the gateway's read API over the collector's sources: every
// managed server whose stores are open or kept (rows S32, D26). Its cursors
// carry the receiver generation, so a cursor from before an in-process
// restart is 3012 (row D5); its pages carry the producers' gap reasons and
// the collector's (row W13); its statuses are the collector's (rows D6, D12,
// D14).
func (c *Collector) Reader() query.Reader {
	return &gwReader{c: c, g: query.NewGatewayReader(core.Mint(), c.sourceStores)}
}

// sourceStores is every kept source's stores; a released source leaves the
// list (row D26).
func (c *Collector) sourceStores() []*core.Stores {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []*core.Stores
	for name, in := range c.sources {
		st := in.Stores(core.Mint())
		if st == nil {
			delete(c.sources, name)
			continue
		}
		out = append(out, st)
	}
	return out
}

type gwReader struct {
	c *Collector
	g query.Reader
}

// Sources is each source's status from the collector's table (rows D6, D12,
// D14).
func (r *gwReader) Sources(ctx context.Context) ([]query.SourceStatus, error) {
	out, err := r.g.Sources(ctx)
	if err != nil {
		return nil, err
	}
	now := r.c.now()
	for i := range out {
		out[i].Status, out[i].LastSeen, out[i].Skewed = r.c.statusOf(out[i].ManagedServer, now)
	}
	return out, nil
}

// Snapshot is the gateway's snapshot with each source's freshness from the
// collector's table, under the receiver generation (rows D5, D6). A stale
// source keeps its last state and values.
func (r *gwReader) Snapshot(ctx context.Context, q query.SnapshotQuery) (*query.Snapshot, error) {
	s, err := r.g.Snapshot(ctx, q)
	if err != nil {
		return nil, err
	}
	now := r.c.now()
	for i := range s.Freshness {
		f := &s.Freshness[i]
		f.Status, f.LastSeen, _ = r.c.statusOf(f.Source, now)
	}
	r.c.mu.Lock()
	s.Generation = r.c.generation
	r.c.mu.Unlock()
	return s, nil
}

// Series is the gateway's series read (row S11).
func (r *gwReader) Series(ctx context.Context, q query.SeriesQuery) (*query.SeriesResult, error) {
	return r.g.Series(ctx, q)
}

// Records is the gateway's records read under the receiver generation's
// cursor, with the gap labels whose position the page covers (rows D5, W13).
func (r *gwReader) Records(ctx context.Context, q query.RecordsQuery) (*query.Page, error) {
	const op = "records.read"
	r.c.mu.Lock()
	gen := r.c.generation
	r.c.mu.Unlock()
	var from uint64
	if q.Cursor != "" {
		inner, pos, err := unwrapCursor(q.Cursor, gen)
		if err != nil {
			return nil, err
		}
		q.Cursor, from = inner, pos
	}
	p, err := r.g.Records(ctx, q)
	if err != nil {
		return nil, err
	}
	next, ok := innerCursor(p.Next)
	if !ok {
		return nil, &cssa.Error{Op: op, Code: cssa.CodeUnavailable, Err: cssa.ErrUnavailable}
	}
	head := false
	r.c.mu.Lock()
	in := r.c.sources[q.Source]
	r.c.mu.Unlock()
	if in != nil {
		head = ringNext(in, q.Channel) == next
	}
	for _, e := range r.c.gapLogFor(q.Source, q.Channel).within(from, next, head) {
		p.Gaps = append(p.Gaps, query.Gap{InstanceID: e.instance, From: e.from, To: e.to, Reason: e.reason})
	}
	p.Next = wrapCursor(gen, p.Next)
	return p, nil
}

// errCursor is a cursor that is not one of this collector's (3005).
var errCursor = &cssa.Error{Op: "records.read", Code: cssa.CodeInvalidRecord, Err: cssa.ErrInvalid}

// errGeneration is a cursor from before a restart (3012).
var errGeneration = &cssa.Error{Op: "records.read", Code: cssa.CodeGenerationChanged, Err: cssa.ErrGenerationChanged}

// wrapCursor is the collector's cursor: base64url of the receiver
// generation's 16 bytes followed by the ring cursor's bytes (A.1's
// <generation>.<ring>.<position>). It fits A.1's 128 bytes.
func wrapCursor(gen string, inner query.Cursor) query.Cursor {
	g, err := hex.DecodeString(gen)
	if err != nil || len(g) != genBytes {
		return ""
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(string(inner))
	if err != nil {
		return ""
	}
	return query.Cursor(base64.RawURLEncoding.EncodeToString(append(g, raw...)))
}

// unwrapCursor checks a collector cursor against the receiver generation and
// returns the ring cursor and its position: a malformed one is 3005, one of
// another generation 3012 (row D5).
func unwrapCursor(cur query.Cursor, gen string) (query.Cursor, uint64, error) {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(string(cur))
	if err != nil || len(raw) <= genBytes {
		return "", 0, errCursor
	}
	if hex.EncodeToString(raw[:genBytes]) != gen {
		return "", 0, errGeneration
	}
	inner := query.Cursor(base64.RawURLEncoding.EncodeToString(raw[genBytes:]))
	pos, ok := innerCursor(inner)
	if !ok {
		return "", 0, errCursor
	}
	return inner, pos, nil
}

// innerCursor reads a ring cursor's position: A.1's
// <generation>.<ring>.<position>, base64url-encoded.
func innerCursor(c query.Cursor) (uint64, bool) {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(string(c))
	if err != nil {
		return 0, false
	}
	s := string(raw)
	i := strings.LastIndexByte(s, '.')
	if i < 0 {
		return 0, false
	}
	pos, err := strconv.ParseUint(s[i+1:], 10, 64)
	if err != nil {
		return 0, false
	}
	return pos, true
}
