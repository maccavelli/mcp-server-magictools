#!/usr/bin/env python3
"""Find every hardware fault a test binary takes, so that no test can trigger golang/go#81238 on Windows.

docs/decisions/0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md, Amendment 1, rows W14 and W24.

A Go nil dereference is a hardware access violation. On Windows hosts with AVX-512 or AMX the exception frame Windows
writes on the faulting goroutine's stack can overflow it and kill the test binary with `fatal error: exception
dispatched below goroutine stack bottom`. An explicit panic, an index out of range, a nil map write or a failed type
assertion is a software panic and cannot meet the bug. This scan finds the faults on Linux, where each is a signal.

The scan (Linux only, needs strace): `go test -v -count=1 -tags magictoolstestseam ./...` in the root module and in
fleet/ (GOWORK=off), with CGO_ENABLED=0 and `-exec` pointing back at this script, so each test binary runs under
`strace -f --seccomp-bpf`, logging its stdout writes, its clone calls and every SIGSEGV, SIGBUS, SIGFPE and SIGILL.
A signal counts as a fault only with a kernel si_code (SEGV_*, BUS_*, FPE_*, ILL_*, SI_KERNEL), never one a process
sent (SI_USER, SI_TKILL, SI_QUEUE). Only the test binary's own process counts: its threads are followed through
clone(CLONE_THREAD), and a child process's markers and faults are ignored. A fault is attributed to the test whose
`=== RUN`, `=== CONT` or `=== NAME` line that process wrote last.

Output: `ok selftest` (a generated module with one recovered nil dereference and one explicit panic gives exactly one
fault, in the dereference's test), then per module `ok scanned <n> test binaries` when every package `go list`
reports with test files left a log holding at least one `=== RUN`, and `FAIL fault <package> <test> <signal>
<address>` for each fault. Exit 1 on any FAIL, on a go test exit other than 0, or when strace is absent.

The static check (`--static`, any OS) reads every *_test.go of the tree whatever its build constraints, so it sees
the Windows- and darwin-only tests the scan cannot run, and refuses three shapes: a zero-value
`mcp.ClientSession{}` literal, whose Close dereferences an unset connection; a dereference of a nil conversion,
`*(*T)(nil)` or `(*T)(nil).field`; and a call passing a literal nil to a function declared in the same package's test
files whose body dereferences that parameter with no nil check. Each finding prints `FAIL static <file>:<line>
<shape>`; exit 1 on any.

    python3 scripts/test_fault_scan.py [--root DIR]
    python3 scripts/test_fault_scan.py --static [--root DIR]
"""

from __future__ import annotations

import argparse
import dataclasses
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path
from typing import Callable

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = Path(__file__).resolve()
TAGS = "magictoolstestseam"
SIGNALS = "SIGSEGV,SIGBUS,SIGFPE,SIGILL"
OUT_ENV = "TEST_FAULT_SCAN_OUT"
ROOT_ENV = "TEST_FAULT_SCAN_ROOT"
BEFORE_ANY_TEST = "<before any test>"

LINE_RE = re.compile(r"^(\d+)\s+(.*)$")
FAULT_RE = re.compile(r"^--- (SIG(?:SEGV|BUS|FPE|ILL)) \{(.*)\} ---")
WRITE_RE = re.compile(r'^write\(1, "((?:[^"\\]|\\.)*)"')
MARK_RE = re.compile(r"=== (RUN|CONT|NAME|PAUSE)\s+(\S+)")
CLONE_RE = re.compile(r"^clone3?\(")
RESUMED_RE = re.compile(r"^<\.\.\. clone3? resumed>")
RESULT_RE = re.compile(r"=\s*(\d+)\s*$")
HARDWARE_CODE_RE = re.compile(r"^(?:SEGV_|BUS_|FPE_|ILL_)\w+$|^SI_KERNEL$")


@dataclasses.dataclass(frozen=True)
class Fault:
    test: str
    signal: str
    address: str
    code: str


@dataclasses.dataclass(frozen=True)
class ParsedLog:
    markers: int
    faults: list[Fault]


# --- reading one strace log --------------------------------------------------------------------------------------


def field(body: str, name: str) -> str:
    match = re.search(rf"\b{name}=([^,}}]+)", body)
    return match.group(1).strip() if match else "?"


def is_hardware_fault(code: str) -> bool:
    return bool(HARDWARE_CODE_RE.match(code))


def own_process(lines: list[str]) -> set[str]:
    """The thread ids of the traced binary's own process: the first id in the log (the binary, which exists alone
    until its first clone) and every thread it, or one of its threads, created with CLONE_THREAD. Two passes, because
    a new thread's events can be logged before its clone's result."""

    leader = None
    clones: list[tuple[str, str, bool]] = []
    pending: dict[str, bool] = {}
    for line in lines:
        match = LINE_RE.match(line)
        if not match:
            continue
        tid, rest = match.groups()
        leader = leader or tid
        if CLONE_RE.match(rest):
            is_thread = "CLONE_THREAD" in rest
            if "<unfinished ...>" in rest:
                pending[tid] = is_thread
                continue
        elif RESUMED_RE.match(rest):
            is_thread = pending.pop(tid, False) or "CLONE_THREAD" in rest
        else:
            continue
        result = RESULT_RE.search(rest)
        if result:
            clones.append((tid, result.group(1), is_thread))
    group = {leader} if leader else set()
    grown = True
    while grown:
        grown = False
        for parent, child, is_thread in clones:
            if is_thread and parent in group and child not in group:
                group.add(child)
                grown = True
    return group


def unescape(text: str) -> str:
    return text.encode("latin-1", "backslashreplace").decode("unicode_escape", "replace")


def parse_log(text: str) -> ParsedLog:
    lines = text.splitlines()
    group = own_process(lines)
    current = BEFORE_ANY_TEST
    markers = 0
    faults: list[Fault] = []
    for line in lines:
        match = LINE_RE.match(line)
        if not match:
            continue
        tid, rest = match.groups()
        if tid not in group:
            continue
        fault = FAULT_RE.match(rest)
        if fault:
            signal, body = fault.groups()
            code = field(body, "si_code")
            if is_hardware_fault(code):
                faults.append(Fault(current, signal, field(body, "si_addr"), code))
            continue
        write = WRITE_RE.match(rest)
        if not write:
            continue
        for mark in MARK_RE.finditer(unescape(write.group(1))):
            if mark.group(1) == "PAUSE":
                continue
            markers += mark.group(1) == "RUN"
            current = mark.group(2)
    return ParsedLog(markers, faults)


# --- judging a module and the self-test --------------------------------------------------------------------------


def judge(packages: set[str], logs: dict[str, str], gotest_exit: int) -> tuple[list[str], bool]:
    """Lines to print and whether any is a FAIL, for one module: `packages` are the package directories (relative to
    the repository) that have test files, `logs` the strace log of each test binary that ran, keyed the same way."""

    lines: list[str] = []
    vacuous = False
    for package in sorted(packages - logs.keys()):
        lines.append(f"FAIL missing-binary {package}: no strace log; its test binary did not run under the scan")
        vacuous = True
    faults: list[str] = []
    for package in sorted(logs):
        parsed = parse_log(logs[package])
        if parsed.markers == 0:
            lines.append(f"FAIL binary-ran-nothing {package}: its log holds no === RUN line")
            vacuous = True
        faults += [f"FAIL fault {package} {f.test} {f.signal} {f.address}" for f in parsed.faults]
    if not vacuous:
        lines.append(f"ok scanned {len(logs)} test binaries")
    lines += faults
    if gotest_exit != 0:
        lines.append(f"FAIL gotest: go test exited {gotest_exit}")
    return lines, any(line.startswith("FAIL") for line in lines)


def judge_selftest(faults: list[Fault], gotest_exit: int) -> str:
    tests = [f.test for f in faults]
    if gotest_exit != 0 or tests != ["TestDeref"]:
        return f"FAIL selftest: go test exit {gotest_exit}, faults in {tests}, want exactly one, in TestDeref"
    return "ok selftest: one fault, in TestDeref; none in TestExplicit"


SELFTEST_SOURCE = """package selftest

import "testing"

//go:noinline
func deref(p *int) int {
	return *p
}

func TestDeref(t *testing.T) {
	defer func() { _ = recover() }()
	deref(nil)
}

func TestExplicit(t *testing.T) {
	defer func() { _ = recover() }()
	panic("explicit")
}
"""


# --- running go test under strace --------------------------------------------------------------------------------


def log_key(directory: Path, root: Path) -> str:
    rel = directory.resolve().relative_to(root.resolve()).as_posix()
    return rel or "."


def exec_wrap(argv: list[str]) -> int:
    """go test's -exec: run one test binary under strace and return its exit status."""

    out = Path(os.environ[OUT_ENV])
    key = log_key(Path.cwd(), Path(os.environ[ROOT_ENV]))
    log = out / (key.replace("/", "__") + ".strace")
    command = ["strace", "-f", "--seccomp-bpf", "-qq", "-s", "4096", "-e", "trace=write,clone,clone3",
               "-e", f"signal={SIGNALS}", "-o", str(log), "--", *argv]
    return subprocess.call(command)


def module_env(extra: dict[str, str], out: Path, root: Path) -> dict[str, str]:
    return {**os.environ, "CGO_ENABLED": "0", OUT_ENV: str(out), ROOT_ENV: str(root), **extra}


def go_test(module: Path, root: Path, out: Path, extra: dict[str, str]) -> int:
    command = ["go", "test", "-v", "-count=1", "-timeout", "30m", "-tags", TAGS,
               "-exec", f"{sys.executable} {SCRIPT} --exec-wrap", "./..."]
    output = out / "go-test.out"
    with output.open("w", encoding="utf-8") as sink:
        code = subprocess.call(command, cwd=module, env=module_env(extra, out, root), stdout=sink,
                               stderr=subprocess.STDOUT)
    if code != 0:
        shown = [line for line in output.read_text(encoding="utf-8", errors="replace").splitlines()
                 if line.startswith(("--- FAIL", "FAIL", "panic:", "fatal error")) or "[build failed]" in line]
        for line in shown[:40]:
            print(f"note gotest: {line}")
    return code


def packages_with_tests(module: Path, root: Path, extra: dict[str, str], out: Path) -> set[str] | None:
    command = ["go", "list", "-tags", TAGS, "-f", "{{if or .TestGoFiles .XTestGoFiles}}{{.Dir}}{{end}}", "./..."]
    result = subprocess.run(command, cwd=module, env=module_env(extra, out, root), capture_output=True, text=True,
                            check=False)
    if result.returncode != 0:
        print(f"FAIL go-list {log_key(module, root)}: exit {result.returncode}: {result.stderr.strip()[-400:]}")
        return None
    return {log_key(Path(line), root) for line in result.stdout.splitlines() if line.strip()}


def read_logs(out: Path) -> dict[str, str]:
    return {path.name[: -len(".strace")].replace("__", "/"): path.read_text(encoding="utf-8", errors="replace")
            for path in sorted(out.glob("*.strace"))}


def scan_module(root: Path, module: Path, extra: dict[str, str]) -> bool:
    """Scan one module; print its lines; True when it passed."""

    with tempfile.TemporaryDirectory(prefix="test-fault-scan-") as directory:
        out = Path(directory)
        packages = packages_with_tests(module, root, extra, out)
        if packages is None:
            return False
        code = go_test(module, root, out, extra)
        lines, failed = judge(packages, read_logs(out), code)
    print(f"module {log_key(module, root)}:")
    for line in lines:
        print(line)
    return not failed


def selftest() -> bool:
    with tempfile.TemporaryDirectory(prefix="test-fault-selftest-") as directory:
        module = Path(directory) / "selftest"
        out = Path(directory) / "out"
        module.mkdir()
        out.mkdir()
        (module / "go.mod").write_text("module selftest\n", encoding="utf-8")
        (module / "selftest_test.go").write_text(SELFTEST_SOURCE, encoding="utf-8")
        code = go_test(module, module, out, {"GOWORK": "off"})
        faults = [fault for text in read_logs(out).values() for fault in parse_log(text).faults]
    line = judge_selftest(faults, code)
    print(line)
    return line.startswith("ok")


def run_scan(root: Path, *, selftest: Callable[[], bool] = selftest,
             scan_module: Callable[[Path, Path, dict[str, str]], bool] = scan_module) -> int:
    if not selftest():
        return 1
    passed = True
    for module, extra in ((root, {}), (root / "fleet", {"GOWORK": "off"})):
        passed = scan_module(root, module, extra) and passed
    return 0 if passed else 1


# --- the static check (W24) --------------------------------------------------------------------------------------

SKIP_DIRS = {".git", "testdata", "vendor", "node_modules", "dist", "_archive"}
CLIENT_SESSION_RE = re.compile(r"\bmcp\.ClientSession\{\s*\}")
NIL_CONVERSION_DEREF_RE = re.compile(r"\*\(\*[A-Za-z_][\w.]*(?:\[[^\]]*\])?\)\(nil\)")
NIL_CONVERSION_FIELD_RE = re.compile(r"\(\*[A-Za-z_][\w.]*(?:\[[^\]]*\])?\)\(nil\)\.[A-Za-z_]\w*\b(?!\s*\()")
FUNC_RE = re.compile(r"^func\s+([A-Za-z_]\w*)\s*(?:\[[^\]]*\])?\(([^)]*)\)[^{]*\{", re.MULTILINE)


def code_of(line: str) -> str:
    """The line without a trailing // comment (a // inside a string literal also ends it: that only hides code)."""

    return line.split("//", 1)[0]


def test_files(root: Path) -> list[Path]:
    found: list[Path] = []
    for directory, names, files in os.walk(root):
        names[:] = sorted(name for name in names if name not in SKIP_DIRS)
        found += [Path(directory) / name for name in sorted(files) if name.endswith("_test.go")]
    return found


def pointer_params(params: str) -> list[tuple[int, str]]:
    """(position, name) of each parameter of pointer type, grouped names (`a, b *T`) expanded."""

    out: list[tuple[int, str]] = []
    names: list[str] = []
    position = 0
    for part in (p.strip() for p in params.split(",")):
        if not part:
            continue
        pieces = part.split(None, 1)
        names.append(pieces[0])
        if len(pieces) == 1:
            continue
        kind = pieces[1].strip()
        for name in names:
            if kind.startswith("*"):
                out.append((position, name))
            position += 1
        names = []
    return out


def body_of(text: str, start: int) -> str:
    depth = 0
    for index in range(start, len(text)):
        if text[index] == "{":
            depth += 1
        elif text[index] == "}":
            depth -= 1
            if depth == 0:
                return text[start:index + 1]
    return text[start:]


def nil_unsafe(body: str, name: str) -> bool:
    n = re.escape(name)
    dereferenced = re.search(rf"(?<![\w)\]])\*{n}\b", body) or re.search(rf"\b{n}\.[A-Za-z_]", body)
    checked = re.search(rf"\b{n}\s*[!=]=\s*nil\b|\bnil\s*[!=]=\s*{n}\b", body)
    return bool(dereferenced) and not checked


def call_args(text: str, open_paren: int) -> list[str]:
    depth = 0
    args: list[str] = []
    current: list[str] = []
    for char in text[open_paren:]:
        if char in "([{":
            depth += 1
            if depth == 1:
                continue
        elif char in ")]}":
            depth -= 1
            if depth == 0:
                args.append("".join(current).strip())
                return args
        elif char == "," and depth == 1:
            args.append("".join(current).strip())
            current = []
            continue
        current.append(char)
    return args


def nil_arg_findings(files: list[Path], root: Path) -> list[str]:
    texts = {path: path.read_text(encoding="utf-8", errors="replace") for path in files}
    unsafe: dict[str, set[int]] = {}
    for text in texts.values():
        for match in FUNC_RE.finditer(text):
            body = body_of(text, match.end() - 1)
            positions = {pos for pos, name in pointer_params(match.group(2)) if nil_unsafe(body, name)}
            if positions:
                unsafe[match.group(1)] = positions
    findings: list[tuple[str, int, str]] = []
    for path, text in texts.items():
        for name, positions in unsafe.items():
            for call in re.finditer(rf"(?<![\w.]){re.escape(name)}\s*\(", text):
                if text[:call.start()].rstrip().endswith("func"):
                    continue
                line_start = text.rfind("\n", 0, call.start()) + 1
                if "//" in text[line_start:call.start()]:
                    continue
                args = call_args(text, call.end() - 1)
                if any(pos < len(args) and args[pos] == "nil" for pos in positions):
                    line = text.count("\n", 0, call.start()) + 1
                    findings.append((path.relative_to(root).as_posix(), line, f"nil-arg {name}"))
    return [f"FAIL static {file}:{line} {shape}" for file, line, shape in sorted(findings)]


def static_findings(root: Path) -> list[str]:
    files = test_files(root)
    findings: list[tuple[str, int, str]] = []
    for path in files:
        rel = path.relative_to(root).as_posix()
        for number, line in enumerate(path.read_text(encoding="utf-8", errors="replace").splitlines(), 1):
            code = code_of(line)
            if CLIENT_SESSION_RE.search(code):
                findings.append((rel, number, "client-session-zero-value"))
            if NIL_CONVERSION_DEREF_RE.search(code) or NIL_CONVERSION_FIELD_RE.search(code):
                findings.append((rel, number, "nil-conversion-deref"))
    lines = [f"FAIL static {file}:{line} {shape}" for file, line, shape in sorted(findings)]
    by_package: dict[Path, list[Path]] = {}
    for path in files:
        by_package.setdefault(path.parent, []).append(path)
    for package_files in by_package.values():
        lines += nil_arg_findings(package_files, root)
    return lines


def run_static(root: Path) -> int:
    lines = static_findings(root)
    for line in lines:
        print(line)
    if lines:
        return 1
    print(f"ok static: {len(test_files(root))} test files")
    return 0


def main(argv: list[str]) -> int:
    if argv[:1] == ["--exec-wrap"]:
        return exec_wrap(argv[1:])
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--static", action="store_true", help="the static check of every *_test.go (W24)")
    parser.add_argument("--root", type=Path, default=ROOT)
    args = parser.parse_args(argv)
    if args.static:
        return run_static(args.root)
    if shutil.which("strace") is None:
        print("FAIL no-strace: strace is not on PATH; the scan runs on Linux with strace installed")
        return 1
    return run_scan(args.root)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
