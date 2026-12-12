"""Tests for egress_sink.py, the loopback proxy sink every child's HTTPS_PROXY and HTTP_PROXY name
(0045-MADR I4): sink-records."""

from __future__ import annotations

import socket
import sys
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[2]
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from magictools_smoke.egress_sink import EgressSink  # noqa: E402


def send(port: int, request: bytes) -> bytes:
    with socket.create_connection(("127.0.0.1", port), timeout=5) as conn:
        conn.sendall(request)
        chunks = []
        while True:
            data = conn.recv(4096)
            if not data:
                break
            chunks.append(data)
    return b"".join(chunks)


class EgressSinkTests(unittest.TestCase):
    def test_sink_records(self) -> None:
        """sink-records: a CONNECT and an absolute-URL request are recorded and refused with 403."""
        sink = EgressSink()
        sink.start()
        self.addCleanup(sink.stop)
        self.assertTrue(sink.url.startswith("http://127.0.0.1:"), sink.url)
        reply = send(sink.port, b"CONNECT api.anthropic.com:443 HTTP/1.1\r\nHost: api.anthropic.com:443\r\n\r\n")
        self.assertTrue(reply.startswith(b"HTTP/1.1 403"), reply)
        reply = send(sink.port, b"GET http://example.invalid/v1/models HTTP/1.1\r\nHost: example.invalid\r\n\r\n")
        self.assertTrue(reply.startswith(b"HTTP/1.1 403"), reply)
        self.assertEqual(sink.records(), ["CONNECT api.anthropic.com:443", "GET http://example.invalid/v1/models"])
        sink.clear()
        self.assertEqual(sink.records(), [])


if __name__ == "__main__":
    unittest.main()
