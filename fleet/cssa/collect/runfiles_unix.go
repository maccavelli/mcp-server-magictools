//go:build unix

package collect

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"syscall"
)

// ensureRunDir makes the run directory 0700, or checks the one that exists:
// a directory, not a link, owned by this user, mode 0700. One that is not
// fails closed; it is never chmod-ed (row A20).
func ensureRunDir(dir string) error {
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}
	if fi.Mode().Perm() != 0o700 {
		return fmt.Errorf("the run directory's mode is %o, want 0700", fi.Mode().Perm())
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Getuid() {
		return errors.New("the run directory has another owner")
	}
	return nil
}

// retryableRename is false on Unix: an open reader never refuses a rename
// over its file.
func retryableRename(error) bool { return false }

// replaceFile renames tmp over final: rename(2) already has the semantics the
// Windows twin asks for, so it never falls back.
func replaceFile(tmp, final string, _ func()) error { return os.Rename(tmp, final) }

// createPrivate creates path with O_CREAT|O_EXCL at 0600 and writes data:
// an existing file fails closed, and the mode is never changed after the
// write (row A20). created, a test seam, sees the file just opened.
func createPrivate(path string, data []byte, created func(string)) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: the collector's own run directory, never a caller's path
	if err != nil {
		return err
	}
	if created != nil {
		created(path)
	}
	_, werr := f.Write(data)
	if werr == nil {
		werr = f.Sync()
	}
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		discard(os.Remove(path))
		return werr
	}
	return nil
}
