package llm

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// testRetryDelay is the minimal backoff for retry tests.
const testRetryDelay = time.Nanosecond

// textResponse builds a one-message response for mocks.
func textResponse(text string) *llmprovider.Response {
	return &llmprovider.Response{
		Output: []llmprovider.Item{llmprovider.MessageItem{Role: llmprovider.RoleAssistant, Text: text}},
	}
}

// requestText extracts the first user message's text from a request.
func requestText(req *llmprovider.Request) string {
	for _, item := range req.Input {
		if m, ok := item.(llmprovider.MessageItem); ok {
			return m.Text
		}
	}
	return ""
}

type mockProvider struct{}

func (m *mockProvider) ID() llmprovider.ProviderID             { return "mock" }
func (m *mockProvider) Capabilities() llmprovider.Capabilities { return llmprovider.Capabilities{} }
func (m *mockProvider) Generate(_ context.Context, req *llmprovider.Request) (*llmprovider.Response, error) {
	if strings.Contains(requestText(req), "empty") {
		return &llmprovider.Response{}, nil
	}
	return textResponse("mocked result"), nil
}

func TestMockProvider_ID(t *testing.T) {
	m := &mockProvider{}
	if m.ID() != "mock" {
		t.Errorf("expected id mock, got %s", m.ID())
	}
}

func TestMockProvider_Generate(t *testing.T) {
	m := &mockProvider{}
	got, err := GenerateText(context.Background(), m, "hello")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if got != "mocked result" {
		t.Errorf("expected mocked result, got %s", got)
	}
}

// TestWithRetry pins the SDK retry semantics the hydrator adopts:
// MaxAttempts counts the first try, so retries+1 attempts in total.
func TestWithRetry(t *testing.T) {
	ctx := context.Background()

	t.Run("success first try", func(t *testing.T) {
		p := llmprovider.WithRetry(&mockProvider{}, llmprovider.RetryPolicy{MaxAttempts: 4, BaseDelay: testRetryDelay})
		got, err := GenerateText(ctx, p, "hello")
		if err != nil {
			t.Errorf("expected success, got %v", err)
		}
		if got != "mocked result" {
			t.Errorf("expected mocked result, got %s", got)
		}
	})

	t.Run("retry on retryable error until success", func(t *testing.T) {
		failCount := 0
		failThenSuccess := &mockFailProvider{
			failUntil: 2,
			failErr:   fmt.Errorf("upstream gone: %w", llmprovider.ErrProviderUnavailable),
			OnFail:    func() { failCount++ },
		}
		p := llmprovider.WithRetry(failThenSuccess, llmprovider.RetryPolicy{MaxAttempts: 4, BaseDelay: testRetryDelay})
		got, err := GenerateText(ctx, p, "hello")
		if err != nil {
			t.Errorf("expected eventually successful, got %v", err)
		}
		if got != "eventual success" {
			t.Errorf("expected eventual success, got %s", got)
		}
		if failCount != 2 {
			t.Errorf("expected 2 failures before success, got %d", failCount)
		}
	})

	t.Run("exhaust attempts", func(t *testing.T) {
		mFail := &mockFailProvider{failUntil: 5, failErr: fmt.Errorf("upstream gone: %w", llmprovider.ErrProviderUnavailable)}
		p := llmprovider.WithRetry(mFail, llmprovider.RetryPolicy{MaxAttempts: 3, BaseDelay: testRetryDelay})
		_, err := GenerateText(ctx, p, "hello")
		if err == nil {
			t.Error("expected error after attempts exhausted, got nil")
		}
		if mFail.attempts != 3 {
			t.Errorf("MaxAttempts=3 must mean exactly 3 tries, got %d", mFail.attempts)
		}
	})

	t.Run("non-retryable error is not retried", func(t *testing.T) {
		mFail := &mockFailProvider{failUntil: 5, failErr: fmt.Errorf("bad key: %w", llmprovider.ErrAuthFailure)}
		p := llmprovider.WithRetry(mFail, llmprovider.RetryPolicy{MaxAttempts: 3, BaseDelay: testRetryDelay})
		_, err := GenerateText(ctx, p, "hello")
		if err == nil {
			t.Error("expected auth error, got nil")
		}
		if mFail.attempts != 1 {
			t.Errorf("auth failure must not be retried, got %d tries", mFail.attempts)
		}
	})
}

type mockFailProvider struct {
	failUntil int
	attempts  int
	failErr   error
	OnFail    func()
}

func (m *mockFailProvider) ID() llmprovider.ProviderID             { return "fail" }
func (m *mockFailProvider) Capabilities() llmprovider.Capabilities { return llmprovider.Capabilities{} }
func (m *mockFailProvider) Generate(_ context.Context, _ *llmprovider.Request) (*llmprovider.Response, error) {
	m.attempts++
	if m.attempts <= m.failUntil {
		if m.OnFail != nil {
			m.OnFail()
		}
		return nil, m.failErr
	}
	return textResponse("eventual success"), nil
}

func TestOpenAIListModels(t *testing.T) {
	p, err := NewProvider("openai", "test-key", "gpt-4o")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.(llmprovider.ModelLister); !ok {
		t.Error("OpenAI must implement ModelLister")
	}
}

func TestClaudeListModels(t *testing.T) {
	p, err := NewProvider("claude", "test-key", "claude-test")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.(llmprovider.ModelLister); !ok {
		t.Error("Claude must implement ModelLister")
	}
}
