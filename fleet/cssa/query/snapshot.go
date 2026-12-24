package query

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"maps"
	"slices"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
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

// StateEntry is one entity's latest state in a snapshot.
type StateEntry struct {
	Source    string         `json:"source"`
	Entity    string         `json:"entity"`
	SchemaID  cssa.SchemaID  `json:"schemaId"`
	Revision  uint64         `json:"revision"`
	Payload   jsontext.Value `json:"payload"`
	Tombstone bool           `json:"tombstone,omitempty"`
	Time      time.Time      `json:"time"`
	ExpiresAt time.Time      `json:"expiresAt"`
	Expired   bool           `json:"expired,omitempty"`
}

// HistogramValue is a histogram series' latest cumulative point.
type HistogramValue struct {
	Count        uint64    `json:"count"`
	Sum          float64   `json:"sum"`
	Bounds       []float64 `json:"bounds"`
	BucketCounts []uint64  `json:"bucketCounts"`
}

// LatestPoint is one series' latest sample in a snapshot: a value, a
// histogram, or a status with its reason (row S2: absence is never a zero).
type LatestPoint struct {
	Source       string            `json:"source"`
	DescriptorID cssa.DescriptorID `json:"descriptorId"`
	InstanceID   string            `json:"instanceId"`
	Dimensions   map[string]string `json:"dimensions,omitempty"`
	Time         time.Time         `json:"time"`
	StartTime    time.Time         `json:"startTime,omitzero"`
	Value        *float64          `json:"value,omitempty"`
	Histogram    *HistogramValue   `json:"histogram,omitempty"`
	Status       string            `json:"status,omitempty"`
	Reason       string            `json:"reason,omitempty"`
}

// Snapshot is an immutable snapshot (A.4): nothing in it is shared with the
// engine.
type Snapshot struct {
	SnapshotID     string        `json:"snapshotId"`
	Generation     string        `json:"generation"`
	Watermark      uint64        `json:"watermark"`
	AsOf           time.Time     `json:"asOf"`
	Freshness      []Freshness   `json:"freshness"`
	MissingSources []string      `json:"missingSources"`
	State          []StateEntry  `json:"state"`
	Latest         []LatestPoint `json:"latest"`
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
		Freshness: []Freshness{}, MissingSources: []string{}, State: []StateEntry{}, Latest: []LatestPoint{}}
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
	addSource(s, st, q.Kinds, now)
	return s, nil
}

// addSource adds one source's state and latest values to a snapshot (the
// local engine's, or a gateway source's, row S32).
func addSource(s *Snapshot, st *core.Stores, kinds []string, now time.Time) {
	want := func(k cssa.Kind) bool { return len(kinds) == 0 || slices.Contains(kinds, string(k)) }
	if want(cssa.KindState) {
		for _, v := range st.State.List(now) {
			s.State = append(s.State, StateEntry{Source: st.ServiceName, Entity: v.Key, SchemaID: cssa.SchemaID(v.SchemaID),
				Revision: v.Revision, Payload: jsontext.Value(bytes.Clone(v.Payload)), Tombstone: v.Tombstone,
				Time: v.Time, ExpiresAt: v.ExpiresAt, Expired: v.Expired})
		}
	}
	if want(cssa.KindMetric) {
		for _, si := range st.Series() {
			smp, ok := st.Windows.Latest(si.Key)
			if !ok {
				continue
			}
			p := LatestPoint{Source: st.ServiceName, DescriptorID: cssa.DescriptorID(si.DescriptorID), InstanceID: si.InstanceID,
				Dimensions: maps.Clone(si.Dimensions), Time: smp.Time, StartTime: smp.Start, Status: smp.Status, Reason: smp.Reason}
			switch {
			case smp.Status != "":
			case smp.Hist.Counts != nil:
				p.Histogram = &HistogramValue{Count: smp.Hist.Count, Sum: smp.Hist.Sum,
					Bounds: slices.Clone(smp.Hist.Bounds), BucketCounts: slices.Clone(smp.Hist.Counts)}
			default:
				v := smp.Value
				p.Value = &v
			}
			s.Latest = append(s.Latest, p)
		}
	}
}
