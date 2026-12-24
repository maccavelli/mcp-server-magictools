package query

import (
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

// TestGatewayNamedReadStoredHash is row S36 (record pass 36): a named
// source's read takes the current instance's series and reads them against
// the descriptor of the hash they were stored under, as "*" does (row S11):
// instance 1's gauge, after instance 2 replaced it with a sum of the same
// ID and stored nothing, reads as the gauge's points. A hash the source's
// catalog holds no descriptor of gives no series and insufficientData.
func TestGatewayNamedReadStoredHash(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc, nil)
	gauge := cssa.Descriptor{ID: "svc.level", Name: "svc.level", Instrument: "gauge", Unit: "1", ValueType: "int"}
	sum := gauge
	sum.Instrument, sum.Monotonic = "sum", true
	lv := source(t, e, "lvl", inst('a'), gauge)
	level := func(sec int, v int64) cssa.Record {
		n := cssa.IntNum(v)
		return cssa.Record{Time: at(sec), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
			Metric: &cssa.MetricBody{DescriptorID: "svc.level", Gauge: &cssa.GaugePoint{Value: &n}}}
	}
	store(t, lv, inst('a'), level(-20, 1), level(-10, 2))
	if err := lv.PutCatalog(bg, inst('b'), cssa.Catalog{Descriptors: []cssa.Descriptor{sum}}); err != nil {
		t.Fatalf("instance 2's sum replacing the gauge: %v", err)
	}
	q := SeriesQuery{Source: "lvl", DescriptorID: "svc.level", Transform: TransformValue, WindowSeconds: 60}
	res, err := gwOver(lv).Series(bg, q)
	if err != nil || len(res.Series) != 1 {
		t.Fatalf("FAIL the named read after the replacement: %+v %v, want instance 1's one series", res, err)
	}
	if p := res.Series[0].Points; len(p) != 2 || p[0].Value == nil || p[1].Value == nil || *p[0].Value != 1 || *p[1].Value != 2 {
		t.Errorf("FAIL instance 1's gauge read by name: points %+v, want the gauge's two points 1 and 2 (the sum's read gives the latest only)", p)
	}
	const lost = "0000000000000000000000000000000000000000000000000000000000000000"
	r := NewGatewayReader(core.Mint(), func() []*core.Stores {
		st := lv.Stores(core.Mint())
		series := st.Series
		st.Series = func() []core.SeriesInfo {
			out := series()
			for i := range out {
				out[i].DescriptorHash = lost
			}
			return out
		}
		return []*core.Stores{st}
	})
	res, err = r.Series(bg, q)
	if err != nil || len(res.Series) != 0 || !res.InsufficientData {
		t.Errorf("FAIL the named read of a hash with no descriptor: %+v %v, want no series and insufficientData", res, err)
	}
}

// TestSnapshotLocal is row S35's local reader (record pass 36): the engine's
// own snapshot answers state[] and latest[] with the stored records, each
// equal to the records read's record at its position: the second revision
// of an entity and the newest of three gauge samples.
func TestSnapshotLocal(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc, nil)
	register(t, e)
	state := func(rev uint64, sec int, status string) cssa.Record {
		return cssa.Record{Time: at(sec), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindState,
			State: &cssa.StateBody{Entity: "peer-1", SchemaID: "peer.connection", Revision: rev,
				Payload: []byte(`{"peer":"x","status":"` + status + `"}`), ExpiresAt: at(3600)}}
	}
	emit(t, e, state(1, 1, "connecting"), gaugeAt(1, 1, "q"), gaugeAt(2, 2, "q"), state(2, 3, "connected"), gaugeAt(3, 3, "q"))
	r := NewReader(e)
	s, err := r.Snapshot(bg, SnapshotQuery{})
	if err != nil || len(s.State) != 1 || len(s.Latest) != 1 {
		t.Fatalf("FAIL the local snapshot: %+v %v, want one state[] and one latest[] element", s, err)
	}
	page, err := r.Records(bg, RecordsQuery{Channel: ChannelDefault, Limit: MaxPageRecords})
	if err != nil {
		t.Fatal(err)
	}
	atPos := func(pos uint64) *StoredRecord {
		for i := range page.Records {
			if page.Records[i].Position == pos {
				return &page.Records[i]
			}
		}
		return nil
	}
	for name, el := range map[string]StoredRecord{"state[]": s.State[0], "latest[]": s.Latest[0]} {
		want := atPos(el.Position)
		got, _ := jsonv2.Marshal(el)
		exp, _ := jsonv2.Marshal(want)
		if want == nil || string(got) != string(exp) {
			t.Errorf("FAIL %s element %s, want the records read's record at its position %s", name, got, exp)
		}
	}
	if s.State[0].State == nil || s.State[0].State.Revision != 2 {
		t.Errorf("FAIL state[]: %+v, want the second revision", s.State[0].State)
	}
	if m := s.Latest[0].Metric; m == nil || m.Gauge == nil || m.Gauge.Value == nil || m.Gauge.Value.Float() != 3 {
		t.Errorf("FAIL latest[]: %+v, want the newest sample, 3", s.Latest[0].Metric)
	}
}
