package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/util"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (ps *ProxyService) stripOrchestratorSignals(content []mcp.Content, urn string) []mcp.Content {
	if content == nil {
		return []mcp.Content{}
	}
	kept := make([]mcp.Content, 0, len(content))
	for _, c := range content {
		tc, ok := c.(*mcp.TextContent)
		if !ok {
			kept = append(kept, c)
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(tc.Text), &payload); err != nil {
			kept = append(kept, c)
			continue
		}
		if spendRaw, hasSpend := payload["token_spend"]; hasSpend {
			var spend int
			switch v := spendRaw.(type) {
			case float64:
				spend = int(v)
			case int:
				spend = v
			}
			if spend > 0 {
				telemetry.AddTokens(spend)
			}
		}
		if sigR, hasSig := payload["__orchestrator_signal"]; hasSig {
			if sig, ok := sigR.(map[string]any); ok {
				success := boolFrom(sig["success"])
				go func(u string, s bool) {
					if err := ps.Handler.Store.UpdateToolMetrics(u, s); err != nil {
						slog.Warn("gateway: failed to update tool metrics", keyURN, u, keyError, err)
					}
				}(urn, success)
			}
			delete(payload, "__orchestrator_signal")
			if len(payload) == 0 {
				continue
			}
			if stripped, err := json.Marshal(payload); err == nil {
				tc.Text = string(stripped)
			}
		}
		kept = append(kept, c)
	}
	return kept
}

func jsonTextMatchesStructured(text string, structured any) bool {
	var parsed any
	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		return false
	}
	encoded, err := json.Marshal(structured)
	if err != nil {
		return false
	}
	var normalized any
	if err := json.Unmarshal(encoded, &normalized); err != nil {
		return false
	}
	left, err := json.Marshal(parsed)
	if err != nil {
		return false
	}
	right, err := json.Marshal(normalized)
	if err != nil {
		return false
	}
	return bytes.Equal(left, right)
}

// placeRendering replaces one semantically matching JSON text block when the
// rendering is no larger. Otherwise it inserts the rendering once and keeps
// distinct blocks. A larger replacement is refused so the response is not amplified.
func placeRendering(content []mcp.Content, structured any, rendering string) []mcp.Content {
	if content == nil {
		content = []mcp.Content{}
	}
	for i, block := range content {
		tc, ok := block.(*mcp.TextContent)
		if !ok || !jsonTextMatchesStructured(tc.Text, structured) {
			continue
		}
		if len(rendering) > len(tc.Text) {
			return content
		}
		next := append([]mcp.Content{}, content...)
		next[i] = &mcp.TextContent{Text: rendering}
		return next
	}
	return append([]mcp.Content{&mcp.TextContent{Text: rendering}}, content...)
}

func (ps *ProxyService) applyMinificationStage(
	ctx context.Context,
	res *mcp.CallToolResult,
	server, tool string,
	bypassMinification bool,
	sentSize int64,
	truncateLimit int,
	structBytes []byte,
) (*mcp.CallToolResult, int64) {
	if ps.Handler != nil && ps.Handler.Config != nil && ps.Handler.Config.MaxResponseTokens == 0 {
		bypassMinification = true
	}
	if bypassMinification {
		if res.Meta == nil {
			res.Meta = make(map[string]any)
		}
		res.Meta["bypass_minification"] = true
		rawSize := measureResponseSize(res, structBytes)
		ps.Handler.Telemetry.AddBytes(server, sentSize, rawSize, rawSize)
		return res, rawSize
	}
	rawSize := measureResponseSize(res, structBytes)
	res = ps.MinifyResponse(ctx, res, server, tool, sentSize, truncateLimit, structBytes)
	var postSize int64
	if res.StructuredContent == nil && rawSize > 0 {
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				postSize += int64(len(tc.Text))
			}
		}
		if postSize == rawSize {
			ps.Handler.Telemetry.AddBytes(server, sentSize, rawSize, rawSize)
		}
		return res, postSize
	}
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			postSize += int64(len(tc.Text))
		}
	}
	return res, postSize
}

func (ps *ProxyService) toolOwnsPresentation(record *db.ToolRecord) bool {
	if record == nil {
		return false
	}
	schema := record.InputSchema
	if schema == nil && ps.Handler != nil && ps.Handler.Store != nil {
		schema = ps.Handler.Store.ResolveToolSchema(record)
	}
	if schema == nil {
		return false
	}
	properties, ok := schema[keyProperties].(map[string]any)
	if !ok {
		return false
	}
	format, ok := properties["format"].(map[string]any)
	if !ok || format[keyType] != schemaTypeString {
		return false
	}
	switch values := format["enum"].(type) {
	case []any:
		return len(values) > 0
	case []string:
		return len(values) > 0
	default:
		return false
	}
}

func applyResponseByteCap(res *mcp.CallToolResult, bypassMinification bool) {
	byteCap := config.Proxy.MaxResponseBytes
	if bypassMinification {
		byteCap = config.Proxy.MaxResponseBytes * 8
		if byteCap <= 0 {
			byteCap = 1 << 20
		}
	}
	if byteCap <= 0 {
		return
	}
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok && len(tc.Text) > byteCap {
			tc.Text = util.CenterTruncate(tc.Text, byteCap)
		}
	}
}

func enrichResponseDiagnostics(res *mcp.CallToolResult, rawSize, postSize int64, bypassMinification, presentationOwned bool) {
	if res.Meta == nil {
		res.Meta = make(map[string]any)
	}
	squeezeRatio := float64(1)
	if rawSize > 0 {
		squeezeRatio = float64(postSize) / float64(rawSize)
	}
	presentation := "gateway"
	if presentationOwned {
		presentation = "sub-server"
	}
	res.Meta["_diagnostics"] = map[string]any{
		"raw_bytes":     rawSize,
		"post_bytes":    postSize,
		"squeeze_ratio": squeezeRatio,
		"minified":      !bypassMinification && !presentationOwned,
		"presentation":  presentation,
	}
}
