package main

// The LocalSystem SCM service earlier versions installed
// (docs/decisions/0026-MADR-run-the-windows-service-as-the-logged-in-user.md
// D11). A standard user can detect it but not remove it, so install refuses
// while it exists and names the one elevated step; uninstall removes it when
// the shell is already elevated. The data it wrote in the system profile is
// never touched.

import (
	"context"
	"errors"
	"fmt"
)

// windowsServiceName is the legacy SCM service's name.
const windowsServiceName = "MagicToolsService"

// legacySystemProfileData is where the legacy service, running as
// LocalSystem, kept its configuration and data; it is reported, never
// deleted.
const legacySystemProfileData = `%SystemRoot%\System32\config\systemprofile\AppData\Roaming\mcp-server-magictools`

// errLegacySCMPresent marks the legacy service still being installed.
var errLegacySCMPresent = errors.New("the legacy LocalSystem service " + windowsServiceName + " is still installed")

// legacySCM is what this package does with the legacy service.
type legacySCM interface {
	// Present reports whether the service exists, with only the rights a
	// standard user holds. An error other than "does not exist" is an error.
	Present() (bool, error)
	// Elevated reports whether this process runs elevated.
	Elevated() bool
	// Remove stops and deletes the service; it needs elevation.
	Remove(ctx context.Context) error
}

// newLegacySCMFn reaches the legacy service. Tests replace it.
var newLegacySCMFn = newSystemLegacySCM

// legacyPresentError says the legacy service exists and how to remove it.
func legacyPresentError() error {
	return fmt.Errorf("%w. Remove it once, from an elevated shell:\n  sc.exe stop %s\n  sc.exe delete %s\n"+
		"If it was deleted already, it goes once it stops: sc.exe stop is then enough.\n"+
		"The data it wrote stays in %s", errLegacySCMPresent, windowsServiceName, windowsServiceName, legacySystemProfileData)
}

// detectLegacySCM is Present with the error named.
func detectLegacySCM(l legacySCM) (bool, error) {
	present, err := l.Present()
	if err != nil {
		return false, fmt.Errorf("detect the legacy service %s: %w", windowsServiceName, err)
	}
	return present, nil
}

// refuseWhileLegacySCM is install's check: nothing is registered while the
// legacy service exists, or while detection fails.
func refuseWhileLegacySCM() error {
	present, err := detectLegacySCM(newLegacySCMFn())
	if err != nil {
		return err
	}
	if present {
		return legacyPresentError()
	}
	return nil
}

// uninstallWithLegacySCM is uninstall's order (D11, state table): elevated,
// the legacy service is stopped and deleted first, then the task is removed;
// not elevated, the task is removed and the legacy commands are returned as
// an error, so the step is not forgotten. A failed task removal still reports
// the legacy service.
func uninstallWithLegacySCM(ctx context.Context, removeTask func(context.Context) error) error {
	l := newLegacySCMFn()
	present, detectErr := detectLegacySCM(l)
	var legacyErr error
	switch {
	case detectErr != nil:
		legacyErr = detectErr
	case present && l.Elevated():
		if err := l.Remove(ctx); err != nil {
			legacyErr = fmt.Errorf("remove the legacy service %s: %w", windowsServiceName, err)
		} else {
			fmt.Printf("✓ Legacy LocalSystem service %s removed; the data it wrote stays in %s\n",
				windowsServiceName, legacySystemProfileData)
		}
	case present:
		legacyErr = legacyPresentError()
	}
	return errors.Join(removeTask(ctx), legacyErr)
}

// legacyDoctorReport is doctor's legacy check; it deletes nothing.
func legacyDoctorReport() (lines []string, issues int) {
	present, err := detectLegacySCM(newLegacySCMFn())
	switch {
	case err != nil:
		return []string{fmt.Sprintf("  ✗ %v", err)}, 1
	case !present:
		return []string{fmt.Sprintf("  ✓ No legacy LocalSystem service %s", windowsServiceName)}, 0
	}
	return []string{
		fmt.Sprintf("  ✗ The legacy LocalSystem service %s is still installed; remove it once from an elevated shell:", windowsServiceName),
		fmt.Sprintf("      sc.exe stop %s", windowsServiceName),
		fmt.Sprintf("      sc.exe delete %s", windowsServiceName),
		fmt.Sprintf("    The data it wrote stays in %s", legacySystemProfileData),
	}, 1
}
