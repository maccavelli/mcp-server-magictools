package vector

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
)

// Embedder is the unified interface for all embedding providers.
// Implementations must be safe for concurrent use.
type Embedder interface {
	// Embed converts text into a dense float32 vector.
	Embed(ctx context.Context, text string) ([]float32, error)
	// Provider returns the canonical provider name (gemini, openai, voyage).
	Provider() string
}

// NewEmbedderFromConfig constructs the appropriate Embedder based on config.
// Returns nil if no embedding provider is configured or discoverable.
func NewEmbedderFromConfig(cfg *config.Config) Embedder {
	provider := cfg.Intelligence.EmbeddingProvider
	model := cfg.Intelligence.EmbeddingModel
	apiKey := cfg.Intelligence.EmbeddingAPIKey
	dims := cfg.Intelligence.EmbeddingDimensionality

	if provider == "" || (apiKey == "" && provider != "ollama") {
		slog.Warn("embedding engine DISABLED: missing embedding_provider or embedding_api_key",
			"component", "vector")
		return nil
	}

	if dims <= 0 {
		dims = 1536
	}

	slog.Info("embedding engine initialized",
		"component", "vector",
		"provider", provider,
		"model", model,
		"dimensions", dims)

	switch provider {
	case "gemini":
		return &GeminiEmbedder{apiKey: apiKey, model: model, dims: dims}
	case "openai":
		return &OpenAIEmbedder{apiKey: apiKey, model: model, dims: dims}
	case "voyage":
		return &VoyageEmbedder{apiKey: apiKey, model: model}
	case "ollama":
		return &OllamaEmbedder{
			apiURL: cfg.Intelligence.EmbeddingAPIURL,
			model:  model,
			apiKey: apiKey,
		}
	default:
		slog.Warn("unknown embedding provider, vector engine disabled",
			"component", "vector", "provider", provider)
		return nil
	}
}

// ---------------------------------------------------------------------------
// Gemini Embedder — uses REST (GenAI SDK to be added when go.mod dependency lands)
// ---------------------------------------------------------------------------

// GeminiEmbedder implements Embedder using the Gemini embedContent REST API.
// Supports task_type and output_dimensionality for gemini-embedding-2-preview+.
type GeminiEmbedder struct {
	apiKey string
	model  string
	dims   int
}

func (e *GeminiEmbedder) Provider() string { return "gemini" }

func (e *GeminiEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	type part struct {
		Text string `json:"text"`
	}
	type content struct {
		Parts []part `json:"parts"`
	}
	type reqBody struct {
		Model                string  `json:"model"`
		Content              content `json:"content"`
		TaskType             string  `json:"taskType,omitempty,omitzero"`
		OutputDimensionality int     `json:"outputDimensionality,omitempty,omitzero"`
	}

	// Determine task type from context (set by caller via context value)
	taskType, _ := ctx.Value(ctxKeyTaskType).(string)

	modelName := strings.TrimPrefix(e.model, "models/")

	body := reqBody{
		Model:   "models/" + modelName,
		Content: content{Parts: []part{{Text: text}}},
	}
	if taskType != "" {
		body.TaskType = taskType
	}
	if e.dims > 0 {
		body.OutputDimensionality = e.dims
	}

	reqBytes, _ := json.Marshal(body)
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:embedContent", modelName)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(reqBytes))
	if err != nil {
		return nil, fmt.Errorf("gemini embed: request build failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	// The key is a header, never the query: a transport error and a parse error both quote the URL (ADR 007).
	req.Header.Set(geminiKeyHeader, e.apiKey)

	resp, err := doWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("gemini embed: %w", err)
	}
	defer resp.Body.Close()

	var res struct {
		Embedding struct {
			Values []float32 `json:"values"`
		} `json:"embedding"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("gemini embed: decode failed: %w", err)
	}
	return res.Embedding.Values, nil
}

// ---------------------------------------------------------------------------
// OpenAI Embedder — REST client for api.openai.com/v1/embeddings
// ---------------------------------------------------------------------------

// OpenAIEmbedder implements Embedder using the OpenAI Embeddings REST API.
type OpenAIEmbedder struct {
	apiKey string
	model  string
	dims   int
}

func (e *OpenAIEmbedder) Provider() string { return "openai" }

func (e *OpenAIEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	type reqBody struct {
		Input      string `json:"input"`
		Model      string `json:"model"`
		Dimensions int    `json:"dimensions,omitempty,omitzero"`
	}
	body := reqBody{Input: text, Model: e.model}
	if e.dims > 0 && strings.Contains(e.model, "text-embedding-3") {
		body.Dimensions = e.dims
	}

	reqBytes, _ := json.Marshal(body)

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/embeddings",
		bytes.NewReader(reqBytes))
	if err != nil {
		return nil, fmt.Errorf("openai embed: request build failed: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+e.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := doWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("openai embed: %w", err)
	}
	defer resp.Body.Close()

	var res struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("openai embed: decode failed: %w", err)
	}
	if len(res.Data) == 0 {
		return nil, fmt.Errorf("openai returned empty embedding array")
	}
	return res.Data[0].Embedding, nil
}

// ---------------------------------------------------------------------------
// Voyage Embedder — REST client for api.voyageai.com/v1/embeddings
// ---------------------------------------------------------------------------

// VoyageEmbedder implements Embedder using the Voyage AI REST API.
type VoyageEmbedder struct {
	apiKey string
	model  string
}

func (e *VoyageEmbedder) Provider() string { return "voyage" }

func (e *VoyageEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	type reqBody struct {
		Input []string `json:"input"`
		Model string   `json:"model"`
	}
	body := reqBody{Input: []string{text}, Model: e.model}

	reqBytes, _ := json.Marshal(body)

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.voyageai.com/v1/embeddings",
		bytes.NewReader(reqBytes))
	if err != nil {
		return nil, fmt.Errorf("voyage embed: request build failed: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+e.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := doWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("voyage embed: %w", err)
	}
	defer resp.Body.Close()

	var res struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("voyage embed: decode failed: %w", err)
	}
	if len(res.Data) == 0 {
		return nil, fmt.Errorf("voyage returned empty embedding array")
	}
	return res.Data[0].Embedding, nil
}

// ---------------------------------------------------------------------------
// Ollama Embedder — REST client for local Ollama instances
// ---------------------------------------------------------------------------

// OllamaEmbedder implements Embedder using the Ollama /api/embed REST endpoint.
// Validated 384-dimension models:
//   - granite-embedding:30m  (default, 63MB, IBM Granite)
//   - snowflake-arctic-embed:33m (67MB, Snowflake Labs)
//   - snowflake-arctic-embed:22m (46MB, Snowflake Labs)
//   - all-minilm:33m (67MB, sentence-transformers)
//   - all-minilm:22m (46MB, sentence-transformers)
type OllamaEmbedder struct {
	apiURL string // e.g., http://localhost:11434
	model  string // e.g., granite-embedding:30m
	apiKey string // optional — most Ollama instances run without auth
}

func (e *OllamaEmbedder) Provider() string { return "ollama" }

func (e *OllamaEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	type reqBody struct {
		Model string `json:"model"`
		Input string `json:"input"`
	}
	body := reqBody{Model: e.model, Input: text}

	reqBytes, _ := json.Marshal(body)

	url := strings.TrimRight(e.apiURL, "/") + "/api/embed"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(reqBytes))
	if err != nil {
		// net/url's error quotes the URL, or parts of it, and embedding_api_url may hold a credential.
		return nil, fmt.Errorf("ollama embed: request build failed: embedding_api_url is not a valid URL")
	}
	req.Header.Set("Content-Type", "application/json")
	if e.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.apiKey)
	}

	resp, err := doWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("ollama embed: %w", err)
	}
	defer resp.Body.Close()

	var res struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("ollama embed: decode failed: %w", err)
	}
	if len(res.Embeddings) == 0 || len(res.Embeddings[0]) == 0 {
		return nil, fmt.Errorf("ollama returned empty embedding array")
	}
	return res.Embeddings[0], nil
}

// ---------------------------------------------------------------------------
// Shared infrastructure
// ---------------------------------------------------------------------------

// ctxKey is an unexported type for context value keys to prevent collisions.
type ctxKey string

// ctxKeyTaskType is the context key for embedding task type (RETRIEVAL_DOCUMENT / RETRIEVAL_QUERY).
const ctxKeyTaskType ctxKey = "embedding_task_type"

// WithTaskType returns a child context carrying the specified embedding task type.
// Currently only used by Gemini; other providers silently ignore it.
func WithTaskType(ctx context.Context, taskType string) context.Context {
	return context.WithValue(ctx, ctxKeyTaskType, taskType)
}

// RetryAfterCap is the longest Retry-After an embed waits for (0057 Phase 3, passes 8 and 9; owner rulings
// 2026-12-30, "Cap it and cancel on stop" and "Same cap for all embeds"). It bounds each wait, not their sum, and
// applies to every caller of doWithRetry.
const RetryAfterCap = 60 * time.Second

// errRetryAfterAboveCap ends an embed whose provider asked for a wait above RetryAfterCap.
var errRetryAfterAboveCap = errors.New("vector engine: the embedding provider's Retry-After is above the cap")

// retryAfterAboveCap reports whether a Retry-After value, seconds or an HTTP date, asks for more than
// RetryAfterCap. A number too large to read does; any other unreadable value does not.
func retryAfterAboveCap(value string) bool {
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err == nil || errors.Is(err, strconv.ErrRange) {
		return seconds > int64(RetryAfterCap/time.Second)
	}
	at, err := http.ParseTime(value)
	return err == nil && time.Until(at) > RetryAfterCap
}

// geminiKeyHeader carries the Gemini API key.
const geminiKeyHeader = "x-goog-api-key"

// httpClient is a shared HTTP client with sane timeouts for all embedding REST calls.
var httpClient = &http.Client{
	Timeout:       30 * time.Second,
	CheckRedirect: keepKeyOnItsHost,
}

// keepKeyOnItsHost drops the Gemini key from a redirect that leaves the host it was sent to, or leaves https:
// net/http does that for Authorization, but forwards a header of any other name. It keeps net/http's limit of 10.
func keepKeyOnItsHost(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if req.URL.Scheme != "https" || req.URL.Host != via[0].URL.Host {
		req.Header.Del(geminiKeyHeader)
	}
	return nil
}

// withoutURLSecrets is err with the request URL of a *url.Error cut to its scheme and host: a configured URL may
// hold a credential in its user information, path or query. The type and the cause stay.
func withoutURLSecrets(err error) error {
	urlErr, ok := errors.AsType[*url.Error](err)
	if !ok {
		return err
	}
	shown := ""
	if u, parseErr := url.Parse(urlErr.URL); parseErr == nil {
		shown = (&url.URL{Scheme: u.Scheme, Host: u.Host}).String()
	}
	return &url.Error{Op: urlErr.Op, URL: shown, Err: urlErr.Err}
}

// doWithRetry executes an http.Request with exponential backoff and retries.
// It handles 429 Rate Limits (reading Retry-After header) and 5xx Server Errors. A 429 that asks for a wait above
// RetryAfterCap ends the request with errRetryAfterAboveCap.
func doWithRetry(ctx context.Context, req *http.Request) (*http.Response, error) {
	var resp *http.Response
	var err error
	maxRetries := 3
	backoff := 1 * time.Second

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 && req.GetBody != nil {
			body, err := req.GetBody()
			if err == nil {
				req.Body = body
			}
		}

		resp, err = httpClient.Do(req)
		if err != nil {
			if attempt == maxRetries {
				return nil, withoutURLSecrets(err)
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
				backoff *= 2
				continue
			}
		}

		if resp.StatusCode == 200 {
			return resp, nil
		}

		var errBody []byte
		if resp.Body != nil {
			limitReader := http.MaxBytesReader(nil, resp.Body, 2048)
			errBody, _ = io.ReadAll(limitReader)
			resp.Body.Close()
		}

		// The body is read and counted, never logged or returned: a provider's error can quote its input, the user
		// prompt among it (0057 D7). body_bytes stops at the 2,048 bytes read.
		slog.Warn("embedding API error response",
			"status", resp.StatusCode,
			"body_bytes", len(errBody),
			"attempt", attempt+1)

		shouldRetry := resp.StatusCode == 429 || (resp.StatusCode >= 500 && resp.StatusCode <= 599)
		if !shouldRetry || attempt == maxRetries {
			return nil, fmt.Errorf("embedding error: status %d (body: %d bytes)", resp.StatusCode, len(errBody))
		}

		retryDelay := backoff
		if resp.StatusCode == 429 {
			if retryAfterStr := resp.Header.Get("Retry-After"); retryAfterStr != "" {
				if retryAfterAboveCap(retryAfterStr) {
					return nil, fmt.Errorf("embedding error: status %d: %w", resp.StatusCode, errRetryAfterAboveCap)
				}
				if delaySec, err := strconv.Atoi(retryAfterStr); err == nil && delaySec > 0 {
					retryDelay = time.Duration(delaySec) * time.Second
				}
			}
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retryDelay):
			backoff *= 2
		}
	}

	return nil, fmt.Errorf("max retries exceeded")
}
