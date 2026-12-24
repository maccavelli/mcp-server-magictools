//go:build windows

package ipc

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

func TestNamedPipeSquatFailsStartup(t *testing.T) {
	generation := bytes16(t)
	name, err := pipeName("ns", "inst", generation)
	if err != nil {
		t.Fatal(err)
	}
	held, err := winio.ListenPipe(name, &winio.PipeConfig{SecurityDescriptor: mustSDDL(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	cfg := HFSC(shortDir(t), "ns", "inst")
	cfg.Generation = generation
	if _, err := Listen(cfg); err == nil {
		t.Fatal("a taken pipe name retried under a new name")
	}
}

func TestNamedPipeRejectsRemote(t *testing.T) {
	cfg := HFSC(shortDir(t), "ns", "inst")
	ln := listenOne(t, cfg)
	done := acceptAsync(ln)
	local, err := Dial(context.Background(), ln.Addr())
	if err != nil {
		t.Fatal(err)
	}
	got := waitAccept(t, done)
	if got.err != nil {
		t.Fatal(got.err)
	}
	if err := local.Close(); err != nil {
		t.Fatal(err)
	}
	if err := got.c.Close(); err != nil {
		t.Fatal(err)
	}
	remote := strings.Replace(ln.Addr(), `\\.\pipe\`, `\\localhost\pipe\`, 1)
	waiting := acceptAsync(ln)
	// go-winio creates the next pipe instance only when Accept runs again, so
	// an SMB dial made before that finds no listening instance and gets
	// ERROR_PIPE_BUSY. Wait for the instance first (owner ruling 2026-12-19,
	// PLAN Phase PS pass 7); the test is the only client, so the instance is
	// still free for the one SMB dial below. The dial is not retried.
	if err := waitPipeInstance(ln.Addr(), pipeInstanceWait); err != nil {
		t.Fatalf("precondition: no listening pipe instance within %s, so an SMB dial would prove nothing: %v", pipeInstanceWait, err)
	}
	err = dialSMB(remote)
	// Only ERROR_ACCESS_DENIED is the reject-remote refusal (review finding
	// I5). A dial that does not finish, or a host with no SMB loopback path,
	// proves nothing: each fails naming the precondition, as the PLAN's PS
	// stop rule makes a missing SMB path a deviation, not a pass.
	switch {
	case err == nil:
		t.Fatal("SMB loopback dial connected")
	case errors.Is(err, errSMBTimeout):
		t.Fatalf("precondition: the SMB loopback dial did not finish, so the refusal is unproven: %v", err)
	case errors.Is(err, windows.ERROR_BAD_NETPATH), errors.Is(err, windows.ERROR_BAD_NET_NAME):
		t.Fatalf("precondition: this host has no SMB loopback path (%v); a deviation for the owner, not a pass", err)
	case !errors.Is(err, windows.ERROR_ACCESS_DENIED):
		t.Fatalf("SMB loopback dial failed with %v, want ERROR_ACCESS_DENIED (the reject-remote refusal)", err)
	}
	t.Logf("SMB loopback dial refused: %v", err)
	localAgain, err := Dial(context.Background(), ln.Addr())
	if err != nil {
		t.Fatalf("local dial failed after remote refusal: %v", err)
	}
	gotAgain := waitAccept(t, waiting)
	if gotAgain.err != nil {
		t.Fatal(gotAgain.err)
	}
	if err := localAgain.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gotAgain.c.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestPipeDACLCurrentUser(t *testing.T) {
	sddl := mustSDDL(t)
	if strings.Contains(sddl, "O:") {
		t.Fatalf("SDDL has an owner component: %s", sddl)
	}
	if !strings.HasPrefix(sddl, "D:(A;;GA;;;") {
		t.Fatalf("SDDL = %s", sddl)
	}
}

// pipeLegs checks the pipe a listener named name binds, and the name
// endpointPipeName gives, against want (0044 row G78).
func pipeLegs(t *testing.T, name, want string) {
	t.Helper()
	got, err := endpointPipeName("ns", name, "inst", bytes16(t))
	if err != nil || got != want {
		t.Errorf("FAIL endpointPipeName(name %q) = %q, %v; want %q", name, got, err, want)
	}
	cfg := HFSC(shortDir(t), "ns", "inst")
	cfg.EndpointName = name
	cfg.Generation = bytes16(t)
	if ln := listenOne(t, cfg); ln.Addr() != want {
		t.Errorf("FAIL a listener named %q binds %q, want %q", name, ln.Addr(), want)
	}
}

// TestEndpointNameDefaultsAreHFSC (0044 row G78): HFSC's config leaves the
// name empty, and an empty name gives the pipe PS built, byte for byte.
func TestEndpointNameDefaultsAreHFSC(t *testing.T) {
	if n := HFSC("d", "ns", "inst").EndpointName; n != "" {
		t.Errorf("FAIL HFSC() sets EndpointName %q", n)
	}
	const ps = `\\.\pipe\ns-hfsc-inst-30313233343536373839616263646566`
	if got, err := pipeName("ns", "inst", bytes16(t)); err != nil || got != ps {
		t.Errorf("FAIL pipeName = %q, %v; want PS's %q", got, err, ps)
	}
	pipeLegs(t, "", ps)
}

// TestEndpointNamed (0044 row G78): the name cssa gives the -cssa- pipe.
func TestEndpointNamed(t *testing.T) {
	pipeLegs(t, "cssa", `\\.\pipe\ns-cssa-inst-30313233343536373839616263646566`)
}

func mustSDDL(t *testing.T) string {
	t.Helper()
	s, err := currentUserSDDL()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func bytes16(t *testing.T) []byte {
	t.Helper()
	return []byte("0123456789abcdef")
}

// errSMBTimeout means the SMB dial did not finish. The bound turns a hang
// into a failure; it never decides a pass.
var errSMBTimeout = errors.New("SMB dial timed out")

func dialSMB(path string) error {
	done := make(chan error, 1)
	go func() {
		done <- dialSMBNow(path)
	}()
	select {
	case err := <-done:
		return err
	case <-time.After(2 * time.Second):
		return errSMBTimeout
	}
}

// pipeInstanceWait bounds waitPipeInstance. It turns a missing instance into
// a failure; it never decides a pass.
const pipeInstanceWait = 5 * time.Second

// procWaitNamedPipeW is kernel32's WaitNamedPipeW. golang.org/x/sys/windows
// v0.50.0 has no wrapper for it.
var procWaitNamedPipeW = windows.NewLazySystemDLL("kernel32.dll").NewProc("WaitNamedPipeW")

// waitPipeInstance returns once an instance of the named pipe is listening, or
// the error WaitNamedPipeW gives: ERROR_SEM_TIMEOUT after timeout, or at once
// when no instance of the name exists.
func waitPipeInstance(name string, timeout time.Duration) error {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	if err := procWaitNamedPipeW.Find(); err != nil {
		return err
	}
	r, _, callErr := procWaitNamedPipeW.Call(uintptr(unsafe.Pointer(p)), uintptr(timeout.Milliseconds()))
	if r == 0 {
		return callErr
	}
	return nil
}

func dialSMBNow(path string) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return err
	}
	return windows.CloseHandle(h)
}

// closeCycles is how many listen, Accept and Close cycles run. With go-winio
// v0.6.2 this cycle hung about once in 220 closes on the Windows laptop under
// -race (0044 PLAN, Phase PS pass 8), so 2,000 cycles meet the race several
// times over.
const closeCycles = 2000

// hangBound turns a hang into a failure. It never decides a pass: a Close or
// an Accept that returns at any time within it passes.
const hangBound = 10 * time.Second

// spinSink keeps closeSpin's loop from being removed by the compiler.
var spinSink atomic.Int64

// closeSpin delays Close by n cheap steps, so that across the cycles Close
// lands at every point of the accept loop's go-winio Accept, including while
// ConnectNamedPipe is being issued. It sets no time limit and measures nothing.
func closeSpin(n int) {
	for range n {
		spinSink.Add(1)
	}
}

// TestCloseWithAcceptInFlight closes a listener while its accept loop has a
// go-winio Accept outstanding, which it always has after the first Accept
// (0044 row G11).
func TestCloseWithAcceptInFlight(t *testing.T) {
	dir := shortDir(t)
	for i := range closeCycles {
		closeCycle(t, dir, i)
	}
}

// closeCycle runs one cycle: listen, start an Accept, and close the listener
// after a delay that differs from cycle to cycle. It does not use listenOne,
// whose cleanup Close would block on a listener that hung here.
func closeCycle(t *testing.T, dir string, i int) {
	t.Helper()
	ln, err := Listen(HFSC(dir, "ns", "close"))
	if err != nil {
		t.Fatalf("cycle %d: listen: %v", i, err)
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

func TestWindowsDialDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	_, err := Dial(ctx, `\\.\pipe\ipc-missing-`+time.Now().Format("150405.000"))
	if err == nil {
		t.Fatal("dial of a missing pipe succeeded")
	}
}
