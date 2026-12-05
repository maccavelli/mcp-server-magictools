#!/usr/bin/env python3
"""Run one Go test in many concurrent copies, with optional busy loops, and count failures.

docs/decisions/0028-PLAN-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md
(Phase 1). A race that a test hits rarely at rest shows under load: this
builds the package's test binary once, starts COPIES copies of it at once,
each running the test COUNT times, while BUSY processes keep CPUs occupied.

Every failed run prints one line beginning "FAIL", with the test's own
message under it, and the driver goes on to the end. It exits 1 when any run
failed or a copy exited non-zero without a FAIL line, 2 when the binary cannot
be built, and 0 when every run passed.

    python3 scripts/stress_go_test.py ./internal/proctable \\
        TestOSTableEscalationKillsTermIgnoringChild --copies 16 --count 12 --busy 12
"""

from __future__ import annotations

import argparse
import subprocess
import sys
import tempfile
from pathlib import Path

BUSY_LOOP = "while True: pass"


def parse_args(argv: list[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("package", help="Go package path, for example ./internal/proctable")
    parser.add_argument("test", help="exact test name")
    parser.add_argument("--copies", type=int, default=16, help="concurrent copies of the test binary")
    parser.add_argument("--count", type=int, default=6, help="runs of the test in each copy")
    parser.add_argument("--busy", type=int, default=0, help="busy-loop processes to run meanwhile")
    args = parser.parse_args(argv)
    if args.copies < 1 or args.count < 1 or args.busy < 0:
        parser.error("--copies and --count must be at least 1, and --busy at least 0")
    return args


def build(package: str, out: Path) -> bool:
    result = subprocess.run(["go", "test", "-c", "-o", str(out), package],
                            capture_output=True, text=True, check=False)
    if result.returncode != 0:
        print(f"FAIL build {package}\n{result.stdout}{result.stderr}", file=sys.stderr)
        return False
    return True


def tally(index: int, output: str, returncode: int) -> tuple[int, int, bool]:
    """Return (passes, failures, ok) for one copy, printing each failure with its message."""
    passes = failures = 0
    detail: list[str] = []  # a verbose run prints its messages between "=== RUN" and its result line
    for line in output.splitlines():
        if line.startswith("=== RUN"):
            detail = []
        elif line.startswith("--- PASS"):
            passes += 1
        elif line.startswith("--- FAIL"):
            failures += 1
            print(f"FAIL copy {index}: {line[len('--- FAIL: '):]}")
            for message in detail:
                print(f"    {message}")
        elif line.startswith("    "):
            detail.append(line.strip())
    ok = returncode == 0 or failures > 0
    if not ok:
        print(f"FAIL copy {index}: exited {returncode} with no FAIL line")
    return passes, failures, ok


def run(args: argparse.Namespace, binary: Path) -> int:
    argv = [str(binary), f"-test.run=^{args.test}$", f"-test.count={args.count}", "-test.v"]
    busy = [subprocess.Popen([sys.executable, "-c", BUSY_LOOP]) for _ in range(args.busy)]
    passes = failures = 0
    all_ok = True
    try:
        copies = [subprocess.Popen(argv, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
                  for _ in range(args.copies)]
        for index, proc in enumerate(copies):
            output, _ = proc.communicate()
            p, f, ok = tally(index, output, proc.returncode)
            passes, failures, all_ok = passes + p, failures + f, all_ok and ok
    finally:
        for proc in busy:
            proc.kill()
            proc.wait()
    total = args.copies * args.count
    print(f"runs={total} passed={passes} failed={failures} busy={args.busy}")
    if passes + failures != total:
        print(f"FAIL tally: {passes + failures} results for {total} runs")
        all_ok = False
    return 0 if all_ok and failures == 0 else 1


def main(argv: list[str]) -> int:
    args = parse_args(argv)
    with tempfile.TemporaryDirectory(prefix="stress-go-test-") as tmp:
        binary = Path(tmp) / "pkg.test"
        if not build(args.package, binary):
            return 2
        return run(args, binary)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
