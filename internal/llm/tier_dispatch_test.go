package llm

import (
	"context"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// reasoningTestProvider records the Reasoning field of each request so the
// dispatch test can assert which path was taken.
type reasoningTestProvider struct {
	lastReasoning *llmprovider.Reasoning
	calls         int
	reasoning     llmprovider.Support
}

func (p *reasoningTestProvider) ID() llmprovider.ProviderID { return "reasoning-mock" }
func (p *reasoningTestProvider) Capabilities() llmprovider.Capabilities {
	return llmprovider.Capabilities{Reasoning: p.reasoning}
}
func (p *reasoningTestProvider) Generate(_ context.Context, req *llmprovider.Request) (*llmprovider.Response, error) {
	p.calls++
	p.lastReasoning = req.Reasoning
	return textResponse("out"), nil
}

// TestThinkingDispatch_ReasoningRequest verifies the thinking tier sets a
// Reasoning request on a reasoning-capable provider, and the fast tier never
// does (MADR 0019 state rows: thinking capable / not capable).
func TestThinkingDispatch_ReasoningRequest(t *testing.T) {
	p := &reasoningTestProvider{reasoning: llmprovider.Supported}
	text, _, err := generateForTier(context.Background(), p, "thinking", "prompt")
	if err != nil {
		t.Fatal(err)
	}
	if text != "out" || p.lastReasoning == nil || p.lastReasoning.Effort != llmprovider.EffortHigh {
		t.Errorf("thinking tier: text=%q reasoning=%+v", text, p.lastReasoning)
	}

	p2 := &reasoningTestProvider{reasoning: llmprovider.Supported}
	_, _, err = generateForTier(context.Background(), p2, "fast", "prompt")
	if err != nil {
		t.Fatal(err)
	}
	if p2.lastReasoning != nil {
		t.Errorf("fast tier must send no reasoning, got %+v", p2.lastReasoning)
	}
}

// TestThinkingDispatch_UnsupportedFallsBack verifies a provider whose
// capabilities mark reasoning Unsupported gets the plain request even when
// the thinking tier is asked.
func TestThinkingDispatch_UnsupportedFallsBack(t *testing.T) {
	p := &reasoningTestProvider{reasoning: llmprovider.Unsupported}
	text, _, err := generateForTier(context.Background(), p, "thinking", "prompt")
	if err != nil {
		t.Fatal(err)
	}
	if text != "out" || p.lastReasoning != nil {
		t.Errorf("unsupported reasoning: text=%q reasoning=%+v", text, p.lastReasoning)
	}
}
