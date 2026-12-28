package export

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
)

var t0 = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

// guard bounds a wait for something the exporter does on its own goroutines.
// It decides nothing: a test that reaches it has hung, and fails.
const guard = 20 * time.Second

// fakeClock is the engine's clock seam (Options.Clock): timers fire only on
// Advance, or at once for a non-positive duration. fires counts every fire of
// either kind, so a test can see a timer that fired while the clock was fixed.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
	fires  int
}

type fakeTimer struct {
	fc     *fakeClock
	c      chan time.Time
	at     time.Time
	active bool
}

func newFakeClock() *fakeClock { return &fakeClock{now: t0} }

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeClock) NewTimer(d time.Duration) cssa.Timer {
	t := &fakeTimer{fc: f, c: make(chan time.Time, 1)}
	t.Reset(d)
	f.mu.Lock()
	f.timers = append(f.timers, t)
	f.mu.Unlock()
	return t
}

func (f *fakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	f.now = f.now.Add(d)
	now := f.now
	var due []*fakeTimer
	for _, t := range f.timers {
		if t.active && !t.at.After(now) {
			t.active = false
			due = append(due, t)
		}
	}
	f.fires += len(due)
	f.mu.Unlock()
	for _, t := range due {
		select {
		case t.c <- now:
		default:
		}
	}
}

// fired is the number of timer fires so far: on Advance, or at once on a
// non-positive Reset.
func (f *fakeClock) fired() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.fires
}

func (t *fakeTimer) C() <-chan time.Time { return t.c }

func (t *fakeTimer) Stop() bool {
	t.fc.mu.Lock()
	defer t.fc.mu.Unlock()
	was := t.active
	t.active = false
	return was
}

func (t *fakeTimer) Reset(d time.Duration) bool {
	t.fc.mu.Lock()
	was := t.active
	t.at, t.active = t.fc.now.Add(d), d > 0
	now := t.fc.now
	if d <= 0 {
		t.fc.fires++
	}
	t.fc.mu.Unlock()
	if d <= 0 {
		select {
		case t.c <- now:
		default:
		}
	}
	return was
}

// event is one trace of a lane's sender.
type event struct {
	profile, name string
	now           time.Time
}

type tracer struct {
	mu     sync.Mutex
	events []event
	ch     chan struct{}
}

func newTracer() *tracer { return &tracer{ch: make(chan struct{})} }

func (tr *tracer) record(profile, name string, now time.Time) {
	tr.mu.Lock()
	tr.events = append(tr.events, event{profile, name, now})
	old := tr.ch
	tr.ch = make(chan struct{})
	tr.mu.Unlock()
	close(old)
}

func (tr *tracer) mark() int {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return len(tr.events)
}

// wait returns the index of the first event at or after from that matches.
func (tr *tracer) wait(t *testing.T, from int, what string, match func(event) bool) int {
	t.Helper()
	deadline := time.After(guard)
	for {
		tr.mu.Lock()
		for i := from; i < len(tr.events); i++ {
			if match(tr.events[i]) {
				tr.mu.Unlock()
				return i
			}
		}
		ch := tr.ch
		tr.mu.Unlock()
		select {
		case <-ch:
		case <-deadline:
			t.Fatalf("FAIL timed out waiting for %s", what)
		}
	}
}

func (tr *tracer) count(profile, name string) int { return tr.countFrom(0, profile, name) }

// countFrom counts the events at or after from of profile named name.
func (tr *tracer) countFrom(from int, profile, name string) int {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	n := 0
	for _, e := range tr.events[from:] {
		if e.profile == profile && e.name == name {
			n++
		}
	}
	return n
}

// changed is a channel closed at the next event.
func (tr *tracer) changed() <-chan struct{} {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return tr.ch
}

// req is one request or notification the collector read.
type req struct {
	method string
	id     string
	params jsontext.Value
}

type held struct {
	s     *session
	id    string
	reply []byte
}

// session is one connection the collector accepted.
type session struct {
	col     *collector
	profile string
	nc      net.Conn
	codec   *frame.Codec
	authed  bool
	reqs    []req
	// wmu serialises frame writes: the collector's replies and a test's own
	// requests to the producer (0047 LV1).
	wmu sync.Mutex
	// killed is set by kill, under the collector's lock.
	killed bool
}

// write sends one frame under the session's write lock.
func (s *session) write(body []byte) error {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	return s.codec.Write(s.nc, body)
}

// collector is a fake CSSA collector on fleet/internal/handshake with CSSA's
// settings: it records what each session sends and answers as the test
// directs.
type collector struct {
	t      *testing.T
	credID string
	key    []byte // the key its table holds for credID
	proto  handshake.Protocol
	gen    string

	mu       sync.Mutex
	ch       chan struct{}
	limits   map[string]wire.Limits
	sessions []*session
	dials    []string
	hold     map[string]bool
	// holdCat holds the replies of a profile's cssa.catalog.put requests,
	// which hold does not (rows D20, X9).
	holdCat map[string]bool
	held    []held
	// refuse fails every dial, as a collector that is down (row D19).
	refuse bool
	// reject names the seqs a log append rejects, never retryably.
	reject map[uint64]bool
	// busyOnce answers the next request of a profile with 3001.
	busyOnce map[string]bool
	// helloResult, when set, replaces the selection the collector answers
	// with (row A14's client case), keyed by the right key.
	helloProfiles []string
	// responses receives each response frame a producer sends to a test's
	// own request (0047 LV1: cssa.logs.setLevel).
	responses chan []byte
}

func testKey(seed byte) []byte {
	k := make([]byte, 32)
	for i := range k {
		k[i] = seed + byte(i)
	}
	return k
}

const testCredID = "0123456789abcdef0123456789abcdef"

func defaultLimits() wire.Limits {
	return wire.Limits{MaxFrameBytes: 256 << 10, MaxBatchRecords: 256, MaxRecordBytes: 16 << 10, DedupWindowRecords: 8192,
		MaxOutboxRecords: 4096, MaxOutboxBytes: 2 << 20}
}

func newCollector(t *testing.T, key []byte) *collector {
	c := &collector{t: t, credID: testCredID, key: key, gen: strings.Repeat("ab", 16), ch: make(chan struct{}),
		limits: map[string]wire.Limits{wire.ProfileDefault: defaultLimits(), wire.ProfileLogs: defaultLimits()},
		hold:   map[string]bool{}, holdCat: map[string]bool{}, reject: map[uint64]bool{}, busyOnce: map[string]bool{},
		responses: make(chan []byte, 64)}
	p, err := wire.CSSAProtocol()
	if err != nil {
		t.Fatal(err)
	}
	p.Authorize = c.authorize
	c.proto = p
	return c
}

func (c *collector) changed() {
	old := c.ch
	c.ch = make(chan struct{})
	close(old)
}

func (c *collector) lookup(id string) (handshake.Grant, bool) {
	if id != c.credID {
		return handshake.Grant{}, false
	}
	return handshake.Grant{ID: id, Secret: base64.RawURLEncoding.EncodeToString(c.key),
		Ext: wire.CredentialEntry{Role: wire.RoleProducer, LogsAllowed: true}}, true
}

// authorize answers A.4's AuthResult: heartbeatSeconds is the accepted
// interval on a default session and 0 on a log session (row W14).
func (c *collector) authorize(ac handshake.AuthContext) (handshake.Admission, error) {
	profile := ac.Result.Profiles[0]
	c.mu.Lock()
	lim := c.limits[profile]
	c.mu.Unlock()
	lim.HeartbeatSeconds = 0
	if ext, ok := ac.Hello.Ext.(wire.HelloExt); ok && profile == wire.ProfileDefault {
		lim.HeartbeatSeconds = ext.Interval
	}
	b, err := jsonv2.Marshal(wire.AuthResult{SessionID: ac.SessionID, Generation: c.gen, Limits: lim})
	return handshake.Admission{Result: b}, err
}

func (c *collector) dial(_ context.Context, endpoint string) (net.Conn, error) {
	c.mu.Lock()
	c.dials = append(c.dials, endpoint)
	refuse := c.refuse
	c.changed()
	c.mu.Unlock()
	if refuse {
		return nil, errors.New("collector down")
	}
	client, server := net.Pipe()
	go c.serve(server)
	return client, nil
}

func (c *collector) serve(nc net.Conn) {
	defer nc.Close()
	pre, _ := frame.New(frame.Ceilings{PreAuth: 4 << 10, Authed: 256 << 10})
	m := handshake.NewMachine(c.proto, c.lookup, nil)
	m.Accept(time.Now())
	s := &session{col: c, nc: nc}
	for !s.authed {
		body, err := pre.Read(nc)
		if err != nil {
			return
		}
		var env struct {
			Method string         `json:"method"`
			Params jsontext.Value `json:"params"`
		}
		_ = jsonv2.Unmarshal(body, &env)
		if env.Method == wire.MethodHello {
			var hp wire.HelloParams
			if jsonv2.Unmarshal(env.Params, &hp) == nil && len(hp.Profiles) == 1 {
				s.profile = hp.Profiles[0]
			}
			c.mu.Lock()
			alt := c.helloProfiles
			c.mu.Unlock()
			if alt != nil {
				c.answerAltHello(nc, pre, body, alt)
				return
			}
		}
		reply, closeConn, _ := m.Frame(time.Now(), body)
		if reply != nil {
			if pre.Write(nc, reply) != nil {
				return
			}
		}
		if closeConn {
			return
		}
		if env.Method == wire.MethodAuth {
			s.authed = true
		}
	}
	c.mu.Lock()
	lim := c.limits[s.profile]
	s.codec, _ = frame.New(frame.Ceilings{PreAuth: 4 << 10, Authed: lim.MaxFrameBytes})
	s.codec.SetAuthenticated(true)
	c.sessions = append(c.sessions, s)
	c.changed()
	c.mu.Unlock()
	for {
		body, err := s.codec.Read(nc)
		if err != nil {
			return
		}
		c.handle(s, body)
	}
}

// answerAltHello answers a hello with a selection other than the offer,
// proven under the right key, then reports whether the client sent auth by
// recording the next frame as a request (row A14's client case).
func (c *collector) answerAltHello(nc net.Conn, codec *frame.Codec, body []byte, profiles []string) {
	var env struct {
		ID     jsontext.Value   `json:"id"`
		Params wire.HelloParams `json:"params"`
	}
	if jsonv2.Unmarshal(body, &env, jsonv2.RejectUnknownMembers(false)) != nil {
		return
	}
	hp := env.Params
	hello := handshake.Hello{Protocols: hp.Protocols, Profiles: hp.Profiles, Encodings: hp.Encodings, GrantID: hp.CredentialID,
		ClientNonce: hp.ClientNonce, Ext: wire.HelloExt{SchemaHash: hp.SchemaHash, InstanceID: hp.InstanceID, Interval: hp.ExpectedIntervalSeconds}}
	res := handshake.Result{Protocol: wire.Protocol, Profiles: profiles, Encodings: hp.Encodings, ServerNonce: strings.Repeat("bb", 32)}
	tr, _ := handshake.Transcript(c.proto.Labels, hello, res, c.proto.Extend)
	mac, _ := handshake.MAC(c.key, c.proto.Labels.ServerProof, tr)
	out, _ := jsonv2.Marshal(map[string]any{"jsonrpc": "2.0", "id": env.ID, "result": wire.HelloResult{Protocol: res.Protocol,
		Profiles: profiles, Encodings: res.Encodings, ServerNonce: res.ServerNonce, ServerProof: hex.EncodeToString(mac)}})
	if codec.Write(nc, out) != nil {
		return
	}
	next, err := codec.Read(nc)
	s := &session{col: c, profile: "alt-hello"}
	if err == nil {
		var e struct {
			Method string `json:"method"`
		}
		_ = jsonv2.Unmarshal(next, &e)
		s.reqs = append(s.reqs, req{method: e.Method})
	}
	c.mu.Lock()
	c.sessions = append(c.sessions, s)
	c.changed()
	c.mu.Unlock()
}

func (c *collector) handle(s *session, body []byte) {
	var env struct {
		ID     jsontext.Value `json:"id"`
		Method string         `json:"method"`
		Params jsontext.Value `json:"params"`
	}
	if jsonv2.Unmarshal(body, &env) != nil {
		return
	}
	if env.Method == "" && len(env.ID) > 0 {
		// The producer's response to a test's request (0047 LV1).
		c.responses <- append([]byte(nil), body...)
		return
	}
	var id string
	_ = jsonv2.Unmarshal(env.ID, &id)
	c.mu.Lock()
	s.reqs = append(s.reqs, req{method: env.Method, id: id, params: append(jsontext.Value(nil), env.Params...)})
	c.changed()
	var result any
	var rpcErr map[string]any
	switch env.Method {
	case wire.MethodCatalogPut:
		sum := sha256.Sum256(env.Params)
		result = wire.CatalogPutResult{CatalogHash: hex.EncodeToString(sum[:])}
	case wire.MethodExport:
		var p wire.ExportParams
		_ = jsonv2.Unmarshal(env.Params, &p)
		res := wire.ExportResult{Generation: c.gen, Accepted: []wire.SeqRange{}, Duplicates: []wire.SeqRange{}, Rejected: []wire.Rejection{}, Durability: "volatile"}
		for _, r := range p.Records {
			res.Accepted = append(res.Accepted, wire.SeqRange{r.Seq, r.Seq})
		}
		result = res
	case wire.MethodLogsAppend:
		var p wire.LogsAppendParams
		_ = jsonv2.Unmarshal(env.Params, &p)
		res := wire.LogsAppendResult{Generation: c.gen, Accepted: []wire.SeqRange{}, Duplicates: []wire.SeqRange{}, Rejected: []wire.Rejection{}, Durability: "volatile"}
		for i := range p.Records {
			seq := p.FirstSeq + uint64(i)
			if c.reject[seq] {
				res.Rejected = append(res.Rejected, wire.Rejection{Seq: seq, Reason: "invalid_record", Retryable: false})
				continue
			}
			res.Accepted = append(res.Accepted, wire.SeqRange{seq, seq})
		}
		result = res
	}
	if result == nil || id == "" {
		c.mu.Unlock()
		return
	}
	if c.busyOnce[s.profile] && env.Method != wire.MethodCatalogPut {
		delete(c.busyOnce, s.profile)
		rpcErr = map[string]any{"code": int(cssa.CodeBusy), "message": "busy", "data": wire.ErrorData{Reason: "busy", RetryAfterMs: 100}}
	}
	var out []byte
	if rpcErr != nil {
		out, _ = jsonv2.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "error": rpcErr})
	} else {
		out, _ = jsonv2.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
	}
	if (c.hold[s.profile] && env.Method != wire.MethodCatalogPut) || (c.holdCat[s.profile] && env.Method == wire.MethodCatalogPut) {
		c.held = append(c.held, held{s: s, id: id, reply: out})
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	_ = s.write(out)
}

// setHold holds, or stops holding, the replies of a profile's requests.
func (c *collector) setHold(profile string, on bool) {
	c.mu.Lock()
	c.hold[profile] = on
	c.mu.Unlock()
}

// setHoldCatalog holds, or stops holding, the replies of a profile's
// cssa.catalog.put requests.
func (c *collector) setHoldCatalog(profile string, on bool) {
	c.mu.Lock()
	c.holdCat[profile] = on
	c.mu.Unlock()
}

// setRefuse makes every dial fail, or succeed again.
func (c *collector) setRefuse(on bool) {
	c.mu.Lock()
	c.refuse = on
	c.mu.Unlock()
}

// release writes up to n held replies of profile, oldest first (n < 0: all).
func (c *collector) release(profile string, n int) {
	c.mu.Lock()
	var out, keep []held
	for _, h := range c.held {
		if h.s.profile == profile && n != 0 {
			out = append(out, h)
			n--
			continue
		}
		keep = append(keep, h)
	}
	c.held = keep
	c.mu.Unlock()
	for _, h := range out {
		_ = h.s.write(h.reply)
	}
}

// kill closes every session of profile from the collector's side.
func (c *collector) kill(profile string) {
	c.mu.Lock()
	var ss []*session
	for _, s := range c.sessions {
		if s.profile == profile && s.nc != nil {
			ss = append(ss, s)
			s.killed = true
		}
	}
	var keep []held
	for _, h := range c.held {
		if h.s.profile != profile {
			keep = append(keep, h)
		}
	}
	c.held = keep
	c.mu.Unlock()
	for _, s := range ss {
		_ = s.nc.Close()
	}
}

// requests returns every request of method on profile's sessions, in order.
func (c *collector) requests(profile, method string) []req {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []req
	for _, s := range c.sessions {
		if s.profile != profile {
			continue
		}
		for _, r := range s.reqs {
			if r.method == method {
				out = append(out, r)
			}
		}
	}
	return out
}

func (c *collector) sessionCount(profile string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, s := range c.sessions {
		if s.profile == profile {
			n++
		}
	}
	return n
}

// waitFor waits until cond holds over the collector's state.
func (c *collector) waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.After(guard)
	for {
		c.mu.Lock()
		ch := c.ch
		c.mu.Unlock()
		if cond() {
			return
		}
		select {
		case <-ch:
		case <-deadline:
			t.Fatalf("FAIL timed out waiting for %s", what)
		}
	}
}

func decodeExports(t *testing.T, rs []req) []wire.ExportParams {
	t.Helper()
	out := make([]wire.ExportParams, 0, len(rs))
	for _, r := range rs {
		var p wire.ExportParams
		if err := jsonv2.Unmarshal(r.params, &p, jsonv2.RejectUnknownMembers(true)); err != nil {
			t.Fatalf("decode export: %v", err)
		}
		out = append(out, p)
	}
	return out
}

func decodeAppends(t *testing.T, rs []req) []wire.LogsAppendParams {
	t.Helper()
	out := make([]wire.LogsAppendParams, 0, len(rs))
	for _, r := range rs {
		var p wire.LogsAppendParams
		if err := jsonv2.Unmarshal(r.params, &p, jsonv2.RejectUnknownMembers(true)); err != nil {
			t.Fatalf("decode append: %v", err)
		}
		out = append(out, p)
	}
	return out
}

// memSink records what the engine hands it.
type memSink struct {
	mu     sync.Mutex
	recs   []cssa.Record
	closed bool
}

func (s *memSink) Name() string { return "mem" }

func (s *memSink) Write(_ context.Context, rs []cssa.Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recs = append(s.recs, rs...)
	return nil
}

func (s *memSink) Close(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

func (s *memSink) bodies() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, r := range s.recs {
		if r.Log != nil {
			out = append(out, r.Log.Body)
		}
	}
	return out
}

// rig is one engine with an exporter attached to a fake collector.
type rig struct {
	t    *testing.T
	fc   *fakeClock
	e    *cssa.Engine
	x    *Exporter
	col  *collector
	tr   *tracer
	sink *memSink
	stop context.CancelFunc
	done chan struct{}
}

type rigOptions struct {
	key      []byte // the collector's key for the credential; nil = the exporter's
	logs     bool
	interval time.Duration
	limits   map[string]wire.Limits
	noStart  bool
	// floor, when set, is the log session's InitialFloor (0047 LV1: the
	// configured floor); INFO otherwise.
	floor *slog.Level
}

func credential(t *testing.T, key []byte) cssa.Credential {
	t.Helper()
	c, err := cssa.ParseCredential(testCredID + "." + base64.RawURLEncoding.EncodeToString(key))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func newRig(t *testing.T, o rigOptions) *rig {
	t.Helper()
	fc := newFakeClock()
	sink := &memSink{}
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Clock: fc, CloseTimeout: 3 * time.Second, Sinks: []cssa.Sink{sink}})
	if err != nil {
		t.Fatal(err)
	}
	key := testKey(0x10)
	colKey := key
	if o.key != nil {
		colKey = o.key
	}
	col := newCollector(t, colKey)
	for p, l := range o.limits {
		col.limits[p] = l
	}
	opts := &cssa.ExporterOptions{Endpoint: "test-endpoint", Credential: credential(t, key), ExpectedInterval: o.interval}
	if o.logs {
		opts.Logs = &cssa.LogExportOptions{InitialFloor: slog.LevelInfo}
		if o.floor != nil {
			opts.Logs.InitialFloor = *o.floor
		}
	}
	x, err := build(e, opts)
	if err != nil {
		t.Fatal(err)
	}
	tr := newTracer()
	x.dial, x.trace = col.dial, tr.record
	if err := x.attach(); err != nil { // as New does: the policy event registered, then attached (row P13)
		t.Fatal(err)
	}
	if err := e.Register(context.Background(), cssa.Catalog{Descriptors: []cssa.Descriptor{
		{ID: "svc.requests", Name: "svc.requests", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true, Dimensions: []cssa.Dimension{{Name: "tool"}}},
		{ID: "svc.depth", Name: "svc.depth", Instrument: "gauge", Unit: "1", ValueType: "int"},
	}}); err != nil {
		t.Fatal(err)
	}
	r := &rig{t: t, fc: fc, e: e, x: x, col: col, tr: tr, sink: sink, done: make(chan struct{})}
	if !o.noStart {
		r.start()
	}
	t.Cleanup(r.close)
	return r
}

func (r *rig) start() {
	ctx, cancel := context.WithCancel(context.Background())
	r.stop = cancel
	go func() { defer close(r.done); _ = r.e.Run(ctx) }()
}

func (r *rig) close() {
	r.col.mu.Lock()
	r.col.hold = map[string]bool{}
	r.col.holdCat = map[string]bool{}
	r.col.mu.Unlock()
	r.col.release(wire.ProfileDefault, -1)
	r.col.release(wire.ProfileLogs, -1)
	if r.stop != nil {
		r.stop()
		<-r.done
	} else {
		_ = r.e.Close()
	}
}

// connected waits for a lane's session.
func (r *rig) connected(profile string, from int) int {
	r.t.Helper()
	return r.tr.wait(r.t, from, profile+" connected", func(e event) bool { return e.profile == profile && e.name == "connected" })
}

// settle makes the lane run one pass at the clock's current time and waits
// for it to finish: everything due by now is done.
func (r *rig) settle(profile string) {
	r.t.Helper()
	l := r.x.def
	if profile == wire.ProfileLogs {
		l = r.x.logs
	}
	now := r.fc.Now()
	m := r.tr.mark()
	l.signal()
	r.tr.wait(r.t, m, profile+" settled", func(e event) bool { return e.profile == profile && e.name == "wait" && !e.now.Before(now) })
}

func (r *rig) lane(profile string) *lane {
	if profile == wire.ProfileLogs {
		return r.x.logs
	}
	return r.x.def
}

// empty waits until a lane's queue and outbox are empty: every record taken
// has been acknowledged.
func (r *rig) empty(profile string) {
	r.t.Helper()
	r.until(profile, "empty", func(l *lane) bool { return len(l.queue) == 0 && len(l.outbox) == 0 })
}

// until waits until pred holds over a lane's state, read under its lock.
func (r *rig) until(profile, what string, pred func(*lane) bool) {
	r.t.Helper()
	l := r.lane(profile)
	deadline := time.Now().Add(guard)
	for {
		m := r.tr.mark()
		l.mu.Lock()
		done := pred(l)
		l.mu.Unlock()
		if done {
			return
		}
		if time.Now().After(deadline) {
			r.t.Fatalf("FAIL timed out waiting for %s %s", profile, what)
		}
		r.tr.wait(r.t, m, profile+" "+what, func(e event) bool { return e.profile == profile })
	}
}

// lost kills a profile's sessions at the collector and waits until the lane
// has seen the loss, and until onLost's own wake, which it traces after
// "lost", is traced too: the reader's goroutine sends it, so without this wait
// it could be traced after a later passesWhileIdle's mark and counted there
// as a wake besides the test's own (0056 deviation 16, pass 5).
func (r *rig) lost(profile string) {
	r.t.Helper()
	m := r.tr.mark()
	r.col.kill(profile)
	i := r.tr.wait(r.t, m, profile+" lost", func(e event) bool { return e.profile == profile && e.name == "lost" })
	r.tr.wait(r.t, i+1, profile+" lost's wake", func(e event) bool { return e.profile == profile && e.name == "wake" })
}

// advance moves the clock and settles both lanes.
func (r *rig) advance(d time.Duration) {
	r.t.Helper()
	r.fc.Advance(d)
	r.settle(wire.ProfileDefault)
	if r.x.logs != nil {
		r.settle(wire.ProfileLogs)
	}
}

func (r *rig) emit(rec cssa.Record) {
	r.t.Helper()
	if err := r.e.Emit(context.Background(), rec); err != nil {
		r.t.Fatalf("emit: %v", err)
	}
}

func logRec(sev int, body string) cssa.Record {
	return cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindLog,
		Log: &cssa.LogBody{SeverityNumber: sev, SeverityText: cssa.SeverityText(sev), Body: body}}
}

func sumRec(v int64, attrs ...cssa.Attribute) cssa.Record {
	return cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.requests", StartTime: t0, Sum: &cssa.SumPoint{Value: cssa.IntNum(v)}, Attributes: attrs}}
}

func gaugeRec(v int64) cssa.Record {
	n := cssa.IntNum(v)
	return cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.depth", Gauge: &cssa.GaugePoint{Value: &n}}}
}

func seqsOf(p wire.ExportParams) []uint64 {
	out := make([]uint64, 0, len(p.Records))
	for _, r := range p.Records {
		out = append(out, r.Seq)
	}
	return out
}
