#!/usr/bin/env python3
"""Check the boundary of the nested fleet module (0048-MADR section 3; rows M1, M3 to M5, C3, C9, B1 to B3, B5, G4,
G5, G10, G17, G20, G21).

docs/decisions/0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md. The module
github.com/maccavelli/mcp-server-magictools/fleet lives in fleet/ with its own go.mod. Cases:

  module-path               fleet/go.mod's module line is the fleet module path (M1)
  requires-core-tag         fleet/go.mod requires go-mcp-lib at a released vMAJOR.MINOR.PATCH (B1, M3)
  no-replace                fleet/go.mod has no replace directive (B1, M3)
  no-host-import            `go list -deps -test ./...` in fleet/ succeeds and lists no package of the root module
                            outside the fleet module (B2)
  root-not-requiring-fleet  the root go.mod does not name the fleet module, and the root's `go list -deps -test ./...`
                            lists no fleet package (B3, M5)
  no-old-path               no file under fleet/ contains the old module path or "FA16 option A" (C1, C3)
  makefile-modules          the test, race, fmt, vet and lint recipes each run their exact fleet line, with
                            GOWORK=off, after the root line (G4, G5, G17, G20)
  describe-match            GIT_VERSION passes --match 'v[0-9]*' to git describe (G10)
  no-direct-go-sdk          under GOOS linux, darwin and windows, no fleet package or test imports go-sdk directly,
                            build-tagged files included; no //go:build line names another tag (B5)
  no-go-work                no go.work or go.work.sum is tracked or present (G17)
  changelog-source          fleet/CHANGELOG.md's v0.2.0 entry names the copy source commit by its full SHA (C9)
  fleet-go-line             fleet/go.mod's go line equals the root go.mod's, and it has no toolchain line (G21)
  changelog-unreleased      (--version fleet/vX.Y.Z --engine hfsc|cssa; 0044-MADR row K2, 0046-MADR Y6) the tag's
                            fleet/CHANGELOG.md entry names, in the bullet list after its line saying "unstable,
                            unreleased", every package directory of every other engine present in the tree (ENGINES:
                            hfsc is fleet/hfsc, cssa is fleet/cssa). It reads the tagged commit with git, never the
                            working tree: the entry from the tag's fleet/CHANGELOG.md, the packages from the tag's
                            tree (0044-MADR record pass 28); a tag that does not resolve is a FAIL naming it. A
                            missing or unknown option is a FAIL naming it. A package an earlier fleet/v* entry
                            released (named outside its unstable, unreleased list) is not demanded (0046-MADR K5).
                            A run that names no case and gives neither option prints `skip changelog-unreleased`
                            for it: the tag step runs it with both options.

Every go command runs with GOWORK=off and GOFLAGS=-mod=readonly. Each case prints `ok <case>` or
`FAIL <case>: <why>` and the run goes on; exit 1 on any FAIL, else 0.

    python3 scripts/fleet_boundary_check.py [--root DIR] [--case NAME ...]
    python3 scripts/fleet_boundary_check.py --case changelog-unreleased --version fleet/v0.3.0 --engine hfsc
"""

from __future__ import annotations

import argparse
import json
import os
import re
import subprocess
import sys
from collections.abc import Callable
from pathlib import Path

ROOT_MODULE = "github.com/maccavelli/mcp-server-magictools"
FLEET_MODULE = f"{ROOT_MODULE}/fleet"
CORE_MODULE = "github.com/maccavelli/go-mcp-lib"
OLD_PATH = "github.com/maccavelli/go-mcp-lib/fleet"
OLD_COMMENT = "FA16 option A"
GO_SDK = "github.com/modelcontextprotocol/go-sdk"
CUSTOM_TAGS = ("magictoolstestseam", "debuglive", "launchdlive")
GOOS_LIST = ("linux", "darwin", "windows")
RELEASE = re.compile(r"^v\d+\.\d+\.\d+$")
GO_LINE = re.compile(r"^go[ \t]+(\S+)[ \t]*$")
# Go reads go.mod by tokens, so an indented toolchain line counts; so does one with a trailing comment.
TOOLCHAIN_LINE = re.compile(r"^\s*toolchain\b")
CHANGELOG_PHRASE = "moved from go-mcp-lib's fleet module at commit "
SHA_AFTER = re.compile(r"([0-9a-f]+)(?![0-9A-Za-z])")
# G20 (0048-MADR section 11, "Fleet legs"): each target's root line, then its fleet line, exactly.
MAKEFILE_LEGS: dict[str, tuple[str, str]] = {
    "test": ("go test -v -tags magictoolstestseam ./...",
             "cd fleet && GOWORK=off go test -v -tags magictoolstestseam ./..."),
    "race": ("CGO_ENABLED=1 go test -race -count=1 -timeout 30m -tags magictoolstestseam ./...",
             "cd fleet && CGO_ENABLED=1 GOWORK=off go test -race -count=1 -timeout 30m -tags magictoolstestseam ./..."),
    "fmt": ("go fmt ./...", "cd fleet && GOWORK=off go fmt ./..."),
    "vet": ("go vet ./...", "cd fleet && GOWORK=off go vet ./..."),
    "lint": ("$(GOLANGCI_LINT) run -c $(FLEET_LINT_CFG) ./...",
             "cd fleet && GOWORK=off $(GOLANGCI_LINT) run -c ../$(FLEET_LINT_CFG) ./..."),
}
DESCRIBE = "git describe --tags --match 'v[0-9]*' --always --dirty"
SKIP_DIRS = {".git", "node_modules", "dist", "vendor", "__pycache__", ".claude"}
GO_TIMEOUT = 600

Check = Callable[[Path], list[str]]


def read(path: Path) -> str | None:
    try:
        return path.read_text(encoding="utf-8")
    except (OSError, UnicodeDecodeError):
        return None


def go_env(goos: str | None = None) -> dict[str, str]:
    env = dict(os.environ)
    env["GOWORK"] = "off"
    env["GOFLAGS"] = "-mod=readonly"
    if goos:
        env["GOOS"] = goos
    return env


def run_go(args: list[str], cwd: Path, goos: str | None = None) -> subprocess.CompletedProcess[str]:
    try:
        return subprocess.run(["go", *args], cwd=cwd, env=go_env(goos), capture_output=True, text=True,
                              check=False, timeout=GO_TIMEOUT)
    except (OSError, subprocess.SubprocessError) as exc:
        return subprocess.CompletedProcess(["go", *args], 127, stdout="", stderr=f"cannot run go: {exc}")


def last_line(text: str) -> str:
    lines = [line for line in text.strip().splitlines() if line.strip()]
    return lines[-1] if lines else ""


def fleet_go_mod(root: Path) -> tuple[str | None, list[str]]:
    text = read(root / "fleet" / "go.mod")
    return text, ([] if text is not None else ["fleet/go.mod is absent"])


def directive_lines(text: str, keyword: str) -> list[str]:
    """The entries of a go.mod directive, from its one-line form and its block form, comments dropped."""

    out: list[str] = []
    inside = False
    for raw in text.splitlines():
        line = raw.split("//", 1)[0].strip()
        if inside:
            if line == ")":
                inside = False
            elif line:
                out.append(line)
            continue
        if line == f"{keyword} (":
            inside = True
        elif line.startswith(f"{keyword} "):
            out.append(line[len(keyword) + 1:].strip())
    return out


def check_module_path(root: Path) -> list[str]:
    text, problems = fleet_go_mod(root)
    if text is None:
        return problems
    modules = [line.split(None, 1)[1].strip() for line in text.splitlines()
               if line.startswith("module ") and len(line.split()) == 2]
    if modules != [FLEET_MODULE]:
        return [f"fleet/go.mod declares module {modules or 'nothing'}, want {FLEET_MODULE}"]
    return []


def check_requires_core_tag(root: Path) -> list[str]:
    text, problems = fleet_go_mod(root)
    if text is None:
        return problems
    found = [entry.split() for entry in directive_lines(text, "require") if entry.split()[0] == CORE_MODULE]
    if len(found) != 1 or len(found[0]) != 2:
        return [f"fleet/go.mod requires {CORE_MODULE} {len(found)} times, want once"]
    version = found[0][1]
    if not RELEASE.match(version):
        return [f"fleet/go.mod requires {CORE_MODULE} {version}, want a released vMAJOR.MINOR.PATCH tag"]
    return []


def check_no_replace(root: Path) -> list[str]:
    text, problems = fleet_go_mod(root)
    if text is None:
        return problems
    found = directive_lines(text, "replace")
    return [f"fleet/go.mod has a replace directive: {entry}" for entry in found]


def go_list_paths(cwd: Path, args: list[str]) -> tuple[list[str] | None, str]:
    done = run_go(["list", *args], cwd)
    if done.returncode != 0:
        return None, f"`go list {' '.join(args)}` in {cwd.name or cwd} exited {done.returncode}: {last_line(done.stderr)}"
    return [line.strip() for line in done.stdout.splitlines() if line.strip()], ""


def in_fleet(path: str) -> bool:
    # The fleet root package's own test binaries are named <module>.test and
    # <module>_test. They are not imports of the root module (0044 PS).
    return (path == FLEET_MODULE or path.startswith(f"{FLEET_MODULE}/")
            or path == f"{FLEET_MODULE}.test" or path == f"{FLEET_MODULE}_test")


def check_no_host_import(root: Path) -> list[str]:
    _, problems = fleet_go_mod(root)
    if problems:
        return problems
    paths, why = go_list_paths(root / "fleet", ["-deps", "-test", "./..."])
    if paths is None:
        return [why]
    host = sorted({p.split(" ")[0] for p in paths
                   if p.startswith(f"{ROOT_MODULE}/") and not in_fleet(p.split(" ")[0])})
    return [f"fleet imports a package of the root module: {p}" for p in host]


def check_root_not_requiring_fleet(root: Path) -> list[str]:
    text = read(root / "go.mod")
    if text is None:
        return ["go.mod is absent"]
    problems = [f"go.mod:{n} names the fleet module: {line.strip()}"
                for n, line in enumerate(text.splitlines(), start=1) if FLEET_MODULE in line]
    paths, why = go_list_paths(root, ["-deps", "-test", "./..."])
    if paths is None:
        return [*problems, why]
    problems.extend(f"the root module's build lists a fleet package: {p}"
                    for p in sorted({p.split(" ")[0] for p in paths if in_fleet(p.split(" ")[0])}))
    return problems


def fleet_files(root: Path) -> list[Path]:
    out: list[Path] = []
    for base, dirs, names in os.walk(root / "fleet"):
        dirs[:] = sorted(d for d in dirs if d not in SKIP_DIRS)
        out.extend(Path(base, n) for n in sorted(names))
    return out


def check_no_old_path(root: Path) -> list[str]:
    if not (root / "fleet").is_dir():
        return ["fleet/ is absent"]
    problems = []
    for path in fleet_files(root):
        text = read(path)
        if text is None:
            continue
        rel = path.relative_to(root).as_posix()
        for n, line in enumerate(text.splitlines(), start=1):
            for needle in (OLD_PATH, OLD_COMMENT):
                if needle in line:
                    problems.append(f"{rel}:{n} contains {needle!r}")
    return problems


def recipes(text: str) -> dict[str, list[str]]:
    """Each Makefile rule's recipe lines (tab-indented, the tab dropped), by target name."""

    out: dict[str, list[str]] = {}
    current: str | None = None
    for line in text.splitlines():
        if line.startswith("\t"):
            if current is not None:
                out[current].append(line[1:])
            continue
        match = re.match(r"^([A-Za-z0-9_.-]+)\s*:(?!=)", line)
        current = match.group(1) if match else None
        if current is not None:
            out[current] = []
    return out


def check_makefile_modules(root: Path) -> list[str]:
    text = read(root / "Makefile")
    if text is None:
        return ["Makefile is absent"]
    rules = recipes(text)
    problems = []
    for target, (root_line, fleet_line) in MAKEFILE_LEGS.items():
        lines = rules.get(target)
        if lines is None:
            problems.append(f"no {target} target")
            continue
        if root_line not in lines:
            problems.append(f"{target}: no root line {root_line!r}")
            continue
        after = lines[lines.index(root_line) + 1:]
        if fleet_line not in after:
            problems.append(f"{target}: no fleet line {fleet_line!r} after the root line")
        extra = [line for line in lines if "fleet" in line and line != fleet_line]
        if extra:
            problems.append(f"{target}: another fleet line {extra}")
    return problems


def check_describe_match(root: Path) -> list[str]:
    text = read(root / "Makefile")
    if text is None:
        return ["Makefile is absent"]
    lines = [line for line in text.splitlines() if re.match(r"^GIT_VERSION\s*:?=", line)]
    if len(lines) != 1:
        return [f"Makefile has {len(lines)} GIT_VERSION lines, want one"]
    if DESCRIBE not in lines[0]:
        return [f"GIT_VERSION is {lines[0]!r}, want it to run {DESCRIBE!r}"]
    return []


def known_names() -> set[str] | None:
    done = run_go(["tool", "dist", "list"], Path.cwd())
    if done.returncode != 0:
        return None
    names = {"unix"}
    for pair in done.stdout.split():
        names.update(pair.split("/", 1))
    return names


def build_tag_problems(root: Path) -> list[str]:
    names = known_names()
    if names is None:
        return ["`go tool dist list` failed, so build tags cannot be checked"]
    allowed = names | set(CUSTOM_TAGS)
    problems = []
    for path in fleet_files(root):
        if path.suffix != ".go":
            continue
        for n, line in enumerate((read(path) or "").splitlines(), start=1):
            if not line.startswith("//go:build"):
                continue
            tags = set(re.findall(r"[A-Za-z0-9_.]+", line[len("//go:build"):]))
            unknown = sorted(t for t in tags if t not in allowed)
            if unknown:
                problems.append(f"{path.relative_to(root).as_posix()}:{n} names build tag {unknown}")
    return problems


def check_no_direct_go_sdk(root: Path) -> list[str]:
    _, problems = fleet_go_mod(root)
    if problems:
        return problems
    args = ["list", "-deps", "-test", "-tags", ",".join(CUSTOM_TAGS), "-json", "./..."]
    for goos in GOOS_LIST:
        done = run_go(args, root / "fleet", goos)
        if done.returncode != 0:
            problems.append(f"GOOS={goos} `go {' '.join(args)}` exited {done.returncode}: {last_line(done.stderr)}")
            continue
        decoder = json.JSONDecoder()
        text, index = done.stdout, 0
        while index < len(text):
            while index < len(text) and text[index].isspace():
                index += 1
            if index >= len(text):
                break
            try:
                package, index = decoder.raw_decode(text, index)
            except json.JSONDecodeError as exc:
                problems.append(f"GOOS={goos} `go {' '.join(args)}` printed output that is not JSON at offset {index}: "
                                f"{exc.msg}")
                break
            if not isinstance(package, dict):
                problems.append(f"GOOS={goos} `go {' '.join(args)}` printed a JSON value that is not an object "
                                f"at offset {index}")
                break
            if (package.get("Module") or {}).get("Path") != FLEET_MODULE:
                continue
            for field in ("Imports", "TestImports", "XTestImports"):
                for imported in package.get(field) or []:
                    if imported == GO_SDK or imported.startswith(f"{GO_SDK}/"):
                        problems.append(f"GOOS={goos} {package.get('ImportPath')} imports {imported} ({field})")
    problems.extend(build_tag_problems(root))
    return sorted(set(problems), key=problems.index)


def check_no_go_work(root: Path) -> list[str]:
    names = ("go.work", "go.work.sum")
    problems = []
    if (root / ".git").exists():
        done = subprocess.run(["git", "ls-files", "-z"], cwd=root, capture_output=True, check=False)
        if done.returncode != 0:
            problems.append(f"`git ls-files` exited {done.returncode}")
        else:
            tracked = [n for n in done.stdout.decode("utf-8", "replace").split("\0") if n]
            problems.extend(f"{n} is tracked" for n in tracked if Path(n).name in names)
    for base, dirs, files in os.walk(root):
        dirs[:] = [d for d in dirs if d not in SKIP_DIRS]
        problems.extend(f"{Path(base, f).relative_to(root).as_posix()} exists" for f in files if f in names)
    return sorted(set(problems))


def changelog_section(text: str, version: str = "v0.2.0") -> list[str] | None:
    lines = text.splitlines()
    for index, line in enumerate(lines):
        match = re.match(r"^(#+)\s", line)
        if match and re.search(r"\b" + re.escape(version) + r"\b", line):
            level = len(match.group(1))
            section = []
            for follower in lines[index + 1:]:
                deeper = re.match(r"^(#+)\s", follower)
                if deeper and len(deeper.group(1)) <= level:
                    break
                section.append(follower)
            return section
    return None


def check_changelog_source(root: Path) -> list[str]:
    text = read(root / "fleet" / "CHANGELOG.md")
    if text is None:
        return ["fleet/CHANGELOG.md is absent"]
    problems = []
    if OLD_PATH in text:
        problems.append("fleet/CHANGELOG.md spells the old import path")
    section = changelog_section(text)
    if section is None:
        return [*problems, "fleet/CHANGELOG.md has no v0.2.0 heading"]
    # Compared with runs of whitespace collapsed, so a wrapped line reads as one.
    body = " ".join(" ".join(section).split())
    if " ".join(text.split()).count(CHANGELOG_PHRASE.strip()) != 1 or body.count(CHANGELOG_PHRASE) != 1:
        return [*problems, f"the v0.2.0 entry does not say {CHANGELOG_PHRASE!r} once, followed by the SHA"]
    match = SHA_AFTER.match(body.split(CHANGELOG_PHRASE, 1)[1])
    sha = match.group(1) if match else ""
    if len(sha) != 40:
        problems.append(f"the copy source after {CHANGELOG_PHRASE.strip()!r} is {sha or 'missing'!r}, "
                        "want one 40-character lowercase hexadecimal SHA")
    elif text.count(sha) != 1:
        problems.append(f"the SHA {sha} appears {text.count(sha)} times, want once")
    return problems


# K2 (0044-MADR; 0046-MADR Y6): each engine's packages, by the directory under fleet/ that holds them. A tag of one
# engine lists every package of the others present in its tree as "unstable, unreleased".
ENGINES = {"hfsc": "hfsc", "cssa": "cssa"}
UNRELEASED_PHRASE = "unstable, unreleased"
FLEET_TAG = re.compile(r"^fleet/(v\d+\.\d+\.\d+)$")
LISTED = re.compile(r"`(fleet/[^`]+)`")


def run_git(root: Path, args: list[str]) -> subprocess.CompletedProcess[str]:
    try:
        return subprocess.run(["git", *args], cwd=root, capture_output=True, text=True, check=False, timeout=GO_TIMEOUT)
    except (OSError, subprocess.SubprocessError) as exc:
        return subprocess.CompletedProcess(["git", *args], 127, stdout="", stderr=f"cannot run git: {exc}")


def tag_commit(root: Path, version: str) -> str | None:
    """The commit the tag names, or None when it does not resolve (0044-MADR row K2, record pass 28)."""

    done = run_git(root, ["rev-parse", "--verify", "--quiet", f"refs/tags/{version}^{{commit}}"])
    return done.stdout.strip() if done.returncode == 0 and done.stdout.strip() else None


def tagged_changelog(root: Path, commit: str) -> str | None:
    """fleet/CHANGELOG.md as the tagged commit holds it, never the working tree's."""

    done = run_git(root, ["show", f"{commit}:fleet/CHANGELOG.md"])
    return done.stdout if done.returncode == 0 else None


def engine_packages(root: Path, directory: str, commit: str) -> tuple[list[str], str | None]:
    """Every package directory under fleet/<directory> in the tagged commit's tree: a directory holding a .go file,
    testdata skipped. A file only in the working tree is not at the tag, so it is never counted."""

    done = run_git(root, ["ls-tree", "-r", "--name-only", "-z", commit, "--", f"fleet/{directory}/"])
    if done.returncode != 0:
        return [], f"`git ls-tree` of the tag exited {done.returncode}: {last_line(done.stderr)}"
    found = set()
    for path in done.stdout.split("\0"):
        parts = path.split("/")
        if not path.endswith(".go") or any(p in SKIP_DIRS or p == "testdata" for p in parts[:-1]):
            continue
        found.add("/".join(parts[:-1]))
    return sorted(found), None


def unreleased_list(section: list[str]) -> list[str]:
    """The package paths of the entry's list: the bullet items after the first line that says unstable, unreleased."""

    listed: list[str] = []
    started = False
    for line in section:
        if not started:
            started = UNRELEASED_PHRASE in " ".join(line.split())
            continue
        stripped = line.strip()
        if not stripped:
            if listed:
                break
            continue
        if not stripped.startswith(("* ", "- ")):
            break
        listed.extend(LISTED.findall(stripped))
    return listed


ENTRY_HEADING = re.compile(r"^##\s+(v\d+\.\d+\.\d+)\b")


def released_before(text: str, version: str) -> set[str]:
    """0046-MADR row K5: every fleet/ name an entry below version's heading (an earlier fleet/v* entry) names outside
    its "unstable, unreleased" list, that is, every package an earlier tag released."""

    headings = [m.group(1) for line in text.splitlines() if (m := ENTRY_HEADING.match(line))]
    if version not in headings:
        return set()
    released: set[str] = set()
    for earlier in headings[headings.index(version) + 1:]:
        section = changelog_section(text, earlier) or []
        released |= set(LISTED.findall("\n".join(section))) - set(unreleased_list(section))
    return released


def check_changelog_unreleased(root: Path, version: str | None, engine: str | None) -> list[str]:
    if engine is None:
        return ["--engine is required (one of " + ", ".join(sorted(ENGINES)) + ")"]
    if engine not in ENGINES:
        return [f"--engine {engine!r} is not one of " + ", ".join(sorted(ENGINES))]
    if version is None:
        return ["--version is required (the tag, fleet/vX.Y.Z)"]
    match = FLEET_TAG.match(version)
    if not match:
        return [f"--version {version!r} is not a tag of the form fleet/vX.Y.Z"]
    # Record pass 28 (0044-MADR row K2): the tagged commit decides, never the working tree.
    commit = tag_commit(root, version)
    if commit is None:
        return [f"the tag {version} does not resolve to a commit in this repository"]
    text = tagged_changelog(root, commit)
    if text is None:
        return [f"the tag {version} holds no fleet/CHANGELOG.md"]
    section = changelog_section(text, match.group(1))
    if section is None:
        return [f"fleet/CHANGELOG.md has no heading for {version}"]
    listed = set(unreleased_list(section))
    # K5: a package an earlier tag released is not demanded; one an earlier entry listed only as unstable is.
    released = released_before(text, match.group(1))
    present: list[str] = []
    for other, directory in sorted(ENGINES.items()):
        if other != engine:
            packages, why = engine_packages(root, directory, commit)
            if why:
                return [why]
            present.extend(packages)
    return [f"the {version} entry does not list {pkg} as {UNRELEASED_PHRASE}" for pkg in present
            if pkg not in listed and pkg not in released]


def go_lines(text: str) -> list[str]:
    return [m.group(1) for line in text.splitlines() if (m := GO_LINE.match(line))]


def check_fleet_go_line(root: Path) -> list[str]:
    root_text = read(root / "go.mod")
    fleet_text = read(root / "fleet" / "go.mod")
    problems = []
    if root_text is None:
        problems.append("go.mod is absent")
    if fleet_text is None:
        problems.append("fleet/go.mod is absent")
    if problems:
        return problems
    root_go, fleet_go = go_lines(root_text or ""), go_lines(fleet_text or "")
    if len(root_go) != 1:
        problems.append(f"go.mod has {len(root_go)} go lines, want one")
    if len(fleet_go) != 1:
        problems.append(f"fleet/go.mod has {len(fleet_go)} go lines, want one")
    if not problems and fleet_go != root_go:
        problems.append(f"fleet/go.mod says go {fleet_go[0]}, go.mod says go {root_go[0]}")
    problems.extend(f"fleet/go.mod has a toolchain line: {line.strip()}"
                    for line in (fleet_text or "").splitlines() if TOOLCHAIN_LINE.match(line))
    return problems


CASES: dict[str, Check] = {
    "module-path": check_module_path,
    "requires-core-tag": check_requires_core_tag,
    "no-replace": check_no_replace,
    "no-host-import": check_no_host_import,
    "root-not-requiring-fleet": check_root_not_requiring_fleet,
    "no-old-path": check_no_old_path,
    "makefile-modules": check_makefile_modules,
    "describe-match": check_describe_match,
    "no-direct-go-sdk": check_no_direct_go_sdk,
    "no-go-work": check_no_go_work,
    "changelog-source": check_changelog_source,
    "fleet-go-line": check_fleet_go_line,
}


TAG_CASE = "changelog-unreleased"


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1])
    parser.add_argument("--case", action="append", choices=sorted([*CASES, TAG_CASE]),
                        help="run only this case (repeatable)")
    parser.add_argument("--version", help=f"{TAG_CASE}: the tag, fleet/vX.Y.Z")
    parser.add_argument("--engine", help=f"{TAG_CASE}: the engine whose tag it is ({', '.join(sorted(ENGINES))})")
    args = parser.parse_args(argv)
    root = args.root.resolve()
    failed = False
    names = args.case or [*CASES, TAG_CASE]
    for name in names:
        if name == TAG_CASE:
            if not args.case and args.version is None and args.engine is None:
                print(f"skip {TAG_CASE}: needs --version and --engine; the tag step runs it")
                continue
            problems = check_changelog_unreleased(root, args.version, args.engine)
        else:
            problems = CASES[name](root)
        for why in problems:
            print(f"FAIL {name}: {why}")
        if problems:
            failed = True
        else:
            print(f"ok {name}")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
