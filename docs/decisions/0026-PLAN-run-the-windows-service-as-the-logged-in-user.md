---
status: implemented
date: 2026-12-05
associated-madr: "0026-MADR-run-the-windows-service-as-the-logged-in-user.md"
---

# Implement the Windows service as a per-user logon task

Associated MADR: [0026-MADR-run-the-windows-service-as-the-logged-in-user.md](0026-MADR-run-the-windows-service-as-the-logged-in-user.md)

## Goal

On Windows, `service install`, `start`, `stop`, `restart`, `status`, `doctor`, `refresh`, `update` and `uninstall`
manage one Task Scheduler task, `\mcp-server-magictools`, that runs `serve` as the logged-in user, starts at that
user's logon, and needs no elevation. The LocalSystem SCM service code is removed.

## Scope

In scope:

* `cmd/mcp-server-magictools/service.go` (Windows install, uninstall, doctor, pre-flight)
* `cmd/mcp-server-magictools/service_windows.go` and `service_other.go` (SCM code removed; task and legacy-detection
  code in its place)
* new `cmd/mcp-server-magictools/service_task_definition.go` (OS-independent rendering) and its test
* `cmd/mcp-server-magictools/service_job_other.go` (Windows job)
* `cmd/mcp-server-magictools/serve.go` (`--service-env`; `runServe` without `svc.Run`)
* `cmd/mcp-server-magictools/service_refresh.go`, `service_status.go`, `update_service.go`, `service_names.go`
* `cmd/mcp-server-magictools/main.go`: the pipe-only handler that carries `POST /shutdown` (D7)
* the Windows rows of the existing service tests, and new tests named below
* `docs/guides/services-and-transports.md`, `platform-installation.md`, `operations-and-security.md`,
  `repository-assessment.md`, `cli-reference.md` if it names the SCM, and `docs/README.md` status rows
* a dated amendment to 0012-MADR pointing at 0026-MADR

Out of scope: Linux and macOS behaviour; the IPC pipe naming in `internal/ipc/ipc_windows.go`; deleting data the old
service left in the system profile; a GUI launcher (Q1 ruled (a)); a hidden window for a graceful logoff; any run of a built binary of this module on
a machine with a live magictools service; `go.mod` and `go.sum`, which do not change.

## Grounding Reference

Read at `f76a399` on 2026-12-02. Re-ground every line at execution HEAD in Phase 0 and amend this list and the
MADR's fact table where a line moved.

* `service_windows.go:32-42` (`runServe` SCM dispatch), `:99-154` (install), `:159-167` (registry env),
  `:170-219` (remove, uninstall, installed)
* `service.go:58-70` (default bin path), `:131-136` (`schtasks` pre-flight), `:150-165` (post-install health),
  `:656-695` (`installWindows`, `uninstallWindows`), `:938-948` (doctor Windows branch)
* `service_job_other.go:16-26`; `service_lifecycle.go:38-76`, `:109-126`
* `service_refresh.go:39-60`, `:108-116`, `:175-202`
* `service_status.go:31-37`, `:94-115`
* `update_service.go:54-70`, `:192-227`; `update.go:86-104`
* `serve.go:17-31`; `infra_windows.go:19-23`
* `main.go:693-707` (IPC mux), `:730-741` (primary pipe server), `:755-766` (TCP fallback servers on the same mux)
* `internal/config/config.go:175-209`; `internal/ipc/ipc_windows.go:13-39`; `internal/ipc/ipc.go:28-39`
* library `taskscheduler/task.go:63-115`, `:157-203`; `register.go:37-58`, `:132-169`; `lifecycle.go:139-211`,
  `:293-393`; `reconcile.go:37-117`; `status.go:18-103`; `definition.go:61-98`, `:194-227`

## Prerequisites

* The MADR is `accepted` with Q1 to Q4 ruled (done 2026-12-02: Q1 (a), Q2 (a), Q3 confirmed, Q4 (a); D7, D11, D12
  and D13).
* This PLAN is approved, and the owner says `proceed`, `execute the plan` or `do phase N`.
* Work happens on a branch, not on `main`.
* The fleet Windows host is reachable through `available-dev-hosts`.

## Phase 0: re-ground and measure

Read-only in this tree. Probes run in a scratch clone on the fleet Windows host, never in this working tree.

1. Re-ground every line in the Grounding Reference at HEAD. Record moved lines in the execution record.
2. Load `available-dev-hosts`; run `pick-host --need windows`. Every Windows command below runs there through
   `scripts/run-on-host`.
3. Confirm the host has no live magictools service, or that the probes neither run this module's binary nor use the
   names `\mcp-server-magictools` or `MagicToolsService`. Probes use the task name `mcp-server-magictools-probe-<n>`
   and a helper program built from the scratch clone's test data, not this module.
4. As a standard user (medium integrity), measure and record:
   * P0-1: `Task.Register` of a D1 to D3 definition, with the `LogonTrigger` `UserId` set, succeeds without
     elevation.
   * P0-2: `Task.Definition` read back compares equal to the rendered definition under `DiffDefinitions`.
   * P0-3: a helper started by the task reports the count `GetConsoleProcessList` returns (D12 expects 1). After
     `FreeConsole` it reports that it has no console. The visible flash itself is for the owner to observe in Phase 6.
   * P0-4: a helper that exits 1 under a task with `RestartOnFailure` PT1M and no repeating trigger is restarted
     within three minutes, or is not. The result is recorded; D13 keeps the repeating trigger either way.
   * P0-6: a helper task with the D13 repeating trigger, disabled, does not start within three minutes.
   * P0-5: the planned live test file passes `internal/testsafety`'s guard, or the guard's finding is recorded.
5. Delete every probe task. Record the commands and their output, not a summary, in the execution record.

Exit: every fact re-grounded; P0-1 to P0-6 recorded; any fact that differs is amended in the MADR and re-approved
before Phase 1.

## Phase 1: the definition and the service environment (OS-independent)

1. Add `service_task_definition.go`: `windowsTaskDefinition{User, Command, Args, WorkDir}` and
   `renderWindowsTaskDefinition`, which emits the D1 to D3 XML with every value escaped, refuses a `"` in `Command`,
   and parses its own output before returning. It includes the D13 triggers and `RestartOnFailure`.
2. Add the hidden, repeatable `serve --service-env KEY=VALUE` flag. Before `ServeFunc` runs, each value is applied
   with `os.Setenv`; a key outside `MCP_SERVICE_MODE`, `MCP_ENDPOINT_IDE_PORT`, `MCP_REC_URL`, `MCP_SOC_URL`, or an
   argument with no `=`, returns an error before configuration is read.
3. ~~`defaultWindowsTaskDefinition(binPath)`~~ `defaultWindowsTaskDefinition(windowsTaskOptions{BinPath, User})`
   (deviation, ruled 2026-12-03; see the Phase 1 execution record) builds the args from the same resolvers
   `installWindows` uses today
   (`config.ResolveBindAddr("")`, `resolveRecallURL`, `resolveSocraticURL`), so install and refresh render the same
   text.
4. Tests (run on every OS):
   * `TestWindowsTaskDefinitionRendersDecidedFields`: principal, logon trigger user, every D2 setting, the action,
     the working directory; `DiffDefinitions(rendered, rendered)` is empty.
   * `TestWindowsTaskDefinitionEscapes`: `&`, `<`, a non-ASCII path.
   * `TestWindowsTaskDefinitionRefusesQuote`.
   * `TestWindowsTaskDefinitionHasRestartTriggers`: `RestartOnFailure` PT1M × 3, a `TimeTrigger` repeating every PT1M
     with no end, `MultipleInstancesPolicy` IgnoreNew.
   * `TestServeServiceEnvAppliesAllowlisted`, `TestServeServiceEnvRefusesUnknownKey` (uses `t.Setenv` scoping).

Exit: no blocker; every Phase 1 row tested; a planted break (drop `ExecutionTimeLimit`; accept an unknown key) is
caught on a scratch copy.

## Phase 2: the Windows lifecycle on the task

1. Add a package seam `windowsTask` (the `selfupdate.Lifecycle`, `Reconciler` and `Detacher` methods plus `Register`,
   `Definition`, `Delete`, `Enable`, `Status`) implemented by `*taskscheduler.Task`, and a fake for tests. The
   library's own fakes are internal to it.
2. `newPlatformJob` on Windows returns `taskscheduler.New(taskscheduler.Options{Name: cmdName, Probe:
   probeServiceHealth, Poll: service.PollOptions{Interval: 250 * time.Millisecond, Timeout: 40 * time.Second},
   RewritePath: true, RequestStop: requestServiceShutdown, StopGrace: 30 * time.Second})` (D7). (Deviation, ratified
   2026-12-03: the options take a probe target; install's expects the binary it registered, review finding 1.)
3. D7: in `main.go`, build `pipeMux` holding the IPC mux's routes plus `POST /shutdown` ~~behind
   `polymorphicAuthMiddleware` with the IPC token~~ with its own constant-time check of the IPC token (deviation,
   ratified 2026-12-03: that middleware skips auth on the pipe). The primary-pipe server (`:730-741`) serves `pipeMux`; the TCP
   fallback servers (`:755-766`) keep serving the unchanged `ipcMux`; the IDE listener is untouched. The handler
   answers 202 and ~~cancels the serve context~~ runs the same once-only ordered drain as a signal, which cancels it.
   `requestServiceShutdown` dials `ipc.DialPrimary`, checks that the pipe's server is the task's process (review
   finding 4), reads the token from `ipc.ReadAuthFile`, and posts. Tests: `TestShutdownRouteOnlyOnPrimaryPipe` (404 through the TCP handler),
   `TestShutdownRequiresToken` (401, context not cancelled), `TestShutdownCancelsServeContext`.
4. D12: in `serve` on Windows, before `ServeFunc`, call `FreeConsole` when `GetConsoleProcessList` returns 1, through
   lazy `kernel32` procedures. The decision is a pure function behind a seam: `TestDetachConsoleOnlyWhenSoleProcess`
   (1 detaches; 0, 2 and an error do not).
5. Rewrite `installWindows`: render (Phase 1), `Register`, `Start`, `WaitHealthy`; existing task without `--force`
   prints and returns; with `--force` keep the stored XML and register it again on failure; fresh install deletes the
   task on failure. Map `service.ErrPermission` to the D-row message.
6. Rewrite `uninstallWindows`: `Stop`, `Delete`, `cleanupServiceArtifacts`; absent is success.
7. `service start` on Windows calls `Enable` before the shared start; stop and restart keep the shared controller.
8. Delete the SCM code (D6): `installWindowsService`, `setWindowsServiceEnv`, `removeWindowsService`,
   `uninstallWindowsService`, `windowsServiceInstalled`, the `svc.Run` handler and dispatch, the `schtasks`
   pre-flight, the `scm` and `registry` imports, and their `service_other.go` stubs. ~~`windowsServiceName` stays only
   for Phase 4's legacy detection.~~ `windowsServiceName` is deleted with them, since nothing uses it and the Windows
   lint exit needs `0 issues.`; Phase 4 adds it back beside its detection (deviation, ratified 2026-12-03).
9. Tests: `TestInstallWindowsExistingTaskWithoutForce`, `TestInstallWindowsForceRestoresPreviousOnFailure`,
   `TestInstallWindowsRollsBack`, `TestInstallWindowsPermissionDenied`, `TestWindowsStartEnablesThenWaits`,
   `TestWindowsStartNotInstalled`, `TestWindowsStopDisablesAndPersists`, `TestWindowsStopRequestsShutdownFirst`,
   `TestWindowsStopRequestFailureStillEnds`, `TestWindowsStopNotRunning`,
   `TestWindowsRestartEndsEnabled`, `TestWindowsUninstallStopsThenDeletes`, `TestWindowsUninstallAbsent`.
10. (Amendment, ruled 2026-12-03.) Add `scripts/plant.py`, standard-library Python 3.12: it reads a JSON case file
    (each case: name, file, anchor, replacement, test), copies the tree to a scratch directory outside it, asserts
    the anchor occurs once, plants, runs `go test -run '^<test>$' -count=1` on the test's package, and prints
    `CAUGHT` or `FAIL <case>: <why>` for every case, going on after a failure; it exits 1 if any case is not caught
    and never writes the source tree. Commands run from argument lists, never `shell=True`. Each phase's cases go in
    `scripts/plants/0026-phase-N.json`, starting with Phase 1's ten cases (so its plant table can be reproduced) and
    Phase 2's. `.gitignore` already ignores `__pycache__/`. The harness's own check: a case whose break no test
    catches, and a case whose anchor is missing, each print a `FAIL` line and the run exits 1.
11. (Amendment, ruled 2026-12-03.) Fix the two `GOOS=windows golangci-lint` findings in `service_lock_windows.go`
    (one `errorlint`, one `gosec`) test first, each with a test that fails before the fix where the finding is a
    behaviour; a finding with no behaviour to test is fixed and shown cleared by the lint run.
12. (Amendment, ruled 2026-12-03: MADR D12 amended.) `internal/client/process_windows.go` `prepareCommand` starts
    every downstream server with `CREATE_NO_WINDOW` beside `CREATE_NEW_PROCESS_GROUP`. Test:
    `TestPrepareCommandStartsChildrenWithoutAWindow` (Windows; builds the command, never starts it).

Exit: no blocker; every Phase 2 row tested on the fleet Windows host; `go build ./...` passes for
`GOOS=windows`, `linux` and `darwin`; `GOOS=windows golangci-lint run ./cmd/mcp-server-magictools/...` reports
`0 issues.`; planted breaks (skip `Enable` in start; leave the task on install failure), run through
`scripts/plant.py`, caught.

## Phase 3: update, refresh, status and doctor

1. `serviceDefinitionTargets` and `updateLifecycle.Installed` on Windows: read `Definition`, take the one `Exec`
   `Command`, compare with `samePath` rules (case-insensitive, cleaned) to the target (D8).
2. `refreshWindowsService`: render, `Definition`, `DiffDefinitions`; on difference keep the stored XML in the
   receipt, `Register` the new XML; `restoreServiceDefinition` on Windows registers the backup (D9).
3. `observeManagerStatus` on Windows reads `Status` (D10). `service doctor` Windows branch reports installed,
   `Disabled`, `LastResult`, and the target check; it never calls `mgr.Connect`.
4. Tests: `TestWindowsUpdateSamePath`, `TestWindowsUpdateForeignTaskIsAbsent`, `TestWindowsUpdateRewriteAndRestore`,
   `TestWindowsHandOffSeesTask`, `TestWindowsRefreshNoDiff`, `TestWindowsRefreshRewritesAndRestores`,
   `TestWindowsRefreshAbsentCreatesNothing`, `TestWindowsStatusFromTaskStatus`, `TestWindowsDoctorNeedsNoAdmin`.
5. (Amendment, ruled 2026-12-03: MADR D14.) `service install` and `service refresh` refuse a service-environment
   value holding `%NAME%` where `NAME` is set in the installing user's environment; the error names the key, never
   the value. Test: `TestWindowsInstallRefusesExpandedServiceEnv` (a set name refused; an unset name and
   percent-encoding such as `%20` accepted).
6. The shared `service start` and `restart` probe on Windows expects the task's own `Exec` command, read with
   `Definition` as D8 reads it, in place of the CLI's executable (the CLI's until then, as on Linux).
7. (Amendment, ruled 2026-12-03: MADR A3, Q6 (a).) On Windows, `service refresh` refuses a task that runs another
   binary, or is not one Exec action: it registers nothing, and its error names the binary the task runs and
   `service install --force`. Test: `TestWindowsRefreshRefusesAForeignTask`.

Exit: no blocker; every Phase 3 row tested; planted breaks (report a foreign task installed; refresh creates an
absent task) caught.

## Phase 4: the legacy SCM service (D11)

1. `legacySCMServicePresent()`, beside `windowsServiceName = "MagicToolsService"` added back (Phase 2 deleted the
   unused constant): `windows.OpenSCManager(nil, nil, SC_MANAGER_CONNECT)`,
   `windows.OpenService(..., "MagicToolsService", SERVICE_QUERY_STATUS)`; `ERROR_SERVICE_DOES_NOT_EXIST` is absent;
   any other error is reported, not treated as absent. Off Windows it returns false.
2. `installWindows` refuses while it is present and prints `sc.exe stop MagicToolsService` and
   `sc.exe delete MagicToolsService` for an elevated shell.
3. `uninstallWindows`: when elevated (`windows.GetCurrentProcessToken().IsElevated()`), stop and delete the legacy
   service through `mgr`; otherwise print the commands, finish the task removal, and exit nonzero.
4. `service doctor` reports the legacy service and the system-profile data location
   (`%SystemRoot%\System32\config\systemprofile\AppData\Roaming\mcp-server-magictools`); it deletes nothing.
5. Tests through a seam: `TestInstallWindowsRefusesWhileLegacySCMExists`, `TestLegacySCMDetectionErrorIsNotAbsent`,
   `TestUninstallWindowsLegacyNotElevated`, `TestUninstallWindowsLegacyElevatedRemoves`, `TestDoctorReportsLegacySCM`.

Exit: no blocker; Q3 rows tested; a planted break (treat access-denied as absent) caught.

## Phase 5: docs, the 0012 amendment and the live test

1. Rewrite the Windows lines named in the MADR's F23: the service is a per-user Task Scheduler task,
   `\mcp-server-magictools`, needs no Administrator, starts at logon; describe `service stop` persistence, the
   restart within about a minute (D13), the logon flash and the undrained logoff (D12), the pipe-only `/shutdown`
   route in the listener layout (D7), the one elevated migration step (D11), and how to remove the task by hand
   (`schtasks /Delete /TN \mcp-server-magictools /F`, no elevation). Remove repository-assessment item 7 as done.
2. Add the dated amendment to 0012-MADR's Windows rows pointing at 0026-MADR.
3. Add `service_task_live_windows_test.go` (`//go:build windows`, skipped unless an opt-in environment variable is
   set): register a scratch task running a test helper, read back, `DiffDefinitions`, start, `Status`, stop,
   delete; as a standard user. Named `TestLiveTaskRegistersWithoutElevation`.
4. Update `docs/README.md` status rows.

Exit: `make check-records` and `make markdownlint` pass; the live test passes on the fleet Windows host and fails on
a planted break (render `RunLevel` `HighestAvailable`, which a standard user cannot register).

## Phase 5b: green CI before release (deviation, ruled 2026-12-04)

CI's Linux job runs `make lint` (golangci-lint v2.15.0 over `./...`) and fails on four findings in code from
`f76a399`, a records commit that also carried a `go fix` modernize sweep with no record of its own. While it fails,
the publish jobs are skipped, so no release of this PLAN's work can be cut. The owner ruled on 2026-12-04 to fix them
here rather than under a new pair. Files added to scope: `internal/testsafety/guard_third_read_test.go`,
`internal/handler/inventory_annotations_test.go`, `internal/handler/pipeline_tools.go`.

1. Merge the lone `import "maps"` into the import block of `guard_third_read_test.go` (goimports).
2. Delete the unused `boolPtr` from `inventory_annotations_test.go` (unused). Its one caller,
   `annotations_wire_test.go` (`//go:build magictoolstestseam`, which `make test` sets), is invisible to the untagged
   lint; that call is inlined as `new(false)`, as the helper's `//go:fix inline` directive asks, so the tagged build
   still compiles. `internal/handler/annotations_wire_test.go` is added to scope.
3. Remove the blank first line of the two `slices.Backward` loop bodies in `topologicalSort` (whitespace).

Exit: `golangci-lint run -c .golangci.yml ./...` with `GOOS=linux CGO_ENABLED=0` reports `0 issues.` where it
reported these four, and the same with `--build-tags magictoolstestseam`; the two packages' tests pass with and
without that tag; no behaviour changes.

## Phase 6: owner-run acceptance

On a Windows machine with no live magictools service, as a standard user, the owner runs and records:

* A0: `service install` completes with no UAC prompt; `service status --json` shows `registration: true` and a
  verified identity.
* A1: after logoff and logon, the service is running without any command.
* A2: an MCP client using `proxy` reaches the service over the named pipe.
* A3: after a logoff (which ends the service undrained, D12) the next logon starts it and the datastore opens.
* A4: `update` (or a forced reinstall from a newer build) and `service uninstall` complete with no UAC prompt; at
  logon only a brief console flash appears, and no window stays open.
* A5: ending the `serve` process from Task Manager is followed by a restart within about a minute; after
  `service stop` it stays stopped through that minute and through a logon.

Exit: A0 to A5 recorded. Only then is this PLAN `complete`.

## Verification

* Before staging: `gofmt -l` on the staged Go files and `golangci-lint run` on their packages with the repository's
  `.golangci.yml` (no pre-add wrapper exists here).
* Before every commit: `make check-records` and `make markdownlint`.
* Single-package runs may stay on the session host: `go test ./cmd/mcp-server-magictools -run 'WindowsTask|ServeServiceEnv'`.
* Suite runs are heavy: `go test ./...` on the fleet Windows host through `scripts/run-on-host`, and on a host from
  `pick-host` for Linux and macOS; any `-race` run through `run-on-host --race`. One heavy run per host at a time.
* Cross-builds: `GOOS=windows GOARCH=amd64 go build ./...`, `GOOS=linux`, `GOOS=darwin`.
* Each new test is shown to fail on its planted break in a scratch copy before the phase is closed; the handoff
  names the break and the failure output.

## Rollback

* Release notes state: Windows service moves from a LocalSystem SCM service to a per-user logon task; no
  Administrator is needed; machines with `MagicToolsService` need the one elevated removal from Q3.
* Rollback is reverting this PLAN's commits. A machine that installed the task removes it with
  `schtasks /Delete /TN \mcp-server-magictools /F` as the same user, then installs with the older binary (which
  needs elevation again).
* ~~Commits land one per phase, after that phase's checks pass, on a branch, never on `main`.~~ Commits land one per
  phase, after that phase's checks pass, on `main`, committed and pushed by the owner (owner instruction,
  2026-12-02: no feature branches).
* No tag or release is cut from these commits until Phase 4 has landed (ruled 2026-12-03, MADR Amendment A2): from
  Phase 2 on, `serve` no longer answers the SCM, so a build that replaced the binary of an existing
  `MagicToolsService` would fail its starts (error 1053) until Phase 4 detects and refuses that service.

## Completion Criteria

* Every decided row of the MADR's state table has its named test, passing on the hosts named in Verification.
* Every new test was seen to fail on its planted break, recorded in the Execution Record.
* No reference to `mgr.Connect`, `svc.Run`, `CreateService`, the `Services\MagicToolsService` registry key or the
  `schtasks` pre-flight remains in `cmd/`, except Phase 4's read-only legacy detection and its elevated removal, which
  step 3 makes through `mgr` (`service_legacy_windows.go`).
* The guides named in the MADR's F23 describe the task, and 0012-MADR carries its amendment.
* Owner-run acceptance A0 to A5 is recorded.
* `make check-records` and `make markdownlint` pass.

## Execution Record

### Approval

2026-12-02: the owner accepted the MADR with Q1 (a), Q2 (a), Q3 confirmed and Q4 (a), then approved this PLAN
("accepted proceed").

Owner grants given during Phase 0, recorded with their limits:

* "you can do whatever you need to with the service on the windows host": covers the live `MagicToolsService` on
  the fleet Windows host only. Phase 0 did not use it; the service was running before and after.
* "you have permissions and approval to commit, push, and tag, to main, for this session": the organization's git
  policy (ADR 011) forbids commit, push and merge on `main`. That policy takes precedence over a session grant, so
  this work is committed and pushed on `feature/windows-user-logon-task`, and the merge to `main` stays with the
  owner.

### Phase 0, pass 1 (2026-12-02)

**Re-grounding.** HEAD is `f76a399`. `git diff --stat f76a399 HEAD -- cmd internal go.mod go.sum` is empty, so every
line in the Grounding Reference holds. The only addition is `main.go:693-707`, `:730-741` and `:755-766`, read at
acceptance (MADR F24).

**Host.** The fleet Windows host (windows/amd64, Windows 11 Home, go1.27.4). Its ssh shell is an elevated
administrator (integrity `0x3000`), so, as library 0032-PLAN did, the probes ran inside a driver task registered
from that shell with `InteractiveToken` and `LeastPrivilege`. The account was signed in at the console (session 1).

**The live legacy service on that host, read only:**

* `sc.exe qc MagicToolsService`: `START_TYPE 2 AUTO_START`,
  `BINARY_PATH_NAME C:\Users\<user>\AppData\Local\Programs\magictools\mcp-server-magictools.exe serve`,
  `SERVICE_START_NAME LocalSystem`.
* `tasklist /V`: the one `mcp-server-magictools.exe` process, pid 14148, session `Services`, user
  `NT AUTHORITY\SYSTEM`. It owns the listener on port 48080.
* `%APPDATA%\mcp-server-magictools\` (the user's) holds `config.yaml` (1,458 bytes), `servers.yaml` (3,080 bytes)
  and `service.state` for pid 47292, which is not running.
  `C:\Windows\System32\config\systemprofile\AppData\Roaming\mcp-server-magictools\` holds a different
  `config.yaml` (12,513 bytes), a different `servers.yaml` (13,085 bytes), its own `db`, and the `service.state`
  for the live pid 14148. Both state files claim `localhost:48080`.

**Probes.** Built outside the tree as a scratch Go module (`p0probe`) against `go-selfupdate-lib` v1.26.3's
`taskscheduler` API, vetted and cross-compiled with `CGO_ENABLED=0 GOOS=windows GOARCH=amd64`, copied to a scratch
folder in the host's `%TEMP%`, and run as `p0probe.exe launch <dir> [driver|driver-repeat]`. Task names were
`mcp-server-magictools-probe-driver` and `-probe-1` to `-probe-3`. Output, with identifiers replaced:

```text
launcher identity: {PID:50956 Session:0 Integrity:0x3000 Elevated:true}
02:45:31 driver identity: {"pid":6072,"session":1,"integrity_rid":"0x2000","elevated":false}
02:45:31 P0-1 register mcp-server-magictools-probe-1 (logon trigger for the user, repeating trigger, RestartOnFailure, D2 settings): ok
02:45:31 P0-2 DiffDefinitions(stored, rendered): err=ok diffs=null
02:45:32 P0-4 register mcp-server-magictools-probe-2: ok
02:45:32 P0-4 start mcp-server-magictools-probe-2: ok
02:45:32 P0-3 start mcp-server-magictools-probe-1: ok
02:45:34 P0-3 console report: {"identity":{"pid":52088,"session":1,"integrity_rid":"0x2000","elevated":false},"console_procs_before":1,"console_window_before":true,"console_window_visible_before":false,"free_console_ok":true,"console_procs_after":0,"console_window_after":false}
02:45:59 P0-6 after disable: runs=1 status={"installed":true,"enabled":false,"disabled":true,"state":"disabled","running":false,"pids":null,"last_result":0}
02:48:59 P0-6 after 180 s disabled: runs=1 (was 1) status={"installed":true,"enabled":false,"disabled":true,"state":"disabled","running":false,"pids":null,"last_result":0}
02:48:59 P0-4 after ~210 s: fail-runs=1 status={"installed":true,"enabled":true,"disabled":false,"state":"ready","running":false,"pids":null,"last_result":1}
02:48:59 cleanup delete mcp-server-magictools-probe-2: ok
02:48:59 cleanup delete mcp-server-magictools-probe-1: ok
delete driver: ok

02:49:35 driver identity: {"pid":40260,"session":1,"integrity_rid":"0x2000","elevated":false}
02:49:35 P0-7 register mcp-server-magictools-probe-3 (repeating trigger, action exits 1): ok
02:50:15 P0-7 t+40s: runs=2 ... "last_result":1
02:51:35 P0-7 t+120s: runs=3 ... "last_result":1
02:52:15 P0-7 t+160s: runs=4 ... "last_result":1
02:52:55 P0-7 run times: 02:49:35Z, 02:50:01Z, 02:51:01Z, 02:52:01Z
02:52:56 cleanup delete mcp-server-magictools-probe-3: ok
delete driver: ok
```

| Probe | Result | Bearing |
| :--- | :--- | :--- |
| P0-1 | Registration at medium integrity, not elevated, succeeded with the logon trigger, repeating trigger, `RestartOnFailure` and every D2 setting | D1 to D3 and D13 hold for a standard token |
| P0-2 | Read-back compares equal to the rendered definition: no differences. Task Scheduler stored the principal as `<sid>`, kept the logon trigger's `UserId` as `<host>\<user>`, and dropped `RunLevel` `LeastPrivilege` and other defaults, as library 0032-MADR F13 describes | D9's refresh comparison works on this shape |
| P0-3 | The task-started program is its console's only process (1); a console window exists and is not visible; `FreeConsole` succeeds and leaves 0 processes and no window | D12's test (`== 1`) matches what Task Scheduler gives. Whether anything flashes on screen is still owner acceptance A4 |
| P0-4 | `RestartOnFailure` PT1M × 3 did not restart a program that exited 1: one run in about 210 s, last result 1 | `RestartOnFailure` alone does not restart a crashed service; D13's repeating trigger is required |
| P0-5 | Not run on a file: the planned live test does not exist yet. The guard's primitives (`internal/testsafety/guard.go:82-105`) are kill and signal calls, `os.FindProcess`, gopsutil, `.Kill`, `.Signal`, `.Environ` and the `taskkill`, `systemctl`, `launchctl` and `kill` commands. The planned test calls only `taskscheduler` methods | Run the guard on the real file in Phase 5 |
| P0-6 | A disabled task with the repeating trigger ran 0 times in 180 s | `service stop` persists (D5, D13) |
| P0-7 | An enabled task with the repeating trigger, whose program exits 1, ran again at each minute boundary: 02:50:01, 02:51:01, 02:52:01 | D13 restarts within 60 s |

**Added probe.** P0-7 was not in the PLAN as written. P0-6 measured only that a disabled task stays stopped, and
D13 rests on the opposite case, so P0-7 was added inside Phase 0. It changed nothing in the tree or in the plan's
outcome.

**Cleanup.** After both runs, `Get-ScheduledTask -TaskName "mcp-server-magictools*"` lists 0 tasks, the host's
scratch folder is removed (`test -e` exits 1), and `MagicToolsService` is still `RUNNING`.

**Facts.** Every MADR fact holds. F1, F5, F6 and F9 are now measured on the host, not only derived; MADR
Amendment A1 records that. No fact differs, so Phase 1 needs no re-approval.

Exit: met. Every fact re-grounded; P0-1 to P0-4, P0-6 and P0-7 recorded; P0-5 is carried to Phase 5 as written.

Committed and pushed to `main` by the owner as `ddb05a9`.

### Phase 1, pass 1 (2026-12-02)

**Changed.** New `cmd/mcp-server-magictools/service_task_definition.go`: `windowsTaskDefinition`,
`defaultWindowsTaskDefinition`, `renderWindowsTaskDefinition` (D1 to D3, D13; refuses an empty user, a command or
working directory that is not an absolute Windows path, and a quote in the command; parses its own output),
`windowsCommandLine` (CommandLineToArgvW quoting), `serviceEnvKeys`, `applyServiceEnv` (validates every entry
before setting any) and `errServiceEnv`. `serve.go`: the hidden, repeatable `--service-env` flag
(`StringArray`, so a comma in a URL is not a separator), applied first in `RunE`, before `config.IsServiceMode()`.
New `service_task_definition_test.go`. No other file changed.

**RED.** The tests were written first. `go test ./cmd/mcp-server-magictools -run 'WindowsTask|DefaultWindowsTask|ServeServiceEnv'`
failed to build on the missing symbols, as expected:

```text
cmd/mcp-server-magictools/service_task_definition_test.go:60:29: undefined: windowsTaskDefinition
cmd/mcp-server-magictools/service_task_definition_test.go:71:19: undefined: renderWindowsTaskDefinition
FAIL    github.com/maccavelli/mcp-server-magictools/cmd/mcp-server-magictools [build failed]
```

**GREEN.** The same command after the implementation:

```text
--- PASS: TestWindowsTaskDefinitionRendersDecidedFields (0.00s)
--- PASS: TestWindowsTaskDefinitionHasRestartTriggers (0.00s)
--- PASS: TestWindowsTaskDefinitionEscapes (0.00s)
--- PASS: TestWindowsTaskDefinitionRefusesQuote (0.00s)
--- PASS: TestWindowsTaskDefinitionRefusesIncomplete (0.00s)
--- PASS: TestWindowsTaskArgumentsQuoteLikeCommandLineToArgv (0.00s)
--- PASS: TestDefaultWindowsTaskDefinitionCarriesServiceEnv (0.00s)
--- PASS: TestServeServiceEnvAppliesAllowlisted (0.00s)
--- PASS: TestServeServiceEnvRefusesUnknownKey (0.00s)
--- PASS: TestServeServiceEnvFlagIsHiddenStringArray (0.00s)
ok      github.com/maccavelli/mcp-server-magictools/cmd/mcp-server-magictools    0.960s
```

**Plants.** Each test was seen failing on one planted break in a scratch copy of the tree (never this tree), by a
scratch Python harness that copies the tree, asserts the anchor occurs once, plants, runs the one test, and reports
`CAUGHT` or `FAIL` per case:

| Plant | Test | Failure |
| :--- | :--- | :--- |
| `ExecutionTimeLimit` setting removed | `TestWindowsTaskDefinitionRendersDecidedFields` | `Settings/ExecutionTimeLimit = "", want "PT0S"` |
| Allowlist check removed from `applyServiceEnv` | `TestServeServiceEnvRefusesUnknownKey` | `serve started despite a refused --service-env` |
| `RestartOnFailure` line removed | `TestWindowsTaskDefinitionHasRestartTriggers` | `RestartOnFailure = "" x "", want PT1M x 3` |
| Logon trigger user not escaped | `TestWindowsTaskDefinitionEscapes` | `XML syntax error on line 4: invalid character entity & (no semicolon)` |
| Quote check disabled | `TestWindowsTaskDefinitionRefusesQuote` | `render accepted a command path holding a quote` |
| `isWindowsAbs` always true | `TestWindowsTaskDefinitionRefusesIncomplete` | `render accepted {... Command:/usr/local/bin/mcp-server-magictools ...}` |
| No argument ever quoted | `TestWindowsTaskArgumentsQuoteLikeCommandLineToArgv` | `windowsCommandLine(["a b"]) = a b, want "a b"` |
| `MCP_ENDPOINT_IDE_PORT` argument removed | `TestDefaultWindowsTaskDefinitionCarriesServiceEnv` | `args = [... MCP_SOC_URL=...], want [... MCP_ENDPOINT_IDE_PORT=localhost:48080 ...]` |
| `serve` applies `nil` in place of the flag | `TestServeServiceEnvAppliesAllowlisted` | `serve saw map[... service-mode:no], want map[... service-mode:yes]` |
| `MarkHidden` skipped | `TestServeServiceEnvFlagIsHiddenStringArray` | `--service-env hidden=false type=stringArray, want hidden stringArray` |

Result: 10 of 10 caught.

**Checks.**

* `gofmt -l cmd/mcp-server-magictools/`: empty, after `gofmt -w` aligned one map literal in the test file.
* `golangci-lint run ./cmd/mcp-server-magictools/...`: `0 issues.` The first run reported 9 `goconst` findings,
  because the new file raised the package's count of the literals `"true"`, `"false"` and `"serve"` past the
  threshold and so flagged older lines too. The new file now uses the constants `taskTrue`, `taskFalse` and
  `serveSubcommand`.
* `GOOS=windows golangci-lint run ./cmd/mcp-server-magictools/...`: 14 findings, all older than this change: 11
  `errcheck` and 1 `revive` in `service_windows.go`, which Phase 2 deletes, and 1 `errorlint` and 1 `gosec` in
  `service_lock_windows.go`. None is in a Phase 1 file. The two in `service_lock_windows.go` were a follow-up outside
  this PLAN; the owner pulled them into Phase 2 on 2026-12-03 (Phase 2 step 11).
* `GOOS=windows go vet ./cmd/mcp-server-magictools/`: exit 0.
* `CGO_ENABLED=0 GOOS={windows,linux,darwin} GOARCH=amd64 go build ./...`: exit 0 each. An earlier linux attempt with
  cgo on failed in `runtime/cgo` on this host's assembler; the Makefile builds with cgo off.
* `go test -count=1 ./...` on the fleet Windows host (native windows/amd64, through `run-on-host`): every package
  `ok`, exit 0. `MagicToolsService` there was still `RUNNING` as pid 14148 afterwards.
* `go test -count=1 ./...` on WSL Ubuntu-24.04 (linux/amd64, through `run-on-host`): every package `ok`, exit 0.
* `go test -count=1 ./cmd/mcp-server-magictools` on this macOS host (darwin/arm64): `ok`, exit 0.
* **Not run: the full-module `go test ./...` on macOS.** It waited 91 minutes at position 7 of this host's heavy
  queue, behind another session's `flutter test` that had been running for 2 h 22 min, and never started. It was
  cancelled (`run-heavy: interrupted while waiting; ... nothing run`), because a run that started later would test
  whatever the working tree held then, not this phase's staged state. The only package Phase 1 changes passes on
  macOS (above), and the full module passes on Windows and Linux. The owner ruled on 2026-12-03 that it runs against
  the Phase 1 commit once the owner has committed it, and its result is added here as a follow-up entry.

**Review.** An independent `code-reviewer` read the diff: no Critical or Important finding, three Minor. Its
own checks included 300,000 random argument vectors encoded by `windowsCommandLine` and split by Go's Windows
command-line parser, with 0 mismatches, and `-count=3 -shuffle=on` on the Phase 1 tests, which passed. Two Minor
findings were fixed test first:

* `isWindowsAbs` accepted any `\\` prefix longer than two characters. It now requires `\\server\share`.
  `TestWindowsTaskDefinitionRefusesIncomplete` gained `\\server`, `\\server\`, `\\\share` and `\\x`; all four
  were accepted before the fix (RED: `render accepted {... WorkDir:\\server}` and three more) and are refused after.
* A refused `--service-env` entry was echoed whole, value included (org rule 007: no secrets in logs). The error now
  names the key, or the entry's position when it has no `=`, and never a value. New test
  `TestServeServiceEnvErrorOmitsValue` failed before the fix (`err = invalid --service-env "SOME_API_TOKEN=s3cr3t-value": ...`)
  and passes after.

After the fixes: the 11 Phase 1 tests pass; `golangci-lint` reports `0 issues.`; `GOOS=windows golangci-lint`
reports nothing in a Phase 1 file; `go test -count=1 ./cmd/mcp-server-magictools` is `ok` on this macOS host and on
the fleet Windows host. The full-module runs above were made before these two fixes, which change only this package.

**Deviation (2026-12-02).** Step 3 names `defaultWindowsTaskDefinition(binPath)`; the code takes
`(binPath, user string)`, because D1's logon trigger names the user and the caller (Phase 2's install) resolves it
with `user.Current()`. No decision changes. Raised by the review as its third Minor finding; recorded here for the
owner's ratification.

**Resolution (2026-12-03).** The owner chose an options struct over both ratifying `(binPath, user string)` and
reverting to `(binPath)`, so a later input does not change the signature again. The function is now
`defaultWindowsTaskDefinition(o windowsTaskOptions)`, with `windowsTaskOptions{BinPath, User string}`; Step 3 is
annotated. No MADR decision or fact changes. Made test first:

* RED: `TestDefaultWindowsTaskDefinitionCarriesServiceEnv` changed to pass `windowsTaskOptions{BinPath: ..., User: ...}`;
  `go test -count=1 ./cmd/mcp-server-magictools -run 'DefaultWindowsTask'` failed to build, as expected:

  ```text
  cmd/mcp-server-magictools/service_task_definition_test.go:241:36: undefined: windowsTaskOptions
  cmd/mcp-server-magictools/service_task_definition_test.go:241:36: not enough arguments in call to defaultWindowsTaskDefinition
  FAIL    github.com/maccavelli/mcp-server-magictools/cmd/mcp-server-magictools [build failed]
  ```

* GREEN: `go test -count=1 -v ./cmd/mcp-server-magictools -run 'WindowsTask|DefaultWindowsTask|ServeServiceEnv'`:
  all 11 Phase 1 tests `PASS`, `ok`, exit 0.
* Plants, on a scratch copy by the same scratch harness: `BinPath` and `User` swapped in the returned definition was
  caught (`definition = {User:C:\bin\mcp-server-magictools.exe Command:EXAMPLE\user ...}`); the
  `MCP_ENDPOINT_IDE_PORT` argument removed was caught again (`args = [...], want [... MCP_ENDPOINT_IDE_PORT=localhost:48080 ...]`).
  2 of 2 caught.
* `gofmt -l cmd/mcp-server-magictools/`: empty. `golangci-lint run ./cmd/mcp-server-magictools/...`: `0 issues.`
  `GOOS=windows golangci-lint`: the same 14 older findings (12 in `service_windows.go`, 2 in
  `service_lock_windows.go`), none in a Phase 1 file. `CGO_ENABLED=0 GOOS={windows,linux,darwin} GOARCH=amd64 go
  build ./...` and `GOOS=windows go vet ./cmd/mcp-server-magictools/`: exit 0.
* `go test -count=1 ./cmd/mcp-server-magictools`: `ok` on the fleet Windows host (through `run-on-host`).

**Carried to Phase 2 from the review's open questions:**

* D3's working directory, `config.DefaultCacheDir()`, must exist before the task first starts. Phase 2's install
  creates it before `Register`.
* Whether Task Scheduler expands `%NAME%` in an Exec action's arguments, which would alter a `--service-env` URL
  holding one. Phase 2's live work measures it.
* The plant harness is a scratch script. The global rule puts a script that runs twice in the repository's
  `scripts/`. The owner ruled on 2026-12-03 for a generic `scripts/plant.py` driven by per-phase JSON case files,
  added to Phase 2 as step 10.

Exit: met for every Phase 1 row: no blocker, every row tested, every plant caught.

**Follow-up (2026-12-03).** The owner committed Phase 1 as `143c92c`. The full-module `go test ./...` on macOS ran
through `run-heavy` against an export of that commit (`git archive`), after 3,515 s in the queue: 21 packages `ok` and
one `FAIL`, exit 1:

```text
--- FAIL: TestCleanupLockHolderNotSignalled_0016 (2.02s)
    cleanup_lock_unix_test.go:46: helper did not take the store lock
FAIL    github.com/maccavelli/mcp-server-magictools/internal/db 36.003s
```

The test gives a re-executed helper 2 s to take a file lock (`cleanup_lock_unix_test.go:41`). Run alone five times on
the same export, it passed each time in 0.02 to 0.03 s (`go test -count=5 -run
'^TestCleanupLockHolderNotSignalled_0016$' ./internal/db`, exit 0); the host's load average was about 80 on ten cores
when it failed. Phase 1 changes nothing in `internal/db`. **The macOS full-module run for Phase 1 therefore did not
pass:** one test outside this PLAN failed on its fixed deadline under load. Its 2-second deadline is a follow-up outside
this PLAN; the Phase 2 macOS run, queued, repeats the module.

### Phase 2, pass 1 (2026-12-03)

**Approval.** The owner approved steps 10 and 11 and Phase 2 with "proceed" on 2026-12-03, after the step 3
signature ruling (options struct) and the rulings that added steps 10 and 11.

**Re-grounding.** At `143c92c` the cited lines held: `service_job_other.go:16-26` built `scm.New` for
`MagicToolsService` (F15); `service.go:131-136` was the `schtasks` pre-flight (F11); `main.go:693-707`,
`:730-741` and `:755-766` built the IPC mux and served it on the primary pipe and the TCP fallbacks (F24). The library
contracts Phase 2 rests on were read in `taskscheduler/lifecycle.go`: `Stop` disables an enabled task and records it;
`Start` enables again only a task its own `Stop` disabled and refuses any other disabled task with `ErrTaskDisabled`;
`Register` enables; `New` refuses a `StopGrace` not shorter than `Poll.Timeout` when `RequestStop` is set.

**What changed.**

* New `service_task.go`: the `windowsTask` seam (step 1), `windowsTaskSchedulerOptions(target)` (step 2, D7 bounds),
  `installWindows` and its rollback (step 5), `uninstallWindows` (step 6), `windowsTaskInstalled`, and
  `enableBeforeStart`, called by the shared `start` and `restart` (step 7).
* New `service_shutdown.go` (+ `_windows.go`, `_other.go`): `ipcHandlers` returns the pipe handler (the IPC mux plus
  `POST /shutdown`) and the TCP handler (the IPC mux unchanged); `shutdownHandler` checks the token itself;
  `requestServiceShutdown` checks the pipe's server process before it sends the token (step 3).
* `main.go`: the primary pipe serves the pipe handler, the TCP fallbacks the TCP handler; `gracefulShutdown` runs the
  ordered drain once for a signal or a request (`shutdownOnce`).
* New `service_console.go` (+ `_windows.go`, `_other.go`): `detachConsoleIfSole` and the lazy `kernel32` calls;
  `serve` calls it before `ServeFunc` (step 4).
* `internal/client/process_windows.go`: children start with `CREATE_NO_WINDOW` (step 12).
* `service_identity.go`: `probeServiceHealthAt(target)`. `service_task_definition.go`: `windowsTaskOptions.WorkDir`.
* Deleted (step 8): `service_windows.go`, `service_other.go`, `service_names.go`, the `schtasks` pre-flight and the old
  `installWindows`/`uninstallWindows` in `service.go`. `service doctor`'s Windows branch asks `windowsTaskInstalled`.
* `service_lock_windows.go`: `serviceLockBusy` uses `errors.Is`; the lock file's `os.OpenFile` carries the same
  `gosec` note as the Unix lock (step 11).
* New `scripts/plant.py`, `scripts/plants/0026-phase-1.json` (11 cases) and `0026-phase-2.json` (32 cases) (step 10).
* New tests: `service_task_test.go`, `service_task_lifecycle_test.go` (`//go:build !darwin`: the shared controller
  sends a darwin stop to launchd), `service_shutdown_test.go`, `service_shutdown_windows_test.go`,
  `service_console_test.go`, `service_lock_windows_test.go`, `internal/client/process_windows_test.go`, and additions
  to `service_task_definition_test.go` and `service_identity_test.go`.
* `go mod tidy -diff`: empty. No dependency added; `golang.org/x/sys` and `go-winio` were already required.

**RED.** The tests were written first. `go test -count=1 ./cmd/mcp-server-magictools` failed to build on the missing
symbols:

```text
cmd/mcp-server-magictools/service_task_test.go:143:7: undefined: windowsTask
cmd/mcp-server-magictools/service_console_test.go:25:13: undefined: detachConsoleIfSole
cmd/mcp-server-magictools/service_shutdown_test.go:28:46: undefined: shutdownRoute
cmd/mcp-server-magictools/service_shutdown_test.go:40:15: undefined: ipcHandlers
cmd/mcp-server-magictools/service_shutdown_test.go:98:22: undefined: dialServicePipeFn
FAIL    github.com/maccavelli/mcp-server-magictools/cmd/mcp-server-magictools [build failed]
```

**GREEN.** One test failed on the first green run because of the test itself: `TestShutdownRouteOnlyOnPrimaryPipe`
counted the shutdown calls before the goroutine the handler starts after its 202 had run (`shutdown asked 0 times`).
The test now waits for the call on a channel, with the same assertion. After that, the package passed on macOS, on
the fleet Windows host and on WSL Ubuntu-24.04 (through `run-on-host`); on Linux the eight `!darwin` lifecycle tests
ran and passed. `TestServeDetachesConsoleBeforeServing` was added after the implementation, to cover the `serve`
call the first set left untested; its plant (below) shows it can fail.

**Review.** An independent `code-reviewer` read the diff against this record and the library: no Critical finding,
four Important, five Minor. Every Important finding was confirmed in the code before it was acted on:

1. Install's health wait expected the CLI's own executable (`expectedServiceExecutable` off darwin), so
   `--bin-path` naming another copy could never become healthy and was rolled back. Fixed: install builds the task
   with `probeServiceHealthAt(binPath)`. Tests `TestInstallWindowsProbesTheInstalledBinary`,
   `TestHealthProbeAtTargetAcceptsTheTarget`.
2. Rollback ran on the install's 90-second context; the library acts on no ended context (`lifecycle.go:151`,
   `register.go:38`, `:95`), so a slow failure could leave a broken task or lose the previous definition. Fixed:
   rollback runs on `context.WithoutCancel` bounded by `windowsRollbackTimeout` (120 s). RED was an assertion:

   ```text
   service_task_test.go:347: calls = [definition workdir register start health stop delete]: the fresh task was left registered after the install context ended
   --- FAIL: TestInstallWindowsRollsBackAfterTheInstallContextEnds (0.00s)
   ```

3. After D12's `FreeConsole`, every downstream server would open its own console window. Put to the owner, who
   amended D12 (MADR Amendment A2): children start with `CREATE_NO_WINDOW`. RED on the Windows host:

   ```text
   process_windows_test.go:25: CreationFlags = 0x200, want CREATE_NO_WINDOW
   --- FAIL: TestPrepareCommandStartsChildrenWithoutAWindow (0.00s)
   ```

4. The stop request sent the token to whatever process held the pipe name. Fixed: `verifyServicePipeServer` compares
   `GetNamedPipeServerProcessId` with the task's process before anything is sent. Tests
   `TestWindowsStopRequestRefusesAnotherPipeServer`, and on Windows `TestVerifyServicePipeServerNamesTheListener`
   against a pipe the test creates itself.

Minor findings: the harness planted into a path outside its copy when a case named an absolute path (shown on a scratch
copy before the fix: the outside file was planted and the test run; after it, `FAIL ... is outside the scratch copy`);
fixed. Uninstall's denied query was not explained as install's is; fixed, `TestWindowsUninstallPermissionDeniedExplains`
(RED: `err = selfupdate: service: permission denied: access denied, want service.ErrPermission explained`). The two
stop tests now say that the disable and its persistence across logon are the library's behaviour, which the fake follows
and Phase 0 P0-6 measured; what they pin is that `service stop` reaches the task's `Stop`. Left as follow-ups: the
`main.go` wiring of the two handlers is not unit-tested (`startHTTPMode` builds them inline; `ipcHandlers` is tested
and its plant caught); `install --force` and `uninstall` on a task that is disabled while its program runs return the
library's "then update" wording; the fake's `Register` always enables, so restoring a disabled previous definition is
not tested. The review's open questions went to the owner (below) or are recorded: eager boot before the listeners
bind could outlast the 40-second health bound on a host with many servers (not measured); the drain on a signal or
request can be cut short when `main` returns first, which was already so for signals.

**Measured: `%NAME%` in Exec arguments** (carried from Phase 1). A scratch task with no trigger, registered and run
once on the fleet Windows host, then deleted (account name redacted):

```text
sent arguments: ["MCP_SOC_URL=http://localhost:47779/%USERNAME%/mcp","MCP_REC_URL=http://localhost:47669/%NO_SUCH_VAR_0026%/mcp","%%USERNAME%%"]
stored Arguments element: <Arguments>args-helper "<dir>" "MCP_SOC_URL=http://localhost:47779/%USERNAME%/mcp" "MCP_REC_URL=http://localhost:47669/%NO_SUCH_VAR_0026%/mcp" "%%USERNAME%%"</Arguments>
received arguments: ["MCP_SOC_URL=http://localhost:47779/<user>/mcp","MCP_REC_URL=http://localhost:47669/%NO_SUCH_VAR_0026%/mcp","%<user>%"]
delete probe task: ok
```

Recorded in the MADR as F25; the owner ruled Q5 (a), D14, which Phase 3 step 5 implements.

**Plants**, through `scripts/plant.py` in a scratch copy of the tree:

* Phase 1's case file on macOS: `11/11 plants caught` (the ten of Phase 1's table and the options swap).
* Phase 2's case file on the fleet Windows host, where every Phase 2 test builds: `32/32 plants caught`. They include
  the two the exit names: "start skips Enable" (`selfupdate: taskscheduler: the task is disabled, and Task Scheduler
  does not run a disabled task: fake task`) and "install leaves the task on failure" (`calls = [definition workdir
  register start stop] installed = true, want the fresh task deleted`).
* The harness's own check, from a scratch case file: a plant no test catches, a missing anchor and a test that does
  not exist each printed `FAIL`, the real case after them printed `CAUGHT`, and the run exited 1; a scratch directory
  inside the tree exits 2.

**Checks.**

* `gofmt -l cmd/mcp-server-magictools/ internal/client/`: empty.
* `CGO_ENABLED=0 GOOS={darwin,linux,windows} golangci-lint run ./cmd/mcp-server-magictools/...`: `0 issues.` each;
  `./internal/client/...` for darwin and windows: `0 issues.` The first run reported five findings in new code
  (`errcheck` on a response body close, `gocritic` `singleCaseSwitch` and `httpNoBody`, `gosec` G115 on a console
  count, and `unused` on `windowsServiceName`); all were fixed.
* `CGO_ENABLED=0 GOOS={windows,linux,darwin} GOARCH=amd64 go build ./...` and `go vet` for each: exit 0.
* `go test -count=1 ./...` on the fleet Windows host, after the last code change: 22 packages `ok`, exit 0,
  `internal/testsafety` among them. On WSL Ubuntu-24.04 after the review fixes: 22 packages `ok`, exit 0 (the change
  after it, `CREATE_NO_WINDOW`, is in a Windows-only file).
* `go test -count=1 ./...` on macOS (darwin/arm64), through `run-heavy` against a snapshot of this phase's tree (the
  git file set, so later edits could not reach it), after 2,567 s in the queue: 22 packages `ok`, exit 0,
  `internal/db` and `internal/testsafety` among them.
* Identifier scan of the changed files for the local account names, the hostnames and real home paths: placeholders and
  test fixtures only.

**Deviations (2026-12-03, ratified by the owner the same day).**

1. `windowsServiceName` deleted with the SCM code; Phase 4 adds it back (step 8 annotated).
2. `service doctor` on Windows asks Task Scheduler whether the task is installed, since the SCM query it called is
   deleted; Phase 3 step 3 adds the switch, last result and target.
3. `/shutdown` checks the token itself rather than through `polymorphicAuthMiddleware`, which skips auth on the pipe,
   and runs the once-only ordered drain (step 3 annotated).
4. The review fixes: install's probe target (step 2 annotated), rollback's own context, and the pipe-server check.

Further rulings the same day: D12 amended (step 12 added); Q5 (a) as D14 (Phase 3 step 5); no tag or release until
Phase 4 has landed (Rollback). Phase 3 step 6 binds the shared start's probe to the task's command.

Exit: met for every Phase 2 row on the fleet Windows host: no blocker, every row tested, every plant caught,
`GOOS=windows golangci-lint` `0 issues.`, three-OS builds pass, and the full module passes on Windows, Linux and
macOS.

### Phase 3, pass 1 (2026-12-03)

**Approval.** The owner approved Phase 3 with "proceed" on 2026-12-03, with Phase 2 staged and not yet committed;
Phase 3's changes were kept out of the index, so the staged set stayed Phase 2's alone.

**Re-grounding.** `update_service.go`: `updateLifecycle.Installed` asked the Windows job whether the task existed
(F14, still so after Phase 2), and `serviceDefinitionTargets` returned false on Windows, so `handOffUpdate` never
handed off (F13). `service_refresh.go`: `refreshWindowsService` called the job's `Reconcile`, not D9's diff.
`service_status.go`: Windows status came from `definitionRegistered`, always false (F12). No code runs the hidden
`service refresh` during an update: update reconciles through the job (0012-PLAN P9), so D9 is the explicit refresh.
On darwin `expectedServiceExecutable` reads the plist's program; step 6 is its Windows counterpart.

**What changed.**

* New `service_task_update.go`: `taskExecCommand` (the one Exec command; `errNotOneExec` otherwise),
  `sameWindowsPath`, `windowsTaskCommand`, `windowsTaskTargets` (D8), `refreshWindowsService` and
  `restoreWindowsReceipt` (D9), `windowsManagerObservation`, `observeWindowsTask` and `windowsDoctorReport` (D10),
  `refuseExpandedServiceEnv` and `setVariableIn` (D14).
* `update_service.go`: `serviceDefinitionTargets` on Windows reads the task (D8), so `updateLifecycle.Installed` and
  `handOffUpdate` see it; the Windows special case in `Installed` is gone.
* `service_identity.go`: `expectedServiceExecutable` on Windows is the task's command (step 6);
  `serviceExpectedExecutable` is assigned in `init`, which breaks an initialization cycle through
  `newWindowsTaskFn`'s probe. `service_lifecycle.go`: on Windows the lifecycle's target is not resolved at
  construction (review, below).
* `service_refresh.go`: the receipt's `BackupDefinition`; restore registers it. `service_status.go`: Windows reads
  the task. `service.go`: doctor prints `windowsDoctorReport`. `service_task.go`: install refuses D14 values after the
  existing-task check; `windowsTaskInstalled` removed (doctor no longer needs it).
* `service_task_definition.go`: `windowsTaskDefinition.Disabled` renders the switch off; the constant
  `serviceEnvArg`. `service_status.go`: the constant `managerStopped` (goconst).
* Tests: `service_task_phase3_test.go`, `service_task_phase3_windows_test.go`, the stored-form sample
  `testdata/task-consumer.stored.xml` (go-selfupdate-lib's `testdata/definitions/consumer.stored.xml`, which carries
  placeholder identifiers), and a `TestMain` in `service_task_test.go` that makes the real Task Scheduler unreachable
  from this package's tests. Fixtures that drive the Windows path now hold a task definition
  (`service_task_lifecycle_test.go`, `service_adoption_test.go`'s `ownDefinition`, `update_service_test.go`).
* `scripts/plant.py`: a case may hold several edits (below); `scripts/plants/0026-phase-3.json` (28 cases); one Phase
  1 anchor moved with `serviceEnvArg`.

**RED.** The tests were written first. `go test -count=1 ./cmd/mcp-server-magictools` failed to build on the missing
symbols (`undefined: windowsRefreshBinaryFn`, `taskExecCommand`, `windowsTaskTargets`, `receipt.BackupDefinition`,
`windowsManagerObservation`, and more).

**GREEN.** The package passed on macOS; on the fleet Windows host seven tests then failed, all for the same reason:
on Windows they now read the task, and their fixtures had none. Three Phase 2 lifecycle tests used fakes with no
definition; `TestServiceDefinitionTargets`, `TestHandOffOutsideDoesNotDetach` and
`TestHandOffInsideReturnsDetachedResult` drove a file definition through `serviceDefinitionPathFn`, which Windows no
longer reads, and two other tests had been reading the real Task Scheduler of the machine they ran on. The fixtures
now hold a task definition, and `TestMain` makes any test that reaches the real Task Scheduler fail (its plant
below). After that the package passed on macOS and on the fleet Windows host.

**Lint.** The first run reported seven findings: `goconst` for `"stopped"` and `"--service-env"`, a `gofmt` miss in
`service_identity.go`, two `misspell` hits on the test path `C:\other` (read as `\o` plus "ther"; the path is now
`C:\elsewhere`), and then `unused` for `windowsTaskInstalled`. All were fixed. After the review fixes,
`CGO_ENABLED=0 GOOS={darwin,linux,windows} golangci-lint run ./cmd/mcp-server-magictools/...`: `0 issues.` each.

**Review.** An independent `code-reviewer` read the Phase 3 diff: one Critical, two Important, five Minor, and open
questions. Each finding was confirmed in the code or the library before it was acted on.

* Critical: Task Scheduler's stored definition begins `<?xml version="1.0" encoding="UTF-16"?>`, which Go's decoder
  refuses without a `CharsetReader`, so on a real machine D8, step 6 and doctor would all have failed. The fake
  returned the rendered text, so no test saw it. Fixed: a pass-through `CharsetReader`, as the library's `flatten`
  uses; the fake's `Definition` now returns the stored form; `TestTaskExecCommandReadsStoredForm` reads the
  library's captured sample. RED: `command = "", read the task definition: xml: encoding "UTF-16" declared but
  Decoder.CharsetReader is nil, want the sample's`.
* Important: `service stop` depended on reading and parsing the definition, through the lifecycle's constructor;
  and a task that is not one Exec action made update abort rather than read as absent. Fixed: on Windows the
  constructor no longer resolves the target (`TestWindowsStopNeedsNoDefinition`), and `windowsTaskTargets` reads such
  a task as absent (`TestWindowsTaskTargets`).
* Important: the fake's `Definition` did not return the stored form. Fixed with the Critical.
* Minor, fixed: a refresh of a stopped task was enabled between `Register` and `Disable`, so a trigger could start
  it; refresh now renders the switch off and `Disable` is gone from the seam. The D14 refusal ran before the
  existing-task check, so `install` without `--force` failed on an expanded value; it now runs after it
  (`TestInstallWindowsExistingTaskWithoutForceIgnoresExpandedEnv`). Doctor printed an HRESULT in signed decimal; it
  prints hex. Untested paths now tested: a `ComHandler` action and the measured `%%NAME%%` case.
* Minor, narrowed: `TestWindowsUpdateSamePath` and `TestWindowsUpdateForeignTaskIsAbsent` pin the `Installed` answer
  the updater acts on; the state table rows now say so (MADR A3). `windowsManagerObservation` no longer reports
  "running" for a task with no instance listed, which D10 does not name.
* Open, recorded: refresh repoints a task that runs another binary (MADR A3, Q6 to the owner); the health probe reads
  the definition on each poll, and whether the library's `WaitHealthy` treats a transient read error as fatal is not
  verified; `sameWindowsPath` does not clean `.` and `..` in a path whose file does not exist, so such a task reads as
  foreign, the conservative answer.

**Plants**, through `scripts/plant.py`:

* `scripts/plants/0026-phase-3.json` on the fleet Windows host: `28/28 plants caught`, among them the two the exit
  names: "a foreign task reported installed (update)" (`installed = true, <nil>, want false for a task that runs
  another binary`) and "refresh creates an absent task" (`receipt = {Changed:true ...} calls = [definition
  register]`); and the guard: "a test without a fake reaches it" (`a test reached the real Task Scheduler: install a
  fake with useFakeWindowsTask`). Three cases were first written wrongly and fixed: two `if false` plants left an
  import unused and so failed to build, and a case-sensitivity plant left the library's `SameExecutable` in place,
  which already compares without regard to case on Windows.
* Phase 1's case file on macOS: `11/11`; Phase 2's on the fleet Windows host: `32/32`, after the last code change.
* **Deviation (2026-12-03), `plant.py`.** One Phase 2 case ("start reports success for an absent task") stopped
  failing once start read the definition first, because two paths then gave the same outcome. The harness gained
  cases with several edits, so a case can remove every path at once. When the review moved the definition read out
  of the constructor, that case went back to one edit; the D14-order plant uses two edits, because it moves the check.
  The multi-edit path's own check, on a scratch case file: a case whose second anchor is missing printed `FAIL`, the
  next case found the first edit's file restored and was caught, a two-file case was caught, and an empty `edits`
  list made the case file unusable (exit 2).

**Checks.**

* `go test -count=1 ./...` after the last code change: the fleet Windows host, 22 packages `ok`, exit 0; WSL
  Ubuntu-24.04, 22 `ok`, exit 0; macOS through `run-heavy` against a snapshot of the tree, 22 `ok`, exit 0.
  `internal/testsafety` passed on each.
* `CGO_ENABLED=0 GOOS={windows,linux,darwin} go vet ./cmd/mcp-server-magictools/`: exit 0.
* Identifier scan of the changed files: placeholders and test fixtures only.

**Deviations (2026-12-03).** Beyond `plant.py` above: the `TestMain` guard and the fixture changes are test
infrastructure the Windows path needed; `Disable` left the seam; `windowsTaskInstalled` was removed. None changes a
decision; the facts are MADR Amendment A3.

Exit (pass 1): met for every Phase 3 row on the fleet Windows host: no blocker, every row tested, every plant
caught, and the full module passes on Windows, Linux and macOS. Open for the owner: Q6 (MADR A3).

### Phase 3, pass 2 (2026-12-03)

**Ruling.** The owner ruled Q6 (a) on 2026-12-03 (MADR A3): on Windows, refresh refuses a task that runs another
binary, or is not one Exec action. Added as step 7.

**What changed.** `service_task_update.go`: `refuseForeignTask`, called by `refreshWindowsService` before it renders
anything. The refresh tests' stored fixture, a bare `<Task>older</Task>` with no command, would now be refused for
the wrong reason; it is `olderTaskXML`, the rendered definition with `ExecutionTimeLimit` PT72H, the same command and
one compared setting different.

**RED.** `TestWindowsRefreshRefusesAForeignTask`, written first, failed on its assertions; the other refresh tests
passed with the new fixture:

```text
service_task_phase3_test.go:79: another binary: refresh succeeded
service_task_phase3_test.go:79: not one Exec: refresh succeeded
service_task_phase3_test.go:92: err = <nil>, want it to name the binary the task runs
--- FAIL: TestWindowsRefreshRefusesAForeignTask (0.01s)
```

**GREEN and checks.** `go test -count=1 ./cmd/mcp-server-magictools` on macOS: `ok`.
`CGO_ENABLED=0 GOOS={darwin,linux,windows} golangci-lint run ./cmd/mcp-server-magictools/...`: `0 issues.` each.
Phase 3's case file on the fleet Windows host: `30/30 plants caught`, among them "Q6: refresh repoints a foreign
task" and "Q6: refresh takes another binary's task for its own" (`another binary: refresh succeeded`).
`go test -count=1 ./...`: the fleet Windows host, WSL Ubuntu-24.04, and macOS through `run-heavy` against a snapshot
of the tree: 22 packages `ok`, exit 0, on each.

Exit: met for every Phase 3 row, step 7 included: no blocker, every row tested, every plant caught, and the full
module passes on Windows, Linux and macOS.

### Phase 4, pass 1 (2026-12-03)

**Approval.** The owner committed Phase 2 and said "committed, proceed" on 2026-12-03; Phase 3 was staged and then
committed by the owner, and Phase 4 was kept out of the index.

**What changed.**

* New `service_legacy.go`: `windowsServiceName` back (step 1), `legacySystemProfileData`, `errLegacySCMPresent`, the
  `legacySCM` seam and `newLegacySCMFn`, `refuseWhileLegacySCM` (step 2), `uninstallWithLegacySCM` (step 3) and
  `legacyDoctorReport` (step 4).
* New `service_legacy_windows.go`: detection with `SC_MANAGER_CONNECT` and `SERVICE_QUERY_STATUS`,
  `legacyLookupResult` (only `ERROR_SERVICE_DOES_NOT_EXIST` is absent), `Elevated`, and the elevated `Remove` through
  `mgr` with `legacyStopControlTolerated` and `legacyDeleteOutcome`. New `service_legacy_other.go`: absent elsewhere.
* `service_task.go`: install refuses first, before it reads or touches anything; uninstall goes through
  `uninstallWithLegacySCM`. `service_task_update.go`: doctor adds the legacy report to the task's.
* Tests: `service_legacy_test.go`, `service_legacy_windows_test.go`; `TestMain` also keeps every test off the real
  Service Control Manager, and `useFakeWindowsTask` installs an absent legacy service unless a test says otherwise.
  `scripts/plants/0026-phase-4.json` (14 cases).

**RED.** The tests were written first; the package failed to build on the missing symbols
(`undefined: errLegacySCMPresent`, `legacySystemProfileData`, `newLegacySCMFn`, `legacySCM`, and more).

**GREEN.** The package passed on macOS and on the fleet Windows host, the Windows-only `TestLegacySCMLookupResult`
included.

**Measured: detection without elevation** (D11's premise; MADR F27). A scratch probe, not this module, ran inside a
task registered at `LeastPrivilege` on the fleet Windows host, which runs a real `MagicToolsService`, and was deleted
after; it only opened handles to query:

```text
launcher identity: {PID:61596 Session:0 Integrity:0x3000 Elevated:true}
driver identity: {"pid":36660,"session":1,"integrity_rid":"0x2000","elevated":false}
P4 OpenSCManager(SC_MANAGER_CONNECT): ok
P4 OpenService(MagicToolsService, SERVICE_QUERY_STATUS): ok; does-not-exist=false; state=4
P4 OpenService(MagicToolsService-absent-0026, SERVICE_QUERY_STATUS): The specified service does not exist as an installed service.; does-not-exist=true; state=0
P4 control: OpenSCManager(SC_MANAGER_ALL_ACCESS) at this integrity: Access is denied.
delete driver: ok
```

The elevated `Remove` was not run against the real service: it would end the owner's running service, and nothing in
this phase needed it. Its decisions are pure functions, tested on the fleet Windows host.

**Review.** An independent `code-reviewer` read the Phase 4 diff: no Critical, one Important, two Minor, three open
questions. Each finding was confirmed in the code or in `x/sys` before it was acted on.

* Important: `Remove` gave up before the delete when the stop control was refused with
  `ERROR_SERVICE_CANNOT_ACCEPT_CTRL` or `ERROR_INVALID_SERVICE_CONTROL`, which `mgr`'s `Control` returns
  (`svc/mgr/service.go`), as for a service whose start will time out with error 1053. Fixed:
  `legacyStopControlTolerated`, `TestLegacyStopControlTolerated`.
* Minor: after the 35-second wait, a delete of a service still running only marks it, and uninstall said "removed".
  Fixed: `legacyDeleteOutcome` reports it pending, nonzero, also for a service already marked for deletion
  (`TestLegacyDeleteOutcome`); the refusal text says a service already deleted goes once it stops.
* Minor: no test for a failed elevated removal. Added `TestUninstallWindowsLegacyRemoveFails`.
* Open question, settled by the record: the code removed the task before the legacy service, where the state table's
  elevated row says the legacy service first. The code now follows the row, and a failed task removal still reports
  the legacy service (`TestUninstallWindowsLegacyElevatedRemoves` pins the order;
  `TestUninstallWindowsTaskErrorStillReportsLegacy`). This also gives the legacy removal the uninstall's whole 90-second
  budget first, which answers the review's budget question.

RED for the order and the task-error case, on macOS before the fix:

```text
service_legacy_test.go:76: calls = [installed stop delete legacy-remove], want the legacy service removed before the task
service_legacy_test.go:105: err = task scheduler: query failed, want both the task error and errLegacySCMPresent
```

**Plants**, through `scripts/plant.py` on the fleet Windows host, after the review fixes: `14/14 plants caught`,
among them the one the exit names, "access denied treated as absent" (`access denied: present = false err = <nil>,
want present false error true`), the order plant (two edits), and the guard (`a test reached the real Service
Control Manager: install a fake with useLegacySCM`). The earlier phases' case files after the last change: Phase 1
`11/11` (macOS), Phase 2 `32/32` and Phase 3 `30/30` (Windows).

**Checks.** `gofmt -l`: empty. `CGO_ENABLED=0 GOOS={darwin,linux,windows} golangci-lint run
./cmd/mcp-server-magictools/...`: `0 issues.` each, after an `unused` finding (the pending error, used only on
Windows, moved to the Windows file) and a `gofmt` miss were fixed. `go test -count=1 ./...` after the last change:
the fleet Windows host, WSL Ubuntu-24.04, and macOS through `run-heavy` against a snapshot: 22 packages `ok`, exit 0,
on each.

**Deviation (2026-12-03).** The elevated removal uses `mgr.Connect`, as step 3 says; the completion criterion that
allowed only "read-only legacy detection" is annotated to name it.

Exit: met for every Q3 row: no blocker, every row tested, every plant caught, and the full module passes on Windows,
Linux and macOS.

### Phase 5, pass 1 (2026-12-03)

**Approval.** The owner committed Phase 4 (`00af75a`) and said "proceed" on 2026-12-03.

**Step 1, the guides.** The Windows lines F23 named, read again at `00af75a` (the same lines, and no other
Windows-service mention in `docs/guides/`, `docs/architecture.md` or `README.md`):

* `services-and-transports.md`: the platform table names the per-user Task Scheduler task `\mcp-server-magictools`;
  the Administrator sentence is gone; a Windows lifecycle section covers logon start and logoff end, no elevation,
  the `--service-env` arguments and the `%NAME%` refusal (D14), `service stop` persistence, the drain request and its
  30 seconds (D7), the restart within about a minute (D13), the logon flash, the windowless children and the undrained
  logoff (D12), refresh's own-binary rule (Q6), and removal by hand with
  `schtasks /Delete /TN \mcp-server-magictools /F`; a legacy section gives the one elevated step, what elevated
  uninstall does, and where the old service's data stays (D11). The listener layout names `POST /shutdown` on the
  primary listener alone (D7).
* `platform-installation.md`: the service paragraph describes the task and the one-time legacy removal.
* `operations-and-security.md`: the hardening list runs as the user on all three platforms, with the Windows restart
  and drain differences; the Administrator paragraph now says the Windows service needs none and why the legacy
  service should go (F9); the transport boundary names `/shutdown` and the Windows stop's pipe-server check.
* `repository-assessment.md`, a dated audit: its `schtasks` finding is annotated resolved, item 7 is struck through
  and marked done, and the "Task Scheduler to SCM" correction is annotated as since reversed; its text is not
  otherwise rewritten.

**Step 2.** `0012-MADR-make-the-per-user-launchagent-lifecycle-correct-restartable-and-verifiable.md` gained the
dated "Windows amendment, 2026-12-03": its A6 Windows clause and its "Windows update reconcile" row are superseded by
this record; its other text is unchanged.

**Step 3, the live test.** New `service_task_live_windows_test.go`, `TestLiveTaskRegistersWithoutElevation`
(`//go:build windows`; skipped unless `MAGICTOOLS_LIVE_TASK_TEST=1`; it fails if the process is elevated, since it
proves registration without elevation). It renders a definition with this program's renderer for a scratch task
`mcp-server-magictools-live-<pid>`, never `\mcp-server-magictools`, whose action is Windows' `timeout.exe`, never this
module's binary; registers it; reads it back and compares it with `DiffDefinitions`; reads its command from the stored
form with `taskExecCommand` (a live check of MADR F26); starts it, waits for it, reads its status; stops it and reads
it stopped and disabled; and deletes it.

The SSH shell on the fleet Windows host is elevated, so the test ran from a scratch launcher, not in this repository:
a task registered at `LeastPrivilege` runs a `.cmd` that sets the opt-in and runs the cross-built test binary, as
Phase 0 ran its probes. Run as written:

```text
launcher identity: {PID:60504 Session:0 Integrity:0x3000 Elevated:true}
=== RUN   TestLiveTaskRegistersWithoutElevation
--- PASS: TestLiveTaskRegistersWithoutElevation (11.57s)
PASS
delete driver: ok
```

The planted break the exit names, `RunLevel` rendered `HighestAvailable`, was built from a scratch copy of the tree
(the binary's hash checked on both ends) and run the same way:

```text
=== RUN   TestLiveTaskRegistersWithoutElevation
    service_task_live_windows_test.go:65: register as a standard user: selfupdate: service: permission denied: selfupdate: taskscheduler: register \mcp-server-magictools-live-59688: HRESULT 0x80070005
--- FAIL: TestLiveTaskRegistersWithoutElevation (0.01s)
FAIL
```

A standard user cannot register a task that asks for the highest run level, so the test fails on that break. After
both runs, Task Scheduler on the host listed no task with `magictools` in its name (a control count of the listing's
`Microsoft` tasks, 373, showed the listing worked). The scratch launcher's exit-code capture wrote nothing (`echo 0>`
in a `.cmd` redirects handle 0); the test's own `PASS` and `FAIL` lines are the result. Without the opt-in, the test
skips on the fleet Windows host.

**Step 4.** `docs/README.md`: 0012-MADR's status reads "accepted; Windows rows superseded by 0026". This PLAN stays
`in-progress` until Phase 6.

**Checks.** `make check-records` and `make markdownlint`: exit 0, `0 issues`. `CGO_ENABLED=0 GOOS=windows go vet` and
`golangci-lint run ./cmd/mcp-server-magictools/...`: exit 0, `0 issues.` `go test -count=1 ./...` on the fleet Windows
host: 22 packages `ok`, exit 0. Identifier scan of the changed files: placeholders only.

Exit: met. `make check-records` and `make markdownlint` pass; the live test passes on the fleet Windows host as a
standard user and fails on the planted break.

### Phase 5b, pass 1 (2026-12-04)

**Finding.** The owner committed Phase 5 (`a1c2448`) and reported CI failed. The CI run for the 0026 records commit failed in its `Go (linux/amd64; build on tag)` job at `make lint`; the Windows
and macOS jobs passed, and Smoke and both publish jobs were skipped. The log:

```text
internal/testsafety/guard_third_read_test.go:3:1: File is not properly formatted (goimports)
internal/handler/inventory_annotations_test.go:19:6: func boolPtr is unused (unused)
internal/handler/pipeline_tools.go:178:53: unnecessary leading newline (whitespace)
internal/handler/pipeline_tools.go:186:53: unnecessary leading newline (whitespace)
4 issues:
```

All four lines came from `f76a399`; the CI run for that commit failed the same way. At `a1c2448`,
`GOOS=linux CGO_ENABLED=0 golangci-lint run -c .golangci.yml ./...` (v2.15.0, as CI) reported the same four and
nothing in this PLAN's packages; the same command for macOS reported the same four. This is the gate seen failing
before the fix. **Deviation (2026-12-04).** The owner ruled to fix them under this PLAN (Phase 5b) so a release can
be cut.

**Changes.** `guard_third_read_test.go`: the two import lines are one block. `pipeline_tools.go`: the blank first
line of both `slices.Backward` loop bodies is gone. `inventory_annotations_test.go`: `boolPtr` deleted; its one
caller, in `annotations_wire_test.go` behind `//go:build magictoolstestseam`, is inlined as `new(false)`, which the
untagged lint could not see and deleting alone would have broken.

**Checks.** `golangci-lint run -c .golangci.yml ./...`: `GOOS=linux CGO_ENABLED=0` exit 0, `0 issues.`; the same
with `--build-tags magictoolstestseam` exit 0, `0 issues.`; macOS exit 0, `0 issues.` `gofmt -l` on both packages:
empty. `go test -count=1 ./internal/handler ./internal/testsafety`: both `ok`, with and without
`-tags magictoolstestseam`.

**Not done.** A whole-module lint for Windows (`GOOS=windows CGO_ENABLED=0`) reports 13 further findings in
`internal/config`, `internal/db` and `internal/ui` (errcheck, gosec, nilerr, an unused `closeFileOrWarn`), none in
this PLAN's code. CI does not lint for Windows, so they do not fail CI; they are a follow-up, not fixed here.

Exit: met. The four findings are gone from every target CI lints, and nothing else changed behaviour.

### Phase 6, pass 1: owner acceptance (2026-12-05)

The owner ran A0 to A5 on Windows, as a standard user, and reported on 2026-12-05 that all six passed:

* A0: `service install` completed with no UAC prompt; `service status --json` showed `registration: true` and a
  verified identity.
* A1: after logoff and logon, the service was running without any command.
* A2: an MCP client using `proxy` reached the service over the named pipe.
* A3: after a logoff, the next logon started the service and the datastore opened.
* A4: `update` (or a forced reinstall) and `service uninstall` completed with no UAC prompt, and no window stayed
  open at logon.
* A5: after `serve` was ended from Task Manager, the service restarted within about a minute; after `service stop` it
  stayed stopped through that minute and through a logon.

Every exit criterion is met. This PLAN is `implemented`. The 13 Windows lint findings recorded under Phase 5b, pass 1
remain a follow-up outside this PLAN.
