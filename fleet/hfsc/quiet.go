package hfsc

import "io"

// discard ends a best-effort cleanup step (closing a handle, removing a
// staging or temp file) on a path whose outcome is already decided; its error
// cannot change that outcome, and a leftover is reclaimed by recovery or the
// sweep.
func discard(err error) {
	if err != nil {
		return
	}
}

func closeQuiet(c io.Closer) { discard(c.Close()) }
