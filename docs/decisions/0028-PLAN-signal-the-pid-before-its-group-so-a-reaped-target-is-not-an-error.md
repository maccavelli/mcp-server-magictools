---
status: implemented
date: 2026-12-04
associated-madr: "0028-MADR-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md"
---

# Implement: signal the pid before its group

Associated MADR:
[0028-MADR-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md](0028-MADR-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md)

## Goal

`signalGroupAndPID` returns the result of a call made while the target is alive, so `Escalate` reports a kill that
worked as `killed = true`, and `TestOSTableEscalationKillsTermIgnoringChild` stops failing under load. Land it before
the owner tags v1.5.1.

## Scope

In scope:

* `internal/proctable/signal_unix.go`: reverse the two `syscall.Kill` calls (MADR O1) and update the comment.
* `scripts/plants/0028-phase-1.json`: the plant (old order plus a 50 ms sleep) and its control.
* `scripts/stress_go_test.py`: the load driver used for F4, committed so the before-and-after runs can be repeated.
* Records: this pair, the `docs/README.md` rows, and a pointer from the 0027 PLAN's follow-up note to this pair.

Out of scope: `signal_windows.go`; `client.Escalate`; a test of other group members (MADR R5, a follow-up); R3.

## Grounding Reference

The MADR's facts were read at `6f5b605`:

* `internal/proctable/signal_unix.go:21-22`;
* `internal/proctable/table_test.go:108`, `:234-236`;
* `internal/client/escalate.go:28`;
* `internal/client/process_reaper.go` (`reapAsync`, `harvestProcess`).

## Prerequisites

* The MADR is `accepted` and this PLAN approved by the owner.
* Go 1.27.4 on the macOS host; the Linux fleet host for R7's local run; Python 3.12+ for the scripts.

## Implementation Steps

### Phase 0: re-ground

1. At HEAD, confirm `internal/proctable/signal_unix.go:21-22`, `internal/proctable/table_test.go:108` and
   `internal/client/escalate.go:28` still read as MADR F1 to F3 cite them. A difference is a deviation: stop.

### Phase 1: fix, plant, verify

1. **Plant first (red).** Write `scripts/plants/0028-phase-1.json` with one go-test case for `plant.py`:
   * `old order with a delay`: replace the reversed calls with the old order plus `time.Sleep(50 * time.Millisecond)`
     between them (and the `time` import). Test: `TestOSTableEscalationKillsTermIgnoringChild`, package
     `./internal/proctable`. It must be caught.

   Run it against HEAD's unchanged code first, by hand on a scratch export, with only the sleep inserted: the test
   must fail with `Escalate = false, no such process`. This is the red run.
2. **Fix (green).** In `signal_unix.go`, make the pid call first and keep its error; then the group call, ignored;
   return the pid call's error. Update the doc comment to say why the order matters.
3. **Control.** On a scratch export of the fixed tree, insert the same 50 ms sleep between the (new-order) calls and
   run `go test ./internal/proctable -count=5`: it must pass. This shows the fix holds for any gap, not by luck.
4. **Plant run.** `python3 scripts/plant.py scripts/plants/0028-phase-1.json` on the macOS host: the plant is caught.
5. **Load run.** Commit `scripts/stress_go_test.py` (arguments: package, test regex, copies, count, busy loops; it
   builds the test binary, runs the copies concurrently, prints `ok`/`FAIL` lines and a total, and exits 1 on any
   failure). Run it at 16 copies by 12 counts with 12 busy loops on the macOS host: 192 of 192 must pass.
6. **Checks.** `gofmt -l` and `golangci-lint run` over `./internal/proctable/...` for darwin and linux;
   `go test ./internal/proctable ./internal/testsafety ./internal/client` on the macOS host and, through
   `run-on-host --need linux`, on Linux; `ruff check scripts/stress_go_test.py`; `make check-records`;
   `make markdownlint`.
7. Record the outputs in the execution record below, set this PLAN to `complete` and the MADR to `accepted` (if the
   owner accepted it), update the `docs/README.md` rows, commit with `git commit --no-edit`, and push (session
   authorisation). Watch CI to a result.

Exit criterion: no blocker; R1, R7 and R9 tested; the plant caught; the control passed; the load run clean; CI green on
all three operating systems.

## Verification

| Row | Check |
| :--- | :--- |
| R1 | the escalation test passes; the plant (old order with a delay) fails it; the control (new order with a delay) passes; the load run is clean |
| R7 | CI's Linux job and the Linux host run of `internal/proctable` |
| R9 | `go test ./internal/testsafety` passes |
| R2, R4, R5, R8 | by reading, as the MADR records |
| R6 | CI's Windows job stays green |

## Rollback

Rollout: one commit on `main`, then CI. v1.5.1, tagged by the owner, carries it together with 0027.

Rollback: revert the commit. The old order returns, and with it the rare false "no such process" result; nothing
else depends on the order.

## Completion Criteria

* R1, R7 and R9 pass as the Verification table says; the plant is caught and the control passes.
* The load run is clean on the macOS host.
* CI is green on Linux, macOS and Windows for the commit.
* `make check-records` and `make markdownlint` pass.

## Execution Record

### Approval (2026-12-04)

The owner accepted the MADR and approved this PLAN: "accepted and approved. proceed."

### Phase 0, pass 1 (2026-12-04)

HEAD was `6f5b605`, the commit the MADR's facts were read at. `signal_unix.go:21-22`, `table_test.go:108` and
`escalate.go:28` read as cited. No deviation.

### Phase 1, pass 1 (2026-12-04)

**Red.** A scratch export of `6f5b605`, with only a 50 ms sleep inserted between the two `syscall.Kill` calls,
failed 3 of 3 runs of `go test ./internal/proctable -run TestOSTableEscalationKillsTermIgnoringChild -count=3`:

```text
    table_test.go:236: Escalate = false, no such process; want true, nil
FAIL    github.com/maccavelli/mcp-server-magictools/internal/proctable    7.422s
```

**Fix.** `signalGroupAndPID` now signals pid first and keeps that error, then signals the group, best effort, and
returns the pid call's error. The doc comment says why and cites the MADR.

**Plant** (`python3 scripts/plant.py scripts/plants/0028-phase-1.json`, macOS host):

```text
CAUGHT old order (group first) with a 50 ms gap: table_test.go:236: Escalate = false, no such process; want true, nil
1/1 plants caught
```

**Control.** A scratch export of the fixed tree with the same 50 ms sleep after the pid call:
`go test ./internal/proctable -count=5` gave `ok ... 15.359s`.

**Load driver seen to fail.** `scripts/stress_go_test.py` run from the red scratch export (`--copies 2 --count 2`)
exited 1, printing a `FAIL copy N` line with the test's message for each of the 4 runs and
`runs=4 passed=0 failed=4 busy=0`. Its first version printed each message beside the following failure (in `-v`
output Go prints a test's messages before its result line); it was corrected and re-run before this result.

**Load run** on the fixed tree, macOS host (`--copies 16 --count 12 --busy 12`): exit 0,
`runs=192 passed=192 failed=0 busy=12`. At `6f5b605` the same kind of load gave 1 failure in 96 runs (MADR F4).

**Checks.**

* `gofmt -l internal/proctable`: no output.
* `golangci-lint run ./internal/proctable/...`: `0 issues.` for darwin, and for linux (`GOOS=linux CGO_ENABLED=0`).
* `ruff check scripts/stress_go_test.py`: first `EXE001` (shebang without the executable bit); the file was made
  executable, like the other runnable scripts, then `All checks passed!`.
* `go test ./internal/proctable ./internal/testsafety ./internal/client -count=1`: `ok` for all three on the macOS
  host, and on the Linux fleet host through `run-on-host --need linux`.
* `make check-records` and `make markdownlint`: pass.

Rows: R1 (escalation test, plant, control, load run), R7 (Linux host run) and R9 (`internal/testsafety`) tested. R2,
R4, R5 and R8 by reading, as the MADR records. R6 and the CI result are recorded below once CI finishes.

**CI** (run 47453332903, commit `78f4cd4`): conclusion `success`. `Go (darwin/arm64)`, `Go (linux/amd64; build on
tag)` and `Go (windows/amd64)` passed (R6, R7). Smoke, the installer check and both publish jobs were skipped, as
they run only on a tag. Every completion criterion is met; this PLAN is implemented.
