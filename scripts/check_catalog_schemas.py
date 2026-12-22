#!/usr/bin/env python3
"""Read Appendix A's catalog tables and check the committed catalog documents against them.

docs/decisions/0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md, row S8 (record pass 9): each
fleet event and state schema is a committed JSON Schema 2020-12 document under fleet/cssa/wire/schema/1/events/
and .../states/, and this read holds it to the tables that describe it:

* 0046 Appendix A.8, "Events" and "State schemas": a flat object, `string ≤ n` a string with maxLength n, `enum`
  a string with enum, `int` an integer, `double` a number, `bool` a boolean, `timestamp` a string with format
  date-time, A.1's timestamp pattern and maxLength 30, every member required unless marked optional;
* 0047 Appendix A.4, `cssa.control.audit`: the root as its JSON block states it, and one variant per row of the
  effect, actor and terms tables, in the notation that section defines.

Every document prints `ok <kind>/<name>` or `FAIL <kind>/<name>: <why>`, and the run goes on after a failure. A
document no table names, and a table row with no document, each fail under the document's name. It exits 1 when any
document failed, 2 when the tables cannot be read (`FAIL tables: <why>`), and 0 otherwise. Standard library only;
it runs under Python 3.9 and later.

    python3 scripts/check_catalog_schemas.py [--root DIR]
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any

MADR_0046 = Path("docs/decisions/0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md")
MADR_0047 = Path("docs/decisions/0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md")
DOCS = Path("fleet/cssa/wire/schema/1")
DIALECT = "https://json-schema.org/draft/2020-12/schema"
ID_BASE = "https://github.com/maccavelli/mcp-server-magictools/fleet/cssa/schema/1/"
TIMESTAMP_PATTERN = r"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}([.][0-9]{1,9})?Z$"
AUDIT = "cssa.control.audit"
DASH = "\u2013"  # the en dash of "1–30"
ABSENT = "\u2205"  # ∅
FORBIDDEN = "\u2717"  # ✗


class TableError(Exception):
    """The tables cannot be read: the run stops with exit 2."""


def section(text: str, heading: str, source: str) -> str:
    """Return the body of the Markdown section that starts with heading, up to the next heading of its level."""
    level = heading.split(" ", 1)[0]
    lines = text.splitlines()
    for i, line in enumerate(lines):
        if line.strip() == heading:
            body = []
            for rest in lines[i + 1:]:
                if rest.startswith("#") and len(rest) - len(rest.lstrip("#")) <= len(level):
                    break
                body.append(rest)
            return "\n".join(body)
    raise TableError(f"{source}: no section {heading!r}")


def table_after(text: str, marker: str, source: str) -> list[list[str]]:
    """Return the data rows of the first Markdown table after the line that starts with marker."""
    lines = text.splitlines()
    for i, line in enumerate(lines):
        if line.startswith(marker):
            rows: list[list[str]] = []
            started = False
            for rest in lines[i + 1:]:
                if rest.startswith("|"):
                    started = True
                    rows.append([cell.strip() for cell in rest.strip().strip("|").split("|")])
                elif started:
                    break
            if len(rows) < 3:
                raise TableError(f"{source}: no table after {marker!r}")
            return rows[2:]  # the header and the alignment row
    raise TableError(f"{source}: no line starting {marker!r}")


def unquote(cell: str) -> str:
    return cell.strip().strip("`")


def split_top(text: str, sep: str) -> list[str]:
    """Split text on sep outside parentheses."""
    parts, depth, cur = [], 0, ""
    i = 0
    while i < len(text):
        ch = text[i]
        if ch == "(":
            depth += 1
        elif ch == ")":
            depth -= 1
        if depth == 0 and text.startswith(sep, i):
            parts.append(cur)
            cur = ""
            i += len(sep)
            continue
        cur += ch
        i += 1
    parts.append(cur)
    return parts


def sentence(text: str) -> str:
    """The payload cell up to its first sentence end outside parentheses (prose may follow the members)."""
    first = split_top(text, ". ")[0]
    return first.rstrip(".")


def number(text: str) -> Any:
    value = float(text.replace(",", ""))
    return int(value) if value == int(value) else value


MEMBER = re.compile(r"^`(?P<name>[A-Za-z][A-Za-z0-9]*)` (?P<spec>.+?)(?P<optional>, optional)?$")


def member_schema(spec: str, where: str) -> dict[str, Any]:
    """Translate one A.8 member type into its document schema."""
    spec = spec.strip()
    m = re.fullmatch(r"string \u2264 (\d+)", spec)
    if m:
        return {"type": "string", "maxLength": int(m.group(1))}
    m = re.fullmatch(r"enum \((.+)\)", spec)
    if m:
        return {"type": "string", "enum": [unquote(v) for v in m.group(1).split(",")]}
    m = re.fullmatch(r"(int|double)(?: (.+))?", spec)
    if m:
        out: dict[str, Any] = {"type": "integer" if m.group(1) == "int" else "number"}
        bound = m.group(2)
        if bound is None:
            return out
        r = re.fullmatch(r"(-?[\d.,]+)" + DASH + r"(-?[\d.,]+)", bound)
        if r:
            out["minimum"], out["maximum"] = number(r.group(1)), number(r.group(2))
            return out
        r = re.fullmatch(r"\u2265 (-?[\d.,]+)", bound)
        if r:
            out["minimum"] = number(r.group(1))
            return out
        raise TableError(f"{where}: unknown bound {bound!r}")
    if spec == "bool":
        return {"type": "boolean"}
    if spec == "timestamp":
        return {"type": "string", "format": "date-time", "pattern": TIMESTAMP_PATTERN, "maxLength": 30}
    raise TableError(f"{where}: unknown member type {spec!r}")


def flat_document(kind: str, name: str, payload: str) -> dict[str, Any]:
    """The document an A.8 row describes."""
    props: dict[str, Any] = {}
    required: list[str] = []
    for item in split_top(sentence(payload), "; "):
        m = MEMBER.match(item.strip())
        if not m:
            raise TableError(f"0046 A.8 {name}: cannot read member {item.strip()!r}")
        props[m.group("name")] = member_schema(m.group("spec"), f"0046 A.8 {name}")
        if not m.group("optional"):
            required.append(m.group("name"))
    return {
        "$schema": DIALECT,
        "$id": f"{ID_BASE}{kind}/{name}.json",
        "title": name,
        "type": "object",
        "additionalProperties": False,
        "required": required,
        "properties": props,
    }


def a8_documents(text: str) -> dict[str, dict[str, Any]]:
    """Every A.8 event and state document but the audit event, keyed "<kind>/<name>"."""
    body = section(text, "### A.8 v1 events, state schemas, and derived series", "0046")
    out: dict[str, dict[str, Any]] = {}
    for kind, marker in (("events", "**Events.**"), ("states", "**State schemas.**")):
        for row in table_after(body, marker, "0046 A.8"):
            name = unquote(row[0])
            if name == AUDIT:
                continue  # defined by 0047 Appendix A.4
            out[f"{kind}/{name}"] = flat_document(kind, name, row[1])
    return out


def json_block(text: str, after: str, source: str) -> dict[str, Any]:
    start = text.find(after)
    if start < 0:
        raise TableError(f"{source}: no {after!r}")
    m = re.search(r"```json\n(.*?)```", text[start:], re.DOTALL)
    if not m:
        raise TableError(f"{source}: no JSON block after {after!r}")
    try:
        return json.loads(m.group(1))
    except json.JSONDecodeError as err:
        raise TableError(f"{source}: the JSON block after {after!r}: {err}") from err


def facet_columns(body: str, title: str) -> tuple[list[str], list[str]]:
    """The tag and owned members of a facet, from its "Tags ... Owns ..." paragraph, in table order."""
    m = re.search(r"\*\*Facet `" + re.escape(title) + r"`\.\*\*(.*?)\n\n", body, re.DOTALL)
    if not m:
        raise TableError(f"0047 A.4: no facet {title!r} paragraph")
    para = m.group(1)
    if "Owns" not in para:
        raise TableError(f"0047 A.4 facet {title}: no Owns list")
    tags_text, owned_text = para.split("Owns", 1)
    return re.findall(r"`([A-Za-z]+)`", tags_text), re.findall(r"`([A-Za-z]+)`", owned_text)


def tag_constraint(cell: str) -> Any | None:
    """A tag cell: ∅ is false, any is true, else const or enum. None means the tag is listed as required."""
    cell = cell.strip()
    if cell == ABSENT:
        return False
    if cell == "any":
        return True
    values = [v.strip() for v in cell.split(",")]
    return {"const": values[0]} if len(values) == 1 else {"enum": values}


def owned_constraint(cell: str, where: str) -> tuple[Any, bool]:
    """An owned-member cell: R (required), R a–b (required, narrowed), O (optional) or ✗ (false)."""
    cell = cell.strip()
    if cell == FORBIDDEN:
        return False, False
    if cell == "O":
        return True, False
    if cell == "R":
        return True, True
    m = re.fullmatch(r"R (\d+)" + DASH + r"(\d+)", cell)
    if m:
        return {"minimum": int(m.group(1)), "maximum": int(m.group(2))}, True
    raise TableError(f"{where}: unknown cell {cell!r}")


def facet_variants(body: str, title: str, root_required: list[str]) -> list[dict[str, Any]]:
    tags, owned = facet_columns(body, title)
    variants = []
    for row in table_after(body, f"**Facet `{title}`.**", f"0047 A.4 facet {title}"):
        if len(row) != 1 + len(tags) + len(owned):
            raise TableError(f"0047 A.4 facet {title}: row {row[0]} has {len(row)} cells, want {1 + len(tags) + len(owned)}")
        vtitle = unquote(row[0])
        where = f"0047 A.4 facet {title} variant {vtitle}"
        required: list[str] = []
        props: dict[str, Any] = {}
        for tag, cell in zip(tags, row[1:1 + len(tags)]):
            c = tag_constraint(cell)
            props[tag] = c
            if isinstance(c, dict) and tag not in root_required:
                required.append(tag)
        for member, cell in zip(owned, row[1 + len(tags):]):
            c, req = owned_constraint(cell, where)
            props[member] = c
            if req:
                required.append(member)
        variant: dict[str, Any] = {"title": vtitle}
        if required:
            variant["required"] = required
        variant["properties"] = props
        variants.append(variant)
    return variants


def audit_document(text: str) -> dict[str, Any]:
    body = section(text, "### A.4 `cssa.control.audit` event", "0047")
    doc = json_block(body, "**The document's root**", "0047 A.4")
    root_required = doc.get("required", [])
    facets = []
    for facet in doc.get("allOf", []):
        title = facet.get("title")
        facets.append({"title": title, "oneOf": facet_variants(body, title, root_required)})
    doc["allOf"] = facets
    return doc


def normalise(node: Any, key: str = "") -> Any:
    """Compare required lists as sets; everything else exactly."""
    if isinstance(node, dict):
        return {k: normalise(v, k) for k, v in node.items()}
    if isinstance(node, list):
        if key == "required":
            return sorted(node)
        return [normalise(v) for v in node]
    return node


def first_difference(want: Any, got: Any, path: str = "") -> str | None:
    if type(want) is not type(got) and not (isinstance(want, (int, float)) and isinstance(got, (int, float))
                                            and not isinstance(want, bool) and not isinstance(got, bool)):
        return f"{path or '/'}: want {json.dumps(want)}, got {json.dumps(got)}"
    if isinstance(want, dict):
        for k in sorted(set(want) | set(got)):
            if k not in got:
                return f"{path}/{k}: missing (want {json.dumps(want[k])})"
            if k not in want:
                return f"{path}/{k}: not in the table (got {json.dumps(got[k])})"
            diff = first_difference(want[k], got[k], f"{path}/{k}")
            if diff:
                return diff
        return None
    if isinstance(want, list):
        if len(want) != len(got):
            return f"{path}: want {len(want)} items {json.dumps(want)}, got {len(got)} {json.dumps(got)}"
        for i, (w, g) in enumerate(zip(want, got)):
            diff = first_difference(w, g, f"{path}/{i}")
            if diff:
                return diff
        return None
    if want != got:
        return f"{path or '/'}: want {json.dumps(want)}, got {json.dumps(got)}"
    return None


def committed(root: Path) -> dict[str, Path]:
    out = {}
    for kind in ("events", "states"):
        for path in sorted((root / DOCS / kind).glob("*.json")):
            out[f"{kind}/{path.name[:-len('.json')]}"] = path
    return out


def check(root: Path) -> int:
    try:
        expected = a8_documents((root / MADR_0046).read_text(encoding="utf-8"))
        expected[f"events/{AUDIT}"] = audit_document((root / MADR_0047).read_text(encoding="utf-8"))
    except (OSError, TableError) as err:
        print(f"FAIL tables: {err}")
        return 2
    found = committed(root)
    failed = 0
    for name in sorted(set(expected) | set(found)):
        why: str | None = None
        if name not in found:
            why = "no committed document for this table row"
        elif name not in expected:
            why = "a committed document no Appendix A table names"
        else:
            try:
                got = json.loads(found[name].read_text(encoding="utf-8"))
            except (OSError, json.JSONDecodeError) as err:
                got, why = None, f"unreadable: {err}"
            if why is None:
                why = first_difference(normalise(expected[name]), normalise(got))
        if why is None:
            print(f"ok {name}")
        else:
            failed += 1
            print(f"FAIL {name}: {why}")
    return 1 if failed else 0


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parent.parent,
                        help="repository root (default: this script's repository)")
    args = parser.parse_args(argv)
    return check(args.root)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
