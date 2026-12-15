#!/usr/bin/env python3
"""The local smoke gate: the configure smokes on a machine that runs a live MagicTools service (0045-MADR G1).

It stops the live service through the installed binary's `service stop` and verifies it stopped, hashes the live
paths, runs scripts/magictools_smoke/ci_smokes.py --build --live-snapshot <manifest> in a scratch work directory,
re-checks and re-hashes, and has a detached restorer, armed before the stop, run `service start` again, also on
failure, interrupt or kill (0045-MADR G1 to G4, L1 to L25, O2, O5). It never writes the live paths and never
signals the service.

    python3 scripts/smoke_gate.py                       # make smoke-gate
    python3 scripts/smoke_gate.py --keep                # keep the work directory; print each failed case's evidence
    python3 scripts/smoke_gate.py --plants FILE         # the plant file's plants inside the window (P1b to P1d)
    python3 scripts/smoke_gate.py --live-endpoint http://127.0.0.1:PORT   # also look for Ollama there (L20i)
    python3 scripts/smoke_gate.py --service-binary PATH # the installed binary, if the definition cannot name it
    python3 scripts/smoke_gate.py --recover             # the owner: restore after exit 3 or stale-marker (L10b)
    python3 scripts/smoke_gate.py --clear-marker        # the owner: remove the marker, leave the service as it is

Output: "ok <step>", "FAIL <step>: <why>" or "note <topic>: <text>", going on where it can. Exit 0 all green; 1 any
FAIL with the service restored; 2 cannot run, the service not touched; 3 the service not restored (the owner
restores it: `python scripts/smoke_gate.py --recover`, or `mcp-server-magictools service start` and `service
status` and then --clear-marker).

--seams FILE is for scripts/smoke_gate_test.py only: it names a sandbox (home, repository, state directory, work
root, ports, platform) inside which every path must lie, so no test reaches the real service, home or ports.
"""

from __future__ import annotations

import argparse
import json
import os
import plistlib
import re
import shlex
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
import uuid
import xml.etree.ElementTree as ElementTree
from collections.abc import Callable
from dataclasses import dataclass, field
from datetime import datetime, timezone
from pathlib import Path
from typing import TextIO

SCRIPTS = Path(__file__).resolve().parent
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from magictools_smoke import ci_smokes  # noqa: E402
from magictools_smoke.common import ConfigEditor, SmokeError, unified_diff  # noqa: E402

GATE_SCRIPT = Path(__file__).resolve()
REPO = SCRIPTS.parent
APP = "mcp-server-magictools"
LAUNCHD_LABEL = "com.magictools.mcp-server-magictools"  # cmd/mcp-server-magictools/service_constants.go:6
SYSTEMD_UNIT = f"{APP}.service"  # service.go:299
TASK_NAME = "\\" + APP  # the scheduled task (record 0026)
STATE_DIR_NAME = "magictools-smoke-gate"
DEFAULT_IDE_PORT = 48080  # config.ResolveBindAddr's default
DEFAULT_LLM_PORT = 48081  # config.ResolveLLMBindAddr's default (internal/config/config.go:118)
HARNESS_PORTS = (48099, 48098)  # the scratch serve's ports (common.py:27-28)
LIVE_PORTS = frozenset({DEFAULT_IDE_PORT, DEFAULT_LLM_PORT, *HARNESS_PORTS, *ci_smokes.DISCOVER_PORTS})
TESTING_VAR = "MAGICTOOLS_SMOKE_GATE_TESTING"
SANDBOX_PREFIX = "smoke-gate-test-"
MARKER = "marker.json"
RUN_LOCK = "run.lock"
RESTORE_LOCK = "restore.lock"
OWNER_COMMAND = ("python scripts/smoke_gate.py --recover; or mcp-server-magictools service start, then "
                 "mcp-server-magictools service status, then python scripts/smoke_gate.py --clear-marker")
EVIDENCE_TAIL = 200
# Windows creation flags (L25); defined here too so the spawn's arguments can be checked on any OS.
CREATE_NEW_PROCESS_GROUP = getattr(subprocess, "CREATE_NEW_PROCESS_GROUP", 0x00000200)
DETACHED_PROCESS = getattr(subprocess, "DETACHED_PROCESS", 0x00000008)
CREATE_BREAKAWAY_FROM_JOB = getattr(subprocess, "CREATE_BREAKAWAY_FROM_JOB", 0x01000000)
RESTORER_FLAGS = CREATE_NEW_PROCESS_GROUP | DETACHED_PROCESS | CREATE_BREAKAWAY_FROM_JOB
PLACEHOLDER = re.compile(r"\{[^{}]*\}")
KNOWN_PLACEHOLDERS = frozenset({"{python}", "{repo}", "{live_snapshot}"})
_DIRECT = urllib.request.build_opener(urllib.request.ProxyHandler({}))  # loopback only, never through a proxy


class GateCannot(Exception):
    """The gate cannot run, or cannot go on before touching the service: exit 2 (step, why)."""

    def __init__(self, step: str, why: str) -> None:
        super().__init__(why)
        self.step = step


class Interrupted(Exception):
    """A signal reached the gate (L6, L11)."""


class _Abort(Exception):
    """A FAIL that ends the window early; the restore still runs."""


# --- seams: where the gate looks, from the machine or from a test's sandbox ------------------------------------------

@dataclass
class Timeouts:
    run_lock: float = 7200.0  # L12: the run-heavy default
    restore_lock: float = 300.0  # L12a
    armed: float = 10.0  # L25
    verify_stop: float = 30.0  # L2
    health: float = 60.0  # L6
    restore_result: float = 180.0  # L25: 90 s action (E19), 60 s health, 30 s margin
    service_action: float = 120.0  # one service command; the binary bounds its own action at 90 s (E19)
    child_grace: float = 5.0
    poll: float = 0.25


# L25: the gate's wait for the result begins at its tell, before the restorer's act and its restore_result bound do,
# so the gate waits that bound plus this margin and reports the restorer's true result.
RESULT_MARGIN = 5.0


@dataclass
class Seams:
    platform: str
    home: Path
    environ: dict[str, str]
    repo: Path
    state_dir: Path
    tmp_root: Path | None
    python: str
    ide_port_default: int = DEFAULT_IDE_PORT
    llm_port_default: int = DEFAULT_LLM_PORT
    harness_ports: tuple[int, int] = HARNESS_PORTS
    task_xml: Path | None = None
    timeouts: Timeouts = field(default_factory=Timeouts)
    seams_file: Path | None = None
    sandbox: Path | None = None

    def child_args(self) -> list[str]:
        return ["--seams", str(self.seams_file)] if self.seams_file else []

    def inside(self, path: Path) -> bool:
        return self.sandbox is None or _within(path, self.sandbox)


def _within(path: Path | str, root: Path | str) -> bool:
    return Path(os.path.abspath(path)).is_relative_to(Path(os.path.abspath(root)))


def resolves_into(path: Path | str, root: Path | str) -> bool:
    """L1: True when `path`, its links resolved, lies in `root`, judged by file identity: the resolved path or one of
    its parents is the same directory as `root` (os.path.samefile, on POSIX and Windows alike). A spelling of the
    repository in another case, which a case-insensitive filesystem (macOS's, Windows's) resolves to the same
    directory, is inside it; a string comparison would let it through."""

    resolved = Path(path).resolve()
    if _within(resolved, Path(root).resolve()):
        return True
    for candidate in (resolved, *resolved.parents):
        try:
            if os.path.samefile(candidate, root):
                return True
        except OSError as exc:  # fail closed: an identity that cannot be judged is not an installed binary
            raise GateCannot("service-binary", f"cannot tell whether {path} lies inside the repository {root}: "
                                               f"{exc}") from exc
    return False


def default_state_dir(platform: str, environ: dict[str, str], home: Path) -> Path:
    """L25: the gate's per-user state directory, outside the repository and the live paths."""

    if platform == "win32":
        local = environ.get("LOCALAPPDATA") or str(home / "AppData" / "Local")
        return Path(local) / STATE_DIR_NAME
    if platform == "darwin":
        return home / "Library" / "Application Support" / STATE_DIR_NAME
    state = environ.get("XDG_STATE_HOME")
    base = Path(state) if state and os.path.isabs(state) else home / ".local" / "state"
    return base / STATE_DIR_NAME


def production_seams() -> Seams:
    platform = ci_smokes.platform_key()
    environ = dict(os.environ)
    home = Path.home()
    return Seams(platform=platform, home=home, environ=environ, repo=REPO,
                 state_dir=default_state_dir(platform, environ, home), tmp_root=None, python=sys.executable)


def _real_home() -> Path | None:
    if os.name != "posix":
        return None  # Windows: %TEMP%, where the test sandboxes live, sits under the profile, so no overlap check
    import pwd

    return Path(pwd.getpwuid(os.getuid()).pw_dir)


def load_seams(path: Path) -> Seams:
    """A test's sandbox. Every path must lie inside it, it must be a test sandbox, and no port may be a live one."""

    try:
        data = json.loads(path.read_text(encoding="utf-8"))
        sandbox = Path(data["sandbox"])
        seams = Seams(
            platform=data["platform"], home=Path(data["home"]), environ=dict(os.environ), repo=Path(data["repo"]),
            state_dir=Path(data["state_dir"]), tmp_root=Path(data["tmp_root"]), python=sys.executable,
            ide_port_default=int(data["ide_port_default"]), llm_port_default=int(data["llm_port_default"]),
            harness_ports=tuple(int(p) for p in data["harness_ports"]),  # type: ignore[arg-type]
            task_xml=Path(data["task_xml"]) if data.get("task_xml") else None,
            timeouts=Timeouts(**data.get("timeouts", {})), seams_file=path.resolve(), sandbox=sandbox)
    except (OSError, ValueError, KeyError, TypeError) as exc:
        raise GateCannot("seams", f"cannot read {path}: {exc}") from exc
    if not sandbox.name.startswith(SANDBOX_PREFIX):
        raise GateCannot("seams", f"{sandbox} is not a test sandbox ({SANDBOX_PREFIX}*)")
    real = _real_home()
    if real is not None and (_within(sandbox, real) or _within(real, sandbox)):
        raise GateCannot("seams", f"the sandbox {sandbox} and the real home overlap")
    paths = [seams.home, seams.repo, seams.state_dir, seams.tmp_root, seams.task_xml]
    outside = [str(p) for p in paths if p is not None and not _within(p, sandbox)]
    if outside:
        raise GateCannot("seams", f"outside the sandbox: {outside}")
    ports = [seams.ide_port_default, seams.llm_port_default, *seams.harness_ports]
    if LIVE_PORTS.intersection(ports):
        raise GateCannot("seams", f"a live port in the seams: {sorted(LIVE_PORTS.intersection(ports))}")
    return seams


# --- the live paths (L3, L3a) ----------------------------------------------------------------------------------------

def auth_candidates(platform: str, environ: dict[str, str], home: Path) -> list[Path]:
    """L3a, E20: magictools_auth.json at the root of $XDG_RUNTIME_DIR when set, of the user cache directory, and of
    the temporary directory (internal/ipc/ipc.go:28-39)."""

    roots: list[Path] = []
    if environ.get("XDG_RUNTIME_DIR"):
        roots.append(Path(environ["XDG_RUNTIME_DIR"]))
    if platform == "darwin":
        roots.append(home / "Library" / "Caches")
    elif platform == "win32":
        if environ.get("LOCALAPPDATA"):
            roots.append(Path(environ["LOCALAPPDATA"]))
    else:
        cache = environ.get("XDG_CACHE_HOME")
        roots.append(Path(cache) if cache and os.path.isabs(cache) else home / ".cache")
    if platform == "win32":
        temp = environ.get("TMP") or environ.get("TEMP") or environ.get("USERPROFILE") or environ.get("SystemRoot")
    else:
        temp = environ.get("TMPDIR") or "/tmp"
    if temp:
        roots.append(Path(temp))
    out: list[Path] = []
    for root in roots:
        path = root / ci_smokes.AUTH_FILE
        if all(os.path.normcase(os.path.abspath(path)) != os.path.normcase(os.path.abspath(p)) for p in out):
            out.append(path)
    return out


def compare_manifests(before: dict[str, object], after: dict[str, object]) -> list[str]:
    """L5: every path added, removed or changed (type, size, mtime, link target or SHA-256) under every root."""

    def key(entry: dict[str, object]) -> tuple[object, ...]:
        return (entry.get("type"), entry.get("size"), entry.get("mtime_ns"), entry.get("target"),
                entry.get("sha256"))

    after_roots = {root["path"]: root for root in after["roots"]}  # type: ignore[index, union-attr]
    problems: list[str] = []
    for root in before["roots"]:  # type: ignore[union-attr]
        later = after_roots.get(root["path"], {"entries": []})
        old = {e["path"]: key(e) for e in root["entries"]}
        new = {e["path"]: key(e) for e in later["entries"]}
        for rel in sorted(old.keys() | new.keys()):
            label = root["path"] if rel == "." else f"{root['path']}/{rel}"
            if rel not in old:
                problems.append(f"{label} added")
            elif rel not in new:
                problems.append(f"{label} removed")
            elif old[rel] != new[rel]:
                problems.append(f"{label} changed")
    return problems


# --- the service definition and its ports (L1, L2a, L13) -------------------------------------------------------------

@dataclass
class Definition:
    binary: Path | None
    env: dict[str, str]
    source: str


def parse_plist_definition(data: bytes, source: str) -> Definition:
    plist = plistlib.loads(data)
    program = plist.get("Program") or (plist.get("ProgramArguments") or [None])[0]
    env = {str(k): str(v) for k, v in (plist.get("EnvironmentVariables") or {}).items()}
    return Definition(Path(program) if program else None, env, source)


def parse_unit_definition(text: str, source: str) -> Definition:
    binary, env = None, {}
    for raw in text.splitlines():
        line = raw.strip()
        if line.startswith("ExecStart="):
            words = shlex.split(line[len("ExecStart="):])
            binary = Path(words[0]) if words else None
        elif line.startswith("Environment="):
            for item in shlex.split(line[len("Environment="):]):
                name, _, value = item.partition("=")
                env[name] = value
    return Definition(binary, env, source)


def parse_task_definition(text: str, source: str = "task") -> Definition:
    """The task's Exec action: its Command, and the --service-env pairs of its Arguments (L13)."""

    root = ElementTree.fromstring(re.sub(r"^<\?xml[^>]*\?>", "", text.strip()))
    command = arguments = None
    for element in root.iter():
        tag = element.tag.rsplit("}", 1)[-1]
        if tag == "Command" and command is None:
            command = (element.text or "").strip().strip('"')
        elif tag == "Arguments" and arguments is None:
            arguments = element.text or ""
    words = [w.strip('"') for w in shlex.split(arguments or "", posix=False)]
    env = {}
    for i, word in enumerate(words[:-1]):
        if word == "--service-env":
            name, _, value = words[i + 1].partition("=")
            env[name] = value
    return Definition(Path(command) if command else None, env, source)


def parse_port(value: str) -> int | None:
    """A port from "48080", "localhost:48080" or "127.0.0.1:48080"; None when malformed."""

    text = value.strip().rsplit(":", 1)[-1]
    if not text.isdigit():
        return None
    port = int(text)
    return port if 0 < port < 65536 else None


def config_llm_port(path: Path) -> int | None:
    """configuration.intelligence.llm_port of the live config.yaml, only that key read (L2a); None when absent or 0
    (main.go:573 uses it only when greater than 0). GateCannot when unreadable or malformed."""

    if not path.exists():
        return None
    try:
        raw = ConfigEditor(path).get(("configuration", "intelligence", "llm_port"))
    except SmokeError as exc:
        raise GateCannot("llm-port", f"cannot read the live config.yaml: {exc}") from exc
    except UnicodeDecodeError as exc:
        raise GateCannot("llm-port", f"cannot read the live config.yaml {path}: {exc}") from exc
    if raw is None:
        return None
    value = raw.split(" #", 1)[0].strip().strip("'\"")
    if value == "":
        return None
    if not value.isdigit() or int(value) > 65535:
        raise GateCannot("llm-port", f"the live config.yaml's llm_port {value!r} is not a port")
    return int(value) or None


def resolve_ports(definition_env: dict[str, str], live_config: Path, defaults: tuple[int, int]) -> tuple[int, int]:
    """L2a: the IDE port from the definition's MCP_ENDPOINT_IDE_PORT, else the default; the LLM port from the
    definition's MCP_ENDPOINT_LLM_PORT, else the live config.yaml's llm_port, else the default."""

    ide, llm = defaults
    if definition_env.get("MCP_ENDPOINT_IDE_PORT"):
        ide = parse_port(definition_env["MCP_ENDPOINT_IDE_PORT"]) or 0
        if not ide:
            raise GateCannot("ide-port", f"MCP_ENDPOINT_IDE_PORT {definition_env['MCP_ENDPOINT_IDE_PORT']!r}")
    if definition_env.get("MCP_ENDPOINT_LLM_PORT"):
        llm = parse_port(definition_env["MCP_ENDPOINT_LLM_PORT"]) or 0
        if not llm:
            raise GateCannot("llm-port", f"MCP_ENDPOINT_LLM_PORT {definition_env['MCP_ENDPOINT_LLM_PORT']!r}")
    else:
        llm = config_llm_port(live_config) or llm
    return ide, llm


# --- small mechanisms: locks, ports, health, the service command ----------------------------------------------------

class FileLock:
    """L12, L12a: fcntl.flock on POSIX, msvcrt.locking on Windows, polled until a bound."""

    def __init__(self, path: Path) -> None:
        self.path = path
        self.fd: int | None = None

    def acquire(self, timeout: float, poll: float) -> bool:
        self.path.parent.mkdir(parents=True, exist_ok=True)
        fd = os.open(self.path, os.O_RDWR | os.O_CREAT, 0o600)
        deadline = time.monotonic() + timeout
        while True:
            try:
                if os.name == "nt":
                    import msvcrt

                    msvcrt.locking(fd, msvcrt.LK_NBLCK, 1)
                else:
                    import fcntl

                    fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
                self.fd = fd
                return True
            except OSError:
                if time.monotonic() >= deadline:
                    os.close(fd)
                    return False
                time.sleep(poll)

    def release(self) -> None:
        if self.fd is None:
            return
        try:
            if os.name == "nt":
                import msvcrt

                os.lseek(self.fd, 0, os.SEEK_SET)
                msvcrt.locking(self.fd, msvcrt.LK_UNLCK, 1)
            else:
                import fcntl

                fcntl.flock(self.fd, fcntl.LOCK_UN)
        finally:
            os.close(self.fd)
            self.fd = None


def accepting(ports: list[int]) -> list[int]:
    """The ports on which something accepts a loopback connection, on 127.0.0.1 or ::1."""

    found = []
    for port in ports:
        for host in ("127.0.0.1", "::1"):
            try:
                with socket.create_connection((host, port), timeout=0.3):
                    found.append(port)
                    break
            except OSError:
                continue
    return found


def healthy(port: int, timeout: float = 2.0) -> bool:
    try:
        with _DIRECT.open(f"http://127.0.0.1:{port}/health", timeout=timeout) as reply:
            return reply.status == 200
    except (OSError, urllib.error.URLError):
        return False


def db_held(db: Path) -> bool:
    """L16: Badger's lock, probed without writing (Phase 9 step 6): POSIX, flock(LOCK_SH|LOCK_NB) on the
    directory's descriptor, which a holder of LOCK_EX refuses; Windows, <db>\\LOCK exists only while held."""

    if not db.is_dir():
        return False
    if os.name == "nt":
        return (db / "LOCK").exists()
    import fcntl

    fd = os.open(db, os.O_RDONLY)
    try:
        fcntl.flock(fd, fcntl.LOCK_SH | fcntl.LOCK_NB)
        fcntl.flock(fd, fcntl.LOCK_UN)
        return False
    except OSError:
        return True
    finally:
        os.close(fd)


@dataclass
class Status:
    status: str
    registered: bool
    enabled: str
    manager: str

    @property
    def running(self) -> bool:
        return self.status == "running" or self.manager not in ("", "stopped", "unknown")


def classify(status: Status | None, listening: list[int], platform: str) -> str:
    """L9a, L13a: running, stopped, not-installed, or stopped-but-listening."""

    if status is not None and (status.running or (platform == "win32" and status.enabled == "true")):
        return "running"
    if listening:
        return "stopped-but-listening"
    if status is None or not status.registered:
        return "not-installed"
    return "stopped"


class Service:
    """The installed binary's service commands, run with the caller's own environment (L1, L8, L24)."""

    def __init__(self, binary: Path, seams: Seams) -> None:
        self.binary = binary
        self.seams = seams

    def run(self, *args: str, timeout: float | None = None) -> subprocess.CompletedProcess[str]:
        try:
            return subprocess.run([str(self.binary), "service", *args], env=self.seams.environ,
                                  stdin=subprocess.DEVNULL, capture_output=True, text=True, check=False,
                                  timeout=self.seams.timeouts.service_action if timeout is None else timeout)
        except subprocess.TimeoutExpired as exc:
            return subprocess.CompletedProcess(exc.cmd, 124, "", f"timed out after {exc.timeout:g}s")
        except OSError as exc:
            return subprocess.CompletedProcess([str(self.binary)], 127, "", str(exc))

    def status(self, timeout: float | None = None) -> Status | None:
        result = self.run("status", "--json", timeout=timeout)
        text = result.stdout
        start = text.find("{")
        try:
            data = json.loads(text[start:]) if start >= 0 else None
        except ValueError:
            data = None
        if not isinstance(data, dict):
            return None
        return Status(str(data.get("status", "")), bool(data.get("registration")), str(data.get("enabled", "")),
                      str(data.get("manager_process", "")))


def utc_now() -> str:
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def read_json(path: Path) -> dict | None:
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return None
    return data if isinstance(data, dict) else None


def write_json(path: Path, data: dict) -> None:
    tmp = path.with_name(f".{path.name}.{os.getpid()}.tmp")
    tmp.write_text(json.dumps(data, indent=1, sort_keys=True) + "\n", encoding="utf-8")
    os.replace(tmp, path)


def last_result(state_dir: Path) -> dict | None:
    results = sorted(state_dir.glob("result-*.json"), key=lambda p: p.stat().st_mtime_ns)
    return read_json(results[-1]) if results else None


# --- the restore: shared by the armed restorer and --recover (L6, L10a, L10b, L12a, L25) -----------------------------

def act(marker: dict, seams: Seams, out: TextIO) -> dict:
    """L10b's running check, then one `service start` and one verification. Writes result-<run>.json; removes the
    marker on restored or already-running only. The caller holds the restore lock. Every service command and health
    probe is bounded by what remains of L25's overall bound (restore_result), so the act cannot outlive it."""

    service = Service(Path(marker["binary"]), seams)
    ide = int(marker["ide_port"])
    t = seams.timeouts
    overall = time.monotonic() + t.restore_result

    def bound(cap: float) -> float:
        return max(min(cap, overall - time.monotonic()), 0.01)

    status = service.status(timeout=bound(t.service_action))
    result = {"run": marker["run"], "time": utc_now(), "why": ""}
    if status is not None and (status.running or (seams.platform == "win32" and status.enabled == "true")):
        result["outcome"] = "already-running"
        result["why"] = "the service was running at act time"
    else:
        started = service.run("start", timeout=bound(t.service_action))
        if started.returncode != 0:
            result["outcome"] = "failed"
            result["why"] = f"service start exited {started.returncode}: {(started.stdout + started.stderr)[-400:]}"
        else:
            deadline = min(time.monotonic() + t.health, overall)
            verified = False
            while time.monotonic() < deadline:
                now = service.status(timeout=bound(t.service_action))
                if now is not None and now.running and healthy(ide, timeout=bound(2.0)):
                    verified = True
                    break
                time.sleep(min(t.poll, bound(t.poll)))
            result["outcome"] = "restored" if verified else "failed"
            if not verified:
                result["why"] = (f"service status running and /health on {ide} not both seen within {t.health:g}s "
                                 f"(the act's bound {t.restore_result:g}s)")
    if result["outcome"] == "failed":
        result["owner_command"] = OWNER_COMMAND
    write_json(seams.state_dir / f"result-{marker['run']}.json", result)
    if result["outcome"] in ("restored", "already-running"):
        (seams.state_dir / MARKER).unlink(missing_ok=True)
    print(f"restore {marker['run']}: {result['outcome']} {result['why']}".rstrip(), file=out, flush=True)
    return result


def restore_main(run_id: str, seams: Seams) -> int:
    """`--restore <run id>`: the detached restorer (L25). It holds the restore lock for its whole life, writes
    `armed <run id>`, then acts on a line from the gate or on end of file."""

    for name in ("SIGINT", "SIGHUP"):
        if hasattr(signal, name):
            signal.signal(getattr(signal, name), signal.SIG_IGN)
    lock = FileLock(seams.state_dir / RESTORE_LOCK)
    if not lock.acquire(seams.timeouts.restore_lock, seams.timeouts.poll):
        print(f"FAIL restorer: the restore lock is held after {seams.timeouts.restore_lock:g}s", flush=True)
        return 2
    try:
        marker = read_json(seams.state_dir / MARKER)
        if marker is None or marker.get("run") != run_id:
            print(f"FAIL restorer: the marker is not run {run_id}'s: {marker}", flush=True)
            return 2
        print(f"armed {run_id} pid {os.getpid()} {time.time_ns()}", flush=True)
        sys.stdin.buffer.readline()  # a line from the gate, or end of file when the gate is gone (L11a)
        act(marker, seams, sys.stdout)
        return 0
    finally:
        lock.release()


def spawn_intermediate_main(run_id: str, seams: Seams) -> int:
    """`--spawn-restorer <run id>` (Windows): start the restorer detached and broken away from any job, with this
    process's stdin and stdout, and exit at once, so taskkill /T's tree walk from the gate cannot reach it (L25)."""

    try:
        subprocess.Popen([seams.python, str(GATE_SCRIPT), "--restore", run_id, *seams.child_args()],
                         stdin=0, stdout=1, stderr=subprocess.STDOUT, env=seams.environ,
                         creationflags=RESTORER_FLAGS, close_fds=True, cwd=str(seams.state_dir))
    except OSError as exc:
        print(f"FAIL restorer-spawn: {exc}", flush=True)
        return 2
    return 0


def recover_main(seams: Seams, out: TextIO) -> int:
    """`--recover` (the owner): the restore in the foreground, under the restore lock (L10b, L12a)."""

    lock = FileLock(seams.state_dir / RESTORE_LOCK)
    if not lock.acquire(seams.timeouts.restore_lock, seams.timeouts.poll):
        print(f"FAIL recover: the restore lock is held after {seams.timeouts.restore_lock:g}s", file=out, flush=True)
        return 2
    try:
        marker = read_json(seams.state_dir / MARKER)
        if marker is None:
            earlier = last_result(seams.state_dir)
            print(f"note restore: already done ({earlier.get('outcome') if earlier else 'no result'})", file=out,
                  flush=True)
            return 0
        if seams.sandbox is not None and not seams.inside(Path(marker.get("binary", ""))):
            print("FAIL recover: the marker's binary is outside the sandbox", file=out, flush=True)
            return 2
        result = act(marker, seams, out)
    finally:
        lock.release()
    return report_result(result, seams, out)


def emit(out: TextIO, line: str) -> bool:
    """One output line; False, never an exception, when the output is gone (a closed pipe's BrokenPipeError or another
    OSError, a closed stream's ValueError), so a lost reader skips neither the restore nor the exit mapping."""
    try:
        print(line, file=out, flush=True)
        return True
    except (OSError, ValueError):
        return False


def report_result(result: dict, seams: Seams, out: TextIO, say: Callable[[str], object] | None = None) -> int:
    """The restorer's result as a line, and its exit code; the code comes from the result, never from the printing."""
    say = say or (lambda line: emit(out, line))
    path = seams.state_dir / f"result-{result['run']}.json"
    if result["outcome"] == "restored":
        say("ok service-restored")
        return 0
    if result["outcome"] == "already-running":
        say("note service: already running")
        return 0
    say(f"FAIL service-restore: {result['why']}; result {path}; the owner: {OWNER_COMMAND}")
    return 3


def clear_marker_main(seams: Seams, out: TextIO) -> int:
    """`--clear-marker` (the owner): remove the marker and leave the service as it is (L10b)."""

    lock = FileLock(seams.state_dir / RESTORE_LOCK)
    if not lock.acquire(seams.timeouts.restore_lock, seams.timeouts.poll):
        print("FAIL clear-marker: the restore lock is held", file=out, flush=True)
        return 2
    try:
        marker = seams.state_dir / MARKER
        if marker.exists():
            marker.unlink()
            print(f"ok clear-marker: removed {marker}; the service is left as it is", file=out, flush=True)
        else:
            print("note clear-marker: no marker", file=out, flush=True)
        return 0
    finally:
        lock.release()


# --- the gate ----------------------------------------------------------------------------------------------------------

@dataclass
class Restorer:
    run_id: str
    proc: object
    stdin: object | None
    log: Path

    def tell(self) -> None:
        """Tell the restorer to act now (a line, then end of file); safe to call more than once."""
        stdin, self.stdin = self.stdin, None
        if stdin is None:
            return
        try:
            stdin.write(b"act\n")  # type: ignore[attr-defined]
            stdin.flush()  # type: ignore[attr-defined]
        except (OSError, ValueError):
            pass
        try:
            stdin.close()  # type: ignore[attr-defined]
        except (OSError, ValueError):
            pass


class Gate:
    def __init__(self, seams: Seams, args: argparse.Namespace, out: TextIO, *, popen=None, mechanism: str | None = None,
                 install_signals: bool = False) -> None:
        self.seams = seams
        self.args = args
        self.out = out
        self.popen = popen or subprocess.Popen
        self.mechanism = mechanism or ("win32" if os.name == "nt" else "posix")
        self.install_signals = install_signals
        self.children: list[subprocess.Popen[str]] = []
        self.restorer: Restorer | None = None
        self.interrupted: str | None = None
        self.raising = False  # set only where a signal may raise Interrupted; elsewhere it is recorded, then checked
        self.deferring = False  # set once the window's restore and cleanup begin: a signal no longer raises
        self.deferred: str | None = None
        self.stop_sent = False  # set just before `service stop`: an interrupt before it stopped nothing
        self.output_lost = False  # a line could not be written: the run is not green, whatever else passed
        self.work: Path | None = None
        self.harness_lines: list[str] = []
        self.plant_data: dict | None = None
        self.live_roots = ci_smokes.real_default_paths(seams.platform, seams.environ, seams.home)
        self.auth = auth_candidates(seams.platform, seams.environ, seams.home)

    def say(self, line: str) -> None:
        """A line of output that never raises (L10a): a lost reader is recorded, and the exit mapping makes it 1."""
        if not emit(self.out, line):
            self.output_lost = True

    # preflight: nothing here touches the service

    def head(self) -> None:
        """G4: HEAD and whether the tree is clean, first; exit 2 when HEAD cannot be read."""
        env = dict(self.seams.environ, GIT_CEILING_DIRECTORIES=str(self.seams.repo.resolve().parent))
        base = ["git", "-C", str(self.seams.repo)]
        try:
            head = subprocess.run([*base, "rev-parse", "HEAD"], env=env, capture_output=True, text=True, timeout=60,
                                  check=False)
            status = subprocess.run([*base, "status", "--porcelain"], env=env, capture_output=True, text=True,
                                    timeout=60, check=False)
        except (OSError, subprocess.TimeoutExpired) as exc:
            raise GateCannot("gate", f"cannot read HEAD: {exc}") from exc
        if head.returncode != 0 or status.returncode != 0:
            raise GateCannot("gate", f"cannot read HEAD in {self.seams.repo}: {(head.stderr + status.stderr).strip()}")
        state = "clean" if status.stdout.strip() == "" else "dirty"
        self.say(f"note gate: HEAD {head.stdout.strip()} tree {state}")

    def preflight(self) -> tuple[Path | None, tuple[int, int]]:
        s = self.seams
        refused = [e for e in self.args.live_endpoint if not ci_smokes.loopback_endpoint(e)]
        if refused:
            raise GateCannot("live-endpoint", f"loopback http only (http://127.0.0.1:<port>): {refused}")
        if s.platform == "linux":
            runtime = s.environ.get("XDG_RUNTIME_DIR")
            if not runtime or not Path(runtime).is_dir():
                raise GateCannot("xdg-runtime", f"XDG_RUNTIME_DIR {runtime!r} is not an existing directory; "
                                                "systemctl --user and the live auth file need it (L24)")
        forbidden = [s.repo, *self.live_roots, *self.auth]
        clash = [str(p) for p in forbidden if _within(s.state_dir, p)]
        if clash:
            raise GateCannot("state-dir", f"the state directory {s.state_dir} is under {clash}")
        if s.sandbox is not None:
            outside = [str(p) for p in [*self.live_roots, *self.auth] if not s.inside(p)]
            if outside:
                raise GateCannot("seams", f"live paths outside the sandbox: {outside}")
        if self.args.plants is not None:
            self.plant_data = self.check_plants(self.args.plants)
        definition = self.definition()
        # absolute before anything is checked or written: the marker records it, and the restorer runs from the state
        # directory, where a relative path names nothing (L25)
        if self.args.service_binary is not None:
            self.args.service_binary = Path(os.path.abspath(self.args.service_binary))
        binary = self.args.service_binary or (definition.binary if definition else None)
        if binary is not None:
            binary = Path(os.path.abspath(binary))
        if self.args.service_binary is not None and not self.args.service_binary.is_file():
            raise GateCannot("service-binary", f"{self.args.service_binary} is not a file")
        if self.args.service_binary is not None and resolves_into(self.args.service_binary, s.repo):
            raise GateCannot("service-binary", f"{self.args.service_binary} resolves inside the repository "
                                               f"{s.repo}; L1 takes the installed binary, never one of the tree")
        if definition is not None and binary is None:
            raise GateCannot("service-binary", f"{definition.source} names no binary; pass --service-binary")
        if binary is not None and not s.inside(binary):
            raise GateCannot("seams", f"the service binary {binary} is outside the sandbox")
        ports = resolve_ports(definition.env if definition else {}, self.live_roots[0] / "config.yaml",
                              (s.ide_port_default, s.llm_port_default))
        if s.sandbox is not None and LIVE_PORTS.intersection(ports):
            raise GateCannot("seams", f"a live port: {ports}")
        s.state_dir.mkdir(parents=True, exist_ok=True)
        if os.name == "posix":
            s.state_dir.chmod(0o700)
        return binary, ports

    def definition(self) -> Definition | None:
        """L1: the service definition, read without writing (the plist, the unit, the task's XML)."""
        s = self.seams
        try:
            if s.platform == "darwin":
                path = s.home / "Library" / "LaunchAgents" / f"{LAUNCHD_LABEL}.plist"
                return parse_plist_definition(path.read_bytes(), str(path)) if path.is_file() else None
            if s.platform == "linux":
                path = s.home / ".config" / "systemd" / "user" / SYSTEMD_UNIT
                return parse_unit_definition(path.read_text(encoding="utf-8"), str(path)) if path.is_file() else None
            if s.task_xml is not None:
                text = s.task_xml.read_text(encoding="utf-8") if s.task_xml.is_file() else None
            else:
                query = subprocess.run(["schtasks", "/query", "/tn", TASK_NAME, "/xml", "ONE"], env=s.environ,
                                       capture_output=True, text=True, check=False, timeout=60)
                text = query.stdout if query.returncode == 0 else None
            return parse_task_definition(text, TASK_NAME) if text else None
        except (OSError, ValueError, ElementTree.ParseError, plistlib.InvalidFileException) as exc:
            raise GateCannot("service-definition", f"cannot read the service definition: {exc}") from exc

    def check_plants(self, path: Path) -> dict:
        """P1d: every command carries {live_snapshot} and no placeholder other than {python}, {repo} and it."""
        try:
            data = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, ValueError) as exc:
            raise GateCannot("plants", f"cannot read {path}: {exc}") from exc
        cases = data.get("cases") if isinstance(data, dict) else None
        if not isinstance(cases, list) or not cases:
            raise GateCannot("plants", f"{path} has no list of cases")
        for case in cases:
            if not isinstance(case, dict):
                raise GateCannot("plants", f"{case!r}: a case is not an object")
            name, test, command = case.get("name"), case.get("test"), case.get("command")
            for key, value in (("name", name), ("test", test)):
                if not isinstance(value, str) or not value:
                    raise GateCannot("plants", f"{name!r}: `{key}` is {value!r}, not a non-empty string (P1d)")
            if not isinstance(command, list) or not all(isinstance(a, str) for a in command):
                raise GateCannot("plants", f"{name}: no command; the gate runs smoke plants only")
            if "{live_snapshot}" not in command:
                raise GateCannot("plants", f"{name}: the command lacks {{live_snapshot}} (P1d)")
            unknown = sorted({m for a in command for m in PLACEHOLDER.findall(a)} - KNOWN_PLACEHOLDERS)
            if unknown:
                raise GateCannot("plants", f"{name}: unknown placeholders {unknown} (P1d)")
        return data

    # the run

    def run(self) -> int:
        self.handlers()  # first: a signal before the stop is the gate's (exit 2), never a KeyboardInterrupt (L25, L11)
        self.raising = True  # head, preflight, the run-lock wait and the status call: nothing is stopped yet
        try:
            self.head()
            binary, ports = self.preflight()
            run_lock = FileLock(self.seams.state_dir / RUN_LOCK)
            if not run_lock.acquire(self.seams.timeouts.run_lock, self.seams.timeouts.poll):
                raise GateCannot("run-lock", f"another gate held {run_lock.path} for {self.seams.timeouts.run_lock:g}s")
            try:
                return self.locked(binary, ports)
            finally:
                run_lock.release()
        except GateCannot as exc:
            self.say(f"FAIL {exc.step}: {exc}")
            self.say("note gate: exit 2; the service was not touched")
            return 2
        except Interrupted as exc:
            self.raising = False
            self.deferring = True
            self.say(f"FAIL interrupted: {exc} before the stop; nothing stopped")
            self.say("note gate: exit 2; interrupted before the stop; the service was not touched")
            return 2

    def locked(self, binary: Path | None, ports: tuple[int, int]) -> int:
        s = self.seams
        restore_lock = FileLock(s.state_dir / RESTORE_LOCK)
        if not restore_lock.acquire(s.timeouts.restore_lock, s.timeouts.poll):
            raise GateCannot("restore-lock", f"a restore held {restore_lock.path} for {s.timeouts.restore_lock:g}s")
        try:
            marker = s.state_dir / MARKER
            if marker.exists():
                earlier = last_result(s.state_dir)
                raise GateCannot("stale-marker", f"{marker}; last result: {json.dumps(earlier) if earlier else 'none'}")
        finally:
            restore_lock.release()
        service = Service(binary, s) if binary is not None else None
        status = service.status() if service is not None else None
        if service is not None and status is None:
            raise GateCannot("service-state", f"cannot read `{binary} service status --json`")
        found = classify(status, accepting(list(ports)), s.platform)
        if found == "stopped-but-listening":
            listening = accepting(list(ports))
            raise GateCannot("service-state", f"{listening} listens but the service reports stopped")
        if found == "running":
            self.say(f"note service: found running; IDE port {ports[0]}, LLM port {ports[1]}")
        elif found == "stopped":
            self.say("note service: found stopped; left stopped")
        else:
            self.say("note service: not installed")
        self.raising = False  # from here arm and the window set it where a signal may raise; elsewhere it is recorded
        return self.window(service if found == "running" else None, ports)

    def arm(self, service: Service, ports: tuple[int, int]) -> Restorer:
        """L25: the marker, then the detached restorer; without its armed line in time, exit 2, nothing stopped. A
        signal from the handlers' installation to the armed line is exit 2 with nothing stopped as well (disarm)."""
        s = self.seams
        run_id = f"{datetime.now(timezone.utc).strftime('%Y%m%dT%H%M%SZ')}-{os.getpid()}-{uuid.uuid4().hex[:6]}"
        marker = s.state_dir / MARKER
        log = s.state_dir / f"restore-{run_id}.log"
        restorer: Restorer | None = None
        try:
            self.raising = True
            if self.interrupted is not None:  # it landed after the handlers' installation, where it was recorded
                raise Interrupted(self.interrupted)
            write_json(marker, {"run": run_id, "stop_time": utc_now(), "found": "running",
                                "binary": str(service.binary), "ide_port": ports[0], "llm_port": ports[1],
                                "platform": s.platform})
            try:
                restorer = self.spawn(run_id, log)
            except (OSError, subprocess.SubprocessError) as exc:  # a refused breakaway, or the intermediate hung
                marker.unlink(missing_ok=True)
                raise GateCannot("restorer", f"the restorer could not be spawned: {exc}") from exc
            deadline = time.monotonic() + s.timeouts.armed
            needle = f"armed {run_id}"
            while time.monotonic() < deadline:
                text = log.read_text(encoding="utf-8", errors="replace") if log.is_file() else ""
                if needle in text:
                    self.restorer = restorer  # from here a signal tells it (on_signal), so it is set first
                    self.raising = False
                    self.say(f"ok restorer-armed: run {run_id}; log {log}")
                    return restorer
                time.sleep(s.timeouts.poll)
            restorer.stdin = None
            with_kill = getattr(restorer.proc, "kill", None)
            if callable(with_kill) and getattr(restorer.proc, "poll", lambda: 0)() is None:
                with_kill()
            marker.unlink(missing_ok=True)
            tail = log.read_text(encoding="utf-8", errors="replace")[-300:] if log.is_file() else ""
            raise GateCannot("restorer", f"no `{needle}` within {s.timeouts.armed:g}s: {tail!r}")
        except Interrupted as exc:
            self.raising = False
            raise GateCannot("interrupted", f"{exc} before the stop; nothing stopped; "
                                            f"{self.disarm(restorer, marker, run_id)}") from None

    def disarm(self, restorer: Restorer | None, marker: Path, run_id: str) -> str:
        """L25, L11: a signal before the stop. No restorer spawned: the marker is removed. One spawned: it is told and
        acts (L10b finds the service running: already-running, and it removes the marker); the gate waits for its
        result within the armed bound, its act's bound and the margin. Returns what happened, for the FAIL line."""
        s = self.seams
        self.deferring = True  # a further signal is recorded, never raised
        if restorer is None:
            marker.unlink(missing_ok=True)
            return "no restorer was spawned; the marker removed"
        restorer.tell()
        path = s.state_dir / f"result-{run_id}.json"

        def exited() -> bool:  # the Windows intermediate exits at once, so only POSIX's direct child says anything
            poll = getattr(restorer.proc, "poll", None)
            return self.mechanism != "win32" and callable(poll) and poll() is not None

        deadline = time.monotonic() + s.timeouts.armed + s.timeouts.restore_result + RESULT_MARGIN
        result = read_json(path)
        while result is None and time.monotonic() < deadline and not exited():
            time.sleep(s.timeouts.poll)
            result = read_json(path)
        result = result or read_json(path)
        if result is not None:
            left = "; the marker is left" if marker.exists() else ""
            return f"the restorer was told and acted: {result.get('outcome')} {result.get('why', '')}".rstrip() + left
        if exited():
            marker.unlink(missing_ok=True)  # nothing was stopped, and its restorer is gone: the marker means nothing
            return "the restorer exited without a result; the marker removed"
        return (f"the restorer was told but wrote no result within its bounds; the marker {marker} is left: "
                f"{OWNER_COMMAND}")

    def spawn(self, run_id: str, log: Path) -> Restorer:
        s = self.seams
        out = log.open("ab")
        try:
            if self.mechanism == "win32":
                proc = self.popen([s.python, str(GATE_SCRIPT), "--spawn-restorer", run_id, *s.child_args()],
                                  stdin=subprocess.PIPE, stdout=out, stderr=subprocess.STDOUT, env=s.environ,
                                  creationflags=RESTORER_FLAGS, cwd=str(s.state_dir))
                try:
                    code = proc.wait(timeout=s.timeouts.armed)
                except subprocess.TimeoutExpired:
                    try:
                        proc.kill()
                    except OSError:
                        pass
                    raise
                if code != 0:
                    raise OSError(f"the intermediate exited {code}")
            else:
                proc = self.popen([s.python, str(GATE_SCRIPT), "--restore", run_id, *s.child_args()],
                                  stdin=subprocess.PIPE, stdout=out, stderr=subprocess.STDOUT, env=s.environ,
                                  start_new_session=True, close_fds=True, cwd=str(s.state_dir))
        finally:
            out.close()
        return Restorer(run_id, proc, proc.stdin, log)

    def on_signal(self, signum: int, frame: object) -> None:
        if self.restorer is not None:
            self.restorer.tell()
        if self.interrupted is None:
            self.interrupted = signal.Signals(signum).name
            if self.deferring:  # the restore and the cleanup run to the end; the exit mapping reports it
                self.deferred = self.interrupted
                return
            if self.raising:  # elsewhere it is only recorded; arm and the window check it on entry
                raise Interrupted(self.interrupted)

    def handlers(self) -> None:
        if not self.install_signals:
            return
        names = ("SIGINT", "SIGBREAK") if os.name == "nt" else ("SIGINT", "SIGTERM", "SIGHUP")
        for name in names:
            if hasattr(signal, name):
                signal.signal(getattr(signal, name), self.on_signal)

    def window(self, service: Service | None, ports: tuple[int, int]) -> int:
        s = self.seams
        self.handlers()  # before arming (L25, L11): a signal before the stop is the gate's, never KeyboardInterrupt
        if service is not None:
            self.arm(service, ports)  # sets self.restorer once armed
        failed = False
        restored = True
        clean = True
        try:
            try:
                self.raising = True
                if self.interrupted is not None:  # it landed between arm and here, where it was only recorded
                    raise Interrupted(self.interrupted)
                self.work = Path(tempfile.mkdtemp(prefix="magictools-gate-",
                                                  dir=str(s.tmp_root) if s.tmp_root else None))
                self.say(f"note gate: work {self.work}; state {s.state_dir}")
                failed = self.steps(service, ports)
                self.deferring = True
            except _Abort:
                self.deferring = True
                failed = True
            except Interrupted as exc:
                self.deferring = True
                self.say(f"FAIL interrupted: {exc}")
                failed = True
            except Exception as exc:  # noqa: BLE001 - L10a: whatever failed, the restore and the exit mapping run
                self.deferring = True
                self.say(f"FAIL gate: {type(exc).__name__}: {exc}")
                failed = True
        except Interrupted as exc:  # the first signal landed while a handler above ran
            self.deferring = True
            self.say(f"FAIL interrupted: {exc}")
            failed = True
        finally:
            self.deferring = True
            children = self.guarded("stop-children", self.stop_children)
            if self.restorer is not None:
                restored = self.guarded("service-restore", self.restore)
            clean = self.guarded("scratch", self.scratch) and children
        if self.deferred is not None:
            self.say(f"FAIL interrupted: {self.deferred} during the restore and cleanup, which ran to the end")
        if not restored:
            self.say("note gate: exit 3; the service is not restored")
            return 3
        if self.interrupted is not None and self.restorer is not None and not self.stop_sent:
            self.say("note gate: exit 2; interrupted before the stop; the service was not stopped")
            return 2
        if self.interrupted is not None or failed or not clean or self.output_lost:
            return 1
        return 0

    def guarded(self, step: str, action: Callable[[], bool]) -> bool:
        """One step of the window's finally: its failure is a FAIL line and False, never a skip of the next step."""
        try:
            return bool(action())
        except Exception as exc:  # noqa: BLE001 - L10a: the restore and the exit mapping always run
            self.say(f"FAIL {step}: {type(exc).__name__}: {exc}")
            return False

    def steps(self, service: Service | None, ports: tuple[int, int]) -> bool:
        """The stop window's work, from the stop to the evidence; True when anything failed."""
        s = self.seams
        assert self.work is not None
        if service is not None:
            self.stop_sent = True  # before the call: an interrupt inside it may already have stopped the service
            service.run("stop")
            self.verify_stopped(service, ports)
        if db_held(self.live_roots[0] / "db"):
            self.say(f"FAIL db-held: {self.live_roots[0] / 'db'} is locked by another process; no case run")
            raise _Abort
        busy = accepting(list(s.harness_ports))
        if busy:
            self.say(f"FAIL ports-in-use: {busy}; no case run")
            raise _Abort
        manifest = ci_smokes.snapshot_manifest([*self.live_roots, *self.auth], hashes=True)
        manifest_path = self.work / "live-snapshot.json"
        ci_smokes.write_manifest(manifest, manifest_path)
        entries = sum(len(root["entries"]) for root in manifest["roots"])
        self.say(f"ok snapshot: {entries} entries under {len(manifest['roots'])} roots")
        code = self.plants(manifest_path) if self.plant_data is not None else self.smokes(manifest_path)
        failed = code != 0
        failed = not self.recheck(service, ports) or failed
        failed = not self.rehash(manifest) or failed
        if self.args.keep:
            self.evidence()
        return failed

    def verify_stopped(self, service: Service, ports: tuple[int, int]) -> None:
        """L2: status not running and nothing accepting on the IDE and LLM ports, within the bound."""
        deadline = time.monotonic() + self.seams.timeouts.verify_stop
        while True:
            status = service.status()
            listening = accepting(list(ports))
            if status is not None and not status.running and not listening:
                self.say("ok service-stopped")
                return
            if time.monotonic() >= deadline:
                state = status.status if status else "unreadable"
                self.say(f"FAIL stop-not-verified: status {state}; accepting {listening} after "
                         f"{self.seams.timeouts.verify_stop:g}s; no case run")
                raise _Abort
            time.sleep(self.seams.timeouts.poll)

    def harness_env(self) -> dict[str, str]:
        work = str(self.work)
        return dict(self.seams.environ, TMPDIR=work, TMP=work, TEMP=work)

    def stream(self, argv: list[str], cwd: Path) -> tuple[int, list[str]]:
        proc = subprocess.Popen(argv, cwd=str(cwd), env=self.harness_env(), stdin=subprocess.DEVNULL,
                                stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, errors="replace")
        self.children.append(proc)
        lines: list[str] = []

        def read() -> None:
            assert proc.stdout is not None
            for line in proc.stdout:
                lines.append(line.rstrip("\n"))
                self.say(lines[-1])

        # A reader thread, so a grandchild that keeps the pipe open (a serve left running) cannot hang the gate:
        # once the child exits, the reader gets a bounded grace and the gate goes on (L15 then finds the listener).
        reader = threading.Thread(target=read, daemon=True)
        reader.start()
        code = proc.wait()
        reader.join(timeout=self.seams.timeouts.child_grace)
        if reader.is_alive():
            self.say(f"note gate: {Path(argv[1]).name} exited {code} but a process it left holds its output open")
        return code, list(lines)

    def harness_argv(self, manifest: Path) -> list[str]:
        return [self.seams.python, str(self.seams.repo / "scripts" / "magictools_smoke" / "ci_smokes.py"), "--build",
                "--live-snapshot", str(manifest)]

    def smokes(self, manifest: Path) -> int:
        argv = self.harness_argv(manifest)
        if self.args.keep:
            argv.append("--keep")
        for endpoint in self.args.live_endpoint:
            argv += ["--live-endpoint", endpoint]
        code, self.harness_lines = self.stream(argv, self.seams.repo)
        skips = [line.split(": ", 1)[1] for line in self.harness_lines if line.startswith("skip live-") and ": " in line]
        if skips:
            self.say(f"note live: skipped: {skips[0]}")
        self.say("ok smokes" if code == 0 else f"FAIL smokes: the harness exited {code}")
        return code

    def plants(self, manifest: Path) -> int:
        """P1b to P1d: the unplanted baseline, then plant.py over a rendered copy of the plants whose case was green."""
        assert self.plant_data is not None and self.work is not None
        cases = self.plant_data["cases"]
        tests = list(dict.fromkeys(case["test"] for case in cases))
        argv = self.harness_argv(manifest)
        for test in tests:
            argv += ["--only", test]
        _, lines = self.stream(argv, self.seams.repo)
        outcome: dict[str, str] = {}
        for line in lines:
            parts = line.split()
            if len(parts) >= 2 and parts[0] in ("ok", "FAIL", "blocked", "skip"):
                outcome.setdefault(parts[1].rstrip(":"), line)
        judged, not_judged = [], []
        for case in cases:
            line = outcome.get(case["test"])
            if line == f"ok {case['test']}":
                judged.append(case)
            else:
                not_judged.append(case["name"])
                self.say(f"not-judged {case['name']}: {case['test']} not green without the plant: {line or 'no line'}")
        caught: set[str] = set()
        if judged:
            rendered = dict(self.plant_data)
            rendered["cases"] = [dict(case, command=[str(manifest) if a == "{live_snapshot}" else a
                                                     for a in case["command"]]) for case in judged]
            path = self.work / "plants-rendered.json"
            path.write_text(json.dumps(rendered, indent=1) + "\n", encoding="utf-8")
            scratch = self.work / "plant-scratch"
            scratch.mkdir()
            _, plant_lines = self.stream([self.seams.python, str(self.seams.repo / "scripts" / "plant.py"), str(path),
                                          "--repo", str(self.seams.repo), "--scratch", str(scratch)], self.seams.repo)
            for line in plant_lines:
                if line.startswith("CAUGHT "):
                    caught.add(line[len("CAUGHT "):].split(":", 1)[0])
        missed = [case["name"] for case in judged if case["name"] not in caught]
        summary = f"{len(caught)} of {len(judged)} judged plants caught; {len(not_judged)} not judged"
        if missed or not_judged or not judged:
            self.say(f"FAIL plants: {summary}" + (f"; not caught {missed}" if missed else ""))
            return 1
        self.say(f"ok plants: {summary}")
        return 0

    def recheck(self, service: Service | None, ports: tuple[int, int]) -> bool:
        """L5, L14: the service must still be stopped and its ports closed after the run."""
        status = service.status() if service is not None else None
        listening = accepting(list(ports))
        if (status is not None and status.running) or listening:
            self.say(f"FAIL service-came-back: status {status.status if status else 'n/a'}; accepting {listening}")
            return False
        self.say("ok service-still-stopped")
        return True

    def rehash(self, manifest: dict[str, object]) -> bool:
        """L5: a full re-hash against L3's manifest; the gate restores no file."""
        after = ci_smokes.snapshot_manifest([*self.live_roots, *self.auth], hashes=True)
        problems = compare_manifests(manifest, after)
        if problems:
            more = f"; and {len(problems) - 30} more" if len(problems) > 30 else ""
            self.say("FAIL live-state: " + "; ".join(problems[:30]) + more)
            return False
        self.say("ok live-state")
        return True

    def evidence(self) -> None:
        """L15a: for each case that printed FAIL or blocked, its kept evidence: the diff of each configuration file
        against its rendered fixture, and the cleaned transcript's last 200 lines. Nothing else is read."""
        kept = None
        for line in self.harness_lines:
            if line.startswith("note harness: case directories kept in "):
                kept = Path(line[len("note harness: case directories kept in "):].strip())
        if kept is None or not kept.is_dir():
            return
        names = []
        for line in self.harness_lines:
            parts = line.split()
            if len(parts) >= 2 and parts[0] in ("FAIL", "blocked"):
                name = parts[1].rstrip(":")
                if name not in names and (kept / name).is_dir():
                    names.append(name)
        for name in names:
            case = kept / name
            evidence = case / ci_smokes.EVIDENCE_DIR
            self.say(f"begin evidence {name}")
            for fixture in ci_smokes.FIXTURE_FILES:
                rendered = evidence / f"{ci_smokes.EVIDENCE_RENDERED}{fixture}"
                installed = case / "config" / fixture
                if not rendered.is_file() or not installed.is_file():
                    self.say(f"note evidence {name}: {fixture}: not kept")
                    continue
                diff = unified_diff(rendered, installed, before_name=f"rendered/{fixture}",
                                    after_name=f"{name}/config/{fixture}")
                self.say(diff.rstrip("\n") if diff else f"note evidence {name}: {fixture}: unchanged")
            transcript = evidence / ci_smokes.EVIDENCE_TRANSCRIPT
            if transcript.is_file():
                lines = transcript.read_text(encoding="utf-8", errors="replace").splitlines()[-EVIDENCE_TAIL:]
                self.say(f"note evidence {name}: the transcript's last {len(lines)} lines")
                for line in lines:
                    self.say(line)
            else:
                self.say(f"note evidence {name}: no transcript kept")
            self.say(f"end evidence {name}")

    def stop_children(self) -> bool:
        """Terminate, then kill, each child still running; False when one outlives both."""
        stopped = True
        for proc in self.children:
            try:
                if proc.poll() is None:
                    proc.terminate()
                    try:
                        proc.wait(timeout=self.seams.timeouts.child_grace)
                    except subprocess.TimeoutExpired:
                        proc.kill()
                        proc.wait(timeout=self.seams.timeouts.child_grace)
            except (OSError, subprocess.SubprocessError) as exc:
                self.say(f"FAIL scratch-leak: child {getattr(proc, 'pid', '?')} did not stop: "
                         f"{type(exc).__name__}: {exc}")
                stopped = False
        return stopped

    def restore(self) -> bool:
        """L6, L25: tell the restorer to act and wait for its result file: its act's bound plus RESULT_MARGIN, since
        the act begins after this wait does."""
        assert self.restorer is not None
        s = self.seams
        self.restorer.tell()
        path = s.state_dir / f"result-{self.restorer.run_id}.json"
        deadline = time.monotonic() + s.timeouts.restore_result + RESULT_MARGIN
        while time.monotonic() < deadline:
            result = read_json(path)
            if result is not None:
                return report_result(result, s, self.out, self.say) == 0
            time.sleep(s.timeouts.poll)
        pid = getattr(self.restorer.proc, "pid", "?")
        self.say(f"FAIL service-restore: no result after {s.timeouts.restore_result:g} s; restorer {pid}; {path}; "
                 f"the owner: {OWNER_COMMAND}")
        return False

    def scratch(self) -> bool:
        """L15: the work directory removed unless --keep, after every child stopped; the scratch ports closed."""
        clean = True
        if self.work is not None:
            if self.args.keep:
                self.say(f"note gate: work directory kept in {self.work}")
            else:
                shutil.rmtree(self.work, ignore_errors=True)
                if self.work.exists():
                    self.say(f"FAIL scratch-leak: {self.work} could not be removed")
                    clean = False
        busy = accepting(list(self.seams.harness_ports))
        if busy:
            self.say(f"FAIL scratch-leak: something still listens on {busy}")
            clean = False
        elif clean:
            self.say("ok scratch-removed" if not self.args.keep else "ok scratch-ports-closed")
        return clean


# --- entry -------------------------------------------------------------------------------------------------------------

def parse_args(argv: list[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0], allow_abbrev=False)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--plants", type=Path, help="run the plant file's plants inside the window (P1b to P1d)")
    mode.add_argument("--recover", action="store_true", help="the owner: restore the service from the marker")
    mode.add_argument("--clear-marker", action="store_true", help="the owner: remove the marker, touch nothing else")
    mode.add_argument("--restore", metavar="RUN_ID", help=argparse.SUPPRESS)
    mode.add_argument("--spawn-restorer", metavar="RUN_ID", help=argparse.SUPPRESS)
    parser.add_argument("--keep", action="store_true", help="keep the work directory; print failed cases' evidence")
    parser.add_argument("--service-binary", type=Path, help="the installed binary, if the definition cannot name it")
    parser.add_argument("--live-endpoint", action="append", default=[], help="loopback http Ollama URL (L20i)")
    parser.add_argument("--seams", type=Path, help=argparse.SUPPRESS)
    return parser.parse_args(argv)


def run(argv: list[str], *, out: TextIO = sys.stdout, popen=None, mechanism: str | None = None,
        install_signals: bool = False) -> int:
    args = parse_args(argv)
    try:
        if args.seams is not None:
            seams = load_seams(args.seams)
        elif os.environ.get(TESTING_VAR):
            raise GateCannot("gate", f"{TESTING_VAR} is set: the gate runs only with --seams under its tests")
        else:
            seams = production_seams()
    except GateCannot as exc:
        print(f"FAIL {exc.step}: {exc}", file=out, flush=True)
        return 2
    if args.restore:
        return restore_main(args.restore, seams)
    if args.spawn_restorer:
        return spawn_intermediate_main(args.spawn_restorer, seams)
    if args.recover:
        return recover_main(seams, out)
    if args.clear_marker:
        return clear_marker_main(seams, out)
    return Gate(seams, args, out, popen=popen, mechanism=mechanism, install_signals=install_signals).run()


def main() -> int:
    return run(sys.argv[1:], out=sys.stdout, install_signals=True)


if __name__ == "__main__":
    raise SystemExit(main())
