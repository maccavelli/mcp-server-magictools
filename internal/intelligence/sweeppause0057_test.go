package intelligence

// 0057 Phase 3, pass 10 (rows H1 to H7; owner ruling 2026-12-30, "Stop when a whole sweep fails (Recommended)"): a
// vector-only sweep in which every embed failed reports no more work, so the daemon asks the provider nothing more
// until the next trigger (boot or sync_servers).

import (
	"context"
	"fmt"
	"io"
	"net/http"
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
func TestHydratorPausesAfterWholeSweepFails(t *testing.T) {
	fake := &limited{}
	store, cfg := pendingSweep(t, fake, 12)

	// The late tool is written by a goroutine outside the bubble, the store's writers not being the bubble's. Its URN
	// sorts first, so the next sweep has it.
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
		after("H1", 10, "a minute after a sweep whose embeds all failed")
		save <- struct{}{}
		if err := <-saved; err != nil {
			t.Fatal(err)
		}
		after("H5", 10, "a new tool saved while paused, with no trigger")
		trigger <- struct{}{}
		after("H4", 20, "the next trigger")
		if !fake.sawLate.Load() {
			t.Error("FAIL [H5] the next trigger's sweep did not embed the tool saved during the pause")
		}

		cancel()
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Error("FAIL [H6] the paused daemon did not stop")
		}
	})
}

// A sweep reports more work unless every embed in it failed.
func TestVectorSweepMoreWork(t *testing.T) {
	for _, tc := range []struct {
		row   string
		tools int
		ok    int32
		calls int32
		more  bool
	}{
		{"H1 all fail", 12, 0, 10, false},
		{"H2 one succeeds", 12, 1, 10, true},
		{"H2 all but one succeed", 12, 9, 10, true},
		{"H3 none pending", 0, 0, 0, false},
	} {
		t.Run(tc.row, func(t *testing.T) {
			fake := &limited{ok: tc.ok, refuse: http.StatusBadRequest}
			store, cfg := pendingSweep(t, fake, tc.tools)
			more := runVectorBackfillSweep(context.Background(), store, cfg)
			if more != tc.more || fake.calls.Load() != tc.calls {
				t.Errorf("FAIL [%s] more=%v with %d requests, want more=%v with %d", tc.row, more, fake.calls.Load(), tc.more, tc.calls)
			}
		})
	}
}

// Vectors injected from the cache make no request and are progress: the sweep goes on to the tools behind them.
func TestVectorSweepCachedVectorsAreProgress(t *testing.T) {
	fake := &limited{refuse: http.StatusBadRequest}
	store, cfg := pendingSweep(t, fake, 12)
	rec, err := store.GetTool("srv:t00")
	if err != nil {
		t.Fatal(err)
	}
	rec.EmbeddingHash = db.ComputeEmbeddingHash(embeddingProviderModel(cfg), db.BuildEmbeddingText(rec))
	rec.Vector = []float32{1, 0, 0, 0, 0, 0, 0, 0}
	if err := store.SaveTool(rec); err != nil {
		t.Fatal(err)
	}
	if more := runVectorBackfillSweep(context.Background(), store, cfg); !more || fake.calls.Load() != 9 {
		t.Errorf("FAIL [H7] more=%v with %d requests, want more=true with 9", more, fake.calls.Load())
	}
}
