package main

// A Task Scheduler task has no polite stop of its own, so `serve` answers a
// shutdown request on its primary pipe, and the Windows job asks for it
// before it ends the process
// (docs/decisions/0026-MADR-run-the-windows-service-as-the-logged-in-user.md D7).

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/ipc"
)

// shutdownRoute is the path of the shutdown request.
const shutdownRoute = "/shutdown"

// shutdownRequestTimeout bounds one stop request, well inside the 30-second
// grace the library gives the program to exit after it.
const shutdownRequestTimeout = 5 * time.Second

// ipcHandlers returns the handler the primary pipe serves, the IPC mux's
// routes plus POST /shutdown, and the one the TCP fallback listeners serve,
// the IPC mux unchanged, so /shutdown is never reachable over TCP (D7, F24).
func ipcHandlers(ipcMux http.Handler, token string, shutdown func()) (pipe, tcp http.Handler) {
	m := http.NewServeMux()
	m.Handle("/", ipcMux)
	m.Handle("POST "+shutdownRoute, shutdownHandler(token, shutdown))
	return m, ipcMux
}

// shutdownHandler answers 202 and then calls shutdown, when the request
// carries the IPC bearer token. The pipe's DACL already limits it to this
// user; the token is required as well (D7).
func shutdownHandler(token string, shutdown func()) http.Handler {
	expected := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), expected) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		// After the answer: the drain shuts this server down, which waits
		// for this request to finish.
		go shutdown()
	})
}

// dialServicePipeFn, verifyServicePipeFn and readServiceAuthFn reach the
// running service. Tests replace them, so no test reaches a live service's
// pipe.
var (
	dialServicePipeFn   = func(context.Context) (net.Conn, error) { return ipc.DialPrimary() }
	verifyServicePipeFn = verifyServicePipeServer
	readServiceAuthFn   = ipc.ReadAuthFile
)

// requestServiceShutdown is the Windows job's RequestStop: it posts
// /shutdown, with the token from the user-only auth file, to the service's
// primary pipe. pid is the task's running instance: the token is sent only
// when that process is the pipe's server, so a process that took the pipe's
// name first never receives it (Phase 2 review finding 4). An error ends the
// library's grace at once, and the library ends the process; an error never
// carries the token.
func requestServiceShutdown(ctx context.Context, pid uint32) error {
	if pid == 0 {
		return errors.New("the stop request has no task instance to address")
	}
	auth, err := readServiceAuthFn()
	if err != nil {
		return fmt.Errorf("read the service's auth file: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, shutdownRequestTimeout)
	defer cancel()
	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		conn, err := dialServicePipeFn(ctx)
		if err != nil {
			return nil, err
		}
		if err := verifyServicePipeFn(conn, pid); err != nil {
			_ = conn.Close() //nolint:errcheck // the connection is refused; nothing was sent
			return nil, err
		}
		return conn, nil
	}
	client := &http.Client{Transport: &http.Transport{DialContext: dial, DisableKeepAlives: true}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://pipe"+shutdownRoute, http.NoBody)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+auth.Token)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("post the shutdown request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }() //nolint:errcheck // the status is already read; the connection is not reused
	_, _ = io.Copy(io.Discard, resp.Body)    //nolint:errcheck // draining a reply whose status is all that is read
	if resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("the service answered the shutdown request with %s", resp.Status)
	}
	return nil
}
