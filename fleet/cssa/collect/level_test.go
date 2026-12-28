package collect

import (
	"context"
	jsonv2 "encoding/json/v2"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// levelGuard bounds a wait so a hang fails instead of stalling; it never
// decides an outcome.
const levelGuard = 20 * time.Second

func intp(n int) *int { return &n }

// controlParams is a dial request of A.1's form.
func controlParams() map[string]any {
	return map[string]any{"source": "srv", "reason": "debugging", "minSeverity": 5, "ttlSeconds": 600}
}

// closeReasons records every connection's close reason.
type closeReasons struct {
	mu  sync.Mutex
	got []string
}

func (c *closeReasons) add(r string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.got = append(c.got, r)
}

func (c *closeReasons) count(r string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, g := range c.got {
		if g == r {
			n++
		}
	}
	return n
}

// TestControlSetLevelDispatch is 0047 rows LP1 and U21: a control session's
// cssa.control.setLevel reaches the host function with the decoded params
// and returns its result; the function's error becomes a JSON-RPC error with
// its code; a log-role session's call is refused by role before the function
// runs; with no function supplied the call is 3010 and nothing reaches the
// host.
func TestControlSetLevelDispatch(t *testing.T) {
	t.Run("no function", func(t *testing.T) {
		r := newRig(t, nil)
		cl, _ := r.session(readerHello(r.control()))
		m, _, err := cl.call(wire.MethodControlSetLevel, controlParams())
		if err != nil || m.Error == nil || m.Error.Code != int(cssa.CodeUnavailable) {
			t.Errorf("FAIL with no host function: %+v %v, want error 3010", m, err)
		}
	})
	r := newRig(t, nil)
	var calls atomic.Int32
	var got ControlRequest
	var mu sync.Mutex
	var fail error
	r.c.SetControlFunc(func(_ context.Context, req ControlRequest) (wire.SetLevelResult, error) {
		calls.Add(1)
		mu.Lock()
		defer mu.Unlock()
		got = req
		if fail != nil {
			return wire.SetLevelResult{}, fail
		}
		return wire.SetLevelResult{AuditID: "0123456789abcdef0123456789abcdef", MinSeverity: 5, AdmissionFloor: 9,
			ExpiresAt: t0.Add(10 * time.Minute)}, nil
	})
	cl, ar := r.session(readerHello(r.control()))
	m, _, err := cl.call(wire.MethodControlSetLevel, controlParams())
	if err != nil || m.Error != nil {
		t.Fatalf("FAIL the dial: %+v %v", m, err)
	}
	var res wire.SetLevelResult
	if err := jsonv2.Unmarshal(m.Result, &res, jsonv2.RejectUnknownMembers(true)); err != nil || res.AuditID != "0123456789abcdef0123456789abcdef" ||
		res.MinSeverity != 5 || res.AdmissionFloor != 9 || !res.ExpiresAt.Equal(t0.Add(10*time.Minute)) {
		t.Errorf("FAIL the host's result was not returned: %s (%v)", m.Result, err)
	}
	mu.Lock()
	p := got.Params
	if p.Source != "srv" || p.Reason != "debugging" || p.MinSeverity == nil || *p.MinSeverity != 5 || p.TTLSeconds == nil ||
		*p.TTLSeconds != 600 || p.Restore != nil || got.SessionID != ar.SessionID {
		t.Errorf("FAIL the host got %+v (session %q), want the decoded params and session %q", p, got.SessionID, ar.SessionID)
	}
	mu.Unlock()
	for _, c := range []struct {
		err  error
		code int
		ms   int
	}{
		{&ControlError{Code: cssa.CodeConflict}, int(cssa.CodeConflict), 0},
		{&ControlError{Code: cssa.CodeInvalidRecord}, int(cssa.CodeInvalidRecord), 0},
		{&ControlError{Code: cssa.CodeBusy, RetryAfterMs: 250}, int(cssa.CodeBusy), 250},
		{errors.New("relay failed"), int(cssa.CodeUnavailable), 0},
	} {
		mu.Lock()
		fail = c.err
		mu.Unlock()
		m, _, err := cl.call(wire.MethodControlSetLevel, controlParams())
		var d wire.ErrorData
		if m.Error != nil {
			_ = jsonv2.Unmarshal(m.Error.Data, &d)
		}
		if err != nil || m.Error == nil || m.Error.Code != c.code || d.RetryAfterMs != c.ms || m.Result != nil {
			t.Errorf("FAIL the host's error %v: %+v (data %+v) %v, want error %d with retryAfterMs %d", c.err, m, d, err, c.code, c.ms)
		}
	}
	mu.Lock()
	fail = nil
	mu.Unlock()
	// A ttlSeconds that is not an integer: 3005, before the host (A.1).
	before := calls.Load()
	bad := controlParams()
	bad["ttlSeconds"] = 900.5
	if m, _, err := cl.call(wire.MethodControlSetLevel, bad); err != nil || m.Error == nil || m.Error.Code != int(cssa.CodeInvalidRecord) {
		t.Errorf("FAIL ttlSeconds 900.5: %+v %v, want error 3005", m, err)
	}
	// A log-role session: refused by role, the host never called.
	prod := r.producer("srv")
	logs, _ := r.session(producerHello(prod, wire.ProfileLogs, instA))
	if m, _, err := logs.call(wire.MethodControlSetLevel, controlParams()); err != nil || m.Error == nil || m.Error.Code != int(cssa.CodeForbidden) {
		t.Errorf("FAIL a log session's call: %+v %v, want error 3009", m, err)
	}
	if n := calls.Load(); n != before {
		t.Errorf("FAIL the host function ran %d more times for a refused or malformed call", n-before)
	}
}

// relayTimer reports whether the collector holds an active timer due exactly
// 5 s after now (0047 section 9's relay reply deadline, written here as a
// literal so a changed constant fails): the relay's deadline, armed before
// its request is written.
func relayTimer(fc *fakeClock) bool {
	fc.mu.Lock()
	defer fc.mu.Unlock()
	for _, t := range fc.timers {
		if t.active && t.at.Equal(fc.now.Add(5*time.Second)) {
			return true
		}
	}
	return false
}

// relayResult is one SetLevel's outcome.
type relayResult struct {
	rep LogsReply
	err error
}

// startRelay runs SetLevel on managed's log session in the background.
func startRelay(t *testing.T, r *rig, managed string, p wire.LogsSetLevelParams) chan relayResult {
	t.Helper()
	ls, ok := r.c.LogSession(managed)
	if !ok {
		t.Fatalf("FAIL no log session for %s", managed)
	}
	out := make(chan relayResult, 1)
	go func() {
		rep, err := ls.SetLevel(context.Background(), p)
		out <- relayResult{rep, err}
	}()
	return out
}

func waitRelay(t *testing.T, ch chan relayResult) relayResult {
	t.Helper()
	select {
	case res := <-ch:
		return res
	case <-time.After(levelGuard):
		t.Fatal("FAIL the relay never returned")
		return relayResult{}
	}
}

// readSetLevel reads the collector's cssa.logs.setLevel request on a
// producer's log session.
func readSetLevel(t *testing.T, cl *client) message {
	t.Helper()
	m, err := cl.read()
	if err != nil || m.Method != wire.MethodLogsSetLevel || len(m.ID) == 0 {
		t.Fatalf("FAIL want the collector's %s request, got %+v %v", wire.MethodLogsSetLevel, m, err)
	}
	return m
}

// TestLogSessionRelayDeadline is 0047 rows LP2 and V60's LP2 case: a reply
// before 5 s on the engine's clock is returned as received, result and error
// both when the producer sends both; no reply at 5 s fails the relay and
// closes that log session, once.
func TestLogSessionRelayDeadline(t *testing.T) {
	reasons := &closeReasons{}
	r := newRig(t, func(c *Collector) { c.onClose = reasons.add })
	prod := r.producer("srv")
	cl, _ := r.session(producerHello(prod, wire.ProfileLogs, instA))

	// A reply at 4 s is returned.
	ch := startRelay(t, r, "srv", wire.LogsSetLevelParams{MinSeverity: intp(5), TTLSeconds: intp(60)})
	req := readSetLevel(t, cl)
	if !relayTimer(r.fc) {
		t.Errorf("FAIL no relay deadline armed at 5 s")
	}
	var p wire.LogsSetLevelParams
	if err := jsonv2.Unmarshal(req.Params, &p, jsonv2.RejectUnknownMembers(true)); err != nil || p.MinSeverity == nil || *p.MinSeverity != 5 {
		t.Errorf("FAIL the request's params %s (%v)", req.Params, err)
	}
	r.fc.Advance(4 * time.Second)
	cl.sendJSON(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": wire.LogsSetLevelResult{MinSeverity: 5, AdmissionFloor: 5, ConfiguredSeverity: 9}})
	if res := waitRelay(t, ch); res.err != nil || len(res.rep.Result) == 0 || len(res.rep.Error) != 0 {
		t.Errorf("FAIL the reply at 4 s: %+v", res)
	}

	// Both members: the host gets both (V60's raw-reply case).
	ch = startRelay(t, r, "srv", wire.LogsSetLevelParams{Restore: new(true)})
	req = readSetLevel(t, cl)
	cl.sendJSON(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"minSeverity": 9},
		"error": map[string]any{"code": 3005, "message": "invalid_record"}})
	if res := waitRelay(t, ch); res.err != nil || len(res.rep.Result) == 0 || len(res.rep.Error) == 0 {
		t.Errorf("FAIL a reply with both members: %+v, want both", res)
	}
	if !cl.ping() {
		t.Errorf("FAIL the session closed after a reply with both members")
	}

	// No reply: at 5 s the relay fails and the session closes once.
	ch = startRelay(t, r, "srv", wire.LogsSetLevelParams{MinSeverity: intp(9)})
	readSetLevel(t, cl)
	if !relayTimer(r.fc) {
		t.Errorf("FAIL no relay deadline armed at 5 s")
	}
	r.fc.Advance(4999 * time.Millisecond)
	select {
	case res := <-ch:
		t.Errorf("FAIL the relay ended before its deadline: %+v", res)
	default:
	}
	r.fc.Advance(time.Millisecond)
	if res := waitRelay(t, ch); !errors.Is(res.err, ErrRelayFailed) {
		t.Errorf("FAIL no reply at 5 s: %+v, want ErrRelayFailed", res)
	}
	if n := reasons.count(reasonRelay); n != 1 {
		// Fatal: with the session left open, the read below would wait.
		t.Fatalf("FAIL the log session was closed %d times at its relay deadline, want once", n)
	}
	if !cl.closed() {
		t.Errorf("FAIL the log session is still open after its relay deadline")
	}
}

// relaysInFlight is the number of a log session's relays still in flight.
func relaysInFlight(ls *LogSession) int {
	r := &ls.cn.relays
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.waiting)
}

// TestLogSessionRelayCancelKeepsSession is 0047 rows LP2 and V60 when the
// caller's ctx ends first: SetLevel returns ctx's error and the session stays
// open; the producer's later reply is taken (not read as one naming no relay,
// which would close the session as malformed) and the relay leaves the
// in-flight set; with no reply at all, the relay's 5 s deadline on the
// engine's clock still closes the session, once.
func TestLogSessionRelayCancelKeepsSession(t *testing.T) {
	reasons := &closeReasons{}
	r := newRig(t, func(c *Collector) { c.onClose = reasons.add })
	prod := r.producer("srv")
	cl, _ := r.session(producerHello(prod, wire.ProfileLogs, instA))
	ls, ok := r.c.LogSession("srv")
	if !ok {
		t.Fatal("FAIL no log session for srv")
	}
	cancelled := func(p wire.LogsSetLevelParams) message {
		t.Helper()
		ctx, cancel := context.WithCancel(context.Background())
		out := make(chan relayResult, 1)
		go func() {
			rep, err := ls.SetLevel(ctx, p)
			out <- relayResult{rep, err}
		}()
		req := readSetLevel(t, cl)
		cancel()
		if res := waitRelay(t, out); !errors.Is(res.err, context.Canceled) {
			t.Fatalf("FAIL the cancelled relay returned %+v, want context.Canceled", res)
		}
		return req
	}

	// Cancelled, then the reply: the session stays open.
	req := cancelled(wire.LogsSetLevelParams{MinSeverity: intp(5), TTLSeconds: intp(60)})
	r.fc.Advance(4 * time.Second)
	cl.sendJSON(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": wire.LogsSetLevelResult{MinSeverity: 5, AdmissionFloor: 5, ConfiguredSeverity: 9}})
	if !cl.ping() {
		t.Fatalf("FAIL the session closed on a reply that came after its caller left (%d closed as malformed)", reasons.count(reasonMalformed))
	}
	if n := reasons.count(reasonMalformed); n != 0 {
		t.Errorf("FAIL the session was closed as malformed %d times", n)
	}
	if n := relaysInFlight(ls); n != 0 {
		t.Errorf("FAIL %d relays still in flight after the late reply, want 0", n)
	}

	// Cancelled, then no reply: at 5 s the session closes, once.
	cancelled(wire.LogsSetLevelParams{MinSeverity: intp(9)})
	if !relayTimer(r.fc) {
		t.Errorf("FAIL no relay deadline armed at 5 s after the caller left")
	}
	r.fc.Advance(4999 * time.Millisecond)
	if !cl.ping() {
		t.Fatalf("FAIL the session closed before the relay's deadline")
	}
	r.fc.Advance(time.Millisecond)
	select {
	case <-ls.cn.done:
	case <-time.After(levelGuard):
		t.Fatal("FAIL the session never closed at the relay's deadline")
	}
	if n := reasons.count(reasonRelay); n != 1 {
		t.Errorf("FAIL the log session was closed %d times at its relay deadline, want once", n)
	}
	if n := relaysInFlight(ls); n != 0 {
		t.Errorf("FAIL %d relays still in flight after the deadline, want 0", n)
	}
}

// TestLogSessionOpenHookRunsFirst is 0047 rows LP3 and U20: the hook runs
// before any other request on the session, one sent at the same instant
// included; whatever the hook returns, the session stays open and serves the
// next requests.
func TestLogSessionOpenHookRunsFirst(t *testing.T) {
	var hookDone atomic.Bool
	release := make(chan struct{})
	r := newRig(t, func(c *Collector) {
		c.SetLogSessionOpenHook(func(s *LogSession) error {
			<-release // the test's request is sent before the hook sends its own
			rep, err := s.SetLevel(context.Background(), wire.LogsSetLevelParams{MinSeverity: intp(9)})
			if err != nil || len(rep.Result) == 0 {
				return errors.New("the open send failed")
			}
			hookDone.Store(true)
			return errors.New("the host reports a failure of its own")
		})
	})
	prod := r.producer("srv")
	cl, _ := r.session(producerHello(prod, wire.ProfileLogs, instA))
	// A request at the same instant as the open, sent while the hook has not
	// yet sent its own: a collector that served it before the hook answers it
	// first, whatever the hook does later. Two more follow it, so all three
	// are held while the hook runs: they are served in the order sent.
	held := []string{"first", "second", "third"}
	for _, id := range held {
		cl.sendJSON(map[string]any{"jsonrpc": "2.0", "id": id, "method": wire.MethodSnapshotGet, "params": map[string]any{}})
	}
	close(release)
	m, err := cl.read()
	if err != nil || m.Method != wire.MethodLogsSetLevel {
		t.Fatalf("FAIL the first frame on the session is %+v (%v), want the hook's %s", m, err, wire.MethodLogsSetLevel)
	}
	if hookDone.Load() {
		t.Errorf("FAIL the hook finished before its reply")
	}
	cl.sendJSON(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": wire.LogsSetLevelResult{MinSeverity: 9, AdmissionFloor: 9, ConfiguredSeverity: 9}})
	m, err = cl.read()
	var id string
	if err == nil {
		_ = jsonv2.Unmarshal(m.ID, &id)
	}
	if err != nil || id != "first" || m.Error == nil {
		t.Fatalf("FAIL the first request's reply: %+v %v", m, err)
	}
	if !hookDone.Load() {
		t.Errorf("FAIL the first request was served before the hook returned")
	}
	for _, want := range held[1:] {
		m, err = cl.read()
		id = ""
		if err == nil {
			_ = jsonv2.Unmarshal(m.ID, &id)
		}
		if err != nil || id != want || m.Error == nil {
			t.Fatalf("FAIL a held request's reply is %q (%+v %v), want %q: held requests served out of order", id, m, err, want)
		}
	}
	if !cl.ping() {
		t.Errorf("FAIL the session closed after the hook returned an error")
	}
}

// TestCutoverState is 0047 rows LP4 and U37: per managed server, whether its
// current and its last instance opened a CSSA session, asserted apart.
func TestCutoverState(t *testing.T) {
	r := newRig(t, nil)
	check := func(what string, wantCurrent, wantLast bool) {
		t.Helper()
		if cur, last := r.c.Cutover("srv"); cur != wantCurrent || last != wantLast {
			t.Errorf("FAIL %s: current %v last %v, want %v %v", what, cur, last, wantCurrent, wantLast)
		}
	}
	check("before any instance", false, false)
	first := r.producer("srv")
	check("an instance with no session yet", false, false)
	r.session(producerHello(first, wire.ProfileDefault, instA))
	check("the instance opened a session", true, true)
	r.revoke(first.id)
	check("the instance ended", false, true)
	second := r.producer("srv")
	check("a new instance that opened none", false, true)
	r.revoke(second.id)
	check("that instance ended with no session", false, true)
	third := r.producer("srv")
	r.session(producerHello(third, wire.ProfileLogs, instB))
	check("a third instance opened a log session", true, true)
	if err := r.c.Restart(context.Background()); err != nil {
		t.Fatal(err)
	}
	check("after an in-process restart", true, true)
	if cur, last := r.c.Cutover("other"); cur || last {
		t.Errorf("FAIL a server never seen reports %v %v", cur, last)
	}
}

// TestControlClientSetLevel is 0047 row LP5: a client holding the control
// credential opens a control session and its SetLevel reaches LP1's
// function; a client holding a log-role (producer) credential is refused,
// and a reader's session may not call it.
func TestControlClientSetLevel(t *testing.T) {
	r := newRig(t, nil)
	var got atomic.Pointer[wire.SetLevelParams]
	r.c.SetControlFunc(func(_ context.Context, req ControlRequest) (wire.SetLevelResult, error) {
		got.Store(&req.Params)
		return wire.SetLevelResult{AuditID: "0123456789abcdef0123456789abcdef", MinSeverity: 5, AdmissionFloor: 5}, nil
	})
	asCred := func(c cred) cssa.Credential {
		t.Helper()
		cc, err := cssa.ParseCredential(c.id + "." + c.raw)
		if err != nil {
			t.Fatal(err)
		}
		return cc
	}
	ctx := context.Background()
	cc, err := DialControl(ctx, r.c.Endpoint(), asCred(r.control()))
	if err != nil {
		t.Fatalf("FAIL the control credential: %v", err)
	}
	t.Cleanup(func() { _ = cc.Close() })
	res, err := cc.SetLevel(ctx, wire.SetLevelParams{Source: "srv", Reason: "look", MinSeverity: intp(5), TTLSeconds: intp(900)})
	if err != nil || res.AuditID != "0123456789abcdef0123456789abcdef" || res.MinSeverity != 5 {
		t.Errorf("FAIL SetLevel: %+v %v", res, err)
	}
	if p := got.Load(); p == nil || p.Source != "srv" || p.MinSeverity == nil || *p.MinSeverity != 5 {
		t.Errorf("FAIL the host function got %+v", p)
	}
	if _, err := DialControl(ctx, r.c.Endpoint(), asCred(r.producer("srv"))); !errors.Is(err, ErrControlRefused) {
		t.Errorf("FAIL a log-role (producer) credential: %v, want ErrControlRefused", err)
	}
	rc, err := DialControl(ctx, r.c.Endpoint(), asCred(r.reader()))
	if err != nil {
		t.Fatalf("FAIL the reader credential's session: %v", err)
	}
	t.Cleanup(func() { _ = rc.Close() })
	var ce *ControlError
	if _, err := rc.SetLevel(ctx, wire.SetLevelParams{Source: "srv", Reason: "look", Restore: new(true)}); !errors.As(err, &ce) || ce.Code != cssa.CodeForbidden {
		t.Errorf("FAIL a reader session's SetLevel: %v, want 3009", err)
	}
}
