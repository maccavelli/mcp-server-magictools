"""Fakes for the live-provider family's P2 cases (0045-MADR L20c to L20n, L18, W2).

Every server here listens on 127.0.0.1 at a port of the system's choosing, and every file lives in a temporary
directory: no test reaches the machine's real Ollama, its real home or the live service.

* FakeOllama: /api/version, /api/tags, /api/show, a configurable delay; every request recorded.
* FakeChatServer: a Chat Completions server, GET /v1/models only (L20j).
* write_fake_serve: a stand-in for `serve`, a Python script run as the case's binary. It records its argv, its
  environment and the paths the real binary derives from that environment (the IPC auth file, E17; the POSIX
  socket, E20), answers /health and POST /llm/generate as its behaviour file says, and never writes outside its
  working directory, the case directory.
* FakeWizard: an in-process stand-in for the configure wizard's terminal session, for the live family's
  dialogue (L20d); on Save it writes the case's config.yaml as the behaviour asks.
"""

from __future__ import annotations

import json
import os
import re
import signal
import socket
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as probe:
        probe.bind(("127.0.0.1", 0))
        return probe.getsockname()[1]


class _Server:
    """A ThreadingHTTPServer on a free loopback port that records every request line."""

    def __init__(self) -> None:
        self.requests: list[tuple[str, str]] = []
        self._lock = threading.Lock()
        fake = self

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self) -> None:  # noqa: N802
                fake._serve(self, "GET")

            def do_POST(self) -> None:  # noqa: N802
                fake._serve(self, "POST")

            def do_DELETE(self) -> None:  # noqa: N802
                fake._serve(self, "DELETE")

            def log_message(self, format: str, *args: object) -> None:  # noqa: A002
                return

        self._server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self._server.daemon_threads = True
        threading.Thread(target=self._server.serve_forever, daemon=True).start()

    @property
    def port(self) -> int:
        return self._server.server_address[1]

    @property
    def url(self) -> str:
        return f"http://127.0.0.1:{self.port}"

    def close(self) -> None:
        self._server.shutdown()
        self._server.server_close()

    def _serve(self, handler: BaseHTTPRequestHandler, method: str) -> None:
        path = handler.path.split("?", 1)[0]
        length = int(handler.headers.get("Content-Length") or 0)
        if length:
            handler.rfile.read(length)
        with self._lock:
            self.requests.append((method, path))
        status, body = self.answer(method, path)
        payload = json.dumps(body).encode("utf-8")
        try:
            handler.send_response(status)
            handler.send_header("Content-Type", "application/json")
            handler.send_header("Content-Length", str(len(payload)))
            handler.end_headers()
            handler.wfile.write(payload)
        except OSError:
            pass

    def answer(self, method: str, path: str) -> tuple[int, object]:
        return 404, {"error": "not found"}


def model(name: str, size: int, *capabilities: str) -> dict[str, object]:
    return {"name": name, "size": size, "digest": "sha256:" + "0" * 64, "capabilities": list(capabilities),
            "modified_at": "2026-12-01T00:00:00Z"}


class FakeOllama(_Server):
    def __init__(self, models: list[dict[str, object]] | None = None, *, delay: float = 0.0) -> None:
        self.models = list(models or [])
        self.delay = delay
        super().__init__()

    def answer(self, method: str, path: str) -> tuple[int, object]:
        if self.delay:
            time.sleep(self.delay)
        if method == "GET" and path == "/api/version":
            return 200, {"version": "0.40.19"}
        if method == "GET" and path == "/api/tags":
            return 200, {"models": self.models}
        if method == "POST" and path == "/api/show":
            return 200, {"capabilities": ["completion"]}
        return 404, {"error": "unknown path"}


class FakeChatServer(_Server):
    def answer(self, method: str, path: str) -> tuple[int, object]:
        if method == "GET" and path == "/v1/models":
            return 200, {"object": "list", "data": [{"id": "local-model"}]}
        return 404, {"error": "unknown path"}


FAKE_SERVE = r'''
import json, os, re, sys, threading, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

HERE = Path(__file__).resolve().parent
behaviour = json.loads((HERE / "behaviour.json").read_text())
args = sys.argv[1:]
def opt(name):
    return args[args.index(name) + 1] if name in args else None
cwd = Path.cwd().resolve()
env = dict(os.environ)

def inside(path):
    try:
        return Path(path).resolve().is_relative_to(cwd)
    except OSError:
        return False

def cache_dir():
    if sys.platform == "darwin":
        return env.get("HOME", "") and os.path.join(env["HOME"], "Library", "Caches")
    if sys.platform == "win32":
        return env.get("LOCALAPPDATA", "")
    return env.get("XDG_CACHE_HOME") or (env.get("HOME", "") and os.path.join(env["HOME"], ".cache"))

# internal/ipc/ipc.go:28-39: $XDG_RUNTIME_DIR, else the user cache directory, else the temporary directory.
root = env.get("XDG_RUNTIME_DIR") or cache_dir() or env.get("TMPDIR", "")
auth_path = os.path.join(root, "magictools_auth.json")
socket_path = os.path.join(env.get("TMPDIR", ""), "magictools.sock")  # internal/ipc/ipc_unix.go:13-15

config_text = Path(opt("--config")).read_text() if opt("--config") and inside(opt("--config")) else ""
m = re.search(r"^\s*timeout_seconds:\s*(\S+)", config_text, re.M)
timeout_seconds = m.group(1) if m else None
fallbacks = []
lines = config_text.splitlines()
for i, line in enumerate(lines):
    m = re.match(r"^(\s*)fallback_models:\s*(.*?)\s*(#.*)?$", line)
    if not m:
        continue
    value = m.group(2)
    if value.startswith("["):
        fallbacks = [x.strip().strip('"') for x in value.strip("[]").split(",") if x.strip()]
    else:
        for item in lines[i + 1:]:
            im = re.match(r"^\s*-\s*(\S+)", item)
            if not im or len(item) - len(item.lstrip()) <= len(m.group(1)):
                break
            fallbacks.append(im.group(1))

record = {"pid": os.getpid(), "argv": args, "env": env, "auth_path": auth_path, "socket_path": socket_path,
          "timeout_seconds": timeout_seconds, "fallback_models": fallbacks, "model_requests": []}
def save():
    (cwd / "fake-serve.json").write_text(json.dumps(record))
save()
token = "smoke-fake-llm-token"
if inside(auth_path):
    os.makedirs(os.path.dirname(auth_path), exist_ok=True)
    Path(auth_path).write_text(json.dumps({"port": 0, "port6": 0, "token": "t", "llm_token": token}))

primary = None
m = re.search(r"^\s*model:\s*(\S+)", config_text, re.M)
if m:
    primary = m.group(1).strip('"')

class Handler(BaseHTTPRequestHandler):
    def log_message(self, *a):
        return
    def reply(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)
    def do_GET(self):
        self.reply(200 if self.path == "/health" else 404, {"status": "ok"})
    def do_POST(self):
        n = int(self.headers.get("Content-Length") or 0)
        body = json.loads(self.rfile.read(n) or b"{}")
        if self.path != "/llm/generate" or self.headers.get("Authorization") != "Bearer " + token:
            return self.reply(401, {"error": "unauthorized"})
        record["request"] = body
        record["model_requests"].append(primary)
        time.sleep(behaviour.get("delay", 0))
        if behaviour.get("primary_fails"):
            for fallback in fallbacks:
                record["model_requests"].append(fallback)
            save()
            return self.reply(500, {"error": "provider failed"})
        save()
        if behaviour.get("status", 200) == 200 and opt("--log") and inside(opt("--log")):
            with open(opt("--log"), "a") as log:
                log.write('{"msg":"llm pool: request completed"}\n')
        self.reply(behaviour.get("status", 200), {"text": behaviour.get("text", "ok"), "tokens_used": 3,
                                                   "model": behaviour.get("model", "ollama (fast)"), "latency_ms": 5})

servers = []
for port in (env["MCP_ENDPOINT_IDE_PORT"], env["MCP_ENDPOINT_LLM_PORT"]):
    s = ThreadingHTTPServer(("127.0.0.1", int(port)), Handler)
    s.daemon_threads = True
    threading.Thread(target=s.serve_forever, daemon=True).start()
    servers.append(s)
while True:
    time.sleep(0.2)
'''


def write_fake_serve(directory: Path, **behaviour: object) -> Path:
    """Write the fake serve and its behaviour file into directory; return the script's path."""

    directory.mkdir(parents=True, exist_ok=True)
    (directory / "behaviour.json").write_text(json.dumps(behaviour), encoding="utf-8")
    script = directory / "fake_serve.py"
    script.write_text(FAKE_SERVE, encoding="utf-8")
    return script


def serve_record(case_root: Path) -> dict[str, object]:
    return json.loads((case_root / "fake-serve.json").read_text(encoding="utf-8"))


def reap_serve(case_root: Path, wait: float = 5.0) -> None:
    """Kill the fake serve's process group (it runs in its own session, so its pid is its group's) and assert that
    no process of it survives; on Windows, which has no process groups, the fake's own process (W3). Safe on every
    path: no record, or an already stopped fake, is fine."""

    try:
        pid = int(serve_record(case_root)["pid"])
        recorded = (case_root / "fake-serve.json").stat().st_mtime
    except (OSError, ValueError, KeyError):
        return
    if os.name == "nt":
        _reap_windows(pid, recorded, wait)
        return
    try:
        os.killpg(pid, signal.SIGKILL)
    except (ProcessLookupError, PermissionError):
        pass
    deadline = time.monotonic() + wait
    while True:
        try:
            os.waitpid(pid, os.WNOHANG)  # reap a zombie of ours; ChildProcessError: already reaped
        except ChildProcessError:
            pass
        try:
            os.kill(pid, 0)
        except ProcessLookupError:
            return
        if time.monotonic() > deadline:
            raise AssertionError(f"the fake serve (pid {pid}) survived its test")
        time.sleep(0.05)


# Windows: 1601-01-01 to 1970-01-01 in seconds, for a FILETIME.
_FILETIME_EPOCH_S = 11644473600


def _reap_windows(pid: int, recorded: float, wait: float) -> None:
    """Windows has no process group, no os.killpg and no signal 0: os.kill(pid, 0) there terminates the process
    (0045-MADR W3). Open the fake by pid, and only when it was created no later than its record was last written (a
    process that reused the pid is younger, and is not ours) terminate it and wait on the handle, which pid reuse
    cannot fool."""

    import ctypes
    from ctypes import wintypes

    kernel32 = ctypes.WinDLL("kernel32", use_last_error=True)
    kernel32.OpenProcess.restype = wintypes.HANDLE
    kernel32.OpenProcess.argtypes = (wintypes.DWORD, wintypes.BOOL, wintypes.DWORD)
    kernel32.GetProcessTimes.restype = wintypes.BOOL
    kernel32.GetProcessTimes.argtypes = (wintypes.HANDLE,) + (ctypes.POINTER(wintypes.FILETIME),) * 4
    kernel32.TerminateProcess.restype = wintypes.BOOL
    kernel32.TerminateProcess.argtypes = (wintypes.HANDLE, wintypes.UINT)
    kernel32.WaitForSingleObject.restype = wintypes.DWORD
    kernel32.WaitForSingleObject.argtypes = (wintypes.HANDLE, wintypes.DWORD)
    kernel32.CloseHandle.argtypes = (wintypes.HANDLE,)
    access = 0x0001 | 0x00100000 | 0x1000  # PROCESS_TERMINATE | SYNCHRONIZE | PROCESS_QUERY_LIMITED_INFORMATION
    handle = kernel32.OpenProcess(access, False, pid)
    if not handle:
        error = ctypes.get_last_error()
        if error == 87:  # ERROR_INVALID_PARAMETER: no process has the pid, so the fake is gone
            return
        raise AssertionError(f"cannot open the fake serve (pid {pid}): Windows error {error}")
    try:
        times = [wintypes.FILETIME() for _ in range(4)]
        if not kernel32.GetProcessTimes(handle, *(ctypes.byref(t) for t in times)):
            raise AssertionError(f"cannot read the fake serve's start (pid {pid}): Windows error "
                                 f"{ctypes.get_last_error()}")
        created = ((times[0].dwHighDateTime << 32) | times[0].dwLowDateTime) / 1e7 - _FILETIME_EPOCH_S
        if created > recorded + 1.0:
            return
        kernel32.TerminateProcess(handle, 1)  # fails only on a process that already ended; the wait decides
        if kernel32.WaitForSingleObject(handle, int(wait * 1000)) != 0:  # WAIT_OBJECT_0
            raise AssertionError(f"the fake serve (pid {pid}) survived its test")
    finally:
        kernel32.CloseHandle(handle)


ENDPOINT_PROMPT = "Ollama (local) endpoint"
SAVED = "Configuration saved successfully!"


class FakeWizard:
    """The configure wizard's session, scripted: what it shows, the keys it got, and what its Save writes.

    offered: the endpoint the Ollama entry pre-fills (None: none). Save writes provider ollama, save_model (default:
    the model the harness searched for) and the endpoint the dialogue kept; fallback writes a fallback list
    ("inline" or "block"); respace re-spaces a comment, as ConfigStore.Apply's re-marshal does (F1 cause 1).
    """

    def __init__(self, config: Path, *, offered: str | None, save_model: str | None = None,
                 fallback: str | None = None, respace: bool = False) -> None:
        self.config = config
        self.offered = offered
        self.save_model = save_model
        self.fallback = fallback
        self.respace = respace
        self.keys: list[tuple[str, str]] = []
        self.selected: list[tuple[str, str, str]] = []
        self.cursor = 0
        self._text = ""
        self._at = ""
        self.endpoint = ""
        self.search = ""

    def select(self, prompt: str, filter_text: str, label: str, timeout: float | None = None) -> None:
        self.selected.append((prompt, filter_text, label))

    def prompt(self, text: str, timeout: float | None = None) -> None:
        self._at = text
        if text == ENDPOINT_PROMPT:
            self.endpoint = self.offered or ""
            self._text += f"{text}: {self.offered or ''}\n"
        else:
            self._text += f"{text}: \n"

    def cleaned(self) -> str:
        return self._text

    def keys_at(self, prompt: str) -> list[str]:
        return [keys for at, keys in self.keys if at == prompt]

    def send(self, keys: str) -> None:
        self.keys.append((self._at, keys))
        if keys == "\x1b[3~" and self._at == ENDPOINT_PROMPT:
            self.endpoint = ""
        elif keys not in ("\r", "\t") and self._at.startswith("Choose a"):
            self._text += f"[type to search]: {keys}\n"
        elif keys not in ("\r", "\t", "\x1b[3~") and self._at == ENDPOINT_PROMPT:
            self.endpoint += keys

    def type_text(self, prompt: str, value: str, timeout: float | None = None) -> None:
        self.prompt(prompt)
        self.send("\x1b[3~")
        self.send(value)
        if prompt.startswith("Search models"):
            self.search = value
        self.send("\r")

    def expect(self, needle: object, timeout: float | None = None) -> str:
        if needle == SAVED:
            self._save()
            return SAVED
        if isinstance(needle, str):
            return needle
        return "Fast Tier staged!"

    def wait_raw(self, timeout: float | None = None) -> None:
        return

    def highlighted(self) -> str | None:
        return self.search or None

    def wait(self, timeout: float | None = None) -> int:
        return 0

    def stop(self) -> None:
        return

    def _save(self) -> None:
        text = self.config.read_text(encoding="utf-8")
        values = {"provider": "ollama", "model": self.save_model or self.search, "api_url": self.endpoint}
        for key, value in values.items():
            text = re.sub(rf"^(    {key}:) .*$", rf"\1 {value}", text, count=1, flags=re.M)
        if self.fallback == "inline":
            text = text.replace("    fallback_models: []", "    fallback_models: [smoke-fallback-model]")
        elif self.fallback == "block":
            text = text.replace("    fallback_models: []", "    fallback_models:\n      - smoke-fallback-model")
        if self.respace:
            text = text.replace("retry_count: 2          #", "retry_count: 2 #")
        self.config.write_text(text, encoding="utf-8")
