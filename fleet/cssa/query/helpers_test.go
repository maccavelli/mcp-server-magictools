package query

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

var (
	t0 = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	bg = context.Background()
)

func at(s int) time.Time { return t0.Add(time.Duration(s) * time.Second) }

// fakeClock is the test clock seam: timers fire only on Advance. armed
// receives one value each time the sampler arms its timer (NewTimer, Reset).
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
	armed  chan struct{}
}

type fakeTimer struct {
	fc     *fakeClock
	c      chan time.Time
	at     time.Time
	active bool
}

func newFakeClock() *fakeClock { return &fakeClock{now: t0, armed: make(chan struct{}, 64)} }

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeClock) NewTimer(d time.Duration) cssa.Timer {
	f.mu.Lock()
	t := &fakeTimer{fc: f, c: make(chan time.Time, 1), at: f.now.Add(d), active: true}
	f.timers = append(f.timers, t)
	f.mu.Unlock()
	f.armed <- struct{}{}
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
	was := t.active
	t.at, t.active = t.fc.now.Add(d), true
	t.fc.mu.Unlock()
	t.fc.armed <- struct{}{}
	return was
}

func waitArmed(t *testing.T, fc *fakeClock) {
	t.Helper()
	select {
	case <-fc.armed:
	case <-time.After(30 * time.Second):
		t.Fatal("FAIL the sampler never armed its timer")
	}
}

// acceptAll is a manifest validator that accepts every manifest; the
// dashboard package owns manifest validation.
type acceptAll struct{}

func (acceptAll) Validate(jsontext.Value, *cssa.Catalog) error { return nil }

func newEngine(t *testing.T, fc *fakeClock, mod func(*cssa.Options)) *cssa.Engine {
	t.Helper()
	o := cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Clock: fc, CloseTimeout: 5 * time.Second, Manifests: acceptAll{}}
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

const stateDoc = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/peer.connection",` +
	`"type":"object","additionalProperties":false,"required":["peer","status"],"properties":{` +
	`"peer":{"type":"string","maxLength":128},"status":{"type":"string","enum":["connecting","connected","degraded","disconnected"]}}}`

func register(t *testing.T, e *cssa.Engine, manifests ...string) {
	t.Helper()
	c := cssa.Catalog{
		Descriptors: []cssa.Descriptor{
			{ID: "svc.hits", Name: "svc.hits", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true, Dimensions: []cssa.Dimension{{Name: "tool"}}},
			{ID: "svc.lookups", Name: "svc.lookups", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true, Dimensions: []cssa.Dimension{{Name: "tool"}}},
			{ID: "svc.depth", Name: "svc.depth", Instrument: "gauge", Unit: "1", ValueType: "int", Dimensions: []cssa.Dimension{{Name: "queue"}}},
			{ID: "svc.latency", Name: "svc.latency", Instrument: "histogram", Unit: "s", ValueType: "double", Buckets: []float64{1, 2, 4},
				Dimensions: []cssa.Dimension{{Name: "tool"}}},
		},
		StateSchemas: []cssa.Schema{{ID: "peer.connection", Document: jsontext.Value(stateDoc)}},
	}
	for _, m := range manifests {
		c.Manifests = append(c.Manifests, jsontext.Value(m))
	}
	if err := e.Register(bg, c); err != nil {
		t.Fatalf("register: %v", err)
	}
}

func logRec(sev int, body string) cssa.Record {
	return cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindLog,
		Log: &cssa.LogBody{SeverityNumber: sev, SeverityText: cssa.SeverityText(sev), Body: body}}
}

func sumAt(id cssa.DescriptorID, sec int, v int64, attrs ...cssa.Attribute) cssa.Record {
	return cssa.Record{Time: at(sec), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: id, Attributes: attrs, StartTime: t0, Sum: &cssa.SumPoint{Value: cssa.IntNum(v)}}}
}

func emit(t *testing.T, e *cssa.Engine, rs ...cssa.Record) {
	t.Helper()
	for _, r := range rs {
		if err := e.Emit(bg, r); err != nil {
			t.Fatalf("emit %+v: %v", r, err)
		}
	}
}

// wantCode reports a FAIL unless err is a *cssa.Error with code and wrapping
// sentinel.
func wantCode(t *testing.T, name string, err error, code cssa.Code, sentinel error) {
	t.Helper()
	var ce *cssa.Error
	if !errors.As(err, &ce) || ce.Code != code || !errors.Is(err, sentinel) {
		t.Errorf("FAIL %s: %v, want code %d (%v)", name, err, code, sentinel)
	}
}
