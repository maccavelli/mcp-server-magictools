package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/ipc"
)

const testShutdownToken = "test-token-0123456789"

// testIPCMux stands in for the IPC mux startHTTPMode builds: /health only.
func testIPCMux() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	return m
}

func postShutdown(t *testing.T, h http.Handler, token string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, shutdownRoute, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

// D7, F24: the TCP fallback handler has no /shutdown; the pipe handler has.
func TestShutdownRouteOnlyOnPrimaryPipe(t *testing.T) {
	var asked atomic.Int32
	done := make(chan struct{}, 4)
	pipe, tcp := ipcHandlers(testIPCMux(), testShutdownToken, func() { asked.Add(1); done <- struct{}{} })
	if code := postShutdown(t, tcp, testShutdownToken); code != http.StatusNotFound {
		t.Errorf("TCP POST %s = %d, want 404", shutdownRoute, code)
	}
	if code := postShutdown(t, pipe, testShutdownToken); code != http.StatusAccepted {
		t.Errorf("pipe POST %s = %d, want 202", shutdownRoute, code)
	}
	if code := postShutdown(t, pipe, ""); code == http.StatusNotFound {
		t.Error("pipe lost its /shutdown route")
	}
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	for name, h := range map[string]http.Handler{"pipe": pipe, "tcp": tcp} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("%s GET /health = %d, want the IPC mux's routes kept", name, rec.Code)
		}
	}
	// shutdown runs after the 202, on its own goroutine.
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the authorized pipe request never asked for shutdown")
	}
	time.Sleep(20 * time.Millisecond)
	if asked.Load() != 1 {
		t.Errorf("shutdown asked %d times, want once (the authorized pipe request)", asked.Load())
	}
}

// D7: without the bearer token the pipe refuses, and serve keeps running.
func TestShutdownRequiresToken(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pipe, _ := ipcHandlers(testIPCMux(), testShutdownToken, cancel)
	for _, token := range []string{"", "wrong-token"} {
		if code := postShutdown(t, pipe, token); code != http.StatusUnauthorized {
			t.Errorf("token %q: code = %d, want 401", token, code)
		}
	}
	time.Sleep(20 * time.Millisecond)
	if ctx.Err() != nil {
		t.Fatal("an unauthorized request cancelled the serve context")
	}
}

// D7: an authorized request answers 202 and cancels the serve context.
func TestShutdownCancelsServeContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pipe, _ := ipcHandlers(testIPCMux(), testShutdownToken, cancel)
	if code := postShutdown(t, pipe, testShutdownToken); code != http.StatusAccepted {
		t.Fatalf("code = %d, want 202", code)
	}
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("the serve context was not cancelled")
	}
}

// useTestServicePipe points the stop request at srv in place of the
// service's named pipe, and at a token file holding token.
func useTestServicePipe(t *testing.T, addr string, token string) {
	t.Helper()
	oldDial, oldAuth, oldVerify := dialServicePipeFn, readServiceAuthFn, verifyServicePipeFn
	t.Cleanup(func() { dialServicePipeFn, readServiceAuthFn, verifyServicePipeFn = oldDial, oldAuth, oldVerify })
	verifyServicePipeFn = func(net.Conn, uint32) error { return nil }
	dialServicePipeFn = func(ctx context.Context) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "tcp", addr)
	}
	readServiceAuthFn = func() (ipc.AuthFile, error) { return ipc.AuthFile{Token: token}, nil }
}

// D7: the Windows job's stop request posts /shutdown, with the token, to the
// service's pipe, and the service begins its drain.
func TestWindowsStopRequestsShutdownFirst(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pipe, _ := ipcHandlers(testIPCMux(), testShutdownToken, cancel)
	srv := httptest.NewServer(pipe)
	defer srv.Close()
	useTestServicePipe(t, strings.TrimPrefix(srv.URL, "http://"), testShutdownToken)

	if err := windowsTaskSchedulerOptions("").RequestStop(context.Background(), 4242); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("the stop request did not reach the shutdown route")
	}
}

// D7: when the pipe is absent the stop request fails at once, so the
// library's grace ends and it ends the task's process
// (taskscheduler/lifecycle.go: an error from RequestStop ends the grace).
func TestWindowsStopRequestFailureStillEnds(t *testing.T) {
	oldDial, oldAuth := dialServicePipeFn, readServiceAuthFn
	t.Cleanup(func() { dialServicePipeFn, readServiceAuthFn = oldDial, oldAuth })
	dialServicePipeFn = func(context.Context) (net.Conn, error) { return nil, errors.New("no pipe") }
	readServiceAuthFn = func() (ipc.AuthFile, error) { return ipc.AuthFile{Token: testShutdownToken}, nil }

	start := time.Now()
	err := windowsTaskSchedulerOptions("").RequestStop(context.Background(), 4242)
	if err == nil {
		t.Fatal("the stop request succeeded with no pipe")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("the failed request took %s, want it to fail at once", elapsed)
	}
	if strings.Contains(err.Error(), testShutdownToken) {
		t.Errorf("err = %q carries the token", err)
	}
}

// Review finding 4: the token goes only to the task's own process. When the
// pipe is held by another process, nothing is sent.
func TestWindowsStopRequestRefusesAnotherPipeServer(t *testing.T) {
	var sawToken atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			sawToken.Store(true)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	useTestServicePipe(t, strings.TrimPrefix(srv.URL, "http://"), testShutdownToken)
	var checked uint32
	verifyServicePipeFn = func(_ net.Conn, pid uint32) error {
		checked = pid
		return errors.New("the pipe's server is process 99, not the task's")
	}

	if err := windowsTaskSchedulerOptions("").RequestStop(context.Background(), 4242); err == nil {
		t.Fatal("the stop request succeeded against another process's pipe")
	}
	if checked != 4242 {
		t.Errorf("checked pid %d, want the task's 4242", checked)
	}
	if sawToken.Load() {
		t.Fatal("the token was sent to a pipe server that is not the task's process")
	}
}

// D7: a refused request is an error, so the library ends the process.
func TestWindowsStopRequestRefusedIsAnError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pipe, _ := ipcHandlers(testIPCMux(), testShutdownToken, cancel)
	srv := httptest.NewServer(pipe)
	defer srv.Close()
	useTestServicePipe(t, strings.TrimPrefix(srv.URL, "http://"), "stale-token")

	if err := windowsTaskSchedulerOptions("").RequestStop(context.Background(), 4242); err == nil {
		t.Fatal("a refused stop request reported success")
	}
	if ctx.Err() != nil {
		t.Fatal("a refused stop request cancelled the serve context")
	}
}
