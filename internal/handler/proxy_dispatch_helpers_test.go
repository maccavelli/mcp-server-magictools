package handler

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestProxyEvaluateSqueezeBypass(t *testing.T) {
	h := &OrchestratorHandler{
		Config: &config.Config{
			SqueezeBypass: []string{"test"},
		},
	}

	if !h.proxyEvaluateSqueezeBypass("test:tool", true) {
		t.Error("expected true when bypassMinification is true")
	}

	if !h.proxyEvaluateSqueezeBypass("test:tool", false) {
		t.Error("expected true when matched bypass list")
	}

	if h.proxyEvaluateSqueezeBypass("other:tool", false) {
		t.Error("expected false when not matched")
	}
}

func TestProxyIsRingBufferTarget(t *testing.T) {
	h := &OrchestratorHandler{
		Config: &config.Config{
			RingBufferTargets: []string{"test"},
		},
	}

	if !h.proxyIsRingBufferTarget("test:tool") {
		t.Error("expected true for matched target")
	}

	if h.proxyIsRingBufferTarget("other:tool") {
		t.Error("expected false for unmatched target")
	}
}

func TestProxyCheckTokenBudget(t *testing.T) {
	h := &OrchestratorHandler{
		Config: &config.Config{
			TokenSpendThresh: 100,
		},
	}

	// Assuming 0 tokens spent
	res := h.proxyCheckTokenBudget()
	if res != nil {
		t.Error("expected nil when budget not exceeded")
	}
}

func TestProxyDispatchTrace(t *testing.T) {
	h := &OrchestratorHandler{}
	ctx := context.Background()
	_, _ = h.proxyBeginDispatchTrace(ctx, "server", "name", "corr-id")
	proxyEndDispatchTrace("corr-id", 100)
}

func TestProxyRecordDispatchFailure(t *testing.T) {
	h, store, _, tmpDir := newTestHandler(t)
	defer os.RemoveAll(tmpDir)
	defer store.Close()
	req := &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{
			Arguments: []byte(`{}`),
		},
	}
	h.proxyRecordDispatchFailure("server", "name", "urn", "corr-id", req, 10, errors.New("test error"), "src")
}

func TestProxyFinalizeSuccess(t *testing.T) {
	h, store, _, tmpDir := newTestHandler(t)
	defer os.RemoveAll(tmpDir)
	defer store.Close()
	res := &mcp.CallToolResult{}
	h.proxyFinalizeSuccess("cache-key", true, res, time.Now())
}

func TestProxyExecuteLoopback(t *testing.T) {
	h := &OrchestratorHandler{}
	ctx := context.Background()
	req := &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{},
	}
	res, err := h.proxyExecuteLoopback(ctx, req, "name", map[string]any{}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return &mcp.CallToolResult{}, nil
	})
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if res == nil {
		t.Error("expected non-nil result")
	}
}
