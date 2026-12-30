package intelligence

import (
	"context"
	"log/slog"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/llm"
)

// StartHydratorDaemon spins up the permanently resident background worker that
// exclusively owns the intelligence execution lifecycle. It strictly serializes
// LLM tool sweep batches and contextual empirical database updates, preventing
// overlapping lock contention and memory exhaustion.
func StartHydratorDaemon(ctx context.Context, store *db.Store, cfg *config.Config, stats ToolStatsSource, triggerChan <-chan struct{}, pool *llm.Pool) {
	slog.Info("hydrator daemon initialized", "component", "hydrator_daemon")

	// Load providers once completely bypassing constant initialization overhead.
	// When pool is available, use its rate-limited provider for isolation.
	providers := initProviders(ctx, cfg, pool)

	// Create the ticker for periodic reliability calibration.
	calibrationTicker := time.NewTicker(5 * time.Minute)
	defer calibrationTicker.Stop()

	// Wait for the initial 30s delay before the first calibration.
	calibrationDelayTimer := time.NewTimer(30 * time.Second)
	defer calibrationDelayTimer.Stop()
	calibrationReady := false

	backoff := newEmbedBackoff()

	// Continuous event stream processor
	for {
		select {
		case <-ctx.Done():
			slog.Info("hydrator daemon shutting down gracefully", "component", "hydrator_daemon")
			return

		case <-triggerChan:
			// Drain any stacked triggers from channel to deduplicate bursts.
			drainTriggers(triggerChan)
			// This is the trigger held tools wait for. One sent while the loop below runs stays buffered until it ends.
			backoff.clear()

			// Execute the continuous batch processing loop natively
			for {
				hasMore := sweepOnce(ctx, store, cfg, providers, backoff)
				if !hasMore {
					break
				}

				// Critical Context-Aware Rate Pacing (2.5s) to allow LLM limits to reset
				pacer := time.NewTimer(2500 * time.Millisecond)
				select {
				case <-ctx.Done():
					pacer.Stop()
					return
				case <-pacer.C:
					// Proceed instantly to the next iteration chunk upon tick completion
				}
			}

		case <-calibrationDelayTimer.C:
			calibrationReady = true
			slog.Debug("hydrator daemon initiating first reliability calibration tick", "component", "hydrator_daemon")
			CalibrateReliability(store, stats)

		case <-calibrationTicker.C:
			if calibrationReady {
				slog.Debug("hydrator daemon initiating scheduled reliability calibration tick", "component", "hydrator_daemon")
				CalibrateReliability(store, stats)
			}
		}
	}
}

// drainTriggers flushes any immediately pending items in the channel without blocking
// to naturally consolidate overlapping sync events.
func drainTriggers(ch <-chan struct{}) {
	for {
		select {
		case <-ch:
		default:
			return
		}
	}
}
