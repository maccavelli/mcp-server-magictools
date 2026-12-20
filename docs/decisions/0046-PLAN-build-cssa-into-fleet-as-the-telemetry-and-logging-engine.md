---
status: proposed
date: 2026-12-19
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
  reviewed once (section 2); the need goes to the owner against both records.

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
| S4 | CS1 | `TestDescriptorConflict` | a second registration of one ID with another unit overwrites the first |
| S5 | CS1 | `TestHistogramInvariants` | unsorted bounds accepted; `bucketCounts` not summing to `count` accepted |
| S6 | CS1 | `TestBucketTemplates` | the duration template ending at 60 s; unit `{token}` given no count template; two histograms with different bounds merged |
| S7 | CS1 (propagation case extended in CS3) | `TestTraceIdentity` | an all-zero `traceId` accepted; a `spanId` without `traceId` accepted; (CS3) an invalid propagated `traceparent` fails the call instead of starting a new trace |
| S8 | CS1 ~~(generator step after PR7)~~ (*record pass 5:* PR7 ruled, "Stdlib generator") | `TestSchemasMatchAppendixA`: the golden DTOs against Appendix A, the schema bundle keyed by `$id`, the schema hash, and RFC 8785's committed vector; *record pass 5:* the schemas generated by a standard-library generator in `cssa/wire`'s tests (reflection over the DTOs), whose imports X3's `TestCSSAImportBoundaries` checks | `sentAt` renamed `sentAT` in a DTO; one A.4 bound dropped from the generated schema; the canonical form built by sorting keys instead of `jsontext.Value.Canonicalize`, so the committed vector differs; *record pass 5:* a scratch `fleet/cssa/wire` test file importing `github.com/google/jsonschema-go/jsonschema` FAILs `TestCSSAImportBoundaries`, naming the package; *record pass 9:* a member's `maxLength` changed in a scratch catalog document fails `scripts/check_catalog_schemas.py`; a payload type field renamed fails the document-members case |
| S10 | CS1 | `TestMonotonicDecreaseRejected` | a decreasing monotonic sum with an unchanged `startTime` stored |
| S11 | CS1 | `TestCrossSourceMergeNeedsSameHash` | the merge keyed by descriptor ID alone |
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
| S23 | CS1 (*record pass 9*) | `TestCatalogUnionRules`, one case per union rule; `TestCatalogUnionVectors`, the generic vector generator over a test document with facets, every failure printed `FAIL <case>` and the run going on | two overlapping variants accepted; an enum value no variant admits accepted; a member owned by two facets accepted; a dead variant accepted; *2026-12-19 (the MADR's section 3 and S23, tag cap raised from 4 to 5 for 0047's record pass 7, U47):* its tag-cap case, a facet of 5 tags accepted and one of 6 refused; plant: a facet of 6 tags accepted; *2026-12-19 (0047's record pass 8): the cap of 5 is now an owner ruling, "Keep the cap at 5 (Recommended)", the MADR's S23; the case and plant are unchanged* |
| S24 | CS1 (*record pass 9*) | `TestCatalogSchemasAdditiveSinceLastTag`, vacuous until a second CSSA tag holds a document, run on a scratch pair of documents for its plants | an `enum` value removed; a member made `false` in a variant; a `maxLength` lowered |
| L1 | CS1 | `TestHandlerSlogtest`, `TestReservedFields` | groups flattened, so `testing/slogtest` fails; an attribute `msg` overwrites the envelope; a zero `Record.Time` encoded as `0001-01-01T00:00:00Z` |
| L2 | CS1 (ingress case in CS2) | `TestRedactionEverySink`, `TestIngressReRedaction` (a planted secret per pattern) | the JWT pattern removed from the policy; the file sink handed a record before redaction; (CS2) ingress re-redaction skipped |
| L3 | CS1 | `TestStructuredTruncation` | the body cut through a UTF-8 sequence; the last step removed, so 32 attributes of 256 control characters exceed 16 KiB |
| L4 | CS1 | `TestStalledSinkIsolation` | all sinks written in sequence on one goroutine, so a stalled sink blocks the rest |
| L5 | CS1 (MagicTools' renderer in CS4) | `TestPresentationEscaping` | ESC (0x1b) passed through unescaped; `<script>` passed through raw |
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
| C1 | CS1 | `TestReadsAreSideEffectFree` | a `Snapshot` call triggers a sampler run |
| C2 | CS1 | `TestCollectorFailureReported` | a failed expensive collector reports 0 |
| C3 | CS1 (native on each OS) | `TestRuntimeSamplerUnsupportedOS` | macOS `process.memory.resident` reported as 0 |
| C4 | CS1 | `TestObservableInstrumentsOnSampler`, `TestNegativeAddIgnored` | the callback run on a read; a negative `Add` decreases the counter |
| B1 | CS1 | `TestManifestValidation` | `rate` on a gauge accepted |
| B2 | CS1 | `TestManifestScope` | a manifest naming another source's descriptor accepted |
| B3 | CS1 | `TestUnsupportedPanel` | an unknown panel type rendered as `stat` |
| B4 | CS1 | `TestDerivedSeriesOnce` | each panel computes its own error rate, `cancelled` in the denominator |
| P1 | CS1 (control-traffic case in CS2) | `TestLogStormReservations` | the ERROR reservation removed; drops counted only in total; (CS2) control and catalog traffic share the log budget |
| P4 | CS1 (collector case in CS2) | `TestCardinalityCaps` | series 2,001 accepted; entity 501 accepted |
| P6 | CS1 | `TestWindowBudget` | the window byte budget not checked |
| X1 | CS1 (extended to every later package) | `TestCSSANoImportSideEffects` | a package-level `os.Getenv` in `cssa`; an `init` that starts a goroutine |
| X2 | CS1 (exporter cases in CS2) | `TestShutdownOrdering` | admission closed before the flushers run; (CS2) an exporter's drain diagnostic refused at the closed gate |
| X3 | CS1 (extended in CS3) | `TestCSSAImportBoundaries` over `fleet/cssa/...`; from CS3, go-mcp-lib allowed in `cssamcp` only and `fleet/hfsc` in `hfsccssa` only | a scratch `fleet/cssa/query` file importing go-mcp-lib; a scratch `fleet/cssa/logs` file importing `fleet/hfsc`; a scratch `fleet/cssa` package importing an unnamed module (`github.com/dgraph-io/badger/v4`); each FAILs naming the package; *record pass 9:* a scratch `fleet/cssa/wire` test file importing jsonschema-go FAILs, while a scratch `fleet/cssa/internal/schema` file importing it passes |
| X4 | CS1 (race) | `TestEngineLifecycle` | a second concurrent `Run` allowed; `Emit` before `Run` dropped; a second `Close` returns an error |
| X5 | CS1 | `TestCSSANoImportCycle` | a scratch file in `cssa/internal/ring` importing `cssa` |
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
| A1 | CS2 | `TestCSSAHandshakeVectors` (C1 to C3, with 0044's V1 reproduced as the control) | one byte of `"cssa/1 server proof"` changed, so C1 differs; `expectedIntervalSeconds` left out of `T` |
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
| A12 | CS2 | `TestHelloMembersInTranscript` | `schemaHash` changed after the proofs were computed still verifies (A.9's own plant) |
| A13 | CS2 | `TestDashboardDiscoveryPointer` | a pointer naming a dead instance followed |
| A14 | CS2 | `TestCSSAProfileSelectionCredentialIndependent` | the selection depends on the role (a reader offering `logs` gets `["default"]`); the client accepts `result.profiles` unequal to its offer |
| A16 | CS2 | `TestHelloRoleFit`, `TestCSSAHandshakeVectors` | a producer hello with only `instanceId` usable; the interval encoded as `10.0`, and the vectors do not change |
| A17 | CS2 | `TestLogsAllowedInUsable` | `logsAllowed` left out of `usable` |
| A18 | CS2 | `TestUnknownGrantSameCodePath` (CSSA cases) | an early return for an unknown credential before the proof is computed |
| A19 | CS2 | `TestPreAuthQueueEvictOldest` (*record pass 7, 2026-12-18:* on CSSA's settings over PS's queue, 0044 G10, which PS tests with its own `TestPreAuthQueue`) | the newest connection refused when the queue is full; A.6's timers started at accept instead of the slot; no 10 s queue limit (*record pass 7:* each planted in a scratch copy of CSSA's settings or of PS's queue, never in the tree) |
| A20 | CS2 (native Windows for the DACL) | `TestRunFilesCreatedPrivate` | the file written and then `chmod`ed; an existing file overwritten (`O_EXCL` dropped) |
| A21 | CS2 | `TestControlSessionCap` | a third control session admitted; `busy` sent before the proof is verified |
| A22 | CS2 | `TestDiscoveryPointerContents` | the pointer written in place, with no rename; `controlCredentialPath` omitted |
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
191 of 191, with S22, S23, S24, Q30, Q31 and Q32). Three rows (O2, J2, Y5) are verified wholly by another record; five (Y2,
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
`Emit` half), S23 and S24 (64); Q30 to Q32.

Needs the move only (PR2); runs beside 0044's PS and P1 to P4. *Record pass 9:* and the owner's re-approval of the
MADR's record passes 8 and 9 and of this PLAN.

Steps:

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
X2, A7 and A9; L1, X1, X3, K4 at exit.

Starts after 0044's PS has landed (PR4).

Steps:

1. Re-ground 0044's `fleet/internal/{ipc,frame,handshake}` API as PS built it, and record it; a parameter CSSA needs
   that PS did not provide stops the phase ([Stop rules](#stop-rules)). *Record pass 7, 2026-12-18:* the admission
   queue is one PS provides (0044 row G10: a queue length and a queue wait in the listener's admission setting), so
   this step records it and the stop does not fire on it unless PS as committed lacks it.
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
`fleet/cssa/boundary_test.go` (scope extended); `scripts/plants/0046-cs2.json`. No file under `fleet/internal/`.

Hosts: the three hosts; `_windows.go` added, so the Windows laptop runs `./cssa/...` natively before any push (K4),
including A20's DACL and D5's pipe name; race on Linux for `./cssa/...`; `FuzzCSSAFrame` on this macOS machine; the
timer tests at `-race -count=50`.

Exit and stop rule: as above.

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

## Execution record

Passes are numbered as they run: `Phase <name>, pass <n> (<date>)`, each with the commands, exit codes and output that
verify it, the plants' `CAUGHT` lines, and a dated deviation entry for every departure from this PLAN.

*Re-approved 2026-12-19 with its MADR (owner: "Accept 0047; re-accept 0046 (Recommended)"). Status stays `proposed` until CS0 starts.*
