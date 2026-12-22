package remote

// discard ends a best-effort cleanup step (closing a connection or a spool
// file, aborting an upload that already failed) whose error cannot change
// the outcome already decided.
func discard(err error) {
	if err != nil {
		return
	}
}
