package client

import (
	"fmt"
	"os"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/configtest"
)

// TestMain isolates the whole test binary from the operator's real
// configuration, data and cache, and fails the run if a test reaches them
// anyway. Before this existed, the tests that start sub-servers wrote their
// stderr logs (spawnProcess, lifecycle.go) and the debug log
// (config.DefaultLogPath) into the real cache directory on every platform
// (0056-PLAN deviation 16, pass 4).
func TestMain(m *testing.M) {
	guard, err := configtest.Isolate()
	if err != nil {
		fmt.Fprintf(os.Stderr, "TestMain: %v\n", err)
		os.Exit(1)
	}
	os.Exit(guard.Finish(m.Run()))
}
