#!/usr/bin/env python3
"""Run the automatable MagicTools smoke checks in the isolated testbed.

This is the owner's smoke-test harness for the manual smokes recorded in
0001-PLAN-make-configure-updates-lossless.md. It runs the sandbox binary only.
It never signals the live MagicTools service and never uses the live database,
configuration directory, or logs.

Every check reports one PASS, FAIL, or NOTE line in results.txt. A failed check
does not stop the remaining checks. The exit status is 1 when any check failed.

    python3 run_smokes.py
"""

from __future__ import annotations

import argparse
import shutil
import subprocess
import sys
from pathlib import Path

from common import (
    ConfigEditor,
    Results,
    SmokeError,
    SmokeSettings,
    Testbed,
    backup_files,
    owner_only_mode,
    run_command,
    run_in_pty,
    stop_process,
    wait_for_health,
    wait_for_text,
)

THINKING_KEYS = (
    "thinking_provider",
    "thinking_model",
    "thinking_api_key",
    "thinking_api_url",
    "thinking_auth_kind",
    "thinking_vendor_auth_path",
)


def intelligence_path(key: str) -> tuple[str, ...]:
    return ("configuration", "intelligence", key)


def start_server(testbed: Testbed, settings: SmokeSettings) -> subprocess.Popen[bytes]:
    """Start the sandbox server and wait for its health endpoint."""

    env = testbed.environment(ide_port=settings.ide_port, llm_port=settings.llm_port)
    # The default serve mode is stdio, which does not expose the HTTP health
    # endpoint. Service mode keeps the process on HTTP while the explicit
    # config, db, and log paths keep it isolated from the live instance.
    env["MCP_SERVICE_MODE"] = "true"
    output = testbed.serve_output.open("ab")
    try:
        process = subprocess.Popen(
            testbed.binary_argv("serve"),
            cwd=testbed.root,
            env=env,
            stdin=subprocess.PIPE,
            stdout=output,
            stderr=subprocess.STDOUT,
            start_new_session=True,
            close_fds=True,
        )
    finally:
        output.close()
    try:
        wait_for_health(
            f"http://localhost:{settings.ide_port}/health",
            timeout=settings.health_timeout_seconds,
        )
    except Exception:
        stop_process(process, process_group=True)
        raise
    return process


def smoke_1_copy(testbed: Testbed, results: Results) -> None:
    original = testbed.baselines / "original.yaml"
    text = testbed.config.read_text(encoding="utf-8")
    if "#" in text and testbed.config.read_bytes() == original.read_bytes():
        results.pass_("smoke1: live config copied, comments present, byte-identical")
    else:
        results.fail("smoke1: sandbox config missing comments or differs from live copy")


def smoke_2_exit_without_saving(testbed: Testbed, results: Results) -> None:
    before = testbed.baselines / "before-exit.yaml"
    before.write_bytes(testbed.config.read_bytes())
    before.chmod(0o600)
    results.note("smoke2: run MANUAL.md item D to exercise the interactive wizard exit path")


def smoke_4_provider_switch(testbed: Testbed, results: Results) -> None:
    editor = ConfigEditor(testbed.config)
    try:
        editor.set(intelligence_path("provider"), '"openai"')
        editor.set(intelligence_path("model"), '"gpt-5.2"')
        editor.set(intelligence_path("api_key"), '"smoke-dummy"')
        for key in ("api_url", "auth_kind", "vendor_auth_path"):
            editor.remove(intelligence_path(key))
    except SmokeError as exc:
        results.fail(f"smoke4: could not stage provider switch: {exc}")
        return
    baseline = testbed.baselines / "after-switch.yaml"
    baseline.write_bytes(testbed.config.read_bytes())
    baseline.chmod(0o600)
    results.note("smoke4: file-surface switch staged; wizard-driven stale-key check is MANUAL.md item B")


def smoke_5_secret_absent(testbed: Testbed, results: Results) -> None:
    sentinel = b"smoke-test-not-a-real-key"
    if sentinel in testbed.config.read_bytes():
        results.fail("smoke5: sentinel secret found in YAML")
    else:
        results.note("smoke5: sentinel absent; final assertion runs after MANUAL.md item A")


def smoke_6_clear_disable_restart(testbed: Testbed, results: Results) -> None:
    editor = ConfigEditor(testbed.config)
    try:
        for key in THINKING_KEYS:
            editor.remove(intelligence_path(key))
        editor.set(intelligence_path("vector_enabled"), "false")
        editor.set(intelligence_path("embedding_provider"), '""')
    except SmokeError as exc:
        results.fail(f"smoke6: could not clear thinking or disable embedding: {exc}")
        return
    if any(editor.has(intelligence_path(key)) for key in THINKING_KEYS):
        results.fail("smoke6: thinking_* keys remain after clear")
    else:
        results.pass_("smoke6a: thinking keys removed")


def smoke_9_restart_notice(testbed: Testbed, settings: SmokeSettings, results: Results) -> None:
    process = start_server(testbed, settings)
    try:
        results.pass_(f"smoke6b: isolated serve healthy on {settings.ide_port} with vector disabled")
        vector_lines = wait_for_text(
            testbed.log,
            "vector engine boot: disabled via config",
            timeout=settings.restart_notice_timeout_seconds,
        )
        results.pass_("smoke6c: isolated serve booted with the vector engine disabled")
        for line in vector_lines.splitlines():
            results.note(line)
        editor = ConfigEditor(testbed.config)
        try:
            editor.set(intelligence_path("model"), '"gpt-5.2-smoke9-edit"')
        except SmokeError as exc:
            results.fail(f"smoke9: could not edit intelligence model: {exc}")
            return
        matches = wait_for_text(
            testbed.log,
            "restart required",
            timeout=settings.restart_notice_timeout_seconds,
        )
        results.pass_("smoke9: restart-required notice logged for the intelligence edit")
        for line in matches.splitlines():
            results.note(line)
    except SmokeError as exc:
        results.fail(f"smoke6b/smoke9: isolated server check failed: {exc}")
    finally:
        if process.stdin is not None:
            try:
                process.stdin.close()
            except OSError:
                pass
        stop_process(process, process_group=True)


def smoke_7_declined_reset(testbed: Testbed, results: Results) -> None:
    before = testbed.baselines / "before-decline.yaml"
    before.write_bytes(testbed.config.read_bytes())
    before.chmod(0o600)
    env = testbed.environment(ide_port=0, llm_port=0)
    result = run_in_pty(
        testbed.binary_argv("init", "--force"),
        input_text="n",
        env=env,
        cwd=testbed.root,
        timeout=30,
        prompt_contains="Are you sure you want to proceed?",
    )
    unchanged = testbed.config.read_bytes() == before.read_bytes()
    no_backups = not backup_files(testbed.config_dir)
    if unchanged and no_backups:
        results.pass_("smoke7: declined reset left bytes identical, no backups")
        if result.returncode != 0:
            detail = " ".join(result.stdout.split())[-300:]
            results.note(
                f"smoke7: declined reset exited {result.returncode} after leaving files unchanged; "
                f"terminal output: {detail}"
            )
    else:
        results.fail(
            "smoke7: declined reset changed files or wrote backups "
            f"(exit {result.returncode}, unchanged={unchanged}, no_backups={no_backups})"
        )


def smoke_8_accepted_reset(testbed: Testbed, results: Results) -> None:
    before = testbed.baselines / "before-decline.yaml"
    env = testbed.environment(ide_port=0, llm_port=0)
    result = run_command(
        testbed.binary_argv("init", "--force", "--yes"),
        env=env,
        cwd=testbed.root,
        timeout=60,
    )
    backups = backup_files(testbed.config_dir)
    if result.returncode != 0:
        results.fail(f"smoke8: init --force --yes exited {result.returncode}")
        return
    if backups:
        results.pass_(f"smoke8a: reset wrote {len(backups)} config backup(s)")
    else:
        results.fail("smoke8a: no config backup after accepted reset")
    latest = backups[-1] if backups else None
    mode = owner_only_mode(latest) if latest is not None else None
    if mode is None:
        results.note("smoke8b: POSIX owner-only mode is not asserted on this platform")
    elif mode:
        results.pass_("smoke8b: backup mode 600")
    else:
        actual = "missing" if latest is None else oct(latest.stat().st_mode & 0o777)
        results.fail(f"smoke8b: backup mode {actual}, want 600")
    if latest is not None:
        shutil.copy2(latest, testbed.config)
        testbed.config.chmod(0o600)
        if testbed.config.read_bytes() == before.read_bytes():
            results.pass_("smoke8c: restored backup matches pre-reset bytes")
        else:
            results.fail("smoke8c: restored backup differs from pre-reset bytes")


def parse_args(argv: list[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--testbed", type=Path, default=None, help="testbed directory; default: ~/magictools-smoke")
    parser.add_argument("--settings", type=Path, default=None, help="deployed defaults.json")
    parser.add_argument("--only", action="append", default=[], help="run only a named smoke check")
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(sys.argv[1:] if argv is None else argv)
    testbed = Testbed.resolve(root=args.testbed, defaults=args.settings)
    try:
        settings = SmokeSettings.load(testbed.defaults)
    except SmokeError as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        return 2
    if not testbed.binary.is_file() or not testbed.config.is_file():
        print("ERROR: smoke testbed is incomplete; run deploy.py first", file=sys.stderr)
        return 2
    results = Results(testbed.results)
    selected = set(args.only)
    checks: list[tuple[str, object]] = [
        ("smoke1", lambda: smoke_1_copy(testbed, results)),
        ("smoke2", lambda: smoke_2_exit_without_saving(testbed, results)),
        ("smoke4", lambda: smoke_4_provider_switch(testbed, results)),
        ("smoke5", lambda: smoke_5_secret_absent(testbed, results)),
        ("smoke6", lambda: smoke_6_clear_disable_restart(testbed, results)),
        ("smoke9", lambda: smoke_9_restart_notice(testbed, settings, results)),
        ("smoke7", lambda: smoke_7_declined_reset(testbed, results)),
        ("smoke8", lambda: smoke_8_accepted_reset(testbed, results)),
    ]
    try:
        for name, check in checks:
            if selected and name not in selected:
                continue
            print(f"== {name} ==")
            check()
    except SmokeError as exc:
        results.fail(f"smoke harness error: {exc}")
    except OSError as exc:
        results.fail(f"smoke harness I/O error: {exc}")
    print()
    print("== Automated results ==")
    print(testbed.results.read_text(encoding="utf-8"), end="")
    print()
    print(f"Remaining interactive items: {testbed.root / 'MANUAL.md'}")
    return 1 if results.failures else 0


if __name__ == "__main__":
    raise SystemExit(main())
