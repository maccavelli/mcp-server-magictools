---
status: in-progress
date: 2026-12-30
associated-madr: "0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md"
---

# Implement: control fleet log levels from the dashboard and the agent

Associated MADR: [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md)
(`accepted` 2026-12-15, "Accept all; draft PLANs (Recommended)"; amended by its record passes 2, 3 and 4, status still
`accepted`, no row open; *record pass 5, 2026-12-18:* `proposed` again, with the owner's rulings U17–U37 on a
missing-case review, rows LP1–LP5, four open rows (V43, V48, V51, V52) and two out of scope (V53, V54)). Row IDs (V, U, Y, K; *record pass 5:* LP) and section numbers are that record's. Phase names LV0 to LV3 are the
MADR's "Phase outline the PLAN will take". The CSSA phases CS0 to CS6 belong to
[0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
(`accepted` 2026-12-15), and the HFSC phases P0, PS and P1 to P8 to
[0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md)
(`accepted` 2026-12-15; its P7 is dropped). This PLAN names them only to place its own phases against them. 0046's
PLAN already places every LV phase (its "Cross-record order", its CS0, CS3 and CS5, and its prerequisite PR8); this
PLAN follows that placement and changes none of it.

Nothing here runs until the owner approves this PLAN and says `proceed`, `execute the plan` or `do phase N`.

Prerequisite IDs in this PLAN are `LR1` to `LR8`. They are not state-table rows, and they do not reuse 0046's `PR` or
0044's `Q` prerequisite IDs.

**Amendment, 2026-12-18 (record pass 5).** Follows the MADR's record pass 5 and a missing-case review of this PLAN
(2026-12-18, at `753abd4`; items R1–R16 and defects 1–9, review IDs). The status stays `proposed`. Replaced text is
struck through, not deleted. What changed here:

- The map gains the MADR's new rows: LP1–LP5 (the plumbing's tests now test rows, defect 1), V41, V42, V44–V47, V49,
  V50 and U17–U37; V15's producer half moves into LV1 (defect 3). The four open rows are not mapped as decided: each
  stops the phase that meets it until the owner rules it ([Stop rules](#stop-rules)).
- LP4 tests the current and the last instance's state (defect 2); LP1 carries U21's no-function case and LP3 U20's
  outcome.
- The repeat-race list gains LP1–LP5 and the new timer tests (defect 4).
- LV1's entry needs 0046 CS3's step 5, `cssatest` with the fake clock (defect 5).
- The follow-ups are rows, so the out-of-scope bullet no longer meets the stop rule (defect 6).
- LV2 and LV3 reach `main` in one push, and roll back together (U36, defect 7).
- 0046's CS3 step 9 and row Y6 name the plumbing's public `collect` API (defect 8; 0046's record pass 8).
- LV3 builds the annotation values (V45) and the inventory generator (V46, defect 9).
- 0046's row S13 gains `pattern` by 0046's record pass 8 (U22), which needs the owner's re-approval before 0046's CS1
  builds S13; if CS1 has exited by then, LV1 adds S13's `pattern` cases inside CS3, still before CSSA's tag.

**Amendment, 2026-12-19 (record pass 6).** Follows the MADR's record pass 6 (A.4 re-addressed in full; owner rulings
U41 to U46 on the design study's D1 to D6) and 0046's record pass 9 (the catalog dialect, jsonschema-go, S22 ruled,
S23, S24). The status stays `proposed`. Replaced text is struck through, not deleted. What changed here:

- The map gains V52 (decided), V55 to V58 and U41 to U46. V18's cases keep only the value rules (the MADR's A.4,
  "Outside the schema", items O1 to O13); its structural cases move to V52's generated vectors in LV1.
- LV1 step 3 builds A.4 as a committed JSON Schema 2020-12 document on 0046's dialect, its Go payload type and
  `TestControlAuditSchemaVectors`; S13's `pattern` is built by 0046's CS1 as part of the dialect, so LV1's
  "CS1-exited" branch is struck.
- LV2's emitter builds each event through one constructor per A.4 variant; LV3's `levelChanges` gains `rejected` and
  `truncated`.
- The stop rule on V52 is struck; LV1's step 3 now waits for the owner's re-approval of 0046's record passes 8 and 9
  and for CS1's dialect.
- ~~V43, V48 and V51 stay open in the MADR (the owner ruled them on 2026-12-19; a later pass records them), so their
  stop rules stand.~~
- *Delta check, 2026-12-19 (inside record pass 6; no new pass).* The MADR records the owner's rulings on V43, V48 and
  V51 as rows U38 to U40, so no row is open and the three stop rules are struck. LV2 gains V43 and V48 (U38, U39) and
  `internal/client/lifecycle.go` in its files (the legacy spawn reads the level at `:776`); LV3 gains V51 (U40) and
  waits for the `fleet/presentation` record U40 creates. The map gains rows V43, V48, V51, U38, U39 and U40; rows
  V18, V35 and V57 gain the cases the MADR's delta notes add; V36 gains the rejected-entry case and plant the MADR's
  row already named; the V52 and U22 rows' unanchored-pattern plant is corrected (caught by `ParseSchema`, not by a
  vector, while `maxLength` is 32).

**Amendment, 2026-12-19 (record pass 7).** Follows the MADR's record pass 7: the owner's ruling on item O4, "Add a
replyKind enum member" (MADR row U47), adds the tag `replyKind` (`floors`, `error`) on `cause: producer_refused` and
splits the two `producer_refused` effect variants on it; 0046's facet tag cap goes from four to five. The status stays
`proposed`. What changed here:

- The map gains U47, V59, V61 and V62 (all LV2); rows V18, V29, V30 and V52 gain the cases and plants the MADR's
  record pass 7 notes name. V60 is open and unmapped; it stops LV2's relay-reply handling (and LV1's LP2 if its option
  (a) is ruled).
- LV1 step 3's A.4 document carries `replyKind` and 13 effect variants. The record pass's scratch tools generated
  3,042 vectors from it (51 live combinations), 0 FAIL; that count is evidence for the record, not a target for
  `TestControlAuditSchemaVectors`, whose generator is 0046's.
- The follow-up on item O4 is closed.

**Amendment, 2026-12-19 (record pass 8).** Follows the MADR's record pass 8: the owner's ruling on V60, "Add replyKind
malformed" (MADR row U48), adds `malformed` to `replyKind` and the effect variants `producer-refused-malformed` and
`producer-refused-at-open-malformed`; the owner's ruling "Keep the cap at 5 (Recommended)" ratifies 0046's tag cap of
five (0046 row S23). The status stays `proposed`. Replaced text is struck through, not deleted. What changed here:

- The map gains V60 and U48 (LV2, with LP2's raw-reply case in LV1), V64 (LV2) and V65 (LV1); rows V18, V29, V30, V52
  and V62 gain the malformed cases and plants the MADR's record pass 8 notes name. The V60 stop rule is struck.
- ~~The MADR's new open row V63 (the code a malformed reply gives) is unmapped. It stops LV1's step 3, because the
  committed A.4 document's two malformed variants carry its `refusedCode` cell, and so CSSA's tag; and it stops LV2's
  relay-reply step.~~ *(Record pass 9: V63 is ruled, U49; see the next amendment.)*
- LV1 step 3's document carries `replyKind`'s three values and 15 effect variants. Two counts in that step, stale since
  record pass 7, are annotated (the root's members, the variants).
- The record pass's scratch tools generated each of V63's three options' documents: 3,816 vectors for (a) and (b) and
  3,810 for (c), 54 live combinations each, 0 FAIL; evidence for the record, not a target for
  `TestControlAuditSchemaVectors`. *(Record pass 12, 2026-12-27, MADR row U50: the committed document has 41 live
  combinations; 54 is not reproducible and does not describe it.)*

**Amendment, 2026-12-19 (record pass 9).** Follows the MADR's record pass 9: the owner's ruling on V63, "3010 unavailable (Recommended)" (MADR
row U49): a malformed producer reply gives `refusedCode` 3010 in the event, the caller's error 3010 and a `levelChanges`
entry `unavailable` with `code` 3010. The status stays `proposed`. Replaced text is struck through, not deleted. What
changed here:

- The map gains V63 (LV2, with the `refusedCode` cell's vectors in LV1 through V52) and U49 (LV2). V63's stop rule
  (LV1's step 3, and so CSSA's tag; LV2's relay-reply step) is struck: no row is open.
- LV1 step 3's document carries `refusedCode` as `R 3010–3010` in the two malformed variants. The record pass's scratch
  tools generated the document from the edited tables: 3,816 vectors, 111 valid, 0 FAIL; evidence for the record, not a
  target for `TestControlAuditSchemaVectors`.
- The counts: 121 rows, 119 decided, 2 out of scope, 0 open; LV2 74, the total 119 (18 + 74 + 25 + 1 + 1).

**Amendment, 2026-12-20 (record pass 10).** Follows the MADR's record pass 10: MCP 2026-07-28 removes
`logging/setLevel` and sets the log level per request through `_meta` `io.modelcontextprotocol/logLevel` (SEP-2575;
0046 CS0's finding 4; the owner's ruling "Record pass now, in parallel"). The dial never uses MCP logging: its relay
is CSSA's `cssa.logs.setLevel` on the log session (0046 section 6). The MADR adds rows SL1 to SL7, each decided from
earlier rows and rulings, and no row is open. The status stays `proposed` (approved, not started). Nothing is struck:
no earlier step is superseded. What changed here:

- The map gains SL1 to SL7, all in LV2, with SL3's vector case in LV1 through V52's `TestControlAuditSchemaVectors`.
- LV0's step 1 re-reads the MADR's grounding added in record pass 10 (the four MCP pages, the `mcp/server.go` ranges
  of go-sdk v1.6.1 and v1.8.0, `internal/client/lifecycle.go:330`, `internal/logging/logging.go:399-424`, go-mcp-lib's
  `protocol/owned.go:3689`, 0046's section 6 and its PLAN's Phase CS5 steps 2 and 3); a page whose quoted text has
  changed is a `changed` citation and stops LV0.
- LV2 writes one new test, `TestNoMCPLogLevelControl`, in `internal/loglevel` (a file of LV2's new package, so no new
  shared file), and V60's `TestProducerReplyClassification` gains a −32601 case (SL4). LV2 re-runs 0046's
  `TestMagicToolsLegacyLogSinksRetired` (L13) on its tree for SL6.
- The counts: 128 rows, 126 decided, 2 out of scope, 0 open; LV2 81, the total 126 (18 + 81 + 25 + 1 + 1).
- Checked on a scratch clone of this repository at `83b75e4` with the two edited 0047 records copied in:
  `python3 scripts/check_records.py --check-all`, exit 0; `npx --yes markdownlint-cli2@0.23.2` over the two records,
  exit 0, "0 issues in 0 files".

**Amendment, 2026-12-30 (record 0063, record pass 5).** The owner ruled on 0063's row O17 on 2026-12-30, verbatim:
"Move the UI to the redesign (Recommended)". The MADR's amendment of that date records it on row Y3. Only the dial's
dashboard view moves, to 0063's dashboard redesign
([0063-PLAN-redesign-the-dashboards-on-cssa-channels.md](0063-PLAN-redesign-the-dashboards-on-cssa-channels.md), phase
RD4), which starts after 0046's CS5 and the CSSA channels (0063 O15). The status stays `in-progress`. Replaced text is
struck through, not deleted. What changed here:

- LV3's step 5 (the dial's view) and its dashboard files are struck. LV3 keeps the two agent tools, and V1 to V3 stay
  LV2's, tested from a control session at the dial function.
- No row moves out of this PLAN: no LV3 row was tested through the dashboard view. The counts are unchanged.
- The shared-file lines for the dashboard files and `main.go`, the repeat-race list and the delegation line are
  annotated.
- Cost, accepted by the ruling: no dashboard dial from CS5 until the redesign lands.

## Goal

- The A.1, A.2 and A.4 DTOs of the MADR exist in `fleet/cssa/wire`, held to 0046's golden test (0046 row S8), and the
  producer handles `cssa.logs.setLevel` with its monotonic TTL and its three floors (sections 8 and 9, Appendix A.2).
  Both land in 0046's CS3, before CSSA's tag, and ship in that tag (row Y3). So does the collector-side plumbing in
  `fleet/cssa/collect` (LR4, ruled 2026-12-16; Y3's amendment of the same day).
- MagicTools' side exists inside 0046's CS5: the collector's dial function and table, the per-target lock, the audit
  and its durability, the relay, configured-change detection with the legacy restart's new trigger and scope, the
  reserved name `magictools`, `analyze_system_logs`' `setLevel`, `update_config`'s level keys as agent dials~~, and the
  dashboard dial over the control session~~ (sections 1 to 10, Appendix A.3). *Amendment 2026-12-30 (0063 O17):* the
  dial's dashboard view is built by 0063's redesign.
- ~~The MADR's state table has 58 rows, **58 decided** (V1 to V37, U1 to U16, Y1 to Y3, K3, K4), none out of scope,
  none open.~~ *Record pass 5:* the MADR's state table has 98 rows: **92 decided** (V1 to V37, V41, V42, V44 to V47,
  V49, V50, LP1 to LP5, U1 to U37, Y1 to Y3, K3, K4), 2 out of scope (V53, V54) and **4 open** (V43, V48, V51,
  V52). Every decided row appears in [Rows-to-tests map](#rows-to-tests-map), each test first seen to fail on a planted
  defect in a scratch copy. Each open row stops the phase that meets it until the owner rules it. *Record pass 6
  (2026-12-19):* 108 rows: **103 decided** (V52, V55 to V58 and U41 to U46 added), 2 out of scope (V53, V54) and **3
  open** (V43, V48, V51). *Delta check (2026-12-19):* 111 rows: **109 decided** (V43, V48, V51 decided; U38 to U40
  added), 2 out of scope (V53, V54), **0 open**. *Record pass 7 (2026-12-19):* 116 rows: **113 decided** (U47, V59,
  V61 and V62 added), 2 out of scope (V53, V54), **1 open** (V60). *Record pass 8 (2026-12-19):* 120 rows: **117
  decided** (V60 decided; U48, V64 and V65 added), 2 out of scope (V53, V54), ~~**1 open** (V63).~~ *Record pass 9 (2026-12-19):* 121 rows: **119 decided** (V63 decided; U49 added), 2 out of scope (V53, V54), **0 open**.

## Scope

In scope, by phase (each phase's file list is in its section):

| Phase | Content | Decided rows whose test it first writes |
| :--- | :--- | :--- |
| LV0 | With 0046's CS0: re-ground every cited line; row Y1's read of 0046; whether 0050-REPORT's removal has landed (Y2); the state of the collector plumbing ([LR4](#lr4-ruled-the-collector-side-plumbing)) | 1 (Y1) |
| LV1 | Inside 0046's CS3, before CSSA's tag: the A.1, A.2 and A.4 DTOs under 0046's golden test; the producer's `cssa.logs.setLevel` handling; the collector-side plumbing in `fleet/cssa/collect` (LR4, ruled 2026-12-16; tests LP1 to LP5, [below](#lv1-plumbing-tests-lp1-to-lp5)) | ~~6 (V13, V14, V19, V33, Y3; U13)~~ *record pass 5:* 13 (V13, V14, V19, V33, Y3, LP1 to LP5; U13, U21, U22); ~~open row V52 stops its step 3~~ *record pass 6:* 17 (V52, U41, U44 and U46 added); *record pass 8:* 18 (V65 added); ~~open row V63 stops its step 3~~ *record pass 9:* 18 (V63's cells are V52's vectors; no row added), nothing stops its step 3 |
| LV2 | Inside 0046's CS5, after the S4 change and CS4: the dial function and table, the per-target lock, the audit, the relay, configured-change detection, the legacy restart, the reserved name; K3's gate extended | ~~36 (27 V and K rows; U1, U3, U4, U7, U9, U10, U11, U14, U15)~~ *record pass 5:* 54 (31 V and K rows, V41, V42, V47 and V49 added; U1, U3, U4, U7, U9, U10, U11, U14, U15, U17, U19, U20, U23 to U27, U29, U32 to U35, U37); ~~open rows V43 and V48 stop it~~; *record pass 6:* 61 (V55 to V58, U42, U43 and U45 added); *delta check:* 65 (V43, V48, U38 and U39 added); *record pass 7:* 69 (U47, V59, V61 and V62 added); ~~open row V60 stops its relay-reply step~~ *record pass 8:* 72 (V60, U48 and V64 added); ~~open row V63 stops its relay-reply step~~ *record pass 9:* 74 (V63 and U49 added) |
| LV3 | Inside 0046's CS5, after LV2: `analyze_system_logs`' `setLevel`, `update_config`'s level keys~~, the dashboard dial~~ (*amendment 2026-12-30, 0063 O17: the dial's view moves to 0063's redesign*) | ~~14 (V6 to V9, V11, V12, V36, Y2; U2, U5, U6, U8, U12, U16)~~ *record pass 5:* 23 (V6 to V9, V11, V12, V36, V44, V45, V46, V50, Y2; U2, U5, U6, U8, U12, U16, U18, U28, U30, U31, U36); ~~open row V51 stops it~~ *delta check:* 25 (V51 and U40 added); it waits for the `fleet/presentation` record (U40) |
| Every phase | K4, read over the execution record at each phase's exit | 1 |

~~The counts add to 58.~~ *Record pass 6:* the counts add to 103 (17 + 61 + 23 + 1 + 1). *Delta check:* they add to
109 (17 + 65 + 25 + 1 + 1). *Record pass 7:* they add to 113 (17 + 69 + 25 + 1 + 1). *Record pass 8:* they add to 117 (18 + 72 + 25 + 1 + 1). *Record pass 9:* they add to 119 (18 + 74 + 25 + 1 + 1). *Record pass 5:* the counts add to 92, the decided rows; V53 and V54 are out of scope and
mapped to no phase. A row split across phases (V14, V19 and V33, producer half in LV1 and collector half in LV2) is
counted where its test is first written; the map names every phase it touches. An owner-ruling row (U1 to U16) carries
no test of its own: the MADR names the rows that carry it, and it is mapped to the phase where the last of those is
first tested, as 0046's PLAN maps its Q rows. Row K4 is counted under "Every phase".

*Departures from the MADR's phase outline* (each changes when a row is tested, not what it decides):

- V14, V19 and V33 appear both in LV1 (V14 and V33 as "producer half"; V19 by name) and in LV2's range "V14–V35". Each
  is split: the producer's cases in `fleet/` in LV1, the collector's cases in the root module in LV2, under the same
  test name in each module.
- U13 is carried by V13 and V33, both first written in LV1, so it is mapped there; V33's collector half is LV2's.
- U2 is carried by 0046's row A15, whose test 0046's CS5 writes. It is mapped to LV3, which runs that test over the
  tool handlers LV3 changes; 0046's PLAN verifies A15 itself.
- *Record pass 5:* V15's reconnect case is split too (defect 3): the producer keeps its dial across a log-session
  reconnect in LV1, the collector's half in LV2. V41, V42 and V44 have tool cases written in LV3 under LV3's tests;
  each is counted where its own test is first written. V47's enum value lands in LV1 under S8; its emission test is
  LV2's. U17 is mapped to LV2 (V41's test), U18 to LV3 (V11's `update_config` wiring), U20 to LV2 (V30), U22 to LV1
  (A.4 under S8; 0046's S13 in CS1).

Out of scope:

- 0046's and 0044's own phases and rows, including 0046's P2 (its dial cases are written with LV1, under 0046's map),
  0046's A15 (verified by 0046's CS5; LV3 only re-runs its test), and 0046's L15 (the spawn variable
  `MCP_CSSA_LOG_LEVEL`, written by CS5; LV2 supplies the resolution rule it reads).
- The last cutover. Every rule the MADR states "until the last cutover" (the legacy `ORCHESTRATOR_LOG_LEVEL` of section
  1, the legacy restart of section 2 and row V27) stays in force through this PLAN; the deletion waits for the
  sub-server adoptions (0046 row Y10; MADR row Y1).
- ~~The MADR's "Follow-ups for the next review" (G20 to G30, the delta follow-ups and the confirmation follow-up): no row
  decides them, so no phase builds or tests them.~~ *Record pass 5 (defect 6):* each follow-up is now a MADR row
  (its "Follow-ups for the next review" lists which). The decided ones are mapped below; the open ones (V43, V48, V51,
  V52) stop their phase until ruled (*delta check, 2026-12-19:* all four are now decided); G20 and G24 are out of scope (V53, V54): the code meets no input from them, since
  G20 is a property of the `config` surface and G24 a surface not built.
- Any edit to a MADR or to 0044's or 0046's PLAN. A discovered need goes to the owner as a deviation (see
  [Stop rules](#stop-rules)); the disagreements this draft found are listed in
  [Follow-ups for review](#follow-ups-for-review).

## Grounding Reference

Drafted on 2026-12-16 against this repository's `main` at `96fd6ba` (five commits ahead of `origin/main`, tree
clean), which carries 0044's and 0046's PLANs (both `accepted`) and 0044's P0 pass 1. The MADR's lines were last
re-grounded at `f7aa23c` (record pass 2) and, for rows K3 and Y2, at `69f0985` (record pass 3). This PLAN re-reads no
cited line as a re-grounding; phase LV0 re-grounds every cited line at the head it starts from.

Facts this PLAN rests on, read at `96fd6ba`:

- `fleet/` holds `diagnostics`, `orchestrator`, `recall`, `stdio`, `doc.go`, `CHANGELOG.md`, `go.mod`, `go.sum`; no
  `cssa/`, no `hfsc/` and no `internal/`. No CSSA phase has run; 0046's CS0 has not run.
- `scripts/plants/` holds no `0047-*` case file; `scripts/plant.py` runs one plant per case from a JSON case file in a
  scratch copy and prints `CAUGHT` or `FAIL`.
- The `Makefile` has `check-records` (`:16`), `markdownlint` (`:19`), `test` (`:63`), `race` (`:67`), `lint` (`:79`)
  and `smoke-gate` (`:88`), and no pre-add target.
- The two tools this record changes: `AnalyzeSystemLogs` at `internal/handler/diagnostic_handlers.go:169` and
  `UpdateConfig` at `:254`; their declarations at `internal/handler/inventory.go:135` and `:251`;
  `generate_audit_report` at `:512` (row Y2's corrected citation). `OnConfigReloaded` starts at
  `internal/handler/handlers.go:147` and `OnMCPLogLevelChanged` at `:180`; `internal/config/watcher.go:250` calls the
  latter; `SelfName` is `internal/config/config.go:27`; `GetMCPLogLevel` starts at `:442`.
- The MADR's state table: 58 rows, 58 decided, 0 out of scope, 0 open, counted by a Python read of the table's ID and
  Outcome cells. *Record pass 5 (2026-12-18, at `a5da3f2`, the same read):* 98 rows, 92 decided, 2 out of scope, 4
  open.

## Prerequisites

| ID | Prerequisite | Needed before | State at drafting |
| :--- | :--- | :--- | :--- |
| LR1 | This PLAN approved, and the owner says `proceed` or `do phase LV0` | LV0 | ~~not yet~~ **met 2026-12-22** (owner selected "0047 LV0" to start now; see the execution record) |
| LR2 | 0046's PLAN accepted, and its CS0 run with LV0 | LV0 | PLAN accepted 2026-12-15; ~~CS0 not yet run~~ **met**: CS0 pass 1 ran 2026-12-20 (0046's PLAN, "Phase CS0, pass 1"; the cell was stale at drafting, noted 2026-12-22) |
| LR3 | 0046's CS1 and CS2 landed (`fleet/cssa/wire`, the log exporter, `collect`), and CS3 started after CS2 and 0044's P1 (0046 PR5, PR6) | LV1 | not yet. *Blocked, ruled 2026-12-22:* LV1 waits until 0046's CS2 lands and CS3 starts. **Met 2026-12-27:** CS2 committed through `95b94ad`, CS3 pass 1 built (0046's PLAN) |
| LR4 | The collector-side plumbing landed in LV1, inside CS3, before CSSA's tag (ruled 2026-12-16, "In LV1, inside CS3 (Recommended)"; see [LR4, ruled](#lr4-ruled-the-collector-side-plumbing)) | LV2 (landed); LV1's plumbing step builds it | ruled 2026-12-16; ~~not yet built~~ *2026-12-27:* built in LV1 pass 1, uncommitted |
| LR5 | The S4 change landed (0046 PR9: the runtime move, the root `require` and `replace => ./fleet`, 0044's P6, the go-sdk log handler's deletion), then 0046's CS4 | LV2 | not yet written |
| LR6 | 0046's CS5 step 2 done on CS5's tree: the primary-only collector, the fleet log file and its sink (0046 L14), the spawn environment with `MCP_CSSA_LOG_LEVEL` (0046 L15) | LV2 | not yet |
| LR7 | 0049's build landed, for Windows primary-bind tests (K3) | LV2's and LV3's Windows primary-bind runs; until then they skip, naming 0049 | 0049 PLAN `in-progress` |
| LR8 | LV2's exit met | LV3 | not yet |

### LR4, ruled: the collector-side plumbing

**Ruled 2026-12-16** (AskUserQuestion, relayed by the coordinator), option label exact: **"In LV1, inside CS3
(Recommended)"**. The plumbing below is built in 0047's LV1, inside 0046's CS3, before CSSA's tag, and ships in that
tag. The cost as ruled is a one-line amendment each to the MADR's row Y3 and to 0046's PLAN (CS3's file list and a
`collect` ownership row); both are written (2026-12-16). The text below is the question as drafted, kept; the options not
chosen stay as written, and the chosen one is marked.

The MADR places the relay and the dashboard dial on MagicTools' side (row Y3: "its MagicTools side, the dial function
and table, the per-target lock, the audit, the relay, configured-change detection, the two tools, the reserved name and
the dashboard dial, lands in 0046's phase CS5"; "this record cuts no tag"), and its fleet side is "the A.1, A.2 and A.4
DTOs in `fleet/cssa/wire` and the producer's `cssa.logs.setLevel` handling". MagicTools reaches CSSA sessions only
through `fleet/cssa/collect`, which 0046's CS2 builds, and the root module cannot import `fleet/internal/...` (0046
MADR section 2, "Public surface"). The MADR's sections 7, 9 and 4 therefore need, from `collect` or another public
fleet package:

1. dispatch of a control session's `cssa.control.setLevel` to a function the host supplies, which answers with
   `SetLevelResult` or a JSON-RPC error (section 4; 0046 A.9 step 6 already routes the method by role);
2. a request to one source's live log session, `cssa.logs.setLevel`, with the 5 s relay reply deadline, closing that
   session at expiry (section 9, row V34);
3. a hook at every log-session open that runs before any other request on that session (section 9, rows V30, V32);
4. per managed server, whether its current and last instance opened a CSSA session (section 1, "Cut over"; row V32),
   if 0046's per-source status does not already expose it;
5. a public client that opens a control session with the control credential and calls `cssa.control.setLevel`, for
   the dashboard process (section 4).

No 0046 row or CS phase lists these, and row Y3 did not list them in 0047's fleet side. This PLAN did not pick; the
owner did, on 2026-12-16 (above). The options, recommended first:

1. **Chosen (ruled 2026-12-16).** *Recommended:* build them in LV1, inside CS3, before CSSA's tag, as part of 0047's fleet side, tested in `fleet/`
   with a fake host function. Cost: a one-line amendment of the MADR's row Y3 (the fleet side's list) and of 0046's
   PLAN (CS3's file list gains `fleet/cssa/collect/**` for LV1, and its ownership table a `fleet/cssa/collect/**` row
   with CS2 and LV1); everything still ships in CSSA's one tag.
2. Build them in 0046's CS2 as part of `collect`. Cost: an amendment of 0046's PLAN (CS2's steps) and of 0046's MADR
   (rows for the plumbing, which no 0046 row owns today); CS2's tests carry 0047's deadline and ordering semantics
   before LV1 exists.
3. Build them in LV2, inside CS5, after CSSA's tag. Cost: contradicts row Y3 ("this record cuts no tag"), so it needs a
   MADR amendment and a later fleet tag carrying them; until that tag, MagicTools builds against untagged fleet code
   through the S4 change's `replace`.

Nothing remains open. The plumbing is LV1's step 5, with its tests below; LV2's entry needs it landed.

#### LV1 plumbing tests, LP1 to LP5

~~The five items are not MADR state-table rows (the MADR's table stays at 58 rows, all decided); they are LV1's tests for
the plumbing,~~ *Record pass 5 (defect 1):* the five items are the MADR's rows LP1 to LP5, each with its decided outcome
there; these are their tests, each written red first, then green, then seen to fail on its plant in a scratch copy, as the
[Rows-to-tests map](#rows-to-tests-map) rules. They run in `fleet/` against a fake host function and the fake clock
(`cssatest`, 0046 CS3 step 5). The test names are LV1's to refine when it writes them red; the cases and plants are fixed
here and in the MADR's rows. Each serves the rows named, whose own tests (V1, V24, V29 to V32, V34) are LV2's, over
MagicTools' side.

| Item | LV | Test (fleet, red first) | Plant (scratch copy; the test must FAIL) |
| :--- | :--- | :--- | :--- |
| LP1 (item 1: `cssa.control.setLevel` dispatch) | LV1 | `TestControlSetLevelDispatch`: a control session's call reaches the host-supplied function with the decoded params and returns its `SetLevelResult`; the function returning an error becomes a JSON-RPC error with that code; a log-role session's call is refused by role before the function runs (0046 A.9 step 6); *record pass 5 (U21):* with no host function supplied, a JSON-RPC error 3010 and nothing audited | the function's error returned as a success with an empty result; or the role check removed so the function runs; *record pass 5:* the no-function call answered method-not-found |
| LP2 (item 2: the per-session `cssa.logs.setLevel` request) | LV1 | `TestLogSessionRelayDeadline`: a reply before 5 s on the fake clock is returned; no reply at 5 s fails the relay and closes that log session; the session is closed once only (V34, V24) | the session left open at expiry; or the deadline read as 50 s |
| LP3 (item 3: the hook at log-session open) | LV1 | `TestLogSessionOpenHookRunsFirst`: the hook runs before any other request on that session, a request sent at the same instant included; ~~a hook that fails leaves the session as the caller decides, never silently skipped~~ *record pass 5 (U20, row LP3):* whatever the hook returns, `collect` keeps the session open and serves the next requests; the host's hook handles its own failure (V30, V32) | the hook run after the first request; ~~or its error dropped~~ *record pass 5:* or the session closed on the hook's error |
| LP4 (item 4: per-server cut-over state) | LV1 | `TestCutoverState`: after a server's instance opens a CSSA session the state reports it; a new instance that has opened none reports none; if 0046's per-source status already exposes this, the test reads that status and LV1 adds no state (step 1 records which) (V32); *record pass 5 (defect 2, row LP4):* the current and the last instance's bits are asserted apart: an instance opens a session (both set); a new instance with none (current none, last set); that instance ends with no session (current none, last kept); an in-process collector restart (both kept, U37) | ~~the state kept after the instance ends with no new session~~ *record pass 5:* the last-instance bit dropped when the instance ends, so U16 would report `not_cut_over`; the current state reported from the last instance's bit |
| LP5 (item 5: the public control-session client) | LV1 | `TestControlClientSetLevel`: a client holding the control credential opens a control session and its `SetLevel` call reaches LP1's function; a client holding a log-role credential is refused | the client accepting a log-role credential |

## Cross-record order

The owner's interleaving of 2026-12-15 governs, as 0046's PLAN records it ("Cross-record order"). This PLAN's phases
sit inside 0046's:

| Step | 0046's PLAN | This PLAN, inside or beside it | Beside it, under its own PLAN |
| :--- | :--- | :--- | :--- |
| 1 | CS0 | LV0, with CS0 | 0044 P0 (pass 1 done 2026-12-15) |
| 2 | CS1 | — | 0044 PS and P1 to P4 |
| 3 | CS2, after 0044's PS | — | 0044 P1 to P4 |
| 4 | CS3, after CS2 and 0044's P1; then CSSA's tag | LV1 inside CS3, before the tag (0046 PR8); 0046's P2 dial cases written with it | 0044 Gate R, P5 and its tag, in either order against CS3 |
| 5 | — | — | The S4 change (0044 P6 inside it) |
| 6 | CS4, with or after P6, after the S4 change | — | — |
| 7 | CS5, after CS4 | LV2, then LV3, inside CS5, after CS5's step 2 (LR6) | — |
| 8 | CS6 | — | 0044 P8 |

Where the MADR's outline places LV2 "beside its P7", that yields: 0044's P7 is dropped (0044 rows G2 and G6), and
nothing of 0044 sits beside LV2 (MADR record pass 4 annotation).

### Shared-file ownership

Files that more than one phase, here or in 0044's or 0046's PLANs, writes. This table is 0046's PLAN table, file by
file and writer by writer; this PLAN's phases appear only where 0046's table names them. The writers column is the
order in which the phases land. **Rule (as 0044's and 0046's PLANs): the phase that lands later rebases onto the
earlier one's commit and re-tidies** (`go mod tidy` in `fleet/` for the module files; the file's own tests and the
Python harness for the scripts); it never reverts or rewrites the earlier phase's lines without a deviation entry.

| File | Writers, in landing order | Note |
| :--- | :--- | :--- |
| `fleet/go.mod`, `fleet/go.sum` | 0044's PS, P1, P2, P4, P5; 0046's CS1 and CS2 between or beside them | No LV phase writes them: 0047 adds no requirement (0046 Y2) |
| `fleet/cssa/collect/**` | 0046's CS2, then 0047's LV1 inside CS3 | LV1's step 5 adds the plumbing (LR4, ruled 2026-12-16) on CS2's tree, before CSSA's tag; no other LV phase writes it. 0046's PLAN carries the same row |
| `fleet/CHANGELOG.md` | 0044's P5 and 0046's CS3, in whichever order the tags are cut | 0046's CS3 step 9 writes 0047's fleet-side entry; LV1 does not write the file. *Record pass 5 (defect 8):* that entry names the plumbing's public `collect` API (the control dispatch, the log-session `setLevel` request, the open hook, the cut-over state, the control-session client), the A.4 `shutdown` value and the profile's `pattern`, and 0046's Y6 read checks the `collect` API (0046's record pass 8) |
| `scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py` | 0044's P5 and 0046's CS3 | Row Y3's `consumer-tagged` run is CS3's tag step; LV1 does not write the files |
| `scripts/fleet_boundary_check.py`, `scripts/fleet_boundary_check_test.py` | 0044's P5 and 0046's CS3, and the S4 change | No LV phase writes them |
| `cmd/mcp-server-magictools/dashboard_views_ext.go`, `cmd/mcp-server-magictools/dashboard_views_mid.go` | 0025's Phase 6, then P6, CS4, ~~0047's LV3 inside CS5 (the level dial)~~ | ~~LV3 rebases onto CS4's tree, without HFSC cards and on the read API~~ *Amendment 2026-12-30 (0063 O17):* no LV phase writes them; the dial's view is 0063's redesign's |
| `internal/client/lifecycle.go` | P6, CS4, CS5, *delta check:* 0047's LV2 inside CS5 | ~~No LV phase writes it.~~ V21's spawn case is asserted through CS5's spawn environment builder; ~~an edit LV2 would need there stops the phase~~ *delta check, 2026-12-19 (MADR row V43, U38):* LV2 changes the legacy spawn's level read (`:776`, `GetMCPLogLevel` today) to the snapshot's file value, on CS5's tree, and nothing else in the file; any other edit LV2 would need there still stops the phase. 0046's table does not list LV2 for this file: a follow-up for the owner, as item 1 of [Follow-ups for review](#follow-ups-for-review) |
| `cmd/mcp-server-magictools/main.go` | P6 (the boot reorder), CS4, CS5, 0047's LV2 ~~and LV3~~ inside CS5 | LV2: MagicTools' own start-up level through the resolver (section 1), the dial function wired into CS5's collector; ~~LV3: the dashboard dial's wiring~~ *(amendment 2026-12-30, 0063 O17: the dial's wiring moves with its view to 0063's redesign)*. ~~Both keep~~ LV2 keeps the reorder (`TestPrimaryBoundBeforeFirstSpawn`) |
| `internal/testsafety/live_service_isolation_test.go` | P6, CS4, CS5, 0047's LV2 | LV2 extends the scan's lists to its tests; it removes no variable, function or helper. LV3's tests fall under CS5's rule (MADR K3) and LV3 does not write the file |
| `internal/handler/proxy_postprocess_helpers.go` | P6, CS5 | No LV phase writes it |
| `internal/handler/proxy_pipeline_helpers.go` | P6, CS5 | No LV phase writes it |
| `internal/handler/proxy_handlers.go`, `internal/handler/proxy_service.go` | P6, CS4, CS5 | No LV phase writes them |
| `internal/client/snapshot_helpers.go` | 0025's Phases 6 to 8, P6, CS4 | No LV phase writes it |
| `internal/telemetry/*` | 0025's Phases 6 to 8, P6, CS4, CS5 | No LV phase writes them |
| `internal/logging/*` | P6, CS4, CS5 | No LV phase writes them; `ParseLogLevel` keeps its other callers, and MagicTools' own level resolves through LV2's resolver instead (section 1) |
| `internal/handler/diagnostic_handlers.go` | The S4 change, CS4, CS5, 0047's LV3 inside CS5 (`UpdateConfig`, `:254` at `96fd6ba`, and `setLevel` in `AnalyzeSystemLogs`, `:169`) | LV3 rebases onto CS5's tree, where CS5 has added `get_internal_logs`' `source` filter and the fleet-view tail (0046 L7, L20) |

### Files shared outside 0046's table

Found while drafting; not in 0046's or 0044's ownership table. Each is listed here so a phase that writes it knows the
earlier writer, and each is a follow-up for the owner ([Follow-ups for review](#follow-ups-for-review), item 1). The
rebase rule above applies.

| File | Earlier writers | This PLAN's writer |
| :--- | :--- | :--- |
| `internal/config/config.go`, `internal/config/watcher.go` | 0044's P6 (its file list names `internal/config/*`) | LV2: the reserved name (V5), the resolution rule (V21), one read per reload and the transient-empty filter replaced (V26), the legacy trigger (V27); *record pass 5:* the stable re-read (V26), the file snapshot beside the mutated level fields and `SaveConfiguration` writing from it (V42) |
| `internal/handler/inventory.go` and its tests (`register_inventory_lock_test.go`, `inventory_titles_test.go`, `inventory_annotations_test.go` as P6 names them) | 0044's P6 ("the inventory files"; its I5 tests) | LV3: `setLevel`'s input, `server_id`'s description, the annotations of `analyze_system_logs`, `update_config`'s description (section 5, A.3); *record pass 5:* the annotation values (V45) and the inventory as the generator's output (V46), the generator's own files placed when V51 is ruled; *delta check (V51, U40):* the generator and its own tests live in `fleet/presentation` under its own record, not in this PLAN's files; LV3 writes the root-module driver that hands the tools' Go input types to it, the `go generate` directive, the committed inventory it produces and `TestInventoryMatchesGenerated` |
| `fleet/cssa/wire/**` (the A.1, A.2 and A.4 DTOs, the golden data, the schema bundle and hash) | 0046's CS1 and CS2 | LV1, inside CS3 |
| `fleet/cssa/internal/export/**` (the log exporter's method dispatch) and the package holding the admission floor | 0046's CS1 and CS2 | LV1, inside CS3 |
| ~~*Record pass 5:* the file of `fleet/cssa` holding the restricted profile's validator and `Field` (0046 S13, A.7)~~ | ~~0046's CS1~~ | ~~LV1, inside CS3, only if CS1 exited before the owner re-approved 0046's record pass 8 (U22); otherwise CS1 builds `pattern` and LV1 does not write the file~~ *Record pass 6:* struck. 0046's record pass 9 replaces the profile with the catalog dialect in `fleet/cssa/internal/schema`, which CS1 builds whole, `pattern` included; LV1 writes none of it, and a dialect change LV1 needs stops the phase |
| *Record pass 6:* `fleet/cssa/wire/schema/1/events/cssa.control.audit.json` (A.4's document) and the Go payload type beside the other A.4 DTOs | 0046's CS1 (the directory and A.8's documents) | LV1, inside CS3 |
| *Record pass 6:* `scripts/check_catalog_schemas.py` and its test (0046 S8's read of Appendix A's tables against the committed documents) | 0046's CS1 | LV1 extends its case list to 0047's A.4 member and facet tables; it changes no other case |

## Every-phase rules

### Hosts and heavy runs

Every phase that runs tests runs them on three hosts, never WSL:

| Host | How | Used for |
| :--- | :--- | :--- |
| This macOS machine | `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` for a heavy run; light runs direct | darwin/arm64 tests, `make lint` under three GOOS |
| The Linux machine | `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need linux --no-wsl -- <command>`; add `--race` for a race run | linux/amd64 tests and every `-race` run |
| The Windows laptop, native | `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need windows -- <command>` | windows/amd64 tests, every `_windows.go` file |

- Heavy runs are full-module `go test ./...`, `make test`, `make race`, any `-race`, any fuzz run, `make lint` and
  0045's smoke gate (see [The live service (K3)](#the-live-service-k3)). They go through `run-heavy` or `run-on-host`,
  one per host at a time; the coordinator checks `run-heavy --status` before each and never places two of this PLAN's
  heavy runs, or one of this PLAN's beside 0044's, 0045's or 0046's, on one host at once. LV1 runs inside CS3 and LV2
  and LV3 inside CS5, so their heavy runs queue behind that phase's, never beside them.
- Light runs need no slot: a single-package `go test`, `go list`, `go vet` on one module, `gofmt -l`, the Python checks
  and their tests, the record checks.
- Fleet commands run with `GOWORK=off`; checks add `GOFLAGS=-mod=readonly`. No LV phase writes `fleet/go.mod` or
  `fleet/go.sum`.
- **K4.** Each phase that adds a `_windows.go` file passes natively on the Windows laptop before its push. Every
  `run-on-host` line in the execution record names `--need`, and none names `--distro`. Native runs happen in each
  phase; nothing of this PLAN waits for 0046's CS6 or 0044's P8.
- The fleet test lines (LV1), by host, as 0046's PLAN gives them:
  - macOS: `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...`
  - Linux: `run-on-host --need linux --no-wsl -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...`
  - Windows: `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...`
  - Race (Linux): `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./...`
- The root and fleet lines (LV2, LV3), as 0046's CS4 and CS5 give them: macOS `run-heavy -- make test`; Linux
  `run-on-host --need linux --no-wsl -- make test`; Windows `run-on-host --need windows -- env GOWORK=off go test
  -tags magictoolstestseam ./...` and the Windows fleet line; race `run-on-host --need linux --no-wsl --race -- make
  race`; `make lint` under three GOOS on this macOS machine.
- **New goroutine or timer tests** run with `-race -count=50` and `GOMAXPROCS=2` on the Linux machine and this macOS
  machine before the phase's commit, one heavy run per host:
  - Linux: `run-on-host --need linux --no-wsl --race -- env GOWORK=off GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -run '<regex>' <pkgs>`
  - macOS: `run-heavy -- env GOWORK=off GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -run '<regex>' <pkgs>`

  They are, at least: LV1's `TestProducerSetLevel`, `TestDialLifecycle` and `TestPressureOutranksDial` (the producer's
  TTL timer); LV2's `TestDialLifecycle`, `TestDialTableSurvivesCollectorRestart`, `TestDialWaitsForDurableAudit`,
  `TestRelayFailureAudited`, `TestDialSerialisedPerTarget`, `TestConfiguredChangeRetriedUntilAudited`,
  `TestFleetWideDialReachesLateServers`, `TestDialDeadlines` and `TestLateAuditAbandoned`; ~~LV3's dashboard dial test if
  it starts a goroutine~~ *(amendment 2026-12-30, 0063 O17: the dial's view and its test move to 0063's redesign)*. *Record pass 5 (defect 4):* also LV1's `TestControlSetLevelDispatch`,
  `TestLogSessionRelayDeadline`, `TestLogSessionOpenHookRunsFirst`, `TestCutoverState` and `TestControlClientSetLevel`
  (LP1 to LP5: session goroutines, the 5 s timer, the open hook's ordering); LV2's `TestUpdateConfigMutationExpiresWithDial`,
  `TestShutdownAudit`, `TestDialTargetsInParallel`, `TestSecondaryInstanceLocalDial` and `TestConfiguredChangeDetection`
  (the 500 ms settle). *Delta check, 2026-12-19:* also LV2's `TestLegacySpawnReadsFileLevel` (the dial's expiry) and
  `TestShutdownAudit`'s batch cases (the 2 s wait). No wall-clock deadline decides a test: the TTL, the 2 s and 5 s deadlines, the ~~7 s~~ 9 s (*record
  pass 5, U27*) lock wait, the 500 ms settle and the U11 retry run on the fake clock (0046's `Options.Clock` and `cssatest`'s fake clock, built in CS3).

### The live service (K3)

- No built binary of this module runs on any host, except inside 0045's smoke gate when `CLAUDE.md` requires the gate
  before a push. Never `make build`, `make run`, `make install`, `make version`, `go run` or `serve`.
- No agent, test or script of this PLAN starts, stops, signals or reconfigures the live MagicTools service. The one
  exception is 0045's smoke gate, which itself stops the service through the installed binary's `service stop`, runs
  the smokes in a scratch home, and restores it through `service start` with a restorer armed before the stop
  (`Makefile:88`; `CLAUDE.md:30-40`). Only the gate and the owner stop or start the service.
- Calling the running service's MCP tools is not part of any phase. No phase calls `update_config`,
  `analyze_system_logs` with `setLevel`, `reload_servers`, `wake_servers`, `sync_servers` or `execute_pipeline` on the
  live service, and no phase opens a control session to it.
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
- **Row K3.** Every LV2 test that reaches one of the seven functions `ipc.ListenPrimary`, `ipc.AuthFilePath`,
  `config.DefaultCacheDir`, `hfsc.DefaultRoot`, `config.DefaultConfigDir`, `config.DefaultDataPath` and
  `config.DiscoverIDEConfig`, or CSSA's default root (`cssa.New` with an empty `Options.Root`), directly or through
  one of 0044 K3's nine helpers, `ipc.SocketPath`, `ipc.PipePath`, `ipc.DialPrimary`, `ipc.WriteAuthFileAtomic`,
  `ipc.ReadAuthFile`, `ipc.DialTCPFallback`, `config.DefaultLogPath`, `config.ResolvePaths` and `config.New`, first
  sets fourteen variables on every OS, to `t.TempDir()` values with `t.Setenv`: `TMPDIR`, `HOME`, `USERPROFILE`,
  `XDG_CACHE_HOME`, `XDG_CONFIG_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `APPDATA`, `TMP` and `TEMP`; 0049's
  `MCP_MAGIC_TOOLS_PIPE_NAME`; and `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_DB_PATH` and `MCP_MAGIC_TOOLS_CONFIG`
  (a file path under a `t.TempDir()` directory). The collector's dial function, audit and relay tests reach these
  through 0046's collector. LV3's tests fall under CS5's rule (MADR K3), which is the same rule.
- **Explicit empty override** (owner ruling 2026-12-15 on 0044's follow-up P4-2). The gate accepts
  `MCP_MAGIC_TOOLS_CONFIG`, `MCP_MAGIC_TOOLS_CONFIG_DIR` or `MCP_MAGIC_TOOLS_DB_PATH` set to `""` only when every one
  of the ten OS variables above is set to a `t.TempDir()` value in the same test.
- The fleet log file and the configuration file a test writes are its own, under `t.TempDir()`. A configured-change
  test (V16, V25 to V27, V30, V31) writes a scratch config file and drives the watcher in process; it never reads or
  writes the live configuration.
- LV1's fleet tests follow 0046's rule from CS1: a `fleet/cssa` test passes an explicit `Options.Root` under
  `t.TempDir()`, and runs producers and collectors in process, over `net.Pipe`, or over sockets and pipes under
  `t.TempDir()` and a test-only pipe name.
- Windows primary-bind tests skip, naming 0049, until 0049's build has landed (LR7). A skip names the missing
  precondition; the execution record shows each native test as run or as skipped with that name.
- No test of this PLAN starts a process other than its own child; one that needs a child starts only its own and
  joins 0010's inventory. The legacy restart (V27) is tested against fake managed servers, never real children.

### Repository rules

- **Pre-add.** This repository defines no pre-add wrapper (`CLAUDE.md`, "Pre-add checks"; the `Makefile` has no such
  target). The global fallback applies before staging: `gofmt -l` on the staged Go files (empty), and `golangci-lint`
  with `.golangci.yml` over the packages of the staged files under GOOS linux, darwin and windows. On this host that is
  `run-heavy -- env GOOS=<os> CGO_ENABLED=0 make lint`, once per GOOS, one at a time; `make lint` runs the root and the
  fleet module. Each prints `0 issues.` for both modules. A file that fails is not staged.
- **Records.** Before every commit: `make check-records` and `make markdownlint`, each exit 0.
- **Python.** No phase is expected to add a script (*record pass 6:* LV1 extends 0046's `scripts/check_catalog_schemas.py`
  with A.4's cases and adds none). A script change, or a plant case runner change, is Python 3
  standard library, `subprocess` with argument lists, a harness that prints `FAIL <case>` and goes on. Script tests run
  under `python3` and under `/usr/bin/python3` (3.9), so script code stays 3.9-compatible (`from __future__ import
  annotations`, no `match`, no 3.10+ syntax). A read run once in a phase (Y1's, K4's) is a scratch script outside the
  tree, its source and output quoted in the execution entry.
- **No shell scripting.** Shell runs one command at a time, at most with one pipe; logic is Python.
- **Fleet boundary.** `python3 scripts/fleet_boundary_check.py` exits 0 at LV1's end and at LV2's and LV3's, all its
  cases. No new CI job, step or setup-go step.
- **Requirements.** No phase adds a module to either `go.mod`. Any new requirement stops the phase.
- **No new build tag** under `fleet/`. Platform by file suffix or a GOOS `//go:build` line.
- **No identifiers** in committed text: no hostname, account name or real-machine path. The hosts are "this macOS
  machine", "the Linux machine" and "the Windows laptop".
- **Plants** run only in a scratch copy, through `python3 scripts/plant.py scripts/plants/0047-<phase>.json`, one case
  per plant in the map. The source tree is never written by a plant.

### Commits, pushes and tags

- Agents stage by path and never commit, push or tag. The owner commits at the end of each phase, with
  `git commit --no-edit`; the global `prepare-commit-msg` hook writes the message.
- Local first: a phase's checks pass on all three hosts before any push. The owner pushes; CI is never used to test.
- Before a push of any non-`.md` file, `CLAUDE.md`'s smoke-gate rule is followed as it reads at that push.
- This PLAN cuts no tag (row Y3). LV1's work ships in CSSA's tag, which 0046's CS3 tag step cuts after LV1's commit.
- *Record pass 5 (U36, V50).* LV2's and LV3's commits reach `main` in one push: LV2's commit is not pushed until LV3's
  is committed on top of it. Before that push, a Python read of the outgoing range checks that it holds LV3's commit
  whenever it holds LV2's; the read's source and output go in LV3's execution entry, with its plant (a scratch range
  holding LV2's commit alone fails the read).
- Before asking the owner to push, the global pre-push disclosure guard is run over the outgoing commits, fed its ref
  line from a Python file.

### Delegation

- Each phase, and each pass of a phase, is a fresh agent with a self-contained brief naming its rows, files, tests,
  plants, hosts and stop rule. A resumed agent is used only for a short follow-up on what it just handed back.
- Priced per call: LV0 `worker-standard`; LV1 and LV2 `worker-strong` (the producer's floors and TTL, the dial
  function's ordering, lock, audit and relay invariants); LV3 `worker-standard` (the tool contracts~~ and the dashboard
  view~~, from a decided specification; *amendment 2026-12-30, 0063 O17*); plant runs and gate runners `worker-light`.
- A `code-reviewer` agent reviews each phase's staged diff before the owner's commit, from the diff, not from the
  implementer's summary. A blocker returns the phase to a new pass.
- Results are the coordinator's input, not the answer: the coordinator reads each phase's evidence before writing the
  execution entry.

### Stop rules

- A check that fails twice on the same step, an unexpected tree state, or a finding outside the phase's rows stops the
  phase. The agent reports the evidence (file, line, exact failure, pre-existing or not); the coordinator puts
  resolutions to the owner, recommended first, with costs. Workarounds (a loosened assertion, a skipped test, a
  narrowed host list, a widened timeout) are never offered.
- **A third build pass on one phase is a deviation: stop and prompt.**
- A chosen resolution is recorded as a dated deviation entry in the execution record, and as a MADR amendment when it
  changes a decision or an asserted fact, before work continues.
- A cited line that moved is annotated in the execution record; one whose meaning changed stops the phase.
- A change LV1 needs in 0044's `fleet/internal/{ipc,frame,handshake}`, or in a 0046 package beyond the files listed in
  [Files shared outside 0046's table](#files-shared-outside-0046s-table), stops the phase; the need goes to the owner
  against both records.
- An LV2 or LV3 edit to a file whose writers do not include that phase (for example ~~`internal/client/lifecycle.go`
  or~~ `internal/logging/*`; *delta check:* `internal/client/lifecycle.go` beyond LV2's one spawn-level read, V43)
  stops the phase.
- LV1's plumbing step not landed when CS3 reaches its tag step stops CS3's tag step (LR4, 0046 PR8); LV2 does not start
  without it.
- *Record pass 5.* An open MADR row stops the step that meets it until the owner rules it and the MADR records the
  ruling: ~~V52 stops LV1's step 3 (A.4's schema), and so CSSA's tag;~~ (*record pass 6:* V52 is decided) ~~V43 and V48
  stop LV2's steps 3 and 4; V51 stops LV3's generator step.~~ (*delta check, 2026-12-19:* V43, V48 and V51 are
  decided, U38 to U40; no open row remains.) No phase starts while the MADR is `proposed`. (~~*Record pass 7,
  2026-12-19:* V60 is open; it stops LV2's relay-reply handling, and LV1's LP2 step if its option (a) is ruled.~~
  *Record pass 8, 2026-12-19:* V60 is decided, U48. ~~V63 is open: it stops LV1's step 3, whose committed A.4 document
  carries V63's `refusedCode` cell in the two malformed variants, and so CSSA's tag; and it stops LV2's relay-reply
  handling, whose malformed outcome returns V63's code.~~ *Record pass 9, 2026-12-19:* V63 is decided, U49 (3010); it
  stops no step, and no open row remains.)
- *Delta check, 2026-12-19 (MADR V51, U40).* LV3 does not start until the `fleet/presentation` record is accepted and
  its standard-library generator has landed in `fleet/`; because LV2 and LV3 reach `main` in one push (V50), LV2's
  push waits with it. LV2 may be built and committed before then.
- *Record pass 5.* 0046's record pass 8 (S13's `pattern`, S22) not re-approved by the owner stops LV1's step 3, because
  A.4 uses `pattern`. *Record pass 6:* so does 0046's record pass 9 (the catalog dialect, jsonschema-go, S23, S24) not
  re-approved, or CS1's dialect not landed when LV1 reaches step 3.
- *Record pass 6.* A variant LV1 or LV2 finds the MADR's A.4 tables do not cover, or a scenario that yields no valid
  event, stops the phase: it is a MADR defect, never fixed by widening a variant in the code.

## Rows-to-tests map

One line per state-table row, grouped by the phase that first writes its test. Every test is written first, seen to
fail against the tree as it is (red), then made to pass, and then seen to fail on its plant in a scratch copy
(CAUGHT). Where the MADR's row names a plant, that plant is used; otherwise the plant is the negation of the row's
outcome, as the MADR's state-table preamble says. "Verified by" names the record whose change runs the check. Owner
rulings follow the phase rows; no row is out of scope. *Record pass 5:* rows V5, V13, V14, V20, V23, V24, V26, V28,
V30, V31, V32 and V34 gain the cases and plants their MADR test cells name, run in the same test and phase as below;
V53 and V54 are out of scope and unmapped; the open rows V43, V48, V51 and V52 are unmapped until ruled. *Delta check,
2026-12-19:* all four are ruled and mapped (V52 in record pass 6; V43, V48, V51 and U38 to U40 here).

| Row | Phase | Test (red first) | Plant (scratch copy; the test must FAIL) |
| :--- | :--- | :--- | :--- |
| Y1 | LV0 | A scratch Python read of 0046's MADR headings and state table: every section, appendix entry and row ID row Y1 lists exists, failing with the missing name; `python3 scripts/check_records.py --check-all` (every relative link resolves) | a scratch copy of 0046's MADR with row A15 renamed makes the read fail naming A15 (the MADR's plant) |
| V13 | LV1 | `TestProducerSetLevel` (fleet): `{minSeverity, ttlSeconds}` with 60 and 3600; `ttlSeconds` 59 and 3601; `{minSeverity}` alone with a dial in force; `{restore: true}` with a dial and with none; `{restore: true, minSeverity}`; every reply's three members | `{restore: true, minSeverity}` accepted; `ttlSeconds` 30 accepted; `{minSeverity}` alone cancels the dial in force; the reply omits `configuredSeverity` |
| V14 | LV1 (producer half); LV2 (collector half) | `TestDialLifecycle`: (LV1, fleet) a wall-clock step on the fake clock during a dial leaves the monotonic TTL unaffected; expiry with the collector gone reverts on its own; (LV2, root) the collector audits `expired` with the ended dial's surface when its estimate passes, and when the dialed instance exits | (LV1) the TTL measured on the wall clock, so a step ends the dial early; the revert run only on a collector message; (LV2) no `expired` audit on the instance's exit; `expired` audited with `surface: config` |
| V19 | LV1 (producer half); LV2 (collector half) | `TestDialNeverChangesRedaction`: (LV1) a `DEBUG` dial on a producer whose records carry a planted secret per pattern; (LV2) the same at the collector's ingress re-redaction | a dial that switches the redaction policy off at `DEBUG`, on the producer (LV1) and at ingress (LV2) |
| V33 | LV1 (producer half); LV2 (collector half) | `TestPressureOutranksDial`: (LV1) the producer's admission floor is the quieter of the dial floor and the pressure floor, the dial stays with its TTL running, recovery returns to the dial floor or, after the dial ended, the configured floor, the reply carries both floors; (LV2) the dial's result carries `minSeverity` the dial floor and `admissionFloor` the floor in force, and the audit's `toSeverity` is the dial floor | (LV1) the dial floor wins under pressure; recovery leaves the pressure floor in place; (LV2) the audit's `toSeverity` set to the pressure floor |
| Y3 | LV1 (tag evidence at 0046's CS3 tag step) | 0046's `TestSchemasMatchAppendixA` (S8) over the A.1, A.2 and A.4 DTOs, and `TestProducerSetLevel` (V13), both in `fleet/` at 0046's tag; `fleet_consumer_smoke.py` case `consumer-tagged` at that tag | an A.2 member renamed in a scratch copy fails S8 (the MADR's plant) |
| LP1 | LV1 | `TestControlSetLevelDispatch` (fleet), the cases of [LP1 to LP5](#lv1-plumbing-tests-lp1-to-lp5), the no-function case (U21) included | that table's plants |
| LP2 | LV1 | `TestLogSessionRelayDeadline` (fleet, fake clock) | that table's plants |
| LP3 | LV1 | `TestLogSessionOpenHookRunsFirst` (fleet) | that table's plants |
| LP4 | LV1 | `TestCutoverState` (fleet), current and last asserted apart | that table's plants |
| LP5 | LV1 | `TestControlClientSetLevel` (fleet) | that table's plant |
| V52 | LV1 (*record pass 6*) | `TestControlAuditSchemaVectors` (fleet): the committed A.4 document passes 0046's `ParseSchema` (dialect and S23); for every live combination of variants a minimal valid instance, and one plant per required member removed, forbidden member added, narrowed bound and `pattern` broken by one, tag value outside its variant, and undeclared member, each through jsonschema-go, every failure printed `FAIL <case>` and the run going on; `scripts/check_catalog_schemas.py` over the MADR's A.4 member and facet tables; the Go payload type's JSON members equal the document's properties | the MADR's plants: `toSeverity` made optional in variant `refused`; `targetState` dropped from variant `deferred`'s `required`; the `auditId` pattern written unanchored, ~~so a 33-hex value passes~~ *(delta check, 2026-12-19: caught by `ParseSchema`'s anchoring rule, not by a vector: with `maxLength` 32 no value tells the two patterns apart; MADR V52)*; a cell of the MADR's effect table flipped from ✗ to O; *record pass 7 (U47):* its `producer_refused` vectors over the four `replyKind` variants; the MADR's plants: `toSeverity` made `true` in `producer-refused-error`; `configuredSeverity` dropped from `producer-refused-floors`' `required`; `configuredSeverity` made `true` in `producer-refused-at-open-error`; `refusedCode` widened in `producer-refused-floors`; a facet one tag over 0046's cap; *record pass 8 (U48):* its malformed vectors over the two `malformed` variants (a malformed event with a floor, without `priorAuditId` on `dashboard`, with a `replyKind` outside the enum); the MADR's plants: `toSeverity` made `true` in `producer-refused-malformed`; `configuredSeverity` made `true` in `producer-refused-at-open-malformed`; `priorAuditId` dropped from `producer-refused-malformed`'s `required`; under V63's options (a) and (b), `refusedCode` dropped from it |
| V65 | LV1 (*record pass 8*); verified in part by 0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md (S18) | V52's `TestControlAuditSchemaVectors`, its out-of-enum `replyKind` case; 0046's S18 test, unchanged | the MADR's plant: a scratch document whose root enum and variant `producer-refused-malformed` both admit a fourth `replyKind` value accepts that case |
| V1 | LV2 | `TestDashboardDialRaises`: from a control session, a dial at the configured level, louder, and `TRACE`, with `ttlSeconds` 60 and 3600 | the relay sent before the audit is written; `TRACE` refused from the dashboard; the result without `auditId` or `admissionFloor` |
| V2 | LV2 | `TestDashboardDialNeverQuieter`, `TestDialTTLRange` | a dashboard dial of `WARN` over a configured `INFO` applied; `ttlSeconds` absent defaulted to 900 for the dashboard; 59 accepted |
| V3 | LV2 | `TestDashboardRestore`: with an agent dial, a dashboard dial and no dial in force | the restore relayed as `{minSeverity}` instead of `{restore: true}`; audited `cause: dial`; a restore with no dial refused |
| V4 | LV2 | `TestDialTargets`: `*`; an unknown name; a managed server with no running instance, running and not cut over, cut over with no live log session; `magictools` | `*` treated as every target; an unknown name refused with 3005; a `not_cut_over` target relayed; the `*` audit carrying `fromSeverity`; a `magictools` dial relayed over a session instead of applied in process |
| V5 | LV2 | `TestMagictoolsNameReserved`: a registry with a managed server named `magictools` and two others | the entry loaded as a managed server; the whole registry refused, so the two others do not load; no error log naming the entry |
| V10 | LV2 | `TestDialPrecedence` | an agent dial replaces a dashboard dial; a renewal not audited as a new event |
| V15 | ~~LV2~~ *record pass 5 (defect 3):* LV1 (producer half); LV2 (collector half) | `TestDialLifecycle`: (LV1, fleet) the producer keeps its dial and TTL across a log-session reconnect; (LV2) a log-session reconnect during a dial; a respawn during a dial, with a fleet-wide dial in force | (LV1) the producer resets to its configured floor on reconnect; (LV2) the dial dropped from the table on a reconnect; the respawned child given the old instance's dial; the fleet-wide dial not delivered at the new session's open |
| V16 | LV2 | `TestConfiguredLevelChange`: no dial; a dial quieter than the new configured level; a dial louder; `magictools` with an in-process dial | `OnConfigReloaded` still sets the `LevelVar`, so the `magictools` dial ends at a reload; a configured change removes the dial from the table |
| V17 | LV2 | `TestControlAuditDurable` | a failing fleet-log sink, and the relay happens before the audit is written (the MADR's Confirmation plant); the audit written to the ring only |
| V18 | LV2 | `TestControlAuditMembers`: each case the row lists; *record pass 6:* one case per item O1 to O13 of the MADR's A.4, "Outside the schema", each asserting the variant the scenario yields and its values; the structural cases are V52's | ~~`fromSeverity` present on a `*` refusal; `surface` taken from a request member; `priorAuditId` missing on `relay_failed`; `reason` present on `expired`~~ *record pass 6:* `surface` taken from a request member (O8); the MADR's plants: an expiry audited with `toSeverity` the pressure floor (O1); ~~a `producer_refused` after an error reply carrying a `toSeverity` (O4)~~ *(record pass 7: now a schema breach, caught by V52's vectors)*; a follow-up whose `sessionId` differs from its first event's (O12); the struck plants are now V52's generated plants; *delta check:* O12's `truncated` case, an `abandoned` event after a rejected event with a cut `target`; plant: that `abandoned` event without `truncated`; *record pass 7:* O4's value cases (`replyKind` matches the reply; on `floors`, `toSeverity` is the reported `minSeverity` under a pressure floor); plants: a mismatched-floor reply audited `replyKind: error`; `toSeverity` filled from `admissionFloor`; *record pass 8:* O4's malformed case is V60's |
| V20 | LV2 | `TestDialTableSurvivesCollectorRestart` | the in-process restart clears the dial table, so a later agent dial overrides the kept dashboard dial and no `expired` audit follows |
| V21 | LV2 | `TestConfiguredLevelResolution`: each case the row lists, for the collector, for `MCP_CSSA_LOG_LEVEL` through CS5's spawn environment builder, and for MagicTools' own handler | an unknown value resolved to `DEBUG` (today's `ParseLogLevel`) instead of `INFO`; no warning naming the key; an empty `mcpLogLevel` not falling back to `logLevel` |
| V22 | LV2 | `TestPerEntryLogLevelUnread` | the per-entry `logLevel` read into the spawn level; a change to it raising a configured change or a restart |
| V23 | LV2 | `TestDialWaitsForDurableAudit` | the audit skipped on a stalled sink and the relay sent; 3001 without `retryAfterMs`; the dial table changed on a 3001 |
| V24 | LV2 | `TestRelayFailureAudited`: the log session drops; no reply by the deadline | the dial kept in the table after a failed relay; no second audit; 3005 returned instead of 3010 |
| V25 | LV2 | `TestReloadWithoutLevelChangeKeepsDial` | every reload audited as a configured change; the `LevelVar` reset on a reload that changes no level |
| V26 | LV2 | `TestConfiguredChangeDetection`: each case the row lists | the poll and SIGHUP paths decode viper's cached copy, so an edit first seen by the poll is parsed stale; a zero-byte read audited; the transient-empty filter kept, so deleting `mcpLogLevel` is no change |
| V27 | LV2 | `TestConfiguredChangeRestartsOnlyLegacy` | `ReloadServers` with an empty request, so every sub-server restarts; a cut-over server restarted; the trigger left at "both non-empty and different" |
| V28 | LV2 | `TestDialSerialisedPerTarget` | the per-target lock removed, so two requests interleave and the second is checked against a stale table; a lock-wait 3001 audited; a configured change dropped at the lock wait |
| V29 | LV2 | `TestProducerRefusalAudited`; *record pass 7:* its `replyKind` cases, one per reply kind on `surface` `dashboard` and `tool` | the dial entered in the table after a producer error; a mismatched floor accepted with no `producer_refused` audit; *record pass 6:* the error-reply event carrying the first event's `fromSeverity` as `toSeverity` (*record pass 7:* refused by A.4 at `Emit`, so the test sees `ErrInvalid`); *record pass 7:* the mismatched floor audited `replyKind: error` with no floors; an error reply audited `replyKind: floors` with the first event's floors; *record pass 8:* its malformed cases on `dashboard` and `tool` are V60's |
| V30 | LV2 | `TestConfiguredLevelReachesLateSessions`; *record pass 7:* its two refusal cases assert `replyKind` | the configured-level send at log-session open removed; a child that speaks CSSA with no session both restarted and relayed; a failed configured relay not re-sent at the next open; *record pass 6:* a routine-send refusal given the target's last `cause: config` audit as `priorAuditId`; *record pass 7:* the other-configured-floor case audited with `toSeverity` alone; *record pass 8:* its malformed-at-open case (session kept, step 2 run, re-sent at the next open); plant: the session closed on the malformed reply |
| V31 | LV2 | `TestConfiguredChangeRetriedUntilAudited` | a configured change refused with 3001 dropped; the retry relays the level its first attempt resolved instead of the current one |
| V32 | LV2 | `TestFleetWideDialReachesLateServers`: each case the row lists | a late session relayed with the remaining TTL below 60 s; a not-running server whose last instance opened a session reported `unavailable`; the fleet-wide dial relayed over a target's own dial in force; a later "all" dial not replacing the fleet-wide one |
| V34 | LV2 | `TestDialDeadlines` | the relay reply deadline set to 30 s; the log session left open at the deadline; `retryAfterMs` 1000; the lock wait 5 s |
| V35 | LV2 | `TestLateAuditAbandoned`; *delta check:* its expiry case, an `expired` audit landing late on a stalled sink | an unstarted audit written after the deadline; a late-landing audit with no `abandoned` event; a `busy` entry carrying an `auditId`; *delta check:* an `expired` audit followed by `abandoned` |
| V37 | LV2 | `TestDialCheckOrder` | the level rule checked before existence, so an agent `TRACE` for an unknown name gets 3005; precedence checked before availability |
| V41 | LV2 (collector cases); LV3 (tool cases) | `TestSecondaryInstanceLocalDial`: each case the MADR's row lists, on an instance with no collector and a scratch instance log; LV3's tool cases in `TestAnalyzeSystemLogsSetLevelTargets` and `TestUpdateConfigLevelIsAgentDial` | the MADR's plants: a sub-server reported `deferred` or relayed; the audit written to the ring only or to a fleet log path; `magictools` refused on a secondary |
| V42 | LV2 (snapshot and undo); LV3 (`update_config` wiring) | `TestUpdateConfigMutationExpiresWithDial`: each case the MADR's row lists, on the fake clock and a scratch config file | the MADR's plants: the field left `DEBUG` after the dial's end; the undo restoring the pre-dial value after a reload changed the file; the mutation alone raising `cause: config`; `SaveConfiguration` writing `DEBUG`; `MCP_CSSA_LOG_LEVEL` read from the mutated field |
| V47 | LV2 (emission); LV1 (the enum value under S8) | `TestShutdownAudit`: each case the MADR's row lists; LV1: A.4's enum in `TestSchemasMatchAppendixA` | the MADR's plants: no event at a graceful shutdown; an event at an in-process restart; `shutdown` missing from A.4's enum, which fails S8 |
| V43 | LV2 (*delta check*) | `TestLegacySpawnReadsFileLevel`: `update_config` `mcpLogLevel` `DEBUG` in force over a file value of `WARN`; a legacy spawn and a legacy-path restart, each against fake managed servers; the dial's end by expiry and by restore; the snapshot's `mcp_log_level` during the dial | the MADR's plants: the spawn reading `GetMCPLogLevel`, so the child gets `DEBUG`; the dial's end restarting the legacy children |
| V48 | LV2 (*delta check*) | `TestShutdownAudit`, its batch cases on the fake clock: four dials give one flusher registered with `Engine.OnShutdown` and one wait; a stalled sink ends the wait at 2 s with the events lost and not retried; 0.5 s left in the shutdown context ends it at 0.5 s | the MADR's plants: one 2 s wait per event (8 s for four dials); the events emitted after admission stops (`ErrClosed`); a lost event retried |
| V49 | LV2 | `TestDialTargetsInParallel`: three targets each behind a stalled sink, on the fake clock; the entry order for a list and for "all" | targets handled one after another, so the call takes three lock waits; entries in completion order |
| V55 | LV2 (*record pass 6*) | `TestConfiguredLevelChange`, its five outcome cases (live session, `magictools`, legacy restart, no live session, no running instance) | the MADR's plants: the no-session case audited `applied`; the not-running server given no event; the legacy restart audited with no floors |
| V56 | LV2 (*record pass 6*) | `TestLateAuditAbandoned`, its configured-change case | the late configured-change event followed by nothing |
| V57 | LV2 (audit cases); LV3 (`levelChanges` cases) (*record pass 6*) | `TestDialInputEdges`, its rejected cases: each form defect of the MADR's row, audited `outcome: rejected` with no floor, and its `levelChanges` entry `rejected`, 3005, with an `auditId` | the MADR's plants: a `*` audit carrying `configuredSeverity`; `WARNING` audited with a `requestedSeverity`; an empty dashboard `reason` recorded as `""`; a rejected entry reported `refused`; *delta check:* a dashboard dial with `minSeverity` 5 and an empty `reason` audited without `requestedSeverity` (its case: `minSeverity` 5 carries `requestedSeverity` 5, `minSeverity` 25 carries none) |
| V58 | LV2 (audit cases); LV3 (`levelChanges` cases) (*record pass 6*) | `TestDialInputEdges`, its two cut cases, with a name whose 128th byte falls inside a four-byte character | the name cut mid-character; the cut recorded with no `truncated` |
| V59 | LV2 (*record pass 7*) | `TestProducerRefusalAudited`, its matched-reply cases (a dial under a pressure floor; a restore); `TestConfiguredLevelReachesLateSessions`, its reconnect-with-kept-dial case | the MADR's plants: a matched reply audited `producer_refused` `replyKind: floors`; a differing `admissionFloor` treated as a mismatch; a kept dial's louder `minSeverity` at an open treated as a mismatch |
| V61 | LV2 (*record pass 7*) | `TestProducerRefusalAudited`, its derivation cases; 0046's `TestSchemasMatchAppendixA` (S8) over A.2, unchanged | the MADR's plants: `replyKind` read from a reply member; a `replyKind` member added to A.2's `LogsSetLevelResult`, which fails S8 |
| V62 | LV2 (*record pass 7*) | `TestProducerRefusalAudited`, its dashboard cases: the control call's error after each reply kind, one event each; *record pass 8:* its malformed dashboard case | the MADR's plants: 3010 returned after an error reply; the producer's code returned after a mismatched floor; *record pass 8:* a malformed event shown with floors read from the reply |
| V60 | LV2 (*record pass 8*); LV1 for LP2's raw-reply case | `TestProducerReplyClassification`: one case per shape the MADR's row lists, each asserting the verdict (`w1-closed`, `malformed`, `error`, `floors`, or no event) and, for `malformed`, the variant and that no floor is carried; `TestProducerRefusalAudited`, its malformed cases on `dashboard` and `tool`; `TestConfiguredLevelReachesLateSessions`, its malformed-at-open case; (LV1) `TestLogSessionRelayDeadline`, its raw-reply case: a reply holding both `result` and `error` returned to the host with both | the MADR's plants: a reply holding both members labelled `error`; a floor of 25 classified `floors`; floor members in an error's `data` classified `malformed` instead of closed by W1; a malformed event carrying the reply's `minSeverity` as `toSeverity`; the session closed on a malformed reply; LP2 dropping `error` when `result` is present |
| V64 | LV2 (*record pass 8*) | `TestProducerRefusalAudited`, its repeat case (ten dials, every reply malformed); `TestConfiguredLevelReachesLateSessions`, its repeated-open case (three opens) | the MADR's plants: a malformed reply retried, so one dial gives two events; the session closed on it, so the producer reconnects |
| V63 | LV2 (*record pass 9*); LV1 for the A.4 cells, through V52 | `TestProducerRefusalAudited`, its malformed cases on `dashboard` and `tool`: the caller's error 3010, the event's `refusedCode` 3010, the `levelChanges` entry `unavailable` with `code` 3010, one event each; `TestConfiguredLevelReachesLateSessions`, its malformed-at-open case; (LV1) V52's `TestControlAuditSchemaVectors`, its malformed vectors: a malformed event without `refusedCode`, or with 3001, refused | the MADR's plants: a malformed reply returned to the caller as 3005; its `levelChanges` entry `refused` with `code` 3005; the event written with no `refusedCode`; `refusedCode` dropped from `producer-refused-malformed`'s `required` |
| K3 | LV2; the gate built by 0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md (P6) | 0044's `TestTestsIsolateFromLiveService`, extended in LV2 to this record's tests, checking the fourteen variables | a scratch LV2 test calling `ListenPrimary` without the pipe override fails the gate, naming the test; a scratch LV2 test that sets `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` but not `LOCALAPPDATA` fails, naming the test and the variable; one that sets every variable except `USERPROFILE`; one that sets every variable except `APPDATA`; each fails naming the test and the variable (the MADR's plants) |
| SL1 | LV2 (*record pass 10*) | `TestNoMCPLogLevelControl` in `internal/loglevel`: a `go/parser` read of every non-test `.go` file in the root module and in `fleet/` (`testdata/` trees excluded, as the Go tool ignores them), failing on a call of a method named `SetLoggingLevel`, the identifier `SetLoggingLevelParams` or `IoModelcontextprotocolLogLevel`, or the string literal `"logging/setLevel"` or `"io.modelcontextprotocol/logLevel"`; each hit printed `FAIL <file>:<line> <name>`, the scan going on; red first against a scratch copy holding one hit, as no hit exists at `83b75e4` | the MADR's plants: `internal/loglevel`'s relay also calling `session.SetLoggingLevel`; a request `_meta` map holding the key `"io.modelcontextprotocol/logLevel"`; a server middleware matching `req.Method == "logging/setLevel"`; each fails naming its file and line |
| SL2 | LV2 (*record pass 10*) | `TestNoMCPLogLevelControl` (SL1's) | SL1's plants |
| SL3 | LV2 (*record pass 10*); LV1 for its vector case | `TestNoMCPLogLevelControl` (SL1's); (LV1) V52's `TestControlAuditSchemaVectors`, its undeclared-member vectors, with `protocolVersion` among the undeclared members tried | the MADR's plant: a scratch A.4 document with `additionalProperties` set to `true` accepts an event carrying `protocolVersion`, failing the run |
| SL4 | LV2 (*record pass 10*) | `TestNoMCPLogLevelControl` (SL1's); V60's `TestProducerReplyClassification`, its standard-code case extended with −32601 (verdict `malformed`, 3010) | the MADR's plant: a −32601 reply classified `error` |
| SL5 | LV2 (*record pass 10*) | `TestNoMCPLogLevelControl` (SL1's) | SL1's plants |
| SL6 | LV2 (*record pass 10*); verified in part by 0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md (CS5, row L13) | `TestNoMCPLogLevelControl` (SL1's); 0046's `TestMagicToolsLegacyLogSinksRetired` (L13), green on LV2's tree | SL1's third plant; L13's plant (the MCP log bridge sending `notifications/message`, 0046's PLAN) |
| SL7 | LV2 (*record pass 10*); verified in part by 0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md (S8) | 0046's `TestSchemasMatchAppendixA` (S8) over A.2 and A.4, and V52's vectors, unchanged | S8's plant (an A.2 member renamed in a scratch copy) |
| V6 | LV3 | `TestAnalyzeSystemLogsSetLevelTargets`: no targets; listed targets with `magictools`; an unknown name among them; `server_id` and `setLevel` both given | `server_id` used as the dial target; one unknown target stops the others; `levelChanges` placed after the analysis; the declared description silent on `server_id` |
| V7 | LV3 | `TestAgentDialRaiseOrRestoreOnly` | an agent `TRACE` applied; `DEBUG` applied where the configured level is `TRACE`; `INFO` applied where it is `INFO`; a refusal not audited |
| V8 | LV3 | `TestAgentDialTTL` | the default TTL 3600; `ttlSeconds` 3601 accepted |
| V9 | LV3 | `TestAgentRestore` | an agent `RESTORE` ends a dashboard dial; a restore with no dial refused |
| V11 | LV3 | `TestUpdateConfigLevelIsAgentDial` | `update_config` `logLevel` written to the config file; the `LevelVar` set by `update_config` itself; `mcpLogLevel` `TRACE` accepted; the TTL left unset |
| V12 | LV3 | `TestUpdateConfigLevelNoTargets` | the no-server case audited or returned as an error; a not-running server whose last instance opened a session reported `unavailable` instead of `deferred`; a not-cut-over server relayed |
| V36 | LV3 | `TestLevelChangesResultShape`; *delta check (the MADR's record pass 6 cell, missing here):* its rejected-entry case | an analysis failure returned as a tool error; `isError` true with one `deferred` entry; `levelChanges` after the analysis; `update_config`'s JSON block before the sentence; *delta check:* a rejected target reported `refused` (the MADR's plant) |
| Y2 | LV3 | `TestAnalyzeSystemLogsSetLevelTargets` (V6) and `TestUpdateConfigLevelIsAgentDial` (V11) on the tree LV3 starts from and on a scratch copy of it in the other state of 0050-REPORT's removal (the four tools' entries after `inventory.go` line 400 removed if the removal has not landed; restored from the removal's parent if it has) | a scratch inventory without `analyze_system_logs` fails V6's test (the MADR's plant) |
| V44 | LV3 (tool cases); LV2 (its `SetLevelParams` cases at the collector) | `TestDialInputEdges`: each case the MADR's row lists | the MADR's plants: a duplicate giving two entries; `debug` refused; `WARNING` applied as `WARN`; `RESTORE` with `ttlSeconds` accepted; `ttlSeconds` 900.5 accepted; an empty dashboard `reason` accepted; a 200-name list evaluated name by name |
| V45 | LV3 | `TestLevelToolAnnotations`, beside `inventory_annotations_test.go` (0015) | `update_config` keeping `idempotentHint: true`; its description still saying "Writes persistent configuration changes" |
| V46 | LV3, after V51 is ruled (*delta check:* ruled, U40; after the `fleet/presentation` record and its generator) | `TestInventoryMatchesGenerated` and the generator's own tests (*delta check:* the generator's tests are the `fleet/presentation` record's) | a hand edit of the committed inventory fails the match; a Go input field renamed without regenerating fails it |
| V51 | LV3 (*delta check*), after the `fleet/presentation` record is accepted and its generator has landed | `TestInventoryMatchesGenerated` run through `fleet/presentation`'s generator, and its import case (a `go list -deps` read that the generator is `fleet/presentation`'s, with no root-module copy); the entry check (that record `accepted`, the generator's file and line) in LV3's execution entry | the MADR's plants: a root-module `reflect` generator substituted for `fleet/presentation`'s fails the import case; an inventory with one tool left static fails the match |
| V50 | LV3 (at its push) | the outgoing-range read of [Commits, pushes and tags](#commits-pushes-and-tags) | a scratch range holding LV2's commit alone fails the read |
| K4 | every phase | 0048 PLAN H1's read over this PLAN's execution record: every `run-on-host` line names `--need`, none `--distro`; each phase that adds a `_windows.go` file has a `--need windows` run of its packages, exit 0, before its push | a scratch execution-record line with `--distro`; a scratch LV phase entry adding a `_windows.go` file with no `--need windows` run; each fails the read (the MADR's plants) |
| U13 | LV1 (V33's collector half in LV2) | via V13 and V33: `TestProducerSetLevel`, `TestPressureOutranksDial` | V13's and V33's |
| U1 | LV2 | via V1, V3, V14 and V17 | each named row's |
| U3 | LV2 | via V17: `TestControlAuditDurable` | V17's |
| U4 | LV2 | via V4: `TestDialTargets` | V4's |
| U7 | LV2 | via V1, V2, V3 and V16 | each named row's |
| U9 | LV2 | via V20, V21, V22, V23 and V24 | each named row's |
| U10 | LV2 | via V23 and V24: `TestDialWaitsForDurableAudit`, `TestRelayFailureAudited` | V23's and V24's |
| U11 | LV2 | via V31: `TestConfiguredChangeRetriedUntilAudited` | V31's |
| U14 | LV2 | via V21 and V22: `TestConfiguredLevelResolution`, `TestPerEntryLogLevelUnread` | V21's and V22's |
| U15 | LV2 | via V32: `TestFleetWideDialReachesLateServers` | V32's |
| U2 | LV3; verified by 0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md (CS5, row A15) | via 0046's A15: `TestControlCredentialNotReachableFromTools`, run over the tool handlers LV3 changes | a scratch `AnalyzeSystemLogs` that opens `control.json` fails it |
| U5 | LV3 | via V6, V7, V8 and V9 | each named row's |
| U6 | LV3 | via V11: `TestUpdateConfigLevelIsAgentDial` | V11's |
| U8 | LV3 | via V3, V9 and V13 | each named row's |
| U12 | LV3 | via V6, V11, V12 and V32 | each named row's |
| U16 | LV3 | via V12 and V32: `TestUpdateConfigLevelNoTargets`, `TestFleetWideDialReachesLateServers` | V12's and V32's |
| U21 | LV1 | via LP1: `TestControlSetLevelDispatch`, its no-function case | LP1's |
| U22 | LV1 (0046's S13 in CS1) | via 0046's S13 (`TestRestrictedSchemaProfile`, its `pattern` cases) and A.4 in S8 (`TestSchemasMatchAppendixA`); *record pass 6:* and V52's vectors, the pattern spelled `^[0-9a-f]{32}$` | a 31-hex `auditId` accepted by A.4's schema; S13's `pattern` plants (0046's PLAN); *record pass 6:* the pattern written unanchored, ~~so a 33-hex value passes~~ *(delta check: refused by `ParseSchema`, as V52's row says)* |
| U41 | LV1 (*record pass 6*) | via V52 and 0046's S13 and S23 | V52's |
| U44 | LV1 (*record pass 6*) | via V52 and 0046's Q31 (X3's `TestCSSAImportBoundaries`) | V52's and X3's |
| U46 | LV1 (*record pass 6*); verified by 0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md (CS1, row S24) | via 0046's S24: `TestCatalogSchemasAdditiveSinceLastTag` | S24's |
| U50 | LV1 (*record pass 12, 2026-12-27*) | `TestAuditConstructorsGenerated` and `TestAuditConstructors` (`fleet/cssa/wire`), as the MADR's row says; *record pass 13:* `TestControlAuditOptionalMembers` (0046 S8's amendment) | a constructor emitting a wrong variant; a constructor dropping an optional member; an optional member set when not given; a live combination left without a constructor; *record pass 13:* the generated file edited by hand; an absent optional member encoded as 0 (two tests); an optional pointer member tagged `omitempty` |
| U17 | LV2 | via V41: `TestSecondaryInstanceLocalDial` | V41's |
| U19 | LV2 | via V32: its relay-at-open cases | V32's new plants |
| U20 | LV2 (LP3 in LV1) | via V30 and LP3 | V30's new plants and LP3's |
| U23 | LV2 | via V26: its re-read cases | V26's new plants |
| U24 | LV2 | via V32: its restore cases | V32's new plants |
| U25 | LV2 | via V32: its pending-restore cases | V32's new plants |
| U26 | LV2 | via V23: its refusal cases | V23's new plants |
| U27 | LV2 | via V34 and V28: `TestDialDeadlines`, `TestDialSerialisedPerTarget` | V34's and V28's new plants |
| U29 | LV2 | via V5: its watcher case | V5's new plant |
| U32 | LV2 (enum in LV1) | via V47: `TestShutdownAudit` | V47's |
| U33 | LV2 | via V14: its estimate case | V14's new plant |
| U34 | LV2 | via V49: `TestDialTargetsInParallel` | V49's |
| U35 | LV2 | via V24: its replaced-agent-dial case | V24's new plant |
| U37 | LV2 (LP4's restart case in LV1) | via V20 and LP4 | V20's new plant and LP4's |
| U42 | LV2 (*record pass 6*) | via V52 (LV1), V57 and V36 | each named row's |
| U43 | LV2 (*record pass 6*) | via V52 (LV1, variant `refused`) and V18 | V52's first plant and V18's |
| U45 | LV2 (*record pass 6*) | via V55, V56, V57 and V58 | each named row's |
| U47 | LV2 (*record pass 7*) | via V52 (LV1, its `producer_refused` vectors), V29 and V30 | each named row's record pass 7 plants |
| U48 | LV2 (*record pass 8*) | via V60, V52 (LV1, its malformed vectors), V29 and V30 | each named row's record pass 8 plants |
| U49 | LV2 (*record pass 9*) | via V63, V52 (LV1, its malformed vectors), V29 and V30 | each named row's record pass 9 plants |
| U38 | LV2 (*delta check*) | via V43: `TestLegacySpawnReadsFileLevel` | V43's |
| U39 | LV2 (*delta check*) | via V48: `TestShutdownAudit`, its batch cases | V48's |
| U18 | LV3 (V42's snapshot in LV2) | via V42 and V11 | V42's |
| U28 | LV3 | via V44 and V13 | V44's and V13's new plant |
| U30 | LV3 | via V45: `TestLevelToolAnnotations` | V45's |
| U31 | LV3 | via V46: `TestInventoryMatchesGenerated` | V46's |
| U36 | LV3 (at its push) | via V50 | V50's |
| U40 | LV3 (*delta check*) | via V51: `TestInventoryMatchesGenerated`, its import case, and LV3's entry check | V51's |

~~Coverage: 58 of 58 decided rows mapped.~~ *Record pass 5:* coverage: 92 of 92 decided rows mapped; the four open
rows are not, and stop their phase. *Record pass 6:* 103 of 103 decided rows mapped; the three open rows (V43, V48,
V51) are not. *Delta check (2026-12-19):* 109 of 109 decided rows mapped; no row is open. *Record pass 7
(2026-12-19):* 113 of 113 decided rows mapped; the open row V60 is not, and stops LV2's relay-reply step. *Record
pass 8 (2026-12-19):* 117 of 117 decided rows mapped; ~~the open row V63 is not, and stops LV1's step 3 and LV2's
relay-reply step~~. *Record pass 9 (2026-12-19):* 119 of 119 decided rows mapped; no row is open. *Record pass 10
(2026-12-20):* 126 of 126 decided rows mapped (SL1 to SL7 added); no row is open. *As drafted:* 58 of 58 decided rows mapped. One row (U2) is verified wholly by 0046's row A15, re-run here; two (Y3, K3)
are verified in part by another record (0046's S8 and tag step; 0044's gate) and in part here. Confirmation's
`TestControlAuditDurable` plant is V17's first plant.

## Phases

Each phase below lists its rows, entry condition, steps, files, hosts, exit criterion and stop rule. Its tests and
plants are its block of the map; its plant cases go in `scripts/plants/0047-<phase>.json`. **The exit criterion of
every build phase: no blocker from the code review, every row the phase owns tested red then green, every plant
CAUGHT** (`plant.py` exit 0), all three hosts green, the new goroutine and timer tests green at `-race -count=50` with
`GOMAXPROCS=2` on the Linux machine and this macOS machine, `fleet_boundary_check.py` and the record checks exit 0, and
K4's read passes. The stop rule of every phase is [Stop rules](#stop-rules); a third build pass on one phase is a
deviation: stop and prompt.

### Phase LV0: re-ground and checks (read-only; scratch only)

Rows: Y1 (owned); K4 at exit. Records facts for Y2, Y3, K3 and LR4.

Entry: LR1 and LR2. Runs with 0046's CS0, under the same coordinator, after or beside it on this macOS machine.

Steps:

1. **Re-ground every line the MADR cites at this repository's head.** Record the head and `git status --short
   --branch`. Then re-read every citation: the grounding table's 16 rows (`internal/config/config.go`,
   `internal/config/watcher.go`, `internal/config/unknown_keys.go`, `internal/handler/handlers.go`,
   `internal/handler/io_helpers.go`, `internal/handler/inventory.go`, `internal/handler/diagnostic_handlers.go`,
   `internal/handler/sync_handlers.go`, `internal/client/lifecycle.go`, `internal/client/sync_manager.go`,
   `internal/logging/logging.go`, `cmd/mcp-server-magictools/main.go`), sections 2 and 6 (`watcher.go:244-255`,
   `handlers.go:161-169,179-184`, `diagnostic_handlers.go:314-319`), rows K3 (`internal/ipc/ipc_unix.go:13-31`,
   `internal/ipc/ipc.go:29`, `internal/config/config.go:175-188,193-202,214-216`) and Y2 (`inventory.go:135-170,
   251-289, 401, 450, 483, 512, 513`), and every cross-record citation (0046's sections, rows and appendix entries,
   which step 2 reads; 0044's K3 and G3; 0048's H1; 0049's state; 0050-REPORT); *record pass 5:* the grounding added
   in the MADR's record pass 5 (`internal/config/config.go:681-712`, `internal/handler/diagnostic_handlers.go:270-312`,
   `internal/client/snapshot_helpers.go:138`, `fleet/diagnostics/redact.go:14-35`), `watcher.go:308-311` (V5's watcher
   case) and 0046's record pass 8 (S13, S22, A.7 `Schema`, Y6); *record pass 10 (2026-12-20):* the MADR's grounding
   added in record pass 10: the four MCP pages it quotes (each fetched again, its quoted text compared), go-sdk v1.6.1
   `mcp/server.go:1310-1322` and v1.8.0 `mcp/server.go:1817-1830,1969-1976,2012` in the module cache,
   `internal/client/lifecycle.go:330`, `internal/logging/logging.go:399-424`, go-mcp-lib v0.1.0
   `protocol/owned.go:3689`, the scan for `SetLoggingLevel`, `logging/setLevel` and `io.modelcontextprotocol/logLevel`
   (0 hits expected, with its control), 0046's section 6 and 0046's PLAN, Phase CS5, steps 2 and 3. Output: a table in
   the execution entry with each citation as `held`, `moved to <line>` or `changed`. A `changed` citation stops the
   phase.
2. **Y1's read.** A scratch Python 3 read of 0046's MADR at this head: every section, appendix entry and row ID that
   row Y1 lists exists, failing with the missing name; then `python3 scripts/check_records.py --check-all`. Plant: a
   scratch copy of 0046's MADR with row A15 renamed makes the read fail naming A15. Record the read's source, its
   output, and the plant's failure line.
3. **Y2's state.** Whether 0050-REPORT's removal has landed, and where the four tools' entries and the two tools this
   record changes sit in `inventory.go`; recorded for LV3.
4. **LR4's state.** Whether 0046's CS2 has landed, and if so which of LR4's five items its `collect` exposes; recorded
   with file and line, as LV1's starting point (LR4 is ruled: LV1 builds what is missing).
5. **Neighbouring state.** Which of 0046's phases, 0044's P6 and the S4 change have landed; whether 0049's build has
   landed (LR7); whether `CLAUDE.md`'s smoke-gate push rule has started; whether `TestTestsIsolateFromLiveService`
   exists yet (it is built by 0044's P6).
6. **K4's read** over this PLAN's execution record, with its two plants in a scratch copy.

Files: none in the tree. The execution entry is the only write, staged by path.

Hosts: this macOS machine; no heavy run.

Exit: every step recorded with its command and output; no `changed` citation; Y1's read passes with its plant caught;
LR4's state recorded, and any finding put to the owner with CS0's.

Stop rule: a `changed` citation, or a Y1 read that names a missing 0046 entry, stops the phase and goes to the owner.

### Phase LV1: the DTOs and the producer's handling (inside 0046's CS3)

Rows: V13, V14 (producer half), V19 (producer half), V33 (producer half), Y3, U13 (6); 0046's P2 dial cases written
with it, under 0046's map; K4 at exit. *Record pass 5:* also LP1 to LP5, U21, U22, V15's producer half (defect 3), V47's
enum value under S8 (13 rows counted); ~~the open row V52 stops step 3~~. *Record pass 6:* also V52, U41, U44 and U46
(17 rows counted). *Record pass 8:* also V65 (18 rows counted), V52's malformed vectors and V60's LP2 raw-reply case;
~~the open row V63 stops step 3~~. *Record pass 9:* V63 is ruled (U49); V52's vectors hold its `refusedCode` cell (18 rows counted still); nothing stops step 3. *Record pass 10:* SL3's vector case (`protocolVersion` among V52's undeclared members tried, with its plant); the row is counted in LV2 (18 rows counted still).

Entry: LV0's exit met; LR3 (CS3 started, after CS2 and 0044's P1); before CS3's tag step (0046 PR8). LR4 is ruled
(2026-12-16): step 5 runs. *Record pass 5 (defect 5):* 0046 CS3's step 5 done, so `cssatest` and its fake clock exist
before LV1 writes a test that needs them; the MADR's record pass 5 approved and V52 ruled; 0046's record pass 8
re-approved (A.4 uses `pattern`). *Record pass 6:* the MADR's record pass 6 approved; 0046's record pass 9 re-approved;
0046's CS1 landed with the catalog dialect in `fleet/cssa/internal/schema` (S13, S22, S23), jsonschema-go direct in
`fleet/go.mod`, and `scripts/check_catalog_schemas.py`. *Record pass 8:* the MADR's record pass 8 approved and V63
ruled, so A.4's two malformed variants have their `refusedCode` cell. *Record pass 9:* V63 is ruled (U49), the cell is `R 3010–3010`; the MADR's record pass 9 approved.

Steps:

1. Re-ground, at CS3's tree, the packages CS1 and CS2 built that LV1 extends: `fleet/cssa/wire` (the DTOs, the schema
   bundle and hash, S8's standard-library generator), the log exporter in `fleet/cssa/internal/export` (the log
   session's method dispatch, W6, W10), the producer's admission floor (where CS1 put it: `logs.Handler` or the
   engine) and 0046's pressure policy (P2). Record each file and its line ranges. A parameter LV1 needs that those
   packages do not provide stops the phase. *Record pass 11, 2026-12-22 (0046 record pass 25, rows P9 and P10):* the
   floor is in `logs.Handler`, which reads the engine's `core.AdmissionFloor`; the exporter is
   `fleet/cssa/export` (0046 record pass 24), not `fleet/cssa/internal/export`.
2. Write LV1's tests from the map, red: `TestProducerSetLevel`; the producer cases of `TestDialLifecycle`,
   `TestDialNeverChangesRedaction` and `TestPressureOutranksDial`; S8's `TestSchemasMatchAppendixA` extended to
   `SetLevelParams`, `SetLevelResult`, `LogsSetLevelParams`, `LogsSetLevelResult` and the `cssa.control.audit` event.
3. The DTOs in `fleet/cssa/wire`: A.1 and A.2 with their bounds and "exactly one form" rules; A.4's event in 0046's
   restricted schema profile (0046 S13), its enums as listed; the schema bundle and hash regenerated by S8's generator.
   *Record pass 5:* A.4's `cause` enum carries `shutdown` (V47); `auditId`, `priorAuditId` and `sessionId` carry the
   `pattern` `[0-9a-f]{32}` (U22), with the plant "a 31-hex `auditId` accepted"; the conditional presence rules as V52
   is ruled. ~~If 0046's CS1 exited before its record pass 8 was re-approved, this step first adds S13's `pattern` cases to
   CS1's validator, red first, with 0046's S13 plants.~~ *Record pass 6 (V52; owner rulings U41 to U46):* A.4's event
   is the committed document `fleet/cssa/wire/schema/1/events/cssa.control.audit.json`, written from the MADR's A.4:
   the root's eighteen members *(record pass 8: nineteen since record pass 7 added `replyKind`; the count was not
   updated then)*, the three facets and their 23 variants *(record pass 8: 27, effect 15, actor 8 and terms 4; record
   pass 7's 25 was not written here)*, exactly as the tables give them, and no
   `expiresAt`. Its Go payload type in `fleet/cssa/wire` has one field per member, ~~optional members as pointers with
   `omitzero`,~~ and one constructor per live variant combination, so a call site cannot build a shape the tables do not
   admit. *(Record pass 12, 2026-12-27, MADR row U50, owner ruling "Write both now": the type is 0046 CS1's
   `ControlAudit`, its fields unchanged, and the pointer form is not built; the constructors, 41, one per live
   combination of the committed document, are generated from it by a standard-library generator in a test file, with
   `TestAuditConstructorsGenerated` and `TestAuditConstructors`.)* *(Record pass 13, 2026-12-27, U50's amendment,
   owner ruling "Pointer members + omitzero": the struck pointer form is built after all, on CS1's `ControlAudit`: its
   optional members pointers tagged `omitzero`, `truncated` a slice tagged `omitzero`; 0046's
   `TestControlAuditOptionalMembers` pins it.)* `TestControlAuditSchemaVectors` is written red first: the document through `ParseSchema`, the generated
   vectors through the validator CS1 built on jsonschema-go (0046 S23's vector generator applied to A.4), the Python
   read of the MADR's tables, and the payload type's members against the document. Each of V52's plants is run in a
   scratch copy. A dialect or validator change LV1 would need stops the phase (0046's CS1 owns them).
4. The producer's handling, on the log session only: the three forms of A.2; any other combination, or `ttlSeconds`
   outside 60 to 3600, refused with 3005 and the floor kept; the dial's TTL on the monotonic clock from receipt
   (`Options.Clock`), reverting at expiry without a message; the dial held across a log-session reconnect (*record pass
   5:* tested by `TestDialLifecycle`'s LV1 reconnect case, V15); a `minSeverity` outside 1 to 24 refused with 3005
   (*record pass 5*, V13, U28); the dial
   floor the louder of the dial and the configured floor; the admission floor the quieter of the dial floor and the
   pressure floor; every reply carrying `minSeverity`, `admissionFloor` and `configuredSeverity`; a dial never changing
   redaction. 0046's P2 dial cases (`TestPressureComposesWithDial`) written here, as 0046's map says. *Record pass
   11, 2026-12-22 (0046 rows P9, P10):* the composition of the level floor with the pressure floor is built in
   0046's CS2, with the handler's `Level` as the level floor. This step writes the configured floor
   (`LogExportOptions.InitialFloor`, applied here for the first time) and the dial floor into the same
   `core.AdmissionFloor`, so `logs.Handler` admits at the quieter of the dial floor and the pressure floor.
5. The collector-side plumbing (LR4, ruled 2026-12-16) in `fleet/cssa/collect`: the `cssa.control.setLevel` dispatch
   to a host-supplied function, the per-session `cssa.logs.setLevel` request with the 5 s deadline and the session
   closed at expiry, the hook at log-session open before any other request, per-server cut-over state where 0046's
   source status lacks it, and the public control-session client. Tests LP1 to LP5
   ([above](#lv1-plumbing-tests-lp1-to-lp5)) written red first, against a fake host function, each seen to fail on
   its plant. *Record pass 8 (MADR V60):* the per-session request returns the reply as received, so a reply holding
   both `result` and `error` reaches the host with both (LP2's test, its raw-reply case; plant: `error` dropped when
   `result` is present). The step runs inside CS3 and finishes before CS3's tag step; a plumbing parameter that CS2's `collect`
   does not provide and that needs a change to a package outside the files below stops the phase.
6. The race and repeat runs of LV1's timer tests on the Linux machine and this macOS machine.

Files: `fleet/cssa/wire/**` (the level DTOs, the golden data, the regenerated bundle); `fleet/cssa/internal/export/**`
(the setLevel handling; *record pass 11, 2026-12-22:* `fleet/cssa/export/**`, 0046 record pass 24); the file of
`fleet/cssa` or `fleet/cssa/logs` holding the admission floor, as step 1 records it (*record pass 11:*
`fleet/cssa/internal/core/core.go`'s `AdmissionFloor` and `fleet/cssa/logs/logs.go`, 0046 row P9); tests beside each; `fleet/cssa/collect/**` (the plumbing, step 5; shared with 0046's CS2); `scripts/plants/0047-lv1.json`; ~~*record pass
5:* the file of `fleet/cssa` holding the profile's validator, only in step 3's CS1-exited case~~; *record pass 6:*
`fleet/cssa/wire/schema/1/events/cssa.control.audit.json`, and A.4's cases in `scripts/check_catalog_schemas.py` and
its test. Not `fleet/cssa/internal/schema/**` (0046's CS1). Not
`fleet/CHANGELOG.md` (CS3's step 9 writes 0047's entry), not `fleet/go.mod`, not `fleet/internal/**`.

Hosts: the three hosts, fleet test lines; race on Linux for `./cssa/...`; the timer tests at `-race -count=50` with
`GOMAXPROCS=2` on the Linux machine and this macOS machine; a `_windows.go` file, if one is added, natively on the
Windows laptop before any push (K4).

Exit: as above, with 0046's `TestSchemasMatchAppendixA` green over these DTOs and `fleet_boundary_check.py` exit 0,
before CS3's tag step. *Record pass 5:* LP1 to LP5 each red, green and with its plant caught, and in the repeat-race
runs. Row Y3's tag evidence (`consumer-tagged` at the tag, S8 and V13 green at the tag) is recorded
in this PLAN's execution record when 0046's CS3 tag step runs.

Stop rule: as above; LV1 not exited when CS3 reaches its tag step stops CS3's tag step (0046 PR8).

### Phase LV2: the dial function, audit, relay and configured changes (inside 0046's CS5)

Rows: V1 to V5, V10, V15 to V18, V20 to V32, V34, V35, V37, K3 (27); the LV2 halves of V14, V19 and V33; U1, U3, U4,
U7, U9, U10, U11, U14, U15; K4 at exit. *Record pass 5:* also V41, V42, V47 and V49 (31 V and K rows); U17, U19, U20,
U23 to U27, U29, U32 to U35, U37; the new cases of V5, V14, V20, V23, V24, V26, V28, V30, V31, V32 and V34; V44's
`SetLevelParams` cases; ~~the open rows V43 and V48 stop it~~. *Delta check, 2026-12-19:* also V43 and V48, U38 and
U39 (65 rows counted with record pass 6's). *Record pass 7, 2026-12-19:* also U47, V59, V61 and V62 (69), and the
`replyKind` cases of V29 and V30; ~~the open row V60 stops the relay-reply step until ruled~~. *Record pass 8,
2026-12-19:* also V60, U48 and V64 (72), and the malformed cases of V29, V30 and V62; ~~the open row V63 stops the
relay-reply step until ruled~~. *Record pass 9, 2026-12-19:* also V63 and U49 (74); V63 is ruled and stops nothing.
*Record pass 10, 2026-12-20:* also SL1 to SL7 (81), all decided; SL3's vector case runs in LV1.

Entry: LR4 ruled and its plumbing landed; LR5 (the S4 change, then CS4); LR6 (CS5's step 2 on CS5's tree). *Record
pass 5:* V43 and V48 ruled (*delta check:* ruled 2026-12-19, U38 and U39).

Steps:

1. Re-ground, at CS5's tree, every line LV0 recorded for LV2's files (`internal/config/config.go`,
   `internal/config/watcher.go`, `internal/config/unknown_keys.go`, `internal/handler/handlers.go`,
   `internal/handler/io_helpers.go`, `internal/client/sync_manager.go`, `internal/client/lifecycle.go` (~~read only~~
   *delta check:* its spawn-level read at `:776`, which step 3 changes),
   `internal/logging/logging.go` (read only), `cmd/mcp-server-magictools/main.go`), the collector and fleet log sink
   CS5 built, and LR4's plumbing; record each as held, moved or changed.
2. Write LV2's tests from the map, red, each test setting the fourteen variables where K3 says.
3. A new package `internal/loglevel`: the resolution rule of section 1 (V21) for the fleet-wide sub-server level and
   for `magictools`; the dial table with each dial's surface and estimated end, and the fleet-wide dial; the last
   known state per managed server (U16); the order of checks (V37); the precedence table of section 7 (V10); the
   per-target lock with the ~~7 s~~ 9 s (*record pass 5*) wait and arrival order (V28); the audit through the fleet-log sink with the 2 s
   deadline, the withdrawn and `abandoned` events (V23, V35); the relay with the 5 s deadline and its failure and
   refusal events (V24, V29, V34); the configured change with its retry (V31); the in-process `magictools` target on
   MagicTools' own `logs.Handler` (V4); the table kept across an in-process collector restart (V20). *Record pass 5:*
   the lock wait 9 s and the lock released between U11 retries (V28, V34); targets in parallel and the entry order
   (V49); a refusal under a stalled sink returning its own code (V23); the relay at open entered as an agent dial, the
   target exclusion after a restore, and the pending restore (V32); the replaced agent dial not restored (V24); the
   estimate from the reply (V14); U16's last known state kept across the in-process restart (V20); the `shutdown`
   events at a graceful shutdown, placed as V48 is ruled (V47); the local dial on a secondary instance with the
   instance log as the sink (V41); the mutation of `update_config`'s dial and its undo (V42), with the legacy spawn as
   V43 is ruled. *Record pass 6:* every audit event built through LV1's per-variant constructors, `outcome` set from the
   verdict (V52); the configured change's five outcomes (V55); `abandoned` after a late configured-change event (V56);
   the form check first, its failures `rejected` (V57); names and reasons cut on a UTF-8 boundary with `truncated`
   (V58); the value rules O1 to O13 (V18). *Delta check, 2026-12-19:* the `shutdown` batch as one dependent flusher
   registered with 0046's `Engine.OnShutdown`, one wait of at most 2 s, lost events not retried (V48, U39); the legacy
   spawn's `ORCHESTRATOR_LOG_LEVEL` read from the snapshot's file value at `internal/client/lifecycle.go:776`, and no
   restart at the dial's end (V43, U38); no `abandoned` after an `expired` or `shutdown` event (V35's note); `truncated`
   repeated on an `abandoned` event (O12's note); the dashboard's `requestedSeverity` on a rejected dial (V57's note).
   *Record pass 10 (SL1 to SL7):* `TestNoMCPLogLevelControl` in `internal/loglevel`, with its three plants in a scratch
   copy; the relay sends `cssa.logs.setLevel` only, and no LV2 code calls an MCP set-level method or names its `_meta`
   key; V60's classification case for −32601 (SL4); 0046's `TestMagicToolsLegacyLogSinksRetired` (L13) green on LV2's
   tree, recorded in the execution entry (SL6).
4. Configured-change detection (section 2): every reload reads the file once, hashes those bytes and loads the same
   bytes into viper before decoding; a zero-byte read skipped on that read; the transient-empty filter replaced by the
   resolved-level comparison; `OnConfigReloaded` stops setting the `LevelVar`; `OnMCPLogLevelChanged` fires when the
   legacy level changes and restarts only the running servers that are not cut over (V25 to V27, V30). *Record pass
   5:* the stable re-read after the 500 ms settle and the parse-error rule (V26); the file snapshot kept beside
   `LogLevel` and `MCPLogLevel`, the comparison made on it, and `SaveConfiguration` and other-key writes taking the level
   keys from it (V42); the configured-level refusal at open audited and re-sent (V30).
5. The reserved name in the registry load (V5), and (*record pass 5*) on the `servers.yaml` watcher's add path.
6. `main.go`: MagicTools' own start-up level through the resolver (`--debug`, `--log-level`, `logLevel`, `DEBUG`, an
   unknown value `INFO`); the dial function given to CS5's collector as LR4's control handler and log-session-open
   hook.
7. K3: `TestTestsIsolateFromLiveService`'s lists extended to LV2's tests and `internal/loglevel`.
8. The race and repeat runs of LV2's timer tests.

Files: `internal/loglevel/**` (new); `internal/config/config.go`, `internal/config/watcher.go` (shared with 0044's P6,
[Files shared outside 0046's table](#files-shared-outside-0046s-table)); `internal/handler/handlers.go`,
`internal/handler/io_helpers.go` (the restart's scope); `cmd/mcp-server-magictools/main.go`;
`internal/testsafety/live_service_isolation_test.go`; tests beside each; `scripts/plants/0047-lv2.json`; *delta check
(V43, U38):* `internal/client/lifecycle.go`, its spawn-level read only. Not ~~`internal/client/lifecycle.go`,~~
`internal/logging/*` or `internal/handler/diagnostic_handlers.go`.

Hosts: the root and fleet lines on the three hosts; race on Linux with `make race`; the timer tests at
`-race -count=50` with `GOMAXPROCS=2` on the Linux machine and this macOS machine; `make lint` under three GOOS;
Windows primary-bind tests run once 0049's build has landed, else they skip naming 0049 (LR7). The 0045 smoke gate
runs before a push if `CLAUDE.md` then requires it, through the three host lines and under the stop rules of
[The live service (K3)](#the-live-service-k3).

Exit: as above, on CS5's tree, with 0044's `TestPrimaryBoundBeforeFirstSpawn` and 0046's CS5 tests green on the same
tree.

Stop rule: as above; LR4's plumbing missing or different from the ruling stops the phase.

### Phase LV3: the two tools and the dashboard dial (inside 0046's CS5)

*Amendment 2026-12-30 (0063 O17, verbatim: "Move the UI to the redesign (Recommended)"):* the dashboard dial's view
(step 5) moves to 0063's redesign; this phase builds the two tools. The heading keeps its words for its anchor.

Rows: V6, V7, V8, V9, V11, V12, V36, Y2 (8); U2, U5, U6, U8, U12, U16; K4 at exit. *Record pass 5:* also V44, V45,
V46 and V50 (12 rows); U18, U28, U30, U31, U36; the tool cases of V41 and V42; ~~the open row V51 stops the generator
step~~. *Delta check, 2026-12-19:* also V51 and U40 (25 rows counted with record pass 5's).

Entry: LR8 (LV2's exit met), on LV2's tree inside CS5. *Record pass 5:* V51 ruled before step 8. *Delta check
(V51, U40):* V51 is ruled; LV3 starts only once the `fleet/presentation` record is accepted and its standard-library
generator has landed in `fleet/` (record status and the generator's file and line recorded in the execution entry).

Steps:

1. Re-ground, at LV2's tree, `internal/handler/inventory.go` (the two tools' entries and the four entries after line
   400), `internal/handler/diagnostic_handlers.go` (`AnalyzeSystemLogs`, `UpdateConfig`, the lines the MADR cites at
   `:194-200,229-250,306-321`, and CS5's `source` filter and fleet-view tail)~~, the dashboard files and LR4's control
   client~~ (*amendment 2026-12-30, 0063 O17*); record each as held, moved or changed; record 0050-REPORT's state for Y2.
2. Write LV3's tests from the map, red.
3. `analyze_system_logs`: the `setLevel` input of A.3, calling LV2's dial function in process with surface `tool`;
   `server_id`'s description saying it filters the analysis only; the annotations no longer read-only; `levelChanges`
   in the JSON envelope before the analysis; `analysisError` and a result, not a tool error, when the analysis fails
   after targets were evaluated; `isError` by A.3's rule.
4. `update_config`: `logLevel` and `mcpLogLevel` as agent dials (`DEBUG`, `INFO`, `RESTORE`; the 900 s TTL); nothing
   written to the config file; the `LevelVar` set only through the dial function; the result one sentence and a JSON
   code block holding `levelChanges`; the other keys unchanged.
5. ~~The dashboard dial, in the dashboard process: one target per call, a level at or louder than the configured level,
   `TRACE` included, `ttlSeconds` 60 to 3600 required, `reason` required, or restore; through LR4's control client;
   the result's floors and `expiresAt` shown; in `dashboard_views_ext.go`, `dashboard_views_mid.go` and a new
   `cmd/mcp-server-magictools/dashboard_level_dial.go`, wired in `main.go`.~~ *Amendment 2026-12-30 (0063 O17):*
   moved to 0063's redesign, phase RD4, with this behaviour; not built here.
6. U2: 0046's `TestControlCredentialNotReachableFromTools` run over the handlers this phase changes, with its plant.
7. Y2: V6's and V11's tests on both trees.
8. *Record pass 5.* The input edges of both tools (V44); `readOnlyHint: false` and `idempotentHint: false` on both tools
   and `update_config`'s new description (V45); `update_config`'s level keys wired to V42's mutation and undo; the tool
   cases of a secondary instance (V41); the inventory generator, its tests and `TestInventoryMatchesGenerated` (V46), as
   V51 is ruled, the committed inventory regenerated by it. *Record pass 6:* the `levelChanges` entry's `rejected`
   outcome and `truncated` member (V36, V57, V58). *Delta check (V51, U40):* the generator is `fleet/presentation`'s;
   LV3 writes a root-module driver that hands every tool's Go input type to it (reflection over root-module types
   needs a root-module program, since no fleet package imports the root module, 0046 Y1), the `go generate`
   directive that runs the driver, the regenerated inventory, `TestInventoryMatchesGenerated` with its import case, and
   V36's rejected-entry case. The driver holds no schema derivation of its own.
9. *Record pass 5.* V50: LV2's and LV3's commits pushed together, after the outgoing-range read.

Files: `internal/handler/diagnostic_handlers.go`; `internal/handler/inventory.go` and the inventory tests (shared with
0044's P6, [Files shared outside 0046's table](#files-shared-outside-0046s-table));
~~`cmd/mcp-server-magictools/dashboard_views_ext.go`, `dashboard_views_mid.go`, `main.go`, and the new
`dashboard_level_dial.go`~~ (*amendment 2026-12-30, 0063 O17: no dashboard file, and no `main.go` edit, since LV3's
`main.go` line was the dial's wiring*); tests beside each; `scripts/plants/0047-lv3.json`; *record pass 5:* the generator's files,
named when V51 is ruled (*delta check:* the generator itself is `fleet/presentation`'s, under its own record; LV3 adds
the root-module driver of step 8 and its `go generate` directive, the driver's path recorded in the execution entry). Not
`internal/testsafety/live_service_isolation_test.go` (LV3's tests fall under CS5's rule, MADR K3).

Hosts: as LV2.

Exit: as above, on LV2's tree, with V6's and V11's tests green on both trees of Y2.

Stop rule: as above.

## Verification

- Per phase: the map's tests red, then green, on the three hosts; every plant `CAUGHT`; the new goroutine and timer
  tests at `-race -count=50` with `GOMAXPROCS=2` on the Linux machine and this macOS machine;
  `fleet_boundary_check.py`, `make check-records` and `make markdownlint` exit 0; `make lint` under three GOOS prints
  `0 issues.` for both modules.
- After LV1: 0046's S8 green over this record's DTOs; at CSSA's tag, row Y3's evidence.
- After LV2 and LV3: the whole suite on three hosts with race on Linux, on CS5's tree.
- The K4 read over the execution record at each phase's exit.

## Rollout

- LV1's DTOs and producer handling reach adopters only in CSSA's tag after CS3, which adopters require as a tag, never
  a `replace` or a workspace. A producer built on the tag accepts `cssa.logs.setLevel`; no collector sends it until
  CS5.
- LV2 and LV3 reach the MagicTools binary with CS5, through the S4 change's root `replace => ./fleet`. From that
  release, `update_config`'s `logLevel` and `mcpLogLevel` are agent dials that end, not persistent writes (MADR
  Consequences); the commit and the owner's release notes say so.
- Sub-servers that are not cut over keep the legacy `ORCHESTRATOR_LOG_LEVEL` and the legacy restart until their own
  adoptions (0046 Y10).

## Rollback

- LV1: before CSSA's tag, the owner reverts LV1's commit inside CS3. After the tag, the tag is never moved or deleted;
  a defect is fixed by a later patch tag with its own CHANGELOG entry.
- LV2 and LV3: ~~LV3 is reverted before LV2. Reverting LV3 restores today's `update_config` writes and drops
  `setLevel`, as section 6 states for the time before the dial function lands.~~ *Record pass 5 (U36, V50; defect 7):*
  LV2 and LV3 are reverted together, LV3's commit then LV2's, in one push. Reverting LV3 alone would leave the dial
  function in place while `update_config` writes the file, so an agent change would be audited as `surface: config`, a
  state section 6 does not describe; no rollback leaves it. 0046's Rollback reverts CS5 "as one
  commit"; with LV2 and LV3 committed as their own phases inside CS5, reverting CS5 reverts LV3, LV2 and CS5's own
  commits in that order (see [Follow-ups for review](#follow-ups-for-review), item 3).
- The dial table and every dial are volatile: a process restart ends them (row V20), so a rollback loses nothing
  durable. The audit events already written to the fleet log file stay.

## Completion Criteria

- Every decided row in the map is tested red then green, with its plant caught, or verified by the named record.
- LV0's checks pass; LR4's plumbing (LP1 to LP5, each red, green and with its plant caught) has landed in LV1, inside
  CS3, before CSSA's tag.
- LV1 has landed inside CS3 and CSSA's tag carries it, with row Y3's evidence.
- LV2 and LV3 have landed inside CS5, after the S4 change and CS4, with 0046's CS5 checks green on the same tree.
- ~~The MADR's follow-ups for the next review are recorded as not executed, with "no decided row" as the reason.~~
  *Record pass 5:* every follow-up is a MADR row; the decided ones are tested as mapped, V53 and V54 are recorded as out
  of scope, and no open row remains (the owner has ruled V43, V48, V51 and V52; *record pass 7:* and V60; *record pass 8:* V60 ruled, U48; and V63; *record pass 9:* ruled, U49).
- *Record pass 5:* LV2 and LV3 reached `main` in one push, with V50's read in LV3's execution entry.
- The status moves to `implemented` only when all of the above hold.

## Follow-ups for review

Not decided by this PLAN; for the owner or the PLAN's review.

1. **Shared files missing from 0046's and 0044's ownership tables.** `internal/config/config.go` and
   `internal/config/watcher.go` (0044's P6 file list names `internal/config/*`; LV2 writes both);
   `internal/handler/inventory.go` and its inventory tests (0044's P6 "the inventory files" and I5; LV3 writes them);
   `fleet/cssa/wire/**` and `fleet/cssa/internal/export/**` (0046's CS1 and CS2; LV1 writes them, inside CS3). Listed
   here in [Files shared outside 0046's table](#files-shared-outside-0046s-table); neither accepted PLAN is edited.
   *Delta check, 2026-12-19:* also `internal/client/lifecycle.go`, which 0046's table gives to P6, CS4 and CS5 only;
   LV2 now writes its legacy spawn's level read (MADR V43, U38).
2. ~~**LR4**, the collector-side plumbing.~~ **Closed** 2026-12-16 by the owner's ruling "In LV1, inside CS3
   (Recommended)" ([LR4, ruled](#lr4-ruled-the-collector-side-plumbing)).
3. **Rollback granularity.** 0046's PLAN reverts CS5 "as one commit"; this PLAN's LV2 and LV3 are phases the owner
   commits at their ends, inside CS5. Either CS5's rollback reads "as one unit, its LV commits included", or LV2 and
   LV3 are staged into CS5's one commit. This PLAN assumes the first. *Record pass 5:* U36 settles LV2 and LV3 against
   each other (one push, reverted together); the wording of 0046's CS5 rollback stays open for the owner.
4. *Record pass 5.* The four open MADR rows (V43, V48, V51, V52), each with options in the MADR; V52 blocks LV1 and so
   CSSA's tag. *Record pass 6:* V52 is decided. V43, V48 and V51 were ruled by the owner on 2026-12-19 and wait for the
   pass that records them; recording V43 adds `internal/client/lifecycle.go` to LV2's files (the legacy spawn reads
   the file value), and V51 makes LV3's generator step wait for a `fleet/presentation` record not yet written.
   *Delta check, 2026-12-19:* recorded (MADR U38 to U40); closed here. What stays for the owner: the
   `fleet/presentation` record itself, with its open question (jsonschema-go's inference or standard-library
   reflection), and ~~the MADR's item O4 (a co-presence rule on `producer_refused` no tag carries; the MADR's delta check
   bullet)~~ *(record pass 7, 2026-12-19: O4 closed by the owner's ruling U47, `replyKind`; what stays for the owner is
   the MADR's open row V60, a producer reply that fits neither kind)* *(record pass 8, 2026-12-19: V60 ruled, U48,
   `malformed`; what stays for the owner is the MADR's open row V63, the code a malformed reply gives)* *(record pass 9, 2026-12-19: V63 ruled, U49, 3010; no MADR row stays open for the owner)*.

## Execution record

Passes are numbered as they run: `Phase <name>, pass <n> (<date>)`, each with the commands, exit codes and output that
verify it, the plants' `CAUGHT` lines, and a dated deviation entry for every departure from this PLAN.

*Approved 2026-12-19 (owner: "Accept 0047; re-accept 0046 (Recommended)"). ~~Status stays `proposed` until LV0 starts.~~*

*Owner ruling, 2026-12-22: the owner selected "0047 LV0" to start now (among "HFSC P3, CSSA CS2, 0047 LV0"). That is
the `do phase LV0` that LR1 waits for; LR1 is met. The PLAN's status is `in-progress` from this date. Phase LV0 only; no
later phase starts on it.*

### Phase LV0, pass 1 (2026-12-22)

Read-only; scratch only. The only write is this entry, the dated ruling above, the status line and the LR1 and LR2 cells.
Other agents were building HFSC P3 and CSSA CS2 in the same tree; their files were read, none touched. Every scratch
script and output is in a session scratch directory (`mt-0047-lv0/`), outside the repository: `extract.py`,
`reground.py`, `y1_read.py`, `y1_drift.py`, `secdiff.py`, `k4_read.py`, `grepper.py`, and their `.out` files.

**Head.** `git rev-parse --short HEAD` printed `c43562c`; `git status --short --branch` printed `## main...origin/main`
and, besides the records below, no modified or untracked file under `cmd/`, `internal/`, `fleet/`, `go.mod` or
`go.sum` (`git status --short -- cmd internal fleet go.mod go.sum` printed nothing). Modified or untracked records at
the start: `docs/README.md` (modified), `0056-MADR`, `0056-PLAN` and `0057-MADR` (untracked). Head of the MADR's last
grounding passes: `83b75e4` (record pass 10), `a5da3f2` (passes 5 and 6), `f7aa23c` (the first grounding).

**Step 1: citations at `c43562c`.** Method: `extract.py` listed every `path:lines` citation in the 0047 MADR (104
occurrences, 83 distinct after merging repeats and the `server.go` and `mcp/server.go` spellings); `reground.py` took,
for each in-repo one, the cited block as it stood at the commit that grounded it (`f7aa23c`, `a5da3f2` or `83b75e4`,
chosen by the MADR region) and compared it with the same lines at `HEAD`, then searched `HEAD` for the block when it
differed. The module-cache citations were read by hand in the files at the pinned versions. Result: **held 79, moved 3,
changed 1, gone 0.**

| Citation (MADR rows) | Result |
| :--- | :--- |
| `internal/config/config.go`: 27, 175-188, 193-202, 214-216, 323-330, 333-344, 347-353, 382-383, 442-448, 556-570, 569-570, 681-712, 932-937, 1046-1048, 1048, 1063-1071, 1103, 1349-1351, 1368-1369, 1386-1397, 1438-1452 (grounding rows 1-6, 10, 15; K3; pass 5) | held, 21 of 21 |
| `internal/config/watcher.go`: 67-71, 88-102, 109-114, 174-190, 244-255, 259-329, 308-311 (rows 5, 6, 9; section 2; V5) | held, 7 of 7 |
| `internal/config/unknown_keys.go:44-50`; `internal/handler/sync_handlers.go:326-331`; `internal/handler/io_helpers.go:180-186`; `internal/client/sync_manager.go`: 31-32, 52, 68 | held, 6 of 6 |
| `cmd/mcp-server-magictools/main.go`: 227-237, 285, 402 | held, 3 of 3 |
| `internal/handler/handlers.go`: 161-169, 179-184 (rows 7, 8; section 2) | held, 2 of 2 |
| `internal/handler/diagnostic_handlers.go`: 194-200, 229-250, 270-312, 306-312, 314-319, 314-321 (the MADR's section 6 cites 314-319) | held, 6 of 6 |
| `internal/handler/inventory.go`: 135-170, 251-289, 253, 258, 401, 450, 483, 512, 513 (rows 10, 14; Y2) | held, 9 of 9 |
| `internal/logging/logging.go`: 143-157, 399-424 | held, 2 of 2 |
| `internal/client/lifecycle.go`: 292, 330 | held, 2 of 2 |
| `internal/client/lifecycle.go:767-779` (legacy spawn level, row 13), and `:776` (rows V43, U38; pass 5 grounding) | **moved** to 772-784 and 781; the block text is identical to `f7aa23c`'s and `a5da3f2`'s, 1 hit each |
| `internal/client/snapshot_helpers.go:138`; `fleet/diagnostics/redact.go:14-35`; `internal/ipc/ipc_unix.go:13-31`; `internal/ipc/ipc.go:29` | held, 4 of 4 |
| `fleet/go.mod:12` (pass 6: `jsonschema-go v0.4.3` is `// indirect` in the fleet module) | **changed** (finding F1): the line is `:7` at `HEAD`, and the `// indirect` is gone; it is a direct requirement. `a5da3f2` had it at `:8` and `83b75e4` at `:12` |
| `go.mod:82` (root, `jsonschema-go v0.4.3 // indirect`) | held |
| go-mcp-lib `go.mod:6` (requires `jsonschema-go v0.4.3` directly) | **moved** to `:8` in the `v0.1.0` that `fleet/go.mod:8` requires; `:6` in the two `v0.1.1` pseudo-versions in the module cache and in `v0.2.0`; the content holds in all four |
| `jsonschema-go v0.4.3` (`$GOMODCACHE`): `validate.go` 22-31, 149-153, 187-204, 256-294, 394-405, 490-520, 564; `resolve.go` 344-358; `schema.go` 131-132, 146-147, 380-390 | held, 11 of 11, each range's first lines read against the row's claim |
| go-sdk `v1.6.1` `mcp/server.go:1310-1322`; `v1.8.0` `mcp/server.go:1969-1976`, `1817-1830`, `2012` | held, 4 of 4 |
| go-mcp-lib `v0.1.0` `protocol/owned.go:3689` (`IoModelcontextprotocolLogLevel`) | held |

The PLAN's own grounding facts were read too: `AnalyzeSystemLogs` at `diagnostic_handlers.go:169`, `UpdateConfig` at
`:254`, `OnConfigReloaded` at `handlers.go:147`, `OnMCPLogLevelChanged` at `:180`, the call at `watcher.go:250`,
`SelfName` at `config.go:27`, `GetMCPLogLevel` at `:442`: all held. 313 files under `cmd`, `internal`, `fleet` and
`go.mod` changed between `83b75e4` and `HEAD` (`git diff --stat`); of the lines the MADR cites, only `lifecycle.go`
(five lines inserted between `:330` and `:767`) and `fleet/go.mod` differ.

*MCP pages* (the four pages record pass 10 quotes, each fetched again 2026-12-22, its quoted text compared): the
2026-07-28 changelog (major change 5, the sentence on `ping`, `logging/setLevel` and `notifications/roots/list_changed`
and "servers MUST NOT emit `notifications/message` for requests that did not include this field"; Deprecated item 1):
held. SEP-2575 (status Final; PR #2575; "`logging/setLevel`: Removed … There is no replacement RPC"; the per-request
`logLevel` field "If absent, the server MUST NOT send any log notifications for this request"; "servers MUST NOT infer
capabilities from prior requests"; the STDIO probe with `server/discover` and the fallback on `Unsupported protocol
version` or `Method not found`): held; the page does not show the merge date, so `gh api` read the pull request:
`merged_at` 2026-05-11, as the MADR says. The 2026-07-28 logging page ("at or above the requested level on the response
stream of that request, before the final response"; never on `subscriptions/listen`; −32602 for an unrecognised level;
the `logging` capability sentence; Deprecated, "at least twelve months", migrate to `stderr` or OpenTelemetry): held. The
2025-11-25 logging page (the `logging` capability sentence; "clients MAY send a `logging/setLevel` request"): held; "until
the next call" is the MADR's reading of that page's message-flow diagram, not a quoted sentence. All four: no `changed`.

*The scan* (row SL1's, grounding "MagicTools sends no MCP log level"): `git grep -n -E
'SetLoggingLevel|logging/setLevel|io\.modelcontextprotocol/logLevel'` over `cmd`, `internal` and `fleet` at `HEAD` printed
nothing, exit 1 (no match); the same scan over the working tree with untracked files, test files included, printed
nothing, exit 1. Control: `git grep -n LoggingMessageHandler HEAD -- internal/client/lifecycle.go` printed `:292`.
0 hits, as expected, with its control. Also read: `internal/client/lifecycle.go:330` is `c.Connect(connCtx, transport,
nil)`; `internal/logging/logging.go:399` begins `deliverMcpLog`, the bridge row L13 retires.

*Cross-record citations:* 0046's MADR, sections 2, 3, 5, 6 ("Transport", "Profile", "Methods", "Errors", "Log channel",
"Signaling" all present), 7, 8, 9, 14, appendix A.4, A.5, A.7 (the `Schema` rows at `:3154`, `:3156`), A.8, A.9, A.11,
and rows S13 (`pattern` note), S22, Y6, L14, X2, S19, L13, K3 (step 2's Y1 read lists the rest): held, except that
V65's "section 6's 'Manifests'" is in 0046's section 11 (`0046-MADR:2030`, the same section at `1d91b72`): **moved**
(finding F2). 0046's PLAN, Phase CS5, steps 2 and 3 (step 2: "the Badger log sink and the MCP log bridge retired (L13)";
step 3: "0047's LV2 and LV3 under 0047's PLAN"): held. 0044's rows K3, G3, F5, F6 and G14 exist; 0048's rows H1 and AF7
exist (H1: no WSL; `--need` on every host line); 0049's MADR `accepted`, its PLAN `in-progress`, build not landed (step
5); 0050-REPORT exists, status `complete`. Aside, outside this record: 0044 row G14 cites `fleet/go.mod:13` for go-sdk
`v1.8.0 // indirect`; at `HEAD` it is `:19`. It is 0044's to re-ground.

*Since the MADR's record pass 10, 0046's MADR has had its record passes 11 to 21 (2026-12-20 to 2026-12-22).* `y1_drift.py`
compared 0046's MADR at `83b75e4` with `HEAD` for every row Y1 lists: rows L2, S4, S8, S13, X2, Y2 and Y4 gained dated
annotations, and sections 2, 3, 5, 9, 10, 14, A.3 and A.7 changed (new rows S25 to S30, P8, R14, C5 to C9, X6 to X8, O8,
L22, L23, B5, B6; the dialect's `pattern` rules; a memory figure rename; the opt-in `hostcpu`). Read against this
record's decided rows, none is contradicted: A.4's three `pattern`s are `^[0-9a-f]{32}$` with `maxLength` 32, which
rows S26, S28, S29 and S30 admit (a leading `^`, a trailing `$`, no negated class, shortest match 32 within 32); this
record holds no negated class and no reliance on the `[REDACTED]` marker sentence that row L2's pass 14 struck.

**Step 2: Y1's read of 0046.** `y1_read.py <0047 MADR> <0046 MADR>` takes row Y1's outcome cell, drops its struck text,
and fails naming each section, appendix entry or row ID it lists that 0046's MADR lacks. Output at `HEAD`, exit 0:
`summary: 9 sections, 6 appendix entries, 56 row IDs, 0 missing`, plus 8 names that are not 0046 rows and are checked in
their own homes (CS4 and CS5: phase headings of 0046's PLAN; F5: 0044; U22, V27, V34, V41, V48: this record), all `ok`; 79 `ok` lines in
all. Plant (a scratch copy of 0046's MADR with row A15's first cell renamed to `A15-renamed`; this record and 0046's
PLAN copied beside it): exit 1, `FAIL row A15`, `summary: 9 sections, 6 appendix entries, 56 row IDs, 1 missing`. The
read then runs `python3 scripts/check_records.py --check-all`; see Checks, below.

**Step 3: Y2's state.** 0050-REPORT's removal has **not landed.** `internal/handler/inventory.go` at `HEAD` (and in the
working tree: `git diff --quiet HEAD -- internal/handler/inventory.go` exit 0) declares 18 tools. The two tools this
record changes: `analyze_system_logs` at `:135`, `update_config` at `:251`. The four tools the removal deletes:
`execute_pipeline` at `:401`, `validate_pipeline_step` at `:450`, `cross_server_quality_gate` at `:483`,
`generate_audit_report` at `:512` (its title at `:513`). Row Y2's citations hold. The removal is now 0056 (untracked
and `proposed` at the start; its D2 removes the same four tools, 18 to 14, and keeps the two); 0056 does not change
Y2's reading. Recorded for LV3.

**Step 4: LR4's state.** 0046's CS2 has **not landed.** At `HEAD`, `fleet/cssa/collect` does not exist, nor
`fleet/cssa/internal/export` nor `fleet/cssa/cssatest`; `fleet/cssa` holds CS1's packages (`wire`, `logs`, `metric`,
`query`, `redact`, `dashboard`, `runtimemetrics` with `hostcpu`, `internal/{core,ring,schema,state,window}`). Of LR4's
five items, none is exposed by `collect`. The only trace is the two method names, `MethodLogsSetLevel` and
`MethodControlSetLevel`, in `fleet/cssa/wire/dto.go:40-41` (A.4's DTOs, under CS1). `git grep -n -i -E 'setLevel'` over
`fleet`, `internal` and `cmd` at `HEAD` printed those two lines only. The working tree held no `collect` either when read
(another agent's 0046 CS2 pass 1 was being written; its PLAN entry was uncommitted). LV1 builds all five, as ruled.

**Step 5: neighbouring state at `HEAD`.**

* 0046: CS0 pass 1 (2026-12-20) and CS1 (passes 1 to 7 and a 2026-12-22 entry) landed; `HEAD`'s newest commits are
  CSSA's (`60251a5`, `65e97c7`, `c43562c`); CS2 in progress by another agent, nothing of it at `HEAD`; CS3 to CS6 not
  started.
  0046's PLAN `status` still reads `proposed` (2026-12-19) though CS0 and CS1 have run.
* 0044: PS, P1 and P2 landed (`83b75e4`, `5572349`, `3435ed2`); P3 in progress by another agent; **P6 and the S4
  change not landed**: the root `go.mod` has no `fleet` requirement and no `replace`.
* 0048: PLAN `implemented`. 0049: PLAN `in-progress`, its execution record "Not started"; **build not landed**: no
  production file reads `MCP_MAGIC_TOOLS_PIPE_NAME` (the name occurs in two fleet test helpers only); LR7 stays open.
* `CLAUDE.md`'s smoke-gate push rule: **not started** ("This requirement starts at the first commit whose gate passed on
  all three hosts … not yet started").
* `TestTestsIsolateFromLiveService`: **absent** (no Go file names it); 0044's P6 builds it.

**Step 6: K4's read.** `k4_read.py <PLAN>` reads this PLAN's execution record: every line that names the host runner
must name `--need`; no line may name the forbidden distro option; a pass block whose text says "adds" before a
Windows-only source file must hold a `--need windows` run line. LV0 writes no such file and runs no host runner, so the
read has nothing to find; its result and plants are under Checks, below.

**Findings** (each put to the owner; the stop rule of this phase names a `changed` citation). Neither contradicts a
decided row, and no row is amended here.

* **F1, `changed` and `moved`.** `fleet/go.mod:12` (pass 6 grounding, "`jsonschema-go` in the graph") is now `:7`, a
  direct requirement; row U44 ("Add jsonschema-go to fleet") made this the intended end state, and 0046's CS1 landed
  it. Also moved, content identical: `lifecycle.go:767-779` to `772-784` and `:776` to `:781` (cited at MADR `:362`,
  `:374`, `:766`, `:1203` twice; rows V43 and U38 read it), go-mcp-lib `go.mod:6` to `:8` under `v0.1.0`. Options: (1)
  *recommended:* one dated note in the MADR (a record-pass delta) that corrects the three line cites and annotates the
  fleet row "direct since 0046 CS1, row U44"; no row's outcome changes and the MADR stays `accepted`; cost: one small
  MADR edit by a record-pass agent, and the owner's re-accept rides the next approval. (2) Leave the MADR as it is; this
  entry carries the corrections and LV2 re-grounds `lifecycle.go` at its own entry; cost: stale lines stay in the MADR,
  and the phase's stop rule is waived for this case by the owner's word, recorded as a deviation. (3) Hold the
  correction for a larger record pass 11 that also takes F2; cost: LV0's exit stays blocked until that pass lands.
* **F2, `moved`.** Row V65 cites "section 6's 'Manifests'"; the paragraph is 0046's section 11 (`0046-MADR:2030`, the
  same section since `1d91b72`), a citation wrong when written. Its content supports V65 (a manifest's `groupBy`
  dimensions come from a descriptor). Options: (1) *recommended:* correct it in F1's note, "section 11"; cost: none
  beyond F1's note. (2) Leave it, with this entry as the record; cost: a reader looks for it in section 6. (3) Re-write
  row V65; cost: an amendment to a decided row for a section number, which is more than the error warrants.

Nothing else is a finding. No citation is `gone`.

**Exit status of the phase.** Every step recorded with its command and output; no `gone` citation; **one `changed`
citation (F1), so the exit criterion "no `changed` citation" is not met until the owner rules F1**; Y1's read passes with
its plant caught; LR4's state recorded.

*Resolved 2026-12-22:* F1 and F2 resolved by the owner's ruling, 2026-12-22, quoted: "One dated MADR note (Recommended)". The note is the MADR's "LV0 re-ground, 2026-12-22" entry, with the corrections annotated in place. LV0's exit criterion is met: no `changed` or `moved` citation remains uncorrected, no `gone` citation, and the owner's ruling is recorded. ~~Re-acceptance of the MADR rides the next approval.~~ *Done 2026-12-22 (owner: "Re-accept now (Recommended)"): the MADR's re-acceptance is recorded in its own dated entry of the same day.*

**Checks** (this macOS machine; no heavy run; each exit code captured before any filter).

* `python3 scripts/check_records.py --check-all` over the tree with this entry: exit 0.
* `npx --yes markdownlint-cli2@0.23.2` over the tree: exit 1, "Summary: 2 issues in 1 file", both in
  `0056-PLAN-remove-the-execute-pipeline-and-dag-orchestration.md` (`:30` MD040, `:139` MD043), the expected pair; none in
  a 0047 record. The same two, and no others, before this entry was written.
* K4's read over this execution record: exit 0, "K4 read: 1 pass block(s), 0 failure(s)". Two plants, each on a scratch
  copy of this PLAN, each exit 1: a scratch line naming the host runner with the forbidden distro option and no `--need`
  gave `FAIL line <n>: runner line without --need` and `FAIL line <n>: forbidden distro option`; a scratch
  `Phase LV9` pass that names a new Windows-only source file after the word "adds", with no `--need windows` run, gave
  `FAIL line <n>: '### Phase LV9, pass 1 (2099-01-01)'` and the reason, "no --need windows run". The read's first
  version flagged this entry's own wording ("adds no …", and the sentence describing the rule); it was corrected before
  the read above, and the entry was reworded to match.
* Y1's read and its plant: step 2. The scan and its control: step 1.

**Not done, and why.** No row was amended and no MADR touched (findings F1 and F2 wait for the owner). The pass-6
grounding's two spec citations (JSON Schema 2020-12 sections 6.4 and 7; OpenAPI 3.1's Discriminator Object) are not in
step 1's list and were not re-read. Nothing was staged or committed. `docs/README.md` was not edited: a row patch for the
0047 rows is in the session scratch directory (`readme_0047.patch`), for the coordinator.

### Deviation 1 (2026-12-22): the admission floor's home, from 0046's record pass 25

**Found.** 0046's CS2 part (a) pass 3 stopped on P2. No record said where the producer's admission floor applies, and
an exported log record below the floor already held a `seq` that would need a gap reason.

**Owner ruling, 2026-12-22, verbatim.** "Floor in logs.Handler". The option's stated cost was "changes the logs API and
pulls 0047 work forward".

**Decided, in the records.** 0046 rows P9 and P10 (its record pass 25), and this MADR's record pass 11, a dated note
with no row added. The floor in force is computed in `logs.Handler` from an engine-held `core.AdmissionFloor`.
0046's CS2 builds the pressure half and the composition with the handler's own `Level`. LV1 keeps the configured
floor (`InitialFloor`), the dial, `cssa.logs.setLevel` and `TestPressureComposesWithDial`.

**Changed in this PLAN.** LV1 step 1 (where the floor is; the exporter's package), step 4 (what LV1 writes into the
floor) and Files, each with a dated note. LV1's rows, map and exit are unchanged. No phase starts on this entry.

*Owner ruling, 2026-12-27, verbatim: "Approve 0047 LV1; CS3 pass 2 builds the rest (Recommended)". That is the `do
phase LV1` LV1 waits for; it runs inside 0046's CS3 pass 2. LV2 and LV3 do not start on it.*

### Phase LV1, pass 1 (2026-12-27)

**Verdict: built; not exited.** Every LV1 row is tested red, then green, with its plants caught; the exit waits for
the code review, the pre-push host runs, a ruling on deviation 1, and 0046's CS3 tag step (Y3's tag evidence). Nothing
staged or committed. Run inside 0046's CS3 pass 2 (its PLAN carries the shared gates and evidence path).

**Step 1, re-ground at CS3's tree (`5fa32a3` with CS3 pass 1).** `fleet/cssa/wire`: the method names at
`dto.go:40-41`; no A.1 or A.2 DTO yet; the A.4 document `schema/1/events/cssa.control.audit.json` (15 + 8 + 4
variants, `shutdown` in `cause`, the 32-hex `pattern`s), its payload type `ControlAudit` (`payload.go:61`) and A.4's
read in `scripts/check_catalog_schemas.py` were already built by 0046's CS1, so step 3's document needed no write; S8's
generator is `generator_test.go` (the `documents` table) and its transcription `appendix_test.go`. The exporter is
`fleet/cssa/export` (record pass 11): a collector request on the log session closed it (`conn.go`'s `readLoop`). The
floor is `core.AdmissionFloor` (pressure only, `core.go:160-172`), read by `logs.Handler.admits` (`logs.go:80`);
`InitialFloor` read, not applied (0046 P10). `collect`: `cssa.control.setLevel` answered 3010 (`methods.go:123-125`);
no relay request, open hook, cut-over state or control client; 0046's per-source status (`status.go`) has no
per-instance session state, so LP4 adds it. No parameter was missing; nothing outside the files below was needed but
the four noted under Deviations.

**Rows built, red first.**

| Row | Test | Where |
| :--- | :--- | :--- |
| Y3 (DTOs), V47's enum | `TestSchemasMatchAppendixA` over `SetLevelParams`, `SetLevelResult`, `LogsSetLevelParams`, `LogsSetLevelResult` (generated, committed, hashed) | `fleet/cssa/wire` |
| V13, U28 (LV1 case) | `TestProducerSetLevel` | `fleet/cssa/export` |
| V14, V15 (producer halves) | `TestDialLifecycle`: a wall-clock step of 2 h and of -3 h leaves the 60 s TTL running; expiry with the collector gone; the dial and its TTL kept across a log-session reconnect | `fleet/cssa/export` |
| V19 (producer half) | `TestDialNeverChangesRedaction` | `fleet/cssa/export` |
| V33, U13 (producer half) | `TestPressureOutranksDial` | `fleet/cssa/export` |
| 0046 P2 (dial cases) | `TestPressureComposesWithDial`: the log lane's high water with a DEBUG dial and a WARN configured floor, cssa.policy.changed and the reply reporting the floor in force; recovery after the dial ended (`warn`) and with it in force (`debug`) | `fleet/cssa/export` |
| V52, V63 and V65 (vector cells), SL3 (vector case), U41, U44, U22 | `TestControlAuditSchemaVectors`: `ParseSchema`; 45 valid instances and 1,045 plants through jsonschema-go, each failure a FAIL line; every one of the 27 variants live; named cases (a 31-hex and an upper-case `auditId`, `protocolVersion` undeclared, a malformed reply with and without `refusedCode` 3010 and with 3001, a malformed reply carrying a floor or lacking `priorAuditId`, `replyKind` `garbled`, `deferred` without `targetState`, a refusal carrying `toSeverity`, `shutdown` with and without `ttlSeconds`, `config` on `dashboard`); the payload type's members against the document; `scripts/check_catalog_schemas.py` exit 0 | `fleet/cssa/wire` |
| LP1, U21 | `TestControlSetLevelDispatch` | `fleet/cssa/collect` |
| LP2, V60 (LP2's raw reply) | `TestLogSessionRelayDeadline`: the 5 s timer armed before the request is written; a reply at 4 s returned; `result` and `error` both returned; no reply at 4.999 s, then at 5 s `ErrRelayFailed` and the session closed once | `fleet/cssa/collect` |
| LP3, U20 | `TestLogSessionOpenHookRunsFirst` | `fleet/cssa/collect` |
| LP4, U37 | `TestCutoverState` | `fleet/cssa/collect` |
| LP5 | `TestControlClientSetLevel` (and a reader session's call refused 3009) | `fleet/cssa/collect` |
| U46 | 0046's S24 test, built as `TestCatalogSchemasAdditive` (the map's `TestCatalogSchemasAdditiveSinceLastTag`), unchanged, green | `fleet/cssa/internal/schema` |

**Red.** `TestSchemasMatchAppendixA` before the documents were generated: "no committed document" for the four DTOs
and "the bundle holds 27 documents, want 31". The producer tests against pass 1's reader (the plant "LV1 red: no
cssa.logs.setLevel handling"): "--- FAIL: TestProducerSetLevel". Each other row's plant is its red (below).

**Built.**

* `fleet/cssa/wire/dto.go`: A.1's and A.2's four DTOs; four generated documents and the new schema hash.
* `fleet/cssa/internal/core/core.go`: `AdmissionFloor` gains the level floor (`SetLevel`, `Level`).
* `fleet/cssa/logs/logs.go`: the level floor is the engine's while it is set, the handler's own `Level` otherwise.
* `fleet/cssa/export/level.go` (new): the configured floor from `InitialFloor`, applied at `export.New`; the dial,
  its TTL a timer on the engine's clock from receipt that reverts with no message; the three forms of A.2 and 3005 with
  the floor kept for any other; replies with the three floors. `conn.go`: `respond`, and requests handed to the lane;
  `lane.go`: `onRequest`, and cssa.policy.changed's `admissionFloor` the floor in force; `export.go`: the levels,
  closed at the drain.
* `fleet/cssa/collect/level.go` (new): `SetControlFunc`, `ControlRequest`, `ControlFunc`, `ControlError`;
  `LogSession`, `LogSession.SetLevel`, `LogsReply`, `ErrRelayFailed`; `SetLogSessionOpenHook`, `LogSessionHook`;
  `Collector.LogSession`; `Cutover`. `control.go` (new): `DialControl`, `ControlClient.SetLevel`, `Close`,
  `ErrControlRefused`. `methods.go`, `conn.go`, `collect.go`, `credentials.go`: the dispatch, the response routing and
  the open hook's queue, the plumbing's state, the cut-over bits at mint, admission and revoke.

**Plants.** `scripts/plants/0047-lv1.json`, 35 cases, first gate run: `35/35 plants caught`. Second run: in 0046's
PLAN, "Phase CS3, pass 2", Gates.

**Deviations.**

1. *A.4's payload constructors (step 3, record pass 6).* Step 3 asks for A.4's Go payload type with optional members
   as pointers with `omitzero` and one constructor per live variant combination. CS1 built `ControlAudit` with
   `omitempty` members, a severity of 0 absent, and no constructors; S8's document-members case holds it to the
   document, and `Emit` refuses any shape the variants do not admit. This pass built neither the pointer form nor the
   constructors. For the owner, recommended first: (a) build the constructors in LV2, where the emitter that calls
   them is written (record pass 6's LV2 note already says "one constructor per A.4 variant"), keeping CS1's type (cost:
   a one-line amendment of step 3); (b) build them now, 45 constructors over CS1's type (cost: a large API surface
   before any caller); (c) convert `ControlAudit` to pointers and build them now (cost: a change to CS1's committed
   type and its test).
2. *Files.* Beyond LV1's list, this pass changed `fleet/cssa/export/floor_test.go` and `helpers_test.go` (the rig's
   configured floor, a write lock and a response channel on the fake collector), and `fleet/cssa/collect`'s
   `collect.go`, `conn.go`, `credentials.go` and `methods.go`, which `fleet/cssa/collect/**` covers.
3. *TestFloorRecordsNeedNoGap (0046 CS2).* Its rig sets the configured floor to DEBUG instead of the handler's level,
   since LV1 applies `InitialFloor`; no assertion changed.

**Not done.** Y3's tag evidence (`consumer-tagged` at CSSA's tag, S8 and V13 green there): at 0046's CS3 tag step.
The repeat-race run on the Linux machine: in the pre-push host run.

### Deviation 2 (2026-12-27): LV1 pass 1's deviation 1 ruled, MADR record pass 12

The owner ruled on pass 1's deviation 1, verbatim, "Write both now": option (b), A.4's constructors built now over 0046
CS1's `ControlAudit`, one per live variant combination, generated where the repository has a generator pattern. The
MADR's record pass 12 adds row U50 (the ruling, and the count settled at 41 with evidence); step 3's pointer form is
struck and annotated; the map gains U50. Files added to LV1's scope, all under `fleet/cssa/wire/**`:
`audit_gen_test.go` (the generator and `TestAuditConstructorsGenerated`), `audit_constructors.go` (generated),
`audit_constructors_table_test.go` (generated) and `audit_constructors_test.go` (`TestAuditConstructors`); U50's plants
join `scripts/plants/0047-lv1.json` when U50 lands (pass 2 below stopped first).

### Phase LV1, pass 2 (2026-12-27): row U50, the constructors

**Verdict: stopped by the stop rule (an unexpected state); nothing of U50 is in the tree.** Run inside 0046's CS3 pass
3 (its PLAN carries the shared gates). U50 was built, tested and planted on a scratch copy and is parked, with its
evidence, outside the tree (`<scratch>/cssa-cs3/p3/ruling5-parked/`); the owner's ruling below decides whether it
lands as built.

**The count (MADR U50).** `schema.Vectors` over the committed document builds 41 minimal valid instances (`…/valid`),
one per live combination; an independent Python read of the document (480 triples, every tag value, presence and
range per member; `<scratch>/cssa-cs3/p3/audit_combos.py`) finds the same 41, and the pairwise-only count is 41 too;
`TestControlAuditSchemaVectors`' 45 counts the 41 and 4 `tag-outside` vectors that land in a sibling `rejected`
combination; record pass 8's 54 is not reproducible (its tools and drafts were not kept) and no count of the
committed document gives it (per `cause` value 43, per full tag assignment 79).

**Built (parked).** A standard-library generator in `audit_gen_test.go`, on the pattern of
`fleet/hfsc/httpsrc/special_gen_test.go`: it reads the committed A.4 document, takes the live combinations from
`schema.Vectors`, and writes `audit_constructors.go`, 41 constructors (`NewAudit<Effect><Actor><Terms>`, a tag pinned
to one value set by the constructor, every other admitted member a parameter in `ControlAudit`'s field order, a
forbidden member never a parameter), and `audit_constructors_table_test.go`, 79 calls (one per value of each tag
parameter). Regenerate: `go test ./cssa/wire -run '^TestAuditConstructorsGenerated$' -count=1 -args -update-audit`.
`TestAuditConstructors` checks every call with optional members set and zero against jsonschema-go and an independent
per-variant check, removal (no member set beyond the required) and addition (no admitted member without a parameter),
the constructors' combinations against the live ones, and every valid vector (45) against a constructor.

**The stop.** On the tree, `TestAuditConstructors` printed 158 FAIL lines, both forms of all 79 calls, each "refused:
schema: payload invalid: member … outside its bounds" for `peerPid`, `refusedCode` or a severity at 0. Cause:
encoding/json/v2, the fleet's codec (0023), omits a member tagged `omitempty` only when its JSON value is empty (`null`,
`""`, `[]`, `{}`), never an integer 0, so CS1's `ControlAudit` (`fleet/cssa/wire/payload.go:61-81`) writes every unset
integer member (`requestedSeverity`, `fromSeverity`, `toSeverity`, `configuredSeverity`, `ttlSeconds`, `refusedCode`,
`peerPid`) as 0, which A.4's minimums refuse. Its comment "a severity of 0 is absent", and pass 1's deviation 1 ("a
severity of 0 absent"), hold only under encoding/json v1. Pre-existing since CS1; no code marshals `ControlAudit` yet
(LV2's emitter would be first). Changing CS1's type is what the ruling kept out, so the pass stopped. Seen on a
scratch copy with the seven integer tags changed to `omitzero` (fields and types unchanged): `TestAuditConstructors`,
`TestAuditConstructorsGenerated`, `TestControlAuditSchemaVectors` and `TestSchemasMatchAppendixA` pass ("41
constructors, 79 calls, 41 live combinations, 45 valid vectors"), and U50's five plants are caught there, 5/5: a
constructor emitting a wrong variant; a constructor dropping an optional member; an optional member set when not
given; a live combination left without a constructor; the generated file edited by hand
(`TestAuditConstructorsGenerated`).

**For the owner, recommended first.** (a) Change `ControlAudit`'s seven integer tags from `omitempty` to `omitzero`,
fields and types unchanged, and land U50 as parked (cost: a tag change to CS1's committed type, a dated note on U50;
S8's member check is unaffected; seen green on the scratch copy). (b) Convert `ControlAudit`'s optional members to
pointers with `omitzero` (deviation 1's option (c)) and regenerate (cost: CS1's type and its test change, every
constructor takes pointers). (c) Hold U50 and record the codec defect as a follow-up for LV2 (cost: CSSA's tag
publishes a payload type that cannot carry a valid event under the fleet's codec). Doing nothing is (c).

**Not done.** U50's files in the tree and its plants in `scripts/plants/0047-lv1.json` (both wait for the ruling).
LV1's own 35 plants and tests ran in 0046's CS3 pass 3 gates.

### Deviation 3 (2026-12-27): LV1 pass 2's stop ruled, MADR record pass 13

The owner ruled on pass 2's stop, verbatim, "Pointer members + omitzero" (option (b)), and authorized the pass,
"CS3 pass 4 (Recommended)". The MADR's record pass 13 amends U50 (the pointer form; "its fields unchanged" struck) and
0046's row S8 carries the type rule. Step 3's struck pointer form is annotated as built. Files added to LV1's scope:
`fleet/cssa/wire/payload.go` (CS1's `ControlAudit`, under 0046's S8 amendment; no caller outside `fleet/cssa/wire`'s
tests, and LV2's emitter is not yet written). Pass 3 below is LV1's third build pass, authorized by that word.

### Phase LV1, pass 3 (2026-12-27): row U50 and `ControlAudit`'s pointer form

**Verdict: built and green; U50 tested, its plants and the pointer form's caught on this macOS machine and natively on
the Windows laptop.** Run inside 0046's CS3 pass 4 (its PLAN carries the shared gates). Nothing staged or committed.

**Built.**

* `fleet/cssa/wire/payload.go`: `ControlAudit`'s fifteen optional members are pointers tagged `omitzero`
  (`*string`, `*int`, `*uint32`), `Truncated` a `[]string` tagged `omitzero`; the four required members unchanged; the
  comment "a severity of 0 is absent" replaced.
* `audit_gen_test.go` (the parked generator, adapted): a member's pointer is read from `ControlAudit`; a parameter the
  combination requires is a value and the constructor sets `new(param)` (a pinned tag `new("…")`); an optional one is
  the member's pointer, nil absent; the table passes `optionalPtr[T](opt, v)`. Regenerated `audit_constructors.go`
  (41 constructors) and `audit_constructors_table_test.go` (79 calls) with `-update-audit`.
* `audit_constructors_test.go`: `optionalPtr`; "zero" read as "nil"; `TestAuditConstructors`' per-call checks moved
  into `auditChecker`'s methods (golangci-lint's gocognit, 67 over 50; no assertion changed); 0046 S8's
  `TestControlAuditOptionalMembers` added.
* `scripts/plants/0047-lv1.json`: U50's five plants (anchors moved to the pointer form: the dropped optional member
  is now `reason`, a pointer; the member set when not given is `peerPid`) and three pointer-form plants; 43 cases.

**Tests.** `TestAuditConstructors`: "41 constructors, 79 calls, 41 live combinations, 45 valid vectors"
(`schema.Vectors` over the committed document); `TestAuditConstructorsGenerated`, `TestControlAuditOptionalMembers`
("4 required members, 15 optional members"), `TestControlAuditSchemaVectors` ("45 valid instances, 1045 plants") and
`TestSchemasMatchAppendixA` (its document-members case over the pointer types; the hash unchanged) pass, under `-race`
too; natively on the Windows laptop, `go test -count=1 -v ./cssa/wire` exit 0.

**Plants.** `8/8 plants caught` on this macOS machine (scratch copies) and on the Windows laptop. The pointer plant
`ttlSeconds` a plain `int` tagged `omitempty` (CS1's defect for one member) failed as: "FAIL ttlSeconds (TTLSeconds):
optional in the document, yet a int, whose zero value is encoded"; "FAIL an event with only its required members set
encodes [auditId cause surface target ttlSeconds], want [auditId cause surface target]"; and in
`TestAuditConstructors`, 144 lines such as "FAIL case 1 applied+dashboard-request+no-terms map[] optional=false:
refused: schema: payload invalid: member "ttlSeconds": outside its bounds (…"ttlSeconds":0…)". The full file in the
CS3 pass 4 gate: `43/43 plants caught`.

**Not planted.** `TestControlAuditOptionalMembers`' required-member-is-plain check and its zero-pointer-encoded
check: no plant compiles (a pointer `Target` breaks every constructor; no tag makes a set pointer at 0 absent under
encoding/json/v2).

**Not done.** The repeat-race run on the Linux machine: in the pre-push host run (no goroutine or timer test was
added). `fleet/CHANGELOG.md`'s `fleet/cssa/wire` bullet does not yet name the constructors or the pointer form (a
follow-up for CS3's tag step).
