#!/usr/bin/env python3
"""Hold .github/workflows/ci.yml to the release contract of 0045-MADR (rows C1 to C8, H4, I2, K1, V2).

A line-oriented reader of the workflow's job blocks: no YAML parser (a new dependency) is needed for the few facts
checked, and a job block is every line from `  <job>:` under `jobs:` to the next job. Cases:

  release-read-only         release has `permissions: contents: read` and no write scope, its checkout sets
                            `persist-credentials: false`, and it references no `secrets.` (C6)
  smoke-no-secrets          the smoke job references no `secrets.` (I2)
  smoke-no-live             no smoke step passes --live-snapshot or --live-endpoint (L20c)
  publish-tag-only          publish's `if:` starts with the v* tag test as a conjunction, with no `||` (C3, T3)
  smoke-tag-only            smoke's `if:` is exactly the tag expression (T1)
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

Each prints `ok <case>` or `FAIL <case>: <why>` and the run goes on; exit 1 on any FAIL, 2 when the file cannot be
read or holds no jobs.

    python3 scripts/ci_contract_check.py [--workflow .github/workflows/ci.yml]
"""

from __future__ import annotations

import argparse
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
    return [] if condition == TAG_IF else [f"smoke's if is {condition!r}, want {TAG_IF!r}"]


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


def check_tags_v_only(text: str) -> list[str]:
    tags = push_tags(text)
    if tags is None:
        return ["on.push has no tags list"]
    return [] if tags == ["v*"] else [f"on.push.tags is {tags}, want exactly ['v*']"]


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
    "fleet-vulncheck": check_fleet_vulncheck,
    "fleet-gowork-off": check_fleet_gowork_off,
}

# Cases that read the workflow's text outside jobs:.
TEXT_CASES: dict[str, Callable[[str], list[str]]] = {
    "tags-v-only": check_tags_v_only,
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
