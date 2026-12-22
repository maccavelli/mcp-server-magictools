package client

// Red-first test for 0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping, row S12
// (and the corrected S10): closing a session must not hang on the transport's read loop. Before the fix,
// readLoop handed its final read error over with a select whose other case was the closed stop channel; at
// close both were ready, about half the time the error was dropped, go-sdk's jsonrpc2 readIncoming blocked
// forever in DecoderConnection.Read, sess.Close() never returned, and every such close leaked two goroutines.
//
// Every session here runs over in-process io.Pipe pairs to an in-process go-sdk server: no child process is
// started, so nothing here can signal a process (0010-MADR).

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"runtime/pprof"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// lockedBuffer is a bytes.Buffer safe for the concurrent writers a 200-session teardown produces.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// stdioStackSession builds the gateway's production client stack (jsonFilterReader → jsonrpcFirewall →
// DecoderTransport → mcp.Client), the shape createSession builds over a child's stdio, over in-process
// pipes to an in-process go-sdk server. The returned func closes the server's ends, standing in for the
// child going away after the session close (stopOwnChild).
func stdioStackSession(t *testing.T) (*mcp.ClientSession, func()) {
	t.Helper()
	c2sR, c2sW := io.Pipe() // client → server
	s2cR, s2cW := io.Pipe() // server → client

	downstream := mcp.NewServer(&mcp.Implementation{Name: "leak-downstream", Version: "0"}, nil)
	serverSession, err := downstream.Connect(context.Background(), &mcp.IOTransport{Reader: c2sR, Writer: s2cW}, nil)
	if err != nil {
		t.Fatal(err)
	}

	filter := newJsonFilterReader(s2cR, nil, nil)
	firewall := newJsonRPCFirewall(filter, "leak-probe", nil)
	transport := &DecoderTransport{Reader: firewall, Writer: c2sW, PendingRequests: &sync.Map{}}
	clientSession, err := mcp.NewClient(&mcp.Implementation{Name: "leak-client", Version: "0"}, nil).
		Connect(context.Background(), transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := clientSession.Ping(context.Background(), nil); err != nil {
		t.Fatal(err)
	}

	closeServerEnds := func() {
		_ = serverSession.Close()
		_ = s2cW.Close()
		_ = c2sR.Close()
	}
	return clientSession, closeServerEnds
}

// goroutineStacksContaining counts the live goroutines whose stack holds sub.
func goroutineStacksContaining(sub string) int {
	var buf bytes.Buffer
	_ = pprof.Lookup("goroutine").WriteTo(&buf, 2)
	n := 0
	for _, g := range strings.Split(buf.String(), "\n\n") {
		if strings.Contains(g, sub) {
			n++
		}
	}
	return n
}

func TestTeardownDoesNotLeakTransportGoroutines(t *testing.T) {
	const sessions = 200
	// The wait for goroutines to finish is bounded by the same 5 s as the session-close cap. It only bounds
	// a hang: a leaked goroutine never exits, so the stack and timeout assertions below decide.
	const settle = 5 * time.Second

	logs := &lockedBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	// The leak is decided on goroutines held in the transport, jsonrpc2 and close paths, each against the
	// count its own frame had before this test opened a session. The whole-process goroutine count does not
	// decide: other tests' goroutines (for example a connect another test schedules seconds later) come and
	// go during a full-package run.
	frames := []string{
		"jsonrpc2.(*Connection).readIncoming",
		"(*DecoderConnection).readLoop",
		"closeSubServerSnapshot",
	}
	baseline := make(map[string]int, len(frames))
	for _, frame := range frames {
		baseline[frame] = goroutineStacksContaining(frame)
	}

	m := &WarmRegistry{}
	clients := make([]*mcp.ClientSession, sessions)
	closers := make([]func(), sessions)
	for i := range sessions {
		clients[i], closers[i] = stdioStackSession(t)
	}

	// The production teardown, all at once: session close (5 s cap), then the child's ends go away.
	var wg sync.WaitGroup
	for i := range sessions {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			m.closeSubServerSnapshot(clients[i], nil, "leak-probe")
			closers[i]()
		}(i)
	}
	wg.Wait()
	clients, closers = nil, nil

	settled := func() bool {
		for _, frame := range frames {
			if goroutineStacksContaining(frame) > baseline[frame] {
				return false
			}
		}
		return true
	}
	deadline := time.Now().Add(settle)
	for !settled() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}

	if n := strings.Count(logs.String(), "session close timed out"); n != 0 {
		t.Errorf("%d of %d session closes timed out at the 5 s cap; want 0", n, sessions)
	}
	for _, frame := range frames {
		if n := goroutineStacksContaining(frame); n > baseline[frame] {
			t.Errorf("%d goroutines hold %s after teardown, %d before it; %d leaked", n, frame, baseline[frame], n-baseline[frame])
		}
	}
}
