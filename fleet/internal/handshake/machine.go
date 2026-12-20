package handshake

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"time"
)

// ErrClosed means the connection must be closed and no reply sent.
var ErrClosed = errors.New("handshake: closed")

// Each W7 deviation closes with ErrClosed wrapped in its own cause, so a test
// can tell which check closed the connection. The caller closes identically
// for every one. A failed auth stays plain ErrClosed for every grant state
// (A3).
var (
	errTimer        = fmt.Errorf("%w: pre-auth timer", ErrClosed)
	errOversize     = fmt.Errorf("%w: frame over the pre-auth ceiling", ErrClosed)
	errBatch        = fmt.Errorf("%w: batch", ErrClosed)
	errNotification = fmt.Errorf("%w: notification", ErrClosed)
	errMethod       = fmt.Errorf("%w: not the hello method", ErrClosed)
)

// Lookup finds a grant. The second result is false when it is unknown.
type Lookup func(id string) (Grant, bool)

// Machine is the broker side of one connection. Timers are this protocol's,
// measured from Accept.
type Machine struct {
	proto    Protocol
	lookup   Lookup
	now      func() time.Time
	accepted time.Time
	state    int
	hello    Hello
	result   Result
	mac      macFunc // the grant's key, or the broker's dummy key
	usable   bool
	id       jsontext.Value
}

const (
	stAccept = iota
	stHello
	stAuthed
)

// NewMachine returns a machine. lookup and now may be nil; nil lookup treats
// every grant as unknown, and nil now is time.Now.
func NewMachine(p Protocol, lookup Lookup, now func() time.Time) *Machine {
	if now == nil {
		now = time.Now
	}
	return &Machine{proto: p, lookup: lookup, now: now}
}

// Accept records the moment the connection took a slot.
func (m *Machine) Accept(at time.Time) {
	m.accepted = at
	m.state = stAccept
}

// Frame handles one pre-auth frame. closeConn means the caller closes the
// connection. A nil reply with closeConn is a close with no response.
func (m *Machine) Frame(at time.Time, body []byte) (reply []byte, closeConn bool, err error) {
	if m.timedOut(at) {
		return nil, true, errTimer
	}
	if m.proto.PreAuth > 0 && len(body) > m.proto.PreAuth {
		return nil, true, errOversize
	}
	if isBatch(body) {
		return nil, true, errBatch
	}
	env, note, err := parseEnvelope(body)
	if err != nil {
		return nil, true, ErrClosed
	}
	if note && m.proto.CloseOnNotification {
		return nil, true, errNotification
	}
	switch m.state {
	case stAccept:
		return m.onHello(env)
	case stHello:
		return m.onAuth(env)
	default:
		return nil, true, ErrClosed
	}
}

func (m *Machine) timedOut(at time.Time) bool {
	if m.accepted.IsZero() {
		return false
	}
	if m.state == stAccept && m.proto.FirstFrame > 0 && at.Sub(m.accepted) > m.proto.FirstFrame {
		return true
	}
	return m.proto.Handshake > 0 && at.Sub(m.accepted) > m.proto.Handshake
}

func (m *Machine) onHello(env envelope) ([]byte, bool, error) {
	if env.Method != m.proto.HelloMethod {
		return nil, true, errMethod
	}
	var hello Hello
	if err := jsonv2.Unmarshal(env.Params, &hello, jsonv2.RejectUnknownMembers(true)); err != nil {
		return nil, true, ErrClosed
	}
	if err := validateHello(hello); err != nil {
		return nil, true, ErrClosed
	}
	result, keyed, usable, err := m.selectResult(hello)
	if err != nil {
		return nil, true, ErrClosed
	}
	transcript, err := Transcript(m.proto.Labels, hello, result, m.proto.Extend)
	if err != nil {
		return nil, true, ErrClosed
	}
	mac, err := keyed(m.proto.Labels.ServerProof, transcript)
	if err != nil {
		return nil, true, ErrClosed
	}
	m.hello = hello
	m.result = result
	m.mac = keyed
	m.usable = usable
	m.id = env.ID
	m.state = stHello
	reply, err := marshalResult(env.ID, helloResult{
		Protocol:    result.Protocol,
		Profiles:    result.Profiles,
		Encodings:   result.Encodings,
		ServerNonce: result.ServerNonce,
		ServerProof: hex.EncodeToString(mac),
	})
	if err != nil {
		return nil, true, ErrClosed
	}
	return reply, false, nil
}

func (m *Machine) onAuth(env envelope) ([]byte, bool, error) {
	if env.Method == m.proto.HelloMethod {
		return nil, true, ErrClosed // second hello
	}
	if env.Method != m.proto.AuthMethod {
		return nil, true, ErrClosed
	}
	var auth struct {
		ClientProof string `json:"clientProof"`
	}
	if err := jsonv2.Unmarshal(env.Params, &auth, jsonv2.RejectUnknownMembers(true)); err != nil {
		return nil, true, ErrClosed
	}
	transcript, err := Transcript(m.proto.Labels, m.hello, m.result, m.proto.Extend)
	if err != nil {
		return nil, true, ErrClosed
	}
	if m.mac == nil {
		return nil, true, ErrClosed
	}
	want, err := m.mac(m.proto.Labels.ClientProof, transcript)
	if err != nil {
		return nil, true, ErrClosed
	}
	if !Verify(auth.ClientProof, want) || !m.usable {
		return nil, true, ErrClosed
	}
	session, err := m.sessionID()
	if err != nil {
		return nil, true, ErrClosed
	}
	m.state = stAuthed
	reply, err := marshalResult(env.ID, authResult{SessionID: session, Limits: m.limits()})
	if err != nil {
		return nil, true, ErrClosed
	}
	return reply, false, nil
}

func (m *Machine) selectResult(hello Hello) (Result, macFunc, bool, error) {
	protocol, profiles, encodings, err := selectOffer(hello, m.proto)
	if err != nil {
		return Result{}, nil, false, err
	}
	nonce, err := randomHex(32)
	if err != nil {
		return Result{}, nil, false, err
	}
	var grant Grant
	var ok bool
	if m.lookup != nil {
		grant, ok = m.lookup(hello.GrantID)
	}
	usable := ok && m.proto.usable(grant, m.now())
	if m.proto.dummyMAC == nil {
		return Result{}, nil, false, ErrClosed
	}
	mac := m.proto.dummyMAC
	if usable {
		decoded, err := DecodeSecret(grant.Secret)
		if err != nil {
			usable = false
		} else {
			mac = keyedMAC(decoded)
		}
	}
	return Result{
		Protocol:    protocol,
		Profiles:    profiles,
		Encodings:   encodings,
		ServerNonce: nonce,
	}, mac, usable, nil
}

func (m *Machine) sessionID() (string, error) {
	return randomHex(16)
}

func (m *Machine) limits() jsontext.Value {
	if len(m.proto.Limits) == 0 {
		return jsontext.Value(`{"maxFrameBytes":0,"maxPartBytes":0,"maxWindow":1,"classes":[],"maxBytes":0,"maxObjects":0,"expiresAt":"1970-01-01T00:00:00Z"}`)
	}
	return m.proto.Limits
}

// newDummyKey draws a dummy key from crypto/rand. In go1.27.5 rand.Read never
// returns an error (the runtime aborts instead), so there is no fallback
// source (MADR section 9, "Randomness").
func newDummyKey() []byte {
	k := make([]byte, proofBytes)
	_, _ = rand.Read(k)
	return k
}

// keyedMAC returns MAC under key. The key is reachable only through the
// returned function.
func keyedMAC(key []byte) macFunc {
	return func(label string, transcript []byte) ([]byte, error) {
		return MAC(key, label, transcript)
	}
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type helloResult struct {
	Protocol    string   `json:"protocol"`
	Profiles    []string `json:"profiles"`
	Encodings   []string `json:"encodings"`
	ServerNonce string   `json:"serverNonce"`
	ServerProof string   `json:"serverProof"`
}

type authResult struct {
	SessionID string         `json:"sessionId"`
	Limits    jsontext.Value `json:"limits"`
}

func marshalResult(id jsontext.Value, result any) ([]byte, error) {
	body, err := jsonv2.Marshal(result)
	if err != nil {
		return nil, err
	}
	out, err := jsonv2.Marshal(struct {
		JSONRPC string         `json:"jsonrpc"`
		ID      jsontext.Value `json:"id"`
		Result  jsontext.Value `json:"result"`
	}{JSONRPC: "2.0", ID: id, Result: jsontext.Value(body)})
	return out, err
}

func selectOffer(hello Hello, p Protocol) (string, []string, []string, error) {
	protocol := ""
	for _, s := range hello.Protocols {
		if contains(p.Protocols, s) {
			protocol = s
			break
		}
	}
	if protocol == "" {
		return "", nil, nil, ErrClosed
	}
	return protocol, intersect(hello.Profiles, p.Profiles), intersect(hello.Encodings, p.Encodings), nil
}

func intersect(offered, allowed []string) []string {
	var out []string
	for _, s := range offered {
		if contains(allowed, s) {
			out = append(out, s)
		}
	}
	return out
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

func validateHello(h Hello) error {
	if err := validateList(h.Protocols); err != nil {
		return err
	}
	if err := validateList(h.Profiles); err != nil {
		return err
	}
	if err := validateList(h.Encodings); err != nil {
		return err
	}
	if !hex32(h.GrantID) || !hex64(h.ClientNonce) {
		return ErrClosed
	}
	return nil
}

func validateList(ss []string) error {
	if len(ss) < 1 || len(ss) > 8 {
		return ErrClosed
	}
	for _, s := range ss {
		if len(s) < 1 || len(s) > 32 {
			return ErrClosed
		}
	}
	return nil
}

func hex32(s string) bool { return len(s) == 32 && hexOnly(s) }
func hex64(s string) bool { return len(s) == 64 && hexOnly(s) }

func hexOnly(s string) bool {
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f':
		default:
			return false
		}
	}
	return true
}

type envelope struct {
	Method string
	Params []byte
	ID     jsontext.Value
}

func isBatch(body []byte) bool {
	trimmed := bytes.TrimSpace(body)
	return len(trimmed) > 0 && trimmed[0] == '['
}

func parseEnvelope(body []byte) (envelope, bool, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(body))
	tok, err := dec.ReadToken()
	if err != nil || tok.Kind() != jsontext.KindBeginObject {
		return envelope{}, false, ErrClosed
	}
	var env envelope
	hasID := false
	for dec.PeekKind() != jsontext.KindEndObject {
		key, err := dec.ReadToken()
		if err != nil || key.Kind() != jsontext.KindString {
			return envelope{}, false, ErrClosed
		}
		switch key.String() {
		case "jsonrpc":
			if _, err := dec.ReadValue(); err != nil {
				return envelope{}, false, err
			}
		case "id":
			val, err := dec.ReadValue()
			if err != nil {
				return envelope{}, false, err
			}
			hasID = true
			env.ID = append(jsontext.Value(nil), val...)
		case "method":
			mt, err := dec.ReadToken()
			if err != nil || mt.Kind() != jsontext.KindString {
				return envelope{}, false, ErrClosed
			}
			env.Method = mt.String()
		case "params":
			val, err := dec.ReadValue()
			if err != nil {
				return envelope{}, false, err
			}
			env.Params = append([]byte(nil), val...)
		default:
			return envelope{}, false, ErrClosed
		}
	}
	if _, err := dec.ReadToken(); err != nil {
		return envelope{}, false, err
	}
	if env.Method == "" || len(env.Params) == 0 {
		return envelope{}, false, ErrClosed
	}
	return env, !hasID, nil
}
