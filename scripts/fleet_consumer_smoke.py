#!/usr/bin/env python3
"""Build an external consumer of the fleet module, from the checkout or from a published tag (0048-MADR G7, P2).

docs/decisions/0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md, section 4 (G7) and section 7
(P2). The consumer is a temporary module outside the tree that imports every fleet package in PACKAGES (from
docs/decisions/0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md row F4, the eight public HFSC packages
too). Cases:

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

    python3 scripts/fleet_consumer_smoke.py [--fleet-dir fleet]
    python3 scripts/fleet_consumer_smoke.py --version fleet/v0.2.0
"""

from __future__ import annotations

import argparse
import json
import os
import re
import subprocess
import sys
import tempfile
import time
from collections.abc import Callable
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
FLEET_MODULE = "github.com/maccavelli/mcp-server-magictools/fleet"
# The fleet packages the consumer imports: the moved three, and from 0044's Phase P5 (its row F4) the eight public HFSC
# packages.
PACKAGES = ("diagnostics", "orchestrator", "stdio", "hfsc", "hfsc/wire", "hfsc/broker", "hfsc/remote", "hfsc/media",
            "hfsc/httpsrc", "hfsc/hfscmcp", "hfsc/hfsctest")
CONSUMER = "example.com/fleetconsumer"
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


def main_go() -> str:
    imports = "".join(f"\t_ \"{FLEET_MODULE}/{name}\"\n" for name in PACKAGES)
    return f"// Command fleetconsumer imports every fleet package.\npackage main\n\nimport (\n{imports})\n\nfunc main() {{}}\n"


def go_line(path: Path) -> str:
    try:
        match = GO_LINE.search(path.read_text(encoding="utf-8"))
    except OSError as exc:
        raise SmokeFailure(f"cannot read {path}: {exc}") from exc
    if not match:
        raise SmokeFailure(f"{path} has no go line")
    return match.group(1)


def build_and_list(consumer: Path, extra: dict[str, str]) -> None:
    must(["build", "./..."], consumer, extra)
    must(["vet", "./..."], consumer, extra)
    listed = set(must(["list", "-deps", "."], consumer, extra).split())
    missing = [name for name in PACKAGES if f"{FLEET_MODULE}/{name}" not in listed]
    if missing:
        raise SmokeFailure(f"the consumer's build does not list fleet packages {missing}")


def consumer_build(fleet_dir: Path) -> None:
    fleet_dir = fleet_dir.resolve()
    if not (fleet_dir / "go.mod").is_file():
        raise SmokeFailure(f"the replace target {fleet_dir} holds no go.mod")
    with tempfile.TemporaryDirectory(prefix="fleet-consumer-") as scratch:
        consumer = Path(scratch)
        (consumer / "go.mod").write_text(
            f"module {CONSUMER}\n\ngo {go_line(fleet_dir / 'go.mod')}\n\nrequire {FLEET_MODULE} v0.0.0\n\n"
            f"replace {FLEET_MODULE} => {fleet_dir.as_posix()}\n", encoding="utf-8")
        (consumer / "main.go").write_text(main_go(), encoding="utf-8")
        must(["mod", "tidy"], consumer, {})
        build_and_list(consumer, {})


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


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--fleet-dir", type=Path, default=ROOT / "fleet", help="consumer-build: the fleet module")
    parser.add_argument("--version", help="consumer-tagged: a tag of the form fleet/vX.Y.Z")
    args = parser.parse_args(argv)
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
