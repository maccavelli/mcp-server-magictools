---
status: in-progress
date: 2026-12-22
associated-madr: "0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md"
---

# Implement: build CSSA into fleet as the telemetry and logging engine

Associated MADR: [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
(`accepted` 2026-12-15, "Accept all; draft PLANs (Recommended)"; amended by its record passes 2, 3, 4 and 5, status
still `accepted`). Row IDs (S, W, A, D, P, R, L, C, B, X, T, O, Q, Y, I, J, K) and section numbers are that record's. Phase
names CS0 to CS6 are the MADR's "Phase outline the PLAN will take" (0046-MADR:3420-3488 at `8418c2a`). The HFSC phases
P0, PS and P1 to P8 belong to
[0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md)
(`accepted` 2026-12-15; its P7 is dropped, 0044 rows G2 and G6), and LV0 to LV3 to the PLAN of
[0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md),
~~not yet written~~ *record pass 6, 2026-12-17:* written, status `proposed`, not approved; this PLAN names them only to place its own phases against them, and cites the LV phases by 0047's
MADR phase outline and, where 0047's PLAN has a step, by that PLAN.

Nothing here runs until the owner approves this PLAN and says `proceed`, `execute the plan` or `do phase N`.

Prerequisite IDs in this PLAN are `PR1` to `PR12`. They are not state-table rows; the MADR's `Q` letter names its
owner rulings, so this PLAN does not reuse it.

*Record pass 5, 2026-12-15.* This draft follows the MADR's record pass 5 and the review of this PLAN. Two owner
rulings of 2026-12-15: PR7, "Stdlib generator" (closed; no MADR amendment needed), and `get_internal_logs`, "Keep args,
cap at 256 KiB (Recommended)" (MADR row L21, mapped in CS3; follow-up 1 closed into it). Review fixes: A23's departure
note, PR7's cost text, the `fleet/go.mod` row, the `diagnostic_handlers.go` row and CS5's file names. Replaced text is
struck through, not deleted. ~~The status stays `proposed`.~~ *Record pass 5, second set, 2026-12-15:* L21's floor
(`MaxOutputBytes` at least one 16 KiB record plus the truncation line, a lower value a registration error) added to
its map row and CS3's step 1, with its test case and plant, and "left out" read as "left out by the byte cap".

**Accepted, 2026-12-15.** The owner ruled "Accept all, commit (Recommended)", subject to the coordinator's final delta
check: this PLAN is `accepted`, as is the MADR's record pass 5. Each phase still waits for the owner's `do phase N`;
the owner commits and cuts tags.

**Amendment, 2026-12-17 (record pass 6).** Factual re-ground at `753abd4`. No decided row changes. The status stays
`accepted`. CS0 has not run. Code since `8418c2a` outside `docs/` is `CLAUDE.md` from line 131, so the smoke-gate
cites hold. Sampled production lines in the MADR's grounding still match. 0025's PLAN is `accepted` and unexecuted.
go-mcp-lib's 0024 and 0025 are `accepted` and untagged; this PLAN still does not wait on `v0.2.0` (row Y7). 0047's
PLAN exists and is `proposed`, so PR8 is not met. The unblocked CSSA work is CS0, then CS1 beside 0044's PS. CS2
waits for PS. CS3's tag waits for PR8. CS4 waits for the S4 record and for 0025's Phase 6.

**Amendment, 2026-12-18 (record pass 7).** Follows the MADR's record pass 7. No decided row changes. Replaced text is
struck through, not deleted. The status stays `accepted`.

- 0044's PS has run passes 1 and 2 (2026-12-18, 0044's PLAN execution record) and has not exited; its code is
  uncommitted, so PR4 is still not met.
- CS2's queue is met by PS. PS pass 1's `Listen` refused a non-zero queue (0044 PS deviation 3), which would have
  stopped CS2 at its step 1. The owner ruled on 2026-12-18, verbatim, "Implement the queue in PS now (Recommended)"
  (0044 row G10): PS builds the non-zero queue before it exits. CS2 configures 16 slots, a queue of 64 and the 10 s
  queue wait, and edits nothing under `fleet/internal/`. PR4's row, CS2's steps 1 and 2 and A19's map row are
  annotated.
- The S4 record is written: [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md)
  and its PLAN, both `proposed` (PR9 already says so).

**Amendment, 2026-12-18 (record pass 8; pending the owner's re-approval).** Follows the MADR's record pass 8. The
status stays `accepted` for everything this pass does not touch; the changes below bind once the owner re-approves
the pass. Replaced text is struck through, not deleted.

- The owner ruled on 0047's missing-case review item R6, verbatim, "Add `pattern` to 0046's profile". Row S13 is
  amended and row S22 added, **open** (how a `pattern` meets redaction). S13's map row gains the `pattern` cases and
  plants. CS1, which builds S13, does not build `pattern` until the owner re-approves the pass and rules S22; if CS1
  exits first, 0047's LV1 adds the `pattern` cases inside CS3, before the tag (0047-PLAN, LV1 step 3).
- Row Y6 is amended (0047's review, defect 8): CS3 step 9's CHANGELOG entry names 0047's public `collect` API and the
  profile's `pattern`, and Y6's read checks the `collect` API, with a plant.
- 0047's MADR is `proposed` again (its record pass 5) with four open rows, one of which (V52) stops 0047's LV1 and so
  CS3's tag step; PR8 is unchanged and still not met.
- Row count: 188 rows, 185 decided, 1 open (S22), 2 out of scope, as before plus S22.

**Amendment, 2026-12-19 (record pass 9; pending the owner's re-approval).** Follows the MADR's record pass 9. The
status is `proposed`, by the owner's ruling "Set proposed until you re-approve (Recommended)", until the owner
re-approves the MADR's record passes 8 and 9 and this PLAN; CS1 does not start before then. Replaced text is struck
through, not deleted.

- Catalog event and state schemas are JSON Schema 2020-12 documents in the MADR's catalog dialect (Q30), validated by
  `github.com/google/jsonschema-go` (Q31) from one new package, `fleet/cssa/internal/schema`, built in CS1.
- S22 is decided ("Check the pattern before redaction (Recommended)"); S23 (the union rules) and S24 (additive only)
  are new; S13, S8, X3, Y2 and Y6 are amended. Their map rows follow.
- `fleet/go.mod`: CS1 makes jsonschema-go direct unless 0044's P2 has; it is in 0044 F2's set, so Y2 holds.
- PR7 stands: S8's generator of the wire DTOs' schemas stays standard-library, and X3 keeps jsonschema-go out of
  every `fleet/cssa` package but `internal/schema`.
- Row count: 193 rows, **191 decided** (S22 ruled; S23, S24, Q30, Q31, Q32 added), 0 open, 2 out of scope.
- *Delta check, 2026-12-19 (with 0047's record pass 6 delta check):* the S13 row's stale record pass 8 plant is
  struck, its `^[0-9a-f]{32}` plant names a member wider than 32 bytes, and it gains the case that an `enum` member
  needs no `maxLength` (the MADR's section 3, as corrected). Row count unchanged.

## Goal

- `fleet/cssa/...` exists in the nested module `github.com/maccavelli/mcp-server-magictools/fleet`, as specified in
  sections 2 to 13 and Appendix A of the MADR, built on 0044's `fleet/internal/{ipc,frame,handshake}` and never
  rebuilding them (section 2, "Shared primitives").
- `fleet/orchestrator` writes the version 2 tool-outcome signal (Appendix A.10), and `fleet/diagnostics.RegisterTool`
  is deprecated (row O5).
- CSSA's own `fleet/v*` tag (row Y6) is published after CS3: `fleet/v0.4.0` if 0044's P5 has tagged `fleet/v0.3.0`
  first, otherwise `fleet/v0.3.0`.
- MagicTools adopts CSSA (section 14 steps 2 and 3, phases CS4 and CS5) after the one S4 change of row K1, and the
  legacy internal to MagicTools (the UDP server, the ring slog handler and the mmap ring) is gone (row Y10).
- The MADR's state table has ~~186 rows: **184 decided**~~ 187 rows: **185 decided** (*record pass 5, 2026-12-15:* L21
  added), 2 out of scope (R9, Y8), none open (*record pass 9:* 193 rows, **191 decided**). Every one of the ~~184~~ 185 appears in
  [Rows-to-tests map](#rows-to-tests-map), each test first seen to fail on a planted defect in a scratch copy.

## Scope

In scope, by phase (each phase's file list is in its section):

| Phase | Content | Decided rows whose test it first writes |
| :--- | :--- | :--- |
| CS0 | Re-ground every cited line; T2's observation-slot check at the core version `fleet/go.mod` requires (Y7); the read-only `HFSC_LLM_TRACE` search of sibling sources (Y9, O7); the unverified list; the state of 0025, 0044, 0049 and 0050-REPORT | 0 (read-only; gates T2, whose tests CS3 writes, and O7's search) |
| CS1 | `cssa`, `redact`, `logs`, `metric`, `query`, `dashboard`, `runtimemetrics`, `wire`, `internal/{ring,window,state}`; the CSSA boundary tests; *record pass 9:* `internal/schema`, the catalog documents | 61 (*record pass 9:* 64, with S22, S23 and S24) |
| CS2 | `internal/export` and `collect` on 0044's PS packages; A.9 with vectors C1 to C3 | 58 |
| CS3 | `cssamcp`, `hfsccssa`, `cssatest`, the `fleet/orchestrator` version 2 change, the `RegisterTool` deprecation, 0047's LV1; the consumer smoke, the CHANGELOG and the tag | ~~11~~ 12 (with L21; *record pass 5, 2026-12-15*) |
| CS4 | MagicTools self-adoption (section 14 step 2), with or after P6, after the S4 change | 12 (O2, J2 and Y5 verified by another record; J1 and K3 partly) |
| CS5 | MagicTools collector (section 14 step 3), the internal legacy deletion (Y10), 0047's LV2 and LV3 | 18 (K1 partly verified by 0044's PLAN) |
| CS6 | Benchmarks and native runs that need a host precondition | 0 (finishes Y3's native record) |
| Every phase | K4, read over the execution record at each phase's exit | 1 |
| Owner rulings | Q1 to Q29 (23 rows), each carried by the rows it names; mapped where the last of those is first tested | 23 (*record pass 9:* 26, with Q30 to Q32) |

The counts add to ~~184~~ 185 (*record pass 5, 2026-12-15*; *record pass 9:* 191). A row split across phases (S7, S18 to S21, L2, L5, P1, P2, P4, X1 to X3, A7, A9, T1, T4, T7, T9,
O7, J1, K3, Y3) is counted where its test is first written; the map names every phase it touches.

*Departures from the MADR's phase outline, recorded 2026-12-15* (each changes when a row is tested, not what it
decides):

- S9 is listed in both CS1 ("S1–S21") and CS2; it needs PS's packages, so it is CS2's.
- P5 and P7 (the outline's CS1, "P4–P7") test `cssa.changed` and reader-session subscriptions, which exist only on the
  wire; `query.Reader` (section 4) has no subscription. They move to CS2.
- L7 and L8 are listed in both CS1 ("L1–L12") and CS5; both need the gateway, so they are CS5's.
- ~~A15 and A23 are listed in both CS2 ("A1–A23") and CS5; both need MagicTools (K1 names A23's test at CS5), so they
  are CS5's.~~ *Corrected 2026-12-15 (record pass 5):* A15 is listed in both CS2 ("A1–A23") and CS5, and needs
  MagicTools, so it is CS5's. A23 is listed only in CS2's "A1–A23", not among the outline's CS5 rows
  (0046-MADR:3471-3476 at `4544c76`); it moves to CS5 because row K1 (0046-MADR:2380 at `4544c76`) names its test,
  `TestSecondaryInstanceHasNoCollector`, at CS5, and a secondary's collector exists only in MagicTools.
- X3 is written in CS1, where Y1 and Y2 first need it, and extended in CS3; the outline's "X3 (the root half)" in CS4
  is the root module's direct go-sdk gate, `TestNoDirectGoSDKImports`, which the S4 record enables (0044 I4), and
  CS4 only checks it green.
- O7's gate test, `TestNoLLMTraceDependencyAfterS4`, has no outline phase; it is written in CS4 beside Y9.
- P2's dial cases need the producer's `cssa.logs.setLevel` handling, 0047's LV1, so they are written in CS3.

Out of scope:

- Rows R9 (long-term history, a later history-adapter record, owner ruling Q2) and Y8 (the DuckDuckGo pilot, held by
  the owner on 2026-12-15).
- Section 14 step 4 and the last cutover. The legacy that faces sub-servers, `MCP_LOG_FILE`, `ORCHESTRATOR_LOG_LEVEL`,
  the `fleet/diagnostics.RegisterTool` deletion and Q28's legacy variables, waits for the sub-server adoptions (row
  Y10); L20's last case and Q28's deletion are therefore not tested here.
- 0044's phases, including PS, which builds the three shared packages; the S4 record's own work (MagicTools' runtime
  migration, the root `go.mod` `require` and `replace`, the amendment of 0048's B3, the release check, the go-sdk log
  handler's deletion); 0025's Phases 6 to 8; 0047's LV0 to LV3. Each runs under its own PLAN; LV phases land inside
  CS0, CS3 and CS5 as [Cross-record order](#cross-record-order) says.
- go-mcp-lib's `docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md` and its tag.
  This repository never edits go-mcp-lib.
- Recall, Socratic Thinker and MagicDev (row Q29), and duckduckgo (row Y8).
- Any edit to a MADR. A discovered need goes to the owner as a deviation (see [Stop rules](#stop-rules)).

## Grounding Reference

Drafted on 2026-12-15 against this repository's `main` at `8418c2a`, which carries 0044's PLAN and the record passes
of 0044, 0046 and 0047 of that day. The MADR's lines were last re-grounded at `f7aa23c` (record pass 2) and, for rows K1 and K3, at `69f0985`
(record pass 3). This PLAN re-reads no cited line itself; phase CS0 re-grounds every cited line at the head it starts
from.

Facts this PLAN rests on, read at `8418c2a`:

- `fleet/` holds `diagnostics`, `orchestrator`, `recall`, `stdio`, `doc.go`, `CHANGELOG.md`, `go.mod`, `go.sum`; no
  `cssa/`, no `hfsc/` and no `internal/`.
- `scripts/plants/` holds no `0044-*` or `0046-*` case file; `scripts/plant.py` runs one plant per case from a JSON
  case file in a scratch copy and prints `CAUGHT` or `FAIL` (0044 PLAN, "Grounding Reference").
- The `Makefile` has `test` (`:63`), `race` (`:67`), `lint` (`:79`) and `smoke-gate` (`:88`), and no pre-add target;
  this repository's `CLAUDE.md` says no pre-add command is defined.
- The MADR's state table: 186 rows, 184 decided, 2 out of scope (R9, Y8), 0 open, counted by a Python read of the
  table's ID and Outcome cells. *Record pass 5, 2026-12-15:* 187 rows, 185 decided (L21 added), counted the same way.
- go-mcp-lib's 0024 MADR is `accepted`; it adds exactly two exported names, `mcp.ResourceError` and
  `transport.StdioWithLimits` (its row V01), and lifts the codec bound so the frame governs (its V44 to V48).

## Prerequisites

| ID | Prerequisite | Needed before | State at drafting |
| :--- | :--- | :--- | :--- |
| PR1 | This PLAN approved, and the owner says `proceed` or `do phase CS0` | CS0 | not yet |
| PR2 | 0048 implemented, `fleet/v0.2.0` published (row Y1) | CS1 | met (0048 PLAN `implemented`) |
| PR3 | 0044's PLAN accepted, so PS, P1 and P5 have an approved recipe | CS0 | met (accepted 2026-12-15; committed at `8418c2a`) |
| PR4 | 0044's PS landed: `fleet/internal/{ipc,frame,handshake}` with HFSC's vectors V1 and V2 | CS2 | not yet. *Record pass 7, 2026-12-18:* PS has run two passes and has not exited; its code is uncommitted. By the owner's ruling of 2026-12-18 (0044 row G10) PS also builds the non-zero admission queue CS2 needs |
| PR5 | 0044's P1 landed: `fleet/hfsc` (`hfsccssa` imports it, section 2) | CS3 | not yet |
| PR6 | CS0's T2 observation-slot check passed at the core version `fleet/go.mod` requires (row Y7) | CS3 | not yet run |
| PR7 | The owner's ruling on the schema generator's dependency (see [Schema generator dependency, ruled](#schema-generator-dependency-ruled)) | CS1's S8 step | ~~**open**~~ met: ruled 2026-12-15, "Stdlib generator" (*record pass 5*). *Record pass 9:* unchanged by Q31; jsonschema-go validates catalog documents in `cssa/internal/schema` and generates nothing |
| PR8 | 0047's PLAN approved, and its LV1 landed inside CS3 (the tag carries 0047's fleet side, row Y6) | CS3's tag step | ~~0047 PLAN not yet written~~ *record pass 6, 2026-12-17:* written, `proposed`, not approved; LV1 not landed. The prerequisite is unchanged |
| PR9 | The S4 record (MADR and PLAN) accepted and approved, and its one change landed: the runtime move, the root `require` and `replace => ./fleet` with the release tag gate (0044 F5), 0044's P6, and the go-sdk log handler's deletion (row K1) | CS4 | ~~not yet written~~ *2026-12-17:* [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md) and its PLAN, both `proposed`. The gate is unchanged |
| PR10 | 0025's PLAN Phase 6 executed (rows J2, O2) | CS4's first CSSA commit | not executed at drafting (0046 J1); CS0 records it |
| PR11 | CS0's sibling search found no `HFSC_LLM_TRACE` producer, or the owner has ruled on each one found (rows O7, Y9) | the S4 change, and so CS4 | not yet run |
| PR12 | 0049's build landed, for Windows primary-bind tests (K3) | CS4's and CS5's Windows primary-bind runs; until then they skip, naming 0049 | 0049 PLAN `in-progress` |

### Schema generator dependency, ruled

*Ruled 2026-12-15 (record pass 5).* The owner chose option 2, "Stdlib generator": S8's schema generator, in
`cssa/wire`'s tests, uses the standard library only (reflection over the DTOs), and no module is added. The review
found that this needs no MADR amendment; the MADR's section 2 is annotated for later readers (record pass 5), and no
row changes. S8's generator has no ordering against 0044's P2. X3's `TestCSSAImportBoundaries` keeps
`jsonschema-go` out of every `fleet/cssa` package's test imports (S8's map row). The item as drafted follows, with its
cost text corrected. *Record pass 9 (owner ruling Q31):* "every `fleet/cssa` package" reads "every `fleet/cssa`
package but `internal/schema`", which imports jsonschema-go to validate catalog documents; S8's generator is
unchanged.

Section 2 says "Schema generation is test-only, as in 0044", and row Y2 allows no direct requirement beyond 0044 row
F2's set, which includes `github.com/google/jsonschema-go` (0044's P2, for its generator and golden test only). The
same section lists CSSA's direct dependencies as the standard library, `x/sys`, `go-winio`, go-mcp-lib in `cssamcp`,
and "the dependencies `fleet/hfsc` already declares in 0044, reached in `hfsccssa` only". Read one way, CSSA's S8
generator may use `jsonschema-go` in `cssa/wire` test files; read the other, only `hfsccssa` may reach it. This PLAN
does not pick. For the owner before CS1's S8 step, recommended first:

1. *Recommended:* X3's allowlist names `jsonschema-go` for `fleet/cssa/wire` test files only, as 0044's L3 does for
   `hfsc/wire`, and S8's generator lands after 0044's P2 has made it direct (Y2: CSSA makes no module direct). Cost: a
   one-line MADR amendment to section 2's list; S8's generator waits on 0044's P2.
2. A standard-library generator in `cssa/wire`'s tests (reflection over the DTOs), no module added. Cost: more test
   code to write and review; no ordering against 0044's P2. *Corrected 2026-12-15 (record pass 5):* no MADR
   amendment. **Chosen** ("Stdlib generator").
3. Committed hand-written schemas, held to the DTOs by S8's golden test alone. Cost: the "Go DTOs are the single
   source of truth" rule (section 6, "Schema identity") holds only through the golden test. *Corrected 2026-12-15
   (record pass 5):* it would also have needed a MADR amendment to that rule.

~~Until ruled, CS1 builds everything else, and S8's generator step stops.~~ *Record pass 5:* ruled; S8's generator
step is part of CS1.

### go-mcp-lib core version (row Y7)

**No CSSA phase needs go-mcp-lib `v0.2.0`, so it is not a gate of this PLAN.** `cssamcp` calls only what exists at
`v0.1.0` (`Server.Observation` and its "already installed" error, `UseMiddleware`, result `_meta`, tool
registration). 0024's additions are not used:

- `ImageResult` and `ResourceLinkResult`: CSSA returns no image and no resource link.
- `mcp.ResourceError`: CSSA serves no MCP resource.
- The lifted codec bound and `transport.StdioWithLimits`: CSSA's own wire is `fleet/internal/frame` at 256 KiB
  (section 9), not go-mcp-lib's codec, and no CSSA MCP result is meant to exceed go-mcp-lib's default 4 MiB frame,
  which 0024 keeps as the default (its ~~V51~~ V48; *corrected 2026-12-15, record pass 5*). See
  [Follow-ups for review](#follow-ups-for-review), item 1, closed into MADR row L21 (the tool's text capped at 256 KiB).

So: CS1 and CS2 build without go-mcp-lib; CS3 builds `cssamcp` on whatever core tag `fleet/go.mod` requires, `v0.1.0`
until 0044's P5 moves the fleet module to `v0.2.0`, and Y7's pinned `v0.1.0` build runs in every CS3 pass whatever
`fleet/go.mod` requires. If 0044's P5 lands after CS3, CS3's `cssamcp` tests run again at that move (0044 F4). The
root module requires go-mcp-lib only from the S4 change, which CS4 and CS5 follow; they build against the version
that change sets without using its additions. Gate R of 0044's PLAN is not a prerequisite here.

## Cross-record order

The owner's interleaving of 2026-12-15 governs. Where the MADR's outline places CS5 "beside 0044's P7", that yields:
0044's P7 is dropped (0044 rows G2 and G6), and no 0044 phase sits beside CS5.

| Step | This PLAN | Beside it, under its own PLAN |
| :--- | :--- | :--- |
| 1 | CS0 | 0044 P0; 0047 LV0 with CS0. 0025's Phases 6 to 8 run independently, with Phase 7's HFSC half dropped (0044 U8) |
| 2 | CS1 | 0044 PS and P1 to P4 |
| 3 | CS2, after 0044's PS | 0044 P1 to P4 |
| 4 | CS3, after CS2 and after 0044's P1 (`hfsccssa` imports `fleet/hfsc`); 0047's LV1 inside it, before the tag; then CSSA's tag: `fleet/v0.4.0` if 0044's P5 tagged `fleet/v0.3.0` first, otherwise `fleet/v0.3.0` | 0044 Gate R, P5 and its tag, in either order against CS3 (K2) |
| 5 | — | The S4 change (0044 K1, this record's K1): the runtime move, the root `require` and `replace => ./fleet` with the release tag gate (0044 F5), 0044's P6, and the go-sdk log handler's deletion at `internal/client/lifecycle.go:292-308` |
| 6 | CS4, with or after P6, and only after the S4 change | — |
| 7 | CS5, after CS4 (row Y10 governs its deletions); 0047's LV2 and LV3 inside it, after S4 | — |
| 8 | CS6 | 0044 P8 |

The shared lines, in K1's order: `internal/client/lifecycle.go:292-308` (the go-sdk handler, with `handleLLMTrace` and
`handleHFSCChunk`, deleted once in the S4 change; CS4 removes the rest of the LLM-trace path, Y9);
`internal/client/lifecycle.go:767-789` (P6 adds `MCP_HFSC_ENDPOINT`; CS5 adds `MCP_CSSA_ENDPOINT`,
`MCP_CSSA_CREDENTIAL`, `MCP_CSSA_LOG_LEVEL` and the per-spawn `MCP_LLM_TOKEN`, and keeps P6's);
`cmd/mcp-server-magictools/main.go:520-536` (P6 moves `ipc.ListenPrimary` ahead of `startBackgroundWorkers` and
`executeBootSequence`; CS5's primary-only collector, Q24, rests on that reorder).

### Shared-file ownership

Files that more than one phase, here or in 0044's or 0047's PLANs, writes. The writers column is the order in which
the phases land. **Rule (as 0044's PLAN): the phase that lands later rebases onto the earlier one's commit and
re-tidies** (`go mod tidy` in `fleet/` for the module files; the file's own tests and the Python harness for the
scripts); it never reverts or rewrites the earlier phase's lines without a deviation entry.

| File | Writers, in landing order | Note |
| :--- | :--- | :--- |
| `fleet/go.mod`, `fleet/go.sum` | 0044's PS, P1, P2, P4, P5; this PLAN's CS1 and CS2 between or beside them | CSSA adds no direct requirement (Y2). CS1 and CS2 write the files only through a re-tidy after a rebase~~, or if PR7's option 1 is ruled (after 0044's P2)~~ (*record pass 5, 2026-12-15:* clause dropped; 0044's P2 makes `jsonschema-go` direct, and PR7 is ruled for the standard library). `runtimemetrics` and `collect` import `x/sys` only once PS has made it direct; before that, `runtimemetrics` uses `syscall`'s `GetProcessTimes` on Windows (section 2 allows either). *Record pass 9 (Q31):* CS1 moves `github.com/google/jsonschema-go` from `// indirect` to direct, at the version the graph selects (`v0.4.3` today), unless 0044's P2 has already; the later of the two re-tidies |
| `fleet/cssa/collect/**` | 0046's CS2, then 0047's LV1 inside CS3 | *(2026-12-16 amendment, 0047's LR4, owner ruling "In LV1, inside CS3 (Recommended)":)* CS2 builds `collect`; LV1's step 5 adds the collector-side plumbing for the level dial (the `cssa.control.setLevel` dispatch to a host function, the per-session `cssa.logs.setLevel` request, the hook at log-session open, per-server cut-over state, the public control-session client) on CS2's tree before CSSA's tag; no other LV phase writes it. 0047's PLAN carries the same row |
| `fleet/CHANGELOG.md` | 0044's P5 and this PLAN's CS3, in whichever order the tags are cut (K2) | Each entry names the other engine's packages present as "unstable, unreleased"; `changelog-source` stays at one occurrence |
| `scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py` | 0044's P5 (its eight packages) and CS3 (the twelve public CSSA packages, Y4) | `PACKAGES` gains each engine's list; neither removes the other's |
| `scripts/fleet_boundary_check.py`, `scripts/fleet_boundary_check_test.py` | 0044's P5 and CS3 (`changelog-unreleased`, whichever lands first adds it), and the S4 change (B3's amendment and the release check) | The other of P5 and CS3 only calls the case. A case added under another name or interface is a deviation, not a reuse |
| `cmd/mcp-server-magictools/dashboard_views_ext.go`, `cmd/mcp-server-magictools/dashboard_views_mid.go` | 0025's Phase 6 (`cssa_sync` deleted, O2), then P6 (HFSC cards and keys removed, 0044 U3, I1), CS4 (the dashboard on the read API, I2's check, I3's label renames), 0047's LV3 inside CS5 (the level dial) | CS4 rebases onto the tree without HFSC cards (K1) |
| `internal/client/lifecycle.go` | P6 (the handler deleted, `MCP_HFSC_ENDPOINT` added), CS4 (the rest of the LLM-trace path, Y9), CS5 (the CSSA and LLM spawn variables, `MCP_LOG_FILE` pointed at the legacy file, L20, and the child stderr adapter, L8) | CS4 and CS5 rebase onto the S4 change; CS5 keeps `MCP_HFSC_ENDPOINT` (`TestSpawnLogSignal`) |
| `cmd/mcp-server-magictools/main.go` | P6 (the boot reorder), CS4 (MagicTools' engine, host logging through `logs.Handler`, the TUI dashboard on the read API), CS5 (the primary-only collector; the process-wide `llmToken` retired, T10), 0047's LV2 and LV3 inside CS5 | CS4 and CS5 keep the reorder (`TestPrimaryBoundBeforeFirstSpawn`) |
| `internal/testsafety/live_service_isolation_test.go` | P6 (builds K3's gate: fourteen variables, seven functions, nine helpers), CS4 (adds CSSA's default root and scans CS4's tests), CS5 (scans CS5's tests), 0047's LV2 | Each later phase extends the scan and the lists; none removes a variable, function or helper, or narrows the scan |
| `internal/handler/proxy_postprocess_helpers.go` | P6 (0044 P6's file list), CS5 (the typed outcome signal, the `token_spend` parse retired, T5, T7, T9) | CS5 rebases onto the S4 change |
| `internal/handler/proxy_pipeline_helpers.go` | P6 (0044 P6's file list), CS5 (the breaker reads the pool ledger, T5) | CS5 rebases onto the S4 change |
| `internal/handler/proxy_handlers.go`, `internal/handler/proxy_service.go` | P6 (the Tier-1 replacement, U5; the structured diversion, U6), CS4 (spans and the outbound `traceparent`, T1), CS5 (the mmap ring's last reader removed, Y10) | The mmap ring goes only after P6 replaced `interceptTier1Native`'s parking (Y10) |
| `internal/client/snapshot_helpers.go` | 0025's Phases 6 to 8, P6 (0044 P6's file list), CS4 (the measurement inventory, O4, I1) | — |
| `internal/telemetry/*` | 0025's Phases 6 to 8, P6 (`optimization_metrics.go`), CS4 (the inventory), CS5 (deletes `udp_server.go`, `ringbuffer.go`, `ringbuffer_handler.go`, Y10) | — |
| `internal/logging/*` | P6 (redaction at the frame taps), CS4 (host logging through `logs.Handler`), CS5 (the Badger log sink and the MCP log bridge retired, L13) | — |
| `internal/handler/diagnostic_handlers.go` | The S4 change (the runtime move off mcplib), CS4 (`get_internal_logs` through `cssamcp.RegisterInternalLogsTool`; *record pass 5, 2026-12-15:* `SelfCheck` at `:335`, its LLM-trace view and fields mapped by the inventory, O4, Y9), CS5 (its `source` filter, L7; *record pass 5:* `AnalyzeSystemLogs` at `:169`, tailing the fleet log file and the legacy file, L7, L20), 0047's LV3 inside CS5 (*record pass 5:* `UpdateConfig` at `:254`, and `setLevel` in `analyze_system_logs`) | If the S4 change already replaced `RegisterDiagnosticTool`, CS4 replaces that replacement. Lines at `4544c76`; each phase re-grounds them |

## Every-phase rules

### Hosts and heavy runs

Every phase that runs tests runs them on three hosts, never WSL:

| Host | How | Used for |
| :--- | :--- | :--- |
| This macOS machine | `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` for a heavy run; light runs direct | darwin/arm64 tests, fuzz, `make lint` under three GOOS |
| The Linux machine | `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need linux --no-wsl -- <command>`; add `--race` for a race run | linux/amd64 tests and every `-race` run |
| The Windows laptop, native | `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need windows -- <command>` | windows/amd64 tests, every `_windows.go` file |

- Heavy runs are full-module `go test ./...`, `make test`, `make race`, any `-race`, any fuzz run, `make lint` and
  0045's smoke gate (see [The live service (K3)](#the-live-service-k3)). They go through `run-heavy` or `run-on-host`,
  one per host at a time; the coordinator checks `run-heavy --status` before each and never places two of this PLAN's
  heavy runs, or one of this PLAN's beside 0044's, 0045's or 0047's, on one host at once.
- Light runs need no slot: a single-package `go test`, `go list`, `go vet` on one module, `gofmt -l`, the Python checks
  and their tests, the record checks.
- Fleet commands run with `GOWORK=off`; checks add `GOFLAGS=-mod=readonly`; only a tidy step writes `fleet/go.mod` and
  `fleet/go.sum`.
- **K4.** Each phase that adds a `_windows.go` file passes natively on the Windows laptop before its push. Every
  `run-on-host` line in the execution record names `--need`, and none names `--distro`. CS6 keeps only the benchmarks
  and any native run with a host precondition.
- The standard fleet test lines, by host:
  - macOS: `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...`
  - Linux: `run-on-host --need linux --no-wsl -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...`
  - Windows: `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...`
  - Race (Linux): `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./...`
  - Fuzz (macOS), one target per run: `run-heavy -- env GOWORK=off go -C fleet test -run '^$' -fuzz '^<Target>$' -fuzztime 10m ./<pkg>`
- New goroutine or timer tests (the exporter's backoff and flush timers, the collector's pre-auth timers, the sinks'
  deadlines) run with `-race -count=50` and `GOMAXPROCS=2` on the Linux machine and this macOS machine before the
  phase's commit, through `run-on-host --race` and `run-heavy`; no wall-clock deadline decides a test (the fake clock,
  `Options.Clock`).

*2026-12-20, owner ruling (coordinator `fleet/rulings.md`, "Full host runs before pushes"; CS1 pass 3, step A):* "not
every single commit requires that, use that sparingly before pushes". A phase or pass gates on this macOS machine
only: the pre-add checks, the changed packages' tests and `-race`, and the plants. The three-host suite, the Windows
native run and the Linux race run happen once, before a push, run by the coordinator; they are not repeated for a
phase or a pass. This narrows the host table above for phases and passes, and leaves it as the pre-push list.

### The live service (K3)

- No built binary of this module runs on any host, except inside 0045's smoke gate when `CLAUDE.md` requires the gate
  before a push. Never `make build`, `make run`, `make install`, `make version`, `go run` or `serve`.
- No agent, test or script of this PLAN starts, stops, signals or reconfigures the live MagicTools service. The one
  exception is 0045's smoke gate, which itself stops the service through the installed binary's `service stop`, runs
  the smokes in a scratch home, and restores it through `service start` with a restorer armed before the stop
  (`Makefile:88`; `CLAUDE.md:30-40`). Only the gate and the owner stop or start the service.
- Calling the running service's MCP tools is not part of any phase. No phase calls `reload_servers`, `wake_servers`,
  `sync_servers`, `update_config` or `execute_pipeline` on the live service.
- The gate is a heavy run, routed through `run-heavy` or `run-on-host`, never run bare, with the three host lines of
  `CLAUDE.md:45-48`:
  - this macOS machine: `run-heavy -- make smoke-gate`;
  - the Linux machine: `run-on-host --need linux --no-wsl -- make smoke-gate`;
  - the Windows laptop, native: `run-on-host --need windows -- python scripts/smoke_gate.py`.
- **Stop rules for the gate** (`CLAUDE.md:36-40`). A gate that exits 3 has left the service stopped; a gate that exits
  2 with `stale-marker` found a stop no restorer finished. In either case the agent runs nothing more against the
  service, stops the phase, and reports to the coordinator, quoting the gate's result file; the coordinator tells the
  owner, who restores (`python scripts/smoke_gate.py --recover`, or `service start`, `service status` and then
  `python scripts/smoke_gate.py --clear-marker`). No agent runs a recovery command.
- Every test that reaches one of MADR K3's seven functions, `ipc.ListenPrimary`, `ipc.AuthFilePath`,
  `config.DefaultCacheDir`, `hfsc.DefaultRoot`, `config.DefaultConfigDir`, `config.DefaultDataPath` and
  `config.DiscoverIDEConfig`, or CSSA's default root (section 9, `cssa.New` with an empty `Options.Root`), directly or
  through one of 0044 K3's nine helpers, `ipc.SocketPath`, `ipc.PipePath`, `ipc.DialPrimary`,
  `ipc.WriteAuthFileAtomic`, `ipc.ReadAuthFile`, `ipc.DialTCPFallback`, `config.DefaultLogPath`, `config.ResolvePaths`
  and `config.New`, first sets fourteen variables on every OS, to `t.TempDir()` values with `t.Setenv`: `TMPDIR`,
  `HOME`, `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_CONFIG_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `APPDATA`, `TMP` and
  `TEMP`; 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`; and `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_DB_PATH` and
  `MCP_MAGIC_TOOLS_CONFIG` (a file path under a `t.TempDir()` directory). On Windows `os.UserCacheDir` reads
  `LOCALAPPDATA`, `os.UserConfigDir` reads `APPDATA`, `os.UserHomeDir` reads `USERPROFILE` and `os.TempDir` reads `TMP`
  and `TEMP`; on Linux `os.UserConfigDir` reads `XDG_CONFIG_HOME`; an inherited `MCP_MAGIC_TOOLS_*` override reaches the
  live configuration or BadgerDB.
- **Explicit empty override** (owner ruling 2026-12-15 on 0044's follow-up P4-2, "Allow explicit empty override
  (Recommended)"). The gate accepts `MCP_MAGIC_TOOLS_CONFIG`, `MCP_MAGIC_TOOLS_CONFIG_DIR` or `MCP_MAGIC_TOOLS_DB_PATH`
  set to `""` only when every one of the ten OS variables above is set to a `t.TempDir()` value in the same test, so
  the default resolves inside the temporary directory; existing tests such as `internal/config/paths_test.go:45` stay
  as they are.
- The rule holds from CS1: a `fleet/cssa` test passes an explicit `Options.Root` under `t.TempDir()`, and a test of the
  default root sets the fourteen variables. `TestTestsIsolateFromLiveService`, built by 0044's P6, scans the root
  module and `fleet/`; CS4 adds CSSA's default root to its list and CS4 and CS5 extend its scan to their tests (K3).
- Windows primary-bind tests skip, naming 0049, until 0049's build has landed (PR12). A skip names the missing
  precondition (Y3); CS6's record shows each native test ran.
- The first-start migration this PLAN adds (Y9's deletion of stored `hfsc_trace` documents) runs in a built binary
  only inside 0045's smoke gate. Its test runs under `go test` on a scratch index.
- No CSSA test starts a process other than its own child; one that needs a child starts only its own and joins 0010's
  inventory. Producers, collectors and readers in tests run in process, over `net.Pipe`, or over sockets and pipes
  under `t.TempDir()` and a test-only pipe name.

### Repository rules

- **Pre-add.** This repository defines no pre-add wrapper (`CLAUDE.md`, "Pre-add checks"; the `Makefile` has no such
  target). The global fallback applies before staging: `gofmt -l` on the staged Go files (empty), and `golangci-lint`
  with `.golangci.yml` over the packages of the staged files under GOOS linux, darwin and windows. On this host that is
  `run-heavy -- env GOOS=<os> CGO_ENABLED=0 make lint`, once per GOOS, one at a time; `make lint` runs the root and the
  fleet module (0048 G4). Each prints `0 issues.` for both modules. A file that fails is not staged.
- **Records.** Before every commit: `make check-records` and `make markdownlint`, each exit 0.
- **Python.** A script change is Python 3 standard library, `subprocess` with argument lists, a harness that prints
  `FAIL <case>` and goes on. Script tests run under `python3` and under `/usr/bin/python3` (3.9), as 0045's PLAN does,
  so script code stays 3.9-compatible (`from __future__ import annotations`, no `match`, no 3.10+ syntax).
- **Fleet boundary.** `python3 scripts/fleet_boundary_check.py` exits 0 at every phase's end, all its cases.
  `scripts/ci_contract_check.py` exits 0 with its fleet cases unchanged. 0048's CI fleet legs stay green; no new CI
  job, step or setup-go step (Y4).
- **Requirements (Y2).** CSSA adds no direct requirement to `fleet/go.mod`; `x/sys` and `go-winio` become direct in
  0044's PS, at the root's versions, never above them; go-mcp-lib stays required once, at a released tag, with no
  `replace`. Any other module stops the phase (see PR7 for the schema generator; *record pass 5:* ruled, standard library
only). *Record pass 9 (Q31):* `github.com/google/jsonschema-go` is the one named addition, direct from CS1, imported by
`fleet/cssa/internal/schema` only.
- **No new build tag** under `fleet/` (Y3). Platform by file suffix or a GOOS `//go:build` line.
- **No identifiers** in committed text: no hostname, account name or real-machine path.
- **Plants** run only in a scratch copy, through `python3 scripts/plant.py scripts/plants/0046-<phase>.json`, one case
  per plant in the map. The source tree is never written by a plant.

### Commits, pushes and tags

- Agents stage by path and never commit, push or tag. The owner commits at the end of each phase.
- Local first: a phase's checks pass on all three hosts before any push. The owner pushes; CI is never used to test.
- Before a push of any non-`.md` file, `CLAUDE.md`'s smoke-gate rule is followed as it reads at that push.
- The owner cuts and pushes each tag, as an annotated tag on a commit whose `main` CI run is green, and never moves one
  (0048 P1, P7, P8, G19). This PLAN's only tag is CSSA's, after CS3 (Y6).
- Before asking the owner to push, the global pre-push disclosure guard is run over the outgoing commits, fed its ref
  line from a Python file.

### Delegation

- Each phase, and each pass of a phase, is a fresh agent with a self-contained brief naming its rows, files, tests,
  plants, hosts and stop rule. A resumed agent is used only for a short follow-up on what it just handed back.
- CS1 may be delegated as three units, each a fresh agent, landing in this order within the phase: (a) `cssa`,
  `cssa/internal/{ring,window,state}`, `query`; (b) `redact`, `logs`; (c) `metric`, `runtimemetrics`, `dashboard`,
  `wire`. CS2 may be delegated as two: (a) `internal/export`; (b) `collect`. The phase's exit is checked once, over all
  its units.
- Priced per call: CS0 `worker-standard`; CS1, CS2, CS3, CS4 and CS5 `worker-strong` (the engine's invariants, the
  handshake and protocol state, the adapters and the tag, the S4 tree's integration); CS6 `worker-standard`; plant runs
  and gate runners `worker-light`.
- A `code-reviewer` agent reviews each phase's staged diff before the owner's commit, from the diff, not from the
  implementer's summary. A blocker returns the phase to a new pass.
- Results are the coordinator's input, not the answer: the coordinator reads each phase's evidence before writing the
  execution entry.

### Stop rules

- A check that fails twice on the same step, an unexpected tree state, or a finding outside the phase's rows stops the
  phase. The agent reports the evidence (file, line, exact failure, pre-existing or not); the coordinator puts
  resolutions to the owner, recommended first, with costs. Workarounds (a loosened assertion, a skipped test, a
  narrowed host list, a widened timeout) are never offered.
- A third build pass on one phase is a deviation: stop and prompt.
- A chosen resolution is recorded as a dated deviation entry in the execution record, and as a MADR amendment when it
  changes a decision or an asserted fact, before work continues.
- A cited line that moved is annotated in the execution record; one whose meaning changed stops the phase.
- A change CSSA needs in 0044's `fleet/internal/{ipc,frame,handshake}` stops the phase: those packages are 0044's and
  reviewed once (section 2); the need goes to the owner against both records. *2026-12-22:* the change of 0044's
  A.6.1 was ruled that way and is in CS2's scope under 0044's PS amendment. Any change to those packages beyond A.6.1
  still stops the phase.

## Rows-to-tests map

One line per state-table row, grouped by the phase that first writes its test. Every test is written first, seen to
fail against the tree as it is (red), then made to pass, and then seen to fail on its plant in a scratch copy
(CAUGHT). Where the MADR's row names a plant, that plant is used; otherwise the plant is the negation of the row's
outcome, as the MADR's state-table preamble says. "Verified by" names the record whose change runs the check. Owner
rulings follow the phase rows; out-of-scope rows close the table.

| Row | Phase | Test (red first) | Plant (scratch copy; the test must FAIL) |
| :--- | :--- | :--- | :--- |
| S1 | CS1 | `TestRecordUnion` | `Emit` accepts a `Record` with both `Log` and `Metric` set; a `kind: log` record carrying an `event` body is accepted |
| S2 | CS1 | `TestPresenceSemantics` | an unavailable gauge encoded as `value: 0` instead of `status: "unavailable"` with a reason |
| S3 | CS1 | `TestNumericPolicy` | an integer of 9007199254740992 accepted; a `NaN` double accepted; a counter crossing the bound kept with no reset and the same `startTime` |
| S4 | CS1 | `TestDescriptorConflict`; *record pass 14, 2026-12-21:* `TestCatalogDuplicates` | a second registration of one ID with another unit overwrites the first; *record pass 14:* the second document of one schema ID in one call stored over the first; an identical re-registration appended to the public lists |
| S5 | CS1 | `TestHistogramInvariants` | unsorted bounds accepted; `bucketCounts` not summing to `count` accepted |
| S6 | CS1 | `TestBucketTemplates` | the duration template ending at 60 s; unit `{token}` given no count template; two histograms with different bounds merged |
| S7 | CS1 (propagation case extended in CS3) | `TestTraceIdentity` | an all-zero `traceId` accepted; a `spanId` without `traceId` accepted; (CS3) an invalid propagated `traceparent` fails the call instead of starting a new trace |
| S8 | CS1 ~~(generator step after PR7)~~ (*record pass 5:* PR7 ruled, "Stdlib generator") | `TestSchemasMatchAppendixA`: the golden DTOs against Appendix A, the schema bundle keyed by `$id`, the schema hash, and RFC 8785's committed vector; *record pass 5:* the schemas generated by a standard-library generator in `cssa/wire`'s tests (reflection over the DTOs), whose imports X3's `TestCSSAImportBoundaries` checks | `sentAt` renamed `sentAT` in a DTO; one A.4 bound dropped from the generated schema; the canonical form built by sorting keys instead of `jsontext.Value.Canonicalize`, so the committed vector differs; *record pass 5:* a scratch `fleet/cssa/wire` test file importing `github.com/google/jsonschema-go/jsonschema` FAILs `TestCSSAImportBoundaries`, naming the package; *record pass 9:* a member's `maxLength` changed in a scratch catalog document fails `scripts/check_catalog_schemas.py`; a payload type field renamed fails the document-members case; *record pass 14, 2026-12-21:* `TestStoredRecordOptionalMembers`: `seq` required on the stored record; `childGeneration` a plain integer again, so every stored record, a producer's included, carries one |
| S10 | CS1 | `TestMonotonicDecreaseRejected` | a decreasing monotonic sum with an unchanged `startTime` stored |
| S11 | ~~CS1~~ CS2 (*2026-12-20, owner ruling "Move S11's test to CS2 (Recommended)"; CS1 pass 3:* in CS1 the local `Reader` has one source, so no code path merges sources; the test is written in CS2, where `collect` gives the gateway a reader over several sources; the row's outcome and plant are unchanged) | `TestCrossSourceMergeNeedsSameHash` | the merge keyed by descriptor ID alone |
| S12 | CS1 | `TestFleetTemplatesNotRedefinable` | a source catalog's `rpc.server.duration` accepted over the template |
| S13 | CS1 | `TestRestrictedSchemaProfile` (*record pass 8, pending re-approval:* with its `pattern` cases, and `TestSchemaPatternMatch` for the payload cases; *record pass 9:* one case per rule of the MADR's catalog schema dialect, through `ParseSchema`, and the payload cases through jsonschema-go) | a schema with `$ref` accepted; a nested object field accepted; a 33-field schema accepted; *record pass 8:* a `pattern` rejected; ~~a `pattern` matched as a substring, so `[0-9a-f]{32}` accepts a 33-character value;~~ *(record pass 9, delta check, 2026-12-19: struck, as in the MADR's S13; substring matching is pass 9's standard meaning, and an unanchored pattern is refused by the pass 9 plant below)* a non-compiling `pattern` accepted; a non-matching payload stored; *record pass 9:* a draft-07 `$schema` accepted; `^[0-9a-f]{32}` (no `$`) accepted (*delta check:* on a member with `maxLength` above 32, so a 33-hex payload also passes jsonschema-go); *delta check:* an `enum` member without `maxLength` refused; `.` accepted in a pattern; a `format: date-time` member with no pattern accepted |
| S14 | CS1 | `TestBucketUpperBoundInclusive` | a value equal to a bound counted in the next bucket |
| S15 | CS1 | `TestResetAtBoundAndUnknownStart` | the reset at the bound not counted; an unknown-start reset differenced against the previous total |
| S16 | CS1 | `TestSpanTimeInvariants` | the 1 ms agreement check removed; `statusMessage` accepted with status `ok` |
| S17 | CS1 | `TestEventSchemaBoundedByConstruction` | the maximum computed at one byte per character instead of the six-byte `\u00XX` worst case, so a schema over 16 KiB is accepted |
| S18 | CS1 (collector case in CS2) | `TestEventCarriesNoAttributes` | `Emit` accepts an event with attributes; (CS2) the collector stores one instead of `invalid_record` |
| S19 | CS1 (ingress case in CS2) | `TestSchemaStringRedactionNeverLengthens` | a 6-byte match replaced by `[REDACTED]`, lengthening the string; redaction run before validation |
| S20 | CS1 (collector case in CS2) | `TestEnvelopeCaps` | a 65-byte `scope.version` accepted; an event `name` of `Tool.Completed` accepted |
| S21 | CS1 (collector cases in CS2) | `TestStateUpdateRules` | two producer updates within 1 s both sent; a payload of 4 KiB + 1 encoded accepted by `Emit`; (CS2) a revision equal to the stored one accepted |
| S22 | CS1 (ingress case in CS2) (*record pass 9*) | `TestSchemaPatternBeforeRedaction`: `Emit` validates `pattern` before redaction; (CS2) ingress validates against the document without its `pattern` keywords, then re-redacts | a payload whose patterned member redaction rewrites, rejected at ingress; a non-matching payload accepted at `Emit` |
| S23 | CS1 (*record pass 9*) | `TestCatalogUnionRules`, one case per union rule; `TestCatalogUnionVectors`, the generic vector generator over a test document with facets, every failure printed `FAIL <case>` and the run going on | two overlapping variants accepted; an enum value no variant admits accepted; a member owned by two facets accepted; a dead variant accepted; *2026-12-19 (the MADR's section 3 and S23, tag cap raised from 4 to 5 for 0047's record pass 7, U47):* its tag-cap case, a facet of 5 tags accepted and one of 6 refused; plant: a facet of 6 tags accepted; *2026-12-19 (0047's record pass 8): the cap of 5 is now an owner ruling, "Keep the cap at 5 (Recommended)", the MADR's S23; the case and plant are unchanged*; *record pass 14, 2026-12-21 (the second CS1 review):* an `items.enum` value the policy rewrites refused at `.../items/enum/<i>`; plant: `items.enum` not checked |
| S24 | CS1 (*record pass 9*) | `TestCatalogSchemasAdditiveSinceLastTag`, vacuous until a second CSSA tag holds a document, run on a scratch pair of documents for its plants | an `enum` value removed; a member made `false` in a variant; a `maxLength` lowered |
| S25 | CS1 (*record pass 14, 2026-12-21; owner ruling "Key by (schemaId, entity) (Recommended)"*) | `TestStateKeyedBySchemaAndEntity` (`cssa`), `TestStoreKeysBySchema` (`internal/state`) | the store keyed by `entity` alone; row P8's tie-break comparing `entity` alone |
| S26 | CS1 (*record pass 15, 2026-12-21; owner ruling "Parse refuses it (Recommended)"*) | `TestSatisfiableStringMember`, `TestPatternShortestMatch`, the committed `FuzzCatalog` seed, a 10-minute `FuzzCatalog` run | the rule removed; `+` counted as zero; an alternation counted by its longest branch |
| S27 | CS1 (*record pass 16, 2026-12-21; decided by row S23's text; owner ruling "Fix it, then fuzz 1 hour (Recommended)"*) | `TestCatalogVectorsOptionalTagRemoved`, `TestCatalogUnionVectors`, the committed `FuzzCatalog` seed `s27-optional-tag-removed`, a 60-minute `FuzzCatalog` run | an optional tag's removal planted as "required member removed" again; the tag-absent vector built valid whatever the model says; the committed seed with the fix removed |
| S28 | CS1 (*record pass 17, 2026-12-21; owner ruling "Refuse inner ^ or \$ (Recommended)"*) | `TestPatternInnerAnchor`, the committed `FuzzCatalog` seed `s28-inner-anchor`, a 60-minute `FuzzCatalog` run | the rule removed; an inner `^` not checked; an inner `$` not checked; a `^` or `$` inside a bracket class taken as an anchor; the committed seed with the rule removed |
| S29 | CS1 (*record pass 18, 2026-12-22; owner ruling "Record refuses them (Recommended)"*) | `TestPatternNegatedClassRefused`, with `TestPatternInnerAnchor` pinning only that S28 is not the reason | the ASCII range check disabled, so a negated class is accepted |
| S30 | CS1 (*record pass 19, 2026-12-22; owner ruling "Fix the code (Recommended)"*) | `TestPatternEscapedEnd`, the committed seed `s30-escaped-end` | the end-anchor check reverted to the suffix test `strings.HasSuffix(p, "\\$")` |
| L1 | CS1 | `TestHandlerSlogtest`, `TestReservedFields` | groups flattened, so `testing/slogtest` fails; an attribute `msg` overwrites the envelope; a zero `Record.Time` encoded as `0001-01-01T00:00:00Z` |
| L2 | CS1 (ingress case in CS2) | `TestRedactionEverySink`, `TestIngressReRedaction` (a planted secret per pattern); *record pass 14, 2026-12-21:* `TestRedactionKeepsCaps`, `TestDiagnosticsParity` | the JWT pattern removed from the policy; the file sink handed a record before redaction; (CS2) ingress re-redaction skipped; *record pass 14:* each capped member given `[REDACTED]` again (one plant per member); the secret-word unquoted value ending at `&` and `;` again |
| L3 | CS1 | `TestStructuredTruncation` | the body cut through a UTF-8 sequence; the last step removed, so 32 attributes of 256 control characters exceed 16 KiB |
| L4 | CS1 | `TestStalledSinkIsolation` | all sinks written in sequence on one goroutine, so a stalled sink blocks the rest |
| L5 | CS1 (MagicTools' renderer in CS4) | `TestPresentationEscaping`; *record pass 14, 2026-12-21:* its zero-width, format and tag cases | ESC (0x1b) passed through unescaped; `<script>` passed through raw; *record pass 14:* U+200B passed through |
| L6 | CS1 | `TestLogVolumeCounter` | `cssa.log.records` incremented for ERROR only |
| L9 | CS1 | `TestDenyListMatching` | the `_` suffix rule removed, so `auth_token` is kept; a descriptor dimension named `token` dropped |
| L10 | CS1 | `TestSlogKindConversion` | an out-of-bound `uint64` encoded as a JSON number; `KindDuration` encoded as nanoseconds |
| L11 | CS1 | `TestSeverityMapping` | the nearest-range-floor mapping, so `Info+2` maps to 9 |
| L12 | CS1 | `TestRedactPEMBody` | `fleet/diagnostics.Redact`'s header-only pattern copied unchanged |
| R1 | CS1 | `TestRingCursorExpired` | an overwritten cursor read from the wrapped position; a read starting mid-record |
| R2 | CS1 | `TestRingCorruption` (CRC32C mismatch through the test-only hook) | the checksum check skipped on read |
| R3 | CS1 | `TestErrorPartitionSurvives` | the error partition's share set to 0 |
| R4 | CS1 | `TestRateNeedsTwoSamples` | one sample returns a rate of 0 |
| R5 | CS1 | `TestResetAwareDifference` | the raw difference taken across a reset (a negative rate) |
| R6 | CS1 | `TestNoCumulativeSummation` | window aggregation sums cumulative samples (100+100+100 gives 300) |
| R7 | CS1 | `TestMergeNotAverage` | p99 across sources averaged |
| R8 | CS1 | `TestRestartStartsEmpty` | a snapshot written at `Shutdown` and loaded at `Run` |
| R10 | CS1 | `TestQuantileInterpolation` | a rank in the overflow bucket returns `+Inf`; the nearest bound returned instead of interpolating |
| R11 | CS1 | `TestCursorErrorCodes` | a newer-format cursor returns a page with an `unsupported` flag and no error |
| R12 | CS1 | `TestCursorAcrossInstanceBoundary` | the cursor built from `seq` instead of the ring position, so a respawn repeats records; an eviction across the boundary reported as one gap |
| R13 | CS1 | `TestReadQueryShape` | a cursor of another ring accepted; `severityMin` on the default channel ignored instead of 3005 |
| R14 | CS1 (*record pass 14, 2026-12-21; owner ruling "Blockers, seq, real bugs (Recommended)"*) | `TestRingRefusalTakesNoSeq` | the refusal ignored, so the `seq` is consumed with no ring record; the record handed to the sinks after a refusal |
| C1 | CS1 | `TestReadsAreSideEffectFree` | a `Snapshot` call triggers a sampler run |
| C2 | CS1 | `TestCollectorFailureReported` | a failed expensive collector reports 0 |
| C3 | CS1 (native on each OS) | `TestRuntimeSamplerUnsupportedOS` | macOS `process.memory.resident` reported as 0 |
| C4 | CS1 | `TestObservableInstrumentsOnSampler`, `TestNegativeAddIgnored` | the callback run on a read; a negative `Add` decreases the counter |
| C5 | CS1 (*record pass 13, 2026-12-20; owner ruling "ObserveUnavailable, gauges only (Recommended)"*) | `TestObserveUnavailable` (metric), `TestRegisterTwiceConflicts` (runtimemetrics); row C3's `TestRuntimeSamplerUnsupportedOS` unchanged over the rebuilt sampler | `ObserveUnavailable` accepted on a sum; a reason outside `unsupported_os` and `not_ready` accepted; an unavailable observation recorded as a value; a second `Register` on one engine accepted |
| B1 | CS1 | `TestManifestValidation` | `rate` on a gauge accepted |
| B2 | CS1 | `TestManifestScope` | a manifest naming another source's descriptor accepted |
| B3 | CS1 | `TestUnsupportedPanel` | an unknown panel type rendered as `stat` |
| B4 | CS1 | `TestDerivedSeriesOnce` | each panel computes its own error rate, `cancelled` in the denominator |
| B5 | CS1 (*record pass 14, 2026-12-21; owner ruling "Refuse undeclared dims (Recommended)"*) | `TestManifestValidation`'s undeclared-dimension case | a dimension with no declared values accepted in `groupBy` |
| B6 | CS1 (*record pass 14, 2026-12-21; owner ruling "Refuse non-monotonic (Recommended)"*) | `TestManifestValidation`'s non-monotonic cases | `rate` over a non-monotonic sum accepted; a derived series over a non-monotonic sum accepted |
| P1 | CS1 (control-traffic case in CS2) | `TestLogStormReservations` | the ERROR reservation removed; drops counted only in total; (CS2) control and catalog traffic share the log budget |
| P4 | CS1 (collector case in CS2) | `TestCardinalityCaps` | series 2,001 accepted; entity 501 accepted |
| P6 | CS1 | `TestWindowBudget` | the window byte budget not checked |
| P8 | CS1 (*record pass 11, 2026-12-20*) | `TestEntityCapEviction` | a new entity refused at the cap with an expired one present; a live entity evicted; the newest candidate evicted first |
| X1 | CS1 (extended to every later package) | `TestCSSANoImportSideEffects` | a package-level `os.Getenv` in `cssa`; an `init` that starts a goroutine |
| X2 | CS1 (exporter cases in CS2) | `TestShutdownOrdering` | admission closed before the flushers run; (CS2) an exporter's drain diagnostic refused at the closed gate |
| X3 | CS1 (extended in CS3) | `TestCSSAImportBoundaries` over `fleet/cssa/...`; from CS3, go-mcp-lib allowed in `cssamcp` only and `fleet/hfsc` in `hfsccssa` only | a scratch `fleet/cssa/query` file importing go-mcp-lib; a scratch `fleet/cssa/logs` file importing `fleet/hfsc`; a scratch `fleet/cssa` package importing an unnamed module (`github.com/dgraph-io/badger/v4`); each FAILs naming the package; *record pass 9:* a scratch `fleet/cssa/wire` test file importing jsonschema-go FAILs, while a scratch `fleet/cssa/internal/schema` file importing it passes |
| X4 | CS1 (race) | `TestEngineLifecycle` | a second concurrent `Run` allowed; `Emit` before `Run` dropped; a second `Close` returns an error |
| X5 | CS1 | `TestCSSANoImportCycle` | ~~a scratch file in `cssa/internal/ring` importing `cssa`~~ *record pass 14, 2026-12-21 (the second CS1 review: the old plant failed the build with `import cycle not allowed`, which the case accepted, so the test's own check never ran):* a scratch `cssa/internal/ring/plant_windows.go` importing `cssa`, run on Linux and macOS (the case's `goos`): the build there leaves the file out, so the test binary builds and only the test's source view can see the cycle; its own `--- FAIL: TestCSSANoImportCycle` is the only line the case accepts. A cycle in a file every GOOS builds stops the test binary's build, which the compiler reports before any test runs (pass 2, deviation 2) |
| X6 | CS1 (*record pass 14, 2026-12-21*) | `TestValidatorMayCallEngine` | the validator called with the catalog lock held |
| X7 | CS1 (*record pass 14, 2026-12-21; the second CS1 review*) | `TestHandlerAfterShutdownDoesNotPin` | the log volume counters kept in a package-level map keyed by engine |
| Y1 | CS1 | `fleet_boundary_check.py` cases `module-path` and `no-host-import`; X3's `TestCSSAImportBoundaries` | a scratch `fleet/cssa` file importing `github.com/maccavelli/mcp-server-magictools/internal/config`, `FAIL no-host-import`; 0048's `module-path` plant (go-mcp-lib's module path in a scratch `fleet/go.mod`), `FAIL module-path` |
| Y2 | CS1; `TestRequirementsNotAboveRoot` half verified by 0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md (PS) | X3's `TestCSSAImportBoundaries` (an unnamed dependency fails) and 0044's `TestRequirementsNotAboveRoot`; 0048's fleet tidy CI step | a scratch `fleet/cssa` package importing an unnamed module fails X3; a scratch `fleet/go.mod` requiring `x/sys v0.51.0` against the root's `v0.50.0` fails `TestRequirementsNotAboveRoot` |
| Y3 | CS1 (CS6 records the native runs) | `fleet_boundary_check.py --case no-direct-go-sdk` (its build-tag rule); a skip names its precondition | a scratch `//go:build cssanative` test under `fleet/cssa`, `FAIL no-direct-go-sdk` naming the tag |
| S9 | CS2 | `TestSharedPrimitivesKeepHFSCVectors`: HFSC's A.6 vectors, frame tests and pre-auth admission tests pass unchanged with CSSA's listener configured beside HFSC's | a scratch copy where CSSA's listener settings overwrite a shared package-level ceiling, so HFSC's 4 KiB pre-auth frame test FAILs; CSSA's labels passed to HFSC's listener, so V1 differs |
| W1 | CS2 | `FuzzCSSAFrame`, `TestCSSAFrameRejects` | `RejectUnknownMembers` dropped; the depth-32 pre-scan removed; the ceiling checked after the body read |
| W2 | CS2 | `TestNotificationProfile` | a client `cssa.changed` processed; `cssa.heartbeat` on a reader session processed; a batch dispatched element by element |
| W3 | CS2 | `TestSchemaHashWindow`, `TestSchemaHashMismatch` | the previous release's hash refused; the hash checked after the credential lookup, so an unknown credential answers differently |
| W4 | CS2 | `TestRequestIDNonEmpty` | an empty string ID accepted |
| W5 | CS2 | `TestBatchSplitsAtEitherLimit` | the exporter closes batches at 256 records only; the collector accepts a 257-record batch |
| W6 | CS2 | `TestLogProfileSeparateSession` | log records multiplexed on the default session; the older log session kept when a second opens |
| W7 | CS2 | `TestLogBatchFlush` | an ERROR record waits for the 200 ms timer; each record carries its own `seq` |
| W8 | CS2 | `TestLogPipelineWindow` | a fifth append sent; `Emit` blocks when the window is full |
| W9 | CS2 | `TestLogPartialRejectionNotRetried` | rejected records retried |
| W10 | CS2 | `TestProfileMethodScoping` | `cssa.export` accepted on a log session |
| W11 | CS2 | `TestLogBurstDoesNotDelayTelemetry` | log appends written on the default connection, so heartbeats miss their cadence during a 10,000-record burst |
| W12 | CS2 | `TestLogResourceStampedByCollector`, `TestExportRefusesStoredMembers` | a log batch's `source` accepted and stored; `managedServer` on an export record accepted |
| W13 | CS2 | `TestProducerReportsGapReasons` | a coalesced `seq` not reported, so readers see `unknown`; a range reported twice |
| W14 | CS2 | `TestAuthLimitsHeartbeatSeconds` | a log session's `heartbeatSeconds` set to the interval, and the exporter heartbeats on it |
| W15 | CS2 | `TestLogGapsOnlyAppend` | no gaps-only append sent after a trailing shed; an append with both `records` and `gaps` empty accepted |
| W16 | CS2 | `TestLogEntryCorrelationMembers` | `sessionId` dropped on the log channel |
| W17 | CS2 | `TestProducerGapEdges` | a range including a `seq` of the same batch accepted; a gaps-only range reaching `firstSeq` accepted; a later report removes records already accepted |
| A1 | CS2 | `TestCSSAHandshakeVectors` (C1 to C3, with 0044's V1 reproduced as the control); *2026-12-22 (MADR record pass 22):* the vectors of record pass 22, through the committed `handshake.Transcript`, CSSA's `Protocol.Extend` and `handshake.MAC` | one byte of `"cssa/1 server proof"` changed, so C1 differs; `expectedIntervalSeconds` left out of `T`; *2026-12-22:* X spliced in before the result's members (the superseded order), so C1's TH is `f3786f25…`; *record pass 23, 2026-12-22:* `TestHandshakeLabelsDistinct` (`fleet/cssa/wire`; 0044 G35): a CSSA label set to `"hfsc/1 server proof"`; a CSSA label left empty |
| A2 | CS2 | `TestCredentialFromEnvUnsets` | `os.Unsetenv` removed; a malformed value echoed in the error |
| A3 | CS2 | `TestSourceBindingStamp` | records stamped with the claimed `serviceName` |
| A4 | CS2 | `TestInstanceIdBoundAtHello` | a record's `instanceId` not compared with the bound one |
| A5 | CS2 | `TestPeerPIDDiagnosticOnly` | a peer PID that is not the spawned child refused |
| A6 | CS2 | `TestRoleFromCredential`, `TestRoleScoping` | the role read from a hello member; a reader's `cssa.export` accepted; a control session's `cssa.records.read` accepted |
| A7 | CS2 (the gateway's exit path in CS5) | `TestCredentialRevokedOnExit` | revocation leaves sessions open; (CS5) the child-exit path skips revocation |
| A8 | CS2 | `TestNoFallbackCarrier` | on an authentication failure the exporter falls back to a loopback socket |
| A9 | CS2 (the gateway's taps in CS5) | `TestCSSACredentialCanaryAbsent` (trace level, as 0044 A5) | the secret formatted raw into an error message; a frame tap that logs before redaction |
| A10 | CS2 | `TestProducerReconnectsBeyondFour`, `TestReconnectLimitBeforeEviction` | A.6's four-session cap kept; the live session evicted before the rate check; a refused attempt counted |
| A11 | CS2 | `TestConcurrentReaderSessions` | newest-wins applied to readers; a ninth reader admitted |
| A12 | CS2 | `TestHelloMembersInTranscript` | `schemaHash` changed after the proofs were computed still verifies (A.9's own plant); *2026-12-22:* `Extend` returning X without `instanceId` |
| A13 | CS2 | `TestDashboardDiscoveryPointer` | a pointer naming a dead instance followed |
| A14 | CS2 | `TestCSSAProfileSelectionCredentialIndependent` | the selection depends on the role (a reader offering `logs` gets `["default"]`); the client accepts `result.profiles` unequal to its offer (*2026-12-22:* `[]` for `["default"]`, as the pass 1 probe saw; the package rows are 0044's G38 and G39) |
| A16 | CS2 | `TestHelloRoleFit`, `TestCSSAHandshakeVectors` | a producer hello with only `instanceId` usable; the interval encoded as `10.0`, and the vectors do not change (*2026-12-22:* the recomputed vectors, in X's member 3) |
| A17 | CS2 | `TestLogsAllowedInUsable` | `logsAllowed` left out of `usable` |
| A18 | CS2 | `TestUnknownGrantSameCodePath` (CSSA cases) | an early return for an unknown credential before the proof is computed |
| A19 | CS2 | `TestPreAuthQueueEvictOldest` (*record pass 7, 2026-12-18:* on CSSA's settings over PS's queue, 0044 G10, which PS tests with its own `TestPreAuthQueue`) | the newest connection refused when the queue is full; A.6's timers started at accept instead of the slot; no 10 s queue limit (*record pass 7:* each planted in a scratch copy of CSSA's settings or of PS's queue, never in the tree) |
| A20 | CS2 (native Windows for the DACL) | `TestRunFilesCreatedPrivate` | the file written and then `chmod`ed; an existing file overwritten (`O_EXCL` dropped) |
| A21 | CS2 | `TestControlSessionCap` | a third control session admitted; `busy` sent before the proof is verified |
| A22 | CS2 | `TestDiscoveryPointerContents` | the pointer written in place, with no rename; `controlCredentialPath` omitted |
| A24 | CS2 (*2026-12-22, MADR record pass 22*) | `TestCSSAHelloDecodeCloses`; *record pass 23, 2026-12-22:* with a `null` case per member and list element, and `TestCSSAHelloSchemaDecoderAgree` (`fleet/cssa/internal/schema`, external test package) | `DecodeHello` without `RejectUnknownMembers`; the interval decoded as a float; *record pass 23:* `null` read as absent; the decoder's interval range narrowed to 2–29 |
| A25 | CS2 (*2026-12-22*) | `TestBusyOnlyAfterProof` | the cap checked before the proof |
| A26 | CS2 (*2026-12-22*) | `TestSchemaHashMismatch` (extended) | the connection kept open after the 3002 reply |
| A27 | ~~CS2 (*2026-12-22*)~~ — (*record pass 23, 2026-12-22: decided, independently re-derived*) | ~~open: no test until ruled~~ none of its own: the review's evidence (`<scratch>/a27-review/`); the vectors stay A1's | — |
| A28 | CS2 (*record pass 23, 2026-12-22*) | `TestCSSAProtocolComplete` (`fleet/cssa/collect`) | `PreLookup` left unset in `CSSAProtocol()`; the start check returning nil |
| A29 | CS2 (*record pass 23*; race, a new goroutine test) | `TestRevokedBetweenHelloAndAuth`, `TestConcurrentAuthsAtCap` (`fleet/cssa/collect`) | `Authorize` deciding from the `Grant` in `AuthContext`; the cap check and the increment in two critical sections with a barrier between them |
| D1 | CS2 | `TestDedupIdentical` | a duplicate stored twice |
| D2 | CS2 | `TestDedupConflict` | the second content replaces the first |
| D3 | CS2 | `TestDedupLowWatermark` | a record below the low watermark accepted as new |
| D4 | CS2 | `TestOutboxFitsWindow` | the outbox not reduced at `auth` |
| D5 | CS2 (native Windows for the pipe name) | `TestCollectorRestartGeneration` | an in-process restart rebinds the endpoint with a new endpoint nonce; the reader credential re-minted |
| D6 | CS2 | `TestStaleAfterThreeIntervals` | a stale source reported with zero values |
| D7 | CS2 | `TestClockSkew`, `TestReplayedOutboxNotSkewed` | skew compared on each record's `time`, so a replayed outbox is flagged |
| D8 | CS2 | `TestLateSamples` | a late sample placed into a closed bucket |
| D9 | CS2 | `TestBusinessUnaffectedByTelemetry` | `Emit` blocks when the exporter queue is full, so a tool call stalls |
| D10 | CS2 | `TestCoalesceOnlyUnsent` | a sent batch rewritten on replay; `sentAt` not re-stamped |
| D11 | CS2 | `TestIdleProducerStaysLive` | an interval of 1 accepted at hello; the idle heartbeat sent at a fixed 30 s |
| D12 | CS2 | `TestRespawnContinuity`, `TestSourceStoppedVsUnavailable` | a respawn opens a new ring; an intentional stop shown `unavailable` |
| D13 | CS2 | `TestGatewayRingCapEviction` | the smallest ring trimmed first; an error partition trimmed |
| D14 | CS2 | `TestSourceStatusSkewed` | `Skewed` stays true after a later batch within 5 s |
| D15 | CS2 | `TestDedupPerInstance` | the window keyed without `instanceId`, so a respawn's `seq` is `too_old`; the hash taken over the frame, so a re-stamped replay is a conflict |
| P2 | CS2 (dial cases in CS3, with 0047's LV1) | `TestAdaptivePressurePolicy`, `TestPressureComposesWithDial` | shedding before DEBUG admission is lowered; the policy not restored after recovery; (CS3) the dial's floor wins under pressure; a dial that ended during the pressure is restored at recovery |
| P3 | CS2 | `TestPerSourceFairness` | one ingress budget shared by every source |
| P5 | CS2 | `TestSlowReader` | a lagging subscription blocks the producer; `resnapshot` never set |
| P7 | CS2 | `TestReaderCaps` | a seventeenth subscription accepted |
| T1 | CS3 (the gateway's outbound `_meta` in CS4) | `TestTraceparentPropagation`, `TestInboundTraceContinued`; CS0's seam check (shared with 0044 A1) | the key written as `io.github.maccavelli/traceparent`; an inbound `traceparent` ignored, so a new trace starts; (CS4) the gateway's outbound call carries no `traceparent` |
| T2 | CS3 (gated by CS0's check, PR6) | `TestToolCallSignals`, `TestObservationSlotNotReplaced` | the middleware installed with `UseMiddleware`, so a gate rejection records no `protocol_error`; `cssamcp.Install` replaces an installed observer |
| T4 | CS3 (MagicTools' wiring in CS4) | `TestHFSCObserverMapping` | an event's digest copied into a payload field; a URI used as a dimension; (CS4) MagicTools' `hfsc.Store` built with no `Observer` |
| T7 | CS3 (producer); CS5 (gateway) | `TestOutcomeSignalFromMetaOnly`, `TestResultContentNeverRewritten` | (CS3) `Middleware` still writes version 1, with no `v`; `SetOutcome` drops other `_meta` members; (CS5) the gateway parses a version 2 server's text; a version 1 value read as an outcome |
| T9 | CS3 (producer); CS5 (gateway) | `TestTextSignalOnlyBeforeVersion2` | (CS3) the version 2 `Middleware` also writes the text form; (CS5) the text parse applied to a version 2 server's content |
| L19 | CS3 | `TestChildInternalLogsSource` | a child's `source: "magictools"` reads its own ring instead of a tool error; the child's copy declares an input schema other than the gateway's |
| L22 | CS1 (*record pass 14, 2026-12-21; owner ruling "Section 4: typed Scope (Recommended)"*) | `TestHandlerScopeVersion` | the handler emitting the scope's name with no version |
| L23 | CS1 (*record pass 15, 2026-12-21; owner ruling "Map to a reserved \"redacted\" value (Recommended)"*) | `TestDimensionRedactedStaysAllowed` | the stored value left as the policy's partial rewrite; `checkMetric` not accepting the marker |
| L21 | CS3 (*record pass 5, 2026-12-15*; owner ruling "Keep args, cap at 256 KiB (Recommended)") | `TestInternalLogsOutputBounded`: `max_lines` absent, 0 and −1 return 25 small records with no truncation line, 5000 returns 1000; `session_id` keeps only matching records, and one matching nothing returns `[NO LOGS AVAILABLE FOR SESSION]`; 1000 records of 16 KiB return text of at most 262,144 bytes holding only whole records, the newest kept, with exactly one truncation line naming the count ~~left out~~ left out by the byte cap; the same on a child's copy (L19); `InternalLogsOptions` of −1, `MaxLines` 1001 and `MaxOutputBytes` 262,145 fail registration; *record pass 5, second set (floor):* `MaxOutputBytes` one byte below one 16 KiB record plus the longest truncation line (naming 999) fails registration, and at that floor it registers and 1000 records of 16 KiB return the newest record whole with one truncation line naming 999 | the cap removed in a scratch copy, so 1000 × 16 KiB exceeds 4 MiB; *second set:* the floor check removed in a scratch copy, so `MaxOutputBytes` 1 registers and the newest record does not fit |
| O5 | CS3 | `TestDiagnosticsRegisterToolDeprecated` | the `Deprecated:` comment removed; `RegisterTool` deleted, so a caller on `*Buffer` no longer builds |
| Y4 | CS3 | `ci_contract_check.py` exit 0 with its fleet cases unchanged; `fleet_consumer_smoke.py` case `consumer-build` with the twelve public CSSA packages in `PACKAGES` | one CSSA package dropped from the consumer's imports, `FAIL consumer-build` (0048 G7's plant, extended); `working-directory: fleet` removed from a fleet step fails its contract case (0048 G11) |
| Y6 | CS3 (tag step) | with `<tag>` the tag as a parameter: 0048 section 7's P2 evidence (two `ls-remote` lines; the proxy's `go list -m`; `fleet_consumer_smoke.py --version <tag>`, `consumer-tagged` ok); a Python read that `fleet/CHANGELOG.md` has the `<tag>` heading naming the orchestrator change (*record pass 8:* and 0047's `collect` API); K2's case; `changelog-source` ok | `--version fleet/v0.9.9` fails in resolution (0048's); a scratch CHANGELOG with no heading for `<tag>` fails the read; *record pass 8:* a scratch entry without 0047's `collect` API fails the read; a scratch entry repeating the phrase, `FAIL changelog-source` |
| Y7 | CS3 | `TestToolCallSignals` and `TestObservationSlotNotReplaced` (T2) at the core version `fleet/go.mod` requires; the pinned build: `cssamcp` built in a scratch copy whose `fleet/go.mod` is set to go-mcp-lib `v0.1.0` (`GOWORK=off`), exit 0 | a `cssamcp.Install` that replaces an installed observer fails `TestObservationSlotNotReplaced`; a scratch `cssamcp` file calling `mcp.ResourceLinkResult` fails the pinned `v0.1.0` build, whatever `fleet/go.mod` requires |
| K2 | CS3 (tag step) | `fleet_boundary_check.py --case changelog-unreleased --version <tag> --engine cssa`, the one engine-agnostic case pinned in 0044's PLAN (row K2 there): every `fleet/hfsc` package directory in the tag's tree is named in the `<tag>` entry's "unstable, unreleased" list; whichever of 0044's P5 and CS3 lands first adds it with `fleet_boundary_check_test.py` cases for both engines, red first; the other only calls it | `--engine cssa`: a scratch entry omitting one present `fleet/hfsc` package, `FAIL changelog-unreleased`; a missing or unknown `--engine`, `FAIL changelog-unreleased` naming the option; control: a scratch tree with no HFSC package and an empty list passes |
| O2 | CS4; verified by 0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md (Phase 6) | 0025's `TestCSSAWorkerAndCssaSyncDeleted`, green before CS4's first CSSA commit; CS4 adds no writer to `CSSASyncOperations` | 0025's: `cssaWorker` restored in a scratch copy fails it |
| O4 | CS4 | `TestMagicToolsMeasurementInventory`: every snapshot and `self_check` field, E1 to E8 included, maps to a descriptor or a recorded retirement; no field outside CSSA is named "cssa" | a snapshot field added with no inventory entry; `cssa_offload` kept under its name |
| O6 | CS4 | `TestProxyProcessLocalOnly` | a `proxy` process's engine given an exporter |
| O7 | CS0 (search); CS4 (gate) | CS0: the read-only search of the sibling sources for `HFSC_LLM_TRACE`, counts per repository in the execution record; CS4: `TestNoLLMTraceDependencyAfterS4`, no Go file in the root module or `fleet/` writes an `HFSC_LLM_TRACE\|` message, and CS0's census found no producer or the owner ruled on each (PR11) | CS0 control: a scratch directory holding a file that writes `HFSC_LLM_TRACE\|` is found by the same search; CS4: a scratch `fleet/stdio` file writing an `HFSC_LLM_TRACE\|` log line fails the test |
| I1 | CS4 | `TestMagicToolsMeasurementInventory` (O4) on whichever tree CS4 starts from | a scratch snapshot field `cssa_hash` with no inventory entry fails it, on a tree with 0050's removal and on one without |
| I2 | CS4 | `TestDashboardCSSAKeysProduced`: every `cssa_*` key a renderer reads is produced by the snapshot, and none is once O2 and I1 hold | a scratch renderer reading `cssa_sync` after its deletion |
| I3 | CS4 | `TestMagicToolsMeasurementInventory` (O4), extended with a search of non-test Go string literals outside `fleet/cssa` and the CSSA renderer for `CSSA` | a scratch dashboard label "CSSA Legacy Panel" |
| J1 | CS4 (extended in CS5); Phases 6 to 8 verified by 0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md | 0025's PLAN carries the 2026-12-15 amendment, Phases 12 and 13 marked superseded with a link here (`python3 scripts/check_records.py --check-all` resolves the links); `TestDashboardLogsFromReadAPI` (CS4); `TestBreakerReadsPoolLedger` (T5) and `TestNoLegacyTelemetryPaths` (O3) in CS5 | a scratch log view that reads the mmap ring fails `TestDashboardLogsFromReadAPI`; T5's plant, a breaker fed by a parsed `token_spend`, fails T5 |
| J2 | CS4; verified by 0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md (Phase 6) | CS4's first step reads 0025's PLAN execution record; 0025's `TestCSSAWorkerAndCssaSyncDeleted` (O2), green before CS4's first CSSA commit | `cssaWorker` restored in a scratch copy fails it |
| Y5 | CS4; verified by the S4 record (not yet written) and 0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md (F5, L8) | 0048's `root-not-requiring-fleet` case (B3), as the S4 record amends it to assert 0044 F5's mechanism; CS4 imports fleet only on that tree | the S4 record's (0044 L8's): a root `go.mod` without the requirement, and one using a mechanism F5 did not choose, each FAIL; before S4, a scratch root `go.mod` requiring the fleet module gives `FAIL root-not-requiring-fleet` |
| Y9 | CS4 | `TestLLMTraceRetiredAtS4`: no non-test Go file names `HFSC_LLM_TRACE`, `handleLLMTrace`, `llmTraceRing`, `FlushHFSCTrace`, `HFSCTraceDocument`, `IndexHFSCTrace` or the `hfsc_trace` mapping; `TestHFSCTraceDocsRemovedOnce`: a scratch index loses its `hfsc_trace` documents at the first start, the count reported, and a second start does nothing | `handleLLMTrace` restored in a scratch copy fails the first; the removal step skipped leaves the documents and fails the second; control: a scratch file holding only `HFSC_FINALIZE\|` passes the first (0044's U2 owns that prefix) |
| K3 | CS4 (extended in CS5); the gate built by 0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md (P6) | 0044's `TestTestsIsolateFromLiveService`, extended to CS4's and CS5's tests and to CSSA's default root (`cssa.New` with an empty `Options.Root`): every test that calls `ipc.ListenPrimary`, `ipc.AuthFilePath`, `config.DefaultCacheDir`, `hfsc.DefaultRoot`, `config.DefaultConfigDir`, `config.DefaultDataPath` or `config.DiscoverIDEConfig`, directly or through `ipc.SocketPath`, `ipc.PipePath`, `ipc.DialPrimary`, `ipc.WriteAuthFileAtomic`, `ipc.ReadAuthFile`, `ipc.DialTCPFallback`, `config.DefaultLogPath`, `config.ResolvePaths` or `config.New`, first sets the fourteen variables `TMPDIR`, `HOME`, `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_CONFIG_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `APPDATA`, `TMP`, `TEMP`, `MCP_MAGIC_TOOLS_PIPE_NAME`, `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_DB_PATH` and `MCP_MAGIC_TOOLS_CONFIG`; an `MCP_MAGIC_TOOLS_*` override set to `""` passes only with the ten OS variables set (owner ruling 2026-12-15) | a scratch test calling `ListenPrimary` without the pipe override fails, naming the test; a scratch CS4 or CS5 test that sets `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` but not `LOCALAPPDATA`; one setting every variable except `USERPROFILE`; one setting every variable except `APPDATA`; a scratch CS4 test calling `cssa.New` with an empty `Root` and no `XDG_CACHE_HOME`; each FAILs naming the test and the variable; a scratch test setting an override to `""` with `APPDATA` unset FAILs; control: the same tests with all fourteen set pass |
| L7 | CS5 | `TestGetInternalLogsSources`, `TestAnalyzeSystemLogsFleetView` | `get_internal_logs` with no `source` reads `*`; `analyze_system_logs` tails only MagicTools' own records |
| L8 | CS5 | `TestChildStderrCapture` | a captured line given a `seq`; a line parsed as JSON; the child's `instanceId` stamped on a line before its hello |
| L13 | CS5 | `TestSubServerLogsOverLogChannel`, `TestMagicToolsLegacyLogSinksRetired` | the Badger log sink kept; the MCP log bridge sending `notifications/message` |
| L14 | CS5 | `TestFleetLogSingleWriter` | the primary engine's own file sink left on, so the fleet log file has two writers; a secondary writing the fleet log file instead of `<name>.<id>.log` |
| L15 | CS5 | `TestSpawnLogSignal` (also asserts `MCP_HFSC_ENDPOINT` kept, K1, and `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL` kept, Y10), `TestSpawnLLMTokenPerSpawn` | a CS5 spawn environment built without `MCP_HFSC_ENDPOINT`; a secondary's child given the CSSA variables; the process-wide token passed to a child; a scratch spawn environment without `MCP_LOG_FILE` |
| L20 | CS5 (its first three cases; the last cutover's case is out of this PLAN, Y10) | `TestLegacyChildLogFileSeparate` | `MCP_LOG_FILE` naming the fleet log file; `analyze_system_logs` no longer tailing the legacy file |
| T3 | CS5 | `TestLLMNoDoubleCharge` | a sub-server's pool call charged by both the sub-server and the pool |
| T5 | CS5 | `TestBreakerReadsPoolLedger` | a breaker still fed by a parsed `token_spend` |
| T6 | CS5 | `TestLLMDimensionCaps` | the thirty-third `model` value kept; `attempt` 7 recorded as `7` |
| T8 | CS5 | `TestPoolAttributesByCredential` | spend attributed by the request's `server_name`; a revoked credential accepted |
| T10 | CS5 | `TestAuthFileCarriesNoLLMToken` | the auth file keeps `llm_token`; the pool accepts the process-wide token |
| A15 | CS5 | `TestControlCredentialNotReachableFromTools` | a scratch tool handler that opens `control.json` |
| A23 | CS5 | `TestSecondaryInstanceHasNoCollector` | a secondary starts a collector; `ipc.ListenPrimary` moved back after `executeBootSequence` (K1's plant) |
| O1 | CS5 | `TestSingleIngestionPath` | a cut-over server also read through UDP |
| O3 | CS5 | `TestNoLegacyTelemetryPaths`, over Y10's internal list (the UDP server, the ring slog handler, the mmap ring) and Y9's | `internal/telemetry/udp_server.go` restored in a scratch copy |
| I4 | CS5 | `TestBreakerReadsPoolLedger` (T5) and `TestAuthFileCarriesNoLLMToken` (T10) on whichever tree CS5 starts from, with or without 0050's removal | T5's plant, a breaker fed by a parsed `token_spend`, fails on both trees |
| Y10 | CS5 | `TestNoLegacyTelemetryPaths` (O3): no non-test Go file names the UDP server, the ring slog handler or the mmap ring; `TestSpawnLogSignal` (L15): every orchestrated spawn still carries `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL` | `internal/telemetry/udp_server.go` restored in a scratch copy fails the first; a scratch spawn environment without `MCP_LOG_FILE` fails the second |
| K1 | CS5; the 0044 half verified by 0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md (P6, its L7) | `TestSecondaryInstanceHasNoCollector` (A23) and `TestSpawnLogSignal` (L15) at CS5; 0044's `TestPrimaryBoundBeforeFirstSpawn` on the S4 change's tree | `ipc.ListenPrimary` moved back after `executeBootSequence` fails 0044's L7 and this A23; a CS5 spawn environment built without `MCP_HFSC_ENDPOINT` fails L15 |
| K4 | every phase | 0048 PLAN H1's read over this PLAN's execution record: every `run-on-host` line names `--need`, none `--distro`; each phase that adds a `_windows.go` file has a `--need windows` run of its packages, exit 0, before its push | a scratch execution-record line with `--distro`; a scratch phase entry adding a `_windows.go` file with no `--need windows` run; each fails the read |
| Q1 | CS2 | via A2: `TestCredentialFromEnvUnsets` | A2's |
| Q2 | CS0 (read at each phase's exit) | via R9 (out of scope): a read of this PLAN's `### Phase` headings finds no history-adapter phase | a scratch copy of this PLAN with a `### Phase CS7: history adapter` heading fails the read |
| Q4 | CS0 (read at each phase's exit) | none of its own: an ordering ruling that, after Q29, orders no phase; Q29's read | Q29's |
| Q5 | CS2 | via W3: `TestSchemaHashWindow`, `TestSchemaHashMismatch` | W3's |
| Q6 | CS5 | via T5, T7, T8, T9 | T5's, T7's, T8's and T9's |
| Q7 | CS2 | via A5: `TestPeerPIDDiagnosticOnly` | A5's |
| Q8 | CS3 | via T1: `TestTraceparentPropagation`, `TestInboundTraceContinued` | T1's |
| Q9 | CS1 | via S6 and L11: `TestBucketTemplates`, `TestSeverityMapping` | S6's and L11's |
| Q10 | CS5 | via W6 to W13, W16, L7, L13 to L15, L19, L20 | each named row's |
| Q11 | CS2 | via W1, S3 and S8 | W1's, S3's and S8's |
| Q12 | CS2 | via A8: `TestNoFallbackCarrier` | A8's |
| Q14 | CS2 | via A19: `TestPreAuthQueueEvictOldest` | A19's |
| Q17 | CS5 | via L15 and T8 | L15's and T8's |
| Q19 | CS5 | via A19, A20, W12 and L15 | each named row's |
| Q21 | CS3 | via A21, A22, W14, D14 and L19 | each named row's |
| Q22 | CS2 | via W15: `TestLogGapsOnlyAppend` | W15's |
| Q23 | CS5 | via L15 and A17 | L15's and A17's |
| Q24 | CS5 | via A23, A22 and L15 | each named row's |
| Q25 | CS5 | via T10 and L15 | T10's and L15's |
| Q26 | CS3 | via P2: `TestAdaptivePressurePolicy`, `TestPressureComposesWithDial` | P2's |
| Q27 | CS5 | via T7 and T9 | T7's and T9's |
| Q28 | CS5 | via L15, L20 (first three cases; the deletion is out of this PLAN, Y10) and A17 | each named row's |
| Q29 | CS0 (read at each phase's exit) | a read of this PLAN's `### Phase` headings: CS0 to CS6 only, none naming Recall, Socratic Thinker, MagicDev or DuckDuckGo; `make check-records` | a scratch copy of this PLAN with a `### Phase CS7: Recall adoption` heading fails the read |
| Q30 | CS1 (*record pass 9*) | via S13 and S23 | S13's and S23's |
| Q31 | CS1 (*record pass 9*) | via X3, S13, S22 and S23 | each named row's |
| Q32 | CS1 (*record pass 9*) | via S24 | S24's |
| R9 | — | out of scope (owner ruling Q2: a later history-adapter record) | — |
| Y8 | — | out of scope (the DuckDuckGo pilot, held by the owner on 2026-12-15) | — |

Coverage: ~~184 of 184~~ 185 of 185 decided rows mapped (*record pass 5, 2026-12-15:* L21 added; *record pass 9:*
191 of 191, with S22, S23, S24, Q30, Q31 and Q32; *record pass 13, 2026-12-20:* 193 of 193, with P8 (record pass 11) and C5; *record pass 23, 2026-12-22:* A28 and A29 added under CS2, and A27 decided with no test of its own). Three rows (O2, J2, Y5) are verified wholly by another record; five (Y2,
J1, K1, K2, K3) are verified in part by another record and in part here. Confirmation's fuzz targets are placed as
above (`FuzzRecord`, `FuzzManifest` and `FuzzCatalog` in CS1, `FuzzCSSAFrame` in CS2); `testing/slogtest` runs over
`logs.Handler` in CS1; the race detector runs on `cssa`, `query` and `ring` from CS1 and on `collect` and `export`
from CS2; `cssatest`'s record and replay harness, with Confirmation's four invariants under fault injection, is built
in CS3 and run over CS1's and CS2's packages there.

## Phases

Each phase below lists its rows, files, hosts, exit criterion and stop rule. Its tests and plants are its block of the
map; its plant cases go in `scripts/plants/0046-<phase>.json`. The exit criterion of every build phase: **no blocker
from the code review, every row the phase owns tested red then green, every plant CAUGHT** (`plant.py` exit 0), all
three hosts green, `fleet_boundary_check.py` and the record checks exit 0, and Q29's read passes.

### Phase CS0: re-ground and checks (read-only; scratch only)

Rows: none owned. Gates T2 (PR6) and O7's search (PR11); records facts for Y2, Y9, I1 to I4, J1, J2 and K3.

Runs with 0044's P0 and 0047's LV0.

Steps:

1. Record this repository's and go-mcp-lib's heads, and `git status --short --branch` for both.
2. Re-ground every line the MADR cites (both grounding tables, sections 2 to 14, the state table, Appendix A's
   citations, More Information) at this repository's head and go-mcp-lib's `main`. Output: a table in the execution
   entry with each citation as `held`, `moved to <line>` or `changed`. A `changed` citation stops the phase.
3. go-mcp-lib checks, in a scratch Go module outside the tree, `GOWORK=off`, no `replace`, at the core version
   `fleet/go.mod` requires at that head (`v0.1.0` at drafting; recorded):
   - **T1's seam:** reuse 0044 P0's A1 round trip (`CallToolWithParams` with `Meta.Additional`), with a second case
     carrying the unprefixed `traceparent` and `tracestate` keys; the server handler reads both unchanged.
   - **T2 (Y7):** an observer installed through `Server.Observation` sees a successful tool call and each rejection the
     MADR names: by the gate (an unknown tool), by authentication, and by admission; a second install returns the
     "observation already installed" error (`mcp/middleware.go:144,154` at `v0.1.0`). Plant: the same observer
     installed through `UseMiddleware` misses the gate rejection, and the check FAILs. A failure reopens T2 (Y7) and
     goes to the owner; CS3 waits (PR6).
4. The `HFSC_LLM_TRACE` search (Y9, O7), read-only, across every fleet repository the coordinator registers,
   duckduckgo included, beside 0044 P0's mcplib emitter census: every non-test file that writes the prefix. Recorded
   with counts per repository. Control: a scratch directory holding a file that writes the prefix is found by the same
   search, run the same way. A producer found goes to the owner before the S4 change (PR11).
5. The MADR's unverified list (grounding, "Unverified in record pass 2"): item 1 is step 4; item 2, the sibling
   telemetry row, is read in Recall's, Socratic Thinker's and MagicDev's sources and recorded as held or changed
   (after Q29 it decides nothing here); item 3, MCP SEP-414 and MCP 2026-07-28 with SEP-2577, re-read from the
   published pages, and a changed claim stops the phase (T1, L13); item 4, vectors C1 to C3 and 0044's V1 and V2, is
   recorded as CS2's `TestCSSAHandshakeVectors`.
6. 0025's PLAN execution record: which of Phases 6 to 8 have run, and where `TestCSSAWorkerAndCssaSyncDeleted` lives
   (J1, J2, O2, PR10).
7. Whether 0049's build has landed (K3, PR12); whether 0050-REPORT's removal has landed (I1 to I4); which of 0044's
   PS, P1 and P5 have landed, and whether `fleet/go.mod` requires go-mcp-lib `v0.1.0` or `v0.2.0`; whether a
   `fleet/v0.3.0` tag exists (K2).
8. `python3 scripts/fleet_boundary_check.py` exits 0 at this head; `go list` shows no direct go-sdk import in `fleet/`.
9. The root's versions of `x/sys` and `go-winio` (Y2), and the version of `jsonschema-go` in the fleet module's graph
   (PR7's context; *record pass 5:* PR7 is ruled, so this is recorded only). *Record pass 9:* also whether 0044's P2
   has made jsonschema-go direct, and that the selected version still validates what the MADR's pass 9 grounding
   lists (a scratch module outside the tree, `GOWORK=off`: `oneOf` over `const` tags, `false` members,
   `additionalProperties: false`, unanchored `pattern`, no `format` assertion); a difference stops the phase.
10. Whether `internal/testsafety`'s `TestModuleSafety` accepts a fleet test that runs `go list` through `exec.Command`
    with a literal name, as `TestCSSAImportBoundaries` will (0010; 0048 G13); 0044 P0's answer is reused if recorded.
11. Q29's read of this PLAN's `### Phase` headings (Q2, Q4, Q29), with its plant in a scratch copy.

Files: none in the tree. The execution entry is the only write, staged by path.

Hosts: this macOS machine; no heavy run.

Exit: every step recorded with its command and output; T2's check passes with its plant caught; step 4's control
caught; ~~PR7 and~~ any producer found put to the owner with CS0's other findings (*record pass 5:* PR7 ruled
2026-12-15).

Stop rule: a failed T2 check stops CS3 until the owner rules (T2 reopens, Y7). A `changed` citation stops the phase.

### Phase CS1: the engine, logging, metrics, reads and wire DTOs

Rows: S1 to S8, S10 to S21, L1 to L6, L9 to L12, R1 to R8, R10 to R13, C1 to C4, B1 to B4, P1, P4, P6, X1 to X5, Y1
to Y3 (61); the CS1 halves of S7, S18 to S21, L2, L5, P1, P4, X1 and X2; K4 at exit. *Record pass 9:* also S22 (its
`Emit` half), S23 and S24 (64); Q30 to Q32. *Record pass 11:* P8. *Record pass 13 (2026-12-20):* C5; S11's test
moves to CS2 (owner ruling "Move S11's test to CS2 (Recommended)"). *Record pass 14 (2026-12-21; owner rulings "Blockers,
seq, real bugs (Recommended)" and "Key by (schemaId, entity) (Recommended)"):* S25, R14 and X6; S4, S8 and L2 gain
cases.

Needs the move only (PR2); runs beside 0044's PS and P1 to P4. *Record pass 9:* and the owner's re-approval of the
MADR's record passes 8 and 9 and of this PLAN.

Steps:

0. *Added 2026-12-20 (record pass 10; owner ruling "Annotate, then CS1 re-checks first (Recommended)"):* before step 1,
   re-check at CS1's head the 14 citations the MADR's record pass 10 lists: the 6 CS0 found `changed` (root `go.mod:6`
   `go-winio`; the grounding "`fleet/go.mod`"; `fleet/internal/ipc/ipc.go:98-100` and `:23-26`; duckduckgo
   `serve.go:14-16`; "no `internal/`" in "The fleet move"; the grounding "S4 and duckduckgo") and the 8 it found `moved`
   (0025-PLAN Phases 6, 7, 8, 9, 12 and 13 and the "Execution record"; `fleet/go.mod:7`; the boundary check's `CASES`
   at `:424-437`). A `changed` result stops CS1 and goes to the owner; a `moved` one is re-pointed in the record. The
   result is a dated entry in the execution record, in the shape of CS0 pass 1's step 2 table, for these 14 rows only.
1. Write the boundary tests first, in `fleet/cssa/boundary_test.go` (package `cssa_test`): `TestCSSAImportBoundaries`
   (X3), `TestCSSANoImportCycle` (X5), `TestCSSANoImportSideEffects` (X1); see them red against the plants.
2. Write each package's tests from the map, red, then the package, per sections 3 to 5, 9 to 12 and Appendix A.1 to
   A.3, A.6 to A.8:
   - `cssa`: `Engine`, `New`, `Run`, `Shutdown`, `Close`, `OnShutdown`, `Register`, `Emit`, `Health`, `Options`,
     `Record` and its bodies, `Catalog`, `Schema`, `Sink`, `Clock`, the sentinels and `*Error`; the lifecycle (X4) and
     the shutdown order's local steps (X2); the emergency stderr path.
   - `cssa/internal/ring`, `window`, `state`: ring positions, logical cursors, CRC32C, the error partition, windows
     with reset-aware differences and the byte budget, entities with revisions, expiry and tombstones.
   - `redact` (seeded by copying `fleet/diagnostics.Redact`'s and `internal/redact`'s patterns, never importing them;
     the PEM body pattern) and `logs` (`Handler`, `NewLogger`, `LevelTrace`, `LevelFatal`).
   - `metric` (instruments and the A.3 templates) and `runtimemetrics` (C3; on Windows `syscall`'s `GetProcessTimes`
     unless 0044's PS has made `x/sys` direct; Y2).
   - `query` (the local `Reader`: `Snapshot`, `Records`, `Series`, `Sources`, derived series per A.8) and `dashboard`
     (manifest validation, `Validator()`, the escaping function the renderers call, L5).
   - `wire`: the DTOs of A.1 to A.5, the schema bundle and hash, RFC 8785 through `jsontext.Value.Canonicalize` with a
     committed vector. ~~S8's generator step waits for PR7; its golden DTO test does not.~~ *Record pass 5:* S8's
     generator is a standard-library generator in `cssa/wire`'s tests (PR7 ruled, "Stdlib generator"), with no
     ordering against 0044's P2.
   - *Record pass 9:* `cssa/internal/schema`: `ParseSchema`'s dialect checks (S13), the union rules (S23), S17's
     bound over the document, the full and the `pattern`-free resolved forms on jsonschema-go (S22), the error naming
     facet, variant and member, and the generic vector generator (`TestCatalogUnionVectors`); S24's additive check;
     `Schema{ID, Document}` in `cssa` (A.7); A.8's events and states as committed documents under
     `fleet/cssa/wire/schema/1/`; `scripts/check_catalog_schemas.py` and its test (S8), Python 3.9-compatible, every
     failure a `FAIL <case>` line.
3. Every test that resolves CSSA's default root sets the fourteen variables; every other test passes an explicit
   `Options.Root` under `t.TempDir()` ([The live service (K3)](#the-live-service-k3)).
4. `go mod tidy` in `fleet/` shows no change to the requirements (Y2)~~, unless PR7's option 1 is ruled and 0044's P2
   has landed~~ (*record pass 5:* PR7 ruled for the standard library). *Record pass 9 (Q31):* except that
   jsonschema-go moves from `// indirect` to direct, at the version already selected, when 0044's P2 has not done so;
   any other change stops the phase.

Files: `fleet/cssa/*.go` and tests; `fleet/cssa/{wire,logs,redact,metric,query,dashboard,runtimemetrics}/**`,
including `runtimemetrics`' `*_linux.go`, `*_darwin.go` and `*_windows.go`; `fleet/cssa/internal/{ring,window,state}/**`;
`fleet/cssa/boundary_test.go`; *record pass 9:* `fleet/cssa/internal/schema/**`, `fleet/cssa/wire/schema/1/**`,
`scripts/check_catalog_schemas.py` and its test, `fleet/go.mod` and `fleet/go.sum` (step 4 only);
`fleet/doc.go` (*record pass 6, 2026-12-17:* extend the package list so it names
`cssa` once the package exists; do not list `cssa/internal` or `fleet/internal`); `scripts/plants/0046-cs1.json`.
~~No file outside `fleet/cssa/` and the plants file.~~ *Record pass 6:* `fleet/doc.go` is the one file outside that
set, a comment-only extension of the module's package list.

Hosts: the three hosts, fleet test lines; `runtimemetrics`' `_windows.go` natively on the Windows laptop before any
push (K4), C3 natively on each; race on Linux for `./cssa/...`; `FuzzRecord`, `FuzzManifest` and `FuzzCatalog` on
this macOS machine.

Exit and stop rule: as above. ~~S8's generator stops at PR7 if the owner has not ruled; the rest of CS1 may exit with
S8's golden DTO test green and its generator plant pending only if the owner accepts that split as a deviation.~~
*Record pass 5:* PR7 is ruled, so S8, generator included, is in CS1's exit like any other row.

### Phase CS2: exporter and collector on the shared primitives

Rows: S9, W1 to W17, A1 to A14, A16 to A22, D1 to D15, P2, P3, P5, P7 (58); the CS2 halves of S18 to S21, L2, P1, P4,
X2, A7 and A9; L1, X1, X3, K4 at exit. *Deviation 2026-12-22 (MADR record pass 22):* and A24 to A26 (61); 0044's G34
to G42, under 0044's PS amendment; ~~A27 is open, and CS2 does not resume until it is ruled.~~ *Record pass 23,
2026-12-22 (owner ruling, verbatim: "Accept all seven (Recommended)"):* A27 is decided, and CS2 also builds A28 and
A29 (63), A24's `null` case and agreement test, A1's label test, and 0044's G44 with G35's, G37's and G38's new tests
(0044 record pass 21), under the PS amendment.

Starts after 0044's PS has landed (PR4). *2026-12-22:* the owner's word "start HFSC P4 alongside CS2" is CS2's go,
read by the coordinator as such once record pass 23 is recorded and the records check passes (see the execution
record, "Record pass 23 and CS2's go").

Steps:

1. Re-ground 0044's `fleet/internal/{ipc,frame,handshake}` API as PS built it, and record it; a parameter CSSA needs
   that PS did not provide stops the phase ([Stop rules](#stop-rules)). *Record pass 7, 2026-12-18:* the admission
   queue is one PS provides (0044 row G10: a queue length and a queue wait in the listener's admission setting), so
   this step records it and the stop does not fire on it unless PS as committed lacks it.
   *Deviation 2026-12-22 (see the execution record):* step 1 found that PS's handshake cannot run A.9. Before any
   CSSA handshake code, CS2 builds 0044's Appendix A.6.1 in `fleet/internal/handshake` under 0044's PS amendment.
   That means rows G34 to G42, tests red first, their plants in `scripts/plants/0046-cs2.json`, and the A.6.1 list of
   HFSC's tests run unchanged and green. That work is part (a)'s, and part (b) starts on it.
2. Write each package's tests from the map, red, then:
   - `cssa/internal/export`: the outbox with its record and byte caps, deadlines and jittered backoff, immutable sent
     batches with `sentAt` re-stamped, coalescing before sending only, producer gap reports, the default and log
     exporters, log batching and the four-append window, heartbeats, `cssa.closing` back-off.
   - `collect`: the listener on `fleet/internal/ipc` with CSSA's settings (256 KiB frame, 16 pre-auth slots and a
     queue of 64; *record pass 7:* and the 10 s queue wait, all set on PS's admission setting, 0044 G10), the A.9 handshake through `fleet/internal/handshake` with CSSA's labels, transcript, `usable`
     predicate and session rules, the credential table and roles, both profiles, dedup per (managed server,
     `instanceId`, channel), ingress re-redaction, per-source stores, the reader methods and subscriptions,
     `current.json`, `reader.json` and `control.json` created `0600` with `O_CREAT|O_EXCL` (a user-private DACL on
     Windows), the in-process restart.
   - `cssa.CredentialFromEnv`, `cssa.ParseCredential`, `cssa.ExporterOptionsFromEnv`.
3. S9: HFSC's A.6 vectors, frame tests and pre-auth tests run unchanged with CSSA's listener beside HFSC's.

Files: `fleet/cssa/internal/export/**`; `fleet/cssa/collect/**`, including `*_windows.go` for the run files' DACL and
the pipe endpoint; `fleet/cssa/*.go` (the credential and exporter options); `fleet/cssa/wire/**` (the handshake DTOs);
`fleet/cssa/boundary_test.go` (scope extended); `scripts/plants/0046-cs2.json`. ~~No file under `fleet/internal/`.~~
*Deviation 2026-12-22 (owner rulings "CS2 extends it additively (Recommended)" and "One contract; CSSA's A.9 conforms
(Recommended)"):* in `fleet/internal/handshake`, `types.go`, `machine.go`, `client.go`, `transcript.go` (`AppendLP`
and `AppendList` only) and `doc.go` change; `schema.json`, `extension_test.go` and `schema_test.go` are added;
`proof.go`, `handshake_test.go` and `fuzz_test.go` do not change (0044 A.6.1). No other file under `fleet/internal/`,
and no file under `fleet/hfsc/`, changes. *Record pass 23, 2026-12-22:* the new
`fleet/cssa/internal/schema/hello_agree_test.go` (A24's agreement test, package `schema_test`, where X3 allows
`jsonschema-go`); `CSSAProtocol()` and `TestHandshakeLabelsDistinct` (A28, A1) in `fleet/cssa/wire/**`; A28's and
A29's tests in `fleet/cssa/collect/**`; G44's test in `fleet/internal/handshake/extension_test.go`. No other file is
added. `fleet/go.mod` and `fleet/go.sum` change only by a re-tidy after a rebase (Y2).

*Merge order with 0044's P4, 2026-12-22 (owner: "start HFSC P4 alongside CS2").* P4 builds beside CS2. The two phases
share `fleet/go.mod` and `fleet/go.sum` and no other file: P4's are `fleet/hfsc/media/**`, `fleet/hfsc/httpsrc/**`,
named engine files under `fleet/hfsc/`, `fleet/hfsc/broker/review_test.go`, `fleet/boundary_test.go` and
`scripts/plants/0044-p4.json` (0044's PLAN, Phase P4, its amendment of 2026-12-22). Whichever lands second rebases onto
the first, re-runs `go mod tidy` in `fleet/` with `GOWORK=off`, and re-runs `TestRequirementsNotAboveRoot` before its
commit.

Hosts: the three hosts; `_windows.go` added, so the Windows laptop runs `./cssa/...` natively before any push (K4),
including A20's DACL and D5's pipe name; race on Linux for `./cssa/...`; `FuzzCSSAFrame` on this macOS machine; the
timer tests at `-race -count=50`.

Exit and stop rule: as above.

*Row split for the two delegated parts, 2026-12-22 (written before any CS2 code; see [Delegation](#delegation)).* Part
(a) is `fleet/cssa/internal/export` with the shared `fleet/cssa/*.go` and `fleet/cssa/wire/**` changes the exporter
needs; part (b) is `fleet/cssa/collect/**` and its `*_windows.go`. A row with a producer half and a collector half is
split by its plants: each plant goes to the part whose code it breaks, and the row's test gets one case in each part's
package. The phase's exit is still checked once, over both parts.

| Part | Rows (whole) | Row halves (the plant named) |
| :--- | :--- | :--- |
| (a) exporter | W7, W8, W9, W11, W16, A1, A2, A8, A12, D4, D9, D10, P2 (`TestAdaptivePressurePolicy`); Q1, Q12 (via A2, A8); follow-up 7 (`Emit` hands every sink the same `Record`; `engine.go:662-664` at `c43562c`) | W5 "the exporter closes batches at 256 records only"; W6 "log records multiplexed on the default session"; W13 the producer's `gaps` content ("a coalesced `seq` not reported", "a range reported twice"); W14 "the exporter heartbeats on it"; W15 "no gaps-only append sent after a trailing shed"; A9 "the secret formatted raw into an error message"; A14 "the client accepts `result.profiles` unequal to its offer"; A16 "the interval encoded as `10.0`, and the vectors do not change"; D11 "the idle heartbeat sent at a fixed 30 s"; P1 "control and catalog traffic share the log budget"; X2 "an exporter's drain diagnostic refused at the closed gate"; X1, X3 and L1 over `export` at exit |
| (b) collector | S9, S11, W1 (with `FuzzCSSAFrame`), W2, W3, W4, W10, W12, W17, A3 to A7, A10, A11, A13, A17 to A22, D1 to D3, D5 to D8, D12 to D15, P3, P5, P7; S18 to S22, L2 and P4 (their collector and ingress cases); Q5, Q7, Q11, Q14 (via W3, A5, W1, A19); Q22 (via W15, whose halves are in both parts, so it closes at the phase exit); follow-up 4 (the ring's eviction run list, `ring.go:132-134` and `:264-272`, pruned at `:276`, at `c43562c`: many instances in one gateway ring is the collector's load) | W5 "the collector accepts a 257-record batch"; W6 "the older log session kept when a second opens"; W13 the collector storing each reason; W14 "a log session's `heartbeatSeconds` set to the interval"; W15 "an append with both `records` and `gaps` empty accepted"; A9 "a frame tap that logs before redaction"; A14 "the selection depends on the role"; A16 "a producer hello with only `instanceId` usable"; D11 "an interval of 1 accepted at hello"; X1, X3, L1 over `collect` and K4 at exit |

A1's vectors and A12's transcript are the client's and the collector's alike; part (a) builds the shared A.9
transcript and its test, and part (b) reuses them. Follow-up 9 stays out of CS2 (owner ruling "Follow-up, not now
(Recommended)").

*Row split, deviation 2026-12-22 (MADR record pass 22; 0044 record pass 18).* Part (a) also builds 0044's A.6.1
additions in `fleet/internal/handshake` (0044 rows G34 to G42) first, and part (b) starts on them. A24, A25 and A26
go to part (b): the collector decodes the hello, answers 3002 (as W3 does) and refuses after the proof. A27 is open
and goes to neither part. *Record pass 23, 2026-12-22:* A27 is decided and needs no build. Part (a) builds 0044's
G44 and G37's and G38's new tests with the rest of A.6.1, `CSSAProtocol()` in `fleet/cssa/wire` without `Authorize`,
and A1's label test. Part (b) builds A28's start check and test, A29, and A24's `null` case and agreement test.

### Phase CS3: adapters, the version 2 signal, and the tag

Rows: T1, T2, T4, T7 (producer), T9 (producer), L19, L21 (*record pass 5*), O5, Y4, Y6, Y7, K2 (~~11~~ 12); P2's dial
cases; X3's extension; L1,
X1, K4 at exit.

Starts after CS2 and after 0044's P1 (PR5), with CS0's T2 check passed (PR6). It does not wait for go-mcp-lib's
`v0.2.0` or 0044's P5 (Y7).

Steps:

1. Tests first, per the map; then `cssamcp`: `Install`, `Wrap`, trace extraction and validation with inbound
   continuation, `RegisterInternalLogsTool` with the A.11 input, at the core version `fleet/go.mod` requires; Y7's
   pinned `v0.1.0` build in a scratch copy. *Record pass 5 (L21):* the A.11 input keeps `max_lines` (default 25, cap
   1000) and `session_id` beside `source`; the text is capped at 256 KiB, the newest whole records kept with one
   truncation line when any are ~~left out~~ left out by the byte cap; `InternalLogsOptions` gains `MaxLines` and
   `MaxOutputBytes`. *Second set (L21's floor):* a non-zero `MaxOutputBytes` below one 16 KiB record plus the longest
   truncation line is a registration error.
2. `hfsccssa`: `hfsc.Options.Observer` events to `artifact.transfer.*`, with no digest, URI, name or byte.
3. `fleet/orchestrator` version 2 (Appendix A.10): `SetOutcome`, and `Middleware` writing
   `{v: 2, outcome, inferred: true}` only when the handler set none; `Inject` and `Owned` unchanged.
4. `fleet/diagnostics.RegisterTool` marked deprecated (O5), still working on its `*Buffer`.
5. `cssatest`: the fake collector, fault peers, the record and replay harness with Confirmation's invariants, the fake
   clock; run over CS1's and CS2's packages.
6. 0047's LV1, under 0047's PLAN, inside this phase before the tag (PR8); P2's dial cases written with it.
7. Y4: the twelve public CSSA packages added to `scripts/fleet_consumer_smoke.py`'s `PACKAGES`; its test updated.
8. K2: if 0044's P5 has not added `changelog-unreleased` with `--version <tag>` and `--engine <hfsc|cssa>`, CS3 adds it
   to `scripts/fleet_boundary_check.py` under that name and interface, with `scripts/fleet_boundary_check_test.py`
   cases for both engines, red first; otherwise CS3 only calls it.
9. `fleet/CHANGELOG.md` gains the `<tag>` entry in this phase's last commit (Y6): the CSSA packages; the
   `fleet/orchestrator` version 2 change, stated as a behaviour change for any reader of version 1; the `RegisterTool`
   deprecation; 0047's fleet-side DTOs and producer handling (*record pass 8, pending re-approval:* and its public
   `collect` API: the `cssa.control.setLevel` dispatch to a host function, the per-session `cssa.logs.setLevel` request,
   the hook at log-session open, the per-server cut-over state and the control-session client, 0047 rows LP1 to LP5;
   and the restricted profile's `pattern`, row S13); any requirement made direct; AF7's mention of AF5 and AF6
   when it is the first tag after `fleet/v0.2.0`; and every `fleet/hfsc/...` package present listed as "unstable,
   unreleased" (K2); without repeating the `changelog-source` phrase.
10. Tag step, after the owner's commit and push and a green `main` CI run: the owner cuts and pushes `<tag>`,
    `fleet/v0.4.0` if `fleet/v0.3.0` exists then, otherwise `fleet/v0.3.0`; Y6's and K2's evidence is recorded with
    `<tag>` as the parameter, K2's case run as `--engine cssa`.

Files: `fleet/cssa/cssamcp/**`, `fleet/cssa/hfsccssa/**`, `fleet/cssa/cssatest/**`; `fleet/orchestrator/orchestrator.go`
and its tests; `fleet/diagnostics/tool.go` (the deprecation) and its test; `fleet/cssa/boundary_test.go` (X3 extended);
`fleet/CHANGELOG.md`; `scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py`;
`scripts/fleet_boundary_check.py` and `scripts/fleet_boundary_check_test.py` if step 8 adds the case;
`scripts/plants/0046-cs3.json`. *(2026-12-16 amendment, 0047's LR4, owner ruling "In LV1, inside CS3
(Recommended)":)* also `fleet/cssa/collect/**`, written by 0047's LV1 (step 5) for the level dial's collector-side
plumbing, on CS2's tree and before the tag; see [Shared-file ownership](#shared-file-ownership).

Hosts: the three hosts; race on Linux for `./cssa/...` and `./orchestrator`; the two Python test files under `python3`
and `/usr/bin/python3` (3.9).

Exit: as above, plus Y6's and K2's evidence for the pushed tag. Stop rule: as above; a failed resolution of the tag
through the proxy after 0048's one wait is a stop.

### Phase CS4: MagicTools self-adoption, with or after P6

Rows: O2, O4, O6, O7, I1, I2, I3, J1, J2, Y5, Y9, K3 (12); the CS4 halves of T1, T4 and L5; X1, X3, K4 at exit; the
root half of the go-sdk gate (`TestNoDirectGoSDKImports`, the S4 record's) checked green.

Starts only after the S4 change has landed (PR9), with 0025's Phase 6 executed (PR10) and PR11 met. Section 14 step 2.

Steps:

1. Read 0025's PLAN execution record (J2); re-ground `cmd/mcp-server-magictools/main.go`, the dashboard files,
   `cmd/mcp-server-magictools/proxy.go`, `internal/client/lifecycle.go`, `internal/client/snapshot_helpers.go`,
   `internal/handler/proxy_*.go`, `internal/handler/diagnostic_handlers.go`, `internal/telemetry/*`,
   `internal/logging/*` and `internal/db/*` at the S4 change's tree, and record each citation as held, moved or
   changed.
2. Write CS4's tests from the map, red, then:
   - MagicTools' engine (namespace `mcp-server-magictools`), all host logging through `logs.Handler`, local only (no
     exporter and no collector until CS5);
   - instruments and spans: `cssamcp.Install` on MagicTools' server, the gateway's `rpc.client.*` from the results it
     receives, and the outbound `traceparent` and `tracestate` in `_meta` through 0044's outbound allowlist (T1);
   - `get_internal_logs` through `cssamcp.RegisterInternalLogsTool` (section 5), its `source` filter left to CS5;
   - the read API and the TUI dashboard on the engine: logs with their time, severity and body from
     `query.StoredRecord` (`TestDashboardLogsFromReadAPI`, J1's F1 to F3), escaping per L5, `cssa_*` keys per I2;
   - the measurement inventory (O4, I1, I3): every snapshot and `self_check` field, E1 to E8 included, mapped to a
     descriptor or a recorded retirement; `cssa_offload` and `cssa_hash` renamed or retired; legacy "CSSA" labels
     renamed or removed;
   - the `proxy` processes' local engine with no exporter (O6);
   - `hfsccssa` wired onto MagicTools' `hfsc.Store`'s `Observer` (T4), where 0044 U3 removed the HFSC cards;
   - Y9: the ring and its `self_check` view, `FlushHFSCTrace`, `HFSCTraceDocument`, `IndexHFSCTrace`, the mapping and
     prune entry removed; the stored `hfsc_trace` documents deleted once at the first start, the count reported; O7's
     gate;
   - K3: `TestTestsIsolateFromLiveService` gains CSSA's default root and scans CS4's tests.

Files: `cmd/mcp-server-magictools/main.go`, `dashboard_views_ext.go`, `dashboard_views_mid.go` and the other dashboard
files, `proxy.go`; `internal/logging/*`; `internal/handler/diagnostic_handlers.go`, `internal/handler/proxy_*.go`;
`internal/client/lifecycle.go`, `internal/client/snapshot_helpers.go`; `internal/telemetry/*`; `internal/db/*` (the
`hfsc_trace` document, mapping and prune entry); `internal/testsafety/live_service_isolation_test.go`; new tests beside
each; `scripts/plants/0046-cs4.json`. See [Shared-file ownership](#shared-file-ownership).

Hosts: the three hosts, root and fleet: macOS `run-heavy -- make test`; Linux
`run-on-host --need linux --no-wsl -- make test`; Windows `run-on-host --need windows -- env GOWORK=off go test
-tags magictoolstestseam ./...` and the fleet line; race `run-on-host --need linux --no-wsl --race -- make race`;
`make lint` under three GOOS on this macOS machine. Windows primary-bind tests run once 0049's build has landed, else
they skip naming 0049 (PR12). The 0045 smoke gate runs before a push if `CLAUDE.md` then requires it, through the three
host lines and under the stop rules of [The live service (K3)](#the-live-service-k3).

Exit: as above, with 0025's `TestCSSAWorkerAndCssaSyncDeleted` and the S4 record's checks green on the same tree. Stop
rule: as above; a CS4 edit that the S4 change's tree makes ambiguous (a cited line changed in meaning) stops the phase.

### Phase CS5: MagicTools collector and the internal legacy deletion

Rows: L7, L8, L13, L14, L15, L20 (first three cases), T3, T5, T6, T8, T10, A15, A23, O1, O3, I4, Y10, K1 (18); the CS5
halves of A7, A9, T7, T9, J1 and K3; X1, X3, K4 at exit.

Starts after CS4. Section 14 step 3. Row Y10 governs its deletions: CS5 deletes the legacy internal to MagicTools (the
UDP server, the ring slog handler, and the mmap ring, after P6's replacement of `interceptTier1Native`'s parking);
the legacy that faces sub-servers stays, and the sub-server adoptions that remove it are out of this PLAN while
duckduckgo is held. 0047's LV2 and LV3 land inside this phase, under 0047's PLAN.

Steps:

1. Re-ground the files of CS4's step 1 at CS4's tree, plus `internal/llm/**`~~, `internal/ipc/ipc.go` and the
   `analyze_system_logs` handler~~ and `internal/ipc/ipc.go` (*record pass 5:* the `analyze_system_logs` handler is
   `AnalyzeSystemLogs` in `internal/handler/diagnostic_handlers.go`, `:169` at `4544c76`, a file already in CS4's
   list).
2. Write CS5's tests from the map, red, then:
   - the collector on the primary only, after `ipc.ListenPrimary` (Q24, K1); a secondary keeps its local engine and
     writes `<name>.<id>.log`;
   - MagicTools' own records through a host `cssa.Sink` to the collector, the engine's own file sink off; the fleet log
     file written by the collector alone, JSON Lines, rotating and bounded (L14);
   - the spawn environment: `MCP_CSSA_ENDPOINT`, `MCP_CSSA_CREDENTIAL`, `MCP_CSSA_LOG_LEVEL` and the per-spawn
     `MCP_LLM_TOKEN` for an orchestrated server spawned by the primary; `MCP_HFSC_ENDPOINT` kept (K1); `MCP_LOG_FILE`
     pointed at `<name>.legacy.log` and `ORCHESTRATOR_LOG_LEVEL` kept for every spawn (L20, Y10);
     `analyze_system_logs` tails the fleet log file and the legacy file;
   - the child stderr adapter (L8); credential revocation on child exit (A7);
   - the LLM pool: per-spawn credentials, attribution by credential, one charge per call (T3, T8), `llm.*` dimension
     caps (T6), the breaker on the pool's ledger with its persisted quota and `token_spend` retired (T5), the auth file
     without `llm_token` (T10);
   - the gateway reading the typed outcome signal from `_meta`, the text parse kept for every server that has not
     adopted version 2 (T7, T9, Q27);
   - `get_internal_logs`' `source` filter (L7); the Badger log sink and the MCP log bridge retired (L13);
   - single ingestion per server (O1); A15's gate over the tool handlers;
   - the internal legacy deleted under `TestNoLegacyTelemetryPaths` over Y10's list and Y9's (O3);
   - K3: the gate scans CS5's tests.
3. 0047's LV2 and LV3 under 0047's PLAN.

Files: `cmd/mcp-server-magictools/main.go` and the dashboard files LV3 touches; `internal/client/lifecycle.go`;
`internal/llm/**`; `internal/ipc/ipc.go` (the auth file); `internal/handler/proxy_postprocess_helpers.go`,
`proxy_pipeline_helpers.go`, `proxy_handlers.go`, `proxy_service.go`, `diagnostic_handlers.go` ~~and the
`analyze_system_logs` handler~~ (*record pass 5:* `get_internal_logs`' `source` filter, L7, and `AnalyzeSystemLogs` at
`:169`, L7, L20, both in that file); `internal/logging/*`; deleted: `internal/telemetry/udp_server.go`,
`internal/telemetry/ringbuffer.go`, `internal/telemetry/ringbuffer_handler.go` and their callers;
`internal/testsafety/live_service_isolation_test.go`; new tests beside each; `scripts/plants/0046-cs5.json`.

Hosts: as CS4.

Exit: as above, on CS4's tree, with 0044's `TestPrimaryBoundBeforeFirstSpawn` green. Stop rule: as above; a deletion
that would remove legacy facing sub-servers stops the phase (Y10).

### Phase CS6: benchmarks and native runs with a host precondition

Rows: none first written. Finishes Y3's record that every native test ran on its host; K4.

Runs beside 0044's P8.

Steps:

1. Benchmarks of the engine, the exporter and the collector against section 9's Sizes, with a recorded baseline per
   host. A default changes only by an amendment (section 9).
2. Every native test that skipped for a host precondition (0049's build, PR12) is run and recorded as run, not
   skipped, on its host (Y3).

Files: benchmark files under `fleet/cssa/...`; test-only changes if a precondition harness needs them;
`scripts/plants/0046-cs6.json` if a step adds a check.

Hosts: the three hosts. Exit and stop rule: as above; a missing precondition is a stop, never a skip that passes.

## Verification

- Per phase: the map's tests red, then green, on the three hosts; every plant `CAUGHT`; the fuzz targets run;
  `fleet_boundary_check.py`, `ci_contract_check.py`, `make check-records` and `make markdownlint` exit 0; `make lint`
  under three GOOS prints `0 issues.` for both modules.
- After CS3: the tag's Y6 and K2 evidence.
- After CS4 and CS5: the whole suite on three hosts with race on Linux, on the S4 change's descendants.
- The K4 read over the execution record, and Q29's read over this PLAN, at each phase's exit.

## Rollout

- CS1 to CS3 add `fleet/cssa/...`, change `fleet/orchestrator` and deprecate `RegisterTool`; nothing reaches an
  adopter until CSSA's tag after CS3, which adopters require as a tag, never a `replace` or a workspace.
- CS4 and CS5 reach the MagicTools binary only through the S4 change's root `replace => ./fleet` and its release check
  (0044 F5).
- Sub-servers keep the legacy log variables until their own adoptions (Y10).

## Rollback

- CS1 to CS3: the owner reverts the phase's commit. No root code imports fleet before the S4 change, so the binary is
  unaffected.
- A published tag is never moved or deleted. A defect in it is fixed by a later patch tag with its own CHANGELOG entry.
- CS4 and CS5: each is reverted as one commit, CS5 before CS4. Reverting CS5 restores the UDP server, the ring slog
  handler and the mmap ring with their readers; reverting CS4 restores the legacy dashboard readers.
- Y9's deletion of stored `hfsc_trace` documents at first start cannot be undone. They have no reader after CS4; the
  deletion reports the count.
- CSSA's rings, state and windows are volatile (section 9); a rollback loses nothing durable.

## Completion Criteria

- Every decided row in the map is tested red then green, with its plant caught, or verified by the named record.
- CS0's checks pass; PR7 is ruled (*record pass 5:* met, 2026-12-15); CSSA's tag is published with Y6's and K2's
  evidence.
- CS4 and CS5 have landed after the S4 change, with 0025's and the S4 record's checks green.
- CS6's native runs are recorded as run on each host.
- L20's last case, Q28's deletion and the legacy that faces sub-servers are recorded as not executed, with Y10 as the
  reason.
- The status moves to `complete` only when all of the above hold.

## Follow-ups for review

Not decided by this PLAN; for the owner or the PLAN's review.

1. ~~No row bounds `get_internal_logs`' result under go-mcp-lib's frame. `RecordsReadParams.limit` allows 500 records
   of up to 16 KiB each (A.1, A.4), about 8 MiB, over the default 4 MiB frame, which go-mcp-lib's `v0.2.0` keeps as the
   default (its V51). The tool's output bound under the frame is not stated in section 5 or A.11.~~ **Closed** 2026-12-15
   (record pass 5) into MADR row L21, by the owner's ruling "Keep args, cap at 256 KiB (Recommended)"; the default
   4 MiB frame is go-mcp-lib 0024's V48, not V51.
2. ~~PR7, the schema generator's dependency~~ **Closed** 2026-12-15 (record pass 5): PR7 ruled, "Stdlib generator"
   ([Schema generator dependency, ruled](#schema-generator-dependency-ruled)).
3. *Closed 2026-12-21 (record pass 14) into the MADR's row X6: `Register` validates manifests with no engine lock held.* *Added 2026-12-20 (CS1 review, carried by CS1 pass 2), for CS2 and the dashboard unit:* `Register` calls the
   `ManifestValidator` with the catalog lock held (`fleet/cssa/catalog.go:267`, under the lock taken at `:166`; pass 1
   `:173`), so a validator that calls back into the engine (`Descriptor`, `Catalog`) deadlocks. The dashboard unit's
   validator must not, or `Register` must validate outside the lock; no row says which.
4. *Added 2026-12-20 (CS1 review, carried by CS1 pass 2), for CS2:* the ring keeps one eviction run per break in an
   instance's `seq` (`fleet/cssa/internal/ring/ring.go:245-254`; pass 1 `:237-247`); records without contiguous `seq`
   from many instances can pile up runs between prunes. No row bounds the run list.
5. *Added 2026-12-20 (CS1 pass 3, unit A's D4), for CS5:* section 9's "expensive collectors are cached" (15 s) is
   not built. MagicTools' expensive collectors (storage size, document counts) arrive in CS5; a cache needs a row
   and an API choice there (for example a `metric` option on the observable constructors, or a cache at the host's
   callback).
6. *Added 2026-12-20 (CS1 pass 3, unit C), for CS3:* S24's committed half,
   `TestCatalogSchemasAdditiveSinceLastTag` over the committed documents under `fleet/cssa/wire/schema/1/` against
   the previous CSSA tag, is not built; it is vacuous until a tag holds a document. Its natural place is `wire`'s
   tests at CS3's tag step, with `internal/schema.CheckAdditive`.
7. *Added 2026-12-20 (the CS1 pass 2 delta review), for CS2:* `Emit` hands every sink the same `Record` value
   (`fleet/cssa/engine.go:641-643`; the review's `:638-640`), so its slices and bodies are shared between sinks,
   and a sink that changes what it was handed changes what another sink sees. No row says a sink treats a record
   as read-only, or that `Emit` copies per sink.
8. *Added 2026-12-20 (CS1 pass 3 integration):* `query.Freshness`, `query.Series` and `query.Point` duplicate
   `wire.Freshness`, `wire.Series` and `wire.Point`, as `query.StoredRecord` duplicated `wire.StoredRecord` before
   the integration made it an alias. One type each, as for the stored record, is for the owner.
9. *Added 2026-12-21 (record pass 14; the second CS1 review; owner ruling "Follow-up, not now (Recommended)"), for CS2:* the MADR's S23 **live** rule is checked pairwise between facets
   (`fleet/cssa/internal/schema/union.go`); with three or more facets a variant can pass every pair while no full
   combination of variants is satisfiable. Strengthening the rule, and its wording, needs a row there.

## Execution record

Passes are numbered as they run: `Phase <name>, pass <n> (<date>)`, each with the commands, exit codes and output that
verify it, the plants' `CAUGHT` lines, and a dated deviation entry for every departure from this PLAN.

*Re-approved 2026-12-19 with its MADR (owner: "Accept 0047; re-accept 0046 (Recommended)"). Status stays `proposed` until CS0 starts.*

### Phase CS0, pass 1 (2026-12-20)

Run on the owner's word of 2026-12-20 ("i pushed magictools, work on HFSC P1, and CSSA CS1"; CS0 is CS1's
prerequisite), CS0 only, read-only. Every citation and check is read at commit `83b75e4` (a scratch clone, or `git show
83b75e4:<path>`), not at the working tree, because another build (0044's P1) is writing `fleet/hfsc/**` in it. Scratch
modules and one scratch clone live outside the tree (`<scratch>/mt-cs0/`); no file of the tree changed except this
entry, and the working tree's untracked `fleet/hfsc/` is not mine. No built binary of this module ran, and no heavy run
was needed.

**Verdict: CS0's exit is not met.** 6 citations are `changed` (below), so the phase stops under its stop rule. Every
one is a consequence of work that has landed since the record last grounded them (0044's PS, duckduckgo's own fleet
move), and none contradicts a decided row. T2's check passed with its plant caught, T1's seam held, step 4's search
found no producer with its control caught, and all other steps are recorded. The 6 go to the owner as a record
amendment (record pass 10) before CS1.

#### Step 1: heads

| Repository | Head | `git status --short --branch` |
| :--- | :--- | :--- |
| this repository | `83b75e4` (main = origin/main) | `## main...origin/main`; later in the pass `?? fleet/hfsc/` (0044 P1's work, not mine) |
| go-mcp-lib | `93a5d1f` (main) | `## main...origin/main [ahead 2]` and one modified file, `docs/decisions/0019-PLAN-accept-a-legacy-ping-that-carries-no-params.md` |

#### Step 2: citations re-grounded

Method: a Python read extracted every `file:line` citation from the MADR as committed at `83b75e4` (90 with a file name,
72 more lines with a bare `:N` continuation), each range was read at its commit (this repository `83b75e4`;
go-mcp-lib `93a5d1f` and its tag `v0.1.0`; Go 1.27.5's `GOROOT`; the module cache for jsonschema-go `v0.4.3`, mcplib
`v1.4.1` and x/sys `v0.41.0`/`v0.50.0`; duckduckgo `709b1a6`) and matched against the claim, and the claims the grounding
tables make about repository state were read the same way. Duplicate citations are one row. The MADR's six
self-citations in "Contradictions removed" (`:690-692`, `:1286`, `:704-713`, `:2808`, `:587-590`) name "this file's
lines before pass 9, working tree on `a5da3f2`" and are locators in a superseded file version: not re-groundable, not
counted. The row IDs the MADR cites in 0044 (24 IDs), 0048 (21), 0047 (17) and 0025 (7) all exist in those records at
`83b75e4`, and the MADR's 11 relative record links all resolve.

**67 citation rows: 53 held, 8 moved, 6 changed.**

| # | Citation (the MADR's, at the commit named) | Result | Note |
| ---: | :--- | :--- | :--- |
| 1 | telemetry.go:33,47,54-57 | held |  |
| 2 | optimization_metrics.go:17 | held |  |
| 3 | snapshot_helpers.go:48-63 | held |  |
| 4 | snapshot_helpers.go:84 | held |  |
| 5 | snapshot_helpers.go:100 | held |  |
| 6 | dashboard_views_mid.go:36,80 | held |  |
| 7 | dashboard_views_ext.go:31 | held |  |
| 8 | ringbuffer.go:18-20 | held |  |
| 9 | ringbuffer_handler.go (file) | held |  |
| 10 | lifecycle.go:292-308 | held |  |
| 11 | lifecycle.go:297-298,821,824,854 | held |  |
| 12 | lifecycle.go:767-789 (and :771) | held |  |
| 13 | proxy_postprocess_helpers.go:17-64 (28-32, 33-43, 45-61, 54-60) | held |  |
| 14 | udp_server.go:18,22,143 | held |  |
| 15 | proxy_pipeline_helpers.go:194-206 | held |  |
| 16 | `$GOROOT` testing/slogtest/slogtest.go:134,148,163,178 | held |  |
| 17 | root go.mod:19-20 | held |  |
| 18 | root go.mod:23 | held |  |
| 19 | root go.mod:30 | held |  |
| 20 | root go.mod:82 | held |  |
| 21 | root go.mod:6 (go-winio `v0.6.2`, also Y2's `v0.6.2 at f7aa23c`) | changed | line held, version now `v0.6.4` (anticipated by Y2: PS raised it) |
| 22 | diagnostic_handlers.go:22 | held |  |
| 23 | logging.go:97-122 | held |  |
| 24 | db/badger.go:2360,2371 | held |  |
| 25 | proxy.go:297-330 | held |  |
| 26 | proxy_handlers.go:584-587 | held |  |
| 27 | proxy_service.go:578 | held |  |
| 28 | dag_metrics.go:233 | held |  |
| 29 | fleet/diagnostics/tool.go:15,19-21,28-29,87 | held |  |
| 30 | fleet/diagnostics/redact.go:14-35 (33) | held |  |
| 31 | main.go:548,585,619-625 | held |  |
| 32 | internal/ipc/ipc.go:13-19,28-39 (29) | held |  |
| 33 | internal/ipc/ipc_unix.go:13-31 | held |  |
| 34 | config.go:175-188,193-202,214-216,290-291,329 | held |  |
| 35 | fleet/orchestrator/orchestrator.go:28,38-43,77-94,104-126 | held |  |
| 36 | go-mcp-lib mcp/middleware.go:142-159 (main) | held | `Observation` now at :145, :155 on main (`v0.1.0` :144, :154), inside the cited range |
| 37 | go-mcp-lib mcp/middleware.go:144,154 at `v0.1.0` | held |  |
| 38 | go-mcp-lib 0016-MADR:591 (FA17) | held |  |
| 39 | go-mcp-lib go.mod:6 (jsonschema-go `v0.4.3`) | held |  |
| 40 | mcplib `v1.4.1` diagnostic.go:14-15,19-20 | held |  |
| 41 | jsonschema-go `v0.4.3` validate.go, resolve.go, schema.go (all cited ranges) | held |  |
| 42 | x/sys `v0.41.0` and `v0.50.0`: `GetNamedPipeClientProcessId`, `GetProcessTimes`, `LOCAL_PEERPID`; four names absent | held | lines at v0.50.0: 2539, 2643 |
| 43 | fleet/go.mod:1,3 (module path, `go 1.27.5`) | held |  |
| 44 | fleet/go.mod:5 ("go-mcp-lib required", section 2) | moved | moved to :7 |
| 45 | fleet/go.mod:7-18 (grounding "fleet/go.mod": only direct requirement go-mcp-lib; x/sys `v0.41.0` `// indirect` at :16; go-winio absent) | changed | now three direct (go-winio `v0.6.4`, go-mcp-lib `v0.1.0`, x/sys `v0.50.0`); anticipated by Y2 (PS landed, 83b75e4) |
| 46 | fleet/go.mod:12 (jsonschema-go `v0.4.3` indirect) | held |  |
| 47 | scripts/fleet_boundary_check.py:421-433 (`CASES`, 12 cases) | moved | moved to :424-437; still 12 cases |
| 48 | Makefile:69 | held |  |
| 49 | scripts/fleet_consumer_smoke.py:40 (`PACKAGES`) | held |  |
| 50 | fleet/CHANGELOG.md:6 (one entry, v0.2.0) | held |  |
| 51 | 0025-MADR:104 (E3) | held |  |
| 52 | 0025-PLAN:2 (`status: accepted`) | held |  |
| 53 | 0025-PLAN:241 (Phase 6) | moved | moved to :252 |
| 54 | 0025-PLAN:260 (Phase 7) | moved | moved to :271 |
| 55 | 0025-PLAN:282 (Phase 8) | moved | moved to :293 |
| 56 | 0025-PLAN:301-303 (Phase 9, the LLM trace ring) | moved | moved to :312-314 |
| 57 | 0025-PLAN:366-379,385-399 (Phases 12 and 13) | moved | moved: Phase 12 is :377-397, Phase 13 is :398-419; the old range now straddles Phase 12's files |
| 58 | 0025-PLAN:456-458 ("Execution record") | moved | moved to :471-474 |
| 59 | fleet/internal/ipc/ipc.go:23-33 (`Admission`) | held |  |
| 60 | fleet/internal/ipc/ipc.go:98-100 and :23-26, PS's uncommitted tree (`ErrQueue` refusal, record pass 7) | changed | `ErrQueue` is gone at 83b75e4 (0044 G10 implemented the queue); the cite is a dated finding, superseded by the ruling |
| 61 | duckduckgo cmd/mcp-server-duckduckgo/serve.go:13-15 ("from the old path") | changed | imports now at :14-16 and from the magictools fleet path (duckduckgo `709b1a6`) |
| 62 | grounding "The fleet move": `fleet/` holds four packages, "no `internal/`" | changed | `fleet/internal/{ipc,frame,handshake}`, `boundary_test.go`, `doc.go` now present (PS) |
| 63 | grounding "S4 and duckduckgo": requires `go-mcp-lib/fleet v0.1.0`, `go 1.27.0`, toolchain `go1.27.4` | changed | now `fleet v0.2.0` (magictools path), `go 1.27.5` |
| 64 | `fleet/v0.2.0` peels to `f26781a`, the only `fleet/*` tag | held |  |
| 65 | go-mcp-lib `23c8bca` removed its `fleet/`; no tag after `v0.1.0` | held | tags: `fleet/v0.1.0`, `v0.1.0`; `fleet/` absent on main |
| 66 | MCP SEP-414 (Final; unprefixed `traceparent`/`tracestate`/`baggage` an exception to the prefix rule) | held | re-read 2026-12-20 |
| 67 | MCP 2026-07-28 with SEP-2577 (Logging deprecated; migrate to OpenTelemetry) | held | re-read 2026-12-20; see finding 4 |

Moved rows are re-pointed, not wrong; the `changed` rows 21, 45, 60, 61, 62 and 63 each state a fact that landed
differently from the grounding: go-winio `v0.6.4` and the three direct requirements of `fleet/go.mod` (0044 PS), the
`ErrQueue` finding (superseded by 0044's G10), and duckduckgo's move to the magictools fleet path at `go 1.27.5`.
Row Y2's rule (the fleet requires `x/sys` and `go-winio` at the root's version, never above) holds on the new
numbers: fleet and root both resolve go-winio `v0.6.4`, x/sys `v0.50.0`, x/sync `v0.25.0`, jsonschema-go `v0.4.3`.

#### Step 3: go-mcp-lib checks

Scratch module `example.com/mtcs0` (`<scratch>/mt-cs0/gomcp`), `go 1.27.5`, `GOWORK=off`, no `replace`, requiring
go-mcp-lib `v0.1.0`, the version `fleet/go.mod:7` requires at `83b75e4`; `go list -m` resolves go-mcp-lib `v0.1.0` and
go-sdk `v1.8.0`. Command: `env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go test -count=1 -v ./...`, exit 0, three tests
`PASS`.

| Row | Test | Result (exit 0 run) | Plant (`CS0_PLANT`) | Plant run: exit 1, CAUGHT by |
| :--- | :--- | :--- | :--- | :--- |
| T1 | `TestT1Seam` | `CallToolWithParams` with `Meta.Additional`: 0044 A1's canary `io.github.maccavelli/hfscGrant` and the unprefixed `traceparent` and `tracestate`; the handler reads all three unchanged | `t1`: the members not sent | three `FAIL T1 handler saw <key>="", want ...` lines |
| T2 (Y7) | `TestToolCallSignals` | an observer installed with `Server.Observation` saw the successful call (`ok`) and three rejections as `protocol_error`: an unknown tool, `Authorize` and `Admission` | `usemiddleware`: the same observer through `UseMiddleware` | `FAIL observer never saw the call to "nosuchtool"`, `"secret"` and `"busy"` (the successful call is seen) |
| T2 (Y7) | `TestObservationSlotNotReplaced` | a second `Observation` returns `mcp: observation already installed` and the first observer keeps seeing calls | none in CS0 (CS3's plant is a replacing `cssamcp.Install`) | not applicable |

An unknown tool is refused outside the user links as well as the gate, so the one `UseMiddleware` plant shows all three
rejections missing. A gate rejection by an undecodable request was not built (the transport guards reject it before the
chain); the PLAN names the unknown tool as the gate case. `mcp.ResourceLinkResult` exists on go-mcp-lib `main`
(`mcp/results.go:66`) and not in the `v0.1.0` module, which is Y7's plant for CS3.

#### Step 4: the `HFSC_LLM_TRACE` search (Y9, O7)

Command: `python3 <scratch>/mt-cs0/search.py <coordinator>/fleet/repos.toml --control`, exit 0: for each of the ten registered
repositories, `git grep -F -n -I HFSC_LLM_TRACE HEAD` over tracked files, counted as Go non-test, Go test and other.

| Repository (HEAD) | Go non-test | Go test | Other |
| :--- | ---: | ---: | ---: |
| magic-cli-remote (`f3d10ea7`), gobble-cli (`1a9ae0f`), acp-go-sdk2 (`9f34f17`), go-selfupdate-lib (`dc1d38a`), go-llmprovider-sdk (`7ef5921`), go-tui-lib (`1e8ac01`), mcp-server-duckduckgo (`709b1a6`), go-shared (`8c381df`) | 0 | 0 | 0 |
| go-mcp-lib (`93a5d1f`) | 0 | 0 | 1 (its 0016 MADR) |
| this repository (`83b75e4`) | 8 | 0 | 31 (0044, 0046 and 0047 records, reports) |

The eight Go hits are all receivers or comments: `internal/client/lifecycle.go:297-298` (the prefix match and its
slice), `:821-822` (comments), `internal/client/manager.go:44,82,114` and `internal/handler/diagnostic_handlers.go:392`
(comments). **No file writes an `HFSC_LLM_TRACE|` message: no producer.** The unregistered siblings (Recall,
Socratic Thinker, MagicDev, mcplib) were searched the same way: 0 hits in each. Control: a scratch git repository with a
committed Go file writing the prefix (`slog.Info("HFSC_LLM_TRACE|" + p)`), searched by the same function: 1 Go non-test
hit, found.

#### Step 5: the unverified list

1. `HFSC_LLM_TRACE`, no producer in sibling sources: held (step 4).
2. The sibling telemetry row: held. Recall (`internal/telemetry/udp.go:80`, `cmd/mcp-server-recall/dashboard.go:162`),
   Socratic Thinker (`internal/telemetry/server.go:27`) and MagicDev (`internal/telemetry/udp_server.go:104`) each run
   their own UDP server and dashboard dial; Socratic's `Query30DayAggregates` (`internal/metrics/store.go:109-123`)
   sums every stored `metric:*` snapshot's fields, as the row says; duckduckgo has no UDP transport (0 hits for
   `ListenUDP`/`DialUDP`, `HFSC_LLM_TRACE` search above). All three run go-sdk `v1.6.1` with mcplib. After Q29 it
   decides nothing here.
3. MCP SEP-414 and MCP 2026-07-28 with SEP-2577, re-read from the published pages on 2026-12-20: SEP-414 is Final,
   documents `traceparent`, `tracestate` and `baggage` in `_meta` as an exception to the DNS-prefix convention, and warns
   that namespacing `traceparent` "will break traces and log correlation"; SEP-2577 ("Deprecate Roots, Sampling, and
   Logging") is Final, deprecates `logging/setLevel` and `notifications/message`, and names OpenTelemetry for
   structured observability; the 2026-07-28 changelog lists both (SEP-414 under minor changes, SEP-2577 under
   Deprecated). **No claim changed.** See finding 4.
4. Vectors C1 to C3 and 0044's V1 and V2: recorded as CS2's `TestCSSAHandshakeVectors`.

#### Step 6: 0025's PLAN execution record

0025's PLAN is `accepted`; its "Execution record" (`:471-474`) reads "(Empty until the phases run.)". Phases 6 to 8
have not run: `cssaWorker` is still `internal/telemetry/telemetry.go:54`. `TestCSSAWorkerAndCssaSyncDeleted` appears
only in records (0025's PLAN `:84`, `:265`; this MADR and PLAN); no Go file holds it (`git grep` over `*.go` at `83b75e4`
finds nothing). It will live in `internal/telemetry` (0025's PLAN `:265`). CS4 waits on it (J2, O2, PR10).

#### Step 7: landing state

- 0049: not landed. Its PLAN is `in-progress` with "Not started"; no Go file names `MCP_MAGIC_TOOLS_PIPE_NAME`.
  `TestTestsIsolateFromLiveService` does not exist (0044 P6). K3's Windows primary-bind tests skip, naming 0049.
- 0050-REPORT: `status: complete`; its removal has not landed: `internal/telemetry/dag_metrics.go` exists, and
  `cmd/mcp-server-magictools/main.go:462` still calls `RegisterPipelineTools`. I1 to I4 take the "without the removal"
  branch today.
- 0044: PS landed (`83b75e4`, "implement Phase PS ipc listener, queue and handshake"); P1 is in progress
  (untracked `fleet/hfsc/`, uncommitted); P5 has not run. 0044's record and PLAN are `accepted`. `fleet/go.mod` requires
  go-mcp-lib `v0.1.0` (not `v0.2.0`). No `fleet/v0.3.0` tag exists: the only `fleet/*` tag is `fleet/v0.2.0` (K2).
- 0047's PLAN is `proposed` until its LV0 starts; 0053 (the S4 record) and its PLAN are `proposed`; 0046's MADR is
  `accepted` (re-accepted 2026-12-19).

#### Step 8: boundary check and go-sdk

In a scratch clone at `83b75e4`: `python3 scripts/fleet_boundary_check.py --root .`, exit 0, twelve `ok` lines
(`module-path` to `fleet-go-line`). `env GOWORK=off GOFLAGS=-mod=readonly go -C fleet list -deps=false -test -f
'{{.ImportPath}} {{join .Imports " "}} {{join .TestImports " "}} {{join .XTestImports " "}}' ./...`, exit 0: 25 package lines, 0
naming `github.com/modelcontextprotocol/go-sdk` (control: 9 name go-mcp-lib).

#### Step 9: versions and jsonschema-go

`go list -m` at `83b75e4`: root and fleet both resolve `github.com/Microsoft/go-winio v0.6.4`, `golang.org/x/sys v0.50.0`
(direct in `fleet/go.mod:6,8`), `golang.org/x/sync v0.25.0` (fleet: `// indirect`), `github.com/google/jsonschema-go
v0.4.3`. In the fleet module jsonschema-go is still `// indirect` (`fleet/go.mod:12`): 0044's P2 has not run, so
CS1's step 4 makes it direct (Q31). The selected version validates what the pass 9 grounding lists: scratch module
`example.com/mtcs0schema` (`<scratch>/mt-cs0/schema`, `GOWORK=off`, jsonschema-go `v0.4.3` through go-mcp-lib `v0.1.0`),
`go test -count=1 -v`, exit 0: `oneOf` over `const` tags (a and b valid, an unknown tag refused), `false` members refused,
`additionalProperties: false` refuses an extra member, an unanchored `pattern` matches inside a string and refuses a
non-match, `format: date-time` asserts nothing, and a draft-04 `$schema` is refused at `Validate` ("supported versions:
draft-07 and draft 2020-12"). Plant (`CS0_PLANT=nopattern`, the `pattern` keyword dropped): exit 1,
`FAIL unanchored pattern rejects non-match: instance "abc" valid=true, want false`. `go list -m -versions` shows
`v0.4.4` is in the module cache and 0044's P0 recorded it as published; it is not selected.

#### Step 10: `TestModuleSafety`

0044 P0's answer (a literal `go` program name is accepted; a non-literal name is refused) is reused and re-checked in a
scratch clone at `83b75e4`: `go test -count=1 -run '^TestModuleSafety$' ./internal/testsafety`, exit 0, with a scratch
`fleet/p0probe_test.go` calling `exec.Command("go", "list", "-m", "-json", "all")` and with PS's landed
`fleet/boundary_test.go:22` (`exec.Command("go", args...)`). Control, the probe's program name taken from `os.Getenv`:
exit 1, `rule B: fleet/p0probe_test.go:10: primitive "test-exec-nonliteral" is not on the allowlist`. So
`TestCSSAImportBoundaries` may run `go` by its literal name.

#### Step 11: Q29's read (Q2, Q4, Q29)

`python3 <scratch>/mt-cs0/q29.py <this PLAN>`, exit 0: seven `### Phase` headings, CS0 to CS6 in order, none naming
Recall, Socratic Thinker, MagicDev, DuckDuckGo or a history adapter. Plants, each in a scratch copy: a
`### Phase CS7: Recall adoption` heading, exit 1, `FAIL q29/q2 heading names 'recall'`; a `### Phase CS7: history adapter`
heading, exit 1, `FAIL q29/q2 heading names 'history adapter'`. `python3 scripts/check_records.py --check-all` in the
clone at `83b75e4`, exit 0.

#### Findings for the owner

1. **6 `changed` citations stop CS0** (rows 21, 45, 60, 61, 62 and 63): the grounding still describes `fleet/go.mod`
   before PS, a superseded `ErrQueue` finding, duckduckgo's old import path and `go` line, and `fleet/` without
   `internal/`. All six are PS's or duckduckgo's landed work; Y2 and Y8 anticipate the first and last. Resolution
   proposed: a record pass 10 that re-states them (annotations; no decided row changes), then CS0 pass 2 re-checks
   only these rows and the 8 moved ones.
2. **The 8 moved rows**, all but two in 0025's PLAN (about +11 lines, and +15 for the Execution record), are
   re-pointed in the same pass.
3. **No `HFSC_LLM_TRACE` producer** exists in the ten registered repositories or the four siblings: O7's search is
   met, PR11 has nothing to decide.
4. **A fact the MADR does not state:** the 2026-07-28 changelog (SEP-2575) *removes* `logging/setLevel` and sets the
   level per request through `_meta` `io.modelcontextprotocol/logLevel`; servers must not emit `notifications/message`
   for a request without it. Neither 0046 nor 0047 mentions SEP-2575. The MADR's "deprecates" claim is true (SEP-2577),
   so nothing is `changed`; whether 0047's level control meets the new per-request rule is for 0047's record.
5. **0047's LV0 is not this re-ground.** Its steps re-read 0047's own citations (16 grounding rows, K3 and Y2 lines,
   Y1's read of this MADR, LR4's state, K4's read), so it was not run here; it needs its own pass and entry.

### Phase CS1, pass 1 (2026-12-20)

Run on the owner's words of 2026-12-20, "i pushed magictools, work on HFSC P1, and CSSA CS1" and "Annotate, then CS1
re-checks first (Recommended)". Head `83b75e4`; 0044's P1 is building `fleet/hfsc/**` in the same tree, which this
pass did not touch. Scratch evidence is in `<scratch>/mt-cs1/`. Nothing staged or committed.

**Verdict: CS1's exit is not met; the pass stopped at a clean point.** Step 0 holds (14 of 14). Steps 1 to 3 are done
for the packages below, every row they own tested red then green, 54 of 54 plants caught, three hosts green. The
packages `query`, `logs`, `metric`, `runtimemetrics`, `dashboard` and `wire` (with S8's generator, the A.8 documents
and `scripts/check_catalog_schemas.py`) are not built; their rows remain for pass 2.

#### Step 0: the 14 record pass 10 citations, at `83b75e4` (duckduckgo `709b1a6`)

`python3 <scratch>/mt-cs1/step0.py 83b75e4 709b1a6`, exit 0, `rows=14 changed=0` (`<scratch>/mt-cs1/step0.out`):

| # | Citation | Result | Note |
| ---: | :--- | :--- | :--- |
| 21 | root `go.mod:6`, go-winio `v0.6.4` | held | |
| 45 | grounding "`fleet/go.mod`": three direct, go-sdk and jsonschema-go indirect, lines `1,3,5-9,11-22` | held | at `83b75e4`; the working tree since has 0044 P1's and this pass's edits |
| 60 | `fleet/internal/ipc/ipc.go`: `ErrQueue` gone; `Admission` `:23-33` | held | doc comment `:23`, `type` line `:33` |
| 61 | duckduckgo `serve.go:14-16`, magictools fleet path | held | |
| 62 | grounding "The fleet move": `fleet/internal/{ipc,frame,handshake}`, `boundary_test.go`, `doc.go`; no `cssa/` | held | |
| 63 | grounding "S4 and duckduckgo": fleet `v0.2.0`, `go 1.27.5` (`go.mod:3`) | held | |
| 53 to 55 | 0025-PLAN Phases 6, 7, 8 at `:252`, `:271`, `:293` | held | |
| 56 | 0025-PLAN Phase 9 `:312-314` | held | |
| 57 | 0025-PLAN Phases 12 and 13 `:377-397`, `:398-419` | held | |
| 58 | 0025-PLAN "Execution record" `:471-474`, still empty | held | the file ends at `:473` |
| 44 | `fleet/go.mod:7`, go-mcp-lib `v0.1.0` | held | |
| 47 | `scripts/fleet_boundary_check.py` `CASES` `:424-437`, 12 cases | held | |

Not one of the 14, reported only: the grounding row "HFSC record" (0046-MADR, about `:359`) still says 0044 is
`proposed` with no PLAN and that PS "has not started"; PS landed in `83b75e4`. Not annotated.

#### Rows done in this pass

Tested red then green, each with its plant caught: S1, S2, S4, S5, S6, S7 (the `Emit` half), S10, S12, S13, S15 (the
window half), S16, S17, S18, S19, S20 and S21 (their `Emit` halves), S22 (the `Emit` half), S23, S24 (on a scratch
pair), L2 (the sink half), L3, L4, L9, L12, R1, R2, R3, R4, R5, R6, R7, R8, R10, P1 and P4 (CS1's halves), P6, X1,
X2 (the local steps), X3, X4, X5, Y1, Y2 (X3's half) and Y3; Q30 to Q32 through them.

Remaining for pass 2: S3, S8, S11, S14, S15 (the counter half), S24 (the committed documents against the last tag),
L1, L5, L6, L10, L11, R11, R12 (the cursor half; the ring's per-instance gaps are built), R13, C1 to C4, B1 to B4;
`FuzzRecord`, `FuzzManifest` and `FuzzCatalog`; K4 at exit.

Files: `fleet/cssa/{errors,types,validate,record,catalog,engine,sink,templates}.go` and their tests
(`helpers_test.go`, `records_test.go`, `engine_test.go`, `boundary_test.go`); `fleet/cssa/redact/`;
`fleet/cssa/internal/{ring,window,state,schema,core}/`; `scripts/plants/0046-cs1.json`; `fleet/go.mod` and
`fleet/doc.go` (last).

#### Commands and results

| Check | Command | Exit | Result |
| :--- | :--- | ---: | :--- |
| Red, per package | `python3 <scratch>/mt-cs1/red.py <pkg>`: a scratch copy of `fleet/` without the package's implementation files | 1 each | `redact`, `ring`, `window`, `state`, `schema`, `cssa`: build failed, `undefined: ...` (logs under `<scratch>/mt-cs1/red/`) |
| Plants | `python3 scripts/plant.py scripts/plants/0046-cs1.json` | 0 | 54 `CAUGHT`, on the final tree |
| macOS | `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./cssa/...` | 0 | 6 packages ok |
| macOS, timer tests | `run-heavy -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestStalledSinkIsolation\|TestShutdownOrdering\|TestEngineLifecycle\|TestLogStormReservations\|TestRestartStartsEmpty)$' ./cssa` | 0 | second run; the first found deviation 3 |
| Linux, race | `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 ./cssa/...` | 0 | 6 packages ok |
| Linux | `run-on-host --need linux --no-wsl -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./cssa/...` | 0 | 6 packages ok |
| Windows, native | `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./cssa/...` | 0 | 6 packages ok; no `_windows.go` file added yet |
| Tidy (step 4) | `GOWORK=off go -C fleet mod tidy -diff` | 0 | the one CS1 change: jsonschema-go `v0.4.3` from `// indirect` to direct (Q31); the x/sync and x/text lines are 0044 P1's |
| Boundary | `python3 scripts/fleet_boundary_check.py` | 0 | 12 `ok` lines |

Every new test was first seen failing on its plant in a scratch copy; X5's plant fails at build with `import cycle not
allowed`, before the test's own check runs.

#### Deviations

1. **The go command wrote `fleet/go.mod` mid-pass.** A schema test run with `GOFLAGS=-mod=mod` moved jsonschema-go to
   the direct block. The one line was restored by hand, leaving 0044 P1's lines as they were, and the change was made
   again deliberately as the pass's last step.
2. **X3's plants moved packages.** `query`, `logs` and `wire` do not exist yet, so the go-mcp-lib, `fleet/hfsc` and
   jsonschema-go plants sit in `internal/state`, `redact` and a `redact` test file; the unnamed-module plant (Y2) is a
   `redact` test file, since a `cssa` file would stop the test binary's build.
3. **A data race, fixed.** The first `-race -count=50` run failed on both hosts: `Run` started workers
   (`WaitGroup.Add`) after a concurrent `Shutdown` had begun `Wait`. `Run` now starts the workers and makes the
   instance directory under the engine lock that `Shutdown` takes; the second run passed on both hosts.
4. **For review, beyond A.7:** exported helpers the packages to come need (`Engine.AddCollector` and `Collector`,
   `Engine.Stores(core.Key)`, `Engine.Descriptor`, `Engine.Catalog`, `DescriptorHash`, `FleetTemplates`,
   `TemplateBuckets`, `DecodeRecord`, `SeverityText`); `Options` has no exporter field until CS2. State schemas skip
   S17's construction bound, which section 5 states for event schemas; their payloads are bounded at 4 KiB at `Emit`.
   The instance directory is made at `Run` and removed at `Shutdown`; 0044 section 4's lock and dead-instance rules
   are not built here.

### Phase CS1, pass 2 (2026-12-20)

Run on the owner's rulings of 2026-12-20, "Fix pass, then the 3 units (Recommended)" and "Evict expired/tombstoned
first (Recommended)" (both quoted in the MADR's record pass 11 amendment). Head `83b75e4`, with pass 1's work and 0044
P1's uncommitted in the tree; this pass touched only `fleet/cssa/**`, `scripts/plants/0046-cs1.json` and the 0046
records, and neither `fleet/go.mod` nor `fleet/doc.go`. Scratch evidence is in `<scratch>/mt-cs1b/`; the review's
reproductions in `<scratch>/rv-cs1/`. Nothing staged or committed.

**Verdict: the review's findings are fixed and the foundation's gates are green; CS1's exit is still not met.** The
packages pass 1 left unbuilt remain for the three parallel units, which run as pass 3, a recorded deviation by the
first ruling.

#### Findings, fixes, tests and plants

Every test below was first seen failing on the pre-fix tree, in a scratch copy (`python3 <scratch>/mt-cs1b/red.py`,
logs under `<scratch>/mt-cs1b/red/`), then passing here, with two qualifications: `TestRedactPayloadStrict` calls
`redactPayload`'s new signature, so its defect was shown by its plant only; and `TestRedactionEverySink` failed on the
pre-fix tree at its pass-name precondition, so its entity and `scope.version` cases were shown by their plants.

| Finding | Fix | Test (red on the pre-fix tree) | Plants |
| :--- | :--- | :--- | :--- |
| C1, `Emit` aliases caller memory | `cloneRecord` at the top of `ingest` copies every body, attribute list, group, payload and histogram slice (`clone.go`) | `TestEmitDoesNotAliasCaller`: a blocked sink saw the caller's later Bearer token, payload and histogram change; a running sink, `WARNING: DATA RACE` and "200 of 400 records carried the caller's change" | no copy at ingest; a metric's dimensions shared; an event body shared |
| C2, `cssa/redact` a subset of `internal/redact` | `seed.go`: `internal/redact`'s engine copied whole, the replacement a function of the span so `Bounded` never lengthens; the PEM pass first; compiled on first use (row X1) | `TestInternalRedactProbes` (its probe set, the review's 8 and the other named shapes), `TestInternalRedactKeeps`, `TestInternalRedactSizeCap`, `TestInternalRedactPlantedSecrets`, `TestEveryTokenAlternativeHasAPlantedCase`: on the pre-fix tree, 20 probes kept a secret, `token: 128000` and "Basic authentication" were over-redacted, the size cap was absent | the key=value pass removed; the `sk-`/`xai-` fallback removed; the vendor token shapes removed; the size cap removed |
| C3, `core.Key` forgeable | `type Key struct{ _ struct{} }` | `TestStoresGateUnforgeable`: a virtual package beside `fleet/cssa` (`go build -overlay`, the tree unwritten) calling `Stores(struct{}{})` compiled on the pre-fix tree; now it, `struct{ _ struct{} }{}`, `AddCollector` and `Catalog` fail with `cannot use`, and a control call compiles | `Key` back to `struct{}` |
| I1, state entities and `scope.version` not redacted | `redactRecord` redacts `scope.version`, `state.entity` (bounded) and `severityText` | `TestRedactionEverySink`, extended to state (entity and payload), metric and event records and to the state store and series dimensions | entity not redacted; `scope.version` not redacted |
| I2, duplicate-name payloads stored as `null` | `strictJSON` before jsonschema-go (`internal/schema`); `redactPayload` returns its error and no output, and refuses trailing data | `TestPayloadStrictDecoding` (pre-fix: two refused records stored, `Payload:null`), `TestValidateStrictJSON` (pre-fix: 6 forms accepted), `TestRedactPayloadStrict` | strict check bypassed; partial output on a decode error |
| I3, sink writes after `Close` | the worker writes and closes its sink; at the deadline the queue is dropped and counted, the in-flight write cancelled, `Close` runs after that write returns | `TestShutdownOrdering`'s stalled-sink case (pre-fix: closed while the write was in flight, the 20 queued records not counted) | `Close` called at abandonment; the queue not counted; the worker never closing its sink |
| I4, golangci-lint 65 issues | errcheck, errorlint, goconst, gocritic, gosec, revive, unparam and unused fixed; `checkUnion`, `CheckAdditive`, `parseMember`, `parseConstraint`, `registerCatalog` and `TestCSSANoImportSideEffects` split under gocognit 50; no `nolint` | lint for three GOOS (below) | none (a lint gate, checked by its run) |
| M1, mutable templates and shared descriptors | bucket templates unexported arrays; `Descriptor`, `Catalog` and `Register` deep-copy | `TestCatalogReturnsCopies` (pre-fix: four sharing failures) | `Descriptor`, `Catalog`, `Register` without the copy |
| A.2, `DecodeRecord` lax | `RejectUnknownMembers(true)` | `TestDecodeRecordStrict` (pre-fix: unknown members accepted) | the option removed |
| P8, entity cap (new row) | `state.Store.Put(e, now)` evicts the oldest expired or tombstoned entity at the cap | `TestEntityCapEviction` (pre-fix: "entity cap reached") | no eviction; a live entity evicted; the newest evicted first |

#### API changes (the review's verdicts)

Gated by `core.Key`: `Engine.Stores`, `Engine.AddCollector(core.Key, core.Collector[Record])` and `Engine.Catalog`
(deep copy). Unexported or moved: `Collector` (to `core.Collector[R]`), `DescriptorHash`, `DropKey`, `KindOf` (to
`core.KindCode` and `core.KindName`), `Engine.Now`, `Engine.InstanceDir` and `Engine.Generation` (`core.Stores` carries
`InstanceDir` and `Generation`), `FleetTemplates` and the three bucket slices. Kept and recorded in A.7 by the MADR's
record pass 11: `Descriptor` (deep copy), `SeverityText`, the `Level*Number` and `Max*`/`IJSONMax` constants,
`Engine.Source`, `Engine.Root`, `Health`'s extra counters, `Num`/`IntNum`/`DoubleNum`; and, beyond the review's list,
`Value`'s accessors, `Attributes`, `Record.Encode`, `DecodeRecord`, `TemplateBuckets` (a copy) and `redact.Policy`'s
methods.

#### Commands and results

| Check | Command | Exit | Result |
| :--- | :--- | ---: | :--- |
| Red, pre-fix | `python3 <scratch>/mt-cs1b/red.py <repo>` | 1 per run | 4 runs, every new test FAIL as listed above |
| Plants | `run-heavy -- python3 scripts/plant.py scripts/plants/0046-cs1.json --scratch <scratch>/mt-cs1b/plant-scratch` | 0 | `76/76 plants caught` (54 of pass 1, 6 re-pointed to moved anchors, 22 new), on the final tree; the first run caught 73 (deviation 4) |
| macOS | `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./cssa/...` | 0 | 6 packages ok |
| macOS, timer tests | `run-heavy -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestStalledSinkIsolation\|TestShutdownOrdering\|TestEngineLifecycle\|TestLogStormReservations\|TestRestartStartsEmpty\|TestEmitDoesNotAliasCaller)$' ./cssa` | 0 | ok, 115 s (second run, after deviation 4's test change) |
| Linux, race | `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./cssa/...` | 0 | 6 packages ok |
| Linux, timer tests | `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '<the six above>' ./cssa` | 0 | ok, 137 s (second run, after deviation 4's test change) |
| Windows, native | `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./cssa/...` | 0 | 6 packages ok |
| Lint | `GOWORK=off GOOS=<darwin\|linux\|windows> golangci-lint run -c ../.golangci.yml ./cssa/...` in `fleet/` | 0 each | `0 issues.` for each GOOS (65 at the review) |
| Boundary | `python3 scripts/fleet_boundary_check.py` | 0 | 12 `ok` lines |

#### Deviations

1. *2026-12-20.* **The instance directory without its lock and janitor.** `Run` makes `instances/<InstanceID>` and
   `Shutdown` removes it, but the MADR's section 9 gives it "the same instance, lock, `VERSION`, and dead-instance rules
   as 0044 section 4", and that lock and janitor are not built in CS1. The owning phase is CS2: the directory first
   holds something another process reaches there, the exporter's endpoint `instances/<id>/run/cssa.sock` (section 6),
   and CS2 builds on the shared primitives, whose instance lock and janitor 0044's P1 builds for HFSC. Until then a
   crashed engine leaves its directory behind; nothing in CS1 reads it.
2. *2026-12-20.* **X5's plant is caught by the compiler.** The plant (a scratch file in `cssa/internal/ring`
   importing `cssa`) fails the build with `import cycle not allowed`, before `TestCSSANoImportCycle`'s own check
   runs; the case's expected line names both. The test's source view catches a cycle `go list` would report only as
   an error, but no plant reaches it while the compiler refuses the cycle first.
3. *2026-12-20.* **The auth pass follows `internal/redact`.** Pass 1's policy kept the label and the scheme word
   (`Authorization: Bearer`) and lost the credential; the copied engine keeps the label and replaces scheme and
   credential, as `internal/redact` does, because a kept scheme word is then taken by the key=value pass as the
   Authorization value. `PlantedSecrets`' keep string for the auth pass is the label, `Authorization:`, and a space.
4. *2026-12-20.* **Three plants not caught on the first run (73 of 76).** Two targeted copies the redaction path
   already makes (a log group, and an event payload, which `redactPayload` re-encodes), so their defects were not
   observable; they were replaced by a metric's dimensions shared with the caller (redacted in place) and an event body
   shared with the caller, and `TestEmitDoesNotAliasCaller` gained a metric record. The third, `Close` at abandonment,
   crashed the test sink on a second `Close` instead of failing an assertion; the stall sink's `Close` is now
   idempotent and counted, and the case asserts one call. The second run caught 76 of 76; the suites, the timer runs
   and the lint were run again on the final tree.

The next pass of this phase, the three parallel units, is its third: a deviation the owner ruled in advance ("Then
the 3 parallel units, run as a recorded deviation (pass 3)").

### Phase CS1, pass 3, step A (2026-12-20)

The foundation fixes the pass 2 delta review found, landed before the three parallel units; part of pass 3 (owner
rulings: "Fix pass, then the 3 units (Recommended)"; "Review foundation, then 3 parallel units (Recommended)"). Gates
ran on this macOS machine only (the 2026-12-20 note under "Hosts and heavy runs").

#### Findings and changes

| Finding | What the review found | Change | Test and plants |
| :--- | :--- | :--- | :--- |
| C3, blocker | `type Key struct{ _ struct{} }` blocked composite literals only. `func call[K, R any](f func(K) R) R { var k K; return f(k) }` then `call(e.Stores)` and `call(e.Catalog)` compiled from outside `fleet/cssa`; `AddCollector` likewise through `any(c).(C)`. The claims at `core.go:4-10`, `boundary_test.go:319` and MADR A.7 (row `Stores`) were false | `core.Key` is `struct{ p *byte }`; a package-level `tok`; `core.Mint()` returns the valid Key and `(Key).Valid()` checks it. `Stores` returns nil, `Catalog` the zero `Catalog`, `AddCollector` nothing and nil, for an invalid Key. Every `core.Key{}` in the tests is `core.Mint()`. The three claims are corrected; MADR A.7 by record pass 12 (struck text kept) | `TestStoresGateUnforgeable` gains four run cases (an open-method control, and generic zero-value forgers of `Stores`, `Catalog` and `AddCollector`, each a `package main` built outside `fleet/cssa` with `go run -overlay`). Plants: `Valid` always true; each of the three guards removed |
| I1 gap | `severityText` redaction (`record.go:80`) had no test and no plant | `secretRecords` sets `SeverityText` to a secret that fits `MaxSeverityText` (the 16-byte `key=Zq8vLm2nPx4w`) | plant: the `redactBounded(&l.SeverityText ...)` line removed |
| P8, minor | the lower-key tie-break had no plant, and with map iteration a reversed rule failed only by chance | 64 rounds of 16 tied entries; the eviction must be `k00` and `k01` must stay | plants: `<` reversed to `>`; the tie-break removed |

#### Red, then green

Before the fix, with the new run cases in place and the code unchanged
(`<scratch>/mt-cs1c/stepA/red-forger.log`, exit 1):

```text
FAIL run: Stores by a generic zero-value forger: got "forged\n" (err <nil>), want "refused\n"
FAIL run: Catalog by a generic zero-value forger: got "forged\n" (err <nil>), want "refused\n"
FAIL run: AddCollector by a generic zero-value forger: got "forged\n" (err <nil>), want "refused\n"
--- FAIL: TestStoresGateUnforgeable
```

The control case passed. After the fix the test passes (`green-forger.log`, exit 0).

#### The Key API as built (for the three units)

`internal/core`: `type Key struct{ p *byte }`, `func Mint() Key`, `func (Key) Valid() bool`. In-package code calls
`core.Mint()` wherever it needs a Key; a package outside `fleet/cssa` cannot import `internal/core`. The exported
`cssa` API is unchanged: `(*Engine).Stores(core.Key)`, `(*Engine).AddCollector(core.Key, core.Collector[Record])` and
`(*Engine).Catalog(core.Key)`, which now refuse an invalid Key.

#### Commands and results

| Check | Command (in `fleet/`, `GOWORK=off`) | Exit | Result |
| :--- | :--- | ---: | :--- |
| gofmt | `gofmt -l cssa` | 0 | no output |
| vet | `go vet ./cssa/...` | 0 | clean |
| Lint | `golangci-lint run --config ../.golangci.yml ./cssa/...` | 0 | `0 issues.` |
| Race | `run-heavy -- env GOWORK=off go test -race ./cssa/...` | 0 | 6 packages ok |
| Plants | `run-heavy -- python3 scripts/plant.py scripts/plants/0046-cs1.json --repo .` | 0 | `82/82 plants caught`: the 76 of pass 2 (the C3 plant re-pointed to `Valid`, its old anchor gone) and 6 new |

New plant lines, all `CAUGHT`: `C3 core.Key.Valid accepts a zero Key (generic forger)`, `C3 Stores serves a zero Key`,
`C3 Catalog serves a zero Key`, `C3 AddCollector accepts a zero Key` (each `--- FAIL: TestStoresGateUnforgeable`),
`I1 log severityText not redacted` (`--- FAIL: TestRedactionEverySink`), `P8 equal times: the higher key evicted first`
and `P8 equal times: no tie-break` (each `--- FAIL: TestEntityCapEviction`).

The pass 2 table's C3 row ("`Key` back to `struct{}`") and its rollback text are history and stand as written; this
entry supersedes them.

### Phase CS1, pass 3, units and integration (2026-12-20)

The rest of pass 3 after step A: three parallel units, each a fresh agent, then one integration (owner rulings "Fix
pass, then the 3 units (Recommended)" and "Review foundation, then 3 parallel units (Recommended)"). Unit A built
`metric`, `runtimemetrics` and `query`; unit B `logs` and `dashboard`; unit C `wire`, `wire/schema/1/` and
`scripts/check_catalog_schemas.py` with its test. The integration merged their plants, applied the owner's rulings
below and the coordinator's choices, built `FuzzRecord` and `FuzzCatalog`, and wrote these records. Gates ran on this
macOS machine, except where a host is named: on the owner's word mid-integration ("move those waiting runs to
&lt;linux-host&gt; or &lt;windows-laptop&gt;"), the queued race, repeat-race and plant runs ran on the Linux machine and the two fuzz runs on the
Windows laptop. Scratch evidence is under `<scratch>/mt-cs1c/{unitA,unitB,unitC,integ}/`. HFSC P2's files in the
same tree were not touched; nothing was staged or committed.

**Verdict: CS1's rows are built and their gates green, with the exceptions in "CS1 exit check" below.** S11's test
moved to CS2 by ruling; C3's Windows leg and one Windows-only plant wait for the pre-push host run.

#### Owner rulings, 2026-12-20 (quoted), and how they were applied

- "Code follows appendix (Recommended)": `omitempty` dropped from the eight members Appendix A.2 and A.3 list as
  required: `Scope.Version`, `ErrorInfo.Type`, `ErrorInfo.Message`, `LogBody.SeverityText`,
  `HistogramPoint.Exemplars`, `Descriptor.Description`, `Descriptor.Dimensions`, `Descriptor.Owner`
  (`fleet/cssa/types.go`). The schemas were regenerated (`go test ./cssa/wire -run TestSchemasMatchAppendixA
  -update`, twice); the bundle hash went from `ed9d73f7…` to `778c0f52…`, and, after the stored-record choice below,
  to `8ac6844b3b23f00985e7ea82182ec63b5e46447382edcbe5a8e4b82e1322ddb9`. The L3 truncation tests (`encodedLen`
  encodes the record, so it counts the new members) and every test that encodes records passed unchanged.
- "Move S11's test to CS2 (Recommended)": the map's S11 line carries the dated move; no code.
- "ObserveUnavailable, gauges only (Recommended)" (the section 10 review; it replaced the earlier "review first"
  hold): new MADR row C5 (record pass 13). `metric.Observer` gained `ObserveUnavailable(reason, attrs...)`, gauges
  only, reasons `unsupported_os` and `not_ready`, anything else dropped and counted `invalid`. `runtimemetrics` was
  rewritten as one meter of scope `cssa.runtime` with one observable instrument per template; the host CPU state
  lives in its callback's closure, `core.Mint` and `AddCollector` are gone from it, and the platform files are
  unchanged. A second `Register` on one engine is `ErrConflict` (from `metric`'s one-observable-per-descriptor rule).

#### Coordinator choices (no decided row changes)

1. **The dashboard validator gets the fleet templates** (unit B's gap, option 2). `checkManifests`
   (`fleet/cssa/catalog.go`) adds copies of the engine's templates to the catalog it hands the validator; the
   dashboard package's throwaway engine is gone and `lookup` reads only the catalog it is given. Test
   `TestValidatorSeesFleetTemplates` (cssa), red first: "FAIL template rpc.server.requests: handed false", 4 lines
   (`integ/red-templates.log`). The dashboard tests' `fixture()` is now what `Register` hands the validator, read
   from the engine through a recording validator; `source()` is the source's own catalog.
2. **The dashboard DTO's derived-series shape wins** (unit A's D3): `query` reads a definition only from a
   manifest's top-level `derived` list, which A.6 names; a panel names one by ID. `TestDerivedSeriesDefinitions`
   gained an inline-definition case, red first: "FAIL an object in a panel's query read as a definition: <nil>, want
   code 3005" (`integ/red-derived.log`); its second manifest now defines `errors` in a top-level list.
3. **One stored-record type.** `query.StoredRecord` is `= wire.StoredRecord` (`query` imports `wire`; `wire` does not
   import `query`). `wire.StoredRecord` now embeds `cssa.Record` inline (as `query`'s did, so promoted fields still
   work) and its `ChildGeneration` is a `uint64`, as the ring stores it; unit C's appendix row for `childGeneration`
   moved from string to A.1's integer. A.2 leaves the member's type open; this choice is pending the owner's word.
   Test `TestStoredRecordIsWireType`, red first (`integ/red-stored.log`).
4. **`FuzzRecord`** (`fleet/cssa/fuzz_test.go`) and **`FuzzCatalog`**
   (`fleet/cssa/internal/schema/fuzz_test.go`). `FuzzRecord`: `DecodeRecord` never panics, accepts only strict JSON
   whose top-level members are A.2's, and an accepted record's encoding is a fixed point after one round.
   `FuzzCatalog`: `Parse` never panics and refuses with an `*Error` with a reason; an accepted document is within
   S17's bound, re-parses from its kept bytes to the same bound, and its first 64 generated vectors are judged as
   built.
5. **Package docs** for `metric`, `runtimemetrics`, `query`, `logs` and `dashboard` are each package's `doc.go`,
   opening with unit C's proposed text; the details of the old package comments follow it, and the old comments
   were removed from `meter.go`, `query.go`, `dashboard.go`, `logs.go` and `runtimemetrics.go`.
6. **Unit A's D4** (section 9's 15 s cache for expensive collectors) is follow-up 5, not built.

#### Rows to tests

| Row | Package | Test | Built by |
| :--- | :--- | :--- | :--- |
| S3, S14, S15 (counter half) | metric | `TestNumericPolicy`, `TestBucketUpperBoundInclusive`, `TestResetAtBoundAndUnknownStart` | A |
| C1 | query | `TestReadsAreSideEffectFree` | A |
| C2, C4 | metric | `TestCollectorFailureReported`; `TestObservableInstrumentsOnSampler`, `TestNegativeAddIgnored` | A |
| C3 | runtimemetrics | `TestRuntimeSamplerUnsupportedOS` (this Mac; Linux natively in the integration's race run; Windows at the pre-push run) | A |
| C5 | metric, runtimemetrics | `TestObserveUnavailable`, `TestRegisterTwiceConflicts` | integration |
| R11, R12 (cursor half), R13 | query | `TestCursorErrorCodes`, `TestCursorAcrossInstanceBoundary`, `TestReadQueryShape` | A |
| B4 | query, dashboard | `TestDerivedSeriesOnce`, `TestDerivedSeriesDefinitions`; `TestManifestDerivedDefinedOnce` | A, B |
| L1 | logs | `TestHandlerSlogtest` (AddSource off and on), `TestReservedFields` | B |
| L5, L6, L10, L11 | dashboard, logs | `TestPresentationEscaping`; `TestLogVolumeCounter`; `TestSlogKindConversion`; `TestSeverityMapping` | B |
| B1, B2, B3 | dashboard | `TestManifestValidation` (81 refusals at exact paths), `TestValidatorThroughEngine`; `TestManifestScope`; `TestUnsupportedPanel` | B |
| S8 | wire, scripts | `TestSchemasMatchAppendixA` (appendix, generated, hash, rfc8785, catalog, document-members); `scripts/check_catalog_schemas.py` and its 14-case test | C |
| X1, X3 over the new packages | cssa | `TestCSSANoImportSideEffects`, `TestCSSAImportBoundaries` | A, B, C |
| Fuzz | cssa, internal/schema, dashboard | `FuzzRecord`, `FuzzCatalog`; `FuzzManifest` | integration; B |

Extra tests without a row, each seen failing on a plant: unit A's `TestTemplateCatalogDocumented`,
`TestInstrumentsRequireTheirDescriptor`, `TestObservableCounterCumulative`, `TestSyncGaugeAndAttributes`,
`TestSeriesTransforms`, `TestSnapshotContents`; unit C's `TestCodeNames`, `TestCanonicalRefusesInvalidJSON`; the
integration's `TestValidatorSeesFleetTemplates`, `TestStoredRecordIsWireType`.

#### Red evidence

Each unit wrote its tests before its package and saw the build fail: unit A `no non-test Go files` and `undefined:
Register` (`unitA/red-build.log`); unit B `no non-test Go files` (`unitB/red/`); unit C `undefined: HelloParams` and
`check_catalog_schemas.py is missing` (`unitC/red/`). The integration's new tests failed before their code:
`integ/red-templates.log`, `red-derived.log`, `red-stored.log`, `red-observe.log` (`o.ObserveUnavailable undefined`)
and `red-register.log` ("second Register = &{…}, <nil>; want nil and ErrConflict"). Every test was then seen
failing on its plant in a scratch copy.

#### Commands and results

Units (each on this Mac, in `fleet/`, `GOWORK=off`):

| Unit | gofmt, vet, lint (darwin, linux, windows) | Race | Repeat race (`GOMAXPROCS=2 -count=50`) | Plants | Fuzz |
| :--- | :--- | :--- | :--- | :--- | :--- |
| A | 0 each; `0 issues.` each (11 fixed on the first run) | 0, 3 ok | 0 (sampler tests) | 35/35, 2 goos skipped; extra tests 8/8 (second run: a first-run plant did not compile) | none |
| B | 0 each; `0 issues.` each | 0, 2 ok | 0 (logs; dashboard) | 62/62 (second run: seven plants did not compile, one B2 plant not caught until the test asserted the reason) | `FuzzManifest` 10 m, 87,994,644 execs, exit 0 |
| C | 0; `0 issues.` | 1 (the 8-member finding the first ruling resolved) | none | 19/19 | none |

Integration (`fleet/`, `GOWORK=off`):

| Check | Host | Command | Exit | Result |
| :--- | :--- | :--- | ---: | :--- |
| gofmt | this Mac | `gofmt -l cssa` | 0 | no output |
| vet | this Mac | `go vet ./cssa/...` for GOOS darwin, linux, windows | 0 each | clean |
| Lint | this Mac | `golangci-lint run --config ../.golangci.yml ./cssa/...` for GOOS darwin, linux, windows | 0 each | `0 issues.` each; the first darwin run found one (errcheck on `_ = r.Unregister()`), fixed |
| Tests | this Mac | `go test -count=1 ./cssa/...` | 0 | 12 packages ok |
| Race | the Linux machine | `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./cssa/...` | 0 | 12 packages ok (C3's Linux leg ran natively here) |
| Repeat race | the Linux machine | `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestObservableInstrumentsOnSampler\|TestObserveUnavailable\|TestCollectorFailureReported\|TestReadsAreSideEffectFree\|TestRuntimeSamplerUnsupportedOS\|TestRegisterTwiceConflicts\|TestValidatorThroughEngine)$' ./cssa/metric ./cssa/query ./cssa/runtimemetrics ./cssa/dashboard` | 0 | 4 packages ok |
| Plants | the Linux machine | `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0046-cs1.json --repo .` | 1 | `214/215 plants caught, 4 skipped (goos)`; deviation 1 |
| Plants, rerun | this Mac | `python3 scripts/plant.py <the one case>` and `<the four goos cases>` | 0, 0 | `1/1`; `3/3 plants caught, 1 skipped (goos)` |
| FuzzRecord | the Windows laptop | `run-on-host --need windows -- env GOWORK=off go -C fleet test -run '^$' -fuzz '^FuzzRecord$' -fuzztime 10m ./cssa` | 0 | `PASS` after 10m0s, 77,112,140 execs, 783 corpus entries, no failure |
| FuzzCatalog | the Windows laptop | `run-on-host --need windows -- env GOWORK=off go -C fleet test -run '^$' -fuzz '^FuzzCatalog$' -fuzztime 10m ./cssa/internal/schema` | 0 | `PASS` after 10m0s, 101,292,394 execs, 739 corpus entries, no failure |
| Catalog read and its test | this Mac | `python3` (3.14) and `/usr/bin/python3` (3.9.6): `scripts/check_catalog_schemas.py`, `scripts/check_catalog_schemas_test.py` | 0 each | 11 `ok`; 14 `ok` each |
| Tidy | this Mac | `GOWORK=off go -C fleet mod tidy -diff` | 0 | no change |
| Boundary | this Mac | `python3 scripts/fleet_boundary_check.py` | 0 | 12 `ok` |
| Records | this Mac | `python3 scripts/check_records.py --check-all`; `make markdownlint` | 0, 0 | clean; `0 issues` |

**Plants.** `scripts/plants/0046-cs1.json` holds 219 cases: step A's 82, less the three X3 cases that named
packages not yet built (46 to 48), plus their six re-pointed replacements (unit A's `query` go-mcp-lib case, unit B's
four `logs` and `dashboard` cases, unit C's `wire` jsonschema-go case), unit A's other 36 and 8 extra-test cases,
unit B's other 58, unit C's other 18, and 14 of the integration's own. The union of the Linux run and the Mac
reruns catches 218 of 219; the one not run is `C3 Windows process.memory.resident reported as 0` (goos windows),
for the pre-push Windows run.

The integration's plant lines, all `CAUGHT`: the fleet templates not handed to the manifest validator (two tests);
the validator handed the engine's templates, not copies; `query` reading a panel's inline definition;
`query.StoredRecord` a type of its own; `omitempty` kept on `severityText`, on the descriptor's `owner` and on
`exemplars` (each `--- FAIL: TestSchemasMatchAppendixA/appendix/…`); the four C5 plants (`ObserveUnavailable` on a
sum, a reason outside the two, an unavailable observation recorded as a value, a second `Register` accepted);
`FuzzRecord`'s seed with an unknown member; `FuzzCatalog`'s seed over S17's bound.

#### Deviations

1. *2026-12-20.* **One plant not caught on the first run (214 of 215).** `FuzzCatalog`'s S17 seed used `maxLength`
   4000, above the dialect's 1,024, so `Parse` refused it for that reason even with the bound check planted away.
   The seed is now four strings at 1,024 (over 16 KiB at six bytes a character); the case was run again on this Mac
   and caught. The Windows fuzz run had copied the tree before this seed change; the property is unchanged.
2. *2026-12-20.* **Unit A's C3 plant re-pointed.** `C3 an unsupported figure reported with reason
   collector_error` anchored on the record collector's `return reasonUnsupported`, gone in the rewrite; it now
   disables the `errUnsupported` case of `unavailable`, so the figure fails and the engine reports `collector_error`.
   Caught on this Mac.
3. *2026-12-20.* **Hosts.** The owner moved the queued heavy runs off this Mac mid-integration; the race, repeat-race
   and plant runs ran on the Linux machine and the fuzz runs on the Windows laptop. The repeat race on this Mac for the
   rebuilt sampler (C5) was not run; the Linux run is the repeat-race rule's other half.
4. *2026-12-20.* **Process slips.** Unit A issued its three lint runs as one shell `for` loop; the integration listed
   the packages' exported names with one shell `for` loop. Neither wrote the tree.

#### Pending the owner (proposed by the units; not written into the MADR)

Section 4: the drop reasons `counter_reset`, `invalid`, `cardinality` and `Gauge.Record`'s `cssa.Num` (unit A).
`metric`'s one aggregate per descriptor per engine, the cursor encoding, the resume cursor after 3013 and 3014, the
snapshot, series and derived-series read rules, `limit` 0 as 3005 (unit A, choices 1 to 13). `logs`' scope argument,
severity text, non-finite and time conversions, `AddSource` placement and the volume counter (unit B, choices 1 to
5); A.6's manifest grammar members and bounds, B3's accepted unknown view, one `Escape` for both media (unit B,
choices 6 to 10). Section 6's note on where `cssa`'s DTO bounds live, the bounds A.4 does not state, the conditional
rules left to runtime, the hash file's place and the catalog documents' `$id` (unit C). The integration's
`ChildGeneration` integer type (choice 3).

#### CS1 exit check

Every CS1 row of the map, with its test (`integ/exit-check.log`, from `<scratch>/mt-cs1c/integ/tools/exit_check.py`):
S1 to S8, S10, S12 to S23, L1 to L6, L9 to L12, R1 to R8, R10 to R13, C1 to C5, B1 to B4, P1, P4, P6, P8, X1 to X5,
Y1 and Y2 each name a test present in the tree and green above; Y3 is `fleet_boundary_check.py`'s
`no-direct-go-sdk` case (12 `ok`); Q30 to Q32 are carried by S13, S22, S23 and S24. Exceptions:

- **S11:** moved to CS2 by the owner's ruling; `TestCrossSourceMergeNeedsSameHash` is not built.
- **S24:** its scratch-pair half is `TestCatalogSchemasAdditive` (pass 1); its committed half,
  `TestCatalogSchemasAdditiveSinceLastTag`, is follow-up 6, vacuous until a CSSA tag holds a document.
- **L2:** `TestIngressReRedaction` is CS2's ingress case.
- **C3:** its Linux leg ran natively in the integration's race run on the Linux machine; its Windows leg and the
  Windows-only plant run in the coordinator's pre-push host run (K4: `runtimemetrics` has a `_windows.go` file).
- **K4:** at exit, with the pre-push Windows run.

### Phase CS1, pass 4 (2026-12-21)

The CS1 code review's fix pass, with the second CS1 review's in-row findings and the owner's rulings on its held
items folded in mid-pass (MADR record pass 14). Head `12cb783`, with CS1 passes 1 to 3 uncommitted in the tree. This
pass touched `fleet/cssa/**`, `scripts/plants/0046-cs1.json` and the 0046 records. Scratch evidence is in
`<scratch>/mt-cs1d/`. Nothing was staged or committed.

**Verdict: every finding is fixed, tested red then green, and planted; CS1's exit is not met.** `FuzzCatalog` failed
in its 10-minute run on a defect that predates this pass (deviation 7). It is with the owner, as is the
dimension-allowlist case; both are listed under "Pending the owner" below.

#### Owner rulings, 2026-12-21 (quoted), and how they were applied

- "Blockers, seq, real bugs (Recommended)": the review's items 1 to 7 in one pass. Rows L2, S4 and S8 are amended,
  and rows R14 and X6 are new.
- "Key by (schemaId, entity) (Recommended)": new row S25. `internal/state` keys entities by `(schemaId, entity)`, and
  `Get` takes the schema.
- "Second reviewer now, in parallel (Recommended)": the second review's in-row findings are folded in. Row S23 gains
  `items.enum`, row L5 gains the zero-width, format and tag characters, new row X7 covers the volume counters, and
  X5's plant is redesigned.
- "Section 4: typed Scope (Recommended)": new row L22. `logs.NewHandler` and `NewLogger` take `(e, cssa.Scope,
  HandlerOptions)`, and A.7 is amended.
- "Refuse undeclared dims (Recommended)": new row B5.
- "Refuse non-monotonic (Recommended)": new row B6.
- "Follow-up, not now (Recommended)": row S23's pairwise live rule is unchanged. The row gets a dated note, and this
  PLAN gains follow-up 9.
- "Keep it, list it in A.7 (Recommended)": `redact.Default` is listed in A.7, with no code change.

#### Findings, fixes, tests and plants

| Finding | Fix | Test, red line before the fix | Plants (all `CAUGHT`) |
| :--- | :--- | :--- | :--- |
| 1, blocker: redaction lengthened capped members (`record.go`) | every member A.1 or A.2 caps takes `redactBounded`; the log body, a log's attributes and `error.message`, which `boundLog` bounds afterwards, keep the marker | `TestRedactionKeepsCaps`: "FAIL ring, span record: span.statusMessage is 262 bytes after redaction, over its cap of 256" (36 lines, every capped member in ring and sink) | 8, one per member reverted to `redactString` |
| 2, blocker: `reKV` ended a secret word's unquoted value at `&`, `;`, `\` (`seed.go`) | `reKV` has two alternatives: a secret word's value ends where `fleet/diagnostics.Redact`'s does; a generic `..._key` keeps `internal/redact`'s class; `redact.go`'s package comment corrected | `TestDiagnosticsParity`: "FAIL \"password=abc&def12345\": fleet/diagnostics removes \"abc&def12345\" (assignment pass), this policy keeps it" | the old class restored for secret words |
| 3: the stored record could not omit `seq` (`types.go:360`) | `wire.StoredRecord.Seq *uint64` (`omitempty`) shadows the embedded `seq`; `query` sets it from the ring header; the generator applies the shallower-field rule; `StoredRecord.json` regenerated, bundle hash `8ac6844b…` → `efa228c0ed182d6da84683603b3ccbe35f4c86efc7472585e8c99e8c847feafe` | `TestStoredRecordOptionalMembers`: "FAIL a stored stderr line re-encodes with seq 0", "FAIL StoredRecord.json requires seq" | `seq` required again |
| 4: `childGeneration` (`wire/dto.go:185`) | `*uint64` (`omitzero`), set on a captured stderr line only (deviation 5) | same test: "FAIL a producer's stored record carries childGeneration" | a plain integer again |
| 5: a refused ring append consumed a `seq` (`engine.go:638`) | `ring.Fits` before any store, counted; `seq` advances only after a successful `Append` | `TestRingRefusalTakesNoSeq`: "FAIL log ring seqs [1 2], want [0 1]", "FAIL the sink was handed the refused record (seq 0)" | the refusal ignored (both checks); the record handed to the sinks |
| 6: duplicate schemas in one call; re-registration appended (`catalog.go:203-218`) | `prepareCatalog` resolves duplicates within a call; `checkCatalog` makes an identical descriptor, schema or manifest a no-op | `TestCatalogDuplicates`: "FAIL one ID, two documents, one call: err = <nil>, want cssa: conflict with code 3004" | the second document stored over the first; re-registration appended |
| 7: validator called under the catalog lock (`catalog.go:273`) | check under the lock, copy, validate unlocked, re-check and store under the lock | `TestValidatorMayCallEngine`: "FAIL Register did not return within 10 s: a validator that calls the engine deadlocked (row X6)" | the validator under the lock |
| S25 ruling | `state.key{schemaID, entity}`; list and P8 tie-break by schema, then entity; `Get(schemaID, entity, now)` | `TestStateKeyedBySchemaAndEntity`: "FAIL provider.availability's entity \"shared\", revision 1: … revision not greater than the stored one"; `TestStoreKeysBySchema`: "FAIL after the tie-break: [peer.connection/new a.schema/z], want a.schema/z evicted" | keyed by entity alone (two tests); the tie-break by entity alone |
| Second review 1: `items.enum` not redaction-checked (`schema.go:327-331`) | checked at `.../items/enum/<i>` | `TestCatalogUnionRules`: "FAIL redaction-safe: an items.enum value the policy rewrites: accepted" | `items.enum` not checked |
| Second review 3: a handler after `Shutdown` pinned the engine (`volume.go`) | counters in the engine's `core.Stores.Attached`; no package map; `AddCollector` after `Shutdown` returns nil | `TestHandlerAfterShutdownDoesNotPin`, on a scratch copy with the old signatures: "FAIL a handler made after Shutdown keeps the closed engine reachable (row X7)"; its `AddCollector` assertion red by its plant only | a package map pinning the engine; the `AddCollector` guard removed |
| Second review 4: zero-width, format and tag characters (`escape.go`) | escaped, `\uNNNN` and, above U+FFFF, `\UNNNNNNNN` | `TestPresentationEscaping`: 4 lines, e.g. "FAIL byte order mark: Escape(\"a\\ufeffb\") = \"a\\ufeffb\"" | U+200B passed through |
| Second review 5: X5's plant vacuous | `cssa/internal/ring/plant_windows.go` run on Linux and macOS; the case accepts only `--- FAIL: TestCSSANoImportCycle` | (plant) | `CAUGHT … --- FAIL: TestCSSANoImportCycle` |
| L22 ruling | `NewHandler(e, cssa.Scope, HandlerOptions)`; records carry the scope; the 12 test callers updated | `TestHandlerScopeVersion`: build red, "cannot use cssa.Scope{…} (value of struct type cssa.Scope) as string value in argument to logs.NewHandler" | the scope's version dropped |
| B5 ruling | `groupBy` refuses a dimension that declares no values | `TestManifestValidation`: "FAIL groupBy a dimension with no declared values: accepted" (2 lines) | the check removed |
| B6 ruling | `rate`/`increase` and a derived series only over a monotonic sum | `TestManifestValidation`: 4 lines, e.g. "FAIL rate on a non-monotonic sum: accepted" | each of the two checks removed |

Test inputs changed by the rulings, not loosened: the dashboard fixture's `svc.requests` declares its `tool` values,
and `svc.three` and `svc.updown` are added. Three accepted cases group by declared dimensions only (B5). The state
store's nine `Get` callers name the schema (S25). The `logs` tests take the typed scope (L22). The query test's
boundary case reads `*rec.Seq` and fails if it is absent.

#### Commands and results

| Check | Host | Command (in `fleet/`, `GOWORK=off`) | Exit | Result |
| :--- | :--- | :--- | ---: | :--- |
| gofmt | this Mac | `gofmt -l cssa` | 0 | no output |
| vet | this Mac | `GOOS=<darwin\|linux\|windows> go vet ./cssa/...` | 0 each | clean |
| Lint | this Mac | `GOOS=<darwin\|linux\|windows> golangci-lint run --config ../.golangci.yml ./cssa/...` | 0 each | `0 issues.` each; after deviation 4, `./cssa/dashboard/...` again for each GOOS, `0 issues.` |
| Tests | this Mac | `go test -count=1 ./cssa/...` | 0 | 12 packages ok |
| Race | the Linux machine | `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./cssa/...` | 0 | 12 packages ok |
| Repeat race | the Linux machine | `run-on-host --need linux --no-wsl --race -- env … GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestValidatorMayCallEngine\|TestRingRefusalTakesNoSeq\|TestCatalogDuplicates)$' ./cssa` | 0 | ok |
| Plants, full | the Linux machine | `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0046-cs1.json --repo .` | 1 | `237/242 plants caught, 4 skipped (goos)`; deviation 3 |
| Plants, rerun | this Mac | `run-heavy -- python3 scripts/plant.py <the 7 re-pointed cases>`, then `<the 4 B1 and B6 cases>` after deviation 4 | 0, 0 | `7/7`; `4/4` |
| Plants, darwin | this Mac | `run-heavy -- python3 scripts/plant.py <the 3 darwin-only C3 cases>` | 0 | `3/3` |
| FuzzManifest | a Windows laptop | `run-on-host --need any --no-wsl -- … go -C fleet test -run '^$' -fuzz '^FuzzManifest$' -fuzztime 10m ./cssa/dashboard` | 0 | `PASS` after 10m0s, 28,499,460 execs, 564 corpus entries |
| FuzzCatalog | the other Windows laptop | the same, `'^FuzzCatalog$'`, `./cssa/internal/schema` | 1 | failed at 4m41s; deviation 7 |
| Anchors | this Mac | `python3 <scratch>/mt-cs1d/tools/check_anchors.py <repo>` | 0 | `246 cases, 0 problems` |

**Plants.** The file holds 246 cases: pass 3's 219, the three re-pointed by this pass (P8's two tie-break cases and
L6's, whose anchors moved), S4's and S12's (the conflict lines read `return nil, conflict(`), L9's, X5's redesign, and
27 new. All 27 new cases were `CAUGHT` on the Linux machine. The union of the runs catches 245 of 246. The one not
run is `C3 Windows process.memory.resident reported as 0` (goos windows), as at pass 3, for the pre-push Windows run.

#### Deviations

1. *2026-12-21.* **A fourth build pass on CS1**, owner-ruled: "Blockers, seq, real bugs (Recommended)".
2. *2026-12-21.* **Scope added mid-pass by owner rulings.** The coordinator relayed the second review's in-row
   findings and the owner's five later rulings (L22, B5, B6, the live-rule follow-up, `redact.Default`). Each was
   recorded in the MADR's record pass 14 and in this PLAN's map before its code.
3. *2026-12-21.* **Five plants were not caught on the first full run (237 of 242).**
   - S4, S12 and L9 failed to build: their replacements named `registerCatalog`'s old locals and `redactAttrs`'s
     old signature. They were re-pointed to `checkCatalog` and to the new signature.
   - The two B1 cases (`rate` on a gauge, a derived series over a gauge) were masked. B6's first form refused any
     non-monotonic descriptor, gauges included, so it refused what the B1 plants let through. B6 now applies to sums
     only, as its row says.
   - The seven re-pointed or affected cases were run again and caught.
4. *2026-12-21.* **goconst after narrowing B6.** The literal `"sum"` reached three uses in `parse.go`, so it became
   the constant `instrumentSum`. B6's two plants were re-pointed, and the B1 and B6 cases were run again (`4/4`).
   The race and fuzz runs had copied the tree before deviations 3 and 4. Those touched `dashboard/parse.go` alone,
   whose tests and lint were run again on this Mac.
5. *2026-12-21.* **Review item 4's premise was inverted.** Under `encoding/json/v2`, `omitempty` omits no number, so
   the old `childGeneration` was never dropped: it was encoded on every stored record, a producer's included. The
   red run showed this. The fix, a pointer with `omitzero`, is the one the review proposed. The MADR's A.7 and S8
   wording says so.
6. *2026-12-21.* **Process slips.**
   - The three-GOOS lint was issued as one shell `for` loop. It did not write the tree.
   - Plant subsets ran on this Mac under `run-heavy`, because a scratch case file is not in `run-on-host`'s copy of
     the tree. Pass 3 handled its reruns the same way.
7. *2026-12-21.* **`FuzzCatalog` found a defect that predates this pass; the pass stops here.**
   - The failing document has a string member `y` with `maxLength` 0 and `pattern` `^0000000$`, which a variant
     requires. `internal/schema.Parse` accepts it. The vector generator then builds `{"kind":"b","y":"0000000"}` as
     the valid instance, and jsonschema-go refuses it on `maxLength` ("FAIL vector b/valid: built valid, refused").
   - The cause is outside this pass's edits. The document has no `items`, and this pass changed `schema.go` only in
     the redaction-safe loop and `itemsEnum`. `vectors.go` is unchanged. Pass 3's 10-minute run did not reach this
     input.
   - The failing input stayed in that host's scratch until it expired. The document is quoted in
     `<scratch>/mt-cs1d/fuzz-catalog.log`.
   - No fix was made: rows S13 and S23 do not decide an unsatisfiable member. It is pending the owner.

#### Pending the owner

- **Dimension allowlist and redaction.** A metric dimension value that the descriptor's value enumeration allows, and
  that the policy rewrites, is stored outside the list after redaction. No row decides this, so it is pending (MADR
  record pass 14). Its length stays within A.1's cap.
- **An unsatisfiable string member** (deviation 7). For example, a `pattern` whose shortest match is longer than
  `maxLength`, required by a variant, which `FuzzCatalog`'s generator then judges wrongly.

#### CS1 exit check

Pass 3's list stands, with rows S25, R14, X6, X7, L22, B5 and B6 added, each with its test green and its plants caught.
CS1 does not exit while `FuzzCatalog` is red (deviation 7). C3's Windows leg and K4 are unchanged from pass 3.
*Pass 5 resolves deviation 7 and the dimension allowlist; see its entry below, which finds `FuzzCatalog` red again.*

### Phase CS1, pass 5 (2026-12-21)

The two items pass 4 left pending, each an owner ruling (MADR record pass 15). Head `12cb783`, with CS1 passes 1 to 4
uncommitted in the tree. This pass touched `fleet/cssa/**`, `scripts/plants/0046-cs1.json` and the 0046 records.
Scratch evidence is in `<scratch>/mt-cs1e/`. Nothing was staged or committed.

**Verdict: both rulings are built, tested red then green, and planted; CS1's exit is not met.** The 10-minute
`FuzzCatalog` run failed after 59 s on a second, different defect (deviation 2). The pass stops there, as the stop rule
requires.

#### Owner rulings, 2026-12-21 (quoted), and how they were applied

- "Parse refuses it (Recommended)": new row S26 and a dated note on S13. `internal/schema` refuses a string member whose
  `pattern`'s shortest match is longer than its `maxLength`, at `<member>/pattern` with 3005. The shortest match is read
  from the `regexp/syntax` parse tree (`shortestMatch`, `pattern.go`). The bounded constructs are in the row: an
  empty-width assertion and a branch that can never match count as zero, so a pattern that can never match at all is
  not refused by this rule.
- "Map to a reserved \"redacted\" value (Recommended)": new row L23 and a dated note on L2. The token is `[REDACTED]`
  (`redact.Marker`): A.3 and row L2 name no dimension-specific token, so the policy's own marker is used, the
  replacement row S19 gives any span of 10 bytes or more. A dimension that declares values and whose value the policy
  rewrites is stored as the marker, whole; `checkMetric` accepts the marker for every list. A dimension with no list keeps
  row L2's non-lengthening replacement. `metric.Meter`'s caller-side check is unchanged.

#### Fixes, tests and plants

| Row | Fix | Red line before the fix | Plants (all `CAUGHT`) |
| :--- | :--- | :--- | :--- |
| S26 | `shortestMatch` in `pattern.go`; the check in `parseStringKeywords` (`schema.go`) | `TestSatisfiableStringMember`: "FAIL fuzz regression: maxLength 0, ^0000000$: accepted" (5 lines); `TestPatternShortestMatch`: "FAIL ^a{4}$: shortest match 0, want 4" (12 lines), on a stub that returned 0 | the rule removed; `+` counted as zero; an alternation counted by its longest branch; the committed seed with the rule removed |
| L23 | `redactRecord` takes the descriptor's dimensions (`record.go`, `engine.go`); `checkMetric` accepts the marker (`validate.go`) | `TestDimensionRedactedStaysAllowed`: "FAIL listed value \"[REDACTED]\" refused: … not allowed" and "FAIL stored svc.listed=[REDACTED]: 1 records, want 3 (… svc.listed=pwd=*******:1)" | the partial rewrite stored; `checkMetric` refusing the marker; a declared list treated as no list |

The `FuzzCatalog` regression is committed as the seed `fleet/cssa/internal/schema/testdata/fuzz/FuzzCatalog/s26-unsatisfiable-string-member`
(the pass 4 failing document); it fails with the rule removed (plant 2 above). New tests: `minlen_test.go` (S26) and
`dimredact_test.go` (L23). No existing test was changed.

#### Commands and results

| Check | Host | Command (in `fleet/`, `GOWORK=off`) | Exit | Result |
| :--- | :--- | :--- | ---: | :--- |
| gofmt | this Mac | `gofmt -l cssa` | 0 | no output |
| vet | this Mac | `GOOS=<darwin\|linux\|windows> go vet ./cssa/...` | 0 each | clean |
| Lint | this Mac | `GOOS=<darwin\|linux\|windows> golangci-lint run --config ../.golangci.yml ./cssa/...` | 0 each | `0 issues.` each |
| Race | the Linux machine | `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./cssa/...` | 0 | 12 packages ok |
| Plants, full | the Linux machine | `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0046-cs1.json --repo .` | 1 | `248/249 plants caught, 4 skipped (goos)`; the one not caught did not build (deviation 4) |
| Plants, fixed case | this Mac | `run-heavy -- python3 scripts/plant.py <that case>` | 0 | `1/1` |
| Plants, darwin | this Mac | `run-heavy -- python3 scripts/plant.py <the 3 darwin C3 cases>` | 0 | `3/3` |
| Plants, full | a Windows laptop | the same command, `--need any` (pick-host chose it) | 1 | `247/248 plants caught, 5 skipped (goos)`; the same case |
| FuzzCatalog | the Linux machine | `run-on-host --need any --no-wsl -- … go -C fleet test -run '^$' -fuzz '^FuzzCatalog$' -fuzztime 10m ./cssa/internal/schema` | 1 | failed at 59 s; deviation 2 |
| check_records | this Mac | `python3 scripts/check_records.py --check-all` | 0 | clean |
| markdownlint | this Mac | `npx --yes markdownlint-cli2@0.23.2` | 1 | 2 issues in 0056's record only |

The plant file holds 253 cases (pass 4's 246 and 7 new). Linux 248, the fixed case 1 and darwin 3 give 252 caught; the
one case skipped by every host but Windows (`C3 Windows process.memory.resident reported as 0`) is the pre-push
Windows run's, as at passes 3 and 4. `go test` on the new tests uses no goroutines or timers, so no repeat-race run.

#### Deviations

1. *2026-12-21.* **A fifth build pass on CS1**, owner-ruled: the two rulings above, on the items pass 4 left pending.
2. *2026-12-21.* **`FuzzCatalog` failed again, on a different defect; the pass stops here.**
   - The failing document has two facets. Facet 2's variant `a0000` admits `phase` absent (`enum: ["start"]`, not
     required) and variant `a00` requires `phase` = `end`. The generator's plant "required member removed: `phase`" from
     variant combination `a+a00` is `{"kind":"a","x":0}`, which jsonschema-go accepts, because `a0000` matches it (the
     absent `phase`) and `a00` does not. The vector `a+a00/required-removed/phase` ("built as a plant, accepted") is
     therefore wrong, or the document should have been refused by row S23's rules (disjoint, covering, total mention).
   - The failing input is saved at `<scratch>/mt-cs1e/fuzz-failing-input-ec909fadd5a060a4`, and quoted in
     `<scratch>/mt-cs1e/fuzz-catalog.log`. It was not committed as a seed, since the fix is undecided.
   - It is not caused by S26 (its `y` member has `maxLength` 10 and `pattern` `^000000$`, which S26 accepts) and
     `vectors.go` and `union.go` are unchanged since pass 4. No fix was made: no decided row says whether absence of a
     tag member in a variant that does not require it is a refusal (row S23), or the generator's plant (row S23's
     `TestCatalogUnionVectors`) is what is wrong. It is pending the owner.
3. *2026-12-21.* **S26 is a lower bound for two constructs** (the MADR row lists them). `minLength` is not part of the
   rule; this pass did not examine `maxLength` 0 with `minLength` 1, which the same fuzz target may meet next.
4. *2026-12-21.* **Process slips.**
   - The first plant run was routed by `pick-host` to a Windows laptop, where goos-specific cases skip, so the full file
     ran again on the Linux machine.
   - The plant "a declared list treated as no list" replaced a `return` with `return false`, which left `i` unused and did
     not build. Its replacement is now `return i >= 0 && dims[i].Values != nil && false`.
   - The three-GOOS vet was issued as one shell `for` loop, as in pass 4. It did not write the tree.
   - S26's code was written after its red test and before its row was recorded; L23's rows were recorded before its code.

#### CS1 exit check

Pass 4's list stands, with rows S26 and L23 added, each with its test green and its plants caught. CS1 does not exit
while `FuzzCatalog` is red (deviation 2). C3's Windows leg and K4 are unchanged from pass 3.
*Pass 6 resolves deviation 2 (row S27); see its entry below, whose hour-long `FuzzCatalog` run finds a third defect.*

### Phase CS1, pass 6 (2026-12-21)

Pass 5's deviation 2 and an hour of `FuzzCatalog`, as the owner ruled: "Fix it, then fuzz 1 hour (Recommended)". Head
`12cb783`, with CS1 passes 1 to 5 uncommitted in the tree. This pass touched `fleet/cssa/internal/schema/**`,
`scripts/plants/0046-cs1.json` and the 0046 records. Scratch evidence is in `<scratch>/mt-cs1f/`. Nothing was staged or
committed.

**Verdict: deviation 2 is fixed under new row S27, tested red then green, and planted; CS1's exit is not met.** The
hour's first run failed at 33m45s on a third, different defect (deviation 2 below), which needs a ruling.

#### The decision (MADR record pass 16, row S27)

Row S23's text decides it. Its disjoint rule counts absent as a tag value; its covering rule requires the absence of a
tag the root does not require to be admitted by some variant. Pass 5's failing document has exactly that shape, so it
is valid and `Parse` keeps accepting it. The generator's plant was wrong. Removing such a tag is S23's "tag value
outside its variant" vector with the value absent. The generator now names it `<combination>/tag-absent/<member>`,
and the reference model's selection gives its verdict.

#### Fix, tests and plants

| Row | Fix | Red line before the fix | Plants (all `CAUGHT`) |
| :--- | :--- | :--- | :--- |
| S27 | `optionalTag` and the `tag-absent` vector in `plants` (`vectors.go`) | `TestCatalogVectorsOptionalTagRemoved`: "FAIL fuzz regression: a+a00 without phase: vector a+a00/required-removed/phase: built as a plant, accepted ({"kind":"a","x":0})", and "generator built no vector a+end/tag-absent/phase" (8 FAIL lines) | an optional tag's removal planted as a required member again; the tag-absent vector built valid whatever the model says; the committed seed with the fix removed |

New: `tagabsent_test.go`, and the seed `fleet/cssa/internal/schema/testdata/fuzz/FuzzCatalog/s27-optional-tag-removed` (pass 5's
failing input). No existing test was changed.

#### Commands and results

| Check | Host | Command (in `fleet/`, `GOWORK=off`) | Exit | Result |
| :--- | :--- | :--- | ---: | :--- |
| Schema tests | this Mac | `go test ./cssa/internal/schema -count=1 -v` | 0 | every test and both committed seeds pass |
| Plants, S27 | this Mac | `run-heavy -- python3 scripts/plant.py <the 3 S27 cases>` | 0 | `3/3 plants caught` |
| gofmt | this Mac | `gofmt -l cssa` | 0 | no output |
| vet | this Mac | `GOOS=<darwin\|linux\|windows> go vet ./cssa/...` | 0 each | clean |
| Lint | this Mac | `GOOS=<darwin\|linux\|windows> golangci-lint run --config ../.golangci.yml ./cssa/...` | 0 each | `0 issues.` each |
| Race | the Linux machine | `run-on-host --need linux --no-wsl --race -- … go -C fleet test -race -count=1 ./cssa/...` | 0 | 12 packages ok |
| Plants, full | the Linux machine | `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0046-cs1.json --repo .` | 0 | `252/252 plants caught, 4 skipped (goos)` |
| FuzzCatalog, run 1 | a Windows laptop | `run-on-host --need any --no-wsl -- … go -C fleet test -run '^$' -fuzz '^FuzzCatalog$' -fuzztime 60m ./cssa/internal/schema` | 1 | failed at 33m45s; deviation 2 |
| FuzzCatalog, run 2 | a Windows laptop | the same, `-fuzztime 26m` (the rest of the hour) | 0 | `PASS`, 26m1s, 312,470,551 execs, no failure (finished after the hand-back) |
| check_records | this Mac | `python3 scripts/check_records.py --check-all` | 0 | clean |
| markdownlint | this Mac | `npx --yes markdownlint-cli2@0.23.2` | 1 | 2 issues in 0056's record only |

The plant file holds 256 cases. The 4 goos skips are the 3 darwin and 1 Windows C3 cases, unchanged since pass 5, when
the darwin 3 were caught on this Mac. `go test` on the new test uses no goroutines or timers, so no repeat-race run.

#### Deviations

1. *2026-12-21.* **A sixth build pass on CS1**, owner-ruled: "Fix it, then fuzz 1 hour (Recommended)".
2. *2026-12-21.* **`FuzzCatalog` found a third defect at 33m45s; not fixed, it needs a ruling.**
   - In vector `b/valid`, member `y` has `maxLength` 10 and `pattern` `^$0$`, with a `$` before a literal. No string
     matches that pattern. `Parse` accepts it. The generator's minimal match is `"0"`, and jsonschema-go refuses it,
     so the run fails with "built valid, refused".
   - Section 3's token list names no anchor except the leading `^` and trailing `$`. Row S26 says a pattern that can
     never match "is not refused by this rule". No row says whether an interior anchor, or a pattern that matches
     nothing, is refused. The 79 patterns in the committed documents have no interior anchor.
   - The input is saved at `<scratch>/mt-cs1f/fuzz-failing-input-36ba055638a6be2b`. The fuzz was restarted for the
     rest of the hour, so this hour is not a clean run.
   - *Resolved by pass 7 (2026-12-21): the owner's ruling "Refuse inner ^ or \$ (Recommended)", row S28.*
3. *2026-12-21.* **Process.** The first S27 plant run was sent to a remote host with a scratch-path case file. It was
   queued behind the fuzz and stopped before it started, then run on this Mac.

### Phase CS1, pass 7 (2026-12-21)

Pass 6's deviation 2 and an hour of `FuzzCatalog`, as the owner ruled: "Refuse inner ^ or \$ (Recommended)". Head
`12cb783`, with CS1 passes 1 to 6 uncommitted in the tree. This pass touched `fleet/cssa/internal/schema/**`,
`scripts/plants/0046-cs1.json` and the 0046 records. Scratch evidence is in `<scratch>/mt-cs1g/`. Nothing was staged or
committed.

**Verdict: pass 6's deviation 2 is fixed under new row S28, tested red then green, and planted; `FuzzCatalog` then ran
a clean hour on the final tree (737,424,119 executions, no failure).** One pre-existing conflict between section 3 and
the code was found and left for the owner (deviation 2).

#### The decision (MADR record pass 17, row S28)

`Parse` refuses an unescaped `^` or `$` outside a bracket class anywhere but the pattern's first and last character, at
`<member>/pattern` with 3005; the reason is "^ and $ only as the pattern's first and last character (row S28)". The
escape and class cases were decided from section 3's existing text, not a new choice: a backslash stands only before a
syntax character, so `\^` and `\$` are literals; bracket classes are admitted ~~"negated or not", so a class's leading `^`
is its negation~~ *(2026-12-22: superseded by row S29, which refuses a negated class; a class's leading `^` is not an anchor either way)*; and a `^` or `$` elsewhere in a class is a literal in both RE2 and ECMA-262. Row S28 refuses none of
them. Row S26 and section 3's token list gain dated notes.

#### Fix, tests and plants

| Row | Fix | Red line before the fix | Plants (all `CAUGHT`) |
| :--- | :--- | :--- | :--- |
| S28 | a case in `checkPattern`'s source-text scan (`pattern.go`), after the backslash and in-class cases, so escaped and in-class `^` and `$` never reach it | `TestPatternInnerAnchor`: "FAIL fuzz regression: ^\$0\$: accepted", then one "accepted" line for each of the six other refused cases (7 FAIL lines); `FuzzCatalog/s28-inner-anchor`: "FAIL vector b/valid: built valid, refused: … pattern: \"0\" does not match regular expression \"^\$0\$\"" | the rule removed; an inner `^` not checked; an inner `$` not checked; a `^` or `$` inside a bracket class taken as an anchor; the committed seed with the rule removed |

New: `anchor_test.go`, and the seed `fleet/cssa/internal/schema/testdata/fuzz/FuzzCatalog/s28-inner-anchor` (pass 6's
failing input, byte for byte). No existing test was changed. `checkPattern`'s whole-text checks (length, printable
ASCII, leading `^` and trailing `$`) moved, unchanged, into `checkPatternShape`, because the new case raised
`checkPattern`'s cyclomatic complexity to 44, over the linter's 40 (deviation 3).

**The committed patterns.** All 79 `pattern` strings in `fleet/cssa/wire/schema/**/*.json` pass the new `checkPattern`:
a scratch-only test in a copy of `fleet/` reported "79 patterns, 0 refused". It was seen failing on a deliberately
broken copy (every `$` refused): "79 patterns, 79 refused".

#### Commands and results

| Check | Host | Command (in `fleet/`, `GOWORK=off`) | Exit | Result |
| :--- | :--- | :--- | ---: | :--- |
| Red | this Mac | `go test ./cssa/internal/schema -run '^(TestPatternInnerAnchor\|FuzzCatalog)$' -count=1 -v` | 1 | the 7 lines above and the seed's failure |
| Schema tests | this Mac | `go test ./cssa/internal/schema -count=1 -v` | 0 | every test and the three committed seeds pass |
| Plants, S28 | this Mac | `run-heavy -- python3 scripts/plant.py <the 5 S28 cases>` | 0 | `5/5 plants caught` |
| gofmt | this Mac | `gofmt -l cssa` | 0 | no output |
| vet | this Mac | `GOOS=<darwin\|linux\|windows> go vet ./cssa/...` | 0 each | clean |
| Lint | this Mac | `GOOS=<darwin\|linux\|windows> golangci-lint run --config ../.golangci.yml ./cssa/...` | 0 each | `0 issues.` each (first run: 1 each, gocyclo; deviation 3) |
| Race | the Linux machine | `run-on-host --need linux --no-wsl --race -- … go -C fleet test -race -count=1 ./cssa/...` | 0 | 12 packages ok |
| Plants, full | the Linux machine | `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0046-cs1.json --repo .` | 0 | `257/257 plants caught, 4 skipped (goos)` |
| FuzzCatalog, run 1 | a Windows laptop | `run-on-host --need any --no-wsl -- … go -C fleet test -run '^$' -fuzz '^FuzzCatalog$' -fuzztime 60m ./cssa/internal/schema` | stopped | stopped at 3 minutes, no failure; its copy predated deviation 3's move (deviation 4) |
| FuzzCatalog, run 2 | this Mac (pick-host chose it) | the same command, on the final tree | 0 | `PASS`, 1h0m1s, 737,424,119 execs, 827 corpus entries, no failure; no input written to `testdata/` |
| check_records | this Mac | `python3 scripts/check_records.py --check-all` | 0 | clean |
| markdownlint | this Mac | `npx --yes markdownlint-cli2@0.23.2` | 1 | 2 issues in 0056's record only |

The plant file holds 261 cases. The 4 goos skips are the 3 darwin and 1 Windows C3 cases, unchanged since pass 5.
`go test` on the new test uses no goroutines or timers, so no repeat-race run.

#### Deviations

1. *2026-12-21.* **A seventh build pass on CS1**, owner-ruled: "Refuse inner ^ or \$ (Recommended)".
2. *2026-12-21.* ~~**Found, not fixed: section 3 admits negated classes, and `Parse` refuses them.**~~ **Resolved 2026-12-22** (owner ruling "Record refuses them (Recommended)", MADR row S29; see "Ruling applied" below). Original entry: **Found, not fixed: section 3 admits negated classes, and `Parse` refuses them.** A test case written
   to accept `^[^a]$` failed before any fix: "bracket classes hold ASCII ranges only". Go's parse tree holds a negated
   class as its complement, up to U+10FFFF, and `walkPattern`'s ASCII check refuses it. No test or committed pattern
   uses a negated class. This predates S28 and is outside it, so `TestPatternInnerAnchor` pins only that S28 is not the
   reason `^[^a]$` is refused. It is a follow-up for the owner (options in the hand-back; `<scratch>/mt-cs1g/red.log`).
3. *2026-12-21.* **gocyclo.** The first lint run failed on all three GOOS: "cyclomatic complexity 44 of func
   `checkPattern` is high (> 40)". The whole-text checks moved, unchanged, into `checkPatternShape`; the lint, the
   schema tests and every plant above were run after that move.
4. *2026-12-21.* **Process.**
   - The first race run was started from `fleet/` with `go -C fleet`, so on the Linux machine it failed with "chdir
     fleet: no such file or directory" and ran no test. It was run again from the repository root (the row above).
   - The first `FuzzCatalog` run took its copy of the tree before deviation 3's move. It was stopped after 3 minutes and
     the hour restarted on the final tree. A probe of the Windows laptop about ten minutes later showed no Go jobs
     there.
   - `markdownlint` read the `$` in the quoted ruling as the start of inline math and reported MD038 on section 3's
     note; the `$` in each quotation of the ruling is written `\$`.

#### CS1 exit check

Pass 4's list stands, with rows S26, S27, S28 and L23 added, each with its test green and its plants caught.
`FuzzCatalog` is green for a clean hour. C3's Windows leg and K4 are unchanged from pass 3.

#### Ruling applied, 2026-12-22

Deviation 2 is resolved by the owner's ruling "Record refuses them (Recommended)". Records and tests only; no
production code changed. The MADR gains record pass 18 and row S29 (a negated bracket class is refused at
`<member>/pattern` with 3005, "bracket classes hold ASCII ranges only", as `walkPattern` already does), and section 3 and
its row-S28 note are annotated. New test `TestPatternNegatedClassRefused` (`negclass_test.go`: `^[^a]$`, `^[^a-z0-9]$`, a
negated class in a group and with a quantifier; accepted: `^[a-z0-9]$`, `^[a^]$`); it passes at HEAD because the code
already refuses. `TestPatternInnerAnchor`'s negated-class case is unchanged in what it checks (S28 is not the reason),
only its comment now points at S29. New plant "S29 a negated bracket class accepted" (the ASCII range check disabled): on a
scratch copy `FAIL negclass_test.go: FAIL single member (^[^a]$): accepted` (all four refused cases), and the plant
harness reports `CAUGHT`. The plant file holds 262 cases. Evidence: `<scratch>/mt-cs1h/`.

### CS1 follow-up (2026-12-22)

The CS1 delta review (CS1 committed at `60251a5`) found that `checkPatternShape` refused `^a\\$`, a literal backslash then
the end anchor, because it treated any pattern ending in `\` and `$` as ending in an escaped `$`. Section 3 allows
"a backslash only before a syntax character", and `\` is one. Owner ruling, 2026-12-22, verbatim: "Fix the code
(Recommended)". MADR record pass 19, new row S30 (a new row, not an amendment of S28: S28 decides which anchors are
refused, S30 which characters the end anchor is). Evidence: `<scratch>/mt-cs1i/`. Nothing was staged or committed.

| Row | Fix | Red line before the fix | Plant |
| :--- | :--- | :--- | :--- |
| S30 | `endsEscaped` in `pattern.go`: the final `$` is escaped only after an odd run of backslashes | `TestPatternEscapedEnd`: `FAIL a literal backslash then the anchor (^a\\$): refused: schema: /properties/a/pattern: a pattern starts with ^ and ends with $`, and the same for `^\\\\$` and `^\\$` (3 FAIL lines; the 3 odd-run cases and `^a$` already passed) | the check reverted to `strings.HasSuffix(p, "\\$")`: `CAUGHT` |

New: `escapedend_test.go` and the seed `testdata/fuzz/FuzzCatalog/s30-escaped-end` (a catalog whose member pattern is
`^a\\$`). The seed cannot be red at HEAD: `FuzzCatalog` returns on a refused document, so it passes before the fix and
exercises the vector generator on the accepted pattern after it; the unit test and its plant carry the regression. The
existing plant "S13 ^[0-9a-f]{32} (no $) accepted" anchored the old suffix test; its anchor now names `endsEscaped(p)`
(same replacement), found by the first plant run (`FAIL ... anchor occurs 0 times`) and fixed. The plant file holds 263 cases.

**The committed patterns.** All 79 `pattern` strings in `fleet/cssa/wire/schema/**/*.json` pass the new `checkPattern`
(a scratch-only test in a copy of `fleet/`: "79 patterns, 0 refused"); seen failing on a deliberately broken scratch copy
(every pattern refused): "79 patterns, 79 refused".

| Check | Host | Result |
| :--- | :--- | :--- |
| Red, `go test ./cssa/internal/schema -run '^TestPatternEscapedEnd$'` | this Mac | exit 1, the 3 lines above |
| Schema package, `go test ./cssa/internal/schema -count=1 -v` | the Linux machine (`run-on-host`) | exit 0, 16 tests plus the 4 committed seeds |
| Plants, `scripts/plant.py scripts/plants/0046-cs1.json` | first run: a Windows laptop; second: the Linux machine | first 257/258, the S13 anchor; second `259/259 plants caught, 4 skipped (goos)`, exit 0 |
| `FuzzCatalog`, 15 minutes | the Linux machine (`run-on-host`) | exit 0, `PASS`, about 40.6 million executions, no failure, nothing written to `testdata/` |
| gofmt, vet, golangci-lint (darwin, linux, windows) | this Mac | all exit 0 |
| check_records | this Mac | exit 0 |
| markdownlint | this Mac | see the hand-back (0056's 2 errors expected) |

The pass 7 decision text above that admits classes "negated or not" is struck through and points to row S29.
The README's 0046 rows are patched by `<scratch>/mt-cs1i/readme_patch.py`, not edited here.

### CS1 follow-up 2: host CPU and memory through gopsutil and runtime/metrics (2026-12-22)

0010's `TestModuleSafety` fails at `65e97c7` on CS1's committed code, which blocks the v1.7.1 push. Rule B, verbatim:
`rule B: fleet/cssa/boundary_test.go:415: primitive "test-exec-nonliteral" is not on the allowlist` and `rule B:
fleet/cssa/runtimemetrics/runtime_linux.go:20: primitive "procfs" is not on the allowlist`; a third site,
`runtime_linux.go:60` (`/proc/self/statm`), is hidden behind the second. The owner's five rulings of 2026-12-22 are
quoted in the MADR's record pass 20, which adds rows C6, C7, C8, X8 and O8 and notes on C3, X1, X3, Y2 and Y4; 0010
gains a dated note. Evidence: `<scratch>/mt-cssa-gopsutil2/`. Nothing is staged or committed.

#### Steps

1. Re-ground at `65e97c7`: the guard's findings (above), `runtime_linux.go:20` and `:60`, `boundary_test.go:415`,
   gopsutil v4.26.3's `cpu/cpu.go:62-67` and `:94-99`, `cpu/cpu_linux.go:93` and `:105-124`, `cpu/cpu_darwin.go:51`.
2. Tests first, red at the base where behaviour changes: `TestRuntimeSamplerEveryOS` (renamed from
   `TestRuntimeSamplerUnsupportedOS`), `TestGoMemoryUsed`, `TestHostCPURegister`, `TestHostCPUReading`,
   `TestHostCPUFields`, `TestHostCPUUtilization`, `TestCSSAGopsutilOnlyInHostCPU`, `TestCSSAImportBoundaries`'s gopsutil rule, and
   `TestTemplateCatalogDocumented` with the new ID.
3. Code: `runtimemetrics` loses both `/proc` reads, `host.cpu.utilization` and its unavailable paths, and gains
   `runtime.go.memory.used`; the template is renamed in `cssa/templates.go` and `cssa/metric/templates.go`; new package
   `runtimemetrics/hostcpu` (a `linux || darwin || windows` reader over gopsutil, and an other-GOOS reader that
   returns `unsupported_os`); `boundary_test.go` gains the gopsutil import rule and the X8 test; the allowlist gains the
   one `boundary_test.go` entry.
4. `fleet/go.mod` and `fleet/go.sum` by `go get github.com/shirou/gopsutil/v4@v4.26.3` and `go mod tidy`, `GOWORK=off`;
   the root module's `go.mod`, `go.sum` and `go list -m all` compared before and after.
5. Plants in `scripts/plants/0046-cs1.json`: the five C3 cases whose anchors are gone are replaced by the new rows'
   plants; every plant is seen caught on a scratch copy.
6. Gates, once each: fleet `go test ./...` and `go test -race ./cssa/...` on one Linux host (`run-on-host`); the root
   module's `go test ./internal/testsafety/...`; the `hostcpu` and `runtimemetrics` tests natively on macOS (this Mac)
   and Windows (`run-on-host --need windows`); the old and new Linux readings compared on one Linux host; gofmt, vet and
   golangci-lint for darwin, linux and windows over the touched packages of both modules; the CS1 plant file once;
   `check_records` and markdownlint.

#### Rows to tests

| Row | Test | Plants |
| :--- | :--- | :--- |
| C3 | `TestRuntimeSamplerEveryOS`; `TestHostCPUUtilization` (native, three OS) | `runtimemetrics` registering `host.cpu.utilization`; on darwin, and on windows, `hostcpu` reading a fixed zero; darwin, and windows, left out of the gopsutil build |
| C6 | `TestRuntimeSamplerEveryOS`, `TestGoMemoryUsed`, `TestTemplateCatalogDocumented` (metric) | released not subtracted; the template left as `process.memory.resident`; a non-uint64 key read as 0 |
| C7 | `TestHostCPURegister` | a second `hostcpu.Register` accepted; `runtimemetrics` still registering `host.cpu.utilization` (shared with C3) |
| C8 | `TestHostCPUReading`, `TestHostCPUFields`, `TestHostCPUUtilization` | `Guest` added to the total; `Iowait` left out of idle; an empty slice taken as a zero reading; the first reading reported as a value |
| C9 (pass 2) | `TestHostCPUReading`, case "idle going backwards while total grows is skipped (row C9)" | the backwards check removed; idle equal to the previous reading skipped; C3's `errUnsupported` mapping removed |
| X1 | `TestCSSANoImportSideEffects` (unchanged; `hostcpu`'s own source holds no `init`); `TestCSSAGopsutilOnlyInHostCPU` | X8's |
| X3 | `TestCSSAImportBoundaries` | a scratch `runtimemetrics` file importing `gopsutil/v4/cpu`; control: a scratch `hostcpu` test file importing it passes |
| X8 | `TestCSSAGopsutilOnlyInHostCPU` | `runtimemetrics` importing `gopsutil/v4/cpu`; `hostcpu`'s other-GOOS file importing it |
| Y2 | `TestRequirementsNotAboveRoot`; the root module's graph compared | a scratch root `go.mod` lowered to gopsutil `v4.26.2` |
| Y4 | at the tag phase: `fleet_consumer_smoke.py`'s `PACKAGES` names `hostcpu` | at the tag phase |
| O8 | at section 14 step 2: `TestMagicToolsMeasurementInventory` | at step 2: the `hostcpu.Register` call removed |
| 0010 note | `TestModuleSafety` | the entry removed; a second non-literal exec in the file; a `/proc/stat` read restored |

#### Execution record (2026-12-22, one pass)

**Verdict: every record pass 20 row is green and every new plant is caught; `TestModuleSafety` passes.** One gate is
red for a pre-existing reason outside this follow-up: fleet `go test ./...` on the Linux machine failed in
`fleet/recall` `TestClose` (deviation 4).

**Built.** `runtimemetrics` reads no `/proc` file and registers five templates; `runtime.go.memory.used` replaces
`process.memory.resident` in `cssa/templates.go` and `cssa/metric/templates.go`. New package
`runtimemetrics/hostcpu`: `Register(e *cssa.Engine) (metric.Registration, error)`, a `linux || darwin || windows` reader
over gopsutil `cpu.Times(false)` (`times_gopsutil.go`) and an other-GOOS reader that returns `unsupported_os`
(`times_other.go`). `boundary_test.go` gains the gopsutil import rule and `TestCSSAGopsutilOnlyInHostCPU`; `goList`
gains a `goListEnv` form for the GOOS. The allowlist gains one entry. `fleet/go.mod` and `fleet/go.sum` changed by `go
get github.com/shirou/gopsutil/v4@v4.26.3` and `go mod tidy` (`GOWORK=off`), exactly the requirements row Y2 lists.

**Red at the base, quoted.**

- `TestRuntimeSamplerEveryOS`: `FAIL host.cpu.utilization sampled by runtimemetrics.Register on darwin: {... Status:unavailable Reason:unsupported_os}`, the same for `process.memory.resident`, and `FAIL runtime.go.memory.used on darwin: {...} (sampled false), want a value`.
- `TestTemplateCatalogDocumented`: `FAIL runtime.go.memory.used: not a template of the engine` and `FAIL process.memory.resident documented but not in A.3`.
- `TestGoMemoryUsed`: build failure, `undefined: usedBytes`, `undefined: memoryUsed`.
- `hostcpu` tests: `no required module provides package github.com/shirou/gopsutil/v4/cpu` (setup failed).
- `TestCSSAGopsutilOnlyInHostCPU`: `FAIL GOOS=linux: .../runtimemetrics/hostcpu does not link github.com/shirou/gopsutil/v4/cpu, so the check cannot see gopsutil`, and the same for darwin and windows.
- `TestModuleSafety`: the two rule B lines quoted above.

**Side effects of importing `hostcpu` (row X1).** Read in gopsutil v4.26.3's source and listed per GOOS by `go list
-deps` with a scan of every `init` and package-level initializer of the linked non-standard packages
(`<scratch>/mt-cssa-gopsutil2/init-survey.txt`). The `init` functions linked are `cpu/cpu.go:62` (all three),
`cpu/cpu_linux.go:93`, `cpu/cpu_darwin.go:51` and purego `dlfcn.go:21` (darwin); the rest are pure constructors (error
values, lazy DLL handles, GUID parsing, a `log.Logger` on stdout that writes nothing at start). On macOS, `GODEBUG=inittrace=1`
on a program that imports only gopsutil's `cpu` showed the package's `init` at 0.21 ms and 206 allocations, and no
other gopsutil package initialising. ~~That is the whole of what row X1's amendment names.~~ *Pass 2, 2026-12-22:* it was not the whole. That survey was taken with `CGO_ENABLED=1`;
gopsutil's `init` also reads the CPU times twice (`Times(false)`, `Times(true)`), not once; and on macOS a release
build (`CGO_ENABLED=0`, `Makefile:54`) also links `purego/internal/fakecgo`, which sets `runtime.iscgo` and replaces
the runtime's `_cgo_init`, `_cgo_thread_start` and `_cgo_setenv` hooks (with `CGO_ENABLED=1`, `runtime/cgo` is
linked instead). See "Pass 2" below.

**Linux, old against new.** A scratch test (never committed) read the replaced `/proc/stat` reader and the gopsutil
reading at the same moments on the Linux machine, five rounds a second apart with one CPU kept busy: totals and idle
times equal to 0.01 s, utilization equal to four decimals in rounds 1 to 4 and 0.0007 apart in round 5, where the two
reads straddled a tick.

| Check | Host | Exit | Result |
| :--- | :--- | ---: | :--- |
| Touched packages, `go test ./cssa ./cssa/metric ./cssa/runtimemetrics/...` | this Mac | 0 | 4 packages ok; `host.cpu.utilization` 0.5771 |
| New tests, `-race -count=50`, `GOMAXPROCS=2` | this Mac (`run-heavy`) | 0 | third run; the first failed (deviation 3) |
| Native tests (`hostcpu`, `runtimemetrics`, X3, X8) | a Windows laptop (`run-on-host --need windows`) | 0 | all pass; `host.cpu.utilization` 0.1795 |
| Plants, record pass 20's 21 cases | this Mac | 0 | `19/19 plants caught, 2 skipped (goos)` (third run; deviation 2) |
| Plants, the same 21 cases | a Windows laptop | 0 | `19/19 plants caught, 2 skipped (goos)` |
| Plants, the whole CS1 file (279 cases) | the Linux machine | 0 | `275/275 plants caught, 4 skipped (goos)`; the 4 are the darwin and windows cases caught above |
| Fleet suite, `go test ./...` | the Linux machine | 1 | every package ok but `fleet/recall` `TestClose` (deviation 4) |
| Race, `go test -race ./cssa/...` | the Linux machine | 0 | 13 packages ok |
| Root, `go test ./internal/testsafety/...` | this Mac | 0 | ok; red at the base with the two rule B lines |
| Root module graph | this Mac | 0 | `go.mod`, `go.sum` and `go list -m all` (166 lines) identical before and after |
| gofmt; vet and golangci-lint, darwin, linux, windows, both modules' touched packages | this Mac | 0 | `0 issues.` each |
| check_records | this Mac | 0 | clean |
| markdownlint | this Mac | 1 | 0056's 2 errors only |

`govulncheck` is not part of this repository's pre-add checks and was not run. `GOOS=freebsd go build
./cssa/runtimemetrics/hostcpu` exits 0; `go vet` for freebsd fails in `runtimemetrics`, which has had no freebsd
`processCPUSeconds` since CS1 (not this follow-up's). The plant file holds 279 cases.

#### Deviations

1. *2026-12-22.* **The magictools host registers nothing yet.** The brief says MagicTools' own host registers
   `hostcpu`; at `65e97c7` the root module does not import `fleet` (row Y5). Recorded as row O8: the registration
   lands at section 14 step 2, with its test there.
2. *2026-12-22.* **Three plants as first written were not caught**, on this Mac: re-registering `host.cpu.utilization`
   with an integer callback produced no sample (the template is a double); the macOS build-exclusion plant did not
   build, because `times_gopsutil_test.go` shares the build line; and the empty-slice plant left `errors` unused. Each
   was corrected (an `unsupported_os` callback; the test file's build line edited too; `errors` kept referenced) and all
   were then caught. The MADR's and the table's plant texts name the plants as built, including the Y2 plant, which
   lowers the root's gopsutil to `v4.26.2` instead of raising fleet's to a version no `go.sum` holds.
3. *2026-12-22.* **`TestHostCPUUtilization` failed 18 of 50 race repeats on this Mac** (`FAIL sample 2 on darwin:
   {... Status:unavailable Reason:not_ready}`): it slept 200 ms between the readings, and macOS's aggregate counters
   can stand still for over a second while CPUs idle (a probe read the total unchanged from 411 ms to 973 ms and from
   1,179 ms past 2,000 ms). Row C8 makes such a reading `not_ready`, so the code was right and the test's wait was
   wrong. The test now spins one CPU and waits, at most 30 s, until gopsutil's total has grown past its value after the
   first sample; the wait never decides the test, the sample assertions do. 50 of 50 then passed, twice.
4. *2026-12-22.* **Found, not fixed: `fleet/recall` `TestClose` is flaky on Linux at HEAD.** The fleet suite on the
   Linux machine failed once in it (`recall_test.go:731: mcp: cancelled: connection terminated`). `recall` links no
   CSSA or gopsutil package and its module set is identical at HEAD and in this tree. At HEAD, from a `git archive`
   copy, `TestClose -count=300` failed 10 times on the Linux machine with the same line, and 0 times on this Mac. It
   is a follow-up for the owner, outside this record.

**Not done.** No commit and nothing staged. `docs/README.md` is patched by `<scratch>/mt-cssa-gopsutil2/readme_patch.py`
(the 0046 and 0010 rows only), not edited here.

#### Pass 2 (2026-12-22, the review of pass 1; record pass 21)

Four review findings, fixed in the records, one row and its test. Evidence: `<scratch>/mt-cssa-gopsutil3/`. Nothing is
staged or committed.

1. **What `hostcpu` links on macOS (row X1).** The pass 1 init survey was taken with `CGO_ENABLED=1`. With
   `CGO_ENABLED=0` (releases, `Makefile:54`) `hostcpu` links `purego/internal/fakecgo`: it sets `runtime.iscgo` through
   `linkname` and replaces the runtime's `_cgo_init`, `_cgo_thread_start` and `_cgo_setenv` hooks, so threads start
   through `pthread` and `setenv` goes through libc; with `CGO_ENABLED=1` it links `runtime/cgo` instead. The MADR's row
   X1, its Consequences note, `hostcpu/doc.go` and the side-effects paragraph above now say so. Coordinator-verified,
   2026-12-22: `CGO_ENABLED=0 go build ./cssa/runtimemetrics/hostcpu` exits 0 for darwin, linux and windows, so no cgo
   toolchain is needed; and `CGO_ENABLED=0 GOOS=darwin go list -deps ./cmd/mcp-server-magictools` lists
   `purego/internal/fakecgo`, `gopsutil/v4/cpu` and `gopsutil/v4/process`, so the release binary gains nothing new. The
   survey re-taken with `CGO_ENABLED=0` (`init_survey.py`, `go list -deps` of `hostcpu` for the three GOOS,
   `<scratch>/mt-cssa-gopsutil3/init-survey-cgo0.txt`): the same gopsutil and purego `init` functions (`cpu.go:62`,
   `cpu_linux.go:93`, `cpu_darwin.go:51`, `dlfcn.go:21`); `fakecgo` has no `init`, only trampoline addresses as package
   variables; the two extra `init`s (`jsonschema-go` `infer.go:385`, `schema.go:613`) are `cssa`'s own dependency.
2. **`once` corrected.** gopsutil's `init` reads the CPU times twice (`Times(false)`, `Times(true)`;
   `cpu/cpu.go:62-67`), in `doc.go` and the MADR.
3. **C3's `errUnsupported` plant restored**, as a `hostcpu` plant (`hostcpu.go:67`'s case made `&& false`); caught by
   `TestHostCPUReading`'s "unsupported OS" case.
4. **Row C9 (owner ruling, 2026-12-22, "Skip that sample (Recommended)").** When idle plus iowait goes backwards while
   the total grows, the sample is `not_ready` and the new reading is the baseline; it clamped to 1 before. Test first,
   red at the base: `FAIL idle going backwards while total grows is skipped (row C9), step 2: reason "", want
   "not_ready"`. The "clamped to [0, 1]" case's third step moved from idle backwards to idle equal (still 1), because
   the ruling changes the old step's outcome. `hostcpu.go` adds `|| r.idle < s.prev.idle` to the not-ready condition.

| Check | Host | Exit | Result |
| :--- | :--- | ---: | :--- |
| `go test ./cssa/runtimemetrics/...` | this Mac | 0 | both packages ok |
| the same | the Linux machine (`run-on-host --need linux --no-wsl`) | 0 | both ok |
| the same | a Windows laptop (`run-on-host --need windows`) | 0 | both ok |
| `hostcpu` `-race -count=50`, `GOMAXPROCS=2` | the Linux machine (`--race`) | 0 | ok, 3.3 s |
| Plants, the 3 new cases | this Mac | 0 | `3/3 plants caught`: all fail `TestHostCPUReading` |
| gofmt; vet and golangci-lint, darwin, linux, windows, both modules' touched packages | this Mac | 0 | all ok |

The plant file holds 282 cases. `docs/README.md` is patched by `<scratch>/mt-cssa-gopsutil3/readme_patch.py REPO
README` (the 0046 and 0010 rows only, rebuilt from HEAD's rows), not edited here.

### Phase CS2, part (a), pass 1 (2026-12-22)

**Verdict: stopped at step 1.** PS's `fleet/internal/handshake`, as committed, cannot run Appendix A.9 for either
side, so the exporter cannot authenticate and rows A1, A12, A14 and A16 cannot pass. That is step 1's stop ("a
parameter CSSA needs that PS did not provide stops the phase") and the Stop rules' "a change CSSA needs in 0044's
`fleet/internal/{ipc,frame,handshake}` stops the phase". No code, test or plant was written; no heavy run was started.
Evidence: `<scratch>/cssa-cs2a/`. Nothing is staged or committed.

**Owner ruling, 2026-12-22, verbatim.** Asked which of "HFSC P3", "CSSA CS2" and "0047 LV0" should start now, the
owner answered "HFSC P3, CSSA CS2, 0047 LV0". This is the `do phase CS2`. The front matter moves from `proposed` to
`in-progress` (accepted 2026-12-15, line 33; re-approved 2026-12-19). CS2 runs as two delegated parts
([Delegation](#delegation)); the row split is the dated note at the end of [Phase CS2](#phase-cs2-exporter-and-collector-on-the-shared-primitives),
written before any code. PR4 is met by `83b75e4` (PS landed).

**Cited lines re-grounded at `c43562c`.**

| Citation | At `c43562c` |
| :--- | :--- |
| Follow-up 3, `catalog.go:267` under the lock at `:166` | moved; closed by row X6: the validator runs at `:333`, between the locks at `:322` and `:337` |
| Follow-up 7, `engine.go:641-643` | moved to `:662-664` (`for _, s := range e.sinks { s.enqueue(r, errClass) }`); `:676` is `Health`'s loop, not the hand-off |
| Follow-up 4, `ring.go:245-254` | moved: the run type at `:132-134`, the run appended in `evictOldest` at `:264-272`, `prune` at `:276` |

**Step 1: PS's API, re-grounded at `c43562c`.** `frame.Codec` (`New`, `Read`, `Write`, `SetAuthenticated`) and
`ipc.Dial(ctx, endpoint)` give the exporter its transport, and `ipc.Admission{Slots, Queue, QueueWait}` is the queue of
0044 G10. `handshake` does not fit A.9. Each point below was checked in a scratch copy of `fleet/` from `git archive
c43562c`, with a scratch test in `fleet/internal/handshake` that was never in the tree
(`<scratch>/cssa-cs2a/probe/`, output `probe.out`):

1. **Transcript order.** A.9 puts `schemaHash`, `instanceId` and `dec(expectedIntervalSeconds)` after
   `clientNonce` and before the result's members. `handshake.Transcript` (`transcript.go:47-97`, the hook at `:90-96`) appends
   `Protocol.Extend` after `serverNonce`, and `Client.OnResult` and `Machine` build T only through it. The same 389
   bytes in that order give another TH: `FAIL C1 TH through Transcript+Extend: got 4843afe8…db942, want
   f3786f25…ca66d`, and `FAIL C1 serverProof … got 19a538dd…03552, want bf608167…bfdec`. A Python derivation
   (`vectors.py`) reproduces C1 only in A.9's order. So C1 to C3 (A1), A12 and A16's vector case cannot pass through
   the package as built. 0044's PLAN promised "a transcript extension" (0044-PLAN:766), which this is, but in a place
   A.9 does not use.
2. **The client's profile check.** A.9 step 3 needs `result.profiles` equal to the offer (A14's client half).
   `Client.verify` (`client.go:40`) checks a subset: `FAIL A.9 step 3: Client accepted result.profiles [] for an offer
   of [default] and sent auth`.
3. **The broker's hello (part (b), recorded here because it is the same package).** `Machine.onHello`
   (`machine.go:111-117`) decodes `handshake.Hello` (`grantId`) with unknown members refused, so every A.4
   `HelloParams` (`credentialId`, `schemaHash`, `instanceId`, `expectedIntervalSeconds`) is closed: `FAIL A.4
   HelloParams through Machine: closed=true err=handshake: closed`; control: the same call with an HFSC-shaped hello
   gets a reply (`PASS`). Also, `Protocol.Usable` takes `(Grant, time.Time)` with no hello or profile, so A.9's
   `fits(role, hello)` and `allowed(role, profile)` cannot be expressed; `selectOffer` (`machine.go:285-297`)
   intersects instead of echoing the offer; there is no 3002 step before the lookup; and `authResult`
   (`machine.go:267-270`) has no `generation`.

**For the owner** (one prompt, three options; the coordinator puts it):

1. *Recommended:* CS2 extends `fleet/internal/handshake` additively, under a dated amendment of 0044's PS and a
   deviation here: a hook for protocol members between the hello's and the result's, the hello decoded by the protocol,
   a `usable` that sees the hello and the selected profile, an exact-echo selection, a pre-lookup check that can
   answer 3002, exact profile equality on the client, an auth result the protocol shapes, and busy replies after the
   proof. HFSC's V1, V2 and tests stay unchanged (row S9 pins them). Cost: a change to a reviewed shared package, with
   0044's review over it; the "No file under `fleet/internal/`" line of CS2's Files is amended; it waits for HFSC P3,
   which is using the package now, to land.
2. 0044's stream makes the same change as a PS follow-up pass under its own record, and CS2 part (a) resumes on it.
   Cost: CS2 waits for that pass and its review; one more cross-record hand-off.
3. CSSA builds A.9 itself on `handshake.MAC`, `Verify` and `DecodeSecret` only, with its own transcript, client and
   broker state machine. Cost: amends the MADR's section 7 ("run by `fleet/internal/handshake`") and this PLAN's Goal
   ("never rebuilding them"); about 300 lines of A.6 logic (timers, dummy key, close rules) duplicated and reviewed a
   second time.

Doing nothing leaves every CS2 row that needs a session unbuildable: all of part (a)'s exporter rows and most of part
(b)'s.

**Not done.** Steps 2 and 3, the tests, `scripts/plants/0046-cs2.json`, and every gate. `docs/README.md` is patched
by `<scratch>/cssa-cs2a/readme_patch.py` (the 0046 rows only, rebuilt from HEAD's rows), not edited here.

### Deviation 1 of Phase CS2 (2026-12-22): one handshake contract with HFSC

**Found.** Part (a) pass 1 (above) stopped at step 1. 0044's PS-built `fleet/internal/handshake` cannot run A.9 for
either side. At HEAD `c5d832d` (HFSC P3 landed, the package unchanged since `83b75e4`), the cited lines hold:
`transcript.go:47-97` (the hook at `:90-96`), `client.go:40`, `machine.go:111-117`, `:267-270` and `:285-297`, and
`types.go:61`.

**Owner rulings, 2026-12-22, verbatim.** "CS2 extends it additively (Recommended)": CS2 extends
`fleet/internal/handshake` additively, and HFSC's V1, V2 and tests stay unchanged. Then, asked "for the handshake, why
are we not using a schema and contract shared by both cssa and hfsc for that compatibility?": "One contract; CSSA's
A.9 conforms (Recommended)".

**Decided, in the records.**
[0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
record pass 18 adds Appendix A.6.1, the one home of the shared contract, and rows G34 to G42. Its PLAN's Phase PS
gains a dated PS amendment. The MADR's record pass 22 amends A.9 to conform: its members go to A.6.1's extension
point after `result.serverNonce`, and C1 to C3 are recomputed. It amends rows A1, A12, A14 and A16, annotates W3, A18
and S9, adds A24 to A26 (decided) and adds A27 (open).

**Changed in this PLAN.** Phase CS2's Rows (A24 to A26; 0044's G34 to G42), step 1 (the A.6.1 additions come first),
Files (the "No file under `fleet/internal/`" line struck; the `fleet/internal/handshake` files named), the Stop rules
(the A.6.1 change is in scope, and nothing beyond it is), the map (A1, A12, A14 and A16 amended; A24 to A27 added) and
the row split (a dated addendum).

**Hosts added for CS2.** `fleet/internal/handshake` is now in CS2's scope. Its tests run on CS2's fleet test line.
`FuzzHello` and `FuzzAuth` run their full 10 minutes on the Linux machine (`run-on-host --need linux --no-wsl`), as in
0044's PS. The A.6.1 list of HFSC's tests runs unchanged and must pass.

**Evidence (2026-12-22, `<scratch>/cssa-contract/`; scratch copies only, never the tree).**

| Check | Result |
| :--- | :--- |
| `vectors.py` (Python 3.12, standard library) | exit 0, 0 failures. V1 (`len(T)` 297, TH, both proofs) and V2 equal the committed values. Old C1 to C3 equal A.9's committed values. New C1 to C3 as in the MADR's A.9. Eight member plants each change TH and both proofs |
| Scratch Go test `TestScratchSharedContractVectors` in a copy of `fleet/` from `git archive c5d832d`, through the committed `Transcript`, `Extend`, `MAC`, `TH` and `AttachProof` | exit 0 |
| `compare.py` over both outputs | exit 0: 21 values compared (T, `len`, TH and both proofs for V1 and C1 to C3, and V2's attach proof), 0 failures |
| `plants.py` | exit 0: 4 of 4 caught. A wrong committed V1 TH and a wrong old C1 serverProof each give exit 1 and a `FAIL` line; a flipped Go serverProof and an old-order TH in the Go output each give exit 1 |
| The A.6.1 list of HFSC's tests, at `c5d832d` in the scratch copy (`go test -count=1 -run …` over `internal/handshake`, `hfsc/broker`, `hfsc/remote` and `hfsc/wire`) | exit 0; every named test `--- PASS` |
| `schema_conform.py` (both protocols' committed handshake schemas against the A.6.1 draft `shared-schema.json`) | exit 0: 24 checks, 0 failures |
| `schema_plants.py` | exit 0: 4 of 4 caught (a CSSA `clientNonce` pattern widened; HFSC's `profiles` `maxItems` 9; CSSA's `sessionId` not required; CSSA's `HelloResult` left open) |
| `encoding/json/v2` probe, an int member decoded from `10`, `10.0`, `1e1`, `1.0e1`, `-0`, `10.5`, `"10"` and `010` | only `10` and `-0` (as 0) decode; the rest are refused (row A24) |

**Not done.** No code, test or plant in the tree; `scripts/plants/0046-cs2.json` not written; no gate beyond the
records gates. CS2 part (a) resumes only after the owner rules A27, re-approves this PLAN and approves the PS
amendment, and gives a new `do phase CS2`. `docs/README.md` is not edited: its rows for 0044 and 0046 are given as a
patch against HEAD in `<scratch>/cssa-contract/readme-rows.patch`.

### Record pass 23 and CS2's go (2026-12-22)

**Found.** An independent review of the shared handshake contract, which row A27 asked for, re-derived the 29
recorded vector values from the record text alone (each matched), rebuilt 200,000 random transcripts exactly, and
found no proof replayable across HFSC and CSSA (`<scratch>/a27-review/rederive.out`, `injectivity.out`, `probe.out`).
It found seven missing cases in the hooks and the decoder, each with a recommended fix.

**Owner rulings, 2026-12-22, verbatim.** "Accept all seven (Recommended)". Then, on the next phases: "start HFSC P4
alongside CS2".

**Decided, in the records.** The MADR's record pass 23 decides A27 ("independently re-derived") and adds A28 and A29;
A1 and A24 are amended. 0044's record pass 21 adds G44 and amends G35, G37, G38, G41 and G42, and clarifies that A.6's
`LP(TH₁)` is over the raw digest.

**Changed in this PLAN.** Phase CS2's Rows (A28, A29; 0044's G44 and the new G35, G37 and G38 tests), Files (A24's
agreement test file), the merge order with 0044's P4, the row split (a dated addendum) and the map (A1, A24 amended;
A27 decided; A28 and A29 added).

**CS2's go.** This deviation's condition was: the owner rules A27, re-approves this PLAN and approves the PS amendment,
and gives a new `do phase CS2`. The owner ruled A27 with "Accept all seven (Recommended)" and said "start HFSC P4
alongside CS2". The coordinator reads the second as the re-approval and the `do phase CS2`, effective once these rows
are recorded and the records check passes. That reading is the coordinator's, recorded here as such. CS2 part (a)
resumes at step 1's deviation: 0044's A.6.1 additions with G34 to G42 and G44, tests red first.

**Hosts.** A29's `TestConcurrentAuthsAtCap` is a new goroutine test: `-race -count=50` with `GOMAXPROCS=2` on this
macOS machine before the owner's commit, and on the Linux machine in the pre-push run.
