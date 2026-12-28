package learning

import (
	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// Why learning is inactive; the empty reason means active.
const (
	ReasonNoConfig       = "no_config"
	ReasonModeOff        = "mode_off"
	ReasonVectorDisabled = "vector_disabled"
	ReasonNoEmbedder     = "no_embedder"
)

// Decision is the outcome of D2's gate.
type Decision struct {
	// Active is true when learning may record and score: vector search is enabled, an embedder is configured, and
	// the configured learning_mode is shadow or on.
	Active bool
	// Mode is the configured mode as the load normalized it (D39): shadow, on or off. Any other value, the empty
	// string of a configuration built without a load included, is off.
	Mode string
	// Reason says why learning is inactive; empty when Active.
	Reason string
}

// Evaluate applies D2's gate to cfg and the embedder the process built from it (nil when none). off is a hard stop:
// it is checked first and nothing else can make learning active under it.
func Evaluate(cfg *config.Config, embedder vector.Embedder) Decision {
	if cfg == nil {
		return Decision{Mode: config.LearningModeOff, Reason: ReasonNoConfig}
	}
	mode := cfg.GetLearningSettings().Mode
	switch {
	case mode != config.LearningModeShadow && mode != config.LearningModeOn:
		return Decision{Mode: config.LearningModeOff, Reason: ReasonModeOff}
	case !cfg.GetVectorEnabled():
		return Decision{Mode: mode, Reason: ReasonVectorDisabled}
	case embedder == nil:
		return Decision{Mode: mode, Reason: ReasonNoEmbedder}
	default:
		return Decision{Active: true, Mode: mode}
	}
}
