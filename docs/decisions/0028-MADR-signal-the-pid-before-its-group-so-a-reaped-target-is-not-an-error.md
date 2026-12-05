---
status: accepted
date: 2026-12-04
decision-makers: repository owner
consulted: "this repository at 6f5b605, read 2026-12-04; CI run 47423105043 (macOS job, first attempt); local reproduction on the macOS host, 2026-12-04"
informed: "maintainers of internal/proctable and internal/client's reaper and enforcer"
---

# Signal the pid before its group, so a reaped target is not reported as an error

## Context and Problem Statement

`TestOSTableEscalationKillsTermIgnoringChild` failed once on the macOS CI runner (run 47423105043, commit
`ec3a7f1`) with:

```text
table_test.go:236: Escalate = false, no such process; want true, nil
```

A re-run passed. The owner asked for it fixed before v1.5.1 is tagged. The cause is not the test's timing. It is a
race in production code that the test exposes.

### Facts

* **F1.** `signalGroupAndPID` (`internal/proctable/signal_unix.go:21-22`) sends the signal to the group first, ignoring
  the result, then to the pid, and returns the pid call's result:

  ```go
  _ = syscall.Kill(-pid, sig) //nolint:errcheck // best-effort group signal
  return syscall.Kill(pid, sig)
  ```

* **F2.** For `SIGKILL`, the group call kills the target, because the target leads that group. If the target's parent
  reaps it before the second call, that call answers `ESRCH` ("no such process"). `osProcessTable.Signal` returns that
  error, and `client.Escalate` (`internal/client/escalate.go:28`) returns `(false, err)` for a kill that succeeded.
* **F3.** In the test, the parent is the test process: `startHelper` starts `cmd.Wait()` in a goroutine at once
  (`internal/proctable/table_test.go:108`), so the child is reaped as soon as it dies. The `SIGTERM` step cannot hit
  this, because the helper ignores `SIGTERM`.
* **F4.** Reproduced on the macOS host at `6f5b605`. At rest, 25 of 25 runs passed. With 16 concurrent copies of the
  test binary and 12 busy CPU loops, 1 of 96 runs failed with the exact CI message.
* **F5.** Mechanism confirmed on a scratch export of `6f5b605`, never the work tree: with a 50 ms sleep inserted
  between the two calls, the test failed 5 of 5 times with the exact CI message. With the calls reversed (pid first,
  then group) and the same 50 ms sleep, the whole `internal/proctable` package passed 5 of 5 times. The reversed calls
  without the sleep passed 192 of 192 runs under the same load as F4. `internal/testsafety` and `internal/client` pass
  on the reversed copy.
* **F6.** Production has the same race. The enforcer (`harvestProcess`) and the orphan reaper (`reapAsync`) in
  `internal/client/process_reaper.go` call `Escalate` on processes whose parent may be alive and waiting, such as
  another orchestrator's sub-server. When the race hits, the harvest logs a debug "harvest signal failed" and drops
  its "SIGTERM ignored, escalated to SIGKILL" warning, and the reaper logs a debug "orphan kill failed", although the
  process was killed. Nothing is left running; the report is wrong.
* **F7.** POSIX keeps a process group while any member remains, and a pid that is still a process group ID is not
  reused. So `kill(-pid)` succeeding means a group led by this pid still had a member.
* **F8.** Windows uses `signal_windows.go`, which is unchanged here, and the test skips on Windows.

## Decision Drivers

* The result must say what happened: a target the signal ended is not an error.
* Fix the cause, not the test: loosening the test's assertion would hide F6.
* Keep `internal/proctable`'s safety rules (0010-MADR-make-tests-unable-to-signal-real-processes.md) intact: no new
  test reference to `signalGroupAndPID`, no new package-level function variable.
* Small enough to land before v1.5.1.

## Considered Options

* **O1.** Signal the pid first and return its result; then signal the group, best effort.
* **O2.** Keep the order; when the group call succeeded and the pid call answers `ESRCH`, return success.
* **O3.** Teach `client.Escalate` to treat "no such process" from the kill step as killed.
* **O4.** Accept "no such process" in the test.

## Decision Outcome

Chosen option: "O1", because it removes the race at its source with a two-line reorder: the call whose result is
returned is made while the target is verifiably alive (`same(p)` was checked just before), and the call whose result
is ignored is the one that can meet a reaped target. It also narrows the pid-reuse window (R8).

### State table

| # | Input or state | Status | Outcome | Pinned by |
| :--- | :--- | :--- | :--- | :--- |
| R1 | `SIGKILL`; the target is reaped right after it dies (its parent waits on it) | decided | `Signal` returns nil; `Escalate` returns `(true, nil)` | `TestOSTableEscalationKillsTermIgnoringChild`, with the plant and the control above |
| R2 | `SIGTERM`; the target exits on it and is reaped at once | decided | `Signal` returns nil (the pid call is made first, while it is alive) | by reading; the same ordering as R1 |
| R3 | The target ends on its own between `same(p)` and the pid call | out of scope | `ESRCH` returned, as today: it is a true "already gone" | unchanged behaviour |
| R4 | The target leads no group | decided | the pid call decides the result; the group call's `ESRCH` is ignored, as today | by reading |
| R5 | The group has other members when the leader dies | decided | they still receive the signal from the group call (F7) | by reading; no test exercises group members today (follow-up) |
| R6 | Windows | out of scope | `signal_windows.go` unchanged; the test skips there (F8) | CI's Windows job stays green |
| R7 | Linux | decided | the same file builds for Linux (`!windows`); same outcome as R1 | CI's Linux job |
| R8 | The pid is reaped and reused between the two calls | decided | the ignored group call can reach a newcomer only if it also leads a group with that id; the returned pid call can no longer reach one | by reading |
| R9 | The test-safety guard over `internal/proctable` | decided | passes: the change adds no reference or variable the guard forbids | `go test ./internal/testsafety` |

## Consequences

* Good, because `Escalate` reports `killed = true` for a kill that worked, in tests and in production (F6).
* Good, because no new error mapping or errno knowledge is added anywhere.
* Neutral, because other members of the target's group now receive the signal microseconds after the leader rather
  than before; the group still exists while they do (F7), so they still receive it.
* Bad, because a direct-call `ESRCH` still surfaces when the target ends on its own between `same(p)` and the signal.
  That is a true "already gone", unchanged from today (R3).

## Confirmation

* A plant restores the old order with a 50 ms sleep between the calls; `TestOSTableEscalationKillsTermIgnoringChild`
  must fail on it.
* A control keeps the new order with the same sleep; the package must pass.
* The macOS host passes the escalation test under the F4 load with no failures; CI passes on Linux, macOS and Windows.

## Pros and Cons of the Options

### O1, pid first

* Good, because the returned result comes from a call made while the target was verified alive.
* Good, because two lines move and nothing is added.
* Neutral, because group members are signalled a moment after the leader.

### O2, map `ESRCH` after a successful group call

* Good, because the order stays the same.
* Bad, because it adds a branch on an errno to code that today has none, and the window for the pid call reaching a
  reused pid (R8) stays as wide as now.

### O3, handle it in `Escalate`

* Bad, because `ProcessTable` is platform-neutral; `Escalate` would have to know a unix errno.
* Bad, because it would also turn a true R3 "already gone" into "killed".

### O4, loosen the test

* Bad, because it is a workaround: the test is right and production has the same wrong report (F6).

## More Information

* Found in 0027-PLAN-make-the-installers-honour-the-canonical-release-contract.md (Phase 5 CI record), recorded
  there as a follow-up.
* The process table and its test-safety rules are from
  0010-MADR-make-tests-unable-to-signal-real-processes.md. That record is implemented; this one changes one of its
  functions, so it gets its own number rather than a new phase there.
* Implementation: 0028-PLAN-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md.
