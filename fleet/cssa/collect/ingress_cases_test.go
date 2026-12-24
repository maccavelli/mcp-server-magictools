package collect

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// The collector's ingress cases of rows S18 to S22, L2 and P4: each is a
// producer batch the collector checks and stores through the managed
// server's ingress, as a faulty producer could send it.

// storedOf is the record of seq in alpha's default ring, or nil.
func storedOf(t *testing.T, r *rig, seq uint64) *query.StoredRecord {
	t.Helper()
	for _, sr := range records(t, r, "alpha", core.ChannelDefault).Records {
		if sr.Seq != nil && *sr.Seq == seq {
			return &sr
		}
	}
	return nil
}

// TestEventCarriesNoAttributes is row S18's collector case: an event record
// with attributes is rejected invalid_record, not retryable, and not stored;
// an event at every cap of its schema is stored uncut.
func TestEventCarriesNoAttributes(t *testing.T) {
	r, _, cl := prodRig(t)
	ev := event(1, "tool.completed", `{"tool":"t","outcome":"ok","durationSeconds":1}`)
	ev.Attributes = cssa.Attributes{cssa.String("k", "v")}
	full := event(2, "tool.completed", `{"tool":"`+strings.Repeat("t", 128)+`","outcome":"protocol_error","durationSeconds":1.5}`)
	full.Scope.Version = strings.Repeat("v", cssa.MaxVersion)
	full.SessionID, full.OperationID = strings.Repeat("s", 128), strings.Repeat("o", 128)
	res := export(t, cl, instA, ev, full)
	if len(res.Rejected) != 1 || res.Rejected[0] != (wire.Rejection{Seq: 1, Reason: "invalid_record"}) {
		t.Errorf("FAIL an event with attributes: %+v, want rejected invalid_record, not retryable", res)
	}
	if storedOf(t, r, 1) != nil {
		t.Errorf("FAIL the event with attributes was stored")
	}
	if sr := storedOf(t, r, 2); sr == nil || !strings.Contains(string(sr.Event.Payload), "protocol_error") {
		t.Errorf("FAIL the event at every cap: %+v, want stored uncut", sr)
	}
}

// TestSchemaStringRedactionNeverLengthens is row S19's ingress case: a
// payload string at its maxLength holding a secret is validated, then
// re-redacted at ingress without lengthening; a match under 10 bytes
// becomes stars; a string over maxLength is rejected before redaction.
func TestSchemaStringRedactionNeverLengthens(t *testing.T) {
	r, _, cl := prodRig(t)
	long := "xoxb-" + strings.Repeat("1", 123)
	over := "xoxb-" + strings.Repeat("1", 124)
	res := export(t, cl, instA,
		event(1, "tool.completed", `{"tool":"`+long+`","outcome":"ok","durationSeconds":1}`),
		event(2, "tool.completed", `{"tool":"pwd=abcd","outcome":"ok","durationSeconds":1}`),
		event(3, "tool.completed", `{"tool":"`+over+`","outcome":"ok","durationSeconds":1}`),
		stateRec(4, "p1", 1, t0, `{"peer":"pwd=abcd","status":"connected"}`))
	if rejection(res, 3) != "invalid_record" || len(res.Rejected) != 1 {
		t.Errorf("FAIL the dispositions: %+v, want only seq 3 (over maxLength) rejected", res)
	}
	if sr := storedOf(t, r, 1); sr == nil || !strings.Contains(string(sr.Event.Payload), `"tool":"`+redact.Marker+`"`) {
		t.Errorf("FAIL the secret at maxLength: %+v, want the marker", sr)
	}
	if sr := storedOf(t, r, 2); sr == nil || !strings.Contains(string(sr.Event.Payload), `"tool":"pwd=****"`) {
		t.Errorf("FAIL the short match: %+v, want stars of its length", sr)
	}
	if sr := storedOf(t, r, 4); sr == nil || !strings.Contains(string(sr.State.Payload), `"peer":"pwd=****"`) {
		t.Errorf("FAIL the state payload: %+v, want stars", sr)
	}
}

// TestEnvelopeCaps is row S20's collector case: a scope.version over 64
// bytes and an event name outside the descriptor-ID pattern are rejected
// invalid_record, not retryable.
func TestEnvelopeCaps(t *testing.T) {
	r, _, cl := prodRig(t)
	long := level(1, "a", 1)
	long.Scope.Version = strings.Repeat("v", 65)
	ok := level(2, "a", 1)
	ok.Scope.Version = strings.Repeat("v", 64)
	res := export(t, cl, instA, long, ok, event(3, "Tool.Completed", `{}`))
	if rejection(res, 1) != "invalid_record" || rejection(res, 3) != "invalid_record" || len(res.Rejected) != 2 ||
		!slices.Equal(res.Accepted, []wire.SeqRange{{2, 2}}) {
		t.Errorf("FAIL the dispositions: %+v, want 1 and 3 rejected invalid_record, 2 accepted", res)
	}
	if storedOf(t, r, 1) != nil || storedOf(t, r, 3) != nil {
		t.Errorf("FAIL a refused record was stored")
	}
}

// TestStateUpdateRules is row S21's collector cases: a second revision
// within 1 s of the stored one's time is 3005; a revision not greater than
// the stored one is 3005; a payload over 4 KiB is 3008; an expiresAt
// already past is stored as expired.
func TestStateUpdateRules(t *testing.T) {
	r, _, cl := prodRig(t)
	// A payload of exactly 4 KiB + 1 encoded.
	payload := func(last int) string {
		return `{"peer":"a","status":"connected","detail":["` + strings.Repeat("e", 1024) + `","` + strings.Repeat("e", 1024) + `","` +
			strings.Repeat("e", 1024) + `","` + strings.Repeat("e", last) + `"]}`
	}
	big := payload(cssa.MaxStatePayload + 1 - len(payload(0)))
	if len(big) != cssa.MaxStatePayload+1 {
		t.Fatalf("the payload is %d bytes, want %d", len(big), cssa.MaxStatePayload+1)
	}
	past := stateRec(5, "x", 1, t0, `{"peer":"a","status":"degraded"}`)
	past.State.ExpiresAt = t0.Add(-time.Minute)
	res := export(t, cl, instA,
		stateRec(1, "p", 1, t0, `{"peer":"a","status":"connecting"}`),
		stateRec(2, "p", 2, t0.Add(500*time.Millisecond), `{"peer":"a","status":"connected"}`),
		stateRec(3, "p", 1, t0.Add(5*time.Second), `{"peer":"a","status":"connected"}`),
		stateRec(4, "q", 1, t0, big),
		past)
	want := map[uint64]string{2: "invalid_record", 3: "invalid_record", 4: "too_large"}
	for seq, reason := range want {
		if got := rejection(res, seq); got != reason {
			t.Errorf("FAIL seq %d: %q, want %s (%+v)", seq, got, reason, res)
		}
	}
	if !slices.Equal(res.Accepted, []wire.SeqRange{{1, 1}, {5, 5}}) {
		t.Errorf("FAIL accepted %v, want 1 and 5", res.Accepted)
	}
	st := r.c.sourceStores()[0]
	if _, expired, ok := st.State.Get("peer.connection", "x", r.fc.Now()); !ok || !expired {
		t.Errorf("FAIL a past expiresAt: stored %v, expired %v; want stored as expired", ok, expired)
	}
	if got, _, _ := st.State.Get("peer.connection", "p", r.fc.Now()); got.Revision != 1 {
		t.Errorf("FAIL entity p holds revision %d, want 1", got.Revision)
	}
}

// TestSchemaPatternBeforeRedaction is row S22's ingress case: the collector
// validates against the document with its pattern keywords removed, then
// re-redacts, so a producer's redacted value that no longer matches its
// pattern is accepted, and a raw one is stored redacted.
func TestSchemaPatternBeforeRedaction(t *testing.T) {
	r, _, cl := prodRig(t)
	res := export(t, cl, instA,
		event(1, "test.pattern", `{"key":"token=********"}`),
		event(2, "test.pattern", `{"key":"token=abcd1234"}`))
	if !slices.Equal(res.Accepted, []wire.SeqRange{{1, 2}}) {
		t.Errorf("FAIL the dispositions: %+v, want both accepted", res)
	}
	if sr := storedOf(t, r, 2); sr == nil || strings.Contains(string(sr.Event.Payload), "abcd1234") {
		t.Errorf("FAIL the raw value: %+v, want it re-redacted at ingress", sr)
	}
}

// ingressSecrets is a planted secret for each pass of the fleet policy (row
// L2), as cssa's TestRedactionEverySink plants them.
var ingressSecrets = []struct{ rule, text, core string }{
	{"pem", "-----BEGIN RSA PRIVATE KEY-----\nMIIEowIBAAKCAQEAx9\n-----END RSA PRIVATE KEY-----", "MIIEowIBAAKCAQEAx9"},
	{"auth", "Bearer abcDEF123456789xyz", "abcDEF123456789xyz"},
	{"cookie", "Cookie: session=s3cr3tvalue", "s3cr3tvalue"},
	{"kv", "db_password=hunter2hunter2", "hunter2hunter2"},
	{"kvlong", "key=Zq8vLm2nPx4w", "Zq8vLm2nPx4w"},
	{"kilo", "https://kilo.example.com/api:AbCdEf0123456789xyz", "AbCdEf0123456789xyz"},
	{"dsn", "postgres://admin:pa55word@db.local/x", "pa55word"},
	{"token", "ghp_abcdefghijklmnopqrstuvwxyz0123", "ghp_abcdefghij"},
	{"token-fallback", "sk-Abc123Def456Ghi789Jk", "Abc123Def456Ghi789"},
	{"ollama", "ollama 0123456789abcdef0123456789abcdef.AbCdEfGhIjKlMnOpQrStUvWx", "0123456789abcdef0123456789abcdef"},
}

// TestIngressReRedaction is row L2's ingress case: a secret a producer sent
// raw, for every pass of the policy, in a log body, a log attribute and an
// event payload, is redacted again at ingress before it is stored.
func TestIngressReRedaction(t *testing.T) {
	var rules []string
	for _, s := range ingressSecrets {
		rules = append(rules, s.rule)
	}
	if !slices.Equal(rules, redact.Default().Rules()) {
		t.Fatalf("planted secrets %v for passes %v", rules, redact.Default().Rules())
	}
	r, p, cl := prodRig(t)
	lc, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
	var entries []wire.LogEntry
	var evs []cssa.Record
	for i, s := range ingressSecrets {
		entries = append(entries, wire.LogEntry{Scope: 0, Time: t0, SeverityNumber: cssa.LevelInfoNumber, Body: "x " + s.text,
			Attributes: cssa.Attributes{cssa.String("detail", s.text)}})
		if !strings.Contains(s.text, "\n") {
			evs = append(evs, event(uint64(i), "tool.completed", `{"tool":"`+s.text+`","outcome":"ok","durationSeconds":1}`))
		}
	}
	appendLogs(t, lc, wire.LogsAppendParams{SentAt: t0, Scopes: []cssa.Scope{{Name: "app"}}, Records: entries})
	export(t, cl, instA, evs...)
	for _, ch := range []string{core.ChannelLogs, core.ChannelDefault} {
		page := records(t, r, "alpha", ch)
		if len(page.Records) == 0 {
			t.Fatalf("FAIL nothing stored on %s", ch)
		}
		for _, sr := range page.Records {
			b, err := sr.Encode()
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range ingressSecrets {
				if strings.Contains(string(b), s.core) {
					t.Errorf("FAIL %s: pass %s's secret survived ingress: %s", ch, s.rule, b)
				}
			}
		}
	}
}

// TestCardinalityCaps is row P4's collector case: a source's 2,001st series
// and 501st entity are rejected cardinality (3007), and the overflow is
// counted.
func TestCardinalityCaps(t *testing.T) {
	r, _, cl := prodRig(t)
	fillSeries(t, cl, "a", 2000)
	res := export(t, cl, instA, level(5000, "over", 1))
	if got := rejection(res, 5000); got != "cardinality" {
		t.Errorf("FAIL the 2,001st series: %+v, want cardinality", res)
	}
	var states []cssa.Record
	for i := range 501 {
		states = append(states, stateRec(uint64(6000+i), fmt.Sprintf("e%03d", i), 1, t0, `{"peer":"a","status":"connected"}`))
	}
	for _, part := range [][]cssa.Record{states[:250], states[250:500]} {
		if res := export(t, cl, instA, part...); len(res.Rejected) != 0 {
			t.Fatalf("entities: %+v", res.Rejected[0])
		}
	}
	res = export(t, cl, instA, states[500])
	if got := rejection(res, 6500); got != "cardinality" {
		t.Errorf("FAIL the 501st entity: %+v, want cardinality", res)
	}
	st := r.c.sourceStores()[0]
	if st.Windows.Overflow() != 1 || st.State.Overflow() != 1 {
		t.Errorf("FAIL the overflow counted %d series and %d entities, want 1 and 1", st.Windows.Overflow(), st.State.Overflow())
	}
}

// fillSeries exports n series of svc.level with dimension values prefix-i.
func fillSeries(t *testing.T, cl *client, prefix string, n int) {
	t.Helper()
	for start := 0; start < n; start += 250 {
		var rs []cssa.Record
		for i := start; i < min(start+250, n); i++ {
			rs = append(rs, level(uint64(i), fmt.Sprintf("%s%04d", prefix, i), 1))
		}
		if res := export(t, cl, instA, rs...); len(res.Rejected) != 0 {
			t.Fatalf("series %d to %d: %+v", start, start+len(rs)-1, res.Rejected[0])
		}
	}
}

// TestPerSourceFairness is row P3: one noisy source at the collector meets
// its own budgets (its series cap, its rings) and the other sources are not
// affected: after alpha fills its series cap, beta's new series and records
// are stored and read.
func TestPerSourceFairness(t *testing.T) {
	r, _, cl := prodRig(t)
	fillSeries(t, cl, "a", 2000)
	if got := rejection(export(t, cl, instA, level(5000, "over", 1)), 5000); got != "cardinality" {
		t.Fatalf("alpha's 2,001st series: %q", got)
	}
	pb := r.producer("beta")
	clB, _ := r.session(producerHello(pb, wire.ProfileDefault, instB))
	putCatalog(t, clB)
	res := exportParams(t, clB, exportOf(instB, "beta", level(1, "b", 1), level(2, "c", 1)))
	if !slices.Equal(res.Accepted, []wire.SeqRange{{1, 2}}) {
		t.Errorf("FAIL beta's new series after alpha's flood: %+v, want accepted", res)
	}
	if n := len(records(t, r, "beta", core.ChannelDefault).Records); n != 2 {
		t.Errorf("FAIL beta's ring holds %d records, want 2", n)
	}
}
