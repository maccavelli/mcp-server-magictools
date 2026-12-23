#!/usr/bin/env python3
"""Offline tests for scripts/install.ps1.

docs/decisions/0027-MADR-make-the-installers-honour-the-canonical-release-contract.md
(D6, D11, D12). Each case serves a fixture release from a temporary directory
on 127.0.0.1, with a fixture GitHub release API beside it, runs the installer
once with PowerShell, and checks its exit status, what it installed, what it
printed, what it fetched and which Authorization headers the API received.
The fixture binary is a tiny Go program that writes a marker file when run;
every case checks the installer never ran it.

The API is passed with -ApiUrl only to an installer that declares that
parameter, so the cases can be run against an installer from before the API
step (they then fail on what is missing, not on an unknown parameter).

The iex-* cases run the installer as the documented one-liner does,
`irm <url> | iex` in one PowerShell process (MADR Amendment A2, D13). The
one-liner passes no parameters, so they serve a copy of the installer whose
default URLs point at the fixture server, and name the destination with
MCP_MAGICTOOLS_INSTALL_DIR.

Every case prints one line, `ok <case>`, `FAIL <case>: <why>` or
`SKIP <case>: <why>`, and the run goes on after a failure. It exits 1 when any
case failed, 2 when the harness cannot run, and 0 otherwise.

    python3 scripts/install_ps1_test.py [--shell pwsh|powershell]
                                         [--installer PATH] [--case NAME ...] [--work-pad N|LOW-HIGH]
    python3 scripts/install_ps1_test.py --self-test

PowerShell breaks a long message at the console width, so a phrase a case expects can arrive split over
two lines; the checks match against the output unwrapped (unwrap(), 0059-MADR-ignore-console-wrapping-in-the-powershell-installer-test.md).
--work-pad lengthens the scratch path, which moves where the break falls; --self-test checks the matching alone.
"""

from __future__ import annotations

import argparse
import os
import re
import shutil
import subprocess
import sys
import tempfile
import textwrap
import time
from collections.abc import Callable, Iterator
from contextlib import contextmanager
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any

from installer_fixtures import (
    API_PREFIX,
    IEX_PATH,
    PRODUCT,
    ApiFixture,
    InstallerShapeError,
    ShellNotFound,
    closed_port_url,
    iex_argv,
    iex_installer_text,
    powershell_argv,
    release_record,
    serve,
    sha256_hex,
)

VERSION = "9.9.9"
TAG = f"v{VERSION}"
CANONICAL = f"{PRODUCT}-windows-amd64.exe"
LEGACY = f"{PRODUCT}-windows-amd64-{VERSION}.exe"
TARGET = f"{PRODUCT}.exe"
PREEXISTING = b"PREEXISTING\n"
WRONG_HASH = "0" * 64
TOKEN = "fixture-token-must-not-be-printed"
RUN_TIMEOUT_SECONDS = 180
ANSI = re.compile(r"\x1b\[[0-9;?]*[A-Za-z]")
GUTTER = re.compile(r"^[ \t]*(?:\d+[ \t]*)?\|[ \t]?")
DECLARES_API_URL = re.compile(r"\[string\]\$ApiUrl\b")
ON_WINDOWS = os.name == "nt"
TOKEN_VARIABLES = ("GH_TOKEN", "GITHUB_TOKEN")
FALLBACK_WARNING = "could not be used"
# Run in the one-liner's session after the install: what the installer left behind (R32).
SESSION_PROBE = ("\"SESSION strict=$(try { $null = $mtNeverSet; 'off' } catch { 'on' }) "
                 "eap=$ErrorActionPreference "
                 "functions=$(@(Get-Command -CommandType Function -Name Write-Log,Select-ChecksumEntry,"
                 "Resolve-Release -ErrorAction SilentlyContinue).Count) "
                 "product=$(Test-Path variable:Product)\"")
CLEAN_SESSION = "SESSION strict=off eap=Continue functions=0 product=False"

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


@dataclass
class Release:
    """One fixture release, served at download/v<VERSION>/ and latest/download/."""

    binary: bytes
    manifest: list[tuple[str, str]]
    include_binary: bool = True

    def write(self, root: Path) -> dict[str, str]:
        """Write the release under root; return its assets as name -> SHA-256 hex."""
        text = "".join(f"{digest}  {name}\n" for digest, name in self.manifest).encode("ascii")
        for rel in (root / "download" / TAG, root / "latest" / "download"):
            rel.mkdir(parents=True, exist_ok=True)
            if self.include_binary:
                (rel / CANONICAL).write_bytes(self.binary)
            (rel / "SHA256SUMS").write_bytes(text)
        assets = {"SHA256SUMS": sha256_hex(text)}
        if self.include_binary:
            assets[CANONICAL] = sha256_hex(self.binary)
        return assets


def asset(record: dict[str, Any], name: str) -> dict[str, Any]:
    return next(a for a in record["assets"] if a["name"] == name)


# --------------------------------------------------------------------------- running


@dataclass
class Run:
    exit_code: int
    output: str
    install_dir: Path
    temp_dir: Path
    marker: Path
    requested: list[str]
    authorizations: list[str]

    def target_bytes(self) -> bytes | None:
        path = self.install_dir / TARGET
        return path.read_bytes() if path.exists() else None

    def final_line(self) -> str:
        lines = [ln for ln in self.output.splitlines() if ln.startswith("install: ")]
        return lines[-1] if lines else ""


def shell_argv(shell: str, installer: Path) -> list[str]:
    try:
        return powershell_argv(shell, installer)
    except ShellNotFound as exc:
        raise HarnessError(str(exc)) from exc


@dataclass
class Served:
    base_url: str
    api_url: str
    requested: list[str]
    api: ApiFixture


def run_installer(shell: str, installer: Path, case_dir: Path, served: Served, args: list[str],
                  env_extra: dict[str, str], use_install_dir: bool = True) -> Run:
    argv = shell_argv(shell, installer) + ["-BaseUrl", served.base_url]
    if DECLARES_API_URL.search(installer.read_text(encoding="utf-8")):
        argv += ["-ApiUrl", served.api_url]
    if use_install_dir:
        argv += ["-InstallDir", str(case_dir / "install")]
    return execute(argv + args, case_dir, served, env_extra)


def execute(argv: list[str], case_dir: Path, served: Served, env_extra: dict[str, str]) -> Run:
    """Run one PowerShell process with the case's isolated environment."""
    install_dir = case_dir / "install"
    temp_dir = case_dir / "tmp"
    temp_dir.mkdir(exist_ok=True)
    marker = case_dir / "executed.marker"
    env = dict(os.environ, NO_COLOR="1", PROCESSOR_ARCHITECTURE="AMD64", LOCALAPPDATA=str(case_dir / "localappdata"),
               TMPDIR=str(temp_dir), TEMP=str(temp_dir), TMP=str(temp_dir), MT_FIXTURE_MARKER=str(marker))
    for name in ("PROCESSOR_ARCHITEW6432", "MCP_MAGICTOOLS_INSTALL_DIR", *TOKEN_VARIABLES):
        env.pop(name, None)
    env.update(env_extra)
    proc = subprocess.run(argv, capture_output=True, text=True, env=env, timeout=RUN_TIMEOUT_SECONDS, check=False)
    output = ANSI.sub("", proc.stdout + proc.stderr)
    return Run(proc.returncode, output, install_dir, temp_dir, marker, list(served.requested),
               list(served.api.authorizations))


def run_one_liner(shell: str, installer: Path, root: Path, case_dir: Path, served: Served, whatif: bool) -> Run:
    """Serve a copy of the installer pointed at the fixture server and run it as `irm <url> | iex` (D13)."""
    text = iex_installer_text(installer.read_text(encoding="utf-8"), served.base_url, served.api_url)
    copy = root / IEX_PATH.lstrip("/")
    copy.parent.mkdir(parents=True, exist_ok=True)
    copy.write_text(text, encoding="utf-8")
    try:
        argv = iex_argv(shell, served.base_url + IEX_PATH, whatif=whatif, probe_session=SESSION_PROBE)
    except ShellNotFound as exc:
        raise HarnessError(str(exc)) from exc
    return execute(argv, case_dir, served, {"MCP_MAGICTOOLS_INSTALL_DIR": str(case_dir / "install")})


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
    reject_text: list[str] = field(default_factory=list)
    final_must_not_contain: list[str] = field(default_factory=list)
    include_binary: bool = True
    env: dict[str, str] = field(default_factory=dict)
    windows_only: bool = False
    api_record: Callable[[dict[str, Any]], None] | None = None
    api_status: int = 200
    api_headers: dict[str, str] = field(default_factory=dict)
    api_target: str = "fixture"  # fixture | unreachable | localhost
    extra: Callable[[Run], list[str]] | None = None
    custom: Callable[[Case, str, Path, Path, bytes], list[str]] | None = None


@contextmanager
def serve_case(case: Case, root: Path, assets: dict[str, str]) -> Iterator[Served]:
    """Serve the release under root with the case's fixture API."""
    record = release_record(TAG, assets)
    if case.api_record:
        case.api_record(record)
    api = ApiFixture(record=record, status=case.api_status, headers=dict(case.api_headers))
    with serve(root, api) as (base, requested):
        if case.api_target == "unreachable":
            api_url = closed_port_url()
        elif case.api_target == "localhost":
            api_url = base.replace("127.0.0.1", "localhost") + API_PREFIX
        else:
            api_url = base + API_PREFIX
        yield Served(base, api_url, requested, api)


def check_common(case: Case, run: Run, binary: bytes) -> list[str]:
    """Checks every case shares; returns the problems found."""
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
    flat = unwrap(run.output)
    for text in case.expect_text:
        if text not in flat:
            problems.append(f"output lacks {text!r}")
    for text in case.reject_text:
        if text in flat:
            problems.append(f"output contains {text!r}")
    final = run.final_line()
    for text in case.final_must_not_contain:
        if text in final:
            problems.append(f"final line {final!r} contains {text!r}")
    if re.search(r"(?i)configure|service install", run.output):
        problems.append("output mentions configure or service install; the installer only places the binary")
    if TOKEN in run.output:
        problems.append("the API token appears in the output")
    if run.marker.exists():
        problems.append("the installer executed the binary it installs")
    leftovers = sorted(p.name for p in run.temp_dir.glob("magictools-install-*"))
    if leftovers:
        problems.append(f"temporary directories left behind: {leftovers}")
    if case.extra:
        problems += case.extra(run)
    return problems


def unwrap(output: str) -> str:
    """The output as one line, so a phrase PowerShell wrapped at the console width is still found whole.

    PowerShell's error view breaks a long message at the console width and puts a gutter (`| `, after
    an optional line number) in front of each line; where it breaks depends on the console width and on
    the length of the paths in the message, so a phrase can be split between any two words. The gutters
    go, each line is trimmed and the lines join with one space. A phrase must still appear, word for word
    and in order. 0059-MADR-ignore-console-wrapping-in-the-powershell-installer-test.md (W1 to W6).
    """
    lines = (GUTTER.sub("", line).strip() for line in output.splitlines())
    return re.sub(r"\s+", " ", " ".join(line for line in lines if line))


def with_output(problems: list[str], run: Run) -> list[str]:
    return problems + ([f"output was:\n{indent(run.output)}"] if problems else [])


def run_ordinary(case: Case, shell: str, installer: Path, case_dir: Path, binary: bytes) -> list[str]:
    root = case_dir / "srv"
    manifest = case.manifest(sha256_hex(binary)) if case.manifest else []
    assets = Release(binary, manifest, case.include_binary).write(root)
    if case.preexisting:
        (case_dir / "install").mkdir(parents=True, exist_ok=True)
        (case_dir / "install" / TARGET).write_bytes(PREEXISTING)
    with serve_case(case, root, assets) as served:
        run = run_installer(shell, installer, case_dir, served, case.args, case.env)
    return with_output(check_common(case, run, binary), run)


def run_reinstall(case: Case, shell: str, installer: Path, case_dir: Path, binary: bytes) -> list[str]:
    root = case_dir / "srv"
    assets = Release(binary, [(sha256_hex(binary), CANONICAL)]).write(root)
    with serve_case(case, root, assets) as served:
        first = run_installer(shell, installer, case_dir, served, ["-Version", VERSION], {})
        second = run_installer(shell, installer, case_dir, served, ["-Version", VERSION], {})
    problems = [f"first install: {p}" for p in check_common(case, first, binary)]
    problems += [f"reinstall: {p}" for p in check_common(case, second, binary)]
    prev = second.install_dir / f"{TARGET}.prev"
    if not prev.exists() or prev.read_bytes() != binary:
        problems.append("the reinstall kept no .prev copy of the previous binary")
    return with_output(problems, second)


def run_whatif(case: Case, shell: str, installer: Path, case_dir: Path, binary: bytes) -> list[str]:
    root = case_dir / "srv"
    assets = Release(binary, [(sha256_hex(binary), CANONICAL)]).write(root)
    with serve_case(case, root, assets) as served:
        run = run_installer(shell, installer, case_dir, served, ["-WhatIf"], {}, use_install_dir=False)
    problems = check_common(case, run, binary)
    if run.requested:
        problems.append(f"-WhatIf fetched {run.requested}")
    if "magictools" not in run.output or "Programs" not in run.output:
        problems.append("output does not name the default Programs\\magictools directory")
    if (case_dir / "localappdata").exists():
        problems.append("-WhatIf created the installation directory")
    return with_output(problems, run)


def run_prev_running(case: Case, shell: str, installer: Path, case_dir: Path, binary: bytes) -> list[str]:
    """R12: the previous binary, kept as .prev, is still running (Windows only)."""
    root = case_dir / "srv"
    assets = Release(binary, [(sha256_hex(binary), CANONICAL)]).write(root)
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
        with serve_case(case, root, assets) as served:
            run = run_installer(shell, installer, case_dir, served, ["-Version", VERSION], {})
    finally:
        child.kill()
        child.wait(timeout=30)
    return with_output(check_common(case, run, binary), run)


def run_iex(case: Case, shell: str, installer: Path, case_dir: Path, binary: bytes, whatif: bool = False) -> list[str]:
    """R32 and R34: the one-liner, against the case's release."""
    root = case_dir / "srv"
    manifest = case.manifest(sha256_hex(binary)) if case.manifest else good(sha256_hex(binary))
    assets = Release(binary, manifest).write(root)
    with serve_case(case, root, assets) as served:
        run = run_one_liner(shell, installer, root, case_dir, served, whatif)
    return with_output(check_common(case, run, binary), run)


def run_iex_whatif(case: Case, shell: str, installer: Path, case_dir: Path, binary: bytes) -> list[str]:
    """R33: the one-liner with $WhatIfPreference set fetches nothing but itself."""
    root = case_dir / "srv"
    assets = Release(binary, good(sha256_hex(binary))).write(root)
    with serve_case(case, root, assets) as served:
        run = run_one_liner(shell, installer, root, case_dir, served, whatif=True)
    problems = check_common(case, run, binary)
    fetched = [p for p in run.requested if p != IEX_PATH]
    if fetched:
        problems.append(f"under -WhatIf the installer fetched {fetched}")
    return with_output(problems, run)


def clean_session(run: Run) -> list[str]:
    """R32: the one-liner leaves the caller's session as it found it."""
    lines = [ln.strip() for ln in run.output.splitlines() if ln.startswith("SESSION ")]
    if lines != [CLEAN_SESSION]:
        return [f"after the one-liner the session reads {lines!r}, want [{CLEAN_SESSION!r}]"]
    return []


def indent(text: str) -> str:
    return "\n".join("       " + line for line in text.strip().splitlines()[-25:])


# --------------------------------------------------------------------------- case table


def good(digest: str) -> list[tuple[str, str]]:
    """The one correct manifest line for the fixture binary."""
    return [(digest, CANONICAL)]


def set_field(key: str, value: object) -> Callable[[dict[str, Any]], None]:
    def mutate(record: dict[str, Any]) -> None:
        record[key] = value
    return mutate


def drop_asset(name: str) -> Callable[[dict[str, Any]], None]:
    def mutate(record: dict[str, Any]) -> None:
        record["assets"] = [a for a in record["assets"] if a["name"] != name]
    return mutate


def set_asset(name: str, key: str, value: object) -> Callable[[dict[str, Any]], None]:
    def mutate(record: dict[str, Any]) -> None:
        if value is None:
            asset(record, name).pop(key, None)
        else:
            asset(record, name)[key] = value
    return mutate


def pre_canonical(record: dict[str, Any]) -> None:
    """A v1.0.3-shaped record: not immutable (MADR F12)."""
    record["tag_name"] = "v1.0.3"
    record["immutable"] = False


def fetched_from_tag_directory(run: Run) -> list[str]:
    """R19: both files come from the checked tag's directory, none from latest/download/."""
    problems = []
    if f"{API_PREFIX}/releases/latest" not in run.requested:
        problems.append(f"the API's latest release was not asked for (requests: {run.requested})")
    files = [p for p in run.requested if not p.startswith(API_PREFIX + "/")]
    if not files:
        problems.append("no release file was fetched")
    stray = [p for p in files if not p.startswith(f"/download/{TAG}/")]
    if stray:
        problems.append(f"fetched outside /download/{TAG}/: {stray}")
    return problems


def fetched_latest_after_fallback(run: Run) -> list[str]:
    files = [p for p in run.requested if not p.startswith(API_PREFIX + "/")]
    if not any(p.startswith("/latest/download/") for p in files):
        return [f"the fallback did not fetch from latest/download/ (requests: {run.requested})"]
    return []


def token_sent(run: Run) -> list[str]:
    if f"Bearer {TOKEN}" not in run.authorizations:
        return [f"the API received no bearer token (Authorization headers: {run.authorizations!r})"]
    return []


def token_not_sent(run: Run) -> list[str]:
    if not run.authorizations:
        return ["the API was never reached, so the foreign-host case proves nothing"]
    if any(run.authorizations):
        return ["the token was sent to a host other than api.github.com or 127.0.0.1"]
    return []


RATE_LIMITED = {"X-RateLimit-Remaining": "0", "X-RateLimit-Limit": "60"}


def build_cases() -> list[Case]:
    pinned = ["-Version", VERSION]
    return [
        Case("canonical-pinned", "R1", good, pinned, installs=True, expect_text=[f"{PRODUCT} {VERSION} installed"]),
        Case("canonical-latest", "R2", good, installs=True, final_must_not_contain=["windows-amd64"],
             expect_text=[f"{PRODUCT} {VERSION} installed"]),
        Case("legacy-pinned", "R3", lambda h: [(h, LEGACY)], pinned, installs=True,
             expect_text=[f"{PRODUCT} {VERSION} installed"]),
        Case("legacy-fallback", "R3", lambda h: [(h, LEGACY)], pinned, installs=True, api_status=403,
             api_headers=RATE_LIMITED, expect_text=[f"{PRODUCT} {VERSION} installed", FALLBACK_WARNING]),
        Case("both-forms", "R4", lambda h: [(h, CANONICAL), (h, LEGACY)], pinned, succeeds=False, installs=False,
             preexisting=True, expect_text=["ambiguous SHA256SUMS"]),
        Case("duplicate-canonical", "R5", lambda h: [(h, CANONICAL), (WRONG_HASH, CANONICAL)], pinned,
             succeeds=False, installs=False, preexisting=True, expect_text=["ambiguous SHA256SUMS"]),
        Case("decoy-only", "R6", lambda h: [(h, "x" + LEGACY)], pinned, succeeds=False, installs=False,
             expect_text=[f"no checksum entry for {CANONICAL}"]),
        Case("no-entry", "R7", lambda h: [], pinned, succeeds=False, installs=False,
             expect_text=[f"no checksum entry for {CANONICAL}"]),
        Case("malformed-hash", "R8", lambda h: [("deadbeef", CANONICAL)], pinned, succeeds=False, installs=False,
             expect_text=[f"malformed SHA256SUMS entry for {CANONICAL}"]),
        Case("mismatch", "R9", lambda h: [(WRONG_HASH, CANONICAL)], pinned, succeeds=False, installs=False,
             preexisting=True, expect_text=["checksum mismatch"]),
        Case("uppercase-hash", "R10", lambda h: [(h.upper(), CANONICAL)], pinned, installs=True),
        Case("reinstall", "R11", installs=True, custom=run_reinstall),
        Case("prev-running", "R12", succeeds=False, installs=False, preexisting=True,
             expect_text=["still running", "service stop", "update"], windows_only=True, custom=run_prev_running),
        Case("whatif", "R13", installs=None, custom=run_whatif),
        Case("download-missing", "R14", good, pinned, succeeds=False, installs=False, include_binary=False),
        Case("arm64-refused", "R15", good, pinned, succeeds=False, installs=False,
             env={"PROCESSOR_ARCHITECTURE": "ARM64"}, expect_text=["windows/arm64 is not a published target"]),
        # D11 and D12: the release API.
        Case("api-tag-directory", "R19", good, installs=True, extra=fetched_from_tag_directory),
        Case("api-not-immutable", "R21", good, pinned, succeeds=False, installs=False,
             api_record=set_field("immutable", False), expect_text=["is not immutable"]),
        Case("api-pre-canonical-pin", "R21", lambda h: [(h, f"{PRODUCT}-windows-amd64-1.0.3.exe")],
             ["-Version", "1.0.3"], succeeds=False, installs=False, api_record=pre_canonical,
             expect_text=["v1.0.3 is not immutable"]),
        Case("api-draft", "R22", good, pinned, succeeds=False, installs=False, api_record=set_field("draft", True),
             expect_text=["is a draft"]),
        Case("api-prerelease", "R22", good, pinned, succeeds=False, installs=False,
             api_record=set_field("prerelease", True), expect_text=["is a prerelease"]),
        Case("api-tag-missing", "R23", good, pinned, succeeds=False, installs=False, api_status=404,
             expect_text=[f"no release {TAG}"]),
        Case("api-asset-missing", "R24", good, pinned, succeeds=False, installs=False,
             api_record=drop_asset(CANONICAL), expect_text=[f"has no asset {CANONICAL}"]),
        Case("api-asset-not-uploaded", "R24", good, pinned, succeeds=False, installs=False,
             api_record=set_asset("SHA256SUMS", "state", "starter"), expect_text=["is not fully uploaded"]),
        Case("api-digest-mismatch", "R25", good, pinned, succeeds=False, installs=False, preexisting=True,
             api_record=set_asset(CANONICAL, "digest", f"sha256:{WRONG_HASH}"),
             expect_text=["does not match GitHub's digest"]),
        Case("api-digest-absent", "R26", good, pinned, installs=True, api_record=set_asset(CANONICAL, "digest", None),
             expect_text=[f"{PRODUCT} {VERSION} installed"], reject_text=[FALLBACK_WARNING, "GitHub's digest"]),
        Case("api-rate-limited", "R27", good, installs=True, api_status=403, api_headers=RATE_LIMITED,
             expect_text=[FALLBACK_WARNING, "SHA256SUMS check still applies", "the latest release"],
             final_must_not_contain=["windows-amd64"], extra=fetched_latest_after_fallback),
        Case("api-rate-limited-429", "R27", good, pinned, installs=True, api_status=429, api_headers=RATE_LIMITED,
             expect_text=[FALLBACK_WARNING, f"{PRODUCT} {VERSION} installed"]),
        Case("api-unreachable", "R28", good, pinned, installs=True, api_target="unreachable",
             expect_text=[FALLBACK_WARNING, f"{PRODUCT} {VERSION} installed"]),
        Case("api-server-error", "R29", good, pinned, succeeds=False, installs=False, api_status=500,
             expect_text=["the GitHub API answered 500"]),
        Case("api-forbidden", "R29", good, pinned, succeeds=False, installs=False, api_status=403,
             api_headers={"X-RateLimit-Remaining": "42"}, expect_text=["the GitHub API answered 403"]),
        Case("api-token-sent", "R30", good, pinned, installs=True, env={"GH_TOKEN": TOKEN}, extra=token_sent),
        Case("api-github-token-sent", "R30", good, pinned, installs=True, env={"GITHUB_TOKEN": TOKEN},
             extra=token_sent),
        Case("api-token-not-leaked", "R30", good, pinned, succeeds=False, installs=False, api_status=500,
             env={"GH_TOKEN": TOKEN}, extra=token_sent),
        Case("api-token-foreign-host", "R30", good, pinned, installs=True, api_target="localhost",
             env={"GH_TOKEN": TOKEN}, extra=token_not_sent),
        # D13: the documented one-liner, `irm <url> | iex`.
        Case("iex-latest", "R32", good, installs=True, expect_text=[f"{PRODUCT} {VERSION} installed"],
             extra=clean_session, custom=run_iex),
        Case("iex-whatif", "R33", installs=False, expect_text=["nothing was downloaded (-WhatIf)"],
             custom=run_iex_whatif),
        Case("iex-refused", "R34", lambda h: [(WRONG_HASH, CANONICAL)], succeeds=False, installs=False,
             expect_text=["checksum mismatch"], reject_text=["SESSION "], custom=run_iex),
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
    except InstallerShapeError as exc:
        problems = [str(exc)]
    except OSError as exc:
        problems = [f"{type(exc).__name__}: {exc}"]
    if problems:
        print(f"FAIL {case.name}: {case.row}: " + "; ".join(problems))
        return "FAIL"
    print(f"ok   {case.name}")
    return "ok"


WRAPPED_MESSAGE = ("cannot remove C:\\scratch\\install\\tool.exe.prev The previous tool is probably still running. "
                   "End it (log off, or run 'tool service stop'), or update an installed service with "
                   "'tool update'. Nothing was replaced.")
# What PowerShell printed on a Windows laptop: the break fell between "service" and "stop'" (paths scrubbed).
CAPTURED_WRAP = (
    "       Exception: C:\\work\\scripts\\install.ps1:322\n"
    "       Line |\n"
    "        322 |                          throw @\"\n"
    "            |                          ~~~~~~~~\n"
    "            | cannot remove\n"
    "            | C:\\scratch\\install\\tool.exe.prev The\n"
    "            | previous tool is probably still running. End it (log off, or run 'tool service\n"
    "            | stop'), or update an installed service with 'tool update'. Nothing was replaced.\n")
PHRASES = ("still running", "service stop", "update")


def wrapped_like_powershell(message: str, width: int) -> str:
    """The message broken at width on word boundaries behind a `| ` gutter, as the error view prints it."""
    body = textwrap.wrap(message, width=width, break_long_words=False, break_on_hyphens=False)
    return "".join(f"            | {line}\n" for line in body)


def self_test() -> int:
    """W1 to W6 without PowerShell: unwrap() finds a wrapped phrase and still requires it."""
    failures = 0

    def check(name: str, ok: bool, why: str) -> None:
        nonlocal failures
        print(f"ok   {name}" if ok else f"FAIL {name}: {why}")
        failures += 0 if ok else 1

    lacking = [width for width in range(12, 140)
               if not all(p in unwrap(wrapped_like_powershell(WRAPPED_MESSAGE, width)) for p in PHRASES)]
    check("self-wrap-widths", not lacking, f"a phrase is lost at widths {lacking}")
    broken = [width for width in range(12, 140)
              if "service stop" not in wrapped_like_powershell(WRAPPED_MESSAGE, width).replace("\n", "|")]
    check("self-wrap-splits", bool(broken), "no width in 12..139 splits 'service stop' across lines; the cases prove nothing")
    flat = unwrap(CAPTURED_WRAP)
    check("self-captured", all(p in flat for p in PHRASES), f"unwrapped: {flat!r}")
    check("self-captured-was-split", "service stop" not in CAPTURED_WRAP, "the captured sample no longer splits the phrase")
    check("self-absent-phrase", "service restart" not in flat and "stop service" not in flat,
          "a phrase that is not in the message was found")
    check("self-missing-phrase", not any(p in unwrap("install: done\n  | nothing here\n") for p in PHRASES),
          "output without the phrases was found to hold them")
    ordered = unwrap("  | zebra\n  | apple then\n  | apple\n  | zebra\n")
    check("self-word-order-kept", "zebra apple then apple zebra" == ordered,
          f"the words changed order or spacing: {ordered!r}")
    with tempfile.TemporaryDirectory() as tmp:
        wrapped = wrapped_like_powershell(WRAPPED_MESSAGE, 40) + "SESSION\n  | strict=on\n"
        run = Run(0, wrapped, Path(tmp) / "install", Path(tmp) / "tmp", Path(tmp) / "marker", [], [])
        run.temp_dir.mkdir()
        want = Case("self", "W1", expect_text=list(PHRASES))
        check("self-check-common-expect", check_common(want, run, b"") == [],
              f"check_common did not find wrapped phrases: {check_common(want, run, b'')}")
        reject = Case("self", "W3", reject_text=["SESSION strict=on"])
        got = check_common(reject, run, b"")
        check("self-check-common-reject", got == ["output contains 'SESSION strict=on'"],
              f"check_common did not reject a wrapped phrase: {got}")
        missing = Case("self", "W2", expect_text=["service restart"])
        got = check_common(missing, run, b"")
        check("self-check-common-missing", got == ["output lacks 'service restart'"], f"got {got}")
    for spec, want_pads in (("3", [3]), ("3-5", [3, 4, 5])):
        check(f"self-pad-{spec}", pad_list(spec) == want_pads, f"got {pad_list(spec)}")
    for spec in ("5-3", "x", "1-"):
        try:
            pad_list(spec)
            check(f"self-pad-refuses-{spec}", False, "no error")
        except ValueError:
            check(f"self-pad-refuses-{spec}", True, "")
    check("self-pad-exit-2", main(["--work-pad", "5-3"]) == 2, "main did not exit 2 on --work-pad 5-3")
    check("self-plain-lines-join", unwrap("install: a\ninstall: b\n") == "install: a install: b", "plain lines did not join")
    check("self-reject-wrapped", "SESSION strict=on" in unwrap("  | SESSION\n  | strict=on\n"),
          "a rejected phrase split over two lines was not found, so reject_text would pass on wrapped output")
    print(f"\n{failures} failed")
    return 1 if failures else 0


def pad_list(spec: str) -> list[int]:
    """`12` -> [12]; `0-30` -> [0, ..., 30]."""
    low, dash, high = spec.partition("-")
    first, last = int(low), int(high if dash else low)
    if first > last or first < 0:
        raise ValueError(spec)
    return list(range(first, last + 1))


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--shell", choices=("pwsh", "powershell"), default="pwsh")
    parser.add_argument("--installer", type=Path, default=Path(__file__).resolve().parent / "install.ps1")
    parser.add_argument("--case", action="append", default=[], help="run only this case (repeatable)")
    parser.add_argument("--work-pad", default="0", metavar="N|LOW-HIGH",
                        help="add N characters to the scratch path, so PowerShell wraps its messages at other words; "
                             "a range runs every case once per value")
    parser.add_argument("--self-test", action="store_true", help="test the wrapped-output matching; needs no PowerShell")
    args = parser.parse_args(argv)
    if args.self_test:
        return self_test()
    try:
        pads = pad_list(args.work_pad)
    except ValueError:
        print(f"FAIL harness: --work-pad {args.work_pad!r} is not N or LOW-HIGH with 0 <= LOW <= HIGH")
        return 2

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
        results: list[str] = []
        for pad in pads:
            base = work / ("p" * pad) if pad else work
            base.mkdir(exist_ok=True)
            if len(pads) > 1:
                print(f"-- work-pad {pad}")
            results += [run_case(c, args.shell, installer, base, binary) for c in cases]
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
