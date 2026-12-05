---
status: implemented
date: 2026-12-05
associated-madr: "0029-MADR-clear-the-windows-only-lint-findings-and-lint-every-release-target.md"
---

# Implement: clear the Windows-only lint findings and lint every release target

Associated MADR:
[0029-MADR-clear-the-windows-only-lint-findings-and-lint-every-release-target.md](0029-MADR-clear-the-windows-only-lint-findings-and-lint-every-release-target.md)

## Goal

`golangci-lint run -c .golangci.yml ./...` reports `0 issues.` for `GOOS=linux`, `darwin` and `windows`. The two
error-handling gaps (MADR L8, L9) behave as their Unix siblings do. On Windows, the stale-instance kill acts through one
process handle on the process it checked. CI fails on a lint finding for any published target.

## Scope

With the owner's rulings (MADR Q1 (b), Q2 (a), Q3 (a), 2026-12-05). Two phases, one commit each.

Phase 1, every finding but L10:

* `internal/config/filelock_windows.go`: L1 to L3.
* `internal/db/cleanup_windows.go`: L4 to L9.
* `internal/db/cleanup_test.go`: the new `TestCleanupUnreadablePIDFileReported` (R8), and the `windowsNeverAPID`
  comment (R16).
* `internal/ui/init_windows.go`: L12 and L13, through a small helper that takes the get and set calls as parameters.
  Its test goes in a new `internal/ui/init_windows_test.go`.
* `scripts/plants/0029-phase-1.json`.
* `internal/testsafety/allowlist.go`: `cleanup_test.go`'s S4 count, 4 to 5, for R8's test. Added by the deviation of
  2026-12-05 (Execution Record, Phase 1, pass 1).

Phase 2, the handle-based kill (L10) and the CI gate:

* `internal/db/cleanup_windows.go`: `cleanupStaleProcess`'s liveness, executable read and kill, through one handle.
* `internal/db/cleanup_identity.go` only if the executable-read seam needs a handle-taking form (R21). `readExecutable`
  stays as Unix uses it.
* A new `internal/db/cleanup_kill_windows_test.go`: R19, R20, R22, and R21 if the existing test skips on Windows.
* `internal/testsafety/allowlist.go`: R28.
* `.github/workflows/ci.yml`: the Windows and macOS lint runs (Q2 (a)).
* `scripts/plants/0029-phase-2.json`.

Both phases: this pair, its `docs/README.md` rows, and the execution record.

Out of scope: R15 (lint with `-tags magictoolstestseam`); any change to `decideCleanup` or to which processes the
cleanup may end; the Unix kill path.

## Grounding Reference

The MADR's facts were read at `31c7a9a`:

* `internal/config/filelock_windows.go:17-41`; `internal/config/filelock_unix.go:17-40`;
* `internal/db/cleanup_windows.go:22-109`; `internal/db/cleanup_unix.go:20-69`; `internal/db/io_helpers.go:177-184`;
* `internal/db/cleanup_identity.go:11-31`; `internal/db/cleanup_decide.go:21-35`;
* `internal/db/badger.go:484-486`; `internal/db/cleanup_test.go:14-18`, `:48-137`;
* `internal/ui/init_windows.go:14-33`; `cmd/mcp-server-magictools/dashboard.go:115-117`;
* `internal/testsafety/guard_primitives.go:32-35`; `internal/testsafety/allowlist.go:80-89`;
* `.github/workflows/ci.yml:86-90`; `Makefile:68-74`.

## Prerequisites

* The MADR is `accepted`, with Q1 to Q3 ruled, and this PLAN approved by the owner.
* golangci-lint v2.15.0 (CI's version) and Go 1.27.4 on the macOS host; the fleet Windows and Linux hosts through
  `run-on-host`; Python 3.12+ for `scripts/plant.py`.

## Implementation Steps

### Phase 0: re-ground

1. At HEAD, confirm the grounding lines still read as the MADR cites them. A difference is a deviation: stop.
2. Run the lint for each target on the macOS host, with output to scratch files and the exit status captured:
   `GOOS=<target> CGO_ENABLED=0 golangci-lint run -c .golangci.yml ./...` for `linux`, `darwin` and `windows`.
   Expected: Linux and macOS `0 issues.`, Windows F1's 13. Another count is a deviation: stop. The Windows run is the
   gate's red run.
3. On the Windows host, run `go test -count=1 -v ./internal/db -run 'TestCleanup'` and record which cases run and
   which skip (whether `sleep` is on the host's `PATH` decides whether `TestCleanupStaleProcess` case 3 and
   `TestCleanupUnreadableExecutableLeft_0016` run there). This sets whether Phase 2 needs its own R21 test.

### Phase 1: every finding but L10

1. **Tests (red).**
   * `TestCleanupUnreadablePIDFileReported` in `internal/db/cleanup_test.go`: in `t.TempDir()`, make `server.pid` a
     directory. `cleanupStaleProcess` must return a non-nil error, and the directory must still exist. On the
     Windows host (`run-on-host --need windows -- go test ./internal/db -run TestCleanupUnreadablePIDFileReported`)
     it must fail at HEAD. On macOS it passes already, because Unix returns the error.
   * In `internal/ui/init_windows_test.go`: a table test of the new helper (R10 to R12) with fake get and set calls.
     Its cases: get fails, so set is not called and the result is nil; set fails on one handle, so that error is
     returned; set fails on both, so both errors are in the result (`errors.Is`); everything succeeds, so the result
     is nil and the mode passed to set has the three flags. Before the helper exists, the test does not compile on
     Windows; that is its red run.
2. **Fix (green).** Make the MADR's per-finding changes for L1 to L9 and L11 to L13. Use `closeFileOrWarn` for every
   `Close` in `cleanup_windows.go`. L12 and L13 return the set error through the helper, joined with `errors.Join`
   when both fail. Correct the `windowsNeverAPID` comment. L10 is not touched and gets no suppression.
3. **Plants** (`scripts/plants/0029-phase-1.json`, run with `scripts/plant.py` on the Windows host):
   * `pid-file read error swallowed again`: restore `return nil` for the read error in `cleanup_windows.go`.
     Test: `TestCleanupUnreadablePIDFileReported`, package `./internal/db`.
   * `console set error dropped`: make the helper ignore the set result. Test: the helper's test, package
     `./internal/ui`.
4. **Checks.**
   * `gofmt -l` on the changed Go files: empty.
   * The three lint runs from Phase 0 step 2: Linux and macOS `0 issues.`; Windows exactly one, L10.
   * `go test -count=1 ./internal/db ./internal/config ./internal/ui` on the macOS host, and through
     `run-on-host --need linux` and `run-on-host --need windows`: all `ok`.
   * `go test ./internal/testsafety` on the macOS host: `ok`.
   * `make check-records` and `make markdownlint`: pass.
5. Record the outputs, commit with `git commit --no-edit`, push (session authorisation), and watch CI to a result.
   CI does not lint for Windows yet, so L10 does not fail it.

Exit criterion: no blocker; R1 to R8, R10 to R13 and R16 tested as the Verification table says; both plants caught;
the Windows lint shows L10 alone; CI green on all three operating systems.

### Phase 2: the handle-based kill, and the CI gate

1. **Tests (red)**, in `internal/db/cleanup_kill_windows_test.go`. Every process acted on is a child this test
   started (0010):
   * R22: start this test binary again as a helper child that waits (an environment variable selects the helper, as
     in `cleanup_lock_unix_test.go`), so its executable is the test's own. Write its pid to `server.pid` in
     `t.TempDir()` and run `cleanupStaleProcess`. The child must exit within 5 s, which the test sees on its own
     handle, and `server.pid` must be gone. At HEAD, the test runs through `taskkill`; it is red if it fails there.
     If it passes at HEAD (as it may, since `taskkill` also ends the child), its red run is the
     `TerminateProcess removed` plant below.
   * R20: a child running another program from `System32` (for example `ping -n 30 127.0.0.1`). After the cleanup,
     the child must still be alive and `server.pid` gone.
   * R19: start a helper child that exits at once, keep the test's own handle to it open, and wait until it has
     exited. Write its pid, and run the cleanup. `server.pid` must be gone, and nothing is ended. The test's open
     handle keeps the pid from being reused.
   * R21: only if Phase 0 step 3 found the existing test skipping on Windows. The same check, with a `System32` child
     and the executable-read seam failing.
2. **Change (green).** In `cleanup_windows.go`, replace the gopsutil liveness check, the executable lookup and
   `taskkill` with:
   * one `windows.OpenProcess` with `PROCESS_TERMINATE`, `SYNCHRONIZE` and `PROCESS_QUERY_LIMITED_INFORMATION`, and
     a `defer` close;
   * liveness from the handle's exit status;
   * ~~the executable read through the handle (`QueryFullProcessImageName`, then `filepath.EvalSymlinks` as
     `readExecutable` does), behind the seam that `TestCleanupUnreadableExecutableLeft_0016` replaces;~~ the
     executable read with `lookupExecutable(rec.PID)` while the handle is open, so that test's fake still applies
     (deviation of 2026-12-05, MADR Q4 (a); `cleanup_identity.go` is unchanged);
   * `decideCleanup`, unchanged;
   * on its signal decision, `windows.TerminateProcess` on the same handle, then `WaitForSingleObject` for up to
     3 s, with warnings for R23 and R24;
   * `server.pid` removed as the MADR's rows say.

   An `OpenProcess` error of `ERROR_INVALID_PARAMETER` is R17, not alive. Any other open error is R18: nothing is
   ended, `server.pid` is left, and a warning is logged. `os/exec` and `strconv` leave the file.
3. **Guard.** In `internal/testsafety/allowlist.go`, replace `cleanup_windows.go`'s `cmd:taskkill` and gopsutil
   `NewProcess` entries with `windows.OpenProcess` and `windows.TerminateProcess` at the counts the code has. Add the
   new test file's own-child entries.
4. **Gate.** Add two lines to the Linux job's Lint step in `ci.yml`, after `make lint`:
   `GOOS=windows CGO_ENABLED=0 GOLANGCI_LINT=… make lint` and the same with `GOOS=darwin`.
5. **Plants** (`scripts/plants/0029-phase-2.json`, on the Windows host):
   * `executable check skipped`: end the process whenever it is alive. Test: R20's test (the foreign child is ended).
   * `TerminateProcess removed`: drop the call. Test: R22's test (the child stays alive).
   * By hand, on a scratch copy of the tree: put `f.Close()` back, unchecked, in `storeLockHeld`. The Windows lint
     run must report it (`errcheck`). The output is quoted in the execution record.
6. **Checks.**
   * `gofmt -l` on the changed Go files: empty.
   * The three lint runs: each `0 issues.`.
   * `go test -count=1 ./internal/db ./internal/testsafety` on the macOS host, and through
     `run-on-host --need linux` and `run-on-host --need windows`: all `ok`.
   * `make check-records` and `make markdownlint`: pass.
7. Record the outputs, set this PLAN to `implemented`, update the `docs/README.md` row, commit with
   `git commit --no-edit`, push, and watch CI to a result. The CI log must show the Windows and macOS lint runs.

Exit criterion: no blocker; R9, R14 and R17 to R28 tested as the Verification table says; both plants and the lint
plant caught; the lint clean for all three targets; CI green on all three operating systems.

## Verification

| Row | Phase | Check |
| :--- | :--- | :--- |
| R1 to R5, R13 | 1 | the Windows lint reports none of L1 to L7 or L11; `go test ./internal/config ./internal/db` passes on Windows |
| R6 | 1 | the Windows lint reports no L8; by reading, the probe returns `true` after logging when the unlock fails |
| R7 | 1 | `TestCleanupStaleProcess` case 1 passes on Windows |
| R8 | 1 | `TestCleanupUnreadablePIDFileReported` fails at HEAD on Windows, passes after the fix on all three, and catches its plant |
| R10 to R12 | 1 | the helper's table test passes on Windows and catches its plant |
| R16 | 1, 2 | by reading |
| R9, R17 | 2 | `TestCleanupStaleProcess` case 2 passes on Windows; the Windows lint reports no L10 |
| R18 | 2 | `TestDecideCleanup_0016`; by reading for the error mapping |
| R19 | 2 | the exited-child test passes on Windows |
| R20 | 2 | the foreign-child test passes on Windows and catches `executable check skipped` |
| R21 | 2 | `TestCleanupUnreadableExecutableLeft_0016` on Windows, or the Phase 2 variant if it skips there |
| R22 | 2 | the helper-child test passes on Windows and catches `TerminateProcess removed` |
| R23 to R27 | 2 | by reading, as the MADR records |
| R28 | 2 | `go test ./internal/testsafety` passes |
| R14 | 2 | the Windows lint run fails at HEAD (Phase 0) and on the lint plant; CI runs it and the macOS run |
| R15 | | out of scope |

## Rollback

Rollout: two commits on `main`, each followed by CI. They reach users with the next release the owner tags.

Rollback: revert Phase 2's commit to return to `taskkill`, and remove the CI lint runs with it. Revert Phase 1's commit
to return L8 and L9 to dropping their errors and the dashboard to not warning. Each phase reverts on its own.

## Completion Criteria

* The lint reports `0 issues.` for `linux`, `darwin` and `windows`.
* Every decided row passes as the Verification table says, and every plant is caught.
* CI is green on Linux, macOS and Windows for both commits, and lints for all three targets from Phase 2 on.
* `make check-records` and `make markdownlint` pass.

## Execution Record

The owner accepted the MADR, approved this PLAN and said "proceed" on 2026-12-05.

### Phase 0, pass 1 (2026-12-05)

* HEAD was `31c7a9a`, the grounding commit; `git diff --stat 31c7a9a HEAD -- internal cmd .github Makefile` was
  empty, so every cited line reads as the MADR cites it.
* golangci-lint 2.15.0, go1.27.4 darwin/arm64. `GOOS=<target> CGO_ENABLED=0 golangci-lint run -c .golangci.yml ./...`:
  `linux` exit 0, `0 issues.`; `darwin` exit 0, `0 issues.`; `windows` exit 1,
  `13 issues: errcheck: 7, gosec: 4, nilerr: 1, unused: 1`, the 13 of F1. That is the gate's red run.
* `run-on-host --need windows -- go test -count=1 -v ./internal/db -run TestCleanup`: exit 0;
  `--- PASS: TestCleanupStaleProcess (0.21s)` and `--- PASS: TestCleanupUnreadableExecutableLeft_0016 (0.21s)`, with no
  skip. `sleep` is on the Windows host's `PATH`, so case 3 and the 0016 test run there. Phase 2 needs no R21 test of
  its own: `TestCleanupUnreadableExecutableLeft_0016` pins R21 on Windows.

### Phase 1, pass 1 (2026-12-05)

* Red: `run-on-host --need windows -- go test -count=1 -v ./internal/db -run TestCleanupUnreadablePIDFileReported`
  exit 1, `cleanup_test.go:110: cleanupStaleProcess returned nil for a server.pid that cannot be read`.
  `run-on-host --need windows -- go test -count=1 ./internal/ui` exit 1,
  `internal\ui\init_windows_test.go:60:11: undefined: enableVirtualTerminal`.
* **Deviation (2026-12-05).** After the fix, `go test -count=1 ./internal/testsafety` on the macOS host failed:
  `guard_test.go:45: rule B: internal/db/cleanup_test.go:139: primitive "test-call:cleanupStaleProcess" is used 5
  times here, the allowlist records 4 (S4)`. R8's new test is the fifth call; the failure is new, not pre-existing.
  The guard's allowlist was in Phase 2's scope only. Owner's resolution: add `internal/testsafety/allowlist.go` to
  Phase 1, raise the S4 count to 5, and extend its reason to cover the directory that stands in for an unreadable
  `server.pid`. The new test signals nothing. No MADR fact changes: R28 already covers allowlist updates, and R8's
  "Pinned by" is unchanged.
* Fix: L1 to L3 in `filelock_windows.go` as in `filelock_unix.go`; L4 to L9 in `cleanup_windows.go` as in
  `cleanup_unix.go` (which gives `closeFileOrWarn` its Windows callers, L11); L12 and L13 through
  `enableVirtualTerminal(handles, get, set)` in `init_windows.go`, which returns every set error joined with
  `errors.Join`. The `windowsNeverAPID` comment now describes the liveness and executable checks (R16). L10 is
  untouched and unsuppressed.
* Green:
  * `gofmt -l` on the six changed Go files: empty.
  * Lint, after the allowlist change: `linux` exit 0, `0 issues.`; `darwin` exit 0, `0 issues.`; `windows` exit 1,
    `1 issues: gosec: 1`, which is `internal/db/cleanup_windows.go:109:13: G204` on the `taskkill` line (L10) alone.
  * `go test -count=1 ./internal/db ./internal/config ./internal/ui` on the macOS host: `ok` for all three (db 32.4 s).
    `go test -count=1 ./internal/testsafety` on the macOS host: `ok` after the allowlist change.
  * `run-on-host --need windows -- go test -count=1 ./internal/db ./internal/config ./internal/ui`: exit 0.
  * `run-on-host --need linux -- go test -count=1 ./internal/db ./internal/config ./internal/ui`: exit 0.
* Plants, `run-on-host --need windows -- python3 scripts/plant.py scripts/plants/0029-phase-1.json`: exit 0,
  `CAUGHT pid-file read error swallowed again: cleanup_test.go:111: cleanupStaleProcess returned nil for a server.pid
  that cannot be read`, `CAUGHT console set error dropped: init_windows_test.go:69: the SetConsoleMode error was
  dropped`, `2/2 plants caught`.
* R6 by reading: `storeLockHeld` logs `failed to release lock probe` and returns `true` when `UnlockFileEx` fails.
* Commit `2191209`, pushed. CI run 47535704131: `success`; `Go (windows/amd64): success`, `Go (darwin/arm64): success`,
  `Go (linux/amd64; build on tag): success`; Smoke, Publish and Installer check skipped, as on any untagged push.
  Phase 1's exit criterion is met.

### Phase 2, pass 1 (2026-12-05)

* **Deviation (2026-12-05), before any Phase 2 code.** Step 2 read the executable "through the handle", but
  `TestCleanupUnreadableExecutableLeft_0016` (R21 on Windows, per Phase 0) fakes the read by replacing
  `lookupExecutable(pid)`, which a handle read would bypass. Owner's resolution, MADR Q4 (a): call
  `lookupExecutable(rec.PID)` while the handle is open. The MADR's L10 bullet and R21 wording are amended. No file is
  added to the phase.
* Tests first, in `internal/db/cleanup_kill_windows_test.go`: `TestCleanupEndsStaleInstance_0029` (R22),
  `TestCleanupLeavesForeignProgram_0029` (R20, a `ping -n 30 127.0.0.1` child) and
  `TestCleanupExitedProcessNotEnded_0029` (R19; the test holds its own `SYNCHRONIZE` handle to an exited helper and
  checks that the log names no stale instance). No R21 test: Phase 0 showed the 0016 test runs on Windows. The first
  run did not compile (`writePIDFile redeclared in this block`, a clash with the product's function); the helper was
  renamed `writeTestPIDFile`. The next attempt ran nothing (`run-on-host` exit 75, `"ran":false`, a failed copy to the
  host) and was retried. Against the `taskkill` code, the three new tests passed (0.24 s, 0.62 s, 0.02 s), as step 1
  allowed: `taskkill` also ends the child. Their red runs are the plants below.
* Change: `cleanupStaleProcess` opens one handle (`openStaleProcess`, `staleProcessAccess`), maps
  `ERROR_INVALID_PARAMETER` to not alive (R17) and any other open error to a warning with `server.pid` left (R18),
  closes the handle by `defer` (R25), reads liveness with `WaitForSingleObject(h, 0)` (`WAIT_TIMEOUT` means alive,
  R19), calls `lookupExecutable(rec.PID)` while the handle is open (Q4), applies `decideCleanup` unchanged, and on
  `cleanupSignal` calls `TerminateProcess(h, 1)` then `WaitForSingleObject(h, 3000)`, logging a failure (R23) or a
  timeout (R24). `os/exec`, `strconv` and gopsutil leave the file (R27). The first Windows lint after the change
  reported `cleanup_windows.go:157:50: G115: integer overflow conversion int64 -> uint32` on
  `uint32(staleExitWait.Milliseconds())`; the wait became the untyped constant `staleExitWaitMillis = 3000`.
* Guard (R28): `cleanup_windows.go`'s entry is now `windows.OpenProcess` 1 and `windows.TerminateProcess` 1 in place of
  `cmd:taskkill` and gopsutil `NewProcess`. Before the test file's entries were added, `go test ./internal/testsafety`
  failed with rule B for `.Kill`, `test-exec-nonliteral`, `test-call:cleanupStaleProcess` and `windows.OpenProcess` in
  `cleanup_kill_windows_test.go`; the entries are `test-call:cleanupStaleProcess` 3 (S4) and `test-exec-nonliteral` 1,
  `.Kill` 1, `windows.OpenProcess` 1 (own-child).
* Gate (R14): the Linux job's Lint step runs `make lint` again with `GOOS=windows CGO_ENABLED=0` and with
  `GOOS=darwin CGO_ENABLED=0`. `actionlint .github/workflows/ci.yml`: exit 0.
* Green:
  * `gofmt -l` on the changed Go files: empty.
  * Lint: `GOOS=windows`, `linux` and `darwin` `CGO_ENABLED=0 golangci-lint run -c .golangci.yml ./...`: each exit 0,
    `0 issues.`. CI's form, `GOOS=windows CGO_ENABLED=0 GOLANGCI_LINT=<path> make lint` and the same with
    `GOOS=darwin`: each exit 0, `0 issues.`.
  * `go test -count=1 ./internal/db ./internal/testsafety` on the macOS host: `ok` (db 30.9 s); through
    `run-on-host --need windows`: `ok` (db 15.2 s); through `run-on-host --need linux`: `ok` (db 12.8 s).
  * Verbose on the Windows host: `TestDecideCleanup_0016` (7 cases, R18's decision), the three new tests,
    `TestCleanupStaleProcess` (case 2 is R17 through `windowsNeverAPID`), `TestCleanupUnreadablePIDFileReported`,
    `TestCleanupUnreadableExecutableLeft_0016` (R21) and `TestModuleSafety`: all `PASS`.
* Plants, `run-on-host --need windows -- python3 scripts/plant.py scripts/plants/0029-phase-2.json`: exit 0,
  `CAUGHT executable check skipped: cleanup_kill_windows_test.go:121: the cleanup ended a process running another
  program`, `CAUGHT TerminateProcess removed: cleanup_kill_windows_test.go:102: the stale instance (the test's own
  child running this binary) was not ended within 5 s`, `2/2 plants caught`.
* Lint plant, by hand on a scratch copy of the tree: `defer closeFileOrWarn(f, "lock-probe")` in `storeLockHeld`
  replaced by `defer f.Close()`. `GOOS=windows CGO_ENABLED=0 golangci-lint run` exit 1,
  `internal/db/cleanup_windows.go:63:15: Error return value of f.Close is not checked (errcheck)`, `1 issues`; CI's
  `make lint` form on the same copy exit 2, `make: *** [lint] Error 1`. The tree was not touched.
* By reading: R23 and R24 log and fall through to `removePIDFile`; R25 `defer closeProcessHandle` right after a
  successful open; R26 the liveness check, the executable read and `TerminateProcess` all happen while the one handle
  is open; R27 no `os/exec` import. R16: the `windowsNeverAPID` comment written in Phase 1 still fits.
* Commit `b6394af`, pushed. CI run 47540087163: `success`; `Go (linux/amd64; build on tag): success`,
  `Go (darwin/arm64): success`, `Go (windows/amd64): success`; Smoke, Publish and Installer check skipped, as on any
  untagged push. The Linux job's Lint step ran `make lint`, then the `GOOS=windows` and `GOOS=darwin` forms; the log
  shows three `golangci-lint run -c .golangci.yml ./...` lines and three `0 issues.` lines. Phase 2's exit criterion
  and the Completion Criteria are met.
