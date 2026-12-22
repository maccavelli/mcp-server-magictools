// Package broker serves an hfsc.Store to producers over the local endpoint of
// fleet/internal/ipc, speaking hfsc/1 (0044 MADR sections 7 to 9).
//
// A Server keeps the table of per-call grants that the host mints and
// revokes, authenticates each connection with the A.6 handshake of
// fleet/internal/handshake, binds one grant to each session, and serves the
// method table of section 8 under that grant. Its lifecycle follows
// net/http.Server: New, Serve, ListenAndServe, Shutdown, Close and
// ErrServerClosed. Importing the package starts nothing.
package broker
