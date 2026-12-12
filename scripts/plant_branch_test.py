#!/usr/bin/env python3
"""Tests for plant_branch.py (0045-MADR P1, I3), over temporary git repositories.

Each case builds a source repository in a temporary directory (one commit, an origin URL that is never contacted) and a
plant case file, runs plant_branch.py against it, and reads the scratch clone it made. Git runs with a temporary global
configuration (an identity and a fixture prepare-commit-msg hook that writes the message), so no real hook or setting
is used and nothing is pushed. Cases: one-branch-per-case, green-at-base, anchor-missing-goes-on, anchor-repeated,
source-untouched, origin-is-source-origin, push-line-names-every-branch, case-selection, workdir-not-empty,
check-mode, hook-writes-message. Each prints `ok <case>` or `FAIL <case>: <why>`; exit 1 on any FAIL.

    python3 scripts/plant_branch_test.py [--case NAME]
"""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
import tempfile
from collections.abc import Callable
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parent
SCRIPT = SCRIPTS / "plant_branch.py"
PREFIX = "throwaway/test"
ORIGIN = "https://example.invalid/owner/repo.git"
HOOK_MESSAGE = "throwaway plant from the fixture hook"


class Env:
    """A source repository, a case file, a git configuration and a work directory path, under one temp root."""

    def __init__(self, root: Path) -> None:
        self.root = root
        self.source = root / "source"
        self.workdir = root / "work"
        self.cases = root / "cases.json"
        hooks = root / "hooks"
        hooks.mkdir()
        hook = hooks / "prepare-commit-msg"
        # Like the global hook, it writes the message only when the commit brings none of its own (no -m).
        hook.write_text(f"#!/bin/sh\nif ! grep -qv -e '^#' -e '^$' \"$1\"; then printf '%s\\n' '{HOOK_MESSAGE}' > \"$1\"; fi\n",
                        encoding="utf-8")
        hook.chmod(0o755)
        gitconfig = root / "gitconfig"
        gitconfig.write_text(
            "[user]\n\tname = Plant Test\n\temail = plant@example.invalid\n"
            f"[core]\n\thooksPath = {hooks}\n[init]\n\tdefaultBranch = main\n[advice]\n\tdetachedHead = false\n",
            encoding="utf-8")
        self.env = dict(os.environ, GIT_CONFIG_GLOBAL=str(gitconfig), GIT_CONFIG_NOSYSTEM="1")
        for key in ("GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE"):
            self.env.pop(key, None)
        self.source.mkdir()
        (self.source / "a.txt").write_text("alpha\nbeta\n", encoding="utf-8")
        (self.source / "dir").mkdir()
        (self.source / "dir" / "b.txt").write_text("one\ntwo\ntwo\n", encoding="utf-8")
        self.git(self.source, "init", "--quiet")
        self.git(self.source, "add", ".")
        self.git(self.source, "commit", "--quiet", "-m", "fixture base")
        self.git(self.source, "remote", "add", "origin", ORIGIN)
        self.base = self.git(self.source, "rev-parse", "HEAD")
        self.write_cases([
            {"name": "case a", "test": "smoke-a", "file": "a.txt", "anchor": "beta\n", "replacement": "BETA\n"},
            {"name": "case b", "test": "smoke-b", "file": "dir/b.txt", "anchor": "one\n", "replacement": "ONE\n"},
        ])

    def git(self, cwd: Path, *args: str) -> str:
        result = subprocess.run(["git", "-C", str(cwd), *args], capture_output=True, text=True, env=self.env,
                                check=False, timeout=60)
        if result.returncode != 0:
            raise RuntimeError(f"git {' '.join(args)}: {result.stderr.strip()}")
        return result.stdout.strip()

    def write_cases(self, cases: list[dict[str, object]]) -> None:
        self.cases.write_text(json.dumps({"cases": cases}), encoding="utf-8")

    def run(self, *args: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run([sys.executable, str(SCRIPT), str(self.cases), "--repo", str(self.source), "--prefix",
                               PREFIX, *args], capture_output=True, text=True, env=self.env, timeout=120, check=False)

    def branches(self) -> list[str]:
        if not (self.workdir / ".git").exists():
            return []
        # The clone's own default branch (main) is git clone's, not the helper's.
        out = self.git(self.workdir, "for-each-ref", "--format=%(refname:short)", "refs/heads/throwaway/")
        return sorted(line for line in out.splitlines() if line)


def expect(result: subprocess.CompletedProcess[str], code: int, *needles: str) -> str | None:
    output = result.stdout + result.stderr
    if result.returncode != code:
        return f"exit {result.returncode}, want {code}: {output[-600:]}"
    for needle in needles:
        if needle not in output:
            return f"{needle!r} not in output: {output[-600:]}"
    return None


A, B = f"{PREFIX}-01-smoke-a", f"{PREFIX}-02-smoke-b"


def case_one_branch_per_case(e: Env) -> str | None:
    problem = expect(e.run("--all", "--workdir", str(e.workdir)), 0, f"ok branch {A}", f"ok branch {B}")
    if problem:
        return problem
    if e.branches() != [A, B]:
        return f"branches {e.branches()}, want {[A, B]}"
    for branch, path, want in ((A, "a.txt", "alpha\nBETA\n"), (B, "dir/b.txt", "ONE\ntwo\ntwo\n")):
        if e.git(e.workdir, "rev-parse", f"{branch}^") != e.base:
            return f"{branch}'s parent is not the base"
        if e.git(e.workdir, "rev-list", "--count", f"{e.base}..{branch}") != "1":
            return f"{branch} holds more than one commit"
        changed = e.git(e.workdir, "diff", "--name-only", e.base, branch).splitlines()
        if changed != [path]:
            return f"{branch} changes {changed}, want [{path!r}]"
        got = e.git(e.workdir, "show", f"{branch}:{path}") + "\n"
        if got != want:
            return f"{branch}:{path} is {got!r}, want {want!r}"
    return None


def case_green_at_base(e: Env) -> str | None:
    problem = expect(e.run("--green", "--workdir", str(e.workdir)), 0, f"ok branch {PREFIX}-green")
    if problem:
        return problem
    if e.branches() != [f"{PREFIX}-green"]:
        return f"branches {e.branches()}, want only the green one"
    if e.git(e.workdir, "rev-parse", f"{PREFIX}-green") != e.base:
        return "the green branch is not the base itself"
    return None


def case_anchor_missing_goes_on(e: Env) -> str | None:
    e.write_cases([
        {"name": "case a", "test": "smoke-a", "file": "a.txt", "anchor": "gamma\n", "replacement": "GAMMA\n"},
        {"name": "case b", "test": "smoke-b", "file": "dir/b.txt", "anchor": "one\n", "replacement": "ONE\n"},
    ])
    problem = expect(e.run("--all", "--workdir", str(e.workdir)), 1, "FAIL case a: anchor occurs 0 times",
                     f"ok branch {B}")
    if problem:
        return problem
    return None if e.branches() == [B] else f"branches {e.branches()}, want only {B}"


def case_anchor_repeated(e: Env) -> str | None:
    e.write_cases([
        {"name": "case b", "test": "smoke-b", "file": "dir/b.txt", "anchor": "two\n", "replacement": "TWO\n"},
    ])
    problem = expect(e.run("--all", "--workdir", str(e.workdir)), 1, "FAIL case b: anchor occurs 2 times")
    if problem:
        return problem
    return None if e.branches() == [] else f"branches {e.branches()}, want none"


def case_source_untouched(e: Env) -> str | None:
    before = (e.git(e.source, "rev-parse", "HEAD"), e.git(e.source, "status", "--porcelain"),
              e.git(e.source, "for-each-ref", "--format=%(refname)"), (e.source / "a.txt").read_bytes())
    problem = expect(e.run("--all", "--green", "--workdir", str(e.workdir)), 0)
    if problem:
        return problem
    after = (e.git(e.source, "rev-parse", "HEAD"), e.git(e.source, "status", "--porcelain"),
             e.git(e.source, "for-each-ref", "--format=%(refname)"), (e.source / "a.txt").read_bytes())
    return None if before == after else f"the source repository changed: {before} -> {after}"


def case_origin_is_source_origin(e: Env) -> str | None:
    problem = expect(e.run("--all", "--workdir", str(e.workdir)), 0)
    if problem:
        return problem
    got = e.git(e.workdir, "remote", "get-url", "origin")
    return None if got == ORIGIN else f"the clone's origin is {got!r}, want {ORIGIN!r}"


def case_push_line_names_every_branch(e: Env) -> str | None:
    result = e.run("--all", "--green", "--workdir", str(e.workdir))
    problem = expect(result, 0)
    if problem:
        return problem
    made = [A, B, f"{PREFIX}-green"]
    push = f"git -C {e.workdir} push origin {' '.join(made)}"
    delete = f"git -C {e.workdir} push origin --delete {' '.join(made)}"
    lines = result.stdout.splitlines()
    if push not in lines:
        return f"no line {push!r} in {lines}"
    if delete not in lines:
        return f"no line {delete!r} in {lines}"
    return None


def case_case_selection(e: Env) -> str | None:
    problem = expect(e.run("--case", "2", "--workdir", str(e.workdir)), 0, f"ok branch {B}")
    if problem:
        return problem
    return None if e.branches() == [B] else f"branches {e.branches()}, want only {B}"


def case_workdir_not_empty(e: Env) -> str | None:
    e.workdir.mkdir()
    (e.workdir / "keep.txt").write_text("not yours\n", encoding="utf-8")
    problem = expect(e.run("--all", "--workdir", str(e.workdir)), 2, "FAIL workdir")
    if problem:
        return problem
    left = sorted(p.name for p in e.workdir.iterdir())
    return None if left == ["keep.txt"] else f"the work directory now holds {left}"


def case_check_mode(e: Env) -> str | None:
    (e.source / "a.txt").write_text("alpha\nbeta\nuncommitted\n", encoding="utf-8")
    e.write_cases([
        {"name": "case a", "test": "smoke-a", "file": "a.txt", "anchor": "uncommitted\n", "replacement": "X\n"},
    ])
    problem = expect(e.run("--check"), 0, "ok anchor 01: case a")
    if problem:
        return f"anchor in the working tree: {problem}"
    if e.workdir.exists():
        return "--check made a work directory"
    e.write_cases([
        {"name": "case a", "test": "smoke-a", "file": "a.txt", "anchor": "absent\n", "replacement": "X\n"},
    ])
    return expect(e.run("--check"), 1, "FAIL case a: anchor occurs 0 times")


def case_hook_writes_message(e: Env) -> str | None:
    problem = expect(e.run("--case", "1", "--workdir", str(e.workdir)), 0)
    if problem:
        return problem
    message = e.git(e.workdir, "log", "-1", "--format=%s", A)
    return None if message == HOOK_MESSAGE else f"the commit message is {message!r}, want the hook's"


CASES: dict[str, Callable[[Env], str | None]] = {
    "one-branch-per-case": case_one_branch_per_case,
    "green-at-base": case_green_at_base,
    "anchor-missing-goes-on": case_anchor_missing_goes_on,
    "anchor-repeated": case_anchor_repeated,
    "source-untouched": case_source_untouched,
    "origin-is-source-origin": case_origin_is_source_origin,
    "push-line-names-every-branch": case_push_line_names_every_branch,
    "case-selection": case_case_selection,
    "workdir-not-empty": case_workdir_not_empty,
    "check-mode": case_check_mode,
    "hook-writes-message": case_hook_writes_message,
}


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--case", action="append", default=[], help="run only this case")
    args = parser.parse_args(argv)
    if os.name != "posix":
        print("FAIL harness: the fixture hook is a POSIX shell script")
        return 2
    failed = 0
    for name in args.case or list(CASES):
        with tempfile.TemporaryDirectory(prefix="plant-branch-") as directory:
            try:
                problem = CASES[name](Env(Path(directory).resolve()))
            except Exception as exc:  # noqa: BLE001 - every case reports and the run goes on
                problem = f"{type(exc).__name__}: {exc}"
        if problem:
            print(f"FAIL {name}: {problem}")
            failed += 1
        else:
            print(f"ok {name}")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
