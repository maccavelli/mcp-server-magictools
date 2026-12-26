package intelligence

import (
	"sort"
	"strings"

	"github.com/maccavelli/mcp-server-magictools/internal/db"
)

// This file holds the query self-correction helpers align_tools uses:
// pseudo-relevance feedback (PRF) term extraction, result-set overlap, and
// error classification.

// stopWords contains ONLY common English stop words filtered during PRF term extraction.
// Domain-specific action verbs (search, execute, create, etc.) are intentionally EXCLUDED
// because they carry strong intent signal for tool discovery.
var stopWords = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "or": true, "but": true,
	"in": true, "on": true, "at": true, "to": true, "for": true, "of": true,
	"with": true, "by": true, "from": true, "is": true, "it": true, "that": true,
	"this": true, "as": true, "are": true, "was": true, "be": true, "has": true,
	"have": true, "had": true, "not": true, "will": true, "can": true, "do": true,
	"does": true, "did": true, "all": true, "each": true, "which": true, "when": true,
	"there": true, "their": true, "them": true, "then": true, "than": true,

	// Only truly generic terms that appear in nearly every tool description
	"tool": true, "tools": true, "used": true, "using": true,
	"data": true, "string": true, "name": true, "path": true,
}

// ExtractPRFTerms extracts discriminative terms from the top-K search results'
// descriptions and synthetic intents for query expansion. Returns the top-T
// terms sorted by frequency, excluding terms already in the original query.
func ExtractPRFTerms(topHits []*db.ToolRecord, originalQuery string, maxTerms int) []string {
	if len(topHits) == 0 {
		return nil
	}

	queryTokens := make(map[string]bool)
	for _, t := range tokenize(originalQuery) {
		queryTokens[t] = true
	}

	// Collect term frequencies from top results (cap at 3).
	termFreq := make(map[string]int)
	limit := min(3, len(topHits))
	for _, hit := range topHits[:limit] {
		// Extract from description.
		for _, t := range tokenize(hit.HighlightedDescription) {
			if !stopWords[t] && len(t) > 3 && !queryTokens[t] {
				termFreq[t]++
			}
		}
		// Extract from description (raw).
		for _, t := range tokenize(hit.Description) {
			if !stopWords[t] && len(t) > 3 && !queryTokens[t] {
				termFreq[t]++
			}
		}
		for _, t := range tokenize(strings.Join(hit.SyntheticIntents, " ")) {
			if !stopWords[t] && len(t) > 3 && !queryTokens[t] {
				termFreq[t]++
			}
		}
		for _, tok := range hit.LexicalTokens {
			t := strings.ToLower(tok)
			if !stopWords[t] && len(t) > 3 && !queryTokens[t] {
				termFreq[t]++
			}
		}
	}

	if len(termFreq) == 0 {
		return nil
	}

	// Sort by frequency descending.
	type termEntry struct {
		term string
		freq int
	}
	var entries []termEntry
	for t, f := range termFreq {
		entries = append(entries, termEntry{t, f})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].freq > entries[j].freq
	})

	var result []string
	for i, e := range entries {
		if i >= maxTerms {
			break
		}
		result = append(result, e.term)
	}
	return result
}

// ComputeResultOverlap measures the overlap between two result sets by URN.
// Returns a value in [0,1] where 1.0 means identical result sets.
func ComputeResultOverlap(setA, setB []*db.ToolRecord) float64 {
	if len(setA) == 0 || len(setB) == 0 {
		return 0.0
	}
	urnSet := make(map[string]bool, len(setA))
	for _, r := range setA {
		urnSet[r.URN] = true
	}
	var overlap int
	for _, r := range setB {
		if urnSet[r.URN] {
			overlap++
		}
	}
	maxLen := max(len(setA), len(setB))
	if maxLen == 0 {
		return 0.0
	}
	return float64(overlap) / float64(maxLen)
}

// tokenize splits text into lowercase alpha tokens.
func tokenize(text string) []string {
	words := strings.FieldsFunc(strings.ToLower(text), func(c rune) bool {
		return (c < 'a' || c > 'z') && (c < '0' || c > '9')
	})
	return words
}

// ClassifyError categorizes an error string into a structured error class.
func ClassifyError(errStr string) string {
	lower := strings.ToLower(errStr)
	switch {
	case strings.Contains(lower, "deadline exceeded") || strings.Contains(lower, "timeout"):
		return "TIMEOUT"
	case strings.Contains(lower, "does not match schema") || strings.Contains(lower, "missing properties"):
		return "SCHEMA_MISMATCH"
	case strings.Contains(lower, "too large") || strings.Contains(lower, "exceeds limit"):
		return "CONTEXT_OVERFLOW"
	case strings.Contains(lower, "connection refused") || strings.Contains(lower, "eof") || strings.Contains(lower, "broken pipe") || strings.Contains(lower, "epipe"):
		return errClassServerUnavailable
	default:
		return "TOOL_ERROR"
	}
}
