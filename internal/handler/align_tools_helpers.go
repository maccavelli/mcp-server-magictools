package handler

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/learning"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/util"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

type alignToolsInput struct {
	Query              string
	ServerName         string
	Category           string
	FullSchema         *bool
	Arguments          map[string]any
	BypassMinification bool
}

// promptEmbedLimit is how many user-prompt embeds one server runs at once.
const promptEmbedLimit = 4

// promptEmbeds tracks the user-prompt embeds running beside align calls; its zero value is ready for use.
type promptEmbeds struct {
	inFlight atomic.Int64
	wg       sync.WaitGroup

	mu       sync.Mutex // orders a start against the stop
	running  context.Context
	shutDown context.CancelFunc
}

// runningHeld is the context the embeds live in, done once the server stops. The caller holds mu.
func (p *promptEmbeds) runningHeld() context.Context {
	if p.running == nil {
		p.running, p.shutDown = context.WithCancel(context.Background())
	}
	return p.running
}

// StopPromptEmbeds cancels the prompt embeds in flight, waits for them to leave, and lets no more start: the server
// is stopping (0057 Phase 3, pass 8).
func (h *OrchestratorHandler) StopPromptEmbeds() {
	p := &h.promptEmbeds
	p.mu.Lock()
	p.runningHeld()
	p.shutDown()
	p.mu.Unlock()
	p.wg.Wait()
}

// The user prompt (0057 D7): the align_tools argument, or the request's _meta under userPromptMetaKey.
const (
	userPromptMetaKey  = "magictools/user_prompt"
	userPromptMaxBytes = 1024
)

// userPrompt is the call's prompt, "" when it carries none: the argument wins over _meta, a blank value and a _meta
// value that is not a string count as absent, and it is cut at a rune boundary to at most userPromptMaxBytes.
func userPrompt(argument string, meta map[string]any) string {
	prompt := argument
	if strings.TrimSpace(prompt) == "" {
		prompt = stringFrom(meta[userPromptMetaKey])
	}
	if strings.TrimSpace(prompt) == "" {
		return ""
	}
	if len(prompt) <= userPromptMaxBytes {
		return prompt
	}
	cut := userPromptMaxBytes
	for cut > 0 && !utf8.RuneStart(prompt[cut]) {
		cut--
	}
	return prompt[:cut]
}

// alignEmbedUserPrompt starts the embed that puts the prompt's vector in the query memo under the prompt's own key
// (0057 D37). Only while learning is active (D2; owner ruling 2026-12-29, "Only when learning is active"):
// otherwise the prompt is dropped. The text goes nowhere else: not logged, traced or stored.
//
// The embed runs beside the align call and never delays it (owner ruling 2026-12-30, "Embed beside the search"). At
// most promptEmbedLimit run at once; a prompt over that, or one whose embed fails, is dropped and counted. An embed
// whose provider asks for a wait above vector.RetryAfterCap fails. ctx cancels the embed only until the caller calls
// answered, which it does when the call is answered: the server then ends the request's context, and the embed goes
// on. StopPromptEmbeds cancels it at any time. It writes only the memo.
func (h *OrchestratorHandler) alignEmbedUserPrompt(ctx context.Context, prompt string) (answered func()) {
	answered = func() {}
	if prompt == "" {
		return answered
	}
	e := vector.GetEngine()
	if e == nil || !learning.Evaluate(h.Config, e.Embedder()).Active {
		return answered
	}
	if _, ok := e.MemoVector(prompt); ok {
		return answered
	}
	h.promptEmbeds.mu.Lock()
	defer h.promptEmbeds.mu.Unlock()
	running := h.promptEmbeds.runningHeld()
	if running.Err() != nil {
		return answered
	}
	if h.promptEmbeds.inFlight.Add(1) > promptEmbedLimit {
		h.promptEmbeds.inFlight.Add(-1)
		telemetry.LearningMetrics.PromptEmbedsSaturated.Add(1)
		return answered
	}
	embedCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	stop := context.AfterFunc(ctx, cancel)
	stopAtShutdown := context.AfterFunc(running, cancel)
	h.promptEmbeds.wg.Go(func() {
		defer h.promptEmbeds.inFlight.Add(-1)
		defer cancel()
		defer stopAtShutdown()
		if _, err := e.PromptVector(embedCtx, prompt); err != nil && embedCtx.Err() == nil {
			telemetry.LearningMetrics.PromptEmbedFailures.Add(1)
			// The error is not logged: a provider's error can quote its input.
			slog.Debug("align_tools: user prompt embed failed")
		}
	})
	return func() { stop() }
}

func (h *OrchestratorHandler) alignTryInlineExecution(
	ctx context.Context,
	req *mcp.CallToolRequest,
	args alignToolsInput,
	results []*db.ToolRecord,
) (*mcp.CallToolResult, string) {
	if len(args.Arguments) == 0 || len(results) == 0 {
		return nil, ""
	}
	topResult := results[0]
	// One gap for every tool (0056 D51, 0057 D28): no tool name loosens it.
	gap := h.Config.ConfidenceGap
	if gap == 0 {
		gap = config.Intelligence.ConfidenceGap
	}
	clearSeparation := len(results) == 1 ||
		(len(results) > 1 && topResult.ConfidenceScore-results[1].ConfidenceScore > gap)
	serverTrusted := slices.Contains(h.Config.GetTrustServers(), topResult.Server)
	inlineMinConfidence := h.Config.ScoreThreshold
	if inlineMinConfidence <= 0 {
		inlineMinConfidence = 0.5
	}
	confident := topResult.ConfidenceScore >= inlineMinConfidence
	if !clearSeparation || !confident || !serverTrusted || topResult.IsNative {
		return nil, alignInlineSkipReason(clearSeparation, confident, serverTrusted)
	}
	ps := NewProxyService(h)
	server, name, resolvedURN, toolRecord, resolveErr := ps.ResolveURN(ctx, topResult.URN)
	if resolveErr != nil {
		telemetry.ProxyOptimization.InlineSkipped.Add(1)
		slog.Info("align_tools: inline execution skipped, falling back to discovery", "reason", "resolve_error", "results", len(results))
		return nil, "resolve_error"
	}
	if h.Config.ValidateProxyCalls && toolRecord != nil {
		if valErr := ps.ValidateArguments(ctx, resolvedURN, toolRecord, args.Arguments); valErr != nil {
			slog.Warn("align_tools: inline execution validation failed, falling back to discovery", keyURN, resolvedURN, keyError, valErr)
			telemetry.ProxyOptimization.InlineSkipped.Add(1)
			slog.Info("align_tools: inline execution skipped, falling back to discovery", "reason", "validation_failure", "results", len(results))
			return nil, "validation_failure"
		}
	}
	telemetry.ProxyOptimization.InlineExecutions.Add(1)
	telemetry.ProxyOptimization.Tier1AutoExecutions.Add(1)
	result, execErr := h.executeProxyPipeline(ctx, ps, args.Arguments, req, args.BypassMinification, server, name, resolvedURN, toolRecord)
	if execErr == nil {
		return result, ""
	}
	slog.Warn("align_tools: inline execution failed, falling back to discovery", keyURN, resolvedURN, keyError, execErr)
	telemetry.ProxyOptimization.InlineSkipped.Add(1)
	slog.Info("align_tools: inline execution skipped, falling back to discovery", "reason", "execution_error", "results", len(results))
	return nil, "execution_error"
}

func alignInlineSkipReason(clearSeparation, confident, serverTrusted bool) string {
	var reason string
	switch {
	case !clearSeparation:
		reason = "multiple_matches"
	case !confident:
		reason = "low_confidence"
	case !serverTrusted:
		reason = "untrusted_server"
	default:
		reason = "native_tool"
	}
	telemetry.ProxyOptimization.InlineSkipped.Add(1)
	slog.Info("align_tools: inline execution skipped, falling back to discovery", "reason", reason)
	return reason
}

func (h *OrchestratorHandler) alignBuildDiscoveryResponse(
	ctx context.Context,
	req *mcp.CallToolRequest,
	results []*db.ToolRecord,
	showFullSchema bool,
	inlineSkipReason string,
) *mcp.CallToolResult {
	var text strings.Builder
	lruUpdated := false
	corrID := uuid.New().String()
	envelope := struct {
		Metadata map[string]any      `json:"metadata"`
		Tools    []map[string]string `json:"tools"`
	}{
		Metadata: make(map[string]any),
		Tools:    make([]map[string]string, 0),
	}
	envelope.Metadata["proxy_correlation_id"] = corrID
	nativeSchemas := make(map[string]map[string]any)
	h.toolsMu.RLock()
	for _, it := range h.InternalTools {
		nativeSchemas[it.Name] = h.toSchemaMap(it.InputSchema)
	}
	h.toolsMu.RUnlock()
	for i, r := range results {
		if i >= h.Config.AlignMaxResults {
			break
		}
		schema, updated := h.alignPrepareToolSchema(ctx, req, r, nativeSchemas, showFullSchema, results[i])
		if updated {
			lruUpdated = true
		}
		toolEntry := alignToolEntry(r, schema, showFullSchema)
		metricEvent := telemetry.ProxyMetricEvent{
			Timestamp:          time.Now().UTC(),
			ProxyCorrelationID: corrID,
			ToolURN:            r.URN,
			ServerName:         r.Server,
			IntentClass:        r.Category,
			ResolutionType:     "discovery_fallback",
			Tags:               []string{"server:" + r.Server, "intent:" + r.Category, "resolution:discovery_fallback"},
		}
		metricEvent.Metrics.Alignment.FusedScore = r.ConfidenceScore
		metricEvent.Metrics.Alignment.ConfidenceGap = h.Config.ConfidenceGap
		telemetry.DispatchProxyMetric(metricEvent)
		envelope.Tools = append(envelope.Tools, toolEntry)
		alignWriteToolDescription(&text, r, schema, showFullSchema)
	}
	envelope.Metadata["mode"] = "discovery"
	envelope.Metadata["intent_match_count"] = len(results)
	envelope.Metadata["system_prompt_updated"] = lruUpdated
	if inlineSkipReason != "" {
		envelope.Metadata["inline_execution_skipped"] = true
		envelope.Metadata["skip_reason"] = inlineSkipReason
	}
	if lruUpdated && h.Server != nil {
		slog.Log(ctx, util.LevelTrace, "align_tools: triggering tools/list_changed notification")
		dummy := &mcp.Tool{
			Name:        "__magic_lru_sync__",
			Description: "Internal synchronization signal",
			InputSchema: map[string]any{keyType: schemaTypeObject},
		}
		h.Server.AddTool(dummy, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return nil, nil
		})
		h.Server.RemoveTools("__magic_lru_sync__")
	}
	envJSON := marshalIndentOrEmpty(envelope)
	finalText := fmt.Sprintf("```json\n%s\n```\n\n### Descriptions\n\n%s", string(envJSON), text.String())
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: finalText}}}
}

func (h *OrchestratorHandler) alignPrepareToolSchema(
	ctx context.Context,
	req *mcp.CallToolRequest,
	r *db.ToolRecord,
	nativeSchemas map[string]map[string]any,
	showFullSchema bool,
	rec *db.ToolRecord,
) (map[string]any, bool) {
	if r.IsNative {
		return nativeSchemas[r.Name], false
	}
	schema := h.Store.ResolveToolSchema(r)
	if schema == nil {
		slog.Warn("gateway: failed to resolve schema", keyURN, r.URN, "hash", r.SchemaHash)
		return nil, false
	}
	rec.InputSchema = schema
	rec.ZeroValues = db.ComputeZeroValues(schema)
	t := &mcp.Tool{Name: r.URN, Description: r.Description, InputSchema: schema}
	if !strings.Contains(t.Name, ":") {
		t.Name = fmt.Sprintf("%s:%s", r.Server, r.Name)
	}
	t = util.SanitizeToolSchema(t)
	sessionID := safeSessionID(req)
	if sessionID == "" {
		sessionID = "active-session"
	}
	var lruCache *util.S3FIFOCache[string, *mcp.Tool]
	if lruInterface, ok := h.ActiveSessions.Load(sessionID); ok {
		lruCache = lruCacheFromAny(lruInterface)
	} else {
		lruCache = util.NewS3FIFOCache[string, *mcp.Tool](h.Config.SessionLRUSize)
		h.ActiveSessions.Store(sessionID, lruCache)
	}
	// A value under the session id that is not a tool cache is skipped, with lruCacheFromAny's warning, and left in
	// place: the schema is still returned (0052-MADR Amendment 1, row W17).
	if lruCache != nil {
		lruCache.Add(r.URN, t)
	}
	_ = showFullSchema
	_ = ctx
	return schema, true
}

func alignToolEntry(r *db.ToolRecord, schema map[string]any, showFullSchema bool) map[string]string {
	schemaStatus := "Loaded directly into System Prompt"
	if showFullSchema {
		schemaStatus = "Included in Description payload below"
	}
	entry := map[string]string{
		keyURN: r.URN, "server": r.Server, "category": r.Category, "schema_status": schemaStatus,
	}
	if !r.IsNative && r.InputSchema != nil {
		if tmpl := buildCallTemplate(r); tmpl != nil {
			entry["call_template"] = string(marshalJSONOrEmpty(tmpl))
			telemetry.ProxyOptimization.TemplatesServed.Add(1)
		}
	}
	_ = schema
	return entry
}

func alignWriteToolDescription(text *strings.Builder, r *db.ToolRecord, schema map[string]any, showFullSchema bool) {
	if showFullSchema {
		schemaJSON := marshalIndentOrEmpty(schema)
		fmt.Fprintf(text, "**[%s]**\nDescription: %s\nInputSchema:\n```json\n%s\n```\n", r.URN, r.Description, string(schemaJSON))
		if len(r.OutputSchema) > 0 {
			outJSON := marshalIndentOrEmpty(r.OutputSchema)
			fmt.Fprintf(text, "OutputSchema:\n```json\n%s\n```\n", string(outJSON))
		}
		text.WriteString("\n")
		return
	}
	fmt.Fprintf(text, "**[%s]**\nDescription: %s\n", r.URN, r.Description)
	if schema != nil {
		if summary := FormatCompactSchema(schema); summary != "" {
			text.WriteString(summary)
		}
	}
	text.WriteString("\n")
}
