package export

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
)

// Frame sizes: A.6's 4 KiB pre-auth frame (A.9 step 0) and CSSA's 256 KiB
// wire frame (section 9, "Sizes").
const (
	preAuthFrame = 4 << 10
	cssaFrame    = 256 << 10
)

// jsonrpcVersion is JSON-RPC 2.0's version member.
const jsonrpcVersion = "2.0"

// handshakeDeadline bounds one dial and handshake, as A.6's 10 s handshake
// timer bounds it at the collector.
const handshakeDeadline = 10 * time.Second

// errTransport is a lost or broken connection: the outcome of every request
// in flight on it is unknown, so their batches replay (section 8).
var errTransport = errors.New("export: connection lost")

// errRefused is a handshake the exporter could not complete: a server proof
// that did not verify, a selection other than the offer (row A14), or a
// refusal. It never names the credential's secret (row A9).
var errRefused = errors.New("export: handshake refused")

// rpcError is a JSON-RPC error object from the collector (A.5).
type rpcError struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    jsontext.Value `json:"data,omitzero"`
}

func (e *rpcError) Error() string {
	return "export: collector error " + strconv.Itoa(e.Code) + " " + e.Message
}

// data decodes the error's A.5 data, or returns the zero value.
func (e *rpcError) data() wire.ErrorData {
	var d wire.ErrorData
	if len(e.Data) > 0 && jsonv2.Unmarshal(e.Data, &d) != nil {
		return wire.ErrorData{}
	}
	return d
}

type request struct {
	JSONRPC string `json:"jsonrpc"`
	ID      string `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type message struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      jsontext.Value `json:"id,omitzero"`
	Method  string         `json:"method,omitzero"`
	Params  jsontext.Value `json:"params,omitzero"`
	Result  jsontext.Value `json:"result,omitzero"`
	Error   *rpcError      `json:"error,omitzero"`
}

// reply is one response: its result or its error, or errTransport.
type reply struct {
	result jsontext.Value
	err    error
}

// conn is one authenticated session. Writes are serialised; one reader
// goroutine delivers responses and the collector's notifications.
type conn struct {
	nc     net.Conn
	codec  *frame.Codec
	limits wire.Limits

	wmu sync.Mutex

	mu      sync.Mutex
	nextID  uint64
	waiters map[string]func(reply)
	dead    bool
	done    chan struct{}
}

// write sends one frame under the write lock, bounded by a write deadline.
func (c *conn) write(body []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	discard(c.nc.SetWriteDeadline(time.Now().Add(handshakeDeadline)))
	if err := c.codec.Write(c.nc, body); err != nil {
		return errTransport
	}
	return nil
}

// send writes a request and calls onReply once with its outcome. A
// notification (onReply nil) has no id.
func (c *conn) send(method string, params any, onReply func(reply)) error {
	c.mu.Lock()
	if c.dead {
		c.mu.Unlock()
		return errTransport
	}
	id := ""
	if onReply != nil {
		c.nextID++
		id = strconv.FormatUint(c.nextID, 10)
		c.waiters[id] = onReply
	}
	c.mu.Unlock()
	body, err := jsonv2.Marshal(request{JSONRPC: jsonrpcVersion, ID: id, Method: method, Params: params})
	if err == nil {
		err = c.write(body)
	}
	if err != nil {
		c.mu.Lock()
		delete(c.waiters, id)
		c.mu.Unlock()
		c.close()
		return errTransport
	}
	return nil
}

func (c *conn) isDead() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.dead
}

// close ends the connection; every waiting request gets errTransport.
func (c *conn) close() {
	c.mu.Lock()
	if c.dead {
		c.mu.Unlock()
		return
	}
	c.dead = true
	waiters := c.waiters
	c.waiters = map[string]func(reply){}
	c.mu.Unlock()
	discard(c.nc.Close())
	for _, w := range waiters {
		w(reply{err: errTransport})
	}
}

// respond writes one response to the collector's request id: result, or an
// A.5 error with code (0047 LV1: cssa.logs.setLevel's reply).
func (c *conn) respond(id jsontext.Value, result any, code int) error {
	out := struct {
		JSONRPC string         `json:"jsonrpc"`
		ID      jsontext.Value `json:"id"`
		Result  any            `json:"result,omitzero"`
		Error   *rpcError      `json:"error,omitzero"`
	}{JSONRPC: jsonrpcVersion, ID: id}
	if code != 0 {
		data, err := jsonv2.Marshal(wire.ErrorData{Reason: wire.CodeName(cssa.Code(code))})
		if err != nil {
			return err
		}
		out.Error = &rpcError{Code: code, Message: wire.CodeName(cssa.Code(code)), Data: data}
	} else {
		out.Result = result
	}
	body, err := jsonv2.Marshal(out)
	if err != nil {
		return err
	}
	return c.write(body)
}

// readLoop delivers responses to their waiters, notifications to onNote and
// the collector's requests to onRequest (0047 LV1: cssa.logs.setLevel), until
// the connection ends; then onLost runs once. onRequest returns false to close
// the connection.
func (c *conn) readLoop(onNote func(method string, params jsontext.Value), onRequest func(id jsontext.Value, method string, params jsontext.Value) bool, onLost func()) {
	defer close(c.done)
	defer onLost()
	defer c.close()
	for {
		discard(c.nc.SetReadDeadline(time.Time{}))
		body, err := c.codec.Read(c.nc)
		if err != nil {
			return
		}
		var m message
		if jsonv2.Unmarshal(body, &m) != nil {
			return
		}
		if len(m.ID) == 0 {
			if m.Method == "" {
				return
			}
			onNote(m.Method, m.Params)
			continue
		}
		if m.Method != "" {
			// A collector request: 0047's cssa.logs.setLevel on the log
			// session; any other closes the session.
			if !onRequest(m.ID, m.Method, m.Params) {
				return
			}
			continue
		}
		var id string
		if jsonv2.Unmarshal(m.ID, &id) != nil {
			return
		}
		c.mu.Lock()
		w := c.waiters[id]
		delete(c.waiters, id)
		c.mu.Unlock()
		if w == nil {
			return
		}
		if m.Error != nil {
			w(reply{err: m.Error})
			continue
		}
		w(reply{result: m.Result})
	}
}

// helloSpec is what one session's hello offers.
type helloSpec struct {
	profile    string
	credential string
	key        []byte
	schemaHash string
	instanceID string
	interval   int
}

// roundTrip sends one pre-auth request and reads its reply.
func roundTrip(nc net.Conn, codec *frame.Codec, id, method string, params any, out any) error {
	body, err := jsonv2.Marshal(request{JSONRPC: jsonrpcVersion, ID: id, Method: method, Params: params})
	if err != nil {
		return err
	}
	if err := codec.Write(nc, body); err != nil {
		return errTransport
	}
	raw, err := codec.Read(nc)
	if err != nil {
		return errTransport
	}
	var m message
	if jsonv2.Unmarshal(raw, &m) != nil {
		return errTransport
	}
	var got string
	if jsonv2.Unmarshal(m.ID, &got) != nil || got != id {
		return errTransport
	}
	if m.Error != nil {
		return m.Error
	}
	return jsonv2.Unmarshal(m.Result, out, jsonv2.RejectUnknownMembers(true))
}

// authenticate runs A.9 as the client on nc: hello, the selection and the
// server proof checked before auth is sent (A.9 step 3; row A14), then auth.
func authenticate(ctx context.Context, nc net.Conn, proto handshake.Protocol, h helloSpec) (*conn, wire.AuthResult, error) {
	stop := context.AfterFunc(ctx, func() { discard(nc.Close()) })
	defer stop()
	discard(nc.SetDeadline(time.Now().Add(handshakeDeadline)))
	pre, err := frame.New(frame.Ceilings{PreAuth: preAuthFrame, Authed: cssaFrame})
	if err != nil {
		return nil, wire.AuthResult{}, err
	}
	nonce := make([]byte, 32)
	_, _ = rand.Read(nonce)
	hello := handshake.Hello{Protocols: []string{wire.Protocol}, Profiles: []string{h.profile},
		Encodings: []string{wire.EncodingIdentity}, GrantID: h.credential, ClientNonce: hex.EncodeToString(nonce),
		Ext: wire.HelloExt{SchemaHash: h.schemaHash, InstanceID: h.instanceID, Interval: h.interval}}
	params := wire.HelloParams{Protocols: hello.Protocols, Profiles: hello.Profiles, Encodings: hello.Encodings,
		CredentialID: hello.GrantID, ClientNonce: hello.ClientNonce, SchemaHash: h.schemaHash,
		InstanceID: h.instanceID, ExpectedIntervalSeconds: h.interval}
	var hr wire.HelloResult
	if err := roundTrip(nc, pre, "hello", wire.MethodHello, params, &hr); err != nil {
		return nil, wire.AuthResult{}, refusal(err)
	}
	client := handshake.Client{Protocol: proto, Key: h.key, Hello: hello}
	result := handshake.Result{Protocol: hr.Protocol, Profiles: hr.Profiles, Encodings: hr.Encodings, ServerNonce: hr.ServerNonce}
	var ar wire.AuthResult
	err = client.OnResult(result, hr.ServerProof, func(proof []byte) error {
		return roundTrip(nc, pre, "auth", wire.MethodAuth, wire.AuthParams{ClientProof: string(proof)}, &ar)
	})
	if err != nil {
		return nil, wire.AuthResult{}, refusal(err)
	}
	if ar.Limits.MaxFrameBytes < preAuthFrame {
		return nil, wire.AuthResult{}, errRefused
	}
	codec, err := frame.New(frame.Ceilings{PreAuth: preAuthFrame, Authed: ar.Limits.MaxFrameBytes})
	if err != nil {
		return nil, wire.AuthResult{}, errRefused
	}
	codec.SetAuthenticated(true)
	discard(nc.SetDeadline(time.Time{}))
	return &conn{nc: nc, codec: codec, limits: ar.Limits, waiters: map[string]func(reply){}, done: make(chan struct{})}, ar, nil
}

// discard drops an error whose failure changes nothing the caller does:
// a deadline or a close on a connection that is being given up.
func discard(error) {}

// refusal keeps a collector's error (3002, 3001) and maps every other
// failure to errRefused, which names nothing of the credential (row A9).
func refusal(err error) error {
	var re *rpcError
	if errors.As(err, &re) {
		return re
	}
	return errRefused
}
