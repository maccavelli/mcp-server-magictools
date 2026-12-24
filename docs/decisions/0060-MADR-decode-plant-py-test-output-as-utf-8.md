---
status: accepted
date: 2026-12-24
decision-makers: repository owner
consulted: "scripts/plant.py and scripts/plant_test.py at HEAD; a run of a command case printing byte 0x81 on a Windows laptop (Python 3.14, UTF-8 mode off, preferred encoding cp1252); go-shared 0005-MADR-plant-py-decoding-and-multi-row-tags.md"
informed: "the fleet coordinator"
---

# Decode plant.py's test output as UTF-8 with replacement

## Context and Problem Statement

`scripts/plant.py` runs each case's command with `subprocess.run(..., text=True)` and no `encoding` (`run_test`, line 278 at HEAD). On Windows that decodes the child's output with the code page. A byte the code page cannot map ends the run: HFSC's plant runs (0044) hit `UnicodeDecodeError`, then `TypeError` in `judge_command`, and were worked around with `PYTHONUTF8=1`.

The owner's ruling, 2026-12-24, on go-shared's record 0005-MADR-plant-py-decoding-and-multi-row-tags.md (the investigation found the crash in this repository's copy): "Fix both copies (Recommended)". The option read: "go-shared: switch stdout/stderr to UTF-8 in main (~3 lines) with a self-test run under PYTHONUTF8=0, red first. magictools: a small record to decode with replacement at plant.py:278, with a probe test. Both tested on mac419." This record is the magictools half.

**Facts.**

* **F1 [observed, Windows laptop, UTF-8 mode off].** A command case printing byte 0x81 ended in `UnicodeDecodeError: 'charmap' codec can't decode byte 0x81` from the subprocess reader thread, then `TypeError: unsupported operand type(s) for +: 'NoneType' and 'str'` in `judge_command` (`result.stdout` is None). Exit 1 with a traceback.
* **F2 [read].** `main` prints each case's detail (`print(f"{'CAUGHT' ...} {case.name}: {detail}")`), and the detail is decoded test output. With replacement decoding it can hold U+FFFD or any non-ASCII text, which a narrow stdout code page cannot encode: the go-shared print-path defect is present here too.
* **F3 [read].** `plant_test.py` wrote its fixtures with `write_text` (CRLF on Windows), so every case whose anchor ends in `\n` failed there with `anchor occurs 0 times` (16 of 47 tests on the Windows laptop before this change). Pre-existing; fixed here because the new probe cases must run there.

## Decision Drivers

* A byte the test prints must not stop a plant run.
* The report must print whatever the decoded output holds.
* A test must fail on the old tool before the fix.

## Considered Options

* **A.** Decode the child's output as UTF-8 with `errors="replace"` and make stdout and stderr UTF-8 with `errors="replace"` in `main`.
* **B.** Retire this copy and run go-shared's `plant.py`.
* **C.** Leave it; run with `PYTHONUTF8=1`.

## Decision Outcome

Chosen option: "A", because it is the owner's ruling and the smallest change: two edits in `plant.py`.

* A is good, because a stray byte shows as a replacement character in the report and the case is still judged.
* B is bad, because this copy carries `command` / `expect` / `goos` / `--union` behaviour (0048-MADR G22) that go-shared's tool is not known to cover; retiring it is a larger decision for its own record.
* C is bad, because it relies on every caller's environment.

### State table

| ID | Condition | Outcome | Test |
| :--- | :--- | :--- | :--- |
| D1 | a command case's output holds a byte the host code page cannot decode (0x81) | decided 2026-12-24: the case is judged; the byte shows as U+FFFD; exit 0 when CAUGHT | `byte-0x81-output-is-caught` in `scripts/plant_test.py`, with the decode locale forced to ASCII (`LC_ALL=C`, `PYTHONCOERCECLOCALE=0`, `PYTHONUTF8=0`); red on the laptop and on macOS before the fix |
| D2 | the decoded output holds text a narrow stdout cannot encode (`€`, `日`) | decided 2026-12-24: printed as UTF-8; no `UnicodeEncodeError` | `non-code-page-text-is-reported`, with `PYTHONIOENCODING=cp1252`; red on macOS before the fix; with `reconfigure` removed in a scratch copy it fails again |
| D3 | `main`'s stdout or stderr has no `reconfigure` (a test's captured stream) | decided: skipped | none (a guard) |
| D4 | the remaining cases | decided-unchanged | the 47 existing tests |
| D5 | the test fixtures on Windows | decided: written LF (`newline=""`), so the anchors match | the full `plant_test.py` run on the laptop, 49 ok |

## Consequences

* Good, because a plant run on Windows no longer needs `PYTHONUTF8=1`.
* Bad, because a byte that is not UTF-8 shows as a replacement character: the judge searches text that differs from the child's bytes. Accepted; commands that need a byte-exact match are not expressible here before or after.

### Confirmation

`python3 scripts/plant_test.py` on macOS and on the Windows laptop, the two new tests red on the unfixed `plant.py` first.

## More Information

* `0060-PLAN-decode-plant-py-test-output-as-utf-8.md`.
* go-shared `0005-MADR-plant-py-decoding-and-multi-row-tags.md`, rows P1a and P3.
