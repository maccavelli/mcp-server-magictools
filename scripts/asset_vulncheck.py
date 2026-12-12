#!/usr/bin/env python3
"""Scan each release asset with govulncheck -mode=binary and refuse linked vulnerable code.

docs/decisions/0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md, rows V1 to V6. For each of
the three platform assets (go_pin_check.ASSETS) in DIR:

1. `go tool nm <file>` (the Go named by GO_BIN, else go) must list runtime.main. An asset without a symbol table
   would make govulncheck report every advisory of an affected module at module precision (E10, V6), so it is a
   FAIL and is not scanned.
2. `govulncheck -mode=binary -show verbose <file>` (GOVULNCHECK_BIN, else govulncheck) in text form, with the
   default -scan symbol: never -json or -format, which always exit 0 (E9).
   - exit 0 and no Symbol Results advisory: ok; Package and Module Results advisories are informational and are
     written to $GITHUB_STEP_SUMMARY (stdout when it is unset);
   - exit 3 with Symbol Results advisories: each must be allowed by an unexpired entry of the allowlist, else FAIL;
   - exit 3 with no advisory parsed, or exit 0 with a Symbol Results advisory: FAIL (the exit and the output
     disagree);
   - any other exit: FAIL.

The allowlist (scripts/asset_vulncheck_allow.json, V5) is a JSON list of {"id": "GO-YYYY-NNNN", "row": "<a dated row
of 0045-MADR the owner ruled for this ID>", "expires": "YYYY-MM-DD"}; an entry allows its ID while the UTC date
(--today for tests) is on or before expires. An entry without a row naming 0045-MADR, without expires, or with a
malformed field fails the whole run. An asset is read, never executed.

Each asset prints `ok asset-vulncheck: <file>` or `FAIL asset-vulncheck: <file> <why>` and the run goes on. Exit 1
on any FAIL, 2 when govulncheck cannot be started, else 0.

    GOVULNCHECK_BIN=<path> python3 scripts/asset_vulncheck.py go-bin
"""

from __future__ import annotations

import argparse
import datetime as dt
import json
import os
import re
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parent
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from go_pin_check import ASSETS  # noqa: E402 - the one list of asset names (0042)

ALLOW_FILE = SCRIPTS / "asset_vulncheck_allow.json"
OSV_ID = re.compile(r"^GO-\d{4}-\d{4,}$")
SECTION = re.compile(r"^=== (Symbol|Package|Module) Results ===$")
ADVISORY = re.compile(r"^Vulnerability #\d+: (GO-\d{4}-\d{4,})\b")
DATE = re.compile(r"^\d{4}-\d{2}-\d{2}$")
SCAN_TIMEOUT = 600


class AllowlistError(ValueError):
    """The allowlist is malformed; the whole run fails."""


class ScannerMissing(RuntimeError):
    """govulncheck cannot be started."""


@dataclass(frozen=True)
class Entry:
    osv: str
    row: str
    expires: dt.date


def load_allowlist(path: Path) -> dict[str, Entry]:
    try:
        raw = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        raise AllowlistError(f"cannot read {path.name}: {exc}") from exc
    if not isinstance(raw, list):
        raise AllowlistError(f"{path.name} is not a JSON list")
    entries: dict[str, Entry] = {}
    for i, item in enumerate(raw):
        if not isinstance(item, dict) or set(item) != {"id", "row", "expires"}:
            raise AllowlistError(f"entry {i} must have exactly id, row and expires: {item!r}")
        osv, row, expires = item["id"], item["row"], item["expires"]
        if not isinstance(osv, str) or not OSV_ID.match(osv):
            raise AllowlistError(f"entry {i} id {osv!r} is not GO-YYYY-NNNN")
        if not isinstance(row, str) or "0045-MADR" not in row:
            raise AllowlistError(f"entry {i} row {row!r} names no row of 0045-MADR")
        if not isinstance(expires, str) or not DATE.match(expires):
            raise AllowlistError(f"entry {i} expires {expires!r} is not YYYY-MM-DD")
        try:
            when = dt.date.fromisoformat(expires)
        except ValueError as exc:
            raise AllowlistError(f"entry {i} expires {expires!r}: {exc}") from exc
        if osv in entries:
            raise AllowlistError(f"entry {i} repeats {osv}")
        entries[osv] = Entry(osv, row, when)
    return entries


def sections(text: str) -> dict[str, list[str]]:
    """The advisory IDs of each Results section of govulncheck's text output."""

    found: dict[str, list[str]] = {"Symbol": [], "Package": [], "Module": []}
    current: str | None = None
    for line in text.splitlines():
        heading = SECTION.match(line.strip())
        if heading:
            current = heading.group(1)
            continue
        advisory = ADVISORY.match(line.strip())
        if advisory and current is not None:
            found[current].append(advisory.group(1))
    return found


def has_symbol_table(go: str, asset: Path) -> bool:
    """`go tool nm` reads the file and must list runtime.main; it never runs the asset."""

    try:
        result = subprocess.run([go, "tool", "nm", str(asset)], capture_output=True, text=True, timeout=SCAN_TIMEOUT,
                                check=False)
    except (OSError, subprocess.TimeoutExpired):
        return False
    if result.returncode != 0:
        return False
    return any(line.split()[-1:] == ["runtime.main"] for line in result.stdout.splitlines())


def scan(govulncheck: str, asset: Path) -> subprocess.CompletedProcess[str]:
    try:
        return subprocess.run([govulncheck, "-mode=binary", "-show", "verbose", str(asset)], capture_output=True,
                              text=True, timeout=SCAN_TIMEOUT, check=False)
    except FileNotFoundError as exc:
        raise ScannerMissing(f"cannot start {govulncheck}: {exc}") from exc
    except PermissionError as exc:
        raise ScannerMissing(f"cannot start {govulncheck}: {exc}") from exc


def check_asset(name: str, directory: Path, govulncheck: str, go: str, allow: dict[str, Entry], today: dt.date,
                summary: list[str]) -> str | None:
    """Return why the asset fails, or None."""

    asset = directory / name
    if not asset.is_file():
        return "missing"
    if not has_symbol_table(go, asset):
        return "no symbol table"
    print(f"ok symbol-table: {name}")
    result = scan(govulncheck, asset)
    found = sections(result.stdout)
    informational = sorted(set(found["Package"] + found["Module"]))
    if informational:
        summary.append(f"- `{name}`: informational (not linked): {', '.join(informational)}")
    symbol = sorted(set(found["Symbol"]))
    if result.returncode == 0:
        return f"exit 0 with symbol-level advisories {symbol}: the exit and the output disagree" if symbol else None
    if result.returncode == 3:
        if not symbol:
            return "exit 3 with no advisory parsed: the exit and the output disagree"
        refused = [osv for osv in symbol if osv not in allow or today > allow[osv].expires]
        for osv in symbol:
            if osv not in refused:
                print(f"note asset-vulncheck: {name} allowed {osv} until {allow[osv].expires} ({allow[osv].row})")
        return " ".join(refused) if refused else None
    tail = (result.stdout + result.stderr).strip()[-300:]
    return f"exit {result.returncode}: {tail}"


def write_summary(lines: list[str]) -> None:
    if not lines:
        return
    text = "### govulncheck: informational advisories\n\n" + "\n".join(lines) + "\n"
    target = os.environ.get("GITHUB_STEP_SUMMARY")
    if target:
        with open(target, "a", encoding="utf-8") as handle:
            handle.write(text)
    else:
        print(text, end="")


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("directory", type=Path, help="the directory holding the release assets")
    parser.add_argument("--allow", type=Path, default=ALLOW_FILE, help=argparse.SUPPRESS)
    parser.add_argument("--today", type=dt.date.fromisoformat, help="the UTC date the allowlist is read at (tests)")
    args = parser.parse_args(argv)
    today = args.today or dt.datetime.now(dt.timezone.utc).date()
    govulncheck = os.environ.get("GOVULNCHECK_BIN") or "govulncheck"
    go = os.environ.get("GO_BIN") or "go"
    try:
        allow = load_allowlist(args.allow)
    except AllowlistError as exc:
        print(f"FAIL allowlist: {exc}")
        return 1
    failed = False
    summary: list[str] = []
    for name in ASSETS:
        try:
            why = check_asset(name, args.directory, govulncheck, go, allow, today, summary)
        except ScannerMissing as exc:
            print(f"FAIL asset-vulncheck: {exc}")
            return 2
        except Exception as exc:  # a timeout or any other error fails this asset, and the rest are still scanned
            why = f"{type(exc).__name__}: {exc}"
        if why:
            print(f"FAIL asset-vulncheck: {name} {why}")
            failed = True
        else:
            print(f"ok asset-vulncheck: {name}")
    write_summary(summary)
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
