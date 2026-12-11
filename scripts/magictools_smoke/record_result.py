#!/usr/bin/env python3
"""Record one PASS, FAIL, or NOTE line in the smoke-test ledger."""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

from common import Results, Testbed


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--testbed", type=Path, default=None, help="testbed directory; default: ~/magictools-smoke")
    parser.add_argument("status", choices=("PASS", "FAIL", "NOTE"))
    parser.add_argument("message")
    args = parser.parse_args(sys.argv[1:] if argv is None else argv)
    testbed = Testbed.resolve(root=args.testbed)
    results = Results(testbed.results)
    results.record(args.status, args.message)
    return 1 if args.status == "FAIL" else 0


if __name__ == "__main__":
    raise SystemExit(main())
