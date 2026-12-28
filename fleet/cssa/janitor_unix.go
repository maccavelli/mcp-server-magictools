//go:build !windows

package cssa

import (
	"io/fs"
	"os"
	"syscall"
)

// ownedByUser reports whether fi's owner is this process's user.
func ownedByUser(fi fs.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Getuid() //nolint:gosec // G115: a user ID fits an int
}
