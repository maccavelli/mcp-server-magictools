# CLAUDE.md

> **Authority.** `~/.claude/CLAUDE.md` governs every repository and is not
> relaxed or tightened by anything here. This file is the authoritative project
> instruction file for this repository, and `AGENTS.md` is a symlink to this file:
> one source, discovered under both names. Do not replace the symlink with a
> separate file.

Instructions for AI coding agents working in this repository. All agents read
this file, under either name. A harness pointer in `.claude/rules/` /
`.grok/rules/` / `.opencode/rules.md` / `.codex/rules/` / `.kilo/agent/` wins
only where it is more specific than this file.

MagicTools is a local MCP orchestrator and gateway. It supervises downstream
stdio MCP servers, indexes their tools, and proxies calls through one entry
point. What exists today is described in
[docs/architecture.md](docs/architecture.md). The record index is in
[docs/README.md](docs/README.md).

## A built binary beside the live service

No test of this module can enumerate or signal a real process other than a child it started itself
([record 0010](docs/decisions/0010-MADR-make-tests-unable-to-signal-real-processes.md)), so the module's tests,
`go test ./...` included, may run on a machine that runs a live magictools service. What stays forbidden there:

- **Never run a built binary of this module there**: not `make run`, not `serve`, not `go run`, not a bare run. Its
  default database path is the live service's, and start-up's pid-file cleanup sends SIGTERM, then SIGKILL, to the pid
  recorded there without checking what it is, until that cleanup's own record adds the check.
- Never start, stop or signal the running service, or any process you did not start.

**Permitted: calling the running service through its MCP tools.** An agent may call the `align_tools` and
`call_proxy` tools of the live magictools MCP server to reach the downstream servers behind its backplane (for
example a web search). Calling a tool over MCP does not start, stop or signal anything. Rules for these calls:

- Call `align_tools` with `full_schema=true` first, and build `call_proxy` arguments from the schema it returns for
  that URN. Do not guess argument names or types.
- Pass the URN exactly as `align_tools` reports it (for example `ddg-search:search_web`).
- Other magictools tools (`reload_servers`, `wake_servers`, `sync_servers`, `update_config`, `execute_pipeline`) change
  the service's state or configuration, so they are not covered by this permission; use them only when the owner
  asks for that call by name.
- The downstream servers' tools may reach the network or write state of their own; read the schema and description
  before calling.

Detail: [docs/guides/testing-and-process-safety.md](docs/guides/testing-and-process-safety.md).

## Dependencies

The Go module and `go.sum` are already in the tree. No dependency may be
added without a MADR in this repository that names it. Lockfiles change in
the same commit as the first import, and are cleaned in the commit that
removes the last. Build and test commands already live in the root README
and the `Makefile`. This file does not invent a new preflight.

## MADR and PLAN before mutating work

**Whenever the user asks for an MADR and a plan, load the
`madr-and-plan-writing` skill first** and follow it for authoring, naming and
review. This applies both to writing a fresh pair and to amending an existing
one.

The name is exact — it is the `name:` field of the skill. A mistyped call
returns `Unknown skill`, and an agent that proceeds without the skill writes
something shaped like a MADR while missing the required headings and the
directory rule below. Verify against the filesystem rather than memory: read the `name:` line of
the skill's `SKILL.md` (under `~/.claude/skills/`, `~/.agents/skills/`, or
the repository's vendored `.agents/skills/`) with your file-reading tool.

**Read-only investigation is allowed with no pair.** Reading, searching,
`git log` / `git show` / `git diff`, and existing tests or diagnostics that
do not write the tree do not need a MADR.

**Reports need no pair.** A `docs/reports/NNNN-REPORT-*` records what was
observed and decides nothing, so writing, amending, staging or committing one,
with its row in `docs/README.md`, is not gated. Acting on what a report
recommends is.

**Mutating work is not.** Before the first write, name the
`docs/decisions/NNNN-MADR-*` / `docs/decisions/NNNN-PLAN-*` pair being
executed, or stop and write one.

Mutating means: creating, editing, or deleting files other than a report;
staging or committing (except a report, or the bootstrap exception below);
dependency or lockfile changes;
CI / config / hook changes; builds or installers that write the tree,
`$HOME`, or a live service; generating committed artifacts.

Order:

1. Investigate (read-only).
2. Write or amend the MADR (`status: proposed` unless the owner already
   decided). Present it. Do not implement.
3. Write or amend the PLAN. Present it.
4. Mutate **only after** the owner explicitly approves execution
   (`proceed`, `execute the plan`, `do phase N`). Stay inside that PLAN.
5. Anything discovered mid-execution that is out of scope waits: amend the
   pair, re-approve, then continue. Completing a phase is not permission to
   invent the next unwritten one.

Follow-up vs greenfield:

- **Same topic** (debug, leftover phase, bug found in that plan's live
  run): amend that number. Add a PLAN phase or an amendment in the MADR. Do
  not silently rewrite historical rationale.
- **Greenfield**: next unused `NNNN`, new MADR, new PLAN, same slug. No
  mutation until that PLAN is approved.

Bootstrap exception: authoring `docs/decisions/NNNN-MADR-*`,
`docs/decisions/NNNN-PLAN-*`, this file, and the per-agent pointers
(`.claude/rules/`, `.grok/rules/`, `.opencode/rules.md`, `.codex/rules/`,
`.kilo/agent/`) does not require a *prior* pair. Putting source, tests, CI,
or product config in that same commit is a violation.

`git push` and tags still need an explicit ask in the same turn.

When the user asks where a document belongs, load `documentation-writing`.

## Records

```text
docs/decisions/NNNN-MADR-short-slug.md
docs/decisions/NNNN-PLAN-short-slug.md
docs/reports/NNNN-REPORT-short-slug.md
docs/reports/NNNN-GATES-short-slug.md
```

- `NNNN` is a zero-padded 4-digit number, one sequence across
  `docs/decisions/` and `docs/reports/`. A MADR and its PLAN share the same
  number and the same slug.
- **Next number** comes from `python3 scripts/check_records.py --next`.
  Never reuse a number, never renumber an existing record, never leave a gap
  deliberately.
- `make check-records` validates naming, pairing, placement, and every
  relative link in the records and the unnumbered docs. If Make is absent,
  run `python3 scripts/check_records.py --check-all`.
- Cite records by full filename, never by number alone. Cite another
  repository's record by repository and filename; a relative link cannot reach
  it.
- `docs/README.md` indexes every record by hand. Update it in the same change.

## Pre-add checks

- Before staging, run the repository's pre-add command if one exists. None
  is defined here.
- Before every commit, run `make check-records` and `make markdownlint`.
- A file that fails is not committed.

## Identifiers

Nothing committed carries a hostname, account name, org-internal path, or a
real-machine absolute path. Use placeholders (`<user>`, `/home/<user>/...`).

- When recording an identifier scan in a record or a commit, describe what was
  scanned for ("the local account name", "the hostname domain"); never quote
  it.
- Where a global pre-push disclosure guard is installed
  (`~/.global-git-hooks/github-disclosure.py`), run it over the outgoing
  commits before asking the owner to push. Feed it the ref line it expects on
  stdin from a Python file, not a shell pipeline.

- Never bypass it with `--no-verify`.

## Commits

`git commit --no-edit`. Never pass `-m` / `--message` / `-F`. The global
`prepare-commit-msg` hook writes the message from the staged diff.
