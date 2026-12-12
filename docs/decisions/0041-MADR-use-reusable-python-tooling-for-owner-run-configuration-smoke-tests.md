---
status: accepted
date: 2026-12-11
decision-makers: repository owner
consulted: "the existing owner-run smoke testbed and the 0001 configuration release gate"
informed: "MagicTools maintainers and operators"
---

# Use reusable Python tooling for owner-run configuration smoke tests

## Context and Problem Statement

The configuration release gate in
[0001-PLAN-make-configure-updates-lossless.md](./0001-PLAN-make-configure-updates-lossless.md)
requires nine owner-run smoke checks. The first version of those checks existed
only as shell scripts under `~/magictools-smoke`. They were not tracked in the
repository, their setup was tied to one workstation's paths, and they mixed
deployment, process control, assertions, and operator instructions in shell
logic.

The fleet standard mandates Python 3 for reusable scripts. The operator also
requires the smoke tools to be tracked in the repository, reusable for future
tests, and deployable into a clean `~/magictools-smoke` testbed. The testbed
must remain isolated from the live MagicTools service, database, logs, and
configuration while still exercising the configuration behaviour under test.

## Decision Drivers

* Keep the owner-run smoke checks reproducible from a clean checkout.
* Use Python 3 standard-library code instead of shell logic.
* Build and run only an isolated copy of MagicTools with explicit storage paths.
* Separate automated assertions from the interactive wizard steps that need a
  human.
* Report every check as `PASS`, `FAIL`, or `NOTE`, and continue after a failed
  check.
* Avoid printing credential values in diffs, logs, or instructions.
* Make deployment repeatable without hand-editing paths or copying scripts.

## Considered Options

* Keep the shell scripts in `~/magictools-smoke` and document them by hand.
* Track shell scripts in the repository and improve them incrementally.
* Track a small Python smoke package with a separate deployment command and an
  operator guide.

## Decision Outcome

Chosen option: "Track a small Python smoke package with a separate deployment
command and an operator guide", because one committed deployment command can
build the testbed, copy its tools and data, and give the operator one repeatable
starting point. Python keeps the assertions inspectable and portable across
the fleet's operating systems without adding a dependency.

The smoke package has these boundaries:

1. `scripts/magictools_smoke/deploy.py` builds the current repository HEAD into
   the testbed, copies the selected live configuration into an isolated
   configuration directory, writes empty companion registries, installs the
   Python tools, removes superseded shell entry points from the testbed, resets
   the result ledger, and writes a manifest.
2. `scripts/magictools_smoke/run_smokes.py` owns the automatable checks. It
   reports one `PASS`, `FAIL`, or `NOTE` line per outcome, continues after a
   failure, and exits non-zero when a check failed.
3. `scripts/magictools_smoke/mt.py` provides the small operator actions needed
   by the interactive guide: run the sandbox wizard, save a baseline, show a
   focused diff, list changed scalar keys, compare bytes, and check that a
   secret sentinel is absent.
4. `scripts/magictools_smoke/MANUAL.md` is the operator guide for the wizard
   checks that cannot be automated reliably.
5. The testbed binary receives explicit `--config`, `--db`, and `--log` paths
   under the testbed. Its loopback listeners use ports 48099 and 48098. No
   helper signals a process it did not start.

### State table

| ID | Condition | Outcome | Test |
| :--- | :--- | :--- | :--- |
| S1 | reusable smoke logic | decided — Python 3 standard library, committed under `scripts/magictools_smoke/` | `scripts/magictools_smoke/tests/test_common.py` unit suite and `py_compile` |
| S2 | deployment from a clean checkout | decided — one command builds the binary, copies source configuration, installs tools, and writes a manifest | `deploy.py --help` and deployment in a temporary testbed |
| S3 | live service isolation | decided — explicit testbed config, database, log, and loopback ports; no signal to a foreign process | `Testbed` path assertions and code review of process handling |
| S4 | result reporting | decided — `PASS`, `FAIL`, and `NOTE` lines; continue after a failure; non-zero exit on failure | `ResultsTests` |
| S5 | interactive wizard checks | decided — the operator guide owns them; the automated harness records a note rather than pretending to cover them | `MANUAL.md` review and `run_smokes.py --only smoke2` |
| S6 | credential display | decided — diff output redacts credential fields; the guide uses a non-secret sentinel | `RedactionTests` |
| S7 | legacy shell entry points | decided — the deployment removes the superseded shell files from the testbed; only Python tools are tracked | deployment manifest field `removed_legacy_shell_scripts` |
| S8 | owner execution | decided — the agent does not claim the manual smoke results; the owner runs the interactive guide and records the outcome | `results.txt` supplied by the owner |

## Consequences

* Good, because a clean checkout can rebuild the testbed without reconstructing
  machine-specific shell code.
* Good, because the automated and interactive parts of the release gate have
  separate, visible entry points.
* Good, because every failure names its check and the ledger remains readable
  after the run.
* Neutral, because the tooling depends on a pseudo-terminal on the host for
  the declined-reset check; the host reports that condition explicitly.
* Bad, because the Python package duplicates a small amount of YAML key-path
  logic instead of taking a YAML dependency.

## More Information

* Implementation: [0041-PLAN-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md](./0041-PLAN-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md).
* Operator entry point: [Testing and process safety](../guides/testing-and-process-safety.md#owner-run-configuration-smoke-testbed).
* The upstream release gate and its nine checks remain in
  [0001-PLAN-make-configure-updates-lossless.md](./0001-PLAN-make-configure-updates-lossless.md).

### Amendments

* 2026-12-11, record 0045. The owner ruled "Delete all three (Recommended)": `deploy.py`, `mt.py` and `MANUAL.md`
  are deleted, with `run_smokes.py`, `record_result.py` and `tests/test_deploy.py`, and the nine smokes run in CI
  against each release asset under
  [0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](./0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md)
  (its X1). The boundaries above and rows S2, S4, S5, S7 and S8 describe removed files and an owner-run procedure that
  no longer exists; they stay as this record's history. `common.py`, `defaults.json` and `tests/test_common.py` remain
  as the CI harness's library, and the operator entry point above now leads to the CI smokes section of the guide.
