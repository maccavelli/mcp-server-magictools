#!/usr/bin/env python3
"""Compare the moved fleet/ with its go-mcp-lib source: only the decided changes may differ (0048-MADR C4, C11, C12).

docs/decisions/0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md, rows C1, C3, C4, C7, C11 and
C12. --source is a directory holding `git -C <go-mcp-lib> archive <C9 SHA> fleet` extracted (either that directory
or its fleet/ subdirectory); --target is the moved fleet/. The allowed changes are the table CHANGES below, each an
exact text the source must hold once and the exact text the copy holds in its place:

  C1   the six module-path rewrites (go.mod and five test files)
  C3   go.mod's replace directive and its comment removed; doc.go's FA16 comment cites the 0048 record
  C11  in four test files, the rewritten import line moved to the end of its block by gofmt
  C12  the six lint fixes: buffer.go Buffer.init, tool.go schemaTypeKey (3 keys), recall.go ignoreErr (3 calls),
       recall_test.go chainMentions

Beyond the table: go.sum may only gain go-mcp-lib v0.1.0's two lines (0043 E2a); CHANGELOG.md is new; C7's files
(closure_test.go, recall/legacy_test.go, recall/testdata/) are not carried. Every other difference is a
`FAIL copy-diff: <file>:<line> <why>` line, naming the copy's line, and the run goes on. Lines are split on LF only,
so a CRLF line is a difference. A table text missing from the source is `FAIL table: ...` (the source is not the C9
commit). `ok copy-diff: <target> against source <source>` when nothing differs beyond the table, both paths
resolved. Exit 1 on any FAIL, 2 when a directory cannot be read.

The table describes the copy as tagged at fleet/v0.2.0, which carries fleet/recall; the package was deleted from the
module after that tag (0056-MADR D18), so its rows stay for the tag and no later tree is compared.

It needs go-mcp-lib's source, so it runs by hand (0048-PLAN Phase 0 step 5, Phases 1 and 2), not in CI.

    python3 scripts/fleet_copy_diff_check.py --source <dir> --target fleet
    FLEET_COPY_SOURCE=<dir> python3 scripts/fleet_copy_diff_check.py --target fleet
"""

from __future__ import annotations

import argparse
import difflib
import os
import sys
from pathlib import Path

OLD = "github.com/maccavelli/go-mcp-lib/fleet"
NEW = "github.com/maccavelli/mcp-server-magictools/fleet"
DROPPED = ("closure_test.go", "recall/legacy_test.go", "recall/testdata/")
NEW_FILES = ("CHANGELOG.md",)
GO_SUM = "go.sum"
GO_SUM_ADDED = "github.com/maccavelli/go-mcp-lib v0.1.0"
# The source directory when --source is not given, so a plant case (scripts/plant.py, which substitutes only {python}
# and {repo}) can run the check; a missing source prints `FAIL source`, never `FAIL copy-diff`.
SOURCE_ENV = "FLEET_COPY_SOURCE"


def moved_import(pkg: str, block: str) -> tuple[str, str]:
    """C1 and C11: the import of fleet/<pkg>, first in its block in the source, rewritten and moved after `block`."""

    return f"\t\"{OLD}/{pkg}\"\n{block}", f"{block}\t\"{NEW}/{pkg}\"\n"


MCP_PROTOCOL = '\t"github.com/maccavelli/go-mcp-lib/mcp"\n\tp "github.com/maccavelli/go-mcp-lib/protocol"\n'
MCP_PROTOCOL_TRANSPORT = MCP_PROTOCOL + '\t"github.com/maccavelli/go-mcp-lib/transport"\n'

# (file, row, source text, copy text): applied in order to the source; each source text must occur exactly once.
CHANGES: list[tuple[str, str, str, str]] = [
    ("go.mod", "C1", f"module {OLD}\n", f"module {NEW}\n"),
    ("go.mod", "C3",
     ")\n\n// FA16 option A (0016): fleet develops against the root module in place. A\n"
     "// consumer of a fleet tag resolves the requirement above; replacements apply\n"
     "// only inside this module.\nreplace github.com/maccavelli/go-mcp-lib => ../\n",
     ")\n"),
    ("doc.go", "C3",
     "// MCP-facing helpers of mcplib for the fleet's servers (0016 FA16 option A).\n",
     "// MCP-facing helpers of mcplib for the fleet's servers (0048-MADR).\n"),
    ("diagnostics/buffer_test.go", "C1", f"\t\"{OLD}/diagnostics\"\n", f"\t\"{NEW}/diagnostics\"\n"),
    ("diagnostics/tool_test.go", "C1, C11", *moved_import("diagnostics", MCP_PROTOCOL)),
    ("orchestrator/orchestrator_test.go", "C1, C11", *moved_import("orchestrator", MCP_PROTOCOL)),
    ("recall/recall_test.go", "C1, C11", *moved_import("recall", MCP_PROTOCOL_TRANSPORT)),
    ("stdio/stdio_test.go", "C1, C11", *moved_import("stdio", MCP_PROTOCOL_TRANSPORT)),
    ("diagnostics/buffer.go", "C12 site 1",
     "\t\t// The zero options always resolve.\n"
     "\t\tb.options, _ = BufferOptions{}.resolved()\n",
     "\t\t// The zero options always resolve, so the panic below is unreachable;\n"
     "\t\t// the error is checked because errcheck refuses a blank assignment.\n"
     "\t\toptions, err := BufferOptions{}.resolved()\n"
     "\t\tif err != nil {\n"
     "\t\t\tpanic(err)\n"
     "\t\t}\n"
     "\t\tb.options = options\n"),
    ("diagnostics/tool.go", "C12 site 5",
     "// RegisterTool registers get_internal_logs on server, serving buffer's\n",
     "// schemaTypeKey is the JSON Schema \"type\" key of the tool's input schema.\n"
     "const schemaTypeKey = \"type\"\n"
     "\n"
     "// RegisterTool registers get_internal_logs on server, serving buffer's\n"),
    ("diagnostics/tool.go", "C12 site 5", "\t\t\"type\": \"object\",\n", "\t\tschemaTypeKey: \"object\",\n"),
    ("diagnostics/tool.go", "C12 site 5", "\t\t\t\t\"type\":        \"string\",\n", "\t\t\t\tschemaTypeKey: \"string\",\n"),
    ("diagnostics/tool.go", "C12 site 5", "\t\t\t\t\"type\":        \"integer\",\n", "\t\t\t\tschemaTypeKey: \"integer\",\n"),
    ("recall/recall.go", "C12 site 2",
     "\t\tc.mu.Unlock()\n\t\t_ = session.Close()\n\t\treturn false\n",
     "\t\tc.mu.Unlock()\n\t\tignoreErr(session.Close())\n\t\treturn false\n"),
    ("recall/recall.go", "C12 site 3", "\t\t_ = session.Wait(ctx)\n", "\t\tignoreErr(session.Wait(ctx))\n"),
    ("recall/recall.go", "C12 site 4",
     "\tc.withdraw(session)\n\t_ = session.Close()\n\treturn served.Load()\n}\n",
     "\tc.withdraw(session)\n\tignoreErr(session.Close())\n\treturn served.Load()\n}\n"
     "\n"
     "// ignoreErr drops the error of a best-effort cleanup call on a session that\n"
     "// has already finished or failed: serve has no error to return, nobody can act\n"
     "// on it, and errcheck's check-blank refuses `_ =`.\n"
     "func ignoreErr(error) {}\n"),
    ("recall/recall_test.go", "C12 site 6",
     "\tswitch wrapped := err.(type) {\n"
     "\tcase interface{ Unwrap() []error }:\n"
     "\t\tfor _, inner := range wrapped.Unwrap() {\n"
     "\t\t\tif chainMentions(inner, text) {\n"
     "\t\t\t\treturn true\n"
     "\t\t\t}\n"
     "\t\t}\n"
     "\t\treturn false\n"
     "\tdefault:\n"
     "\t\treturn chainMentions(errors.Unwrap(err), text)\n"
     "\t}\n",
     "\tvar multi interface{ Unwrap() []error }\n"
     "\tif errors.As(err, &multi) {\n"
     "\t\tfor _, inner := range multi.Unwrap() {\n"
     "\t\t\tif chainMentions(inner, text) {\n"
     "\t\t\t\treturn true\n"
     "\t\t\t}\n"
     "\t\t}\n"
     "\t\treturn false\n"
     "\t}\n"
     "\treturn chainMentions(errors.Unwrap(err), text)\n"),
]


class Report:
    def __init__(self) -> None:
        self.failed = False

    def fail(self, case: str, why: str) -> None:
        self.failed = True
        print(f"FAIL {case}: {why}")


def files_of(directory: Path) -> set[str]:
    out: set[str] = set()
    for base, dirs, names in os.walk(directory):
        dirs[:] = [d for d in dirs if d not in {".git", "__pycache__"}]
        out.update(Path(base, n).relative_to(directory).as_posix() for n in names)
    return out


def dropped(rel: str) -> bool:
    return any(rel == d or (d.endswith("/") and rel.startswith(d)) for d in DROPPED)


def read(path: Path) -> str | None:
    try:
        return path.read_bytes().decode("utf-8")
    except (OSError, UnicodeDecodeError):
        return None


def expected_text(rel: str, source: str, report: Report) -> str:
    """The source with the table's changes for rel applied; a table text not found once is a FAIL table line."""

    text = source
    for name, row, old, new in CHANGES:
        if name != rel:
            continue
        count = text.count(old)
        if count != 1:
            report.fail("table", f"{rel}: the source text of {row} occurs {count} times, want 1: {old.splitlines()[0]!r}")
            continue
        text = text.replace(old, new, 1)
    return text


def lines_of(text: str) -> list[str]:
    """The text's lines split on LF only, so a CR stays part of its line (pass 2 review: splitlines() folds CRLF and
    other line breaks into LF, and a CRLF copy then compared equal). A final LF ends the last line."""

    lines = text.split("\n")
    return lines[:-1] if lines and lines[-1] == "" else lines


def shown(line: str) -> str:
    """The line for a FAIL message: indentation dropped, a CR or other control character kept visible by repr."""

    return repr(line.strip(" \t"))


def compare_lines(rel: str, want: str, got: str, report: Report) -> None:
    want_lines, got_lines = lines_of(want), lines_of(got)
    matcher = difflib.SequenceMatcher(a=want_lines, b=got_lines, autojunk=False)
    for tag, i1, i2, j1, j2 in matcher.get_opcodes():
        if tag == "equal":
            continue
        for j in range(j1, j2):
            report.fail("copy-diff", f"fleet/{rel}:{j + 1} changed beyond the table: {shown(got_lines[j])}")
        if tag == "delete" or (tag == "replace" and i2 - i1 > j2 - j1):
            for i in range(i1 + (j2 - j1), i2):
                report.fail("copy-diff", f"fleet/{rel}:{j2 + 1} lacks the expected line: {shown(want_lines[i])}")
    if want.endswith("\n") != got.endswith("\n"):
        report.fail("copy-diff", f"fleet/{rel}:{len(got_lines)} final newline differs from the expected copy")


def compare_go_sum(source: str, got: str, report: Report) -> None:
    src, dst = set(lines_of(source)), lines_of(got)
    for n, line in enumerate(dst, start=1):
        if line not in src and not line.startswith((f"{GO_SUM_ADDED} ", f"{GO_SUM_ADDED}/go.mod ")):
            report.fail("copy-diff", f"fleet/{GO_SUM}:{n} added beyond go-mcp-lib v0.1.0: {line!r}")
    for line in sorted(src - set(dst)):
        report.fail("copy-diff", f"fleet/{GO_SUM}:{len(dst)} lacks the source line: {line!r}")


def source_root(path: Path) -> Path:
    return path / "fleet" if (path / "fleet" / "go.mod").is_file() else path


def run(source: Path, target: Path, report: Report) -> None:
    src_files = {f for f in files_of(source) if not dropped(f)}
    dst_files = files_of(target)
    tabled = {name for name, *_ in CHANGES}
    for rel in sorted(src_files - dst_files):
        report.fail("copy-diff", f"fleet/{rel} is missing from the copy")
    for rel in sorted(dst_files - src_files - set(NEW_FILES)):
        report.fail("copy-diff", f"fleet/{rel} is not a carried file of the source")
    for rel in sorted(tabled - src_files):
        report.fail("table", f"{rel} is in the table but not in the source")
    for rel in sorted(src_files & dst_files):
        src_text, dst_text = read(source / rel), read(target / rel)
        if src_text is None or dst_text is None:
            report.fail("copy-diff", f"fleet/{rel} cannot be read as UTF-8 text")
            continue
        if rel == GO_SUM:
            compare_go_sum(src_text, dst_text, report)
            continue
        compare_lines(rel, expected_text(rel, src_text, report), dst_text, report)


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--source", type=Path, default=os.environ.get(SOURCE_ENV) or None,
                        help=f"git archive of the C9 commit's fleet/ (default: ${SOURCE_ENV})")
    parser.add_argument("--target", type=Path, required=True, help="the moved fleet/ directory")
    args = parser.parse_args(argv)
    if args.source is None:
        print(f"FAIL source: no --source, and {SOURCE_ENV} is unset")
        return 2
    source, target = source_root(Path(args.source)), args.target
    for label, directory in (("source", source), ("target", target)):
        if not (directory / "go.mod").is_file():
            print(f"FAIL {label}: {directory} holds no go.mod")
            return 2
    report = Report()
    run(source, target, report)
    if report.failed:
        return 1
    # The resolved source is named, so a baseline run shows which source the plants are then judged against.
    print(f"ok copy-diff: {target.resolve()} against source {source.resolve()}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
