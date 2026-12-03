//go:build windows

package main

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Microsoft/go-winio"
)

// Review finding 4: the pipe check names this test's own pipe server, and
// refuses any other process ID. The pipe is the test's own, never the
// service's.
func TestVerifyServicePipeServerNamesTheListener(t *testing.T) {
	name := fmt.Sprintf(`\\.\pipe\magictools-test-%d-%d`, os.Getpid(), time.Now().UnixNano())
	l, err := winio.ListenPipe(name, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		if c, err := l.Accept(); err == nil {
			defer c.Close()
			time.Sleep(2 * time.Second)
		}
	}()
	timeout := 5 * time.Second
	conn, err := winio.DialPipe(name, &timeout)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	self := uint32(os.Getpid())
	if err := verifyServicePipeServer(conn, self); err != nil {
		t.Errorf("own pipe refused: %v", err)
	}
	if err := verifyServicePipeServer(conn, self+1); err == nil {
		t.Error("another process ID was accepted as the pipe's server")
	}
}
