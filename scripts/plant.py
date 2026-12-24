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

Optional keys for a command case (docs/decisions/0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md,
section 14, row G22). A case that uses none of them is loaded, planted and judged exactly as above.

  "expect": {"exit": "nonzero" | "any", "line": "<regular expression>"}
      For a command that prints no `FAIL <test>` line (gofmt -l, golangci-lint): the plant is caught when an output
      line matches the expression (re.search) and, unless exit is "any", the command exited non-zero. "test" is then
      a label for the case's lines.
  "edits": []
      A plant with no edit: the plant is the command's own arguments.
  {"file": "<path>", "create": true, "content": "<text>"}
      An edit that writes a new file. The file must not exist in the scratch copy; it is removed after the case.
  "cwd": "<directory>"
      Run the command in this directory of the scratch copy (relative, inside it).
  "env": {"NAME": "value", ...}
      Extra environment variables for the command, over the harness's own environment.

Optional key for any case (docs/decisions/0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md,
Phase P1 pass 2, owner ruling 2026-12-20): "goos": "windows" or ["linux", "darwin"]. A case whose goos does not
include the running GOOS (linux, darwin or windows; --goos overrides it) prints `SKIP <name> (goos)`, is not run and
is not counted as caught. A case without goos runs everywhere. No single host need run every case: each run prints
a `GOOS <name>` header, and the union of several hosts' runs is checked afterwards.

Case names are unique within a case file; a repeated name makes the file unusable (exit 2). The P1 code review of
0044 (Phase P1 pass 3, 2026-12-20) found that --union matches results by name, so a repeated name would let one
case's CAUGHT stand for another's.

    python3 scripts/plant.py CASES --union LOG [LOG ...]

--union takes the captured output of one run per host and exits 0 only when every case was CAUGHT, in at least one log
whose GOOS header is among the case's goos (any log, for a case without goos). A case no such log caught prints
`FAIL union <name>: ...` and the run goes on; exit 1 on any, 2 for an unusable case file or log. A CAUGHT line in a
log of a host the case excludes does not count.
"""

from __future__ import annotations

import argparse
import dataclasses
import json
import os
import re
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


EXPECT_EXITS = ("nonzero", "any")
COMMAND_ONLY_KEYS = ("expect", "cwd", "env")
KNOWN_GOOS = ("linux", "darwin", "windows")
GOOS_BY_PLATFORM = {"linux": "linux", "darwin": "darwin", "win32": "windows"}


@dataclass(frozen=True)
class Edit:
    file: str
    anchor: str
    replacement: str
    # A new-file edit (G22): replacement holds the new file's content, and anchor is empty.
    create: bool = False


@dataclass(frozen=True)
class Expect:
    """G22: judge a command by an output line rather than by a `FAIL <test>` line."""

    exit: str
    line: re.Pattern[str]


@dataclass(frozen=True)
class Case:
    name: str
    edits: tuple[Edit, ...]
    test: str
    package: str
    command: tuple[str, ...] = ()
    expect: Expect | None = None
    cwd: str = ""
    env: tuple[tuple[str, str], ...] = ()
    goos: tuple[str, ...] = ()


class CaseFileError(Exception):
    """The case file cannot be read or holds an invalid case."""


def load_edit(i: int, raw: object) -> Edit:
    if not isinstance(raw, dict):
        raise CaseFileError(f"case {i} has an edit that is not an object")
    if raw.get("create") is not None:
        if raw["create"] is not True:
            raise CaseFileError(f"case {i} has a create that is not true")
        if not isinstance(raw.get("file"), str) or not raw["file"]:
            raise CaseFileError(f"case {i} has a new-file edit that lacks file")
        if not isinstance(raw.get("content"), str):
            raise CaseFileError(f"case {i} has a new-file edit without content")
        if "anchor" in raw or "replacement" in raw:
            raise CaseFileError(f"case {i} has a new-file edit with an anchor or a replacement")
        return Edit(raw["file"], "", raw["content"], create=True)
    missing = [k for k in EDIT_KEYS if not isinstance(raw.get(k), str) or (k != "replacement" and not raw[k])]
    if missing:
        raise CaseFileError(f"case {i} has an edit that lacks {', '.join(missing)}")
    return Edit(raw["file"], raw["anchor"], raw["replacement"])


def load_expect(i: int, raw: object) -> Expect:
    if not isinstance(raw, dict) or set(raw) != {"exit", "line"}:
        raise CaseFileError(f"case {i} has an expect that is not an object of exit and line")
    if raw["exit"] not in EXPECT_EXITS:
        raise CaseFileError(f"case {i} has an expect exit that is not one of {', '.join(EXPECT_EXITS)}")
    if not isinstance(raw["line"], str) or not raw["line"]:
        raise CaseFileError(f"case {i} has an expect line that is not a non-empty string")
    try:
        pattern = re.compile(raw["line"])
    except re.error as exc:
        raise CaseFileError(f"case {i} has an expect line that is not a regular expression: {exc}") from exc
    return Expect(raw["exit"], pattern)


def load_cwd(i: int, raw: object) -> str:
    if not isinstance(raw, str) or not raw:
        raise CaseFileError(f"case {i} has a cwd that is not a non-empty string")
    path = Path(raw)
    if path.is_absolute() or ".." in path.parts or raw.startswith(("/", "\\")):
        raise CaseFileError(f"case {i} has a cwd outside the copy: {raw}")
    return path.as_posix()


def load_env(i: int, raw: object) -> tuple[tuple[str, str], ...]:
    if not isinstance(raw, dict) or not all(isinstance(k, str) and k and isinstance(v, str) for k, v in raw.items()):
        raise CaseFileError(f"case {i} has an env that is not an object of strings")
    return tuple(sorted(raw.items()))


def load_goos(i: int, raw: object) -> tuple[str, ...]:
    names = [raw] if isinstance(raw, str) else raw
    if not isinstance(names, list) or not names or not all(isinstance(n, str) for n in names):
        raise CaseFileError(f"case {i} has a goos that is not a string or a non-empty list of strings")
    unknown = [n for n in names if n not in KNOWN_GOOS]
    if unknown:
        raise CaseFileError(f"case {i} has a goos that is not one of {', '.join(KNOWN_GOOS)}: {', '.join(unknown)}")
    return tuple(dict.fromkeys(names))


def load_case(i: int, entry: object) -> Case:
    case = load_case_body(i, entry)
    assert isinstance(entry, dict)
    if "goos" in entry:
        case = dataclasses.replace(case, goos=load_goos(i, entry["goos"]))
    return case


def load_case_body(i: int, entry: object) -> Case:
    if not isinstance(entry, dict):
        raise CaseFileError(f"case {i} is not an object")
    for key in ("name", "test"):
        if not isinstance(entry.get(key), str) or not entry[key]:
            raise CaseFileError(f"case {i} lacks {key}")
    raw_command = entry.get("command")
    raw_edits = entry["edits"] if "edits" in entry else [entry]
    if not isinstance(raw_edits, list):
        raise CaseFileError(f"case {i} has no edits")
    if not raw_edits and raw_command is None:
        # A plant with no edit (G22) is a command's own arguments; a Go test with no edit plants nothing.
        raise CaseFileError(f"case {i} has no edits and no command")
    edits = tuple(load_edit(i, e) for e in raw_edits)
    if raw_command is None:
        for key in COMMAND_ONLY_KEYS:
            if key in entry:
                raise CaseFileError(f"case {i} names {key} without a command")
        package = entry.get("package") or "./" + Path(edits[0].file).parent.as_posix()
        return Case(entry["name"], edits, entry["test"], package)
    if not isinstance(raw_command, list) or not raw_command or not all(isinstance(a, str) and a for a in raw_command):
        raise CaseFileError(f"case {i} has a command that is not a list of strings")
    if "package" in entry:
        raise CaseFileError(f"case {i} names both a command and a package")
    expect = load_expect(i, entry["expect"]) if "expect" in entry else None
    cwd = load_cwd(i, entry["cwd"]) if "cwd" in entry else ""
    env = load_env(i, entry["env"]) if "env" in entry else ()
    return Case(entry["name"], edits, entry["test"], "", tuple(raw_command), expect, cwd, env)


def load_cases(path: Path) -> list[Case]:
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        raise CaseFileError(f"cannot read {path}: {exc}") from exc
    raw = data.get("cases") if isinstance(data, dict) else None
    if not isinstance(raw, list) or not raw:
        raise CaseFileError(f"{path} has no list of cases")
    cases = [load_case(i, entry) for i, entry in enumerate(raw, start=1)]
    seen: dict[str, int] = {}
    for i, case in enumerate(cases, start=1):
        if case.name in seen:
            # A result line names its case, so --union could not tell two cases of one name apart.
            raise CaseFileError(f"case {i} repeats the name of case {seen[case.name]}: {case.name}")
        seen[case.name] = i
    return cases


def copy_tree(repo: Path, scratch: Path) -> Path:
    """Copy repo into a new directory under scratch, so runs never share one."""
    dest = Path(tempfile.mkdtemp(prefix="plant-", dir=scratch)) / "tree"
    shutil.copytree(repo, dest, ignore=IGNORED, symlinks=True)
    return dest


def command_dir(tree: Path, case: Case) -> Path | None:
    """The directory the case runs in: the scratch copy, or its cwd inside it; None when that is not a directory there."""

    if not case.cwd:
        return tree
    where = tree / case.cwd
    if not where.resolve().is_relative_to(tree.resolve()) or not where.is_dir():
        return None
    return where


def run_test(tree: Path, case: Case, repo: Path, cwd: Path) -> subprocess.CompletedProcess[str]:
    env = None
    if case.command:
        names = {"{python}": sys.executable, "{repo}": str(repo.resolve())}
        argv = [names.get(arg, arg) for arg in case.command]
        if case.env:
            env = {**os.environ, **dict(case.env)}
    else:
        argv = ["go", "test", case.package, "-run", f"^{case.test}$", "-count=1", "-v"]
    # UTF-8 with replacement, never the host code page: a byte it cannot map must not crash the run (0060-MADR).
    return subprocess.run(argv, cwd=cwd, env=env, capture_output=True, text=True, encoding="utf-8",
                          errors="replace", check=False, timeout=TEST_TIMEOUT_SECONDS)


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


def judge_expect(case: Case, expect: Expect, result: subprocess.CompletedProcess[str]) -> tuple[bool, str]:
    """G22: caught on an output line matching expect.line, with a non-zero exit unless expect.exit is "any"."""

    output = result.stdout + result.stderr
    if expect.exit == "nonzero" and result.returncode == 0:
        return False, f"{case.test} exited 0 with the plant in place: {output[-TAIL_CHARS:]}"
    for line in output.splitlines():
        if expect.line.search(line):
            return True, line.strip()[:TAIL_CHARS]
    return False, (f"the command exited {result.returncode} without a line matching {expect.line.pattern!r}: "
                   f"{output[-TAIL_CHARS:]}")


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


def plant(tree: Path, edits: tuple[Edit, ...], originals: dict[Path, bytes], created: list[Path]) -> str | None:
    """Apply edits in order inside tree, recording each file's original bytes
    in originals before its first change, and each new file in created.
    Returns why it could not, or None."""
    for edit in edits:
        target = tree / edit.file
        if not target.resolve().is_relative_to(tree.resolve()):
            return f"{edit.file} is outside the scratch copy; the harness plants only there"
        if edit.create:
            if target.exists() or target.is_symlink():
                return f"{edit.file} already exists; a new-file edit creates a file"
            if not target.parent.is_dir():
                return f"{edit.file}'s directory is not in the scratch copy"
            created.append(target)
            target.write_bytes(edit.replacement.encode("utf-8"))
            continue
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
    created: list[Path] = []
    try:
        problem = plant(tree, case.edits, originals, created)
        if problem:
            print(f"FAIL {case.name}: {problem}")
            return False
        cwd = command_dir(tree, case)
        if cwd is None:
            print(f"FAIL {case.name}: the cwd {case.cwd} is not a directory of the scratch copy")
            return False
        try:
            result = run_test(tree, case, repo, cwd)
        except subprocess.TimeoutExpired:
            print(f"FAIL {case.name}: {case.test} ran past {TEST_TIMEOUT_SECONDS}s")
            return False
    finally:
        for target, raw in originals.items():
            target.write_bytes(raw)
        for target in reversed(created):
            target.unlink(missing_ok=True)
    if case.expect is not None:
        caught, detail = judge_expect(case, case.expect, result)
    else:
        caught, detail = judge_command(case, result) if case.command else judge(case, result)
    print(f"{'CAUGHT' if caught else 'FAIL'} {case.name}: {detail}")
    return caught


def outside(scratch: Path, repo: Path) -> bool:
    return not scratch.resolve().is_relative_to(repo.resolve())


def running_goos() -> str:
    return GOOS_BY_PLATFORM.get(sys.platform, sys.platform)


def runs_on(case: Case, goos: str) -> bool:
    return not case.goos or goos in case.goos


def read_log(path: Path) -> tuple[str, set[str]]:
    """A run's GOOS header and the lines naming each CAUGHT case, from its captured output."""
    try:
        lines = path.read_text(encoding="utf-8", errors="replace").splitlines()
    except OSError as exc:
        raise CaseFileError(f"cannot read log {path}: {exc}") from exc
    goos = next((line.split(maxsplit=1)[1].strip() for line in lines if line.startswith("GOOS ")), "")
    if goos not in KNOWN_GOOS:
        raise CaseFileError(f"log {path} has no `GOOS <name>` header naming one of {', '.join(KNOWN_GOOS)}")
    return goos, {line.removeprefix("CAUGHT ") for line in lines if line.startswith("CAUGHT ")}


def union(cases: list[Case], logs: list[Path]) -> int:
    """Every case CAUGHT in at least one log of a host its goos includes."""
    runs = [read_log(path) for path in logs]
    results = []
    for case in cases:
        prefix = f"{case.name}: "
        hosts = [goos for goos, caught in runs if runs_on(case, goos) and any(c.startswith(prefix) for c in caught)]
        if hosts:
            print(f"CAUGHT {case.name}: on {', '.join(hosts)}")
        else:
            want = "/".join(case.goos) if case.goos else "any host"
            print(f"FAIL union {case.name}: not CAUGHT in any log of {want} (logs: {', '.join(g for g, _ in runs)})")
        results.append(bool(hosts))
    print(f"{sum(results)}/{len(results)} plants caught across {len(runs)} logs")
    return 0 if all(results) else 1


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("cases", type=Path, help="JSON case file")
    parser.add_argument("--repo", type=Path, default=Path("."), help="tree to copy (default: .)")
    parser.add_argument("--scratch", type=Path, help="scratch directory outside the tree (default: the system temp dir)")
    parser.add_argument("--goos", choices=KNOWN_GOOS, default=running_goos(),
                        help="the GOOS that selects cases by their goos key (default: this host's)")
    parser.add_argument("--union", nargs="+", type=Path, metavar="LOG",
                        help="check the captured output of runs on several hosts instead of running anything")
    args = parser.parse_args(argv)
    for stream in (sys.stdout, sys.stderr):  # the report holds decoded test output; no code page may reject it
        reconfigure = getattr(stream, "reconfigure", None)
        if reconfigure is not None:
            reconfigure(encoding="utf-8", errors="replace")

    try:
        cases = load_cases(args.cases)
        if args.union:
            return union(cases, args.union)
    except CaseFileError as exc:
        print(f"FAIL case file: {exc}")
        return 2
    scratch = args.scratch or Path(tempfile.gettempdir())
    if not outside(scratch, args.repo):
        print(f"FAIL scratch: {scratch} is inside {args.repo}; the source tree is never written")
        return 2
    scratch.mkdir(parents=True, exist_ok=True)
    tree = copy_tree(args.repo, scratch)
    print(f"GOOS {args.goos}")
    results = []
    skipped = 0
    try:
        for case in cases:
            if runs_on(case, args.goos):
                results.append(run_case(tree, case, args.repo))
            else:
                print(f"SKIP {case.name} (goos)")
                skipped += 1
    finally:
        shutil.rmtree(tree.parent, ignore_errors=True)
    print(f"{sum(results)}/{len(results)} plants caught" + (f", {skipped} skipped (goos)" if skipped else ""))
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
