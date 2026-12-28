package cssa

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/lock"
)

// The janitor's names and its age guard (rows A35, K8).
const (
	janitorLockName = "janitor.lock"
	instancesDir    = "instances"
	// tempPrefix is the temp-fallback socket directory's prefix: the
	// collector's endpoint name, "cssa", with ipc's "-" (0044 row G78).
	tempPrefix = "cssa-"
	// locklessAge is how long a directory with no LOCK must have been still
	// before the janitor reclaims it: a starting instance is younger.
	locklessAge = 10 * time.Minute
)

// removeHook, when set, is called with each path the janitor or Shutdown's
// drain removes, in order: a test seam (janitor_export_test.go). Production
// leaves it nil.
var removeHook atomic.Pointer[func(path string)]

// reclaimHook, when set, is called with each instance directory the janitor
// considers, before its probe: a test seam (janitor_export_test.go).
var reclaimHook atomic.Pointer[func(dir string)]

func removed(path string) {
	if f := removeHook.Load(); f != nil {
		(*f)(path)
	}
}

// removeInstanceDir removes an instance directory with its LOCK last (row
// K8): every entry but LOCK, then LOCK, then the directory. A removal cut
// short, by a crash or by a file a Windows reader holds, leaves LOCK, which
// the janitor reclaims once it is free. An entry that cannot be removed stops
// the removal before LOCK.
func removeInstanceDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, ent := range entries {
		if ent.Name() == lock.Name {
			continue
		}
		p := filepath.Join(dir, ent.Name())
		if err := os.RemoveAll(p); err != nil {
			return err
		}
		removed(p)
	}
	p := filepath.Join(dir, lock.Name)
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	removed(p)
	if err := os.Remove(dir); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	removed(dir)
	return nil
}

// newestChange is the latest modification time of dir and its entries.
func newestChange(dir string) (time.Time, error) {
	fi, err := os.Lstat(dir)
	if err != nil {
		return time.Time{}, err
	}
	newest := fi.ModTime()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return time.Time{}, err
	}
	for _, ent := range entries {
		info, err := ent.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(newest) {
			newest = info.ModTime()
		}
	}
	return newest, nil
}

// tempFallback returns the temp-fallback socket directory an instance's
// run/endpoint names, when it is a cssa- directory directly under the temp
// directory, owned by the user (row A35); otherwise "".
func tempFallback(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "run", "endpoint")) //nolint:gosec // G304: a file under the engine's own root
	if err != nil {
		return ""
	}
	bound := filepath.Clean(strings.TrimSpace(string(b)))
	if !filepath.IsAbs(bound) || filepath.Dir(bound) != filepath.Clean(os.TempDir()) || !strings.HasPrefix(filepath.Base(bound), tempPrefix) {
		return ""
	}
	fi, err := os.Lstat(bound)
	if err != nil || !fi.IsDir() || !ownedByUser(fi) {
		return ""
	}
	return bound
}

// reclaim removes one dead instance directory (rows A35, K8): one whose LOCK
// is free; or one with no LOCK whose LOCK.new is absent or free and whose
// newest entry is older than locklessAge on the engine's clock. A held LOCK,
// a held LOCK.new, or a younger lockless directory is never touched.
func (e *Engine) reclaim(dir string) {
	if f := reclaimHook.Load(); f != nil {
		(*f)(dir)
	}
	present, free := lock.Probe(dir, lock.Name)
	switch {
	case present && !free:
		return
	case !present:
		if np, nfree := lock.Probe(dir, lock.NewName); np && !nfree {
			return
		}
		newest, err := newestChange(dir)
		if err != nil || e.clock.Now().Sub(newest) <= locklessAge {
			return
		}
	}
	if temp := tempFallback(dir); temp != "" {
		if err := os.RemoveAll(temp); err == nil {
			removed(temp)
		}
	}
	if err := removeInstanceDir(dir); err != nil {
		e.diag(LevelWarnNumber, "janitor: "+err.Error())
	}
}

// janitor reclaims dead instance directories once, in Run, after the
// engine's own LOCK is held (rows A35, K8). It takes <root>/janitor.lock
// without waiting, so one janitor runs at a time, and skips the engine's own
// directory.
func (e *Engine) janitor() {
	defer func() {
		e.janitorRuns.Add(1)
		if e.janitorDone != nil {
			e.janitorDone()
		}
	}()
	jl, err := lock.TakeFile(filepath.Join(e.root, janitorLockName))
	if err != nil {
		// Another engine's janitor holds the lock: it does this pass. Any other
		// failure leaves dead directories unreclaimed, so it is logged once.
		if !errors.Is(err, lock.ErrHeld) {
			e.diag(LevelWarnNumber, "janitor: "+err.Error())
		}
		return
	}
	defer func() {
		if err := jl.Release(); err != nil {
			e.emergency("janitor lock: " + err.Error())
		}
	}()
	entries, err := os.ReadDir(filepath.Join(e.root, instancesDir))
	if err != nil {
		return
	}
	for _, ent := range entries {
		if !ent.IsDir() || ent.Name() == e.src.InstanceID {
			continue
		}
		e.reclaim(filepath.Join(e.root, instancesDir, ent.Name()))
	}
}
