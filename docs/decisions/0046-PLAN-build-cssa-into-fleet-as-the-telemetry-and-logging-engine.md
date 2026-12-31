---
status: in-progress
date: 2026-12-30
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
- CSSA's own `fleet/v*` tag (row Y6) is published after CS3: ~~`fleet/v0.5.0`, after 0044 has tagged `fleet/v0.4.0` for
  G81 to G84~~ (row K6, owner ruling 2026-12-25; ~~`fleet/v0.4.0` if 0044's P5 has tagged `fleet/v0.3.0` first, otherwise `fleet/v0.3.0`~~). *Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* it is `fleet/v0.4.0`, one tag carrying 0044's G81 to G84 too.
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
| 4 | CS3, after CS2 and after 0044's P1 (`hfsccssa` imports `fleet/hfsc`); 0047's LV1 inside it, before the tag; then CSSA's tag: `fleet/v0.5.0`, after 0044's own `fleet/v0.4.0` for G81 to G84 (K6; ~~`fleet/v0.4.0` or `fleet/v0.3.0`~~) | 0044 Gate R, P5 and its `fleet/v0.3.0` and `fleet/v0.4.0` tags, before CS3's tag step (K2, K5, K6) *Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* one tag, `fleet/v0.4.0`, for CSSA and G81 to G84; no separate 0044 tag precedes it. |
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
| `scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py` | 0044's P5 (its eight packages) and CS3 (the public CSSA packages, generated from the tree, Y4, K7: 14 at the tag) | `PACKAGES` gains each engine's list; neither removes the other's |
| `scripts/fleet_boundary_check.py`, `scripts/fleet_boundary_check_test.py` | 0044's P5 and CS3 (`changelog-unreleased`, whichever lands first adds it), and the S4 change (B3's amendment and the release check) | The other of P5 and CS3 only calls the case. A case added under another name or interface is a deviation, not a reuse |
| `cmd/mcp-server-magictools/dashboard_views_ext.go`, `cmd/mcp-server-magictools/dashboard_views_mid.go` | 0025's Phase 6 (`cssa_sync` deleted, O2), then P6 (HFSC cards and keys removed, 0044 U3, I1), CS4 (~~the dashboard on the read API,~~ I2's check, I3's label renames), 0047's LV3 inside CS5 (the level dial) | CS4 rebases onto the tree without HFSC cards (K1). *Note 2026-12-30 (drafted; 0063 record pass 4):* CS4's dashboard step is superseded; I2's check is 0063's open row O16, LV3's dial its O17. *Note 2026-12-30 (0063 record pass 5):* O16 dropped I2's check and O17 moved the dial's view to 0063's redesign, so neither CS4 nor LV3 writes these files |
| `internal/client/lifecycle.go` | P6 (the handler deleted, `MCP_HFSC_ENDPOINT` added), CS4 (the rest of the LLM-trace path, Y9), CS5 (the CSSA and LLM spawn variables, `MCP_LOG_FILE` pointed at the legacy file, L20, and the child stderr adapter, L8) | CS4 and CS5 rebase onto the S4 change; CS5 keeps `MCP_HFSC_ENDPOINT` (`TestSpawnLogSignal`) |
| `cmd/mcp-server-magictools/main.go` | P6 (the boot reorder), CS4 (MagicTools' engine, host logging through `logs.Handler`, ~~the TUI dashboard on the read API~~ *superseded, note 2026-12-30, drafted: 0063 record pass 4*), CS5 (the primary-only collector; the process-wide `llmToken` retired, T10), 0047's LV2 and LV3 inside CS5 | CS4 and CS5 keep the reorder (`TestPrimaryBoundBeforeFirstSpawn`) |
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
| S8 | CS1 ~~(generator step after PR7)~~ (*record pass 5:* PR7 ruled, "Stdlib generator") | `TestSchemasMatchAppendixA`: the golden DTOs against Appendix A, the schema bundle keyed by `$id`, the schema hash, and RFC 8785's committed vector; *record pass 5:* the schemas generated by a standard-library generator in `cssa/wire`'s tests (reflection over the DTOs), whose imports X3's `TestCSSAImportBoundaries` checks | `sentAt` renamed `sentAT` in a DTO; one A.4 bound dropped from the generated schema; the canonical form built by sorting keys instead of `jsontext.Value.Canonicalize`, so the committed vector differs; *record pass 5:* a scratch `fleet/cssa/wire` test file importing `github.com/google/jsonschema-go/jsonschema` FAILs `TestCSSAImportBoundaries`, naming the package; *record pass 9:* a member's `maxLength` changed in a scratch catalog document fails `scripts/check_catalog_schemas.py`; a payload type field renamed fails the document-members case; *record pass 14, 2026-12-21:* `TestStoredRecordOptionalMembers`: `seq` required on the stored record; `childGeneration` a plain integer again, so every stored record, a producer's included, carries one; *amendment 2026-12-27 (CS3 pass 4, the MADR's S8 amendment; plants in `scripts/plants/0047-lv1.json` with U50's):* `TestControlAuditOptionalMembers`: `ttlSeconds` a plain `int` tagged `omitempty` again (an absent member encoded as 0), also caught by 0047's `TestAuditConstructors`; `refusedCode` tagged `omitempty` in place of `omitzero` |
| S10 | CS1 | `TestMonotonicDecreaseRejected` | a decreasing monotonic sum with an unchanged `startTime` stored |
| S11 | ~~CS1~~ CS2 (*2026-12-20, owner ruling "Move S11's test to CS2 (Recommended)"; CS1 pass 3:* in CS1 the local `Reader` has one source, so no code path merges sources; the test is written in CS2, where `collect` gives the gateway a reader over several sources; the row's outcome and plant are unchanged) | `TestCrossSourceMergeNeedsSameHash`; *record pass 30, 2026-12-24:* through the `*` series read (`fleet/cssa/collect`), with `TestSchemasMatchAppendixA` (S8) over the changed DTOs | the merge keyed by descriptor ID alone; *record pass 30:* `notMerged` left unset when the groups differ; `*` accepted with `derived`; *record pass 31, 2026-12-24:* `value` merged under `*`; a source's earlier instance read; *record pass 33, 2026-12-24:* each group's own descriptor, pinned and planted under D26 |
| S12 | CS1 | `TestFleetTemplatesNotRedefinable` | a source catalog's `rpc.server.duration` accepted over the template |
| S13 | CS1 | `TestRestrictedSchemaProfile` (*record pass 8, pending re-approval:* with its `pattern` cases, and `TestSchemaPatternMatch` for the payload cases; *record pass 9:* one case per rule of the MADR's catalog schema dialect, through `ParseSchema`, and the payload cases through jsonschema-go) | a schema with `$ref` accepted; a nested object field accepted; a 33-field schema accepted; *record pass 8:* a `pattern` rejected; ~~a `pattern` matched as a substring, so `[0-9a-f]{32}` accepts a 33-character value;~~ *(record pass 9, delta check, 2026-12-19: struck, as in the MADR's S13; substring matching is pass 9's standard meaning, and an unanchored pattern is refused by the pass 9 plant below)* a non-compiling `pattern` accepted; a non-matching payload stored; *record pass 9:* a draft-07 `$schema` accepted; `^[0-9a-f]{32}` (no `$`) accepted (*delta check:* on a member with `maxLength` above 32, so a 33-hex payload also passes jsonschema-go); *delta check:* an `enum` member without `maxLength` refused; `.` accepted in a pattern; a `format: date-time` member with no pattern accepted |
| S14 | CS1 | `TestBucketUpperBoundInclusive` | a value equal to a bound counted in the next bucket |
| S15 | CS1 | `TestResetAtBoundAndUnknownStart` | the reset at the bound not counted; an unknown-start reset differenced against the previous total |
| S16 | CS1 | `TestSpanTimeInvariants` | the 1 ms agreement check removed; `statusMessage` accepted with status `ok` |
| S17 | CS1 | `TestEventSchemaBoundedByConstruction` | the maximum computed at one byte per character instead of the six-byte `\u00XX` worst case, so a schema over 16 KiB is accepted |
| S18 | CS1 (collector case in CS2) | `TestEventCarriesNoAttributes` | `Emit` accepts an event with attributes; (CS2) the collector stores one instead of `invalid_record` |
| S19 | CS1 (ingress case in CS2) | `TestSchemaStringRedactionNeverLengthens` | a 6-byte match replaced by `[REDACTED]`, lengthening the string; redaction run before validation |
| S20 | CS1 (collector case in CS2) | `TestEnvelopeCaps` | a 65-byte `scope.version` accepted; an event `name` of `Tool.Completed` accepted |
| S21 | CS1 (collector cases in CS2) | `TestStateUpdateRules` | two producer updates within 1 s both sent; a payload of 4 KiB + 1 encoded accepted by `Emit`; (CS2) a revision equal to the stored one accepted; *record pass 36 (part (b) pass 5):* the collector's "4 KiB + 1 accepted" as one mutation loosening both `fleet/cssa/validate.go:388` and `fleet/cssa/internal/state/state.go:102`, against a payload of exactly 4,097 bytes; 0046-cs1's S21 case checked the same way |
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
| L11 | CS1; *record pass 26, 2026-12-23:* the test changes in CS2 part (a) pass 5 | `TestSeverityMapping` | the nearest-range-floor mapping, so `Info+2` maps to 9 |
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
| P1 | CS1 (control-traffic case in CS2) | `TestLogStormReservations`; *record pass 28:* `TestErrorReserveOnLogLaneOnly`'s log-lane case (`fleet/cssa/export`) | the ERROR reservation removed; drops counted only in total; (CS2) control and catalog traffic share the log budget; *record pass 28:* P14's "no reserve on the log lane" |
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
| W1 | CS2 | `FuzzCSSAFrame`, `TestCSSAFrameRejects` (*record pass 34, 2026-12-24:* its `"1.0"` and missing-`jsonrpc` cases; the fuzz's envelope and params property) | `RejectUnknownMembers` dropped; the depth-32 pre-scan removed; the ceiling checked after the body read; *record pass 34 (Deviation 11):* the version check dropped |
| W2 | CS2 | `TestNotificationProfile` | a client `cssa.changed` processed; `cssa.heartbeat` on a reader session processed; a batch dispatched element by element |
| W3 | CS2 | `TestSchemaHashWindow` (*record pass 30, 2026-12-24:* over `wire`'s `cssaProtocol` given the current hash and a synthetic previous one; the N−1 DTO half vacuous until CSSA's second tag, as S24's), `TestSchemaHashMismatch` | the previous release's hash refused (*record pass 30:* `preLookup` comparing the first accepted hash only); the hash checked after the credential lookup, so an unknown credential answers differently |
| W4 | CS2 | `TestRequestIDNonEmpty` | an empty string ID accepted |
| W5 | CS2 | `TestBatchSplitsAtEitherLimit` | the exporter closes batches at 256 records only; the collector accepts a 257-record batch |
| W6 | CS2 | `TestLogProfileSeparateSession` | log records multiplexed on the default session; the older log session kept when a second opens |
| W7 | CS2 | `TestLogBatchFlush` | an ERROR record waits for the 200 ms timer; each record carries its own `seq` |
| W8 | CS2 | `TestLogPipelineWindow` | a fifth append sent; `Emit` blocks when the window is full |
| W9 | CS2 | `TestLogPartialRejectionNotRetried` | rejected records retried |
| W10 | CS2 | `TestProfileMethodScoping` | `cssa.export` accepted on a log session |
| W11 | CS2 | `TestLogBurstDoesNotDelayTelemetry` | log appends written on the default connection, so heartbeats miss their cadence during a 10,000-record burst |
| W12 | CS2 | `TestLogResourceStampedByCollector`, `TestExportRefusesStoredMembers` | a log batch's `source` accepted and stored; `managedServer` on an export record accepted |
| W13 | CS2 (*record pass 28, 2026-12-23:* its burst 4,200 records, past the default lane's 4,096, P14) | `TestProducerReportsGapReasons` | a coalesced `seq` not reported, so readers see `unknown`; a range reported twice |
| W14 | CS2 | `TestAuthLimitsHeartbeatSeconds` | a log session's `heartbeatSeconds` set to the interval, and the exporter heartbeats on it |
| W15 | CS2; *record pass 26:* the test fixed in part (a) pass 5 (it waits for `gapsSince`; assertions unchanged) | `TestLogGapsOnlyAppend` | no gaps-only append sent after a trailing shed; an append with both `records` and `gaps` empty accepted |
| W16 | CS2 | `TestLogEntryCorrelationMembers` | `sessionId` dropped on the log channel |
| W17 | CS2 | `TestProducerGapEdges` | a range including a `seq` of the same batch accepted; a gaps-only range reaching `firstSeq` accepted; a later report removes records already accepted |
| A1 | CS2 | `TestCSSAHandshakeVectors` (C1 to C3, with 0044's V1 reproduced as the control); *2026-12-22 (MADR record pass 22):* the vectors of record pass 22, through the committed `handshake.Transcript`, CSSA's `Protocol.Extend` and `handshake.MAC` | one byte of `"cssa/1 server proof"` changed, so C1 differs; `expectedIntervalSeconds` left out of `T`; *2026-12-22:* X spliced in before the result's members (the superseded order), so C1's TH is `f3786f25…`; *record pass 23, 2026-12-22:* `TestHandshakeLabelsDistinct` (`fleet/cssa/wire`; 0044 G35): a CSSA label set to `"hfsc/1 server proof"`; a CSSA label left empty |
| A2 | CS2 | `TestCredentialFromEnvUnsets` | `os.Unsetenv` removed; a malformed value echoed in the error |
| A3 | CS2 | `TestSourceBindingStamp` | records stamped with the claimed `serviceName` |
| A4 | CS2 | `TestInstanceIdBoundAtHello` | a record's `instanceId` not compared with the bound one |
| A5 | CS2 | `TestPeerPIDDiagnosticOnly` | a peer PID that is not the spawned child refused |
| A6 | CS2 | `TestRoleFromCredential`, `TestRoleScoping` | the role read from a hello member; a reader's `cssa.export` accepted; a control session's `cssa.records.read` accepted |
| A7 | CS2 (the gateway's exit path in CS5) | `TestCredentialRevokedOnExit` (*record pass 34, 2026-12-24:* `Revoke` takes a context; its bound is A38's) | revocation leaves sessions open; (CS5) the child-exit path skips revocation |
| A8 | CS2 | `TestNoFallbackCarrier` | on an authentication failure the exporter falls back to a loopback socket |
| A9 | CS2 (the gateway's taps in CS5) | `TestCSSACredentialCanaryAbsent` (trace level, as 0044 A5) | the secret formatted raw into an error message; a frame tap that logs before redaction |
| A10 | CS2 | `TestProducerReconnectsBeyondFour`, `TestReconnectLimitBeforeEviction` | A.6's four-session cap kept; the live session evicted before the rate check; a refused attempt counted |
| A11 | CS2 | `TestConcurrentReaderSessions` | newest-wins applied to readers; a ninth reader admitted |
| A12 | CS2 | `TestHelloMembersInTranscript` | `schemaHash` changed after the proofs were computed still verifies (A.9's own plant); *2026-12-22:* `Extend` returning X without `instanceId` |
| A13 | CS2 | `TestDashboardDiscoveryPointer` (*record pass 30:* with A31 to A34's cases) | a pointer naming a dead instance followed (*record pass 30:* a free `LOCK` judged live) |
| A14 | CS2 | `TestCSSAProfileSelectionCredentialIndependent` | the selection depends on the role (a reader offering `logs` gets `["default"]`); the client accepts `result.profiles` unequal to its offer (*2026-12-22:* `[]` for `["default"]`, as the pass 1 probe saw; the package rows are 0044's G38 and G39) |
| A16 | CS2 | `TestHelloRoleFit`, `TestCSSAHandshakeVectors` | a producer hello with only `instanceId` usable; the interval encoded as `10.0`, and the vectors do not change (*2026-12-22:* the recomputed vectors, in X's member 3) |
| A17 | CS2 | `TestLogsAllowedInUsable` | `logsAllowed` left out of `usable` |
| A18 | CS2 | `TestUnknownGrantSameCodePath` (CSSA cases) | an early return for an unknown credential before the proof is computed |
| A19 | CS2 | `TestPreAuthQueueEvictOldest` (*record pass 7, 2026-12-18:* on CSSA's settings over PS's queue, 0044 G10, which PS tests with its own `TestPreAuthQueue`) | the newest connection refused when the queue is full; A.6's timers started at accept instead of the slot; no 10 s queue limit (*record pass 7:* each planted in a scratch copy of CSSA's settings or of PS's queue, never in the tree) |
| A20 | CS2 (native Windows for the DACL) | `TestRunFilesCreatedPrivate` (*record pass 34, 2026-12-24:* its Windows directory leg, an existing run directory with an inherited DACL) | the file written and then `chmod`ed; an existing file overwritten (`O_EXCL` dropped); *record pass 34 (Deviation 11):* on Windows, the existing directory's DACL check removed; *its delta review (`TestRunDirDACLRefused`):* the SID check alone removed; the entry count alone removed |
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
| D7 | CS2 (*record pass 36:* part (b) pass 5) | `TestClockSkew`, `TestReplayedOutboxNotSkewed` | skew compared on each record's `time`, so a replayed outbox is flagged; *record pass 36:* the ring header's flag never set; a skewed sample placed by its own `time` |
| D8 | CS2 (*record pass 36:* part (b) pass 5) | `TestLateSamples` (`internal/window`, `cssa`, `collect`) | a late sample placed into a closed bucket; *record pass 36:* a refused sample moving the series' previous sample; the count never incremented; the bucket before the newest treated as closed |
| D9 | CS2 | `TestBusinessUnaffectedByTelemetry` | `Emit` blocks when the exporter queue is full, so a tool call stalls |
| D10 | CS2 | `TestCoalesceOnlyUnsent` | a sent batch rewritten on replay; `sentAt` not re-stamped |
| D11 | CS2 | `TestIdleProducerStaysLive` | an interval of 1 accepted at hello; the idle heartbeat sent at a fixed 30 s |
| D12 | CS2 (*record pass 36:* the expiry leg in part (b) pass 5) | `TestRespawnContinuity`, `TestSourceStoppedVsUnavailable` | a respawn opens a new ring; an intentional stop shown `unavailable`; *record pass 36:* the sweep never run; a current instance's series swept; the window kept after the sweep; the kept descriptor not pruned at the sweep; *record pass 37, 2026-12-24 (Deviation 14):* `TestSweepAtMostEvery10s` (`fleet/cssa`) and the expiry leg's window bytes; the 10 s guard removed; the guard's bound inclusive; `window.Store.Drop` not releasing its bytes |
| D13 | CS2 | `TestGatewayRingCapEviction`; *record pass 30, 2026-12-24:* `TestRingTrim` (`fleet/cssa/internal/ring`) | the smallest ring trimmed first; an error partition trimmed; *record pass 30:* `Trim` evicting the newest; `Trim` evicting from the error partition; `Trim` not recording runs (*record pass 31, 2026-12-24:* D25's one exception and D27's run bytes are pinned by their own rows) |
| D14 | CS2 | `TestSourceStatusSkewed` | `Skewed` stays true after a later batch within 5 s |
| D15 | CS2 | `TestDedupPerInstance` | the window keyed without `instanceId`, so a respawn's `seq` is `too_old`; the hash taken over the frame, so a re-stamped replay is a conflict |
| P2 | CS2 (dial cases in CS3, with 0047's LV1); *record pass 26:* built in part (a) pass 5, with P11, P12 and P13 | `TestAdaptivePressurePolicy`, `TestPressureComposesWithDial` | shedding before DEBUG admission is lowered; the policy not restored after recovery; (CS3) the dial's floor wins under pressure; a dial that ended during the pressure is restored at recovery. *Record pass 25, 2026-12-22:* the DEBUG step is P9's floor in `logs.Handler`; `TestAdaptivePressurePolicy` ~~waits for P11 and P12~~ is built in CS2 part (a) pass 4 with P11's and P12's cases (ruled the same day) |
| P3 | CS2 | `TestPerSourceFairness` | one ingress budget shared by every source |
| P5 | CS2 | `TestSlowReader` | a lagging subscription blocks the producer; `resnapshot` never set |
| P7 | CS2 | `TestReaderCaps` | a seventeenth subscription accepted |
| P9 | CS2 part (a) pass 4 (*record pass 25, 2026-12-22*); *record pass 26, 2026-12-23:* `Handle` reverted to check both in pass 5 | `TestHandlerPressureFloor` (`fleet/cssa/logs`), `TestFloorRecordsNeedNoGap` (`fleet/cssa/export`) | `Handle` without the floor check; the louder of the two floors taken; the pressure floor copied as a value at construction; a floored record counted in `cssa.log.records`; *record pass 26:* `Handle` without the handler's level check |
| P10 | CS2 part (a) pass 4 (*record pass 25*; 0047's LV1 keeps its own map rows) | via P9 | P9's |
| P11 | ~~CS2 part (a) pass 4~~ CS2 part (a) pass 5 (*record pass 25*; ~~**open**~~ ruled the same day; *record pass 26:* the event's fields) | `TestAdaptivePressurePolicy` (`fleet/cssa/export`) | recovery at the high-water mark (no hysteresis); high water at 50 %; the floor raised by the default lane's queue; *record pass 26:* `shedding` taken from the high-water mark instead of the full queue; `exportIntervalSeconds` read from the log lane's cadence |
| P12 | ~~CS2 part (a) pass 4~~ CS2 part (a) pass 5 (*record pass 25*; ~~**open**~~ ruled the same day) | `TestAdaptivePressurePolicy`, its frequency cases | the cadence doubled on the log lane; no cap (60 s reached); the cadence not reset at recovery; the cadence stepped without the event |
| P13 | CS2 part (a) pass 5 (*record pass 26, 2026-12-23*) | `TestPolicyEventRegistration` (`fleet/cssa/export`) | `New` without the registration, so the event is refused as having no registered schema; a conflicting document ignored; the same document treated as a conflict |
| D16 | CS2 part (a) pass 4 (*record pass 25*) | `TestUpstreamIsDefaultSession` (`fleet/cssa/export`) | the default-lane guard dropped at connect; `Upstream` read from the log lane |
| D17 | CS2 part (a) pass 4 (*record pass 25*) | `TestExpectedIntervalWholeSeconds` (`fleet/cssa/export`) | the interval rounded to whole seconds and accepted; the whole-second check removed |
| D18 | CS2 part (a) pass 4 (*record pass 25*; ~~**open**~~ ruled the same day) | `TestLastExportSuccessIsDefaultSession` (`fleet/cssa/export`) | the store at `lane.go:574` on either lane, as built at pass 3 |
| D19 | CS2 part (a) pass 6 (*record pass 27, 2026-12-23*) | `TestNoBusyWaitWithoutSession` (`fleet/cssa/export`) | the export tick counted with no session; the log flush timer counted with no session; the default lane judged at its tick with no session |
| D20 | CS2 part (a) pass 6 (*record pass 27*) | `TestCatalogPutDeadline` (`fleet/cssa/export`) | the call waits with no deadline; a 20 s deadline |
| D21 | CS2 part (a) pass 6 (*record pass 27*) | `TestLostBeforeInstallKeepsUnavailable` (`fleet/cssa/export`) | `onLost` sets `connecting` for any session |
| X9 | CS2 part (a) pass 6 (*record pass 27*) | `TestShutdownReturnsByItsContext` (`fleet/cssa/export`) | the drain waits for the sender before it closes the session (pass 5's order); the session being opened is not closed by the drain |
| P14 | ~~**open** (*record pass 27*): not built until it is ruled~~ CS2 part (a) pass 7 (*record pass 28, 2026-12-23*) | `TestErrorReserveOnLogLaneOnly` (`fleet/cssa/export`) | the reserve applied on the default lane (pass 6's `enqueue`); no reserve on the log lane |
| D22 | CS2 part (a) pass 7 (*record pass 28*) | `TestNoBusyWaitWithSession` (`fleet/cssa/export`), its heartbeat case | the heartbeat's wake counted with a request in flight (pass 6's code); the heartbeat's wake never counted |
| D23 | CS2 part (a) pass 7 (*record pass 28*) | `TestNoBusyWaitWithSession`, its flush cases | the flush's wake counted with no room (pass 6's code); room counted in records only; the flush's wake never counted |
| D24 | CS2 part (a) pass 8 (*record pass 29, 2026-12-23*) | `TestLogRecordWithScopeShed`, `TestLogShedNeedsNoOutboxRoom` (`fleet/cssa/export`) | the shed test without the scope's bytes (pass 7's condition); room ignores the shed |
| A30 | CS2 part (a) pass 4 (*record pass 25*) | `TestExporterOptionsFromEnvNeedsBoth` (`fleet/cssa`) | only one present returns `(nil, false, nil)`; the pair check moved before `CredentialFromEnv` |
| S31 | CS2 part (b) pass 2 (*record pass 30, 2026-12-24*) | `TestIngressMatchesEmit`, `TestIngressGate` (`fleet/cssa`); `TestStoresGateUnforgeable` extended | `Check` through a copy of `validate` that skips S18's attributes check; `PutCatalog` without the pattern-less documents; `OpenIngress` without its `Valid` guard; `Store` accepting a zero `Checked`; *record pass 31, 2026-12-24 (with `TestIngressConcurrent`, `-race -count=50`, and the new `TestIngressGate` and `TestIngressMatchesEmit` legs):* `Check` and `Store` gated on `lc`; `OpenIngress` accepting `*`; the `Ingress`'s lock removed |
| A31 | CS2 part (b) pass 2 (*record pass 30*) | `TestInstanceLockAbsent` (`fleet/cssa/collect`; *record pass 31:* the start's leg on a `LOCK` that `Run` cannot take, A36 covering the wait) | an absent `LOCK` judged live; `collect` starting on an engine with no `LOCK` |
| A32 | CS2 part (b) pass 2 (*record pass 30*) | `TestInstanceLockHeld` (`fleet/cssa/collect`) | a held `LOCK` judged dead |
| A33 | CS2 part (b) pass 2 (*record pass 30*) | `TestInstanceLockStale` (`fleet/cssa/collect`) | a free `LOCK` judged live by its presence; the probe's lock kept |
| A34 | CS2 part (b) pass 2 (*record pass 30*; `-race -count=50`) | `TestInstanceLockConcurrent` (`fleet/cssa/internal/lock`, `fleet/cssa`; *record pass 31, 2026-12-24:* through `internal/lock`'s step hook, and a Windows leg on the Windows laptop) | `LOCK` renamed before it is locked (*record pass 31:* caught at the step hook); the `LOCK` released before the flushers run; *record pass 31:* on Windows, the `LOCK` left locked when the remove fails; *record pass 33, 2026-12-24 (Deviation 10):* the 50-cycle leg's prober probes under a mutex, under which each cycle clears the running directory before its remove, and the leg repeats `-count=50` on the Windows laptop; no plant is added (the fix is to the test's own synchronisation; the unsynchronised leg's failure is pass 3's Windows log) |
| A35 | CS3 (*record pass 30*) | `TestDeadInstanceReclaimed` (`fleet/cssa`) | a locked instance removed; an instance with only `LOCK.new` removed; the temp-fallback directory left behind; an `endpoint` outside the temp directory followed; *record pass 31, 2026-12-24:* a directory left by a refused Windows remove skipped (its leg on the Windows laptop) |
| D25 | CS2 part (b) pass 2 (*record pass 30*) | `TestEvictionRunsBounded` (`fleet/cssa/internal/ring`; *record pass 31, 2026-12-24:* with an error-class leg) | the cap removed; the floor not raised; *record pass 31:* the error partition left untouched when a run is dropped |
| S32 | CS2 part (b) pass 2 (*record pass 31, 2026-12-24*) | `TestIngressStoresGate` (`fleet/cssa`), `TestGatewayReaderSources` (`fleet/cssa/query`); `TestStoresGateUnforgeable` extended | `(*Ingress).Stores` without its `Valid` guard; the gateway reader answering every named source from the first store; `Descriptor` returning the engine catalog's hash |
| S33 | CS2 part (b) pass 2 (*record pass 31*) | `TestIngressGate`, its foreign and reused `Checked` legs (`fleet/cssa`) | `Store` without the owner check; the use mark held per copy |
| A36 | CS2 part (b) pass 2 (*record pass 31*; `-race -count=50`) | `TestCollectWaitsForLock` (`fleet/cssa/collect`, with A34's step hook) | `collect` reading the lock state once without waiting; `LockReady` closed before the lock is taken |
| A37 | CS2 part (b) pass 2 (*record pass 31*) | `TestProbeOpenFailsLive` (`fleet/cssa/collect`; its Windows leg on the Windows laptop) | a failed open judged dead; a failed open returned as an error |
| D26 | CS2 part (b) pass 2 (*record pass 31*) | `TestIngressCloseKeepsStores`, `TestIngressDescriptorReplacedOnRespawn` (`fleet/cssa`) | `Close` releasing the stores at once; a reopen within the hour making new rings; the replacement accepted from the same instance; the replacement refused from a new instance; *record pass 33, 2026-12-24 (Deviation 10; `TestIngressDescriptorReplacedOnRespawn`'s own-descriptor and kept-and-dropped legs, `TestGatewayHashWithoutDescriptor` in `fleet/cssa/query`):* a group read with the source's current descriptor; a kept descriptor never dropped; a hash with no descriptor read under the current descriptor; *record pass 34 (Deviation 11; the leg for the prune of a hash current again):* the prune's second condition removed |
| D27 | CS2 part (b) pass 2 (*record pass 31*) | `TestGatewayCapCountsRuns` (`fleet/cssa/collect`) | `RunBytes` left out of the total; `RunBytes` not lowered when runs are pruned |
| S34 | CS2 part (b) pass 3 (*record pass 32, 2026-12-24*) | `TestGatewayDerivedSeries` (`fleet/cssa/query`); `TestIngressStoresGate` extended (`fleet/cssa`) | `Manifests` returning the engine catalog's manifests, not the source's; the gateway's derived read answering 3010 again; `Manifests` returning the catalog's own slice |
| A38 | CS2 part (b) pass 3, the review's fixes (*record pass 34, 2026-12-24*; `-race -count=50`) | `TestSlowPeerCloseBounded` (`fleet/cssa/collect`, `testing/synctest`) | `Shutdown`'s notifies one at a time on its goroutine; `Revoke`'s the same; `supersede` waiting for the older session's notify; the close at the context's end removed |
| A39 | CS2 part (b) pass 3, the review's fixes (*record pass 34*; `-race -count=50`) | `TestIdleReaderClosed` (`fleet/cssa/collect`, the engine's fake clock; *record pass 35:* the reader's `cssa.closing` `idle`) | a frame not counted as activity; a reader exactly 30 s idle kept; the idle close removed; *record pass 35 (Deviation 12):* the close sent with no `cssa.closing`; `cssa.closing` sent with reason `shutdown` |
| D28 | CS2 part (b) pass 3, the review's fixes (*record pass 34*; `-race -count=50`) | `TestIngressPruneWaitsForStore` (`fleet/cssa`, `testing/synctest`) | `PutCatalog` scanning and pruning without the store lock |
| S35 | CS2 part (b) pass 5 (*record pass 36, 2026-12-24*) | `TestSnapshotStoredRecords` (`fleet/cssa/collect`), `TestLatestRecordBudget` (`fleet/cssa`), `TestSnapshotLocal` (`fleet/cssa/query`) | the wire snapshot answering 3010 again; an element built from the state store with no stored members; a refused late sample replacing the series' record; `LatestBytes` left out of D27's total; a new key over the budget accepted |
| S36 | CS2 part (b) pass 5 (*record pass 36*) | `TestGatewayNamedReadStoredHash` (`fleet/cssa/query`; a wire leg in `fleet/cssa/collect`) | the named read with the source's current descriptor; a hash with no descriptor read under the current descriptor |
| A40 | CS2 part (b) pass 5 (*record pass 36*; `-race -count=50`) | `TestIdleControlClosed` (`fleet/cssa/collect`, the engine's fake clock) | control sessions exempt from the idle close; a control session exactly 60 s idle kept; a control session closed at 30 s; the close sent with no `cssa.closing` |
| W18 | CS2 part (b) pass 5 (*record pass 36*) | `TestLogsAppendSeqBound` (`fleet/cssa/collect`) | the bound check removed; the check off by one |
| D29 | CS2 part (b), the trim fix pass (*record pass 37, 2026-12-24*; Deviation 14; `-race -count=50`) | `TestGatewayTotalTrimmed` (`fleet/cssa/collect`, the wire; a concurrent leg); *delta review, 2026-12-24 (D13's recomputed share):* `TestGatewayTrimUntrimmable` | the trim's call removed from `ingest`; `LatestBytes` left out of the trim's total; *delta review:* the trim returning when a ring frees nothing; the share fixed at the first pass |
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
| Y4 | CS3 | `ci_contract_check.py` exit 0 with its fleet cases unchanged; `fleet_consumer_smoke.py` case `consumer-build` with the public CSSA packages generated from the tree in `PACKAGES` (K7: 14 at the tag, `cssa/export` among them) | one CSSA package dropped from the consumer's imports, `FAIL consumer-build` (0048 G7's plant, extended); `working-directory: fleet` removed from a fleet step fails its contract case (0048 G11) |
| Y6 | CS3 (tag step; `fleet/v0.5.0`, K6) | with `<tag>` the tag as a parameter: 0048 section 7's P2 evidence (two `ls-remote` lines; the proxy's `go list -m`; `fleet_consumer_smoke.py --version <tag>`, `consumer-tagged` ok); a Python read that `fleet/CHANGELOG.md` has the `<tag>` heading naming the orchestrator change (*record pass 8:* and 0047's `collect` API); K2's case; `changelog-source` ok | `--version fleet/v0.9.9` fails in resolution (0048's); a scratch CHANGELOG with no heading for `<tag>` fails the read; *record pass 8:* a scratch entry without 0047's `collect` API fails the read; a scratch entry repeating the phrase, `FAIL changelog-source` *Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* `<tag>` is `fleet/v0.4.0`. |
| Y7 | CS3 | `TestToolCallSignals` and `TestObservationSlotNotReplaced` (T2) at the core version `fleet/go.mod` requires; the pinned build: `cssamcp` built in a scratch copy whose `fleet/go.mod` is set to go-mcp-lib `v0.1.0` (`GOWORK=off`), exit 0 | a `cssamcp.Install` that replaces an installed observer fails `TestObservationSlotNotReplaced`; a scratch `cssamcp` file calling `mcp.ResourceLinkResult` fails the pinned `v0.1.0` build, whatever `fleet/go.mod` requires |
| K2 | CS3 (tag step) | `fleet_boundary_check.py --case changelog-unreleased --version <tag> --engine cssa`, the one engine-agnostic case pinned in 0044's PLAN (row K2 there): every `fleet/hfsc` package directory in the tag's tree is named in the `<tag>` entry's "unstable, unreleased" list; whichever of 0044's P5 and CS3 lands first adds it with `fleet_boundary_check_test.py` cases for both engines, red first; the other only calls it | `--engine cssa`: a scratch entry omitting one present `fleet/hfsc` package, `FAIL changelog-unreleased`; a missing or unknown `--engine`, `FAIL changelog-unreleased` naming the option; control: a scratch tree with no HFSC package and an empty list passes |
| K5 | CS3 (tag step) | `test_changelog_unreleased_skips_released` (`scripts/fleet_boundary_check_test.py`): an earlier entry that released `fleet/hfsc` leaves an empty list passing `--engine cssa`; an earlier entry that listed it only as unstable keeps it demanded | the released filter removed |
| K6 | CS3 (tag step) | Y6's evidence with `--version fleet/v0.5.0` | a scratch CHANGELOG whose CSSA entry repeats HFSC's G81 to G84 bullets fails the read *Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* run with `--version fleet/v0.4.0`; the one entry holds HFSC's G81 to G84 bullets by design, so the plant no longer applies. |
| K7 | CS3 | `test_cssa_packages_generated_from_tree`, `test_tree_packages_scratch`, `test_changelog_names_every_public_cssa_package`; `consumer-build` imports each of the 14 | the `internal` filter removed; the walk stopped at depth one; the hand list restored without `cssa/export` |
| K8 | CS3 | `TestDeadInstanceReclaimed` (extended; Windows leg on the laptop) | `RemoveAll` restored; the age guard removed; the self-skip removed |
| K9 | CS3 | `TestPointerRenameRetries` (extended; Windows leg on the laptop) | the share flag dropped |
| K10 | CS3 | `TestInjectWritesVersion2` (the `Success` x `isError` table); `TestOutcomeSignalFromMetaOnly` (extended); `TestInjectConfidenceIntentMembers`; `TestInjectIntentContextCap`; `TestIntentContextNeverLogged` (`fleet/cssa`); `TestDenyListIntentContext` (`fleet/cssa/redact`) | `Inject` restored to the version 1 body; `Middleware` replacing a `v: 2` value; `Success` false with `isError` true mapped to `empty`; `isError` ignored; the 256-byte cap removed or cut mid-rune; NaN `confidence` written; `SetOutcome` writing `intent_context`; `intent_context` removed from `denyList`; `intent_context` copied into a record attribute or log message |
| K11 | CS4 (and 0057) | ~~`TestMagicToolsMeasurementInventory` holds no `learning_*` field; 0057's `TestMetricsRegistered` is 0057's~~ *2026-12-26:* `TestMagicToolsMeasurementInventory` lists every `learning_*` field the tree holds (CS4, if 0057 has landed); 0057's PLAN maps them into the inventory and runs the same test (0057, if CS4 has landed); 0057's `TestMetricsRegistered` is 0057's | a `learning_*` field in the snapshot with no inventory entry fails the inventory test |
| O2 | CS4; verified by 0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md (Phase 6) | 0025's `TestCSSAWorkerAndCssaSyncDeleted`, green before CS4's first CSSA commit; CS4 adds no writer to `CSSASyncOperations` | 0025's: `cssaWorker` restored in a scratch copy fails it |
| O4 | CS4 | `TestMagicToolsMeasurementInventory`: every snapshot and `self_check` field, E1 to E8 included, maps to a descriptor or a recorded retirement; no field outside CSSA is named "cssa" | a snapshot field added with no inventory entry; `cssa_offload` kept under its name |
| O6 | CS4 | `TestProxyProcessLocalOnly` | a `proxy` process's engine given an exporter |
| O7 | CS0 (search); CS4 (gate) | CS0: the read-only search of the sibling sources for `HFSC_LLM_TRACE`, counts per repository in the execution record; CS4: `TestNoLLMTraceDependencyAfterS4`, no Go file in the root module or `fleet/` writes an `HFSC_LLM_TRACE\|` message, and CS0's census found no producer or the owner ruled on each (PR11) | CS0 control: a scratch directory holding a file that writes `HFSC_LLM_TRACE\|` is found by the same search; CS4: a scratch `fleet/stdio` file writing an `HFSC_LLM_TRACE\|` log line fails the test |
| I1 | CS4 | `TestMagicToolsMeasurementInventory` (O4) on whichever tree CS4 starts from | a scratch snapshot field `cssa_hash` with no inventory entry fails it, on a tree with 0050's removal and on one without |
| I2 | CS4 | ~~`TestDashboardCSSAKeysProduced`: every `cssa_*` key a renderer reads is produced by the snapshot, and none is once O2 and I1 hold~~ *Note 2026-12-30 (0063 row O16, owner ruling, verbatim: "Drop them (Recommended)"):* dropped; O2's `TestCSSAWorkerAndCssaSyncDeleted` (0025) shows the deletion; no test catches a renderer left reading `cssa_sync` (accepted gap) | ~~a scratch renderer reading `cssa_sync` after its deletion~~ none |
| I3 | CS4 | `TestMagicToolsMeasurementInventory` (O4), extended with a search of non-test Go string literals outside `fleet/cssa` and the CSSA renderer for `CSSA` | a scratch dashboard label "CSSA Legacy Panel" |
| J1 | CS4 (extended in CS5); Phases 6 to 8 verified by 0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md | 0025's PLAN carries the 2026-12-15 amendment, Phases 12 and 13 marked superseded with a link here (`python3 scripts/check_records.py --check-all` resolves the links); ~~`TestDashboardLogsFromReadAPI` (CS4);~~ *(note 2026-12-30, 0063 O16, "Drop them (Recommended)": dropped; the log view moves to 0063's redesign)* `TestBreakerReadsPoolLedger` (T5) and `TestNoLegacyTelemetryPaths` (O3) in CS5 | ~~a scratch log view that reads the mmap ring fails `TestDashboardLogsFromReadAPI`;~~ T5's plant, a breaker fed by a parsed `token_spend`, fails T5 |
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
| A23 | CS5 | `TestSecondaryInstanceHasNoCollector`; *Note 2026-12-30 (0063 O24, "Own collector per server (Recommended)"):* covers MagicTools' instances only; a standalone server's own collector is tested by 0063's `TestStandaloneDashboardReadsOwnCollector` (RD5) | a secondary starts a collector; `ipc.ListenPrimary` moved back after `executeBootSequence` (K1's plant) |
| O1 | CS5 | `TestSingleIngestionPath` | a cut-over server also read through UDP |
| O3 | CS5 | `TestNoLegacyTelemetryPaths`, over Y10's internal list (the UDP server, the ring slog handler, the mmap ring) and Y9's | `internal/telemetry/udp_server.go` restored in a scratch copy |
| I4 | CS5 | `TestBreakerReadsPoolLedger` (T5) and `TestAuthFileCarriesNoLLMToken` (T10) on whichever tree CS5 starts from, with or without 0050's removal | T5's plant, a breaker fed by a parsed `token_spend`, fails on both trees |
| Y10 | CS5 | `TestNoLegacyTelemetryPaths` (O3): no non-test Go file names the UDP server, the ring slog handler or the mmap ring; `TestSpawnLogSignal` (L15): every orchestrated spawn still carries `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL` | `internal/telemetry/udp_server.go` restored in a scratch copy fails the first; a scratch spawn environment without `MCP_LOG_FILE` fails the second |
| K1 | CS5; the 0044 half verified by 0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md (P6, its L7) | `TestSecondaryInstanceHasNoCollector` (A23) and `TestSpawnLogSignal` (L15) at CS5; 0044's `TestPrimaryBoundBeforeFirstSpawn` on the S4 change's tree | `ipc.ListenPrimary` moved back after `executeBootSequence` fails 0044's L7 and this A23; a CS5 spawn environment built without `MCP_HFSC_ENDPOINT` fails L15 |
| K4 | every phase | 0048 PLAN H1's read over this PLAN's execution record: every `run-on-host` line names `--need` (*record pass 36:* or `--host <alias>`), none `--distro`; each phase that adds a `_windows.go` file has a `--need windows` run of its packages, exit 0, before its push | a scratch execution-record line with `--distro`; a scratch phase entry adding a `_windows.go` file with no `--need windows` run; *record pass 36:* a scratch line naming neither `--need` nor `--host`; each fails the read |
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
| Q24 | CS5 | via A23, A22 and L15; *Note 2026-12-30 (0063 O24, "Own collector per server (Recommended)"):* covers MagicTools' instances only; a standalone server's own collector is tested by 0063's `TestStandaloneDashboardReadsOwnCollector` (RD5) | each named row's |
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
191 of 191, with S22, S23, S24, Q30, Q31 and Q32; *record pass 13, 2026-12-20:* 193 of 193, with P8 (record pass 11) and C5; *record pass 23, 2026-12-22:* A28 and A29 added under CS2, and A27 decided with no test of its own; *record pass 31, 2026-12-24:* 248 decided rows, with S31 to S33, A31 to A37 and D25 to D27 mapped; *record pass 32, 2026-12-24:* 249 decided rows, with S34 mapped, and the collector rows placed in part (b)'s passes 3 and 4 (Deviation 9); *record pass 33, 2026-12-24:* 249 decided rows, D26, S11 and A34 amended (Deviation 10); *record pass 34, 2026-12-24:* 252 decided rows, with A38, A39 and D28 mapped, and W1, A7, A20 and D26 amended (Deviation 11); *record pass 35, 2026-12-24:* 252 decided rows, A39 amended (Deviation 12); *record pass 36, 2026-12-24:* 256 decided rows, with S35, S36, A40 and W18 mapped, and D7, D8, D12, S21 and K4 amended (Deviation 13); *record pass 37, 2026-12-24:* 257 decided rows, with D29 mapped, and D12 amended (Deviation 14); C9's test is mapped in CS1 follow-up 2's pass 2 table, not here). Three rows (O2, J2, Y5) are verified wholly by another record; five (Y2,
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
(0044 record pass 21), under the PS amendment. *Record pass 25, 2026-12-22 (owner rulings, verbatim: "Floor in
logs.Handler" and "Make them rows + tests (Recommended)"):* CS2 also builds P9, P10, D16, D17 and A30 (68); ~~P11, P12
and D18 are open, and P2's `TestAdaptivePressurePolicy` waits for P11 and P12.~~ *Same day (owner rulings, verbatim:
"75% high water, recover below 50% (Recommended)" and "Default session only (Recommended)"):* and P11, P12 and D18
(71), with P2's `TestAdaptivePressurePolicy`. *Record pass 26, 2026-12-23 (owner rulings, verbatim: "export.New registers it (Recommended)", "Fix the test (Recommended)" and "Handle checks both"):* and P13 (72); P2, P11 and P12 move from part (a) pass 4 to its pass 5, with P9's `Handle` reverted to check both, L11's test changed and W15's test fixed. *Record pass 27, 2026-12-23 (owner rulings, verbatim: "Pass 6: fix both + tests (Recommended)" and "Pass error class through"):* and D19, D20, D21 and X9 (76), in part (a) pass 6; ~~P14 is open and is not built until it is ruled.~~ *Record pass 28, 2026-12-23 (owner rulings, verbatim: "No reserve on the default lane (Recommended)" and "Rows + loop-count tests (Recommended)"):* and P14, D22 and D23 (79), in part (a) pass 7. *Record pass 30, 2026-12-24 (owner rulings, verbatim: "Gated ingress method in cssa (Recommended)", "Build lock; add ipc name setting (Recommended)", "All three as recommended (Recommended)" and "Record pass, then build all (Recommended)"):* and S31, A31 to A34 and D25, in part (b), with S11, W3, A13 and D13 amended, and 0044's G78 to G80 under its PS amendment 2; A35, the janitor, is CS3's (Deviation 7). *Record pass 31, 2026-12-24 (owner rulings, verbatim: "All three as recommended (Recommended)", "All three as recommended (Recommended)", "All as recommended (Recommended)" and "Confirm, count runs in the cap"):* and S32, S33, A36, A37, D26 and D27, in part (b), with S11, S31, A31, A34, D13 and D25 amended, and 0044's G80 amended; A35 stays CS3's, with a Windows leg (Deviation 8).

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
   - `cssa/internal/export` (*record pass 24, 2026-12-22:* `cssa/export`, public): the outbox with its record and byte caps, deadlines and jittered backoff, immutable sent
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
4. *Record pass 30, 2026-12-24 (Deviation 7):* part (b) also builds `(*Engine).OpenIngress` and `Ingress` in `cssa`, the collector's one path to validate, redact and store (S31); the instance `LOCK` in
   `fleet/cssa/internal/lock`, taken in `Run` and released in `Shutdown` (A31 to A34); `ipc.Config.EndpointName`, under 0044's PS amendment 2 (G78 to G80); `(*Ring).Trim` and the run cap in `fleet/cssa/internal/ring` (D13, D25); the series read's `source` `*` in `wire`, `query` and `collect`, with `fleet/cssa/wire/schema/1/` regenerated and the new schema hash (S11, S8); and `wire`'s unexported `cssaProtocol(accepted []string)` (W3).
5. *Record pass 32, 2026-12-24 (Deviation 9):* the rest of part (b) is built in two passes. Pass 3: the listener, the handshake server, credentials and sessions: S9; W1 (with `FuzzCSSAFrame`), W2, W4, W10; A3 to A7, A10, A11, A17 to A21, A24 to A26, A28, A29; S34 (new); the collector halves of A9 (the frame tap), A14, A16, D11, W6 and W14; the unfinished halves of W3 (`TestSchemaHashMismatch`), A31 (`TestInstanceLockAbsent`, the collector's start) and A36 (`TestCollectWaitsForLock`, with its `-race -count=50`). Pass 4: the method handlers, dedup, the run files, discovery and restart: W12, W17; A13, A22, A32, A33, A37; D1 to D3, D5 to D8, D12, D14, D15; P3, P5, P7; the collector halves of S18 to S22, L2, P4, W5, W13 and W15 (the cases at the collector's ingress); the unfinished half of S11 (the wire read of `*`). Each is a fresh agent.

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
added. `fleet/go.mod` and `fleet/go.sum` change only by a re-tidy after a rebase (Y2). *Record pass 24, 2026-12-22
(owner ruling, verbatim: "Public cssa/export package (Recommended)"; MADR section 2, A.7, row X5):* ~~`fleet/cssa/internal/export/**`~~
becomes `fleet/cssa/export/**`, a public package that imports `cssa` and `wire`; `fleet/cssa/engine.go` gains the gated
`AttachExporter` (the hand-off after the sinks, the start at `Run`, step 3's drain and `Health.Upstream`), and
`fleet/cssa/internal/core/core.go` the `Exporter` interface it takes and the engine's clock in `Stores`. No other
`fleet/cssa` file outside part (a)'s list changes for it. *Record pass 25, 2026-12-22 (row P9):*
`fleet/cssa/logs/logs.go` (`Enabled` and `Handle` read the engine's floor) and a test file beside it,
`fleet/cssa/internal/core/core.go` (`AdmissionFloor` and `Stores.Floor`) and the engine file that makes `Stores`. No
other `fleet/cssa/logs` file changes.
*Record pass 30, 2026-12-24 (owner rulings, verbatim: "Gated ingress method in cssa (Recommended)", "Build lock; add ipc name setting (Recommended)" and "All three as recommended (Recommended)"; Deviation 7):* part (b) also changes `fleet/cssa/engine.go` (`OpenIngress`; the `LOCK` taken in `Run` and released in `Shutdown`; `validate` and `ingest` taking the catalog and stores they act on), `fleet/cssa/catalog.go` (a per-source catalog; the pattern-less documents resolved at put), `fleet/cssa/validate.go` and `fleet/cssa/internal/core/core.go` (the per-source stores and the lock's state behind the gate); adds `fleet/cssa/ingress.go` (`Ingress`, `Checked`, `Stamp`) and `fleet/cssa/ingress_test.go`, and `fleet/cssa/internal/lock/**` (`lock_unix.go`, `lock_windows.go` and their tests); changes `fleet/cssa/internal/ring/ring.go` and `ring_test.go` (`Trim`, `MaxRuns`, `Stats.RunsDropped`), `fleet/cssa/wire/protocol.go` (the seam), `fleet/cssa/wire/dto.go` with `fleet/cssa/wire/schema/1/**` regenerated, and `fleet/cssa/query/series.go` and `query.go` (`*`, `NotMerged`); and, under 0044's PS amendment 2, `fleet/internal/ipc/ipc.go`, `listen_unix.go`, `listen_windows.go` and their tests. `fleet/cssa/boundary_test.go` gains `OpenIngress` in `TestStoresGateUnforgeable`. No other file outside part (b)'s list changes for these rows.
*Record pass 31, 2026-12-24 (Deviation 8):* part (b) also adds `fleet/cssa/query/gateway.go` (`NewGatewayReader`) and `gateway_test.go`; `fleet/cssa/internal/core/core.go` gains `Stores.Source`, `Descriptor`, `LockReady` and `LockErr`; `fleet/cssa/ingress.go` gains `(*Ingress).Stores`, the `Checked`'s binding, the `callersClosed` gate, the name checks, the kept stores (D26) and `PutCatalog`'s instance; `fleet/cssa/internal/lock` gains its unexported step hook; `fleet/cssa/internal/ring/ring.go` gains `RunCost`, `Stats.RunBytes` and the cap's eviction of both partitions; `fleet/cssa/boundary_test.go` gains `(*Ingress).Stores` and `NewGatewayReader` in `TestStoresGateUnforgeable`; and, under 0044's PS amendment 2, `fleet/internal/ipc/ipc.go` reserves `hfsc` and `broker`. No other file outside part (b)'s list changes for these rows.
*Record pass 32, 2026-12-24 (Deviation 9; owner ruling, verbatim: "Accept both; amend the record (Recommended)"):* part (b)'s Files also list `SetStepHookForTest` (the exported setter of `fleet/cssa/internal/lock`'s unexported step hook, importable by `fleet/cssa` packages only), `fleet/cssa/export_test.go` and `fleet/cssa/lock_test.go`; `fleet/cssa/internal/lock/**` is spelled with the standard library's `syscall`, not `golang.org/x/sys` (X3 unchanged). S34 ("Add Stores.Manifests (Recommended)") adds `Stores.Manifests` to `fleet/cssa/internal/core/core.go`, sets it in `fleet/cssa/ingress.go` and the engine's `Stores`, changes `fleet/cssa/query/gateway.go` (the named-source derived read) and adds `TestGatewayDerivedSeries` to `fleet/cssa/query/gateway_test.go`.
*Record pass 33, 2026-12-24 (Deviation 10; owner rulings, verbatim: "Read each group with its own descriptor (Recommended)" and "Fix the test; add the file (Recommended)"):* part (b)'s Files also list `fleet/cssa/query/derived.go` (S34's derived read shared with the local reader, `derivedSource`; pass 3's finding 1); gap b changes `fleet/cssa/catalog.go` (the kept descriptors, `descriptorAt`, the prune), `fleet/cssa/ingress.go` and `fleet/cssa/engine.go` (`Stores.DescriptorAt`; the prune after an ingress's `PutCatalog`), `fleet/cssa/internal/core/core.go` (`Stores.DescriptorAt`), `fleet/cssa/query/gateway.go` (each group's own descriptor) and the tests `fleet/cssa/ingress_test.go` and `fleet/cssa/query/gateway_test.go`; the lock test fix changes `fleet/cssa/internal/lock/lock_test.go`.
*Record pass 34, 2026-12-24 (Deviation 11; owner rulings, verbatim: "Parallel, bounded by ctx (Recommended)", "Idle timeout from heartbeat (Recommended)" and "Prune only unheld hashes atomically (Recommended)"):* the review's fixes change `fleet/cssa/collect/collect.go`, `conn.go`, `credentials.go` and `runfiles_windows.go` (A38, A39, A20) and the tests `session_test.go`, `handshake_test.go`, `runfiles_windows_test.go` and a new `fleet/cssa/collect/close_test.go`; `fleet/cssa/ingress.go` and `fleet/cssa/engine.go` (D28's store lock and its test seam), `fleet/cssa/export_test.go` (`SetStoreHook`, `KeptHashes`) and `fleet/cssa/ingress_test.go`; and `scripts/plants/0046-cs1.json` (three anchors) and `scripts/plants/0046-cs2.json`.
*Record pass 36, 2026-12-24 (Deviation 13; the owner's rulings on pass 4's stop items, quoted there):* pass 5 changes `fleet/cssa/internal/ring/ring.go` and its test (D7's header flag), `fleet/cssa/internal/window/window.go` and its test (D8's `ErrLate`), `fleet/cssa/internal/state/state.go` (S35: an evicted entity's record dropped with it), `fleet/cssa/ingress.go` (D7's flag and placement, D8's count, D12's sweep, S35's table and `LatestBytes`), `fleet/cssa/engine.go` (`observeMetric`'s placement time, D8's count, the local engine's table), `fleet/cssa/catalog.go` (only if the sweep's call to the kept-descriptor prune changes its shape), `fleet/cssa/internal/core/core.go` (S35's `Stores` member), `fleet/cssa/query/records.go` (`skewed`), `fleet/cssa/query/snapshot.go` and `gateway.go` (S35's elements, S36's named read), `fleet/cssa/collect/reads.go` (the wire `cssa.snapshot.get`), `fleet/cssa/collect/conn.go` (A40), `fleet/cssa/collect/ingest.go` (W18); adds `fleet/cssa/internal/latest/**` (S35); `fleet/cssa/boundary_test.go` where X3's test lists internal packages; the tests beside each changed file and `fleet/cssa/export_test.go` for seams; and `scripts/plants/0046-cs2.json` and `scripts/plants/0046-cs1.json` (S21's case), with 0046-cs1's S21 test file if its payload is not exactly 4,097 bytes.
*Record pass 37, 2026-12-24 (Deviation 14; owner rulings, verbatim: "Record pass, then a fix pass (Recommended)" and "Fix with the trimRings work (Recommended)"):* the trim fix pass changes `fleet/cssa/collect/capacity.go` (D29's trim over the kept sources), `ingest.go` (its call), `collect.go` (the trim lock and the total's test setting) and the tests `capacity_test.go`, `pass5_test.go` (the expiry leg's bytes) and `helpers_test.go` if a rig helper is needed; `fleet/cssa/ingress.go` (the sweep count seam), `fleet/cssa/export_test.go` and `fleet/cssa/ingress_test.go` (`TestSweepAtMostEvery10s`); `fleet/cssa/internal/window/window.go` (`Store.Used`); and `scripts/plants/0046-cs2.json` (five new cases; the S31 case's `env`).

*Merge order with 0044's P4, 2026-12-22 (owner: "start HFSC P4 alongside CS2").* P4 builds beside CS2. The two phases
share `fleet/go.mod` and `fleet/go.sum` and no other file: P4's are `fleet/hfsc/media/**`, `fleet/hfsc/httpsrc/**`,
named engine files under `fleet/hfsc/`, `fleet/hfsc/broker/review_test.go`, `fleet/boundary_test.go` and
`scripts/plants/0044-p4.json` (0044's PLAN, Phase P4, its amendment of 2026-12-22). Whichever lands second rebases onto
the first, re-runs `go mod tidy` in `fleet/` with `GOWORK=off`, and re-runs `TestRequirementsNotAboveRoot` before its
commit.

Hosts: the three hosts; `_windows.go` added, so the Windows laptop runs `./cssa/...` natively before any push (K4),
including A20's DACL and D5's pipe name; race on Linux for `./cssa/...`; `FuzzCSSAFrame` on this macOS machine; the
timer tests at `-race -count=50`. *Record pass 30, 2026-12-24:* the Windows laptop also runs `fleet/cssa/internal/lock`'s `LockFileEx` legs and 0044's G78 pipe legs natively before any push; `TestInstanceLockConcurrent` (A34) runs at `-race -count=50` with `GOMAXPROCS=2` on this macOS machine before the owner's commit. *Record pass 31, 2026-12-24:* the Windows laptop also runs A34's and A37's Windows legs natively; `TestCollectWaitsForLock` (A36) and `TestIngressConcurrent` (S31) run at `-race -count=50` with `GOMAXPROCS=2` on this macOS machine before the owner's commit. *Record pass 32, 2026-12-24:* the same hosts and repeats apply to passes 3 and 4, each on its own rows; `TestCollectWaitsForLock` (A36) runs its `-race -count=50` in pass 3, `FuzzCSSAFrame` in pass 3. *Record pass 36, 2026-12-24 (K4 amended):* a `run-on-host --host <alias>` pin counts as `--need` for its platform; pass 5's hosts and gates are listed in Deviation 13.

Exit and stop rule: as above.

*Row split for the two delegated parts, 2026-12-22 (written before any CS2 code; see [Delegation](#delegation)).* Part
(a) is `fleet/cssa/internal/export` (*record pass 24:* `fleet/cssa/export`) with the shared `fleet/cssa/*.go` and `fleet/cssa/wire/**` changes the exporter
needs; part (b) is `fleet/cssa/collect/**` and its `*_windows.go`. A row with a producer half and a collector half is
split by its plants: each plant goes to the part whose code it breaks, and the row's test gets one case in each part's
package. The phase's exit is still checked once, over both parts.

| Part | Rows (whole) | Row halves (the plant named) |
| :--- | :--- | :--- |
| (a) exporter | W7, W8, W9, W11, W16, A1, A2, A8, A12, D4, D9, D10, P2 (`TestAdaptivePressurePolicy`); Q1, Q12 (via A2, A8); follow-up 7 (`Emit` hands every sink the same `Record`; `engine.go:662-664` at `c43562c`) | W5 "the exporter closes batches at 256 records only"; W6 "log records multiplexed on the default session"; W13 the producer's `gaps` content ("a coalesced `seq` not reported", "a range reported twice"); W14 "the exporter heartbeats on it"; W15 "no gaps-only append sent after a trailing shed"; A9 "the secret formatted raw into an error message"; A14 "the client accepts `result.profiles` unequal to its offer"; A16 "the interval encoded as `10.0`, and the vectors do not change"; D11 "the idle heartbeat sent at a fixed 30 s"; P1 "control and catalog traffic share the log budget"; X2 "an exporter's drain diagnostic refused at the closed gate"; X1, X3 and L1 over `export` at exit |
| (b) collector | S9, S11 (*record pass 30:* the `*` read), S31 (*record pass 30*), S32 and S33 (*record pass 31*), W1 (with `FuzzCSSAFrame`), W2, W3, W4, W10, W12, W17, A3 to A7, A10, A11, A13, A17 to A22, A31 to A34 (*record pass 30*), A36 and A37 (*record pass 31*), D1 to D3, D5 to D8, D12 to D15 (D13 with `Trim`), D25 (*record pass 30*), D26 and D27 (*record pass 31*), P3, P5, P7; 0044's G78 to G80 (*record pass 30*, under its PS amendment 2); S18 to S22, L2 and P4 (their collector and ingress cases); Q5, Q7, Q11, Q14 (via W3, A5, W1, A19); Q22 (via W15, whose halves are in both parts, so it closes at the phase exit); follow-up 4 (the ring's eviction run list, `ring.go:132-134` and `:264-272`, pruned at `:276`, at `c43562c`: many instances in one gateway ring is the collector's load) | W5 "the collector accepts a 257-record batch"; W6 "the older log session kept when a second opens"; W13 the collector storing each reason; W14 "a log session's `heartbeatSeconds` set to the interval"; W15 "an append with both `records` and `gaps` empty accepted"; A9 "a frame tap that logs before redaction"; A14 "the selection depends on the role"; A16 "a producer hello with only `instanceId` usable"; D11 "an interval of 1 accepted at hello"; X1, X3, L1 over `collect` and K4 at exit |

A1's vectors and A12's transcript are the client's and the collector's alike; part (a) builds the shared A.9
transcript and its test, and part (b) reuses them. Follow-up 9 stays out of CS2 (owner ruling "Follow-up, not now
(Recommended)").

*Row split, deviation 2026-12-22 (MADR record pass 22; 0044 record pass 18).* Part (a) also builds 0044's A.6.1
additions in `fleet/internal/handshake` (0044 rows G34 to G42) first, and part (b) starts on them. A24, A25 and A26
go to part (b): the collector decodes the hello, answers 3002 (as W3 does) and refuses after the proof. A27 is open
and goes to neither part. *Record pass 23, 2026-12-22:* A27 is decided and needs no build. Part (a) builds 0044's
G44 and G37's and G38's new tests with the rest of A.6.1, `CSSAProtocol()` in `fleet/cssa/wire` without `Authorize`,
and A1's label test. Part (b) builds A28's start check and test, A29, and A24's `null` case and agreement test.
*Record pass 25, 2026-12-22:* P9, P10, D16, D17 and A30 are part (a)'s, in its pass 4. ~~P2, with P11 and P12, stays
part (a)'s once they are ruled; D18 goes to part (a) when ruled.~~ *Same day:* P2, P11, P12 and D18 are part (a)'s too,
in its pass 4. *Record pass 26, 2026-12-23:* P2, P11 and P12 are built in pass 5, and P13 is part (a)'s, in pass 5. *Record pass 27, 2026-12-23:* D19, D20, D21 and X9 are part (a)'s, in pass 6; P14, when ruled, is part (a)'s. *Record pass 28, 2026-12-23:* P14, D22 and D23 are part (a)'s, in pass 7.

*Record pass 30, 2026-12-24 (Deviation 7).* S31, A31 to A34, D25 and 0044's G78 to G80 are part (b)'s, with S11's `*` read, W3's seam and D13's `Trim`; follow-up 4 is now row D25. A35, the janitor, is CS3's. The plants of these rows go in `scripts/plants/0046-cs2.json`. Part (b)'s pass 2 builds the whole of part (b), after the missing-case review.

*Record pass 32, 2026-12-24 (Deviation 9; owner ruling, verbatim: "Two passes split by rows (Recommended)").* ~~Part (b)'s pass 2 builds the whole of part (b).~~ Pass 2 built the primitives (D13, D25, D27, S31 to S33, D26, A34, 0044's G78 to G80 and the first halves of S11, W3, A31 and A36). The rest is two passes. Pass 3, the listener, the handshake server, credentials and sessions: S9; W1 (with `FuzzCSSAFrame`), W2, W4, W10; A3 to A7, A10, A11, A17 to A21, A24 to A26, A28, A29; S34 (new); the collector halves of A9 (the frame tap), A14, A16, D11, W6 and W14; the unfinished halves of W3 (`TestSchemaHashMismatch`), A31 (`TestInstanceLockAbsent`, the collector's start) and A36 (`TestCollectWaitsForLock`, with its `-race -count=50`). Pass 4, the method handlers, dedup, the run files, discovery and restart: W12, W17; A13, A22, A32, A33, A37; D1 to D3, D5 to D8, D12, D14, D15; P3, P5, P7; the collector halves of S18 to S22, L2, P4, W5, W13 and W15 (the cases at the collector's ingress); the unfinished half of S11 (the wire read of `*`). The owner authorised both; a fifth pass of part (b) is a stop.

*Record pass 36, 2026-12-24 (Deviation 13; owner ruling, verbatim: "Record pass, then pass 5 (Recommended)").* Part (b)'s pass 5 builds D7, D8, D12's expiry leg, S35, S36, A40 and W18, and re-adds S21's collector plant; its gates carry pass 4's pending Linux race-50 and plant runs. The owner authorised pass 5; a sixth pass of part (b) is a stop.

*Record pass 37, 2026-12-24 (Deviation 14; owner ruling, verbatim: "Record pass, then a fix pass (Recommended)").* The owner authorised one more part (b) pass, the trim fix pass: D29 and D12's two test gaps, and the S31 plant case's `env`. A further pass is a stop.

### Phase CS3: adapters, the version 2 signal, and the tag

*Record pass 30, 2026-12-24 (MADR row A35; owner ruling, verbatim: "Build lock; add ipc name setting (Recommended)"):* CS3 also builds A35, CSSA's janitor (`TestDeadInstanceReclaimed`, in `fleet/cssa`), before CSSA's tag; its plants go in CS3's plant file.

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
   `{v: 2, outcome, inferred: true}` only when the handler set none; `Inject` writes the version 2 form too (K10: `Success` mapped
   to an outcome, `isError` governing; `Confidence` and `IntentContext` carried as the optional members `confidence` and `intent_context`,
   written only by `Inject`; `intent_context` cut to 256 bytes on a UTF-8 rune boundary (coordinator proposal), omitted when empty;
   `confidence` omitted unless finite and in [0, 1]); A.10's member table and closed-object check gain the two members; `"intent_context"`
   joins `denyList` at `fleet/cssa/redact/redact.go:34`, so `redactAttrs` (`fleet/cssa/record.go:28`) drops any attribute so keyed from every
   record; no code path passes the member to `slog`, `Emit` or an attribute. Tests first: the table over `Success` x `isError`,
   `TestInjectConfidenceIntentMembers`, `TestInjectIntentContextCap`, `TestIntentContextNeverLogged`, `TestDenyListIntentContext`, each red
   against its plant (K10); `Owned` unchanged.
4. `fleet/diagnostics.RegisterTool` marked deprecated (O5), still working on its `*Buffer`.
5. `cssatest`: the fake collector, fault peers, the record and replay harness with Confirmation's invariants, the fake
   clock; run over CS1's and CS2's packages.
6. 0047's LV1, under 0047's PLAN, inside this phase before the tag (PR8); P2's dial cases written with it.
7. Y4, K7: `scripts/fleet_consumer_smoke.py` gains `tree_packages(fleet_root, engine)` (every directory under `fleet/cssa` with a non-`_test.go` `.go` file, no
   `internal`, `testdata`, `.` or `_` path element) and `--list-packages --engine cssa`; `PACKAGES` is the hand list for the moved three and HFSC's eight
   plus `tree_packages`; `fleet_consumer_smoke_test.py` gains the K7 cases, red first. 11 packages today, 14 at the tag.
8. K2: if 0044's P5 has not added `changelog-unreleased` with `--version <tag>` and `--engine <hfsc|cssa>`, CS3 adds it
   to `scripts/fleet_boundary_check.py` under that name and interface, with `scripts/fleet_boundary_check_test.py`
   cases for both engines, red first; otherwise CS3 only calls it. K5: the case skips a package an earlier `fleet/v*` entry released; if 0044's P5 has not built
   that filter (it is built at `79f01b8` without it), CS3 adds it to the shared case with `test_changelog_unreleased_skips_released`, red first.
9. `fleet/CHANGELOG.md` gains the `<tag>` entry in this phase's last commit (Y6): the CSSA packages; the
   `fleet/orchestrator` version 2 change, stated as a behaviour change for any reader of version 1; the `RegisterTool`
   deprecation; 0047's fleet-side DTOs and producer handling (*record pass 8, pending re-approval:* and its public
   `collect` API: the `cssa.control.setLevel` dispatch to a host function, the per-session `cssa.logs.setLevel` request,
   the hook at log-session open, the per-server cut-over state and the control-session client, 0047 rows LP1 to LP5;
   and the restricted profile's `pattern`, row S13); any requirement made direct; AF7's mention of AF5 and AF6
   when it is the first tag after `fleet/v0.2.0`; and every `fleet/hfsc/...` package present that no earlier tag released listed as "unstable,
   unreleased" (K2, K5; none at ~~`fleet/v0.5.0`~~ `fleet/v0.4.0`, *amended 2026-12-30*); every package `--list-packages --engine cssa` prints (K7); `Inject`'s change to the version 2
   form, as a behaviour change for a reader of version 1: `success` is no longer carried; `confidence` and `intent_context` stay as
   optional members, the latter capped at 256 bytes and never logged (K10); without repeating the `changelog-source` phrase.
10. Tag step, after the owner's commit and push and a green `main` CI run: the owner cuts and pushes `<tag>`,
    ~~`fleet/v0.5.0` (K6; 0044's `fleet/v0.4.0` is cut first)~~ `fleet/v0.4.0`, cut once, with no separate HFSC tag first (*Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* amends K6); Y6's and K2's evidence is recorded with
    `<tag>` as the parameter, K2's case run as `--engine cssa`.

*Steps added 2026-12-25 (owner rulings, K8 and K9), done before step 10:*

9a. K8: `fleet/cssa/engine.go`'s drain and the janitor remove entries but `LOCK`, then `LOCK`, then the directory; the janitor reclaims a lockless directory
    older than 10 minutes whose `LOCK.new` is absent or free, runs once in `Run` after the engine's `LOCK` is held, and skips its own directory;
    `TestDeadInstanceReclaimed` extended, red first, with its three plants and the Windows leg.
9b. K9: `fleet/cssa/collect/discover_windows.go` opens `current.json` with `FILE_SHARE_DELETE`; `TestPointerRenameRetries` extended; the 0.5 s bound is kept.

Files: `fleet/cssa/cssamcp/**`, `fleet/cssa/hfsccssa/**`, `fleet/cssa/cssatest/**`; `fleet/orchestrator/orchestrator.go`
and its tests; `fleet/cssa/redact/redact.go` (K10: `intent_context` joins `denyList`) and its test; `fleet/cssa/record_test.go` or a new `fleet/cssa/intent_context_test.go` (`TestIntentContextNeverLogged`); `fleet/diagnostics/tool.go` (the deprecation) and its test; `fleet/cssa/boundary_test.go` (X3 extended);
`fleet/CHANGELOG.md`; `fleet/cssa/engine.go` and the janitor (K8); `fleet/cssa/collect/discover.go` and `discover_windows.go` (K9); `scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py`;
`scripts/fleet_boundary_check.py` and `scripts/fleet_boundary_check_test.py` if step 8 adds the case;
`scripts/plants/0046-cs3.json`. *(2026-12-16 amendment, 0047's LR4, owner ruling "In LV1, inside CS3
(Recommended)":)* also `fleet/cssa/collect/**`, written by 0047's LV1 (step 5) for the level dial's collector-side
plumbing, on CS2's tree and before the tag; see [Shared-file ownership](#shared-file-ownership).

Hosts: the three hosts; race on Linux for `./cssa/...` and `./orchestrator`; the two Python test files under `python3`
and `/usr/bin/python3` (3.9).

Exit: as above, plus Y6's and K2's evidence for the pushed tag. Stop rule: as above; a failed resolution of the tag
through the proxy after 0048's one wait is a stop.

#### CS3 re-ground (2026-12-25)

Records only, in a scratch clone of `main` at `79f01b8` (CS2 complete through `95b94ad`); 0056's branch
`remove/execute-pipeline-dag` read at `16da459`. The MADR is `proposed` until the owner rules its rows K5 to K11; CS3
writes no code until 0056 lands (owner).

| Cite | At `79f01b8` | State |
| :--- | :--- | :--- |
| `fleet/diagnostics/tool.go:21`, `:28-29`, `:87` (L21's cap, the empty texts, `RegisterTool`) | same lines | held |
| `fleet/orchestrator/orchestrator.go` (`Owned`, `Inject`, `Middleware`; version 1 only) | `:32`, `:77-94`, `:104-126` | held; see K10 |
| `fleet/hfsc/janitor.go:63` (`probeDead`), `fleet/hfsc/sys_windows.go:62` | same lines | held |
| `fleet/cssa/engine.go:221-246` (`Run` takes the `LOCK`, A36) | `:261-305`; `LockReady` built (`:307-314`, `:1007`) | moved |
| `fleet/cssa/engine.go:336-338` (`Shutdown`'s one remove, A37) | `drain`, `:406-411` | moved |
| `fleet/cssa/collect/discover.go:70-77` (pointer rename retry) | `:70-89` | moved; see K9 |
| `Makefile:69` (`race`, Y4) | `:67` | moved |
| `fleet/go.mod` go-mcp-lib `v0.1.0` (Y7, PR6) | `v0.2.0` at `:8`, since `fleet/v0.3.0` | moved: CS3's T2 tests run at `v0.2.0` and are PR6's re-check; the pinned `v0.1.0` build stays |
| `scripts/fleet_boundary_check.py` `changelog-unreleased` (step 8, K2) | `:473-501`, added by 0044's P5 | held: CS3 only calls it; see K5 |
| `scripts/fleet_consumer_smoke.py` `PACKAGES` (step 7, Y4) | `:44-45`, no CSSA package yet | held; see K7 |
| `fleet/CHANGELOG.md` (step 9) | `## Unreleased` holds HFSC's G81 to G84 only; no CSSA entry | held; see K6 |
| `fleet/hfsc` (PR5), `fleet/v0.3.0` (step 10) | present; tag at `1177d96` | held; K6 (ruled): 0044 tags `fleet/v0.4.0` first, CSSA's tag is `fleet/v0.5.0` *Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* one tag, `fleet/v0.4.0`, for both. |
| `fleet/cssa/{cssamcp,hfsccssa,cssatest}` | absent | to build |
| 0047's PLAN (PR8) | `in-progress`; LV1 not run | held: LV1 runs inside CS3 |
| 0056 at `16da459` against CS3's files | touches nothing under `fleet/` and no `scripts/fleet_*` file; `dag_status` and `dag_metrics.go` go (its D6, D16), which row I1 meets in CS4 | no CS3 cite gone |

Order: 0056, then CS3 (its files are `fleet/` and `scripts/fleet_*` only, so it needs neither the S4 change nor
0053, still `proposed`), then the S4 change with 0044's P6, CS4 and CS5, as the owner's ledger order and 0056's D33
have it. K6 (ruled 2026-12-25) puts 0044's `fleet/v0.4.0` tag for G81 to G84 before CS3's tag step. (*Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* they are one tag.) ~~K11 (ruled 2026-12-25): 0057 builds after CS4 ("after 0046 CS4"), on CSSA's `metric` API.~~ K11 (revisited 2026-12-26, owner, verbatim: "revisit K11 so 0057 doesn't wait for CS4"): 0057 does not wait for CS4 and registers through `internal/telemetry`; whichever of 0057 and CS4 lands later maps the `learning_*` counters into CS4's inventory (O4).

Rows K5 to K11 are ruled (owner, 2026-12-25) and `accepted`; no row is open. Their tests join this phase's map below; K11's is CS4's and 0057's (2026-12-26: the mapping duty).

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
   - ~~the read API and the TUI dashboard on the engine: logs with their time, severity and body from
     `query.StoredRecord` (`TestDashboardLogsFromReadAPI`, J1's F1 to F3), escaping per L5, `cssa_*` keys per I2;~~
     *Superseded, note 2026-12-30 (drafted; the owner's dashboard direction, quoted in the MADR's note of that date
     on record 0063 pass 4):* CS4 builds no dashboard. The dashboard redesign is a separate effort once the CSSA
     transport and its channels are integrated
     ([0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md)
     rows DB22, O15). Whether `TestDashboardLogsFromReadAPI` (J1) and `TestDashboardCSSAKeysProduced` (I2) are dropped
     or carried to the redesign is 0063's open row O16; L5's dashboard half goes with the redesign (0063 O5). Rows J1,
     I2 and L5 are not changed by this note. *Note 2026-12-30 (0063 record pass 5; O16 ruled, verbatim: "Drop them
     (Recommended)"):* both tests are dropped, struck in the map; the redesign
     ([0063-PLAN-redesign-the-dashboards-on-cssa-channels.md](0063-PLAN-redesign-the-dashboards-on-cssa-channels.md))
     carries the log view's time, severity and body;
   - the measurement inventory (O4, I1, I3): every snapshot and `self_check` field, E1 to E8 included, mapped to a
     descriptor or a recorded retirement; *K11 (2026-12-26):* if 0057 has landed, its `learning_*` fields are included and listed by the test, and CS4 records which case held; if not, 0057 maps them when it lands; `cssa_offload` and `cssa_hash` renamed or retired; legacy "CSSA" labels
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
     writes `<name>.<id>.log`; *note 2026-12-30 (0063 row O24, owner ruling, verbatim: "Own collector per server
     (Recommended)"; the MADR's amendment of that date to Q24 and A23):* unchanged for MagicTools' instances. A
     standalone server running fleet's collector for itself is that server's own record, with the fleet test in
     0063's redesign PLAN (RD5); this step builds nothing for it; *note 2026-12-30 (0063 row O26, owner ruling, verbatim: "Lock inside collect.Start (Recommended)"; the MADR's
     amendment of that date to section 7):* `collect.Start` takes a lock at the CSSA root and returns
     `collect.ErrRootOwned` while another holds it. The change and `TestCollectStartRefusesSecondInstance` are 0063's redesign PLAN's (RD5 step 4). If
     it has landed when this step runs, the primary treats that error as a secondary does: a local engine only;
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
3. 0047's LV2 and LV3 under 0047's PLAN. *Note 2026-12-30 (0063 record pass 5; the owner's rulings on 0063's O15
   and O17, verbatim: "After CS5 + channels (Recommended)", "Move the UI to the redesign (Recommended)"):* LV3 builds
   the two agent tools; the level dial's view moves to 0063's redesign, which starts after this phase and the
   per-signal OTLP profiles. This phase keeps the UDP server's deletion; from it until the redesign lands, today's
   `dash` shows no data.

Files: `cmd/mcp-server-magictools/main.go` ~~and the dashboard files LV3 touches~~ (*note 2026-12-30, 0063 O17: LV3
touches no dashboard file*); `internal/client/lifecycle.go`;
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
  handler and the mmap ring with their readers; ~~reverting CS4 restores the legacy dashboard readers.~~ *Note
  2026-12-30 (drafted; 0063 record pass 4):* CS4 no longer replaces the dashboard's readers, so reverting it touches
  none.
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
   from many instances can pile up runs between prunes. ~~No row bounds the run list.~~ *Closed 2026-12-24 (record pass 30) into the MADR's row D25, built in CS2 part (b).*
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
10. *Added 2026-12-24 (record pass 36; pass 4's review's fixes), for the owner:* the Windows pointer rename retries a refused rename 20 times 25 ms apart (`fleet/cssa/collect/discover.go:70-77` at `41b0958`), about 0.5 s, so a dashboard that holds `current.json` open longer than that makes `Start` fail and shut the collector down. A longer bound, a pointer write that does not fail `Start`, or readers that open with `FILE_SHARE_DELETE` each need a row; not a pass 5 row. *CS3 re-ground, 2026-12-25:* drafted as the MADR's row K9 and ruled 2026-12-25 ("Open with FILE_SHARE_DELETE (Recommended)"): `Discover` opens `current.json` with `FILE_SHARE_DELETE` on Windows, the 0.5 s bound stays for outside readers, and CS3 builds it (step 9b). Closed.
11. *Added 2026-12-24 (the trim fix pass's delta review, a minor finding; a follow-up, not a fix):* D29's trim walks
    every kept latest record of every source (`latestBytes`, through `latest.Table.Bytes`) under the trim lock once a
    stored batch, so its cost grows with the kept records (up to 2,500 a source). A running byte count kept by the
    latest-record table would make the count O(1) a source. No outcome changes; it needs no row until it is built.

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

### Phase CS2, part (a), pass 2 (2026-12-22)

**Verdict: step 2 built; stopped before step 3 on a missing case.** 0044's A.6.1 additions to
`fleet/internal/handshake` (0044 rows G34 to G42 and G44, with G37's and G38's record pass 21 tests) are built, red
first, every plant caught, and the A.6.1 list of HFSC's 17 tests passes before and after. The exporter (step 3) was not
started: as section 2 places it, it cannot import `fleet/cssa/wire`, which it needs (below). Nothing is staged or
committed. Evidence: `<scratch>/cssa-cs2a-p2/`.

**Owner's word.** "start HFSC P4 alongside CS2" (2026-12-22), read by the coordinator as CS2's go once record pass 23
was recorded ([Record pass 23 and CS2's go](#record-pass-23-and-cs2s-go-2026-12-22)). Records: 0044 A.6.1 and rows
G34 to G47; the MADR's A.9 and rows A1 to A29, record pass 23, no row open.

**Step 1: cited lines re-grounded.** At `4c021b2`, and again at `fb8a3a2` (HFSC P4's records commit, which landed
during this pass and changes `docs/` only: 0044's MADR and PLAN and `docs/README.md`), `git diff --stat c5d832d` is
empty for `fleet/internal/`, `fleet/hfsc/broker/conn.go`, `fleet/hfsc/wire/schema/` and `fleet/cssa/wire/schema/`, so
every A.6.1 citation holds: `transcript.go:90-96` (the hook), `client.go:40` (the subset check), `machine.go:111-117`
(the decode), `:173` (`Verify` and `usable`), `:181` and `:267-270` (the auth result), `:202` (`usable`),
`:285-297` (`selectOffer`), `types.go:116-121` (the HFSC rule), and `conn.go:142` and `:146-151` (HFSC's broker
closes on `closeConn` without writing; `authenticate`). Follow-up 7's `engine.go:662-664` holds (`engine.go` unchanged
since `c43562c`).

**Rows built (red, then green).**

| Row | Test (`fleet/internal/handshake`) | Red at `4c021b2` |
| :--- | :--- | :--- |
| G34 | `TestProtocolDefaultsAreHFSC` | build failed: `p.Selection undefined` |
| G35 | `TestExtensionAppendedAfterServerNonce`, `TestExtensionElementBound` | build failed: `undefined: AppendLP` |
| G36 | `TestProtocolDecodesHello` | build failed: `h.Ext undefined` |
| G37 | `TestUsableSeesHelloAndProfile`, `TestUnknownCredentialNeverUsable` | build failed: `unknown field Ext in struct literal of type Grant` |
| G38 | `TestSelectEchoesOffer`, `TestSelectEchoRefusesUnlistedOrRepeated` | build failed (`Selection` undefined) |
| G39 | `TestClientRequiresEchoedProfiles` | build failed (`Selection` undefined) |
| G40 | `TestPreLookupRefusalBeforeLookup` | build failed: `undefined: Refusal` |
| G41 | `TestAuthorizeShapesResultAfterProof`, `TestRefusalOnlyAfterProof` | build failed: `undefined: AuthContext`, `undefined: Admission` |
| G42 | `TestProtocolSchemasConform` (`schema_test.go`) | `FAIL schema.json: open schema.json: no such file or directory` |
| G44 | `TestHookPanicClosesSilently` | build failed (the hooks undefined) |

Red logs: `red-handshake-build.out` (the new tests against `4c021b2`'s package) and `red-schema.out`. Green:
`hs-green.out`, all 25 of the package's tests and fuzz seeds `--- PASS`. `TestProtocolSchemasConform` makes the 24
member checks of the A.6.1 draft's script, plus: every `$defs` message, `Refusal` included, defines what it requires;
`HelloParams` names its credential slot; and no `type` in `schema.json` admits `null` (G42, record pass 21).

**What changed, by A.6.1's file list.** `types.go`: `Hello.Ext` (`json:"-"`), `Grant.Ext`, `Selection`
(`SelectIntersect`, `SelectEcho`), `Refusal`, `AuthContext`, `Admission`, and the `Protocol` fields `Selection`,
`DecodeHello`, `PreLookup`, `UsableHello` and `Authorize`, each zero in `HFSCProtocol()`. `machine.go`: `onHello`
decodes (the protocol's `DecodeHello`, else HFSC's decode; A.6's common bounds, `validateHello`, hold for both), runs
`PreLookup`, then the selection, the lookup and `usable := found && UsableHello(found, g, h, r, now)` (`g` zero when
not found); `onAuth` calls `Authorize` once, only after `Verify` and `usable`; a refusal is a JSON-RPC error reply with
the request's `id` and `closeConn` true; every hook runs behind one `recover` (G44). `client.go`: equality, by a loop,
under `SelectEcho`. `transcript.go`: `AppendLP` and `AppendList` only; `Transcript`'s body is unchanged. `doc.go`: the
package comment names A.6.1. Added: `schema.json` (the A.6.1 draft of record pass 18, its comment updated),
`extension_test.go`, `schema_test.go`. Unchanged: `proof.go`, `handshake_test.go`, `fuzz_test.go` (`git diff --stat`
empty).

**Builder's calls (no decided row changes).** A hook gets copies of the hello's and the result's lists, so it cannot
change T. A refusal to a request with no `id` closes with no response (no reply can name it). An `Admission` with
neither a `Result` nor a `Refusal` closes with no response. `TestUnknownCredentialNeverUsable` uses a lookup that
answers "not found" while returning a grant with a valid secret: only `found &&` then keeps the key from being
selected, which is how its plant is caught (with a zero grant, the secret's decode would refuse it anyway).

**HFSC unchanged (A.6.1's list, row G34).** The 17 named tests (`TestHandshakeVectors`, `TestTranscriptInjective`,
`TestProofLabelsDistinct`, `TestReplayAcrossSessions`, `TestClientVerifiesServerFirst`,
`TestProofCompareConstantTime`, `TestSecretFormat`, `TestPreAuthStateMachine`, `TestDummyKeyOracle`, `FuzzHello`,
`FuzzAuth`; `TestGrantUnknownIndistinguishable`, `TestUnknownGrantSameCodePath`, `TestNewestSessionWins`,
`TestAttachCountAfterVerifiedProof`; `TestClientFailureMapping`; `TestSchemasMatchAppendixA`), each `--- PASS`, exit
0, in a scratch copy of `fleet/` from `git archive 4c021b2` (`hfsc-head.out`) and in the same copy with this pass's
`fleet/internal/handshake` files (`hfsc-after.out`). V1 and V2 are unchanged: `TestHandshakeVectors` is unchanged and
passes.

**Gates.**

| Gate | Host | Result |
| :--- | :--- | :--- |
| `gofmt -l`, `go vet` and `golangci-lint run -c ../.golangci.yml` over `./internal/handshake`, GOOS linux, darwin, windows | this macOS machine, `run-heavy` | exit 0 each; `0 issues.` ×3 (`lint.out`, `lint/`) |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0 (`fleet_boundary.out`) |
| `TestImportBoundaries` (fleet root package), scratch copy | this macOS machine | `--- PASS`, exit 0 (`fleet-boundary-test.out`) |
| Race: `go -C fleet test -race -count=1 ./internal/handshake ./hfsc/broker ./hfsc/remote ./hfsc/wire` | the Linux machine, `run-on-host --need linux --no-wsl --race` | exit 0, four `ok` (`race-linux.out`) |
| Native: `go -C fleet test -count=1` over the same four packages | the Windows laptop, `run-on-host --need windows` | exit 0, four `ok` (`windows.out`) |
| Plants: `python3 scripts/plant.py scripts/plants/0046-cs2.json` | the Linux machine, `run-on-host --need linux --no-wsl` | first run 21 of 23 (`plants-linux.out`; two plants did not compile, below); the full re-run, cancelled by the owner's hold, ran in pass 3 at `8d9cf57` with this pass's files: 23 of 23 `CAUGHT`, exit 0 (`<scratch>/cssa-cs2a-p3/plants23-linux.out`) |
| `FuzzHello`, `FuzzAuth`, 10 minutes each (deviation 1's host line) | the Linux machine, `run-on-host --need linux --no-wsl` | `FuzzHello`: `PASS`, exit 0, 10m0s, 26,679,274 execs, no failing input (`fuzz-hello.out`, finished after the hold). `FuzzAuth`, cancelled by the hold, ran in pass 3: `PASS`, exit 0, 10m1s, 24,903,419 execs, no failing input (`<scratch>/cssa-cs2a-p3/fuzz-auth.out`) |
| Records: `make check-records`, `markdownlint-cli2` on this PLAN | this macOS machine | `check_records.py --check-all` exit 0 (`check-records.out`); `markdownlint-cli2`: 0 issues in this PLAN; the run's 2 issues are in the untracked `0056-PLAN-remove-the-execute-pipeline-and-dag-orchestration.md`, not this stream's (`markdownlint.out`) |

No new goroutine or timer test was added, so no `-race -count=50` repeat applies to this pass.

**Plants (`scripts/plants/0046-cs2.json`, 23 cases).** One per plant 0044's rows name: G34 (2), G35 (2), G36 (1),
G37 (3), G38 (3), G39 (2; the `slices.Equal` plant is caught by `TestProofCompareConstantTime`), G40 (2), G41 (2),
G42 (4) and G44 (2). The first run caught 21 of 23 (`plants-linux.out`): two plants did not compile (the repeat-check
plant left `i` unused; the dropped-reply plant left `out` unused), so neither tested anything. Both were rewritten to
compile (`|| i < 0`; `_ = out`), seen caught in a local two-case run (`two-plants.out`), and the whole file re-run
(*pass 3:* 23 of 23 `CAUGHT`, the Gates table).

**The missing case (stop).** Section 2 has `cssa` import the exporter, `cssa/internal/export`, which "holds no `cssa`
type" and "sends encoded batches", and row X5 holds `cssa` to importing "only `redact` and its internal stores". The
exporter needs `fleet/cssa/wire`: `CSSAProtocol()`, which row A28 says "the exporter's `Client` uses as it is", the
`schemaHash` its hello offers (`wire.SchemaHash`, over the documents `wire` embeds), and A.4's DTOs (`HelloParams`,
`AuthResult`, `ExportParams`, `LogsAppendParams`). `wire` imports `cssa` (`wire/dto.go`), so `cssa` → `export` →
`wire` → `cssa` is a cycle Go refuses. Probe, in a scratch copy from `git archive 4c021b2` (`cycle.out`): a
`cssa/internal/export` that calls `wire.SchemaHash`, imported from a `cssa` file, gives `import cycle not allowed`
(`cssa` imports `export` from `zz_export_probe.go`, `export` imports `wire` from `export.go`, `wire` imports `cssa`
from `dto.go`), exit 1. No record row decides which side gives way. For the owner (one prompt, three options):

1. *Recommended:* the exporter imports `cssa` and `wire`, and `cssa` does not import it. It becomes a public package,
   `fleet/cssa/export` (as `collect` is public, because a host's `main` must reach it); the host calls its
   constructor with the `*cssa.ExporterOptions` that `cssa.ExporterOptionsFromEnv` returns, and it attaches to the
   engine through a `core.Key`-gated method, the `AddCollector` pattern, so section 12's order holds (the engine
   drains it at step 3 and reports it in `Health.Upstream`). `CSSAProtocol()` stays in `wire` as A28 has it. Cost:
   amends section 2 (the tree, the import paragraph, R38's public surface), A.7 (`Options.Exporter` replaced by the
   export constructor), section 12's "`Run` starts ... the exporter", and this PLAN's CS2 Files and row split; one
   more public package before CSSA's tag.
2. Keep `cssa/internal/export` imported by `cssa` and give it what it needs without `wire`: `CSSAProtocol()`'s
   machinery in a new package that imports neither `cssa` nor `wire` (with `wire` re-exporting the constructor), the
   schema bundle and hash in a Go package beside the documents in `fleet/cssa/wire/schema/` (`go:embed` cannot reach a
   parent directory), and the export and log-append envelopes encoded a second time from pre-encoded records, held to
   `wire`'s DTOs by a test. Cost: CS1's reviewed `wire` restructured, a public `wire/schema` package anyway, two
   encodings of the same envelopes, and A28's wording amended.
3. The host injects: `cssa.ExporterOptions` gains the handshake protocol and the schema hash, which a host's `main`
   sets from `wire` after `ExporterOptionsFromEnv` (which cannot), with the envelopes encoded as in 2. Cost: an A.7 API
   that compiles and fails only at run time when a host forgets the line; every adopter's `main` gains it; the same
   duplicated envelopes.

Doing nothing leaves every exporter row unbuildable: W5 to W9, W11, W13 to W16, A2, A8, A9, D4, D9 to D11, P1, P2 and
X2's exporter cases. Part (b)'s collector does not need the exporter, and the package it needs first is built.

**Not done.** Step 3, every exporter row and its plants. `CSSAProtocol()` in `wire`, with A1's
`TestCSSAHandshakeVectors` (C1 to C3 and V1 as the control), A12's `TestHelloMembersInTranscript`, A14's client
case, A16's vector plant and A1's `TestHandshakeLabelsDistinct`: their home is what option 2 or 3 would move, so they
wait for the ruling; under option 1 they are unaffected and come first in the next pass. No `fleet/go.mod` or
`fleet/go.sum` change, so `TestRequirementsNotAboveRoot` needs no re-run. `docs/README.md` is not edited: the row
patch against HEAD is `<scratch>/cssa-cs2a-p2/readme-row.patch`.

### Phase CS2, part (a), pass 3 (2026-12-22)

**Verdict: part (a) built but for row P2; stopped on P2's missing case.** `CSSAProtocol()` (A28) and its vector, label
and transcript tests (A1, A12, A16), the credential helpers (A2) and the public exporter `fleet/cssa/export` with
every other exporter row are built, each test red first, each plant caught. Row P2 (`TestAdaptivePressurePolicy`) is
not built: no record decides its thresholds (below). Nothing is staged or committed. Evidence:
`<scratch>/cssa-cs2a-p3/`.

**Owner's word.** The pause's rulings, verbatim: "Hold all of CS2 (Recommended)" (the handshake half stays
uncommitted until HFSC P4 lands), and "Public cssa/export package (Recommended)" (MADR record pass 24). HFSC P4 landed
at `8d9cf57`; the coordinator's brief resumed part (a) there. Pass 1 stopped at step 1 with no code, so this is the
second pass that builds; whether it counts as the phase's third pass (Stop rules) is the coordinator's reading.

**Step 1: rebase onto HFSC P4.** At `8d9cf57`, `git diff --stat c5d832d HEAD` is empty for `fleet/internal/`,
`fleet/hfsc/broker/conn.go`, `fleet/hfsc/wire/schema/` and `fleet/cssa/`, so every A.6.1 citation of pass 2 holds.
HFSC P4 changed `fleet/go.mod` (`x/sys v0.51.0`, `x/text v0.45.0`, `x/image v0.49.0`) and `fleet/go.sum`; this pass
changes neither: `go mod tidy -diff` exits 0 with no output in `fleet/` (`GOWORK=off`) and in the root, at the start
and after the build. `TestRequirementsNotAboveRoot` and `TestImportBoundaries`: `--- PASS`, exit 0
(`req-boundary.out`). The A.6.1 list of HFSC's 17 tests, run in the tree at `8d9cf57` with pass 2's handshake
files: 17 `--- PASS`, 0 `--- FAIL`, four packages `ok` (`hfsc17.out`).

**Records changed.** The MADR's record pass 24: section 2 (the tree, the import paragraph, the public surface), section
12's first sentence, A.7 (`Options.Exporter` struck; `export.New` and `(*Engine).AttachExporter` added), row X5 (a
dated note), the state table's note, the amendment and `consulted`; no row's outcome changes, 220 rows, none open. This
PLAN: CS2's Files (`fleet/cssa/export/**`, the engine's gated method and `core`'s interface), step 2's bullet and the
row split, each a dated note; pass 2's three gate placeholders filled.

**Rows built (red, then green).** Red: the new tests against `8d9cf57` with pass 2's handshake files and without this
pass's code, in a scratch copy (`red.py`, `red.out`): each package's build fails (`undefined: CSSAProtocol`,
`undefined: HelloExt`; `undefined: cssa.CredentialFromEnv`; `undefined: Exporter`, `undefined: lane`). Green:
`go test -count=1 ./cssa/... ./internal/handshake`, every package `ok` (`green-local.out`); `./cssa/export`
`-count=20`, exit 0 (`export-count20.out`).

| Row | Test | Package |
| :--- | :--- | :--- |
| A1, A16 (vector half), A28 (`CSSAProtocol()` without `Authorize`) | `TestCSSAHandshakeVectors` (C1 to C3 and V1 as the control, through `handshake.Transcript`, CSSA's `Extend` and `handshake.MAC`) | `fleet/cssa/wire` |
| A1 (label rule; 0044 G35) | `TestHandshakeLabelsDistinct` | `fleet/cssa/wire` |
| A12 | `TestHelloMembersInTranscript` | `fleet/cssa/wire` |
| A2, Q1 | `TestCredentialFromEnvUnsets` | `fleet/cssa` |
| W5 (producer half) | `TestBatchSplitsAtEitherLimit` | `fleet/cssa/export` |
| W6 (producer half) | `TestLogProfileSeparateSession` | `fleet/cssa/export` |
| W7 | `TestLogBatchFlush` | `fleet/cssa/export` |
| W8 | `TestLogPipelineWindow` | `fleet/cssa/export` |
| W9 | `TestLogPartialRejectionNotRetried` | `fleet/cssa/export` |
| W11 | `TestLogBurstDoesNotDelayTelemetry` | `fleet/cssa/export` |
| W13 (producer half; its ranges also checked against section 8's bound and same-batch edges) | `TestProducerReportsGapReasons` | `fleet/cssa/export` |
| W14 (producer half) | `TestAuthLimitsHeartbeatSeconds` | `fleet/cssa/export` |
| W15 (producer half) | `TestLogGapsOnlyAppend` | `fleet/cssa/export` |
| W16 | `TestLogEntryCorrelationMembers` | `fleet/cssa/export` |
| A8, Q12 | `TestNoFallbackCarrier` | `fleet/cssa/export` |
| A9 (producer half) | `TestCSSACredentialCanaryAbsent` | `fleet/cssa/export` |
| A14 (client case) | `TestCSSAProfileSelectionCredentialIndependent` | `fleet/cssa/export` |
| D4 | `TestOutboxFitsWindow` | `fleet/cssa/export` |
| D9 | `TestBusinessUnaffectedByTelemetry` | `fleet/cssa/export` |
| D10 | `TestCoalesceOnlyUnsent` | `fleet/cssa/export` |
| D11 (producer half) | `TestIdleProducerStaysLive` | `fleet/cssa/export` |
| P1 (producer half) | `TestLogStormReservations` | `fleet/cssa/export` |
| X2 (exporter case) | `TestShutdownOrdering` | `fleet/cssa/export` |

The exporter's tests run the engine and the exporter over `net.Pipe` against a fake collector built on
`fleet/internal/handshake` with `CSSAProtocol()` and an `Authorize`, on the engine's fake clock. A wait for the
exporter's own goroutines is bounded by a 20 s guard that decides nothing: a test that reaches it has hung, and
fails. An absence ("no fifth append", "no heartbeat on the log session") is read from the sender's own trace after it
has run at the clock's time, never from a wall-clock wait.

**What was built.** `fleet/cssa/wire/protocol.go`: `CSSAProtocol()`, the labels, `SelectEcho`, `Extend` (A.9's X),
`DecodeHello` (A.4's `HelloParams`; unknown, duplicate and `null` members refused, the interval an integer literal
2–30), `PreLookup` (3002 for a hash outside the accepted set: the current release's; no previous release yet) and
`UsableHello` (A.9 step 2d, in full). Their decode, 3002 and role-fit tests are part (b)'s (A24, W3, A16's
`TestHelloRoleFit`), as the row split has it. `fleet/cssa/credential.go`: `Secret` (every `fmt` verb, `String`,
`LogValue` and JSON print `[REDACTED]`), `Credential`, `ParseCredential`, `CredentialFromEnv`, `LogExportOptions`,
`ExporterOptions`, `ExporterOptionsFromEnv`. `fleet/cssa/engine.go` and `internal/core`: `AttachExporter`,
`core.Exporter`, the hand-off after the sinks, the start at `Run`, step 3's drain, `Health.Upstream` and
`LastExportSuccess`, and the engine's clock in `core.Stores`. `fleet/cssa/export`: `New`, the default and log lanes
(queue, outbox, gap reports, coalescing, batching, the four-append window, heartbeats, backoff, `cssa.closing`, the
catalog put before samples, the drain).

**Builder's calls (no decided row changes; for the review).** New exported names: `wire.CSSAProtocol`,
`wire.HelloExt`, `wire.CredentialEntry`, `wire.Role` and its three constants, `wire.MinIntervalSeconds`,
`wire.MaxIntervalSeconds`; `cssa.EnvEndpoint`, `cssa.EnvCredential`, `cssa.EnvLogLevel`, `(Secret).Key()` (the
handshake needs the key); `export.Exporter` and its `core.Exporter` methods. Each lane's queue holds 4,096 unsent
records, 10 % reserved for ERROR and FATAL as the sinks' queues are; a request unanswered for 10 s on the engine's
clock ends its session, and its batches replay. At auth the oldest unacknowledged batches are dropped first (row D4),
their numbers reported as shed. The default lane batches on the 1 s export cadence from its session's start; the
catalog is put at every session start and again before a batch when the engine's encoded catalog changed. A
non-retryable error on a whole batch drops it, with a diagnostic. Records reach the log lane only with
`ExporterOptions.Logs`; without it log records are not exported (a default session accepts none). The exporter's own
diagnostics, log records too, travel the log channel like any other until its drain begins (row X2).

**Missing cases (stop; for the owner).**

1. *Row P2, the pressure policy's thresholds.* Section 8's "Above the high-water mark" names the three steps (lower
   DEBUG admission, then the export frequency, then shed) but no record gives the high-water mark, the recovery point,
   how far the export frequency drops, or where the admission floor applies (an exported log record below it already
   holds a `seq`, and a record no batch carries needs a gap reason, of which only `superseded` and `shed` exist).
   `LogExportOptions.InitialFloor` is read but not yet applied, for the same reason. Options: (1, recommended) amend
   section 8 and P2: high water at 75 % of a lane's queue, recovery below 50 %; the DEBUG step raises the log lane's
   floor to INFO, applied before a record is queued and reported as `shed`; the frequency step doubles the 1 s
   cadence up to A.8's 30 s; shedding is the queue's own; cost: one record pass and one build pass for P2 alone.
   (2) The floor applies in `logs.Handler` (records below it never take a `seq`), and the exporter only reports it;
   cost: a `logs` API change and CS3's 0047 work moves forward. (3) Defer P2 to CS3 with 0047's dial (its
   `TestPressureComposesWithDial` is there already); cost: CS2's exit leaves P2 unbuilt and part (a) is not complete.
2. *Undecided follow-ups the code now meets* (MADR "Full review follow-ups"), each built the strictest way and not
   tested as a row: F34, one `Health.Upstream` for two sessions (built: the default session's state); delta follow-up
   4, `ExporterOptionsFromEnv` with only one of the endpoint and the credential (built: `ErrInvalid`, nothing
   exported); F39, a non-integer `ExpectedInterval` (built: `ErrInvalid` at `export.New`).

**Gates** (outputs under `<scratch>/cssa-cs2a-p3/`, `ci/` and `ci-light/`).

| Gate | Host | Result |
| :--- | :--- | :--- |
| Plants, `python3 scripts/plant.py scripts/plants/0046-cs2.json` (pass 2's 23 and this pass's 33) | the Linux machine, `run-on-host --need linux --no-wsl` | 56 of 56 `CAUGHT`, exit 0 (`ci/plants-56.out`). Locally, W8's "fifth append" first escaped (the test compared against the constant the plant changes); the test now pins 4 and the plant is caught (`two-plants.out`) |
| Race repeat, `GOMAXPROCS=2 go -C fleet test -race -count=50 ./cssa/export` | the Linux machine (`--race`) and this macOS machine (`run-heavy`) | **exit 1 on both**: `TestLogBurstDoesNotDelayTelemetry` `FAIL no heartbeat on the idle default session during the burst` (`logs_test.go:307`), then the 10-minute binary timeout. The test advances the clock before the last export's reply is read, so the heartbeat rule (no request in flight) can see one in flight: a test defect, open for the next pass, with a `-timeout` large enough for 50 counts (`ci/race-repeat-export*.out`) |
| Race, `./cssa ./cssa/wire ./internal/handshake` `-count=1`; `make race` (both modules) | the Linux machine (`--race`) | exit 0; exit 0 (`./cssa/export` `ok` in `make race`) |
| CI test steps: root and fleet `go test ./...`, `CGO_ENABLED=0` | the Linux machine; this macOS machine; the Windows laptop (`--need windows`) | exit 0 on each of the six runs (Windows: 24 and 28 packages `ok`) |
| CI lint, `make lint` with GOOS linux, windows, darwin | this macOS machine, `run-heavy` | exit 0, `0 issues.` ×3 |
| CI test fault scan, `scripts/test_fault_scan.py` (under strace) | the Linux machine | **exit 1**: `fleet/recall` `TestClose` fails under strace (`ci/fault-scan.out`); `fleet/recall` is untouched by this stream (last change `f26781a`) and passes in the plain and race runs above; not reproduced at HEAD, for the coordinator |
| CI steps on the Windows laptop: `install_ps1_test.py` with pwsh and with Windows PowerShell 5.1; `fleet_consumer_smoke.py` | the Windows laptop | exit 0 each (the first attempts exited 2 on a wrong host alias, nothing run) |
| CI light steps: `go_pin_check.py --toolchain`, `gofmt -l cmd internal fleet`, `go mod tidy -diff` both modules, `go vet` both, `fleet_consumer_smoke.py`, `sh -n` and `shellcheck` on `install.sh`, `install_test.sh`, `install_ps1_test.py --shell pwsh`, `release_install_check_test.py`, `ci_contract_check.py` and its test, `fleet_boundary_check.py` and its test, `test_fault_scan.py` test and `--static`, `govulncheck ./...` both modules | this macOS machine | exit 0 each; govulncheck: no vulnerabilities (`ci-light/`) |
| Records: `check_records.py --check-all`; `markdownlint-cli2` | this macOS machine | exit 0; exit 1 on 2 issues, both in the untracked `0056-PLAN-remove-the-execute-pipeline-and-dag-orchestration.md`; 0 in 0046's records |

The release-asset steps (build, smokes, asset scans) were not run: they build and run release binaries.

**Not done.** P2 (`TestAdaptivePressurePolicy`) and its plants; part (b); follow-up 7 needs no code here (the exporter
encodes each record at `Enqueue` and keeps its own decoded copy). `docs/README.md` is not edited: the rows' patch
against HEAD is `<scratch>/cssa-cs2a-p3/readme-rows.patch`.

### Deviation 2 of Phase CS2 (2026-12-22): record pass 25 and a fourth pass of part (a)

**Found.** Pass 3 (above) stopped on two missing cases: P2's thresholds and where its admission floor applies, and
three built behaviours with no row (F34, delta follow-up 4, F39). Its gates failed twice. The `-race -count=50` repeat
of `./cssa/export` failed on the Linux machine and on this macOS machine in `TestLogBurstDoesNotDelayTelemetry`
(`logs_test.go:307`, then the 10-minute binary timeout). The strace fault scan failed `TestClose` in `fleet/recall`,
which this stream does not touch.

**Owner rulings, 2026-12-22, verbatim.**

| Question | Ruling | Applied |
| :--- | :--- | :--- |
| P2's export pressure | "Floor in logs.Handler" | MADR record pass 25, rows P9 and P10 (decided), P11 and P12 (open); P2 annotated |
| The three built behaviours | "Make them rows + tests (Recommended)" | MADR rows D16, D17 and A30 (decided); D18 (open), found while writing D16 |
| A further pass | "Allow a fourth pass (Recommended)" | this entry |
| `fleet/recall`'s `TestClose` | "Delete it now as a slice of 0056 (Recommended)" | below, gate failure 2 |

**Why a fourth pass.** The Stop rules make a third build pass a deviation. Pass 1 stopped at step 1 and built nothing,
so pass 3 was the second pass that built and pass 4 is the third; the owner allowed it. Pass 4's scope is P9, P10, D16,
D17 and A30, and gate failure 1. ~~P2, P11, P12 and D18 are not in it while they are open.~~ *Same day (owner
rulings, verbatim: "75% high water, recover below 50% (Recommended)" and "Default session only
(Recommended)"):* P2, P11, P12 and D18 are in it too. Part (b) is not in it.

**Gate failure 2 is not CS2's.** `fleet/recall` is untouched by this stream (last change `f26781a`). It passes in the
plain and race runs (pass 3's Gates table). The owner ruled that it is deleted now, as a slice of
`0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md` (its row D18; that record is untracked and `proposed`
at `8d9cf57`, so it is cited by name, not linked). That deletion resolves the failure. CS2 changes nothing for it. CS2's exit takes its fault scan from a
run on a tree where that deletion has landed. A pass 4 scan run before then is recorded as it ran, with its
`fleet/recall` result named as 0056's.

**Pass 4 steps** (part (a); a fresh agent; this macOS machine and one host from `pick-host` for heavy runs; evidence in
the session scratch directory).

1. Re-ground at pass 4's start. Cite the pass 3 tree lines that rows D16, D17, D18, A30 and P9 name:
   `fleet/cssa/export/lane.go:442-480`, `:534` and `:574`, `export.go:92-97` and `:229-241`,
   `fleet/cssa/credential.go:149-160`, `fleet/cssa/internal/core/core.go:77-93`. Also cite `fleet/cssa/logs/logs.go`'s
   `Enabled` and `Handle` at `8d9cf57`, unchanged by pass 3. A cited line that moved is annotated; one whose meaning
   changed stops the pass.
2. P9 and P10, red first. Write `TestHandlerPressureFloor` (`fleet/cssa/logs`) and `TestFloorRecordsNeedNoGap`
   (`fleet/cssa/export`) and see them fail to build or fail. Then add `core.AdmissionFloor` with `SetPressure` and
   `Pressure`, and `Stores.Floor`, one per engine, made with `Stores`. `logs.Handler` takes the pointer at construction;
   `Enabled` and `Handle` use the floor in force. The exporter writes the floor only through `Stores(core.Mint())`;
   ~~until P11 is ruled, nothing in the exporter calls `SetPressure`, and P9's export test sets it through `Stores`.~~
   *Same day:* the exporter calls `SetPressure` only from P11's log-lane step (step 2a); P9's export test still sets
   it through `Stores`.
   `InitialFloor` stays unapplied (P10). The L1 tests in `fleet/cssa/logs` (`TestHandlerSlogtest`,
   `TestReservedFields`, `TestHandlerLevelAndEnabled`) stay green.
   2a. *Same day:* P2, P11 and P12, red first. Write `TestAdaptivePressurePolicy` (`fleet/cssa/export`) with P2's,
   P11's and P12's cases as the MADR rows name them, and see it fail. Then build each lane's high water (3,072 of
   4,096 unsent records) and recovery (below 2,048), with no change between them. On the log lane, the pressure floor
   goes to INFO. On the default lane, the cadence doubles at each export tick up to 30 s. Recovery restores the lane
   at once. Each change emits one `cssa.policy.changed`. Liveness under the step holds (section 8; D11).
3. D16, D17 and A30. Their code was built in pass 3, before the rows, so a test cannot be red against the tree. Each
   test's red evidence is each of its plants caught in a scratch copy, with the failure line quoted. A test that passes
   on a plant is a finding, not a loosened plant. *Same day:* D18 is a code change: `TestLastExportSuccessIsDefaultSession`
   is written red against pass 3's `lane.go:574`, then the store is guarded to the default lane.
4. Gate failure 1, W11's test. `TestLogBurstDoesNotDelayTelemetry` reads the last export's reply before it advances
   the fake clock, so the heartbeat rule ("no request in flight") cannot see one in flight. Its assertions do not
   change. Then rerun `GOMAXPROCS=2 go -C fleet test -race -count=50 -timeout <T> ./cssa/export` on the Linux machine
   (`run-on-host --need linux --no-wsl --race`) and on this macOS machine (`run-heavy`). `<T>` is the binary's total,
   sized from a measured `-race -count=1` run of the package times 50, with margin; both measurements are recorded.
   This is not the "widened timeout" the Stop rules forbid. The defect is fixed first, and no test's own deadline or
   the 20 s hang guard changes. A failure of the repeat after the fix stops the pass.
5. Plants. Add pass 4's plants to `scripts/plants/0046-cs2.json`: P9 (4), D16 (2), D17 (2) and A30 (2); *same day:*
   P2 (2), P11 (3), P12 (4) and D18 (1), 20 in all. Run the whole
   file once on one host: `python3 scripts/plant.py scripts/plants/0046-cs2.json`, through
   `run-on-host --need linux --no-wsl`. Every plant must be `CAUGHT`.
6. Gates, as pass 3's for the packages changed (`./cssa ./cssa/logs ./cssa/export ./cssa/internal/core`): `gofmt`,
   `go vet` and `golangci-lint` for GOOS linux, darwin and windows; `fleet_boundary_check.py` and
   `TestImportBoundaries`; `-race -count=1` on the Linux machine. `TestFloorRecordsNeedNoGap` is a new exporter
   goroutine test, so it joins step 4's `-count=50` repeat. *Same day:* so do `TestAdaptivePressurePolicy` and
   `TestLastExportSuccessIsDefaultSession`. Records: `check_records.py --check-all` and markdownlint.
   No three-host or full-module run: that is the coordinator's, before a push.

**Exit of pass 4.** No blocker. P9, P10, D16, D17 and A30 each tested, with their plants caught. W11's repeat passes
50 counts on both hosts. ~~Part (a) is still not complete: P2, P11, P12 and D18 wait for the owner, and the phase exits
once, over both parts.~~ *Same day:* P2, P11, P12 and D18 are tested too, with their plants caught. That completes
part (a)'s rows. The phase exits once, over both parts.

~~**For the owner** (one prompt; the coordinator puts it). P11 and P12, the thresholds, the recovery and the
export-frequency step. The ruling set none of them, and this pass did not choose them. D18 asks which session's time
`LastExportSuccess` reports.~~ *Ruled 2026-12-22, verbatim:* "75% high water, recover below 50% (Recommended)" (P11,
P12) and "Default session only (Recommended)" (D18); the MADR's record pass 25 amendment, "Ruled the same day".
No row is open.

**Changed in this PLAN.** Phase CS2's Rows, Files and row split (dated notes); the map (P2 annotated; P9 to P12, D16
to D18 and A30 added); this entry.

### Phase CS2, part (a), pass 4 (2026-12-22)

**Verdict: P9, P10, D16, D17, A30 and D18 built, and W11's test fixed; stopped on a missing case in P2, P11 and P12
(`cssa.policy.changed` cannot be emitted as the rows stand), so those three are not built. The Linux fleet run also
found a pre-existing intermittent failure in W15's test, outside this pass's rows.** Each new test was seen red. All 67
plants were caught. W11's repeat passed 50 counts on both hosts. Nothing is staged or committed. Evidence:
`<scratch>/cssa-cs2a-p4/`.

**Owner's word.** "Allow a fourth pass (Recommended)", with the rulings quoted in Deviation 2 above. Stop rule, as the
coordinator's brief gives it: "an unexpected state, or the same step failing twice, ends your task; return the state
and evidence. A missing case is a stop: report it with three options, the recommended one first. Never loosen a test."

**Base.** The coordinator committed the `fleet/recall` deletion (0056 row D18) during this pass: HEAD moved from
`d9a2463` to `8c00030`. `git diff --stat d9a2463 8c00030` is empty for `fleet/cssa`, `fleet/internal`, `fleet/go.mod`
and `fleet/go.sum`. Every gate below ran in a scratch clone of `8c00030` with only CS2's paths applied (the staging
list) and the README row patch.

**Step 1: re-ground.** Against the pass 3 tree, each cited line holds with the meaning the rows give it:
`fleet/cssa/export/lane.go:442-480` (`connect`: `setState` at `:445`, `:467` and `:480`, each under `!l.logs`), `:534`
(`onLost`'s `setState`, under `!l.logs`) and `:574` (`l.x.last.Store(now.UnixNano())`, on either lane);
`export.go:92-97` (the interval check) and `:229-241` (`Upstream`); `fleet/cssa/credential.go:149-160`
(`ExporterOptionsFromEnv`'s pair check after `CredentialFromEnv`); `fleet/cssa/internal/core/core.go:77-93` (the
`Exporter` interface). `fleet/cssa/logs/logs.go` is unchanged from `8d9cf57` to `8c00030` (`git log 8d9cf57..8c00030`
touches no `fleet/cssa` file); `Enabled` at `:66-73` and `Handle` at `:87-111`. No line moved.

**Rows built (red, then green).**

| Row | Test | Package | Red |
| :--- | :--- | :--- | :--- |
| P9, P10 | `TestHandlerPressureFloor` | `fleet/cssa/logs` | build failed: `e.Stores(core.Mint()).Floor undefined (type *core.Stores has no field or method Floor)` (`red.out`) |
| P9 | `TestFloorRecordsNeedNoGap` | `fleet/cssa/export` | build failed, the same line (`red.out`) |
| D18 | `TestLastExportSuccessIsDefaultSession` | `fleet/cssa/export` | against pass 3's `lane.go:574`: `FAIL LastExportSuccess 2026-12-22 06:00:01.04 -0600 CST after a log append acknowledged with the default session down, want 2026-12-22 06:00:01 -0600 CST` (`red3.out`, 3 of 3 counts) |
| D16 | `TestUpstreamIsDefaultSession` | `fleet/cssa/export` | built at pass 3, so red is its plants (step 3): `FAIL Upstream "connecting" after the log session reconnected, the default session live`; `FAIL Upstream "live" with the default session down and the log session live` |
| D17 | `TestExpectedIntervalWholeSeconds` | `fleet/cssa/export` | its plants: `FAIL ExpectedInterval 2.5s: exporter true, err <nil>; want ErrInvalid`; `FAIL after ExpectedInterval 2.5s was refused, a valid New on the engine: cssa: attach exporter: cssa: conflict: an exporter is already attached` |
| A30 | `TestExporterOptionsFromEnvNeedsBoth` | `fleet/cssa` | its plants: `FAIL endpoint without credential: err=<nil>, want ErrInvalid`; `FAIL credential without endpoint: MCP_CSSA_CREDENTIAL still set after the read (A2)` |

Green: `go test -count=1 ./cssa/... ./internal/handshake`, every package `ok`, exit 0 (`green-local.out`); the L1 and
L11 tests in `fleet/cssa/logs` (`TestHandlerSlogtest`, `TestReservedFields`, `TestHandlerLevelAndEnabled`,
`TestSeverityMapping`) among them.

**What was built.** `core.AdmissionFloor` (an `atomic.Int64`; `SetPressure(severity int)`, 0 clears; `Pressure() int`)
and `core.Stores.Floor`; the engine allocates one at `New` and every `Stores` carries the same pointer.
`logs.NewHandler` takes the pointer; `Enabled` admits a level at or above the handler's level floor and not below the
pressure floor (the quieter of the two); `Handle` returns nil first for a record below the pressure floor, before the
volume count, so it takes no `seq`. `NewHandler`, `NewLogger` and `HandlerOptions` keep their signatures;
`LogExportOptions.InitialFloor` stays unapplied (P10). Nothing in the exporter calls `SetPressure` yet: its only caller
is P11's log-lane step, not built. D18: the store at `lane.go:574` runs only on the default lane. W11:
`TestLogBurstDoesNotDelayTelemetry` waits, after each export reaches the collector, until the default lane's outbox
is empty (the reply read) before the clock moves; its assertions are unchanged. D16, D17 and A30 needed no code.

**Builder's call, for the owner (no decided row changed).** *Ruled 2026-12-23, verbatim:* "Handle checks both", not the recommended option: P9 stands as written, `Handle` checks both, and pass 5 reverts the floor-only build (Deviation 3). P9 says `Handle` "makes the same check first" as
`Enabled`. Built literally, a direct `Handle` of a record below the handler's own level would return nil, and
`TestSeverityMapping` (row L11; `logs_test.go:144`, "Handle is called directly: no floor filters the extremes")
fails on its TRACE and DEBUG cases with a default INFO handler. The pass built the reading that keeps L11's decided
test: `Handle` checks the pressure floor only; `Enabled` checks both. Every case P9's test names holds under it.

**Missing case (stop; for the owner).** P2, P11 and P12 each say a policy change "emits one `cssa.policy.changed`"
(A.8). The exporter can only emit it as an event record through `Engine.Emit`, and Emit refuses an event whose schema
is not registered (`fleet/cssa/engine.go`, `validate`: "event %q has no registered schema"). No row says who registers
CSSA's own event: the engine pre-registers only the metric templates (`catalog.go`, `newCatalog`), and
`wire.FleetEventSchemas` serves the documents "for registration" with no caller. Three details of the event go with
it: its `admissionFloor` when no pressure floor holds and, before 0047's LV1, no engine-wide level floor exists (each
handler has its own `Level`); what `shedding` reports; and which cadence a log-lane event's `exportIntervalSeconds`
carries. Options:

1. *(Recommended)* `export.New` registers wire's committed `cssa.policy.changed` document in the engine's catalog (the
   same document already registered is a no-op; another document under that name makes `New` return `ErrConflict`).
   The event's `admissionFloor` is `info` while the pressure floor holds and, until LV1, `info` otherwise (the
   handler default; LV1 reports the configured or dial floor instead); `shedding` is whether the lane's queue is full;
   `exportIntervalSeconds` is the default lane's cadence at the change. Cost: one record pass (P11 amended, one row for
   the registration and its conflict), then a pass 5 for P2, P11 and P12 with their 9 plants; every exporter's catalog
   put carries the schema.
2. The engine pre-registers CSSA's own A.8 events at `cssa.New`, protected like the metric templates (S12). Cost: a
   record pass touching the S rows; `fleet/cssa/catalog.go` joins CS2's files; catalog tests re-run; every engine's
   catalog grows, exporter or not.
3. Build P11's thresholds and P12's cadence now and emit `cssa.policy.changed` with 0047's LV1. Cost: P2, P11 and P12
   lose their event cases until CS3, and part (a) is not complete at CS2.

Doing nothing leaves P2, P11 and P12 unbuilt, and nothing raises the pressure floor in production: `SetPressure` has
no caller.

*Ruled 2026-12-23, verbatim:* "export.New registers it (Recommended)" (option 1; Deviation 3 below; MADR record pass 26, row P13 and P11's amendment).

**Plants.** `scripts/plants/0046-cs2.json` gains 11 (P9 4, D16 2, D17 2, A30 2, D18 1); it holds 67. The P2 (2), P11
(3) and P12 (4) plants are not written, for the stop above. Each new plant's failure line is in `plant-lines.out`.

**Gates** (outputs under `<scratch>/cssa-cs2a-p4/`, `ci/` and `ci-light/`; every run in the scratch clone of
`8c00030` with CS2's paths).

| Gate | Host | Result |
| :--- | :--- | :--- |
| Race repeat, `GOMAXPROCS=2 go -C fleet test -race -count=50 -timeout <T> ./cssa/export` (W11's fix; with `TestFloorRecordsNeedNoGap`, `TestUpstreamIsDefaultSession`, `TestLastExportSuccessIsDefaultSession`) | this macOS machine (`run-heavy`); the Linux machine (`run-on-host --need linux --no-wsl --race`, pinned to that host) | measured `-race -count=1`: 13.960 s (macOS), 21.804 s (Linux, cold cache). `<T>` 1800 s and 2700 s. Both `ok`, exit 0: 624.903 s and 1056.598 s (`ci/race-repeat-export-*.out`) |
| Plants, `python3 scripts/plant.py scripts/plants/0046-cs2.json` (pass 2's 23, pass 3's 33, this pass's 11) | the Linux machine | `67/67 plants caught`, exit 0 (`ci/plants-67.out`); the 11 new also on this macOS machine, 11/11 (`plants-new-local.out`) |
| Race, `-count=1`, `./cssa ./cssa/logs ./cssa/export ./cssa/internal/core ./cssa/wire ./internal/handshake`; `make race` (both modules) | the Linux machine (`--race`) | exit 0; exit 0 |
| CI lint, `make lint` with GOOS linux, windows, darwin | this macOS machine, `run-heavy` | exit 0, `0 issues.` on each |
| CI vet and test, root `go vet ./...` and `CGO_ENABLED=0 go test ./...`; fleet the same with `GOWORK=off` | the Linux machine | root vet 0, root test 0, fleet vet 0; **fleet test exit 1**: `TestLogGapsOnlyAppend` (W15, pass 3's), `logs_test.go:237: FAIL the last append carries 103 records and 0 gaps; want a gaps-only append` (`ci/test-fleet-linux.out`); see the finding below |
| CI native, `go build`, `go vet`, `go test` of both modules | this macOS machine; the Windows laptop (`run-on-host --need windows`, pinned to that host) | exit 0 on each of the 12 runs |
| CI fault scan: `test_fault_scan_test.py`, `--static`, then the strace scan of both modules | the Linux machine | exit 0, exit 0, exit 0 (`ci/fault-scan*.out`); `fleet/recall` is gone at `8c00030` |
| Fleet consumer smoke | the Linux machine; this macOS machine; the Windows laptop | exit 0 each (`ok consumer-build`) |
| Installers: `sh -n` and `shellcheck -s sh` on `install.sh`; `install_test.sh`; `install_ps1_test.py --shell pwsh`; `release_install_check_test.py` | the Linux machine; this macOS machine | Linux: `install_test.sh` exit 0; the pwsh harness exit 2 and `release_install_check_test.py` exit 1, each on `pwsh is not on PATH`, the host's tooling, not this change. This macOS machine: all five exit 0 (`ci-light/`) |
| Installers on Windows: `install_ps1_test.py` with pwsh and with Windows PowerShell 5.1 | the Windows laptop | exit 0 each |
| Light CI steps: `go_pin_check.py --toolchain`, `gofmt -l cmd internal fleet` (no output), `go mod tidy -diff` root and fleet (no output), `go vet` both, `ci_contract_check.py` and its test, `fleet_boundary_check.py` and its test, `TestImportBoundaries` and `TestRequirementsNotAboveRoot`, `govulncheck ./...` both modules (no vulnerabilities) | this macOS machine | exit 0 each (`ci-light/`) |
| Records: `check_records.py --check-all`; `markdownlint-cli2` | this macOS machine, in the clone with this entry and the README patch | exit 0; exit 0, `0 issues in 0 files` over 139 files (`ci-light/check-records.out`, `ci-light/markdownlint.out`) |

The release-asset steps (build, smokes, asset scans) were not run: they build and run release binaries (K3).

**Finding outside the pass's rows (stop; for the owner).** `TestLogGapsOnlyAppend` (row W15, pass 3's test, not
changed by this pass) fails intermittently: once in the Linux fleet run; 5 of 300 at `-count=300` on this macOS machine
with this pass's code, and 3 of 300 with pass 3's exporter code (`w15-count300.out`, `w15-pass3-count300.out`). It is
pre-existing. As read: after the 30 flush advances, `r.empty` can return as soon as `onReply` empties the outbox,
before the lane's next pump starts the 200 ms gaps-only timer (`gapsSince`). The final `advance(logFlush)` then only
starts that timer, and no gaps-only append is sent before the test reads the appends. The 50-count race repeats did
not hit it. Options:

1. *(Recommended)* Fix the test: before the final advance, wait until the log lane has started the trailing shed's
   timer (`gapsSince` set), as W11's fix waits for the reply. Its assertions do not change. Cost: a fifth part (a)
   pass, which can carry P2, P11 and P12 too, and a `-count=300` check.
2. Start the gaps-only timer from `onReply` when the outbox empties, so the timer no longer waits for a later pump.
   Cost: an exporter behaviour change for a test-timing defect, with a W15 note and a plant.
3. Leave it. Cost: the fleet CI test step fails about 1 run in 60, on any host.

*Ruled 2026-12-23, verbatim:* "Fix the test (Recommended)" (option 1; a step of pass 5).

**Linux host interruptions.** The Linux machine refused the first two attempts before running anything: "free space
below the floor on /data (holding /data/cache/go/build): 9.8 GiB free, floor 10 GiB; ... nothing run" (exit 75). No
other host stood in. The coordinator had space freed there (79 GiB free), and the Linux runs then went ahead. Later,
a network outage dropped ssh to the Linux machine after the plant run (`Could not resolve hostname`;
`RUN-ON-HOST-RESULT ... "ran":false`). The 13 legs it stopped had not started, and were run again. The run that
`fleet/recall` failed in pass 3 has nothing left to fail on: HEAD `8c00030` no longer has the package.

**Not done.** P2, P11 and P12 (`TestAdaptivePressurePolicy`) and their 9 plants; part (b).
`docs/README.md` is not edited: the rows' patch is `<scratch>/cssa-recpass25/readme-rows.patch`, updated for this entry.

**Changed in this PLAN.** This entry.

### Deviation 3 of Phase CS2 (2026-12-23): record pass 26 and a fifth pass of part (a)

**Found.** Pass 4 stopped on a missing case: P2, P11 and P12 each emit `cssa.policy.changed`, `Engine.Emit` refuses an
event whose schema is not registered (`fleet/cssa/engine.go:573`, pass 4's tree), and no row said who registers it. It
also found W15's test intermittent (3 of 300 on pass 3's code, 5 of 300 on pass 4's) and built P9's `Handle` against its
wording to keep L11's test green.

**Owner rulings, 2026-12-23, verbatim.**

| Question | Ruling | Applied |
| :--- | :--- | :--- |
| The missing case | "export.New registers it (Recommended)": "export.New registers the event's schema (a different document under that name returns ErrConflict); the floor reads 'info' until LV1; shedding means the queue is full; the interval is the default lane's. One record pass, then pass 5 with 9 planted bugs." | MADR record pass 26: row P13 added, P11 amended, P2 annotated |
| W15's test | "Fix the test (Recommended)" | MADR W15 note; pass 5 step 5 |
| P9's wording | "Handle checks both" (not the recommended option) | MADR P9 note and L11 note; pass 5 step 2 |
| A fifth pass | the option named "then pass 5" | this entry |

**Why a fifth pass.** The Stop rules make a third build pass a deviation, and pass 4 was the third that built. The owner
allowed pass 5 by choosing the option that named it. Pass 5's scope is P2, P11, P12 and P13, P9's `Handle` revert, L11's
and W15's tests. Part (b) is not in it. No row is open: 229 rows, 227 decided, 2 out of scope.

**Pass 5 steps** (part (a); a fresh agent; this macOS machine, and one host from `pick-host` for heavy runs; evidence in
the session scratch directory).

1. Re-ground at pass 5's start. Cite `fleet/cssa/wire/schema.go:116` at the HEAD then (`b885a26` when this entry was
   written) and, in the tree pass 4 left, `fleet/cssa/engine.go:473-475` and `:573`, `fleet/cssa/catalog.go:285`,
   `fleet/cssa/export/export.go:66-75`, `fleet/cssa/export/lane.go:395-396`, `fleet/cssa/logs/logs.go:74`, `:83` and
   `:105`, `fleet/cssa/logs/logs_test.go:139-175` and `fleet/cssa/export/logs_test.go:215-250`. A moved line is annotated;
   one whose meaning changed stops the pass.
2. P9 and L11, red first. Change `TestSeverityMapping` to build its handler with `HandlerOptions{Level:
   slog.Level(math.MinInt)}` (cases and assertions unchanged; it stays green on both builds). Add to
   `TestHandlerPressureFloor` the case row P9 now names (a direct `Handle` of a DEBUG record on a default handler, with no
   pressure floor, emits nothing, leaves `cssa.log.records` unchanged and takes no `seq`; at a DEBUG handler it is
   admitted) and see it fail against pass 4's floor-only `Handle`. Then make `Handle` check what `Enabled` checks. The
   L1 tests stay green.
3. P13, red first. Write `TestPolicyEventRegistration` (`fleet/cssa/export`) with the cases the row names and see it
   fail. Then have `export.New` register `wire.FleetEventSchemas`'s `cssa.policy.changed` document, that one only,
   through `Engine.Register` before `AttachExporter`; a failure attaches nothing.
4. P2, P11 and P12, red first. Write `TestAdaptivePressurePolicy` with P2's, P11's (including the event's four members:
   `admissionFloor` `info`, `shedding` the full queue, `exportIntervalSeconds` the default lane's cadence) and P12's
   cases, and see it fail. Then build each lane's high water (3,072 of 4,096 unsent records) and recovery (below 2,048),
   with no change between them: the log lane's step calls `SetPressure(cssa.LevelInfoNumber)` and clears it at recovery;
   the default lane's cadence doubles at each export tick up to 30 s and returns to 1 s at recovery; each change emits
   one `cssa.policy.changed` through `Engine.Emit` with scope name `cssa`. Liveness under the step holds (section 8;
   D11).
5. W15's test. In `TestLogGapsOnlyAppend`, before the final `advance`, wait until the log lane has started the
   gaps-only timer (`gapsSince` set), as W11's fix waits for the reply. Its assertions do not change. Record `-count=300`
   on this macOS machine before the fix (the failures pass 4 saw) and after it (none).
6. Plants. Add 15 to `scripts/plants/0046-cs2.json`, which holds 67: P2 (2), P11 (5), P12 (4), P13 (3), P9 (1, `Handle`
   without the handler's level check). The 9 for P2, P11 and P12 as the owner's option counted them are P2 2, P11 3 and
   P12 4; P11's other 2 (the event's `shedding` and interval) and P13's 3 are this record pass's. The file then holds 82.
   Run it once on one host: `python3 scripts/plant.py scripts/plants/0046-cs2.json`, through `run-on-host --need linux
   --no-wsl`. Every plant must be `CAUGHT`; each new one's failure line is quoted.
7. Gates, as pass 4's for the packages changed (`./cssa ./cssa/logs ./cssa/export ./cssa/internal/core`): `gofmt`,
   `go vet` and `golangci-lint` for GOOS linux, darwin and windows; `fleet_boundary_check.py` and
   `TestImportBoundaries`; `-race -count=1` on the Linux machine; `GOMAXPROCS=2 go -C fleet test -race -count=50
   -timeout <T> ./cssa/export` on the Linux machine and this macOS machine (`<T>` from a measured `-race -count=1` run
   times 50, with margin), which now covers `TestAdaptivePressurePolicy`, `TestPolicyEventRegistration` and
   `TestLogGapsOnlyAppend`. Records: `check_records.py --check-all` and markdownlint. No three-host or full-module run:
   that is the coordinator's, before a push.

**Exit of pass 5.** No blocker. P2, P9, P11, P12, P13, L11 and W15 each tested; the 82 plants caught; the repeats pass.
That completes part (a)'s rows. The phase exits once, over both parts.

**Not done in this record pass.** No source was written, and nothing is staged. 0047's records are unchanged: no row of
its moved.

**Changed in this PLAN.** Front matter date; the map (L11, W15, P2, P9, P11, P12 annotated; P13 added); Phase CS2's Rows
and row split (dated notes); the pass 4 entry (three rulings noted); this entry.

### Phase CS2, part (a), pass 5 (2026-12-23)

**Verdict: P2, P11, P12 and P13 built; P9's `Handle` checks both floors again; L11's and W15's tests changed. Every
new row's test was seen red. All 82 plants were caught on the Linux machine. W15: 9 of 300 runs failed before the
change, 0 of 300 after.** Two test-only deviations, below: W15's wait also ends when no shed range is pending, and W13's
test reads its last seq from the ring. Nothing is staged or committed. Evidence: `<scratch>/cssa-cs2a-p5/`.

**Owner's word.** The option named "then pass 5" (Deviation 3), with the rulings quoted there: "export.New registers
it (Recommended)", "Fix the test (Recommended)" (W15) and "Handle checks both" (P9). Stop rule, as the coordinator's
brief gives it: "an unexpected state, or the same step failing twice, ends your task; return the state and the
evidence. A missing case is a stop: report it with three options, the recommended one first. Never loosen a test."

**Base.** HEAD `b885a26` (the coordinator's README commit since pass 4; `git log 8c00030..b885a26` touches no
`fleet/` file). Passes 3 and 4 uncommitted in the tree. Every gate ran in a scratch clone of `b885a26` with only CS2's
paths applied (the staging list) and the README row patch.

**Step 1: re-ground.** Each cited line holds with the meaning the rows give it: `fleet/cssa/wire/schema.go:116`
(`FleetEventSchemas`) at `b885a26`; in pass 4's tree, `fleet/cssa/engine.go:473-475` (`diag`'s record, scope name
`cssa` at `:474`) and `:573` (`event %q has no registered schema`), `fleet/cssa/catalog.go:285` (`schema %s already
registered with another document`), `fleet/cssa/export/export.go:66-75` (`New`: `build`, then `AttachExporter`),
`fleet/cssa/export/lane.go:395-396` (`gapsSince` set), `fleet/cssa/logs/logs.go:74` (`Enabled`), `:83` (`floored`) and
`:105` (`Handle`, pressure floor only), `fleet/cssa/logs/logs_test.go:139-175` (`TestSeverityMapping`, a default
handler) and `fleet/cssa/export/logs_test.go:215-250` (`TestLogGapsOnlyAppend`). No line moved.

**Rows built (red, then green).**

| Row | Test | Package | Red |
| :--- | :--- | :--- | :--- |
| P9 | `TestHandlerPressureFloor`, the record pass 26 case | `fleet/cssa/logs` | against pass 4's floor-only `Handle`: `FAIL the log ring holds ["below the handler's level" "debug handler" "first" "second" "through Emit" "after"], want ["debug handler" "first" "second" "through Emit" "after"]` (`red-p9.out`) |
| L11 | `TestSeverityMapping` at `HandlerOptions{Level: slog.Level(math.MinInt)}` | `fleet/cssa/logs` | green on pass 4's build and on this one; the test as it was fails on this pass's `Handle`: `got 9 records, want 14` (`l11-unchanged-test.out`), which is why it changes |
| P13 | `TestPolicyEventRegistration` | `fleet/cssa/export` | against pass 4's exporter: `FAIL a valid cssa.policy.changed refused after New: ... event "cssa.policy.changed" has no registered schema`; `FAIL New with another cssa.policy.changed document registered: exporter true, err <nil>; want ErrConflict`; `FAIL Health.Upstream "connecting" after the refused New, want "disabled"` (`red-p13.out`) |
| P2, P11, P12 | `TestAdaptivePressurePolicy` (subtests: log lane marks, shedding at 4,095 and 4,096, default lane cadence) | `fleet/cssa/export` | against pass 4's exporter: build failed, `r.x.pressure undefined`, `undefined: triggerHighWater`, `undefined: highWater`, `r.x.logs.every undefined` (`red-p2-p11-p12.out`); its behaviour is red under each of its 11 plants (below) |
| W15 | `TestLogGapsOnlyAppend` | `fleet/cssa/export` | `-count=300` on this macOS machine, before the change (pass 4's code and test): 9 failures, each `FAIL the last append carries 103 records and 0 gaps; want a gaps-only append` (`w15-before-count300.out`); after (this pass's code and test): `ok`, 0 failures (`w15-after2-count300.out`) |

Green: `go test -count=1 ./cssa/export ./cssa/logs ./cssa ./cssa/internal/core ./cssa/wire`, every package `ok`
(`green-export-2.out`); the L1 tests (`TestHandlerSlogtest`, `TestReservedFields`) and `TestHandlerLevelAndEnabled`
among them.

**What was built.**

- P9: `logs.Handler.admits` is the one check `Enabled` and `Handle` make: the level at or above the handler's level
  floor (default INFO) and not below the pressure floor. `Handle` returns nil, emitted and counted nowhere, for a
  record that fails it. Pass 4's floor-only `Handle` is reverted.
- P13: `export.New` calls `attach`, which registers wire's `cssa.policy.changed` document (that one only, from
  `wire.FleetEventSchemas`) through `Engine.Register`, then calls `AttachExporter`. The catalog makes the same document
  a no-op and another document `ErrConflict`, which `New` returns with nothing attached. The test rig attaches through
  the same `attach`.
- P11: each lane judges its own queue (`len(l.queue)`, capacity 4,096) at its ticks: high water at 3,072 or more,
  recovery below 2,048, no change between (`judgeLocked`). On the log lane high water calls
  `SetPressure(cssa.LevelInfoNumber)` on the engine's floor and recovery `SetPressure(0)`. Each change emits one
  `cssa.policy.changed` through `Engine.Emit`, scope name `cssa`, outside the lane's lock: `trigger` `high_water` or
  `recovered`; `admissionFloor` `info`; `shedding` whether the queue holds 4,096; `exportIntervalSeconds` the default
  lane's cadence (an atomic, read from either lane). An `Emit` refusal (an engine shutting down) is a WARN diagnostic.
- P12: on the default lane, each export tick at high water doubles the cadence (1, 2, 4, 8, 16, then 30 s), each change
  one event; recovery returns it to 1 s at once. The next export tick is the cadence after this one; a reconnect
  schedules its first tick one cadence on. The log lane's cadence is 1 s and never changes.

**Builder's reading, for the owner (no decided row changed).** The rows say what the marks are, not when a queue is
judged. Judged at every enqueue, a high-water event always carries a queue of 3,072, so P11's case "with the queue one
short of full and at full" could never occur. The build judges at the lane's ticks:

- the log lane once a cadence (1 s) while records are queued or it is at high water, whether or not its session is up,
  so the floor holds while the collector is away;
- the default lane at its export tick, before the tick forms its batch, and, at high water, also with an empty queue so
  recovery is judged; it needs its session, as an export tick does;
- neither lane judges while draining.

With these ticks the test's intervals are 1, 2, 4, 8, 16, 30 and 30 s: the first is the tick that found high water,
and the last tick, at the 30 s cap, changes nothing and emits nothing.

**Deviations (test-only; assertions unchanged).**

1. *W15's wait (2026-12-23).* The wait the record names, until `gapsSince` is set, hung in 8 of 300 runs
   (`FAIL timed out waiting for logs the gaps-only timer`; `w15-after-count300.out`): when the drain ends early, the
   timer starts and fires within the 30 advances, the gaps-only append is sent, and `gapsSince` returns to zero. The
   wait now ends when the timer has started or no shed range is pending (`len(l.gaps) == 0`, the report sent). With
   it, 300 of 300 pass. The MADR's W15 test cell carries a dated note.
2. *W13's test (2026-12-23).* `TestProducerReportsGapReasons` named its last record's seq as 4003. The exporter's own
   `cssa.policy.changed` now takes default-channel seqs (its queue passes high water in that test), so the test reads
   the seq from the ring after the emit (`lastDefaultSeq`). Its assertions are unchanged. Without the change it timed
   out: `FAIL timed out waiting for the last record exported` (`green-export-1.out`).
3. *Lint.* `TestAdaptivePressurePolicy` first failed `gocognit` (55 > 50); its three subtests are now functions.

**Findings outside this pass's rows (for the owner; nothing changed for them).**

1. *A pre-existing busy loop (pass 3's code).* With the default session lost, records queued and the export tick
   passed, `nextWakeLocked` returns `now` until the retry time, and the lane's loop spins: a scratch probe on pass 4's
   code counted 404,281 passes in 100 ms (`spin-probe-pass4.out`; `now 1.01s; nextTick 1s; retryAt 1.068s`). The
   backoff reaches 30 s, so a real host can spin up to 30 s per attempt. This pass's default tick widens the same path
   to a lane at high water with an empty queue. Options: (1, recommended) wake for `nextTick` only while a session is
   up, with a test that counts passes while disconnected and a plant; cost: one row and one pass. (2) Advance
   `nextTick` on every pass without a session; cost: the same, and the first export after a reconnect waits a cadence.
   (3) Leave it; cost: a CPU-bound loop for up to 30 s per reconnect attempt while the collector is away.
2. *The default lane's high-water event can be shed.* The default lane admits non-ERROR records only up to 3,687
   (P1's 10 % reserve), and none of its records is ERROR class, so it never reaches 4,096 and its `shedding` is always
   false. When the tick finds the queue at 3,687, the event itself is shed upstream and reported as a `shed` gap; it
   stays in the local ring and sinks (W13's test shows it). Options: (1, recommended) a row that records this as the
   outcome; cost: a record pass, no code. (2) Admit CSSA's own events into the reserve; cost: a P1 change and a pass.
   (3) Leave it unrecorded.

**Plants.** `scripts/plants/0046-cs2.json` gains 15 and holds 82: P2 (2), P11 (5), P12 (4), P13 (3), P9 (1). Three
pass 4 plants are re-anchored to this pass's lines, each mutation unchanged: W11's (now on the default tick line) and
P9's two `Handle` plants. Each new plant's failure line is in `plant-lines.out`.

**Gates** (outputs under `<scratch>/cssa-cs2a-p5/`, `ci/` and `ci-light/`; every run in the scratch clone of `b885a26`
with CS2's paths; the PowerShell legs on the Windows laptop, per the owner's ruling of 2026-12-23).

| Gate | Host | Result |
| :--- | :--- | :--- |
| Plants, `python3 scripts/plant.py scripts/plants/0046-cs2.json` | the Linux machine | `82/82 plants caught`, exit 0 (`ci/plants-82-linux.out`) |
| Race repeat, `GOMAXPROCS=2 go -C fleet test -race -count=50 -timeout <T> ./cssa/export` (`TestAdaptivePressurePolicy`, `TestPolicyEventRegistration`, `TestLogGapsOnlyAppend` among them) | this macOS machine (`run-heavy`); the Linux machine (`run-on-host --host`, `--race`) | measured `-race -count=1`: 26.021 s (macOS), 39.592 s (Linux). `<T>` 2700 s and 4000 s. Both `ok`, exit 0: 1244.991 s and 2019.888 s (`ci/race-repeat-export-*.out`) |
| Race, `-count=1`, `./cssa ./cssa/logs ./cssa/export ./cssa/internal/core ./cssa/wire ./internal/handshake`; `make race` | the Linux machine | exit 0 (every package `ok`); exit 0 |
| CI lint, `make lint` with GOOS linux, windows, darwin | this macOS machine, `run-heavy` | exit 0, `0 issues.` on each module for each GOOS (`ci/lint-*.out`); the first linux run, before the subtests became functions, exit 2 on `gocognit` (deviation 3) |
| CI vet and test, root `go vet ./...` and `CGO_ENABLED=0 go test ./...`; fleet the same with `GOWORK=off` | the Linux machine | exit 0 on each of the four |
| CI native, `go build`, `go vet`, `go test` of both modules | the Windows laptop; this macOS machine | Windows: exit 0 on each of the six, and the export and logs packages again after the lint change, `ok`; macOS: exit 0 on each of the six |
| CI fault scan: `test_fault_scan_test.py`, `--static`, then the strace scan of both modules | the Linux machine | exit 0, exit 0, exit 0 |
| Fleet consumer smoke | the Linux machine; this macOS machine; the Windows laptop | exit 0 each |
| Installers: `sh -n`, `shellcheck -s sh` and the last line of `install.sh`; `install_test.sh` | this macOS machine; the Linux machine | exit 0 each; `install_test.sh` exit 0 on both |
| Installers, PowerShell: `install_ps1_test.py --shell pwsh` and `--shell powershell`; `release_install_check_test.py` | the Windows laptop | `38 passed, 0 failed` (pwsh), exit 0; exit 0; exit 0 |
| Light CI steps: `go_pin_check.py --toolchain`, `gofmt -l cmd internal fleet` (no output), `go mod tidy -diff` root and fleet (no output), `go vet` both, `ci_contract_check.py` and its test, `fleet_boundary_check.py` and its test, `TestImportBoundaries` and `TestRequirementsNotAboveRoot`, `govulncheck ./...` both modules (no vulnerabilities) | this macOS machine | exit 0 each (`ci-light/`) |
| Records: `check_records.py --check-all`; `markdownlint-cli2` | this macOS machine, in the clone with this entry and the README patch | exit 0; exit 0, `0 issues in 0 files` over 139 files (`ci-light/check-records.out`, `ci-light/markdownlint.out`) |

The release-asset steps (build, smokes, asset scans) were not run: they build and run release binaries (K3).

**Not done.** Part (b). The two findings above. `docs/README.md` is not edited: the row's patch is
`<scratch>/cssa-recpass25/readme-rows.patch`, updated for this entry; `git apply --check` against HEAD is clean.

**Changed in this PLAN.** This entry. The MADR: a dated note in W15's test cell (deviation 1).

### Deviation 4 of Phase CS2 (2026-12-23): record pass 27 and a sixth pass of part (a)

**Found.** A full code review of pass 5 (above) returned FIX REQUIRED. With no session, both lanes' senders loop
without waiting until the next connection attempt (`lane.go:829-836` and `:843-845`, with `pump` at `:719-722`, in
pass 5's tree; the review's probe counted 388,031 passes in 100 ms on the log lane). A `cssa.catalog.put` has no
deadline (`conn.go:139-146`), and the drain waits for the sender before closing the session (`lane.go:903-907`), so
`Shutdown` can hang past its context (the review's probe: still blocked 5 s after a 300 ms context). `onLost` sets
`connecting` for a session never installed (`lane.go:638-640`). The default lane's `shedding` is always false (pass 5's
finding 2). Open question 5: the default lane is not judged while its session is down.

**Owner rulings, 2026-12-23, verbatim.**

| Question | Ruling | Applied |
| :--- | :--- | :--- |
| The review's two exporter bugs | "Pass 6: fix both + tests (Recommended)"; the option read: "Wake for export ticks only while a session is up; bound catalog requests by the 10 s request deadline and close the lane's connection before waiting on shutdown. Each red first on a planted bug, with a CPU-spin test. Also fix the minor 'connecting' state race." | MADR record pass 27: rows D19, D20, D21 and X9 (decided); P11 and P12 notes (open question 5, derived from P12) |
| The default lane's shedding (pass 5's finding 2) | "Pass error class through" (not the recommended option); the option read: "Let error-class records use the 10% reserve so the lane can reach 4,096; shedding then means truly full. Behaviour change in export.go." | MADR record pass 27: row P14, **open**: the premise does not hold (no default-channel record is error class; see the row and pass 6's stop) |

**Why a sixth pass.** The Stop rules make a third build pass a deviation. The owner allowed pass 6 by choosing the
option that named it. Pass 6's scope is D19, D20, D21 and X9 and their plants, red first; the 82 plants and the new ones
re-run on the Linux machine; the 50-run race repeats of `./cssa/export` on the Linux machine and this macOS machine;
and the CI steps the pass touches, the PowerShell legs on the Windows laptop. P14 is not built while it is open. Part
(b) is not in it.

**Pass 6 steps** (part (a); a fresh agent; heavy runs pinned with `run-on-host --host`; evidence in the session scratch
directory).

1. Re-ground at pass 6's start: the review's lines in pass 5's tree (`lane.go:269-270`, `:638-640`, `:719-722`,
   `:829-836`, `:843-845`, `:881`, `:903-907`; `conn.go:139-146`; `export.go:184-195` and `:204`;
   `fleet/cssa/engine.go:650-653`). A moved line is annotated; one whose meaning changed stops the pass.
2. D19, red first. Write `TestNoBusyWaitWithoutSession` and see its loop-pass count fail on pass 5's code. Then, with
   no session, the next wake is the connection attempt and, on the log lane, the pressure tick only.
3. D20, red first. Write `TestCatalogPutDeadline` and see it fail on pass 5's code. Then bound the catalog put by the
   request deadline on the engine's clock; on expiry the session closes.
4. X9, red first. Write `TestShutdownReturnsByItsContext` and see it hang to its guard on pass 5's code. Then the drain,
   once its batches are acknowledged or its context ends, cancels the lane's context (a dial or handshake in progress),
   closes the lane's session and any session being opened, and then waits for its sender.
5. D21, red first. Write `TestLostBeforeInstallKeepsUnavailable` and see it fail on pass 5's code. Then `onLost` sets
   `connecting` only for the installed session.
6. Plants. Add D19 (3), D20 (2), X9 (2) and D21 (1), 8 in all, to `scripts/plants/0046-cs2.json`, which holds 82; it
   then holds 90. Run the file once on the Linux machine; every plant must be `CAUGHT`; each new one's failure line is
   quoted.
7. Gates: `gofmt`, `go vet` and `golangci-lint` for GOOS linux, darwin and windows; `-race -count=1` of the CS2 packages
   on the Linux machine; `GOMAXPROCS=2 go -C fleet test -race -count=50 -timeout <T> ./cssa/export` on the Linux
   machine and this macOS machine (`<T>` from a measured `-race -count=1` run times 50, with margin); the CI steps
   pass 5 ran, on their OS; records: `check_records.py --check-all` and markdownlint. No three-host or full-module run
   beyond those CI steps: the coordinator's, before a push.

**Exit of pass 6.** No blocker. D19, D20, D21 and X9 each tested, their plants and the 82 caught, the repeats pass.
Part (a) is not complete while P14 is open.

**Changed in this PLAN.** The map (D19, D20, D21, X9 and P14 added); Phase CS2's Rows and row split (dated notes); this
entry.

### Phase CS2, part (a), pass 6 (2026-12-23)

**Verdict: D19, D20, D21 and X9 built, each seen red on pass 5's code and green after; stopped on a missing case in
P14 (the shedding ruling's premise does not hold), so P14 is not built. All 90 plants were caught. The probe for D19's
test found two more busy loops, both with a session up, outside this pass's rows (findings below). The 50-run race repeats passed on the Linux machine and this macOS
machine, and every CI step passed but one: the pwsh installer harness on the second Windows laptop, which this pass does
not touch (below).** Nothing is staged or committed. Evidence: `<scratch>/cssa-cs2a-p6/`.

*Resumed.* The first pass 6 agent was stopped by a usage limit after the plants, this macOS machine's run and the light
steps, with its Linux and Windows runs cancelled in their queues. A second agent, on the same day, found the tree's CS2
code byte-identical to the scratch clone those runs used (`compare.py`), re-ran the Linux and Windows steps, and wrote
this entry. No code changed on resumption.

**Owner's word.** "Pass 6: fix both + tests (Recommended)" and "Pass error class through", quoted with their options in
Deviation 4. Stop rule, as the coordinator's brief gives it: "an unexpected state, or the same step failing twice, ends
your task; return the state and evidence. A missing case is a stop: report it with three options, the recommended one
first. Never loosen a test."

**Base.** HEAD `b885a26`; passes 3 to 5 uncommitted in the tree. Every gate ran in a scratch clone of `b885a26` with
only CS2's paths applied (the staging list) and the README row patch. *Host routing (the coordinator, 2026-12-23):*
plants and OS-neutral gates on the second Windows laptop or this macOS machine, only the Linux race repeat, the Linux CI
steps and the strace fault scan on the Linux machine, the PowerShell legs on the Windows laptop. So the 90 plants ran
on the second Windows laptop, not on the Linux machine as step 6 has it.

**Step 1: re-ground.** In pass 5's tree each cited line holds with the meaning Deviation 4 gives it:
`fleet/cssa/export/lane.go:269-270` (the 10 % reserve), `:638-640` (`onLost`'s `setState`, any session), `:719-722`
(`pump` returns with no session), `:829-836` and `:843-845` (`nextWakeLocked`'s tick and flush wakes, and `now`
returned for a past wake), `:881` (`run`'s `t.Reset`), `:903-907` (`drain`: `close(l.stop)`, then `<-l.done`, before
the session is closed); `conn.go:139-146` (`call`, `r := <-ch`); `export.go:184-195` (log records to the log lane)
and `:204` (the default lane's `item` with no `errClass`); `fleet/cssa/engine.go:650-653` (error class only for a log
record at ERROR or above). No line moved.

**Rows built (red, then green).** `red.out`: the four tests against pass 5's exporter code, with this pass's test
helpers.

| Row | Test | Red on pass 5's code |
| :--- | :--- | :--- |
| D19 | `TestNoBusyWaitWithoutSession` | `FAIL the log lane, never connected, made 3 loop passes with the clock fixed (bound 2): it does not wait`; `FAIL the default lane, its session lost, made 290 loop passes with the clock fixed (bound 2): it does not wait` (the count stops once it passes the bound). Its third case (the default lane at high water while down) is green on pass 5, which already did not judge without a session; it pins open question 5 and is red under its plant |
| D20 | `TestCatalogPutDeadline` | `FAIL timed out waiting for the unanswered session closed` (at connect); `FAIL timed out waiting for the unanswered session lost` (at an export tick) |
| X9 | `TestShutdownReturnsByItsContext` | `FAIL Shutdown still blocked 20s after its context ended, a catalog put unanswered at connect`; the same `at an export tick` |
| D21 | `TestLostBeforeInstallKeepsUnavailable` | `FAIL Upstream "connecting" after a session lost before it was installed, want "unavailable"` |

Green: `go test -count=1 -v ./cssa/export`, every test `PASS`, `ok` in 14.163 s (`green-1.out`); the failure messages
were then reworded ("over the bound of 2"), and the plants' runs show the new wording.

**What was built.**

- D19: `nextWakeLocked` counts the request deadlines, the export tick, the log flush and gaps-only timers and the
  heartbeat only while a session is up. With no session the lane waits for `retryAt` and, on the log lane, its
  pressure tick (`policyAt`, which advances each time it is judged), or for a signal. `pump` was already a no-op
  without a session, so open question 5 needed no code: the default lane is judged only at an export tick of a session.
- D20: `lane.call` replaces `conn.call`. It starts a timer of `requestDeadline` on the engine's clock before it sends,
  and on expiry closes the session and returns `errTransport`; both callers (`connect`, `pump`) already close the
  session and back off on an error.
- X9: each lane holds a context, cancelled by its drain, which bounds `connect`'s dial and handshake; `connect`
  records the session it is opening (`opening`) once its reader runs. The drain, once its batches are acknowledged or
  its context ends, cancels the context, sets `halted` under the lane's lock, closes the installed and the opening
  session, then closes `stop` and waits for the sender and for both readers. After `halted`, `connect` installs
  nothing.
- D21: `onLost` sets `connecting` only when the lost session was the installed one.

**Test seams added** (`helpers_test.go`): the fake collector refuses dials (`setRefuse`) and holds `cssa.catalog.put`
replies (`setHoldCatalog`), which `hold` never did; the rig's cleanup releases them, so a red run's cleanup cannot
hang. The tracer counts events from a mark (`countFrom`). `TestLostBeforeInstallKeepsUnavailable` wraps the
exporter's clock (`gatedClock`) so the reader's end, which reads the clock first, runs after the failed connect's
diagnostic; on pass 5's code that order makes the race certain, not occasional.

**Missing case (stop; for the owner): P14.** The ruling "Pass error class through" chose "Let error-class records use
the 10% reserve so the lane can reach 4,096; shedding then means truly full. Behaviour change in export.go." Its
premise does not hold. The engine marks a record error class only when it is a log record at ERROR or above
(`fleet/cssa/engine.go:650-653`), and `Enqueue` sends log records to the log lane only (`export.go:184-195`). No
default-channel record is ever error class, so passing the flag through at `export.go:204` changes nothing: the
default lane still sheds every record at 3,687 (`lane.go:269-270`), and its `shedding` stays false. The brief's red
check ("the default lane must reach 4,096 with error-class records") can only be met by a test that hands the
exporter a flag the engine never sets. Options:

1. *(Recommended)* No reserve on the default lane. P1's 10 % reserve is for ERROR and FATAL log records, which only the
   log lane carries; the default lane admits to 4,096, so its `shedding` means truly full, as the ruling intends.
   Cost: a record pass (P14 decided, notes on P1 and W13), a change in `lane.go`'s `enqueue`, W13's test re-read (its
   shed point moves from 3,687 to 4,096), two plants, and a seventh pass.
2. Mark CSSA's own `cssa.policy.changed` events error class on the default lane, so they use the reserve and are never
   shed before the queue is full. Other records still stop at 3,687, so the lane reaches 4,096 only through those
   events, and `shedding` is true only then. Cost: an engine change (`engine.go:650-653` or the exporter's emit
   path), a record pass, and a seventh pass.
3. Pass the flag through as ruled, and record that the default lane's `shedding` stays false (P11's `shedding` is the
   log lane's only). Cost: a record note; the review's finding stays.

Doing nothing leaves P14 open, part (a) incomplete, and the default lane's policy event reporting `shedding: false`
while it sheds.

**Findings outside this pass's rows (for the owner; nothing changed for them).** A scratch probe of pass 6's code
(`probe-connected.out`; the probe test is not in the tree) counted the lane's loop passes with the clock fixed and a
session up:

1. *Heartbeat due with a request in flight.* With a 2 s interval and an export unanswered for longer than 2 s, the
   heartbeat's wake (`lastSend` + interval) passes, but no heartbeat is sent while a request is in flight, so
   `nextWakeLocked` returns `now` until the reply or the 10 s request deadline: 337,110 passes in 100 ms.
2. *A log record past its 200 ms flush behind a full outbox.* With the outbox at its record limit and the collector
   slow, the queue's oldest record cannot be batched, and its flush wake returns `now` until a reply frees room:
   269,181 passes in 100 ms.

Options: (1, recommended) one row for each, the wake counted only when it can do work (the heartbeat wake only with
nothing in flight; the flush wake only with outbox room), each with D19's loop-count test and a plant; cost: a record
pass and a seventh pass, which can carry P14. (2) Clamp every wake to a minimum step (for example 1 ms); cost: a
smaller spin remains, and every timer is late by up to that step. (3) Leave them; cost: a CPU-bound sender, holding
`l.mu` on every pass, while the collector is slow.

*The pwsh installer harness on the second Windows laptop (not this pass's code).* `install_ps1_test.py --shell pwsh`
failed one case, `prev-running` (R12): `output lacks 'service stop'`. The installer threw the right message, but pwsh
printed it wrapped at the console width, `... run 'mcp-server-magictools service` / `stop'), ...`, and the harness
matches the phrase on one line (`scripts/install_ps1_test.py:509-510`). The scratch path on that laptop's work drive is
longer than on the first Windows laptop, which moves the wrap; pass 5's run there passed, and Windows PowerShell 5.1
passed here. Options: (1, recommended) a record for the installer harness so its text checks ignore console wrapping
(set a wide `$Host` buffer, or join wrapped lines before matching), with a test seen failing on a narrow width; cost: a
small pair outside 0046 and one Windows run. (2) Run the pwsh legs only on the first Windows laptop until then; cost: the
harness stays width-dependent. (3) Leave it; cost: a red pwsh leg on any host with a longer scratch path.

**Plants.** `scripts/plants/0046-cs2.json` gains 8 and holds 90: D19 (3), D20 (2), X9 (2), D21 (1). Two D16 plants are
re-anchored to this pass's lines, each mutation unchanged (`connect`'s first `setState` now follows the context check;
`onLost`'s guard reads `installed && !l.logs`). Each new plant's own failure lines (`plant-lines.out`):

| Plant | Failure |
| :--- | :--- |
| D19 the export tick counted with no session | `FAIL the default lane, its session lost, made 16 loop passes with the clock fixed, over the bound of 2: it does not wait` |
| D19 the log flush timer counted with no session | `FAIL the log lane, never connected, made 72 loop passes with the clock fixed, over the bound of 2: it does not wait` |
| D19 the default lane judged at its tick with no session | `FAIL while the default session is down: 3 cssa.policy.changed events [...], want 0 []` |
| D20 the catalog put waits with no deadline | `FAIL timed out waiting for the unanswered session closed`; `... session lost` |
| D20 a 20 s catalog put deadline | the same two |
| X9 the drain waits for the sender before it closes the session | `FAIL Shutdown still blocked 20s after its context ended, a catalog put unanswered at connect`; the same `at an export tick` |
| X9 the session being opened not closed by the drain | the same, `at connect` |
| D21 onLost sets connecting for any session | `FAIL Upstream "connecting" after a session lost before it was installed, want "unavailable"` |

**Gates.** Every run on a scratch clone of `b885a26` with CS2's paths applied (`ci_steps.py`, `race_and_ci.py` and
`linux_all.py` in `<scratch>/cssa-cs2a-p6/`; logs in its `ci/` and `ci-light/`).

| Gate | Host | Result |
| :--- | :--- | :--- |
| Plants: `scripts/plant.py scripts/plants/0046-cs2.json` (82 and pass 6's 8) | the second Windows laptop | `90/90 plants caught`, exit 0 (`ci/plants-90.out`) |
| `GOMAXPROCS=2 go test -race -count=1 ./cssa/export`, then `-count=50 -timeout 2900s` | this macOS machine | 28.6 s; then exit 0 in 1,330 s (`ci/darwin-all.out`) |
| `GOMAXPROCS=2 go test -race -count=1 ./cssa/export`, then `-count=50 -timeout 4900s` | the Linux machine | 48.1 s; then exit 0 in 2,256 s (`ci/linux-all-2.out`) |
| Darwin CI steps: `go build`, `go vet`, `go test ./...` in both modules; `fleet_consumer_smoke.py`; `sh -n`, last line and `shellcheck -s sh` on `install.sh`; `install_test.sh`; `make lint` for GOOS linux, windows and darwin | this macOS machine | exit 0 each; `golangci-lint`: 0 issues in both modules for each GOOS (`ci/darwin-all.out`) |
| Linux CI steps: `go vet` and `go test ./...` (CGO off) in both modules; `fleet_consumer_smoke.py`; the four `install.sh` steps; `test_fault_scan_test.py`, `test_fault_scan.py --static` and the strace scan; `go test -race -count=1` of the six CS2 packages; `make race` | the Linux machine | exit 0 each (`ci/linux-all-2.out`) |
| Windows CI steps: `go build`, `go vet`, `go test ./...` in both modules; `fleet_consumer_smoke.py`; `release_install_check_test.py` | the second Windows laptop | exit 0 each (`ci/windows-2.out`) |
| `install_ps1_test.py --shell powershell` (Windows PowerShell 5.1) | the second Windows laptop | exit 0 (`ci/windows-2.out`) |
| `install_ps1_test.py --shell pwsh` | the second Windows laptop | **exit 1**: `FAIL prev-running: R12: output lacks 'service stop'`. The installer's message is right; pwsh wrapped it at the console width between `service` and `stop'` (the scratch path on that laptop's work drive is longer than on the first). Not this pass's: CS2 changes neither `scripts/install.ps1` nor `scripts/install_ps1_test.py`, and pass 5's run on the first Windows laptop passed. Put to the owner below |
| Light steps: `go_pin_check.py --toolchain`, `gofmt -l cmd internal fleet`, `go mod tidy -diff` in both modules, `ci_contract_check.py` and its test, `fleet_boundary_check.py` and its test, `TestImportBoundaries` and `TestRequirementsNotAboveRoot`, `govulncheck ./...` in both modules | this macOS machine | exit 0 each; govulncheck: no vulnerabilities (`ci-light/light.out`) |
| Records: `check_records.py --check-all`; `markdownlint-cli2@0.23.2` | this macOS machine | exit 0 each, with the README row patch applied (`check-records.out`, `markdownlint.out`) |

The release-asset steps (build, smokes, asset scans) were not run: they build and run release binaries (K3).

**Not done.** P14 (open). The two findings above and the pwsh harness. Part (b). `docs/README.md` is not edited: the rows' patch is
`<scratch>/cssa-recpass25/readme-rows.patch`, updated for record pass 27 and this entry.

**Changed in this PLAN.** This entry. The MADR and the rest of this PLAN changed at Deviation 4 (record pass 27).

### Deviation 5 of Phase CS2 (2026-12-23): record pass 28 and a seventh pass of part (a)

**Found.** Pass 6 (above) stopped on P14: the ruling "Pass error class through" rests on default-channel records being
error class, and none is (only log records at ERROR or above are, `fleet/cssa/engine.go:650-653`, and they go only to
the log lane, `fleet/cssa/export/export.go:184-195`). Its probe of pass 6's code with a session up found two more busy
loops: a heartbeat due while a request is in flight (337,110 passes in 100 ms) and a log record past its flush while
the outbox is full (269,181 passes in 100 ms). The pwsh installer harness failed on console wrapping on the second
Windows laptop.

**Owner rulings, 2026-12-23, verbatim.**

| Question | Ruling | Applied |
| :--- | :--- | :--- |
| What the default lane does (P14) | "No reserve on the default lane (Recommended)"; the option as pass 6 put it: P1's 10 % reserve is for ERROR and FATAL log records, which only the log lane carries; the default lane admits to 4,096, so its `shedding` means truly full | MADR record pass 28: P14 decided; P1, W13 and P11 notes; the earlier ruling "Pass error class through" superseded for the default lane, with the reason |
| The two busy loops with a session up | "Rows + loop-count tests (Recommended)"; the option: a decided row for each, the wake counted only when it can do work (the heartbeat's only with nothing in flight, the flush's only with outbox room), each with a test that counts loop passes rather than a clock, red first on a plant | MADR record pass 28: rows D22 and D23 (decided) |
| The pwsh harness's console wrapping | "Small record: ignore wrapping (Recommended)" | Not 0046's: a separate small record owns `scripts/install_ps1_test.py`. A pwsh leg that fails only on console wrapping cites it and does not count against CS2 |

**Why a seventh pass.** The Stop rules make a third build pass a deviation. The owner allowed pass 7 by choosing the
option that named it ("a seventh pass, which can carry P14", pass 6's findings). Pass 7's scope is P14, D22 and D23,
each red first on its plants; W13's test re-read for the default lane's new shed point; the 90 plants and the new ones;
the 50-run race repeats of `./cssa/export` on the Linux machine and this macOS machine; and the CI steps on their OS,
the PowerShell legs on the second Windows laptop. Part (b) is not in it.

**Pass 7 steps** (part (a); a fresh agent; heavy runs pinned with `run-on-host --host`; evidence in the session scratch
directory).

1. Re-ground at pass 7's start: `fleet/cssa/engine.go:650-653`; `fleet/cssa/export/export.go:184-195` and `:204`;
   `fleet/cssa/export/lane.go:280-281`, `:443-446`, `:830-831`, `:889-890` and `:896-898` in pass 6's tree. A moved
   line is annotated; one whose meaning changed stops the pass.
2. P14, red first. Write `TestErrorReserveOnLogLaneOnly` and see its default-lane case fail on pass 6's code. Then the
   reserve in `enqueue` applies on the log lane only. Re-read `TestProducerReportsGapReasons` (W13): its burst must pass
   the default lane's 4,096; its assertions do not change.
3. D22 and D23, red first. Write `TestNoBusyWaitWithSession` and see its heartbeat and flush cases fail on pass 6's code
   by loop count (D19's bound of 2). Then the heartbeat's wake counts only with nothing in flight, and the flush's only
   with outbox room for the oldest queued record.
4. Plants. Add P14 (2), D22 (2) and D23 (3), 7 in all, to `scripts/plants/0046-cs2.json`, which holds 90; it then
   holds 97. Run the file once; every plant must be `CAUGHT`; each new one's failure line is quoted.
5. Gates, as pass 6's: `gofmt`, `go vet` and `golangci-lint` for GOOS linux, darwin and windows; `-race -count=1` of the
   CS2 packages on the Linux machine; `GOMAXPROCS=2 go -C fleet test -race -count=50 -timeout <T> ./cssa/export` on the
   Linux machine and this macOS machine (`<T>` from a measured `-race -count=1` run times 50, with margin); the CI steps
   on their OS; records: `check_records.py --check-all` and markdownlint.

**Exit of pass 7.** No blocker. P14, D22 and D23 each tested, their plants and the 90 caught, the repeats pass. Part (a)
is then complete but for the phase's exit check, which is taken once over both parts.

**Changed in this PLAN.** The map (P1, W13 and P14 amended; D22 and D23 added); Phase CS2's Rows and row split (dated
notes); this entry.

### Phase CS2, part (a), pass 7 (2026-12-23)

**Verdict: P14, D22 and D23 built, each seen red on pass 6's code and green after. All 97 plants were caught. The
50-run race repeats passed on the Linux machine and this macOS machine, and every CI step passed but the pwsh installer
harness's console-wrapping case on the second Windows laptop, which is the separate installer record's and not
counted against CS2 (below).** No blocker; no open row. Nothing is staged or committed. Evidence:
`<scratch>/cssa-cs2a-p7/`.

**Owner's word.** "No reserve on the default lane (Recommended)" (P14) and "Rows + loop-count tests (Recommended)" (D22,
D23), quoted with their options in Deviation 5. The owner's choice named a seventh pass. Stop rule, as the coordinator's
brief gives it: "an unexpected state, or the same step failing twice, ends your task; return the state and evidence. A
missing case is a stop: report it with three options, the recommended one first. Never loosen a test."

**Base.** HEAD `fb6eba4` (the coordinator's commit of the 0056 records, on `b885a26`; it touches no CS2 path); passes 3
to 6 uncommitted in the tree. Every gate ran in a scratch clone of `fb6eba4` with only CS2's 35 paths applied (the
staging list) and the README row patch; `compare.py` found the tree's CS2 paths byte-identical to the clone before and
after the host runs.

**Step 1: re-ground.** In pass 6's tree each cited line holds with the meaning Deviation 5 gives it:
`fleet/cssa/engine.go:650-653` (error class only for a log record at ERROR or above); `fleet/cssa/export/export.go:184-195`
(log records to the log lane only) and `:204` (the default lane's `item`, no `errClass`);
`fleet/cssa/export/lane.go:280-281` (the reserve in `enqueue`, either lane), `:443-446` (`formLogsLocked`, nothing formed
without outbox room), `:830-831` (`pump`'s heartbeat, none with a request in flight), `:889-890` (the flush's wake,
whatever the room) and `:896-898` (the heartbeat's wake, whatever is in flight). No line moved.

**Rows built (red, then green).** `red.out`: the new and re-read tests against pass 6's exporter code.

| Row | Test | Red on pass 6's code |
| :--- | :--- | :--- |
| P14 | `TestErrorReserveOnLogLaneOnly` | `FAIL the default lane holds 3687 of 4095 records, want 4095: it keeps no reserve`; the same at `4097 ... want 4096`. Its log-lane case is green on pass 6, which already kept the reserve there; it pins the reserve and is red under its plant |
| D22 | `TestNoBusyWaitWithSession`, its heartbeat case | `FAIL the default lane, a heartbeat due with an export in flight, made 14 loop passes with the clock fixed, over the bound of 2: it does not wait`; `FAIL the default lane's next wake with an export in flight is 3s, want its request deadline 11s` |
| D23 | `TestNoBusyWaitWithSession`, its flush cases | `FAIL the log lane, a flush due behind an outbox at its record limit, made 3 loop passes ...`; `... at its byte limit, made 410 loop passes ...`; each with `FAIL the log lane's next wake behind a full outbox is 250ms, the present: it does not wait`. Its "flush wake with room" case is green on pass 6 and red under its plant |

The pass counts stop once they pass the bound (D19's window), so they vary from run to run. Green: `go test -count=1 -v
./cssa/export`, every test `PASS`, `ok` in 23.990 s (`green-1.out`); after the lint fix below, `ok` again
(`green-2.out`).

**W13's test, re-read.** `TestProducerReportsGapReasons` emitted 4,000 gauge records, past the 3,687 the reserve left;
with no reserve on the default lane that burst no longer sheds. Its burst is now 4,200, past 4,096; its assertions do not
change. It passes on pass 6's code and on pass 7's.

**What was built** (`fleet/cssa/export/lane.go`).

- P14: `enqueue`'s reserve applies on the log lane only (`l.logs && !it.errClass && n >= queueRecords-reserve`); the
  default lane sheds only at 4,096. The constants' comment says so. `export.go` is unchanged.
- D22: `nextWakeLocked` counts the heartbeat's wake only when no batch is in flight, as `pump` sends it.
- D23: `nextWakeLocked` counts the oldest log record's flush only when `logRoomLocked` holds: the outbox has room for
  that record in records and in bytes, counted as `formLogsLocked` counts a batch's first record (its size, its scope's
  bound and one separator). The scope's bound moved into `scopeBytes`, which both use.
- golangci-lint's gocritic asked for `size+scope < bytes` in place of `size+scope+1 <= bytes` (the same test);
  `logRoomLocked` uses it, and the records-only plant was re-anchored to it.

**Test design note.** The spin cases count loop passes with the clock fixed, D19's bound of 2, as the ruling asks. The
cases that pin a wake that must still be counted (the heartbeat one interval after the last; the flush with room) read
`nextWakeLocked` under the lane's lock instead of advancing the fake clock without a settle and waiting for the send: a
pass that reads the clock before `Advance` and resets its timer after it would set the timer one step late, so that form
could hang under `-race -count=50`. Each such read is red under its "never counted" plant.

**Plants.** `scripts/plants/0046-cs2.json` gains 7 and holds 97: P14 (2), D22 (2), D23 (3). Three plants are re-anchored
to this pass's lines, each mutation unchanged: D9's (the reserve's condition now names the log lane) and D19's two
(`nextWakeLocked`'s session block now records whether a request is in flight). Each new plant's own failure lines
(`plant-lines.out`):

| Plant | Failure |
| :--- | :--- |
| P14 the reserve applied on the default lane (pass 6's `enqueue`) | `FAIL the default lane holds 3687 of 4095 records, want 4095: it keeps no reserve`; the same at 4,097 |
| P14 no reserve on the log lane | `FAIL the log lane holds 4096 of 4096 INFO records, want 3687: its 10 % reserve is kept for ERROR and FATAL` |
| D22 the heartbeat's wake counted with a request in flight (pass 6's code) | `FAIL the default lane, a heartbeat due with an export in flight, made 3 loop passes with the clock fixed, over the bound of 2: it does not wait`; `FAIL the default lane's next wake with an export in flight is 3s, want its request deadline 11s` |
| D22 the heartbeat's wake never counted | `FAIL the default lane's next wake after the heartbeat is 1h0m3s, want one interval on, 5s` |
| D23 the flush's wake counted with no room (pass 6's code) | `FAIL the log lane, a flush due behind an outbox at its record limit, made 160 loop passes ...`; `... at its byte limit, made 48 loop passes ...`; each with `... next wake behind a full outbox is 250ms, the present` |
| D23 room counted in records only | `FAIL the log lane, a flush due behind an outbox at its byte limit, made 121 loop passes with the clock fixed, over the bound of 2: it does not wait` |
| D23 the flush's wake never counted | `FAIL the log lane's next wake with room is 1h0m0s, want the record's flush at 200ms` |

**Gates.** Every run on the scratch clone (`.p7ci/` holds pass 6's `ci_steps.py`, `linux_all.py`, `race_and_ci.py`
and pass 7's `win_all.py`; logs in `<scratch>/cssa-cs2a-p7/ci/`). Heavy runs were pinned with `run-on-host --host` or
`run-heavy`, one per host.

| Gate | Host | Result |
| :--- | :--- | :--- |
| Plants: `scripts/plant.py scripts/plants/0046-cs2.json` (90 and pass 7's 7) | the second Windows laptop | `97/97 plants caught`, exit 0 (`ci/windows.out`) |
| `GOMAXPROCS=2 go test -race -count=1 ./cssa/export`, then `-count=50 -timeout 4200s` | this macOS machine | 41.1 s; then exit 0 in 1,883 s (`ci/darwin-all.out`) |
| `GOMAXPROCS=2 go test -race -count=1 ./cssa/export`, then `-count=50 -timeout 6000s` | the Linux machine | 59.5 s; then exit 0 in 2,804 s (`ci/linux-all.out`) |
| Darwin CI steps: `go build`, `go vet`, `go test ./...` in both modules; `fleet_consumer_smoke.py`; `sh -n`, last line and `shellcheck -s sh` on `install.sh`; `install_test.sh`; `make lint` for GOOS linux, windows and darwin | this macOS machine | exit 0 each; `golangci-lint`: 0 issues in both modules for each GOOS (`ci/darwin-all.out`) |
| Linux CI steps: `go vet` and `go test ./...` (CGO off) in both modules; `fleet_consumer_smoke.py`; the four `install.sh` steps; `test_fault_scan_test.py`, `test_fault_scan.py --static` and the strace scan; `go test -race -count=1` of the six CS2 packages; `make race` | the Linux machine | exit 0 each (`ci/linux-all.out`) |
| Windows CI steps: `go build`, `go vet`, `go test ./...` in both modules; `fleet_consumer_smoke.py`; `release_install_check_test.py` | the second Windows laptop | exit 0 each (`ci/windows.out`) |
| `install_ps1_test.py --shell powershell` (Windows PowerShell 5.1) | the second Windows laptop | exit 0 (`ci/windows.out`) |
| `install_ps1_test.py --shell pwsh` | the second Windows laptop | exit 1: `FAIL prev-running: R12: output lacks 'service stop'`; the installer's message is right and pwsh wrapped it between `service` and `stop'`, as in pass 6. Owner ruling 2026-12-23, "Small record: ignore wrapping (Recommended)": the installer harness's own record owns it, and it is not counted against CS2, which changes neither `scripts/install.ps1` nor `scripts/install_ps1_test.py` |
| Light steps: `go_pin_check.py --toolchain`, `gofmt -l cmd internal fleet`, `go mod tidy -diff` in both modules, `ci_contract_check.py` and its test, `fleet_boundary_check.py` and its test, `TestImportBoundaries` and `TestRequirementsNotAboveRoot`, `govulncheck ./...` in both modules, `check_records.py --check-all`, `markdownlint-cli2@0.23.2` | this macOS machine | exit 0 each; govulncheck: no vulnerabilities (`ci/light.out`); the records checks re-run with this entry (`check-records.out`, `markdownlint.out`) |

The release-asset steps (build, smokes, asset scans) were not run: they build and run release binaries (K3).

**Not done.** Part (b). The pwsh harness (the separate record's). `docs/README.md` is not edited: the rows' patch is
`<scratch>/cssa-recpass25/readme-rows.patch`, updated for record pass 28 and this entry.

**Changed in this PLAN.** This entry. The map, Phase CS2's notes and Deviation 5 changed at record pass 28, before the
build.

### Deviation 6 of Phase CS2 (2026-12-23): record pass 29 and an eighth pass of part (a)

**Found.** Pass 7's scratch probe: with the collector's `maxFrameBytes` at 5,000 (batch limit 392) a log record of 355
bytes fits a batch alone but not with its scope's bound (36 bytes) and a separator. `formLogsLocked`'s shed test
(`fleet/cssa/export/lane.go:450`) counts the size alone and its batch test (`:470`) adds the scope (`:495`); the record
is neither shed nor sent, an empty batch returns at `:486` with it queued, and `logRoomLocked` (`:503`) still reports
work. The lane spun (65 loop passes after 5 s) and sent nothing. Reachable when `maxFrameBytes` is about 21 KiB or less
(the floor is 4,096, `fleet/cssa/export/conn.go:276`).

**Owner ruling, 2026-12-23, verbatim.** "Shed it, counting the scope (Recommended)"; the option: "In formLogsLocked, shed
a record when its size plus scope can't fit even alone; it takes the existing shed-and-gap path. One condition, a row,
the probe as a test, and a planted bug. Pass 8." Applied: MADR record pass 29, row D24 (decided).

**Why an eighth pass.** The Stop rules make a third build pass a deviation; the owner's choice named pass 8. Its scope is
D24 alone: the one condition (`shedsLocked`) for the batch former and `logRoomLocked`; `TestLogRecordWithScopeShed`, red
first on pass 7's code; one plant; the 97 plants and the new one; the 50-run race repeats of `./cssa/export`; the lint
for three GOOS; the records checks. Part (b) is not in it.

**Pass 8 steps** (part (a); a fresh agent; gates on a scratch clone of `fb6eba4` with only CS2's paths applied).

1. Re-ground: `lane.go:437-439`, `:450`, `:470`, `:486`, `:495`, `:503` in pass 7's tree.
2. D24, red first: write `TestLogRecordWithScopeShed` (a 5,000-byte frame; seq 0 exactly at the limit with its scope,
   seq 1 one byte over, seq 2 small) and see it fail on pass 7's code by loop count (D19's bound of 2). Then
   `shedsLocked` (over `maxRecordBytes`, or `size + scopeBytes + 1` over the batch limit) replaces the shed test, and
   `logRoomLocked` counts a record that will be shed as work.
3. Plant: the shed test without the scope's bytes. Add it to `scripts/plants/0046-cs2.json` (97 to 98); every plant
   `CAUGHT`.
4. Gates as pass 7's: lint for GOOS linux, darwin and windows; the package's tests on this macOS machine and the Linux
   machine; `GOMAXPROCS=2 -race -count=50 ./cssa/export` on both; `check_records.py --check-all` and markdownlint.

**Exit of pass 8.** No blocker; D24 tested; its plant and the 97 caught; the repeats pass.

**Changed in this PLAN.** The map (D24 added); this entry.

### Phase CS2, part (a), pass 8 (2026-12-23)

**Verdict: D24 built, seen red on pass 7's code and green after. All 99 plants were caught. The 50-run race repeats of
`./cssa/export` passed on the Linux machine and this macOS machine; lint passes for GOOS linux, darwin and windows.** No
blocker; no open row. Nothing is staged or committed. Evidence: `<scratch>/cssa-cs2a-p8/`.

**Owner's word.** "Shed it, counting the scope (Recommended)", quoted with its option in Deviation 6. Stop rule, as the
coordinator's brief gives it: an unexpected state, or the same step failing twice, ends the task; never loosen a test.

**Base.** HEAD `fb6eba4`; passes 3 to 7 uncommitted in the tree. Gates ran in a scratch clone of `fb6eba4` with only
CS2's 35 paths applied (the staging list; pass 8 added no file).

**Step 1: re-ground.** In pass 7's tree `lane.go:437-439` (the batch limit), `:450` (the shed test, size alone), `:470`
(the batch test, with the scope), `:486` (the empty batch's return), `:495` (`scopeBytes`) and `:503` (`logRoomLocked`)
held as the probe described. No line's meaning had changed.

**Row built (red, then green).**

| Row | Test | Red on pass 7's code (`red.out`) |
| :--- | :--- | :--- |
| D24 | `TestLogRecordWithScopeShed` | `FAIL the log lane, a record that fits alone but not with its scope, made 107 loop passes with the clock fixed, over the bound of 2: it does not wait`; `FAIL timed out waiting for the two sendable records appended` |

Green on the fixed code: `go test -count=3 -run '^TestLogRecordWithScopeShed$' ./cssa/export` ok; the CS2 packages
`go test -count=1` exit 0 on this macOS machine and on the Linux machine.

**What was built** (`fleet/cssa/export/lane.go`). `logMaxBytes` (the batch limit, moved out of `formLogsLocked`) and
`shedsLocked` (over `maxRecordBytes`, or the size, the scope's bound and a separator at or over the batch limit) replace
the shed test at `formLogsLocked`; `logRoomLocked` counts a record that will be shed as work whatever the outbox's byte
room. The shed takes the existing path (`addGapLocked(..., reasonShed)`), so the gap is reported by the next append that
carries gaps. golangci-lint's gocritic asked for `size+scope >= limit` in place of `size+scope+1 > limit` (the same test).
The test computes the batch limit itself from the frame (not from `logMaxBytes`), so it runs on pass 7's code; its
records are sized by calibration against a one-byte body, and it checks their sizes (`room`, `room+1`) before the lane
flushes.

**Plants.** `scripts/plants/0046-cs2.json` gains 2 and holds 99 (the second is in the follow-up below): D24 "the shed test without the scope's bytes (pass 7's
condition)" (`return it.size+1 > l.logMaxBytes()`). Caught: `--- FAIL: TestLogRecordWithScopeShed (23.01s)` (the loop
count over the bound and the append timeout, as in the red above). One existing plant was re-anchored: D23 "room counted
in records only" to `logRoomLocked`'s new return line, its mutation unchanged. The first full run found that anchor
missing (97/98, `FAIL D23 room counted in records only: anchor occurs 0 times`); it was fixed and the runs below are of
the fixed file.

**Follow-up in pass 8 (coordinator's word, same day): the `shedsLocked` clause in `logRoomLocked` is pinned.** The
hand-back had left it untested. `TestLogShedNeedsNoOutboxRoom` (`liveness_test.go`) fills the outbox's bytes (a 290-byte
record sent, its reply held, `maxRecordBytes` 300, an outbox of 600 bytes) so less room is left than the next record
needs, then queues a 400-byte record that must be shed. With the clause, the lane's next wake reads as that record's
flush (`nextWakeLocked`, `lane.go:927-929`) and, with the clock moved past it and no reply, the record is shed (queue
empty, one shed range held); its gap is reported once the reply comes. The clause's effect is observable: the shed
happens at its flush, not at the next signal or pressure tick. A first draft settled (signalled) the lane after the
advance and passed under the plant; it was caught by the plant run (`98/99`, `FAIL D24 room ignores the shed: ...
exited 0 with the plant in place`), and rewritten to read the next wake and to settle before advancing, so only the
timer can run the shed. Plant "D24 room ignores the shed" (`logRoomLocked` without the clause) is caught:
`--- FAIL: TestLogShedNeedsNoOutboxRoom`. The file holds 99 plants. Runs: `go test -count=100` of the new test on this
macOS machine (exit 0); the final file's `99/99 plants caught` (this macOS machine, which includes the D23 and D24
plants); `go test -count=1` of the six CS2 packages on this macOS machine and the Linux machine, exit 0 each;
`GOMAXPROCS=2 go test -race -count=50 -run '^(TestLogShedNeedsNoOutboxRoom|TestLogRecordWithScopeShed)$' ./cssa/export`
on both, exit 0 each; `make lint` for GOOS linux, darwin and windows, exit 0 each; `check_records.py --check-all` and
markdownlint, exit 0. The 50-run race repeat of the whole package, above, ran before this test existed.

**Gates.** Scratch clone; heavy runs pinned one per host (`run-heavy` here, `run-on-host --need linux --no-wsl --race`).
After lint's first run found the gocritic note (exit 2 on each GOOS), the code was fixed and every gate re-run on the
final code.

| Gate | Host | Result |
| :--- | :--- | :--- |
| `go test -count=1` of the six CS2 packages | this macOS machine; the Linux machine | exit 0; exit 0 (`darwin.out`, `linux.out`) |
| `scripts/plant.py scripts/plants/0046-cs2.json` (97 and D24's two; 98/98 before the follow-up above) | this macOS machine | `99/99 plants caught`, exit 0 |
| `make lint` for GOOS linux, darwin, windows | this macOS machine | exit 0 each |
| `GOMAXPROCS=2 go test -race -count=1 ./cssa/export`, then `-count=50` | this macOS machine | 41.3 s; then exit 0 in 1,932 s, timeout 4200 s |
| the same | the Linux machine | 58.7 s; then exit 0 in 2,816 s, timeout 5900 s |
| `check_records.py --check-all`; `markdownlint-cli2@0.23.2` | this macOS machine | exit 0 each (`check-records.out`, `markdownlint.out`) |

Not run: the Windows CI steps and the PowerShell legs (the brief's list did not include them; this pass changes no
installer or Windows-only file), and the full-module suites.

**Not done.** Part (b). The pwsh harness (the separate record's). `docs/README.md` is not edited: the rows' patch is
`<scratch>/cssa-recpass25/readme-rows.patch`, updated for record pass 29 and this entry.

**Changed in this PLAN.** This entry; the map (D24) and Deviation 6 changed at record pass 29, before the build.

### Phase CS2, part (b), pass 1 (2026-12-24)

**Verdict: stopped at step 0, before any code.** Every part (b) row is decided, but six cannot be met as written, or
need a file or decision outside part (b)'s scope. The brief makes that a stop before building. No code, test or
plant was written, and no heavy run was started. Nothing is staged or committed. Evidence:
`<scratch>/cssa-cs2b-p1/` (`rows1.txt` and `rows2.txt` hold the part (b) rows as read; `openrows.py` counts the
table).

**Owner's word.** The coordinator's brief for this pass, under the go of 2026-12-22 ("start HFSC P4 alongside CS2",
[Record pass 23 and CS2's go](#record-pass-23-and-cs2s-go-2026-12-22)). Stop rule as the brief gives it: an open
row, or a row that cannot be met as written, stops the pass before code, with three options each.

**Base.** HEAD `042e3da` (part (a) committed). The working tree also holds a `docs/README.md` change and an untracked
`0057-MADR-tool-call-learning-intelligence.md` that are not CS2's; neither was touched.

**Step 0: the state table.** A Python read of the MADR's state table (`openrows.py`): 237 rows, 235 decided, 2 out of
scope, 0 open. No part (b) row in the map is open (A27 is decided with no test of its own).

**Step 0: cited lines at `042e3da`.**

| Citation | At `042e3da` |
| :--- | :--- |
| Follow-up 4: `ring.go:132-134`, `:264-272`, `:276` (at `c43562c`) | `ring.go` is unchanged since `c43562c`. The run type's comment starts at `:132` and the type is `:134-138`; `evictOldest` is `:253-274`, with the run appended at `:272` and `r.prune()` at `:273`; `prune` is `:278`. The meaning holds |
| S22: `fleet/diagnostics/redact.go:14-35` | holds: the four patterns sit in the `var` block at `:11-36` |
| A.6.1 hooks, as the collector calls them (`fleet/internal/handshake/machine.go`) | `PreLookup` `:137-145`, the lookup and `UsableHello` `:309-330` (`usable := ok && answer`), `Verify` and `usable` before `Authorize` `:205`, `Authorize` `:220-237`, the refusal reply `:276-290`. Held as part (a) pass 2 built them |
| `CSSAProtocol()` (`fleet/cssa/wire/protocol.go`) | the accepted hash set at `:74` (the current release's only), `preLookup` at `:206` |
| PS's listener (`fleet/internal/ipc`) | `Config` `ipc.go:56-65`; `Admission{Slots, Queue, QueueWait}` `:33-37`; the socket name `listen_unix.go:66` and `:76`; the temp prefix `:69`; the pipe name `listen_windows.go:54`. `listen_unix.go` changed after `c43562c` (0044's G66 path limit), which no part (b) row cites |

**The six stops.** Each names its evidence and three options, the recommended one first, with its cost.

1. **The collector cannot validate or store a producer's records through `cssa`.** Rows S18 to S22 (collector and
   ingress cases), L2 (ingress), W5 (collector half), W12, W17, A3, A4, D1 to D3, D7, D8, D15, P3, P4 and P5 all need
   a wire record checked against its source's catalog (A.1, A.2, the descriptor and schema references, the S21 state
   rules, S22's pattern-less document resolved at `catalog.put`) and re-redacted by the one policy. That logic is
   unexported in `cssa`: `validate` (`engine.go:558`), `ingest` (`:615`), `prepareCatalog` (`catalog.go:178`),
   `parseSchemas` (`:231`) and `registerCatalog` (`:315`), against the engine's single catalog. The exported or gated
   surface is `Register`, `Emit`, `DecodeRecord`, `ParseSchema`, `Stores`, `Catalog`, `AddCollector` and
   `AttachExporter`. CS2's Files (above) name `fleet/cssa/*.go` only for the credential and exporter options, and
   part (a)'s `AttachExporter`.
   - *Recommended:* a gated per-source ingress in `cssa`, as `AttachExporter` is gated: one source's catalog, built
     by the same `prepareCatalog`, and one validate-redact-hash step built by the same `validate`, so `Emit` and
     ingress share one code path. Cost: CS1-reviewed `engine.go`, `catalog.go`, `validate.go` and
     `internal/core/core.go` change; a record pass adds an A.7 row for the gated method and amends CS2's Files and
     the row split.
   - `collect` re-implements the record and catalog checks over `DecodeRecord`, `ParseSchema`,
     `cssa/internal/schema` and `redact`, held to the engine's by a parity test. Cost: two implementations of A.1 and
     A.2 that can drift, reviewed twice; several hundred lines duplicated.
   - One `cssa.Engine` per managed server inside the collector, with a gated "ingest as stored" method that keeps the
     producer's `seq` and `instanceId`. Cost: a sampler, sinks and lifecycle per source; the gated method still
     changes `engine.go`.
2. **S11's merge has no read that merges.** Row S11 needs a cross-source merge, and "the views stay separate and say
   so". A.4's `SeriesReadParams` names one `source` (MADR:3184), as A.7's `query.SeriesQuery` does; no snapshot,
   series or records read merges across sources; and no result member can say that views were kept apart. Section 3
   names the case (a fleet latency histogram, MADR:937-942) without an API.
   - *Recommended:* define the merge on the series read: `source` `*` (or a `sources` list) merges one descriptor's
     series across the sources whose descriptor hash matches, and the result returns one series per hash group,
     each naming its sources, with a member saying the groups were not merged. Cost: an A.4 DTO change and a new
     schema hash (part (a)'s committed schemas regenerate); a MADR amendment.
   - The same merge in Go only, in the gateway `query.Reader` that `collect` returns; the wire stays one source per
     read. Cost: a merge no out-of-process dashboard can ask for; a MADR amendment to A.7.
   - Move S11 to CS4, where MagicTools' dashboard first draws a fleet view and the merge's caller exists. Cost: S11
     untested until CS4, a second move of one row.
3. **A13's "dead instance" has no oracle.** Section 9 gives CSSA's instances "the same instance, lock, `VERSION`, and
   dead-instance rules as 0044 section 4" (MADR:1842-1845), and 0044's dead instance is one whose `LOCK` is free
   (0044 MADR:854, row S12). CSSA's engine makes the instance directory and `VERSION` with no lock
   (`engine.go:257-263`). CS1's deviation 1 (this PLAN, CS1 pass 1) gave the lock and the janitor to CS2, but CS2's
   steps, Files and row split do not name them. Without them, a dead instance on macOS also leaves its temp-fallback
   socket directory behind.
   - *Recommended:* part (b) builds the instance `LOCK` (an exclusive advisory lock held from `Run` to `Shutdown`,
     0044 section 4's mechanism) and A13's read reports a pointer whose instance lock is free as dead. The janitor
     (dead instance directories and their temp-fallback socket directories) gets a row and a named later phase.
     Cost: `engine.go` changes; a record pass adds a row; CS2's Files amended.
   - A13 judges liveness by dialing the pointer's endpoint: no listener means dead. Cost: A13's wording amended away
     from section 9's rule; no lock and no janitor, so dead directories leak.
   - Part (b) builds the lock and a janitor equal to 0044's (S12 to S16), for CSSA. Cost: the largest; five more rows
     and their plants in this pass.
4. **PS's listener cannot give CSSA's endpoint its name.** Section 6 asserts `<cssa-root>/instances/<id>/run/cssa.sock`
   and `\\.\pipe\<namespace>-cssa-<instance-id>-<endpoint-nonce>` (MADR:1314-1316). `ipc.Listen` binds
   `run/broker.sock` (`listen_unix.go:66`, `:76`), falls back to an `hfsc-` temp directory (`:69`), and names the
   pipe `<namespace>-hfsc-<instance>-<generation>` (`listen_windows.go:54`); `Config` has no field for any of them.
   This is CS2 step 1's stop (a parameter CSSA needs that PS did not provide), and a change to `fleet/internal/ipc`
   beyond A.6.1 stops the phase. Row D5's own case holds either way: an in-process restart keeps the pipe.
   - *Recommended:* an additive `ipc.Config` name setting (the socket file, the temp prefix and the pipe infix), zero
     meaning HFSC's names, under a dated amendment of 0044's PS, with S9 pinning HFSC's defaults, as A.6.1 was done.
     Cost: a reviewed shared package changes; a 0044 record pass; HFSC's listener tests re-run.
   - Amend section 6 to the names PS gives, for CSSA too. Cost: a CSSA socket and pipe named for HFSC, misleading in
     diagnostics; no code change.
   - CSSA passes `<namespace>-cssa` as `Namespace`, so the pipe reads `<namespace>-cssa-hfsc-<id>-<nonce>`, and keeps
     `broker.sock` under its own root; section 6 amended to match. Cost: a name that still says `hfsc`.
5. **D13 and follow-up 4 need `internal/ring`, which part (b) does not own.** D13 trims "the largest ring above its
   share" when the gateway's 128 MiB total is reached, with an `evicted` gap and the error partition untouched. The
   ring evicts only inside `Append` (`ring.go:224`, `evictOldest` `:253`) and exports no trim (`New`, `Next`, `Oldest`,
   `Stats`, `Fits`, `Append`, `Read`, `:159-308`). Follow-up 4, which the row split gives part (b), says itself
   "No row bounds the run list"; no row has been added since.
   - *Recommended:* a record pass adds a row bounding the run list (a cap, with what is reported when it is reached)
     and allows `(*Ring).Trim` in `internal/ring` for D13, both built in part (b) with plants. Cost: CS1's reviewed
     ring changes; one new row; CS2's Files amended.
   - Add only `Trim` for D13 and leave follow-up 4 a follow-up outside CS2. Cost: the gateway's run list stays
     unbounded, the load follow-up 4 names.
   - D13 without a ring change: each ring is created at `min(8 MiB, 128 MiB / sources)`. Cost: rings made before a
     new source arrives keep their size, so D13's "largest ring trimmed first" is not met; D13 amended.
6. **W3's previous-release window is vacuous.** W3 accepts "the current release's [hash and] the previous
   release's", "validated against their own DTOs", and its plant is "the previous release's hash refused". CSSA has
   no previous release: `CSSAProtocol()` accepts the current hash only (`protocol.go:74`), and there are no N−1 DTOs.
   The plant cannot be caught.
   - *Recommended:* `TestSchemaHashWindow` runs over a protocol whose accepted set holds the current hash and a
     synthetic previous one, through an unexported constructor parameter in `wire` that `CSSAProtocol()` fills with
     the current hash only; validation against N−1 DTOs is recorded as vacuous until CSSA's second tag, as S24 is.
     Cost: a test seam in `wire` (part (a)'s package); W3 annotated.
   - Record W3's window case as vacuous until the second tag, like S24, and test only the mismatch now. Cost: the
     window's code path is untested until then.
   - Ship a previous-release hash list in `wire` now (empty) and test it with a test-only list. Cost: a list to
     maintain from the first tag; the same seam.

Doing nothing leaves part (b) unbuilt. Stop 1 alone blocks most of its rows; stops 2 to 6 block S11, A13, the
endpoint's name, D13, follow-up 4 and W3's window. The rows that need none of these (the handshake rows A16 to A21,
A24 to A26, A28 and A29, W1, W2, W4, W10, A5, A6, A10, A11, A22, D6, D12's status case, D14, P7, S9) could
be built first in a pass of their own, if the owner prefers that order.

**Not done.** Steps 1 to 3 of part (b): every row, test and plant; `scripts/plants/0046-cs2.json` is unchanged at 99
cases; no gate. `docs/README.md` is not edited: the 0046 PLAN row's patch against HEAD is
`<scratch>/cssa-cs2b-p1/readme-rows.patch`.

**Changed in this PLAN.** This entry.

### Deviation 7 of Phase CS2 (2026-12-24): record pass 30 and part (b) pass 2

* **Found.** Part (b) pass 1 (above) stopped at step 0 on six cases, each with three options.
* **Owner rulings, 2026-12-24, verbatim.** "Gated ingress method in cssa (Recommended)" (stop 1). "Build lock; add ipc name setting (Recommended)" (stops 3 and 4). "All three as recommended (Recommended)" (stops 2, 5 and 6). "Record pass, then build all (Recommended)" (the order).
* **Decided (MADR record pass 30; 0044's MADR record pass 30).** Stop 1: row S31, `(*Engine).OpenIngress` and `Ingress`, gated as `AttachExporter` is, so `Emit` and ingress share `validate`, `ingest` and `Register`'s catalog steps. Stop 3: rows A31 to A34, the instance `LOCK` (absent, held, stale, concurrent), built in part (b); row A35, the janitor, in CS3. Stop 4: 0044's rows G78 to G80, `ipc.Config.EndpointName` (`cssa`), empty keeping HFSC's names byte for byte, the path limits of G66 and G72 checked on the named path, a name with a separator refused. Stop 2: S11 amended and A.4 with it, the series read with `source` `*`, grouped by descriptor hash, `notMerged` when the groups differ. Stop 5: D13 amended (`(*Ring).Trim`) and row D25 (4,096 runs a partition). Stop 6: W3 amended (the `cssaProtocol` seam; the N−1 half vacuous until the second tag, as S24's).
* **Files added to part (b)'s scope.** The Files paragraph's record pass 30 note (above), and 0044's PS amendment 2.
* **Order (ruling 4).** A fresh reviewer runs a missing-case review of part (b) against both records as amended, with no code. Then part (b) pass 2, a fresh agent, builds the whole of part (b): every row in the split, the new rows included, tests red first, plants in `scripts/plants/0046-cs2.json`, the timing tests at `-race -count=50` with `GOMAXPROCS=2` on this macOS machine. Pass 1 wrote no code; pass 2 is part (b)'s first build. A third pass of part (b) is a stop for the owner.
* **Mapped.** The map gains S31, A31 to A35 and D25, and amends S11, W3, A13 and D13; 0044's PLAN maps G78 to G80. Follow-up 4 is closed into D25.
* **Not done.** No code, test or plant; nothing staged. `docs/README.md` is not edited: the patch of the 0044 and 0046 rows against HEAD is `<scratch>/cssa-cs2b-rec30/readme-rows.patch`.
* **Changed in this PLAN.** CS2's Rows, Steps, Files and Hosts (dated notes); the row split; CS3's opening (A35); the map; follow-up 4; this entry.

### Deviation 8 of Phase CS2 (2026-12-24): record pass 31, the missing-case review's rulings

* **Found.** Deviation 7's missing-case review of part (b), by a fresh reviewer with no code, returned GAPS: three blockers (G1, D25's floor against the error partition's records; G2, no member hands a source's stores to the gateway reader; G3, ingress closed at `Shutdown`'s start while `Emit` stays open to its step 2), five undecided cases (G4 to G8), A34's first plant caught only by chance, minor items M1 to M4, and four of record pass 30's choices left for confirmation.
* **Owner rulings, 2026-12-24, verbatim.** "All three as recommended (Recommended)" (G1 to G3). "All three as recommended (Recommended)" (G4 to G6). "All as recommended (Recommended)" (G7, G8, A34's plant, M1 to M3). "Confirm, count runs in the cap" (the choices; run lists counted inside the 128 MiB total).
* **Decided (MADR record pass 31; 0044's MADR record pass 31).** G1: D25 amended, with D13's one exception, and `TestEvictionRunsBounded`'s error-class leg. G2: row S32. G3: S31 amended. G4: row D26. G5: row S33. G6: row A36, with A31 amended. G7: row A37, with A34 and A35 amended. G8: S11 amended. A34's plant: the step hook in `fleet/cssa/internal/lock`. M1 and M2: S31 amended. M3: 0044's G80 amended. Run lists: row D27. Confirmed: A35 in CS3; the 4,096-run cap with G1's rule; `^[a-z][a-z0-9]{0,15}$` with `hfsc` and `broker` reserved; the names with G2's and G5's members.
* **Files added to part (b)'s scope.** The Files paragraph's record pass 31 note.
* **Order.** Deviation 7's holds: part (b) pass 2, a fresh agent, builds the whole of part (b), these rows included, tests red first, plants in `scripts/plants/0046-cs2.json`. Pass 1 wrote no code, so pass 2 is part (b)'s first build; a third pass of part (b) is a stop for the owner.
* **Mapped.** The map gains S32, S33, A36, A37, D26 and D27, and amends S11, S31, A31, A34, A35, D13 and D25; 0044's PLAN amends G80's row.
* **Not done.** No code, test or plant; nothing staged. The review's M4 (`Stamp` has no `ChildGeneration` and no flag for a record stored without `seq`) is a follow-up for the phase that builds stderr capture, which amends A.7; no part (b) row stores such a record. `docs/README.md` is not edited: the patch of the 0044 and 0046 rows against HEAD is `<scratch>/cssa-cs2b-rec30/readme-rows.patch`.
* **Changed in this PLAN.** CS2's Rows, Files and Hosts (dated notes); the row split; the map; the coverage note; this entry.

### Phase CS2, part (b), pass 2 (2026-12-24)

**Verdict: stopped at a clean point, part (b) not complete.** The pass built the shared primitives part (b) rests on,
each row whole, red first, with its plants caught: the ring's trim, run cap and run bytes, `ipc.Config.EndpointName`,
W3's seam, the instance `LOCK`, the gated ingress and the gateway reader with the series read's `*`, and the gateway's
ring total. The collector itself (the listener, the A.9 handshake server, the credential table, the sessions, the
method handlers, dedup, the run files, the discovery pointer, the readers and subscriptions, the in-process restart) is
not built: it outgrew one pass, and the brief's stop rule puts what remains to the owner rather than leave rows half
built. Nothing is staged or committed. Evidence: `<scratch>/cssa-cs2b-p2/` (`logs/`, `plants_new.py`,
`red_at_head.py`).

**Owner's word.** "Record pass, then build all (Recommended)" (Deviation 7), with record passes 30 and 31 committed at
`fecdde6`.

**Base.** HEAD `fecdde6`. The working tree also holds a `docs/README.md` change and an untracked
`0057-MADR-tool-call-learning-intelligence.md` that are not CS2's; neither was touched.

**Step 0.** The state table (`openrows.py`): 250 rows, 248 decided, 2 out of scope, 0 open; 0044's G78 to G80 decided.
`git diff --stat 042e3da fecdde6` changes documents only, so every code cite of record passes 30 and 31 (grounded at
`042e3da`) holds at `fecdde6`; the cites read during the build (`ring.go`, `engine.go`, `catalog.go`, `core.go`,
`query/series.go`, `wire/protocol.go`, `ipc.go`, `listen_unix.go`, `listen_windows.go`) matched them. No row is open,
and none of the rows built below could not be met as written.

**Rows built, red first, every named plant caught.**

| Row | Test | Where |
| :--- | :--- | :--- |
| D13 | `TestRingTrim`, `TestGatewayRingCapEviction` | `internal/ring`, `collect` |
| D25 | `TestEvictionRunsBounded` (its main and error-class legs) | `internal/ring` |
| D27 | `TestGatewayCapCountsRuns` | `collect` |
| 0044 G78 | `TestEndpointNameDefaultsAreHFSC`, `TestEndpointNamed` (Unix legs here; pipe legs on the Windows laptop) | `internal/ipc` |
| 0044 G79 | `TestSocketPathAtPlatformLimit`, its `cssa` leg | `internal/ipc` |
| 0044 G80 | `TestEndpointNameRefused` (with `hfsc` and `broker`) | `internal/ipc` |
| S31 | `TestIngressMatchesEmit`, `TestIngressGate`, `TestIngressConcurrent`; `TestStoresGateUnforgeable` extended | `cssa` |
| S32 | `TestIngressStoresGate`, `TestGatewayReaderSources`; `TestStoresGateUnforgeable` extended | `cssa`, `query` |
| S33 | `TestIngressGate`, its foreign and reused legs | `cssa` |
| D26 | `TestIngressCloseKeepsStores`, `TestIngressDescriptorReplacedOnRespawn` | `cssa` |
| A34 | `TestInstanceLockConcurrent` (step hook, two probes, 50 cycles; the engine's 50 `Run` and `Shutdown` cycles with a flusher's probe and a probe holding `LOCK` open) | `internal/lock`, `cssa` |

Partly built: W3 (`TestSchemaHashWindow` over `cssaProtocol`; `TestSchemaHashMismatch` is the collector's); S11
(`TestCrossSourceMergeNeedsSameHash` through the gateway reader, every pass 30 and 31 case and plant; the collector's
wire read is not built); A31 and A36 (the engine's half: `Run` takes the `LOCK` after the instance directory and
`VERSION`, `core.Stores.LockReady` and `LockErr`, `TestLockReadyBeforeRun`, `TestLockNotTaken`; the collector's start,
`TestInstanceLockAbsent` and `TestCollectWaitsForLock`, is not built).

**Red.** Each new test was run against HEAD's code with the test files laid over a `git archive HEAD` tree
(`red_at_head.py`, `logs/red-at-head.log`): all seven packages red, the new API undefined. Before the code, against
stubs (the new names with no behaviour): `TestRingTrim` freed 0 bytes and `TestEvictionRunsBounded` stopped at "a
partition holds 4097 and 0 runs, over MaxRuns 4096"; `TestEndpointNameRefused` failed for each of its ten names (`Listen`
nil, `run/` made) and `TestEndpointNamed` bound `run/broker.sock`; `TestSchemasMatchAppendixA` failed on the three new
`SeriesReadResult` members.

**Built.**

* `fleet/cssa/internal/ring/ring.go`: `MaxRuns` (4,096), `RunCost` (a run's size, 40 bytes on 64-bit), `Stats.RunBytes`
  and `Stats.RunsDropped`; `Trim`; eviction recorded once (`recordEviction`), with the cap's `dropRun` evicting both
  partitions' records at or below the dropped run (D25's rule, record pass 31).
* `fleet/internal/ipc`: `Config.EndpointName`, `ErrEndpointName`, the name check first in `Listen`, the socket name and
  temp prefix from the name (`listen_unix.go`), and `endpointPipeName` with `pipeName` kept as HFSC's
  (`listen_windows.go`). `HFSC()` is unchanged.
* `fleet/cssa/wire`: `cssaProtocol(accepted)`, which `CSSAProtocol()` calls with the current hash; `Series` gains
  `descriptorHash` and `sources`, `SeriesReadResult` gains `notMerged`; `schema/1/SeriesReadResult.json` regenerated
  and the schema hash is now `dc82bfb512f4569e32553a0dacb030e014391a8583a8967c96b0f0bbff625c1d` (was `efa228c0…feafe`).
* `fleet/cssa/internal/lock` (new): `Take` (`LOCK.new` with `O_EXCL`, locked without waiting, then renamed), `Release`,
  `Dead` (absent or free is dead; held, or an open that fails, is live; never waits or removes), and the step hook.
* `fleet/cssa`: `engine.go` takes the `LOCK` in `Run` and releases it in `Shutdown` after the flushers and the join,
  before the directory's removal; `validate` became `validateIn(catalog, record, patternFree)` and `ingest`'s head
  `prepare`, its metric and state steps `observeMetric` and `putState`, shared with the ingress; `catalog.go`'s
  `registerInto` (D26's replacement from another instance), `descriptorAny`; `ingress.go` (new): `OpenIngress`,
  `Ingress`, `Checked`, `Stamp`, `KeepStores`; `internal/core/core.go` gains `Source`, `Descriptor`, `LockReady`,
  `LockErr`.
* `fleet/cssa/query`: `gateway.go` (new), `NewGatewayReader` and the `*` merge; `records.go`, `series.go` and
  `snapshot.go` factored so one source's stores are read by one code path; `Series`, `SeriesResult` and `AllSources`.
* `fleet/cssa/collect` (new): `capacity.go`, the gateway's 128 MiB total over records and run lists.

**Plants.** 43 new cases in `scripts/plants/0046-cs2.json` (99 to 142), the G78 to G80 ones there as 0044's PS
amendment 2 places them. This macOS machine: 40 of 40 caught, 3 skipped by `goos` (`logs/plants-all-new-darwin.log`).
The existing plants whose edits touch a changed file (0046-cs1, 0046-cs2, 0044-ps and 0044-p5, 37 cases) re-run here:
35 of 36 caught, 1 skipped (`logs/plants-touched-darwin.log`). 0046-cs1's X6 plant was re-anchored to
`registerInto`'s `checkCatalog(c, p, instance)`, its mutation unchanged. The one not caught here, 0044-ps's "L6 pipe
created with windows.CreateNamedPipe…", carries no `goos` and names a Windows-only test, so on macOS it finds no test
to run; it is pre-existing and runs on the Windows laptop (below).

**Hosts and gates.**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `go test ./cssa/... ./internal/ipc/...` (and `-race` on `./cssa ./cssa/internal/lock`) | this macOS machine | 0 |
| HFSC's `fleet/internal/ipc`, `internal/handshake`, `internal/frame` and `hfsc/broker` tests, PS's unchanged (G79 adds a leg to `TestSocketPathAtPlatformLimit`; the HFSC leg is as before) | this macOS machine; the first three also natively on the Windows laptop | 0; 0 |
| `go test -count=1 -v ./cssa/... ./internal/ipc/... ./internal/handshake/... ./internal/frame/...` natively, with the A34 Windows leg, the G78 pipe legs and the `LockFileEx` legs | the Windows laptop (`run-on-host --host` the Windows laptop) | 0 (second run; the first, below) |
| `go test -race -count=1 ./cssa/... ./internal/ipc/...` | the Linux machine (`run-on-host --host` the Linux machine `--race`) | 0 (its tree predates the `os.Root` change below; `internal/lock` is re-run under race in the next line) |
| `GOMAXPROCS=2 go test -race -count=50 -run ^(TestInstanceLockConcurrent\|TestIngressConcurrent)$ ./cssa ./cssa/internal/lock` | this macOS machine (`run-heavy`); the Linux machine | 0, after the `os.Root` change; 0 |
| plants, this pass's 43 | this macOS machine: 40 of 40 (3 `goos` windows); the Windows laptop: 38 of 38 (5 `goos` linux/darwin) | every case caught on a host its `goos` names |
| plants touching changed files (0046-cs1, 0046-cs2, 0044-ps, 0044-p5) | this macOS machine 35 of 36; the Windows laptop, the five `fleet/internal/ipc` ones, 3 of 4 | the two not caught, L6 on macOS and G72 on Windows, carry no `goos` and name a test of the other platform; each is caught on its own (L6 on the Windows laptop, G72 here) |
| golangci-lint over `./cssa/... ./internal/ipc/...`, `GOOS` linux, darwin, windows | this macOS machine | 0, 0, 0 |
| `go vet`, the three `GOOS`; `gofmt -l` | this macOS machine | 0; no file |
| `scripts/fleet_boundary_check.py` (every case; `changelog-unreleased` skipped, the tag step's) | this macOS machine | 0 |
| `go mod tidy -diff` in `fleet/` | this macOS machine | 0 |
| `make check-records`; markdownlint-cli2 0.23.2 over this PLAN | this macOS machine | 0; 0 |

`FuzzCSSAFrame` is not run: W1 is the collector's and is not built.

**The first Windows run failed, and was fixed once.** `Take` opened `LOCK.new` with `os.OpenFile`, and on Windows the
rename of the open file failed ("being used by another process"), so every engine ran without a `LOCK`. `Take` and
`Dead` now go through an `os.Root` of the directory, as HFSC's `takeLock` and `probeDead` do; its opens share delete
access on Windows. The second run passed, and the A34 plants were re-anchored to the new lines (mutations unchanged)
and caught on both hosts. The same run showed the `-race` plant needs cgo on Windows; it carries `goos` linux and
darwin.

**Deviations and findings, for the owner.** *Resolved 2026-12-24 in Deviation 9: findings 1 to 3 accepted and the record amended (A31's spelling; the Files list); finding 4 decided as row S34 (option a); the split of "Not done" below is Deviation 9's.*

1. **The lock primitives use the standard library, not `golang.org/x/sys`.** Record pass 30 writes the mechanism as
   `unix.Flock` with `LOCK_EX|LOCK_NB` and `LockFileEx`; X3's `TestCSSAImportBoundaries` allows `golang.org/x/sys` in
   `runtimemetrics` and `collect` only, and failed with it in `internal/lock`. The build keeps the mechanism and spells
   it `syscall.Flock` and kernel32's `LockFileEx` and `UnlockFileEx` through `syscall.NewLazyDLL`, resolved at first use
   (X1). No row changes; the record's spelling does.
2. **The step hook's setter is exported inside the internal package.** The hook itself is unexported (`step` in
   `fleet/cssa/internal/lock`); `SetStepHookForTest` sets it, so `cssa`'s and `collect`'s tests can pause a starting
   instance (A34, A36). Only `fleet/cssa` packages can import it.
3. **Test files outside the Files list.** `fleet/cssa/lock_test.go` (A34's and A36's engine legs) and
   `fleet/cssa/export_test.go` (`SetIngressRingBytes`, a test seam for R14's case at ingress, since no record fits a
   source's 4 MiB rings' partitions); and 0046-cs1's X6 plant re-anchored.
4. **Missing case: a named-source derived series at the gateway.** S32 says a named source "reads that source's
   stores, as `NewReader` reads the engine's"; `NewReader`'s derived read takes the manifests from the engine's catalog,
   and `core.Stores` (with S32's members) carries no catalog or manifests, so the gateway reader cannot find a source's
   derived series. As built it answers 3010. Options: (a, recommended) `core.Stores` gains `Manifests func()
   []jsontext.Value` (the source catalog's), and the gateway's derived read takes it; cost: one more member and a test
   leg with its plant. (b) Derived series are read by the dashboard from the manifest and two descriptor reads; cost:
   A.4's derived read is local-only, an A.4 amendment. (c) The gateway's derived read answers 3010 and the row says so;
   cost: no fleet-wide derived series until a later record.
5. **The brief named `fleet/hfsc/ipc`;** the package is `fleet/internal/ipc`, as 0044's PS amendment 2 names it.

**Not done.** The rest of part (b), all of it in `fleet/cssa/collect`: S9; S18 to S22, L2 and P4's collector cases;
W1 (with `FuzzCSSAFrame`, not run), W2, W4, W10, W12, W17 and the collector halves of W5, W6, W13, W14 and W15; W3's
`TestSchemaHashMismatch`; A3 to A7, A9's tap, A10, A11, A13, A14's and A16's halves, A17 to A22, A24 to A26, A28, A29,
A31's and A36's collector legs, A32, A33 and A37; D1 to D3, D5 to D8, D11's half, D12, D14, D15; P3, P5, P7; S11's wire
read. `TestCollectWaitsForLock`'s `-race -count=50` waits for it. `docs/README.md` is not edited: the patch of the
0046 and 0044 PLAN rows against HEAD is `<scratch>/cssa-cs2b-p2/readme-rows.patch`.

**Changed in this PLAN.** This entry.

### Deviation 9 of Phase CS2 (2026-12-24): record pass 32, the rulings on part (b) pass 2's stop

* **Found.** Part (b) pass 2 (above) built eleven units whole, with 43 new plants caught, and stopped at a clean point: the collector (`fleet/cssa/collect`: the listener, the A.9 handshake server, the credential table, sessions, handlers, dedup, run files, discovery, restart) was not built. Its brief's stop rule put the rest to the owner. It also reported five findings: the lock's spelling outside the record (1), the exported step-hook setter (2), test files outside the Files list (3), a missing case (4: a named source's derived series answered 3010 at the gateway) and a wrong package name in the brief (5).
* **Owner rulings, 2026-12-24, verbatim.** "Two passes split by rows (Recommended)" (how the collector is built), "Add Stores.Manifests (Recommended)" (the derived series at the gateway), "Accept both; amend the record (Recommended)" (the lock's spelling; the test seams) and "Code review, then commit (Recommended)" (the eleven built units).
* **Decided (MADR record pass 32).**
  * Ruling 1, pass 3 (the listener, the handshake server, credentials and sessions): S9; W1 (with `FuzzCSSAFrame`), W2, W4, W10; A3 to A7, A10, A11, A17 to A21, A24 to A26, A28, A29; S34 (new); the collector halves of A9 (the frame tap), A14, A16, D11, W6 and W14; the unfinished halves of W3 (`TestSchemaHashMismatch`), A31 (`TestInstanceLockAbsent`, the collector's start) and A36 (`TestCollectWaitsForLock`, with its `-race -count=50`).
  * Ruling 1, pass 4 (the method handlers, dedup, the run files, discovery and restart): W12, W17; A13, A22, A32, A33, A37; D1 to D3, D5 to D8, D12, D14, D15; P3, P5, P7; the collector halves of S18 to S22, L2, P4, W5, W13 and W15 (the cases at the collector's ingress); the unfinished half of S11 (the wire read of `*`).
  * The owner authorised passes 3 and 4. Each is a fresh agent with a self-contained brief; tests red first; plants in `scripts/plants/0046-cs2.json`; the timing tests at `-race -count=50` with `GOMAXPROCS=2` on the macOS machine; the Windows laptop natively and race on Linux before any push (K4). A fifth pass of part (b) is a stop for the owner.
  * Ruling 2, row S34, built in pass 3: `core.Stores.Manifests func() []jsontext.Value` hands the gateway a source's manifests, and its named-source derived read answers from them in place of 3010. Test `TestGatewayDerivedSeries` (and `TestIngressStoresGate` extended), with three plants (the MADR's row). It goes to pass 3 because it is a primitive of the gated stores and the gateway reader, built beside S32's, and needs no listener or handler; pass 4's wire read of derived series rests on it.
  * Ruling 3: the instance lock is spelled with the standard library's `syscall` (`Flock`; `LockFileEx` and `UnlockFileEx` through kernel32), not x/sys, and X3 is unchanged; part (b)'s Files gain `SetStepHookForTest` (the exported setter of `fleet/cssa/internal/lock`'s unexported step hook, importable by `fleet/cssa` packages only), `fleet/cssa/export_test.go` and `fleet/cssa/lock_test.go`.
  * Ruling 4: the eleven built units are reviewed by a fresh code reviewer, then committed; the push waits for the whole phase.* **Files added to part (b)'s scope.** The Files paragraph's record pass 32 note (above).
* **Order.** Code review of pass 2's tree, then its commit (the staging list at `<scratch>/cssa-cs2b-p2/staging-list.txt`, with the README patch regenerated at `<scratch>/cssa-cs2b-p2/readme-rows.patch`); then pass 3, then pass 4, each after the previous one's review and commit. S34's plants are part of pass 3's count.
* **Mapped.** The map gains S34; the coverage note counts 249 decided rows. A31, A36, W3 and S11 keep their map rows; their unfinished halves are placed above.
* **Not done.** No code, test or plant; nothing staged. The brief's package name (`fleet/hfsc/ipc` for `fleet/internal/ipc`, finding 5) needs no record change. `docs/README.md` is not edited: the patch of the 0044 and 0046 rows against HEAD is `<scratch>/cssa-cs2b-p2/readme-rows.patch`.
* **Changed in this PLAN.** CS2's Steps, Files and Hosts (dated notes); the row split; the map (S34); the coverage note; the pass 2 entry's findings heading; this entry.

### Phase CS2, part (b), pass 2: the code review's fixes (2026-12-24)

**Trigger.** Deviation 9's ruling 4: a fresh code review of pass 2's tree returned FIX REQUIRED (its probes and plant
runs in `<scratch>/rv/`). Each fix stays inside a decided row; nothing in the record changes. Each new test leg is
shown red on the reviewed tree (`<scratch>/cssa-cs2b-p2/red-pre/`, `logs/red-review-fixes.log`), then green.

1. **D26, a released source.** Releasing a source after `KeepStores` dropped neither its windows nor, when no read came
   first, its map entry: the review's probe found 57,600 bytes still charged to the gateway's window total. Now
   `releaseLocked` drops every window the source holds (`window.Store.Drop`) and removes its entry, and `OpenIngress`
   sweeps every expired source before it looks one up; the lookup's own expiry test is gone, so the hour is decided in
   `kept` alone. `TestIngressReleaseReturnsWindows` (new, `fleet/cssa`): a gateway total of 40 KiB holds one gauge
   window; after the hour an open of another name leaves one source in the engine and the new source's window is
   charged with nothing refused; an open of the same name after the hour, with no read before it, makes new stores
   (the review's finding 4: the earlier test's 61-minute read deleted the source first, so no test reached the
   branch). Red on the reviewed tree: two sources held, one charge refused. Seams added to
   `fleet/cssa/export_test.go`: `SetGatewayWindowBudget`, `GatewayWindowExhausted`, `IngressCount`.
2. **D26, the hash a series keeps.** Once a new instance's `PutCatalog` replaced a descriptor and before that
   instance stored, the `*` read gave the earlier instance's series under the new hash. Each series now records, in
   `core.SeriesInfo.DescriptorHash`, the hash it was stored under, and the `*` read groups series by it (a source
   with no series yet adds its current hash's group). `TestIngressDescriptorReplacedOnRespawn` gains the leg: an
   integer gauge stored by instance 1, the replacement by instance 2, and the read gives one series under the first
   hash. Red on the reviewed tree: the series read under the second hash.
3. **S33, the use mark.** `Store` checked the channel before it took the mark, so a `Checked` whose first `Store`
   failed (channel `bogus`) stored on its second. The mark is now taken first, after the owner check.
   `TestIngressGate` gains the leg. Red on the reviewed tree: the second `Store` succeeded and two records were
   stored.

**Plants.** Six new cases in `scripts/plants/0046-cs2.json` (142 to 148): a released source keeping its window bytes;
a released source kept in the engine's map; `OpenIngress` sweeping no expired source; the hour read as three hours
(the review's plant, now on `kept`); a series stored without its descriptor hash; the use mark taken after the channel
check. Five ingress plants were re-anchored to the new lines, their mutations unchanged (S31's zero `Checked`, S33's
owner check and per-copy mark, D26's reopen within the hour, now forcing new stores at the lookup). This macOS
machine: part (b)'s 49 cases, 46 of 46 caught, 3 skipped by `goos` (windows) (`logs/plants-fixes-darwin.log`,
`logs/plants-fixes-darwin2.log`); 0046-cs1's 26 plants that edit `engine.go`, `catalog.go`, `query` or
`internal/core`, 26 of 26 caught (`logs/plants-touched2-darwin.log`).

**Gates.**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `go test -count=1 ./cssa/...` | this macOS machine | 0 |
| `go test -race -count=1 ./cssa/...` | the Linux machine (`run-on-host --host` the Linux machine `--race`) | 0 (16 packages) |
| `GOMAXPROCS=2 go test -race -count=50 -run ^TestIngress ./cssa` | this macOS machine (`run-heavy`); the Linux machine | 0; 0 |
| golangci-lint over `./cssa/... ./internal/ipc/...`, `GOOS` linux, darwin, windows; `gofmt -l` | this macOS machine | 0, 0, 0; no file |
| `make check-records`; markdownlint-cli2 0.23.2 over this PLAN | this macOS machine | 0; 0 |
| the Windows legs | the Windows laptop | pending: its system drive showed 1.8 MB free, under the 20 GB the coordinator set, so nothing ran there |

**Notes, not built here.**

* A37's `TestProbeOpenFailsLive` lands with `collect` in pass 4 (Deviation 9's split).
* Follow-up: `trimRings` (`fleet/cssa/collect/capacity.go`) ends at the first `Trim` that frees nothing, even when
  another ring above its share could still be trimmed; D27 says the gateway's trim ends when "a `Trim` frees nothing",
  so this is as decided, and whether to try the next ring is a question for a later record.

**Staging list.** Rewritten from `git status --porcelain`, without the untracked
`0057-MADR-tool-call-learning-intelligence.md` and the working tree's `docs/README.md` change, which are not CS2's.
The README rows come only from `<scratch>/cssa-cs2b-p2/readme-rows.patch`.

### Phase CS2, part (b), pass 3 (2026-12-24)

**Verdict: built, with two stop items for the owner.** Pass 3's 32 rows are built red first and green, with 58 new
plants in `scripts/plants/0046-cs2.json` (148 to 206); pass 2's delta-review gap a is closed by a leg and a plant under
D26; gap b is not decided by any row and is put to the owner below, the rest of the pass built around it; and pass
2's lock test fails on the Windows laptop (finding 4). Nothing is
staged or committed. Evidence: `<scratch>/cssa-cs2b-p3/` (`logs/`, `plants_p3.py`, `red_at_head.py`, `new-cases.json`,
`touched-cases.json`).

**Owner's word.** "Two passes split by rows (Recommended)" (Deviation 9, record pass 32), with pass 2 and its code
review's fixes committed at `87ea0b7`.

**Base.** HEAD `87ea0b7`. The working tree also holds a `docs/README.md` change and an untracked
`0057-MADR-tool-call-learning-intelligence.md` that are not CS2's; neither was touched.

**Step 0.** The state table: 251 rows, 249 decided, 2 out of scope, 0 open (record pass 32). Every pass 3 row is
decided and none is open. The cites read at `87ea0b7`: A31's `fleet/cssa/engine.go` lock path (`Run` at `:241`, the
attempt at `:264-269`); S34's `fleet/cssa/query/derived.go:60` (`findDerived`'s loop over `Manifests`); A.6.1's hooks
in `fleet/internal/handshake/machine.go` (`PreLookup` `:137-145`, the lookup and `UsableHello` `:307-330`, `Verify`
and `usable` `:205`, `Authorize` `:220-237`); `CSSAProtocol()` and `cssaProtocol` (`fleet/cssa/wire/protocol.go:69-98`);
PS's `ipc.Config` and `Admission` (`fleet/internal/ipc/ipc.go:33-37`, `:56-74`); gap a's `fleet/cssa/ingress.go:305-309`
(the release branch of `Stores`, as cited); gap b's `fleet/cssa/query/gateway.go:206`, which is `:207` at `87ea0b7`
(`hg := hashGroupOf(&hgs, sh, d)`), its meaning as cited. Each row could be met as written.

**Rows built, red first.**

| Row | Test | Where |
| :--- | :--- | :--- |
| S9 | `TestSharedPrimitivesKeepHFSCVectors` | `collect` |
| W1 | `TestCSSAFrameRejects`, `FuzzCSSAFrame` | `collect` |
| W2 | `TestNotificationProfile` | `collect` |
| W3 (collector) | `TestSchemaHashMismatch` | `collect` |
| W4 | `TestRequestIDNonEmpty` | `collect` |
| W6 (collector) | `TestLogProfileSeparateSession` | `collect` |
| W10 | `TestProfileMethodScoping` | `collect` |
| W14 (collector) | `TestAuthLimitsHeartbeatSeconds` | `collect` |
| A3 | `TestSourceBindingStamp` | `collect` |
| A4 | `TestInstanceIdBoundAtHello` | `collect` |
| A5 | `TestPeerPIDDiagnosticOnly` | `collect` |
| A6 | `TestRoleFromCredential`, `TestRoleScoping` | `collect` |
| A7 | `TestCredentialRevokedOnExit` | `collect` |
| A9 (collector) | `TestCSSACredentialCanaryAbsent` | `collect` |
| A10 | `TestProducerReconnectsBeyondFour`, `TestReconnectLimitBeforeEviction` | `collect` |
| A11 | `TestConcurrentReaderSessions` | `collect` |
| A14 (collector) | `TestCSSAProfileSelectionCredentialIndependent` | `collect` |
| A16 (collector) | `TestHelloRoleFit` | `collect` |
| A17 | `TestLogsAllowedInUsable` | `collect` |
| A18 | `TestUnknownGrantSameCodePath` (CSSA cases) | `collect` |
| A19 | `TestPreAuthQueueEvictOldest` | `collect` |
| A20 | `TestRunFilesCreatedPrivate` (the DACL leg on the Windows laptop) | `collect` |
| A21 | `TestControlSessionCap` | `collect` |
| A24 | `TestCSSAHelloDecodeCloses`; `TestCSSAHelloSchemaDecoderAgree` | `collect`; `cssa/internal/schema` |
| A25 | `TestBusyOnlyAfterProof` | `collect` |
| A26 | `TestSchemaHashMismatch` (extended) | `collect` |
| A28 | `TestCSSAProtocolComplete` | `collect` |
| A29 | `TestRevokedBetweenHelloAndAuth`, `TestConcurrentAuthsAtCap` | `collect` |
| A31 (the start) | `TestInstanceLockAbsent` | `collect` |
| A36 (collector) | `TestCollectWaitsForLock` | `collect` |
| D11 (collector) | `TestIdleProducerStaysLive` | `collect` |
| S34 | `TestGatewayDerivedSeries`; `TestIngressStoresGate` extended | `query`; `cssa` |
| D26 (gap a) | `TestIngressReleaseReturnsWindows` extended | `cssa` |

**Red.** The new test files laid over a `git archive HEAD` tree (`red_at_head.py`, `logs/red-at-head.log`): `collect`
red (its build: no `Collector`, `session` or `rpcError` at HEAD); `query` red (`TestGatewayDerivedSeries`: every named
read answered 3010, "derived series of source "alpha" are not read at the gateway"); `cssa` red (its build: no
`core.Stores.Manifests`). Two new legs pin behaviour already at HEAD, so they pass there and were seen failing only on
their plants: `TestCSSAHelloSchemaDecoderAgree` (part (a) built `DecodeHello`) and gap a's leg (the release branch
exists; it had no test).

Found and fixed during the build, each by a new test before the fix: a superseded, revoked or shut-down session's
`cssa.closing` could reach the client before its own auth result (`TestConcurrentAuthsAtCap`'s producer leg read a
notification in place of the result; the close now waits for the auth result's write); and the gateway's records read
left `ManagedServer` empty (`TestSourceBindingStamp`; the gateway now stamps each record with its source, A3).

**Built.**

* `fleet/cssa/collect` (new files): `collect.go` (`Options{Namespace, Logger}`, `New`, `Start`, `Endpoint`,
  `Shutdown`, `ErrClosed`, `ErrNoLock`; A36's wait on `LockReady` and A31's refusal; A28's start check; the listener on
  PS with `EndpointName` `cssa`, 16 slots, a queue of 64, the 10 s queue wait, 4 KiB and 256 KiB frames, 2 s and 10 s
  timers; `cssa.session.superseded` registered at `Start`; `Shutdown` registered as an engine flusher);
  `credentials.go` (A.9's table; `MintProducer(ProducerSpec) (Minted, error)` with `Minted.Env()`, the one way to the
  secret; `Revoke`; the lookup; `Authorize`, the cap check and the count in one critical section; newest-wins with the
  event; the limits; the run files); `conn.go` (the handshake through the Machine, the post-auth profile, the write
  lock, `cssa.closing` after the auth result); `methods.go` (role and profile scoping, the heartbeat, a minimal
  `cssa.catalog.put` and `cssa.export` for A3, A4 and W10); `tap.go` (the trace-level frame tap, redacted before
  formatting: a scrub by value of every table secret, then the fleet policy); `runfiles_unix.go`, `runfiles_windows.go`
  (`O_CREAT|O_EXCL` at 0600 in a 0700 run directory; `CREATE_NEW` with a protected user-only DACL on Windows).
* `fleet/cssa/internal/core/core.go`: `Stores.Manifests` (S34). `fleet/cssa/catalog.go`: `manifestList`, a copy.
  `fleet/cssa/ingress.go` and `fleet/cssa/engine.go`: `Manifests` set from the source's and the engine's catalog.
* `fleet/cssa/query/gateway.go`: the named-source derived read (S34) and `ManagedServer` on records reads (A3);
  `fleet/cssa/query/derived.go`: the derived read takes a source's manifests and descriptors (`derivedSource`), so the
  local reader and the gateway share it.

**Choices this pass made within the rows, for the review.**

1. The collector's exported API (above): A.7 names only `collect.New` taking an engine.
2. `reader.json` and `control.json` hold `{credentialId, secret}`, the secret in the wire form.
3. A reader's or a control session's 3001 carries `retryAfterMs` 1000; a producer's is the time until its oldest
   admission leaves the 60 s window.
4. A4: a batch whose `source.instanceId` is not the bound one is answered 3005 with `path` `/source/instanceId` and
   stores nothing; a heartbeat with another `instanceId` is not applied and is counted (a notification has no reply).
5. W10: a log record inside a default session's `cssa.export` is rejected in the dispositions with reason
   `forbidden`; `cssa.logs.append` on a default session, and `cssa.export` or `cssa.catalog.put` on a log session, are
   3009.
6. W2 and W4: a batch is answered -32600 with id `null` and then closed (section 6's -32600 and A.9 step 6's close); an
   id that is not a string of 1 to 64 bytes is -32600 with id `null`, and the session stays open.
7. Pass 4's methods (the reads, `cssa.logs.append`) answer 3010 until pass 4 builds them; `cssa.control.setLevel`
   answers 3010, A.5's answer for a `collect` whose host supplied no function (0047's LV1).
8. `catalogHash` is SHA-256 over the canonical form of the put's params (section 6).

**Findings, for the owner.** *Resolved 2026-12-24 in Deviation 10 (record pass 33): finding 1, `fleet/cssa/query/derived.go` added to the Files list; finding 4, the test fixed and repeated on the Windows laptop; gap b (below) decided under D26 and S11. Findings 2 and 3 stand as written (a follow-up; pass 4's).*

1. **A file outside the Files list.** S34 names `gateway.go`; its derived read shares `fleet/cssa/query/derived.go`
   with the local reader, which changed (`derivedSource`), its outcomes unchanged (`TestDerivedSeries*` green).
2. **`wire.HelloParams` sends `expectedIntervalSeconds: 0` for a reader.** Under `encoding/json/v2`, `omitempty`
   keeps an `int` 0, so a reader or control hello built from the DTO carries the member and `DecodeHello` refuses it
   (A24's range). The exporter always sets it; the first reader client is CS4's dashboard. The collector tests build
   their hellos as maps. Not changed here; a follow-up for the dashboard client (`omitzero`, or the map).
3. **A31's pointer legs** (`TestInstanceLockAbsent`'s pointer to a removed instance and to one with no `LOCK`) need
   A13's discovery read, pass 4's; pass 3 built the start leg, as Deviation 9 places it.
4. **A Windows failure in pass 2's lock test, a stop item.** On the Windows laptop, `TestInstanceLockConcurrent`
   (`fleet/cssa/internal/lock`, row A34, pass 2's) failed in its 50-cycle leg's cleanup: `lock_test.go:142`, the
   cycle's `os.RemoveAll` of an instance directory, "The process cannot access the file because it is being used by
   another process". The leg's prober goroutine loads the running directory, so it can still hold `LOCK` open in `Dead`
   after the cycle stored nil, and Windows refuses the remove. Pass 3 changed no file in `fleet/cssa/internal/lock`;
   pass 2's Windows run passed it once. Options, for the owner:
   * *Recommended:* fix the test: each cycle waits for the prober to acknowledge the cleared directory before its
     `Release` and remove, then the Windows leg repeats (for example `-count=20`) on the Windows laptop. Cost: a
     test-only change to a committed pass 2 file, in a later pass or a follow-up, and one Windows run.
   * Run the leg again on the Windows laptop now, to measure how often it fails, and decide from that. Cost: a queue
     turn on a busy laptop; the defect stays.
   * Leave it to the coordinator's pre-push Windows run (K4). Cost: that run is likely to fail on it.

**Gap b, a stop item: the descriptor an old hash's group is read with.** *Resolved 2026-12-24 in Deviation 10: "Read each group with its own descriptor (Recommended)", the first option below.* At `87ea0b7` the `*` read groups a source's
series by the hash each was stored under (D26), but `hashGroupOf(&hgs, sh, d)` (`fleet/cssa/query/gateway.go:207`)
gives every group the source's current descriptor `d`. Once a respawned instance's `PutCatalog` replaces the
descriptor (hash h2) and before that instance stores, the earlier instance's series form an h1 group that
`checkDims`, `transform` and `groupPoints` read under h2's descriptor. No row decides it: D26 keeps the stored hash, S11
merges by hash, neither names the descriptor an old hash's group is checked and transformed against. Options:

* *Recommended:* the source catalog keeps the descriptor each stored hash named, until no series of that hash
  remains (D12's hour), and a group is checked and transformed against its own hash's descriptor. Cost: a record pass
  amending D26 and S11; a per-hash descriptor history in the catalog; a test leg and a plant (a group read with the
  current descriptor).
* An old hash's group is left out of the `*` read once its descriptor is replaced, so only the current hash's series
  are read; the earlier instance's series reappear nowhere until they expire. Cost: a gap in the fleet view from a
  respawn's `PutCatalog` until the new instance's first record; D26 and S11 amended.
* The current descriptor governs every group, as built, and the record says so. Cost: an incompatible replacement (a
  type or bucket change) checks and transforms old series wrongly, with no error.

Doing nothing leaves the built behaviour (the third option) undecided in the record.

**Plants.** 58 new cases (`plants_p3.py` checks each anchor occurs once), with the 44 existing cases whose edits touch
a file this pass changed (0046-cs1, 0046-cs2, 0044-ps and 0044-p5; `touched-cases.json`), 102 in one run per host:

| Host | New (58) | Touched (44) |
| :--- | :--- | :--- |
| this macOS machine (`run-heavy`; `logs/plants-darwin.log`) | 56 of 56 caught, 2 skipped by `goos` (windows) | 43 of 43 caught, 1 skipped (A34's Windows case) |
| the Linux machine (`run-on-host --host` the Linux machine; `logs/plants-linux.log`) | 56 of 56 caught, 2 skipped | 42 of 43 caught, 1 skipped; not caught: pass 2's "S31 the Ingress's lock removed", whose command runs `-race` with the case's `CGO_ENABLED=0`, which the Linux toolchain refuses ("-race requires cgo"); its `goos` names darwin too, where it is caught |
| the Windows laptop (`logs/plants-windows.log`) | 2 of 2 caught (the A20 Windows cases); the other 56 run on the hosts above | 1 of 1 caught (A34's Windows case; its test also fails unplanted there, finding 4) |

After the race fix below, the eight new cases that edit `conn.go` re-ran on this macOS machine on the final tree: 8 of
8 caught (`logs/plants-conn-darwin.log`). Two plants (A11's ninth reader admitted, A21's third control session
admitted) hung their test to the harness's 300 s limit on the first run, caught by its `panic: test timed out`; both
tests now stop at the failed admission (`Fatalf`), with no wait after it.

**The Linux race repeat found a data race, fixed once.** A superseding session's `cssa.closing` wrote through the older
connection's codec while that connection's goroutine switched the codec to the authenticated ceiling
(`frame.Codec.SetAuthenticated` against `limit()`, `TestConcurrentAuthsAtCap`, 1 run of 50). The close's wait now ends
only after the switch (`markReady` after `SetAuthenticated` in `serve`). Re-run on the fixed tree below.

**Hosts and gates.**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `go test -count=1 ./internal/... ./hfsc/broker ./cssa/...` (20 packages; HFSC's frame, handshake, ipc and broker tests unchanged, S9) | this macOS machine (`run-heavy`) | 0 (before the race fix; `./cssa/collect` again after it, 0) |
| `go test -race -count=1 ./cssa/... ./internal/ipc/...` (17 packages) | the Linux machine (`run-on-host --host` the Linux machine `--race`) | 0 |
| `GOMAXPROCS=2 go test -race -count=50 ./cssa/collect` (every collect test; A29's and A36's included) | this macOS machine (`run-heavy`) | 0 (twice before the fix; once after it) |
| the same | the Linux machine (`run-on-host --host` the Linux machine `--race`) | 1 before the fix (the race above); 0 after it |
| `go test -run '^$' -fuzz '^FuzzCSSAFrame$' -fuzztime 5m ./cssa/collect` | this macOS machine (`run-heavy`) | 0: 21,343,338 executions, 456 corpus entries, no failure |
| `go test -count=1 -v ./cssa/... ./internal/ipc/...` natively, with A20's DACL legs and the `cssa` pipe | the Windows laptop (`run-on-host --host` the Windows laptop) | 1: every package passes but `fleet/cssa/internal/lock` (finding 4); this run's tree predates the race fix and the two `Fatalf` edits |
| `go test -count=1 -v ./cssa/collect` on the final tree | the Windows laptop | 0 (36 tests, A20's DACL legs among them) |
| golangci-lint over `./cssa/... ./internal/...`, `GOOS` darwin, linux, windows; `go vet ./cssa/...`, the three `GOOS`; `gofmt -l` | this macOS machine | 0, 0, 0; 0, 0, 0; no file |
| `scripts/fleet_boundary_check.py` (every case; `changelog-unreleased` skipped, the tag step's) | this macOS machine (`run-heavy`) | 0 |
| `go mod tidy -diff` in `fleet/` | this macOS machine | 0 |
| `make check-records`; markdownlint-cli2 0.23.2 over this PLAN | this macOS machine | 0; 0 |

**Not done.** Pass 4's rows (Deviation 9). The README row is a patch against HEAD,
`<scratch>/cssa-cs2b-p3/readme-rows.patch`; `docs/README.md` is not edited.

**Changed in this PLAN.** This entry.

**Staging list.** `<scratch>/cssa-cs2b-p3/staging-list.txt`, from `git status --porcelain`, without the untracked
`0057-MADR-tool-call-learning-intelligence.md` and the working tree's `docs/README.md` change.

### Deviation 10 of Phase CS2 (2026-12-24): record pass 33, the rulings on part (b) pass 3's stop items

* **Found.** Part (b) pass 3 (above) built its 32 rows and stopped on gap b (no row decides the descriptor an old descriptor hash's group is read with in the gateway's `*` read, `fleet/cssa/query/gateway.go:207` at `87ea0b7`) and on finding 4 (pass 2's `TestInstanceLockConcurrent` fails on the Windows laptop in its 50-cycle leg's cleanup, `fleet/cssa/internal/lock/lock_test.go:142`, because its prober can still hold `LOCK` open), and reported finding 1 (`fleet/cssa/query/derived.go` changed, outside the Files list).
* **Owner rulings, 2026-12-24, verbatim.** "Read each group with its own descriptor (Recommended)"; the option read: "Keep each stored hash's descriptor until its series expire; read each group against its own hash's descriptor. A record pass on D26 and S11, plus a leg and a plant." And "Fix the test; add the file (Recommended)"; the option read: "Fix the test so each cycle waits for the prober to let go, repeat the leg on Windows, and add query/derived.go to the Files list in the same record pass as gap b. Then the code review and commit."
* **Decided (MADR record pass 33).** D26 amended: a replaced descriptor is kept under its hash while a held series names that hash, dropped at a later `PutCatalog` of the source that finds none (and with D12's expiry once pass 4 builds it, and with the source's release); `core.Stores.DescriptorAt`; a hash with no descriptor is left out of the `*` read; the kept descriptors are catalog memory outside D27's ring total, bounded by the source's series cap. S11 amended: each hash group is checked, transformed and computed against its own hash's descriptor. A34: the test fixed (the prober probes under a mutex, under which each cycle clears the running directory before its remove), its outcome unchanged.
* **Files added to part (b)'s scope.** The Files paragraph's record pass 33 note (above): `fleet/cssa/query/derived.go`, and gap b's and the lock test's files.
* **Order.** This pass 3 follow-up (one agent): the records, then gap b red first and green with its plants, then the lock test with its Windows repeats, then the re-runs; then pass 3's code review and its commit; then pass 4.
* **Mapped.** D26's map row gains the two legs, `TestGatewayHashWithoutDescriptor` and three plants; S11's and A34's map rows gain dated notes; the coverage note counts 249 decided rows.
* **Follow-up, not ruled.** The named-source series read has gap b's shape (the MADR's record pass 33 amendment); it waits for the owner.
* **Changed in this PLAN.** CS2's Files (dated note); the map (S11, A34, D26); the coverage note; pass 3's findings and gap b headings (resolved notes); this entry.

### Phase CS2, part (b), pass 3: the rulings' follow-up (2026-12-24)

**Verdict: built.** Deviation 10's records first, then gap b red first and green with its three plants caught, the
lock test fixed and repeated on the Windows laptop, and every re-run green. Nothing is staged or committed. Evidence:
`<scratch>/cssa-cs2b-p3/fu/` (`logs/`, `plants_fu.py`, `reanchor.py`, `record_gates.py`, `lint3.py`).

**Owner's word.** "Read each group with its own descriptor (Recommended)" and "Fix the test; add the file
(Recommended)" (Deviation 10).

**Base.** HEAD `87ea0b7` with pass 3's uncommitted tree. The working tree's `docs/README.md` change and the untracked
`0057-MADR-tool-call-learning-intelligence.md` are not CS2's and were not touched.

**Records.** MADR record pass 33 (D26, S11, A34 and A.7 notes; the amendment) and Deviation 10 here, written before
any code. `scripts/check_records.py --check-all` and markdownlint-cli2 0.23.2 over both records and the patched
`docs/README.md`, on a scratch clone of HEAD with the two records and the README patch laid over it
(`record_gates.py`): 0 and 0, before the code and again on the final records.

**Gap b, built.**

* `fleet/cssa/catalog.go`: `catalog.kept` (by hash), filled by `registerInto`'s replace step with the replaced
  descriptor; `descriptorAt(id, hash)` (the current or a kept descriptor); `pruneKept(held)`.
* `fleet/cssa/ingress.go`: `PutCatalog`, after a successful put, collects the hashes the source's series hold and
  prunes the rest; `Stores` sets `DescriptorAt`. `fleet/cssa/engine.go`: the engine's `Stores` sets it too.
* `fleet/cssa/internal/core/core.go`: `Stores.DescriptorAt func(id, hash string) (d any, ok bool)`.
* `fleet/cssa/query/gateway.go`: `groupSource` and `(*hashGroup).add`, split out of `mergedSeries` (gocognit 53 over
  its 50 with the change in place); each series' group takes its own hash's descriptor; a hash with no descriptor
  leaves the series out and sets `InsufficientData`.

**Red, then green.** Against the code with `DescriptorAt` answering the current hash only (the stub; `logs/red-stub.log`):
`TestIngressDescriptorReplacedOnRespawn` failed on the own-descriptor leg ("points [one point], want the gauge's two
points 1 and 2") and on the kept leg ("DescriptorAt for the gauge's hash, its series held = false"); and
`TestGatewayHashWithoutDescriptor` failed (two series, alpha's under the lost hash and `notMerged`, no
`insufficientData`). Green after the build (`logs/green.log`, `logs/green2.log`).

**The lock test.** `lockCycles` (`fleet/cssa/internal/lock/lock_test.go`): the prober loads the running directory and
probes it under a mutex, under which each cycle clears the running directory before its `Release` and remove; no
sleep. The unsynchronised leg's failure is pass 3's Windows log (`<scratch>/cssa-cs2b-p3/logs/windows-tests.log`).
A34's Windows plant (the `LOCK` left locked when the remove fails) is caught on the fixed test there.

**Plants.** Three new cases in `scripts/plants/0046-cs2.json` (207 to 209): a `*` group read with the source's current
descriptor (gap b as built); a kept descriptor never dropped; a hash with no descriptor read under the current
descriptor. Four existing plants re-anchored to moved lines, mutations unchanged: 0046-cs1's M1 (`Engine.Descriptor`'s
copy; `descriptorAt` added a second identical line), 0046-cs2's S32 and S34 (`Stores`' fields realigned by gofmt) and
S11's `notMerged` (the result line gained `InsufficientData`).

| Host | New (3) | Touched (58: every case in `scripts/plants/` editing a file this follow-up changed) |
| :--- | :--- | :--- |
| this macOS machine (`run-heavy`; `logs/plants-darwin.log`, `logs/plants-new-darwin.log`) | 3 of 3 caught (the first case's first run failed to build, `own` unused; its replacement gained `_ = own`, the mutation unchanged, and the re-run caught it) | 55 of 57 caught, 1 skipped (A34's Windows case); not caught: 0046-cs1's S4 ("a conflicting registration overwrites the first") and S22 ("a non-matching payload accepted at Emit"), whose anchors occur 0 times both in this tree and at `87ea0b7` (stale since part (b) pass 2 changed `checkCatalog` and `validate`; pre-existing, a follow-up) |
| the Windows laptop (`logs/plants-windows.log`) | — | 1 of 1 caught (A34's Windows case) |

**Hosts and gates.**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `go test -count=50 -run TestInstanceLockConcurrent ./cssa/internal/lock` natively | the Windows laptop (`run-on-host --host` the Windows laptop) | 0 |
| `go test -count=1 ./cssa/... ./internal/ipc/...` natively, final tree | the Windows laptop | 0 (17 packages with tests, `internal/ipc` among them) |
| `go test -count=1 ./cssa/...`, final tree | this macOS machine (`run-heavy`); the Linux machine (`run-on-host --host` the Linux machine) | 0; 0 (16 packages each) |
| `GOMAXPROCS=2 go test -race -count=50` of `TestIngressDescriptorReplacedOnRespawn`, `TestGatewayHashWithoutDescriptor` and `TestInstanceLockConcurrent` | this macOS machine (`run-heavy`); the Linux machine (`--race`) | 0; 0 |
| golangci-lint over `./cssa/... ./internal/...` and `go vet`, `GOOS` darwin, linux, windows; `gofmt -l` | this macOS machine | 0, 0, 0 (after the split above; 1, 1, 1 before it: darwin's log showed gocognit on `mergedSeries`, and the re-run overwrote the other two logs); 0, 0, 0; no file |
| `scripts/fleet_boundary_check.py` (`changelog-unreleased` skipped, the tag step's) | this macOS machine (`run-heavy`) | 0 |
| `go mod tidy -diff` in `fleet/` | this macOS machine | 0 |
| `scripts/check_records.py --check-all`; markdownlint-cli2 0.23.2 | a scratch clone (above) | 0; 0 |

**Findings, for the owner.**

1. **The named-source series read has gap b's shape** (the MADR's record pass 33 follow-up): it reads the current
   instance's series against the source's current descriptor. Ruling 1 names the `*` read; not changed here.
2. **Two stale plants, pre-existing:** 0046-cs1's S4 and S22 anchors no longer occur (at `87ea0b7` either), so those
   two cases plant nothing. Re-anchoring them is a follow-up for the review or pass 4.

**Not done.** Pass 3's code review and commit, and pass 4 (Deviation 10's order). The README rows are a patch against
HEAD, `<scratch>/cssa-cs2b-p3/readme-rows.patch`; `docs/README.md` is not edited.

**Changed in this PLAN.** This entry (see Deviation 10 for the rest).

**Staging list.** `<scratch>/cssa-cs2b-p3/staging-list.txt`, rewritten from `git status --porcelain`, without the
untracked `0057-MADR-tool-call-learning-intelligence.md` and the working tree's `docs/README.md` change; it gains
`docs/decisions/0046-MADR-...`, `fleet/cssa/internal/lock/lock_test.go` and `scripts/plants/0046-cs1.json`.

### Deviation 11 of Phase CS2 (2026-12-24): record pass 34, the code review of part (b) pass 3

* **Found.** A fresh code review of part (b) pass 3 and its follow-up (below) returned FIX REQUIRED with no critical finding: a slow peer stalls `Shutdown`, `Revoke` and newest-wins (`closeWith` one connection at a time on the caller's goroutine, `fleet/cssa/collect/conn.go:104-110`; `Shutdown`'s context checked after its loop, `collect.go:366-385`; `credentials.go:164-166`, `:267-268`); a hung reader holds a reader slot (the read deadline cleared after auth, `conn.go:134`); a store past `Check` races a new instance's `PutCatalog`, whose prune drops its hash (`fleet/cssa/ingress.go:191-198`); and four straight fixes: no `jsonrpc` test (`conn.go:336`), the Windows run directory's DACL unchecked (`runfiles_windows.go:52`, the test leg empty at `runfiles_windows_test.go:53`), no test of the prune's second condition (`fleet/cssa/catalog.go:444`), and three 0046-cs1 plant anchors that match nothing (C8's "the first reading reported as a value", S4, S22).
* **Owner rulings, 2026-12-24, verbatim.** "Parallel, bounded by ctx (Recommended)"; the option read: "Notify all connections in parallel; Shutdown/Revoke wait only until their ctx ends, then force-close the rest; supersede inside Authorize doesn't wait on the old session's notify. A row, a slow-peer test and a plant." "Idle timeout from heartbeat (Recommended)"; the option read: "A reader that sends nothing for 3 heartbeat intervals is closed with a reason code, freeing its slot. A row, a test on a fake clock and a plant." "Prune only unheld hashes atomically (Recommended)"; the option read: "PutCatalog prunes a kept descriptor only under the same lock Store uses, after checking no series holds its hash, so an in-flight store keeps its descriptor. A row, a race test (synctest) and a plant."
* **Decided (MADR record pass 34).** Rows A38 (parallel closes bounded by the caller's context; `Revoke(ctx, id) error`; newest-wins does not wait), A39 (a reader silent 30 s on the engine's clock closed with the close reason `idle`) and D28 (the store lock across a metric store's descriptor read and series record, and a put's scan and prune). W1, A7, A10, A20 and D26 amended (dated notes).
* **Files added to part (b)'s scope.** The Files paragraph's record pass 34 note (above).
* **Plants re-anchored, mutations unchanged.** 0046-cs1's C8 "the first reading reported as a value" (the condition gained `|| r.idle < s.prev.idle`), S4 "a conflicting registration overwrites the first" (the conflict branch gained the instance test, record pass 31) and S22 "a non-matching payload accepted at Emit" (the validation moved into `validateIn`'s `check`).
* **Order.** One agent: the records, then each fix red first and green with its plant, then the re-runs; then pass 3's commit.
* **Mapped.** A38, A39 and D28 gain map rows; W1's, A7's, A20's and D26's map rows gain dated notes; the coverage note counts 252 decided rows.
* **Follow-up, not ruled.** A silent control session holds one of its credential's 2 slots (A21); A39 names readers only.
* **Changed in this PLAN.** CS2's Files (dated note); the map (W1, A7, A20, D26; A38, A39, D28 added); the coverage note; this entry.

### Phase CS2, part (b), pass 3: the review's fixes (2026-12-24)

**Verdict: built.** Deviation 11's records first, then each fix: the three ruled rows (A38, A39, D28) red first and
green, the four straight fixes in, every new plant caught, and every re-run green. Nothing is staged or committed.
Evidence: `<scratch>/cssa-cs2b-p3/rf/` (`logs/`, `records.py`, `plants_rf.py`, `combine_rf.py`, `readme_rf.py`,
`lint3.py`).

**Owner's word.** "Parallel, bounded by ctx (Recommended)", "Idle timeout from heartbeat (Recommended)" and "Prune
only unheld hashes atomically (Recommended)" (Deviation 11).

**Base.** HEAD `87ea0b7` with pass 3's and its follow-up's uncommitted tree. The working tree's `docs/README.md` change
and the untracked `0057-MADR-tool-call-learning-intelligence.md` are not CS2's and were not touched.

**Records.** MADR record pass 34 (rows A38, A39, D28; W1, A7, A10, A20 and D26 notes; the amendment) and Deviation 11
here, written before any code. `scripts/check_records.py --check-all` and markdownlint-cli2 0.23.2 over both records
and the patched `docs/README.md`, on a scratch clone of HEAD with the records and the README patch laid over it: 0
and 0, before the code (`logs/record-gates-1.log`) and on the final records.

**Built.**

* A38, `fleet/cssa/collect`: `closeAll(ctx, conns, reason)` (`conn.go`) runs each `closeWith` on its own goroutine and
  waits until all are done or `ctx` ends, then closes the rest with the same reason and returns `ctx.Err()`;
  `Shutdown` uses it and returns its error; `Revoke(ctx context.Context, id string) error` (`credentials.go`) uses it;
  `supersede` runs the older session's `closeWith` on a goroutine counted in `connWG` and emits the event before it
  returns. A connection gains `done`, closed with it. `TestCredentialRevokedOnExit` and three handshake tests call
  `Revoke` through a `rig.revoke` helper; `TestLogProfileSeparateSession` reads the older session's `cssa.closing`
  and close before its close reason, since the close is no longer done when `Authorize` returns (the assertion is
  unchanged).
* A39: `authorize` gives a reader session an idle timer on the engine's clock (`Collector.clock`, from
  `core.Stores.Clock`; `New` refuses an engine with none) and its admission time; `serve` records each frame's time
  and starts `watchIdle`, which closes the session with the close reason `idle` once its last frame is 30 s old
  (`readerIdle`, 3 × `defaultHeartbeat`), and re-arms otherwise; the seam `idleChecked` reports each check.
* D28, `fleet/cssa`: `source.storeLock`, a one-slot channel; `Store` holds it for a metric record's
  `observeMetric` (the descriptor read through the series' record), and `PutCatalog` from its scan of the held hashes
  through `pruneKept`. `observeMetric` takes a seam run between its descriptor read and its series' record
  (`Engine.storeHook`, set by `SetStoreHook` in `export_test.go`; nil for `Emit`).
* W1: `TestCSSAFrameRejects` gains `"jsonrpc":"1.0"` and a frame with no `jsonrpc`; `FuzzCSSAFrame` gains seeds for
  both and an extra member, checks an accepted frame's envelope (`jsonrpc` `"2.0"`, `method`, `params`, optional
  `id`, nothing else), and decodes an accepted `cssa.catalog.put`, `cssa.export` or `cssa.heartbeat` frame's params
  with `decodeParams`, failing when params it accepts name a member the type lacks.
* A20, Windows: `ensureRunDir` checks an existing directory with `checkPrivateDACL` (protected, one allow entry, the
  current user's SID) and fails closed; `runDirNotPrivate` (`runfiles_windows_test.go`) makes the run directory with
  `os.Mkdir` (an inherited DACL), and checks the start fails, nothing is bound and the owner and DACL are unchanged.
* D26: `TestIngressDescriptorReplacedOnRespawn` gains the leg where instance 4 puts the gauge back: `KeptHashes`
  (`export_test.go`) is empty and `DescriptorAt` answers the gauge's hash.

**Red, then green.** Against the tree with the seams in and the behaviour unchanged:
`TestIngressPruneWaitsForStore` failed, "DescriptorAt for the hash the store read = false: the put pruned it while the
store was under way" (`logs/red-cssa.log`); `TestSlowPeerCloseBounded` failed on each leg, "Shutdown returned after
10s, want 1s" with the slow connection closed by `write`, "Revoke returned after 10s" with `Revoke = <nil>`, and
"supersede waited 10s for the older session's notify, want 0" (`logs/red-collect-a38.log`); `TestIdleReaderClosed`
waited for idle checks that never came and the binary's 60 s timeout ended it (`logs/red-collect.log`). Green after
the build (`logs/green-cssa.log`, `logs/green-collect2.log`). The W1 legs and the D26 leg pin behaviour already
built, so they pass on the reviewed tree and were seen failing only on their plants. A20's red is its Windows plant,
which is the reviewed tree's `ensureRunDir` (no DACL check). One test fix on the way, not an assertion change:
`TestIngressPruneWaitsForStore` first read through a `Stores` taken before the store, whose current instance was
still empty; it now takes `Stores` again after the store.

**Plants.** Twelve new cases in `scripts/plants/0046-cs2.json` (210 to 221): A38's four (`Shutdown` and `Revoke` one
at a time, `supersede` waiting, the close at the context's end removed), A39's three (a frame not counted, exactly
30 s idle kept, the idle close removed), D28's lock removed from `PutCatalog`, W1's version check dropped (twice:
`TestCSSAFrameRejects` and `FuzzCSSAFrame`'s seeds), A20's Windows DACL check removed, and D26's second prune
condition removed. Re-anchored, mutations unchanged: 0046-cs1's C8 "the first reading reported as a value", S4 and
S22 (Deviation 11), and pass 3's A7 "revocation leaves sessions open", whose loop A38 replaced. With the 64 other
cases whose edits touch a file this pass changed (`touched-cases.json`):

| Host | Cases | Result |
| :--- | :--- | :--- |
| this macOS machine (`run-heavy`; `logs/plants-mac.log`) | the 11 new non-Windows cases, the 4 re-anchored | 15 of 15 caught |
| the Linux machine (`run-on-host --host` the Linux machine; `logs/plants-linux.log`) | the touched cases a Linux run can judge | 60 of 61 caught; not caught: pass 2's "S31 the Ingress's lock removed" (its command runs `-race` with `CGO_ENABLED=0`, which the Linux toolchain refuses, as in pass 3), caught on this macOS machine (`logs/plants-s31-mac.log`); `plant.py --union` over the four logs: 80 of 80 |
| the Windows laptop (`logs/plants-windows.log`) | A20's new Windows case and the touched Windows cases | 4 of 4 caught |

**Hosts and gates.**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `go test -count=1 ./cssa/...` | this macOS machine (`run-heavy`); the Linux machine (`run-on-host --host` the Linux machine) | 0; 0 (16 packages each) |
| `go test -count=1 -v ./cssa/... ./internal/ipc/...` natively, from `fleet/` | the Windows laptop (`run-on-host --host` the Windows laptop) | 0 (17 packages; A20's directory leg, A38 and A39 among them) |
| `GOMAXPROCS=2 go test -race -count=50 ./cssa/collect` (every collect test) | this macOS machine (`run-heavy`); the Linux machine (`--race`) | 0; 0 |
| `GOMAXPROCS=2 go test -race -count=50 -run '^TestIngress(PruneWaitsForStore\|DescriptorReplacedOnRespawn)$' ./cssa` | this macOS machine (`run-heavy`); the Linux machine (`--race`) | 0; 0 |
| `go test -run '^$' -fuzz '^FuzzCSSAFrame$' -fuzztime 2m ./cssa/collect` | this macOS machine (`run-heavy`) | 0: 11,263,165 executions, 486 corpus entries, no failure |
| golangci-lint over `./cssa/... ./internal/...` and `go vet`, `GOOS` darwin, linux, windows; `gofmt -l` | this macOS machine | 0, 0, 0 (windows 1 before a `G103` note on the ACE's SID cast); 0, 0, 0; no file |
| `scripts/fleet_boundary_check.py` (`changelog-unreleased` skipped, the tag step's) | this macOS machine (`run-heavy`) | 0 |
| `go mod tidy -diff` in `fleet/` | this macOS machine | 0 |
| `scripts/check_records.py --check-all`; markdownlint-cli2 0.23.2 | a scratch clone (above) | 0; 0 |

**Choices for the review.** A39's reason code is the collector's close reason `idle`, with no `cssa.closing`, since
the wire's three reasons do not fit and a fourth changes the schema hash; its interval is 3 × the 10 s default. D28's
lock is a one-slot channel so `synctest.Wait` sees the put durably blocked. `New` now refuses an engine whose stores
carry no `cssa.Clock`.

**Follow-up, not ruled.** A silent control session holds one of its credential's 2 slots (A21); A39 names readers
only (the MADR's record pass 34 amendment).

**Not done.** Pass 3's commit and pass 4 (Deviation 10's order). The README rows are a patch against HEAD,
`<scratch>/cssa-cs2b-p3/readme-rows.patch`; `docs/README.md` is not edited.

**Changed in this PLAN.** This entry (see Deviation 11 for the rest).

**Staging list.** `<scratch>/cssa-cs2b-p3/staging-list.txt`, rewritten from `git status --porcelain`, without the
untracked `0057-MADR-tool-call-learning-intelligence.md` and the working tree's `docs/README.md` change; it gains
`fleet/cssa/export_test.go` and `fleet/cssa/collect/close_test.go`.

### Deviation 12 of Phase CS2 (2026-12-24): record pass 35, `idle` on the wire

* **Found.** The review fixes (above) closed an idle reader with no `cssa.closing`, a choice put to the owner.
* **Owner ruling, 2026-12-24, verbatim.** "Add 'idle' to the wire now (Recommended)"; the option read: "Add an 'idle' closing reason to the wire schema and send it before closing; the schema hash changes before any release, so no compatibility cost yet. A row amendment, a test and a plant."
* **Decided (MADR record pass 35).** A39: `cssa.closing` with reason `idle` before the close; `ClosingParams` gains `idle`; the schema documents and `bundle.sha256` regenerated by `go test ./cssa/wire -run TestSchemasMatchAppendixA -update`, never hand-edited.
* **Files added to part (b)'s scope.** `fleet/cssa/wire/dto.go`, `fleet/cssa/wire/appendix_test.go`, `fleet/cssa/wire/schema/1/ClosingParams.json` and `fleet/cssa/wire/schema/1/bundle.sha256`.
* **Changed in this PLAN.** The map (A39); the coverage note; this entry and the follow-up below.

### Phase CS2, part (b), pass 3: Deviation 12's follow-up (2026-12-24)

**Verdict: built.** Records first (MADR record pass 35 and Deviation 12; `check_records.py --check-all` and
markdownlint-cli2 0.23.2 on a scratch clone with the README patch: 0 and 0), then red, then green. Nothing is staged or
committed. Evidence: `<scratch>/cssa-cs2b-p3/rf/` (`records35.py`, `plants35.py`, `readme35.py`, `logs/`).

* **Red.** `TestIdleReaderClosed` with the `cssa.closing` `idle` assertion: "the silent reader: {...} EOF, want
  cssa.closing idle" (`logs/red35-collect.log`); `TestSchemasMatchAppendixA` with `idle` in the Appendix A
  transcription (`appendix_test.go`): `appendix/ClosingParams` failed (`logs/red35-wire.log`).
* **Built.** `wire.ClosingParams.Reason`'s enum gains `idle` (`dto.go`); `ClosingParams.json` and `bundle.sha256`
  regenerated by `go test ./cssa/wire -run '^TestSchemasMatchAppendixA$' -update`, run twice, since the first run's
  hash is computed from the documents embedded before it rewrote them (its plain re-run then failed "a schema changed
  without the hash"); the hash is now `d5fc5a98ece04fd7288c56d5d6dda6afba306694807d07350e02ec634512bdf0` (was
  `dc82bfb5…`). No vector carries the bundle's hash (A.9's vectors use a fixed one). `watchIdle` calls
  `closeWith(reasonIdle)`.
* **Plants.** Two new cases in `scripts/plants/0046-cs2.json` (222, 223): the close sent with no `cssa.closing`;
  `cssa.closing` sent with reason `shutdown`. A39's "the idle close removed" re-anchored to `closeWith`, its mutation
  unchanged. With the 18 cases touching a file this follow-up changed: 21 of 21 caught on this macOS machine
  (`run-heavy`; `logs/plants35-mac.log`).

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `go test -count=1 ./cssa/...` | this macOS machine (`run-heavy`); the Linux machine (`run-on-host --host` the Linux machine) | 0; 0 (16 packages each) |
| `GOMAXPROCS=2 go test -race -count=50 -run '^TestIdleReaderClosed$' ./cssa/collect` | this macOS machine; the Linux machine (`--race`) | 0; 0 |
| `go test ./cssa/wire` (schemas, hash, A.9 vectors); `scripts/check_catalog_schemas.py` | this macOS machine | 0; 0 |
| `go test -run '^$' -fuzz '^FuzzCSSAFrame$' -fuzztime 1m ./cssa/collect` | this macOS machine (`run-heavy`) | 0: 8,142,745 executions, no failure |
| golangci-lint and `go vet` over `./cssa/... ./internal/...`, `GOOS` darwin, linux, windows; `gofmt -l` | this macOS machine | 0, 0, 0; 0, 0, 0; no file |

**Staging list.** It gains the four `fleet/cssa/wire` files above.

### Phase CS2, part (b), pass 3: the delta review's A20 legs (2026-12-24)

**Found.** The delta review of the review fixes confirmed A38, A39, D28 and findings 4, 6 and 7, and left one gap in
A20 on Windows: `runDirNotPrivate` makes the run directory with an inherited DACL, which `checkPrivateDACL`'s
protected check refuses first, so removing only the entry count or only the SID check went uncaught. No ruling
needed; the row's outcome is unchanged.

**Built.** `fleet/cssa/collect/runfiles_windows_test.go`: `runDirRefused` (the shared leg: the start fails closed,
nothing is bound, the security descriptor unchanged), `runDirNotPrivate` on it, and `TestRunDirDACLRefused` with two
legs made through `CreateDirectory` with an explicit descriptor: a protected DACL naming another trustee alone
(`D:P(A;OICI;FA;;;BA)`) and a protected two-entry DACL (the current user's entry and `BA`'s).

**Red, then green (the Windows laptop, `run-on-host --host` the Windows laptop).** Two new cases in
`scripts/plants/0046-cs2.json` (224, 225), each judged on its own leg: the SID check alone removed, caught by
"--- FAIL: TestRunDirDACLRefused/a_protected_DACL_naming_another_trustee"; the entry count alone removed, caught by
"--- FAIL: TestRunDirDACLRefused/a_protected_two-entry_DACL" (`logs/plants-dacl-windows.log`, 2 of 2). Unplanted,
`go test ./cssa/collect -run 'RunDir' -count=5` from `fleet/`: 0, both legs passing five times
(`logs/win-rundir.log`). Then `go test -count=1 ./cssa/collect` natively: 0 (`logs/win-collect-dacl.log`); golangci-lint over `./cssa/... ./internal/...` with `GOOS` windows: 0 issues; `gofmt -l`: no file.

**Staging list.** Unchanged in paths (the test file and the plant file are already listed).

### Phase CS2, part (b), pass 4 (2026-12-24)

**Verdict: built, with stop items for the owner; CS2 is not complete.** Of pass 4's 31 rows (Deviation 9), 28 are
built whole, red first and green, and D12 in part (its status and respawn legs; its one-hour expiry is stop 3); D7 and
D8 cannot be met inside part (b)'s files and are stops 1 and 2. A31's pointer legs and L1's collector case are built
too. 51 new plants in `scripts/plants/0046-cs2.json` (226 to 276), every one caught, with pass 3's A3 and A4 cases
re-anchored; a 52nd, S21's collector "4 KiB + 1", was not caught twice and is withdrawn (stop 7).
`cssa.snapshot.get` still answers 3010: its wire form is undecided (stop 4). Nothing is staged or committed. Evidence:
`<scratch>/cssa-cs2b-p4/` (`logs/`, `plants_p4.py`, `red_at_head.py`, `hostrun.py`, `new-cases.json`,
`touched-cases.json`, `extra-cases.json`).

**Owner's word.** "Two passes split by rows (Recommended)" (Deviation 9, record pass 32), with pass 3, its review fixes
and record passes 33 to 35 committed at `24d79e3`. This is the last part (b) pass the owner authorised; a fifth is a stop.

**Base.** HEAD `24d79e3`. The working tree also holds a `docs/README.md` change and an untracked
`0057-MADR-tool-call-learning-intelligence.md` that are not CS2's; neither was touched. During the pass another agent's
HFSC work appeared in the working tree (`docs/decisions/0044-PLAN-...`, `fleet/CHANGELOG.md`, files under `fleet/hfsc` and
`scripts/plants/0044-p9.json`); none is CS2's, none was touched, and no `fleet/cssa` package imports `fleet/hfsc`. The
host runs' copies carried it; the staging list leaves it out.

**Step 0.** The state table (`openrows.py`): 254 rows, 251 decided, 2 out of scope, 0 open (S22's struck open text
counts once, decided). Every pass 4 row is decided. Re-grounded at `24d79e3`: A33's `probeDead`
(`fleet/hfsc/janitor.go:61-70`); A37's refused remove, now `fleet/cssa/engine.go:393-394` (was `:336-338` at
`042e3da`; meaning holds) and HFSC's `retryableRemove` (`fleet/hfsc/sys_windows.go:62-64`); S22's four patterns
(`fleet/diagnostics/redact.go:11-36`); the lock probe `lock.Dead` (`fleet/cssa/internal/lock/lock.go:106-133`), which
already answers A31 to A33 and A37 (absent or free is dead; held or unopenable is live). Four rows cannot be met as
written within part (b)'s files (`fleet/cssa/collect/**`), each a stop below: D7 (`Ingress.Store`,
`fleet/cssa/ingress.go:235-294`, never reads `Stamp.Skewed`: the ring header, `:283-284`, has no such member, and
`fleet/cssa/query/records.go:142-143` builds the stored record without it; a skewed metric is placed by its own `time`,
`fleet/cssa/engine.go:594-596`); D8 (`window.Store.Observe`, `fleet/cssa/internal/window/window.go:282-345`, places any
sample, `bucketFor` inserting into the past at `:359-372`, and nothing counts `cssa.late_samples`); D12's expiry leg
(`source.series`, `fleet/cssa/ingress.go:40`, is pruned only at the stores' release, `:137-148`, and
`core.Stores.Series` hands the collector copies); and `cssa.snapshot.get`'s elements (`wire.SnapshotGetResult`'s
`state` and `latest` are A.2 stored records, `fleet/cssa/wire/dto.go:165-166`, while the stores keep no scope, seq or
position for an entity's latest state or a series' latest sample, `fleet/cssa/query/snapshot.go:28-62`).

**Rows built, red first.**

| Row | Test | Where |
| :--- | :--- | :--- |
| W12 | `TestLogResourceStampedByCollector`, `TestExportRefusesStoredMembers` | `collect` |
| W17 | `TestProducerGapEdges` | `collect` |
| A13 | `TestDashboardDiscoveryPointer` | `collect` |
| A22 | `TestDiscoveryPointerContents` | `collect` |
| A31 (pointer legs) | `TestInstanceLockAbsentPointer` (beside pass 3's `TestInstanceLockAbsent`, the start leg) | `collect` |
| A32 | `TestInstanceLockHeld` | `collect` |
| A33 | `TestInstanceLockStale` | `collect` |
| A37 | `TestProbeOpenFailsLive` (mode 000 here and on the Linux machine; held open without sharing on the Windows laptop) | `collect` |
| D1, D2, D3 | `TestDedupIdentical`, `TestDedupConflict`, `TestDedupLowWatermark` | `collect` |
| D5 | `TestCollectorRestartGeneration` | `collect` |
| D6 | `TestStaleAfterThreeIntervals` | `collect` |
| D12 (status, respawn) | `TestSourceStoppedVsUnavailable`, `TestRespawnContinuity` (its expiry leg is stop 3) | `collect` |
| D14 | `TestSourceStatusSkewed` | `collect` |
| D15 | `TestDedupPerInstance` | `collect` |
| P3 | `TestPerSourceFairness` | `collect` |
| P5 | `TestSlowReader` (a live leg; a lagging leg under `testing/synctest`) | `collect` |
| P7 | `TestReaderCaps` | `collect` |
| S18, S19, S20, S21, S22 (collector) | `TestEventCarriesNoAttributes`, `TestSchemaStringRedactionNeverLengthens`, `TestEnvelopeCaps`, `TestStateUpdateRules`, `TestSchemaPatternBeforeRedaction` | `collect` |
| L2 (ingress) | `TestIngressReRedaction` (a planted secret per pass of the policy) | `collect` |
| P4 (collector) | `TestCardinalityCaps` | `collect` |
| W5, W13, W15 (collector) | `TestBatchSplitsAtEitherLimit`, `TestProducerReportsGapReasons`, `TestLogGapsOnlyAppend` | `collect` |
| S11 (wire read) | `TestCrossSourceMergeNeedsSameHash` | `collect` |
| L1 (collector, at exit) | `TestZeroTimeLogAtCollector` | `collect` |

**Red.** The new test files laid over a `git archive HEAD` tree (`red_at_head.py`, `logs/red-at-head.log`): `collect`
red, its build failing on the new API (`gapEntry`, `Pointer`, `pointerName`, `discover`, `ErrUnavailable`,
`onPointer`, and the rest). The behaviour of each row was then seen failing on its plants (below): every row has at
least one plant that removes or breaks its behaviour, and each was caught. The collector halves of S18 to S22, L2 and
P4 pin ingress behaviour `cssa` already had at HEAD, reached now through the wire; they were seen failing only on their
plants.

**Built.** All in `fleet/cssa/collect`; no other code file changed.

* `ingest.go` (new): `cssa.export` and `cssa.logs.append` through one path. A batch over 256 records, or over the frame
  minus the 4 KiB reserve (a log batch: over 64 KiB, A.4), is 3008 (W5); an export of no records, or a log append of
  neither records nor gaps, is 3005 (W15). The gap edges (W17) are checked before anything is stored: a reversed range,
  another reason, a range reaching the bound or including a seq of the batch, and a 65th range are 3005. The dedup
  window per (managed server, `instanceId`, channel) holds the last 8,192 seqs' hashes (`Checked.Hash`); a seq below
  its low watermark is `too_old`, the same hash a duplicate, another hash `invalid_record` (D1 to D3, D15); the windows
  are dropped at a restart and an instance's at its credential's revoke. Gap labels (W13, W17): a report labels its
  numbers with its reason, ignores (and counts) numbers accepted earlier, ignores numbers reported before, and
  re-labels numbers labelled `unknown`; a rejected record (not `too_old`) is labelled `rejected`; a seq below a batch's
  highest, or up to a heartbeat's `seqHighWater`, that nothing accounts for is `unknown`; a record accepted after all
  clears its label. The skew (`sentAt` more than 5 s from the receive time) goes to the source's status and to
  `Stamp.Skewed`, which `Ingress.Store` does not keep (stop 1). Each stored batch wakes the subscriptions (P5).
* `status.go` (new): each managed server's last-seen time, declared interval, skew and end; `MarkStopped`; a source
  unseen for more than three intervals is `stale`; an ended source is `stopped` after `MarkStopped`, else
  `unavailable` (D6, D12, D14).
* `reader.go` (new): `(*Collector).Reader() query.Reader` over every kept source (D26): statuses from the table, the
  snapshot's freshness and generation, the gap labels a page covers, and cursors that carry the receiver generation
  (D5).
* `reads.go` (new): `cssa.records.read`, `cssa.series.read` (S11's `*` on the wire), `cssa.subscribe` and
  `cssa.unsubscribe` (P7: a 17th is 3001 with `retryAfterMs`; an unknown ID 3010), and `cssa.changed` (P5: a bounded
  queue per session; a notice that finds it full marks the subscription lagging, and its next notice carries
  `resnapshot`; producers never wait).
* `discover.go` (new): `current.json` written at `Start`, after the bind, through a private temporary file and a rename
  (A22); `Discover(ctx, root) (Pointer, error)` judges the pointer's instance with `lock.Dead` and dials a live one; a
  dead instance is not dialed; a failed dial is `ErrUnavailable` (A13, A31 to A33, A37).
* `restart.go` (new): `Restart(ctx) error`, the in-process restart (D5): a new receiver generation, the dedup windows
  dropped, every session sent `cssa.closing` `shutdown` and closed (A38's bounded close); the table, listener,
  endpoint, run files, pointer and stores kept.
* `collect.go`, `credentials.go`, `conn.go`, `methods.go`: the new state, the pointer at `Start`, the dispatch, the
  heartbeat through `ingest.go`, the source's end at `Revoke`; `methods.go`'s export moved to `ingest.go`.

**Choices this pass made within the rows, for the review.**

1. The collector's exported API grows by `Reader`, `MarkStopped`, `Restart`, `Discover`, `Pointer` and
   `ErrUnavailable`; A.7 names only `collect.New`.
2. A collector cursor is base64url of the receiver generation's 16 bytes followed by the ring cursor's bytes (at most
   126 characters, under A.1's 128); the Go `Reader` and the wire share it.
3. A gap label sits at the ring position of the next record when it was learned; a page reports the labels in its
   position range, and at the ring's head every label from its start, so a label with no record after it is reported
   again until one follows. Labels are kept 4,096 per managed server and channel, the lowest positions dropped first.
   `unknown` is given only above a number already seen, never below an instance's first seq. A reported number below
   the dedup window is labelled, since the window cannot say it was accepted.
4. A restart's `cssa.closing` reason is `shutdown`, the nearest of A.4's four.
5. Subscriptions may name the `log` kind; a session's notice queue holds 64; `cssa.changed`'s watermark is the
   collector's count of stored batches.
6. Staleness uses the interval the source's default session declared; any batch or heartbeat, either channel, sees the
   source. The gateway calls `MarkStopped` before `Revoke` for a child it stops on purpose.
7. `current.json` is not removed at `Shutdown`: the `LOCK` decides it (A31). A pointer that cannot be written fails
   `Start`.
8. `ExportResult.cursor` stays empty (diagnostics only, A.4).

**Stop items, for the owner.** Each names its evidence and three options, the recommended one first, with its cost.

1. **D7: a skewed batch's records are neither flagged nor placed by receive time.** Evidence in step 0. The collector
   computes the skew (`ingest.go`'s `skewOf`) and passes `Stamp.Skewed`; nothing stores it, so `TestClockSkew` cannot
   pass and `TestReplayedOutboxNotSkewed` would pass vacuously. Neither was written.
   * *Recommended:* a record pass adds to part (b)'s files: `ring.Header` gains the skewed flag, `Ingress.Store` sets it
     and places a skewed metric's window sample at `Stamp.Observed`, and `readRing` returns `skewed`. Cost: the
     CS1-reviewed ring, `ingress.go`, `engine.go` (`observeMetric`'s time) and `query/records.go` change; another build
     pass with plants.
   * The collector keeps its own skewed set per (source, instance, seq) and stamps its reads; placement unchanged.
     Cost: a second store to evict in step with the ring; "placed by receive time" unmet, so D7 amended.
   * D7 amended to drop the stored member, leaving D14's source status. Cost: A.2 and the schema hash change; per-record
     skew is lost.
2. **D8: no late-sample rule exists.** Evidence in step 0. The collector cannot keep a late sample out of the windows
   while it stores the record, since `Store` runs `observeMetric` for every metric.
   * *Recommended:* a record pass decides "closed" (the bucket's end against the series' newest bucket, or against the
     receive time) and adds `internal/window`, `engine.go` and `ingress.go`: `Observe` refuses a late sample without
     moving the series' previous sample, so the next cumulative sample carries the total, and the gateway counts it in
     `cssa.late_samples`. Cost: CS1-reviewed window code; another build pass.
   * `Stamp` gains a flag that stores a record without its window step, set by the collector from the receive time.
     Cost: an ingress API change; `Emit`'s path is never late-checked.
   * Move D8 to CS3 with that decision. Cost: D8 untested in CS2, so CS2's exit stays open on it.
3. **D12: an exited instance's series are not evicted after one hour.** Evidence in step 0. D26's record pass 33 text
   ("once pass 4 builds it") places the expiry, and the kept descriptor's drop with it, in `ingress.go` and
   `catalog.go`, outside part (b)'s files.
   * *Recommended:* a record pass adds `ingress.go` (and the `pruneKept` call): a sweep at `Store` and `OpenIngress`
     drops each series whose instance is not current and whose last record is an hour old, its window and any kept
     descriptor no held series names; `TestRespawnContinuity` gains the expiry leg on the fake clock, with plants. Cost:
     reviewed ingress code; another build pass.
   * The collector drops an exited instance's windows through `core.Stores.Windows.Drop`, and the gateway reader leaves
     out series of instances older than the hour. Cost: the series map keeps stale entries until release; expiry decided
     in two places.
   * D12 amended: an exited instance's series live until the source's stores are released. Cost: repeated respawns
     within the hour fill the 2,000-series cap with dead instances' series.
4. **`cssa.snapshot.get`'s elements have no decided wire form.** Evidence in step 0. Pass 4 builds the Go reader's
   snapshot (D6's freshness and generation) and leaves the wire method at 3010, as pass 3 left it.
   * *Recommended:* amend A.4 so `SnapshotGetResult`'s `state[]` and `latest[]` are query's `StateEntry` and
     `LatestPoint`, regenerate the schemas and hash (no release yet), and build the handler with a test. Cost: a record
     pass; `wire` changes; another build pass.
   * Build each element from the ring's newest record of its entity or series. Cost: a ring scan per snapshot; an entity
     whose record was evicted vanishes though its state is kept, against D6's "last state kept".
   * Fill stored records with made-up members (scope `cssa.snapshot`, no seq, position 0). Cost: members a reader cannot
     tell from real ones.
5. **Follow-up: a silent control session holds one of its credential's 2 slots** (A21; A39 closes idle readers only). A
   control session may call only `cssa.control.setLevel`, so it has no harmless request to stay active with.
   * *Recommended:* close a control session idle 30 s as A39 closes a reader (`cssa.closing` `idle`), and have dashboards
     open a control session per dial. Cost: a handshake per dial; A21 and A39 amended; a test and plant.
   * Allow `cssa.heartbeat` on a control session as its keep-alive, and close one silent 30 s. Cost: W2 and A.9's
     notification list amended.
   * Leave it: a hung dashboard holds a control slot until a revoke or shutdown; a third dashboard still reads. Cost:
     one hung dashboard halves control capacity.
6. **Follow-up: a named-source series read has gap b's old-descriptor shape.** `gateway.Series`' named branch reads the
   source's current instance's series with the current descriptor (`fleet/cssa/query/gateway.go:153-157` at
   `24d79e3`). Between a respawn's `PutCatalog` that replaces a descriptor and the new instance's first record, the
   current instance is still the old one, whose series were stored under the replaced hash.
   * *Recommended:* the named read checks and transforms each series against its stored hash's descriptor
     (`DescriptorAt`), as S11's `*` read does, leaving out a series whose hash has none (`insufficientData`). Cost: a
     record pass on S32 and S11; a `query` change, a test leg and a plant.
   * The named read leaves out series whose stored hash is not current, with `insufficientData`. Cost: the named view
     is empty from the replacing put until the new instance's first record.
   * Record the built behaviour: the named read uses the current descriptor. Cost: an incompatible replacement reads
     old series wrongly, with no error.

7. **S21's collector plant "a payload of 4 KiB + 1 accepted" is not caught, twice; withdrawn.** The first run's test
   sent a payload well over 4 KiB + 1, so the plant's bound of 4,097 still refused it (`logs/mac-plants.log`,
   `logs/linux-plants.log`); the test now sends exactly 4,097 bytes and asserts so. The second run still passed with the
   plant in place (`logs/mac-extras.log`, `logs/linux-extras.log`, `logs/windows-extras.log`): the bound is checked
   twice, by `checkState` before redaction (`fleet/cssa/validate.go:388`) and by the state store after it
   (`fleet/cssa/internal/state/state.go:102`), and the plant (0046-cs1's S21 edit, reused) loosens only the second. The
   brief's stop rule ends the step there, so the case is not in `scripts/plants/0046-cs2.json`. S21's other two
   collector plants (a revision equal to the stored one; a second update within 1 s) are caught. 0046-cs1's S21 case,
   whose CS1 test also sends a payload over 4,097 bytes, has the same shape and is pre-existing.
   * *Recommended:* the plant loosens both checks (`validate.go:388` and `state.go:102`) against the exact-4,097-byte
     test, re-run on this macOS machine and the Linux machine, and 0046-cs1's S21 case is checked the same way. Cost: two
     plant runs.
   * Plant only `validate.go:388`, the check that refuses first at ingress. Cost: the store's own bound stays unplanted
     from the collector.
   * Leave S21's collector "4 KiB + 1" case unplanted. Cost: a decided outcome with no plant, against the phase exit.

Doing nothing leaves D7, D8, D12's expiry and the wire snapshot unbuilt, S21's collector bound unplanted, and CS2 open
(below).

**Plants.** 51 new cases (226 to 276; `plants_p4.py` checks each anchor occurs once): five for dedup, two for W5, two
for W12, three for W13, one for W15, four for W17, nine for the collector halves of S18 to S22, L2, P4 and L1 (S21's
two), one for P3, two for D6, two for D12, one for D14, two for S11's wire read, one for P7, two for P5, two for A22,
one each for A13, A31 and A32, two each for A33 and A37, and four for D5. Pass 3's A3 and A4 cases were re-anchored from
`methods.go` to `ingest.go`: A4's mutation is unchanged; ~~A3's mutation unchanged~~ *(corrected by the review's fixes,
below)* A3's replacement changed from `ingressFor(p.Source.ServiceName)` to `ingressFor(s.claim)`, the same effect,
because `export` sets the claim from `p.Source.ServiceName` before `ingest` runs. With the 47 other cases whose edits touch a file this pass
changed (`touched-cases.json`), one run per host of `all-cases.json` (98: the 51 then planned, S21's included, and the
47), then `extra-cases.json` (L1's case, added after; D5's rebinding case, revised so the new listener's serve loop has
its own done channel and the endpoint assertion, not a double close at cleanup, catches it; and S21's "4 KiB + 1" on the
fixed test):

| Host | New (51) | Touched (47) |
| :--- | :--- | :--- |
| this macOS machine (`run-heavy`; `logs/mac-plants.log`, `logs/mac-extras.log`) | 51 of 51 caught (L1 and D5's revised case in the extra run) | 47 of 47 caught |
| the Linux machine (`run-on-host --host` the Linux machine; `logs/linux-plants.log`, `logs/linux-extras.log`) | 51 of 51 caught (the same) | 47 of 47 caught |
| the Windows laptop (`run-on-host --host` the Windows laptop; `logs/windows-plants.log`, `logs/windows-extras.log`) | the 13 cases with Windows legs (A13, A22, A31 to A33, A37's sharing violation, D5), and L1 and D5's revised case: 15 of 15 caught | none carries `goos` windows |

S21's withdrawn case was not caught in either run on any host (stop 7). D5's rebinding case was caught on every host in
its first form too, there by `panic: close of closed channel`.

**Hosts and gates.**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `go test -count=1 ./cssa/... ./internal/ipc/...` | this macOS machine (`run-heavy`; `logs/mac-suite.log`) | 0 (17 packages) |
| `go test -race -count=1 ./cssa/... ./internal/ipc/...` | the Linux machine (`run-on-host --host` the Linux machine `--race`; `logs/linux-race-suite.log`) | 0 (17 packages) |
| `go test -count=1 -v ./cssa/... ./internal/ipc/...` natively, with A37's sharing-violation leg, the pointer legs and the restart | the Windows laptop (`run-on-host --host` the Windows laptop; `logs/windows-suite.log`) | 0 (17 packages); `./cssa/collect` again on the final tree (`logs/windows-final-collect.log`): 0 |
| `GOMAXPROCS=2 go test -race -count=50 ./cssa/collect` (every collect test: P5's `testing/synctest` leg, D5, D6, D14, A38, A39 among them) | this macOS machine (`run-heavy`); the Linux machine (`--race`) | 0 and 0 (`logs/mac-race50.log`, `logs/linux-race50.log`); on the final tree after the last two edits (a `kick` read under its lock, and the L1 and S21 test edits), 0 and 0 (`logs/*-final-race50.log`) |
| `go test -run '^$' -fuzz '^FuzzCSSAFrame$' -fuzztime 2m ./cssa/collect` | this macOS machine (`run-heavy`; `logs/mac-fuzz.log`) | 0: 10,342,759 executions, 504 corpus entries, no failure |
| golangci-lint over `./cssa/... ./internal/...` and `go vet`, `GOOS` darwin, linux, windows; `gofmt -l` | this macOS machine (`lint3.py`) | 0, 0, 0; 0, 0, 0; no file (after one round of fixes: errcheck, gofmt twice, revive twice, staticcheck, unparam) |
| `scripts/fleet_boundary_check.py`, its 12 cases (`changelog-unreleased` skipped, the tag step's) | this macOS machine (`run-heavy`; `logs/mac-boundary.log`) | 0 |
| `go mod tidy -diff` in `fleet/` | this macOS machine | 0 |
| `scripts/check_records.py --check-all`; markdownlint-cli2 0.23.2 over both records and the patched README | a scratch clone of HEAD with this PLAN and the README patch laid over it (`record_gates.py`) | 0; 0 |

**CS2 exit check (both parts).** CS2 is **not complete**.

* X1: `TestCSSANoImportSideEffects` walks every non-test file under `fleet/cssa`, `collect`'s new files included; it
  passes in the three suites above.
* X3: `TestCSSAImportBoundaries` passes in the three suites; `collect` adds imports of `query` and `internal/lock`, both
  under `fleet/cssa`.
* L1 over `collect`: `TestZeroTimeLogAtCollector` (a zero-time log record accepted at the collector, stored with no
  `time`, at the next ring position), its plant caught on the three hosts; `logs`' `TestHandlerSlogtest` and
  `TestReservedFields` pass in the suites.
* K4: the part (b) packages ran natively on the Windows laptop with exit 0 in passes 2 to 4. A read of CS2's execution
  record (`k4read.py`) finds no `--distro` and 30 `run-on-host` mentions, 12 naming `--need` and 18 `--host` (0053-MADR
  D9's alias pin, which fixes the platform); read literally, K4's "names `--need`" is not met by the 18, so K4's
  wording, or the briefs, need the owner's word.
* Open, so CS2 does not exit: D7, D8 and D12's expiry (stops 1 to 3); the wire `cssa.snapshot.get` (stop 4); S21's
  collector "4 KiB + 1" plant (stop 7). Q22 (via W15) closes: both halves are built and planted.

**Not done.** D7, D8 and D12's expiry leg (stops 1 to 3); the wire `cssa.snapshot.get` (stop 4); the two follow-ups
(5, 6); S21's withdrawn plant (stop 7). The README row is a patch against HEAD,
`<scratch>/cssa-cs2b-p4/readme-rows.patch`; `docs/README.md` is not edited.

**Changed in this PLAN.** This entry.

**Staging list.** `<scratch>/cssa-cs2b-p4/staging-list.txt`, from `git status --porcelain`, without the untracked
`0057-MADR-tool-call-learning-intelligence.md`, the working tree's `docs/README.md` change and the other agent's HFSC
paths (`<scratch>/cssa-cs2b-p4/other-agent.txt`).

### Phase CS2, part (b), pass 4: the review's fixes (2026-12-24)

**Trigger.** A fresh code review of pass 4 returned FIX REQUIRED: two Important and four Minor findings (its plant
evidence: `<scratch>/rv-five.log`). Each fix stays inside a decided row; nothing in the MADR changes. The seven stop
items above, which the owner has ruled, are not touched here: they go to a record pass and part (b)'s fifth pass.
Evidence: `<scratch>/cssa-cs2b-p4/` (`logs/rf-*.log`, `logs/*-summary.txt`; the first round's logs under
`logs/round1/`).

1. **D12, Important: `MarkStopped`'s mark was never cleared.** `seen` (`status.go`) left `stopping` set, although
   `MarkStopped`'s comment says a later batch clears it, so a child marked, then still sending, then crashing read
   `stopped`. `seen` now clears it. `TestStopMarkClearedByLaterBatch` (new): a mark, a later batch, then a revoke with
   no mark is `unavailable`; and a revoke that leaves the source another producer credential ends nothing, so the
   source stays `live`. Red before the fix (`logs/rf-red.log`): "a crash after a mark a later batch cleared: stopped,
   want unavailable". Plants: the clear removed; a revoke ending the source while another producer credential remains.
2. **A22 on Windows, Important: the pointer's rename failed while a dashboard read `current.json`.** `os.ReadFile`
   opens without `FILE_SHARE_DELETE`, so the rename over it is refused and `Start` shut the collector down. The rename
   (`renamePointer`, `discover.go`) now retries a refusal that `retryableRename` names (`ERROR_SHARING_VIOLATION` or
   `ERROR_ACCESS_DENIED` on Windows, as HFSC's `retryableRemove` does, `fleet/hfsc/sys_windows.go:62-63`; never on
   Unix), up to 20 attempts 25 ms apart, with a test seam called after each refusal. `TestPointerRenameWhileRead`
   (new, `pointer_windows_test.go`): `current.json` held open as `os.ReadFile` holds it, the write retried, the reader
   closed at the first refusal (the order of events decides, not a deadline). Red on the Windows laptop before the fix
   (`logs/rf-win-red.log`): "rename ... current.json: Access is denied.". Plant (`goos` windows): the retry's error test
   answering false.
3. **The PLAN's A3 sentence.** Pass 4's entry said pass 3's A3 plant kept its mutation; its replacement changed to
   `ingressFor(s.claim)`, the same effect. The sentence is corrected in place (struck and annotated).
4. **The byte bounds before decoding.** `export` and `logsAppend` (`ingest.go`) now refuse a frame over the frame minus
   the reserve, or over 64 KiB, with 3008 before the batch is decoded; the record count is checked after. W5's two
   plants were re-anchored to the split checks, their mutations unchanged in effect (the count check removed; the byte
   check never true).
5. **W13, the unknown bound at 2^64-1.** A heartbeat's `seqHighWater` of 2^64-1 raised the frontier there, and the next
   batch's `b.high > before+1` wrapped to 0 and labelled numbers below the first seq seen `unknown`. The test is now
   `b.high > 0 && before < b.high-1`. `TestUnknownAtTopOfRange` (new): red before the fix (`logs/rf-red.log`): "seq 0,
   below the first seq seen, labelled "unknown"". Plant: the unguarded test restored.
6. **P5's lagging plant was caught only by the 5-minute timeout.** `changed` held the session's `sync.Mutex` while its
   planted blocking send waited, and a goroutine waiting on a mutex is not durably blocked, so the bubble never saw the
   block. `changed` now collects the wanting subscriptions under the lock and queues their notices with no lock held.
   `TestSlowReader`'s lagging leg (`producerNeverBlocks`) runs the producer on its own goroutine and, after
   `synctest.Wait`, names the FAIL when the producer has not returned, then unwinds the bubble. The plant, re-anchored
   to the new send and now expecting only `--- FAIL: TestSlowReader`, is caught in 0.04 s (`logs/rf-p5.log`).

**Plants.** Four new cases in `scripts/plants/0046-cs2.json`: D12's two, W13's wrap, A22's Windows rename; with pass
4's 51 they are the file's cases 226 to 280. Re-anchored, mutations unchanged in effect: W5's two and P5's lagging case. All cases of this pass with the
cases touching a file these fixes changed (109: the 55 and 54 others; `all-cases.json`), and the Windows laptop's cases:

| Host | Cases | Result |
| :--- | :--- | :--- |
| this macOS machine (`run-heavy`; `logs/mac-plants.log`) | `all-cases.json`, 109 | 103 of 103 caught, 6 skipped by `goos` (windows); P5's lagging case by its named FAIL (`logs/rf-p5.log`) |
| the Windows laptop (`run-on-host --host` the Windows laptop; `logs/windows-plants.log`) | the 14 cases with Windows legs, the new A22 case among them, and the 5 touched `goos` windows cases (A20) | 19 of 19 caught |
| the Linux machine | `all-cases.json` | not run: the first attempt was refused, its `/data` volume at 9.7 GiB free under its 10 GiB floor (`run-heavy` exit 75, nothing run; `logs/linux75/`); the retry waits in its queue behind another agent's run (below). *Record pass 36, 2026-12-24:* still pending; one of pass 5's gates (Deviation 13) |

**Gates.**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `go test -count=1 ./cssa/... ./internal/ipc/...` | this macOS machine (`run-heavy`; `logs/mac-suite.log`) | 0 |
| `GOMAXPROCS=2 go test -race -count=50 ./cssa/collect` | this macOS machine (`run-heavy`; `logs/mac-race50.log`) | 0 |
| `go test -count=1 -v -run '^TestPointerRenameWhileRead$' ./cssa/collect` natively | the Windows laptop (`run-on-host --host` the Windows laptop) | 1 before the fix (`logs/rf-win-red.log`); 0 after it (`logs/rf-win-green.log`) |
| `go test -count=1 -v ./cssa/collect` natively, final tree | the Windows laptop | 0 (`logs/windows-final-collect.log`; the three new tests among them) |
| `go test -count=1 ./cssa/...`; `GOMAXPROCS=2 go test -race -count=50 ./cssa/collect` | the Linux machine (`run-on-host --host` the Linux machine) | ~~not run yet: the first attempt was refused (`/data` at 9.7 GiB free, under the 10 GiB floor; exit 75, nothing run); the retry was queued behind another agent's run on that host for over 30 minutes when this entry was written~~ *Record pass 36, 2026-12-24:* `go test -count=1 ./cssa/...` has since passed, exit 0 (16 packages; `<scratch>/cssa-cs2b-p4/logs/linux-suite.log`). The race-50 run is still pending and is one of pass 5's gates (Deviation 13) |
| golangci-lint over `./cssa/... ./internal/...` and `go vet`, `GOOS` darwin, linux, windows; `gofmt -l` | this macOS machine (`lint3.py`) | 0, 0, 0 (1, 1, 1 before `TestSlowReader`'s lagging leg was split into `producerNeverBlocks` and `awaitResnapshot`: gocognit 56); 0, 0, 0; no file |
| `scripts/check_records.py --check-all`; markdownlint-cli2 0.23.2 | a scratch clone of HEAD with this PLAN and the README patch laid over it | 0; 0 |

**Staging list.** `<scratch>/cssa-cs2b-p4/staging-list.txt`, rewritten from `git status --porcelain`; it gains
`fleet/cssa/collect/pointer_windows_test.go`, `runfiles_unix.go` and `runfiles_windows.go`.

### Deviation 13 of Phase CS2 (2026-12-24): record pass 36, the rulings on part (b) pass 4's stop items, and pass 5

* **Found.** Part (b) pass 4 and its review's fixes (above), committed at `41b0958`, left seven stop items: D7 (a skewed batch's records neither flagged nor placed by receive time), D8 (no late-sample rule), D12's one-hour expiry, the wire `cssa.snapshot.get` (still 3010), a silent control session holding a slot (follow-up 5), the named-source read with the replaced descriptor (follow-up 6) and S21's collector plant (withdrawn); and K4's wording, unmet by 18 `run-on-host --host` lines. Pass 4's delta review found the `firstSeq` wrap (`fleet/cssa/collect/ingest.go:534,538`), and its fixes left the Windows pointer rename's bound of about 0.5 s. Since pass 4, `go test -count=1 ./cssa/...` passed on the Linux machine, exit 0, 16 packages (`<scratch>/cssa-cs2b-p4/logs/linux-suite.log`); its race-50 run and its plant run are still pending.
* **Owner rulings, 2026-12-24, verbatim.** "Flag + receive-time placement (Recommended)" (D7). "Decide 'closed' + refuse (Recommended)" (D8). "Add an expiry sweep (Recommended)" (D12). "Store full A.2 records" (the snapshot; not the recommended option). "control timeout 60s" (the control session; the owner's own answer). "Same rule as '*' (Recommended)" (the named read). "Plant both; amend K4 (Recommended)" (S21; K4). "Record pass, then pass 5 (Recommended)" (the order; it authorises part (b)'s fifth pass).
* **Decided (MADR record pass 36).**
  * D7: `ring.Header` gains a skewed flag, set by `Ingress.Store` from `Stamp.Skewed` and returned by every read as `skewed: true`; a skewed metric sample is placed in the receive time's bucket, its `time` kept as sent; a state record stays ordered by its revision.
  * D8: the bucket holding a series' newest sample and the one before it are open, every earlier one closed (10 s buckets); `Observe` refuses a late sample (`window.ErrLate`) with the window, the previous sample and the latest record unchanged; the record is stored in its ring; the engine counts it in `cssa.late_samples`.
  * D12: a sweep in `fleet/cssa/ingress.go`, on the engine's clock, at `Store`, `OpenIngress` and a reader's take of the stores, at most once per 10 s a source, drops each series of an instance that is not current an hour after its last record, with its window, its latest record and each kept descriptor no held series names.
  * S35 (new): a latest-record table per source (`fleet/cssa/internal/latest`), at the gateway and in the local engine, holding each entity's and each series' newest A.2 stored record; charged as the ring charges a record; 2 MiB a source and 32 MiB at the gateway, counted in D27's 128 MiB total as `LatestBytes`; a new key over either budget rejected and counted as P4; a replacement always kept; expiring with its entity or series (D12's sweep, D26's release, P8's eviction). `cssa.snapshot.get` answers with these records; `query.Snapshot`'s `State` and `Latest` become `[]StoredRecord`. Memory: at most 2 MiB a source and 32 MiB at the gateway; about 0.6 to 1 MiB for a source's 2,000 gauge series.
  * A40 (new): a control session silent 60 s on the engine's clock is sent `cssa.closing` `idle` and closed, freeing its slot.
  * S36 (new): the named-source read checks, transforms and computes each series against `DescriptorAt(id, its stored hash)`; a hash with no descriptor is left out with `insufficientData`.
  * S21: the collector's "4 KiB + 1 accepted" plant is one mutation loosening both `fleet/cssa/validate.go:388` and `fleet/cssa/internal/state/state.go:102`, against a test payload of exactly 4,097 bytes; 0046-cs1's S21 case is checked the same way.
  * K4: a `run-on-host` line satisfies K4 with `--need` or `--host <alias>`; `--distro` stays excluded.
  * W18 (new; A.1 and S3, no ruling needed): a `cssa.logs.append` whose last `seq`, or whose gaps-only `firstSeq`, would be over 9,007,199,254,740,991 is 3005 with nothing stored, checked before any sum.
* **Follow-ups.** W18 is cheap and is a pass 5 row. The Windows pointer rename's bound needs the owner's choice of remedy and is a later follow-up ([Follow-ups for review](#follow-ups-for-review), item 10), not in pass 5.
* **Pass 5's scope.** A fresh agent, tests red first, plants in `scripts/plants/0046-cs2.json` (S21's case also re-checked in `scripts/plants/0046-cs1.json`). Rows: D7, D8, D12 (the expiry leg), S35, S36, A40 and W18, and S21's collector plant. Files: the CS2 Files paragraph's record pass 36 note. A sixth pass of part (b) is a stop for the owner.

  | Gate | Host |
  | :--- | :--- |
  | Red at HEAD: the new tests over a `git archive HEAD` tree fail | this macOS machine |
  | `go test -count=1 ./cssa/... ./internal/ipc/...` | this macOS machine (`run-heavy`) |
  | `go test -count=1 ./cssa/...` and `go test -race -count=1 ./cssa/... ./internal/ipc/...` | the Linux machine (`run-on-host --host` its alias, `--race` for the race run) |
  | `GOMAXPROCS=2 go test -race -count=50 ./cssa ./cssa/collect ./cssa/internal/window` (A40, D12's sweep, D8, and every collect test; this also closes pass 4's pending Linux race-50) | this macOS machine (`run-heavy`) and the Linux machine (`run-on-host --host` its alias `--race`) |
  | Plants: pass 5's new cases, S21's re-added case, and every case whose edit touches a file pass 5 changes; with them, pass 4's review's `all-cases.json` (109 cases), the Linux plant run still pending from pass 4 | this macOS machine (`run-heavy`) and the Linux machine (`run-on-host --host` its alias) |
  | `go test -count=1 -v ./cssa/...` natively, and the plant cases with `goos` windows | the Windows laptop (`run-on-host --host` its alias) |
  | `go test -run '^$' -fuzz '^FuzzCSSAFrame$' -fuzztime 2m ./cssa/collect` (W18 changes the append's decode path) | this macOS machine (`run-heavy`) |
  | golangci-lint over `./cssa/... ./internal/...` and `go vet`, `GOOS` darwin, linux and windows; `gofmt -l` | this macOS machine |
  | `scripts/fleet_boundary_check.py`; `go mod tidy -diff` in `fleet/` | this macOS machine |
  | `scripts/check_records.py --check-all`; markdownlint-cli2 0.23.2 over both records and the patched README | a scratch clone of HEAD with the records and the README patch |

* **Exit.** CS2 exits when pass 5's rows are tested and planted on these hosts with no blocker, and S21's case is caught; K4 is then read under its amended wording.
* **Mapped.** The map gains S35, S36, A40 and W18; D7, D8, D12, S21 and K4 are annotated; the coverage note counts 256 decided rows.
* **Not done.** No code, test or plant; nothing staged. `docs/README.md` is not edited: the patch of the 0046 row against HEAD is `<scratch>/cssa-cs2b-rec36/readme-rows.patch`.
* **Changed in this PLAN.** The review's fixes' Linux gate and plant rows (dated notes); the map (D7, D8, D12, S21, K4 annotated; S35, S36, A40, W18 added); the coverage note; CS2's Files, Hosts and row split (dated notes); Follow-ups for review, item 10; this entry.

### Phase CS2, part (b), pass 5 (2026-12-24)

**Verdict: built: every pass 5 row (D7, D8, D12's expiry, S35, S36, A40, W18) red first and green, S21's collector
case re-added, and K4 read as amended; 28 new plants caught on this macOS machine and the Linux machine; the race
repeats, the Windows laptop's native run and the fuzz run pass; CS2's exit check passes (below), with two findings put
to the owner.** Nothing is staged or committed. Evidence: `<scratch>/cssa-cs2b-p5/` (`logs/`, `hostrun.py`,
`plants_p5.py`, `touched.py`, `red_at_head.py`, `red_behaviour.py`, `lint3.py`, `k4read.py`, `record_gates.py`).

**Owner's word.** "Record pass, then pass 5 (Recommended)" (Deviation 13, record pass 36, committed at `3240eac`). This
is the last part (b) pass the owner authorised; a sixth is a stop.

**Base.** HEAD `3240eac`. The working tree also holds a `docs/README.md` change that is not CS2's; it was not touched.

**Step 0.** Every pass 5 row is decided (record pass 36: 258 rows, 256 decided, 2 out of scope, none open), and each
cited line holds at `3240eac`: D7's `Stamp` (`fleet/cssa/ingress.go:83-91`) and `ring.Header`
(`fleet/cssa/internal/ring/ring.go:55-70`); D8's `Observe` (`fleet/cssa/internal/window/window.go:282`) and the
`cssa.late_samples` template (`fleet/cssa/templates.go:109`); D12's release (`fleet/cssa/ingress.go:137-148`); S35's
`SnapshotGetResult` (`fleet/cssa/wire/dto.go:165-166`), the snapshot's state store reads
(`fleet/cssa/query/snapshot.go:28-62,113-141`) and the ring's charge (`fleet/cssa/internal/ring/ring.go:29-30`); S36's
named read (`fleet/cssa/query/gateway.go:153-157`); W18's sums (`fleet/cssa/collect/ingest.go:534,538`); S21's two
bounds (`fleet/cssa/validate.go:388`, `fleet/cssa/internal/state/state.go:102`); A40's reader-only idle timer
(`fleet/cssa/collect/credentials.go:280-285`). No row is open and none is a stop.

**Rows built, red first.**

| Row | Test | Where |
| :--- | :--- | :--- |
| D7 | `TestClockSkew`, `TestReplayedOutboxNotSkewed` | `collect` |
| D8 | `TestLateSamples` | `internal/window`, `cssa`, `collect` (the wire leg) |
| D12 (expiry) | `TestRespawnContinuity`'s expiry leg (`expiryLeg`) | `collect` |
| S35 | `TestSnapshotStoredRecords`; `TestLatestRecordBudget` and `TestLatestEntityEvicted`; `TestSnapshotLocal`; `TestGatewayCapCountsLatest` (the D27 leg) | `collect`; `cssa`; `query`; `collect` |
| S36 | `TestGatewayNamedReadStoredHash`; `TestNamedSeriesReadStoredHashWire` (the wire leg) | `query`; `collect` |
| A40 | `TestIdleControlClosed` | `collect` |
| W18 | `TestLogsAppendSeqBound` | `collect` |
| S21 (collector plant) | `TestStateUpdateRules` (its payload already exactly 4,097 bytes) | `collect` |
| K4 (amended) | the read, `k4read.py` | this PLAN |

**Red.** Two runs on `git archive HEAD` trees (`red_at_head.py`, `logs/red-at-head.log`; `red_behaviour.py`,
`logs/red-behaviour.log`). Laid over HEAD, each package's new test files fail to build on the new API (`ErrLate`,
`LateSamples`, `SetLatestBudgets`, `latestBytes`, `trimRings`' third argument, `Snapshot.State` as stored records).
The tests that compile against HEAD's API, extracted alone, fail on HEAD's behaviour: `TestClockSkew` ("skewed true
... Skewed:false"), `TestLateSamples` (the increase not 10), `TestNamedSeriesReadStoredHashWire` and
`TestGatewayNamedReadStoredHash` (one point, the sum's), `TestIdleControlClosed` ("0 idle timers for two control
sessions"), `TestLogsAppendSeqBound` (the two-record append from the bound stored at seq 2^53; the one from 2^64-1 stored
its first record there and numbered its second 0). `TestReplayedOutboxNotSkewed` passes at HEAD, as D7's pass 4 stop said it would (nothing was flagged); it is seen
failing on its plant. Every row's behaviour was then seen failing on its plants (below).

**Built.**

* `fleet/cssa/internal/ring/ring.go`: `Header.Skewed` (D7); `Cost`, a record's charge, shared with S35's table;
  `AppendHeader`, `Append` returning the header as stored.
* `fleet/cssa/internal/window/window.go`: `Sample.Place`, the placement time (D7: a skewed sample's receive time, its
  `Time` and `Start` kept as sent for resets and differences); `ErrLate` and `Late` (D8: the bucket holding the newest
  placed sample and the one before it are open; a sample placed before them is refused and changes nothing).
* `fleet/cssa/internal/latest/latest.go` (new, S35): the latest-record table, a source's budget nested in the
  gateway's; `Admit` reserves a new key before the store (over a budget: `ErrBudget`, counted), `Cancel` drops it when
  the store refuses, `PutEntity` keeps the greater revision, `PutSeries` the later placement (on a tie, the later
  position); `Drop`, `Clear`, `Bytes`, `Overflow`, `Entities`, `SeriesRecords`.
* `fleet/cssa/internal/state/state.go`: `OnEvict`, told each entity P8 evicts, so its kept record leaves with it.
* `fleet/cssa/internal/core/core.go`: `Stores.Latest`.
* `fleet/cssa/engine.go`: one store step for Emit and an ingress (`storeStep`): the latest table admits, the window or
  state store takes the record, the append gives its position, the record is kept (`step.keep`); a late sample counted
  in `late` and reported by a sampler collector registered at `New` as `cssa.late_samples` (`lateSamples`); the
  engine's own table (2 MiB); the local store step, append and latest put under the channel's ring lock;
  `cardinality`, the 3007 error the three cap refusals share.
* `fleet/cssa/ingress.go`: the stamp's skew on the ring header and the receive-time placement (D7); the store step,
  append and latest put under the store lock (D28, S35); the late count (D8); each series' last receive time; D12's
  sweep (`sweep`) at `Store`, at an `OpenIngress` that reattaches, and at `(*Ingress).Stores`, at most once per 10 s a
  source; the source's table in the gateway's 32 MiB, cleared at the release (D26).
* `fleet/cssa/query/records.go` (`storedOf`, `skewed` on every read), `snapshot.go` (S35: `Snapshot.State` and
  `Latest` are `[]StoredRecord`, built from `Stores.Latest`; `StateEntry`, `LatestPoint` and `HistogramValue` removed)
  and `gateway.go` (the gateway's elements carry their managed server; S36's named read by stored hash).
* `fleet/cssa/collect`: `reads.go` (`cssa.snapshot.get`) with its dispatch in `methods.go`; `collect.go`,
  `credentials.go` and `conn.go` (A40: `controlIdle`, an idle limit per role, the watch reading it); `ingest.go` (W18:
  `seqsInBound` before any sum); `capacity.go` (`latestBytes`, and `trimRings` counting it).

**Choices this pass made within the rows, for the review.**

1. S35's "the gateway total counts `LatestBytes`, so D13's trim runs" is tested in `collect`, where the trim is
   (`TestGatewayCapCountsLatest`), not in `fleet/cssa`'s `TestLatestRecordBudget`, which tests the two budgets. The
   rings' share is what the latest records leave of the total.
2. A new key's charge is reserved before the window or state store takes the record, so a key over a budget is
   refused with nothing stored (3007), and a store that then refuses gives the reservation back.
3. The local engine's metric and state steps now run under the channel's ring lock, so a record's latest entry follows
   its store in order; an ingress's run under its store lock.
4. The skewed flag is not in the ring's checksum, as `ErrorClass` and `Boundary` are not.
5. `TestLatestEntityEvicted` (`fleet/cssa`) pins the P8 eviction's drop of the kept record, which S35 decides and no
   named test covered.
6. The count's test reads it through the collector registered on the engine (`CollectLate`) and back as a series, not
   through a sampler tick: no wall-clock wait decides it.
7. Files outside the record pass 36 note, all under part (b)'s scope: `fleet/cssa/collect/methods.go` (the snapshot's
   dispatch), `collect.go` and `credentials.go` (A40's constant and timer), `capacity.go` and `capacity_test.go` (S35's
   D27 leg), `status_test.go` (the expiry leg), `fleet/cssa/query/query_test.go` and `fleet/cssa/metric/metric_test.go`
   (their snapshot reads, for S35's `[]StoredRecord`).

**Finding, outside the rows, for the owner.** `trimRings` (`fleet/cssa/collect/capacity.go`), D13's gateway total,
has no caller outside its tests at `3240eac` or now: no store at the collector checks the 128 MiB total, so D13, D27
and S35's "trims rings as D13 does" hold only for the function. Pass 5 did not wire it (no row places the call).
* *Recommended:* a record pass places the call (after each stored batch, over every kept source's rings, under one
  lock) with a test that stores past a small total through the wire; another build pass. Cost: a record pass and a
  short pass.
* Call it from the collector's `ingest` with no record change, as D13's intent. Cost: an unreviewed placement and
  locking choice.
* Record it as a CS3 follow-up. Cost: the gateway's memory is bounded only by each source's 8 MiB rings (16 sources
  reach 128 MiB) until then.

**Plants.** 28 new cases in `scripts/plants/0046-cs2.json` (281 to 308; `plants_p5.py` checks each anchor occurs once):
three for D7, four for D8, four for D12, seven for S35 (the 3010 reply, the stored members, a late sample replacing
the record, `LatestBytes` out of the total, a new key over the budget, an evicted entity's record kept, the local
engine keeping none), three for S36 (one through the wire), four for A40, two for W18, and S21's collector case, one
mutation loosening both bounds. 0046-cs1's S21 case now loosens both bounds too. The cases whose edits touch a file pass
5 changed (`touched.py`: 169) were re-run; three whose anchors pass 5 moved were re-anchored, their mutations unchanged
in effect (0046-cs2's A39 exact-30 s case; 0046-cs1's two R14 cases), and 0046-cs1's snapshot-sharing case, whose
state-store read S35 removed, is re-planted at the decoded copy (a snapshot's payload aliasing the kept record's body).
Two new cases first broke the build (a variable left unused) and were rewritten to keep it used; both caught after.

| Host | New (28) | Touched (169) | 0046-cs1 S21 |
| :--- | :--- | :--- | :--- |
| this macOS machine (`run-heavy`; `logs/mac-plants-*.log`) | 28 of 28 | 168 of 168, 1 skipped by `goos` (windows) | 1 of 1 |
| the Linux machine (`run-on-host --host` its alias; `logs/linux-plants-*.log`) | 28 of 28 | 167 of 168, 1 skipped by `goos`; the one not caught is below | 1 of 1 |
| the Windows laptop (`run-on-host --host` its alias; `logs/windows-plants-win-cases.log`) | none carries `goos` windows | the touched case with `goos` windows (A34's): 1 of 1 | not run (no Windows leg) |

Pass 4's pending Linux plant run (Deviation 13): `all-cases.json` (109) on a scratch clone of `3240eac`, the Linux
machine (`run-on-host --host` its alias): 103 of 103 caught, 6 skipped by `goos` (windows)
(`logs/linux-plants-p4-all-cases.log`).

**Finding: 0046-cs2's "S31 the Ingress's lock removed" cannot run on Linux as written.** Its `env` pins
`CGO_ENABLED=0` and its command adds `-race`; Linux's race detector needs cgo, so the run ends "go: -race requires cgo"
with exit 2 and no FAIL line (`logs/linux-plants-p5-touched.log`), although its `goos` names linux. It is
pre-existing: the case is pass 2's, and pass 3's and its review's Linux runs recorded the same refusal (their plant
tables, above) with no ruling since. A scratch copy of the case with `CGO_ENABLED=1`, on the Linux machine
(`run-on-host --host` its alias `--race`), is caught (`logs/linux-plants-s31-cgo.log`); on this macOS machine the case
as written is caught. The case file is not changed.
* *Recommended:* drop `CGO_ENABLED` from the case's `env` (the host's default, cgo on Linux), and re-run it on both
  hosts. Cost: one edit to the case and two short runs.
* Narrow the case's `goos` to darwin. Cost: S31's race plant never runs on Linux.
* Leave it. Cost: every Linux plant run reports it not caught.

**Hosts and gates.**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| Pass 4's pending `GOMAXPROCS=2 go test -race -count=50 ./cssa/collect`, on a scratch clone of `3240eac` | the Linux machine (`run-on-host --host` its alias `--race`; `logs/linux-race50-p4.log`) | 0 (312 s) |
| `go test -count=1 ./cssa/... ./internal/ipc/...` | this macOS machine (`run-heavy`; `logs/mac-suite.log`) | 0 |
| `go test -count=1 ./cssa/...`; `go test -race -count=1 ./cssa/... ./internal/ipc/...` | the Linux machine (`run-on-host --host` its alias, `--race` for the race run; `logs/linux-suite.log`, `logs/linux-race-suite.log`) | 0; 0 |
| `GOMAXPROCS=2 go test -race -count=50 ./cssa ./cssa/collect ./cssa/internal/window ./cssa/internal/latest ./cssa/query` (A40, D12's sweep, D8 and every collect test) | this macOS machine (`run-heavy`; `logs/mac-race50.log`); the Linux machine (`run-on-host --host` its alias `--race`; `logs/linux-race50.log`) | 0 and 0 (`internal/latest` has no test file) |
| `go test -count=1 -v ./cssa/... ./internal/ipc/...` natively | the Windows laptop (`run-on-host --host` its alias; `logs/windows-suite.log`) | 0 (17 packages with tests, no FAIL) |
| `go test -run '^$' -fuzz '^FuzzCSSAFrame$' -fuzztime 2m ./cssa/collect` | this macOS machine (`run-heavy`; `logs/mac-fuzz.log`) | 0: 13,893,737 executions, 517 corpus entries, no failure |
| golangci-lint over `./cssa/... ./internal/...` and `go vet`, `GOOS` darwin, linux, windows; `gofmt -l` | this macOS machine (`lint3.py`; `logs/lint-*.log`, `logs/vet-*.log`) | 0, 0, 0; 0, 0, 0; no file (after one round of fixes: errcheck, goconst, gofmt, gosec G115) |
| `scripts/fleet_boundary_check.py`, its 12 cases (`changelog-unreleased` skipped, the tag step's) | this macOS machine (`run-heavy`; `logs/mac-boundary.log`) | 0 |
| `go mod tidy -diff` in `fleet/` | this macOS machine | 0 |
| `scripts/check_records.py --check-all`; markdownlint-cli2 0.23.2 over both records and the patched README | a scratch clone of HEAD with this PLAN and the README patch (`record_gates.py`; `logs/record-gates.log`) | 0; 0 (145 files linted, 0 issues) |

**CS2 exit check (both parts).**

* X1: `TestCSSANoImportSideEffects` walks every non-test file under `fleet/cssa`, `internal/latest` included; it
  passes in the four suites above.
* X3: `TestCSSAImportBoundaries` passes in the four suites; `internal/latest` imports only `internal/ring` and the
  standard library, and `TestCSSANoImportCycle`'s source view now lists it.
* L1 over `collect`: `TestZeroTimeLogAtCollector` passes in the suites; its plant, touched by pass 5's `ingest.go`, is
  caught again on this macOS machine and the Linux machine.
* K4 as amended (record pass 36): `k4read.py` over CS2's execution record, this entry included, exits 0: each of its
  52 host-run lines names `--need` or an alias pin with `--host` (14 and 40 lines, two naming both), and none names the
  WSL distribution flag.
  Its two plants make it exit 1 (`k4-plant-*.md`: a line with the distribution flag; a line naming neither). The part
  (b) packages ran natively on the Windows laptop with exit 0 in passes 2 to 5; pass 5 adds no `_windows.go` file.
* Pass 5's rows are tested and planted on the three hosts, and S21's case is caught on both. **By its exit check, CS2
  is complete.** The two findings above (the gateway total's trim has no caller; the S31 case's `env` on Linux) are the
  owner's to rule; neither is a pass 5 row, and the first, if ruled a blocker, reopens D13's built behaviour.

**Not done.** The finding above on `trimRings`' caller, and the S31 case's `env`, wait for the owner. The Windows
pointer rename's bound stays a later follow-up (Deviation 13). The README row is a patch against HEAD,
`<scratch>/cssa-cs2b-p5/readme-rows.patch`; `docs/README.md` is not edited.

**Changed in this PLAN.** This entry.

**Staging list.** `<scratch>/cssa-cs2b-p5/staging-list.txt`, from `git status --porcelain`, without the working tree's
`docs/README.md` change.

### Deviation 14 of Phase CS2 (2026-12-24): record pass 37, the gateway total's trim and pass 5's review gaps

* **Found.** Pass 5's finding (above): `trimRings` (`fleet/cssa/collect/capacity.go:42`) has no caller outside its tests,
  so D13's, D27's and S35's 128 MiB gateway total is never enforced. Pass 5's code review, at `4ee8615`, confirmed it
  (`latestBytes`, `:26`, has no caller at all) and found three test gaps: D12's "at most once per 10 s" guard
  (`fleet/cssa/ingress.go:209`) is untested, since `if false {` in its place passed every test; the expiry leg
  (`fleet/cssa/collect/pass5_test.go:383-387`) checks that the swept window's key is gone, not that its bytes came back
  to the budget; and `scripts/plants/0046-cs2.json`'s "S31 the Ingress's lock removed" sets `CGO_ENABLED=0` beside
  `-race`, which Linux refuses ("-race requires cgo"), the finding pass 5 also recorded.
* **Owner rulings, 2026-12-24, verbatim.** "Record pass, then a fix pass (Recommended)": a record row decides where
  `trimRings` runs and its locking, then a small fix pass with a test that the total stays under 128 MiB, and a plant.
  "Fix with the trimRings work (Recommended)": in the same pass, drop `CGO_ENABLED` from the S31 case; add a plant for
  the expiry sweep's 10 s guard; add the bytes-returned check to the expiry test.
* **Decided (MADR record pass 37).** D29 (new): the trim runs in `ingest` once after each batch that stored a record,
  over every kept source's two rings and latest records, under a collector trim lock taken before `c.mu` and never under
  a store lock, with no clock limit; D13's rule decides what it trims. D12 (test only): `TestSweepAtMostEvery10s`, and
  the expiry leg's window bytes. Pointer notes on D13, D27 and S35. The S31 case's `env` loses `CGO_ENABLED` (this
  PLAN's change; its mutation and command are unchanged).
* **The pass's scope.** A fresh agent, tests red first, plants in `scripts/plants/0046-cs2.json`. Rows: D29 and D12's two
  test gaps; the S31 case's `env`. Files: CS2's Files paragraph, the record pass 37 note.

  | Gate | Host |
  | :--- | :--- |
  | Red at `4ee8615`: the new tests over a `git archive` tree of it fail; each new plant caught | this macOS machine |
  | `go test -count=1 ./cssa/...` | this macOS machine (`run-heavy`) and the Linux machine (`run-on-host --host` its alias) |
  | `go test -count=1 ./cssa/...` natively | the Windows laptop (`run-on-host --host` its alias) |
  | `GOMAXPROCS=2 go test -race -count=50` of `TestGatewayTotalTrimmed`, `TestRespawnContinuity` (`./cssa/collect`) and `TestSweepAtMostEvery10s` (`./cssa`) | this macOS machine (`run-heavy`) and the Linux machine (`run-on-host --host` its alias `--race`) |
  | Plants: the five new cases, the S31 case as changed, and every case whose edit touches a file this pass changes | this macOS machine (`run-heavy`) and the Linux machine (`run-on-host --host` its alias) |
  | golangci-lint over `./cssa/... ./internal/...` and `go vet`, `GOOS` darwin, linux and windows; `gofmt -l` | this macOS machine |
  | `scripts/fleet_boundary_check.py`; `go mod tidy -diff` in `fleet/` | this macOS machine |
  | `scripts/check_records.py --check-all`; markdownlint-cli2 0.23.2 over both records and the patched README | a scratch clone of HEAD with the records and the README patch |

* **Exit.** D29 and D12's legs tested and planted on these hosts with no blocker, and the S31 case caught on Linux.
* **Mapped.** The map gains D29; D12 is annotated; the coverage note counts 257 decided rows.
* **Changed in this PLAN.** The map (D12 annotated; D29 added); the coverage note; CS2's Files and row split (dated
  notes); this entry.

### Phase CS2, part (b): the trim fix pass (2026-12-24)

**Verdict: built.** D29 and D12's two test gaps red first and green, five new plants caught, and the S31 lock case
caught on the Linux machine; every gate below exits 0. Nothing is staged or committed. Evidence: `<scratch>/cssa-trim/`
(`logs/`, `hostrun.py`, `plants_trim.py`, `touched.py`, `redcheck.py`, `lint3.py`, `record_gates.py`).

**Owner's word.** "Record pass, then a fix pass (Recommended)" and "Fix with the trimRings work (Recommended)"
(Deviation 14, record pass 37).

**Base.** HEAD `4ee8615`. The working tree also holds a `docs/README.md` change that is not CS2's; it was not touched.

**Step 0.** Record pass 37 was written first (259 rows: 257 decided, 2 out of scope, none open), and
`check_records.py --check-all` and markdownlint-cli2 0.23.2 passed on a scratch clone of HEAD with both records and the
README patch, before any code. Each cited line holds at `4ee8615` with the meaning D29 gives it.

**Rows built, red first.**

| Row | Test | Where |
| :--- | :--- | :--- |
| D29 | `TestGatewayTotalTrimmed` (a sequential and a concurrent leg) | `collect` |
| D12 (the 10 s limit) | `TestSweepAtMostEvery10s` | `cssa` |
| D12 (the swept window's bytes) | `TestRespawnContinuity`'s expiry leg (`expiryLeg`) | `collect` |

**Red.** Laid over a `git archive 4ee8615` tree the new tests fail to build on the new seams (`gatewayTotal`,
`ringTotal`, `window.Store.Used`, the sweep count) (`redcheck.py`, `logs/redcheck.log`). Behaviour, on each plant in a
scratch copy: with the trim's call removed, as at `4ee8615`, "after alpha's batch 1 the gateway holds 82984 bytes, over
its total 65536", rising to 273,316 by batch 4; with `LatestBytes` left out, "67164 bytes, over its total 65536"; with
the 10 s guard removed, "a second Store and a Stores take at the same instant: 3 sweeps, want 1"; with the bound
inclusive, "a Store exactly 10 s after the sweep: 1 sweeps, want 2"; with `Drop` not releasing, "the window bytes after
the sweep: 57600, want 28800".

**Built.**

* `fleet/cssa/collect/capacity.go`: `trimGateway` (D29: under `tmu`, the kept sources' stores in managed-server name
  order, both rings of each, `trimRings` with `latestBytes`) and `gatewayTotal` (the test setting, else
  `GatewayRingTotal`).
* `fleet/cssa/collect/ingest.go`: the call, once after a batch with an accepted record. `collect.go`: `tmu` and
  `ringTotal`.
* `fleet/cssa/ingress.go`: `source.sweeps`, counted under `src.mu` when a sweep passes the 10 s limit;
  `fleet/cssa/export_test.go`: `IngressSweeps`.
* `fleet/cssa/internal/window/window.go`: `Budget.Used` and `Store.Used` (reads only).
* `scripts/plants/0046-cs2.json`: five new cases (313 in all) and the S31 lock case's `env` without `CGO_ENABLED`
  (`plants_trim.py`, which checks the file round-trips unchanged and each anchor occurs once).

**Plants.** New (5) and the S31 lock case: 6 of 6 caught on this macOS machine (`run-heavy`) and 6 of 6 on the Linux
machine (`run-on-host --host` its alias `--race`; the S31 case "CAUGHT ... --- FAIL: TestIngressConcurrent", where pass 5
recorded "go: -race requires cgo"). Touched (`touched.py`: every case in `scripts/plants/*.json` whose edit names a file
this pass changed; 65, all in 0046-cs2, none with `goos`): 65 of 65 on each of the two hosts.

**Hosts and gates.**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `go test -count=1 ./cssa/...` | this macOS machine (`run-heavy`; `logs/mac-suite.log`); the Linux machine (`run-on-host --host` its alias; `logs/linux-suite.log`) | 0; 0 |
| `go test -count=1 -v ./cssa/...` natively | the Windows laptop (`run-on-host --host` its alias; `logs/windows-suite.log`) | 0 (16 packages, no FAIL) |
| `GOMAXPROCS=2 go test -race -count=50 -run '^(TestGatewayTotalTrimmed\|TestRespawnContinuity\|TestSweepAtMostEvery10s)$' ./cssa ./cssa/collect` | this macOS machine (`run-heavy`; `logs/mac-race50.log`); the Linux machine (`run-on-host --host` its alias `--race`; `logs/linux-race50.log`) | 0; 0 |
| Plants, new and touched (above) | this macOS machine (`run-heavy`); the Linux machine (`run-on-host --host` its alias `--race`) | 0; 0 |
| golangci-lint over `./cssa/... ./internal/...` and `go vet`, `GOOS` darwin, linux, windows; `gofmt -l` | this macOS machine (`lint3.py`) | 0, 0, 0 (0 issues); 0, 0, 0; no file |
| `scripts/fleet_boundary_check.py`, its 12 cases | this macOS machine (`run-heavy`; `logs/mac-boundary.log`) | 0 |
| `go mod tidy -diff` in `fleet/` | this macOS machine | 0 |
| `scripts/check_records.py --check-all`; markdownlint-cli2 0.23.2 over both records and the patched README | a scratch clone of HEAD with both records and the README patch (`record_gates.py`) | 0; 0 |

**Choices this pass made within the rows, for the review.**

1. The trim runs inside `ingest`, under the batch's stream lock, so the reply follows it; D29's lock order puts the
   stream lock first.
2. The trim lock (`tmu`) has no plant: removing it races no memory (each ring locks itself) and changes no outcome a
   test can pin without a timing window; it only stops two trims evicting one excess twice.
3. `TestGatewayTotalTrimmed` uses 64 KiB as the total and 100-record gauge batches (about 27 KiB each), so twenty
   batches pass it about eight times; its concurrent leg sends ten batches from each of two goroutines.

**Not done.** The Windows pointer rename's bound stays a later follow-up (Deviation 13). The README row is a patch
against HEAD, `<scratch>/cssa-trim/readme-rows.patch`; `docs/README.md` is not edited.

**Changed in this PLAN.** This entry.

**Staging list.** `<scratch>/cssa-trim/staging-list.txt`, from `git status --porcelain`, without the working tree's
`docs/README.md` change.

### Phase CS2, part (b): the trim fix pass's delta review (2026-12-24)

* **Found.** The delta review of the trim fix pass found one Important defect within D13 and D29: `trimRings`
  (`fleet/cssa/collect/capacity.go:91-93` in the pass's tree) returned when the largest ring above its share freed
  nothing, so a ring holding only error-partition bytes stopped the trim while another ring could still be trimmed. Its
  scratch case: ring A 95,850 bytes, all error partition; ring B 63,900 main bytes; the cap 30,000 below their sum; the
  total stayed 159,750 over 129,750. In production this starts at about 160 sources. A minor finding, the cost of
  `latestBytes` under the trim lock, is follow-up 11, not a fix.
* **Deviation, before any change.** The first framing of the fix (skip a ring that frees nothing; stop when no ring above
  its share is left) could not turn the case green: the share stayed at the first pass's 64,875 and B (63,900) is below
  it. The agent stopped with three options and changed nothing.
* **Owner rulings, 2026-12-24, verbatim.** "Accept D29 as built (Recommended)". "Recompute share each pass
  (Recommended)": at each pass the share is the cap, less the latest records, less the bytes of every ring that freed
  nothing, over the rings left; such a ring is done and leaves the trimmable pool; the trim stops at the cap or when no
  ring left is above its share.
* **Records.** MADR record pass 37's delta-review notes on D13, D27 and D29 and the amendment's bullet, written before the
  code; the D29 map row; follow-up 11.
* **Built, red first.** `TestGatewayTrimUntrimmable` (`fleet/cssa/collect/capacity_test.go`) failed on the pass's code
  with the review's numbers ("the total after the trim: 159750, over the cap 129750 ... b's main bytes 63900 still
  trimmable") and passes after `trimRings` (`capacity.go`) recomputes the share each pass over the rings not done; its
  second leg, two error-only rings, returns with every byte kept. The ring is now picked while ranging over `rings`, as
  before, since indexing `rings` by a position found over the charges drew gosec G602.
* **Plants.** Two new cases in `scripts/plants/0046-cs2.json` (315 in all): the early return restored (kept compiling with
  `_ = at`, after its first run on both hosts broke the build with the position unused; not a behaviour miss) and the
  share fixed at the first pass; each fails with the review's line. Three capacity.go cases re-anchored to the new loop,
  their mutations unchanged in effect: pass 2's "D13 the smallest ring trimmed first", pass 5's "S35 LatestBytes left
  out of D27's total", and the early return. The pass's 6 earlier cases plus these 2: 8 of 8 caught on this macOS machine
  (`run-heavy`) and on the Linux machine (`run-on-host --host` its alias `--race`); the touched cases, 65 of 65 on each.
* **Gates.** `go test -count=1 ./cssa/...`: 0 on this macOS machine (`run-heavy`) and 0 on the Linux machine
  (`run-on-host --host` its alias). `GOMAXPROCS=2 go test -race -count=50` of the trim tests (`TestGatewayTotalTrimmed`,
  `TestGatewayTrimUntrimmable`, `TestGatewayRingCapEviction`, `TestGatewayCapCountsRuns`, `TestGatewayCapCountsLatest`),
  `TestRespawnContinuity` and `TestSweepAtMostEvery10s`: 0 on both. golangci-lint and `go vet` for `GOOS` darwin,
  linux and windows: 0 issues; `gofmt -l`: no file. `check_records.py --check-all` and markdownlint-cli2 0.23.2 on a
  scratch clone with the README patch: 0 and 0. Logs: `<scratch>/cssa-trim/logs/delta/`.

### Phase CS3, re-ground (2026-12-27)

**Owner's word.** "CSSA CS3 build (Recommended)", 2026-12-27: "Re-ground CS3 at the new main (0056 moved code), then
build CS3 phase by phase."

**Base.** `main` at `5fa32a3` (0056 landed: `2cdda55`, `6bcd543`, `a3d1ef1`, `5fa32a3`), working tree clean. The
previous re-ground ("CS3 re-ground (2026-12-25)", above, at `79f01b8`) is the table re-read here.

**Method.** `git diff --stat 79f01b8 5fa32a3 -- fleet scripts Makefile .golangci.yml go.mod` lists seven files:
`Makefile` (the `test` target's comment, one line, no line moved), `fleet/cssa/export/lane.go` (a "wake" trace seam in
`signal`, test-only in effect), `fleet/cssa/export/helpers_test.go`, `fleet/cssa/export/liveness_test.go` (0056's
deviation 16, in `5fa32a3`, the only commit touching `fleet/` since `79f01b8`), and three 0042 pin-check files.
`git diff --quiet 79f01b8 5fa32a3 --` over `fleet/diagnostics`, `fleet/orchestrator`, `fleet/hfsc`,
`fleet/cssa/engine.go`, `fleet/cssa/redact`, `fleet/cssa/record.go`, `fleet/cssa/logs`, `fleet/cssa/internal/lock`,
`fleet/cssa/collect`, `fleet/CHANGELOG.md`, `fleet/go.mod`, the four `scripts/fleet_*` files and
`internal/handler/proxy_postprocess_helpers.go` exits 0: byte-identical, so every line cite in them holds at the same
line.

| Cite | At `5fa32a3` | State |
| :--- | :--- | :--- |
| `fleet/diagnostics/tool.go:21`, `:28-29`, `:87` (L21, O5) | same lines | held |
| `fleet/orchestrator/orchestrator.go:28`, `:38-43`, `:77-94`, `:104-126` (K10, A.10) | same lines | held |
| `fleet/hfsc/janitor.go:63`, `fleet/hfsc/sys_windows.go:62` | same lines | held |
| `fleet/cssa/engine.go:261-305` (`Run`), `:284-289` (`makeInstanceDir`, K8), `:406-411` (`drain`) | same lines | held |
| `fleet/cssa/internal/lock/lock.go:62-87` (`Take`, K8) | same lines | held |
| `fleet/cssa/collect/discover.go:70-89` (K9) | same lines | held |
| `fleet/cssa/redact/redact.go:34` (`denyList`), `:94-110` (`Denied`) (K10) | same lines | held |
| `fleet/cssa/record.go:28` (`redactAttrs`), `fleet/cssa/logs/logs.go:112` (`Handle`) (K10) | same lines | held |
| `Makefile:67` (`race`, Y4) | `:67` | held (only `:63`'s comment changed) |
| `fleet/go.mod:8` go-mcp-lib `v0.2.0` (Y7, PR6) | `:8` | held: T2's tests run at `v0.2.0`; the pinned `v0.1.0` build stays |
| `scripts/fleet_boundary_check.py:473-501` (`changelog-unreleased`, K2, K5) | same lines | held: CS3 calls it and adds K5's filter |
| `scripts/fleet_consumer_smoke.py:44-45` (`PACKAGES`, Y4, K7) | same lines | held |
| `fleet/CHANGELOG.md` (`## Unreleased`: HFSC's G81 to G84 only) | unchanged | held |
| `fleet/v0.3.0` (`1177d96`); `fleet/v0.4.0` (K6) | tags `fleet/v0.2.0`, `fleet/v0.3.0` only | held: 0044's `fleet/v0.4.0` is not cut yet; it precedes CS3's tag step, not CS3's build *Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* `fleet/v0.4.0` is CS3's own tag step. |
| `internal/handler/proxy_postprocess_helpers.go:45-54` (the gateway reads only the text `__orchestrator_signal`; no Go code reads `MetaKey`) | same lines; a search of every `.go` file finds `MetaKey` read only in `fleet/orchestrator` and its test | held |
| Go 1.27.5 `syscall/syscall_windows.go:395` (`sharemode` without `FILE_SHARE_DELETE`, K9) | `:395` | held |
| `fleet/cssa/{cssamcp,hfsccssa,cssatest}` | absent | to build |
| 0047's PLAN (PR8; LV1 inside CS3) | `in-progress`, LV0 run, LV1 not run | held |
| 0056 (landed) against CS3's files | it touched no CS3 file; `fleet/cssa/export/lane.go`'s seam is CS2's package, not cited by CS3 | no CS3 cite gone |
| 0056's config isolation (`internal/configtest`, `TestEveryReachingPackageIsolates`) | the scan skips a directory holding its own `go.mod` (`internal/configtest/isolation_coverage_test.go:166-169`), so `fleet/` is outside it; no fleet package may import the root's `internal/config` (Y1, `no-host-import`) | new rule; it reaches no CS3 package. CS3's tests that resolve CSSA's default root keep the PLAN's fourteen-variable rule (K3) |

**Counts.** 20 cites: 19 held, 0 moved, 0 gone; 1 new rule that does not reach CS3. No CS3 row changes.

**Finding for the build (no row changes).** Row K10 places `TestIntentContextNeverLogged` in `fleet/cssa` and has it
drive `orchestrator.Inject` and `Middleware`, but row X3's gate refuses any import of a fleet package outside
`fleet/cssa` from a `fleet/cssa` file, test files included (`fleet/cssa/boundary_test.go:108-109`). The pass keeps
both rows: the attribute half of the test stays in `fleet/cssa`, and the `Inject` and `Middleware` half is written in
`fleet/orchestrator`'s external test package, which imports `fleet/cssa` (no gate refuses that direction). Recorded
as the pass's deviation 1 below.

### Phase CS3, pass 1 (2026-12-27)

**Verdict: built in part.** Every CS3 row this pass reaches is tested red, then green, with its plants; LV1 (0047's
PLAN), P2's dial cases, `cssatest`'s record and replay harness with its fake collector and fault peers, the CHANGELOG
entry and the tag step are not built (see "Not done"). Nothing is staged or committed. Evidence:
`<scratch>/cssa-cs3/` (`logs/`, `gates_p1.py`, `redcheck.py`, `make_plants.py`, `pinned_build.py`).

**Owner's word.** "CSSA CS3 build (Recommended)", 2026-12-27 (above). **Base.** `main` at `5fa32a3`, clean but for
another agent's 0057 drafts, which this pass did not touch.

**Rows built, red first.**

| Row | Test | Where |
| :--- | :--- | :--- |
| K10 | `TestInjectWritesVersion2`, `TestInjectConfidenceIntentMembers`, `TestInjectIntentContextCap` | `fleet/orchestrator` |
| K10 | `TestIntentContextNeverLogged` (attribute half) | `fleet/cssa` |
| K10 | `TestIntentContextNeverLoggedThroughInject` (the `Inject` and `Middleware` half; deviation 1) | `fleet/orchestrator` |
| K10 | `TestDenyListIntentContext` | `fleet/cssa/redact` |
| T7 (producer), K10 | `TestOutcomeSignalFromMetaOnly`, `TestResultContentNeverRewritten` | `fleet/orchestrator` |
| T9 (producer) | `TestTextSignalOnlyBeforeVersion2` | `fleet/orchestrator` |
| O5 | `TestDiagnosticsRegisterToolDeprecated` | `fleet/diagnostics` |
| T2, Y7 | `TestToolCallSignals`, `TestObservationSlotNotReplaced`, at `v0.2.0`; the pinned `v0.1.0` build | `fleet/cssa/cssamcp` |
| T1, S7 (CS3's case) | `TestTraceparentPropagation`, `TestInboundTraceContinued` | `fleet/cssa/cssamcp` |
| L21 | `TestInternalLogsOutputBounded` | `fleet/cssa/cssamcp` |
| L19 | `TestChildInternalLogsSource` | `fleet/cssa/cssamcp` |
| T4 | `TestHFSCObserverMapping` | `fleet/cssa/hfsccssa` |
| A35, K8 | `TestDeadInstanceReclaimed`; Windows leg `TestDeadInstanceReclaimedWindowsRefusedRemove` | `fleet/cssa` |
| K9 | `TestPointerRenameRetries` (Windows legs) | `fleet/cssa/collect` |
| K5 | `test_changelog_unreleased_skips_released` (cases `unreleased-skips-released`, `unreleased-unstable-earlier-still-demanded`, `unreleased-no-earlier-demands-all`) | `scripts/fleet_boundary_check_test.py` |
| K7, Y4 | `test_cssa_packages_generated_from_tree`, `test_tree_packages_scratch`, `test_changelog_names_every_public_cssa_package`; `consumer-build` over the 14 | `scripts/fleet_consumer_smoke_test.py` |
| X3 (extended) | `TestCSSAImportBoundaries`, unchanged: its `cssamcp` and `hfsccssa` rules were built in CS1 (`fleet/cssa/boundary_test.go:103-114`); this pass plants against them | `fleet/cssa` |

**Red.** `redcheck.py` lays the pass's test files over `git archive 5fa32a3`: `./orchestrator`, `./cssa`,
`./cssa/cssamcp` fail to build on the new names, `./cssa/hfsccssa` fails setup (no package), `./diagnostics` gives
"--- FAIL: TestDiagnosticsRegisterToolDeprecated", `./cssa/redact` "--- FAIL: TestDenyListIntentContext"; the script
cases fail: `unreleased-skips-released` ("does not list fleet/hfsc as unstable, unreleased") and the three K7 cases (no
`tree_packages`, no `changelog_missing_packages`). Before the deny-list entry, `TestIntentContextNeverLogged` printed
the canary in the ring, the host sink and the exported records and "0 dropped attributes counted, want at least 6".

**Built.**

* `fleet/orchestrator/orchestrator.go`: A.10's version 2 value; `Kind` and its four outcomes, `Reason` and its eight
  reasons, `Outcome{Kind, Reason, Category}`, `SetOutcome`, `IntentContextMax`; `Inject` writes version 2 (K10's
  mapping, cap and members); `Middleware` writes `{v: 2, outcome, inferred: true}` only when the result carries no
  version 2 value, and no text form. The three version 1 assertions of `orchestrator_test.go` now assert version 2,
  as K10 decides.
* `fleet/cssa/redact/redact.go`: `intent_context` joins `denyList` (K10).
* `fleet/diagnostics/tool.go`: `RegisterTool`'s `Deprecated:` paragraph naming `cssamcp.RegisterInternalLogsTool`
  (O5).
* `fleet/cssa/cssamcp`: `Install`, `Wrap`, `RegisterInternalLogsTool` and `InternalLogsOptions` (A.7); the
  observation middleware records `rpc.server.requests`, `rpc.server.duration` and one completed `server` span per
  `tools/call`, outcome `ok`, `tool_error`, `protocol_error` or `cancelled`; the unprefixed `traceparent` (version
  `00`, lowercase, not all zero) continues the caller's trace, anything else starts a new one and never fails the call.
* `fleet/cssa/hfsccssa`: `Observer(e) (func(hfsc.Event), error)` onto `artifact.transfer.bytes` and
  `artifact.transfer.duration` with `operation`, `outcome`, `class`.
* `fleet/cssa/cssatest/clock.go`: the fake clock (`NewClock`, `Advance`, `Armed`), step 5's first part.
* `fleet/cssa/janitor.go`, `janitor_unix.go`, `janitor_windows.go`, `engine.go`: the janitor once per `Run` after the
  engine's `LOCK` is held, under `<root>/janitor.lock`; `Shutdown`'s drain and the janitor remove `LOCK` last (A35,
  K8). `fleet/cssa/internal/lock/lock.go`: `Probe` and `TakeFile` (deviation 2).
* `fleet/cssa/collect/discover.go`, `discover_windows.go`, `discover_unix.go`: `Discover` reads `current.json` with
  `FILE_SHARE_DELETE` on Windows (K9).
* `scripts/fleet_boundary_check.py`: `released_before`, K5's filter in `changelog-unreleased`.
* `scripts/fleet_consumer_smoke.py`: `tree_packages`, `packages`, `--list-packages --engine cssa`,
  `changelog_missing_packages` and `--changelog-packages <tag>` (K7, Y6's package read); `PACKAGES` is the hand list
  plus the tree's 14 CSSA packages. Its test harness also reports an `AttributeError` as a FAIL line.
* `scripts/plants/0046-cs3.json`: 48 cases.

**Plants.** `scripts/plants/0046-cs3.json`, 48 cases, run by `scripts/plant.py` on the Linux machine
(`run-on-host --host` its alias `--race`): first run 44 caught of the 46 that run off Windows; 2 not caught, both the
pass's own defects, not the code's. "A35/K8 a held LOCK.new removed" passed because the held `LOCK.new` file kept a
fresh modification time, so the age guard, not the probe, spared the directory; the test now ages that file too. "K8
the age guard removed" broke the build (`newest` unused); its replacement is now `if err != nil || newest.IsZero()`.
The rerun of all 8 non-Windows `TestDeadInstanceReclaimed` cases on the same host caught 8 of 8 (`logs/janitor-rerun-wonder.log`).
So 46 of 46 caught off Windows; the two `goos: windows` cases (K9's share flag, the refused remove) wait for the
Windows laptop. Y7's plant, run by `pinned_build.py` on this macOS machine: "CAUGHT Y7 plant: the pinned v0.1.0 build
fails: cssa/cssamcp/plant_y7.go:5:13: undefined: mcp.ResourceLinkResult"; the pinned build itself: "PASS cssamcp
builds at go-mcp-lib v0.1.0". Sample lines: "CAUGHT T2 the middleware installed with UseMiddleware: --- FAIL:
TestToolCallSignals", "CAUGHT K10 intent_context copied into a log record by Inject: --- FAIL:
TestIntentContextNeverLoggedThroughInject", "CAUGHT K5 the released filter removed: FAIL unreleased-skips-released".

**Gates.** One host, the Linux machine (`run-on-host --host` its alias `--race`, `gates_p1.py`), but the Python 3.9
and record gates, which are light and ran on this macOS machine.

| Gate | Exit |
| :--- | :--- |
| `go build ./...` in `fleet/`, `GOOS` darwin, linux, windows | 0, 0, 0 |
| `go vet` over the ten changed packages, the same three `GOOS` | 0, 0, 0 |
| `gofmt -l` (orchestrator, diagnostics, cssa) | 0, no file |
| `make lint`, `GOOS` darwin, linux, windows (both modules) | 0, 0, 0 ("0 issues." twice each) |
| `go mod tidy -diff`, root and `fleet/` | 0, 0 |
| `scripts/fleet_boundary_check.py`; `scripts/ci_contract_check.py` | 0; 0 |
| `scripts/fleet_boundary_check_test.py` (54 ok); `scripts/fleet_consumer_smoke_test.py` (20 ok) | 0; 0 |
| the same two under `/usr/bin/python3` 3.9.6 on this macOS machine | 0; 0 |
| `scripts/fleet_consumer_smoke.py` (`consumer-build`, the 14 CSSA packages included) | 0 |
| `go test -count=1` over the ten changed packages; over `./cssa/...` | 0; 0 |
| `go test -race -count=1` over the ten changed packages | 0 |
| `GOMAXPROCS=2 go test -race -count=50` of the new timer and goroutine tests (`TestToolCallSignals`, `TestObservationSlotNotReplaced`, `TestTraceparentPropagation`, `TestInboundTraceContinued`, `TestHFSCObserverMapping`, `TestDeadInstanceReclaimed`, `TestIntentContextNeverLogged`, `TestIntentContextNeverLoggedThroughInject`, `TestOutcomeSignalFromMetaOnly`); `TestDeadInstanceReclaimed` again after its fix | 0; 0 |
| plants (above) | 1 on the first run (2 of 46 not caught); 0 on the rerun of the 8 janitor cases |
| `check_records.py --check-all`; markdownlint-cli2 0.23.2 over this PLAN and `docs/README.md` (a scratch clone of `5fa32a3` with only those two files, `record_gates.py`) | 0; 0 |

The changes after the gate run are `fleet/cssa/janitor_test.go` (the aged `LOCK.new`), re-run with its race repeat and
plants above, and `gofmt` and golangci-lint over `./cssa` again on this macOS machine (0 issues). A queue claim `pick-host` took on the Linux machine
without `--dry-run` was left to expire at its 1,800 s TTL.

**Choices within the rows, for the review.**

1. The test decoder of A.10 (`decodeV2`) lives in `fleet/orchestrator`'s tests; no public decoder is added before
   the gateway's reader (T7, CS5).
2. `Middleware` keeps a value whose `v` is 2 and replaces any other (a version 1 value a handler wrote raw).
3. `hfsccssa` maps a refused, aborted or uncertain event, or one with a code, to the outcome `tool_error`; others are
   `ok`. An event with no bytes or no duration records no point.
4. `get_internal_logs` renders one A.2 record per line (the record without its stored members, so a 16 KiB record
   stays at most 16 KiB); the truncation line reads "[TRUNCATED: <n> older matching records left out by the byte
   cap]" and comes first; the floor is 16,384 bytes plus that line naming 999 plus one newline. A name is read only
   when the reader's `Sources` lists it as a managed server, so on a child every name is unknown (L19); `*` reads the
   serving process's own ring until the gateway's fleet view (L7, CS5).
5. Records emitted inside a handler do not yet carry the call's trace: no exported name carries a trace through a
   `context.Context` to `logs.Handler` (section 4, A.7). The span record carries it (T1). Follow-up 12.
6. The janitor's `newestChange` is the newest modification time of the directory and its entries, against the
   engine's clock; its Windows `ownedByUser` is false, since the Windows endpoint is a pipe.

**Deviations.**

1. *K10 against X3 (found at the re-ground, above).* `TestIntentContextNeverLogged` is split: the attribute half in
   `fleet/cssa`, the `Inject` and `Middleware` half as `TestIntentContextNeverLoggedThroughInject` in
   `fleet/orchestrator`. No assertion is dropped; the row's package names change only. For the owner to confirm.
2. *Files outside CS3's list.* `fleet/cssa/internal/lock/lock.go` (`Probe`, `TakeFile`: the janitor's probe of
   `LOCK` and `LOCK.new` and its lock, which only the lock package can make), `fleet/cssa/collect/discover_unix.go`
   (the non-Windows twin of `discover_windows.go`), and the test seams `fleet/cssa/janitor_export_test.go` and
   `fleet/cssa/collect/pointer_rename_windows_test.go`. For the owner to confirm.
3. *K8's self-skip plant.* With the skip removed, the engine's own `LOCK` is held, so the probe already spares the
   directory and no outcome changes; the plant is caught only through a seam (`SetReclaimHook`) that asserts the
   janitor never considers its own directory.

**Not done, and why.**

* 0047's LV1 and P2's dial cases (step 6): LV1 runs under 0047's PLAN, whose own approval word for LV1 is not in this
  pass's brief.
* `cssatest`'s fake collector, fault peers and the record and replay harness with Confirmation's four invariants
  (step 5): only the fake clock is built.
* The CHANGELOG entry (step 9): it lands in CS3's last commit, after LV1 and after 0044's `fleet/v0.4.0` entry, which
  still sits under `## Unreleased`. (*Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* one `## v0.4.0` entry holds both.)
* The tag step (step 10) and Y6's, K2's and K6's tag evidence: the owner's.
* The Windows legs (A35/K8's refused remove, K9) and their two plants (`goos: windows`) need the Windows laptop; this
  pass gates on one host, so they run in the pre-push host run.
* The Y7 pinned build is a scratch script (`pinned_build.py`), outside the PLAN's Files; it ran and its plant was
  caught (below).

**Follow-ups.** 12: a trace carried through `context.Context` to `logs.Handler`, so records a handler emits carry
the call's trace (needs a row and an exported name).

### Phase CS3, pass 2 (2026-12-27)

**Owner's word (2026-12-27, verbatim).** "Approve 0047 LV1; CS3 pass 2 builds the rest (Recommended)". On pass 1's
deviations: "Accept, pending review (Recommended)"; the code review upheld all three. On K10's cap: "Bound the
encoded size (Recommended)". **Base.** `main` at `5fa32a3` with pass 1 uncommitted, and other agents' records (0053,
0057, 0061, 0062) untouched. Nothing staged or committed. Evidence: `<scratch>/cssa-cs3/` (`gates_p2.py`,
`make_plants_p2.py`, `lintfix_p2.py`, `win-plants.json`, `changelog-v0.5.0-draft.md`, `logs/p2/`, `logs/p2b/`).

**The pass 1 review's fixes.**

| Finding | Fix | Test (red, then green) | Plant |
| :--- | :--- | :--- | :--- |
| K10's cap counted raw bytes (`capIntent`); 256 control bytes encode to 1,687 bytes, over A.10's 1 KiB | MADR row K10 amended (cap amendment, 2026-12-27) and A.10's `intent_context` row annotated. `fleet/orchestrator/orchestrator.go`: `ValueMax` (1,024); `fitValue` binary-searches the rune-boundary prefixes of `intent_context` for the longest whose whole encoded value fits, after the 256-byte cut | `TestInjectIntentContextEncodedBound` (control bytes, quotes, backslashes, control bytes with three-byte runes, quotes with four-byte runes, tabs and newlines; each value at most 1,024 bytes, decoded by T7's reader, a valid prefix, and the longest that fits); `TestInjectIntentContextCap` gains control-byte and quote cases | "the raw 256-byte cap restored", against both tests |
| `cssamcp`'s span name cut by `name[:256]`, mid-rune | `cutName` cuts at the last rune start at or below 256 | `TestLongMultiByteToolNameSpan`: a name whose byte 256 falls inside a three-byte rune gives a 255-byte valid name, the span stored and delivered; a following call's span fixes the order, so no wait decides it | "a span name cut by byte, mid-rune" |
| The janitor returned on any `TakeFile` error with no diagnostic | `lock.ErrHeld` wraps contention only (`flock`'s `EWOULDBLOCK`; Windows' lock and sharing violations); the janitor logs one diagnostic line for any other failure | `TestJanitorLockFailureLogged`: a held `janitor.lock` gives no line; a `janitor.lock` that is a directory gives exactly one | "a janitor lock failure not logged"; "janitor lock contention logged"; "contention not reported as ErrHeld" |
| Deviation 1 relies on X3 at `fleet/cssa/boundary_test.go:108-109` | Confirmed: `case under(fleetModule): return "a fleet package outside fleet/cssa"` refuses it, over `go list -test`'s variants | — | "a fleet/cssa test importing fleet/orchestrator", caught by `TestCSSAImportBoundaries` |

*`checkSpan` and UTF-8, decided here (no row changes).* `checkSpan` (`fleet/cssa/validate.go:213`) keeps checking
length only. `ingest` encodes every record with encoding/json/v2 before any store, sink or exporter sees it
(`fleet/cssa/engine.go:903-907`), and an encoding error is refused there as `ErrInvalid` ("encode: jsontext: invalid
UTF-8"), for every kind and member alike; at an ingress the frame decoder refuses invalid UTF-8 first (row W1). So
invalid UTF-8 cannot reach a sink or an export batch: the pass 1 defect lost the span (refused at `Emit`, counted in
`cssamcp`'s `refused`), it did not break a batch. A span-only check would duplicate the encoder's for one member. The
T2 plant above shows the refusal: with the byte cut the long call's span never arrives.

**0047's LV1** ran in this pass under 0047's PLAN ("Phase LV1, pass 1 (2026-12-27)" there): the A.1 and A.2 DTOs, the
producer's `cssa.logs.setLevel` with its TTL and floors, `LogExportOptions.InitialFloor` applied, the collector-side
plumbing LP1 to LP5, `TestControlAuditSchemaVectors` (V52), and P2's dial cases, `TestPressureComposesWithDial`, with
cssa.policy.changed's `admissionFloor` now the floor in force (row P2; `lane.go`'s `emitPolicy`).

**Step 5, `cssatest`.** Beside pass 1's fake clock (which gains `StepWall`, a wall-clock step that moves no timer):

* `harness.go`: `Capture` (every record of every source a `query.Reader` reports, both channels, page by page),
  `Save` and `Load` (JSON lines, a run kept for replay), and `Check`, Confirmation's four invariants: seq increasing
  per instance and channel; histogram buckets summing to `count`; no metric record without its registered descriptor;
  ring positions increasing per source and channel across instance boundaries.
* `peer.go`: fault peers, producer sessions a test drives by hand against a real collector: `DialPeer`, `Call`,
  `PutCatalog`, `Export` (seqs as given), and the faults `SendRaw`, `Truncate` (a frame cut short), `Drop`.
* `collector.go`: a fake collector on a real `fleet/internal/ipc` endpoint for a producer's tests: one minted
  producer credential, every put, export and append acknowledged, each record kept once per instance, channel and seq,
  faults `Kill`, `Busy`, `Refuse`; `Run` hands its records to `Check`, with CSSA's fleet templates counted as
  registered, as a real ingress has them.
* Tests: `TestCheckInvariants` (a clean run, then each invariant broken alone; a saved run loads back);
  `TestHarnessOverCollector` (over CS2's collector and CS1's rings: a repeated batch, a malformed frame, a cut frame,
  an abrupt drop, a second instance, an in-process restart; the captured run holds the invariants, six records; a seq
  resent after the restart, whose dedup window the restart dropped, is stored again and `Check` names it);
  `TestFakeCollector` (a real exporter: both channels, a kill and a reconnect, a busy answer retried);
  `TestFakeCollectorKeepsOnce`. Each invariant and each fault has its plant (below).

**Y7's pinned build** is now `scripts/fleet_consumer_smoke.py --pinned-core vX.Y.Z` (a file in CS3's list): a copy of
`fleet/` requiring go-mcp-lib at that version, `go list -m` checked to select it, `go build ./cssa/cssamcp`; the
checkout is never written. Its tests in `scripts/fleet_consumer_smoke_test.py` run against the stub go:
`pinned-core-ok` (the three go commands, all in a copy), `pinned-core-other-selected`, `pinned-core-build-fails`,
`pinned-core-refused-before-go`. Pass 1's scratch `pinned_build.py` is retired. Real run: `ok pinned-core`.

**Step 9, the CHANGELOG entry: not written** (deviation 3 below). The draft is `<scratch>/cssa-cs3/changelog-v0.5.0-draft.md`.

**Plants.** `scripts/plants/0046-cs3.json`: pass 1's 48 cases kept, 17 added (65). Gates below.

**Windows (the Windows laptop, native; `run-on-host --host` its alias `--with-git`, with the plants file as an
extra).** The Windows subset (5 cases): `5/5 plants caught`: "K8/A35 (Windows) a directory left by a refused remove
skipped" (`TestDeadInstanceReclaimedWindowsRefusedRemove`), "K9 the share flag dropped" (`TestPointerRenameRetries`),
and the three janitor-lock plants. Then the same tests green on Windows: `TestJanitorLockFailureLogged`,
`TestDeadInstanceReclaimedWindowsRefusedRemove`, `TestControlClientSetLevel`, `TestLogSessionRelayDeadline`,
`./cssa/cssatest` pass, and **two pass 1 tests fail natively** (finding W1 below), so the K9 plant's catch is not
evidence: its test fails without the plant too.

**Choices within the rows, for the review.**

1. While an exporter has a log session, the engine's level floor (0047's configured floor or a dial louder than it)
   replaces each `logs.Handler`'s own `Level`, which applies again only with no log session; a dial has to be able to
   admit DEBUG through a handler built at the default INFO. `TestFloorRecordsNeedNoGap` (CS2) therefore sets the
   configured floor to DEBUG, where it set the handler's level; its assertions are unchanged.
2. cssa.policy.changed names a FATAL-range floor `error`: its enum stops at `error`.
3. The exporter applies `cssa.logs.setLevel` on its reader goroutine, in arrival order, and writes the reply on its
   own goroutine: replying from the reader deadlocked over `net.Pipe` against a collector writing a batch reply at the
   same moment (seen twice in 50 race repeats of `TestDialLifecycle`'s reconnect case in the first gate run, below).
4. `collect` holds a log session's requests in order while the open hook runs, and routes responses meanwhile, so a
   hook that relays and waits for the producer's reply cannot deadlock its own session's reader.

**Deviations.**

1. *Files outside CS3's list (widens pass 1's deviation 2).* `fleet/cssa/internal/lock/lock_unix.go` and
   `lock_windows.go` gain `contended`, the platform test for `ErrHeld`.
2. *0047 files.* LV1's own files are in 0047's PLAN; the 0046 files LV1 touched beyond 0047's list are recorded
   there.
3. *Step 9 not written.* The PLAN puts CSSA's `fleet/v0.5.0` entry after 0044's `fleet/v0.4.0` entry (K6, Cross-record
   order). `fleet/CHANGELOG.md`'s G81 to G84 still sit under `## Unreleased`: 0044's tag step has not titled them
   `## v0.4.0`. A `## v0.5.0` heading above `## Unreleased` would put a later version above earlier unreleased
   content. For the owner, recommended first: (a) write the drafted entry once 0044's `## v0.4.0` heading lands, as
   CS3's last commit (cost: one short follow-up, no code); (b) write it now under `## Unreleased`, beside HFSC's, and
   split at the tags (cost: the owner's v0.4.0 step must move it); (c) write `## v0.5.0` now above `## Unreleased`
   (cost: the file reads out of order until 0044's tag). (*Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* the question is closed: CSSA's entry is in `## v0.4.0`.)
4. *Step 10, the tag:* the owner's.

**Findings (not fixed: outside this pass's list; each blocks CS3's exit until ruled).**

* **W1, two pass 1 Windows legs fail natively.** (i) `TestDeadInstanceReclaimed`, "FAIL the temp-fallback directory
  was left behind": `tempFallback` needs `ownedByUser`, which pass 1 made false on Windows (choice 6, the Windows
  endpoint is a pipe), while the test expects the `cssa-` temp directory reclaimed on every OS. (ii)
  `TestPointerRenameRetries`: "rename … current.json: Access is denied" and 20 retries with a `Discover` handle held
  open: opening `current.json` with `FILE_SHARE_DELETE` (K9) does not let `os.Rename` replace it on this Windows.
  Pre-existing since pass 1, which could not run the Windows legs. Options for (i), recommended first: make the case
  non-Windows with a Windows case asserting no temp directory is followed (cost: one test edit, a row note on A35);
  give `ownedByUser` a Windows owner check (cost: a `GetSecurityInfo` call through `syscall`); drop the case (cost: A35's
  temp leg untested anywhere). For (ii): a K9 record pass (rename with POSIX semantics through `SetFileInformationByHandle`
  `FILE_RENAME_INFO_EX`, or a pointer write that does not replace an open file) (cost: a ruling and a rebuild); keep
  the 0.5 s retry as the only guard and amend K9 (cost: a reader blocks the writer for its open); hold CS3's exit.
* **V52's live combinations.** CS1's generator (`schema.Vectors`) builds 45 valid instances for A.4 and 1,045 plants;
  0047's record passes counted 54 live combinations with their own scratch tools. The MADR calls those counts evidence,
  not a target; `TestControlAuditSchemaVectors` instead checks that each of the 27 variants is in some valid instance.
  For the review.

**Gates.** *First run* (this macOS machine, `run-heavy`, `gates_p2.py`, `logs/p2/`): 22 of 28 exit 0. Failed:
`make lint` under the three GOOS (21 issues: errcheck 13, errorlint 1, goconst 7, all in this pass's new code), `go
test -race` over the changed packages and the 50-repeat (`TestDialLifecycle/reconnect`, "no response", once and twice:
choice 3's deadlock), and the CS3 plants, 62 of 63 caught (the T2 plant broke the build by leaving `utf8` unused; its
replacement keeps it). LV1's plants: 35 of 35. The lint findings, the deadlock and the plant were fixed (`lintfix_p2.py`,
`lane.go`'s `onRequest`), and LP2's last check made fatal so its plant cannot hang the test. *Second run* (`logs/p2b/`):
25 of 28 exit 0.

| Gate | Exit |
| :--- | :--- |
| `go build ./...` in `fleet/`, `GOOS` darwin, linux, windows | 0, 0, 0 |
| `go vet` over the 13 changed packages, the same three `GOOS` | 0, 0, 0 |
| `gofmt -l` (orchestrator, diagnostics, cssa) | 0, no file |
| `make lint`, `GOOS` darwin, linux, windows | **2, 2, 2**: the root module "0 issues."; the fleet module 2 goconst issues (`fleet/cssa/cssatest/collector.go:329`, `peer.go:132`: the string `jsonrpc` three times), which the first run's three goconst findings had hidden |
| `go mod tidy -diff`, root and `fleet/` | 0, 0 |
| `fleet_boundary_check.py`; `ci_contract_check.py`; `check_catalog_schemas.py` and its test | 0; 0; 0, 0 |
| `fleet_boundary_check_test.py`; `fleet_consumer_smoke_test.py` (24 cases); both under `/usr/bin/python3` 3.9 | 0; 0; 0, 0 |
| `fleet_consumer_smoke.py` (`consumer-build`); `--pinned-core v0.1.0` | 0 (`ok consumer-build`); 0 (`ok pinned-core`) |
| `go test -count=1` over the changed packages; over `./cssa/...` | 0; 0 |
| `go test -race -count=1` over the changed packages | 0 |
| `GOMAXPROCS=2 go test -race -count=50` of the new and pass 1 goroutine and timer tests (24, `gates_p2.py`'s list) | 0 |
| plants: `0046-cs3.json`; `0047-lv1.json` | 0 (`63/63 plants caught, 2 skipped (goos)`); 0 (`35/35 plants caught`) |
| `check_records.py --check-all`; markdownlint-cli2 0.23.2 over the two PLANs, 0046's MADR and `docs/README.md` | 0; 0 ("0 issues") |

**Stop.** `make lint` failed on its second run, so the pass ends here by the stop rule ("the same step failing twice"),
with the two goconst findings above unfixed. Plants that end on a hang guard: "LV1 red" (no reply at all, by
design), "LP2 the deadline read as 50 s" (no `ErrRelayFailed` at 5 s), and "V15" (the floors' assertion fails first,
then the expiry wait); each first fails an assertion or, for "LV1 red", has no reply to assert on.

### Phase CS3, pass 3 (2026-12-27)

**Owner's word (2026-12-27, verbatim).** On pass 2's stop: "Pass 3: lint + W1 + rulings (Recommended)". On W1 (i):
"Split by OS (Recommended)". On W1 (ii): "POSIX-semantics rename (Recommended)". On deviation 3 and on 0047 LV1's
deviation 1: "Write both now". **Base.** `main` at `5fa32a3` with passes 1 and 2 uncommitted; other agents' records
(0053, 0057, 0061, 0062) untouched. Nothing staged or committed. Evidence: `<scratch>/cssa-cs3/p3/` (`gates_p3.py`,
`plants_p3.py`, `win-plants-p3.json`, `logs/`, `logs/gates/`).

**Verdict: rulings 1 to 4 built and green; ruling 5 (0047's constructors) stopped by the stop rule.** See 0047's PLAN,
"Phase LV1, pass 2 (2026-12-27)": CS1's `ControlAudit` writes its unset integer members as 0 under encoding/json/v2, so
no constructor over the type can build a valid event; the constructors are parked outside the tree for the owner's
ruling there.

**Rulings applied.**

| Ruling | Change | Test | Plant |
| :--- | :--- | :--- | :--- |
| 1, lint | `fleet/cssa/cssatest/peer.go`: `jsonrpcMember`, the member name, beside `jsonrpcVersion`; `peer.go`'s two requests and `collector.go`'s reply use it | `make lint`, three GOOS, "0 issues." for both modules | — (a lint finding; pass 2's run is its red) |
| 2, W1 (i) | MADR row A35, dated note: the temp-fallback clause off Windows only. `fleet/cssa/janitor_test.go`: `TestDeadInstanceReclaimed`'s temp-fallback case runs off Windows; on Windows it asserts the `cssa-` temp directory is neither removed nor offered to the remove hook | `TestDeadInstanceReclaimed`, green on this macOS machine and natively on the Windows laptop | "A35 (Windows) a cssa- temp directory followed" (`ownedByUser` true on Windows); pass 1's "A35 the temp-fallback directory left behind" now `goos` linux and darwin |
| 3, W1 (ii) | MADR row K9, POSIX-rename amendment (the premise struck, with pass 2's native evidence; the fallback decided). `fleet/cssa/collect/runfiles_windows.go`: `replaceFile` and `posixRename` (`SetFileInformationByHandle`, `FileRenameInfoEx`, `FILE_RENAME_INFO` with `FILE_RENAME_FLAG_REPLACE_IF_EXISTS` and `FILE_RENAME_FLAG_POSIX_SEMANTICS`); on `ERROR_INVALID_PARAMETER`, `ERROR_NOT_SUPPORTED` or `ERROR_INVALID_FUNCTION` the attempt falls back to `os.Rename` under the existing 20-attempt bound. `runfiles_unix.go`: `replaceFile` is `os.Rename`. `discover.go`'s `renamePointer` calls `replaceFile`; `collect.go` gains the `onRenameFallback` seam | `TestPointerRenameRetries` (extended: no retry and no fallback with a `Discover` handle; the bound and no fallback with a foreign handle) and `TestPointerRenamePosixFallback` (new), both natively on the Windows laptop | "K9 the share flag dropped" (now against a passing test); "K9 the POSIX-semantics rename removed"; "K9 POSIX semantics dropped from the flags"; "K9 the fallback removed"; "K9 a foreign handle's refusal taken for a POSIX refusal" |
| 4, deviation 3 | MADR row K6, dated note. `fleet/CHANGELOG.md`: CSSA's entry (the pass 2 draft) under `## Unreleased`, after HFSC's G81 to G84 paragraph; its last line reads "present at CSSA's tag", not "at this tag" | `fleet_boundary_check.py` exit 0; markdownlint-cli2 over the file | — (K6's tag-time read and plant are unchanged) |

*The dependency (ruling 3).* `golang.org/x/sys/windows` is already a direct requirement of the fleet module
(`fleet/go.mod:12`, `v0.51.0`) and already imported by `collect`, so the calls use it; x/sys names the two flags by
their NT equivalents of the same values and has no `FILE_RENAME_INFO`, which `collect` declares. No requirement is
added; `go mod tidy -diff` exits 0 for both modules.

**Windows (the Windows laptop, native; `run-on-host --host` its alias `--with-git`).** `go test -count=1 -v ./cssa
./cssa/collect ./cssa/cssatest`: exit 0, with `TestDeadInstanceReclaimed`, `TestDeadInstanceReclaimedWindowsRefusedRemove`,
`TestJanitorLockFailureLogged`, `TestPointerRenameRetries`, `TestPointerRenamePosixFallback` and
`TestPointerRenameWhileRead` passing. Then the Windows subset (`win-plants-p3.json`, with the plants file as an
extra): `7/7 plants caught`, each against those passing tests: "K8/A35 (Windows) a directory left by a refused remove
skipped", "K9 the share flag dropped", "A35 (Windows) a cssa- temp directory followed", and the four K9 POSIX plants
above. Pass 2's two Windows legs (finding W1) are closed.

**Gates** (this macOS machine, `run-heavy`, `gates_p3.py`, `logs/gates/`): 30 of 30 exit 0.

| Gate | Exit |
| :--- | :--- |
| `go build ./...` in `fleet/`, `GOOS` darwin, linux, windows | 0, 0, 0 |
| `go vet` over the 13 changed packages, the same three `GOOS` | 0, 0, 0 |
| `gofmt -l` (orchestrator, diagnostics, cssa) | 0, no file |
| `make lint`, `GOOS` darwin, linux, windows | 0, 0, 0 ("0 issues." twice each) |
| `go mod tidy -diff`, root and `fleet/` | 0, 0 |
| `fleet_boundary_check.py`; `ci_contract_check.py`; `check_catalog_schemas.py` and its test | 0; 0; 0, 0 |
| `fleet_boundary_check_test.py`; `fleet_consumer_smoke_test.py`; both under `/usr/bin/python3` 3.9 | 0; 0; 0, 0 |
| `fleet_consumer_smoke.py` (`consumer-build`); `--pinned-core v0.1.0` | 0; 0 |
| `go test -count=1` over the changed packages; over `./cssa/...` | 0; 0 |
| `go test -race -count=1` over the changed packages | 0 |
| `GOMAXPROCS=2 go test -race -count=50` of the tests whose files changed off Windows (`TestDeadInstanceReclaimed`, `TestHarnessOverCollector`, `TestFakeCollector`, `TestFakeCollectorKeepsOnce`) | 0 |
| plants: `0046-cs3.json`; `0047-lv1.json` | 0 (`63/63 plants caught, 7 skipped (goos)`); 0 (`35/35 plants caught`) |
| `check_records.py --check-all`; markdownlint-cli2 0.23.2 over 0046's and 0047's MADRs and PLANs, `docs/README.md` and `fleet/CHANGELOG.md` | 0; 0 |

Pass 2's 50-repeat of its other 22 timer tests stands: no file they run changed off Windows.

**Deviations.**

1. *Files outside CS3's list (widens passes 1 and 2).* Ruling 3 changed `fleet/cssa/collect/runfiles_windows.go`,
   `runfiles_unix.go` and `collect.go` (the rename and its seam), beyond K9's `discover.go` and `discover_windows.go`;
   `fleet/cssa/collect/**` is LV1's under 0047, and the rename's home beside `retryableRename` is these files.
2. *Ruling 5 stopped* (0047's PLAN, "Phase LV1, pass 2"): an unexpected state, a pre-existing CS1 defect, not fixed
   here, since the ruling kept CS1's type.
3. *Deviation 3 of pass 2: resolved* by the owner's "Write both now", as above.

**Not done.** 0047's U50 (the ruling there). The tag step: the owner's. The three-host and Linux race runs: the
pre-push host run.

### Phase CS3, pass 4 (2026-12-27)

**Owner's word (2026-12-27, verbatim).** On 0047 LV1 pass 2's stop: "Pointer members + omitzero"; on the pass: "CS3
pass 4 (Recommended)". **Base.** `main` at `5fa32a3` with passes 1 to 3 uncommitted; other agents' records (0053,
0057, 0061, 0062) untouched. Nothing staged or committed. Evidence: `<scratch>/cssa-cs3/p4/` (`gates_p4.py`,
`make_plants_p4.py`, `u50-p4-plants.json`, `logs/gates/`, the Windows logs).

**Verdict: built and green.** CS1's `ControlAudit` takes the pointer form (the MADR's S8 amendment) and 0047's U50
lands: 41 constructors over it, `TestAuditConstructors` green on all 41, U50's five plants and three pointer-form
plants caught on both hosts. The detail is 0047's PLAN, "Phase LV1, pass 3 (2026-12-27)".

**Changed.** `fleet/cssa/wire/payload.go` (the type); `fleet/cssa/wire/audit_gen_test.go`,
`audit_constructors.go`, `audit_constructors_table_test.go`, `audit_constructors_test.go` (new: U50, and S8's
`TestControlAuditOptionalMembers`); `scripts/plants/0047-lv1.json` (8 cases added, 43); the MADRs' S8 and U50
amendments and 0047's record pass 13; the maps' S8 and U50 rows. No caller of `ControlAudit` exists outside
`fleet/cssa/wire`'s tests, and its emitter is 0047's LV2, not yet written, so no other file changed.

**Windows (the Windows laptop, native; `run-on-host --host` its alias `--with-git`).** `go test -count=1 -v
./cssa/wire`: exit 0, before and after the lint refactor below. The 8 new plants (`u50-p4-plants.json` as an extra):
`8/8 plants caught`.

**Gates** (this macOS machine, `run-heavy`, `gates_p4.py`, `logs/gates/`): 27 of 30 exit 0 on the first run; the three
`make lint` runs failed on files this pass brought from the parked copy, which pass 3 never linted in the tree:
`audit_gen_test.go` not gofmt-formatted (import order) and gocognit 67 over 50 on `TestAuditConstructors`. Fixed by
`gofmt -w` and by moving the per-call checks into `auditChecker`'s methods, no assertion changed; then `make lint`,
`GOOS` darwin, linux and windows, exit 0, "0 issues." twice each; `go test -race -count=1 -v ./cssa/wire` exit 0;
the 8 new plants `8/8 plants caught`; the Windows leg again exit 0.

| Gate | Exit |
| :--- | :--- |
| `go build ./...` in `fleet/`, `GOOS` darwin, linux, windows | 0, 0, 0 |
| `go vet` over the 13 changed packages, the same three `GOOS` | 0, 0, 0 |
| `gofmt -l` (orchestrator, diagnostics, cssa) | 0, but listing `cssa/wire/audit_gen_test.go`; after the fix, no file |
| `make lint`, `GOOS` darwin, linux, windows | 2, 2, 2; after the fix 0, 0, 0 ("0 issues." twice each) |
| `go mod tidy -diff`, root and `fleet/` | 0, 0 |
| `fleet_boundary_check.py`; `ci_contract_check.py`; `check_catalog_schemas.py` and its test | 0; 0; 0, 0 |
| `fleet_boundary_check_test.py`; `fleet_consumer_smoke_test.py`; both under `/usr/bin/python3` 3.9 | 0; 0; 0, 0 |
| `fleet_consumer_smoke.py` (`consumer-build`); `--pinned-core v0.1.0` | 0; 0 |
| `go test -count=1` over the changed packages; over `./cssa/...` | 0; 0 |
| `go test -race -count=1` over the changed packages | 0 |
| the wire tests of U50, S8 and V52 (`-v`) | 0 |
| plants: `0046-cs3.json`; `0047-lv1.json` | 0 (`63/63 plants caught, 7 skipped (goos)`); 0 (`43/43 plants caught`) |
| `check_records.py --check-all`; markdownlint-cli2 0.23.2 over 0046's and 0047's MADRs and PLANs, `docs/README.md` and `fleet/CHANGELOG.md` | 0; 0 (rerun after these entries were written: 0; 0) |

The `gofmt -l` gate exits 0 whether or not it lists a file; its log listed `cssa/wire/audit_gen_test.go`, which the
exit code hid and `make lint` caught (a follow-up: the gate script should fail on any listed file); after `gofmt -w`,
`gofmt -l` over `fleet/cssa/wire` lists nothing. No goroutine or timer test was added or changed, so passes 2 and 3's 50-repeats stand.

**Deviations.**

1. *A third LV1 build pass* (0047's LV1 pass 3), authorized by the owner's "CS3 pass 4 (Recommended)".
2. *`fleet/cssa/wire/payload.go`*, CS1's file, changed under the S8 amendment (0047's Deviation 3).
3. *The lint refactor* of `TestAuditConstructors` (a parked file's first lint in the tree): structure only.

**Not done.** `fleet/CHANGELOG.md`'s `fleet/cssa/wire` bullet does not name the 41 constructors or the pointer form
(a follow-up for the tag step). The tag step: the owner's. The three-host and Linux race runs: the pre-push host run.

### Phase CS3, pass 5 (2026-12-28)

**Owner's word (2026-12-27, verbatim).** On the code review of passes 2 to 4: "Pass 5: bug + both minors
(Recommended)". **Base.** `main` at `a70cfe1` with passes 1 to 4 uncommitted; other agents' records (0053, 0061,
0062) untouched. Nothing staged or committed. Evidence: `<scratch>/cssa-cs3/p5/` (`gates_p5.py`,
`make_plants_p5.py`, `win_p5.py`, `win-p5-plants.json`, `logs/`, `logs/gates/`).

**Verdict: built and green.** The review's one important finding and its two minors are fixed, each tested red and
caught by its plant on this macOS machine and natively on the Windows laptop, and pass 4's two follow-ups are closed.

| Finding | Fix | Test | Plant |
| :--- | :--- | :--- | :--- |
| Important: a caller's ctx ending first removed the relay (`level.go`'s deferred delete), so the producer's later valid reply named no relay and `response` closed the session as malformed, against `SetLevel`'s doc and 0047 row V60 ("only W1 and that deadline close a log session") | `fleet/cssa/collect/level.go`: `SetLevel` removes the relay itself on each outcome but ctx's; on ctx's end `keepRelay` keeps it in flight, on a goroutine counted in `connWG` (added under `c.mu` while the collector is not shutting down, so the add precedes `Shutdown`'s wait), until the reply (taken and dropped), the relay's 5 s deadline on the engine's clock, or the session's end; `relays.drop` removes it | `TestLogSessionRelayCancelKeepsSession` (new): cancelled, then the reply at 4 s: `ping` succeeds, no malformed close, no relay left in flight; cancelled, then no reply: open at 4.999 s, closed once with reason `relay` at 5 s, no relay left | "LP2/V60 the relay removed when the caller's ctx ends (the early delete)"; "LP2/V60 the kept relay's deadline leaving the session open" |
| Minor: `TestLogSessionOpenHookRunsFirst` held one request, so a last-in, first-out `next` passed | none in the code: `hookQueue.next` was first-in, first-out | `TestLogSessionOpenHookRunsFirst` extended: three requests (`first`, `second`, `third`) held while the hook runs, their replies asserted in that order | "LP3 held requests served last in, first out" |
| Minor: `cssatest.Collector.Refuse` had no caller in any test | none in the code | `TestFakeCollectorRefuse` (new): while refusing, `DialPeer` fails with `ErrPeerRefused` by the close, not a timeout, and no session is counted; after `Refuse(false)` one session opens | "cssatest the fake collector's Refuse a no-op" |
| Pass 4 follow-up: the CHANGELOG's `fleet/cssa/wire` bullet | `fleet/CHANGELOG.md`: the bullet names `ControlAudit`'s change from the value form present, unreleased, at `fleet/v0.3.0` to pointer members tagged `omitzero` (S8), and the 41 `NewAudit` constructors, one per live variant combination of A.4 (0047 row U50) | markdownlint-cli2 and `fleet_boundary_check.py` (below) | — |
| Pass 4 follow-up: the gate script's `gofmt -l` step passed while it listed a file | `gates_p5.py`'s gofmt step fails when gofmt fails or lists any file, one `FAIL not gofmt-formatted: <path>` line each | gate `gofmt-gate-plant`: the same check over a temporary directory | an unformatted file: step exit 1 ("CAUGHT the gofmt step fails on an unformatted file"); a formatted one: exit 0 |

*Decided within the rows, for the review.* After a cancelled caller, the relay's 5 s deadline still closes the
session when no reply comes: row LP2's "no reply at 5 s: the relay fails and that log session is closed, once"
holds for every request sent, and V60's deadline is that one. A cancelled relay's reply is dropped: no caller is
left to take it. The deadline is the protocol bound on the engine's clock; no wall-clock wait decides a test.

**Plants.** `scripts/plants/0047-lv1.json`: 3 cases added (46); "LP2 the session left open at expiry" re-anchored
(its anchor, `cn.close(reasonRelay)`, now occurs twice in `level.go`; the plant still removes the deadline's close in
`SetLevel`). `scripts/plants/0046-cs3.json`: 1 case added (71). `make_plants_p5.py` refused to write while any anchor
of a case naming `level.go`, `conn.go` or `collector.go` occurred other than once. "LP2/V60 the kept relay's deadline
leaving the session open" and "LP2 the deadline read as 50 s" end on the test's 20 s hang guard, which only bounds
the wait: with the plant the session never closes.

**Windows (the Windows laptop, native; `run-on-host --host` its alias `--with-git`).** `go test -count=1 -v
./cssa/collect ./cssa/cssatest`: exit 0, `TestLogSessionRelayCancelKeepsSession`, `TestLogSessionOpenHookRunsFirst`
and `TestFakeCollectorRefuse` passing. The 12 plants of `LP2`, `LP3` and the fake collector (`win-p5-plants.json` as
an extra): `12/12 plants caught`.

**Gates** (this macOS machine, `run-heavy`, `gates_p5.py`, `logs/gates/`): 32 of 32 exit 0 on the first run.

| Gate | Exit |
| :--- | :--- |
| `gofmt-gate-plant` (an unformatted file fails the step; a formatted one passes) | 0 (exit 1; exit 0) |
| `go build ./...` in `fleet/`, `GOOS` darwin, linux, windows | 0, 0, 0 |
| `go vet` over the 13 changed packages, the same three `GOOS` | 0, 0, 0 |
| `gofmt -l` (orchestrator, diagnostics, cssa), failing on any listed file | 0, "0 files listed" |
| `make lint`, `GOOS` darwin, linux, windows | 0, 0, 0 ("0 issues." twice each) |
| `go mod tidy -diff`, root and `fleet/` | 0, 0 |
| `fleet_boundary_check.py`; `ci_contract_check.py`; `check_catalog_schemas.py` and its test | 0; 0; 0, 0 |
| `fleet_boundary_check_test.py`; `fleet_consumer_smoke_test.py`; both under `/usr/bin/python3` 3.9 | 0; 0; 0, 0 |
| `fleet_consumer_smoke.py` (`consumer-build`); `--pinned-core v0.1.0` | 0; 0 |
| `go test -count=1` over the changed packages; over `./cssa/...` | 0; 0 |
| `go test -race -count=1` over the changed packages | 0 |
| `GOMAXPROCS=2 go test -race -count=50` of `TestLogSessionRelayCancelKeepsSession`, `TestLogSessionRelayDeadline`, `TestLogSessionOpenHookRunsFirst` (`./cssa/collect`) and `TestFakeCollectorRefuse` (`./cssa/cssatest`) | 0 |
| the wire tests of U50, S8 and V52 (`-v`) | 0 |
| plants: `0046-cs3.json`; `0047-lv1.json` | 0 (`64/64 plants caught, 7 skipped (goos)`); 0 (`46/46 plants caught`) |
| `check_records.py --check-all`; markdownlint-cli2 0.23.2 over 0046's and 0047's MADRs and PLANs, `docs/README.md` and `fleet/CHANGELOG.md` | 0; 0 (rerun after this entry was written: 0; 0) |

**Deviations.**

1. *A fifth CS3 build pass*, and a fourth on 0047's LV1 rows LP2 and LP3, authorized by the owner's word above.
2. *The gate script* is a scratch script, as passes 1 to 4's were; its gofmt step and plant are in
   `<scratch>/cssa-cs3/p5/gates_p5.py`, not in the repository.

**Not done.** 0047's PLAN test map rows LP2 and LP3 do not yet name `TestLogSessionRelayCancelKeepsSession` or the
held-order leg (a record follow-up; this pass's brief named only this entry). The tag step: the owner's. The
three-host and Linux race runs: the pre-push host run.

### Phase CS3, pass 6 (2026-12-28)

**Owner's word (2026-12-28, verbatim).** On the pre-push failure of `c16edd0`: "Classify + allowlist (Recommended)".

**Finding.** The pre-push run on Linux and Windows failed `internal/testsafety` `TestModuleSafety/B_primitives_are_allowlisted`:
rule B reported `.Kill` as not allowlisted at `fleet/cssa/cssatest/collector.go:208` and
`fleet/cssa/cssatest/cssatest_test.go:389`, both added by CS3. Both are the fake collector's own `Kill` fault, which closes
its sessions and signals no process.

**Fix.** Both sites are classified as test-harness fault injection in 0010's dated note of 2026-12-28
(`docs/decisions/0010-MADR-make-tests-unable-to-signal-real-processes.md`) and allowlisted in
`internal/testsafety/allowlist.go` (site `fault-injection`, primitive `.Kill`, count 1 each); nothing else is loosened.

**Why the gates missed it.** CS3's gate list ran package-level tests only (`./cssa/...`, `./orchestrator`) and so never ran
the root module's `go test ./...`, where `internal/testsafety` scans `fleet/`. **CS3's gates now also include:** the root
module's `go test ./...`; the fleet module's `go test ./...`; `make race` (both modules); and `make lint` with
`GOOS=linux`, `GOOS=windows CGO_ENABLED=0` and `GOOS=darwin CGO_ENABLED=0`, as CI runs it (a darwin lint on a Linux host
without `CGO_ENABLED=0` fails to type-check gopsutil's cgo files; that is the invocation, not the code).

### CS3 tag step, pre-tag (2026-12-30)

**Owner's word (2026-12-30, verbatim).** "One tag: fleet/v0.4.0 (Recommended)" (amends K6: HFSC's G81 to G84 and CSSA,
with 0047's fleet side, ship together) and "Commit on origin/main (Recommended)". **Base.** `origin/main` at
`e8fe1e1`, CI run 52340404522 green. Records and `fleet/CHANGELOG.md` only; no code. No tag was cut and nothing was
pushed by this step.

**CHANGELOG.** `## Unreleased` is now `## v0.4.0`; "present at CSSA's tag" reads "present at this tag".

**Evidence**, over a `git stash create` commit of the tree with the new CHANGELOG (no ref is created). "Pre-tag" calls
`check_changelog_unreleased` from `scripts/fleet_boundary_check.py` with its `tag_commit` replaced by that commit,
since `refs/tags/fleet/v0.4.0` does not exist yet.

| Command | Exit | Key output |
| :--- | :--- | :--- |
| `fleet_boundary_check.py --case changelog-unreleased --version fleet/v0.4.0 --engine cssa` | 1 | the tag does not resolve (expected before the tag) |
| the same, `--engine hfsc` | 1 | the same |
| pre-tag, `--engine cssa` | 0 | `ok changelog-unreleased` |
| pre-tag, `--engine hfsc` | 1 | 21 `FAIL` lines: each `fleet/cssa` package, internal ones included, is not listed "unstable, unreleased" |
| `fleet_consumer_smoke.py --list-packages --engine cssa` | 0 | 14 packages |
| `fleet_consumer_smoke.py --changelog-packages fleet/v0.4.0` | 0 | `ok changelog-packages` |
| `fleet_boundary_check.py` | 0 | 12 `ok` lines; `changelog-unreleased` skipped |
| `make check-records` | 0 | |
| `make markdownlint` | 0 | |

**The `--engine hfsc` failure.** K2 reads a tag as one engine's and demands the other engine's packages as "unstable,
unreleased". `fleet/v0.4.0` releases CSSA, so listing them so would be false; the entry does not. This step's PLAN runs
K2 as `--engine cssa` (step 10), which passes. No script was changed.

**Not done.** The tag; after it, the `--version fleet/v0.4.0` runs above against the real tag, and Y6's `ls-remote`,
`go list -m` and `consumer-tagged` evidence.

### Deviation: `TestObservableInstrumentsOnSampler` waits for `Run` before cleanup (2026-12-31)

**Owner's ruling (2026-12-31, verbatim).** "Fix the flake first (Recommended)". Test-only; no row, no production code
and no other test changes. Row C4's test keeps its assertions.

**Found by** magictools 0057 Phase 3's pre-push full host run, on the macOS fleet leg only (Linux and Windows passed
the same tree): `fleet/cssa/metric` `TestObservableInstrumentsOnSampler` (`metric_test.go:202`) failed with
`testing.go:1619: TempDir RemoveAll cleanup: unlinkat <tmp>/TestObservableInstrumentsOnSampler…/001: directory not
empty`. Pre-existing: the outgoing 0057 commits do not touch `fleet/`.

**Cause.** The test started `go func() { _ = e.Run(ctx) }()` and registered only `cancel` as a cleanup. `newEngine`'s
`e.Close()` cleanup waits for Shutdown's drain, not for `Run`. `Run` calls the janitor (`engine.go:303`) outside
Shutdown, and the janitor creates `<root>/janitor.lock` (`janitor.go:161`, `lock.TakeFile` with `O_CREATE`). A `Run`
still in its start-up writes when the test ends writes under the root while `t.TempDir`'s `RemoveAll` empties it.

**Fix.** The test closes a channel when `Run` returns, and its cleanup cancels `Run`, then waits on that channel.
The cleanup is registered after `newEngine`'s `t.TempDir` and `Close`, so it runs first (cleanups run last in, first
out). No sleep and no wall-clock wait.

**Red first**, on scratch copies of the tree, never the clone. Unmodified, the test passed 500 of 500 runs alone on
the macOS machine (`-count=500`): the race needs the load of a full suite run. With a seam in `Engine.Run` (on the
copy only) that holds `Run`'s start-up writes until the context ends or Shutdown completes, then writes a file under
the root for 200 ms, the unfixed test failed 2 of 20 and 29 of 200 runs, each with the leg's message (`unlinkat
<tmp>/…/001: directory not empty`). The fixed test, with the same seam, passed 200 of 200.

**Stability** (the macOS machine, under `run-heavy`): `go test -count=200 ./cssa/metric/` exit 0;
`GOMAXPROCS=2 go test -race -count=50 ./cssa/metric/` exit 0. `gofmt -l`, `go vet` and golangci-lint for darwin,
windows and linux with `CGO_ENABLED=0` over `./cssa/metric/`: exit 0, no findings.

**Follow-ups, not fixed (same shape: `Run` in a goroutine, cancelled at cleanup or `defer` with no wait, the root a
`t.TempDir`):** `fleet/cssa/query/query_test.go:34-35` (`TestReadsAreSideEffectFree`);
`fleet/cssa/runtimemetrics/runtimemetrics_test.go:165-166` (`TestRuntimeSamplerEveryOS`);
`fleet/cssa/runtimemetrics/hostcpu/hostcpu_test.go:296-297` (`TestHostCPUUtilization`);
`fleet/cssa/lock_test.go:134-135` (`TestLockNotTaken`, where `Run` cannot take the LOCK and so never runs the janitor).
