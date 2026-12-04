#!/usr/bin/env python3
"""Offline tests for scripts/install.ps1.

docs/decisions/0027-MADR-make-the-installers-honour-the-canonical-release-contract.md
(D6). Each case serves a fixture release from a temporary directory on
127.0.0.1, runs the installer once with PowerShell, and checks its exit
status, what it installed and what it printed. The fixture binary is a tiny Go
program that writes a marker file when run; every case checks the installer
never ran it.

Every case prints one line, `ok <case>`, `FAIL <case>: <why>` or
`SKIP <case>: <why>`, and the run goes on after a failure. It exits 1 when any
case failed, 2 when the harness cannot run, and 0 otherwise.

    python3 scripts/install_ps1_test.py [--shell pwsh|powershell]
                                         [--installer PATH] [--case NAME ...]
"""

from __future__ import annotations

import argparse
import hashlib
import http.server
import os
import re
import shutil
import subprocess
import sys
import tempfile
import threading
import time
from collections.abc import Callable, Iterator
from contextlib import contextmanager
from dataclasses import dataclass, field
from functools import partial
from pathlib import Path

PRODUCT = "mcp-server-magictools"
VERSION = "9.9.9"
CANONICAL = f"{PRODUCT}-windows-amd64.exe"
LEGACY = f"{PRODUCT}-windows-amd64-{VERSION}.exe"
TARGET = f"{PRODUCT}.exe"
PREEXISTING = b"PREEXISTING\n"
WRONG_HASH = "0" * 64
RUN_TIMEOUT_SECONDS = 180
ANSI = re.compile(r"\x1b\[[0-9;?]*[A-Za-z]")
ON_WINDOWS = os.name == "nt"

MARKER_PROGRAM = """package main

import "os"

// The installer must never run what it installs; if it does, this leaves a mark.
func main() {
\tif p := os.Getenv("MT_FIXTURE_MARKER"); p != "" {
\t\t_ = os.WriteFile(p, []byte("executed"), 0o600)
\t}
}
"""


class HarnessError(Exception):
    """The harness cannot run at all (no PowerShell, no Go, no installer)."""


# --------------------------------------------------------------------------- fixtures


def build_fixture_binary(workdir: Path) -> bytes:
    """Build the marker program for this host and return its bytes."""
    src = workdir / "marker"
    src.mkdir()
    (src / "main.go").write_text(MARKER_PROGRAM, encoding="utf-8")
    out = workdir / "fixture-bin"
    env = dict(os.environ, GOWORK="off", GOFLAGS="", CGO_ENABLED="0")
    try:
        subprocess.run(["go", "build", "-o", str(out), "main.go"], cwd=src, env=env,
                       capture_output=True, text=True, check=True, timeout=300)
    except FileNotFoundError as exc:
        raise HarnessError("go is not on PATH; it builds the fixture binary") from exc
    except subprocess.CalledProcessError as exc:
        raise HarnessError(f"cannot build the fixture binary: {exc.stderr.strip()}") from exc
    return out.read_bytes()


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


@dataclass
class Release:
    """One fixture release, served at download/v<VERSION>/ and latest/download/."""

    binary: bytes
    manifest: list[tuple[str, str]]
    include_binary: bool = True

    def write(self, root: Path) -> None:
        for rel in (root / "download" / f"v{VERSION}", root / "latest" / "download"):
            rel.mkdir(parents=True, exist_ok=True)
            if self.include_binary:
                (rel / CANONICAL).write_bytes(self.binary)
            text = "".join(f"{digest}  {name}\n" for digest, name in self.manifest)
            (rel / "SHA256SUMS").write_bytes(text.encode("ascii"))


class _QuietHandler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, format: str, *args: object) -> None:
        self.server.requested.append(self.path)  # type: ignore[attr-defined]


@contextmanager
def serve(root: Path) -> Iterator[tuple[str, list[str]]]:
    """Serve root on 127.0.0.1; yield the base URL and the list of paths requested."""
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), partial(_QuietHandler, directory=str(root)))
    server.requested = []  # type: ignore[attr-defined]
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        yield f"http://127.0.0.1:{server.server_address[1]}", server.requested  # type: ignore[attr-defined]
    finally:
        server.shutdown()
        server.server_close()


# --------------------------------------------------------------------------- running


@dataclass
class Run:
    exit_code: int
    output: str
    install_dir: Path
    temp_dir: Path
    marker: Path
    requested: list[str]

    def target_bytes(self) -> bytes | None:
        path = self.install_dir / TARGET
        return path.read_bytes() if path.exists() else None

    def final_line(self) -> str:
        lines = [ln for ln in self.output.splitlines() if ln.startswith("install: ")]
        return lines[-1] if lines else ""


def shell_argv(shell: str, installer: Path) -> list[str]:
    exe = shutil.which(shell)
    if not exe:
        raise HarnessError(f"{shell} is not on PATH")
    return [exe, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", str(installer)]


def run_installer(shell: str, installer: Path, case_dir: Path, base_url: str | None, requested: list[str],
                  args: list[str], env_extra: dict[str, str], use_install_dir: bool = True) -> Run:
    install_dir = case_dir / "install"
    temp_dir = case_dir / "tmp"
    temp_dir.mkdir(exist_ok=True)
    marker = case_dir / "executed.marker"
    argv = shell_argv(shell, installer)
    if base_url is not None:
        argv += ["-BaseUrl", base_url]
    if use_install_dir:
        argv += ["-InstallDir", str(install_dir)]
    argv += args
    env = dict(os.environ, NO_COLOR="1", PROCESSOR_ARCHITECTURE="AMD64", LOCALAPPDATA=str(case_dir / "localappdata"),
               TMPDIR=str(temp_dir), TEMP=str(temp_dir), TMP=str(temp_dir), MT_FIXTURE_MARKER=str(marker))
    env.pop("PROCESSOR_ARCHITEW6432", None)
    env.update(env_extra)
    proc = subprocess.run(argv, capture_output=True, text=True, env=env, timeout=RUN_TIMEOUT_SECONDS, check=False)
    output = ANSI.sub("", proc.stdout + proc.stderr)
    return Run(proc.returncode, output, install_dir, temp_dir, marker, list(requested))


# --------------------------------------------------------------------------- cases


@dataclass
class Case:
    """One installer run and what it must produce (MADR state-table row in `row`)."""

    name: str
    row: str
    manifest: Callable[[str], list[tuple[str, str]]] | None = None
    args: list[str] = field(default_factory=list)
    succeeds: bool = True
    installs: bool | None = None
    preexisting: bool = False
    expect_text: list[str] = field(default_factory=list)
    final_must_not_contain: list[str] = field(default_factory=list)
    include_binary: bool = True
    env: dict[str, str] = field(default_factory=dict)
    windows_only: bool = False
    custom: Callable[[Case, str, Path, Path, bytes], list[str]] | None = None


def check_common(case: Case, run: Run, binary: bytes) -> list[str]:
    """Checks every ordinary case shares; returns the problems found."""
    problems: list[str] = []
    if case.succeeds and run.exit_code != 0:
        problems.append(f"exit {run.exit_code}, want 0")
    if not case.succeeds and run.exit_code == 0:
        problems.append("exit 0, want a refusal")
    got = run.target_bytes()
    if case.installs is True and got != binary:
        problems.append("the fixture binary is not installed")
    if case.installs is False:
        want = PREEXISTING if case.preexisting else None
        if got != want:
            problems.append("the existing target changed" if case.preexisting else "something was installed")
    for text in case.expect_text:
        if text not in run.output:
            problems.append(f"output lacks {text!r}")
    final = run.final_line()
    for text in case.final_must_not_contain:
        if text in final:
            problems.append(f"final line {final!r} contains {text!r}")
    if re.search(r"(?i)configure|service install", run.output):
        problems.append("output mentions configure or service install; the installer only places the binary")
    if run.marker.exists():
        problems.append("the installer executed the binary it installs")
    leftovers = sorted(p.name for p in run.temp_dir.glob("magictools-install-*"))
    if leftovers:
        problems.append(f"temporary directories left behind: {leftovers}")
    return problems


def run_ordinary(case: Case, shell: str, installer: Path, case_dir: Path, binary: bytes) -> list[str]:
    root = case_dir / "srv"
    manifest = case.manifest(sha256_hex(binary)) if case.manifest else []
    Release(binary, manifest, case.include_binary).write(root)
    if case.preexisting:
        (case_dir / "install").mkdir(parents=True, exist_ok=True)
        (case_dir / "install" / TARGET).write_bytes(PREEXISTING)
    with serve(root) as (base, requested):
        run = run_installer(shell, installer, case_dir, base, requested, case.args, case.env)
    problems = check_common(case, run, binary)
    return problems + ([f"output was:\n{indent(run.output)}"] if problems else [])


def run_reinstall(case: Case, shell: str, installer: Path, case_dir: Path, binary: bytes) -> list[str]:
    root = case_dir / "srv"
    Release(binary, [(sha256_hex(binary), CANONICAL)]).write(root)
    with serve(root) as (base, requested):
        first = run_installer(shell, installer, case_dir, base, requested, ["-Version", VERSION], {})
        second = run_installer(shell, installer, case_dir, base, requested, ["-Version", VERSION], {})
    problems = [f"first install: {p}" for p in check_common(case, first, binary)]
    problems += [f"reinstall: {p}" for p in check_common(case, second, binary)]
    prev = second.install_dir / f"{TARGET}.prev"
    if not prev.exists() or prev.read_bytes() != binary:
        problems.append("the reinstall kept no .prev copy of the previous binary")
    return problems + ([f"reinstall output was:\n{indent(second.output)}"] if problems else [])


def run_whatif(case: Case, shell: str, installer: Path, case_dir: Path, binary: bytes) -> list[str]:
    root = case_dir / "srv"
    Release(binary, [(sha256_hex(binary), CANONICAL)]).write(root)
    with serve(root) as (base, requested):
        run = run_installer(shell, installer, case_dir, base, requested, ["-WhatIf"], {}, use_install_dir=False)
    problems = check_common(case, run, binary)
    if run.requested:
        problems.append(f"-WhatIf fetched {run.requested}")
    if "magictools" not in run.output or "Programs" not in run.output:
        problems.append("output does not name the default Programs\\magictools directory")
    if (case_dir / "localappdata").exists():
        problems.append("-WhatIf created the installation directory")
    return problems + ([f"output was:\n{indent(run.output)}"] if problems else [])


def run_prev_running(case: Case, shell: str, installer: Path, case_dir: Path, binary: bytes) -> list[str]:
    """R12: the previous binary, kept as .prev, is still running (Windows only)."""
    root = case_dir / "srv"
    Release(binary, [(sha256_hex(binary), CANONICAL)]).write(root)
    install_dir = case_dir / "install"
    install_dir.mkdir(parents=True)
    (install_dir / TARGET).write_bytes(PREEXISTING)
    prev = install_dir / f"{TARGET}.prev"
    # ping.exe runs for a minute without console input; the harness starts it and stops it itself.
    shutil.copyfile(Path(os.environ["SystemRoot"]) / "System32" / "PING.EXE", prev)
    child = subprocess.Popen([str(prev), "-n", "60", "127.0.0.1"], stdin=subprocess.DEVNULL,
                             stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
                             creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0))
    try:
        time.sleep(1.0)
        if child.poll() is not None:
            return [f"the stand-in for the running binary exited early ({child.returncode})"]
        with serve(root) as (base, requested):
            run = run_installer(shell, installer, case_dir, base, requested, ["-Version", VERSION], {})
    finally:
        child.kill()
        child.wait(timeout=30)
    problems = check_common(case, run, binary)
    return problems + ([f"output was:\n{indent(run.output)}"] if problems else [])


def indent(text: str) -> str:
    return "\n".join("       " + line for line in text.strip().splitlines()[-25:])


def good(digest: str) -> list[tuple[str, str]]:
    """The one correct manifest line for the fixture binary."""
    return [(digest, CANONICAL)]


def build_cases() -> list[Case]:
    return [
        Case("canonical-pinned", "R1", good, ["-Version", VERSION], installs=True,
             expect_text=[f"{PRODUCT} {VERSION} installed"]),
        Case("canonical-latest", "R2", good, installs=True,
             final_must_not_contain=["windows-amd64"], expect_text=["--version"]),
        Case("legacy-pinned", "R3", lambda h: [(h, LEGACY)], ["-Version", VERSION], installs=True,
             expect_text=[f"{PRODUCT} {VERSION} installed"]),
        Case("both-forms", "R4", lambda h: [(h, CANONICAL), (h, LEGACY)], ["-Version", VERSION],
             succeeds=False, installs=False, preexisting=True, expect_text=["ambiguous SHA256SUMS"]),
        Case("duplicate-canonical", "R5", lambda h: [(h, CANONICAL), (WRONG_HASH, CANONICAL)], ["-Version", VERSION],
             succeeds=False, installs=False, preexisting=True, expect_text=["ambiguous SHA256SUMS"]),
        Case("decoy-only", "R6", lambda h: [(h, "x" + LEGACY)], ["-Version", VERSION], succeeds=False,
             installs=False, expect_text=[f"no checksum entry for {CANONICAL}"]),
        Case("no-entry", "R7", lambda h: [], ["-Version", VERSION], succeeds=False, installs=False,
             expect_text=[f"no checksum entry for {CANONICAL}"]),
        Case("malformed-hash", "R8", lambda h: [("deadbeef", CANONICAL)], ["-Version", VERSION], succeeds=False,
             installs=False, expect_text=[f"malformed SHA256SUMS entry for {CANONICAL}"]),
        Case("mismatch", "R9", lambda h: [(WRONG_HASH, CANONICAL)], ["-Version", VERSION], succeeds=False,
             installs=False, preexisting=True, expect_text=["checksum mismatch"]),
        Case("uppercase-hash", "R10", lambda h: [(h.upper(), CANONICAL)], ["-Version", VERSION], installs=True),
        Case("reinstall", "R11", installs=True, custom=run_reinstall),
        Case("prev-running", "R12", succeeds=False, installs=False, preexisting=True,
             expect_text=["still running", "service stop", "update"], windows_only=True, custom=run_prev_running),
        Case("whatif", "R13", installs=None, custom=run_whatif),
        Case("download-missing", "R14", good, ["-Version", VERSION], succeeds=False, installs=False,
             include_binary=False),
        Case("arm64-refused", "R15", good, ["-Version", VERSION], succeeds=False, installs=False,
             env={"PROCESSOR_ARCHITECTURE": "ARM64"}, expect_text=["windows/arm64 is not a published target"]),
    ]


# --------------------------------------------------------------------------- main


def run_case(case: Case, shell: str, installer: Path, work: Path, binary: bytes) -> str:
    """Run one case and return its result word: ok, FAIL or SKIP."""
    if case.windows_only and not ON_WINDOWS:
        print(f"SKIP {case.name}: needs Windows ({case.row})")
        return "SKIP"
    case_dir = Path(tempfile.mkdtemp(prefix=f"{case.name}-", dir=work))
    try:
        runner = case.custom or run_ordinary
        problems = runner(case, shell, installer, case_dir, binary)
    except subprocess.TimeoutExpired:
        problems = [f"the installer ran past {RUN_TIMEOUT_SECONDS}s"]
    except OSError as exc:
        problems = [f"{type(exc).__name__}: {exc}"]
    if problems:
        print(f"FAIL {case.name}: {case.row}: " + "; ".join(problems))
        return "FAIL"
    print(f"ok   {case.name}")
    return "ok"


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--shell", choices=("pwsh", "powershell"), default="pwsh")
    parser.add_argument("--installer", type=Path, default=Path(__file__).resolve().parent / "install.ps1")
    parser.add_argument("--case", action="append", default=[], help="run only this case (repeatable)")
    args = parser.parse_args(argv)

    cases = build_cases()
    unknown = set(args.case) - {c.name for c in cases}
    if unknown:
        print(f"FAIL harness: unknown case {sorted(unknown)}")
        return 2
    if args.case:
        cases = [c for c in cases if c.name in args.case]
    installer = args.installer.resolve()
    if not installer.is_file():
        print(f"FAIL harness: no installer at {installer}")
        return 2

    work = Path(tempfile.mkdtemp(prefix="install-ps1-test-"))
    try:
        shell_argv(args.shell, installer)
        binary = build_fixture_binary(work)
        results = [run_case(c, args.shell, installer, work, binary) for c in cases]
    except HarnessError as exc:
        print(f"FAIL harness: {exc}")
        return 2
    finally:
        shutil.rmtree(work, ignore_errors=True)
    print(f"\n{results.count('ok')} passed, {results.count('FAIL')} failed, {results.count('SKIP')} skipped "
          f"({args.shell}, {installer.name})")
    return 1 if "FAIL" in results else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
