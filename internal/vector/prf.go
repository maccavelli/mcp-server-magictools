package vector

// Vector-space pseudo-relevance feedback (0057 D30(b), PLAN-stage decision 4): the query vector is moved toward the
// top results' vectors (Rocchio) and searched again, so query expansion embeds nothing.

import (
	"context"
	"fmt"
	"math"
	"slices"
)

// PRFBeta is the Rocchio weight, set on the replay fixture (internal/learning, TestReplayPRFNoAccuracyLoss).
const PRFBeta = 0.5

// ExpandQueryVector returns unit(q + beta * mean(neighbors)). Neighbors of another size than q are left out; with
// none usable the result equals q. The result never shares q's memory.
func ExpandQueryVector(q []float32, beta float64, neighbors [][]float32) []float32 {
	sum := make([]float64, len(q))
	used := 0
	for _, n := range neighbors {
		if len(n) != len(q) {
			continue
		}
		used++
		for i, x := range n {
			sum[i] += float64(x)
		}
	}
	if used == 0 {
		return slices.Clone(q)
	}
	var norm float64
	for i := range sum {
		sum[i] = float64(q[i]) + float64(beta*sum[i])/float64(used)
		norm += float64(sum[i] * sum[i])
	}
	if norm == 0 {
		return slices.Clone(q)
	}
	norm = math.Sqrt(norm)
	out := make([]float32, len(q))
	for i, x := range sum {
		out[i] = float32(x / norm)
	}
	return out
}

// ActiveVector is id's graph vector, as SearchByNode reads it; false for a node that is absent or tombstoned.
func (e *Engine) ActiveVector(id string) ([]float32, bool) {
	if !e.VectorEnabled() || !e.isActiveDocument(id) {
		return nil, false
	}
	vec, ok := e.GetVector(id)
	return slices.Clone(vec), ok
}

// SearchWithVector is SearchWithScores for a query vector the caller already has.
func (e *Engine) SearchWithVector(_ context.Context, vec []float32, k int) ([]ScoredResult, error) {
	if !e.VectorEnabled() {
		return nil, fmt.Errorf("cannot search: Vector capability is offline")
	}
	if len(vec) == 0 || (e.expectedDims > 0 && len(vec) != e.expectedDims) {
		return nil, fmt.Errorf("cannot search: a query vector of %d dimensions, want %d", len(vec), e.expectedDims)
	}
	e.healIfCorrupt()
	results := e.scoreByVector(vec, k)
	recordVectorSearch(results)
	return results, nil
}
