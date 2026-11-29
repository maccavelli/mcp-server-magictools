package llm

import (
	"context"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers"
)

// Provider is a type alias re-exporting the SDK's Provider interface:
// ID, Capabilities, Generate(ctx, *Request) (*Response, error).
type Provider = llmprovider.Provider

// PromptRequest builds the single-user-message request the pool and the
// hydrator send. Thinking callers set Reasoning on the returned request.
func PromptRequest(prompt string) *llmprovider.Request {
	return &llmprovider.Request{
		Input: []llmprovider.Item{
			llmprovider.MessageItem{Role: llmprovider.RoleUser, Text: prompt},
		},
	}
}

// GenerateText sends one prompt and returns the response text, using the
// SDK's own convenience so empty-answer classification stays the SDK's.
func GenerateText(ctx context.Context, p Provider, prompt string) (string, error) {
	return llmprovider.GenerateText(ctx, p, PromptRequest(prompt))
}

// defaultMaxTokens is the explicit output limit every MagicTools provider is
// built with. It equals the SDK's own default (settings.newSettings), made
// explicit because a Messages-route request with no known model limit and no
// WithMaxTokens is refused with ErrInvalidRequest (SDK v1.34.0, be6828e).
const defaultMaxTokens = 8192

// NewProvider constructs an SDK provider from config strings. It is the one
// construction path for the pool, its reload, and the hydrator, so every
// consumer gets the same options contract.
func NewProvider(providerID, apiKey, model string, opts ...llmprovider.Option) (Provider, error) {
	base := []llmprovider.Option{
		llmprovider.WithAPIKey(apiKey),
		llmprovider.WithModel(model),
		llmprovider.WithMaxTokens(defaultMaxTokens),
	}
	return providers.New(llmprovider.ProviderID(providerID), append(base, opts...)...)
}
