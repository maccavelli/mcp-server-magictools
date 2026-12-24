package query

import (
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

var (
	hitsDesc  = cssa.Descriptor{ID: "svc.hits", Name: "svc.hits", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true, Dimensions: []cssa.Dimension{{Name: "tool"}}}
	depthDesc = cssa.Descriptor{ID: "svc.depth", Name: "svc.depth", Instrument: "gauge", Unit: "1", ValueType: "int", Dimensions: []cssa.Dimension{{Name: "queue"}}}
)

func inst(c byte) string { return strings.Repeat(string(c), 32) }

// source opens the ingress of managed on e and puts descs from instance.
func source(t *testing.T, e *cssa.Engine, managed, instance string, descs ...cssa.Descriptor) *cssa.Ingress {
	t.Helper()
	in, err := e.OpenIngress(core.Mint(), managed)
	if err != nil {
		t.Fatal(err)
	}
	if err := in.PutCatalog(bg, instance, cssa.Catalog{Descriptors: descs}); err != nil {
		t.Fatalf("put %s: %v", managed, err)
	}
	return in
}

// store checks and stores records stamped with instance, seq from 0.
func store(t *testing.T, in *cssa.Ingress, instance string, rs ...cssa.Record) {
	t.Helper()
	for i, r := range rs {
		c, err := in.Check(r)
		if err != nil {
			t.Fatalf("check %+v: %v", r, err)
		}
		if err := in.Store(c, cssa.Stamp{Channel: core.ChannelDefault, InstanceID: instance, Seq: uint64(i), Observed: r.Time}); err != nil {
			t.Fatalf("store %+v: %v", r, err)
		}
	}
}

func gaugeAt(sec int, v int64, queue string) cssa.Record {
	n := cssa.IntNum(v)
	return cssa.Record{Time: at(sec), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.depth", Attributes: cssa.Attributes{cssa.String("queue", queue)}, Gauge: &cssa.GaugePoint{Value: &n}}}
}

func gwOver(ins ...*cssa.Ingress) Reader {
	return NewGatewayReader(core.Mint(), func() []*core.Stores {
		var out []*core.Stores
		for _, in := range ins {
			out = append(out, in.Stores(core.Mint()))
		}
		return out
	})
}

// TestGatewayReaderSources (0046 row S32, record pass 31): the gateway
// reader answers each named source from its own stores, "*" spans the
// sources, a source with no stores answers as a missing ring does, and a
// forged Key gets no reader.
func TestGatewayReaderSources(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc, nil)
	a := source(t, e, "alpha", inst('a'), hitsDesc)
	b := source(t, e, "beta", inst('b'), hitsDesc)
	store(t, a, inst('a'), sumAt("svc.hits", 1, 5, cssa.String("tool", "x")))
	store(t, b, inst('b'), sumAt("svc.hits", 1, 7, cssa.String("tool", "y")), sumAt("svc.hits", 2, 8, cssa.String("tool", "y")))
	r := gwOver(a, b)
	for name, want := range map[string]struct {
		n    int
		inst string
	}{"alpha": {1, inst('a')}, "beta": {2, inst('b')}} {
		p, err := r.Records(bg, RecordsQuery{Source: name, Channel: ChannelDefault, Limit: 10})
		if err != nil || len(p.Records) != want.n || p.Records[0].InstanceID != want.inst {
			t.Errorf("FAIL source %s read %+v, %v; want %d records of %s", name, p, err, want.n, want.inst)
		}
		res, err := r.Series(bg, SeriesQuery{Source: name, DescriptorID: "svc.hits", Transform: TransformValue, WindowSeconds: 60})
		if err != nil || len(res.Series) != 1 || res.Series[0].DescriptorHash != "" {
			t.Errorf("FAIL source %s series %+v, %v", name, res, err)
		}
	}
	res, err := r.Series(bg, SeriesQuery{Source: AllSources, DescriptorID: "svc.hits", Transform: TransformValue, WindowSeconds: 60})
	if err != nil || len(res.Series) != 2 || res.Series[0].Sources[0] == res.Series[1].Sources[0] {
		t.Errorf("FAIL * over two sources: %+v, %v", res, err)
	}
	_, err = r.Records(bg, RecordsQuery{Source: "gamma", Channel: ChannelDefault, Limit: 10})
	wantCode(t, "a source with no stores", err, cssa.CodeUnavailable, cssa.ErrUnavailable)
	if NewGatewayReader(core.Key{}, func() []*core.Stores { return nil }) != nil {
		t.Errorf("FAIL a forged Key got a gateway reader")
	}
	st, err := r.Sources(bg)
	if err != nil || len(st) != 2 {
		t.Errorf("FAIL Sources = %+v, %v", st, err)
	}
}

// TestCrossSourceMergeNeedsSameHash (0046 row S11, record passes 30 and 31),
// through the gateway reader: sources of one descriptor hash merge into one
// group naming both; a source of another hash gives a second group and
// notMerged; derived with * is 3005; value over two series of one group is
// 3005 unless groupBy separates them, while rate merges; each source counts
// its current instance only.
func TestCrossSourceMergeNeedsSameHash(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc, nil)
	other := hitsDesc
	other.Description = "another definition"
	a := source(t, e, "alpha", inst('a'), hitsDesc, depthDesc)
	b := source(t, e, "beta", inst('b'), hitsDesc, depthDesc)
	g := source(t, e, "gamma", inst('c'), other)
	x := cssa.String("tool", "x")
	store(t, a, inst('a'), sumAt("svc.hits", 1, 1, x), sumAt("svc.hits", 11, 11, x))
	store(t, b, inst('b'), sumAt("svc.hits", 1, 1, x), sumAt("svc.hits", 11, 21, x))
	store(t, g, inst('c'), sumAt("svc.hits", 1, 1, x), sumAt("svc.hits", 11, 31, x))
	fc.Advance(12 * time.Second)
	_, h1, _ := a.Stores(core.Mint()).Descriptor("svc.hits")
	_, h2, _ := g.Stores(core.Mint()).Descriptor("svc.hits")
	if h1 == h2 {
		t.Fatalf("the two definitions share a hash")
	}
	q := SeriesQuery{Source: AllSources, DescriptorID: "svc.hits", Transform: TransformIncrease, WindowSeconds: 60}
	res, err := gwOver(a, b).Series(bg, q)
	if err != nil || res.NotMerged || len(res.Series) != 1 || res.Series[0].DescriptorHash != h1 ||
		strings.Join(res.Series[0].Sources, ",") != "alpha,beta" {
		t.Fatalf("FAIL two sources of one hash: %+v, %v; want one group of alpha and beta, hash %s", res, err, h1)
	}
	if p := res.Series[0].Points; len(p) != 1 || p[0].Value == nil || *p[0].Value != 30 {
		t.Errorf("FAIL the merged increase %+v, want 10 + 20", res.Series[0].Points)
	}
	res, err = gwOver(a, b, g).Series(bg, q)
	if err != nil || !res.NotMerged || len(res.Series) != 2 || res.Series[0].DescriptorHash == res.Series[1].DescriptorHash {
		t.Fatalf("FAIL a third source of another hash: %+v, %v; want two groups and notMerged", res, err)
	}
	for _, s := range res.Series {
		if s.DescriptorHash == h2 && strings.Join(s.Sources, ",") != "gamma" {
			t.Errorf("FAIL the other hash's group names %v", s.Sources)
		}
	}
	_, err = gwOver(a, b).Series(bg, SeriesQuery{Source: AllSources, Derived: "svc.error_rate", Transform: TransformValue, WindowSeconds: 60})
	wantCode(t, "derived with *", err, cssa.CodeInvalidRecord, cssa.ErrInvalid)

	store(t, a, inst('a'), gaugeAt(12, 1, "q1"))
	store(t, b, inst('b'), gaugeAt(12, 2, "q2"))
	vq := SeriesQuery{Source: AllSources, DescriptorID: "svc.depth", Transform: TransformValue, WindowSeconds: 60, GroupBy: []string{}}
	_, err = gwOver(a, b).Series(bg, vq)
	wantCode(t, "value over two series of one group", err, cssa.CodeInvalidRecord, cssa.ErrInvalid)
	vq.GroupBy = []string{"queue"}
	if res, err := gwOver(a, b).Series(bg, vq); err != nil || len(res.Series) != 2 {
		t.Errorf("FAIL value with groupBy separating the sources: %+v, %v", res, err)
	}

	// alpha respawns: its second instance's gauge has the dimensions its
	// first instance's had, and only the current instance counts.
	store(t, a, inst('d'), gaugeAt(13, 3, "q1"))
	vq.GroupBy = nil
	res, err = gwOver(a).Series(bg, vq)
	if err != nil || len(res.Series) != 1 {
		t.Fatalf("FAIL a respawned source's value read: %+v, %v; want its current instance's one series", res, err)
	}
	if p := res.Series[0].Points; len(p) == 0 || p[len(p)-1].Value == nil || *p[len(p)-1].Value != 3 {
		t.Errorf("FAIL the current instance's value: %+v", res.Series[0].Points)
	}
}
