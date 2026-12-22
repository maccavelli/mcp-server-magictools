// Package metric is CSSA's meter (0046 MADR section 4 and Appendix A.3):
// synchronous and observable instruments over an *cssa.Engine, and the v1
// descriptor templates, each with its counting moment and reset boundary.
// Observable callbacks run on the engine's sampler, never on a read (row C4).
//
// Instruments aggregate in memory, cumulatively, per attribute set. The
// engine's sampler collects them on its schedule and admits one record per
// attribute set through the engine's validation, so the number of readers
// never changes collection (row C1). A gauge's callback reports a figure the
// platform cannot supply, or one not computed yet, with
// Observer.ObserveUnavailable (row C5); a failed callback is reported by the
// engine as collector_error (row C2).
//
// All instruments of one descriptor on one engine share one aggregate,
// whichever Meter or scope created them: a series key is the descriptor, the
// instance and the dimensions, not the scope, so two aggregates of one
// descriptor would report two cumulative streams for one series.
//
// Drops are counted, never silent, in the fleet template cssa.records with
// stage "metric", kind "metric" and a reason: negative_add (a negative Add on
// a monotonic counter, review R20), counter_reset (a counter that would cross
// the I-JSON bound, row S15), invalid (a value of the wrong type, a
// non-finite double, an attribute outside the descriptor's allowlist, or an
// ObserveUnavailable on a sum or with a reason row C5 does not allow) and
// cardinality (an attribute set beyond the live-series cap).
package metric
