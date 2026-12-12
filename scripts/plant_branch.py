#!/usr/bin/env python3
"""Make one throwaway branch per plant case, so that CI shows each case red; the owner pushes them.

docs/decisions/0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md, rows I3 and P1: no agent
runs a built binary of this module on any of the owner's machines, so a smoke is seen failing first in CI. Given a
case file in scripts/plant.py's format, this clones the repository's committed base into a new, empty work directory
(never the repository itself), points the clone's origin at the repository's own origin URL, and makes for each chosen
case the branch <prefix>-NN-<test> (NN the case's 1-based place in the file), holding one commit on the base with
exactly that case's edits. The commit is made with `git commit --no-edit`, so the global prepare-commit-msg hook
writes its message. --green also makes <prefix>-green at the base itself, the unplanted run.

Each case prints `ok branch <name>: <case>` or `FAIL <case>: <why>` and the run goes on; then come the one push
command and the one delete command for every branch made. It never writes the source repository and never pushes.
--check makes no clone and no branch: it reports, per case, whether each anchor occurs exactly once in the
repository's working tree, so a case file can be checked before the build it plants into is committed.

Exit 1 on any FAIL, 2 when the input cannot be used.

    python3 scripts/plant_branch.py scripts/plants/0045-smokes.json --check
    python3 scripts/plant_branch.py scripts/plants/0045-smokes.json --all --green --workdir <new empty directory>
"""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parent
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

import plant  # noqa: E402 - the case format and the edit (anchor once, bytes kept) are plant.py's

DEFAULT_PREFIX = "throwaway/0045"
SLUG = re.compile(r"[^a-z0-9.]+")
GIT_TIMEOUT = 300


class GitError(RuntimeError):
    """A git command failed."""


class UsageError(ValueError):
    """The input cannot be used."""


def git(cwd: Path, *args: str) -> str:
    try:
        result = subprocess.run(["git", "-C", str(cwd), *args], capture_output=True, text=True, check=False,
                                timeout=GIT_TIMEOUT)
    except (OSError, subprocess.TimeoutExpired) as exc:
        raise GitError(f"git {' '.join(args)}: {exc}") from exc
    if result.returncode != 0:
        detail = (result.stderr or result.stdout).strip()[-400:]
        raise GitError(f"git {' '.join(args)} exited {result.returncode}: {detail}")
    return result.stdout.strip()


def branch_name(prefix: str, index: int, test: str) -> str:
    return f"{prefix}-{index:02d}-{SLUG.sub('-', test.lower()).strip('-')}"


def anchor_problems(tree: Path, case: plant.Case) -> list[str]:
    problems = []
    for edit in case.edits:
        try:
            text = (tree / edit.file).read_text(encoding="utf-8")
        except (OSError, UnicodeDecodeError) as exc:
            problems.append(f"cannot read {edit.file}: {exc}")
            continue
        count = text.count(edit.anchor)
        if count != 1:
            problems.append(f"anchor occurs {count} times in {edit.file}, want 1")
    return problems


def check(repo: Path, cases: list[plant.Case], chosen: list[int]) -> bool:
    ok = True
    for index in chosen:
        case = cases[index - 1]
        problems = anchor_problems(repo, case)
        if problems:
            print(f"FAIL {case.name}: {'; '.join(problems)}", flush=True)
            ok = False
        else:
            print(f"ok anchor {index:02d}: {case.name}", flush=True)
    return ok


def prepare_clone(repo: Path, workdir: Path, base: str) -> tuple[str, str]:
    """Clone repo into workdir at base; return the base commit and the origin URL."""

    base_sha = git(repo, "rev-parse", "--verify", "--quiet", f"{base}^{{commit}}")
    origin = git(repo, "remote", "get-url", "origin")
    git(workdir.parent, "clone", "--quiet", "--no-checkout", str(repo.resolve()), str(workdir))
    git(workdir, "remote", "set-url", "origin", origin)
    git(workdir, "switch", "--quiet", "--detach", base_sha)
    return base_sha, origin


def make_branch(clone: Path, base_sha: str, name: str, case: plant.Case) -> str | None:
    """One commit on base_sha holding exactly the case's edits, on branch name; why it could not, or None."""

    originals: dict[Path, bytes] = {}
    problem = plant.plant(clone, case.edits, originals)
    if problem:
        for target, raw in originals.items():
            target.write_bytes(raw)
        return problem
    try:
        git(clone, "switch", "--quiet", "--create", name)
        git(clone, "add", "--", *sorted({edit.file for edit in case.edits}))
        git(clone, "commit", "--quiet", "--no-edit")
        if git(clone, "rev-parse", f"{name}^") != base_sha:
            return f"{name} is not one commit on the base"
    except GitError as exc:
        return str(exc)
    finally:
        git(clone, "reset", "--quiet", "--hard")
        git(clone, "switch", "--quiet", "--detach", base_sha)
    return None


def chosen_cases(args: argparse.Namespace, count: int) -> list[int]:
    if args.all or (args.check and not args.case):
        return list(range(1, count + 1))
    bad = [n for n in args.case if not 1 <= n <= count]
    if bad:
        raise UsageError(f"--case {bad} is outside 1..{count}")
    return sorted(set(args.case))


def usable_workdir(repo: Path, workdir: Path | None) -> Path:
    if workdir is None:
        raise UsageError("--workdir is required to make branches")
    workdir = workdir.resolve()
    if workdir.is_relative_to(repo.resolve()):
        raise UsageError(f"{workdir} is inside the repository; the repository is never written")
    if workdir.exists() and (not workdir.is_dir() or any(workdir.iterdir())):
        raise UsageError(f"{workdir} exists and is not an empty directory")
    workdir.parent.mkdir(parents=True, exist_ok=True)
    return workdir


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("cases", type=Path, help="case file in plant.py's format")
    parser.add_argument("--repo", type=Path, default=Path("."), help="the repository (default: .)")
    parser.add_argument("--base", default="HEAD", help="the committed base of every branch (default: HEAD)")
    parser.add_argument("--prefix", default=DEFAULT_PREFIX, help=f"branch name prefix (default: {DEFAULT_PREFIX})")
    parser.add_argument("--workdir", type=Path, help="a new or empty directory outside the repository for the clone")
    parser.add_argument("--case", type=int, action="append", default=[], help="1-based case number (repeatable)")
    parser.add_argument("--all", action="store_true", help="every case in the file")
    parser.add_argument("--green", action="store_true", help="also make <prefix>-green at the base, unplanted")
    parser.add_argument("--check", action="store_true", help="only check every anchor in the working tree")
    args = parser.parse_args(argv)

    try:
        cases = plant.load_cases(args.cases)
        chosen = chosen_cases(args, len(cases))
        if args.check:
            return 0 if check(args.repo, cases, chosen) else 1
        if not chosen and not args.green:
            raise UsageError("choose --all, --case N or --green")
        workdir = usable_workdir(args.repo, args.workdir)
    except (plant.CaseFileError, UsageError) as exc:
        print(f"FAIL {'workdir' if 'workdir' in str(exc) or 'directory' in str(exc) else 'input'}: {exc}", flush=True)
        return 2

    try:
        base_sha, origin = prepare_clone(args.repo, workdir, args.base)
    except GitError as exc:
        print(f"FAIL clone: {exc}", flush=True)
        return 2
    print(f"note: base {base_sha}, origin {origin}, clone {workdir}", flush=True)

    made: list[str] = []
    failed = False
    for index in chosen:
        case = cases[index - 1]
        name = branch_name(args.prefix, index, case.test)
        problem = make_branch(workdir, base_sha, name, case)
        if problem:
            print(f"FAIL {case.name}: {problem}", flush=True)
            failed = True
        else:
            print(f"ok branch {name}: {case.name} (must show FAIL {case.test})", flush=True)
            made.append(name)
    if args.green:
        name = f"{args.prefix}-green"
        try:
            git(workdir, "branch", name, base_sha)
        except GitError as exc:
            print(f"FAIL green: {exc}", flush=True)
            failed = True
        else:
            print(f"ok branch {name}: the base, unplanted (must be green)", flush=True)
            made.append(name)
    if made:
        print("Push them (the owner):", flush=True)
        print(f"git -C {workdir} push origin {' '.join(made)}", flush=True)
        print("Delete them once every run is read:", flush=True)
        print(f"git -C {workdir} push origin --delete {' '.join(made)}", flush=True)
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
