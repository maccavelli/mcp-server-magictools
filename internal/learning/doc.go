// Package learning is magictools' tool-call learning ("call memory"): a local, bounded, embedding-keyed record of
// dispatch outcomes that, when enabled, boosts the align_tools discovery order and can veto inline execution.
// The decisions are 0057-MADR-tool-call-learning-intelligence.md; the build is 0057-PLAN-tool-call-learning-intelligence.md.
//
// Two rules hold for every non-test file here, each pinned by a source test:
//
//   - Imports (D1): inside this module only internal/db, internal/vector, internal/telemetry, internal/config and
//     internal/intelligence, and no module outside the standard library (TestLearningImportsAllowlist).
//   - Time and randomness (D36(c)): every clock, ticker and random source is injected. No file reads the wall clock
//     (time.Now, time.Since, time.Until, time.After, time.AfterFunc, time.Tick, time.NewTimer, time.NewTicker) or
//     imports a global random source (math/rand, math/rand/v2, crypto/rand), so a replay with a fixed seed, an
//     injected clock and a fake embedder is deterministic (TestNoWallClockInLearning, TestReplayDeterministic).
//
// Learning is active only under D2's gate (Evaluate): vector search enabled, an embedder configured, and
// intelligence.learning_mode not off.
package learning
