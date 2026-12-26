package intelligence

import (
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/db"
)

func TestExtractPRFTerms(t *testing.T) {
	topHits := []*db.ToolRecord{
		{
			URN:                    "server:tool1",
			Description:            "Search the internet using DuckDuckGo.",
			HighlightedDescription: "Search the <mark>internet</mark> using DuckDuckGo.",
		},
	}

	terms := ExtractPRFTerms(topHits, "search web", 5)
	if len(terms) == 0 {
		t.Fatal("expected PRF terms")
	}

	// Check that common words are filtered and new words like "internet" or "duckduckgo" are found
	found := false
	for _, term := range terms {
		if term == "internet" || term == "duckduckgo" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected 'internet' or 'duckduckgo' in PRF terms, got %v", terms)
	}
}

func TestExtractPRFTermsSyntheticIntents(t *testing.T) {
	topHits := []*db.ToolRecord{
		{
			URN:              "server:tool1",
			Description:      "Generic tool.",
			SyntheticIntents: []string{"duckduckgo internet search engine"},
		},
	}
	terms := ExtractPRFTerms(topHits, "search web", 5)
	found := false
	for _, term := range terms {
		if term == "duckduckgo" || term == "internet" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected synthetic intent terms in PRF, got %v", terms)
	}
}

func TestComputeResultOverlap(t *testing.T) {
	setA := []*db.ToolRecord{{URN: "A"}, {URN: "B"}}
	setB := []*db.ToolRecord{{URN: "B"}, {URN: "C"}}

	overlap := ComputeResultOverlap(setA, setB)
	if overlap != 0.5 {
		t.Errorf("expected 0.5 overlap, got %f", overlap)
	}

	overlap = ComputeResultOverlap(setA, setA)
	if overlap != 1.0 {
		t.Errorf("expected 1.0 overlap, got %f", overlap)
	}
}

func TestClassifyError(t *testing.T) {
	tests := []struct {
		err  string
		want string
	}{
		{"context deadline exceeded", "TIMEOUT"},
		{"validation failed: missing properties", "SCHEMA_MISMATCH"},
		{"connection refused", "SERVER_UNAVAILABLE"},
		{"broken pipe", "SERVER_UNAVAILABLE"},
		{"something else", "TOOL_ERROR"},
	}

	for _, tt := range tests {
		got := ClassifyError(tt.err)
		if got != tt.want {
			t.Errorf("ClassifyError(%q) = %s, want %s", tt.err, got, tt.want)
		}
	}
}
