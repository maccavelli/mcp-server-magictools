// Package fleet is the root of the fleet helper module, which replaces the
// MCP-facing helpers of mcplib for the fleet's servers (0048-MADR).
//
// The module imports the core github.com/maccavelli/go-mcp-lib packages and is
// never imported by them, so fleet policy stays out of the core dependency
// closure. Its packages are:
//
//   - recall: a dual-era client for mcp-server-recall;
//   - diagnostics: a bounded log buffer and the get_internal_logs tool;
//   - orchestrator: owned-mode detection and the orchestrator signal, carried
//     in result _meta (FA17);
//   - stdio: expected-shutdown classification for stdio servers;
//   - hfsc: the large-content engine, a content-addressed, TTL-bounded object
//     store with publications (0044-MADR), with hfsc/media (validation, probes
//     and image derivation) and hfsc/httpsrc (the safe HTTP source);
//   - cssa: the telemetry and logging engine, with its sub-packages (0046-MADR).
//
// This package itself declares nothing.
package fleet
