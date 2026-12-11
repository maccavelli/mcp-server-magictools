#!/usr/bin/env python3
"""Run one owner-operated MagicTools smoke action in the isolated testbed.

This helper keeps the live MagicTools service untouched. It invokes the
sandbox binary with --config, --db, and --log paths under the testbed, and it
records PASS, FAIL, or NOTE lines in results.txt.

    python3 mt.py configure
    python3 mt.py init-force
    python3 mt.py baseline name
    python3 mt.py diff name
    python3 mt.py changed name
    python3 mt.py check-secret SENTINEL
    python3 mt.py check-secret-env VARIABLE_NAME
    python3 mt.py clear-fast
    python3 mt.py restore BASELINE
    python3 mt.py check-scope BASELINE thinking|embedding|backplane
    python3 mt.py pass "message"
    python3 mt.py fail "message"
    python3 mt.py note "message"
"""

from __future__ import annotations

import argparse
import os
import sys
from pathlib import Path

from common import (
    ConfigEditor,
    Results,
    SmokeError,
    SmokeSettings,
    Testbed,
    changed_keys,
    secret_env_value,
    unified_diff,
)

FAST_KEYS = (
    "provider",
    "model",
    "api_key",
    "api_url",
    "auth_kind",
    "vendor_auth_path",
    "organization",
    "workspace",
    "fallback_models",
    "retry_count",
    "retry_delay_seconds",
    "timeout_seconds",
)
SCOPE_KEYS = {
    "fast": set(FAST_KEYS),
    "thinking": {
        "thinking_provider",
        "thinking_model",
        "thinking_api_key",
        "thinking_api_url",
        "thinking_auth_kind",
        "thinking_vendor_auth_path",
    },
    "embedding": {
        "embedding_provider",
        "embedding_model",
        "embedding_api_key",
        "embedding_api_url",
        "embedding_dimensionality",
        "vector_enabled",
    },
    "backplane": {
        "shared_llm_enabled",
        "llm_port",
        "max_rpm",
        "max_concurrent_requests",
        "max_burst_per_second",
        "sub_server_token_thresh",
        "orphan_stream_ttl_minutes",
    },
}


def parse_args(argv: list[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--testbed", type=Path, default=None, help="testbed directory; default: ~/magictools-smoke")
    parser.add_argument("--settings", type=Path, default=None, help="deployed defaults.json")
    sub = parser.add_subparsers(dest="command", required=True)

    sub.add_parser("configure", help="run the sandbox configure wizard")
    configure_env = sub.add_parser(
        "configure-env",
        help="run the sandbox configure wizard with one named secret environment value loaded",
    )
    configure_env.add_argument("variable")
    sub.add_parser("init-force", help="run the sandbox init --force confirmation")

    baseline = sub.add_parser("baseline", help="copy the sandbox config to a named baseline")
    baseline.add_argument("name")

    diff = sub.add_parser("diff", help="show a unified diff against a named baseline")
    diff.add_argument("name")

    changed = sub.add_parser("changed", help="list scalar YAML keys that changed from a baseline")
    changed.add_argument("name")

    same = sub.add_parser("same", help="pass when the sandbox config is byte-identical to a baseline")
    same.add_argument("name")

    restore = sub.add_parser("restore", help="restore the sandbox config from a named baseline")
    restore.add_argument("name")

    sub.add_parser("clear-fast", help="remove the Fast tier's keys from the sandbox config")
    clear = sub.add_parser("clear-tier", help="remove one tier's owned keys from the sandbox config")
    clear.add_argument("scope", choices=("thinking", "embedding", "backplane"))

    sub.add_parser("check-fast-absent", help="pass when the Fast tier's keys are absent from the sandbox config")

    scope = sub.add_parser("check-scope", help="check that changed keys belong to one owned tier")
    scope.add_argument("name")
    scope.add_argument("scope", choices=tuple(SCOPE_KEYS))

    secret = sub.add_parser("check-secret", help="fail if a secret byte sequence is present in sandbox YAML")
    secret.add_argument("value")

    secret_env = sub.add_parser(
        "check-secret-env",
        help="fail if the current value of an environment variable is present in sandbox YAML",
    )
    secret_env.add_argument("variable")

    for name in ("pass", "fail", "note"):
        command = sub.add_parser(name, help=f"record a {name.upper()} result")
        command.add_argument("message")
    return parser.parse_args(argv)


def baseline_path(testbed: Testbed, name: str) -> Path:
    if not name or Path(name).name != name or name in {".", ".."}:
        raise SmokeError(f"invalid baseline name: {name!r}")
    return testbed.baselines / f"{name}.yaml"


def main(argv: list[str] | None = None) -> int:
    args = parse_args(sys.argv[1:] if argv is None else argv)
    testbed = Testbed.resolve(root=args.testbed, defaults=args.settings)
    settings = SmokeSettings.load(testbed.defaults)
    results = Results(testbed.results)
    try:
        if args.command == "configure":
            env = testbed.environment(ide_port=settings.ide_port, llm_port=settings.llm_port)
            os.execve(testbed.binary, testbed.binary_argv("configure"), env)
        if args.command == "configure-env":
            env = testbed.environment(ide_port=settings.ide_port, llm_port=settings.llm_port)
            env[args.variable] = secret_env_value(args.variable)
            os.execve(testbed.binary, testbed.binary_argv("configure"), env)
        if args.command == "init-force":
            env = testbed.environment(ide_port=settings.ide_port, llm_port=settings.llm_port)
            os.execve(testbed.binary, testbed.binary_argv("init", "--force"), env)
        if args.command == "baseline":
            destination = baseline_path(testbed, args.name)
            destination.write_bytes(testbed.config.read_bytes())
            destination.chmod(0o600)
            results.note(f"baseline {args.name} saved")
            return 0
        if args.command == "diff":
            source = baseline_path(testbed, args.name)
            print(unified_diff(source, testbed.config, before_name=args.name, after_name="config.yaml"))
            return 0
        if args.command == "changed":
            source = baseline_path(testbed, args.name)
            for path in sorted(changed_keys(source, testbed.config)):
                print(".".join(path))
            return 0
        if args.command == "same":
            source = baseline_path(testbed, args.name)
            if testbed.config.read_bytes() == source.read_bytes():
                results.pass_(f"config is byte-identical to baseline {args.name}")
                return 0
            results.fail(f"config differs from baseline {args.name}")
            return 1
        if args.command == "restore":
            source = baseline_path(testbed, args.name)
            testbed.config.write_bytes(source.read_bytes())
            testbed.config.chmod(0o600)
            results.note(f"config restored from baseline {args.name}")
            return 0
        if args.command == "clear-fast":
            editor = ConfigEditor(testbed.config)
            removed = []
            for key in FAST_KEYS:
                if editor.remove(("configuration", "intelligence", key)):
                    removed.append(key)
            results.note("fast tier keys removed from sandbox config: " + (", ".join(removed) or "none"))
            return 0
        if args.command == "clear-tier":
            editor = ConfigEditor(testbed.config)
            removed = []
            for key in sorted(SCOPE_KEYS[args.scope]):
                if editor.remove(("configuration", "intelligence", key)):
                    removed.append(key)
            results.note(f"{args.scope} tier keys removed from sandbox config: " + (", ".join(removed) or "none"))
            return 0
        if args.command == "check-fast-absent":
            editor = ConfigEditor(testbed.config)
            present = [
                key for key in FAST_KEYS
                if editor.has(("configuration", "intelligence", key))
            ]
            if present:
                results.fail("fast tier keys still present: " + ", ".join(present))
                return 1
            results.pass_("fast tier keys are absent from the sandbox config")
            return 0
        if args.command == "check-scope":
            source = baseline_path(testbed, args.name)
            changed = changed_keys(source, testbed.config)
            allowed = SCOPE_KEYS[args.scope]
            unexpected = sorted(
                ".".join(path)
                for path in changed
                if not path or path[-1] not in allowed
            )
            if not changed:
                results.fail(f"smoke3/{args.scope}: no scalar configuration keys changed from {args.name}")
                return 1
            if unexpected:
                results.fail(
                    f"smoke3/{args.scope}: changes outside the {args.scope} scope: "
                    + ", ".join(unexpected)
                )
                return 1
            results.pass_(
                f"smoke3/{args.scope}: changed keys stayed inside the {args.scope} scope "
                f"({len(changed)} key(s))"
            )
            return 0
        if args.command == "check-secret":
            found = args.value.encode("utf-8") in testbed.config.read_bytes()
            if found:
                results.fail(f"secret bytes found in sandbox config for {args.value!r}")
                return 1
            results.pass_(f"secret bytes absent from sandbox config for {args.value!r}")
            return 0
        if args.command == "check-secret-env":
            value = secret_env_value(args.variable)
            found = value.encode("utf-8") in testbed.config.read_bytes()
            if found:
                results.fail(f"environment secret bytes found in sandbox config for {args.variable}")
                return 1
            results.pass_(f"environment secret bytes absent from sandbox config for {args.variable}")
            return 0
        if args.command in {"pass", "fail", "note"}:
            getattr(results, args.command)(args.message)
            return 1 if args.command == "fail" else 0
    except SmokeError as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        return 2
    except OSError as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        return 2
    return 2


if __name__ == "__main__":
    raise SystemExit(main())
