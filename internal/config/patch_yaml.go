package config

// opSection names the mapping a key operation edits: configuration, or configuration.intelligence.
type opSection uint8

const (
	sectionConfiguration opSection = iota
	sectionIntelligence
)

// keyOp is one key a patch sets or removes. value is a string, int, float64, bool or []string.
type keyOp struct {
	section opSection
	key     string
	remove  bool
	value   any
}

// patchPlan is a patch as an ordered list of key operations, in the field order below: the order new keys are
// appended in (0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md, N12).
type patchPlan struct {
	ops []keyOp
}

// planPatch turns a ConfigurationPatch into its key operations.
func planPatch(patch ConfigurationPatch) patchPlan {
	var p patchPlan
	const c, i = sectionConfiguration, sectionIntelligence

	r := patch.Runtime
	addOp(&p, c, "logLevel", r.LogLevel)
	addOp(&p, c, "mcpLogLevel", r.MCPLogLevel)
	addOp(&p, c, "logFormat", r.LogFormat)
	addOp(&p, c, "maxResponseTokens", r.MaxResponseTokens)
	addOp(&p, c, "scoreThreshold", r.ScoreThreshold)
	addOp(&p, c, "confidenceGap", r.ConfidenceGap)
	addOp(&p, c, "validateProxyCalls", r.ValidateProxyCalls)
	addOp(&p, c, "pinnedServers", r.PinnedServers)
	addOp(&p, c, "trustServers", r.TrustServers)
	addOp(&p, c, "squeezeBypass", r.SqueezeBypass)
	addOp(&p, c, "ringBufferTargets", r.RingBufferTargets)
	addOp(&p, c, "tokenSpendThresh", r.TokenSpendThresh)
	addOp(&p, c, "lruLimit", r.LRULimit)

	// Fast Tier
	f := patch.Fast
	addOp(&p, i, "provider", f.Provider)
	addOp(&p, i, "model", f.Model)
	addOp(&p, i, "api_key", f.APIKey)
	addOp(&p, i, "api_key_env", f.APIKeyEnv)
	addOp(&p, i, "api_url", f.APIURL)
	addOp(&p, i, "fallback_models", f.FallbackModels)
	addOp(&p, i, "retry_count", f.RetryCount)
	addOp(&p, i, "retry_delay_seconds", f.RetryDelay)
	addOp(&p, i, "timeout_seconds", f.TimeoutSeconds)
	addOp(&p, i, "auth_kind", f.AuthKind)
	addOp(&p, i, "vendor_auth_path", f.VendorAuthPath)
	addOp(&p, i, "organization", f.Organization)
	addOp(&p, i, "workspace", f.Workspace)

	// Thinking Tier
	t := patch.Thinking
	addOp(&p, i, "thinking_provider", t.ThinkingProvider)
	addOp(&p, i, "thinking_model", t.ThinkingModel)
	addOp(&p, i, "thinking_api_key", t.ThinkingAPIKey)
	addOp(&p, i, "thinking_api_key_env", t.ThinkingAPIKeyEnv)
	addOp(&p, i, "thinking_api_url", t.ThinkingAPIURL)
	addOp(&p, i, "thinking_auth_kind", t.ThinkingAuthKind)
	addOp(&p, i, "thinking_vendor_auth_path", t.ThinkingVendorAuthPath)

	// Embedding Engine
	e := patch.Embedding
	addOp(&p, i, "embedding_provider", e.EmbeddingProvider)
	addOp(&p, i, "embedding_model", e.EmbeddingModel)
	addOp(&p, i, "embedding_api_key", e.EmbeddingAPIKey)
	addOp(&p, i, "embedding_api_key_env", e.EmbeddingAPIKeyEnv)
	addOp(&p, i, "embedding_api_url", e.EmbeddingAPIURL)
	addOp(&p, i, "embedding_dimensionality", e.EmbeddingDimensionality)
	addOp(&p, i, "vector_enabled", e.VectorEnabled)

	// Backplane
	b := patch.Backplane
	addOp(&p, i, "shared_llm_enabled", b.SharedLLMEnabled)
	addOp(&p, i, "llm_port", b.LLMPort)
	addOp(&p, i, "max_concurrent_requests", b.MaxConcurrent)
	addOp(&p, i, "max_rpm", b.MaxRPM)
	addOp(&p, i, "max_burst_per_second", b.MaxBurstPerSecond)
	addOp(&p, i, "sub_server_token_thresh", b.SubServerTokenMax)
	addOp(&p, i, "orphan_stream_ttl_minutes", b.OrphanStreamTTL)

	// Tool-call learning (0057 D2, D39)
	l := patch.Learning
	addOp(&p, i, LearningKeyMode, l.Mode)
	addOp(&p, i, LearningKeyMaxEvents, l.MaxEvents)
	addOp(&p, i, LearningKeyRetentionDays, l.RetentionDays)
	addOp(&p, i, LearningKeyBoost, l.Boost)

	return p
}

func addOp[T any](p *patchPlan, section opSection, key string, field Field[T]) {
	switch field.State {
	case PatchSet:
		p.ops = append(p.ops, keyOp{section: section, key: key, value: field.Value})
	case PatchRemove:
		p.ops = append(p.ops, keyOp{section: section, key: key, remove: true})
	}
}

// changedPaths lists every key the patch sets or removes, in field order, as Apply has always reported them.
func (p patchPlan) changedPaths() []string {
	paths := make([]string, 0, len(p.ops))
	for _, op := range p.ops {
		paths = append(paths, op.key)
	}
	return paths
}

// section returns the operations on one mapping, in field order.
func (p patchPlan) section(s opSection) []keyOp {
	var ops []keyOp
	for _, op := range p.ops {
		if op.section == s {
			ops = append(ops, op)
		}
	}
	return ops
}

// anySet reports whether any operation sets a key, which is what creates an absent or null mapping (S5, N4).
func anySet(ops []keyOp) bool {
	for _, op := range ops {
		if !op.remove {
			return true
		}
	}
	return false
}
