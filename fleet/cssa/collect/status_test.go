package collect

import (
	"context"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// statusOfSource is managed's query.SourceStatus from the collector's
// Reader.
func statusOfSource(t *testing.T, r *rig, managed string) query.SourceStatus {
	t.Helper()
	ss, err := r.c.Reader().Sources(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range ss {
		if s.ManagedServer == managed {
			return s
		}
	}
	t.Fatalf("no status for %s in %+v", managed, ss)
	return query.SourceStatus{}
}

// TestStaleAfterThreeIntervals is row D6: a source unseen for more than
// three of its declared intervals (10 s here) is stale, and its last state
// and values are kept, never turned into a zero; a heartbeat makes it live.
func TestStaleAfterThreeIntervals(t *testing.T) {
	r, _, cl := prodRig(t)
	export(t, cl, instA, level(1, "a", 7))
	r.fc.Advance(30 * time.Second)
	if st := statusOfSource(t, r, "alpha"); st.Status != statusLive {
		t.Errorf("FAIL at three intervals: %s, want live", st.Status)
	}
	r.fc.Advance(time.Second)
	if st := statusOfSource(t, r, "alpha"); st.Status != statusStale || !st.LastSeen.Equal(t0) {
		t.Errorf("FAIL after three missed intervals: %+v, want stale, last seen %v", st, t0)
	}
	snap, err := r.c.Reader().Snapshot(context.Background(), query.SnapshotQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Freshness) != 1 || snap.Freshness[0].Status != statusStale {
		t.Errorf("FAIL the snapshot's freshness: %+v, want alpha stale", snap.Freshness)
	}
	if len(snap.Latest) != 1 || snap.Latest[0].Metric == nil || snap.Latest[0].Metric.Gauge == nil ||
		snap.Latest[0].Metric.Gauge.Value == nil || snap.Latest[0].Metric.Gauge.Value.Float() != 7 {
		t.Errorf("FAIL the stale source's latest values: %+v, want its last value 7 kept", snap.Latest)
	}
	cl.notify(wire.MethodHeartbeat, wire.HeartbeatParams{InstanceID: instA, SeqHighWater: 1, SentAt: r.fc.Now()})
	cl.alive(wire.MethodCatalogPut, wire.CatalogPutParams{})
	if st := statusOfSource(t, r, "alpha"); st.Status != statusLive {
		t.Errorf("FAIL after a heartbeat: %s, want live", st.Status)
	}
}

// TestSourceStoppedVsUnavailable is row D12's status half: a child the
// gateway stopped on purpose (MarkStopped, then Revoke) is stopped; a child
// that exited (Revoke alone) is unavailable.
func TestSourceStoppedVsUnavailable(t *testing.T) {
	r := newRig(t, nil)
	for _, name := range []string{"alpha", "beta"} {
		p := r.producer(name)
		cl, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
		putCatalog(t, cl)
		exportParams(t, cl, exportOf(instA, name, level(1, "a", 1)))
		if name == "alpha" {
			r.c.MarkStopped(name)
		}
		r.revoke(p.id)
	}
	if st := statusOfSource(t, r, "alpha"); st.Status != statusStopped {
		t.Errorf("FAIL an intentional stop: %s, want stopped", st.Status)
	}
	if st := statusOfSource(t, r, "beta"); st.Status != statusUnavailable {
		t.Errorf("FAIL an unexpected exit: %s, want unavailable", st.Status)
	}
}

// TestStopMarkClearedByLaterBatch is row D12's status half after a mark: a
// batch after MarkStopped clears it, so a later crash (Revoke with no mark)
// is unavailable; and a revoke that leaves the source another producer
// credential ends nothing, so the source stays live.
func TestStopMarkClearedByLaterBatch(t *testing.T) {
	r, p, cl := prodRig(t)
	export(t, cl, instA, level(1, "a", 1))
	r.c.MarkStopped("alpha")
	export(t, cl, instA, level(2, "a", 1)) // the stop did not happen: the child kept sending
	r.revoke(p.id)                         // then it crashed
	if st := statusOfSource(t, r, "alpha"); st.Status != statusUnavailable {
		t.Errorf("FAIL a crash after a mark a later batch cleared: %s, want unavailable", st.Status)
	}
	p1, p2 := r.producer("beta"), r.producer("beta")
	for i, p := range []cred{p1, p2} {
		inst := []string{instA, instB}[i]
		c, _ := r.session(producerHello(p, wire.ProfileDefault, inst))
		putCatalog(t, c)
		exportParams(t, c, exportOf(inst, "beta", level(1, "a", 1)))
	}
	r.revoke(p1.id)
	if st := statusOfSource(t, r, "beta"); st.Status != statusLive {
		t.Errorf("FAIL a revoke that leaves beta another producer credential: %s, want live", st.Status)
	}
}

// TestRespawnContinuity is row D12's respawn half: a respawned child
// continues its source's ring, with an instance boundary; a cursor taken
// before the respawn reads the new instance's records next.
func TestRespawnContinuity(t *testing.T) {
	r, pa, cl := prodRig(t)
	export(t, cl, instA, level(1, "a", 1), level(2, "a", 2))
	before := records(t, r, "alpha", core.ChannelDefault)
	_, oldHash, _ := r.c.sourceStores()[0].Descriptor("svc.level")
	r.revoke(pa.id)
	pb := r.producer("alpha")
	clB, _ := r.session(producerHello(pb, wire.ProfileDefault, instB))
	// Record pass 36: instance 2 replaces svc.level (another unit, another
	// hash), so instance 1's hash is kept only for its series (row D26).
	changed := levelDesc
	changed.Unit = "By"
	cat := testCatalog()
	cat.Descriptors = []cssa.Descriptor{hitsDesc, changed}
	if m, _, err := clB.call(wire.MethodCatalogPut, cat); err != nil || m.Error != nil {
		t.Fatalf("instance 2's put: %+v %v", m, err)
	}
	exportParams(t, clB, exportOf(instB, "alpha", level(1, "a", 3)))
	page, err := r.c.Reader().Records(context.Background(), query.RecordsQuery{Cursor: before.Next, Source: "alpha", Channel: core.ChannelDefault, Limit: 10})
	if err != nil {
		t.Fatalf("FAIL the cursor taken before the respawn: %v", err)
	}
	last := before.Records[len(before.Records)-1].Position
	if len(page.Records) != 1 || page.Records[0].InstanceID != instB || page.Records[0].Position != last+1 {
		t.Errorf("FAIL after the respawn: %+v, want instance %s's record at position %d of the same ring", page.Records, instB, last+1)
	}
	if st := statusOfSource(t, r, "alpha"); st.Status != statusLive || st.Source.InstanceID != instB {
		t.Errorf("FAIL the respawned source's status: %+v, want live, instance %s", st, instB)
	}
	expiryLeg(t, r, oldHash)
}

// TestSourceStatusSkewed is row D14: Skewed is true while the latest batch
// or heartbeat from the source, on either channel, had a sentAt more than
// 5 s from its receive time, and false once a later one is within 5 s.
func TestSourceStatusSkewed(t *testing.T) {
	r, p, cl := prodRig(t)
	lc, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
	skewed := exportOf(instA, "alpha", level(1, "a", 1))
	skewed.SentAt = r.fc.Now().Add(-6 * time.Second)
	exportParams(t, cl, skewed)
	if !statusOfSource(t, r, "alpha").Skewed {
		t.Errorf("FAIL a batch 6 s off: Skewed false, want true")
	}
	exportParams(t, cl, exportOf(instA, "alpha", level(2, "a", 1)))
	if statusOfSource(t, r, "alpha").Skewed {
		t.Errorf("FAIL a later batch within 5 s: Skewed true, want false")
	}
	cl.notify(wire.MethodHeartbeat, wire.HeartbeatParams{InstanceID: instA, SeqHighWater: 2, SentAt: r.fc.Now().Add(6 * time.Second)})
	cl.alive(wire.MethodCatalogPut, wire.CatalogPutParams{})
	if !statusOfSource(t, r, "alpha").Skewed {
		t.Errorf("FAIL a heartbeat 6 s ahead: Skewed false, want true")
	}
	appendLogs(t, lc, wire.LogsAppendParams{SentAt: r.fc.Now().Add(4 * time.Second), Scopes: []cssa.Scope{{Name: "app"}}, Records: logEntries(1)})
	if statusOfSource(t, r, "alpha").Skewed {
		t.Errorf("FAIL a log append within 5 s: Skewed true, want false")
	}
}
