#!/usr/bin/env python3
"""Plant one break per case in a scratch copy of the tree and confirm a named test fails.

A test is unused until it has been seen to fail on a deliberately broken input
(docs/decisions/0026-PLAN-run-the-windows-service-as-the-logged-in-user.md,
Phase 2 step 10). Each case names a file, an anchor that must occur exactly
once in it, the text that replaces the anchor, and the test that must then
fail. The harness copies the tree once to a scratch directory outside it,
plants each case there in turn, runs that one test, and restores the file
before the next case. The source tree is never written.

Every case prints one line, CAUGHT or FAIL, and the harness goes on to the
next case after a failure. It exits 1 when any case is not caught, 2 when
the case file cannot be used, and 0 when every case is caught.

Case file (JSON):

    {"cases": [{"name": "...", "file": "cmd/x/y.go", "anchor": "...",
                "replacement": "...", "test": "TestName",
                "package": "./cmd/x"}]}

"package" is optional; it defaults to the directory of "file".
"""

from __future__ import annotations

import argparse
import json
import shutil
import subprocess
import sys
import tempfile
from dataclasses import dataclass
from pathlib import Path

REQUIRED_KEYS = ("name", "file", "anchor", "replacement", "test")
IGNORED = shutil.ignore_patterns(".git", "node_modules", "dist", "__pycache__", ".claude")
TEST_TIMEOUT_SECONDS = 900
TAIL_CHARS = 600


@dataclass(frozen=True)
class Case:
    name: str
    file: str
    anchor: str
    replacement: str
    test: str
    package: str


class CaseFileError(Exception):
    """The case file cannot be read or holds an invalid case."""


def load_cases(path: Path) -> list[Case]:
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        raise CaseFileError(f"cannot read {path}: {exc}") from exc
    raw = data.get("cases") if isinstance(data, dict) else None
    if not isinstance(raw, list) or not raw:
        raise CaseFileError(f"{path} has no list of cases")
    cases = []
    for i, entry in enumerate(raw, start=1):
        if not isinstance(entry, dict):
            raise CaseFileError(f"case {i} is not an object")
        missing = [k for k in REQUIRED_KEYS if not isinstance(entry.get(k), str) or (k != "replacement" and not entry[k])]
        if missing:
            raise CaseFileError(f"case {i} lacks {', '.join(missing)}")
        package = entry.get("package") or "./" + str(Path(entry["file"]).parent.as_posix())
        cases.append(Case(entry["name"], entry["file"], entry["anchor"], entry["replacement"], entry["test"], package))
    return cases


def copy_tree(repo: Path, scratch: Path) -> Path:
    """Copy repo into a new directory under scratch, so runs never share one."""
    dest = Path(tempfile.mkdtemp(prefix="plant-", dir=scratch)) / "tree"
    shutil.copytree(repo, dest, ignore=IGNORED, symlinks=True)
    return dest


def run_test(tree: Path, case: Case) -> subprocess.CompletedProcess[str]:
    argv = ["go", "test", case.package, "-run", f"^{case.test}$", "-count=1", "-v"]
    return subprocess.run(argv, cwd=tree, capture_output=True, text=True, check=False, timeout=TEST_TIMEOUT_SECONDS)


def failure_line(output: str) -> str:
    for line in output.splitlines():
        stripped = line.strip()
        if "_test.go:" in stripped:
            return stripped
    return ""


def judge(case: Case, result: subprocess.CompletedProcess[str]) -> tuple[bool, str]:
    output = result.stdout + result.stderr
    if result.returncode == 0:
        if "no tests to run" in output:
            return False, f"{case.test} did not run in {case.package} on this host"
        return False, f"{case.test} passed with the plant in place"
    if f"--- FAIL: {case.test}" not in output:
        return False, f"{case.test} did not report a test failure (build error?): {output[-TAIL_CHARS:]}"
    return True, failure_line(output) or f"--- FAIL: {case.test}"


def run_case(tree: Path, case: Case) -> bool:
    target = tree / case.file
    if not target.resolve().is_relative_to(tree.resolve()):
        print(f"FAIL {case.name}: {case.file} is outside the scratch copy; the harness plants only there")
        return False
    try:
        original = target.read_bytes().decode("utf-8")
    except (OSError, UnicodeDecodeError) as exc:
        print(f"FAIL {case.name}: cannot read {case.file}: {exc}")
        return False
    count = original.count(case.anchor)
    if count != 1:
        print(f"FAIL {case.name}: anchor occurs {count} times in {case.file}, want 1")
        return False
    planted = original.replace(case.anchor, case.replacement, 1)
    if planted == original:
        print(f"FAIL {case.name}: the plant does not change {case.file}")
        return False
    # Bytes, not text: text mode would turn every LF into CRLF on Windows.
    target.write_bytes(planted.encode("utf-8"))
    try:
        result = run_test(tree, case)
    except subprocess.TimeoutExpired:
        print(f"FAIL {case.name}: {case.test} ran past {TEST_TIMEOUT_SECONDS}s")
        return False
    finally:
        target.write_bytes(original.encode("utf-8"))
    caught, detail = judge(case, result)
    print(f"{'CAUGHT' if caught else 'FAIL'} {case.name}: {detail}")
    return caught


def outside(scratch: Path, repo: Path) -> bool:
    return not scratch.resolve().is_relative_to(repo.resolve())


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("cases", type=Path, help="JSON case file")
    parser.add_argument("--repo", type=Path, default=Path("."), help="tree to copy (default: .)")
    parser.add_argument("--scratch", type=Path, help="scratch directory outside the tree (default: the system temp dir)")
    args = parser.parse_args(argv)

    try:
        cases = load_cases(args.cases)
    except CaseFileError as exc:
        print(f"FAIL case file: {exc}")
        return 2
    scratch = args.scratch or Path(tempfile.gettempdir())
    if not outside(scratch, args.repo):
        print(f"FAIL scratch: {scratch} is inside {args.repo}; the source tree is never written")
        return 2
    scratch.mkdir(parents=True, exist_ok=True)
    tree = copy_tree(args.repo, scratch)
    try:
        results = [run_case(tree, case) for case in cases]
    finally:
        shutil.rmtree(tree.parent, ignore_errors=True)
    print(f"{sum(results)}/{len(results)} plants caught")
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
