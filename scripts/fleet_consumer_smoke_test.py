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
REAL_FLEET = SCRIPTS.parent / "fleet"
FLEET_MODULE = "github.com/maccavelli/mcp-server-magictools/fleet"
HAND = ("diagnostics", "orchestrator", "stdio", "hfsc", "hfsc/wire", "hfsc/broker", "hfsc/remote", "hfsc/media",
        "hfsc/httpsrc", "hfsc/hfscmcp", "hfsc/hfsctest")
# 0044-MADR row F4: the eight public HFSC packages the consumer smoke imports.
HFSC_PACKAGES = ("hfsc", "hfsc/wire", "hfsc/broker", "hfsc/remote", "hfsc/media", "hfsc/httpsrc", "hfsc/hfscmcp",
                 "hfsc/hfsctest")
# 0046-MADR row K7: CSSA's public packages at its tag, CS3's three included (14).
CSSA_AT_TAG = ("cssa", "cssa/collect", "cssa/cssamcp", "cssa/cssatest", "cssa/dashboard", "cssa/export",
               "cssa/hfsccssa", "cssa/logs", "cssa/metric", "cssa/query", "cssa/redact", "cssa/runtimemetrics",
               "cssa/runtimemetrics/hostcpu", "cssa/wire")


def independent_cssa(fleet: Path) -> list[str]:
    """K7's rule computed apart from the script, with os.walk: the directories under fleet/cssa holding a non-test .go
    file, no path element internal or testdata, none starting with "." or "_"."""

    found = set()
    for dirpath, dirnames, filenames in os.walk(fleet / "cssa"):
        rel = Path(dirpath).relative_to(fleet)
        if any(p in ("internal", "testdata") or p.startswith((".", "_")) for p in rel.parts):
            dirnames[:] = []
            continue
        if any(f.endswith(".go") and not f.endswith("_test.go") for f in filenames):
            found.add(rel.as_posix())
    return sorted(found)


# The packages the consumer imports: the hand list, then CSSA's read from the real tree.
PACKAGES = HAND + tuple(independent_cssa(REAL_FLEET))

# The stub answers `go list -m`, `-retracted -json`, `@latest`, get, build, vet and `list -deps` from a scenario.
STUB = """#!{python}
import json, os, sys
state_path = {state!r}
with open(state_path) as handle:
    state = json.load(handle)
state["calls"].append(sys.argv[1:])
state.setdefault("cwds", []).append(os.getcwd())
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
if args[:2] == ["mod", "edit"]:
    answer()
if args[0] == "build" and state.get("build_error"):
    answer(code=1, err=state["build_error"] + "\\n")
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


def test_cssa_packages_generated_from_tree(_work: Path) -> str | None:
    """K7: on the real tree the list holds cssa/export and cssa/runtimemetrics/hostcpu, equals K7's rule computed
    apart, and is the 14 packages of CSSA's tag; the hand list is the moved three and HFSC's eight."""

    smoke = load_smoke()
    got = smoke.tree_packages(REAL_FLEET, "cssa")
    for name in ("cssa/export", "cssa/runtimemetrics/hostcpu"):
        if name not in got:
            return f"the list lacks {name}: {got}"
    if got != independent_cssa(REAL_FLEET):
        return f"the list {got} differs from K7's rule {independent_cssa(REAL_FLEET)}"
    if tuple(got) != CSSA_AT_TAG:
        return f"the list is {got} ({len(got)}), want the 14 of CSSA's tag {list(CSSA_AT_TAG)}"
    if tuple(smoke.HAND_PACKAGES) != HAND:
        return f"the hand list is {smoke.HAND_PACKAGES}, want {HAND}"
    done = run_smoke(["--list-packages", "--engine", "cssa"])
    if done.returncode != 0 or done.stdout.split() != got:
        return f"--list-packages printed {done.stdout.split()} (exit {done.returncode}), want {got}"
    return None


def test_tree_packages_scratch(work: Path) -> str | None:
    """K7 on a scratch tree: an added package appears in the list, in packages() and in the consumer's imports;
    internal/, testdata/, a test-only directory, and "_" and "." directories do not."""

    smoke = load_smoke()
    fleet = work / "fleet"
    write(fleet, "cssa/cssa.go", "package cssa\n")
    write(fleet, "cssa/added/deeper/deeper.go", "package deeper\n")
    write(fleet, "cssa/internal/core/core.go", "package core\n")
    write(fleet, "cssa/wire/testdata/x/x.go", "package x\n")
    write(fleet, "cssa/onlytests/a_test.go", "package onlytests\n")
    write(fleet, "cssa/_hidden/h.go", "package hidden\n")
    write(fleet, "cssa/.dot/d.go", "package dot\n")
    got = smoke.tree_packages(fleet, "cssa")
    if got != ["cssa", "cssa/added/deeper"]:
        return f"the scratch list is {got}, want ['cssa', 'cssa/added/deeper']"
    names = smoke.packages(fleet)
    if "cssa/added/deeper" not in names or "cssa/internal/core" in names:
        return f"packages() is {names}"
    if f'_ "{FLEET_MODULE}/cssa/added/deeper"' not in smoke.main_go(names):
        return "the consumer does not import the added package"
    return None


def test_changelog_names_every_public_cssa_package(work: Path) -> str | None:
    """K7, Y6's read: the tag's entry must name every listed package; an entry omitting one fails, naming it."""

    smoke = load_smoke()
    names = ["cssa", "cssa/export", "cssa/wire"]
    full = "# Changelog\n\n## v0.5.0\n\n" + "".join(f"- `fleet/{n}`: x.\n" for n in names) + "\n## v0.4.0\n\n- `fleet/cssa/wire`\n"
    if smoke.changelog_missing_packages(full, "fleet/v0.5.0", names):
        return "a full entry was refused"
    short = full.replace("- `fleet/cssa/export`: x.\n", "", 1)
    if smoke.changelog_missing_packages(short, "fleet/v0.5.0", names) != ["cssa/export"]:
        return f"an entry omitting cssa/export: {smoke.changelog_missing_packages(short, 'fleet/v0.5.0', names)}"
    if smoke.changelog_missing_packages(full, "fleet/v0.9.9", names) != names:
        return "a tag with no entry passed"
    fleet = work / "fleet"
    for n in names:
        write(fleet, f"{n}/{n.rsplit('/', 1)[-1]}.go", "package x\n")
    write(fleet, "CHANGELOG.md", short)
    done = run_smoke(["--fleet-dir", str(fleet), "--changelog-packages", "fleet/v0.5.0"])
    if done.returncode != 1 or "cssa/export" not in done.stdout:
        return f"the CLI read over a short entry: exit {done.returncode}: {done.stdout.strip()!r}"
    write(fleet, "CHANGELOG.md", full)
    done = run_smoke(["--fleet-dir", str(fleet), "--changelog-packages", "fleet/v0.5.0"])
    return None if done.returncode == 0 and done.stdout.strip() == "ok changelog-packages" else (
        f"the CLI read over a full entry: exit {done.returncode}: {done.stdout.strip()!r}")


GO_MCP_LIB = "github.com/maccavelli/go-mcp-lib"


def pinned_case(scenario: dict[str, object], version: str, expect: str | None) -> Test:
    """Row Y7's pinned-core case against the stub go: the require edit and the build run in a copy of the fleet
    module, never in it; expect None for `ok pinned-core`, else a FAIL substring."""

    def run(work: Path) -> str | None:
        fleet = stand_in(work, ("cssa/cssamcp",))
        before = (fleet / "go.mod").read_text(encoding="utf-8")
        go, state_path = stub(work, **({"module": GO_MCP_LIB, "listed": "v0.1.0"} | scenario))
        done = run_smoke(["--fleet-dir", str(fleet), "--pinned-core", version], {"GO_BIN": str(go)})
        out = done.stdout.strip()
        state = json.loads(state_path.read_text(encoding="utf-8"))
        if (fleet / "go.mod").read_text(encoding="utf-8") != before:
            return "the checkout's go.mod was written"
        if any(Path(cwd).resolve() == fleet.resolve() for cwd in state.get("cwds", [])):
            return "a go command ran in the checkout, not in a copy"
        if expect is None:
            want = [["mod", "edit", f"-require={GO_MCP_LIB}@{version}"], ["list", "-m", GO_MCP_LIB], ["build", "./cssa/cssamcp"]]
            if done.returncode != 0 or out != "ok pinned-core" or state["calls"] != want:
                return f"exit {done.returncode}: {out!r}, calls {state['calls']}"
            return None
        if done.returncode != 1 or not out.startswith("FAIL pinned-core:") or expect not in out:
            return f"exit {done.returncode}, want 1 and FAIL pinned-core with {expect!r}: {out!r}"
        return None

    return run


def pinned_refused_before_go(work: Path) -> str | None:
    """A --pinned-core value that is not vX.Y.Z is refused before any go command."""

    fleet = stand_in(work, ("cssa/cssamcp",))
    go, state_path = stub(work)
    done = run_smoke(["--fleet-dir", str(fleet), "--pinned-core", "0.1.0"], {"GO_BIN": str(go)})
    if done.returncode != 1 or "refused before go runs" not in done.stdout or calls(state_path):
        return f"exit {done.returncode}: {done.stdout.strip()!r}, calls {calls(state_path)}"
    return None


TESTS: dict[str, Test] = {
    "pinned-core-ok": pinned_case({}, "v0.1.0", None),
    "pinned-core-other-selected": pinned_case({"listed": "v0.2.0"}, "v0.1.0", f"{GO_MCP_LIB} v0.2.0"),
    "pinned-core-build-fails": pinned_case({"build_error": "undefined: mcp.ResourceLinkResult"}, "v0.1.0",
                                           "ResourceLinkResult"),
    "pinned-core-refused-before-go": pinned_refused_before_go,
    "build-ok": build_case(PACKAGES, True),
    # A hand-listed package absent from the module fails the build (a tree-read package absent is not listed).
    "build-package-missing": build_case(tuple(p for p in PACKAGES if p != "hfsc/hfsctest"), False, "hfsc/hfsctest"),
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
    "cssa-packages-generated-from-tree": test_cssa_packages_generated_from_tree,
    "tree-packages-scratch": test_tree_packages_scratch,
    "changelog-names-every-public-cssa-package": test_changelog_names_every_public_cssa_package,
}


def run_test(name: str) -> bool:
    with tempfile.TemporaryDirectory(prefix="fleet-consumer-test-") as scratch:
        try:
            why = TESTS[name](Path(scratch))
        except (OSError, RuntimeError, AttributeError, subprocess.SubprocessError, json.JSONDecodeError) as exc:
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
