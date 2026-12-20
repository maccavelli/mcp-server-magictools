//go:build linux

package ipc

import "golang.org/x/sys/unix"

func peerCredsFD(fd int) (creds, error) {
	ucred, err := unix.GetsockoptUcred(fd, unix.SOL_SOCKET, unix.SO_PEERCRED)
	if err != nil {
		return creds{}, err
	}
	return creds{UID: int(ucred.Uid), PID: int(ucred.Pid)}, nil
}
