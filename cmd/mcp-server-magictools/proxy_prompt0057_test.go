package main

// 0057 D7, Phase 3, pass 5 (rows W22, W23): the stdio bridge of service mode logs what the service answers when it
// cannot relay it, and an answer can echo the caller's arguments, the user prompt among them.

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestProxyUnparsedResponseNeverLogsPrompt(t *testing.T) {
	logs := &bytes.Buffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, nil)))
	defer slog.SetDefault(prev)

	truncated := []byte(`{"id":1,"result":{"your_arguments":{"user_prompt":"zzbridgeprompt"`)
	if err := OutboundFilter(truncated, NewProxyLedger()); err == nil {
		t.Fatal("FAIL [W22] a truncated frame gave no error")
	}
	if !strings.Contains(logs.String(), "outbound filter unmarshal failed") {
		t.Fatal("FAIL [W22] no record of the unparsed frame")
	}
	if strings.Contains(logs.String(), "zzbridgeprompt") {
		t.Errorf("FAIL [W22] the log holds the prompt: %s", logs.String())
	}
	logs.Reset()
	if err := OutboundFilter([]byte(`{"id":1,"result":"plain`), NewProxyLedger()); err == nil ||
		!strings.Contains(logs.String(), "plain") {
		t.Errorf("FAIL [W22] a frame with no prompt lost its prefix: %v %s", err, logs.String())
	}
}

func TestProxyErrorStatusNeverReturnsPrompt(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`bad request: {"user_prompt":"zzbridgeprompt"}`))
	}))
	defer srv.Close()
	p := &stdioProxy{serviceURL: srv.URL, client: srv.Client(), ledger: NewProxyLedger(),
		bufferPool: &sync.Pool{New: func() any { return &bytes.Buffer{} }}}
	err := p.relay(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call"}`), 0)
	if err == nil || !strings.Contains(err.Error(), "HTTP 400") {
		t.Fatalf("FAIL [W23] relay: %v", err)
	}
	if strings.Contains(err.Error(), "zzbridgeprompt") {
		t.Errorf("FAIL [W23] the relay error, which is logged, holds the prompt: %v", err)
	}
}
