package main

// detachConsoleIfSole frees this process's console when count reports that
// this process is the only one attached to it, which is the case when Task
// Scheduler starts `serve`; a `serve` run from a user's terminal shares that
// console and keeps it
// (docs/decisions/0026-MADR-run-the-windows-service-as-the-logged-in-user.md D12).
// A count that fails, or finds no console, changes nothing. It reports
// whether it freed the console.
func detachConsoleIfSole(count func() (uint64, error), free func() error) (bool, error) {
	n, err := count()
	if err != nil || n != 1 {
		return false, nil //nolint:nilerr // a process with no console to count keeps what it has
	}
	if err := free(); err != nil {
		return false, err
	}
	return true, nil
}

// detachTaskConsoleFn is what serve calls before it serves. Tests replace it.
var detachTaskConsoleFn = detachTaskConsole
