package client

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestCallProxyResultIsCallerOwned pins the ownership contract of WarmRegistry.CallProxy.
// After CallProxy returns, the caller owns the result and the arguments map.
// The test is meaningful only under -race.
func TestCallProxyResultIsCallerOwned(t *testing.T) {
	tmpDir := t.TempDir()
	store, err := db.NewStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	var clientSession, serverSession interface{ Close() error }
	defer func() {
		if clientSession != nil {
			if closeErr := clientSession.Close(); closeErr != nil {
				t.Error(closeErr)
			}
		}
		if serverSession != nil {
			if closeErr := serverSession.Close(); closeErr != nil {
				t.Error(closeErr)
			}
		}
		if closeErr := store.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	}()

	registry := NewWarmRegistry(tmpDir, store, &config.Config{})

	const serverName = "ownership"
	const toolName = "echo"
	text := strings.Repeat("x", 32<<10)
	downstream := mcp.NewServer(&mcp.Implementation{Name: "ownership-downstream", Version: "0"}, nil)
	downstream.AddTool(&mcp.Tool{
		Name:        toolName,
		InputSchema: map[string]any{"type": "object"},
	}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text + "-a"},
				&mcp.TextContent{Text: text + "-b"},
			},
			StructuredContent: map[string]any{"k": text},
			Meta:              mcp.Meta{"m": "n"},
		}, nil
	})

	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	connectedServer, err := downstream.Connect(t.Context(), serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	serverSession = connectedServer
	connectedClient, err := mcp.NewClient(&mcp.Implementation{Name: "ownership-client", Version: "0"}, nil).Connect(t.Context(), clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	clientSession = connectedClient
	registry.Servers[serverName] = &SubServer{
		Name:    serverName,
		Status:  StatusReady,
		Session: connectedClient,
	}

	for i := range 25 {
		args := map[string]any{"q": "x"}
		res, callErr := registry.CallProxy(t.Context(), serverName, toolName, args, 5*time.Second)
		if callErr != nil {
			t.Fatal(callErr)
		}
		for _, block := range res.Content {
			if textBlock, ok := block.(*mcp.TextContent); ok {
				textBlock.Text = "caller-owned"
			}
		}
		res.Content = []mcp.Content{&mcp.TextContent{Text: "replaced"}}
		if res.Meta != nil {
			res.Meta["mutated"] = true
			delete(res.Meta, "m")
		}
		res.Meta = mcp.Meta{"caller": "owned"}
		if structured, ok := res.StructuredContent.(map[string]any); ok {
			structured["mutated"] = true
			delete(structured, "k")
		}
		res.StructuredContent = map[string]any{"caller": "owned"}
		args["added"] = i
		delete(args, "q")
	}
}
