---
status: accepted
date: 2026-12-22
decision-makers: repository owner
consulted: "0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md and the failed-job log of CI run 49569239014 it diagnoses (kept in the session's scratch space, not committed); `.github/workflows/ci.yml`, `scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py`, `scripts/go_pin_check.py` and `scripts/plant.py` at HEAD `ff49ad7`; pass 6 of 0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md (rows CC1 to CC20, accepted and committed at `ff49ad7`) and Phase 15 of its PLAN (approved, not built); magic-cli-remote `0143-MADR-ci-retries-once-and-records-every-retry.md` and `0143-PLAN-ci-retries-once-and-records-every-retry.md` with its `scripts/ci-flake-*.sh`; read-only `gh api` reads of CI runs 49569239014 and 49620625012, of the CI run list and of the Windows job's log, and `gh run rerun --help` (gh 2.106.0); all on 2026-12-15. Nothing was written, dispatched or re-run."
informed: "the owner; the fleet coordinator; the stream that owns record 0045; the fleet Go pin-move stream (row X3)"
---

# Re-run the Windows Go test job once when, and only when, it died of the Go runtime's stack-bottom fatal

## Context and Problem Statement

CI run 49569239014 on `dcf4d44` failed in "Go (windows/amd64)", step "Test". Two packages, `internal/db` and
`internal/handler`, died with `fatal error: exception dispatched below goroutine stack bottom`. The next two runs passed
on unchanged Go code.
[0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md](../reports/0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md)
diagnoses it as the open Go runtime bug golang/go#81238. Its 1.27 backport issue, golang/go#82978, is milestoned for
Go1.27.6, and the fix, CL 828724, is not merged. GitHub's Windows runner pool mixes hosts, and only hosts with AMX write
an exception frame large enough to overflow (report, section 3).

The owner, 2026-12-15, chose among the options on the Windows crash "CI retry on this exact signature", and separately
a fleet-wide Go pin move to the fix, which is not this record's. The option as it was put to the owner, verbatim:

> A small record per repo (or a shared pattern): log the runner CPU and retry a Windows test job once only when every
> failing package died with 'exception dispatched below goroutine stack bottom'. Stops false-red CI until the fix ships;
> never masks other failures.

The question: how does CI recognise that signature exactly, retry once, record the retry and the runner's CPU, and
stop doing so when the fixed Go ships, without masking any other failure?

**Facts, read or observed at HEAD `ff49ad7` on 2026-12-15.** Only read-only commands were run.

- **F1, the job [read].** `go-native` (`ci.yml:257-325`) is one matrix of two legs, darwin/arm64 on `macos-15` and
  windows/amd64 on `windows-2025` (`:263-264`), with `defaults: run: shell: ${{ matrix.shell }}`, `bash` on both
  (`:269-271`). Its "Test" step is shared by both legs and runs `go test ./...` (`:288-289`); "Test (fleet)" runs the
  same command in `fleet/` (`:303-307`). Steps that differ by OS already use a step-level `if: runner.os == 'Windows'`
  or `!= 'Windows'` (`:309-325`). Windows steps call the interpreter `python`, Linux and macOS steps `python3` (`:311`,
  `:315`). The `go` job starts at `:27` and checks out at `:34-37`; "Workflow contract" and "Fleet boundary check" are
  `:156-166`. `installer-check` leaves macOS out because "its runners are often unavailable" (`:479`).
- **F2, the failure's shape [read, the saved export].** The saved log is a `gh run view --log` export: every line
  carries two tab-separated leading columns (the job name and `UNKNOWN STEP`), then an ISO-8601 timestamp and one space;
  the first line's text starts with a byte-order mark; and the export writes the escape byte (0x1B) as the two
  characters `^[`, on three lines (the echoes of "Build", "Vet" and "Test"). The Test step's section starts at
  `##[group]Run go test ./...` (export line 219). `go test` prints each package's output as one contiguous block ending in
  its summary line (`ok`, `FAIL`, `?`): the db block ends `FAIL\t.../internal/db\t18.947s` (line 561) and the handler
  block `FAIL\t.../internal/handler\t3.716s` (line 679), with 24 `ok` or `?` lines around them, then a lone `FAIL` (line
  697), `##[error]Process completed with exit code 1.` (line 698) and `Post job cleanup.` (line 699). Each failing block
  holds the primary line `fatal error: exception dispatched below goroutine stack bottom` (lines 502, 620), then
  `fatal error: unsafe.Slice: len out of range`, `panic during panic` and `stack trace unavailable`. No line in the step
  matches `--- FAIL:`. The runner prepended `##[error]` to one ordinary log line of the handler block that setup-go's
  problem matcher took for a compiler message (line 596, `test.go:1:1: expected 'package'`).
- **F3, the same runner would very likely fail again [inferred from the report's numbers].** Both crashes are on
  goroutines with 8 KiB stacks, and the frame Windows wrote reached 5,032 and 5,672 bytes below the stack's low bound
  (report, 1.1). An AMX host writes a frame of about 11.7 KiB (report, section 3), larger than an 8 KiB stack can hold.
  The tests that fault do so on purpose on every run, from shallow frames of a fresh test goroutine
  (`store_close_recover_test.go:396-431`, `list_tools_characterization_test.go:517-566`). Upstream reports that the
  stock runtime "failed every run of a fault-heavy workload" on AMX runners (report, section 3). So a second
  `go test` on the same AMX runner meets the same overflow, almost surely. A hosted job runs on a fresh virtual machine,
  so a re-run of the job draws a host from the pool again; the report's run history (one failure, two passes) fits a
  pool where AMX hosts are a minority. Not measured: the share of AMX hosts in the pool.
- **F4, the contract [read].** `scripts/ci_contract_check.py` reads `ci.yml` only (`:52-53`). Its `fleet-native` case
  places the fleet steps after the step named "Test" (`:485-488`). `ci_contract_check_test.py:148` uses the step's two
  lines, `- name: Test` and `run: go test ./...` at their indentation and adjacent, as an anchor, so any edit between
  those two lines breaks 0048's fleet-leg harness. Pass 6 of 0045 is accepted and committed at `ff49ad7` (rows CC1 to
  CC20); its Phase 15 is approved and not built. Once built, it allows a step-level `if:` on four named (job, step,
  value) triples only (CC3) and a step-level `shell:` on two (CC5), refuses `continue-on-error:` (CC1, CC2) and a
  job-level `if:` outside T1 and T2 (CC4), refuses layouts its line reader cannot see (CC9, CC17 to CC20), puts its
  checker plants in `scripts/plants/0045-ci-contract.json` (CC12), leaves `ci.yml` unedited (CC13), and still reads
  `ci.yml` only (CC15 (3)). No case of pass 6 reads a second workflow file.
- **F5, the pin check [read].** `go_pin_check.py`'s `stray-version` case fails any file outside `docs/decisions/` and
  `docs/reports/` that names a Go version other than the pin, matching `go ?1.2[67].N`, case-insensitive (`:46`,
  `:226-238`). Its default mode is run by path in a pin record's PLAN and is never wired into CI (`:9-12`). Its
  `ci-go-source` case reads every workflow file and fails a `go-version:` line, any `GOTOOLCHAIN`, or a setup-go count
  other than four (`:241-267`).
- **F6, `plant.py` [read].** A case is a file, an anchor that occurs once, its replacement, a command and the test name
  whose `FAIL <test>` line must appear (`:20-41`, `:164-191`; `scripts/plants/0042-phase-1.json` is the form).
- **F7, the fleet module [read].** `git grep -c "recover()" -- fleet` finds none: no fleet test recovers a deliberate
  fault, so a hardware exception in a fleet test is an unrecovered fault, a real failure on any host.
- **F8, the precedent [read].** magic-cli-remote 0143 retries a whole failed test step once, in place, through the
  third-party action `nick-fields/retry` (`max_attempts: 2`, `retry_on: error` so that a timeout is never retried),
  marks each retry with a warning annotation and a step summary, and appends a row per retry to a committed ledger by a
  separate workflow holding `contents: write`. Its 2026-09-07 deviation records that a `workflow_run` fork guard must
  test `head_repository`, not `repository`.
- **F9, the run's jobs and a re-run of a never-started leg [observed, read-only `gh api`].** Run 49569239014: event
  `push`, `head_branch` `main`, conclusion `failure`, `run_attempt` 1, `head_repository` equal to the repository.
  Its jobs: "Go (windows/amd64)" `failure`, whose only failed step is "Test"; "Go (darwin/arm64)" `cancelled` with an
  empty `steps` list and an empty `runner_name`, from 14:56:32 to 15:11:34; the `go` and `race` jobs `success`; `smoke`,
  `release`, `installer-check` and `publish` `skipped`. Run 49620625012 (on `c3bb6b2`): in attempt 1 the darwin leg was
  `cancelled` the same way (no steps, no runner, 18:54:29 to 19:09:30) and every other job `success` or `skipped`, and
  the run's conclusion is `failure`. Its attempt 2 re-ran the darwin leg (a new job id, again no steps and no runner,
  19:25:03 to 19:40:04) and the three jobs that need it, and carried every other job over with its attempt-1 times.
  Inferred: a re-run of failed jobs brings a never-started cancelled leg back. Which re-run the owner used for
  attempt 2 is not recorded, so Phase 0 confirms it.
- **F10, run 49569239014 is superseded [observed, read-only `gh api`].** The CI runs of `main` for event `push`, newest
  first, are 49620625012, 49608319021, 49578039826, then 49569239014.
- **F11, `gh` [probed, gh 2.106.0 on this macOS machine].** `gh api repos/<owner>/mcp-server-magictools/actions/jobs/152629907657/logs`
  (the Windows job of run 49569239014) exits 1 with
  `the response contains terminal escape sequences; pass --allow-escape-sequences to output it anyway`. With `--allow-escape-sequences` it prints the log: no leading columns,
  the first line a byte-order mark and a timestamp. `gh run rerun --help`: `--failed` "Rerun only failed jobs,
  including dependencies"; `-j, --job` re-runs one job by its database id; `-R, --repo` selects the repository. The help
  does not say whether a cancelled job counts as failed.
- **F12, CI's concurrency [read].** `ci.yml:13-15`: `group: ci-${{ github.workflow }}-${{ github.ref }}`,
  `cancel-in-progress: ${{ github.ref_type != 'tag' }}`. A new run on a branch or pull request cancels the run in
  progress on that ref. Not verified: whether a re-run attempt of an older run joins the group and cancels a newer one.

## Decision Drivers

- The owner's ruling (O1): retry once, only on the exact signature, log the runner CPU, never mask another failure.
- The owner's rulings of 2026-12-15 on rows M1, D8 and K3.
- A retry must have a real chance to pass: one that repeats the failure costs minutes and stops no false red (F3).
- Fail closed: any doubt in reading the failure means no retry.
- A retry must never cancel or stand in for a newer CI run (F12).
- Python 3.12 standard library only, `subprocess` from argument lists; no shell logic; no new third-party action.
- Contract-pinned, and consistent with 0045's pass 6 and 0048's fleet legs (F4).
- Temporary by construction: it ends when the Go pin reaches the fixed release, and a test says so (X1, X2).
- A check is unused until it has been seen to fail on a planted fault.

## Considered Options

- **A. Re-run the failed Windows job once, on a fresh runner, after the CI run completes.** A small workflow on
  `workflow_run` of CI fetches the failed job's log with `gh`, classifies it with a committed Python helper, and, on the
  exact signature, re-runs the run's failed jobs with `gh run rerun --failed`. CI logs the runner CPU in a Windows-only
  step.
- **B. Retry `go test ./...` once inside the Windows Test step.** The step runs the helper, which runs `go test ./...`,
  tees its output to a file, classifies it, and on the exact signature runs it once more on the same runner.
- **C. 0143's mechanism: `nick-fields/retry` around the Test step, the helper choosing the exit code it retries on.**
- **D. No automatic retry: classify and annotate.** The Windows Test step names the signature and the CPU in an error
  annotation and stays red; the owner re-runs the job by hand.

## Decision Outcome

Chosen option: **"A. Re-run the failed Windows job once, on a fresh runner"**, ruled by the owner on 2026-12-15 (row
M1), because it is the only option whose retry draws a new host (F3), while keeping the classifier, the CPU log, the
once-only guard and the removal trigger that every option shares. B and C retry on the runner that just failed, which on
an AMX host is inferred to fail again; D stops no false red, which is the ruling's purpose.

The owner accepted this record on 2026-12-15 ("Accept; I commit (Recommended)"). Every row is decided or out of scope,
T7 included (how the live re-run is proven now that run 49569239014 is superseded, F10).

### Owner rulings, 2026-12-15

- **M1**, the owner, 2026-12-15: "Re-run workflow (Recommended)".
- **D8**, the owner, 2026-12-15: "Accept never-started legs (Recommended)".
- **K3**, the owner, 2026-12-15: "After Phase 15 (Recommended)".
- **T7**, the owner, 2026-12-15: "Throwaway branch (Recommended)".
- **Acceptance**, the owner, 2026-12-15: "Accept; I commit (Recommended)".

Each is a decided row below, with its test and its plant.

### State table

| ID | Condition | Outcome | Check or test |
| :--- | :--- | :--- | :--- |
| O1 | the owner's ruling, 2026-12-15 | decided, verbatim in the Context: "CI retry on this exact signature". The fleet-wide Go pin move the owner chose with it is not this record's; it is this record's removal trigger (X1) | rows D1 to X3 |
| M1 | where the retry runs | decided, the owner, 2026-12-15: "Re-run workflow (Recommended)", the draft's option (1). A workflow `.github/workflows/windows-runtime-fatal-rerun.yml` on `workflow_run` of CI, `completed`, plus `workflow_dispatch` with a `run_id` input; permissions `actions: write`, `contents: read`; one job on `ubuntu-24.04`, fork-guarded (R6), that checks out the default branch and runs `python3 scripts/windows_runtime_fatal.py rerun`, which re-runs the run's failed jobs once (R3). Costs: (a) a second workflow file holding `actions: write` on a public repository, about 45 lines, pinned whole (K2, K2a); (b) the first attempt stays red in the run's history and its failure notification still goes out; (c) the re-run costs one Windows job, about 5 to 8 minutes, plus every never-started leg D8 lets it bring back: a darwin leg that again finds no runner waits about 15 minutes and is cancelled (F9), and the run stays red; (d) the concurrency risk: a re-run of a run that a newer push has superseded could, through `ci.yml:13-15`, cancel the newer run and leave the branch head with no CI result (F12); R11 refuses such a re-run, leaving a window of seconds between its read and the re-run call; (e) the log read depends on `gh`'s `--allow-escape-sequences` (F11, D6). Options (2), retry in the Test step, and (3), annotate only, were not chosen; Pros and Cons keeps B and D | `rerun-workflow-pinned` `ok` on the tree; `rerun-once`. Plant: K2a's copy with `workflow_run` removed from `on:` FAILs `rerun-workflow-pinned` |
| D1 | the signature | decided: the failed attempt's Test section (D7) qualifies only when all hold: (a) at least one package summary `FAIL\t<package>\t<seconds>s`; (b) every such package's block (D2) contains the line `fatal error: exception dispatched below goroutine stack bottom`, matched whole on D7's stage-2 form; (c) no line of the section matches `^\s*--- FAIL:\s` on its stage-2 form (D3); (d) none of D5's shapes appears; (e) the section's last two lines on D7's stage-1 form, that is with the timestamp dropped and any `##[error]` prefix kept, are exactly `FAIL` and `##[error]Process completed with exit code 1.` (export lines 697 and 698). Anything else is `verdict no-retry: <reason>` | fixture cases `real-two-packages` (retry), `clean` (no-retry: no failing package), `ordinary`, `mixed`, `partial`, `one-of-two`, and D5's cases (each no-retry with its reason) |
| D2 | which lines belong to a package | decided: a package's block is every line after the previous summary line (`ok  \t`, `FAIL\t`, `?   \t`, or `FAIL\t<package> [build failed]` / `[setup failed]`) up to and including its own; the first block starts at the section's first line. This is `go test`'s own grouping in package-list mode without `-v` (F2). A line the helper cannot attribute is not evidence of the signature | `one-of-two` (the primary line only in the first failing block; the second fails with no fatal: no-retry); `attribution` (the primary line printed by a passing package's block, the next package failing ordinarily: no-retry). Plant (13): `ok` and `?` lines no longer end a block, `attribution` FAILs |
| D3 | a mixed failure: a runtime fatal and an ordinary test failure | decided: never retried. A `--- FAIL:` line anywhere in the section, in a fatal block or any other, is a no-retry, so a test that failed before the binary died, or a test that merely logs the fatal text and fails, is never retried | `mixed` (the real log plus a third package with `--- FAIL: TestX (0.00s)`); `fail-in-fatal-block` (a `--- FAIL:` line inside a fatal block). Plant (1) |
| D4 | a partial signature | decided: only the primary line counts. A block with `fatal error: unsafe.Slice: len out of range`, `stack trace unavailable` or any other `fatal error:` line but without the primary line is not the signature | `partial` (the real log with the primary line removed from one block: no-retry); `other-fatal` (`fatal error: concurrent map writes`: no-retry). Plant (3) |
| D5 | other failure shapes | decided: no retry on `[build failed]` or `[setup failed]`, on `panic: test timed out after`, on a `FAIL` package block without the primary line (a `TestMain` exit, a panic), on an exit code other than 1, on a section with no package summary line, or on a section that does not end as D1 (e) says (a truncated log) | `build-failed`, `setup-failed`, `timeout`, `testmain-exit`, `exit-2`, `truncated`. Plant (8) |
| D6 | how the failed log is captured | decided: after the fact, by the helper through `gh api repos/<repo>/actions/jobs/<job_id>/logs --allow-escape-sequences`, the job's full log as GitHub stores it. The flag is required: without it gh 2.106.0 refuses a log that holds an escape byte (F11), and every step echo holds one, so R7 would turn every Windows failure into a FAIL. Phase 0 confirms that the `gh` of the `ubuntu-24.04` image accepts the flag; if it does not, the refusal is R7's FAIL, never a retry. No tee and no artifact in CI | `gh` faked through a `GH_BIN` override that serves fixture files, as `go_pin_check.py`'s `GO_BIN` does; `log-escape-flag` (the fake refuses, with F11's message and exit 1, a log request without the flag whose body holds an escape byte). Plant (19): the flag dropped, `log-escape-flag` FAILs |
| D7 | the log's format | decided, in two stages. **Stage 1, every line:** decoded as UTF-8 with replacement, never failing on a byte; a byte-order mark at the start of the log dropped; the leading `YYYY-MM-DDTHH:MM:SS.fffffffZ` timestamp and the one space after it dropped. **The section, on stage-1 lines:** from the line exactly `##[group]Run go test ./...` to the line before the first later line that starts `##[group]Run` or is exactly `Post job cleanup.`, or to the end of the log; no such start line, or two ("Test (fleet)" has the same header, `ci.yml:303-307`, and runs only after "Test" passed), is `verdict no-retry: test section not found`. No line outside the section is read. **Stage 2, for D1 (a) to (d) and D2 to D5:** every section line but the last loses one leading `##[error]` or `##[warning]` (a problem matcher's, export line 596). So D1 (e) matches the runner's exit line with its `##[error]` prefix, and every other match sees a matcher-prefixed line without it | `real-two-packages` (its line-596 and line-698 forms); `no-section`; `two-sections`; `invalid-utf8` (a stray byte in an `ok` block: still classified); `bom` (the real fixture with a byte-order mark prepended: retry); `outside-section` (the real fixture with a `--- FAIL: TestOutside (0.00s)` line in a `##[group]Run go vet ./...` section before it and another after `Post job cleanup.`: retry). Plant (14): the section cut removed, `outside-section` FAILs |
| D8 | the rest of the run | decided, the owner, 2026-12-15: "Accept never-started legs (Recommended)". The run's attempt 1 qualifies only when its conclusion is `failure`; exactly one job concluded `failure`, it is named `Go (windows/amd64)`, and in it exactly one step concluded `failure`, named `Test`; and every other job concluded `success` or `skipped`, or is a never-started leg: conclusion `cancelled`, an empty `steps` list and an empty or null `runner_name`, meaning no runner was assigned (run 49569239014's darwin leg, F9; `ci.yml:479`). A job `cancelled` with any step listed (cancelled mid-step, or stopped by `timeout-minutes`) never qualifies: `verdict no-retry: <job> was cancelled after it started`. A failure in "Build", "Vet", "Test (fleet)" or any installer step, or a second failed job, is a no-retry, so the re-run can never turn another job's red green. Re-run with `--failed` (R3), the never-started legs come back with the Windows job | API fixtures: `darwin-never-started` (run 49569239014's own jobs list: retry), `darwin-cancelled-mid-step` (the same with the darwin leg `cancelled` after "Set up job" `success` and "Test" `cancelled`: no-retry), `other-job-failed`, `build-step-failed`, `fleet-test-failed`, `job-cancelled`, `run-not-failure`. Plants: (16) the never-started allowance removed, `darwin-never-started` FAILs; (17) the never-started test reduced to the conclusion alone, `darwin-cancelled-mid-step` FAILs; (5); (6) |
| R1 | exactly once | decided: the workflow's job runs only for attempt 1 on `workflow_run` (its `if:`, K2), and the helper reads the run's current `run_attempt` from the API immediately before the re-run call, beside R11, and re-runs only when it is 1; otherwise `action none: attempt <n>, not 1`. The re-run creates attempt 2, whose completion triggers the workflow again and is skipped by both guards, whatever its result. A `workflow_dispatch` passes the job's `if:`, so the helper's read is its guard | `attempt-two-refused`; `rerun-once` (a qualifying, newest, attempt-1 run: the fake `gh` records exactly one `run rerun` call, and none for its attempt 2); K2's plant on the `if:`. Plants (2), (22) |
| R2 | the re-run dies of the same fatal, or fails otherwise | decided: the run stays red. No third attempt; the owner may re-run by hand | covered by R1's cases |
| R3 | what is re-run | decided, under D8's ruling: `gh run rerun <run_id> --failed --repo <GITHUB_REPOSITORY>`, which re-runs the run's failed jobs with the jobs that need them (`release` and `installer-check`, and on a tag `publish`) at the run's commit. Under D8 those are the Windows job and any never-started leg; F9 shows a re-run that brought a never-started leg back with its dependents and carried the other jobs over. Phase 0 confirms from GitHub's documentation that a failed-jobs re-run includes a job concluded `cancelled`; if it does not, Phase 0 stops (a deviation, the owner first), because a darwin leg left cancelled keeps `release` skipped and the run red. The helper passes only the run id it validated (R5) and the repository from `GITHUB_REPOSITORY`, matched against `^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`; never text from a log | `rerun-argv` (the recorded argv is exactly `run rerun <run_id> --failed --repo <repo>`). Plant (20): `--failed` replaced by `--job <job_id>`, `rerun-argv` FAILs |
| R4 | the helper | decided: `scripts/windows_runtime_fatal.py`, Python 3.12 standard library, `subprocess` from argument lists, three subcommands: `cpu` (C1), `classify --log FILE [--jobs FILE]` (offline, prints the verdict), `rerun [--dry-run]` (reads `RUN_ID`, `GITHUB_REPOSITORY`, `GH_TOKEN` from the environment). Output `ok <step>`, `note <step>: <text>` or `FAIL <step>: <why>`; then the verdict line, `verdict retry` or `verdict no-retry: <reason>`, from R6, R10, D1 to D8; then, for `rerun`, the action line, `action rerun` or `action none: <reason>`, from R1 and R11 in that order and then `--dry-run` (`action none: dry run`). A `--dry-run` reads what a real run reads, R1's and R11's included, and never calls `run rerun`. Exit 0 when it ran to a verdict and, for `rerun`, an action; 1 on any FAIL (an API error, a re-run that `gh` refused); 2 on bad input. It never executes text from a log | `exit-codes`; `bad-run-id` |
| R5 | inputs into the workflow | decided: the run id reaches the helper in `RUN_ID` from `${{ github.event.workflow_run.id \|\| inputs.run_id }}` in the step's `env:`; no `${{ }}` appears inside a `run:` line. The helper accepts ASCII digits only, at most 20 | `bad-run-id` (`1;rm`: exit 2, no `gh` call); K2 pins the `run:` line. Plant (11): the digits-only test widened to any non-empty value, `1;rm` accepted, `bad-run-id` FAILs |
| R6 | a run from a fork | decided: the job's `if:` requires `github.event.workflow_run.head_repository.full_name == github.repository` for the `workflow_run` event (F8's lesson: `repository` is the base for a fork's pull request), and the helper refuses a run whose `head_repository.full_name` differs from `GITHUB_REPOSITORY` | `fork-refused`; K2's plant (the guard on `repository`). Plant (7) |
| R7 | the API fails, denies permission, or has no log | decided: fail closed. Any `gh` error (a non-zero exit, whatever it prints), a 403 or 404, or an empty log prints `FAIL <step>: <why>`, re-runs nothing and exits 1, so the rerun workflow's own run is red and the CI run stays red | `api-error`, `api-403`, `log-empty`. Plant (12): a non-zero `gh` exit read as an empty answer, `api-error` FAILs |
| R8 | two triggers for one run at once | decided: the workflow sets `concurrency: group: windows-runtime-fatal-${{ github.event.workflow_run.id \|\| inputs.run_id }}`, `cancel-in-progress: false`, and R1's re-read of `run_attempt` runs immediately before the re-run; a second invocation then sees attempt 2, or `gh` refuses a run in progress (R7) | `attempt-two-refused`; K2a's plant with `concurrency` removed |
| R9 | a tag run | decided: included under the same rules, R11 with the tag name as `head_branch`. The re-run job's dependents re-run with it, and `publish` still needs every gate it needs today (0045 T2); the retried job proves the tests on another host before anything publishes | `tag-run` (an API fixture with a tag's `head_branch`, the newest run for it: verdict retry, action rerun) |
| R10 | a cancelled run, or a Windows job that hit its timeout | decided: no re-run. A cancelled run is not `failure`; a Windows job stopped by `timeout-minutes` or cancelled mid-step does not end in D8's shape | `run-not-failure`, `job-cancelled` (the Windows job `cancelled` with "Test" `cancelled`). Plant (15): the Windows job's conclusion test widened to `failure` or `cancelled`, `job-cancelled` FAILs |
| R11 | the failed run is no longer its ref's newest CI run | decided: no retry unless the run is the newest CI run for its `head_branch` and `event`. One read, `gh api "repos/<repo>/actions/workflows/<workflow_id>/runs?branch=<head_branch>&event=<event>&per_page=1"` (the workflow id from the run object), immediately before the re-run call, beside R1's; a first id other than the run's is `action none: superseded by run <id>`; an empty list or an error is R7's FAIL. Why: CI's concurrency group (F12) cancels the in-progress run of a branch or pull request when a newer one starts. Scenario: push A fails, push B starts, a re-run of A joins the group and cancels B, and the branch head has no CI result. Phase 0 confirms whether a re-run attempt joins the group; R11 stays either way, because a re-run of a superseded commit also spends a Windows job on a commit that is no longer the head. Residual: a push that lands in the seconds between R11's read and the re-run call can still be cancelled; that run's own push shows it cancelled, and it is recorded here, not tuned. Today run 49569239014 is superseded (F10) | `superseded-run` (an API fixture whose newest run differs: `verdict retry`, `action none: superseded by run <id>`, no `run rerun` call); `rerun-once` (the run is the newest: one call); T6's dry run against the real API. Plant (18): the newest-run read removed, `superseded-run` FAILs |
| C1 | the runner CPU, logged in every Windows test run | decided: a step "Runner CPU" in `go-native`, right after "Checkout", `if: runner.os == 'Windows'`, `run: python scripts/windows_runtime_fatal.py cpu`. It reads `ProcessorNameString`, `Identifier` and `VendorIdentifier` under `HKEY_LOCAL_MACHINE\HARDWARE\DESCRIPTION\System\CentralProcessor\0` with the standard library's `winreg`, and `os.cpu_count()`, and prints `note cpu: <name>; <identifier>; <vendor>; <n> logical processors` to the log and, when `GITHUB_STEP_SUMMARY` is set, to the job summary. Chosen over `wmic`, which Microsoft has deprecated (its own notice; the runner image's copy is not checked), and over PowerShell's `Get-CimInstance Win32_Processor`, which needs a second interpreter or a step-level `shell:` (CC5): the registry read is in process and in the same helper | `cpu-fake-registry` (a fake reader: the line and the summary text); on the Windows laptop, the real read prints its CPU (T5) |
| C2 | the CPU cannot be read | decided: `note cpu: unknown (<error>)` and exit 0; the step never fails the job | `cpu-unreadable` (the fake reader raises `OSError`: exit 0, `unknown`). Plant (10) |
| C3 | each retry recorded | decided: every invocation of `rerun` writes to its job summary the run id and attempt, the verdict and its reason, the action and its reason, the failing packages, the `note cpu:` line copied from the failed job's log (or `cpu: not logged`), and, on a re-run, a link to the run; a re-run also prints `::warning title=Go runtime stack-bottom fatal::re-ran the failed jobs of run <id> once (golang/go#81238)`. A no-retry verdict or a `none` action is recorded the same way, so every Windows failure's classification is on file | `summary-retry`, `summary-no-retry` (the summary file's text) |
| C4 | a ledger of retries, as 0143 keeps | out of scope: 0143's ledger measures an undiagnosed flake rate; here the cause is diagnosed (the report) and the policy ends at the pin move (X1). The rerun workflow's runs and annotations are the record, and a committed ledger would need `contents: write` and a pushing workflow | none |
| S1 | which step can be retried | decided: only `go-native`'s Windows leg, step "Test", the root module's `go test ./...` (D8) | D8's cases |
| S2 | the Linux `go` job and the darwin leg | decided: never retried for their own failure. D8 names the Windows job alone as failed; a darwin leg comes back only as a never-started leg under D8's ruling | `other-job-failed`; `darwin-only-failed` (the darwin leg failed with the signature text: no-retry); `darwin-cancelled-mid-step` |
| S3 | the race job | decided: never retried; it is Linux (`ci.yml:237-254`) and D8 refuses any run in which it failed | `race-failed` |
| S4 | `fleet/`'s Windows test step ("Test (fleet)") | out of scope: no fleet test recovers a deliberate fault (F7), so the fatal there would follow a real unrecovered fault; and wrapping it would change 0048's pinned fleet legs (F4). D8 refuses a run whose failed step is "Test (fleet)". If that step ever fails with the primary line, this record gets an amendment | `fleet-test-failed` |
| S5 | the Windows smoke and installer-check jobs, and the released binary | out of scope: neither job runs `go test`, so neither can fail in D8's shape; the released binary's exposure (report, section 6, step 2) is the Go pin move's | none |
| K1 | the contract on `ci.yml` | decided: a new case `windows-cpu-step` in `ci_contract_check.py`: `go-native` has exactly one step named "Runner CPU", before "Test", whose `if:` is exactly `runner.os == 'Windows'` and whose `run` is exactly `python scripts/windows_runtime_fatal.py cpu`; and `windows_runtime_fatal.py` occurs on no other line of `ci.yml`, so no job runs `go test` through it. The `go` job has exactly one step named "Windows runtime fatal helper", with no `if:`, whose `run` is exactly `python3 scripts/windows_runtime_fatal_test.py`, so X2's tripwire runs on every CI run. The "Test" step is unchanged, so `fleet-native`'s anchor and 0048's test anchor (F4) still hold | plants on copies of `ci.yml`: the CPU step removed; its `if:` dropped; `if: runner.os != 'Windows'`; its `run` changed to `rerun`; the helper added to the race step; the helper-test step removed from the `go` job; that step given `if: false`; each FAIL `windows-cpu-step`. Checker plant: the CPU step's `if:` checked for presence only, the `!= 'Windows'` plant passes and the test FAILs |
| K2 | the content of the rerun workflow | decided: the file holds exactly the text PLAN Phase 2 step 3 gives: `on:` `workflow_run` (`workflows: [CI]`, `types: [completed]`) and `workflow_dispatch` with one input `run_id`; top-level `permissions:` `actions: write` and `contents: read`, and none at job level; R8's `concurrency`; one job, its `if:` `github.event_name == 'workflow_dispatch' \|\| (github.event.workflow_run.conclusion == 'failure' && github.event.workflow_run.run_attempt == 1 && github.event.workflow_run.head_repository.full_name == github.repository)`; its checkout pinned by a 40-hex commit with `persist-credentials: false`; its one run step exactly `python3 scripts/windows_runtime_fatal.py rerun` with R5's `env:`; no `continue-on-error:`, no step-level `if:` or `shell:` | K2a's case and plants |
| K2a | how the rerun workflow is pinned | decided: a new case `rerun-workflow-pinned` compares `.github/workflows/windows-runtime-fatal-rerun.yml` whole with a checker constant `RERUN_WORKFLOW`, line by line, after each line loses its trailing whitespace (`str.rstrip()`, as `run_block()` at `:420-443`) and blank lines at the end of the file are dropped; nothing else is normalised. A missing file is a FAIL. The checker gains `--rerun-workflow PATH` (default the real file) so the test can point it at a planted copy. Whole-file equality, because pass 6 reads `ci.yml` only (CC13, CC15 (3)): no other case sees this file's layout, keys, triggers or permissions | plants on copies of the workflow, each FAIL `rerun-workflow-pinned`: `run_attempt == 1` dropped; the guard on `repository`; `contents: write` at the top; `persist-credentials` dropped; `continue-on-error: true` on the step; `${{ github.event.workflow_run.id }}` inside `run:`; a job-level `permissions: contents: write`; a quoted `"if":`; the job's keys at six spaces; a `pull_request_target:` trigger added; the checkout pinned by tag (`actions/checkout@v7`); `concurrency` removed (R8); `workflow_run` removed (M1). Equivalent (must pass): trailing spaces on one line. Checker plants: the comparison with `strip()` (the six-space plant passes); the comparison as "every expected line present" (the `pull_request_target` plant passes); each makes the test FAIL |
| K3 | fit with 0045 pass 6 | decided, the owner, 2026-12-15: "After Phase 15 (Recommended)". This record's Phase 2 (the workflow and contract edits) starts only after 0045's Phase 15 is committed: PLAN prerequisite P2, a hard stop. Phase 1 (the helper, its tests and fixtures) may go first; it edits no file Phase 15 edits. Phase 2 then adds the triple (`go-native`, "Runner CPU", `runner.os == 'Windows'`) to CC3's allowlist constant itself, its comment citing this row, with a plant. The step adds no `shell:` (CC5), no `continue-on-error:` (CC1, CC2), no job-level `if:` (CC4), keeps the reader's layout (CC9, CC17 to CC20), and leaves the race and lint steps (CC7, CC8) alone; the `go` job's helper-test step has no `if:` and no `shell:`. 0045's CC3 row names the four triples of pass 6; the fifth is this record's and goes at X3. This record does not edit 0045 | `step-if-pinned` `ok` on the tree, and `ci_contract_check.py` exit 0 with Phase 15's 30 cases and K1's and K2a's two `ok`; `scripts/plants/0045-ci-contract.json` (CC12) still CAUGHT on the changed checker. Plant: the "Runner CPU" value changed to `runner.os != 'Windows'` FAILs `step-if-pinned` |
| K4 | 0048's fleet legs | decided: unchanged. No fleet step, `fleet-*` case or `FLEET_LEGS` anchor is edited | every `FLEET_PLANTS` case still prints its `FAIL` line; `scripts/plants/0048-fleet-move.json` still CAUGHT |
| K5 | `go_pin_check.py` | decided: no file this record adds outside `docs/` names a Go version as text (F5): the removal tripwire's version is the tuple `(1, 27, 6)`, every version string `removal-due-logic` needs is built at run time from tuples, and the text names the release by its issue, golang/go#82978. The rerun workflow sets up no Go and names no `GOTOOLCHAIN` | `python3 scripts/go_pin_check.py` exit 0 on the built tree |
| X1 | when the retry ends | decided: when `go.mod`'s `go` line moves to the first release that carries the fix for golang/go#81238 (today golang/go#82978's milestone, Go1.27.6; CL 828724 and its backport). That move is the fleet Go pin record the owner chose on 2026-12-15 | X2 |
| X2 | the tripwire | decided, in two cases of the helper's test. `removal-due` reads the repository's real `go.mod` `go` line and prints `FAIL removal-due: the Go pin reached <version>; remove the retry per 0052-MADR row X3, or amend FIX_CANDIDATE with the release notes that show the fix is not in it` when the pin is at or above `FIX_CANDIDATE = (1, 27, 6)`, the version text built from the tuple. `removal-due-logic` proves the comparison: it builds fake `go.mod` texts at run time from the tuples `(1, 27, 5)`, `(1, 27, 6)` and `(1, 28, 0)`, writes them to a temporary directory, and expects ok, FAIL and FAIL; no such text is written as a literal outside `docs/`, which `stray-version` (`go_pin_check.py:46`) would refuse. The test runs in the `go` job on every run (K1), so the pin-move commit cannot pass CI until the retry is removed or the candidate is moved by a dated amendment of this record citing the release notes | `removal-due` `ok` at today's pin; `removal-due-logic`. Plant (9): the comparison with `FIX_CANDIDATE` disabled, `removal-due-logic` FAILs |
| X3 | the cleanup | decided: in the same commit as the pin move, under an amendment of this record: delete the rerun workflow, the helper, its test, its fixtures and its plant file; remove the "Runner CPU" step, the `go` job's helper-test step, the cases `windows-cpu-step` and `rerun-workflow-pinned` with their plants and the `RERUN_WORKFLOW` constant, and the CC3 triple; mark this record's status `deprecated` with the date and the release. The fleet pin-move brief carries this row, and the coordinator's follow-up names it | `git grep windows_runtime_fatal` empty outside `docs/`; the contract and pin checks exit 0 |
| T1 | the helper's tests | decided: `scripts/windows_runtime_fatal_test.py`, Python standard library, each case printing `ok <case>` or `FAIL <case>: <why>` and going on; exit 1 on any FAIL; `--case NAME` runs one. Fixtures under `scripts/testdata/windows_runtime_fatal/`: the real failed log (T2) and the hand-made logs of D1 to D7; API fixtures (the run object, the attempt-1 jobs list, the newest-run list) for D8, R1, R6, R7, R9, R10, R11 and `rerun-once`, served by a fake `gh` | every case named in this table |
| T2 | the real log as a fixture | decided: cut from the Windows job's API log, fetched read-only by `gh api repos/<owner>/mcp-server-magictools/actions/jobs/152629907657/logs --allow-escape-sequences` into the session's scratch space (F11), by the test file's own `--derive-fixture SRC DST`, committed with it so the cut can be repeated, not by hand: the lines from `##[group]Run go test ./...` through `Post job cleanup.`, byte for byte, escape bytes and timestamps kept. Not from the saved export, whose two leading columns and `^[` text are not the API's format (F2); the export is the cross-check: the same lines once its columns are dropped and each `^[` is read as the escape byte. Before it is committed it is scanned for the local account name and the hostname domain: none may appear. The package paths keep the module path `go.mod` already declares, and the runner's own paths (`C:\Users\runneradmin`, `D:\a\...`) are GitHub's | `real-two-packages`; the cross-check and the scan's result in the PLAN's execution record |
| T3 | the helper's plants | decided: `scripts/plants/0052-windows-runtime-fatal.json` in `plant.py`'s form (F6), each weakening the helper (or, for (9), the test) so that a named case must print `FAIL`: (1) D3's `--- FAIL:` test removed, `mixed`; (2) R1's attempt re-read removed, `attempt-two-refused`; (3) the primary line's match widened to any `fatal error:` line, `partial`; (4) D1 (b)'s "every" made "any", `one-of-two`; (5) D8's job filter removed, `other-job-failed`; (6) D8's step filter removed, `build-step-failed`; (7) R6's check removed, `fork-refused`; (8) the timeout shape ignored, `timeout`; (9) the `FIX_CANDIDATE` comparison disabled, `removal-due-logic`; (10) the CPU read's error raised, `cpu-unreadable`; (11) R5 widened, `1;rm` accepted, `bad-run-id`; (12) a `gh` error swallowed, `api-error`; (13) `ok` and `?` no longer end a block, `attribution`; (14) D7's section cut removed, `outside-section`; (15) the Windows job's `cancelled` accepted, `job-cancelled`; (16) the never-started allowance removed, `darwin-never-started`; (17) the never-started test reduced to the conclusion, `darwin-cancelled-mid-step`; (18) R11's read removed, `superseded-run`; (19) `--allow-escape-sequences` dropped, `log-escape-flag`; (20) `--failed` replaced by `--job <job_id>`, `rerun-argv`; (21) `--dry-run` ignored at the re-run call, `dry-run-no-rerun`; (22) the re-run call skipped on `verdict retry`, `rerun-once` | `run-heavy -- python3 scripts/plant.py scripts/plants/0052-windows-runtime-fatal.json`: every case CAUGHT |
| T4 | the contract plants | decided: K1's, K2a's and K3's workflow plants are entries of `ci_contract_check_test.py`'s plant lists, each seen to print `FAIL <case>` on a planted copy, and K2a's equivalent an entry that must stay `ok`; `REQUIRED_CASES` gains `windows-cpu-step` and `rerun-workflow-pinned`. K1's and K2a's checker plants are appended to T3's plant file, run by `ci_contract_check_test.py` | `python3 scripts/ci_contract_check_test.py` exit 0; the plant file CAUGHT |
| T5 | local first | decided: the helper's test and the contract test pass on this macOS machine, on the Linux machine (`run-on-host --need linux --no-wsl`) and on the Windows laptop, native (`run-on-host --need windows`), before any push. On the laptop, `python scripts/windows_runtime_fatal.py cpu` prints the laptop's real CPU (an Intel Core i9-14900HX, report section 4) | the three exits and the laptop's `note cpu:` line in the PLAN's execution record |
| T6 | against real runs, before any push | decided: (a) `classify --log --jobs` over run 49569239014's Windows job log (T2's scratch copy) and its attempt-1 jobs list, both read with read-only `gh api`, prints `verdict retry` naming `internal/db` and `internal/handler`, its never-started darwin leg allowed (D8); (b) `rerun --dry-run` with `RUN_ID=49569239014` prints the same `verdict retry`, then `action none: superseded by run <id>` with the newest run's id (R11, F10); (c) `rerun --dry-run` with the id of a 2026-12-13 run that failed otherwise (49143556686, 49147661029 or 49149837542) prints `verdict no-retry` with D8's reason. A dry run calls only read-only `gh api` endpoints and never `gh run rerun` | the three outputs in the PLAN's execution record; `dry-run-no-rerun` (the fake `gh` sees no `run rerun` under `--dry-run`). Plant (21) |
| T7 | the live proof | decided, the owner, 2026-12-15: "Throwaway branch (Recommended)". **Outcome:** on a throwaway branch, push 1's CI run fails in the Windows "Test" step in D1's shape (the attempt-1 fatal); the rerun workflow prints `verdict retry` and `action rerun` and re-runs the failed jobs once with `--failed`; attempt 2 is recorded whatever its result, and the rerun workflow skips it (R1); then push 2 on the same branch, an ordinary test failure with a `--- FAIL:` line, stays red with `verdict no-retry` and no re-run. The fake-signature test is a Windows-only test package whose `TestMain` prints the primary line to standard error and exits 2, with no `--- FAIL:` line. **Test:** the throwaway-branch runs themselves, with their run ids (both pushes, attempts 1 and 2, and the rerun workflow's runs) recorded in the PLAN's execution record. **Plant:** the ordinary-failure push must not be re-run; a re-run of it is a T7 failure and grounds to disable the workflow (PLAN Rollback). **Constraints:** (a) the throwaway branch exists only for this proof, the owner pushes it, and the owner deletes it afterwards; (b) the fake-signature test lives only on that branch and never reaches `main`; (c) R11's newest-run check must see the throwaway run as the newest on its own branch; (d) all local checks (T1 to T6) pass on the three hosts first; (e) this local-first exception, a push made to exercise CI machinery that has no local stand-in, applies to this record only. It proves the trigger, the token's permissions, the log read, the re-run call, `--failed`, R1's skip, R11 and C3's summary. Run 49569239014 is superseded (F10) and is read-only evidence only (T6) | the throwaway-branch runs and their run ids, in the PLAN's execution record before Phase 3 closes. Plant: the ordinary-failure push is not re-run |

### Amendment 1, 2026-12-22: take the hardware faults out of the tests (~~proposed; rows W2, W5, W6 and W17 open~~ every row decided, 2026-12-22)

**Rulings of 2026-12-22.** The owner, verbatim, on the four open rows: "Guard the nil in production (Recommended)",
option 1 below; rows W2, W5, W6 and W17 are decided on it, and no row of this amendment is open. On the release order,
verbatim: "Wait for the Windows fix (Recommended)": `v1.7.1` is cut only after PLAN Phase 5 is committed.

**Ruling of 2026-12-22 on W21's repeat.** Phase 5 pass 1 stopped on W21's `-race -count=50` repeat of
`internal/client`, a pre-existing failure (PLAN, the pass 1 deviation). The owner, verbatim: "Inject the memory reader
(Recommended)". Row W27 records it.

**The ruling.** The owner, 2026-12-21, verbatim: "Windows, fix the test then to work around the bug". It answers what
to do about the gate pin in
[0058-PLAN-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md](0058-PLAN-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md),
whose Phase 1 step 4 moved to `--need linux --no-wsl` because `internal/handler` meets this fatal on native Windows. This
amendment removes the trigger from this repository's tests. The ruling of 2026-12-21 recorded in the PLAN (re-run the
failed Windows job once by hand) stays as the fallback for any other trigger (W18); rows O1 to T7 are unchanged and
still unbuilt.

**Why a test can be the trigger.** A Go nil dereference is a hardware access violation. Windows dispatches it as an
exception whose frame it writes on the faulting goroutine's own stack, and on AVX-512 and AMX hosts that frame is
larger than the 4 KiB the runtime reserves (report 0051, sections 2.2 and 3). An explicit `panic(...)`, an index out of
range, a nil map write, a closed-channel send and a failed type assertion are software panics: no exception is
dispatched, so they cannot meet the bug.

**Facts, read or observed on 2026-12-22 at HEAD `906746b` with the working tree as it stands.**

- **W-F1, the scan [observed].** Every test binary of both modules (`CGO_ENABLED=0 go test -v -count=1 -tags
  magictoolstestseam ./...`, and the same in `fleet/` with `GOWORK=off`) ran on the Linux machine under `strace -f`,
  which logs every SIGSEGV, SIGBUS, SIGFPE and SIGILL a test binary takes and the binary's own `=== RUN` / `=== CONT` /
  `=== NAME` lines, so each fault is attributed to the test running when it came. A self-test first ran a module with
  one recovered nil dereference and one explicit panic: exactly one fault, in the dereference's test. Result: **12
  faults, all SIGSEGV, in three packages**; none in `fleet/`, none in any other package. They are rows W1 to W12.
- **W-F2, what the scan cannot see [read].** Test files built only for Windows (13 files: 12 with a build line,
  `fleet/hfsc/native_windows_test.go` by its name only) or darwin (2), or behind the
  `debuglive` or `launchdlive` tags, do not run on Linux. A search of every `*_test.go` for `recover(`, `(nil)`,
  `var x *T`, `var x func`, `unsafe.` and `panic` found one fault in them: a darwin-only, `launchdlive` test writes a
  helper program (`service_launchd_live_test.go:332-334`, a string literal) that crashes on purpose with an
  unrecovered nil dereference in its own process (W13). The `unsafe.Pointer` uses (`deny_read_windows_test.go:156,171`,
  `fleet/internal/ipc/ipc_windows_test.go:156`, `service_console_windows.go:26`) all point at live buffers.
- **W-F3, production code [read].** No production file dereferences nil on purpose. One relies on recovering a fault:
  `safeSessionID` (`internal/handler/proxy_handlers.go:89-95`) calls `req.GetSession().ID()` under `recoverOrWarn`,
  its comment saying "ALIGN-7: ServerSession.ID() can nil-deref on a session without a live connection, so the call is
  recovered". Three more production reads fault on the inputs the tests give on purpose: `listToolsSessionID`
  (`list_tools_handler.go:139-144`, the SDK's `ID()` on a typed nil `*mcp.ServerSession`), `mergeSession`
  (`:120`, `Values()` on the nil cache that `lruCacheFromAny` returns for a wrong-typed value, `io_helpers.go:77-84`,
  `internal/util/s3fifo.go:108-110`) and `base` (`:70-71`, `Tools` of a typed nil `*mcp.ListToolsResult`). A fifth
  production site of the same nil-cache class is reached by no test today: `align_tools_helpers.go:223-229` calls
  `Add` on what `lruCacheFromAny` returns, and `Add` takes the nil cache's lock (`s3fifo.go:60`). The
  recover layers that catch them are `list_tools_handler.go:40-44`, `proxy_handlers.go:93` and the teardown guards at
  `internal/client/connector.go:138,146`.
- **W-F4, the SDK [read, `go-sdk@v1.6.1`].** `Session` has unexported methods (`mcp/shared.go:73-81`), so a test type
  satisfies it only by embedding `*mcp.ServerSession`; a method the test type declares itself, called on a nil pointer
  of that type, dereferences nothing. `(*ServerSession).ID()` reads `ss.mcpConn` (`mcp/server.go:1160-1165`), which
  faults on a nil `ss` and not on a session whose connection is unset: on a non-nil zero `&mcp.ServerSession{}` it
  returns `""`. So the ALIGN-7 comment at `proxy_handlers.go:89-91` ("can nil-deref on a session without a live
  connection") is true only of a nil session.
- **W-F7, the bounds panic [read, Go 1.27.5].** On amd64 and arm64 an index out of range is raised through
  `runtime.panicBounds` (assembly) and `runtime.panicBounds64` (`runtime/panic.go:211`); `goPanicIndex` is used only
  on wasm (`:106-107`). Its value is the runtime's bounds error, a `runtime.Error`.
- **W-F5, the `internal/client` fatal [read].** The `v1.7.0` tag run (PLAN, note of 2026-12-21) also lost
  `internal/client`. Its four faults (W9 to W12) are zero-value `&mcp.ClientSession{}` fixtures: eviction closes them
  through `closeSubServerSnapshot`, `Close()` dereferences the unset connection, and the teardown guard recovers it.
- **W-F6, a pre-existing failure [observed].** `internal/testsafety` `TestModuleSafety` fails on this macOS machine and
  on the Linux machine with rule B findings in the uncommitted `fleet/cssa/` files of another stream
  (`fleet/cssa/boundary_test.go:415`, `fleet/cssa/runtimemetrics/runtime_linux.go:20`). It is not this amendment's.

**The rows that were open** (W2, W5, W6, W17) share one cause: the fault is in production code, and the test exists to
feed it the bad input. No test can pin today's behaviour there without taking the fault. They went to the owner as one
question, and the owner chose option 1 on 2026-12-22 (above):

1. **Guard the nil in production (recommended).** Four sites: `safeSessionID` returns `""` when `req` or
   `req.Session` is nil, and its ALIGN-7 comment is corrected (W-F4); `mergeSession` serves the base tools when
   `lruCacheFromAny` returns nil; `base` treats a typed nil `*mcp.ListToolsResult` as a nil result (the static
   inventory); `align_tools_helpers.go:223-229` skips the cache write when `lruCacheFromAny` returns nil. W6 then passes
   unchanged with no fault; W2 and W5 flip to pin the new outcomes. `listToolsSessionID` is left as it is: guarding a
   nil `*mcp.ServerSession` there would flip row L20 as well (the active-session cache would be merged), and W4 removes
   the test's fault without it. Cost: four small production edits in `internal/handler`, outside the ruling's words;
   rows L18 and L22 of `0008-MADR-redesign-the-list-tools-middleware-under-the-complexity-limit.md` amended (L18's
   client sees the base tools, not an empty list; L22's sees the static inventory); the released binary stops faulting
   on these inputs too.
2. **Keep those legs off Windows only.** Move W2, W5 and W6 to a `//go:build !windows` file and give Windows explicit-
   panic forms. Cost: Windows loses three pins; the faults stay in the tree, so the guard (W14) needs an allowlist for
   them; the rules call a per-platform skip a workaround.
3. **Rewrite to explicit panics and accept the loss.** W2 and W5 panic on purpose instead and check only the recovery;
   W6's request carries a non-nil zero `&mcp.ServerSession{}` (`ID()` returns `""`, W-F4), keeping its outcome and
   losing only the recover leg. Cost: the plants "a typed nil result takes the fallback", "a nil cache is skipped" and
   "a sessionless request short-circuits" are no longer caught: a loosening, not recommended.

#### State table of Amendment 1

| ID | Condition | Outcome | Check or test |
| :--- | :--- | :--- | :--- |
| W0 | the owner's ruling, 2026-12-21 | decided, verbatim above: the trigger is removed from the tests; the manual re-run stays the fallback (W18) | rows W1 to W25 |
| W1 | `internal/db` `TestPanicOrigin_NamesTheRaisingFunction`, the "nil pointer" leg (`store_close_recover_test.go:396-399`, `:417-419`): `derefNil(nil)` faults | decided: the leg becomes a runtime-raised software panic, `//go:noinline` `indexPastEnd` returning `s[i]` past the slice's end. Its value is still a `runtime.Error` (W-F7), and it still unwinds through runtime frames (`runtime.panicBounds64`, below the assembly `runtime.panicBounds`) that `panicOrigin` must skip, which is what the leg pinned. The leg names it "index out of range"; the comment at `:410-411` says so. What is lost: the path through `runtime.sigpanic`, which only a hardware fault takes | the leg passes with origin `<pkg>.indexPastEnd`; plant: `panicOrigin`'s `runtime.` prefix test replaced by a fixed skip list of the channel-send frames (`runtime.chansend1`, `runtime.chansend`), so the channel leg still passes and only this leg FAILs, with origin `runtime.panicBounds64` (a plant that drops the prefix test altogether would fail the channel leg first and say nothing of this one); the scan (W14) shows no fault in the test |
| W2 | `internal/handler` row L18 (`list_tools_characterization_test.go:488-501`): a wrong-typed cache value makes `mergeSession` call `Values()` on a nil cache | decided, the owner, 2026-12-22: "Guard the nil in production (Recommended)". `mergeSession` returns the tools it was given when `lruCacheFromAny` returns nil (the type assertion's warning is still logged), so the client sees the base tools, nothing is recovered and the panic counter is unchanged. Row L18 of `0008-MADR-redesign-the-list-tools-middleware-under-the-complexity-limit.md` changes outcome by that record's Amendment of 2026-12-22 | L18 renamed "a wrong-typed session cache is skipped: the base tools are served", asserting tools `a`, `b`, a nil error and no panic counted; red at base. Plant: the guard in `mergeSession` removed, L18 FAILs (the empty list) |
| W3 | row L19 (`:503-515`): a panic after `next` returned an error, made today by the same wrong-typed cache | decided: the panic comes from the session instead, W4's typed nil `*lsNilSession` whose own `ID()` panics explicitly, with `next` returning an error. The row's claim (the error is cleared, an empty list is returned) is unchanged; the wrong-typed cache was only the means | the row passes; plant: the recover in `handle` returns `recoveredListTools(r), errors.New("recovered")`, the row FAILs; the scan shows no fault |
| W4 | row L20 (`:517-527`): a request whose session is a typed nil pointer, so `GetSession() != nil` holds and the SDK's `ID()` faults | decided: (a) the request's session is `(*lsNilSession)(nil)`, a test type embedding `*mcp.ServerSession` whose own `ID()` panics explicitly (W-F4): the same shape, a typed nil in a non-nil interface, with no dereference; (b) a new leg asserts that the SDK's zero `&mcp.ServerRequest[*mcp.ListToolsParams]{}` returns a non-nil `GetSession()`, without calling `ID()` (E14's premise). Residual, recorded: a production guard that catches only a nil `*mcp.ServerSession` would no longer be caught, because the only way to show the SDK's `ID()` panicking is to take the fault | the row passes; plant: `listToolsSessionID` treats any typed nil session as absent (`reflect.ValueOf(s).IsNil()`), the row FAILs (the active-session cache's tool is merged); the scan shows no fault |
| W5 | row L22 (`:549-566`): `next` returns a typed nil `*mcp.ListToolsResult`; `base` reads its `Tools` | decided, the owner, 2026-12-22: "Guard the nil in production (Recommended)". `base` treats a typed nil `*mcp.ListToolsResult` as a nil result: the static inventory is served, its warning logged, and nothing is recovered. `base`'s doc comment says so. Row L22 of the 0008 record (defined in its PLAN, N1) changes outcome by the same amendment | L22 renamed "next returns a typed nil list result: the static inventory is served", asserting the inventory's names, a nil error, no panic counted and the fallback warning logged; red at base. Plant: the typed-nil check in `base` removed, L22 FAILs (the empty list) |
| W6 | `TestAlignTools_SessionlessWithSchema` (`proxy_align_session_test.go:17-52`): a sessionless `align_tools` request; `safeSessionID` takes and recovers the SDK's fault (ALIGN-7) | decided, the owner, 2026-12-22: "Guard the nil in production (Recommended)". `safeSessionID` returns `""` when `req` or `req.Session` is nil, before calling `ID()`, so a sessionless request takes no fault. Its `recoverOrWarn` stays as defence only: `ID()` is the SDK's code, and a later SDK release that panics in it for a non-nil session would otherwise fail the whole `align_tools` call through its outer recover instead of degrading to the `active-session` cache; the comment now says the recover is not expected to fire and that the nil cases are guarded, correcting ALIGN-7's claim about "a session without a live connection" (W-F4). `TestAlignTools_SessionlessWithSchema` passes unchanged | new `TestSafeSessionID_NilSessionGuarded`: a nil request, a request with a nil `Session` and one with a zero `&mcp.ServerSession{}` each give `""`, and no `recovered from panic` record is logged; red at base (the recover's record). Plant: the guard removed, the test FAILs; the scan (W14) on the same plant reports the fault in `TestAlignTools_SessionlessWithSchema` |
| W7 | `TestAlignServesOutputSchema` (`output_schema_align_test.go:42-48`): a sessionless request, incidental to the test | decided, whatever the open rows' ruling: the request carries `Session: &mcp.ServerSession{}`, whose `ID()` returns `""` with no dereference (W-F4), the id the sessionless path gave after its recover. The test's claim (the output schema printed after the input schema) is unchanged | the test's assertions unchanged and passing; the scan shows no fault; plant: the output schema printed before the input schema, the test FAILs |
| W8 | `TestS1_MissingRequiredRejected_AlignInline` (`required_fields_test.go:130-136`): the same | decided, as W7 | the test passes; the scan shows no fault; plant: the validation failure executes instead of falling back to discovery, the test FAILs |
| W9 | `internal/client` `TestEvictInactive` (`connector_test.go:74-99`): zero-value `&mcp.ClientSession{}` fixtures; the evicted one's `Close()` faults | decided: each fixture session is a real client session connected over `mcp.NewInMemoryTransports` to an in-memory server, made by one test helper that closes both ends at `t.Cleanup`. The test's claims (who is evicted, who stays) are unchanged; `Close()` now succeeds instead of faulting under the teardown guard | the test passes; the scan shows no fault; plant: eviction skips the inactive server, the test FAILs |
| W10 | `TestDisconnectSetsDesiredStateOnDelete` (`connector_test.go:101-123`): the same fixture | decided, as W9 | the test passes; the scan shows no fault; plant: `DisconnectServer` leaves `DesiredState`, the test FAILs |
| W11 | `TestEvictLRU` (`connector_test.go:146-171`): 52 such fixtures | decided, as W9 | the test passes; the scan shows no fault; plant: `EvictLRU` evicts the newest, the test FAILs |
| W12 | `TestLRUEviction` (`manager_test.go:17-52`): the same | decided, as W9 | as W11 |
| W12a | latent zero-value fixtures the scan saw take no fault: `manager_test.go:85` (`&mcp.ClientSession{}`) and `internal/logging/logging_extra_test.go:14` (`&mcp.ServerSession{}`) | decided: `manager_test.go:85` uses W9's helper, so W24's static rule holds over the whole tree; `logging_extra_test.go:14` stays (a zero `ServerSession`'s `ID()` dereferences nothing, W-F4, and W24 does not flag it) | the test passes; W24 `ok` on the tree |
| W13 | tests the Linux scan cannot run (W-F2) | out of scope: the one fault found is a darwin-only, live-tagged helper program that crashes in its own process, unrecovered, on purpose; it never runs on Windows | none |
| W14 | the guard | decided: `scripts/test_fault_scan.py`, Python 3.12 standard library, Linux only. It runs `go test -v -count=1 -tags magictoolstestseam ./...` in the root module and in `fleet/` (`GOWORK=off`), with `CGO_ENABLED=0` and `-exec` pointing back at itself, so each test binary runs under `strace -f --seccomp-bpf` logging its stdout writes (`-s 4096`) and SIGSEGV, SIGBUS, SIGFPE and SIGILL. A signal counts as a fault only with a kernel `si_code` (`SEGV_MAPERR`, `SEGV_ACCERR`, `BUS_*`, `FPE_*`, `ILL_*`), never `SI_USER` or `SI_TKILL` (a `kill` from a test), and is attributed by pid: only the test binary's own process's markers and faults count, never a child process's. It prints `ok selftest` (a generated module with one recovered nil dereference and one explicit panic must give exactly one fault, in the first), `ok scanned <n> test binaries` when every package that `go list` (same `-tags`, same `GOWORK`) reports with test files left a log holding at least one `=== RUN`, then `FAIL fault <package> <test> <signal> <address>` for each fault, and exits 1 on any FAIL, on a `go test` exit other than 0, or when strace is absent. Linux only: it does not see Windows- or darwin-only tests or production paths (W24). Its own tests, `scripts/test_fault_scan_test.py`, run on any OS against strace-log fixtures | `test_fault_scan_test.py` cases `attribution`, `pause-ignored`, `name-switch`, `child-pid-ignored`, `si-user-ignored`, `no-fault`, `selftest-wrong`, `missing-binary`, `binary-ran-nothing`, `gotest-failed`, `no-strace` (and, added in the build, `selftest-gates`: a failing self-test ends the scan before any module), each `ok`; the scan exit 0 on the built tree; plant: a scratch copy of the tree with W1's leg restored to `derefNil(nil)` FAILs with `fault internal/db TestPanicOrigin_NamesTheRaisingFunction SIGSEGV NULL`; checker plants in `scripts/plants/0052-test-fault-scan.json` (the fault count ignored; the binary count check removed; the `=== RUN` check removed; the `si_code` filter removed; the pid filter removed; the self-test skipped), each CAUGHT |
| W15 | where the guard runs | decided: a step "Test fault scan" in CI's `go` job after "Fleet boundary check", installing strace with `apt-get` when absent (the shellcheck step's pattern, `ci.yml:134-140`) and running the scan's tests, then `--static` (W24), then the scan; a contract case `test-fault-scan-step` in `ci_contract_check.py` pins the step and its two commands, as `fleet-boundary-step` pins its own (`ci_contract_check.py:548-560`); `REQUIRED_CASES` gains it. The repository has no pre-add command (`CLAUDE.md`, "Pre-add checks"); before a push the coordinator's Linux run includes the scan | `ci_contract_check_test.py` plants on copies of `ci.yml` (the step removed; renamed; its scan command dropped; its test command dropped), each FAIL `test-fault-scan-step`; `ci_contract_check.py` exit 0 on the tree; `scripts/plants/0045-ci-contract.json` and `0048-fleet-move.json` still CAUGHT |
| W16 | the panic type a rewritten test needs | decided: only W1's leg reaches a check that could see the type, and it keeps a `runtime.Error`; W3, W4 and W9 to W12 check outcomes, not the panic value | W1's leg asserts that the recovered value is a `runtime.Error` (`panicOriginOf` returns it beside the origin); plant: `indexPastEnd` panics with a plain string, the leg FAILs |
| W17 | production code that relies on a hardware fault (W-F3) | decided, the owner, 2026-12-22: "Guard the nil in production (Recommended)". Four sites are guarded: `safeSessionID` (W6), `mergeSession` (W2), `base` (W5), and `alignPrepareToolSchema` at `align_tools_helpers.go:223-229`, which now skips the cache write when `lruCacheFromAny` returns nil (the wrong-typed value is left in place, the schema is still returned, and `align_tools` answers normally). `listToolsSessionID` stays as it is, for the reason option 1 gives (row L20); W4 removes the test's fault there | the guards of W2, W5 and W6; new `TestAlignTools_WrongTypedSessionCacheSkipped` (a wrong-typed value under `active-session`, a request whose session is a zero `&mcp.ServerSession{}`: no error, a non-empty result, the value unchanged); red at base (`align_tools internal error: runtime error: invalid memory address or nil pointer dereference`). Plant: the guard in `alignPrepareToolSchema` removed, the test FAILs |
| W18 | any other trigger: a production nil dereference on real input, a dependency's fault (report 0051 §2.3), another repository | out of scope here: the owner's ruling of 2026-12-21 (PLAN, execution record) stays the fallback: the coordinator re-runs the failed Windows job once by hand, on the owner's word that turn. The released binary's exposure stays with the Go pin move (report 0051 §6 step 2) | none |
| W19 | 0058's gate pin | decided: once this lands, 0058's three packages (`./internal/config/...`, `./cmd/mcp-server-magictools`, `./internal/handler`) run on the Windows laptop too; that PLAN carries a dated note | W20's run includes them |
| W20 | proof on Windows | decided: `go test -count=1 -tags magictoolstestseam ./internal/handler/... ./internal/db/... ./internal/config/... ./cmd/mcp-server-magictools ./internal/client/...` natively on the Windows laptop through `run-on-host --need windows`. That laptop has no AVX-512 or AMX (report 0051 §4), so the run proves the tests pass there, not that the bug is gone; W14 proves the trigger is gone | exit 0, every package `ok`, recorded in the PLAN |
| W21 | the race detector | decided: the same packages with `-race` on the Linux machine (`run-on-host --need linux --no-wsl --race`). W9 to W12 now take the successful-close branch of `closeSubServerSnapshot` (`connector.go:145-156`), which they never reached before (the faulting `Close` left `closeDone` open, so they waited for the timeout), so `internal/client` also repeats under `-race -count=50` with `GOMAXPROCS=2` on one host before the commit | exit 0, no `DATA RACE`, in both runs |
| W22 | lint and records | decided: `gofmt -l`, `go vet` and `golangci-lint run -c .golangci.yml` over the changed packages for `GOOS` linux, darwin and windows; `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` | each exit 0, or the pre-existing findings of other streams' uncommitted records named |
| W23 | other streams' uncommitted work in the tree (W-F6: `TestModuleSafety` fails on `fleet/cssa/`) | decided: every gate run of Phase 5 (the scan, the plants, the Windows and race runs) runs on a scratch clone of HEAD with only Phase 5's files copied in, never on the shared working tree, so another stream's failure cannot fail this phase and this phase's pass cannot rest on another stream's files. No failure is waived and no `go test` failure is filtered | the clone's `git status --porcelain` lists only Phase 5's files, recorded with each run |
| W24 | what W14 cannot see: Windows- and darwin-only tests, `runtime.GOOS` legs and `*_windows.go` production paths; tests skipped at run time on the runner; faults that depend on timing within one run | decided: a static check beside the scan, `scripts/test_fault_scan.py --static`, over every `*_test.go` of both modules whatever its build constraints, refusing three shapes: (a) a zero-value `mcp.ClientSession{}` composite literal (W9 to W12's shape: its `Close()` dereferences an unset connection); (b) a dereference of a nil conversion, `*(*T)(nil)` or `(*T)(nil).field`; (c) a call passing a literal `nil` to a function declared in the same package's test files whose body dereferences that parameter with no nil check (W1's shape). Each finding prints `FAIL static <file>:<line> <shape>`. The remaining blind spots (a fault reached only through production code on Windows, or only under timing) are named here and are the manual re-run's (W18) | `test_fault_scan_test.py` cases `static-client-session`, `static-nil-conversion`, `static-nil-arg`, `static-nil-arg-guarded` (a nil check in the body: no finding), `static-windows-file` (a `//go:build windows` file is read), and, added in the build, `static-not-test-file` (a file not named `*_test.go` is not read), each `ok`; `--static` exit 0 on the built tree; plant: a scratch copy with `connector_test.go:83` restored FAILs `static`; checker plant: shape (a) disabled, CAUGHT |
| W26 | the release order of `v1.7.1` | decided, the owner, 2026-12-22: "Wait for the Windows fix (Recommended)". The `v1.7.1` tag is cut only after Phase 5 is committed; W18's manual re-run stays the fallback on that tag's run | none in code: the coordinator's release step reads Phase 5's commit in `git log` before tagging |
| W25 | CI time | decided: the scan adds a third run of both suites to the `go` job (`timeout-minutes: 25`, `ci.yml:30`). Phase 5 records the scan's wall time on the Linux machine; if the job's last green run's duration plus that time exceeds 20 minutes, Phase 5 stops before W15's edit (a deviation, the owner first) rather than raising the timeout on its own | the measured time and the job's last duration in the PLAN |
| W27 | W21's repeat meets the self-watchdog: `TestMonitorResources_Empty` (`internal/client/health_monitor_test.go:12-18`) and `TestHealthMonitor_Lifecycle` (`:44-80`, through `StartHealthMonitor`'s first tick, `health_monitor.go:63,92`) call `MonitorResources`, which reads the test process's own RSS through `util.GetRSS` (`health_monitor.go:333`) and panics above the 2 GiB limit (`:341,365`). Under `-race -count=50` the test process passes 2 GiB (2,184,167,424 bytes on this macOS machine, 2,161,172,480 on the Linux machine); pre-existing, not this phase's (PLAN, pass 1 deviation) | decided, the owner, 2026-12-22: "Inject the memory reader (Recommended)". `WarmRegistry` gains an unexported field `rssReader func(pid int) (uint64, error)` and an accessor `rss()` that returns it, or `util.GetRSS` when it is nil, the package's existing seam style: `clock` with `clk()` ("nil is the wall clock. Tests set a fake.", `manager.go:101-102`, `process_table.go:127-133`) and `pingTimeout` (`manager.go:104-106`). `MonitorResources` reads every snapshot's RSS through `rss()`; nothing else changes. `NewWarmRegistry` leaves the field nil, so production reads the real RSS against the unchanged 2 GiB limit. Both tests set a fake reader, so no test's outcome depends on the size of its own process. No limit is raised and no repeat count lowered | `TestMonitorResources_Empty` (the fake is called exactly once, with `os.Getpid()`; no panic); `TestHealthMonitor_Lifecycle` with a fake reader; new `TestMonitorResources_SelfWatchdogLimit` (the fake gives exactly 2 GiB: no panic; 2 GiB plus one byte: the panic `Orchestrator self-watchdog: memory limit exceeded: 2147483649 bytes`); new `TestMonitorResources_ProductionReader` (the `rss()` of `NewWarmRegistry`'s registry and of a zero registry is `util.GetRSS`). Plants: `MonitorResources` calls `util.GetRSS` directly again, so the test reads real process memory: `TestMonitorResources_Empty` FAILs, also under W21's repeat conditions; `rss()`'s default replaced by a reader that returns 0: `TestMonitorResources_ProductionReader` FAILs; the limit compared with `>=`: `TestMonitorResources_SelfWatchdogLimit` FAILs. W21's repeat exit 0 on the Linux machine and on this macOS machine |

## Consequences

- Good, because a run that went red only because its Windows job landed on an AMX host gets one more Windows host,
  which F3 suggests is usually not AMX, and a green attempt 2 replaces the red with no human triage.
- Good, because every other failure stays red: D1 to D8 refuse anything but the exact shape, in one job and one step,
  and any doubt is a no-retry (D7, R7).
- Good, because a retry never cancels or stands in for a newer run (R11).
- Good, because the runner's CPU is on file for every Windows run (C1), so the AMX inference can be checked against
  data, and every classification, retry or not, is in a job summary (C3).
- Good, because it ends itself: the pin move fails CI until the retry is removed, in the same commit (X2, X3).
- Bad, because a red run is still red until attempt 2 finishes, and its failure notification still goes out.
- Bad, because a never-started darwin leg comes back with the Windows job (D8), and when the darwin pool is still
  unavailable it waits about 15 minutes and is cancelled again, so the run stays red (F9).
- Bad, because a second workflow holds `actions: write` on a public repository. The guards (R5, R6, R11) and the file
  pinned whole (K2a) bound it, but a future bug in the helper could re-run a job it should not; it can never edit code
  or publish anything a normal re-run would not.
- Bad, because the log read depends on a `gh` flag (D6); a runner image whose `gh` lacks it turns every Windows failure
  into a red rerun run (R7) until the helper is amended.
- Bad, because a real intermittent fault in `internal/db` or `internal/handler` that shows only as this fatal on an AMX
  host could pass on the re-run's other host. Such a fault shows as an ordinary panic on non-AMX hosts and on
  this repository's other legs, so it stays visible there; the CPU log and C3's summaries make a pattern readable.
- Neutral, because no Go code and no test changes: the deliberate faults the report names stay, as the report
  recommends. *(Amendment 1, 2026-12-22: no longer true for this repository's tests and four production sites; rows W1
  to W26.)*

### Confirmation

- T1 to T6 pass, with every plant of T3 and T4 caught, before any push.
- T7's throwaway-branch runs, with their run ids in the PLAN's execution record.
- Until X1, every Windows go-native run's log holds a `note cpu:` line.

## Pros and Cons of the Options

### A. Re-run the failed Windows job once, on a fresh runner

- Good, because a new job draws a new host from the pool (F3).
- Good, because nothing in `ci.yml`'s test path changes, so the darwin leg, the Linux jobs and 0048's anchors are
  untouched; only a CPU step and a helper-test step are added.
- Neutral, because it reads the log after the fact with `gh`, which needs the API and an `actions: write` token.
- Bad, because it adds a second workflow file, which pass 6 does not read, so it needs its own pin (K2a).
- Bad, because a re-run of a superseded run could cancel the newer one through CI's concurrency group; R11 refuses it.
- Bad, because attempt 1's red and its notification remain.

### B. Retry once in the Windows Test step

- Good, because it is the smallest change and needs no token or second workflow.
- Good, because the run never shows red when the retry passes.
- Bad, because the retry runs on the runner that just failed, which on an AMX host is inferred to fail again (F3).
- Bad, because it splits the shared "Test" step and must keep 0048's anchor intact by key order (F4).

### C. 0143's mechanism, `nick-fields/retry`

- Good, because 0143 proved it, and it gives attempt counts and a warning annotation for free.
- Bad, because it retries on the same runner, as B does.
- Bad, because it adds a third-party action to this workflow, which today uses only first-party actions and the
  owner's own reusable workflow, and still needs the classifier to choose the exit code it retries on.

### D. No automatic retry: classify and annotate

- Good, because it masks nothing and adds the CPU log and a named diagnosis to each failure.
- Bad, because the run stays red, which is what the ruling asked to stop.

## More Information

- The diagnosis: [0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md](../reports/0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md).
- Upstream: [golang/go#81238](https://github.com/golang/go/issues/81238),
  [golang/go#82978](https://github.com/golang/go/issues/82978), [CL 828724](https://go.dev/cl/828724).
- The workflow contract and its pass 6, accepted and committed at `ff49ad7`:
  [0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md),
  rows C8, T1 to T3 and CC1 to CC20, and Phase 15 of its PLAN (approved, not built). The fleet legs:
  [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md).
- **How magic-cli-remote 0143 is reused.** Kept: retry once and never more (its `max_attempts: 2`, here R1); never
  retry a timeout (its `retry_on: error`, here D5); the `^--- FAIL:` match (here D3, as a refusal, not a label); a
  visible warning annotation and a step summary on every retry (C3); its `workflow_run` fork guard on
  `head_repository` (R6); and its two-sided proof that the retry absorbs the induced case and leaves a real failure red
  (T3's plants, T6's real runs). Not kept, each for a stated reason: retrying any failure (the ruling names one
  signature); `nick-fields/retry` in place (same runner, F3, and a third-party action, option C); the committed ledger,
  its `contents: write` workflow and its 3-in-30-days threshold (C4); shell scripts (this repository's rules require
  Python).
- **Record pass 2, 2026-12-15.** The owner ruled M1, D8 and K3 (verbatim above). The same day's missing-case review
  added R11 and K2a, split X2 into `removal-due` and `removal-due-logic`, set X3 in the pin-move commit, stated D7's two
  stages against D1 (e), added the plants for R5, R7, D2, D7, R10, R11 and the D8 ruling, and the positive `rerun-once`
  fixture. Re-grounding at `ff49ad7` added F9 to F12, moved D6 to `--allow-escape-sequences` and T2 to the API log (F2,
  F11), and opened T7, because run 49569239014 is now superseded.
- **Record pass 3, 2026-12-15.** The owner ruled T7 (a throwaway branch) and accepted the record (both verbatim above).
  T7 is a decided row; the PLAN is `accepted`.
- **Amendment 1, 2026-12-22.** The owner's ruling of 2026-12-21, "Windows, fix the test then to work around the bug",
  is recorded with rows W0 to W25 under the Decision Outcome. Rows O1 to T7 and their status are unchanged; the
  amendment is proposed until its open rows (W2, W5, W6, W17) are ruled. The same day's missing-case review (a fresh
  read-only reviewer) corrected W1's runtime frame and plant (W-F7), decided W7 and W8 with a zero `ServerSession`
  (W-F4), added the fifth production site to W17 and option 1, tightened W14's fault filter and vacuity checks, raised
  W21's repeat-race, and added W12a, W23, W24 and W25. It supersedes, for this repository's own
  tests only, the report's closing advice that the tests keep their deliberate faults: the scan (W-F1) found that 9 of
  the 12 faults are not the report's three named sites, and that `internal/client` has four.
- **Amendment 1, record pass 3, 2026-12-22.** The owner ruled the four open rows, "Guard the nil in production
  (Recommended)", and the release order, "Wait for the Windows fix (Recommended)" (both verbatim under the amendment's
  heading). W2, W5, W6 and W17 are decided with their tests and plants; W26 records the release order. No row is open.
  Rows L18 and L22 of `0008-MADR-redesign-the-list-tools-middleware-under-the-complexity-limit.md` change outcome by
  that record's Amendment of 2026-12-22.
- **Amendment 1, record pass 4, 2026-12-22.** Phase 5 pass 1 stopped on W21's `-race -count=50` repeat of
  `internal/client` (a self-watchdog panic in `TestMonitorResources_Empty`, pre-existing). The owner ruled "Inject the
  memory reader (Recommended)" (verbatim under the amendment's heading); row W27 records it with its tests and plants.
  No other row changes.
- Implementation: [0052-PLAN-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md](0052-PLAN-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md).
