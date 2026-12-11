"""Tests for the MagicTools smoke-test deployment command."""

from __future__ import annotations

import json
import subprocess
import sys
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPTS = Path(__file__).resolve().parents[2]
PACKAGE = SCRIPTS / "magictools_smoke"
for path in (SCRIPTS, PACKAGE):
    if str(path) not in sys.path:
        sys.path.insert(0, str(path))

import deploy


class DeployTests(unittest.TestCase):
    def test_no_build_deployment_populates_isolated_testbed(self) -> None:
        with TemporaryDirectory() as directory:
            root = Path(directory)
            repo = root / "repo"
            repo.mkdir()
            (repo / ".git").mkdir()
            self._write_git_head(repo)
            source = root / "source.yaml"
            source.write_text("configuration:\n  intelligence:\n    provider: gemini\n", encoding="utf-8")
            testbed_root = root / "testbed"

            status = deploy.main(
                [
                    "--testbed",
                    str(testbed_root),
                    "--repo",
                    str(repo),
                    "--source-config",
                    str(source),
                    "--no-build",
                ]
            )
            self.assertEqual(status, 0)
            self.assertEqual((testbed_root / "config" / "config.yaml").read_text(encoding="utf-8"), source.read_text(encoding="utf-8"))
            self.assertEqual((testbed_root / "config" / "servers.yaml").read_text(encoding="utf-8"), "servers: []\n")
            self.assertEqual((testbed_root / "config" / "tool_overrides.yaml").read_text(encoding="utf-8"), "overrides: {}\n")
            self.assertTrue((testbed_root / "tools" / "run_smokes.py").is_file())
            self.assertTrue((testbed_root / "MANUAL.md").is_file())
            self.assertEqual((testbed_root / "results.txt").read_text(encoding="utf-8"), "")
            manifest = json.loads((testbed_root / "manifest.json").read_text(encoding="utf-8"))
            self.assertEqual(manifest["removed_legacy_shell_scripts"], [])

    def test_deployment_removes_legacy_shell_scripts(self) -> None:
        with TemporaryDirectory() as directory:
            root = Path(directory)
            repo = root / "repo"
            repo.mkdir()
            (repo / ".git").mkdir()
            self._write_git_head(repo)
            source = root / "source.yaml"
            source.write_text("configuration: {}\n", encoding="utf-8")
            testbed_root = root / "testbed"
            testbed_root.mkdir()
            for name in deploy.LEGACY_SHELL_SCRIPTS:
                (testbed_root / name).write_text("legacy\n", encoding="utf-8")

            status = deploy.main(
                [
                    "--testbed",
                    str(testbed_root),
                    "--repo",
                    str(repo),
                    "--source-config",
                    str(source),
                    "--no-build",
                ]
            )
            self.assertEqual(status, 0)
            for name in deploy.LEGACY_SHELL_SCRIPTS:
                self.assertFalse((testbed_root / name).exists())
            manifest = json.loads((testbed_root / "manifest.json").read_text(encoding="utf-8"))
            self.assertEqual(sorted(manifest["removed_legacy_shell_scripts"]), sorted(deploy.LEGACY_SHELL_SCRIPTS))

    @staticmethod
    def _write_git_head(repo: Path) -> None:
        commands = [
            ["git", "init", "--quiet"],
            ["git", "config", "user.email", "smoke@example.invalid"],
            ["git", "config", "user.name", "Smoke Test"],
        ]
        for command in commands:
            result = subprocess.run(command, cwd=repo, capture_output=True, text=True, check=False)
            if result.returncode != 0:
                raise unittest.SkipTest("git is unavailable")
        (repo / "tracked.txt").write_text("tracked\n", encoding="utf-8")
        for command in (
            ["git", "add", "tracked.txt"],
            ["git", "commit", "--quiet", "-m", "fixture"],
        ):
            result = subprocess.run(command, cwd=repo, capture_output=True, text=True, check=False)
            if result.returncode != 0:
                raise unittest.SkipTest("git cannot create the fixture commit")


if __name__ == "__main__":
    unittest.main()
