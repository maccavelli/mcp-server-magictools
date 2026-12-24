package handshake

import (
	"encoding/json/jsontext"
	"time"
)

// Labels are the LP-framed ASCII strings of one protocol.
type Labels struct {
	Transcript  string
	ServerProof string
	ClientProof string
	AttachProof string
	SessionKey  string
}

// Hello is the client's offer. JSON names match Appendix A.3. GrantID is
// A.6's credential slot: HFSC's grantId, or the credential ID a protocol's
// DecodeHello puts there (A.6.1).
type Hello struct {
	Protocols   []string `json:"protocols"`
	Profiles    []string `json:"profiles"`
	Encodings   []string `json:"encodings"`
	GrantID     string   `json:"grantId"`
	ClientNonce string   `json:"clientNonce"`
	// Ext holds a protocol's own decoded hello members (A.6.1). It is never
	// encoded, so HFSC's Hello keeps A.3's members only, and it is nil for
	// HFSC.
	Ext any `json:"-"`
}

// Result is the broker's hello reply, without the proof hex. The proof is
// carried beside it so a transcript can be built before the proof exists.
type Result struct {
	Protocol    string   `json:"protocol"`
	Profiles    []string `json:"profiles"`
	Encodings   []string `json:"encodings"`
	ServerNonce string   `json:"serverNonce"`
}

// Grant is what the broker knows about one grant. The secret is the wire
// string; an unusable grant never uses its key.
type Grant struct {
	ID       string
	Secret   string
	Expires  time.Time
	Revoked  bool
	Sessions int
	// Ext carries a protocol's own table entry to UsableHello and Authorize
	// (A.6.1). Nil for HFSC.
	Ext any
}

// Selection is the profile rule of A.6.1: how a hello's offer becomes the
// result's protocol, profiles and encodings.
type Selection int

const (
	// SelectIntersect is A.6's rule and the zero value: the first offered
	// protocol the settings list, and the offered profiles and encodings the
	// settings list, in offer order.
	SelectIntersect Selection = iota
	// SelectEcho takes the first offered protocol the settings list and
	// copies the offer's profiles and encodings. An entry the settings do not
	// list, or one offered twice, closes the hello before the lookup.
	SelectEcho
)

// Refusal is a JSON-RPC error object a protocol sends instead of a result
// (A.6.1): before the lookup from PreLookup, or after the proof from
// Authorize. The connection closes after it.
type Refusal struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    jsontext.Value `json:"data,omitzero"`
}

// AuthContext is what Authorize sees: the grant the hello's lookup found,
// the decoded hello, the selected result and the session ID the Machine
// drew. The grant may have changed since the hello; a protocol whose
// credentials change re-reads its own table (A.6.1, row G41).
type AuthContext struct {
	Grant     Grant
	Hello     Hello
	Result    Result
	SessionID string
}

// Admission is Authorize's answer: a Result sent as the auth result, or a
// Refusal sent as a JSON-RPC error reply followed by a close.
type Admission struct {
	Result  jsontext.Value
	Refusal *Refusal
}

// Protocol is one listener's handshake settings.
type Protocol struct {
	HelloMethod         string
	AuthMethod          string
	Labels              Labels
	Protocols           []string
	Profiles            []string
	Encodings           []string
	FirstFrame          time.Duration
	Handshake           time.Duration
	PreAuth             int
	MaxSessions         int
	CloseOnNotification bool
	// Limits is copied into the auth result. Nil selects a zero informational object.
	Limits jsontext.Value
	// Usable overrides the default predicate. Nil uses the HFSC rule.
	Usable func(Grant, time.Time) bool
	// Extend is appended to A.6's T. Nil adds nothing. A.6.1's X: the
	// protocol's members, each through AppendLP, in its declared order.
	Extend func(Hello, Result) ([]byte, error)

	// The settings below are A.6.1's. Each is zero for HFSC, so HFSC's
	// handshake is A.6's (row G34).

	// Selection is the profile rule; the zero value is SelectIntersect.
	Selection Selection
	// DecodeHello decodes the hello's params against the protocol's schema.
	// Nil decodes Hello with unknown members refused. An error closes with
	// no response.
	DecodeHello func(params []byte) (Hello, error)
	// PreLookup runs after decoding, before selection and the lookup. A
	// non-nil Refusal is sent with the hello's id, then the connection
	// closes. Nil is no step.
	PreLookup func(Hello) *Refusal
	// UsableHello replaces Usable and the HFSC rule. It is called once per
	// decoded hello after the lookup and the selection, found false for an
	// unknown credential. The Machine uses found && UsableHello(...).
	UsableHello func(found bool, g Grant, h Hello, r Result, now time.Time) bool
	// Authorize shapes the auth result, or refuses, once the client proof
	// verified and the credential was usable. An error closes with no
	// response. Nil sends {sessionId, limits}.
	Authorize func(AuthContext) (Admission, error)

	// dummyMAC keys the hello reply when the grant is unknown or unusable, so
	// that reply is computed by the same code for every grant state. Its key
	// is 32 bytes from crypto/rand, drawn once per broker and never disclosed
	// (MADR section 9): the key lives only inside this closure, so neither an
	// accessor nor fmt can print it. A Protocol without one closes every
	// hello.
	dummyMAC macFunc
}

// macFunc is HMAC-SHA-256 under one key, over LP(label) || transcript.
type macFunc func(label string, transcript []byte) ([]byte, error)

// WithDummyKey returns p with a dummy key freshly drawn from crypto/rand. A
// broker calls it once at start and gives that Protocol to every connection's
// Machine; a Protocol built as a literal needs it before use.
func (p Protocol) WithDummyKey() Protocol {
	p.dummyMAC = keyedMAC(newDummyKey())
	return p
}

// HFSCLabels are A.6's labels, including the reserved ones.
func HFSCLabels() Labels {
	return Labels{
		Transcript:  "hfsc/1 transcript",
		ServerProof: "hfsc/1 server proof",
		ClientProof: "hfsc/1 client proof",
		AttachProof: "hfsc/1 attach proof",
		SessionKey:  "hfsc/1 session key",
	}
}

// HFSCProtocol returns HFSC's settings: 2s to the first frame, 10s to
// authenticate, 4 KiB pre-auth frames, 4 sessions, notifications close. Each
// call draws a new dummy key, so a broker calls it once at start and shares
// the result across its connections.
func HFSCProtocol() Protocol {
	return Protocol{
		HelloMethod:         "hfsc.hello",
		AuthMethod:          "hfsc.auth",
		Labels:              HFSCLabels(),
		Protocols:           []string{"hfsc/1"},
		Profiles:            []string{"jsonrpc", "spool"},
		Encodings:           []string{"identity"},
		FirstFrame:          2 * time.Second,
		Handshake:           10 * time.Second,
		PreAuth:             4 << 10,
		MaxSessions:         4,
		CloseOnNotification: true,
	}.WithDummyKey()
}

func (p Protocol) usable(g Grant, now time.Time) bool {
	if p.Usable != nil {
		return p.Usable(g, now)
	}
	return g.ID != "" && !g.Revoked && now.Before(g.Expires) && g.Sessions < p.MaxSessions
}
