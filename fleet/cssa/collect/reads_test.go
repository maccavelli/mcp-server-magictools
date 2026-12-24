package collect

import (
	jsonv2 "encoding/json/v2"
	"net"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// seriesWire reads cssa.series.read on a reader session.
func seriesWire(t *testing.T, cl *client, p wire.SeriesReadParams) (wire.SeriesReadResult, message) {
	t.Helper()
	m, _, err := cl.call(wire.MethodSeriesRead, p)
	if err != nil {
		t.Fatal(err)
	}
	var res wire.SeriesReadResult
	if m.Result != nil {
		if err := jsonv2.Unmarshal(m.Result, &res, jsonv2.RejectUnknownMembers(true)); err != nil {
			t.Fatal(err)
		}
	}
	return res, m
}

// otherHits is svc.hits with another unit, so another descriptor hash.
var otherHits = cssa.Descriptor{ID: "svc.hits", Name: "svc.hits", Instrument: "sum", Unit: "By", ValueType: "int", Monotonic: true}

// TestCrossSourceMergeNeedsSameHash is row S11's wire read: cssa.series.read
// with source "*" merges one descriptor's series across the sources of one
// hash, naming them; a source of another hash is a group of its own, side
// by side, with notMerged; derived with "*" is 3005.
func TestCrossSourceMergeNeedsSameHash(t *testing.T) {
	r := newRig(t, nil)
	put := func(name, inst string, d cssa.Descriptor) {
		p := r.producer(name)
		cl, _ := r.session(producerHello(p, wire.ProfileDefault, inst))
		if m, _, err := cl.call(wire.MethodCatalogPut, wire.CatalogPutParams{Descriptors: []cssa.Descriptor{d}}); err != nil || m.Error != nil {
			t.Fatalf("catalog.put %s: %+v %v", name, m, err)
		}
		exportParams(t, cl, exportOf(inst, name, hits(1, 5)))
	}
	put("alpha", instA, hitsDesc)
	put("beta", instB, hitsDesc)
	rd, _ := r.session(readerHello(r.reader()))
	q := wire.SeriesReadParams{Source: "*", DescriptorID: "svc.hits", Transform: "rate", WindowSeconds: 60}
	res, m := seriesWire(t, rd, q)
	if m.Error != nil || len(res.Series) != 1 || !slices.Equal(res.Series[0].Sources, []string{"alpha", "beta"}) ||
		res.Series[0].DescriptorHash == "" || res.NotMerged {
		t.Errorf("FAIL two sources of one hash: %+v %+v, want one group naming both, no notMerged", res, m.Error)
	}
	put("gamma", strRepeat("c3"), otherHits)
	res, m = seriesWire(t, rd, q)
	if m.Error != nil || len(res.Series) != 2 || !res.NotMerged || res.Series[0].DescriptorHash == res.Series[1].DescriptorHash {
		t.Errorf("FAIL a source of another hash: %+v %+v, want two groups and notMerged", res, m.Error)
	}
	named, m := seriesWire(t, rd, wire.SeriesReadParams{Source: "alpha", DescriptorID: "svc.hits", Transform: "rate", WindowSeconds: 60})
	if m.Error != nil || len(named.Series) != 1 || named.Series[0].DescriptorHash != "" || named.Series[0].Sources != nil || named.NotMerged {
		t.Errorf("FAIL a named source: %+v %+v, want neither member", named, m.Error)
	}
	if _, m := seriesWire(t, rd, wire.SeriesReadParams{Source: "*", Derived: "svc.ratio", Transform: "value", WindowSeconds: 60}); code(m) != int(cssa.CodeInvalidRecord) {
		t.Errorf("FAIL derived with *: %+v, want 3005", m)
	}
}

func strRepeat(s string) string {
	out := ""
	for range 16 {
		out += s
	}
	return out
}

// TestReaderCaps is row P7: a reader session's 17th subscription is 3001
// busy; an unknown subscription's unsubscribe is 3010.
func TestReaderCaps(t *testing.T) {
	r := newRig(t, nil)
	rd, _ := r.session(readerHello(r.reader()))
	for i := range maxSubscriptions {
		if m, _, err := rd.call(wire.MethodSubscribe, wire.SubscribeParams{}); err != nil || m.Error != nil {
			t.Fatalf("FAIL subscription %d: %+v %v", i+1, m, err)
		}
	}
	m, _, err := rd.call(wire.MethodSubscribe, wire.SubscribeParams{})
	if err != nil || code(m) != int(cssa.CodeBusy) {
		t.Errorf("FAIL the 17th subscription: %+v %v, want 3001 busy", m, err)
	}
	var data wire.ErrorData
	if m.Error == nil || jsonv2.Unmarshal(m.Error.Data, &data) != nil || data.RetryAfterMs <= 0 {
		t.Errorf("FAIL the busy reply's data: %+v, want retryAfterMs", m.Error)
	}
	if m, _, err := rd.call(wire.MethodUnsubscribe, wire.UnsubscribeParams{SubscriptionID: "sub-999"}); err != nil || code(m) != int(cssa.CodeUnavailable) {
		t.Errorf("FAIL an unknown subscription: %+v %v, want 3010", m, err)
	}
}

// producerNeverBlocks is P5's producer leg, in a synctest bubble: the reader
// reads nothing, so its peer buffers 8 frames, a write blocks and the queue
// fills, while a producer stores 4 queues' worth of changes. Once every
// goroutine in the bubble is blocked, the producer must have returned; no
// wall-clock deadline decides it. When it has not, the FAIL is named and the
// bubble unwound.
func producerNeverBlocks(t *testing.T, c *Collector, rd *conn, peer net.Conn, frames <-chan message) bool {
	t.Helper()
	produced := make(chan struct{})
	go func() {
		defer close(produced)
		for range 4 * changedQueue {
			c.changed("alpha", map[cssa.Kind]bool{cssa.KindMetric: true})
		}
	}()
	synctest.Wait()
	select {
	case <-produced:
		return true
	default:
	}
	t.Errorf("FAIL a lagging subscription blocked the producer: changed is still waiting with every other goroutine blocked")
	rd.close(reasonShutdown)
	_ = peer.Close()
	go func() { // unwind: take the notices the producer waits to queue
		for {
			select {
			case <-rd.subs.queue:
			case <-produced:
				return
			}
		}
	}()
	<-produced
	for range frames {
	}
	return false
}

// awaitResnapshot reads the lagging reader's notices until one carries
// resnapshot, failing when they end without one.
func awaitResnapshot(t *testing.T, frames <-chan message) {
	t.Helper()
	for {
		m, ok := <-frames
		if !ok {
			t.Fatal("FAIL the session closed before a notice carried resnapshot")
		}
		var cp wire.ChangedParams
		if m.Method != wire.MethodChanged || jsonv2.Unmarshal(m.Params, &cp) != nil {
			t.Fatalf("FAIL a frame other than cssa.changed: %+v", m)
		}
		if cp.Resnapshot {
			return
		}
		synctest.Wait()
		if len(frames) == 0 {
			t.Fatal("FAIL the lagging subscription's notices ended with no resnapshot")
		}
	}
}

// TestSlowReader is row P5: a reader whose subscription lags (it does not
// read its notices) never blocks a producer; once it reads, a notice carries
// resnapshot. A reader that reads gets cssa.changed after a producer's
// batch, with no resnapshot.
func TestSlowReader(t *testing.T) {
	t.Run("live", func(t *testing.T) {
		r, _, cl := prodRig(t)
		rd, _ := r.session(readerHello(r.reader()))
		m, _, err := rd.call(wire.MethodSubscribe, wire.SubscribeParams{Sources: []string{"alpha"}, Kinds: []string{"metric"}})
		var sr wire.SubscribeResult
		if err != nil || m.Result == nil || jsonv2.Unmarshal(m.Result, &sr) != nil {
			t.Fatalf("subscribe: %+v %v", m, err)
		}
		export(t, cl, instA, level(1, "a", 1))
		n, err := rd.read()
		var cp wire.ChangedParams
		if err != nil || n.Method != wire.MethodChanged || jsonv2.Unmarshal(n.Params, &cp) != nil || cp.SubscriptionID != sr.SubscriptionID ||
			cp.Watermark == 0 || cp.Resnapshot {
			t.Errorf("FAIL the reader's notice: %+v %v, want cssa.changed for %s without resnapshot", n, err, sr.SubscriptionID)
		}
	})
	t.Run("lagging", func(t *testing.T) {
		e, _ := newEngine(t)
		runEngine(t, e)
		c, err := New(e, Options{Namespace: "mcp-test"})
		if err != nil {
			t.Fatal(err)
		}
		cr := &credential{id: "reader-1", role: wire.RoleReader, sessions: map[*session]struct{}{}}
		c.creds[cr.id] = cr
		synctest.Test(t, func(t *testing.T) {
			rd, peer := pipeSession(t, c, cr, wire.ProfileDefault)
			frames := peerFrames(peer)
			if !rd.handle([]byte(`{"jsonrpc":"2.0","id":"s1","method":"cssa.subscribe","params":{}}`)) {
				t.Fatal("subscribe closed the session")
			}
			if m := <-frames; m.Result == nil {
				t.Fatalf("subscribe: %+v", m)
			}
			if !producerNeverBlocks(t, c, rd, peer, frames) {
				return
			}
			awaitResnapshot(t, frames)
			rd.close(reasonShutdown)
			_ = peer.Close()
			for range frames { // the notices still buffered
			}
		})
	})
}
