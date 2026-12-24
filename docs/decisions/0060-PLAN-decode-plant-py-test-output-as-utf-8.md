---
status: implemented
date: 2026-12-24
associated-madr: "0060-MADR-decode-plant-py-test-output-as-utf-8.md"
---

# Implement: decode plant.py's test output as UTF-8 with replacement

Associated MADR: [0060-MADR-decode-plant-py-test-output-as-utf-8.md](0060-MADR-decode-plant-py-test-output-as-utf-8.md). Row ids (D1 to D5) and fact ids (F1 to F3) are that record's.

## Goal

A plant run on any host judges a case whose output holds an undecodable byte, and prints what it decoded.

## Scope

* `scripts/plant.py`: `run_test` decodes as UTF-8 with replacement; `main` makes stdout and stderr UTF-8 with replacement.
* `scripts/plant_test.py`: the `raw-fail` probe mode, an `env` argument, two tests, LF fixtures, a UTF-8 stdout.
* Records: this pair; `docs/README.md` rows (given as a patch; the working copy belongs to other work).

Not in scope: retiring this copy for go-shared's tool; any case file.

## Grounding Reference

At HEAD (2026-12-24): `scripts/plant.py` `run_test` (`text=True`, no encoding, line 278) and `main`; `scripts/plant_test.py` `run_plant` and `PROBE`.

## Prerequisites

The owner's ruling, 2026-12-24, "Fix both copies (Recommended)"; the MADR is accepted on it.

## Phase 1: the fix and its tests

1. Re-ground: the Grounding Reference at HEAD.
2. Red: add the two tests; run them on the unfixed `plant.py` (`git show HEAD:scripts/plant.py`).
3. Fix `run_test` and `main`.
4. Green: `python3 scripts/plant_test.py` on macOS and on the Windows laptop.
5. Plant: a scratch copy of the fixed tool with `reconfigure` skipped fails D1 and D2.

Exit: no blocker, every row tested, plants caught.

## Verification

* `python3 scripts/plant_test.py`: macOS 49 ok; Windows laptop 49 ok.
* `python3 scripts/check_records.py --check-all`; markdownlint on the two records.

## Rollback

One commit; revert it. No release.

## Completion Criteria

No blocker, D1 to D5 tested, the plant caught, the gates above exit 0.

## Execution Record

### Phase 1, pass 1 (2026-12-24)

* Red: both tests FAIL on macOS before the fix; on the laptop D1 FAILs (`TypeError: ... NoneType`). D2 passed on the laptop with the unfixed tool (cp1252 decodes those UTF-8 bytes without error), so D2's red is shown on macOS only.
* Green after the fix: 49 ok on both hosts.
* Plant (skip `reconfigure`): D1 and D2 FAIL, with a `UnicodeEncodeError` in `main`'s print.
* Deviation: 16 existing tests failed on Windows before this change (F3: CRLF fixtures); fixed in the test, as D5.
