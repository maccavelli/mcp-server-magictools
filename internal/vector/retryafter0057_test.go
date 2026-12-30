package vector

// 0057 Phase 3, pass 8 (rows R1 to R10; owner ruling 2026-12-30, "Cap it and cancel on stop (Recommended)"): a
// Retry-After above RetryAfterCap fails the prompt's embed, and no other. The transports are fakes inside synctest
// bubbles, so every wait is on the bubble's clock: none takes real time and no wall clock decides.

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

// retryProvider answers its first long calls with status 429 and the header, and every later one with a vector. A
// call made before gate is closed waits for it; a nil gate holds nothing.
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
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Request: r,
		Body: io.NopCloser(strings.NewReader(`{"embeddings":[[1]]}`))}, nil
}

// retryEngine is an engine over the real HTTP embedding client, answered by p.
func retryEngine(t *testing.T, p *retryProvider) *Engine {
	t.Helper()
	useTransport(t, p)
	return NewTestEngine(&OllamaEmbedder{apiURL: "http://embed.invalid", model: "m"}, 1)
}

// checkDropped fails unless the prompt's embed of text was dropped for its Retry-After: at once, after one request.
func checkDropped(t *testing.T, row string, e *Engine, p *retryProvider, text string, err error, took time.Duration) {
	t.Helper()
	if !errors.Is(err, errRetryAfterAboveCap) || took != 0 {
		t.Errorf("FAIL [%s] the embed ended after %v with %v, want it dropped at once", row, took, err)
	}
	if !e.QueryEmbedFailed(text) {
		t.Errorf("FAIL [%s] the drop is not in the last-outcome table", row)
	}
	if _, ok := e.MemoVector(text); ok {
		t.Errorf("FAIL [%s] a dropped embed is memoized", row)
	}
	time.Sleep(100 * time.Hour) // the bubble's clock: any retry still pending would be sent
	synctest.Wait()
	if n := p.calls.Load(); n != 1 {
		t.Errorf("FAIL [%s] %d requests, want 1", row, n)
	}
}

func TestPromptRetryAfterCap(t *testing.T) {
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
				vec, err := e.PromptVector(context.Background(), "q")
				took := time.Since(start)
				if tc.dropped {
					checkDropped(t, tc.row, e, p, "q", err, took)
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

func TestPromptRetryAfterCapPerWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &retryProvider{header: "60", long: 3}
		e := retryEngine(t, p)
		start := time.Now()
		_, err := e.PromptVector(context.Background(), "q")
		if took := time.Since(start); err != nil || took != 180*time.Second || p.calls.Load() != 4 {
			t.Errorf("FAIL [R6] error %v after %v and %d requests, want a vector after 3m0s and 4", err, took,
				p.calls.Load())
		}
	})
}

func TestRetryAfterCapOnlyForPrompts(t *testing.T) {
	for name, embed := range map[string]func(*Engine) error{
		"the align query": func(e *Engine) error {
			_, err := e.QueryVector(context.Background(), "q")
			return err
		},
		"a document": func(e *Engine) error { return e.AddDocument(context.Background(), "id", "text") },
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := &retryProvider{header: "61", long: 1}
				e := retryEngine(t, p)
				start := time.Now()
				err := embed(e)
				if took := time.Since(start); err != nil || took != 61*time.Second || p.calls.Load() != 2 {
					t.Errorf("FAIL [R8] error %v after %v and %d requests, want success after 1m1s and 2", err, took,
						p.calls.Load())
				}
			})
		})
	}
}

// TestPromptRetryAfterSharedFlight is R9 and R10: a prompt and a query of one text share one embed; a long
// Retry-After drops the prompt and leaves the query to its wait.
func TestPromptRetryAfterSharedFlight(t *testing.T) {
	for name, tc := range map[string]struct {
		row         string
		promptFirst bool
		joinLate    bool
	}{
		"the query first":                  {row: "R9"},
		"the prompt joins during the wait": {row: "R9", joinLate: true},
		"the prompt first":                 {row: "R10", promptFirst: true},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := &retryProvider{header: "61", long: 1, gate: make(chan struct{})}
				e := retryEngine(t, p)
				prompt, query := make(chan error, 1), make(chan error, 1)
				startPrompt := func() {
					go func() {
						_, err := e.PromptVector(context.Background(), "q")
						prompt <- err
					}()
					synctest.Wait()
				}
				startQuery := func() {
					go func() {
						_, err := e.QueryVector(context.Background(), "q")
						query <- err
					}()
					synctest.Wait()
				}
				switch {
				case tc.promptFirst:
					startPrompt()
					startQuery()
					close(p.gate)
				case tc.joinLate:
					startQuery()
					close(p.gate)
					synctest.Wait()
					startPrompt()
				default:
					startQuery()
					startPrompt()
					close(p.gate)
				}
				synctest.Wait()
				select {
				case err := <-prompt:
					if !errors.Is(err, errRetryAfterAboveCap) {
						t.Errorf("FAIL [%s] the prompt's embed ended with %v", tc.row, err)
					}
				default:
					t.Errorf("FAIL [%s] the prompt is still waiting on a 61 s Retry-After", tc.row)
					<-prompt
				}
				if err := <-query; err != nil {
					t.Errorf("FAIL [%s] the query that shared the embed failed: %v", tc.row, err)
				}
				if _, ok := e.MemoVector("q"); !ok || e.QueryEmbedFailed("q") {
					t.Errorf("FAIL [%s] the query's vector is not memoized, or is recorded as failed", tc.row)
				}
				if n := p.calls.Load(); n != 2 {
					t.Errorf("FAIL [%s] %d requests, want 2", tc.row, n)
				}
			})
		})
	}
}
