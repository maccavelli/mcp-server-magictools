package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ResetLockFile is the lock held for a force reset. ConfigStore locks only
// Paths.Config + ".lock", which covers the primary file. A reset replaces
// every target in the config directory, so it takes this separate directory
// lock with the same lockFile primitive.
const ResetLockFile = "reset.lock"

// ResetTarget is one path a force reset may replace with Data.
type ResetTarget struct {
	Path string
	Data []byte
}

// resetClock stamps backup names. Tests replace it so two resets in one
// second are deterministic.
var resetClock = time.Now

// ForceReset backs up each existing target into dir, then replaces every
// target. Backup names are {base}.{UTC second}.{seq}.bak. seq starts at 0
// and increases while that name is taken, and the write is O_EXCL, so an
// earlier backup is never overwritten. A symlink or directory is refused
// before any backup or replacement. If a later replacement fails, targets
// already replaced are restored from their backups in reverse order and the
// error is returned. An absent target has nothing to back up and is created.
// A backup that cannot be written returns before any replacement.
func ForceReset(dir string, targets []ResetTarget) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	if err := rejectResetTargets(targets); err != nil {
		return err
	}

	lock, err := lockFile(filepath.Join(dir, ResetLockFile))
	if err != nil {
		return fmt.Errorf("acquire reset lock: %w", err)
	}
	defer func() {
		_ = lock.unlock() //nolint:errcheck // best-effort lock release
	}()

	// Re-check under the lock so a target swapped in after the first look
	// is still refused before any backup.
	if err := rejectResetTargets(targets); err != nil {
		return err
	}

	backups, err := backupResetTargets(dir, targets)
	if err != nil {
		return err
	}
	return replaceResetTargets(targets, backups)
}

func rejectResetTargets(targets []ResetTarget) error {
	for _, target := range targets {
		if err := rejectResetTarget(target.Path); err != nil {
			return err
		}
	}
	return nil
}

func rejectResetTarget(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("inspect reset target %s: %w", path, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("init refuses symlink reset target %s", path)
	}
	if info.IsDir() {
		return fmt.Errorf("init refuses directory reset target %s", path)
	}
	return nil
}

func backupResetTargets(dir string, targets []ResetTarget) ([]string, error) {
	backups := make([]string, len(targets))
	for i, target := range targets {
		data, err := os.ReadFile(target.Path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read reset target %s: %w", target.Path, err)
		}
		full, err := writeResetBackup(dir, target.Path, data)
		if err != nil {
			return nil, err
		}
		backups[i] = full
	}
	return backups, nil
}

func writeResetBackup(dir, path string, data []byte) (string, error) {
	base := filepath.Base(path)
	stamp := resetClock().UTC().Format("20060102T150405Z")
	for seq := 0; seq < 10000; seq++ {
		name := fmt.Sprintf("%s.%s.%d.bak", base, stamp, seq)
		full := filepath.Join(dir, name)
		existed, err := writeExclusiveOwnerFile(full, data)
		if err != nil {
			return "", fmt.Errorf("write backup %s: %w", name, err)
		}
		if existed {
			continue
		}
		return full, nil
	}
	return "", fmt.Errorf("backup names exhausted for %s", base)
}

func writeExclusiveOwnerFile(path string, data []byte) (bool, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600) //nolint:gosec // backup path is built inside the config directory
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return true, nil
		}
		return false, err
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.Remove(path) //nolint:errcheck // drop a partial backup
		}
	}()
	if err := f.Chmod(0600); err != nil {
		_ = f.Close() //nolint:errcheck // close after chmod failure
		return false, err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close() //nolint:errcheck // close after write failure
		return false, err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close() //nolint:errcheck // close after sync failure
		return false, err
	}
	if err := f.Close(); err != nil {
		return false, err
	}
	keep = true
	return false, nil
}

func replaceResetTargets(targets []ResetTarget, backups []string) error {
	replaced := make([]int, 0, len(targets))
	for i, target := range targets {
		if err := atomicWriteFile(target.Path, target.Data); err != nil {
			if rerr := restoreResetTargets(targets, backups, replaced); rerr != nil {
				return fmt.Errorf("replace %s: %w; restore: %w", target.Path, err, rerr)
			}
			return fmt.Errorf("replace %s: %w", target.Path, err)
		}
		if backups[i] != "" {
			replaced = append(replaced, i)
		}
	}
	return nil
}

func restoreResetTargets(targets []ResetTarget, backups []string, replaced []int) error {
	var errs []error
	for i := len(replaced) - 1; i >= 0; i-- {
		idx := replaced[i]
		data, err := os.ReadFile(backups[idx])
		if err != nil {
			errs = append(errs, fmt.Errorf("read backup %s: %w", backups[idx], err))
			continue
		}
		if err := atomicWriteFile(targets[idx].Path, data); err != nil {
			errs = append(errs, fmt.Errorf("restore %s: %w", targets[idx].Path, err))
		}
	}
	return errors.Join(errs...)
}
