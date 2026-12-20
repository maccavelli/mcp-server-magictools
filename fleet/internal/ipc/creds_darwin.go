//go:build darwin

package ipc

import "golang.org/x/sys/unix"

func peerCredsFD(fd int) (creds, error) {
	ucred, err := unix.GetsockoptXucred(fd, unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
	if err != nil {
		return creds{}, err
	}
	out := creds{UID: int(ucred.Uid)}
	pid, err := unix.GetsockoptInt(fd, unix.SOL_LOCAL, unix.LOCAL_PEERPID)
	if err == nil {
		out.PID = pid
	}
	return out, nil
}
