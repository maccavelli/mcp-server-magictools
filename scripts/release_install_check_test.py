#!/usr/bin/env python3
"""Tests for scripts/release_install_check.py, the release install gate.

docs/decisions/0027-PLAN-make-the-installers-honour-the-canonical-release-contract.md,
Phase 4. Each case stages a fixture release (fake binaries that are never run,
a SHA256SUMS over them, and an installer), runs the gate on it, and checks the
gate's verdict:

  gate-accepts-good-release            the current installers pass
  gate-refuses-pre-canonical-installer an installer from git history that cannot
                                       read canonical manifests fails the gate
                                       (install.ps1 at 21d6b4a, which v1.5.0
                                       shipped; install.sh at bcd1ac5)
  gate-checks-installed-hash           an installer with its checksum check
                                       removed installs a tampered binary, and
                                       the gate's own hash check fails it
  gate-runs-the-one-liner              install.ps1 as v1.5.1 shipped it (1b64528)
                                       installs when run as a file but not as
                                       `irm <url> | iex`, and the gate's
                                       latest-iex run fails it (ps1 only;
                                       0027-MADR Amendment A2, D13)

Every case prints `ok <case>/<installer>` or `FAIL <case>/<installer>: <why>`,
and the run goes on after a failure. It exits 1 when any case failed, 2 when it
cannot run, and 0 otherwise. Needs git history (the pre-canonical installers).

    python3 scripts/release_install_check_test.py [--installer sh|ps1 ...] [--shell pwsh|powershell]
"""

from __future__ import annotations

import argparse
import os
import shutil
import subprocess
import sys
import tempfile
from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path

from installer_fixtures import PRODUCT, sha256_hex

SCRIPTS = Path(__file__).resolve().parent
REPO = SCRIPTS.parent
GATE = SCRIPTS / "release_install_check.py"
VERSION = "9.9.9"
ASSETS = (f"{PRODUCT}-linux-amd64", f"{PRODUCT}-darwin-arm64", f"{PRODUCT}-windows-amd64.exe")
PRE_CANONICAL = {"ps1": ("21d6b4a", "scripts/install.ps1"), "sh": ("bcd1ac5", "scripts/install.sh")}
UNWRAPPED_PS1 = ("1b64528", "scripts/install.ps1")  # v1.5.1: runs as a file, fails under Invoke-Expression
CHECKSUM_CHECK = {
    "ps1": ("    Confirm-Checksum -Entry $entry -BinaryPath $download\n", ""),
    "sh": ('    if [ "$want" != "$got" ]; then', "    if false; then"),
}


class TestSetupError(Exception):
    """The test cannot stage its fixtures (no git history, a missing anchor)."""


def installer_name(installer: str) -> str:
    return "install.ps1" if installer == "ps1" else "install.sh"


def git_show(repo: Path, rev: str, path: str) -> str:
    try:
        out = subprocess.run(["git", "-C", str(repo), "show", f"{rev}:{path}"], capture_output=True,
                             text=True, check=True, timeout=60)
    except (OSError, subprocess.CalledProcessError) as exc:
        raise TestSetupError(f"cannot read {path} at {rev} from git history: {exc}") from exc
    return out.stdout


def stage(dest: Path, installer: str, script_text: str, tamper: bool = False) -> None:
    """Write a staged release: fake binaries, SHA256SUMS over them, and one installer."""
    dest.mkdir(parents=True)
    lines = []
    for asset in ASSETS:
        data = f"fixture {asset}, never run\n".encode()
        (dest / asset).write_bytes(data)
        lines.append(f"{sha256_hex(data)}  {asset}\n")
    (dest / "SHA256SUMS").write_text("".join(lines), encoding="ascii")
    if tamper:
        for asset in ASSETS:
            (dest / asset).write_bytes(b"tampered after SHA256SUMS was written\n")
    # Bytes, not text: text mode would turn LF into CRLF on Windows.
    (dest / installer_name(installer)).write_bytes(script_text.encode("utf-8"))


def current(installer: str, _history: Path) -> str:
    return (SCRIPTS / installer_name(installer)).read_text(encoding="utf-8")


def without_checksum_check(installer: str, history: Path) -> str:
    text = current(installer, history)
    anchor, replacement = CHECKSUM_CHECK[installer]
    if text.count(anchor) != 1:
        raise TestSetupError(f"the checksum-check anchor occurs {text.count(anchor)} times in "
                             f"{installer_name(installer)}, want 1")
    return text.replace(anchor, replacement, 1)


def pre_canonical(installer: str, history: Path) -> str:
    return git_show(history, *PRE_CANONICAL[installer])


def unwrapped(_installer: str, history: Path) -> str:
    return git_show(history, *UNWRAPPED_PS1)


@dataclass(frozen=True)
class Case:
    name: str
    script: Callable[[str, Path], str]  # (installer, history repository) -> installer text
    tamper: bool
    gate_passes: bool
    why: str = ""  # text the gate's output must contain when it fails the release
    installers: tuple[str, ...] = ("sh", "ps1")
    passing_runs: tuple[str, ...] = ()  # runs the gate's output must still report ok


CASES = (
    Case("gate-accepts-good-release", current, False, True),
    Case("gate-refuses-pre-canonical-installer", pre_canonical, False, False,
         "the installer exited"),
    Case("gate-checks-installed-hash", without_checksum_check, True, False, "is not the SHA256SUMS entry"),
    Case("gate-runs-the-one-liner", unwrapped, False, False, "latest-iex: the installer exited",
         installers=("ps1",), passing_runs=("pinned", "latest")),
)


def run_case(case: Case, installer: str, shell: str, work: Path, history: Path) -> bool | None:
    label = f"{case.name}/{installer}"
    if installer not in case.installers:
        return None
    try:
        release = work / label.replace("/", "-")
        stage(release, installer, case.script(installer, history), case.tamper)
    except TestSetupError as exc:
        print(f"FAIL {label}: {exc}")
        return False
    argv = [sys.executable, str(GATE), "--release-dir", str(release), "--version", VERSION,
            "--installer", installer, "--shell", shell]
    result = subprocess.run(argv, capture_output=True, text=True, timeout=1200, check=False)
    output = result.stdout + result.stderr
    if case.gate_passes and result.returncode != 0:
        print(f"FAIL {label}: the gate failed a good release (exit {result.returncode}):\n{output}")
        return False
    if not case.gate_passes and result.returncode != 1:
        print(f"FAIL {label}: the gate exited {result.returncode}, want 1 (a failed run):\n{output}")
        return False
    if case.why and case.why not in output:
        print(f"FAIL {label}: the gate's output lacks {case.why!r}:\n{output}")
        return False
    for run in case.passing_runs:
        if not any(line.startswith("ok") and f" {run} " in line + " " for line in output.splitlines()):
            print(f"FAIL {label}: the gate's {run!r} run did not pass, so the failure is not the one-liner's:\n{output}")
            return False
    print(f"ok   {label}")
    return True


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--installer", action="append", choices=("sh", "ps1"),
                        help="installer to test (repeatable; default: ps1, plus sh off Windows)")
    parser.add_argument("--shell", choices=("pwsh", "powershell"), default="pwsh")
    parser.add_argument("--history-repo", type=Path, default=REPO,
                        help="repository to read the pre-canonical installers from (default: this one)")
    args = parser.parse_args(argv)
    installers = args.installer or (["ps1"] if os.name == "nt" else ["sh", "ps1"])

    work = Path(tempfile.mkdtemp(prefix="release-install-check-test-"))
    try:
        ran = [run_case(case, installer, args.shell, work, args.history_repo)
               for installer in installers for case in CASES]
        results = [r for r in ran if r is not None]
    finally:
        shutil.rmtree(work, ignore_errors=True)
    print(f"\n{results.count(True)} passed, {results.count(False)} failed")
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
