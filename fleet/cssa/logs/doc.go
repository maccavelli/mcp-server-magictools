// Package logs is CSSA's slog.Handler (0046 MADR section 5): normalize,
// redact, bound, stamp identity, then hand the record to the engine.
// LevelTrace and LevelFatal extend slog's levels; no ReplaceAttr is offered,
// so redaction and reserved fields cannot be bypassed.
//
// Redaction, the deny list, the 16 KiB bound, the identity (source, channel,
// seq) and the sinks are the engine's, so no sink sees what the handler saw.
// Nothing here does file or network I/O: Handle builds a cssa.Record and
// calls Emit, which never blocks beyond its admission check (row L4). The
// package starts nothing at import (row X1).
package logs
