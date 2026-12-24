package wire

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
)

// vectorKey is A.9's K = 00 01 02 … 1f.
func vectorKey() []byte {
	k := make([]byte, 32)
	for i := range k {
		k[i] = byte(i)
	}
	return k
}

// vectorHello is A.9's vector hello: profile and producer members per case.
func vectorHello(profile string, ext HelloExt) handshake.Hello {
	return handshake.Hello{Protocols: []string{Protocol}, Profiles: []string{profile}, Encodings: []string{EncodingIdentity},
		GrantID: "00112233445566778899aabbccddeeff", ClientNonce: strings.Repeat("aa", 32), Ext: ext}
}

func vectorResult(profile string) handshake.Result {
	return handshake.Result{Protocol: Protocol, Profiles: []string{profile}, Encodings: []string{EncodingIdentity},
		ServerNonce: strings.Repeat("bb", 32)}
}

type vector struct {
	name            string
	hello           handshake.Hello
	result          handshake.Result
	n               int
	th, server, cli string
	labels          handshake.Labels
	extend          func(handshake.Hello, handshake.Result) ([]byte, error)
}

func mustProtocol(t *testing.T) handshake.Protocol {
	t.Helper()
	p, err := CSSAProtocol()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestCSSAHandshakeVectors is row A1 (and A16's encoding): C1 to C3 of A.9's
// record pass 22, through the committed handshake.Transcript, CSSA's
// Protocol.Extend and handshake.MAC, with 0044's V1 reproduced through the
// same calls as the control.
func TestCSSAHandshakeVectors(t *testing.T) {
	p := mustProtocol(t)
	producer := HelloExt{SchemaHash: strings.Repeat("cc", 32), InstanceID: "0123456789abcdef0123456789abcdef", Interval: 10}
	reader := HelloExt{SchemaHash: strings.Repeat("cc", 32)}
	vectors := []vector{
		{name: "V1 (control)", labels: handshake.HFSCLabels(), n: 297,
			hello: handshake.Hello{Protocols: []string{"hfsc/1"}, Profiles: []string{"jsonrpc", "spool"}, Encodings: []string{"identity"},
				GrantID: "00112233445566778899aabbccddeeff", ClientNonce: strings.Repeat("aa", 32)},
			result: handshake.Result{Protocol: "hfsc/1", Profiles: []string{"jsonrpc", "spool"}, Encodings: []string{"identity"},
				ServerNonce: strings.Repeat("bb", 32)},
			th:     "f09c4d67b0d38355907092c16ed793ec6b4b77527fce3fe55e7ae2df349dd7dc",
			server: "9cc6446b450c561afa0e31c6a3475b33130c68a4ae495604b752cbdef38bf3d9",
			cli:    "79a9a836d3b6aaba43403eb577fd6e1237d1f0da638ab61e6b4e9117dc7f7ef9"},
		{name: "C1 producer", labels: p.Labels, extend: p.Extend, n: 389,
			hello: vectorHello(ProfileDefault, producer), result: vectorResult(ProfileDefault),
			th:     "4843afe8f27dbcba53aabce7ac5c7c8b9f53c6675a9f4910673154f4399db942",
			server: "19a538dda1a2f20230453825e9f68566c4d7a1a4515db04c7648d413f1603552",
			cli:    "cae2eaddec0251098143fbce0b0e6b65108b0eea441a1011c01fae8a127e474d"},
		{name: "C2 reader", labels: p.Labels, extend: p.Extend, n: 355,
			hello: vectorHello(ProfileDefault, reader), result: vectorResult(ProfileDefault),
			th:     "44791795d17459eb13aa0415aba8b5238184936b90687e9e51da8ae0da006477",
			server: "adca878c8dce3bc1acdce5dd4ddee90a2f50e80f0d1f15aef6255a309d333525",
			cli:    "0acb80e30db3dbfe70b9fce6ae0c5f8e23ce671325a4bb3b26bb2f1990f3f391"},
		{name: "C3 producer log session", labels: p.Labels, extend: p.Extend, n: 383,
			hello: vectorHello(ProfileLogs, producer), result: vectorResult(ProfileLogs),
			th:     "8644395d6c38964a722cf94fac5592ab04933ff3413c24735d3ca205fc240418",
			server: "89bbd54a2a98b68d210825b8ccc266ba4d5bca0dfbd88d8eeb5f14c7aaabaaf0",
			cli:    "3e0168b1a56ab2f0e94d7c7383ccd5dcf9850445c58ed6731f5d6324f4c1ca82"},
	}
	for _, v := range vectors {
		tr, err := handshake.Transcript(v.labels, v.hello, v.result, v.extend)
		if err != nil {
			t.Errorf("FAIL %s: transcript: %v", v.name, err)
			continue
		}
		if len(tr) != v.n {
			t.Errorf("FAIL %s: len(T) = %d, want %d", v.name, len(tr), v.n)
		}
		if got := hex.EncodeToString(handshake.TH(tr)); got != v.th {
			t.Errorf("FAIL %s: TH = %s, want %s", v.name, got, v.th)
		}
		server, err := handshake.MAC(vectorKey(), v.labels.ServerProof, tr)
		if err != nil {
			t.Fatal(err)
		}
		client, err := handshake.MAC(vectorKey(), v.labels.ClientProof, tr)
		if err != nil {
			t.Fatal(err)
		}
		if got := hex.EncodeToString(server); got != v.server {
			t.Errorf("FAIL %s: serverProof = %s, want %s", v.name, got, v.server)
		}
		if got := hex.EncodeToString(client); got != v.cli {
			t.Errorf("FAIL %s: clientProof = %s, want %s", v.name, got, v.cli)
		}
	}
}

// TestHandshakeLabelsDistinct is row A1's label rule (0044 G35): every label
// of HFSC and CSSA is non-empty and begins with its protocol's name and one
// space, and all eight are distinct.
func TestHandshakeLabelsDistinct(t *testing.T) {
	h := handshake.HFSCLabels()
	c := mustProtocol(t).Labels
	type label struct{ proto, name, v string }
	all := []label{
		{"hfsc/1", "transcript", h.Transcript}, {"hfsc/1", "server proof", h.ServerProof}, {"hfsc/1", "client proof", h.ClientProof},
		{"hfsc/1", "attach proof", h.AttachProof}, {"hfsc/1", "session key", h.SessionKey},
		{Protocol, "transcript", c.Transcript}, {Protocol, "server proof", c.ServerProof}, {Protocol, "client proof", c.ClientProof},
	}
	seen := map[string]string{}
	for _, l := range all {
		id := l.proto + " " + l.name
		if l.v == "" {
			t.Errorf("FAIL %s: empty label", id)
			continue
		}
		if !strings.HasPrefix(l.v, l.proto+" ") {
			t.Errorf("FAIL %s: label %q does not begin with %q", id, l.v, l.proto+" ")
		}
		if prev, dup := seen[l.v]; dup {
			t.Errorf("FAIL %s: label %q equals %s's", id, l.v, prev)
		}
		seen[l.v] = id
	}
}

// TestHelloMembersInTranscript is row A12: each of schemaHash, instanceId,
// expectedIntervalSeconds and credentialId altered after the proofs were
// computed fails both proofs.
func TestHelloMembersInTranscript(t *testing.T) {
	p := mustProtocol(t)
	ext := HelloExt{SchemaHash: strings.Repeat("cc", 32), InstanceID: "0123456789abcdef0123456789abcdef", Interval: 10}
	hello := vectorHello(ProfileDefault, ext)
	result := vectorResult(ProfileDefault)
	tr, err := handshake.Transcript(p.Labels, hello, result, p.Extend)
	if err != nil {
		t.Fatal(err)
	}
	server, _ := handshake.MAC(vectorKey(), p.Labels.ServerProof, tr)
	client, _ := handshake.MAC(vectorKey(), p.Labels.ClientProof, tr)
	alter := map[string]func(*handshake.Hello){
		"schemaHash": func(h *handshake.Hello) { e := h.Ext.(HelloExt); e.SchemaHash = strings.Repeat("cd", 32); h.Ext = e },
		"instanceId": func(h *handshake.Hello) {
			e := h.Ext.(HelloExt)
			e.InstanceID = "f123456789abcdef0123456789abcdef"
			h.Ext = e
		},
		"expectedIntervalSeconds": func(h *handshake.Hello) { e := h.Ext.(HelloExt); e.Interval = 11; h.Ext = e },
		"credentialId":            func(h *handshake.Hello) { h.GrantID = "f0112233445566778899aabbccddeeff" },
	}
	for _, name := range []string{"schemaHash", "instanceId", "expectedIntervalSeconds", "credentialId"} {
		h := hello
		alter[name](&h)
		tr2, err := handshake.Transcript(p.Labels, h, result, p.Extend)
		if err != nil {
			t.Errorf("FAIL %s: transcript: %v", name, err)
			continue
		}
		s2, _ := handshake.MAC(vectorKey(), p.Labels.ServerProof, tr2)
		c2, _ := handshake.MAC(vectorKey(), p.Labels.ClientProof, tr2)
		if handshake.Verify(hex.EncodeToString(server), s2) {
			t.Errorf("FAIL %s altered after the proofs: the server proof still verifies", name)
		}
		if handshake.Verify(hex.EncodeToString(client), c2) {
			t.Errorf("FAIL %s altered after the proofs: the client proof still verifies", name)
		}
	}
}

// TestSchemaHashWindow (0046 row W3, record pass 30): a protocol built by
// cssaProtocol with the current hash and a synthetic previous one admits both
// at PreLookup and answers any other with 3002, before the credential lookup.
// The previous release's DTO half is vacuous until CSSA's second tag, as
// S24's comparison is.
func TestSchemaHashWindow(t *testing.T) {
	cur, err := SchemaHash()
	if err != nil {
		t.Fatal(err)
	}
	prev := strings.Repeat("0f", 32)
	p, err := cssaProtocol([]string{cur, prev})
	if err != nil {
		t.Fatal(err)
	}
	inst := strings.Repeat("0a", 16)
	hello := func(h string) handshake.Hello {
		return vectorHello(ProfileDefault, HelloExt{SchemaHash: h, InstanceID: inst, Interval: 10})
	}
	for _, h := range []string{cur, prev} {
		if r := p.PreLookup(hello(h)); r != nil {
			t.Errorf("FAIL hash %s refused: %+v", h, r)
		}
	}
	if r := p.PreLookup(hello(strings.Repeat("1e", 32))); r == nil || r.Code != 3002 {
		t.Errorf("FAIL a third hash: %+v, want 3002", r)
	}
	if r := mustProtocol(t).PreLookup(hello(prev)); r == nil || r.Code != 3002 {
		t.Errorf("FAIL CSSAProtocol accepts a hash other than the current release's: %+v", r)
	}
}
