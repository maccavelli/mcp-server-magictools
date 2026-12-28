package cssatest_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/collect"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/cssatest"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/export"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/logs"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

var t0 = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

// guard bounds a wait so a hang fails instead of stalling; it never decides
// an outcome.
const guard = 30 * time.Second

func u64(n uint64) *uint64 { return &n }

// stored is one synthetic stored record.
func stored(source, channel, instance string, pos, seq uint64, m *cssa.MetricBody) query.StoredRecord {
	r := cssa.Record{Seq: seq, Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric, Metric: m}
	if m == nil {
		r.Kind, r.Log = cssa.KindLog, &cssa.LogBody{SeverityNumber: 9, SeverityText: "INFO", Body: "x"}
	}
	return query.StoredRecord{Record: r, Seq: u64(seq), ManagedServer: source, InstanceID: instance, Channel: channel, Position: pos}
}

func sumBody(id cssa.DescriptorID) *cssa.MetricBody {
	return &cssa.MetricBody{DescriptorID: id, StartTime: t0, Sum: &cssa.SumPoint{Value: cssa.IntNum(1)}}
}

func histBody(count uint64, buckets ...uint64) *cssa.MetricBody {
	return &cssa.MetricBody{DescriptorID: "svc.latency", StartTime: t0,
		Histogram: &cssa.HistogramPoint{Count: count, Bounds: []float64{1}, BucketCounts: buckets}}
}

const instA, instB = "a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1", "b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2"

// cleanRun holds every invariant: two instances on one ring (positions go on
// across the boundary, seqs restart), a log channel, a histogram whose
// buckets sum to its count.
func cleanRun() cssatest.Run {
	return cssatest.Run{
		Descriptors: map[string][]cssa.DescriptorID{"srv": {"svc.requests", "svc.latency"}},
		Records: []query.StoredRecord{
			stored("srv", query.ChannelDefault, instA, 0, 0, sumBody("svc.requests")),
			stored("srv", query.ChannelDefault, instA, 1, 1, histBody(3, 1, 2)),
			stored("srv", query.ChannelDefault, instB, 2, 0, sumBody("svc.requests")),
			stored("srv", query.ChannelLogs, instB, 0, 0, nil),
			stored("srv", query.ChannelLogs, instB, 1, 1, nil),
		},
	}
}

// TestCheckInvariants is Confirmation's harness (0046 CS3 step 5): Check
// finds each invariant broken on its own and nothing in a run that holds
// them, and a saved run loads back the same.
func TestCheckInvariants(t *testing.T) {
	if v := cssatest.Check(cleanRun()); len(v) != 0 {
		t.Errorf("FAIL a clean run: %v", v)
	}
	cases := []struct {
		invariant string
		break_    func(*cssatest.Run)
	}{
		{cssatest.InvariantSeq, func(r *cssatest.Run) { r.Records[1].Seq = u64(0) }},
		{cssatest.InvariantHistogram, func(r *cssatest.Run) { r.Records[1].Metric.Histogram.Count = 4 }},
		{cssatest.InvariantDescriptor, func(r *cssatest.Run) { r.Records[0].Metric.DescriptorID = "svc.unknown" }},
		{cssatest.InvariantCursor, func(r *cssatest.Run) { r.Records[2].Position = 1 }},
	}
	for _, c := range cases {
		run := cleanRun()
		c.break_(&run)
		v := cssatest.Check(run)
		if len(v) != 1 || v[0].Invariant != c.invariant {
			t.Errorf("FAIL %s broken: violations %v, want exactly one of %s", c.invariant, v, c.invariant)
		}
	}
	var buf bytes.Buffer
	if err := cssatest.Save(&buf, cleanRun()); err != nil {
		t.Fatal(err)
	}
	back, err := cssatest.Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Records) != len(cleanRun().Records) || len(cssatest.Check(back)) != 0 || len(back.Descriptors["srv"]) != 2 {
		t.Errorf("FAIL the saved run did not load back: %d records, %v", len(back.Records), back.Descriptors)
	}
}

// gateway is a running gateway engine with a started collector.
func gateway(t *testing.T) (*collect.Collector, *cssatest.Clock) {
	t.Helper()
	clock := cssatest.NewClock(t0)
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "gateway", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Clock: clock, CloseTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = e.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	c, err := collect.New(e, collect.Options{Namespace: "mcp-test"})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Shutdown(context.Background()) })
	return c, clock
}

// mint is a producer credential of managed.
func mint(t *testing.T, c *collect.Collector, managed string, gen uint64) cssa.Credential {
	t.Helper()
	m, err := c.MintProducer(collect.ProducerSpec{Managed: managed, ChildGeneration: gen, PID: int(gen)})
	if err != nil {
		t.Fatal(err)
	}
	cred, err := cssa.ParseCredential(m.Env())
	if err != nil {
		t.Fatal(err)
	}
	return cred
}

func sumRec(seq uint64) cssa.Record {
	return cssa.Record{Seq: seq, Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric, Metric: sumBody("svc.requests")}
}

var catalog = cssa.Catalog{Descriptors: []cssa.Descriptor{{ID: "svc.requests", Name: "svc.requests", Instrument: "sum", Unit: "1",
	ValueType: "int", Monotonic: true}}}

// TestHarnessOverCollector runs the harness over CS2's collector and CS1's
// rings under fault peers: a repeated batch, a malformed frame, a frame cut
// short, an abrupt drop, a second instance and an in-process restart. The
// captured run holds every invariant and every distinct record is there
// once.
func TestHarnessOverCollector(t *testing.T) {
	c, _ := gateway(t)
	ctx := context.Background()
	credA := mint(t, c, "srv", 1)
	a, err := cssatest.DialPeer(ctx, cssatest.PeerOptions{Endpoint: c.Endpoint(), Credential: credA, Profile: wire.ProfileDefault, InstanceID: instA, Interval: 10})
	if err != nil {
		t.Fatal(err)
	}
	hash, err := a.PutCatalog(catalog)
	if err != nil {
		t.Fatal(err)
	}
	srcA := cssa.Source{ServiceName: "srv", ServiceVersion: "1.0.0", InstanceID: instA}
	if _, err := a.Export(hash, srcA, t0, []cssa.Record{sumRec(0), sumRec(1), sumRec(2)}); err != nil {
		t.Fatal(err)
	}
	res, err := a.Export(hash, srcA, t0, []cssa.Record{sumRec(1), sumRec(2)})
	if err != nil || len(res.Duplicates) == 0 {
		t.Errorf("FAIL the repeated batch: %+v %v, want duplicates", res, err)
	}
	if err := a.SendRaw([]byte(`{"jsonrpc":"2.0","id":"x","method":"cssa.export","params":{"unknown":1}}`)); err != nil {
		t.Fatal(err)
	}
	if !a.Closed() {
		t.Errorf("FAIL a malformed frame left the session open")
	}
	cut, err := cssatest.DialPeer(ctx, cssatest.PeerOptions{Endpoint: c.Endpoint(), Credential: credA, Profile: wire.ProfileLogs, InstanceID: instA, Interval: 10})
	if err != nil {
		t.Fatal(err)
	}
	if err := cut.Truncate(); err != nil {
		t.Fatal(err)
	}
	if err := c.Revoke(ctx, credA.ID); err != nil {
		t.Fatal(err)
	}
	credB := mint(t, c, "srv", 2)
	b, err := cssatest.DialPeer(ctx, cssatest.PeerOptions{Endpoint: c.Endpoint(), Credential: credB, Profile: wire.ProfileDefault, InstanceID: instB, Interval: 10})
	if err != nil {
		t.Fatal(err)
	}
	if hash, err = b.PutCatalog(catalog); err != nil {
		t.Fatal(err)
	}
	srcB := cssa.Source{ServiceName: "srv", ServiceVersion: "1.0.0", InstanceID: instB}
	if _, err := b.Export(hash, srcB, t0, []cssa.Record{sumRec(0), sumRec(1)}); err != nil {
		t.Fatal(err)
	}
	if err := c.Restart(ctx); err != nil {
		t.Fatal(err)
	}
	b2, err := cssatest.DialPeer(ctx, cssatest.PeerOptions{Endpoint: c.Endpoint(), Credential: credB, Profile: wire.ProfileDefault, InstanceID: instB, Interval: 10})
	if err != nil {
		t.Fatal(err)
	}
	if hash, err = b2.PutCatalog(catalog); err != nil {
		t.Fatal(err)
	}
	if _, err := b2.Export(hash, srcB, t0, []cssa.Record{sumRec(2)}); err != nil {
		t.Fatal(err)
	}
	_ = b.Drop()
	descs := map[string][]cssa.DescriptorID{"srv": {"svc.requests"}}
	run, err := cssatest.Capture(ctx, c.Reader(), descs)
	if err != nil {
		t.Fatal(err)
	}
	if v := cssatest.Check(run); len(v) != 0 {
		t.Errorf("FAIL the captured run breaks Confirmation's invariants: %v", v)
	}
	metrics := 0
	for _, r := range run.Records {
		if r.Metric != nil && r.ManagedServer == "srv" {
			metrics++
		}
	}
	if metrics != 6 {
		t.Errorf("FAIL %d metric records captured, want 6 (instance A's 0-2, instance B's 0-2)", metrics)
	}
	// A fault peer that resends an acknowledged seq after the restart, whose
	// dedup windows the restart dropped (row D5), is stored again: the
	// harness names it.
	if _, err := b2.Export(hash, srcB, t0, []cssa.Record{sumRec(1)}); err != nil {
		t.Fatal(err)
	}
	run, err = cssatest.Capture(ctx, c.Reader(), descs)
	if err != nil {
		t.Fatal(err)
	}
	if v := cssatest.Check(run); len(v) != 1 || v[0].Invariant != cssatest.InvariantSeq {
		t.Errorf("FAIL a resent seq after the restart: violations %v, want one %s", v, cssatest.InvariantSeq)
	}
}

// TestFakeCollectorKeepsOnce: a fault peer's repeated batch reaches the fake
// collector as duplicates, and each record is kept once.
func TestFakeCollectorKeepsOnce(t *testing.T) {
	fake := cssatest.NewCollector(t)
	p, err := cssatest.DialPeer(context.Background(), cssatest.PeerOptions{Endpoint: fake.Endpoint(), Credential: fake.Credential(),
		Profile: wire.ProfileDefault, InstanceID: instA, Interval: 10})
	if err != nil {
		t.Fatal(err)
	}
	hash, err := p.PutCatalog(catalog)
	if err != nil {
		t.Fatal(err)
	}
	src := cssa.Source{ServiceName: "svc", ServiceVersion: "1.0.0", InstanceID: instA}
	if _, err := p.Export(hash, src, t0, []cssa.Record{sumRec(0), sumRec(1)}); err != nil {
		t.Fatal(err)
	}
	res, err := p.Export(hash, src, t0, []cssa.Record{sumRec(1)})
	if err != nil || len(res.Duplicates) != 1 || len(res.Accepted) != 0 {
		t.Errorf("FAIL the repeated record: %+v %v, want one duplicate", res, err)
	}
	if n := len(fake.Records()); n != 2 {
		t.Errorf("FAIL %d records kept, want 2", n)
	}
	if v := cssatest.Check(fake.Run()); len(v) != 0 {
		t.Errorf("FAIL %v", v)
	}
}

// TestFakeCollectorRefuse is the fake collector's Refuse fault: while on, a
// new connection is closed at accept, so a peer's handshake is refused (by
// the close, not by a timeout) and no session opens; once off, the next peer
// opens one.
func TestFakeCollectorRefuse(t *testing.T) {
	fake := cssatest.NewCollector(t)
	opts := cssatest.PeerOptions{Endpoint: fake.Endpoint(), Credential: fake.Credential(), Profile: wire.ProfileDefault,
		InstanceID: instA, Interval: 10}
	fake.Refuse(true)
	p, err := cssatest.DialPeer(context.Background(), opts)
	var ne net.Error
	switch {
	case err == nil:
		discardPeer(p)
		t.Errorf("FAIL a peer's session opened while the collector refuses")
	case !errors.Is(err, cssatest.ErrPeerRefused):
		t.Errorf("FAIL the refused dial: %v, want ErrPeerRefused", err)
	case errors.As(err, &ne) && ne.Timeout(), errors.Is(err, context.DeadlineExceeded):
		t.Errorf("FAIL the refused dial ended by a timeout, not the collector's close: %v", err)
	}
	if n := fake.Sessions(); n != 0 {
		t.Errorf("FAIL %d sessions opened while refusing, want 0", n)
	}
	fake.Refuse(false)
	p, err = cssatest.DialPeer(context.Background(), opts)
	if err != nil {
		t.Fatalf("FAIL a peer after Refuse(false): %v", err)
	}
	defer discardPeer(p)
	// The collector counts the session after it writes the auth result, so
	// wait for its count; guard only bounds a hang.
	deadline := time.After(guard)
	for {
		changed := fake.Changed()
		if fake.Sessions() >= 1 {
			break
		}
		select {
		case <-changed:
		case <-deadline:
			t.Fatal("FAIL the session after Refuse(false) was never counted")
		}
	}
	if n := fake.Sessions(); n != 1 {
		t.Errorf("FAIL %d sessions after Refuse(false), want 1", n)
	}
}

// discardPeer drops a peer's connection at the end of a test.
func discardPeer(p *cssatest.Peer) { _ = p.Drop() }

// drive advances clock by 100 ms steps until cond holds, each step waiting
// for the fake collector's next change or a 5 ms pause, so the fake clock
// never runs far ahead of the exporter's goroutines (its 10 s request
// deadline is then always far off in real time). The outcome is cond's;
// guard only bounds a hang.
func drive(t *testing.T, clock *cssatest.Clock, fake *cssatest.Collector, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(guard)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("FAIL %s: never reached", what)
		}
		clock.Advance(100 * time.Millisecond)
		select {
		case <-fake.Changed():
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// TestFakeCollector is the fake collector under a real producer exporter:
// it receives the telemetry and log channels, keeps a replayed record once,
// and its faults (a kill, a busy answer) are survived by the exporter, the
// kept run holding Confirmation's invariants.
func TestFakeCollector(t *testing.T) {
	fake := cssatest.NewCollector(t)
	clock := cssatest.NewClock(t0)
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Clock: clock, CloseTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := export.New(e, fake.ExporterOptions(true, cssa.LogExportOptions{InitialFloor: slog.LevelInfo})); err != nil {
		t.Fatal(err)
	}
	if err := e.Register(context.Background(), catalog); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = e.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	log := slog.New(logs.NewHandler(e, cssa.Scope{Name: "test"}, logs.HandlerOptions{}))
	count := func(kind cssa.Kind) int {
		n := 0
		for _, r := range fake.Records() {
			if r.Kind == kind && r.Scope.Name == "test" {
				n++
			}
		}
		return n
	}
	emit := func(v int64) {
		if err := e.Emit(context.Background(), cssa.Record{Time: clock.Now(), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
			Metric: &cssa.MetricBody{DescriptorID: "svc.requests", StartTime: t0, Sum: &cssa.SumPoint{Value: cssa.IntNum(v)}}}); err != nil {
			t.Fatal(err)
		}
	}
	emit(1)
	log.Info("first")
	drive(t, clock, fake, "the first metric and log", func() bool { return count(cssa.KindMetric) == 1 && count(cssa.KindLog) == 1 })
	before := fake.Sessions()
	fake.Kill()
	emit(2)
	log.Info("after the kill")
	drive(t, clock, fake, "records after a kill", func() bool { return count(cssa.KindMetric) == 2 && count(cssa.KindLog) == 2 })
	if fake.Sessions() <= before {
		t.Errorf("FAIL no session reopened after Kill: %d sessions, %d before", fake.Sessions(), before)
	}
	fake.Busy(1)
	emit(3)
	drive(t, clock, fake, "a record after a busy answer", func() bool { return count(cssa.KindMetric) == 3 })
	if n := fake.BusyAnswers(); n != 1 {
		t.Errorf("FAIL %d busy answers, want 1", n)
	}
	if v := cssatest.Check(fake.Run()); len(v) != 0 {
		t.Errorf("FAIL the fake collector's run: %v (descriptors %v)", v, fake.Run().Descriptors)
	}
	for _, r := range fake.Records() {
		if r.Log != nil && strings.Contains(r.Log.Body, "after the kill") && r.InstanceID != e.Source().InstanceID {
			t.Errorf("FAIL a log record filed under instance %q", r.InstanceID)
		}
	}
}
