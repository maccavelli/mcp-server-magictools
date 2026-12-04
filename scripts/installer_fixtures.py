"""Fixture release server shared by the installer tests and the release install gate.

docs/decisions/0027-MADR-make-the-installers-honour-the-canonical-release-contract.md
(D6, D10). Serves a directory on 127.0.0.1 and records every path requested,
so a test can say what an installer fetched.
"""

from __future__ import annotations

import hashlib
import http.server
import shutil
import threading
from collections.abc import Iterator
from contextlib import contextmanager
from functools import partial
from pathlib import Path

PRODUCT = "mcp-server-magictools"


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1 << 20), b""):
            digest.update(chunk)
    return digest.hexdigest()


class ShellNotFound(Exception):
    """The requested PowerShell is not on PATH."""


def powershell_argv(shell: str, script: Path) -> list[str]:
    """The argument list that runs script under shell (pwsh or powershell)."""
    exe = shutil.which(shell)
    if not exe:
        raise ShellNotFound(f"{shell} is not on PATH")
    return [exe, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", str(script)]


class _RecordingHandler(http.server.SimpleHTTPRequestHandler):
    """Serves files from the server's directory and records each request path."""

    def log_message(self, format: str, *args: object) -> None:
        self.server.requested.append(self.path)  # type: ignore[attr-defined]


@contextmanager
def serve(root: Path) -> Iterator[tuple[str, list[str]]]:
    """Serve root on 127.0.0.1; yield the base URL and the live list of paths requested."""
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), partial(_RecordingHandler, directory=str(root)))
    server.requested = []  # type: ignore[attr-defined]
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        yield f"http://127.0.0.1:{server.server_address[1]}", server.requested  # type: ignore[attr-defined]
    finally:
        server.shutdown()
        server.server_close()
