package telemetry

import "sync/atomic"

// LearningMetricsRegistry holds the learning_* counters that exist so far (0057 D12; the rest, and the surfaces,
// arrive with the later phases).
type LearningMetricsRegistry struct {
	// PromptEmbedFailures is learning_prompt_embeds_dropped_total{reason="embed_failed"}.
	PromptEmbedFailures atomic.Int64
	// PromptEmbedsSaturated is learning_prompt_embeds_dropped_total{reason="saturated"}: a prompt not embedded
	// because the in-flight bound was reached.
	PromptEmbedsSaturated atomic.Int64
}

// LearningMetrics is the global instance of the learning counters.
var LearningMetrics = &LearningMetricsRegistry{}
