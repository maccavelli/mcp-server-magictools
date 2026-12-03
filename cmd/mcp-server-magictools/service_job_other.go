//go:build !darwin

package main

import (
	"context"
	"fmt"
	"runtime"

	"github.com/maccavelli/go-selfupdate-lib/selfupdate"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service/systemd"
)

func newPlatformJob() (selfupdate.Lifecycle, error) {
	poll := servicePollOptions()
	switch runtime.GOOS {
	case goOSLinux:
		return systemd.New(systemd.Options{Unit: cmdName + ".service", Scope: systemd.User, Probe: probeServiceHealth, Poll: poll})
	case goOSWindows:
		// The per-user logon task (0026-MADR D5), with the Windows bounds of D7.
		task, err := newWindowsTaskFn("")
		if err != nil {
			return nil, err
		}
		return task, nil
	default:
		return nil, fmt.Errorf("%w: service lifecycle for %s", service.ErrUnsupported, runtime.GOOS)
	}
}

func stopLaunchdPersistent(context.Context, string, bool, selfupdate.Lifecycle) error {
	return fmt.Errorf("launchd lifecycle requires darwin")
}
