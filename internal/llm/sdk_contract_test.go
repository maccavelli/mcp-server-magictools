package llm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
)

// TestPoolConstruction_SDKContract pins the construction path: every tier
// provider is an SDK provider built through NewProvider with the explicit
// output limit, and tier options reach it.
func TestPoolConstruction_SDKContract(t *testing.T) {
	for _, id := range []string{"gemini", "claude", "openai", "ollama"} {
		p, err := NewProvider(id, "dummy-key", "dummy-model")
		if err != nil {
			t.Errorf("NewProvider(%s) failed: %v", id, err)
			continue
		}
		if p.ID() != llmprovider.ProviderID(id) {
			t.Errorf("NewProvider(%s).ID() = %s", id, p.ID())
		}
	}
	if _, err := NewProvider("voyage", "k", "m"); err == nil {
		t.Error("voyage has no SDK descriptor; construction must fail")
	}
}

// TestMessagesRoute_NoLimitRefusal proves the explicit WithMaxTokens keeps a
// Claude (Messages-route) request from the SDK's no-known-limit refusal,
// without any metadata document. The fake endpoint returns a minimal valid
// Messages response; the assertion is that the request reaches the wire at
// all (no ErrInvalidRequest before send).
func TestMessagesRoute_NoLimitRefusal(t *testing.T) {
	var gotBody string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 64*1024)
		n, _ := r.Body.Read(buf)
		gotBody = string(buf[:n])
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-test","content":[{"type":"text","text":"OK"}],"stop_reason":"end_turn","usage":{"input_tokens":3,"output_tokens":1}}`)
	}))
	defer ts.Close()

	p, err := NewProvider("claude", "key", "claude-test", llmprovider.WithBaseURL(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	text, err := GenerateText(context.Background(), p, "Respond with exactly: OK")
	if err != nil {
		if errors.Is(err, llmprovider.ErrInvalidRequest) && strings.Contains(err.Error(), "limit") {
			t.Fatalf("Messages-route limit refusal fired despite WithMaxTokens: %v", err)
		}
		t.Fatalf("unexpected error: %v", err)
	}
	if text != "OK" {
		t.Errorf("text = %q", text)
	}
	if !strings.Contains(gotBody, "max_tokens") {
		t.Errorf("request body carries no max_tokens: %s", gotBody)
	}
}

// TestErrorTaxonomy_SDKSentinels pins that the pool's re-exported sentinels
// are the SDK's, so errors.Is classification of SDK errors keeps working.
func TestErrorTaxonomy_SDKSentinels(t *testing.T) {
	for _, pair := range [][2]error{
		{ErrRateLimited, llmprovider.ErrRateLimited},
		{ErrProviderUnavailable, llmprovider.ErrProviderUnavailable},
		{ErrAuthFailure, llmprovider.ErrAuthFailure},
	} {
		// Identity, not errors.Is: the pool must re-export the SDK's own
		// sentinel values so classification cannot drift.
		if !errors.Is(pair[0], pair[1]) || !errors.Is(pair[1], pair[0]) { //nolint:errorlint // identity check is the point
			t.Fatalf("pool sentinel %v is not the SDK sentinel %v", pair[0], pair[1])
		}
	}
	wrapped := fmt.Errorf("pool: %w", &llmprovider.APIError{Status: 429, Kind: llmprovider.ErrRateLimited})
	if !errors.Is(wrapped, ErrRateLimited) {
		t.Error("wrapped APIError must classify as rate limited")
	}
}

// TestRateLimitedRetryAfter pins the handler's Retry-After: the server's
// hint when the APIError carries one, the 2s default otherwise.
func TestRateLimitedRetryAfter(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantHeader string
	}{
		{"server hint", &llmprovider.APIError{Status: 429, Kind: llmprovider.ErrRateLimited, RetryAfter: 7 * time.Second}, "7"},
		{"no hint", &llmprovider.APIError{Status: 429, Kind: llmprovider.ErrRateLimited}, "2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fast := &poolTestProvider{name: "gemini", failErr: tc.err}
			pool := newTestPool(fast, nil, 3, 10, 500000)
			rec := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/llm/generate", strings.NewReader(`{"prompt":"x","server_name":"s"}`))
			pool.HandleGenerate(rec, req)
			if rec.Code != http.StatusTooManyRequests {
				t.Fatalf("code = %d, body %s", rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Retry-After"); got != tc.wantHeader {
				t.Errorf("Retry-After = %q, want %q", got, tc.wantHeader)
			}
		})
	}
}

// TestTokenAccounting_UsageAndFallback pins the usage rule: reported usage
// wins; the estimate applies only when the provider reports none.
func TestTokenAccounting_UsageAndFallback(t *testing.T) {
	reported := &poolTestProvider{
		name:     "gemini",
		response: strings.Repeat("x", 400), // estimate would be 100
		usage:    llmprovider.Usage{InputTokens: 11, OutputTokens: 31},
	}
	pool := newTestPool(reported, nil, 3, 10, 500000)
	resp, err := pool.Generate(context.Background(), "fast", &Request{Prompt: "p", ServerName: "s"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.TokensUsed != 42 {
		t.Errorf("reported usage: TokensUsed = %d, want 42", resp.TokensUsed)
	}

	estimated := &poolTestProvider{name: "gemini", response: strings.Repeat("x", 400)}
	pool2 := newTestPool(estimated, nil, 3, 10, 500000)
	resp2, err := pool2.Generate(context.Background(), "fast", &Request{Prompt: "p", ServerName: "s"})
	if err != nil {
		t.Fatal(err)
	}
	if resp2.TokensUsed != 100 {
		t.Errorf("no usage: TokensUsed = %d, want the estimate 100", resp2.TokensUsed)
	}
}

// TestKeylessOllama_ThinkingWithoutKey pins the thinking gate: a keyless
// descriptor configures with provider+model only; a keyed one still needs
// its key.
func TestKeylessOllama_ThinkingWithoutKey(t *testing.T) {
	if !thinkingConfigured("ollama", "", "nomic-embed-text", "") {
		t.Error("keyless ollama with model must be configured without a key")
	}
	if thinkingConfigured("gemini", "", "gemini-2.5-flash", "") {
		t.Error("keyed gemini without a key must not be configured")
	}
	if !thinkingConfigured("gemini", "k", "gemini-2.5-flash", "") {
		t.Error("keyed gemini with key and model must be configured")
	}
	if thinkingConfigured("ollama", "", "", "") {
		t.Error("no model means not configured")
	}

	cfg := &config.Config{}
	cfg.Intelligence.Provider = "ollama"
	cfg.Intelligence.Model = "llama3.2"
	cfg.Intelligence.ThinkingProvider = "ollama"
	cfg.Intelligence.ThinkingModel = "llama3.2"
	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if pool.thinking == nil {
		t.Error("keyless ollama thinking tier must construct without a key")
	}
}
