package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/dgraph-io/badger/v4"

	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// This file is on 0056 D43's exclusion list: the one-time boot sweep of record
// 0056 (row D41) must name the legacy key prefix and the four removed tools.

const (
	// legacySweepMarker is written once the Badger half of the sweep has succeeded.
	legacySweepMarker = "migration:0056:legacy_data"
	// legacyVectorSweepMarker is written once the HNSW half has run with the vector engine enabled.
	legacyVectorSweepMarker = "migration:0056:legacy_vector"
	// legacySynergyPrefix holds the intent→tool synergy counters, written with no TTL and read by nothing now.
	legacySynergyPrefix = "synergy:"
	// legacyNativeServer is the server name of magictools' own tool records.
	legacyNativeServer = "magictools"
	// legacyFailNodePrefix keys the HNSW nodes the removed feedback loop wrote for failed calls.
	legacyFailNodePrefix = "fail:"
)

// legacyNativeTools are the four native tool records the pipeline toolset left in Badger, Bleve and HNSW.
var legacyNativeTools = map[string]bool{
	legacyNativeServer + ":execute_pipeline":          true,
	legacyNativeServer + ":validate_pipeline_step":    true,
	legacyNativeServer + ":cross_server_quality_gate": true,
	legacyNativeServer + ":generate_audit_report":     true,
}

// sweepLegacyData runs the Badger half of the 0056 boot sweep at store open: it deletes every synergy: key and
// the four old native tool records (through the path PurgeStaleServerTools uses), then writes a marker. With the
// marker present it does nothing; a failed sweep writes no marker and runs again at the next open.
func (s *Store) sweepLegacyData() {
	if err := s.sweepLegacyDataOnce(); err != nil {
		slog.Warn("database: 0056 legacy data sweep failed; it runs again at the next open", "error", err)
	}
}

func (s *Store) sweepLegacyDataOnce() error {
	if s == nil || s.DB == nil {
		return nil
	}
	done, err := s.markerPresent(legacySweepMarker)
	if err != nil || done {
		return err
	}
	deleted, err := s.deletePrefix(legacySynergyPrefix)
	if err != nil {
		return err
	}
	if err := s.purgeServerToolsWhere(legacyNativeServer, func(urn string) bool { return legacyNativeTools[urn] }); err != nil {
		return err
	}
	if err := s.writeMarker(legacySweepMarker); err != nil {
		return err
	}
	slog.Info("database: 0056 legacy data sweep complete", "synergy_keys_deleted", deleted)
	return nil
}

// isLegacyVectorNode reports the nodes the by-name pass of the sweep drops: every fail: node and the four old native
// tools'. It names them rather than testing them against the tool: keys, so a node a concurrent sync adds after a key
// set was read is never dropped (0056 D41, deviation 13 (d)); any other orphan is the orphan pass's, which runs only
// while no sync is running (deviation 14).
func isLegacyVectorNode(key string) bool {
	return strings.HasPrefix(key, legacyFailNodePrefix) || legacyNativeTools[key]
}

// errNoToolKeys refuses an orphan pass over an empty tool: key set, which would drop the whole graph (0056 D52).
var errNoToolKeys = errors.New("no tool: record found; the orphan pass will not prune the whole graph")

// readToolKeys reads the URN of every tool: record with a key-only scan and returns the read's error, unlike
// GetAllToolURNs (0056 D52). A test replaces it to plant a read failure.
var readToolKeys = func(s *Store) (map[string]bool, error) {
	urns := make(map[string]bool)
	err := s.DB.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.PrefetchValues = false
		it := txn.NewIterator(opts)
		defer it.Close()
		prefix := []byte("tool:")
		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			urns[string(it.Item().Key()[len(prefix):])] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return urns, nil
}

// orphanPassKeys is the key set the orphan pass keeps: readToolKeys' result, or an error when the read failed or
// found no tool: record (0056 D52).
func (s *Store) orphanPassKeys() (map[string]bool, error) {
	keys, err := readToolKeys(s)
	if err != nil {
		return nil, err
	}
	if len(keys) == 0 {
		return nil, errNoToolKeys
	}
	return keys, nil
}

// pruneOrphanVectorNodes is the full orphan pass of 0056 D41 (owner ruling 2026-12-26, "Both: by-name now, plus a
// full orphan pass only when no sync is running"; PLAN deviation 14). It waits until no sync holds the store's
// tool-sync gate, or ctx ends, then drops every node no tool: record names. The key set is read while the pass holds
// the engine's graph lock, so it cannot go stale while the pass runs. A sync that begins during the pass cancels it:
// the pass then drops nothing, saves nothing and returns an error whose cause is errToolSyncStarted.
func (s *Store) pruneOrphanVectorNodes(ctx context.Context, e *vector.Engine) (int, error) {
	passCtx, done, err := s.toolSync.startOrphanPass(ctx)
	if err != nil {
		return 0, err
	}
	defer done()
	pruned, err := e.TryPruneOrphansAndSave(passCtx, s.orphanPassKeys)
	if err != nil && errors.Is(context.Cause(passCtx), errToolSyncStarted) {
		return pruned, fmt.Errorf("%w: %w", errToolSyncStarted, err)
	}
	return pruned, err
}

// SweepLegacyVectorNodes runs the HNSW half of the 0056 boot sweep, in the background after boot (owner ruling
// 2026-12-26, "Run it in the background after boot"): one pass drops every fail: node and the nodes of the four old
// native tools; then, once no sync is running, a full orphan pass drops every node no tool: record names (PLAN
// deviation 14). It returns the number of nodes both pruned, and writes a marker only after both passes completed with
// the engine enabled, each rebuilt graph, if any, saved. With the engine absent or disabled, or before the Badger
// half's marker is present, it does nothing and runs at the next boot. It writes no marker either when a save fails,
// when another prune pass holds the engine (vector.ErrPruneBusy), when ctx ends before the marker is written, when a
// sync begins during the orphan pass, or when the orphan pass's key set is refused (0056 D52); a pass cancelled
// mid-rebuild leaves the engine's graph as it was.
func (s *Store) SweepLegacyVectorNodes(ctx context.Context, e *vector.Engine) int {
	if s == nil || s.DB == nil || e == nil || !e.VectorEnabled() {
		return 0
	}
	done, err := s.markerPresent(legacyVectorSweepMarker)
	if err != nil {
		slog.Warn("database: 0056 legacy vector sweep could not read its marker", "error", err)
		return 0
	}
	if done {
		return 0
	}
	badgerDone, err := s.markerPresent(legacySweepMarker)
	if err != nil || !badgerDone {
		slog.Warn("database: 0056 legacy vector sweep waits for the Badger half; it runs again at the next boot", "error", err)
		return 0
	}
	pruned, err := e.TryPruneNodesAndSave(ctx, isLegacyVectorNode)
	switch {
	case errors.Is(err, vector.ErrPruneBusy):
		slog.Info("database: 0056 legacy vector sweep skipped: another prune pass holds the engine; it runs again at the next boot")
		return 0
	case err != nil && ctx.Err() != nil:
		slog.Info("database: 0056 legacy vector sweep cancelled; it runs again at the next boot", "error", err)
		return pruned
	case err != nil:
		slog.Warn("database: 0056 legacy vector sweep could not save the rebuilt graph; it runs again at the next boot", "error", err)
		return pruned
	}
	// The orphan pass checks ctx before it waits, so a ctx ended by now writes no marker.
	orphans, err := s.pruneOrphanVectorNodes(ctx, e)
	pruned += orphans
	switch {
	case errors.Is(err, vector.ErrPruneBusy):
		slog.Info("database: 0056 orphan pass skipped: another prune pass holds the engine; the sweep runs again at the next boot")
		return pruned
	case errors.Is(err, errToolSyncStarted):
		slog.Info("database: 0056 orphan pass stopped: a sync began; the sweep runs again at the next boot", "error", err)
		return pruned
	case err != nil && ctx.Err() != nil:
		slog.Info("database: 0056 orphan pass cancelled; the sweep runs again at the next boot", "error", err)
		return pruned
	case err != nil:
		slog.Warn("database: 0056 orphan pass refused its key set or could not save its graph; the sweep runs again at the next boot", "error", err)
		return pruned
	}
	if err := ctx.Err(); err != nil {
		slog.Info("database: 0056 legacy vector sweep cancelled before its marker; it runs again at the next boot", "vector_nodes_pruned", pruned)
		return pruned
	}
	if err := s.writeMarker(legacyVectorSweepMarker); err != nil {
		slog.Warn("database: 0056 legacy vector sweep marker not written; the pass runs again at the next boot", "error", err)
		return pruned
	}
	slog.Info("database: 0056 legacy vector sweep complete", "vector_nodes_pruned", pruned)
	return pruned
}

func (s *Store) markerPresent(key string) (bool, error) {
	err := s.DB.View(func(txn *badger.Txn) error {
		_, gErr := txn.Get([]byte(key))
		return gErr
	})
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, badger.ErrKeyNotFound):
		return false, nil
	default:
		return false, err
	}
}

func (s *Store) writeMarker(key string) error {
	return s.update(func(txn *badger.Txn) error {
		return txn.Set([]byte(key), []byte(time.Now().UTC().Format(time.RFC3339)))
	})
}

// deletePrefix deletes every key under prefix as one admitted write and returns how many it deleted.
func (s *Store) deletePrefix(prefix string) (int, error) {
	var keys [][]byte
	err := s.DB.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.PrefetchValues = false
		it := txn.NewIterator(opts)
		defer it.Close()
		p := []byte(prefix)
		for it.Seek(p); it.ValidForPrefix(p); it.Next() {
			keys = append(keys, it.Item().KeyCopy(nil))
		}
		return nil
	})
	if err != nil || len(keys) == 0 {
		return 0, err
	}
	err = s.write(func() error {
		wb := s.DB.NewWriteBatch()
		for _, key := range keys {
			if dErr := wb.Delete(key); dErr != nil {
				wb.Cancel()
				return dErr
			}
		}
		return wb.Flush()
	})
	if err != nil {
		return 0, err
	}
	return len(keys), nil
}
