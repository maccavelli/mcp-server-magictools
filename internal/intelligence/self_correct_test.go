package intelligence

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"syscall"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/db"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

func TestExtractPRFTerms(t *testing.T) {
	topHits := []*db.ToolRecord{
		{
			URN:                    "server:tool1",
			Description:            "Search the internet using DuckDuckGo.",
			HighlightedDescription: "Search the <mark>internet</mark> using DuckDuckGo.",
		},
	}

	terms := ExtractPRFTerms(topHits, "search web", 5)
	if len(terms) == 0 {
		t.Fatal("expected PRF terms")
	}

	// Check that common words are filtered and new words like "internet" or "duckduckgo" are found
	found := false
	for _, term := range terms {
		if term == "internet" || term == "duckduckgo" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected 'internet' or 'duckduckgo' in PRF terms, got %v", terms)
	}
}

// TestExtractPRFTermsTieOrder: equal-frequency terms come out by term ascending, the same on every call (0057 D29).
// Twenty terms of frequency one and two of frequency two: the two come first, then the first three of the rest in
// alphabetical order. A frequency-only unstable sort over map order does not give this on every call.
func TestExtractPRFTermsTieOrder(t *testing.T) {
	tokens := []string{"tango", "sierra", "romeo", "quebec", "papaa", "oscar", "novem", "mikes", "limas", "kilos",
		"juliet", "india", "hotel", "golfs", "foxtrot", "echoes", "delta", "charlie", "bravo", "alpha"}
	hit := &db.ToolRecord{URN: "server:tool1", LexicalTokens: tokens, SyntheticIntents: []string{"zulus yankee yankee zulus"}}
	want := []string{"yankee", "zulus", "alpha", "bravo", "charlie"}
	for i := range 100 {
		got := ExtractPRFTerms([]*db.ToolRecord{hit}, "query", 5)
		if !slices.Equal(got, want) {
			t.Fatalf("call %d: ExtractPRFTerms = %v, want %v", i, got, want)
		}
	}
}

func TestExtractPRFTermsSyntheticIntents(t *testing.T) {
	topHits := []*db.ToolRecord{
		{
			URN:              "server:tool1",
			Description:      "Generic tool.",
			SyntheticIntents: []string{"duckduckgo internet search engine"},
		},
	}
	terms := ExtractPRFTerms(topHits, "search web", 5)
	found := false
	for _, term := range terms {
		if term == "duckduckgo" || term == "internet" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected synthetic intent terms in PRF, got %v", terms)
	}
}

func TestComputeResultOverlap(t *testing.T) {
	setA := []*db.ToolRecord{{URN: "A"}, {URN: "B"}}
	setB := []*db.ToolRecord{{URN: "B"}, {URN: "C"}}

	overlap := ComputeResultOverlap(setA, setB)
	if overlap != 0.5 {
		t.Errorf("expected 0.5 overlap, got %f", overlap)
	}

	overlap = ComputeResultOverlap(setA, setA)
	if overlap != 1.0 {
		t.Errorf("expected 1.0 overlap, got %f", overlap)
	}
}

// wrapErr carries a message that names one class and wraps an error of another, so a test can tell which of the
// two the classifier read first (0057 D38).
type wrapErr struct {
	msg string
	err error
}

func (w wrapErr) Error() string { return w.msg }
func (w wrapErr) Unwrap() error { return w.err }

// timeoutErr is a net-style error that reports a timeout.
type timeoutErr struct{}

func (timeoutErr) Error() string { return "awaiting response headers" }
func (timeoutErr) Timeout() bool { return true }

const testURL = "http://127.0.0.1:9/mcp"

// classifyRows is the table of messages and typed errors and the class each gets (0057 D38, D8). The former
// TestClassifyError's five rows are its first five.
var classifyRows = []struct {
	name string
	err  error
	want string
}{
	{"deadline phrase", errors.New("context deadline exceeded"), "TIMEOUT"},
	{"missing properties", errors.New("validation failed: missing properties"), "SCHEMA_MISMATCH"},
	{"connection refused phrase", errors.New("connection refused"), "SERVER_UNAVAILABLE"},
	{"broken pipe", errors.New("broken pipe"), "SERVER_UNAVAILABLE"},
	{"unclassified message", errors.New("something else"), "TOOL_ERROR"},
	{"does not match schema", errors.New("input does not match schema"), "SCHEMA_MISMATCH"},
	{"too large", errors.New("response too large for the window"), "CONTEXT_OVERFLOW"},
	{"exceeds limit", errors.New("payload exceeds limit of 1 MiB"), "CONTEXT_OVERFLOW"},
	{"epipe", errors.New("write: epipe"), "SERVER_UNAVAILABLE"},
	{"unexpected EOF word", errors.New("unexpected EOF"), "SERVER_UNAVAILABLE"},
	{"i/o timeout word", errors.New("read tcp: i/o timeout"), "TIMEOUT"},
	{"thereof is not EOF", errors.New("could not parse the request or any part thereof"), "TOOL_ERROR"},
	{"geoffrey is not EOF", errors.New("no account named geoffrey"), "TOOL_ERROR"},
	{"tool name holding timeout", errors.New("tool set_timeout_policy rejected the value"), "TOOL_ERROR"},
	{"argument name holding timeout", errors.New("the timeoutMs argument must be positive"), "TOOL_ERROR"},
	{"wrapped context.DeadlineExceeded", fmt.Errorf("dispatch: %w", context.DeadlineExceeded), "TIMEOUT"},
	{"io.EOF", io.EOF, "SERVER_UNAVAILABLE"},
	{"wrapped syscall.ECONNREFUSED", fmt.Errorf("call: %w", syscall.ECONNREFUSED), "SERVER_UNAVAILABLE"},
	{"url.Error transport failure", &url.Error{Op: "Post", URL: testURL, Err: errors.New("dial failed")}, "SERVER_UNAVAILABLE"},
	{"url.Error timeout", &url.Error{Op: "Post", URL: testURL, Err: timeoutErr{}}, "TIMEOUT"},
	{"jsonrpc invalid params", &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "invalid params"}, "SCHEMA_MISMATCH"},
	{"jsonrpc other code falls to the message", &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "handler failed"}, "TOOL_ERROR"},
}

// TestClassifyErrorTable pins every row's class (0057 D38; the former TestClassifyError moved here).
func TestClassifyErrorTable(t *testing.T) {
	for _, tt := range classifyRows {
		if got := ClassifyError(tt.err); got != tt.want {
			t.Errorf("%s: ClassifyError(%q) = %s, want %s", tt.name, tt.err, got, tt.want)
		}
	}
	if got := ClassifyError(nil); got != "" {
		t.Errorf("ClassifyError(nil) = %q, want no class", got)
	}
}

// TestClassifyWordBoundary: the message match is whole words. "thereof" and "geoffrey" are not EOF; a tool or
// argument name that contains "timeout" is not a timeout; the whole words still match.
func TestClassifyWordBoundary(t *testing.T) {
	for _, tt := range []struct {
		msg  string
		want string
	}{
		{"could not parse the request or any part thereof", "TOOL_ERROR"},
		{"no account named geoffrey", "TOOL_ERROR"},
		{"tool set_timeout_policy rejected the value", "TOOL_ERROR"},
		{"the timeoutMs argument must be positive", "TOOL_ERROR"},
		{"tool timeouts_total is not a counter", "TOOL_ERROR"},
		{"unexpected EOF", "SERVER_UNAVAILABLE"},
		{"read tcp: i/o timeout", "TIMEOUT"},
		{"Timeout.", "TIMEOUT"},
		{"stream closed (EOF)", "SERVER_UNAVAILABLE"},
		{"request exceeds limits", "TOOL_ERROR"},
		{"input does not match schemas", "TOOL_ERROR"},
		{"input does not match schema", "SCHEMA_MISMATCH"},
		{"payload too large_error", "TOOL_ERROR"},
		{"write: broken pipes", "TOOL_ERROR"},
		{"call set_timeout", "TOOL_ERROR"},
		{"field_missing properties", "TOOL_ERROR"},
		{"body_too large", "TOOL_ERROR"},
		{"stream got_eof", "TOOL_ERROR"},
	} {
		if got := ClassifyError(errors.New(tt.msg)); got != tt.want {
			t.Errorf("ClassifyError(%q) = %s, want %s", tt.msg, got, tt.want)
		}
	}
}

// TestClassifyTypedErrorsFirst: a typed error decides the class before its message is read. Each row's message
// names a different class from its type, so a classifier that reads the message first gets every row wrong.
func TestClassifyTypedErrorsFirst(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
		want string
	}{
		{"deadline under a schema message", wrapErr{"tool reported missing properties", context.DeadlineExceeded}, "TIMEOUT"},
		{"EOF under a timeout message", wrapErr{"tool timeout", io.EOF}, "SERVER_UNAVAILABLE"},
		{"ECONNREFUSED under an overflow message", wrapErr{"payload too large", syscall.ECONNREFUSED}, "SERVER_UNAVAILABLE"},
		{"url.Error under a schema message", &url.Error{Op: "Post", URL: testURL, Err: errors.New("reply does not match schema")}, "SERVER_UNAVAILABLE"},
		{"jsonrpc invalid params under a refused message", &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "connection refused by validator"}, "SCHEMA_MISMATCH"},
		{"wrapped jsonrpc invalid params under an overflow message", wrapErr{"reply too large", &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams}}, "SCHEMA_MISMATCH"},
	} {
		if got := ClassifyError(tt.err); got != tt.want {
			t.Errorf("%s: ClassifyError(%q) = %s, want %s", tt.name, tt.err, got, tt.want)
		}
	}
}
