package llm

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

func TestWithRetry_Cancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	// mock server returning a retryable error to force the retry loop
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer ts.Close()

	p, err := NewProvider("claude", "key", "model", llmprovider.WithBaseURL(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	wrapped := llmprovider.WithRetry(p, llmprovider.RetryPolicy{MaxAttempts: 3, BaseDelay: 10 * time.Millisecond})

	// cancel immediately so the retry wait hits ctx.Done()
	cancel()

	_, err = GenerateText(ctx, wrapped, "say hello")
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Errorf("expected context canceled, got %v", err)
	}
}
