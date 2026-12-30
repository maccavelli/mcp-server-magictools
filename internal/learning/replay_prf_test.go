package learning

// D14(b) and D30(b): vector-space PRF loses no top-1 accuracy or inline precision against embedding the expanded
// string. On the main triples any expansion loses to no expansion, so that comparison alone passes with the Rocchio
// weight zeroed; the fixture's prf set is one where expansion matters. Each of its clusters holds a decoy that
// shares the query's three words and four others, the intended tool with the three words and three of its own, and
// a helper with one query word and the intended tool's own three. The static order puts the decoy first in several
// clusters, and feedback from the top three, which the helper is in, moves the intended tool up.

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/intelligence"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// prfTopResults is how many results feed back (PLAN-stage decision 4).
const prfTopResults = 3

// replayPRFSet is the fixture's feedback corpus and its triples, ranked apart from the main corpus.
type replayPRFSet struct {
	Tools   []replayTool   `json:"tools"`
	Triples []replayTriple `json:"triples"`
}

var replayPRFRoots = []string{
	"amber", "basalt", "cedar", "dune", "ember", "fjord", "glade", "heath", "islet", "juniper", "kelp", "larch",
}

func generatePRFSet() replayPRFSet {
	var set replayPRFSet
	words := func(root, kind string, n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = root + kind + string(rune('a'+i))
		}
		return out
	}
	join := func(parts ...[]string) string {
		var all []string
		for _, p := range parts {
			all = append(all, p...)
		}
		return strings.Join(all, " ")
	}
	for _, root := range replayPRFRoots {
		query, own, other := words(root, "ask", 3), words(root, "core", 3), words(root, "odd", 4)
		for _, tool := range []struct{ name, description string }{
			{"decoy", join(query, other)}, {"target", join(query, own)}, {"helper", join(query[:1], own)},
		} {
			set.Tools = append(set.Tools, replayTool{URN: root + ":" + tool.name, Server: root, Description: tool.description})
		}
		set.Triples = append(set.Triples, replayTriple{Query: join(query), Tool: root + ":target", Outcome: "ok"})
	}
	return set
}

// prfModel ranks a corpus and reranks it after feedback.
type prfModel struct {
	*staticModel
	description map[string]string
	vectorOf    map[string][]float32
}

func newPRFModel(fx *replayFixture, tools []replayTool) *prfModel {
	only := *fx
	only.Tools = tools
	m := &prfModel{staticModel: newStaticModel(&only), description: map[string]string{}, vectorOf: map[string][]float32{}}
	for i, tool := range m.tools {
		m.description[tool.URN], m.vectorOf[tool.URN] = tool.Description, m.vectors[i]
	}
	return m
}

func (m *prfModel) rankVector(q []float32) []rankedTool {
	out := make([]rankedTool, len(m.tools))
	for i, tool := range m.tools {
		out[i] = rankedTool{URN: tool.URN, Score: cosine(q, m.vectors[i])}
	}
	sortRanked(out)
	return out
}

// expandedString is the reference: the query with production's feedback terms, embedded.
func (m *prfModel) expandedString(query string) []rankedTool {
	var hits []*db.ToolRecord
	for _, r := range m.rank(query)[:prfTopResults] {
		hits = append(hits, &db.ToolRecord{URN: r.URN, Description: m.description[r.URN], HighlightedDescription: m.description[r.URN]})
	}
	terms := intelligence.ExtractPRFTerms(hits, query, 5)
	q, _ := m.embedder.Embed(context.Background(), query+" "+strings.Join(terms, " "))
	return m.rankVector(q)
}

// expandedVector is production's vector-space feedback at weight beta.
func (m *prfModel) expandedVector(beta float64) func(string) []rankedTool {
	return func(query string) []rankedTool {
		q, _ := m.embedder.Embed(context.Background(), query)
		var neighbors [][]float32
		for _, r := range m.rank(query)[:prfTopResults] {
			neighbors = append(neighbors, m.vectorOf[r.URN])
		}
		return m.rankVector(vector.ExpandQueryVector(q, beta, neighbors))
	}
}

func scoreRanking(fx *replayFixture, triples []replayTriple, rank func(string) []rankedTool) replayBaseline {
	var b replayBaseline
	for _, tr := range triples {
		r := rank(tr.Query)
		b.add(replayStep{Tool: tr.Tool, Outcome: tr.Outcome, StaticTop1: r[0].URN, Inline: staticInline(r, fx.Gate)})
	}
	return b
}

// prfLoss says what got loses against ref, or "" when nothing: fewer top-1 hits, or a lower inline precision where
// ref inlines at all (an order that never inlines has no precision to hold).
func prfLoss(got, ref replayBaseline) string {
	switch {
	case got.Top1Hits < ref.Top1Hits:
		return fmt.Sprintf("top-1 %d against %d", got.Top1Hits, ref.Top1Hits)
	case ref.InlineTotal > 0 && (got.InlineTotal == 0 ||
		got.InlineCorrect*ref.InlineTotal < ref.InlineCorrect*got.InlineTotal):
		return fmt.Sprintf("inline precision %d/%d against %d/%d",
			got.InlineCorrect, got.InlineTotal, ref.InlineCorrect, ref.InlineTotal)
	}
	return ""
}

func TestReplayPRFNoAccuracyLoss(t *testing.T) {
	fx := loadReplayFixture(t)
	if len(fx.PRF.Triples) < len(replayPRFRoots) {
		t.Fatalf("FAIL [D14] the fixture's prf set has %d triples, want at least %d", len(fx.PRF.Triples), len(replayPRFRoots))
	}
	sets := []struct {
		name    string
		triples []replayTriple
		model   *prfModel
	}{
		{"main", fx.Triples, newPRFModel(fx, fx.Tools)},
		{"prf", fx.PRF.Triples, newPRFModel(fx, fx.PRF.Tools)},
	}
	static := map[string]replayBaseline{}
	reference := map[string]replayBaseline{}
	for _, s := range sets {
		static[s.name] = scoreRanking(fx, s.triples, s.model.rank)
		reference[s.name] = scoreRanking(fx, s.triples, s.model.expandedString)
		t.Logf("%s: no expansion %s; embedded string %s", s.name, static[s.name], reference[s.name])
	}
	// The set must be one where feedback matters, or "no loss" says nothing about the vector expansion.
	if reference["prf"].Top1Hits <= static["prf"].Top1Hits {
		t.Fatalf("FAIL [D14] on the prf set expansion does not gain: %d against %d top-1 hits",
			reference["prf"].Top1Hits, static["prf"].Top1Hits)
	}

	// PLAN-stage decision 4: beta is the one of 0.25, 0.5, 0.75 with the most top-1 hits among those that lose
	// nothing against the embedded string; a tie goes to the smaller.
	best, bestHits := 0.0, -1
	for _, beta := range []float64{0.25, 0.5, 0.75} {
		hits, loses := 0, false
		for _, s := range sets {
			got := scoreRanking(fx, s.triples, s.model.expandedVector(beta))
			t.Logf("%s: beta %.2f %s", s.name, beta, got)
			hits += got.Top1Hits
			loses = loses || prfLoss(got, reference[s.name]) != ""
		}
		if !loses && hits > bestHits {
			best, bestHits = beta, hits
		}
	}
	for _, s := range sets {
		got := scoreRanking(fx, s.triples, s.model.expandedVector(vector.PRFBeta))
		if loss := prfLoss(got, reference[s.name]); loss != "" {
			t.Errorf("FAIL [D14] %s: vector feedback at beta %v loses against the embedded string: %s", s.name, vector.PRFBeta, loss)
		}
	}
	if vector.PRFBeta != best {
		t.Errorf("FAIL [D30] PRFBeta = %v, the rule of PLAN-stage decision 4 gives %v", vector.PRFBeta, best)
	}
}
