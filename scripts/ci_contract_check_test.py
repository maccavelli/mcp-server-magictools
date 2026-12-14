#!/usr/bin/env python3
"""Tests for ci_contract_check.py (0045-MADR C8, K1): each case seen failing on a planted copy of ci.yml.

Each plant replaces one anchor (which must occur exactly once) in a copy of the repository's workflow, written to a
temporary directory; the checker must then print `FAIL <case>` for the plant's case and exit 1. The unplanted
workflow must pass every case. Each test prints `ok <name>` or `FAIL <name>: <why>`; exit 1 on any FAIL.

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
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v')\n    strategy:",
     "    needs: [go]\n    strategy:"),
    ("smoke widened to every push event", "smoke-tag-only",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v')\n    strategy:",
     "    needs: [go]\n    if: github.event_name == 'push'\n    strategy:"),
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
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v')\n    strategy:",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v')\n      || true\n    strategy:"),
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
]


# Valid YAML rewrites of an `if:` the checker must still accept: (name, case that must stay ok, anchor, replacement).
EQUIVALENTS: list[tuple[str, str, str, str]] = [
    ("smoke-if-next-line", "smoke-tag-only",
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v')\n    strategy:",
     "    needs: [go]\n    if:\n      startsWith(github.ref, 'refs/tags/v')\n    strategy:"),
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


# Cases the checker must print `ok` for on the real workflow (T1, T2, L20c).
REQUIRED_CASES = ["smoke-tag-only", "release-tag-needs-smoke", "smoke-no-live"]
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
    original = WORKFLOW.read_text(encoding="utf-8")
    result = run_check(WORKFLOW)
    if result.returncode != 0:
        print(f"FAIL unplanted: the workflow fails its contract (exit {result.returncode}): {result.stdout.strip()}")
        failed += 1
    else:
        print("ok unplanted")
    for case in REQUIRED_CASES:
        if f"ok {case}" not in result.stdout.splitlines():
            print(f"FAIL case-present {case}: the checker prints no `ok {case}` on the unplanted workflow")
            failed += 1
    plant_failed, lines = run_plants(original, PLANTS)
    failed += plant_failed
    for line in lines:
        print(line)
    eq_failed, lines = run_equivalents(original, EQUIVALENTS)
    failed += eq_failed
    for line in lines:
        print(line)
    for line in check_timeout_case():
        print(line)
        failed += line.startswith("FAIL")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
