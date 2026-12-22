package cssa_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
)

// plantedSecrets is one secret per redaction pass (row L2): the text, and
// the core that must not survive anywhere.
var plantedSecrets = []struct{ rule, text, core string }{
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

func jsonString(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func printable(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// secretRecords are the five records that carry one planted secret in every
// free-text member of their kind (row L2; finding I1): a log (body,
// attributes, a group, error, session, scope.version), a span (name, status
// message), an event (payload), a state (entity, payload) and a metric
// (dimension value).
func secretRecords(t *testing.T, i int, s string) []cssa.Record {
	t.Helper()
	at := t0.Add(time.Duration(i) * time.Second)
	lg := logRec(9, "body "+s)
	lg.Time = at
	lg.Attributes = cssa.Attributes{cssa.String("note", s), cssa.Group("g", cssa.String("inner", s))}
	lg.Log.Error = &cssa.ErrorInfo{Type: "t", Message: "m " + s}
	if len(s) <= cssa.MaxSeverityText {
		lg.Log.SeverityText = s // only the 16-byte secret fits (finding I1, pass 3)
	}
	lg.SessionID = "sess " + s[:min(len(s), 100)]
	if len(s) <= cssa.MaxVersion {
		lg.Scope.Version = s
	}
	sp := cssa.Record{Time: at.Add(time.Second), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindSpan, TraceID: strings.Repeat("ab", 16), SpanID: "0123456789abcdef",
		Span: &cssa.SpanBody{Name: "op " + s, SpanKind: "client", Start: at, End: at.Add(time.Second), DurationSeconds: 1, Status: "error", StatusMessage: "x " + s[:min(len(s), 200)]}}
	ev := evRec("tool.completed", `{"tool":`+jsonString(t, s)+`,"outcome":"ok","durationSeconds":1}`)
	ev.Time = at
	entity := "ent " + s
	if !printable(s) {
		entity = fmt.Sprintf("ent %d", i) // an entity is printable: this secret cannot be one
	}
	st := stRec(entity, uint64(i+1), at, `{"peer":"p","status":"connected","lastError":`+jsonString(t, s)+`}`)
	m := sumRec(1, t0.Add(-time.Hour), at, cssa.String("tool", s))
	return []cssa.Record{lg, sp, ev, st, m}
}

func TestRedactionEverySink(t *testing.T) {
	var rules []string
	for _, p := range plantedSecrets {
		rules = append(rules, p.rule)
	}
	if !slices.Equal(rules, redact.Default().Rules()) {
		t.Fatalf("planted secrets %v for passes %v", rules, redact.Default().Rules())
	}
	sink := &memSink{t: t, name: "host"}
	e := newEngine(t, func(o *cssa.Options) { o.Sinks = []cssa.Sink{sink} })
	registerBasics(t, e)
	for i, p := range plantedSecrets {
		for j, r := range secretRecords(t, i, p.text) {
			if err := e.Emit(ctx, r); err != nil {
				t.Fatalf("emit %s record %d: %v", p.rule, j, err)
			}
		}
	}
	s := e.Stores(core.Mint())
	_ = e.Close()
	check := func(where, text string) {
		for _, p := range plantedSecrets {
			if strings.Contains(text, p.core) {
				t.Errorf("FAIL %s: pass %s's secret survived: %s", where, p.rule, text)
			}
		}
	}
	for _, ch := range []string{core.ChannelLogs, core.ChannelDefault} {
		for _, r := range ringRecords(t, e, ch) {
			b, _ := r.Encode()
			check("ring "+ch, string(b))
		}
	}
	got := sink.records()
	if len(got) != 5*len(plantedSecrets) {
		t.Fatalf("host sink got %d records, want %d", len(got), 5*len(plantedSecrets))
	}
	for _, r := range got {
		b, _ := r.Encode()
		check("host sink", string(b))
	}
	for _, v := range s.State.List(t0) {
		check("state store", v.Key+" "+string(v.Payload))
	}
	for _, si := range s.Series() {
		check("series", fmt.Sprint(si.Dimensions))
	}
	if e.Health().Redacted == 0 {
		t.Error("redactions not counted")
	}
}

// encodeSink encodes every record it is given, on the sink worker's
// goroutine, so the race detector sees any memory it shares with a caller.
type encodeSink struct {
	mu   sync.Mutex
	recs [][]byte
}

func (s *encodeSink) Name() string { return "encode" }
func (s *encodeSink) Write(_ context.Context, rs []cssa.Record) error {
	for i := range rs {
		b, err := rs[i].Encode()
		if err != nil {
			return err
		}
		s.mu.Lock()
		s.recs = append(s.recs, b)
		s.mu.Unlock()
	}
	return nil
}
func (s *encodeSink) Close(context.Context) error { return nil }

// TestEmitDoesNotAliasCaller: a caller that changes its record after Emit
// reaches neither a sink nor a store (finding C1). Run it with -race.
func TestEmitDoesNotAliasCaller(t *testing.T) {
	const leak, leakCore = "Authorization: Bearer abcDEF123456789xyz", "abcDEF123456789xyz"
	const token = "ghp_abcdefghijklmnopqrst" // 24 bytes, the length of the payload strings below
	t.Run("blocked sink", func(t *testing.T) {
		sink := &memSink{t: t, name: "host", block: make(chan struct{})}
		e := newEngine(t, func(o *cssa.Options) { o.Sinks = []cssa.Sink{sink} })
		registerBasics(t, e)
		lg := logRec(9, "hello")
		lg.Attributes = cssa.Attributes{cssa.String("note", "fine"), cssa.Group("g", cssa.String("inner", "fine"))}
		lg.Log.Error = &cssa.ErrorInfo{Type: "t", Message: "m"}
		ev := evRec("tool.completed", `{"tool":"aaaaaaaaaaaaaaaaaaaaaaaa","outcome":"ok","durationSeconds":1}`)
		st := stRec("p", 1, t0, `{"peer":"aaaaaaaaaaaaaaaaaaaaaaaa","status":"connected"}`)
		bounds := cssa.TemplateBuckets("s")
		counts := make([]uint64, len(bounds)+1)
		counts[0] = 1
		h := histRec(bounds, counts, 1)
		m := sumRec(1, t0.Add(-time.Second), t0, cssa.String("tool", "fine"))
		for _, r := range []cssa.Record{lg, ev, st, h, m} {
			if err := e.Emit(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
		// The caller changes everything it handed over.
		lg.Log.Body, lg.Log.Error.Message = leak, leak
		lg.Attributes[0] = cssa.String("note", leak)
		lg.Attributes[1].Value.GroupValue()[0] = cssa.String("inner", leak)
		copy(ev.Event.Payload[9:], token)
		copy(st.State.Payload[9:], token)
		h.Metric.Histogram.Bounds[0], h.Metric.Histogram.BucketCounts[0] = 7, 99
		m.Metric.Attributes[0] = cssa.String("tool", leak)
		close(sink.block)
		_ = e.Close()
		for _, r := range sink.records() {
			b, _ := r.Encode()
			if strings.Contains(string(b), leakCore) || strings.Contains(string(b), token) {
				t.Errorf("FAIL a sink saw the caller's change: %s", b)
			}
			if r.Metric != nil && r.Metric.Histogram != nil && (r.Metric.Histogram.Bounds[0] != 0.001 || r.Metric.Histogram.BucketCounts[0] != 1) {
				t.Errorf("FAIL a sink saw the caller's histogram change: %+v", r.Metric.Histogram)
			}
		}
		if ent, _, ok := e.Stores(core.Mint()).State.Get("peer.connection", "p", t0); !ok || strings.Contains(string(ent.Payload), token) {
			t.Errorf("FAIL the state store saw the caller's change: %q", ent.Payload)
		}
	})
	t.Run("running sink", func(t *testing.T) {
		sink := &encodeSink{}
		e := newEngine(t, func(o *cssa.Options) { o.Sinks = []cssa.Sink{sink} })
		registerBasics(t, e)
		done := make(chan error, 1)
		go func() { done <- e.Run(ctx) }()
		for i := range 200 {
			lg := logRec(9, "hello")
			lg.Attributes = cssa.Attributes{cssa.String("note", "fine")}
			ev := evRec("tool.completed", `{"tool":"aaaaaaaaaaaaaaaaaaaaaaaa","outcome":"ok","durationSeconds":1}`)
			ev.Time = t0.Add(time.Duration(i) * time.Millisecond)
			for _, r := range []cssa.Record{lg, ev} {
				if err := e.Emit(ctx, r); err != nil {
					t.Fatal(err)
				}
			}
			lg.Log.Body = leak
			lg.Attributes[0] = cssa.String("note", leak)
			copy(ev.Event.Payload[9:], token)
		}
		if err := e.Close(); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatalf("Run: %v", err)
		}
		sink.mu.Lock()
		defer sink.mu.Unlock()
		if len(sink.recs) != 400 {
			t.Errorf("sink got %d records, want 400", len(sink.recs))
		}
		leaked := 0
		for _, b := range sink.recs {
			if strings.Contains(string(b), leakCore) || strings.Contains(string(b), token) {
				if leaked == 0 {
					t.Errorf("FAIL a sink saw the caller's change: %s", b)
				}
				leaked++
			}
		}
		if leaked > 0 {
			t.Errorf("FAIL %d of %d records carried the caller's change", leaked, len(sink.recs))
		}
	})
}
