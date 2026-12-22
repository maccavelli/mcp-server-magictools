#!/usr/bin/env python3
"""Tests for ci_contract_check.py (0045-MADR C8, K1, CC1 to CC20; 0048-MADR G11): each case seen failing on a planted
copy of ci.yml.

Each plant replaces one anchor (which must occur exactly once) in a copy of the base workflow, written to a
temporary directory; the checker must then print `FAIL <case>` for the plant's case and exit 1. The unplanted base
must pass every case. Each test prints `ok <name>` or `FAIL <name>: <why>`; exit 1 on any FAIL.

The base is the repository's workflow when it already carries the fleet legs of 0048-MADR section 11 ("Fleet legs",
row G20). Until then (0048-PLAN Phase 1, before Phase 2 adds them) the base is a copy with FLEET_LEGS inserted, so
the fleet cases are tested on the exact legs Phase 2 writes, while the checker itself stays red on the real workflow.
A workflow with some legs and not others is a FAIL.

    python3 scripts/ci_contract_check_test.py
"""

from __future__ import annotations

import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
WORKFLOW = ROOT / ".github" / "workflows" / "ci.yml"
CHECK = ROOT / "scripts" / "ci_contract_check.py"

# (plant name, case it must fail, anchor, replacement)
PLANTS: list[tuple[str, str, str, str]] = [
    ("release contents: write", "release-read-only",
     "    permissions:\n      contents: read\n    steps:\n      - name: Checkout\n"
     "        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1\n"
     "        with:\n          persist-credentials: false\n\n      - name: Set up Go",
     "    permissions:\n      contents: write\n    steps:\n      - name: Checkout\n"
     "        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1\n"
     "        with:\n          persist-credentials: false\n\n      - name: Set up Go"),
    ("release persist-credentials absent", "release-read-only",
     "    permissions:\n      contents: read\n    steps:\n      - name: Checkout\n"
     "        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1\n"
     "        with:\n          persist-credentials: false\n",
     "    permissions:\n      contents: read\n    steps:\n      - name: Checkout\n"
     "        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1\n"),
    ("release references secrets.", "release-read-only",
     "      - name: Stage the release\n        run: |",
     "      - name: Stage the release\n        env:\n          GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}\n        run: |"),
    ("smoke references secrets.", "smoke-no-secrets",
     "          EXT: ${{ matrix.ext }}\n        run: python scripts/magictools_smoke/ci_smokes.py",
     "          EXT: ${{ matrix.ext }}\n          KEY: ${{ secrets.OPENAI_API_KEY }}\n"
     "        run: python scripts/magictools_smoke/ci_smokes.py"),
    ("publish without its tag if", "publish-tag-only",
     "    if: >-\n      startsWith(github.ref, 'refs/tags/v') && !cancelled() && needs.release.result == 'success' &&\n"
     "      needs.installer-check.result == 'success'\n", ""),
    # T1 (0045-MADR): smoke runs on a tag push only.
    ("smoke without its tag if", "smoke-tag-only",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v') || github.event_name == 'workflow_dispatch'\n    strategy:",
     "    needs: [go]\n    strategy:"),
    ("smoke widened to every push event", "smoke-tag-only",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v') || github.event_name == 'workflow_dispatch'\n    strategy:",
     "    needs: [go]\n    if: github.event_name == 'push'\n    strategy:"),
    # PT1 (0045-MADR pass 7): smoke also runs on a manual dispatch; both halves of the `if:` and the trigger are pinned.
    ("smoke without its dispatch half", "smoke-tag-only",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v') || github.event_name == 'workflow_dispatch'\n    strategy:",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v')\n    strategy:",),
    ("smoke dispatch half widened to every event", "smoke-tag-only",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v') || github.event_name == 'workflow_dispatch'\n    strategy:",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v') || github.event_name != 'schedule'\n    strategy:",),
    ("workflow_dispatch trigger removed", "dispatch-trigger",
     "  pull_request:\n  workflow_dispatch:\n", "  pull_request:\n"),
    ("workflow_dispatch trigger renamed", "dispatch-trigger",
     "  pull_request:\n  workflow_dispatch:\n", "  pull_request:\n  workflow_call:\n"),
    # T2: release admits a skipped smoke off a tag only; installer-check and publish check results.
    ("release admits a skipped smoke on a tag", "release-tag-needs-smoke",
     "      (needs.smoke.result == 'skipped' && !startsWith(github.ref, 'refs/tags/v')))\n",
     "      needs.smoke.result == 'skipped')\n"),
    ("release on a tag without smoke", "release-tag-needs-smoke",
     "      needs.race.result == 'success' && (needs.smoke.result == 'success' ||\n"
     "      (needs.smoke.result == 'skipped' && !startsWith(github.ref, 'refs/tags/v')))\n",
     "      needs.race.result == 'success'\n"),
    ("release does not need smoke", "release-needs-smoke",
     "    needs: [go, go-native, smoke, race]", "    needs: [go, go-native, race]"),
    ("release does not need smoke (tag case)", "release-tag-needs-smoke",
     "    needs: [go, go-native, smoke, race]", "    needs: [go, go-native, race]"),
    ("installer-check !cancelled() without result check", "installer-needs-release",
     "    if: \"!cancelled() && needs.go.result == 'success' && needs.release.result == 'success'\"\n",
     "    if: \"!cancelled()\"\n"),
    ("publish !cancelled() without result check", "publish-needs-release",
     "    if: >-\n      startsWith(github.ref, 'refs/tags/v') && !cancelled() && needs.release.result == 'success' &&\n"
     "      needs.installer-check.result == 'success'\n",
     "    if: startsWith(github.ref, 'refs/tags/v') && !cancelled()\n"),
    ("installer-check does not need release", "installer-needs-release",
     "    needs: [go, release]", "    needs: [go]"),
    ("publish does not need release", "publish-needs-release",
     "    needs: [release, installer-check]", "    needs: [installer-check]"),
    ("govulncheck@latest", "vulncheck-pinned",
     "go install golang.org/x/vuln/cmd/govulncheck@v1.11.0", "go install golang.org/x/vuln/cmd/govulncheck@latest"),
    ("setup-python@v7", "setup-python-pinned",
     "actions/setup-python@6d4fd22b20465ccc0f7354476588e8df7c9ca0e0 # v7.1.0", "actions/setup-python@v7"),
    ("no version output off a tag", "rehearsal-version-output",
     '            echo "version=0.0.0" >> "$GITHUB_OUTPUT"\n', ""),
    ("BUILD_KIND=release dropped from the tag branch", "build-kind-release",
     'make build-all VERSION="$TAG" BUILD_KIND=release', 'make build-all VERSION="$TAG"'),
    ("BUILD_KIND=release dropped from the rehearsal branch", "build-kind-release",
     "make build-all VERSION=v0.0.0 BUILD_KIND=release", "make build-all VERSION=v0.0.0"),
    # T3 as amended (owner ruling 2026-12-13): a plain one-line if: continued on a more-indented line.
    ("smoke-if-plain-continuation", "smoke-tag-only",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v') || github.event_name == 'workflow_dispatch'\n    strategy:",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v') || github.event_name == 'workflow_dispatch'\n      || true\n    strategy:"),
    ("publish-if-plain-continuation", "publish-tag-only",
     "    if: >-\n      startsWith(github.ref, 'refs/tags/v') && !cancelled() && needs.release.result == 'success' &&\n"
     "      needs.installer-check.result == 'success'\n",
     "    if: startsWith(github.ref, 'refs/tags/v') && !cancelled() && needs.release.result == 'success' &&"
     " needs.installer-check.result == 'success'\n      || true\n"),
    ("publish-if-negated-tag", "publish-tag-only",
     "    if: >-\n      startsWith(github.ref, 'refs/tags/v') && !cancelled() && needs.release.result == 'success' &&\n",
     "    if: >-\n      !startsWith(github.ref, 'refs/tags/v') && !cancelled() && needs.release.result == 'success' &&\n"),
    # L20c: no smoke step passes the local-mode flags.
    ("smoke passes --live-snapshot", "smoke-no-live",
     '--expect-version "$VER"\n', '--expect-version "$VER" --live-snapshot manifest.json\n'),
    ("smoke passes --live-endpoint", "smoke-no-live",
     '--expect-version "$VER"\n', '--expect-version "$VER" --live-endpoint http://127.0.0.1:11435\n'),
    # 0048-MADR G18: a new job for the module in release.needs and its if: is refused.
    ("fleet job added to release", "release-tag-needs-smoke",
     "    needs: [go, go-native, smoke, race]\n    if: >-\n"
     "      !cancelled() && needs.go.result == 'success' && needs.go-native.result == 'success' &&\n",
     "    needs: [go, go-native, smoke, race, fleet]\n    if: >-\n"
     "      !cancelled() && needs.go.result == 'success' && needs.go-native.result == 'success' &&\n"
     "      needs.fleet.result == 'success' &&\n"),
]

# 0045-MADR pass 6, rows CC1 to CC9 and CC17 to CC20: every step's and job's continue-on-error:, if:, shell: and
# defaults:, the race and Lint steps, and the layout the line reader reads.
ROOT_VET = "      - name: Vet\n        run: go vet ./...\n\n      - name: Test (cgo-free, all packages)\n"
FLEET_TEST = "      - name: Test (fleet, cgo-free)\n"
RACE_STEP = "      - name: Race\n        run: make race\n"
RACE_JOB = "  race:\n    name: Go race detector (linux/amd64)\n"
RACE_HEAD = (RACE_JOB + "    runs-on: ubuntu-24.04\n    timeout-minutes: 25\n    env:\n      CGO_ENABLED: \"1\"\n"
             "    steps:\n")
RACE_STEPS = (
    "    env:\n      CGO_ENABLED: \"1\"\n    steps:\n"
    "      - name: Checkout\n        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1\n\n"
    "      - name: Set up Go\n        uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0\n"
    "        with:\n          go-version-file: go.mod\n          cache: true\n\n" + RACE_STEP
)
NATIVE_JOB = "  go-native:\n    name: Go (${{ matrix.label }})\n"
DARWIN_ROW = "          - { runner: macos-15, label: darwin/arm64, shell: bash }\n"
WINDOWS_ROW = "          - { runner: windows-2025, label: windows/amd64, shell: bash }\n"
NATIVE_HEAD = (
    NATIVE_JOB + "    strategy:\n      fail-fast: false\n      matrix:\n        include:\n" + DARWIN_ROW + WINDOWS_ROW
    + "    runs-on: ${{ matrix.runner }}\n    timeout-minutes: 30\n    env:\n      CGO_ENABLED: \"0\"\n"
    "    defaults:\n      run:\n        shell: ${{ matrix.shell }}\n    steps:\n"
)
NATIVE_COMMENT = "\n  # Cross-compiling proves a target links; native execution proves it works.\n"
LINT_HEAD = "      - name: Lint\n        run: |\n"
LINT_ROOT = '          GOLANGCI_LINT="$(go env GOPATH)/bin/golangci-lint" make lint\n'
LINT_WINDOWS = '          GOOS=windows CGO_ENABLED=0 GOLANGCI_LINT="$(go env GOPATH)/bin/golangci-lint" make lint\n'
LINT_DARWIN = '          GOOS=darwin CGO_ENABLED=0 GOLANGCI_LINT="$(go env GOPATH)/bin/golangci-lint" make lint\n'
PWSH_HARNESS = "      - name: Installer (PowerShell harness, pwsh)\n        if: runner.os == 'Windows'\n"


def vet_with(extra: str) -> str:
    """ROOT_VET with extra step-level lines after its name."""

    return ROOT_VET.replace("      - name: Vet\n", "      - name: Vet\n" + extra, 1)


PLANTS += [
    # CC1: continue-on-error: on a step, wherever the step can carry it.
    ("CC1 continue-on-error on the fleet test step", "no-continue-on-error",
     FLEET_TEST, FLEET_TEST + "        continue-on-error: true\n"),
    ("CC1 continue-on-error on the root Vet step", "no-continue-on-error",
     ROOT_VET, vet_with("        continue-on-error: true\n")),
    ("CC1 continue-on-error on the Race step", "no-continue-on-error",
     RACE_STEP, "      - name: Race\n        continue-on-error: true\n        run: make race\n"),
    ("CC1 continue-on-error as the Lint step's first key", "no-continue-on-error",
     LINT_HEAD, "      - continue-on-error: true\n        name: Lint\n        run: |\n"),
    ("CC1 continue-on-error ${{ true }} on Vet", "no-continue-on-error",
     ROOT_VET, vet_with("        continue-on-error: ${{ true }}\n")),
    ("CC1 continue-on-error as a quoted key on Vet", "no-continue-on-error",
     ROOT_VET, vet_with('        "continue-on-error": true\n')),
    # CC2: continue-on-error: on a job.
    ("CC2 continue-on-error on the race job", "no-continue-on-error",
     RACE_JOB, RACE_JOB + "    continue-on-error: true\n"),
    ("CC2 continue-on-error expression on the go-native job", "no-continue-on-error",
     NATIVE_JOB, NATIVE_JOB + "    continue-on-error: ${{ matrix.label == 'windows/amd64' }}\n"),
    # CC3: a step-level if: only on the four allowed (job, step, value) triples.
    ("CC3 if false on the fleet test step", "step-if-pinned", FLEET_TEST, FLEET_TEST + "        if: false\n"),
    ("CC3 if false on the root Vet step", "step-if-pinned", ROOT_VET, vet_with("        if: false\n")),
    ("CC3 if ${{ false }} on the Race step", "step-if-pinned",
     RACE_STEP, "      - name: Race\n        if: ${{ false }}\n        run: make race\n"),
    ("CC3 if false as the Lint step's first key", "step-if-pinned",
     LINT_HEAD, "      - if: false\n        name: Lint\n        run: |\n"),
    ("CC3 pwsh harness if changed to Linux", "step-if-pinned",
     PWSH_HARNESS, PWSH_HARNESS.replace("'Windows'", "'Linux'")),
    ("CC3 allowed if continued with && false", "step-if-pinned", PWSH_HARNESS, PWSH_HARNESS + "          && false\n"),
    # CC4: a job-level if: only where T1 and T2 pin it.
    ("CC4 if false on the race job", "job-if-pinned", RACE_JOB, RACE_JOB + "    if: false\n"),
    ("CC4 pull-request if on the go-native job", "job-if-pinned",
     NATIVE_JOB, NATIVE_JOB + "    if: github.event_name == 'pull_request'\n"),
    ("CC4 a new job extra with if false", "job-if-pinned", "  # The race detector needs cgo.",
     "  extra:\n    runs-on: ubuntu-24.04\n    if: false\n    steps:\n      - name: Extra\n        run: echo extra\n\n"
     "  # The race detector needs cgo."),
    # CC5: a step-level shell: only on the two allowed triples.
    ("CC5 shell true {0} on the root Vet step", "step-shell-pinned", ROOT_VET, vet_with('        shell: "true {0}"\n')),
    ("CC5 shell pwsh on the fleet test step", "step-shell-pinned", FLEET_TEST, FLEET_TEST + "        shell: pwsh\n"),
    ("CC5 Smokes shell changed to sh", "step-shell-pinned",
     "      - name: Smokes\n        shell: bash\n", "      - name: Smokes\n        shell: sh\n"),
    # CC6: defaults: only on go-native, exactly; its rows shell: bash; its matrix: holds include only.
    ("CC6 a top-level defaults", "defaults-pinned", "permissions:\n  contents: read\n\njobs:\n",
     "permissions:\n  contents: read\n\ndefaults:\n  run:\n    shell: \"true {0}\"\n\njobs:\n"),
    ("CC6 go-native Windows row shell pwsh", "defaults-pinned", WINDOWS_ROW, WINDOWS_ROW.replace("bash", "pwsh")),
    ("CC6 installer-check given defaults", "defaults-pinned",
     "    runs-on: ${{ matrix.runner }}\n    timeout-minutes: 15\n    steps:\n",
     "    runs-on: ${{ matrix.runner }}\n    timeout-minutes: 15\n    defaults:\n      run:\n"
     "        shell: ${{ matrix.shell }}\n    steps:\n"),
    ("CC6 go-native defaults given working-directory", "defaults-pinned",
     "        shell: ${{ matrix.shell }}\n", "        shell: ${{ matrix.shell }}\n        working-directory: fleet\n"),
    ("CC6 go-native matrix given a second key", "defaults-pinned",
     "      matrix:\n        include:\n" + DARWIN_ROW, "      matrix:\n        shell: [pwsh]\n        include:\n" + DARWIN_ROW),
    # CC7: the race job runs exactly `make race`, in one step named Race.
    ("CC7 Race step removed", "race-make-race", "\n" + RACE_STEP, "\n"),
    ("CC7 Race runs make test", "race-make-race", RACE_STEP, RACE_STEP.replace("make race", "make test")),
    ("CC7 Race runs make race || true", "race-make-race", RACE_STEP, RACE_STEP.replace("make race", "make race || true")),
    ("CC7 Race step renamed", "race-make-race", RACE_STEP, RACE_STEP.replace("name: Race", "name: Race (all)")),
    ("CC7 a second step named Race", "race-make-race", RACE_STEP, RACE_STEP + "\n" + RACE_STEP),
    ("CC7 Race run as a literal block", "race-make-race", RACE_STEP,
     "      - name: Race\n        run: |\n          make race\n"),
    # CC8: the Lint step's body is LINT_BODY exactly.
    ("CC8 Lint GOOS=windows line deleted", "lint-three-goos", LINT_WINDOWS, ""),
    ("CC8 Lint GOOS=darwin line deleted", "lint-three-goos", LINT_DARWIN, ""),
    ("CC8 Lint root make lint || true", "lint-three-goos", LINT_ROOT, LINT_ROOT.replace("make lint\n", "make lint || true\n")),
    ("CC8 Lint set -euo pipefail removed", "lint-three-goos", LINT_HEAD + "          set -euo pipefail\n", LINT_HEAD),
    ("CC8 Lint GOOS=windows changed to GOOS=linux", "lint-three-goos",
     "GOOS=windows CGO_ENABLED=0 GOLANGCI_LINT", "GOOS=linux CGO_ENABLED=0 GOLANGCI_LINT"),
    ("CC8 Lint golangci-lint at latest", "lint-three-goos",
     "golangci-lint/v2/cmd/golangci-lint@v2.15.0", "golangci-lint/v2/cmd/golangci-lint@latest"),
    # CC9: list-item indents, flow-mapping steps, anchors and aliases.
    ("CC9 Vet as a flow-mapping step", "layout", ROOT_VET,
     "      - { name: Vet, run: go vet ./..., continue-on-error: true }\n\n      - name: Test (cgo-free, all packages)\n"),
    ("CC9 race steps re-indented to four spaces", "layout", RACE_STEPS,
     "".join(line[2:] if line.startswith("      ") else line for line in RACE_STEPS.splitlines(True))),
    ("CC9 Race run anchored and aliased into go-native", "layout", RACE_STEP + NATIVE_COMMENT + NATIVE_HEAD,
     "      - name: Race\n        run: &race make race\n" + NATIVE_COMMENT + NATIVE_HEAD
     + "      - name: Race\n        run: *race\n\n"),
    # CC17 (review M1): job keys at six spaces, with a job-level continue-on-error and a compact steps:.
    ("CC17 race job keys at six spaces", "layout", RACE_HEAD,
     "  race:\n      name: Go race detector (linux/amd64)\n      runs-on: ubuntu-24.04\n      timeout-minutes: 25\n"
     "      continue-on-error: true\n      env:\n        CGO_ENABLED: \"1\"\n      steps:\n"),
    # CC18 (review M2): a step line is six spaces, a dash, one space and a key; no lone dash.
    ("CC18 a step opened by a dash and three spaces", "layout", ROOT_VET,
     "      -   name: Vet\n          continue-on-error: true\n          run: go vet ./...\n\n"
     "      - name: Test (cgo-free, all packages)\n"),
    ("CC18 a lone dash before the Vet keys", "layout", ROOT_VET,
     "      -\n        name: Vet\n        continue-on-error: true\n        run: go vet ./...\n\n"
     "      - name: Test (cgo-free, all packages)\n"),
    # CC19 (review M3): no quoted key at job or step level.
    ("CC19 quoted if key on the race job", "layout", RACE_JOB, RACE_JOB + '    "if": false\n'),
    ("CC19 quoted shell key on a step", "layout", ROOT_VET, vet_with("        'shell': pwsh\n")),
    # CC20 (review M4): each matrix row a one-line flow mapping.
    ("CC20 go-native Windows row in block form", "layout", WINDOWS_ROW,
     "          - runner: windows-2025\n            label: windows/amd64\n            shell: pwsh\n"),
]

# Phase 15 pass 2 (review of pass 1). Key spellings YAML reads as the real key and the readers do not see: a key line
# at column 0, 4 or 8 is a bare key and a colon, or it FAILs layout (CC1 to CC6, CC9).
TOP_ANCHOR = "permissions:\n  contents: read\n\njobs:\n"
RELEASE_COMMENT = "  # Stage the release on every run"


PLANTS += [
    ("CC9 layout: continue-on-error space colon on Vet", "layout",
     ROOT_VET, vet_with("        continue-on-error : true\n")),
    ("CC9 layout: continue-on-error tab colon on Vet", "layout",
     ROOT_VET, vet_with("        continue-on-error\t: true\n")),
    ("CC9 layout: explicit continue-on-error key on Vet", "layout",
     ROOT_VET, vet_with("        ? continue-on-error\n        : true\n")),
    ("CC9 layout: tagged continue-on-error key on Vet", "layout",
     ROOT_VET, vet_with("        !!str continue-on-error: true\n")),
    ("CC9 layout: if space colon on Vet", "layout", ROOT_VET, vet_with("        if : false\n")),
    ("CC9 layout: shell space colon on Vet", "layout", ROOT_VET, vet_with("        shell : pwsh\n")),
    ("CC9 layout: continue-on-error space colon on the race job", "layout",
     RACE_JOB, RACE_JOB + ("    continue-on-error : true\n")),
    ("CC9 layout: if space colon on the race job", "layout",
     RACE_JOB, RACE_JOB + ("    if : github.event_name == 'push'\n")),
    ("CC9 layout: defaults space colon on the race job", "layout",
     RACE_JOB, RACE_JOB + ("    defaults :\n      run:\n        shell: sh\n")),
    ("CC9 layout: continue-on-error tab colon on the race job", "layout",
     RACE_JOB, RACE_JOB + ("    continue-on-error\t: true\n")),
    ("CC9 layout: explicit continue-on-error key on the race job", "layout",
     RACE_JOB, RACE_JOB + ("    ? continue-on-error\n    : true\n")),
    ("CC9 layout: tagged if key on the race job", "layout", RACE_JOB, RACE_JOB + ("    !!str if: false\n")),
    ("CC9 layout: explicit top-level defaults key", "layout", TOP_ANCHOR,
     "permissions:\n  contents: read\n\n? defaults\n:\n  run:\n    shell: \"true {0}\"\n\njobs:\n"),
    ("CC9 layout: tagged top-level defaults key", "layout", TOP_ANCHOR,
     "permissions:\n  contents: read\n\n!!str defaults:\n  run:\n    shell: sh\n\njobs:\n"),
    # CC4: a job whose key line the job reader skips joins the job before it (here smoke, whose if: is not read).
    ("CC4 layout: a new job with a quoted key", "layout", RELEASE_COMMENT,
     "  \"extra\":\n    runs-on: ubuntu-24.04\n    if: github.event_name == 'push'\n    steps:\n"
     "      - name: Extra\n        run: echo extra\n\n" + RELEASE_COMMENT),
    ("CC4 layout: a new job key with a trailing comment", "layout", RELEASE_COMMENT,
     "  extra: # new\n    runs-on: ubuntu-24.04\n    if: github.event_name == 'push'\n    steps:\n"
     "      - name: Extra\n        run: echo extra\n\n" + RELEASE_COMMENT),
    # CC6: a go-native row is split on commas, so a repeated key or a nested or quoted value hides the real shell.
    ("CC6 go-native Windows row repeats shell", "defaults-pinned",
     WINDOWS_ROW, WINDOWS_ROW.replace("shell: bash", "shell: pwsh, shell: bash")),
    ("CC6 go-native Windows row hides shell in a quoted value", "defaults-pinned",
     WINDOWS_ROW, WINDOWS_ROW.replace("shell: bash", "\"shell\": pwsh, x: \"a, shell: bash, b\"")),
    ("CC6 go-native Windows row shell inside a flow sequence", "defaults-pinned",
     WINDOWS_ROW, WINDOWS_ROW.replace("shell: bash", "shell: pwsh, x: [a, shell: bash, b]")),
    ("CC6 go-native Windows row shell inside a quoted string", "defaults-pinned",
     WINDOWS_ROW, WINDOWS_ROW.replace("shell: bash", "shell: pwsh, x: \"a, shell: bash, b\"")),
    # CC9: an anchor or alias name may start with any character but whitespace and , [ ] { }, and may follow a tag.
    ("CC9 layout: an anchor with a dot name on Vet", "layout",
     ROOT_VET, ROOT_VET.replace("run: go vet", "run: &.v go vet")),
    ("CC9 layout: a dot-named anchor and its alias", "layout", ROOT_VET,
     "      - name: Vet\n        run: &.v go vet ./...\n\n      - name: Vet again\n        run: *.v\n\n"
     "      - name: Test (cgo-free, all packages)\n"),
    ("CC9 layout: a tagged anchor on Vet", "layout", ROOT_VET, ROOT_VET.replace("run: go vet", "run: !!str &v go vet")),
]

# Phase 15 pass 3 (the PLAN's D14; MADR CC9, record pass 7): a new job's steps written as a flow sequence, which
# steps() and the item reads never see (CC1, CC9). On the steps: line, or on the next line six spaces in.
RACE_COMMENT = "  # The race detector needs cgo."
FLOW_STEPS = "[{name: Extra, run: make race, continue-on-error: true}]"

PLANTS += [
    ("CC9 layout: a new job's steps as an inline flow sequence", "layout", RACE_COMMENT,
     "  extra:\n    runs-on: ubuntu-24.04\n    steps: " + FLOW_STEPS + "\n\n" + RACE_COMMENT),
    ("CC9 layout: a new job's steps as a flow sequence on the next line", "layout", RACE_COMMENT,
     "  extra:\n    runs-on: ubuntu-24.04\n    steps:\n      " + FLOW_STEPS.replace("}]", ", shell: sh}]") + "\n\n"
     + RACE_COMMENT),
]

# 0052-MADR Amendment 1, W15: the test fault scan step in the go job.
FAULT_SCAN_STEP = "      - name: Test fault scan\n        run: |\n"

PLANTS += [
    ("fault scan step removed", "test-fault-scan-step", FAULT_SCAN_STEP, "      - name: Something else\n        run: |\n"),
    ("fault scan step renamed", "test-fault-scan-step", FAULT_SCAN_STEP, "      - name: Fault scan\n        run: |\n"),
    ("fault scan step runs no scan", "test-fault-scan-step", "          python3 scripts/test_fault_scan.py\n", ""),
    ("fault scan step runs no tests", "test-fault-scan-step", "          python3 scripts/test_fault_scan_test.py\n",
     ""),
    ("fault scan step runs no static check", "test-fault-scan-step",
     "          python3 scripts/test_fault_scan.py --static\n", ""),
    ("fault scan step's scan made non-fatal", "test-fault-scan-step", "          python3 scripts/test_fault_scan.py\n",
     "          python3 scripts/test_fault_scan.py || true\n"),
    ("fault scan step without set -e", "test-fault-scan-step",
     FAULT_SCAN_STEP + "          set -euo pipefail\n", FAULT_SCAN_STEP),
]

# 0048-MADR section 11, "Fleet legs" (G20): (anchor in the workflow before the move, replacement). Phase 2 writes these.
FLEET_ENV = "        working-directory: fleet\n        env:\n          GOWORK: off\n"
FLEET_TIDY = (
    "      - name: Go mod tidy is clean (fleet)\n" + FLEET_ENV
    + "        run: |\n"
    "          set -euo pipefail\n"
    "          cp go.mod /tmp/fleet-go.mod.bak\n"
    "          cp go.sum /tmp/fleet-go.sum.bak\n"
    "          go mod tidy\n"
    "          if ! diff -q go.mod /tmp/fleet-go.mod.bak >/dev/null || ! diff -q go.sum /tmp/fleet-go.sum.bak >/dev/null; then\n"
    "            echo \"error: fleet/go.mod/go.sum are not tidy — run 'go mod tidy' in fleet/ and commit\" >&2\n"
    "            diff -u /tmp/fleet-go.mod.bak go.mod || true\n"
    "            diff -u /tmp/fleet-go.sum.bak go.sum || true\n"
    "            exit 1\n"
    "          fi\n\n"
)
FLEET_LEGS: list[tuple[str, str]] = [
    ('          unformatted="$(gofmt -l cmd internal)"\n', '          unformatted="$(gofmt -l cmd internal fleet)"\n'),
    ("      - name: Vet\n        run: go vet ./...\n\n      - name: Test (cgo-free, all packages)\n"
     "        run: CGO_ENABLED=0 go test ./...\n",
     FLEET_TIDY
     + "      - name: Vet\n        run: go vet ./...\n\n      - name: Test (cgo-free, all packages)\n"
     "        run: CGO_ENABLED=0 go test ./...\n\n"
     "      - name: Vet (fleet)\n" + FLEET_ENV + "        run: go vet ./...\n\n"
     "      - name: Test (fleet, cgo-free)\n" + FLEET_ENV + "        run: CGO_ENABLED=0 go test ./...\n\n"
     "      - name: Fleet consumer smoke\n        run: python3 scripts/fleet_consumer_smoke.py\n"),
    ("          python3 scripts/ci_contract_check.py\n",
     "          python3 scripts/ci_contract_check.py\n\n"
     "      - name: Fleet boundary check\n        run: |\n          set -euo pipefail\n"
     "          python3 scripts/fleet_boundary_check_test.py\n          python3 scripts/fleet_boundary_check.py\n"),
    ("      - name: Test\n        run: go test ./...\n",
     "      - name: Test\n        run: go test ./...\n\n"
     "      - name: Build (fleet)\n" + FLEET_ENV + "        run: go build ./...\n\n"
     "      - name: Vet (fleet)\n" + FLEET_ENV + "        run: go vet ./...\n\n"
     "      - name: Test (fleet)\n" + FLEET_ENV + "        run: go test ./...\n\n"
     "      - name: Fleet consumer smoke\n        if: runner.os != 'Windows'\n"
     "        run: python3 scripts/fleet_consumer_smoke.py\n\n"
     "      - name: Fleet consumer smoke\n        if: runner.os == 'Windows'\n"
     "        run: python scripts/fleet_consumer_smoke.py\n"),
    ('          GOVULNCHECK_BIN="$GOVULNCHECK_BIN" python3 scripts/asset_vulncheck.py go-bin\n',
     '          GOVULNCHECK_BIN="$GOVULNCHECK_BIN" python3 scripts/asset_vulncheck.py go-bin\n\n'
     "      - name: Fleet source has no called vulnerable code\n" + FLEET_ENV
     + "        run: |\n          \"$(go env GOPATH)/bin/govulncheck\" ./...\n"),
]
FLEET_MARKERS = ("gofmt -l cmd internal fleet", "Go mod tidy is clean (fleet)", "Fleet boundary check",
                 "Build (fleet)", "Fleet source has no called vulnerable code")

# Fleet plants, on the base with legs (0048-MADR G1 to G3, G6 to G8, G11, G16, G17).
FLEET_PLANTS: list[tuple[str, str, str, str]] = [
    ("fleet dropped from gofmt", "fleet-gofmt", "gofmt -l cmd internal fleet", "gofmt -l cmd internal"),
    # Pass 2 review: fleet must be the last whole argument, not a prefix of one.
    ("gofmt names a fleet subdirectory", "fleet-gofmt", "gofmt -l cmd internal fleet)", "gofmt -l cmd internal fleet/stdio)"),
    ("gofmt names another directory after fleet", "fleet-gofmt", "gofmt -l cmd internal fleet)",
     "gofmt -l cmd internal fleet extra)"),
    ("fleet tidy step removed", "fleet-tidy", FLEET_TIDY, ""),
    ("fleet tidy backups share the root's names", "fleet-tidy", FLEET_TIDY, FLEET_TIDY.replace("/tmp/fleet-go.", "/tmp/go.")),
    # Pass 2 review: G20's "same script" includes the two comparisons against the backups, and the exit.
    ("fleet tidy comparison disabled", "fleet-tidy", "          if ! diff -q go.mod /tmp/fleet-go.mod.bak",
     "          if false && ! diff -q go.mod /tmp/fleet-go.mod.bak"),
    ("fleet tidy no longer compares go.sum", "fleet-tidy",
     " || ! diff -q go.sum /tmp/fleet-go.sum.bak >/dev/null; then\n", "; then\n"),
    ("fleet tidy reports drift without failing", "fleet-tidy",
     "            diff -u /tmp/fleet-go.sum.bak go.sum || true\n            exit 1\n",
     "            diff -u /tmp/fleet-go.sum.bak go.sum || true\n"),
    # Pass 2 delta review: lines between the pinned ones were never read; the step's body must equal FLEET_TIDY's.
    ("fleet tidy exits 0 before the comparison", "fleet-tidy",
     "          if ! diff -q go.mod /tmp/fleet-go.mod.bak",
     "          exit 0\n          if ! diff -q go.mod /tmp/fleet-go.mod.bak"),
    ("fleet tidy restores the backups before the comparison", "fleet-tidy",
     "          go mod tidy\n          if ! diff -q go.mod /tmp/fleet-go.mod.bak",
     "          go mod tidy\n          cp /tmp/fleet-go.mod.bak go.mod\n          cp /tmp/fleet-go.sum.bak go.sum\n"
     "          if ! diff -q go.mod /tmp/fleet-go.mod.bak"),
    ("fleet tidy's exit 1 moved under if false", "fleet-tidy",
     "            diff -u /tmp/fleet-go.sum.bak go.sum || true\n            exit 1\n          fi\n",
     "            diff -u /tmp/fleet-go.sum.bak go.sum || true\n            true\n          fi\n"
     "          if false; then\n            exit 1\n          fi\n"),
    ("fleet test step working-directory removed", "fleet-vet-test",
     "      - name: Test (fleet, cgo-free)\n        working-directory: fleet\n",
     "      - name: Test (fleet, cgo-free)\n"),
    ("fleet vet step removed from go", "fleet-vet-test",
     "      - name: Vet (fleet)\n" + FLEET_ENV + "        run: go vet ./...\n\n      - name: Test (fleet, cgo-free)\n",
     "      - name: Test (fleet, cgo-free)\n"),
    ("fleet test step removed from go-native", "fleet-native",
     "      - name: Test (fleet)\n" + FLEET_ENV + "        run: go test ./...\n\n", ""),
    ("fleet build step runs the root", "fleet-native",
     "      - name: Build (fleet)\n        working-directory: fleet\n", "      - name: Build (fleet)\n"),
    ("consumer smoke removed from go", "fleet-consumer-smoke",
     "\n      - name: Fleet consumer smoke\n        run: python3 scripts/fleet_consumer_smoke.py\n", "\n"),
    ("consumer smoke Windows step removed", "fleet-consumer-smoke",
     "      - name: Fleet consumer smoke\n        if: runner.os == 'Windows'\n"
     "        run: python scripts/fleet_consumer_smoke.py\n", ""),
    ("boundary step removed", "fleet-boundary-step",
     "      - name: Fleet boundary check\n        run: |\n", "      - name: Something else\n        run: |\n"),
    ("boundary step runs no tests", "fleet-boundary-step", "          python3 scripts/fleet_boundary_check_test.py\n", ""),
    ("fleet/v* added to the tags", "tags-v-only", '    tags:\n      - "v*"\n', '    tags:\n      - "v*"\n      - "fleet/v*"\n'),
    ("tags widened to every tag", "tags-v-only", '    tags:\n      - "v*"\n', '    tags:\n      - "*"\n'),
    ("fleet vulncheck step removed", "fleet-vulncheck",
     "      - name: Fleet source has no called vulnerable code\n", "      - name: Something else\n"),
    ("fleet vulncheck working-directory dropped", "fleet-vulncheck",
     "      - name: Fleet source has no called vulnerable code\n        working-directory: fleet\n",
     "      - name: Fleet source has no called vulnerable code\n"),
    ("GOWORK off dropped from the fleet test step", "fleet-gowork-off",
     "      - name: Test (fleet, cgo-free)\n" + FLEET_ENV,
     "      - name: Test (fleet, cgo-free)\n        working-directory: fleet\n"),
    ("GOWORK set on in a fleet step", "fleet-gowork-off",
     "      - name: Build (fleet)\n" + FLEET_ENV,
     "      - name: Build (fleet)\n" + FLEET_ENV.replace("GOWORK: off", "GOWORK: auto")),
]


def with_fleet_legs(original: str) -> tuple[str | None, str]:
    """(base, how): the workflow as is when it carries every fleet leg, else a copy with FLEET_LEGS inserted; base None
    when it carries some and not others, or a leg's anchor is not found once."""

    present = [marker for marker in FLEET_MARKERS if marker in original]
    if len(present) == len(FLEET_MARKERS):
        return original, "the workflow's own fleet legs"
    if present:
        return None, f"the workflow has some fleet legs and not others: {present}"
    text = original
    for anchor, replacement in FLEET_LEGS:
        if text.count(anchor) != 1:
            return None, f"a fleet leg's anchor occurs {text.count(anchor)} times: {anchor.splitlines()[0]!r}"
        text = text.replace(anchor, replacement, 1)
    return text, "a copy with the fleet legs of 0048-MADR section 11 inserted"


# Valid YAML rewrites of an `if:` the checker must still accept: (name, case that must stay ok, anchor, replacement).
EQUIVALENTS: list[tuple[str, str, str, str]] = [
    ("smoke-if-next-line", "smoke-tag-only",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v') || github.event_name == 'workflow_dispatch'\n    strategy:",
     "    needs: [go]\n    if:\n      startsWith(github.ref, 'refs/tags/v') || github.event_name == 'workflow_dispatch'\n    strategy:"),
    # The fleet tidy body is compared after trailing whitespace is dropped, and only that (pass 2 delta).
    ("fleet-tidy-trailing-whitespace", "fleet-tidy",
     "          go mod tidy\n          if ! diff -q go.mod /tmp/fleet-go.mod.bak",
     "          go mod tidy  \t\n          if ! diff -q go.mod /tmp/fleet-go.mod.bak"),
    # 0045-MADR pass 6. CC1: continue-on-error: false is allowed.
    ("CC1-continue-on-error-false-on-Vet", "no-continue-on-error", ROOT_VET, vet_with("        continue-on-error: false\n")),
    # CC9, CC17 and CC20: the base as it is, named by what layout must accept in it (anchor and replacement equal):
    # a glob in a run body that is not an alias, the job keys four spaces in, the one-line flow-mapping matrix rows.
    ("CC9-base-glob-in-run-body", "layout", '          cp -f go-bin/"${NAME}"-* staging/\n',
     '          cp -f go-bin/"${NAME}"-* staging/\n'),
    ("CC17-base-job-keys-at-four", "layout", RACE_HEAD, RACE_HEAD),
    ("CC20-base-one-line-rows", "layout", DARWIN_ROW + WINDOWS_ROW, DARWIN_ROW + WINDOWS_ROW),
]


def run_equivalents(original: str, equivalents: list[tuple[str, str, str, str]]) -> tuple[int, list[str]]:
    """Each valid rewrite on a copy of the workflow; its case must still print `ok`. (FAIL count, output lines)."""

    failed = 0
    lines_out: list[str] = []
    with tempfile.TemporaryDirectory(prefix="ci-contract-eq-") as directory:
        target = Path(directory) / "ci.yml"
        for name, case, anchor, replacement in equivalents:
            count = original.count(anchor)
            if count != 1:
                lines_out.append(f"FAIL {name}: anchor occurs {count} times in ci.yml, want 1")
                failed += 1
                continue
            target.write_text(original.replace(anchor, replacement, 1), encoding="utf-8")
            result = run_check(target)
            if f"ok {case}" in result.stdout.splitlines():
                lines_out.append(f"ok {name}: ok {case}")
            else:
                wrong = [line for line in result.stdout.splitlines() if line.startswith(f"FAIL {case}")]
                lines_out.append(f"FAIL {name}: a valid rewrite fails {case}: {wrong or result.stdout.strip()[-300:]}")
                failed += 1
    return failed, lines_out


# Cases the checker must print `ok` for on the base workflow (T1, T2, L20c; 0048-MADR G11; 0045-MADR CC10).
REQUIRED_CASES = ["smoke-tag-only", "dispatch-trigger", "release-tag-needs-smoke", "smoke-no-live", "fleet-gofmt", "fleet-tidy",
                  "fleet-vet-test", "fleet-native", "fleet-consumer-smoke", "fleet-boundary-step",
                  "test-fault-scan-step", "tags-v-only",
                  "fleet-vulncheck", "fleet-gowork-off", "no-continue-on-error", "step-if-pinned", "job-if-pinned",
                  "step-shell-pinned", "defaults-pinned", "race-make-race", "lint-three-goos", "layout"]
CHECK_TIMEOUT = 60.0


def run_check(path: Path, checker: Path = CHECK, timeout: float = CHECK_TIMEOUT) -> subprocess.CompletedProcess[str]:
    """Run the checker; a run past the bound comes back as exit None with a `timed out` line, never an exception."""

    command = [sys.executable, str(checker), "--workflow", str(path)]
    try:
        return subprocess.run(command, capture_output=True, text=True, timeout=timeout, check=False)
    except subprocess.TimeoutExpired:
        return subprocess.CompletedProcess(command, None, stdout=f"timed out after {timeout:g}s", stderr="")  # type: ignore[arg-type]


def run_plants(original: str, plants: list[tuple[str, str, str, str]], *, checker: Path = CHECK,
               timeout: float = CHECK_TIMEOUT) -> tuple[int, list[str]]:
    """Each plant on a copy of the workflow in a temporary directory; (FAIL count, output lines)."""

    failed = 0
    lines_out: list[str] = []
    with tempfile.TemporaryDirectory(prefix="ci-contract-") as directory:
        target = Path(directory) / "ci.yml"
        for name, case, anchor, replacement in plants:
            count = original.count(anchor)
            if count != 1:
                lines_out.append(f"FAIL {name}: anchor occurs {count} times in ci.yml, want 1")
                failed += 1
                continue
            target.write_text(original.replace(anchor, replacement, 1), encoding="utf-8")
            result = run_check(target, checker, timeout)
            lines = result.stdout.splitlines()
            if result.returncode == 1 and any(line.startswith(f"FAIL {case}:") for line in lines):
                lines_out.append(f"ok {name}: {next(line for line in lines if line.startswith(f'FAIL {case}:'))}")
            else:
                lines_out.append(f"FAIL {name}: exit {result.returncode}, no FAIL {case} line: "
                                 f"{result.stdout.strip()[-400:]}")
                failed += 1
    return failed, lines_out


def check_timeout_case() -> list[str]:
    """checker-timeout (T3 as amended): a checker that sleeps past the bound gives a FAIL line per plant, and the
    loop goes on to the next plant instead of ending the run."""

    plants = [("first", "x", "jobs:", "jobs:"), ("second", "x", "jobs:", "jobs:")]
    with tempfile.TemporaryDirectory(prefix="ci-contract-timeout-") as directory:
        sleeper = Path(directory) / "sleeper.py"
        sleeper.write_text("import time\ntime.sleep(30)\n", encoding="utf-8")
        try:
            failed, lines = run_plants("jobs:\n", plants, checker=sleeper, timeout=1.0)
        except Exception as exc:  # noqa: BLE001 - the case reports what escaped the harness
            return [f"FAIL checker-timeout: the harness ended on {type(exc).__name__}: {exc}"]
    wanted = [line for line in lines if line.startswith(("FAIL first:", "FAIL second:")) and "timed out" in line]
    if failed != 2 or len(wanted) != 2:
        return [f"FAIL checker-timeout: want a timed-out FAIL line for both plants, got {lines}"]
    return [f"ok checker-timeout: {wanted[0]}"]


def main() -> int:
    failed = 0
    base, how = with_fleet_legs(WORKFLOW.read_text(encoding="utf-8"))
    if base is None:
        print(f"FAIL fleet-legs: {how}")
        return 1
    with tempfile.TemporaryDirectory(prefix="ci-contract-base-") as directory:
        target = Path(directory) / "ci.yml"
        target.write_text(base, encoding="utf-8")
        result = run_check(target)
    if result.returncode != 0:
        print(f"FAIL unplanted: {how} fails its contract (exit {result.returncode}): {result.stdout.strip()}")
        failed += 1
    else:
        print(f"ok unplanted: {how}")
    for case in REQUIRED_CASES:
        if f"ok {case}" not in result.stdout.splitlines():
            print(f"FAIL case-present {case}: the checker prints no `ok {case}` on the unplanted base")
            failed += 1
    plant_failed, lines = run_plants(base, PLANTS + FLEET_PLANTS)
    failed += plant_failed
    for line in lines:
        print(line)
    eq_failed, lines = run_equivalents(base, EQUIVALENTS)
    failed += eq_failed
    for line in lines:
        print(line)
    for line in check_timeout_case():
        print(line)
        failed += line.startswith("FAIL")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
