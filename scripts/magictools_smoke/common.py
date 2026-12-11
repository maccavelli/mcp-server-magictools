"""Shared helpers for the owner-run MagicTools smoke-test tooling.

The tooling is deliberately standard-library only. It never uses a shell, never
signals a process it did not start, and keeps every MagicTools path inside the
testbed unless an operator explicitly supplies another source configuration.
"""

from __future__ import annotations

import difflib
import errno
import json
import os
import re
import select
import shlex
import signal
import stat
import subprocess
import sys
import time
from collections.abc import Iterable
from dataclasses import dataclass
from pathlib import Path

PACKAGE_DIR = Path(__file__).resolve().parent
REPO_ROOT = PACKAGE_DIR.parents[1]
DEFAULT_TESTBED = Path.home() / "magictools-smoke"
DEFAULT_IDE_PORT = 48099
DEFAULT_LLM_PORT = 48098
DEFAULT_HEALTH_TIMEOUT = 30.0
DEFAULT_RESTART_NOTICE_TIMEOUT = 45.0
CONFIG_RELATIVE_PATHS = {
    "darwin": Path("Library/Application Support/mcp-server-magictools/config.yaml"),
    "linux": Path(".config/mcp-server-magictools/config.yaml"),
    "win32": Path("AppData/Roaming/mcp-server-magictools/config.yaml"),
}


class SmokeError(RuntimeError):
    """The smoke test cannot continue safely."""


@dataclass(frozen=True)
class Testbed:
    """Resolved paths owned by one smoke-test sandbox."""

    root: Path
    repo: Path
    binary: Path
    config_dir: Path
    config: Path
    servers: Path
    overrides: Path
    database: Path
    log: Path
    results: Path
    baselines: Path
    serve_output: Path
    defaults: Path

    @classmethod
    def resolve(
        cls,
        root: Path | str | None = None,
        repo: Path | str | None = None,
        defaults: Path | str | None = None,
    ) -> Testbed:
        root_path = Path(root or os.environ.get("MAGICTOOLS_SMOKE_HOME", DEFAULT_TESTBED)).expanduser().resolve()
        repo_value = repo or os.environ.get("MAGICTOOLS_SMOKE_REPO")
        if not repo_value:
            manifest = root_path / "manifest.json"
            try:
                manifest_data = json.loads(manifest.read_text(encoding="utf-8"))
                repo_value = manifest_data.get("repository")
            except (OSError, json.JSONDecodeError, AttributeError):
                repo_value = None
        repo_path = Path(repo_value or REPO_ROOT).expanduser().resolve()
        defaults_path = Path(defaults or (PACKAGE_DIR / "defaults.json")).expanduser().resolve()
        config_dir = root_path / "config"
        return cls(
            root=root_path,
            repo=repo_path,
            binary=root_path / "bin" / "mcp-server-magictools",
            config_dir=config_dir,
            config=config_dir / "config.yaml",
            servers=config_dir / "servers.yaml",
            overrides=config_dir / "tool_overrides.yaml",
            database=root_path / "db",
            log=root_path / "smoke.log",
            results=root_path / "results.txt",
            baselines=root_path / "baselines",
            serve_output=root_path / "serve.out",
            defaults=defaults_path,
        )

    def ensure_layout(self) -> None:
        for directory in (self.root, self.binary.parent, self.config_dir, self.baselines):
            directory.mkdir(parents=True, exist_ok=True)
            try:
                directory.chmod(0o700)
            except OSError:
                pass

    def environment(self, *, ide_port: int, llm_port: int) -> dict[str, str]:
        env = dict(os.environ)
        env["MCP_MAGIC_TOOLS_CONFIG_DIR"] = str(self.config_dir)
        env["MCP_ENDPOINT_IDE_PORT"] = str(ide_port)
        env["MCP_ENDPOINT_LLM_PORT"] = str(llm_port)
        env.pop("MCP_MAGIC_TOOLS_CONFIG", None)
        return env

    def binary_argv(self, *arguments: str) -> list[str]:
        return [
            str(self.binary),
            "--config",
            str(self.config),
            "--db",
            str(self.database),
            "--log",
            str(self.log),
            *arguments,
        ]


@dataclass(frozen=True)
class SmokeSettings:
    """Tunables loaded from the deployed defaults file."""

    ide_port: int
    llm_port: int
    health_timeout_seconds: float
    restart_notice_timeout_seconds: float

    @classmethod
    def load(cls, path: Path) -> SmokeSettings:
        try:
            data = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, json.JSONDecodeError) as exc:
            raise SmokeError(f"cannot read smoke settings {path}: {exc}") from exc
        try:
            return cls(
                ide_port=int(data["ide_port"]),
                llm_port=int(data["llm_port"]),
                health_timeout_seconds=float(data["health_timeout_seconds"]),
                restart_notice_timeout_seconds=float(data["restart_notice_timeout_seconds"]),
            )
        except (KeyError, TypeError, ValueError) as exc:
            raise SmokeError(f"invalid smoke settings in {path}: {exc}") from exc


class Results:
    """Append-only PASS, FAIL, and NOTE ledger."""

    def __init__(self, path: Path, echo: bool = True) -> None:
        self.path = path
        self.echo = echo
        self.failures = 0

    def record(self, status: str, message: str) -> None:
        normalized = status.upper()
        if normalized not in {"PASS", "FAIL", "NOTE"}:
            raise ValueError(f"invalid result status: {status}")
        line = f"{normalized}: {message}"
        self.path.parent.mkdir(parents=True, exist_ok=True)
        with self.path.open("a", encoding="utf-8") as handle:
            handle.write(line + "\n")
        if self.echo:
            print(line)
        if normalized == "FAIL":
            self.failures += 1

    def pass_(self, message: str) -> None:
        self.record("PASS", message)

    def fail(self, message: str) -> None:
        self.record("FAIL", message)

    def note(self, message: str) -> None:
        self.record("NOTE", message)


@dataclass(frozen=True)
class KeyValue:
    """One YAML mapping key and its source line."""

    path: tuple[str, ...]
    value: str
    line: int


class ConfigEditor:
    """Small YAML mapping editor that preserves comments and unrelated text.

    This does not implement YAML. It edits only known scalar mapping paths in
    MagicTools' configuration shape. That keeps the smoke tooling dependency
    free while avoiding a whole-document rewrite.
    """

    _KEY = re.compile(r"^(?P<indent>\s*)(?P<key>[A-Za-z_][A-Za-z0-9_]*):(?:\s*(?P<value>.*))?$")

    def __init__(self, path: Path) -> None:
        self.path = path

    def read_text(self) -> str:
        try:
            return self.path.read_text(encoding="utf-8")
        except OSError as exc:
            raise SmokeError(f"cannot read configuration {self.path}: {exc}") from exc

    def write_text(self, text: str) -> None:
        try:
            self.path.write_text(text, encoding="utf-8")
            self.path.chmod(0o600)
        except OSError as exc:
            raise SmokeError(f"cannot write configuration {self.path}: {exc}") from exc

    def mapping(self) -> dict[tuple[str, ...], KeyValue]:
        values: dict[tuple[str, ...], KeyValue] = {}
        stack: list[tuple[int, str]] = []
        for number, line in enumerate(self.read_text().splitlines(), start=1):
            if not line.strip() or line.lstrip().startswith("#"):
                continue
            match = self._KEY.match(line)
            if not match:
                continue
            indent = len(match.group("indent").expandtabs(2))
            while stack and stack[-1][0] >= indent:
                stack.pop()
            path = tuple(item[1] for item in stack) + (match.group("key"),)
            values[path] = KeyValue(path, (match.group("value") or "").strip(), number)
            stack.append((indent, match.group("key")))
        return values

    def get(self, path: Iterable[str]) -> str | None:
        value = self.mapping().get(tuple(path))
        return None if value is None else value.value

    def set(self, path: Iterable[str], value: str) -> None:
        target = tuple(path)
        values = self.mapping()
        entry = values.get(target)
        if entry is None:
            raise SmokeError(f"configuration key {'.'.join(target)} is absent from {self.path}")
        lines = self.read_text().splitlines(keepends=True)
        index = entry.line - 1
        original = lines[index].rstrip("\r\n")
        newline = "\n" if lines[index].endswith("\n") else ""
        match = self._KEY.match(original)
        if match is None:
            raise SmokeError(f"configuration key {'.'.join(target)} is not an editable scalar")
        trailing_comment = ""
        comment_index = original.find(" #")
        if comment_index >= 0:
            trailing_comment = original[comment_index:]
        indent = match.group("indent")
        key = match.group("key")
        lines[index] = f"{indent}{key}: {value}{trailing_comment}{newline}"
        self.write_text("".join(lines))

    def remove(self, path: Iterable[str]) -> bool:
        target = tuple(path)
        entry = self.mapping().get(target)
        if entry is None:
            return False
        lines = self.read_text().splitlines(keepends=True)
        del lines[entry.line - 1]
        self.write_text("".join(lines))
        return True

    def has(self, path: Iterable[str]) -> bool:
        return tuple(path) in self.mapping()


def changed_keys(before: Path, after: Path) -> set[tuple[str, ...]]:
    """Return scalar mapping paths whose values differ between two files."""

    before_values = ConfigEditor(before).mapping()
    after_values = ConfigEditor(after).mapping()
    changed: set[tuple[str, ...]] = set()
    for path in before_values.keys() | after_values.keys():
        old = before_values.get(path)
        new = after_values.get(path)
        if old is None or new is None or old.value != new.value:
            changed.add(path)
    return changed


def redact_sensitive_yaml_lines(text: str) -> str:
    """Redact credential values in a unified diff before it reaches a terminal."""

    pattern = re.compile(
        r"^(?P<prefix>[+-]\s*)(?:api_key|thinking_api_key|embedding_api_key):(?:\s*).*$",
        re.MULTILINE,
    )
    return pattern.sub(lambda match: f"{match.group('prefix')}<sensitive-value>: <redacted>", text)


def unified_diff(before: Path, after: Path, *, before_name: str | None = None, after_name: str | None = None) -> str:
    """Return a unified diff without invoking an external diff command."""

    old = before.read_text(encoding="utf-8").splitlines(keepends=True)
    new = after.read_text(encoding="utf-8").splitlines(keepends=True)
    diff = "".join(
        difflib.unified_diff(
            old,
            new,
            fromfile=before_name or str(before),
            tofile=after_name or str(after),
        )
    )
    return redact_sensitive_yaml_lines(diff)


def run_command(
    argv: list[str],
    *,
    env: dict[str, str] | None = None,
    cwd: Path | None = None,
    timeout: float = 120.0,
    input_text: str | None = None,
) -> subprocess.CompletedProcess[str]:
    """Run one command from an argument list, never through a shell."""

    try:
        return subprocess.run(
            argv,
            capture_output=True,
            text=True,
            env=env,
            cwd=cwd,
            timeout=timeout,
            input=input_text,
            check=False,
        )
    except FileNotFoundError as exc:
        raise SmokeError(f"command not found: {argv[0]}") from exc
    except subprocess.TimeoutExpired as exc:
        raise SmokeError(f"command timed out after {timeout:g}s: {shlex.join(argv)}") from exc


def run_in_pty(
    argv: list[str],
    *,
    input_text: str,
    env: dict[str, str] | None = None,
    cwd: Path | None = None,
    timeout: float = 60.0,
    prompt_contains: str | None = None,
) -> subprocess.CompletedProcess[str]:
    """Run one command with a controlling pseudo-terminal and scripted input.

    ``pty.fork`` gives the child a controlling terminal, which MagicTools'
    keyboard-based confirmation prompt requires. The child belongs to this
    process and is stopped only if it does not exit.
    """

    try:
        import pty
    except ImportError as exc:
        raise SmokeError("pseudo-terminal support is unavailable on this host") from exc

    pid, master = pty.fork()
    if pid == 0:
        try:
            if cwd is not None:
                os.chdir(cwd)
            if env is None:
                os.execv(argv[0], argv)
            os.execve(argv[0], argv, env)
        except (OSError, ValueError) as exc:
            print(f"exec failed: {exc}", flush=True)
        os._exit(127)

    output = bytearray()
    try:
        deadline = time.monotonic() + timeout
        sent_input = False
        while True:
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                tail = output.decode("utf-8", errors="replace")[-1000:]
                raise SmokeError(
                    f"command timed out after {timeout:g}s: {shlex.join(argv)}; terminal output: {tail}"
                )
            readable, _, _ = select.select([master], [], [], min(0.2, remaining))
            if readable:
                try:
                    chunk = os.read(master, 65536)
                except OSError as exc:
                    if exc.errno == errno.EIO:
                        chunk = b""
                    else:
                        raise
                if not chunk:
                    _, status = os.waitpid(pid, 0)
                    returncode = os.waitstatus_to_exitcode(status)
                    return subprocess.CompletedProcess(argv, returncode, output.decode("utf-8", errors="replace"), "")
                output.extend(chunk)
            if not sent_input and prompt_contains is not None:
                visible = output.decode("utf-8", errors="replace")
                if prompt_contains.lower() in visible.lower():
                    os.write(master, input_text.encode("utf-8"))
                    sent_input = True
            elif not sent_input and prompt_contains is None:
                time.sleep(0.75)
                os.write(master, input_text.encode("utf-8"))
                sent_input = True
            waited, status = os.waitpid(pid, os.WNOHANG)
            if waited == pid:
                try:
                    chunk = os.read(master, 65536)
                except OSError as exc:
                    if exc.errno != errno.EIO:
                        raise
                else:
                    output.extend(chunk)
                returncode = os.waitstatus_to_exitcode(status)
                return subprocess.CompletedProcess(argv, returncode, output.decode("utf-8", errors="replace"), "")
    finally:
        try:
            os.close(master)
        except OSError:
            pass
        try:
            waited, _ = os.waitpid(pid, os.WNOHANG)
            if waited == 0:
                os.kill(pid, signal.SIGTERM)
                try:
                    os.waitpid(pid, 0)
                except ChildProcessError:
                    pass
        except ChildProcessError:
            pass


def stop_process(process: subprocess.Popen[object], *, grace: float = 5.0, process_group: bool = False) -> None:
    """Stop a child process started by this tool, escalating only as needed.

    ``process_group`` is used only for children started with ``start_new_session``.
    It never targets a process group this tool did not create.
    """

    if process.poll() is not None:
        return

    def send(sig: int) -> None:
        if process_group and os.name != "nt":
            try:
                os.killpg(process.pid, sig)
                return
            except ProcessLookupError:
                return
        try:
            process.send_signal(sig)
        except ProcessLookupError:
            pass

    send(signal.SIGTERM)
    try:
        process.wait(timeout=grace)
    except subprocess.TimeoutExpired:
        send(signal.SIGKILL)
        try:
            process.wait(timeout=grace)
        except subprocess.TimeoutExpired:
            pass


def wait_for_health(url: str, *, timeout: float) -> None:
    """Wait for a loopback HTTP health endpoint to answer successfully."""

    import urllib.error
    import urllib.request

    deadline = time.monotonic() + timeout
    last_error = "no response"
    while time.monotonic() < deadline:
        try:
            with urllib.request.urlopen(url, timeout=1.0) as response:
                if 200 <= response.status < 300:
                    return
                last_error = f"HTTP {response.status}"
        except (urllib.error.URLError, TimeoutError, OSError) as exc:
            last_error = str(exc)
        time.sleep(0.25)
    raise SmokeError(f"health endpoint {url} did not become healthy within {timeout:g}s: {last_error}")


def wait_for_text(path: Path, needle: str, *, timeout: float) -> str:
    """Wait until a file contains text, then return the matching lines."""

    deadline = time.monotonic() + timeout
    needle_lower = needle.lower()
    while time.monotonic() < deadline:
        try:
            text = path.read_text(encoding="utf-8", errors="replace")
        except FileNotFoundError:
            text = ""
        matches = [line for line in text.splitlines() if needle_lower in line.lower()]
        if matches:
            return "\n".join(matches[-5:])
        time.sleep(0.25)
    raise SmokeError(f"{path} did not contain {needle!r} within {timeout:g}s")


def secret_env_value(variable: str, path: Path | None = None) -> str:
    """Read one named value from the operator's secret environment file.

    The file is parsed as assignments, never sourced as shell code. The value is
    returned to the caller and is never printed.
    """

    selected = (path or (Path.home() / ".config" / "secrets" / "env")).expanduser()
    try:
        lines = selected.read_text(encoding="utf-8").splitlines()
    except OSError as exc:
        raise SmokeError(f"cannot read secret environment file {selected}: {exc}") from exc
    for raw in lines:
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        if line.startswith("export "):
            line = line[len("export "):].lstrip()
        name, separator, raw_value = line.partition("=")
        if not separator or name.strip() != variable:
            continue
        words = shlex.split(raw_value, posix=True)
        if len(words) != 1:
            raise SmokeError(f"secret environment entry for {variable} is not one shell-safe value")
        return words[0]
    raise SmokeError(f"secret environment file {selected} has no value for {variable}")


def source_config_path(home: Path | None = None, platform_name: str | None = None) -> Path:
    """Return the default live configuration path for the current platform."""

    selected_home = (home or Path.home()).expanduser()
    selected_platform = platform_name or sys.platform
    relative = CONFIG_RELATIVE_PATHS.get(selected_platform)
    if relative is None:
        raise SmokeError(f"no default MagicTools configuration path for platform {selected_platform!r}")
    return selected_home / relative


def backup_files(config_dir: Path) -> list[Path]:
    """Return timestamped configuration backups in deterministic order."""

    return sorted(config_dir.glob("config.yaml.*.bak"), key=lambda path: (path.stat().st_mtime_ns, path.name))


def owner_only_mode(path: Path) -> bool | None:
    """Return owner-only POSIX status, or None where POSIX modes do not apply."""

    if os.name == "nt":
        return None
    return stat.S_IMODE(path.stat().st_mode) == 0o600


def signal_name(number: int) -> str:
    """Return a readable signal name for diagnostics."""

    try:
        return signal.Signals(number).name
    except ValueError:
        return str(number)
