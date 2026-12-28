package db

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// 0057 D29: align output is reproducible. AnalyzeIntent returns a total order (PLAN-stage decision 1: matched
// trigger keywords descending, then server name ascending) and every align sort breaks score ties by URN.

// TestAnalyzeIntentDeterministic: three servers match, one of them through two keywords; 100 calls give one answer,
// and that answer is decision 1's order. Map order, the plant, gives more than one answer over 100 calls.
func TestAnalyzeIntentDeterministic(t *testing.T) {
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open store: %v", err)
	}
	defer s.Close()

	triggers := [][2]string{
		{"deploy", "zeta-srv"},
		{"ship", "zeta-srv"},
		{"build", "alpha-srv"},
		{"release", "mid-srv"},
		{"unrelated", "other-srv"},
	}
	for _, tr := range triggers {
		if err := s.SaveTrigger(tr[0], tr[1]); err != nil {
			t.Fatalf("SaveTrigger(%q): %v", tr[0], err)
		}
	}

	const msg = "build and deploy the release, then ship it"
	want := "zeta-srv,alpha-srv,mid-srv"
	answers := make(map[string]int)
	for range 100 {
		answers[strings.Join(s.AnalyzeIntent(context.Background(), msg), ",")]++
	}
	if len(answers) != 1 {
		t.Fatalf("100 calls gave %d different answers: %v", len(answers), answers)
	}
	if answers[want] != 100 {
		t.Errorf("AnalyzeIntent order = %v, want %s (keyword count descending, then name)", answers, want)
	}
}

// tieScores gives 20 records four score groups, so every group holds ties.
var tieScores = []float64{0.90, 0.70, 0.55, 0.40}

func tieURN(i int) string { return fmt.Sprintf("srv:tool_%02d", i) }

func tieScore(i int) float64 { return tieScores[i%len(tieScores)] }

// tieOracle is the D29 order of the 20 records, built without a sort: each score, highest first, then its URNs in
// ascending order (tieURN is zero-padded, so index order is URN order).
func tieOracle() []string {
	var out []string
	for _, sc := range tieScores {
		for i := range 20 {
			if tieScore(i) == sc {
				out = append(out, tieURN(i))
			}
		}
	}
	return out
}

// shuffledIndexes is a fixed-seed shuffle of 0..19 that leaves at least one tie group out of URN order, so a sort
// that keeps input order on ties cannot pass by accident.
func shuffledIndexes(t *testing.T) []int {
	t.Helper()
	idx := make([]int, 20)
	for i := range idx {
		idx[i] = i
	}
	rand.New(rand.NewPCG(57, 29)).Shuffle(len(idx), func(i, j int) { idx[i], idx[j] = idx[j], idx[i] })
	var stable []string
	for _, sc := range tieScores {
		for _, i := range idx {
			if tieScore(i) == sc {
				stable = append(stable, tieURN(i))
			}
		}
	}
	if slices.Equal(stable, tieOracle()) {
		t.Fatal("fixture: the shuffle left every tie group in URN order; pick another seed")
	}
	return idx
}

func shuffledRecords(t *testing.T) []*ToolRecord {
	t.Helper()
	var out []*ToolRecord
	for _, i := range shuffledIndexes(t) {
		out = append(out, &ToolRecord{URN: tieURN(i), Server: "srv", ConfidenceScore: tieScore(i)})
	}
	return out
}

func recordURNs(rs []*ToolRecord) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.URN
	}
	return out
}

func pairURNs(ps []rankedScorePair) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.urn
	}
	return out
}

func checkTieOrder(t *testing.T, got []string) {
	t.Helper()
	if want := tieOracle(); !slices.Equal(got, want) {
		t.Errorf("order = %v\nwant    %v (score descending, ties by URN)", got, want)
	}
}

// TestSortTieBreakByURN: equal scores, shuffled input, URN order out, for every align sort in internal/db.
func TestSortTieBreakByURN(t *testing.T) {
	scoreMap := func(t *testing.T) map[string]float64 {
		m := make(map[string]float64)
		for _, i := range shuffledIndexes(t) {
			m[tieURN(i)] = tieScore(i)
		}
		return m
	}

	t.Run("sortRankedPairs", func(t *testing.T) {
		checkTieOrder(t, pairURNs(sortRankedPairs(scoreMap(t))))
	})

	t.Run("rebuildRankedPairs", func(t *testing.T) {
		checkTieOrder(t, pairURNs(rebuildRankedPairs(scoreMap(t))))
	})

	t.Run("recordSearchCollisionGap", func(t *testing.T) {
		var hits []fusionLocalHit
		for _, i := range shuffledIndexes(t) {
			hits = append(hits, fusionLocalHit{ID: tieURN(i), Score: tieScore(i)})
		}
		recordSearchCollisionGap("tie-break fixture", hits)
		got := make([]string, len(hits))
		for i, h := range hits {
			got[i] = h.ID
		}
		checkTieOrder(t, got)
	})

	t.Run("rerankFusionResults without usage", func(t *testing.T) {
		checkTieOrder(t, recordURNs(rerankFusionResults(shuffledRecords(t), "", "srv")))
	})

	t.Run("rerankFusionResults with usage", func(t *testing.T) {
		rs := shuffledRecords(t)
		for _, r := range rs {
			r.UsageCount = 5
		}
		checkTieOrder(t, recordURNs(rerankFusionResults(rs, "", "srv")))
	})

	t.Run("sortToolRecordsByConfidence", func(t *testing.T) {
		rs := shuffledRecords(t)
		sortToolRecordsByConfidence(rs)
		checkTieOrder(t, recordURNs(rs))
	})
}
