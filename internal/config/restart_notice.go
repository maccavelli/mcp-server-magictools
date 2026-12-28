package config

import "log/slog"

// noteRestartRequired logs when a reloaded file asks for generative, backplane,
// or vector-engine settings the running process will not apply. The caller
// keeps the booted IntelligenceEngine.
func noteRestartRequired(running, desired IntelligenceEngine) {
	if generativeDiffers(running, desired) {
		slog.Warn("intelligence configuration differs from the running process; restart required",
			"component", "config",
			"running_provider", running.Provider,
			"desired_provider", desired.Provider,
			"running_model", running.Model,
			"desired_model", desired.Model,
			"running_thinking_model", running.ThinkingModel,
			"desired_thinking_model", desired.ThinkingModel)
	}
	if backplaneDiffers(running, desired) {
		slog.Warn("backplane configuration differs from the running process; restart required",
			"component", "config",
			"running_enabled", running.SharedLLMEnabled,
			"desired_enabled", desired.SharedLLMEnabled,
			"running_port", running.LLMPort,
			"desired_port", desired.LLMPort,
			"running_max_rpm", running.MaxRPM,
			"desired_max_rpm", desired.MaxRPM)
	}
	if vectorEngineDiffers(running, desired) {
		slog.Warn("vector engine configuration differs from the running process; restart required",
			"component", "config",
			"running_embedding_provider", running.EmbeddingProvider,
			"desired_embedding_provider", desired.EmbeddingProvider,
			"running_vector_enabled", running.VectorEnabled,
			"desired_vector_enabled", desired.VectorEnabled)
	}
}

// noteLearningRestartRequired logs when a reloaded file asks for learning settings the running process will not
// apply (0057 D15: the learning keys are restart-only). The caller keeps the booted LearningSettings.
func noteLearningRestartRequired(running, desired LearningSettings) {
	if learningDiffers(running, desired) {
		slog.Warn("learning configuration differs from the running process; restart required",
			"component", "config",
			"running_mode", running.Mode,
			"desired_mode", desired.Mode,
			"running_max_events", running.MaxEvents,
			"desired_max_events", desired.MaxEvents,
			"running_retention_days", running.RetentionDays,
			"desired_retention_days", desired.RetentionDays,
			"running_boost", running.Boost,
			"desired_boost", desired.Boost)
	}
}

// learningDiffers compares the normalized values; the fallback list is not a setting.
func learningDiffers(a, b LearningSettings) bool {
	return a.Mode != b.Mode ||
		a.MaxEvents != b.MaxEvents ||
		a.RetentionDays != b.RetentionDays ||
		a.Boost != b.Boost
}

func generativeDiffers(a, b IntelligenceEngine) bool {
	return a.Provider != b.Provider ||
		a.Model != b.Model ||
		a.APIKey != b.APIKey ||
		a.APIURL != b.APIURL ||
		!sameStrings(a.FallbackModels, b.FallbackModels) ||
		a.RetryCount != b.RetryCount ||
		a.RetryDelay != b.RetryDelay ||
		a.TimeoutSeconds != b.TimeoutSeconds ||
		a.AuthKind != b.AuthKind ||
		a.VendorAuthPath != b.VendorAuthPath ||
		a.Organization != b.Organization ||
		a.Workspace != b.Workspace ||
		a.ThinkingProvider != b.ThinkingProvider ||
		a.ThinkingModel != b.ThinkingModel ||
		a.ThinkingAPIKey != b.ThinkingAPIKey ||
		a.ThinkingAPIURL != b.ThinkingAPIURL ||
		a.ThinkingAuthKind != b.ThinkingAuthKind ||
		a.ThinkingVendorAuthPath != b.ThinkingVendorAuthPath
}

func backplaneDiffers(a, b IntelligenceEngine) bool {
	return a.SharedLLMEnabled != b.SharedLLMEnabled ||
		a.LLMPort != b.LLMPort ||
		a.MaxConcurrent != b.MaxConcurrent ||
		a.MaxRPM != b.MaxRPM ||
		a.MaxBurstPerSecond != b.MaxBurstPerSecond ||
		a.SubServerTokenMax != b.SubServerTokenMax ||
		a.OrphanStreamTTL != b.OrphanStreamTTL
}

func vectorEngineDiffers(a, b IntelligenceEngine) bool {
	return a.EmbeddingProvider != b.EmbeddingProvider ||
		a.EmbeddingModel != b.EmbeddingModel ||
		a.EmbeddingAPIKey != b.EmbeddingAPIKey ||
		a.EmbeddingAPIURL != b.EmbeddingAPIURL ||
		a.EmbeddingDimensionality != b.EmbeddingDimensionality ||
		a.VectorEnabled != b.VectorEnabled
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
