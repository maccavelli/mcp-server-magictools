#!/usr/bin/env python3
"""Check that every statement of the Go version agrees with go.mod, and what Go built an asset.

docs/decisions/0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md
(S1 to S3, S11, S16 to S19, S24, S35) and its PLAN; one-go-mod, go-line and no-toolchain as amended by
docs/decisions/0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md (G14): fleet/go.mod is
allowed, and its go line and toolchain line are checked when it exists. --toolchain stays root-only (G21). Three modes:

  (default)         tree agreement. Reads prose (README, the install guide, comments), so it
                    is run by path in a pin record's PLAN and is never wired into CI, a make
                    target or check-records (S24). The expected pin is EXPECTED_PIN, which a
                    pin record edits, or --expect.
  --toolchain       the running go (GO_BIN, else go) reports the go line of go.mod.
  --assets DIR      each release asset in DIR exists and `go version -m` reports the go line
                    of go.mod for it. An asset is read, never executed.

Every case prints `ok <case>` or `FAIL <case>: <why>` and the run goes on after a failure.
Exit 1 when any case failed, 2 when the check cannot run (no go.mod, no go binary), else 0.

    python3 scripts/go_pin_check.py [--root DIR] [--expect 1.27.5]
    python3 scripts/go_pin_check.py --toolchain
    python3 scripts/go_pin_check.py --assets DIR
"""

from __future__ import annotations

import argparse
import os
import re
import subprocess
import sys
from collections.abc import Callable
from pathlib import Path

EXPECTED_PIN = "1.27.5"
PRODUCT = "mcp-server-magictools"
ASSETS = (f"{PRODUCT}-linux-amd64", f"{PRODUCT}-darwin-arm64", f"{PRODUCT}-windows-amd64.exe")
EXPECTED_SETUP_GO_STEPS = 4
# The nested fleet module's go.mod, the one go.mod allowed besides the root's (0048-MADR G14; 0042 S5, S29, S35 as
# amended by 0048 R3). go-line and no-toolchain read it too, when it exists.
FLEET_GO_MOD = "fleet/go.mod"

# A Go version, as `go1.X.Y`, `go 1.X.Y` or `Go 1.X.Y`, even before a period (`go1.27.4.` or
# `go1.27.4.linux-amd64`). A letter or digit before the `go` rules out words that end in it. A
# module version such as `v1.26.3` has no `go` before it and never matches.
GO_VERSION = re.compile(r"(?i)(?<![A-Za-z0-9])go ?(1\.2[67]\.[0-9]+)")
GO_LINE = re.compile(r"^go[ \t]+(\S+)[ \t]*$")
OLD_IMPORT = re.compile(r'^\s*(?:import\s+)?(?:[\w.]+\s+)?"github\.com/coder/hnsw[^"]*"')
LINT_INSTALL = re.compile(r"golangci-lint/v2/cmd/golangci-lint@(v[0-9][0-9.]*|latest)")
STEP_START = re.compile(r"^\s*-\s+(?:name|uses):")

# Files whose Go versions are test data or the check's own examples (S19).
ALLOWED_FILES = frozenset(
    {
        "internal/handler/go_binary_test.go",
        "scripts/go_pin_check.py",
        "scripts/go_pin_check_test.py",
        "scripts/plants/0042-phase-1.json",
    }
)
# History kept by name (S18): exact line texts, per file.
ALLOWED_LINES = {
    "internal/util/jsonindent_test.go": frozenset({"// f82ea37 on go1.27.4 (record 0023 J0)."}),
    "internal/client/cloexec_unix.go": frozenset(
        {"// Uses golang.org/x/sys/unix.CloseOnExec() for Go 1.26.5 idiom compliance"}
    ),
    "internal/handler/go_binary.go": frozenset(
        {"// glob, in this order. The stale go1.26.5 and go1.26.1 names are not among them"}
    ),
}
RECORD_DIRS = ("docs/decisions/", "docs/reports/")
SKIP_DIRS = {".git", "dist", "node_modules", "__pycache__", ".claude"}


class CannotRun(Exception):
    """The check cannot start: no go.mod to read, or no go binary."""


class Report:
    """Print one line per case and remember whether any failed."""

    def __init__(self) -> None:
        self.failed = False

    def ok(self, case: str) -> None:
        print(f"ok {case}")

    def fail(self, case: str, why: str) -> None:
        self.failed = True
        print(f"FAIL {case}: {why}")

    def result(self, case: str, problems: list[str]) -> None:
        if not problems:
            self.ok(case)
        for why in problems:
            self.fail(case, why)


class Tree:
    """The files of a tree: tracked and unignored when it is a git checkout, else every file."""

    def __init__(self, root: Path) -> None:
        self.root = root
        self.files = self._list()

    def _list(self) -> list[str]:
        if (self.root / ".git").exists():
            done = subprocess.run(
                ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"],
                cwd=self.root, capture_output=True, check=False,
            )
            if done.returncode == 0:
                names = sorted({n for n in done.stdout.decode("utf-8", "replace").split("\0") if n})
                return [n for n in names if (self.root / n).is_file()]
        found: list[str] = []
        for base, dirs, names in os.walk(self.root):
            dirs[:] = [d for d in dirs if d not in SKIP_DIRS]
            found.extend(Path(base, n).relative_to(self.root).as_posix() for n in names)
        return sorted(found)

    def text(self, rel: str) -> str | None:
        """The file as text, or None when it is absent or binary."""
        try:
            data = (self.root / rel).read_bytes()
        except OSError:
            return None
        if b"\0" in data:
            return None
        try:
            return data.decode("utf-8")
        except UnicodeDecodeError:
            return None

    def lines(self, rel: str) -> list[str]:
        return (self.text(rel) or "").splitlines()


def go_line_of(tree: Tree) -> list[str]:
    return [m.group(1) for line in tree.lines("go.mod") if (m := GO_LINE.match(line))]


def fleet_go_line_problems(tree: Tree, pin: str) -> list[str]:
    """0048-MADR G14: fleet/go.mod's go line, read only when the file exists (its absence is the fleet boundary
    check's module-path FAIL, not this script's)."""
    if tree.text(FLEET_GO_MOD) is None:
        return []
    found = [m.group(1) for line in tree.lines(FLEET_GO_MOD) if (m := GO_LINE.match(line))]
    if len(found) != 1:
        return [f"{FLEET_GO_MOD} has {len(found)} go lines, want exactly one"]
    return [] if found == [pin] else [f"{FLEET_GO_MOD} says go {found[0]}, want go {pin}"]


def check_go_line(tree: Tree, pin: str, report: Report) -> None:
    fleet = fleet_go_line_problems(tree, pin)
    found = go_line_of(tree)
    if len(found) != 1:
        report.fail("go-line", f"go.mod has {len(found)} go lines, want exactly one")
    elif found[0] != pin:
        report.fail("go-line", f"go.mod says go {found[0]}, want go {pin}")
    elif not fleet:
        report.ok("go-line")
    for why in fleet:
        report.fail("go-line", why)


def check_no_toolchain(tree: Tree, pin: str, report: Report) -> None:
    bad = [line for line in tree.lines("go.mod") if re.match(r"^toolchain\b", line)]
    problems = [f"go.mod has a toolchain line: {line}" for line in bad]
    # Go reads go.mod by tokens, so an indented toolchain line counts (0048 pass 2 review). The root line above is
    # 0042's, its plant anchored on its text; its indented form is a 0048 PLAN follow-up.
    problems += [f"{FLEET_GO_MOD} has a toolchain line: {line.strip()}"
                 for line in tree.lines(FLEET_GO_MOD) if re.match(r"^\s*toolchain\b", line)]
    report.result("no-toolchain", problems)


def check_one_go_mod(tree: Tree, pin: str, report: Report) -> None:
    extra = [f for f in tree.files if Path(f).name == "go.mod" and f != "go.mod"]
    extra = [f for f in extra if f != FLEET_GO_MOD]
    report.result("one-go-mod", [f"{f} is a second go.mod" for f in extra])


def check_no_replace(tree: Tree, pin: str, report: Report) -> None:
    bad = [line for line in tree.lines("go.mod") if re.match(r"^\s*replace\b", line)]
    report.result("no-replace", [f"go.mod has a replace directive: {line.strip()}" for line in bad])


def check_no_old_import(tree: Tree, pin: str, report: Report) -> None:
    problems = []
    for rel in tree.files:
        if not rel.endswith(".go"):
            continue
        for n, line in enumerate(tree.lines(rel), start=1):
            if OLD_IMPORT.match(line):
                problems.append(f"{rel}:{n} imports the old hnsw path: {line.strip()}")
    for n, line in enumerate(tree.lines("go.mod"), start=1):
        if "github.com/coder/hnsw" in line:
            problems.append(f"go.mod:{n} names github.com/coder/hnsw")
    report.result("no-old-import", problems)


def check_makefile_version(tree: Tree, pin: str, report: Report) -> None:
    found = [m.group(1) for line in tree.lines("Makefile") if (m := re.match(r"^MOD_VERSION\s*:?=\s*(\S+)", line))]
    if found == [pin]:
        report.ok("makefile-version")
    else:
        report.fail("makefile-version", f"Makefile MOD_VERSION is {found or 'absent'}, want {pin}")


def check_doc_version(case: str, rel: str):
    def check(tree: Tree, pin: str, report: Report) -> None:
        text = tree.text(rel)
        if text is None:
            report.fail(case, f"{rel} cannot be read")
            return
        versions = set(GO_VERSION.findall(text))
        if pin not in versions:
            report.fail(case, f"{rel} does not name Go {pin}")
        for other in sorted(versions - {pin}):
            report.fail(case, f"{rel} names Go {other}, want {pin}")
        if pin in versions and versions == {pin}:
            report.ok(case)

    return check


def check_stray_version(tree: Tree, pin: str, report: Report) -> None:
    problems = []
    for rel in tree.files:
        if rel.startswith(RECORD_DIRS) or rel in ALLOWED_FILES:
            continue
        allowed = ALLOWED_LINES.get(rel, frozenset())
        for n, line in enumerate(tree.lines(rel), start=1):
            if line in allowed:
                continue
            problems.extend(
                f"{rel}:{n} names Go {v}, want {pin}" for v in GO_VERSION.findall(line) if v != pin
            )
    report.result("stray-version", problems)


def check_ci_go_source(tree: Tree, pin: str, report: Report) -> None:
    problems = []
    steps = 0
    for rel in tree.files:
        if not rel.startswith(".github/workflows/") or not rel.endswith((".yml", ".yaml")):
            continue
        lines = tree.lines(rel)
        for n, line in enumerate(lines, start=1):
            if re.match(r"^\s*go-version\s*:", line):
                problems.append(f"{rel}:{n} sets go-version: {line.strip()}")
            if "GOTOOLCHAIN" in line:
                problems.append(f"{rel}:{n} names GOTOOLCHAIN")
            if "actions/setup-go@" not in line:
                continue
            steps += 1
            window = []
            for after in lines[n:]:
                if STEP_START.match(after):
                    break
                window.append(after)
            if not any(re.match(r"^\s*go-version-file\s*:\s*go\.mod\s*$", w) for w in window):
                problems.append(f"{rel}:{n} setup-go step does not read go-version-file: go.mod")
    if "Makefile" in tree.files and "GOTOOLCHAIN" in (tree.text("Makefile") or ""):
        problems.append("Makefile names GOTOOLCHAIN")
    if steps != EXPECTED_SETUP_GO_STEPS:
        problems.append(f"{steps} setup-go steps, want {EXPECTED_SETUP_GO_STEPS}")
    report.result("ci-go-source", problems)


def check_lint_pin(tree: Tree, pin: str, report: Report) -> None:
    ci = set(LINT_INSTALL.findall(tree.text(".github/workflows/ci.yml") or ""))
    hint = set(LINT_INSTALL.findall(tree.text("Makefile") or ""))
    if len(ci) == 1 and ci == hint and "latest" not in ci:
        report.ok("lint-pin")
    else:
        report.fail("lint-pin", f"ci.yml installs golangci-lint {sorted(ci)}, Makefile hint says {sorted(hint)}")


TREE_CHECKS: tuple[Callable[[Tree, str, Report], None], ...] = (
    check_go_line,
    check_no_toolchain,
    check_one_go_mod,
    check_no_replace,
    check_no_old_import,
    check_makefile_version,
    check_doc_version("readme-version", "README.md"),
    check_doc_version("guide-version", "docs/guides/platform-installation.md"),
    check_stray_version,
    check_ci_go_source,
    check_lint_pin,
)


def go_binary() -> str:
    return os.environ.get("GO_BIN") or "go"


def run_go(args: list[str]) -> subprocess.CompletedProcess[str]:
    try:
        return subprocess.run([go_binary(), *args], capture_output=True, text=True, check=False, timeout=120)
    except (OSError, subprocess.SubprocessError) as exc:
        raise CannotRun(f"cannot run {go_binary()}: {exc}") from exc


def module_pin(tree: Tree) -> str:
    found = go_line_of(tree)
    if len(found) != 1:
        raise CannotRun(f"go.mod under {tree.root} has {len(found)} go lines, want exactly one")
    return found[0]


def check_toolchain(tree: Tree, report: Report) -> None:
    pin = module_pin(tree)
    done = run_go(["env", "GOVERSION"])
    got = done.stdout.strip()
    if done.returncode != 0:
        report.fail("toolchain-mismatch", f"`go env GOVERSION` exited {done.returncode}")
    elif got != f"go{pin}":
        report.fail("toolchain-mismatch", f"the running go is {got}, go.mod says go{pin}")
    else:
        report.ok("toolchain-mismatch")


def check_assets(tree: Tree, directory: Path, report: Report) -> None:
    pin = module_pin(tree)
    missing, unreadable, wrong = [], [], []
    for name in ASSETS:
        path = directory / name
        if not path.is_file():
            missing.append(f"{path} is absent")
            continue
        done = run_go(["version", "-m", str(path)])
        first = done.stdout.splitlines()[0] if done.stdout.splitlines() else ""
        if done.returncode != 0 or not first:
            unreadable.append(f"`go version -m {path}` exited {done.returncode}")
        elif first.rpartition(": ")[2] != f"go{pin}":
            wrong.append(f"{path} was built with {first.rpartition(': ')[2] or first!r}, want go{pin}")
    report.result("asset-missing", missing)
    report.result("asset-unreadable", unreadable)
    report.result("asset-go-version", wrong)


def parse(argv: list[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parent.parent)
    parser.add_argument("--expect", default=EXPECTED_PIN, help="the pin the tree must state (default mode)")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--toolchain", action="store_true", help="the running go matches go.mod")
    mode.add_argument("--assets", type=Path, metavar="DIR", help="release assets in DIR were built with go.mod's Go")
    return parser.parse_args(argv)


def main(argv: list[str]) -> int:
    args = parse(argv)
    tree = Tree(args.root)
    report = Report()
    try:
        if args.toolchain:
            check_toolchain(tree, report)
        elif args.assets is not None:
            check_assets(tree, args.assets, report)
        else:
            for check in TREE_CHECKS:
                check(tree, args.expect, report)
    except CannotRun as exc:
        print(f"cannot run: {exc}", file=sys.stderr)
        return 2
    return 1 if report.failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
