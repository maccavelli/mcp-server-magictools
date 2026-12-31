// Package vector provides the HNSW semantic search engine and embedding upsert path.
package vector

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/forks/hnsw"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/util"
)

// Engine is the central abstraction for semantic intelligence inside magictools.
type Engine struct {
	mu              sync.RWMutex
	pruneMu         sync.Mutex // one prune pass (rebuild plus save) at a time (0056 D41, deviation 13)
	metaMu          sync.Mutex // Protects metadata file read/write operations
	graph           *hnsw.Graph[string]
	embedder        Embedder
	dbPath          string
	metaPath        string
	initialized     bool
	corrupt         atomic.Bool // set when a search panic is intercepted
	tombstones      sync.Map    // O(1) in-memory filter mask for deleted vectors
	embeddingHashes sync.Map    // id -> content hash for upsert invalidation
	expectedDims    int         // configured embedding dimensionality (0 = unchecked)
	memo            queryMemo   // one query vector per text (0057 D5, D30)
}

var (
	GlobalEngine *Engine
	initOnce     sync.Once
)

// dimensionSentinel stores the embedding configuration hash to detect config changes.
type dimensionSentinel struct {
	Provider   string   `json:"provider"`
	Model      string   `json:"model"`
	Dims       int      `json:"dims"`
	APIURL     string   `json:"api_url,omitempty,omitzero"`
	Hash       string   `json:"hash"`
	Tombstones []string `json:"tombstones,omitempty"`
}

func computeSentinelHash(provider, model string, dims int, apiURL string) string {
	data := fmt.Sprintf("%s:%s:%d:%s", provider, model, dims, apiURL)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(data)))
}

// createHNSWGraph constructs an HNSW graph properly initialized with
// the required Distance function and configuration parameters.
// 🧠 ADR-0016: M=32 and EfSearch=100 for better nearest-neighbour accuracy with ~80 tools.
// The computational cost is negligible at this scale but the nearest-neighbour accuracy gain
// is significant for niche tool discovery.
// ADR-0016 HNSW tuning. Kept as constants so they can be re-applied after Import,
// which otherwise silently overwrites them with whatever was persisted (HNW-6).
const (
	hnswM        = 32  // 2x connectivity for better nearest-neighbour accuracy
	hnswEfSearch = 100 // 5x beam width — negligible cost at this scale
)

func createHNSWGraph() *hnsw.Graph[string] {
	g := hnsw.NewGraph[string]()
	g.Distance = hnsw.CosineDistance
	g.M = hnswM
	g.EfSearch = hnswEfSearch
	// HNW-9: leave g.Ml at the library default (hnsw.NewGraph sets 0.25). It must NOT
	// be 0 — maxLevel() panics on Ml==0, so do not "reset" it to zero here.
	return g
}

// InitGlobalEngine initializes the global singleton for the HNSW index.
// It reads embedding configuration from the Config struct.
func InitGlobalEngine(dbDir string, cfg *config.Config) error {
	var err error
	initOnce.Do(func() { err = vectorBootEngine(dbDir, cfg) })
	return err
}

// VectorEnabled returns true if the engine has a valid embedder configured.
func (e *Engine) VectorEnabled() bool {
	if e == nil {
		return false
	}
	return e.embedder != nil && e.graph != nil
}

// GetEngine returns the global engine safely.
func GetEngine() *Engine {
	return GlobalEngine
}

// NewTestEngine returns an initialized in-memory engine for integration tests.
func NewTestEngine(embedder Embedder, dims int) *Engine {
	return &Engine{
		graph:        createHNSWGraph(),
		embedder:     embedder,
		expectedDims: dims,
		initialized:  true,
	}
}

// NewTestEngineAt is NewTestEngine with a graph path, so Save writes to dbPath (0056 D41's sweep test).
func NewTestEngineAt(embedder Embedder, dims int, dbPath string) *Engine {
	e := NewTestEngine(embedder, dims)
	e.dbPath = dbPath
	return e
}

// Save serializes the HNSW graph to disk.
func (e *Engine) Save() error {
	e.mu.RLock()
	defer e.mu.RUnlock()

	tmpPath := e.dbPath + ".tmp"
	f, err := os.Create(tmpPath) //nolint:gosec // G304: tmp path derived from controlled db directory
	if err != nil {
		return fmt.Errorf("failed to create temporary vector db backup: %w", err)
	}

	if err := e.graph.Export(f); err != nil {
		closeFileOrWarn(f, "vector-export")
		removeOrWarn(tmpPath)
		return fmt.Errorf("failed to export hnsw graph: %w", err)
	}
	if err := f.Sync(); err != nil {
		closeFileOrWarn(f, "vector-sync")
		removeOrWarn(tmpPath)
		return fmt.Errorf("failed to sync vector db file: %w", err)
	}
	closeFileOrWarn(f, "vector-save")

	if err := os.Rename(tmpPath, e.dbPath); err != nil {
		removeOrWarn(tmpPath)
		return fmt.Errorf("failed to commit vector db backup: %w", err)
	}
	return nil
}

// UpsertDocument embeds text and inserts or replaces the vector when contentHash changes.
// When contentHash matches the last upsert for id, the call is a no-op.
func (e *Engine) UpsertDocument(ctx context.Context, id, text, contentHash string) error {
	if !e.VectorEnabled() {
		return fmt.Errorf("cannot upsert document: Vector capability is offline")
	}

	e.healIfCorrupt()

	if contentHash != "" {
		if prev, ok := e.embeddingHashes.Load(id); ok {
			prevHash, hashOK := embeddingHashFromMapVal(prev)
			if hashOK && prevHash == contentHash && e.isActiveDocument(id) {
				telemetry.SearchMetrics.CacheHits.Add(1)
				telemetry.SearchMetrics.VectorStaleSkips.Add(1)
				return nil
			}
		}
	} else if e.isActiveDocument(id) {
		telemetry.SearchMetrics.CacheHits.Add(1)
		telemetry.SearchMetrics.VectorStaleSkips.Add(1)
		return nil
	}

	telemetry.SearchMetrics.CacheMisses.Add(1)

	if e.HasDocument(id) {
		e.DeleteDocument(id)
		e.healIfCorrupt()
	}

	if err := e.addDocumentUnchecked(ctx, id, text); err != nil {
		return err
	}
	if contentHash != "" {
		e.embeddingHashes.Store(id, contentHash)
	}
	return nil
}

// AddDocument embeds text and inserts the vector into the HNSW index.
// For Gemini, this uses RETRIEVAL_DOCUMENT task type for asymmetric search.
func (e *Engine) AddDocument(ctx context.Context, id string, text string) (err error) {
	if !e.VectorEnabled() {
		return fmt.Errorf("cannot add document: Vector capability is offline")
	}

	e.healIfCorrupt()

	e.mu.RLock()
	_, exists := e.graph.Lookup(id)
	e.mu.RUnlock()
	if exists {
		return nil
	}

	return e.addDocumentUnchecked(ctx, id, text)
}

func (e *Engine) addDocumentUnchecked(ctx context.Context, id string, text string) error {
	docCtx := WithTaskType(ctx, "RETRIEVAL_DOCUMENT")

	start := time.Now()
	vector, embedErr := e.embedder.Embed(docCtx, text)
	telemetry.SearchMetrics.EmbedLatencyMs.Add(time.Since(start).Milliseconds())
	if embedErr != nil {
		return embedErr
	}

	return e.AddVector(ctx, id, vector)
}

// AddVector injects a pre-computed float32 vector directly into the HNSW index.
func (e *Engine) AddVector(ctx context.Context, id string, vector []float32) (err error) {
	if !e.VectorEnabled() {
		return fmt.Errorf("cannot add vector: Vector capability is offline")
	}

	// 🛡️ SELF-HEALING: Rebuild graph if previous operations detected corruption
	e.healIfCorrupt()

	// 🛡️ NATIVE LOOKUP GUARD: Skip if already embedded, preventing panics and saving API tokens
	e.mu.RLock()
	_, exists := e.graph.Lookup(id)
	e.mu.RUnlock()
	if exists {
		// INT-4: the node is still physically present but may have been tombstoned
		// by a prior DeleteDocuments (tombstone-only, no immediate rebuild). A re-add
		// must resurrect it — clear the tombstone so it isn't shadowed from search and
		// then physically dropped by the next deferred rebuild.
		e.tombstones.Delete(id)
		return nil
	}

	// 🛡️ NIL VECTOR GUARD: Prevent HNSW CosineDistance panic on nil/empty embedding.
	if len(vector) == 0 {
		return fmt.Errorf("embedding returned nil/empty vector for %q", id)
	}
	if e.expectedDims > 0 && len(vector) != e.expectedDims {
		return fmt.Errorf("embedding dimension mismatch for %q: got %d want %d", id, len(vector), e.expectedDims)
	}
	// IDX-5: reject non-finite or zero-norm vectors — CosineDistance of these is
	// NaN, which corrupts neighbor selection and all subsequent search ordering.
	var sumSq float64
	for _, c := range vector {
		f := float64(c)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return fmt.Errorf("embedding contains a non-finite component for %q", id)
		}
		sumSq += f * f
	}
	if sumSq == 0 {
		return fmt.Errorf("embedding is a zero vector for %q", id)
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	// 🛡️ DEFENSIVE: Belt-and-suspenders nil graph check.
	if e.graph == nil {
		return fmt.Errorf("HNSW graph is nil, cannot add document %q", id)
	}

	// 🛡️ PANIC GUARD: Catch HNSW panics during Add() due to corrupt topology.
	func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Warn("vector engine: intercepted native HNSW add panic from corrupt topology, scheduling self-healing rebuild.", "component", "vector", "urn", id, "panic", r)
				e.corrupt.Store(true)
				err = fmt.Errorf("HNSW Add panicked: %v", r)
			}
		}()
		e.graph.Add(hnsw.MakeNode(id, vector))
	}()

	if err == nil {
		// INT-4: a prior DeleteDocuments may have tombstoned this id. Clear it now
		// that the node is freshly added, so the new node is visible to search and
		// not physically dropped by the next deferred rebuild. (AddDocument and
		// UpsertDocument both funnel through here, so this is the single choke point.)
		e.tombstones.Delete(id)
	}
	return err
}

// DeleteDocument removes a natively embedded document from the HNSW index using async Tombstone & Rebuild.
// HNW-13: returns whether id was actually an active document — the old form always
// reported true (DeleteDocuments counts ids tombstoned, not ids that existed), so
// callers couldn't distinguish a real delete from a no-op (and absent ids left a
// phantom tombstone behind).
func (e *Engine) DeleteDocument(id string) bool {
	if !e.isActiveDocument(id) {
		return false
	}
	return e.DeleteDocuments(id) > 0
}

// DeleteDocuments tombstones multiple documents and persists the tombstone meta
// file a single time (IDX-8) instead of once per id — a K-document purge was
// previously O(K) meta writes plus O(K²) tombstone collection. The graph rebuild
// is deferred via the corrupt flag and happens on the next index operation.
// Returns the number of ids tombstoned.
func (e *Engine) DeleteDocuments(ids ...string) int {
	if !e.VectorEnabled() || e.graph == nil || len(ids) == 0 {
		return 0
	}
	for _, id := range ids {
		e.tombstones.Store(id, true) // O(1) tombstone mask
		e.embeddingHashes.Delete(id) // HNW-8: drop the upsert-invalidation entry now
	}
	e.corrupt.Store(true) // trigger async rebuild (once)
	// Persist tombstones to the meta file a single time.
	e.saveMeta(e.collectTombstones())
	return len(ids)
}

func (e *Engine) collectTombstones() []string {
	var list []string
	e.tombstones.Range(func(key, value any) bool {
		if val, ok := value.(bool); ok && val {
			if s, ok := key.(string); ok {
				list = append(list, s)
			}
		}
		return true
	})
	return list
}

func (e *Engine) saveMeta(tombstones []string) {
	if e.metaPath == "" {
		return
	}
	e.metaMu.Lock()
	defer e.metaMu.Unlock()

	var stored dimensionSentinel
	if data, err := os.ReadFile(e.metaPath); err == nil {
		if err := json.Unmarshal(data, &stored); err != nil {
			slog.Warn("vector: failed to unmarshal meta file", "path", e.metaPath, "error", err)
		}
	}
	stored.Tombstones = tombstones
	if data, err := util.MarshalIndent(stored); err == nil {
		writeFileOrWarn(e.metaPath, data, 0o600) //nolint:gosec // G306: user-local vector metadata
	}
}

// HasDocument returns true if the URN natively exists within the active HNSW graph graph.
func (e *Engine) HasDocument(id string) bool {
	if !e.VectorEnabled() || e.graph == nil {
		return false
	}
	e.mu.RLock()
	_, exists := e.graph.Lookup(id)
	e.mu.RUnlock()
	return exists
}

// isActiveDocument returns true when id is in the graph and not tombstoned.
func (e *Engine) isActiveDocument(id string) bool {
	if !e.HasDocument(id) {
		return false
	}
	_, tombstoned := e.tombstones.Load(id)
	return !tombstoned
}

// GetVector returns the natively embedded vector for a given URN.
func (e *Engine) GetVector(id string) ([]float32, bool) {
	if !e.VectorEnabled() || e.graph == nil {
		return nil, false
	}
	e.mu.RLock()
	vec, exists := e.graph.Lookup(id)
	e.mu.RUnlock()
	return vec, exists
}

// RequiresHydration returns true if the native HNSW graph is mathematically empty and requires a structural injection.
func (e *Engine) RequiresHydration() bool {
	if !e.VectorEnabled() || e.graph == nil {
		return false
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.graph.Len() == 0
}

// Len returns the number of nodes currently in the HNSW graph.
func (e *Engine) Len() int {
	if !e.VectorEnabled() || e.graph == nil {
		return 0
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.graph.Len()
}

// Keys returns all node keys currently in the HNSW graph.
func (e *Engine) Keys() []string {
	if !e.VectorEnabled() || e.graph == nil {
		return nil
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.graph.Keys()
}

// PruneOrphanedNodes reconciles the HNSW graph against a set of valid keys.
// Any node whose key is NOT in validKeys is removed from the graph.
// Returns the number of pruned nodes. Persists the cleaned graph to disk.
//
// 🛡️ REBUILD STRATEGY: Instead of calling graph.Delete() which corrupts
// HNSW layer topology (leaving nil entry points that cause SIGSEGV on
// subsequent Search calls), we extract all valid node embeddings and
// reconstruct the graph from scratch. This is safe because Lookup()
// returns stored vectors without any API calls.
//
// A failed Save is logged and the count still returned; a caller that must
// know whether the rebuilt graph reached disk uses PruneOrphanedNodesAndSave.
func (e *Engine) PruneOrphanedNodes(validKeys map[string]bool) int {
	pruned, err := e.PruneOrphanedNodesAndSave(validKeys)
	if err != nil {
		slog.Warn("vector engine: failed to persist rebuilt graph",
			"component", "vector", "error", err)
	}
	return pruned
}

// PruneOrphanedNodesAndSave is PruneOrphanedNodes returning Save's error
// instead of logging it. The error is nil when nothing was pruned, since
// nothing is then saved (0056 D41's sweep marks itself done only after a save).
// It waits for any other prune pass on the engine to finish first.
func (e *Engine) PruneOrphanedNodesAndSave(validKeys map[string]bool) (int, error) {
	if !e.VectorEnabled() || e.graph == nil {
		return 0, nil
	}
	e.pruneMu.Lock()
	defer e.pruneMu.Unlock()
	return e.pruneAndSaveHeld(context.Background(), staticKeep(func(key string) bool { return validKeys[key] }))
}

// staticKeep is a keep test fixed before the pass takes the graph lock.
func staticKeep(keep func(key string) bool) func() (func(key string) bool, error) {
	return func() (func(key string) bool, error) { return keep, nil }
}

// ErrPruneBusy is TryPruneNodesAndSave's answer when another prune pass holds the engine (0056 D41, deviation 13).
var ErrPruneBusy = errors.New("vector engine: another prune pass is running")

// pruneHeldHook, when set, runs while a prune pass holds pruneMu, before the rebuild (tests only).
var pruneHeldHook atomic.Pointer[func(*Engine)]

// SetPruneHeldHookForTest makes f run, with the engine, each time a prune pass has taken the engine's prune lock and
// before it rebuilds, and returns a func that removes it. Tests only (0056 D41's exclusion tests).
func SetPruneHeldHookForTest(f func(*Engine)) (restore func()) {
	pruneHeldHook.Store(&f)
	return func() { pruneHeldHook.Store(nil) }
}

// TryPruneNodesAndSave drops every node for which drop reports true, rebuilding and saving the graph as
// PruneOrphanedNodesAndSave does, and returns how many it dropped with Save's error. When another prune pass holds
// the engine it does nothing and returns ErrPruneBusy. ctx is checked at each node of the rebuild: when it has ended,
// the new graph is dropped, the engine keeps its old graph, nothing is saved, and ctx's error is returned with 0.
func (e *Engine) TryPruneNodesAndSave(ctx context.Context, drop func(key string) bool) (int, error) {
	if !e.VectorEnabled() || e.graph == nil {
		return 0, nil
	}
	if !e.pruneMu.TryLock() {
		return 0, ErrPruneBusy
	}
	defer e.pruneMu.Unlock()
	return e.pruneAndSaveHeld(ctx, staticKeep(func(key string) bool { return !drop(key) }))
}

// TryPruneOrphansAndSave drops every node whose key validKeys does not name, as TryPruneNodesAndSave does: it returns
// ErrPruneBusy when another prune pass holds the engine, and ctx ending at any check drops the rebuilt graph and saves
// nothing. validKeys is called once, while the pass holds the graph lock, so no node can be added between the read
// and the rebuild, and the set cannot go stale while the pass runs (0056 D41, PLAN deviation 14). An error from
// validKeys aborts the pass: nothing is dropped, nothing saved, and the error is returned with 0 (0056 D52).
func (e *Engine) TryPruneOrphansAndSave(ctx context.Context, validKeys func() (map[string]bool, error)) (int, error) {
	if !e.VectorEnabled() || e.graph == nil {
		return 0, nil
	}
	if !e.pruneMu.TryLock() {
		return 0, ErrPruneBusy
	}
	defer e.pruneMu.Unlock()
	return e.pruneAndSaveHeld(ctx, func() (func(key string) bool, error) {
		keys, err := validKeys()
		if err != nil {
			return nil, err
		}
		return func(key string) bool { return keys[key] }, nil
	})
}

// pruneAndSaveHeld is one prune pass: it rebuilds the graph from the nodes the keep test accepts and saves it when any
// node was dropped. keepFor is called once the graph lock is held; its error ends the pass with nothing changed. The
// caller holds pruneMu.
func (e *Engine) pruneAndSaveHeld(ctx context.Context, keepFor func() (func(key string) bool, error)) (int, error) {
	if hook := pruneHeldHook.Load(); hook != nil {
		(*hook)(e)
	}

	e.mu.Lock()
	keep, keepErr := keepFor()
	if keepErr != nil {
		e.mu.Unlock()
		return 0, keepErr
	}
	allKeys := e.graph.Keys()

	// Collect valid nodes with their embeddings
	type nodeEntry struct {
		key string
		vec hnsw.Vector
	}
	var validNodes []nodeEntry
	var pruned int
	for _, key := range allKeys {
		if keep(key) {
			if vec, ok := e.graph.Lookup(key); ok && len(vec) > 0 {
				validNodes = append(validNodes, nodeEntry{key: key, vec: vec})
			}
		} else {
			pruned++
		}
	}

	if pruned > 0 {
		// Rebuild the graph from valid nodes only
		newGraph := createHNSWGraph()
		// ctx is checked before the first node and after each one, so the last check comes just before the rebuilt
		// graph replaces the old one: a ctx that has ended by then still leaves the engine's graph as it was.
		if err := ctx.Err(); err != nil {
			e.mu.Unlock()
			return 0, err
		}
		for _, entry := range validNodes {
			newGraph.Add(hnsw.MakeNode(entry.key, entry.vec))
			if err := ctx.Err(); err != nil {
				e.mu.Unlock()
				return 0, err
			}
		}
		e.graph = newGraph
		e.corrupt.Store(false)
	}
	e.mu.Unlock()

	if pruned > 0 {
		slog.Info("vector engine: pruned orphaned HNSW nodes via rebuild",
			"component", "vector",
			"pruned", pruned,
			"remaining", e.Len())
		if err := e.Save(); err != nil {
			return pruned, err
		}
	}

	return pruned, nil
}

// rebuildGraph extracts all valid node embeddings from the current graph
// and reconstructs it from scratch. This heals corrupt HNSW layer topology
// caused by Delete operations without requiring any embedding API calls.
// MUST be called with e.mu held exclusively (write lock).
func (e *Engine) rebuildGraph() {
	if e.graph == nil {
		e.graph = createHNSWGraph()
		e.corrupt.Store(false)
		return
	}

	// 🛡️ RACE CONDITION FIX: Clear corrupt flag BEFORE processing.
	// If DeleteDocument fires concurrently, it sets it back to true,
	// ensuring the deleted node is picked up in a subsequent rebuild.
	e.corrupt.Store(false)

	keys := e.graph.Keys()
	type nodeEntry struct {
		key string
		vec hnsw.Vector
	}
	var validNodes []nodeEntry
	for _, key := range keys {
		if _, deleted := e.tombstones.Load(key); deleted {
			continue // excluded from the rebuilt graph
		}
		if vec, ok := e.graph.Lookup(key); ok && len(vec) > 0 {
			validNodes = append(validNodes, nodeEntry{key: key, vec: vec})
		}
	}

	newGraph := createHNSWGraph()
	for _, entry := range validNodes {
		newGraph.Add(hnsw.MakeNode(entry.key, entry.vec))
	}
	e.graph = newGraph

	// HNW-7/8: reap redundant bookkeeping. Every tombstoned key was excluded from
	// newGraph, so any tombstone or embedding-hash whose key is absent from the
	// rebuilt graph is dead weight and is dropped — this also reclaims tombstones
	// for ids that were never in the graph (delete-of-absent), which the old
	// per-key delete missed. A tombstone for a key still present (a delete that
	// raced in after the snapshot) is preserved; corrupt is already set, so the
	// next heal re-excludes it.
	e.tombstones.Range(func(key, _ any) bool {
		if k, ok := key.(string); ok {
			if _, inGraph := newGraph.Lookup(k); !inGraph {
				e.tombstones.Delete(k)
			}
		}
		return true
	})
	e.embeddingHashes.Range(func(key, _ any) bool {
		if k, ok := key.(string); ok {
			if _, inGraph := newGraph.Lookup(k); !inGraph {
				e.embeddingHashes.Delete(k)
			}
		}
		return true
	})

	slog.Info("vector engine: self-healing rebuild completed",
		"component", "vector",
		"recovered_nodes", len(validNodes))
}

// healIfCorrupt checks the corruption flag and triggers a self-healing rebuild.
// Persistence is performed after releasing the write lock to avoid deadlocking
// with Save(), which acquires a read lock on the same mutex.
func (e *Engine) healIfCorrupt() {
	if !e.corrupt.Load() {
		return
	}

	e.mu.Lock()
	if !e.corrupt.Load() {
		e.mu.Unlock()
		return
	}

	e.rebuildGraph()
	e.mu.Unlock()

	if e.dbPath != "" {
		e.saveMeta(e.collectTombstones())
		if err := e.Save(); err != nil {
			slog.Warn("vector engine: failed to persist healed graph",
				"component", "vector", "error", err)
		}
	}
}

// Search queries the HNSW index for nearest neighbors to the intent.
// For Gemini, this uses RETRIEVAL_QUERY task type for asymmetric search.
func (e *Engine) Search(ctx context.Context, intent string, k int) ([]string, error) {
	if !e.VectorEnabled() {
		return nil, fmt.Errorf("cannot search: Vector capability is offline")
	}

	// 🛡️ SELF-HEALING: Rebuild graph if previous search detected corruption
	e.healIfCorrupt()

	// 🛡️ ASYMMETRIC EMBEDDING: Mark as query for searching
	queryCtx := WithTaskType(ctx, "RETRIEVAL_QUERY")

	targetVec, err := e.embedder.Embed(queryCtx, intent)
	if err != nil {
		return nil, err
	}

	e.mu.RLock()
	var nodes []hnsw.Node[string]

	// 🛡️ NIL DEREF GUARD: Upstream `github.com/coder/hnsw` had a critical native fault
	// where Delete() removed nodes from layer maps but never trimmed empty layers from the
	// layers slice, leaving nil entry points that cause SIGSEGV during Search traversal. The
	// in-tree package (internal/forks/hnsw) fixes this (HNW-4); the guard stays as defence.
	if e.graph.Len() > 0 {
		func() {
			defer func() {
				if r := recover(); r != nil {
					slog.Warn("vector engine: intercepted native HNSW search panic from corrupt topology, scheduling self-healing rebuild.", "component", "vector", "panic", r)
					e.corrupt.Store(true)
				}
			}()
			nodes = e.graph.Search(targetVec, k*5)
		}()
	}
	e.mu.RUnlock()

	// IDX-2: graph.Search returns candidates in heap order (only index 0 is
	// guaranteed nearest). Score every non-tombstoned node and sort by actual
	// cosine before truncating to k, so the true nearest-k are returned in order.
	scored := make([]ScoredResult, 0, len(nodes))
	for _, n := range nodes {
		if _, deleted := e.tombstones.Load(n.Key); deleted {
			continue
		}
		scored = append(scored, ScoredResult{Key: n.Key, Score: 1.0 - float64(hnsw.CosineDistance(targetVec, n.Value))})
	}
	sort.Slice(scored, func(i, j int) bool { return scored[i].Score > scored[j].Score })
	if len(scored) > k {
		scored = scored[:k]
	}
	var results []string
	var topScore float64
	for i, s := range scored {
		results = append(results, s.Key)
		if i == 0 {
			topScore = s.Score
		}
	}

	// 🛡️ TELEMETRY: Native increment within the mathematical kernel
	telemetry.SearchMetrics.VectorSearches.Add(1)
	if len(nodes) > 0 {
		for {
			oldBits := telemetry.SearchMetrics.TotalConfidenceScore.Load()
			oldScore := math.Float64frombits(oldBits)

			var newScore float64
			if oldScore == 0 {
				newScore = topScore
			} else {
				// EMA: 15% Latest Value + 85% Historic Ceiling
				newScore = (topScore * 0.15) + (oldScore * 0.85)
			}

			newBits := math.Float64bits(newScore)
			if telemetry.SearchMetrics.TotalConfidenceScore.CompareAndSwap(oldBits, newBits) {
				break
			}
		}
	}

	return results, nil
}

// ScoredResult pairs a URN key with its actual cosine similarity score.
type ScoredResult struct {
	Key   string
	Score float64
}

// searchScored is the scoring core: take the intent's vector from the query memo (embedding it on a miss, 0057
// D5, D30) and score the graph's candidates against it.
func (e *Engine) searchScored(ctx context.Context, intent string, k int) ([]ScoredResult, error) {
	if !e.VectorEnabled() {
		return nil, fmt.Errorf("cannot search: Vector capability is offline")
	}

	// 🛡️ SELF-HEALING: Rebuild graph if previous search detected corruption
	e.healIfCorrupt()

	targetVec, err := e.QueryVector(ctx, intent)
	if err != nil {
		return nil, err
	}
	return e.scoreByVector(targetVec, k), nil
}

// scoreByVector computes true cosine for every candidate the HNSW graph returns for targetVec, drops tombstoned
// nodes, sorts by descending score, and truncates to k.
func (e *Engine) scoreByVector(targetVec []float32, k int) []ScoredResult {
	e.mu.RLock()
	var nodes []hnsw.Node[string]
	if e.graph.Len() > 0 {
		// 🛡️ NIL DEREF GUARD: Match Search() panic recovery pattern to prevent
		// unrecovered SIGSEGV from corrupt HNSW layer topology.
		func() {
			defer func() {
				if r := recover(); r != nil {
					slog.Warn("vector engine: intercepted native HNSW SearchWithScores panic from corrupt topology, scheduling self-healing rebuild.", "component", "vector", "panic", r)
					e.corrupt.Store(true)
				}
			}()
			nodes = e.graph.Search(targetVec, k*5)
		}()
	}
	e.mu.RUnlock()

	results := make([]ScoredResult, 0, len(nodes))
	for _, n := range nodes {
		if _, deleted := e.tombstones.Load(n.Key); deleted {
			continue
		}
		cosineScore := 1.0 - float64(hnsw.CosineDistance(targetVec, n.Value))
		results = append(results, ScoredResult{Key: n.Key, Score: cosineScore})
	}
	// IDX-2: sort by actual cosine before truncating (graph order is heap order); equal scores by node key, so
	// the order and the truncation do not depend on the graph's order (0057 D29).
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		return results[i].Key < results[j].Key
	})
	if len(results) > k {
		results = results[:k]
	}
	return results
}

// SearchWithScores queries the HNSW index and returns actual cosine similarity scores
// for every returned node, replacing rank-based approximations with mathematically precise values.
func (e *Engine) SearchWithScores(ctx context.Context, intent string, k int) ([]ScoredResult, error) {
	results, err := e.searchScored(ctx, intent, k)
	if err != nil {
		return nil, err
	}
	recordVectorSearch(results)
	return results, nil
}

// recordVectorSearch counts one scored search and folds its top score into the confidence average.
func recordVectorSearch(results []ScoredResult) {
	telemetry.SearchMetrics.VectorSearches.Add(1)
	if len(results) > 0 {
		for {
			oldBits := telemetry.SearchMetrics.TotalConfidenceScore.Load()
			oldScore := math.Float64frombits(oldBits)

			var newScore float64
			if oldScore == 0 {
				newScore = results[0].Score
			} else {
				// EMA: 15% Latest Value + 85% Historic Ceiling
				newScore = (results[0].Score * 0.15) + (oldScore * 0.85)
			}

			newBits := math.Float64bits(newScore)
			if telemetry.SearchMetrics.TotalConfidenceScore.CompareAndSwap(oldBits, newBits) {
				break
			}
		}
	}
}

// SearchByNode looks up a pre-embedded URN natively within the HNSW graph and computes actual Cosine Distances.
// 🛡️ PERFORMS ZERO API REQUESTS: Fast local execution securely bypassing MCP JSON-RPC timeouts.
func (e *Engine) SearchByNode(ctx context.Context, urn string, k int) ([]ScoredResult, error) {
	if !e.VectorEnabled() {
		return nil, fmt.Errorf("cannot search: Vector capability is offline")
	}

	// 🛡️ SELF-HEALING: Rebuild graph if previous search detected corruption
	e.healIfCorrupt()

	e.mu.RLock()
	targetVec, ok := e.graph.Lookup(urn)
	if !ok {
		e.mu.RUnlock()
		return nil, fmt.Errorf("urn %s not found in vector graph", urn)
	}

	var nodes []hnsw.Node[string]
	if e.graph.Len() > 0 {
		func() {
			defer func() {
				if r := recover(); r != nil {
					slog.Warn("vector engine: intercepted native HNSW SearchByNode panic from corrupt topology, scheduling self-healing rebuild.", "component", "vector", "panic", r)
					e.corrupt.Store(true)
				}
			}()
			nodes = e.graph.Search(targetVec, k*5) // Fetch extra to account for tombstones
		}()
	}
	e.mu.RUnlock()

	results := make([]ScoredResult, 0, len(nodes))
	for _, n := range nodes {
		// Skip self entirely natively
		if n.Key == urn {
			continue
		}
		if _, deleted := e.tombstones.Load(n.Key); deleted {
			continue
		}
		cosineScore := 1.0 - float64(hnsw.CosineDistance(targetVec, n.Value))
		results = append(results, ScoredResult{Key: n.Key, Score: cosineScore})
	}
	// IDX-2 (HNW-1): graph.Search returns heap order, not nearest-first. Sort by
	// actual cosine before truncating so callers get the true top-k.
	sort.Slice(results, func(i, j int) bool { return results[i].Score > results[j].Score })
	if len(results) > k {
		results = results[:k]
	}

	telemetry.SearchMetrics.VectorSearches.Add(1)
	if len(results) > 0 {
		for {
			oldBits := telemetry.SearchMetrics.TotalConfidenceScore.Load()
			oldScore := math.Float64frombits(oldBits)

			var newScore float64
			if oldScore == 0 {
				newScore = results[0].Score
			} else {
				// EMA: 15% Latest Value + 85% Historic Ceiling
				newScore = (results[0].Score * 0.15) + (oldScore * 0.85)
			}

			newBits := math.Float64bits(newScore)
			if telemetry.SearchMetrics.TotalConfidenceScore.CompareAndSwap(oldBits, newBits) {
				break
			}
		}
	}

	return results, nil
}
