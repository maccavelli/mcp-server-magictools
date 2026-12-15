#!/usr/bin/env python3
"""Tests for ci_contract_check.py (0045-MADR C8, K1; 0048-MADR G11): each case seen failing on a planted copy of ci.yml.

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
    # 0048-MADR G18: a new job for the module in release.needs and its if: is refused.
    ("fleet job added to release", "release-tag-needs-smoke",
     "    needs: [go, go-native, smoke, race]\n    if: >-\n"
     "      !cancelled() && needs.go.result == 'success' && needs.go-native.result == 'success' &&\n",
     "    needs: [go, go-native, smoke, race, fleet]\n    if: >-\n"
     "      !cancelled() && needs.go.result == 'success' && needs.go-native.result == 'success' &&\n"
     "      needs.fleet.result == 'success' &&\n"),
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
     "    needs: [go]\n    if: startsWith(github.ref, 'refs/tags/v')\n    strategy:",
     "    needs: [go]\n    if:\n      startsWith(github.ref, 'refs/tags/v')\n    strategy:"),
    # The fleet tidy body is compared after trailing whitespace is dropped, and only that (pass 2 delta).
    ("fleet-tidy-trailing-whitespace", "fleet-tidy",
     "          go mod tidy\n          if ! diff -q go.mod /tmp/fleet-go.mod.bak",
     "          go mod tidy  \t\n          if ! diff -q go.mod /tmp/fleet-go.mod.bak"),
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


# Cases the checker must print `ok` for on the base workflow (T1, T2, L20c; 0048-MADR G11).
REQUIRED_CASES = ["smoke-tag-only", "release-tag-needs-smoke", "smoke-no-live", "fleet-gofmt", "fleet-tidy",
                  "fleet-vet-test", "fleet-native", "fleet-consumer-smoke", "fleet-boundary-step", "tags-v-only",
                  "fleet-vulncheck", "fleet-gowork-off"]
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
