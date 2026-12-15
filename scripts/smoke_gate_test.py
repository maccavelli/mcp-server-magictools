#!/usr/bin/env python3
"""Tests of the local smoke gate, over fakes only (0045-MADR G1, G4, L1 to L25, P1c, P1d; PLAN Phase 11).

Every case builds a sandbox in the system temporary directory: a fake installed binary that answers `service
status --json`, `stop` and `start` from a state file and records each call with its environment, a fake service
definition naming it, a temporary "live" tree, a temporary home, state directory and work root, and a temporary
repository whose scripts/magictools_smoke/ci_smokes.py is a fake harness (scripts/plant.py is the real one, copied
in). A thread of this process opens and closes the fake service's ports from the state file. The gate runs with
--seams naming that sandbox, and refuses to run without --seams while MAGICTOOLS_SMOKE_GATE_TESTING is set, which
this file sets before anything else. No case reaches launchctl, systemctl, schtasks, the real installed binary, the
real home or a live port (48080, 48081, 48098, 48099 or a discovery port, 11434 included).

    python3 scripts/smoke_gate_test.py                 # every case
    python3 scripts/smoke_gate_test.py --case NAME     # one case (repeatable)

Each case prints "ok <case>", "FAIL <case>: <why>" or "skip <case>: <why>", and the run goes on; exit 1 on any
FAIL, 2 when the harness cannot run.
"""

from __future__ import annotations

import os

os.environ["MAGICTOOLS_SMOKE_GATE_TESTING"] = "1"  # the gate refuses to run without --seams while this is set

import argparse  # noqa: E402
import contextlib  # noqa: E402
import errno  # noqa: E402
import importlib.util  # noqa: E402
import io  # noqa: E402
import json  # noqa: E402
import plistlib  # noqa: E402
import shutil  # noqa: E402
import signal  # noqa: E402
import socket  # noqa: E402
import subprocess  # noqa: E402
import sys  # noqa: E402
import tempfile  # noqa: E402
import threading  # noqa: E402
import time  # noqa: E402
from collections.abc import Callable  # noqa: E402
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer  # noqa: E402
from pathlib import Path  # noqa: E402
from unittest import mock  # noqa: E402

SCRIPTS = Path(__file__).resolve().parent
GATE = SCRIPTS / "smoke_gate.py"
PLANT = SCRIPTS / "plant.py"
MAKEFILE = SCRIPTS.parent / "Makefile"
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from magictools_smoke import ci_smokes  # noqa: E402

POSIX = os.name == "posix"
WINDOWS = os.name == "nt"
HOST = ci_smokes.platform_key()
LIVE_PORTS = frozenset({48080, 48081, 48098, 48099, *ci_smokes.DISCOVER_PORTS})
APP = "mcp-server-magictools"
LAUNCHD_LABEL = "com.magictools.mcp-server-magictools"
FAST_TIMEOUTS = {"run_lock": 60, "restore_lock": 60, "armed": 10, "verify_stop": 2, "health": 3,
                 "restore_result": 90, "service_action": 60, "poll": 0.05}


class CaseError(Exception):
    """The case cannot be set up; reported as its FAIL line."""


# --- the gate under test, loaded in-process for the cases that inject a seam ----------------------------------

_GATE_MODULE = None


def gate_module():
    global _GATE_MODULE
    if _GATE_MODULE is None:
        if not GATE.is_file():
            raise CaseError(f"{GATE.name} does not exist")
        spec = importlib.util.spec_from_file_location("smoke_gate_under_test", GATE)
        module = importlib.util.module_from_spec(spec)
        sys.modules[spec.name] = module
        spec.loader.exec_module(module)
        _GATE_MODULE = module
    return _GATE_MODULE


# --- fakes -------------------------------------------------------------------------------------------------------

def free_port() -> int:
    while True:
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
            sock.bind(("127.0.0.1", 0))
            port = sock.getsockname()[1]
        if port not in LIVE_PORTS:
            return port


FAKE_SERVICE = r'''
import json, os, sys, time
from pathlib import Path

HERE = Path(__file__).resolve().parent
STATE = HERE / "fake-service-state.json"
LOG = HERE / "fake-service-log.jsonl"


def load():
    for _ in range(50):
        try:
            return json.loads(STATE.read_text())
        except (OSError, ValueError):
            time.sleep(0.02)
    raise SystemExit("fake service: cannot read its state")


def save(state):
    tmp = STATE.with_name(f"state.{os.getpid()}.tmp")
    tmp.write_text(json.dumps(state))
    os.replace(tmp, STATE)


def record(sub, **more):
    entry = {"exe": str(HERE), "argv": sys.argv[1:], "sub": sub, "t": time.time_ns(), "pid": os.getpid(),
             "env": dict(os.environ), **more}
    with LOG.open("a") as handle:
        handle.write(json.dumps(entry) + "\n")


args = sys.argv[1:]
sub = args[1] if len(args) > 1 and args[0] == "service" else " ".join(args)
record(sub)
if sub not in ("status", "stop", "start"):
    print(f"fake service: {sub} is not allowed (0045-MADR L8)")
    sys.exit(9)
state = load()
if sub == "status":
    running = state["running"]
    if running and state.get("slow_status_when_running"):
        time.sleep(state["slow_status_when_running"])
    print(json.dumps({"status": "running" if running else "stopped", "ready": running,
                      "registration": state["registered"], "loaded": running, "enabled": state["enabled"],
                      "manager_process": "4242" if running else "stopped",
                      "readiness": "identity-verified" if running else "not-ready", "stale": False}, indent=2))
    sys.exit(0)
if sub == "stop":
    effect = state.get("stop_effect", "stops")
    if effect in ("stops", "status-only"):
        state["running"] = False
        state["stopped_at"] = time.time()
        if effect == "stops":
            state["listening"] = False
        if state.get("platform") == "win32":
            state["enabled"] = "false"
    save(state)
    sys.exit(0)
time.sleep(state.get("start_delay", 0))
state = load()
if state.get("start_exit", 0):
    record("start-failed")
    sys.exit(state["start_exit"])
state.update(running=True, listening=True, stopped_at=None, enabled="true",
             healthy=state.get("start_effect", "runs") != "no-health")
save(state)
record("start-done")
sys.exit(0)
'''

FAKE_HARNESS = r'''
import json, os, subprocess, sys, tempfile, time
from pathlib import Path

args = sys.argv[1:]
scenario = json.loads(Path(os.environ["FAKE_HARNESS_SCENARIO"]).read_text())


def values(name):
    return [args[i + 1] for i, a in enumerate(args) if a == name and i + 1 < len(args)]


snapshot = values("--live-snapshot")
only = values("--only")
planted = Path("planted.txt").read_text().strip() if Path("planted.txt").is_file() else "UNPLANTED"
snapshot_ok = False
if snapshot:
    try:
        snapshot_ok = json.loads(Path(snapshot[0]).read_text()).get("format") == "magictools-live-snapshot/1"
    except (OSError, ValueError):
        snapshot_ok = False


def note(event):
    entry = {"event": event, "argv": args, "cwd": os.getcwd(), "t": time.time_ns(), "pid": os.getpid(),
             "TMPDIR": os.environ.get("TMPDIR"), "planted": planted, "snapshot_ok": snapshot_ok}
    with open(scenario["record"], "a") as handle:
        handle.write(json.dumps(entry) + "\n")


note("start")
if not snapshot_ok:
    print(f"FAIL harness: cannot read the live snapshot {snapshot[0] if snapshot else '(none)'}", flush=True)
    note("end")
    sys.exit(2)
if only:
    key = "planted" if planted.startswith("PLANTED") else "baseline"
    bad = False
    for case in only:
        outcome = scenario.get("cases", {}).get(case, {}).get(key, "ok")
        if outcome == "ok":
            print(f"ok {case}", flush=True)
        elif outcome == "blocked":
            print(f"blocked {case}: discover-ports 11434; waits for go-llmprovider-sdk 0102 and L20's redirect",
                  flush=True)
            bad = True
        else:
            print(f"FAIL {case}: {outcome}", flush=True)
            bad = True
    note("end")
    sys.exit(1 if bad else 0)
if scenario.get("started"):
    Path(scenario["started"]).write_text(str(os.getpid()))
for action in scenario.get("actions", []):
    if "sleep" in action:
        time.sleep(action["sleep"])
    elif "write" in action:
        path = Path(action["write"])
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(action["text"])
    elif "flip" in action:
        path = Path(action["flip"])
        st = path.stat()
        data = bytearray(path.read_bytes())
        data[-1] ^= 0xFF
        path.write_bytes(bytes(data))
        os.utime(path, ns=(st.st_atime_ns, st.st_mtime_ns))
    elif "remove" in action:
        Path(action["remove"]).unlink()
    elif "relink" in action:
        path = Path(action["relink"])
        st = path.lstat()
        path.unlink()
        os.symlink(action["target"], path)
        os.utime(path, ns=(st.st_atime_ns, st.st_mtime_ns), follow_symlinks=False)
    elif "listen" in action:
        code = ("import socket, time\ns = socket.socket()\ns.bind(('127.0.0.1', %d))\ns.listen()\n"
                "time.sleep(120)\n" % action["listen"])
        child = subprocess.Popen([sys.executable, "-c", code], start_new_session=(os.name == "posix"))
        Path(action["pidfile"]).write_text(str(child.pid))
        time.sleep(0.5)
lines = list(scenario.get("lines", ["ok version", "ok smoke1"]))
if "--keep" in args and scenario.get("kept"):
    work = Path(tempfile.mkdtemp(prefix="magictools-smoke-"))
    for case, files in scenario["kept"].items():
        for rel, text in files.items():
            path = work / case / rel
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(text)
    lines.append(f"note harness: case directories kept in {work}")
for line in lines:
    print(line, flush=True)
note("end")
default = 1 if any(not line.startswith(("ok ", "note ", "skip ")) for line in lines) else 0
sys.exit(scenario.get("exit", default))
'''


class FakeServiceHost(threading.Thread):
    """Opens the fake service's IDE port (with /health) and LLM port while its state says it listens, and
    turns it back on when the state asks it to come back (L14)."""

    def __init__(self, sandbox: Sandbox) -> None:
        super().__init__(daemon=True)
        self.sandbox = sandbox
        self.halt = threading.Event()
        self.servers: dict[int, object] = {}

    def run(self) -> None:
        while not self.halt.is_set():
            state = self.sandbox.read_state()
            if state is not None:
                self.step(state)
            time.sleep(0.03)
        for port in list(self.servers):
            self.close(port)

    def step(self, state: dict) -> None:
        stopped_at = state.get("stopped_at")
        back = state.get("come_back_after")
        if (not state["running"] and back is not None and stopped_at and not state.get("came_back")
                and time.time() >= stopped_at + back):
            state.update(running=True, listening=True, came_back=True, stopped_at=None)
            self.sandbox.write_state(state)
        want: dict[int, str] = {}
        if state.get("listening"):
            want[state["ide_port"]] = "health" if state.get("healthy", True) else "unhealthy"
            want[state.get("llm_listen_port") or state["llm_port"]] = "plain"
        for port in state.get("extra_listen", []):
            want[port] = "plain"
        for port in list(self.servers):
            if port not in want or self.servers[port][0] != want[port]:
                self.close(port)
        for port, kind in want.items():
            if port not in self.servers:
                self.open(port, kind)

    def open(self, port: int, kind: str) -> None:
        code = 200 if kind == "health" else 503

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self) -> None:  # noqa: N802
                body = b'{"status":"ok"}'
                self.send_response(code if self.path == "/health" else 404)
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def log_message(self, *args: object) -> None:
                return

        ThreadingHTTPServer.allow_reuse_address = True
        try:
            server = ThreadingHTTPServer(("127.0.0.1", port), Handler)
        except OSError:
            return
        server.daemon_threads = True
        threading.Thread(target=server.serve_forever, kwargs={"poll_interval": 0.05}, daemon=True).start()
        self.servers[port] = (kind, server)

    def close(self, port: int) -> None:
        _, server = self.servers.pop(port)
        server.shutdown()
        server.server_close()


def git(repo: Path, *args: str) -> str:
    env = dict(os.environ, GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull, GIT_AUTHOR_NAME="smoke",
               GIT_AUTHOR_EMAIL="smoke@example.invalid", GIT_COMMITTER_NAME="smoke",
               GIT_COMMITTER_EMAIL="smoke@example.invalid")
    result = subprocess.run(["git", "-C", str(repo), *args], env=env, capture_output=True, text=True, check=False)
    if result.returncode != 0:
        raise CaseError(f"git {' '.join(args)}: {result.stderr.strip()}")
    return result.stdout.strip()


class Sandbox:
    """One case's fake world: home, live tree, fake binary and definition, repository, state and work roots."""

    def __init__(self, root: Path, *, platform: str = HOST, running: bool = True, registered: bool = True,
                 enabled: str = "true", definition: bool = True, git_repo: bool = True,
                 llm_port_line: str | None = None, scenario: dict | None = None, **state: object) -> None:
        self.root = root
        self.platform = platform
        self.home = root / "home"
        self.repo = root / "repo"
        self.state_dir = root / "state"
        self.work = root / "work"
        self.tmp = root / "tmp"
        self.runtime = root / "runtime"
        for directory in (self.home, self.repo, self.work, self.tmp, self.runtime):
            directory.mkdir(parents=True)
        self.ide_port, self.llm_port = free_port(), free_port()
        self.harness_ports = (free_port(), free_port())
        self.extra_env: dict[str, str] = {}
        self.dropped_env: set[str] = set()
        self.bin_dir = self.home / ".local" / "bin"
        self.binary = self.write_fake_binary(self.bin_dir)
        self.write_state(dict(platform=platform, running=running, registered=registered, enabled=enabled,
                              listening=running, healthy=True, ide_port=self.ide_port, llm_port=self.llm_port,
                              stopped_at=None, **state))
        self.task_xml = root / "task.xml" if platform == "win32" else None
        if definition:
            self.write_definition()
        self.live_roots = ci_smokes.real_default_paths(platform, self.env(), self.home)
        self.write_live_tree(llm_port_line)
        self.scenario_path = root / "scenario.json"
        self.harness_log = root / "harness-log.jsonl"
        self.started = root / "harness-started"
        self.set_scenario(**(scenario or {}))
        self.write_repo(git_repo)
        self.seams_path = root / "seams.json"
        self.write_seams()
        self.host = FakeServiceHost(self)
        self.pids: list[int] = []

    # the fake binary, its state and its definition

    def write_fake_binary(self, directory: Path) -> Path:
        directory.mkdir(parents=True, exist_ok=True)
        script = directory / "fake_service.py"
        script.write_text(FAKE_SERVICE, encoding="utf-8")
        if WINDOWS:
            wrapper = directory / f"{APP}.cmd"
            wrapper.write_text(f'@"{sys.executable}" -I "{script}" %*\r\n', encoding="utf-8")
            return wrapper
        binary = directory / APP
        interpreter = sys.executable if " " not in sys.executable else "/usr/bin/env python3"
        binary.write_text(f"#!{interpreter} -I\n" + FAKE_SERVICE, encoding="utf-8")
        binary.chmod(0o755)
        return binary

    @property
    def state_file(self) -> Path:
        return self.bin_dir / "fake-service-state.json"

    def read_state(self) -> dict | None:
        try:
            return json.loads(self.state_file.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            return None

    def write_state(self, state: dict) -> None:
        tmp = self.state_file.with_name("state.test.tmp")
        tmp.write_text(json.dumps(state), encoding="utf-8")
        os.replace(tmp, self.state_file)

    def update_state(self, **values: object) -> None:
        state = self.read_state() or {}
        state.update(values)
        self.write_state(state)

    def write_definition(self) -> None:
        port = f"localhost:{self.ide_port}"
        if self.platform == "darwin":
            path = self.home / "Library" / "LaunchAgents" / f"{LAUNCHD_LABEL}.plist"
            path.parent.mkdir(parents=True)
            path.write_bytes(plistlib.dumps({
                "Label": LAUNCHD_LABEL, "Program": str(self.binary), "ProgramArguments": [str(self.binary), "serve"],
                "EnvironmentVariables": {"HOME": str(self.home), "MCP_SERVICE_MODE": "true",
                                         "MCP_ENDPOINT_IDE_PORT": port},
                "RunAtLoad": True, "KeepAlive": True}))
        elif self.platform == "linux":
            path = self.home / ".config" / "systemd" / "user" / f"{APP}.service"
            path.parent.mkdir(parents=True)
            path.write_text(
                "[Unit]\nDescription=MagicTools MCP Orchestrator Service\n\n[Service]\nType=simple\n"
                f"ExecStart={self.binary} serve\nEnvironment=\"HOME={self.home}\"\n"
                f"Environment=\"MCP_SERVICE_MODE=true\"\nEnvironment=\"MCP_ENDPOINT_IDE_PORT={port}\"\n"
                "Restart=always\n\n[Install]\nWantedBy=default.target\n", encoding="utf-8")
        else:
            assert self.task_xml is not None
            self.task_xml.write_text(task_xml(str(self.binary), port), encoding="utf-8")

    # the live tree (the machine's real default paths, inside this sandbox's home)

    def write_live_tree(self, llm_port_line: str | None) -> None:
        config_dir, cache_dir = self.live_roots
        db = config_dir / "db"
        db.mkdir(parents=True)
        intelligence = "configuration:\n  intelligence:\n    shared_llm_enabled: true\n"
        if llm_port_line is not None:
            intelligence += f"    llm_port: {llm_port_line}\n"
        (config_dir / "config.yaml").write_text(intelligence, encoding="utf-8")
        (config_dir / "servers.yaml").write_text("servers: []\n", encoding="utf-8")
        (config_dir / "tool_overrides.yaml").write_text("overrides: {}\n", encoding="utf-8")
        (db / "000001.vlog").write_bytes(bytes(range(256)) * 16)
        (db / "MANIFEST").write_bytes(b"manifest-v1")
        if POSIX:
            os.symlink("000001.vlog", db / "link")
        cache_dir.mkdir(parents=True)
        (cache_dir / "magictools_debug.log").write_text("live log line\n", encoding="utf-8")

    @property
    def config_dir(self) -> Path:
        return self.live_roots[0]

    @property
    def db(self) -> Path:
        return self.live_roots[0] / "db"

    def cache_root(self) -> Path:
        if self.platform == "darwin":
            return self.home / "Library" / "Caches"
        if self.platform == "win32":
            return self.home / "AppData" / "Local"
        return self.home / ".cache"

    # the repository with the fake harness, and the seams

    def write_repo(self, git_repo: bool) -> None:
        harness = self.repo / "scripts" / "magictools_smoke" / "ci_smokes.py"
        harness.parent.mkdir(parents=True)
        harness.write_text(FAKE_HARNESS, encoding="utf-8")
        shutil.copy2(PLANT, self.repo / "scripts" / "plant.py")
        (self.repo / "planted.txt").write_text("UNPLANTED\n", encoding="utf-8")
        (self.repo / "README.txt").write_text("a sandbox repository\n", encoding="utf-8")
        if git_repo:
            git(self.repo, "init", "-q")
            git(self.repo, "add", "-A")
            tree = git(self.repo, "write-tree")
            commit = git(self.repo, "commit-tree", tree, "-m", "sandbox")
            git(self.repo, "update-ref", "HEAD", commit)
            self.head = commit

    def set_scenario(self, **values: object) -> None:
        scenario = {"record": str(self.harness_log), "started": str(self.started), "lines": ["ok version", "ok smoke1"],
                    "actions": []}
        scenario.update(values)
        self.scenario_path.write_text(json.dumps(scenario), encoding="utf-8")

    def write_seams(self, **override: object) -> None:
        seams = {"sandbox": str(self.root), "platform": self.platform, "home": str(self.home), "repo": str(self.repo),
                 "state_dir": str(self.state_dir), "tmp_root": str(self.work), "ide_port_default": self.ide_port,
                 "llm_port_default": self.llm_port, "harness_ports": list(self.harness_ports),
                 "task_xml": str(self.task_xml) if self.task_xml else None, "timeouts": FAST_TIMEOUTS}
        seams.update(override)
        self.seams_path.write_text(json.dumps(seams), encoding="utf-8")

    def env(self) -> dict[str, str]:
        env = dict(os.environ)
        for key in ("XDG_CACHE_HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME", "XDG_RUNTIME_DIR", "TMPDIR", "TMP", "TEMP",
                    "APPDATA", "LOCALAPPDATA", "USERPROFILE"):
            env.pop(key, None)
        env.update(HOME=str(self.home), TMPDIR=str(self.tmp), TMP=str(self.tmp), TEMP=str(self.tmp),
                   XDG_RUNTIME_DIR=str(self.runtime), USERPROFILE=str(self.home),
                   APPDATA=str(self.home / "AppData" / "Roaming"), LOCALAPPDATA=str(self.home / "AppData" / "Local"),
                   FAKE_HARNESS_SCENARIO=str(self.root / "scenario.json"), PYTHONDONTWRITEBYTECODE="1",
                   MAGICTOOLS_SMOKE_GATE_TESTING="1")
        env.update(self.extra_env)
        for key in self.dropped_env:
            env.pop(key, None)
        return env

    # running the gate

    def gate_argv(self, *args: str) -> list[str]:
        return [sys.executable, str(GATE), "--seams", str(self.seams_path), *args]

    def gate(self, *args: str, timeout: float = 120) -> subprocess.CompletedProcess[str]:
        if not GATE.is_file():
            raise CaseError(f"{GATE.name} does not exist")
        return subprocess.run(self.gate_argv(*args), env=self.env(), cwd=self.root, capture_output=True, text=True,
                              timeout=timeout, check=False)

    def popen_gate(self, *args: str, new_session: bool = False) -> subprocess.Popen[str]:
        if not GATE.is_file():
            raise CaseError(f"{GATE.name} does not exist")
        out = (self.root / "gate-output.txt").open("w")
        try:
            return subprocess.Popen(self.gate_argv(*args), env=self.env(), cwd=self.root, stdout=out,
                                    stderr=subprocess.STDOUT, text=True, start_new_session=new_session and POSIX)
        finally:
            out.close()

    def gate_output(self) -> str:
        return (self.root / "gate-output.txt").read_text(encoding="utf-8", errors="replace")

    def in_process(self, *args: str, out: io.TextIOBase | None = None, **seams: object) -> tuple[int, str]:
        """Run the gate in this process (for the cases that inject a spawn seam), with this sandbox's environment;
        `out` replaces the in-memory output (its text is then the caller's to read)."""
        module = gate_module()
        sink = io.StringIO() if out is None else out
        with mock.patch.dict(os.environ, self.env(), clear=True):
            code = module.run(["--seams", str(self.seams_path), *args], out=sink, **seams)
        return code, sink.getvalue() if isinstance(sink, io.StringIO) else ""

    def restorer(self, run_id: str) -> subprocess.Popen[bytes]:
        if not GATE.is_file():
            raise CaseError(f"{GATE.name} does not exist")
        self.state_dir.mkdir(parents=True, exist_ok=True)
        log = (self.state_dir / f"restore-{run_id}.log").open("ab")
        try:
            return subprocess.Popen(self.gate_argv("--restore", run_id), env=self.env(), cwd=self.root,
                                    stdin=subprocess.PIPE, stdout=log, stderr=subprocess.STDOUT,
                                    start_new_session=POSIX)
        finally:
            log.close()

    # what the fakes recorded

    def calls(self, directory: Path | None = None) -> list[dict]:
        path = (directory or self.bin_dir) / "fake-service-log.jsonl"
        if not path.is_file():
            return []
        return [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines() if line.strip()]

    def subs(self) -> list[str]:
        return [c["sub"] for c in self.calls()]

    def harness_runs(self) -> list[dict]:
        if not self.harness_log.is_file():
            return []
        return [json.loads(line) for line in self.harness_log.read_text(encoding="utf-8").splitlines() if line.strip()]

    @property
    def marker(self) -> Path:
        return self.state_dir / "marker.json"

    def results(self) -> list[dict]:
        if not self.state_dir.is_dir():
            return []
        return [json.loads(p.read_text(encoding="utf-8")) for p in sorted(self.state_dir.glob("result-*.json"))]

    def write_marker(self, run_id: str) -> None:
        self.state_dir.mkdir(parents=True, exist_ok=True)
        self.marker.write_text(json.dumps({
            "run": run_id, "stop_time": "2026-12-13T00:00:00Z", "found": "running", "binary": str(self.binary),
            "ide_port": self.ide_port, "llm_port": self.llm_port, "platform": self.platform}), encoding="utf-8")

    def wait_for(self, predicate: Callable[[], object], timeout: float, what: str) -> None:
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            if predicate():
                return
            time.sleep(0.05)
        raise CaseError(f"timed out after {timeout:g}s waiting for {what}")

    def wait_armed(self, run_id: str, timeout: float = 15) -> None:
        log = self.state_dir / f"restore-{run_id}.log"
        self.wait_for(lambda: log.is_file() and f"armed {run_id}" in log.read_text(errors="replace"), timeout,
                      f"armed {run_id}")

    def cleanup(self) -> None:
        """Stop what the fakes left running: a harness listener, a harness or a restorer still waiting."""
        self.host.halt.set()
        pids = list(self.pids)
        for pidfile in self.root.glob("*.pid"):
            with contextlib.suppress(ValueError, OSError):
                pids.append(int(pidfile.read_text()))
        if self.started.is_file():
            with contextlib.suppress(ValueError, OSError):
                pids.append(int(self.started.read_text()))
        for log in self.state_dir.glob("restore-*.log") if self.state_dir.is_dir() else []:
            for line in log.read_text(errors="replace").splitlines():
                parts = line.split()
                if len(parts) >= 4 and parts[0] == "armed" and parts[2] == "pid":
                    with contextlib.suppress(ValueError):
                        pids.append(int(parts[3]))
        for pid in pids:
            with contextlib.suppress(OSError):
                if WINDOWS:
                    subprocess.run(["taskkill", "/F", "/PID", str(pid)], capture_output=True, check=False)
                else:
                    os.kill(pid, signal.SIGKILL)


def task_xml(command: str, ide: str) -> str:
    return (
        '<?xml version="1.0" encoding="UTF-16"?>\n'
        '<Task version="1.4" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">\n'
        "  <Triggers><LogonTrigger><Enabled>true</Enabled></LogonTrigger><TimeTrigger><Enabled>true</Enabled>"
        "<Repetition><Interval>PT1M</Interval></Repetition></TimeTrigger></Triggers>\n"
        "  <Settings><Enabled>true</Enabled></Settings>\n"
        f'  <Actions Context="Author"><Exec><Command>{command}</Command><Arguments>serve --service-env '
        f"MCP_SERVICE_MODE=true --service-env MCP_ENDPOINT_IDE_PORT={ide}</Arguments>"
        "<WorkingDirectory>C:\\Users\\smoke\\AppData\\Local\\mcp-server-magictools</WorkingDirectory></Exec></Actions>\n"
        "</Task>\n")


# --- assertions ----------------------------------------------------------------------------------------------------

def want(condition: object, why: str) -> str | None:
    return None if condition else why


def first(*problems: str | None) -> str | None:
    for problem in problems:
        if problem:
            return problem
    return None


def tail(text: str, n: int = 900) -> str:
    return text[-n:].replace("\n", " | ")


def exit_is(result: subprocess.CompletedProcess[str], code: int) -> str | None:
    return want(result.returncode == code, f"exit {result.returncode}, want {code}: {tail(result.stdout)}")


def has(text: str, needle: str) -> str | None:
    return want(needle in text, f"{needle!r} not in the output: {tail(text)}")


def lacks(text: str, needle: str) -> str | None:
    return want(needle not in text, f"{needle!r} in the output: {tail(text)}")


def count(sb: Sandbox, sub: str) -> int:
    return sb.subs().count(sub)


def no_service_command(sb: Sandbox) -> str | None:
    return want(sb.calls() == [], f"the gate ran service commands: {sb.subs()}")


def harness_not_run(sb: Sandbox) -> str | None:
    return want(sb.harness_runs() == [], f"the harness ran: {[r['argv'] for r in sb.harness_runs()]}")


def restored(sb: Sandbox, output: str, starts: int = 1) -> str | None:
    return first(has(output, "ok service-restored"),
                 want(count(sb, "start") == starts, f"{count(sb, 'start')} service start, want {starts}: {sb.subs()}"),
                 want(not sb.marker.exists(), "the marker is left"))


# --- the cases -------------------------------------------------------------------------------------------------------

def case_gate_head_clean(sb: Sandbox) -> str | None:
    """G4: the first line names HEAD and a clean tree."""
    result = sb.gate()
    lines = result.stdout.splitlines()
    return first(exit_is(result, 0),
                 want(lines and lines[0] == f"note gate: HEAD {sb.head} tree clean",
                      f"first line {lines[:1]}, want 'note gate: HEAD {sb.head} tree clean'"))


def case_gate_head_dirty(sb: Sandbox) -> str | None:
    """G4: a modified file makes the tree dirty; the run still happens and says so first."""
    (sb.repo / "README.txt").write_text("changed\n", encoding="utf-8")
    result = sb.gate()
    lines = result.stdout.splitlines()
    return first(exit_is(result, 0),
                 want(lines and lines[0] == f"note gate: HEAD {sb.head} tree dirty",
                      f"first line {lines[:1]}, want 'note gate: HEAD {sb.head} tree dirty'"))


def case_gate_no_git(sb: Sandbox) -> str | None:
    """G4: HEAD unreadable: exit 2, nothing touched."""
    result = sb.gate()
    return first(exit_is(result, 2), no_service_command(sb), harness_not_run(sb))


def case_stop_uses_installed_binary(sb: Sandbox) -> str | None:
    """L1: stop and status run the binary the definition names, never one of the tree."""
    decoy_dir = sb.repo / "dist"
    sb.write_fake_binary(decoy_dir)
    shutil.copy2(sb.state_file, decoy_dir / "fake-service-state.json")
    result = sb.gate()
    stops = [c for c in sb.calls() if c["sub"] == "stop"]
    return first(exit_is(result, 0), want(len(stops) == 1, f"{len(stops)} stops by the installed binary"),
                 want(all(c["exe"] == str(sb.bin_dir.resolve()) for c in sb.calls()), "a call from elsewhere"),
                 want(sb.calls(decoy_dir) == [], f"the tree's binary ran: {[c['sub'] for c in sb.calls(decoy_dir)]}"))


def case_stop_not_verified(sb: Sandbox) -> str | None:
    """L2: status says stopped but the IDE port still accepts: no case runs, exit 1, the service restored."""
    sb.update_state(stop_effect="status-only")
    result = sb.gate()
    return first(exit_is(result, 1), has(result.stdout, "FAIL stop-not-verified"), harness_not_run(sb))


def case_snapshot_detects(sb: Sandbox) -> str | None:
    """L3: a flipped byte (same size and mtime), an added file, a removed file and a retargeted link."""
    module = gate_module()

    def mutated(change: Callable[[Path], None]) -> list[str]:
        copy = sb.root / "copy"
        shutil.rmtree(copy, ignore_errors=True)
        shutil.copytree(sb.live_roots[0], copy / "config", symlinks=True)
        shutil.copytree(sb.live_roots[1], copy / "cache", symlinks=True)
        here = [copy / "config", copy / "cache"]
        before = ci_smokes.snapshot_manifest(here)
        change(copy / "config" / "db")
        return module.compare_manifests(before, ci_smokes.snapshot_manifest(here))

    def flip(db: Path) -> None:
        path = db / "000001.vlog"
        st = path.stat()
        data = bytearray(path.read_bytes())
        data[100] ^= 0xFF
        path.write_bytes(bytes(data))
        os.utime(path, ns=(st.st_atime_ns, st.st_mtime_ns))

    def relink(db: Path) -> None:
        st = (db / "link").lstat()
        (db / "link").unlink()
        os.symlink("MANIFEST", db / "link")
        os.utime(db / "link", ns=(st.st_atime_ns, st.st_mtime_ns), follow_symlinks=False)

    changes = {"000001.vlog": flip, "added.sst": lambda db: (db / "added.sst").write_bytes(b"x"),
               "MANIFEST": lambda db: (db / "MANIFEST").unlink()}
    if POSIX:
        changes["link"] = relink
    for name, change in changes.items():
        found = mutated(change)
        if not any(name in line for line in found):
            return f"the change to db/{name} was not detected: {found}"
    return None


def case_rehash_detects(sb: Sandbox) -> str | None:
    """L5: L3's changes made during the run: FAIL live-state naming each, exit 1, the service restored."""
    actions = [{"flip": str(sb.db / "000001.vlog")}, {"write": str(sb.db / "added.sst"), "text": "x"},
               {"remove": str(sb.db / "MANIFEST")}]
    names = ["000001.vlog", "added.sst", "MANIFEST"]
    if POSIX:
        actions.append({"relink": str(sb.db / "link"), "target": "MANIFEST"})
        names.append("link")
    sb.set_scenario(actions=actions)
    result = sb.gate()
    line = next((x for x in result.stdout.splitlines() if x.startswith("FAIL live-state")), "")
    return first(exit_is(result, 1), want(line, f"no FAIL live-state line: {tail(result.stdout)}"),
                 *(want(name in line, f"{name} not named in {line!r}") for name in names),
                 restored(sb, result.stdout))


def case_restart_on_success(sb: Sandbox) -> str | None:
    """L6: a green run ends with one service start through the restorer and ok service-restored."""
    result = sb.gate()
    outcomes = [r.get("outcome") for r in sb.results()]
    return first(exit_is(result, 0), restored(sb, result.stdout), want(outcomes == ["restored"], f"results {outcomes}"))


def case_restart_on_fail(sb: Sandbox) -> str | None:
    """L6: a case FAIL still restores, and the gate waits for the restorer's result."""
    sb.set_scenario(lines=["ok version", "FAIL smoke1: planted"])
    result = sb.gate()
    return first(exit_is(result, 1), has(result.stdout, "FAIL smokes"), restored(sb, result.stdout))


def interrupted_run(sb: Sandbox, sig: int) -> str | None:
    sb.set_scenario(actions=[{"sleep": 30}])
    proc = sb.popen_gate()
    sb.pids.append(proc.pid)
    sb.wait_for(sb.started.is_file, 30, "the harness to start")
    harness_pid = int(sb.started.read_text())
    os.kill(proc.pid, sig)
    try:
        code = proc.wait(timeout=60)
    except subprocess.TimeoutExpired:
        proc.kill()
        return "the gate did not exit within 60 s of the signal"
    output = sb.gate_output()
    alive = True
    try:
        os.kill(harness_pid, 0)
    except OSError:
        alive = False
    return first(want(code == 1, f"exit {code}, want 1: {tail(output)}"), restored(sb, output),
                 want(not alive, "the harness child was left running"))


def case_restart_on_interrupt(sb: Sandbox) -> str | None:
    """L6: SIGINT to the gate under test: the children stopped, the service restored, exit 1."""
    if not POSIX:
        return "skip: POSIX signal to one process; Windows interrupts are break-then-taskkill's (Phase 12 step 3a)"
    return interrupted_run(sb, signal.SIGINT)


def case_ports_in_use(sb: Sandbox) -> str | None:
    """L7: a listener on the port the test passes for 48099: FAIL ports-in-use, nothing run, the service restored."""
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", sb.harness_ports[0]))
        sock.listen()
        result = sb.gate()
    return first(exit_is(result, 1), has(result.stdout, "FAIL ports-in-use"), harness_not_run(sb),
                 restored(sb, result.stdout))


def case_no_definition_change(sb: Sandbox) -> str | None:
    """L8: only service status, stop and start; the fake refuses anything else."""
    result = sb.gate()
    other = [s for s in sb.subs() if s not in ("status", "stop", "start", "start-done")]
    return first(exit_is(result, 0), want(not other, f"other subcommands: {other}"))


def case_found_stopped_left_stopped(sb: Sandbox) -> str | None:
    """L9: found stopped, every port closed: no stop, no start, the run as usual."""
    result = sb.gate()
    return first(exit_is(result, 0), has(result.stdout, "note service: found stopped; left stopped"),
                 want("stop" not in sb.subs() and "start" not in sb.subs(), f"service commands {sb.subs()}"),
                 want(sb.harness_runs(), "the harness did not run"), want(not sb.marker.exists(), "a marker"))


def case_not_installed(sb: Sandbox) -> str | None:
    """L9: no definition and no port accepting: not installed, no service command, the run as usual."""
    result = sb.gate()
    return first(exit_is(result, 0), has(result.stdout, "note service: not installed"), no_service_command(sb),
                 want(sb.harness_runs(), "the harness did not run"))


def failed_restore(sb: Sandbox) -> tuple[subprocess.CompletedProcess[str], str | None]:
    sb.update_state(start_exit=1)
    result = sb.gate()
    results = sb.results()
    outcome = results[-1] if results else {}
    return result, first(exit_is(result, 3), has(result.stdout, "FAIL service-restore"),
                         want(outcome.get("outcome") == "failed", f"result {outcome}"),
                         want("service start" in str(outcome.get("owner_command", "")), f"no owner command: {outcome}"),
                         want(sb.marker.exists(), "the marker was removed after a failed restore"))


def case_restart_fails_exit_3(sb: Sandbox) -> str | None:
    """L10: one start that fails: FAIL service-restore, the owner's command, exit 3, the marker kept."""
    return failed_restore(sb)[1]


def case_marker_recovers(sb: Sandbox) -> str | None:
    """L10 as amended by L10b: after a failed restore, --recover restores the service and removes the marker."""
    _, problem = failed_restore(sb)
    if problem:
        return f"setup: {problem}"
    sb.update_state(start_exit=0)
    result = sb.gate("--recover")
    return first(exit_is(result, 0), restored(sb, result.stdout, starts=2))


def case_interrupt_restarts(sb: Sandbox) -> str | None:
    """L11: SIGTERM to the gate under test: the restore runs and the gate exits 1."""
    if not POSIX:
        return "skip: POSIX signal to one process; Windows interrupts are break-then-taskkill's (Phase 12 step 3a)"
    return interrupted_run(sb, signal.SIGTERM)


def case_kill_leaves_marker(sb: Sandbox) -> str | None:
    """L11 as amended: the gate killed between stop and restart: the restorer restores, and the next run is clean."""
    if not POSIX:
        return "skip: POSIX kill; Windows is break-then-taskkill (Phase 12 step 3a)"
    sb.set_scenario(actions=[{"sleep": 20}])
    proc = sb.popen_gate()
    sb.wait_for(sb.started.is_file, 30, "the harness to start")
    os.kill(proc.pid, signal.SIGKILL)
    proc.wait(timeout=10)
    with contextlib.suppress(OSError, ValueError):
        os.kill(int(sb.started.read_text()), signal.SIGKILL)
    sb.wait_for(lambda: sb.results(), 30, "the restorer's result")
    sb.set_scenario()
    again = sb.gate()
    return first(want(sb.results()[0].get("outcome") == "restored", f"result {sb.results()}"),
                 exit_is(again, 0), lacks(again.stdout, "stale-marker"))


def case_second_gate_queues(sb: Sandbox) -> str | None:
    """L12: two gates over one fake queue on the run lock: running, the second stop follows the first restart;
    found stopped (no restorer, so only L12's lock holds them apart), the two harness runs do not overlap."""
    sb.set_scenario(actions=[{"sleep": 1.5}], started=None)
    first_gate = sb.popen_gate()
    time.sleep(0.4)
    second = sb.gate(timeout=120)
    first_gate.wait(timeout=60)
    order = [s for s in sb.subs() if s in ("stop", "start")]
    problem = first(exit_is(second, 0), want(order == ["stop", "start", "stop", "start"], f"order {order}"))
    if problem:
        return f"running: {problem}"
    sb.update_state(running=False, listening=False)
    sb.harness_log.unlink()
    first_gate = sb.popen_gate()
    time.sleep(0.4)
    second = sb.gate(timeout=120)
    first_gate.wait(timeout=60)
    runs = sb.harness_runs()
    spans: dict[int, list[int]] = {}
    for run in runs:
        spans.setdefault(run["pid"], []).append(run["t"])
    ordered = sorted(spans.values())
    overlap = len(ordered) == 2 and ordered[1][0] < ordered[0][-1]
    return first(exit_is(second, 0), want(len(ordered) == 2, f"{len(ordered)} harness runs"),
                 want(not overlap, "found stopped: the second harness ran while the first was running"))


def case_windows_port_from_task(sb: Sandbox) -> str | None:
    """L13: the IDE port read from the task's MCP_ENDPOINT_IDE_PORT (a fixture definition, a non-default port)."""
    module = gate_module()
    definition = module.parse_task_definition(task_xml("C:\\Users\\smoke\\bin\\mcp-server-magictools.exe",
                                                       "localhost:48555"))
    ports = module.resolve_ports(definition.env, sb.root / "absent.yaml", (48080, 48081))
    return first(want(str(definition.binary).endswith("mcp-server-magictools.exe"), f"binary {definition.binary}"),
                 want(ports == (48555, 48081), f"ports {ports}, want (48555, 48081)"))


def case_came_back(sb: Sandbox) -> str | None:
    """L14: the fake restarts itself mid-run: FAIL service-came-back; the restorer then finds it running."""
    sb.update_state(come_back_after=0.3)
    sb.set_scenario(actions=[{"sleep": 1.5}])
    result = sb.gate()
    return first(exit_is(result, 1), has(result.stdout, "FAIL service-came-back"),
                 has(result.stdout, "note service: already running"), want(count(sb, "start") == 0, "a start"))


def work_dirs(sb: Sandbox) -> list[Path]:
    return list(sb.work.iterdir())


def case_scratch_removed(sb: Sandbox) -> str | None:
    """L15: without --keep the gate's work directory is gone after the run."""
    result = sb.gate()
    return first(exit_is(result, 0), want(work_dirs(sb) == [], f"left in the work root: {work_dirs(sb)}"))


def case_serve_left_running(sb: Sandbox) -> str | None:
    """L15: a child left listening on the port the test passes for 48099: FAIL scratch-leak."""
    sb.set_scenario(actions=[{"listen": sb.harness_ports[0], "pidfile": str(sb.root / "leak.pid")}])
    result = sb.gate()
    return first(exit_is(result, 1), has(result.stdout, "FAIL scratch-leak"))


def case_db_changed_by_other(sb: Sandbox) -> str | None:
    """L16: another writer in the live database during the run: FAIL live-state naming the path."""
    sb.set_scenario(actions=[{"write": str(sb.db / "other.sst"), "text": "another instance"}])
    result = sb.gate()
    line = next((x for x in result.stdout.splitlines() if x.startswith("FAIL live-state")), "")
    return first(exit_is(result, 1), want("other.sst" in line, f"no FAIL live-state naming other.sst: {line!r}"))


def case_db_held(sb: Sandbox) -> str | None:
    """L16 (admitted by Phase 9 step 6): the live database held after the stop: FAIL db-held, nothing run."""
    if WINDOWS:
        (sb.db / "LOCK").write_text("held", encoding="utf-8")
        result = sb.gate()
    else:
        import fcntl
        fd = os.open(sb.db, os.O_RDONLY)
        try:
            fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            result = sb.gate()
        finally:
            os.close(fd)
    return first(exit_is(result, 1), has(result.stdout, "FAIL db-held"), harness_not_run(sb),
                 restored(sb, result.stdout))


def case_live_endpoint_loopback_only(sb: Sandbox) -> str | None:
    """L20i: --live-endpoint takes loopback http only; anything else is exit 2 with nothing touched."""
    for endpoint in ("http://example.com:11434", "https://127.0.0.1:12345", "http://10.0.0.5:11434"):
        result = sb.gate("--live-endpoint", endpoint)
        problem = first(exit_is(result, 2), no_service_command(sb), harness_not_run(sb))
        if problem:
            return f"{endpoint}: {problem}"
    port = free_port()
    result = sb.gate("--live-endpoint", f"http://127.0.0.1:{port}")
    runs = [r for r in sb.harness_runs() if r["event"] == "start"]
    argv = runs[0]["argv"] if runs else []
    return first(exit_is(result, 0), want(f"http://127.0.0.1:{port}" in argv, f"not passed to the harness: {argv}"))


def case_restorer_armed_first(sb: Sandbox) -> str | None:
    """L25: the restorer is spawned and armed before any service stop."""
    result = sb.gate()
    logs = list(sb.state_dir.glob("restore-*.log"))
    armed = [line.split() for log in logs for line in log.read_text().splitlines() if line.startswith("armed ")]
    stops = [c["t"] for c in sb.calls() if c["sub"] == "stop"]
    if not armed or not stops:
        return f"armed {armed}, stops {stops}: {tail(result.stdout)}"
    armed_t = int(armed[0][4])
    return first(exit_is(result, 0), want(armed_t < stops[0], "the stop came before the restorer was armed"))


class SilentRestorer:
    """A spawn stub whose restorer never writes armed."""

    def __init__(self) -> None:
        self.pid = 999999
        self.stdin = io.BytesIO()
        self.returncode = None

    def poll(self) -> None:
        return None

    def wait(self, timeout: float | None = None) -> int:
        return 0

    def kill(self) -> None:
        self.returncode = -9

    def terminate(self) -> None:
        self.returncode = -15


def case_restorer_not_armed(sb: Sandbox) -> str | None:
    """L25: the spawned restorer never writes armed: exit 2 within the bound, no service stop, no marker left."""
    calls: list[list[str]] = []

    def popen(argv: list[str], **kwargs: object) -> SilentRestorer:
        calls.append(list(argv))
        return SilentRestorer()

    sb.write_seams(timeouts={**FAST_TIMEOUTS, "armed": 1})
    code, output = sb.in_process(popen=popen)
    return first(want(code == 2, f"exit {code}, want 2: {tail(output)}"), want(calls, "no restorer was spawned"),
                 want("stop" not in sb.subs(), f"service commands {sb.subs()}"), harness_not_run(sb),
                 want(not sb.marker.exists(), "a marker was left"))


def case_restorer_breakaway_refused(sb: Sandbox) -> str | None:
    """L25: on Windows the spawn asks for CREATE_NEW_PROCESS_GROUP, DETACHED_PROCESS and CREATE_BREAKAWAY_FROM_JOB;
    access denied: exit 2, nothing touched. The spawn is injected, so this runs against a fake on every OS."""
    module = gate_module()
    wanted = module.CREATE_NEW_PROCESS_GROUP | module.DETACHED_PROCESS | module.CREATE_BREAKAWAY_FROM_JOB
    seen: list[int] = []

    def popen(argv: list[str], **kwargs: object) -> object:
        flags = int(kwargs.get("creationflags", 0))
        seen.append(flags)
        if flags & module.CREATE_BREAKAWAY_FROM_JOB:
            error = PermissionError(13, "Access is denied")
            error.winerror = 5  # type: ignore[attr-defined]
            raise error
        raise AssertionError("the restorer was spawned without the breakaway flag")

    code, output = sb.in_process(popen=popen, mechanism="win32")
    return first(want(code == 2, f"exit {code}, want 2: {tail(output)}"),
                 want(seen and seen[0] & wanted == wanted, f"creation flags {seen}, want {wanted:#x} set"),
                 want("stop" not in sb.subs(), f"service commands {sb.subs()}"), harness_not_run(sb),
                 want(not sb.marker.exists(), "a marker was left"))


def case_restorer_acts_on_eof(sb: Sandbox) -> str | None:
    """L25: the write end closed with no line: the restorer acts, one start."""
    sb.update_state(running=False, listening=False)
    sb.write_marker("eof-run")
    proc = sb.restorer("eof-run")
    sb.wait_armed("eof-run")
    proc.stdin.close()
    try:
        proc.wait(timeout=30)
    except subprocess.TimeoutExpired:
        proc.kill()
        return "the restorer did not act on end of file within 30 s"
    outcomes = [r.get("outcome") for r in sb.results()]
    return first(want(outcomes == ["restored"], f"results {outcomes}"),
                 want(count(sb, "start") == 1, f"starts {count(sb, 'start')}"), want(not sb.marker.exists(), "marker"))


def case_state_dir_outside(sb: Sandbox) -> str | None:
    """L25: the state directory is under neither the repository nor a live path, per OS; a state directory inside
    the live configuration directory is refused (exit 2, nothing touched)."""
    module = gate_module()
    home = sb.home
    expected = {
        ("linux", ()): home / ".local" / "state" / "magictools-smoke-gate",
        ("linux", (("XDG_STATE_HOME", str(sb.root / "xs")),)): sb.root / "xs" / "magictools-smoke-gate",
        ("darwin", ()): home / "Library" / "Application Support" / "magictools-smoke-gate",
        ("win32", (("LOCALAPPDATA", str(home / "AppData" / "Local")),)):
            home / "AppData" / "Local" / "magictools-smoke-gate",
    }
    for (platform, extra), path in expected.items():
        environ = dict(extra)
        got = module.default_state_dir(platform, environ, home)
        if Path(got) != path:
            return f"{platform} {environ}: state directory {got}, want {path}"
        forbidden = [*ci_smokes.real_default_paths(platform, environ, home), SCRIPTS.parent]
        inside = [str(p) for p in forbidden if Path(got).resolve().is_relative_to(Path(p).resolve())]
        if inside:
            return f"{platform}: the state directory {got} is under {inside}"
    sb.write_seams(state_dir=str(sb.config_dir / "gate-state"))
    result = sb.gate()
    return first(exit_is(result, 2), has(result.stdout, "FAIL state-dir"), no_service_command(sb))


def case_term_then_kill_10s(sb: Sandbox) -> str | None:
    """L11a (POSIX): the gate in its own group; SIGTERM to the group, SIGKILL 10 s later, while the fake start takes
    30 s: the restorer, in its own session, restores; one start; the marker gone."""
    if not POSIX:
        return "skip: POSIX process groups (L11a); Windows is break-then-taskkill (Phase 12 step 3a)"
    sb.update_state(start_delay=30)
    sb.write_seams(timeouts={**FAST_TIMEOUTS, "restore_result": 180})
    sb.set_scenario(actions=[{"sleep": 60}])
    proc = sb.popen_gate(new_session=True)
    sb.wait_for(sb.started.is_file, 30, "the harness to start")
    group = os.getpgid(proc.pid)
    os.killpg(group, signal.SIGTERM)
    time.sleep(10)
    with contextlib.suppress(OSError):
        os.killpg(group, signal.SIGKILL)
    proc.wait(timeout=10)
    try:
        sb.wait_for(lambda: sb.results(), 60, "the restorer's result")
    except CaseError as exc:
        return f"{exc}; service calls {sb.subs()}"
    return first(want(sb.results()[0].get("outcome") == "restored", f"result {sb.results()}"),
                 want(count(sb, "start") == 1, f"starts {count(sb, 'start')}"),
                 want(count(sb, "start-done") == 1, "the start did not finish"), want(not sb.marker.exists(), "marker"))


def case_restore_after_gate_killed(sb: Sandbox) -> str | None:
    """L11a (POSIX): SIGKILL with no SIGTERM: the restorer acts on end of file and restores."""
    if not POSIX:
        return "skip: POSIX kill (L11a); Windows is break-then-taskkill (Phase 12 step 3a)"
    sb.set_scenario(actions=[{"sleep": 20}])
    proc = sb.popen_gate(new_session=True)
    sb.wait_for(sb.started.is_file, 30, "the harness to start")
    os.killpg(os.getpgid(proc.pid), signal.SIGKILL)
    proc.wait(timeout=10)
    try:
        sb.wait_for(lambda: sb.results(), 30, "the restorer's result")
    except CaseError as exc:
        return str(exc)
    return first(want(sb.results()[0].get("outcome") == "restored", f"result {sb.results()}"),
                 want(count(sb, "start") == 1, f"starts {count(sb, 'start')}"), want(not sb.marker.exists(), "marker"))


def case_break_then_taskkill(sb: Sandbox) -> str | None:
    """L11a (Windows, PLAN Phase 12 step 3a): Ctrl-Break, then taskkill /T /F on the gate under test: the restorer,
    spawned through the intermediate, survives and restores."""
    if not WINDOWS:
        return "skip: needs native Windows (Ctrl-Break and taskkill /T); runs in PLAN Phase 12 step 3a"
    sb.update_state(start_delay=15)
    sb.set_scenario(actions=[{"sleep": 60}])
    out = (sb.root / "gate-output.txt").open("w")
    proc = subprocess.Popen(sb.gate_argv(), env=sb.env(), cwd=sb.root, stdout=out, stderr=subprocess.STDOUT,
                            creationflags=subprocess.CREATE_NEW_PROCESS_GROUP)  # type: ignore[attr-defined]
    out.close()
    sb.wait_for(sb.started.is_file, 30, "the harness to start")
    os.kill(proc.pid, signal.CTRL_BREAK_EVENT)  # type: ignore[attr-defined]
    time.sleep(10)
    subprocess.run(["taskkill", "/T", "/F", "/PID", str(proc.pid)], capture_output=True, check=False)
    proc.wait(timeout=10)
    try:
        sb.wait_for(lambda: sb.results(), 60, "the restorer's result")
    except CaseError as exc:
        return str(exc)
    return first(want(sb.results()[0].get("outcome") == "restored", f"result {sb.results()}"),
                 want(count(sb, "start") == 1, f"starts {count(sb, 'start')}"))


def case_restore_fails(sb: Sandbox) -> str | None:
    """L10a: the fake start exits 1: outcome failed, the marker kept, the gate exit 3 naming the result file."""
    result, problem = failed_restore(sb)
    return first(problem, has(result.stdout, "result-"))


def case_restore_verify_fails(sb: Sandbox) -> str | None:
    """L10a: start exits 0 but /health never answers within the bound: failed."""
    sb.update_state(start_effect="no-health")
    result = sb.gate()
    outcomes = [r.get("outcome") for r in sb.results()]
    return first(exit_is(result, 3), want(outcomes == ["failed"], f"results {outcomes}"),
                 want(sb.marker.exists(), "the marker was removed"))


def case_restore_race(sb: Sandbox) -> str | None:
    """L12a: the armed restorer and a --recover over one fake: exactly one start; the second says already done."""
    sb.update_state(running=False, listening=False, start_delay=1.5)
    sb.write_marker("race-run")
    proc = sb.restorer("race-run")
    sb.wait_armed("race-run")
    recover = subprocess.Popen(sb.gate_argv("--recover"), env=sb.env(), cwd=sb.root, stdout=subprocess.PIPE,
                               stderr=subprocess.STDOUT, text=True)
    time.sleep(0.3)
    proc.stdin.write(b"act\n")
    proc.stdin.close()
    proc.wait(timeout=60)
    output, _ = recover.communicate(timeout=60)
    return first(want(count(sb, "start") == 1, f"{count(sb, 'start')} starts: {sb.subs()}"),
                 has(output, "note restore: already done (restored)"), want(recover.returncode == 0,
                                                                             f"--recover exit {recover.returncode}"))


def case_gate_waits_for_restorer(sb: Sandbox) -> str | None:
    """L12a: a restorer holding the restore lock while a new gate starts: the new gate's stop follows its result."""
    sb.update_state(running=False, listening=False, start_delay=1.5)
    sb.write_marker("old-run")
    proc = sb.restorer("old-run")
    sb.wait_armed("old-run")
    proc.stdin.write(b"act\n")
    proc.stdin.close()
    result = sb.gate()
    proc.wait(timeout=30)
    done = [c["t"] for c in sb.calls() if c["sub"] == "start-done"]
    stops = [c["t"] for c in sb.calls() if c["sub"] == "stop"]
    return first(exit_is(result, 0), want(done and stops and stops[0] > done[0], f"done {done}, stops {stops}"))


def case_restore_owner_first(sb: Sandbox) -> str | None:
    """L10b: the service running at act time: no start, already-running, the marker gone."""
    sb.write_marker("owner-run")
    proc = sb.restorer("owner-run")
    sb.wait_armed("owner-run")
    proc.stdin.write(b"act\n")
    proc.stdin.close()
    proc.wait(timeout=30)
    outcomes = [r.get("outcome") for r in sb.results()]
    return first(want(outcomes == ["already-running"], f"results {outcomes}"),
                 want(count(sb, "start") == 0, "a start"), want(not sb.marker.exists(), "the marker is left"))


def case_stale_marker(sb: Sandbox) -> str | None:
    """L10b: a marker and no restorer at gate start: FAIL stale-marker, exit 2, no service command."""
    sb.update_state(running=False, listening=False)
    sb.write_marker("dead-run")
    result = sb.gate()
    return first(exit_is(result, 2), has(result.stdout, "FAIL stale-marker"), no_service_command(sb),
                 want(sb.marker.exists(), "the marker was removed"))


def case_recover_starts(sb: Sandbox) -> str | None:
    """L10b: --recover with a marker and the service stopped: one start, restored."""
    sb.update_state(running=False, listening=False)
    sb.write_marker("left-run")
    result = sb.gate("--recover")
    return first(exit_is(result, 0), restored(sb, result.stdout))


def case_clear_marker_leaves(sb: Sandbox) -> str | None:
    """L10b: --clear-marker removes the marker and runs no service command."""
    sb.update_state(running=False, listening=False)
    sb.write_marker("left-run")
    result = sb.gate("--clear-marker")
    return first(exit_is(result, 0), want(not sb.marker.exists(), "the marker is left"), no_service_command(sb))


def plant_file(sb: Sandbox, *, command: list[str] | None = None, case: str = "smokeX") -> Path:
    path = sb.root / "plants.json"
    path.write_text(json.dumps({"cases": [{
        "name": "P-X", "test": case, "file": "planted.txt", "anchor": "UNPLANTED", "replacement": "PLANTED P-X",
        "command": command or ["{python}", "scripts/magictools_smoke/ci_smokes.py", "--build", "--only", case,
                               "--live-snapshot", "{live_snapshot}"]}]}), encoding="utf-8")
    return path


def case_plant_needs_green_baseline(sb: Sandbox) -> str | None:
    """P1c: baseline FAIL X, planted FAIL X: not-judged, never CAUGHT, exit 1."""
    sb.set_scenario(cases={"smokeX": {"baseline": "red before the plant", "planted": "planted"}})
    result = sb.gate("--plants", str(plant_file(sb)))
    return first(exit_is(result, 1), has(result.stdout, "not-judged P-X: smokeX not green without the plant"),
                 lacks(result.stdout, "CAUGHT P-X"))


def case_plant_baseline_green(sb: Sandbox) -> str | None:
    """P1c: baseline ok X, planted FAIL X: CAUGHT, exit 0."""
    sb.set_scenario(cases={"smokeX": {"baseline": "ok", "planted": "planted"}})
    result = sb.gate("--plants", str(plant_file(sb)))
    return first(exit_is(result, 0), has(result.stdout, "CAUGHT P-X"), lacks(result.stdout, "not-judged"))


def case_plant_baseline_blocked(sb: Sandbox) -> str | None:
    """P1c: baseline blocked X: not-judged."""
    sb.set_scenario(cases={"smokeX": {"baseline": "blocked", "planted": "planted"}})
    result = sb.gate("--plants", str(plant_file(sb)))
    return first(exit_is(result, 1), has(result.stdout, "not-judged P-X: smokeX not green without the plant"))


def case_plants_rendered(sb: Sandbox) -> str | None:
    """P1d: every plant command runs with --live-snapshot and the gate's manifest, never the placeholder."""
    sb.set_scenario(cases={"smokeX": {"baseline": "ok", "planted": "planted"}})
    result = sb.gate("--plants", str(plant_file(sb)))
    planted = [r for r in sb.harness_runs() if r["event"] == "start" and r["planted"].startswith("PLANTED")]
    return first(exit_is(result, 0), want(planted, "no planted command ran"),
                 want(all(r["snapshot_ok"] and "{live_snapshot}" not in r["argv"] for r in planted),
                      f"a planted command without the manifest: {[r['argv'] for r in planted]}"),
                 has(result.stdout, "CAUGHT P-X"))


def case_plants_placeholder_missing(sb: Sandbox) -> str | None:
    """P1d: a command without {live_snapshot}: exit 2 before any service command."""
    path = plant_file(sb, command=["{python}", "scripts/magictools_smoke/ci_smokes.py", "--build", "--only", "smokeX"])
    result = sb.gate("--plants", str(path))
    return first(exit_is(result, 2), has(result.stdout, "FAIL plants"), no_service_command(sb), harness_not_run(sb))


def case_plants_unknown_placeholder(sb: Sandbox) -> str | None:
    """P1d: a command holding {other}: exit 2 before any service command."""
    path = plant_file(sb, command=["{python}", "scripts/magictools_smoke/ci_smokes.py", "--only", "smokeX",
                                   "--live-snapshot", "{live_snapshot}", "{other}"])
    result = sb.gate("--plants", str(path))
    return first(exit_is(result, 2), has(result.stdout, "FAIL plants"), no_service_command(sb), harness_not_run(sb))


def case_stopped_but_listening(sb: Sandbox) -> str | None:
    """L9a: status stopped but the IDE port accepts: FAIL service-state, exit 2, no stop, no case."""
    result = sb.gate()
    return first(exit_is(result, 2), has(result.stdout, "FAIL service-state"),
                 want("stop" not in sb.subs(), f"service commands {sb.subs()}"), harness_not_run(sb))


def case_enabled_not_running(sb: Sandbox) -> str | None:
    """L13a: Windows status not running but enabled is classed running: a stop, and a start at the end."""
    result = sb.gate()
    return first(exit_is(result, 0), want(count(sb, "stop") == 1 and count(sb, "start") == 1, f"calls {sb.subs()}"),
                 want((sb.read_state() or {}).get("enabled") == "true", "the task does not end enabled"))


def case_disabled_not_running(sb: Sandbox) -> str | None:
    """L13a: Windows status not running and disabled: stopped, left so; no stop, no start."""
    result = sb.gate()
    return first(exit_is(result, 0), has(result.stdout, "found stopped; left stopped"),
                 want("stop" not in sb.subs() and "start" not in sb.subs(), f"calls {sb.subs()}"))


AUTH_BEFORE = "smoke-gate-secret-auth-before"
AUTH_AFTER = "smoke-gate-secret-auth-after-"


def case_auth_file_hashed(sb: Sandbox) -> str | None:
    """L3a: the live auth file at the cache root, rewritten during the run: FAIL live-state naming it, its content
    never printed."""
    auth = sb.cache_root() / "magictools_auth.json"
    auth.write_text(AUTH_BEFORE, encoding="utf-8")
    sb.set_scenario(actions=[{"write": str(auth), "text": AUTH_AFTER}])
    result = sb.gate()
    line = next((x for x in result.stdout.splitlines() if x.startswith("FAIL live-state")), "")
    return first(exit_is(result, 1), want("magictools_auth.json" in line, f"not named: {line!r}"),
                 lacks(result.stdout, AUTH_BEFORE), lacks(result.stdout, AUTH_AFTER))


def case_auth_file_absent(sb: Sandbox) -> str | None:
    """L3a: absent before and after: no FAIL; created during the run (in the temporary directory): FAIL."""
    result = sb.gate()
    problem = first(exit_is(result, 0), lacks(result.stdout, "FAIL live-state"))
    if problem:
        return f"absent: {problem}"
    sb.set_scenario(actions=[{"write": str(sb.tmp / "magictools_auth.json"), "text": AUTH_AFTER}])
    result = sb.gate()
    line = next((x for x in result.stdout.splitlines() if x.startswith("FAIL live-state")), "")
    return first(exit_is(result, 1), want("magictools_auth.json" in line, f"created file not named: {line!r}"))


SENTINEL_LOCALAPPDATA = "smoke-gate-sentinel-localappdata"


def env_problem(entries: list[dict], sb: Sandbox) -> str | None:
    if not entries:
        return "no such service command"
    for entry in entries:
        env = entry["env"]
        for key, value in (("HOME", str(sb.home)), ("XDG_RUNTIME_DIR", str(sb.runtime)),
                           ("LOCALAPPDATA", SENTINEL_LOCALAPPDATA)):
            if env.get(key) != value:
                return f"{entry['sub']}: {key} is {env.get(key)!r}, want the gate's {value!r}"
    return None


def case_service_env_inherited(sb: Sandbox) -> str | None:
    """L24: the gate runs status and stop with its own environment, unchanged."""
    sb.extra_env["LOCALAPPDATA"] = SENTINEL_LOCALAPPDATA
    result = sb.gate()
    return first(exit_is(result, 0), env_problem([c for c in sb.calls() if c["sub"] in ("status", "stop")], sb))


def case_restorer_env_inherited(sb: Sandbox) -> str | None:
    """L24: the restorer runs start with the gate's environment, unchanged."""
    sb.extra_env["LOCALAPPDATA"] = SENTINEL_LOCALAPPDATA
    result = sb.gate()
    return first(exit_is(result, 0), env_problem([c for c in sb.calls() if c["sub"] == "start"], sb))


def case_linux_no_xdg_runtime(sb: Sandbox) -> str | None:
    """L24: on Linux, XDG_RUNTIME_DIR unset or not a directory: exit 2, no service command."""
    sb.dropped_env.add("XDG_RUNTIME_DIR")
    result = sb.gate()
    problem = first(exit_is(result, 2), has(result.stdout, "FAIL xdg-runtime"), no_service_command(sb))
    if problem:
        return f"unset: {problem}"
    sb.dropped_env.clear()
    sb.extra_env["XDG_RUNTIME_DIR"] = str(sb.root / "absent-runtime")
    result = sb.gate()
    return first(exit_is(result, 2), has(result.stdout, "FAIL xdg-runtime"), no_service_command(sb))


FIXTURE_LINE = "    retry_count: 3          # aligned comment\n"
WRITTEN_LINE = "    retry_count: 3 # aligned comment\n"
SECRET_AUTH = "smoke-gate-kept-auth-token"
SECRET_LOG = "smoke-gate-kept-log-line"


def kept_case() -> dict[str, str]:
    before = "configuration:\n  intelligence:\n" + FIXTURE_LINE
    after = "configuration:\n  intelligence:\n" + WRITTEN_LINE
    evidence = ci_smokes.EVIDENCE_DIR
    rendered = f"{evidence}/{ci_smokes.EVIDENCE_RENDERED}"
    files = {f"{rendered}config.yaml": before, "config/config.yaml": after}
    for name in ("servers.yaml", "tool_overrides.yaml"):
        files[f"{rendered}{name}"] = files[f"config/{name}"] = "unchanged: true\n"
    files[f"{evidence}/{ci_smokes.EVIDENCE_TRANSCRIPT}"] = "".join(f"transcript line {n}\n" for n in range(1, 251))
    files["home/magictools_auth.json"] = SECRET_AUTH
    files["tmp/magictools_auth.json"] = SECRET_AUTH
    files["smoke.log"] = SECRET_LOG
    files["db/000001.vlog"] = SECRET_LOG
    return files


def case_keep_prints_evidence(sb: Sandbox) -> str | None:
    """L15a: with --keep, a FAIL case's block: the diff against its rendered fixture and the transcript's tail."""
    sb.set_scenario(lines=["FAIL smoke3-fast: keys outside the tier changed"], kept={"smoke3-fast": kept_case()})
    result = sb.gate("--keep")
    text = result.stdout
    block = text[text.find("begin evidence smoke3-fast"):text.find("end evidence smoke3-fast")]
    return first(exit_is(result, 1), want(block, f"no evidence block: {tail(text)}"),
                 want("-" + FIXTURE_LINE.rstrip("\n") in block and "+" + WRITTEN_LINE.rstrip("\n") in block,
                      f"no diff of config.yaml: {tail(block)}"),
                 want("transcript line 250" in block and "transcript line 51\n" in block
                      and "transcript line 50\n" not in block, "the transcript's last 200 lines are not in the block"),
                 want(block.count("transcript line ") == 200, "the block holds other than 200 transcript lines"))


def case_keep_excludes_auth(sb: Sandbox) -> str | None:
    """L15a: the auth file, the database and the log of a kept case never reach the output."""
    sb.set_scenario(lines=["FAIL smoke3-fast: keys outside the tier changed"], kept={"smoke3-fast": kept_case()})
    result = sb.gate("--keep")
    return first(exit_is(result, 1), has(result.stdout, "begin evidence smoke3-fast"),
                 lacks(result.stdout, SECRET_AUTH), lacks(result.stdout, SECRET_LOG))


def case_llm_port_from_config(sb: Sandbox) -> str | None:
    """L2a: llm_port in the live config.yaml, and something listening there after the stop: stop-not-verified."""
    result = sb.gate()
    return first(exit_is(result, 1), has(result.stdout, "FAIL stop-not-verified"), harness_not_run(sb))


def case_llm_port_default(sb: Sandbox) -> str | None:
    """L2a: no llm_port key, or no config.yaml: the default."""
    module = gate_module()
    no_key = module.resolve_ports({}, sb.config_dir / "config.yaml", (41001, 41002))
    absent = module.resolve_ports({}, sb.root / "absent.yaml", (41001, 41002))
    from_env = module.resolve_ports({"MCP_ENDPOINT_LLM_PORT": "41009"}, sb.config_dir / "config.yaml", (41001, 41002))
    return first(want(no_key == (41001, 41002), f"no key: {no_key}"), want(absent == (41001, 41002), f"absent: {absent}"),
                 want(from_env == (41001, 41009), f"from the definition: {from_env}"))


def case_llm_port_malformed(sb: Sandbox) -> str | None:
    """L2a: a malformed llm_port: exit 2, nothing touched."""
    result = sb.gate()
    return first(exit_is(result, 2), has(result.stdout, "FAIL llm-port"), no_service_command(sb), harness_not_run(sb))


def case_state_file_in_case(sb: Sandbox) -> str | None:
    """D13, L18: a serve case's service.state (config.DefaultConfigDir(), main.go:986-992) is inside its case
    directory, whatever MCP_MAGIC_TOOLS_CONFIG_DIR the parent has."""
    from magictools_smoke.tests.live_fakes import serve_record, write_fake_serve

    outside = sb.root / "parent-config"
    outside.mkdir()
    script = write_fake_serve(sb.root / "fake")
    with mock.patch.dict(os.environ, {"MCP_MAGIC_TOOLS_CONFIG_DIR": str(outside)}):
        ctx = ci_smokes.Context.for_unit_test(sb.root / "case", stub_url="http://127.0.0.1:9",
                                              binary_argv=[sys.executable, "-I", str(script)],
                                              ide_port=free_port(), llm_port=free_port())
        ctx.install_fixtures()
        with ci_smokes.Served(ctx):
            pass
    env = serve_record(ctx.root)["env"]
    config_dir = env.get("MCP_MAGIC_TOOLS_CONFIG_DIR")
    if not config_dir:
        home = Path(env.get("HOME", ""))
        config_dir = str(home / ("Library/Application Support" if sys.platform == "darwin" else ".config") / APP)
    state = (Path(config_dir) / "service.state").resolve()
    return want(state.is_relative_to(ctx.root.resolve()), f"service.state would be {state}, outside {ctx.root}")


def case_make_target_gate_args(sb: Sandbox) -> str | None:
    """L15a, G3: make -n smoke-gate GATE_ARGS=--keep prints the gate's one command with --keep."""
    if shutil.which("make") is None:
        return "skip: no make on this host (Windows runs python scripts/smoke_gate.py, G2)"
    result = subprocess.run(["make", "-n", "-f", str(MAKEFILE), "smoke-gate", "GATE_ARGS=--keep"],
                            cwd=MAKEFILE.parent, capture_output=True, text=True, check=False, timeout=60)
    lines = [line.strip() for line in result.stdout.splitlines() if "smoke_gate.py" in line]
    return first(want(result.returncode == 0, f"make -n exit {result.returncode}: {result.stderr.strip()}"),
                 want(lines == ["python3 scripts/smoke_gate.py --keep"], f"lines {lines}"))


# --- unit C pass 2: an exception or a signal inside the stop window, and the refusals before it --------------------

Inject = Callable[[object], contextlib.AbstractContextManager[object]]


def window_routes(sb: Sandbox, inject: Inject, fail_line: str, *args: str) -> str | None:
    """L10a under an exception inside the stop window: the restore and the exit mapping still run. Twice over one
    fake: restored, exit 1 and the marker gone; then the restore failing, exit 3 and the marker kept."""
    module = gate_module()
    runs = ((0, 1, False, "restored"), (1, 3, True, "restore fails"))
    for stops, (start_exit, code_wanted, marker_wanted, label) in enumerate(runs, start=1):
        sb.update_state(start_exit=start_exit)
        try:
            with inject(module):
                code, output = sb.in_process(*args)
        except Exception as exc:  # noqa: BLE001 - the escape is the fault under test
            return f"{label}: the exception escaped the gate: {type(exc).__name__}: {exc}"
        problem = first(want(code == code_wanted, f"exit {code}, want {code_wanted}: {tail(output)}"),
                        has(output, fail_line),
                        want(count(sb, "stop") == stops, f"{count(sb, 'stop')} stops, want {stops}: {sb.subs()}"),
                        want(sb.marker.exists() == marker_wanted,
                             "the marker is left" if sb.marker.exists() else "the marker was removed"))
        if problem:
            return f"{label}: {problem}"
    return None


def case_window_exception_plant_case(sb: Sandbox) -> str | None:
    """L10a: a plant case without `test` reaching the window (P1d's check bypassed): KeyError, FAIL gate."""
    path = sb.root / "plants-no-test.json"
    path.write_text(json.dumps({"cases": [{
        "name": "P-X", "file": "planted.txt", "anchor": "UNPLANTED", "replacement": "PLANTED P-X",
        "command": ["{python}", "scripts/magictools_smoke/ci_smokes.py", "--live-snapshot", "{live_snapshot}"]}]}),
        encoding="utf-8")

    def inject(module: object) -> contextlib.AbstractContextManager[object]:
        return mock.patch.object(module.Gate, "check_plants",  # type: ignore[attr-defined]
                                 lambda self, p: json.loads(Path(p).read_text(encoding="utf-8")))

    return window_routes(sb, inject, "FAIL gate: KeyError", "--plants", str(path))


def case_window_exception_manifest_full(sb: Sandbox) -> str | None:
    """L10a: a full disk while the snapshot manifest is written: OSError, FAIL gate."""
    def inject(module: object) -> contextlib.AbstractContextManager[object]:
        return mock.patch.object(module.ci_smokes, "write_manifest",  # type: ignore[attr-defined]
                                 side_effect=OSError(errno.ENOSPC, "No space left on device"))

    return window_routes(sb, inject, "FAIL gate: OSError")


def case_window_exception_rehash_vanished(sb: Sandbox) -> str | None:
    """L10a: a file vanishing during the re-hash: FileNotFoundError, FAIL gate."""
    def inject(module: object) -> contextlib.AbstractContextManager[object]:
        real = module.ci_smokes.snapshot_manifest  # type: ignore[attr-defined]
        calls: list[int] = []

        def flaky(*args: object, **kwargs: object) -> object:
            calls.append(1)
            if len(calls) >= 2:
                raise FileNotFoundError(errno.ENOENT, "No such file or directory", "db/000002.sst")
            return real(*args, **kwargs)

        return mock.patch.object(module.ci_smokes, "snapshot_manifest", side_effect=flaky)  # type: ignore[attr-defined]

    return window_routes(sb, inject, "FAIL gate: FileNotFoundError")


def case_window_exception_evidence_diff(sb: Sandbox) -> str | None:
    """L10a: unified_diff raising while --keep prints a failed case's evidence: FAIL gate."""
    sb.set_scenario(lines=["FAIL smoke3-fast: keys outside the tier changed"], kept={"smoke3-fast": kept_case()})

    def inject(module: object) -> contextlib.AbstractContextManager[object]:
        error = UnicodeDecodeError("utf-8", b"\xff", 0, 1, "invalid start byte")
        return mock.patch.object(module, "unified_diff", side_effect=error)

    return window_routes(sb, inject, "FAIL gate: UnicodeDecodeError", "--keep")


class StuckChild:
    """A harness child that outlives terminate and kill: both waits time out."""

    pid = 999998
    returncode = None

    def poll(self) -> None:
        return None

    def terminate(self) -> None:
        return None

    def kill(self) -> None:
        return None

    def wait(self, timeout: float | None = None) -> int:
        raise subprocess.TimeoutExpired(["stuck-child"], timeout or 0)


def case_window_exception_child_wait(sb: Sandbox) -> str | None:
    """L10a: stop_children's second wait timing out: FAIL scratch-leak naming the child; the restore still runs."""
    def inject(module: object) -> contextlib.AbstractContextManager[object]:
        real = module.Gate.smokes  # type: ignore[attr-defined]

        def smokes(self: object, manifest: Path) -> int:
            self.children.append(StuckChild())  # type: ignore[attr-defined]
            return real(self, manifest)

        return mock.patch.object(module.Gate, "smokes", smokes)  # type: ignore[attr-defined]

    return window_routes(sb, inject, f"FAIL scratch-leak: child {StuckChild.pid}")


def case_window_finally_guarded(sb: Sandbox) -> str | None:
    """L10a: one step of the finally raising (the children's stop) skips neither the restore nor the exit mapping."""
    def inject(module: object) -> contextlib.AbstractContextManager[object]:
        return mock.patch.object(module.Gate, "stop_children",  # type: ignore[attr-defined]
                                 side_effect=RuntimeError("planted"))

    return window_routes(sb, inject, "FAIL stop-children: RuntimeError: planted")


def case_restore_signal_deferred(sb: Sandbox) -> str | None:
    """L6, L11: a first signal during the restore wait is deferred: the work directory removed, and exit 1 when
    restored, exit 3 with the marker kept when the restore fails."""
    module = gate_module()
    real = module.Gate.restore

    def restore(self: object) -> bool:
        self.on_signal(signal.SIGINT, None)  # type: ignore[attr-defined]
        return real(self)

    for start_exit, code_wanted, marker_wanted, label in ((0, 1, False, "restored"), (1, 3, True, "restore fails")):
        sb.update_state(start_exit=start_exit)
        try:
            with mock.patch.object(module.Gate, "restore", restore):
                code, output = sb.in_process()
        except Exception as exc:  # noqa: BLE001 - the escape is the fault under test
            return f"{label}: the signal escaped the gate: {type(exc).__name__}: {exc}"
        problem = first(want(code == code_wanted, f"exit {code}, want {code_wanted}: {tail(output)}"),
                        has(output, "FAIL interrupted: SIGINT"),
                        want(work_dirs(sb) == [], f"left in the work root: {work_dirs(sb)}"),
                        want(sb.marker.exists() == marker_wanted,
                             "the marker is left" if sb.marker.exists() else "the marker was removed"))
        if problem:
            return f"{label}: {problem}"
    return None


class HungIntermediate(SilentRestorer):
    """The Windows intermediate that never exits within the armed bound."""

    def __init__(self) -> None:
        super().__init__()
        self.killed = False

    def wait(self, timeout: float | None = None) -> int:
        raise subprocess.TimeoutExpired(["intermediate"], timeout or 0)

    def kill(self) -> None:
        self.killed = True
        self.returncode = -9


def case_restorer_intermediate_timeout(sb: Sandbox) -> str | None:
    """L25: the intermediate's wait times out (TimeoutExpired, not OSError): exit 2, the intermediate killed, no
    marker, nothing stopped. The spawn is injected, so this runs against a fake on every OS."""
    stubs: list[HungIntermediate] = []

    def popen(argv: list[str], **kwargs: object) -> HungIntermediate:
        stubs.append(HungIntermediate())
        return stubs[-1]

    sb.write_seams(timeouts={**FAST_TIMEOUTS, "armed": 1})
    try:
        code, output = sb.in_process(popen=popen, mechanism="win32")
    except Exception as exc:  # noqa: BLE001 - the escape is the fault under test
        return f"the timeout escaped the gate: {type(exc).__name__}: {exc}"
    return first(want(code == 2, f"exit {code}, want 2: {tail(output)}"), has(output, "FAIL restorer"),
                 want(stubs and stubs[0].killed, "the intermediate was not killed"),
                 want("stop" not in sb.subs(), f"service commands {sb.subs()}"), harness_not_run(sb),
                 want(not sb.marker.exists(), "a marker was left"))


def case_plants_case_malformed(sb: Sandbox) -> str | None:
    """P1d: a plant case without `test`, without `name`, or with a non-string value: exit 2 before any service
    command."""
    command = ["{python}", "scripts/magictools_smoke/ci_smokes.py", "--only", "smokeX", "--live-snapshot",
               "{live_snapshot}"]
    base = {"file": "planted.txt", "anchor": "UNPLANTED", "replacement": "PLANTED P-X", "command": command}
    variants = {"no test": {"name": "P-X"}, "no name": {"test": "smokeX"},
                "a non-string test": {"name": "P-X", "test": ["smokeX"]}}
    for label, fields in variants.items():
        path = sb.root / "plants-malformed.json"
        path.write_text(json.dumps({"cases": [{**base, **fields}]}), encoding="utf-8")
        result = sb.gate("--plants", str(path))
        problem = first(exit_is(result, 2), has(result.stdout, "FAIL plants"), no_service_command(sb),
                        harness_not_run(sb))
        if problem:
            return f"{label}: {problem}"
    return None


def case_service_binary_in_tree(sb: Sandbox) -> str | None:
    """L1: a --service-binary that resolves inside the repository, directly or through a link: exit 2, no service
    command; the installed binary named the same way is accepted."""
    decoy_dir = sb.repo / "dist"
    decoy = sb.write_fake_binary(decoy_dir)
    shutil.copy2(sb.state_file, decoy_dir / "fake-service-state.json")
    paths = {"direct": decoy}
    if POSIX:
        link = sb.root / "links" / decoy.name
        link.parent.mkdir()
        os.symlink(decoy, link)
        paths["through a link"] = link
    # The case-variant leg: the repository reached through a differently-cased spelling, which a case-insensitive
    # filesystem (macOS's and Windows's default) resolves to the same directory. Probed, not assumed.
    variant = sb.repo.with_name(sb.repo.name.upper())
    case_skip = None
    if variant.exists() and os.path.samefile(variant, sb.repo):
        paths["through a differently-cased path"] = variant / decoy_dir.name / decoy.name
    else:
        case_skip = (f"the case-variant leg only: the filesystem under {sb.root} is case-sensitive "
                     f"({variant.name} does not reach {sb.repo.name}); the other legs passed")
    for label, path in paths.items():
        result = sb.gate("--service-binary", str(path))
        problem = first(exit_is(result, 2), has(result.stdout, "FAIL service-binary"), no_service_command(sb),
                        want(sb.calls(decoy_dir) == [],
                             f"the tree's binary ran: {[c['sub'] for c in sb.calls(decoy_dir)]}"),
                        harness_not_run(sb))
        if problem:
            return f"{label}: {problem}"
    result = sb.gate("--service-binary", str(sb.binary))
    problem = first(exit_is(result, 0), want(sb.calls(decoy_dir) == [], "the tree's binary ran"))
    if problem:
        return problem
    return f"skip: {case_skip}" if case_skip else None


def case_service_binary_relative(sb: Sandbox) -> str | None:
    """L1, L25: a relative --service-binary, the gate run from a subdirectory: the marker holds an absolute path (the
    restorer runs from the state directory), so the run restores: exit 0, no marker left."""
    sub = sb.root / "elsewhere" / "deeper"
    sub.mkdir(parents=True)
    relative = os.path.relpath(sb.binary, sub)
    seen: list[str] = []

    def popen(argv: list[str], **kwargs: object) -> object:
        with contextlib.suppress(OSError, ValueError):
            seen.append(json.loads(sb.marker.read_text(encoding="utf-8")).get("binary", ""))
        return subprocess.Popen(argv, **kwargs)

    if os.path.isabs(relative):
        return "skip: no relative spelling of the binary exists (another drive)"
    previous = os.getcwd()
    os.chdir(sub)
    try:
        code, output = sb.in_process("--service-binary", relative, popen=popen)
    finally:
        os.chdir(previous)
    return first(want(code == 0, f"exit {code}, want 0: {tail(output)}"),
                 want(len(seen) == 1 and os.path.isabs(seen[0]), f"the marker's binary was {seen}, want one absolute"),
                 want(not sb.marker.exists(), "the marker is left"), restored(sb, output))


def case_pre_window_signal(sb: Sandbox) -> str | None:
    """L25, L11: a signal before the window (preflight, the run-lock wait) is the gate's: exit 2, no stop, no marker."""
    module = gate_module()
    saved = {name: signal.getsignal(getattr(signal, name)) for name in SIGNAL_NAMES if hasattr(signal, name)}
    sb.state_dir.mkdir(parents=True, exist_ok=True)
    lock = module.FileLock(sb.state_dir / module.RUN_LOCK)

    def check(label: str, code: int, output: str) -> str | None:
        return first(want(code == 2, f"{label}: exit {code}, want 2: {tail(output)}"),
                     want("stop" not in sb.subs() and "start" not in sb.subs(), f"{label}: service calls {sb.subs()}"),
                     harness_not_run(sb), want(not sb.marker.exists(), f"{label}: a marker was left"))

    def in_preflight(gate: object) -> object:
        signal.raise_signal(signal.SIGINT)  # the handler runs before this returns (SIGINT: a gate without its
        raise AssertionError("the signal did not reach the gate's handler")  # handler gets a KeyboardInterrupt)

    try:
        try:
            with mock.patch.object(module.Gate, "preflight", in_preflight):
                code, output = sb.in_process(install_signals=True)
        except (Exception, KeyboardInterrupt) as exc:  # noqa: BLE001 - the escape is the fault under test
            return f"in preflight: the signal escaped the gate: {type(exc).__name__}: {exc}"
        problem = check("in preflight", code, output)
        if problem:
            return problem
        if not lock.acquire(5, 0.05):
            return "the test could not take the run lock"
        threading.Timer(0.5, lambda: signal.raise_signal(signal.SIGINT)).start()
        try:
            code, output = sb.in_process(install_signals=True)
        except (Exception, KeyboardInterrupt) as exc:  # noqa: BLE001
            return f"in the run-lock wait: the signal escaped the gate: {type(exc).__name__}: {exc}"
        return check("in the run-lock wait", code, output)
    finally:
        lock.release()
        for name, handler in saved.items():
            signal.signal(getattr(signal, name), handler)


def case_service_binary_stat_fails(sb: Sandbox) -> str | None:
    """L1: when the identity check of the binary against the repository cannot be made (a stat fails), the gate
    refuses: exit 2, FAIL service-binary, no service command; it never lets the binary through."""
    with mock.patch("os.path.samefile", side_effect=OSError("stat refused")):
        code, output = sb.in_process("--service-binary", str(sb.binary))
    return first(want(code == 2, f"exit {code}, want 2: {tail(output)}"), has(output, "FAIL service-binary"),
                 no_service_command(sb), harness_not_run(sb))


def case_restore_act_bounded(sb: Sandbox) -> str | None:
    """L25: every status call of the act is bounded by what remains of the act's overall bound, so a status that
    hangs after the start cannot carry the act past it: failed, the marker kept."""
    module = gate_module()
    bound = 3.0
    sb.update_state(running=False, listening=False, slow_status_when_running=30)
    sb.write_seams(timeouts={**FAST_TIMEOUTS, "restore_result": bound, "health": 60, "service_action": 60})
    sb.write_marker("slow-run")
    with mock.patch.dict(os.environ, sb.env(), clear=True):
        seams = module.load_seams(sb.seams_path)
    marker = json.loads(sb.marker.read_text(encoding="utf-8"))
    box: dict[str, object] = {}

    def target() -> None:
        try:
            box["result"] = module.act(marker, seams, io.StringIO())
        except Exception as exc:  # noqa: BLE001 - reported below
            box["error"] = exc

    began = time.monotonic()
    thread = threading.Thread(target=target, daemon=True)
    thread.start()
    thread.join(timeout=bound + 4)
    elapsed = time.monotonic() - began
    if thread.is_alive():
        return f"the act still runs {elapsed:.1f}s after it began; its bound is {bound:g}s"
    if "error" in box:
        return f"the act raised {type(box['error']).__name__}: {box['error']}"
    outcome = box["result"].get("outcome")  # type: ignore[union-attr]
    return first(want(elapsed <= bound + 2, f"the act took {elapsed:.1f}s, past its {bound:g}s bound"),
                 want(outcome == "failed", f"outcome {outcome}, want failed"),
                 want(count(sb, "start") == 1, f"{count(sb, 'start')} starts: {sb.subs()}"),
                 want(sb.marker.exists(), "the marker was removed"))


# --- unit C pass 3: a lost stdout, a signal before the stop, and the gate's margin over the restorer's bound -------

class BrokenAfter(io.TextIOBase):
    """A stdout whose reader went away once `needle` was written (a `| tee` killed by Ctrl-C): every later write and
    flush raises BrokenPipeError."""

    def __init__(self, needle: str) -> None:
        super().__init__()
        self.needle = needle
        self.text = ""
        self.broken = False
        self.refused = 0

    def writable(self) -> bool:
        return True

    def write(self, text: str) -> int:
        if self.broken:
            self.refused += 1
            raise BrokenPipeError(errno.EPIPE, "Broken pipe")
        self.text += text
        self.broken = self.needle in self.text
        return len(text)

    def flush(self) -> None:
        if self.broken:
            self.refused += 1
            raise BrokenPipeError(errno.EPIPE, "Broken pipe")

    def close(self) -> None:
        self.broken = False  # the finalizer's flush is the test's, not the gate's
        super().close()


def reset_running(sb: Sandbox, start_exit: int) -> None:
    """The fake running again and no marker, so one sandbox serves several gate runs."""
    sb.marker.unlink(missing_ok=True)
    sb.update_state(running=True, listening=True, stopped_at=None, enabled="true", healthy=True, start_exit=start_exit)


def case_say_broken_pipe(sb: Sandbox) -> str | None:
    """L10a: the gate's stdout lost after the stop: the restore, the scratch removal and the exit mapping still run:
    exit 1 with the marker gone when restored, exit 3 with the marker kept when the restore fails. In process, with a
    writer that refuses every line after `ok service-stopped`; then a gate subprocess whose stdout pipe is closed
    after that line, which must also end with that exit code and without a traceback."""
    runs = ((0, 1, False, "restored"), (1, 3, True, "restore fails"))
    for start_exit, code_wanted, marker_wanted, label in runs:
        reset_running(sb, start_exit)
        out = BrokenAfter("ok service-stopped")
        try:
            code, _ = sb.in_process(out=out)
        except Exception as exc:  # noqa: BLE001 - the escape is the fault under test
            return f"in process, {label}: the write error escaped the gate: {type(exc).__name__}: {exc}"
        problem = first(want(out.refused, f"no line was refused, so the pipe never broke: {tail(out.text)}"),
                        want(code == code_wanted, f"exit {code}, want {code_wanted}: {tail(out.text)}"),
                        want(count(sb, "stop") >= 1, f"no stop: {sb.subs()}"),
                        want(work_dirs(sb) == [], f"left in the work root: {work_dirs(sb)}"),
                        want(sb.marker.exists() == marker_wanted,
                             "the marker is left" if sb.marker.exists() else "the marker was removed"))
        if problem:
            return f"in process, {label}: {problem}"
    for start_exit, code_wanted, marker_wanted, label in runs:
        reset_running(sb, start_exit)
        errors = sb.root / "gate-stderr.txt"
        with errors.open("wb") as err:
            proc = subprocess.Popen(sb.gate_argv(), env=sb.env(), cwd=sb.root, stdout=subprocess.PIPE, stderr=err)
        sb.pids.append(proc.pid)
        seen: list[bytes] = []
        assert proc.stdout is not None
        for raw in proc.stdout:
            seen.append(raw)
            if b"ok service-stopped" in raw:
                break
        proc.stdout.close()
        try:
            code = proc.wait(timeout=120)
        except subprocess.TimeoutExpired:
            proc.kill()
            return f"subprocess, {label}: the gate did not exit within 120 s of its stdout closing"
        stderr = errors.read_text(encoding="utf-8", errors="replace")
        problem = first(want(any(b"ok service-stopped" in line for line in seen),
                             f"no ok service-stopped before the pipe closed: {seen[-3:]}"),
                        want(code == code_wanted, f"exit {code}, want {code_wanted}; stderr {tail(stderr)}"),
                        want("Traceback" not in stderr and "Exception ignored" not in stderr,
                             f"stderr {tail(stderr)}"),
                        want(work_dirs(sb) == [], f"left in the work root: {work_dirs(sb)}"),
                        want(sb.marker.exists() == marker_wanted,
                             "the marker is left" if sb.marker.exists() else "the marker was removed"))
        if problem:
            return f"subprocess, {label}: {problem}"
    return None


SIGNAL_NAMES = ("SIGINT", "SIGTERM", "SIGHUP", "SIGBREAK")


def case_pre_stop_signal(sb: Sandbox) -> str | None:
    """L25, L11: a signal before the stop is the gate's, never a KeyboardInterrupt: exit 2, no stop, no stale marker.
    Landing in the spawn, before any restorer exists: the gate removes the marker. Landing in the armed wait, with a
    restorer spawned (held on the restore lock, so not yet armed): the gate tells it, it acts (the service running:
    already-running, the marker removed), and the gate waits for that result."""
    module = gate_module()
    saved = {name: signal.getsignal(getattr(signal, name)) for name in SIGNAL_NAMES if hasattr(signal, name)}

    def run_leg(label: str, popen: Callable[..., object], outcome_wanted: list[str]) -> str | None:
        try:
            code, output = sb.in_process(popen=popen, install_signals=True)
        except (Exception, KeyboardInterrupt) as exc:  # noqa: BLE001 - the escape is the fault under test
            return f"{label}: the signal escaped the gate: {type(exc).__name__}: {exc}"
        outcomes = [r.get("outcome") for r in sb.results()]
        return first(want(code == 2, f"{label}: exit {code}, want 2: {tail(output)}"),
                     has(output, "FAIL interrupted"),
                     want("stop" not in sb.subs() and "start" not in sb.subs(), f"{label}: service calls {sb.subs()}"),
                     harness_not_run(sb), want(not sb.marker.exists(), f"{label}: a stale marker was left"),
                     want(outcomes == outcome_wanted, f"{label}: results {outcomes}, want {outcome_wanted}"))

    def in_spawn(argv: list[str], **kwargs: object) -> object:
        signal.raise_signal(signal.SIGINT)  # the handler runs before this returns
        raise AssertionError("the signal did not reach the gate's handler")

    lock = module.FileLock(sb.state_dir / module.RESTORE_LOCK)

    def in_armed_wait(argv: list[str], **kwargs: object) -> object:
        if not lock.acquire(5, 0.05):
            raise AssertionError("the test could not take the restore lock")
        proc = subprocess.Popen(argv, **kwargs)
        sb.pids.append(proc.pid)

        def later() -> None:
            time.sleep(0.5)  # the gate is in its armed wait: the restorer waits on the lock
            signal.raise_signal(signal.SIGINT)
            time.sleep(0.3)
            lock.release()

        threading.Thread(target=later, daemon=True).start()
        return proc

    try:
        problem = run_leg("in the spawn", in_spawn, [])
        if problem:
            return problem
        return run_leg("in the armed wait", in_armed_wait, ["already-running"])
    finally:
        lock.release()
        for name, handler in saved.items():
            signal.signal(getattr(signal, name), handler)


class _Told:
    """A restorer's stdin: closing it is the gate's tell."""

    def __init__(self, on_close: Callable[[], None]) -> None:
        self.on_close = on_close
        self.closed = False

    def write(self, data: bytes) -> int:
        return len(data)

    def flush(self) -> None:
        return None

    def close(self) -> None:
        if not self.closed:
            self.closed = True
            self.on_close()


class LateRestorer(SilentRestorer):
    """A restorer stub that arms at once and, told to act, begins its act `delay` seconds later and writes `restored`
    `finish` seconds into its own bound: past the gate's restore_result, inside it plus the margin (L25)."""

    def __init__(self, sb: Sandbox, run_id: str, log: object, delay: float, finish: float) -> None:
        super().__init__()
        self.sb, self.run_id, self.delay, self.finish = sb, run_id, delay, finish
        log.write(f"armed {run_id} stub\n".encode())  # type: ignore[attr-defined]
        log.flush()  # type: ignore[attr-defined]
        self.stdin = _Told(self.act)  # type: ignore[assignment]
        self.wrote: float | None = None

    def act(self) -> None:
        told = time.monotonic()

        def later() -> None:
            time.sleep(self.delay + self.finish)
            path = self.sb.state_dir / f"result-{self.run_id}.json"
            tmp = path.with_name(f".{path.name}.stub.tmp")
            tmp.write_text(json.dumps({"run": self.run_id, "outcome": "restored", "time": "stub", "why": ""}),
                           encoding="utf-8")
            os.replace(tmp, path)
            self.sb.marker.unlink(missing_ok=True)
            self.wrote = time.monotonic() - told

        threading.Thread(target=later, daemon=True).start()


def case_restore_result_margin(sb: Sandbox) -> str | None:
    """L25: the gate's wait for the result begins before the restorer's act does, so it waits restore_result plus a
    5 s margin: a restorer that begins 1 s after the tell and finishes 1.7 s into its own 2 s bound is reported as
    restored, not as exit 3."""
    bound = 2.0
    stubs: list[LateRestorer] = []

    def popen(argv: list[str], **kwargs: object) -> LateRestorer:
        run_id = argv[argv.index("--restore") + 1]
        stubs.append(LateRestorer(sb, run_id, kwargs["stdout"], delay=1.0, finish=bound - 0.3))
        return stubs[-1]

    sb.write_seams(timeouts={**FAST_TIMEOUTS, "restore_result": bound})
    code, output = sb.in_process(popen=popen, mechanism="posix")
    wrote = stubs[0].wrote if stubs else None
    return first(want(stubs, "no restorer was spawned"),
                 want(code == 0, f"exit {code}, want 0 (the result came {wrote}s after the tell): {tail(output)}"),
                 has(output, "ok service-restored"), lacks(output, "no result after"),
                 want(wrote is not None and wrote > bound, f"the stub wrote its result {wrote}s after the tell, not "
                                                           f"past the gate's {bound:g}s"),
                 want(not sb.marker.exists(), "the marker is left"))


# Each case: (function, sandbox options). The order is the record's: G4, L1 to L16, L20i, then record pass 3's rows.
CASES: dict[str, tuple[Callable[[Sandbox], str | None], dict[str, object]]] = {
    "gate-head-clean": (case_gate_head_clean, {}),
    "gate-head-dirty": (case_gate_head_dirty, {}),
    "gate-no-git": (case_gate_no_git, {"git_repo": False}),
    "stop-uses-installed-binary": (case_stop_uses_installed_binary, {}),
    "stop-not-verified": (case_stop_not_verified, {}),
    "snapshot-detects": (case_snapshot_detects, {}),
    "rehash-detects": (case_rehash_detects, {}),
    "restart-on-success": (case_restart_on_success, {}),
    "restart-on-fail": (case_restart_on_fail, {}),
    "restart-on-interrupt": (case_restart_on_interrupt, {}),
    "ports-in-use": (case_ports_in_use, {}),
    "no-definition-change": (case_no_definition_change, {}),
    "found-stopped-left-stopped": (case_found_stopped_left_stopped, {"running": False}),
    "not-installed": (case_not_installed, {"running": False, "registered": False, "definition": False}),
    "restart-fails-exit-3": (case_restart_fails_exit_3, {}),
    "marker-recovers": (case_marker_recovers, {}),
    "interrupt-restarts": (case_interrupt_restarts, {}),
    "kill-leaves-marker": (case_kill_leaves_marker, {}),
    "second-gate-queues": (case_second_gate_queues, {}),
    "windows-port-from-task": (case_windows_port_from_task, {}),
    "came-back": (case_came_back, {}),
    "scratch-removed": (case_scratch_removed, {}),
    "serve-left-running": (case_serve_left_running, {}),
    "db-changed-by-other": (case_db_changed_by_other, {}),
    "db-held": (case_db_held, {}),
    "live-endpoint-loopback-only": (case_live_endpoint_loopback_only, {}),
    "restorer-armed-first": (case_restorer_armed_first, {}),
    "restorer-not-armed": (case_restorer_not_armed, {}),
    "restorer-breakaway-refused": (case_restorer_breakaway_refused, {}),
    "restorer-acts-on-eof": (case_restorer_acts_on_eof, {}),
    "state-dir-outside": (case_state_dir_outside, {}),
    "term-then-kill-10s": (case_term_then_kill_10s, {}),
    "restore-after-gate-killed": (case_restore_after_gate_killed, {}),
    "break-then-taskkill": (case_break_then_taskkill, {}),
    "restore-fails": (case_restore_fails, {}),
    "restore-verify-fails": (case_restore_verify_fails, {}),
    "restore-race": (case_restore_race, {}),
    "gate-waits-for-restorer": (case_gate_waits_for_restorer, {}),
    "restore-owner-first": (case_restore_owner_first, {}),
    "stale-marker": (case_stale_marker, {}),
    "recover-starts": (case_recover_starts, {}),
    "clear-marker-leaves": (case_clear_marker_leaves, {}),
    "plant-needs-green-baseline": (case_plant_needs_green_baseline, {}),
    "plant-baseline-green": (case_plant_baseline_green, {}),
    "plant-baseline-blocked": (case_plant_baseline_blocked, {}),
    "plants-rendered": (case_plants_rendered, {}),
    "plants-placeholder-missing": (case_plants_placeholder_missing, {}),
    "plants-unknown-placeholder": (case_plants_unknown_placeholder, {}),
    "stopped-but-listening": (case_stopped_but_listening, {"running": False, "listening_override": True}),
    "enabled-not-running": (case_enabled_not_running, {"platform": "win32", "running": False, "enabled": "true"}),
    "disabled-not-running": (case_disabled_not_running, {"platform": "win32", "running": False, "enabled": "false"}),
    "auth-file-hashed": (case_auth_file_hashed, {}),
    "auth-file-absent": (case_auth_file_absent, {}),
    "service-env-inherited": (case_service_env_inherited, {}),
    "restorer-env-inherited": (case_restorer_env_inherited, {}),
    "linux-no-xdg-runtime": (case_linux_no_xdg_runtime, {"platform": "linux"}),
    "keep-prints-evidence": (case_keep_prints_evidence, {}),
    "keep-excludes-auth": (case_keep_excludes_auth, {}),
    "llm-port-from-config": (case_llm_port_from_config, {"llm_port_line": "PORT", "extra_listen_port": True}),
    "llm-port-default": (case_llm_port_default, {}),
    "llm-port-malformed": (case_llm_port_malformed, {"llm_port_line": "not-a-port"}),
    "state-file-in-case": (case_state_file_in_case, {}),
    "make-target-gate-args": (case_make_target_gate_args, {}),
    "window-exception-plant-case": (case_window_exception_plant_case, {}),
    "window-exception-manifest-full": (case_window_exception_manifest_full, {}),
    "window-exception-rehash-vanished": (case_window_exception_rehash_vanished, {}),
    "window-exception-evidence-diff": (case_window_exception_evidence_diff, {}),
    "window-exception-child-wait": (case_window_exception_child_wait, {}),
    "window-finally-guarded": (case_window_finally_guarded, {}),
    "restore-signal-deferred": (case_restore_signal_deferred, {}),
    "restorer-intermediate-timeout": (case_restorer_intermediate_timeout, {}),
    "plants-case-malformed": (case_plants_case_malformed, {}),
    "service-binary-in-tree": (case_service_binary_in_tree, {}),
    "service-binary-relative": (case_service_binary_relative, {}),
    "pre-window-signal": (case_pre_window_signal, {}),
    "service-binary-stat-fails": (case_service_binary_stat_fails, {}),
    "restore-act-bounded": (case_restore_act_bounded, {}),
    "say-broken-pipe": (case_say_broken_pipe, {}),
    "pre-stop-signal": (case_pre_stop_signal, {}),
    "restore-result-margin": (case_restore_result_margin, {}),
}


def build_sandbox(root: Path, options: dict[str, object]) -> Sandbox:
    options = dict(options)
    listening = options.pop("listening_override", None)
    extra_listen = options.pop("extra_listen_port", False)
    port = free_port() if extra_listen else None
    if options.get("llm_port_line") == "PORT":
        options["llm_port_line"] = str(port)
    sb = Sandbox(root, **options)
    if listening is not None:
        sb.update_state(listening=listening)
    if port is not None:
        sb.update_state(extra_listen=[port])
    return sb


def run_case(name: str) -> tuple[str, str | None]:
    function, options = CASES[name]
    # resolved: a case that changes directory sees the real path (os.getcwd), so a relative path must meet the seams'
    # sandbox spelled the same way (macOS's temporary directory is reached through a link)
    root = Path(tempfile.mkdtemp(prefix="smoke-gate-test-")).resolve()
    sb = None
    try:
        sb = build_sandbox(root, options)
        sb.host.start()
        problem = function(sb)
    except Exception as exc:  # noqa: BLE001 - every case reports and the run goes on
        problem = f"{type(exc).__name__}: {exc}"
    finally:
        if sb is not None:
            sb.cleanup()
            sb.host.join(timeout=5)
        shutil.rmtree(root, ignore_errors=True)
    if problem and problem.startswith("skip: "):
        return "skip", problem[len("skip: "):]
    return ("FAIL", problem) if problem else ("ok", None)


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--case", action="append", default=[], help="run only this case (repeatable)")
    args = parser.parse_args(argv)
    unknown = [name for name in args.case if name not in CASES]
    if unknown:
        print(f"FAIL harness: unknown cases {unknown}")
        return 2
    failed = 0
    for name in args.case or list(CASES):
        status, why = run_case(name)
        print(f"{status} {name}" + (f": {why}" if why else ""), flush=True)
        failed += status == "FAIL"
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
