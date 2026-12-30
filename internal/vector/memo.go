package vector

// The query-vector memo (0057 D5, D30, D37; PLAN-stage decisions 2 and 3): one Embed per (embedder sentinel, task
// type, normalized text), shared by concurrent callers, reused by retries, vector-space PRF and, later, learning.
// It keys on a hash, so it holds no query or prompt text.

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"golang.org/x/sync/singleflight"

	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
)

const (
	queryTaskType = "RETRIEVAL_QUERY"
	memoSize      = 512
)

// errRetryAfterAboveCap ends a prompt's embed whose provider asked for a wait above RetryAfterCap.
var errRetryAfterAboveCap = errors.New("vector engine: the embedding provider's Retry-After is above the cap")

// errUnusableVector is an embedder that answered without an error and without a vector of the configured size.
var errUnusableVector = errors.New("vector engine: the embedder returned no vector of the expected size")

// NormalizeQuery folds trivially different queries to one string (D30(d)): lower case, whitespace runs as one
// space, trimmed, trailing ".?!,;:" removed. It applies only where it leaves a non-empty string (owner ruling
// 2026-12-29, "Keep it unstripped"): a query of only punctuation keeps it, and one of only spaces is returned as
// typed.
func NormalizeQuery(query string) string {
	collapsed := strings.Join(strings.Fields(strings.ToLower(query)), " ")
	if stripped := strings.TrimRight(collapsed, ".?!,;: "); stripped != "" {
		return stripped
	}
	if collapsed != "" {
		return collapsed
	}
	return query
}

type memoKey [sha256.Size]byte

func newMemoKey(sentinel, taskType, normalized string) memoKey {
	return sha256.Sum256([]byte(sentinel + "\x00" + taskType + "\x00" + normalized))
}

// flight is one shared Embed and the callers waiting for it.
type flight struct {
	ctx      context.Context
	cancel   context.CancelFunc
	waiters  int
	longWait chan struct{} // closed once the provider asks for a wait above RetryAfterCap
}

// newFlight is a flight that keeps ctx's values and ends only when it is cancelled.
func newFlight(ctx context.Context) *flight {
	flightCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	longWait := make(chan struct{})
	flightCtx = context.WithValue(flightCtx, ctxKeyLongRetry, sync.OnceFunc(func() { close(longWait) }))
	return &flight{ctx: flightCtx, cancel: cancel, longWait: longWait}
}

// queryMemo is the engine's memo; its zero value is ready for use.
type queryMemo struct {
	mu       sync.Mutex
	sentinel string
	vectors  *lru.Cache[memoKey, []float32]
	failed   *lru.Cache[memoKey, struct{}] // the last-outcome table: keys whose latest embed failed
	flights  map[memoKey]*flight
	group    singleflight.Group
}

// initHeld builds the tables on first use. The caller holds mu.
func (m *queryMemo) initHeld() {
	if m.vectors != nil {
		return
	}
	m.vectors = newMemoCache[[]float32]()
	m.failed = newMemoCache[struct{}]()
	m.flights = make(map[memoKey]*flight)
}

// newMemoCache is one bounded table of the memo.
func newMemoCache[V any]() *lru.Cache[memoKey, V] {
	c, err := lru.New[memoKey, V](memoSize)
	if err != nil {
		panic(err) // lru.New fails only for a size of 0 or less, and memoSize is a positive constant
	}
	return c
}

// Embedder is the embedder the engine was built with, nil when there is none.
func (e *Engine) Embedder() Embedder {
	if e == nil {
		return nil
	}
	return e.embedder
}

// QueryVector is the query embedding of text, from the memo when it holds it. Concurrent misses share one Embed of
// the normalized text. A caller whose ctx ends leaves at once; the Embed is cancelled when every caller has left.
func (e *Engine) QueryVector(ctx context.Context, text string) ([]float32, error) {
	return e.embedMemo(ctx, queryTaskType, text)
}

// PromptVector is QueryVector for a caller that will not wait out a Retry-After above RetryAfterCap: it leaves with
// an error, and the failure is recorded. The key and the Embed are QueryVector's, so a query that shares the Embed
// keeps waiting for it.
func (e *Engine) PromptVector(ctx context.Context, text string) ([]float32, error) {
	return e.sharedEmbed(ctx, queryTaskType, text, true)
}

func (e *Engine) embedMemo(ctx context.Context, taskType, text string) ([]float32, error) {
	return e.sharedEmbed(ctx, taskType, text, false)
}

// sharedEmbed is the memo and the single flight; capped is PromptVector's refusal to wait out a long Retry-After.
func (e *Engine) sharedEmbed(ctx context.Context, taskType, text string, capped bool) ([]float32, error) {
	if !e.VectorEnabled() {
		return nil, fmt.Errorf("cannot embed: Vector capability is offline")
	}
	normalized := NormalizeQuery(text)
	m := &e.memo

	m.mu.Lock()
	m.initHeld()
	key := newMemoKey(m.sentinel, taskType, normalized)
	if vec, ok := m.vectors.Get(key); ok {
		m.mu.Unlock()
		return slices.Clone(vec), nil
	}
	fl := m.flights[key]
	if fl == nil {
		fl = newFlight(ctx)
		m.flights[key] = fl
	}
	fl.waiters++
	done := m.group.DoChan(string(key[:]), func() (any, error) {
		return e.runFlight(key, fl, taskType, normalized)
	})
	m.mu.Unlock()

	var longWait <-chan struct{} // nil, never ready, unless capped
	if capped {
		longWait = fl.longWait
	}
	select {
	case <-longWait:
		m.fail(key, fl)
		m.leave(key, fl)
		return nil, errRetryAfterAboveCap
	case res := <-done:
		m.leave(key, fl)
		if res.Err != nil {
			return nil, res.Err
		}
		vec, ok := res.Val.([]float32)
		if !ok {
			return nil, errUnusableVector
		}
		return slices.Clone(vec), nil
	case <-ctx.Done():
		m.leave(key, fl)
		return nil, ctx.Err()
	}
}

// runFlight makes the one Embed of a flight and records its outcome. A panic becomes an error: it would otherwise
// leave the singleflight goroutine and end the process.
func (e *Engine) runFlight(key memoKey, fl *flight, taskType, normalized string) (result any, err error) {
	var vec []float32
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("vector engine: the embedder panicked: %v", r)
			result = nil
		}
		e.memo.settle(key, fl, vec, err)
	}()
	start := time.Now()
	vec, err = e.embedder.Embed(WithTaskType(fl.ctx, taskType), normalized)
	telemetry.SearchMetrics.QueryEmbedLatencyMs.Add(time.Since(start).Milliseconds())
	if err == nil && (len(vec) == 0 || (e.expectedDims > 0 && len(vec) != e.expectedDims)) {
		err = errUnusableVector
	}
	if err != nil {
		return nil, err
	}
	return vec, nil
}

// settle stores a finished flight's outcome, unless every caller has left or the sentinel has changed since it
// started: fl is then no longer the key's flight.
func (m *queryMemo) settle(key memoKey, fl *flight, vec []float32, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.flights[key] != fl {
		return
	}
	delete(m.flights, key)
	if err != nil {
		m.failed.Add(key, struct{}{})
		return
	}
	m.failed.Remove(key)
	m.vectors.Add(key, slices.Clone(vec))
}

// fail records that a caller gave up on fl. A later success of the flight removes the record.
func (m *queryMemo) fail(key memoKey, fl *flight) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.flights[key] == fl {
		m.failed.Add(key, struct{}{})
	}
}

// leave counts a caller out; the last one cancels the flight's context and frees its key for a new flight.
func (m *queryMemo) leave(key memoKey, fl *flight) {
	m.mu.Lock()
	defer m.mu.Unlock()
	fl.waiters--
	if fl.waiters > 0 {
		return
	}
	fl.cancel()
	if m.flights[key] == fl {
		delete(m.flights, key)
		m.group.Forget(string(key[:]))
	}
}

// MemoVector is the memoized query vector of text; it never embeds.
func (e *Engine) MemoVector(text string) ([]float32, bool) {
	if !e.VectorEnabled() {
		return nil, false
	}
	m := &e.memo
	m.mu.Lock()
	defer m.mu.Unlock()
	m.initHeld()
	vec, ok := m.vectors.Get(newMemoKey(m.sentinel, queryTaskType, NormalizeQuery(text)))
	return slices.Clone(vec), ok
}

// QueryEmbedFailed reports whether the latest query embed of text failed.
func (e *Engine) QueryEmbedFailed(text string) bool {
	m := &e.memo
	m.mu.Lock()
	defer m.mu.Unlock()
	m.initHeld()
	return m.failed.Contains(newMemoKey(m.sentinel, queryTaskType, NormalizeQuery(text)))
}

// SetSentinel records the embedding configuration's hash. A change clears the memo and the last-outcome table, and
// a flight running across it is not stored.
func (e *Engine) SetSentinel(hash string) {
	m := &e.memo
	m.mu.Lock()
	defer m.mu.Unlock()
	m.initHeld()
	if hash == m.sentinel {
		return
	}
	m.sentinel = hash
	m.vectors.Purge()
	m.failed.Purge()
	clear(m.flights)
}

// memoWaiters is how many callers wait on text's running query flight (tests).
func (e *Engine) memoWaiters(text string) int {
	m := &e.memo
	m.mu.Lock()
	defer m.mu.Unlock()
	if fl := m.flights[newMemoKey(m.sentinel, queryTaskType, NormalizeQuery(text))]; fl != nil {
		return fl.waiters
	}
	return 0
}
