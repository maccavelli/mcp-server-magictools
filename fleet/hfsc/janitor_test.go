package hfsc

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// deadInstance writes an instance directory with an unlocked LOCK, as a
// crashed process leaves it, holding one publication record that expires at
// expires (none when expires is zero).
func deadInstance(t *testing.T, root, id string, expires time.Time) string {
	t.Helper()
	dir := filepath.Join(root, "instances", id)
	for _, sub := range []string{"staging", "objects/sha256", "pubs", "journal", "run"} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(sub)), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "LOCK"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !expires.IsZero() {
		rec := `{"id":"` + id + `","expiresAt":"` + expires.UTC().Format(time.RFC3339) + `"}`
		if err := os.WriteFile(filepath.Join(dir, "pubs", id+".json"), []byte(rec), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestDeadInstanceReclaimed (row S12): a dead instance is reclaimed at once
// when it holds no unexpired publication, or once it is older than its longest
// TTL plus 10 minutes; a locked instance is never touched.
func TestDeadInstanceReclaimed(t *testing.T) {
	s, env := newTestStore(t, nil)
	now := env.clock.now()
	live, err := newStore(context.Background(), env.opts, env.hooks, "")
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	root := env.opts.Root
	empty := deadInstance(t, root, "0000000000000000000000000000000a", time.Time{})
	expired := deadInstance(t, root, "0000000000000000000000000000000b", now.Add(-time.Minute))
	young := deadInstance(t, root, "0000000000000000000000000000000c", now.Add(time.Hour))
	old := deadInstance(t, root, "0000000000000000000000000000000d", now.Add(time.Hour))
	ancient := now.Add(-(24*time.Hour + 11*time.Minute))
	if err := os.Chtimes(filepath.Join(old, "LOCK"), ancient, ancient); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(young, "LOCK"), now, now); err != nil {
		t.Fatal(err)
	}
	s.reclaimDead()
	for _, gone := range []string{empty, expired, old} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Errorf("dead instance %s not reclaimed: %v", filepath.Base(gone), err)
		}
	}
	if _, err := os.Stat(young); err != nil {
		t.Errorf("young dead instance with an unexpired publication removed: %v", err)
	}
	if _, err := os.Stat(live.instDir); err != nil {
		t.Fatalf("a locked instance was removed: %v", err)
	}
	ingest(t, live, []byte("still alive"), textSpec(t))
}
