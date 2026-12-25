package cssa_test

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
)

var (
	instA = strings.Repeat("a", 32)
	instB = strings.Repeat("b", 32)
)

// basics is registerBasics's catalog.
func basics() cssa.Catalog {
	return cssa.Catalog{
		Descriptors: []cssa.Descriptor{
			{ID: "svc.requests", Name: "svc.requests", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true,
				Dimensions: []cssa.Dimension{{Name: "tool"}, {Name: "token"}}},
			{ID: "svc.latency", Name: "svc.latency", Instrument: "histogram", Unit: "s", ValueType: "double"},
			{ID: "svc.depth", Name: "svc.depth", Instrument: "gauge", Unit: "1", ValueType: "int"},
		},
		EventSchemas: []cssa.Schema{{ID: "tool.completed", Document: jsontext.Value(eventDoc)}, {ID: "test.pattern", Document: jsontext.Value(patternDoc)}},
		StateSchemas: []cssa.Schema{{ID: "peer.connection", Document: jsontext.Value(stateDoc)}},
	}
}

func openIngress(t *testing.T, e *cssa.Engine, managed string) *cssa.Ingress {
	t.Helper()
	in, err := e.OpenIngress(core.Mint(), managed)
	if err != nil {
		t.Fatalf("open %s: %v", managed, err)
	}
	return in
}

func stamp(seq uint64) cssa.Stamp {
	return cssa.Stamp{Channel: core.ChannelDefault, InstanceID: instA, Seq: seq, Observed: t0}
}

// checkStore is Check then Store, on the record's channel.
func checkStore(in *cssa.Ingress, r cssa.Record, seq uint64) error {
	c, err := in.Check(r)
	if err != nil {
		return err
	}
	s := stamp(seq)
	if r.Kind == cssa.KindLog {
		s.Channel = core.ChannelLogs
	}
	return in.Store(c, s)
}

// codeOf is err's A.5 code, 0 for nil, -1 for an error with none.
func codeOf(err error) cssa.Code {
	if err == nil {
		return 0
	}
	var ce *cssa.Error
	if errors.As(err, &ce) {
		return ce.Code
	}
	return -1
}

// bodies are a ring's records with seq zeroed: Emit numbers them itself and
// the ingress stores the producer's.
func bodies(t *testing.T, st *core.Stores, ch string) []string {
	t.Helper()
	p, err := st.Rings[ch].Read(0, false, 100000, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, rec := range p.Records {
		r, err := cssa.DecodeRecord(rec.Body)
		if err != nil {
			t.Fatal(err)
		}
		r.Seq = 0
		b, err := r.Encode()
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(b))
	}
	return out
}

// unionOverlap is a catalog document whose two variants of one facet
// overlap (row S23's disjoint rule).
const unionOverlap = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/test.union",` +
	`"type":"object","additionalProperties":false,"required":["kind"],"properties":{` +
	`"kind":{"type":"string","enum":["a","b"]},"x":{"type":"integer","minimum":0,"maximum":100},"y":{"type":"string","maxLength":16}},` +
	`"allOf":[{"title":"kind","oneOf":[` +
	`{"title":"a","required":["kind","x"],"properties":{"kind":{"const":"a"},"x":true,"y":false}},` +
	`{"title":"b","required":["kind","y"],"properties":{"kind":{"enum":["a","b"]},"x":false,"y":true}}]}]}`

// TestIngressMatchesEmit (0046 row S31, record passes 30 and 31): every
// catalog and record gets the same verdict, code and stored body through
// Emit on one engine and through an ingress on another, except pattern,
// which only Emit checks (row S22).
func TestIngressMatchesEmit(t *testing.T) {
	a := newEngine(t, nil)
	b := newEngine(t, nil)
	cssa.SetIngressRingBytes(b, 16<<20)
	in := openIngress(t, b, "srv")
	bad := map[string]cssa.Catalog{
		"S23 overlapping variants": {EventSchemas: []cssa.Schema{{ID: "test.union", Document: jsontext.Value(unionOverlap)}}},
		"S12 a fleet template":     {Descriptors: []cssa.Descriptor{{ID: "rpc.server.duration", Name: "rpc.server.duration", Instrument: "gauge", Unit: "s", ValueType: "double"}}},
		"A.3 a descriptor id":      {Descriptors: []cssa.Descriptor{{ID: "Bad Id", Name: "x", Instrument: "gauge", Unit: "1", ValueType: "int"}}},
	}
	for name, c := range bad {
		ea, eb := a.Register(ctx, c), in.PutCatalog(ctx, instA, c)
		if ea == nil || codeOf(ea) != codeOf(eb) {
			t.Errorf("FAIL catalog %s: Register %v, PutCatalog %v", name, ea, eb)
		}
	}
	if err := a.Register(ctx, basics()); err != nil {
		t.Fatal(err)
	}
	if err := in.PutCatalog(ctx, instA, basics()); err != nil {
		t.Fatal(err)
	}
	type rc struct {
		name string
		r    cssa.Record
	}
	at := func(s int) time.Time { return t0.Add(time.Duration(s) * time.Second) }
	evAttrs := evRec("tool.completed", `{"tool":"t","outcome":"ok","durationSeconds":1}`)
	evAttrs.Attributes = cssa.Attributes{cssa.String("k", "v")}
	longVersion := logRec(9, "v")
	longVersion.Scope.Version = strings.Repeat("v", 65)
	zeroTrace := logRec(9, "t")
	zeroTrace.TraceID, zeroTrace.SpanID = strings.Repeat("0", 32), "0123456789abcdef"
	twoBodies := logRec(9, "x")
	twoBodies.Metric = &cssa.MetricBody{DescriptorID: "svc.depth", Gauge: &cssa.GaugePoint{Value: ptr(cssa.IntNum(1))}}
	unknown := sumRec(1, t0, at(1))
	unknown.Metric.DescriptorID = "svc.unknown"
	big := stRec("big", 1, at(3), `{"peer":"`+strings.Repeat("p", 120)+`","status":"connected","lastError":"`+strings.Repeat("e", 1000)+
		`","detail":["`+strings.Repeat("d", 1000)+`","`+strings.Repeat("d", 1000)+`","`+strings.Repeat("d", 1000)+`","`+strings.Repeat("d", 1000)+`"]}`)
	expired := stRec("old", 1, at(5), `{"peer":"p","status":"connected"}`)
	expired.State.ExpiresAt = t0.Add(-time.Hour)
	cases := []rc{
		{"a log record", logRec(9, "hello")},
		{"an ERROR log record", logRec(17, "boom")},
		{"a sum", sumRec(3, t0, at(1), cssa.String("tool", "x"))},
		{"a gauge", cssa.Record{Time: at(1), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
			Metric: &cssa.MetricBody{DescriptorID: "svc.depth", Gauge: &cssa.GaugePoint{Value: ptr(cssa.IntNum(4))}}}},
		{"an event", evRec("tool.completed", `{"tool":"t","outcome":"ok","durationSeconds":1}`)},
		{"a state", stRec("peer-1", 1, at(1), `{"peer":"p","status":"connected"}`)},
		{"A.1 an all-zero traceId", zeroTrace},
		{"A.2 two bodies", twoBodies},
		{"A.2 an unknown descriptor", unknown},
		{"S18 an event with attributes", evAttrs},
		{"S20 a 65-byte scope.version", longVersion},
		{"S20 an event name Tool.Completed", evRec("Tool.Completed", `{}`)},
		{"S21 a payload over 4 KiB", big},
		{"S21 a revision not greater", stRec("peer-1", 1, at(4), `{"peer":"p","status":"degraded"}`)},
		{"S21 an expiresAt already past", expired},
		{"an event outside its schema", evRec("tool.completed", `{"tool":"t","outcome":"bad","durationSeconds":1}`)},
	}
	for i, p := range plantedSecrets {
		for j, r := range secretRecords(t, 10+i, p.text) {
			cases = append(cases, rc{fmt.Sprintf("L2 %s record %d", p.rule, j), r})
		}
	}
	for i, c := range cases {
		ea, eb := a.Emit(ctx, c.r), checkStore(in, c.r, uint64(i))
		if codeOf(ea) != codeOf(eb) || (ea == nil) != (eb == nil) {
			t.Errorf("FAIL %s: Emit %v (code %d), ingress %v (code %d)", c.name, ea, codeOf(ea), eb, codeOf(eb))
		}
		refused := strings.HasPrefix(c.name, "A.") || strings.HasPrefix(c.name, "S18") || strings.HasPrefix(c.name, "S20") ||
			c.name == "S21 a payload over 4 KiB" || c.name == "S21 a revision not greater" || c.name == "an event outside its schema"
		if refused != (eb != nil) {
			t.Errorf("FAIL %s: ingress %v, want refused %v", c.name, eb, refused)
		}
	}
	// S22: a patterned member that does not match is refused at Emit and
	// accepted at ingress, which validates without pattern.
	pat := evRec("test.pattern", `{"key":"NOT-MATCHING"}`)
	if err := a.Emit(ctx, pat); err == nil {
		t.Errorf("FAIL S22: Emit accepted a payload outside its pattern")
	}
	if err := checkStore(in, pat, 1000); err != nil {
		t.Errorf("FAIL S22: ingress refused a payload outside its pattern: %v", err)
	}
	sa, sb := a.Stores(core.Mint()), in.Stores(core.Mint())
	for _, ch := range []string{core.ChannelDefault, core.ChannelLogs} {
		ba, bb := bodies(t, sa, ch), bodies(t, sb, ch)
		if ch == core.ChannelDefault && len(bb) > 0 {
			bb = bb[:len(bb)-1] // S22's record, which Emit refused
		}
		if strings.Join(ba, "\n") != strings.Join(bb, "\n") {
			t.Errorf("FAIL channel %s: the stored bodies differ:\nemit    %v\ningress %v", ch, ba, bb)
		}
	}
	// R14: a record over its source's ring partition is 3008 from Store,
	// as from Emit.
	small := newEngine(t, func(o *cssa.Options) { o.Sizes.LocalRingBytes = 8 << 10 })
	if err := small.Register(ctx, basics()); err != nil {
		t.Fatal(err)
	}
	sb2 := newEngine(t, nil)
	cssa.SetIngressRingBytes(sb2, 8<<10)
	in2 := openIngress(t, sb2, "srv")
	if err := in2.PutCatalog(ctx, instA, basics()); err != nil {
		t.Fatal(err)
	}
	huge := logRec(9, strings.Repeat("h", 6000))
	if ea, eb := small.Emit(ctx, huge), checkStore(in2, huge, 0); codeOf(ea) != cssa.CodeTooLarge || codeOf(eb) != cssa.CodeTooLarge {
		t.Errorf("FAIL R14: Emit %v, Store %v; want 3008 from both", ea, eb)
	}
}

// TestIngressGate (0046 rows S31 and S33, record passes 30 and 31).
func TestIngressGate(t *testing.T) {
	e := newEngine(t, nil)
	for name, managed := range map[string]string{"empty": "", "*": "*", "129 bytes": strings.Repeat("m", 129)} {
		if _, err := e.OpenIngress(core.Mint(), managed); !errors.Is(err, cssa.ErrInvalid) {
			t.Errorf("FAIL OpenIngress(%s) = %v, want ErrInvalid", name, err)
		}
	}
	if _, err := e.OpenIngress(core.Key{}, "srv"); !errors.Is(err, cssa.ErrInvalid) {
		t.Errorf("FAIL OpenIngress with a forged Key = %v, want ErrInvalid", err)
	}
	openIngress(t, e, strings.Repeat("m", 128))
	in := openIngress(t, e, "srv")
	if _, err := e.OpenIngress(core.Mint(), "srv"); !errors.Is(err, cssa.ErrConflict) {
		t.Errorf("FAIL a second open = %v, want ErrConflict", err)
	}
	if err := in.PutCatalog(ctx, instA, basics()); err != nil {
		t.Fatal(err)
	}
	var zero cssa.Ingress
	if _, err := zero.Check(logRec(9, "x")); !errors.Is(err, cssa.ErrInvalid) {
		t.Errorf("FAIL a zero Ingress's Check = %v", err)
	}
	if err := zero.PutCatalog(ctx, instA, basics()); !errors.Is(err, cssa.ErrInvalid) {
		t.Errorf("FAIL a zero Ingress's PutCatalog = %v", err)
	}
	if err := in.Store(cssa.Checked{}, stamp(0)); !errors.Is(err, cssa.ErrInvalid) {
		t.Errorf("FAIL a zero Checked stored: %v", err)
	}

	// S33: a Checked of another ingress, and one stored twice.
	other := openIngress(t, e, "other")
	if err := other.PutCatalog(ctx, instB, basics()); err != nil {
		t.Fatal(err)
	}
	c, err := in.Check(sumRec(2, t0, t0.Add(time.Second), cssa.String("tool", "x")))
	if err != nil {
		t.Fatal(err)
	}
	ost := other.Stores(core.Mint())
	next, series := ost.Rings[core.ChannelDefault].Next(), len(ost.Series())
	if err := other.Store(c, stamp(0)); !errors.Is(err, cssa.ErrInvalid) {
		t.Errorf("FAIL a foreign Checked stored: %v", err)
	}
	if ost.Rings[core.ChannelDefault].Next() != next || len(ost.Series()) != series {
		t.Errorf("FAIL a foreign Checked left a record or a series")
	}
	if err := in.Store(c, stamp(0)); err != nil {
		t.Fatal(err)
	}
	cp := c
	for name, x := range map[string]cssa.Checked{"again": c, "a copy": cp} {
		if err := in.Store(x, stamp(1)); !errors.Is(err, cssa.ErrInvalid) {
			t.Errorf("FAIL a Checked stored %s: %v", name, err)
		}
	}
	if n := in.Stores(core.Mint()).Rings[core.ChannelDefault].Next(); n != 1 {
		t.Errorf("FAIL %d records stored, want 1", n)
	}
	// A Store that fails after the mark (a channel that is neither) still
	// spends it: the next Store of that Checked is refused too.
	bad, err := in.Check(sumRec(3, t0, t0.Add(2*time.Second), cssa.String("tool", "x")))
	if err != nil {
		t.Fatal(err)
	}
	if err := in.Store(bad, cssa.Stamp{Channel: "bogus", InstanceID: instA, Seq: 2, Observed: t0}); !errors.Is(err, cssa.ErrInvalid) {
		t.Errorf("FAIL a Store on channel bogus = %v, want ErrInvalid", err)
	}
	if err := in.Store(bad, stamp(2)); !errors.Is(err, cssa.ErrInvalid) {
		t.Errorf("FAIL a Checked whose first Store failed stored on its second: %v", err)
	}
	if n := in.Stores(core.Mint()).Rings[core.ChannelDefault].Next(); n != 1 {
		t.Errorf("FAIL %d records stored after the failed Store, want 1", n)
	}

	// Close: the handle refuses; a second Close too.
	if err := in.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := in.Check(logRec(9, "x")); !errors.Is(err, cssa.ErrInvalid) {
		t.Errorf("FAIL Check after Close = %v", err)
	}
	if err := in.Close(); !errors.Is(err, cssa.ErrInvalid) {
		t.Errorf("FAIL a second Close = %v", err)
	}

	// Shutdown: open through step 1 (a blocking flusher), closed from step 2.
	called, release := make(chan struct{}), make(chan struct{})
	e.OnShutdown("block", func(context.Context) error {
		close(called)
		<-release
		return nil
	})
	done := make(chan error, 1)
	go func() { done <- e.Close() }()
	<-called
	if _, err := e.OpenIngress(core.Mint(), "late"); !errors.Is(err, cssa.ErrClosed) {
		t.Errorf("FAIL OpenIngress after Shutdown began = %v, want ErrClosed", err)
	}
	if err := checkStore(other, logRec(9, "flushed"), 0); err != nil {
		t.Errorf("FAIL Check and Store during Shutdown's step 1 = %v, want success", err)
	}
	close(release)
	<-done
	if _, err := other.Check(logRec(9, "x")); !errors.Is(err, cssa.ErrClosed) {
		t.Errorf("FAIL Check after Shutdown = %v, want ErrClosed", err)
	}
	if err := other.PutCatalog(ctx, instB, basics()); !errors.Is(err, cssa.ErrClosed) {
		t.Errorf("FAIL PutCatalog after Shutdown = %v, want ErrClosed", err)
	}
}

// TestIngressConcurrent (0046 row S31, record pass 31): Check and Store from
// 8 goroutines on one Ingress, each record stored once. Run under -race
// -count=50.
func TestIngressConcurrent(t *testing.T) {
	e := newEngine(t, nil)
	in := openIngress(t, e, "srv")
	if err := in.PutCatalog(ctx, instA, basics()); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 25 {
				seq := uint64(g*25 + i)
				c, err := in.Check(logRec(9, fmt.Sprintf("r%d", seq)))
				if err == nil {
					err = in.Store(c, cssa.Stamp{Channel: core.ChannelLogs, InstanceID: instA, Seq: seq, Observed: t0})
				}
				if err != nil {
					t.Errorf("FAIL record %d: %v", seq, err)
				}
			}
		})
	}
	wg.Wait()
	p, err := in.Stores(core.Mint()).Rings[core.ChannelLogs].Read(0, false, 1000, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[uint64]bool{}
	for _, r := range p.Records {
		if seen[r.Seq] {
			t.Errorf("FAIL seq %d stored twice", r.Seq)
		}
		seen[r.Seq] = true
	}
	if len(seen) != 200 {
		t.Errorf("FAIL %d records stored, want 200", len(seen))
	}
}

// TestIngressStoresGate (0046 row S32, record pass 31).
func TestIngressStoresGate(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, func(o *cssa.Options) { o.Clock = fc; o.Manifests = acceptAll{} })
	engineDepth := cssa.Descriptor{ID: "svc.depth", Name: "svc.depth", Instrument: "gauge", Unit: "By", ValueType: "int"}
	if err := e.Register(ctx, cssa.Catalog{Descriptors: []cssa.Descriptor{engineDepth}}); err != nil {
		t.Fatal(err)
	}
	in := openIngress(t, e, "srv")
	if err := in.PutCatalog(ctx, instA, basics()); err != nil {
		t.Fatal(err)
	}
	st := in.Stores(core.Mint())
	if st == nil || st.Source != "srv" || st.ServiceName != "srv" {
		t.Fatalf("FAIL a valid Key got stores %+v", st)
	}
	d, h, ok := st.Descriptor("svc.depth")
	_, eh, _ := e.Stores(core.Mint()).Descriptor("svc.depth")
	if dd, isD := d.(cssa.Descriptor); !ok || !isD || dd.Unit != "1" || h == "" || h == eh {
		t.Errorf("FAIL the source's descriptor %+v, hash %s (the engine's %s)", d, h, eh)
	}
	if in.Stores(core.Key{}) != nil {
		t.Errorf("FAIL a forged Key got the stores")
	}
	storesManifests(t, e, in, st)
	var zero cssa.Ingress
	if zero.Stores(core.Mint()) != nil {
		t.Errorf("FAIL a zero Ingress has stores")
	}
	if err := in.Close(); err != nil {
		t.Fatal(err)
	}
	fc.Advance(cssa.KeepStores + time.Minute)
	if in.Stores(core.Mint()) != nil {
		t.Errorf("FAIL a released source still has stores")
	}
}

// storesManifests is row S34's leg of TestIngressStoresGate (record pass
// 32): a source's Manifests is the manifests it put, not the engine's, as a
// copy a caller's change does not reach, and after a respawn's PutCatalog the
// replaced catalog's.
func storesManifests(t *testing.T, e *cssa.Engine, in *cssa.Ingress, st *core.Stores) {
	t.Helper()
	if m := st.Manifests(); len(m) != 0 {
		t.Errorf("FAIL a source that put no manifest has %d", len(m))
	}
	engineM := jsontext.Value(`{"dashboardId":"engine","title":"engine","panels":[]}`)
	if err := e.Register(ctx, cssa.Catalog{Manifests: []jsontext.Value{engineM}}); err != nil {
		t.Fatal(err)
	}
	m1 := jsontext.Value(`{"dashboardId":"src","title":"one","panels":[]}`)
	if err := in.PutCatalog(ctx, instA, cssa.Catalog{Manifests: []jsontext.Value{m1}}); err != nil {
		t.Fatal(err)
	}
	got := st.Manifests()
	if len(got) != 1 || string(got[0]) != string(m1) {
		t.Fatalf("FAIL the source's manifests %q, want the one it put", got)
	}
	got[0][2] = 'X'
	if again := st.Manifests(); string(again[0]) != string(m1) {
		t.Errorf("FAIL a caller's change reached the catalog: %q", again[0])
	}
	if em := e.Stores(core.Mint()).Manifests(); len(em) != 1 || string(em[0]) != string(engineM) {
		t.Errorf("FAIL the engine's Stores.Manifests %q, want the engine's one", em)
	}
	m2 := jsontext.Value(`{"dashboardId":"src","title":"two","panels":[]}`)
	if err := in.PutCatalog(ctx, instB, cssa.Catalog{Manifests: []jsontext.Value{m2}}); err != nil {
		t.Fatal(err)
	}
	if got := in.Stores(core.Mint()).Manifests(); len(got) != 2 || string(got[1]) != string(m2) {
		t.Errorf("FAIL after a respawn's PutCatalog the source's manifests are %q", got)
	}
}

// TestIngressCloseKeepsStores (0046 row D26, record pass 31): after Close
// the stores read; a reopen within the hour reattaches them with the same
// ring generation, so an earlier cursor reads on; after the hour they are
// released, and a reopen's rings take a new generation.
func TestIngressCloseKeepsStores(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, func(o *cssa.Options) { o.Clock = fc })
	in := openIngress(t, e, "srv")
	if err := in.PutCatalog(ctx, instA, basics()); err != nil {
		t.Fatal(err)
	}
	for i := range 4 {
		if err := checkStore(in, sumRec(int64(i), t0, t0.Add(time.Duration(i)*time.Second), cssa.String("tool", "x")), uint64(i)); err != nil {
			t.Fatal(err)
		}
	}
	st := in.Stores(core.Mint())
	gen := st.Generation
	cursor := uint64(2)
	if err := in.Close(); err != nil {
		t.Fatal(err)
	}
	if st := in.Stores(core.Mint()); st == nil || len(st.Series()) != 1 {
		t.Fatalf("FAIL a closed ingress's stores do not read: %+v", st)
	}
	fc.Advance(59 * time.Minute)
	again := openIngress(t, e, "srv")
	st2 := again.Stores(core.Mint())
	if st2.Generation != gen {
		t.Errorf("FAIL a reopen within the hour has generation %s, want %s", st2.Generation, gen)
	}
	if p, err := st2.Rings[core.ChannelDefault].Read(cursor, true, 10, nil); err != nil || len(p.Records) != 2 {
		t.Errorf("FAIL an earlier cursor after the reopen: %+v, %v", p, err)
	}
	if err := again.Close(); err != nil {
		t.Fatal(err)
	}
	fc.Advance(61 * time.Minute)
	if again.Stores(core.Mint()) != nil {
		t.Errorf("FAIL the stores outlived the hour")
	}
	r := query.NewGatewayReader(core.Mint(), func() []*core.Stores { return []*core.Stores{again.Stores(core.Mint())} })
	if _, err := r.Records(ctx, query.RecordsQuery{Source: "srv", Channel: core.ChannelDefault, Limit: 10}); codeOf(err) != cssa.CodeUnavailable {
		t.Errorf("FAIL a released source's read = %v, want 3010 as a missing ring", err)
	}
	third := openIngress(t, e, "srv")
	if g := third.Stores(core.Mint()).Generation; g == gen {
		t.Errorf("FAIL a reopen after the hour kept generation %s", g)
	}
}

func gaugeRec(v int64) cssa.Record {
	return cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.depth", Gauge: &cssa.GaugePoint{Value: ptr(cssa.IntNum(v))}}}
}

// TestIngressReleaseReturnsWindows (0046 row D26, review fixes of part (b)
// pass 2): a source released after KeepStores gives its window bytes back to
// the gateway's total and leaves the engine. A gateway total that holds one
// gauge window, between 16 and 32 KiB, shows the bytes come back. An open of
// another name sweeps the expired source; an open of the same name after the
// hour, with no read before it, makes new stores.
func TestIngressReleaseReturnsWindows(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, func(o *cssa.Options) { o.Clock = fc })
	cssa.SetGatewayWindowBudget(e, 40<<10)
	a := openIngress(t, e, "a")
	if err := a.PutCatalog(ctx, instA, basics()); err != nil {
		t.Fatal(err)
	}
	if err := checkStore(a, gaugeRec(1), 0); err != nil {
		t.Fatal(err)
	}
	if n := cssa.GatewayWindowExhausted(e); n != 0 {
		t.Fatalf("one gauge window does not fit the total: %d refused", n)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	fc.Advance(cssa.KeepStores + time.Minute)
	b := openIngress(t, e, "b")
	if n := cssa.IngressCount(e); n != 1 {
		t.Errorf("FAIL %d sources held after the hour, want the new one only", n)
	}
	if err := b.PutCatalog(ctx, instB, basics()); err != nil {
		t.Fatal(err)
	}
	if err := checkStore(b, gaugeRec(2), 0); err != nil {
		t.Fatal(err)
	}
	if n := cssa.GatewayWindowExhausted(e); n != 0 {
		t.Errorf("FAIL the released source's window bytes did not come back: %d charges refused", n)
	}
	gen := b.Stores(core.Mint()).Generation
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	fc.Advance(cssa.KeepStores + time.Minute)
	again := openIngress(t, e, "b")
	if g := again.Stores(core.Mint()).Generation; g == gen {
		t.Errorf("FAIL an open after the hour reattached generation %s", g)
	}
	if n := cssa.IngressCount(e); n != 1 {
		t.Errorf("FAIL %d sources held, want 1", n)
	}

	// A gateway read through Stores after the hour, with no OpenIngress
	// before it, releases the source itself (Stores' release branch; pass
	// 2's delta review, gap a): nil stores, the source out of the engine's
	// map, its window bytes back in the total.
	c := openIngress(t, e, "c")
	if err := c.PutCatalog(ctx, instA, basics()); err != nil {
		t.Fatal(err)
	}
	if err := checkStore(c, gaugeRec(3), 0); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	fc.Advance(cssa.KeepStores + time.Minute)
	if c.Stores(core.Mint()) != nil {
		t.Errorf("FAIL a read after the hour got the released source's stores")
	}
	if n := cssa.IngressCount(e); n != 1 {
		t.Errorf("FAIL %d sources held after the read released one, want 1", n)
	}
	refused := cssa.GatewayWindowExhausted(e)
	if err := again.PutCatalog(ctx, instA, basics()); err != nil {
		t.Fatal(err)
	}
	if err := checkStore(again, gaugeRec(4), 0); err != nil {
		t.Fatal(err)
	}
	if n := cssa.GatewayWindowExhausted(e); n != refused {
		t.Errorf("FAIL the source the read released kept its window bytes: %d charges refused, was %d", n, refused)
	}
}

// TestSweepAtMostEvery10s (0046 row D12, record pass 37): D12's sweep runs at
// most once per 10 s of the engine's clock a source. The first Store sweeps;
// another Store and a Stores take at the same instant, and a Store 9.999 s
// on, do not; a Store exactly 10 s after the sweep does; a reattaching
// OpenIngress 5 s after that does not, and a Stores take 10 s after it does.
func TestSweepAtMostEvery10s(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, func(o *cssa.Options) { o.Clock = fc })
	in := openIngress(t, e, "s")
	if err := in.PutCatalog(ctx, instA, basics()); err != nil {
		t.Fatal(err)
	}
	store := func(seq uint64) {
		t.Helper()
		if err := checkStore(in, gaugeRec(int64(seq)), seq); err != nil {
			t.Fatal(err)
		}
	}
	want := func(step string, of *cssa.Ingress, n int) {
		t.Helper()
		if got := cssa.IngressSweeps(of); got != n {
			t.Errorf("FAIL %s: %d sweeps, want %d", step, got, n)
		}
	}
	want("at the open", in, 0)
	store(1)
	want("the first Store", in, 1)
	store(2)
	in.Stores(core.Mint())
	want("a second Store and a Stores take at the same instant", in, 1)
	fc.Advance(10*time.Second - time.Millisecond)
	store(3)
	want("a Store 9.999 s after the sweep", in, 1)
	fc.Advance(time.Millisecond)
	store(4)
	want("a Store exactly 10 s after the sweep", in, 2)
	if err := in.Close(); err != nil {
		t.Fatal(err)
	}
	fc.Advance(5 * time.Second)
	again := openIngress(t, e, "s")
	want("a reattaching OpenIngress 5 s after the sweep", again, 2)
	fc.Advance(5 * time.Second)
	again.Stores(core.Mint())
	want("a Stores take 10 s after the sweep", again, 3)
}

// TestIngressDescriptorReplacedOnRespawn (0046 row D26, record pass 31): a
// changed descriptor hash from the instance that registered it is 3004; from
// a new instance it replaces the descriptor, later checks use it, and a "*"
// read gives the new instance's series under the new hash. Until the new
// instance stores, the earlier instance's series keep their hash.
func TestIngressDescriptorReplacedOnRespawn(t *testing.T) {
	e := newEngine(t, nil)
	in := openIngress(t, e, "srv")
	v1 := cssa.Descriptor{ID: "svc.depth", Name: "svc.depth", Instrument: "gauge", Unit: "1", ValueType: "int"}
	v2 := v1
	v2.ValueType = "double"
	if err := in.PutCatalog(ctx, instA, cssa.Catalog{Descriptors: []cssa.Descriptor{v1}}); err != nil {
		t.Fatal(err)
	}
	_, h1, _ := in.Stores(core.Mint()).Descriptor("svc.depth")
	intGauge := cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.depth", Gauge: &cssa.GaugePoint{Value: ptr(cssa.IntNum(1))}}}
	if err := checkStore(in, intGauge, 0); err != nil {
		t.Fatal(err)
	}
	if err := in.PutCatalog(ctx, instA, cssa.Catalog{Descriptors: []cssa.Descriptor{v2}}); codeOf(err) != cssa.CodeConflict {
		t.Errorf("FAIL a changed hash from the same instance = %v, want 3004", err)
	}
	if err := in.PutCatalog(ctx, instB, cssa.Catalog{Descriptors: []cssa.Descriptor{v2}}); err != nil {
		t.Errorf("FAIL a changed hash from a new instance = %v, want it to replace", err)
	}
	_, h2, _ := in.Stores(core.Mint()).Descriptor("svc.depth")
	if h2 == h1 {
		t.Errorf("FAIL the descriptor was not replaced")
	}
	// Before instance 2 stores, the current instance is still 1, whose
	// series keep the hash they were stored under.
	gw := query.NewGatewayReader(core.Mint(), func() []*core.Stores { return []*core.Stores{in.Stores(core.Mint())} })
	sq := query.SeriesQuery{Source: query.AllSources, DescriptorID: "svc.depth", Transform: query.TransformValue, WindowSeconds: 60}
	if res, err := gw.Series(ctx, sq); err != nil || len(res.Series) != 1 || res.Series[0].DescriptorHash != h1 {
		t.Errorf("FAIL instance 1's series after the replacement: %+v, %v; want one series under %s", res, err, h1)
	}
	dbl := cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.depth", Gauge: &cssa.GaugePoint{Value: ptr(cssa.DoubleNum(1.5))}}}
	c, err := in.Check(dbl)
	if err != nil {
		t.Fatalf("FAIL a record valid only under the new hash: %v", err)
	}
	if err := in.Store(c, cssa.Stamp{Channel: core.ChannelDefault, InstanceID: instB, Seq: 0, Observed: t0}); err != nil {
		t.Fatal(err)
	}
	r := query.NewGatewayReader(core.Mint(), func() []*core.Stores { return []*core.Stores{in.Stores(core.Mint())} })
	res, err := r.Series(ctx, query.SeriesQuery{Source: query.AllSources, DescriptorID: "svc.depth", Transform: query.TransformValue, WindowSeconds: 60})
	if err != nil || len(res.Series) != 1 || res.Series[0].DescriptorHash != h2 {
		t.Errorf("FAIL the * read after the replacement: %+v, %v; want one series under %s", res, err, h2)
	}

	// Record pass 33 (rows D26 and S11): each * group is read against its
	// own hash's descriptor. Instance 1 stores a gauge at two times; instance
	// 2 replaces it with a sum of the same ID and stores nothing.
	lv := openIngress(t, e, "lvl")
	gauge := cssa.Descriptor{ID: "svc.level", Name: "svc.level", Instrument: "gauge", Unit: "1", ValueType: "int"}
	sum := gauge
	sum.Instrument, sum.Monotonic = "sum", true
	if err := lv.PutCatalog(ctx, instA, cssa.Catalog{Descriptors: []cssa.Descriptor{gauge}}); err != nil {
		t.Fatal(err)
	}
	_, lh1, _ := lv.Stores(core.Mint()).Descriptor("svc.level")
	for i, v := range []int64{1, 2} {
		r := cssa.Record{Time: t0.Add(time.Duration(i*10-20) * time.Second), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
			Metric: &cssa.MetricBody{DescriptorID: "svc.level", Gauge: &cssa.GaugePoint{Value: ptr(cssa.IntNum(v))}}}
		if err := checkStore(lv, r, uint64(i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := lv.PutCatalog(ctx, instB, cssa.Catalog{Descriptors: []cssa.Descriptor{sum}}); err != nil {
		t.Fatalf("FAIL instance 2's sum replacing the gauge: %v", err)
	}
	_, lh2, _ := lv.Stores(core.Mint()).Descriptor("svc.level")
	lr := query.NewGatewayReader(core.Mint(), func() []*core.Stores { return []*core.Stores{lv.Stores(core.Mint())} })
	lq := query.SeriesQuery{Source: query.AllSources, DescriptorID: "svc.level", Transform: query.TransformValue, WindowSeconds: 60}
	res, err = lr.Series(ctx, lq)
	if err != nil || len(res.Series) != 1 || res.Series[0].DescriptorHash != lh1 {
		t.Fatalf("FAIL instance 1's gauge after the sum replaced it: %+v, %v; want one series under %s", res, err, lh1)
	}
	if p := res.Series[0].Points; len(p) != 2 || p[0].Value == nil || p[1].Value == nil || *p[0].Value != 1 || *p[1].Value != 2 {
		t.Errorf("FAIL instance 1's gauge read under its own descriptor: points %+v, want the gauge's two points 1 and 2 (a sum's read gives the latest only)", p)
	}

	// Kept and dropped: instance 3 replaces the sum, which no series names,
	// so the sum's hash is dropped and the gauge's, whose series are held, is
	// kept.
	instC := strings.Repeat("c", 32)
	sum3 := sum
	sum3.Unit = "s"
	if err := lv.PutCatalog(ctx, instC, cssa.Catalog{Descriptors: []cssa.Descriptor{sum3}}); err != nil {
		t.Fatalf("FAIL instance 3's replacement: %v", err)
	}
	st := lv.Stores(core.Mint())
	_, lh3, _ := st.Descriptor("svc.level")
	if lh3 == lh2 || lh3 == lh1 {
		t.Fatalf("the third definition shares a hash")
	}
	for _, c := range []struct {
		name, hash string
		want       bool
	}{{"the gauge's hash, its series held", lh1, true}, {"the sum's hash, no series", lh2, false}, {"the current hash", lh3, true}} {
		d, ok := st.DescriptorAt("svc.level", c.hash)
		if ok != c.want {
			t.Errorf("FAIL DescriptorAt for %s = %v, want %v", c.name, ok, c.want)
		}
		if ok {
			if dd, isDesc := d.(cssa.Descriptor); !isDesc || dd.ID != "svc.level" {
				t.Errorf("FAIL DescriptorAt for %s gave %#v", c.name, d)
			}
		}
	}

	// Record pass 34 (row D26): a kept descriptor whose hash is current
	// again is dropped. Instance 4 puts the gauge back: its hash, kept for
	// the held series, is current, and the third definition's, which no
	// series names, is not kept either.
	instD := strings.Repeat("d", 32)
	if err := lv.PutCatalog(ctx, instD, cssa.Catalog{Descriptors: []cssa.Descriptor{gauge}}); err != nil {
		t.Fatalf("FAIL instance 4 putting the gauge back: %v", err)
	}
	if _, cur, _ := st.Descriptor("svc.level"); cur != lh1 {
		t.Fatalf("the gauge's hash is not current again")
	}
	if kept := cssa.KeptHashes(lv); len(kept) != 0 {
		t.Errorf("FAIL kept hashes after the gauge's hash is current again: %v, want none", kept)
	}
	if _, ok := st.DescriptorAt("svc.level", lh1); !ok {
		t.Errorf("FAIL DescriptorAt for the gauge's hash, current again = false")
	}
}

// TestIngressPruneWaitsForStore is row D28: a store under way when another
// instance's put replaces its descriptor records its series under the hash
// it read before the put scans the held hashes, so the replaced descriptor
// is kept and the series is read. The store waits at the seam between its
// descriptor read and its series' record; the put runs until it blocks.
func TestIngressPruneWaitsForStore(t *testing.T) {
	e := newEngine(t, nil)
	synctest.Test(t, func(t *testing.T) {
		in := openIngress(t, e, "race")
		gauge := cssa.Descriptor{ID: "svc.level", Name: "svc.level", Instrument: "gauge", Unit: "1", ValueType: "int"}
		sum := gauge
		sum.Instrument, sum.Monotonic = "sum", true
		if err := in.PutCatalog(ctx, instA, cssa.Catalog{Descriptors: []cssa.Descriptor{gauge}}); err != nil {
			t.Fatal(err)
		}
		st := in.Stores(core.Mint())
		_, h1, _ := st.Descriptor("svc.level")
		reached, release := make(chan struct{}), make(chan struct{})
		cssa.SetStoreHook(e, func() {
			close(reached)
			<-release
		})
		t.Cleanup(func() { cssa.SetStoreHook(e, nil) })
		stored := make(chan error, 1)
		go func() {
			r := cssa.Record{Time: t0.Add(-10 * time.Second), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
				Metric: &cssa.MetricBody{DescriptorID: "svc.level", Gauge: &cssa.GaugePoint{Value: ptr(cssa.IntNum(1))}}}
			stored <- checkStore(in, r, 0)
		}()
		<-reached // the store has read h1
		put := make(chan error, 1)
		go func() { put <- in.PutCatalog(ctx, instB, cssa.Catalog{Descriptors: []cssa.Descriptor{sum}}) }()
		synctest.Wait() // the put has finished, or waits on the store
		close(release)
		if err := <-stored; err != nil {
			t.Fatalf("store: %v", err)
		}
		if err := <-put; err != nil {
			t.Fatalf("instance 2's put: %v", err)
		}
		if _, ok := st.DescriptorAt("svc.level", h1); !ok {
			t.Errorf("FAIL DescriptorAt for the hash the store read = false: the put pruned it while the store was under way")
		}
		st = in.Stores(core.Mint()) // the current instance, now the store's
		gw := query.NewGatewayReader(core.Mint(), func() []*core.Stores { return []*core.Stores{st} })
		res, err := gw.Series(ctx, query.SeriesQuery{Source: query.AllSources, DescriptorID: "svc.level", Transform: query.TransformValue, WindowSeconds: 60})
		if err != nil || len(res.Series) != 1 || res.Series[0].DescriptorHash != h1 || res.InsufficientData {
			t.Errorf("FAIL the * read after the race: %+v, %v; want one series under the stored hash, no insufficientData", res, err)
		}
	})
}
