---
status: accepted
date: 2026-12-23
decision-makers: repository owner
consulted: "scripts/install_ps1_test.py and scripts/installer_fixtures.py at HEAD; scripts/install.ps1 line 322; a run of the case on the Windows laptop whose console broke the phrase (output kept in the session's scratch); a sweep of the case over 41 scratch-path lengths before and after the fix, on the same laptop"
informed: "the fleet coordinator"
---

# Make the PowerShell installer test ignore console line wrapping

## Context and Problem Statement

`scripts/install_ps1_test.py` runs `scripts/install.ps1` under PowerShell and checks the text it printed. Case
`prev-running` (row R12 of `0027-MADR-make-the-installers-honour-the-canonical-release-contract.md`) expects
`still running`, `service stop` and `update` (`install_ps1_test.py`, the `Case("prev-running", ...)` line).

The owner's ruling, 2026-12-23, on the CSSA CS2 pass 6 question about the failing installer test:
"Small record: ignore wrapping (Recommended)". That option read: "A small magictools record so the test harness joins
wrapped lines (or sets a wide console), with a test seen failing at a narrow width first."

**Facts.**

- **F1 [observed].** On the Windows laptop whose console is narrower, `python3 scripts/install_ps1_test.py --shell pwsh
  --case prev-running` printed `FAIL prev-running: R12: output lacks 'service stop'`. The installer's message was
  right. PowerShell 7's error view had broken it as

  ```text
  | previous mcp-server-magictools is probably still running. End it (log off, or run 'mcp-server-magictools service
  | stop'), or update an installed service with 'mcp-server-magictools update'. Nothing was replaced.
  ```

  The case passed on the other Windows laptop.
- **F2 [observed].** The error view puts a gutter (a `|`, with a line number on one line) in front of every line and
  breaks the message at the console width. Where the break falls depends on the length of the paths earlier in the
  message: the same message, run from scratch directories whose names differ by one character, broke between "service"
  and "stop'" or did not. The case in a sweep of 41 scratch-path lengths broke the phrase in 6 (lengths 0 to 5) and
  passed in 35, with the check as it was.
- **F3 [read].** Every phrase check in the harness (`expect_text`, `reject_text`, `check_common`) searches
  `run.output` as one string; so any case whose phrase PowerShell wraps is open to the same failure. R12 is the one
  whose message is long enough to wrap today.
- **F4 [assumption, not measured].** PowerShell 5.1 is assumed to print a failed script's error as `At line:... char:...`
  followed by the message, wrapped at the console width with no gutter. No run has shown its wrapped output; the one
  full run under 5.1 (38 ok) passed at the natural scratch-path length. Open question (a): if 5.1 breaks a line in the
  middle of a word at a fixed column, `unwrap()` joins the halves with a space and the phrase is not found, a false FAIL
  (W6). Follow-up, not scheduled: run `--shell powershell --work-pad 0-40 --case prev-running` on the laptop and read
  any FAIL's output.

## Decision Drivers

- The test must keep requiring the phrase: the installer's wording is the contract (0027 R12).
- The cause is the console, not the installer; nothing in `install.ps1` changes.
- The check must hold for both shells and any console width, and for a break between any two words.
- A harness change needs a test that fails on the old behaviour.

## Considered Options

* **A. Join the wrapped lines before matching** (strip the gutter, trim, join with one space).
* **B. Force a wide console** for the child process.
* **C. Shorten the message or the path** so it does not wrap on the laptops tried.

## Decision Outcome

Chosen option: "A. Join the wrapped lines before matching", because it removes the cause for every width and both
shells, and a phrase must still appear word for word and in order.

* A is good, because it needs no console: the harness reads redirected pipes and the child takes its width from
  the console it inherited.
* A is good, because it covers PowerShell 5.1's unguttered wrapping with the same rule.
* B is bad, because the harness has no console of its own to size: it starts the child with redirected pipes and a
  `-File` argument list, and this record found no setting for that child's width (not probed: the one laptop probe
  planned for it did not run; the two shells would each need their own). A fix that depends on the console of the laptop it runs on is the failure this record
  removes.
* B is bad, because it hides the wrapping and checks nothing about it: the next laptop with a narrower console fails
  again.
* C is bad, because F2 shows the break moves with any path length; it fixes one laptop's run and not the next.

### State table

| ID | Condition | Outcome | Test |
| :--- | :--- | :--- | :--- |
| W1 | an expected phrase is broken between two words over two or more lines, with the error view's gutter in front of each line | decided 2026-12-23: found. `unwrap()` strips the gutter, trims each line and joins the lines with one space, and the checks search that string | `self-wrap-widths` (the message wrapped at every width 12 to 139), `self-captured` (the real break of F1), and the laptop run of `prev-running` over scratch-path lengths 0 to 40 |
| W2 | the phrase is not in the output, or its words are in another order | decided 2026-12-23: not found; the case still FAILs. The words must appear whole and in order | `self-missing-phrase`, `self-absent-phrase`, `self-word-order-kept` (two word pairs in opposite orders both stay as written); `self-check-common-missing` (a phrase not in the output is reported lacking) |
| W3 | a `reject_text` phrase is wrapped | decided 2026-12-23: found, so the case FAILs as it would unwrapped. The same unwrapping serves `expect_text` and `reject_text` | `self-reject-wrapped` |
| W4 | the case is run at a break position that failed before the fix (scratch-path lengths 0 to 5 on the laptop of F1) | decided 2026-12-23: passes. The harness gets `--work-pad N` or `LOW-HIGH`, which lengthens the scratch path so the break moves; the sweep over 0 to 40 is the forced-narrow evidence of the ruling | `--work-pad 0-40 --case prev-running` on the laptop, red before the fix (6 FAIL) and green after (41 ok) |
| W5 | PowerShell 5.1 | decided 2026-12-23 on an assumption (F4): the same `unwrap()`; no shell-specific rule. Open question (a) and its follow-up are in F4 | the full harness run with `--shell powershell` on the laptop (passes at one length; the break behaviour is not measured) |
| W6 | a word longer than the console width broken inside the word | out of scope: the phrases the cases expect are short words; a break inside a word needs a console narrower than the longest of them. `self-wrap-widths` starts at 12 columns, the longest expected word being 7 characters | none |
| W7 | two lines of real, separate output that together contain a phrase | decided 2026-12-23: accepted, as a looseness of the join. Cases that expect a phrase name a message, and the phrase and its neighbours come from one message. No case's `reject_text` is a phrase that two real lines could form | none; stated here |
| W8 | the other cases, and the harness's other checks (exit status, the final `install:` line, the leftovers) | decided-unchanged: they read `run.output` and `run.final_line()` as before | the full harness run on both shells |
| W9 | `--self-test` with no PowerShell | decided 2026-12-23: runs on any host and exits 1 on any FAIL line | `python3 scripts/install_ps1_test.py --self-test` |
| W10 | `--work-pad` is malformed, negative, empty-ended (`1-`) or has LOW above HIGH (`5-3`) | decided 2026-12-23: a `FAIL harness` line and exit 2; never an empty run that exits 0 | `self-pad-refuses-5-3`, `-x`, `-1-`; `self-pad-exit-2` (`main` returns 2) |
| W11 | `check_common` calls `unwrap()` for both phrase lists | decided 2026-12-23: a fake `Run` with wrapped output passes `expect_text`, and a wrapped `reject_text` phrase is reported | `self-check-common-expect`, `self-check-common-reject` |

## Consequences

* Good, because the test no longer depends on a laptop's console width.
* Good, because `--self-test` and `--work-pad` let the next break-position bug be found without a laptop.
* Bad, because a phrase can match across two real output lines (W7). Accepted; the phrases are single sentences.
* Bad, because the harness carries a second mode and a sample of PowerShell's wrapped output. The sample is scrubbed
  of paths.

### Confirmation

The PLAN's gates: `--self-test`, the laptop sweep red before the fix and green after, the full harness on both shells,
and the plants.

## More Information

- `0059-PLAN-ignore-console-wrapping-in-the-powershell-installer-test.md`.
- `0027-MADR-make-the-installers-honour-the-canonical-release-contract.md`, R12 and D13.
