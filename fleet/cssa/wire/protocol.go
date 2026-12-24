package wire

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
)

// Role is a CSSA credential's role, bound in the collector's credential
// table and never taken from a hello (section 7, A.9).
type Role string

// The three roles of A.9.
const (
	RoleProducer Role = "producer"
	RoleReader   Role = "reader"
	RoleControl  Role = "control"
)

// CredentialEntry is what A.9's usable predicate reads from a credential's
// table entry. The collector puts it in handshake.Grant.Ext.
type CredentialEntry struct {
	Role        Role
	LogsAllowed bool
	Revoked     bool
}

// HelloExt is CSSA's own decoded hello members, carried in
// handshake.Hello.Ext (0044 A.6.1). Interval is 0 when absent; InstanceID is
// "" when absent (the A.1 pattern forbids an empty one, A.9).
type HelloExt struct {
	SchemaHash string
	InstanceID string
	Interval   int
}

// Interval bounds of expectedIntervalSeconds (A.4; row D11).
const (
	MinIntervalSeconds = 2
	MaxIntervalSeconds = 30
)

// cssaLabels are A.9's labels. CSSA defines no attach or session-key label.
func cssaLabels() handshake.Labels {
	return handshake.Labels{
		Transcript:  "cssa/1 transcript",
		ServerProof: "cssa/1 server proof",
		ClientProof: "cssa/1 client proof",
	}
}

// errHello is a hello that fails A.4's HelloParams: the connection closes
// with no response (row A24).
var errHello = errors.New("wire: hello does not match HelloParams")

// CSSAProtocol returns CSSA's settings on fleet/internal/handshake: A.9's
// labels, SelectEcho, Extend, DecodeHello, PreLookup and UsableHello, all from
// this one constructor (row A28). The collector adds Authorize, which needs
// its credential table; the exporter's Client uses the protocol as it is. Each
// call draws a new dummy key, so a collector calls it once at start.
func CSSAProtocol() (handshake.Protocol, error) {
	hash, err := SchemaHash()
	if err != nil {
		return handshake.Protocol{}, err
	}
	return cssaProtocol([]string{hash}) // the current release's; no previous release yet (Q5)
}

// cssaProtocol is CSSAProtocol with the accepted schema hashes given: the
// current release's and, from CSSA's second tag, the previous release's
// (row W3, record pass 30). Tests give it a synthetic previous hash.
func cssaProtocol(accepted []string) (handshake.Protocol, error) { //nolint:revive // confusing-naming: the seam's name is the record's (0046 MADR row W3, record pass 30)
	return handshake.Protocol{
		HelloMethod:         MethodHello,
		AuthMethod:          MethodAuth,
		Labels:              cssaLabels(),
		Protocols:           []string{Protocol},
		Profiles:            []string{ProfileDefault, ProfileLogs},
		Encodings:           []string{EncodingIdentity},
		FirstFrame:          2 * time.Second,
		Handshake:           10 * time.Second,
		PreAuth:             4 << 10,
		CloseOnNotification: true,
		Selection:           handshake.SelectEcho,
		Extend:              extend,
		DecodeHello:         decodeHello,
		PreLookup:           func(h handshake.Hello) *handshake.Refusal { return preLookup(accepted, h) },
		UsableHello:         usableHello,
	}.WithDummyKey(), nil
}

// extend is A.9's X: LP(schemaHash) ‖ LP(instanceId) ‖
// LP(dec(expectedIntervalSeconds)), LP("") for an absent member (rows A1, A12,
// A16).
func extend(h handshake.Hello, _ handshake.Result) ([]byte, error) {
	ext, ok := h.Ext.(HelloExt)
	if !ok {
		return nil, fmt.Errorf("wire: hello carries no CSSA members")
	}
	var x []byte
	var err error
	if x, err = handshake.AppendLP(x, []byte(ext.SchemaHash)); err != nil {
		return nil, err
	}
	if x, err = handshake.AppendLP(x, []byte(ext.InstanceID)); err != nil {
		return nil, err
	}
	interval := ""
	if ext.Interval != 0 {
		interval = strconv.Itoa(ext.Interval) // dec(n): the shortest decimal ASCII (K2)
	}
	return handshake.AppendLP(x, []byte(interval))
}

// helloWire is A.4's HelloParams as decoded: pointers tell an absent member
// from a present one.
type helloWire struct {
	Protocols               []string `json:"protocols"`
	Profiles                []string `json:"profiles"`
	Encodings               []string `json:"encodings"`
	CredentialID            *string  `json:"credentialId"`
	ClientNonce             *string  `json:"clientNonce"`
	SchemaHash              *string  `json:"schemaHash"`
	InstanceID              *string  `json:"instanceId"`
	ExpectedIntervalSeconds *int     `json:"expectedIntervalSeconds"`
}

// decodeHello is A.9 step 2a: A.4's HelloParams, with unknown, duplicate and
// null members refused and the interval only as an integer literal (row A24).
func decodeHello(params []byte) (handshake.Hello, error) {
	if hasNull(params) {
		return handshake.Hello{}, errHello
	}
	var w helloWire
	if err := jsonv2.Unmarshal(params, &w, jsonv2.RejectUnknownMembers(true)); err != nil {
		return handshake.Hello{}, errHello
	}
	if !one(w.Protocols, Protocol) || !one(w.Profiles, ProfileDefault, ProfileLogs) || !one(w.Encodings, EncodingIdentity) ||
		w.CredentialID == nil || !hexLen(*w.CredentialID, 32) || w.ClientNonce == nil || !hexLen(*w.ClientNonce, 64) ||
		w.SchemaHash == nil || !hexLen(*w.SchemaHash, 64) {
		return handshake.Hello{}, errHello
	}
	ext := HelloExt{SchemaHash: *w.SchemaHash}
	if w.InstanceID != nil {
		if !hexLen(*w.InstanceID, 32) {
			return handshake.Hello{}, errHello
		}
		ext.InstanceID = *w.InstanceID
	}
	if w.ExpectedIntervalSeconds != nil {
		n := *w.ExpectedIntervalSeconds
		if n < MinIntervalSeconds || n > MaxIntervalSeconds {
			return handshake.Hello{}, errHello
		}
		ext.Interval = n
	}
	return handshake.Hello{Protocols: w.Protocols, Profiles: w.Profiles, Encodings: w.Encodings,
		GrantID: *w.CredentialID, ClientNonce: *w.ClientNonce, Ext: ext}, nil
}

// hasNull reports whether the document holds a null anywhere, or does not
// tokenize.
func hasNull(b []byte) bool {
	dec := jsontext.NewDecoder(bytes.NewReader(b))
	for {
		tok, err := dec.ReadToken()
		if err != nil {
			return !errors.Is(err, io.EOF)
		}
		if tok.Kind() == 'n' {
			return true
		}
	}
}

// one reports whether v is exactly one element drawn from allowed.
func one(v []string, allowed ...string) bool {
	if len(v) != 1 {
		return false
	}
	for _, a := range allowed {
		if v[0] == a {
			return true
		}
	}
	return false
}

func hexLen(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// preLookup is A.9 step 2b: a schema hash outside the accepted set answers
// 3002 before any credential lookup, the same for every credential (rows W3,
// A26).
func preLookup(accepted []string, h handshake.Hello) *handshake.Refusal {
	ext, ok := h.Ext.(HelloExt)
	for _, a := range accepted {
		if !ok {
			break
		}
		if ext.SchemaHash == a {
			return nil
		}
	}
	data, err := jsonv2.Marshal(ErrorData{Reason: CodeName(cssa.CodeSchemaMismatch)})
	if err != nil {
		data = nil
	}
	return &handshake.Refusal{Code: int(cssa.CodeSchemaMismatch), Message: CodeName(cssa.CodeSchemaMismatch), Data: data}
}

// usableHello is A.9 step 2d, evaluated in full with no early return (K17):
// usable = exists ∧ ¬revoked ∧ fits(role, hello) ∧ allowed(role, profile) ∧
// (profile ≠ "logs" ∨ logsAllowed).
func usableHello(found bool, g handshake.Grant, h handshake.Hello, r handshake.Result, _ time.Time) bool {
	entry, isEntry := g.Ext.(CredentialEntry)
	ext, isExt := h.Ext.(HelloExt)
	producer := entry.Role == RoleProducer
	reader := entry.Role == RoleReader || entry.Role == RoleControl
	hasInstance, hasInterval := ext.InstanceID != "", ext.Interval != 0
	fits := (producer && hasInstance && hasInterval) || (reader && !hasInstance && !hasInterval)
	profile := ""
	if len(r.Profiles) == 1 {
		profile = r.Profiles[0]
	}
	allowed := (producer && (profile == ProfileDefault || profile == ProfileLogs)) || (reader && profile == ProfileDefault)
	logs := profile != ProfileLogs || entry.LogsAllowed
	return found && isEntry && isExt && !entry.Revoked && fits && allowed && logs
}
