package client

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// connectedClientSession returns a real client session connected over the SDK's in-memory transports to an
// in-memory server, for fixtures that need a live, closable *mcp.ClientSession. A zero-value &mcp.ClientSession{}
// is not one: its Close dereferences the unset connection, a hardware fault that can kill the test binary on Windows
// hosts with AVX-512 or AMX (golang/go#81238;
// docs/decisions/0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md, Amendment 1, rows W9 to W12a).
// Both ends are closed at cleanup; a session the code under test already closed is closed again harmlessly.
func connectedClientSession(t *testing.T) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	server := mcp.NewServer(&mcp.Implementation{Name: "fixture-server", Version: "0"}, nil)
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("fixture server connect: %v", err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "fixture-client", Version: "0"}, nil).Connect(ctx, clientTransport, nil)
	if err != nil {
		_ = serverSession.Close()
		t.Fatalf("fixture client connect: %v", err)
	}
	t.Cleanup(func() {
		_ = session.Close()
		_ = serverSession.Close()
	})
	return session
}
