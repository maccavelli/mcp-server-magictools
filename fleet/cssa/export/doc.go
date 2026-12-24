// Package export is CSSA's producer exporter (0046 MADR section 8; record
// pass 24, owner ruling "Public cssa/export package (Recommended)"). It
// imports cssa and cssa/wire, and cssa never imports it (row X5): a host's
// main builds it with New from an engine and the options
// cssa.ExporterOptionsFromEnv returns, and it attaches itself to the engine,
// which starts it at Run, hands it every admitted record, drains it at
// Shutdown's step 3 and reports it in Health.Upstream.
//
// The exporter opens a default session for telemetry and, with
// ExporterOptions.Logs, a second session for logs (section 6, "Log channel"),
// each authenticated by 0044's Appendix A.6.1 with CSSA's settings
// (wire.CSSAProtocol). It never falls back to any other carrier (row A8).
// Nothing happens at import (row X1).
//
// Each lane judges its own queue of unsent records under pressure (rows P2,
// P11, P12): at 3,072 of 4,096 the log lane raises the engine's admission
// floor to INFO and the default lane doubles its export cadence at each tick
// up to 30 s; below 2,048 both return at once. Each change is one
// cssa.policy.changed event, whose document New registers (row P13).
package export
