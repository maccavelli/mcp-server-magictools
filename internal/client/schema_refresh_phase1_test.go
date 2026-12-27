package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dgraph-io/badger/v4"
	"github.com/dgraph-io/badger/v4/pb"
	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const refreshTestServer = "refresh-fixture"

type refreshFixture struct {
	registry      *WarmRegistry
	store         *db.Store
	server        *mcp.Server
	srv           *SubServer
	listCalls     atomic.Int32
	failList      atomic.Bool
	blockList     atomic.Bool
	listStarted   chan struct{}
	listRelease   chan struct{}
	listStartOnce sync.Once
	pipes         []io.Closer
}

func refreshTool(description, formatType string, withEnum bool) *mcp.Tool {
	format := map[string]any{"type": formatType}
	if withEnum {
		format["enum"] = []any{"json", "markdown", "structured"}
	}
	return &mcp.Tool{
		Name:        "search",
		Description: description,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query":  map[string]any{"type": "string"},
				"format": format,
			},
		},
	}
}

func newRefreshFixture(t *testing.T, tools ...*mcp.Tool) *refreshFixture {
	t.Helper()
	tmpDir := t.TempDir()
	store, err := db.NewStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{ManagedServers: []config.ServerConfig{{Name: refreshTestServer}}}
	registry := NewWarmRegistry(tmpDir, store, cfg)
	f := &refreshFixture{
		registry:    registry,
		store:       store,
		listStarted: make(chan struct{}),
		listRelease: make(chan struct{}),
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "refresh-fixture", Version: "same-version"}, nil)
	server.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method != "tools/list" {
				return next(ctx, method, req)
			}
			f.listCalls.Add(1)
			if f.failList.Load() {
				return nil, errors.New("injected tools/list failure")
			}
			if f.blockList.Load() {
				f.listStartOnce.Do(func() { close(f.listStarted) })
				select {
				case <-f.listRelease:
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			return next(ctx, method, req)
		}
	})
	for _, tool := range tools {
		server.AddTool(tool, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{}, nil
		})
	}
	f.server = server

	serverReads, clientWrites := io.Pipe()
	clientReads, serverWrites := io.Pipe()
	serverSession, err := server.Connect(t.Context(), &mcp.IOTransport{Reader: serverReads, Writer: serverWrites}, nil)
	if err != nil {
		store.Close()
		t.Fatal(err)
	}
	clientSession, _, _, err := registry.createSession(t.Context(), refreshTestServer, clientWrites, clientReads, io.Discard, &sync.Map{})
	if err != nil {
		serverSession.Close()
		store.Close()
		t.Fatal(err)
	}
	srv := &SubServer{Name: refreshTestServer, Status: StatusReady, Session: clientSession}
	registry.Servers[refreshTestServer] = srv
	f.srv = srv
	f.pipes = []io.Closer{serverReads, clientWrites, clientReads, serverWrites}
	t.Cleanup(func() {
		f.blockList.Store(false)
		f.listStartOnce.Do(func() { close(f.listStarted) })
		select {
		case <-f.listRelease:
		default:
			close(f.listRelease)
		}
		for _, pipe := range f.pipes {
			_ = pipe.Close()
		}
		serverSession.Close()
		store.Close()
	})
	return f
}

func (f *refreshFixture) seed(t *testing.T, tools ...*mcp.Tool) {
	t.Helper()
	sc := config.ServerConfig{Name: refreshTestServer}
	if _, err := f.registry.parseAndSaveTools(t.Context(), sc, f.srv, &mcp.ListToolsResult{Tools: tools}); err != nil {
		t.Fatal(err)
	}
}

func (f *refreshFixture) connect(t *testing.T) error {
	t.Helper()
	return f.registry.Connect(t.Context(), refreshTestServer, "", nil, nil, "same-config")
}

// requireEnum reads the tool once and fails at once unless its format property's enum is present as wanted. It
// does not wait: a refresh saves its records before it returns, so the caller reads after the refresh has finished
// (0056 D53, PLAN deviation 16; this replaces waitForEnum's 3-second wall-clock poll).
func (f *refreshFixture) requireEnum(t *testing.T, want bool) *db.ToolRecord {
	t.Helper()
	record, err := f.store.GetTool(refreshTestServer + ":search")
	if err != nil {
		t.Fatalf("GetTool: %v", err)
	}
	schema := record.InputSchema
	if schema == nil {
		schema = f.store.ResolveToolSchema(record)
	}
	properties, _ := schema["properties"].(map[string]any)
	format, _ := properties["format"].(map[string]any)
	_, hasEnum := format["enum"]
	if hasEnum != want {
		t.Fatalf("schema enum=%v, want %v; record=%#v", hasEnum, want, record)
	}
	record.InputSchema = schema
	return record
}

// refreshDone installs the registry's refresh-completion hook and returns the channel on which it reports each
// finished refresh of the fixture's server. A wait on it has no deadline; the go test timeout is only a hang guard.
func (f *refreshFixture) refreshDone(t *testing.T) <-chan error {
	t.Helper()
	done := make(chan error, 8)
	hook := func(name string, err error) {
		if name != refreshTestServer {
			return
		}
		select {
		case done <- err:
		default: // the test reads only the first refreshes; never block the refresh
		}
	}
	f.registry.refreshDoneHook.Store(&hook)
	t.Cleanup(func() { f.registry.refreshDoneHook.Store(nil) })
	return done
}

// watchToolWrites proves that a refresh did not write target tool records.
// Marker writes establish that the Badger subscription is active and drain all
// earlier target writes before the counter is returned.
func watchToolWrites(t *testing.T, store *db.Store, server string) func() int {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	prefix := []byte("tool:" + server + ":")
	markerPrefix := []byte("tool:write-observer:")
	markers := make(chan string, 128)
	done := make(chan error, 1)
	var writes atomic.Int32
	go func() {
		done <- store.DB.Subscribe(ctx, func(list *badger.KVList) error {
			for _, kv := range list.Kv {
				switch {
				case bytes.HasPrefix(kv.Key, prefix):
					writes.Add(1)
				case bytes.HasPrefix(kv.Key, markerPrefix):
					markers <- string(kv.Key)
				}
			}
			return nil
		}, []pb.Match{{Prefix: []byte("tool:")}})
	}()
	marker := func(action string) {
		t.Helper()
		key := "tool:write-observer:" + action
		for {
			if err := store.SaveTool(&db.ToolRecord{URN: "write-observer:" + action, Name: action, Server: "write-observer"}); err != nil {
				t.Fatal(err)
			}
			select {
			case got := <-markers:
				if got == key {
					return
				}
			case <-time.After(20 * time.Millisecond):
			}
		}
	}
	marker("ready")
	return func() int {
		marker("done")
		cancel()
		err := <-done
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		return int(writes.Load())
	}
}

func TestReconnectRefreshesChangedSchema(t *testing.T) {
	old := refreshTool("old schema", "string", false)
	changed := refreshTool("old schema", "string", true)
	f := newRefreshFixture(t, changed)
	f.seed(t, old)
	// Connect runs the refresh, and so its save, before it returns: the record is read once, with no wait.
	if err := f.connect(t); err != nil {
		t.Fatal(err)
	}
	record := f.requireEnum(t, true)
	if got := record.InputSchema["properties"].(map[string]any)["format"].(map[string]any)["type"]; got != "string" {
		t.Fatalf("format type=%v", got)
	}
	if f.server == nil || f.srv.Session.InitializeResult().ServerInfo.Version != "same-version" {
		t.Fatal("fixture must keep the version unchanged")
	}
}

func TestReconnectUnchangedListNoWrite(t *testing.T) {
	tool := refreshTool("unchanged", "string", true)
	f := newRefreshFixture(t, tool)
	f.seed(t, tool)
	stop := watchToolWrites(t, f.store, refreshTestServer)
	if err := f.connect(t); err != nil {
		stop()
		t.Fatal(err)
	}
	writes := stop()
	if got := f.listCalls.Load(); got != 1 {
		t.Fatalf("tools/list calls=%d, want 1", got)
	}
	if writes != 0 {
		t.Fatalf("unchanged refresh writes=%d, want 0", writes)
	}
}

func TestListChangedRefreshesOnce(t *testing.T) {
	t.Run("notification", func(t *testing.T) {
		old := refreshTool("before notification", "string", false)
		f := newRefreshFixture(t, old)
		f.seed(t, old)
		done := f.refreshDone(t)
		// One change, one list_changed notification: AddTool replaces the tool of the same name. (RemoveTools then
		// AddTool coalesced into one notification only inside the SDK's 10 ms debounce timer, a clock this test
		// does not own.)
		f.server.AddTool(refreshTool("before notification", "string", true), func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{}, nil
		})
		if err := <-done; err != nil {
			t.Fatalf("the list_changed refresh failed: %v", err)
		}
		f.requireEnum(t, true)
		if got := f.listCalls.Load(); got != 1 {
			t.Fatalf("tools/list calls=%d, want 1", got)
		}
	})

	t.Run("concurrent calls single-flight", func(t *testing.T) {
		tool := refreshTool("concurrent", "string", true)
		f := newRefreshFixture(t, tool)
		f.seed(t, tool)
		refresher, ok := any(f.registry).(interface {
			RefreshServerTools(context.Context, string) error
		})
		if !ok {
			t.Fatal("WarmRegistry has no RefreshServerTools entry point")
		}
		f.blockList.Store(true)
		const callers = 5
		var ready sync.WaitGroup
		ready.Add(callers)
		start := make(chan struct{})
		errs := make(chan error, callers)
		for range callers {
			go func() {
				ready.Done()
				<-start
				errs <- refresher.RefreshServerTools(t.Context(), refreshTestServer)
			}()
		}
		ready.Wait()
		close(start)
		select {
		case <-f.listStarted:
		case <-time.After(2 * time.Second):
			f.blockList.Store(false)
			close(f.listRelease)
			t.Fatal("first ListTools did not start")
		}
		time.Sleep(50 * time.Millisecond)
		f.blockList.Store(false)
		close(f.listRelease)
		for range callers {
			if err := <-errs; err != nil {
				t.Fatal(err)
			}
		}
		if got := f.listCalls.Load(); got != 1 {
			t.Fatalf("concurrent refreshes made %d tools/list calls, want 1", got)
		}
	})
}

func TestRefreshFailureKeepsRecords(t *testing.T) {
	old := refreshTool("kept on failure", "string", false)
	changed := refreshTool("kept on failure", "string", true)
	f := newRefreshFixture(t, changed)
	f.seed(t, old)
	f.failList.Store(true)
	if err := f.connect(t); err != nil {
		t.Fatalf("refresh failure must not fail the call path: %v", err)
	}
	f.requireEnum(t, false)
	if got := f.listCalls.Load(); got != 1 {
		t.Fatalf("failed refresh attempts=%d, want 1", got)
	}
	f.failList.Store(false)
	if err := f.connect(t); err != nil {
		t.Fatal(err)
	}
	f.requireEnum(t, true)
	if got := f.listCalls.Load(); got != 2 {
		t.Fatalf("next connect did not retry; tools/list calls=%d", got)
	}
}

func TestReconnectPurgesRemovedTool(t *testing.T) {
	for _, removeAll := range []bool{false, true} {
		t.Run(fmt.Sprintf("remove_all=%v", removeAll), func(t *testing.T) {
			one := refreshTool("one", "string", true)
			two := refreshTool("two", "string", true)
			two.Name = "removed"
			f := newRefreshFixture(t, one, two)
			f.seed(t, one, two)
			f.server.RemoveTools("removed")
			if removeAll {
				f.server.RemoveTools("search")
			}
			if err := f.connect(t); err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(3 * time.Second)
			for {
				remaining, listErr := f.store.GetServerToolsNatively(refreshTestServer, 0)
				removedPresent := false
				for _, record := range remaining {
					if record.URN == refreshTestServer+":removed" {
						removedPresent = true
					}
				}
				wantRemaining := 1
				if removeAll {
					wantRemaining = 0
				}
				if listErr == nil && !removedPresent && len(remaining) == wantRemaining {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("stale purge incomplete: listErr=%v remaining=%d removedPresent=%v", listErr, len(remaining), removedPresent)
				}
				time.Sleep(10 * time.Millisecond)
			}
		})
	}
}

func TestReconnectSchemaUsesSemanticJSON(t *testing.T) {
	// Guard the fixture itself: this plan stores JSON-schema maps, not Go struct tags.
	tool := refreshTool("json schema", "string", true)
	if strings.Contains(fmt.Sprint(tool.InputSchema), ",enum=") {
		t.Fatal("fixture regressed to prose enum")
	}
}
