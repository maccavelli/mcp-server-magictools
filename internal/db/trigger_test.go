package db

import (
	"context"
	"maps"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dgraph-io/badger/v4"
)

func TestTriggers(t *testing.T) {
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open store: %v", err)
	}
	defer s.Close()

	// 1. Save Triggers
	if err := s.SaveTrigger("refactor", "go-modernizer"); err != nil {
		t.Fatalf("SaveTrigger failed: %v", err)
	}
	if err := s.SaveTrigger("git", "glab"); err != nil {
		t.Fatalf("SaveTrigger failed: %v", err)
	}

	// 2. Get Triggers
	triggers, err := s.GetTriggers()
	if err != nil {
		t.Fatalf("GetTriggers failed: %v", err)
	}
	if len(triggers) != 2 {
		t.Errorf("expected 2 triggers, got %d", len(triggers))
	}
	if triggers["refactor"] != "go-modernizer" {
		t.Errorf("expected go-modernizer, got %s", triggers["refactor"])
	}

	// 3. Analyze Intent
	// Word boundaries test
	servers := s.AnalyzeIntent(context.Background(), "Can you refactor this code?")
	if len(servers) != 1 || servers[0] != "go-modernizer" {
		t.Errorf("expected [go-modernizer], got %v", servers)
	}

	// Match multiple
	servers = s.AnalyzeIntent(context.Background(), "refactor this and push to git")
	if len(servers) != 2 {
		t.Errorf("expected 2 servers, got %d (%v)", len(servers), servers)
	}

	// No match
	servers = s.AnalyzeIntent(context.Background(), "hello world")
	if len(servers) != 0 {
		t.Errorf("expected 0 servers, got %v", servers)
	}

	// Case insensitivity
	servers = s.AnalyzeIntent(context.Background(), "REFACTOR")
	if len(servers) != 1 || servers[0] != "go-modernizer" {
		t.Errorf("expected [go-modernizer] (case insensitive), got %v", servers)
	}
}

// defaultTriggerSet is the set a fresh store holds after seeding.
func defaultTriggerSet(t *testing.T) map[string]string {
	t.Helper()
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.PopulateDefaultTriggers()
	want, err := s.GetTriggers()
	if err != nil {
		t.Fatal(err)
	}
	if len(want) == 0 {
		t.Fatal("seeding a fresh store stored no trigger")
	}
	return want
}

// staleTriggerStore is a store as an earlier release might leave it: keys no default holds, and a default key with
// another server.
func staleTriggerStore(t *testing.T) *Store {
	t.Helper()
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	for _, kw := range []string{"atlas", "zephyr", "memory", "remember", "context", "git"} {
		if err := s.SaveTrigger(kw, "atlas"); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

// TestPopulateDefaultTriggersReplacesSet is 0062 row RC20: seeding replaces the stored set, and touches no key
// outside it.
func TestPopulateDefaultTriggersReplacesSet(t *testing.T) {
	want := defaultTriggerSet(t)
	s := staleTriggerStore(t)
	const other = "triggerless:keep"
	if err := s.SaveWithTTL(other, []byte("v"), time.Hour); err != nil {
		t.Fatal(err)
	}

	s.PopulateDefaultTriggers()

	got, err := s.GetTriggers()
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(got, want) {
		t.Errorf("FAIL [RC20] stored triggers %v, want exactly the defaults %v", got, want)
	}
	if err := s.DB.View(func(txn *badger.Txn) error {
		_, err := txn.Get([]byte(other))
		return err
	}); err != nil {
		t.Errorf("FAIL [RC20] the key %q outside trigger: is gone: %v", other, err)
	}
}

// TestPopulateDefaultTriggersConcurrent is 0062 row RC40: two replacements of one stale set both succeed. Both
// transactions are held after their read until the other has read too, so their commits always conflict.
func TestPopulateDefaultTriggersConcurrent(t *testing.T) {
	want := defaultTriggerSet(t)
	s := staleTriggerStore(t)

	var reads atomic.Int32
	bothRead := make(chan struct{})
	hook := func() {
		switch reads.Add(1) {
		case 1:
			<-bothRead
		case 2:
			close(bothRead)
		}
	}
	s.triggerHook.Store(&hook)

	errs := make(chan error, 2)
	for range 2 {
		go func() { errs <- s.replaceTriggers(defaultTriggers()) }()
	}
	for range 2 {
		if err := <-errs; err != nil {
			t.Errorf("FAIL [RC40] a concurrent replacement failed: %v", err)
		}
	}
	if n := reads.Load(); n < 3 {
		t.Errorf("FAIL [RC40] %d reads, want at least 3: no run conflicted and retried", n)
	}
	got, err := s.GetTriggers()
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(got, want) {
		t.Errorf("FAIL [RC40,RC20] stored triggers %v, want exactly the defaults %v", got, want)
	}
}
