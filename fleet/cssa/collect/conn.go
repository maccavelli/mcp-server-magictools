package collect

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// Why a connection closed, for diagnostics and the onClose seam.
const (
	reasonRefusal    = "refusal"    // a refusal reply was sent (3002, 3001)
	reasonHandshake  = "handshake"  // the handshake closed with no response
	reasonRead       = "read"       // a read failed: EOF, a deadline, a ceiling
	reasonMalformed  = "malformed"  // a post-auth frame broke the profile (W1, W2)
	reasonWrite      = "write"      // a write failed
	reasonSuperseded = "superseded" // newest-wins (rows A10, W6)
	reasonRevoked    = "revoked"    // the credential was revoked (row A7)
	reasonShutdown   = "shutdown"   // the collector shut down
	reasonIdle       = "idle"       // a reader or control session sent nothing for its idle limit (rows A39, A40)
)

// jsonrpcVersion is JSON-RPC 2.0's version member.
const jsonrpcVersion = "2.0"

// conn is one connection: the A.9 handshake, then one session.
type conn struct {
	c       *Collector
	nc      net.Conn
	ln      *ipc.Listener
	codec   *frame.Codec
	at      time.Time // the slot: A.6's timers start here (A.9 step 0)
	peerPID int
	sess    *session // set by authorize, in this connection's goroutine

	wmu       sync.Mutex
	closeOnce sync.Once
	reason    atomic.Pointer[string]
	// ready is closed once the auth result is written and the codec is
	// authenticated, or the connection closed: a session's cssa.closing never
	// precedes its auth result, nor races the codec's switch.
	ready     chan struct{}
	readyOnce sync.Once
	// done is closed when the connection closes.
	done chan struct{}
	// idle is a reader or control session's idle timer on the engine's
	// clock, made by authorize before the auth result is written, idleAfter
	// its limit (readerIdle, controlIdle), and lastFrame the engine-clock
	// time of its last frame, in Unix nanoseconds (rows A39, A40).
	idle      cssa.Timer
	idleAfter time.Duration
	lastFrame atomic.Int64
	// subs is a reader session's subscriptions (rows P5, P7).
	subs subs
	// relays are a producer log session's cssa.logs.setLevel requests in
	// flight (0047 row LP2).
	relays relays
}

func (cn *conn) markReady() { cn.readyOnce.Do(func() { close(cn.ready) }) }

// closedBy is why the connection closed, or "" while it is open.
func (cn *conn) closedBy() string {
	if r := cn.reason.Load(); r != nil {
		return *r
	}
	return ""
}

func (c *Collector) newConn(nc net.Conn, ln *ipc.Listener) *conn {
	cn := &conn{c: c, nc: nc, ln: ln, codec: ln.NewCodec(), at: time.Now(), ready: make(chan struct{}), done: make(chan struct{})}
	if p, ok := ipc.PeerOf(nc); ok {
		cn.peerPID = p.PID
		if !p.AcceptedAt.IsZero() {
			cn.at = p.AcceptedAt
		}
		if c.onSlot != nil {
			c.onSlot(p)
		}
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		discard(nc.Close())
		return nil
	}
	c.conns[cn] = struct{}{}
	c.connWG.Add(1)
	c.mu.Unlock()
	return cn
}

// close closes the connection once, recording why.
func (cn *conn) close(reason string) {
	cn.closeOnce.Do(func() {
		cn.reason.Store(&reason)
		discard(cn.nc.Close())
		close(cn.done)
		cn.markReady()
		if cn.c.onClose != nil {
			cn.c.onClose(reason)
		}
	})
}

// closeWith sends a session cssa.closing with reason, after its auth result,
// then closes (A.9 step 6); a connection still in its handshake is closed
// with no notification. It is called from other connections' goroutines
// (newest-wins), Revoke and Shutdown, never from the connection's own.
func (cn *conn) closeWith(reason string) {
	if cn.sess != nil {
		<-cn.ready
		cn.notify(wire.MethodClosing, wire.ClosingParams{Reason: reason})
	}
	cn.close(reason)
}

// closeAll is closeWith for every connection at once, each on its own
// goroutine (row A38): it waits until every one is done or ctx ends, then
// closes the rest at once, with no cssa.closing and the same reason, and
// returns ctx's error. A slow peer's write, bounded by writeDeadline, delays
// no other connection and outlasts no caller's context.
func closeAll(ctx context.Context, conns []*conn, reason string) error {
	done := make(chan struct{}, len(conns))
	for _, cn := range conns {
		go func() {
			cn.closeWith(reason)
			done <- struct{}{}
		}()
	}
	for range conns {
		select {
		case <-done:
		case <-ctx.Done():
			for _, cn := range conns {
				cn.close(reason)
			}
			return ctx.Err()
		}
	}
	return nil
}

// watchIdle closes a reader or control session whose last frame is its idle
// limit old on the engine's clock (readerIdle, row A39; controlIdle, row
// A40): it is sent cssa.closing with reason idle and closed, so its slot is
// freed (record pass 35). It ends when the connection closes.
func (cn *conn) watchIdle() {
	defer cn.c.connWG.Done()
	t := cn.idle
	defer t.Stop()
	for {
		select {
		case <-cn.done:
			return
		case <-t.C():
		}
		idle := cn.c.now().Sub(time.Unix(0, cn.lastFrame.Load()))
		if idle >= cn.idleAfter {
			// cssa.closing idle, then the close (record pass 35).
			cn.closeWith(reasonIdle)
		} else {
			t.Reset(cn.idleAfter - idle)
		}
		closed := cn.closedBy() == reasonIdle
		if cn.c.idleChecked != nil {
			cn.c.idleChecked(closed)
		}
		if closed {
			return
		}
	}
}

func (cn *conn) serve() {
	defer cn.c.connWG.Done()
	defer func() {
		cn.close(reasonRead)
		cn.c.mu.Lock()
		delete(cn.c.conns, cn)
		if s := cn.sess; s != nil {
			delete(s.cred.sessions, s)
		}
		cn.c.mu.Unlock()
		if cn.c.onEnd != nil {
			cn.c.onEnd()
		}
	}()
	if !cn.handshake() {
		if cn.idle != nil {
			cn.idle.Stop()
		}
		return
	}
	cn.ln.Release(cn.nc)
	cn.codec.SetAuthenticated(true)
	// Only now may another goroutine's cssa.closing use the codec: after the
	// auth result and the authenticated ceiling (found by the race repeat).
	cn.markReady()
	if cn.idle != nil {
		// A reader's or control session's idle watch (rows A39, A40); this
		// goroutine's own count keeps connWG above zero for the Add.
		cn.c.connWG.Add(1)
		go cn.watchIdle()
	}
	if err := cn.nc.SetReadDeadline(time.Time{}); err != nil {
		return
	}
	// 0047 row LP3: on a producer's log session the host's open hook runs
	// first. Until it returns, responses (which the hook may wait for) are
	// routed as they arrive and requests are held, in order, for the hook's
	// queue, which serves them once the hook has returned.
	q := cn.startOpenHook()
	for {
		body, err := readFrame(cn.codec, cn.nc)
		if err != nil {
			cn.close(reasonRead)
			return
		}
		cn.lastFrame.Store(cn.c.now().UnixNano())
		cn.c.tap.frame("in", cn.sess.id, body)
		if isResponse, open := cn.response(body); isResponse {
			if !open {
				return
			}
			continue
		}
		if q != nil && q.hold(body) {
			continue
		}
		if !cn.handle(body) {
			return
		}
	}
}

// readFrame reads one frame through the connection's codec: the ceiling is
// checked on the length prefix before the body is allocated or read (row
// W1).
func readFrame(codec *frame.Codec, r io.Reader) ([]byte, error) {
	return codec.Read(r)
}

// handshake runs A.9 through fleet/internal/handshake's Machine with the
// collector's lookup and, for this connection, its Authorize.
func (cn *conn) handshake() bool {
	p := cn.c.proto
	p.Authorize = func(ac handshake.AuthContext) (handshake.Admission, error) { return cn.c.authorize(cn, ac) }
	m := handshake.NewMachine(p, cn.c.lookupGrant, nil)
	m.Accept(cn.at)
	for replies := 0; replies < 2; {
		body, err := cn.codec.Read(cn.nc)
		if err != nil {
			cn.close(reasonRead)
			return false
		}
		cn.c.tap.frame("in", "", body)
		reply, closeConn, err := m.Frame(time.Now(), body)
		if reply != nil {
			if !cn.write(reply) {
				return false
			}
		}
		if closeConn || err != nil || reply == nil {
			if reply != nil {
				cn.close(reasonRefusal)
			} else {
				cn.close(reasonHandshake)
			}
			return false
		}
		replies++
		if err := cn.nc.SetReadDeadline(cn.at.Add(handshakeTimer)); err != nil {
			cn.close(reasonRead)
			return false
		}
	}
	return cn.sess != nil
}

// write sends one frame under the write lock, bounded by the write deadline.
func (cn *conn) write(b []byte) bool {
	cn.wmu.Lock()
	defer cn.wmu.Unlock()
	if err := cn.nc.SetWriteDeadline(time.Now().Add(writeDeadline)); err != nil {
		cn.close(reasonWrite)
		return false
	}
	if err := cn.codec.Write(cn.nc, b); err != nil {
		cn.close(reasonWrite)
		return false
	}
	id := ""
	if cn.sess != nil {
		id = cn.sess.id
	}
	cn.c.tap.frame("out", id, b)
	return true
}

// notify sends a collector notification (cssa.closing).
func (cn *conn) notify(method string, params any) {
	body, err := jsonv2.Marshal(struct {
		JSONRPC string `json:"jsonrpc"`
		Method  string `json:"method"`
		Params  any    `json:"params"`
	}{jsonrpcVersion, method, params})
	if err != nil {
		return
	}
	cn.write(body)
}

// rpcError is a JSON-RPC error object (A.5 for CSSA's codes).
type rpcError struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    jsontext.Value `json:"data,omitzero"`
}

// reply sends a response to id: result, or the error.
func (cn *conn) reply(id jsontext.Value, result any, e *rpcError) bool {
	if len(id) == 0 {
		id = jsontext.Value("null")
	}
	out := struct {
		JSONRPC string         `json:"jsonrpc"`
		ID      jsontext.Value `json:"id"`
		Result  any            `json:"result,omitzero"`
		Error   *rpcError      `json:"error,omitzero"`
	}{JSONRPC: jsonrpcVersion, ID: id}
	if e != nil {
		out.Error = e
	} else {
		out.Result = result
	}
	body, err := jsonv2.Marshal(out)
	if err != nil {
		cn.close(reasonWrite)
		return false
	}
	return cn.write(body)
}

// request is one post-authentication frame, parsed (section 6's profile).
type request struct {
	id     jsontext.Value // nil for a notification
	method string
	params jsontext.Value
}

// Outcomes of parseRequest.
var (
	errMalformed = errors.New("collect: malformed frame")    // closes (W1)
	errBatch     = errors.New("collect: batch")              // -32600, then a close (W2)
	errBadID     = errors.New("collect: invalid request id") // -32600 (W4)
)

// parseRequest is section 6's profile over one post-authentication frame
// (rows W1, W2, W4): encoding/json/v2's rules (a duplicate member name or
// invalid UTF-8 refused), the nesting pre-scan of 32, an envelope of jsonrpc
// "2.0", a method, object params and an optional id, and no other member. A
// batch is errBatch; an id that is not a string of 1 to 64 bytes is errBadID;
// anything else malformed is errMalformed.
func parseRequest(body []byte) (request, error) {
	if trimmed := bytes.TrimLeft(body, " \t\r\n"); len(trimmed) > 0 && trimmed[0] == '[' {
		if depthOK(body) {
			return request{}, errBatch
		}
		return request{}, errMalformed
	}
	if !depthOK(body) {
		return request{}, errMalformed
	}
	dec := jsontext.NewDecoder(bytes.NewReader(body))
	tok, err := dec.ReadToken()
	if err != nil || tok.Kind() != jsontext.KindBeginObject {
		return request{}, errMalformed
	}
	var req request
	var version string
	badID := false
	for dec.PeekKind() != jsontext.KindEndObject {
		key, err := dec.ReadToken()
		if err != nil {
			return request{}, errMalformed
		}
		name := key.String()
		val, err := dec.ReadValue()
		if err != nil {
			return request{}, errMalformed
		}
		switch name {
		case memberJSONRPC:
			if jsonv2.Unmarshal(val, &version) != nil {
				return request{}, errMalformed
			}
		case "id":
			var id string
			if val.Kind() != '"' || jsonv2.Unmarshal(val, &id) != nil || id == "" || len(id) > 64 {
				badID = true
			}
			req.id = append(jsontext.Value(nil), val...)
		case "method":
			if val.Kind() != '"' || jsonv2.Unmarshal(val, &req.method) != nil {
				return request{}, errMalformed
			}
		case "params":
			if val.Kind() != jsontext.KindBeginObject {
				return request{}, errMalformed
			}
			req.params = append(jsontext.Value(nil), val...)
		default:
			return request{}, errMalformed
		}
	}
	if _, err := dec.ReadToken(); err != nil {
		return request{}, errMalformed
	}
	if _, err := dec.ReadToken(); !errors.Is(err, io.EOF) {
		return request{}, errMalformed
	}
	if version != jsonrpcVersion || req.method == "" {
		return request{}, errMalformed
	}
	if badID {
		return request{}, errBadID
	}
	if req.params == nil {
		req.params = jsontext.Value("{}")
	}
	return req, nil
}

// depthOK is the nesting pre-scan (row W1): the document tokenizes under
// encoding/json/v2's rules and nests at most 32 deep.
func depthOK(body []byte) bool {
	dec := jsontext.NewDecoder(bytes.NewReader(body))
	depth := 0
	for {
		tok, err := dec.ReadToken()
		if errors.Is(err, io.EOF) {
			return depth == 0
		}
		if err != nil {
			return false
		}
		switch tok.Kind() {
		case jsontext.KindBeginObject, jsontext.KindBeginArray:
			depth++
			if depth > maxDepth {
				return false
			}
		case jsontext.KindEndObject, jsontext.KindEndArray:
			depth--
		}
	}
}

// decodeParams decodes params strictly into v: an unknown member closes the
// connection before the method runs (row W1).
func decodeParams(params jsontext.Value, v any) error {
	return jsonv2.Unmarshal(params, v, jsonv2.RejectUnknownMembers(true))
}
