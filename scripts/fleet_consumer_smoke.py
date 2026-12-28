#!/usr/bin/env python3
"""Build an external consumer of the fleet module, from the checkout or from a published tag (0048-MADR G7, P2).

docs/decisions/0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md, section 4 (G7) and section 7
(P2). The consumer is a temporary module outside the tree that imports every fleet package in PACKAGES (from
docs/decisions/0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md row F4, the eight public HFSC packages
too, kept by hand; from docs/decisions/0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md row K7,
CSSA's public packages, read from the tree by tree_packages: every directory under fleet/cssa holding a non-test .go
file, with no internal, testdata, "." or "_" path element). Cases:

  consumer-build   (default) the consumer requires the fleet module with a replace to the checkout's fleet/
                   (--fleet-dir), then `go mod tidy`, `go build ./...` and `go vet ./...` succeed, and
                   `go list -deps .` names every package
  consumer-tagged  (--version fleet/vX.Y.Z) the tag is mapped to the module version vX.Y.Z (any other form is
                   refused before go runs); with no replace and no workspace, through the public proxy:
                   `go list -m <module>@vX.Y.Z` prints exactly `<module> vX.Y.Z`; `go list -m -retracted -json`
                   has no Retracted field; `go list -m -json <module>@latest` names vX.Y.Z or later, read once
                   and, when stale, once more after one wait of 300 seconds (stale twice is a FAIL); then the
                   consumer gets the version, builds, vets and lists every package

Every go command runs with GOWORK=off and GOFLAGS=-mod=mod; consumer-tagged also pins GOPROXY=https://proxy.golang.org,
GOSUMDB=sum.golang.org and empties GOPRIVATE, GONOPROXY and GONOSUMDB. GO_BIN names the go binary (default go). The
case prints `ok <case>` or `FAIL <case>: <why>`; exit 1 on FAIL, 0 on ok.

--list-packages --engine cssa prints the tree's public CSSA packages, one per line; --changelog-packages
fleet/vX.Y.Z (row Y6's read for K7) prints `ok changelog-packages`, or a FAIL naming the packages that entry of
fleet/CHANGELOG.md does not name. --pinned-core vX.Y.Z (0046-MADR row Y7) copies --fleet-dir to a temporary
directory, requires go-mcp-lib at that version there, checks `go list -m` selects it and builds fleet/cssa/cssamcp;
it prints `ok pinned-core` or a FAIL.

    python3 scripts/fleet_consumer_smoke.py [--fleet-dir fleet]
    python3 scripts/fleet_consumer_smoke.py --version fleet/v0.2.0
    python3 scripts/fleet_consumer_smoke.py --list-packages --engine cssa
    python3 scripts/fleet_consumer_smoke.py --changelog-packages fleet/v0.5.0
    python3 scripts/fleet_consumer_smoke.py --pinned-core v0.1.0
"""

from __future__ import annotations

import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
from collections.abc import Callable
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
FLEET = ROOT / "fleet"
FLEET_MODULE = "github.com/maccavelli/mcp-server-magictools/fleet"
# The fleet packages kept by hand: the moved three, and from 0044's Phase P5 (its row F4) the eight public HFSC
# packages.
HAND_PACKAGES = ("diagnostics", "orchestrator", "stdio", "hfsc", "hfsc/wire", "hfsc/broker", "hfsc/remote",
                 "hfsc/media", "hfsc/httpsrc", "hfsc/hfscmcp", "hfsc/hfsctest")
# Engines whose public packages are read from the tree, never kept by hand (0046-MADR row K7).
TREE_ENGINES = ("cssa",)


def tree_packages(fleet_root: Path, engine: str) -> list[str]:
    """0046-MADR row K7: sorted, the module-relative path of fleet/<engine> and of every directory under it that holds
    at least one .go file not ending _test.go, where no path element is internal or testdata and none starts with "."
    or "_". A directory of only _test.go files is test-only and left out. No Go toolchain is needed."""

    base = fleet_root / engine
    if not base.is_dir():
        return []
    found = set()
    for path in base.rglob("*.go"):
        rel = path.relative_to(fleet_root)
        parts = rel.parts[:-1]
        if path.name.endswith("_test.go") or not path.is_file():
            continue
        if any(p in ("internal", "testdata") or p.startswith((".", "_")) for p in parts):
            continue
        found.add("/".join(parts))
    return sorted(found)


def packages(fleet_root: Path) -> tuple[str, ...]:
    """The packages the consumer imports: the hand list plus each tree engine's public packages."""

    out = list(HAND_PACKAGES)
    for engine in TREE_ENGINES:
        out.extend(tree_packages(fleet_root, engine))
    return tuple(out)


# The checkout's list (Y4, K7): 14 CSSA packages at CSSA's tag.
PACKAGES = packages(FLEET)
CONSUMER = "example.com/fleetconsumer"
# Row Y7: cssamcp builds against the core tag v0.1.0 whatever fleet/go.mod requires.
GO_MCP_LIB = "github.com/maccavelli/go-mcp-lib"
PINNED_PACKAGE = "cssa/cssamcp"
TAG = re.compile(r"^fleet/(v(\d+)\.(\d+)\.(\d+))$")
SEMVER = re.compile(r"^v(\d+)\.(\d+)\.(\d+)$")
GO_LINE = re.compile(r"^go[ \t]+(\S+)[ \t]*$", re.MULTILINE)
LATEST_WAIT_SECONDS = 300
GO_TIMEOUT = 600
PROXY_ENV = {
    "GOPROXY": "https://proxy.golang.org",
    "GOSUMDB": "sum.golang.org",
    "GOPRIVATE": "",
    "GONOPROXY": "",
    "GONOSUMDB": "",
}


class SmokeFailure(Exception):
    """One step of the case failed; the message is the FAIL line's reason."""


def go_binary() -> str:
    return os.environ.get("GO_BIN") or "go"


def tag_to_version(tag: str) -> str | None:
    """fleet/vX.Y.Z to vX.Y.Z; None for any other form."""

    match = TAG.match(tag)
    return match.group(1) if match else None


def semver(version: str) -> tuple[int, int, int] | None:
    match = SEMVER.match(version)
    return (int(match.group(1)), int(match.group(2)), int(match.group(3))) if match else None


def go_env(extra: dict[str, str]) -> dict[str, str]:
    env = dict(os.environ)
    env.update({"GOWORK": "off", "GOFLAGS": "-mod=mod"})
    env.update(extra)
    return env


def run_go(args: list[str], cwd: Path, extra: dict[str, str]) -> subprocess.CompletedProcess[str]:
    try:
        return subprocess.run([go_binary(), *args], cwd=cwd, env=go_env(extra), capture_output=True, text=True,
                              check=False, timeout=GO_TIMEOUT)
    except (OSError, subprocess.SubprocessError) as exc:
        raise SmokeFailure(f"cannot run {go_binary()}: {exc}") from exc


def must(args: list[str], cwd: Path, extra: dict[str, str]) -> str:
    done = run_go(args, cwd, extra)
    if done.returncode != 0:
        tail = " | ".join(line.strip() for line in done.stderr.strip().splitlines()[-3:])
        raise SmokeFailure(f"`go {' '.join(args)}` exited {done.returncode}: {tail}")
    return done.stdout


def main_go(names: tuple[str, ...] = PACKAGES) -> str:
    imports = "".join(f"\t_ \"{FLEET_MODULE}/{name}\"\n" for name in names)
    return f"// Command fleetconsumer imports every fleet package.\npackage main\n\nimport (\n{imports})\n\nfunc main() {{}}\n"


ENTRY_HEADING = re.compile(r"^(#+)\s")


def changelog_entry(text: str, version: str) -> list[str] | None:
    """The lines under the heading naming version (vX.Y.Z), to the next heading of the same or a higher level."""

    lines = text.splitlines()
    for index, line in enumerate(lines):
        match = ENTRY_HEADING.match(line)
        if match and re.search(r"\b" + re.escape(version) + r"\b", line):
            level = len(match.group(1))
            out = []
            for follower in lines[index + 1:]:
                deeper = ENTRY_HEADING.match(follower)
                if deeper and len(deeper.group(1)) <= level:
                    break
                out.append(follower)
            return out
    return None


def changelog_missing_packages(text: str, tag: str, names: list[str]) -> list[str]:
    """Y6's CHANGELOG read for K7: the names the tag's entry does not mention as `fleet/<name>`. A tag with no entry
    misses every name."""

    version = tag_to_version(tag)
    entry = changelog_entry(text, version) if version else None
    if entry is None:
        return list(names)
    body = "\n".join(entry)
    return [name for name in names if f"`fleet/{name}`" not in body]


def go_line(path: Path) -> str:
    try:
        match = GO_LINE.search(path.read_text(encoding="utf-8"))
    except OSError as exc:
        raise SmokeFailure(f"cannot read {path}: {exc}") from exc
    if not match:
        raise SmokeFailure(f"{path} has no go line")
    return match.group(1)


def build_and_list(consumer: Path, extra: dict[str, str], names: tuple[str, ...] = PACKAGES) -> None:
    must(["build", "./..."], consumer, extra)
    must(["vet", "./..."], consumer, extra)
    listed = set(must(["list", "-deps", "."], consumer, extra).split())
    missing = [name for name in names if f"{FLEET_MODULE}/{name}" not in listed]
    if missing:
        raise SmokeFailure(f"the consumer's build does not list fleet packages {missing}")


def consumer_build(fleet_dir: Path) -> None:
    fleet_dir = fleet_dir.resolve()
    if not (fleet_dir / "go.mod").is_file():
        raise SmokeFailure(f"the replace target {fleet_dir} holds no go.mod")
    names = packages(fleet_dir)
    with tempfile.TemporaryDirectory(prefix="fleet-consumer-") as scratch:
        consumer = Path(scratch)
        (consumer / "go.mod").write_text(
            f"module {CONSUMER}\n\ngo {go_line(fleet_dir / 'go.mod')}\n\nrequire {FLEET_MODULE} v0.0.0\n\n"
            f"replace {FLEET_MODULE} => {fleet_dir.as_posix()}\n", encoding="utf-8")
        (consumer / "main.go").write_text(main_go(names), encoding="utf-8")
        must(["mod", "tidy"], consumer, {})
        build_and_list(consumer, {}, names)


def read_latest(consumer: Path) -> str:
    out = must(["list", "-m", "-json", f"{FLEET_MODULE}@latest"], consumer, PROXY_ENV)
    try:
        return str(json.loads(out).get("Version", ""))
    except json.JSONDecodeError as exc:
        raise SmokeFailure(f"`go list -m -json {FLEET_MODULE}@latest` printed no JSON: {exc}") from exc


def latest_is_current(version: str, wanted: tuple[int, int, int]) -> bool:
    parsed = semver(version)
    return parsed is not None and parsed >= wanted


def consumer_tagged(tag: str, sleep: Callable[[float], None] = time.sleep) -> None:
    version = tag_to_version(tag)
    if version is None:
        raise SmokeFailure(f"--version {tag!r} is not fleet/vX.Y.Z; refused before go runs")
    wanted = semver(version)
    if wanted is None:
        raise SmokeFailure(f"{version!r} is not vX.Y.Z")
    with tempfile.TemporaryDirectory(prefix="fleet-consumer-tagged-") as scratch:
        consumer = Path(scratch)
        (consumer / "go.mod").write_text(f"module {CONSUMER}\n\ngo {go_line(ROOT / 'go.mod')}\n", encoding="utf-8")
        line = must(["list", "-m", f"{FLEET_MODULE}@{version}"], consumer, PROXY_ENV).strip()
        if line != f"{FLEET_MODULE} {version}":
            raise SmokeFailure(f"`go list -m` printed {line!r}, want {FLEET_MODULE + ' ' + version!r}")
        info = must(["list", "-m", "-retracted", "-json", f"{FLEET_MODULE}@{version}"], consumer, PROXY_ENV)
        try:
            retracted = json.loads(info).get("Retracted")
        except json.JSONDecodeError as exc:
            raise SmokeFailure(f"`go list -m -retracted -json` printed no JSON: {exc}") from exc
        if retracted:
            raise SmokeFailure(f"{version} is retracted: {retracted}")
        first = read_latest(consumer)
        if not latest_is_current(first, wanted):
            sleep(LATEST_WAIT_SECONDS)
            second = read_latest(consumer)
            if not latest_is_current(second, wanted):
                raise SmokeFailure(f"@latest is {second!r} on the second read, after one {LATEST_WAIT_SECONDS} s wait "
                                   f"(first read {first!r}), want {version} or later")
        must(["get", f"{FLEET_MODULE}@{version}"], consumer, PROXY_ENV)
        (consumer / "main.go").write_text(main_go(), encoding="utf-8")
        build_and_list(consumer, PROXY_ENV)


def pinned_core(fleet_dir: Path, version: str) -> None:
    """Row Y7's pinned build: a copy of the fleet module requiring go-mcp-lib at version builds fleet/cssa/cssamcp,
    so cssamcp calls nothing newer than that core tag. The checkout is never written."""

    if semver(version) is None:
        raise SmokeFailure(f"--pinned-core {version!r} is not vX.Y.Z; refused before go runs")
    fleet_dir = fleet_dir.resolve()
    if not (fleet_dir / "go.mod").is_file():
        raise SmokeFailure(f"{fleet_dir} holds no go.mod")
    with tempfile.TemporaryDirectory(prefix="fleet-pinned-core-") as scratch:
        copy = Path(scratch) / "fleet"
        shutil.copytree(fleet_dir, copy, ignore=shutil.ignore_patterns(".git"))
        must(["mod", "edit", f"-require={GO_MCP_LIB}@{version}"], copy, {})
        line = must(["list", "-m", GO_MCP_LIB], copy, {}).strip()
        if line != f"{GO_MCP_LIB} {version}":
            raise SmokeFailure(f"`go list -m {GO_MCP_LIB}` printed {line!r} in the copy, want {GO_MCP_LIB + ' ' + version!r}")
        must(["build", "./" + PINNED_PACKAGE], copy, {"CGO_ENABLED": "0"})


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--fleet-dir", type=Path, default=ROOT / "fleet", help="consumer-build: the fleet module")
    parser.add_argument("--version", help="consumer-tagged: a tag of the form fleet/vX.Y.Z")
    parser.add_argument("--list-packages", action="store_true",
                        help="print the public packages of --engine in --fleet-dir, one per line (0046-MADR K7)")
    parser.add_argument("--engine", choices=TREE_ENGINES, help="with --list-packages: the engine")
    parser.add_argument("--changelog-packages", metavar="TAG",
                        help="Y6's read: the TAG entry of fleet/CHANGELOG.md names every --list-packages line")
    parser.add_argument("--pinned-core", metavar="VERSION",
                        help="pinned-core: build fleet/cssa/cssamcp in a copy of --fleet-dir requiring go-mcp-lib "
                             "VERSION (0046-MADR Y7)")
    args = parser.parse_args(argv)
    if args.pinned_core is not None:
        try:
            pinned_core(args.fleet_dir, args.pinned_core)
        except SmokeFailure as exc:
            print(f"FAIL pinned-core: {exc}")
            return 1
        print("ok pinned-core")
        return 0
    if args.list_packages:
        if args.engine is None:
            print("FAIL list-packages: --engine is required")
            return 1
        for name in tree_packages(args.fleet_dir, args.engine):
            print(name)
        return 0
    if args.changelog_packages is not None:
        try:
            text = (args.fleet_dir / "CHANGELOG.md").read_text(encoding="utf-8")
        except OSError as exc:
            print(f"FAIL changelog-packages: {exc}")
            return 1
        names = [n for engine in TREE_ENGINES for n in tree_packages(args.fleet_dir, engine)]
        missing = changelog_missing_packages(text, args.changelog_packages, names)
        if missing:
            print(f"FAIL changelog-packages: the {args.changelog_packages} entry does not name {missing}")
            return 1
        print("ok changelog-packages")
        return 0
    case = "consumer-tagged" if args.version is not None else "consumer-build"
    try:
        if args.version is not None:
            consumer_tagged(args.version)
        else:
            consumer_build(args.fleet_dir)
    except SmokeFailure as exc:
        print(f"FAIL {case}: {exc}")
        return 1
    print(f"ok {case}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
