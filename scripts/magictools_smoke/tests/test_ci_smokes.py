"""Tests for ci_smokes.py's core (0045-MADR H1, I1, I2, I4, I5, R1, R5, W1, C4): the environment allowlist,
the escape check, the fixtures, the discovery ports, the case list per OS, the output form and exit codes,
and the floor check.

The P2 cases here are env-allowlist, env-win32, no-escape-win32, fixture-loopback-only, discover-ports,
case-list-per-os, smoke5-not-listed, listed-not-run, output-form, exit-cannot-run, python-floor, smoke1 and
version. No binary of this module runs: the version case runs a fake program written into a temporary
directory, and smoke1 reads only the rendered fixtures.
"""

from __future__ import annotations

import contextlib
import io
import os
import socket
import sys
import textwrap
import threading
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import mock

SCRIPTS = Path(__file__).resolve().parents[2]
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))
HERE = Path(__file__).resolve().parent
if str(HERE) not in sys.path:
    sys.path.insert(0, str(HERE))

from magictools_smoke import ci_smokes, common  # noqa: E402
import live_fakes  # noqa: E402
from live_fakes import (  # noqa: E402
    FakeChatServer, FakeOllama, FakeWizard, free_port, model, reap_serve, serve_record, write_fake_serve)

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
        """Exit 2 when the harness cannot run: here, a --binary that does not exist.

        F2: stdout is captured and the FAIL harness line asserted, so the unit-test step's log holds no FAIL line
        that is not a failure."""
        with TemporaryDirectory() as directory:
            missing = str(Path(directory) / "absent")
            out = io.StringIO()
            with contextlib.redirect_stdout(out):
                code = ci_smokes.main(["--binary", missing, "--expect-version", "1.2.3"])
            self.assertEqual(code, 2)
            self.assertIn(f"FAIL harness: --binary {missing} is not a file", out.getvalue().splitlines())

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
            except OSError as exc:  # the sink refuses with 403; the request line is what it recorded
                getattr(exc, "close", lambda: None)()  # an HTTPError holds the reply open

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


# --- pass 5: local mode, blocked and the live-provider family (0045-MADR L4, L18, L20b to L20n, W2, F2) ---------

ALLOWED_LIVE_REQUESTS = {("GET", "/api/version"), ("GET", "/api/tags"), ("POST", "/api/show")}
DEFAULT_PORT_STANDIN = 0  # set per test: a fake's port stands in for 11434, which these tests never contact


def closed_port() -> int:
    """A loopback port on which nothing listens (bound and released)."""
    return free_port()


def live_tree(root: Path) -> list[Path]:
    """A temporary "live" tree: a configuration directory with its files and db/, and a cache directory."""
    config, cache = root / "live" / "config", root / "live" / "cache"
    (config / "db").mkdir(parents=True)
    cache.mkdir(parents=True)
    (config / "config.yaml").write_text("configuration: {}\n", encoding="utf-8")
    (config / "db" / "000001.vlog").write_bytes(b"\x00" * 64)
    (cache / "mcp-server-magictools.log").write_text("{}\n", encoding="utf-8")
    return [config, cache]


class EmptySink:
    def records(self) -> list[str]:
        return []


class LocalModeTests(unittest.TestCase):
    """L4: --live-snapshot compares the live paths with the gate's manifest instead of requiring them absent."""

    def test_no_escape_local(self) -> None:
        """no-escape-local: an unchanged live tree passes; a case that writes into it is FAIL no-escape."""
        with TemporaryDirectory() as directory:
            paths = live_tree(Path(directory))
            manifest = ci_smokes.snapshot_manifest(paths)
            self.assertIsNone(ci_smokes.escape_problem(paths, manifest), "an unchanged tree must pass")
            after = ci_smokes.make_after(paths, EmptySink(), manifest)
            self.assertIsNone(after("smoke1"))
            (paths[0] / "db" / "000002.vlog").write_bytes(b"x")
            problem = after("smoke1")
            self.assertIsNotNone(problem, "a file added to the live tree must be reported")
            self.assertIn("000002.vlog", problem)
            (paths[0] / "db" / "000002.vlog").unlink()
            (paths[1] / "mcp-server-magictools.log").write_text("{}\n{}\n", encoding="utf-8")
            self.assertIn("mcp-server-magictools.log", ci_smokes.escape_problem(paths, manifest) or "")

    def test_no_escape_ci_unchanged(self) -> None:
        """no-escape-ci-unchanged: with no manifest an existing default path still refuses, as in CI."""
        with TemporaryDirectory() as directory:
            paths = live_tree(Path(directory))
            problem = ci_smokes.escape_problem(paths, None)
            self.assertIsNotNone(problem)
            self.assertIn(str(paths[0]), problem)
            self.assertIsNotNone(ci_smokes.make_after(paths, EmptySink())("smoke1"))
            self.assertIsNone(ci_smokes.escape_problem([Path(directory) / "absent"], None))

    def test_manifest_format(self) -> None:
        """The manifest the gate writes and the harness reads: format, entries, links not followed, absent roots."""
        with TemporaryDirectory() as directory:
            root = Path(directory)
            paths = live_tree(root)
            outside = root / "outside.txt"
            outside.write_text("never read through the link", encoding="utf-8")
            if ci_smokes.POSIX:
                (paths[0] / "link").symlink_to(outside)
            auth = root / "cache-root" / "magictools_auth.json"
            manifest = ci_smokes.snapshot_manifest([*paths, auth])
            self.assertEqual(manifest["format"], ci_smokes.MANIFEST_FORMAT)
            saved = root / "manifest.json"
            ci_smokes.write_manifest(manifest, saved)
            loaded = ci_smokes.load_manifest(saved)
            self.assertEqual(loaded, manifest)
            roots = {r["path"]: r for r in loaded["roots"]}
            self.assertFalse(roots[str(auth)]["present"])
            entries = {e["path"]: e for e in roots[str(paths[0])]["entries"]}
            self.assertEqual(entries["."]["type"], "dir")
            self.assertEqual(entries["db/000001.vlog"]["size"], 64)
            self.assertEqual(len(entries["config.yaml"]["sha256"]), 64)
            self.assertIn("mtime_ns", entries["config.yaml"])
            if ci_smokes.POSIX:
                self.assertEqual(entries["link"]["type"], "symlink")
                self.assertEqual(entries["link"]["target"], str(outside))
                self.assertNotIn("sha256", entries["link"])
            self.assertEqual(ci_smokes.manifest_missing(loaded, paths), [])
            self.assertEqual(ci_smokes.manifest_missing(loaded, [root / "other"]), [root / "other"])
            bad = root / "bad.json"
            bad.write_text('{"format": "something-else", "roots": []}', encoding="utf-8")
            with self.assertRaises(common.SmokeError):
                ci_smokes.load_manifest(bad)

    def test_manifest_entries_validated(self) -> None:
        """manifest-entries (N1): an entry that is not an object, lacks a field or has one of the wrong type is a
        SmokeError from load_manifest, and the harness exits 2 on it."""
        good = {"path": "a", "type": "file", "size": 1, "mtime_ns": 2}
        bad_entries = ["not-an-object", 7, None, {"type": "file", "size": 1, "mtime_ns": 2},
                       {**good, "path": 3}, {**good, "type": None}, {**good, "size": "1"},
                       {**good, "mtime_ns": None}, {**good, "target": 5}, {**good, "sha256": 5}]
        with TemporaryDirectory() as directory:
            root = Path(directory)
            for entry in [good, *bad_entries]:
                manifest = {"format": ci_smokes.MANIFEST_FORMAT,
                            "roots": [{"path": str(root / "r"), "present": True, "entries": [entry]}]}
                saved = root / "m.json"
                ci_smokes.write_manifest(manifest, saved)
                if entry is good:
                    self.assertEqual(ci_smokes.load_manifest(saved), manifest)
                    continue
                with self.assertRaises(common.SmokeError, msg=repr(entry)):
                    ci_smokes.load_manifest(saved)
                out = io.StringIO()
                with contextlib.redirect_stdout(out):
                    code = ci_smokes.main(["--binary", sys.executable, "--expect-version", "1",
                                           "--live-snapshot", str(saved)])
                self.assertEqual(code, 2, (entry, out.getvalue()))
                self.assertIn("malformed", out.getvalue())

    def test_escape_vanishing_file(self) -> None:
        """escape-vanishing (N1): a file that disappears while the live tree is walked is a reported problem, not
        a traceback."""
        with TemporaryDirectory() as directory:
            paths = live_tree(Path(directory))
            manifest = ci_smokes.snapshot_manifest(paths)
            real = ci_smokes._entry

            def vanishing(path: Path, rel: str, hashes: bool) -> dict[str, object]:
                if rel == "config.yaml":
                    raise FileNotFoundError(2, "vanished", str(path))
                return real(path, rel, hashes)

            with mock.patch.object(ci_smokes, "_entry", vanishing):
                problem = ci_smokes.escape_problem(paths, manifest)
            self.assertIsNotNone(problem)
            self.assertIn("vanished", problem)

    def test_local_flags_need_live_snapshot(self) -> None:
        """--live-endpoint, --live-timeout and a live case are local mode's (L20c): refused without the flag."""
        with TemporaryDirectory() as directory:
            missing = str(Path(directory) / "absent")
            base = ["--binary", missing, "--expect-version", "1.2.3"]
            for extra in (["--live-endpoint", "http://127.0.0.1:1"], ["--live-timeout", "200"],
                          ["--only", "live-call"]):
                out = io.StringIO()
                with contextlib.redirect_stdout(out):
                    code = ci_smokes.main(base + extra)
                self.assertEqual(code, 2, extra)
                self.assertNotIn("is not a file", out.getvalue(), extra)
            out = io.StringIO()
            with contextlib.redirect_stdout(out):
                code = ci_smokes.main(base + ["--live-snapshot", str(Path(directory) / "m.json"),
                                              "--live-endpoint", "http://192.0.2.1:11434"])
            self.assertEqual(code, 2)
            self.assertIn("loopback", out.getvalue())

    def test_live_flag_no_abbrev(self) -> None:
        """live-flag-no-abbrev: an abbreviated --live-snap is refused by argparse (exit 2), so the contract
        check's literal --live-snapshot match cannot be dodged."""
        with TemporaryDirectory() as directory:
            missing = str(Path(directory) / "absent")
            err = io.StringIO()
            with contextlib.redirect_stderr(err), contextlib.redirect_stdout(io.StringIO()):
                with self.assertRaises(SystemExit) as raised:
                    ci_smokes.main(["--binary", missing, "--expect-version", "1.2.3", "--live-snap",
                                    str(Path(directory) / "m.json")])
            self.assertEqual(raised.exception.code, 2)
            self.assertIn("--live-snap", err.getvalue())


def fake_serve_ctx(root: Path, **behaviour: object) -> ci_smokes.Context:
    script = write_fake_serve(root / "fake", **behaviour)
    return ci_smokes.Context.for_unit_test(root / "case", stub_url="http://127.0.0.1:9",
                                           binary_argv=[sys.executable, "-I", str(script)],
                                           ide_port=free_port(), llm_port=free_port())


class CasePathTests(unittest.TestCase):
    """L18 and W2: what a scratch serve derives from its environment stays inside its case directory."""

    def test_auth_file_in_case(self) -> None:
        """auth-file-in-case (L18): a serve case's magictools_auth.json is inside its case directory, whatever
        XDG_RUNTIME_DIR the parent has (here a temporary directory standing in for it)."""
        with TemporaryDirectory() as directory:
            root = Path(directory)
            outside = root / "parent-runtime"
            outside.mkdir()
            with mock.patch.dict(os.environ, {"XDG_RUNTIME_DIR": str(outside)}):
                ctx = fake_serve_ctx(root)
                ctx.install_fixtures()
                with ci_smokes.Served(ctx):
                    pass
            record = serve_record(ctx.root)
            auth = Path(record["auth_path"]).resolve()
            self.assertTrue(auth.is_relative_to(ctx.root), auth)
            self.assertTrue(auth.is_file())
            self.assertEqual(list(outside.iterdir()), [])

    @unittest.skipUnless(os.name == "posix", "the socket path is POSIX's (W2)")
    def test_socket_in_case(self) -> None:
        """socket-in-case (W2): a serve case's TMPDIR, and so magictools.sock, is inside its case directory."""
        with TemporaryDirectory() as directory:
            root = Path(directory)
            outside = root / "parent-tmp"
            outside.mkdir()
            with mock.patch.dict(os.environ, {"TMPDIR": str(outside)}):
                ctx = fake_serve_ctx(root)
                ctx.install_fixtures()
                with ci_smokes.Served(ctx):
                    pass
            record = serve_record(ctx.root)
            self.assertTrue(Path(record["socket_path"]).resolve().is_relative_to(ctx.root), record["socket_path"])
            self.assertTrue(Path(record["env"]["TMPDIR"]).resolve().is_relative_to(ctx.root))


class RedirectTests(unittest.TestCase):
    def test_redirect_holds_text(self) -> None:
        """redirect-holds (L20b): a loopback endpoint other than the stub's in the transcript is reported."""
        stub = "http://127.0.0.1:43210"
        self.assertIsNone(ci_smokes.redirect_problem(f"endpoint: {stub}/smoke3-fast\n", stub))
        self.assertIsNone(ci_smokes.redirect_problem("endpoint: http://localhost:43210/x\n", stub))
        for text in ("Ollama (local) endpoint: http://localhost:11434", "at 127.0.0.1:8080 found",
                     "http://127.0.0.1/v1"):
            self.assertIsNotNone(ci_smokes.redirect_problem(text, stub), text)

    @unittest.skipUnless(os.name == "posix", "pty is POSIX only (W1)")
    def test_redirect_holds_fake_child(self) -> None:
        """redirect-holds (L20b): a fake child under a terminal that prints the Ollama default endpoint FAILs."""
        from magictools_smoke.pty_session import PtySession

        stub = "http://127.0.0.1:43210"
        for printed, bad in (("Ollama (local) endpoint: http://localhost:11434", True),
                             (f"Ollama (local) endpoint: {stub}/case", False)):
            session = PtySession([sys.executable, "-I", "-c", f"print({printed!r})"], env={"PATH": os.defpath})
            session.start()
            try:
                session.wait()
            finally:
                session.stop()
            problem = ci_smokes.redirect_problem(session.cleaned(), stub)
            if bad:
                self.assertIsNotNone(problem, printed)
                self.assertIn("localhost:11434", problem)
            else:
                self.assertIsNone(problem, printed)


def wizard_spec(name: str = "smoke2") -> ci_smokes.CaseSpec:
    return ci_smokes.CaseSpec(name, lambda ctx: None, wizard=True)


class BlockedTests(unittest.TestCase):
    """L20f: locally a listener on a discovery port blocks each deterministic wizard case; in CI it is I5's FAIL."""

    def setUp(self) -> None:
        self.listener = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        self.listener.bind(("127.0.0.1", 0))
        self.listener.listen(4)
        self.port = self.listener.getsockname()[1]
        self.addCleanup(self.listener.close)

    def run_gated(self, local: bool, registry: dict[str, ci_smokes.CaseSpec]) -> tuple[int, list[str]]:
        out = io.StringIO()

        def make_context(spec: ci_smokes.CaseSpec) -> None:
            ci_smokes.discovery_gate(spec, local=local, ports_fn=lambda: ci_smokes.open_discovery_ports((self.port,)),
                                     out=out)

        code = ci_smokes.run_cases(list(registry), registry, make_context, out, after=lambda name: None)
        return code, out.getvalue().splitlines()

    def test_blocked_not_ok(self) -> None:
        """blocked-not-ok: a blocked case prints blocked, never ok, and the run exits 1."""
        code, lines = self.run_gated(True, {"smoke2": wizard_spec()})
        self.assertEqual(lines, [f"blocked smoke2: discover-ports {self.port}; waits for go-llmprovider-sdk 0102 "
                                 "and L20's redirect"])
        self.assertEqual(code, 1)

    def test_blocked_local_only(self) -> None:
        """blocked-local-only: without --live-snapshot the listener is FAIL discover-ports (I5), never blocked;
        a non-wizard case and a live case are not gated."""
        registry = {"smoke2": wizard_spec(), "smoke8": ci_smokes.CaseSpec("smoke8", lambda ctx: None),
                    "live-x": ci_smokes.CaseSpec("live-x", lambda ctx: None, wizard=True, live=True)}
        code, lines = self.run_gated(False, registry)
        self.assertIn(f"FAIL discover-ports: [{self.port}]", lines)
        self.assertTrue(any(line.startswith("FAIL smoke2: not run") for line in lines), lines)
        self.assertFalse(any(line.startswith("blocked") for line in lines), lines)
        self.assertIn("ok smoke8", lines)
        self.assertIn("ok live-x", lines)
        self.assertEqual(code, 1)
        code, lines = self.run_gated(True, {"smoke8": registry["smoke8"], "live-x": registry["live-x"]})
        self.assertEqual(lines, ["ok smoke8", "ok live-x"])


class LiveDetectTests(unittest.TestCase):
    """L20c, L20i, L20j: detection, and when the family runs at all. The default port is always a stand-in."""

    def test_live_detect(self) -> None:
        """live-detect: a fake Ollama on a free port given as --live-endpoint is detected, with its listing."""
        ollama = FakeOllama([model("small", 100, "completion")])
        self.addCleanup(ollama.close)
        detection = ci_smokes.detect_live(ports=(closed_port(),), endpoints=[ollama.url])
        self.assertEqual([t.url for t in detection.found], [ollama.url])
        self.assertEqual(detection.found[0].port, ollama.port)
        self.assertGreaterEqual(detection.found[0].millis, 0)
        self.assertEqual([m["name"] for m in detection.found[0].models], ["small"])
        self.assertLessEqual(set(ollama.requests), ALLOWED_LIVE_REQUESTS)

    def test_live_skip_not_ok(self) -> None:
        """live-skip-not-ok: no server: a skip line per live case, never ok, and the run does not fail."""
        port = closed_port()
        family = ci_smokes.prepare_live(local=True, platform="darwin", ports=(port,), endpoints=[],
                                        default_port=port, call_timeout=180.0, out=io.StringIO())
        out = io.StringIO()
        code = ci_smokes.run_cases(list(ci_smokes.LIVE_CASES), ci_smokes.REGISTRY,
                                   lambda spec: _live_only_ctx(family), out, after=lambda name: None)
        lines = out.getvalue().splitlines()
        self.assertEqual(lines, [f"skip {name}: no Ollama on 127.0.0.1 at {port}" for name in ci_smokes.LIVE_CASES])
        self.assertEqual(code, 0)

    def test_live_not_in_ci(self) -> None:
        """live-not-in-ci: a fake Ollama present and no --live-snapshot: no family, and nothing asked of it."""
        ollama = FakeOllama([model("small", 100, "completion")])
        self.addCleanup(ollama.close)
        family = ci_smokes.prepare_live(local=False, platform="darwin", ports=(ollama.port,), endpoints=[ollama.url],
                                        default_port=ollama.port, call_timeout=180.0, out=io.StringIO())
        self.assertIsNone(family)
        self.assertEqual(ollama.requests, [])
        for platform in ("linux", "darwin", "win32"):
            self.assertFalse(set(ci_smokes.LIVE_CASES) & set(ci_smokes.CASE_LISTS[platform]), platform)

    def test_live_windows_skip(self) -> None:
        """live-windows-skip: on Windows every live case is skip: no pty on Windows."""
        ollama = FakeOllama([model("small", 100, "completion")])
        self.addCleanup(ollama.close)
        family = ci_smokes.prepare_live(local=True, platform="win32", ports=(ollama.port,), endpoints=[],
                                        default_port=ollama.port, call_timeout=180.0, out=io.StringIO())
        out = io.StringIO()
        code = ci_smokes.run_cases(list(ci_smokes.LIVE_CASES), ci_smokes.REGISTRY,
                                   lambda spec: _live_only_ctx(family), out, after=lambda name: None)
        self.assertEqual(out.getvalue().splitlines(),
                         [f"skip {name}: no pty on Windows" for name in ci_smokes.LIVE_CASES])
        self.assertEqual(code, 0)
        self.assertEqual(ollama.requests, [])

    def test_live_nondefault(self) -> None:
        """live-nondefault (L20i): an Ollama only on a non-default port is detected and skipped until L20a."""
        ollama = FakeOllama([model("small", 100, "completion")])
        self.addCleanup(ollama.close)
        default = closed_port()
        out = io.StringIO()
        family = ci_smokes.prepare_live(local=True, platform="darwin", ports=(default,), endpoints=[ollama.url],
                                        default_port=default, call_timeout=180.0, out=out)
        self.assertEqual(family.skip_reason, f"{ollama.url} is not the default endpoint; waits for L20a")
        self.assertEqual([t.url for t in family.detection.found], [ollama.url])
        self.assertLessEqual(set(ollama.requests), ALLOWED_LIVE_REQUESTS)

    def test_live_other_server(self) -> None:
        """live-other-server (L20j): a Chat Completions server with no /api/version is a note, never exercised."""
        chat = FakeChatServer()
        self.addCleanup(chat.close)
        out = io.StringIO()
        family = ci_smokes.prepare_live(local=True, platform="darwin", ports=(chat.port,), endpoints=[],
                                        default_port=chat.port, call_timeout=180.0, out=out)
        self.assertIn(f"note live: {chat.port} answers but is not Ollama; not exercised", out.getvalue().splitlines())
        self.assertEqual(family.detection.found, [])
        self.assertTrue(family.skip_reason.startswith("no Ollama on 127.0.0.1 at "), family.skip_reason)
        self.assertLessEqual(set(chat.requests), {("GET", "/api/version"), ("GET", "/v1/models")})

    def test_live_no_models(self) -> None:
        """live-no-models (L20g): a listing with no model, or only an embedding model, skips every live case."""
        for models in ([], [model("nomic-embed-text", 10, "embedding")]):
            ollama = FakeOllama(models)
            self.addCleanup(ollama.close)
            family = ci_smokes.prepare_live(local=True, platform="darwin", ports=(ollama.port,), endpoints=[],
                                            default_port=ollama.port, call_timeout=180.0, out=io.StringIO())
            self.assertIsNone(family.model, models)
            self.assertEqual(family.skip_reason,
                             f"Ollama at {ollama.url} lists no chat model; a pull needs the owner")
            self.assertLessEqual(set(ollama.requests), ALLOWED_LIVE_REQUESTS)

    def test_live_smallest_model(self) -> None:
        """live-smallest-model (L20l): the smallest chat model by size, not the first listed."""
        models = [model("big", 900, "completion"), model("embed", 5, "embedding"), model("small", 100, "completion")]
        self.assertEqual(ci_smokes.choose_model(models)["name"], "small")

    def test_live_thinking_model_choice(self) -> None:
        """live-thinking-model (L20m b), the choice: a larger plain model before a smaller thinking one; the
        smallest thinking model when there is no plain one."""
        models = [model("think", 50, "completion", "thinking"), model("plain", 500, "completion")]
        self.assertEqual(ci_smokes.choose_model(models)["name"], "plain")
        self.assertEqual(ci_smokes.choose_model([model("t2", 90, "completion", "thinking"),
                                                 model("t1", 60, "completion", "thinking")])["name"], "t1")

    def test_live_requests_allowlist_detection(self) -> None:
        """live-requests-allowlist (L20l), detection: only GET /api/version and GET /api/tags, listing or not."""
        for models in ([], [model("small", 100, "completion")]):
            ollama = FakeOllama(models)
            self.addCleanup(ollama.close)
            ci_smokes.prepare_live(local=True, platform="darwin", ports=(ollama.port,), endpoints=[],
                                   default_port=ollama.port, call_timeout=180.0, out=io.StringIO())
            self.assertTrue(ollama.requests, models)
            self.assertLessEqual(set(ollama.requests), ALLOWED_LIVE_REQUESTS, ollama.requests)

    def test_live_requests_allowlist_slow_version(self) -> None:
        """live-requests-allowlist (L20l), no reply: a live Ollama whose /api/version does not answer in time gets
        that one request and nothing else (no /v1/models probe); the family's outcome is L20c's "no reply" skip."""
        ollama = FakeOllama([model("small", 100, "completion")], delay=2.0)
        self.addCleanup(ollama.close)
        out = io.StringIO()
        family = ci_smokes.prepare_live(local=True, platform="darwin", ports=(ollama.port,), endpoints=[],
                                        default_port=ollama.port, call_timeout=180.0, out=out, timeout=0.3)
        __import__("time").sleep(0.2)
        self.assertEqual(ollama.requests, [("GET", "/api/version")])
        self.assertEqual(family.detection.found, [])
        self.assertEqual(family.detection.notes, [])
        self.assertTrue(family.skip_reason.startswith("no Ollama on 127.0.0.1 at "), family.skip_reason)

    def test_http_errors_closed(self) -> None:
        """http-error-closed (N4): an HTTP error reply's body is closed by detection and by the live call."""
        import urllib.error

        def failing(code: int) -> tuple[io.BytesIO, mock.Mock]:
            body = io.BytesIO(b'{"error": "x"}')
            error = urllib.error.HTTPError("http://127.0.0.1:9/x", code, "x", {}, body)  # type: ignore[arg-type]
            return body, mock.Mock(side_effect=error)

        body, opener = failing(404)
        with mock.patch.object(ci_smokes._DIRECT, "open", opener):
            self.assertEqual(ci_smokes._get_json("http://127.0.0.1:9/x", 1.0), (404, None))
        self.assertTrue(body.closed, "_get_json left the HTTPError open")
        body, opener = failing(503)
        family = ci_smokes.LiveFamily(detection=ci_smokes.Detection([], [], []), skip_reason=None, call_timeout=5.0)
        ctx = ci_smokes.Context.__new__(ci_smokes.Context)
        ctx.llm_port = 9
        with mock.patch.object(ci_smokes._DIRECT, "open", opener):
            self.assertEqual(family._post(ctx, "t"), (503, b'{"error": "x"}'))
        self.assertTrue(body.closed, "_post left the HTTPError open")

    def test_live_detect_bounded(self) -> None:
        """live-slow (L20h), detection: a server slower than the bound is not waited for."""
        ollama = FakeOllama([model("small", 100, "completion")], delay=3.0)
        self.addCleanup(ollama.close)
        started = __import__("time").monotonic()
        detection = ci_smokes.detect_live(ports=(), endpoints=[ollama.url], timeout=0.5)
        self.assertEqual(detection.found, [])
        self.assertLess(__import__("time").monotonic() - started, 2.5)
        self.assertEqual(ci_smokes.DETECT_TIMEOUT, 2.0)


@unittest.skipUnless(os.name == "posix", "pty is POSIX only (W1)")
class KeepEvidenceTests(unittest.TestCase):
    """L15a (B2): under keep, a failing case's rendered fixtures and cleaned transcript are written to its case
    directory, and never the auth file or a token."""

    TOKEN = "smoke-secret-token-1234"

    def run_failing(self, *, keep: bool) -> tuple[ci_smokes.Context, list[str]]:
        directory = TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        ctx = ci_smokes.Context.for_unit_test(Path(directory.name) / "case", stub_url="http://127.0.0.1:9")
        ctx.keep = keep

        def fail(c: ci_smokes.Context) -> None:
            c.install_fixtures()
            auth = c.root / "run" / ci_smokes.AUTH_FILE
            auth.parent.mkdir(parents=True, exist_ok=True)
            auth.write_text('{"llm_token": "%s"}' % self.TOKEN, encoding="utf-8")
            from magictools_smoke.pty_session import PtySession

            session = PtySession([sys.executable, "-I", "-c",
                                  f"print('wizard line one'); print('token', {self.TOKEN!r})"],
                                 env={"PATH": os.defpath})
            session.start()
            c.sessions.append(session)
            self.addCleanup(session.stop)
            session.wait()
            raise ci_smokes.CaseFailure("the case failed on purpose")

        out = io.StringIO()
        code = ci_smokes.run_cases(["failing"], {"failing": ci_smokes.CaseSpec("failing", fail, wizard=True)},
                                   lambda spec: ctx, out, after=lambda name: None)
        self.assertEqual(code, 1)
        return ctx, out.getvalue().splitlines()

    def test_keep_writes_evidence(self) -> None:
        """keep-writes-evidence: the rendered fixtures and the transcript exist in the case directory."""
        ctx, lines = self.run_failing(keep=True)
        self.assertEqual(lines, ["FAIL failing: the case failed on purpose"])
        evidence = ctx.root / ci_smokes.EVIDENCE_DIR
        for name in ci_smokes.FIXTURE_FILES:
            written = evidence / f"{ci_smokes.EVIDENCE_RENDERED}{name}"
            self.assertEqual(written.read_bytes(), ctx.rendered[name], name)
        transcript = (evidence / ci_smokes.EVIDENCE_TRANSCRIPT).read_text(encoding="utf-8")
        self.assertIn("wizard line one", transcript)

    def test_keep_evidence_no_auth(self) -> None:
        """keep-evidence-no-auth: no auth file and no token text in any evidence file."""
        ctx, _ = self.run_failing(keep=True)
        evidence = ctx.root / ci_smokes.EVIDENCE_DIR
        files = sorted(evidence.rglob("*"))
        self.assertTrue(files)
        for path in files:
            self.assertNotEqual(path.name, ci_smokes.AUTH_FILE)
            if path.is_file():
                self.assertNotIn(self.TOKEN, path.read_text(encoding="utf-8"), path.name)
        self.assertIn("<redacted>", (evidence / ci_smokes.EVIDENCE_TRANSCRIPT).read_text(encoding="utf-8"))

    def test_no_keep_no_evidence(self) -> None:
        """Without keep nothing is written."""
        ctx, _ = self.run_failing(keep=False)
        self.assertFalse((ctx.root / ci_smokes.EVIDENCE_DIR).exists())


def _live_only_ctx(family: object) -> ci_smokes.Context:
    ctx = ci_smokes.Context.__new__(ci_smokes.Context)
    ctx.live = family
    return ctx


class LiveFamilyTests(unittest.TestCase):
    """L20d, L20e, L20h, L20l, L20m, L20n: the four live cases against a fake Ollama, a scripted wizard and a fake
    serve, in a temporary case directory."""

    def run_family(self, models: list[dict[str, object]], *, wizard: dict[str, object] | None = None,
                   serve: dict[str, object] | None = None, call_timeout: float = 180.0,
                   names: tuple[str, ...] | None = None) -> tuple[int, list[str], FakeWizard, ci_smokes.Context,
                                                                  FakeOllama]:
        names = ci_smokes.LIVE_CASES if names is None else names
        directory = TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        ollama = FakeOllama(models)
        self.addCleanup(ollama.close)
        ctx = fake_serve_ctx(Path(directory.name), **(serve or {}))
        # N3: on every path, a hung harness included, the fake serve's process group is killed and none survives.
        # Registered after the directory's cleanup, so it runs first, while the record still exists.
        self.addCleanup(reap_serve, ctx.root)
        options = {"offered": f"http://localhost:{ollama.port}", **(wizard or {})}
        made: list[FakeWizard] = []

        def open_session(c: ci_smokes.Context) -> FakeWizard:
            made.append(FakeWizard(c.testbed.config, **options))
            return made[-1]

        family = ci_smokes.prepare_live(local=True, platform="darwin", ports=(ollama.port,), endpoints=[],
                                        default_port=ollama.port, call_timeout=call_timeout, out=io.StringIO(),
                                        open_session=open_session)
        ctx.live = family
        out = io.StringIO()
        result: list[int] = []
        runner = threading.Thread(target=lambda: result.append(ci_smokes.run_cases(
            list(names), ci_smokes.REGISTRY, lambda spec: ctx, out, after=lambda name: None)), daemon=True)
        runner.start()
        runner.join(60.0)  # the test's own bound: an unbounded wait in the harness fails here
        self.assertFalse(runner.is_alive(), f"the live family did not finish within 60 s: {out.getvalue()}")
        return result[0], out.getvalue().splitlines(), made[0] if made else None, ctx, ollama

    def test_live_four_cases(self) -> None:
        """L20d: the four cases ok; the offered endpoint kept with no Delete; the config names what was chosen."""
        code, lines, wizard, ctx, ollama = self.run_family([model("big", 900, "completion"),
                                                            model("small", 100, "completion")])
        self.assertEqual(lines, [f"ok {name}" for name in ci_smokes.LIVE_CASES])
        self.assertEqual(code, 0)
        self.assertEqual(wizard.keys_at(live_fakes.ENDPOINT_PROMPT), ["\r"], "live-discover: the pre-fill was "
                         "not kept as offered (a Delete or typed text at the endpoint prompt)")
        editor = common.ConfigEditor(ctx.testbed.config)
        self.assertEqual(ci_smokes.unquote(ci_smokes.intel(editor, "api_url")), f"http://localhost:{ollama.port}")
        self.assertEqual(ci_smokes.unquote(ci_smokes.intel(editor, "model")), "small")
        self.assertEqual(serve_record(ctx.root)["request"],
                         {"prompt": "Reply with the word ok.", "max_tokens": 16, "server_name": "smoke-live"})
        self.assertLessEqual(set(ollama.requests), ALLOWED_LIVE_REQUESTS)

    def test_live_discover_not_offered(self) -> None:
        """L20d (1), L20h: a detected server the wizard did not offer is FAIL live-discover, naming it."""
        code, lines, _, _, ollama = self.run_family([model("small", 100, "completion")], wizard={"offered": None})
        self.assertTrue(lines[0].startswith(f"FAIL live-discover: {ollama.url} answered in "), lines)
        self.assertIn("but the wizard did not offer it", lines[0])
        self.assertFalse(any(line.startswith("ok ") for line in lines), lines)
        self.assertEqual(code, 1)

    def test_live_call_status(self) -> None:
        """L20d (4): a reply status other than 200 is FAIL live-call, naming the status and quoting the reply."""
        code, lines, *_ = self.run_family([model("small", 100, "completion")], serve={"status": 503})
        self.assertEqual(lines[:3], ["ok live-discover", "ok live-models", "ok live-config"])
        self.assertTrue(lines[3].startswith("FAIL live-call: status 503"), lines)
        self.assertEqual(code, 1)

    def test_live_call_status_tmpdir_with_503(self) -> None:
        """L20d (4), N2: the status assertion does not pass on a temporary path that merely contains 503."""
        with TemporaryDirectory(prefix="x503x-") as tmp, mock.patch.dict(os.environ, {"TMPDIR": tmp}):
            code, lines, *_ = self.run_family([model("small", 100, "completion")], serve={"status": 503})
        self.assertTrue(lines[3].startswith("FAIL live-call: status 503"), lines)

    @unittest.skipUnless(os.name == "posix", "process groups are POSIX's")
    def test_reap_serve_kills_group(self) -> None:
        """reap-serve (N3): a fake serve left running (a hung harness) is killed by the cleanup, and none survives."""
        with TemporaryDirectory() as directory:
            ctx = fake_serve_ctx(Path(directory))
            ctx.install_fixtures()
            served = ci_smokes.Served(ctx).__enter__()
            pid = serve_record(ctx.root)["pid"]
            os.kill(pid, 0)  # alive
            reap_serve(ctx.root)
            with self.assertRaises(ProcessLookupError):
                os.kill(pid, 0)
            served.stop()

    def test_live_model_field(self) -> None:
        """live-model-field (L20m a): the reply's model must be ollama (fast)."""
        code, lines, *_ = self.run_family([model("small", 100, "completion")], serve={"model": "small"})
        self.assertTrue(lines[3].startswith("FAIL live-call: ") and "ollama (fast)" in lines[3], lines)
        self.assertEqual(code, 1)

    def test_live_uses_case_paths(self) -> None:
        """live-uses-case-paths (L20e): the live serve runs with the case's --config, --db and --log, its home and
        temporary directory and ports in the case, and its auth file in the case directory."""
        code, lines, _, ctx, _ = self.run_family([model("small", 100, "completion")])
        self.assertEqual(code, 0, lines)
        record = serve_record(ctx.root)
        argv = record["argv"]
        for flag, path in (("--config", ctx.testbed.config), ("--db", ctx.testbed.database),
                           ("--log", ctx.testbed.log)):
            self.assertIn(flag, argv)
            self.assertEqual(argv[argv.index(flag) + 1], str(path), flag)
        for key in ("HOME", "TMPDIR", "MCP_MAGIC_TOOLS_CONFIG_DIR"):
            self.assertTrue(Path(record["env"][key]).resolve().is_relative_to(ctx.root), key)
        self.assertEqual(record["env"]["MCP_ENDPOINT_IDE_PORT"], str(ctx.ide_port))
        self.assertEqual(record["env"]["MCP_ENDPOINT_LLM_PORT"], str(ctx.llm_port))
        self.assertTrue(Path(record["auth_path"]).resolve().is_relative_to(ctx.root))

    def test_live_slow(self) -> None:
        """live-slow (L20h): a call past the bound is FAIL live-call naming the time."""
        code, lines, *_ = self.run_family([model("small", 100, "completion")], serve={"delay": 5}, call_timeout=1.0)
        self.assertEqual(lines[3], "FAIL live-call: timed out after 1 s", lines)
        self.assertEqual(code, 1)

    def test_live_thinking_model(self) -> None:
        """live-thinking-model (L20m b): only a thinking model, and its reply text empty: skip live-call, not ok,
        not FAIL; the other three cases still run."""
        code, lines, *_ = self.run_family([model("think", 50, "completion", "thinking")], serve={"text": ""})
        self.assertEqual(lines[:3], ["ok live-discover", "ok live-models", "ok live-config"])
        self.assertEqual(lines[3], "skip live-call: think is a thinking model and returned no text; the fast tier "
                                   "sends no reasoning control")
        self.assertEqual(code, 0)
        code, lines, *_ = self.run_family([model("plain", 50, "completion")], serve={"text": ""})
        self.assertTrue(lines[3].startswith("FAIL live-call: "), lines)

    def test_live_bound_order(self) -> None:
        """live-bound-order (L20m c): the case's timeout_seconds is the harness's call bound minus 30 s."""
        code, lines, _, ctx, _ = self.run_family([model("small", 100, "completion")])
        self.assertEqual(code, 0, lines)
        recorded = int(serve_record(ctx.root)["timeout_seconds"])
        self.assertEqual(recorded, 150)
        self.assertLess(recorded, 180)

    def test_live_no_fallback(self) -> None:
        """live-no-fallback (L20m, D13): the rendered live config holds an empty fallback list, inline or block as
        the wizard wrote it, and a failed primary asks for no second model."""
        for form in ("inline", "block"):
            code, lines, _, ctx, _ = self.run_family([model("small", 100, "completion")], wizard={"fallback": form},
                                                     serve={"primary_fails": True})
            record = serve_record(ctx.root)
            self.assertEqual(record["fallback_models"], [], form)
            self.assertEqual(record["model_requests"], ["small"], form)
            self.assertEqual(common.ConfigEditor(ctx.testbed.config).get((*ci_smokes.INTEL, "fallback_models")), "[]")
            self.assertNotIn("smoke-fallback-model", ctx.testbed.config.read_text(encoding="utf-8"), form)
            self.assertTrue(lines[3].startswith("FAIL live-call: "), lines)

    def test_live_config_own_claims(self) -> None:
        """live-config-own-claims (L20n): a re-spaced comment does not fail live-config; the previous model does."""
        code, lines, *_ = self.run_family([model("small", 100, "completion")], wizard={"respace": True},
                                          names=("live-config",))
        self.assertEqual(lines, ["ok live-config"])
        code, lines, *_ = self.run_family([model("small", 100, "completion")],
                                          wizard={"save_model": "smoke-fixture-fast"}, names=("live-config",))
        self.assertTrue(lines[0].startswith("FAIL live-config: ") and "smoke-fixture-fast" in lines[0], lines)
        self.assertEqual(code, 1)

    def test_live_requests_allowlist_family(self) -> None:
        """live-requests-allowlist (L20l): the whole family sends the live server nothing outside the allowlist."""
        code, lines, _, _, ollama = self.run_family([model("small", 100, "completion")])
        self.assertTrue(ollama.requests)
        self.assertLessEqual(set(ollama.requests), ALLOWED_LIVE_REQUESTS, ollama.requests)


# 0045-MADR pass 7 (2026-12-21), rows H2f, R4c, W3 and W4: the defects the v1.7.0 tag run (CI run 50961565408) found.

# The backplane select's options as `configureBackplane` builds them (cmd/mcp-server-magictools/config.go:527-531),
# with either current state.
BACKPLANE_OPTIONS = {
    state: [f"Keep current ({state})", "Enable shared LLM backplane", "Disable shared LLM backplane"]
    for state in ("disabled", "enabled")
}

# The line the release binary printed in smoke4-no-endpoint on the tag run (Smoke (linux/amd64), CI run 50961565408),
# after the WARNING prefix: go-llmprovider-sdk v1.35.0's notice for a failed listing beside a static catalog with
# recommendations (wizard/configure.go:1218-1220).
TAG_RUN_CLAUDE_NOTICE = ("live model listing for Claude (Anthropic) is unavailable (the request failed); search covers "
                         "the built-in catalog only")


def pterm_filter_matches(filter_text: str, options: list[str]) -> list[str]:
    """The options pterm v0.12.83's select keeps for filter_text: fuzzysearch v1.1.8's RankFindFold, which keeps an
    option when the filter's characters occur in it in order, case folded (interactive_select_printer.go:281).
    pterm then sorts the kept options by edit distance to the filter, so only a filter that keeps one option
    decides the highlighted item whatever the distances are."""

    def matches(option: str) -> bool:
        rest = iter(option.casefold())
        return all(char in rest for char in filter_text.casefold())

    return [option for option in options if matches(option)]


class RecordingSession:
    """A wizard session that records every select and every awaited text; each answer succeeds."""

    def __init__(self, staged: str) -> None:
        self.staged = staged
        self.selects: list[tuple[str, str, str]] = []
        self.expected: list[object] = []

    def select(self, prompt: str, filter_text: str, label: str, timeout: float | None = None) -> None:
        self.selects.append((prompt, filter_text, label))

    def expect(self, needle: object, timeout: float | None = None) -> str:
        self.expected.append(needle)
        return needle if isinstance(needle, str) else self.staged

    def prompt(self, text: str, timeout: float | None = None) -> None:
        return

    def type_text(self, prompt: str, value: str, timeout: float | None = None) -> None:
        return

    def accept_default(self, prompt: str, timeout: float | None = None) -> None:
        return

    def confirm(self, question: str, answer: bool, timeout: float | None = None) -> None:
        return

    def send(self, keys: str) -> None:
        return

    def wait_raw(self, timeout: float | None = None) -> None:
        return

    def wait(self, timeout: float | None = None) -> int:
        return 0


class TagRunFixTests(unittest.TestCase):
    """The pass-7 rows: each case here failed on the harness as the v1.7.0 tag run met it."""

    def test_backplane_filter_unique(self) -> None:
        """select-filter-unique (H2f): smoke3-backplane's filter keeps the Enable option alone, in either state."""
        session = RecordingSession("Shared LLM Backplane staged!")
        ci_smokes.backplane_steps(session)
        chosen = [(f, label) for prompt, f, label in session.selects if prompt == "Shared LLM backplane"]
        self.assertEqual(len(chosen), 1, session.selects)
        filter_text, label = chosen[0]
        self.assertEqual(label, "Enable shared LLM backplane")
        for state, options in BACKPLANE_OPTIONS.items():
            self.assertEqual(pterm_filter_matches(filter_text, options), [label],
                             f"filter {filter_text!r} with the backplane {state}: pterm keeps more than the label, and "
                             "ranks a shorter option first")

    def test_no_endpoint_notice(self) -> None:
        """no-endpoint-notice (R4c): smoke4-no-endpoint waits for text the release binary prints on that path."""
        session = RecordingSession("Fast Tier staged!")
        ci_smokes.no_endpoint_steps(session)
        awaited = [needle for needle in session.expected if isinstance(needle, str)]
        self.assertIn(ci_smokes.STATIC_CATALOG_NOTICE, awaited)
        self.assertIn(ci_smokes.STATIC_CATALOG_NOTICE, TAG_RUN_CLAUDE_NOTICE,
                      "the awaited notice is not the line the release binary printed")
        self.assertNotIn("using the built-in catalog", awaited)

    def test_notice_sdk_pinned(self) -> None:
        """notice-sdk-pinned (R4c): the notice was read from the go-llmprovider-sdk version go.mod requires; a bump
        fails here until the notice is read again from the new version."""
        go_mod = (SCRIPTS.parent / "go.mod").read_text(encoding="utf-8")
        self.assertIn(f"\tgithub.com/maccavelli/go-llmprovider-sdk {ci_smokes.NOTICE_SDK_VERSION}\n", go_mod)

    def test_no_escape_native_paths(self) -> None:
        """no-escape-native-paths (W4): the CI refusal names each existing path in the OS's own form."""
        with TemporaryDirectory() as directory:
            paths = live_tree(Path(directory))
            self.assertEqual(ci_smokes.escape_problem(paths, None), f"{paths[0]}, {paths[1]} exist")

    @unittest.skipUnless(os.name == "nt", "the Windows path of the fake serve's reaping (W3)")
    def test_reap_serve_windows(self) -> None:
        """reap-serve-windows (W3): on Windows the cleanup stops a fake serve left running, with no process group."""
        with TemporaryDirectory() as directory:
            ctx = fake_serve_ctx(Path(directory))
            ctx.install_fixtures()
            served = ci_smokes.Served(ctx).__enter__()
            self.assertIsNone(served.process.poll(), "the fake serve is not running")
            reap_serve(ctx.root)
            served.process.wait(timeout=5)
            served.stop()


if __name__ == "__main__":
    unittest.main()
