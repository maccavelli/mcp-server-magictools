package intelligence

// 0057 Phase 3, pass 11 (rows J1 to J12; owner ruling 2026-12-30, "Pause per failing tool"): a tool whose embed
// failed is not embedded again until the next trigger, while the others go on.

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// byTool refuses every request, asking for an hour's wait, and counts the requests that carried each marker.
type byTool struct {
	mu      sync.Mutex
	markers []string
	asked   map[string]int
	total   int
}

func (b *byTool) RoundTrip(r *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.total++
	for _, m := range b.markers {
		if strings.Contains(string(body), m) {
			b.asked[m]++
		}
	}
	return &http.Response{StatusCode: http.StatusTooManyRequests, Request: r,
		Header: http.Header{"Retry-After": {"3600"}}, Body: http.NoBody}, nil
}

func (b *byTool) requests() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.total
}

// The review's probe: 9 tools to embed, first in key order, and 40 with a cached vector, every request refused.
func TestFailedToolIsAskedOnceUntilTheNextTrigger(t *testing.T) {
	fake := &byTool{asked: map[string]int{}}
	store, cfg := pendingSweep(t, fake, 0)
	save := func(r *db.ToolRecord) {
		if err := store.SaveTool(r); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 9 {
		n := fmt.Sprintf("a%02d", i)
		fake.markers = append(fake.markers, "new "+n)
		save(&db.ToolRecord{URN: "srv:" + n, Name: n, Server: "srv", Description: "new " + n})
	}
	for i := range 40 {
		n := fmt.Sprintf("b%02d", i)
		r := &db.ToolRecord{URN: "srv:" + n, Name: n, Server: "srv", Description: "cached " + n}
		r.EmbeddingHash = db.ComputeEmbeddingHash(embeddingProviderModel(cfg), db.BuildEmbeddingText(r))
		r.Vector = []float32{1, 0, 0, 0, 0, 0, 0, 0}
		save(r)
	}
	missed := telemetry.SearchMetrics.CacheMisses.Load()

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		trigger := make(chan struct{}, 1)
		done := make(chan struct{})
		go func() {
			defer close(done)
			StartHydratorDaemon(ctx, store, cfg, nil, trigger, nil)
		}()
		each := func(row string, want int, when string) {
			time.Sleep(2 * time.Minute)
			synctest.Wait()
			if got := fake.requests(); got != 9*want {
				t.Errorf("FAIL [%s] %s: %d requests, want %d", row, when, got, 9*want)
				return
			}
			fake.mu.Lock()
			defer fake.mu.Unlock()
			for _, m := range fake.markers {
				if fake.asked[m] != want {
					t.Errorf("FAIL [%s] %s: %q asked %d times, want %d", row, when, m, fake.asked[m], want)
				}
			}
		}

		trigger <- struct{}{}
		each("J1", 1, "after the first trigger")
		for i := range 40 {
			if urn := fmt.Sprintf("srv:b%02d", i); !vector.GlobalEngine.HasDocument(urn) {
				t.Errorf("FAIL [J2] %s was not injected from the cache", urn)
			}
		}
		if got := telemetry.SearchMetrics.CacheMisses.Load() - missed; got != 9 {
			t.Errorf("FAIL [J10] %d cache misses counted, want 9", got)
		}
		trigger <- struct{}{}
		each("J4", 2, "after the next trigger")

		cancel()
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Error("FAIL [J8] the daemon did not stop")
		}
	})
}
