#!/usr/bin/env python3
"""Tests for scripts/check_catalog_schemas.py, the read of Appendix A against the committed catalog documents.

docs/decisions/0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md, Phase CS1, row S8. Each
case builds a fixture tree in a temporary directory (the two MADRs and the committed documents, copied from this
repository, which is never written), applies one deliberate break, runs the script on it, and checks the verdict:
the unbroken copy passes, a broken one fails naming the document the break is in.

Every case prints `ok <case>` or `FAIL <case>: <why>`, and the run goes on after a failure. It exits 1 when any
case failed, 2 when it cannot run, and 0 otherwise. It runs under Python 3.9 and later.

    python3 scripts/check_catalog_schemas_test.py [--case NAME ...]
"""

from __future__ import annotations

import argparse
import json
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path
from typing import Callable, Optional

SCRIPTS = Path(__file__).resolve().parent
REPO = SCRIPTS.parent
CHECK = SCRIPTS / "check_catalog_schemas.py"
MADR_0046 = Path("docs/decisions/0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md")
MADR_0047 = Path("docs/decisions/0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md")
DOCS = Path("fleet/cssa/wire/schema/1")


def copy_fixture(dst: Path) -> None:
    """Copy the inputs the script reads into dst, keeping their relative paths."""
    for rel in (MADR_0046, MADR_0047):
        (dst / rel).parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(REPO / rel, dst / rel)
    for kind in ("events", "states"):
        shutil.copytree(REPO / DOCS / kind, dst / DOCS / kind)


def edit_json(root: Path, rel: str, change: Callable[[dict], None]) -> None:
    path = root / DOCS / rel
    doc = json.loads(path.read_text(encoding="utf-8"))
    change(doc)
    path.write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")


def edit_text(root: Path, rel: Path, old: str, new: str) -> None:
    """Replace old, which must occur exactly once, with new."""
    path = root / rel
    text = path.read_text(encoding="utf-8")
    if text.count(old) != 1:
        raise ValueError(f"{rel}: anchor occurs {text.count(old)} times: {old!r}")
    path.write_text(text.replace(old, new), encoding="utf-8")


def set_key(path: list[str], value: object) -> Callable[[dict], None]:
    def change(doc: dict) -> None:
        node = doc
        for key in path[:-1]:
            node = node[int(key)] if isinstance(node, list) else node[key]
        node[path[-1]] = value

    return change


def effect_variant(doc: dict, title: str) -> dict:
    for facet in doc["allOf"]:
        if facet["title"] == "effect":
            for variant in facet["oneOf"]:
                if variant["title"] == title:
                    return variant
    raise KeyError(title)


def break_refused_code(doc: dict) -> None:
    effect_variant(doc, "refused")["properties"]["refusedCode"] = {"minimum": 3001, "maximum": 3005}


def drop_enum_value(doc: dict) -> None:
    doc["properties"]["trigger"]["enum"].remove("reader_lag")


def require_optional(doc: dict) -> None:
    doc["required"].append("exitCode")


def add_extra(root: Path) -> None:
    src = root / DOCS / "events" / "tool.completed.json"
    doc = json.loads(src.read_text(encoding="utf-8"))
    doc["$id"] = doc["$id"].replace("tool.completed", "extra.thing")
    doc["title"] = "extra.thing"
    (root / DOCS / "events" / "extra.thing.json").write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")


# A case: (name, the break, the expected exit, the case named in a FAIL line, or None for a passing tree).
Case = tuple[str, Callable[[Path], None], int, Optional[str]]

CASES: list[Case] = [
    ("good-tree", lambda r: None, 0, None),
    ("max-length", lambda r: edit_json(r, "events/tool.completed.json", set_key(["properties", "tool", "maxLength"], 127)),
     1, "events/tool.completed"),
    ("enum-value-removed", lambda r: edit_json(r, "events/cssa.policy.changed.json", drop_enum_value), 1,
     "events/cssa.policy.changed"),
    ("optional-made-required", lambda r: edit_json(r, "events/source.lifecycle.json", require_optional), 1,
     "events/source.lifecycle"),
    ("bound-dropped", lambda r: edit_json(r, "events/cssa.policy.changed.json",
                                          lambda d: d["properties"]["exportIntervalSeconds"].pop("maximum")),
     1, "events/cssa.policy.changed"),
    ("timestamp-pattern", lambda r: edit_json(r, "states/workflow.stage.json",
                                              set_key(["properties", "startedAt", "pattern"], "^[0-9]+$")),
     1, "states/workflow.stage"),
    ("wrong-id", lambda r: edit_json(r, "states/peer.connection.json",
                                     set_key(["$id"], "https://example.invalid/peer.connection.json")),
     1, "states/peer.connection"),
    ("missing-document", lambda r: (r / DOCS / "states" / "storage.index_status.json").unlink(), 1,
     "states/storage.index_status"),
    ("extra-document", add_extra, 1, "events/extra.thing"),
    ("audit-variant-narrowing", lambda r: edit_json(r, "events/cssa.control.audit.json", break_refused_code), 1,
     "events/cssa.control.audit"),
    ("audit-root-member", lambda r: edit_json(r, "events/cssa.control.audit.json",
                                              set_key(["properties", "target", "maxLength"], 64)),
     1, "events/cssa.control.audit"),
    ("audit-table-cell", lambda r: edit_text(
        r, MADR_0047,
        "| `applied` | dial, restore, config | applied | ∅ | any | ∅ | R | R | R | ✗ | ✗ | ✗ |",
        "| `applied` | dial, restore, config | applied | ∅ | any | ∅ | R | O | R | ✗ | ✗ | ✗ |"),
     1, "events/cssa.control.audit"),
    ("madr-row-changed", lambda r: edit_text(
        r, MADR_0046, "| `tool.completed` | `tool` string ≤ 128;", "| `tool.completed` | `tool` string ≤ 64;"),
     1, "events/tool.completed"),
    ("tables-missing", lambda r: edit_text(r, MADR_0046, "**State schemas.**", "**Other schemas.**"), 2, "tables"),
]


def run_case(name: str, plant: Callable[[Path], None], want_exit: int, want_case: str | None) -> str | None:
    """Run one case; return why it failed, or None."""
    with tempfile.TemporaryDirectory(prefix="catalog-schemas-") as tmp:
        root = Path(tmp)
        copy_fixture(root)
        plant(root)
        proc = subprocess.run([sys.executable, str(CHECK), "--root", str(root)], capture_output=True, text=True,
                              check=False)
    out = proc.stdout + proc.stderr
    fails = [line for line in out.splitlines() if line.startswith("FAIL ")]
    if proc.returncode != want_exit:
        return f"exit {proc.returncode}, want {want_exit}; output:\n{out}"
    if want_case is None:
        return f"a passing tree printed FAIL lines: {fails}" if fails else None
    named = [line for line in fails if line == f"FAIL {want_case}" or line.startswith(f"FAIL {want_case}:")]
    if not named:
        return f"no `FAIL {want_case}` line; output:\n{out}"
    others = [line for line in fails if line not in named]
    if others:
        return f"the break also failed other cases: {others}"
    return None


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--case", action="append", default=[], help="run only this case (repeatable)")
    args = parser.parse_args(argv)
    names = [c[0] for c in CASES]
    unknown = [c for c in args.case if c not in names]
    if unknown:
        print(f"unknown case(s): {unknown}; known: {names}", file=sys.stderr)
        return 2
    if not CHECK.is_file():
        print(f"FAIL setup: {CHECK} is missing")
        return 1
    failed = 0
    for name, plant, want_exit, want_case in CASES:
        if args.case and name not in args.case:
            continue
        try:
            why = run_case(name, plant, want_exit, want_case)
        except (OSError, ValueError, KeyError, json.JSONDecodeError) as err:
            why = f"fixture: {err}"
        if why is None:
            print(f"ok {name}")
        else:
            failed += 1
            print(f"FAIL {name}: {why}")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
