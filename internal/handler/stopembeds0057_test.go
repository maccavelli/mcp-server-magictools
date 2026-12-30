package handler

// 0057 Phase 3, pass 8 (rows R1 and T1 to T4; owner ruling 2026-12-30, "Cap it and cancel on stop (Recommended)"):
// a long Retry-After never holds a prompt embed's place, and a server stop cancels the embeds in flight. The embedder
// is the real HTTP client over a fake transport inside synctest bubbles, so no wall clock decides.

import (
	"cmp"
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// embedFake is the provider. An input holding "long" is answered status (429 when zero) with retryAfter. An input
// holding "held" waits for release or for the request's end. Every other input gets a vector.
type embedFake struct {
	status     int
	retryAfter string
	release    chan struct{}
	calls      atomic.Int32
	live       atomic.Int32 // held requests not yet returned
}

func (f *embedFake) RoundTrip(r *http.Request) (*http.Response, error) {
	f.calls.Add(1)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	if strings.Contains(string(body), "long") {
		return &http.Response{StatusCode: cmp.Or(f.status, http.StatusTooManyRequests), Request: r,
			Header: http.Header{"Retry-After": {f.retryAfter}}, Body: http.NoBody}, nil
	}
	if strings.Contains(string(body), "held") {
		f.live.Add(1)
		defer f.live.Add(-1)
		select {
		case <-f.release:
		case <-r.Context().Done():
			return nil, r.Context().Err()
		}
	}
	vec := `{"embeddings":[[1` + strings.Repeat(",0", oneVectorDims-1) + `]]}`
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Request: r,
		Body: io.NopCloser(strings.NewReader(vec))}, nil
}

// newStopHandler is a handler whose engine embeds through the real HTTP client, answered by f. The client has no
// transport of its own, so it uses http.DefaultTransport.
func newStopHandler(t *testing.T, f *embedFake) *OrchestratorHandler {
	t.Helper()
	h, _ := newOneVectorHandler(t)
	cfg := &config.Config{}
	cfg.Intelligence.EmbeddingProvider = "ollama"
	cfg.Intelligence.EmbeddingModel = "fake"
	cfg.Intelligence.EmbeddingAPIURL = "http://embed.invalid"
	cfg.Intelligence.EmbeddingDimensionality = oneVectorDims
	prevTransport := http.DefaultTransport
	http.DefaultTransport = f
	t.Cleanup(func() { http.DefaultTransport = prevTransport })
	// newOneVectorHandler's cleanup puts the engine from before the test back.
	vector.GlobalEngine = vector.NewTestEngine(vector.NewEmbedderFromConfig(cfg), oneVectorDims)
	return h
}

func (h *OrchestratorHandler) startTestPrompt(prompt string) {
	h.alignEmbedUserPrompt(context.Background(), prompt)()
}

func TestLongRetryAfterNeverHoldsPromptPlaces(t *testing.T) {
	f := &embedFake{retryAfter: "3600"}
	h := newStopHandler(t, f)
	synctest.Test(t, func(t *testing.T) {
		base := countsSince(promptCounts{})
		for _, p := range []string{"long 1", "long 2", "long 3", "long 4"} {
			h.startTestPrompt(p)
		}
		synctest.Wait()
		if n := h.promptEmbeds.inFlight.Load(); n != 0 {
			t.Errorf("FAIL [R1] %d places held by embeds asked to wait an hour", n)
		}
		h.startTestPrompt("prompt after")
		synctest.Wait()
		if _, ok := vector.GlobalEngine.MemoVector("prompt after"); !ok {
			t.Error("FAIL [R1] a prompt after four long 429 answers was not embedded")
		}
		if got := countsSince(base); got != (promptCounts{failed: 4}) {
			t.Errorf("FAIL [R1] counted %+v, want four failed embeds", got)
		}
		h.promptEmbeds.wg.Wait()
	})
}

// stopAndCheck stops the prompt embeds and fails unless the stop returned with none left, having waited for them
// and not for the clock.
func stopAndCheck(t *testing.T, row string, h *OrchestratorHandler, release func()) {
	t.Helper()
	start := time.Now()
	stopped := make(chan struct{})
	go func() {
		h.StopPromptEmbeds()
		close(stopped)
	}()
	synctest.Wait()
	select {
	case <-stopped:
	default:
		t.Errorf("FAIL [%s] the stop did not return", row)
		release()
		<-stopped
	}
	if n := h.promptEmbeds.inFlight.Load(); n != 0 || time.Since(start) != 0 {
		t.Errorf("FAIL [%s] after the stop %d places are held, %v later", row, n, time.Since(start))
	}
}

func TestStopCancelsPromptEmbeds(t *testing.T) {
	for name, tc := range map[string]struct{ row, prompt string }{
		"during a Retry-After wait":      {"T1", "long wait"},
		"while the request is in flight": {"T2", "held request"},
	} {
		t.Run(name, func(t *testing.T) {
			f := &embedFake{retryAfter: "30"}
			h := newStopHandler(t, f)
			synctest.Test(t, func(t *testing.T) {
				f.release = make(chan struct{})
				base := countsSince(promptCounts{})
				h.startTestPrompt(tc.prompt)
				synctest.Wait()
				if n := h.promptEmbeds.inFlight.Load(); n != 1 || f.calls.Load() != 1 {
					t.Fatalf("FAIL [%s] %d embeds in flight after %d requests, want 1 and 1", tc.row, n, f.calls.Load())
				}
				stopAndCheck(t, tc.row, h, func() { close(f.release) })
				synctest.Wait()
				if n := f.live.Load(); n != 0 {
					t.Errorf("FAIL [%s] the request was not cancelled: %d still held", tc.row, n)
					close(f.release)
				}
				time.Sleep(time.Hour) // the bubble's clock: a retry still pending would be sent
				if n := f.calls.Load(); n != 1 {
					t.Errorf("FAIL [%s] %d requests, want none after the stop", tc.row, n)
				}
				h.promptEmbeds.wg.Wait()
				if got := countsSince(base); got != (promptCounts{}) {
					t.Errorf("FAIL [%s] a stopped embed was counted as a drop: %+v", tc.row, got)
				}
				if vector.GlobalEngine.QueryEmbedFailed(tc.prompt) {
					t.Errorf("FAIL [%s] a stopped embed was recorded as a failure", tc.row)
				}
			})
		})
	}
}

func TestStopWithNoPromptEmbeds(t *testing.T) {
	f := &embedFake{}
	h := newStopHandler(t, f)
	synctest.Test(t, func(t *testing.T) {
		base := countsSince(promptCounts{})
		stopAndCheck(t, "T3", h, func() {})
		stopAndCheck(t, "T3", h, func() {})
		// With every place taken, a start that reached the bound would count the prompt: a stopped server does not.
		h.promptEmbeds.inFlight.Store(promptEmbedLimit)
		h.startTestPrompt("prompt late")
		h.promptEmbeds.inFlight.Store(0)
		h.startTestPrompt("prompt later")
		synctest.Wait()
		h.promptEmbeds.wg.Wait()
		if n := f.calls.Load(); n != 0 {
			t.Errorf("FAIL [T4] a prompt after the stop made %d requests", n)
		}
		if got := countsSince(base); got != (promptCounts{}) {
			t.Errorf("FAIL [T4] a prompt after the stop was counted: %+v", got)
		}
	})
}

// TestStopWaitsForPromptEmbeds is T1's wait: the stop does not return while an embed's goroutine runs. The goroutine
// is the test's own, so that nothing but the stop decides.
func TestStopWaitsForPromptEmbeds(t *testing.T) {
	h := newStopHandler(t, &embedFake{})
	synctest.Test(t, func(t *testing.T) {
		release, stopped := make(chan struct{}), make(chan struct{})
		h.promptEmbeds.wg.Go(func() { <-release })
		go func() {
			h.StopPromptEmbeds()
			close(stopped)
		}()
		synctest.Wait()
		select {
		case <-stopped:
			t.Error("FAIL [T1] the stop returned while an embed's goroutine was running")
		default:
		}
		close(release)
		<-stopped
	})
}

func TestStopRacesPromptStarts(t *testing.T) {
	f := &embedFake{}
	h := newStopHandler(t, f)
	synctest.Test(t, func(t *testing.T) {
		f.release = make(chan struct{})
		started := make(chan struct{}, promptEmbedLimit)
		for _, p := range []string{"held 1", "held 2", "held 3", "held 4"} {
			go func() {
				h.startTestPrompt(p)
				started <- struct{}{}
			}()
		}
		stopped := make(chan struct{})
		go func() {
			h.StopPromptEmbeds()
			close(stopped)
		}()
		for range promptEmbedLimit {
			<-started
		}
		synctest.Wait()
		select {
		case <-stopped:
		default:
			t.Error("FAIL [T4] the stop did not return")
		}
		if n, live := h.promptEmbeds.inFlight.Load(), f.live.Load(); n != 0 || live != 0 {
			t.Errorf("FAIL [T4] after the stop %d places and %d requests are held", n, live)
			close(f.release)
		}
		<-stopped
		h.promptEmbeds.wg.Wait()
	})
}
