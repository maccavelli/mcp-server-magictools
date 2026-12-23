#!/usr/bin/env python3
"""Tests for fleet_copy_diff_check.py (0048-MADR rows C4, C11, C12): each case on temporary source and copy trees.

The source tree is built from the check's own table: each carried file holds every source text of the table for it,
and the good copy holds the table's copy texts in their place, so the good copy is the scratch move in miniature
(rewrites, C3, C11's moved imports, C12's six fixes, go.sum's two added lines, a new CHANGELOG.md, C7's files left
behind). Each break must print a `FAIL copy-diff` (or `FAIL table`) line naming the file, with exit 1. No test reads
this repository's tree or go-mcp-lib.

With --source and --target, the case real-move also runs the check on a real scratch move (0048-PLAN Phase 1 step 0)
and wants `ok copy-diff`.

Each test prints `ok <name>` or `FAIL <name>: <why>` and the run goes on; exit 1 on any FAIL.

    python3 scripts/fleet_copy_diff_check_test.py [--case NAME ...] [--source DIR --target DIR]
"""

from __future__ import annotations

import argparse
import importlib.util
import os
import subprocess
import sys
import tempfile
from collections.abc import Callable
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parent
CHECK = SCRIPTS / "fleet_copy_diff_check.py"
SEPARATOR = "\n// --\n"
UNCHANGED = "stdio/stdio.go"
UNCHANGED_TEXT = "package stdio\n\n// ExpectedShutdown reports whether err is an expected end of a stdio session.\nfunc ExpectedShutdown() {}\n"
GO_SUM_SOURCE = "golang.org/x/sync v0.20.0 h1:abc=\ngolang.org/x/sync v0.20.0/go.mod h1:def=\n"
GO_SUM_ADDED = (
    "github.com/maccavelli/go-mcp-lib v0.1.0 h1:ghi=\n"
    "github.com/maccavelli/go-mcp-lib v0.1.0/go.mod h1:jkl=\n"
)
DROPPED_FILES = {
    "closure_test.go": "package fleet_test\n",
    "recall/legacy_test.go": "package recall_test\n",
    "recall/testdata/legacyrecall/go.mod.txt": "module example.com/legacy\n",
}


def load_check():
    spec = importlib.util.spec_from_file_location("fleet_copy_diff_check", CHECK)
    if spec is None or spec.loader is None:
        raise RuntimeError(f"cannot load {CHECK}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def table() -> list[tuple[str, str, str, str]]:
    return list(load_check().CHANGES)


def write(root: Path, rel: str, text: str) -> None:
    path = root / rel
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(text.encode("utf-8"))


def file_texts(changes: list[tuple[str, str, str, str]], side: int) -> dict[str, str]:
    """Each tabled file's text: its source texts (side 2) or copy texts (side 3), in table order."""

    parts: dict[str, list[str]] = {}
    for entry in changes:
        parts.setdefault(entry[0], []).append(entry[side])
    return {rel: f"// fixture {rel}\n" + SEPARATOR.join(chunks) for rel, chunks in parts.items()}


def build(work: Path, changes: list[tuple[str, str, str, str]] | None = None) -> tuple[Path, Path]:
    """A source tree (as `git archive ... fleet` extracts: <dir>/fleet/...) and its good copy."""

    changes = changes if changes is not None else table()
    source, target = work / "source" / "fleet", work / "target" / "fleet"
    for rel, text in file_texts(changes, 2).items():
        write(source, rel, text)
    for rel, text in file_texts(changes, 3).items():
        write(target, rel, text)
    for root in (source, target):
        write(root, UNCHANGED, UNCHANGED_TEXT)
    for rel, text in DROPPED_FILES.items():
        write(source, rel, text)
    write(source, "go.sum", GO_SUM_SOURCE)
    write(target, "go.sum", GO_SUM_SOURCE + GO_SUM_ADDED)
    write(target, "CHANGELOG.md", "# Changelog\n")
    return work / "source", target


def run_check(source: Path, target: Path) -> subprocess.CompletedProcess[str]:
    return subprocess.run([sys.executable, str(CHECK), "--source", str(source), "--target", str(target)],
                          capture_output=True, text=True, check=False, timeout=120)


def revert(target: Path, rel: str, new: str, old: str) -> None:
    path = target / rel
    text = path.read_text(encoding="utf-8")
    if text.count(new) != 1:
        raise RuntimeError(f"{rel}: copy text occurs {text.count(new)} times")
    path.write_text(text.replace(new, old, 1), encoding="utf-8")


Test = Callable[[Path], str | None]


def wants(mutate: Callable[[Path, Path], None], case: str, names: str) -> Test:
    """After mutate(source_dir, target), exit 1, a `FAIL <case>` line naming `names`, and every FAIL line naming it
    when case is copy-diff (one break, one place)."""

    def run(work: Path) -> str | None:
        source, target = build(work)
        mutate(source, target)
        done = run_check(source, target)
        fails = [line for line in done.stdout.splitlines() if line.startswith("FAIL ")]
        hits = [line for line in fails if line.startswith(f"FAIL {case}:") and names in line]
        if done.returncode != 1 or not hits:
            return f"exit {done.returncode}, want 1 and a FAIL {case} line naming {names!r}: {done.stdout.strip()!r}"
        if case == "copy-diff" and any(names not in line for line in fails):
            return f"a FAIL line names another place: {fails}"
        return None

    return run


def site_missing(row: str) -> Test:
    """Every table entry of one C12 site restored to the source text in the copy."""

    entries = [entry for entry in table() if entry[1] == row]
    rel = entries[0][0]

    def mutate(_source: Path, target: Path) -> None:
        for _, _, old, new in entries:
            revert(target, rel, new, old)

    return wants(mutate, "copy-diff", f"fleet/{rel}:")


def ok_line_problem(done: subprocess.CompletedProcess[str], source_dir: Path) -> str | None:
    """Exit 0 and exactly one line, `ok copy-diff`, naming the resolved source directory it compared (pass 2 review:
    a plant run must be able to show which source its baseline read)."""

    lines = done.stdout.strip().splitlines()
    want = f"source {source_dir.resolve()}"
    if done.returncode != 0 or len(lines) != 1 or not lines[0].startswith("ok copy-diff") or want not in lines[0]:
        return f"exit {done.returncode}, want 0 and one `ok copy-diff` line naming {want!r}: {done.stdout.strip()!r} " \
               f"{done.stderr.strip()!r}"
    return None


def good(work: Path) -> str | None:
    source, target = build(work)
    return ok_line_problem(run_check(source, target), source / "fleet")


def good_fleet_dir(work: Path) -> str | None:
    """--source given the archive's fleet/ itself, not its parent."""

    source, target = build(work)
    return ok_line_problem(run_check(source / "fleet", target), source / "fleet")


def source_env(set_it: bool) -> Test:
    """With no --source, the source comes from FLEET_COPY_SOURCE; unset, the run prints `FAIL source` (never
    `FAIL copy-diff`, which a plant would read as caught) and exits 2."""

    def run(work: Path) -> str | None:
        source, target = build(work)
        env = {k: v for k, v in os.environ.items() if k != "FLEET_COPY_SOURCE"}
        if set_it:
            env["FLEET_COPY_SOURCE"] = str(source)
        done = subprocess.run([sys.executable, str(CHECK), "--target", str(target)], capture_output=True, text=True,
                              check=False, timeout=120, env=env)
        out = done.stdout.strip()
        if set_it:
            return ok_line_problem(done, source / "fleet")
        if done.returncode == 2 and out.startswith("FAIL source:") and "FAIL copy-diff" not in out:
            return None
        return f"exit {done.returncode}, want 2 and FAIL source only: {out!r}"

    return run


def unrelated_comment(_source: Path, target: Path) -> None:
    revert(target, UNCHANGED, "// ExpectedShutdown reports", "// ExpectedShutdown says")


def fixed_another_way(_source: Path, target: Path) -> None:
    """C12 site 1 fixed some way other than the table's: the unreachable panic replaced by a log call. (It was
    site 4 of fleet/recall, deleted by 0056 D18; the table keeps that row because the check proves the v0.2.0 tag.)"""

    entry = next(e for e in table() if e[1] == "C12 site 1")
    revert(target, entry[0], entry[3], entry[3].replace("panic(err)", "log.Print(err)"))


def import_not_moved(_source: Path, target: Path) -> None:
    entry = next(e for e in table() if e[0] == "stdio/stdio_test.go")
    old_line = entry[2].splitlines(keepends=True)[0]
    new_line = old_line.replace("go-mcp-lib/fleet", "mcp-server-magictools/fleet")
    revert(target, entry[0], entry[3], new_line + entry[3].replace(new_line, "", 1))


def replace_kept(_source: Path, target: Path) -> None:
    entry = next(e for e in table() if e[0] == "go.mod" and e[1] == "C3")
    revert(target, "go.mod", entry[3], entry[3] + "\nreplace github.com/maccavelli/go-mcp-lib => ../\n")


def crlf_file(_source: Path, target: Path) -> None:
    """Pass 2 review: the whole carried file with CRLF line ends, which splitlines() folds into LF."""

    write(target, UNCHANGED, UNCHANGED_TEXT.replace("\n", "\r\n"))


def crlf_one_line(_source: Path, target: Path) -> None:
    lines = UNCHANGED_TEXT.split("\n")
    lines[2] += "\r"
    write(target, UNCHANGED, "\n".join(lines))


def crlf_go_sum(_source: Path, target: Path) -> None:
    write(target, "go.sum", (GO_SUM_SOURCE + GO_SUM_ADDED).replace("\n", "\r\n"))


def source_drifted(source: Path, _target: Path) -> None:
    entry = next(e for e in table() if e[1] == "C12 site 1")
    revert(source / "fleet", entry[0], entry[2], entry[2].replace("BufferOptions{}", "BufferOptions{Size: 1}"))


TESTS: dict[str, Test] = {
    "good-move": good,
    "good-move-fleet-dir": good_fleet_dir,
    "source-from-env": source_env(True),
    "source-env-unset": source_env(False),
    **{f"fix-missing-{row.split()[-1]}": site_missing(row)
       for row in ("C12 site 1", "C12 site 2", "C12 site 3", "C12 site 4", "C12 site 5", "C12 site 6")},
    "unrelated-comment-edit": wants(unrelated_comment, "copy-diff", f"fleet/{UNCHANGED}:3"),
    "site-fixed-another-way": wants(fixed_another_way, "copy-diff", "fleet/diagnostics/buffer.go:"),
    "import-not-moved": wants(import_not_moved, "copy-diff", "fleet/stdio/stdio_test.go:"),
    "replace-kept": wants(replace_kept, "copy-diff", "fleet/go.mod:"),
    "carried-file-missing": wants(lambda s, t: (t / UNCHANGED).unlink(), "copy-diff", f"fleet/{UNCHANGED} is missing"),
    "uncarried-file-extra": wants(lambda s, t: write(t, "stdio/extra.go", "package stdio\n"), "copy-diff",
                                  "fleet/stdio/extra.go is not a carried file"),
    "dropped-file-restored": wants(lambda s, t: write(t, "recall/legacy_test.go", "package recall_test\n"),
                                   "copy-diff", "fleet/recall/legacy_test.go is not a carried file"),
    "go-sum-other-line": wants(lambda s, t: write(t, "go.sum", GO_SUM_SOURCE + GO_SUM_ADDED + "example.com/x v1.0.0 h1:x=\n"),
                               "copy-diff", "fleet/go.sum:5"),
    "go-sum-line-dropped": wants(lambda s, t: write(t, "go.sum", GO_SUM_ADDED), "copy-diff", "fleet/go.sum"),
    "source-not-c9": wants(source_drifted, "table", "diagnostics/buffer.go"),
    "crlf-carried-file": wants(crlf_file, "copy-diff", f"fleet/{UNCHANGED}:"),
    "crlf-one-line": wants(crlf_one_line, "copy-diff", f"fleet/{UNCHANGED}:3"),
    "crlf-go-sum": wants(crlf_go_sum, "copy-diff", "fleet/go.sum:"),
}


def real_move(source: Path, target: Path) -> Test:
    def run(_work: Path) -> str | None:
        done = run_check(source, target)
        resolved = source / "fleet" if (source / "fleet" / "go.mod").is_file() else source
        return ok_line_problem(done, resolved)

    return run


def run_test(name: str, test: Test) -> bool:
    with tempfile.TemporaryDirectory(prefix="fleet-copy-diff-") as scratch:
        try:
            why = test(Path(scratch))
        except (OSError, RuntimeError, StopIteration, subprocess.SubprocessError) as exc:
            why = f"cannot run: {exc}"
    print(f"ok {name}" if why is None else f"FAIL {name}: {why}")
    return why is None


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--case", action="append", help="run only this test (repeatable)")
    parser.add_argument("--source", type=Path, help="with --target: a real archive of the C9 commit's fleet/")
    parser.add_argument("--target", type=Path, help="with --source: a real moved fleet/")
    args = parser.parse_args(argv)
    if not CHECK.is_file():
        print(f"FAIL setup: {CHECK} is absent")
        return 1
    tests = dict(TESTS)
    if args.source and args.target:
        tests["real-move"] = real_move(args.source, args.target)
    unknown = sorted(set(args.case or []) - set(tests))
    if unknown:
        print(f"FAIL setup: unknown case {unknown}")
        return 1
    results = [run_test(name, tests[name]) for name in (args.case or tests)]
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
