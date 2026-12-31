package intelligence

// 0057 Phase 3, passes 10 and 11. Pass 10 stopped the whole continuation when every embed of a sweep failed. Pass 11
// (owner ruling 2026-12-30, "Pause per failing tool") replaced that with one hold per failing tool. Pass 12 tests the
// hold in the LLM mode's post-sweep hydration.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// limited gives its first ok requests a vector and refuses every later one: by asking it to wait an hour, or with
// refuse when that is set. A test on the real clock sets refuse to a status that is never retried, so that nothing
// it runs can wait, whatever the cap does.
type limited struct {
	ok      int32
	refuse  int
	calls   atomic.Int32
	sawLate atomic.Bool // a request carried the tool saved during the pause
}

func (l *limited) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		if strings.Contains(string(body), lateTool) {
			l.sawLate.Store(true)
		}
	}
	if l.calls.Add(1) > l.ok {
		if l.refuse != 0 {
			return &http.Response{StatusCode: l.refuse, Request: r, Header: http.Header{}, Body: http.NoBody}, nil
		}
		return &http.Response{StatusCode: http.StatusTooManyRequests, Request: r,
			Header: http.Header{"Retry-After": {"3600"}}, Body: http.NoBody}, nil
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Request: r,
		Body: io.NopCloser(strings.NewReader(`{"embeddings":[[1,0,0,0,0,0,0,0]]}`))}, nil
}

const lateTool = "arrived during the pause"

// pendingSweep builds a store with the given number of unembedded tools, a vector engine on fake, and no LLM.
func pendingSweep(t *testing.T, fake http.RoundTripper, tools int) (*db.Store, *config.Config) {
	t.Helper()
	t.Chdir(t.TempDir())
	store, err := db.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	cfg := &config.Config{}
	cfg.Intelligence.EmbeddingProvider = "ollama"
	cfg.Intelligence.EmbeddingModel = "test"
	cfg.Intelligence.EmbeddingAPIURL = "http://embed.invalid"
	cfg.Intelligence.EmbeddingDimensionality = 8
	cfg.Intelligence.VectorEnabled = true

	prevTransport, prevEngine := http.DefaultTransport, vector.GlobalEngine
	http.DefaultTransport = fake
	vector.GlobalEngine = vector.NewTestEngineAt(vector.NewEmbedderFromConfig(cfg), 8, t.TempDir()+"/graph")
	t.Cleanup(func() { http.DefaultTransport, vector.GlobalEngine = prevTransport, prevEngine })

	for i := range tools {
		saveSweepTool(t, store, i)
	}
	return store, cfg
}

func saveSweepTool(t *testing.T, store *db.Store, i int) {
	t.Helper()
	name := fmt.Sprintf("t%02d", i)
	if err := store.SaveTool(&db.ToolRecord{URN: "srv:" + name, Name: name, Server: "srv", Description: "tool " + name}); err != nil {
		t.Fatal(err)
	}
}

// The daemon under fake time: an hour passes without a real wait.
func TestHydratorHoldsFailedToolsUntilTheNextTrigger(t *testing.T) {
	fake := &limited{}
	store, cfg := pendingSweep(t, fake, 12)

	// The late tool is written by a goroutine outside the bubble, the store's writers not being the bubble's.
	save, saved := make(chan struct{}), make(chan error, 1)
	go func() {
		if _, ok := <-save; ok {
			saved <- store.SaveTool(&db.ToolRecord{URN: "srv:a", Name: "a", Server: "srv", Description: lateTool})
		}
	}()
	defer close(save)

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		trigger := make(chan struct{}, 1)
		done := make(chan struct{})
		go func() {
			defer close(done)
			StartHydratorDaemon(ctx, store, cfg, nil, trigger, nil)
		}()
		after := func(row string, want int32, when string) {
			time.Sleep(time.Minute)
			synctest.Wait()
			if got := fake.calls.Load(); got != want {
				t.Errorf("FAIL [%s] %s: %d requests, want %d", row, when, got, want)
			}
		}

		trigger <- struct{}{}
		after("J3", 12, "a minute after a trigger with every embed failing")
		save <- struct{}{}
		if err := <-saved; err != nil {
			t.Fatal(err)
		}
		after("J7", 12, "a new tool saved while nothing runs, with no trigger")
		trigger <- struct{}{}
		after("J4", 25, "the next trigger")
		if !fake.sawLate.Load() {
			t.Error("FAIL [J7] the next trigger's sweep did not embed the new tool")
		}

		cancel()
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Error("FAIL [J8] the daemon did not stop")
		}
	})
}

// One store, one set of held tools, sweep after sweep with no trigger between them. The refusal is a 400, which is
// never retried, so nothing here waits.
func TestHeldToolsAcrossSweeps(t *testing.T) {
	fake := &limited{refuse: http.StatusBadRequest}
	store, cfg := pendingSweep(t, fake, 12)
	held := newEmbedBackoff()
	sweep := func(row, when string, calls int32, more bool, size int) {
		t.Helper()
		before := fake.calls.Load()
		got := sweepOnce(context.Background(), store, cfg, nil, held)
		if n := fake.calls.Load() - before; got != more || n != calls || len(held.failed) != size {
			t.Errorf("FAIL [%s] %s: more=%v, %d requests, %d held; want more=%v, %d, %d", row, when, got, n,
				len(held.failed), more, calls, size)
		}
	}

	sweep("J2", "the first 10 of 12 fail and the other 2 are still to do", 10, true, 10)
	sweep("J3", "the other 2 fail", 2, false, 12)
	sweep("J1", "every tool held", 0, false, 12)

	rec, err := store.GetTool("srv:t00")
	if err != nil {
		t.Fatal(err)
	}
	rec.Description = "a changed description"
	if err := store.SaveTool(rec); err != nil {
		t.Fatal(err)
	}
	sweep("J5", "a held tool's text changes", 1, false, 12)

	saveSweepTool(t, store, 12)
	sweep("J7", "a new tool between sweeps", 1, false, 13)

	var kept []string
	for i := range 13 {
		if i != 1 {
			kept = append(kept, fmt.Sprintf("srv:t%02d", i))
		}
	}
	if err := store.PurgeStaleServerTools("srv", kept); err != nil {
		t.Fatal(err)
	}
	sweep("J9", "a held tool removed", 0, false, 12)

	cfg.Intelligence.EmbeddingModel = "another"
	sweep("J5", "the embedding model changes", 10, true, 12)
}

// A tool with a cached vector is injected although its neighbours fail, and the failures stay held.
func TestCachedVectorIsNotAProviderSuccess(t *testing.T) {
	fake := &limited{refuse: http.StatusBadRequest}
	store, cfg := pendingSweep(t, fake, 3)
	rec, err := store.GetTool("srv:t02")
	if err != nil {
		t.Fatal(err)
	}
	rec.EmbeddingHash = db.ComputeEmbeddingHash(embeddingProviderModel(cfg), db.BuildEmbeddingText(rec))
	rec.Vector = []float32{1, 0, 0, 0, 0, 0, 0, 0}
	if err := store.SaveTool(rec); err != nil {
		t.Fatal(err)
	}
	held := newEmbedBackoff()
	runVectorBackfillSweep(context.Background(), store, cfg, held)
	runVectorBackfillSweep(context.Background(), store, cfg, held)
	if n := fake.calls.Load(); n != 2 || !vector.GlobalEngine.HasDocument("srv:t02") {
		t.Errorf("FAIL [J2] %d requests, want 2, and the cached vector injected", n)
	}
}

// A success lets the others go on, and only the failures are held.
func TestSuccessesGoOnBesideFailures(t *testing.T) {
	fake := &limited{ok: 1, refuse: http.StatusBadRequest}
	store, cfg := pendingSweep(t, fake, 12)
	held := newEmbedBackoff()
	first := runVectorBackfillSweep(context.Background(), store, cfg, held)
	second := runVectorBackfillSweep(context.Background(), store, cfg, held)
	if !first || second || fake.calls.Load() != 12 || len(held.failed) != 11 {
		t.Errorf("FAIL [J2] more=%v then %v, %d requests, %d held; want true then false, 12, 11", first, second,
			fake.calls.Load(), len(held.failed))
	}
}

// panicking panics on every request.
type panicking struct{ calls atomic.Int32 }

func (p *panicking) RoundTrip(*http.Request) (*http.Response, error) {
	p.calls.Add(1)
	panic("provider transport")
}

// An embed that panics is held like any other failure.
func TestPanickedEmbedIsHeld(t *testing.T) {
	fake := &panicking{}
	store, cfg := pendingSweep(t, fake, 1)
	held := newEmbedBackoff()
	runVectorBackfillSweep(context.Background(), store, cfg, held)
	runVectorBackfillSweep(context.Background(), store, cfg, held)
	if n := fake.calls.Load(); n != 1 {
		t.Errorf("FAIL [J1] %d requests, want 1", n)
	}
}

// The graph backfill of the LLM mode goes through the same hold.
func TestBackfillHoldsFailedTools(t *testing.T) {
	fake := &limited{refuse: http.StatusBadRequest}
	store, cfg := pendingSweep(t, fake, 2)
	targets := collectVectorBackfillTargets(store, cfg, vector.GetEngine(), nil)
	held := newEmbedBackoff()
	runHNSWBackfillIfNeeded(context.Background(), store, cfg, targets, held)
	runHNSWBackfillIfNeeded(context.Background(), store, cfg, targets, held)
	if n := fake.calls.Load(); n != 2 {
		t.Errorf("FAIL [J12] %d requests, want 2", n)
	}
}

// chatServer answers every chat completion with a hydration the hydrator accepts, and anything else with 404. The
// SDK's LLM client has its own transport, not http.DefaultTransport, so the fake LLM is a loopback server.
func chatServer(t *testing.T) *httptest.Server {
	t.Helper()
	answer := `{"synthetic_intents":["find a tool"],"lexical_tokens":["tool"],"negative_triggers":["another"]}`
	body, err := json.Marshal(map[string]any{
		"id": "c1", "object": "chat.completion", "model": "test",
		"choices": []any{map[string]any{"index": 0, "finish_reason": "stop",
			"message": map[string]any{"role": "assistant", "content": answer}}},
		"usage": map[string]any{"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// The post-sweep hydration of the LLM mode holds a failed tool as the backfill does (J12): a second sweep with no
// trigger between does not ask for it, and the sweep after a trigger does. The refusal is a 400, never retried.
func TestPostSweepHydrationHoldsFailedTools(t *testing.T) {
	fake := &limited{refuse: http.StatusBadRequest}
	store, cfg := pendingSweep(t, fake, 1)
	cfg.Intelligence.Provider = "ollama"
	cfg.Intelligence.Model = "test"
	cfg.Intelligence.APIURL = chatServer(t).URL
	cfg.Intelligence.TimeoutSeconds = 30
	ctx := context.Background()
	providers := initProviders(ctx, cfg, nil)
	held := newEmbedBackoff()
	sweep := func(when string, want int32) {
		t.Helper()
		before := fake.calls.Load()
		sweepOnce(ctx, store, cfg, providers, held)
		if n := fake.calls.Load() - before; n != want {
			t.Errorf("FAIL [J12] %s: %d embed requests, want %d", when, n, want)
		}
	}

	sweep("the tool's first sweep, its embed in the post-sweep hydration", 1)
	intel, err := store.GetIntelligence("srv:t00")
	if err != nil || intel == nil || intel.AnalysisStatus != analysisStatusHydrated {
		t.Fatalf("FAIL [J12] the LLM did not hydrate the tool: %+v, %v", intel, err)
	}
	sweep("a second sweep with no trigger between", 0)
	held.clear() // what each trigger does (StartHydratorDaemon)
	sweep("the sweep after a trigger", 1)
}

// slowly spends the sweep's two minutes. The tool named t00 is asked to wait 50 s twice and then refused; every
// other request hangs until its context ends.
type slowly struct{ first, second, third atomic.Int32 }

func (s *slowly) RoundTrip(r *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	switch {
	case strings.Contains(string(body), "tool t00"):
		status, header := http.StatusTooManyRequests, http.Header{"Retry-After": {"50"}}
		if s.first.Add(1) > 2 {
			status, header = http.StatusBadRequest, http.Header{}
		}
		return &http.Response{StatusCode: status, Header: header, Request: r, Body: http.NoBody}, nil
	case strings.Contains(string(body), "tool t01"):
		s.second.Add(1)
	default:
		s.third.Add(1)
	}
	<-r.Context().Done()
	return nil, r.Context().Err()
}

// A tool the sweep's budget cut off, behind another's embed, is not held: it gets a budget of its own. A tool that
// fails with the whole budget to itself is held, so a provider that hangs ends the continuation.
func TestSweepBudget(t *testing.T) {
	fake := &slowly{}
	store, cfg := pendingSweep(t, fake, 3)
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		trigger := make(chan struct{}, 1)
		done := make(chan struct{})
		go func() {
			defer close(done)
			StartHydratorDaemon(ctx, store, cfg, nil, trigger, nil)
		}()
		trigger <- struct{}{}
		time.Sleep(time.Hour)
		synctest.Wait()
		// Exact request counts. An ask is one request when the budget is already spent or ends before the embed
		// client's 30 s timeout, and four when it has the whole budget (30 s attempts after waits of 1, 2 and 4 s). The
		// first: three requests in sweep 1, then held. The second: cut in sweep 1 (1), asked a second time in its own
		// sweep 2 (4), then held: 5. The third: cut in sweeps 1 and 2 (1 each), its own sweep 3 (4), then held: 6.
		second, third := fake.second.Load(), fake.third.Load()
		if fake.first.Load() != 3 || second != 5 || third != 6 {
			t.Errorf("FAIL [J11] requests %d, %d, %d: want 3 for the first; 5 for the second, asked a second time in its "+
				"own sweep; 6 for the third, asked in each sweep until its own", fake.first.Load(), second, third)
		}
		time.Sleep(time.Hour)
		synctest.Wait()
		if fake.first.Load() != 3 || fake.second.Load() != second || fake.third.Load() != third {
			t.Errorf("FAIL [J11] still asking after an hour: %d, %d, %d", fake.first.Load(), fake.second.Load(),
				fake.third.Load())
		}
		cancel()
		<-done
	})
}
