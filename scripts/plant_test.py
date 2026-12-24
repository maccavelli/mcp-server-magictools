#!/usr/bin/env python3
"""Tests for plant.py (0048-MADR row G22, section 14; the command and anchor behaviour 0026, 0027 and 0045 rely on).

Each test writes a small source tree and a case file into a temporary directory, runs plant.py on them as a
subprocess, and reads its exit status, its per-case lines and the source tree afterwards. The tree holds a probe
script that the cases' commands run, so no test needs Go, git or the network. No test reads or writes this
repository's tree.

The first group pins what existing case files rely on: a command case is CAUGHT on a `FAIL <test>` line with a
non-zero exit, a plant is restored before the next case, a bad anchor fails its case and the run goes on, and the
source tree is never written. The second group covers G22's optional keys: the `expect` judge, a case with no edit,
a new-file edit, `cwd` and `env`, and the case-file errors each can raise.

Each test prints `ok <name>` or `FAIL <name>: <why>` and the run goes on; exit 1 on any FAIL. --plant runs the tests
against another copy of plant.py (the red-first run against the unextended harness).

    python3 scripts/plant_test.py [--plant PATH] [--case NAME ...]
"""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
import tempfile
from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path

PLANT = Path(__file__).resolve().parent / "plant.py"
TIMEOUT = 120

PROBE = '''\
import os
import sys
from pathlib import Path

mode, args = sys.argv[1], sys.argv[2:]
if mode == "fail":
    print(f"FAIL {args[0]}: planted")
    sys.exit(1)
if mode == "pass":
    print(f"ok {args[0]}")
    sys.exit(0)
if mode == "print-exit":
    print(args[0])
    sys.exit(int(args[1]))
if mode == "marker-fail":
    name, rel, text = args
    if text in Path(rel).read_text(encoding="utf-8"):
        print(f"FAIL {name}: {rel} holds {text!r}")
        sys.exit(1)
    print(f"ok {name}")
    sys.exit(0)
if mode == "exists-fail":
    name, rel = args
    if Path(rel).exists():
        print(f"FAIL {name}: {rel} exists")
        sys.exit(1)
    print(f"ok {name}")
    sys.exit(0)
if mode == "absent-fail":
    name, rel = args
    if not Path(rel).exists():
        print(f"FAIL {name}: {rel} is absent")
        sys.exit(1)
    print(f"ok {name}")
    sys.exit(0)
if mode == "raw-fail":
    # A FAIL line whose text is raw bytes: args[1] is hex, written unencoded (0060-MADR).
    sys.stdout.buffer.write(f"FAIL {args[0]}: ".encode("ascii") + bytes.fromhex(args[1]) + b"\\n")
    sys.stdout.flush()
    sys.exit(1)
if mode == "cwd":
    print(f"cwd={Path.cwd().name}")
    sys.exit(1)
if mode == "env":
    print(f"env={os.environ.get(args[0], '<unset>')}")
    sys.exit(1)
print(f"probe: unknown mode {mode}")
sys.exit(2)
'''

SOURCE_FILES = {
    "probe.py": PROBE,
    "a.txt": "alpha x\n",
    "b.txt": "bravo\n",
    "sub/keep.txt": "kept\n",
}


@dataclass
class Run:
    code: int
    lines: list[str]
    out: str
    source_changed: list[str]


def probe(*args: str) -> list[str]:
    return ["{python}", "probe.py", *args]


def snapshot(root: Path) -> dict[str, bytes]:
    return {p.relative_to(root).as_posix(): p.read_bytes() for p in sorted(root.rglob("*")) if p.is_file()}


def run_plant(plant: Path, cases: list[dict], work: Path, extra: tuple[str, ...] = (),
              logs: dict[str, str] | None = None, env: dict[str, str] | None = None) -> Run:
    """Run plant.py on the cases; `extra` are further arguments, `logs` become files named after --union, `env`
    is added to this process's environment for the child (the decode-locale tests, 0060-MADR)."""
    src = work / "src"
    for rel, text in SOURCE_FILES.items():
        path = src / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8", newline="")  # LF on Windows too: the anchors hold "\n"
    before = snapshot(src)
    case_file = work / "cases.json"
    case_file.write_text(json.dumps({"cases": cases}), encoding="utf-8")
    scratch = work / "scratch"
    argv = [sys.executable, str(plant), str(case_file), "--repo", str(src), "--scratch", str(scratch), *extra]
    if logs is not None:
        argv.append("--union")
        for name, text in logs.items():
            log = work / name
            log.write_text(text, encoding="utf-8")
            argv.append(str(log))
    child_env = {**os.environ, **env} if env else None
    done = subprocess.run(argv, capture_output=True, check=False, timeout=TIMEOUT, env=child_env)
    after = snapshot(src)
    changed = sorted(k for k in before.keys() | after.keys() if before.get(k) != after.get(k))
    stdout, stderr = done.stdout.decode("utf-8", "replace"), done.stderr.decode("utf-8", "replace")
    return Run(done.returncode, stdout.splitlines(), stdout + stderr, changed)


Test = Callable[[Path, Path], str | None]


def expect_run(cases: list[dict], code: int, wants: list[str], extra: tuple[str, ...] = (),
               logs: dict[str, str] | None = None, unwanted: tuple[str, ...] = (),
               env: dict[str, str] | None = None) -> Test:
    """plant.py exits `code`, prints a line starting with each of `wants` (in order) and none starting with
    `unwanted`, and leaves the source as it was."""

    def test(plant: Path, work: Path) -> str | None:
        got = run_plant(plant, cases, work, extra, logs, env)
        problems = []
        if got.code != code:
            problems.append(f"exit {got.code}, want {code}")
        index = 0
        for want in wants:
            while index < len(got.lines) and not got.lines[index].startswith(want):
                index += 1
            if index == len(got.lines):
                problems.append(f"no line starting {want!r} (in order)")
                break
            index += 1
        for line in got.lines:
            if line.startswith(unwanted):
                problems.append(f"unwanted line {line!r}")
        if got.source_changed:
            problems.append(f"the source tree changed: {got.source_changed}")
        return f"{'; '.join(problems)}: {got.out.strip()[-500:]!r}" if problems else None

    return test


def anchor_case(name: str, test: str, command: list[str], **extra: object) -> dict:
    return {"name": name, "test": test, "command": command, "file": "a.txt", "anchor": "x\n",
            "replacement": "y\n", **extra}


NARROW_LOCALE = {"PYTHONUTF8": "0", "PYTHONCOERCECLOCALE": "0", "PYTHONIOENCODING": "cp1252", "LC_ALL": "C"}

TESTS: dict[str, Test] = {
    # What existing case files rely on.
    "command-caught": expect_run([anchor_case("c1", "t1", probe("marker-fail", "t1", "a.txt", "alpha y"))], 0,
                                 ["CAUGHT c1: FAIL t1: a.txt holds", "1/1 plants caught"]),
    "command-not-caught": expect_run([anchor_case("c1", "t1", probe("pass", "t1"))], 1,
                                     ["FAIL c1: t1 passed with the plant in place", "0/1 plants caught"]),
    "command-fail-without-line": expect_run([anchor_case("c1", "t1", probe("print-exit", "boom", "1"))], 1,
                                            ["FAIL c1: the command exited 1 without a FAIL t1 line"]),
    "command-other-case-line": expect_run([anchor_case("c1", "t1", probe("fail", "t2"))], 1,
                                          ["FAIL c1: the command exited 1 without a FAIL t1 line"]),
    "anchor-missing-goes-on": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"), anchor="absent\n"), anchor_case("c2", "t2", probe("fail", "t2"))],
        1, ["FAIL c1: anchor occurs 0 times in a.txt, want 1", "CAUGHT c2:", "1/2 plants caught"]),
    "restored-between-cases": expect_run(
        [anchor_case("c1", "t1", probe("marker-fail", "t1", "a.txt", "alpha y")),
         {"name": "c2", "test": "t2", "command": probe("marker-fail", "t2", "a.txt", "alpha y"),
          "file": "b.txt", "anchor": "bravo", "replacement": "BRAVO"}],
        1, ["CAUGHT c1:", "FAIL c2: t2 passed with the plant in place", "1/2 plants caught"]),
    "several-edits": expect_run(
        [{"name": "c1", "test": "t1", "command": probe("marker-fail", "t1", "b.txt", "BRAVO"),
          "edits": [{"file": "a.txt", "anchor": "x\n", "replacement": "y\n"},
                    {"file": "b.txt", "anchor": "bravo", "replacement": "BRAVO"}]}],
        0, ["CAUGHT c1:"]),
    "case-file-missing-key": expect_run([{"name": "c1", "command": probe("fail", "t1"), "file": "a.txt",
                                          "anchor": "x", "replacement": "y"}], 2, ["FAIL case file: case 1 lacks test"]),
    # G22: the expect judge.
    "expect-any-exit-caught": expect_run(
        [anchor_case("c1", "listing", probe("print-exit", "fleet/stdio/x_test.go", "0"),
                     expect={"exit": "any", "line": r"^fleet[/\\]stdio[/\\]x_test\.go$"})],
        0, ["CAUGHT c1: fleet/stdio/x_test.go", "1/1 plants caught"]),
    "expect-no-matching-line": expect_run(
        [anchor_case("c1", "listing", probe("print-exit", "fleet/other.go", "0"),
                     expect={"exit": "any", "line": r"^fleet/stdio/x_test\.go$"})],
        1, ["FAIL c1: the command exited 0 without a line matching"]),
    "expect-nonzero-but-exit-0": expect_run(
        [anchor_case("c1", "lint", probe("print-exit", "x.go:3:1: finding (errcheck)", "0"),
                     expect={"exit": "nonzero", "line": r"x\.go:3:\d+: finding \(errcheck\)"})],
        1, ["FAIL c1: lint exited 0 with the plant in place"]),
    "expect-nonzero-caught": expect_run(
        [anchor_case("c1", "lint", probe("print-exit", "fleet/x.go:3:1: finding (errcheck)", "1"),
                     expect={"exit": "nonzero", "line": r"x\.go:3:\d+: finding \(errcheck\)"})],
        0, ["CAUGHT c1: fleet/x.go:3:1: finding (errcheck)"]),
    "expect-bad-regex": expect_run(
        [anchor_case("c1", "lint", probe("fail", "lint"), expect={"exit": "any", "line": "("})],
        2, ["FAIL case file: case 1 has an expect line that is not a regular expression"]),
    "expect-bad-exit": expect_run(
        [anchor_case("c1", "lint", probe("fail", "lint"), expect={"exit": "sometimes", "line": "x"})],
        2, ["FAIL case file: case 1 has an expect exit that is not"]),
    "expect-without-command": expect_run(
        [{"name": "c1", "test": "TestX", "file": "a.txt", "anchor": "x", "replacement": "y",
          "expect": {"exit": "any", "line": "x"}}],
        2, ["FAIL case file: case 1 names expect without a command"]),
    # G22: a case with no edit.
    "no-edit-caught": expect_run([{"name": "c1", "test": "t1", "command": probe("fail", "t1"), "edits": []}], 0,
                                 ["CAUGHT c1: FAIL t1: planted", "1/1 plants caught"]),
    "no-edit-not-caught": expect_run([{"name": "c1", "test": "t1", "command": probe("pass", "t1"), "edits": []}], 1,
                                     ["FAIL c1: t1 passed with the plant in place"]),
    "no-edit-without-command": expect_run([{"name": "c1", "test": "TestX", "edits": []}], 2,
                                          ["FAIL case file: case 1 has no edits and no command"]),
    # G22: a new-file edit.
    "create-caught": expect_run(
        [{"name": "c1", "test": "t1", "command": probe("exists-fail", "t1", "go.work"),
          "edits": [{"file": "go.work", "create": True, "content": "use ./fleet\n"}]}],
        0, ["CAUGHT c1: FAIL t1: go.work exists"]),
    "create-removed-after": expect_run(
        [{"name": "c1", "test": "t1", "command": probe("exists-fail", "t1", "go.work"),
          "edits": [{"file": "go.work", "create": True, "content": "use ./fleet\n"}]},
         {"name": "c2", "test": "t2", "command": probe("exists-fail", "t2", "go.work"), "edits": []}],
        1, ["CAUGHT c1:", "FAIL c2: t2 passed with the plant in place", "1/2 plants caught"]),
    "create-content-written": expect_run(
        [{"name": "c1", "test": "t1", "command": probe("marker-fail", "t1", "sub/new.txt", "planted text"),
          "edits": [{"file": "sub/new.txt", "create": True, "content": "planted text\n"}]}],
        0, ["CAUGHT c1: FAIL t1: sub/new.txt holds"]),
    "create-existing-refused": expect_run(
        [{"name": "c1", "test": "t1", "command": probe("fail", "t1"),
          "edits": [{"file": "a.txt", "create": True, "content": "replaced\n"}]},
         {"name": "c2", "test": "t2", "command": probe("marker-fail", "t2", "a.txt", "alpha x"), "edits": []}],
        1, ["FAIL c1: a.txt already exists; a new-file edit creates a file", "CAUGHT c2:"]),
    "create-without-content": expect_run(
        [{"name": "c1", "test": "t1", "command": probe("fail", "t1"),
          "edits": [{"file": "go.work", "create": True}]}],
        2, ["FAIL case file: case 1 has a new-file edit without content"]),
    "create-outside-refused": expect_run(
        [{"name": "c1", "test": "t1", "command": probe("fail", "t1"),
          "edits": [{"file": "../escaped.txt", "create": True, "content": "x\n"}]}],
        1, ["FAIL c1: ../escaped.txt is outside the scratch copy"]),
    # G22: cwd and env.
    "cwd-runs-there": expect_run(
        [{"name": "c1", "test": "where", "command": ["{python}", "../probe.py", "cwd"], "cwd": "sub", "edits": [],
          "expect": {"exit": "nonzero", "line": "^cwd=sub$"}}],
        0, ["CAUGHT c1: cwd=sub"]),
    "cwd-outside-refused": expect_run(
        [{"name": "c1", "test": "where", "command": probe("cwd"), "cwd": "../x", "edits": []}],
        2, ["FAIL case file: case 1 has a cwd outside the copy"]),
    "cwd-absent-fails-case": expect_run(
        [{"name": "c1", "test": "t1", "command": probe("fail", "t1"), "cwd": "nowhere", "edits": []},
         {"name": "c2", "test": "t2", "command": probe("fail", "t2"), "edits": []}],
        1, ["FAIL c1: the cwd nowhere is not a directory of the scratch copy", "CAUGHT c2:"]),
    "env-passed": expect_run(
        [{"name": "c1", "test": "env", "command": probe("env", "PLANT_PROBE"), "env": {"PLANT_PROBE": "seen"},
          "edits": [], "expect": {"exit": "nonzero", "line": "^env=seen$"}}],
        0, ["CAUGHT c1: env=seen"]),
    "env-not-strings": expect_run(
        [{"name": "c1", "test": "env", "command": probe("env", "X"), "env": {"X": 1}, "edits": []}],
        2, ["FAIL case file: case 1 has an env that is not an object of strings"]),
    "cwd-without-command": expect_run(
        [{"name": "c1", "test": "TestX", "file": "a.txt", "anchor": "x", "replacement": "y", "cwd": "sub"}],
        2, ["FAIL case file: case 1 names cwd without a command"]),
    # 0044 P1 pass 2: the per-case goos key. c1's probe would be CAUGHT if it ran, so a SKIP proves it did not.
    "goos-header": expect_run([anchor_case("c1", "t1", probe("fail", "t1"))], 0, ["GOOS linux", "CAUGHT c1:"],
                              extra=("--goos", "linux")),
    "goos-excluded-skipped": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"), goos="windows"), anchor_case("c2", "t2", probe("fail", "t2"))],
        0, ["SKIP c1 (goos)", "CAUGHT c2:", "1/1 plants caught, 1 skipped (goos)"], extra=("--goos", "linux"),
        unwanted=("CAUGHT c1", "FAIL c1")),
    "goos-included-runs": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"), goos="windows"),
         anchor_case("c2", "t2", probe("fail", "t2"), goos=["linux", "darwin"])],
        0, ["CAUGHT c1:", "SKIP c2 (goos)", "1/1 plants caught, 1 skipped (goos)"], extra=("--goos", "windows"),
        unwanted=("SKIP c1", "CAUGHT c2")),
    "goos-list-includes": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"), goos=["linux", "darwin"])],
        0, ["CAUGHT c1:", "1/1 plants caught"], extra=("--goos", "darwin"), unwanted=("SKIP",)),
    "goos-skip-is-not-caught": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"), goos="windows"), anchor_case("c2", "t2", probe("pass", "t2"))],
        1, ["SKIP c1 (goos)", "FAIL c2: t2 passed with the plant in place", "0/1 plants caught, 1 skipped (goos)"],
        extra=("--goos", "linux")),
    "goos-all-skipped-none-caught": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"), goos="windows")],
        0, ["SKIP c1 (goos)", "0/0 plants caught, 1 skipped (goos)"], extra=("--goos", "darwin"),
        unwanted=("CAUGHT",)),
    "goos-unknown-refused": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"), goos="plan9")],
        2, ["FAIL case file: case 1 has a goos that is not one of"]),
    "goos-not-a-string-refused": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"), goos=[])],
        2, ["FAIL case file: case 1 has a goos that is not a string or a non-empty list"]),
    "goos-on-go-test-case": expect_run(
        [{"name": "c1", "test": "TestX", "file": "sub/keep.txt", "anchor": "kept", "replacement": "lost",
          "goos": "windows"}],
        0, ["SKIP c1 (goos)"], extra=("--goos", "linux")),
    "union-every-case-caught": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"), goos="windows"),
         anchor_case("c2", "t2", probe("fail", "t2"), goos=["linux", "darwin"]),
         anchor_case("c3", "t3", probe("fail", "t3"))],
        0, ["CAUGHT c1: on windows", "CAUGHT c2: on darwin", "CAUGHT c3: on windows, darwin",
            "3/3 plants caught across 2 logs"],
        logs={"win.log": "GOOS windows\nCAUGHT c1: x\nSKIP c2 (goos)\nCAUGHT c3: x\n",
              "mac.log": "GOOS darwin\nSKIP c1 (goos)\nCAUGHT c2: x\nCAUGHT c3: x\n"}),
    "union-uncaught-goes-on": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"), goos="windows"),
         anchor_case("c2", "t2", probe("fail", "t2"))],
        1, ["FAIL union c1: not CAUGHT in any log of windows", "CAUGHT c2: on darwin", "1/2 plants caught across 1 logs"],
        logs={"mac.log": "GOOS darwin\nSKIP c1 (goos)\nCAUGHT c2: x\n"}),
    "union-excluded-host-does-not-count": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"), goos="windows")],
        1, ["FAIL union c1: not CAUGHT in any log of windows"],
        logs={"mac.log": "GOOS darwin\nCAUGHT c1: ran where it should not\n"}),
    "union-fail-line-is-not-caught": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"))],
        1, ["FAIL union c1:"], logs={"mac.log": "GOOS darwin\nFAIL c1: t1 passed with the plant in place\n"}),
    "union-name-prefix-not-enough": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"))],
        1, ["FAIL union c1:"], logs={"mac.log": "GOOS darwin\nCAUGHT c10: x\n"}),
    "union-log-without-header": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1"))],
        2, ["FAIL case file: log "], logs={"mac.log": "CAUGHT c1: x\n"}),
    # 0044 P1 pass 3: a repeated case name is refused before anything runs, in both modes.
    "duplicate-name-refused": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1")), anchor_case("c1", "t2", probe("pass", "t2"))],
        2, ["FAIL case file: case 2 repeats the name of case 1: c1"], unwanted=("CAUGHT", "GOOS")),
    "duplicate-name-refused-in-union": expect_run(
        [anchor_case("c1", "t1", probe("fail", "t1")), anchor_case("c1", "t2", probe("pass", "t2"))],
        2, ["FAIL case file: case 2 repeats the name of case 1: c1"], unwanted=("CAUGHT",),
        logs={"mac.log": "GOOS darwin\nCAUGHT c1: x\n"}),
    # 0060: the child's output is decoded as UTF-8 with replacement, and the report is written as UTF-8, whatever
    # the host's code page. The environment forces a decode locale that cannot read byte 0x81 (ASCII on POSIX, as
    # cp1252 cannot on Windows) and a narrow stdout; on Windows the host's own code page does the same.
    "byte-0x81-output-is-caught": expect_run(
        [anchor_case("c1", "t1", probe("raw-fail", "t1", "81"), anchor="x", replacement="y")], 0,
        ["CAUGHT c1: FAIL t1:", "1/1 plants caught"], unwanted=("FAIL",), env=NARROW_LOCALE),
    "non-code-page-text-is-reported": expect_run(
        [anchor_case("c1", "t1", probe("raw-fail", "t1", "e282ace697a5"), anchor="x", replacement="y")], 0,
        ["CAUGHT c1: FAIL t1: \u20ac\u65e5", "1/1 plants caught"], unwanted=("FAIL",), env=NARROW_LOCALE),
}


def run_test(name: str, plant: Path) -> bool:
    with tempfile.TemporaryDirectory(prefix="plant-test-") as directory:
        try:
            why = TESTS[name](plant, Path(directory))
        except (OSError, subprocess.SubprocessError, ValueError) as exc:
            why = f"cannot run: {exc}"
    print(f"ok {name}" if why is None else f"FAIL {name}: {why}")
    return why is None


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--plant", type=Path, default=PLANT, help="the plant.py to test (default: the one beside this)")
    parser.add_argument("--case", action="append", choices=sorted(TESTS), help="run only this test (repeatable)")
    args = parser.parse_args(argv)
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")  # a FAIL line may quote the tool's non-ASCII output
    if not args.plant.is_file():
        print(f"FAIL setup: {args.plant} is absent")
        return 1
    results = [run_test(name, args.plant.resolve()) for name in (args.case or TESTS)]
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
