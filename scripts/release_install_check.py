#!/usr/bin/env python3
"""Release install gate: install a staged release with its own installers.

docs/decisions/0027-MADR-make-the-installers-honour-the-canonical-release-contract.md
(D10). Serves a staged release directory (the binaries, SHA256SUMS, install.sh
and install.ps1 the tag run is about to publish) on 127.0.0.1, or by path for
install.sh, runs the staged installer from that directory, pinned and
unpinned, into temporary directories, and checks that each installed file's
SHA-256 equals the staged SHA256SUMS entry for this platform's exact name. It
never runs the binaries.

For an install.ps1 that declares -ApiUrl (D11), the gate also serves a GitHub
release record built from the staged files (immutable, every asset uploaded,
with its SHA-256 digest) and points the installer at it: the tag is not
published yet, so the real API would answer 404.

install.ps1 also gets a third run, latest-iex: the documented one-liner,
`irm <url> | iex`, against a served copy whose default URLs point at the gate's
server (0027-MADR Amendment A2, D13).

Every run prints `ok <run>` or `FAIL <run>: <why>`, and the gate goes on after
a failure. It exits 1 when any run failed, 2 when it cannot run, and 0 when
every run passed.

    python3 scripts/release_install_check.py --release-dir DIR --version X.Y.Z
                                             --installer sh|ps1 [--shell pwsh|powershell]
"""

from __future__ import annotations

import argparse
import os
import platform
import re
import shutil
import subprocess
import sys
import tempfile
from dataclasses import dataclass
from pathlib import Path

from installer_fixtures import (
    API_PREFIX,
    IEX_PATH,
    PRODUCT,
    ApiFixture,
    InstallerShapeError,
    ShellNotFound,
    iex_argv,
    iex_installer_text,
    powershell_argv,
    release_record,
    serve,
    sha256_file,
)

RUN_TIMEOUT_SECONDS = 600
ANSI = re.compile(r"\x1b\[[0-9;?]*[A-Za-z]")
VERSION_PATTERN = re.compile(r"^\d+\.\d+\.\d+$")
DECLARES_API_URL = re.compile(r"\[string\]\$ApiUrl\b")


class GateError(Exception):
    """The gate cannot run (bad arguments, missing files, no shell)."""


@dataclass(frozen=True)
class Target:
    """What the installer under test installs on this host."""

    asset: str
    installed: str


def target_for(installer: str) -> Target:
    if installer == "ps1":
        return Target(f"{PRODUCT}-windows-amd64.exe", f"{PRODUCT}.exe")
    machine = platform.machine().lower()
    if sys.platform.startswith("linux") and machine in ("x86_64", "amd64"):
        return Target(f"{PRODUCT}-linux-amd64", PRODUCT)
    if sys.platform == "darwin" and machine in ("arm64", "aarch64"):
        return Target(f"{PRODUCT}-darwin-arm64", PRODUCT)
    raise GateError(f"install.sh has no published target for {sys.platform}/{machine}")


def manifest_hash(release_dir: Path, asset: str) -> str:
    """The single SHA256SUMS entry for asset, lowercased."""
    entries = []
    for line in (release_dir / "SHA256SUMS").read_text(encoding="ascii").splitlines():
        fields = line.split()
        if len(fields) == 2 and fields[1] == asset:
            entries.append(fields[0].lower())
    if len(entries) != 1:
        raise GateError(f"the staged SHA256SUMS lists {asset} {len(entries)} times, want exactly once")
    return entries[0]


def stage_served_tree(release_dir: Path, version: str, root: Path) -> None:
    """Lay the staged files out as a release host serves them, pinned and latest."""
    for rel in (root / "download" / f"v{version}", root / "latest" / "download"):
        shutil.copytree(release_dir, rel)


def run_sh(script: Path, root: Path, install_dir: Path, pinned: str | None) -> subprocess.CompletedProcess[str]:
    argv = ["sh", str(script)] + (["--version", pinned] if pinned else [])
    env = dict(os.environ, MC_TEST_BASE_URL=str(root), MCP_MAGICTOOLS_INSTALL_DIR=str(install_dir))
    env.pop("MCP_MAGICTOOLS_VERSION", None)
    return subprocess.run(argv, capture_output=True, text=True, env=env, timeout=RUN_TIMEOUT_SECONDS, check=False)


def run_ps1(script: Path, shell: str, base_url: str, install_dir: Path, temp_dir: Path,
            pinned: str | None) -> subprocess.CompletedProcess[str]:
    argv = powershell_argv(shell, script)
    argv += ["-BaseUrl", base_url, "-InstallDir", str(install_dir)] + (["-Version", pinned] if pinned else [])
    if DECLARES_API_URL.search(script.read_text(encoding="utf-8")):
        argv += ["-ApiUrl", base_url + API_PREFIX]
    return run_ps1_argv(argv, temp_dir, {})


def run_ps1_iex(script: Path, shell: str, base_url: str, root: Path, install_dir: Path,
                temp_dir: Path) -> subprocess.CompletedProcess[str]:
    """The one-liner: serve a copy pointed at this server and run `irm <url> | iex` (D13)."""
    copy = root / IEX_PATH.lstrip("/")
    copy.parent.mkdir(parents=True, exist_ok=True)
    copy.write_text(iex_installer_text(script.read_text(encoding="utf-8"), base_url, base_url + API_PREFIX),
                    encoding="utf-8")
    return run_ps1_argv(iex_argv(shell, base_url + IEX_PATH), temp_dir,
                        {"MCP_MAGICTOOLS_INSTALL_DIR": str(install_dir)})


def run_ps1_argv(argv: list[str], temp_dir: Path, env_extra: dict[str, str]) -> subprocess.CompletedProcess[str]:
    env = dict(os.environ, NO_COLOR="1", PROCESSOR_ARCHITECTURE="AMD64", TMPDIR=str(temp_dir), TEMP=str(temp_dir),
               TMP=str(temp_dir))
    for name in ("PROCESSOR_ARCHITEW6432", "GH_TOKEN", "GITHUB_TOKEN", "MCP_MAGICTOOLS_INSTALL_DIR"):
        env.pop(name, None)
    env.update(env_extra)
    return subprocess.run(argv, capture_output=True, text=True, env=env, timeout=RUN_TIMEOUT_SECONDS, check=False)


def judge(result: subprocess.CompletedProcess[str], installed: Path, want: str) -> list[str]:
    problems = []
    if result.returncode != 0:
        problems.append(f"the installer exited {result.returncode}")
    if not installed.is_file():
        problems.append(f"nothing was installed at {installed.name}")
    else:
        got = sha256_file(installed)
        if got != want:
            problems.append(f"installed SHA-256 {got} is not the SHA256SUMS entry {want}")
    if problems:
        tail = ANSI.sub("", result.stdout + result.stderr).strip().splitlines()[-12:]
        problems.append("output ended:\n" + "\n".join("       " + line for line in tail))
    return problems


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--release-dir", type=Path, required=True)
    parser.add_argument("--version", required=True)
    parser.add_argument("--installer", choices=("sh", "ps1"), required=True)
    parser.add_argument("--shell", choices=("pwsh", "powershell"), default="pwsh")
    args = parser.parse_args(argv)

    release_dir = args.release_dir.resolve()
    version = args.version.removeprefix("v")
    label = "sh" if args.installer == "sh" else f"ps1/{args.shell}"
    try:
        if not VERSION_PATTERN.match(version):
            raise GateError(f"version must be X.Y.Z (got {args.version})")
        script = release_dir / ("install.sh" if args.installer == "sh" else "install.ps1")
        if not script.is_file():
            raise GateError(f"the staged release has no {script.name}")
        target = target_for(args.installer)
        if not (release_dir / target.asset).is_file():
            raise GateError(f"the staged release has no {target.asset}")
        want = manifest_hash(release_dir, target.asset)
        if args.installer == "ps1":
            powershell_argv(args.shell, script)
    except (GateError, ShellNotFound, OSError) as exc:
        print(f"FAIL gate: {exc}")
        return 2

    work = Path(tempfile.mkdtemp(prefix="release-install-check-"))
    failed = False
    try:
        root = work / "srv"
        stage_served_tree(release_dir, version, root)
        staged = {p.name: sha256_file(p) for p in sorted(release_dir.iterdir()) if p.is_file()}
        api = ApiFixture(record=release_record(f"v{version}", staged))
        runs = [("pinned", version), ("latest", None)]
        if args.installer == "ps1":
            runs.append(("latest-iex", None))
        with serve(root, api) as (base_url, _requested):
            for name, pinned in runs:
                run_dir = work / name
                install_dir = run_dir / "install"
                temp_dir = run_dir / "tmp"
                temp_dir.mkdir(parents=True)
                try:
                    if args.installer == "sh":
                        result = run_sh(script, root, install_dir, pinned)
                    elif name == "latest-iex":
                        result = run_ps1_iex(script, args.shell, base_url, root, install_dir, temp_dir)
                    else:
                        result = run_ps1(script, args.shell, base_url, install_dir, temp_dir, pinned)
                    problems = judge(result, install_dir / target.installed, want)
                except subprocess.TimeoutExpired:
                    problems = [f"the installer ran past {RUN_TIMEOUT_SECONDS}s"]
                except (InstallerShapeError, ShellNotFound) as exc:
                    problems = [str(exc)]
                if problems:
                    failed = True
                    print(f"FAIL {label} {name}: " + "; ".join(problems))
                else:
                    print(f"ok   {label} {name} {target.asset}")
    finally:
        shutil.rmtree(work, ignore_errors=True)
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
