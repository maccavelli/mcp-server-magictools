package handler

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/db"
)

// TestSortTieBreakByURN (0057 D29): equal scores, shuffled input, URN order out, for the align sorts in
// internal/handler: PRF's merge sort and the final confidence sort.
func TestSortTieBreakByURN(t *testing.T) {
	scores := []float64{0.90, 0.70, 0.55, 0.40}
	urn := func(i int) string { return fmt.Sprintf("srv:tool_%02d", i) }
	// The oracle needs no sort: each score, highest first, then its URNs ascending (urn is zero-padded).
	var want []string
	for g := range scores {
		for i := range 20 {
			if i%len(scores) == g {
				want = append(want, urn(i))
			}
		}
	}
	shuffled := func(t *testing.T) []*db.ToolRecord {
		t.Helper()
		idx := make([]int, 20)
		for i := range idx {
			idx[i] = i
		}
		rand.New(rand.NewPCG(57, 29)).Shuffle(len(idx), func(i, j int) { idx[i], idx[j] = idx[j], idx[i] })
		out := make([]*db.ToolRecord, len(idx))
		for n, i := range idx {
			out[n] = &db.ToolRecord{URN: urn(i), ConfidenceScore: scores[i%len(scores)]}
		}
		return out
	}
	urns := func(rs []*db.ToolRecord) []string {
		out := make([]string, len(rs))
		for i, r := range rs {
			out[i] = r.URN
		}
		return out
	}

	t.Run("sortResultsByConfidence", func(t *testing.T) {
		rs := shuffled(t)
		sortResultsByConfidence(rs)
		if got := urns(rs); !slices.Equal(got, want) {
			t.Errorf("order = %v\nwant    %v (score descending, ties by URN)", got, want)
		}
	})

	t.Run("alignSortByConfidence", func(t *testing.T) {
		rs := shuffled(t)
		alignSortByConfidence("find a tool", rs)
		if got := urns(rs); !slices.Equal(got, want) {
			t.Errorf("order = %v\nwant    %v (score descending, ties by URN)", got, want)
		}
	})
}
