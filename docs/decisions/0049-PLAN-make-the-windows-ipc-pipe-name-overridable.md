---
status: in-progress
date: 2026-12-13
associated-madr: "0049-MADR-make-the-windows-ipc-pipe-name-overridable.md"
---

# Implement: make the Windows IPC pipe name overridable by environment

Associated MADR: [0049-MADR-make-the-windows-ipc-pipe-name-overridable.md](0049-MADR-make-the-windows-ipc-pipe-name-overridable.md)
(option A; section 7 mechanism (a)). Row ids (O1, N1 to N7, R1, R2, R2b, R3, R4, R5, R6, R6a to R6k, C1 to C4, A1 to A5,
S1 to S5, U1, I1, I2, B1, D1, D2, X1) and fact ids (F1 to F15) are that record's. D2 was ruled 2026-12-13, verbatim:
"No changelog (Recommended)". Nothing here runs until the MADR is `accepted`, this PLAN is approved, and the owner says
`proceed` or `do phase N`.

## Goal

- `MCP_MAGIC_TOOLS_PIPE_NAME`, when set to a valid value on Windows, names the primary pipe `\\.\pipe\<value>` and the
  auth file `<value>_auth.json`, for service-mode `serve` and the proxy (N1 to N7, R1, R3, A1 to A3).
- A bad value ends Windows service-mode `serve` and the Windows proxy at once with the variable named, never falling
  back to the default (N5 to N7, R2, R3, A3); stdio `serve` and every POSIX process never read it (R2b, U1).
- Under an override a lost bind ends `serve` (C1, C2); an override can never name the live default (C3).
- The CLI's stop of the task reaches the pipe and auth file the running service published in `service.state`, whatever
  the CLI's environment holds, and keeps the pid check (R4, R6 to R6j, S5).
- Absent or empty, every name is today's (N2, N3, C4); the installed task's definition never carries the variable (I1).
- The variable's name is in the Windows binary's bytes (B1), so 0045's Windows gate can check for it, and 0045's pair
  names it by a dated amendment (X1).

## Grounding Reference

Every line the MADR cites was read at HEAD `aa32e90` on 2026-12-13 ("Grounding facts"; `aa32e90` changes records only,
so the code is that of `6554e79`), with go-winio v0.6.2 and go-selfupdate-lib v1.26.3 from the module cache and the
Go 1.27.5 sources. Nothing was run. Phase 0 re-reads every cited line at the head it finds.

## Prerequisites

- **P1:** the MADR is `accepted`, this PLAN is approved, and the owner has said `proceed` or `do phase N`.
- **P2:** no other stream is editing `docs/decisions/0045-*` when Phase 3 step 3 runs; until then this plan does not
  touch those files.

For every phase:

- **No built binary of this module runs on the owner's machines** (this macOS machine, the Linux machine, the Windows
  laptop; `CLAUDE.md`, "A built binary beside the live service"). Never `make build`, `make build-all`, `make run`,
  `make install` or `make version`, never `serve`, never `go run`. A cross-build for B1 is written to the session's
  scratch and read as bytes, never run. The only route by which a built binary runs is 0045's gate, which is not part of
  this plan. Hence every test here is in-process under `go test`: the name resolver, the bind helper, the scope check and
  the stop are tested with fake lookup, listen, state, identity, dial and auth functions on every OS; the Windows tests
  bind and dial real pipes, but only under their own random override (`magictools_test_<pid>_<16 random hex>`), never
  the default name, and never start `serve`. No test reads or writes the real `service.state` or the real auth file:
  each points `MCP_MAGIC_TOOLS_CONFIG_DIR` and `%LOCALAPPDATA%` (or `XDG_RUNTIME_DIR`) at its own temporary directory.
  *(Record pass 3, 2026-12-13: every POSIX test that resolves the socket, directly or through `DialPrimary`,
  `ListenPrimary` or `waitForServiceIPC`, also sets `TMPDIR` to its own temporary directory, because the socket is
  `$TMPDIR/magictools.sock` (`ipc_unix.go:13-15`); the pattern is `internal/ipc/ipc_integration_unix_test.go:32`, a
  temporary-directory socket in place of the default. `TestServeAndProxyIgnorePipeNameOnPOSIX` is one.)*
- **Hosts.** WSL is out of test rotation. Every `run-on-host` call names `--need windows` (native Windows on the laptop)
  or `--need linux --no-wsl`; never `--distro`, never `-race` on WSL.
- **Heavy runs, one per host at a time.** A full `go test ./...` on another host runs through
  `~/.agents/skills/available-dev-hosts/scripts/run-on-host` with its `--need` pinning the OS (the change differs by
  OS, so `pick-host`'s choice is not used), and on this host through
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>`. Any `-race` run is heavy and passes
  `run-on-host --race` when the flag is hidden in a target. A single-package `go test ./<pkg>` may stay on this host.
- Python helpers are standard library, floor 3.12, `subprocess` with argument lists; a harness prints `FAIL <case>` and
  goes on. Shell runs one command at a time.
- Every plant runs in a scratch copy through `scripts/plant.py`, never in the tree.
- Nothing committed names a host, an account or a real absolute path.
- Stage by path; never commit, push or tag (the owner does); never `stash`, `checkout --`, `restore` or `reset`.

## Scope

| File | Change | Rows |
| :--- | :--- | :--- |
| `internal/ipc/pipename.go` (new, portable) | `EnvPipeName`; the pure resolver over injected lookup and user functions, returning the name, whether it is overridden, and an error; the validation of section 1; the validation of a published pipe and auth file (section 7 rule 5) | N1 to N7, C3, R6e |
| `internal/ipc/ipc_windows.go` | `PipePath() (string, error)` through the resolver; `ListenPrimary`, `DialPrimary` pass its error on; the DACL unchanged; `CheckPipeOverride()` runs the resolver; a Windows `pipeOverride()` for the auth file; a dial of a named, already validated pipe for the stop | N2, N4, R1, R2, R3, S1, R6a, R6b |
| `internal/ipc/ipc_unix.go` | a POSIX `pipeOverride()` that reports none and reads nothing; a POSIX `CheckPipeOverride()` that returns nil and reads nothing | U1, R2b |
| `internal/ipc/ipc.go` | `AuthFilePath() (string, error)`, keyed by `pipeOverride()`; `WriteAuthFileAtomic`, `ReadAuthFile`, `DialTCPFallback` pass its error on; a read of a named, already validated auth file for the stop | A1 to A3, R6a, R6b |
| `cmd/mcp-server-magictools/serve.go` | after `applyServiceEnv`, when `config.IsServiceMode()`, the check through a seam `validatePipeOverrideFn = ipc.CheckPipeOverride`, before `ServeFunc` | R2, R2b |
| `cmd/mcp-server-magictools/main.go` | `:534`: a small `bindPrimaryIPC` helper; under an override a failed bind returns an error before `:542` and `:640`; without one, the warning stays. `writeServiceState` (`:970-1006`, called at `:726`) takes the bound pipe and written auth file and writes the `ipc` object on Windows; `serviceState` (`:961-968`) gains it | C1, C2, C4, R6g |
| `cmd/mcp-server-magictools/proxy.go` | `waitForServiceIPC` calls `ipc.CheckPipeOverride()` before its loop and returns its error at once | R3, R2b |
| `cmd/mcp-server-magictools/service.go` | `cliServiceState` (`:28-35`) gains the `ipc` object | R6 |
| `cmd/mcp-server-magictools/service_shutdown.go` | `requestServiceShutdown` refuses pid 0, then reads `service.state` through `readExpectedServiceState` with the pid and the binary path `serviceExpectedExecutable()` returns (the task's Exec command on Windows, `service_identity.go:80-83`, compared at `:111-123`; MADR section 7 rule 2), chooses the published, legacy or default endpoints of section 7 rules 3 to 5, and dials and reads only those; the seams `dialServicePipeFn` and `readServiceAuthFn` take the path; a new seam for the state read | R4, R6a to R6f, R6h, R6i |
| `cmd/mcp-server-magictools/showvars.go` | one entry, marked Windows only | S4, D1 |
| `internal/ipc/pipename_test.go` (new, portable) | `TestEnvPipeNameConstant`, `TestResolvePipeNameAbsent`, `TestResolvePipeNameEmpty`, `TestResolvePipeNameValid`, `TestResolvePipeNameRefusesBadCharacters`, `TestResolvePipeNameLength`, `TestResolvePipeNamePrefix`, `TestNoEndpointNameOutsideIPC` | N1 to N7, R1 |
| `internal/ipc/pipename_unix_test.go` (new) | `TestPipeNameIgnoredOnPOSIX` | U1 |
| `internal/ipc/ipc_windows_test.go` (new) | `TestListenPrimaryOverrideRefusesBoundName`, `TestListenPrimaryOverrideRefusesCaseVariant`, `TestOverrideNeverResolvesToDefault`, `TestAuthFilePathKeyedByPipeName`, `TestOverriddenAuthLeavesDefaultFile`, `TestAuthFileRefusesInvalidPipeName`, `TestOverridePipeDACLIsUserOnly`, `TestUserWideOverrideServiceAndClientMeet` | C1 to C3, A1 to A3, S1, I2 |
| `internal/ipc/ipc_test.go`, `internal/ipc/ipc_integration_unix_test.go` | the `AuthFilePath` signature change only | none |
| `cmd/mcp-server-magictools/pipe_name_test.go` (new, portable) | `TestBindPrimaryIPCOverrideFailureIsFatal`, `TestBindPrimaryIPCDefaultFailureWarns`, `TestShowVarsListsPipeName`, `TestServeStdioPipeNameScope` (its stdio branch calls `HijackStdout` in the test process, `serve.go:35-37`; the seam is the existing `RealStdout` variable, saved, set non-nil so `HijackStdout` returns at once (`root.go:27`), and restored in `t.Cleanup`, as `update_test.go:106-109` does; no new seam is added, record pass 3, 2026-12-13), `TestServiceStatePublishesIPCEndpoints` | C1, C4, S4, R2b, R6g |
| `cmd/mcp-server-magictools/pipe_name_unix_test.go` (new) | `TestServeAndProxyIgnorePipeNameOnPOSIX` | R2b |
| `cmd/mcp-server-magictools/pipe_name_windows_test.go` (new) | `TestServeRefusesInvalidPipeName`, `TestWaitForServiceIPCRefusesInvalidPipeName`, `TestWaitForServiceIPCDialsOverriddenPipe`, `TestRequestServiceShutdownIgnoresInvalidCLIPipeName` | R2, R3, R4 |
| `cmd/mcp-server-magictools/service_shutdown_endpoint_test.go` (new, portable) | `TestRequestServiceShutdownEndpointUnderOverride`, `TestRequestServiceShutdownEndpointUnderServiceOverride`, `TestRequestServiceShutdownStaleEndpointState`, `TestRequestServiceShutdownLegacyStateUsesDefault`, `TestRequestServiceShutdownRefusesInvalidPublishedEndpoint`, `TestRequestServiceShutdownVerifiesPublishedPipeServer`, `TestRequestServiceShutdownNoPublishedPipe`, `TestRequestServiceShutdownZeroPIDReadsNothing`, `TestUpdateStopRequestUsesPublishedEndpoint` | R6a to R6f, R6h to R6j |
| `cmd/mcp-server-magictools/service_shutdown_test.go` | the existing stop tests take the new seam signatures and a fake state | none |
| `cmd/mcp-server-magictools/service_task_definition_test.go` | `TestServeServiceEnvRefusesUnknownKey` gains `MCP_MAGIC_TOOLS_PIPE_NAME` as a refused key | I1 |
| `scripts/binary_contains.py`, `scripts/binary_contains_test.py` (new) | reads a file's bytes for a literal; `ok contains` or `FAIL contains: <needle> not in <file>`, exit 1; a missing file exit 2; the test covers the three outcomes | B1 |
| `scripts/plants/0049-pipe-name.json`, `scripts/plants/0049-pipe-name-posix.json`, `scripts/plants/0049-pipe-name-windows.json` (new) | one `plant.py` case per named plant: the portable ones, the POSIX-only ones, and the Windows-only ones | every row with a plant |
| `docs/guides/configuration.md` | a row in "Direct runtime variables": the variable, Windows only, service mode and proxy only, the format, the keyed auth file | D1 |
| `docs/guides/services-and-transports.md` | "Listener layout" item 1 and the auth-file paragraph: the override and its auth file; the stop's use of `service.state`'s published endpoints | D1 |
| `docs/decisions/0049-*`, `docs/README.md` | statuses and the execution record | none |
| `docs/decisions/0045-MADR-*`, `docs/decisions/0045-PLAN-*` | Phase 3 step 3 only: X1's dated amendment | X1 |

*Pointer, 2026-12-19 (scope unchanged in intent; see the MADR's More Information note of the same date).* Under
[0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
row G12, `internal/ipc/ipc_windows.go` already has the unexported seam `listenPrimaryOn(name string)`, which builds the
DACL and binds the name it is given; `ListenPrimary` calls it with `PipePath()`. Phase 2 routes the resolved name
through that seam and adds no second bind path. `internal/ipc/ipc_windows_test.go` already exists (0044's root
`TestCloseWithAcceptInFlight`), so the Windows tests above are added to it, not created with it. Phase 0 re-grounds
both against HEAD.

### Row-to-test map

One test per decided row; a row whose outcome another row's test already pins says so.

| Row | Test | OS | Plant file |
| :--- | :--- | :--- | :--- |
| N1 | `TestEnvPipeNameConstant` | portable | `0049-pipe-name.json` |
| N2 | `TestResolvePipeNameAbsent` | portable | `0049-pipe-name.json` |
| N3 | `TestResolvePipeNameEmpty` | portable | `0049-pipe-name.json` |
| N4 | `TestResolvePipeNameValid` | portable | `0049-pipe-name.json` |
| N5 | `TestResolvePipeNameRefusesBadCharacters` | portable | `0049-pipe-name.json` |
| N6 | `TestResolvePipeNameLength` | portable | `0049-pipe-name.json` |
| N7 | `TestResolvePipeNamePrefix` | portable | `0049-pipe-name.json` |
| R1 | `TestNoEndpointNameOutsideIPC` | portable | `0049-pipe-name.json` |
| R2 | `TestServeRefusesInvalidPipeName` | Windows | `0049-pipe-name-windows.json` |
| R2b | `TestServeStdioPipeNameScope`; `TestServeAndProxyIgnorePipeNameOnPOSIX` | portable; POSIX | `0049-pipe-name.json`; `0049-pipe-name-posix.json` |
| R3 | `TestWaitForServiceIPCRefusesInvalidPipeName`; `TestWaitForServiceIPCDialsOverriddenPipe` | Windows | `0049-pipe-name-windows.json` |
| R4 | `TestRequestServiceShutdownIgnoresInvalidCLIPipeName` | Windows | `0049-pipe-name-windows.json` |
| R6a | `TestRequestServiceShutdownEndpointUnderOverride` | portable | `0049-pipe-name.json` |
| R6b | `TestRequestServiceShutdownEndpointUnderServiceOverride` | portable | `0049-pipe-name.json` |
| R6c | `TestRequestServiceShutdownStaleEndpointState` | portable | `0049-pipe-name.json` |
| R6d | `TestRequestServiceShutdownLegacyStateUsesDefault` | portable | `0049-pipe-name.json` |
| R6e | `TestRequestServiceShutdownRefusesInvalidPublishedEndpoint` | portable | `0049-pipe-name.json` |
| R6f | `TestRequestServiceShutdownVerifiesPublishedPipeServer` | portable | `0049-pipe-name.json` |
| R6g | `TestServiceStatePublishesIPCEndpoints` | portable | `0049-pipe-name.json` |
| R6h | `TestRequestServiceShutdownNoPublishedPipe` | portable | `0049-pipe-name.json` |
| R6i | `TestRequestServiceShutdownZeroPIDReadsNothing` | portable | `0049-pipe-name.json` |
| R6j | `TestUpdateStopRequestUsesPublishedEndpoint` | portable | `0049-pipe-name.json` |
| C1 | `TestListenPrimaryOverrideRefusesBoundName`; `TestBindPrimaryIPCOverrideFailureIsFatal` | Windows; portable | `0049-pipe-name.json` |
| C2 | `TestListenPrimaryOverrideRefusesCaseVariant` | Windows | `0049-pipe-name-windows.json` |
| C3 | `TestOverrideNeverResolvesToDefault` | Windows | `0049-pipe-name-windows.json` |
| C4 | `TestBindPrimaryIPCDefaultFailureWarns` | portable | `0049-pipe-name.json` |
| A1 | `TestAuthFilePathKeyedByPipeName` | Windows | `0049-pipe-name-windows.json` |
| A2 | `TestOverriddenAuthLeavesDefaultFile` | Windows | `0049-pipe-name-windows.json` |
| A3 | `TestAuthFileRefusesInvalidPipeName` | Windows | `0049-pipe-name-windows.json` |
| S1 | `TestOverridePipeDACLIsUserOnly` | Windows | `0049-pipe-name-windows.json` |
| S4 | `TestShowVarsListsPipeName` | portable | `0049-pipe-name.json` |
| U1 | `TestPipeNameIgnoredOnPOSIX` | POSIX | `0049-pipe-name-posix.json` |
| I1 | `TestServeServiceEnvRefusesUnknownKey` (amended) | portable | `0049-pipe-name.json` |
| I2 | `TestUserWideOverrideServiceAndClientMeet` | Windows | `0049-pipe-name-windows.json` |
| B1 | `scripts/binary_contains.py` on scratch cross-builds | this host | none; seen failing on HEAD's build |

No own test, by the MADR: O1 and R6 (rulings, pinned by their rows' tests); R5, R6k and S3 (out of scope); S2 (C1's and
C2's tests); S5 (R6c's, R6e's and R6f's tests); A4 (0045's amended case); A5 (existing behaviour); D1 (S4's test and the
docs review); D2 (no change log: nothing is created); X1 (the amendment's own checks).

Out of scope: the default-mode warning on a lost bind (C4, follow-up 1); a client-side check of the pipe server's
identity on the proxy (S3, follow-up 2); the location of `service.state` (R6k, follow-up 3); POSIX endpoints (U1); the
IDE port (R5); the installed task's definition (I1); a change log (D2, ruled: none).

## Phases

### Phase 0: re-ground (read-only, scratch only)

1. `git log -1 --format=%h` at or after `7a49155` (record pass 3, 2026-12-13: re-grounded from `aa32e90`); `git status --short --branch`; `python3 scripts/check_records.py
   --next` prints a number above 0049. Files the owner has left uncommitted are recorded and not touched.
2. Re-read every line the MADR's "Grounding facts", section 2 and section 7 cite, F12's stop callers and F14's
   `service.state` writer and reader among them. A moved line is re-cited in the execution record; a changed meaning (a
   new resolver, a changed default, a changed `serve` order at `main.go:534-726`, a new caller of
   `windowsTaskSchedulerOptions` or of `requestServiceShutdown`, a `service.state` field renamed) stops the phase.
   Re-run F7's search; a new caller of an endpoint function joins section 2 by a dated MADR amendment first.
3. `go.mod` still requires go-winio v0.6.2, and its `pipe.go:333`, `:373`, `:378-386` and `:510-524` read as F3;
   go-selfupdate-lib is still v1.26.3, and its `taskscheduler/lifecycle.go:174-176`, `:184-186` and `:193-205` read as
   F13; the pinned Go toolchain's `os/user` still builds `domain\name` (F1). A change stops the phase.
4. `run-on-host --help` lists `--need`, `--no-wsl` and `--race`; `pick-host` answers; `run-on-host --need windows -- go
   version` reaches the laptop. On the laptop, `go env CGO_ENABLED` and the presence of a C compiler decide whether
   `-race` can run there; the answer is recorded.
5. On the laptop, read-only and with nothing bound or dialled, list the pipe namespace
   (`powershell -NoProfile -Command [System.IO.Directory]::GetFiles('\\.\pipe\')`) and record, by description and never
   quoted, whether the live service's pipe shows in the `magictools_<DOMAIN>\<user>` form. If it does not, C3's argument
   and section 7 rule 5's default form are re-examined: deviation, owner first.
6. Re-read 0045's W2 for the per-run value's form; a form that section 1 refuses stops the phase.

Exit: no blocker; every cited line held or re-cited; steps 4 and 5 recorded with commands and exit codes.

### Phase 1: the tests first, red (this host and the laptop)

1. Write the tests of the Row-to-test map, the `binary_contains.py` script and its test, and the three plant files. Each
   test carries its row id in a comment.
2. `python3 scripts/binary_contains_test.py`: exit 0, each case reported.
3. On this host: `go test ./internal/ipc` and `go test ./cmd/mcp-server-magictools -run
   'PipeName|BindPrimaryIPC|ServeServiceEnvRefusesUnknownKey|ShowVars|ServeStdio|ServiceStatePublishes|RequestServiceShutdown|UpdateStopRequest'`,
   one package per command: red, by build failure for the new symbols or by assertion. The output is saved to the
   session's scratch and the reason recorded.
4. On the laptop: `run-on-host --need windows -- go test ./internal/ipc` and `run-on-host --need windows -- go test
   ./cmd/mcp-server-magictools -run 'PipeName|RequestServiceShutdown|WaitForServiceIPC'`: red the same way, recorded.
5. B1's failure first: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o <scratch>/head.exe
   ./cmd/mcp-server-magictools` at HEAD, then `python3 scripts/binary_contains.py <scratch>/head.exe
   MCP_MAGIC_TOOLS_PIPE_NAME`: `FAIL contains`, exit 1. The `.exe` is never run.

Exit: no blocker; every new test red for its stated reason; the byte check seen failing on HEAD's build.

### Phase 2: the change (this host, the Linux machine and the laptop)

1. Make the changes of the Scope table, source and guides.
2. This host, light: `gofmt -l` on the changed files, empty; `go vet ./internal/ipc ./cmd/mcp-server-magictools`;
   `go test ./internal/ipc`, then `go test ./cmd/mcp-server-magictools`, exit 0 each.
3. Lint every release target: `golangci-lint run -c .golangci.yml ./...` with `GOOS=windows`, `GOOS=linux` and
   `GOOS=darwin`, 0 findings each.
4. Full suites, one heavy run per host at a time, each pinned to its OS because the change differs by OS: this macOS
   machine, `run-heavy -- make test`; the Linux machine, `run-on-host --need linux --no-wsl --race -- make race`; the
   laptop, `run-on-host --need windows -- go test -tags magictoolstestseam ./...`. Exit 0 each.
5. The tests that start a goroutine (the Windows listener tests, `TestWaitForServiceIPCDialsOverriddenPipe`,
   `TestRequestServiceShutdownIgnoresInvalidCLIPipeName`, `TestUserWideOverrideServiceAndClientMeet`): on the laptop,
   `run-on-host --need windows -- go test -count=50 -run '<those names>' <their package>`, one package per call, with
   `-race` if step 4 of Phase 0 found it available, with `GOMAXPROCS=2`. The portable and POSIX tests start none.
6. Plants: on this host `python3 scripts/plant.py scripts/plants/0049-pipe-name.json` and `python3 scripts/plant.py
   scripts/plants/0049-pipe-name-posix.json`; on the laptop `run-on-host --need windows -- python scripts/plant.py
   scripts/plants/0049-pipe-name-windows.json`. Every case CAUGHT.
7. B1: the same cross-build as Phase 1 step 5 from the changed tree, to `<scratch>/new.exe`, then `binary_contains.py`:
   `ok contains`, exit 0. Never run.
8. `make check-records` and `make markdownlint`, exit 0. Stage by path; the owner commits.

Exit: no blocker; every decided row's test passes on its hosts; every plant caught; B1 found; lint clean on three
targets.

### Phase 3: close-out

1. This PLAN's execution record: each phase's commands, exit codes and outputs, each pass numbered, each deviation
   dated; status `complete` only when Phase 2's exit holds.
2. `docs/README.md`: the 0049 rows' statuses.
3. X1, under P2, once the MADR is `accepted`: a dated amendment to 0045's MADR (rows O4 and W2) and PLAN (Phase 9 step 12
   and Phase 12 step 3a), naming `PIPE_NAME_VAR = "MCP_MAGIC_TOOLS_PIPE_NAME"`, the Windows case auth file
   `<per-run name>_auth.json` (L18 `auth-file-in-case`, L20d), ~~and that the gate must not carry the variable in the
   environment of the commands it runs against the live service (its L24), such as `service stop` and `service start`~~
   (record pass 3, 2026-12-13: clause struck, as in the MADR's X1: after R4 the stop ignores the variable in the CLI's
   environment, and nothing else in the CLI touches the pipe, so the clause guards nothing and conflicts with 0045's
   L24, "the gate's own environment, unchanged"; 0045's L24 needs no change from this record).
   Records only, in its own change; `make check-records` and `make markdownlint`, exit 0; stage by path.
4. Hand the follow-ups of the MADR's "More Information" to the owner.

Exit: the execution record complete; X1 staged; 0045's Phase 12 step 3a free to run.

## Rollback

Rollout: nothing changes for a user who does not set the variable. The installed task's definition never carries it
(I1); the task's `serve` sees it only when the user sets it in the user's or the system's environment (F15), and then
the service and its clients meet on the same pipe (I2). The CLI's stop follows what the running service published in
`service.state` (R4, R6), so a value present on one side only, in either direction, does not misdirect the drain. The
first `update` after this change runs the new CLI against the old service, whose state has no `ipc` object, so the stop
uses the default endpoints (R6d), as today. 0045's Windows gate starts using the variable after X1.

Rollback: revert the Phase 2 commit. Names return to today's; 0045's Windows gate run then fails its
`pipe-override-absent` check, as designed, until the change is back. A reverted CLI ignores the `ipc` object a newer
service wrote in `service.state`, since unknown JSON fields are not an error, and stops it as it does today. There is no
data migration and no other persistent state: an overridden `serve`'s keyed auth file sits under its own name, which a
reverted build never reads, and the default file is never written under an override (A2).

## Completion Criteria

- Every decided row of the MADR's state table has its test passing on the hosts the table names, and every named plant
  caught, recorded in the execution record.
- B1 seen failing on HEAD's build and passing on the changed build.
- Lint clean for windows, linux and darwin; `make check-records` and `make markdownlint` exit 0.
- D2 carried out as ruled: no change log created.
- X1's amendment staged in 0045's pair.

## Execution record

Not started.

## Approval (2026-12-14)

The owner approved this PLAN on 2026-12-14, verbatim: "Accept, build later". No phase has started. Phase 0 starts once magictools 0045 Phase 11 is committed and the owner says `proceed`.
