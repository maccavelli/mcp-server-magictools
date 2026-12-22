---
status: accepted
date: 2026-12-22
associated-madr: "0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md"
---

# Implement: re-run the Windows Go test job once on the Go runtime's stack-bottom fatal

Associated MADR: [0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md](0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md).
Row ids (O1, M1, D1 to D8, R1 to R11, C1 to C4, S1 to S5, K1, K2, K2a, K3 to K5, X1 to X3, T1 to T7) and fact ids (F1
to F12) are that record's. The owner ruled M1 (option A, the re-run workflow), D8 (never-started legs accepted) and K3
(this record's Phase 2 after 0045's Phase 15) on 2026-12-15, and T7 (a throwaway branch) the same day. The owner
accepted the MADR and approved this PLAN on 2026-12-15 ("Accept; I commit (Recommended)"). Each phase waits for the
owner's "do phase N". Phase 2 has a hard stop until 0045's Phase 15 is committed (P2).

## Goal

- A CI run whose only failure is the Windows go-native job's "Test" step, with every failing package dead of
  `fatal error: exception dispatched below goroutine stack bottom` and no ordinary test failure, and whose other jobs
  passed, were skipped or never started, gets its failed jobs re-run once on fresh runners (D1 to D8, R1 to R3), unless
  a newer CI run exists for its ref (R11).
- Every other failure stays red, and every doubt is a no-retry (D3 to D5, D7, R7).
- Every Windows go-native run logs its runner's CPU, and every classification, retry or not, is in a job summary
  (C1 to C3).
- The pin move to the fixed Go release fails CI until the retry is removed in the same commit (X1 to X3).

## Grounding Reference

Every fact the MADR cites was read or observed at HEAD `ff49ad7` on 2026-12-15, with 0045's pass 6 accepted and
committed there and its Phase 15 approved and not built. Only read-only commands ran. Phase 0 re-reads each at the HEAD
it finds:

- `.github/workflows/ci.yml`: `:13-15` (the concurrency group), `:27-37` (the `go` job's header and checkout),
  `:156-166` ("Workflow contract", "Fleet boundary check"), `:237-254` (`race`), `:257-325` (`go-native`, its matrix,
  `defaults`, "Checkout" at `:273-274`, "Test" at `:288-289`, "Test (fleet)" at `:303-307` and the Windows-only steps),
  `:479` (macOS runners often unavailable).
- `scripts/ci_contract_check.py`: `:52-53`, `:106-121`, `:150-166`, `:312-366`, `:420-443`, `:485-488`, `CASES`
  (`:587-609`) and `main` (`:617-639`).
- `scripts/ci_contract_check_test.py`: the plant list (`:28-116`), `FLEET_LEGS` (`:134-161`, the anchor at `:148`),
  `REQUIRED_CASES` (`:282-284`).
- `scripts/go_pin_check.py`: `:9-12`, `:46-47`, `:226-238`, `:241-267`.
- `scripts/plant.py`: the case form (`:20-41`, `:164-191`) and a plant file of that form,
  `scripts/plants/0042-phase-1.json`.
- 0045's pass-6 state table (rows CC1 to CC20) and its PLAN's Phase 15: whether Phase 15 is committed (P2).
- The saved export of run 49569239014's Windows job, kept in the session's scratch space and not committed: lines 219,
  502, 561, 596, 620, 679 and 697 to 699 (MADR F2).
- Read-only `gh api`: run 49569239014's run object and attempt-1 jobs (F9), run 49620625012's two attempts (F9), the CI
  runs of `main` for `push` (F10), the Windows job's log with and without `--allow-escape-sequences` (F11), and
  `gh run rerun --help` (F11).

## Prerequisites

- **P1.** The MADR is `accepted` with T7 ruled (2026-12-15), this PLAN is `accepted`, and the owner has said `proceed`
  or `do phase N` for the phase about to run.
- **P2, a hard stop (K3).** Phase 2 starts only after 0045's Phase 15 is committed. Phase 2's step 1 checks it; if
  Phase 15 is not committed, Phase 2 does not start. Phase 1 may run before it: it edits no file Phase 15 edits.
- **P3.** No other stream edits `scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py` or
  `.github/workflows/ci.yml` while Phase 2 runs.

For every phase:

- **No built binary of this module runs** on the owner's machines; nothing here builds or runs one. No `go test`
  suite runs either: no Go file changes.
- **Hosts.** WSL is out of test rotation. Every `run-on-host` call names `--need linux --no-wsl` or `--need windows`.
  `plant.py` runs are heavy, run one at a time, and go through
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>`.
- **No shell logic.** One command per call. Every script is Python 3.12 standard library, `subprocess` from argument
  lists.
- **Identifiers.** No hostname, local account name or real-machine path in a committed file; the repository slug is
  written `<owner>/mcp-server-magictools` in this PLAN's commands. API fixtures keep only the fields the helper reads,
  with the repository written `example-owner/mcp-server-magictools`.
- **GitHub.** Read-only `gh api` calls only. Never push, tag, dispatch a workflow or re-run a CI job, even a run that
  would fail: those are the owner's (Phase 3).
- **Commits.** Stage by path after the checks pass; commit with `git commit --no-edit` unless the owner's order says
  stage only.

## Phase 0: the re-ground, and GitHub's behaviour

1. **T7 is ruled** (2026-12-15, "Throwaway branch (Recommended)", recorded verbatim in the MADR; row T7 is `decided`).
   Nothing to do here but confirm that the MADR row still reads so.
2. **Re-ground (read only).** Re-read every line the Grounding Reference names at HEAD, and re-read F9 and F10 with
   read-only `gh api`. A line that differs from the MADR stops the phase: a deviation, the owner first.
3. **GitHub's behaviour (read only, documentation and read-only `gh api`).** Confirm, and record the source of each:
   - (a) a failed-jobs re-run (`POST .../runs/{run_id}/rerun-failed-jobs`, `gh run rerun --failed`) re-runs a job
     concluded `cancelled` with its dependents (R3, F9);
   - (b) whether a re-run attempt joins its workflow's concurrency group and so can cancel a newer run of the same ref
     (R11, F12); either answer keeps R11 and is recorded;
   - (c) the runs list `GET .../actions/workflows/{workflow_id}/runs` filters by `branch` and `event` and lists newest
     first (R11);
   - (d) a `workflow_run` payload carries `run_attempt`, `conclusion` and `head_repository` (R1, R6);
   - (e) a run can be re-run within 30 days of its start;
   - (f) the `gh` of the `ubuntu-24.04` runner image accepts `--allow-escape-sequences` on `gh api` (D6), from the
     image's published software list.

   A behaviour that differs from the MADR stops the phase: a deviation, the owner first.

Exit: T7 confirmed decided; no difference found, or each one recorded as a dated deviation the owner ruled.

## Phase 1: the helper, its tests and fixtures, its plants

Rows D1 to D8, R1 to R11, C1 to C3, X2, K5, T1 to T3, T5, T6. May run before 0045's Phase 15 (P2).

**Files.** `scripts/windows_runtime_fatal.py`, `scripts/windows_runtime_fatal_test.py`,
`scripts/testdata/windows_runtime_fatal/` (new), `scripts/plants/0052-windows-runtime-fatal.json` (new), this PLAN's
execution record.

1. **The real fixture first (T2).** Fetch the Windows job's log, read only, into the session's scratch space:
   `gh api repos/<owner>/mcp-server-magictools/actions/jobs/152629907657/logs --allow-escape-sequences`, its output
   redirected to a scratch file, the exit captured. Write `windows_runtime_fatal_test.py`'s
   `--derive-fixture SRC DST [--export FILE]` and run it into
   `scripts/testdata/windows_runtime_fatal/real-two-packages.log`: the lines from `##[group]Run go test ./...` through
   `Post job cleanup.`, byte for byte. With `--export` it also prints `ok cross-check` when the saved export's lines,
   their two columns dropped and each `^[` read as the escape byte, equal the cut, else
   `FAIL cross-check: <first difference>`. Read the result whole: it begins with the group line and ends with `Post job cleanup.`, keeps the
   timestamps, the escape bytes of the step echo, the `##[error]` matcher line in the handler block and the
   `##[error]Process completed with exit code 1.` line, and holds both `FAIL` package lines. Scan it for the local
   account name and the hostname domain with the file-reading tools: none. Record the exit, the cross-check line and the
   scan.
2. **The other fixtures.** Hand-written from the real one, each the smallest edit that makes its case: `clean.log`,
   `ordinary.log`, `mixed.log`, `fail-in-fatal-block.log`, `partial.log`, `one-of-two.log`, `attribution.log`,
   `other-fatal.log`, `build-failed.log`, `setup-failed.log`, `timeout.log`, `testmain-exit.log`, `exit-2.log`,
   `truncated.log`, `no-section.log`, `two-sections.log`, `invalid-utf8.log`, `outside-section.log` (`bom` is built at
   run time from the real fixture). API fixtures (the run object, the attempt-1 jobs list, the newest-run list):
   `darwin-never-started` (run 49569239014's own run object and jobs list, read only with `gh api`, cut to the fields
   the helper reads), `darwin-cancelled-mid-step`, `other-job-failed`, `darwin-only-failed`, `race-failed`,
   `build-step-failed`, `fleet-test-failed`, `job-cancelled`, `run-not-failure`, `attempt-two-refused`,
   `fork-refused`, `tag-run`, `superseded-run`, `rerun-once` (a qualifying run, attempt 1, the newest for its ref),
   `api-error`, `api-403`, `log-empty`.
3. **Tests first (T1).** In `windows_runtime_fatal_test.py`: one case per name in the MADR's table, each printing
   `ok <case>` or `FAIL <case>: <why>` and going on, exit 1 on any FAIL, `--case NAME` to run one. A fake `gh` (a Python
   script the test writes to a temporary directory and names in `GH_BIN`) serves the fixtures by argv, refuses a log
   request without `--allow-escape-sequences` whose body holds an escape byte with F11's message and exit 1, and records
   every call to a file; the cases read that record (`rerun-once`, `rerun-argv`, `dry-run-no-rerun`,
   `superseded-run`, `log-escape-flag`). `removal-due` reads the repository's `go.mod`; `removal-due-logic` builds its
   three `go.mod` texts from tuples at run time in a temporary directory. `cpu-fake-registry` and `cpu-unreadable`
   inject the registry reader. Run it against a helper that does not exist yet: every case FAILs. Record the lines.
4. **The helper (R4).** Write `windows_runtime_fatal.py` until every case passes:
   - `cpu` (C1, C2): `winreg` read through an injectable reader; the `note cpu:` line; the job summary when
     `GITHUB_STEP_SUMMARY` is set; exit 0 always.
   - `classify --log FILE [--jobs FILE]`: D7's stage 1, the section cut, D1 (e) on stage-1 lines, D7's stage 2, D2's
     blocks, D1 (a) to (d) and D3 to D5, and with `--jobs` D8; prints the verdict.
   - `rerun [--dry-run]`: reads `RUN_ID` (digits only, R5) and `GITHUB_REPOSITORY` (R3's pattern); through `GH_BIN`
     or `gh`, in this order: the run object (R6, R10, the workflow id, `head_branch`, `event`), the attempt-1 jobs list
     (D8), the Windows job's log with `--allow-escape-sequences` (D6); classifies and prints the verdict; on
     `verdict retry`, re-reads `run_attempt` (R1, R8) and the newest run for the ref (R11), and prints the action; on
     `action rerun`, and never under `--dry-run`, calls `gh run rerun <run_id> --failed --repo <repo>` (R3); writes C3's
     summary and, on a re-run, the warning annotation.
   - The tripwire constant `FIX_CANDIDATE = (1, 27, 6)` lives in the test, with `removal-due` and
     `removal-due-logic` (X2). No file names a Go version as text (K5).

   Then `python3 scripts/windows_runtime_fatal_test.py` exit 0 on this macOS machine, and
   `python3 scripts/go_pin_check.py` exit 0.
5. **The plants (T3).** Write `scripts/plants/0052-windows-runtime-fatal.json` with the MADR's 22 cases, each an anchor
   in `windows_runtime_fatal.py` (or, for (9), the test) that occurs once, its weakened replacement, the command
   `["{python}", "scripts/windows_runtime_fatal_test.py", "--case", "<case>"]`, and `test` the case that must FAIL. Run
   `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- python3 scripts/plant.py scripts/plants/0052-windows-runtime-fatal.json`:
   exit 0, every case CAUGHT. Record what each printed.
6. **Three hosts (T5).** `run-on-host --need linux --no-wsl -- python3 scripts/windows_runtime_fatal_test.py` and
   `run-on-host --need windows -- python scripts/windows_runtime_fatal_test.py`: exit 0 each. Then
   `run-on-host --need windows -- python scripts/windows_runtime_fatal.py cpu`: exit 0 and a `note cpu:` line naming
   the laptop's CPU. Record the three.
7. **Real runs, read only (T6).** On this macOS machine:
   - (a) save run 49569239014's attempt-1 jobs list with read-only `gh api` to scratch, then
     `python3 scripts/windows_runtime_fatal.py classify --log <step 1's scratch log> --jobs <the scratch jobs list>`:
     `verdict retry` naming `internal/db` and `internal/handler`;
   - (b) with `RUN_ID=49569239014` and `GITHUB_REPOSITORY=<owner>/mcp-server-magictools` set for the one command,
     `python3 scripts/windows_runtime_fatal.py rerun --dry-run`: `verdict retry`, then
     `action none: superseded by run <id>` with the newest run's id (R11);
   - (c) the same for one of the 2026-12-13 runs 49143556686, 49147661029 or 49149837542, picked by reading its jobs
     with read-only `gh api`: `verdict no-retry` with D8's reason.

   Record the three outputs.
8. **Gates.** `python3 scripts/check_records.py --check-all` and
   `npx --yes markdownlint-cli2@0.23.2 --no-globs <this PLAN>`: exit 0 each. `git status --porcelain` lists only this
   phase's files and no `__pycache__`. Stage by path and commit (Prerequisites).

Exit: no blocker; every Phase 1 row's case `ok`, each seen failing first; every T3 plant CAUGHT; the three hosts green;
T6's three outputs as stated.

## Phase 2: the workflow wiring and its contract

Rows M1's workflow, C1, K1, K2, K2a, K3, K4, T4. Starts only after 0045's Phase 15 is committed (P2).

**Files.** `.github/workflows/ci.yml`, `.github/workflows/windows-runtime-fatal-rerun.yml` (new),
`scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py`, `scripts/plants/0052-windows-runtime-fatal.json`
(K1's and K2a's checker plants appended), this PLAN's execution record.

1. **P2 (read only).** `git log --oneline -- scripts/plants/0045-ci-contract.json` names a commit, and a read of
   `scripts/ci_contract_check.py` finds `step-if-pinned` in `CASES` and CC3's allowlist constant; and 0045's execution
   record holds its Phase 15 close. Any of these absent: stop; Phase 2 does not start. Then re-read, at that HEAD, the
   checker and test lines this phase edits, and Phase 15's allowlist constant by name.
2. **Contract tests first (T4).** In `ci_contract_check_test.py`: K1's seven plants on copies of `ci.yml`, K2a's 13
   plants and its equivalent on copies of the rerun workflow, and K3's plant on `ci.yml`, each an entry naming its case;
   `REQUIRED_CASES` gains `windows-cpu-step` and `rerun-workflow-pinned`. The test passes `--rerun-workflow <copy>` for
   K2a's plants. Run against the unchanged checker and workflows: every new plant and both `case-present` lines FAIL.
   Record the lines.
3. **`ci.yml`.** In `go-native`, right after "Checkout" (`:273-274`):

   ```yaml
         - name: Runner CPU
           if: runner.os == 'Windows'
           run: python scripts/windows_runtime_fatal.py cpu
   ```

   In the `go` job, right after "Fleet boundary check" (`:162-166`):

   ```yaml
         # docs/decisions/0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md, X2: the helper's tests;
         # removal-due fails once the Go pin reaches the release that fixes golang/go#81238.
         - name: Windows runtime fatal helper
           run: python3 scripts/windows_runtime_fatal_test.py
   ```

   Nothing else in `ci.yml` changes; the "Test" step is byte-identical (K1, K4).
4. **The rerun workflow (K2).** `.github/workflows/windows-runtime-fatal-rerun.yml`, exactly:

   ```yaml
   name: Windows runtime fatal re-run

   # docs/decisions/0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md: re-run the failed jobs of a CI run
   # once, on fresh runners, when attempt 1 died only of golang/go#81238's stack-bottom fatal. Removed by row X3.
   on:
     workflow_run:
       workflows: [CI]
       types: [completed]
     workflow_dispatch:
       inputs:
         run_id:
           description: "CI run id whose attempt 1 is classified and, on the exact signature, re-run once"
           required: true
           type: string

   env:
     FORCE_JAVASCRIPT_ACTIONS_TO_NODE24: true

   permissions:
     actions: write
     contents: read

   concurrency:
     group: windows-runtime-fatal-${{ github.event.workflow_run.id || inputs.run_id }}
     cancel-in-progress: false

   jobs:
     rerun:
       name: Re-run the failed jobs once on the stack-bottom fatal
       if: >-
         github.event_name == 'workflow_dispatch' || (github.event.workflow_run.conclusion == 'failure' &&
         github.event.workflow_run.run_attempt == 1 && github.event.workflow_run.head_repository.full_name == github.repository)
       runs-on: ubuntu-24.04
       timeout-minutes: 5
       steps:
         - name: Checkout
           uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
           with:
             persist-credentials: false

         - name: Classify and re-run
           env:
             GH_TOKEN: ${{ github.token }}
             RUN_ID: ${{ github.event.workflow_run.id || inputs.run_id }}
           run: python3 scripts/windows_runtime_fatal.py rerun
   ```

5. **The checker.** Add `windows-cpu-step` (K1) and `rerun-workflow-pinned` (K2a: the `RERUN_WORKFLOW` constant equal
   to step 4's text, the per-line `rstrip()`, the trailing blank lines dropped, `--rerun-workflow PATH`); the docstring
   lists both with their rows. **K3:** add the triple (`go-native`, "Runner CPU", `runner.os == 'Windows'`) to CC3's
   allowlist constant, its comment citing 0052 K3 and X3. Append K1's checker plant and K2a's two to
   `scripts/plants/0052-windows-runtime-fatal.json`, each with the command
   `["{python}", "scripts/ci_contract_check_test.py"]` and as `test` the workflow plant that must then print `FAIL`.
   Then `python3 scripts/ci_contract_check_test.py` exit 0 and `python3 scripts/ci_contract_check.py` exit 0 on the
   tree, every case `ok`: Phase 15's 30 and these two.
6. **Other checks.** `actionlint .github/workflows/ci.yml .github/workflows/windows-runtime-fatal-rerun.yml` exit 0;
   `python3 scripts/go_pin_check.py` exit 0 (K5: no setup-go, no `GOTOOLCHAIN`, no stray version);
   `run-on-host --need linux --no-wsl -- python3 scripts/ci_contract_check_test.py` and
   `run-on-host --need windows -- python scripts/ci_contract_check_test.py` exit 0. Then, one at a time through
   `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- …`:
   `python3 scripts/plant.py scripts/plants/0052-windows-runtime-fatal.json` (every case CAUGHT, the three checker
   plants among them);
   `python3 scripts/plant.py scripts/plants/0045-ci-contract.json` (CC12: every case CAUGHT on the changed checker,
   each anchor still occurring once, K3); and `python3 scripts/plant.py scripts/plants/0048-fleet-move.json` in the form
   0045's Phase 15 step 5 states for that file (K4). Then the records gates as Phase 1 step 8. Stage by path and commit
   (Prerequisites).

Exit: no blocker; K1, K2a and K3 each seen failing on every plant and `ok` on the tree, K2a's equivalent `ok`; every
checker plant CAUGHT; 0045's and 0048's plant files still CAUGHT; actionlint and the pin check exit 0.

## Phase 3: the owner's push and the live re-run

Row T7, decided 2026-12-15: a throwaway branch. The agent pushes, tags, dispatches and re-runs nothing; it reads
results with read-only `gh` calls. The throwaway branch exists only for this proof; the owner pushes it and deletes it
afterwards; the fake-signature test lives only on that branch and never reaches `main`; all local checks (T1 to T6) on
the three hosts pass before it is pushed. This local-first exception applies to this record only.

1. The owner pushes Phases 1 and 2 under `CLAUDE.md`'s push rules. On that push's CI run, read only: "Runner CPU" prints
   a `note cpu:` line on the Windows leg and does not run on darwin; "Windows runtime fatal helper" and "Workflow
   contract" print every case `ok`; the rerun workflow's run for that CI run is skipped by its `if:` when CI passed.
2. **T7, the throwaway-branch proof.**
   - **Push 1, the fatal.** The owner pushes a throwaway branch whose one extra commit adds a Windows-only test package
     whose `TestMain` prints `fatal error: exception dispatched below goroutine stack bottom` to standard error and
     exits 2. Read only: its CI run (the newest on that branch, R11) fails in the Windows "Test" step in D1's shape
     (the attempt-1 fatal); the rerun workflow's run prints `verdict retry` and `action rerun`, writes C3's summary and
     the warning annotation; the CI run gains attempt 2 of its failed jobs with their dependents (one re-run); record
     the attempt-2 result whatever it is; the rerun workflow's run for attempt 2 is skipped (R1).
   - **Push 2, the ordinary failure.** The owner pushes a second commit to the same branch that makes a test fail
     ordinarily (a `--- FAIL:` line). Read only: its CI run is the newest on the branch, fails red, the rerun workflow's
     run prints `verdict no-retry`, and the run gains no attempt 2. A re-run here is the plant failing: T7 fails.
   - The owner deletes the branch afterwards. Record every run id (both pushes, their attempts, the rerun workflow's
     runs) and the links.
3. When a natural occurrence comes, record its classification, its action, its CPU line and, on a re-run, attempt 2's
   result here.

Exit: the T7 branch's run ids and results recorded (both pushes, the ordinary failure not re-run) and C3's summary read
back.

## Phase 4: removal at the pin move (deferred, trigger X1)

Runs when `removal-due` fails, in the same commit that moves `go.mod`'s `go` line to the release carrying the fix,
under an amendment of the MADR (X3). Delete the rerun workflow, the helper, its test,
`scripts/testdata/windows_runtime_fatal/` and the plant file; remove the "Runner CPU" step, the `go` job's helper-test
step, the two contract cases with their plants and the `RERUN_WORKFLOW` constant, and the CC3 triple; mark the MADR
`deprecated` with the date and the release. If the release does not carry the fix, instead move `FIX_CANDIDATE` by a
dated MADR amendment that cites the release notes. The fleet pin-move brief carries X3.

Exit: `git grep windows_runtime_fatal` finds nothing outside `docs/`; the contract, pin and records checks exit 0.

## Phase 5: take the hardware faults out of the tests (Amendment 1, ~~proposed~~ every row decided 2026-12-22)

Rows W0 to W26 of the MADR's Amendment 1. Independent of Phases 0 to 4: it edits no file they edit except
`ci.yml`, `ci_contract_check.py` and `ci_contract_check_test.py`, which it touches only to add W15's step and case (P3
holds for it as for Phase 2). ~~Starts only when the open rows W2, W5, W6 and W17 are ruled, the amendment is accepted,
and the owner says `do phase 5`. The steps below follow option 1 for the open rows; another ruling amends them first.~~
The owner ruled the open rows on 2026-12-22, "Guard the nil in production (Recommended)" (option 1, which the steps
below follow), and the release order, "Wait for the Windows fix (Recommended)" (row W26: `v1.7.1` is cut after this
phase is committed). Phase 5 ran on the coordinator's brief of the same day. The phase's files also take
`docs/decisions/0008-MADR-redesign-the-list-tools-middleware-under-the-complexity-limit.md` (its Amendment of
2026-12-22: rows L18 and L22) and `internal/handler/proxy_align_session_test.go` (W6's and W17's new tests).
Every gate run below is on a scratch clone of HEAD with only this phase's files copied in (W23), never on the shared
working tree.

**Files.** `internal/db/store_close_recover_test.go` (W1, W16); `internal/handler/list_tools_characterization_test.go`
(W2 to W5); `internal/handler/output_schema_align_test.go` and `required_fields_test.go` (W7, W8); under option 1
`internal/handler/proxy_handlers.go`, `list_tools_handler.go` and `align_tools_helpers.go` (W2, W5, W6, W17);
`internal/client/connector_test.go`, `manager_test.go` and one new helper file `internal/client/session_fixture_test.go`
(W9 to W12a); `internal/client/health_monitor.go`, `health_monitor_test.go` and `manager.go` (W27, pass 2);
`scripts/test_fault_scan.py`, `scripts/test_fault_scan_test.py`, `scripts/testdata/test_fault_scan/`,
`scripts/plants/0052-test-fault-scan.json` (W14, W24, and W27's three plants); `.github/workflows/ci.yml`,
`scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py` (W15); this pair; the 0058 PLAN's note is already
written.

1. **Re-ground (read only).** Re-read every line Amendment 1 cites at the HEAD found; a difference stops the phase.
   Make the scratch clone (W23) and record its `git status --porcelain`.
2. **The guard first (W14, W24).** Write `test_fault_scan_test.py` and its strace-log and Go-source fixtures; run it
   against no scanner: every case FAILs. Write `test_fault_scan.py` until every case is `ok` on this macOS machine.
   `python3 scripts/test_fault_scan.py --static` on the unchanged tests: a `FAIL static` line for each of W1's call and
   W9 to W12a's literals, exit 1. On the Linux machine, `run-on-host --need linux --no-wsl -- python3
   scripts/test_fault_scan.py` on the clone before the rewrites: `ok selftest`, then the 12 faults of W-F1, exit 1;
   record its wall time (W25). Those runs are the guard's failing inputs.
3. **The rewrites (W1, W3, W4, W7 to W12a; under option 1 W2, W5, W6 and the production guards).** For each row, the
   plant the MADR names runs on a scratch copy and FAILs its test, with the line recorded; then the tests pass on this
   macOS machine for each changed package, one package at a time.
4. **The scan on the built clone.** `run-on-host --need linux --no-wsl -- python3 scripts/test_fault_scan.py`: `ok
   selftest`, `ok scanned <n> test binaries`, no `FAIL fault`, exit 0; `--static` exit 0. Then the same on a copy with
   W1's leg restored to `derefNil(nil)`: `FAIL fault internal/db TestPanicOrigin_NamesTheRaisingFunction SIGSEGV NULL`,
   exit 1; and `--static` on a copy with `connector_test.go:83` restored: `FAIL static`, exit 1.
   `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0052-test-fault-scan.json`: every case
   CAUGHT.
5. **CI wiring (W15, W25).** If the `go` job's last green duration plus step 2's scan time exceeds 20 minutes, stop
   (a deviation, the owner first). Otherwise: contract plants first in `ci_contract_check_test.py`, seen FAILing against
   the unchanged checker; then the step in `ci.yml` and the case `test-fault-scan-step`; `ci_contract_check_test.py` and
   `ci_contract_check.py` exit 0; `scripts/plants/0045-ci-contract.json` and `scripts/plants/0048-fleet-move.json` still
   CAUGHT, through `run-on-host`. `actionlint .github/workflows/ci.yml` exit 0.
6. **Windows and race (W19 to W21).** `run-on-host --need windows -- go test -count=1 -tags magictoolstestseam
   ./internal/handler/... ./internal/db/... ./internal/config/... ./cmd/mcp-server-magictools ./internal/client/...`:
   exit 0. `run-on-host --need linux --no-wsl --race -- go test -race -count=1 -tags magictoolstestseam` over the same
   packages: exit 0, no `DATA RACE`. `run-on-host --need linux --no-wsl --race -- env GOMAXPROCS=2 go test -race -count=50
   -tags magictoolstestseam ./internal/client/...`: exit 0, no `DATA RACE`. *(Pass 2, 2026-12-22: before this repeat,
   row W27's memory-reader seam, test first and with its three plants; the repeat also once on this macOS machine
   through `run-heavy`.)*
7. **Lint and records (W22).** `gofmt -l` on the changed Go files; `go vet` and `golangci-lint run -c .golangci.yml` over
   the changed packages with `GOOS` linux, darwin and windows; `python3 scripts/check_records.py --check-all`;
   `npx --yes markdownlint-cli2@0.23.2`. Stage nothing; write the staging list from `git status --porcelain`.

Exit: no blocker; every decided W row tested and its plant CAUGHT; the scan and `--static` exit 0 on the built clone and
exit 1 on their planted copies; the Windows and race runs exit 0.

## Rollback

Before a commit the owner reverts the named files. After a commit, a revert commit of the phase. Reverting Phase 2
alone leaves the helper inert (nothing calls it) and restores CC3's four triples; reverting Phase 1 alone breaks Phase
2's steps, so Phase 2 is reverted first. Nothing here changes Go code, release assets or the live service. A re-run
already started by the workflow is a normal GitHub re-run attempt and needs no undo.

**Trigger to roll back:** any re-run of a run whose failure was not D1's exact shape, or of a run that was not its ref's
newest, seen in C3's summaries. That is the masking or the cancellation the ruling and R11 forbid; one case is grounds to
disable the workflow and re-decide, not to tune.

## Completion Criteria

| Criterion | Phase | State |
| :--- | :--- | :--- |
| T7 confirmed decided; every cited line re-grounded; GitHub's behaviour (a) to (f) confirmed | Phase 0 | accepted |
| The helper's every case `ok`, each seen failing first; every T3 plant CAUGHT; three hosts green; T6's three outputs | Phase 1 | accepted |
| 0045's Phase 15 committed first; `windows-cpu-step` and `rerun-workflow-pinned` `ok` on the tree and FAIL on every plant; the CC3 triple added with its plant; the checker plants and 0045's and 0048's plant files CAUGHT; actionlint and pin check exit 0 | Phase 2 | accepted |
| T7's throwaway-branch runs observed (fatal re-run once; ordinary failure not re-run), run ids recorded, with C3's summary | Phase 3 | accepted |
| The retry removed in the pin-move commit | Phase 4 | deferred to X1 |
| Amendment 1: no test takes a hardware fault (the scan exit 0, its plant exit 1); every decided W row tested; Windows and race runs green | Phase 5 | built 2026-12-22 in two passes, uncommitted; ~~stopped on W21's `-count=50` repeat, a pre-existing failure (deviation open, execution record)~~ pass 2 closed W21's repeat by row W27 (exit 0 on the Linux machine and this macOS machine); `v1.7.1` waits for its commit (W26) |

## Execution Record

Nothing has run. Each phase's passes are numbered here as they run, with their commands, exits and outputs, and a dated
entry for every deviation.

- **2026-12-15, record pass 2 (records only).** The owner ruled M1, D8 and K3; the PLAN follows them: R3's
  `--failed`, D8's fixtures and plants, P2 as a hard stop and K3's one branch. The review's cases added R11, K2a, the
  X2 split, X3 in the pin-move commit, D7's two stages, plants for R5, R7, D2, D7, R10, R11 and the ruling, the
  positive `rerun-once` fixture, and the re-run of `scripts/plants/0045-ci-contract.json`. Re-grounded at `ff49ad7`:
  F9 to F12, D6's `--allow-escape-sequences`, T2's source moved to the API log, T6's three outputs, and T7 opened.
- **2026-12-15, record pass 3 (records only).** The owner ruled T7 ("Throwaway branch (Recommended)") and accepted the
  pair ("Accept; I commit (Recommended)"). Phase 0 step 1 and Phase 3 step 2 follow the throwaway-branch proof; the
  dispatch-on-49569239014 text is dropped, and run 49569239014 stays T6's read-only dry run. Status `accepted`.
- **2026-12-21, a note (records only; nothing of this plan ran).** The `v1.7.0` tag's CI run 50961565408 on `12cb783`
  failed in Go (windows/amd64), step "Test", in D1's shape: the blocks of `internal/client`, `internal/db` and
  `internal/handler` each hold `fatal error: exception dispatched below goroutine stack bottom`, then `fatal error:
  unsafe.Slice: len out of range`, `panic during panic` (with `runtime.panicunsafeslicelen` in the runtime stack) and
  `stack trace unavailable`, under Go 1.27.5. No retry ran because none exists: Phases 1 to 3 never ran, so there is no
  `scripts/windows_runtime_fatal.py` and no rerun workflow (`.github/workflows/` holds `ci.yml` only; `git log` finds
  only this pair's records commit, `f7aa23c`). Had it been built, D8 would still have refused this run: Smoke
  (linux/amd64) and Smoke (windows/amd64) failed too (0045's pass 7, E26). Locally, `go test -count=1 ./...` passed
  natively on both Windows laptops (at a clean clone of `12cb783` on the laptop of report 0051's section 4, exit 0,
  every package `ok`; on the other laptop over the working tree, `internal/client`, `internal/db` and
  `internal/handler` `ok`), consistent with F3: the fatal needs an AMX host, and neither laptop is inferred to be one
  (the other laptop's CPU was not read). This plan's
  rows and phases are unchanged; whether to build it before the next tag is the owner's.
- **2026-12-21, owner ruling (records only).** Asked how a recurrence of the go1.27.5 Windows runtime fatal should be
  handled for `v1.7.1`, the owner ruled "Re-run failed jobs by hand (Recommended)". If the fatal recurs on the
  `v1.7.1` tag run, the coordinator re-runs just the failed Windows job once, on the owner's word that turn. This plan
  stays unbuilt: Phases 1 to 3 are not started, and no retry workflow is added for `v1.7.1`.
- **2026-12-22, Amendment 1 drafted (records only).** The owner ruled on 2026-12-21, verbatim: "Windows, fix the test
  then to work around the bug". The MADR gains Amendment 1 (rows W0 to W22) and this PLAN Phase 5. Evidence: the fault
  scan of every test binary of both modules on the Linux machine, under `strace -f`, at HEAD `906746b` with the working
  tree: its self-test `ok` (one fault, in the planted dereference's test, none in the explicit panic's), then 12
  SIGSEGV faults: `internal/client` 4 (`TestEvictInactive`, `TestDisconnectSetsDesiredStateOnDelete`, `TestEvictLRU`,
  `TestLRUEviction`, address `0x8`), `internal/db` 1 (`TestPanicOrigin_NamesTheRaisingFunction`, `NULL`),
  `internal/handler` 7 (rows L18 and L19 `0x30`, L20 `0x20`, L22 `0x18`, `TestAlignServesOutputSchema`,
  `TestAlignTools_SessionlessWithSchema` and `TestS1_MissingRequiredRejected_AlignInline` `0x20`); `fleet/` none. The
  same run's `go test` exit 1 is `internal/testsafety` `TestModuleSafety`, a pre-existing failure on another stream's
  uncommitted `fleet/cssa/` files (MADR W-F6), also seen on this macOS machine. No code was changed.
- **2026-12-22, record pass 2 (records only).** A fresh read-only reviewer read the amendment for missing cases. Its
  verdict, "FIX REQUIRED", named one blocker (the scan's gate could not pass on a tree holding another stream's failing
  test: W23), four majors (W1's frame is `runtime.panicBounds64`, not `goPanicIndex`, and its plant was vacuous; W7 and
  W8 can be decided with a zero `ServerSession`; option 1 missed `align_tools_helpers.go:223-229`; the guard's blind
  spots: W24) and five minors (the `si_code` and pid filters and per-binary vacuity in W14; CI time, W25; the
  `-count=50` repeat for `internal/client`, W21; 13 Windows-only files, not 12). Each is now a row or a corrected row,
  and Phase 5 follows them. Open rows W2, W5, W6 and W17 go to the owner; Phase 5 does not start until they are ruled.
- **2026-12-22, record pass 3 (records).** The owner ruled, verbatim: on W2, W5, W6 and W17, "Guard the nil in
  production (Recommended)"; on the release order, "Wait for the Windows fix (Recommended)". The MADR records both
  (rows W2, W5, W6, W17 decided, W26 added); no row of Amendment 1 is open. Rows L18 and L22 of
  `0008-MADR-redesign-the-list-tools-middleware-under-the-complexity-limit.md` change outcome by that record's
  Amendment of 2026-12-22, which quotes the ruling.
- **2026-12-22, Phase 5 pass 1 (built, uncommitted, nothing staged).** HEAD `00c984f`. Every gate ran on a scratch
  clone of HEAD with only this phase's files copied in (W23); its `git status --porcelain` listed exactly the 18 paths
  of the staging list below that are not records (13 modified, 5 untracked: `internal/client/session_fixture_test.go`,
  `scripts/plants/0052-test-fault-scan.json`, `scripts/test_fault_scan.py`, `scripts/test_fault_scan_test.py`,
  `scripts/testdata/`). Hosts are named by kind only.
  - **Step 1, re-ground.** `git diff --stat 906746b 00c984f` over `internal/handler`, `internal/client`, `internal/db`,
    `internal/util`, `.github`, the contract scripts and `fleet` is empty, so every line Amendment 1 cites holds at
    `00c984f`; each was read again (the test sites, `list_tools_handler.go:40-44,70-71,120,139-144`,
    `proxy_handlers.go:89-95`, `align_tools_helpers.go:223-229`, `io_helpers.go:77-84`, `s3fifo.go:60,108-110`,
    `connector.go:138,146`, `ci.yml:30,134-140`).
  - **Step 2, the guard first.** `test_fault_scan_test.py` and its fixtures with no scanner: all 18 cases FAIL
    (`ModuleNotFoundError`; `no-strace` exit 2). With `scripts/test_fault_scan.py`: 18 of 18 `ok` on this macOS
    machine (two cases beyond the row's list: `selftest-gates`, `static-not-test-file`; the MADR's W14 and W24 rows name
    them). `--static` on the unchanged tests (a pristine clone): exit 1 with exactly W1's call and W9 to W12a's six
    literals (`connector_test.go:83,88,110,158`, `manager_test.go:25,85`, `store_close_recover_test.go:417 nil-arg
    derefNil`). The scan on the Linux machine over that clone: `ok selftest`, then the 12 faults of W-F1 (the same
    tests and addresses), `go test` exit 0 (the clone holds no `fleet/cssa/`), exit 1; wall time 73 s. A signal
    counts as a fault on `SEGV_*`, `BUS_*`, `FPE_*`, `ILL_*` and also `SI_KERNEL` (a kernel-raised general protection
    fault is a hardware fault too); `SI_USER`, `SI_TKILL` and `SI_QUEUE` do not.
  - **W25.** The `go` job of the last green CI run (50957345985) took 439 s; 439 + 73 is under 20 minutes, so W15's
    step went in.
  - **Step 3, red then green.** With the rewritten tests on base production code, `internal/handler`: L18 FAILs
    (`list_tools_characterization_test.go:510: tools = [], want [a b]`), L22 FAILs (`:590: tools = [], want
    [sync_servers … generate_audit_report]`), `TestSafeSessionID_NilSessionGuarded` FAILs (`proxy_align_session_test.go:74:
    safeSessionID recovered a panic instead of guarding the nil: … panic="runtime error: invalid memory address or nil
    pointer dereference"`), `TestAlignTools_WrongTypedSessionCacheSkipped` FAILs (`:112: AlignTools with a wrong-typed
    session cache failed: align_tools internal error: runtime error: invalid memory address or nil pointer
    dereference`); L19, L20 and W7's and W8's tests pass (their behaviour does not change). `internal/db` and
    `internal/client` pass at base. With the four guards: `go test -count=1` of `internal/handler`, `internal/db` and
    `internal/client` each `ok` on this macOS machine (`internal/client` 6 s, from 24 s: the evicted sessions now
    close instead of waiting out the close timeout).
  - **The plants**, `scripts/plants/0052-test-fault-scan.json`, 24 cases: every W row's production or test plant (W1 to
    W12, W16, W17) and the scanner's checker plants (W14: the fault count ignored, the binary count check removed, the
    `=== RUN` check removed, the `si_code` filter removed, the pid filter removed, the self-test skipped; W24: each of
    the three shapes disabled, and shape (c) ignoring the nil check). `run-on-host --need linux --no-wsl -- python3
    scripts/plant.py scripts/plants/0052-test-fault-scan.json`: exit 0, `24/24 plants caught`. Pass 1's W4 plant
    (`reflect.ValueOf(...).IsNil()` on any session) was caught for the wrong reason (it panicked on L10's struct
    session); it now tests pointers only and is caught by L19 (`list_tools_characterization_test.go:527`, the static
    inventory where the empty list was due) and L20 (`:542`, two tools, `a` and the active-session cache's `act`),
    both seen in a separate run of the planted copy on this macOS machine.
  - **Step 4, the scan on the built clone.** Linux machine: `ok selftest`, `ok scanned 24 test binaries` (root),
    `ok scanned 10 test binaries` (fleet), no `FAIL fault`, exit 0, 63 s. `--static`: `ok static: 315 test files`,
    exit 0. On a planted copy (W1's leg restored to `derefNil(nil)`, `safeSessionID`'s guard removed,
    `connector_test.go:83` restored): the scan prints `FAIL fault internal/db TestPanicOrigin_NamesTheRaisingFunction
    SIGSEGV NULL`, `FAIL fault internal/handler TestAlignTools_SessionlessWithSchema SIGSEGV 0x20` and two in
    `TestSafeSessionID_NilSessionGuarded`, then `FAIL gotest: go test exited 1`, exit 1; `--static` prints `FAIL static
    internal/client/connector_test.go:83 client-session-zero-value` and `FAIL static
    internal/db/store_close_recover_test.go:431 nil-arg derefNil`, exit 1.
  - **Step 5, CI wiring (W15).** Contract plants first: with the new `ci.yml` and test file and the unchanged checker,
    `ci_contract_check_test.py` exit 1: `FAIL case-present test-fault-scan-step` and all seven new plants `exit 0, no
    FAIL test-fault-scan-step line` (the step removed, renamed, its scan, tests or `--static` dropped, its scan made
    `|| true`, its `set -euo pipefail` dropped). With the case: `ci_contract_check_test.py` exit 0 (141 `ok`),
    `ci_contract_check.py` exit 0 with `ok test-fault-scan-step`. `scripts/plants/0045-ci-contract.json`: exit 0,
    `27/27 plants caught` (a Windows laptop through `run-on-host --need any`). The 13 cases of
    `scripts/plants/0048-fleet-move.json` that edit `ci.yml` or the contract checker, or run it (the only ones this
    phase's files can reach), filtered into a scratch case file: exit 0, `13/13 plants caught` (this macOS machine,
    through `run-on-host`); the other 51 cases edit and run nothing this phase changed. `actionlint
    .github/workflows/ci.yml` exit 0.
  - **Step 6, Windows and race.** `run-on-host --need windows -- go test -count=1 -tags magictoolstestseam
    ./internal/handler/... ./internal/db/... ./internal/config/... ./cmd/mcp-server-magictools ./internal/client/...`
    on a native Windows laptop: exit 0, all five `ok`. `run-on-host --need linux --no-wsl --race -- go test -race
    -count=1 -tags magictoolstestseam` over the same packages: exit 0, all five `ok`, 0 `DATA RACE`.
    `GOMAXPROCS=2 go test -race -count=50 -tags magictoolstestseam ./internal/client/...`: **exit 1, a stop (see the
    deviation below)**, 0 `DATA RACE`, on this macOS machine and on the Linux machine alike: `--- FAIL:
    TestMonitorResources_Empty` with `panic: Orchestrator self-watchdog: memory limit exceeded: 2184167424 bytes`
    (macOS, 143 s) and `2161172480 bytes` (Linux, 211 s).
  - **Deviation, 2026-12-22, ~~open~~ resolved in pass 2 (W27): W21's repeat cannot pass.** `TestMonitorResources_Empty`
    (`internal/client/health_monitor_test.go:12-18`) calls `MonitorResources`, which reads the test process's own RSS
    and panics above the production limit of 2 GiB (`health_monitor.go:341,365`). Under `-race -count=50` the
    package's process passes 2 GiB. Not caused by this phase: the same run with this phase's five rewritten tests
    skipped (`-skip`) fails the same way (`2204532736 bytes`, this macOS machine, 150 s), and a leak probe on a scratch
    copy (five rounds of 52 fixture sessions, evicted and cleaned up) left the goroutine count at 6 before and after
    and 3 MiB of heap. At base the repeat cannot be run at all: it hits go test's 10-minute timeout (`panic: test timed
    out after 10m0s`, 601 s), because the faulting `Close` makes each eviction wait out the close timeout. W21's
    `-count=1` race run passes. The resolution goes to the owner; nothing was changed for it. *(2026-12-22: the owner
    ruled "Inject the memory reader (Recommended)"; MADR row W27; built in pass 2 below.)*
  - **Step 7, lint and records.** `gofmt -l` over `internal/db`, `internal/handler`, `internal/client`: empty. `go vet
    -tags magictoolstestseam` and `golangci-lint run -c .golangci.yml` over those packages for `GOOS` linux, darwin and
    windows: six exits 0. The repository has no pre-add wrapper. `python3 scripts/check_records.py --check-all` exit 0.
    `npx --yes markdownlint-cli2@0.23.2` exit 1 with two findings, both in the uncommitted
    `0056-PLAN-remove-the-execute-pipeline-and-dag-orchestration.md` (MD040 at :30, MD043 at :139), another stream's.
  - **Not done here.** No commit, no staging; the coordinator commits. `TestModuleSafety` fails on `fleet/cssa/`
    (W-F6: rule B at `fleet/cssa/boundary_test.go:415` and `fleet/cssa/runtimemetrics/runtime_linux.go:20`), which HEAD
    `60251a5` committed during this pass; it passes on the clone of `00c984f`. Until that is fixed, the scan's
    `go test` in CI exits 1 (`FAIL gotest`) as the job's own Test step does. W13's darwin-only live helper is out of
    scope. The three-host suite before a push is the coordinator's.
- **2026-12-22, record pass 4 (records).** The owner ruled the pass 1 deviation, verbatim: "Inject the memory reader
  (Recommended)". MADR row W27 records it with its tests and plants; this phase's files gain
  `internal/client/health_monitor.go`, `health_monitor_test.go` and `manager.go`.
- **2026-12-22, Phase 5 pass 2 (built, uncommitted, nothing staged).** HEAD `65e97c7`. Pass 1's files are unchanged;
  pass 2 adds W27 and its plants only. Every gate ran on a new scratch clone of `65e97c7` with only this phase's files
  copied in (W23): its `git status --porcelain` lists 21 paths, pass 1's 18 (13 modified, 5 untracked) and this
  pass's three, `internal/client/health_monitor.go`, `health_monitor_test.go` and `manager.go`.
  - **Re-ground.** `git diff --stat 00c984f 65e97c7 -- internal .github scripts go.mod` lists only
    `scripts/check_catalog_schemas.py`, `scripts/check_catalog_schemas_test.py` and `scripts/plants/0046-cs1.json`
    (another stream's); `health_monitor.go` and `health_monitor_test.go` are as pass 1's deviation cites them. A second
    caller of the self-watchdog was found: `TestHealthMonitor_Lifecycle` runs `MonitorResources` on
    `StartHealthMonitor`'s first tick, so W27 gives it the fake reader too.
  - **Fragile at base.** Pass 1's repeat: `--- FAIL: TestMonitorResources_Empty (0.00s)` and `panic: Orchestrator
    self-watchdog: memory limit exceeded: 2184167424 bytes [recovered, repanicked]` (this macOS machine), `2161172480
    bytes` (the Linux machine).
  - **Test first, red.** The rewritten `TestMonitorResources_Empty`, new `TestMonitorResources_SelfWatchdogLimit` and
    `TestMonitorResources_ProductionReader`, on base production code: `[build failed]`,
    `health_monitor_test.go:48:3: unknown field rssReader in struct literal of type WarmRegistry` and `:87:31: m.rss
    undefined`. With the field and `rss()` added but `MonitorResources` still calling `util.GetRSS`: exit 1,
    `health_monitor_test.go:52: memory reader calls = [], want exactly one, for this process (pid …)` and `:74: a
    footprint one byte over the limit: recovered <nil>, want the panic "Orchestrator self-watchdog: memory limit
    exceeded: 2147483649 bytes"`.
  - **Green.** `MonitorResources` reads through `rss()` (`health_monitor.go:340`); the field is
    `manager.go:109`, the accessor `health_monitor.go:309-314`, after `clock`/`clk()` and `pingTimeout`. The four tests
    pass; `go test -count=1 ./internal/client/` `ok` (3.6 s) on this macOS machine. The limit (`:350,354`) and the
    panic (`:374`) are unchanged.
  - **The plants**, three cases appended to `scripts/plants/0052-test-fault-scan.json` (27 in all):
    `readRSS := util.GetRSS` (the test reads real process memory again), caught by `TestMonitorResources_Empty`
    (`:52`, calls `[]`); `rss()`'s default a reader that returns 0, caught by `TestMonitorResources_ProductionReader`
    (`:88: NewWarmRegistry: the memory reader is not util.GetRSS`); the limit compared with `>=`, caught by
    `TestMonitorResources_SelfWatchdogLimit` (`:69: a footprint of exactly the limit (2147483648 bytes) panicked`).
    `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0052-test-fault-scan.json` on the
    Linux machine: exit 0, `27/27 plants caught`.
  - **The first plant under W21's repeat.** A copy of the clone with `readRSS := util.GetRSS`, `run-heavy -- env
    GOMAXPROCS=2 go test -race -count=50 -tags magictoolstestseam ./internal/client/...` on this macOS machine: exit 1
    (146 s), 0 `DATA RACE`: 32 iterations FAIL `TestMonitorResources_Empty` (`:52`) and `…_SelfWatchdogLimit`
    (`:74`), then the 33rd dies of the real footprint, `panic: Orchestrator self-watchdog: memory limit exceeded:
    2186248192 bytes [recovered, repanicked]`: the defect pass 1 met.
  - **W21's repeat.** `GOMAXPROCS=2 go test -race -count=50 -tags magictoolstestseam ./internal/client/...`:
    `run-on-host --need linux --no-wsl --race` on the Linux machine, exit 0, `ok` 257.9 s, 0 `DATA RACE`; `run-heavy`
    on this macOS machine, exit 0, `ok` 234.9 s, 0 `DATA RACE`.
  - **Windows.** `run-on-host --need windows -- go test -count=1 -tags magictoolstestseam ./internal/handler/...
    ./internal/db/... ./internal/config/... ./cmd/mcp-server-magictools ./internal/client/...` on a native Windows
    laptop: exit 0, all five `ok`.
  - **Lint and records.** `gofmt -l` over `internal/client`, `internal/db`, `internal/handler`: empty. `go vet -tags
    magictoolstestseam` and `golangci-lint run -c .golangci.yml` over those packages for `GOOS` linux, darwin and
    windows: six exits 0. `python3 scripts/check_records.py --check-all` exit 0. markdownlint: below.
  - **Not done here.** No commit, no staging. `internal/testsafety` `TestModuleSafety` was not run: it fails at HEAD on
    `fleet/cssa/` (W-F6), another stream's, handled separately; every gate above ran per package. W21's `-count=1`
    race run of the five packages is pass 1's and was not repeated: pass 2 changes only `internal/client`, whose
    `-count=50` race run above covers it.
