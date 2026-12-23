---
status: in-progress
date: 2026-12-23
associated-madr: "0059-MADR-ignore-console-wrapping-in-the-powershell-installer-test.md"
---

# Implement: make the PowerShell installer test ignore console line wrapping

Associated MADR: [0059-MADR-ignore-console-wrapping-in-the-powershell-installer-test.md](0059-MADR-ignore-console-wrapping-in-the-powershell-installer-test.md).
Row ids (W1 to W11) and fact ids (F1 to F4) are that record's.

## Goal

`scripts/install_ps1_test.py` finds an expected phrase whole when PowerShell has wrapped it over lines, under either
shell and at any break position, and still requires it.

## Scope

- `scripts/install_ps1_test.py`: `unwrap()`, its use in `check_common`, `--self-test`, `--work-pad`.
- Records: this pair; `docs/README.md` rows (given as a patch; the working copy belongs to other work).

Not in scope: `scripts/install.ps1` and its message; `scripts/installer_fixtures.py`; the other cases; W6 (a break
inside a word) and W7 (a phrase across two real lines).

## Grounding Reference

At HEAD (2026-12-23): `scripts/install_ps1_test.py`, `check_common` (the `expect_text` and `reject_text` loops search
`run.output`) and the `Case("prev-running", "R12", ...)` line (expects `still running`, `service stop`, `update`);
`scripts/install.ps1:322` (the `throw` whose message wraps).

## Prerequisites

- The owner's ruling, 2026-12-23, "Small record: ignore wrapping (Recommended)"; the MADR is accepted on it.
- A Windows laptop with PowerShell 7 and 5.1, reached through `run-on-host --host <laptop> --need windows`.

## Phase 1: the harness

1. Re-ground: the Grounding Reference at HEAD.
2. Red: on the laptop of F1, run the case before the fix: `FAIL prev-running: R12: output lacks 'service stop'`
   (done 2026-12-23). The harness change adds `--work-pad` and `--self-test`; a scratch copy with `unwrap()` returning
   its input is the pre-fix harness with those options, and the sweep `--work-pad 0-40 --case prev-running` on it is
   the forced-position red.
3. Fix: `unwrap()` (W1 to W3), used for both phrase lists in `check_common`.
4. Self-test: one test per row W1 to W3 and W9; `--work-pad` for W4.
5. Plants, each on a scratch copy of the fixed harness, each caught by `--self-test`:

   | Row | Plant |
   | :--- | :--- |
   | W1 | `unwrap()` returns its input |
   | W1 | the gutter is not stripped |
   | W2 | the unwrapped words are sorted in reverse order |
   | W2 | `unwrap()` returns a string holding every expected phrase |
   | W3 | the same plants as W1 (the reject check shares `unwrap()`) |

6. Gates (below).

Exit: no blocker; every decided row tested; plants caught.

## Verification

- `python3 scripts/install_ps1_test.py --self-test`, exit 0; and on each plant, exit 1.
- `python3 -m py_compile scripts/install_ps1_test.py`.
- On the laptop: the sweep `--work-pad 0-40 --case prev-running` on the pre-fix scratch copy (red) and on the fixed
  harness (green); the full harness `--shell pwsh` and `--shell powershell`.
- `make check-records` and `make markdownlint` on a scratch clone of HEAD holding only this pair, the harness and the
  README rows.

## Rollback

A test-harness change: revert the one file. No product code, no service, no release.

## Completion Criteria

| Criterion | Phase | State |
| :--- | :--- | :--- |
| every decided row tested and seen failing first; plants caught | Phase 1 | done 2026-12-23, pass 1 |
| the sweep red before the fix, green after, on the laptop | Phase 1 | done 2026-12-23, pass 1 |
| the full harness green on both shells on the laptop | Phase 1 | done 2026-12-23, pass 1 |
| record checks pass on a scratch clone | Phase 1 | done 2026-12-23, pass 1 |

## Execution Record

### Phase 1, pass 1 (2026-12-23)

- Red, natural width, laptop of F1: `FAIL prev-running: R12: output lacks 'service stop'`, exit 1.
- Red, forced positions: pre-fix scratch copy, `--work-pad 0-40 --case prev-running`: 35 ok, 6 FAIL (pads 0 to 5),
  exit 1.
- Green, fixed harness, same sweep: 41 ok, 0 FAIL, exit 0.
- Self-test: 9 ok, exit 0. Plants: the four above each exit 1 under `--self-test`
  (`identity`: `self-wrap-widths`, `self-captured`, `self-plain-lines-join`, `self-reject-wrapped`; `sorted-words`: the
  same four; `no-gutter-strip`: `self-wrap-widths`, `self-captured`, `self-reject-wrapped`; `always-true`:
  `self-missing-phrase`, `self-plain-lines-join`). `self-word-order` could not fail and is replaced in pass 2.

### Phase 1, pass 2 (2026-12-23): the code review's four gate defects

- W10: `pad_list` raises on LOW above HIGH, a negative value and `1-`, so `main` prints a `FAIL harness` line and exits 2
  (before: `--work-pad 5-3` ran nothing and exited 0).
- W11: `self-check-common-expect`, `-reject` and `-missing` run `check_common` on a fake `Run` with wrapped output.
- W2: `self-word-order` (which could never fail) is replaced by `self-word-order-kept`.
- Mutants, each exit 1 under `--self-test`: `flat = run.output` in `check_common` (caught by `self-check-common-expect`,
  `self-check-common-reject`); words sorted ascending and descending (caught by `self-word-order-kept` and others);
  the empty pad range (`self-pad-refuses-5-3`); `unwrap()` returning its input; the gutter not stripped.
- Record accuracy: the MADR says the width probe did not run; W5 and F4 are marked as an assumption with a follow-up
  and open question (a).
- Gates: `--self-test` 18 ok, exit 0; `py_compile` exit 0; records on a scratch clone of HEAD with only these files and
  the README rows: `check_records.py --check-all` exit 0 and `markdownlint-cli2@0.23.2` exit 0.
- Full harness on the laptop: the pass 1 file ran 38 passed, 0 failed under pwsh (exit 0) and under 5.1 (exit 0). The
  pass 2 file's changes touch only the self-test, `pad_list` and the `--work-pad` error path; its re-run on the laptop
  was queued behind another job for over 25 minutes and had not started when this entry was written.
- Not measured: PowerShell 5.1's wrapping (F4).
