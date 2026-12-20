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

// Hello is the client's offer. JSON names match Appendix A.3.
type Hello struct {
	Protocols   []string `json:"protocols"`
	Profiles    []string `json:"profiles"`
	Encodings   []string `json:"encodings"`
	GrantID     string   `json:"grantId"`
	ClientNonce string   `json:"clientNonce"`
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
	// Extend is appended to A.6's T. Nil adds nothing.
	Extend func(Hello, Result) ([]byte, error)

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
