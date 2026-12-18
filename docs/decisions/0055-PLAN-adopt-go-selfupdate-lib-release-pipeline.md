---
status: proposed
date: 2026-12-17
associated-madr: "0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md"
---

# Implement: adopt go-selfupdate-lib's release pipeline

Associated MADR: [0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md](0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md)
(`accepted` 2026-12-17). Row IDs are that record's.

Nothing here runs until the owner says `proceed` or `do phase N`. This change is not part of
[0053-PLAN-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-PLAN-move-the-magictools-runtime-onto-go-mcp-lib.md).
[0054-PLAN-retarget-the-release-publisher-to-go-selfupdate-lib.md](0054-PLAN-retarget-the-release-publisher-to-go-selfupdate-lib.md)
is superseded and is not executed.

## Goal

- A release spec names the product, the three platforms and the installer (A6, A7).
- CI builds through `build-selfupdate-release.yml` and publishes through `publish-selfupdate-release.yml`, both at `1dffdc9dee24a7534513dc51c9039408be37c09b` (A1, A2, A3).
- Publish inputs come from the build job. `sign` is absent (A5).
- `go.mod` stays at `v1.26.3` (A4). `fleet/go.mod` is untouched (A11).
- Handwritten installers go only if 0027's refusals still refuse (A8).
- The next root `v*` tag is the live check (A10). It is not pushed by this plan.

## Scope

In scope: `selfupdate-release.json`, `.github/workflows/ci.yml`'s release build and publish jobs, `cmd/mcp-server-magictools/update.go`'s platform list and selector, and the installer scripts if A8 passes.

Out of scope: 0053, `fleet/`, note signing, archives, a `go.mod` bump, recall, socratic-thinker, and turning on immutable releases or a tag ruleset from the tree. Those two settings are named in Verification as owner actions before the first tag.

## Grounding Reference

Drafted 2026-12-17 against this repository, magic-cli-remote `ci.yml:791-824`, prepare-commit-msg `ci.yml:105-139`, and go-selfupdate-lib tags `v1.26.3` (`1dffdc9dee24a7534513dc51c9039408be37c09b`) and `v1.26.4` (`70358cb2fdef26c66c2e7fb1d16d0829f44c409b`). The workflow diff between those tags is empty.

Phase R0 re-reads every cited line. A mismatch stops the phase.

## Prerequisites

| ID | Prerequisite | Needed before | State at drafting |
| :--- | :--- | :--- | :--- |
| G1 | This PLAN approved, and the owner says `proceed` | R0 | not yet |
| G2 | Immutable releases enabled on this repository, and a tag ruleset limiting `v*` creation to the owner | the first tag, not the commit | not verified from the tree. The owner confirms both before the tag (A10) |
| G3 | 0053 has not folded this edit into its commit | the commit | 0053 R12 forbids that |

## Implementation Steps

### Phase R0: re-ground (read-only)

1. Re-read `ci.yml:120-219`, `:430-535`, `update.go:20-77`, and the service setup and uninstall command names the installer hooks must call.
2. Re-read both reference jobs and both release specs.
3. Confirm `git diff --stat v1.26.3 v1.26.4 -- .github/workflows/build-selfupdate-release.yml .github/workflows/publish-selfupdate-release.yml` is empty.
4. List 0027's refusal rows that `TestInstallerParity0027` must keep.

Files: none, other than this execution record.

Exit: the hook names and the 0027 rows are written down. A missing command is reported. It is not invented.

### Phase R1: the spec and the workflows

Rows A1 to A7, A4, A11.

1. Write the tests named in the MADR. See them fail on today's tree.
2. Add `selfupdate-release.json` as A6 and A7 decide. Hooks are the commands R0 named.
3. Add the build job and replace the publish job. Delete the hand-rolled cross-build, checksum and staging steps that the build workflow now owns. Do not delete `installer-check` until R2 says the generated installers pass.
4. Point `update.go` at the spec's platforms and selector. Leave the managed installer and the service lifecycle.
5. `git diff --exit-code -- go.mod go.sum fleet/go.mod`.

Exit: A1 to A7 green, plants caught. `fleet/` unchanged.

### Phase R2: installers

Row A8.

1. Generate the installers from the spec in a test, and run 0027's refusal rows against them.
2. If every row still refuses, delete `scripts/install.sh` and `scripts/install.ps1` and point the README one-liner at the generated names. The asset names stay `install.sh` and `install.ps1`.
3. If any row would succeed, stop. Keep the scripts. Name them as extras in the spec. Record the row that failed. Do not weaken the test.

Exit: either the scripts are gone and A8 is green, or the stop is recorded and the pipeline from R1 still stands.

## Verification

- The tests above, on this machine. No release job runs. No `gh release` command runs (A9).
- `make check-records` and `make markdownlint` exit 0.
- Before the first tag, the owner confirms immutable releases and the `v*` tag ruleset (G2). The tag push is a separate ask. Its publish log is copied into the execution record. The PLAN is not `complete` without it (A10).

## Rollout

One commit, when the owner asks for it. Not mixed with 0053. The tag is later, and only after G2.

## Rollback

Revert the commit. The mcplib publish pin and the handwritten build return. No release was mutated.

## Completion Criteria

- R1's rows are green and the plants were caught.
- R2 either replaced the installers or recorded the 0027 row that stopped it.
- The next root `v*` tag's publish job exits 0 and the release is immutable.
- The status moves to `complete` only when that tag run is recorded.

## Execution record

Passes are numbered as they run: `Phase <name>, pass <n> (<date>)`, each with the commands, exit codes and the plants' `CAUGHT` lines.
