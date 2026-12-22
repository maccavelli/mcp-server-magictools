package broker

// discard ends a best-effort cleanup step (closing a connection or a lease,
// aborting an upload whose outcome is already decided, removing a socket
// directory) whose error cannot change that outcome.
func discard(err error) {
	if err != nil {
		return
	}
}
