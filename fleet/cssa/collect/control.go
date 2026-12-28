package collect

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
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

// ErrControlRefused is a control session the collector did not open: the
// credential is not a control credential (a producer's, which can carry a log
// session, included), is revoked or unknown, or the server's proof failed. It
// never names the credential's secret (row A9).
var ErrControlRefused = errors.New("collect: the control session was refused")

// controlHandshake bounds the dial and handshake of a control session.
const controlHandshake = 10 * time.Second

// ControlClient is one control session to a collector: the dashboard's way
// to call cssa.control.setLevel (0047 row LP5; section 4). It is safe for
// concurrent use; calls are serialised.
type ControlClient struct {
	nc    net.Conn
	codec *frame.Codec
	mu    sync.Mutex
	n     uint64
}

// DialControl opens a control session at endpoint (the collector's
// Endpoint, or current.json's) with cred, the control credential of
// run/control.json: the hello a control session sends (profile default, no
// instance, no interval), the server's proof checked before the client's is
// sent, then auth (A.9). A credential the collector does not admit as a
// control or reader session, a producer's included, is ErrControlRefused.
func DialControl(ctx context.Context, endpoint string, cred cssa.Credential) (*ControlClient, error) {
	ctx, cancel := context.WithTimeout(ctx, controlHandshake)
	defer cancel()
	proto, err := wire.CSSAProtocol()
	if err != nil {
		return nil, err
	}
	hash, err := wire.SchemaHash()
	if err != nil {
		return nil, err
	}
	nc, err := ipc.Dial(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { discard(nc.Close()) })
	defer stop()
	discard(nc.SetDeadline(time.Now().Add(controlHandshake)))
	codec, err := frame.New(frame.Ceilings{PreAuth: preAuthFrame, Authed: frameBytes})
	if err != nil {
		discard(nc.Close())
		return nil, err
	}
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		discard(nc.Close())
		return nil, err
	}
	hello := handshake.Hello{Protocols: []string{wire.Protocol}, Profiles: []string{wire.ProfileDefault},
		Encodings: []string{wire.EncodingIdentity}, GrantID: cred.ID, ClientNonce: hex.EncodeToString(nonce),
		Ext: wire.HelloExt{SchemaHash: hash}}
	// A map, not wire.HelloParams: a control session's hello carries no
	// instanceId and no expectedIntervalSeconds, and encoding/json/v2's
	// omitempty would keep an interval of 0, which A.4 refuses.
	params := map[string]any{"protocols": hello.Protocols, "profiles": hello.Profiles, "encodings": hello.Encodings,
		"credentialId": cred.ID, "clientNonce": hello.ClientNonce, "schemaHash": hash}
	var hr wire.HelloResult
	if err := controlRoundTrip(nc, codec, "hello", wire.MethodHello, params, &hr); err != nil {
		discard(nc.Close())
		return nil, fmt.Errorf("%w: hello: %w", ErrControlRefused, err)
	}
	client := handshake.Client{Protocol: proto, Key: cred.Secret.Key(), Hello: hello}
	result := handshake.Result{Protocol: hr.Protocol, Profiles: hr.Profiles, Encodings: hr.Encodings, ServerNonce: hr.ServerNonce}
	var ar wire.AuthResult
	err = client.OnResult(result, hr.ServerProof, func(proof []byte) error {
		return controlRoundTrip(nc, codec, "auth", wire.MethodAuth, wire.AuthParams{ClientProof: string(proof)}, &ar)
	})
	if err != nil {
		discard(nc.Close())
		return nil, fmt.Errorf("%w: auth: %w", ErrControlRefused, err)
	}
	if ar.Limits.MaxFrameBytes < preAuthFrame {
		discard(nc.Close())
		return nil, ErrControlRefused
	}
	authed, err := frame.New(frame.Ceilings{PreAuth: preAuthFrame, Authed: ar.Limits.MaxFrameBytes})
	if err != nil {
		discard(nc.Close())
		return nil, ErrControlRefused
	}
	authed.SetAuthenticated(true)
	discard(nc.SetDeadline(time.Time{}))
	return &ControlClient{nc: nc, codec: authed}, nil
}

// controlRoundTrip sends one pre-auth request and reads its reply into out.
func controlRoundTrip(nc net.Conn, codec *frame.Codec, id, method string, params, out any) error {
	body, err := jsonv2.Marshal(map[string]any{memberJSONRPC: jsonrpcVersion, "id": id, "method": method, "params": params})
	if err != nil {
		return err
	}
	if err := codec.Write(nc, body); err != nil {
		return err
	}
	raw, err := codec.Read(nc)
	if err != nil {
		return err
	}
	var m struct {
		ID     string         `json:"id"`
		Result jsontext.Value `json:"result"`
		Error  *rpcError      `json:"error"`
	}
	if err := jsonv2.Unmarshal(raw, &m); err != nil || m.ID != id {
		return ErrControlRefused
	}
	if m.Error != nil {
		return ErrControlRefused
	}
	return jsonv2.Unmarshal(m.Result, out, jsonv2.RejectUnknownMembers(true))
}

// SetLevel calls cssa.control.setLevel with p and returns the collector's
// result. A JSON-RPC error is a *ControlError with its code and retryAfterMs;
// a session the collector closed (a cssa.closing first) is ErrClosed.
func (cc *ControlClient) SetLevel(ctx context.Context, p wire.SetLevelParams) (wire.SetLevelResult, error) {
	cc.mu.Lock()
	defer cc.mu.Unlock()
	stop := context.AfterFunc(ctx, func() { discard(cc.nc.Close()) })
	defer stop()
	cc.n++
	id := "s" + strconv.FormatUint(cc.n, 10)
	body, err := jsonv2.Marshal(struct {
		JSONRPC string              `json:"jsonrpc"`
		ID      string              `json:"id"`
		Method  string              `json:"method"`
		Params  wire.SetLevelParams `json:"params"`
	}{jsonrpcVersion, id, wire.MethodControlSetLevel, p})
	if err != nil {
		return wire.SetLevelResult{}, err
	}
	if err := cc.codec.Write(cc.nc, body); err != nil {
		return wire.SetLevelResult{}, ErrClosed
	}
	for {
		raw, err := cc.codec.Read(cc.nc)
		if err != nil {
			if ctx.Err() != nil {
				return wire.SetLevelResult{}, ctx.Err()
			}
			return wire.SetLevelResult{}, ErrClosed
		}
		var m struct {
			ID     string         `json:"id"`
			Method string         `json:"method"`
			Result jsontext.Value `json:"result"`
			Error  *rpcError      `json:"error"`
		}
		if err := jsonv2.Unmarshal(raw, &m); err != nil {
			return wire.SetLevelResult{}, ErrClosed
		}
		if m.Method != "" {
			return wire.SetLevelResult{}, ErrClosed // cssa.closing: the collector is closing the session
		}
		if m.ID != id {
			continue
		}
		if m.Error != nil {
			var d wire.ErrorData
			if len(m.Error.Data) > 0 {
				discard(jsonv2.Unmarshal(m.Error.Data, &d))
			}
			return wire.SetLevelResult{}, &ControlError{Code: cssa.Code(m.Error.Code), RetryAfterMs: d.RetryAfterMs}
		}
		var res wire.SetLevelResult
		if err := jsonv2.Unmarshal(m.Result, &res, jsonv2.RejectUnknownMembers(true)); err != nil {
			return wire.SetLevelResult{}, err
		}
		return res, nil
	}
}

// Close ends the control session.
func (cc *ControlClient) Close() error { return cc.nc.Close() }
