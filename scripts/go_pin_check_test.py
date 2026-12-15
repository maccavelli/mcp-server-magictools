#!/usr/bin/env python3
"""Tests for scripts/go_pin_check.py, the Go pin agreement and release-asset check.

docs/decisions/0042-PLAN-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md,
Phase 1. Each case builds a small fixture tree (a good one, or a good one with one
deliberate break), runs the script on it, and checks the verdict: a good tree passes
every case, a broken one fails exactly the case that names the break. Assets are
fixtures that write a marker file if executed, and `go` is a stub, so nothing here
runs a built binary.

Every case prints `ok <case>` or `FAIL <case>: <why>`, and the run goes on after a
failure. It exits 1 when any case failed, 2 when it cannot run, and 0 otherwise.

    python3 scripts/go_pin_check_test.py [--case NAME ...] [--real]

--real adds `real-tree`: the script run on this repository's own tree, which passes
once the tree agrees with the pin.
"""

from __future__ import annotations

import argparse
import os
import re
import stat
import subprocess
import sys
import tempfile
from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parent
REPO = SCRIPTS.parent
CHECK = SCRIPTS / "go_pin_check.py"
PIN = "1.27.5"
OLD = "1.27.4"
PRODUCT = "mcp-server-magictools"
ASSETS = (f"{PRODUCT}-linux-amd64", f"{PRODUCT}-darwin-arm64", f"{PRODUCT}-windows-amd64.exe")
TREE_CASES = (
    "go-line", "no-toolchain", "one-go-mod", "no-replace", "no-old-import", "makefile-version",
    "readme-version", "guide-version", "stray-version", "ci-go-source", "lint-pin",
)
ALLOWED_LINES = {
    "internal/util/jsonindent_test.go": "// f82ea37 on go1.27.4 (record 0023 J0).",
    "internal/client/cloexec_unix.go": "// Uses golang.org/x/sys/unix.CloseOnExec() for Go 1.26.5 idiom compliance",
    "internal/handler/go_binary.go": "// glob, in this order. The stale go1.26.5 and go1.26.1 names are not among them",
}
SETUP_GO = (
    "      - name: Set up Go\n"
    "        uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0\n"
    "        with:\n"
    "          go-version-file: go.mod\n"
    "          cache: true\n"
)
CI_YML = (
    "name: ci\njobs:\n"
    + "".join(f"  job{n}:\n    steps:\n{SETUP_GO}" for n in range(4))
    + "      - name: Lint\n        run: |\n"
    "          go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0\n"
)
STUB = """#!{python}
import os, sys
ASSETS = {assets!r}
args = sys.argv[1:]
if args[:2] == ["env", "GOVERSION"]:
    print({goversion!r})
    sys.exit(0)
if args[:2] == ["version", "-m"]:
    version = ASSETS.get(os.path.basename(args[2]))
    if version is None:
        print("stub: cannot read", file=sys.stderr)
        sys.exit(1)
    print(args[2] + ": " + version)
    print("\\tpath\\tmodule")
    sys.exit(0)
sys.exit(3)
"""
ASSET_BODY = "#!{python}\nopen({marker!r}, 'w').write('ran')\n"


class SetupError(Exception):
    """A fixture cannot be staged, or the script under test is absent."""


def write(root: Path, rel: str, text: str) -> None:
    path = root / rel
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


def edit(root: Path, rel: str, old: str, new: str) -> None:
    text = (root / rel).read_text(encoding="utf-8")
    if text.count(old) != 1:
        raise SetupError(f"{rel}: anchor {old!r} occurs {text.count(old)} times")
    (root / rel).write_text(text.replace(old, new), encoding="utf-8")


def append(root: Path, rel: str, text: str) -> None:
    with (root / rel).open("a", encoding="utf-8") as handle:
        handle.write(text)


def good_tree(root: Path) -> None:
    write(root, "go.mod", f"module example.com/m\n\ngo {PIN}\n\nrequire (\n\tgithub.com/natefinch/atomic v1.0.1\n"
          "\tgithub.com/example/selfupdate v1.26.3\n)\n")
    write(root, "go.sum", "github.com/example/selfupdate v1.26.3 h1:abc=\ngithub.com/example/selfupdate v1.26.3/go.mod h1:def=\n")
    write(root, "Makefile", f"MOD_VERSION := {PIN}\nlint:\n\t@echo \"Install: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0\"\n")
    write(root, "README.md", f"Go {PIN} or later is required to build this repository (CI builds with Go {PIN}).\n")
    write(root, "docs/guides/platform-installation.md", f"Building requires the version in `go.mod` (currently `go {PIN}`, built and tested with Go {PIN}):\n")
    write(root, "docs/architecture.md", "The module uses selfupdate v1.26.3.\n")
    write(root, "docs/decisions/0001-MADR-x.md", f"The old pin was go{OLD}, go {OLD} and Go {OLD}.\n")
    write(root, "docs/reports/0002-REPORT-x.md", f"Measured under go{OLD}.\n")
    write(root, "internal/handler/go_binary_test.go", f'var fixtures = []string{{"go1.26.11", "go{OLD}"}}\n')
    for rel, line in ALLOWED_LINES.items():
        write(root, rel, f"package x\n\n{line}\n")
    write(root, "internal/vector/store.go", 'package vector\n\nimport (\n\t"example.com/m/internal/forks/hnsw"\n)\n')
    write(root, ".github/workflows/ci.yml", CI_YML)


def stub_go(directory: Path, goversion: str, assets: dict[str, str | None]) -> Path:
    path = directory / "go-stub"
    path.write_text(STUB.format(python=sys.executable, assets=assets, goversion=goversion), encoding="utf-8")
    path.chmod(path.stat().st_mode | stat.S_IXUSR)
    return path


def make_assets(directory: Path, marker: Path, skip: str | None = None) -> None:
    directory.mkdir()
    for name in ASSETS:
        if name == skip:
            continue
        path = directory / name
        path.write_text(ASSET_BODY.format(python=sys.executable, marker=str(marker)), encoding="utf-8")
        path.chmod(path.stat().st_mode | stat.S_IXUSR)


@dataclass
class Run:
    code: int
    out: str
    err: str

    def lines(self, prefix: str) -> list[str]:
        return [line for line in self.out.splitlines() if line.startswith(prefix)]

    def failed_cases(self) -> set[str]:
        return {m.group(1) for line in self.lines("FAIL ") if (m := re.match(r"FAIL (\S+?):", line))}

    def ok_cases(self) -> set[str]:
        return {line[3:].strip() for line in self.lines("ok ")}


def run_check(args: list[str], env: dict[str, str] | None = None) -> Run:
    if not CHECK.is_file():
        raise SetupError(f"{CHECK} is absent")
    full = dict(os.environ)
    full.update(env or {})
    done = subprocess.run([sys.executable, str(CHECK), *args], capture_output=True, text=True, check=False, env=full, timeout=300)
    return Run(done.returncode, done.stdout, done.stderr)


def verdict_tree(root: Path, expected_failures: set[str]) -> str | None:
    """None when the script's verdict on the tree is exactly the expected failures, else why not."""
    run = run_check(["--root", str(root), "--expect", PIN])
    failed = run.failed_cases()
    if failed != expected_failures:
        return f"failed {sorted(failed)}, want {sorted(expected_failures)}; exit {run.code}; stderr {run.err.strip()!r}"
    if run.ok_cases() | failed != set(TREE_CASES):
        return f"cases printed {sorted(run.ok_cases() | failed)}, want all of {sorted(TREE_CASES)}"
    want_code = 1 if expected_failures else 0
    return None if run.code == want_code else f"exit {run.code}, want {want_code}"


def tree_case(mutate: Callable[[Path], None], fails: set[str]) -> Callable[[Path], str | None]:
    def run(work: Path) -> str | None:
        root = work / "tree"
        good_tree(root)
        mutate(root)
        return verdict_tree(root, fails)

    return run


def stray(text: str, rel: str = "docs/architecture.md") -> Callable[[Path], None]:
    return lambda root: append(root, rel, text)


def toolchain_case(goversion: str, expect_fail: bool) -> Callable[[Path], str | None]:
    def run(work: Path) -> str | None:
        root = work / "tree"
        good_tree(root)
        stub = stub_go(work, goversion, {})
        got = run_check(["--root", str(root), "--toolchain"], {"GO_BIN": str(stub)})
        want_code = 1 if expect_fail else 0
        if got.code != want_code or got.failed_cases() != ({"toolchain-mismatch"} if expect_fail else set()):
            return f"exit {got.code}, out {got.out.strip()!r}"
        return None if expect_fail or got.ok_cases() == {"toolchain-mismatch"} else f"out {got.out.strip()!r}"

    return run


def asset_case(versions: dict[str, str | None], skip: str | None, fails: set[str], marker_absent: bool = True) -> Callable[[Path], str | None]:
    def run(work: Path) -> str | None:
        root = work / "tree"
        good_tree(root)
        marker = work / "marker"
        make_assets(work / "assets", marker, skip)
        full = {name: f"go{PIN}" for name in ASSETS} | versions
        stub = stub_go(work, f"go{PIN}", full)
        got = run_check(["--root", str(root), "--assets", str(work / "assets")], {"GO_BIN": str(stub)})
        want_code = 1 if fails else 0
        if got.failed_cases() != fails or got.code != want_code:
            return f"exit {got.code}, out {got.out.strip()!r}, err {got.err.strip()!r}"
        if not fails and got.ok_cases() != {"asset-missing", "asset-unreadable", "asset-go-version"}:
            return f"out {got.out.strip()!r}"
        if marker_absent and marker.exists():
            return "an asset was executed: its marker file exists"
        return None

    return run


def ci_literal(root: Path) -> None:
    text = (root / ".github/workflows/ci.yml").read_text(encoding="utf-8")
    (root / ".github/workflows/ci.yml").write_text(text.replace("go-version-file: go.mod", f'go-version-file: go.mod\n          go-version: "{OLD}"', 1), encoding="utf-8")


def ci_fifth(root: Path) -> None:
    append(root, ".github/workflows/ci.yml", "  job9:\n    steps:\n      - name: Set up Go\n"
           "        uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0\n        with:\n          cache: true\n")


def second_go_mod(root: Path) -> None:
    write(root, "internal/forks/hnsw/go.mod", "module github.com/coder/hnsw\n\ngo 1.26.11\n")


FLEET_GO_MOD = f"module example.com/m/fleet\n\ngo {PIN}\n\nrequire github.com/maccavelli/go-mcp-lib v0.1.0\n"


def fleet_module(go_line: str = PIN, toolchain: str = "") -> Callable[[Path], None]:
    """0048-MADR G14: the nested fleet module beside the root one."""
    def mutate(root: Path) -> None:
        text = FLEET_GO_MOD.replace(f"go {PIN}\n", f"go {go_line}\n" + (f"\ntoolchain {toolchain}\n" if toolchain else ""))
        write(root, "fleet/go.mod", text)
    return mutate


def fleet_toolchain_indented(root: Path) -> None:
    """Pass 2 review: Go accepts an indented toolchain line, so no-toolchain must see one in fleet/go.mod."""
    write(root, "fleet/go.mod", FLEET_GO_MOD.replace(f"go {PIN}\n", f"go {PIN}\n\n  toolchain go{PIN}\n"))


def third_go_mod(root: Path) -> None:
    fleet_module()(root)
    write(root, "fleet/sub/go.mod", f"module example.com/m/fleet/sub\n\ngo {PIN}\n")


def fleet_file_old_go(root: Path) -> None:
    fleet_module()(root)
    write(root, "fleet/doc.go", f"// Package fleet was built with go {OLD}.\npackage fleet\n")


def old_import(root: Path) -> None:
    edit(root, "internal/vector/store.go", '"example.com/m/internal/forks/hnsw"', '"github.com/coder/hnsw"')


def cloexec_second_line(root: Path) -> None:
    append(root, "internal/client/cloexec_unix.go", "// Also Go 1.26.5 idiom\n")


def go_binary_edited(root: Path) -> None:
    edit(root, "internal/handler/go_binary.go", "go1.26.5 and go1.26.1", "go1.26.6 and go1.26.1")


CASES: dict[str, Callable[[Path], str | None]] = {
    "good-tree": tree_case(lambda root: None, set()),
    "go-line": tree_case(lambda root: edit(root, "go.mod", f"go {PIN}", f"go {OLD}"), {"go-line", "stray-version"}),
    "no-toolchain": tree_case(lambda root: edit(root, "go.mod", f"go {PIN}\n", f"go {PIN}\ntoolchain go{PIN}\n"), {"no-toolchain"}),
    "one-go-mod": tree_case(second_go_mod, {"one-go-mod", "stray-version"}),
    # 0048-MADR G14: fleet/go.mod is the one go.mod allowed besides the root's.
    "fleet-go-mod-ok": tree_case(fleet_module(), set()),
    "fleet-go-line-old": tree_case(fleet_module(go_line="1.27.0"), {"go-line", "stray-version"}),
    "fleet-toolchain": tree_case(fleet_module(toolchain=f"go{PIN}"), {"no-toolchain"}),
    "fleet-toolchain-indented": tree_case(fleet_toolchain_indented, {"no-toolchain"}),
    "one-go-mod-third": tree_case(third_go_mod, {"one-go-mod"}),
    "fleet-file-stray-version": tree_case(fleet_file_old_go, {"stray-version"}),
    "no-replace": tree_case(lambda root: append(root, "go.mod", "\nreplace github.com/coder/hnsw v0.6.1 => ./internal/forks/hnsw\n"), {"no-replace", "no-old-import"}),
    "no-old-import": tree_case(old_import, {"no-old-import"}),
    "makefile-version": tree_case(lambda root: edit(root, "Makefile", f"MOD_VERSION := {PIN}", f"MOD_VERSION := {OLD}"), {"makefile-version"}),
    "readme-version": tree_case(lambda root: edit(root, "README.md", f"CI builds with Go {PIN}", f"CI builds with Go {OLD}"), {"readme-version", "stray-version"}),
    "guide-version": tree_case(lambda root: edit(root, "docs/guides/platform-installation.md", f"`go {PIN}`", f"`go {OLD}`"), {"guide-version", "stray-version"}),
    "stray-version": tree_case(stray(f"stale go{OLD}\n"), {"stray-version"}),
    "stray-version-cloexec": tree_case(cloexec_second_line, {"stray-version"}),
    "stray-version-go-binary": tree_case(go_binary_edited, {"stray-version"}),
    "stray-form-nospace": tree_case(stray(f"built with go{OLD} here\n"), {"stray-version"}),
    "stray-form-space": tree_case(stray(f"built with go {OLD} here\n"), {"stray-version"}),
    "stray-form-capital": tree_case(stray(f"built with Go {OLD} here\n"), {"stray-version"}),
    "stray-form-period": tree_case(stray(f"It was built with go{OLD}.\nGo {OLD}.\n"), {"stray-version"}),
    "stray-form-dotted": tree_case(stray(f"toolchain@v0.0.1-go{OLD}.linux-amd64 and go{OLD}.darwin-arm64\n"), {"stray-version"}),
    "stray-form-period-only": tree_case(stray(f"Only go{OLD}.\n"), {"stray-version"}),
    "stray-module-versions-pass": tree_case(stray("Needs v1.26.3, v1.27.4 and selfupdate v1.26.3.\n"), set()),
    "ci-go-source": tree_case(ci_literal, {"ci-go-source"}),
    "ci-go-source-fifth": tree_case(ci_fifth, {"ci-go-source"}),
    "lint-pin": tree_case(lambda root: edit(root, "Makefile", "golangci-lint@v2.15.0", "golangci-lint@latest"), {"lint-pin"}),
    "toolchain-ok": toolchain_case(f"go{PIN}", False),
    "toolchain-mismatch": toolchain_case(f"go{OLD}", True),
    "assets-ok": asset_case({}, None, set()),
    "asset-go-version": asset_case({ASSETS[1]: f"go{OLD}"}, None, {"asset-go-version"}),
    "asset-unreadable": asset_case({ASSETS[2]: None}, None, {"asset-unreadable"}),
    "asset-missing": asset_case({}, ASSETS[0], {"asset-missing"}),
    "asset-never-run": asset_case({}, None, set()),
}


def run_case(name: str) -> bool:
    with tempfile.TemporaryDirectory(prefix="go-pin-check-") as scratch:
        try:
            why = CASES[name](Path(scratch))
        except SetupError as exc:
            print(f"FAIL {name}: cannot run: {exc}")
            return False
    print(f"ok {name}" if why is None else f"FAIL {name}: {why}")
    return why is None


def run_real() -> bool:
    run = run_check(["--root", str(REPO)])
    if run.code == 0:
        print("ok real-tree")
        return True
    print(f"FAIL real-tree: exit {run.code}: {' | '.join(run.lines('FAIL '))}")
    return False


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--case", action="append", choices=sorted(CASES), help="run only this case (repeatable)")
    parser.add_argument("--real", action="store_true", help="also run the script on this repository's tree")
    args = parser.parse_args(argv)
    if not CHECK.is_file():
        print(f"cannot run: {CHECK} is absent", file=sys.stderr)
        for name in args.case or CASES:
            print(f"FAIL {name}: the script under test is absent")
        return 2
    results = [run_case(name) for name in (args.case or CASES)]
    if args.real:
        results.append(run_real())
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
