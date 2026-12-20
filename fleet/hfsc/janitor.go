package hfsc

import (
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// reclaimDead is the janitor of section 4 (rows S12, S14). Holding
// janitor.lock, it removes each dead instance directory (its LOCK free) that
// holds no unexpired publication, or that is older than the longest TTL plus
// 10 minutes. A locked instance is never touched.
func (s *Store) reclaimDead() {
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return
	}
	jl, err := s.ns.OpenFile("janitor.lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return
	}
	defer closeQuiet(jl)
	if lockFile(jl) != nil {
		return
	}
	defer func() { discard(unlockFile(jl)) }()
	inst, err := s.ns.OpenRoot("instances")
	if err != nil {
		return
	}
	defer closeQuiet(inst)
	names, err := listNames(inst, ".")
	if err != nil {
		return
	}
	now := s.clock()
	for _, name := range names {
		if name == s.instID || !isHexID(name) {
			continue
		}
		age, dead := probeDead(inst, name, now)
		if !dead {
			continue
		}
		if age <= s.maxTTL+deadGrace && hasUnexpired(inst, name, now) {
			continue
		}
		s.reclaimSocketDir(inst, name)
		if err := inst.RemoveAll(name); err == nil {
			s.emit(Event{Kind: EventInstanceReclaimed})
		}
	}
}

// probeDead reports whether an instance's LOCK is free, and the age of the
// LOCK file. The probe's own lock is released before it returns.
func probeDead(inst *os.Root, name string, now time.Time) (time.Duration, bool) {
	rel := filepath.Join(name, "LOCK")
	fi, err := inst.Lstat(rel)
	if err != nil || !fi.Mode().IsRegular() {
		return 0, false
	}
	f, err := inst.OpenFile(rel, os.O_RDWR, 0)
	if err != nil {
		return 0, false
	}
	defer closeQuiet(f)
	if lockFile(f) != nil {
		return 0, false
	}
	discard(unlockFile(f))
	return now.Sub(fi.ModTime()), true
}

func hasUnexpired(inst *os.Root, name string, now time.Time) bool {
	names, err := listNames(inst, path.Join(name, "pubs"))
	if err != nil {
		return false
	}
	for _, n := range names {
		if !strings.HasSuffix(n, ".json") {
			continue
		}
		var p struct {
			ExpiresAt time.Time `json:"expiresAt"`
		}
		if readJSON(inst, path.Join(name, "pubs", n), &p, 1<<20) == nil && now.Before(p.ExpiresAt) {
			return true
		}
	}
	return false
}

// reclaimSocketDir removes a dead instance's temp-fallback socket directory,
// recorded in its run/endpoint, only after the checks of section 4: a direct
// child of os.TempDir() named by the fallback pattern, not a symbolic link, a
// directory owned by this UID with mode 0700. It removes the socket, then the
// empty directory, and nothing else; anything that fails a check, or a
// directory not empty afterwards, is left and counted (row S14).
func (s *Store) reclaimSocketDir(inst *os.Root, name string) {
	rel := filepath.Join(name, "run", "endpoint")
	f, fi, err := openLeaf(inst, filepath.ToSlash(rel))
	if err != nil {
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, maxEndpoint+1))
	discard(f.Close())
	if err != nil || fi.Size() > maxEndpoint || len(data) > maxEndpoint {
		s.janitorLeft.Add(1)
		return
	}
	dir := strings.TrimSpace(string(data))
	if !s.socketDirOK(dir) {
		s.janitorLeft.Add(1)
		return
	}
	sock := filepath.Join(dir, "broker.sock")
	if si, err := os.Lstat(sock); err == nil && si.Mode()&fs.ModeSocket != 0 {
		discard(os.Remove(sock))
	}
	if err := os.Remove(dir); err != nil {
		s.janitorLeft.Add(1)
	}
}

func (s *Store) socketDirOK(dir string) bool {
	if !filepath.IsAbs(dir) || filepath.Dir(dir) != filepath.Clean(s.h.tempDir()) {
		return false
	}
	base := filepath.Base(dir)
	digits, ok := strings.CutPrefix(base, "hfsc-")
	if !ok || digits == "" || strings.Trim(digits, "0123456789") != "" {
		return false
	}
	li, err := os.Lstat(dir)
	if err != nil || li.Mode()&fs.ModeSymlink != 0 {
		return false
	}
	fi, err := os.Stat(dir)
	if err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
		return false
	}
	return fileUID(fi) == s.h.ownUID()
}
