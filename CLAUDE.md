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
(record 0010), so the module's tests, `go test ./...` included, may run on a machine that runs a live
magictools service. What stays forbidden there, except inside the local smoke gate below:

- **Never run a built binary of this module there**: not `make run`, not `serve`, not `go run`, not a bare run.
  Its default database path is the live service's, and start-up's pid-file cleanup signals the pid recorded there.
- Never start, stop or signal the running service, or any process you did not start.

**Permitted: the local smoke gate** (record 0045, rows O2, G1 to G4, L1 to L19). `make smoke-gate`
(`python scripts/smoke_gate.py` on Windows) is the only way a built binary of this module runs on such a machine.
It stops the service through the installed binary's `service stop` and verifies it stopped, hashes the live
configuration and database, runs `scripts/magictools_smoke/ci_smokes.py` in a scratch home with explicit
`--config`, `--db` and `--log`, re-hashes and fails on any difference, and has a detached restorer it armed before
the stop start the service again through `service start`, also on failure, interrupt or kill. Only the gate and
the owner stop or start the service. A gate that exits 3 has left the service stopped, and one that exits 2 with
`stale-marker` found a stop no restorer finished: an agent then runs nothing more against the service and tells
the owner, quoting the gate's result file. The owner restores with `python scripts/smoke_gate.py --recover`, or
`mcp-server-magictools service start` and `service status` and then
`python scripts/smoke_gate.py --clear-marker`.

The gate's live-provider family (record 0045, rows L20c to L20l) may call a real Ollama on loopback through the
built binary, in the scratch home; it never pulls, deletes or changes a model, and it never runs in CI.

**Before a push to main** that changes any file whose name does not end in `.md` (a push of `.md` files only is
exempt; a mixed push is not), the gate passes at the commit being pushed, with a clean tree, on this macOS machine
(`run-heavy -- make smoke-gate`), the Linux machine (`run-on-host --need linux --no-wsl -- make smoke-gate`) and
the Windows laptop, native (`run-on-host --need windows -- python scripts/smoke_gate.py`). This requirement starts
at the first commit whose gate passed on all three hosts with no case blocked: not yet started. Until it starts,
pushes follow the rules above (record 0045, rows L21 and L22).

**Permitted: calling the running service through its MCP tools.** An agent may call the `align_tools` and
`call_proxy` tools of the live magictools MCP server to reach the downstream servers behind its backplane (for
example a web search). Calling a tool over MCP does not start, stop or signal anything. Rules for these calls:

- Call `align_tools` with `full_schema=true` first, and build `call_proxy` arguments from the schema it returns for
  that URN. Do not guess argument names or types.
- Pass the URN exactly as `align_tools` reports it (for example `ddg-search:search_web`).
- Other magictools tools (`reload_servers`, `wake_servers`, `sync_servers`, `update_config`) change
  the service's state or configuration, so they are not covered by this permission; use them only when the owner
  asks for that call by name.
- The downstream servers' tools may reach the network or write state of their own; read the schema and description
  before calling.

Detail: [docs/guides/testing-and-process-safety.md](docs/guides/testing-and-process-safety.md).

## Unattended tool execution requires fail-closed validation

The proxy's pre-flight schema check is best-effort: when the schema cannot be fetched or compiled, the call
proceeds unvalidated and the downstream server validates its own arguments (record 0056, rows D8 and D34). That
is safe only while every call reaching the dispatch path (`executeProxyPipeline` in `internal/handler`) comes from
a client's own request (`CallProxy`) or from `align_tools` inline execution (`alignTryInlineExecution`), which falls
back to discovery when validation fails.

Any change that executes tools without a client asking for each call (a new caller of the dispatch path, an agent
loop inside magictools, a revived executor) must first reintroduce fail-closed-on-validation-error, decided in its
own record. Widening the caller allowlist that `TestDispatchCallersAllowlist` enforces is that record's decision,
never a test fix (record 0056, rows D35 and D36).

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

Commits and pushes on a protected branch follow `sysadmin-git-branch-gates`:
per-turn authorization, or a session grant from the owner's own message in this
conversation, within its words. Each tag needs the owner's word in that turn.
Each push that triggers a release or deployment needs the owner's word in that
turn; no session grant covers either. A push to an unprotected branch still
needs the owner's word in that turn.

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
