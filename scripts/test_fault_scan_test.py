#!/usr/bin/env python3
"""Tests for test_fault_scan.py (docs/decisions/0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md,
Amendment 1, rows W14 and W24). They run on any OS: the scan's strace logs are fixtures under
scripts/testdata/test_fault_scan/, and the static check reads Go-source fixtures copied into a temporary directory.

Each case prints `ok <case>` or `FAIL <case>: <why>` and the run goes on; exit 1 on any FAIL.

    python3 scripts/test_fault_scan_test.py [--case NAME]
"""

from __future__ import annotations

import argparse
import importlib
import os
import shutil
import subprocess
import sys
import tempfile
import traceback
from pathlib import Path
from typing import Callable

HERE = Path(__file__).resolve().parent
SCANNER = HERE / "test_fault_scan.py"
FIXTURES = HERE / "testdata" / "test_fault_scan"


def scanner():
    """The scanner module, imported afresh so a planted copy is the one tested."""

    sys.path.insert(0, str(HERE))
    try:
        sys.modules.pop("test_fault_scan", None)
        return importlib.import_module("test_fault_scan")
    finally:
        sys.path.pop(0)


def fixture(name: str) -> str:
    return (FIXTURES / name).read_text(encoding="utf-8")


def faults_of(name: str) -> tuple[int, list[tuple[str, str, str]]]:
    parsed = scanner().parse_log(fixture(name))
    return parsed.markers, [(f.test, f.signal, f.address) for f in parsed.faults]


def expect(got: object, want: object, what: str) -> list[str]:
    return [] if got == want else [f"{what}: got {got!r}, want {want!r}"]


# --- the strace log parser (W14) ---------------------------------------------------------------------------------


def case_attribution() -> list[str]:
    """A fault is attributed to the test whose marker the binary's own process wrote last, a thread's fault counts
    even when its clone's result is logged after it, and judge prints one FAIL fault line per fault."""

    markers, faults = faults_of("attribution.strace")
    problems = expect(markers, 3, "RUN markers")
    problems += expect(faults, [("TestB", "SIGSEGV", "NULL"), ("TestC", "SIGBUS", "0x7f0000001000")], "faults")
    lines, failed = scanner().judge({"internal/x"}, {"internal/x": fixture("attribution.strace")}, 0)
    want = ["FAIL fault internal/x TestB SIGSEGV NULL", "FAIL fault internal/x TestC SIGBUS 0x7f0000001000"]
    problems += expect([line for line in lines if line.startswith("FAIL fault")], want, "judge's fault lines")
    problems += expect(failed, True, "judge failed")
    return problems


def case_pause_ignored() -> list[str]:
    """A `=== PAUSE` line does not move the attribution."""

    return expect(faults_of("pause-ignored.strace")[1], [("TestA", "SIGSEGV", "0x8")], "faults")


def case_name_switch() -> list[str]:
    """`=== NAME` and `=== CONT` move the attribution to the test they name."""

    return expect(faults_of("name-switch.strace")[1],
                  [("TestA", "SIGSEGV", "0x20"), ("TestB", "SIGFPE", "0x4a1b2c")], "faults")


def case_child_pid_ignored() -> list[str]:
    """A child process's markers and faults, and its own threads', are not the test binary's."""

    markers, faults = faults_of("child-pid-ignored.strace")
    return expect(markers, 1, "RUN markers") + expect(faults, [], "faults")


def case_si_user_ignored() -> list[str]:
    """A signal sent by a process (SI_USER, SI_TKILL, SI_QUEUE) is not a hardware fault."""

    return expect(faults_of("si-user-ignored.strace")[1], [], "faults")


def case_no_fault() -> list[str]:
    markers, faults = faults_of("no-fault.strace")
    problems = expect(markers, 2, "RUN markers") + expect(faults, [], "faults")
    lines, failed = scanner().judge({"internal/x"}, {"internal/x": fixture("no-fault.strace")}, 0)
    problems += expect(lines, ["ok scanned 1 test binaries"], "judge's lines") + expect(failed, False, "judge failed")
    return problems


# --- the judgement over a module (W14) ---------------------------------------------------------------------------


def case_missing_binary() -> list[str]:
    """A package `go list` reports with test files that left no log is a FAIL, and the count line is not printed."""

    lines, failed = scanner().judge({"internal/a", "internal/b"}, {"internal/a": fixture("no-fault.strace")}, 0)
    problems = expect("FAIL missing-binary internal/b: no strace log; its test binary did not run under the scan"
                      in lines, True, f"missing-binary line in {lines}")
    problems += expect(any(line.startswith("ok scanned") for line in lines), False, "an ok scanned line")
    return problems + expect(failed, True, "judge failed")


def case_binary_ran_nothing() -> list[str]:
    """A log with no `=== RUN` line is a FAIL: the binary ran no test, so the scan saw nothing."""

    lines, failed = scanner().judge({"internal/a"}, {"internal/a": fixture("binary-ran-nothing.strace")}, 0)
    problems = expect("FAIL binary-ran-nothing internal/a: its log holds no === RUN line" in lines, True,
                      f"binary-ran-nothing line in {lines}")
    problems += expect(any(line.startswith("ok scanned") for line in lines), False, "an ok scanned line")
    return problems + expect(failed, True, "judge failed")


def case_gotest_failed() -> list[str]:
    """A go test exit other than 0 is a FAIL, even with no fault."""

    lines, failed = scanner().judge({"internal/a"}, {"internal/a": fixture("no-fault.strace")}, 1)
    problems = expect("FAIL gotest: go test exited 1" in lines, True, f"gotest line in {lines}")
    return problems + expect(failed, True, "judge failed")


def case_selftest_wrong() -> list[str]:
    """The self-test passes only on exactly one fault, in TestDeref."""

    mod = scanner()
    fault = mod.Fault
    problems: list[str] = []
    for label, faults in (("no fault", []),
                          ("fault in the explicit panic", [fault("TestExplicit", "SIGSEGV", "NULL", "SEGV_MAPERR")]),
                          ("two faults", [fault("TestDeref", "SIGSEGV", "NULL", "SEGV_MAPERR")] * 2)):
        line = mod.judge_selftest(faults, 0)
        problems += expect(line.startswith("FAIL selftest:"), True, f"{label}: {line}")
    line = mod.judge_selftest([fault("TestDeref", "SIGSEGV", "NULL", "SEGV_MAPERR")], 0)
    problems += expect(line.startswith("ok selftest"), True, f"one fault in TestDeref: {line}")
    line = mod.judge_selftest([fault("TestDeref", "SIGSEGV", "NULL", "SEGV_MAPERR")], 1)
    problems += expect(line.startswith("FAIL selftest:"), True, f"go test exit 1: {line}")
    return problems


def case_selftest_gates() -> list[str]:
    """A failing self-test ends the scan with exit 1 before any module is scanned."""

    mod = scanner()
    scanned: list[str] = []

    def selftest() -> bool:
        return False

    def scan_module(root: Path, module: Path, env: dict[str, str]) -> bool:
        scanned.append(str(module))
        return True

    code = mod.run_scan(Path("."), selftest=selftest, scan_module=scan_module)
    return expect(code, 1, "exit") + expect(scanned, [], "modules scanned")


def case_no_strace() -> list[str]:
    """With no strace on PATH the scan prints FAIL no-strace and exits 1."""

    with tempfile.TemporaryDirectory(prefix="fault-scan-path-") as empty:
        result = subprocess.run([sys.executable, str(SCANNER)], cwd=HERE.parent, env={**os.environ, "PATH": empty},
                                capture_output=True, text=True, timeout=60, check=False)
    problems = expect(result.returncode, 1, "exit")
    return problems + expect(result.stdout.startswith("FAIL no-strace:"), True, f"output {result.stdout!r}")


# --- the static check (W24) --------------------------------------------------------------------------------------


def static_on(fixture_name: str, file_name: str = "x_test.go") -> list[str]:
    with tempfile.TemporaryDirectory(prefix="fault-scan-static-") as root:
        package = Path(root) / "pkg"
        package.mkdir()
        shutil.copyfile(FIXTURES / fixture_name, package / file_name)
        return scanner().static_findings(Path(root))


def case_static_client_session() -> list[str]:
    return expect(static_on("static-client-session.go.txt"),
                  ["FAIL static pkg/x_test.go:10 client-session-zero-value"], "findings")


def case_static_nil_conversion() -> list[str]:
    return expect(static_on("static-nil-conversion.go.txt"),
                  ["FAIL static pkg/x_test.go:10 nil-conversion-deref", "FAIL static pkg/x_test.go:11 nil-conversion-deref"],
                  "findings")


def case_static_nil_arg() -> list[str]:
    return expect(static_on("static-nil-arg.go.txt"),
                  ["FAIL static pkg/x_test.go:17 nil-arg derefNil", "FAIL static pkg/x_test.go:18 nil-arg fieldOf"],
                  "findings")


def case_static_nil_arg_guarded() -> list[str]:
    return expect(static_on("static-nil-arg-guarded.go.txt"), [], "findings")


def case_static_windows_file() -> list[str]:
    return expect(static_on("static-windows-file.go.txt", "x_windows_test.go"),
                  ["FAIL static pkg/x_windows_test.go:12 client-session-zero-value"], "findings")


def case_static_not_test_file() -> list[str]:
    """Only *_test.go files are read: production code and testdata are not the check's."""

    return expect(static_on("static-client-session.go.txt", "x.go"), [], "findings")


CASES: dict[str, Callable[[], list[str]]] = {
    "attribution": case_attribution,
    "pause-ignored": case_pause_ignored,
    "name-switch": case_name_switch,
    "child-pid-ignored": case_child_pid_ignored,
    "si-user-ignored": case_si_user_ignored,
    "no-fault": case_no_fault,
    "selftest-wrong": case_selftest_wrong,
    "selftest-gates": case_selftest_gates,
    "missing-binary": case_missing_binary,
    "binary-ran-nothing": case_binary_ran_nothing,
    "gotest-failed": case_gotest_failed,
    "no-strace": case_no_strace,
    "static-client-session": case_static_client_session,
    "static-nil-conversion": case_static_nil_conversion,
    "static-nil-arg": case_static_nil_arg,
    "static-nil-arg-guarded": case_static_nil_arg_guarded,
    "static-windows-file": case_static_windows_file,
    "static-not-test-file": case_static_not_test_file,
}


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--case", choices=sorted(CASES))
    args = parser.parse_args(argv)
    failed = 0
    for name, case in CASES.items():
        if args.case and name != args.case:
            continue
        try:
            problems = case()
        except Exception as exc:  # noqa: BLE001 - a case that raises is reported and the run goes on
            problems = [f"raised {type(exc).__name__}: {exc}; {traceback.format_exc(limit=2).splitlines()[-1]}"]
        if problems:
            failed += 1
            print(f"FAIL {name}: {'; '.join(problems)}")
        else:
            print(f"ok {name}")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
