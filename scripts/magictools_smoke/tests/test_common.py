"""Unit tests for the MagicTools smoke-test helpers."""

from __future__ import annotations

import sys
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPTS = Path(__file__).resolve().parents[2]
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from magictools_smoke.common import (
    ConfigEditor,
    Results,
    SmokeSettings,
    Testbed,
    changed_keys,
    owner_only_mode,
    redact_sensitive_yaml_lines,
    unified_diff,
)

SAMPLE = """# operator comment
configuration:
  intelligence:
    provider: gemini
    model: gemini-2.5-flash
    api_key: old-secret
    vector_enabled: true
  maxResponseTokens: 5000
"""


class ConfigEditorTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temp = TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.path = Path(self.temp.name) / "config.yaml"
        self.path.write_text(SAMPLE, encoding="utf-8")
        self.editor = ConfigEditor(self.path)

    def test_mapping_finds_nested_paths(self) -> None:
        mapping = self.editor.mapping()
        self.assertEqual(
            mapping[("configuration", "intelligence", "provider")].value,
            "gemini",
        )
        self.assertEqual(mapping[("configuration", "maxResponseTokens")].value, "5000")

    def test_set_preserves_comments_and_unrelated_lines(self) -> None:
        self.editor.set(("configuration", "intelligence", "provider"), "openai")
        text = self.path.read_text(encoding="utf-8")
        self.assertIn("# operator comment", text)
        self.assertIn('provider: openai', text)
        self.assertIn('model: gemini-2.5-flash', text)
        self.assertIn("maxResponseTokens: 5000", text)

    def test_remove_reports_absence(self) -> None:
        target = ("configuration", "intelligence", "api_key")
        self.assertTrue(self.editor.remove(target))
        self.assertFalse(self.editor.remove(target))
        self.assertNotIn("api_key:", self.path.read_text(encoding="utf-8"))

    def test_changed_keys_reports_only_scalar_changes(self) -> None:
        before = Path(self.temp.name) / "before.yaml"
        before.write_text(SAMPLE, encoding="utf-8")
        self.editor.set(("configuration", "intelligence", "provider"), "openai")
        changed = changed_keys(before, self.path)
        self.assertIn(("configuration", "intelligence", "provider"), changed)
        self.assertNotIn(("configuration", "intelligence", "model"), changed)
        self.assertNotIn(("configuration", "maxResponseTokens"), changed)


class RedactionTests(unittest.TestCase):
    def test_credential_diff_lines_are_redacted(self) -> None:
        diff = redact_sensitive_yaml_lines("+    api_key: super-secret\n-    thinking_api_key: old-secret\n")
        self.assertNotIn("super-secret", diff)
        self.assertNotIn("old-secret", diff)
        self.assertIn("<redacted>", diff)

    def test_unified_diff_uses_python_implementation(self) -> None:
        with TemporaryDirectory() as directory:
            root = Path(directory)
            before = root / "before.yaml"
            after = root / "after.yaml"
            before.write_text(SAMPLE, encoding="utf-8")
            after.write_text(SAMPLE.replace("gemini-2.5-flash", "gpt-5.2"), encoding="utf-8")
            diff = unified_diff(before, after)
            self.assertIn("gpt-5.2", diff)
            self.assertIn("gemini-2.5-flash", diff)


class ResultsTests(unittest.TestCase):
    def test_results_are_appended(self) -> None:
        with TemporaryDirectory() as directory:
            path = Path(directory) / "results.txt"
            results = Results(path, echo=False)
            results.pass_("one")
            results.note("two")
            results.fail("three")
            self.assertEqual(results.failures, 1)
            self.assertEqual(
                path.read_text(encoding="utf-8"),
                "PASS: one\nNOTE: two\nFAIL: three\n",
            )


class SettingsTests(unittest.TestCase):
    def test_settings_load(self) -> None:
        with TemporaryDirectory() as directory:
            path = Path(directory) / "defaults.json"
            path.write_text(
                '{"ide_port": 1, "llm_port": 2, "health_timeout_seconds": 3, '
                '"restart_notice_timeout_seconds": 4}',
                encoding="utf-8",
            )
            settings = SmokeSettings.load(path)
            self.assertEqual(settings.ide_port, 1)
            self.assertEqual(settings.llm_port, 2)
            self.assertEqual(settings.health_timeout_seconds, 3.0)
            self.assertEqual(settings.restart_notice_timeout_seconds, 4.0)


class TestbedTests(unittest.TestCase):
    def test_testbed_paths_stay_under_root(self) -> None:
        with TemporaryDirectory() as directory:
            root = (Path(directory) / "smoke").resolve()
            testbed = Testbed.resolve(root=root, repo=root)
            self.assertEqual(testbed.config, root / "config" / "config.yaml")
            self.assertEqual(testbed.binary, root / "bin" / "mcp-server-magictools")
            self.assertEqual(testbed.database, root / "db")

    def test_owner_only_mode_reflects_file_mode(self) -> None:
        with TemporaryDirectory() as directory:
            path = Path(directory) / "file"
            path.write_text("x", encoding="utf-8")
            path.chmod(0o600)
            if owner_only_mode(path) is not None:
                self.assertTrue(owner_only_mode(path))
            path.chmod(0o644)
            if owner_only_mode(path) is not None:
                self.assertFalse(owner_only_mode(path))


if __name__ == "__main__":
    unittest.main()
