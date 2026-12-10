//go:build magictoolstestseam

package handler

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/time/rate"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/llm"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// activation drives one config.yaml reload through Watcher.Reload, which is the
// SIGHUP entry point. Viper's file watch reads the file before it calls the
// watcher; the test does that ReadInConfig itself so the reload sees the new
// bytes without starting fsnotify or the polling loop.
type activation struct {
	t    *testing.T
	dir  string
	path string
	cfg  *config.Config
	h    *OrchestratorHandler
	rec  *reloadRecorder
	w    *config.Watcher
	log  string
}

type reloadRecorder struct {
	h        *OrchestratorHandler
	mcpCalls int
	mcpOld   string
	mcpNew   string
}

func (r *reloadRecorder) OnServerPromoted(string) {}
func (r *reloadRecorder) OnServerDemoted(string)  {}
func (r *reloadRecorder) OnServerUpdated(string)  {}
func (r *reloadRecorder) OnOverridesUpdated([]string) {
}
func (r *reloadRecorder) OnConfigReloaded(cfg *config.Config) {
	r.h.OnConfigReloaded(cfg)
}
func (r *reloadRecorder) OnMCPLogLevelChanged(oldLevel, newLevel string) {
	r.mcpCalls++
	r.mcpOld = oldLevel
	r.mcpNew = newLevel
}

func newActivation(t *testing.T) *activation {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(config.EnvConfigDir, dir)
	path := filepath.Join(dir, "config.yaml")
	body := activationYAML(nil, nil)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	// Companion files stay in the temp dir. Reload also re-reads them; an
	// empty registry must not fall through to the operator's config dir.
	if err := os.WriteFile(filepath.Join(dir, "servers.yaml"), []byte("servers: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tool_overrides.yaml"), []byte("overrides: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Paths = config.Paths{
		Dir:       dir,
		Config:    path,
		Servers:   filepath.Join(dir, "servers.yaml"),
		Overrides: filepath.Join(dir, "tool_overrides.yaml"),
	}
	lv := new(slog.LevelVar)
	lv.Set(slog.LevelInfo)
	h := &OrchestratorHandler{
		Config:   cfg,
		Store:    &db.Store{},
		LogLevel: lv,
	}
	rec := &reloadRecorder{h: h}
	w := config.NewWatcher(cfg.Viper(), cfg, rec)
	a := &activation{t: t, dir: dir, path: path, cfg: cfg, h: h, rec: rec, w: w}
	// Prime the hash with the booted file and push those values into the
	// handler's consumers. The test's reload is the change after that.
	a.reload(body)
	if a.log != "" && strings.Contains(a.log, "restart required") {
		t.Fatalf("boot reload asked for a restart:\n%s", a.log)
	}
	return a
}

func (a *activation) reload(body string) {
	a.t.Helper()
	buf := &bytes.Buffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(prev)
	if err := os.WriteFile(a.path, []byte(body), 0o600); err != nil {
		a.t.Fatal(err)
	}
	if err := a.cfg.Viper().ReadInConfig(); err != nil {
		a.t.Fatal(err)
	}
	a.w.Reload()
	a.log = buf.String()
}

func (a *activation) mustNotRestart() {
	a.t.Helper()
	if strings.Contains(a.log, "restart required") {
		a.t.Errorf("reload of a live field asked for a restart:\n%s", a.log)
	}
}

func (a *activation) mustRestart(phrase string) {
	a.t.Helper()
	if !strings.Contains(a.log, phrase) {
		a.t.Errorf("reload log missing %q\nlog:\n%s", phrase, a.log)
	}
}

func (a *activation) mustPool() *llm.Pool {
	a.t.Helper()
	pool, err := llm.NewPool(a.cfg)
	if err != nil {
		a.t.Fatal(err)
	}
	a.t.Cleanup(pool.Close)
	a.h.LLMPool = pool
	return pool
}

func TestLive_logLevel(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"logLevel": "DEBUG"}, nil))
	if got := a.h.LogLevel.Level(); got != slog.LevelDebug {
		t.Errorf("running log level = %s, want DEBUG", got)
	}
	a.mustNotRestart()
}

func TestLive_mcpLogLevel(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"mcpLogLevel": "WARN"}, nil))
	if a.rec.mcpCalls != 1 || a.rec.mcpOld != "INFO" || a.rec.mcpNew != "WARN" {
		t.Errorf("OnMCPLogLevelChanged calls=%d old=%q new=%q, want one call INFO to WARN", a.rec.mcpCalls, a.rec.mcpOld, a.rec.mcpNew)
	}
	if got := a.cfg.GetMCPLogLevel(); got != "WARN" {
		t.Errorf("MCP log level = %q, want WARN", got)
	}
	a.mustNotRestart()
}

func TestLive_logFormat(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"logFormat": "json"}, nil))
	if got := a.cfg.GetLogFormat(); got != "json" {
		t.Errorf("log format = %q, want json", got)
	}
	a.mustNotRestart()
}

func TestLive_scoreThreshold(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"scoreThreshold": "0.5"}, nil))
	if got := a.cfg.ScoreThreshold; got != 0.5 {
		t.Errorf("score threshold = %v, want 0.5", got)
	}
	a.mustNotRestart()
}

func TestLive_strictGates(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"strictGates": "true"}, nil))
	if !a.h.Store.SearchGates.StrictGates {
		t.Errorf("Store.SearchGates.StrictGates = false, want true")
	}
	a.mustNotRestart()
}

func TestLive_vectorMinCosine(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"vectorMinCosine": "0.875"}, nil))
	if got := a.h.Store.SearchGates.VectorMinCosine; got != 0.875 {
		t.Errorf("Store.SearchGates.VectorMinCosine = %v, want 0.875", got)
	}
	a.mustNotRestart()
}

func TestLive_bm25MinNormalized(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"bm25MinNormalized": "0.5"}, nil))
	if got := a.h.Store.SearchGates.BM25MinNormalized; got != 0.5 {
		t.Errorf("Store.SearchGates.BM25MinNormalized = %v, want 0.5", got)
	}
	a.mustNotRestart()
}

func TestLive_disableSearchFallback(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"disableSearchFallback": "true"}, nil))
	if !a.h.Store.SearchGates.DisableSearchFallback {
		t.Errorf("Store.SearchGates.DisableSearchFallback = false, want true")
	}
	a.mustNotRestart()
}

func TestLive_synthesisBiasVector(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{
		"synthesisBiasVector":  "0.25",
		"synthesisBiasSynergy": "0.25",
		"synthesisBiasRole":    "0.5",
	}, nil))
	if got := a.cfg.SynthesisBiasVector; got != 0.25 {
		t.Errorf("synthesis bias vector = %v, want 0.25", got)
	}
	a.mustNotRestart()
}

func TestLive_synthesisBiasSynergy(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{
		"synthesisBiasVector":  "0.25",
		"synthesisBiasSynergy": "0.5",
		"synthesisBiasRole":    "0.25",
	}, nil))
	if got := a.cfg.SynthesisBiasSynergy; got != 0.5 {
		t.Errorf("synthesis bias synergy = %v, want 0.5", got)
	}
	a.mustNotRestart()
}

func TestLive_synthesisBiasRole(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{
		"synthesisBiasVector":  "0.25",
		"synthesisBiasSynergy": "0.25",
		"synthesisBiasRole":    "0.5",
	}, nil))
	if got := a.cfg.SynthesisBiasRole; got != 0.5 {
		t.Errorf("synthesis bias role = %v, want 0.5", got)
	}
	a.mustNotRestart()
}

func TestLive_scoreFusionAlpha(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"scoreFusionAlpha": "0.25"}, nil))
	if got := a.cfg.ScoreFusionAlpha; got != 0.25 {
		t.Errorf("score fusion alpha = %v, want 0.25", got)
	}
	a.mustNotRestart()
}

func TestLive_corroborationBonus(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"corroborationBonus": "0.5"}, nil))
	if got := a.h.Store.Fusion.CorroborationBonus; got != 0.5 {
		t.Errorf("Store.Fusion.CorroborationBonus = %v, want 0.5", got)
	}
	a.mustNotRestart()
}

func TestLive_reliabilityBoost(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"reliabilityBoost": "0.5"}, nil))
	if got := a.h.Store.Fusion.ReliabilityBoostWeight; got != 0.5 {
		t.Errorf("Store.Fusion.ReliabilityBoostWeight = %v, want 0.5", got)
	}
	a.mustNotRestart()
}

func TestLive_usageBoost(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"usageBoost": "0.5"}, nil))
	if got := a.h.Store.Fusion.UsageBoostWeight; got != 0.5 {
		t.Errorf("Store.Fusion.UsageBoostWeight = %v, want 0.5", got)
	}
	a.mustNotRestart()
}

func TestLive_nativeBoost(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"nativeBoost": "0.5"}, nil))
	if got := a.h.Store.Fusion.NativeBoost; got != 0.5 {
		t.Errorf("Store.Fusion.NativeBoost = %v, want 0.5", got)
	}
	a.mustNotRestart()
}

func TestLive_confidenceGap(t *testing.T) {
	a := newActivation(t)
	a.reload(activationYAML(map[string]string{"confidenceGap": "0.5"}, nil))
	if got := a.cfg.ConfidenceGap; got != 0.5 {
		t.Errorf("confidence gap = %v, want 0.5", got)
	}
	a.mustNotRestart()
}

func TestIntelligenceRestartRequired(t *testing.T) {
	a := newActivation(t)
	pool := a.mustPool()
	a.reload(activationYAML(nil, map[string]string{
		"model":          "llama3.2-next",
		"thinking_model": "llama3.2-next",
	}))
	if got := a.cfg.Intelligence.Model; got != "llama3.2" {
		t.Errorf("running fast model = %q, want llama3.2", got)
	}
	if got := a.cfg.Intelligence.ThinkingModel; got != "llama3.2" {
		t.Errorf("running thinking model = %q, want llama3.2", got)
	}
	metrics := pool.Metrics()
	if metrics.FastModel != "llama3.2" || metrics.ThinkingModel != "llama3.2" {
		t.Errorf("pool models = %q / %q, want the booted llama3.2 / llama3.2", metrics.FastModel, metrics.ThinkingModel)
	}
	a.mustRestart("intelligence configuration differs from the running process; restart required")
}

func TestBackplaneRestartRequired(t *testing.T) {
	a := newActivation(t)
	pool := a.mustPool()
	a.reload(activationYAML(nil, map[string]string{
		"shared_llm_enabled": "false",
		"llm_port":           "9091",
		"max_rpm":            "120",
	}))
	ie := a.cfg.Intelligence
	if ie.SharedLLMEnabled != true || ie.LLMPort != 48081 || ie.MaxRPM != 30 {
		t.Errorf("running backplane enabled=%v port=%d max_rpm=%d, want enabled port 48081 rpm 30", ie.SharedLLMEnabled, ie.LLMPort, ie.MaxRPM)
	}
	if got := llm.LimiterLimit(pool); got != rate.Limit(0.5) {
		t.Errorf("pool limiter = %v, want 0.5", got)
	}
	if strings.Contains(a.log, "applied live") || strings.Contains(a.log, "backplane applied") {
		t.Errorf("backplane reported as applied live:\n%s", a.log)
	}
	a.mustRestart("backplane configuration differs from the running process; restart required")
}

func TestVectorEngineRestartRequired(t *testing.T) {
	a := newActivation(t)
	boot := vector.NewEmbedderFromConfig(a.cfg)
	if boot == nil || boot.Provider() != "ollama" {
		t.Fatal("boot embedder was not the ollama engine")
	}
	sentinel := vector.NewTestEngine(boot, 384)
	prev := vector.GlobalEngine
	vector.GlobalEngine = sentinel
	t.Cleanup(func() { vector.GlobalEngine = prev })

	a.reload(activationYAML(nil, map[string]string{
		"embedding_provider":       "openai",
		"embedding_model":          "text-embedding-3-small",
		"embedding_api_url":        "https://example.invalid/v1",
		"embedding_dimensionality": "1536",
		"vector_enabled":           "false",
	}))
	ie := a.cfg.Intelligence
	if ie.EmbeddingProvider != "ollama" || ie.EmbeddingModel != "granite-embedding:30m" ||
		ie.EmbeddingAPIURL != "http://127.0.0.1:11434" || ie.EmbeddingDimensionality != 384 || ie.VectorEnabled != true {
		t.Errorf("running vector engine = %s %s %s dims %d enabled %v, want the booted ollama engine",
			ie.EmbeddingProvider, ie.EmbeddingModel, ie.EmbeddingAPIURL, ie.EmbeddingDimensionality, ie.VectorEnabled)
	}
	if got := vector.GetEngine(); got != sentinel {
		t.Errorf("vector engine pointer changed; the embedder was rebuilt")
	}
	if strings.Contains(a.log, "embedding engine") || strings.Contains(a.log, "vector engine boot") {
		t.Errorf("vector engine was rebuilt on reload:\n%s", a.log)
	}
	a.mustRestart("vector engine configuration differs from the running process; restart required")
}

func activationYAML(top, intel map[string]string) string {
	fields := map[string]string{
		"logLevel":              "INFO",
		"mcpLogLevel":           "INFO",
		"logFormat":             "text",
		"scoreThreshold":        "0.25",
		"strictGates":           "false",
		"vectorMinCosine":       "0.75",
		"bm25MinNormalized":     "0.25",
		"disableSearchFallback": "false",
		"synthesisBiasVector":   "0.5",
		"synthesisBiasSynergy":  "0.25",
		"synthesisBiasRole":     "0.25",
		"scoreFusionAlpha":      "0.5",
		"corroborationBonus":    "0.25",
		"reliabilityBoost":      "0.25",
		"usageBoost":            "0.25",
		"nativeBoost":           "0.25",
		"confidenceGap":         "0.25",
	}
	engine := map[string]string{
		"provider":                 "ollama",
		"model":                    "llama3.2",
		"thinking_provider":        "ollama",
		"thinking_model":           "llama3.2",
		"shared_llm_enabled":       "true",
		"llm_port":                 "48081",
		"max_rpm":                  "30",
		"max_concurrent_requests":  "4",
		"max_burst_per_second":     "5",
		"embedding_provider":       "ollama",
		"embedding_model":          "granite-embedding:30m",
		"embedding_api_url":        "http://127.0.0.1:11434",
		"embedding_dimensionality": "384",
		"vector_enabled":           "true",
	}
	for k, v := range top {
		fields[k] = v
	}
	for k, v := range intel {
		engine[k] = v
	}
	var b strings.Builder
	b.WriteString("configuration:\n")
	for _, k := range []string{
		"logLevel", "mcpLogLevel", "logFormat", "scoreThreshold", "strictGates",
		"vectorMinCosine", "bm25MinNormalized", "disableSearchFallback",
		"synthesisBiasVector", "synthesisBiasSynergy", "synthesisBiasRole",
		"scoreFusionAlpha", "corroborationBonus", "reliabilityBoost", "usageBoost",
		"nativeBoost", "confidenceGap",
	} {
		b.WriteString("  " + k + ": " + yamlScalar(fields[k]) + "\n")
	}
	b.WriteString("  intelligence:\n")
	for _, k := range []string{
		"provider", "model", "thinking_provider", "thinking_model",
		"shared_llm_enabled", "llm_port", "max_rpm", "max_concurrent_requests",
		"max_burst_per_second", "embedding_provider", "embedding_model",
		"embedding_api_url", "embedding_dimensionality", "vector_enabled",
	} {
		b.WriteString("    " + k + ": " + yamlScalar(engine[k]) + "\n")
	}
	return b.String()
}

func yamlScalar(v string) string {
	switch v {
	case "true", "false":
		return v
	}
	if _, err := strconv.ParseFloat(v, 64); err == nil {
		return v
	}
	return strconv.Quote(v)
}
