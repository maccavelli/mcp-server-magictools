package vector

import (
	"fmt"
	"os"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/configtest"
)

// TestMain isolates the whole test binary from the operator's real
// configuration and data, and fails the run if a test reaches them anyway.
// TestInitGlobalEngineExtra and TestEmbeddersExtra call config.New("", ""),
// which read the machine's real config.yaml before this existed: a real config
// with vectors on and no embedding provider failed TestInitGlobalEngineExtra
// (0056-PLAN deviation 16).
func TestMain(m *testing.M) {
	guard, err := configtest.Isolate()
	if err != nil {
		fmt.Fprintf(os.Stderr, "TestMain: %v\n", err)
		os.Exit(1)
	}
	os.Exit(guard.Finish(m.Run()))
}
