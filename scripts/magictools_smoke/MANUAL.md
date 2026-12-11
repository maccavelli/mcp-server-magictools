# MagicTools manual smoke tests

This file is the operator guide for the isolated MagicTools smoke testbed.

The testbed lives at `~/magictools-smoke` by default. It contains:

- `bin/mcp-server-magictools`: a binary built from the repository's current HEAD;
- `config/config.yaml`: a copy of the live configuration;
- `config/servers.yaml` and `config/tool_overrides.yaml`: empty registries, so the
  smoke test does not start the operator's downstream servers;
- `db/`, `smoke.log`, `baselines/`, and `results.txt`: test-only state;
- `tools/`: the reusable Python smoke scripts;
- `manifest.json`: the repository HEAD and source configuration path used to
  build the testbed.

The live MagicTools service, database, logs, and configuration are not used by
these tests. The only MagicTools binary the harness starts is the copy under
`bin/`.

## Prepare the testbed

From the MagicTools repository:

```text
python3 scripts/magictools_smoke/deploy.py
```

Use a different live configuration file when needed:

```text
python3 scripts/magictools_smoke/deploy.py --source-config /path/to/config.yaml
```

The deployment copies the selected configuration, builds the current repository
HEAD, installs the Python tools, and resets `results.txt`. It does not install
or start the live service.

## Run the automated checks

```text
python3 ~/magictools-smoke/tools/run_smokes.py
```

The harness runs the checks that do not need a human menu choice. It records
`PASS`, `FAIL`, and `NOTE` lines in `~/magictools-smoke/results.txt`. A failed
check does not stop the remaining checks. The command exits 1 when any check
failed.

Useful subset commands:

```text
python3 ~/magictools-smoke/tools/run_smokes.py --only smoke1
python3 ~/magictools-smoke/tools/run_smokes.py --only smoke4 --only smoke5
```

The `smoke2` check is deliberately a note. The interactive wizard path is
covered by item D below.

## A. Environment credential and secret bytes

A bogus sentinel cannot test this requirement. The wizard validates the
environment credential with the provider before staging it, so an invalid
sentinel stops at the provider and proves nothing about persistence.

Use one real credential already present in the operator's secret environment
file. The command below loads that named value into the sandbox wizard's
environment without printing it and without sourcing the file as shell code.

```text
python3 ~/magictools-smoke/tools/mt.py configure-env GEMINI_API_KEY
```

In the wizard:

1. Select `1) Fast Tier LLM`.
2. Choose Gemini.
3. Accept the prompt to use `GEMINI_API_KEY` from the environment.
4. Choose any model.
5. Return to the main menu and select `6) Save and Exit`.

Check whether the real environment secret bytes reached the sandbox YAML:

```text
python3 ~/magictools-smoke/tools/mt.py check-secret-env GEMINI_API_KEY
```

The command never prints the credential. It reports only whether the bytes
were found.

At the current repository HEAD, the Fast and Thinking credential flows persist
the resolved environment value as `api_key` or `thinking_api_key`. `0002` row E
owns the name-only environment reference and has not been implemented. A
`FAIL` from this check is therefore the expected current product behavior for
those tiers. Record it as a failure and report it; do not weaken the assertion.

The embedding wizard has the same gap. Do not use the embedding tier for this
check. If you exercise it anyway, record the behavior as a note rather than
treating it as an additional smoke-test failure.

## B. Provider switch and stale credentials

First save a baseline:

```text
python3 ~/magictools-smoke/tools/mt.py baseline before-switch
```

Run the sandbox wizard:

```text
python3 ~/magictools-smoke/tools/mt.py configure
```

Switch to a different provider than the current one. Use a dummy credential such
as `smoke-dummy`, then select `6) Save and Exit`.

Inspect the focused change:

```text
python3 ~/magictools-smoke/tools/mt.py diff before-switch
python3 ~/magictools-smoke/tools/mt.py changed before-switch
```

Check that the old provider's `api_key`, `api_url`, `auth_kind`, and
`vendor_auth_path` entries are gone or replaced. Comments and unrelated keys
must remain. Record the result:

```text
python3 ~/magictools-smoke/tools/record_result.py PASS "smoke4: wizard switch removed stale keys"
```

Use `FAIL` instead when the stale values remain.

## C. Independent tiers and focused diffs

The tier scope check is mechanical. It compares the current sandbox config with
a named baseline and fails if a changed scalar key belongs to another tier.

### C1. Thinking tier, with no Fast tier configured

Remove the Fast tier's owned keys, then save the baseline for the scope check:

```text
python3 ~/magictools-smoke/tools/mt.py clear-fast
python3 ~/magictools-smoke/tools/mt.py check-fast-absent
python3 ~/magictools-smoke/tools/mt.py baseline before-thinking
```

Run the sandbox wizard with a real Thinking-tier credential:

```text
python3 ~/magictools-smoke/tools/mt.py configure-env ANTHROPIC_API_KEY
```

Select `2) Thinking Tier LLM`, enable it, choose Claude, accept the environment
credential, choose a model, then select `6) Save and Exit`.

Check the focused scope:

```text
python3 ~/magictools-smoke/tools/mt.py diff before-thinking
python3 ~/magictools-smoke/tools/mt.py changed before-thinking
python3 ~/magictools-smoke/tools/mt.py check-scope before-thinking thinking
```

Expected: `PASS`. Only `thinking_*` keys may change, and the Fast tier must
remain absent.

### C2. Embedding tier

Restore the pre-test state, then save a fresh baseline:

```text
python3 ~/magictools-smoke/tools/mt.py restore before-thinking
python3 ~/magictools-smoke/tools/mt.py baseline before-embedding
python3 ~/magictools-smoke/tools/mt.py configure-env OPENAI_API_KEY
```

Select `3) Embedding Engine`, choose OpenAI, accept the credential, choose a
model, then select `6) Save and Exit`.

```text
python3 ~/magictools-smoke/tools/mt.py diff before-embedding
python3 ~/magictools-smoke/tools/mt.py changed before-embedding
python3 ~/magictools-smoke/tools/mt.py check-scope before-embedding embedding
```

Expected: `PASS`. Only `embedding_*` and `vector_enabled` may change. Do not
use environment credentials for the embedding tier's secret-safety claim; the
embedding credential flow has the same documented secret-persistence gap as
smoke 5.

### C3. Shared LLM Backplane

Restore the pre-test state, then save a fresh baseline:

```text
python3 ~/magictools-smoke/tools/mt.py restore before-embedding
python3 ~/magictools-smoke/tools/mt.py baseline before-backplane
python3 ~/magictools-smoke/tools/mt.py configure
```

Select `4) Shared LLM Backplane`, keep it enabled, set `Max RPM` to `0`, then
select `6) Save and Exit`.

```text
python3 ~/magictools-smoke/tools/mt.py diff before-backplane
python3 ~/magictools-smoke/tools/mt.py changed before-backplane
python3 ~/magictools-smoke/tools/mt.py check-scope before-backplane backplane
```

Expected: `PASS`. Only backplane keys may change.

## D. Exit without saving

Save a baseline:

```text
python3 ~/magictools-smoke/tools/mt.py baseline before-exit
```

Run the sandbox wizard and select `0) Exit without saving`:

```text
python3 ~/magictools-smoke/tools/mt.py configure
```

Verify that the file did not change:

```text
python3 ~/magictools-smoke/tools/mt.py same before-exit
```

Expected result: `PASS`.

## E. Reset behavior

The automated harness covers declined reset, accepted reset, backup creation,
backup permissions, and manual restore. If the harness reports a failure,
keep the testbed and report `~/magictools-smoke/results.txt` and
`~/magictools-smoke/serve.out`.

To inspect the backups:

```text
python3 -c 'from pathlib import Path; print(*sorted(Path.home().joinpath("magictools-smoke/config").glob("config.yaml.*.bak")), sep="\n")'
```

## When finished

Read the ledger:

```text
python3 -c 'from pathlib import Path; print(Path.home().joinpath("magictools-smoke/results.txt").read_text())'
```

Keep the testbed until the results have been reviewed. It contains copies of
real configuration and credentials. Remove it only after the smoke results are
recorded:

```text
python3 -c 'import shutil; from pathlib import Path; shutil.rmtree(Path.home() / "magictools-smoke")'
```
