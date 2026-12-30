package intelligence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"sync/atomic"
	"time"

	"github.com/dgraph-io/badger/v4"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/llm"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// LLMResponse is undocumented but satisfies standard structural requirements.
type LLMResponse struct {
	SyntheticIntents []string `json:"synthetic_intents"`
	LexicalTokens    []string `json:"lexical_tokens"`
	NegativeTriggers []string `json:"negative_triggers"`
}

// RunSweep executes the synchronous LLM hydration and vector embedding process.
// Bounded natively by maxPerSweep. Returns true if there are more tools left pending.
// It is intended to be invoked iteratively by the daemon continuation loop.
func RunSweep(ctx context.Context, store *db.Store, cfg *config.Config, providers map[string]llm.Provider) bool {
	return sweepOnce(ctx, store, cfg, providers, newEmbedBackoff())
}

// sweepOnce is RunSweep with the tools the daemon is holding back.
func sweepOnce(ctx context.Context, store *db.Store, cfg *config.Config, providers map[string]llm.Provider,
	backoff *embedBackoff) bool {
	if store == nil || cfg == nil {
		return false
	}
	backoff.prune(store)

	llmAvailable := llm.FastTierConfigured(cfg.Intelligence.Provider, cfg.Intelligence.APIKey, cfg.Intelligence.AuthKind)
	if !llmAvailable {
		return runVectorBackfillSweep(ctx, store, cfg, backoff)
	}

	if err := probeLLMAvailability(ctx, cfg); err != nil {
		slog.Warn("llm provider is NOT REACHABLE. hydration sweep aborted.",
			"component", hydratorComponent,
			"provider", cfg.Intelligence.Provider,
			"error", err)
		return false
	}

	if !shouldRunHydrationSweep(store) {
		return false
	}

	scan := scanHydrationTargets(store, cfg)
	runHNSWBackfillIfNeeded(ctx, store, cfg, scan.hnswBackfill, backoff)

	if len(scan.targets) == 0 {
		store.PendingHydrations.Store(0)
		return false
	}

	targets, hasMore := capHydrationBatch(store, scan.targets)
	slog.Info("hydration sweep starting", "component", hydratorComponent,
		"tools", len(targets), "estimated_seconds", len(targets)*2)

	sweepStart := time.Now()
	succeeded, failed := executeHydrationSweep(ctx, store, cfg, providers, targets)

	normalizeProxyScores(store)
	recoverHNSWCall(func() { hydrateVectorGraph(ctx, store, cfg, targets, backoff) }, "post-sweep HNSW hydration")

	slog.Info("sweep complete",
		"component", hydratorComponent,
		"total", len(targets),
		"succeeded", succeeded,
		"failed", failed,
		"duration", time.Since(sweepStart).String())

	return hasMore
}

// runVectorBackfillSweep embeds tools into HNSW when the generative LLM is unavailable
// but the embedding engine is configured and online.
func runVectorBackfillSweep(ctx context.Context, store *db.Store, cfg *config.Config, backoff *embedBackoff) bool {
	e := vector.GetEngine()
	if e == nil || !e.VectorEnabled() {
		return false
	}

	targets := collectVectorBackfillTargets(store, cfg, e, backoff)
	if len(targets) == 0 {
		return false
	}

	const maxPerSweep = 10
	total := len(targets) // held tools are not among them
	hasMore := total > maxPerSweep
	if hasMore {
		targets = targets[:maxPerSweep]
	}

	slog.Info("hydrator: vector-only backfill sweep", "component", hydratorComponent, "tools", len(targets), "deferred", total-len(targets))
	// Each tool in the sweep either leaves the targets (added, or held after a failure) or was cut off by the sweep's
	// budget behind another, so the continuation ends.
	cut := hydrateVectorGraph(ctx, store, cfg, targets, backoff)
	return hasMore || cut > 0
}

func collectVectorBackfillTargets(store *db.Store, cfg *config.Config, e *vector.Engine,
	backoff *embedBackoff) []*db.ToolRecord {
	providerModel := embeddingProviderModel(cfg)
	var targets []*db.ToolRecord

	viewOrWarn(store.DB, func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		prefix := []byte("tool:")
		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			item := it.Item()
			itemValueOrWarn(item, func(val []byte) error {
				var r db.ToolRecord
				if err := json.Unmarshal(val, &r); err != nil {
					return err
				}
				if intelItem, err := txn.Get([]byte("intel:" + r.URN)); err == nil {
					itemValueOrWarn(intelItem, func(v []byte) error {
						var intel db.ToolIntelligence
						if err := json.Unmarshal(v, &intel); err != nil {
							return err
						}
						r.OverlayIntelligence(&intel)
						return nil
					})
				}
				text := db.BuildEmbeddingText(&r)
				hash := db.ComputeEmbeddingHash(providerModel, text)
				if backoff.holds(r.URN, hash) {
					return nil
				}
				if !e.HasDocument(r.URN) || r.EmbeddingHash != hash {
					rec := r
					targets = append(targets, &rec)
				}
				return nil
			})
		}
		return nil
	})
	return targets
}

func embeddingProviderModel(cfg *config.Config) string {
	if cfg == nil {
		return "bm25"
	}
	return cfg.Intelligence.EmbeddingProvider + ":" + cfg.Intelligence.EmbeddingModel
}

func updateToolStatus(store *db.Store, tool *db.ToolRecord, status string) {
	intel, err := store.GetIntelligence(tool.URN)
	if err != nil || intel == nil {
		intel = &db.ToolIntelligence{}
	}
	intel.AnalysisStatus = status
	intel.SchemaHash = tool.SchemaHash
	if err := store.SaveIntelligence(tool.URN, intel); err != nil {
		slog.Warn("failed to save updated tool state to badger", "component", hydratorComponent, "error", err)
	} else {
		slog.Info("status transition committed", "component", hydratorComponent, "tool", tool.URN, "new_status", status)
	}
}

// hydrateVectorGraph populates the HNSW vector index using canonical BuildEmbeddingText. A tool whose embed fails is
// held in backoff, and a held tool is passed over. It returns how many failed tools it did not hold, the sweep's
// budget having run out on them behind another's embed.
func hydrateVectorGraph(ctx context.Context, store *db.Store, cfg *config.Config, tools []*db.ToolRecord,
	backoff *embedBackoff) (cut int) {
	e := vector.GetEngine()
	if e == nil || !e.VectorEnabled() || store == nil {
		return 0
	}
	// The only production writer of graph nodes; while it runs, 0056 D41's orphan pass waits or stops (deviation 14).
	defer store.BeginToolSync()()

	providerModel := embeddingProviderModel(cfg)
	vecCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	var added, embeds, failed int
	for _, tool := range tools {
		if tool == nil {
			continue
		}

		rec, err := store.GetTool(tool.URN)
		if err != nil {
			slog.Warn("vector hydration skipped: tool missing from badger", "component", hydratorComponent, "urn", tool.URN)
			continue
		}
		if intel, intelErr := store.GetIntelligence(tool.URN); intelErr == nil && intel != nil {
			rec.OverlayIntelligence(intel)
		}

		embeddingText := db.BuildEmbeddingText(rec)
		contentHash := db.ComputeEmbeddingHash(providerModel, embeddingText)
		if backoff.holds(rec.URN, contentHash) {
			continue
		}

		// INT-2 warm-start: when the cached embedding is still valid for the current
		// content (persisted hash matches) and a vector is cached under vec:, inject
		// it directly instead of re-embedding through the (paid) embedder API. This
		// covers the cold-rebuild case — Badger survived but the HNSW blob was wiped
		// (sentinel mismatch / first boot) — so a full ecosystem re-embed is avoided.
		cachedVec := rec.Vector
		if len(cachedVec) == 0 {
			cachedVec = store.GetToolVector(rec.URN)
		}
		warmStart := rec.EmbeddingHash == contentHash && len(cachedVec) > 0

		func() {
			done := false
			defer func() {
				if r := recover(); r != nil {
					slog.Warn("HNSW graph.Add panicked for tool", "component", hydratorComponent, "urn", rec.URN, "panic", r)
				}
				if done {
					return
				}
				if cutByBudget(vecCtx, embeds) {
					cut++
					return
				}
				failed++
				backoff.hold(rec.URN, contentHash)
			}()
			if warmStart {
				if err := e.AddVector(vecCtx, rec.URN, cachedVec); err != nil {
					slog.Warn("warm-start vector injection failed; falling back to embed", "component", hydratorComponent, "urn", rec.URN, "error", err)
				} else {
					telemetry.SearchMetrics.CacheHits.Add(1)
					added++
					done = true
					return
				}
			}
			embeds++
			if err := e.UpsertDocument(vecCtx, rec.URN, embeddingText, contentHash); err != nil {
				slog.Warn("post-sweep HNSW hydration failed", "component", hydratorComponent, "urn", rec.URN, "error", err)
			} else {
				rec.EmbeddingHash = contentHash
				if vec, ok := e.GetVector(rec.URN); ok {
					rec.Vector = vec
				}
				if saveErr := store.SaveTool(rec); saveErr != nil {
					slog.Warn("failed to persist embedding hash", "component", hydratorComponent, "urn", rec.URN, "error", saveErr)
				}
				added++
				done = true
			}
		}()
	}
	warnHeld(failed)
	if added > 0 {
		slog.Info("post-sweep HNSW vectors committed", "component", hydratorComponent, "tools", added)
		if err := e.Save(); err != nil {
			slog.Warn("post-sweep HNSW save failed", "component", hydratorComponent, "error", err)
		}
	}
	db.RecordSearchGraphCompleteness(store)
	return cut
}

// cutByBudget reports whether a failed embed is not the tool's own failure. The first embed of a sweep had the whole
// budget; a later one that the budget cut off gets another sweep.
func cutByBudget(ctx context.Context, embeds int) bool {
	return ctx.Err() != nil && embeds > 1
}

func warnHeld(failed int) {
	if failed > 0 {
		slog.Warn("hydrator: embeds failed; those tools wait for the next sync", "component", hydratorComponent,
			"failed", failed)
	}
}

// normalizeProxyScores applies z-score normalization across all non-native tool
// ProxyReliability values after a hydration sweep. This ensures relative
// differentiation is preserved even when raw scores cluster together.
//
// Native tools (IsNative) are excluded from normalization to preserve their
// static 2.0 trust score (set by hydrateNativeTool). Requires ≥3 non-native
// tools with non-zero stdev.
//
// Formula: normalized = 0.8 + ((raw - mean) / stdev) × 0.25
// Clamped to [0.5, 1.3].
func normalizeProxyScores(store *db.Store) {
	type entry struct {
		urn         string
		reliability float64
	}
	var entries []entry

	viewOrWarn(store.DB, func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		prefix := []byte("tool:")
		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			item := it.Item()
			itemValueOrWarn(item, func(val []byte) error {
				var t db.ToolRecord
				if err := json.Unmarshal(val, &t); err != nil {
					return err
				}
				if t.IsNative {
					return nil
				}
				if intelItem, extractErr := txn.Get([]byte("intel:" + t.URN)); extractErr == nil {
					itemValueOrWarn(intelItem, func(iv []byte) error {
						var intel db.ToolIntelligence
						if err := json.Unmarshal(iv, &intel); err != nil {
							return err
						}
						if intel.Metrics.ProxyReliability > 0 {
							entries = append(entries, entry{urn: t.URN, reliability: intel.Metrics.ProxyReliability})
						}
						return nil
					})
				}
				return nil
			})
		}
		return nil
	})

	if len(entries) < 3 {
		slog.Debug("normalization skipped: insufficient non-native tools", "component", hydratorComponent, "count", len(entries))
		return
	}

	// Compute mean
	var sum float64
	for _, e := range entries {
		sum += e.reliability
	}
	mean := sum / float64(len(entries))

	// Compute standard deviation
	var variance float64
	for _, e := range entries {
		d := e.reliability - mean
		variance += d * d
	}
	stdev := math.Sqrt(variance / float64(len(entries)))

	if stdev < 0.001 {
		slog.Warn("normalization skipped: near-zero standard deviation",
			"component", hydratorComponent,
			"mean", mean, "stdev", stdev, "count", len(entries))
		return
	}

	slog.Info("normalizing proxyreliability scores",
		"component", hydratorComponent,
		"tools", len(entries), "mean", fmt.Sprintf("%.4f", mean), "stdev", fmt.Sprintf("%.4f", stdev))

	var normalized int
	for _, e := range entries {
		z := (e.reliability - mean) / stdev
		newScore := 0.8 + (z * 0.25)

		// Clamp to [0.5, 1.3]
		if newScore < 0.5 {
			newScore = 0.5
		}
		if newScore > 1.3 {
			newScore = 1.3
		}

		intel, err := store.GetIntelligence(e.urn)
		if err != nil || intel == nil {
			continue
		}
		oldScore := intel.Metrics.ProxyReliability
		intel.Metrics.ProxyReliability = newScore
		if err := store.SaveIntelligence(e.urn, intel); err != nil {
			slog.Warn("failed to save normalized score", "component", hydratorComponent, "urn", e.urn, "error", err)
		} else {
			slog.Debug("score normalized", "component", hydratorComponent, "urn", e.urn,
				"old", fmt.Sprintf("%.4f", oldScore), "new", fmt.Sprintf("%.4f", newScore))
			normalized++
		}
	}

	slog.Info("normalization complete", "component", hydratorComponent, "normalized", normalized)
}

// probeLLMAvailability performs a lightweight connectivity check against the
// configured LLM provider. Returns nil if reachable, error otherwise.
func probeLLMAvailability(ctx context.Context, cfg *config.Config) error {
	probeCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	p, err := llm.NewTierProvider(probeCtx, llm.Credential{
		Kind:           cfg.Intelligence.AuthKind,
		APIKey:         cfg.Intelligence.APIKey,
		VendorAuthPath: cfg.Intelligence.VendorAuthPath,
	}, llm.TierOptions{
		ProviderID:   cfg.Intelligence.Provider,
		Model:        cfg.Intelligence.Model,
		BaseURL:      cfg.Intelligence.APIURL,
		Organization: cfg.Intelligence.Organization,
		Workspace:    cfg.Intelligence.Workspace,
		ConfigDir:    cfg.Paths.Dir,
	})
	if err != nil {
		return fmt.Errorf("provider initialization failed: %w", err)
	}

	// Lightweight probe: request a single-token response
	_, err = llm.GenerateText(probeCtx, p, "Respond with exactly: OK")
	if err != nil {
		return fmt.Errorf("LLM probe failed: %w", err)
	}
	return nil
}

// initProviders pre-initializes LLM providers for the model cascade.
// Providers are created once per sweep and reused across all tools.
// When pool is non-nil, uses the pool's rate-limited provider for isolation.
func initProviders(ctx context.Context, cfg *config.Config, pool *llm.Pool) map[string]llm.Provider {
	if pool != nil {
		return map[string]llm.Provider{
			cfg.Intelligence.Model: pool.NewRateLimitedProvider(),
		}
	}

	models := append([]string{cfg.Intelligence.Model}, cfg.Intelligence.FallbackModels...)
	providers := make(map[string]llm.Provider, len(models))

	retryCount := max(cfg.Intelligence.RetryCount, 1)
	retryDelay := time.Duration(cfg.Intelligence.RetryDelay) * time.Second
	if retryDelay <= 0 {
		retryDelay = 5 * time.Second
	}

	for _, model := range models {
		p, err := llm.NewTierProvider(ctx, llm.Credential{
			Kind:           cfg.Intelligence.AuthKind,
			APIKey:         cfg.Intelligence.APIKey,
			VendorAuthPath: cfg.Intelligence.VendorAuthPath,
		}, llm.TierOptions{
			ProviderID:   cfg.Intelligence.Provider,
			Model:        model,
			BaseURL:      cfg.Intelligence.APIURL,
			Organization: cfg.Intelligence.Organization,
			Workspace:    cfg.Intelligence.Workspace,
			ConfigDir:    cfg.Paths.Dir,
		})
		if err != nil {
			slog.Warn("model init failed", "component", hydratorComponent, "model", model, "error", err)
			continue
		}
		// Retry is the SDK's wrapper: MaxAttempts counts the first try, so
		// the configured retry count becomes retryCount+1 attempts.
		providers[model] = llmprovider.WithRetry(p, llmprovider.RetryPolicy{
			MaxAttempts: retryCount + 1,
			BaseDelay:   retryDelay,
		})
	}
	return providers
}

// LLMToolPayload is a trimmed struct sent to the LLM to reduce API token waste.
// Excludes internal fields like usage_count, last_synced_at, schema_hash.
type LLMToolPayload struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Server      string `json:"server"`
}

func applySemanticAugmentation(ctx context.Context, tool *db.ToolRecord, cfg *config.Config, providers map[string]llm.Provider) (*LLMResponse, error) {
	prompt := `You are the Semantic Intelligence Engine for the MagicTools Orchestrator.
Task: Analyze the attached raw JSON tool schema and "hydrate" it into a searchable, weighted intent matrix.
Return ONLY valid JSON matching this schema:
{
  "synthetic_intents": ["phrase a user would say", ... 12 max],
  "lexical_tokens": ["technical_keyword", ... 8 max],
  "negative_triggers": ["phrase that sounds identical but is unrelated", ... 5 max]
}

Rules:
- synthetic_intents: natural language phrases a user would type to trigger this tool. Be specific and diverse.
- synthetic_intents MUST include the server name (from the "server" field) in at least 3 of the 12 phrases.
- lexical_tokens: precise technical keywords unique to this tool's domain. Avoid generic terms.
- lexical_tokens MUST NOT use generic terms shared by 5+ tools (e.g. "search", "analyze", "debug", "logs"). Use server-specific or domain-specific terms instead.
- negative_triggers: phrases that SOUND related but should NOT trigger this tool. Focus on cross-category confusion.
- negative_triggers MUST include the names of competing servers that have similar tools. For example, if this is a "git" server tool, include "github" and "gitlab" as negative triggers.
- For tools named "get_internal_logs": every synthetic intent MUST reference the specific server's problem domain, not just generic "get logs" phrases.

Do not use markdown blocks, just return the raw JSON object string.`

	// 🛡️ TRIMMED PAYLOAD: Only send semantically relevant fields to the LLM
	payload := LLMToolPayload{
		Name:        tool.Name,
		Description: tool.Description,
		Category:    tool.Category,
		Server:      tool.Server,
	}
	schemaBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal tool payload: %w", err)
	}
	fullPrompt := prompt + "\n\nSCHEMA:\n" + string(schemaBytes)

	// 🔄 MODEL CASCADE: Try primary model first, then fallbacks. Retry is
	// already wrapped around each provider (initProviders or the pool's
	// construction), so the call here is a plain generate.
	modelsToTry := append([]string{cfg.Intelligence.Model}, cfg.Intelligence.FallbackModels...)

	var lastErr error
	for _, model := range modelsToTry {
		p, ok := providers[model]
		if !ok {
			lastErr = fmt.Errorf("provider for model %s not initialized", model)
			continue
		}

		rawText, err := llm.GenerateText(ctx, p, fullPrompt)
		if err != nil {
			slog.Warn("model generation failed, trying next", "component", hydratorComponent, "model", model, "error", err)
			lastErr = err
			continue
		}

		// Robust strip if the gateway returned markdown bounding box
		rawText = strings.TrimSpace(rawText)
		lower := strings.ToLower(rawText)
		if strings.HasPrefix(lower, "```json") {
			rawText = rawText[7:]
		} else if strings.HasPrefix(lower, "```") {
			rawText = rawText[3:]
		}
		rawText = strings.TrimSuffix(strings.TrimSpace(rawText), "```")
		rawText = strings.TrimSpace(rawText)

		var result LLMResponse
		if err := json.Unmarshal([]byte(rawText), &result); err != nil {
			slog.Warn("json parse failed, trying next model", "component", hydratorComponent, "model", model, "error", err, "raw", rawText)
			lastErr = err
			continue
		}

		slog.Debug("augmentation succeeded", "component", hydratorComponent, "model", model)
		return &result, nil
	}

	return nil, fmt.Errorf("all models failed for %s, last error: %w", cfg.Intelligence.Provider, lastErr)
}

// ToolStatsSource returns per-URN call and fault counts. The daemon is given
// telemetry.GlobalToolTracker.GetAll; tests pass their own.
type ToolStatsSource func() map[string]telemetry.ToolMetrics

// calibrationServers are the servers whose tools CalibrateReliability adjusts.
var calibrationServers = []string{serverBrainstorm, serverGoModernizer}

const (
	calibrationMinCalls      = 3
	calibrationKeepWeight    = 0.6
	calibrationEmpiricWeight = 0.4
	calibrationFloor         = 0.5
	calibrationCeiling       = 1.3
)

// CalibrateReliability moves ProxyReliability toward the success rate
// magictools observed for each tool of the calibration servers since boot.
// A failure is a dispatch error: a result with isError counts as a success.
// For each URN with at least calibrationMinCalls calls and an intel: record,
// score = (current * 0.6) + (rate * 0.4), clamped to [0.5, 1.3], saved only
// when it changed. It returns the number of tools whose score was saved.
func CalibrateReliability(store *db.Store, source ToolStatsSource) int {
	if store == nil || source == nil {
		return 0
	}
	stats := source()
	var calibrated int
	for urn, m := range stats {
		if !isCalibrationURN(urn) || m.Calls < calibrationMinCalls {
			continue
		}
		if calibrateOne(store, urn, m) {
			calibrated++
		}
	}
	if calibrated > 0 {
		slog.Info("reliability_calibration: ProxyReliability adjusted from observed dispatches",
			"tools_calibrated", calibrated, "total_tracked", len(stats))
	}
	return calibrated
}

func isCalibrationURN(urn string) bool {
	for _, serverID := range calibrationServers {
		if strings.HasPrefix(urn, serverID+":") {
			return true
		}
	}
	return false
}

// calibrationReadHook, when a test sets it, runs inside calibrateOne's
// transaction after the intel: record is read and before it is written
// (0056 D50). It is nil in production.
var calibrationReadHook atomic.Pointer[func(urn string)]

// calibrateOne blends one tool's score in a single read-write transaction,
// so a record another writer commits between the read and the write (a sync's
// pending mark, a metrics flush) is re-read rather than overwritten (0056 D50).
func calibrateOne(store *db.Store, urn string, m telemetry.ToolMetrics) bool {
	faults := min(max(m.Faults, 0), m.Calls)
	rate := float64(m.Calls-faults) / float64(m.Calls)
	wrote, err := store.UpdateIntelligence(urn, func(intel *db.ToolIntelligence) bool {
		if h := calibrationReadHook.Load(); h != nil {
			(*h)(urn)
		}
		blended := (intel.Metrics.ProxyReliability * calibrationKeepWeight) + (rate * calibrationEmpiricWeight)
		blended = math.Max(calibrationFloor, math.Min(calibrationCeiling, blended))
		if blended == intel.Metrics.ProxyReliability {
			return false
		}
		intel.Metrics.ProxyReliability = blended
		return true
	})
	if err != nil && !errors.Is(err, badger.ErrKeyNotFound) {
		slog.Warn("reliability_calibration: failed to update intelligence", "urn", urn, "error", err)
	}
	return wrote
}
