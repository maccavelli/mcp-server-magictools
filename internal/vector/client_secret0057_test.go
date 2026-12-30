package vector

// 0057 Phase 3, pass 6 (rows W24 to W27; owner ruling 2026-12-30, "Pass 6: X10 test + key leak (Recommended)"; ADR
// 007, no secrets in logs): no embedding error or log record holds a credential. The transports are fakes inside
// synctest bubbles, so the retry ladder's waits take no real time and the clock decides nothing. Every key is
// synthetic.

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/maccavelli/mcp-server-magictools/internal/util"
)

const synthKey = "zzsynthkey0057"

var errDialFailed = errors.New("dial failed")

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// useTransport puts rt under the embedding client, keeping its other settings, until the test ends.
func useTransport(t *testing.T, rt http.RoundTripper) {
	t.Helper()
	prev := httpClient
	next := *prev
	next.Transport = rt
	httpClient = &next
	t.Cleanup(func() { httpClient = prev })
}

// captureEmbedLogs collects every slog record until the test ends.
func captureEmbedLogs(t *testing.T) *strings.Builder {
	t.Helper()
	logs := &strings.Builder{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: util.LevelTrace})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return logs
}

// noSecret fails for each secret that the error, or the log with the error in a record as callers write it, holds.
func noSecret(t *testing.T, row string, err error, logs *strings.Builder, secrets ...string) {
	t.Helper()
	slog.Warn("caller: embed failed", "error", err)
	for _, secret := range secrets {
		if strings.Contains(err.Error(), secret) {
			t.Errorf("FAIL [%s] the error holds %q: %v", row, secret, err)
		}
		if strings.Contains(logs.String(), secret) {
			t.Errorf("FAIL [%s] the log holds %q: %s", row, secret, logs.String())
		}
	}
}

func TestEmbedTransportErrorNeverHoldsSecret(t *testing.T) {
	const ollamaURL = "http://zzuser:zzpass@ollama.invalid:11434/zzpath?token=zzquery"
	urlSecrets := []string{"zzuser", "zzpass", "zzpath", "zzquery"}
	for name, tc := range map[string]struct {
		embedder Embedder
		header   string
		value    string
		secrets  []string
	}{
		"gemini": {&GeminiEmbedder{apiKey: synthKey, model: "m"}, "X-Goog-Api-Key", synthKey, []string{synthKey}},
		"openai": {&OpenAIEmbedder{apiKey: synthKey, model: "m"}, "Authorization", "Bearer " + synthKey,
			[]string{synthKey}},
		"voyage": {&VoyageEmbedder{apiKey: synthKey, model: "m"}, "Authorization", "Bearer " + synthKey,
			[]string{synthKey}},
		"ollama with a key": {&OllamaEmbedder{apiURL: "http://ollama.invalid", apiKey: synthKey, model: "m"},
			"Authorization", "Bearer " + synthKey, []string{synthKey}},
		"ollama with a credential in its URL": {&OllamaEmbedder{apiURL: ollamaURL, model: "m"}, "", "", urlSecrets},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				logs := captureEmbedLogs(t)
				var sent []*http.Request
				useTransport(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
					sent = append(sent, r.Clone(context.Background()))
					// The first attempt is answered, so the retry path logs before the transport fails.
					if len(sent) == 1 {
						return &http.Response{StatusCode: http.StatusServiceUnavailable, Header: http.Header{},
							Body: io.NopCloser(strings.NewReader("busy"))}, nil
					}
					return nil, errDialFailed
				}))
				_, err := tc.embedder.Embed(context.Background(), "q")
				if err == nil {
					t.Fatal("FAIL [W24] a transport failure gave no error")
				}
				if len(sent) != 4 {
					t.Errorf("FAIL [W24] %d attempts, want 4", len(sent))
				}
				for _, r := range sent {
					if tc.header != "" && r.Header.Get(tc.header) != tc.value {
						t.Errorf("FAIL [W24] an attempt did not carry the key in %s", tc.header)
					}
					if strings.Contains(r.URL.RawQuery, synthKey) {
						t.Errorf("FAIL [W24] an attempt carried the key in the query")
					}
				}
				noSecret(t, "W24", err, logs, tc.secrets...)
				var urlErr *url.Error
				if !errors.As(err, &urlErr) || !errors.Is(err, errDialFailed) {
					t.Errorf("FAIL [W24] the error lost its type or its cause: %v", err)
				}
			})
		})
	}
}

// TestEmbedKeyNeverFollowsRedirect is W25: the key's header goes to the host it was meant for and no other.
func TestEmbedKeyNeverFollowsRedirect(t *testing.T) {
	for name, tc := range map[string]struct {
		location string
		want     string
	}{
		"another host": {"https://other.invalid/v1", ""},
		"plain http":   {"http://generativelanguage.googleapis.com/v1", ""},
		"same host":    {"https://generativelanguage.googleapis.com/v2", synthKey},
	} {
		t.Run(name, func(t *testing.T) {
			var keys []string
			useTransport(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
				keys = append(keys, r.Header.Get("X-Goog-Api-Key"))
				if len(keys) == 1 {
					return &http.Response{StatusCode: http.StatusTemporaryRedirect,
						Header: http.Header{"Location": {tc.location}}, Body: http.NoBody, Request: r}, nil
				}
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Request: r,
					Body: io.NopCloser(strings.NewReader(`{"embedding":{"values":[1]}}`))}, nil
			}))
			if _, err := (&GeminiEmbedder{apiKey: synthKey, model: "m"}).Embed(context.Background(), "q"); err != nil {
				t.Fatalf("FAIL [W25] %v", err)
			}
			if len(keys) != 2 || keys[0] != synthKey || keys[1] != tc.want {
				t.Errorf("FAIL [W25] the key header per request was %q, want [%q %q]", keys, synthKey, tc.want)
			}
		})
	}
}

// TestEmbedUnparsedURLNeverHoldsSecret is W26: net/url quotes the URL it cannot parse.
func TestEmbedUnparsedURLNeverHoldsSecret(t *testing.T) {
	for name, apiURL := range map[string]string{
		"a space in the password": "http://zzuser:zz pass@ollama.invalid",
		"a slash in the password": "http://zzuser:zzpass/word@ollama.invalid",
		"a control character":     "http://ollama.invalid/\x7f?token=zzquery",
	} {
		t.Run(name, func(t *testing.T) {
			logs := captureEmbedLogs(t)
			_, err := (&OllamaEmbedder{apiURL: apiURL, model: "m"}).Embed(context.Background(), "q")
			if err == nil {
				t.Fatal("FAIL [W26] an unparsable URL gave no error")
			}
			noSecret(t, "W26", err, logs, "zzuser", "zz pass", "zzpass", "zzquery")
		})
	}
}

// TestEmbedUnsendableKeyNeverHeld is W27: a key that cannot be a header value is refused by the real transport,
// which names the header and not the value. The dialer fails, so nothing leaves the machine.
func TestEmbedUnsendableKeyNeverHeld(t *testing.T) {
	const badKey = "zzsynth\nkey0057"
	synctest.Test(t, func(t *testing.T) {
		logs := captureEmbedLogs(t)
		useTransport(t, &http.Transport{DisableKeepAlives: true,
			DialContext: func(context.Context, string, string) (net.Conn, error) { return nil, errDialFailed }})
		for _, embedder := range []Embedder{
			&GeminiEmbedder{apiKey: badKey, model: "m"},
			&OpenAIEmbedder{apiKey: badKey, model: "m"},
		} {
			_, err := embedder.Embed(context.Background(), "q")
			if err == nil {
				t.Fatalf("FAIL [W27] %s: a key with a newline gave no error", embedder.Provider())
			}
			noSecret(t, "W27", err, logs, "zzsynth", "key0057")
		}
	})
}
