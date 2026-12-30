package intelligence

import (
	"context"
	"os"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
)

func TestRunSweepExtra(t *testing.T) {
	tempDir, _ := os.MkdirTemp("", "hydrator-sweep-*")
	defer os.RemoveAll(tempDir)
	store, _ := db.NewStore(tempDir)
	defer store.Close()

	cfg := &config.Config{}
	cfg.Intelligence.Provider = "test"
	cfg.Intelligence.APIKey = "test"
	RunSweep(context.Background(), store, cfg, nil)
}

func TestHydrateVectorGraphExtra(t *testing.T) {
	hydrateVectorGraph(context.Background(), nil, nil, []*db.ToolRecord{}, nil)
}

func TestRunSweep_NilStoreOrCfg(t *testing.T) {
	if RunSweep(context.Background(), nil, nil, nil) {
		t.Error("expected false")
	}
	cfg := &config.Config{}
	if RunSweep(context.Background(), nil, cfg, nil) {
		t.Error("expected false")
	}
}

func TestRunSweep_NoLLM(t *testing.T) {
	tempDir, _ := os.MkdirTemp("", "hydrator-sweep-*")
	defer os.RemoveAll(tempDir)
	store, _ := db.NewStore(tempDir)
	defer store.Close()

	cfg := &config.Config{} // no provider means no LLM
	if RunSweep(context.Background(), store, cfg, nil) {
		t.Error("expected false")
	}
}
