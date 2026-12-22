// Package remote is the producer side of hfsc/1: a Client that dials a
// broker's local endpoint under one per-call grant and implements
// hfsc.Ingester, hfsc.Opener and io.Closer over that one session (0044 MADR
// section 7). Importing the package starts nothing.
package remote

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// Grant is the per-call grant the child received in _meta (Appendix A.3).
type Grant struct {
	ID        string
	Secret    string
	ExpiresAt time.Time
}

// Client is one session with a broker under one grant. Its requests go one
// at a time over the session's one connection; a producer with concurrent
// calls dials one Client per call (section 7).
type Client struct {
	grant Grant
	key   []byte
	dial  func(ctx context.Context) (net.Conn, error)
	// openSpool opens a spool path write-only without create; a test seam.
	openSpool func(path string) (*os.File, error)
	// reconnecting, when set, is called by Status between a status request
	// found lost and its reconnect; a test seam, nil in production (row G33).
	reconnecting func()
	clock        func() time.Time

	mu         sync.Mutex
	nc         net.Conn
	codec      *frame.Codec
	spool      bool
	nextID     uint64
	commitSent map[hfsc.OperationKey]bool
	closed     bool
}

// Dial connects to a broker endpoint and authenticates under grant. A broker
// whose server proof does not verify is refused before auth is sent:
// ErrUnavailable (row A2, T9).
func Dial(ctx context.Context, endpoint string, grant Grant) (*Client, error) {
	return dial(ctx, func(ctx context.Context) (net.Conn, error) { return ipc.Dial(ctx, endpoint) }, grant)
}

func dial(ctx context.Context, d func(context.Context) (net.Conn, error), grant Grant) (*Client, error) {
	key, err := handshake.DecodeSecret(grant.Secret)
	if err != nil {
		return nil, unavailable("dial")
	}
	c := &Client{grant: grant, key: key, dial: d, clock: time.Now, commitSent: map[hfsc.OperationKey]bool{},
		openSpool: func(path string) (*os.File, error) { return os.OpenFile(path, os.O_WRONLY, 0) }}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.connectLocked(ctx, false); err != nil {
		return nil, err
	}
	return c, nil
}

func unavailable(op string) error {
	return &hfsc.Error{Op: op, Code: hfsc.CodeUnavailable, Err: hfsc.ErrUnavailable}
}

func uncertain(op string) error {
	return &hfsc.Error{Op: op, Code: hfsc.CodeStateConflict, Err: hfsc.ErrUncertain}
}

// refused maps a handshake the client could not complete: ErrUncertain when a
// commit was sent on an earlier session, ErrUnavailable otherwise (row T9).
func refused(op string, commitSent bool) error {
	if commitSent {
		return uncertain(op)
	}
	return unavailable(op)
}

// connectLocked dials and runs A.6: hello, the server proof checked before
// auth is sent, then auth.
func (c *Client) connectLocked(ctx context.Context, commitSent bool) error {
	if c.nc != nil {
		discard(c.nc.Close())
		c.nc = nil
	}
	nc, err := c.dial(ctx)
	if err != nil {
		return refused("dial", commitSent)
	}
	codec, err := frame.New(frame.HFSCCeilings())
	if err != nil {
		discard(nc.Close())
		return err
	}
	stop := context.AfterFunc(ctx, func() { discard(nc.Close()) })
	defer stop()
	nonce := make([]byte, 32)
	_, _ = rand.Read(nonce)
	hello := handshake.Hello{Protocols: []string{"hfsc/1"}, Profiles: []string{"jsonrpc", "spool"},
		Encodings: []string{"identity"}, GrantID: c.grant.ID, ClientNonce: hex.EncodeToString(nonce)}
	var hr wire.HelloResult
	if err := roundTrip(nc, codec, "0", "hfsc.hello", &wire.HelloParams{Protocols: hello.Protocols,
		Profiles: hello.Profiles, Encodings: hello.Encodings, GrantID: hello.GrantID, ClientNonce: hello.ClientNonce}, &hr); err != nil {
		discard(nc.Close())
		return refused("dial", commitSent)
	}
	hc := handshake.Client{Protocol: handshake.HFSCProtocol(), Key: c.key, Hello: hello, CommitSent: commitSent}
	result := handshake.Result{Protocol: hr.Protocol, Profiles: hr.Profiles, Encodings: hr.Encodings, ServerNonce: hr.ServerNonce}
	var ar wire.AuthResult
	err = hc.OnResult(result, hr.ServerProof, func(proof []byte) error {
		return roundTrip(nc, codec, "1", "hfsc.auth", &wire.AuthParams{ClientProof: string(proof)}, &ar)
	})
	if err != nil {
		discard(nc.Close())
		return refused("dial", commitSent)
	}
	codec.SetAuthenticated(true)
	c.nc, c.codec = nc, codec
	c.spool = false
	for _, p := range hr.Profiles {
		if p == profileSpool {
			c.spool = true
		}
	}
	return nil
}

type envelope struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      string         `json:"id"`
	Method  string         `json:"method"`
	Params  jsontext.Value `json:"params"`
}

type reply struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      jsontext.Value `json:"id"`
	Result  jsontext.Value `json:"result,omitzero"`
	Error   *wire.Error    `json:"error,omitzero"`
}

// errTransport is a lost or broken connection: the request's outcome is not
// known.
var errTransport = errors.New("remote: connection lost")

// roundTrip sends one request and reads its response. A wire error is
// returned as a *wire.Error; a broken connection as errTransport.
func roundTrip(nc net.Conn, codec *frame.Codec, id, method string, params, out wire.Message) error {
	body, err := wire.Encode(params)
	if err != nil {
		return err
	}
	req, err := jsonv2.Marshal(envelope{JSONRPC: "2.0", ID: id, Method: method, Params: body})
	if err != nil {
		return err
	}
	if err := codec.Write(nc, req); err != nil {
		return errTransport
	}
	raw, err := codec.Read(nc)
	if err != nil {
		return errTransport
	}
	var r reply
	if err := jsonv2.Unmarshal(raw, &r); err != nil {
		return errTransport
	}
	var gotID string
	if jsonv2.Unmarshal(r.ID, &gotID) != nil || gotID != id {
		return errTransport
	}
	if r.Error != nil {
		return r.Error
	}
	if out == nil {
		return nil
	}
	return wire.Decode(r.Result, out)
}

// call runs one request on the session. The context bounds it: its deadline
// is the connection's, and its end closes the connection.
func (c *Client) call(ctx context.Context, method string, params, out wire.Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return &hfsc.Error{Op: method, Code: hfsc.CodeStateConflict, Err: hfsc.ErrClosed}
	}
	if c.nc == nil {
		return errTransport
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	nc := c.nc
	stop := context.AfterFunc(ctx, func() { discard(nc.Close()) })
	defer stop()
	if dl, ok := ctx.Deadline(); ok {
		discard(nc.SetDeadline(dl))
	} else {
		discard(nc.SetDeadline(time.Time{}))
	}
	c.nextID++
	err := roundTrip(nc, c.codec, strconv.FormatUint(c.nextID, 10), method, params, out)
	if errors.Is(err, errTransport) {
		discard(nc.Close())
		c.nc = nil
	}
	return mapErr(method, err)
}

// mapErr turns a wire error into the engine's: a catalog code becomes an
// *hfsc.Error matching its sentinel; -32602 wraps hfsc.ErrInvalid.
func mapErr(op string, err error) error {
	var we *wire.Error
	if !errors.As(err, &we) {
		return err
	}
	switch {
	case we.Code == wire.CodeInvalidParams:
		return fmt.Errorf("%w: %s", hfsc.ErrInvalid, op)
	case we.Code >= 2001 && we.Code <= 2012:
		e := &hfsc.Error{Op: op, Code: hfsc.Code(we.Code), Err: we}
		if we.Data != nil && we.Data.RetryAfterMs > 0 {
			e.RetryAfter = time.Duration(we.Data.RetryAfterMs) * time.Millisecond
		}
		return e
	}
	return fmt.Errorf("remote: %s: %w", op, we)
}

// Close closes the session.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	if c.nc == nil {
		return nil
	}
	err := c.nc.Close()
	c.nc = nil
	return err
}

// Status resolves an operation, reconnecting first if the session was lost:
// the newest session wins, and status issues it a new epoch. A broker that no
// longer knows the grant fails its server proof: ErrUncertain when a commit
// was sent, ErrUnavailable otherwise (row T9). A session the broker closed
// underneath the client is found lost by the status request itself; Status
// then reconnects once and sends it again (row G31).
func (c *Client) Status(ctx context.Context, op hfsc.OperationKey) (*hfsc.Status, error) {
	c.mu.Lock()
	lost := c.nc == nil && !c.closed
	if lost {
		if err := c.connectLocked(ctx, c.commitSent[op]); err != nil {
			c.mu.Unlock()
			return nil, err
		}
	}
	c.mu.Unlock()
	var sr wire.StatusResult
	err := c.call(ctx, "hfsc.status", &wire.StatusParams{OperationKey: string(op)}, &sr)
	if errors.Is(err, errTransport) && !lost && ctx.Err() == nil {
		if c.reconnecting != nil {
			c.reconnecting()
		}
		if rerr := c.reconnect(ctx, op); rerr != nil {
			return nil, rerr
		}
		sr = wire.StatusResult{}
		err = c.call(ctx, "hfsc.status", &wire.StatusParams{OperationKey: string(op)}, &sr)
	}
	if err != nil {
		if errors.Is(err, errTransport) {
			return nil, refused("status", c.sent(op))
		}
		return nil, err
	}
	st := &hfsc.Status{State: sr.State, Epoch: sr.Epoch, NextOffset: sr.NextOffset, ExpiresAt: parseStamp(sr.ExpiresAt)}
	if sr.Receipt != nil {
		st.Receipt = receiptOf(sr.Receipt)
	}
	return st, nil
}

// reconnect runs A.6 again on a session found lost, under T9's commitSent
// rule; a closed Client is not reconnected. A session another caller has
// restored since is kept, not replaced (row G33).
func (c *Client) reconnect(ctx context.Context, op hfsc.OperationKey) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return &hfsc.Error{Op: "status", Code: hfsc.CodeStateConflict, Err: hfsc.ErrClosed}
	}
	if c.nc != nil {
		return nil
	}
	return c.connectLocked(ctx, c.commitSent[op])
}

func (c *Client) sent(op hfsc.OperationKey) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.commitSent[op]
}

func (c *Client) markSent(op hfsc.OperationKey) {
	c.mu.Lock()
	c.commitSent[op] = true
	c.mu.Unlock()
}

func (c *Client) spoolNegotiated() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.spool
}

func parseStamp(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

func descriptorOf(d *wire.WireDescriptor) hfsc.Descriptor {
	return hfsc.Descriptor{MediaType: d.MediaType, Digest: hfsc.Digest(d.Digest), Size: d.Size, Name: d.Name,
		Class: d.Class, CreatedAt: parseStamp(d.CreatedAt), ExpiresAt: parseStamp(d.ExpiresAt), Width: int(d.Width),
		Height: int(d.Height), Duration: time.Duration(d.DurationMs) * time.Millisecond, Pages: int(d.Pages),
		Codec: d.Codec, Charset: d.Charset, DerivedFrom: hfsc.Digest(d.DerivedFrom), Exports: d.Exports,
		Annotations: d.Annotations}
}

func receiptOf(r *wire.WireReceipt) *hfsc.Receipt {
	d := descriptorOf(&r.Descriptor)
	return &hfsc.Receipt{Publication: hfsc.Publication{ID: hfsc.PublicationID(r.Publication), Descriptor: d,
		ExpiresAt: d.ExpiresAt}, UploadID: hfsc.UploadID(r.UploadID), Committed: parseStamp(r.Committed),
		Durability: r.Durability, Deduplicated: r.Deduplicated, URI: r.URI, ReadMax: r.ReadMax, PartSize: r.PartSize}
}
