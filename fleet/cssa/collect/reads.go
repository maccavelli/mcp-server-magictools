package collect

import (
	"context"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// The reader session's limits (section 9).
const (
	// maxSubscriptions is section 9's subscriptions per reader session (row
	// P7).
	maxSubscriptions = 16
	// changedQueue bounds a reader session's pending cssa.changed notices;
	// a subscription whose notice finds it full is lagging (row P5).
	changedQueue = 64
)

// subKinds are the kinds a subscription may select (A.4).
var subKinds = []string{string(cssa.KindLog), string(cssa.KindEvent), string(cssa.KindMetric), string(cssa.KindSpan), string(cssa.KindState)}

// recordsRead is cssa.records.read through the collector's Reader (rows D5,
// W13).
func (cn *conn) recordsRead(req request) bool {
	var p wire.RecordsReadParams
	if decodeParams(req.params, &p) != nil {
		cn.close(reasonMalformed)
		return false
	}
	page, err := cn.c.Reader().Records(context.Background(), query.RecordsQuery{Cursor: query.Cursor(p.Cursor), Source: p.Source,
		Channel: p.Channel, Kinds: p.Kinds, SeverityMin: p.SeverityMin, Limit: p.Limit})
	if err != nil {
		return cn.reply(req.id, nil, cssaError(codeOf(err), ""))
	}
	res := wire.RecordsReadResult{Records: page.Records, NextCursor: string(page.Next), Gaps: make([]wire.ReadGap, 0, len(page.Gaps))}
	if res.Records == nil {
		res.Records = []wire.StoredRecord{}
	}
	for _, g := range page.Gaps {
		res.Gaps = append(res.Gaps, wire.ReadGap{InstanceID: g.InstanceID, From: g.From, To: g.To, Reason: g.Reason})
	}
	return cn.reply(req.id, res, nil)
}

// snapshotGet is cssa.snapshot.get through the collector's Reader (rows S35,
// D6): each source's freshness from the collector's table, and its state[]
// and latest[] as A.2 stored records, each as cssa.records.read returns the
// record at its position.
func (cn *conn) snapshotGet(req request) bool {
	var p wire.SnapshotGetParams
	if decodeParams(req.params, &p) != nil {
		cn.close(reasonMalformed)
		return false
	}
	s, err := cn.c.Reader().Snapshot(context.Background(), query.SnapshotQuery{Sources: p.Sources, Kinds: p.Kinds})
	if err != nil {
		return cn.reply(req.id, nil, cssaError(codeOf(err), ""))
	}
	res := wire.SnapshotGetResult{SnapshotID: s.SnapshotID, Generation: s.Generation, Watermark: s.Watermark, AsOf: s.AsOf,
		Freshness: make([]wire.Freshness, 0, len(s.Freshness)), MissingSources: s.MissingSources, State: s.State, Latest: s.Latest}
	for _, f := range s.Freshness {
		res.Freshness = append(res.Freshness, wire.Freshness{Source: f.Source, LastSeen: f.LastSeen, Status: f.Status})
	}
	return cn.reply(req.id, res, nil)
}

// seriesRead is cssa.series.read through the collector's Reader: a named
// source, or "*" across the sources (row S11).
func (cn *conn) seriesRead(req request) bool {
	var p wire.SeriesReadParams
	if decodeParams(req.params, &p) != nil {
		cn.close(reasonMalformed)
		return false
	}
	q := query.SeriesQuery{Source: p.Source, DescriptorID: cssa.DescriptorID(p.DescriptorID), Derived: p.Derived, Transform: p.Transform,
		WindowSeconds: p.WindowSeconds, GroupBy: p.GroupBy, Filters: p.Filters}
	if p.Quantile != nil {
		q.Quantile = *p.Quantile
	}
	sr, err := cn.c.Reader().Series(context.Background(), q)
	if err != nil {
		return cn.reply(req.id, nil, cssaError(codeOf(err), ""))
	}
	res := wire.SeriesReadResult{Series: make([]wire.Series, 0, len(sr.Series)), InsufficientData: sr.InsufficientData, NotMerged: sr.NotMerged}
	for _, s := range sr.Series {
		ws := wire.Series{Dimensions: s.Dimensions, Points: make([]wire.Point, 0, len(s.Points)), DescriptorHash: s.DescriptorHash, Sources: s.Sources}
		if ws.Dimensions == nil {
			ws.Dimensions = map[string]string{}
		}
		for _, pt := range s.Points {
			ws.Points = append(ws.Points, wire.Point{Time: pt.Time, Value: pt.Value, Status: pt.Status, Reason: pt.Reason})
		}
		res.Series = append(res.Series, ws)
	}
	return cn.reply(req.id, res, nil)
}

// subscription is one reader subscription (rows P5, P7).
type subscription struct {
	id      string
	sources []string
	kinds   []string
	// lagging is set when a notice found the session's queue full: the
	// subscription's next notice carries resnapshot (row P5).
	lagging atomic.Bool
}

// wants reports whether a change of managed's records of kinds concerns s.
func (s *subscription) wants(managed string, kinds map[cssa.Kind]bool) bool {
	if len(s.sources) > 0 && !slices.Contains(s.sources, managed) {
		return false
	}
	if len(s.kinds) == 0 {
		return true
	}
	for k := range kinds {
		if slices.Contains(s.kinds, string(k)) {
			return true
		}
	}
	return false
}

// notice is one pending cssa.changed.
type notice struct {
	sub       *subscription
	watermark uint64
}

// subs is a reader session's subscriptions and its notice queue, written by
// one goroutine, started with the first subscription.
type subs struct {
	mu      sync.Mutex
	byID    map[string]*subscription
	next    int
	queue   chan notice
	kick    chan struct{}
	started bool
}

// subscribe is cssa.subscribe (rows P5, P7): a 17th subscription on the
// session is 3001 busy; an unknown kind is 3005.
func (cn *conn) subscribe(req request) bool {
	var p wire.SubscribeParams
	if decodeParams(req.params, &p) != nil {
		cn.close(reasonMalformed)
		return false
	}
	for _, k := range p.Kinds {
		if !slices.Contains(subKinds, k) {
			return cn.reply(req.id, nil, cssaError(cssa.CodeInvalidRecord, "/kinds"))
		}
	}
	ss := &cn.subs
	ss.mu.Lock()
	if len(ss.byID) >= maxSubscriptions {
		ss.mu.Unlock()
		e, err := busy(readerRetry)
		if err != nil {
			return cn.reply(req.id, nil, cssaError(cssa.CodeBusy, ""))
		}
		return cn.reply(req.id, nil, &rpcError{Code: e.Refusal.Code, Message: e.Refusal.Message, Data: e.Refusal.Data})
	}
	if ss.byID == nil {
		ss.byID = map[string]*subscription{}
		ss.queue = make(chan notice, changedQueue)
		ss.kick = make(chan struct{}, 1)
	}
	ss.next++
	sub := &subscription{id: "sub-" + strconv.Itoa(ss.next), sources: slices.Clone(p.Sources), kinds: slices.Clone(p.Kinds)}
	ss.byID[sub.id] = sub
	start := !ss.started
	ss.started = true
	ss.mu.Unlock()
	ok := cn.reply(req.id, wire.SubscribeResult{SubscriptionID: sub.id}, nil)
	if start {
		cn.c.connWG.Add(1)
		go cn.writeChanged()
	}
	return ok
}

// unsubscribe is cssa.unsubscribe; an unknown ID is 3010 (A.4).
func (cn *conn) unsubscribe(req request) bool {
	var p wire.UnsubscribeParams
	if decodeParams(req.params, &p) != nil {
		cn.close(reasonMalformed)
		return false
	}
	ss := &cn.subs
	ss.mu.Lock()
	_, ok := ss.byID[p.SubscriptionID]
	delete(ss.byID, p.SubscriptionID)
	ss.mu.Unlock()
	if !ok {
		return cn.reply(req.id, nil, cssaError(cssa.CodeUnavailable, ""))
	}
	return cn.reply(req.id, wire.UnsubscribeResult{}, nil)
}

// changed tells every reader subscription that wants it that managed stored
// records of kinds (row P5). It never blocks: a notice that finds its
// session's queue full marks the subscription lagging instead.
func (c *Collector) changed(managed string, kinds map[cssa.Kind]bool) {
	wm := c.watermark.Add(1)
	c.mu.Lock()
	conns := make([]*conn, 0, len(c.conns))
	for cn := range c.conns {
		if cn.sess != nil && cn.sess.role == wire.RoleReader {
			conns = append(conns, cn)
		}
	}
	c.mu.Unlock()
	for _, cn := range conns {
		ss := &cn.subs
		ss.mu.Lock()
		var wanting []*subscription
		for _, sub := range ss.byID {
			if sub.wants(managed, kinds) {
				wanting = append(wanting, sub)
			}
		}
		queue, kick := ss.queue, ss.kick
		ss.mu.Unlock()
		// The notices are queued with no lock held, so nothing the writer
		// waits for is held here.
		for _, sub := range wanting {
			select {
			case queue <- notice{sub: sub, watermark: wm}:
			default:
				sub.lagging.Store(true)
			}
		}
		select {
		case kick <- struct{}{}:
		default:
		}
	}
}

// writeChanged writes the session's cssa.changed notices until the
// connection closes. A lagging subscription's next notice carries
// resnapshot; once the queue is empty, a lagging subscription with no notice
// queued is sent one (row P5).
func (cn *conn) writeChanged() {
	defer cn.c.connWG.Done()
	ss := &cn.subs
	for {
		select {
		case <-cn.done:
			return
		case n := <-ss.queue:
			cn.sendChanged(n.sub, n.watermark)
		case <-ss.kick:
			ss.mu.Lock()
			var lag []*subscription
			if len(ss.queue) == 0 {
				for _, sub := range ss.byID {
					if sub.lagging.Load() {
						lag = append(lag, sub)
					}
				}
			}
			ss.mu.Unlock()
			for _, sub := range lag {
				cn.sendChanged(sub, cn.c.watermark.Load())
			}
		}
	}
}

// sendChanged writes one notice, with resnapshot when the subscription was
// lagging, unless it was unsubscribed.
func (cn *conn) sendChanged(sub *subscription, wm uint64) {
	ss := &cn.subs
	ss.mu.Lock()
	_, live := ss.byID[sub.id]
	ss.mu.Unlock()
	if !live {
		return
	}
	cn.notify(wire.MethodChanged, wire.ChangedParams{SubscriptionID: sub.id, Watermark: wm, Resnapshot: sub.lagging.Swap(false)})
	select {
	case ss.kick <- struct{}{}:
	default:
	}
}
