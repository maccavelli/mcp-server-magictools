//go:build !windows

package proctable

import (
	"syscall"

	"github.com/maccavelli/mcp-server-magictools/internal/client"
)

// signalGroupAndPID sends the signal to pid and to the group pid leads, as internal/client's killPIDGroup did for
// foreign pids. The group signal is best effort: a pid that leads no group answers ESRCH.
//
// pid is signalled first, and its result is the one returned, because the caller has just verified pid alive. Sent
// first, the group signal could end pid and let its parent reap it before the pid signal, which would then answer
// ESRCH for a signal that worked
// (0028-MADR-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md).
func signalGroupAndPID(pid int, s client.Sig) error {
	if err := groupSignalTarget(pid); err != nil {
		return err
	}
	sig := syscall.SIGTERM
	if s == client.SigKill {
		sig = syscall.SIGKILL
	}
	err := syscall.Kill(pid, sig)
	_ = syscall.Kill(-pid, sig) //nolint:errcheck // best-effort group signal
	return err
}
