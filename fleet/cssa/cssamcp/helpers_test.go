package cssamcp

import (
	"context"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

var t0 = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

// fakeClock is the engine's clock seam: timers fire only on Advance; armed
// receives one value each time the sampler arms its timer, so a test knows a
// sample has finished. No wall clock decides a test.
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

// hangGuard bounds a wait so a hang fails instead of stalling; it never
// decides an outcome.
const hangGuard = 30 * time.Second

func waitArmed(t *testing.T, fc *fakeClock) {
	t.Helper()
	select {
	case <-fc.armed:
	case <-time.After(hangGuard):
		t.Fatal("FAIL the sampler never armed its timer")
	}
}

// spanSink hands every span record it is given to spans.
type spanSink struct{ spans chan cssa.Record }

func (s *spanSink) Name() string { return "spans" }
func (s *spanSink) Write(_ context.Context, rs []cssa.Record) error {
	for _, r := range rs {
		if r.Kind == cssa.KindSpan {
			s.spans <- r
		}
	}
	return nil
}
func (s *spanSink) Close(context.Context) error { return nil }

// rig is a running engine with a fake clock and a span sink.
type rig struct {
	e     *cssa.Engine
	fc    *fakeClock
	spans chan cssa.Record
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{fc: newFakeClock(), spans: make(chan cssa.Record, 256)}
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Clock: r.fc, CloseTimeout: 5 * time.Second, Sinks: []cssa.Sink{&spanSink{spans: r.spans}}})
	if err != nil {
		t.Fatal(err)
	}
	r.e = e
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = e.Run(ctx); close(done) }()
	waitArmed(t, r.fc)
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return r
}

// nextSpan waits for the next span record.
func (r *rig) nextSpan(t *testing.T) cssa.Record {
	t.Helper()
	select {
	case s := <-r.spans:
		return s
	case <-time.After(hangGuard):
		t.Fatal("FAIL no span record arrived")
		return cssa.Record{}
	}
}

// sample runs one sampler pass and returns the default ring's metric records.
func (r *rig) sample(t *testing.T) []cssa.Record {
	t.Helper()
	r.fc.Advance(time.Hour)
	waitArmed(t, r.fc)
	st := r.e.Stores(core.Mint())
	page, err := st.Rings[core.ChannelDefault].Read(0, false, 100000, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out []cssa.Record
	for _, rec := range page.Records {
		d, err := cssa.DecodeRecord(rec.Body)
		if err != nil {
			t.Fatal(err)
		}
		if d.Kind == cssa.KindMetric {
			out = append(out, d)
		}
	}
	return out
}

// attr returns a record attribute's string value.
func attr(r cssa.Record, key string) string {
	for _, a := range r.Attributes {
		if a.Key == key {
			return a.Value.Str()
		}
	}
	return ""
}

// metricValue is the newest value of a sum or the count of a histogram for
// one descriptor and attribute set, or -1.
func metricValue(recs []cssa.Record, id cssa.DescriptorID, tool, outcome string) int64 {
	v := int64(-1)
	for _, r := range recs {
		m := r.Metric
		if m == nil || m.DescriptorID != id {
			continue
		}
		got := map[string]string{}
		for _, a := range m.Attributes {
			got[a.Key] = a.Value.Str()
		}
		if got["tool"] != tool || got["outcome"] != outcome {
			continue
		}
		switch {
		case m.Sum != nil:
			v = m.Sum.Value.I
		case m.Histogram != nil:
			v = int64(m.Histogram.Count)
		}
	}
	return v
}

func newServer(t *testing.T) *mcp.Server {
	t.Helper()
	s, err := mcp.NewServer(&mcp.ServerOptions{Implementation: &p.Implementation{Name: "cssamcp-test", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func connect(t *testing.T, s *mcp.Server) *mcp.ClientSession {
	t.Helper()
	serverEnd, clientEnd := mcp.InMemoryTransport()
	if _, err := s.Connect(t.Context(), serverEnd); err != nil {
		t.Fatal(err)
	}
	c, err := mcp.NewClient(&mcp.ClientOptions{Implementation: &p.Implementation{Name: "cssamcp-client", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	session, err := c.Connect(t.Context(), clientEnd)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// deadline is a context bounded by the test's own deadline; a hang guard.
func deadline(t *testing.T) context.Context {
	t.Helper()
	end, ok := t.Deadline()
	if !ok {
		end = time.Now().Add(time.Minute)
	}
	ctx, cancel := context.WithDeadline(t.Context(), end.Add(-time.Second))
	t.Cleanup(cancel)
	return ctx
}

func textOf(t *testing.T, r *p.CallToolResult) string {
	t.Helper()
	if len(r.Content) != 1 {
		t.Fatalf("FAIL want one content block, got %d", len(r.Content))
	}
	text, err := r.Content[0].AsTextContent()
	if err != nil {
		t.Fatal(err)
	}
	return text.Text
}

type emptyInput struct{}

// addTool registers a tool with no input that runs body.
func addTool(t *testing.T, s *mcp.Server, name string, body func(ctx context.Context) (*p.CallToolResult, error)) {
	t.Helper()
	if err := mcp.AddTool(s, &mcp.ToolRegistration{Name: name, Description: name}, func(ctx context.Context, _ *mcp.ToolRequest, _ emptyInput) (*p.CallToolResult, any, error) {
		r, err := body(ctx)
		return r, nil, err
	}); err != nil {
		t.Fatal(err)
	}
}

func okResult(t *testing.T, text string, isError bool) *p.CallToolResult {
	t.Helper()
	r, err := textResult(text)
	if err != nil {
		t.Fatal(err)
	}
	if isError {
		r.IsError = p.Present(true)
	}
	return r
}

// callWithMeta calls a tool with params _meta members.
func callWithMeta(t *testing.T, session *mcp.ClientSession, name string, meta map[string]string) (*p.CallToolResult, error) {
	t.Helper()
	add := map[string]jsontext.Value{}
	for k, v := range meta {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		add[k] = b
	}
	return session.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: name, Meta: p.RequestMetaObject{Additional: add}})
}
