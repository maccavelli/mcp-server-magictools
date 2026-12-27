package proctable

import (
	"fmt"
	"os"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/configtest"
)

// TestMain isolates the whole test binary from the operator's real
// configuration, data and cache, and fails the run if a test reaches them
// anyway: it imports internal/client, so its tests can resolve the real locations
// (internal/configtest, TestEveryReachingPackageIsolates; 0056-PLAN
// deviation 16, pass 5).
//
// The helper child (startHelper, table_test.go) re-executes this binary and
// leaves through os.Exit, so Finish never runs there and its temporary
// directory would leak; it is recognised by the helperEnv marker the parent
// sets, and runs unisolated: it reads and signals nothing but its own process
// (pass 6).
func TestMain(m *testing.M) {
	if os.Getenv(helperEnv) != "" {
		os.Exit(m.Run())
	}
	guard, err := configtest.Isolate()
	if err != nil {
		fmt.Fprintf(os.Stderr, "TestMain: %v\n", err)
		os.Exit(1)
	}
	os.Exit(guard.Finish(m.Run()))
}
