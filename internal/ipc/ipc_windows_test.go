//go:build windows

package ipc

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

// closeCycles is how many listen, Accept and Close cycles run. With go-winio
// v0.6.2 this cycle hung about once in 500 closes on the Windows laptop under
// -race (0044 PLAN, Phase PS pass 8), so 4,000 cycles meet the race several
// times over.
const closeCycles = 4000

// hangBound turns a hang into a failure. It never decides a pass: a Close or
// an Accept that returns at any time within it passes.
const hangBound = 10 * time.Second

// spinSink keeps closeSpin's loop from being removed by the compiler.
var spinSink atomic.Int64

// closeSpin delays Close by n cheap steps, so that across the cycles Close
// lands at every point of go-winio's Accept, including while ConnectNamedPipe
// is being issued. It sets no time limit and measures nothing.
func closeSpin(n int) {
	for range n {
		spinSink.Add(1)
	}
}

// TestCloseWithAcceptInFlight closes the primary listener while an Accept is
// pending, as http.Server's shutdown does in cmd/mcp-server-magictools. It
// binds a test-only pipe name through listenPrimaryOn and never the live one
// (0044 rows G12 and K3).
func TestCloseWithAcceptInFlight(t *testing.T) {
	prefix := testPipePrefix(t)
	for i := range closeCycles {
		closeCycle(t, fmt.Sprintf("%s-%d", prefix, i), i)
	}
}

func testPipePrefix(t *testing.T) string {
	t.Helper()
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf(`\\.\pipe\magictools-closetest-%d-%s`, os.Getpid(), hex.EncodeToString(b))
}

type acceptResult struct {
	c   net.Conn
	err error
}

func acceptAsync(ln net.Listener) <-chan acceptResult {
	ch := make(chan acceptResult, 1)
	go func() {
		c, err := ln.Accept()
		ch <- acceptResult{c, err}
	}()
	return ch
}

// closeCycle runs one cycle: bind name, start an Accept, and close the
// listener after a delay that differs from cycle to cycle.
func closeCycle(t *testing.T, name string, i int) {
	t.Helper()
	ln, err := listenPrimaryOn(name)
	if err != nil {
		t.Fatalf("cycle %d: listen on the test pipe %s: %v", i, name, err)
	}
	if got := ln.Addr().String(); got != name {
		_ = ln.Close()
		t.Fatalf("cycle %d: the listener is bound to %q, want the test pipe %q", i, got, name)
	}
	pending := acceptAsync(ln)
	closeSpin((i % 100) * 40)
	closed := make(chan error, 1)
	go func() { closed <- ln.Close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatalf("cycle %d: listener Close: %v", i, err)
		}
	case <-time.After(hangBound):
		t.Fatalf("cycle %d: listener Close did not return within %s with an Accept in flight (hang)", i, hangBound)
	}
	select {
	case late := <-pending:
		if late.err == nil {
			_ = late.c.Close()
			t.Fatalf("cycle %d: the pending Accept returned a connection after Close", i)
		}
	case <-time.After(hangBound):
		t.Fatalf("cycle %d: the pending Accept did not return within %s after Close (hang)", i, hangBound)
	}
}
