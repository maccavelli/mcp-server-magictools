//go:build unix

package hfsc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

func fd(f *os.File) int { return int(f.Fd()) } //nolint:gosec // G115: a file descriptor fits an int

// lockFile takes an exclusive advisory lock without waiting (flock).
func lockFile(f *os.File) error { return unix.Flock(fd(f), unix.LOCK_EX|unix.LOCK_NB) }

func unlockFile(f *os.File) error { return unix.Flock(fd(f), unix.LOCK_UN) }

func diskFree(dir string) (free, total uint64, err error) {
	var st unix.Statfs_t
	if err := unix.Statfs(dir, &st); err != nil {
		return 0, 0, err
	}
	bs := uint64(st.Bsize) //nolint:gosec,unconvert // G115: the block size is positive; its type differs by OS
	return st.Bavail * bs, st.Blocks * bs, nil
}

// checkRootDir refuses a root that is not a directory, is a symbolic link, is
// owned by another UID, or grants any group or other permission (row S1).
func checkRootDir(root string, uid int) error {
	fi, err := os.Lstat(root)
	if err != nil {
		return err
	}
	switch {
	case fi.Mode()&fs.ModeSymlink != 0 || !fi.IsDir():
		return fmt.Errorf("%w: root is not a directory", ErrInvalid)
	case fi.Mode().Perm()&0o077 != 0:
		return fmt.Errorf("%w: root mode %o grants other users access", ErrInvalid, fi.Mode().Perm())
	case fileUID(fi) != uid:
		return fmt.Errorf("%w: root has another owner", ErrInvalid)
	}
	return nil
}

func fileUID(fi fs.FileInfo) int {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return int(st.Uid)
	}
	return -1
}

func syncDir(r *os.Root, dir string) error {
	f, err := r.Open(filepath.Clean(dir))
	if err != nil {
		return err
	}
	serr := f.Sync()
	return errors.Join(serr, f.Close())
}

func linkUnsupported(err error) bool {
	return errors.Is(err, errors.ErrUnsupported) || errors.Is(err, unix.ENOTSUP) || errors.Is(err, unix.EOPNOTSUPP)
}

// retryableRemove: Unix unlinks a file with open handles.
func retryableRemove(error) bool { return false }
