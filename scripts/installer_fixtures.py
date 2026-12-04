"""Fixture release server shared by the installer tests and the release install gate.

docs/decisions/0027-MADR-make-the-installers-honour-the-canonical-release-contract.md
(D6, D10, D11). Serves a directory on 127.0.0.1 and records every path
requested, so a test can say what an installer fetched. With an ApiFixture it
also answers the GitHub release API under /api (`<base>/api/releases/latest`
and `<base>/api/releases/tags/v<X.Y.Z>`) with one release record, a chosen
status and headers, and records the Authorization header of each API request.
"""

from __future__ import annotations

import hashlib
import http.server
import json
import shutil
import socket
import threading
from collections.abc import Iterator
from contextlib import contextmanager
from dataclasses import dataclass, field
from functools import partial
from pathlib import Path
from typing import Any

PRODUCT = "mcp-server-magictools"
API_PREFIX = "/api"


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


def release_record(tag: str, assets: dict[str, str]) -> dict[str, Any]:
    """A GitHub release record for tag, immutable and published, with one uploaded asset
    per name in assets (name -> SHA-256 hex), each carrying its digest."""
    return {
        "tag_name": tag,
        "draft": False,
        "prerelease": False,
        "immutable": True,
        "assets": [{"name": name, "state": "uploaded", "digest": f"sha256:{digest}"}
                   for name, digest in assets.items()],
    }


@dataclass
class ApiFixture:
    """What the fixture API answers, and the Authorization headers it received."""

    record: dict[str, Any] | None = None
    status: int = 200
    headers: dict[str, str] = field(default_factory=dict)
    authorizations: list[str] = field(default_factory=list)


class _RecordingHandler(http.server.SimpleHTTPRequestHandler):
    """Serves files from the server's directory, answers the fixture API, and records each request path."""

    def do_GET(self) -> None:
        api: ApiFixture | None = self.server.api  # type: ignore[attr-defined]
        if api is None or not self.path.startswith(API_PREFIX + "/"):
            super().do_GET()
            return
        api.authorizations.append(self.headers.get("Authorization", ""))
        payload = api.record if api.status == 200 else {"message": f"fixture status {api.status}"}
        body = json.dumps(payload).encode("utf-8")
        self.send_response(api.status)
        for name, value in api.headers.items():
            self.send_header(name, value)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, format: str, *args: object) -> None:
        self.server.requested.append(self.path)  # type: ignore[attr-defined]


@contextmanager
def serve(root: Path, api: ApiFixture | None = None) -> Iterator[tuple[str, list[str]]]:
    """Serve root (and api, if given) on 127.0.0.1; yield the base URL and the live list of paths requested."""
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), partial(_RecordingHandler, directory=str(root)))
    server.requested = []  # type: ignore[attr-defined]
    server.api = api  # type: ignore[attr-defined]
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        yield f"http://127.0.0.1:{server.server_address[1]}", server.requested  # type: ignore[attr-defined]
    finally:
        server.shutdown()
        server.server_close()


def closed_port_url() -> str:
    """A loopback URL nothing listens on, for an unreachable API."""
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as probe:
        probe.bind(("127.0.0.1", 0))
        port = probe.getsockname()[1]
    return f"http://127.0.0.1:{port}{API_PREFIX}"
