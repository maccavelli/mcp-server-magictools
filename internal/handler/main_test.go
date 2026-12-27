package handler

import (
	"fmt"
	"os"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/configtest"
)

// TestMain isolates the whole test binary from the operator's real
// configuration and data, and fails the run if a test reaches them anyway.
// TestHandlerCoverageSafe calls config.New("1.0", ""), which read the
// machine's real config.yaml, or wrote the default template there, before
// this existed (0056-PLAN deviation 16).
func TestMain(m *testing.M) {
	guard, err := configtest.Isolate()
	if err != nil {
		fmt.Fprintf(os.Stderr, "TestMain: %v\n", err)
		os.Exit(1)
	}
	os.Exit(guard.Finish(m.Run()))
}
