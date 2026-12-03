//go:build windows

package main

import (
	"errors"
	"fmt"
	"net"

	"golang.org/x/sys/windows"
)

// verifyServicePipeServer reports an error unless pid is the server of the
// named pipe conn is connected to (GetNamedPipeServerProcessId).
func verifyServicePipeServer(conn net.Conn, pid uint32) error {
	f, ok := conn.(interface{ Fd() uintptr })
	if !ok {
		return errors.New("the service connection is not a named pipe")
	}
	var server uint32
	if err := windows.GetNamedPipeServerProcessId(windows.Handle(f.Fd()), &server); err != nil {
		return fmt.Errorf("read the pipe's server process: %w", err)
	}
	if server != pid {
		return fmt.Errorf("the pipe's server is process %d, not the task's process %d", server, pid)
	}
	return nil
}
