---
status: accepted
date: 2026-12-05
decision-makers: repository owner
consulted: "this repository at 31c7a9a, read 2026-12-05; golangci-lint v2.15.0 with .golangci.yml, GOOS=windows CGO_ENABLED=0, on the macOS host, 2026-12-05"
informed: "maintainers of internal/db, internal/config, internal/ui and internal/testsafety"
---

# Clear the Windows-only lint findings, and lint every release target in CI

## Context and Problem Statement

0026-PLAN-run-the-windows-service-as-the-logged-in-user.md (Phase 5b, pass 1) found that a whole-module lint for
Windows reports 13 findings that CI never sees, and left them as a follow-up. They are all in files built only for
Windows, plus one helper that is unused only on Windows. CI's one lint step runs on the Linux runner for Linux, so
nothing stops more from accumulating. The owner asked for them to be addressed.

One finding, L10, is the `taskkill` call that ends a stale instance at start-up. The owner ruled that it is replaced
by the Windows process API (Q1 (b)). That changes how the module's one kill path works, so it is its own phase.

### Facts

* **F1.** `GOOS=windows CGO_ENABLED=0 golangci-lint run -c .golangci.yml ./...` at `31c7a9a` exits 1 with
  `13 issues: errcheck: 7, gosec: 4, nilerr: 1, unused: 1`:

  | # | Location | Linter | Finding |
  | :--- | :--- | :--- | :--- |
  | L1 | `internal/config/filelock_windows.go:17` | gosec G304 | `os.OpenFile(path, …)` with a variable path |
  | L2 | `internal/config/filelock_windows.go:25` | errcheck | `_ = f.Close()` after a failed lock |
  | L3 | `internal/config/filelock_windows.go:37` | errcheck | `_ = l.file.Close()` in `unlock` |
  | L4 | `internal/db/cleanup_windows.go:26` | gosec G302 | `LOCK.magic` created with mode `0666` |
  | L5 | `internal/db/cleanup_windows.go:35` | errcheck | `f.Close()` after a failed lock |
  | L6 | `internal/db/cleanup_windows.go:53` | gosec G304 | `os.Open` of `LOCK.magic` in `storeLockHeld` |
  | L7 | `internal/db/cleanup_windows.go:57` | errcheck | `defer f.Close()` in `storeLockHeld` |
  | L8 | `internal/db/cleanup_windows.go:64` | errcheck | `_ = windows.UnlockFileEx(…)` in `storeLockHeld` |
  | L9 | `internal/db/cleanup_windows.go:72` | nilerr | any `os.ReadFile` error on `server.pid` returns nil |
  | L10 | `internal/db/cleanup_windows.go:103` | gosec G204 | `exec.Command("taskkill", "/F", "/PID", strconv.Itoa(rec.PID))` |
  | L11 | `internal/db/io_helpers.go:177` | unused | `closeFileOrWarn` (used only by `cleanup_unix.go`) |
  | L12 | `internal/ui/init_windows.go:21` | errcheck | `_ = windows.SetConsoleMode(stdout, mode)` |
  | L13 | `internal/ui/init_windows.go:29` | errcheck | `_ = windows.SetConsoleMode(stderr, mode)` |

* **F2.** Each flagged Windows file has a Unix sibling that CI lints, and the sibling already settles the same point:
  * `filelock_unix.go` cleans the path and annotates the open (`//nolint:gosec`), and annotates both ignored
    `Close` calls (`//nolint:errcheck`) with a reason.
  * `cleanup_unix.go` creates `LOCK.magic` with `0o600`, annotates both opens, closes through `closeFileOrWarn`,
    and, when the probe's unlock fails, logs a warning and reports the lock as held.
  * `cleanup_unix.go:63-69` returns nil only for a missing `server.pid` and returns any other read error.
* **F3.** `NewStore` (`internal/db/badger.go:484-486`) logs a warning when `cleanupStaleProcess` returns an error and
  carries on to `AcquireLock`. A returned error therefore adds a log line and changes nothing else.
* **F4.** On Windows, Go's `os.OpenFile` uses only the owner-write bit of the mode, and only when it creates the file:
  without it, the file is created read-only. `0666` and `0o600` both carry that bit, so L4's fix does not change what
  Windows creates.
* **F5.** `EnableVirtualTerminalProcessing` already returns an error, and its one caller
  (`cmd/mcp-server-magictools/dashboard.go:115-117`) prints `warning: virtual terminal processing unavailable: …` when
  it gets one. The Windows version always returns nil. When stdout or stderr is not a console, `GetConsoleMode` fails
  and the handle is skipped, so no error comes from that case.
* **F6.** The Windows cleanup (`cleanup_windows.go:80-108`) finds the process by its pid number three separate times:
  gopsutil's `IsRunning`, then `lookupExecutable` (`cleanup_identity.go:15-31`, gopsutil's `Exe`), then
  `taskkill /F /PID`. `taskkill /F` ends the process with `TerminateProcess`. Between the second lookup and the third,
  the process can exit and Windows can give its pid to another process, which `taskkill` would then end. `decideCleanup`
  (0016-MADR-stop-the-pid-file-cleanup-signalling-a-live-store-holder.md) narrows this to a process that was running
  this binary a moment earlier. It cannot close the gap, because the check and the kill do not act on the same object.
* **F7.** The same code starts `taskkill.exe` through a `PATH` lookup and without `CREATE_NO_WINDOW`; ignores
  `taskkill`'s failure without logging it; and removes `server.pid` without waiting for the process to exit. The
  service started by Task Scheduler frees its console (0026), so a console program started from it would probably
  open a console window. That has not been observed: it needs a live stale instance at logon.
* **F8.** A Windows process handle keeps the process object, and its pid, from being reused while it is open.
  `QueryFullProcessImageName` reads the executable through the handle, and `TerminateProcess` and
  `WaitForSingleObject` act on that same object. A process that has exited but still has an open handle somewhere
  can still be opened; its exit status tells that it has exited.
* **F9.** The test-safety guard (0010-MADR-make-tests-unable-to-signal-real-processes.md) already classifies
  `windows.OpenProcess` and `windows.TerminateProcess` as process primitives (`internal/testsafety/guard_primitives.go:34-35`),
  and its allowlist names, per file, which primitives may appear and how often. `cleanup_windows.go` is allowed
  `cmd:taskkill` once and gopsutil's `NewProcess` once (`internal/testsafety/allowlist.go:82-83`).
  `cleanup_lock_unix_test.go` is the precedent for a test that re-runs its own test binary as a child
  (`allowlist.go:88-89`).
* **F10.** The comment on `windowsNeverAPID` (`internal/db/cleanup_test.go:14-17`) still says the Windows cleanup runs
  `taskkill` "with no liveness test". Since 0016, it checks that the pid is running and that its executable matches
  before it runs `taskkill`.
* **F11.** CI lints once, in the Linux job (`.github/workflows/ci.yml:86-90`, `make lint`), so only Linux-built files
  are linted. golangci-lint type-checks for another `GOOS` when it is set in the environment. That is how F1 was found
  on the macOS host. At `a1c2448`, the same lint for `GOOS=darwin` reported nothing beyond Linux's (0026 PLAN, Phase 5b).

## Decision Drivers

* Fix the code, not the linter: each finding is either a real gap or a point the Unix sibling has already settled.
* Windows and Unix should behave the same way at the same point, unless a platform difference requires otherwise.
* The kill path must act on the process it checked, not on whatever holds that pid number by then.
* The kill path keeps 0016's rule for which processes may be ended, and 0010's rule that tests end only their own
  children.
* A gate that would have caught these must exist, or they come back.

## Considered Options

* **O1.** Fix each finding to match its Unix sibling, replace `taskkill` with a handle-based kill, and add Windows and
  macOS lint runs to CI.
* **O2.** Annotate all 13 with `//nolint` and add the CI lint runs.
* **O3.** Exclude the three Windows files from linting in `.golangci.yml`.
* **O4.** Leave them as they are.

## Decision Outcome

Chosen option: "O1" (accepted by the owner, 2026-12-05), because it closes the two real error-handling gaps (L8 and L9 drop errors that the Unix code
acts on), turns L12 and L13 into the warning the caller was written to print, makes the kill act on the process it
checked (F6), and stops new Windows-only findings from passing CI.

It lands in two phases. Phase 1 fixes every finding except L10, and changes no CI. Phase 2 replaces `taskkill` and adds
the CI lint runs, once the Windows lint is clean. Phase 1 adds no suppression for L10, so the CI gate is added only when
L10 is gone.

Per finding:

* L1, L6: clean the path and annotate the open, as in the Unix siblings.
* L2, L3: annotate the ignored `Close`, as in `filelock_unix.go`.
* L4: create `LOCK.magic` with `0o600` (no change on Windows, F4).
* L5, L7, L11: close through `closeFileOrWarn`, which also gives it a Windows caller.
* L8: when the probe's unlock fails, log a warning and report the lock as held, so the caller does not end the
  process.
* L9: return nil only when `server.pid` is missing, and return any other read error (F3: a warning, nothing else).
* L10 (Phase 2, Q1 (b)): open one handle to the pid with `PROCESS_TERMINATE`, `SYNCHRONIZE` and
  `PROCESS_QUERY_LIMITED_INFORMATION`. Decide liveness through that handle, read the executable with
  `lookupExecutable(pid)` while the handle is open (amended 2026-12-05, Q4; it first said "through that handle"), apply
  `decideCleanup` unchanged, and when it says to end the process, call `TerminateProcess` on the same handle. Then wait
  on it for up to 3 seconds, as the Unix path waits, and remove `server.pid`. Close the handle on every path. No
  subprocess is started, so `os/exec` and `strconv` leave the file.
* L12, L13: return the `SetConsoleMode` error, joined when both handles fail (Q3 (a)).
* CI (Phase 2): after `make lint`, the Linux job runs it again with `GOOS=windows` and with `GOOS=darwin` (Q2 (a)).
* F10's stale comment is corrected in Phase 1, and again in Phase 2 if the kill's wording no longer fits.

### State table

| # | Input or state | Status | Outcome | Pinned by |
| :--- | :--- | :--- | :--- | :--- |
| R1 | Config lock file opened (L1) | decided | path cleaned, open annotated; behaviour unchanged | Windows lint; `go test ./internal/config` on Windows |
| R2 | Config `Close` after a failed lock, or in `unlock` (L2, L3) | decided | error still ignored, now annotated with the reason | Windows lint |
| R3 | `LOCK.magic` created (L4) | decided | mode `0o600`; the created file is the same on Windows (F4) | Windows lint; `go test ./internal/db` on Windows |
| R4 | `AcquireLock`'s lock fails, so the file is closed (L5) | decided | closed through `closeFileOrWarn`; a close error is logged | Windows lint |
| R5 | `storeLockHeld` opens and closes `LOCK.magic` (L6, L7) | decided | path annotated; closed through `closeFileOrWarn` | Windows lint |
| R6 | `storeLockHeld`'s unlock fails after its probe lock succeeded (L8) | decided | warning logged; reports held, so the process is not ended | Windows lint. No unit test: an unlock of a range this process has just locked has no failure a test can cause |
| R7 | `server.pid` missing | decided | nil, unchanged | `TestCleanupStaleProcess` case 1, on Windows |
| R8 | `server.pid` present but unreadable (L9) | decided | the read error is returned; `NewStore` warns and goes on (F3) | new `TestCleanupUnreadablePIDFileReported` (`server.pid` is a directory), every OS |
| R9 | A stale instance is ended (L10) | decided (Q1 (b)) | through the handle, as R17 to R28 set out; no `taskkill` | the rows below |
| R10 | Stdout or stderr is not a console | decided | skipped, nil, unchanged (F5) | `TestEnableVirtualTerminalProcessing`; new helper test |
| R11 | `SetConsoleMode` fails on a console (L12, L13) | decided (Q3 (a)) | the error is returned, so the dashboard prints its existing warning | new helper test, with fakes for get and set |
| R12 | `SetConsoleMode` fails on both handles | decided (Q3 (a)) | both errors returned, joined | new helper test |
| R13 | `closeFileOrWarn` on Windows (L11) | decided | used by R4 and R5, so no longer unused | Windows lint |
| R14 | A new Windows-only or macOS-only finding is pushed | decided (Q2 (a)) | CI fails in the Linux job (from Phase 2) | the CI lint step, seen failing at HEAD and on a lint plant |
| R15 | Lint with `-tags magictoolstestseam` | out of scope | CI does not lint that tag on any OS today | unchanged |
| R16 | The `windowsNeverAPID` comment (F10) | decided | corrected to describe the checks the code makes | by reading |
| R17 | No process has the pid (`OpenProcess` reports it invalid) | decided | not alive: `server.pid` removed, nothing ended | `TestCleanupStaleProcess` case 2 (`windowsNeverAPID`), on Windows |
| R18 | `OpenProcess` is refused (access denied, for example another user's or an elevated process) | decided | cannot be verified: nothing ended, `server.pid` left, a warning logged (0016's rule for an unreadable executable) | `TestDecideCleanup_0016` for the decision; by reading for the mapping. No test: causing a denied open needs a second account or elevation |
| R19 | The process has exited, but its object is still open somewhere | decided | not alive (exit status read on the handle): `server.pid` removed, nothing ended | new Windows test: the test keeps its own handle to an exited child |
| R20 | Alive; the executable on the handle is another program | decided | nothing ended; `server.pid` removed (0016) | new Windows test with a child that runs another program from `System32` |
| R21 | Alive; the executable cannot be read while the handle is open (wording amended 2026-12-05, Q4) | decided | nothing ended; `server.pid` left (0016) | `TestCleanupUnreadableExecutableLeft_0016` on Windows, through the executable-read seam that the Windows path keeps |
| R22 | Alive; this binary; not this process; store lock not held | decided | `TerminateProcess` on the same handle; wait up to 3 s for exit; `server.pid` removed | new Windows test: a child that re-runs the test binary (so its executable is the test's own) is ended, and the test sees it exit |
| R23 | `TerminateProcess` fails | decided | a warning with the error is logged; `server.pid` removed, as today | by reading: an own child opened with `PROCESS_TERMINATE` cannot be made to refuse it |
| R24 | The process has not exited 3 s after `TerminateProcess` | decided | a warning is logged; `server.pid` removed, as the Unix path does after its last signal | by reading |
| R25 | The handle is closed on every path | decided | closed by a `defer` right after a successful open | by reading |
| R26 | The pid is reused between the check and the kill | decided | cannot happen while the handle is open (F8): the kill reaches only the process that was checked | by reading; a test cannot force pid reuse |
| R27 | A console window when the cleanup runs from the logon task | decided | no subprocess is started, so none is opened (F7) | by reading: `cleanup_windows.go` no longer imports `os/exec` |
| R28 | The test-safety guard over the new code and tests | decided | the allowlist names `cleanup_windows.go`'s `windows.OpenProcess` and `windows.TerminateProcess` in place of `cmd:taskkill`, and the new test file's own-child entries; the guard passes | `go test ./internal/testsafety` |

### Owner rulings (2026-12-05)

* **Q1 (L10, the `taskkill` call).** (a) Keep `taskkill /F /PID`, annotated. (b) End the process with the Windows API
  instead (`OpenProcess`, a check on the handle, and `TerminateProcess` on the same handle), so no subprocess is
  started. The owner first ruled (a), as recommended. After a comparison of the two, the owner switched the ruling to
  (b), in two phases. The reasons are F6 and F7: (a) leaves a gap between the check and the kill, and keeps the `PATH`
  lookup, the probable console window, and the unlogged failure.
* **Q2 (CI gate).** (a) In the Linux job, after `make lint`, run it again with `GOOS=windows` and with
  `GOOS=darwin`. (b) Add only `GOOS=windows`. (c) Add no gate. Ruled (a), as recommended. It is two more runs of the
  same command on the same runner, it covers every published target, and it is how F1 was found.
* **Q3 (L12, L13, console mode).** (a) Return the `SetConsoleMode` error, so a console that refuses ANSI escapes
  produces the dashboard's existing warning. (b) Keep ignoring it, annotated. Ruled (a), as recommended. The caller was
  written to report this (F5), and today a colourless, garbled dashboard gives no reason.
* **Q4 (the executable read in Phase 2, raised during execution).** `TestCleanupUnreadableExecutableLeft_0016`, which
  pins R21 and runs on the Windows host (PLAN Phase 0), fakes the read by replacing `lookupExecutable`, which takes a
  pid. A read through the handle would bypass that fake. (a) Call `lookupExecutable(pid)` while the cleanup's handle
  is open: Windows does not reuse a pid while a handle to its process is open (F8), so the read reaches the process
  the handle holds, and R26 is unchanged. (b) A handle-taking read, with `cleanup_identity.go` split by OS and the
  shared 0016 test changed to fake a per-OS seam. Ruled (a), as recommended. Liveness, `TerminateProcess` and the wait
  still act on the handle.

## Consequences

* Good, because a Windows store whose `server.pid` cannot be read now says so in the log, as on Unix (R8).
* Good, because a failed probe unlock can no longer lead to ending a process (R6).
* Good, because the stale-instance kill reaches only the process it checked (R26), starts no program and opens no
  window (R27), and logs a failure (R23).
* Good, because Windows-only and macOS-only findings fail CI instead of accumulating (R14).
* Neutral, because R1 to R5 and R13 change no behaviour, and `decideCleanup`'s rule is unchanged.
* Bad, because the kill path, reviewed under 0016, is rewritten on Windows: about 30 to 40 lines of Windows API calls
  in place of one `exec.Command`.
* Bad, because the Linux CI job gets two more lint runs (about the time of one more `make lint` each).
* Bad, because an old console that refuses ANSI escapes now prints a warning line on dashboard start.

## Confirmation

* Phase 1: before the fix, `TestCleanupUnreadablePIDFileReported` fails on the Windows host, and the console helper's
  test does not compile. After it, the Windows lint reports L10 alone, and `go test ./internal/db ./internal/config
  ./internal/ui` passes on all three operating systems.
* Phase 2: the new Windows tests fail first (R22's child is not ended by the current code within the test's wait, or
  the test does not compile for a missing symbol). After the change, the lint reports `0 issues.` for Linux, macOS and
  Windows, the db and test-safety tests pass, and CI is green and runs all three lints.
* Plants: restore L9's `return nil` (caught by R8's test on Windows); make the console helper drop the set error
  (caught by its test); skip the executable check on the handle (caught by R20's test: the foreign child is ended);
  remove the `TerminateProcess` call (caught by R22's test: the child stays alive); re-add an unchecked `f.Close()`
  in `cleanup_windows.go` (caught by the Windows lint run).

## Pros and Cons of the Options

### O1, fix each finding, replace `taskkill`, and lint every target

* Good, because L8, L9 and the kill gap are real problems and get real fixes.
* Good, because the Windows code reads like its Unix sibling at each point, and the kill acts on what it checked.
* Bad, because it touches four packages and rewrites a kill path for what started as lint output.

### O2, annotate all 13

* Good, because it is quick and changes no behaviour.
* Bad, because it is a workaround: L8 and L9 would keep dropping errors that the Unix code acts on, and the kill gap
  stays.

### O3, exclude the files in `.golangci.yml`

* Bad, because it is a workaround, and it hides future findings in the files most likely to differ from tested
  behaviour.

### O4, leave them

* Bad, because R6, R8 and R26 stay wrong on Windows, and nothing stops more findings from accumulating.

## More Information

* Found in 0026-PLAN-run-the-windows-service-as-the-logged-in-user.md, Phase 5b, pass 1, under "Not done".
* The cleanup's rule for which processes may be ended is from
  0016-MADR-stop-the-pid-file-cleanup-signalling-a-live-store-holder.md, and is unchanged here. The rule that tests may
  end only their own children is from 0010-MADR-make-tests-unable-to-signal-real-processes.md. R8's test signals
  nothing. R19, R20 and R22's tests act only on children the test starts.
* Implementation: 0029-PLAN-clear-the-windows-only-lint-findings-and-lint-every-release-target.md.
