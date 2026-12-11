#!/usr/bin/env python3
"""Build and populate the owner-run MagicTools smoke-test testbed.

The deployment is deliberately additive. It builds the current repository HEAD
into ~/magictools-smoke/bin, copies the live configuration into an isolated
configuration directory, and installs the reusable Python smoke tools and
instructions. It never installs or starts the live MagicTools service.

    python3 scripts/magictools_smoke/deploy.py
    python3 scripts/magictools_smoke/deploy.py --source-config /path/to/config.yaml
"""

from __future__ import annotations

import argparse
import json
import os
import shutil
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path

from common import SmokeError, Testbed, source_config_path

TOOL_NAMES = (
    "common.py",
    "defaults.json",
    "deploy.py",
    "mt.py",
    "record_result.py",
    "run_smokes.py",
)
BUILD_TIMEOUT_SECONDS = 600
LEGACY_SHELL_SCRIPTS = ("env.sh", "step0-setup.sh", "step1-auto.sh")


def run_checked(argv: list[str], *, cwd: Path, env: dict[str, str] | None = None) -> subprocess.CompletedProcess[str]:
    """Run one command without a shell and fail with its captured output."""

    try:
        result = subprocess.run(
            argv,
            cwd=cwd,
            env=env,
            capture_output=True,
            text=True,
            check=False,
            timeout=BUILD_TIMEOUT_SECONDS,
        )
    except FileNotFoundError as exc:
        raise SmokeError(f"command not found: {argv[0]}") from exc
    except subprocess.TimeoutExpired as exc:
        raise SmokeError(f"command timed out after {BUILD_TIMEOUT_SECONDS}s: {argv[0]}") from exc
    if result.returncode != 0:
        output = "\n".join(part for part in (result.stdout.strip(), result.stderr.strip()) if part)
        raise SmokeError(f"command failed ({result.returncode}): {argv[0]}\n{output}")
    return result


def git_head(repo: Path) -> str:
    result = run_checked(["git", "rev-parse", "HEAD"], cwd=repo)
    return result.stdout.strip()


def build_binary(testbed: Testbed) -> str:
    """Build a static binary from the repository's current HEAD."""

    head = git_head(testbed.repo)
    env = dict(os.environ)
    env["CGO_ENABLED"] = "0"
    argv = [
        "go",
        "build",
        "-trimpath",
        "-tags",
        "netgo",
        "-ldflags",
        "-extldflags '-static' -s -w",
        "-o",
        str(testbed.binary),
        "./cmd/mcp-server-magictools",
    ]
    run_checked(argv, cwd=testbed.repo, env=env)
    try:
        testbed.binary.chmod(0o700)
    except OSError:
        pass
    return head


def reset_generated_state(testbed: Testbed) -> None:
    """Clear test-only state from a previous deployment.

    The selected testbed root is dedicated to this harness. The live service's
    database, log, and configuration are outside it.
    """

    if testbed.database.exists():
        shutil.rmtree(testbed.database)
    for path in (testbed.log, testbed.serve_output):
        if path.exists():
            path.unlink()
    if testbed.baselines.exists():
        shutil.rmtree(testbed.baselines)
    testbed.baselines.mkdir(parents=True, exist_ok=True)
    for path in testbed.config_dir.glob("config.yaml.*.bak"):
        path.unlink()


def copy_source_config(source: Path, testbed: Testbed) -> None:
    """Copy the operator's commented configuration into the sandbox.

    The companion registries are replaced with empty, valid files. A smoke test
    must not start the operator's live downstream servers as a side effect.
    """

    if not source.is_file():
        raise SmokeError(f"source configuration not found: {source}")
    if source.resolve() == testbed.config.resolve():
        raise SmokeError("source configuration and sandbox configuration are the same file")
    try:
        data = source.read_bytes()
        testbed.config.write_bytes(data)
        testbed.config.chmod(0o600)
        (testbed.baselines / "original.yaml").write_bytes(data)
        (testbed.baselines / "original.yaml").chmod(0o600)
        testbed.servers.write_text("servers: []\n", encoding="utf-8")
        testbed.servers.chmod(0o600)
        testbed.overrides.write_text("overrides: {}\n", encoding="utf-8")
        testbed.overrides.chmod(0o600)
    except OSError as exc:
        raise SmokeError(f"cannot copy source configuration {source}: {exc}") from exc


def copy_tools(testbed: Testbed) -> None:
    """Install the Python smoke tools and their instruction file."""

    tools = testbed.root / "tools"
    tools.mkdir(parents=True, exist_ok=True)
    try:
        tools.chmod(0o700)
    except OSError:
        pass
    package_dir = Path(__file__).resolve().parent
    for name in TOOL_NAMES:
        source = package_dir / name
        if not source.is_file():
            raise SmokeError(f"smoke tool is missing from the repository: {source}")
        destination = tools / name
        shutil.copy2(source, destination)
        try:
            destination.chmod(0o700)
        except OSError:
            pass
    manual_source = package_dir / "MANUAL.md"
    manual_destination = testbed.root / "MANUAL.md"
    shutil.copy2(manual_source, manual_destination)
    try:
        manual_destination.chmod(0o600)
    except OSError:
        pass


def remove_legacy_shell_scripts(testbed: Testbed) -> list[str]:
    """Remove the superseded shell smoke scripts from the testbed.

    The replacements are committed Python tools. Leaving the old scripts beside
    them would keep inviting operators to run the banned shell entry points.
    """

    removed: list[str] = []
    for name in LEGACY_SHELL_SCRIPTS:
        path = testbed.root / name
        if path.is_file():
            path.unlink()
            removed.append(name)
    return removed


def write_manifest(testbed: Testbed, head: str, source: Path, removed: list[str]) -> None:
    """Record what the testbed contains without recording secret bytes."""

    manifest = {
        "built_at_utc": datetime.now(timezone.utc).isoformat(),
        "repository": str(testbed.repo),
        "repository_head": head,
        "source_config": str(source),
        "testbed": str(testbed.root),
        "tools": list(TOOL_NAMES),
        "removed_legacy_shell_scripts": removed,
    }
    path = testbed.root / "manifest.json"
    path.write_text(json.dumps(manifest, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    try:
        path.chmod(0o600)
    except OSError:
        pass


def parse_args(argv: list[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--testbed", type=Path, default=None, help="testbed directory; default: ~/magictools-smoke")
    parser.add_argument("--repo", type=Path, default=None, help="source repository; default: this checkout")
    parser.add_argument("--source-config", type=Path, default=None, help="live config.yaml to copy into the sandbox")
    parser.add_argument("--no-build", action="store_true", help="populate tools and data without building the binary")
    parser.add_argument(
        "--reset-results",
        action="store_true",
        help="truncate the result ledger; by default deployment preserves earlier owner results",
    )
    parser.add_argument(
        "--install-tools-only",
        action="store_true",
        help="install the Python tools only; preserve the config, baselines, results, and built binary",
    )
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(sys.argv[1:] if argv is None else argv)
    testbed = Testbed.resolve(root=args.testbed, repo=args.repo)
    source = args.source_config.expanduser().resolve() if args.source_config else source_config_path()
    try:
        testbed.ensure_layout()
        head = git_head(testbed.repo)
        if args.install_tools_only:
            copy_tools(testbed)
            removed = remove_legacy_shell_scripts(testbed)
            write_manifest(testbed, head, source, removed)
            print(f"Smoke tools installed: {testbed.root / 'tools'}")
            print(f"Repository HEAD: {head}")
            return 0
        reset_generated_state(testbed)
        if not args.no_build:
            print(f"Building MagicTools from HEAD {head[:12]} ...")
            build_binary(testbed)
        copy_source_config(source, testbed)
        copy_tools(testbed)
        removed = remove_legacy_shell_scripts(testbed)
        if args.reset_results or not testbed.results.exists():
            testbed.results.write_text("", encoding="utf-8")
        testbed.results.chmod(0o600)
        write_manifest(testbed, head, source, removed)
    except SmokeError as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        return 2
    except OSError as exc:
        print(f"ERROR: cannot populate {testbed.root}: {exc}", file=sys.stderr)
        return 2

    print(f"Smoke testbed ready: {testbed.root}")
    print(f"Repository HEAD: {head}")
    print(f"Source configuration: {source}")
    print()
    print("Run the automated checks:")
    print(f"  python3 {testbed.root / 'tools' / 'run_smokes.py'}")
    print()
    print("Then follow the interactive checks:")
    print(f"  {testbed.root / 'MANUAL.md'}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
