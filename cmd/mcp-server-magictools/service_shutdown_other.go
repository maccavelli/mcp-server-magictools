//go:build !windows

package main

import (
	"errors"
	"net"
)

// verifyServicePipeServer is Windows-only: the stop request is the Windows
// task's (0026-MADR D7), so elsewhere it refuses rather than send the token
// unchecked.
func verifyServicePipeServer(net.Conn, uint32) error {
	return errors.New("the stop request's pipe check runs on Windows only")
}
