package intelligence

// 0057 Phase 3, pass 9 (rows N3 and N4; owner ruling 2026-12-30, "Same cap for all embeds (Recommended)"): a
// document whose embed is asked to wait above the cap fails at once, and a later sweep embeds it.

import (
	"context"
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

// limitedOnce asks its first request to wait an hour and answers every later one with a vector.
type limitedOnce struct{ calls atomic.Int32 }

func (l *limitedOnce) RoundTrip(r *http.Request) (*http.Response, error) {
	if l.calls.Add(1) == 1 {
		return &http.Response{StatusCode: http.StatusTooManyRequests, Request: r,
			Header: http.Header{"Retry-After": {"3600"}}, Body: http.NoBody}, nil
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Request: r,
		Body: io.NopCloser(strings.NewReader(`{"embeddings":[[1,0,0,0,0,0,0,0]]}`))}, nil
}

func TestVectorBackfill_RetryAfterAboveCapIsRetried(t *testing.T) {
	t.Chdir(t.TempDir())
	store, err := db.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	cfg := &config.Config{}
	cfg.Intelligence.EmbeddingProvider = "ollama"
	cfg.Intelligence.EmbeddingModel = "test"
	cfg.Intelligence.EmbeddingAPIURL = "http://embed.invalid"
	cfg.Intelligence.EmbeddingDimensionality = 8
	cfg.Intelligence.VectorEnabled = true

	fake := &limitedOnce{}
	prevTransport := http.DefaultTransport
	http.DefaultTransport = fake
	defer func() { http.DefaultTransport = prevTransport }()
	prev := vector.GlobalEngine
	vector.GlobalEngine = vector.NewTestEngine(vector.NewEmbedderFromConfig(cfg), 8)
	defer func() { vector.GlobalEngine = prev }()

	if err := store.SaveTool(&db.ToolRecord{URN: "srv:t", Name: "t", Server: "srv", Description: "a tool"}); err != nil {
		t.Fatal(err)
	}
	stored := func() string {
		rec, err := store.GetTool("srv:t")
		if err != nil {
			t.Fatal(err)
		}
		return rec.EmbeddingHash
	}

	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		runVectorBackfillSweep(context.Background(), store, cfg, newEmbedBackoff())
		if took := time.Since(start); took != 0 || fake.calls.Load() != 1 {
			t.Errorf("FAIL [N3] the sweep took %v and %d requests, want the embed to fail at once", took,
				fake.calls.Load())
		}
		if vector.GlobalEngine.HasDocument("srv:t") || stored() != "" {
			t.Error("FAIL [N3] a failed embed left a document or a hash behind")
		}
	})
	// Outside the bubble: a successful sweep writes to the store, whose goroutines are not the bubble's. It waits for
	// nothing, the provider answering at once.
	runVectorBackfillSweep(context.Background(), store, cfg, newEmbedBackoff())
	if !vector.GlobalEngine.HasDocument("srv:t") || stored() == "" {
		t.Error("FAIL [N4] the next sweep did not embed the document")
	}
}
