package collect

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"strconv"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// The collector-side plumbing of 0047's level dial (0047 PLAN LR4, rows LP1
// to LP5): the cssa.control.setLevel dispatch to a host function, the
// per-session cssa.logs.setLevel request with its 5 s deadline, the hook at
// log-session open, and each managed server's cut-over state. MagicTools'
// dial function, its table, the audit and the relay policy are the host's
// (0047 LV2); collect only carries the calls.

// relayDeadline is the relay reply deadline of 0047 section 9 (rows V34,
// LP2), on the engine's clock.
const relayDeadline = 5 * time.Second

// reasonRelay is why a log session closed at its relay deadline (row LP2).
const reasonRelay = "relay"

// memberJSONRPC is the JSON-RPC envelope's version member.
const memberJSONRPC = "jsonrpc"

// ControlRequest is one cssa.control.setLevel call as the host function gets
// it: the decoded params, and the control session's ID and peer PID (the
// PID is diagnostic, 0 when unknown).
type ControlRequest struct {
	Params    wire.SetLevelParams
	SessionID string
	PeerPID   int
}

// ControlFunc is the host's cssa.control.setLevel function (row LP1). Its
// result is the reply; an error is a JSON-RPC error: a *ControlError's code
// (with its retryAfterMs), a *cssa.Error's code, or 3010 for any other.
type ControlFunc func(ctx context.Context, req ControlRequest) (wire.SetLevelResult, error)

// ControlError is a ControlFunc's refusal, sent as an A.5 error: 3004, 3005
// or 3010, or 3001 with RetryAfterMs (0047 Appendix A.1).
type ControlError struct {
	Code         cssa.Code
	RetryAfterMs int
}

// Error names the code.
func (e *ControlError) Error() string {
	return "collect: cssa.control.setLevel refused with " + strconv.Itoa(int(e.Code)) + " " + wire.CodeName(e.Code)
}

// SetControlFunc sets the host function that answers cssa.control.setLevel
// on a control session (row LP1). Until one is set the call is answered 3010
// and nothing reaches the host (row U21).
func (c *Collector) SetControlFunc(f ControlFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.control = f
}

// controlError is the A.5 reply for a ControlFunc's error.
func controlError(err error) *rpcError {
	var ce *ControlError
	if errors.As(err, &ce) {
		data, merr := jsonv2.Marshal(wire.ErrorData{Reason: wire.CodeName(ce.Code), RetryAfterMs: ce.RetryAfterMs})
		if merr != nil {
			data = nil
		}
		return &rpcError{Code: int(ce.Code), Message: wire.CodeName(ce.Code), Data: data}
	}
	var e *cssa.Error
	if errors.As(err, &e) && wire.CodeName(e.Code) != "" {
		return cssaError(e.Code, "")
	}
	return cssaError(cssa.CodeUnavailable, "")
}

// controlSetLevel is cssa.control.setLevel on a control session, the role
// already checked (A.9 step 6): with no host function, 3010 (row U21); an
// unknown params member closes the connection (row W1); any other params
// that do not decode, such as a ttlSeconds that is not an integer, is 3005
// (0047 A.1); else the host function's result or error (row LP1).
func (cn *conn) controlSetLevel(req request) bool {
	cn.c.mu.Lock()
	f := cn.c.control
	cn.c.mu.Unlock()
	if f == nil {
		return cn.reply(req.id, nil, cssaError(cssa.CodeUnavailable, ""))
	}
	var p wire.SetLevelParams
	if err := decodeParams(req.params, &p); err != nil {
		if errors.Is(err, jsonv2.ErrUnknownName) {
			cn.close(reasonMalformed)
			return false
		}
		return cn.reply(req.id, nil, cssaError(cssa.CodeInvalidRecord, ""))
	}
	res, err := f(context.Background(), ControlRequest{Params: p, SessionID: cn.sess.id, PeerPID: cn.peerPID})
	if err != nil {
		return cn.reply(req.id, nil, controlError(err))
	}
	return cn.reply(req.id, res, nil)
}

// LogSession is a producer's live log session at the collector (rows LP2,
// LP3): the host relays a level to it and is given it at its open.
type LogSession struct {
	cn       *conn
	managed  string
	instance string
	id       string
}

// Managed is the session's managed server.
func (s *LogSession) Managed() string { return s.managed }

// InstanceID is the producer instance the session bound at hello.
func (s *LogSession) InstanceID() string { return s.instance }

// ID is the session's ID.
func (s *LogSession) ID() string { return s.id }

// LogsReply is a producer's reply to cssa.logs.setLevel as received: its
// result and error members raw, either, both or neither (0047 row V60: the
// classification is the host's, so collect keeps both).
type LogsReply struct {
	Result jsontext.Value
	Error  jsontext.Value
}

// ErrRelayFailed is a relay with no reply: the session ended, or the 5 s
// deadline passed and the session was closed (rows LP2, V24).
var ErrRelayFailed = errors.New("collect: the relay to the log session failed")

// relays is a log session's requests in flight, by the collector's id.
type relays struct {
	mu      sync.Mutex
	next    uint64
	waiting map[string]chan LogsReply
}

// SetLevel sends cssa.logs.setLevel with p on the log session and returns the
// producer's reply as received (row LP2). No reply within 5 s on the engine's
// clock closes the session, once, and is ErrRelayFailed; so is the session
// ending first. ctx ending first returns its error and leaves the session
// open: the request stays in flight until its reply, the 5 s deadline or the
// session's end, so a reply that arrives after the caller left is taken, not
// read as one that names no relay (0047 row V60: only W1 and that deadline
// close a log session). The deadline still closes the session when no reply
// comes.
func (s *LogSession) SetLevel(ctx context.Context, p wire.LogsSetLevelParams) (LogsReply, error) {
	cn := s.cn
	r := &cn.relays
	r.mu.Lock()
	r.next++
	id := "c" + strconv.FormatUint(r.next, 10)
	ch := make(chan LogsReply, 1)
	if r.waiting == nil {
		r.waiting = map[string]chan LogsReply{}
	}
	r.waiting[id] = ch
	r.mu.Unlock()
	body, err := jsonv2.Marshal(struct {
		JSONRPC string                  `json:"jsonrpc"`
		ID      string                  `json:"id"`
		Method  string                  `json:"method"`
		Params  wire.LogsSetLevelParams `json:"params"`
	}{jsonrpcVersion, id, wire.MethodLogsSetLevel, p})
	if err != nil {
		r.drop(id)
		return LogsReply{}, err
	}
	t := cn.c.clock.NewTimer(relayDeadline)
	if !cn.write(body) {
		t.Stop()
		r.drop(id)
		return LogsReply{}, ErrRelayFailed
	}
	select {
	case rep := <-ch:
		t.Stop()
		r.drop(id)
		return rep, nil
	case <-t.C():
		r.drop(id)
		cn.close(reasonRelay)
		return LogsReply{}, ErrRelayFailed
	case <-cn.done:
		t.Stop()
		r.drop(id)
		return LogsReply{}, ErrRelayFailed
	case <-ctx.Done():
		cn.keepRelay(id, ch, t)
		return LogsReply{}, ctx.Err()
	}
}

// drop removes the relay id from those in flight.
func (r *relays) drop(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.waiting, id)
}

// keepRelay keeps a relay in flight after its caller's ctx ended (0047 row
// V60): on its own goroutine, until the reply (taken and discarded), the
// relay's deadline t (the session closed, as row LP2 says) or the session's
// end, then removes it. Once the collector is shutting down, every session is
// closing, so the relay is removed at once.
func (cn *conn) keepRelay(id string, ch chan LogsReply, t cssa.Timer) {
	c := cn.c
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		t.Stop()
		cn.relays.drop(id)
		return
	}
	// Shutdown sets closed under c.mu before it waits on connWG, so this Add
	// precedes that Wait.
	c.connWG.Add(1)
	c.mu.Unlock()
	go func() {
		defer c.connWG.Done()
		select {
		case <-ch:
			t.Stop()
			cn.relays.drop(id)
		case <-t.C():
			cn.relays.drop(id)
			cn.close(reasonRelay)
		case <-cn.done:
			t.Stop()
			cn.relays.drop(id)
		}
	}()
}

// response routes a producer's response frame on its log session to the
// relay waiting for it. It reports false when body is not a response; a
// response that breaks the profile (W1) or names no relay in flight closes
// the connection, and handled reports whether the connection is still open.
func (cn *conn) response(body []byte) (isResponse, open bool) {
	s := cn.sess
	if s == nil || s.role != wire.RoleProducer || s.profile != wire.ProfileLogs {
		return false, true
	}
	id, rep, ok := parseResponse(body)
	if !ok {
		return false, true
	}
	r := &cn.relays
	r.mu.Lock()
	ch := r.waiting[id]
	delete(r.waiting, id)
	r.mu.Unlock()
	if ch == nil {
		cn.close(reasonMalformed)
		return true, false
	}
	ch <- rep
	return true, true
}

// parseResponse reads body as a JSON-RPC response under section 6's profile:
// an object of jsonrpc "2.0", a string id and optionally result and error,
// with no method and no other member, nesting at most 32 deep. ok is false
// for anything else, which the request path then judges.
func parseResponse(body []byte) (id string, rep LogsReply, ok bool) {
	if !depthOK(body) {
		return "", LogsReply{}, false
	}
	dec := jsontext.NewDecoder(bytes.NewReader(body))
	tok, err := dec.ReadToken()
	if err != nil || tok.Kind() != jsontext.KindBeginObject {
		return "", LogsReply{}, false
	}
	var version string
	hasID := false
	for dec.PeekKind() != jsontext.KindEndObject {
		key, err := dec.ReadToken()
		if err != nil {
			return "", LogsReply{}, false
		}
		name := key.String()
		val, err := dec.ReadValue()
		if err != nil {
			return "", LogsReply{}, false
		}
		switch name {
		case memberJSONRPC:
			if jsonv2.Unmarshal(val, &version) != nil {
				return "", LogsReply{}, false
			}
		case "id":
			if val.Kind() != '"' || jsonv2.Unmarshal(val, &id) != nil {
				return "", LogsReply{}, false
			}
			hasID = true
		case "result":
			rep.Result = append(jsontext.Value(nil), val...)
		case "error":
			rep.Error = append(jsontext.Value(nil), val...)
		default:
			return "", LogsReply{}, false
		}
	}
	if _, err := dec.ReadToken(); err != nil {
		return "", LogsReply{}, false
	}
	if _, err := dec.ReadToken(); !errors.Is(err, io.EOF) {
		return "", LogsReply{}, false
	}
	return id, rep, version == jsonrpcVersion && hasID
}

// LogSessionHook runs at each producer log session's open, before any request
// on that session is handled (row LP3). Whatever it returns, the session stays
// open and its requests are then served: the hook is the host's, and the host
// handles its own failure (0047 rows U20, V30).
type LogSessionHook func(s *LogSession) error

// SetLogSessionOpenHook sets the hook at log-session open (row LP3); nil
// removes it.
func (c *Collector) SetLogSessionOpenHook(h LogSessionHook) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.openHook = h
}

// hookQueue holds a log session's requests while its open hook runs (row
// LP3): the session's reader keeps reading, so the replies the hook waits
// for are routed, and the hook's goroutine serves the held requests, in
// order, once the hook has returned.
type hookQueue struct {
	mu      sync.Mutex
	holding bool
	held    [][]byte
}

// hold keeps body for the hook's goroutine while it still holds requests;
// false once the held requests are all served, so the reader handles body.
func (q *hookQueue) hold(body []byte) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if !q.holding {
		return false
	}
	q.held = append(q.held, body)
	return true
}

// next takes the oldest held request; when none is left it ends the holding,
// so later requests go to the reader, after every held one was served.
func (q *hookQueue) next() ([]byte, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.held) == 0 {
		q.holding = false
		return nil, false
	}
	body := q.held[0]
	q.held = q.held[1:]
	return body, true
}

// startOpenHook runs the open hook, if one is set, for a producer's log
// session, on its own goroutine, then serves the requests held meanwhile. It
// returns the queue, or nil when no hook runs.
func (cn *conn) startOpenHook() *hookQueue {
	s := cn.sess
	if s == nil || s.role != wire.RoleProducer || s.profile != wire.ProfileLogs {
		return nil
	}
	cn.c.mu.Lock()
	h := cn.c.openHook
	cn.c.mu.Unlock()
	if h == nil {
		return nil
	}
	q := &hookQueue{holding: true}
	ls := &LogSession{cn: cn, managed: s.cred.managed, instance: s.instance, id: s.id}
	cn.c.connWG.Add(1)
	go func() {
		defer cn.c.connWG.Done()
		if err := h(ls); err != nil {
			cn.c.log.Debug("cssa collect: log-session open hook", "managed", ls.managed, "err", err)
		}
		for {
			body, ok := q.next()
			if !ok {
				return
			}
			if !cn.handle(body) {
				// The connection closed; the rest are dropped with it.
				for {
					if _, more := q.next(); !more {
						return
					}
				}
			}
		}
	}()
	return q
}

// LogSession returns managed's live log session: that of its newest producer
// instance, when that instance has one open (row LP2).
func (c *Collector) LogSession(managed string) (*LogSession, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.cutover[managed]
	if st == nil {
		return nil, false
	}
	cr := c.creds[st.newest]
	if cr == nil || cr.revoked {
		return nil, false
	}
	s := cr.live(wire.ProfileLogs)
	if s == nil {
		return nil, false
	}
	return &LogSession{cn: s.conn, managed: managed, instance: s.instance, id: s.id}, true
}

// cutoverState is one managed server's cut-over state (row LP4): its newest
// producer credential (one per spawned instance), whether that instance has
// opened a CSSA session, and whether its last instance to open one did.
type cutoverState struct {
	newest  string
	current bool
	last    bool
}

// cutoverLocked is managed's cut-over state, made at its first need; c.mu is
// held.
func (c *Collector) cutoverLocked(managed string) *cutoverState {
	st := c.cutover[managed]
	if st == nil {
		st = &cutoverState{}
		c.cutover[managed] = st
	}
	return st
}

// Cutover reports, for managed, whether its current instance has opened a
// CSSA session and whether its last instance did (row LP4; 0047 U16). A new
// instance starts with current false and last kept; an instance's end keeps
// last; an in-process Restart keeps both (U37).
func (c *Collector) Cutover(managed string) (current, last bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.cutover[managed]
	if st == nil {
		return false, false
	}
	return st.current, st.last
}
