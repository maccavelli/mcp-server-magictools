package query

import (
	"context"
	"slices"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/latest"
)

// SnapshotQuery selects a snapshot's sources and kinds (A.4).
type SnapshotQuery struct {
	Sources []string `json:"sources,omitempty"`
	Kinds   []string `json:"kinds,omitempty"`
}

// Freshness is one source's freshness in a snapshot (A.4).
type Freshness struct {
	Source   string    `json:"source"`
	LastSeen time.Time `json:"lastSeen"`
	Status   string    `json:"status"`
}

// Snapshot is an immutable snapshot (A.4): nothing in it is shared with the
// engine. State and Latest are A.2 stored records (row S35): each entity's
// and each series' newest stored record, as cssa.records.read returns the
// record at its position, still answered after its ring has evicted it.
type Snapshot struct {
	SnapshotID     string         `json:"snapshotId"`
	Generation     string         `json:"generation"`
	Watermark      uint64         `json:"watermark"`
	AsOf           time.Time      `json:"asOf"`
	Freshness      []Freshness    `json:"freshness"`
	MissingSources []string       `json:"missingSources"`
	State          []StoredRecord `json:"state"`
	Latest         []StoredRecord `json:"latest"`
}

// Snapshot returns the local engine's snapshot. The watermark is the default
// ring's next position: a snapshot reflects every default-channel record
// below it. A named source other than the engine's own is missing.
func (r *reader) Snapshot(ctx context.Context, q SnapshotQuery) (*Snapshot, error) {
	const op = "snapshot.get"
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := checkKinds(op, q.Kinds); err != nil {
		return nil, err
	}
	st := r.stores()
	now := st.Now()
	s := &Snapshot{SnapshotID: newID(), Generation: st.Generation, AsOf: now,
		Freshness: []Freshness{}, MissingSources: []string{}, State: []StoredRecord{}, Latest: []StoredRecord{}}
	if rg := st.Rings[core.ChannelDefault]; rg != nil {
		s.Watermark = rg.Next()
	}
	own := len(q.Sources) == 0
	for _, src := range q.Sources {
		if r.ownSource(src) {
			own = true
		} else if !slices.Contains(s.MissingSources, src) {
			s.MissingSources = append(s.MissingSources, src)
		}
	}
	if !own {
		return s, nil
	}
	s.Freshness = append(s.Freshness, Freshness{Source: st.ServiceName, LastSeen: now, Status: StatusLive})
	addSource(s, st, q.Kinds, "")
	return s, nil
}

// addSource adds one source's latest records to a snapshot (row S35): the
// local engine's, or a gateway source's (row S32), whose records carry the
// managed server that holds them (row A3; managed is "" locally). A kept
// record that no longer decodes is left out.
func addSource(s *Snapshot, st *core.Stores, kinds []string, managed string) {
	if st.Latest == nil {
		return
	}
	want := func(k cssa.Kind) bool { return len(kinds) == 0 || slices.Contains(kinds, string(k)) }
	add := func(dst *[]StoredRecord, items []latest.Item) {
		for _, it := range items {
			sr, err := storedOf(it.Record, core.ChannelDefault)
			if err != nil {
				continue
			}
			sr.ManagedServer = managed
			*dst = append(*dst, sr)
		}
	}
	if want(cssa.KindState) {
		add(&s.State, st.Latest.Entities())
	}
	if want(cssa.KindMetric) {
		add(&s.Latest, st.Latest.SeriesRecords())
	}
}
