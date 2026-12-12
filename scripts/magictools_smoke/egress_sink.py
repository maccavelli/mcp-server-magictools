"""A loopback proxy that refuses every request and records it (0045-MADR I4).

Every child the smoke harness starts has HTTPS_PROXY and HTTP_PROXY set to this sink and NO_PROXY empty. Go's
http.ProxyFromEnvironment never proxies a loopback host, so the provider stub is reached directly, and every other
host's request comes here, without a DNS lookup on the runner: a CONNECT host:port for HTTPS, an absolute URL for
plain HTTP. The sink records the request line and answers 403, so nothing reaches the internet, and a case can
assert exactly which hosts its child tried to reach.
"""

from __future__ import annotations

import socket
import threading

REFUSAL = b"HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"


class EgressSink:
    """The sink: start it, point children at its url, read its records."""

    def __init__(self) -> None:
        self._records: list[str] = []
        self._lock = threading.Lock()
        self._socket: socket.socket | None = None
        self._thread: threading.Thread | None = None
        self._stopping = threading.Event()

    def start(self) -> str:
        self._socket = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        self._socket.bind(("127.0.0.1", 0))
        self._socket.listen(16)
        self._socket.settimeout(0.2)
        self._thread = threading.Thread(target=self._serve, name="egress-sink", daemon=True)
        self._thread.start()
        return self.url

    @property
    def port(self) -> int:
        assert self._socket is not None
        return self._socket.getsockname()[1]

    @property
    def url(self) -> str:
        return f"http://127.0.0.1:{self.port}"

    def stop(self) -> None:
        self._stopping.set()
        if self._thread is not None:
            self._thread.join(2.0)
        if self._socket is not None:
            self._socket.close()
            self._socket = None

    def records(self) -> list[str]:
        with self._lock:
            return list(self._records)

    def clear(self) -> None:
        with self._lock:
            self._records.clear()

    def _serve(self) -> None:
        assert self._socket is not None
        while not self._stopping.is_set():
            try:
                conn, _ = self._socket.accept()
            except (TimeoutError, socket.timeout):
                continue
            except OSError:
                return
            threading.Thread(target=self._refuse, args=(conn,), daemon=True).start()

    def _refuse(self, conn: socket.socket) -> None:
        with conn:
            conn.settimeout(5.0)
            data = b""
            try:
                while b"\r\n\r\n" not in data and len(data) < 65536:
                    chunk = conn.recv(4096)
                    if not chunk:
                        break
                    data += chunk
            except OSError:
                pass
            line = data.split(b"\r\n", 1)[0].decode("latin-1", errors="replace")
            method, _, rest = line.partition(" ")
            target = rest.rsplit(" ", 1)[0] if " " in rest else rest
            if method:
                with self._lock:
                    self._records.append(f"{method} {target}")
            try:
                conn.sendall(REFUSAL)
            except OSError:
                pass
