#!/usr/bin/env python3
"""Tests for asset_vulncheck.py (0045-MADR V1 to V6), with stub govulncheck and go programs.

A stub govulncheck (GOVULNCHECK_BIN) records its argv and prints the case's fixture text with the case's exit; a
stub go (GO_BIN) answers `go tool nm` with or without runtime.main. The assets are small files that write a marker
if anything executes them; no real asset and no real scanner is used here. Cases: clean, informational,
unlisted, listed, expired, exit3-no-advisory, exit0-symbol, error-exit, missing-asset, govulncheck-missing,
no-json-or-format, never-executed, no-symbol-table, nm-error, allow-expired, allow-no-row, allow-no-expiry,
allow-bad-id. Each prints `ok <case>` or `FAIL <case>: <why>`; exit 1 on any FAIL.

    python3 scripts/asset_vulncheck_test.py [--case NAME]
"""

from __future__ import annotations

import argparse
import json
import os
import shlex
import subprocess
import sys
import tempfile
from collections.abc import Callable
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parent
SCRIPT = SCRIPTS / "asset_vulncheck.py"
ASSETS = ("mcp-server-magictools-linux-amd64", "mcp-server-magictools-darwin-arm64",
          "mcp-server-magictools-windows-amd64.exe")

HEADER = """Scanning your binary for known vulnerabilities...

Fetching vulnerabilities from the database...

Checking the binary against the vulnerabilities...

"""
NONE = "No vulnerabilities found.\n"


def advisory(n: int, osv: str) -> str:
    return (f"Vulnerability #{n}: {osv}\n    A summary\n  More info: https://pkg.go.dev/vuln/{osv}\n"
            f"  Module: example.com/vulnerable\n    Found in: example.com/vulnerable@v1.0.0\n"
            f"    Fixed in: example.com/vulnerable@v1.0.1\n\n")


def report(symbol: list[str] = (), package: list[str] = (), module: list[str] = ()) -> str:
    parts = [HEADER]
    for title, ids in (("Symbol", symbol), ("Package", package), ("Module", module)):
        parts.append(f"=== {title} Results ===\n\n")
        parts.append("".join(advisory(i, osv) for i, osv in enumerate(ids, 1)) if ids else NONE + "\n")
    return "".join(parts)


class Env:
    """A temporary directory with assets, stub programs, an allowlist and a summary file."""

    def __init__(self, root: Path) -> None:
        self.root = root
        self.assets = root / "assets"
        self.assets.mkdir()
        self.marker = root / "executed"
        self.argv_log = root / "argv.log"
        self.summary = root / "summary.md"
        self.allow = root / "allow.json"
        self.allow.write_text("[]", encoding="utf-8")
        self.outputs: dict[str, tuple[int, str]] = {}
        self.nm: dict[str, tuple[int, str]] = {}
        for name in ASSETS:
            path = self.assets / name
            path.write_text(f"#!/bin/sh\ntouch {shlex.quote(str(self.marker))}\n", encoding="utf-8")
            path.chmod(0o755)
            self.outputs[name] = (0, report())
            self.nm[name] = (0, "  4c1000 T runtime.main\n  4c2000 T main.main\n")

    def write_stubs(self) -> tuple[Path, Path]:
        table = self.root / "table.json"
        table.write_text(json.dumps({"scan": self.outputs, "nm": self.nm}), encoding="utf-8")
        stub = self.root / "stub.py"
        stub.write_text(f"""
import json, sys
from pathlib import Path
table = json.loads(Path({str(table)!r}).read_text())
with open({str(self.argv_log)!r}, "a") as log:
    log.write(json.dumps(sys.argv[1:]) + "\\n")
kind = sys.argv[1]
args = sys.argv[2:]
if kind == "go":
    if args[:2] != ["tool", "nm"]:
        print("unexpected go call", args, file=sys.stderr); sys.exit(9)
    code, text = table["nm"][Path(args[-1]).name]
else:
    code, text = table["scan"][Path(args[-1]).name]
sys.stdout.write(text)
sys.exit(code)
""", encoding="utf-8")
        govuln = self.root / "govulncheck"
        go = self.root / "go"
        for path, kind in ((govuln, "govulncheck"), (go, "go")):
            path.write_text(f"#!/bin/sh\nexec {shlex.quote(sys.executable)} {shlex.quote(str(stub))} {kind} \"$@\"\n",
                            encoding="utf-8")
            path.chmod(0o755)
        return govuln, go

    def run(self, *, govuln: Path | None = None, today: str = "2026-12-11") -> subprocess.CompletedProcess[str]:
        stub_govuln, go = self.write_stubs()
        env = dict(os.environ, GOVULNCHECK_BIN=str(govuln or stub_govuln), GO_BIN=str(go),
                   GITHUB_STEP_SUMMARY=str(self.summary))
        return subprocess.run([sys.executable, str(SCRIPT), str(self.assets), "--allow", str(self.allow), "--today",
                               today], capture_output=True, text=True, env=env, timeout=120, check=False)

    def allow_entries(self, entries: list[object]) -> None:
        self.allow.write_text(json.dumps(entries), encoding="utf-8")


LINUX = ASSETS[0]
ROW = "0045-MADR V5 (2026-12-11, the owner's ruling for GO-2026-9001)"


def expect(result: subprocess.CompletedProcess[str], code: int, *needles: str) -> str | None:
    output = result.stdout + result.stderr
    if result.returncode != code:
        return f"exit {result.returncode}, want {code}: {output[-600:]}"
    for needle in needles:
        if needle not in output:
            return f"{needle!r} not in output: {output[-600:]}"
    return None


def case_clean(e: Env) -> str | None:
    return expect(e.run(), 0, f"ok asset-vulncheck: {LINUX}")


def case_informational(e: Env) -> str | None:
    e.outputs[LINUX] = (0, report(package=["GO-2026-7052"], module=["GO-2026-7038"]))
    problem = expect(e.run(), 0, f"ok asset-vulncheck: {LINUX}")
    if problem:
        return problem
    summary = e.summary.read_text(encoding="utf-8") if e.summary.exists() else ""
    if "GO-2026-7052" not in summary or "GO-2026-7038" not in summary:
        return f"informational advisories not in the step summary: {summary!r}"
    return None


def case_unlisted(e: Env) -> str | None:
    e.outputs[LINUX] = (3, report(symbol=["GO-2026-9001"]))
    return expect(e.run(), 1, f"FAIL asset-vulncheck: {LINUX} GO-2026-9001")


def case_listed(e: Env) -> str | None:
    e.outputs[LINUX] = (3, report(symbol=["GO-2026-9001"]))
    e.allow_entries([{"id": "GO-2026-9001", "row": ROW, "expires": "2026-12-31"}])
    return expect(e.run(), 0, f"ok asset-vulncheck: {LINUX}", "allowed GO-2026-9001")


def case_expired(e: Env) -> str | None:
    e.outputs[LINUX] = (3, report(symbol=["GO-2026-9001"]))
    e.allow_entries([{"id": "GO-2026-9001", "row": ROW, "expires": "2026-12-10"}])
    return expect(e.run(), 1, f"FAIL asset-vulncheck: {LINUX} GO-2026-9001")


def case_exit3_no_advisory(e: Env) -> str | None:
    e.outputs[LINUX] = (3, report())
    return expect(e.run(), 1, f"FAIL asset-vulncheck: {LINUX}", "disagree")


def case_exit0_symbol(e: Env) -> str | None:
    e.outputs[LINUX] = (0, report(symbol=["GO-2026-9001"]))
    return expect(e.run(), 1, f"FAIL asset-vulncheck: {LINUX}", "disagree")


def case_error_exit(e: Env) -> str | None:
    e.outputs[LINUX] = (1, "govulncheck: fetching vulnerabilities: network unreachable\n")
    return expect(e.run(), 1, f"FAIL asset-vulncheck: {LINUX} exit 1")


def case_missing_asset(e: Env) -> str | None:
    (e.assets / LINUX).unlink()
    return expect(e.run(), 1, f"FAIL asset-vulncheck: {LINUX} missing", f"ok asset-vulncheck: {ASSETS[1]}")


def case_govulncheck_missing(e: Env) -> str | None:
    return expect(e.run(govuln=e.root / "no-such-govulncheck"), 2, "FAIL asset-vulncheck")


def case_no_json_or_format(e: Env) -> str | None:
    problem = expect(e.run(), 0)
    if problem:
        return problem
    calls = [json.loads(line) for line in e.argv_log.read_text(encoding="utf-8").splitlines()]
    scans = [c[1:] for c in calls if c[0] == "govulncheck"]  # each logged call is [kind, *argv]
    if len(scans) != len(ASSETS):
        return f"{len(scans)} scans, want {len(ASSETS)}: {scans}"
    for argv in scans:
        if any(a == "-json" or a.startswith("-format") or a.startswith("--format") for a in argv):
            return f"argv holds a format flag: {argv}"
        if "-mode=binary" not in argv or argv[argv.index("-show") + 1] != "verbose":
            return f"argv is not -mode=binary -show verbose: {argv}"
    return None


def case_never_executed(e: Env) -> str | None:
    problem = expect(e.run(), 0)
    if problem:
        return problem
    return "an asset was executed" if e.marker.exists() else None


def case_no_symbol_table(e: Env) -> str | None:
    e.nm[LINUX] = (0, "")
    result = e.run()
    problem = expect(result, 1, f"FAIL asset-vulncheck: {LINUX} no symbol table", f"ok asset-vulncheck: {ASSETS[1]}")
    if problem:
        return problem
    calls = [json.loads(line) for line in e.argv_log.read_text(encoding="utf-8").splitlines()]
    if any(c[0] == "govulncheck" and c[-1].endswith(LINUX) for c in calls):
        return "an asset without a symbol table was scanned"
    return None


def case_nm_error(e: Env) -> str | None:
    e.nm[LINUX] = (1, "go: nm: not an object file\n")
    return expect(e.run(), 1, f"FAIL asset-vulncheck: {LINUX} no symbol table")


def case_allow_expired(e: Env) -> str | None:
    e.outputs[LINUX] = (3, report(symbol=["GO-2026-9001"]))
    e.allow_entries([{"id": "GO-2026-9001", "row": ROW, "expires": "2026-12-11"}])
    problem = expect(e.run(today="2026-12-11"), 0, "allowed GO-2026-9001")
    if problem:
        return f"on the expiry date: {problem}"
    return expect(e.run(today="2026-12-12"), 1, f"FAIL asset-vulncheck: {LINUX} GO-2026-9001")


def case_allow_no_row(e: Env) -> str | None:
    e.allow_entries([{"id": "GO-2026-9001", "row": "a row of some other record", "expires": "2026-12-31"}])
    return expect(e.run(), 1, "FAIL allowlist:")


def case_allow_no_expiry(e: Env) -> str | None:
    e.allow_entries([{"id": "GO-2026-9001", "row": ROW}])
    return expect(e.run(), 1, "FAIL allowlist:")


def case_allow_bad_id(e: Env) -> str | None:
    e.allow_entries([{"id": "CVE-2026-1", "row": ROW, "expires": "2026-12-31"}])
    return expect(e.run(), 1, "FAIL allowlist:")


def case_scan_timeout(e: Env) -> str | None:
    """A scan that times out fails that asset with FAIL, and the other assets are still scanned (exit 1)."""
    import contextlib
    import importlib.util
    import io

    spec = importlib.util.spec_from_file_location("asset_vulncheck_under_test", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module  # the script's dataclass resolves its module through sys.modules
    spec.loader.exec_module(module)
    real_scan = module.scan

    def scan(govulncheck: str, asset: Path) -> subprocess.CompletedProcess[str]:
        if asset.name == LINUX:
            raise subprocess.TimeoutExpired([govulncheck], 1)
        return real_scan(govulncheck, asset)

    module.scan = scan
    stub_govuln, go = e.write_stubs()
    os.environ["GOVULNCHECK_BIN"], os.environ["GO_BIN"] = str(stub_govuln), str(go)
    os.environ["GITHUB_STEP_SUMMARY"] = str(e.summary)
    out = io.StringIO()
    try:
        with contextlib.redirect_stdout(out):
            code = module.main([str(e.assets), "--allow", str(e.allow), "--today", "2026-12-11"])
    except Exception as exc:  # noqa: BLE001 - the planted old behaviour: the run ends on the exception
        return f"the run ended on {type(exc).__name__}: {exc}"
    text = out.getvalue()
    for needle in (f"FAIL asset-vulncheck: {LINUX} TimeoutExpired", f"ok asset-vulncheck: {ASSETS[1]}"):
        if needle not in text:
            return f"{needle!r} not in output: {text[-600:]}"
    return None if code == 1 else f"exit {code}, want 1"


CASES: dict[str, Callable[[Env], str | None]] = {
    "scan-timeout": case_scan_timeout,
    "clean": case_clean,
    "informational": case_informational,
    "unlisted": case_unlisted,
    "listed": case_listed,
    "expired": case_expired,
    "exit3-no-advisory": case_exit3_no_advisory,
    "exit0-symbol": case_exit0_symbol,
    "error-exit": case_error_exit,
    "missing-asset": case_missing_asset,
    "govulncheck-missing": case_govulncheck_missing,
    "no-json-or-format": case_no_json_or_format,
    "never-executed": case_never_executed,
    "no-symbol-table": case_no_symbol_table,
    "nm-error": case_nm_error,
    "allow-expired": case_allow_expired,
    "allow-no-row": case_allow_no_row,
    "allow-no-expiry": case_allow_no_expiry,
    "allow-bad-id": case_allow_bad_id,
}


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--case", action="append", default=[], help="run only this case")
    args = parser.parse_args(argv)
    if os.name != "posix":
        print("FAIL harness: the stub programs are POSIX shell scripts")
        return 2
    names = args.case or list(CASES)
    failed = 0
    for name in names:
        with tempfile.TemporaryDirectory(prefix="asset-vulncheck-") as directory:
            try:
                problem = CASES[name](Env(Path(directory)))
            except Exception as exc:  # noqa: BLE001 - every case reports and the run goes on
                problem = f"{type(exc).__name__}: {exc}"
        if problem:
            print(f"FAIL {name}: {problem}")
            failed += 1
        else:
            print(f"ok {name}")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
