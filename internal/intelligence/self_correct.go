package intelligence

import (
	"context"
	"errors"
	"io"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"syscall"

	"github.com/maccavelli/mcp-server-magictools/internal/db"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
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
// terms sorted by frequency (ties by term), excluding terms already in the original query.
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

	// Sort by frequency descending, equal frequencies by term ascending (0057 D29: the same input gives the same terms).
	type termEntry struct {
		term string
		freq int
	}
	var entries []termEntry
	for t, f := range termFreq {
		entries = append(entries, termEntry{t, f})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].freq != entries[j].freq {
			return entries[i].freq > entries[j].freq
		}
		return entries[i].term < entries[j].term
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

// Error classes ClassifyError returns.
const (
	errClassTimeout         = "TIMEOUT"
	errClassSchemaMismatch  = "SCHEMA_MISMATCH"
	errClassContextOverflow = "CONTEXT_OVERFLOW"
	errClassToolError       = "TOOL_ERROR"
)

// errorClassPatterns is the message match, in order, each phrase a whole word or run of whole words (0057 D38):
// "thereof" is not EOF, and a tool name that contains "timeout" is not a timeout.
var errorClassPatterns = []struct {
	class string
	re    *regexp.Regexp
}{
	{errClassTimeout, regexp.MustCompile(`\b(?:deadline exceeded|timeout)\b`)},
	{errClassSchemaMismatch, regexp.MustCompile(`\b(?:does not match schema|missing properties)\b`)},
	{errClassContextOverflow, regexp.MustCompile(`\b(?:too large|exceeds limit)\b`)},
	{errClassServerUnavailable, regexp.MustCompile(`\b(?:connection refused|eof|broken pipe|epipe)\b`)},
}

// ClassifyError categorizes an error into a structured error class (0057 D38, D8): typed errors first, then a
// word-bounded match on the message; a nil error has no class. One function serves learning and RecordToolError.
func ClassifyError(err error) string {
	if err == nil {
		return ""
	}
	if class, ok := classifyTypedError(err); ok {
		return class
	}
	return classifyErrorMessage(err.Error())
}

// classifyTypedError classes an error by its type or its wrapped sentinels, before any text is read.
func classifyTypedError(err error) (string, bool) {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return errClassTimeout, true
	case errors.Is(err, io.EOF), errors.Is(err, syscall.ECONNREFUSED):
		return errClassServerUnavailable, true
	}
	var rpcErr *jsonrpc.Error
	if errors.As(err, &rpcErr) && rpcErr.Code == jsonrpc.CodeInvalidParams {
		return errClassSchemaMismatch, true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		if urlErr.Timeout() {
			return errClassTimeout, true
		}
		return errClassServerUnavailable, true
	}
	return "", false
}

// classifyErrorMessage is the word-bounded message match; a message that names no class is a tool error.
func classifyErrorMessage(msg string) string {
	lower := strings.ToLower(msg)
	for _, p := range errorClassPatterns {
		if p.re.MatchString(lower) {
			return p.class
		}
	}
	return errClassToolError
}
