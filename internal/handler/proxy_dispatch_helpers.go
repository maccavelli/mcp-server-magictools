package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/intelligence"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *OrchestratorHandler) proxyExecuteLoopback(
	ctx context.Context,
	req *mcp.CallToolRequest,
	name string,
	arguments map[string]any,
	handler func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error),
) (*mcp.CallToolResult, error) {
	slog.Info("gateway: loopback dispatch", "tool", name)

	unwrappedBytes := marshalJSONOrEmpty(arguments)
	nativeReq := *req
	paramsCopy := *req.Params
	paramsCopy.Name = name
	paramsCopy.Arguments = unwrappedBytes
	nativeReq.Params = &paramsCopy

	return handler(ctx, &nativeReq)
}

func cloneProxyResult(res *mcp.CallToolResult) (*mcp.CallToolResult, error) {
	if res == nil {
		return nil, nil
	}
	data, err := json.Marshal(res)
	if err != nil {
		return nil, err
	}
	var cloned mcp.CallToolResult
	if err := json.Unmarshal(data, &cloned); err != nil {
		return nil, err
	}
	return &cloned, nil
}

func (h *OrchestratorHandler) proxyCheckResponseCache(urn string, arguments map[string]any) (*mcp.CallToolResult, string, bool) {
	if !h.isSafeToCache(urn) {
		return nil, "", false
	}
	respCacheKey := h.getCacheKey(urn, arguments)
	if cached, ok := h.Responses.Get(respCacheKey); ok {
		return cached, respCacheKey, true
	}
	return nil, respCacheKey, false
}

func (h *OrchestratorHandler) proxyEvaluateSqueezeBypass(urn string, bypassMinification bool) bool {
	if bypassMinification {
		return true
	}
	for _, target := range h.Config.GetSqueezeBypass() {
		if isTargetMatched(urn, target) {
			telemetry.OptMetrics.SqueezeBypassCount.Add(1)
			slog.Debug("gateway: squeeze bypass activated", keyURN, urn, "bypass_list", h.Config.GetSqueezeBypass())
			return true
		}
	}
	return false
}

func (h *OrchestratorHandler) proxyIsRingBufferTarget(urn string) bool {
	for _, target := range h.Config.GetRingBufferTargets() {
		if isTargetMatched(urn, target) {
			return true
		}
	}
	return false
}

func (h *OrchestratorHandler) proxyRecordDispatchFailure(
	server, name, urn, corrID string,
	req *mcp.CallToolRequest,
	toolLatency int64,
	err error,
	sourceServer string,
) {
	telemetry.ErrorTaxonomy.Classify(err)
	telemetry.RecentErrors.Record(server, corrID, err.Error())
	telemetry.GlobalToolTracker.Record(urn, toolLatency, true)
	telemetry.GlobalRouteTracker.RecordRoute(sourceServer, server, true)
	sentSize := int64(len(req.Params.Arguments))
	h.Telemetry.AddBytes(server, sentSize, 0, 0)
	h.Telemetry.RecordFault(server)
	slog.Error("tool complete", "component", "backplane", "server", server, "tool", name, keyURN, urn,
		"latency_ms", toolLatency, keyStatus, "error", keyError, err, "corr_id", corrID)
	submitBackground(h.dispatchFailurePersist(urn, toolLatency, err))
}

// dispatchFailurePersist is the background task proxyRecordDispatchFailure submits: the call count, and the
// error class from the error itself, typed errors first, then the word-bounded message match (0057 D38).
func (h *OrchestratorHandler) dispatchFailurePersist(urn string, toolLatency int64, err error) func() {
	return func() {
		h.Store.IncrementToolCalls(urn, toolLatency)
		h.Store.RecordToolError(urn, intelligence.ClassifyError(err))
	}
}

func (h *OrchestratorHandler) proxyCheckTokenBudget() *mcp.CallToolResult {
	if h.Config.TokenSpendThresh <= 0 || telemetry.GetTotalTokens() < int64(h.Config.TokenSpendThresh) {
		return nil
	}
	slog.Warn("gateway: circuit breaker triggered - global token budget exceeded", "threshold", h.Config.TokenSpendThresh)
	return &mcp.CallToolResult{
		IsError: true,
		Content: append([]mcp.Content{}, &mcp.TextContent{Text: fmt.Sprintf(
			"🛡️ ORCHESTRATOR MUZZLE EXCEPTION: Global session LLM token boundary heavily exceeded (%d / %d). Terminating runaway pipeline natively to prevent runaway budget burns.",
			telemetry.GetTotalTokens(), h.Config.TokenSpendThresh,
		)}),
	}
}

func (h *OrchestratorHandler) proxyBeginDispatchTrace(ctx context.Context, server, name, corrID string) (context.Context, string) {
	parentID := telemetry.GetActiveCascadeParent()
	sourceServer := telemetry.GetActiveCascadeSource()
	if telemetry.GlobalRingBuffer != nil {
		spanJSON := fmt.Sprintf(`{"type":"SPAN_START","trace_id":%q,"parent_id":%q,"server":%q,"tool":%q,"start_time":%d}`,
			corrID, parentID, server, name, time.Now().UnixMilli())
		telemetry.GlobalRingBuffer.WriteRecord([]byte(spanJSON))
	}
	telemetry.RecordActiveDispatch(server, corrID)
	return telemetry.WithCorrelationID(ctx, corrID), sourceServer
}

func proxyEndDispatchTrace(corrID string, toolLatency int64) {
	if telemetry.GlobalRingBuffer != nil {
		endJSON := fmt.Sprintf(`{"type":"SPAN_END","trace_id":%q,"latency_ms":%d}`, corrID, toolLatency)
		telemetry.GlobalRingBuffer.WriteRecord([]byte(endJSON))
	}
}

func (h *OrchestratorHandler) proxyFinalizeSuccess(
	respCacheKey string,
	cacheable bool,
	rawRes *mcp.CallToolResult,
	hotStart time.Time,
) {
	telemetry.MetaLatencies.CallProxyHot.Record(time.Since(hotStart).Milliseconds())
	if cacheable && respCacheKey != "" && rawRes != nil {
		h.Responses.Set(respCacheKey, rawRes, proxyResponseCacheTTL)
	}
}
