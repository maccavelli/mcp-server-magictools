---
status: accepted
date: 2026-12-03
decision-makers: repository owner
consulted: "this repository at f76a399, read 2026-12-02; go-selfupdate-lib v1.26.3 package selfupdate/service/taskscheduler and its records 0021-MADR, 0032-MADR and 0034-MADR, read from the module cache 2026-12-02; golang.org/x/sys v0.49.0 windows/svc/mgr"
informed: "Windows users of the background service; agents that run this module beside the live service"
---

# Run the Windows service as the logged-in user through a per-user logon task

## Context and Problem Statement

On Windows, `service install` registers a Service Control Manager (SCM) service, `MagicToolsService`, that runs as
**LocalSystem**, starts at boot, and needs an elevated (UAC) prompt to install, query, update or remove. Every other
platform runs the service as the logged-in user: a systemd `--user` unit on Linux and a LaunchAgent on macOS
([0012-MADR-make-the-per-user-launchagent-lifecycle-correct-restartable-and-verifiable.md](0012-MADR-make-the-per-user-launchagent-lifecycle-correct-restartable-and-verifiable.md)).
The owner has ruled the LocalSystem service a mistake: the Windows service must install, run, update and uninstall as
the logged-in user, start when that user logs on, and never need elevation.

**No record decided the SCM service.** No MADR or PLAN in `docs/decisions/` names LocalSystem, the SCM move or the
earlier `schtasks /SC ONLOGON` task. The SCM code arrived in the import commit `6e65cdb` (2026-07-30, "Sync from
internal source"), labelled "B2" in code comments. The plans directory that came with that import was deleted in
`311aa25` and holds no B2 entry. The only rationale left is the comment at `service_windows.go:5-9`: "run-without-login,
SCM-level crash recovery, and a graceful stop control event — none of which `schtasks /SC ONLOGON` provided". This
record is therefore the first decision on how the Windows service runs, and it reverses an unrecorded one. Two later
records built on the SCM service without deciding it: 0012-MADR rows A6 and "Windows update reconcile" route Windows
start, stop and reconcile through `scm.Service`. This record supersedes those two Windows rows; it changes nothing
else in 0012.

### Facts at `f76a399`

Code facts were read at `f76a399` on 2026-12-02. `[read]` is code or text read; `[docs]` is vendor documentation
quoted by a record named in the row; `[derived]` follows from read facts and was not measured on Windows.

| ID | Fact | Where |
| :--- | :--- | :--- |
| F1 | `installWindowsService` calls `CreateService` with `mgr.Config{DisplayName, Description, StartType: StartAutomatic}` and no `ServiceStartName` [read] | `cmd/mcp-server-magictools/service_windows.go:117-121` |
| F2 | `x/sys` passes an empty `ServiceStartName` as a NULL pointer to Win32 `CreateService`; NULL means LocalSystem [read, docs] | `golang.org/x/sys@v0.49.0/windows/svc/mgr/mgr.go:85-90`, `:145-156` |
| F3 | `mgr.Connect` opens the SCM with `SC_MANAGER_ALL_ACCESS`, which only an elevated administrator holds. Install, uninstall and the doctor's installed query all call it [read] | `mgr.go:28-47`; `service_windows.go:100`, `:192`, `:208` |
| F4 | The service environment is written to `HKLM\SYSTEM\CurrentControlSet\Services\MagicToolsService\Environment`, which needs administrator write access [read] | `service_windows.go:159-167`; `service.go:656-672` |
| F5 | Config, data and the service state file come from `os.UserConfigDir()`; cache and log from `os.UserCacheDir()`. Under LocalSystem these are the system profile's folders, not the user's [read; derived for the profile] | `internal/config/config.go:175-209` |
| F6 | The CLI reads `service.state` from its own user's config dir, so `service status`, `service doctor` and the post-install health wait read a file the LocalSystem service never writes [derived from F5] | `service.go:150-165`, `:866-894`; `update_service.go:185-187` |
| F7 | The primary IPC pipe is named after `user.Current().Username` and its DACL grants only that user's SID. A LocalSystem service listens on SYSTEM's pipe, which the user's `proxy` neither dials nor may open [read; derived] | `internal/ipc/ipc_windows.go:13-39` |
| F8 | The TCP fallback's `magictools_auth.json` lives in `os.UserCacheDir()`, the system profile under LocalSystem, so the user's `proxy` finds no token [read; derived] | `internal/ipc/ipc.go:28-39` |
| F9 | The default binary path is `%USERPROFILE%\AppData\Local\Programs\magictools\mcp-server-magictools.exe`, a folder the user can write. A LocalSystem service runs that file, and `update` replaces it without elevation: any process running as the user can get code run as LocalSystem [read; derived] | `service.go:58-70` |
| F10 | Every downstream MCP server the service spawns inherits LocalSystem [derived from F1] | `internal/client` spawn path |
| F11 | Windows install still requires `schtasks` on `PATH` before it registers an SCM service, a check the repository assessment already calls obsolete [read] | `service.go:131-136`; `docs/guides/repository-assessment.md:132-134` |
| F12 | `service status` on Windows always reports `registration: false`: `definitionRegistered` stats a definition path, and the Windows path is empty [read] | `service_status.go:31-37`, `:94-115`; `service_refresh.go:53-56` |
| F13 | `update` never hands off on Windows: `handOffUpdate` asks `serviceDefinitionTargets`, which returns false when no on-disk path exists [read] | `update.go:86-89`; `update_service.go:192-196` |
| F14 | `updateLifecycle.Installed` on Windows asks whether `MagicToolsService` exists at all, not whether it runs this binary, unlike Linux and macOS [read] | `update_service.go:54-70` |
| F15 | The Windows platform job is `scm.New(scm.Options{Name: "MagicToolsService", ...})` [read] | `service_job_other.go:16-26` |
| F16 | `go-selfupdate-lib` v1.26.3, already required, ships `selfupdate/service/taskscheduler`: "a per-user task that starts a program at logon and needs no administrator". It implements `Lifecycle`, `EnabledLifecycle`, `Reconciler` and `Detacher` through the Task Scheduler COM API, with `Register`, `Definition`, `Delete`, `Enable`, `Disable`, `Status` and `DiffDefinitions` [read] | module cache `taskscheduler/task.go:1-19`, `:150-155`; `register.go`; `status.go`; `definition.go` |
| F17 | `Register` registers for the calling user with an interactive token, and refuses a service account, a group, S4U or a stored password before calling Task Scheduler [read]. A user who is not an administrator may register a task under their own account with the interactive logon type [docs, quoted in library 0032-MADR F14] | `register.go:11-58`, `:132-169` |
| F18 | Task Scheduler defaults that would break a long-running service: `ExecutionTimeLimit` PT72H, `DisallowStartIfOnBatteries` true, `StopIfGoingOnBatteries` true [read; schema] | `definition.go:194-211` |
| F19 | A task has no polite stop of its own. `Task.Stop` disables the task, calls `Options.RequestStop` when set and waits up to `StopGrace`, then ends the process [read] | `lifecycle.go:103-211` |
| F20 | A console program started by a task gets a visible console window, handed to Windows Terminal where that is the default [measured upstream, library 0021-MADR F10] | library `docs/decisions/0021-MADR-task-scheduler-lifecycle-and-windowless-children.md:74` |
| F21 | A task whose principal logs on with an interactive token runs only while that user is logged on [docs] | Task Scheduler security contexts, quoted in library 0032-MADR F14 |
| F22 | The service already handles `os.Interrupt` and `SIGTERM` on Windows; Go delivers `CTRL_LOGOFF_EVENT` and `CTRL_SHUTDOWN_EVENT` to a console program as `SIGTERM` [read; docs] | `cmd/mcp-server-magictools/infra_windows.go:19-23` |
| F23 | Four guides tell Windows users the service is an SCM service that needs Administrator [read] | `docs/guides/services-and-transports.md:31-35`; `docs/guides/platform-installation.md:114-115`; `docs/guides/operations-and-security.md:139`, `:145-146`; `docs/guides/repository-assessment.md:132-134`, `:201`, `:214` |
| F24 | The IPC mux (`/mcp` behind the bearer token, `/health` without it) is served on the primary pipe **and** on every loopback TCP fallback listener. A route added to that mux is reachable over TCP by any local user [read; added at acceptance, 2026-12-02] | `cmd/mcp-server-magictools/main.go:693-707`, `:730-741`, `:755-766` |

F5 to F10 are the substance of "a big mistake": the LocalSystem service reads a different configuration, writes its
state and logs where the user's CLI does not look, cannot be reached by the user's `proxy` over the primary pipe or
the TCP fallback, runs every downstream server as LocalSystem, and runs a binary the user can replace.

## Decision Drivers

* The service runs as the logged-in user, with that user's profile, `PATH`, configuration and credentials, the same
  identity as on Linux and macOS.
* Install, start, stop, restart, update, refresh, status, doctor and uninstall need no elevation and no UAC prompt.
* The service starts when the user logs on and stops when they log off. It does not run with nobody logged on.
* No privilege boundary is crossed: no process the user can influence (binary, config, downstream servers) runs with
  more rights than the user.
* Use the library backend the project already depends on; do not shell out to `schtasks.exe` or parse its output.
* `update` keeps its contract: stop, replace, reconcile, start, wait healthy, roll back on failure, and never create a
  service the user did not install.
* A machine that has the old LocalSystem service is migrated knowingly, not silently left with two services.

## Considered Options

* Per-user Task Scheduler logon task through `go-selfupdate-lib`'s `taskscheduler` backend
* Keep the SCM service, but run it under the user's account (`ServiceStartName` and a stored password)
* SCM per-user service template (`SERVICE_USER_OWN_PROCESS`)
* `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` entry, or a Startup-folder shortcut
* Restore the pre-B2 `schtasks.exe /SC ONLOGON` shell-out

## Decision Outcome

Chosen option: "Per-user Task Scheduler logon task through `go-selfupdate-lib`'s `taskscheduler` backend", because it
is the only option that runs as the logged-in user, starts at their logon, and needs no administrator for any
lifecycle step (F16, F17), and because the backend already gives the Lifecycle, Reconciler, Detacher and Status the
Linux and macOS paths use, so `update`, `refresh`, `status` and `doctor` stay on the shared controller from 0012-MADR.

### Decisions

* **D1. Identity and trigger.** One task, `\mcp-server-magictools` in the root folder (the product name, as the
  systemd unit), registered through `Task.Register`. Principal: no `UserId`, `LogonType` `InteractiveToken`,
  `RunLevel` `LeastPrivilege`, so Task Scheduler binds it to the calling user (F17). Triggers: a `LogonTrigger` whose
  `UserId` is the installing user (`DOMAIN\name` from `user.Current()`), so it fires at that user's logon only, and
  the crash-restart triggers of D13.
* **D2. Settings.** Set explicitly, because the defaults stop a service (F18): `ExecutionTimeLimit` PT0S,
  `DisallowStartIfOnBatteries` false, `StopIfGoingOnBatteries` false, `MultipleInstancesPolicy` IgnoreNew,
  `StartWhenAvailable` true, `AllowStartOnDemand` true, `AllowHardTerminate` true, `Hidden` false, and
  `RestartOnFailure` from D13.
* **D3. Action.** One `Exec` action: the absolute binary path, arguments `serve` plus the service environment (D4),
  working directory `%LOCALAPPDATA%\mcp-server-magictools` (`config.DefaultCacheDir()`).
* **D4. Service environment.** A task action has no environment block, so the four values the SCM registry key held
  (F4) travel as a hidden, repeatable `serve --service-env KEY=VALUE` flag. `serve` applies it with `os.Setenv`
  before configuration is read, so child servers inherit it as they did. Only `MCP_SERVICE_MODE`,
  `MCP_ENDPOINT_IDE_PORT`, `MCP_REC_URL` and `MCP_SOC_URL` are accepted; any other key fails `serve` before it opens a
  listener. None is a secret.
* **D5. Lifecycle.** `newPlatformJob` on Windows returns `taskscheduler.New(Options{Name: cmdName, Probe:
  probeServiceHealth, Poll: <D7>, RewritePath: true, RequestStop: <D7>, StopGrace: <D7>})`. `service stop` disables
  the task and ends the process, so the stop persists across logons, as `service stop` does on macOS. `service start`
  calls `Enable`, then `Start`, then `WaitHealthy`. `service restart` stops and starts without leaving it disabled.
* **D6. Remove the SCM path.** Delete `installWindowsService`, `setWindowsServiceEnv`, `removeWindowsService`,
  `uninstallWindowsService`, `windowsServiceInstalled`, the `svc.Run` dispatch in `runServe`, the `schtasks`
  pre-flight (F11) and the `scm` import (F15). `serve` on Windows runs the server loop directly under every launcher.
* **D8. Target binding.** On Windows, "installed" means the task exists **and** its one `Exec` action's command is
  this target, read from `Task.Definition`. This replaces F14 and gives `handOffUpdate` a real answer (F13), so an
  `update` run from inside the service hands off as on Linux and macOS.
* **D9. Refresh.** `service refresh` renders the definition this binary ships (D1 to D4), reads the stored one with
  `Task.Definition`, and compares them with `taskscheduler.DiffDefinitions`. Equal: no change. Different: keep the
  stored XML as the backup, `Register` the new one, and restore by registering the backup. An absent task is never
  created.
* **D10. Status and doctor.** `observeManager` on Windows reads `Task.Status`: `registration` is `Installed`,
  `enabled` is `Enabled`, `manager_process` is the first PID or `stopped`. `service doctor` reports the task, its
  `Disabled` switch, its last result, and whether its command is this binary.
* **D7. Stop request (Q2 (a)).** `serve` answers `POST /shutdown` by cancelling its serve context, which runs the
  normal drain. The route is on a handler used **only** by the primary named-pipe server: that handler serves the IPC
  mux's routes plus `/shutdown`. The TCP fallback listeners keep the IPC mux unchanged, so `/shutdown` is not
  reachable over TCP (F24). The route also requires the IPC bearer token, read from the user-only
  `magictools_auth.json`. `RequestStop` dials the primary pipe and posts to it. `StopGrace` is 30 s and the Windows
  job's `Poll.Timeout` is 40 s, because the library refuses a grace that is not shorter than the timeout
  (`task.go:193-198`). The health wait on Windows uses the same 40 s bound.
* **D11. Legacy SCM service (Q3, confirmed).** Detection uses `OpenSCManager` with `SC_MANAGER_CONNECT` and
  `OpenService` with `SERVICE_QUERY_STATUS`, which a standard user holds, never `mgr.Connect`. A detection error
  other than "does not exist" is reported, not treated as absent. `service install` refuses while
  `MagicToolsService` exists, and prints `sc.exe stop MagicToolsService` and `sc.exe delete MagicToolsService` to run
  once from an elevated shell. `service uninstall` removes it when the shell is already elevated. Otherwise it
  prints the same commands and exits nonzero. The data the old service wrote in the system profile is left
  untouched, and `service doctor` reports the legacy service and the location of that data.
* **D12. Console (Q1 (a)).** On Windows, `serve` calls `FreeConsole` at start when `GetConsoleProcessList` reports
  that it is the only process attached to its console. That is the case when Task Scheduler starts it. A `serve`
  started from a user's terminal shares that console and keeps it. Both procedures are loaded lazily from
  `kernel32`. The cost is accepted: with no console, a logoff ends the process without the drain (F22). The datastore
  relies on its own recovery at the next start.
* **D13. Crash restart (Q4 (a)).** The definition carries `RestartOnFailure` with `Interval` PT1M and `Count` 3,
  plus a `TimeTrigger` repeating every PT1M with no end. With `MultipleInstancesPolicy` IgnoreNew, the repeat starts
  the program only when no instance runs. `service stop` disables the task, and a disabled task does not run, so the
  repeat does not undo a stop.

### State table

| Case | State | Outcome and the test that pins it |
| :--- | :--- | :--- |
| Fresh install, standard user, no task | decided | Task registered (D1 to D4), started, healthy; no elevation. `TestWindowsTaskDefinitionRendersDecidedFields`; live `TestLiveTaskRegistersWithoutElevation` |
| Install, task exists, no `--force` | decided | Prints "already exists, use --force", exits 0, registers nothing. `TestInstallWindowsExistingTaskWithoutForce` |
| Install `--force`, task exists | decided | Stop, `Register` (create-or-update), start, wait healthy; on failure the previous XML is registered again. `TestInstallWindowsForceRestoresPreviousOnFailure` |
| Install while the legacy SCM service exists | decided (Q3) | Refused before registering; prints the elevated `sc.exe stop` and `sc.exe delete` commands; nonzero exit (D11). `TestInstallWindowsRefusesWhileLegacySCMExists` |
| Legacy detection gets an error other than "does not exist" | decided (Q3) | Reported as an error, not treated as absent (D11). `TestLegacySCMDetectionErrorIsNotAbsent` |
| Install fails after `Register` (start or health) | decided | Task deleted (fresh) or previous XML restored (force); error returned. `TestInstallWindowsRollsBack` |
| Registration denied (`service.ErrPermission`) | decided | Error names the task and says no elevation is needed for a per-user task; nothing else changed. `TestInstallWindowsPermissionDenied` |
| Binary path contains a quote | decided | Refused before `Register` (an `Exec` path cannot carry one). `TestWindowsTaskDefinitionRefusesQuote` |
| Binary path or value needs XML escaping (`&`, `<`, non-ASCII) | decided | Escaped; definition parses; `DiffDefinitions` against itself is empty. `TestWindowsTaskDefinitionEscapes` |
| `--service-env` with an allowlisted key | decided | Set before configuration is read. `TestServeServiceEnvAppliesAllowlisted` |
| `--service-env` with any other key, or no `=` | decided | `serve` fails before any listener opens. `TestServeServiceEnvRefusesUnknownKey` |
| `service start`, task disabled by an earlier stop | decided | `Enable`, `Start`, `WaitHealthy`. Fake-task test `TestWindowsStartEnablesThenWaits` |
| `service start`, task absent | decided | `service.ErrNotInstalled`, nonzero exit. `TestWindowsStartNotInstalled` |
| `service stop`, running | decided | Disabled, `POST /shutdown` over the pipe (D7), process ended only if it is still running after 30 s; stays disabled across logon. `TestWindowsStopDisablesAndPersists`, `TestWindowsStopRequestsShutdownFirst` |
| `/shutdown` over a TCP fallback listener | decided (Q2) | Not routed: 404 (D7, F24). `TestShutdownRouteOnlyOnPrimaryPipe` |
| `/shutdown` over the pipe without the bearer token | decided (Q2) | Refused: 401; serve keeps running (D7). `TestShutdownRequiresToken` |
| Stop request fails or the pipe is absent | decided (Q2) | The library ends the task's process; the stop still succeeds (F19). `TestWindowsStopRequestFailureStillEnds` |
| `service stop`, not running | decided | Disabled; exit 0. `TestWindowsStopNotRunning` |
| `service restart` | decided | Stop then start; ends enabled. `TestWindowsRestartEndsEnabled` |
| `service uninstall`, running | decided | Stop, `Delete`, remove `service.state`; idempotent. `TestWindowsUninstallStopsThenDeletes` |
| `service uninstall`, absent | decided | Exit 0, nothing changed. `TestWindowsUninstallAbsent` |
| `service uninstall`, legacy SCM service exists, not elevated | decided (Q3) | Task removed; the legacy commands are printed; nonzero exit (D11). `TestUninstallWindowsLegacyNotElevated` |
| `service uninstall`, legacy SCM service exists, elevated | decided (Q3) | Legacy service stopped and deleted, then the task is removed (D11). `TestUninstallWindowsLegacyElevatedRemoves` |
| `service uninstall`, elevated, legacy removal fails | decided (A4) | The task is still removed; the error is returned and nothing claims the legacy service is gone. `TestUninstallWindowsLegacyRemoveFails` |
| `service uninstall`, task removal fails, legacy SCM service exists | decided (A4) | Both errors are returned, so the elevated step is not lost. `TestUninstallWindowsTaskErrorStillReportsLegacy` |
| Legacy service in a pending state, or not stopped in time, or already marked for deletion | decided (A4) | The stop control's refusal does not end the removal; a delete that only marks the service is reported as pending, nonzero. `TestLegacyStopControlTolerated`, `TestLegacyDeleteOutcome` |
| `update`, task runs this binary | decided | Stop, replace, `Reconcile` reports no change, start, wait healthy. Fake-task test `TestWindowsUpdateSamePath` pins the `Installed` answer the updater acts on; the sequence is the library updater's (A3) |
| `update`, task runs another binary | decided | Treated as absent (D8); the task is not touched. `TestWindowsUpdateForeignTaskIsAbsent` pins the `Installed` answer; leaving an absent service alone is the library updater's (A3) |
| Task definition is not one Exec action | decided (A3) | Update treats it as absent (D8). `TestWindowsTaskTargets`, `TestTaskExecCommandReadsTheOneExec` |
| Task definition in stored form (UTF-16 declaration) | decided (A3, F26) | Its command is read. `TestTaskExecCommandReadsStoredForm` |
| `service stop` with a definition this program cannot read | decided (A3) | Stopped; stop does not read the definition. `TestWindowsStopNeedsNoDefinition` |
| `service refresh` of a task `service stop` disabled | decided (A3) | Registered with its switch off; never enabled. `TestWindowsRefreshKeepsADisabledTaskDisabled` |
| `service refresh` of a task that runs another binary, or is not one Exec action | decided (A3, Q6 (a)) | Refused, nothing registered; the error names the binary the task runs and `service install --force`. `TestWindowsRefreshRefusesAForeignTask` |
| `update`, binary moved (`RewritePath`) | decided | `Reconcile` rewrites the path; rollback calls `Restore`. Fake-task test `TestWindowsUpdateRewriteAndRestore` |
| `update` run from inside the service | decided | `handOffUpdate` sees the task (D8) and hands off. `TestWindowsHandOffSeesTask` |
| `service refresh`, stored equals rendered | decided | No change. `TestWindowsRefreshNoDiff` |
| `service refresh`, stored differs | decided | Backup kept, new XML registered; restore registers the backup. `TestWindowsRefreshRewritesAndRestores` |
| `service refresh`, task absent | decided | No change; never creates a task. `TestWindowsRefreshAbsentCreatesNothing` |
| `service status` / `--json` on Windows | decided | Fields from `Task.Status` (D10); `registration` true when installed (fixes F12). `TestWindowsStatusFromTaskStatus` |
| `service doctor`, standard user | decided | No `mgr.Connect`; reports task, switch, last result, target. `TestWindowsDoctorNeedsNoAdmin` |
| `service logs` | decided | Reads the user's `%LOCALAPPDATA%` log, which the task now writes. Existing test, unchanged path |
| User logs off | decided (Q1) | The task's `serve` has freed its console (D12), so no console event arrives. Windows ends it without the drain, and the next start recovers the datastore. Owner-run acceptance A3 |
| User logs on | decided | Logon trigger starts the service. Owner-run acceptance A1 |
| Two users on one machine | decided | Each user's install registers their own task under their own trigger; they share the default IDE port, so the second user's service fails to bind and reports it. Documented, not changed by this record |
| Console window at logon, task-started `serve` | decided (Q1) | `FreeConsole` when this is the console's only process; one brief flash (D12). `TestDetachConsoleOnlyWhenSoleProcess`; owner-run acceptance A4 |
| `serve` started from a user's terminal | decided (Q1) | Console kept: the terminal shell shares it (D12). `TestDetachConsoleOnlyWhenSoleProcess` |
| Crash or nonzero exit | decided (Q4) | Started again within about a minute by `RestartOnFailure` or the repeating trigger (D13). `TestWindowsTaskDefinitionHasRestartTriggers`; Phase 0 probe P0-4 records `RestartOnFailure` alone |
| Repeating trigger after `service stop` | decided (Q4) | The task is disabled, so the trigger starts nothing (D13). `TestWindowsStopDisablesAndPersists` |
| Data left in the system profile by the old service | decided (Q3) | Left untouched; `service doctor` reports its location (D11). `TestDoctorReportsLegacySCM` |
| Downstream server started by a `serve` with no console | decided (A2, D12 amended) | Started with `CREATE_NO_WINDOW` and `CREATE_NEW_PROCESS_GROUP`: no window opens. `TestPrepareCommandStartsChildrenWithoutAWindow` |
| `--service-env` value holding `%NAME%` of a set variable | decided (A2, Q5 (a)) | Install and refresh refuse it, naming the key, never the value (D14). PLAN Phase 3 `TestWindowsInstallRefusesExpandedServiceEnv` |
| `service install --bin-path` naming a binary other than the CLI's own | decided (A2, review finding 1) | The health wait expects the installed binary's state. `TestInstallWindowsProbesTheInstalledBinary`, `TestHealthProbeAtTargetAcceptsTheTarget` |
| Install fails after the install's context has ended | decided (A2, review finding 2) | Rollback runs on its own bounded context and still deletes or restores. `TestInstallWindowsRollsBackAfterTheInstallContextEnds` |
| Primary pipe held by a process other than the task's | decided (A2, review finding 4) | The stop request sends no token; it fails, and the library ends the task's process. `TestWindowsStopRequestRefusesAnotherPipeServer`, `TestVerifyServicePipeServerNamesTheListener` |

### Owner rulings

The owner ruled on 2026-12-02: Q1 (a), Q2 (a), Q3 confirmed as proposed, Q4 (a). The questions are kept below as
they were put. D7, D11, D12 and D13 record the rulings. D7 also records the pipe-only handler that F24 requires.

* **Q1. Console window.** The binary is a console program, so the task's process gets a visible console window at
  every logon (F20). Options: (a) `serve`, when it is the only process attached to its console
  (`GetConsoleProcessList` returns 1), calls `FreeConsole` at start: one brief flash at logon, no new artifact;
  (b) a second, GUI-subsystem build (`-H windowsgui`) used only as the task's action: no window, but a second release
  asset that `update` must replace in step; (c) accept the window. Both (a) and (b) leave the process with no
  console, so it receives no `CTRL_LOGOFF_EVENT` (F22) and a logoff ends it without the drain; the datastore then
  relies on its own recovery at the next start. Keeping a graceful logoff with no window would need a hidden window
  that answers `WM_QUERYENDSESSION`, a further change this record does not propose. **Recommended: (a)**, measured
  in PLAN Phase 0; if the flash is not acceptable on the owner's machine, (b).
* **Q2. Stop request (D7).** `Task.Stop` otherwise ends the process outright (F19), skipping the 30-second drain,
  `service.state` removal and the datastore close. Options: (a) `POST /shutdown` on the IPC mux, served only on the
  user-SID named pipe (F7), whose DACL already limits it to this user; (b) `CTRL_BREAK` through `AttachConsole` and
  `GenerateConsoleCtrlEvent`, measured upstream as delivered to Go as `SIGINT`, but dependent on the console Q1
  leaves; (c) none. **Recommended: (a)**, with `StopGrace` 30 s inside a `Poll.Timeout` of 40 s.
* **Q3. Migrating a machine that has `MagicToolsService`.** A standard user cannot delete or reconfigure a
  LocalSystem service an administrator created, so one elevated step is unavoidable on such a machine, once.
  Proposed: `service install` detects it and refuses until it is gone, printing `sc.exe stop MagicToolsService` and
  `sc.exe delete MagicToolsService` to run from an elevated shell; `service uninstall` removes it when already
  elevated; the system-profile data it wrote is left alone and `doctor` names its location. Confirm, or name the
  machines where it is not installed so detection can be dropped.
* **Q4. Crash restart.** SCM restarted after 5 s (`service_windows.go:127-136`). Task Scheduler's
  `RestartOnFailure` (minimum interval one minute) is documented for a task that fails, and whether it fires when an
  `Exec` program exits nonzero is not verified. Options: (a) `RestartOnFailure` PT1M × 3 plus a `TimeTrigger`
  repeating every PT1M with `IgnoreNew`, the pattern the library's consumer fixture registers (library 0032-MADR
  F19), restarting within about a minute; a stopped task is disabled, so the repeat does not undo `service stop`;
  (b) `RestartOnFailure` alone, after Phase 0 measures it; (c) no automatic restart. **Recommended: (a).**

## Consequences

* Good, because the service runs as the user: their config, data, logs, `PATH` and credentials, and the user's
  `proxy` reaches it over the primary pipe and the TCP fallback again (F5 to F8).
* Good, because no lifecycle step needs elevation, and a user-writable binary no longer runs as LocalSystem (F3, F9,
  F10).
* Good, because Windows joins the shared controller with a target-bound `Installed`, a real handoff, a real refresh,
  and a real status (F12 to F14).
* Good, because about 220 lines of SCM code and the registry write go away, and no dependency is added: the
  `taskscheduler` package is part of `go-selfupdate-lib` v1.26.3, already in `go.mod`.
* Neutral, because the service no longer runs with nobody logged on. That matches Linux without linger and macOS,
  and the owner asked for it.
* Bad, because a machine with the old service needs one elevated removal (Q3).
* Bad, because crash restart takes up to a minute, not 5 s (Q4).
* Bad, because logoff drain is bounded by Windows' own timeout, not by the 35 s the SCM gave.
* Bad, because a logon shows one brief console flash, and a logoff ends the service without its drain (D12).
* Bad, because `serve` gains a `/shutdown` route. It is limited to the user-only pipe and the bearer token (D7), and
  it lets a process running as the user stop the service, which that user could already do by ending the process.

## Confirmation

* Unit and fake-task tests named in the state table, on every OS where the logic is OS-independent and on the fleet
  Windows host for `//go:build windows` files.
* A live test, run on the fleet Windows host as a standard user, registers a **scratch** task (never
  `\mcp-server-magictools`) whose action is a test helper, not this module's binary, and checks that registration,
  `DiffDefinitions` read-back, start, status, stop and delete succeed without elevation.
* Owner-run acceptance on a Windows machine with no live magictools service: install as a standard user with no UAC
  prompt (A0), service starts at logon (A1), `proxy` reaches it over the pipe (A2), logoff drains (A3), `update`
  and `uninstall` need no UAC prompt (A4).
* Each new gate is shown to fail on a planted break in a scratch copy, per the global rules.

## Pros and Cons of the Options

### Per-user Task Scheduler logon task through `taskscheduler`

* Good, because a standard user registers, runs, stops and deletes their own task (F17).
* Good, because the backend is already a dependency, uses COM rather than `schtasks.exe` output, and implements every
  seam the update path uses (F16).
* Good, because the logon trigger gives exactly "start when the user logs on, run as that user" (D1, F21).
* Bad, because a task has no stop control event (Q2), no 5-second restart (Q4), and a console window (Q1).

### Keep SCM, run under the user's account

* Good, because SCM crash recovery and the stop control event stay.
* Bad, because creating or changing the service still needs elevation, which the owner ruled out.
* Bad, because the SCM must store the user's password and the account needs "Log on as a service"; a password
  change breaks the service.
* Bad, because the service still starts at boot, before the user logs on.

### SCM per-user service template

* Good, because Windows starts an instance per logged-on user.
* Bad, because the template service must be created by an administrator, and the per-user instances are named by
  Windows with a session suffix that the update path would have to discover.

### `Run` key or Startup-folder shortcut

* Good, because a standard user writes it and it starts at logon.
* Bad, because it has no state, no stop, no restart, no instance list and no library backend, so `update`, `status`,
  `stop` and rollback would all be hand-written.

### Restore `schtasks.exe /SC ONLOGON`

* Good, because it needs no elevation and was the behaviour before B2.
* Bad, because it parses a localized tool's output; the library replaced that approach with COM for that reason
  (library 0021-MADR, 0032-MADR F18 to F21), and the B2 comment's complaints about it stand.

## More Information

### Amendment A1 (2026-12-02): Phase 0 measurements

PLAN Phase 0 measured on the fleet Windows host, which runs a live `MagicToolsService`. The full output is in
[0026-PLAN-run-the-windows-service-as-the-logged-in-user.md](0026-PLAN-run-the-windows-service-as-the-logged-in-user.md),
Phase 0 pass 1.

* F1 and F9, measured: `SERVICE_START_NAME LocalSystem`; the process runs as `NT AUTHORITY\SYSTEM` in session
  `Services`; its binary is `C:\Users\<user>\AppData\Local\Programs\magictools\mcp-server-magictools.exe`.
* F5 and F6, measured: the system profile holds its own `config.yaml`, `servers.yaml`, `db` and `service.state` for
  the live pid. The user's profile holds a different `config.yaml` and `servers.yaml`, and a `service.state` for a pid
  that is not running. The service runs another configuration than the user's, and the user's CLI reads a stale
  state file.
* D1 to D3 and D13 register at medium integrity without elevation, and read back with no differences.
* D12: a task-started program is its console's only process, and `FreeConsole` leaves it with none.
* D13: `RestartOnFailure` alone did not restart a program that exited 1. The repeating trigger restarted it at each
  minute boundary, and did not start a disabled task in 180 s. Q4 (a) stands, and its repeating trigger is the
  mechanism that works.

No decision changes.

### Amendment A2 (2026-12-03): Phase 2 measurements and scope

* **F25, measured on the fleet Windows host.** Task Scheduler expands `%NAME%` in an Exec action's `Arguments`
  when `NAME` is set in the task's environment, after the text is stored unchanged: a scratch task registered with the
  arguments `"MCP_SOC_URL=http://localhost:47779/%USERNAME%/mcp"`,
  `"MCP_REC_URL=http://localhost:47669/%NO_SUCH_VAR_0026%/mcp"` and `"%%USERNAME%%"` stored them as sent, and its
  program received the first with the account name in place of `%USERNAME%`, the second unchanged, and the third as
  `%<account name>%`: `%%` is not an escape. A `--service-env` value (D4) holding `%NAME%` for a set variable
  therefore reaches `serve` changed. How to treat it is put to the owner as Q5 (below); D4's allowlist and its
  values are otherwise unchanged. The output is in the PLAN, Phase 2 pass 1.
* **Review findings 1, 2 and 4 (2026-12-03), implementation facts, no decision changed.** The install's health wait
  expects the binary it registered, not the executable running install; a rollback runs on its own bounded context,
  because the library acts on no ended context (`lifecycle.go:151`, `register.go:38`, `:95`); and the stop request
  sends the token only after `GetNamedPipeServerProcessId` shows the pipe's server is the task's process, so a process
  that took the pipe's name first never receives it. Each has a state table row.
* **D7 on Unix.** `startHTTPMode` is shared, so the primary listener on Linux and macOS, the user-only Unix socket,
  serves the same handler: `/shutdown` with the bearer token is on that socket too, and on no TCP listener on any OS.
  This changes no decision: the route stays on the primary listener alone and requires the token.
* **Q5 (ruled 2026-12-03: (a)).** Options were: (a) `service install` and `service refresh` refuse a
  `--service-env` value holding `%NAME%` where `NAME` is set in the installing user's environment, naming the key;
  (b) refuse any value holding a `%NAME%` pattern, set or not; (c) accept it and document the expansion. The owner
  chose (a), recorded as D14 and its state table row; PLAN Phase 3 implements it.
* **D14. Expanded arguments (Q5 (a)).** `service install` and `service refresh` refuse a service-environment value
  holding `%NAME%` where `NAME` is set in the installing user's environment, and the error names the key, not the
  value. A `%` that does not enclose a set variable's name, such as percent-encoding, is accepted.
* **D12, amended (Phase 2 review finding 3, ruled 2026-12-03).** A process that has no console gives each
  console-subsystem child it starts a new, visible console window. After D12's `FreeConsole`, every downstream server
  the service starts would therefore open a window, and so would those of a stdio `serve` an IDE launched alone on its
  console. The owner kept D12's detach for every `serve` that is its console's only process, and ruled that every
  downstream server on Windows starts with `CREATE_NO_WINDOW` beside `CREATE_NEW_PROCESS_GROUP`: a child's stdio are
  pipes and it is ended through `taskkill`, so it needs no window. Rejected: limiting the detach to service mode (a
  stdio `serve` would keep today's behaviour) and dropping the detach (one window for the whole session).
* **Releases between Phase 2 and Phase 4 (ruled 2026-12-03).** Phase 2 removes the SCM dispatch (D6). A build from
  these commits that replaced the binary an existing `MagicToolsService` runs would never report to the SCM, which
  times the start out (error 1053) and restarts it by its recovery actions. Commits to `main` continue, but no tag
  or release is cut until Phase 4, which detects the legacy service (D11), has landed.

### Amendment A3 (2026-12-03): Phase 3 facts and scope

No decision changes. Facts the Phase 3 review established, each with a state table row or a test:

* **F26, read.** Task Scheduler returns a stored definition (`IRegisteredTask::get_Xml`) beginning
  `<?xml version="1.0" encoding="UTF-16"?>`, though the COM API hands over decoded text (go-selfupdate-lib's
  `testdata/definitions/*.stored.xml` and its README). Go's XML decoder refuses a declared non-UTF-8 encoding unless
  a `CharsetReader` is set; the library sets a pass-through one, and so does D8's reading of the task's command.
* **D8, applied.** A task whose definition is not exactly one Exec action is not this binary's task: update treats it
  as absent, as it treats a task that runs another binary.
* **D5 with Phase 3 step 6.** The shared controller resolves the expected executable only where it is used, in the
  health probe; `service stop` does not read the task's definition, so a definition this program cannot read never
  keeps the service from being stopped.
* **D9, applied.** Register sets the task's switch from the definition (`register.go`), so a refresh of a task
  `service stop` disabled renders `Settings/Enabled` false; the task is never enabled, not even between two calls.
  `DiffDefinitions` does not compare the switch.
* **D10, applied.** `loaded` is whether Task Scheduler runs an instance; D10 names it nowhere else.
* **Q6 (ruled 2026-12-03: (a)).** Refresh rendered the definition for the binary running it, as the Linux and macOS
  refreshes do, so a refresh run from another copy pointed the task at that copy. Options were: (a) on Windows,
  refresh changes nothing when the task runs another binary, or is not one Exec action, and says which binary it runs
  and how to repoint it (`service install --force` from the intended copy); (b) the same on every OS; (c) keep
  repointing, as the other platforms do. The owner chose (a): D8's target binding applies to refresh on Windows. Linux
  and macOS are unchanged by this record.

### Amendment A4 (2026-12-03): Phase 4 facts

No decision changes.

* **F27, measured on the fleet Windows host, which runs a real `MagicToolsService`.** From a non-elevated process at
  medium integrity in the console session: `OpenSCManager` with `SC_MANAGER_CONNECT` succeeded; `OpenService` of
  `MagicToolsService` with `SERVICE_QUERY_STATUS` succeeded (state 4, running); `OpenService` of a name that does not
  exist returned `ERROR_SERVICE_DOES_NOT_EXIST`; `OpenSCManager` with `SC_MANAGER_ALL_ACCESS` was denied (F3). D11's
  detection needs no elevation. The output is in the PLAN, Phase 4 pass 1.
* **D11's elevated removal, applied.** `mgr`'s `Control` hands back `ERROR_SERVICE_CANNOT_ACCEPT_CTRL` and
  `ERROR_INVALID_SERVICE_CONTROL` (a service in a pending state, such as a start that will time out with error 1053)
  as well as `ERROR_SERVICE_NOT_ACTIVE`; removal goes on to the delete after each. A delete of a service that has not
  stopped, or of one already marked for deletion, only marks it, so uninstall reports it as pending, never removed, and
  exits nonzero. The refusal text says that a service already deleted goes once it stops.
* **D11's order, as the state table has it.** Elevated, uninstall removes the legacy service first, then the task; not
  elevated, it removes the task and then fails with the commands. A task removal that fails still reports the legacy
  service.

* Supersedes the two Windows rows of
  [0012-MADR-make-the-per-user-launchagent-lifecycle-correct-restartable-and-verifiable.md](0012-MADR-make-the-per-user-launchagent-lifecycle-correct-restartable-and-verifiable.md):
  A6's "Windows reconcile is `scm.Service.Reconcile`" and "Windows update reconcile". When this record is accepted,
  0012 gets a dated amendment pointing here; its text is not rewritten.
* Live-service rules:
  [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md)
  and the root `CLAUDE.md`. No test may end a process it did not start; the live test ends only the helper its
  scratch task started.
* Implementation: [0026-PLAN-run-the-windows-service-as-the-logged-in-user.md](0026-PLAN-run-the-windows-service-as-the-logged-in-user.md).
