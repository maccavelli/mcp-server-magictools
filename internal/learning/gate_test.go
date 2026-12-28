package learning

// D2 of 0057-MADR-tool-call-learning-intelligence.md: learning is active iff intelligence.vector_enabled, an
// embedding provider is configured, and intelligence.learning_mode is not off.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// stubEmbedder is a configured embedder the gate can see; the gate never calls it.
type stubEmbedder struct{}

func (stubEmbedder) Embed(context.Context, string) ([]float32, error) {
	return nil, errors.New("stubEmbedder: the gate must not embed")
}

func (stubEmbedder) Provider() string { return "stub" }

var _ vector.Embedder = stubEmbedder{}

// gateConfig is a configuration with vector search on or off and learning in mode.
func gateConfig(vectorEnabled bool, mode string) *config.Config {
	s := config.DefaultLearningSettings()
	s.Mode = mode
	return &config.Config{
		Intelligence: config.IntelligenceEngine{VectorEnabled: vectorEnabled, EmbeddingProvider: "stub"},
		Learning:     s,
	}
}

type gateCase struct {
	name     string
	cfg      *config.Config
	embedder vector.Embedder
	want     Decision
}

func runGateCases(t *testing.T, cases []gateCase) {
	t.Helper()
	for _, tc := range cases {
		if got := Evaluate(tc.cfg, tc.embedder); got != tc.want {
			t.Errorf("FAIL [D2] %s: Evaluate = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// TestLearningInactiveWithoutEmbedder: with no embedder, or with vector search off, learning is inactive in every
// mode; with both, shadow and on are active.
func TestLearningInactiveWithoutEmbedder(t *testing.T) {
	runGateCases(t, []gateCase{
		{"shadow, vectors on, no embedder", gateConfig(true, "shadow"), nil, Decision{Mode: "shadow", Reason: ReasonNoEmbedder}},
		{"on, vectors on, no embedder", gateConfig(true, "on"), nil, Decision{Mode: "on", Reason: ReasonNoEmbedder}},
		{"shadow, vectors off, embedder", gateConfig(false, "shadow"), stubEmbedder{}, Decision{Mode: "shadow", Reason: ReasonVectorDisabled}},
		{"on, vectors off, embedder", gateConfig(false, "on"), stubEmbedder{}, Decision{Mode: "on", Reason: ReasonVectorDisabled}},
		{"on, vectors off, no embedder", gateConfig(false, "on"), nil, Decision{Mode: "on", Reason: ReasonVectorDisabled}},
		{"shadow, vectors on, embedder", gateConfig(true, "shadow"), stubEmbedder{}, Decision{Active: true, Mode: "shadow"}},
		{"on, vectors on, embedder", gateConfig(true, "on"), stubEmbedder{}, Decision{Active: true, Mode: "on"}},
		{"no configuration", nil, stubEmbedder{}, Decision{Mode: "off", Reason: ReasonNoConfig}},
	})
}

// TestLearningOffHardStops: off is inactive whatever else holds, and so is a mode the load did not normalize (the
// empty mode of a configuration built by hand, or any unknown word). An unknown mode written in config.yaml loads as
// off (D39) and stops learning the same way.
func TestLearningOffHardStops(t *testing.T) {
	runGateCases(t, []gateCase{
		{"off, vectors on, embedder", gateConfig(true, "off"), stubEmbedder{}, Decision{Mode: "off", Reason: ReasonModeOff}},
		{"off, vectors off, no embedder", gateConfig(false, "off"), nil, Decision{Mode: "off", Reason: ReasonModeOff}},
		{"empty mode", gateConfig(true, ""), stubEmbedder{}, Decision{Mode: "off", Reason: ReasonModeOff}},
		{"unnormalized unknown mode", gateConfig(true, "enabled"), stubEmbedder{}, Decision{Mode: "off", Reason: ReasonModeOff}},
	})

	for _, tc := range []struct{ name, written string }{
		{"written off", "off"},
		{"written unknown word", "always"},
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, "config.yaml")
		body := "configuration:\n  intelligence:\n    provider: ollama\n    embedding_provider: ollama\n" +
			"    vector_enabled: true\n    learning_mode: " + tc.written + "\n"
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "servers.yaml"), []byte("servers: []\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.Load(path)
		if err != nil {
			t.Fatalf("FAIL %s: load refused: %v", tc.name, err)
		}
		want := Decision{Mode: "off", Reason: ReasonModeOff}
		if got := Evaluate(cfg, stubEmbedder{}); got != want {
			t.Errorf("FAIL [D2] %s: Evaluate on the loaded configuration = %+v, want %+v", tc.name, got, want)
		}
	}
}
