package cssa_test

import (
	"context"
	"encoding/json/jsontext"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

var t0 = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

// fakeClock is the test clock seam: timers fire only on Advance.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
}

type fakeTimer struct {
	fc     *fakeClock
	c      chan time.Time
	at     time.Time
	active bool
}

func newFakeClock() *fakeClock { return &fakeClock{now: t0} }

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeClock) NewTimer(d time.Duration) cssa.Timer {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := &fakeTimer{fc: f, c: make(chan time.Time, 1), at: f.now.Add(d), active: true}
	f.timers = append(f.timers, t)
	return t
}

func (f *fakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	f.now = f.now.Add(d)
	now := f.now
	var due []*fakeTimer
	for _, t := range f.timers {
		if t.active && !t.at.After(now) {
			t.active = false
			due = append(due, t)
		}
	}
	f.mu.Unlock()
	for _, t := range due {
		select {
		case t.c <- now:
		default:
		}
	}
}

func (t *fakeTimer) C() <-chan time.Time { return t.c }
func (t *fakeTimer) Stop() bool {
	t.fc.mu.Lock()
	defer t.fc.mu.Unlock()
	was := t.active
	t.active = false
	return was
}
func (t *fakeTimer) Reset(d time.Duration) bool {
	t.fc.mu.Lock()
	defer t.fc.mu.Unlock()
	was := t.active
	t.at, t.active = t.fc.now.Add(d), true
	return was
}

// memSink records what it is given and fails the test on a write after Close.
type memSink struct {
	t      *testing.T
	name   string
	mu     sync.Mutex
	recs   []cssa.Record
	closed bool
	block  chan struct{}
	late   int
}

func (s *memSink) Name() string { return s.name }

func (s *memSink) Write(_ context.Context, rs []cssa.Record) error {
	if s.block != nil {
		<-s.block
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		s.late += len(rs)
		return nil
	}
	s.recs = append(s.recs, rs...)
	return nil
}

func (s *memSink) Close(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

func (s *memSink) records() []cssa.Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]cssa.Record(nil), s.recs...)
}

func newEngine(t *testing.T, mod func(*cssa.Options)) *cssa.Engine {
	t.Helper()
	o := cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Clock: newFakeClock(), CloseTimeout: 5 * time.Second}
	if mod != nil {
		mod(&o)
	}
	e, err := cssa.New(o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	return e
}

func logRec(sev int, body string) cssa.Record {
	return cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindLog,
		Log: &cssa.LogBody{SeverityNumber: sev, SeverityText: cssa.SeverityText(sev), Body: body}}
}

func ringRecords(t *testing.T, e *cssa.Engine, channel string) []cssa.Record {
	t.Helper()
	p, err := e.Stores(core.Mint()).Rings[channel].Read(0, false, 100000, nil)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]cssa.Record, 0, len(p.Records))
	for _, r := range p.Records {
		rec, err := cssa.DecodeRecord(r.Body)
		if err != nil {
			t.Fatalf("decode: %v", err)
		}
		out = append(out, rec)
	}
	return out
}

const eventDoc = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/tool.completed",` +
	`"type":"object","additionalProperties":false,"required":["tool","outcome","durationSeconds"],"properties":{` +
	`"tool":{"type":"string","maxLength":128},"outcome":{"type":"string","enum":["ok","tool_error","protocol_error","cancelled"]},` +
	`"durationSeconds":{"type":"number","minimum":0}}}`

const patternDoc = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/test.pattern",` +
	`"type":"object","additionalProperties":false,"required":["key"],"properties":{` +
	`"key":{"type":"string","maxLength":64,"pattern":"^[a-z_]+=[a-z0-9]+$"}}}`

const stateDoc = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/peer.connection",` +
	`"type":"object","additionalProperties":false,"required":["peer","status"],"properties":{` +
	`"peer":{"type":"string","maxLength":128},"status":{"type":"string","enum":["connecting","connected","degraded","disconnected"]},` +
	`"lastError":{"type":"string","maxLength":1024},"detail":{"type":"array","maxItems":4,"items":{"type":"string","maxLength":1024}}}}`

func registerBasics(t *testing.T, e *cssa.Engine) {
	t.Helper()
	err := e.Register(context.Background(), cssa.Catalog{
		Descriptors: []cssa.Descriptor{
			{ID: "svc.requests", Name: "svc.requests", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true,
				Dimensions: []cssa.Dimension{{Name: "tool"}, {Name: "token"}}},
			{ID: "svc.latency", Name: "svc.latency", Instrument: "histogram", Unit: "s", ValueType: "double"},
			{ID: "svc.depth", Name: "svc.depth", Instrument: "gauge", Unit: "1", ValueType: "int"},
		},
		EventSchemas: []cssa.Schema{{ID: "tool.completed", Document: jsontext.Value(eventDoc)}, {ID: "test.pattern", Document: jsontext.Value(patternDoc)}},
		StateSchemas: []cssa.Schema{{ID: "peer.connection", Document: jsontext.Value(stateDoc)}},
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
}
