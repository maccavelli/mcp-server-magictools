package db

import (
	"context"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

func (s *Store) searchToolsWithQuery(ctx context.Context, query string, category string, serverConstraint string, scoreThreshold float64, alpha float64, domain SearchDomain, skipVector bool) ([]*ToolRecord, error) {
	if hits, ok := s.searchToolsBypassPaths(ctx, query, category, serverConstraint, domain); ok {
		return hits, nil
	}
	var leg vectorLeg
	if !skipVector {
		leg = textLeg(query)
	}
	return s.searchToolsFuseResults(ctx, query, category, serverConstraint, scoreThreshold, alpha, domain, leg)
}

// SearchToolsWithVector is SearchTools for a caller that carries the vector leg's query vector (0057 D30(b)): the
// lexical leg searches query and the vector leg searches queryVector, so nothing is embedded. With no vector the
// search is lexical only.
func (s *Store) SearchToolsWithVector(ctx context.Context, query, category, serverConstraint string, scoreThreshold, alpha float64, domain SearchDomain, queryVector []float32) ([]*ToolRecord, error) {
	if query == "" {
		return s.SearchTools(ctx, query, category, serverConstraint, scoreThreshold, alpha, domain, true)
	}
	start := time.Now()
	defer func() {
		telemetry.SearchMetrics.TotalLatencyMs.Add(time.Since(start).Milliseconds())
	}()
	if hits, ok := s.searchToolsBypassPaths(ctx, query, category, serverConstraint, domain); ok {
		return hits, nil
	}
	var leg vectorLeg
	if len(queryVector) > 0 {
		leg = func(ctx context.Context, e *vector.Engine) ([]vector.ScoredResult, error) {
			return e.SearchWithVector(ctx, queryVector, searchCandidateK)
		}
	}
	return s.searchToolsFuseResults(ctx, query, category, serverConstraint, scoreThreshold, alpha, domain, leg)
}
