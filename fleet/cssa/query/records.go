package query

import (
	"context"
	"slices"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// MaxPageRecords is the largest page a records read returns (A.4).
const MaxPageRecords = 500

// RecordsQuery is a records read of one ring (A.4, A.7).
type RecordsQuery struct {
	// Cursor is where the read resumes; empty starts at the oldest retained
	// record of the named ring.
	Cursor Cursor `json:"cursor,omitempty"`
	// Source names the ring's source; empty is the engine's own, locally.
	Source string `json:"source"`
	// Channel is "default" or "logs".
	Channel string `json:"channel"`
	// Kinds selects default-channel kinds (event, metric, span, state).
	Kinds []string `json:"kinds,omitempty"`
	// SeverityMin selects logs-channel records at or above a severity number.
	SeverityMin int `json:"severityMin,omitempty"`
	// Limit is 1 to 500.
	Limit int `json:"limit"`
}

// StoredRecord is the A.2 stored record: the wire record and the stored
// members every read returns. It is wire.StoredRecord, the DTO the S8 golden
// test holds to Appendix A, so A.2's stored record has one Go type.
type StoredRecord = wire.StoredRecord

// Gap is a range of one instance's sequence numbers the read will never
// see, in (instanceId, seq) terms (A.4).
type Gap struct {
	InstanceID string `json:"instanceId"`
	From       uint64 `json:"from"`
	To         uint64 `json:"to"`
	Reason     string `json:"reason"`
}

// Page is one records read's result (A.7).
type Page struct {
	Records []StoredRecord `json:"records"`
	Next    Cursor         `json:"nextCursor"`
	Gaps    []Gap          `json:"gaps"`
}

// checkRecordsQuery applies A.4's filter rules (row R13).
func checkRecordsQuery(q *RecordsQuery) error {
	const op = "records.read"
	switch q.Channel {
	case ChannelDefault:
		if q.SeverityMin != 0 {
			return invalid(op, "severityMin applies to the logs channel only")
		}
		if err := checkKinds(op, q.Kinds); err != nil {
			return err
		}
	case ChannelLogs:
		if len(q.Kinds) > 0 {
			return invalid(op, "kinds applies to the default channel only")
		}
	default:
		return invalid(op, "channel %q is not default or logs", q.Channel)
	}
	if q.Limit < 1 || q.Limit > MaxPageRecords {
		return invalid(op, "limit %d is outside 1-%d", q.Limit, MaxPageRecords)
	}
	return nil
}

// Records returns one page of one ring (rows R11, R12, R13). The cursor is
// the ring position, never a seq, so a respawn's new instance never repeats
// a record; gaps are one per instance.
func (r *reader) Records(ctx context.Context, q RecordsQuery) (*Page, error) {
	const op = "records.read"
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := checkRecordsQuery(&q); err != nil {
		return nil, err
	}
	if !r.ownSource(q.Source) {
		return nil, unavailable(op, "source %q has no ring here", q.Source)
	}
	return readRing(r.stores(), q)
}

// readRing is a records read of one source's stores, the local engine's or
// a gateway source's (row S32).
func readRing(st *core.Stores, q RecordsQuery) (*Page, error) {
	const op = "records.read"
	rg := st.Rings[q.Channel]
	if rg == nil {
		return nil, unavailable(op, "no %s ring", q.Channel)
	}
	rid := ringID(st.ServiceName, q.Channel)
	var from uint64
	if q.Cursor != "" {
		c, err := decodeCursor(q.Cursor)
		if err != nil {
			return nil, invalid(op, "malformed cursor")
		}
		if c.generation != st.Generation {
			return nil, qerr(op, cssa.CodeGenerationChanged, cssa.ErrGenerationChanged, "the engine restarted since the cursor")
		}
		if c.ring != rid {
			return nil, invalid(op, "the cursor names another ring than source %q, channel %s", st.ServiceName, q.Channel)
		}
		from = c.position
	}
	keep := func(h *ring.Header) bool {
		if q.Channel == ChannelLogs {
			return h.Severity >= q.SeverityMin
		}
		return len(q.Kinds) == 0 || slices.Contains(q.Kinds, core.KindName(h.Kind))
	}
	rp, err := rg.Read(from, q.Cursor != "", q.Limit, keep)
	if err != nil {
		return ringError(err, st.Generation, rid)
	}
	page := &Page{Next: encodeCursor(st.Generation, rid, rp.Next), Records: make([]StoredRecord, 0, len(rp.Records))}
	for _, rec := range rp.Records {
		sr, err := storedOf(rec, q.Channel)
		if err != nil {
			// The checksum held, yet the body does not decode: it is reported
			// as corrupt, as the ring reports one, ending the page before it
			// or, met first, resuming after it.
			if len(page.Records) > 0 {
				page.Next = encodeCursor(st.Generation, rid, rec.Position)
				break
			}
			return ringError(&ring.ResumeError{Err: ring.ErrCorrupt, Resume: rec.Position + 1}, st.Generation, rid)
		}
		page.Records = append(page.Records, sr)
	}
	page.Gaps = make([]Gap, 0, len(rp.Gaps))
	for _, g := range rp.Gaps {
		page.Gaps = append(page.Gaps, Gap{InstanceID: g.InstanceID, From: g.From, To: g.To, Reason: g.Reason})
	}
	return page, nil
}

// storedOf is a ring record as A.2's stored record of channel: the wire
// record and the stored members of its header, skewed included (row D7). A
// snapshot's elements are built the same way (row S35).
func storedOf(rec ring.Record, channel string) (StoredRecord, error) {
	body, err := cssa.DecodeRecord(rec.Body)
	if err != nil {
		return StoredRecord{}, err
	}
	sr := StoredRecord{Record: body, InstanceID: rec.InstanceID,
		ObservedTime: time.Unix(0, rec.Observed).UTC(), Channel: channel, Position: rec.Position, Skewed: rec.Skewed}
	// A record with a seq carries it; a captured stderr line has none, and
	// carries its spawn's child generation instead (A.2, row S8).
	if rec.HasSeq {
		seq := rec.Seq
		sr.Seq = &seq
	} else {
		cg := rec.ChildGeneration
		sr.ChildGeneration = &cg
	}
	return sr, nil
}
