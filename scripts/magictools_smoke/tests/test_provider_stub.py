"""Tests for provider_stub.py, the loopback provider stub (0045-MADR H3): stub-paths, stub-key-record and
stub-listing-only-model. The paths and bodies are those go-llmprovider-sdk v1.35.0 sends and reads
(0045-PLAN execution record, Phase 0 step 3)."""

from __future__ import annotations

import json
import sys
import unittest
import urllib.error
import urllib.request
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[2]
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from magictools_smoke.provider_stub import ProviderStub  # noqa: E402

SENTINEL = "smoke-sentinel-together-key"


def fetch(url: str, *, method: str = "GET", body: bytes | None = None, key: str | None = None) -> tuple[int, object]:
    request = urllib.request.Request(url, data=body, method=method)
    if key is not None:
        request.add_header("Authorization", f"Bearer {key}")
    # The stub is on loopback; no proxy may intervene.
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    try:
        with opener.open(request, timeout=5) as response:
            return response.status, json.loads(response.read() or b"null")
    except urllib.error.HTTPError as exc:
        return exc.code, None


class ProviderStubTests(unittest.TestCase):
    def setUp(self) -> None:
        self.stub = ProviderStub()
        self.stub.start()
        self.addCleanup(self.stub.stop)
        self.stub.add_ollama("/ollama-a", ["smoke-stub-fast"])
        self.stub.add_together("/together", ["smoke-stub-r5"], key=SENTINEL)

    def test_stub_paths(self) -> None:
        """stub-paths: Ollama's version, tags and show, Together's /v1/models; anything else is 404."""
        base = self.stub.url("/ollama-a")
        self.assertTrue(base.startswith("http://127.0.0.1:"), base)
        status, body = fetch(base + "/api/version")
        self.assertEqual(status, 200)
        self.assertIn("version", body)
        status, body = fetch(base + "/api/tags")
        self.assertEqual(status, 200)
        self.assertEqual([m["name"] for m in body["models"]], ["smoke-stub-fast"])
        status, body = fetch(base + "/api/show", method="POST", body=b'{"model":"smoke-stub-fast"}')
        self.assertEqual(status, 200)
        self.assertIn("capabilities", body)
        status, body = fetch(self.stub.url("/together") + "/v1/models", key=SENTINEL)
        self.assertEqual(status, 200)
        self.assertEqual([(m["id"], m["type"]) for m in body], [("smoke-stub-r5", "chat")])
        self.assertEqual(fetch(base + "/api/models")[0], 404)
        self.assertEqual(fetch(self.stub.url("/nowhere") + "/api/tags")[0], 404)
        paths = [r.path for r in self.stub.requests()]
        self.assertIn("/ollama-a/api/tags", paths)
        self.assertIn("/ollama-a/api/models", paths)
        self.assertTrue(self.stub.saw("/ollama-a/api/tags"))
        self.assertFalse(self.stub.saw("/ollama-b/api/tags"))

    def test_stub_key_record(self) -> None:
        """stub-key-record: each request records whether it carried a sentinel key; a wrong key is refused."""
        url = self.stub.url("/together") + "/v1/models"
        self.assertEqual(fetch(url)[0], 401)
        self.assertEqual(fetch(url, key="not-the-sentinel")[0], 401)
        self.assertEqual(fetch(url, key=SENTINEL)[0], 200)
        record = [(r.path, r.key_seen) for r in self.stub.requests()]
        self.assertEqual(record, [("/together/v1/models", False), ("/together/v1/models", False),
                                  ("/together/v1/models", True)])

    def test_stub_listing_only_model(self) -> None:
        """stub-listing-only-model: the listing serves the case's model name, which no static catalog holds."""
        self.stub.add_ollama("/ollama-b", ["smoke-stub-smoke4"])
        status, body = fetch(self.stub.url("/ollama-b") + "/api/tags")
        self.assertEqual(status, 200)
        self.assertEqual([m["name"] for m in body["models"]], ["smoke-stub-smoke4"])
        status, body = fetch(self.stub.url("/ollama-a") + "/api/tags")
        self.assertEqual([m["name"] for m in body["models"]], ["smoke-stub-fast"])


if __name__ == "__main__":
    unittest.main()
