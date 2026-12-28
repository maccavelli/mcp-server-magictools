package handler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"syscall"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

// netTimeout is a net-style error that reports a timeout.
type netTimeout struct{}

func (netTimeout) Error() string { return "awaiting response headers" }
func (netTimeout) Timeout() bool { return true }

// TestRecordToolErrorLabels pins the label RecordToolError stores for each row of the classifier's table (0057
// D38): the dispatch-failure task runs on a real store, the metrics are flushed, and the tool's intelligence record
// is read back. The rows are intelligence's TestClassifyErrorTable rows; the labels are written out here so a
// changed label fails this test as well as that one.
func TestRecordToolErrorLabels(t *testing.T) {
	h, store, _, tmpDir := newTestHandler(t)
	defer os.RemoveAll(tmpDir)
	defer store.Close()

	const u = "http://127.0.0.1:9/mcp"
	rows := []struct {
		err  error
		want string
	}{
		{errors.New("context deadline exceeded"), "TIMEOUT"},
		{errors.New("validation failed: missing properties"), "SCHEMA_MISMATCH"},
		{errors.New("connection refused"), "SERVER_UNAVAILABLE"},
		{errors.New("broken pipe"), "SERVER_UNAVAILABLE"},
		{errors.New("something else"), "TOOL_ERROR"},
		{errors.New("input does not match schema"), "SCHEMA_MISMATCH"},
		{errors.New("response too large for the window"), "CONTEXT_OVERFLOW"},
		{errors.New("payload exceeds limit of 1 MiB"), "CONTEXT_OVERFLOW"},
		{errors.New("write: epipe"), "SERVER_UNAVAILABLE"},
		{errors.New("unexpected EOF"), "SERVER_UNAVAILABLE"},
		{errors.New("read tcp: i/o timeout"), "TIMEOUT"},
		{errors.New("could not parse the request or any part thereof"), "TOOL_ERROR"},
		{errors.New("no account named geoffrey"), "TOOL_ERROR"},
		{errors.New("tool set_timeout_policy rejected the value"), "TOOL_ERROR"},
		{errors.New("the timeoutMs argument must be positive"), "TOOL_ERROR"},
		{fmt.Errorf("dispatch: %w", context.DeadlineExceeded), "TIMEOUT"},
		{io.EOF, "SERVER_UNAVAILABLE"},
		{fmt.Errorf("call: %w", syscall.ECONNREFUSED), "SERVER_UNAVAILABLE"},
		{&url.Error{Op: "Post", URL: u, Err: errors.New("dial failed")}, "SERVER_UNAVAILABLE"},
		{&url.Error{Op: "Post", URL: u, Err: netTimeout{}}, "TIMEOUT"},
		{&jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "invalid params"}, "SCHEMA_MISMATCH"},
		{&jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "handler failed"}, "TOOL_ERROR"},
	}

	urn := func(i int) string { return fmt.Sprintf("labels:row_%02d", i) }
	for i, r := range rows {
		h.dispatchFailurePersist(urn(i), 1, r.err)()
	}
	store.FlushMetrics()
	for i, r := range rows {
		intel, err := store.GetIntelligence(urn(i))
		if err != nil {
			t.Errorf("row %d (%q): no intelligence record after the flush: %v", i, r.err, err)
			continue
		}
		if got := intel.Metrics.LastErrorClass; got != r.want {
			t.Errorf("row %d (%q): RecordToolError label = %q, want %q", i, r.err, got, r.want)
		}
	}
}
