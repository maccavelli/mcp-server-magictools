package handler

import (
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/db"
)

// ResolveTimeout computes the execution timeout for a proxy call: the tool's
// configured timeout_secs when set, otherwise the 120 s default.
func ResolveTimeout(toolRecord *db.ToolRecord) time.Duration {
	timeout := 120 * time.Second

	if toolRecord != nil && toolRecord.TimeoutSecs > 0 {
		timeout = time.Duration(toolRecord.TimeoutSecs) * time.Second
	}

	return timeout
}
