#!/usr/bin/env python3
"""Tests for fleet_consumer_smoke.py (0048-MADR G7, P2), over a temporary stand-in module, never the tree.

consumer-build runs the real go over a stand-in fleet module (every package name, no dependencies) in a temporary
directory. consumer-tagged runs against a stub go (GO_BIN), a Python script that answers from a scenario file and
counts its calls, so no proxy is reached; the latest-version wait is injected, so no test sleeps.

Each test prints `ok <name>` or `FAIL <name>: <why>` and the run goes on; exit 1 on any FAIL.

    python3 scripts/fleet_consumer_smoke_test.py [--case NAME ...]
"""

from __future__ import annotations

import argparse
import importlib.util
import json
import os
import stat
import subprocess
import sys
import tempfile
from collections.abc import Callable
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parent
SMOKE = SCRIPTS / "fleet_consumer_smoke.py"
FLEET_MODULE = "github.com/maccavelli/mcp-server-magictools/fleet"
PACKAGES = ("diagnostics", "orchestrator", "stdio", "hfsc", "hfsc/wire", "hfsc/broker", "hfsc/remote", "hfsc/media",
            "hfsc/httpsrc", "hfsc/hfscmcp", "hfsc/hfsctest")
# 0044-MADR row F4: the eight public HFSC packages the consumer smoke imports.
HFSC_PACKAGES = ("hfsc", "hfsc/wire", "hfsc/broker", "hfsc/remote", "hfsc/media", "hfsc/httpsrc", "hfsc/hfscmcp",
                 "hfsc/hfsctest")

# The stub answers `go list -m`, `-retracted -json`, `@latest`, get, build, vet and `list -deps` from a scenario.
STUB = """#!{python}
import json, sys
state_path = {state!r}
with open(state_path) as handle:
    state = json.load(handle)
state["calls"].append(sys.argv[1:])
args = sys.argv[1:]
def save():
    with open(state_path, "w") as handle:
        json.dump(state, handle)
def answer(out="", code=0, err=""):
    save()
    sys.stdout.write(out)
    sys.stderr.write(err)
    sys.exit(code)
if args[:2] == ["list", "-m"] and len(args) == 3:
    if state.get("resolve_error"):
        answer(code=1, err=state["resolve_error"] + "\\n")
    answer(state["module"] + " " + state["listed"] + "\\n")
if args[:3] == ["list", "-m", "-retracted"]:
    info = {{"Path": state["module"], "Version": state["listed"]}}
    if state.get("retracted"):
        info["Retracted"] = state["retracted"]
    answer(json.dumps(info))
if args[:3] == ["list", "-m", "-json"]:
    latest = state["latest"].pop(0) if len(state["latest"]) > 1 else state["latest"][0]
    answer(json.dumps({{"Path": state["module"], "Version": latest}}))
if args[:2] == ["list", "-deps"]:
    answer("\\n".join(state["module"] + "/" + p for p in state["packages"]) + "\\n")
if args[0] in ("get", "build", "vet"):
    answer()
answer(code=3, err="stub: unexpected " + " ".join(args) + "\\n")
"""


def load_smoke():
    spec = importlib.util.spec_from_file_location("fleet_consumer_smoke", SMOKE)
    if spec is None or spec.loader is None:
        raise RuntimeError(f"cannot load {SMOKE}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def write(root: Path, rel: str, text: str) -> None:
    path = root / rel
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


def stand_in(root: Path, packages: tuple[str, ...] = PACKAGES) -> Path:
    fleet = root / "fleet"
    write(fleet, "go.mod", f"module {FLEET_MODULE}\n\ngo 1.27.5\n")
    for name in packages:
        base = name.rsplit("/", 1)[-1]
        write(fleet, f"{name}/{base}.go", f"// Package {base} is a stand-in.\npackage {base}\n")
    return fleet


def run_smoke(args: list[str], env: dict[str, str] | None = None) -> subprocess.CompletedProcess[str]:
    full = dict(os.environ)
    full.update(env or {})
    return subprocess.run([sys.executable, str(SMOKE), *args], capture_output=True, text=True, check=False,
                          env=full, timeout=600)


def stub(work: Path, **scenario: object) -> tuple[Path, Path]:
    state = {"module": FLEET_MODULE, "listed": "v0.2.0", "latest": ["v0.2.0"], "packages": list(PACKAGES),
             "calls": []} | scenario
    state_path = work / "state.json"
    state_path.write_text(json.dumps(state), encoding="utf-8")
    path = work / "go-stub"
    path.write_text(STUB.format(python=sys.executable, state=str(state_path)), encoding="utf-8")
    path.chmod(path.stat().st_mode | stat.S_IXUSR)
    return path, state_path


def calls(state_path: Path) -> list[list[str]]:
    return json.loads(state_path.read_text(encoding="utf-8"))["calls"]


Test = Callable[[Path], "str | None"]  # quoted: a runtime expression, and `|` on types needs Python 3.10


def build_case(packages: tuple[str, ...], expect_ok: bool, reason: str = "", broken: bool = False) -> Test:
    def run(work: Path) -> str | None:
        fleet = stand_in(work, packages)
        target = work / "nowhere" if broken else fleet
        done = run_smoke(["--fleet-dir", str(target)])
        out = done.stdout.strip()
        if expect_ok:
            return None if done.returncode == 0 and out == "ok consumer-build" else f"exit {done.returncode}: {out!r}"
        if done.returncode == 1 and out.startswith("FAIL consumer-build:") and reason in out:
            return None
        return f"exit {done.returncode}, want 1 and FAIL consumer-build with {reason!r}: {out!r}"

    return run


def tagged_in_process(scenario: dict[str, object], expect: str | None, waits: list[float]) -> Test:
    """consumer_tagged with the stub go and an injected sleep; expect None for success, else a FAIL substring.
    waits is the exact list of sleeps wanted."""

    def run(work: Path) -> str | None:
        smoke = load_smoke()
        path, state = stub(work, **scenario)
        slept: list[float] = []
        old = os.environ.get("GO_BIN")
        os.environ["GO_BIN"] = str(path)
        try:
            smoke.consumer_tagged("fleet/v0.2.0", sleep=slept.append)
            failure = None
        except smoke.SmokeFailure as exc:
            failure = str(exc)
        finally:
            if old is None:
                os.environ.pop("GO_BIN", None)
            else:
                os.environ["GO_BIN"] = old
        if slept != waits:
            return f"slept {slept}, want {waits}"
        if expect is None:
            return None if failure is None else f"failed: {failure}"
        if failure is None or expect not in failure:
            return f"want a failure with {expect!r}, got {failure!r}; calls {calls(state)}"
        return None

    return run


def mapping(_work: Path) -> str | None:
    smoke = load_smoke()
    want = {"fleet/v0.2.0": "v0.2.0", "fleet/v1.10.3": "v1.10.3", "v0.2.0": None, "fleet/0.2.0": None,
            "fleet/v0.2": None, "fleet/v0.2.0-rc.1": None, "fleet/v0.2.0 ": None}
    got = {tag: smoke.tag_to_version(tag) for tag in want}
    return None if got == want else f"mapped {got}, want {want}"


def refused_before_go(tag: str) -> Test:
    def run(work: Path) -> str | None:
        path, state = stub(work)
        done = run_smoke(["--version", tag], {"GO_BIN": str(path)})
        if done.returncode != 1 or "refused before go runs" not in done.stdout:
            return f"exit {done.returncode}: {done.stdout.strip()!r}"
        return None if not calls(state) else f"go ran: {calls(state)}"

    return run


def unknown_version(work: Path) -> str | None:
    """The plant fleet/v0.9.9 fails in resolution, with a message naming v0.9.9, not in argument parsing."""

    path, state = stub(work, resolve_error=f"go: {FLEET_MODULE}@v0.9.9: invalid version: unknown revision v0.9.9")
    done = run_smoke(["--version", "fleet/v0.9.9"], {"GO_BIN": str(path)})
    out = done.stdout.strip()
    if done.returncode != 1 or not out.startswith("FAIL consumer-tagged:") or "v0.9.9" not in out:
        return f"exit {done.returncode}: {out!r}"
    first = calls(state)[0] if calls(state) else []
    return None if first == ["list", "-m", f"{FLEET_MODULE}@v0.9.9"] else f"first go call {first}, want the resolution"


def tagged_cli_ok(work: Path) -> str | None:
    path, _ = stub(work)
    done = run_smoke(["--version", "fleet/v0.2.0"], {"GO_BIN": str(path)})
    return None if done.returncode == 0 and done.stdout.strip() == "ok consumer-tagged" else (
        f"exit {done.returncode}: {done.stdout.strip()!r}")


def default_wait(_work: Path) -> str | None:
    smoke = load_smoke()
    return None if smoke.LATEST_WAIT_SECONDS == 300 else f"wait is {smoke.LATEST_WAIT_SECONDS}, want 300"


def hfsc_packages(_work: Path) -> str | None:
    """Row F4: the smoke's PACKAGES names every public HFSC package, and every package this test stands in."""

    smoke = load_smoke()
    missing = [name for name in HFSC_PACKAGES if name not in smoke.PACKAGES]
    if missing:
        return f"PACKAGES lacks {missing}"
    return None if tuple(smoke.PACKAGES) == PACKAGES else f"PACKAGES is {smoke.PACKAGES}, want {PACKAGES}"


TESTS: dict[str, Test] = {
    "build-ok": build_case(PACKAGES, True),
    "build-package-missing": build_case(PACKAGES[:-1], False, PACKAGES[-1]),
    "build-broken-replace": build_case(PACKAGES, False, "holds no go.mod", broken=True),
    "tag-mapping": mapping,
    "refuse-bare-version": refused_before_go("v0.2.0"),
    "refuse-no-v": refused_before_go("fleet/0.2.0"),
    "unknown-version-plant": unknown_version,
    "tagged-cli-ok": tagged_cli_ok,
    "tagged-ok-no-wait": tagged_in_process({}, None, []),
    "tagged-wrong-version": tagged_in_process({"listed": "v0.2.1"}, f"{FLEET_MODULE} v0.2.1", []),
    "tagged-retracted": tagged_in_process({"retracted": ["broken"]}, "retracted", []),
    "latest-stale-once": tagged_in_process({"latest": ["v0.1.0", "v0.2.0"]}, None, [300]),
    "latest-stale-twice": tagged_in_process({"latest": ["v0.1.0", "v0.1.0"]}, "on the second read", [300]),
    "latest-newer-ok": tagged_in_process({"latest": ["v0.3.0"]}, None, []),
    "tagged-package-missing": tagged_in_process({"packages": list(PACKAGES[:-1])}, PACKAGES[-1], []),
    "wait-is-300": default_wait,
    "packages-include-hfsc": hfsc_packages,
}


def run_test(name: str) -> bool:
    with tempfile.TemporaryDirectory(prefix="fleet-consumer-test-") as scratch:
        try:
            why = TESTS[name](Path(scratch))
        except (OSError, RuntimeError, subprocess.SubprocessError, json.JSONDecodeError) as exc:
            why = f"cannot run: {exc}"
    print(f"ok {name}" if why is None else f"FAIL {name}: {why}")
    return why is None


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--case", action="append", choices=sorted(TESTS), help="run only this test (repeatable)")
    args = parser.parse_args(argv)
    if not SMOKE.is_file():
        print(f"FAIL setup: {SMOKE} is absent")
        return 1
    results = [run_test(name) for name in (args.case or TESTS)]
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
