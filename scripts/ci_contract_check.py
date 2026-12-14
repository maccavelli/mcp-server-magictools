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
    for name, check in CASES.items():
        problems = check(all_jobs)
        if problems:
            print(f"FAIL {name}: {'; '.join(problems)}")
            failed = True
        else:
            print(f"ok {name}")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
