package broker

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"net"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// writeDeadline is section 7's bound on one frame write.
const writeDeadline = 10 * time.Second

// conn is one connection: pre-auth handshake, then one session under one
// grant, its requests handled in order.
type conn struct {
	s       *Server
	nc      net.Conn
	rel     releaser
	codec   *frame.Codec
	at      time.Time
	grantID string
	grant   *grant
	spool   bool // the spool profile was negotiated

	leases map[hfsc.PublicationID]hfsc.Object // the session's read leases

	// ctx ends when the connection closes; a spool commit's copy runs under
	// it (row G30).
	ctx    context.Context
	cancel context.CancelFunc

	closeOnce sync.Once
	done      chan struct{}
}

func (s *Server) newConn(nc net.Conn, rel releaser) *conn {
	codec, err := frame.New(frame.HFSCCeilings())
	if err != nil {
		discard(nc.Close())
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	c := &conn{s: s, nc: nc, rel: rel, codec: codec, at: time.Now(), leases: map[hfsc.PublicationID]hfsc.Object{},
		ctx: ctx, cancel: cancel, done: make(chan struct{})}
	if p, ok := ipc.PeerOf(nc); ok && !p.AcceptedAt.IsZero() {
		c.at = p.AcceptedAt
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		cancel()
		discard(nc.Close())
		return nil
	}
	s.conns[c] = struct{}{}
	s.connWG.Add(1)
	s.mu.Unlock()
	return c
}

// close closes the connection; the serving goroutine then ends.
func (c *conn) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		c.cancel()
		discard(c.nc.Close())
	})
}

func (c *conn) serve() {
	defer c.s.connWG.Done()
	defer func() {
		c.close()
		for id, o := range c.leases {
			discard(o.Close())
			delete(c.leases, id)
		}
		c.s.mu.Lock()
		delete(c.s.conns, c)
		if c.grant != nil && c.grant.live == c {
			c.grant.live = nil
		}
		c.s.mu.Unlock()
	}()
	if !c.handshake() {
		return
	}
	if c.rel != nil {
		c.rel.Release(c.nc)
	}
	c.codec.SetAuthenticated(true)
	if err := c.nc.SetReadDeadline(time.Time{}); err != nil {
		return
	}
	for {
		body, release, err := c.readFrame()
		if err != nil {
			return
		}
		keep := c.handle(body)
		release()
		if !keep {
			return
		}
	}
}

// handshake runs A.6 through fleet/internal/handshake's Machine. Every
// failure closes with no response; the grant's session count moves only after
// a verified proof, in authenticate (rows A3, A16).
func (c *conn) handshake() bool {
	p := c.s.proto
	if err := c.nc.SetReadDeadline(c.at.Add(p.Handshake)); err != nil {
		return false
	}
	var m *handshake.Machine
	for replies := 0; replies < 2; {
		body, err := c.codec.Read(c.nc)
		if err != nil {
			return false
		}
		if m == nil {
			c.grantID = helloGrant(body)
			p.Limits = c.s.limitsFor(c.grantID)
			m = handshake.NewMachine(p, c.s.lookup, c.s.now)
			m.Accept(c.at)
			c.spool = helloOffers(body, profileSpl)
		}
		reply, closeConn, err := m.Frame(time.Now(), body)
		if closeConn || err != nil || reply == nil {
			return false
		}
		replies++
		if replies == 2 {
			g := c.s.authenticate(c, c.grantID)
			if g == nil {
				return false
			}
			c.grant = g
		}
		if !c.write(reply) {
			return false
		}
	}
	return true
}

// helloGrant reads the grantId of a hello frame for the table's limits; the
// Machine validates the frame itself.
func helloGrant(body []byte) string {
	var env struct {
		Params struct {
			GrantID string `json:"grantId"`
		} `json:"params"`
	}
	if jsonv2.Unmarshal(body, &env) != nil {
		return ""
	}
	return env.Params.GrantID
}

// helloOffers reports whether the hello offers a profile. Selection is the
// broker's configuration and the offer only (A.6 step 2), so this is the
// negotiated set: HFSC's broker offers both profiles.
func helloOffers(body []byte, profile string) bool {
	var env struct {
		Params struct {
			Profiles []string `json:"profiles"`
		} `json:"params"`
	}
	if jsonv2.Unmarshal(body, &env) != nil {
		return false
	}
	for _, p := range env.Params.Profiles {
		if p == profile {
			return true
		}
	}
	return false
}

// readFrame reads one post-authentication frame. With FrameMemory set, the
// body's length is reserved from the broker-wide pool after the 4-byte
// length and before the body is allocated; a frame longer than the pool
// closes the connection unread (row G21). Once the length is read and its
// memory reserved, the body must arrive within section 7's no-progress bound,
// or the connection closes and the reservation is released; the wait for the
// next frame's first byte is not bounded (row G28).
func (c *conn) readFrame() ([]byte, func(), error) {
	var prefix [4]byte
	if _, err := io.ReadFull(c.nc, prefix[:]); err != nil {
		return nil, nil, err
	}
	n := int64(binary.BigEndian.Uint32(prefix[:]))
	if n == 0 || n > int64(c.codec.Ceilings().Authed) {
		return nil, nil, frame.ErrCeiling
	}
	if !c.s.mem.fits(n) || !c.s.mem.acquire(n, c.done, c.s.memWaiting) {
		return nil, nil, frame.ErrCeiling
	}
	release := func() { c.s.mem.release(n) }
	if err := c.nc.SetReadDeadline(time.Now().Add(c.s.noProgress)); err != nil {
		release()
		return nil, nil, err
	}
	body, err := c.codec.Read(io.MultiReader(bytes.NewReader(prefix[:]), c.nc))
	if err == nil {
		err = c.nc.SetReadDeadline(time.Time{})
	}
	if err != nil {
		release()
		return nil, nil, err
	}
	return body, release, nil
}

func (c *conn) write(b []byte) bool {
	if err := c.nc.SetWriteDeadline(time.Now().Add(writeDeadline)); err != nil {
		return false
	}
	return c.codec.Write(c.nc, b) == nil
}

// request is one post-authentication JSON-RPC request.
type request struct {
	id     jsontext.Value
	method string
	params []byte
}

// parseRequest reads the envelope of section 8: jsonrpc "2.0", a string id of
// 1 to 64 bytes, a method, and object params. note is true for a request with
// no id (a notification); ok is false for anything else malformed.
func parseRequest(body []byte) (req request, note, ok bool) {
	dec := jsontext.NewDecoder(bytes.NewReader(body))
	tok, err := dec.ReadToken()
	if err != nil || tok.Kind() != jsontext.KindBeginObject {
		return request{}, false, false
	}
	var version string
	for dec.PeekKind() != jsontext.KindEndObject {
		key, err := dec.ReadToken()
		if err != nil {
			return request{}, false, false
		}
		name := key.String()
		val, err := dec.ReadValue()
		if err != nil {
			return request{}, false, false
		}
		switch name {
		case "jsonrpc":
			if jsonv2.Unmarshal(val, &version) != nil {
				return request{}, false, false
			}
		case "id":
			var id string
			if jsonv2.Unmarshal(val, &id) != nil || id == "" || len(id) > 64 {
				return request{}, false, false
			}
			req.id = append(jsontext.Value(nil), val...)
		case "method":
			if jsonv2.Unmarshal(val, &req.method) != nil {
				return request{}, false, false
			}
		case "params":
			if val.Kind() != jsontext.KindBeginObject {
				return request{}, false, false
			}
			req.params = append([]byte(nil), val...)
		default:
			return request{}, false, false
		}
	}
	if _, err := dec.ReadToken(); err != nil {
		return request{}, false, false
	}
	if _, err := dec.ReadToken(); !errors.Is(err, io.EOF) {
		return request{}, false, false
	}
	if version != "2.0" || req.method == "" {
		return request{}, false, false
	}
	if req.params == nil {
		req.params = []byte("{}")
	}
	return req, req.id == nil, true
}

type response struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      jsontext.Value `json:"id"`
	Result  jsontext.Value `json:"result,omitzero"`
	Error   *wire.Error    `json:"error,omitzero"`
}

func (c *conn) reply(id jsontext.Value, result wire.Message, err error) bool {
	if id == nil {
		id = jsontext.Value("null")
	}
	resp := response{JSONRPC: "2.0", ID: id}
	if err == nil {
		body, eerr := wire.Encode(result)
		if eerr != nil {
			err = eerr
		} else {
			resp.Result = body
		}
	}
	if err != nil {
		resp.Error = toWire(err)
	}
	b, merr := jsonv2.Marshal(resp)
	if merr != nil {
		return false
	}
	return c.write(b)
}
