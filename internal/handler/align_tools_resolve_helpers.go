package handler

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/intelligence"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

func alignBuildCacheKey(h *OrchestratorHandler, args *alignToolsInput, showFullSchema bool) string {
	hasArgs := args.Arguments != nil
	return fmt.Sprintf("%s|%s|%s|%v|%v|prf:%f|thr:%f|alpha:%f|strict:%v|fallback:%v|gates:%f/%f|gen:%d",
		vector.NormalizeQuery(args.Query), args.Category, args.ServerName, showFullSchema, hasArgs,
		h.Config.PRFConfidenceSkip,
		h.Config.ScoreThreshold,
		h.Config.ScoreFusionAlpha,
		h.Config.StrictGates,
		h.Config.DisableSearchFallback,
		h.Config.VectorMinCosine,
		h.Config.BM25MinNormalized,
		h.alignGen.Load(),
	)
}

func (h *OrchestratorHandler) alignTryCacheHit(cacheKey string, args *alignToolsInput) ([]*db.ToolRecord, bool) {
	if args.Arguments != nil {
		return nil, false
	}
	cached, ok := h.AlignCache.Get(cacheKey)
	if !ok {
		return nil, false
	}
	telemetry.SearchMetrics.AlignCacheHits.Add(1)
	restoreSearchTop5FromCache(cached)
	return cloneToolRecords(cached.Results), true
}

func (h *OrchestratorHandler) alignTryURNPrefixFastPath(args *alignToolsInput) []*db.ToolRecord {
	searchQuery := args.Query
	if !strings.Contains(searchQuery, ":") && args.ServerName != "" && searchQuery != "" {
		searchQuery = args.ServerName + ":" + searchQuery
	}
	if !strings.Contains(searchQuery, ":") {
		return nil
	}
	tr, hErr := h.Store.GetTool(searchQuery)
	if hErr != nil || tr == nil {
		return nil
	}
	if isAmbiguousURNFastPath(args.ServerName, args.Query, searchQuery) {
		return nil
	}
	tr.ConfidenceScore = 1.0
	storeAlignFastPathTrace(args.Query, keyURN)
	return []*db.ToolRecord{tr}
}

func (h *OrchestratorHandler) alignTryInternalExactMatch(args *alignToolsInput) []*db.ToolRecord {
	h.toolsMu.RLock()
	defer h.toolsMu.RUnlock()
	for _, it := range h.InternalTools {
		if strings.EqualFold(it.Name, args.Query) || strings.EqualFold("magictools:"+it.Name, args.Query) {
			storeAlignFastPathTrace(args.Query, "internal")
			return []*db.ToolRecord{{
				URN:                    "magictools:" + it.Name,
				Name:                   it.Name,
				Server:                 serverMagictools,
				Category:               it.Category,
				Description:            it.Description,
				HighlightedDescription: it.Description,
				IsNative:               true,
			}}
		}
	}
	return nil
}

func (h *OrchestratorHandler) alignSearchThreshold(args *alignToolsInput) float64 {
	if args.Query == "" {
		return 0.0
	}
	return h.Config.ScoreThreshold
}

func (h *OrchestratorHandler) alignBleveSearch(ctx context.Context, args *alignToolsInput, threshold float64) ([]*db.ToolRecord, error) {
	telemetry.SearchMetrics.AlignSearchInvocations.Add(1)
	telemetry.SearchMetrics.LexicalSearches.Add(1)
	return h.Store.SearchTools(ctx, args.Query, args.Category, args.ServerName, threshold, h.Config.ScoreFusionAlpha, db.DomainUserLand, false)
}

func (h *OrchestratorHandler) alignApplyPRFExpansion(
	ctx context.Context,
	args *alignToolsInput,
	results []*db.ToolRecord,
	threshold float64,
) []*db.ToolRecord {
	topConfidence := 0.0
	if len(results) > 0 {
		topConfidence = results[0].ConfidenceScore
	}
	skipPRF := h.Config.PRFConfidenceSkip > 0 && topConfidence >= h.Config.PRFConfidenceSkip
	if skipPRF {
		slog.Debug("align_tools: PRF skipped — top result confidence exceeds threshold",
			"confidence", topConfidence, "threshold", h.Config.PRFConfidenceSkip)
		return results
	}
	if args.Query == "" || len(results) == 0 {
		return results
	}
	prfTerms := intelligence.ExtractPRFTerms(results, args.Query, 5)
	if len(prfTerms) == 0 {
		return results
	}
	expandedQuery := args.Query + " " + strings.Join(prfTerms, " ")
	// The vector leg searches the query's own vector moved toward the top results (0057 D30(b)): the expanded string
	// is searched lexically and never embedded.
	expandedResults, expandErr := h.Store.SearchToolsWithVector(ctx, expandedQuery, args.Category, args.ServerName, threshold, h.Config.ScoreFusionAlpha, db.DomainUserLand, h.prfQueryVector(args.Query, results))
	if expandErr != nil || len(expandedResults) == 0 {
		return results
	}
	overlap := intelligence.ComputeResultOverlap(results, expandedResults)
	if overlap < config.Intelligence.PRFOverlapThreshold {
		slog.Debug("align_tools: PRF expansion rejected (severe topic drift)", "overlap", overlap)
		return results
	}
	enriched := append([]*db.ToolRecord{}, results...)
	seen := make(map[string]bool, len(results))
	for _, r := range results {
		seen[r.URN] = true
	}
	for _, er := range expandedResults {
		if !seen[er.URN] {
			enriched = append(enriched, er)
			seen[er.URN] = true
		}
	}
	sortResultsByConfidence(enriched)
	slog.Debug("align_tools: PRF expansion enriched", "terms", prfTerms, "overlap", overlap)
	return enriched
}

// prfTopResults is how many results PRF feeds back (0057 PLAN-stage decision 4).
const prfTopResults = 3

// prfQueryVector is the expanded search's query vector: the memoized vector of query moved toward the graph vectors
// of the top results (those that have one). nil when the memo holds no vector for query (its embed failed, or the
// search took a path that did not embed): PRF never embeds.
func (h *OrchestratorHandler) prfQueryVector(query string, results []*db.ToolRecord) []float32 {
	e := vector.GetEngine()
	if e == nil {
		return nil
	}
	q, ok := e.MemoVector(query)
	if !ok {
		return nil
	}
	var neighbors [][]float32
	for _, r := range results[:min(prfTopResults, len(results))] {
		if v, ok := e.ActiveVector(r.URN); ok {
			neighbors = append(neighbors, v)
		}
	}
	return vector.ExpandQueryVector(q, vector.PRFBeta, neighbors)
}

func (h *OrchestratorHandler) alignDiscoverResults(ctx context.Context, args *alignToolsInput) ([]*db.ToolRecord, error) {
	var results []*db.ToolRecord
	results = append(results, h.alignTryURNPrefixFastPath(args)...)
	results = append(results, h.alignTryInternalExactMatch(args)...)
	if len(results) > 0 {
		return results, nil
	}
	threshold := h.alignSearchThreshold(args)
	var err error
	results, err = h.alignBleveSearch(ctx, args, threshold)
	if err != nil {
		return nil, err
	}
	return h.alignApplyPRFExpansion(ctx, args, results, threshold), nil
}

func (h *OrchestratorHandler) alignRetryUnconstrainedSearch(
	ctx context.Context,
	args *alignToolsInput,
	preferredServer string,
	results []*db.ToolRecord,
) ([]*db.ToolRecord, error) {
	if len(results) > 0 || preferredServer == "" || args.ServerName != preferredServer {
		return results, nil
	}
	slog.Info("align_tools: intent pre-filter produced zero results, retrying unconstrained",
		"dropped_server", preferredServer)
	args.ServerName = ""
	return h.Store.SearchTools(ctx, args.Query, args.Category, args.ServerName, h.Config.ScoreThreshold, h.Config.ScoreFusionAlpha, db.DomainUserLand, false)
}

func (h *OrchestratorHandler) alignCollectInternalMatches(ctx context.Context, args *alignToolsInput, results []*db.ToolRecord) []*db.ToolRecord {
	h.toolsMu.RLock()
	defer h.toolsMu.RUnlock()
	var internalMatches []*db.ToolRecord
	for _, it := range h.InternalTools {
		if args.ServerName != "" && !strings.EqualFold(serverMagictools, args.ServerName) {
			continue
		}
		alreadyIncluded := false
		for _, r := range results {
			if r.Name == it.Name && r.Server == serverMagictools {
				alreadyIncluded = true
				break
			}
		}
		if alreadyIncluded {
			continue
		}
		if args.Query != "" &&
			!strings.Contains(strings.ToLower(it.Name), strings.ToLower(args.Query)) &&
			!strings.Contains(strings.ToLower(it.Description), strings.ToLower(args.Query)) {
			continue
		}
		if args.Category != "" && !strings.EqualFold(it.Category, args.Category) {
			continue
		}
		internalMatches = append(internalMatches, &db.ToolRecord{
			URN:                    "magictools:" + it.Name,
			Name:                   it.Name,
			Server:                 serverMagictools,
			Category:               it.Category,
			Description:            it.Description,
			HighlightedDescription: it.Description,
			InputSchema:            h.toSchemaMap(it.InputSchema),
			IsNative:               true,
		})
	}
	_ = ctx
	return append(results, internalMatches...)
}

func (h *OrchestratorHandler) alignCacheDiscoveryResults(cacheKey string, args *alignToolsInput, fromCache bool, results []*db.ToolRecord) {
	if args.Arguments != nil || fromCache || len(results) == 0 {
		return
	}
	bTop, hTop := snapshotTop5FromMetrics()
	h.AlignCache.Add(cacheKey, &AlignCacheEntry{
		Results:   cloneToolRecords(results),
		BleveTop5: bTop,
		HnswTop5:  hTop,
	})
}

// alignSortByConfidence orders the merged results (cache or search order, a
// retry's results, appended internal matches) by descending confidence, so
// inline execution reads the best match first (0056 D38); ties sort by URN
// (0057 D29, owner ruling Q2 "D29 governs", 2026-12-27; formerly input order).
func alignSortByConfidence(query string, results []*db.ToolRecord) {
	if query == "" || len(results) <= 1 {
		return
	}
	sort.SliceStable(results, func(i, j int) bool {
		return confidenceThenURN(results[i], results[j])
	})
}
