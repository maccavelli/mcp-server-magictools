package logging

import (
	"fmt"
	"os"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/configtest"
)

// TestMain isolates the whole test binary from the operator's real
// configuration, data and cache, and fails the run if a test reaches them
// anyway: it imports internal/config and opens the debug log at
// config.DefaultLogPath when given no path, so its tests can resolve the real
// locations (internal/configtest, TestEveryReachingPackageIsolates; 0056-PLAN
// deviation 16, pass 5).
func TestMain(m *testing.M) {
	guard, err := configtest.Isolate()
	if err != nil {
		fmt.Fprintf(os.Stderr, "TestMain: %v\n", err)
		os.Exit(1)
	}
	os.Exit(guard.Finish(m.Run()))
}
