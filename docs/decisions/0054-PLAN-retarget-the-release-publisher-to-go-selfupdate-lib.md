---
status: "superseded by 0055-PLAN-adopt-go-selfupdate-lib-release-pipeline.md"
date: 2026-12-17
associated-madr: "0054-MADR-retarget-the-release-publisher-to-go-selfupdate-lib.md"
---

# Implement: retarget the release publisher to go-selfupdate-lib

Superseded by [0055-PLAN-adopt-go-selfupdate-lib-release-pipeline.md](0055-PLAN-adopt-go-selfupdate-lib-release-pipeline.md). Do not execute this plan.

Associated MADR: [0054-MADR-retarget-the-release-publisher-to-go-selfupdate-lib.md](0054-MADR-retarget-the-release-publisher-to-go-selfupdate-lib.md)
(`accepted` 2026-12-17). Row IDs are that record's.

Nothing here runs until the owner says `proceed` or `do phase N`. This change is not part of
[0053-PLAN-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-PLAN-move-the-magictools-runtime-onto-go-mcp-lib.md).

## Goal

- `.github/workflows/ci.yml` calls go-selfupdate-lib's publish workflow at `70358cb2fdef26c66c2e7fb1d16d0829f44c409b` (P1).
- The four `with:` inputs are unchanged, and `bridge-release` is absent (P2).
- `go.mod` and `go.sum` are unchanged (P3).
- No release is mutated (P4). The next root `v*` tag is recorded when the owner pushes it (P5).

## Scope

In scope: the `uses:` line of the `publish` job, a test that pins it, and the index line for this record if the status changes.

Out of scope: 0053's runtime change, `go.mod`, the installers, recall, socratic-thinker, and `build-selfupdate-release.yml`.

## Grounding Reference

Drafted 2026-12-17. The MADR's citations are the list. Phase P0 re-reads `ci.yml:520-535` and the called file at `v1.26.4`.

Facts this PLAN rests on:

- `ci.yml:530` is the mcplib SHA. `ci.yml:531-535` are the four inputs. `bridge-release` is absent.
- `v1.26.4^{commit}` of go-selfupdate-lib is `70358cb2fdef26c66c2e7fb1d16d0829f44c409b`.
- `go.mod` requires `go-selfupdate-lib v1.26.3`. This change does not edit that line.

## Prerequisites

| ID | Prerequisite | Needed before | State at drafting |
| :--- | :--- | :--- | :--- |
| G1 | This PLAN approved, and the owner says `proceed` | P0 | not yet |
| G2 | 0053 has not folded this edit into its change | the commit | 0053 R12 forbids that. If 0053 has already landed, this change still replaces the pin it left |

P0 may run before 0053. The commit may land before or after 0053. It must not be the same commit.

## Implementation Steps

### Phase P0: re-ground (read-only)

1. Re-read `ci.yml:520-535`.
2. Re-read go-selfupdate-lib's workflow at `v1.26.4` for `TAG:` env assignment, `release-latest-flag.sh`, and the null-delimited upload.
3. Confirm `git grep -n signer-repo scripts` is empty.

Files: none, other than this execution record.

Exit: the three reads match the MADR. A mismatch stops the phase.

### Phase P1: the pin

Rows P1, P2, P3, P8.

1. Write `TestPublishWorkflowPin` and `TestPublishInputsUnchanged` where the repository's workflow tests live, or in a small Go test that reads `ci.yml` if no workflow test package exists. See them fail on today's tree: the pin is still the mcplib SHA, so P1's test fails closed until the line moves. Plant each as the MADR says, in a scratch copy.
2. Replace the `uses:` line. Do not edit `with:`. Do not add `bridge-release` or `sign`.
3. `git diff --exit-code -- go.mod go.sum`.
4. `git grep -n signer-repo scripts` empty.

Files: `.github/workflows/ci.yml`, and the new test file. Nothing else.

Exit: both tests pass, both plants were caught, `go.mod` is clean.

## Verification

- The tests above, on this machine. No release job runs.
- `make check-records` and `make markdownlint` exit 0.
- No `gh release` command runs (P4).

## Rollout

One commit, when the owner asks for it. It is not mixed with 0053. The next root `v*` tag is the live check (P5). That tag is a separate owner ask. This PLAN does not push it.

## Rollback

Revert the commit. The pin returns to the mcplib SHA. No release was mutated, so nothing is unpublished.

## Completion Criteria

- P1, P2, P3 and P8 are green, and the plants were caught.
- P5 is recorded when the owner pushes the next root `v*` tag and its publish job exits 0. Until then this PLAN stays `in-progress` after the commit, not `complete`.
- The status moves to `complete` only when that tag run is recorded.

## Execution record

Passes are numbered as they run: `Phase <name>, pass <n> (<date>)`, each with the commands, exit codes and the plants' `CAUGHT` lines.
