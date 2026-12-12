"""Tests for ci_smokes.py's core (0045-MADR H1, I1, I2, I4, I5, R1, R5, W1, C4): the environment allowlist,
the escape check, the fixtures, the discovery ports, the case list per OS, the output form and exit codes,
and the floor check.

The P2 cases here are env-allowlist, env-win32, no-escape-win32, fixture-loopback-only, discover-ports,
case-list-per-os, smoke5-not-listed, listed-not-run, output-form, exit-cannot-run, python-floor, smoke1 and
version. No binary of this module runs: the version case runs a fake program written into a temporary
directory, and smoke1 reads only the rendered fixtures.
"""

from __future__ import annotations

import io
import os
import socket
import sys
import textwrap
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPTS = Path(__file__).resolve().parents[2]
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from magictools_smoke import ci_smokes, common  # noqa: E402

ALL_WIZARD_AND_SERVE = {
    "version", "smoke1", "smoke2", "smoke2-no-terminal", "smoke3-fast", "smoke3-thinking", "smoke3-embedding",
    "smoke3-backplane", "smoke4", "smoke4-no-endpoint", "smoke6-wizard", "smoke6-serve", "smoke7",
    "smoke7-no-terminal", "smoke8", "smoke9",
}
WINDOWS = {"version", "smoke1", "smoke2-no-terminal", "smoke6-serve", "smoke7-no-terminal", "smoke8", "smoke9"}


class EnvironmentTests(unittest.TestCase):
    def build(self, root: Path, parent: dict[str, str], platform: str, **extra: str) -> dict[str, str]:
        return common.child_environment(
            case_root=root,
            config_dir=root / "config",
            ide_port=48099,
            llm_port=48098,
            proxy_url="http://127.0.0.1:9",
            platform=platform,
            parent=parent,
            extra=extra,
        )

    def test_env_allowlist(self) -> None:
        """env-allowlist: nothing outside the allowlist is inherited; HOME and temp stay in the case."""
        with TemporaryDirectory() as directory:
            root = Path(directory) / "case"
            parent = {"PATH": "/usr/bin:/bin", "HOME": "/home/real", "SMOKE_LEAK_API_KEY": "real-key",
                      "TOGETHER_API_KEY": "real-together", "XDG_CONFIG_HOME": "/home/real/.config",
                      "MCP_MAGIC_TOOLS_CONFIG": "/home/real/x.yaml", "NO_PROXY": "*"}
            env = self.build(root, parent, "linux", TOGETHER_API_KEY="smoke-sentinel-together")
            self.assertNotIn("SMOKE_LEAK_API_KEY", env)
            self.assertNotIn("XDG_CONFIG_HOME", env)
            self.assertNotIn("MCP_MAGIC_TOOLS_CONFIG", env)
            self.assertEqual(env["TOGETHER_API_KEY"], "smoke-sentinel-together")
            self.assertEqual(env["PATH"], "/usr/bin:/bin")
            for key in ("HOME", "TMPDIR", "TMP", "TEMP", "MCP_MAGIC_TOOLS_CONFIG_DIR"):
                self.assertTrue(Path(env[key]).is_relative_to(root), (key, env[key]))
            self.assertEqual(env["TERM"], "xterm-256color")
            self.assertEqual(env["LANG"], "C.UTF-8")
            self.assertEqual(env["MCP_ENDPOINT_IDE_PORT"], "48099")
            self.assertEqual(env["MCP_ENDPOINT_LLM_PORT"], "48098")
            # I4: every other host goes to the sink; loopback is never proxied by Go.
            self.assertEqual(env["HTTPS_PROXY"], "http://127.0.0.1:9")
            self.assertEqual(env["HTTP_PROXY"], "http://127.0.0.1:9")
            self.assertEqual(env["NO_PROXY"], "")
            allowed = set(common.CHILD_ENV_KEYS) | {"TOGETHER_API_KEY"}
            self.assertLessEqual(set(env), allowed)

    def test_env_extra_refuses_a_real_value(self) -> None:
        """A case's extra variable is a sentinel or a magictools setting, never a real value."""
        with TemporaryDirectory() as directory:
            with self.assertRaises(common.SmokeError):
                self.build(Path(directory), {"PATH": "/bin"}, "linux", TOGETHER_API_KEY="real-key")

    def test_env_win32(self) -> None:
        """env-win32: the Windows variables, with USERPROFILE, APPDATA and LOCALAPPDATA inside the case."""
        with TemporaryDirectory() as directory:
            root = Path(directory) / "case"
            parent = {"PATH": "C:\\Windows", "SYSTEMROOT": "C:\\Windows", "WINDIR": "C:\\Windows",
                      "COMSPEC": "C:\\Windows\\system32\\cmd.exe", "PATHEXT": ".COM;.EXE",
                      "USERPROFILE": "C:\\Users\\real", "APPDATA": "C:\\Users\\real\\AppData\\Roaming",
                      "LOCALAPPDATA": "C:\\Users\\real\\AppData\\Local", "OPENAI_API_KEY": "real"}
            env = self.build(root, parent, "win32")
            for key in ("SYSTEMROOT", "WINDIR", "COMSPEC", "PATHEXT"):
                self.assertEqual(env[key], parent[key])
            for key in ("USERPROFILE", "APPDATA", "LOCALAPPDATA", "HOME"):
                self.assertTrue(Path(env[key]).is_relative_to(root), (key, env[key]))
            self.assertNotIn("OPENAI_API_KEY", env)


class NoEscapeTests(unittest.TestCase):
    def test_no_escape_host(self) -> None:
        """no-escape on the host OS: a default directory under the real home is reported."""
        with TemporaryDirectory() as directory:
            home = Path(directory)
            platform = sys.platform if sys.platform in common.CONFIG_RELATIVE_PATHS else "linux"
            paths = ci_smokes.real_default_paths(platform, {}, home)
            self.assertEqual(ci_smokes.escaped(paths), [])
            paths[0].mkdir(parents=True)
            self.assertEqual(ci_smokes.escaped(paths), [paths[0]])

    def test_no_escape_win32(self) -> None:
        """no-escape-win32: with a fake win32 environment, %APPDATA%'s directory is the one checked."""
        with TemporaryDirectory() as directory:
            root = Path(directory)
            parent = {"APPDATA": str(root / "roaming"), "LOCALAPPDATA": str(root / "local"),
                      "USERPROFILE": str(root / "profile")}
            paths = ci_smokes.real_default_paths("win32", parent, root / "profile")
            self.assertEqual(ci_smokes.escaped(paths), [])
            target = root / "roaming" / "mcp-server-magictools"
            target.mkdir(parents=True)
            self.assertEqual(ci_smokes.escaped(paths), [target])


class FixtureTests(unittest.TestCase):
    def test_fixture_loopback_only(self) -> None:
        """fixture-loopback-only: every URL in the rendered fixtures is the loopback stub's."""
        for name in ci_smokes.FIXTURE_FILES:
            text = ci_smokes.render_fixture(name, "http://127.0.0.1:1234").decode("utf-8")
            self.assertEqual(ci_smokes.nonloopback_urls(text), [], name)
        self.assertEqual(ci_smokes.nonloopback_urls("api_url: https://api.together.ai/v1\n"),
                         ["https://api.together.ai/v1"])
        self.assertEqual(ci_smokes.nonloopback_urls("api_url: http://localhost:11434\n"), [])

    def test_fixture_has_what_r1_names(self) -> None:
        text = ci_smokes.render_fixture("config.yaml", "http://127.0.0.1:1234").decode("utf-8")
        self.assertIn("#", text)
        for key in ci_smokes.UNKNOWN_KEYS:
            self.assertIn(key, text)
        self.assertNotIn("{stub}", text)
        self.assertIn("http://127.0.0.1:1234", text)

    def test_smoke1(self) -> None:
        """smoke1 (R1): the rendered files are byte-identical, with comments and both unknown keys."""
        with TemporaryDirectory() as directory:
            ctx = ci_smokes.Context.for_unit_test(Path(directory), stub_url="http://127.0.0.1:1234")
            ci_smokes.case_smoke1(ctx)


class DiscoverPortsTests(unittest.TestCase):
    def test_discover_ports(self) -> None:
        """discover-ports: the SDK's seven ports, 11434 first, are the ones checked; a listener is found.

        The listener is on a free port passed in, so the test never depends on what this host runs on 11434.
        """
        self.assertEqual(ci_smokes.DISCOVER_PORTS, (11434, 9931, 8080, 8000, 1337, 5001, 1234))
        listener = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        listener.bind(("127.0.0.1", 0))
        listener.listen(1)
        port = listener.getsockname()[1]
        try:
            self.assertEqual(ci_smokes.open_discovery_ports((port,)), [port])
        finally:
            listener.close()
        self.assertEqual(ci_smokes.open_discovery_ports((port,)), [])


class CaseListTests(unittest.TestCase):
    def test_case_list_per_os(self) -> None:
        """case-list-per-os (W1): Linux and macOS run every case but smoke5; Windows runs W1's seven."""
        self.assertEqual(set(ci_smokes.CASE_LISTS["linux"]), ALL_WIZARD_AND_SERVE)
        self.assertEqual(set(ci_smokes.CASE_LISTS["darwin"]), ALL_WIZARD_AND_SERVE)
        self.assertEqual(set(ci_smokes.CASE_LISTS["win32"]), WINDOWS)
        for platform, names in ci_smokes.CASE_LISTS.items():
            self.assertEqual(len(names), len(set(names)), platform)
            for name in names:
                self.assertIn(name, ci_smokes.REGISTRY, (platform, name))

    def test_smoke5_not_listed(self) -> None:
        """smoke5-not-listed (R5): registered, in no OS's list, until record 0002's row E lands."""
        self.assertIn("smoke5", ci_smokes.REGISTRY)
        for platform, names in ci_smokes.CASE_LISTS.items():
            self.assertNotIn("smoke5", names, platform)


def fake_registry(outcomes: dict[str, str | None]) -> dict[str, ci_smokes.CaseSpec]:
    def make(why: str | None):
        def run(ctx: object) -> None:
            if why is not None:
                raise ci_smokes.CaseFailure(why)
        return run

    return {name: ci_smokes.CaseSpec(name, make(why)) for name, why in outcomes.items()}


class OutputTests(unittest.TestCase):
    def run_cases(self, names: list[str], registry: dict[str, ci_smokes.CaseSpec]) -> tuple[int, str]:
        out = io.StringIO()
        code = ci_smokes.run_cases(names, registry, lambda name: None, out, after=lambda name: None)
        return code, out.getvalue()

    def test_output_form(self) -> None:
        """The output form: ok <case> or FAIL <case>: <why>, every case run, exit 1 on any FAIL."""
        code, text = self.run_cases(["a", "b", "c"], fake_registry({"a": None, "b": "broken", "c": None}))
        self.assertEqual(text.splitlines(), ["ok a", "FAIL b: broken", "ok c"])
        self.assertEqual(code, 1)
        code, text = self.run_cases(["a"], fake_registry({"a": None}))
        self.assertEqual(code, 0)

    def test_listed_not_run(self) -> None:
        """A listed case that did not run is a FAIL."""
        code, text = self.run_cases(["a", "missing"], fake_registry({"a": None}))
        self.assertIn("FAIL missing: listed but not run (not registered)", text.splitlines())
        self.assertEqual(code, 1)

    def test_any_exception_is_a_fail(self) -> None:
        """H1: a TimeoutExpired or ValueError out of one case is that case's FAIL line; later cases still run."""
        import subprocess

        def boom(exc: Exception):
            def run(ctx: object) -> None:
                raise exc
            return run

        registry = fake_registry({"c": None})
        registry["a"] = ci_smokes.CaseSpec("a", boom(subprocess.TimeoutExpired(["pty"], 5)))
        registry["b"] = ci_smokes.CaseSpec("b", boom(ValueError("bad value")))
        code, text = self.run_cases(["a", "b", "c"], registry)
        lines = text.splitlines()
        self.assertEqual(len(lines), 3, text)
        self.assertTrue(lines[0].startswith("FAIL a: TimeoutExpired: "), lines)
        self.assertEqual(lines[1], "FAIL b: ValueError: bad value")
        self.assertEqual(lines[2], "ok c")
        self.assertEqual(code, 1)

    def test_exit_cannot_run(self) -> None:
        """Exit 2 when the harness cannot run: here, a --binary that does not exist."""
        with TemporaryDirectory() as directory:
            missing = str(Path(directory) / "absent")
            self.assertEqual(ci_smokes.main(["--binary", missing, "--expect-version", "1.2.3"]), 2)

    def test_python_floor(self) -> None:
        """The floor check refuses Python 3.11 and accepts 3.12."""
        self.assertIsNotNone(ci_smokes.check_floor((3, 11, 9)))
        self.assertIsNone(ci_smokes.check_floor((3, 12, 0)))
        self.assertIsNone(ci_smokes.check_floor((3, 14, 1)))


class EgressAfterTests(unittest.TestCase):
    """I4: the after hook asserts the egress sink after every case: empty, except smoke4-no-endpoint's one CONNECT."""

    class Sink:
        def __init__(self, records: list[str]) -> None:
            self._records = records

        def records(self) -> list[str]:
            return list(self._records)

    def test_sink_checked_for_every_case(self) -> None:
        """sink-after-every-case: each registered case is held to an empty sink but smoke4-no-endpoint."""
        for name in ci_smokes.REGISTRY:
            clean = self.Sink([ci_smokes.CLAUDE_LISTING_CONNECT] if name == "smoke4-no-endpoint" else [])
            self.assertIsNone(ci_smokes.make_after([], clean)(name), name)
            leaked = self.Sink(["CONNECT example.invalid:443"])
            problem = ci_smokes.make_after([], leaked)(name)
            self.assertIsNotNone(problem, name)
            self.assertIn("example.invalid", problem, name)
        wrong = self.Sink([])
        self.assertIsNotNone(ci_smokes.make_after([], wrong)("smoke4-no-endpoint"))

    def test_outbound_request_from_a_case_is_caught(self) -> None:
        """P2 plant: a case that makes an outbound request through the sink is a FAIL no-escape, exit 1."""
        import urllib.request
        from magictools_smoke.egress_sink import EgressSink

        sink = EgressSink()
        sink.start()
        self.addCleanup(sink.stop)

        def leak(ctx: object) -> None:
            opener = urllib.request.build_opener(urllib.request.ProxyHandler({"http": sink.url}))
            try:
                opener.open("http://example.invalid/leak", timeout=5)
            except OSError:
                pass  # the sink refuses with 403; the request line is what it recorded

        registry = {"leaky": ci_smokes.CaseSpec("leaky", leak), "quiet": fake_registry({"quiet": None})["quiet"]}
        out = io.StringIO()
        code = ci_smokes.run_cases(["leaky", "quiet"], registry, lambda spec: sink.clear(), out,
                                   after=ci_smokes.make_after([], sink))
        lines = out.getvalue().splitlines()
        self.assertEqual(code, 1, lines)
        self.assertIn("ok leaky", lines)
        self.assertTrue(any(l.startswith("FAIL no-escape: after leaky: ") and "example.invalid" in l for l in lines),
                        lines)


class VersionCaseTests(unittest.TestCase):
    def test_version(self) -> None:
        """version (C4): the asset's --version is the run's version; a mismatch is a FAIL."""
        with TemporaryDirectory() as directory:
            root = Path(directory)
            script = root / "fake.py"
            script.write_text(textwrap.dedent("""
                import sys
                if sys.argv[1:] == ["--version"]:
                    print("mcp-server-magictools 1.2.3")
            """), encoding="utf-8")
            ctx = ci_smokes.Context.for_unit_test(root / "case", stub_url="http://127.0.0.1:1",
                                                  binary_argv=[sys.executable, "-I", str(script)],
                                                  expect_version="1.2.3")
            ci_smokes.case_version(ctx)
            ctx = ci_smokes.Context.for_unit_test(root / "case2", stub_url="http://127.0.0.1:1",
                                                  binary_argv=[sys.executable, "-I", str(script)],
                                                  expect_version="9.9.9")
            with self.assertRaises(ci_smokes.CaseFailure):
                ci_smokes.case_version(ctx)


if __name__ == "__main__":
    unittest.main()
