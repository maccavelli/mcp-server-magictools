package cssatest

import (
	"context"
	"crypto/rand"
	"encoding/binary"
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
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// Frame sizes of A.9: the 4 KiB pre-auth frame and CSSA's 256 KiB frame.
const (
	preAuthFrame = 4 << 10
	cssaFrame    = 256 << 10
)

// jsonrpcMember and jsonrpcVersion are JSON-RPC 2.0's version member and its
// value; kitName names the kit's own scratch engine and endpoint.
const (
	jsonrpcMember  = "jsonrpc"
	jsonrpcVersion = "2.0"
	kitName        = "cssatest"
)

// discard drops an error whose failure changes nothing the caller does: a
// close or a deadline on a connection being given up.
func discard(error) {}

// peerHandshake bounds a peer's dial and handshake.
const peerHandshake = 10 * time.Second

// ErrPeerRefused is a peer session the collector did not open.
var ErrPeerRefused = errors.New("cssatest: the peer's session was refused")

// PeerOptions is a fault peer's session: the collector's endpoint, a producer
// credential (collect's MintProducer), the profile, the instance it binds and
// its declared interval in seconds (2-30).
type PeerOptions struct {
	Endpoint   string
	Credential cssa.Credential
	Profile    string // wire.ProfileDefault or wire.ProfileLogs
	InstanceID string // 32 lowercase hex
	Interval   int
}

// Peer is a fault peer: a producer session to a collector that a test drives
// by hand, well-formed (Call, PutCatalog, Export) or not (SendRaw, Truncate,
// Drop), to inject the faults Confirmation's harness runs under (0038 C7). It
// is not safe for concurrent use.
type Peer struct {
	nc     net.Conn
	codec  *frame.Codec
	n      uint64
	mu     sync.Mutex
	Limits wire.Limits
}

// DialPeer opens a producer session as A.9 says: hello with the instance and
// interval, the server's proof checked, then auth.
func DialPeer(ctx context.Context, o PeerOptions) (*Peer, error) {
	ctx, cancel := context.WithTimeout(ctx, peerHandshake)
	defer cancel()
	proto, err := wire.CSSAProtocol()
	if err != nil {
		return nil, err
	}
	hash, err := wire.SchemaHash()
	if err != nil {
		return nil, err
	}
	nc, err := ipc.Dial(ctx, o.Endpoint)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { discard(nc.Close()) })
	defer stop()
	discard(nc.SetDeadline(time.Now().Add(peerHandshake)))
	codec, err := frame.New(frame.Ceilings{PreAuth: preAuthFrame, Authed: cssaFrame})
	if err != nil {
		discard(nc.Close())
		return nil, err
	}
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		discard(nc.Close())
		return nil, err
	}
	hello := handshake.Hello{Protocols: []string{wire.Protocol}, Profiles: []string{o.Profile}, Encodings: []string{wire.EncodingIdentity},
		GrantID: o.Credential.ID, ClientNonce: hex.EncodeToString(nonce),
		Ext: wire.HelloExt{SchemaHash: hash, InstanceID: o.InstanceID, Interval: o.Interval}}
	params := wire.HelloParams{Protocols: hello.Protocols, Profiles: hello.Profiles, Encodings: hello.Encodings, CredentialID: o.Credential.ID,
		ClientNonce: hello.ClientNonce, SchemaHash: hash, InstanceID: o.InstanceID, ExpectedIntervalSeconds: o.Interval}
	p := &Peer{nc: nc, codec: codec}
	var hr wire.HelloResult
	if err := p.preAuth("hello", wire.MethodHello, params, &hr); err != nil {
		discard(nc.Close())
		return nil, errors.Join(ErrPeerRefused, err)
	}
	client := handshake.Client{Protocol: proto, Key: o.Credential.Secret.Key(), Hello: hello}
	res := handshake.Result{Protocol: hr.Protocol, Profiles: hr.Profiles, Encodings: hr.Encodings, ServerNonce: hr.ServerNonce}
	var ar wire.AuthResult
	if err := client.OnResult(res, hr.ServerProof, func(proof []byte) error {
		return p.preAuth("auth", wire.MethodAuth, wire.AuthParams{ClientProof: string(proof)}, &ar)
	}); err != nil {
		discard(nc.Close())
		return nil, errors.Join(ErrPeerRefused, err)
	}
	authed, err := frame.New(frame.Ceilings{PreAuth: preAuthFrame, Authed: ar.Limits.MaxFrameBytes})
	if err != nil {
		discard(nc.Close())
		return nil, errors.Join(ErrPeerRefused, err)
	}
	authed.SetAuthenticated(true)
	discard(nc.SetDeadline(time.Time{}))
	p.codec, p.Limits = authed, ar.Limits
	return p, nil
}

// preAuth sends one handshake request and reads its reply.
func (p *Peer) preAuth(id, method string, params, out any) error {
	body, err := jsonv2.Marshal(map[string]any{jsonrpcMember: jsonrpcVersion, "id": id, "method": method, "params": params})
	if err != nil {
		return err
	}
	if err := p.codec.Write(p.nc, body); err != nil {
		return err
	}
	raw, err := p.codec.Read(p.nc)
	if err != nil {
		return err
	}
	var m struct {
		ID     string         `json:"id"`
		Result jsontext.Value `json:"result"`
		Error  jsontext.Value `json:"error"`
	}
	if err := jsonv2.Unmarshal(raw, &m); err != nil || m.ID != id || len(m.Error) > 0 {
		return ErrPeerRefused
	}
	return jsonv2.Unmarshal(m.Result, out, jsonv2.RejectUnknownMembers(true))
}

// RPCError is a collector's JSON-RPC error to a peer's call.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RPCError) Error() string {
	return "cssatest: collector error " + strconv.Itoa(e.Code) + " " + e.Message
}

// Call sends method with params and returns its result, skipping the
// collector's notifications; an error reply is an *RPCError, a closed
// session io.EOF or another read error.
func (p *Peer) Call(method string, params any) (jsontext.Value, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.n++
	id := "p" + strconv.FormatUint(p.n, 10)
	body, err := jsonv2.Marshal(map[string]any{jsonrpcMember: jsonrpcVersion, "id": id, "method": method, "params": params})
	if err != nil {
		return nil, err
	}
	if err := p.codec.Write(p.nc, body); err != nil {
		return nil, err
	}
	for {
		raw, err := p.codec.Read(p.nc)
		if err != nil {
			return nil, err
		}
		var m struct {
			ID     string         `json:"id"`
			Method string         `json:"method"`
			Result jsontext.Value `json:"result"`
			Error  *RPCError      `json:"error"`
		}
		if err := jsonv2.Unmarshal(raw, &m); err != nil {
			return nil, err
		}
		if m.Method != "" || m.ID != id {
			continue
		}
		if m.Error != nil {
			return nil, m.Error
		}
		return m.Result, nil
	}
}

// PutCatalog puts cat on a default session and returns the catalogHash.
func (p *Peer) PutCatalog(cat cssa.Catalog) (string, error) {
	raw, err := p.Call(wire.MethodCatalogPut, wire.CatalogPutParams{Descriptors: cat.Descriptors, EventSchemas: cat.EventSchemas,
		StateSchemas: cat.StateSchemas, Manifests: cat.Manifests})
	if err != nil {
		return "", err
	}
	var res wire.CatalogPutResult
	if err := jsonv2.Unmarshal(raw, &res); err != nil {
		return "", err
	}
	return res.CatalogHash, nil
}

// Export sends one batch on a default session, the records' seqs as given
// (a fault peer may repeat or reorder them).
func (p *Peer) Export(catalogHash string, src cssa.Source, sentAt time.Time, recs []cssa.Record) (wire.ExportResult, error) {
	raw, err := p.Call(wire.MethodExport, wire.ExportParams{CatalogHash: catalogHash, Source: src, SentAt: sentAt, Records: recs})
	if err != nil {
		return wire.ExportResult{}, err
	}
	var res wire.ExportResult
	if err := jsonv2.Unmarshal(raw, &res); err != nil {
		return wire.ExportResult{}, err
	}
	return res, nil
}

// SendRaw writes body as one frame, whatever it holds: a malformed request
// is a fault the collector must close on (row W1).
func (p *Peer) SendRaw(body []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.codec.Write(p.nc, body)
}

// Truncate writes a frame's length prefix promising more bytes than follow,
// then closes: a frame cut short.
func (p *Peer) Truncate() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	var prefix [4]byte
	binary.BigEndian.PutUint32(prefix[:], 64)
	if _, err := p.nc.Write(append(prefix[:], `{"jsonrpc":`...)); err != nil {
		return err
	}
	return p.nc.Close()
}

// Drop closes the session abruptly, with nothing in flight answered.
func (p *Peer) Drop() error { return p.nc.Close() }

// Closed reports whether the collector has closed the session: the next read
// ends with no frame, or only notifications (cssa.closing) before the end.
func (p *Peer) Closed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for {
		raw, err := p.codec.Read(p.nc)
		if err != nil {
			return true
		}
		var m struct {
			Method string `json:"method"`
		}
		if jsonv2.Unmarshal(raw, &m) != nil || m.Method == "" {
			return false
		}
	}
}
