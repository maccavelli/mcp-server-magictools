"""A loopback stand-in for the LLM providers the configure wizard reaches (0045-MADR H3).

It answers, on 127.0.0.1 at a port of the system's choosing, the requests go-llmprovider-sdk v1.35.0 sends
(0045-PLAN execution record, Phase 0 step 3):

* Ollama, at a base URL with a path prefix: GET <base>/api/version (the wizard's endpoint check,
  catalog.ValidateOllamaURLWith), GET <base>/api/tags (the listing: {"models": [{"name", "digest",
  "capabilities", "modified_at"}]}) and POST <base>/api/show (one model's details: {"capabilities",
  "model_info"});
* Together AI, at <base>/v1: GET <base>/v1/models, a bare JSON array of {"id", "type", ...} whose "chat" entries
  are listed, sent with "Authorization: Bearer <key>"; a request without one of the case's sentinel keys is
  refused with 401.

Each case serves a model name that only its listing holds (smoke-stub-<case>), so a wizard that fell back to a
static catalog cannot pick it (0045-MADR R3). Every request is recorded with its path and whether it carried a
sentinel key. Anything else is answered 404, and recorded.
"""

from __future__ import annotations

import json
import threading
from dataclasses import dataclass
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

OLLAMA_VERSION = {"version": "0.30.0"}
MODIFIED_AT = "2026-12-01T00:00:00Z"


@dataclass(frozen=True)
class Request:
    method: str
    path: str
    key_seen: bool


@dataclass
class Route:
    kind: str
    models: list[str]
    keys: frozenset[str]


class ProviderStub:
    """The stub server: add routes by path prefix, then read what was asked of it."""

    def __init__(self) -> None:
        self._routes: dict[str, Route] = {}
        self._requests: list[Request] = []
        self._lock = threading.Lock()
        self._server: ThreadingHTTPServer | None = None
        self._thread: threading.Thread | None = None

    def start(self) -> str:
        stub = self

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self) -> None:  # noqa: N802 - http.server's name
                stub._handle(self, "GET")

            def do_POST(self) -> None:  # noqa: N802 - http.server's name
                stub._handle(self, "POST")

            def log_message(self, format: str, *args: object) -> None:  # noqa: A002 - http.server's name
                return

        self._server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self._server.daemon_threads = True
        self._thread = threading.Thread(target=self._server.serve_forever, name="provider-stub", daemon=True)
        self._thread.start()
        return self.base

    def stop(self) -> None:
        if self._server is not None:
            self._server.shutdown()
            self._server.server_close()
            self._server = None

    @property
    def base(self) -> str:
        assert self._server is not None
        return f"http://127.0.0.1:{self._server.server_address[1]}"

    def url(self, prefix: str) -> str:
        return self.base + prefix

    def add_ollama(self, prefix: str, models: list[str]) -> str:
        with self._lock:
            self._routes[prefix.rstrip("/")] = Route("ollama", list(models), frozenset())
        return self.url(prefix)

    def add_together(self, prefix: str, models: list[str], *, key: str) -> str:
        with self._lock:
            self._routes[prefix.rstrip("/")] = Route("together", list(models), frozenset({key}))
        return self.url(prefix) + "/v1"

    def requests(self) -> list[Request]:
        with self._lock:
            return list(self._requests)

    def saw(self, path: str) -> bool:
        return any(r.path == path for r in self.requests())

    def clear(self) -> None:
        with self._lock:
            self._requests.clear()

    # --- serving ----------------------------------------------------------------------------------------

    def _match(self, path: str) -> tuple[Route | None, str]:
        with self._lock:
            for prefix, route in sorted(self._routes.items(), key=lambda item: -len(item[0])):
                if path == prefix or path.startswith(prefix + "/"):
                    return route, path[len(prefix):]
        return None, path

    def _handle(self, handler: BaseHTTPRequestHandler, method: str) -> None:
        path = handler.path.split("?", 1)[0]
        length = int(handler.headers.get("Content-Length") or 0)
        if length:
            handler.rfile.read(length)
        route, rest = self._match(path)
        auth = handler.headers.get("Authorization", "")
        key = auth[len("Bearer "):] if auth.startswith("Bearer ") else ""
        key_seen = route is not None and key in route.keys
        with self._lock:
            self._requests.append(Request(method, path, key_seen))
        status, body = self._answer(route, method, rest, key_seen)
        payload = json.dumps(body).encode("utf-8") if body is not None else b""
        handler.send_response(status)
        handler.send_header("Content-Type", "application/json")
        handler.send_header("Content-Length", str(len(payload)))
        handler.end_headers()
        handler.wfile.write(payload)

    @staticmethod
    def _answer(route: Route | None, method: str, rest: str, key_seen: bool) -> tuple[int, object]:
        if route is None:
            return 404, {"error": "no route"}
        if route.kind == "ollama":
            if method == "GET" and rest == "/api/version":
                return 200, OLLAMA_VERSION
            if method == "GET" and rest == "/api/tags":
                return 200, {"models": [
                    {"name": m, "digest": f"sha256:{i:064x}", "capabilities": ["completion", "tools"],
                     "modified_at": MODIFIED_AT}
                    for i, m in enumerate(route.models, start=1)
                ]}
            if method == "POST" and rest == "/api/show":
                return 200, {"capabilities": ["completion", "tools"], "model_info": {"general.architecture": "llama",
                                                                                     "llama.context_length": 131072}}
            return 404, {"error": "unknown ollama path"}
        if route.kind == "together":
            if method == "GET" and rest == "/v1/models":
                if not key_seen:
                    return 401, {"error": {"message": "invalid api key"}}
                return 200, [{"id": m, "type": "chat", "display_name": m, "context_length": 131072}
                             for m in route.models]
            return 404, {"error": "unknown together path"}
        return 404, {"error": "unknown route"}
