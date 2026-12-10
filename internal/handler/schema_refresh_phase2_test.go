package handler

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/client"
	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestFirstCallAfterRespawnUsesFreshSchema is 0031 S4.
// The stored record has no format enum. The respawned process lists one.
// Arguments that pass the pre-boot record must be rejected against the fresh
// record, and the tool handler must not run.
func TestFirstCallAfterRespawnUsesFreshSchema(t *testing.T) {
	const (
		serverName = "s4respawn"
		toolName   = "search"
		urn        = serverName + ":" + toolName
	)
	oldSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"format": map[string]any{"type": "string"},
		},
	}
	freshSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"format": map[string]any{
				"type": "string",
				"enum": []any{"json", "markdown", "structured"},
			},
		},
	}

	h, store, registry, tmpDir := newTestHandler(t)
	t.Cleanup(func() {
		_ = store.Close()
		_ = os.RemoveAll(tmpDir)
	})
	h.Config.ValidateProxyCalls = true
	h.Config.ManagedServers = []config.ServerConfig{{Name: serverName}}

	var calls atomic.Int32
	clientSession := connectFreshSchemaServer(t, freshSchema, toolName, &calls)

	standIn := &client.SubServer{
		Name:            serverName,
		Status:          client.StatusOffline,
		ReadyChan:       make(chan struct{}),
		PendingRequests: &sync.Map{},
	}
	standIn.ActorStartedOnce.Do(func() {})
	setSubServerMailbox(t, standIn)
	registry.Servers[serverName] = standIn

	booted := make(chan struct{})
	go func() {
		if !recvSubServerMailbox(standIn, 5*time.Second) {
			return
		}
		// A real spawn is slower than a millisecond. bootLatency is that wait,
		// so the pipeline's >0 branch is the one under test.
		time.Sleep(15 * time.Millisecond)
		standIn.Session = clientSession
		standIn.Status = client.StatusHealthy
		close(standIn.ReadyChan)
		close(booted)
	}()

	if err := store.SaveSchema("s4-old-schema", oldSchema); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveTool(&db.ToolRecord{
		URN:         urn,
		Name:        toolName,
		Server:      serverName,
		SchemaHash:  "s4-old-schema",
		InputSchema: oldSchema,
	}); err != nil {
		t.Fatal(err)
	}

	req := &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{
			Name:      "call_proxy",
			Arguments: json.RawMessage(`{"urn":"s4respawn:search","arguments":{"format":"prose"}}`),
		},
	}
	res, err := h.CallProxy(context.Background(), req)
	select {
	case <-booted:
	case <-time.After(5 * time.Second):
		t.Fatal("lazy boot did not finish")
	}

	saved, getErr := store.GetTool(urn)
	if getErr != nil {
		t.Fatal(getErr)
	}
	if saved.InputSchema == nil {
		saved.InputSchema = store.ResolveToolSchema(saved)
	}
	if !schemaHasFormatEnum(saved.InputSchema) {
		t.Fatalf("refresh did not store the fresh schema: %#v", saved.InputSchema)
	}

	text := ""
	if res != nil && len(res.Content) > 0 {
		if tc, ok := res.Content[0].(*mcp.TextContent); ok {
			text = tc.Text
		}
	}
	if err != nil || res == nil || !res.IsError || !strings.Contains(text, "[VALIDATION_ERROR]") || calls.Load() != 0 {
		t.Fatalf("first call after respawn used the pre-boot record: calls=%d err=%v isError=%v text=%q",
			calls.Load(), err, res != nil && res.IsError, text)
	}
}

func connectFreshSchemaServer(t *testing.T, schema map[string]any, toolName string, calls *atomic.Int32) *mcp.ClientSession {
	t.Helper()
	downstream := mcp.NewServer(&mcp.Implementation{Name: "s4-downstream", Version: "same-version"}, nil)
	downstream.AddTool(&mcp.Tool{Name: toolName, InputSchema: schema},
		func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			calls.Add(1)
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "dispatched"}},
			}, nil
		})
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	serverSession, err := downstream.Connect(t.Context(), serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	clientSession, err := mcp.NewClient(&mcp.Implementation{Name: "s4-client", Version: "0"}, nil).Connect(t.Context(), clientTransport, nil)
	if err != nil {
		_ = serverSession.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = clientSession.Close()
		_ = serverSession.Close()
	})
	return clientSession
}

func setSubServerMailbox(t *testing.T, s *client.SubServer) {
	t.Helper()
	field := reflect.ValueOf(s).Elem().FieldByName("Mailbox")
	if !field.CanSet() {
		t.Fatal("Mailbox is not settable")
	}
	field.Set(reflect.MakeChan(field.Type(), 8))
}

func recvSubServerMailbox(s *client.SubServer, timeout time.Duration) bool {
	field := reflect.ValueOf(s).Elem().FieldByName("Mailbox")
	chosen, _, ok := reflect.Select([]reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: field},
		{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(time.After(timeout))},
	})
	return chosen == 0 && ok
}

func schemaHasFormatEnum(schema map[string]any) bool {
	properties, _ := schema["properties"].(map[string]any)
	format, _ := properties["format"].(map[string]any)
	enum, ok := format["enum"].([]any)
	return ok && len(enum) > 0
}
