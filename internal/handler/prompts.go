package handler

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MinifyPromptResponse provides type-safe payload minification.
// It removes empty Description fields to neutralize runtime type-assertion panics in IDE renderers.
// It also enforces a strict 5MB character/byte cap limit on all TextContent to prevent OOM crashes.
func (h *OrchestratorHandler) MinifyPromptResponse(res *mcp.GetPromptResult) *mcp.GetPromptResult {
	if res == nil {
		return nil
	}
	if res.Description == "" {
		res.Description = "Proxy Prompt"
	}

	// Enforce 5MB limit
	const maxBytes = 5 * 1024 * 1024
	if len(res.Messages) > 0 {
		for _, msg := range res.Messages {
			if content, ok := msg.Content.(*mcp.TextContent); ok {
				if len(content.Text) > maxBytes {
					content.Text = content.Text[:maxBytes] + "\n\n[TRUNCATED: Exceeded 5MB Limit]"
				}
			}
		}
	}

	return res
}

// PromptsMiddleware intercepts 'prompts/list' and 'prompts/get' to inject Tier 1 cache results
// and route namespaced requests to downstream servers.
func (h *OrchestratorHandler) PromptsMiddleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		switch method {
		case "prompts/list":
			return h.handlePromptsList(ctx, next, method, req)
		case "prompts/get":
			return h.handlePromptsGet(ctx, next, method, req)
		default:
			return next(ctx, method, req)
		}
	}
}
