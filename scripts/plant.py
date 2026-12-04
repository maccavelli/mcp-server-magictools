#!/usr/bin/env python3
"""Plant one break per case in a scratch copy of the tree and confirm a named test fails.

A test is unused until it has been seen to fail on a deliberately broken input
(docs/decisions/0026-PLAN-run-the-windows-service-as-the-logged-in-user.md,
Phase 2 step 10). Each case names one or more edits (a file, an anchor that
must occur exactly once in it, and the text that replaces the anchor) and the
test that must then fail. A case with several edits breaks every path to one
outcome at once, where the code reaches it more than one way. The harness
copies the tree once to a scratch directory outside it, plants each case
there in turn, runs that one test, and restores the files before the next
case. The source tree is never written.

Every case prints one line, CAUGHT or FAIL, and the harness goes on to the
next case after a failure. It exits 1 when any case is not caught, 2 when
the case file cannot be used, and 0 when every case is caught.

Case file (JSON), with a single edit or a list of them:

    {"cases": [{"name": "...", "file": "cmd/x/y.go", "anchor": "...",
                "replacement": "...", "test": "TestName",
                "package": "./cmd/x"},
               {"name": "...", "test": "TestName",
                "edits": [{"file": "...", "anchor": "...", "replacement": "..."},
                          {"file": "...", "anchor": "...", "replacement": "..."}]}]}

"package" is optional; it defaults to the directory of the first edit's file.

A case may name a "command" instead of a Go test: an argument list run from
the scratch copy's root, where "{python}" stands for this interpreter and
"{repo}" for the source tree (for reading what the copy lacks, such as git
history; the source tree is still never written). Its
"test" is then the name of a case in that command's own output, and the plant
is caught when the command exits non-zero and prints a line beginning
"FAIL <test>", compared with runs of whitespace collapsed
(docs/decisions/0027-PLAN-make-the-installers-honour-the-canonical-release-contract.md,
Phases 1 and 2). Such a case takes no "package".

    {"name": "...", "test": "decoy-only",
     "command": ["{python}", "scripts/install_ps1_test.py", "--case", "decoy-only"],
     "file": "scripts/install.ps1", "anchor": "...", "replacement": "..."}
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

EDIT_KEYS = ("file", "anchor", "replacement")
IGNORED = shutil.ignore_patterns(".git", "node_modules", "dist", "__pycache__", ".claude")
TEST_TIMEOUT_SECONDS = 900
TAIL_CHARS = 600


@dataclass(frozen=True)
class Edit:
    file: str
    anchor: str
    replacement: str


@dataclass(frozen=True)
class Case:
    name: str
    edits: tuple[Edit, ...]
    test: str
    package: str
    command: tuple[str, ...] = ()


class CaseFileError(Exception):
    """The case file cannot be read or holds an invalid case."""


def load_edit(i: int, raw: object) -> Edit:
    if not isinstance(raw, dict):
        raise CaseFileError(f"case {i} has an edit that is not an object")
    missing = [k for k in EDIT_KEYS if not isinstance(raw.get(k), str) or (k != "replacement" and not raw[k])]
    if missing:
        raise CaseFileError(f"case {i} has an edit that lacks {', '.join(missing)}")
    return Edit(raw["file"], raw["anchor"], raw["replacement"])


def load_case(i: int, entry: object) -> Case:
    if not isinstance(entry, dict):
        raise CaseFileError(f"case {i} is not an object")
    for key in ("name", "test"):
        if not isinstance(entry.get(key), str) or not entry[key]:
            raise CaseFileError(f"case {i} lacks {key}")
    raw_edits = entry["edits"] if "edits" in entry else [entry]
    if not isinstance(raw_edits, list) or not raw_edits:
        raise CaseFileError(f"case {i} has no edits")
    edits = tuple(load_edit(i, e) for e in raw_edits)
    raw_command = entry.get("command")
    if raw_command is not None:
        if not isinstance(raw_command, list) or not raw_command or not all(isinstance(a, str) and a for a in raw_command):
            raise CaseFileError(f"case {i} has a command that is not a list of strings")
        if "package" in entry:
            raise CaseFileError(f"case {i} names both a command and a package")
        return Case(entry["name"], edits, entry["test"], "", tuple(raw_command))
    package = entry.get("package") or "./" + Path(edits[0].file).parent.as_posix()
    return Case(entry["name"], edits, entry["test"], package)


def load_cases(path: Path) -> list[Case]:
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        raise CaseFileError(f"cannot read {path}: {exc}") from exc
    raw = data.get("cases") if isinstance(data, dict) else None
    if not isinstance(raw, list) or not raw:
        raise CaseFileError(f"{path} has no list of cases")
    return [load_case(i, entry) for i, entry in enumerate(raw, start=1)]


def copy_tree(repo: Path, scratch: Path) -> Path:
    """Copy repo into a new directory under scratch, so runs never share one."""
    dest = Path(tempfile.mkdtemp(prefix="plant-", dir=scratch)) / "tree"
    shutil.copytree(repo, dest, ignore=IGNORED, symlinks=True)
    return dest


def run_test(tree: Path, case: Case, repo: Path) -> subprocess.CompletedProcess[str]:
    if case.command:
        names = {"{python}": sys.executable, "{repo}": str(repo.resolve())}
        argv = [names.get(arg, arg) for arg in case.command]
    else:
        argv = ["go", "test", case.package, "-run", f"^{case.test}$", "-count=1", "-v"]
    return subprocess.run(argv, cwd=tree, capture_output=True, text=True, check=False, timeout=TEST_TIMEOUT_SECONDS)


def judge_command(case: Case, result: subprocess.CompletedProcess[str]) -> tuple[bool, str]:
    output = result.stdout + result.stderr
    if result.returncode == 0:
        return False, f"{case.test} passed with the plant in place"
    want = f"FAIL {' '.join(case.test.split())}"
    for line in output.splitlines():
        # Compare with runs of whitespace collapsed: install_test.sh indents
        # its result lines and pads its sub-check names.
        normalised = " ".join(line.split())
        if normalised.startswith(want):
            return True, normalised[:TAIL_CHARS]
    return False, f"the command exited {result.returncode} without a FAIL {case.test} line: {output[-TAIL_CHARS:]}"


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


def plant(tree: Path, edits: tuple[Edit, ...], originals: dict[Path, bytes]) -> str | None:
    """Apply edits in order inside tree, recording each file's original bytes
    in originals before its first change. Returns why it could not, or None."""
    for edit in edits:
        target = tree / edit.file
        if not target.resolve().is_relative_to(tree.resolve()):
            return f"{edit.file} is outside the scratch copy; the harness plants only there"
        try:
            raw = target.read_bytes()
            text = raw.decode("utf-8")
        except (OSError, UnicodeDecodeError) as exc:
            return f"cannot read {edit.file}: {exc}"
        count = text.count(edit.anchor)
        if count != 1:
            return f"anchor occurs {count} times in {edit.file}, want 1"
        planted = text.replace(edit.anchor, edit.replacement, 1)
        if planted == text:
            return f"the plant does not change {edit.file}"
        originals.setdefault(target, raw)
        # Bytes, not text: text mode would turn every LF into CRLF on Windows.
        target.write_bytes(planted.encode("utf-8"))
    return None


def run_case(tree: Path, case: Case, repo: Path) -> bool:
    originals: dict[Path, bytes] = {}
    try:
        problem = plant(tree, case.edits, originals)
        if problem:
            print(f"FAIL {case.name}: {problem}")
            return False
        try:
            result = run_test(tree, case, repo)
        except subprocess.TimeoutExpired:
            print(f"FAIL {case.name}: {case.test} ran past {TEST_TIMEOUT_SECONDS}s")
            return False
    finally:
        for target, raw in originals.items():
            target.write_bytes(raw)
    caught, detail = judge_command(case, result) if case.command else judge(case, result)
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
        results = [run_case(tree, case, args.repo) for case in cases]
    finally:
        shutil.rmtree(tree.parent, ignore_errors=True)
    print(f"{sum(results)}/{len(results)} plants caught")
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
