#!/usr/bin/env python3
"""Tests for fleet_boundary_check.py (0048-MADR section 3): each case seen failing on a planted temporary tree.

Each test builds a small stand-in repository in a temporary directory (a root module, a fleet module with the four
package names, a Makefile with the fleet legs of 0048-MADR section 11, and fleet/CHANGELOG.md), applies one break,
runs the check on it with --case, and wants `FAIL <case>` carrying the expected reason, with exit 1. The unbroken
tree passes every case. The unreleased-* tests (0044-MADR row K2) run changelog-unreleased with its --version and
--engine options over stand-in hfsc and cssa packages, for both engines, with the control of a tree that holds no
package of the other engine and an empty list; each stand-in is committed and tagged fleet/v0.3.0 in its own scratch
repository, since the check reads the tag (0044-MADR record pass 28), and three tests change the working tree after
the tag. No test reads or writes this repository's tree. The stand-in fleet module requires go-mcp-lib v0.1.0, a
released tag (the real one has required v0.2.0 since 0044's P5), so `go list` reads that module's go.mod from the
module cache or the proxy.

Each test prints `ok <name>` or `FAIL <name>: <why>` and the run goes on; exit 1 on any FAIL.

    python3 scripts/fleet_boundary_check_test.py [--case NAME ...]
"""

from __future__ import annotations

import argparse
import contextlib
import importlib.util
import io
import os
import shlex
import subprocess
import sys
import tempfile
from collections.abc import Callable
from pathlib import Path
from types import ModuleType

SCRIPTS = Path(__file__).resolve().parent
CHECK = SCRIPTS / "fleet_boundary_check.py"
ROOT_MODULE = "github.com/maccavelli/mcp-server-magictools"
FLEET_MODULE = f"{ROOT_MODULE}/fleet"
OLD_PATH = "github.com/maccavelli/go-mcp-lib/fleet"
PACKAGES = ("diagnostics", "orchestrator", "stdio")
SHA = "ce43c6728f33e2293aef3927bf221a194060f0b0"
# G21's plants name a patch above the pin. It is written apart from the word go, so that go_pin_check.py's
# stray-version sweep, which reads this file and allows it nothing (0042 S19), finds no second Go version here.
NEWER = "1.27.6"
CORE_SUM = (
    "github.com/maccavelli/go-mcp-lib v0.1.0 h1:e5Tip6Q4auxJO8Tcmk5QP3FKkwDkblRVUzZmWU13Jcw=\n"
    "github.com/maccavelli/go-mcp-lib v0.1.0/go.mod h1:Awdyg73MRntJokLBSWssMTx972wtAza15foJ0klYdqM=\n"
)
FLEET_GO_MOD = f"module {FLEET_MODULE}\n\ngo 1.27.5\n\nrequire github.com/maccavelli/go-mcp-lib v0.1.0\n"
MAKEFILE = (
    "GIT_VERSION=$(shell git describe --tags --match 'v[0-9]*' --always --dirty 2>/dev/null)\n"
    "FLEET_LINT_CFG := .golangci.yml\n\n"
    "test:\n\tgo test -v -tags magictoolstestseam ./...\n"
    "\tcd fleet && GOWORK=off go test -v -tags magictoolstestseam ./...\n\n"
    "race:\n\tCGO_ENABLED=1 go test -race -count=1 -timeout 30m -tags magictoolstestseam ./...\n"
    "\tcd fleet && CGO_ENABLED=1 GOWORK=off go test -race -count=1 -timeout 30m -tags magictoolstestseam ./...\n\n"
    "fmt:\n\tgo fmt ./...\n\tcd fleet && GOWORK=off go fmt ./...\n\n"
    "vet:\n\tgo vet ./...\n\tcd fleet && GOWORK=off go vet ./...\n\n"
    "lint:\n\t@if [ ! -x \"$(GOLANGCI_LINT)\" ]; then exit 1; fi\n"
    "\t$(GOLANGCI_LINT) run -c $(FLEET_LINT_CFG) ./...\n"
    "\tcd fleet && GOWORK=off $(GOLANGCI_LINT) run -c ../$(FLEET_LINT_CFG) ./...\n"
)
CHANGELOG = (
    "# Changelog\n\n## v0.2.0\n\nThe first version at this path: moved from go-mcp-lib's fleet module at commit\n"
    f"{SHA}, which is `fleet/v0.1.0` with no API change.\n"
)
CASES_ALL = (
    "module-path", "requires-core-tag", "no-replace", "no-host-import", "root-not-requiring-fleet", "no-old-path",
    "makefile-modules", "describe-match", "no-direct-go-sdk", "no-go-work", "changelog-source", "fleet-go-line",
)


class SetupError(Exception):
    """A fixture cannot be staged."""


def write(root: Path, rel: str, text: str) -> None:
    path = root / rel
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


def edit(root: Path, rel: str, old: str, new: str) -> None:
    path = root / rel
    text = path.read_text(encoding="utf-8")
    if text.count(old) != 1:
        raise SetupError(f"{rel}: anchor {old!r} occurs {text.count(old)} times")
    path.write_text(text.replace(old, new, 1), encoding="utf-8")


def good_tree(root: Path) -> None:
    write(root, "go.mod", f"module {ROOT_MODULE}\n\ngo 1.27.5\n")
    write(root, "internal/redact/redact.go", "package redact\n\n// Mask hides s.\nfunc Mask(s string) string { return s }\n")
    write(root, "Makefile", MAKEFILE)
    write(root, "fleet/go.mod", FLEET_GO_MOD)
    write(root, "fleet/go.sum", CORE_SUM)
    write(root, "fleet/doc.go", "// Package fleet is the root of the fleet helper module (0048-MADR).\npackage fleet\n")
    write(root, "fleet/CHANGELOG.md", CHANGELOG)
    for name in PACKAGES:
        write(root, f"fleet/{name}/{name}.go", f"package {name}\n\n// Name is the package name.\nconst Name = {name!r}\n"
              .replace("'", '"'))
        write(root, f"fleet/{name}/{name}_test.go",
              f"package {name}_test\n\nimport (\n\t\"testing\"\n\n\t\"{FLEET_MODULE}/{name}\"\n)\n\n"
              f"func TestName(t *testing.T) {{\n\tif {name}.Name == \"\" {{\n\t\tt.Fatal(\"empty\")\n\t}}\n}}\n")


def sdk_stub(root: Path) -> None:
    """A local stand-in for go-sdk, reached by a replace, so `go list` resolves the import offline."""

    write(root, "sdkstub/go.mod", "module github.com/modelcontextprotocol/go-sdk\n\ngo 1.27.5\n")
    write(root, "sdkstub/jsonrpc/jsonrpc.go", "package jsonrpc\n\n// ID is a request ID.\ntype ID string\n")
    edit(root, "fleet/go.mod", "require github.com/maccavelli/go-mcp-lib v0.1.0\n",
         "require (\n\tgithub.com/maccavelli/go-mcp-lib v0.1.0\n\tgithub.com/modelcontextprotocol/go-sdk v1.8.0\n)\n\n"
         "replace github.com/modelcontextprotocol/go-sdk => ../sdkstub\n")


SDK_TEST = (
    "package stdio_test\n\nimport (\n\t\"testing\"\n\n\t\"github.com/modelcontextprotocol/go-sdk/jsonrpc\"\n)\n\n"
    "func TestSDK(t *testing.T) {\n\tvar id jsonrpc.ID\n\t_ = id\n}\n"
)


def sdk_import(root: Path) -> None:
    sdk_stub(root)
    write(root, "fleet/stdio/zz_sdk_test.go", SDK_TEST)


def sdk_import_tagged(root: Path) -> None:
    sdk_stub(root)
    write(root, "fleet/stdio/zz_sdk_test.go", "//go:build magictoolstestseam\n\n" + SDK_TEST)


def host_import_with_require(root: Path) -> None:
    """0043 E5b: a require and a replace of the root module and an import of internal/redact."""

    edit(root, "fleet/go.mod", "require github.com/maccavelli/go-mcp-lib v0.1.0\n",
         f"require (\n\tgithub.com/maccavelli/go-mcp-lib v0.1.0\n\t{ROOT_MODULE} v0.0.0\n)\n\n"
         f"replace {ROOT_MODULE} => ../\n")
    write(root, "fleet/stdio/zz_host.go",
          f"package stdio\n\nimport \"{ROOT_MODULE}/internal/redact\"\n\nvar _ = redact.Mask\n")


def host_import_without_require(root: Path) -> None:
    write(root, "fleet/stdio/zz_host.go",
          f"package stdio\n\nimport \"{ROOT_MODULE}/internal/redact\"\n\nvar _ = redact.Mask\n")


def run_check(root: Path, cases: list[str]) -> subprocess.CompletedProcess[str]:
    argv = [sys.executable, str(CHECK), "--root", str(root)]
    for case in cases:
        argv += ["--case", case]
    return subprocess.run(argv, capture_output=True, text=True, check=False, timeout=900)


Test = Callable[[Path], "str | None"]  # quoted: a runtime expression, and `|` on types needs Python 3.10


def wants_fail(case: str, mutate: Callable[[Path], None], reason: str) -> Test:
    """The broken tree prints `FAIL <case>: ...<reason>...` and exits 1."""

    def run(work: Path) -> str | None:
        root = work / "repo"
        good_tree(root)
        mutate(root)
        done = run_check(root, [case])
        lines = [line for line in done.stdout.splitlines() if line.startswith(f"FAIL {case}:")]
        if done.returncode != 1 or not any(reason in line for line in lines):
            return f"exit {done.returncode}, want 1 and a FAIL {case} line with {reason!r}: {done.stdout.strip()!r}"
        return None

    return run


def wants_ok(case: str, mutate: Callable[[Path], None]) -> Test:
    """The changed tree still prints `ok <case>` and exits 0."""

    def run(work: Path) -> str | None:
        root = work / "repo"
        good_tree(root)
        mutate(root)
        done = run_check(root, [case])
        if done.returncode != 0 or f"ok {case}" not in done.stdout.splitlines():
            return f"exit {done.returncode}, want 0 and ok {case}: {done.stdout.strip()!r}"
        return None

    return run


def good(work: Path) -> str | None:
    root = work / "repo"
    good_tree(root)
    done = run_check(root, [])
    oks = {line[3:] for line in done.stdout.splitlines() if line.startswith("ok ")}
    if done.returncode != 0 or oks != set(CASES_ALL):
        return f"exit {done.returncode}, ok {sorted(oks)}: {done.stdout.strip()!r} {done.stderr.strip()[-300:]!r}"
    return None


def load_check() -> ModuleType:
    spec = importlib.util.spec_from_file_location("fleet_boundary_check_under_test", CHECK)
    if spec is None or spec.loader is None:
        raise SetupError(f"cannot load {CHECK}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def go_list_not_json(work: Path) -> str | None:
    """`go list -json` printing something that is not JSON is a FAIL line for no-direct-go-sdk, and the cases after
    it still run (pass 2 review: the decode was unguarded, so one bad output ended the whole run)."""

    root = work / "repo"
    good_tree(root)
    check = load_check()

    def fake_go(args: list[str], cwd: Path, goos: str | None = None) -> subprocess.CompletedProcess[str]:
        return subprocess.CompletedProcess(["go", *args], 0, stdout='{"ImportPath": "x"}\n{not json', stderr="")

    check.run_go = fake_go
    check.known_names = lambda: {"linux", "darwin", "windows", "unix"}
    out = io.StringIO()
    try:
        with contextlib.redirect_stdout(out):
            code = check.main(["--root", str(root), "--case", "no-direct-go-sdk", "--case", "module-path"])
    except Exception as exc:  # noqa: BLE001 - the test reports what escaped the check
        return f"the check ended on {type(exc).__name__}: {exc}; printed {out.getvalue().strip()!r}"
    lines = out.getvalue().splitlines()
    bad = [line for line in lines if line.startswith("FAIL no-direct-go-sdk:") and "not JSON" in line]
    if code != 1 or len(bad) != len(check.GOOS_LIST) or "ok module-path" not in lines:
        return f"exit {code}, want 1, a not-JSON FAIL per GOOS and ok module-path after it: {lines!r}"
    return None


GIT_ENV = {"GIT_CONFIG_GLOBAL": os.devnull, "GIT_CONFIG_NOSYSTEM": "1", "GIT_AUTHOR_NAME": "plant",
           "GIT_AUTHOR_EMAIL": "plant@example.invalid", "GIT_COMMITTER_NAME": "plant",
           "GIT_COMMITTER_EMAIL": "plant@example.invalid", "GIT_AUTHOR_DATE": "2026-01-01T00:00:00Z",
           "GIT_COMMITTER_DATE": "2026-01-01T00:00:00Z"}


def git(repo: Path, *args: str, stdin: str | None = None) -> str:
    done = subprocess.run(["git", *args], cwd=repo, env={**os.environ, **GIT_ENV}, input=stdin, capture_output=True,
                          text=True, check=False, timeout=60)
    if done.returncode != 0:
        raise SetupError(f"git {' '.join(args)} exited {done.returncode}: {done.stderr.strip()}")
    return done.stdout.strip()


def describe_nearer_fleet_tag(work: Path) -> str | None:
    """G10's experiment: v1.0.0, one commit, then the nearer fleet/v0.2.0 (both annotated). The check's own describe
    command (DESCRIBE, which describe-match requires in the Makefile) prints v1.0.0-1-g<sha>; without --match the
    same repository prints the fleet tag, which is the premise. Plumbing only, so no hook runs."""

    repo = work / "describe"
    repo.mkdir()
    git(repo, "init", "-q")
    git(repo, "symbolic-ref", "HEAD", "refs/heads/main")
    (repo / "f.txt").write_text("one\n", encoding="utf-8")
    git(repo, "add", "f.txt")
    tree = git(repo, "write-tree")
    first = git(repo, "commit-tree", tree, stdin="first\n")
    git(repo, "update-ref", "refs/heads/main", first)
    git(repo, "tag", "-a", "v1.0.0", "-F", "-", first, stdin="v1.0.0\n")
    second = git(repo, "commit-tree", tree, "-p", first, stdin="second\n")
    git(repo, "update-ref", "refs/heads/main", second)
    git(repo, "tag", "-a", "fleet/v0.2.0", "-F", "-", second, stdin="fleet/v0.2.0\n")
    argv = shlex.split(load_check().DESCRIBE)
    if argv[:2] != ["git", "describe"]:
        return f"DESCRIBE is not a git describe command: {argv}"
    got = git(repo, *argv[1:])
    premise = git(repo, "describe", "--tags", "--always", "--dirty")
    if premise != "fleet/v0.2.0":
        return f"the premise does not hold: without --match describe printed {premise!r}, want 'fleet/v0.2.0'"
    if not got.startswith("v1.0.0-1-g"):
        return f"{' '.join(argv)} printed {got!r}, want v1.0.0-1-g<sha> past the nearer fleet/v0.2.0"
    return None


UNRELEASED = "changelog-unreleased"
ENTRY_V030 = "## v0.3.0\n\nNew packages. The other engine's packages present are unstable, unreleased:\n\n"


def with_entry(root: Path, listed: list[str]) -> None:
    """A fleet/v0.3.0 entry above v0.2.0 whose unstable, unreleased list names listed."""

    items = "".join(f"* `{p}`\n" for p in listed)
    text = (root / "fleet/CHANGELOG.md").read_text(encoding="utf-8")
    write(root, "fleet/CHANGELOG.md", text.replace("## v0.2.0", ENTRY_V030 + items + "\n## v0.2.0", 1))


def engine_packages(root: Path, engine: str, rels: list[str]) -> None:
    for rel in rels:
        base = rel.rsplit("/", 1)[-1]
        write(root, f"fleet/{engine}/{rel}/{base}.go" if rel else f"fleet/{engine}/{engine}.go",
              f"package {base if rel else engine}\n")


def commit_and_tag(root: Path, tag: bool) -> None:
    """Commit the whole stand-in tree and, when tag is true, tag it fleet/v0.3.0: plumbing only, so no hook runs."""

    git(root, "init", "-q")
    git(root, "add", "-A")
    tree = git(root, "write-tree")
    commit = git(root, "commit-tree", tree, stdin="stand-in\n")
    git(root, "update-ref", "refs/heads/main", commit)
    git(root, "symbolic-ref", "HEAD", "refs/heads/main")
    if tag:
        git(root, "tag", "fleet/v0.3.0", commit)


def unreleased(args: list[str], mutate: Callable[[Path], None], want_ok: bool, reason: str = "",
               after: Callable[[Path], None] | None = None, tag: bool = True) -> Test:
    """K2 (0044-MADR): run changelog-unreleased with args over a mutated stand-in tree, committed and tagged
    fleet/v0.3.0 (record pass 28: the check reads the tag), then changed in the working tree only by after."""

    def run(work: Path) -> str | None:
        root = work / "repo"
        good_tree(root)
        mutate(root)
        commit_and_tag(root, tag)
        if after is not None:
            after(root)
        argv = [sys.executable, str(CHECK), "--root", str(root), "--case", UNRELEASED, *args]
        done = subprocess.run(argv, capture_output=True, text=True, check=False, timeout=900)
        lines = done.stdout.splitlines()
        if want_ok:
            if done.returncode != 0 or f"ok {UNRELEASED}" not in lines:
                return f"exit {done.returncode}, want 0 and ok {UNRELEASED}: {done.stdout.strip()!r}"
            return None
        fails = [line for line in lines if line.startswith(f"FAIL {UNRELEASED}:")]
        if done.returncode != 1 or not any(reason in line for line in fails):
            return f"exit {done.returncode}, want 1 and a FAIL {UNRELEASED} line with {reason!r}: {done.stdout.strip()!r}"
        return None

    return run


def cssa_present(root: Path) -> None:
    engine_packages(root, "cssa", ["", "logs", "internal/core"])


def hfsc_present(root: Path) -> None:
    engine_packages(root, "hfsc", ["", "wire"])


CSSA_ALL = ["fleet/cssa", "fleet/cssa/internal/core", "fleet/cssa/logs"]


def rewrite_entry(root: Path, listed: list[str]) -> None:
    """The working tree's fleet/CHANGELOG.md, rewritten with a fleet/v0.3.0 entry that lists listed."""

    write(root, "fleet/CHANGELOG.md", CHANGELOG)
    with_entry(root, listed)


def unreleased_default_skips(work: Path) -> str | None:
    """The default run (CI's, no options) neither fails nor claims the case: it prints a skip line for it."""

    root = work / "repo"
    good_tree(root)
    cssa_present(root)
    done = run_check(root, [])
    skips = [line for line in done.stdout.splitlines() if line.startswith(f"skip {UNRELEASED}:")]
    if done.returncode != 0 or len(skips) != 1 or f"ok {UNRELEASED}" in done.stdout.splitlines():
        return f"exit {done.returncode}, want 0 and one skip line: {done.stdout.strip()!r}"
    return None


TAG = ["--version", "fleet/v0.3.0"]


def earlier_entry(root: Path, body: str) -> None:
    """The fleet/v0.2.0 entry, below the tag's, gains body (0046-MADR row K5)."""

    text = (root / "fleet/CHANGELOG.md").read_text(encoding="utf-8")
    write(root, "fleet/CHANGELOG.md", text.replace("## v0.2.0\n", "## v0.2.0\n\n" + body + "\n", 1))


RELEASED_HFSC = "Adds HFSC:\n\n- `fleet/hfsc`: the engine.\n- `fleet/hfsc/wire`: its wire.\n"
UNSTABLE_HFSC = "The other engine's packages are unstable, unreleased:\n\n- `fleet/hfsc`\n- `fleet/hfsc/wire`\n"


def test_changelog_unreleased_skips_released() -> dict[str, Test]:
    """0046-MADR row K5: changelog-unreleased demands only the other engine's packages no earlier fleet/v* entry
    released. An earlier entry that released fleet/hfsc lets the tag's entry list none; one that listed it only as
    unstable, unreleased keeps it demanded; with no earlier mention every present package is demanded (K2)."""

    return {
        "unreleased-skips-released": unreleased(
            [*TAG, "--engine", "cssa"],
            lambda r: (hfsc_present(r), earlier_entry(r, RELEASED_HFSC), with_entry(r, [])), True),
        "unreleased-unstable-earlier-still-demanded": unreleased(
            [*TAG, "--engine", "cssa"],
            lambda r: (hfsc_present(r), earlier_entry(r, UNSTABLE_HFSC), with_entry(r, [])),
            False, "fleet/hfsc/wire"),
        "unreleased-no-earlier-demands-all": unreleased(
            [*TAG, "--engine", "cssa"], lambda r: (hfsc_present(r), with_entry(r, [])), False, "fleet/hfsc/wire"),
    }


TESTS: dict[str, Test] = {
    "good-tree": good,
    "unreleased-hfsc-omits-cssa": unreleased(
        [*TAG, "--engine", "hfsc"], lambda r: (cssa_present(r), with_entry(r, ["fleet/cssa", "fleet/cssa/logs"])),
        False, "fleet/cssa/internal/core"),
    "unreleased-hfsc-ok": unreleased(
        [*TAG, "--engine", "hfsc"],
        lambda r: (cssa_present(r), with_entry(r, ["fleet/cssa", "fleet/cssa/internal/core", "fleet/cssa/logs"])), True),
    "unreleased-cssa-omits-hfsc": unreleased(
        [*TAG, "--engine", "cssa"], lambda r: (hfsc_present(r), cssa_present(r), with_entry(r, ["fleet/hfsc"])),
        False, "fleet/hfsc/wire"),
    "unreleased-cssa-ok": unreleased(
        [*TAG, "--engine", "cssa"], lambda r: (hfsc_present(r), with_entry(r, ["fleet/hfsc", "fleet/hfsc/wire"])), True),
    "unreleased-control-empty": unreleased([*TAG, "--engine", "hfsc"], lambda r: with_entry(r, []), True),
    "unreleased-engine-missing": unreleased(TAG, lambda r: with_entry(r, []), False, "--engine"),
    "unreleased-engine-unknown": unreleased([*TAG, "--engine", "abc"], lambda r: with_entry(r, []), False, "--engine"),
    "unreleased-version-missing": unreleased(["--engine", "hfsc"], lambda r: with_entry(r, []), False, "--version"),
    "unreleased-version-malformed": unreleased(["--version", "v0.3.0", "--engine", "hfsc"], lambda r: with_entry(r, []),
                                               False, "--version"),
    "unreleased-no-heading": unreleased([*TAG, "--engine", "hfsc"], cssa_present, False, "no heading for fleet/v0.3.0"),
    "unreleased-default-skips": unreleased_default_skips,
    # Record pass 28 (0044-MADR row K2): the tagged commit decides, never the working tree.
    "unreleased-reads-tagged-changelog": unreleased(
        [*TAG, "--engine", "hfsc"], lambda r: (cssa_present(r), with_entry(r, ["fleet/cssa", "fleet/cssa/logs"])),
        False, "fleet/cssa/internal/core", after=lambda r: rewrite_entry(r, CSSA_ALL)),
    "unreleased-ignores-untagged-package": unreleased(
        [*TAG, "--engine", "hfsc"], lambda r: (cssa_present(r), with_entry(r, CSSA_ALL)), True,
        after=lambda r: engine_packages(r, "cssa", ["export"])),
    "unreleased-tag-absent": unreleased(
        [*TAG, "--engine", "hfsc"], lambda r: (cssa_present(r), with_entry(r, CSSA_ALL)), False,
        "the tag fleet/v0.3.0 does not resolve", tag=False),
    **test_changelog_unreleased_skips_released(),
    "module-path-old": wants_fail("module-path", lambda r: edit(r, "fleet/go.mod", FLEET_MODULE, OLD_PATH),
                                  OLD_PATH),
    "module-path-missing": wants_fail("module-path", lambda r: (r / "fleet/go.mod").unlink(), "fleet/go.mod is absent"),
    "requires-core-pseudo": wants_fail(
        "requires-core-tag", lambda r: edit(r, "fleet/go.mod", "go-mcp-lib v0.1.0",
                                            "go-mcp-lib v0.1.1-0.20261213000000-ce43c6728f33"),
        "want a released"),
    "requires-core-prerelease": wants_fail(
        "requires-core-tag", lambda r: edit(r, "fleet/go.mod", "go-mcp-lib v0.1.0", "go-mcp-lib v0.2.0-rc.1"),
        "want a released"),
    "requires-core-absent": wants_fail(
        "requires-core-tag", lambda r: edit(r, "fleet/go.mod", "require github.com/maccavelli/go-mcp-lib v0.1.0\n", ""),
        "0 times"),
    "no-replace-line": wants_fail(
        "no-replace", lambda r: write(r, "fleet/go.mod", FLEET_GO_MOD + "\nreplace github.com/maccavelli/go-mcp-lib => ../\n"),
        "replace directive"),
    "no-replace-block": wants_fail(
        "no-replace", lambda r: write(r, "fleet/go.mod", FLEET_GO_MOD + "\nreplace (\n\tgithub.com/maccavelli/go-mcp-lib => ../\n)\n"),
        "replace directive"),
    "no-host-import-required": wants_fail("no-host-import", host_import_with_require, f"{ROOT_MODULE}/internal/redact"),
    "no-host-import-unrequired": wants_fail("no-host-import", host_import_without_require, "exited"),
    "root-requires-fleet": wants_fail(
        "root-not-requiring-fleet", lambda r: write(r, "go.mod", f"module {ROOT_MODULE}\n\ngo 1.27.5\n\n"
                                                    f"require {FLEET_MODULE} v0.2.0\n"),
        "names the fleet module"),
    "no-old-path-import": wants_fail(
        "no-old-path", lambda r: edit(r, "fleet/stdio/stdio_test.go", f"\"{FLEET_MODULE}/stdio\"", f"\"{OLD_PATH}/stdio\""),
        "fleet/stdio/stdio_test.go:6"),
    "no-old-path-comment": wants_fail(
        "no-old-path", lambda r: edit(r, "fleet/doc.go", "(0048-MADR)", "(0016 FA16 option A)"), "FA16 option A"),
    "makefile-lint-leg-removed": wants_fail(
        "makefile-modules", lambda r: edit(r, "Makefile", "\tcd fleet && GOWORK=off $(GOLANGCI_LINT) run -c ../$(FLEET_LINT_CFG) ./...\n", ""),
        "lint: no fleet line"),
    "makefile-race-gowork-dropped": wants_fail(
        "makefile-modules", lambda r: edit(r, "Makefile", "cd fleet && CGO_ENABLED=1 GOWORK=off go test -race",
                                           "cd fleet && CGO_ENABLED=1 go test -race"),
        "race: no fleet line"),
    "describe-match-removed": wants_fail(
        "describe-match", lambda r: edit(r, "Makefile", "--tags --match 'v[0-9]*' --always", "--tags --always"),
        "--match"),
    "go-sdk-import": wants_fail("no-direct-go-sdk", sdk_import, "imports github.com/modelcontextprotocol/go-sdk/jsonrpc"),
    "go-sdk-import-tagged": wants_fail("no-direct-go-sdk", sdk_import_tagged,
                                       "imports github.com/modelcontextprotocol/go-sdk/jsonrpc"),
    "build-tag-unknown": wants_fail(
        "no-direct-go-sdk", lambda r: write(r, "fleet/stdio/zz_tag.go", "//go:build somenewtag\n\npackage stdio\n"),
        "somenewtag"),
    "go-work-present": wants_fail("no-go-work", lambda r: write(r, "go.work", "go 1.27.5\n\nuse (\n\t.\n\t./fleet\n)\n"),
                                  "go.work exists"),
    "changelog-short-sha": wants_fail("changelog-source", lambda r: edit(r, "fleet/CHANGELOG.md", SHA, SHA[:7]),
                                      "40-character"),
    "changelog-no-at-commit": wants_fail("changelog-source",
                                         lambda r: edit(r, "fleet/CHANGELOG.md", "module at commit\n", "module, commit\n"),
                                         "does not say"),
    "changelog-old-path": wants_fail("changelog-source",
                                     lambda r: edit(r, "fleet/CHANGELOG.md", "with no API change",
                                                    f"({OLD_PATH}) with no API change"),
                                     "old import path"),
    "changelog-old-path-no-old-path": wants_fail("no-old-path",
                                                 lambda r: edit(r, "fleet/CHANGELOG.md", "with no API change",
                                                                f"({OLD_PATH}) with no API change"),
                                                 "fleet/CHANGELOG.md"),
    "fleet-go-line-newer": wants_fail("fleet-go-line", lambda r: edit(r, "fleet/go.mod", "go 1.27.5", f"go {NEWER}"),
                                      f"fleet/go.mod says go {NEWER}, go.mod says go 1.27.5"),
    "fleet-go-line-toolchain": wants_fail("fleet-go-line",
                                          lambda r: edit(r, "fleet/go.mod", "go 1.27.5\n", f"go 1.27.5\n\ntoolchain go{NEWER}\n"),
                                          f"toolchain go{NEWER}"),
    "fleet-go-line-root-raised": wants_fail("fleet-go-line", lambda r: edit(r, "go.mod", "go 1.27.5", f"go {NEWER}"),
                                            f"fleet/go.mod says go 1.27.5, go.mod says go {NEWER}"),
    "fleet-go-line-missing": wants_fail("fleet-go-line", lambda r: (r / "fleet/go.mod").unlink(),
                                        "fleet/go.mod is absent"),
    # Pass 2 review: Go accepts an indented toolchain line, so the check must see one.
    "fleet-go-line-toolchain-indented": wants_fail(
        "fleet-go-line", lambda r: edit(r, "fleet/go.mod", "go 1.27.5\n", f"go 1.27.5\n\n  toolchain go{NEWER}\n"),
        f"toolchain go{NEWER}"),
    "fleet-go-line-toolchain-comment": wants_fail(
        "fleet-go-line", lambda r: edit(r, "fleet/go.mod", "go 1.27.5\n", f"go 1.27.5\n\ntoolchain go{NEWER} // pin\n"),
        f"toolchain go{NEWER}"),
    "fleet-go-line-short": wants_fail("fleet-go-line", lambda r: edit(r, "fleet/go.mod", "go 1.27.5\n", "go 1.27\n"),
                                      "fleet/go.mod says go 1.27, go.mod says go 1.27.5"),
    "fleet-go-line-no-go-line": wants_fail("fleet-go-line", lambda r: edit(r, "fleet/go.mod", "go 1.27.5\n\n", ""),
                                           "fleet/go.mod has 0 go lines"),
    # A trailing comment on the go line is not read as a go line: it fails closed, naming the count.
    "fleet-go-line-trailing-comment": wants_fail(
        "fleet-go-line", lambda r: edit(r, "fleet/go.mod", "go 1.27.5\n", "go 1.27.5 // pinned\n"),
        "fleet/go.mod has 0 go lines"),
    "fleet-go-line-root-no-go-line": wants_fail("fleet-go-line", lambda r: edit(r, "go.mod", "go 1.27.5\n", ""),
                                                "go.mod has 0 go lines"),
    "fleet-go-line-equal-ok": wants_ok("fleet-go-line", lambda r: edit(r, "fleet/go.mod", "go 1.27.5\n", "go 1.27.5 \n")),
    "go-list-not-json": go_list_not_json,
    "describe-nearer-fleet-tag": describe_nearer_fleet_tag,
}


def run_test(name: str) -> bool:
    with tempfile.TemporaryDirectory(prefix="fleet-boundary-") as scratch:
        try:
            why = TESTS[name](Path(scratch))
        except (SetupError, OSError, subprocess.SubprocessError) as exc:
            why = f"cannot run: {exc}"
    print(f"ok {name}" if why is None else f"FAIL {name}: {why}")
    return why is None


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--case", action="append", choices=sorted(TESTS), help="run only this test (repeatable)")
    args = parser.parse_args(argv)
    if not CHECK.is_file():
        print(f"FAIL setup: {CHECK} is absent")
        return 1
    results = [run_test(name) for name in (args.case or TESTS)]
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
