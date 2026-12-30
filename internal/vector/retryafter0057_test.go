package vector

// 0057 Phase 3, passes 8 and 9 (rows R1 to R7 and N1 to N9; owner rulings 2026-12-30, "Cap it and cancel on stop
// (Recommended)" and "Same cap for all embeds (Recommended)"): a Retry-After above RetryAfterCap fails the embed, for
// every caller of doWithRetry. The transports are fakes inside synctest bubbles, so every wait is on the bubble's
// clock: none takes real time and no wall clock decides.

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// retryProvider answers its first long calls with status 429 and the header, and every later one with a vector, in
// a body every embedder reads. A call made before gate is closed waits for it; a nil gate holds nothing.
type retryProvider struct {
	header string
	long   int32
	gate   chan struct{}
	calls  atomic.Int32
}

func (p *retryProvider) RoundTrip(r *http.Request) (*http.Response, error) {
	n := p.calls.Add(1)
	if p.gate != nil {
		<-p.gate
	}
	if n <= p.long {
		return &http.Response{StatusCode: http.StatusTooManyRequests, Request: r,
			Header: http.Header{"Retry-After": {p.header}}, Body: io.NopCloser(strings.NewReader("slow down"))}, nil
	}
	body := `{"embeddings":[[1]],"embedding":{"values":[1]},"data":[{"embedding":[1]}]}`
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Request: r,
		Body: io.NopCloser(strings.NewReader(body))}, nil
}

// retryEngine is an engine over the real HTTP embedding client, answered by p.
func retryEngine(t *testing.T, p *retryProvider) *Engine {
	t.Helper()
	useTransport(t, p)
	return NewTestEngine(&OllamaEmbedder{apiURL: "http://embed.invalid", model: "m"}, 1)
}

// checkRefused fails unless the embed was refused for its Retry-After: at once, after one request and no more.
func checkRefused(t *testing.T, row string, p *retryProvider, err error, took time.Duration) {
	t.Helper()
	if !errors.Is(err, errRetryAfterAboveCap) || took != 0 {
		t.Errorf("FAIL [%s] the embed ended after %v with %v, want it refused at once", row, took, err)
	}
	time.Sleep(100 * time.Hour) // the bubble's clock: any retry still pending would be sent
	synctest.Wait()
	if n := p.calls.Load(); n != 1 {
		t.Errorf("FAIL [%s] %d requests, want 1", row, n)
	}
}

// checkQueryDropped is checkRefused for a memoized query: also recorded as failed, and not memoized.
func checkQueryDropped(t *testing.T, row string, e *Engine, p *retryProvider, err error, took time.Duration) {
	t.Helper()
	if !e.QueryEmbedFailed("q") {
		t.Errorf("FAIL [%s] the drop is not in the last-outcome table", row)
	}
	if _, ok := e.MemoVector("q"); ok {
		t.Errorf("FAIL [%s] a dropped embed is memoized", row)
	}
	checkRefused(t, row, p, err, took)
}

// TestRetryAfterCap is the header table, R1 to R5.
func TestRetryAfterCap(t *testing.T) {
	if RetryAfterCap != 60*time.Second {
		t.Fatalf("FAIL [R2] the cap is %v, the record says 60 s", RetryAfterCap)
	}
	at := func(d time.Duration) func() string {
		return func() string { return time.Now().Add(d).UTC().Format(http.TimeFormat) }
	}
	is := func(s string) func() string { return func() string { return s } }
	for name, tc := range map[string]struct {
		row     string
		header  func() string
		dropped bool
		wait    time.Duration
	}{
		"below the cap":        {"R2", is("30"), false, 30 * time.Second},
		"at the cap":           {"R2", is("60"), false, 60 * time.Second},
		"one second above":     {"R1", is("61"), true, 0},
		"a day":                {"R1", is("86400"), true, 0},
		"too large to read":    {"R1", is("99999999999999999999"), true, 0},
		"zero":                 {"R3", is("0"), false, time.Second},
		"negative":             {"R3", is("-90"), false, time.Second},
		"text":                 {"R3", is("soon"), false, time.Second},
		"a date above the cap": {"R4", at(61 * time.Second), true, 0},
		"a date at the cap":    {"R5", at(60 * time.Second), false, time.Second},
		"a past date":          {"R5", at(-time.Hour), false, time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := &retryProvider{header: tc.header(), long: 1}
				e := retryEngine(t, p)
				start := time.Now()
				vec, err := e.QueryVector(context.Background(), "q")
				took := time.Since(start)
				if tc.dropped {
					checkQueryDropped(t, tc.row, e, p, err, took)
					return
				}
				if err != nil || len(vec) != 1 || took != tc.wait || p.calls.Load() != 2 {
					t.Errorf("FAIL [%s] vector %v, error %v after %v and %d requests, want one after %v and 2",
						tc.row, vec, err, took, p.calls.Load(), tc.wait)
				}
			})
		})
	}
}

func TestRetryAfterCapPerWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &retryProvider{header: "60", long: 3}
		e := retryEngine(t, p)
		start := time.Now()
		_, err := e.QueryVector(context.Background(), "q")
		if took := time.Since(start); err != nil || took != 180*time.Second || p.calls.Load() != 4 {
			t.Errorf("FAIL [R6] error %v after %v and %d requests, want a vector after 3m0s and 4", err, took,
				p.calls.Load())
		}
	})
}

// TestRetryAfterCapEveryProvider is N6: each caller of doWithRetry refuses a long Retry-After.
func TestRetryAfterCapEveryProvider(t *testing.T) {
	for name, embedder := range map[string]Embedder{
		"gemini": &GeminiEmbedder{apiKey: synthKey, model: "m"},
		"openai": &OpenAIEmbedder{apiKey: synthKey, model: "m"},
		"voyage": &VoyageEmbedder{apiKey: synthKey, model: "m"},
		"ollama": &OllamaEmbedder{apiURL: "http://embed.invalid", model: "m"},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := &retryProvider{header: "61", long: 1}
				useTransport(t, p)
				start := time.Now()
				_, err := embedder.Embed(context.Background(), "every provider")
				checkRefused(t, "N6 "+name, p, err, time.Since(start))
			})
		})
	}
}

// TestRetryAfterCapAlignQueryLeg is N1 at the engine: the align query's vector search.
func TestRetryAfterCapAlignQueryLeg(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &retryProvider{header: "61", long: 1}
		e := retryEngine(t, p)
		start := time.Now()
		_, err := e.SearchWithScores(context.Background(), "q", 5)
		checkQueryDropped(t, "N1", e, p, err, time.Since(start))
	})
}

// TestRetryAfterCapDocument is N3: a document's embed is refused and leaves nothing behind.
func TestRetryAfterCapDocument(t *testing.T) {
	for name, embed := range map[string]func(*Engine) error{
		"upsert": func(e *Engine) error { return e.UpsertDocument(context.Background(), "id", "text", "hash") },
		"add":    func(e *Engine) error { return e.AddDocument(context.Background(), "id", "text") },
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := &retryProvider{header: "61", long: 1}
				e := retryEngine(t, p)
				start := time.Now()
				err := embed(e)
				took := time.Since(start)
				if e.HasDocument("id") {
					t.Error("FAIL [N3] a refused document is in the graph")
				}
				checkRefused(t, "N3", p, err, took)
				if err := embed(e); err != nil || !e.HasDocument("id") {
					t.Errorf("FAIL [N3] the document was not embedded on the next attempt: %v", err)
				}
			})
		})
	}
}

// TestRetryAfterCapSearch is N5: the semantic search tool's and the log analysis's embed.
func TestRetryAfterCapSearch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &retryProvider{header: "61", long: 1}
		e := retryEngine(t, p)
		start := time.Now()
		_, err := e.Search(context.Background(), "q", 5)
		checkRefused(t, "N5", p, err, time.Since(start))
	})
}

// TestRetryAfterCapSharedFlight is N7: two callers of one text share one embed (a prompt and a query do), and both
// are refused.
func TestRetryAfterCapSharedFlight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &retryProvider{header: "61", long: 1, gate: make(chan struct{})}
		e := retryEngine(t, p)
		ended := make(chan error, 2)
		for range 2 {
			go func() {
				_, err := e.QueryVector(context.Background(), "q")
				ended <- err
			}()
		}
		synctest.Wait()
		start := time.Now()
		close(p.gate)
		first, second := <-ended, <-ended
		if !errors.Is(second, errRetryAfterAboveCap) {
			t.Errorf("FAIL [N7] the second caller ended with %v", second)
		}
		checkQueryDropped(t, "N7", e, p, first, time.Since(start))
	})
}

// TestRetryWaitCancelled is N9: a caller whose context ends during a wait leaves at once, and no retry follows.
func TestRetryWaitCancelled(t *testing.T) {
	for name, embed := range map[string]func(context.Context, *Engine) error{
		"a search": func(ctx context.Context, e *Engine) error {
			_, err := e.Search(ctx, "q", 5)
			return err
		},
		"a document": func(ctx context.Context, e *Engine) error { return e.AddDocument(ctx, "id", "text") },
		"a query": func(ctx context.Context, e *Engine) error {
			_, err := e.QueryVector(ctx, "q")
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := &retryProvider{header: "60", long: 1}
				e := retryEngine(t, p)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				time.AfterFunc(10*time.Second, cancel)
				start := time.Now()
				err := embed(ctx, e)
				if took := time.Since(start); !errors.Is(err, context.Canceled) || took != 10*time.Second {
					t.Errorf("FAIL [N9] the embed ended after %v with %v, want the cancel after 10s", took, err)
				}
				time.Sleep(100 * time.Hour)
				synctest.Wait()
				if n := p.calls.Load(); n != 1 {
					t.Errorf("FAIL [N9] %d requests, want 1", n)
				}
			})
		})
	}
}
