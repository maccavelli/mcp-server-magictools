package collect

import (
	"encoding/hex"
	jsonv2 "encoding/json/v2"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// countingRig is a rig whose lookups and closes are counted and named.
type countingRig struct {
	*rig
	lookups atomic.Int64
	closes  chan string
}

func newCountingRig(t *testing.T) *countingRig {
	t.Helper()
	cr := &countingRig{closes: make(chan string, 256)}
	cr.rig = newRig(t, func(c *Collector) {
		c.lookups = func() { cr.lookups.Add(1) }
		c.onClose = func(reason string) { cr.closes <- reason }
	})
	return cr
}

// rawHello sends a hello whose params are the given JSON text.
func (cl *client) rawHello(params string) {
	cl.send([]byte(`{"jsonrpc":"2.0","id":"hello","method":"cssa.hello","params":` + params + `}`))
}

// helloText is a hello's params as JSON text, with members replaced, added
// or removed (a value of "" removes the member).
func helloText(credID string, edits map[string]string) string {
	members := []string{"protocols", "profiles", "encodings", "credentialId", "clientNonce", "schemaHash", "instanceId", "expectedIntervalSeconds"}
	vals := map[string]string{
		"protocols": `["cssa/1"]`, "profiles": `["default"]`, "encodings": `["identity"]`, "credentialId": `"` + credID + `"`,
		"clientNonce": `"` + strings.Repeat("ab", 32) + `"`, "schemaHash": `"` + schemaHash() + `"`,
		"instanceId": `"` + instA + `"`, "expectedIntervalSeconds": `10`,
	}
	var extra []string
	for k, v := range edits {
		if _, ok := vals[k]; !ok {
			extra = append(extra, k)
		}
		vals[k] = v
	}
	var parts []string
	for _, k := range append(members, extra...) {
		if v := vals[k]; v != "" {
			parts = append(parts, `"`+k+`":`+v)
		}
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// TestCSSAHelloDecodeCloses is row A24: each hello that fails A.4's
// HelloParams closes with no response, for a known credential and an unknown
// one, before any lookup.
func TestCSSAHelloDecodeCloses(t *testing.T) {
	r := newCountingRig(t)
	known := r.producer("alpha")
	unknown := unknownCred(t)
	cases := map[string]map[string]string{
		"schemaHash missing": {"schemaHash": ""}, "credentialId missing": {"credentialId": ""}, "clientNonce missing": {"clientNonce": ""},
		"credentialId pattern":  {"credentialId": `"` + strings.Repeat("AB", 16) + `"`},
		"clientNonce pattern":   {"clientNonce": `"abc"`},
		"schemaHash pattern":    {"schemaHash": `"` + strings.Repeat("g", 64) + `"`},
		"interval 1":            {"expectedIntervalSeconds": "1"},
		"interval 31":           {"expectedIntervalSeconds": "31"},
		"unknown grantId":       {"grantId": `"` + strings.Repeat("0", 32) + `"`},
		"unknown role":          {"role": `"producer"`},
		"protocols over bound":  {"protocols": `["cssa/1","cssa/1"]`},
		"instanceId over bound": {"instanceId": `"` + strings.Repeat("a", 34) + `"`},
		"interval 10.0":         {"expectedIntervalSeconds": "10.0"},
		"interval 1e1":          {"expectedIntervalSeconds": "1e1"},
		"interval string":       {"expectedIntervalSeconds": `"10"`},
		"interval -0":           {"expectedIntervalSeconds": "-0"},
		"protocols null":        {"protocols": "null"},
		"profiles null":         {"profiles": "null"},
		"encodings null":        {"encodings": "null"},
		"credentialId null":     {"credentialId": "null"},
		"clientNonce null":      {"clientNonce": "null"},
		"schemaHash null":       {"schemaHash": "null"},
		"instanceId null":       {"instanceId": "null"},
		"interval null":         {"expectedIntervalSeconds": "null"},
		"list element null":     {"profiles": "[null]"},
	}
	for name, edits := range cases {
		for _, c := range []cred{known, unknown} {
			cl := r.dial()
			cl.rawHello(helloText(c.id, edits))
			if m, err := cl.read(); err == nil {
				t.Errorf("FAIL %s (credential %s): a reply %+v, want a close with none", name, c.id[:4], m)
			}
		}
	}
	// A duplicate member, which no map can hold.
	for _, c := range []cred{known, unknown} {
		cl := r.dial()
		text := helloText(c.id, nil)
		cl.rawHello(text[:len(text)-1] + `,"schemaHash":"` + schemaHash() + `"}`)
		if m, err := cl.read(); err == nil {
			t.Errorf("FAIL a duplicate schemaHash (credential %s): a reply %+v", c.id[:4], m)
		}
	}
	if n := r.lookups.Load(); n != 0 {
		t.Errorf("FAIL %d credential lookups for hellos that fail HelloParams, want 0", n)
	}
	// The same hello, valid, is answered: the cases above failed on their
	// edit alone.
	cl := r.dial()
	cl.rawHello(helloText(known.id, nil))
	if m, err := cl.read(); err != nil || m.Result == nil {
		t.Errorf("FAIL the valid hello: %+v %v", m, err)
	}
}

// TestSchemaHashMismatch is rows W3 and A26 at the collector: a schemaHash
// outside the accepted set answers a JSON-RPC error with the hello's id and
// 3002, the same for a known and an unknown credential, then the connection
// closes because of the refusal, and no lookup is made.
func TestSchemaHashMismatch(t *testing.T) {
	r := newCountingRig(t)
	for _, c := range []cred{r.producer("alpha"), unknownCred(t), r.reader()} {
		cl := r.dial()
		cl.rawHello(helloText(c.id, map[string]string{"schemaHash": `"` + strings.Repeat("fe", 32) + `"`}))
		m, err := cl.read()
		if err != nil || m.Error == nil || m.Error.Code != int(cssa.CodeSchemaMismatch) || string(m.ID) != `"hello"` {
			t.Errorf("FAIL credential %s: %+v %v, want 3002 to id \"hello\"", c.id[:4], m, err)
			continue
		}
		var d wire.ErrorData
		if jsonv2.Unmarshal(m.Error.Data, &d) != nil || d.Reason != "schema_mismatch" {
			t.Errorf("FAIL the 3002 data %s", m.Error.Data)
		}
		if !cl.closed() {
			t.Errorf("FAIL credential %s: a frame after the 3002", c.id[:4])
		}
		if why := <-r.closes; why != reasonRefusal {
			t.Errorf("FAIL credential %s: the connection closed by %q, want by the refusal", c.id[:4], why)
		}
	}
	if n := r.lookups.Load(); n != 0 {
		t.Errorf("FAIL %d lookups for a schema mismatch, want 0", n)
	}
}

// helloShape is what an observer can compare across hello replies: every
// member but the nonce's and the proof's values.
func helloShape(t *testing.T, m message) string {
	t.Helper()
	var hr wire.HelloResult
	if m.Result == nil || jsonv2.Unmarshal(m.Result, &hr, jsonv2.RejectUnknownMembers(true)) != nil {
		return "no hello result: " + string(m.Result)
	}
	if _, err := hex.DecodeString(hr.ServerNonce); err != nil || len(hr.ServerNonce) != 64 {
		return "serverNonce " + hr.ServerNonce
	}
	if _, err := hex.DecodeString(hr.ServerProof); err != nil || len(hr.ServerProof) != 64 {
		return "serverProof " + hr.ServerProof
	}
	return hr.Protocol + "|" + strings.Join(hr.Profiles, ",") + "|" + strings.Join(hr.Encodings, ",")
}

// TestCSSAProfileSelectionCredentialIndependent is row A14 at the collector:
// the selection equals the offer for an unknown, a revoked, a producer, a
// reader and a control credential, offering ["default"] and ["logs"] each.
func TestCSSAProfileSelectionCredentialIndependent(t *testing.T) {
	r := newRig(t, nil)
	revoked := r.producer("beta")
	r.revoke(revoked.id)
	creds := map[string]helloSpec{
		"unknown":  {cred: unknownCred(t), ext: producerExt(instA, 10)},
		"revoked":  {cred: revoked, ext: producerExt(instA, 10)},
		"producer": {cred: r.producer("alpha"), ext: producerExt(instA, 10)},
		"reader":   {cred: r.reader(), ext: readerExt()},
		"control":  {cred: r.control(), ext: readerExt()},
	}
	for name, h := range creds {
		for _, profile := range []string{wire.ProfileDefault, wire.ProfileLogs} {
			h.profile = profile
			_, m, err := r.dial().sayHello(h)
			if err != nil {
				t.Errorf("FAIL %s offering %s: closed with no hello reply", name, profile)
				continue
			}
			if got, want := helloShape(t, m), "cssa/1|"+profile+"|identity"; got != want {
				t.Errorf("FAIL %s offering %s: selection %q, want %q", name, profile, got, want)
			}
		}
	}
}

// notUsable runs a hello with h and an auth under h's own key; it reports a
// FAIL unless the hello is answered and the auth closes with no response.
func notUsable(t *testing.T, r *rig, name string, h helloSpec) {
	t.Helper()
	out := r.dial().handshake(h)
	if !out.closed || out.result != nil || out.err != nil {
		t.Errorf("FAIL %s: %+v, want the auth closed with no response", name, out)
	}
}

// TestHelloRoleFit is row A16 at the collector: a producer hello with only
// one of instanceId and expectedIntervalSeconds, and a reader or control
// hello with either, is not usable: answered with the dummy key, the auth
// closed with no response.
func TestHelloRoleFit(t *testing.T) {
	r := newRig(t, nil)
	p, rd, ctl := r.producer("alpha"), r.reader(), r.control()
	only := func(c cred, inst string, iv int) helloSpec {
		return helloSpec{cred: c, profile: wire.ProfileDefault, ext: wire.HelloExt{SchemaHash: schemaHash(), InstanceID: inst, Interval: iv}}
	}
	notUsable(t, r, "a producer with instanceId only", only(p, instA, 0))
	notUsable(t, r, "a producer with the interval only", only(p, "", 10))
	notUsable(t, r, "a producer with neither", only(p, "", 0))
	notUsable(t, r, "a reader with instanceId", only(rd, instA, 0))
	notUsable(t, r, "a reader with the interval", only(rd, "", 10))
	notUsable(t, r, "a control with instanceId", only(ctl, instA, 0))
	notUsable(t, r, "a control with both", only(ctl, instA, 10))
	r.session(only(p, instA, 10))
	r.session(only(rd, "", 0))
}

// TestLogsAllowedInUsable is row A17: a log hello with a producer credential
// whose logsAllowed is false is not usable, and its default session is
// unaffected. No v1 spawn mints such a credential, so the test puts one in
// the table.
func TestLogsAllowedInUsable(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	r.c.mu.Lock()
	r.c.creds[p.id].logsAllowed = false
	r.c.mu.Unlock()
	def, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
	notUsable(t, r, "a log hello without logsAllowed", producerHello(p, wire.ProfileLogs, instA))
	if !def.alive(wire.MethodCatalogPut, wire.CatalogPutParams{}) {
		t.Errorf("FAIL the default session after the refused log hello")
	}
	q := r.producer("beta")
	r.session(producerHello(q, wire.ProfileLogs, instB))
}

// TestUnknownGrantSameCodePath is row A18's CSSA cases: an unknown
// credential, a revoked one, a role mismatch, a profile not allowed and logs
// not allowed are answered by one code path: the same hello shape, then the
// auth closed with no response.
func TestUnknownGrantSameCodePath(t *testing.T) {
	r := newRig(t, nil)
	revoked := r.producer("beta")
	r.revoke(revoked.id)
	noLogs := r.producer("gamma")
	r.c.mu.Lock()
	r.c.creds[noLogs.id].logsAllowed = false
	r.c.mu.Unlock()
	cases := map[string]helloSpec{
		"unknown":             producerHello(unknownCred(t), wire.ProfileDefault, instA),
		"revoked":             producerHello(revoked, wire.ProfileDefault, instA),
		"role mismatch":       producerHello(r.reader(), wire.ProfileDefault, instA),
		"profile not allowed": {cred: r.control(), profile: wire.ProfileLogs, ext: readerExt()},
		"logs not allowed":    producerHello(noLogs, wire.ProfileLogs, instA),
	}
	for name, h := range cases {
		_, m, err := r.dial().sayHello(h)
		if err != nil {
			t.Errorf("FAIL %s: closed with no hello reply", name)
			continue
		}
		if got, want := helloShape(t, m), "cssa/1|"+h.profile+"|identity"; got != want {
			t.Errorf("FAIL %s: hello shape %q, want %q", name, got, want)
		}
		notUsable(t, r, name, h)
	}
}

// atCap fills each role's cap: a producer's 10 admissions in 60 s, 8
// reader sessions, 2 control sessions. It returns their hellos.
func atCap(t *testing.T, r *rig) map[string]helloSpec {
	t.Helper()
	p := producerHello(r.producer("alpha"), wire.ProfileDefault, instA)
	for range producerAdmissions {
		r.session(p)
	}
	rd := readerHello(r.reader())
	for range readerSessions {
		r.session(rd)
	}
	ctl := readerHello(r.control())
	for range controlSessions {
		r.session(ctl)
	}
	return map[string]helloSpec{"producer": p, "reader": rd, "control": ctl}
}

// TestBusyOnlyAfterProof is row A25: with each role at its cap, a wrong
// proof closes with no response, never 3001; the right proof gets 3001 busy
// with retryAfterMs, then the close.
func TestBusyOnlyAfterProof(t *testing.T) {
	r := newRig(t, nil)
	for role, h := range atCap(t, r) {
		wrong := h
		wrong.cred = cred{id: h.cred.id, key: unknownCred(t).key}
		if out := r.dial().handshake(wrong); !out.closed || out.err != nil {
			t.Errorf("FAIL %s at its cap, a wrong proof: %+v, want a close with no response", role, out)
		}
		cl := r.dial()
		out := cl.handshake(h)
		if out.err == nil || out.err.Code != int(cssa.CodeBusy) {
			t.Errorf("FAIL %s at its cap, the right proof: %+v, want 3001", role, out)
			continue
		}
		var d wire.ErrorData
		if jsonv2.Unmarshal(out.err.Data, &d) != nil || d.RetryAfterMs <= 0 || d.Reason != "busy" {
			t.Errorf("FAIL %s's 3001 data %s, want busy with retryAfterMs", role, out.err.Data)
		}
		if !cl.closed() {
			t.Errorf("FAIL %s: a frame after the 3001", role)
		}
	}
}

// TestRevokedBetweenHelloAndAuth is row A29's revocation: a credential
// revoked after its hello reply closes the right proof's auth with no
// response, and no session is counted.
func TestRevokedBetweenHelloAndAuth(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	h := producerHello(p, wire.ProfileDefault, instA)
	cl := r.dial()
	hs, m, err := cl.sayHello(h)
	if err != nil || m.Result == nil {
		t.Fatalf("hello: %+v %v", m, err)
	}
	var hr wire.HelloResult
	if err := jsonv2.Unmarshal(m.Result, &hr); err != nil {
		t.Fatal(err)
	}
	r.revoke(p.id)
	if out := cl.sendAuth(proof(t, hs, hr, p.key)); !out.closed || out.err != nil || out.result != nil {
		t.Errorf("FAIL the right proof after the revocation: %+v, want a close with no response", out)
	}
	r.c.mu.Lock()
	n := len(r.c.creds[p.id].sessions)
	r.c.mu.Unlock()
	if n != 0 {
		t.Errorf("FAIL %d sessions counted for a credential revoked before its auth", n)
	}
}

// barrier holds n callers until all have arrived.
type barrier struct {
	mu   sync.Mutex
	n    int
	done chan struct{}
}

func newBarrier(n int) *barrier { return &barrier{n: n, done: make(chan struct{})} }

func (b *barrier) wait() {
	b.mu.Lock()
	b.n--
	if b.n == 0 {
		close(b.done)
	}
	b.mu.Unlock()
	<-b.done
}

// TestConcurrentAuthsAtCap is row A29's race, under -race: auths of one
// credential arriving together at Authorize never admit past its cap: 16
// readers, 8 admitted and 8 busy; 4 control sessions, 2 and 2; 12 producer
// auths of one profile within 60 s, 10 and 2.
func TestConcurrentAuthsAtCap(t *testing.T) {
	var cur atomic.Pointer[barrier]
	r := newRig(t, func(c *Collector) {
		c.authPause = func() {
			if b := cur.Load(); b != nil {
				b.wait()
			}
		}
	})
	legs := []struct {
		name          string
		h             helloSpec
		n, admit, bsy int
	}{
		{"reader", readerHello(r.reader()), 16, readerSessions, 16 - readerSessions},
		{"control", readerHello(r.control()), 4, controlSessions, 4 - controlSessions},
		{"producer", producerHello(r.producer("alpha"), wire.ProfileDefault, instA), 12, producerAdmissions, 12 - producerAdmissions},
	}
	for _, leg := range legs {
		cur.Store(newBarrier(leg.n))
		type pending struct {
			cl  *client
			prf string
		}
		var ps []pending
		for range leg.n {
			cl := r.dial()
			hs, m, err := cl.sayHello(leg.h)
			if err != nil || m.Result == nil {
				t.Fatalf("hello: %+v %v", m, err)
			}
			var hr wire.HelloResult
			if err := jsonv2.Unmarshal(m.Result, &hr); err != nil {
				t.Fatal(err)
			}
			ps = append(ps, pending{cl, proof(t, hs, hr, leg.h.cred.key)})
		}
		outs := make(chan authOutcome, leg.n)
		for _, p := range ps {
			go func() { outs <- p.cl.sendAuth(p.prf) }()
		}
		admitted, busyN := 0, 0
		for range leg.n {
			switch o := <-outs; {
			case o.result != nil:
				admitted++
			case o.err != nil && o.err.Code == int(cssa.CodeBusy):
				busyN++
			}
		}
		cur.Store(nil)
		if admitted != leg.admit || busyN != leg.bsy {
			t.Errorf("FAIL %s: %d admitted and %d busy of %d, want %d and %d", leg.name, admitted, busyN, leg.n, leg.admit, leg.bsy)
		}
	}
}

// TestIdleProducerStaysLive is row D11's collector half: an interval below 2
// or above 30 is refused at hello (a close with no response); 2 and 30 are
// admitted; an idle producer's heartbeats at its interval keep it seen.
func TestIdleProducerStaysLive(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	for _, iv := range []string{"1", "31", "0"} {
		cl := r.dial()
		cl.rawHello(helloText(p.id, map[string]string{"expectedIntervalSeconds": iv}))
		if m, err := cl.read(); err == nil {
			t.Errorf("FAIL an interval of %s answered %+v, want a close", iv, m)
		}
	}
	for _, iv := range []int{2, 30} {
		_, ar := r.session(helloSpec{cred: p, profile: wire.ProfileDefault, ext: producerExt(instA, iv)})
		if ar.Limits.HeartbeatSeconds != iv {
			t.Errorf("FAIL interval %d: heartbeatSeconds %d", iv, ar.Limits.HeartbeatSeconds)
		}
	}
	cl, _ := r.session(producerHello(r.producer("beta"), wire.ProfileDefault, instB))
	for i := range 3 {
		r.fc.Advance(10 * time.Second)
		cl.notify(wire.MethodHeartbeat, wire.HeartbeatParams{InstanceID: instB, SeqHighWater: uint64(i), SentAt: r.fc.Now()})
		if !cl.alive(wire.MethodCatalogPut, wire.CatalogPutParams{}) {
			t.Fatalf("FAIL the heartbeating producer's session closed")
		}
		if seen := lastSeen(r, "beta"); !seen.Equal(r.fc.Now()) {
			t.Errorf("FAIL heartbeat %d: last seen %v, want %v", i, seen, r.fc.Now())
		}
	}
}

// lastSeen is the live default session of managed's last applied heartbeat
// or batch.
func lastSeen(r *rig, managed string) time.Time {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	for _, cr := range r.c.creds {
		if cr.managed != managed {
			continue
		}
		if s := cr.live(wire.ProfileDefault); s != nil {
			return s.lastSeen
		}
	}
	return time.Time{}
}
