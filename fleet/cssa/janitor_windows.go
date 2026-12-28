//go:build windows

package cssa

import "io/fs"

// ownedByUser is false on Windows: the collector's endpoint there is a named
// pipe, never a temp-fallback socket directory, so the janitor follows no
// endpoint (row A35).
func ownedByUser(fs.FileInfo) bool { return false }
