package handshake

// Tests of 0044-MADR Appendix A.6.1, the contract HFSC and CSSA share: rows
// G34 to G41 and G44, with G37's and G38's record pass 21 tests. HFSC's own
// tests (handshake_test.go, fuzz_test.go) are unchanged and run beside these.

import (
	"bytes"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"strings"
	"testing"
	"time"
)

var extNow = time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)

const (
	knownID   = "00112233445566778899aabbccddeeff"
	unknownID = "ffeeddccbbaa99887766554433221100"
	v1Secret  = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8"
)

// counting is a Lookup that counts its calls and knows knownID only.
type counting struct{ calls int }

func (c *counting) lookup(id string) (Grant, bool) {
	c.calls++
	if id != knownID {
		return Grant{}, false
	}
	return Grant{ID: id, Secret: v1Secret, Expires: extNow.Add(time.Hour), Ext: "entry"}, true
}

// extMember is the test protocol's own hello member, decoded into Hello.Ext.
type extMember struct{ Extra string }

// decodeExt is a test protocol's DecodeHello: A.6's members plus "extra",
// unknown members refused.
func decodeExt(params []byte) (Hello, error) {
	var w struct {
		Protocols   []string `json:"protocols"`
		Profiles    []string `json:"profiles"`
		Encodings   []string `json:"encodings"`
		GrantID     string   `json:"grantId"`
		ClientNonce string   `json:"clientNonce"`
		Extra       string   `json:"extra"`
	}
	if err := jsonv2.Unmarshal(params, &w, jsonv2.RejectUnknownMembers(true)); err != nil {
		return Hello{}, err
	}
	return Hello{Protocols: w.Protocols, Profiles: w.Profiles, Encodings: w.Encodings, GrantID: w.GrantID,
		ClientNonce: w.ClientNonce, Ext: extMember{Extra: w.Extra}}, nil
}

// extendExt is X = LP(extra), from Hello.Ext.
func extendExt(h Hello, _ Result) ([]byte, error) {
	m, _ := h.Ext.(extMember)
	return AppendLP(nil, []byte(m.Extra))
}

func extHello(grant, extra string) Hello {
	return Hello{Protocols: []string{"hfsc/1"}, Profiles: []string{"jsonrpc", "spool"}, Encodings: []string{"identity"},
		GrantID: grant, ClientNonce: strings.Repeat("aa", 32), Ext: extMember{Extra: extra}}
}

// frame is one JSON-RPC request frame with a string id.
func frame(t *testing.T, id, method string, params any) []byte {
	t.Helper()
	p, err := jsonv2.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	body, err := jsonv2.Marshal(struct {
		JSONRPC string         `json:"jsonrpc"`
		ID      string         `json:"id"`
		Method  string         `json:"method"`
		Params  jsontext.Value `json:"params"`
	}{JSONRPC: "2.0", ID: id, Method: method, Params: jsontext.Value(p)})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// a6Params is a hello's params with A.6's members only.
func a6Params(h Hello) map[string]any {
	return map[string]any{"protocols": h.Protocols, "profiles": h.Profiles, "encodings": h.Encodings,
		"grantId": h.GrantID, "clientNonce": h.ClientNonce}
}

// extParams is a hello's params with the test member.
func extParams(h Hello) map[string]any {
	m, _ := h.Ext.(extMember)
	return map[string]any{"protocols": h.Protocols, "profiles": h.Profiles, "encodings": h.Encodings,
		"grantId": h.GrantID, "clientNonce": h.ClientNonce, "extra": m.Extra}
}

func machine(p Protocol, l Lookup) *Machine {
	m := NewMachine(p, l, func() time.Time { return extNow })
	m.Accept(extNow)
	return m
}

// replyOf decodes a hello reply's result and proof.
func replyOf(t *testing.T, reply []byte) (Result, string) {
	t.Helper()
	var env struct {
		Result struct {
			Protocol    string   `json:"protocol"`
			Profiles    []string `json:"profiles"`
			Encodings   []string `json:"encodings"`
			ServerNonce string   `json:"serverNonce"`
			ServerProof string   `json:"serverProof"`
		} `json:"result"`
	}
	if err := jsonv2.Unmarshal(reply, &env); err != nil {
		t.Fatalf("hello reply %s: %v", reply, err)
	}
	r := env.Result
	return Result{Protocol: r.Protocol, Profiles: r.Profiles, Encodings: r.Encodings, ServerNonce: r.ServerNonce}, r.ServerProof
}

// auth is the client's auth frame for a hello reply, proven with key.
func auth(t *testing.T, p Protocol, h Hello, key []byte, reply []byte) []byte {
	t.Helper()
	result, _ := replyOf(t, reply)
	tr, err := Transcript(p.Labels, h, result, p.Extend)
	if err != nil {
		t.Fatal(err)
	}
	mac, err := MAC(key, p.Labels.ClientProof, tr)
	if err != nil {
		t.Fatal(err)
	}
	return frame(t, "a-1", p.AuthMethod, map[string]string{"clientProof": hex.EncodeToString(mac)})
}

func extKey() []byte {
	k := make([]byte, 32)
	for i := range k {
		k[i] = byte(i)
	}
	return k
}

// TestProtocolDefaultsAreHFSC is row G34: every A.6.1 setting of
// HFSCProtocol() is zero, Hello encodes A.3's members only, and HFSC's
// selection still intersects.
func TestProtocolDefaultsAreHFSC(t *testing.T) {
	p := HFSCProtocol()
	if p.Selection != SelectIntersect {
		t.Errorf("FAIL HFSCProtocol().Selection = %d, want SelectIntersect", p.Selection)
	}
	for name, set := range map[string]bool{
		"DecodeHello": p.DecodeHello != nil, "PreLookup": p.PreLookup != nil, "UsableHello": p.UsableHello != nil,
		"Authorize": p.Authorize != nil, "Extend": p.Extend != nil, "Usable": p.Usable != nil,
	} {
		if set {
			t.Errorf("FAIL HFSCProtocol().%s is set", name)
		}
	}
	h := extHello(knownID, "")
	h.Ext = nil
	got, err := jsonv2.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"protocols":["hfsc/1"],"profiles":["jsonrpc","spool"],"encodings":["identity"],"grantId":"` + knownID +
		`","clientNonce":"` + strings.Repeat("aa", 32) + `"}`
	if string(got) != want {
		t.Errorf("FAIL Hello encodes %s, want A.3's members only: %s", got, want)
	}
	withExt := h
	withExt.Ext = extMember{Extra: "x"}
	if gotExt, _ := jsonv2.Marshal(withExt); string(gotExt) != want {
		t.Errorf("FAIL Hello.Ext is encoded: %s", gotExt)
	}
	// A hello offering encodings ["identity","x"] still gets ["identity"].
	offer := map[string]any{"protocols": h.Protocols, "profiles": h.Profiles, "encodings": []string{"identity", "x"},
		"grantId": knownID, "clientNonce": h.ClientNonce}
	var c counting
	reply, closeConn, err := machine(p, c.lookup).Frame(extNow, frame(t, "h-1", p.HelloMethod, offer))
	if err != nil || closeConn || reply == nil {
		t.Fatalf("FAIL HFSC hello offering an unlisted encoding: close=%v err=%v", closeConn, err)
	}
	if r, _ := replyOf(t, reply); len(r.Encodings) != 1 || r.Encodings[0] != "identity" {
		t.Errorf("FAIL HFSC's result encodings = %v, want [identity] (intersection)", r.Encodings)
	}
}

// TestExtensionAppendedAfterServerNonce is row G35: T = T_A6 ‖ X, X after
// result.serverNonce, and the Machine's proof is over that T.
func TestExtensionAppendedAfterServerNonce(t *testing.T) {
	h, r := extHello(knownID, ""), Result{Protocol: "hfsc/1", Profiles: []string{"jsonrpc", "spool"},
		Encodings: []string{"identity"}, ServerNonce: strings.Repeat("bb", 32)}
	two := func(Hello, Result) ([]byte, error) {
		x, err := AppendLP(nil, []byte("member-a"))
		if err != nil {
			return nil, err
		}
		return AppendLP(x, []byte("b"))
	}
	base, err := Transcript(HFSCLabels(), h, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Transcript(HFSCLabels(), h, r, two)
	if err != nil {
		t.Fatal(err)
	}
	want := append(bytes.Clone(base), 0, 0, 0, 8)
	want = append(want, "member-a"...)
	want = append(want, 0, 0, 0, 1, 'b')
	if !bytes.Equal(got, want) {
		t.Fatalf("FAIL T with a two-member Extend:\n got %x\nwant %x", got, want)
	}
	if l, err := AppendList(nil, []string{"ab", "c"}); err != nil || !bytes.Equal(l, []byte{0, 0, 0, 2, 0, 0, 0, 2, 'a', 'b', 0, 0, 0, 1, 'c'}) {
		t.Fatalf("FAIL AppendList = %x, %v", l, err)
	}
	// Through the Machine: the hello reply's proof is over T_A6 ‖ X.
	p := HFSCProtocol()
	p.Extend = two
	var c counting
	hello := extHello(knownID, "")
	hello.Ext = nil
	reply, closeConn, err := machine(p, c.lookup).Frame(extNow, frame(t, "h-1", p.HelloMethod, a6Params(hello)))
	if err != nil || closeConn {
		t.Fatalf("FAIL hello: close=%v err=%v", closeConn, err)
	}
	res, proof := replyOf(t, reply)
	full, err := Transcript(HFSCLabels(), hello, res, two)
	if err != nil {
		t.Fatal(err)
	}
	mac, err := MAC(extKey(), HFSCLabels().ServerProof, full)
	if err != nil {
		t.Fatal(err)
	}
	if !Verify(proof, mac) {
		t.Fatal("FAIL the Machine's serverProof is not over T_A6 ‖ X")
	}
}

// TestExtensionElementBound is row G35's bound: an X element over 4096 bytes
// is ErrTranscript; the Machine closes the hello with no response and the
// Client sends nothing.
func TestExtensionElementBound(t *testing.T) {
	if _, err := AppendLP(nil, make([]byte, 4096)); err != nil {
		t.Fatalf("FAIL a 4096-byte element refused: %v", err)
	}
	if _, err := AppendLP(nil, make([]byte, 4097)); !errors.Is(err, ErrTranscript) {
		t.Fatalf("FAIL a 4097-byte element: err = %v, want ErrTranscript", err)
	}
	p := HFSCProtocol()
	p.DecodeHello, p.Extend = decodeExt, extendExt
	h := extHello(knownID, strings.Repeat("x", 4097))
	var c counting
	reply, closeConn, err := machine(p, c.lookup).Frame(extNow, frame(t, "h-1", p.HelloMethod, extParams(h)))
	if reply != nil || !closeConn || err == nil {
		t.Errorf("FAIL a 4097-byte X member: reply=%s close=%v err=%v, want a close with no response", reply, closeConn, err)
	}
	sent := 0
	cl := &Client{Protocol: p, Key: extKey(), Hello: h}
	r := Result{Protocol: "hfsc/1", Profiles: h.Profiles, Encodings: h.Encodings, ServerNonce: strings.Repeat("bb", 32)}
	err = cl.OnResult(r, strings.Repeat("00", 32), func([]byte) error { sent++; return nil })
	if !errors.Is(err, ErrTranscript) || sent != 0 {
		t.Errorf("FAIL the client with a 4097-byte X member: err=%v sent=%d, want ErrTranscript and nothing sent", err, sent)
	}
}

// TestProtocolDecodesHello is row G36: DecodeHello's Hello.Ext reaches
// PreLookup, UsableHello, Extend and Authorize; an unknown member closes
// with no response and no lookup.
func TestProtocolDecodesHello(t *testing.T) {
	seen := map[string]string{}
	note := func(hook string, h Hello) {
		m, _ := h.Ext.(extMember)
		seen[hook] = m.Extra
	}
	p := HFSCProtocol()
	p.DecodeHello = decodeExt
	p.PreLookup = func(h Hello) *Refusal { note("PreLookup", h); return nil }
	p.UsableHello = func(found bool, g Grant, h Hello, _ Result, now time.Time) bool {
		note("UsableHello", h)
		return found && now.Before(g.Expires)
	}
	p.Extend = func(h Hello, r Result) ([]byte, error) { note("Extend", h); return extendExt(h, r) }
	p.Authorize = func(ac AuthContext) (Admission, error) {
		note("Authorize", ac.Hello)
		return Admission{Result: jsontext.Value(`{"sessionId":"` + ac.SessionID + `"}`)}, nil
	}
	h := extHello(knownID, "member")
	var c counting
	m := machine(p, c.lookup)
	reply, closeConn, err := m.Frame(extNow, frame(t, "h-1", p.HelloMethod, extParams(h)))
	if err != nil || closeConn {
		t.Fatalf("FAIL hello with the protocol's member: close=%v err=%v", closeConn, err)
	}
	authed, closeConn, err := m.Frame(extNow, auth(t, p, h, extKey(), reply))
	if err != nil || closeConn || authed == nil {
		t.Fatalf("FAIL auth: close=%v err=%v", closeConn, err)
	}
	for _, hook := range []string{"PreLookup", "UsableHello", "Extend", "Authorize"} {
		if seen[hook] != "member" {
			t.Errorf("FAIL %s saw Hello.Ext %q, want the decoded member", hook, seen[hook])
		}
	}
	params := extParams(h)
	params["grantId2"] = knownID
	before := c.calls
	reply, closeConn, err = machine(p, c.lookup).Frame(extNow, frame(t, "h-2", p.HelloMethod, params))
	if reply != nil || !closeConn || err == nil || c.calls != before {
		t.Errorf("FAIL an unknown member: reply=%s close=%v err=%v lookups=%d, want a close, no reply and no lookup", reply, closeConn, err, c.calls-before)
	}
}

// usableCall is one UsableHello call as the hook saw it.
type usableCall struct {
	found    bool
	grantID  string
	extra    string
	profiles []string
}

// TestUsableSeesHelloAndProfile is row G37: UsableHello is called once per
// decoded hello, after the selection, for an unknown credential too.
func TestUsableSeesHelloAndProfile(t *testing.T) {
	for _, tc := range []struct {
		name  string
		grant string
		found bool
	}{{"known", knownID, true}, {"unknown", unknownID, false}} {
		var calls []usableCall
		p := HFSCProtocol()
		p.DecodeHello = decodeExt
		p.UsableHello = func(found bool, g Grant, h Hello, r Result, _ time.Time) bool {
			m, _ := h.Ext.(extMember)
			calls = append(calls, usableCall{found, g.ID, m.Extra, r.Profiles})
			return found
		}
		h := extHello(tc.grant, "member")
		h.Profiles = []string{"jsonrpc", "other", "spool"}
		var c counting
		if _, closeConn, err := machine(p, c.lookup).Frame(extNow, frame(t, "h-1", p.HelloMethod, extParams(h))); err != nil || closeConn {
			t.Fatalf("FAIL %s: hello closed: %v", tc.name, err)
		}
		if len(calls) != 1 {
			t.Fatalf("FAIL %s: UsableHello called %d times, want 1", tc.name, len(calls))
		}
		got := calls[0]
		wantID := ""
		if tc.found {
			wantID = knownID
		}
		if got.found != tc.found || got.grantID != wantID || got.extra != "member" ||
			strings.Join(got.profiles, ",") != "jsonrpc,spool" {
			t.Errorf("FAIL %s: UsableHello saw %+v, want found=%v grant=%q, Ext member, the selected profiles [jsonrpc spool]", tc.name, got, tc.found, wantID)
		}
	}
}

// TestUnknownCredentialNeverUsable is G37's record pass 21 case: usable :=
// found && UsableHello(...). The lookup here reports "not found" while
// returning a grant that holds a valid secret, so only found stops a key.
func TestUnknownCredentialNeverUsable(t *testing.T) {
	calls := 0
	always := HFSCProtocol()
	always.UsableHello = func(bool, Grant, Hello, Result, time.Time) bool { calls++; return true }
	liar := func(id string) (Grant, bool) {
		return Grant{ID: id, Secret: v1Secret, Expires: extNow.Add(time.Hour)}, false
	}
	h := extHello(unknownID, "")
	h.Ext = nil
	m := machine(always, liar)
	reply, closeConn, err := m.Frame(extNow, frame(t, "h-1", always.HelloMethod, a6Params(h)))
	if err != nil || closeConn || calls != 1 {
		t.Fatalf("FAIL unknown credential hello: close=%v err=%v calls=%d, want a reply and one call", closeConn, err, calls)
	}
	never := HFSCProtocol()
	never.UsableHello = func(bool, Grant, Hello, Result, time.Time) bool { return false }
	var c counting
	known := h
	known.GrantID = knownID
	ref, _, err := machine(never, c.lookup).Frame(extNow, frame(t, "h-1", never.HelloMethod, a6Params(known)))
	if err != nil {
		t.Fatal(err)
	}
	if len(reply) != len(ref) {
		t.Errorf("FAIL the unknown credential's reply is %d bytes, an unusable known one's %d", len(reply), len(ref))
	}
	gotRes, gotProof := replyOf(t, reply)
	refRes, refProof := replyOf(t, ref)
	if len(gotProof) != len(refProof) || strings.Join(gotRes.Profiles, ",") != strings.Join(refRes.Profiles, ",") ||
		len(gotRes.ServerNonce) != len(refRes.ServerNonce) {
		t.Errorf("FAIL reply shapes differ: %+v / %+v", gotRes, refRes)
	}
	authed, closeConn, _ := m.Frame(extNow, auth(t, always, h, extKey(), reply))
	if authed != nil || !closeConn {
		t.Errorf("FAIL the unknown credential's auth under the grant's own key got reply=%s close=%v, want a close with no response", authed, closeConn)
	}
}

// echoProtocol is a test protocol under SelectEcho with CSSA-like settings.
func echoProtocol() Protocol {
	p := HFSCProtocol()
	p.Selection = SelectEcho
	p.Profiles = []string{"default", "logs"}
	p.Encodings = []string{"identity"}
	return p
}

// TestSelectEchoesOffer is row G38: SelectEcho returns the offer, copied,
// for a known, an unknown and an unusable credential alike.
func TestSelectEchoesOffer(t *testing.T) {
	p := echoProtocol()
	for _, tc := range []struct {
		name  string
		grant string
		prof  []string
	}{
		{"known default", knownID, []string{"default"}},
		{"unknown logs", unknownID, []string{"logs"}},
		{"known both, reordered", knownID, []string{"logs", "default"}},
	} {
		h := extHello(tc.grant, "")
		h.Ext, h.Profiles = nil, tc.prof
		var c counting
		reply, closeConn, err := machine(p, c.lookup).Frame(extNow, frame(t, "h-1", p.HelloMethod, a6Params(h)))
		if err != nil || closeConn {
			t.Fatalf("FAIL %s: close=%v err=%v", tc.name, closeConn, err)
		}
		if r, _ := replyOf(t, reply); strings.Join(r.Profiles, ",") != strings.Join(tc.prof, ",") || strings.Join(r.Encodings, ",") != "identity" {
			t.Errorf("FAIL %s: result %v %v, want the offer %v [identity]", tc.name, r.Profiles, r.Encodings, tc.prof)
		}
	}
	// An unusable credential (here: expired) gets the same selection.
	expired := func(id string) (Grant, bool) {
		return Grant{ID: id, Secret: v1Secret, Expires: extNow.Add(-time.Hour)}, true
	}
	h := extHello(knownID, "")
	h.Ext, h.Profiles = nil, []string{"logs"}
	reply, closeConn, err := machine(p, expired).Frame(extNow, frame(t, "h-1", p.HelloMethod, a6Params(h)))
	if err != nil || closeConn {
		t.Fatalf("FAIL unusable: close=%v err=%v", closeConn, err)
	}
	if r, _ := replyOf(t, reply); strings.Join(r.Profiles, ",") != "logs" {
		t.Errorf("FAIL unusable credential's selection %v, want [logs]", r.Profiles)
	}
	// The selection does not alias the hello.
	hello := Hello{Protocols: []string{"hfsc/1"}, Profiles: []string{"logs"}, Encodings: []string{"identity"}}
	_, prof, enc, err := selectOffer(hello, p)
	if err != nil {
		t.Fatal(err)
	}
	hello.Profiles[0], hello.Encodings[0] = "changed", "changed"
	if prof[0] != "logs" || enc[0] != "identity" {
		t.Errorf("FAIL the echoed selection aliases the hello: %v %v", prof, enc)
	}
	// Echo never answers an offer the settings do not fully list with a
	// subset of it (an intersection would).
	partial := Hello{Protocols: []string{"hfsc/1"}, Profiles: []string{"logs", "other"}, Encodings: []string{"identity"}}
	if _, got, _, err := selectOffer(partial, p); err == nil {
		t.Errorf("FAIL an offer with an unlisted profile was answered with %v", got)
	}
}

// TestSelectEchoRefusesUnlistedOrRepeated is G38's record pass 21 case: an
// unlisted or repeated profile or encoding closes before the lookup, the
// same for every credential.
func TestSelectEchoRefusesUnlistedOrRepeated(t *testing.T) {
	p := echoProtocol()
	for _, tc := range []struct {
		name string
		prof []string
		enc  []string
	}{
		{"an unlisted profile", []string{"spool"}, []string{"identity"}},
		{"an unlisted encoding", []string{"default"}, []string{"deflate"}},
		{"a repeated profile", []string{"default", "default"}, []string{"identity"}},
		{"a repeated encoding", []string{"logs"}, []string{"identity", "identity"}},
	} {
		for _, grant := range []string{knownID, unknownID} {
			h := extHello(grant, "")
			h.Ext, h.Profiles, h.Encodings = nil, tc.prof, tc.enc
			var c counting
			reply, closeConn, _ := machine(p, c.lookup).Frame(extNow, frame(t, "h-1", p.HelloMethod, a6Params(h)))
			if reply != nil || !closeConn || c.calls != 0 {
				t.Errorf("FAIL %s, credential %s: reply=%s close=%v lookups=%d, want a close, no reply, no lookup", tc.name, grant[:4], reply, closeConn, c.calls)
			}
		}
	}
}

// TestClientRequiresEchoedProfiles is row G39: under SelectEcho the client
// sends no auth unless result.profiles equals its offer; under
// SelectIntersect the subset check is unchanged.
func TestClientRequiresEchoedProfiles(t *testing.T) {
	p := echoProtocol()
	offer := Hello{Protocols: []string{"hfsc/1"}, Profiles: []string{"default", "logs"}, Encodings: []string{"identity"},
		GrantID: knownID, ClientNonce: strings.Repeat("aa", 32)}
	proven := func(proto Protocol, h Hello, r Result) string {
		tr, err := Transcript(proto.Labels, h, r, proto.Extend)
		if err != nil {
			t.Fatal(err)
		}
		mac, err := MAC(extKey(), proto.Labels.ServerProof, tr)
		if err != nil {
			t.Fatal(err)
		}
		return hex.EncodeToString(mac)
	}
	for _, tc := range []struct {
		name string
		got  []string
	}{
		{"empty", []string{}},
		{"a subset", []string{"default"}},
		{"reordered", []string{"logs", "default"}},
		{"longer", []string{"default", "logs", "default"}},
	} {
		for _, commit := range []bool{false, true} {
			r := Result{Protocol: "hfsc/1", Profiles: tc.got, Encodings: []string{"identity"}, ServerNonce: strings.Repeat("bb", 32)}
			sent := 0
			c := &Client{Protocol: p, Key: extKey(), Hello: offer, CommitSent: commit}
			err := c.OnResult(r, proven(p, offer, r), func([]byte) error { sent++; return nil })
			want := ErrUnavailable
			if commit {
				want = ErrUncertain
			}
			if !errors.Is(err, want) || sent != 0 {
				t.Errorf("FAIL %s (commit sent %v): err=%v sent=%d, want %v and no auth", tc.name, commit, err, sent, want)
			}
		}
	}
	r := Result{Protocol: "hfsc/1", Profiles: []string{"default", "logs"}, Encodings: []string{"identity"}, ServerNonce: strings.Repeat("bb", 32)}
	sent := 0
	c := &Client{Protocol: p, Key: extKey(), Hello: offer}
	if err := c.OnResult(r, proven(p, offer, r), func([]byte) error { sent++; return nil }); err != nil || sent != 1 {
		t.Errorf("FAIL the echoed result was refused: err=%v sent=%d", err, sent)
	}
	inter := HFSCProtocol()
	sub := Result{Protocol: "hfsc/1", Profiles: []string{"default"}, Encodings: []string{"identity"}, ServerNonce: strings.Repeat("bb", 32)}
	sent = 0
	c = &Client{Protocol: inter, Key: extKey(), Hello: offer}
	if err := c.OnResult(sub, proven(inter, offer, sub), func([]byte) error { sent++; return nil }); err != nil || sent != 1 {
		t.Errorf("FAIL under SelectIntersect a subset result was refused: err=%v sent=%d", err, sent)
	}
}

// refusalOf decodes a JSON-RPC error reply.
func refusalOf(t *testing.T, reply []byte) (string, Refusal) {
	t.Helper()
	var env struct {
		ID    string   `json:"id"`
		Error *Refusal `json:"error"`
	}
	if err := jsonv2.Unmarshal(reply, &env); err != nil || env.Error == nil {
		t.Fatalf("not an error reply: %s (%v)", reply, err)
	}
	return env.ID, *env.Error
}

// TestPreLookupRefusalBeforeLookup is row G40: PreLookup's refusal is a
// JSON-RPC error reply with the hello's id, then a close, with no lookup.
func TestPreLookupRefusalBeforeLookup(t *testing.T) {
	p := HFSCProtocol()
	p.DecodeHello = decodeExt
	p.PreLookup = func(h Hello) *Refusal {
		if m, _ := h.Ext.(extMember); m.Extra == "stale" {
			return &Refusal{Code: 3002, Message: "schema_mismatch", Data: jsontext.Value(`{"reason":"schema_mismatch"}`)}
		}
		return nil
	}
	var replies [][]byte
	for _, grant := range []string{knownID, unknownID} {
		var c counting
		reply, closeConn, err := machine(p, c.lookup).Frame(extNow, frame(t, "h-7", p.HelloMethod, extParams(extHello(grant, "stale"))))
		if err != nil || !closeConn || reply == nil || c.calls != 0 {
			t.Fatalf("FAIL credential %s: reply=%s close=%v err=%v lookups=%d, want a reply, a close and no lookup", grant[:4], reply, closeConn, err, c.calls)
		}
		id, ref := refusalOf(t, reply)
		if id != "h-7" || ref.Code != 3002 || ref.Message != "schema_mismatch" {
			t.Errorf("FAIL the refusal: id %q code %d message %q", id, ref.Code, ref.Message)
		}
		replies = append(replies, reply)
	}
	if !bytes.Equal(replies[0], replies[1]) {
		t.Errorf("FAIL a known and an unknown credential got different refusals:\n%s\n%s", replies[0], replies[1])
	}
}

// authProtocol is a test protocol whose Authorize counts its calls and
// answers with ans.
func authProtocol(calls *int, ans func(AuthContext) (Admission, error)) Protocol {
	p := HFSCProtocol()
	p.DecodeHello = decodeExt
	p.Authorize = func(ac AuthContext) (Admission, error) { *calls++; return ans(ac) }
	return p
}

// TestAuthorizeShapesResultAfterProof is row G41: Authorize runs once after
// the proof; its Result is the auth result, its Refusal an error reply with
// the auth's id then a close, its error a close with no response.
func TestAuthorizeShapesResultAfterProof(t *testing.T) {
	var seen AuthContext
	calls := 0
	p := authProtocol(&calls, func(ac AuthContext) (Admission, error) {
		seen = ac
		return Admission{Result: jsontext.Value(`{"sessionId":"` + ac.SessionID + `","generation":"g1","limits":{}}`)}, nil
	})
	h := extHello(knownID, "member")
	var c counting
	m := machine(p, c.lookup)
	reply, _, err := m.Frame(extNow, frame(t, "h-1", p.HelloMethod, extParams(h)))
	if err != nil {
		t.Fatal(err)
	}
	authed, closeConn, err := m.Frame(extNow, auth(t, p, h, extKey(), reply))
	if err != nil || closeConn || calls != 1 {
		t.Fatalf("FAIL auth: close=%v err=%v calls=%d", closeConn, err, calls)
	}
	var env struct {
		ID     string         `json:"id"`
		Result jsontext.Value `json:"result"`
	}
	if err := jsonv2.Unmarshal(authed, &env); err != nil {
		t.Fatal(err)
	}
	if env.ID != "a-1" || string(env.Result) != `{"sessionId":"`+seen.SessionID+`","generation":"g1","limits":{}}` {
		t.Errorf("FAIL the auth reply %s is not Authorize's result", authed)
	}
	if mem, _ := seen.Hello.Ext.(extMember); seen.Grant.ID != knownID || mem.Extra != "member" || len(seen.SessionID) != 32 ||
		len(seen.Result.ServerNonce) != 64 {
		t.Errorf("FAIL AuthContext = %+v", seen)
	}
	// A refusal after the proof.
	calls = 0
	busy := authProtocol(&calls, func(AuthContext) (Admission, error) {
		return Admission{Refusal: &Refusal{Code: 3001, Message: "busy", Data: jsontext.Value(`{"reason":"busy","retryAfterMs":1000}`)}}, nil
	})
	m = machine(busy, c.lookup)
	reply, _, _ = m.Frame(extNow, frame(t, "h-1", busy.HelloMethod, extParams(h)))
	refused, closeConn, err := m.Frame(extNow, auth(t, busy, h, extKey(), reply))
	if err != nil || !closeConn || refused == nil || calls != 1 {
		t.Fatalf("FAIL a refusal after the proof: reply=%s close=%v err=%v calls=%d", refused, closeConn, err, calls)
	}
	if id, ref := refusalOf(t, refused); id != "a-1" || ref.Code != 3001 {
		t.Errorf("FAIL the refusal: id %q code %d", id, ref.Code)
	}
	// An Authorize error closes with no response.
	failing := authProtocol(&calls, func(AuthContext) (Admission, error) { return Admission{}, errors.New("revoked") })
	m = machine(failing, c.lookup)
	reply, _, _ = m.Frame(extNow, frame(t, "h-1", failing.HelloMethod, extParams(h)))
	if got, closeConn, _ := m.Frame(extNow, auth(t, failing, h, extKey(), reply)); got != nil || !closeConn {
		t.Errorf("FAIL an Authorize error: reply=%s close=%v, want a close with no response", got, closeConn)
	}
}

// TestRefusalOnlyAfterProof is row G41's other half: a wrong proof, or an
// unusable credential, closes with no response and never calls Authorize,
// even when Authorize would refuse everything.
func TestRefusalOnlyAfterProof(t *testing.T) {
	calls := 0
	refuseAll := func(AuthContext) (Admission, error) {
		return Admission{Refusal: &Refusal{Code: 3001, Message: "busy"}}, nil
	}
	p := authProtocol(&calls, refuseAll)
	h := extHello(knownID, "member")
	var c counting
	m := machine(p, c.lookup)
	reply, _, _ := m.Frame(extNow, frame(t, "h-1", p.HelloMethod, extParams(h)))
	wrong := make([]byte, 32)
	if got, closeConn, _ := m.Frame(extNow, auth(t, p, h, wrong, reply)); got != nil || !closeConn || calls != 0 {
		t.Errorf("FAIL a wrong proof: reply=%s close=%v Authorize calls=%d, want a silent close and no call", got, closeConn, calls)
	}
	// An unusable credential proven under the dummy key, which is what keys
	// its hello reply: the proof verifies, and usable alone must close.
	unusable := authProtocol(&calls, refuseAll)
	unusable.UsableHello = func(bool, Grant, Hello, Result, time.Time) bool { return false }
	m = machine(unusable, c.lookup)
	reply, _, _ = m.Frame(extNow, frame(t, "h-1", unusable.HelloMethod, extParams(h)))
	result, _ := replyOf(t, reply)
	tr, err := Transcript(unusable.Labels, h, result, unusable.Extend)
	if err != nil {
		t.Fatal(err)
	}
	dummy, err := unusable.dummyMAC(unusable.Labels.ClientProof, tr)
	if err != nil {
		t.Fatal(err)
	}
	body := frame(t, "a-1", unusable.AuthMethod, map[string]string{"clientProof": hex.EncodeToString(dummy)})
	if got, closeConn, _ := m.Frame(extNow, body); got != nil || !closeConn || calls != 0 {
		t.Errorf("FAIL an unusable credential with a verifying proof: reply=%s close=%v Authorize calls=%d, want a silent close and no call", got, closeConn, calls)
	}
}

// TestHookPanicClosesSilently is row G44: a panic in any hook the Machine
// calls closes with no response, for a known and an unknown credential.
func TestHookPanicClosesSilently(t *testing.T) {
	boom := func() { panic("hook failure") }
	for _, hook := range []string{"DecodeHello", "PreLookup", "UsableHello", "Extend", "Authorize"} {
		for _, grant := range []string{knownID, unknownID} {
			p := HFSCProtocol()
			p.DecodeHello = decodeExt
			switch hook {
			case "DecodeHello":
				p.DecodeHello = func([]byte) (Hello, error) { boom(); return Hello{}, nil }
			case "PreLookup":
				p.PreLookup = func(Hello) *Refusal { boom(); return nil }
			case "UsableHello":
				p.UsableHello = func(bool, Grant, Hello, Result, time.Time) bool { boom(); return true }
			case "Extend":
				p.Extend = func(Hello, Result) ([]byte, error) { boom(); return nil, nil }
			case "Authorize":
				p.Authorize = func(AuthContext) (Admission, error) { boom(); return Admission{}, nil }
			}
			h := extHello(grant, "member")
			var c counting
			m := machine(p, c.lookup)
			reply, closeConn, _ := m.Frame(extNow, frame(t, "h-1", p.HelloMethod, extParams(h)))
			if hook == "Authorize" {
				if closeConn || reply == nil {
					t.Fatalf("FAIL %s, credential %s: the hello closed", hook, grant[:4])
				}
				reply, closeConn, _ = m.Frame(extNow, auth(t, p, h, extKey(), reply))
			}
			if reply != nil || !closeConn {
				t.Errorf("FAIL a panic in %s, credential %s: reply=%s close=%v, want a close with no response", hook, grant[:4], reply, closeConn)
			}
		}
	}
}
