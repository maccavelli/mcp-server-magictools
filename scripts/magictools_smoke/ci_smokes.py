#!/usr/bin/env python3
"""Run the nine configure smokes against a MagicTools release asset (0045-MADR H1).

The cases are record 0001's WP10 smokes as 0045-MADR's rows R1 to R9 state them, with the asset's --version check
(C4). Linux and macOS run every case; Windows runs W1's seven, because the standard library has no Windows
pseudo-console. smoke5 is registered but in no list until record 0002's row E lands (R5); run it with --only.

    ci_smokes.py --binary dist/mcp-server-magictools-linux-amd64 --expect-version 1.7.0
    ci_smokes.py --build                       # go build the platform asset (release flags, v0.0.0) first
    ci_smokes.py --build --only smoke8         # one case

Each case runs in a fresh directory with its own home, configuration, database, log and serve output; the
child's environment is an allowlist (I2), its proxy is the egress sink (I4), and the providers it reaches are the
loopback stub (H3). After every case the runner's real default configuration path must still not exist (I1).
Each case prints "ok <case>" or "FAIL <case>: <why>" and the run goes on; exit 1 on any FAIL, 2 when the harness
cannot run. It never signals a process it did not start.

Never run this on a machine that runs or hosts a live MagicTools service (CLAUDE.md, "A built binary beside the live
service"), except through the local smoke gate (0045-MADR G1, I3 as amended by O2), which stops the service and
passes --live-snapshot. In CI the harness runs with no local-mode flag, as above.

Local mode (--live-snapshot MANIFEST, 0045-MADR L4): the start check and the after hook compare the live paths with
the gate's manifest (path, type, size, st_mtime_ns) instead of requiring them absent; a listener on a discovery port
makes each deterministic wizard case "blocked", never ok (L20f); and the live-provider family runs against a live
Ollama on loopback, or prints "skip <case>: <why>" (L20c to L20n). --live-endpoint URL (repeatable, loopback http
only) adds a place to look for Ollama (L20i); --live-timeout S bounds the live call (default 180 s, L20h).
"""

from __future__ import annotations

import argparse
import difflib
import hashlib
import json
import os
import re
import shutil
import socket
import stat
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.parse
import urllib.request
from collections.abc import Callable
from dataclasses import dataclass, field
from pathlib import Path
from typing import TextIO

SCRIPTS = Path(__file__).resolve().parents[1]
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from magictools_smoke import common  # noqa: E402
from magictools_smoke.common import (  # noqa: E402
    ConfigEditor,
    SmokeError,
    Testbed,
    backup_files,
    changed_keys,
    owner_only_mode,
    stop_process,
    wait_for_health,
    wait_for_text,
)

POSIX = os.name == "posix"
if POSIX:
    from magictools_smoke.pty_session import PtyError, PtySession  # noqa: E402

PYTHON_FLOOR = (3, 12)
APP_NAME = "mcp-server-magictools"
REPO_ROOT = SCRIPTS.parent
FIXTURES = Path(__file__).resolve().parent / "fixtures"
FIXTURE_FILES = ("config.yaml", "servers.yaml", "tool_overrides.yaml")
UNKNOWN_KEYS = ("smokeUnknownTopLevel", "smokeUnknownNested")
FIXTURE_FAST_KEY = b"smoke-sentinel-fixture-fast-key"
IDE_PORT = common.DEFAULT_IDE_PORT
LLM_PORT = common.DEFAULT_LLM_PORT
HEALTH_TIMEOUT = 60.0
NOTICE_TIMEOUT = 45.0
COMMAND_TIMEOUT = 120.0
# The ports go-llmprovider-sdk's chatcompat.Discover asks on 127.0.0.1 (discover.go:30; 0045-MADR I5).
DISCOVER_PORTS = (11434, 9931, 8080, 8000, 1337, 5001, 1234)
INTEL = ("configuration", "intelligence")
FAST_KEYS = frozenset({
    "provider", "model", "api_key", "api_url", "fallback_models", "retry_count", "retry_delay_seconds",
    "timeout_seconds", "auth_kind", "vendor_auth_path", "organization", "workspace",
})
THINKING_KEYS = (
    "thinking_provider", "thinking_model", "thinking_api_key", "thinking_api_url", "thinking_auth_kind",
    "thinking_vendor_auth_path",
)
EMBEDDING_KEYS = (
    "embedding_provider", "embedding_model", "embedding_api_key", "embedding_api_url", "embedding_dimensionality",
)
BACKPLANE_KEYS = frozenset({
    "shared_llm_enabled", "llm_port", "max_concurrent_requests", "max_rpm", "max_burst_per_second",
    "sub_server_token_thresh", "orphan_stream_ttl_minutes",
})
CLAUDE_LISTING_CONNECT = "CONNECT api.anthropic.com:443"  # catalog/discovery.go:46, claudeListingHost
# What the egress sink must hold after each case (I4): nothing, except smoke4-no-endpoint's listing attempt.
EXPECTED_EGRESS: dict[str, set[str]] = {"smoke4-no-endpoint": {CLAUDE_LISTING_CONNECT}}
POOL_INIT_FAILED = "llm backplane disabled: pool init failed"  # cmd/mcp-server-magictools/main.go
THINKING_DISABLED = "llm pool: thinking tier not configured, disabled"  # internal/llm/pool.go:135
VECTOR_DISABLED = "vector engine boot: disabled via config"  # internal/vector/init_helpers.go:18
RESTART_REQUIRED = "intelligence configuration differs from the running process; restart required"
HOT_RELOAD_LINES = ("llm pool: hot-reload", "llm pool: providers reloaded from updated config")
URL = re.compile(r"\b[a-zA-Z][a-zA-Z0-9+.-]*://[^\s\"'#]+")
LOOPBACK_HOSTS = ("127.0.0.1", "localhost", "[::1]")
# Local mode and the live-provider family (0045-MADR L4, L20c to L20n).
MANIFEST_FORMAT = "magictools-live-snapshot/1"
LIVE_CASES = ("live-discover", "live-models", "live-config", "live-call")
OLLAMA_DEFAULT_PORT = 11434  # the Ollama descriptor's pre-filled endpoint, http://localhost:11434 (E16)
DETECT_TIMEOUT = 2.0  # L20c: each detection request
LIVE_CALL_TIMEOUT = 180.0  # L20h: the live call, overridable by --live-timeout
LIVE_SERVER_MARGIN = 30  # L20m (c): the case's timeout_seconds is the call bound minus this
LIVE_REQUEST = {"prompt": "Reply with the word ok.", "max_tokens": 16, "server_name": "smoke-live"}  # L20d (4)
LIVE_MODEL_FIELD = "ollama (fast)"  # L20m (a): the pool's reply model, "<provider id> (fast)" (E20)
REQUEST_COMPLETED = "llm pool: request completed"  # internal/llm/pool.go:311
ENDPOINT_PROMPT = "Ollama (local) endpoint"
SEARCH_PROMPT = "Search models: a name, a family, or a feature such as vision, tools, 128k (blank for the recommended)"
FILTER_ECHO = "[type to search]"  # pty_session.FILTER_PLACEHOLDER, kept here so Windows imports nothing POSIX
OFFER_WAIT = 5.0
AUTH_FILE = "magictools_auth.json"
# L15a: what --keep writes into a case directory for the gate to print (smoke_gate.py reads these names).
EVIDENCE_DIR = "evidence"
EVIDENCE_RENDERED = "rendered-"  # evidence/rendered-<fixture file name>: the fixture as installed, to diff
EVIDENCE_TRANSCRIPT = "transcript.txt"  # evidence/transcript.txt: the cleaned transcript, all sessions


class CaseFailure(Exception):
    """A case's assertion failed; the message is the FAIL line's reason."""


class CaseSkipped(Exception):
    """A live case cannot run here; printed "skip <case>: <why>", never ok, and the run does not fail (L20c)."""


class CaseBlocked(Exception):
    """A deterministic wizard case waits on a dependency; printed "blocked <case>: <why>", never ok, exit 1 (L20f)."""


@dataclass(frozen=True)
class CaseSpec:
    name: str
    run: Callable[[Context], None]
    wizard: bool = False
    live: bool = False


# --- the environment and the escape check ----------------------------------------------------------------


def platform_key(platform: str | None = None) -> str:
    selected = platform or sys.platform
    if selected.startswith("linux"):
        return "linux"
    return selected


def real_default_paths(platform: str, parent: dict[str, str], home: Path) -> list[Path]:
    """The runner's real default MagicTools directories (common.py CONFIG_RELATIVE_PATHS; 0045-MADR I1)."""

    if platform == "win32":
        roaming = Path(parent["APPDATA"]) if parent.get("APPDATA") else home / "AppData" / "Roaming"
        local = Path(parent["LOCALAPPDATA"]) if parent.get("LOCALAPPDATA") else home / "AppData" / "Local"
        return [roaming / APP_NAME, local / APP_NAME]
    config_dir = (home / common.CONFIG_RELATIVE_PATHS[platform]).parent
    if platform == "darwin":
        return [config_dir, home / "Library" / "Caches" / APP_NAME]
    return [config_dir, home / ".cache" / APP_NAME]


def escaped(paths: list[Path]) -> list[Path]:
    return [p for p in paths if p.exists() or p.is_symlink()]


def open_discovery_ports(ports: tuple[int, ...] = DISCOVER_PORTS) -> list[int]:
    """The discovery ports on which something accepts a connection (0045-MADR I5)."""

    found = []
    for port in ports:
        try:
            with socket.create_connection(("127.0.0.1", port), timeout=0.3):
                found.append(port)
        except OSError:
            continue
    return found


def nonloopback_urls(text: str) -> list[str]:
    """Every URL in text whose host is not loopback (0045-MADR I4)."""

    out = []
    for url in URL.findall(text):
        rest = url.split("://", 1)[1]
        host = rest.split("/", 1)[0].rsplit("@", 1)[-1]
        if not host.startswith(LOOPBACK_HOSTS):
            out.append(url)
    return out


# --- local mode: the live-snapshot manifest (0045-MADR L3, L3a, L4, L5) -------------------------------------------


def _sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1 << 20), b""):
            digest.update(chunk)
    return digest.hexdigest()


def _entry(path: Path, rel: str, hashes: bool) -> dict[str, object]:
    """One manifest entry, from lstat: a symbolic link's target is recorded and never followed."""

    st = path.lstat()
    entry: dict[str, object] = {"path": rel, "size": st.st_size, "mtime_ns": st.st_mtime_ns}
    if stat.S_ISLNK(st.st_mode):
        entry.update(type="symlink", target=os.readlink(path))
    elif stat.S_ISDIR(st.st_mode):
        entry["type"] = "dir"
    elif stat.S_ISREG(st.st_mode):
        entry["type"] = "file"
        if hashes:
            entry["sha256"] = _sha256(path)
    else:
        entry["type"] = "other"
    return entry


def root_entries(root: Path, *, hashes: bool) -> list[dict[str, object]] | None:
    """Every entry at and under root (the root itself is "."), or None when root is absent."""

    if not (root.exists() or root.is_symlink()):
        return None
    entries = [_entry(root, ".", hashes)]
    if root.is_dir() and not root.is_symlink():
        for dirpath, dirnames, filenames in os.walk(root, followlinks=False):
            dirnames.sort()
            for name in sorted([*dirnames, *filenames]):
                path = Path(dirpath) / name
                entries.append(_entry(path, path.relative_to(root).as_posix(), hashes))
    return entries


def snapshot_manifest(roots: list[Path], *, hashes: bool = True) -> dict[str, object]:
    """The manifest the gate writes before the run (L3, L3a) and the harness compares against (L4)."""

    out = []
    for root in roots:
        entries = root_entries(root, hashes=hashes)
        out.append({"path": str(root), "present": entries is not None, "entries": entries or []})
    return {"format": MANIFEST_FORMAT, "roots": out}


def write_manifest(manifest: dict[str, object], path: Path) -> None:
    path.write_text(json.dumps(manifest, indent=1, sort_keys=True) + "\n", encoding="utf-8")


def load_manifest(path: Path) -> dict[str, object]:
    """Read and check a manifest; SmokeError when it cannot be used."""

    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError) as exc:
        raise SmokeError(f"cannot read the live snapshot {path}: {exc}") from exc
    if not isinstance(data, dict) or data.get("format") != MANIFEST_FORMAT or not isinstance(data.get("roots"), list):
        raise SmokeError(f"{path} is not a {MANIFEST_FORMAT} manifest")
    for root in data["roots"]:
        if not (isinstance(root, dict) and isinstance(root.get("path"), str) and isinstance(root.get("present"), bool)
                and isinstance(root.get("entries"), list)):
            raise SmokeError(f"{path} has a malformed root: {root!r}")
        for entry in root["entries"]:
            if not _entry_ok(entry):
                raise SmokeError(f"{path} has a malformed entry under {root['path']}: {entry!r}")
    return data


def _entry_ok(entry: object) -> bool:
    """An entry as _entry writes it: path and type text, size and mtime_ns integers; target and sha256 text when
    present."""

    if not isinstance(entry, dict):
        return False
    for key in ("path", "type"):
        if not isinstance(entry.get(key), str):
            return False
    for key in ("size", "mtime_ns"):
        if not isinstance(entry.get(key), int) or isinstance(entry.get(key), bool):
            return False
    return all(isinstance(entry[key], str) for key in ("target", "sha256") if key in entry)


def _norm(path: Path | str) -> str:
    return os.path.normcase(os.path.abspath(str(path)))


def manifest_missing(manifest: dict[str, object], real_paths: list[Path]) -> list[Path]:
    """The harness's live paths the manifest does not cover (the gate and the harness must agree on them)."""

    covered = {_norm(root["path"]) for root in manifest["roots"]}  # type: ignore[index, union-attr]
    return [path for path in real_paths if _norm(path) not in covered]


def _compare_key(entry: dict[str, object]) -> tuple[object, ...]:
    return entry.get("type"), entry.get("size"), entry.get("mtime_ns"), entry.get("target")


def escape_problem(real_paths: list[Path], manifest: dict[str, object] | None) -> str | None:
    """CI (no manifest): a default path that exists (I1). Local mode: any difference from the manifest in path,
    type, size, mtime or link target, under every root it lists (L4)."""

    if manifest is None:
        found = escaped(real_paths)
        # Each path in the OS's own form (0045-MADR W4): a list's repr prints WindowsPath('C:/...') on Windows.
        return f"{', '.join(str(path) for path in found)} exist" if found else None
    problems = []
    for root in manifest["roots"]:  # type: ignore[union-attr]
        before = {e["path"]: _compare_key(e) for e in root["entries"]}
        try:
            after = {e["path"]: _compare_key(e) for e in root_entries(Path(root["path"]), hashes=False) or []}
        except OSError as exc:  # a file that vanished during the walk: reported, not a traceback
            problems.append(f"{root['path']} could not be read: {exc}")
            continue
        for rel in sorted(before.keys() | after.keys()):
            label = root["path"] if rel == "." else f"{root['path']}/{rel}"
            if rel not in before:
                problems.append(f"{label} added")
            elif rel not in after:
                problems.append(f"{label} removed")
            elif before[rel] != after[rel]:
                problems.append(f"{label} changed")
    if not problems:
        return None
    more = f"; and {len(problems) - 20} more" if len(problems) > 20 else ""
    return "the live paths differ from the manifest: " + "; ".join(problems[:20]) + more


# --- discovery ports locally, and the redirect's transcript check (0045-MADR I5, L20b, L20f) -----------------


BLOCKED_WHY = "waits for go-llmprovider-sdk 0102 and L20's redirect"


def discovery_gate(spec: CaseSpec, *, local: bool, ports_fn: Callable[[], list[int]], out: TextIO) -> None:
    """Before a deterministic wizard case: a listener on a discovery port is blocked locally (L20f) and FAIL
    discover-ports in CI (I5). Non-wizard and live cases are not gated."""

    if not spec.wizard or spec.live:
        return
    ports = ports_fn()
    if not ports:
        return
    if local:
        raise CaseBlocked(f"discover-ports {', '.join(map(str, ports))}; {BLOCKED_WHY}")
    print(f"FAIL discover-ports: {ports}", file=out, flush=True)
    raise CaseFailure(f"not run: something listens on discovery ports {ports}")


_LOOPBACK_ENDPOINT = re.compile(r"(?:[a-zA-Z][a-zA-Z0-9+.-]*://)?(localhost|127\.0\.0\.1)(?::(\d+))?(?!\d)")


def redirect_problem(transcript: str, stub_url: str) -> str | None:
    """L20b: the cleaned transcript names no endpoint on localhost or 127.0.0.1 other than the stub's. Written in
    Phase 11 and wired into the deterministic cases in the phase that lands L20's redirect (Phase 13)."""

    stub_port = urllib.parse.urlsplit(stub_url).port
    others = sorted({m.group(0) for m in _LOOPBACK_ENDPOINT.finditer(transcript)
                     if (int(m.group(2)) if m.group(2) else None) != stub_port})
    return f"the transcript names loopback endpoints other than the stub's: {others}" if others else None


def render_fixture(name: str, stub_url: str) -> bytes:
    text = (FIXTURES / name).read_text(encoding="utf-8")
    return text.replace("{stub}", stub_url).encode("utf-8")


def check_floor(version: tuple[int, ...]) -> str | None:
    if tuple(version[:2]) < PYTHON_FLOOR:
        return f"Python {'.'.join(map(str, version[:3]))} is below the {'.'.join(map(str, PYTHON_FLOOR))} floor"
    return None


# --- the per-case context -----------------------------------------------------------------------------------


@dataclass
class Context:
    """One case's directory, paths, child environment and the shared stub and sink."""

    name: str
    testbed: Testbed
    binary_argv: list[str]
    expect_version: str
    stub_url: str
    stub: object | None = None
    sink: object | None = None
    ide_port: int = IDE_PORT
    llm_port: int = LLM_PORT
    live: LiveFamily | None = None
    rendered: dict[str, bytes] = field(default_factory=dict)
    sessions: list[object] = field(default_factory=list)
    keep: bool = False

    @classmethod
    def create(cls, name: str, root: Path, binary_argv: list[str], expect_version: str, stub_url: str,
               stub: object | None = None, sink: object | None = None, *, ide_port: int = IDE_PORT,
               llm_port: int = LLM_PORT, live: LiveFamily | None = None, keep: bool = False) -> Context:
        testbed = Testbed.resolve(root=root, repo=REPO_ROOT)
        for directory in (testbed.root, testbed.config_dir, testbed.root / "home", testbed.root / "tmp"):
            directory.mkdir(parents=True, exist_ok=True)
            if POSIX:
                directory.chmod(0o700)
        return cls(name, testbed, binary_argv, expect_version, stub_url, stub, sink, ide_port, llm_port, live,
                   keep=keep)

    @classmethod
    def for_unit_test(cls, root: Path, *, stub_url: str, binary_argv: list[str] | None = None,
                      expect_version: str = "", ide_port: int = IDE_PORT, llm_port: int = LLM_PORT) -> Context:
        return cls.create("unit", root, binary_argv or ["/nonexistent"], expect_version, stub_url,
                          ide_port=ide_port, llm_port=llm_port)

    @property
    def root(self) -> Path:
        return self.testbed.root

    def env(self, extra: dict[str, str] | None = None) -> dict[str, str]:
        proxy = self.sink.url if self.sink is not None else "http://127.0.0.1:9"
        return self.testbed.environment(ide_port=self.ide_port, llm_port=self.llm_port, proxy_url=proxy, extra=extra)

    def argv(self, *arguments: str) -> list[str]:
        t = self.testbed
        return [*self.binary_argv, "--config", str(t.config), "--db", str(t.database), "--log", str(t.log),
                *arguments]

    def config_files(self) -> list[Path]:
        return [self.testbed.config, self.testbed.servers, self.testbed.overrides]

    def install_fixtures(self) -> None:
        for name, path in zip(FIXTURE_FILES, self.config_files()):
            data = render_fixture(name, self.stub_url)
            urls = nonloopback_urls(data.decode("utf-8"))
            if urls:
                raise CaseFailure(f"fixture {name} names a non-loopback endpoint: {urls}")
            path.write_bytes(data)
            if POSIX:
                path.chmod(0o600)
            self.rendered[name] = data

    def run(self, *arguments: str, extra: dict[str, str] | None = None) -> subprocess.CompletedProcess[str]:
        """Run the asset with stdin a pipe (not a terminal) and wait for it."""

        try:
            return subprocess.run(self.argv(*arguments), env=self.env(extra), cwd=self.root, input="",
                                  capture_output=True, text=True, timeout=COMMAND_TIMEOUT, check=False)
        except subprocess.TimeoutExpired as exc:
            raise CaseFailure(f"{' '.join(arguments)} did not exit within {COMMAND_TIMEOUT:g}s") from exc

    def terminal(self, *arguments: str, extra: dict[str, str] | None = None) -> PtySession:
        session = PtySession(self.argv(*arguments), env=self.env(extra), cwd=self.root)
        session.start()
        self.sessions.append(session)
        return session

    def write_evidence(self) -> Path | None:
        """Under --keep (L15a), write this case's evidence into <case directory>/evidence: the rendered fixtures as
        rendered-<fixture name> and the cleaned transcript of its terminal sessions as transcript.txt. Never the
        auth file, the database or the log, and any token the auth files hold is masked in the transcript."""

        if not self.keep:
            return None
        directory = self.root / EVIDENCE_DIR
        directory.mkdir(parents=True, exist_ok=True)
        for name, data in self.rendered.items():
            (directory / f"{EVIDENCE_RENDERED}{name}").write_bytes(data)
        parts = []
        for number, session in enumerate(self.sessions, 1):
            parts.append(f"--- terminal session {number} ---\n{session.cleaned()}")  # type: ignore[attr-defined]
        text = "\n".join(parts) if parts else "(no terminal session)\n"
        for token in self._auth_tokens():
            text = text.replace(token, "<redacted>")
        (directory / EVIDENCE_TRANSCRIPT).write_text(text, encoding="utf-8")
        return directory

    def _auth_tokens(self) -> list[str]:
        tokens: list[str] = []
        for path in self.root.rglob(AUTH_FILE):
            try:
                data = json.loads(path.read_text(encoding="utf-8"))
            except (OSError, ValueError):
                continue
            if isinstance(data, dict):
                tokens.extend(str(v) for v in data.values() if isinstance(v, str) and len(v) >= 4)
        return tokens

    def ollama(self, models: list[str]) -> str:
        """Add this case's Ollama route to the stub; return its endpoint."""

        assert self.stub is not None
        return self.stub.add_ollama(f"/{self.name}", models)

    def stub_saw(self, suffix: str) -> bool:
        return self.stub is not None and self.stub.saw(f"/{self.name}{suffix}")


# --- shared assertions ---------------------------------------------------------------------------------------


def snapshot(paths: list[Path]) -> dict[Path, tuple[bytes, int, int]]:
    return {p: (p.read_bytes(), p.stat().st_ino, p.stat().st_mtime_ns) for p in paths}


def assert_untouched(before: dict[Path, tuple[bytes, int, int]], listing: set[str], directory: Path) -> None:
    """Bytes, inode and mtime of each file unchanged, and no file added (no backup, no temporary file)."""

    problems = []
    for path, (data, inode, mtime) in before.items():
        stat = path.stat()
        if path.read_bytes() != data:
            problems.append(f"{path.name} bytes changed")
        if stat.st_ino != inode:
            problems.append(f"{path.name} inode changed")
        if stat.st_mtime_ns != mtime:
            problems.append(f"{path.name} mtime changed")
    added = sorted(set(os.listdir(directory)) - listing)
    if added:
        problems.append(f"new files {added}")
    if problems:
        raise CaseFailure("; ".join(problems))


def intel(editor: ConfigEditor, key: str) -> str | None:
    return editor.get((*INTEL, key))


def unquote(value: str | None) -> str | None:
    if value is None:
        return None
    return value.strip().strip('"').strip("'")


def assert_value(editor: ConfigEditor, key: str, want: str) -> None:
    got = unquote(intel(editor, key))
    if got != want:
        raise CaseFailure(f"{key} is {got!r}, want {want!r}")


def assert_focused(before_text: str, after: Path, allowed: frozenset[str] | set[str]) -> None:
    """Only the allowed intelligence keys changed, and every other line, comments included, is unchanged."""

    with tempfile.TemporaryDirectory() as directory:
        before = Path(directory) / "before.yaml"
        before.write_text(before_text, encoding="utf-8")
        changed = changed_keys(before, after)
    outside = sorted(".".join(k) for k in changed if not (k[:2] == INTEL and len(k) == 3 and k[2] in allowed))
    if outside:
        raise CaseFailure(f"keys outside the tier changed: {outside}")
    after_text = after.read_text(encoding="utf-8")
    for line in difflib.ndiff(before_text.splitlines(), after_text.splitlines()):
        if line[:2] not in ("- ", "+ "):
            continue
        body = line[2:].strip()
        key = body.split(":", 1)[0].strip()
        if body and (body.startswith("#") or key not in allowed):
            raise CaseFailure(f"a line outside the tier changed: {line!r}")


def assert_absent_in_dir(directory: Path, needle: bytes, what: str) -> None:
    hits = [p.name for p in sorted(directory.rglob("*")) if p.is_file() and needle in p.read_bytes()]
    if hits:
        raise CaseFailure(f"{what} found in {hits}")


def assert_sink(ctx: Context, expected: set[str]) -> None:
    records = set(ctx.sink.records()) if ctx.sink is not None else set()
    if expected and not records:
        raise CaseFailure(f"the egress sink recorded nothing; expected {sorted(expected)}")
    if records != expected:
        raise CaseFailure(f"the egress sink recorded {sorted(records)}, expected {sorted(expected)}")


# --- the wizard's dialogue -------------------------------------------------------------------------------------

MENU = "Select option"
SAVED = "Configuration saved successfully!"


def menu(session: PtySession, filter_text: str, label: str) -> None:
    session.select(MENU, filter_text, label)


def save(session: PtySession) -> None:
    menu(session, "Save and Exit", "6) Save and Exit")
    session.expect(SAVED)
    code = session.wait()
    if code != 0:
        raise CaseFailure(f"configure exited {code} after Save and Exit")


def choose_provider(session: PtySession, filter_text: str, label: str) -> None:
    session.select("Choose an LLM provider:", filter_text, label)


def choose_listed_model(session: PtySession, provider_label: str, model: str) -> None:
    """Search the listing for model and pick it; then decline fallbacks if they are asked for."""

    session.type_text("Search models: a name, a family, or a feature such as vision, tools, 128k (blank for the "
                      "recommended)", model)
    session.select(f"Choose a {provider_label} model", model, model)


def finish_tier(session: PtySession, staged: str) -> None:
    """After the model: the fallback question, if the tier asks it, is answered with none."""

    found = session.expect(re.compile(re.escape(staged) + r"|Search fallback models \(blank for recommended\)"))
    if found == staged:
        return
    session.wait_raw()
    session.send("\r")
    found = session.expect(re.compile(re.escape(staged) + r"|Choose fallback models \(optional\):"))
    if found != staged:
        session.wait_raw()
        session.send("\t")
        session.expect(staged)


def configure_ollama_tier(session: PtySession, menu_label: str, filter_text: str, endpoint: str, model: str,
                          staged: str, *, thinking: bool = False) -> None:
    menu(session, filter_text, menu_label)
    if thinking:
        session.confirm("Configure a thinking tier? (No clears it)", True)
    choose_provider(session, "Ollama", "Ollama (local)")
    session.type_text("Ollama (local) endpoint", endpoint)
    choose_listed_model(session, "Ollama (local)", model)
    finish_tier(session, staged)


def wizard(ctx: Context, steps: Callable[[PtySession], None], *, extra: dict[str, str] | None = None) -> None:
    session = ctx.terminal("configure", extra=extra)
    try:
        steps(session)
    except PtyError as exc:
        raise CaseFailure(str(exc)) from exc
    finally:
        session.stop()


# --- serve ---------------------------------------------------------------------------------------------------


def serve_ollama_config(ctx: Context, model: str) -> str:
    """Set, through ConfigEditor, the configuration smokes 6 and 9 serve: Fast on Ollama at the stub, no
    thinking tier, no vector engine, the backplane on (0045-MADR R6, R9)."""

    endpoint = ctx.ollama([model])
    editor = ConfigEditor(ctx.testbed.config)
    editor.set((*INTEL, "provider"), "ollama")
    editor.set((*INTEL, "model"), model)
    editor.set((*INTEL, "api_key"), '""')
    editor.set((*INTEL, "api_url"), endpoint)
    for key in ("auth_kind", "vendor_auth_path", *THINKING_KEYS, *EMBEDDING_KEYS):
        editor.remove((*INTEL, key))
    editor.set((*INTEL, "vector_enabled"), "false")
    editor.set((*INTEL, "shared_llm_enabled"), "true")
    return endpoint


class Served:
    """serve in service mode on the smoke ports, stopped on exit; only this child is ever signalled."""

    def __init__(self, ctx: Context, extra: dict[str, str] | None = None) -> None:
        self.ctx = ctx
        self.extra = {"MCP_SERVICE_MODE": "true", **(extra or {})}
        self.process: subprocess.Popen[bytes] | None = None

    def __enter__(self) -> Served:
        output = self.ctx.testbed.serve_output.open("ab")
        try:
            self.process = subprocess.Popen(
                self.ctx.argv("serve"), cwd=self.ctx.root, env=self.ctx.env(self.extra), stdin=subprocess.PIPE,
                stdout=output, stderr=subprocess.STDOUT, start_new_session=POSIX, close_fds=True,
            )
        finally:
            output.close()
        try:
            wait_for_health(self.health_url, timeout=HEALTH_TIMEOUT)
        except SmokeError as exc:
            self.stop()
            raise CaseFailure(f"serve did not become healthy: {exc}; serve output: {self.output_tail()}") from exc
        return self

    @property
    def health_url(self) -> str:
        return f"http://127.0.0.1:{self.ctx.ide_port}/health"

    def output_tail(self) -> str:
        try:
            return self.ctx.testbed.serve_output.read_text(encoding="utf-8", errors="replace")[-800:]
        except OSError:
            return "<none>"

    def stop(self) -> None:
        if self.process is None:
            return
        if self.process.stdin is not None:
            try:
                self.process.stdin.close()
            except OSError:
                pass
        stop_process(self.process, process_group=POSIX)

    def __exit__(self, *exc: object) -> None:
        self.stop()


def log_text(ctx: Context) -> str:
    try:
        return ctx.testbed.log.read_text(encoding="utf-8", errors="replace")
    except FileNotFoundError:
        return ""


def wait_log(ctx: Context, needle: str, timeout: float = NOTICE_TIMEOUT) -> None:
    try:
        wait_for_text(ctx.testbed.log, needle, timeout=timeout)
    except SmokeError as exc:
        raise CaseFailure(str(exc)) from exc


# --- the cases -------------------------------------------------------------------------------------------------


def case_version(ctx: Context) -> None:
    """C4: the asset's --version prints the run's version."""

    try:
        result = subprocess.run([*ctx.binary_argv, "--version"], capture_output=True, text=True,
                                timeout=COMMAND_TIMEOUT, cwd=ctx.root, env=ctx.env(), check=False)
    except subprocess.TimeoutExpired as exc:
        raise CaseFailure("--version did not exit") from exc
    words = (result.stdout + result.stderr).split()
    got = words[-1] if words else ""
    if result.returncode != 0 or got != ctx.expect_version:
        raise CaseFailure(f"--version exited {result.returncode} and printed {got!r}, want {ctx.expect_version!r}")


def case_smoke1(ctx: Context) -> None:
    """R1: the committed fixture, rendered: byte-identical, comments and both unknown keys present."""

    ctx.install_fixtures()
    for name, path in zip(FIXTURE_FILES, ctx.config_files()):
        if path.read_bytes() != ctx.rendered[name]:
            raise CaseFailure(f"{name} differs from its rendered fixture")
    text = ctx.testbed.config.read_text(encoding="utf-8")
    if "#" not in text:
        raise CaseFailure("config.yaml lost its comments")
    missing = [key for key in UNKNOWN_KEYS if key not in text]
    if missing:
        raise CaseFailure(f"config.yaml lost unknown keys {missing}")


def case_smoke2(ctx: Context) -> None:
    """R2: configure, then Exit without saving: bytes, inode and mtime unchanged, nothing added."""

    ctx.install_fixtures()
    before = snapshot(ctx.config_files())
    listing = set(os.listdir(ctx.testbed.config_dir))

    def steps(session: PtySession) -> None:
        menu(session, "Exit without saving", "0) Exit without saving")
        session.expect("No changes were written")
        code = session.wait()
        if code != 0:
            raise CaseFailure(f"configure exited {code} after Exit without saving")

    wizard(ctx, steps)
    assert_untouched(before, listing, ctx.testbed.config_dir)


def case_smoke2_no_terminal(ctx: Context) -> None:
    """R2, every OS: configure with stdin a pipe refuses, and writes nothing."""

    ctx.install_fixtures()
    before = snapshot(ctx.config_files())
    listing = set(os.listdir(ctx.testbed.config_dir))
    result = ctx.run("configure")
    output = result.stdout + result.stderr
    if result.returncode == 0 or "interactive terminal required" not in output:
        raise CaseFailure(f"configure without a terminal exited {result.returncode}: {output.strip()[-300:]}")
    assert_untouched(before, listing, ctx.testbed.config_dir)


def tier_case(ctx: Context, steps: Callable[[PtySession], None], allowed: frozenset[str] | set[str]) -> ConfigEditor:
    ctx.install_fixtures()
    before_text = ctx.testbed.config.read_text(encoding="utf-8")
    wizard(ctx, steps)
    assert_focused(before_text, ctx.testbed.config, allowed)
    return ConfigEditor(ctx.testbed.config)


def case_smoke3_fast(ctx: Context) -> None:
    """R3: Fast on Ollama at the stub, the listing-only model chosen; only Fast keys change."""

    model = f"smoke-stub-{ctx.name}"
    endpoint = ctx.ollama([model])
    editor = tier_case(ctx, lambda s: (
        configure_ollama_tier(s, "1) Fast Tier LLM", "Fast Tier", endpoint, model, "Fast Tier staged!"), save(s)
    ), FAST_KEYS)
    assert_value(editor, "provider", "ollama")
    assert_value(editor, "model", model)
    assert_value(editor, "api_url", endpoint)
    if not ctx.stub_saw("/api/tags"):
        raise CaseFailure("the stub's listing was never asked for")


def case_smoke3_thinking(ctx: Context) -> None:
    """R3: Thinking on Ollama at the stub; only thinking_* keys change."""

    model = f"smoke-stub-{ctx.name}"
    endpoint = ctx.ollama([model])
    editor = tier_case(ctx, lambda s: (
        configure_ollama_tier(s, "2) Thinking Tier LLM", "Thinking Tier", endpoint, model, "Thinking Tier staged!",
                              thinking=True), save(s)
    ), frozenset(THINKING_KEYS))
    assert_value(editor, "thinking_provider", "ollama")
    assert_value(editor, "thinking_model", model)
    assert_value(editor, "thinking_api_url", endpoint)
    if not ctx.stub_saw("/api/tags"):
        raise CaseFailure("the stub's listing was never asked for")


def case_smoke3_embedding(ctx: Context) -> None:
    """R3: Embedding on Ollama at the stub. Its flow lists nothing (config.go:373-514): the model is typed
    through Other, and the stub's endpoint check is asserted instead of its listing."""

    model = f"smoke-stub-{ctx.name}"
    endpoint = ctx.ollama([model])

    def steps(s: PtySession) -> None:
        menu(s, "Embedding Engine", "3) Embedding Engine")
        s.select("Which Provider would you like to use for Vector Embeddings?", "Ollama", "Ollama (local)")
        s.type_text("Ollama (local) endpoint", endpoint)
        s.select("Select model", "Other", "Other (enter manually)")
        s.type_text("Enter model name", model)
        s.select("Select dimensionality for custom model", "768", "768")
        s.expect("Embedding Engine staged!")
        save(s)

    editor = tier_case(ctx, steps, frozenset({*EMBEDDING_KEYS, "vector_enabled"}))
    assert_value(editor, "embedding_provider", "ollama")
    assert_value(editor, "embedding_model", model)
    assert_value(editor, "embedding_api_url", endpoint)
    assert_value(editor, "vector_enabled", "true")
    if not ctx.stub_saw("/api/version"):
        raise CaseFailure("the stub's endpoint check was never asked for")


def backplane_steps(s: PtySession) -> None:
    """smoke3-backplane's dialogue: enable the backplane, Max RPM 0, the other defaults kept, then Save.

    The filter keeps the Enable option alone (0045-MADR H2f): pterm sorts the options a filter keeps by edit
    distance, and "Enable" also kept "Keep current (disabled)", which it ranked first."""

    menu(s, "Shared LLM Backplane", "4) Shared LLM Backplane")
    s.select("Shared LLM backplane", "Enable shared", "Enable shared LLM backplane")
    s.accept_default("LLM Port (default: 48081)")
    s.accept_default("Max Concurrent Requests (default: 4)")
    s.type_text("Max RPM (default: 30)", "0")
    s.accept_default("Max Burst/sec (default: 5)")
    s.accept_default("Sub-Server Token Threshold (default: 500000)")
    s.accept_default("Orphan Stream TTL (minutes) (default: 5)")
    s.expect("Shared LLM Backplane staged!")
    save(s)


def case_smoke3_backplane(ctx: Context) -> None:
    """R3: Backplane enabled with Max RPM 0; only backplane keys change."""

    editor = tier_case(ctx, backplane_steps, BACKPLANE_KEYS)
    assert_value(editor, "shared_llm_enabled", "true")
    assert_value(editor, "max_rpm", "0")


def case_smoke4(ctx: Context) -> None:
    """R4: a keyed Fast tier switched to Ollama at a second stub path drops the old key and credential kind."""

    model = f"smoke-stub-{ctx.name}"
    endpoint = ctx.ollama([model])
    editor = tier_case(ctx, lambda s: (
        configure_ollama_tier(s, "1) Fast Tier LLM", "Fast Tier", endpoint, model, "Fast Tier staged!"), save(s)
    ), FAST_KEYS)
    assert_absent_in_dir(ctx.testbed.config_dir, FIXTURE_FAST_KEY, "the old sentinel key")
    assert_value(editor, "api_url", endpoint)
    for key in ("auth_kind", "vendor_auth_path"):
        if editor.has((*INTEL, key)):
            raise CaseFailure(f"{key} survived the switch: {intel(editor, key)!r}")


# go-llmprovider-sdk's notice when a listing fails beside a static catalog that has recommendations, the path Claude's
# listing takes when the egress sink refuses it (0045-MADR R4c): read from NOTICE_SDK_VERSION's
# wizard/configure.go:1218-1220. Its "using the built-in catalog" wording is printed only on paths Claude does not take
# (:1196, :1212). A go.mod bump of the SDK fails notice-sdk-pinned until the notice is read again.
STATIC_CATALOG_NOTICE = ("live model listing for Claude (Anthropic) is unavailable (the request failed); search covers "
                         "the built-in catalog only")
NOTICE_SDK_VERSION = "v1.35.0"


def no_endpoint_steps(s: PtySession) -> None:
    """smoke4-no-endpoint's dialogue: Fast tier to Claude with its environment key, a static model, then Save."""

    menu(s, "Fast Tier", "1) Fast Tier LLM")
    choose_provider(s, "Claude", "Claude (Anthropic)")
    s.confirm("Use ANTHROPIC_API_KEY from the environment", True)
    s.expect(STATIC_CATALOG_NOTICE)
    s.type_text("Search models: a name, a family, or a feature such as vision, tools, 128k (blank for the "
                "recommended)", "claude-sonnet-5-5")
    s.select("Choose a Claude (Anthropic) model", "Sonnet 5.5", "Claude Sonnet 5.5")
    finish_tier(s, "Fast Tier staged!")
    save(s)


def case_smoke4_no_endpoint(ctx: Context) -> None:
    """R4b: a switch to Claude, which takes no endpoint, drops the stale api_url; its listing reaches only the
    sink, as one CONNECT to Claude's listing host, and the static catalog is offered."""

    extra = {"ANTHROPIC_API_KEY": "smoke-sentinel-claude-key"}
    ctx.install_fixtures()
    before_text = ctx.testbed.config.read_text(encoding="utf-8")
    wizard(ctx, no_endpoint_steps, extra=extra)
    assert_focused(before_text, ctx.testbed.config, FAST_KEYS)
    editor = ConfigEditor(ctx.testbed.config)
    assert_value(editor, "provider", "claude")
    assert_value(editor, "model", "claude-sonnet-5-5")
    api_url = unquote(intel(editor, "api_url"))
    if api_url:  # the writer stores an empty api_url (config.go:218-220); a non-empty one is the stale endpoint
        raise CaseFailure(f"api_url survived the switch: {api_url!r}")
    assert_absent_in_dir(ctx.testbed.config_dir, FIXTURE_FAST_KEY, "the old sentinel key")
    assert_sink(ctx, EXPECTED_EGRESS["smoke4-no-endpoint"])  # the after hook holds every case to its set too


def case_smoke5(ctx: Context) -> None:
    """R5: an environment credential chosen in the wizard is persisted by name, never by value, and serve
    resolves it. Registered in no OS's list until record 0002's row E; red on today's binary."""

    sentinel = "smoke-sentinel-together-env-key"
    model = f"smoke-stub-{ctx.name}"
    assert ctx.stub is not None
    endpoint = ctx.stub.add_together(f"/{ctx.name}", [model], key=sentinel)
    extra = {"TOGETHER_API_KEY": sentinel}

    def steps(s: PtySession) -> None:
        menu(s, "Fast Tier", "1) Fast Tier LLM")
        choose_provider(s, "Together", "Together AI")
        s.type_text("Together AI endpoint", endpoint)
        s.confirm("Use TOGETHER_API_KEY from the environment", True)
        choose_listed_model(s, "Together AI", model)
        finish_tier(s, "Fast Tier staged!")
        save(s)

    ctx.install_fixtures()
    wizard(ctx, steps, extra=extra)
    if not any(r.key_seen for r in ctx.stub.requests() if r.path == f"/{ctx.name}/v1/models"):
        raise CaseFailure("the stub's listing never saw the environment key")
    failures = []
    hits = [p.name for p in ctx.testbed.config_dir.rglob("*") if p.is_file() and sentinel.encode() in p.read_bytes()]
    if hits:
        failures.append(f"(a) the environment value is written in {hits}")
    editor = ConfigEditor(ctx.testbed.config)
    if unquote(intel(editor, "api_key_env")) != "TOGETHER_API_KEY":
        failures.append(f"(b) api_key_env is {intel(editor, 'api_key_env')!r}, want TOGETHER_API_KEY")
    editor.set((*INTEL, "shared_llm_enabled"), "true")
    with Served(ctx, extra):
        time.sleep(2.0)
    if POOL_INIT_FAILED in log_text(ctx):
        failures.append("(c) with the variable set, serve logged that the pool could not start")
    ctx.testbed.log.write_text("", encoding="utf-8")
    with Served(ctx):
        try:
            wait_log(ctx, POOL_INIT_FAILED)
        except CaseFailure:
            failures.append("(c) with the variable unset, serve did not log that the pool could not start")
    if failures:
        raise CaseFailure("; ".join(failures))


def case_smoke6_wizard(ctx: Context) -> None:
    """R6: No to the thinking question and None/Clear for embedding remove both tiers' keys."""

    def steps(s: PtySession) -> None:
        menu(s, "Thinking Tier", "2) Thinking Tier LLM")
        s.confirm("Configure a thinking tier? (No clears it)", False)
        s.expect("Thinking Tier staged for removal.")
        menu(s, "Embedding Engine", "3) Embedding Engine")
        s.select("Which Provider would you like to use for Vector Embeddings?", "None/Clear", "0) None/Clear")
        s.expect("Vector search staged for removal.")
        save(s)

    ctx.install_fixtures()
    wizard(ctx, steps)
    editor = ConfigEditor(ctx.testbed.config)
    left = [key for key in (*THINKING_KEYS, *EMBEDDING_KEYS) if editor.has((*INTEL, key))]
    if left:
        raise CaseFailure(f"keys survived the clear: {left}")
    assert_value(editor, "vector_enabled", "false")


def case_smoke6_serve(ctx: Context) -> None:
    """R6, every OS: serve with no thinking tier and no vector engine logs both as disabled."""

    ctx.install_fixtures()
    serve_ollama_config(ctx, f"smoke-stub-{ctx.name}")
    with Served(ctx):
        wait_log(ctx, THINKING_DISABLED)
        wait_log(ctx, VECTOR_DISABLED)


def case_smoke7(ctx: Context) -> None:
    """R7: init --force declined at its terminal question changes nothing."""

    ctx.install_fixtures()
    before = snapshot(ctx.config_files())
    listing = set(os.listdir(ctx.testbed.config_dir))
    session = ctx.terminal("init", "--force")
    try:
        session.confirm("Are you sure you want to proceed?", False)
        session.expect("Initialization cancelled")
        code = session.wait()
    except PtyError as exc:
        raise CaseFailure(str(exc)) from exc
    finally:
        session.stop()
    if code != 0:
        raise CaseFailure(f"declined init --force exited {code}")
    assert_untouched(before, listing, ctx.testbed.config_dir)


def case_smoke7_no_terminal(ctx: Context) -> None:
    """R7, every OS: init --force with stdin a pipe and no --yes refuses, naming --yes, and writes nothing."""

    ctx.install_fixtures()
    before = snapshot(ctx.config_files())
    listing = set(os.listdir(ctx.testbed.config_dir))
    result = ctx.run("init", "--force")
    output = result.stdout + result.stderr
    if result.returncode == 0 or "--yes" not in output:
        raise CaseFailure(f"init --force without a terminal exited {result.returncode}: {output.strip()[-300:]}")
    assert_untouched(before, listing, ctx.testbed.config_dir)


def case_smoke8(ctx: Context) -> None:
    """R8, every OS: init --force --yes backs up each file once; the configuration backup restores it."""

    ctx.install_fixtures()
    before = ctx.testbed.config.read_bytes()
    result = ctx.run("init", "--force", "--yes")
    if result.returncode != 0:
        raise CaseFailure(f"init --force --yes exited {result.returncode}: {(result.stdout + result.stderr)[-300:]}")
    for path in ctx.config_files():
        backups = sorted(ctx.testbed.config_dir.glob(f"{path.name}.*.bak"))
        if len(backups) != 1:
            raise CaseFailure(f"{path.name} has {len(backups)} backups, want 1")
        if owner_only_mode(backups[0]) is False:
            raise CaseFailure(f"{backups[0].name} is mode {oct(backups[0].stat().st_mode & 0o777)}, want 0600")
    latest = backup_files(ctx.testbed.config_dir)[-1]
    shutil.copyfile(latest, ctx.testbed.config)
    if ctx.testbed.config.read_bytes() != before:
        raise CaseFailure("the restored configuration differs from the pre-reset bytes")


def case_smoke9(ctx: Context) -> None:
    """R9, every OS: an intelligence edit while serving logs restart required and hot-applies nothing."""

    ctx.install_fixtures()
    serve_ollama_config(ctx, f"smoke-stub-{ctx.name}")
    with Served(ctx) as served:
        time.sleep(1.0)
        ConfigEditor(ctx.testbed.config).set((*INTEL, "model"), f"smoke-stub-{ctx.name}-edited")
        wait_log(ctx, RESTART_REQUIRED)
        try:
            wait_for_health(served.health_url, timeout=10.0)
        except SmokeError as exc:
            raise CaseFailure(f"serve stopped answering after the edit: {exc}") from exc
    hot = [line for line in HOT_RELOAD_LINES if line in log_text(ctx)]
    if hot:
        raise CaseFailure(f"the edit was hot-applied: {hot}")


# --- the live-provider family (0045-MADR L20c to L20n) --------------------------------------------------------

_DIRECT = urllib.request.build_opener(urllib.request.ProxyHandler({}))  # loopback only, never through a proxy


def _get_json(url: str, timeout: float) -> tuple[int | None, object]:
    """One read-only GET; (status, parsed body), or (None, None) when nothing answered in time."""

    try:
        with _DIRECT.open(url, timeout=timeout) as response:
            raw, status = response.read(), response.status
    except urllib.error.HTTPError as exc:
        with exc:
            return exc.code, None
    except (urllib.error.URLError, OSError, ValueError):
        return None, None
    try:
        return status, json.loads(raw or b"null")
    except ValueError:
        return status, None


@dataclass(frozen=True)
class LiveTarget:
    url: str
    port: int
    millis: int
    models: list[dict[str, object]]


@dataclass
class Detection:
    found: list[LiveTarget]
    notes: list[str]
    asked: list[int]


def detect_live(*, ports: tuple[int, ...] | list[int], endpoints: list[str],
                timeout: float = DETECT_TIMEOUT) -> Detection:
    """L20c, L20j: ask each port and endpoint GET /api/version and GET /api/tags, each bounded; a reply to both in
    Ollama's shapes is a live Ollama. A server that answers GET /v1/models but not /api/version is a note."""

    bases: list[tuple[str, int]] = [(f"http://127.0.0.1:{port}", port) for port in ports]
    for endpoint in endpoints:
        split = urllib.parse.urlsplit(endpoint)
        base = f"http://{split.hostname}:{split.port}"
        if split.port not in {port for _, port in bases}:
            bases.append((base, split.port))
    detection = Detection([], [], [port for _, port in bases])
    for base, port in bases:
        started = time.monotonic()
        status, version = _get_json(base + "/api/version", timeout)
        if status == 200 and isinstance(version, dict) and isinstance(version.get("version"), str):
            status, tags = _get_json(base + "/api/tags", timeout)
            if status == 200 and isinstance(tags, dict) and isinstance(tags.get("models"), list):
                millis = int((time.monotonic() - started) * 1000)
                models = [m for m in tags["models"] if isinstance(m, dict)]
                detection.found.append(LiveTarget(base, port, millis, models))
            continue
        if status is None:  # no reply or a timeout: L20l allows this server nothing more
            continue
        status, _ = _get_json(base + "/v1/models", timeout)
        if status in (200, 401, 403):
            detection.notes.append(f"note live: {port} answers but is not Ollama; not exercised")
    return detection


def _capabilities(entry: dict[str, object]) -> list[str]:
    caps = entry.get("capabilities")
    return [c for c in caps if isinstance(c, str)] if isinstance(caps, list) else []


def choose_model(models: list[dict[str, object]]) -> dict[str, object] | None:
    """L20l, L20m (b): the smallest chat model ("completion" capability) by size, without "thinking" when one is
    listed; None when none can be called (L20g)."""

    chat = [m for m in models if isinstance(m.get("name"), str) and "completion" in _capabilities(m)]
    plain = [m for m in chat if "thinking" not in _capabilities(m)]
    pool = plain or chat
    if not pool:
        return None
    return min(pool, key=lambda m: (m["size"] if isinstance(m.get("size"), int) else float("inf"), m["name"]))


def _same_endpoint(offered: str, url: str) -> bool:
    a, b = urllib.parse.urlsplit(offered), urllib.parse.urlsplit(url)
    loopback = {"localhost", "127.0.0.1"}
    return (a.scheme == b.scheme == "http" and a.hostname in loopback and b.hostname in loopback
            and a.port == b.port and a.path.rstrip("/") == "")


def loopback_endpoint(endpoint: str) -> bool:
    """--live-endpoint takes http on 127.0.0.1 or localhost with a port, and nothing else (L20i)."""

    split = urllib.parse.urlsplit(endpoint)
    try:
        port = split.port
    except ValueError:
        return False
    return (split.scheme == "http" and split.hostname in ("127.0.0.1", "localhost") and port is not None
            and split.path in ("", "/") and not split.username and not split.query)


def offered_endpoint(session: object, prompt: str, timeout: float = OFFER_WAIT) -> str | None:
    """The endpoint the input pre-fills: the last "<prompt>: <value>" the session rendered, or None."""

    pattern = re.compile(re.escape(prompt) + r": (\S+)")
    deadline = time.monotonic() + timeout
    while True:
        found = pattern.findall(session.cleaned())  # type: ignore[attr-defined]
        if found:
            return found[-1]
        if time.monotonic() > deadline:
            return None
        time.sleep(0.1)


def select_exact(session: object, prompt: str, name: str, timeout: float = 30.0) -> None:
    """H2 (e) with L20d (2): filter by name; Enter only when the highlighted item is exactly that name."""

    session.prompt(prompt)  # type: ignore[attr-defined]
    session.send(name)  # type: ignore[attr-defined]
    session.expect(f"{FILTER_ECHO}: {name}")  # type: ignore[attr-defined]
    exact = re.compile(re.escape(name) + r"(?:\s|$)")
    deadline = time.monotonic() + timeout
    while True:
        current = session.highlighted()  # type: ignore[attr-defined]
        if current is not None and exact.match(current.strip()):
            break
        if time.monotonic() > deadline:
            raise CaseFailure(f"the search for {name!r} highlights {current!r}, not exactly that name")
        time.sleep(0.05)
    session.send("\r")  # type: ignore[attr-defined]


def put_intel(path: Path, key: str, value: str) -> None:
    """Set configuration.intelligence.<key>, inserting it after the provider line when the writer dropped it."""

    editor = ConfigEditor(path)
    if editor.has((*INTEL, key)):
        editor.set((*INTEL, key), value)
        return
    anchor = editor.mapping().get((*INTEL, "provider"))
    if anchor is None:
        raise CaseFailure(f"config.yaml has no configuration.intelligence.provider to place {key} after")
    lines = editor.read_text().splitlines(keepends=True)
    indent = lines[anchor.line - 1][: len(lines[anchor.line - 1]) - len(lines[anchor.line - 1].lstrip())]
    lines.insert(anchor.line, f"{indent}{key}: {value}\n")
    editor.write_text("".join(lines))


def put_empty_list(path: Path, key: str) -> None:
    """Set configuration.intelligence.<key> to [], removing a block sequence's items if the writer wrote one."""

    editor = ConfigEditor(path)
    entry = editor.mapping().get((*INTEL, key))
    if entry is None:
        put_intel(path, key, "[]")
        return
    lines = editor.read_text().splitlines(keepends=True)
    key_line = lines[entry.line - 1]
    key_indent = len(key_line) - len(key_line.lstrip())
    index = entry.line
    while index < len(lines) and lines[index].strip().startswith("-") \
            and len(lines[index]) - len(lines[index].lstrip()) >= key_indent:
        del lines[index]
    editor.write_text("".join(lines))
    editor.set((*INTEL, key), "[]")


def live_server_timeout(bound: float) -> int:
    """L20m (c): the case's timeout_seconds, under the harness's bound so the server ends a slow call first."""

    return max(1, int(bound) - LIVE_SERVER_MARGIN)


def _quote(raw: bytes) -> str:
    return repr(raw[:300].decode("utf-8", errors="replace"))


class LiveFamily:
    """The four live cases: one wizard session and one serve in one fresh case directory (L20d). The first live
    case run takes its case directory; each case reads its own step's outcome."""

    def __init__(self, *, detection: Detection, skip_reason: str | None, target: LiveTarget | None = None,
                 model: dict[str, object] | None = None, call_timeout: float = LIVE_CALL_TIMEOUT,
                 open_session: Callable[[Context], object] | None = None) -> None:
        self.detection = detection
        self.skip_reason = skip_reason
        self.target = target
        self.model = model
        self.call_timeout = call_timeout
        self.open_session = open_session or (lambda ctx: ctx.terminal("configure"))
        self.ctx: Context | None = None
        self.offered: str | None = None
        self.outcomes: dict[str, tuple[str, str]] = {}

    @property
    def model_name(self) -> str:
        assert self.model is not None
        return str(self.model["name"])

    def run(self, name: str, ctx: Context) -> None:
        if self.skip_reason is not None:
            raise CaseSkipped(self.skip_reason)
        if self.ctx is None:
            self.ctx = ctx
            ctx.install_fixtures()
        if not self.outcomes:
            self._wizard()
        if name == "live-call" and name not in self.outcomes:
            if self.outcomes["live-config"][0] != "ok":
                self.outcomes[name] = ("FAIL", "not reached: live-config did not pass")
            else:
                self.outcomes[name] = self._outcome(self._call)
        state, why = self.outcomes[name]
        if state == "skip":
            raise CaseSkipped(why)
        if state == "FAIL":
            raise CaseFailure(why)

    @staticmethod
    def _outcome(step: Callable[[], None]) -> tuple[str, str]:
        try:
            step()
        except CaseSkipped as exc:
            return "skip", str(exc)
        except CaseFailure as exc:
            return "FAIL", str(exc)
        except Exception as exc:  # a PtyError, an OSError: this step's FAIL, never the run's end
            return "FAIL", f"{type(exc).__name__}: {exc}"
        return "ok", ""

    def _wizard(self) -> None:
        assert self.ctx is not None and self.target is not None
        session = self.open_session(self.ctx)
        steps = ("live-discover", "live-models", "live-config")
        actions = (lambda: self._discover(session), lambda: self._models(session), lambda: self._config(session))
        try:
            for name, action in zip(steps, actions):
                self.outcomes[name] = self._outcome(action)
                if self.outcomes[name][0] != "ok":
                    for later in steps[steps.index(name) + 1:]:
                        self.outcomes[later] = ("FAIL", f"not reached: {name} did not pass")
                    return
        finally:
            session.stop()  # type: ignore[attr-defined]

    def _discover(self, session: object) -> None:
        """L20d (1): the wizard offers the live endpoint without the harness typing it; kept with Enter, no Delete."""

        target = self.target
        assert target is not None
        menu(session, "Fast Tier", "1) Fast Tier LLM")  # type: ignore[arg-type]
        choose_provider(session, "Ollama", "Ollama (local)")  # type: ignore[arg-type]
        session.prompt(ENDPOINT_PROMPT)  # type: ignore[attr-defined]
        offered = offered_endpoint(session, ENDPOINT_PROMPT)
        if offered is None or not _same_endpoint(offered, target.url):
            shown = f"; it offered {offered!r}" if offered else ""
            raise CaseFailure(f"{target.url} answered in {target.millis} ms but the wizard did not offer it{shown}")
        self.offered = offered
        session.send("\r")  # type: ignore[attr-defined]

    def _models(self, session: object) -> None:
        """L20d (2): a search for the chosen model highlights exactly that name."""

        session.type_text(SEARCH_PROMPT, self.model_name)  # type: ignore[attr-defined]
        select_exact(session, "Choose a Ollama (local) model", self.model_name)

    def _config(self, session: object) -> None:
        """L20d (3) as L20n states it: after Save, provider ollama, the chosen model, the offered endpoint."""

        assert self.ctx is not None
        finish_tier(session, "Fast Tier staged!")  # type: ignore[arg-type]
        save(session)  # type: ignore[arg-type]
        editor = ConfigEditor(self.ctx.testbed.config)
        got = tuple(unquote(intel(editor, key)) for key in ("provider", "model", "api_url"))
        want = ("ollama", self.model_name, (self.offered or "").rstrip("/"))
        if (got[0], got[1], (got[2] or "").rstrip("/")) != want:
            raise CaseFailure(f"config.yaml names provider, model, api_url {got!r}; want {want!r}")

    def _call(self) -> None:
        """L20d (4), L20m: one POST /llm/generate through a scratch serve, with no fallback and the server's bound
        under the harness's."""

        ctx = self.ctx
        assert ctx is not None
        config = ctx.testbed.config
        put_intel(config, "timeout_seconds", str(live_server_timeout(self.call_timeout)))
        put_empty_list(config, "fallback_models")
        put_intel(config, "shared_llm_enabled", "true")
        put_intel(config, "vector_enabled", "false")
        editor = ConfigEditor(config)
        for key in ("auth_kind", "vendor_auth_path", *THINKING_KEYS, *EMBEDDING_KEYS):
            editor.remove((*INTEL, key))
        with Served(ctx):
            token = self._token(ctx)
            status, raw = self._post(ctx, token)
        if status != 200:
            raise CaseFailure(f"status {status}: {_quote(raw)}")
        try:
            body = json.loads(raw)
        except ValueError as exc:
            raise CaseFailure(f"status 200 with a reply that is not JSON: {_quote(raw)}") from exc
        if not isinstance(body, dict):
            raise CaseFailure(f"status 200 with a reply that is not an object: {_quote(raw)}")
        if not body.get("text"):
            if "thinking" in _capabilities(self.model or {}):
                raise CaseSkipped(f"{self.model_name} is a thinking model and returned no text; the fast tier sends "
                                  "no reasoning control")
            raise CaseFailure(f"status 200 with an empty text: {_quote(raw)}")
        if body.get("model") != LIVE_MODEL_FIELD:
            raise CaseFailure(f"the reply's model is {body.get('model')!r}, want {LIVE_MODEL_FIELD!r}: {_quote(raw)}")
        wait_log(ctx, REQUEST_COMPLETED, timeout=10.0)

    @staticmethod
    def _token(ctx: Context) -> str:
        """The bearer token from the case's own auth file (E17, L18); a file outside the case is never read."""

        deadline = time.monotonic() + 10.0
        while True:
            for path in sorted(ctx.root.rglob(AUTH_FILE)):
                try:
                    token = json.loads(path.read_text(encoding="utf-8")).get("llm_token")
                except (OSError, ValueError, AttributeError):
                    token = None
                if isinstance(token, str) and token:
                    return token
            if time.monotonic() > deadline:
                raise CaseFailure(f"no {AUTH_FILE} with an llm_token appeared in the case directory")
            time.sleep(0.2)

    def _post(self, ctx: Context, token: str) -> tuple[int, bytes]:
        request = urllib.request.Request(
            f"http://127.0.0.1:{ctx.llm_port}/llm/generate", data=json.dumps(LIVE_REQUEST).encode("utf-8"),
            headers={"Content-Type": "application/json", "Authorization": f"Bearer {token}"}, method="POST")
        bound = self.call_timeout
        try:
            with _DIRECT.open(request, timeout=bound) as response:
                return response.status, response.read()
        except urllib.error.HTTPError as exc:
            with exc:
                return exc.code, exc.read()
        except TimeoutError as exc:
            raise CaseFailure(f"timed out after {bound:g} s") from exc
        except urllib.error.URLError as exc:
            if isinstance(exc.reason, TimeoutError):
                raise CaseFailure(f"timed out after {bound:g} s") from exc
            raise CaseFailure(f"the call failed: {exc.reason}") from exc


def prepare_live(*, local: bool, platform: str, ports: tuple[int, ...] | list[int], endpoints: list[str],
                 default_port: int, call_timeout: float, out: TextIO, timeout: float = DETECT_TIMEOUT,
                 open_session: Callable[[Context], object] | None = None) -> LiveFamily | None:
    """The live family for this run, or None outside local mode, where nothing is asked of any server (L20c)."""

    if not local:
        return None
    if platform == "win32":
        return LiveFamily(detection=Detection([], [], []), skip_reason="no pty on Windows")
    detection = detect_live(ports=ports, endpoints=endpoints, timeout=timeout)
    for note in detection.notes:
        print(note, file=out, flush=True)
    family = LiveFamily(detection=detection, skip_reason=None, call_timeout=call_timeout, open_session=open_session)
    if not detection.found:
        family.skip_reason = f"no Ollama on 127.0.0.1 at {', '.join(map(str, detection.asked))}"
        return family
    target = detection.found[0]
    family.target = target
    if target.port != default_port:
        family.skip_reason = f"{target.url} is not the default endpoint; waits for L20a"
        return family
    family.model = choose_model(target.models)
    if family.model is None:
        family.skip_reason = f"Ollama at {target.url} lists no chat model; a pull needs the owner"
    return family


def live_case(name: str) -> Callable[[Context], None]:
    def run(ctx: Context) -> None:
        family = getattr(ctx, "live", None)
        if family is None:
            raise CaseFailure("the live family was not prepared (it runs only with --live-snapshot)")
        family.run(name, ctx)

    return run


REGISTRY: dict[str, CaseSpec] = {
    spec.name: spec
    for spec in (
        CaseSpec("version", case_version),
        CaseSpec("smoke1", case_smoke1),
        CaseSpec("smoke2", case_smoke2, wizard=True),
        CaseSpec("smoke2-no-terminal", case_smoke2_no_terminal),
        CaseSpec("smoke3-fast", case_smoke3_fast, wizard=True),
        CaseSpec("smoke3-thinking", case_smoke3_thinking, wizard=True),
        CaseSpec("smoke3-embedding", case_smoke3_embedding, wizard=True),
        CaseSpec("smoke3-backplane", case_smoke3_backplane, wizard=True),
        CaseSpec("smoke4", case_smoke4, wizard=True),
        CaseSpec("smoke4-no-endpoint", case_smoke4_no_endpoint, wizard=True),
        CaseSpec("smoke5", case_smoke5, wizard=True),
        CaseSpec("smoke6-wizard", case_smoke6_wizard, wizard=True),
        CaseSpec("smoke6-serve", case_smoke6_serve),
        CaseSpec("smoke7", case_smoke7, wizard=True),
        CaseSpec("smoke7-no-terminal", case_smoke7_no_terminal),
        CaseSpec("smoke8", case_smoke8),
        CaseSpec("smoke9", case_smoke9),
        *(CaseSpec(name, live_case(name), live=True) for name in LIVE_CASES),
    )
}

_POSIX_LIST = (
    "version", "smoke1", "smoke2", "smoke2-no-terminal", "smoke3-fast", "smoke3-thinking", "smoke3-embedding",
    "smoke3-backplane", "smoke4", "smoke4-no-endpoint", "smoke6-wizard", "smoke6-serve", "smoke7",
    "smoke7-no-terminal", "smoke8", "smoke9",
)
# The case list per OS is fixed here (0045-MADR H1, W1); smoke5 is in none until record 0002's row E (R5, X4).
CASE_LISTS: dict[str, tuple[str, ...]] = {
    "linux": _POSIX_LIST,
    "darwin": _POSIX_LIST,
    "win32": ("version", "smoke1", "smoke2-no-terminal", "smoke6-serve", "smoke7-no-terminal", "smoke8", "smoke9"),
}


# --- the runner ----------------------------------------------------------------------------------------------


def run_cases(
    names: list[str],
    registry: dict[str, CaseSpec],
    make_context: Callable[[CaseSpec], object],
    out: TextIO,
    *,
    after: Callable[[str], str | None],
) -> int:
    """Run each named case in order, print ok or FAIL for each, and go on; 1 on any FAIL, else 0."""

    failed = False
    ran: set[str] = set()
    for name in names:
        spec = registry.get(name)
        if spec is None:
            continue
        ctx = None
        bad = False
        try:
            ctx = make_context(spec)
            spec.run(ctx)  # type: ignore[arg-type]
        except CaseSkipped as exc:
            print(f"skip {name}: {exc}", file=out, flush=True)
        except CaseBlocked as exc:
            print(f"blocked {name}: {exc}", file=out, flush=True)
            bad = True
        except CaseFailure as exc:
            print(f"FAIL {name}: {exc}", file=out, flush=True)
            bad = True
        except Exception as exc:  # any other error (TimeoutExpired, ValueError, ...) is this case's FAIL, not the run's end
            print(f"FAIL {name}: {type(exc).__name__}: {exc}", file=out, flush=True)
            bad = True
        else:
            print(f"ok {name}", file=out, flush=True)
        ran.add(name)
        escape = after(name)
        if escape is not None:
            print(f"FAIL no-escape: after {name}: {escape}", file=out, flush=True)
            bad = True
        failed = failed or bad
        if bad and ctx is not None:  # L15a: a failed case's evidence, written under --keep
            try:
                getattr(ctx, "write_evidence", lambda: None)()
            except OSError as exc:
                print(f"note harness: evidence for {name} not written: {exc}", file=out, flush=True)
    for name in names:
        if name not in ran:
            print(f"FAIL {name}: listed but not run (not registered)", file=out, flush=True)
            failed = True
    return 1 if failed else 0


def make_after(real_paths: list[Path], sink: object,
               manifest: dict[str, object] | None = None) -> Callable[[str], str | None]:
    """The hook run after every case (I4, I5): no default path of the machine exists (in local mode: the live
    paths match the gate's manifest, L4), and the egress sink holds exactly the case's expected records (none,
    except smoke4-no-endpoint's one CONNECT)."""

    def after(name: str) -> str | None:
        problems = []
        escape = escape_problem(real_paths, manifest)
        if escape is not None:
            problems.append(escape)
        records = set(sink.records())  # type: ignore[attr-defined]
        expected = EXPECTED_EGRESS.get(name, set())
        if records != expected:
            problems.append(f"the egress sink recorded {sorted(records)}, expected {sorted(expected)}")
        return "; ".join(problems) if problems else None

    return after


def build_asset(output_dir: Path) -> Path:
    """go build this platform's asset with the release flags of Makefile:40-54 (no -s, 0045-MADR V6), at
    v0.0.0 with BUILD_KIND=release, as CI's per-push rehearsal does (C2, K1). Never make."""

    goos = {"linux": "linux", "darwin": "darwin", "win32": "windows"}[platform_key()]
    stamps = "-X main.RawVersion=v0.0.0 -X main.RawBuildKind=release"
    if goos == "linux":
        flags = ["-trimpath", "-tags", "netgo", "-ldflags", f"-extldflags '-static' -w {stamps}"]
    else:
        flags = ["-trimpath", "-ldflags", f"-w {stamps}"]
    out = output_dir / (APP_NAME + (".exe" if goos == "windows" else ""))
    env = dict(os.environ, CGO_ENABLED="0")
    result = subprocess.run(["go", "build", *flags, "-o", str(out), f"./cmd/{APP_NAME}"], cwd=REPO_ROOT, env=env,
                            capture_output=True, text=True, check=False, timeout=900)
    if result.returncode != 0:
        raise SmokeError(f"go build exited {result.returncode}: {(result.stdout + result.stderr)[-1500:]}")
    return out


def main(argv: list[str] | None = None) -> int:
    problem = check_floor(sys.version_info)
    if problem is not None:
        print(f"FAIL python-floor: {problem}", flush=True)
        return 2
    # allow_abbrev=False: a prefix such as --live-snap must not reach local mode past the contract check's literal
    # --live-snapshot match (0045-MADR L20c, C8 smoke-no-live).
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0], allow_abbrev=False)
    source = parser.add_mutually_exclusive_group(required=True)
    source.add_argument("--binary", type=Path, help="the release asset to smoke")
    source.add_argument("--build", action="store_true", help="go build this platform's asset first (v0.0.0)")
    parser.add_argument("--expect-version", help="the version --version must print (with --binary)")
    parser.add_argument("--only", action="append", default=[], help="run only this case (repeatable)")
    parser.add_argument("--keep", action="store_true", help="keep the case directories")
    parser.add_argument("--live-snapshot", type=Path, help="local mode: the gate's manifest of the live paths (L4)")
    parser.add_argument("--live-endpoint", action="append", default=[],
                        help="local mode: also look for Ollama at this loopback http URL (repeatable, L20i)")
    parser.add_argument("--live-timeout", type=float, help="local mode: the live call's bound in seconds (L20h)")
    args = parser.parse_args(argv)
    local = args.live_snapshot is not None
    call_timeout = LIVE_CALL_TIMEOUT if args.live_timeout is None else args.live_timeout
    if not local:
        if args.live_endpoint or args.live_timeout is not None:
            print("FAIL harness: --live-endpoint and --live-timeout need --live-snapshot (0045-MADR L20c)", flush=True)
            return 2
        live_named = [name for name in args.only if name in LIVE_CASES]
        if live_named:
            print(f"FAIL harness: live cases run only with --live-snapshot (0045-MADR L20c): {live_named}", flush=True)
            return 2
    else:
        refused = [endpoint for endpoint in args.live_endpoint if not loopback_endpoint(endpoint)]
        if refused:
            print(f"FAIL harness: --live-endpoint takes loopback http only (http://127.0.0.1:<port>): {refused}",
                  flush=True)
            return 2
        if call_timeout <= LIVE_SERVER_MARGIN:
            print(f"FAIL harness: --live-timeout must exceed {LIVE_SERVER_MARGIN} s (0045-MADR L20m)", flush=True)
            return 2
    if args.binary is not None:
        if not args.binary.is_file():
            print(f"FAIL harness: --binary {args.binary} is not a file", flush=True)
            return 2
        if not args.expect_version:
            print("FAIL harness: --binary needs --expect-version", flush=True)
            return 2

    platform = platform_key()
    if platform not in CASE_LISTS:
        print(f"FAIL harness: no case list for {platform}", flush=True)
        return 2
    unknown = [name for name in args.only if name not in REGISTRY]
    if unknown:
        print(f"FAIL harness: unknown cases {unknown}", flush=True)
        return 2
    names = list(args.only) or [*CASE_LISTS[platform], *(LIVE_CASES if local else ())]
    if not POSIX and any(REGISTRY[name].wizard for name in names):
        print("FAIL harness: terminal cases run on Linux and macOS only (0045-MADR W1)", flush=True)
        return 2
    real_paths = real_default_paths(platform, dict(os.environ), Path.home())
    manifest = None
    if local:
        try:
            manifest = load_manifest(args.live_snapshot)
        except SmokeError as exc:
            print(f"FAIL harness: {exc}", flush=True)
            return 2
        missing = manifest_missing(manifest, real_paths)
        if missing:
            print(f"FAIL harness: the live snapshot does not cover {missing}", flush=True)
            return 2
        problem = escape_problem(real_paths, manifest)
        if problem is not None:
            print(f"FAIL no-escape: before any case: {problem}", flush=True)
            return 2
    elif escaped(real_paths):
        print(f"FAIL no-escape: the runner's real default paths exist before any case: {escaped(real_paths)}",
              flush=True)
        return 2

    work = Path(tempfile.mkdtemp(prefix="magictools-smoke-"))
    try:
        if args.build:
            try:
                binary = build_asset(work)
            except SmokeError as exc:
                print(f"FAIL harness: {exc}", flush=True)
                return 2
            expect_version = "0.0.0"
        else:
            binary = args.binary.resolve()
            expect_version = args.expect_version
        if POSIX:
            binary.chmod(binary.stat().st_mode | 0o111)
        print(f"note harness: {binary.name}, {platform}, cases {names}", flush=True)

        from magictools_smoke.egress_sink import EgressSink
        from magictools_smoke.provider_stub import ProviderStub

        stub, sink = ProviderStub(), EgressSink()
        stub.start()
        sink.start()

        family = None
        if local and any(name in LIVE_CASES for name in names):
            family = prepare_live(local=True, platform=platform, ports=DISCOVER_PORTS, endpoints=args.live_endpoint,
                                  default_port=OLLAMA_DEFAULT_PORT, call_timeout=call_timeout, out=sys.stdout)

        def make_context(spec: CaseSpec) -> Context:
            sink.clear()
            discovery_gate(spec, local=local, ports_fn=open_discovery_ports, out=sys.stdout)
            return Context.create(spec.name, work / spec.name, [str(binary)], expect_version, stub.base, stub, sink,
                                  live=family, keep=args.keep)

        after = make_after(real_paths, sink, manifest)

        try:
            return run_cases(names, REGISTRY, make_context, sys.stdout, after=after)
        finally:
            stub.stop()
            sink.stop()
    finally:
        if args.keep:
            print(f"note harness: case directories kept in {work}", flush=True)
        else:
            shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())
