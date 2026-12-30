package vector

// 0057 D7, Phase 3, pass 5 (row W21): an embedding provider may answer an error with its input, so its body is in
// no log record and no error.

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/util"
)

func TestEmbedErrorBodyNeverLoggedOrReturned(t *testing.T) {
	const secret = "zzechosecret"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(append([]byte("bad request: "), body...))
	}))
	defer srv.Close()
	var logs strings.Builder
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: util.LevelTrace})))
	defer slog.SetDefault(prev)

	_, err := (&OllamaEmbedder{apiURL: srv.URL, model: "m"}).Embed(context.Background(), secret)
	if err == nil {
		t.Fatal("FAIL [W21] status 400 gave no error")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("FAIL [W21] the error holds the provider's body: %v", err)
	}
	if strings.Contains(logs.String(), secret) {
		t.Errorf("FAIL [W21] the log holds the provider's body: %s", logs.String())
	}
	if !strings.Contains(err.Error(), "status 400") || !strings.Contains(logs.String(), "status=400") ||
		!strings.Contains(logs.String(), "body_bytes=") {
		t.Errorf("FAIL [W21] status and body size are not reported: %v / %s", err, logs.String())
	}
}

// TestNoEmbedderNoMemo is S14: with no embedder nothing is embedded, memoized or recorded.
func TestNoEmbedderNoMemo(t *testing.T) {
	e := NewTestEngine(nil, 4)
	if _, err := e.QueryVector(context.Background(), "q"); err == nil {
		t.Error("FAIL [S14] no embedder gave a vector")
	}
	if _, ok := e.MemoVector("q"); ok {
		t.Error("FAIL [S14] the memo holds a vector with no embedder")
	}
	if e.QueryEmbedFailed("q") {
		t.Error("FAIL [S14] with no embedder a failed embed was recorded")
	}
}
