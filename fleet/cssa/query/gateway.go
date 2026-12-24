package query

import (
	"context"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

// gateway is the gateway's Reader over its sources' stores (row S32).
type gateway struct {
	sources func() []*core.Stores
}

// NewGatewayReader returns the gateway's read API over a set of sources'
// stores, as (*cssa.Ingress).Stores gives them (rows S32, S11). A Key that
// did not come from core.Mint, which only fleet/cssa packages can call, gets
// nil. A named source reads that source's stores, as NewReader reads the
// engine's; "*" in a series read reads every source whose catalog has the
// descriptor; a source with no stores answers as a missing ring does (A.4).
func NewGatewayReader(k core.Key, sources func() []*core.Stores) Reader {
	if !k.Valid() || sources == nil {
		return nil
	}
	return &gateway{sources: sources}
}

// list returns the sources' stores, sorted by source, nil ones left out.
func (g *gateway) list() []*core.Stores {
	var out []*core.Stores
	for _, st := range g.sources() {
		if st != nil {
			out = append(out, st)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Source < out[j].Source })
	return out
}

func (g *gateway) find(name string) *core.Stores {
	for _, st := range g.list() {
		if st.Source == name {
			return st
		}
	}
	return nil
}

// Sources returns each source's status.
func (g *gateway) Sources(ctx context.Context) ([]SourceStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := []SourceStatus{}
	for _, st := range g.list() {
		out = append(out, SourceStatus{ManagedServer: st.Source, Source: cssa.Source{ServiceName: st.Source, InstanceID: st.InstanceID},
			Status: StatusLive, LastSeen: st.Now()})
	}
	return out, nil
}

// Records reads one ring of a named source.
func (g *gateway) Records(ctx context.Context, q RecordsQuery) (*Page, error) {
	const op = "records.read"
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := checkRecordsQuery(&q); err != nil {
		return nil, err
	}
	st := g.find(q.Source)
	if st == nil {
		return nil, unavailable(op, "source %q has no ring here", q.Source)
	}
	return readRing(st, q)
}

// Snapshot returns the named sources' state and latest values, or every
// source's.
func (g *gateway) Snapshot(ctx context.Context, q SnapshotQuery) (*Snapshot, error) {
	const op = "snapshot.get"
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := checkKinds(op, q.Kinds); err != nil {
		return nil, err
	}
	all := g.list()
	s := &Snapshot{SnapshotID: newID(), Freshness: []Freshness{}, MissingSources: []string{}, State: []StateEntry{}, Latest: []LatestPoint{}}
	var picked []*core.Stores
	if len(q.Sources) == 0 {
		picked = all
	}
	for _, name := range q.Sources {
		i := slices.IndexFunc(all, func(st *core.Stores) bool { return st.Source == name })
		switch {
		case i >= 0 && !slices.Contains(picked, all[i]):
			picked = append(picked, all[i])
		case i < 0 && !slices.Contains(s.MissingSources, name):
			s.MissingSources = append(s.MissingSources, name)
		}
	}
	for _, st := range picked {
		now := st.Now()
		if s.AsOf.IsZero() {
			s.AsOf = now
		}
		if rg := st.Rings[core.ChannelDefault]; rg != nil {
			s.Watermark += rg.Next()
		}
		s.Freshness = append(s.Freshness, Freshness{Source: st.Source, LastSeen: now, Status: StatusLive})
		addSource(s, st, q.Kinds, now)
	}
	return s, nil
}

// Series reads a named source's series, or, with "*", one descriptor's
// series across the sources (row S11).
func (g *gateway) Series(ctx context.Context, q SeriesQuery) (*SeriesResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := checkSeriesQuery(&q); err != nil {
		return nil, err
	}
	if q.Source == AllSources {
		return mergedSeries(g.list(), &q)
	}
	st := g.find(q.Source)
	if st == nil {
		return nil, unavailable(opSeries, "source %q has no series here", q.Source)
	}
	if q.Derived != "" {
		return nil, unavailable(opSeries, "derived series of source %q are not read at the gateway", q.Source)
	}
	d, _, ok := descriptorOf(st, q.DescriptorID)
	if !ok {
		return nil, qerr(opSeries, cssa.CodeUnknownDescriptor, cssa.ErrUnknownDescriptor, "%s", q.DescriptorID)
	}
	return seriesOf(st, &d, &q)
}

// descriptorOf is a source's descriptor and its hash (row S32).
func descriptorOf(st *core.Stores, id cssa.DescriptorID) (cssa.Descriptor, string, bool) {
	if st.Descriptor == nil {
		return cssa.Descriptor{}, "", false
	}
	a, hash, ok := st.Descriptor(string(id))
	if !ok {
		return cssa.Descriptor{}, "", false
	}
	d, ok := a.(cssa.Descriptor)
	return d, hash, ok
}

// hashGroup is the series of one descriptor hash, merged by dimensions.
type hashGroup struct {
	hash   string
	d      cssa.Descriptor
	stores []*core.Stores
	index  map[string]*group
	order  []*group
}

// hashGroupOf finds or makes the group of hash in hgs.
func hashGroupOf(hgs *[]*hashGroup, hash string, d cssa.Descriptor) *hashGroup {
	i := slices.IndexFunc(*hgs, func(h *hashGroup) bool { return h.hash == hash })
	if i < 0 {
		*hgs = append(*hgs, &hashGroup{hash: hash, d: d, index: map[string]*group{}})
		i = len(*hgs) - 1
	}
	return (*hgs)[i]
}

// mergedSeries is the series read with source "*" (row S11, record passes
// 30 and 31): one descriptor's series across every source that registered
// it, grouped by that descriptor's hash. Within a group, series with equal
// dimensions are merged; groups of different hashes are returned side by
// side, never combined, with NotMerged set. Each source counts its current
// instance. A value read over a group of more than one series is 3005 unless
// groupBy separates them; derived is 3005.
func mergedSeries(stores []*core.Stores, q *SeriesQuery) (*SeriesResult, error) {
	if q.Derived != "" {
		return nil, invalid(opSeries, "derived with source * (row S11)")
	}
	// A series belongs to the hash it was stored under (row D26: an
	// instance's series keep their hash after a later instance replaces the
	// descriptor); a source with none yet adds its current hash's group.
	var hgs []*hashGroup
	for _, st := range stores {
		d, hash, ok := descriptorOf(st, q.DescriptorID)
		if !ok {
			continue
		}
		seen := false
		for _, g := range groups(st, d.ID, q.GroupBy, q.Filters, nil) {
			for _, m := range g.members {
				sh := m.DescriptorHash
				if sh == "" {
					sh = hash
				}
				hg := hashGroupOf(&hgs, sh, d)
				seen = seen || sh == hash
				key := dimsKey(g.dims)
				mg := hg.index[key]
				if mg == nil {
					mg = &group{dims: maps.Clone(g.dims), stores: []*core.Stores{}}
					hg.index[key] = mg
					hg.order = append(hg.order, mg)
				}
				mg.members = append(mg.members, m)
				mg.stores = append(mg.stores, st)
				if !slices.Contains(hg.stores, st) {
					hg.stores = append(hg.stores, st)
				}
			}
		}
		if !seen {
			hg := hashGroupOf(&hgs, hash, d)
			hg.stores = append(hg.stores, st)
		}
	}
	if len(hgs) == 0 {
		return nil, qerr(opSeries, cssa.CodeUnknownDescriptor, cssa.ErrUnknownDescriptor, "%s", q.DescriptorID)
	}
	res := &SeriesResult{Series: []Series{}, NotMerged: len(hgs) > 1}
	length := windowOf(q)
	for _, hg := range hgs {
		if err := checkDims(&hg.d, q); err != nil {
			return nil, err
		}
		tr, err := transform(&hg.d, q)
		if err != nil {
			return nil, err
		}
		now := hg.stores[0].Now()
		for _, mg := range hg.order {
			pts, insufficient, err := groupPoints(hg.stores[0], &hg.d, mg, tr, q.Quantile, length, now)
			if err != nil {
				return nil, err
			}
			var names []string
			for _, st := range mg.stores {
				if !slices.Contains(names, st.Source) {
					names = append(names, st.Source)
				}
			}
			sort.Strings(names)
			res.InsufficientData = res.InsufficientData || insufficient
			res.Series = append(res.Series, Series{Dimensions: mg.dims, Points: pts, DescriptorHash: hg.hash, Sources: names})
		}
	}
	if len(res.Series) == 0 {
		res.InsufficientData = true
	}
	return res, nil
}

func windowOf(q *SeriesQuery) time.Duration { return time.Duration(q.WindowSeconds) * time.Second }

// dimsKey is a dimension set's key, independent of map order.
func dimsKey(dims map[string]string) string {
	keys := slices.Sorted(maps.Keys(dims))
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(k + "=" + dims[k] + "\x00")
	}
	return b.String()
}
