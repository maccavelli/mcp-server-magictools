package handler

// 0057 Phase 3, pass 5: the prompt's embed runs beside the align call (owner ruling 2026-12-30, "Embed beside the
// search"), bounded, dropped and counted on failure; and no log holds the prompt even when the embedding provider
// echoes it. The clock decides nothing: embeds are held on channels inside synctest bubbles.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// holdPrompts makes every embed of a "prompt ..." text wait for release, then end with outcome, or wait for its
// context's end. ended receives that context's error for each held embed it cancels.
func holdPrompts(emb *countingEmbedder, release <-chan struct{}, outcome error, ended chan<- error) {
	emb.hold = func(ctx context.Context, text string) error {
		if !strings.HasPrefix(text, "prompt") {
			return nil
		}
		select {
		case <-release:
			return outcome
		case <-ctx.Done():
			ended <- ctx.Err()
			return ctx.Err()
		}
	}
}

// promptCounts are the dropped-prompt-embed counters.
type promptCounts struct{ failed, saturated int64 }

func countsSince(base promptCounts) promptCounts {
	return promptCounts{
		failed:    telemetry.LearningMetrics.PromptEmbedFailures.Load() - base.failed,
		saturated: telemetry.LearningMetrics.PromptEmbedsSaturated.Load() - base.saturated,
	}
}

func TestUserPromptEmbedNeverDelaysAlign(t *testing.T) {
	const query = "read the file contents"
	for name, outcome := range map[string]error{"embed succeeds": nil, "embed fails": errors.New("provider down")} {
		t.Run("search first, "+name, func(t *testing.T) {
			h, emb := newOneVectorHandler(t)
			synctest.Test(t, func(t *testing.T) {
				release := make(chan struct{})
				holdPrompts(emb, release, outcome, make(chan error, 1))
				base := countsSince(promptCounts{})
				done := make(chan string, 1)
				go func() {
					done <- resultText(align(t, h, map[string]any{"query": query, "server_name": "fs",
						"user_prompt": "prompt slow"}, nil, noWait))
				}()
				synctest.Wait()
				var text string
				select {
				case text = <-done:
				default:
					t.Errorf("FAIL [X1] %s: the align call waited for the prompt's embed", name)
				}
				if _, ok := vector.GlobalEngine.MemoVector("prompt slow"); ok {
					t.Errorf("FAIL [X1] %s: the prompt is memoized before its embed ended", name)
				}
				close(release)
				if text == "" {
					text = <-done
				}
				h.promptEmbeds.wg.Wait()
				if !strings.Contains(text, "fs:read_file") {
					t.Errorf("FAIL [X1] %s: the align result is %s", name, text)
				}
				_, memoized := vector.GlobalEngine.MemoVector("prompt slow")
				if memoized != (outcome == nil) {
					t.Errorf("FAIL [X2] %s: memoized = %v after the call returned", name, memoized)
				}
				want := promptCounts{}
				if outcome != nil {
					want.failed = 1
				}
				if got := countsSince(base); got != want {
					t.Errorf("FAIL [X3] %s: counted %+v, want %+v", name, got, want)
				}
				if n := h.promptEmbeds.inFlight.Load(); n != 0 {
					t.Errorf("FAIL [X2] %s: %d embeds still held after their end", name, n)
				}
			})
		})
	}
	t.Run("embed first", func(t *testing.T) {
		h, _ := newOneVectorHandler(t)
		plain := stripCorrelation(resultText(align(t, h, map[string]any{"query": query, "server_name": "fs"}, nil)))
		h, emb := newOneVectorHandler(t)
		got := stripCorrelation(resultText(align(t, h, map[string]any{"query": query, "server_name": "fs",
			"user_prompt": "prompt quick"}, nil)))
		if _, ok := vector.GlobalEngine.MemoVector("prompt quick"); !ok || got != plain {
			t.Errorf("FAIL [X4] memoized %v, result changed %v (embeds %q)", ok, got != plain, emb.seen())
		}
	})
}

// startPrompt calls alignEmbedUserPrompt inside a bubble and checks that it returned without waiting for the embed.
func startPrompt(ctx context.Context, t *testing.T, h *OrchestratorHandler, prompt string) (answered func()) {
	t.Helper()
	out := make(chan func(), 1)
	go func() { out <- h.alignEmbedUserPrompt(ctx, prompt) }()
	synctest.Wait()
	select {
	case answered = <-out:
		return answered
	default:
		t.Errorf("FAIL [X1] %q: the start waited for the embed", prompt)
		return func() {}
	}
}

func TestUserPromptEmbedCallerCancelled(t *testing.T) {
	t.Run("during the call", func(t *testing.T) {
		h, emb := newOneVectorHandler(t)
		synctest.Test(t, func(t *testing.T) {
			release, ended := make(chan struct{}), make(chan error, 16)
			holdPrompts(emb, release, nil, ended)
			base := countsSince(promptCounts{})
			ctx, cancel := context.WithCancel(context.Background())
			answered := startPrompt(ctx, t, h, "prompt cancelled")
			cancel()
			synctest.Wait()
			if len(ended) == 0 {
				t.Error("FAIL [X5] the caller cancelled and the prompt's embed was not")
			}
			close(release)
			answered()
			h.promptEmbeds.wg.Wait()
			if got := countsSince(base); got != (promptCounts{}) {
				t.Errorf("FAIL [X5] a cancelled call was counted as a drop: %+v", got)
			}
			if vector.GlobalEngine.QueryEmbedFailed("prompt cancelled") {
				t.Error("FAIL [X5] a cancelled embed was recorded as a failure")
			}
		})
	})
	t.Run("after the call returned", func(t *testing.T) {
		h, emb := newOneVectorHandler(t)
		synctest.Test(t, func(t *testing.T) {
			release, ended := make(chan struct{}), make(chan error, 16)
			holdPrompts(emb, release, nil, ended)
			ctx, cancel := context.WithCancel(context.Background())
			answered := startPrompt(ctx, t, h, "prompt detached")
			answered()
			cancel() // the server ends a request's context once it is answered
			synctest.Wait()
			if len(ended) != 0 {
				t.Error("FAIL [X6] the answered call's context ended the prompt's embed")
			}
			close(release)
			h.promptEmbeds.wg.Wait()
			if _, ok := vector.GlobalEngine.MemoVector("prompt detached"); !ok {
				t.Error("FAIL [X6] the embed that outlived its call is not in the memo")
			}
		})
	})
}

func TestUserPromptEmbedsBounded(t *testing.T) {
	h, emb := newOneVectorHandler(t)
	if _, err := vector.GlobalEngine.QueryVector(context.Background(), "prompt known"); err != nil {
		t.Fatal(err)
	}
	emb.reset()
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		holdPrompts(emb, release, nil, make(chan error, 16))
		base := countsSince(promptCounts{})
		ctx := context.Background()
		for _, p := range []string{"prompt 1", "prompt 2", "prompt 3", "prompt 4", "prompt 5"} {
			startPrompt(ctx, t, h, p)()
		}
		if n := len(emb.seen()); n != promptEmbedLimit {
			t.Errorf("FAIL [X7] %d embeds running, want the bound of %d", n, promptEmbedLimit)
		}
		if got := countsSince(base); got != (promptCounts{saturated: 1}) {
			t.Errorf("FAIL [X7] counted %+v, want one prompt dropped at the bound", got)
		}
		startPrompt(ctx, t, h, "prompt known")()
		if got := countsSince(base); got != (promptCounts{saturated: 1}) {
			t.Errorf("FAIL [X8] a memoized prompt was counted as dropped: %+v", got)
		}
		close(release)
		h.promptEmbeds.wg.Wait()
		startPrompt(ctx, t, h, "prompt 6")()
		h.promptEmbeds.wg.Wait()
		if _, ok := vector.GlobalEngine.MemoVector("prompt 6"); !ok {
			t.Error("FAIL [X7] an ended embed did not free its place")
		}
	})
}

// TestUserPromptEmbedAtServerStop is X10. A server stop closes the store while an answered call's embed may still
// run: nothing waits for it, its goroutine ends, and it is not counted as a drop. It writes nothing to the store,
// which is checked outside a bubble: badger ends the process on a write made from inside one.
func TestUserPromptEmbedAtServerStop(t *testing.T) {
	t.Run("no store write", func(t *testing.T) {
		h, _ := newOneVectorHandler(t)
		written := h.Store.DB.MaxVersion()
		h.alignEmbedUserPrompt(context.Background(), "prompt unwritten")()
		h.promptEmbeds.wg.Wait()
		if h.Store.DB.MaxVersion() != written {
			t.Error("FAIL [X10] the prompt's embed wrote to the store")
		}
	})
	t.Run("the store closes while the embed is held", func(t *testing.T) {
		h, emb := newOneVectorHandler(t)
		synctest.Test(t, func(t *testing.T) {
			release := make(chan struct{})
			holdPrompts(emb, release, nil, make(chan error, 1))
			base := countsSince(promptCounts{})
			answered := make(chan struct{})
			go func() {
				align(t, h, map[string]any{"query": "read the file contents", "server_name": "fs",
					"user_prompt": "prompt at stop"}, nil, noWait)
				close(answered)
			}()
			synctest.Wait()
			select {
			case <-answered:
			default:
				t.Error("FAIL [X10] the call is not answered while its prompt embed is held")
				close(release)
				<-answered
				h.promptEmbeds.wg.Wait()
				return
			}
			if n := h.promptEmbeds.inFlight.Load(); n != 1 {
				t.Errorf("FAIL [X10] %d embeds in flight at the stop, want 1", n)
			}
			if err := h.Store.Close(); err != nil {
				t.Errorf("FAIL [X10] the store did not close with an embed in flight: %v", err)
			}
			close(release)
			ended := make(chan struct{})
			go func() {
				h.promptEmbeds.wg.Wait()
				close(ended)
			}()
			synctest.Wait()
			select {
			case <-ended:
			default:
				t.Error("FAIL [X10] the embed's goroutine is still running after Embed returned")
				<-ended
			}
			if n := h.promptEmbeds.inFlight.Load(); n != 0 {
				t.Errorf("FAIL [X10] %d places still held", n)
			}
			if got := countsSince(base); got != (promptCounts{}) {
				t.Errorf("FAIL [X10] counted %+v, want no drop", got)
			}
		})
	})
}

// echoProvider is an Ollama endpoint that answers any input holding "zz" with status 400 and the request echoed,
// and every other input with a vector.
func echoProvider(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return
		}
		if strings.Contains(string(body), "zz") {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write(append([]byte("bad request: "), body...))
			return
		}
		vec := make([]float32, oneVectorDims)
		vec[len(body)%oneVectorDims] = 1
		_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": [][]float32{vec}})
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestUserPromptNeverLoggedByEmbeddingClient is P10 through the real HTTP embedding client, which the fake embedder
// of TestUserPromptNeverLogged bypasses.
func TestUserPromptNeverLoggedByEmbeddingClient(t *testing.T) {
	srv := echoProvider(t)
	h, store, _, tmpDir := newTestHandler(t)
	cfg := &config.Config{}
	cfg.Intelligence.EmbeddingProvider = "ollama"
	cfg.Intelligence.EmbeddingModel = "fake"
	cfg.Intelligence.EmbeddingAPIURL = srv.URL
	cfg.Intelligence.EmbeddingDimensionality = oneVectorDims
	prev := vector.GlobalEngine
	vector.GlobalEngine = vector.NewTestEngine(vector.NewEmbedderFromConfig(cfg), oneVectorDims)
	t.Cleanup(func() {
		vector.GlobalEngine = prev
		store.Close()
		os.RemoveAll(tmpDir)
	})
	h.Config.Intelligence.VectorEnabled = true
	h.Config.Learning.Mode = "shadow"
	if err := store.SaveTool(&db.ToolRecord{URN: "fs:read_file", Name: "read_file", Server: "fs",
		Description: "read file contents from disk storage"}); err != nil {
		t.Fatal(err)
	}
	logs := captureLogs(t)
	align(t, h, map[string]any{"query": "read the file contents", "server_name": "fs",
		"user_prompt": "zzechoargument"}, nil)
	align(t, h, map[string]any{"query": "read the file contents", "server_name": "fs"}, "zzechometa")
	if !strings.Contains(logs.String(), "embedding API error response") {
		t.Fatal("FAIL [W21] the provider was not reached: the capture holds no error response record")
	}
	for _, secret := range []string{"zzechoargument", "zzechometa"} {
		if strings.Contains(logs.String(), secret) {
			t.Errorf("FAIL [W21] the log holds the prompt %q the provider echoed", secret)
		}
	}
}
