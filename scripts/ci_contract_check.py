#!/usr/bin/env python3
"""Hold .github/workflows/ci.yml to the release contract of 0045-MADR (rows C1 to C8, H4, I2, K1, V2).

A line-oriented reader of the workflow's job blocks: no YAML parser (a new dependency) is needed for the few facts
checked, and a job block is every line from `  <job>:` under `jobs:` to the next job. Cases:

  release-read-only         release has `permissions: contents: read` and no write scope, its checkout sets
                            `persist-credentials: false`, and it references no `secrets.` (C6)
  smoke-no-secrets          the smoke job references no `secrets.` (I2)
  smoke-no-live             no smoke step passes --live-snapshot or --live-endpoint (L20c)
  publish-tag-only          publish's `if:` starts with the v* tag test as a conjunction, with no `||` (C3, T3)
  smoke-tag-only            smoke's `if:` is exactly the tag expression or a manual dispatch (T1, PT1)
  dispatch-trigger          on: holds a workflow_dispatch key, so a dispatch can start the smokes (PT1)
  release-needs-smoke       release needs smoke (C3, C4)
  release-tag-needs-smoke   release needs go, go-native, smoke and race and carries T2's `if:` exactly
  installer-needs-release   installer-check needs release (C3) and carries T2's result-checking `if:` exactly
  publish-needs-release     publish needs release and installer-check (C3) and carries T2's `if:` exactly
  vulncheck-pinned          release installs govulncheck@v1.11.0 and runs scripts/asset_vulncheck.py (V1, V2)
  setup-python-pinned       every setup-python in smoke is pinned by a 40-hex commit, and there is one (H4)
  rehearsal-version-output  the go job's build step runs on every run and writes version=0.0.0 off a tag (C2)
  build-kind-release        every `make build-all` in that step passes BUILD_KIND=release, on both branches (K1)

The nested fleet module's legs (0048-MADR G1 to G3, G6 to G8, G11, G16, G17, G20; section 11, "Fleet legs"):

  fleet-gofmt               the go job's Gofmt step runs `gofmt -l cmd internal fleet` (G1)
  fleet-tidy                the go job has "Go mod tidy is clean (fleet)" in fleet/, after the root tidy step (G2)
  fleet-vet-test            the go job has "Vet (fleet)" and "Test (fleet, cgo-free)" in fleet/, after the root test
                            step (G3)
  fleet-native              go-native has "Build (fleet)", "Vet (fleet)" and "Test (fleet)" in fleet/ (G6)
  fleet-consumer-smoke      the go job runs scripts/fleet_consumer_smoke.py, and go-native runs it on both runner
                            families with the interpreter name of each (G7)
  fleet-boundary-step       the go job has "Fleet boundary check" after "Workflow contract", running the boundary
                            check's tests and then the check (B1 to B5, G21)
  tags-v-only               on.push.tags is exactly v*, so a fleet/v* tag starts no run (G8)
  fleet-vulncheck           release has "Fleet source has no called vulnerable code" in fleet/, after the asset scan,
                            running the installed govulncheck in source mode (G16)
  fleet-gowork-off          every step with `working-directory: fleet` sets GOWORK off, and there is one (G17)

The test fault scan (0052-MADR Amendment 1, W14, W15, W24):

  test-fault-scan-step      the go job has "Test fault scan" after "Fleet boundary check", its run block starting
                            `set -euo pipefail` and running the scan's tests, `--static`, then the scan (W15)

The attributes every step and job can carry, the race and Lint steps, and the reader's layout (0045-MADR pass 6, rows
CC1 to CC20):

  no-continue-on-error      continue-on-error: is absent or exactly false on every job and every step; a step's key is
                            read eight spaces in or on its first line, and a quoted key is the same key (CC1, CC2)
  step-if-pinned            a step-level if: only on STEP_IF_ALLOWED's four (job, step name, value) triples, each on
                            exactly one step; the value folded over more-indented lines, as T3 folds (CC3)
  job-if-pinned             no job-level if: except on smoke, release, installer-check and publish, whose exact
                            strings T1 and T2 pin (CC4)
  step-shell-pinned         a step-level shell: only on STEP_SHELL_ALLOWED's two triples, each on exactly one step (CC5)
  defaults-pinned           no workflow-level defaults:; a job-level one only on go-native, exactly
                            `run: shell: ${{ matrix.shell }}`; each go-native matrix row sets shell: bash, repeats no
                            key and holds no [, { or quote inside its braces, and its matrix: holds no key but include
                            (CC6)
  race-make-race            the race job has one step named Race, whose run is exactly `make race`, inline (CC7)
  lint-three-goos           the go job's one Lint step has LINT_BODY as its `run: |` body, under run_block() (CC8)
  layout                    every line at column 0 but a comment is a bare key and a colon; under jobs:, outside
                            block-scalar bodies: no line is under four spaces in but a bare job key, every key line
                            four or eight spaces in is a key and a colon (so `key :`, `key<TAB>:`, `? key` and
                            `!!str key:` FAIL), a list item is six spaces in (a step) or ten under include: (a matrix
                            row), no step is a flow mapping, no line holds an anchor or alias, tagged or not,
                            whatever its name, a steps: key holds no inline value, and every other line of a steps
                            region is a step's, after its first line and eight or more spaces in (CC9); each
                            job's first line, and its steps:, if:, continue-on-error:, defaults: and needs:, are four
                            spaces in (CC17); each step line is six spaces, a dash, one
                            space and a key, and no step opens with a lone dash (CC18); no key at job or step level is
                            quoted (CC19); each matrix row is a one-line { ... } (CC20)

LINT_BODY is the third place a golangci-lint bump must change, with ci.yml's Lint step and the Makefile's lint hint
(CC8's maintenance cost): a bump that misses it fails lint-three-goos.

Each prints `ok <case>` or `FAIL <case>: <why>` and the run goes on; exit 1 on any FAIL, 2 when the file cannot be
read or holds no jobs.

    python3 scripts/ci_contract_check.py [--workflow .github/workflows/ci.yml]
"""

from __future__ import annotations

import argparse
import operator
import re
import sys
from collections.abc import Callable
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
WORKFLOW = ROOT / ".github" / "workflows" / "ci.yml"
JOB = re.compile(r"^  ([A-Za-z0-9_-]+):\s*$")
TOP = re.compile(r"^[A-Za-z_]")
COMMIT = re.compile(r"[0-9a-f]{40}")
ANY_SETUP_PYTHON = re.compile(r"uses:\s*actions/setup-python@(\S+)")
GOVULNCHECK_PIN = "go install golang.org/x/vuln/cmd/govulncheck@v1.11.0"
TAG_IF = "startsWith(github.ref, 'refs/tags/v')"
# T1 as amended 2026-12-21 (PT1): smoke also runs on a manual dispatch of any ref.
SMOKE_IF = f"{TAG_IF} || github.event_name == 'workflow_dispatch'"
# T1 and T2 of 0045-MADR, pinned as exact strings (T3); a folded `>-` value is compared joined by single spaces.
RELEASE_IF = (
    "!cancelled() && needs.go.result == 'success' && needs.go-native.result == 'success' && "
    "needs.race.result == 'success' && (needs.smoke.result == 'success' || "
    f"(needs.smoke.result == 'skipped' && !{TAG_IF}))"
)
INSTALLER_IF = "\"!cancelled() && needs.go.result == 'success' && needs.release.result == 'success'\""
PUBLISH_IF = (
    f"{TAG_IF} && !cancelled() && needs.release.result == 'success' && "
    "needs.installer-check.result == 'success'"
)


def jobs(text: str) -> dict[str, list[str]]:
    """Each job's lines, from its `  <name>:` line to the next job's."""

    out: dict[str, list[str]] = {}
    inside = False
    current: str | None = None
    for line in text.splitlines():
        if TOP.match(line):
            inside = line.startswith("jobs:")
            current = None
            continue
        if not inside:
            continue
        match = JOB.match(line)
        if match:
            current = match.group(1)
            out[current] = []
            continue
        if current is not None:
            out[current].append(line)
    return out


def key_value(block: list[str], key: str) -> str | None:
    """The value of a job-level key (four spaces in), such as needs or if."""

    prefix = f"    {key}:"
    for line in block:
        if line.startswith(prefix):
            return line[len(prefix):].strip()
    return None


def if_value(block: list[str]) -> str | None:
    """A job's `if:` as one string. Every more-indented line after it continues the value, as YAML continues a
    plain scalar as well as a folded (`>-`) one, and is joined by a single space (T3 as amended 2026-12-13)."""

    for index, line in enumerate(block):
        if not line.startswith("    if:"):
            continue
        rest = line.split(":", 1)[1].strip()
        parts: list[str] = [rest] if rest and rest not in (">-", ">", "|", "|-") else []
        for follower in block[index + 1:]:
            if follower.startswith("     ") and follower.strip():
                parts.append(follower.strip())
            elif follower.strip():
                break
        return " ".join(parts)
    return None


def needs(block: list[str]) -> set[str]:
    value = key_value(block, "needs") or ""
    return {item.strip() for item in value.strip("[]").split(",") if item.strip()}


def child_lines(block: list[str], key: str) -> list[str]:
    """The lines nested under a job-level key such as permissions."""

    out: list[str] = []
    collecting = False
    for line in block:
        if line.startswith(f"    {key}:"):
            collecting = True
            rest = line.split(":", 1)[1].strip()
            if rest:
                out.append(rest)
            continue
        if collecting:
            if line.startswith("      ") or not line.strip():
                if line.strip():
                    out.append(line.strip())
                continue
            break
    return out


def steps(block: list[str]) -> list[list[str]]:
    """The job's steps, each the lines from its `      - ` line to the next."""

    out: list[list[str]] = []
    for line in block:
        if line.startswith("      - "):
            out.append([line])
        elif out and (line.startswith("        ") or not line.strip()):
            out[-1].append(line)
    return out


def step_named(block: list[str], step_id: str) -> list[str] | None:
    for step in steps(block):
        if any(line.strip() == f"id: {step_id}" for line in step):
            return step
    return None


Check = Callable[[dict[str, list[str]]], list[str]]


def check_release_read_only(all_jobs: dict[str, list[str]]) -> list[str]:
    block = all_jobs.get("release")
    if block is None:
        return ["no release job"]
    problems = []
    permissions = child_lines(block, "permissions")
    if "contents: read" not in permissions:
        problems.append(f"permissions are {permissions}, want contents: read")
    if any("write" in p for p in permissions):
        problems.append(f"a write scope in {permissions}")
    checkout = [s for s in steps(block) if any("actions/checkout@" in line for line in s)]
    if not checkout or not all(any(line.strip() == "persist-credentials: false" for line in s) for s in checkout):
        problems.append("its checkout does not set persist-credentials: false")
    if any("secrets." in line for line in block):
        problems.append("it references secrets.")
    return problems


def check_smoke_no_secrets(all_jobs: dict[str, list[str]]) -> list[str]:
    block = all_jobs.get("smoke")
    if block is None:
        return ["no smoke job"]
    return ["it references secrets."] if any("secrets." in line for line in block) else []


def check_publish_tag_only(all_jobs: dict[str, list[str]]) -> list[str]:
    block = all_jobs.get("publish")
    if block is None:
        return ["no publish job"]
    condition = if_value(block) or ""
    if not condition.startswith(f"{TAG_IF} && ") or "||" in condition:
        return [f"its if is {condition!r}, want {TAG_IF} && ... with no ||"]
    return []


LIVE_FLAGS = ("--live-snapshot", "--live-endpoint")


def check_smoke_no_live(all_jobs: dict[str, list[str]]) -> list[str]:
    """L20c: the live-provider family never runs in CI, so no smoke step passes its local-mode flags."""

    block = all_jobs.get("smoke")
    if block is None:
        return ["no smoke job"]
    hits = [line.strip() for line in block if any(flag in line for flag in LIVE_FLAGS)]
    return [f"smoke passes a local-mode flag: {hits}"] if hits else []


def needs_check(job: str, wanted: set[str], exact_if: str | None = None) -> Check:
    """The job needs every name in wanted; with exact_if, its `if:` is that string exactly (T3: pinned, not parsed)."""

    def check(all_jobs: dict[str, list[str]]) -> list[str]:
        block = all_jobs.get(job)
        if block is None:
            return [f"no {job} job"]
        problems = []
        missing = sorted(wanted - needs(block))
        if missing:
            problems.append(f"{job} needs {sorted(needs(block))}, missing {missing}")
        if exact_if is not None and if_value(block) != exact_if:
            problems.append(f"{job}'s if is {if_value(block)!r}, want {exact_if!r}")
        return problems

    return check


def check_smoke_tag_only(all_jobs: dict[str, list[str]]) -> list[str]:
    block = all_jobs.get("smoke")
    if block is None:
        return ["no smoke job"]
    condition = if_value(block)
    return [] if condition == SMOKE_IF else [f"smoke's if is {condition!r}, want {SMOKE_IF!r}"]


def check_vulncheck_pinned(all_jobs: dict[str, list[str]]) -> list[str]:
    block = all_jobs.get("release")
    if block is None:
        return ["no release job"]
    text = "\n".join(block)
    problems = []
    if GOVULNCHECK_PIN not in text:
        problems.append(f"release does not run {GOVULNCHECK_PIN!r}")
    if "govulncheck@latest" in text or re.search(r"govulncheck@(?!v1\.11\.0\b)", text):
        problems.append("release installs another govulncheck")
    if "scripts/asset_vulncheck.py" not in text:
        problems.append("release does not run scripts/asset_vulncheck.py")
    return problems


def check_setup_python_pinned(all_jobs: dict[str, list[str]]) -> list[str]:
    block = all_jobs.get("smoke")
    if block is None:
        return ["no smoke job"]
    refs = [m.group(1) for m in (ANY_SETUP_PYTHON.search(line) for line in block) if m]
    if not refs:
        return ["smoke does not set up Python"]
    unpinned = [ref for ref in refs if not COMMIT.fullmatch(ref)]
    return [f"setup-python not pinned by commit: {unpinned}"] if unpinned else []


def build_step(all_jobs: dict[str, list[str]]) -> tuple[list[str] | None, list[str]]:
    block = all_jobs.get("go")
    if block is None:
        return None, ["no go job"]
    step = step_named(block, "build")
    if step is None:
        return None, ["the go job has no step with id: build"]
    return step, []


def check_rehearsal_version_output(all_jobs: dict[str, list[str]]) -> list[str]:
    step, problems = build_step(all_jobs)
    if step is None:
        return problems
    if any(line.strip().startswith("if:") for line in step):
        problems.append("the build step has an if: it must run on every run")
    if not any("version=0.0.0" in line and "GITHUB_OUTPUT" in line for line in step):
        problems.append("the build step writes no version=0.0.0 to GITHUB_OUTPUT off a tag")
    return problems


def check_build_kind_release(all_jobs: dict[str, list[str]]) -> list[str]:
    step, problems = build_step(all_jobs)
    if step is None:
        return problems
    builds = [line.strip() for line in step if "make build-all" in line]
    if len(builds) < 2:
        problems.append(f"want a make build-all on the tag branch and on the rehearsal branch, found {builds}")
    lacking = [line for line in builds if "BUILD_KIND=release" not in line.split()]
    if lacking:
        problems.append(f"make build-all without BUILD_KIND=release: {lacking}")
    return problems


FLEET_DIR = "fleet"
GOWORK_OFF = {"off", "\"off\"", "'off'"}
FLEET_SMOKE = "scripts/fleet_consumer_smoke.py"
FLEET_VULNCHECK = "\"$(go env GOPATH)/bin/govulncheck\" ./..."


def step_name(step: list[str]) -> str | None:
    first = step[0].strip()
    return first[len("- name:"):].strip() if first.startswith("- name:") else None


def steps_named(block: list[str], name: str) -> list[tuple[int, list[str]]]:
    """Every step of the block with this exact name, with its position among the block's steps."""

    return [(index, step) for index, step in enumerate(steps(block)) if step_name(step) == name]


def step_value(step: list[str], key: str) -> str | None:
    """A step-level key's inline value (eight spaces in)."""

    prefix = f"        {key}:"
    for line in step:
        if line.startswith(prefix):
            return line[len(prefix):].strip()
    return None


def step_env(step: list[str]) -> dict[str, str]:
    out: dict[str, str] = {}
    collecting = False
    for line in step:
        if line.startswith("        env:"):
            collecting = True
            continue
        if collecting:
            if line.startswith("          ") and ":" in line:
                key, value = line.strip().split(":", 1)
                out[key.strip()] = value.strip()
                continue
            if line.strip():
                break
    return out


def step_run(step: list[str]) -> list[str]:
    """The step's run commands: the inline value, or each line of a `run: |` block."""

    for index, line in enumerate(step):
        if not line.startswith("        run:"):
            continue
        rest = line.split(":", 1)[1].strip()
        if rest not in ("|", "|-", ">", ">-"):
            return [rest]
        out = []
        for follower in step[index + 1:]:
            if follower.startswith("          "):
                out.append(follower.strip())
            elif follower.strip():
                break
        return [cmd for cmd in out if cmd]
    return []


def one_step(block: list[str], job: str, name: str, problems: list[str]) -> tuple[int, list[str]] | None:
    found = steps_named(block, name)
    if len(found) != 1:
        problems.append(f"{job} has {len(found)} steps named {name!r}, want one")
        return None
    return found[0]


def fleet_step(all_jobs: dict[str, list[str]], job: str, name: str, command: str,
               after: str | None = None) -> list[str]:
    """The job has exactly one step called name, in fleet/, whose run includes command, after the step `after`."""

    block = all_jobs.get(job)
    if block is None:
        return [f"no {job} job"]
    problems: list[str] = []
    found = one_step(block, job, name, problems)
    if found is None:
        return problems
    index, step = found
    if step_value(step, "working-directory") != FLEET_DIR:
        problems.append(f"{job} step {name!r} does not set working-directory: {FLEET_DIR}")
    if command not in step_run(step):
        problems.append(f"{job} step {name!r} does not run {command!r}")
    if after is not None:
        anchor = steps_named(block, after)
        if not anchor or anchor[0][0] >= index:
            problems.append(f"{job} step {name!r} is not after {after!r}")
    return problems


GOFMT_ARGS = ["cmd", "internal", FLEET_DIR]
GOFMT_CALL = re.compile(r"\bgofmt\s+-l\b([^)\"';|&\n]*)")
# G20: the root tidy step's script over fleet/'s go.mod and go.sum, with fleet-named backups: the exact body of the
# step's `run: |` block (ci_contract_check_test.py's FLEET_TIDY, which Phase 2 writes). Lines between these are not
# allowed, so nothing can exit, restore the backups or skip the exit before or around the comparison.
FLEET_TIDY_BODY = [
    "set -euo pipefail",
    "cp go.mod /tmp/fleet-go.mod.bak",
    "cp go.sum /tmp/fleet-go.sum.bak",
    "go mod tidy",
    "if ! diff -q go.mod /tmp/fleet-go.mod.bak >/dev/null || ! diff -q go.sum /tmp/fleet-go.sum.bak >/dev/null; then",
    "  echo \"error: fleet/go.mod/go.sum are not tidy — run 'go mod tidy' in fleet/ and commit\" >&2",
    "  diff -u /tmp/fleet-go.mod.bak go.mod || true",
    "  diff -u /tmp/fleet-go.sum.bak go.sum || true",
    "  exit 1",
    "fi",
]
RUN_BLOCK_INDENT = " " * 10


def run_block(step: list[str]) -> list[str] | None:
    """The step's `run: |` body, line for line. The only normalisation: each line loses the block's own ten-space
    indentation and its trailing whitespace (str.rstrip, so a CR of a CRLF line end goes too), and blank lines at the
    end of the block are dropped. Leading indentation beyond the block's, blank lines inside it, and comments are
    compared as written. None when the step has no literal `run: |` block."""

    for index, line in enumerate(step):
        if not line.startswith("        run:"):
            continue
        if line.split(":", 1)[1].strip() != "|":
            return None
        body: list[str] = []
        for follower in step[index + 1:]:
            text = follower.rstrip()
            if not text:
                body.append("")
                continue
            if not text.startswith(RUN_BLOCK_INDENT):
                break
            body.append(text[len(RUN_BLOCK_INDENT):])
        while body and body[-1] == "":
            body.pop()
        return body
    return None


def check_fleet_gofmt(all_jobs: dict[str, list[str]]) -> list[str]:
    """The Gofmt step's gofmt -l names exactly cmd, internal and fleet, fleet last and whole (G1, G20)."""

    block = all_jobs.get("go")
    if block is None:
        return ["no go job"]
    problems: list[str] = []
    found = one_step(block, "go", "Gofmt", problems)
    if found is None:
        return problems
    calls = [match.group(1).split() for cmd in step_run(found[1]) for match in GOFMT_CALL.finditer(cmd)]
    if calls != [GOFMT_ARGS]:
        shown = [" ".join(["gofmt -l", *args]) for args in calls] or "no gofmt -l"
        problems.append(f"the Gofmt step runs {shown}, want exactly gofmt -l {' '.join(GOFMT_ARGS)}")
    return problems


def check_fleet_tidy(all_jobs: dict[str, list[str]]) -> list[str]:
    problems = fleet_step(all_jobs, "go", "Go mod tidy is clean (fleet)", "go mod tidy", after="Go mod tidy is clean")
    block = all_jobs.get("go") or []
    for _, step in steps_named(block, "Go mod tidy is clean (fleet)"):
        body = run_block(step)
        if body is None:
            problems.append("the fleet tidy step has no literal `run: |` block")
            continue
        if body != FLEET_TIDY_BODY:
            first = next((n for n, (got, want) in enumerate(zip(body, FLEET_TIDY_BODY)) if got != want),
                         min(len(body), len(FLEET_TIDY_BODY)))
            got = body[first] if first < len(body) else "<end of block>"
            want = FLEET_TIDY_BODY[first] if first < len(FLEET_TIDY_BODY) else "<end of block>"
            problems.append(f"the fleet tidy step's run block differs at its line {first + 1}: {got!r}, want {want!r}")
    return problems


def check_fleet_vet_test(all_jobs: dict[str, list[str]]) -> list[str]:
    return (fleet_step(all_jobs, "go", "Vet (fleet)", "go vet ./...", after="Test (cgo-free, all packages)")
            + fleet_step(all_jobs, "go", "Test (fleet, cgo-free)", "CGO_ENABLED=0 go test ./...", after="Vet (fleet)"))


def check_fleet_native(all_jobs: dict[str, list[str]]) -> list[str]:
    return (fleet_step(all_jobs, "go-native", "Build (fleet)", "go build ./...", after="Test")
            + fleet_step(all_jobs, "go-native", "Vet (fleet)", "go vet ./...", after="Build (fleet)")
            + fleet_step(all_jobs, "go-native", "Test (fleet)", "go test ./...", after="Vet (fleet)"))


def check_fleet_consumer_smoke(all_jobs: dict[str, list[str]]) -> list[str]:
    problems: list[str] = []
    go_block = all_jobs.get("go")
    if go_block is None:
        problems.append("no go job")
    else:
        found = one_step(go_block, "go", "Fleet consumer smoke", problems)
        if found is not None and step_run(found[1]) != [f"python3 {FLEET_SMOKE}"]:
            problems.append(f"the go job's consumer smoke runs {step_run(found[1])}, want python3 {FLEET_SMOKE}")
    native = all_jobs.get("go-native")
    if native is None:
        return [*problems, "no go-native job"]
    wanted = {"runner.os != 'Windows'": f"python3 {FLEET_SMOKE}", "runner.os == 'Windows'": f"python {FLEET_SMOKE}"}
    got = {step_value(step, "if"): step_run(step) for _, step in steps_named(native, "Fleet consumer smoke")}
    if len(steps_named(native, "Fleet consumer smoke")) != 2:
        problems.append(f"go-native has {len(steps_named(native, 'Fleet consumer smoke'))} consumer smoke steps, want 2")
    for condition, command in wanted.items():
        if got.get(condition) != [command]:
            problems.append(f"go-native has no consumer smoke step with if: {condition} running {command}")
    return problems


def check_fleet_boundary_step(all_jobs: dict[str, list[str]]) -> list[str]:
    block = all_jobs.get("go")
    if block is None:
        return ["no go job"]
    problems: list[str] = []
    found = one_step(block, "go", "Fleet boundary check", problems)
    if found is None:
        return problems
    index, step = found
    commands = step_run(step)
    want = ["python3 scripts/fleet_boundary_check_test.py", "python3 scripts/fleet_boundary_check.py"]
    if [cmd for cmd in commands if cmd in want] != want:
        problems.append(f"the boundary step runs {commands}, want the test and then the check")
    contract = steps_named(block, "Workflow contract")
    if not contract or contract[0][0] >= index:
        problems.append("the boundary step is not after Workflow contract")
    return problems


FAULT_SCAN_COMMANDS = ["python3 scripts/test_fault_scan_test.py", "python3 scripts/test_fault_scan.py --static",
                       "python3 scripts/test_fault_scan.py"]


def check_test_fault_scan_step(all_jobs: dict[str, list[str]]) -> list[str]:
    """0052-MADR Amendment 1, W15: the go job has one "Test fault scan" step after "Fleet boundary check", whose run
    block starts `set -euo pipefail` and runs the scan's tests, the static check and the scan, in that order."""

    block = all_jobs.get("go")
    if block is None:
        return ["no go job"]
    problems: list[str] = []
    found = one_step(block, "go", "Test fault scan", problems)
    if found is None:
        return problems
    index, step = found
    commands = step_run(step)
    if commands[:1] != ["set -euo pipefail"]:
        problems.append(f"the fault scan step's run block does not start with set -euo pipefail: {commands[:1]}")
    if [cmd for cmd in commands if cmd in FAULT_SCAN_COMMANDS] != FAULT_SCAN_COMMANDS:
        problems.append(f"the fault scan step runs {commands}, want the scan's tests, then --static, then the scan")
    boundary = steps_named(block, "Fleet boundary check")
    if not boundary or boundary[0][0] >= index:
        problems.append("the fault scan step is not after Fleet boundary check")
    return problems


def check_fleet_vulncheck(all_jobs: dict[str, list[str]]) -> list[str]:
    return fleet_step(all_jobs, "release", "Fleet source has no called vulnerable code", FLEET_VULNCHECK,
                      after="Release assets carry no linked vulnerable code")


def check_fleet_gowork_off(all_jobs: dict[str, list[str]]) -> list[str]:
    problems: list[str] = []
    seen = 0
    for job, block in all_jobs.items():
        for step in steps(block):
            if step_value(step, "working-directory") != FLEET_DIR:
                continue
            seen += 1
            if step_env(step).get("GOWORK") not in GOWORK_OFF:
                problems.append(f"{job} step {step_name(step)!r} runs in fleet/ without GOWORK: off")
    if not seen:
        problems.append("no step runs in fleet/")
    return problems


def push_tags(text: str) -> list[str] | None:
    """on.push.tags as a list of patterns, quotes dropped; None when the workflow has no such list."""

    section = None
    in_push = False
    tags: list[str] | None = None
    for line in text.splitlines():
        if TOP.match(line):
            section = line.split(":", 1)[0]
            continue
        if section != "on":
            continue
        if re.match(r"^  \S", line):
            in_push = line.strip() == "push:"
            continue
        if not in_push:
            continue
        if line.startswith("    tags:"):
            inline = line.split(":", 1)[1].strip()
            tags = [t.strip().strip("'\"") for t in inline.strip("[]").split(",") if t.strip()] if inline else []
            continue
        if tags is not None and re.match(r"^      - ", line):
            tags.append(line.strip()[2:].strip().strip("'\""))
        elif tags is not None and re.match(r"^    \S", line):
            break
    return tags


def check_dispatch_trigger(text: str) -> list[str]:
    in_on = False
    for line in text.splitlines():
        if TOP.match(line):
            in_on = line.split(":", 1)[0] == "on"
            continue
        if in_on and line.rstrip() == "  workflow_dispatch:":
            return []
    return ["on: has no workflow_dispatch key (PT1)"]


def check_tags_v_only(text: str) -> list[str]:
    tags = push_tags(text)
    if tags is None:
        return ["on.push has no tags list"]
    return [] if tags == ["v*"] else [f"on.push.tags is {tags}, want exactly ['v*']"]


# 0045-MADR pass 6 (CC1 to CC20): every step's and job's continue-on-error:, if:, shell: and defaults:, the race and
# Lint steps, and the layout the line reader reads.
BLOCK_INDICATOR = re.compile(r"^[|>](?:[1-9][+-]?|[+-][1-9]?)?$")
# A step key eight spaces in, or on the step's first line after its dash; a quoted key is the same key.
STEP_KEY = re.compile(r"""^(?:      - |        )(["']?)([A-Za-z0-9_-]+)\1:(?:\s+(.*))?$""")
JOB_KEY = re.compile(r"""^    (["']?)([A-Za-z0-9_-]+)\1:(?:\s+(.*))?$""")
# A continuation line is indented past its key: past column 8 for a step key, past column 4 for a job key.
STEP_FOLD = " " * 9
JOB_FOLD = " " * 5
COE = "continue-on-error"


def folded(lines: list[str], index: int, rest: str, fold: str) -> str:
    """A key's value as one string: its inline part, then every following line indented past the key, joined by a
    single space (T3's fold); a block indicator alone (`>-`, `|`) is dropped, as if_value() drops it."""

    parts: list[str] = [rest] if rest and not BLOCK_INDICATOR.match(rest) else []
    for follower in lines[index + 1:]:
        if follower.startswith(fold) and follower.strip():
            parts.append(follower.strip())
        elif follower.strip():
            break
    return " ".join(parts)


def step_attr(step: list[str], key: str) -> str | None:
    """A step key's value (CC1, CC3, CC5): read eight spaces in or on the step's first line, the key's quotes dropped,
    folded over more-indented continuation lines. None when the step has no such key."""

    for index, line in enumerate(step):
        match = STEP_KEY.match(line)
        if match and match.group(2) == key:
            return folded(step, index, (match.group(3) or "").strip(), STEP_FOLD)
    return None


def step_inline(step: list[str], key: str) -> str | None:
    """A step key's inline part only, the text on its own line (CC7: the race step's run is inline)."""

    for line in step:
        match = STEP_KEY.match(line)
        if match and match.group(2) == key:
            return (match.group(3) or "").strip()
    return None


def job_attr(block: list[str], key: str) -> str | None:
    """A job key's value (CC2, CC6): four spaces in, the key's quotes dropped, folded as step_attr() folds."""

    for index, line in enumerate(block):
        match = JOB_KEY.match(line)
        if match and match.group(2) == key:
            return folded(block, index, (match.group(3) or "").strip(), JOB_FOLD)
    return None


def step_label(step: list[str], index: int) -> str:
    """The step's name, or its position in its job when it has none (CC3)."""

    return step_attr(step, "name") or f"#{index + 1}"


def check_no_continue_on_error(all_jobs: dict[str, list[str]]) -> list[str]:
    """CC1, CC2: continue-on-error: is absent or exactly false on every job and every step."""

    problems: list[str] = []
    for job, block in all_jobs.items():
        job_value = job_attr(block, COE)
        if job_value not in (None, "false"):
            problems.append(f"job {job} has {COE}: {job_value!r}, want none or false")
        step_values = [(index, step, step_attr(step, COE)) for index, step in enumerate(steps(block))]
        for index, step, value in step_values:
            if value not in (None, "false"):
                problems.append(f"{job} step {step_label(step, index)!r} has {COE}: {value!r}, want none or false")
    return problems


# CC3 and CC5: the only (job, step name, value) triples that may carry a step-level if: or shell:, each on one step.
STEP_IF_ALLOWED = (
    ("go-native", "Fleet consumer smoke", "runner.os != 'Windows'"),
    ("go-native", "Fleet consumer smoke", "runner.os == 'Windows'"),
    ("go-native", "Installer (PowerShell harness, pwsh)", "runner.os == 'Windows'"),
    ("go-native", "Installer (PowerShell harness, Windows PowerShell 5.1)", "runner.os == 'Windows'"),
)
STEP_SHELL_ALLOWED = (
    ("smoke", "Smokes", "bash"),
    ("installer-check", "Install the staged release with its own installer", "bash"),
)


Triple = tuple[str, "str | None", str]
KeyedStep = tuple[str, int, list[str], str]


def keyed_steps(all_jobs: dict[str, list[str]], key: str) -> list[KeyedStep]:
    """(job, position, step, value) for every step that carries key, its value read by step_attr() (CC3, CC5)."""

    out: list[KeyedStep] = []
    for job, block in all_jobs.items():
        for index, step in enumerate(steps(block)):
            value = step_attr(step, key)
            if value is not None:
                out.append((job, index, step, value))
    return out


def unallowed(found: list[KeyedStep], key: str, allowed: tuple[tuple[str, str, str], ...],
              same: Callable[[Triple, Triple], bool] = operator.eq) -> list[str]:
    """Every found step matches an allowed (job, step name, value) triple exactly, and each triple matches exactly one
    step: a step takes the first triple it matches that no earlier step took (CC3, CC5). Each case calls this from
    its own lines, so that a plant weakens one case only."""

    problems: list[str] = []
    unused: list[Triple] = list(allowed)
    for job, index, step, value in found:
        triple = (job, step_attr(step, "name"), value)
        match = next((entry for entry in unused if same(entry, triple)), None)
        if match is None:
            problems.append(f"{job} step {step_label(step, index)!r} has {key}: {value!r}, which no unused "
                            f"allowed triple names")
            continue
        unused.remove(match)
    problems.extend(f"no step is {job} {name!r} with {key}: {value!r}" for job, name, value in unused)
    return problems


def check_step_if_pinned(all_jobs: dict[str, list[str]]) -> list[str]:
    """CC3: a step-level if: only on STEP_IF_ALLOWED's triples, each on exactly one step."""

    found = keyed_steps(all_jobs, "if")
    return unallowed(found, "if", STEP_IF_ALLOWED)


def check_step_shell_pinned(all_jobs: dict[str, list[str]]) -> list[str]:
    """CC5: a step-level shell: only on STEP_SHELL_ALLOWED's triples, each on exactly one step."""

    found = keyed_steps(all_jobs, "shell")
    return unallowed(found, "shell", STEP_SHELL_ALLOWED)


# CC4: T1 and T2 pin these jobs' if: exactly, in their own cases; no other job carries one.
T_IF_JOBS = ("smoke", "release", "installer-check", "publish")


def check_job_if_pinned(all_jobs: dict[str, list[str]]) -> list[str]:
    unpinned = [(job, block) for job, block in all_jobs.items() if job not in T_IF_JOBS]
    return [f"job {job} has if: {if_value(block)!r}; only {', '.join(T_IF_JOBS)} carry one (T1, T2)"
            for job, block in unpinned if if_value(block) is not None]


# CC6: go-native's defaults:, exactly, and its matrix.
NATIVE_DEFAULTS = ["run:", "shell: ${{ matrix.shell }}"]
TOP_DEFAULTS = re.compile(r"""^(["']?)defaults\1\s*:""")
MATRIX_KEY = re.compile(r"""^      (["']?)matrix\1:""")


def indent_of(line: str) -> int:
    return len(line) - len(line.lstrip(" "))


def matrix_of(block: list[str]) -> tuple[list[str], list[str]]:
    """The keys directly under the job's `matrix:` (eight spaces in), quotes dropped, and its list items, each
    without its dash."""

    keys: list[str] = []
    rows: list[str] = []
    inside = False
    for line in block:
        if MATRIX_KEY.match(line):
            inside = True
            continue
        if not inside or not line.strip() or line.lstrip().startswith("#"):
            continue
        if indent_of(line) <= 6:
            break
        if line.lstrip().startswith("-"):
            rows.append(line.strip()[1:].strip())
        elif indent_of(line) == 8:
            keys.append(line.strip().split(":", 1)[0].strip("\"'"))
    return keys, rows


def flow_row(row: str) -> dict[str, str]:
    """A one-line `{ key: value, ... }` matrix row as a mapping; empty when the row is not one."""

    if not (row.startswith("{") and row.endswith("}")):
        return {}
    out: dict[str, str] = {}
    for item in row[1:-1].split(","):
        key, sep, value = item.partition(":")
        if sep:
            out[key.strip()] = value.strip()
    return out


# CC6 (pass 2): flow_row() splits on commas, so a row is read only when the split is the mapping YAML reads: no key
# twice, and no flow sequence, nested mapping or quoted scalar inside the braces. Today's go-native rows hold none.
ROW_NESTING = re.compile(r"""[\[\]{}"']""")


def row_inner(row: str) -> str:
    """A one-line `{ ... }` row without its braces; any other row as it is."""

    return row[1:-1] if row.startswith("{") and row.endswith("}") else row


def row_keys(row: str) -> list[str]:
    """The keys of a row as flow_row() splits it, in order, repeats kept."""

    return [key.strip() for key, sep, _ in (item.partition(":") for item in row_inner(row).split(",")) if sep]


def check_defaults_pinned(text: str) -> list[str]:
    """CC6: no workflow-level defaults:; a job-level one only on go-native, exactly NATIVE_DEFAULTS; each go-native
    matrix row sets shell: bash, repeats no key and holds no [, { or quote inside its braces; go-native's matrix:
    holds no key but include."""

    problems: list[str] = []
    if any(TOP_DEFAULTS.match(line) for line in text.splitlines()):
        problems.append("the workflow has a top-level defaults:")
    all_jobs = jobs(text)
    for job, block in all_jobs.items():
        if job != "go-native" and job_attr(block, "defaults") is not None:
            problems.append(f"job {job} has defaults:; only go-native may")
    native = all_jobs.get("go-native")
    if native is None:
        return [*problems, "no go-native job"]
    if child_lines(native, "defaults") != NATIVE_DEFAULTS:
        problems.append(f"go-native's defaults are {child_lines(native, 'defaults')}, want {NATIVE_DEFAULTS}")
    keys, rows = matrix_of(native)
    extra = [key for key in keys if key != "include"]
    if extra:
        problems.append(f"go-native's matrix: holds {extra} beside include")
    if not rows:
        problems.append("go-native's matrix has no include rows")
    bad = [row for row in rows if flow_row(row).get("shell") != "bash"]
    if bad:
        problems.append(f"go-native's matrix rows without shell: bash: {bad}")
    repeated = [row for row in rows if len(set(row_keys(row))) != len(row_keys(row))]
    if repeated:
        problems.append(f"go-native's matrix rows that repeat a key: {repeated}")
    nested = [row for row in rows if ROW_NESTING.search(row_inner(row))]
    if nested:
        problems.append(f"go-native's matrix rows holding a [, {{ or quote inside the braces: {nested}")
    return problems


def check_race_make_race(all_jobs: dict[str, list[str]]) -> list[str]:
    """CC7: the race job has exactly one step named Race, and its run is exactly `make race`, inline."""

    block = all_jobs.get("race")
    if block is None:
        return ["no race job"]
    problems: list[str] = []
    found = one_step(block, "race", "Race", problems)
    if found is None:
        return problems
    race_run = step_attr(found[1], "run")
    if (step_inline(found[1], "run"), race_run) != ("make race", "make race"):
        problems.append(f"the Race step runs {race_run!r}, want exactly make race, inline")
    return problems


# CC8: the go job's Lint step body, line for line under run_block(). The third place a golangci-lint bump must change,
# beside ci.yml's Lint step and the Makefile's lint hint: a bump that misses it fails lint-three-goos.
LINT_BODY = [
    "set -euo pipefail",
    "go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0",
    "GOLANGCI_LINT=\"$(go env GOPATH)/bin/golangci-lint\" make lint",
    "# Every release target, so files built only for Windows or macOS are linted too (0029).",
    "GOOS=windows CGO_ENABLED=0 GOLANGCI_LINT=\"$(go env GOPATH)/bin/golangci-lint\" make lint",
    "GOOS=darwin CGO_ENABLED=0 GOLANGCI_LINT=\"$(go env GOPATH)/bin/golangci-lint\" make lint",
]


def first_difference(got: list[str], want: list[str]) -> str:
    index = next((n for n, (a, b) in enumerate(zip(got, want)) if a != b), min(len(got), len(want)))
    shown = got[index] if index < len(got) else "<end of block>"
    wanted = want[index] if index < len(want) else "<end of block>"
    return f"its line {index + 1}: {shown!r}, want {wanted!r}"


def check_lint_three_goos(all_jobs: dict[str, list[str]]) -> list[str]:
    block = all_jobs.get("go")
    if block is None:
        return ["no go job"]
    problems: list[str] = []
    found = one_step(block, "go", "Lint", problems)
    if found is None:
        return problems
    lint_body = run_block(found[1])
    if lint_body is None:
        problems.append("the Lint step has no literal `run: |` block")
    elif lint_body != LINT_BODY:
        problems.append(f"the Lint step's run block differs at {first_difference(lint_body, LINT_BODY)}")
    return problems


# CC9 and CC17 to CC20: the layout the reader reads. Block-scalar bodies (`run: |`, `if: >-`) are opaque.
LIST_ITEM = re.compile(r"^-(?:\s|$)")
KEY_HEAD = re.compile(r"""^(["']?)([A-Za-z0-9_-]+)\1:(?:\s|$)""")
JOB_FIRST_KEY = re.compile(r"""^    (?:"[^"]*"|'[^']*'|[A-Za-z0-9_-]+):(?:\s|$)""")
STEP_FIRST_LINE = re.compile(r"""^      - (?:"[^"]*"|'[^']*'|[A-Za-z0-9_-]+):(?:\s|$)""")
QUOTED_KEY = re.compile(r"""^["'][^:]*:""")
ONE_LINE_ROW = re.compile(r"^- \{[^{}]*\}$")
# An anchor or alias name is any run of characters but whitespace and , [ ] { } (pass 2), and a node tag may come
# before it (`!!str &v`).
ANCHOR_NAME = r"[^\s,\[\]{}]+"
NODE_TAG = r"(?:!\S*\s+)?"
ANCHOR_OR_ALIAS = re.compile(r"(?:^-\s+|^|:\s+|[\[{,]\s*)" + NODE_TAG + r"[&*]" + ANCHOR_NAME)
LAYOUT_KEYS = ("steps", "if", "continue-on-error", "defaults", "needs")
KEY_COLUMN = re.compile(r"^ *(?:- +)?")
# Pass 2: a key line at column 0 is a bare key and a colon; at a job's four spaces or a step's eight, a key (quoted
# keys are CC19's to FAIL) and a colon. `key :`, `key<TAB>:`, `? key` / `: value` and `!!str key:` are the same key
# to YAML and invisible to the readers, so they FAIL here.
TOP_KEY_LINE = re.compile(r"^[A-Za-z0-9_-]+:(?:\s|$)")
KEY_LINE = re.compile(r"""^(?:"[^"]*"|'[^']*'|[A-Za-z0-9_-]+):(?:\s|$)""")
KEY_INDENTS = (4, 8)


def structural(block: list[str]) -> list[str]:
    """The job's lines a YAML reader parses as structure: the body of a block scalar is dropped, and so are blank and
    comment lines."""

    out: list[str] = []
    body_past: int | None = None
    for line in block:
        if not line.strip():
            continue
        if body_past is not None and indent_of(line) > body_past:
            continue
        body_past = None
        if line.lstrip().startswith("#"):
            continue
        out.append(line)
        value = line.split(":", 1)[1].split(" #", 1)[0].strip() if ":" in line else ""
        if BLOCK_INDICATOR.match(value):
            body_past = KEY_COLUMN.match(line).end()
    return out


def misplaced_job_keys(lines: list[str]) -> list[str]:
    """CC17: the job's first line when it is not a key four spaces in, and every steps:, if:, continue-on-error:,
    defaults: or needs: key outside the steps at another indent."""

    out = [] if lines and JOB_FIRST_KEY.match(lines[0]) else [lines[0].strip() if lines else "<no keys>"]
    region = None
    for line in lines:
        key = KEY_HEAD.match(line.strip())
        if indent_of(line) == 4 and key:
            region = key.group(2)
        elif key and key.group(2) in LAYOUT_KEYS and region != "steps":
            out.append(line.strip())
    return out


def layout_problems(job: str, block: list[str]) -> list[str]:
    lines = structural(block)
    problems: list[str] = []
    off_indent = misplaced_job_keys(lines)
    if off_indent:
        problems.append(f"{job}: job keys not four spaces in: {off_indent}")
    region = sub = None
    step_indent: int | None = None
    for line in lines:
        indent = indent_of(line)
        text = line.strip()
        item = bool(LIST_ITEM.match(text))
        head = text[1:].lstrip() if item else text
        key = KEY_HEAD.match(head)
        if indent < 4:
            problems.append(f"{job}: a line {indent} spaces in under jobs: that is not a bare job key: {text!r}")
        elif indent in KEY_INDENTS and not item and not KEY_LINE.match(text):
            problems.append(f"{job}: a key line {indent} spaces in that is not a key and a colon: {text!r}")
        if indent == 4 and not item and key:
            region, sub, step_indent = key.group(2), None, None
        elif indent == 8 and not item and key and region == "strategy":
            sub = key.group(2)
        if item and region == "steps":
            step_indent = indent
        # Pass 3 (the PLAN's D14): steps() reads only six-space items, so the steps: key holds nothing on its own line,
        # and every other line of the steps region belongs to a step: after a step's first line and two or more spaces
        # past its dash, eight or more for a step six spaces in. A step at any other indent FAILs the item test.
        if indent == 4 and not item and key and region == "steps" and head[key.end():].strip():
            problems.append(f"{job}: a steps: key with an inline value: {text!r}")
        if region == "steps" and indent > 4 and not item and (step_indent is None or indent < step_indent + 2):
            problems.append(f"{job}: a line in the steps region that is not a step or a line of one: {text!r}")
        if item and indent != 6 and not (indent == 10 and region == "strategy" and sub == "include"):
            problems.append(f"{job}: a list item {indent} spaces in: {text!r}")
        if item and indent == 6 and head.startswith("{"):
            problems.append(f"{job}: a step written as a flow mapping: {text!r}")
        if ANCHOR_OR_ALIAS.search(text):
            problems.append(f"{job}: a YAML anchor or alias: {text!r}")
        if item and indent == 6 and region == "steps" and text != "-" and not STEP_FIRST_LINE.match(line):
            problems.append(f"{job}: a step line that is not six spaces, a dash, one space and a key: {text!r}")
        if item and indent == 6 and text == "-":
            problems.append(f"{job}: a lone dash opens a step")
        if QUOTED_KEY.match(head) and (indent in (4, 8) or (item and indent == 6)):
            problems.append(f"{job}: a quoted key: {text!r}")
        if item and indent == 10 and region == "strategy" and not ONE_LINE_ROW.match(text):
            problems.append(f"{job}: a matrix row that is not a one-line {{ ... }}: {text!r}")
    return problems


def top_level_problems(text: str) -> list[str]:
    """Pass 2: every line at column 0 but a comment is a bare key and a colon. No block-scalar body reaches column 0,
    since a body is indented past its key."""

    return [f"top level: a key line that is not a bare key and a colon: {line!r}" for line in text.splitlines()
            if line[:1].strip() and not line.startswith("#") and not TOP_KEY_LINE.match(line)]


def check_layout(text: str) -> list[str]:
    """CC9, CC17 to CC20: FAIL on a layout the line reader cannot see, so that it reads only the layout it checks."""

    return top_level_problems(text) + [problem for job, block in jobs(text).items()
                                       for problem in layout_problems(job, block)]


CASES: dict[str, Check] = {
    "release-read-only": check_release_read_only,
    "smoke-no-secrets": check_smoke_no_secrets,
    "smoke-no-live": check_smoke_no_live,
    "publish-tag-only": check_publish_tag_only,
    "smoke-tag-only": check_smoke_tag_only,
    "release-needs-smoke": needs_check("release", {"smoke"}),
    "release-tag-needs-smoke": needs_check("release", {"go", "go-native", "smoke", "race"}, RELEASE_IF),
    "installer-needs-release": needs_check("installer-check", {"release"}, INSTALLER_IF),
    "publish-needs-release": needs_check("publish", {"release", "installer-check"}, PUBLISH_IF),
    "vulncheck-pinned": check_vulncheck_pinned,
    "setup-python-pinned": check_setup_python_pinned,
    "rehearsal-version-output": check_rehearsal_version_output,
    "build-kind-release": check_build_kind_release,
    "fleet-gofmt": check_fleet_gofmt,
    "fleet-tidy": check_fleet_tidy,
    "fleet-vet-test": check_fleet_vet_test,
    "fleet-native": check_fleet_native,
    "fleet-consumer-smoke": check_fleet_consumer_smoke,
    "fleet-boundary-step": check_fleet_boundary_step,
    "test-fault-scan-step": check_test_fault_scan_step,
    "fleet-vulncheck": check_fleet_vulncheck,
    "fleet-gowork-off": check_fleet_gowork_off,
    "no-continue-on-error": check_no_continue_on_error,
    "step-if-pinned": check_step_if_pinned,
    "job-if-pinned": check_job_if_pinned,
    "step-shell-pinned": check_step_shell_pinned,
    "race-make-race": check_race_make_race,
    "lint-three-goos": check_lint_three_goos,
}

# Cases that read the workflow's text outside jobs:.
TEXT_CASES: dict[str, Callable[[str], list[str]]] = {
    "tags-v-only": check_tags_v_only,
    "dispatch-trigger": check_dispatch_trigger,
    "defaults-pinned": check_defaults_pinned,
    "layout": check_layout,
}


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--workflow", type=Path, default=WORKFLOW)
    args = parser.parse_args(argv)
    try:
        text = args.workflow.read_text(encoding="utf-8")
    except OSError as exc:
        print(f"FAIL workflow: cannot read {args.workflow}: {exc}")
        return 2
    all_jobs = jobs(text)
    if not all_jobs:
        print(f"FAIL workflow: no jobs in {args.workflow}")
        return 2
    failed = False
    results = [(name, check(all_jobs)) for name, check in CASES.items()]
    results += [(name, check(text)) for name, check in TEXT_CASES.items()]
    for name, problems in results:
        if problems:
            print(f"FAIL {name}: {'; '.join(problems)}")
            failed = True
        else:
            print(f"ok {name}")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
