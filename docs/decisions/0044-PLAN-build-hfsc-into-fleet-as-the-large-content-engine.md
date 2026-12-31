---
status: accepted
date: 2026-12-30
associated-madr: "0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md"
---

# Implement: build HFSC into fleet as the large-content engine, delivered by resource link

Associated MADR: [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
(`accepted` 2026-12-15, "Accept all; draft PLANs (Recommended)"; amended by its record passes 4 and 5 of 2026-12-15,
status still `accepted`). Row IDs (S, R, T, W, A, M, X, N, L, O, P, F, U, I, K, G) and section numbers are that record's.
Phase names P0, PS and P1 to P8 are the MADR's section 15 phases; P7 is dropped (MADR rows G2 and G6). The CSSA
phases CS0 to CS6 belong to
[0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)'s
PLAN, and LV0 to LV3 to
[0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md)'s;
this PLAN names them only to place its own phases against them.

Nothing here runs until the owner approves this PLAN and says `proceed`, `execute the plan` or `do phase N`.

**Accepted, 2026-12-15.** The owner ruled "Accept both (Recommended)": this PLAN is `accepted`, as is the MADR's
record pass 4. Each phase still waits for the owner's `do phase N`; the owner commits and cuts tags; Gate R
(go-mcp-lib 0024 accepted, `v0.2.0` tagged and pushed; *record pass 5, 2026-12-15:* and go-mcp-lib's pre-observation
hook record accepted, its release tagged and pushed; *record pass 5, second set:* that is go-mcp-lib `v0.2.0` carrying
both 0024 and `docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md`, or `v0.3.0` for G8 under 0025's H26
fallback) blocks P5.

**Draft revision, 2026-12-15.** This draft follows the MADR's record pass 4 (rows G1 to G6: x/text named, P7 dropped,
K3's Windows variables, go-mcp-lib 0024's O2 and O3) and fixes a review's PLAN findings: M7 among the rows waiting on
0024, with a stop rule; T12's plant; `route`'s `-32601` test; a shared-file ownership table; one engine-agnostic K2
case; `fleet/boundary_test.go` and the P6 files named; the live-service text and the smoke gate's routing and stop
rules; the departures from MADR section 15 annotated; P8 decoupled from P7; an integer progress token in P0's M12
check; 0046's and 0047's phase outlines cited. Replaced text is struck through, not deleted. The status stays
`proposed`.

*Record pass 4, 2026-12-15, second set.* Follows the MADR's second set of record pass 4 (go-mcp-lib 0024's O5 (a),
O6 (a), V47, V52, V53, V54; the standing live-service rule): G4's test on `transport.IO` over pipes and the HTTP pair,
not `transport.InMemory`; the budgets' both-peers rule and the source of `FrameBytes`, with MADR row G7 added
(`TestReaderFrameNotBelowSender`); the stop rule not firing on O5 (a) or O6 (a); the escaping scan counting `<`, `>`,
`&`, U+2028 and U+2029 at 6 bytes (M2, M6); K3 at fourteen variables, seven functions and nine helpers, with the
`APPDATA` plant; three files added to the ownership table. The status stays `proposed`.

**Amendment, 2026-12-15 (record pass 5).** ~~Waits for the owner's re-approval.~~ *Re-approved 2026-12-15:* the owner
ruled "Accept all, commit (Recommended)", subject to the coordinator's final delta check; the amendment, with its
second set below, is in force for execution. This PLAN is `accepted`; ~~the
amendment below changes it and is not in force for execution until the owner re-approves it.~~ The status stays
`accepted`. Replaced text is struck through, not deleted. It follows the MADR's record pass 5 (owner ruling of
2026-12-15 on P0's finding 1, "Ask go-mcp-lib for a hook", MADR row G8) and makes four factual fixes:

- G8 added to the map under P5, and to P5's rows and steps; Gate R, the prerequisites (Q9) and the cross-record order
  extended: P5 also waits for go-mcp-lib's pre-observation hook record to be accepted and its release tagged and
  pushed (`v0.2.0` or later, that record's open question); P0's finding 1 and the A20 map row annotated.
- Shared-file ownership: (i) 0046's CS4 also writes `cmd/mcp-server-magictools/main.go` (host logging at `:243-248`,
  the mmap ring's initialisation at `:245`); (ii) 0046's CS5 writes `internal/client/lifecycle.go` for L8 (child stderr,
  `:520-523`) and L20 (`MCP_LOG_FILE`, `:771`), not only its spawn variables (lines read at `4544c76`); (iii) the files of P6's file list that
  0046's CS4 or CS5 also writes are added (`proxy_postprocess_helpers.go`, `proxy_pipeline_helpers.go`,
  `proxy_handlers.go` with `proxy_service.go`, `internal/client/snapshot_helpers.go`, `internal/telemetry/*`,
  `internal/logging/*`), each with its writer phases; `internal/handler/diagnostic_handlers.go` belongs to 0046's
  table and the S4 change~~, not this one~~ (*second set:* listed here too, with no writer of this PLAN); (iv) the `fleet/go.mod` row's wording aligned with 0046's: no conflict.
- The MADR's state table: ~~157 rows, 153 decided (G8 added)~~ 158 rows, 154 decided (G8 added; G9 in the second set),
  4 out of scope, none open.

*Record pass 5, second set, 2026-12-15.* Follows the MADR's second set: go-mcp-lib's hook record is named,
`docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md`, and the owner's rulings of 2026-12-15 on its H02
("Declarative RedactMeta (Recommended)"), H26 ("Fold into v0.2.0 (Recommended)") and H12 ("Broker scrubs by value
(Recommended)") are applied:

- G8's map row, P5's step 2, Gate R, Q9, the cross-record dependency and order: `hfscmcp` registers the grant key with
  `RedactMeta` and reads it with `RedactedMeta`; Gate R needs go-mcp-lib `v0.2.0` carrying 0024 and 0025, or `v0.3.0`
  for G8 under H26's fallback. A20's wrapper plant is struck and A20 points at G8.
- G9 added to the map under P6, with the go-sdk decode-failure case added to A5's `TestGrantCanaryAbsent` and the scrub
  disabled as its plant; P6's rows and steps carry it.
- Shared-file ownership: 0047's LV2 and LV3 added as writers of `cmd/mcp-server-magictools/main.go`, matching 0046's
  PLAN; `internal/handler/diagnostic_handlers.go` listed with 0046's writers; the two tables compared file by file and
  agree.

**Amendment, 2026-12-17 (record pass 6).** Factual re-ground at `753abd4`. No decided row changes. Replaced text is
struck through, not deleted. The status stays `accepted`.

- Code since P0's `8418c2a` is `CLAUDE.md` only, and that diff starts at line 131, so `CLAUDE.md:30-48` still holds.
  Sampled production cites (`lifecycle.go:292-308`, `:771`, `:821-854`; `registry.go:57,99,141`; `dispatch.go:22,110,139`;
  `main.go:520-536`; `telemetry.go:54-57`) still match. `fleet/` still has no `hfsc/` and no `internal/`.
- Q5 and Q9: go-mcp-lib's 0024 and 0025 are `accepted`, not tagged. ~~0024's Phase 1 has not started;~~ 0025's execution
  record is "Not started." ~~`mcp.ResourceError` and~~ `RedactMeta` ~~are~~ *is* absent. Gate R is unchanged. *Record
  pass 7, 2026-12-18:* stale by 2026-12-18. At go-mcp-lib's `main` `ee7a367` (equal to `origin/main`, in no tag),
  0024's execution record has Phases 0 to 2 done and Phase 3 "has not exited" (its PLAN `:849-863`);
  `mcp.ResourceError` exists (`mcp/resource_error.go:24`, added in `478b2e5`), as does `transport.StdioWithLimits`
  (`transport/transport.go:33`). Both ship only when `v0.2.0` is tagged. `RedactMeta` is still absent (0025 not
  started). Gate R is unchanged.
- 0046's PLAN exists and is `accepted`. 0047's PLAN exists and is `proposed` (2026-12-16), not approved. The sentence
  that neither PLAN exists is struck below.
- P1 extends `fleet/doc.go`'s package list when `fleet/hfsc` exists. PS does not: it adds only `fleet/internal/`.
- Work that is unblocked is PS, then P1 to P4. P5 waits on Gate R. P6 waits on the S4 record, ~~which is still
  unwritten~~ *record pass 7, 2026-12-18:* which is written:
  [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md)
  and its PLAN, both `proposed`.

**Amendment, 2026-12-18 (record pass 7).** Four owner rulings of 2026-12-18 on Phase PS, and three stale lines
fixed. Replaced text is struck through, not deleted. The status stays `accepted`. The MADR carries the matching record
pass 7 (row G10 added; rows W7, P9 and L6 annotated).

- **Fuzz host** (PS deviation 2), verbatim: "On the Linux machine". `FuzzHello` and `FuzzAuth` each run their full
  10 minutes on the Linux machine through `run-on-host --need linux --no-wsl`, not on this macOS machine. PS's Hosts
  line and the fuzz line in [Hosts and heavy runs](#hosts-and-heavy-runs) are annotated; the dated entry is in the
  execution record.
- **Admission queue** (PS deviation 3), verbatim: "Implement the queue in PS now (Recommended)". PS supports a
  non-zero `Queue` before it exits (MADR row G10). G10 is added to the map under PS and to PS's rows and steps; P9's
  map row gains a queued listener; `ErrQueue` and `TestQueueRefused` are removed. 0046's CS2 then configures CSSA's
  values and edits nothing under `fleet/internal/`.
- **Plant L6**, verbatim: "Write the plant as mapped (Recommended)". PS's next pass builds L6's plant exactly as the
  map's L6 row describes. Pass 2's startup-failure plant does not count for L6.
- **Commits**, verbatim: "Records first, PS code when PS passes (Recommended)", that is: "Fix the stale PS lines,
  commit the records on your word, and commit the PS code only once PS exits its gates." The records are committed on
  the owner's word; the PS code (`fleet/internal/**`, `fleet/boundary_test.go`, `fleet/go.mod`, `fleet/go.sum`,
  `scripts/fleet_boundary_check.py`, `scripts/plants/0044-ps.json`) is committed only after PS's exit holds.
- **Stale lines fixed.** Pass 6's Q5/Q9 line (`mcp.ResourceError` now exists on go-mcp-lib `main` `ee7a367`,
  untagged) and its "S4 record is still unwritten" line, above; `docs/README.md`'s "PS not started".
- **State table:** 159 rows, 155 decided (G10 added), 4 out of scope, none open.

**Amendment, 2026-12-22 (record pass 12).** The owner's rulings of 2026-12-22 on Phase P3's "Follow-ups P3 must
decide", verbatim: "Export ErrInvalid (Recommended)", "Decode zeroes the target (Recommended)" and "Allow 0 only with eof
(Recommended)"; with them, "do phase P3". The MADR carries the matching record pass 12 (rows G15, G16 and G17 added,
decided; section 3, section 8 and Appendix A.3 amended). G15 to G17 are added to the map under P3 and to P3's rows; the
files each ruling needs are added to P3's file list by a dated note there. The status stays `accepted`.

**Amendment, 2026-12-22 (record pass 13).** The owner's rulings of 2026-12-22 on Phase P3 pass 1's four open cases,
verbatim: "Export Store.RunDir() (Recommended)", "Engine spool API (Recommended)", "Abort, then begin again
(Recommended)" and "Configurable, no default". The MADR carries the matching record pass 13 (rows G18 to G21 added,
decided; sections 3, 6 and 7 amended; row T13 annotated). G18 to G21 are added to the map under P3 and to P3's rows;
T2, T3, T14 and T18 are annotated, since their tests now exercise the engine's spool API in `fleet/hfsc`; the engine
files the rulings need join P3's file list by a dated note there. The status stays `accepted`.

**Amendment, 2026-12-22 (record pass 15).** The owner's rulings of 2026-12-22 on Phase P3 pass 3, verbatim: "Pass 3:
add the tests (Recommended)", "Broker reads the Store's policies (Recommended)" and "Fix in the engine (Recommended)".
The MADR carries the matching record pass 15 (section 3 gains `(*Store).Policies()`; G23 amended; G22 to G25's test
cells filled; row S18 added, decided; S6 annotated). G22 to G25 (record pass 14) and S18 are added to the map; S18
joins P1's rows by a dated P1 amendment in Phase P1, and its fix and tests are built in P3 pass 4; G22 to G25 join P3's
rows. The status stays `accepted`.

**Amendment, 2026-12-22 (record pass 16).** The owner's rulings of 2026-12-22 on the P3 code review, verbatim: "Pass
5: all five (Recommended)" and "Windows plant + reconnect (Recommended)". The MADR carries the matching record pass 16
(rows G26 to G31 added, decided; rows A4, T3 and T9 annotated; dated notes in sections 3 and 7). G26 to G31 are added
to the map and to P3's rows; A4's, T3's and T9's map rows are annotated; the files the rulings need join P3's file list
by a dated note there. The pass that builds them is Phase P3 pass 5, a deviation recorded in the execution record. The
status stays `accepted`.

**Amendment, 2026-12-22 (record pass 17).** The owner's ruling of 2026-12-22 on the pass 5 delta review, verbatim:
"Pass 6: fix it (Recommended)". The MADR carries the matching record pass 17 (rows G32 and G33 added, decided; rows T17
and G30 annotated). G32 and G33 are added to the map and to P3's rows; T17's and G30's map rows are annotated; the
files are pass 5's, named by a dated note in P3's file list. The pass that builds them is Phase P3 pass 6, a deviation
recorded in the execution record. The status stays `accepted`.

**Amendment, 2026-12-22 (record pass 19).** The owner's ruling of 2026-12-22 on the pass 6 delta review's open question, verbatim: "Re-check at expiry". The MADR carries the matching record pass 19 (row G43 added, decided; rows G32 and T17 annotated). G43 is added to the map and to P3's rows; G32's and T17's map rows are annotated; the files are pass 5's and 6's, named by a dated note in P3's file list. The pass that builds it is Phase P3 pass 7, a deviation recorded in the execution record. The status stays `accepted`.

## Goal

- `fleet/hfsc/...` and `fleet/internal/{ipc,frame,handshake}` exist in the nested module
  `github.com/maccavelli/mcp-server-magictools/fleet`, as specified in sections 2 to 13 and Appendix A of the MADR.
- Every decided row of the MADR's state table is pinned by its named test, and each test was first seen to fail on a
  planted defect in a scratch copy.
- `fleet/vX.Y.Z` (`fleet/v0.3.0`, or `fleet/v0.4.0` if 0046's tag is cut first; K2) is published with the HFSC
  packages after P5.
- MagicTools brokers HFSC (P6) inside the one S4 change of row K1. The legacy logging-tunnel carrier, its registry, its
  sweep, its counters, its dashboard cards and the legacy `artifacts` directory are gone.
- The MADR's state table has ~~155 rows: **151 decided**~~ ~~156 rows: **152 decided**~~ ~~157 rows: **153 decided**~~
  ~~158 rows: **154 decided**~~ ~~159 rows: **155 decided**~~ 162 rows: **158 decided** (*record pass 4, 2026-12-15:*
  G7 added; *record pass 5, 2026-12-15:* G8 added; *second set:* G9 added; *record pass 7, 2026-12-18:* G10 added;
  *record pass 8, 2026-12-19:* G11, G12 and G13 added), 4 out of scope (M10, F8, U1, G6), none open. Every one of the
  ~~151~~ ~~152~~ ~~153~~ ~~154~~ ~~155~~ 158 appears in [Rows-to-tests map](#rows-to-tests-map). (Record pass 4 added
  G1 to G5 and G7, decided, and G6, out of scope; before it the table had 149 rows, 146 decided. Record pass 5 added G8
  and G9, decided. Record pass 7 added G10, decided. Record pass 8 added G11 to G13, decided.)

## Scope

In scope, by phase (each phase's file list is in its section):

| Phase | Content | Decided rows whose test it first writes |
| :--- | :--- | :--- |
| P0 | Re-ground every cited line; go-mcp-lib checks A1, A20, M12; emitter census; jsonschema-go check; trace level (A5); state of 0025, 0049 and 0050-REPORT | 0 (read-only; gates A1, A20, M12, whose tests P5 writes) |
| PS | `fleet/internal/{ipc,frame,handshake}`; the module's boundary tests; *record pass 8, 2026-12-19:* go-winio `v0.6.4` in both modules, fleet's `x/sync` at `v0.25.0`, and the root `internal/ipc` seam and its Windows test | ~~16~~ ~~17 (with G10, *record pass 7, 2026-12-18*)~~ 20 (with G11, G12 and G13, *record pass 8, 2026-12-19*) |
| P1 | `fleet/hfsc` engine | 35 (with G1) |
| P2 | `fleet/hfsc/wire` | 3 |
| P3 | `fleet/hfsc/broker`, `fleet/hfsc/remote` | 22 (with G2) |
| P4 | `fleet/hfsc/media`, `fleet/hfsc/httpsrc` | 15 |
| Gate R | go-mcp-lib's v0.2.0 record (Q5) accepted, `v0.2.0` tagged and pushed (F7), with its rulings O2 and O3 as the MADR's rows G4 and G5 assume; *record pass 5, 2026-12-15 (G8):* and go-mcp-lib's pre-observation hook record (Q9) accepted, with the release carrying the hook tagged and pushed (`v0.2.0` or later; *second set:* `v0.2.0` carrying 0024 and 0025, or `v0.3.0` for G8 under 0025's H26 fallback); outside this PLAN | 0 |
| P5 | `fleet/hfsc/hfscmcp`, `fleet/hfsc/hfsctest` contract; the fleet tag | ~~30 (with G4, G5)~~ ~~31 (with G4, G5 and G7; *record pass 4, 2026-12-15*)~~ 32 (with G4, G5, G7 and G8; *record pass 5, 2026-12-15*) |
| P6 | MagicTools broker, inside the S4 change (K1) | ~~26 (with G3; K1, U8 and I4 partly verified by another record)~~ 27 (with G3 and G9, *record pass 5, second set, 2026-12-15*; K1, U8 and I4 partly verified by another record) |
| Every phase, or the S4 change | P12, F5, K4 checked at each phase's exit; L8 verified by the S4 record | 4 |
| ~~P7~~ | ~~Read grants and `hfsc.route`~~ dropped (MADR rows G2, G6, owner ruling 2026-12-15); `route` returning `-32601` is tested in P3 (G2) | 0 |
| P8 | Second-account native runs and benchmarks | 0 (finishes A18 and L5) |
| P9 | *MADR record pass 32, 2026-12-24:* view lifecycle in `fleet/hfsc`: `Extend` and `Revoke` as they meet derived publications. ~~**Proposed**: waits on the owner's rulings on G81 to G83 and on approval of this phase~~ *MADR record pass 33, 2026-12-24:* G81 to G83 decided; ~~**proposed**, waiting on the owner's approval of this phase~~ *2026-12-24:* **in progress** (owner, verbatim: "Build HFSC P9 (view lifecycle)") | ~~0 now (G81 to G83 are open); up to 3 once ruled~~ ~~3 (G81, G82, G83)~~ *MADR record pass 34, 2026-12-24:* 4 (G81, G82, G83, G84) |

The counts add to ~~151~~ ~~152~~ ~~153~~ ~~154~~ ~~155~~ 158 (*record pass 4, 2026-12-15*; *record pass 5, 2026-12-15:*
G8; *second set:* G9; *record pass 7, 2026-12-18:* G10; *record pass 8, 2026-12-19:* G11, G12, G13). A row split across phases (S14, A13, A18, L5, W1, F2, L1,
L3, G1; *record pass 4, 2026-12-15:* G7, P5 then P6) is counted where its test is first written; the map names every
phase it touches.

Out of scope:

- Rows M10, F8, U1 and G6, which the MADR rules out of scope. G6 is read grants between sub-servers, `hfsc.route`
  routing and `attach` beyond `hfsc/1`: deferred by the owner (2026-12-15, "Defer to its own pair (Recommended)") to a
  later greenfield MADR and PLAN. Phase P7 is therefore dropped from this PLAN.
- The S4 record's own work: MagicTools' runtime migration, the root `go.mod` `require` and `replace`, the amendment of
  0048's B3 (`root-not-requiring-fleet`) and the release check (F5, L8, P12's root half). P6 lands inside that change
  but this PLAN does not write those parts.
- go-mcp-lib's `docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md` and its
  tag (F7). This repository never edits go-mcp-lib.
- 0046's CS0 to CS6, 0047's LV0 to LV3, and 0025's Phases 6 to 8, which run under their own PLANs.
- duckduckgo (F8). Its contract is pinned here by a fake producer only (row P2).
- Any edit to a MADR. A discovered need goes to the owner as a deviation (see [Stop rules](#stop-rules)).

## Grounding Reference

Drafted on 2026-12-15 against this repository's `main` at `36010d3` (two commits ahead of `origin/main`, tree clean) and
go-mcp-lib's `main` at `23c8bca`. The MADR's lines were last re-grounded at `f7aa23c` (record pass 2) and, for the lines
rows K1 and K3 cite, at `69f0985` (record pass 3). This PLAN re-reads nothing itself; Phase P0 re-grounds every cited
line at the head it starts from.

Facts this PLAN rests on, read at `36010d3`:

- `fleet/` holds `diagnostics`, `orchestrator`, `recall`, `stdio`, `doc.go`, `CHANGELOG.md`, `go.mod`, `go.sum`; no
  `hfsc/` and no `internal/`.
- `scripts/fleet_boundary_check.py` has 12 cases (`module-path` to `fleet-go-line`), takes `--root` and `--case`, and
  has no `--version` option and no CHANGELOG case for another engine's packages.
- `scripts/plant.py` runs one plant per case from a JSON case file in a scratch copy and prints `CAUGHT` or `FAIL`.
- The `Makefile` has no pre-add target (`check-records`, `markdownlint`, `test`, `race`, `fmt`, `vet`, `lint`,
  `smoke-gate` among others), and this repository's `CLAUDE.md` says no pre-add command is defined.
- The MADR's state table: ~~149 rows, 146 decided, 3 out of scope~~ ~~155 rows after record pass 4, 151 decided~~ 156
  rows after record pass 4 (with G7, 2026-12-15), 152 decided, 4 out of scope, 0 open (counted by a Python read of the
  table's ID and Outcome cells). *Record pass 5, 2026-12-15:* ~~157 rows, 153 decided (G8 added)~~ 158 rows, 154 decided (G8 and G9 added), 4 out of
  scope, 0 open, counted the same way at `4544c76` plus this pass. *Record pass 7, 2026-12-18:* 159 rows, 155 decided
  (G10 added), 4 out of scope, 0 open, counted the same way over the working tree's MADR after that pass.
- *Record pass 4 facts:* root `go.mod:32` requires `golang.org/x/text v0.44.0`; `fleet/go.mod:17` lists `golang.org/x/text
  v0.14.0 // indirect`; go-mcp-lib's `ServerSession.NotifyProgress` takes `progressToken string` (`mcp/session.go:32`),
  and `NotifyProgressWithParams` (`mcp/session.go:48-49`) "supports canonical string and numeric progress tokens".

## Prerequisites

| ID | Prerequisite | Needed before | State at drafting |
| :--- | :--- | :--- | :--- |
| Q1 | This PLAN approved, and the owner says `proceed` or `do phase P0` | P0 | not yet |
| Q2 | 0048 implemented, `fleet/v0.2.0` published (P11) | PS | met (0048 PLAN `implemented`) |
| Q3 | P0's go-mcp-lib checks A1, A20 and M12 pass | PS | not yet run |
| Q4 | The owner's ruling on the NFC dependency (see [NFC dependency, ruled](#nfc-dependency-ruled)) | P1 | met: ruled 2026-12-15, "Name x/text (Recommended)" (MADR row G1) |
| Q5 | go-mcp-lib's `docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md` accepted, core `v0.2.0` tagged and pushed (F7; Gate R), carrying its rulings O2 and O3 as the MADR's rows G4 and G5 assume | P5 | ~~being amended in go-mcp-lib with O2 and O3~~ *record pass 6, 2026-12-17:* `accepted`; Phase 1 not started; `v0.2.0` not tagged. The gate is unchanged |
| Q6 | The S4 record (MADR and PLAN) accepted and approved; it carries the runtime migration, the root `require` and `replace`, B3's amendment and the release check (K1, F5) | P6 | ~~not yet written~~ *2026-12-17:* [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md) and its PLAN, both `proposed`; row W1 open. The gate is unchanged |
| Q7 | 0049's build landed, for Windows primary-bind tests (K3) | P6's Windows primary-bind runs; until then they skip naming 0049 | 0049 PLAN `in-progress` |
| ~~Q8~~ | ~~An amendment to the MADR adding P7's rows, accepted~~ Withdrawn 2026-12-15: P7 is dropped (MADR rows G2, G6) | — | — |
| Q9 | *Record pass 5, 2026-12-15 (MADR row G8; section 15, prerequisite 8):* go-mcp-lib's pre-observation hook record accepted, and the release carrying the hook (`v0.2.0` or later, that record's open question) tagged and pushed (Gate R). *Record pass 5, second set, 2026-12-15:* the record is go-mcp-lib's `docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md`; by its H26 ruling, "Fold into v0.2.0 (Recommended)", the release is `v0.2.0`, carrying 0024 and 0025 (four new names in total), tagged and pushed; fallback: if 0025's build stops, 0024 tags alone and the hook moves to `v0.3.0`, which Gate R then needs for G8 | P5 | ~~being drafted in go-mcp-lib; file name not fixed~~ *second set:* named; `proposed` when read on 2026-12-15, with its H02, H26 and H12 ruled by the owner that day; not tagged. *Record pass 6, 2026-12-17:* `accepted`; execution record "Not started"; not tagged. The gate is unchanged |

### NFC dependency, ruled

*Ruled 2026-12-15.* This was the PLAN's open item: Appendix A.1 requires the display `name` to be "NFC-normalized"
(rows X10, A.1), NFC is not in the Go standard library, and section 2 named no module for it. The owner chose
"Name x/text (Recommended)" (MADR row G1): `golang.org/x/text/unicode/norm` is named in section 2 and row F2, a direct
requirement of `fleet/go.mod` from P1 at the root's version (`v0.44.0` at `36010d3`), never above it, imported by
`hfsc` only. Origin-derived names are normalized; host-supplied names are checked with `norm.NFC.IsNormalString`. L3's
allowlist and `TestRequirementsNotAboveRoot` cover it. ~~The other two options (reject non-NFC names; drop NFC) were
not chosen.~~

### Cross-record dependencies on go-mcp-lib's v0.2.0 record

go-mcp-lib's `docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md` (~~`proposed`,
being amended~~ *record pass 6, 2026-12-17:* `accepted`, Phase 1 not started, `v0.2.0` not tagged) releases `ImageResult` and `ResourceLinkResult`, which are on go-mcp-lib's `main` since `2773211` and in
no tag, as core `v0.2.0`. P5 moves only `fleet/go.mod`'s go-mcp-lib requirement to `v0.2.0`. The root `go.mod` does
not require go-mcp-lib today; its requirement arrives with the S4 change (K1).

~~That record has two open rows that rows of this PLAN depend on (its V08 and V22).~~ *Ruled 2026-12-15* in that
record, and recorded in the MADR as rows G4 and G5:

- **Its O2, "Lift the bound"** (MADR row G4). go-mcp-lib's 4 MiB codec bound on whole results and resource reads, on
  encode and decode, is lifted so that the frame size governs; it ships in `v0.2.0`. Section 10's `readMax` formula and
  budgets follow `FrameBytes`, explicit up to 16 MiB. Dependent rows: M2, M3, M5 (reads within and over the budget,
  parts), **M7** (`hfsc_export`'s budget, MADR:1346 and the amendment table's export-budget row, MADR:2327, at
  `36010d3`), M8 and F7 (the inline `mcp.ImageResult`), P3 (the budgets in `TestDefaultsMatchRecord`), and G4's own
  `TestBudgetsFollowFrameBytes`. *Record pass 4, 2026-12-15 (MADR section 10 and row G7; 0024 V47, V52, V53, V54):*
  the budgets hold above 4 MiB only when the reader's `FrameBytes`, and on HTTP server-sent events its `EventBytes`,
  are raised on both peers (a message over the receiver's frame ends the receiver's session, V47). The reader is the
  host, or MagicTools' Command client for a child's inline results. go-mcp-lib has no `FrameBytes` getter, so
  MagicTools configures the value and passes it to its server `Limits`, each Command client's `Limits` and `hfscmcp`'s
  options; a sub-server raises its frame through 0024's new Stdio constructor taking `*Limits` (V53).
  `transport.InMemory` stays at 4 MiB (V52), so G4's test runs over `transport.IO` pipes and the HTTP pair. An
  over-frame request or notification returns `ErrResourceLimit` (V54). G7 pins the rule that a reader frame smaller
  than the sender's is never configured.
- **Its O3, "Add mcp.ResourceError(uri) (Recommended)"** (MADR row G5). go-mcp-lib adds a constructor emitting `-32602`
  with `data: {"uri"}`, so no go-sdk error type is needed here (P12). Dependent rows: M9 and A6 (`-32602` with
  `data: {"uri": …}`, section 10 and Appendix A.4).

**Stop rule (MADR section 15, prerequisite 6).** At Gate R the coordinator reads 0024 as accepted and the `v0.2.0` tree,
and checks both assumptions: the codec bound on whole results and resource reads is the frame on encode and decode, and
`mcp.ResourceError(uri)` exists and emits `-32602` with `data` exactly `{"uri"}`. If 0024's final design differs from
what rows M2, M3, M5, M7, M8, F7, P3, A6, M9, G4 or G5 assume, P5 stops until the MADR is amended and this PLAN
re-approved. *Record pass 4, 2026-12-15:* 0024's O5 (a), the frame governing with a fixed 64 MiB construction ceiling
(above the 16 MiB explicit frame the budgets reach), and its O6 (a), refusing an inbound frame of more than 2,097,152
JSON values (an HFSC read, result or manifest carries a few dozen), meet the first assumption, so the rule does not
fire on them (MADR section 10 and section 15, prerequisite 6).

### Cross-record dependency on go-mcp-lib's pre-observation hook record

*Record pass 5, 2026-12-15 (MADR row G8; section 15, prerequisite 8).* P0 (pass 1, finding 1) found that go-mcp-lib's
`Observation`, `Authorize` and `Admission` layers run before the tool handler and see the grant in request `_meta`,
and that the server takes one `Observation` layer (`mcp/middleware.go:144,154` at `v0.1.0`). The owner ruled "Ask
go-mcp-lib for a hook": go-mcp-lib adds a pre-observation hook, or allows several `Observation` layers, under its own
record, which is being drafted; its file name is not fixed, so this PLAN calls it "go-mcp-lib's pre-observation hook
record". `hfscmcp` strips the grant from every layer's view through that hook, and the tool's delivery path still
receives it (A1). P5 waits for that record to be accepted and for the release carrying the hook to be tagged and
pushed (Q9, Gate R). Whether that release is `v0.2.0` or a later tag is that record's open question; P5's entry moves
`fleet/go.mod` to the tag that carries both 0024's changes and the hook. If the hook as tagged cannot hide the grant
from a layer, P5 stops and G8 reopens.

*Record pass 5, second set, 2026-12-15 (MADR rows G8, G9).* The record is go-mcp-lib's
`docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md`. The owner's rulings of 2026-12-15 on it, quoted:

- **Its H02, "Declarative RedactMeta (Recommended)".** go-mcp-lib adds `(*Server).RedactMeta(keys ...string) error`;
  registered `_meta` keys are stripped before every layer (`Observation`, `Authorize`, `Admission`) and before logs, and
  a handler reads them through `RedactedMeta(ctx, key) (jsontext.Value, bool)`. `hfscmcp` registers
  `io.github.maccavelli/hfscGrant` with `RedactMeta` and its delivery path reads the grant with `RedactedMeta`; it no
  longer extracts the grant into a context value of its own (MADR G8, A20).
- **Its H26, "Fold into v0.2.0 (Recommended)".** The hook ships in go-mcp-lib `v0.2.0` with 0024; `v0.2.0` has four new
  names in total. Gate R therefore needs one tag, `v0.2.0`, carrying both records, tagged and pushed. Fallback: if
  0025's build stops, 0024 tags `v0.2.0` alone and the hook moves to `v0.3.0`; Gate R then needs `v0.3.0` for G8, and
  P5's entry moves `fleet/go.mod` to `v0.3.0`.
- **Its H12, "Broker scrubs by value (Recommended)".** go-sdk's refusal of params it cannot decode quotes the raw params,
  grant included (go-sdk v1.8.0 `mcp/shared.go:349`); that is this record's to fix, in P6, as MADR row G9.

## Cross-record order

The owner's order of 2026-12-15, with the CSSA and log-level phases beside it. ~~0046's and 0047's PLANs do not exist
yet, so their phases are cited from their MADRs' phase outlines:~~ *Record pass 6, 2026-12-17:* 0046's PLAN exists and
is `accepted`; 0047's PLAN exists and is `proposed` (not approved). The outlines below stay the citation for phase
names; the PLANs now carry the steps. The outlines are
[0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
"Phase outline the PLAN will take" (0046-MADR:3420-3478 at `36010d3`) and
[0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md)
"Phase outline the PLAN will take" (0047-MADR:1148-1175). Where those outlines place CS5 or LV2 "beside 0044's P7", that
yields to the owner's order of 2026-12-15 below: P7 is dropped (MADR rows G2, G6), and nothing of this PLAN sits beside
CS5.

| Step | This PLAN | Beside it, under its own PLAN |
| :--- | :--- | :--- |
| 1 | P0 | 0046 CS0, 0047 LV0; 0025 Phases 6 to 8 run independently, with Phase 7's HFSC half dropped (U8) |
| 2 | PS, then P1, P2, P3, P4 | 0046 CS1 beside them; CS2 after PS; CS3 (with LV1) after CS2 and P1 (`hfsccssa` imports P1) |
| 3 | Gate R: go-mcp-lib `v0.2.0` tagged and pushed (F7); *record pass 5, 2026-12-15 (G8):* and go-mcp-lib's pre-observation hook record accepted, its release (`v0.2.0` or later) tagged and pushed; *second set:* one tag, `v0.2.0`, carrying 0024 and 0025 (H26), or `v0.3.0` for G8 under H26's fallback | go-mcp-lib's own records |
| 4 | P5, then the fleet tag: `fleet/v0.3.0`, or `fleet/v0.4.0` if 0046's CS3 tag is cut first (K2) | — |
| 5 | P6, inside the one S4 change (K1): the runtime move, the root `require` and `replace => ./fleet` with the release tag gate (F5), P6, and the deletion of the go-sdk log handler at `internal/client/lifecycle.go:292-308` | the S4 record |
| 6 | — | 0046 CS4, then CS5 (with LV2, LV3) |
| 7 | ~~P7 (when its amendment exists), then P8~~ P8, after P6; it does not wait on P7, which is dropped (MADR G2; the MADR's combined order places P8 with CS6) | 0046 CS6 beside P8 |

The shared lines of step 5, in K1's order: `internal/client/lifecycle.go:292-308` (the handler, with `handleHFSCChunk`
and `handleLLMTrace`, deleted once in the S4 change); `internal/client/lifecycle.go:767-789` (P6 adds
`MCP_HFSC_ENDPOINT`; CS5 later adds its variables and keeps P6's); `cmd/mcp-server-magictools/main.go:520-536` (P6
moves `ipc.ListenPrimary` ahead of `startBackgroundWorkers` and `executeBootSequence`).

### Shared-file ownership

Files that more than one phase, here or in 0046's or 0047's outline, writes. The owner column is the order in which the
phases land. **Rule: the phase that lands later rebases onto the earlier one's commit and re-tidies** (`go mod tidy` in
`fleet/` for the module files; the file's own tests and the Python harness for the scripts); it never reverts or
rewrites the earlier phase's lines without a deviation entry.

| File | Writers, in landing order | Note |
| :--- | :--- | :--- |
| `fleet/go.mod`, `fleet/go.sum` | PS, P1, P2, P4 (F2, G1), P5 (go-mcp-lib `v0.2.0`), with 0046's CS1 and CS2 between or beside them (0046 row Y2) | Each writer adds only its own requirements, at the root's version where F2 says so; the later rebase re-runs tidy and `TestRequirementsNotAboveRoot`. *Record pass 5, 2026-12-15:* 0046's CS1 and CS2 add no requirement (0046 Y2) and write these files only through a re-tidy after a rebase, as 0046's PLAN says; the two tables agree, no conflict. P5's go-mcp-lib move is to `v0.2.0` or the later tag that carries the pre-observation hook (G8, Q9; *second set:* `v0.2.0` by 0025's H26, `v0.3.0` under its fallback) |
| `fleet/CHANGELOG.md` | P5 (this PLAN's tag entry) and 0046's CS3 (its tag entry), in whichever order the tags are cut (K2) | Each entry names the other engine's packages present as "unstable, unreleased" (K2); `changelog-source` stays at one occurrence |
| `scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py` | P5 (the eight HFSC packages, F4) and 0046's CS3 (its packages, 0046 Y4) | `PACKAGES` gains each engine's list; neither removes the other's |
| `scripts/fleet_boundary_check.py`, `scripts/fleet_boundary_check_test.py` | P5 (K2's case, `changelog-unreleased`), 0046's CS3 (the same case, reused with its own `--engine`), and the S4 change (B3's amendment and the release check, F5) | The first of P5 and CS3 adds the case; the other only calls it. The S4 change owns B3 and the release check |
| `cmd/mcp-server-magictools/dashboard_views_ext.go`, `cmd/mcp-server-magictools/dashboard_views_mid.go` | 0025's Phase 6 (0046 O2: `cssa_sync` deleted, before CS4, 0046 J2), then P6 (U3, I1: HFSC cards and keys removed), 0046's CS4 (its I1 to I3 with O2 checked~~, and the dashboard on the read API~~), 0047's LV3 (the level dial, inside CS5) | P6 rebases onto 0025's Phase 6 if that lands first; CS4 and LV3 rebase onto the tree without HFSC cards (K1). *Note 2026-12-30 (drafted; [0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md) record pass 4, the owner's dashboard direction):* 0046's CS4 builds no dashboard; the redesign is a separate later effort (0063 DB22, O15). This PLAN's I1 test, `TestDashboardHFSCKeysProduced`, is 0063's open row O16, and LV3's dial its O17; P6's card and key removal (U3) is unchanged. *Note 2026-12-30 (0063 record pass 5, the owner's rulings):* O16 dropped that test ("Drop them (Recommended)"); O17 moved the dial's view to 0063's redesign ("Move the UI to the redesign (Recommended)"), so LV3 no longer writes these files |
| `internal/client/lifecycle.go` (*record pass 4, 2026-12-15*) | P6 (K1: the go-sdk handler at `:292-308` deleted once with `handleHFSCChunk` and `handleLLMTrace`; `MCP_HFSC_ENDPOINT` added to the spawn environment at `:767-789`), 0046's CS4 (the rest of the LLM-trace path, 0046 Y9), 0046's CS5 (`MCP_CSSA_ENDPOINT`, `MCP_CSSA_CREDENTIAL`, `MCP_CSSA_LOG_LEVEL` and `MCP_LLM_TOKEN`, keeping P6's, 0046 L15; *record pass 5, 2026-12-15:* also the child stderr adapter, 0046 L8, replacing the stderr file at `:520-523`, and `MCP_LOG_FILE` pointed at the legacy file, 0046 L20, at `:771`) | CS4 and CS5 rebase onto the S4 change; CS5's spawn environment keeps `MCP_HFSC_ENDPOINT` (0046's `TestSpawnLogSignal`) |
| `cmd/mcp-server-magictools/main.go` (*record pass 4, 2026-12-15*) | P6 (L7, K1: `ipc.ListenPrimary` moved ahead of `startBackgroundWorkers` and `executeBootSequence`, `:520-536`), *record pass 5, 2026-12-15:* 0046's CS4 (MagicTools' engine and host logging through `logs.Handler`, `:243-248`, which holds the mmap ring's initialisation at `:245`; the ring itself is deleted in CS5, 0046 Y10), 0046's CS5 (the primary-only collector, which depends on that reorder, 0046 Q24), *record pass 5, second set, 2026-12-15:* 0047's LV2 and LV3 inside CS5, as 0046's PLAN lists them | ~~CS5 rebases~~ CS4 and CS5 rebase (*record pass 5, 2026-12-15*) onto the S4 change and keep the reorder (`TestPrimaryBoundBeforeFirstSpawn`); 0050-REPORT's removal may land in either order (I3) |
| `internal/testsafety/live_service_isolation_test.go` (*record pass 4, 2026-12-15*) | P6 (builds K3's gate: the fourteen variables, the seven functions and nine helpers), 0046's CS4 and CS5 (its tests and its CSSA root, 0046 K3), 0047's LV2 (its tests, 0047 K3) | Each later phase extends the scan to its own tests and adds its own root or helper to the list; none removes a variable, function or helper, or narrows the scan |
| `internal/handler/proxy_postprocess_helpers.go` (*record pass 5, 2026-12-15*) | P6 (its file list), 0046's CS5 (the typed outcome signal, the `token_spend` parse retired, 0046 T5, T7, T9) | CS5 rebases onto the S4 change |
| `internal/handler/proxy_pipeline_helpers.go` (*record pass 5, 2026-12-15*) | P6 (its file list), 0046's CS5 (the breaker reads the pool ledger, 0046 T5) | CS5 rebases onto the S4 change |
| `internal/handler/proxy_handlers.go`, `internal/handler/proxy_service.go` (*record pass 5, 2026-12-15*) | P6 (the Tier-1 replacement, U5; the structured diversion removed, U6), 0046's CS4 (spans and the outbound `traceparent`, 0046 T1), 0046's CS5 (the mmap ring's last reader removed, 0046 Y10) | The mmap ring goes only after P6 replaced `interceptTier1Native`'s parking (0046 Y10) |
| `internal/client/snapshot_helpers.go` (*record pass 5, 2026-12-15*) | 0025's Phases 6 to 8, P6 (its file list; U3's `hfsc_*` keys), 0046's CS4 (the measurement inventory, 0046 O4, I1) | P6 rebases onto 0025's phases if they land first; CS4 rebases onto the S4 change |
| `internal/telemetry/*` (*record pass 5, 2026-12-15*) | 0025's Phases 6 to 8, P6 (`optimization_metrics.go`; U3's counters), 0046's CS4 (the inventory), 0046's CS5 (deletes `udp_server.go`, `ringbuffer.go`, `ringbuffer_handler.go`, 0046 Y10) | P6 removes the 0025 allow-list entry only (U8) |
| `internal/logging/*` (*record pass 5, 2026-12-15*) | P6 (redaction at the frame taps, A5), 0046's CS4 (host logging through `logs.Handler`), 0046's CS5 (the Badger log sink and the MCP log bridge retired, 0046 L13) | CS4 and CS5 keep P6's redaction (A5's canary test) |
| `internal/handler/diagnostic_handlers.go` (*record pass 5, second set, 2026-12-15*) | The S4 change (the runtime move off mcplib), 0046's CS4, 0046's CS5, 0047's LV3 inside CS5; no phase of this PLAN | As 0046's PLAN table, where the lines and the rebase rule are; listed here so the two tables agree file by file |

*Record pass 5, 2026-12-15:* `internal/handler/diagnostic_handlers.go` is not in P6's file list; its writers (the S4
change, 0046's CS4 and CS5, 0047's LV3) are in 0046's PLAN table. *Second set:* also listed in the table above, with
no phase of this PLAN among its writers.

## Every-phase rules

### Hosts and heavy runs

*Owner ruling 2026-12-20 (coordinator `fleet/rulings.md`, "Full host runs before pushes, not before every phase
commit"): "not every single commit requires that, use that sparingly before pushes". From P2 on, the three-host rule
below applies once, before a push, over everything outgoing; a phase or pass gates on this macOS machine only (pre-add
checks, the changed packages' tests and `-race`, the plants, the Mac half of the repeat-race rule). K4's native Windows
run and the Linux race runs join the pre-push run.*

Every phase that runs tests runs them on three hosts, never WSL:

| Host | How | Used for |
| :--- | :--- | :--- |
| This macOS machine | `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` for a heavy run; light runs direct | darwin/arm64 tests, fuzz, `make lint` under three GOOS |
| The Linux machine | `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need linux --no-wsl -- <command>`; add `--race` for a race run | linux/amd64 tests and every `-race` run |
| The Windows laptop, native | `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need windows -- <command>` | windows/amd64 tests, every `_windows.go` file |

- Heavy runs are full-module `go test ./...`, `make test`, `make race`, any `-race`, any fuzz run, `make lint` and 0045's
  smoke gate (see [The live service](#the-live-service-k3)). They go
  through `run-heavy` or `run-on-host`, one per host at a time; the coordinator checks `run-heavy --status` before each
  and never places two of this PLAN's heavy runs, or one of this PLAN's beside 0046's or 0045's, on one host at once.
- Light runs need no slot: a single-package `go test`, `go list`, `go vet` on one module, `gofmt -l`, the Python checks
  and their tests, the record checks.
- Fleet commands run with `GOWORK=off`; checks add `GOFLAGS=-mod=readonly`; only the tidy step writes `fleet/go.mod` and
  `fleet/go.sum`.
- **K4.** Each phase that adds a `_windows.go` file passes natively on the Windows laptop before its push. Every
  `run-on-host` line in the execution record names `--need`, and none names `--distro`. P8 adds only the
  second-account runs and the benchmarks.
- The standard fleet test lines, by host:
  - macOS: `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...`
  - Linux: `run-on-host --need linux --no-wsl -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...`
  - Windows: `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...`
  - Race (Linux): `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./...`
  - Fuzz (macOS), one target per run: `run-heavy -- env GOWORK=off go -C fleet test -run '^$' -fuzz '^<Target>$' -fuzztime 10m ./<pkg>`
  - *Record pass 7, 2026-12-18 (owner ruling "On the Linux machine"):* PS's `FuzzHello` and `FuzzAuth` run on the
    Linux machine instead, one target per run, each its full 10 minutes:
    `run-on-host --need linux --no-wsl -- env GOWORK=off go -C fleet test -run '^$' -fuzz '^<Target>$' -fuzztime 10m ./internal/handshake`.
    The other phases' fuzz targets keep the macOS line above.

### The live service (K3)

- No built binary of this module runs on any host, except inside 0045's smoke gate when `CLAUDE.md` requires the gate
  before a push. Never `make build`, `make run`, `make install`, `make version`, `go run` or `serve`.
- ~~The live MagicTools service is never started, stopped, signalled or reconfigured.~~ *Corrected 2026-12-15:* no
  agent, test or script of this PLAN starts, stops, signals or reconfigures the live MagicTools service. The one
  exception is 0045's smoke gate, which itself stops the service through the installed binary's `service stop`, runs
  the smokes in a scratch home, and restores it through `service start` with a restorer armed before the stop
  (`Makefile:88`, "stops the live service, runs the smokes, restores it"; `CLAUDE.md:30-36`). Only the gate and the
  owner stop or start the service.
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
- Every test that reaches `ipc.ListenPrimary`, `ipc.AuthFilePath`, `config.DefaultCacheDir` or `hfsc.DefaultRoot`
  (*record pass 4, 2026-12-15:* or `config.DefaultConfigDir`, `config.DefaultDataPath` or `config.DiscoverIDEConfig`,
  directly or through one of MADR K3's nine helpers: `ipc.SocketPath`, `ipc.PipePath`, `ipc.DialPrimary`,
  `ipc.WriteAuthFileAtomic`, `ipc.ReadAuthFile`, `ipc.DialTCPFallback`, `config.DefaultLogPath`, `config.ResolvePaths`
  and `config.New`)
  first sets ~~`TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`~~
  *(MADR record pass 4, rows K3 and G3)* ~~`TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `TMP`,
  `TEMP` and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`, eight in all~~ *(record pass 4, standing rule, follow-up P4-1
  closed)* ~~`TMPDIR`, `HOME`, `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `TMP`, `TEMP` and
  0049's `MCP_MAGIC_TOOLS_PIPE_NAME`, nine in all,~~ *(record pass 4, 2026-12-15, standing rule)* `TMPDIR`, `HOME`,
  `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_CONFIG_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `APPDATA`, `TMP` and `TEMP`;
  0049's `MCP_MAGIC_TOOLS_PIPE_NAME`; and `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_DB_PATH` and
  `MCP_MAGIC_TOOLS_CONFIG` (a file path under a `t.TempDir()` directory), fourteen in all, on every OS, to
  `t.TempDir()` values with `t.Setenv`.
  On Windows `os.UserCacheDir` reads `LOCALAPPDATA`, `os.UserHomeDir` reads `USERPROFILE` and `os.TempDir` reads `TMP`
  and `TEMP`, so without them a test reaches the live `%LocalAppData%\mcp-server-magictools` or the live profile.
  *Record pass 4, 2026-12-15:* `os.UserConfigDir` reads `APPDATA` on Windows and `XDG_CONFIG_HOME` on Linux, so
  without them, or with an inherited `MCP_MAGIC_TOOLS_*` override, a test reaches the live configuration directory or
  BadgerDB. This holds from P1, whose `DefaultRoot` tests are the first
  such tests, and `TestTestsIsolateFromLiveService`, built in P6, checks every one of them in the root module and in
  `fleet/`. ~~Existing tests the gate will meet are the MADR's follow-up P4-2, for the owner before P6.~~ *Closed, owner ruling 2026-12-15, "Allow explicit empty override (Recommended)":* the gate accepts an `MCP_MAGIC_TOOLS_*` path override set to `""` only when every OS variable above is set to `t.TempDir()` values in the same test; existing tests such as `internal/config/paths_test.go:45` stay as they are (P6's gate description).
- Windows primary-bind tests skip, naming 0049, until 0049's build has landed (Q7). F3: a skip names the missing
  precondition; P8's record shows each native test ran.
- The first-start migrations (U7's legacy `artifacts` removal; 0046 Y9's `hfsc_trace` deletion) run in a built binary
  only inside 0045's smoke gate. Their tests run under `go test` on scratch directories.
- No HFSC test starts a process. A test that ever needs one starts only its own child and joins 0010's inventory.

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
- **Fleet boundary.** `python3 scripts/fleet_boundary_check.py` exits 0 at every phase's end, all 12 cases (13 from
  P5). `scripts/ci_contract_check.py` exits 0 with its fleet cases unchanged. 0048's CI fleet legs (`go` job,
  `go-native`, `release` govulncheck) stay green; no new CI job, step or setup-go step (F4).
- **Requirements (F2).** `fleet/go.mod` gains a direct requirement only in the phase whose package first imports it:
  `x/sys` and `go-winio` in PS, `x/sync` and `x/text` (G1, `hfsc` only) in P1, `jsonschema-go` in P2, `x/image` in P4,
  go-mcp-lib `v0.2.0` in P5. `x/sys`, `x/sync`, `x/text` and `go-winio` at the root's version at that phase, never
  above it; `x/image` at its latest release
  at P4, recorded; `jsonschema-go` at what `go mod tidy` selects. Tidy runs in `fleet/` with `fleet/go.sum` in the same
  change. *Record pass 8, 2026-12-19 (MADR rows G11 to G13):* go-winio is at `v0.6.4` in both modules, and PS raises
  fleet's `x/sync` to the root's `v0.25.0`, still `// indirect`; P1 makes that requirement direct rather than adding it.
- **No new build tag** under `fleet/` (F3). Platform by file suffix or a GOOS `//go:build` line.
- **No identifiers** in committed text: no hostname, account name or real-machine path.
- **Plants** run only in a scratch copy, through `python3 scripts/plant.py scripts/plants/0044-<phase>.json`, one case
  per plant in the map. The source tree is never written by a plant.

### Commits, pushes and tags

- Agents stage by path and never commit, push or tag. The owner commits at the end of each phase.
- Local first: a phase's checks pass on all three hosts before any push. The owner pushes; CI is never used to test.
- Before a push of any non-`.md` file, `CLAUDE.md`'s smoke-gate rule is followed as it reads at that push.
- The owner cuts and pushes each tag, as an annotated tag on a commit whose `main` CI run is green, and never moves one
  (0048 P1, P7, P8, G19). This PLAN's only tag is the one after P5.
- Before asking the owner to push, the global pre-push disclosure guard is run over the outgoing commits, fed its ref
  line from a Python file.

### Delegation

- Each phase, and each pass of a phase, is a fresh agent with a self-contained brief naming its rows, files, tests,
  plants, hosts and stop rule. A resumed agent is used only for a short follow-up on what it just handed back.
- Priced per call: P0 `worker-standard`; PS, P1, P3, P5 and P6 `worker-strong` (cryptographic handshake, storage
  recovery, protocol state, adapter and the S4 change); P2, P4 and P8 `worker-standard`; plant runs and gate runners
  `worker-light`.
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

## Rows-to-tests map

One line per state-table row, grouped by the phase that first writes its test. Every test is written first, seen to
fail against the tree as it is (red), then made to pass, and then seen to fail on its plant in a scratch copy
(CAUGHT). "Verified by" names the record whose change runs the check. Out-of-scope rows close the table.

| Row | Phase | Test (red first) | Plant (scratch copy; the test must FAIL) |
| :--- | :--- | :--- | :--- |
| P11 | PS | `python3 scripts/fleet_boundary_check.py --case module-path` | 0048's: go-mcp-lib's module path in a scratch `fleet/go.mod` (`scripts/plants/0048-fleet-move.json`), `FAIL module-path` |
| F1 | PS | `module-path` and `no-host-import`; `TestImportBoundaries` (L3) | a scratch `fleet/hfsc` file importing `github.com/maccavelli/mcp-server-magictools/internal/config`, `FAIL no-host-import`; 0048's `module-path` plant |
| F2 | PS (extended in P1, P2, P4, P5) | `TestImportBoundaries` (an unnamed dependency fails) and `TestRequirementsNotAboveRoot` (reads `../go.mod` when present, skips in a module cache); 0048's `fleet-tidy` CI step; from P1, `x/text` in both (G1) | a scratch fleet package importing a module section 2 does not name fails L3; a scratch `fleet/go.mod` requiring `x/sys` one minor above the root's (P0 records the root's) fails `TestRequirementsNotAboveRoot`; G1's `x/text` plants |
| F3 | PS | `fleet_boundary_check.py --case no-direct-go-sdk` (its build-tag rule) | a scratch `//go:build hfscnative` test under `fleet/hfsc`, `FAIL no-direct-go-sdk` naming the tag |
| L3 | PS (extended each phase) | `TestImportBoundaries` over `fleet/hfsc/...` and `fleet/internal/{ipc,frame,handshake}`; from P1 its allowlist names `golang.org/x/text/unicode/norm` for `hfsc` only (G1) | a scratch `fleet/internal/frame` file importing go-mcp-lib (runtime outside `hfscmcp`); a scratch import of mcplib; F2's unnamed-dependency plant; each FAILs naming the package; *record pass 26 (G62):* G62's plants |
| P9 | PS | `TestHandshakeVectors`, `TestListenerSettingsIndependent` (*record pass 7, 2026-12-18 (G10):* with a listener whose admission has a non-zero queue beside HFSC's, and HFSC's admission unchanged) | the frame ceiling held in a package variable that a second listener's settings overwrite; HFSC's frame and admission assertions then FAIL; *record pass 7 (G10):* the queue length held in a package variable that HFSC's settings overwrite FAILs |
| W3 | PS | `TestFrameCeilingBeforeAlloc` | the ceiling check moved after the body read; the test's counting reader sees body bytes consumed and FAILs |
| W7 | PS | `TestPreAuthStateMachine`, `TestPreAuthEvictOldest`, `FuzzHello`, `FuzzAuth` | a second `hello` accepted; at the cap the newest connection refused instead of the oldest evicted; the 2 s first-frame timer removed |
| A2 | PS | `TestClientVerifiesServerFirst` | the client sends `auth` before verifying `serverProof` |
| A9 | PS | `TestHandshakeVectors`, `TestTranscriptInjective`, `TestProofLabelsDistinct`, `TestReplayAcrossSessions` | one byte of a label changed (V1 differs); the naive list encoding that prefixes the list once, so `["ab","c"]` and `["a","bc"]` collide (A.6's own plant); client and server labels made equal; `serverNonce` left out of `T` |
| A15 | PS | `TestHandshakeVectors`, `TestTranscriptInjective` | the selected `profiles` left out of `T` (a stripped offer is not detected) |
| A17 | PS | `TestProofCompareConstantTime` (decoded bytes with `hmac.Equal`; a source scan finds no string or `bytes.Equal` proof comparison) | one proof compared with `bytes.Equal` |
| A19 | PS | `TestSecretFormat` | the secret decoded with `base64.RawURLEncoding` without `Strict()`, so non-zero trailing bits pass |
| L6 | PS (native Windows) | `TestNamedPipeRejectsRemote`: a dial of the pipe through the SMB loopback path is refused | a scratch listener constructor that creates the pipe with `windows.CreateNamedPipe` without `FILE_PIPE_REJECT_REMOTE_CLIENTS`; the dial connects. *Record pass 7, 2026-12-18 (owner ruling "Write the plant as mapped (Recommended)"):* PS's next pass builds this plant exactly as written here, and it is CAUGHT only when the SMB dial connects and `TestNamedPipeRejectsRemote` FAILs on that; PS pass 2's plant, which fails startup before any dial, does not count for L6 |
| A18 | PS; P8 (second account) | `TestPeerUIDMismatchRefused` (PS: through an unexported own-UID seam, same-user peer seen as foreign; P8: a real second account on Linux and macOS), `TestNamedPipeSecondAccountRefused` (P8, native Windows) | PS: the UID check moved after the first read, so the test sees a byte read; P8: the DACL replaced in a scratch copy by `D:(A;;GA;;;WD)`, the second account connects |
| L5 | PS (squat); P1 (`TestWindowsNative`); P8 (second account) | `TestNamedPipeSquatFailsStartup` (PS), `TestWindowsNative` (P1: read-only attribute on objects, ~~sharing violation on delete~~ *P1 pass 3, 2026-12-20, to match MADR row L5 as amended by record pass 9:* no removal while a live lease holds the object; removal after the lease ends with its handle still open; a delete that meets a real sharing violation, from a foreign handle opened without `FILE_SHARE_DELETE` in the `beforeRemove` hook, kept pending and removed by a later sweep after the handle closes; the attribute cleared before removal), `TestNamedPipeSecondAccountRefused` (P8); all native Windows | PS: the listener retries under a new name when the name is taken; P1: the read-only attribute not cleared before removal; *P1 pass 3:* removal ignoring a live lease; a sharing violation not treated as retryable (the three plants MADR row L5 names, `goos` `windows`); P8: as A18 |
| G10 | PS (*record pass 7, 2026-12-18*) | `TestPreAuthQueue`, on a listener with a non-zero queue and short settings, no wall-clock deadline deciding the outcome: (1) slots and queue full, a new connection closes the oldest queued one and is queued; (2) a queued connection is closed at the queue wait; (3) a freed slot goes to the oldest queued connection; (4) a connection's first-frame timer starts at its slot, so one queued longer than the first-frame time is not closed for that while queued; (5) no byte is read from a queued connection; (6) a negative queue, and a non-zero queue with a wait of zero or less, each fail `Listen` and bind nothing. `TestListenerSettingsIndependent` (P9) carries the queued listener beside HFSC's | in scratch copies, each FAILs: the newest connection refused instead of the oldest queued closed (1); the queue wait removed (2); the slot given to the newest queued connection (3); the first-frame and handshake timers started at accept (4); a queued connection's first frame read before its slot (5); a negative queue accepted (6) |
| G11 | PS, native Windows (*record pass 8, 2026-12-19*) | `TestCloseWithAcceptInFlight` (`fleet/internal/ipc`, Windows only): ~~500 cycles of `Listen`, one connection dialled, accepted and closed, a second `Accept` pending, then `Close`~~ *pass 8, 2026-12-19:* 2,000 cycles of `Listen`, an `Accept` started, a swept delay of `(cycle mod 100) × 40` cheap steps, then `Close`; each `Close` and the pending `Accept`'s return bounded at 10 s as a hang detector, never a timing measure; a hang FAILs naming the cycle | in a scratch copy on the Windows laptop, fleet's go-winio pinned back to `v0.6.2` (`fleet/go.mod` and the two `fleet/go.sum` lines): the test FAILs with a hang |
| G12 | PS, native Windows (*record pass 8, 2026-12-19*) | `TestCloseWithAcceptInFlight` (root `internal/ipc`, Windows only): ~~500~~ *pass 8, 2026-12-19:* 4,000 cycles of `listenPrimaryOn` on a unique test pipe name, its address checked equal to that name first, then G11's cycle on go-winio's listener; it never calls `ListenPrimary` or `PipePath` (K3) | in scratch copies: the root's go-winio pinned back to `v0.6.2` FAILs with a hang (Windows laptop); `listenPrimaryOn` binding `PipePath()` in place of its argument FAILs on the address check (Windows laptop); the root at `v0.6.2` under fleet's `v0.6.4` FAILs `TestRequirementsNotAboveRoot` (this macOS machine) |
| G13 | PS (*record pass 8, 2026-12-19*) | `go mod tidy` in `fleet/` leaves `fleet/go.mod` and `fleet/go.sum` unchanged, and `go mod verify` passes; ~~`TestRequirementsNotAboveRoot` from P1, when `x/sync` is direct (it drops `// indirect` lines today)~~ *pass 10, 2026-12-20:* `TestRequirementsNotAboveRoot` in PS, which now compares `// indirect` requirements too, except G14's exemption | in a scratch copy, fleet's `x/sync` put back at `v0.20.0`: `go mod tidy` changes `fleet/go.mod` (to `v0.23.0`, not the root's `v0.25.0`, so the check catches the old pin but not a lower match); *pass 10:* fleet's `x/sync` at `v0.26.0 // indirect` FAILs `TestRequirementsNotAboveRoot`, naming `golang.org/x/sync` |
| G14 | PS (*record pass 9, 2026-12-20*) | `TestRequirementsNotAboveRoot` skips only go-sdk, by exact path; `TestIndirectExemptionIsGoSDKOnly` holds the width | in scratch copies: a second module in `indirectExempt`, a `HasPrefix` match, a `Contains` match and a `golang.org/x/` entry each FAIL `TestIndirectExemptionIsGoSDKOnly`; control passes |
| S1 | P1 | `TestNewExplicitRoot` | the ownership and permission check skipped (a `0755` root, or one owned by nobody else's fake UID through a seam, accepted) |
| S2 | P1 (native ×3) | `TestDefaultRootPerOS` | `os.TempDir` used before `os.UserCacheDir` |
| S3 | P1 | `TestRootFallbackChain` | durability left `process` on the temp fallback; `userTag` computed from the user name instead of the UID |
| S4 | P1 | `TestTwoInstancesOneNamespace` | a fixed instance ID, so the second `New` blocks on `LOCK` |
| S5 | P1 (native ×3) | `TestRootEscapeRefused`, `TestInRootSymlinkRefused` | the leaf `Lstat` check removed |
| S6 | P1 | `TestDedupTwoPublications` | `Root.Rename` in place of `Root.Link`, replacing the existing object |
| S7 | P1 | `TestRecoveryAtEachCommitStep` (fault-injected) | recovery rolls back a `committing` entry whose object is present and verified |
| S8 | P1 | `TestFreeSpaceFloor` | the floor checked after the first write |
| S9 | P1 | `TestUnwritableRootFallsBack` | the write probe removed |
| S10 | P1 | `TestENOSPCMidTransfer` (fault-injected FS) | the staging reservation not released on abort |
| S11 | P1 | `TestLayoutVersionGate` | a newer `VERSION` accepted |
| S12 | P1 | `TestDeadInstanceReclaimed` | the janitor ignores `LOCK`, so a locked instance is removed |
| S13 | P1 | `TestReadVerifiesParts` | the part digest check skipped on `ReadAt` |
| S14 | P1 (dead instance); P3 (live shutdown) | `TestDeadInstanceTempSocketReclaimed` (P1 writes its dead-instance cases; P3 adds the live `broker.Server` shutdown case, red first) | P1: the `Lstat` symbolic-link check removed; the owner check removed; the `hfsc-` pattern check removed. P3: shutdown skips removing its own fallback directory |
| S15 | P1 (pass 3, 2026-12-20; race) | `TestSweepVersusDedupCommit`, `TestHeldReservationVersusRemove`, `TestRemoveKeepsAReplacedRecord` | `reserveCommit` replacing a record that is being removed (the pre-fix condition), for each of the first two tests (the second is caught by its panic); `removeObject` dropping whatever record holds the digest; *added 2026-12-20 (P2 step 0):* `TestRetriedIngestAfterSweepUnlock`, plant "S15 the swept record's parts removed after the unlock (P2 step 0)" in `scripts/plants/0044-p1.json` |
| S16 | P1 (pass 3) | `TestJanitorSparesAStartingInstance` | a new instance's `LOCK` created unlocked under its final name, with the janitor run between creation and lock (the pre-fix order) |
| S17 | P5 (*added 2026-12-20, MADR record pass 11*); P6 for the four tool descriptions and the dashboard text | `TestDurabilityDocumentedMeaning` | a doc comment or tool description that promises a `process` object survives a restart |
| S18 | P1 (*added 2026-12-22, MADR record pass 15; a P1 amendment built in P3 pass 4*; race) | `TestDedupConcurrentCommits` (`fleet/hfsc`, through the `placeLinked` and `placeWait` seams); `TestConcurrentSameBytesOverBroker` (`remote`, ten rounds through `broker`) | the per-digest place lock removed from `place` (in `scripts/plants/0044-p1.json` for `TestDedupConcurrentCommits`, and in `scripts/plants/0044-p3.json` for `TestConcurrentSameBytesOverBroker`) |
| R1 | P1 | `TestExpiredUnavailable` (synctest) | `Stat` ignores `ExpiresAt` |
| R2 | P1 | `TestLeaseOutlivesExpiryAndRevoke` | `Revoke` closes live leases |
| R3 | P1 | `TestLazySweepWithoutRun` | the lazy batch removed from `Open` and `Create` |
| R4 | P1 | `TestPoolIsolation` | video and image charged to one pool counter |
| R5 | P1 | `TestTTLClampAndExtend` | `Extend` past `commit + MaxTTL` not clamped |
| R6 | P1 | `TestClockRollbackNoExtension` (injected clock) | the expiry recomputed at restart from a relative remaining time |
| R7 | P1 | `TestPerAudienceShare` | the 50 % per-audience cap removed |
| R8 | P1 (pass 3; race) | `TestExtendCannotUndoRevoke` | `Extend` writing its record after unlocking |
| R9 | P1 (pass 3; Linux and macOS) | `TestRemoveErrorKeepsCharge` | a non-retryable delete error dropping the index entry and the charge (`goos` `linux`, `darwin`) |
| T8 | P1 | `TestSourceErrorNeverCommits` | the `n>0` bytes of a read that also returned a non-EOF error committed |
| T11 | P1 | `TestFourthUploadBusy` | the fourth upload waits on a semaphore |
| T12 | P1 | `TestZeroByteObject` (no writes; the receipt's digest is SHA-256 of the empty input; a valid publication) | ~~a zero declared size treated as "declared zero" and the digest taken over nothing written, giving a wrong digest~~ *(corrected 2026-12-15: that plant is not real, because size 0 means unknown, the counted length decides, and the digest over nothing written is the correct empty digest, MADR:566, 1827 at `36010d3`)* two plants: `Commit` refuses a zero counted length with an error, so no receipt and no publication; the zero-byte upload issues a staging write (a zero-length `Write` through the test's write-counting FS seam), which the "no writes" assertion sees |
| T15 | P1 | `TestBlockedSourceCancels` | `ContextReader` does not close `rc` when `ctx` ends |
| T17 | P1 (*record pass 17, 2026-12-22:* and P3, G32) | `TestCancelDuringCommit`; *record pass 17:* `TestUncertainSpoolCommitKeepsCharge` (`broker`, G32); *record pass 19:* `TestUncertainExpiryRechecksEngine` (`broker`, G43) | commit returns on `ctx.Done()` between steps 4 and 5 with no journal state, so `Status` cannot resolve; *record pass 17:* G32's |
| X3 | P1 | `TestClassCap` | the abort at byte `MaxSize+2` |
| X10 | P1 ~~(after Q4)~~ (Q4 met: G1) | `TestNameSanitized`, with G1's NFC cases | a Windows reserved device name (`CON`) accepted; the final-segment reduction removed; *(G1)* the NFC normalization removed, so an origin-derived `e` + U+0301 name passes through as NFD |
| N5 | P1 (*record pass 24:* and P4, with G52) | `TestSingleflightIngest` (*pass 3:* through `IngestFrom`); *record pass 24:* `TestSharedIngestType` | the shared transfer bound to the leader's context, so one waiter's cancellation cancels the rest; *record pass 24:* G52's plants |
| N7 | P1 (pass 3; race) | `TestJoinAfterCancelledFlight` | one singleflight key per source key across flights |
| N8 | P1 (pass 3; race) | `TestSharedSourceOwnedByFlight` | each waiter opening its own `Source` and closing it on return (the pre-ruling lifetime) |
| L1 | P1 (extended in P2 to P5) | `TestNoImportSideEffects` | a package-level `os.Getenv` in `hfsc`; an `init` that starts a goroutine |
| L2 | P1 (race) | `TestShutdownDrains` | a second `Close` returns an error; a second `Run` does not return `ErrRunning` |
| L4 | P1 | `TestObserverNonBlocking` | the observer called through a blocking channel send |
| O1 | P1 | `TestObserverRedaction` | the digest added to an `Event` field and to a `slog` record. ~~*Record pass 25 (G57):* the derive warning record is O1's one exception, pinned by G57's test~~ *(2026-12-22, owner ruling "Class and preset only (Recommended)":* no exception; G57's test asserts the record carries no digest) |
| P4 | P1 | `TestDefaultPoliciesAndQuotas` | video `MaxSize` 1,000,000,000 (0039's number) |
| G1 | P1 (with X10, F2, L3) | `TestNameSanitized` NFC cases: an origin-derived `e` + U+0301 name becomes U+00E9; a host-supplied NFD name is refused; a host-supplied NFC name passes unchanged. `TestImportBoundaries` (L3) and `TestRequirementsNotAboveRoot` (F2) cover `x/text` | the normalization removed (origin-derived NFD passes through); the `IsNormalString` check removed (host-supplied NFD accepted); a scratch `fleet/go.mod` requiring `x/text` one minor above the root's, `TestRequirementsNotAboveRoot` FAILs; a scratch `fleet/hfsc/wire` file importing `x/text/unicode/norm`, `TestImportBoundaries` FAILs (outside `hfsc`) |
| W1 | P2 (`FuzzFrameDecode` from PS) | `TestWireRejectsMalformed`, `FuzzFrameDecode` | `RejectUnknownMembers` dropped; the depth-32 pre-scan removed |
| W2 | P2 | `TestStrictBase64CRLF` | the `EncodedLen` exact-length check removed, so embedded CR or LF pass |
| W4 | P2 | `TestSchemasMatchAppendixA` | `uploadId` renamed `uploadID` in a DTO; one A.1 pattern dropped from the post-processing step |
| T1 | P3 | `TestFramePlanTable` | rows 2 and 3 of the frame plan evaluated in the other order |
| T2 | P3 | `TestSpoolCopyVerifies`. *Record pass 13, 2026-12-22 (G19):* in `fleet/hfsc`, through `CreateSpool` and `Spool.Commit` | `.parts` not written during the spool copy |
| T3 | P3 | `TestSpoolLateWriteIgnored`. *Record pass 13, 2026-12-22 (G19):* in `fleet/hfsc`, through `CreateSpool` and `Spool.Commit` | the broker copies from the path after commit, not from its own descriptor. *Record pass 16, 2026-12-22 (P3 pass 5):* and, `goos` windows, the spool file left at its path after the copy |
| T4 | P3 | `TestPartReplayNoop` | a replayed part is appended |
| T5 | P3 | `TestPartConflict` | different bytes at an accepted offset overwrite it |
| T6 | P3 | `TestOffsetAndEpochFencing` | the epoch not compared on `write` |
| T7 | P3 | `TestCommitRetrySameReceipt` | the retained receipt dropped, so a retry conflicts |
| T9 | P3 | `TestUncertainBrokerAliveAndRestarted`, `TestClientFailureMapping`, `TestNewestSessionWins`; *record pass 16 (G31):* `TestStatusReconnectsAfterBrokerClose` | the oldest session wins; `ErrUnavailable` returned after a `commit` was sent; *record pass 16:* G31's |
| T10 | P3 | `TestClassDeadlines` (injected clock and `net.Pipe`) | the video deadline set to 6 minutes |
| T13 | P3 (native ×3) | `TestSpoolFallbackBeforeFirstByte` (*record pass 13 (G20):* the producer aborts with `cancelled`, then begins again with the same key and `jsonrpc`) | the fallback to `jsonrpc` made after the first byte, under a new operation key |
| T14 | P3 | `TestSpoolDoubleReservation`. *Record pass 13, 2026-12-22 (G19):* in `fleet/hfsc`, through `CreateSpool` and `Spool.Commit` | one reservation of the size, not two |
| T16 | P3 | `TestConcurrentBegin` | the `begin` idempotency map read and written without its lock, giving two allocations |
| T18 | P3 | `TestSpoolPathSwapIgnored`. *Record pass 13, 2026-12-22 (G19):* in `fleet/hfsc`, through `CreateSpool` and `Spool.Commit` | the commit copies from the path |
| W5 | P3 | `TestBatchRejected` | a batch dispatched element by element |
| W6 | P3 | `TestNotificationClosesConnection` | a notification ignored and the connection kept |
| A3 | P3 | `TestGrantUnknownIndistinguishable`, `TestUnknownGrantSameCodePath` | an unknown grant answered early without a `serverProof`; profile selection made to depend on the grant |
| A4 | P3 | `TestGrantCeiling` (*record pass 16:* with G26's spool leg) | the ceiling checked only at commit; *record pass 16:* G26's |
| A12 | P3 | `TestSessionGrantScope`, with a `route` case (G2): after authentication `hfsc.route` returns `-32601` and the session and its uploads are unchanged | `stat` serves a publication of another grant; `hfsc.attach` answered with `-32602`; `hfsc.route` dispatched to a handler (a result, or `-32602`) |
| A13 | P3 (broker); P6 (call end) | `TestGrantRevokedAtCallEnd` (P3: the broker's revocation closes sessions, aborts uncommitted uploads, keeps committed publications, and `hello` then behaves as for an unknown grant; P6: each completion kind through MagicTools' proxy, red first) | P3: revocation leaves sessions open. P6: revocation skipped on the child-exit path; skipped on cancellation |
| A14 | P3 | `TestGrantExpiryBound` | `expiresAt` = mint + the call's timeout, ignoring the class deadline |
| A16 | P3 | `TestAttachCountAfterVerifiedProof` | the session count moved at `hello` |
| G2 | P3 (with A12) | `TestSessionGrantScope`'s `route` case: after authentication `hfsc.route` returns `-32601`, and the session and its uploads are unchanged | a scratch broker that dispatches `hfsc.route` to a handler (a result, or `-32602`) |
| G15 | P3 (*record pass 12, 2026-12-22*) | `TestErrInvalidExported` (`fleet/hfsc`, package `hfsc_test`): every public invalid-argument refusal `errors.Is` `hfsc.ErrInvalid` and is not an `*hfsc.Error`; the broker half, `TestInvalidArgumentIsInvalidParams` (`broker`): a `begin` with an NFD name is answered `-32602`, reason `invalid_value` | the NFC refusal built with `errors.New` instead of wrapping `ErrInvalid`; the operation-key refusal returned as a catalog `*hfsc.Error`; broker half: an `ErrInvalid` refusal answered `-32603` |
| G16 | P3 (*record pass 12, 2026-12-22*) | `TestDecodeReplacesTarget` (`fleet/hfsc/wire`) | the zeroing removed from `Decode` |
| G17 | P3 (*record pass 12, 2026-12-22*) | `TestReadResultZeroLengthOnlyAtEOF` (`fleet/hfsc/wire`); `TestSchemasMatchAppendixA` (W4) and `TestWireFixtures` with the amended `ReadResult` | length 0 accepted without `eof`; `ReadResult` kept at a lower bound of 1; `WriteParams` given the read rule; the `if`/`then` dropped from the post-processing (`TestSchemasMatchAppendixA`) |
| G18 | P3 (*record pass 13, 2026-12-22*) | `TestRunDir` (`fleet/hfsc`, package `hfsc_test`); the live case of `TestDeadInstanceTempSocketReclaimed` (S14, `broker`) binds through `RunDir` | `RunDir` returning `<root>/run` (the namespace root's) |
| G19 | P3 (*record pass 13, 2026-12-22*) | `TestSpoolCopyVerifies`, `TestSpoolLateWriteIgnored`, `TestSpoolDoubleReservation`, `TestSpoolPathSwapIgnored` and `TestCreateSpoolConfined` (`fleet/hfsc`) | T2's, T3's, T14's and T18's plants; the spool file opened `O_WRONLY`, so `Commit` cannot read its own descriptor (`TestSpoolCopyVerifies`) |
| G20 | P3 (*record pass 13, 2026-12-22*) | `TestAbortedAllocationFreesKey` (`broker`); T13's `TestSpoolFallbackBeforeFirstByte` | the broker keeping its `begin` entry after an abort; T13's |
| G21 | P3 (*record pass 13, 2026-12-22*) | `TestFrameMemoryReservation` (`broker`) | the reservation taken after the body is read; `FrameMemory` ignored |
| G22 | P3 (*record pass 14, 2026-12-22; tests by record pass 15, P3 pass 4*) | `TestGrantCeiling` (A4's byte ceiling); `TestGrantClassAndObjectLimits`, `TestAbortReturnsCharge` (`broker`) | the grant's class check removed; the object count not checked; the charge kept on abort |
| G23 | P3 (*record pass 14; amended and tested by record pass 15, P3 pass 4*) | `TestDefaultPolicies` (a Store with no overrides, and a Store with one image override), `TestLinkSetsReceipt`, `TestEndpointReportsBinding` (`broker`) | `(*Store).Policies()` returning only the overridden classes (the pre-ruling whole-set behaviour); the broker reading `hfsc.DefaultPolicies()` in place of the Store's set; `Link` not applied; `Endpoint()` returning `""` |
| G24 | P3 (*record pass 14; tests by record pass 15, P3 pass 4*) | `TestAbortedAllocationFreesKey` (no `spoolPath` on `jsonrpc`); `TestReceiptCarriesBrokerUploadID`, `TestMalformedEnvelopeCloses` (`broker`) | the engine's upload ID put in the receipt; a malformed envelope answered `-32700` |
| G25 | P3 (*record pass 14; tests by record pass 15, P3 pass 4*) | `TestSharedSourceOwnedByFlight`, `TestErrInvalidExported` (`Ingest` refusing a `SourceKey`); `TestOneRequestAtATime`, `TestIngestFromSourceKeyOwnTransfer` (`remote`) | `Client.call` without the session lock; `IngestFrom` refusing a `SourceKey` |
| G26 | P3 (*record pass 16, 2026-12-22; P3 pass 5*) | `TestGrantCeiling`'s spool leg (`broker`) | the spool commit's charge removed |
| G27 | P3 (*record pass 16; P3 pass 5*) | `TestFailedIngestAbortsAtBroker` (`remote`) | `Abort` returning before `hfsc.abort` once the upload has failed locally |
| G28 | P3 (*record pass 16; P3 pass 5*; race) | `TestStalledBodyClosed` (`broker`, the bound shortened through the seam) | the body deadline not set; the deadline set before the length read and never cleared |
| G29 | P3 (*record pass 16; P3 pass 5*; native Windows) | `TestSpoolHeldByProducerCounted` (`fleet/hfsc`, `spool_windows_test.go`) | `drop` discarding the remove's error (`goos` windows) |
| G30 | P3 (*record pass 16; P3 pass 5*; race) | `TestSpoolCommitHonoursContext` (`fleet/hfsc`); `TestRevokeDuringSpoolCommit` (`broker`); *record pass 17:* a context ended after the copy is G32's | the copy ignoring its context (one case per test); the broker passing `context.Background()` |
| G31 | P3 (*record pass 16; P3 pass 5*) | `TestStatusReconnectsAfterBrokerClose` (`remote`) | `Status` without the retry |
| G32 | P3 (*record pass 17, 2026-12-22; P3 pass 6*; race) | `TestUncertainSpoolCommitKeepsCharge` (`broker`, the session ended from the Store's `Validator`) | `dropLocked` restored on `ErrUncertain` |
| G33 | P3 (*record pass 17; P3 pass 6*; race) | `TestConcurrentStatusReconnectsOnce` (`remote`, the `Status` seam between the lost request and the reconnect) | `reconnect` without the re-check |
| G34 | PS amendment, built in 0046's CS2 (*record pass 18, 2026-12-22*) | the MADR's A.6.1 list of HFSC tests, unchanged; `TestProtocolDefaultsAreHFSC` (`fleet/internal/handshake`) | `HFSCProtocol()` sets `SelectEcho`; `Hello.Ext` given a JSON name |
| G35 | PS amendment (0046 CS2) | `TestExtensionAppendedAfterServerNonce`, `TestExtensionElementBound`; *record pass 21, 2026-12-22:* `TestHandshakeLabelsDistinct` (`fleet/cssa/wire`) | `Extend` spliced in before the result's members; `AppendLP` without its bound; *record pass 21:* a CSSA label set to `"hfsc/1 server proof"`; a CSSA label left empty |
| G36 | PS amendment (0046 CS2) | `TestProtocolDecodesHello` | `onHello` decoding `Hello` whatever `DecodeHello` holds |
| G37 | PS amendment (0046 CS2) | `TestUsableSeesHelloAndProfile`; *record pass 21, 2026-12-22:* `TestUnknownCredentialNeverUsable` | the call skipped when the lookup finds nothing; the profiles passed before selection; *record pass 21:* `found &&` removed |
| G38 | PS amendment (0046 CS2) | `TestSelectEchoesOffer`; *record pass 21, 2026-12-22:* `TestSelectEchoRefusesUnlistedOrRepeated` | echo mode intersecting with the settings; *record pass 21:* the offer echoed without the listed check; the repeat check removed |
| G39 | PS amendment (0046 CS2) | `TestClientRequiresEchoedProfiles`; `TestProofCompareConstantTime` unchanged | the subset check kept under echo; the loop replaced by `slices.Equal` |
| G40 | PS amendment (0046 CS2) | `TestPreLookupRefusalBeforeLookup` | `PreLookup` after the lookup; the reply dropped |
| G41 | PS amendment (0046 CS2) | `TestAuthorizeShapesResultAfterProof`, `TestRefusalOnlyAfterProof` | `Authorize` called before `Verify`; called when `usable` is false |
| G42 | PS amendment (0046 CS2) | `TestProtocolSchemasConform` (`schema_test.go`) | CSSA's `clientNonce` pattern widened; HFSC's `profiles` `maxItems` 9; CSSA's `sessionId` not required; CSSA's `HelloResult` left open |
| G43 | P3 (*record pass 19, 2026-12-22; P3 pass 7*; race) | `TestUncertainExpiryRechecksEngine` (`broker`; four cases through the unexported status seam; *record pass 20, P3 pass 8:* and `TestUncertainExpiryCommittedRetryHoldsT7` and `TestPlainExpiryNeverAsksEngine`) | the re-check removed; a failed `Status` dropping the allocation; a committed answer not recorded; *record pass 20, P3 pass 8:* the T7 block restored before the expiry check |
| G44 | PS amendment (0046 CS2; *record pass 21, 2026-12-22*) | `TestHookPanicClosesSilently` (`extension_test.go`, five cases) | the `recover` removed; a recover that sends a JSON-RPC error reply |
| G45 | P4 (*record pass 22, 2026-12-22*) | `TestValidatorSeesStagedObject`, `TestValidatorNotMediaCode` (`fleet/hfsc`, `validator_test.go`); the existing `fleet/hfsc` and `broker` tests re-run | `staged` limited to the first 4,096 bytes; `ErrNotMedia` mapped to `CodeMediaType` |
| G46 | P4 (*record pass 22*; race) | `TestStoreDerive` (`fleet/hfsc`, `derive_test.go`) | the cache keyed by digest without the preset; the one-at-a-time limit removed; the view charged to the `image` pool |
| G47 | P4 (*record pass 22*) | `TestNameSanitized` through `NameFromOrigin`; `TestFetchedNameSanitized` (`httpsrc`) | `httpsrc` returning the raw `Content-Disposition` file name |
| X1 | P4 | `TestAllowlist` | the allowlist checked after `begin` allocates |
| X2 | P4 | `TestSniffCompatibilityTable`, `FuzzSniffTable` | `audio/mpeg` accepted on any 11-bit frame sync without the version, layer and bitrate checks; `audio/ogg` accepted on an `audio/ogg` sniff, which the sniffer never returns |
| X4 | P4 | `TestPixelBomb` (*record pass 25:* and G56's test) | the limit checked after decode |
| X5 | P4 | `TestOriginalUnchanged` | EXIF stripped on store |
| X6 | P4 | `TestSVGRejected` | `image/svg+xml` added to the image allowlist |
| X7 | P4 | `TestDerivationCached` | the cache keyed by digest without preset |
| X8 | P4 | `TestExifOrientationApplied` | Orientation 6 ignored |
| X9 | P4 | `TestDerivationBounds` | the decoded-pixel bound computed at 4 bytes per pixel; an animated WebP decoded as its first frame |
| X11 | P4 | `TestProbeFailureNonFatal` | a probe error returned from `Validate` (*record pass 25:* re-anchored to G56's branch, where a header that does not read now returns) |
| N1 | P4 | `TestDialGuardPrefixes`, `TestRebinding` | `64:ff9b:1::/48` removed from the generated table; the guard applied to the resolved name rather than the dialed IP |
| N2 | P4 | `TestRedirectPolicy` | an `https` to `http` redirect allowed |
| N3 | P4 | `TestReprDigestMismatch` | `Repr-Digest` ignored |
| N4 | P4 | `TestResumeRules` (*record pass 22, 2026-12-22:* its `200` case asserts `httpsrc.ErrRestart` and, through an `hfsc.Store`, no object, charge or publication left) | a weak `ETag` accepted for resume; *record pass 22:* the `200` body appended after the old prefix; `ErrRestart` replaced by an unwrapped error |
| N6 | P4 | `TestWatchPageNotMedia` | a `text/html` response stored as `binary` |
| N9 | P4 (*record pass 22, 2026-12-22*) | `TestURLRules` | the userinfo check removed; the port check removed; `MaxResponseHeaderBytes` left at Go's default |
| N10 | P4 (*record pass 22*) | `TestRedirectTargetsRevalidated` | `CheckRedirect` checking only N2's count and downgrade |
| N11 | P4 (*record pass 22*) | `TestNoProxyNoCookies` | `Transport.Proxy` set to `http.ProxyFromEnvironment`; a cookie jar on the client |
| N12 | P4 (*record pass 22*; race) | `TestFetchTimeouts` | the no-progress timer not restarted on progress (*record pass 25:* re-anchored for G59: armed once at the headers, never re-armed); `http.Client.Timeout` set to the headers bound |
| N13 | P4 (*record pass 22*) | `TestContentLengthOverMax` | the length check removed |
| N14 | P4 (*record pass 22*) | `TestContentEncodingRefused` | compression left on with no `Accept-Encoding` header; the `Content-Encoding` check removed |
| N15 | P4 (*record pass 22*) | `TestTLSVerificationAlwaysOn` | `InsecureSkipVerify` set; `MinVersion` lowered to TLS 1.0 |
| N16 | P4 (*record pass 22*) | `TestErrorsAndLogsCarryNoURL` (*record pass 25:* with two unparsable redirect `Location` cases) | the `*url.Error` returned as `http.Client.Do` gives it; *record pass 25:* the `Location` case removed from `scrubErr` |
| N17 | P4 (*record pass 22*) | `TestNoPrivateRangeOverride` | an exported `Options.AllowPrivate` that the guard honours |
| N18 | P4 (*record pass 22*) | `TestMisdeclaredMediaTypeRefused` | an image fetch falling back to the sniff when the type is `application/octet-stream` or absent |
| P7 | P4 | `TestVideoDirectMediaOnly`, `TestVideoDeriverContract` | a watch-page URL accepted; the contract test accepts a deriver whose output is not an image |
| G48 | P4 (*record pass 23, 2026-12-22*) | `TestSpecialTableMatchesSnapshot` (`httpsrc`) | one prefix removed from the committed generated table; one row of a scratch snapshot changed |
| G49 | ~~P5 (`hfscmcp`, if it fetches) or~~ P6 (MagicTools), the first adopter to fetch URLs (*record pass 23, 2026-12-22*; *record pass 26, 2026-12-22:* `hfscmcp` fetches no URL, so not P5) | `TestFetchRestartRetriedOnce` (the adopter's package) | the retry removed; the retry reusing the first operation key; a third attempt made |
| G50 | P4 (*record pass 24, 2026-12-22*) | `TestRequirementsNotAboveRoot`; the root's `go list -m all` diff, its `go test ./...` on the Linux machine and the Windows laptop (native), its build and vet for three `GOOS` and its lint, recorded in P4's execution record | fleet's `x/sys` at `v0.52.0`; the root's `x/text` left at `v0.44.0`; P1's G1/F2 `x/text` plant re-anchored to `v0.45.0` |
| G51 | P4 (*record pass 24*) | `TestDerivedViewKeepsPoolAfterReopen` (`fleet/hfsc`, `derive_test.go`) | recovery charging `poolOf(p.Class)` whatever `Pool` says; the view's publication with no `Pool`; the fallback for an absent `Pool` removed; *record pass 25:* admission checking `poolOf(u.pol.Class)` (`TestDeriveAdmitsInSourcePool`) |
| G52 | P4 (*record pass 24*) | `TestSharedIngestType` (legs A, B, C), `TestSharedIngestTypeAfterRestart`, `TestObjectTypeMigration` (`fleet/hfsc`, `shared_type_test.go`) | `newPublication` reading `anyPubOf`; `publishFor` not passing the flight's type; `.parts` without the type; the migration taking the latest publication; the migration not writing back; a deduplicating commit not typing an untyped object |
| G53 | P4 (*record pass 25, 2026-12-22*) | `TestImagePresets` (`media`) | `fit-1024` renamed `thumb-256`; the `fit-512` edge set to 256 |
| G54 | P4 (*record pass 25*) | `TestDeriveSourceRevokedMidway` (`fleet/hfsc`) | the removal call deleted |
| G55 | P4 (*record pass 25*) | `TestPolicyBounds` (`httpsrc`) | the room computed as `max-off+1` again; `New`'s check removed |
| G56 | P4 (*record pass 25*) | `TestUnreadableHeaderDownloadOnly` (`media`; *2026-12-22:* with GIF and WebP cases) | `DownloadOnly` not set for a header that does not read; `Derive`'s download-only check removed; *2026-12-22:* the rule narrowed to JPEG and PNG |
| G57 | P4 (*record pass 25*) | `TestDerivePanicRecovered` (`media`); `FuzzDerive`'s 60 s smoke | the `recover` removed; `ErrNotMedia` not mapped to `not_media`; the warning record dropped; *(2026-12-22)* the source's digest put back in the warning record |
| G58 | P4 (*record pass 25*) | `TestRefusalClasses` (`httpsrc`) | each of the six classes returned as an unexported error (six plants) |
| G59 | P4 (*record pass 25*; race) | `TestStallTimerPausedWhileUnread`, `TestFetchTimeouts` (`httpsrc`) | the timer left running after a read returns |
| G60 | P5 (*record pass 26, 2026-12-22*) | `TestLiveConfiguresChild`, `TestDeliverWithoutLiveFails` (`hfscmcp`); `TestGrantHiddenFromEveryLayer` (G8) through `RegisterTools` and through `Live` alone *Record pass 28:* `TestIngesterForRoutes`, `TestDeliverNoAuthority`, `TestRegisterToolsNeedsAuthority` | `Live`'s `RedactMeta` call removed; the context link not added; `Deliver` falling back to a zero `Options`; `RegisterTools` not calling `Live`. ~~The duplicate-`Live` check waits for the owner (MADR record pass 26's open question)~~ ruled as G64; *record pass 28:* `IngesterFor`'s linkable check removed; `Deliver`'s authority check removed; `RegisterTools`' authority check removed |
| G61 | P5 (*record pass 26*) | `TestDescriptorCarriesAudience` (`fleet/hfsc`, `audience_test.go`); `TestForeignAudienceUnavailable` (A6, with its `Principal` cases) | `descriptor()` not filling `Audience`; `Options.Audience` compared when `Principal` is set; A6's |
| G62 | P5 (*record pass 26*) | `TestImportBoundaries` (L3) and `TestImportRefusedGoMCPLib` (`fleet/boundary_test.go`) | a go-mcp-lib import in a non-test `hfsctest` file; one in a `fleet/hfsc/media` `_test.go` file; the case without its `testOnly` condition (`TestImportRefusedGoMCPLib` FAILs); control: one in an `hfsctest` `_test.go` file passes |
| G63 | P5 (*record pass 26*) | `TestCorruptPartReadFails` (`hfscmcp`); *record pass 27, 2026-12-23:* `TestCorruptPartFindFails` and `TestCorruptPartExportFails` | the part digest not verified before sending (M5's); the integrity failure mapped to `mcp.ResourceError(uri)`; a result returned with the parts read before the failure; *record pass 27:* `hfsc_find` ignoring its read error; `hfsc_export` sending the bytes read before the failure |
| G64 | P5 (*record pass 26, ruled 2026-12-22*) | `TestLiveTwiceFailsRequest` (`hfscmcp`) | the second link replacing the context's options instead of failing the request |
| G65 | P5 (*record pass 27, 2026-12-23*; race) | `TestEmptyAudienceUnrestricted` (`hfscmcp`; its remote leg starts a test broker) | the comparison back to plain inequality; the exemption widened to an empty principal |
| G66 | P5 (*record pass 27, 2026-12-23*) | `TestSocketPathAtPlatformLimit` (`fleet/internal/ipc`, `listen_unix_test.go`, Linux and macOS) | `pathLimit` back to 108 on Linux (`goos` linux) |
| G67 | P5 (*record pass 28, 2026-12-23*) | `TestDerivedViewTakesRequestedPublication` (`fleet/hfsc`, `audience_test.go`; the derive path and the cached-view path); G71's foreign-view case in `hfscmcp` | `newPublication` taking the digest's latest publication again; the times clamped to the latest publication while the audience is the requested one's |
| G68 | P5 (*record pass 28*; race) | `TestDeliverPreview` (`hfscmcp`; its busy leg holds a derivation on a goroutine) | a preview failure answered `isError`; the whole-result check removed; the own-store condition removed |
| G69 | P5 (*record pass 28*) | `TestMalformedGrantRefused` (`hfscmcp`; its expiry leg starts a test broker) | a malformed grant read as no grant; an unparseable `expiresAt` dialled as the zero time |
| G70 | P5 (*record pass 28*) | `TestFindSingleScan` (`hfscmcp`; *pass 8:* `\Qa` and `b\Qa)`) | the restart wrapper from the raw pattern text (*pass 8*); each restart without context; an empty match advancing one byte with its restart not re-aligned to a rune; an empty match at the previous match's end reported |
| G71 | P5 (*record pass 28*) | `TestExportView` (`hfscmcp`) | the pre-fix code (the view opened into the source's variable, the latest publication's audience); `Derive`'s error ignored; the `Store`-nil check removed; the source closed before the view opens |
| G72 | P5 (*record pass 28*) | `TestPathLimitPerGOOS` (`fleet/internal/ipc`, `listen_unix_test.go`, Linux and macOS) | FreeBSD's limit back to 107 |
| G73 | P5 (*record pass 29, 2026-12-23*) | `TestPreviewSkipLogged` (`hfscmcp`; a test broker) | the record carrying the link's URI; the skip not logged; a nil `Logger` falling back to `slog.Default` |
| G74 | P5 (*record pass 29*) | `TestPathLimitPerGOOS` (G72's) | FreeBSD's limit back to 107 |
| G75 | P5 (*record pass 29*) | `TestPublishDerivedFromTakesLatest` (`fleet/hfsc`, `audience_test.go`; added at pass 8) | `latestOf` choosing the earliest-expiring publication |
| G76 | P5 (*record pass 29*; race) | `TestExportView` (G71's busy leg, on a store with two leases) | the source closed before the view opens (G71's) |
| G77 | P5 (*record pass 29*) | `TestDeliverInline` (M8's; an audio leg added at pass 8) | the class check naming only video |
| G78 | PS amendment 2, built in 0046's CS2 part (b) (*record pass 30, 2026-12-24*) | `TestEndpointNameDefaultsAreHFSC`, `TestEndpointNamed` (`fleet/internal/ipc`; the pipe legs on the Windows laptop) | the empty name mapped to `run/.sock`; a named listener's temp directory still `hfsc-`; the pipe infix left `-hfsc-` for a named listener |
| G79 | PS amendment 2 (*record pass 30*) | `TestSocketPathAtPlatformLimit`, its `cssa` leg (Linux and macOS) | the length checked on `broker.sock`'s path for every name; the fallback's socket named `broker.sock` |
| G80 | PS amendment 2 (*record pass 30*; *record pass 31, 2026-12-24:* `hfsc` and `broker` reserved) | `TestEndpointNameRefused` (`fleet/internal/ipc`; *record pass 31:* with `hfsc` and `broker`) | the name check removed; *record pass 31:* the reserved names left out of the check |
| G81 | P9 (*record pass 33, 2026-12-24*) | `TestExtendViewCappedAtSource` (`fleet/hfsc`, `retention_test.go`) | the cap left at the view's own `MaxExpiry`; the source's revoked check removed |
| G82 | P9 (*record pass 33*) | `TestViewUnreadableAfterSourceRevoked` (`fleet/hfsc`, `audience_test.go`) | the source check removed; the check made by digest; `ReadDir` left unchecked |
| G83 | P9 (*record pass 33*) | `TestDerivedRecordCarriesSource`, `TestLegacyDerivedRecordFailsClosed` (`fleet/hfsc`, `persist_test.go`) | `source` not persisted; a record with no `source` read as allowed |
| G84 | P9 (*record pass 34, 2026-12-24*) | `TestSourceChoiceSkipsUnreadableChain` (`fleet/hfsc`, `chain_test.go`) | `latestOf` left at the own-flags check; `sourceOf` left at the own-flags check |
| F7 | P5 (entry) | `fleet/go.mod` requires `github.com/maccavelli/go-mcp-lib v0.2.0`; `fleet_boundary_check.py --case requires-core-tag` ok; `go list -m github.com/maccavelli/go-mcp-lib@v0.2.0` resolves through the proxy; `TestLinkShape` and `TestDeliverAutoThresholds` built on `mcp.ResourceLinkResult` and `mcp.ImageResult` | a scratch `fleet/go.mod` left at `v0.1.0` with `hfscmcp` calling `mcp.ResourceLinkResult` fails the fleet build; a scratch `fleet/go.mod` naming a go-mcp-lib pseudo-version, `FAIL requires-core-tag` |
| A1 | P0 (scratch check); P5 | `TestGrantRoundTripParamsMeta` | the grant written into the tool arguments instead of `Meta.Additional` |
| A20 | P0 (scratch check); P5 | `TestChildHandlerCannotSeeGrant` (*record pass 5, 2026-12-15:* the removal made through go-mcp-lib's pre-observation hook, G8; P0's finding 1; *second set:* the handler's `Params` has no key while `RedactedMeta` returns the grant; the layers are G8's test) | ~~the wrapper does not delete the key from `RequestContext.Params`~~ *record pass 5, second set, 2026-12-15:* no longer applies, because no `hfscmcp` wrapper deletes the key (go-mcp-lib's `RedactMeta` does, G8); the plant is G8's: the `RedactMeta` call removed, so the handler's `Params` carries the key |
| M12 | P0 (scratch check); P5 | `TestDeliverSendsProgress` *Record pass 28:* `TestDeliverProgressTotalAndIntegerToken` | progress not sent when the request carries a `progressToken`; *record pass 28:* `total` never set; an integer token dropped |
| A6 | P5 | `TestForeignAudienceUnavailable` (*record pass 26 (G61):* the audience from `Descriptor.Audience`, the principal from `Options.Principal` or `Options.Audience`; *record pass 27 (G65):* an empty audience is G65's) *Record pass 28:* `TestToolTargetsAndBusyOpen`'s busy leg | the audience check skipped on resource read; *record pass 26:* G61's; *record pass 28:* every open failure answered "unavailable" |
| A8 | P5 | `TestNoInlineFallbackOnAuthFailure` *Record pass 28 (G69):* and `TestMalformedGrantRefused` | `Deliver` falls back to inline bytes when the broker handshake fails; *record pass 28:* G69's |
| A11 | P5 | `TestGrantIgnoredWithoutEndpoint` | a grant honoured with `BrokerEndpoint` empty, so a dial is attempted |
| M1 | P5 | `TestLinkShape` *Record pass 28:* `TestLinkTitles` | `Link` builds the URI from local `Authority` instead of `Receipt.URI`; *record pass 28:* the document and JSON titles, each changed |
| M2 | P5 | `TestBlobReadExact`, `TestTextReadEscapingBudget` (*record pass 4, 2026-12-15:* with a case each for `<`, `&` and U+2028: a valid UTF-8 object within the budget raw and over it escaped is not served as text) | the escaped length taken as the raw length; *record pass 4, 2026-12-15:* the scan counting `<`, `>`, `&`, U+2028 and U+2029 at their raw length |
| M3 | P5 | `TestOversizeReadReturnsManifest` | an over-budget read returns `-32602`; a truncated blob |
| M4 | P5 | `TestManifestShape`, `FuzzManifestParse` *Record pass 28:* `TestParseManifestRejects` | the manifest lists its parts; *record pass 28:* each of `parseManifest`'s checks removed, and `manifestURI`'s scheme check |
| M5 | P5 | `TestPartsConcatenate` | the part digest not verified before sending (*record pass 26 (G63):* also caught by `TestCorruptPartReadFails`, the outcome being `-32603` with no bytes) |
| M6 | P5 | `TestReadToolEncodedBound` (*record pass 4, 2026-12-15:* with cases reading 20,000 bytes from an object of `<` and from one of U+2028, each slice ≤ 20,000 bytes encoded in a result < 24,000) *Record pass 28:* `TestReadToolEdges` | the shortening loop measures the raw slice, not its escaped form; *record pass 4, 2026-12-15:* the scan counting `<`, `>`, `&`, U+2028 and U+2029 at their raw length; *record pass 28:* the class check removed; the rune skip removed; the UTF-8 check removed |
| M7 | P5 | `TestExportOversizeNamesViews` *Record pass 28:* `TestExportRefusals`; the view path is G71's | the `isError` names no view; *record pass 28:* the mode check, the download-only check (G56) and the result check, each removed |
| M8 | P5 | `TestDeliverAutoThresholds` *Record pass 28, 2026-12-23:* and `TestDeliverInline` (`Inline`, `Auto`'s fall-back to a link, the inline refusals) | the inline pixel limit ignored in `Auto`; *record pass 28:* `Inline` falling through to `Auto`'s rule; an `Inline` failure turned into a link; an `Auto` read-back failure returned as `isError`; the `readMax` check removed; the no-inline-form check removed; the UTF-8 check removed |
| M9 | P5 | `TestResourceNotFoundUniform` *Record pass 28:* `TestToolTargetsAndBusyOpen`, `TestURIParseRejects` | an expired publication answered with `-32002`; a `reason` member added to `data`; *record pass 28:* an unknown tail read as the object; uppercase hexadecimal accepted |
| M11 | P5 | `TestFindBounds` *Record pass 28:* `TestFindEdges`; the scan semantics are G70's | `max_matches` unbounded; *record pass 28:* the class check removed; the context check removed; the snippet's rune trims removed; the result check removed |
| M13 | P5 | `TestHostCancelAbortsUpload` | `Deliver` detaches the upload from the call's context |
| M14 | P5 | `TestOwnedNoGrantNoLocalLink` *Record pass 28:* `TestIngesterForRoutes`, `TestOwnedNoGrantEdgeOver`, `TestNoGrantInlineClassChoice` | an owned child with no grant links to its own store; *record pass 28:* `linkResult`'s linkable check removed; `classOfType` ignoring `spec.Class`; `essence` keeping the parameters |
| M15 | P5 | `TestReadCacheFields` (the wire result carries `cacheScope: "private"`, `ttlMs: 0` and no per-result override) | a scratch `hfscmcp` that adds a per-result cache override to the result `_meta` |
| M16 | P5 | `TestNoChildHFSCTools` | `RegisterTools` ignores a configured `BrokerEndpoint`; *record pass 26 (G60):* a child's `Live` registering the tools |
| P2 | P5 | `TestDuckDuckGoConsumerContract` (fake producer in `hfsctest`; *record pass 26 (G62):* the test a `_test.go` file, which may import go-mcp-lib, and the fake producer package code, which may not) | the fake producer under a grant uses `Auto` instead of `Link` |
| P3 | P5 | `TestDefaultsMatchRecord` (frame plan, windows, timeouts, budgets in sections 6, 7, 10) | frame-plan row 3's window changed from 4 to 8 |
| P5 | P5 | `TestStandaloneDeliverLinksAboveInlineMax` | a standalone server inlines above `InlineMax` |
| P6 | P5 | `TestPublicationURIOpaque` | the URI built from the digest |
| F4 | P5 | `fleet_consumer_smoke.py` case `consumer-build` with the eight HFSC packages in `PACKAGES`; `ci_contract_check.py` exit 0 with its fleet cases unchanged | one HFSC package dropped from the consumer's imports, `FAIL consumer-build`; `working-directory: fleet` removed from a fleet step fails its contract case (0048 G11) |
| F6 | P5 (tag step) | with `<tag>` the tag as a parameter: 0048 section 7's P2 evidence (two `ls-remote` lines; the proxy's `go list -m`; `fleet_consumer_smoke.py --version <tag>`, `consumer-tagged` ok); a Python read that `fleet/CHANGELOG.md` has a heading for `<tag>` naming AF5 and AF6 when it is the first tag after `fleet/v0.2.0`; K2's case; `changelog-source` ok | `--version fleet/v0.9.9` fails in resolution (0048's); a scratch CHANGELOG with no heading for `<tag>` fails the read; a scratch entry repeating the `changelog-source` phrase, `FAIL changelog-source` |
| K2 | P5 (tag step) | ~~the new case `fleet_boundary_check.py --case changelog-unreleased --version <tag>`: every `fleet/cssa/...` package directory present in the tag's tree is named in the entry's "unstable, unreleased" list (if 0046's CS3 built the case first, P5 reuses it unchanged)~~ *(corrected 2026-12-15: reused unchanged, that case would check `fleet/hfsc` from CS3, not `fleet/cssa`)* one engine-agnostic case, name pinned for 0046's PLAN: `fleet_boundary_check.py --case changelog-unreleased --version <tag> --engine <hfsc\|cssa>`. `--engine` names the engine whose tag it is; the case reads the engines from a fixed table in the script (`hfsc` → `fleet/hfsc`, `cssa` → `fleet/cssa`), and every package directory of every other engine present in the tag's tree must be named in the `<tag>` entry's "unstable, unreleased" list. P5 runs it with `--engine hfsc`, CS3 with `--engine cssa`; whichever lands first adds it, the other only calls it *Record pass 28, 2026-12-23 ("Fix all in pass 7"):* the case reads the tag's tree and its `fleet/CHANGELOG.md`, never the working tree; new tests `unreleased-reads-tagged-changelog`, `unreleased-ignores-untagged-package`, `unreleased-tag-absent`; the `unreleased-*` cases run over a committed, tagged stand-in | `--engine hfsc`: a scratch entry omitting one present `fleet/cssa` package, `FAIL changelog-unreleased`; `--engine cssa`: a scratch entry omitting one present `fleet/hfsc` package, `FAIL changelog-unreleased`; a missing or unknown `--engine`, `FAIL changelog-unreleased` naming the option; control: a scratch tree with no package of the other engine and an empty list passes; *record pass 28:* the entry read from the working tree; the packages walked from the working tree; an absent tag read as the working tree; an omission not reported; the engine filter inverted (the earlier two input plants, which edited the working tree's `fleet/CHANGELOG.md`, are re-anchored here: the check no longer reads it) |
| G4 | P5 (after Gate R's stop-rule check) | `TestBudgetsFollowFrameBytes`: with `FrameBytes` 16 MiB, `readMax` is 12,533,760 and `partSize` 8,388,608; an object of `readMax` bytes reads as one blob, and one 8 MiB part reads exactly, ~~through an in-memory go-mcp-lib `v0.2.0` client and server~~ *record pass 4, 2026-12-15 (0024 V52):* through go-mcp-lib `v0.2.0`'s `transport.IO` over pipes with `FrameBytes` 16 MiB on both peers, and through its HTTP pair with `FrameBytes` and `EventBytes` 16 MiB on both peers (`transport.InMemory` stays at 4 MiB). *Record pass 27, 2026-12-23 ("Trim G7 and G4 (Recommended)"):* the `readMax` object over both transports, the 8 MiB part over `transport.IO` only *Record pass 28:* `TestOptionsValidate` (G7's option bound too) | a scratch `hfscmcp` that clamps `readMax` to the 4 MiB default frame's 3,096,576; *record pass 28:* each of `validate`'s three checks removed |
| G7 | P5 (after Gate R's stop-rule check); P6 (MagicTools' wiring) | `TestReaderFrameNotBelowSender` (*record pass 4, 2026-12-15*): (1) `hfscmcp` computes `readMax` and `partSize` from its `FrameBytes` option alone, `0` giving the 4 MiB defaults; (2) over `transport.IO` pipes, sender 16 MiB and reader at the default, a 5 MiB read ends the reader's session with `ErrResourceLimit`, and with both at 16 MiB it is delivered (0024 V47); *record pass 27, 2026-12-23 ("Trim G7 and G4 (Recommended)"):* (1)'s reads at `FrameBytes` 0 and 1 MiB only, the 16 MiB budgets being G4's; (3) P6: MagicTools' server `Limits`, each Command client's `Limits` and `hfscmcp`'s option are built from the one configured value, with `EventBytes` raised with it | `hfscmcp` taking its frame from a package constant instead of its option fails (1); MagicTools' wiring with the Command client on default `Limits` while the server's frame is 16 MiB fails (3) |
| G5 | P5 (after Gate R's stop-rule check) | `TestResourceNotFoundUniform` (M9) and `TestForeignAudienceUnavailable` (A6) assert over an in-memory client that the wire error is `-32602` with `data` exactly `{"uri": <requested uri>}`, built with `mcp.ResourceError` | a scratch `hfscmcp` that returns a plain Go error for an expired publication (no `data`) |
| G8 | P5 (after Gate R, with the pre-observation hook record, Q9; *record pass 5, 2026-12-15*) | `TestGrantHiddenFromEveryLayer`: over a go-mcp-lib client and server at the tag carrying the hook (*second set:* `v0.2.0` carrying 0024 and 0025, or `v0.3.0` under H26's fallback), with the grant in `Meta.Additional` and `hfscmcp` having called `RedactMeta("io.github.maccavelli/hfscGrant")`, an adopter's `Observation` layer, an `Authorize` layer, an `Admission` layer, a user link and a log capture at trace level each see no grant key or value, and the tool's delivery path receives the grant (A1) through `RedactedMeta`, its `grantId`, `secret` and `expiresAt` equal to the values sent | ~~the strip moved from the hook to the first user link, so the grant leaks to the `Observation` layer, FAILs naming that layer; the hook not installed FAILs naming every layer and the log capture~~ *second set:* the `RedactMeta` registration replaced by a deletion in the first user link, so the grant leaks to the `Observation` layer, FAILs naming that layer; the `RedactMeta` call removed FAILs naming every layer and the log capture |
| A5 | P6 | `TestGrantCanaryAbsent` (trace level): the canary absent from the log file, Badger, `GlobalLogBuffer`, the ring buffer, the MCP log bridge, `get_internal_logs` output, proxy history and results; *record pass 5, second set, 2026-12-15:* with G9's case `child-decode-failure` | the frame tap formats before redacting; the echoed key not removed from a child result; *second set:* the by-value scrub disabled (G9's plant) |
| G9 | P6 (*record pass 5, second set, 2026-12-15*; owner ruling on go-mcp-lib 0025's H12, "Broker scrubs by value (Recommended)") | `TestGrantCanaryAbsent` (A5), case `child-decode-failure`: a test child answers the proxied `tools/call` with go-sdk v1.8.0's invalid-params reply (`mcp/shared.go:349`'s form, the params with the grant canary quoted in its message); the canary's `secret` and `grantId` reach no log (the log file, Badger, `GlobalLogBuffer`, the ring buffer, the MCP log bridge), no `get_internal_logs` result and no relayed error, and the relayed error keeps its code `-32602` | the scrub disabled in a scratch copy, so the canary appears in the trace log and the relayed error; FAILs naming each sink |
| A7 | P6 | `TestNoGrantWithoutOptIn` | a grant minted for `ORCHESTRATOR_ENABLED: "1"` with no `hfsc.produces` entry for the tool |
| A10 | P6 | `TestInboundGrantStripped` | inbound `_meta` copied to the outbound request |
| A21 | P6 | `TestOutboundMetaAllowlist` | the allowlist built by copying inbound `_meta` and deleting known keys |
| A22 | P6 | `TestSecondaryInstanceNoBroker` | a secondary starts a broker |
| A23 | P6 | `TestNoPromotionWhenPrimaryExits` | a secondary retries `ListenPrimary` when the primary exits |
| A24 | P6 | `TestPrimaryDegradedWhenBrokerFails` | a broker start failure exits the process; without a `Store`, the oversize block truncated instead of the `isError` |
| L7 | P6 | `TestPrimaryBoundBeforeFirstSpawn` | `ipc.ListenPrimary` moved back after `executeBootSequence` |
| P1 | P6 | `TestNoLegacyCarrier` | a scratch file holding `HFSC_FINALIZE\|` fails, naming it |
| P8 | P6 | `TestLegacyChildRejected` | a result with `Meta.hfsc_stream` passed through |
| P10 | P6 | `TestSecondaryInstanceNoBroker`, `TestPrimaryBoundBeforeFirstSpawn`, `TestNoPromotionWhenPrimaryExits` | A22's, L7's and A23's plants |
| U2 | P6 | `TestNoLegacyCarrier` (matches only `HFSC_STREAM\|`, `HFSC_FINALIZE\|`, the `hfsc_stream` meta key and the identifiers retired in section 14) | a scratch file holding `HFSC_FINALIZE\|` fails, naming it; control: a scratch file holding only `HFSC_LLM_TRACE\|` passes |
| U3 | P6 | `TestHFSCLegacyCountersRemoved`~~, `TestDashboardHFSCKeysProduced`~~ | `HFSCSweptStale` restored with its snapshot key fails the first~~; a scratch renderer reading `hfsc_success` fails the second~~. *Note 2026-12-30 (0063 row O16, owner ruling, verbatim: "Drop them (Recommended)"):* the second test and its plant are dropped |
| U4 | P6 | `TestOrphanStreamTTLRetired` | the template line restored fails; a strict YAML decoder in a scratch copy fails the load |
| U5 | P6 | `TestTier1ReplacementEveryProxiedTool`; `TestPrimaryDegradedWhenBrokerFails` (A24) for the no-`Store` case | the replacement gated on `proxyIsRingBufferTarget` again fails; centre-truncation restored for a non-target tool fails |
| U6 | P6 | `TestStructuredContentNeverDiverted` | the diversion at `internal/handler/proxy_service.go:468-477` (as re-grounded) restored fails the first case |
| U7 | P6 | `TestLegacyArtifactsRemovedOnce`; `TestNoLegacyCarrier` finds no `StartCleanupSweep` | the migration step skipped leaves the files and fails; `StartCleanupSweep` restored fails U2's gate |
| I1 | P6 | ~~`TestDashboardHFSCKeysProduced`~~ *Note 2026-12-30 (0063 O16, "Drop them (Recommended)"):* dropped; U3's `TestHFSCLegacyCountersRemoved` shows the keys deleted, and no test catches a renderer left reading one (accepted gap) | ~~a scratch renderer reading a key the snapshot no longer produces~~ none |
| I2 | P6 | `TestNoLegacyCarrier` with U2's control | U2's |
| I3 | P6 | `TestPrimaryBoundBeforeFirstSpawn`, on whichever `main.go` P6 starts from | `ipc.ListenPrimary` moved back after `executeBootSequence` |
| I5 | P6 | `register_inventory_lock_test.go`, `inventory_titles_test.go`, `inventory_annotations_test.go` with the four HFSC rows, at the count P6 starts from (18, or 14 after 0050-REPORT's removal) | one HFSC tool's registration removed fails the inventory lock |
| K3 | P6 (extended by 0046 CS4, CS5 and 0047 LV2) | `TestTestsIsolateFromLiveService`: every test function in the root module and in `fleet/` that calls `ipc.ListenPrimary`, `ipc.AuthFilePath`, `config.DefaultCacheDir` or `hfsc.DefaultRoot` (*record pass 4, 2026-12-15:* or `config.DefaultConfigDir`, `config.DefaultDataPath` or `config.DiscoverIDEConfig`), directly or through a listed helper (*record pass 4, 2026-12-15:* the nine of MADR K3), sets ~~the five~~ ~~the eight~~ ~~the nine~~ the fourteen variables first (MADR record pass 4: `LOCALAPPDATA`, `TMP`, `TEMP` added, G3; `USERPROFILE` added, standing rule, follow-up P4-1 closed; *2026-12-15:* `APPDATA`, `XDG_CONFIG_HOME`, `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_DB_PATH` and `MCP_MAGIC_TOOLS_CONFIG` added, standing rule) | a scratch test calling `ListenPrimary` without the pipe override; one calling `AuthFilePath` without `XDG_RUNTIME_DIR`; G3's (~~the first five set~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` set, `LOCALAPPDATA` not); one setting every variable except `USERPROFILE`; *record pass 4, 2026-12-15:* one calling `config.DiscoverIDEConfig` that sets every variable except `APPDATA`; one calling the helper `ipc.WriteAuthFileAtomic` that sets every variable except `XDG_RUNTIME_DIR`; each FAILs naming the test (and the variable, where one is missing); control: the `APPDATA` test with all fourteen set passes; *owner ruling, 2026-12-15 (P4-2 closed):* a scratch test that sets an override to `""` and leaves `APPDATA` unset FAILs, naming the test and the variable; control: the same `""` override with all ten OS variables set to `t.TempDir()` values passes |
| G3 | P6 (with K3) | `TestTestsIsolateFromLiveService` checks all ~~eight~~ ~~nine~~ fourteen variables (*record pass 4, 2026-12-15*); an explicit `""` override passes only with the ten OS variables set (P4-2 closed) | a scratch test that sets ~~the first five~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` but not `LOCALAPPDATA` FAILs, naming the test and the variable; a scratch test that sets every variable except `USERPROFILE` FAILs, naming the test and the variable; *record pass 4, 2026-12-15:* a scratch test that sets every variable except `APPDATA` FAILs, naming the test and the variable; control: the same test with all ~~eight~~ ~~nine~~ fourteen set passes |
| K1 | P6; 0046 half verified by 0046's PLAN | `TestPrimaryBoundBeforeFirstSpawn` (L7) and `TestNoLegacyCarrier` (U2) on the S4 change's tree; 0046's `TestSecondaryInstanceHasNoCollector` and `TestSpawnLogSignal` (which also asserts `MCP_HFSC_ENDPOINT` is kept) are verified by 0046's PLAN in CS5 | `ipc.ListenPrimary` moved back fails L7; the go-sdk handler restored fails U2 (it names `HFSC_STREAM\|`); the CS5 plant is 0046's |
| U8 | P6; 0025 half verified by 0025's PLAN | `TestHFSCLegacyCountersRemoved` (U3) and `TestNoLegacyCarrier` (U2) after P6, with the two-counter entry removed from `TestDeclaredCounterHasWriterAndReader`'s allow-list; 0025's `TestLifecycleAndHFSCCountersWired`, narrowed to E1, is verified by 0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md | in a scratch copy of the S4 tree, `HFSCSweptStale` restored and written by a started `StartCleanupSweep` fails both |
| I4 | P6; root half verified by the S4 record | fleet half: `no-direct-go-sdk` in every phase; root half: `TestNoDirectGoSDKImports`, enabled by the S4 record in the S4 change | a scratch `//go:build magictoolstestseam` root test importing `go-sdk/mcp` |
| P12 | every phase (fleet half); root half verified by the S4 record | fleet half: `fleet_boundary_check.py --case no-direct-go-sdk`, exit 0 at every phase's end; root half: `TestNoDirectGoSDKImports`, enabled by the S4 record (not yet written) in the S4 change | fleet half: 0048 B5's plants (a go-sdk import in a scratch fleet test; the same under `//go:build magictoolstestseam`); root half: the S4 record's |
| F5 | every phase (fleet side); root side verified by the S4 record | fleet side: `no-replace` and `no-go-work` ok at every phase's end; root side: B3 as the S4 change amends it, and the S4 change's release check, verified by the S4 record (not yet written) | fleet side: 0048 M3's and G17's plants; root side: the S4 record's (a root `require` with no `replace`, one with a pseudo-version, one before S4; a release commit whose `fleet/` differs from the tag's) |
| L8 | S4 change | verified by the S4 record (not yet written): 0048's B3 case as the S4 change amends it, and the `go mod graph` record P6 takes before and after with the `replace` in place | the S4 record's: a root `go.mod` without the requirement, and one using a mechanism F5 did not choose |
| K4 | every phase | the 0048 PLAN H1 read over this PLAN's execution record: every `run-on-host` line names `--need`, none `--distro`; each phase that adds a `_windows.go` file has a `--need windows` run of its packages, exit 0, before its push | a scratch execution-record line with `--distro`; a scratch phase entry adding a `_windows.go` file with no `--need windows` run; each fails the read |
| M10 | — | out of scope (go-mcp-lib exposes no tool `_meta` or server `extensions`) | — |
| F8 | — | out of scope (duckduckgo held by the owner) | — |
| U1 | — | out of scope (0046 owns `HFSC_LLM_TRACE` and `hfsc_trace`) | — |
| G6 | — | out of scope (read grants, `hfsc.route` routing and `attach` beyond `hfsc/1`, deferred by the owner to a later greenfield MADR and PLAN; P7 dropped) | — |

Coverage: ~~146 of 146~~ ~~151 of 151~~ ~~152 of 152~~ ~~153 of 153~~ ~~154 of 154~~ ~~155 of 155~~ 158 of 158 decided
rows mapped (record pass 4 added G1 to G5, and G7 on 2026-12-15; record pass 5 added G8 and, in its second set, G9 on
2026-12-15; record pass 7 added G10 on 2026-12-18; record pass 8 added G11, G12 and G13 on 2026-12-19). One row (L8) is verified wholly by another record; five (F5, P12, I4, K1, U8)
are verified in part by another record and in part here. Confirmation's fuzz targets are placed as above
(`FuzzFrameDecode` PS, `FuzzHello` and `FuzzAuth` PS, `FuzzWireParams` P2, `FuzzSniffTable` P4, `FuzzManifestParse`
P5); `fstest.TestFS` over `Store.FS()` runs in P1. *Record pass 12, 2026-12-22:* G15, G16 and G17 are added and mapped
under P3; the count above is not recomputed (the MADR's record pass 11 note). *Record passes 21 and 22, 2026-12-22:*
G44 is mapped under the PS amendment (built in 0046's CS2), with G35's, G37's and G38's new tests; G45 to G47 and N9
to N18 are mapped under P4, with N4's new case. *Record pass 23, 2026-12-22:* G48 is mapped under P4, and G49 under
the first adopter that fetches URLs (P5 or P6). *Record pass 24, 2026-12-22:* G50, G51 and G52 are mapped under P4,
and N5 gains G52's test. *Record passes 25 and 26, 2026-12-22:* G53 to G59 are mapped under P4, and G60 to G64 under P5; G49 moves to P6 (`hfscmcp` fetches no URL). Counted at record pass 26, with G64: 227 of 227 decided rows mapped. *Record pass 27, 2026-12-23:* G65 and G66 are mapped under P5; 229 of 229 decided rows mapped. *Record pass 28, 2026-12-23:* G67 to G72 are mapped under P5, and the tests of record review 2's 14 lines are added to the lines of M8, A8, K2, G60, M14, M12, M9, A6, M6, M11, M7, M1, M4 and G4; 235 of 235 decided rows mapped.

## Phases

Each phase below lists its rows, files, hosts, exit criterion and stop rule. Its tests and plants are its block of the
map. The exit criterion of every build phase: **no blocker from the code review, every row the phase owns tested red
then green, every plant CAUGHT** (`plant.py` exit 0), all three hosts green, `fleet_boundary_check.py` and the record
checks exit 0.

### Phase P0: re-ground and go-mcp-lib checks (read-only; scratch only)

Rows: none owned. Gates A1, A20 and M12; records facts for F2, K3, U8, I1 to I5.

Steps:

1. Record this repository's and go-mcp-lib's heads, and `git status --short --branch` for both.
2. Re-ground every line the MADR cites (grounding tables, sections 2 to 15, the state table, More Information) at this
   repository's head and go-mcp-lib's `main`. Output: a table in the execution entry with each citation as `held`,
   `moved to <line>` or `changed`. A `changed` citation stops the phase.
3. go-mcp-lib checks, in a scratch Go module outside the tree, `GOWORK=off`, no `replace`, requiring go-mcp-lib at the
   pushed `main` commit that its `0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md` will tag
   (a pseudo-version of that commit; recorded):
   - **A1:** an in-memory client and server pair; `CallToolWithParams` with
     `Meta.Additional["io.github.maccavelli/hfscGrant"]`; the server handler reads the same value.
   - **A20:** a wrapper around the tool handler deletes that key from `RequestContext.Params` before the inner handler
     runs; neither the inner handler's `Params` nor a middleware's `Parameters()` view shows it.
   - **M12:** a handler sends `ServerSession.NotifyProgress` with the request's `ProgressToken`; the client receives it.
     *Added 2026-12-15:* MCP allows a progress token to be a string or an integer, and `NotifyProgress` takes
     `progressToken string` (go-mcp-lib `mcp/session.go:32`). A second case sends a request whose `progressToken` is an
     integer (`7`) and checks that the handler reaches it and sends it back through `NotifyProgressWithParams`
     (`mcp/session.go:48-49`, "supports canonical string and numeric progress tokens"), and that the client receives
     the integer `7`, not the string `"7"`. A failure here reopens M12 like any other.
   - Which of `ImageResult`, `ResourceLinkResult`, `ResourceError` (G5) and the `protocol` content-block constructors
     exist at that commit, and whether its codec bound on whole results and resource reads is still 4 MiB (G4); both are
     recorded for Gate R's stop-rule check, not judged here.
   - **M10** (*a departure from MADR section 15, recorded 2026-12-15*): section 15's P0 row includes raising the
     go-mcp-lib request for tool `_meta` and server `extensions` (MADR M10, "requested in P0"). P0 drafts that request
     as text in the execution entry, for the coordinator to carry to go-mcp-lib's own record; this repository never
     edits go-mcp-lib. M10 stays out of scope.
   Each check is seen to fail on a plant in the scratch module (A1: the key written to arguments; A20: the deletion
   removed; M12: the notification not sent; M12's integer case: the token stringified before sending).
4. The mcplib HFSC emitter census, read-only, across every fleet repository the coordinator registers, duckduckgo
   included: every file that emits `HFSC_STREAM|` or `HFSC_FINALIZE|` or sets `hfsc_stream`. Recorded with counts.
5. jsonschema-go post-processing: in a scratch module, generate a schema from a sample DTO and confirm the A.1 patterns
   and bounds it cannot infer can be post-processed in; record the version tidy selects.
6. Trace level (A5): under 0047, whether production MagicTools configurations can reach trace; cite 0047's row.
7. `python3 scripts/fleet_boundary_check.py` exit 0 at this head; `go list` shows no direct go-sdk import in `fleet/`.
8. The root's versions of `x/sys`, `x/sync`, `go-winio` and `x/text` (F2, and Q4), and whether `x/text` is in the root
   graph.
9. Whether 0049's build has landed (K3, Q7); whether 0050-REPORT's removal has landed (I1 to I5); which of 0025's Phases
   6 to 8 have run and where its `TestDeclaredCounterHasWriterAndReader` allow-list lives (U8); the native tool count
   (I5).
10. Whether `internal/testsafety`'s `TestModuleSafety` accepts a fleet test that runs `go list` through `exec.Command`
    with a literal name, as `TestImportBoundaries` and `TestRequirementsNotAboveRoot` will (0010; 0048 G13).

Files: none in the tree. The execution entry is the only write, staged by path.

Hosts: this macOS machine; no heavy run.

Exit: every step recorded with its command and output; A1, A20 and M12 (both token types) pass with their plants
caught; ~~Q4 put to the owner with P0's other findings~~ (Q4 ruled 2026-12-15, G1); P0's other findings to the owner.

Stop rule: a failed A1, A20 or M12 check stops this PLAN. That row reopens, the record goes back to the owner, and a
go-mcp-lib fix goes into go-mcp-lib's v0.2.0 record before its tag. A `changed` citation stops the phase.

### Phase PS: shared packages `fleet/internal/{ipc,frame,handshake}`

Rows: P11, F1, F2, F3, L3, P9, W3, W7, A2, A9, A15, A17, A19, L6; the PS halves of A18 and L5; `FuzzFrameDecode` (W1);
the fleet halves of P12 and F5 checked at exit; K4. *Record pass 7, 2026-12-18:* and G10 (the non-zero admission
queue; owner ruling "Implement the queue in PS now (Recommended)"). *Record pass 8, 2026-12-19:* and G11, G12 and G13
(go-winio `v0.6.4` in both modules, fleet's `x/sync` at `v0.25.0`, the root seam and its test; the rulings are in the
execution record after pass 7).

*Departure from MADR section 15, recorded 2026-12-15:* section 15's PS row (MADR:1711 at `36010d3`) lists "the socket
side of S14" in PS. This PLAN builds PS's part of it, the temp fallback and `run/endpoint` by atomic write in
`fleet/internal/ipc`, but writes `TestDeadInstanceTempSocketReclaimed` in P1 (the janitor's dead-instance cases, which
need the instance layout) and extends it in P3 (the live `broker.Server` shutdown case), as the map's S14 row says.
The test cannot be written before the janitor exists; the departure changes when S14 is tested, not what it decides.

Steps:

1. Run `fleet_boundary_check.py --case module-path` (P11) and its 0048 plant.
2. Write the boundary tests first: `fleet/boundary_test.go` (package `fleet_test`) with `TestImportBoundaries` and
   `TestRequirementsNotAboveRoot`; see them red against the plants.
3. Write each package's tests from the map, red, then the package:
   - `fleet/internal/frame`: 4-byte big-endian length prefix; per-listener ceilings checked before allocation
     (HFSC: 4 KiB pre-auth, 2 MiB after); `FuzzFrameDecode`.
   - `fleet/internal/handshake`: A.6 with HFSC's labels and transcript, the dummy-key path, `hmac.Equal` on decoded
     bytes, strict secret decoding, vectors V1 and V2, the first-frame (2 s) and handshake (10 s) timers as settings;
     parameterised so another protocol supplies its own labels, transcript extension, `usable` predicate, session
     policy and notification rule.
   - `fleet/internal/ipc`: Unix socket with the `0700` directory created before `bind` and checked after, the peer UID
     check before any read, the temp fallback (`os.MkdirTemp(os.TempDir(), "hfsc-")`) and `run/endpoint` by atomic
     write; the `go-winio` named pipe with the DACL-only descriptor and per-start random name; pre-auth admission as a
     listener setting (HFSC: 8 slots, evict the oldest, no queue); peer PID for diagnostics only. *Record pass 7,
     2026-12-18 (G10):* the admission setting also carries a queue length and a queue wait, and a non-zero queue
     works as MADR row G10 decides: accept order, the oldest queued connection closed when the queue is full, a queued
     connection closed at the queue wait, a freed slot to the oldest queued connection, the timers started at the
     slot, the peer check at accept and no byte read while queued. `Listen` refuses a negative queue and a non-zero
     queue with a wait of zero or less. `ErrQueue` and `TestQueueRefused` (pass 1's refusal) are removed. HFSC's
     values stay 8 slots and queue 0; CSSA's 16, 64 and 10 s are set by 0046's CS2, not here.
4. `go mod tidy` in `fleet/`: `x/sys` and `go-winio` become direct at the root's versions (F2).
5. *Record pass 7, 2026-12-18:* G10's tests use goroutines and timers, so under the owner's standing rule for new
   timing tests they run `-race -count=50` with `GOMAXPROCS=2` on the Linux machine
   (`run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestPreAuthQueue|TestPreAuthEvictOldest|TestListenerSettingsIndependent)$' ./internal/ipc`)
   and on this macOS machine (the same command through `run-heavy`), each exit 0, before the owner's commit.

Files: `fleet/boundary_test.go`; `fleet/internal/frame/*.go`; `fleet/internal/handshake/*.go`;
`fleet/internal/ipc/*.go` including `*_unix.go`, `*_linux.go`, `*_darwin.go`, `*_windows.go` and their tests;
`fleet/go.mod`, `fleet/go.sum`; `scripts/plants/0044-ps.json`. No HFSC source is copied unchanged
(`internal/util/hfsc/dispatch.go` imports go-sdk). *Record pass 8, 2026-12-19 (deviation entry after pass 7):* also
the root `go.mod` and `go.sum` (go-winio only), `internal/ipc/ipc_windows.go` (the seam), `internal/ipc/ipc_windows_test.go`
(new), and a dated pointer in 0049's MADR and PLAN.

Hosts: the three hosts, fleet test lines; `_windows.go` added, so the Windows laptop runs `./internal/...` natively
before any push (K4), including `TestNamedPipeSquatFailsStartup` and `TestNamedPipeRejectsRemote`; race on Linux for
`./internal/...`; `FuzzFrameDecode`, `FuzzHello`, `FuzzAuth` on this macOS machine. *Record pass 7, 2026-12-18
(owner ruling "On the Linux machine"):* `FuzzHello` and `FuzzAuth` run on the Linux machine instead, each its full
10 minutes, by the PS fuzz line in [Hosts and heavy runs](#hosts-and-heavy-runs); `FuzzFrameDecode` ran on this macOS
machine in pass 1.

Exit: as above. Stop rule: as in [Stop rules](#stop-rules); if `TestNamedPipeRejectsRemote` cannot run because the
laptop lacks the SMB loopback path, that is a deviation for the owner, not a skip.

*PS amendment, 2026-12-22 (MADR record pass 18; rows G34 to G42).* Owner rulings, verbatim: "CS2 extends it
additively (Recommended)" and "One contract; CSSA's A.9 conforms (Recommended)". PS's exit stands (committed
`83b75e4`). Its `fleet/internal/handshake` gains the MADR's Appendix A.6.1 additions. 0046's Phase CS2 builds them
before any CSSA handshake code, under
[0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
(its deviation of 2026-12-22). This record's rows and review cover them:

- Files: `types.go`, `machine.go`, `client.go`, `transcript.go` (`AppendLP` and `AppendList` only) and `doc.go`
  changed; `schema.json`, `extension_test.go` and `schema_test.go` added; `proof.go`, `handshake_test.go` and
  `fuzz_test.go` unchanged. No file under `fleet/hfsc/`, `fleet/internal/ipc` or `fleet/internal/frame` changes.
- Tests: G34 to G42 as mapped. Every test in the MADR's A.6.1 list runs unchanged and passes, on the hosts of this
  phase's fleet test line; `FuzzHello` and `FuzzAuth` run their full 10 minutes on the Linux machine, as in PS.
- Plants: the map's G34 to G42 plants go in 0046's `scripts/plants/0046-cs2.json` and are caught there. The PS
  plants of `scripts/plants/0044-ps.json` that touch `fleet/internal/handshake` are re-run and stay caught.
- Review: a `code-reviewer` agent reviews the `fleet/internal/handshake` diff against these rows, from the diff,
  before the owner's commit, as part of CS2's review.
- *Record pass 21, 2026-12-22 (owner ruling, verbatim: "Accept all seven (Recommended)"):* the amendment also covers
  row G44 (a hook panic closes with no response) and the new tests of G35, G37 and G38 as mapped. G44's test, and
  G37's and G38's new ones, go in `extension_test.go`; G35's label test is in `fleet/cssa/wire`, CS2's own file.
  Their plants go in `scripts/plants/0046-cs2.json`. No file is added to the list above.

*PS amendment 2, 2026-12-24 (MADR record pass 30; rows G78 to G80).* Owner ruling, verbatim: "Build lock; add ipc name setting (Recommended)". PS's exit stands. `fleet/internal/ipc` gains `Config.EndpointName` and `ErrEndpointName`, built by 0046's Phase CS2 part (b) under
[0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
(its Deviation 7). This record's rows and review cover them:

- Files: `fleet/internal/ipc/ipc.go` (the member, the name check, `ErrEndpointName`), `listen_unix.go` (the socket name and temp prefix from the name), `listen_windows.go` (the pipe infix), and their tests (`listen_unix_test.go`, `ipc_test.go`, `ipc_windows_test.go`). `HFSC()` is unchanged. No file under `fleet/hfsc/`, `fleet/internal/frame` or `fleet/internal/handshake` changes for it.
- Tests: G78 to G80 as mapped. PS's `fleet/internal/ipc` tests and the A.6.1 list run unchanged and pass; the pipe legs run natively on the Windows laptop before any push (K4).
- Plants: the map's G78 to G80 plants go in 0046's `scripts/plants/0046-cs2.json` and are caught there. The plants of `scripts/plants/0044-ps.json` and `0044-p5.json` that touch `fleet/internal/ipc` are re-run and stay caught.
- Review: a `code-reviewer` agent reviews the `fleet/internal/ipc` diff against these rows, from the diff, before the owner's commit, as part of CS2 part (b)'s review.

### Phase P1: the `hfsc` engine

Rows: S1 to S13, the P1 half of S14, R1 to R7, T8, T11, T12, T15, T17, X3, X10 ~~(after Q4)~~, G1, N5, L1, L2, L4, O1,
P4, `TestWindowsNative` of L5; F2 (`x/sync`, `x/text`); L3, P12, F5, K4 at exit.

Steps:

1. Tests first, per the map; then `Store`, `New`, `DefaultRoot`, `Run`, `Shutdown`, `Close`, the `Ingester`, `Opener`,
   `Upload`, `Object`, `Validator` and `Deriver` interfaces, `Publish`, `Revoke`, `Extend`, `All`, `FS`, `Usage`,
   `ContextReader`, the sentinels and `*Error`, per section 3 and Appendix A.2.
2. Storage per section 4: layout, `VERSION`, `janitor.lock`, instance directories and `LOCK`, `os.Root` confinement
   with leaf `Lstat`, the commit protocol with its journal, recovery, `FS()` with `fstest.TestFS`.
3. Retention and quotas per section 5 with `DefaultPolicies()` per section 6; the injected clock.
4. Single-flight at ingest with `x/sync/singleflight` (section 12); `go mod tidy` makes `x/sync` direct (F2).
5. Every `DefaultRoot` test sets K3's ~~five~~ ~~eight~~ ~~nine~~ fourteen variables (MADR record pass 4, G3; `USERPROFILE` added, follow-up P4-1 closed; *record pass 4, 2026-12-15:* `APPDATA`, `XDG_CONFIG_HOME` and the three `MCP_MAGIC_TOOLS_*` overrides added).
6. NFC for display names (G1): `golang.org/x/text/unicode/norm` in `hfsc` only; origin-derived names normalized,
   host-supplied names checked with `norm.NFC.IsNormalString` and refused when not NFC; `go mod tidy` makes `x/text`
   direct at the root's version (P0 records it; `v0.44.0` at `36010d3`); L3's allowlist gains it for `hfsc` only.

Files: `fleet/hfsc/*.go` and tests, including `*_windows.go` for `LockFileEx` and the read-only attribute;
`fleet/boundary_test.go` (L3's allowlist gains `x/sync` and, for `hfsc` only, `x/text/unicode/norm`);
`fleet/go.mod`, `fleet/go.sum`; `fleet/doc.go` (*record pass 6, 2026-12-17:* extend the package list so it names
`hfsc` once the package exists; do not list `internal/`); `scripts/plants/0044-p1.json`.

Hosts: the three hosts; S2, S5 and `TestWindowsNative` natively on each; race on Linux for `./hfsc`.

Exit and stop rule: as above. ~~X10 stops at Q4 if the owner has not ruled.~~ (Q4 ruled 2026-12-15, G1.)

*P1 amendment, 2026-12-22 (MADR record pass 15; owner ruling, verbatim: "Fix in the engine (Recommended)"):* P1's
rows gain S18, two commits of one digest at once, found by P3 pass 3 in P1's committed `place`. The fix is built in P3
pass 4, not by reopening P1: `place` takes a per-digest lock across step 4 (link, `.parts`, chmod, staging removal,
directory sync), with two test seams in `hooks` (`placeLinked` after the link decision, `placeWait` when a committer
finds its digest's lock taken). Files: `fleet/hfsc/upload.go`, `fleet/hfsc/store.go`, a new engine test file, and
`scripts/plants/0044-p1.json` (one case). The race repeat for the new test runs on the Linux machine.

### Phase P2: `wire`

Rows: W1, W2, W4; F2 (`jsonschema-go`); L1, L3, P12, F5, K4 at exit.

*Step 0, added 2026-12-20 (owner ruling "Commit now, fix in P2"; see the execution record's "Phase P1, pass-3 delta
review and the owner's rulings"):* fix S15's window in `fleet/hfsc/persist.go` first: remove the swept record's
`.parts` inside the locked `if current` block, right after `delete(s.objects, d)`; add a hook seam between the unlock
and the old removal point with a test that a retried identical `Ingest` in that window still succeeds, seen red against
the committed code first; add a plant to `scripts/plants/0044-p1.json` that moves the removal back after the unlock.
Files added to P2 for this step: `fleet/hfsc/persist.go`, its test file, `scripts/plants/0044-p1.json`.

*Note, 2026-12-20 (P2 pass 2):* the file list for step 0 also includes `fleet/hfsc/store.go`, which declares the
`afterUnindex` hook field the seam needs (L1 forbids a package-level variable); P2 pass 1 recorded this.

Steps: DTOs per Appendix A.3 (lowerCamelCase, I-JSON integers, `encoding/json/v2` with `RejectUnknownMembers`, the
depth-32 pre-scan, strict base64 with the exact-length check); the error catalog of section 8; the schema generator
and its post-processing from Appendix A; schemas committed under `fleet/hfsc/wire/schema/` and embedded; the golden
test; shared fixtures in `fleet/hfsc/hfsctest/testdata/`; `FuzzWireParams`.

Files: `fleet/hfsc/wire/**`, `fleet/hfsc/hfsctest/testdata/**`, `fleet/boundary_test.go` (L3's allowlist gains
`jsonschema-go`, for the generator and golden test only), `fleet/go.mod`, `fleet/go.sum`,
`scripts/plants/0044-p2.json`.

Hosts: the three hosts; `FuzzWireParams` on this macOS machine. Exit and stop rule: as above.

### Phase P3: `broker` and `remote`

Rows: T1 to T7, T9, T10, T13, T14, T16, T18, W5, W6, A3, A4, A12, A14, A16, G2; the P3 halves of A13 and S14; L1, L3,
P12, F5, K4 at exit. *Record pass 12, 2026-12-22:* and G15, G16, G17. *Record pass 13, 2026-12-22:* and G18, G19,
G20, G21. *Record passes 14 and 15, 2026-12-22:* and G22, G23, G24, G25; S18 (P1's row, see the P1 amendment) is built
in this phase's pass 4. *Record pass 16, 2026-12-22:* and G26 to G31, built in this phase's pass 5. *Record pass 17,
2026-12-22:* and G32, G33 (and T17's broker half), built in this phase's pass 6. *Record pass 19, 2026-12-22:* and G43, built in this phase's pass 7.

Steps: `broker.New`, `Serve`, `ListenAndServe`, `Shutdown`, `Close`, `ErrServerClosed` on the PS packages with HFSC's
settings; the grant table and mint, revoke and expiry API that P6 will call; one grant per session; the method table
of section 8 (`attach` and `route` return `-32601`; `TestSessionGrantScope`'s `route` case, G2, with its plant); the
state machine and the five idempotency scopes; the frame plan;
the `spool` profile from the broker's own descriptor; reconnection and the newest session wins; `remote.Dial` and
`*remote.Client`. Tests run in process over `net.Pipe`, sockets and pipes under `t.TempDir()`.

*Follow-ups P3 must decide, added 2026-12-20 (P2 pass 2, from the P2 code review):* (e) an invalid-argument refusal
from the engine maps to `-32602`, which needs the unexported `errInvalid` (`fleet/hfsc/name.go:14`) exported: a
section 3 amendment for the owner before P3 builds the mapping. `wire.Decode` into a reused struct merges rather than
replaces (`fleet/hfsc/wire/decode.go:39`): zero the target first, or have `Decode` do it. `ReadResult.length` is
validated as at least 1 (~~`fleet/hfsc/wire/validate.go:369`~~ the `length < 1` bound at `validate.go:230`, reached
through the `partData` call at `:369`; *corrected 2026-12-21, P2 delta review*) while a read at the end of an object
returns 0 bytes (the engine's read path; P3 cites it): P3 decides which side moves. *Decided 2026-12-22 by the owner
(MADR record pass 12):* "Export ErrInvalid (Recommended)" (row G15), "Decode zeroes the target (Recommended)" (row G16),
"Allow 0 only with eof (Recommended)" (row G17).

Files: `fleet/hfsc/broker/**`, `fleet/hfsc/remote/**`, any `*_windows.go` for spool deletion order;
`fleet/boundary_test.go` (L3's scope extended to the new packages); `scripts/plants/0044-p3.json`.
*Note, 2026-12-22 (record pass 12), files the three rulings need:* G15: `fleet/hfsc/name.go` (the sentinel) and every
file that uses it (`upload.go`, `store.go`, `root.go`, `sys_unix.go`, `sys_windows.go`, and the tests
`concurrency_test.go` and `name_test.go`), with the new `fleet/hfsc/errinvalid_test.go`; G16: `fleet/hfsc/wire/decode.go`;
G17: `fleet/hfsc/wire/dto.go`, `validate.go`, the generator's post-processing and transcription in `schema_test.go`,
`fleet/hfsc/wire/schema/ReadResult.json`, and three fixtures under `fleet/hfsc/hfsctest/testdata/wire/`; G16 and G17's
tests in the new `fleet/hfsc/wire/p3_rulings_test.go`.
*Note, 2026-12-22 (record pass 13), files the four rulings need:* G18 and G19: `fleet/hfsc/store.go` (`RunDir`),
`fleet/hfsc/upload.go` (the admission shared with `CreateSpool`) and the new `fleet/hfsc/spool.go`, with the new tests
`fleet/hfsc/rundir_test.go` (package `hfsc_test`) and `fleet/hfsc/spool_test.go` (T2, T3, T14, T18 and G19's
`TestCreateSpoolConfined`); G20 and G21 are `broker` code and tests, inside `fleet/hfsc/broker/**`. ~~`fleet/boundary_test.go`
(L3's scope extended to the new packages)~~ *(pass 2: L3's scope is already `fleet/hfsc/...` by prefix,
`fleet/boundary_test.go:232-239`, so the new packages are covered without an edit; the file is not touched.)*
*Note, 2026-12-22 (record pass 15, P3 pass 4), files the three rulings need:* G22 to G25's tests: the new
`fleet/hfsc/broker/confirmed_test.go` and `fleet/hfsc/remote/confirmed_test.go`, and `fleet/hfsc/broker/helpers_test.go`
(a Store-options helper); G23: `fleet/hfsc/store.go` (`Policies`) and `fleet/hfsc/broker/server.go`; S18:
`fleet/hfsc/upload.go`, `fleet/hfsc/store.go`, the new `fleet/hfsc/place_test.go` and `fleet/hfsc/remote/dedup_test.go`,
and `scripts/plants/0044-p1.json`.
*Note, 2026-12-22 (record pass 16, P3 pass 5), files the two rulings need:* G26 and G30: `fleet/hfsc/broker/methods.go`;
G28: `fleet/hfsc/broker/conn.go`; G28 and G30's seams: `fleet/hfsc/broker/server.go`; G26: `fleet/hfsc/broker/broker_test.go`;
G28 and G30: the new `fleet/hfsc/broker/review_test.go`; G27: `fleet/hfsc/remote/upload.go`; G31:
`fleet/hfsc/remote/client.go`; G27 and G31: the new `fleet/hfsc/remote/review_test.go`; G29 and G30:
`fleet/hfsc/spool.go`, `fleet/hfsc/spool_test.go` (G30), and, P1's files, `fleet/hfsc/store.go` and
`fleet/hfsc/persist.go` (G29's count and its sweep retry), with the new `fleet/hfsc/spool_windows_test.go`.
*Note, 2026-12-22 (record pass 17, P3 pass 6), files the ruling needs:* G32: `fleet/hfsc/broker/methods.go` and
`fleet/hfsc/broker/review_test.go`; G33: `fleet/hfsc/remote/client.go` and `fleet/hfsc/remote/review_test.go`; both:
`scripts/plants/0044-p3.json`. No new file.
*Note, 2026-12-22 (record pass 19, P3 pass 7), files the ruling needs:* G43: `fleet/hfsc/broker/methods.go` and `fleet/hfsc/broker/server.go` (the status seam); the new `fleet/hfsc/broker/uncertain_expiry_test.go`; `scripts/plants/0044-p3.json`.

Hosts: the three hosts; T13 natively on each; race on Linux for `./hfsc/...`. Exit and stop rule: as above.

### Phase P4: `media` and `httpsrc`

Rows: X1, X2, X4 to X9, X11, N1 to N4, N6, P7; F2 (`x/image`); L1, L3, P12, F5, K4 at exit.

Steps: `media.Validator` per section 11's table; probes; the image deriver (`x/image/webp`, `x/image/draw`
Catmull-Rom, EXIF Orientation, JPEG 85 or PNG); the video-deriver interface and its contract test; `media.Default()`.
`httpsrc` per section 12, with the special-purpose table generated from the IANA registries and one test per prefix;
loopback test servers reached through an unexported dial-guard seam, so the guard itself stays on in every other test.
`x/image` at its latest release, recorded (F2). `FuzzSniffTable`.

Files: `fleet/hfsc/media/**`, `fleet/hfsc/httpsrc/**` (with the generator and its generated table),
`fleet/boundary_test.go` (L3's allowlist gains `x/image`, for `media` only), `fleet/go.mod`, `fleet/go.sum`,
`scripts/plants/0044-p4.json`.

Hosts: the three hosts; `FuzzSniffTable` on this macOS machine. Exit and stop rule: as above.

*P4 amendment, 2026-12-22 (MADR record pass 22; owner rulings, verbatim: "Accept all eight (Recommended)" and "start
HFSC P4 alongside CS2").* The owner's second ruling is the word to start P4 beside 0046's CS2, once these rows are
recorded and the records check passes.

- Rows added: G45, G46, G47 (the engine, section 3 as amended) and N9 to N18 (`httpsrc`); N4 amended. P4's rows are
  now X1, X2, X4 to X9, X11, N1 to N4, N6, N9 to N18, P7, G45 to G47; F2 (`x/image`); L1, L3, P12, F5, K4 at exit.
  *Record pass 23, 2026-12-22:* and G48.
- Step 0: re-ground the MADR's cited lines at P4's HEAD: `fleet/hfsc/api.go:61-71`, `upload.go:453-458,659-673`,
  `policy.go:24`, `store.go:134,643`, `name.go:69-74`, `types.go:229-232`, `broker/review_test.go:93` (as at
  `8b7b590`). A moved line is recorded; a changed meaning stops the phase.
- Step 1, the engine first, each test red before its code: G45 (`Validate` gets `staged io.ReaderAt`; `ErrNotMedia`
  maps to `not_media`), G46 (`(*Store).Derive`, with `Options.Derivers` wired), G47 (`NameFromOrigin` exported, its
  caller renamed). Every existing `fleet/hfsc` and `fleet/hfsc/broker` test re-runs green after the signature change.
- Step 2, `media` as before, its validator on `staged` for the whole-object rows of section 11 and its image deriver
  given to the engine through `Options.Derivers`.
- Step 3, `httpsrc` as before, with N9 to N18 and N4's `ErrRestart`. The fetcher's four test seams are unexported
  fields of `Fetcher`, set only from `_test.go` files of package `httpsrc`, nil in production (the MADR's section 12
  table): `lookup` (the DNS resolver; `TestRebinding` and N10), `dialGuard` (the loopback exemption above; nil in
  `TestDialGuardPrefixes`, `TestRebinding` and N17's test), `rootCAs` (N15) and `timeouts` (N12, as G28's broker
  seam).
- ~~**Open, for the owner (MADR record pass 22):** whether the IANA table's generator reads a committed snapshot of the
  two registries or fetches them. The record does not say. The generator and its generated table wait for that
  ruling; P4's other steps do not. Until then N1's table is not written.~~ *Closed, MADR record pass 23, 2026-12-22
  (owner ruling, verbatim: "Committed snapshot (Recommended)"; row G48):* the two registries' CSV files are committed,
  dated, under `fleet/hfsc/httpsrc/testdata`, fetched once by a plain HTTPS GET with no identifying header from the
  URLs row G48 names; the generator reads only them; `TestSpecialTableMatchesSnapshot` regenerates the table and fails
  on any difference; refreshing is a manual step documented beside the generator. The pass that commits the snapshots
  records their fetch date and SHA-256 in its execution record. Files added: `fleet/hfsc/httpsrc/testdata/**`.
- *MADR record pass 23, 2026-12-22 (owner ruling, verbatim: "Adopters' test, named (Recommended)"; row G49):* N4's
  caller retry is not P4's to test, because no package here fetches URLs. `TestFetchRestartRetriedOnce` is owed by
  the first adopter that fetches through `httpsrc`, in the change that adds its fetch: `hfscmcp` in P5 if it fetches,
  otherwise MagicTools in P6. P4 tests `httpsrc`'s side only (N4's `TestResumeRules`).
- Files added: `fleet/hfsc/api.go` (the `Validator` signature), `fleet/hfsc/upload.go` (the staged reader and the
  `not_media` mapping), `fleet/hfsc/policy.go` (`headBytes`, if the staged reader leaves it unused),
  `fleet/hfsc/store.go` (`Options.Derivers` kept; `Derive`'s state; the caller at `:643`), `fleet/hfsc/types.go`
  (the doc comments of `Options.Validator` and `Options.Derivers`), `fleet/hfsc/name.go` and `fleet/hfsc/name_test.go`
  (the export), the new `fleet/hfsc/derive.go`, `fleet/hfsc/derive_test.go` and `fleet/hfsc/validator_test.go`, and
  `fleet/hfsc/broker/review_test.go` (`pausingValidator`'s signature only). No other `fleet/hfsc/broker`,
  `fleet/hfsc/remote` or `fleet/hfsc/wire` file, and no file under `fleet/internal/` or `fleet/cssa/`.
- Timing tests: G46's `ErrBusy` case and N12's `TestFetchTimeouts` use goroutines and timers, so each repeats under
  `-race -count=50` with `GOMAXPROCS=2` on this macOS machine before the owner's commit, and on the Linux machine in
  the pre-push run.
- Merge order with 0046's CS2: the two phases share `fleet/go.mod` and `fleet/go.sum` and no other file (CS2's files
  are `fleet/internal/handshake`, `fleet/cssa/**` and `scripts/plants/0046-cs2.json`; 0046 Y2: CS2 adds no
  requirement). Whichever lands second rebases onto the first, re-runs `go mod tidy` in `fleet/` with `GOWORK=off`,
  and re-runs `TestRequirementsNotAboveRoot` and `TestImportBoundaries` before its commit ([Shared-file
  ownership](#shared-file-ownership)).
- `x/image`: the review found `v0.48.0` (2026-11-09) the newest in the module cache, requiring `x/sys v0.50.0` and
  `x/text v0.44.0`, both equal to the root's. P4 still records the latest release at its build (F2).
- *MADR record pass 24, 2026-12-22 (owner rulings, verbatim: "for HFSC x/image, i want to raise root the the current
  version, and pin both the root and hfsc to it", "Accept x/mod v0.43.0 too (Recommended)", "Persist the pool
  (Recommended)" and "Store type on the object (Recommended)"; rows G50, G51, G52):* P4's rows gain G50, G51 and G52,
  and N5's G52 test. `x/image` is `v0.49.0`; the root module rises to `x/sys v0.51.0`, `x/text v0.45.0` and `x/mod
  v0.43.0 // indirect` (`x/tools v0.53.0` in its graph only), and `fleet/go.mod` pins the same `x/sys` and `x/text`.
  Files added: the root `go.mod` and `go.sum`; `fleet/hfsc/persist.go` (the publication's `Pool`, `.parts`' type and
  probe, the recovery migration); the new `fleet/hfsc/shared_type_test.go`; `scripts/plants/0044-p1.json` (its G1/F2
  plant's anchor names `x/text v0.44.0`, which the raise removes; re-anchored to `v0.45.0`, the plant's meaning
  unchanged). The root bump is shown green before the merge: the root module's `go test ./...` on the Linux machine and
  on the Windows laptop (native), through `run-on-host`; its build and `go vet` for darwin, linux and windows; its
  lint.
- *MADR record pass 24 (row G50), merge order with 0046's CS2:* CS2, on resume, rebases onto P4's `go.mod`, `go.sum`,
  `fleet/go.mod` and `fleet/go.sum`, re-runs `go mod tidy` in `fleet/` with `GOWORK=off`, and re-runs
  `TestRequirementsNotAboveRoot` and `TestImportBoundaries` on these versions before its commit.
- *MADR record pass 25, 2026-12-22 (the P4 full code review; owner rulings, verbatim: "Pass 4: all five (Recommended)", "Fail closed: download-only (Recommended)", "Recover + fuzz Derive (Recommended)" and "Export classes; pause timer while unread (Recommended)"; rows G53 to G59, G51 and N16 amended):* P4's rows gain G53 to G59. `FuzzDerive`'s 60 s smoke joins `FuzzSniffTable`'s as a gate. G59's timer test repeats under `-race -count=50` with `GOMAXPROCS=2` on the Linux machine. Files added: the new `fleet/hfsc/httpsrc/classes_test.go`; every other file the rows touch is already P4's (`fleet/hfsc/derive.go`, `derive_test.go`, `fleet/hfsc/media/**`, `fleet/hfsc/httpsrc/**`, `scripts/plants/0044-p4.json`).

### Gate R: go-mcp-lib `v0.2.0` (outside this PLAN)

P5 does not start until go-mcp-lib's
`docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md` is accepted and core
`v0.2.0` is tagged and pushed (F7), ~~and its rows V08 and V22 are ruled~~ carrying its rulings O2 ("Lift the bound")
and O3 ("Add mcp.ResourceError(uri) (Recommended)"), ruled 2026-12-15 (MADR rows G4, G5; see
[Cross-record dependencies](#cross-record-dependencies-on-go-mcp-libs-v020-record)).
The coordinator records the tag's two `ls-remote` lines and `go list -m github.com/maccavelli/go-mcp-lib@v0.2.0` in
the execution record. A fix P0 found for A1, A20 or M12 must be in that tag. The coordinator also runs the stop-rule
check of that section against 0024 as accepted and the `v0.2.0` tree (the codec bound is the frame on encode and decode
for whole results and resource reads; `mcp.ResourceError(uri)` emits `-32602` with `data` exactly `{"uri"}`), and
records what it read; a difference stops P5 until the MADR is amended.

*Record pass 5, 2026-12-15 (MADR row G8; Q9).* Gate R also holds go-mcp-lib's pre-observation hook record: P5 does not
start until that record is accepted and the release carrying the hook is tagged and pushed. Whether that release is
`v0.2.0` or later is that record's open question. The coordinator records that tag's two `ls-remote` lines and its
`go list -m` line as above, and reads in that tree that the hook (a pre-observation hook, or several `Observation`
layers) runs before the `Observation`, `Authorize` and `Admission` layers, so that `hfscmcp` can hide the grant from
all of them without taking an adopter's `Observation` slot. A hook that cannot do that stops P5 until G8 is re-ruled.

*Record pass 5, second set, 2026-12-15 (G8; go-mcp-lib 0025's H26, "Fold into v0.2.0 (Recommended)").* The hook record
is go-mcp-lib's `docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md`, and it ships in `v0.2.0` with 0024.
Gate R is one tag: P5 waits for go-mcp-lib `v0.2.0`, carrying both records, to be tagged and pushed. In that tree the
coordinator reads that `(*Server).RedactMeta(keys ...string) error` and `RedactedMeta(ctx, key) (jsontext.Value, bool)`
exist, and records that `v0.2.0` has four new names in total, as H26 states, counted as 0024's amended rows count
them. Fallback (H26): if
0025's build stops, 0024 tags `v0.2.0` alone and the hook moves to `v0.3.0`; Gate R then holds P5 until `v0.3.0` is
tagged and pushed with `RedactMeta` and `RedactedMeta`, because G8 needs it.

### Phase P5: `hfscmcp`, the contract test, and the fleet tag

Rows: F7 (entry), A1, A20, M12, A6, A8, A11, M1 to M9, M11, M13 to M16, P2, P3, P5, P6, F4, F6, K2, G4, G5, G7 (its
`hfscmcp` cases; *record pass 4, 2026-12-15*), G8 (*record pass 5, 2026-12-15*), G60 to G64 (*record pass 26, 2026-12-22*), G65 and G66 (*record pass 27, 2026-12-23*), G67 to G72 (*record pass 28, 2026-12-23*), G73 to G77 (*record pass 29, 2026-12-23*); L1, L3, P12, F5, K4 at exit.

*Rows-to-tests intent, added 2026-12-20 (P2 pass 2):* the `io.github.maccavelli/hfscGrant` `_meta` shape (`grantId`,
`secret`, `expiresAt`, all required; Appendix A.3 lists it under "package wire") is pinned in P5 with `hfscmcp`, not in
`wire`.

Steps:

1. Entry (F7): `fleet/go.mod` moves to go-mcp-lib `v0.2.0` (*record pass 5, 2026-12-15:* or the later tag that
   carries the pre-observation hook, G8, Q9; *second set:* `v0.2.0` carries it by 0025's H26, and `v0.3.0` under
   H26's fallback), tidied; `requires-core-tag` ok; the whole fleet leg runs,
   because the four moved packages import go-mcp-lib (F4).
2. Tests first, per the map; then `hfscmcp`: URIs and `Link` from the receipt; `AddResourceTemplate` resources (object,
   manifest, parts) with the budgets of section 10; the four tools with typed inputs and declared output schemas
   (`hfsc_export`'s audio mode through `protocol.ContentBlockFromAudioContent`); `Deliver` with progress; ~~grant
   extraction into an unexported context value and removal from `Params`~~ (*record pass 5, 2026-12-15, G8:* made
   through go-mcp-lib's pre-observation hook, so no `Observation`, `Authorize` or `Admission` layer, user link or log
   sees the grant, and `hfscmcp` takes no `Observation` slot; `TestGrantHiddenFromEveryLayer`) *record pass 5, second
   set, 2026-12-15 (G8; go-mcp-lib 0025's H02, "Declarative RedactMeta (Recommended)"):* `hfscmcp` calls
   `RedactMeta("io.github.maccavelli/hfscGrant")` when it registers its tools, so go-mcp-lib removes the key before
   every layer and log, and the delivery path reads the grant object (`grantId`, `secret`, `expiresAt`) with
   `RedactedMeta`, holding it in no context value of its own; `RegisterTools` refusing under a broker
   endpoint; `IngesterFor`. Budgets follow `FrameBytes` up to 16 MiB (G4); every resource-read refusal is built with
   `mcp.ResourceError(uri)` (G5). *Record pass 4, 2026-12-15:* `FrameBytes` is an `hfscmcp` option the host sets (no
   go-mcp-lib getter; `0` is the 4 MiB default), and the reader's frame is never below it (G7); the escaping scan
   counts `<`, `>`, `&`, U+2028 and U+2029 at 6 bytes (M2, M6); G4's and G7's tests run over `transport.IO` pipes and
   the HTTP pair, never `transport.InMemory`. *Record pass 26, 2026-12-22:* `hfscmcp.Live(server,
   opts)` is the setup call; `RegisterTools` calls it, and a child under a broker calls it alone; `Deliver`
   and `IngesterFor` read the options it puts in the request context; `Options` gains `Store`, `Principal`
   and `Audience` (G60, G61). In `fleet/hfsc`, `Descriptor.Audience` is added and filled by `descriptor()`,
   its test red first (G61). A read whose part fails its digest is `-32603` with no bytes (G63). ~~The
   duplicate-`Live` check waits for the owner's ruling (MADR record pass 26).~~ *Ruled 2026-12-22 (G64):* a second
   `Live` on one server fails each request with `-32603`.
3. `TestDuckDuckGoConsumerContract` in `hfsctest` with a fake producer. *Record pass 26 (G62):* the test is a
   `_test.go` file of `hfsctest`; the fake producer is package code and imports no go-mcp-lib; `fleet/boundary_test.go`'s
   `importRefused` gains the go-mcp-lib case first, with `TestImportRefusedGoMCPLib` red first.
4. F4: the eight HFSC packages added to `scripts/fleet_consumer_smoke.py`'s `PACKAGES`; its test updated.
5. K2: the engine-agnostic case `changelog-unreleased`, with `--version <tag>` and `--engine <hfsc|cssa>` options,
   added to `scripts/fleet_boundary_check.py`, with its tests in `scripts/fleet_boundary_check_test.py` covering both
   engines, red first; run here with `--engine hfsc`. The name and options are pinned for 0046's PLAN, whose CS3 runs
   it with `--engine cssa`. If CS3 added it first under that name and with those options, P5 adds nothing and only
   calls it; a case CS3 added under another name or interface is a deviation, not a reuse.
6. `fleet/CHANGELOG.md` gains the `<tag>` entry in this phase's last commit: the HFSC packages, the new direct
   requirements (F2), AF7's mention of AF5 and AF6 when it is the first tag after `fleet/v0.2.0`, and every
   `fleet/cssa/...` package present listed as "unstable, unreleased" (K2), without repeating the `changelog-source`
   phrase. *Record pass 28, 2026-12-23 (owner ruling "Fix all in pass 7"):* "present" means present in the tagged commit's
   tree, which the check reads; if 0046's CS2 is committed before the tag, the commit that brings it adds
   `fleet/cssa/export` to the entry's list.
7. Tag step, after the owner's commit and push and a green `main` CI run: the owner cuts and pushes `<tag>`; F6's and
   K2's evidence is recorded with `<tag>` as the parameter.

Files: `fleet/hfsc/hfscmcp/**`, `fleet/hfsc/hfsctest/**`, `fleet/boundary_test.go` (go-mcp-lib allowed in `hfscmcp`
only, L3; *record pass 26 (G62):* and in `hfsctest`'s `_test.go` files), `fleet/hfsc/types.go` and `fleet/hfsc/persist.go`
(*record pass 26 (G61):* `Descriptor.Audience` and its filling; `store.go` and `object.go` take it through
`descriptor()` unchanged), `fleet/hfsc/audience_test.go`, `fleet/go.mod`, `fleet/go.sum`, `fleet/CHANGELOG.md`,
`scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py`, `scripts/fleet_boundary_check.py`,
`scripts/fleet_boundary_check_test.py`, `scripts/plants/0044-p5.json`. *Deviation entry, 2026-12-23 (pass 5; owner
rulings "Explicit -timeout on the fleet race line" and "Same -timeout on both race lines (Recommended)"):* `Makefile`
(the two `race` lines), the 0048 MADR (`0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md`, a
dated amendment to section 11's "Fleet legs" table and rows G5 and G20) and `scripts/plants/0048-fleet-move.json` (the
G5 plant's anchor). *Deviation entry, 2026-12-23 (pass 6; owner ruling "Print it, fix it, include ipc
(Recommended)"):* `fleet/internal/ipc/listen_unix.go` and its new test `fleet/internal/ipc/listen_unix_test.go` (row
G66), and any file of `fleet/internal/ipc/` or `fleet/hfsc/broker/` that the printed listen error's cause lies in.
Also, by the same entry, `scripts/plants/0048-fleet-move.json`'s G17 anchor (the ruling's "two 0048 plant anchors").
*Deviation entry, 2026-12-23 (pass 7; MADR record pass 28):* `fleet/hfsc/store.go` and `fleet/hfsc/derive.go`
(row G67: a view's audience and expiry from the requested publication); `fleet/internal/ipc/listen_unix.go` and
`listen_unix_test.go` again (row G72); `scripts/fleet_boundary_check.py` and its test again (row K2's tag read).
*Deviation entry, 2026-12-23 (pass 8; MADR record pass 29):* `fleet/hfsc/hfscmcp/logger_test.go` (new); `fleet/hfsc/hfscmcp/options.go` and `deliver.go` again (row G73); `fleet/hfsc/audience_test.go` and `fleet/hfsc/hfscmcp/rows_test.go` again (rows G75 and G77).

Hosts: the three hosts; `FuzzManifestParse` on this macOS machine; the two Python test files under `python3` and
`/usr/bin/python3` (3.9).

Exit: as above, plus F6's and K2's evidence for the pushed tag. Stop rule: as above; a failed resolution of the tag
through the proxy after 0048's one wait is a stop.

### Phase P6: MagicTools as broker, inside the S4 change

Rows: A5, A7, A10, A21, A22, A23, A24, L7, P1, P8, P10, U2 to U7, I1 to I3, I5, K3, G3, G9 (*record pass 5, second
set, 2026-12-15*), the P6 half of A13, the P6 case of G7 (*record pass 4, 2026-12-15*), and the halves
of K1, U8 and I4 that are this record's; L8 and F5's root side verified by the S4 record; K4.

P6 lands only as part of the one S4 change (K1), under the S4 record's PLAN, after P5's tag. Steps:

1. Re-ground `cmd/mcp-server-magictools/main.go`, `internal/client/lifecycle.go`, `internal/handler/proxy_*.go` and the
   dashboard files at the S4 change's starting tree (I3), and record `go mod graph` before (L8).
2. Write P6's tests from the map, red, then:
   - boot order: `ipc.ListenPrimary` ahead of `startBackgroundWorkers` and `executeBootSequence`; on the primary the
     `hfsc.Store` (namespace `mcp-server-magictools`) and `broker.Server` up before the first spawn;
     `MCP_HFSC_ENDPOINT` in the spawn environment; secondaries with their own `Store`, no broker, no grants; degraded
     primary per A24;
   - the registry opt-in parser (`hfsc: {produces: {<tool>: [classes]}}` with `ORCHESTRATOR_ENABLED: "1"`); grant
     minting through `CallToolWithParams` with the allowlisted `Meta.Additional`, written last; revocation at every
     completion kind; inbound grant stripping; redaction at every frame tap; the result secret check; *record pass 5,
     second set, 2026-12-15 (G9):* the call's `secret` and `grantId` removed by exact value from every child error
     frame and error text before it is logged or relayed;
   - resource templates and the four tools registered under authority `magictools` on a serving process; the four
     inventory rows (I5);
   - the Tier-1 replacement for every proxied tool neither squeeze-bypassed nor presentation-owned (U5);
     `ringBufferTargets` and `proxyIsRingBufferTarget` retired; the structured diversion at
     `internal/handler/proxy_service.go:468-477` removed (U6);
   - retirement: `internal/hfsc`, `internal/util/hfsc`, the `HFSC_STREAM`/`HFSC_FINALIZE` branch with the go-sdk log
     handler at `internal/client/lifecycle.go:292-308` deleted once together with `handleHFSCChunk` and
     `handleLLMTrace` (K1), `interceptTier2HFSC` and the `hfsc_stream` trap, `Proxy.Tier2Timeout`, any `mcplib/hfsc`
     use, `orphan_stream_ttl_minutes` and its six sites (U4), `StartCleanupSweep`, the four legacy counters, the five
     `hfsc_*` keys and the dashboard HFSC cards (U3, I1), the 0025 allow-list entry (U8); the legacy `artifacts`
     directory removed once at first start with its size reported (U7); a legacy child's `hfsc_stream` answered with
     P8's `isError`;
   - `TestTestsIsolateFromLiveService` (K3), checking the ~~eight~~ ~~nine~~ fourteen variables (G3; `USERPROFILE` added, follow-up P4-1 closed; *record pass 4, 2026-12-15:* `APPDATA`, `XDG_CONFIG_HOME` and the three `MCP_MAGIC_TOOLS_*` overrides added) over the seven functions and nine helpers of MADR K3. *Owner ruling, 2026-12-15, on follow-up P4-2, "Allow explicit empty override (Recommended)":* the gate accepts an `MCP_MAGIC_TOOLS_CONFIG`, `MCP_MAGIC_TOOLS_CONFIG_DIR` or `MCP_MAGIC_TOOLS_DB_PATH` set to `""`, but only when every OS variable of K3 is set to `t.TempDir()` values in the same test, so the default resolves inside the temporary directory; existing tests such as `internal/config/paths_test.go:45` stay as they are. Plant: a scratch test that sets an override to `""` and leaves one OS variable (for example `APPDATA`) unset fails the gate;
   - *record pass 4, 2026-12-15 (G7):* one configured `FrameBytes` passed to the server transport's `Limits`, each
     Command client's `Limits` and `hfscmcp`'s options, with `EventBytes` raised with it; the default stays 4 MiB.
3. Record `go mod graph` after, with the `replace` in place; any module or version change not in section 2's list
   stops the phase (L8).

Files: `cmd/mcp-server-magictools/main.go` and its config, wizard and dashboard files; `internal/client/lifecycle.go`,
`transport.go`, `snapshot_helpers.go`; `internal/handler/proxy_handlers.go`, `proxy_service.go`,
`proxy_pipeline_helpers.go`, `proxy_postprocess_helpers.go`, `resource_handlers.go` and the inventory files;
`internal/config/*`; `internal/telemetry/optimization_metrics.go`; `internal/logging/*` (redaction); deleted:
`internal/hfsc/**`, `internal/util/hfsc/**`; new tests beside each; `scripts/plants/0044-p6.json`. The S4 record owns
the root `go.mod`, `go.sum` and `scripts/fleet_boundary_check.py`'s B3 change. *Named 2026-12-15:*

- the dashboard files: `cmd/mcp-server-magictools/dashboard_views_ext.go` and, if tab 3 still exists (I1),
  `cmd/mcp-server-magictools/dashboard_views_mid.go` (U3); shared with 0046's CS4 and 0047's LV3 (see
  [Shared-file ownership](#shared-file-ownership));
- the file holding 0025's `TestDeclaredCounterHasWriterAndReader` allow-list (U8): a test in `internal/telemetry`
  (0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md, its Phase 7 test list); the file is
  whatever 0025's Phase 7 created, re-grounded in step 1, and P6 removes only the two-counter entry;
- the K3 gate's file: `internal/testsafety/live_service_isolation_test.go` (new), beside 0010's
  `internal/testsafety/guard_test.go`; it scans the root module and `fleet/`;
- the inventory tests (I5): `internal/handler/register_inventory_lock_test.go`,
  `internal/handler/inventory_titles_test.go`, `internal/handler/inventory_annotations_test.go`.

Hosts: the three hosts, root and fleet: macOS `run-heavy -- make test`; Linux
`run-on-host --need linux --no-wsl -- make test`; Windows `run-on-host --need windows -- env GOWORK=off go test
-tags magictoolstestseam ./...` and the fleet line; race `run-on-host --need linux --no-wsl --race -- make race`;
`make lint` under three GOOS on this macOS machine. Windows primary-bind tests run once 0049's build has landed, else
they skip naming 0049 (Q7). The 0045 smoke gate runs before the push of the S4 change if `CLAUDE.md` then requires it,
through the three host lines and under the stop rules of [The live service](#the-live-service-k3).

Exit: as above, on the S4 change's tree, with the S4 record's own checks (L8, F5's root side, P12's and I4's root
half) green in the same change. Stop rule: as above; any edit the S4 record does not authorise stops the phase.

### Phase P7: dropped

*Dropped 2026-12-15* by the owner's ruling "Defer to its own pair (Recommended)" (MADR rows G2 and G6). ~~The MADR
names P7's content (read grants between sub-servers and `hfsc.route`) but its state table holds no decided row for it;
P7 starts with an amendment that adds its rows (Q8).~~ Read grants and `hfsc.route` stay reserved; `route` returns
`-32601`, tested in P3 (G2). A later greenfield MADR and PLAN design them when they are needed. Nothing in this PLAN
depends on P7.

### Phase P8: second-account runs and benchmarks

Rows: the P8 halves of A18 and L5; K4.

P8 starts after P6 and does not wait on P7, which is dropped; the MADR's combined order places it with 0046's CS6.

Steps:

1. `TestPeerUIDMismatchRefused` with a real second account on the Linux machine and this macOS machine, and
   `TestNamedPipeSecondAccountRefused` natively on the Windows laptop; each recorded as run, not skipped (F3).
2. `BenchmarkTransfer*` with a recorded baseline per host. A default changes only by an amendment (P3, section 6).
3. Power-loss durability stays unclaimed (section 4) unless an amendment adds a row for it.

Files: test-only changes if the second-account harness needs them; `scripts/plants/0044-p8.json`.

Hosts: the three hosts, each with its second account set up by the owner. Exit and stop rule: as above; a missing
second account is a stop, never a skip that passes.

### Phase P9: view lifecycle (~~proposed, 2026-12-24, MADR record pass 32~~ in progress, 2026-12-24: the owner's word "Build HFSC P9 (view lifecycle)")

Rows: G81 (`Extend` on a derived publication), G82 (a derived publication once its source is revoked) and G83 (the
source link). ~~All **open** in the MADR.~~ *MADR record pass 33, 2026-12-24:* all three decided by the owner
(verbatim: "Cap at the source (Recommended)", "View refuses reads (Recommended)", "Persist the source ID
(Recommended)"), the outcomes the steps below were written for; the MADR is `accepted` again. ~~P9 stays **proposed**:
it does not start until the owner approves it and says `do phase P9`.~~ *2026-12-24:* **in progress**; the owner
approved it, verbatim: "Build HFSC P9 (view lifecycle)". It depends on no other phase of this PLAN and
may run before or after P6 and P8.

Steps, for the ruled outcomes (each row's (a)):

1. Re-ground at P9's HEAD the lines the rows cite at `87ea0b7`: `fleet/hfsc/store.go:563-573` (`availableLocked`),
   `:629-700` (`newPublicationFrom`, `sourceOf`), `:722-778` (`Revoke`, `Extend`), `:780-809` (`All`);
   `fleet/hfsc/derive.go:27-87`; `fleet/hfsc/persist.go:22-47`; `fleet/hfsc/object.go:37-50`; `fleet/hfsc/fs.go:80`.
   A changed meaning stops the phase.
2. Tests first, each seen red on the code as it stands: `TestDerivedRecordCarriesSource` and
   `TestLegacyDerivedRecordFailsClosed` (G83), `TestExtendViewCappedAtSource` (G81),
   `TestViewUnreadableAfterSourceRevoked` (G82), with `TestTTLClampAndExtend` (R5) and `TestDerivedViewTakesRequestedPublication`
   (G67) re-run green.
3. G83: the publication record gains `source` (`omitempty`), set by `newPublicationFrom` from `Derive`'s `id` and from
   the publication `sourceOf` chose for `Publish` with `DerivedFrom`.
4. G82: one helper, called under the store lock by `availableLocked` and by `FS`'s listing, refuses a derived
   publication whose source is absent, revoked or expired, following a view of a view to its root; `All` reports such a
   view as revoked.
5. G81: `Extend` caps a derived publication at its source's current `ExpiresAt`, and is `ErrUnavailable` when the
   helper of step 4 refuses the source.
6. Plants in `scripts/plants/0044-p9.json`, one or more per row as the MADR rows name; each caught in a scratch copy.
7. `fleet/CHANGELOG.md`: an entry for the next fleet tag (the on-disk `source` field, the two behaviour changes). The
   tag itself is the owner's word, not this phase's.
8. *Deviation 2, 2026-12-24 (pass 3; MADR row G84):* `sourceOf` and `latestOf` choose only a candidate for which
   `readableLocked` holds; `TestSourceChoiceSkipsUnreadableChain` (`fleet/hfsc/chain_test.go`) red, then green; two
   plants added to `scripts/plants/0044-p9.json`. Files added: `fleet/hfsc/chain_test.go`.

Files: `fleet/hfsc/store.go`, `fleet/hfsc/persist.go`, `fleet/hfsc/fs.go`, `fleet/hfsc/derive.go` only if step 3
needs it; tests in `fleet/hfsc/retention_test.go`, `audience_test.go` and `persist_test.go`;
`scripts/plants/0044-p9.json`; `fleet/CHANGELOG.md`.

Hosts: the single package `go test ./hfsc` may run on the session host for each red-green step. The fleet module's
suite and any `-race` run go through `run-on-host` (one heavy run per host at a time). ~~G82 (b), if ruled, adds a
lock-window test that repeats under `-race -count=50` on Linux and this macOS host before its commit.~~ *Record pass
33:* G82 (b) was not chosen; P9 adds no new goroutine or timer test. No `_windows.go`
code is expected; if any appears, it passes natively on the Windows laptop (K4).

Exit: no blocker; every one of G81 to G83 tested red then green; every plant caught; `make check-records`
and `make markdownlint` exit 0; `make lint` under three GOOS prints `0 issues.` for the fleet module. Stop rule: as
above; a case outside G81 to G83, or a step the ruled outcomes do not cover, goes to the owner as a deviation.

## Verification

- Per phase: the map's tests red, then green, on the three hosts; every plant `CAUGHT`; the fuzz targets run;
  `fleet_boundary_check.py`, `ci_contract_check.py`, `make check-records` and `make markdownlint` exit 0; `make lint`
  under three GOOS prints `0 issues.` for both modules.
- After P5: the tag's F6 and K2 evidence.
- After P6: the S4 change's checks, and the whole suite on three hosts with race on Linux.
- The K4 read over the execution record at each phase's exit.

## Rollout

- PS to P4 add unexported, untagged packages; no consumer sees them until the tag after P5.
- The tag after P5 publishes the HFSC packages for adopters, who require that tag, never a `replace` or workspace.
- P6 reaches the MagicTools binary only through the S4 change and its release check (F5).

## Rollback

- PS to P5: the owner reverts the phase's commit. No root code imports fleet before S4, so the binary is unaffected.
- A published tag is never moved or deleted. A defect in it is fixed by a later patch tag with its own CHANGELOG entry.
- P6: the S4 change is reverted as one unit, with its root `require` and `replace` (K1), so the root never requires
  fleet without the code that uses it.
- U7's removal of the legacy `artifacts` directory at first start cannot be undone. Its files are expired legacy output
  with no reader after P6; the removal reports the size.
- HFSC's own store holds cache data with a TTL; deleting `<cache>/<namespace>/hfsc` loses only unexpired publications.

## Completion Criteria

- Every decided row in the map is tested red then green, with its plant caught, or verified by the named record.
- P0's checks pass; Gate R is recorded (*record pass 5, 2026-12-15:* with the pre-observation hook record's tag, Q9;
  *second set:* go-mcp-lib `v0.2.0` carrying 0024 and 0025, or `v0.3.0` for G8 under H26's fallback);
  the tag after P5 is published with F6's and K2's evidence.
- P6 has landed in the S4 change, with the S4 record's checks green.
- ~~P7 is executed under its amendment, or recorded as not executed with the reason.~~ P7 is dropped (MADR G2, G6); no
  completion criterion depends on it.
- P8's second-account runs are recorded as run on each host.
- *MADR record pass 32, 2026-12-24:* ~~rows G81 to G83 are ruled, and P9 has built and tested them, or the owner's
  ruling makes P9 records-only.~~ *Record pass 33:* P9 has built and tested rows G81 to G83, as ruled.
- The status moves to `complete` only when all of the above hold.

## Execution record

Passes are numbered as they run: `Phase <name>, pass <n> (<date>)`, each with the commands, exit codes and output that
verify it, the plants' `CAUGHT` lines, and a dated deviation entry for every departure from this PLAN.

### Phase P0, pass 1 (2026-12-15)

Run on the owner's approval of 2026-12-15 ("Approved to commit to main/master and proceed"), P0 only. Read-only
against the tree: scratch modules and one scratch clone under `<scratch>/mt0044-p0/`, no file of the tree changed
except this entry. No built binary of this module ran, the live MagicTools service was not touched, and no heavy run
was needed (this macOS machine only; single-package and scratch-module `go test` runs). `<scratch>` stands for the
session's scratch directory.

**Verdict: P0's exit criterion is met.** A1, A20 and M12 (string and integer tokens) pass, each with its plant caught;
no citation changed; no decided row changes. P0's other findings, below, go to the owner.

#### Step 1: heads

| Repository | Head | `git status --short --branch` |
| :--- | :--- | :--- |
| this repository | `8418c2a` | `## main...origin/main [ahead 3]`, nothing else (clean) |
| go-mcp-lib | `257307e` | `## main...origin/main [ahead 1]`, nothing else (clean) |

go-mcp-lib's `git diff --stat 23c8bca 257307e` lists `docs/README.md` and 0024's MADR and PLAN only, so its code at
`257307e` is its pushed `main`, `23c8bca`.

#### Step 2: citations re-grounded

Method: a Python read of the MADR extracted every `file:line` citation (189), and a search added the seven `0039:N`
citations and the two prose ones (`line 534`, `line 31`): 198 in all. Each was read at HEAD: this repository at
`8418c2a`, go-mcp-lib at `257307e`, Go 1.27.5's `GOROOT/src`, the module cache for `go-winio@v0.6.2` and
`x/sys@v0.50.0`, and mcp-server-duckduckgo at `320409b` (its HEAD). `git diff --stat f7aa23c 8418c2a` outside `docs/`
lists only `scripts/ci_contract_check.py`, its test and `scripts/plants/0045-ci-contract.json`, none of which the MADR
cites, so every cited code file of this repository is byte-identical to the revision the record last grounded it at;
each cited line was still read and matched against the MADR's claim.

| Group | Citations | HELD | MOVED | CHANGED |
| :--- | ---: | ---: | ---: | ---: |
| This repository: code, `go.mod`, `fleet/go.mod`, `fleet/CHANGELOG.md`, `scripts/`, `ci.yml`, `Makefile`, `.golangci.yml` (with the bare `:N` continuations and the two prose cites) | 150 | 150 | 0 | 0 |
| go-mcp-lib (`mcp/`, `protocol/`) | 28 | 28 | 0 | 0 |
| Go standard library and module cache (`sniff.go`, `buildcfg/exp.go`, `syscall_bsd.go`, `syscall_linux.go`, `go-winio` `pipe.go`, `x/sys` `zsyscall_windows.go`) | 6 | 6 | 0 | 0 |
| mcp-server-duckduckgo `internal/engine/video.go:62-84` (unchanged since `320409b`) | 1 | 1 | 0 | 0 |
| 0039-REPORT (`0039:393`, `:443`, `:793`, `:922`, `:980`, `:1005-1021`, `:1423`; no commit touches it since `95927a7`) | 7 | 7 | 0 | 0 |
| The MADR's own lines in row G6, pinned "at the lines of record pass 3 (`36010d3`)" | 6 | 0 | 6 | 0 |
| **Total** | **198** | **192** | **6** | **0** |

MOVED, all in row G6's cell and all pinned to `36010d3`: MADR:1051-1054 is now 1101-1104; MADR:1205-1206 is 1255-1256;
MADR:1852 is 1990 (row A12); MADR:2152 is 2319; MADR:900 and 1045 are 950 and 1095; MADR:2379 is 2555. At HEAD those
lines carry record pass 4's own G2 and G6 annotations (P7 struck through, `hfsc.route` `-32601`), which is what row G6
decides; their meaning is unchanged.

Notes on reading: the cell at MADR:196 cites `Makefile` lines `:65`, `:69`, `:73`, `:77`, `:86` and
`scripts/fleet_consumer_smoke.py` `PACKAGES` at `:40`; all held. Row K3's `config.go:525`, `:526`, `:530-536` and
`:539` are `internal/config/config.go` (`New`, `EnvDBPath`, the legacy migration, `ResolvePaths`); held.
`ipc.ListenPrimary` has one production call site, `cmd/mcp-server-magictools/main.go:534`, as MADR:169 says; two
tests in `internal/ipc/ipc_integration_unix_test.go` also call it.

Drift in this PLAN's own citations, all pinned to `36010d3` (annotated here, not edited above): MADR:1346 is now 1448;
MADR:2327 is 2503; MADR:566 is 616; MADR:1827 is 1965; MADR:1711 is 1836; 0046-MADR:3420-3478 is 3420-3481 (record
pass 4 inserted three lines at 3466); 0047-MADR:1148-1175 is 1148-1177. `CLAUDE.md:30-36`, `:36-40`, `:45-48` and
`Makefile:88` held. The state table, counted by a Python read of its ID and Outcome cells: 156 rows, 152 decided (147
"decided" and five "**decided**": F5, F7, U3, U5, U6), 4 out of scope (M10, F8, U1, G6), 0 open, no duplicate ID, as
this PLAN states.

#### Step 3: go-mcp-lib checks

Scratch module `example.com/mt0044p0` (`<scratch>/mt0044-p0/gomcp`), `go 1.27.5`, `GOWORK=off`, no `replace`, requiring
`github.com/maccavelli/go-mcp-lib v0.1.1-0.20261215203904-23c8bca31709`, the pseudo-version of the pushed `main`
`23c8bca`, resolved through `proxy.golang.org` (`env GOWORK=off GOFLAGS=-mod=mod go list -m -json
github.com/maccavelli/go-mcp-lib@23c8bca`, origin hash `23c8bca317097d5d8b154f881670ce8dde4aade9`). Tidy selected
go-sdk `v1.8.0`. Pair: `mcp.InMemoryTransport()`, `mcp.NewServer`, `mcp.NewClient`, a tool registered with
`mcp.AddTool`.

Command: `env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C <scratch>/mt0044-p0/gomcp test -count=1 -v ./...`,
exit 0, six tests `PASS`. Each plant is the same command with `P0_PLANT=<name>` and `-run '^<Test>$'`, exit 1.

| Row | Test | Result (exit 0 run) | Plant (`P0_PLANT`) | Plant run: exit 1, CAUGHT by |
| :--- | :--- | :--- | :--- | :--- |
| A1 | `TestA1GrantRoundTrip` | `CallToolWithParams` with `Meta.Additional["io.github.maccavelli/hfscGrant"]`; the handler reads `"grant-canary-0044"` | `a1`: the grant written into the tool arguments instead | `FAIL A1 handler saw grant <absent>, want "grant-canary-0044"` |
| A20 | `TestA20WrapperRemovesGrant` | a wrapper around the tool handler moves the grant to an unexported context value and deletes the key from `RequestContext.Params`; the inner handler's `Params` has no key | `a20wrap`: the deletion removed | `FAIL A20 inner handler's Params still carries "io.github.maccavelli/hfscGrant"` |
| A20 | `TestA20MiddlewareView` | a stripper as the first `UseMiddleware` link: a later link's `Parameters()` and the handler's `Params` have no key; the `Observation` layer, outside it, still sees it (reported, see the finding below) | `a20mw`: the deletion removed | `FAIL A20 later-user-link still sees …` and `FAIL A20 handler still sees …` |
| A20 | `TestA20ObservationStrip` | the stripper installed as the `Observation` layer: `Authorize`, `Admission`, a user link and the handler all see no key | `a20obs`: the deletion removed | four `FAIL A20 <layer> still sees …` lines (authorize, admission, user-link, handler) |
| M12 | `TestM12StringToken` | request `progressToken` `"tok-0044"`; the handler calls `ServerSession.NotifyProgress`; the client's `Progress` callback receives `"tok-0044"`, progress 0.5 | `m12str`: the notification not sent | `FAIL progress notification never arrived` (5 s bound) |
| M12 | `TestM12IntegerToken` | request `progressToken` integer `7` (`ProgressTokenFromInteger`); the handler reads it with `AsInteger()` and sends `int64(7)` through `NotifyProgressWithParams`; the client receives `json.Number` `7`, a JSON number token, not a string | `m12int`: the token stringified before sending | `FAIL M12 integer token delivered as string 7` |

Harness corrections inside this pass, before any check was judged: the first build failed to compile
(`CallToolResult.IsError` is a `protocol.Field[bool]`), and the first run of the integer case failed in the harness
itself, whose type switch accepted `float64`, `int64` and `int` but not `json.Number`, the type the SDK's decoder gives
a JSON number. `json.Number` comes only from a number token; the `m12int` plant shows a string token arrives as a Go
`string`. Neither was a go-mcp-lib failure.

Recorded for Gate R, not judged here, at `23c8bca`: `ImageResult` and `ResourceLinkResult` exist
(`mcp/results.go:45,57`), with `TextResult` (`:12`), `JSONResult` (`:21`) and `ErrorResult` (`:35`); the protocol
constructors `ContentBlockFromTextContent`, `…ImageContent`, `…AudioContent`, `…ResourceLink` and
`…EmbeddedResource` exist (`protocol/owned.go:841,857,873,889,905`); `mcp.ResourceError` does not exist (`git grep`
for `func ResourceError` at `23c8bca` finds nothing). The codec bound is still 4 MiB: `codec.DefaultBounds` sets
`MaxFrameBytes: 4 << 20` (`codec/codec.go:25`; ceiling 64 MiB, `:39`); the transport frame defaults to 4 MiB, explicit
to 16 MiB, 64 MiB with `AllowLargeFrames` (`internal/transporthandle/policy.go:36,43`).

#### M10: request draft for go-mcp-lib

For the coordinator to carry to go-mcp-lib's own record; this repository does not edit go-mcp-lib, and M10 stays out
of scope here.

> **Request (from mcp-server-magictools 0044, row M10): let a server declare tool `_meta` and server `extensions`.**
> At `23c8bca`, `mcp.ToolRegistration` has no `Meta` (`mcp/tools.go:26-33`), and the server capabilities go-mcp-lib
> builds declare only tools, prompts and resources (`mcp/server.go:191-200`), although the 2026-07-28 binding has
> `ServerCapabilities.Extensions` and `.Experimental` (`protocol/owned.go:4220-4221`) and the SDK's `Tool` has `_meta`.
> Asked: (1) an optional `Meta` on `ToolRegistration`, emitted as the tool's `_meta` in `tools/list` on both eras and
> validated by the protocol codec, so a producer can declare, per tool, the HFSC classes it produces (for example
> `io.github.maccavelli/hfsc: {"produces": ["image"]}`); (2) an optional server `extensions` declaration on
> `ServerOptions`, emitted in `server/discover` and `initialize`, so a server can advertise `io.github.maccavelli/hfsc`
> with its protocol version; (3) the client side reading both (`ClientSession.ListTools` and
> `ClientSession.Capabilities`). Acceptance: a tool registered with `Meta` lists it unchanged; an invalid `_meta` is
> refused at registration; a declared extension appears in the discover and initialize results and reads back through
> `Capabilities`. Until it ships, 0044 uses the registry declaration of section 9, and nothing in 0044 waits on it.

#### Step 4: the mcplib HFSC emitter census

Command: `python3 <scratch>/mt0044-p0/census.py <coordinator>/fleet/repos.toml`, exit 0: for each of the ten
repositories the coordinator registers, `git grep -F -c` at HEAD over tracked files for `HFSC_STREAM|`,
`HFSC_FINALIZE|` and `hfsc_stream`. A second run, exit 0, searched for `/hfsc"` (an import of an `hfsc` package) and
`mcplib/hfsc`.

| Repository (HEAD) | Go files | Go test files | Other files |
| :--- | ---: | ---: | ---: |
| magic-cli-remote (`9e26d284`), gobble-cli (`3e16518`), acp-go-sdk2 (`629b869`), go-selfupdate-lib (`9dd954d`), go-llmprovider-sdk (`3f75581`), go-tui-lib (`68a168c`), go-shared (`e4deec5`) | 0 | 0 | 0 |
| mcp-server-duckduckgo (`320409b`) | 0 | 0 | 0 |
| go-mcp-lib (`257307e`) | 0 | 0 | 1 (its 0016 MADR) |
| this repository (`8418c2a`) | 3 | 1 | 4 (0044 MADR and PLAN, 0038 and 0039 REPORTs) |

This repository's Go hits: the one emitter, `internal/util/hfsc/dispatch.go` (`HFSC_STREAM|v2|` at `:110`,
`HFSC_FINALIZE|v2|` at `:139`, and one `hfsc_stream`); the receivers `internal/client/lifecycle.go` (`:302`) and
`internal/handler/proxy_handlers.go` (three `hfsc_stream`, the trap); the test `internal/hfsc/registry_test.go`. The
import search finds Go hits only in this repository (`internal/client/lifecycle.go` and `manager.go` import
`internal/hfsc`); no Go file in any registered repository imports an mcplib `hfsc` package (documentation mentions
only: go-llmprovider-sdk 1, this repository 5, go-mcp-lib 2). mcp-server-duckduckgo requires go-mcp-lib `v0.1.0` and
`go-mcp-lib/fleet v0.1.0` and emits nothing. Census: **one emitter in the fleet, MagicTools' own sender copy, which P6
retires.**

#### Step 5: jsonschema-go post-processing

Scratch module `example.com/mt0044p0schema` (`<scratch>/mt0044-p0/schema`), requiring go-mcp-lib `v0.1.0` as
`fleet/go.mod` does. `env GOWORK=off GOFLAGS=-mod=mod go mod tidy` selected **`github.com/google/jsonschema-go
v0.4.3`**, the version already in the graph through go-sdk `v1.8.0`; `go list -m -versions` shows `v0.4.4` published.
`jsonschema.For[WriteParams](nil)` on A.3's `WriteParams` infers the types, `required` and `additionalProperties:
false`; post-processing sets A.1's patterns (`uploadId`, `epoch` `^[0-9a-f]{32}$`; `partSha256` `^[0-9a-f]{64}$`), the
A.1 integer bounds (0…9007199254740991), `length` ≥ 1 and `contentEncoding: base64`. The resolved schema accepts a
valid instance and rejects eight bad ones. Command `env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go test
-count=1 -v ./...`, exit 0. Plant `P0_PLANT=schema` (post-processing skipped): exit 1, six `FAIL … accepted` lines
(uppercase `uploadId`, short `epoch`, negative `offset`, `offset` over 2^53−1, zero `length`, 63-hex `partSha256`); the
unknown member and the missing `data` are refused by inference alone.

#### Step 6: trace level (A5)

Production MagicTools can reach trace: `--debug` sets `util.LevelTrace`, then `--log-level`, then the configured
`logLevel` (`cmd/mcp-server-magictools/main.go:227-237`, held; 0047's grounding row at its line 211). Under 0047, trace
comes only from a person: the dashboard dial may raise to `TRACE` (0047 rows U7, V1) and the config file may set it
(V21), while every tool refuses it (U5, V7, V11). So A5's canary test runs at trace as written.

#### Step 7: fleet boundary and go-sdk

`python3 scripts/fleet_boundary_check.py --root <repo>`, exit 0, twelve `ok` lines (`module-path` to `fleet-go-line`).
`env GOWORK=off GOFLAGS=-mod=readonly go -C fleet list -deps=false -test -f '{{.ImportPath}} {{join .Imports " "}} {{join
.TestImports " "}} {{join .XTestImports " "}}' ./...`, exit 0: 14 package lines, 0 naming
`github.com/modelcontextprotocol/go-sdk` (control: 9 name go-mcp-lib). `git status --porcelain` empty afterwards.

#### Step 8: root versions (F2, G1)

`env GOWORK=off GOFLAGS=-mod=readonly go list -m …` in the root: `golang.org/x/sys v0.50.0` (`go.mod:30`),
`golang.org/x/sync v0.25.0` (`:29`), `github.com/Microsoft/go-winio v0.6.2` (`:6`), `golang.org/x/text v0.44.0`
(`:32`, a direct requirement, so in the root graph). `fleet/go.mod` has `x/sync v0.20.0`, `x/sys v0.41.0` and
`x/text v0.14.0` as `// indirect` (`:15-17`) and no `go-winio`. P1's `x/text` requirement is therefore `v0.44.0`, and
F2's plant ("`x/sys` one minor above the root's") is `v0.51.0`.

#### Step 9: neighbouring records

- 0049: not landed. Its PLAN is `in-progress` with "Not started" in its execution record, and `git grep
  MCP_MAGIC_TOOLS_PIPE_NAME -- '*.go'` at HEAD finds nothing. Windows primary-bind tests skip, naming 0049 (Q7, K3).
- 0050-REPORT's removal: not landed. `cmd/mcp-server-magictools/main.go:77` and `:462` still hold the pipeline gate
  and `RegisterPipelineTools`, and `internal/handler/inventory_titles_test.go:13-30` lists 18 native tools,
  `execute_pipeline`, `validate_pipeline_step`, `cross_server_quality_gate` and `generate_audit_report` among them.
  **Native tool count: 18** (I5).
- 0025: Phases 6 to 8 have not run (its PLAN is `accepted`, its execution record "Empty until the phases run.").
  `TestDeclaredCounterHasWriterAndReader` does not exist yet (`git grep` at HEAD finds nothing); 0025's Phase 7 puts
  it in `internal/telemetry` with the two-counter allow-list entry naming 0044 row U8 (0025 PLAN, Phase 7, "Tests and
  plants"). P6 re-grounds the file it created.

#### Step 10: `TestModuleSafety` and a fleet `go list` test

`env GOWORK=off GOFLAGS=-mod=readonly go test -count=1 -run '^TestModuleSafety$' -v ./internal/testsafety` at HEAD:
exit 0. In a scratch clone (`git clone --no-hardlinks` of this repository into `<scratch>/mt0044-p0/mtclone`), a file
`fleet/p0probe_test.go` calling `exec.Command("go", "list", "-m", "-json", "all")`: the same command exits 0, so a
literal program name is accepted (`internal/testsafety/guard_primitives.go:343-348` flags only a non-constant name in
a test, and `go` is not in `cmdWords`, `internal/testsafety/guard.go:124-131`). Control, the same file with the name
from `os.Getenv`: exit 1, `rule B: fleet/p0probe_test.go:12: primitive "test-exec-nonliteral" is not on the
allowlist`, which shows the guard walks `fleet/` (no nested-module skip, `guard.go:231-243`). `TestImportBoundaries`
and `TestRequirementsNotAboveRoot` may therefore run `go` by its literal name.

#### Findings for the owner

1. **A20, where the grant is visible.** go-mcp-lib's receiving chain nests observation, the mandatory gate, output
   validation, authorization, admission, user links and dispatch, in that order (`mcp/middleware.go:16-17`), and
   `Observation` takes a single link (a second install is an error, `:142-145`). A stripper in the first user link
   hides the key from later links and from the handler, but `Observation`, `Authorize` and `Admission` still see it; a
   stripper installed as the `Observation` layer hides it from every other layer, but then occupies the one slot an
   adopter would use for its own observation. A20's decided outcome (the child's tool handler never sees the key)
   holds either way, so nothing stops; which placement `hfscmcp` uses in P5, and what an adopter is told, is a P5
   design point for the owner. *Record pass 5, 2026-12-15:* ruled by the owner, "Ask go-mcp-lib for a hook" (MADR row
   G8): neither placement above; `hfscmcp` strips the grant through go-mcp-lib's pre-observation hook record (a
   pre-observation hook, or several `Observation` layers; `mcp/middleware.go:144,154` at `v0.1.0`, `:145,155` at
   `23c8bca`), so no layer and no log sees it and the handler path still receives it. Gate R and Q9 now hold that
   record and its tagged release. *Record pass 5, second set, 2026-12-15:* the record is go-mcp-lib's
   `docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md`; by its H02 the mechanism is `RedactMeta` and
   `RedactedMeta`, and by its H26 it ships in `v0.2.0` (G8). The `a20wrap` plant above checked P0's scratch wrapper,
   which P5 no longer builds (map row A20).
2. **The go-mcp-lib revision.** Step 3 asks for "the pushed `main` commit that 0024 will tag". 0024 is accepted but not
   built, so that commit does not exist yet; the checks ran at the pushed `main`, `23c8bca`, whose code equals the
   local head `257307e`. 0024's build changes the codec bound, adds `mcp.ResourceError` and a Stdio constructor;
   P5's own `TestGrantRoundTripParamsMeta`, `TestChildHandlerCannotSeeGrant` and `TestDeliverSendsProgress` re-prove
   A1, A20 and M12 against the `v0.2.0` tag, and Gate R reads that tree.
3. **jsonschema-go.** Tidy selects `v0.4.3` today; `v0.4.4` is published. F2 takes "what `go mod tidy` selects" at P2.

No deviation entry: no step departed from this PLAN except as noted in finding 2, which changes no decided row.
The scratch scripts (`cites.py`, `dump.py`, `selfref.py`, `extcites.py`, `census.py`, `rowcount.py`) and the two
scratch modules stay outside the tree, as P0's "Files: none in the tree" requires.

### Phase PS, pass 1 (2026-12-18)

Run on the owner's approval of 2026-12-17 ("approved to proceed"), PS only. Not at the exit. The Windows laptop's
queue was held by another repository's `python scripts/check_claims.py --self-test --full` for the whole pass (depth 1,
that job already past 50 minutes at the first claim). Two `run-on-host --need windows` claims were cancelled by the
harness cap of 600 seconds while still queued. Nothing ran there. `TestNamedPipeSquatFailsStartup` and
`TestNamedPipeRejectsRemote` have not run, and their plants have not been caught. That is not a skip.

#### What ran

| Command | Host | Exit |
| :--- | :--- | :--- |
| `python3 scripts/fleet_boundary_check.py --case module-path` | this macOS machine | 0 |
| `GOWORK=off go -C fleet test -count=1 ./internal/... .` | this macOS machine | 0 |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | 0, after the deviation below |
| `python3 scripts/ci_contract_check.py` | this macOS machine | 0 |
| `golangci-lint run` on `fleet/internal/...` and `fleet`, GOOS linux, windows and darwin | this macOS machine | 0 |
| `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...` | this macOS machine | 0 |
| `run-on-host --need linux --no-wsl -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...` | the Linux machine | 0 |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./internal/...` | the Linux machine | 0 |
| `run-heavy -- env GOWORK=off go -C fleet test -run '^$' -fuzz '^FuzzFrameDecode$' -fuzztime 8m ./internal/frame` | this macOS machine | 0, 274,369,670 execs, no crash |
| `python3 scripts/plant.py scripts/plants/0044-ps.json` | this macOS machine | 1, 21/23 caught |

`FuzzHello` was started and killed at about 5m48s of fuzzing by the same 600-second cap, after 245 seconds in the local
queue. Status 130. It had not crashed. It does not count. `FuzzAuth` was not started.

Plants caught on this machine: P11, F1, F3, F2 (both), L3 (go-mcp-lib and mcplib), P9, W3, W7 (second hello, timer,
evict), A2, A9 (four), A15, A17, A19, A18. L5 and L6 printed `no tests to run` and were not caught. F1's caught line is
`FAIL no-host-import` because `go list` refused the new requirement under `-mod=readonly` (`go mod tidy`), not because
the check named the imported package. The import is in the planted file. A tidy that makes `go list` succeed also pulls
the host module's indirect requirements, which a plant cannot freeze. The check fails closed either way.

`fleet/go.mod` requires `golang.org/x/sys v0.50.0` and `github.com/Microsoft/go-winio v0.6.2`, the root's versions.
go-mcp-lib stays `v0.1.0`. `go mod tidy` wrote `fleet/go.sum` in the same change.

#### Deviations

1. **`in_fleet` and the fleet root test binary (2026-12-18).** `fleet/boundary_test.go` is the file this phase names.
   `go list -test` names that package's binaries `github.com/maccavelli/mcp-server-magictools/fleet.test` and
   `.../fleet_test`. 0048's `in_fleet` treated both as host imports, so `no-host-import` could not pass with the file
   this phase requires. `scripts/fleet_boundary_check.py` now treats those two names as the fleet module. No decided
   row changes. The check exits 0 after the edit.
2. **Fuzz time (2026-12-18).** The plan's fuzz line is 10 minutes. The harness stops a command at 600 seconds, and a
   10-minute fuzz plus its startup does not fit. `FuzzFrameDecode` ran 8 minutes and passed. `FuzzHello` did not finish.
   `FuzzAuth` has not run.
3. **A non-zero admission queue is refused (2026-12-18).** HFSC's setting is 8 slots and no queue, and that is what is
   tested. `Listen` returns `ErrQueue` when `Queue` is not 0, rather than ignoring the field. CSSA's queue of 64 is not
   built here. The field exists. A later phase can implement it without a package global.

No push. The owner commits. This pass is not the exit.

### Phase PS, pass 2 (2026-12-18)

The Windows run the owner asked for. The laptop queue was empty (`depth` 0, `go_jobs` 0).

The first run, `run-on-host --need windows -- sh -c 'env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...; python scripts/plant.py scripts/plants/0044-ps.json'`, exit 0 for the wrapper and `TEST_EXIT:1` for the suite. `Dial` before `Accept` deadlocks on a named pipe: go-winio's first instance does not complete a client open until `Accept` is waiting. Unix sockets do not work that way. Four tests failed with `context deadline exceeded`: `TestPeerUIDMismatchRefused`, `TestPeerPIDNotAuthorization`, `TestPreAuthEvictOldest`, `TestNamedPipeRejectsRemote`. The plant file still printed `23/23` and `PLANT_EXIT:0`, which did not count: those four tests already failed without a plant.

The fix is in the tests and in the pipe buffer, not in the peer check. `Accept` is started before `Dial`. The pipe is given a 64 KiB buffer, because a zero buffer makes a one-byte write wait for a reader and deadlocks the UID test. `TestNamedPipeRejectsRemote` dials the SMB path while `Accept` is waiting, and then a local dial must still succeed, so a busy pipe with nobody listening is not mistaken for a remote refusal.

The rerun, `run-on-host --need windows -- sh -c 'env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -timeout 120s ./...; python scripts/plant.py scripts/plants/0044-ps.json'`, finished in 32 seconds. `TEST_EXIT:0`. Every fleet package `ok`, including `internal/ipc` at 0.169s. `PLANT_EXIT:0`, `23/23 plants caught`. L5's line is `--- FAIL: TestNamedPipeSquatFailsStartup (0.01s)`. L6's line is `--- FAIL: TestNamedPipeRejectsRemote (0.01s)`.

L6's catch is not the one the map describes. The plant replaces `listenPipe` with `CreateNamedPipe` and then `ListenPipe` on the same name, so startup fails before any dial. The unplanted test is the evidence that a remote dial does not take the instance: it passed in the suite above. A plant that makes the SMB dial connect is still unwritten.

`FuzzHello` and `FuzzAuth` are still not finished. No push.

The owner asked, 2026-12-18, for a default 128 KiB pipe buffer if there was not one. go-winio's zero is not a buffer: a write waits for a reader. The 64 KiB set in pass 2 was an implementation choice, not a decided row. `defaultPipeBuffer` is now 128 KiB, both directions. Unix sockets are unchanged. The record does not name a pipe buffer.

### Phase PS, owner rulings on the deviations (2026-12-18, record pass 7)

Recorded before PS's next pass. No code ran for this entry; it changes records only. The rulings, verbatim, and what
each changes:

1. **Deviation 2, fuzz time: "On the Linux machine".** `FuzzHello` and `FuzzAuth` each run their full 10 minutes on
   the Linux machine through `run-on-host --need linux --no-wsl`, by the PS fuzz line in
   [Hosts and heavy runs](#hosts-and-heavy-runs), not on this macOS machine. The fuzz time is not shortened. PS's
   Hosts line is annotated.
2. **Deviation 3, the admission queue: "Implement the queue in PS now (Recommended)".** PS supports a non-zero `Queue`
   before it exits. MADR row G10 is added; G10 joins PS's rows, its map row and its step 3, and P9's map row gains a
   queued listener. Pass 1's refusal (`ErrQueue` at `fleet/internal/ipc/ipc.go:23-26` and `:98-100`,
   `TestQueueRefused` at `ipc_test.go:190`, in the working tree) is replaced, not kept beside the queue. Files added to
   PS's scope: none beyond its list (`fleet/internal/ipc/*.go` and their tests, `scripts/plants/0044-ps.json`).
   0046's CS2 configures CSSA's 16, 64 and 10 s on this mechanism and edits nothing under `fleet/internal/`.
3. **Plant L6: "Write the plant as mapped (Recommended)".** PS's next pass builds L6's plant exactly as the map's L6
   row describes: a scratch listener constructor that creates the pipe with `windows.CreateNamedPipe` without
   `FILE_PIPE_REJECT_REMOTE_CLIENTS`, after which the SMB dial connects and `TestNamedPipeRejectsRemote` FAILs. It runs
   natively on the Windows laptop. Pass 2's startup-failure catch does not count for L6.
4. **Commits: "Records first, PS code when PS passes (Recommended)"** ("Fix the stale PS lines, commit the records on
   your word, and commit the PS code only once PS exits its gates"). The stale lines are fixed in record pass 7 (this
   PLAN's pass-6 lines, the MADR's pass-6 lines, 0046's pass-6 lines and `docs/README.md`). The records are committed
   on the owner's word. The PS code stays uncommitted until PS's exit holds.

What PS's exit still needs, from passes 1 and 2 and these rulings:

- `FuzzHello` and `FuzzAuth`, 10 minutes each, on the Linux machine, as above.
- G10 built red first, its six plants CAUGHT, and its repeat-race runs (PS step 5) exit 0.
- L6's mapped plant CAUGHT on the Windows laptop.
- The final tree run on all three hosts: the Linux fleet line and the Linux race line (`./internal/...`), the
  Windows fleet line with the plant file, and the macOS fleet line. Pass 2's test changes and the 128 KiB pipe buffer
  have not been run on Linux or Windows since.
- A `code-reviewer` pass over the staged diff, no blocker ([Delegation](#delegation)).
- `fleet_boundary_check.py` and the record checks exit 0.

Two questions these rulings leave for the owner:

- PS's next pass is its third build pass. [Stop rules](#stop-rules) make a third build pass a deviation to be put to
  the owner. These rulings resolve passes 1 and 2's deviations; whether they also authorize the third pass is not
  recorded.
- Deviation 2 also recorded that `FuzzFrameDecode` ran 8 minutes, not the PLAN's 10 (pass 1). The ruling names
  `FuzzHello` and `FuzzAuth` only. Whether the 8-minute run stands, or `FuzzFrameDecode` reruns for 10 minutes on the
  Linux machine, is not ruled.

*Ruled 2026-12-18:* the owner answered both, verbatim: "Start; rerun FuzzFrameDecode 10 min (Recommended)". The third
build pass is authorized, and `FuzzFrameDecode` reruns for its full 10 minutes on the Linux machine beside `FuzzHello`
and `FuzzAuth`.

### Phase PS, pass 3 (2026-12-18)

Run on the owner's rulings of 2026-12-18 above ("Start; rerun FuzzFrameDecode 10 min (Recommended)", "On the Linux
machine", "Implement the queue in PS now (Recommended)", "Write the plant as mapped (Recommended)", "Records first, PS
code when PS passes (Recommended)"). **Not at the exit.** L6's mapped plant is not reliably caught, and the step
stopped after failing twice (deviation 1). No code review has run. Nothing is staged or committed.

#### Step 1: re-ground

HEAD `a5da3f2`. `git status --porcelain` listed exactly pass 1's and pass 2's PS files. The cited lines held at the
start of the pass: `ErrQueue` at `fleet/internal/ipc/ipc.go:23-26`, its refusal at `:98-100`, the slot-count refusal at
`:101-103`, and `TestQueueRefused` at `ipc_test.go:190`. `make check-records` exited 0.

#### Step 2: G10, the admission queue

Red first. `TestPreAuthQueue` (new file `fleet/internal/ipc/queue_test.go`) ran against the unchanged `Listen`.
Subtests (1) to (4) failed with `ipc: admission queue is not implemented`. Subtest (6) passed, because pass 1's
`ErrQueue` refused every non-zero queue, so plant (6) is its red. The rebuilt `TestListenerSettingsIndependent` failed on
the same error. Before the red run, only declarations were added so the test would compile: the `QueueWait` field, the
test seams, and an empty `Release`. `Listen` was unchanged.

Implementation in `fleet/internal/ipc/ipc.go`:

- `Admission` gains `QueueWait`. `Listen` refuses a negative `Queue`, and a non-zero `Queue` with `QueueWait` of zero or
  less, before anything is bound. `ErrQueue` and `TestQueueRefused` are removed.
- The first `Accept` starts one accept loop. The loop checks the peer, then gives the connection a slot, queues it, or,
  with queue 0, evicts the oldest slot holder for it. `Accept` returns connections as they take a slot. A queued
  connection is never read. Its queue-wait timer closes it. When the queue is full, the oldest queued connection is
  closed. A freed slot goes to the oldest queued connection. The first-frame read deadline and `Peer.AcceptedAt`, from
  which the handshake timer runs, are set when the connection takes its slot.
- `(*Listener).Release(conn)` frees an authenticated connection's slot. Closing an accepted connection also frees its
  slot. *Implementation fact:* pass 1's pending list never shrank. A connection that authenticated or closed kept its
  slot until it was evicted, so with 8 slots the ninth connection would close an authenticated session. W7 counts only
  connections pending authentication. No decided row changes.
- HFSC's settings are unchanged: 8 slots, queue 0.

Tests:

- `TestPreAuthQueue` has five subtests, one per G10 case. Case (5) is checked inside subtest (1). A fake clock drives
  the queue-wait timers and the deadlines. An admission-event seam tells the test when the loop has finished with each
  connection. The only wall-clock bounds are 5 s waits, and they turn a hang into a failure, never into a pass.
- `TestListenerSettingsIndependent` configures a queued listener (1 slot, queue 1) before HFSC's. It checks both
  listeners' pre-auth frame ceilings and HFSC's settings. It also checks that the queued listener queues at its cap,
  and that HFSC's listener evicts its oldest connection at the ninth and queues none.

Green on this macOS machine (`go -C fleet test -count=1 -v ./internal/ipc`, exit 0), then on all three hosts (table
below). Repeat-race (step 5), `-race -count=50` with `GOMAXPROCS=2` over `TestPreAuthQueue`, `TestPreAuthEvictOldest`
and `TestListenerSettingsIndependent`: exit 0 on the Linux machine and on this macOS machine.

#### Step 3: L6 as mapped (stopped)

The plant is built exactly as the map's L6 row describes. `listenPipe` in a scratch copy calls a scratch constructor,
`plant_l6_windows.go`, that creates every instance with `windows.CreateNamedPipe` and without
`PIPE_REJECT_REMOTE_CLIENTS`. The plant file's L6 case is judged CAUGHT only on the test's own line,
`ipc_windows_test.go:<n>: SMB loopback dial connected`, as the ruling requires. A control, pass 2's startup-failure
plant under that judge, printed `FAIL` (its test failed at `:36` with `All pipe instances are busy.`). So the judge
rejects a failure for any other reason.

Results on the Windows laptop, native:

| Run | Outcome |
| :--- | :--- |
| Full plant file, earlier judge (`--- FAIL` line only) | counted caught. The judge did not record why the test failed, so this does not count |
| `plant.py`, L6 alone, tightened judge | `FAIL`: the test failed at `:47` with `The pipe is being closed.` |
| Full output, same case, separate run | failed for the mapped reason: `ipc_windows_test.go:56: SMB loopback dial connected` |
| `plant.py`, L6 alone, plant conn rebuilt on raw handles | `FAIL`: again `:47`, `The pipe is being closed.` |
| Full output, rebuilt plant, separate run | failed for the mapped reason: `:56: SMB loopback dial connected` |

Cause (read from the output; no further run): `:47` is `t.Fatal(got.err)`. `Accept` returned `ERROR_NO_DATA`. The
scratch listener creates its first instance at listen time. The test's local client can connect to that instance and
close it before the accept loop calls `ConnectNamedPipe`, and `ConnectNamedPipe` then returns `ERROR_NO_DATA`. go-winio
retries on that error (`pipe.go:470-477` in v0.6.2); the scratch listener does not. The defect is in the scratch plant,
not in the test or the product code. Unplanted, `TestNamedPipeRejectsRemote` passed natively and logged `SMB loopback
dial refused: Access is denied.`. That is the reject-remote refusal, not a busy pipe.

#### Plants

`python3 scripts/plant.py scripts/plants/0044-ps.json`, 30 cases (pass 2's 23, less its L6 case, plus G10's six,
P9/G10's queue variable and L6 as mapped):

| Host | Result |
| :--- | :--- |
| This macOS machine | 28/30. L5 and L6 `no tests to run`: Windows-only tests |
| The Windows laptop, native | 30/30 under the earlier L6 judge. With L6 not counted (step 3): 29/30 |

Caught on both hosts: P11, F1, F3, F2 (two), L3 (two), P9 (frame), W3, W7 (three), A2, A9 (four), A15, A17, A19, A18,
G10 (1) to (6) and P9/G10. L5 was caught on the laptop. W7's "newest connection refused" plant now fails at
`ipc_test.go:103` (`Accept did not return`, after the 5 s bound), because the newest connection never reaches `Accept`.
Every Go plant was first compiled under GOOS windows and linux in a scratch copy, so none is caught by a build error.

#### Fuzzing (the Linux machine, `run-on-host --need linux --no-wsl`)

| Target | Fuzz time | Execs | Result |
| :--- | :--- | :--- | :--- |
| `FuzzHello` (`./internal/handshake`) | 10m0s | 23,790,032 | PASS, no crash |
| `FuzzAuth` (`./internal/handshake`) | 10m0s | 24,326,324 | PASS, no crash |
| `FuzzFrameDecode` (`./internal/frame`) | 10m0s | 60,354,573 | PASS, no crash |

Each ran in the background, one at a time in the host's queue, by the PS fuzz line with `-fuzztime 10m`.

#### Runs by host

| Command | Host | Exit |
| :--- | :--- | :--- |
| `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...` | this macOS machine | 0 |
| `run-heavy -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestPreAuthQueue\|TestPreAuthEvictOldest\|TestListenerSettingsIndependent)$' ./internal/ipc` | this macOS machine | 0 |
| `run-on-host --need linux --no-wsl -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...` | the Linux machine | 0 |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./internal/...` | the Linux machine | 0 |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestPreAuthQueue\|TestPreAuthEvictOldest\|TestListenerSettingsIndependent)$' ./internal/ipc` | the Linux machine | 0 |
| `run-on-host --need windows -- sh -c '<the Windows fleet line>; <native pipe and queue tests, -v>; python scripts/plant.py scripts/plants/0044-ps.json'` | the Windows laptop | 0; fleet `TEST_EXIT:0`, native `NATIVE_EXIT:0` (`TestNamedPipeSquatFailsStartup` and `TestNamedPipeRejectsRemote` ran and passed) |
| `run-on-host --need windows --extra <L6 case file> -- sh -c 'python scripts/plant.py <L6 case file>'` | the Windows laptop | 1 (step 3) |

#### Pre-add

- No pre-add wrapper exists. `gofmt -l` on `fleet/internal` and `fleet/boundary_test.go` printed nothing.
- `go vet ./internal/ipc` exited 0.
- `run-heavy -- env GOOS=<os> CGO_ENABLED=0 make lint`: the first runs under darwin and linux found 2 issues in the new
  code. They were `confusing-naming` (`release` beside `Release`, revive) at `ipc.go:383` and `QF1008` (a redundant
  embedded `Conn` selector, staticcheck) at `ipc.go:359`. Both are fixed: the method is now `freeSlot`, and the
  selector is `a.SetReadDeadline`. G10 (4)'s plant anchor follows the second fix. After the fixes, darwin, linux and
  windows each print `0 issues.` for both modules, exit 0.
- `python3 scripts/fleet_boundary_check.py`: 12 cases ok, exit 0. `python3 scripts/ci_contract_check.py`: exit 0.
- No `go-sdk` import under `fleet/`.
- `make check-records` exit 0. `make markdownlint`: 135 files, 0 issues. Both ran after this entry was written.

#### Deviations (2026-12-18)

1. **L6's mapped plant is not reliably caught (stop).** Evidence is in step 3. The step failed twice, so it stopped
   under [Stop rules](#stop-rules). A third plant variant was not tried. Resolutions for the owner, recommended first:
   (a) the scratch listener treats `ERROR_NO_DATA` from `ConnectNamedPipe` as go-winio does (a client that already
   closed), then the L6 case runs alone several times on the laptop under the tightened judge. Cost: one plant edit
   and one short Windows run. (b) The scratch listener creates each instance only when the loop is ready to connect it.
   That reintroduces a race with the SMB dial instead. (c) Hold L6 open, and PS with it. Doing nothing leaves PS
   unable to exit.
2. **L6's judge tightened.** The plant file's L6 case expects the test's line `SMB loopback dial connected`, not only
   `--- FAIL`. That makes the ruling ("CAUGHT only when the SMB dial connects") mechanical. Seen to reject a wrong
   failure: the control in step 3.
3. **`TestPreAuthEvictOldest` strengthened.** Its first check counted a read timeout on the oldest client as eviction,
   so a listener that never evicted could pass that check. The check now fails on a timeout too. Seen to fail in a
   scratch copy whose listener never evicts: `ipc_test.go:112: oldest pending connection was kept: ... i/o timeout`.
4. **W7's newest-refused plant re-anchored** to the new admission code. It is caught as described under Plants.
5. **`TestNamedPipeRejectsRemote` logs its refusal error.** No assertion changed. The native run logged `Access is
   denied.`.
6. **Pass 2's L6 plant is removed from the plant file,** as the ruling says it does not count.
7. **The lint fixes came after the three-host runs.** The rename and the selector change behave identically. On this
   macOS machine afterwards, the `./internal/ipc` tests passed, the plant file gave 28/30 again (only L5 and L6
   missed, with `no tests to run`), and G10 (4)'s re-anchored plant compiled under GOOS windows and linux. The Linux,
   Windows and repeat-race runs above are on the tree before the fixes. PS's next pass reruns the three hosts on its
   final tree.

What PS's exit still needs: L6's mapped plant CAUGHT under the tightened judge (deviation 1). Then the three hosts on
the final tree (deviation 7). Then a `code-reviewer` pass over the staged diff with no blocker. Every other item on
the rulings' list is met above. No push. The owner commits the PS code only after the exit holds.

*Ruled 2026-12-18:* the owner answered deviation 1, verbatim: "Fix the plant listener (Recommended)" ("The scratch
listener retries ERROR_NO_DATA as go-winio does; run the L6 case alone several times on the laptop; then PS's final
three-machine rerun and a code review. Cost: one plant edit and a short Windows run, in a fourth PS pass."). This
authorizes PS's fourth build pass, numbered "Phase PS, pass 4". Under [Stop rules](#stop-rules) a build pass after
the second is a deviation and a record failure; the owner ruled this one. The plant is otherwise kept exactly as
mapped. Files added to PS's scope: none (`scripts/plants/0044-ps.json` is already on its list).

### Phase PS, pass 4 (2026-12-18)

Run on the owner's ruling of 2026-12-18 above ("Fix the plant listener (Recommended)"). **Not at the exit.** L6's
plant, with the ruled fix, was CAUGHT in three of five runs; the other two failed at a different line, so the row is
not met as written and the pass stopped before the three-host rerun (deviation 1). No code review has run. Nothing is
staged or committed.

#### Step 1: tree and ruling

HEAD `a5da3f2`. `git status --porcelain` listed exactly pass 3's files. The ruling is recorded above.

#### Step 2: L6 plant fix

The L6 case in `scripts/plants/0044-ps.json` changes in its scratch listener's `Accept` only. When `ConnectNamedPipe`
returns `ERROR_NO_DATA`, the instance is dropped and a fresh instance is connected, as go-winio's `listenerRoutine`
does (`pipe.go:470-477` in v0.6.2). The fresh instance is created before the old handle is closed, so the pipe name
stays held. Everything else in the plant is as pass 3 built it: every instance from `windows.CreateNamedPipe` without
`PIPE_REJECT_REMOTE_CLIENTS`, the next instance created as soon as one connects. The case compiled under GOOS windows
in a scratch copy; `gofmt -l` on its source printed nothing. The judge is unchanged: CAUGHT only on
`ipc_windows_test.go:<n>: SMB loopback dial connected`.

The L6 case alone on the Windows laptop, native, five runs in one
`run-on-host --need windows --extra <L6 case file> -- sh -c 'python scripts/plant.py <L6 case file>; ...'`:

| Run | Outcome |
| :--- | :--- |
| 1 | `FAIL`: `ipc_windows_test.go:45: Accept did not return` (5.01 s) |
| 2 | CAUGHT: `ipc_windows_test.go:56: SMB loopback dial connected` |
| 3 | CAUGHT: `ipc_windows_test.go:56: SMB loopback dial connected` |
| 4 | `FAIL`: `ipc_windows_test.go:45: Accept did not return` (5.01 s) |
| 5 | CAUGHT: `ipc_windows_test.go:56: SMB loopback dial connected` |

Unplanted, in the same job: `TestNamedPipeRejectsRemote` passed natively (0.02 s) and logged `SMB loopback dial
refused: Access is denied.`.

Cause, read from the output: the test's first local client dials and closes before it waits for `Accept`
(`ipc_windows_test.go:38-45`). The scratch listener's instance exists before `Accept` calls `ConnectNamedPipe`, so the
client can connect and close first. `ConnectNamedPipe` then returns `ERROR_NO_DATA`. Pass 3's plant returned that error
(`:47`). With the go-winio retry, the closed client is dropped and the fresh instance waits for a client that never
comes before `:45`'s 5 s bound. When `ConnectNamedPipe` is issued before the client connects, the run reaches the SMB
dial and is CAUGHT. *Finding, latent and not observed:* the same order is possible against go-winio itself. A client
that connects to the instance go-winio has just created, and closes before go-winio's connect is issued, is dropped by
the same retry, so `TestNamedPipeRejectsRemote` can stall at `:45` (and at `:66` for the second local client) on the
product listener. No unplanted run has shown it.

#### Step 3: not run

The final three-host rerun, lint on the three GOOS, the full plant file, the boundary check and the code review did
not run: they follow a met L6 row, and any resolution below changes the tree they would run on. `make check-records`
exit 0 and `make markdownlint` (135 files, 0 issues) ran after this entry was written.

#### Runs by host

| Command | Host | Exit |
| :--- | :--- | :--- |
| `run-on-host --need windows --extra <L6 case file> -- sh -c '<plant.py on the L6 case, five times>; env GOWORK=off CGO_ENABLED=0 go -C fleet test -count=1 -v -run "^TestNamedPipeRejectsRemote$" ./internal/ipc'` | the Windows laptop | 0 (remote status); runs 1 and 4 `L6_RUN_EXIT:1`, runs 2, 3 and 5 `0`; `UNPLANTED_EXIT:0` |

#### Deviations (2026-12-18)

1. **L6, with the ruled fix, is CAUGHT in three of five runs (stop).** Evidence is in step 2. The row needs every run
   CAUGHT on the test's own line. Resolutions for the owner, recommended first:
   (a) In `TestNamedPipeRejectsRemote`, close each local client only after its `Accept` has returned (the pairs at
   `:38-45` and `:59-66`). No assertion changes. This also removes the latent go-winio stall in step 2. The plant
   stays as built in this pass. Cost: one test edit inside PS's files (`fleet/internal/ipc/ipc_windows_test.go`), the
   L6 case five times and the unplanted test on the laptop, then the three-host rerun and the code review.
   (b) The scratch listener returns a connection the client has already closed (its reads give end-of-file) on
   `ERROR_NO_DATA`, instead of retrying. This departs from the ruling's "as go-winio does". Cost: one plant edit and
   the same runs; the latent stall stays in the product test.
   (c) Hold L6 open, and PS with it.
   Doing nothing leaves PS unable to exit.

*Ruled 2026-12-18:* the owner answered deviation 1, verbatim: "Close clients after Accept returns (Recommended)" ("In
TestNamedPipeRejectsRemote, close each local client only after its Accept has returned (lines 38-45 and 59-66). No
assertion changes; removes the latent stall; the plant stays as built. Cost: one test edit, L6 five times plus the
unplanted test on the laptop, the three-machine rerun and a code review."). This authorizes PS's fifth build pass,
numbered "Phase PS, pass 5". Under [Stop rules](#stop-rules) a build pass after the second is a deviation and a record
failure; the owner ruled this one. The L6 plant stays as pass 4 built it. Files added to PS's scope: none
(`fleet/internal/ipc/ipc_windows_test.go` is already on its list).

### Phase PS, pass 5 (2026-12-18)

Run on the owner's ruling of 2026-12-18 above ("Close clients after Accept returns (Recommended)"). L6 was CAUGHT in
five of five runs, and the final three-host rerun, lint, the plant file, the boundary check and the record checks all
passed on the final tree. **PS's build gates are met; the exit holds once the `code-reviewer` pass over the staged diff
returns no blocker** ([Delegation](#delegation)). That review is the coordinator's and has not run. Nothing is staged
or committed.

#### Step 1: tree and ruling

HEAD `a5da3f2`. `git status --porcelain` listed exactly pass 4's files. The ruling is recorded above.

#### Step 2: the test edit

`TestNamedPipeRejectsRemote` (`fleet/internal/ipc/ipc_windows_test.go`) now closes each local client only after its
`Accept` has returned: the first client is dialled at `:38`, `waitAccept` and its error check follow at `:42-45`, and
the client is closed at `:46`; the second client is dialled at `:59`, `waitAccept` and its check follow at `:63-66`, and
it is closed at `:67`. No assertion changed, and none was added or removed. The test's failure line for L6 stays
`:56: SMB loopback dial connected`. The L6 plant is pass 4's, unchanged: its case in `scripts/plants/0044-ps.json` is
identical to the one-case file pass 4 ran. `gofmt -l` printed nothing; `GOOS=windows go vet ./internal/ipc` exit 0.

#### Step 3: L6 on the Windows laptop, native

One `run-on-host --need windows --race --extra <L6 case file>` job: the L6 case alone five times under the unchanged
judge (CAUGHT only on `ipc_windows_test.go:<n>: SMB loopback dial connected`), then the unplanted test, then the edited
test repeated.

| Run | Outcome |
| :--- | :--- |
| 1 | CAUGHT: `ipc_windows_test.go:56: SMB loopback dial connected` |
| 2 | CAUGHT: `ipc_windows_test.go:56: SMB loopback dial connected` |
| 3 | CAUGHT: `ipc_windows_test.go:56: SMB loopback dial connected` |
| 4 | CAUGHT: `ipc_windows_test.go:56: SMB loopback dial connected` |
| 5 | CAUGHT: `ipc_windows_test.go:56: SMB loopback dial connected` |
| Unplanted, `-v` | PASS (0.02 s), logged `SMB loopback dial refused: Access is denied.` |
| Unplanted, `-race -count=50`, `GOMAXPROCS=2` | ok, exit 0 |
| Unplanted, `-count=50`, `GOMAXPROCS=2` | ok, exit 0 |

`TestNamedPipeRejectsRemote` is Windows-only, so its repeat-race ran on the laptop only; it does not build on Linux or
macOS. The Linux and macOS repeat-race lines below are PS step 5's G10 tests, rerun on the final tree.

#### Plants

`python3 scripts/plant.py scripts/plants/0044-ps.json`, 30 cases:

| Host | Result |
| :--- | :--- |
| This macOS machine | 28/30. L5 and L6 `no tests to run`: Windows-only tests |
| The Windows laptop, native | 30/30. L5 `--- FAIL: TestNamedPipeSquatFailsStartup`; L6 `ipc_windows_test.go:56: SMB loopback dial connected` |

#### Runs by host

| Command | Host | Exit |
| :--- | :--- | :--- |
| `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...` | this macOS machine | 0 |
| `run-heavy -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestPreAuthQueue\|TestPreAuthEvictOldest\|TestListenerSettingsIndependent)$' ./internal/ipc` | this macOS machine | 0 |
| `run-heavy -- env GOOS=<os> CGO_ENABLED=0 make lint`, GOOS darwin, linux and windows | this macOS machine | 0 each; `0 issues.` for both modules |
| `run-heavy -- python3 scripts/plant.py scripts/plants/0044-ps.json` | this macOS machine | 1, 28/30 (L5, L6 Windows-only) |
| `run-on-host --need linux --no-wsl -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...` | the Linux machine | 0 |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./internal/...` | the Linux machine | 0 |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestPreAuthQueue\|TestPreAuthEvictOldest\|TestListenerSettingsIndependent)$' ./internal/ipc` | the Linux machine | 0 |
| `run-on-host --need windows --race --extra <L6 case file> -- sh -c '<plant.py on the L6 case, five times>; <the unplanted test, -v>; <the same, -race -count=50>; <the same, -count=50>'` | the Windows laptop | 0; five `L6_RUN_EXIT:0`, `UNPLANTED_EXIT:0`, `RACE50_EXIT:0`, `PLAIN50_EXIT:0` |
| `run-on-host --need windows -- sh -c '<the Windows fleet line>; <native pipe and queue tests, -v>; python scripts/plant.py scripts/plants/0044-ps.json'` | the Windows laptop | 0; `TEST_EXIT:0`, `NATIVE_EXIT:0`, `PLANT_EXIT:0` (30/30) |

#### Pre-add

- No pre-add wrapper exists. `gofmt -l fleet/internal fleet/boundary_test.go` printed nothing.
- Lint: the three GOOS rows above.
- `python3 scripts/fleet_boundary_check.py`: 12 cases ok, exit 0. `python3 scripts/ci_contract_check.py`: exit 0.
- `make check-records` exit 0 and `make markdownlint` exit 0 (0 issues), both run after this entry was written.

#### What PS's exit needs

Every PS row, plant and gate is met on the final tree above. One item remains: the `code-reviewer` pass over the staged
diff with no blocker ([Delegation](#delegation)). The owner then commits the PS code (ruling "Records first, PS code
when PS passes (Recommended)"). No push.

*Ruled 2026-12-19:* the coordinator's `code-reviewer` pass over PS's uncommitted tree at `a5da3f2` returned FIX
REQUIRED: one critical finding (C1, the handshake dummy key is the public constant `0xff` x 32, against MADR section 9's
"a per-broker dummy key of 32 random bytes that is drawn at start and never disclosed"), seven important findings (I1
to I7: four W7 legs and the 10 s handshake timer, A17's source scan, W3's allocation, G10 subtests (1) and (2), L6's
refusal, the shared listener codec, L3's allowlist) and four minor ones (m1 to m4). The owner answered, verbatim:
"Pass 6: fix C1 and I1–I7 (Recommended)" ("Draw the dummy key from crypto/rand once per broker; fix the Codec race;
tighten the five tests and the boundary allowlist so each fails its mutant; L6 requires ERROR_ACCESS_DENIED. Then the
three-machine rerun and a delta review. Cost: a sixth PS pass (a record failure) with every run."). This authorizes
PS's sixth build pass, numbered "Phase PS, pass 6". Under [Stop rules](#stop-rules) a build pass after the second is a
deviation and a record failure; the owner ruled this one. m4 (MADR G10's stale `ipc.go` line citation) is fixed in the
MADR in that pass. m1 to m3 are follow-ups and are not built: m1, `TestPreAuthEvictOldest`'s "newest kept" check passes
on a 50 ms read timeout; m2, `TestTempFallbackRecordsEndpoint` leaves one `hfsc-*` directory in the temp directory per
run; m3, `listen_unix.go`'s error paths after `os.MkdirTemp` leave the temp directory behind (S14 janitor territory).
Files added to PS's scope: none.

### Phase PS, pass 6 (2026-12-19)

Run on the owner's ruling of 2026-12-19 above ("Pass 6: fix C1 and I1–I7 (Recommended)"). **Not at the exit; stopped.**
C1 and I1 to I7 are fixed, and every review mutant that survived on the reviewed tree fails its test on the fixed one.
The three-machine rerun then found that the tightened L6 test fails 6 of 50 runs under `-race -count=50` on the Windows
laptop (deviation 1). The pass stopped there, under [Stop rules](#stop-rules). Nothing is staged or committed.

#### Step 1: tree and ruling

HEAD `a5da3f2`. `git status --porcelain` listed exactly the brief's files: PS code, the 0044 PLAN, and the 0046 and 0047
records and `docs/README.md` from another stream's record pass (not touched here apart from the 0044 row). The
reviewer's scratch copy of `fleet/` was identical to the live tree (`diff -r`, exit 0). It served as the "before" tree
for every mutant. The ruling is recorded above.

#### Step 2: the fixes

- **C1, the dummy key** (`fleet/internal/handshake`). `DummyKey()` (the constant `0xff` x 32) is removed. A `Protocol`
  carries an unexported `dummyMAC`, an HMAC closure over 32 bytes from `crypto/rand`. It is drawn by
  `Protocol.WithDummyKey()` (`types.go:80`), which `HFSCProtocol()` calls, so a broker draws it once at start and
  shares the value across connections. There is no package global. The key exists only inside the closure, so no
  accessor exists and `fmt` cannot print it. A pointer field was tried first, and the new test caught `%s` printing
  the bytes through fmt's bad-verb path. A `Protocol` without a key closes every hello. The `Machine` now holds a keyed
  MAC function in place of raw key bytes. New test `TestDummyKeyOracle`:
  - the unknown grant's serverProof does not verify under `0xff` x 32 or under zero bytes, and does verify under this
    broker's key on two connections;
  - two brokers' keys differ;
  - `%v`, `%+v`, `%#v`, `%s`, `%x` and `%q` of the `Protocol` print no 32-byte run;
  - a keyless `Protocol` answers no hello.
- **I1, W7's legs.** Each W7 deviation now closes with `ErrClosed` wrapped in its own cause (`machine.go:20-26`). A
  failed auth stays plain `ErrClosed` for every grant state (A3). The callers' close behaviour is unchanged.
  `TestPreAuthStateMachine` sends a notification, another method, a batch of one valid hello and a valid hello padded
  to 4,097 bytes. Each carries a valid hello params object and must be closed by its own cause. The batch leg needed
  the cause: with the batch check removed, `parseEnvelope`'s object check still closes the batch, so closing alone
  could not tell the two checks apart. W7's 10 s timer: a valid auth at hello + 9 s authenticates, and the same auth
  at hello + 11 s closes with the timer cause. The times are the test's own; no wall clock decides either outcome.
- **I2, A17.** `TestProofCompareConstantTime` parses the package's non-test files with `go/ast`, so comments neither
  satisfy nor trip it. It requires `Verify` to return the result of an `hmac.Equal` call and to compare nothing with
  `==` or `!=` except against nil. It refuses calls to `bytes.Equal`, `bytes.Compare`, `strings.EqualFold`,
  `strings.Compare`, `slices.Equal`, `slices.Compare` and `reflect.DeepEqual`. It also refuses any `==` or `!=`
  anywhere whose operand names a proof, its hex or a MAC (length and nil checks excepted).
- **I3, W3.** `TestFrameCeilingBeforeAlloc` keeps its read-count check and adds an allocation check. 64 reads of a
  1 MiB prefix against HFSC's 4 KiB ceiling must allocate less than 1 MiB in all (`runtime.MemStats.TotalAlloc`).
- **I4, G10.** Subtest (1) dials a fifth connection: q3 must close, with a queue-full event, and q4 and q5 stay open.
  Subtest (2) dials q3 after q2's queue wait and frees the slot: Accept must return q3, never q2. Lint's `gocognit`
  then flagged `TestPreAuthQueue` (54 > 50). Its five subtest bodies moved verbatim into named functions, with the same
  subtest names.
- **I5, L6.** `TestNamedPipeRejectsRemote` requires `ERROR_ACCESS_DENIED`. A dial that does not finish (`errSMBTimeout`,
  the 2 s hang guard) fails, naming the precondition. So does `ERROR_BAD_NETPATH` or `ERROR_BAD_NET_NAME`, and any other
  error fails, naming the want. L6's failure line is `ipc_windows_test.go:61: SMB loopback dial connected`.
- **I6, the codec.** `Listener.Codec()` is replaced by `Listener.NewCodec()` (`ipc.go:182`), which returns a fresh codec
  with the listener's ceilings for each connection. The listener's own codec is a template that is never handed out.
  `fleet/internal/frame` is unchanged. New test `TestCodecPerConnection`: eight goroutines, each with its own codec,
  half of them authenticated. Then one authenticated codec does not raise another's ceiling, and a new codec starts
  pre-auth.
- **I7, L3.** `TestImportBoundaries` applies MADR section 2 per package. A fleet import is allowed only when the
  imported package is itself in L3's scope. `golang.org/x/sys` is allowed for `hfsc` and `internal/ipc`, and go-winio
  for `internal/ipc` only. A second pass parses every `.go` file in the scoped directories, for every GOOS and test
  files included, and allows go-winio only in a file that `go/build` matches for windows alone. P1 extends the
  allowlist with its own direct dependencies (`x/text`, `x/sync` for `hfsc`), as the map's L3 row says.
- **m4.** MADR G10's citation now reads `fleet/internal/ipc/ipc.go:154-156`.

#### Step 3: mutants, before and after

`scripts/plant.py` ran over scratch copies only: the reviewer's copy before, the live tree after. A mutant "survives"
when its test passes.

| Finding | Mutant | Before | After |
| :--- | :--- | :--- | :--- |
| C1 | the reviewer's `TestDummyKeyOracle` on the constant key | FAIL (ORACLE) | n/a |
| C1 | constant `0xff` key planted back; an all-zero key | n/a | caught, both |
| I1 | notification check off; other-method check off; length check off; batch check off; 10 s timer `return false` | survive, all five | caught, all five |
| I2 | `Verify` compares hex strings; `onAuth` compares proof hex with `!=` | survive, both | caught, both |
| I3 | body allocated before the ceiling check | survives | caught |
| I4 | queue full closes but keeps the oldest; queue wait closes but keeps the connection | survive, both | caught, both (the second fails at the 5 s hang guard, because the dead connection's slot error ends the rig's consumer) |
| I5 (Windows laptop) | SMB dial never finishes; `ERROR_BAD_NETPATH`; `ERROR_FILE_NOT_FOUND` | survive, all three | caught, all three |
| I6 | base tree's shared codec, plain; and `-race` | FAIL (aliasing); `WARNING: DATA RACE` | n/a |
| I6 | `NewCodec` returns the shared template | n/a | caught |
| I7 | frame imports `fleet/stdio`; go-winio in `handshake/types.go`; go-winio in `ipc.go`; `x/sys/unix` in handshake | survive, all four | caught, all four |

Before: 14 of the review's mutants survived (`2/16` caught, the two being the C1 and I6 demonstrations). The three
Windows mutants survived (`0/3`). After: `17/17` on this macOS machine and `3/3` on the Windows laptop. The after-tree
`-race` run of the I6 mutant was queued and had not run when the pass stopped.

#### Step 4: plants

The plant file is unchanged: every anchor still occurs exactly once on the fixed tree. On the Windows laptop, natively,
it caught 30/30, with L6 on `ipc_windows_test.go:61: SMB loopback dial connected`. The macOS plant run was queued and
had not run when the pass stopped. The fuzz targets changed in `FuzzHello` and `FuzzAuth`, because `machine.go`
changed and both fuzzers now build one `Protocol` per fuzz run. Both are in the Linux job list below. `fleet/internal/frame/frame.go`
is unchanged, so `FuzzFrameDecode` needs no rerun.

#### Runs by host

| Command | Host | Exit |
| :--- | :--- | :--- |
| `go -C fleet test -count=1 . ./internal/...`, `go vet` under darwin, linux (`CGO_ENABLED=0`) and windows | this macOS machine | 0 |
| `golangci-lint run -c ../.golangci.yml ./internal/... .` in `fleet/`, GOOS darwin, linux and windows | this macOS machine | 0 each, `0 issues.` |
| `run-heavy -- env GOOS=darwin CGO_ENABLED=0 make lint` (before the two fixes below) | this macOS machine | 2: `errorlint` at `ipc_test.go:200`, `gocognit` on `TestPreAuthQueue`; both fixed, then the row above |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | 0, 12 cases ok |
| `gofmt -l fleet/internal fleet/boundary_test.go` | this macOS machine | 0, empty |
| `run-heavy -- python3 scripts/plant.py <before and after mutant files>` | this macOS machine | as step 3 |
| `run-on-host --need windows --extra <I5 mutants> -- sh -c '<plant.py>; <unplanted -v>'`, on the reviewer's copy and on the live tree | the Windows laptop | before `0/3`, after `3/3`; unplanted PASS both, `Access is denied.` |
| `run-on-host --need windows --race -- sh -c '<fleet line>; <native pipe, queue and codec tests, -v>; <plant file>; <L6 test -race -count=50 GOMAXPROCS=2>; <same, -count=50>'` | the Windows laptop | 0; `TEST_EXIT:0`, `NATIVE_EXIT:0`, `PLANT_EXIT:0` (30/30), **`RACE50_EXIT:1`**, `PLAIN50_EXIT:0` |

Not run in this pass, because it stopped (the job files are ready): the macOS fleet line, repeat-race, `make lint` x3
and plant file, and the Linux fleet line, race line, repeat-race, `FuzzHello` and `FuzzAuth`. The Linux job list was
running when the pass stopped.

#### Deviations (2026-12-19)

1. **The tightened L6 test fails under the repeat race (stop).** In `-race -count=50`, `GOMAXPROCS=2`, on the Windows
   laptop, 6 of 50 runs failed at `ipc_windows_test.go:67`: `SMB loopback dial failed with All pipe instances are
   busy., want ERROR_ACCESS_DENIED`. The plain `-count=50` passed, and so did the single native run (`Access is denied.`).
   This was there before, and passes 2 to 5 hid it. After the first local connection, go-winio creates the next pipe
   instance only when the listener's accept loop calls `Accept` again. An SMB dial that arrives first finds no
   listening instance and gets `ERROR_PIPE_BUSY`. The old test counted any error as the refusal, so these runs passed
   without proving L6. The new test correctly refuses them. Resolutions, recommended first:
   (a) Before the SMB dial, the test waits until a pipe instance is listening: `WaitNamedPipeW` (kernel32, through a
   `windows.NewLazySystemDLL` proc in the test file; `golang.org/x/sys/windows` v0.50.0 has no wrapper) on the local
   pipe name, under the existing hang-guard pattern. Then it makes one SMB dial that must return
   `ERROR_ACCESS_DENIED`. This waits on an observable state; it adds no retry and loosens no assertion. Cost: one
   Windows-only test edit, then L6 five times, the unplanted test x50 (race and plain) and the plant file on the
   laptop. The macOS and Linux runs are not affected, because the file builds only for Windows.
   (b) On `ERROR_PIPE_BUSY`, the test waits on the SMB path and dials once more, as a Win32 client does. This is a
   retry inside the test.
   (c) Hold L6 open, and PS with it.
   Doing nothing leaves PS unable to exit: L6's test is not repeatable under the race detector.

PS's exit still needs: deviation 1 resolved and its Windows runs; the macOS and Linux rows not run above;
`FuzzHello` and `FuzzAuth` for 10 minutes each on the Linux machine (targets changed); and the coordinator's delta
review. No push. The owner commits the PS code only after the exit holds.

*Ruled 2026-12-19:* the owner answered deviation 1, verbatim: "WaitNamedPipeW, then one dial (Recommended)" ("The test
waits for a free instance and then makes a single SMB dial. Test file only; no production change. Cost: a seventh PS
pass, Windows ×50 plus the Mac plants. The Linux results stand."). This authorizes PS's seventh build pass, numbered
"Phase PS, pass 7". Under [Stop rules](#stop-rules) a build pass after the second is a deviation and a record failure;
the owner ruled this one. The change is `TestNamedPipeRejectsRemote` alone: before its SMB dial it waits, under a
bounded timeout, for a listening instance of the local pipe name through `WaitNamedPipeW`, then makes one SMB dial that
must return `ERROR_ACCESS_DENIED`. No retry is added and no assertion is loosened. Production code is unchanged. The
pass 6 Linux runs, which finished after that pass stopped, stand and are not rerun. MADR row L6's test cell names only
the test, not its mechanics, so the MADR is unchanged. Files added to PS's scope: none
(`fleet/internal/ipc/ipc_windows_test.go` is already on its list).

### Phase PS, pass 7 (2026-12-19)

Run on the owner's ruling of 2026-12-19 above ("WaitNamedPipeW, then one dial (Recommended)"). **Not at the exit;
stopped.** L6 now passes `-race -count=50` on the Windows laptop, and every plant is caught. One run of the `ipc`
package under `-race` on the laptop then hung for 10 minutes in `TestNamedPipeRejectsRemote`'s cleanup, inside
go-winio's listener `Close` (deviation 1). Nothing is staged or committed.

#### Step 1: tree and ruling

HEAD `a5da3f2`. `git status --porcelain` listed pass 6's files and nothing else. The ruling is recorded above.

#### Step 2: the test edit

`TestNamedPipeRejectsRemote` calls `waitPipeInstance(ln.Addr(), pipeInstanceWait)` after it starts the second
`Accept` and before its SMB dial (`ipc_windows_test.go:55-62`). `waitPipeInstance` calls kernel32's `WaitNamedPipeW`
through `windows.NewLazySystemDLL("kernel32.dll").NewProc("WaitNamedPipeW")`, the pattern
`cmd/mcp-server-magictools/service_console_windows.go:14-16` already uses. `golang.org/x/sys/windows` v0.50.0 exports
no `WaitNamedPipe` (a search of its `windows/` sources found none). The wait is bounded at 5 s
(`pipeInstanceWait`). A failed wait fails the test as a precondition, never as a pass. go-winio's first pipe handle
stays open in a disconnected state (`pipe.go:380-386`), so the pipe name exists throughout and the wait returns only
when the next `Accept` has created a listening instance. The SMB dial that follows is made once and must return
`ERROR_ACCESS_DENIED`. No retry was added, and no assertion changed. Production code is unchanged. L6's failure line
is now `ipc_windows_test.go:70: SMB loopback dial connected`.

#### Step 3: plants

| Plant (scratch copies, the Windows laptop) | Outcome |
| :--- | :--- |
| The plant file's L6 case: listener without `FILE_PIPE_REJECT_REMOTE_CLIENTS` | CAUGHT: `ipc_windows_test.go:70: SMB loopback dial connected` (the wait returned; the dial connected) |
| The dial made on the local path after the wait | CAUGHT: `ipc_windows_test.go:70: SMB loopback dial connected`, so the wait alone does not pass the test |
| The wait made on a pipe name with no instance | CAUGHT: `ipc_windows_test.go:61: precondition: no listening pipe instance within 5s, so an SMB dial would prove nothing: The system cannot find the file specified.` |
| `scripts/plants/0044-ps.json`, all cases | 30/30 |

This macOS machine: the plant file gave 28/30. L5 and L6 printed `no tests to run`: they are Windows-only tests.

#### Runs by host

| Command | Host | Exit |
| :--- | :--- | :--- |
| `run-on-host --need windows --race --extra <pass 7 plants> -- sh -c '<pass 7 plants>; <L6 -v>; <L6 -race -count=50 GOMAXPROCS=2>; <L6 -count=50 GOMAXPROCS=2>; <go test -race -count=1 -v ./internal/ipc>; <plant file>'` | the Windows laptop | 0; `P7PLANTS_EXIT:0` (2/2), `UNPLANTED_EXIT:0` (`Access is denied.`), `RACE50_EXIT:0`, `PLAIN50_EXIT:0`, **`IPCRACE_EXIT:1`** (10 min timeout, deviation 1), `PLANT_EXIT:0` (30/30) |
| `run-on-host --need windows --race --extra <pass 6 test file> -- sh -c '<go test -race -count=1 -timeout 120s -v ./internal/ipc>, three times; <pass 6 test file copied into the laptop's scratch copy>; <the same, three times>'` | the Windows laptop | 0; pass 7 file 3/3 `ok`, pass 6 file 3/3 `ok` |
| `run-heavy -- python3 scripts/plant.py scripts/plants/0044-ps.json` | this macOS machine | 1, 28/30 (L5, L6 Windows-only) |
| `run-heavy -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./internal/...` | this macOS machine | 0 |
| `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...` | this macOS machine | 0 |
| `run-heavy -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run <ipc G10, P9, codec tests> ./internal/ipc`, and the same for `<W7, C1 tests> ./internal/handshake` | this macOS machine | 0, 0 |
| `run-heavy -- env GOOS=<os> CGO_ENABLED=0 make lint`, GOOS darwin, linux and windows | this macOS machine | 0 each; `0 issues.` for both modules |
| `python3 scripts/fleet_boundary_check.py`; `gofmt -l fleet/internal fleet/boundary_test.go`; `GOOS=windows go vet ./internal/ipc` | this macOS machine | 0 (12 cases ok); 0, empty; 0 |

The Linux machine was not rerun, by the ruling. Pass 6's Linux job list finished after that pass stopped, all exit 0:
the fleet line, the race line over `./internal/...`, the `ipc` and `handshake` repeat-race x50 with `GOMAXPROCS=2`,
`FuzzHello` (10 min, 29,274,758 executions) and `FuzzAuth` (10 min, 27,166,261 executions). The test file changed here
builds only for Windows.

#### Deviations (2026-12-19)

1. **`go test -race ./internal/ipc` hung once on the Windows laptop (stop).** The test body of
   `TestNamedPipeRejectsRemote` finished (`SMB loopback dial refused: Access is denied.`). Its cleanup then waited 10
   minutes in `ipc.(*Listener).Close` (`ipc.go:222`) on go-winio's `(*win32PipeListener).Close` (`pipe.go:578`,
   waiting for `doneCh`), while go-winio's `listenerRoutine` sat idle in its select (`pipe.go:462`) and the `ipc`
   accept loop had returned. That dump is consistent with go-winio v0.6.2 losing the close signal: `Close`'s send
   on `closeCh` was taken by `makeConnectedServerPipe` (`pipe.go:447`), whose error was neither `nil` nor
   `ErrFileClosed`, so `listenerRoutine` did not mark itself closed (`pipe.go:452-453,479`). This is inferred from the
   goroutine dump and the source; which error came back was not observed. Six later package runs under `-race` on
   the laptop passed (three with this pass's test file, three with pass 6's), so the run gives no evidence on whether
   the wait is involved. `-race` on the `ipc` package had not run on Windows before this pass. If the inference holds,
   a production `Listener.Close` on Windows can hang. Options go to the owner.

*Diagnosed 2026-12-19 (read-only; the tree was not touched):* the inference holds. With a logging copy of go-winio
v0.6.2 on the Windows laptop (`-race -count=50`, `GOMAXPROCS=2`, `./internal/ipc`), the hang came in run 10, in
`TestPeerUIDMismatchRefused`'s cleanup. Of 91 closes that met the close branch, 90 got `ErrFileClosed` and one got a
raw `syscall.Errno` 995 (`ERROR_OPERATION_ABORTED`), returned synchronously by `ConnectNamedPipe` and not mapped to
closed (`pipe.go:447-453`). Upstream fixed it in 7e8af9b ("Resolves race in makeConnectedServerPipe / Close (#388)"),
first tagged v0.6.3 and kept in v0.6.4. The root module pins go-winio v0.6.2 too, and its `internal/ipc/ipc_windows.go`
calls `winio.ListenPipe`.

*Ruled 2026-12-19:* the owner answered deviation 1, verbatim: "fleet to v0.6.4 now; root separately (Recommended)".
The owner then superseded it in their own message, verbatim: "actually do both, tag v0.6.4 in both the root and
/fleet". Both modules move to go-winio v0.6.4 under this PLAN. This authorizes PS's eighth build pass, numbered
"Phase PS, pass 8". Under [Stop rules](#stop-rules) a build pass after the second is a deviation and a record failure;
the owner ruled this one.

### Phase PS, pass 8, first attempt (2026-12-19): stopped at step 2

The first attempt worked in a scratch copy and stopped, by its brief's rule that no other module may move. In
`fleet/`, `go get github.com/Microsoft/go-winio@v0.6.4` also raised `golang.org/x/sync` from `v0.20.0` to `v0.23.0`
(`// indirect`), because go-winio v0.6.4's own `go.mod` requires `x/sync v0.23.0` (v0.6.3's does too), and
`x/sync/errgroup` is compiled into fleet. The root moved go-winio alone. The attempt also found that the root serves
go-winio's listener directly (`internal/ipc/ipc_windows.go:22-39`, served at `cmd/mcp-server-magictools/main.go:746`),
so the root is exposed too, and that a root test through `ListenPrimary` would bind the live pipe name, which K3
forbids. The tree was not touched: no record, `go.mod`, `go.sum` or test changed.

*Ruled 2026-12-19:* fleet's `x/sync`, verbatim: "Match root at v0.25.0". The root's coverage, verbatim: "Root test on a
test pipe name". That option read: "Add a root test that builds the listener on a test-only pipe name through a small
seam in ListenPrimary. Cost: a production seam added under 0044, ahead of 0049."

#### Deviation entry: PS pass 8's scope (2026-12-19)

- **Found.** go-winio v0.6.2's listener `Close` can hang with an `Accept` in flight, in fleet and in the root. go-winio
  v0.6.4 raises fleet's `x/sync`. A root test needs a pipe name other than the live one.
- **Decided.** MADR rows G11 (fleet), G12 (root, through the seam) and G13 (`x/sync`), in the MADR's record pass 8
  amendment of 2026-12-19, with the three rulings quoted there and above. Both version moves raise requirements the
  modules already have; neither adds a module.
- **Scope widened to:** the root `go.mod` and `go.sum` (go-winio `v0.6.2` to `v0.6.4` only);
  `internal/ipc/ipc_windows.go` (the unexported seam `listenPrimaryOn(name)`, which `ListenPrimary` calls with
  `PipePath()`; the name and the security descriptor unchanged); `internal/ipc/ipc_windows_test.go` (new, the root
  `TestCloseWithAcceptInFlight`); and a dated pointer in
  [0049-MADR-make-the-windows-ipc-pipe-name-overridable.md](0049-MADR-make-the-windows-ipc-pipe-name-overridable.md)
  and [0049-PLAN-make-the-windows-ipc-pipe-name-overridable.md](0049-PLAN-make-the-windows-ipc-pipe-name-overridable.md).
  Already in PS's scope: `fleet/go.mod` and `fleet/go.sum` (go-winio `v0.6.4`; `x/sync` `v0.25.0`, still indirect)
  and `fleet/internal/ipc/ipc_windows_test.go` (the fleet `TestCloseWithAcceptInFlight`).
- **Pass 8's runs.** The Windows laptop, through `run-on-host --need windows --race`, one job at a time: the new fleet
  test `-race -count=3`; `GOMAXPROCS=2 go test -race -count=100 -timeout 60m ./internal/ipc` in fleet; L6
  `-race -count=50`; the plant file; the root `internal/ipc` `-race -count=50`; the root suite `go test ./...` (the
  repository has no `make ci-windows`). This macOS machine, through `run-heavy`: the fleet line and `-race` over
  `./internal/...`; the root build and test line; `make lint` under darwin, linux and windows; `gofmt`, the boundary
  check, `check-records` and markdownlint. The Linux machine (`run-on-host --need linux --no-wsl --race`): the fleet
  line and `-race` over `./internal/...`, because `x/sync` is compiled there. Pass 6's fuzz results stand.
- **Plants.** On the Windows laptop, in scratch copies: fleet pinned back to go-winio v0.6.2 must FAIL the fleet test
  with a hang; the root pinned back must FAIL the root test with a hang; the seam binding `PipePath()` must FAIL the
  root test's address check. On this macOS machine: the root back at v0.6.2 under fleet's v0.6.4 must FAIL
  `TestRequirementsNotAboveRoot`, and fleet's `x/sync` back at `v0.20.0` must make `go mod tidy` change `fleet/go.mod`.

### Phase PS, pass 8 (2026-12-19)

Run on the rulings above. **Not at the exit; stopped** on one plant-file anchor outside this pass's file list
(deviation 1) and on G13's test gap (deviation 2). Everything else passed. Nothing is staged or committed.

#### Step 1: records

The MADR's record pass 8 amendment (rows G11 to G13, section 2's dated note, the frontmatter) and this PLAN's Goal,
Scope, F2 rule, map rows G11 to G13, coverage, Phase PS rows and files, and the entries above were written before any
code. The 0049 MADR (More Information) and PLAN (after its Scope table) carry the dated pointer to the seam.

#### Step 2: module moves

| Command (`GOWORK=off`) | Where | Exit | Result |
| :--- | :--- | :--- | :--- |
| `go get github.com/Microsoft/go-winio@v0.6.4 golang.org/x/sync@v0.25.0`, `go mod tidy`, `go mod verify` | `fleet/` | 0, 0, 0 | `fleet/go.mod`: go-winio `v0.6.2` to `v0.6.4`; `x/sync` `v0.20.0 // indirect` to `v0.25.0 // indirect`; nothing else. `fleet/go.sum`: go-winio, `x/sync`, and `x/tools` `v0.42.0` to `v0.50.0` (go.sum lines only; `x/tools` is not in `fleet/go.mod`) |
| `go get github.com/Microsoft/go-winio@v0.6.4`, `go mod tidy`, `go mod verify` | root | 0, 0, 0 | `go.mod`: go-winio only. `go.sum`: the two go-winio lines only |
| `go mod tidy -diff` | `fleet/`, root | 0, 0 | empty: both modules tidy |
| `go test -run '^(TestRequirementsNotAboveRoot\|TestImportBoundaries)$' .` | `fleet/` | 0 | both pass |

#### Step 3: the seam and the tests

- `internal/ipc/ipc_windows.go`: `ListenPrimary` is now `return listenPrimaryOn(PipePath())`; the unexported
  `listenPrimaryOn(name)` holds the old body with `winio.ListenPipe(name, config)` in place of
  `winio.ListenPipe(PipePath(), config)`. The diff touches nothing else: the `user.Current` call, the SDDL
  `fmt.Sprintf("D:(A;;GA;;;%s)", u.Uid)` and the `PipeConfig` are unchanged context lines, and the name passed is
  `PipePath()`, as before. One ordering change: `PipePath()` is now evaluated before `listenPrimaryOn`'s own
  `user.Current`; when that fails, `ListenPrimary` still returns the same error and binds nothing.
- `fleet/internal/ipc/ipc_windows_test.go` and the new `internal/ipc/ipc_windows_test.go`: `TestCloseWithAcceptInFlight`,
  each `Close` and the pending `Accept`'s return bounded at 10 s as a hang detector. The root test binds
  `\\.\pipe\magictools-closetest-<pid>-<random>-<cycle>` and checks the listener's address equals it first.
- **First design, plants not caught.** The first test (500 cycles of: a connection dialled, accepted and closed, a
  second `Accept`, then `Close`) passed on v0.6.2 in both modules: `P8-fleet` and `P8-root` were not caught (1/3, the
  seam plant caught). A scratch experiment on the Windows laptop at v0.6.2, under `-race` and `GOMAXPROCS=2`, counted
  hangs per design over 2,000 cycles (3 s bound, experiment only): that design 0; Close right after the first `Accept`
  with a swept delay 4; **no connection, an `Accept` started, a swept delay of `(cycle mod 100) × 40` cheap steps,
  then `Close`: 9 in fleet, 4 in the root**; the root with a connection first 3. The tests now use the last design:
  2,000 cycles in fleet and 4,000 in the root. The MADR's G11 and G12 test cells and this map carry the change, the
  old text struck.

#### Step 4: plants

| Plant (scratch copies) | Host | Outcome |
| :--- | :--- | :--- |
| `P8-seam`: `listenPrimaryOn` binds `PipePath()` | the Windows laptop | CAUGHT: `ipc_windows_test.go:45: cycle 0: the listener is bound to "\\.\pipe\magictools_<host>\<user>", want the test pipe "\\.\pipe\magictools-closetest-…-0"` (no MagicTools process was running on the laptop: `tasklist` listed none) |
| `P8-fleet`: fleet's go-winio `v0.6.2` (`-race`, `GOMAXPROCS=2`) | the Windows laptop | CAUGHT: `ipc_windows_test.go:203: cycle 1116: listener Close did not return within 10s with an Accept in flight (hang)` |
| `P8-root`: the root's go-winio `v0.6.2` (`-race`, `GOMAXPROCS=2`) | the Windows laptop | CAUGHT: `ipc_windows_test.go:45: cycle 339: listener Close did not return within 10s with an Accept in flight (hang)` |
| `P8-req`: the root's go-winio `v0.6.2` under fleet's `v0.6.4` | this macOS machine | CAUGHT: `boundary_test.go:144: github.com/Microsoft/go-winio v0.6.4 is above the root's v0.6.2` |
| `P8-xsync`: fleet's `x/sync` `v0.20.0` | this macOS machine | CAUGHT: `go mod tidy -diff` exits 1 with a `+` line for `golang.org/x/sync v0.23.0 // indirect` |
| `scripts/plants/0044-ps.json` | the Windows laptop | **29/30**: `FAIL F1 a frame file imports the host module: anchor occurs 0 times in fleet/go.mod, want 1` (deviation 1) |

The line numbers in the hang lines are the `closeCycle` call sites, because `closeCycle` is a test helper. The live
pipe name in the seam plant's line contains a backslash, because `PipePath` uses `user.Current().Username`, which is
`<host>\<user>` on Windows; that is existing behaviour, outside PS, and 0049 re-grounds `PipePath`.

#### Step 5: runs by host

| Command | Host | Exit |
| :--- | :--- | :--- |
| `run-on-host --need windows --race -- sh -c '<fleet new test -race -count=3 -v>; <root new test -race -count=3 -v>; <pass 8 plants>'` | the Windows laptop | 0; `FLEETNEW_EXIT:0` (3 x PASS, 0.8 s each), `ROOTNEW_EXIT:0` (3 x PASS, 1.7 s each), `P8PLANTS_EXIT:0` (3/3) |
| `run-on-host --need windows --race -- sh -c '<GOMAXPROCS=2 go -C fleet test -race -count=100 -timeout 60m ./internal/ipc>; <L6 -race -count=50 GOMAXPROCS=2>; <plant file>; <GOMAXPROCS=2 go test -race -count=50 -timeout 60m ./internal/ipc>; <go test -count=1 ./...>'` | the Windows laptop | 0; `IPC100_EXIT:0` (112 s, no hang), `L6RACE50_EXIT:0`, `PLANT_EXIT:1` (29/30, deviation 1), `ROOTIPC50_EXIT:0` (85 s), `ROOTSUITE_EXIT:0` (the repository has no `make ci-windows`; `go test ./...` as CI's `go-native` job runs it) |
| `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...` | this macOS machine | 0 |
| `run-heavy -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./internal/...` | this macOS machine | 0 |
| `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly go build ./...` | this macOS machine | 0 |
| `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly TMPDIR=<scratch> go test -count=1 ./...` (`TMPDIR` set so `TestIPCListenPrimary_RejectsLiveSocket` cannot reach the live socket) | this macOS machine | first 1: `TestIPCListenDial` and `TestIPCConcurrentClients` `bind: invalid argument`, the scratch `TMPDIR` making the socket path longer than `sun_path` allows; rerun with a shorter scratch `TMPDIR`: 0 |
| `run-heavy -- env GOOS=<os> CGO_ENABLED=0 make lint`, darwin, linux, windows (windows again after the test change) | this macOS machine | 0 each; `0 issues.` for both modules |
| `run-on-host --need linux --no-wsl -- <fleet line>`; `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./internal/...` | the Linux machine | 0, 0 |
| `gofmt -l internal/ipc fleet/internal fleet/boundary_test.go`; `GOOS=windows go vet ./internal/ipc` (both modules); `python3 scripts/fleet_boundary_check.py`; `make check-records`; `make markdownlint` | this macOS machine | 0 (empty); 0; 0 (12 cases ok); 0; 0 (0 issues) |

Pass 6's fuzz results stand. The new tests build only for Windows, so the macOS and Linux repeat-race rule has nothing
to run for them.

#### Deviations (2026-12-19)

1. **Plant F1's anchor names go-winio `v0.6.2` (stop).** `scripts/plants/0044-ps.json` case `F1 a frame file imports
   the host module` anchors on `fleet/go.mod`'s `require` block, including `github.com/Microsoft/go-winio v0.6.2`, in
   its anchor and its replacement. Pass 8's ruled move makes the anchor absent, so the plant cannot be planted. The
   plant file is not on pass 8's file list. In a scratch copy with both strings at `v0.6.4`, F1 is CAUGHT exactly as in
   pass 7 (`FAIL no-host-import: go list -deps -test ./... in fleet exited 1: go mod tidy`). Resolutions, recommended
   first: (a) add `scripts/plants/0044-ps.json` to pass 8's scope and change `v0.6.2` to `v0.6.4` in F1's anchor and
   replacement, then rerun the plant file on the Windows laptop (30/30 expected); cost: one two-string edit and one
   laptop run of about 2 minutes. (b) Rewrite F1 to anchor on a line no version move touches (the `module` line, with
   the host `require` and `replace` added after it); cost: a plant redesign and the same run, but no future version
   move breaks it. (c) Hold PS. Doing nothing leaves the plant file at 29/30, so PS cannot exit.
2. **G13 has no test that holds the matched `x/sync` (stop).** `TestRequirementsNotAboveRoot` drops `// indirect`
   lines (`fleet/boundary_test.go:228-231`), so while fleet's `x/sync` is indirect no test keeps it at the root's
   `v0.25.0`. `go mod tidy -diff` catches the old `v0.20.0` pin (`P8-xsync` CAUGHT) but accepts a pin back at
   `v0.23.0`. Resolutions, recommended first: (a) make `TestRequirementsNotAboveRoot` read indirect requirements too,
   so every module both files require is at or below the root's, with a plant of fleet's `x/sync` at `v0.26.0`
   `// indirect`; cost: an edit to `fleet/boundary_test.go` (not on pass 8's list), and checking that no other indirect
   requirement is above the root's today. (b) Record G13's PS test as `go mod tidy -diff` plus the review of the
   `go.mod` diff, and let P1's direct requirement bring it under `TestRequirementsNotAboveRoot`; cost: no code, a
   window until P1 in which a lower pin passes. (c) Hold G13 open. Doing nothing leaves a decided row whose test
   does not hold its outcome.

PS's exit still needs: deviations 1 and 2 resolved, the plant file at 30/30 on the Windows laptop, and a
`code-reviewer` pass over the staged diff with no blocker. No push. The owner commits the PS code only after the exit
holds.

### Phase PS, pass 9 (2026-12-20): stopped, no edits

Pass 9 took the owner's ruling "Raise root go-sdk to v1.8.0" (2026-12-19), which made deviation 2's check pass the
go-sdk comparison. Extending the check to indirect lines would have failed on go-sdk first: fleet carries `v1.8.0 //
indirect` (`fleet/go.mod:13`) because go-mcp-lib `v0.1.0` requires it, and the root requires `v1.6.1` directly
(`go.mod:20`); every other shared indirect requirement is at or below the root's (the pass 9 scratch comparison). The
raise stopped on a behaviour change: go-sdk v1.8.0's default protocol is `2026-07-28`, and the root's client connects
to every sub-server with default options (`internal/client/lifecycle.go:330`). No edits were made. Evidence: the
pass 9 scratch directories `mt-ps9/` (`cmp.py`) and `mt-ps9b/report.md` (the go-sdk v1.8.0 behaviour findings).

### Phase PS, pass 10 (2026-12-20)

Owner rulings, verbatim:

- 2026-12-19: "Fix both small items (Recommended)". Fix F1's version strings; extend `TestRequirementsNotAboveRoot`
  to indirect requirements, with a plant at x/sync v0.26.0.
- 2026-12-19: "Raise root go-sdk to v1.8.0". Superseded by the next ruling; never applied.
- 2026-12-20: "Keep root v1.6.1, exempt go-sdk (Recommended)". The option read: "The indirect check covers every
  module except go-sdk, through a named exemption (a new 0044 row) that ends when root moves onto go-mcp-lib. x/sync
  is still held, and a plant proves the exemption names go-sdk only. Reverses your raise ruling; the live server is
  untouched."

Done, resolving deviations 1 and 2:

- Records: MADR row G14 (the exemption: condition, outcome, end at magictools 0053), G13's test cell, and this PLAN's
  map rows G13 and G14.
- `scripts/plants/0044-ps.json`: F1's two `go-winio v0.6.2` strings are `v0.6.4`; nothing else.
- `fleet/boundary_test.go`: `requires` returns direct and indirect maps; `TestRequirementsNotAboveRoot` compares
  both against the root's, except `indirectExempt` (exactly `github.com/modelcontextprotocol/go-sdk`, matched by
  `exemptIndirect` on the exact path, commented G14); new `TestIndirectExemptionIsGoSDKOnly`.

| Plant (scratch copy of the root `go.mod` and `fleet/`) | Outcome |
| :--- | :--- |
| control, unplanted | exit 0, both tests PASS |
| (a) fleet `x/sync` `v0.26.0 // indirect` | exit 1: `golang.org/x/sync v0.26.0 (indirect) is above the root's v0.25.0` |
| (b) `golang.org/x/sync` added to the list | exit 1: `TestIndirectExemptionIsGoSDKOnly`: `indirectExempt = [...], want exactly [go-sdk]` |
| (b) match widened to `strings.HasPrefix` | exit 1: `exemptIndirect("…/go-sdk/v2") = true, want false` |
| (b) match also accepts a path containing `go-sdk` | exit 1: the same line |
| (b) list replaced by the prefix `golang.org/x/` | exit 1: both tests FAIL (go-sdk `v1.8.0` above `v1.6.1`; list not exactly go-sdk) |

| Gate | Host | Result |
| :--- | :--- | :--- |
| `python scripts/plant.py scripts/plants/0044-ps.json` via `run-on-host --need windows` | the Windows laptop | exit 0, 30/30 caught |
| `go -C fleet test -count=1 .` (GOWORK=off) | this macOS machine | exit 0 |
| `gofmt -l` (test file, `internal/ipc`, `fleet/internal`) | this macOS machine | exit 0, empty |
| `make lint` (both modules, via `run-heavy`) | this macOS machine | exit 0, `0 issues.` twice |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0 |

PS's exit criterion (plant file 30/30 on the Windows laptop, deviations 1 and 2 resolved, gates green) is met except
the `code-reviewer` pass over the staged diff. No push; nothing staged or committed.

### Phase P1, pass 1 (2026-12-20)

Owner, 2026-12-20, verbatim: "i pushed magictools, work on HFSC P1, and CSSA CS1". Tree at start: `main` =
`origin/main` = `83b75e4`, clean. A CSSA stream (0046 CS0, then CS1) worked in the same tree; it edited
`fleet/go.mod` during this pass (`github.com/google/jsonschema-go` made direct for `fleet/cssa/internal/schema`), so
the working tree's `fleet/go.mod` and `fleet/go.sum` carry both streams' lines.

#### Step 1: re-ground

| Citation | At `83b75e4` |
| :--- | :--- |
| This PLAN: Phases intro (`:666-671`), Stop rules (`:476-485`), map rows S1 to G1 (`:516-550`), Phase P1 (`:788-814`) | held |
| MADR sections 3 (`:563`), 4 (`:681`), 5 (`:802`), 6 (`:854`), 12's single-flight (`:1649-1656`), A.2 (`:2421`), rows L3 (`:2164`), K3 (`:2206`), G1 (`:2208`) | held |
| Root `go.mod:32` `golang.org/x/text v0.44.0` (step 6; MADR section 2 and G1) | held |
| MADR section 2 and G1: "`fleet/go.mod:17` lists it today as `v0.14.0 // indirect`" | moved to `fleet/go.mod:20` (PS's moves); meaning held |
| Root `go.mod:6,29,30` (go-winio `v0.6.4`, x/sync `v0.25.0`, x/sys `v0.50.0`) | held |

#### Step 2: tests first, then the engine

The tests were written first, against a skeleton in which every function was a stub: 35 of 36 top-level tests
FAILed; `TestNoImportSideEffects` (L1), a source scan, passed on the skeleton, and its red is its two plants. Then
`fleet/hfsc`: `Store`, `New`, `DefaultRoot`, `Run`, `Shutdown`, `Close`, the interfaces, `Publish`, `Revoke`,
`Extend`, `All`, `FS`, `Usage`, `ContextReader`, the sentinels and `*Error` (section 3, A.2); the layout, `VERSION`,
`janitor.lock`, instance `LOCK` (flock / `LockFileEx`), `os.Root` confinement with leaf `Lstat`, the journaled commit,
recovery and `FS()` under `fstest.TestFS` (section 4); retention, quotas and the injected clock with
`DefaultPolicies` and `DefaultQuota` (sections 5, 6); single-flight with `x/sync/singleflight` (section 12); NFC with
`x/text/unicode/norm` (G1). Every `DefaultRoot` test sets K3's fourteen variables (`isolateEnv`). Section 3's
allowance was used for three documented optional fields (`Options.Durability`, `Options.PartSize`,
`Error.RetryAfter`) and unexported helpers only.

Module change (steps 4 and 6): `fleet/go.mod` makes `golang.org/x/sync v0.25.0` direct and adds
`golang.org/x/text v0.44.0` direct (the root's versions), with `go mod tidy`; nothing else in `go.mod` moved.
`go list -m all` also moves `golang.org/x/mod` `v0.41.0` → `v0.42.0` (the root's own) and `golang.org/x/tools`
`v0.50.0` → `v0.52.0`, from x/text `v0.44.0`'s own `go.mod`; `go list -deps -test ./...` under GOOS linux, darwin
and windows builds no package of either into fleet. `go mod verify`: all modules verified. `fleet/boundary_test.go`:
L3's allowlist names `golang.org/x/sync` and `golang.org/x/text/unicode/norm` for `hfsc` only. `fleet/doc.go` names
`hfsc`.

#### Plants (`scripts/plants/0044-p1.json`, 47 cases, one or more per row)

| Host | Command | Result |
| :--- | :--- | :--- |
| this macOS machine | `run-heavy -- python3 scripts/plant.py scripts/plants/0044-p1.json` | exit 1: 46/47 CAUGHT; the miss is L5 (`TestWindowsNative` compiles only on Windows: "no tests to run") |
| the Windows laptop | `run-on-host --need windows -- python scripts/plant.py scripts/plants/0044-p1.json` | exit 1: 43/47 CAUGHT; the misses are S1 (its mode and owner cases skip on Windows) and S14's three (the test builds only on Linux and macOS). L5's CAUGHT does not count: `TestWindowsNative` also fails unplanted (deviation 1) |

The G1/L3 plant imports `golang.org/x/text/unicode/norm` from `fleet/internal/frame`, not from a scratch
`fleet/hfsc/wire` file as the map names: `wire` is P2's package and `plant.py` creates files only in existing
directories. Both are outside `hfsc`; the refusal is the same.

#### Runs by host

| Gate | Host | Result |
| :--- | :--- | :--- |
| `go -C fleet test -count=1 . ./hfsc/...` (GOWORK=off, GOFLAGS=-mod=readonly) | this macOS machine | exit 0 |
| `run-on-host --need linux --no-wsl -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v . ./hfsc/...` | the Linux machine | exit 0 |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./hfsc` | the Linux machine | exit 0 |
| the seven goroutine and timer tests, `-race -count=50`, `GOMAXPROCS=2` (`run-on-host --need linux --no-wsl --race`) | the Linux machine | exit 0 |
| the same through `run-heavy` | this macOS machine | exit 0 |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v . ./hfsc/...` | the Windows laptop | exit 1: `TestWindowsNative` only (deviation 1); S2 (`TestDefaultRootPerOS`) and S5 (`TestRootEscapeRefused`, `TestInRootSymlinkRefused`) PASS natively |
| `run-heavy -- env GOOS=<os> CGO_ENABLED=0 make lint`, for linux, darwin and windows, before the last edits (commit's context threaded to the validator; two test fixes) | this macOS machine | exit 0 each, `0 issues.` for both modules |
| the same for darwin after the last edits | this macOS machine | exit 2: root `0 issues.`; fleet fails to type-check `fleet/cssa` (`cssa/types.go:212:37` and `:260:14`, `tok.Float()` in single-value context), the CSSA stream's half-written package |
| `run-heavy -- env GOOS=<os> CGO_ENABLED=0 GOWORK=off golangci-lint run -c ../.golangci.yml . ./hfsc/...` in `fleet/`, for darwin, windows and linux, after the last edits | this macOS machine | exit 0 each, `0 issues.` |
| `gofmt -l` over `fleet/hfsc`, `fleet/boundary_test.go`, `fleet/doc.go` | this macOS machine | empty |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0, 12 cases ok |

#### Deviations (2026-12-20)

1. **L5, `TestWindowsNative` (stopped).** Go 1.27.5's `os.Root` opens files on Windows with `FILE_SHARE_DELETE`
   (`internal/syscall/windows/at_windows.go:156,213`) and deletes with POSIX semantics (`:366-378`), so a delete
   of an object whose lease handle is still open succeeds. The test fails on the Windows laptop at
   `native_windows_test.go:66`: "the object vanished while a handle was open". Its read-only-attribute assertion,
   before that line, passed. MADR row L5's "sharing violation on delete" does not occur for a handle opened through
   `os.Root`, which section 4 requires. New test, not pre-existing. Waiting on the owner.
2. **Plants by host.** No host runs every P1 test: `TestWindowsNative` builds only on Windows; S14's test and S1's
   mode and owner cases run only on Linux and macOS. One plant file therefore cannot exit 0 on one host.
3. **Findings for the owner, no code waiting on them.** (a) Section 4 gives each `New` a fresh instance ID, so
   recovery at `New` only ever meets its own new directory in production; S7 is tested by reopening an instance
   through an unexported seam, and a previous process's publication is never served again through the public API.
   (b) The origin-name sanitizer of X10 and G1 is unexported; P4's `httpsrc` will need an exported entry point,
   which section 3 does not name. (c) The janitor reads `os.TempDir` for S14, beside `DefaultRoot`; L1's test
   allows it through one named seam.

Nothing staged or committed; no push.

### Phase P1, pass 2 (2026-12-20)

Owner rulings, 2026-12-20, verbatim: deviation 1 (L5): "Amend L5 to Windows' real behaviour (Recommended)"; deviation 2
(plants by host): "Per-case goos key in plant.py (Recommended)"; finding on the module graph: "Accept with a dated
note (Recommended)". The MADR's record pass 9 (2026-12-20) records them: row L5 amended, notes on rows G1 and F2.

**File list widened.** Phase P1's `Files` gain `scripts/plant.py` and `scripts/plant_test.py` (the per-case `goos` key
and `--union`), a script change outside P1's original list, ruled above.

Done:

1. **L5.** `TestWindowsNative` (`fleet/hfsc/native_windows_test.go`) asserts the amended row: read-only attribute on a
   committed object; no removal while a live lease holds the object; removal succeeds after the lease ends with its
   handle still open; a foreign handle opened without `FILE_SHARE_DELETE` (opened in the `beforeRemove` hook) makes
   a delete fail with a sharing violation, the sweep keeps the object pending, and a later sweep removes it after the
   handle closes; the attribute is cleared before removal. Two plants were added to the plant file beside the existing
   attribute plant (removal ignoring a live lease, a sharing violation not retried); all three fail the test on the
   Windows laptop. No production code changed.
2. **`scripts/plant.py`.** A case's optional `goos` (a string or a list) excludes it on other hosts: `SKIP <case> (goos)`,
   not run and not counted; the run prints a `GOOS <name>` header and `N/M plants caught, K skipped (goos)`.
   `--union LOG [LOG ...]` (the mode, not a procedure; simpler than a hand-kept host table) reads the captured output of
   each host's run and exits 0 only when every case is CAUGHT in at least one log of a host its `goos` includes.
   `scripts/plant_test.py` gained 15 cases (45 in all), run red-first against three scratch copies of `plant.py`:
   the goos filter inverted fails 8 of them; a skipped case counted as caught fails 4; `--union` ignoring the log's
   GOOS fails 1.
3. **Plant file** `scripts/plants/0044-p1.json`: `goos` `["linux", "darwin"]` on S1 and S14's three; `"windows"` on
   L5's three. 49 cases.
4. **Module graph** (G1, F2): accepted with the dated notes in the MADR. P1's lines in `fleet/go.mod` are the
   `golang.org/x/sync v0.25.0` and `golang.org/x/text v0.44.0` entries in the first `require` block and the removal of
   their two `// indirect` lines; the `github.com/google/jsonschema-go v0.4.3` lines are the CSSA stream's. Every change
   in `fleet/go.sum` is P1's (`x/text` v0.14.0 → v0.44.0, `x/tools` v0.50.0 → v0.52.0).

| Gate | Host | Result |
| :--- | :--- | :--- |
| `run-heavy -- python3 scripts/plant.py scripts/plants/0044-p1.json` | this macOS machine | exit 0: 46/46 CAUGHT, 3 skipped (goos, L5's) |
| `run-on-host --need windows -- python scripts/plant.py scripts/plants/0044-p1.json` | the Windows laptop | exit 0: 45/45 CAUGHT, 4 skipped (goos: S1, S14's three) |
| `python3 scripts/plant.py scripts/plants/0044-p1.json --union <both logs>` | this macOS machine | exit 0: 49/49 CAUGHT across 2 logs |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v -run '^TestWindowsNative$' ./hfsc` | the Windows laptop | exit 0, PASS |
| `go -C fleet test -count=1 . ./hfsc/...` (GOWORK=off, GOFLAGS=-mod=readonly) | this macOS machine (`run-heavy`) | exit 0 |
| the same, `CGO_ENABLED=0`, `run-on-host --need linux --no-wsl` | the Linux machine | exit 0 |
| the same, `CGO_ENABLED=0`, `run-on-host --need windows` | the Windows laptop | exit 0 |
| `run-heavy -- golangci-lint run -c ../.golangci.yml . ./hfsc/...` in `fleet/`, GOOS darwin, linux and windows | this macOS machine | exit 0 each, `0 issues.` |
| `python3 scripts/fleet_boundary_check.py`; `python3 scripts/plant_test.py` | this macOS machine | exit 0; 45 ok |

Nothing staged or committed; no push.

### Phase P1, pass 3 (2026-12-20)

**Deviation.** This is Phase P1's third build pass, which the standing rules count as a deviation; the owner ruled it.
The P1 code review said FIX REQUIRED, with both blockers proven by scratch tests.

Owner rulings, 2026-12-20, verbatim:

* "Fix pass 3 (Recommended)". The option read: "One fresh builder fixes both blockers (removeObject only deletes the
  record it marked, reserveCommit returns busy while removing; DoChan keyed per flight), the janitor race, and the
  minors (PLAN L5 map row, the deadline wording, record writes under the lock, the EACCES quota leak, plant.py
  duplicate names), each with a test and a plant, then a delta review and the P1 commit."
* "Source factory with a SourceKey (Recommended)". The option read: "Ingest with a SourceKey takes a function that
  opens the source, so the flight owns the reader it reads. No hidden lifetime rule for callers; a section 3 amendment
  and an API change before P2."

The MADR's record pass 10 (2026-12-20) records them: section 3 (`IngestFrom`, `Source`), section 12 (deadline wording
amended to the code; a key per flight; the flight owns its source), rows S15, S16, R8, R9, N7 and N8 added, a note on
N5, Appendix A.2. This PLAN's map gains those rows, and its L5 row now matches MADR row L5 and its three plants. The
review's ID labels map to the MADR's rows: blocker 1 → S15; blocker 2 → N7; I3 → N8; I4 (the janitor) → S16; the
record writes → R8; the EACCES leak → R9 (the review's I4 and the MADR's existing row I4 are different things).

#### Fixes, each test seen red first

Red runs: a scratch copy of `fleet` with P1's pre-pass-3 `hfsc` (saved before the first edit), pass 3's tests, and
test seams only at the pre-fix race points (the `lockPlaced` hook between `LOCK` creation and its lock; the `pubWrite`
hook after `Revoke`'s and `Extend`'s unlock; an `IngestFrom` shim with the old caller-owned reader that the caller
closes on return). Each test run alone on this macOS machine:

| Fix | Change | Test | Red (pre-fix engine) |
| :--- | :--- | :--- | :--- |
| S15 (blocker 1) | `reserveCommit` returns `ErrBusy` with a retry hint while the digest's record is `removing`; `removeObject` takes the record it marked, drops the index entry and the `.parts` file only if that record is still indexed, and returns that record's own charge | `TestSweepVersusDedupCommit` (scenario A), `TestHeldReservationVersusRemove` (scenario B), `TestRemoveKeepsAReplacedRecord` | A: "an Ingest during the removal committed (Open of its publication: … unavailable); want ErrBusy"; B: `panic: … nil pointer dereference` at `upload.go:768` (`finishCommit`); replaced record: "the removal dropped the record that replaced the one it marked (index holds 0x0 …)" |
| N7 (blocker 2) | each flight has its own singleflight key (source key, policy, flight sequence number) | `TestJoinAfterCancelledFlight` (scenario C) | "W2, never cancelled, got hfsc: source: context canceled" |
| N8 (I3) | `Ingester.IngestFrom(ctx, open Source, spec)`; the flight calls the starting waiter's `Source` under the flight's context, reads through `ContextReader`, closes the reader before the transfer ends; `Ingest` refuses a `SourceKey`. `TestSingleflightIngest` (`store_test.go`, formerly `:534-540` passing the leader's own reader) now uses `IngestFrom` and asserts only the leader's `Source` is opened | `TestSharedSourceOwnedByFlight` | "the leader's return closed the shared reader 1 times"; `TestSingleflightIngest`: "Source calls: leader 1, others 2; want 1 and 0" |
| S16 (janitor) | **picked: create `LOCK` already locked.** A new instance creates `LOCK.new` (`O_EXCL`), locks it, then renames it to `LOCK`; a reopened instance locks its existing `LOCK`. Not picked: holding the probe lock through `RemoveAll` and skipping young instances, which still lets a probe make a starting instance's own lock attempt fail | `TestJanitorSparesAStartingInstance` | "New while the janitor ran: mkdirat staging: no such file or directory" |
| R8 (record writes) | `Revoke` and `Extend` write the publication record under the store lock | `TestExtendCannotUndoRevoke` | "the publication record on disk lost its revoked flag to an Extend's older copy" |
| R9 (EACCES leak) | any delete error but absence keeps the index entry and the charge, restores `0400`, and a later sweep retries; a sharing violation is also counted pending (L5) | `TestRemoveErrorKeepsCharge` (`persist_unix_test.go`, Linux and macOS) | "usage after a failed delete = {Committed:0 … Objects:0 …}, want the object indexed and its 19 bytes charged" |
| Deadline wording | **picked: amend the record.** Section 12 now says the class `Policy.Deadline` from the flight's start, as `store.go`/`upload.go` already did; no code change | none (wording) | none |
| L5 map row | this PLAN's map row amended to MADR row L5 and its three plants, strike-through kept | none (record) | none |
| `plant.py` duplicate names | a repeated case name makes the case file unusable (exit 2) in both modes, before anything runs | `plant_test.py` cases `duplicate-name-refused`, `duplicate-name-refused-in-union` (47 in all) | against a scratch `plant.py` without the refusal: the first exits 1 and plants both cases; the second exits 0, counting one `CAUGHT c1` for both |

The red logs are `red-<Test>.log` and `plant_test-red.log` in the pass's scratch directory.

**I3's API change.** New exported names in `hfsc`: `type Source func(ctx context.Context) (io.ReadCloser, error)` and
`(*Store).IngestFrom`, on the `Ingester` interface (P3's `remote.Client` implements it: open, stream, close). `Ingest`
keeps its signature and T15's rule (it never closes its reader) and now refuses a `SourceKey` with the invalid-argument
error. New unexported test seams: `hooks.lockPlaced`, `hooks.pubWrite`.

#### Plants (`scripts/plants/0044-p1.json`, 58 cases)

New: S15 ×3 (the pre-fix `reserveCommit` condition for each scenario; scenario B's expect line also matches a
`panic:` line), N7, N8, S16, R8, R9 (`goos` `["linux", "darwin"]`), and `plant.py` accepting a repeated case name (a
command case running `plant_test.py --case duplicate-name-refused`). Moved anchors: N5's (now `s.transfer(fl.ctx, open,
…)` → `s.transfer(ctx, open, …)`) and R2's (`Revoke`'s write now precedes its unlock).

#### Runs by host

| Gate | Host | Result |
| :--- | :--- | :--- |
| `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly go -C fleet test -count=1 . ./hfsc/...` | this macOS machine | exit 0 (before and after the `busyErr` change below) |
| the nine new or amended concurrency tests, `-race -count=50`, `GOMAXPROCS=2`, through `run-heavy` | this macOS machine | exit 0, 73 s |
| `run-on-host --need linux --no-wsl -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v . ./hfsc/...` | the Linux machine | exit 0, the nine all PASS (before and after the `busyErr` change) |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 ./hfsc` | the Linux machine | exit 0 |
| the nine, `-race -count=50`, `GOMAXPROCS=2`, `run-on-host --need linux --no-wsl --race` | the Linux machine | exit 0, 42 s |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v . ./hfsc/...` | the Windows laptop | exit 0; `TestWindowsNative` and the eight others PASS natively (the `LOCK.new` rename under a held `LockFileEx` lock works); exit 0 again after the `busyErr` change |
| `run-heavy -- python3 scripts/plant.py scripts/plants/0044-p1.json` | this macOS machine | exit 0: 55/55 CAUGHT, 3 skipped (goos, L5's) |
| `run-on-host --need windows -- python scripts/plant.py scripts/plants/0044-p1.json` | the Windows laptop | exit 0: 53/53 CAUGHT, 5 skipped (goos: S1, S14's three, R9) |
| `python3 scripts/plant.py scripts/plants/0044-p1.json --union <both logs>` | this macOS machine | exit 0: 58/58 CAUGHT across 2 logs |
| `python3 scripts/plant_test.py` | this macOS machine | exit 0, 47 ok |
| `run-heavy -- env GOOS=<os> CGO_ENABLED=0 GOWORK=off golangci-lint run -c ../.golangci.yml . ./hfsc/...` in `fleet/` | this macOS machine | darwin, first run: exit 1, `api.go:133:25: busyErr - after always receives retryAfter (unparam)` (the new `commit` call made every call pass `retryAfter`); fixed by dropping the parameter (`busyErr(op)` sets `retryAfter` itself; four call sites; no behaviour change, no plant anchor touched). Then darwin, linux and windows: exit 0 each, `0 issues.` |
| `gofmt -l` over `fleet/hfsc`, `fleet/boundary_test.go`, `fleet/doc.go`; `go vet ./hfsc` (darwin, windows) | this macOS machine | empty; exit 0 |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0, 12 ok |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0; exit 0 |

The race runs and both plant runs ran before the `busyErr` parameter removal, a `types.go` comment and the row-ID
renames in comments and plant names (the plant runs after the renames); none changes behaviour or a plant anchor, and
the non-race suites and the lint ran again after them on all three hosts.

#### Follow-ups (from the review, and found in this pass)

1. **(a) Needs the owner before P5 or P6:** section 4's statements on `process` durability contradict each other (the
   review's follow-up (a)).
2. (b) to (e), copied by the coordinator from the P1 code review (2026-12-20):
   - (b) `nameFromOrigin` is unexported; P4's `httpsrc` will need a section 3 amendment to export it.
   - (c) The janitor reads `os.TempDir` in `defaultHooks`. Section 4/S14 requires that, which contradicts section 3's
     rule that only `DefaultRoot` reads the environment; section 3 needs a note.
   - (d) `objectRel` slices `h[:2]` on digests read from disk without `validDigest` (`persist.go:231`, `:270`), so a
     corrupt record panics in `New`; today reachable only through the reopen seam.
   - (e) Invalid-argument refusals wrap the unexported `errInvalid` with no code; P2 must map them to -32602.
3. Found in this pass, pre-existing: `reserveCommit` with a `corrupt` record still creates a new record over it, so the
   corrupt record's charge is never returned, and `place` deduplicates against the corrupt file's stale `.parts`.
4. Found in this pass, pre-existing: an instance directory with no `LOCK` (a crash between `Mkdir` and the lock; after
   S16, also before the rename) is never reclaimed by the janitor.
5. Found in this pass: the reopen seam (`newStore` with an instance name, tests only) still opens an existing `LOCK`
   before locking it.
6. `TestExtendCannotUndoRevoke` waits up to 500 ms in its hook for a `Revoke` that can run; under the fix it cannot,
   so each run costs 0.5 s. The outcome is decided by the record on disk, not by the wait.

Nothing staged or committed; no push.

### Phase P1, pass-3 delta review and the owner's rulings (2026-12-20)

**Delta review** (`code-reviewer`, read-only; evidence in the coordinator's scratch `p1d-delta.diff`, `p1d-parts/`):
FIX REQUIRED on one blocker in S15's own row, which predates pass 3. Every pass-2 finding was confirmed fixed (N7, N8,
S16, R8, R9, the deadline wording, the L5 map row, the plant names), except S15, which is partial: in `persist.go:451-455`,
the sweep releases `s.mu` and only then removes the swept record's `.parts` file. A retried `Ingest` of the same content
in that window creates a new record and writes its `.parts`, and the sweep then deletes it. From then on, every identical
`Ingest` fails with code 2005 (integrity failure), because `sameObject` (`upload.go:748`) cannot read the file. A
scratch test with a hook in that window reproduced it; moving the removal inside the locked `if current` block, right
after `delete(s.objects, d)` (as rollback does at `upload.go:777-780`), made it and the S15 and R9 tests pass.

**Deviation, owner ruling 2026-12-20: "Commit now, fix in P2".** Fixing it would have been P1's fourth build pass. P1 is
committed with this S15 window as a known defect. P2 starts with the fix, as its step 0 (see Phase P2's dated note):
the removal moves inside the lock, a hook seam in that window carries a test seen red first, and a plant moves the
removal back after the unlock. P1's exit criterion ("no blocker") is met only when P2's step 0 lands. S15's decision
does not change, so the MADR is not amended for it.

**Owner ruling 2026-12-20 on follow-up (a), `process` durability: "Redefine `process` honestly (Recommended)".**
`process` durability means stored under the cache root, out of reach of OS temp cleaners, and lasting as long as the
issuing process (up to the TTL). It promises nothing across a restart; recovery at start-up only cleans up after a
crash. The MADR's section 4 is amended to say so before P5 or P6 starts.

**Owner ruling 2026-12-20 on host runs** (coordinator `fleet/rulings.md`, "Full host runs before pushes, not before
every phase commit"): "not every single commit requires that, use that sparingly before pushes". From P2 on, a phase
or pass gates on this macOS machine only (pre-add checks, the changed packages' tests and `-race`, the plants, the Mac
half of the repeat-race rule). The three-host run, the native Windows runs and the Linux race runs happen once, over
everything outgoing, before a push. See the dated note under "Hosts and heavy runs".

### Phase P2, pass 1 (2026-12-20)

Owner rulings this pass executes: "Commit now, fix in P2" (step 0) and the PLAN's accepted phases. Tree at start:
`main` at `5572349` (P1 committed), with a CSSA CS1 stream's uncommitted work beside it (`fleet/cssa/**`, the 0046 and
0047 records, `fleet/doc.go`, `fleet/go.mod`); none of it was edited here. All gates ran on this macOS machine only (the
2026-12-20 host ruling).

#### Step 0: S15's `.parts` window

`fleet/hfsc/persist.go` `removeObject` now removes the swept record's `.parts` inside the locked `if current` block,
right after `delete(s.objects, d)`, as rollback does. A hook seam `afterUnindex` runs between the unlock and the old
removal point; the field is declared in the `hooks` struct in `fleet/hfsc/store.go` (one line). `store.go` is not in
step 0's file list, but the seam cannot be added anywhere else without a package-level variable, which L1 forbids. New
test `TestRetriedIngestAfterSweepUnlock` (`fleet/hfsc/persist_test.go`): an identical `Ingest` made from the hook
commits, two more identical `Ingest`s succeed, and the object reads back.

- Red: a scratch copy of `fleet` with the committed `persist.go` plus the seam at the old point: exit 1, `identical
  Ingest 1 after the sweep: hfsc: commit: code 2005: hfsc: integrity failure`. The defect the review found.
- Green: that test and S15's three tests plus R9's, exit 0.
- Repeat-race (Mac half): `run-heavy -- env GOWORK=off GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -run
  '^(TestRetriedIngestAfterSweepUnlock|TestSweepVersusDedupCommit|TestHeldReservationVersusRemove|TestRemoveKeepsAReplacedRecord)$'
  ./hfsc`: exit 0, 35 s.
- Plant: new case "S15 the swept record's parts removed after the unlock (P2 step 0)" in `scripts/plants/0044-p1.json`
  (59 cases), which moves the removal back after the unlock. `run-heavy -- python3 scripts/plant.py
  scripts/plants/0044-p1.json`: exit 0, 56/56 CAUGHT, 3 skipped (goos, L5's). The new case printed `CAUGHT … --- FAIL:
  TestRetriedIngestAfterSweepUnlock`.

P1's exit criterion ("no blocker") is met with this step.

#### The phase

`fleet/hfsc/wire`: the A.3 DTOs (lowerCamelCase tags, `int64` I-JSON integers, timestamps as strings), `Decode` and
`Encode`, the section 8 catalog (`Catalog`, `FromError`, `Error` with `Unwrap` to the hfsc sentinel), and the embedded
schemas (`Schema`, `SchemaNames`). `Decode` runs a `jsontext` token pre-scan (duplicates and invalid UTF-8 through its
defaults; depth > 32; any `null`; exactly one object), then `encoding/json/v2` with `RejectUnknownMembers`. A
presence walk follows (required members present; a present optional member not empty), then the A.1 checks (hex IDs,
`sha256:` digests, timestamps, the 0…2^53−1 bounds, display names, media types, hello lists, enums, annotations, and
`Strict` base64 with the `EncodedLen(length)` check). A refusal is `-32602` with `data.reason`. Its message names a
DTO member and never quotes input. The generator and its post-processing live in `schema_test.go`: `jsonschema.For`,
then the A.1 rules by member name. `go generate ./hfsc/wire` (`-update`) writes the 23 files in
`fleet/hfsc/wire/schema/`. The golden test compares each generated schema with its committed and embedded file, and
with a separate transcription of A.3. Fixtures in `fleet/hfsc/hfsctest/testdata/wire/`: 31 valid, 47 invalid.
`fleet/boundary_test.go`: L3 allows `github.com/google/jsonschema-go` only in `hfsc/wire`'s `_test.go` files.
`TestNoImportSideEffects` (L1) already walks `wire`. The fixture and plant-file writers were one-off scratch scripts,
not repository tools.

| Row | Test | Red (skeleton: plain `Unmarshal`, empty checks, no schemas) |
| :--- | :--- | :--- |
| W1 | `TestWireRejectsMalformed` (duplicate, invalid UTF-8, unknown member top-level and nested, depth 33 with depth 32 as control, null, missing, trailing value, non-object, empty, truncated) | FAIL, every case |
| W2 | `TestStrictBase64CRLF` (CR LF, LF, trailing CR, padding bits, missing padding, URL alphabet, length mismatches; `hfsc.write` and `hfsc.read` result) | FAIL |
| W4 | `TestSchemasMatchAppendixA` | FAIL: no schemas, no embed |
| (step) | `TestWireFixtures`, `TestErrorCatalog`, `FuzzWireParams` | fixtures FAIL (none); the catalog and fuzz targets red through their plants |
| L1, L3 | `TestNoImportSideEffects`; `TestImportBoundaries` | L3 FAIL before the allowlist change: `hfsc/wire/schema_test.go imports github.com/google/jsonschema-go/jsonschema: not a direct dependency MADR section 2 names for this package` |

Module files: `GOWORK=off go mod tidy` in `fleet/` changes neither `go.mod` nor `go.sum`. P2's requirement,
`github.com/google/jsonschema-go v0.4.3` direct, is the line the CSSA stream already moved into the first `require`
block. Its version is unchanged; `go.sum` is unchanged against `5572349`.

Plants (`scripts/plants/0044-p2.json`, 14 cases): W1 ×4 (`RejectUnknownMembers` dropped; the depth pre-scan removed;
null accepted; a missing member accepted); W2 (the `EncodedLen` check removed); W4 ×2 (`uploadId` → `uploadID` in
`WriteParams`; `partSha256`'s pattern dropped from the post-processing); a present-but-empty optional member accepted
(`TestWireFixtures`); `FuzzWireParams` ×2 (a refusal that is not a `-32602` `*Error`; `Encode` writing numbers as
strings); a catalog name changed; L1 (an `init` in `wire`); L3 ×2 (`jsonschema-go` in a non-test `wire` file; in a test
file outside `wire`).

| Gate (this macOS machine, `fleet/`, `GOWORK=off`) | Result |
| :--- | :--- |
| `gofmt -l hfsc boundary_test.go` | empty |
| `go vet ./hfsc/... .` | exit 0 |
| `run-heavy -- env GOOS=<os> CGO_ENABLED=0 golangci-lint run -c ../.golangci.yml ./hfsc/... .`, darwin, linux, windows | first darwin run (direct, before routing through `run-heavy`): exit 1, 3 issues (an `errorlint` type assertion in a test; two `staticcheck` QF1001), fixed. Then exit 0 each, `0 issues.` |
| `run-heavy -- env GOWORK=off CGO_ENABLED=1 go test -race -count=1 ./hfsc/... .` | exit 0: `hfsc`, `hfsc/wire` and the fleet root package ok |
| `run-heavy -- env GOWORK=off go test -run '^$' -fuzz '^FuzzWireParams$' -fuzztime 10m ./hfsc/wire` | exit 0, PASS: 100,014,520 execs in 10 m, 458 corpus entries, no failure |
| `run-heavy -- python3 scripts/plant.py scripts/plants/0044-p2.json` | exit 0, 14/14 CAUGHT |
| `run-heavy -- python3 scripts/plant.py scripts/plants/0044-p1.json` (step 0) | exit 0, 56/56 CAUGHT, 3 skipped (goos) |
| `python3 scripts/fleet_boundary_check.py` | exit 0, 12 ok |
| `python3 scripts/check_records.py --check-all`; `make markdownlint` | exit 0; exit 0, 0 issues in 135 files |

#### Open choices (for the owner; no code waits on them)

1. **Follow-up (e), invalid arguments → `-32602`.** Section 8's catalog requires `-32602` only for malformed traffic,
   and `wire` gives it to every refusal of its own. The engine's invalid-argument refusals wrap the unexported
   `errInvalid` (for example a name that is not NFC, which `wire` cannot check: x/text is `hfsc`-only, G1).
   `wire.FromError` therefore returns false for them, and the broker picks the code in P3. Mapping them in `wire` needs
   an exported sentinel: a section 3 amendment.
2. **`_meta` `io.github.maccavelli/hfscGrant` is not a `wire` DTO.** Section 2 gives grant extraction to `hfscmcp`, and
   section 13 wants the secret in an unexported, self-redacting type. The broker grant record never crosses the wire.
   The reserved attach and route DTOs have no members. The golden test covers the other 23 A.3 types.
3. **A present optional member is never empty.** A.1 says an absent optional field means "not provided". `Encode`
   omits zero values, and `Decode` refuses a present `""`, `0`, `[]` or `{}`. The schemas say the same with a lower
   bound of 1. `BeginParams.size` is the one exception: a pointer, because declaring 0 bytes is valid.
4. **Smaller readings.** `protocols` and `encodings` are open lists (offers that can carry a future `hfsc/2`); only
   `profiles` is an enum. `window` is 1–4 everywhere, like `maxWindow`. `jsonschema-go` is allowed in all of `wire`'s
   test files (the generator, the golden test and the fixture check), not in one file. `Decode`'s syntactic refusals
   are `-32602`, not `-32700`, because `Decode` handles params; the envelope is P3's.

Nothing staged or committed; no push.

### Coordinator notes after P2 pass 1 (2026-12-20)

- Follow-up (a) of "Phase P1, pass 3" (`process` durability) is closed by MADR record pass 11 (row S17). The
  rows-to-tests map gains S17: `TestDurabilityDocumentedMeaning` in P5; P6 checks the four tool descriptions and the
  dashboard text against the same wording. The `fleet/hfsc/types.go:36` comment ("what survives") is reworded when
  that file is next touched.
- P2 pass 1's open choices are taken as recorded (the coordinator, 2026-12-20; none changes a decided row): (1)
  follow-up (e), invalid-argument refusals to `-32602`, is mapped by the P3 broker, whose params are already
  validated; (2) the grant `_meta` object stays out of `wire` and belongs to `hfscmcp` in P5 (sections 2 and 13); (3)
  a present optional member is never empty, `BeginParams.size` excepted, as built; (4) the smaller readings above
  stand. The P2 code review may still raise any of them.
- Step 0 landed the S15 fix (`TestRetriedIngestAfterSweepUnlock`, red on the committed code; plant caught), so P1's
  exit criterion is met once P2 is reviewed and committed.

### Phase P2, pass 2 (2026-12-20)

Executes the coordinator's resolution of the P2 code review's one blocker. ~~All gates ran on this macOS machine
only.~~ The build gates ran on this macOS machine; the plant run and the 10-minute fuzz ran on the Windows laptop
(below; *corrected 2026-12-21*). *Delta review, 2026-12-21: READY, no blocker; Encode emits no present-but-empty
optional member for any DTO, and its output is always accepted by Decode.*

- Blocker: `wire.Encode` wrote a non-nil empty `Exports []string{}` or `Annotations map[string]string{}` as
  `"exports":[]` / `"annotations":{}` (`omitzero` drops only nil), which `Decode` refuses as "present but empty". That
  contradicts open choice 3 (a present optional member is never empty) and `Encode`'s doc. `FuzzWireParams` could not
  see it: it only re-encodes values `Decode` accepted.
- Fix: the two members' tags in `fleet/hfsc/wire/dto.go` are now `omitzero,omitempty` (json/v2 `omitempty` drops an
  empty list or object). Those are the only optional collections in the DTOs; optional strings and numbers are already
  dropped by `omitzero`. `BeginParams.size` keeps its documented exception. `Encode`'s validation is unchanged.
- Tests first: `TestEncodeEmptyOptionalIsAbsent` (a `WireDescriptor`, a `StatResult` and a `CommitResult` holding empty
  non-nil members: `Encode`, then `Decode` succeeds and equals the absent form) and `FuzzWireEncode` (builds DTO values
  from counts and strings, and requires `Decode` to accept whatever `Encode` accepts), in
  `fleet/hfsc/wire/encode_test.go`.
- Red (committed tags): the test failed for all three types with `exports: present but empty for {... "exports":[],
  "annotations":{}}`, and `FuzzWireEncode`'s seeds #0 and #3 failed the same way. Green after the fix: `go test
  ./hfsc/wire` exit 0.
- Gates: gofmt clean; `go vet` exit 0; golangci-lint darwin, windows and linux (CGO off for the cross run) exit 0;
  `run-heavy -- go test -race -count=1 ./hfsc/... .` exit 0; `fleet_boundary_check.py`, `check_records.py --check-all`
  and `make markdownlint` exit 0.
- Plants: two cases in `scripts/plants/0044-p2.json` restore the empty-member output (exports, annotations); each
  expects `--- FAIL: TestEncodeEmptyOptionalIsAbsent`. Both the plant run and the 10-minute fuzz ran on the Windows
  laptop (native; the owner moved the waiting runs off this Mac, 2026-12-20): `run-on-host --need windows -- python
  scripts/plant.py scripts/plants/0044-p2.json`: exit 0, 16/16 plants caught, both new cases printed `CAUGHT … ---
  FAIL: TestEncodeEmptyOptionalIsAbsent`; `go -C fleet test ./hfsc/wire -run '^$' -fuzz '^FuzzWireEncode$' -fuzztime
  10m`: exit 0, PASS, no failing input.
- Not fixed here (P3 decides, noted in Phase P3): the reused-struct merge in `Decode`, and `ReadResult.length` against
  a read at end of object.

Nothing staged or committed; no push.

### Phase P3, pass 1 (2026-12-22)

Owner rulings this pass executes, 2026-12-22, verbatim: "Export ErrInvalid (Recommended)", "Decode zeroes the target
(Recommended)", "Allow 0 only with eof (Recommended)", and "do phase P3" (the owner selected HFSC P3 to start). Tree at
start: `main` at `c43562c`, with other streams' uncommitted work beside it (the 0046 PLAN, `docs/README.md`, the
untracked 0056 and 0057 records); none of it was edited here. **The pass stopped after the rulings, before `broker` and
`remote`, on four open cases (below).**

#### Step 1: re-ground

At `c43562c`: `fleet/hfsc/name.go:14` is `var errInvalid = errors.New("hfsc: invalid argument")`;
`fleet/hfsc/wire/decode.go:39` is `jsonv2.Unmarshal(data, m, jsonv2.RejectUnknownMembers(true))`, which merges into a
non-zero target; `fleet/hfsc/wire/validate.go:230` is the `length < 1` bound in `partData`, reached for `ReadResult`
through `:369`. Each holds as P3's follow-ups cite it. `fleet/hfsc/broker` and `fleet/hfsc/remote` do not exist.

#### Step 2: the rulings, records first

MADR record pass 12 adds rows G15, G16 and G17 (decided), amends section 3 (`ErrInvalid`), section 8's Parsing list and
Appendix A.3's `ReadResult`; this PLAN's map and P3's rows and files carry them (the amendment at the top, the dated
note in P3's Files). Then tests, each seen red at `c43562c`'s code before the change:

| Row | Test | Red (code at `c43562c`) | Change |
| :--- | :--- | :--- | :--- |
| G15 | `TestErrInvalidExported` (`fleet/hfsc/errinvalid_test.go`, package `hfsc_test`, nine refusal paths) | build failure: `hfsc/errinvalid_test.go:89:28: undefined: hfsc.ErrInvalid` | `errInvalid` renamed `ErrInvalid` with a doc comment (26 uses in `name.go`, `upload.go`, `store.go`, `root.go`, `sys_unix.go`, `sys_windows.go`, `concurrency_test.go`, `name_test.go`); none left |
| G16 | `TestDecodeReplacesTarget` (`fleet/hfsc/wire/p3_rulings_test.go`) | FAIL, three subtests: `reused BeginParams kept a stale member: … digest "sha256:0123…", ttlSeconds 3600, partBytes 1048576, window 4`; `reused StatusResult kept the old receipt`; `a refused Decode left {… Epoch:XYZ … Length:6 …} (payload 6 bytes), want the zero value` | `Decode` zeroes the target first and again on any refusal; the old body is the unexported `decodeInto` (every P2 plant anchor unchanged; first named `decode`, renamed after revive's `confusing-naming`, below) |
| G17 | `TestReadResultZeroLengthOnlyAtEOF` (same file); `TestSchemasMatchAppendixA` with the amended transcription and a check of object-level `if`/`then`; `TestWireFixtures` with `valid/ReadResult.eof-empty`, `invalid/ReadResult.zero-length-no-eof`, `invalid/ReadResult.eof-false` | FAIL: `length 0 with eof true` and `length 5 with eof true` (`invalid params: unknown member`); W4: `ReadResult: conditions {}, want {"if":…,"then":{"required":["eof"]}}`, `members … want [data eof length offset partSha256]`, `ReadResult.length: … minimum 1 … want … minimum 0`; fixtures: `valid/ReadResult.eof-empty` refused | `ReadResult.EOF` (`eof,omitzero`); `partData` takes `zeroOK` (a read result's `EOF`; a write passes false); the generator's `ownerRules` (`ReadResult.length` 0…2^53−1, `ReadResult.eof` const true) and `objectRules` (the `if`/`then`); `go test ./hfsc/wire -run TestSchemasMatchAppendixA -update` changed only `schema/ReadResult.json` |

Green on this macOS machine: `go test -count=1 ./hfsc ./hfsc/wire`, exit 0.

#### Plants (`scripts/plants/0044-p3.json`, 7 cases)

G15 ×2 (the NFC refusal built with `errors.New`; the operation-key refusal returned as a catalog `*hfsc.Error`); G16
(the zeroing removed); G17 ×4 (length 0 accepted without `eof`; `ReadResult` kept at a lower bound of 1; `WriteParams`
given the read rule; the `if`/`then` dropped from the post-processing). G15's broker half is P3's broker work and has
no case yet. `run-on-host --host <the second Windows laptop> -- python scripts/plant.py scripts/plants/0044-p3.json`:
exit 0, `7/7 plants caught`; each case printed `CAUGHT … --- FAIL: <its test>`. None of the seven is OS-specific (no
`goos` key). A first plant run on the Linux machine and one on the other Windows laptop were stopped while still
queued, before they ran, when the lint finding below changed `decode.go`; their tickets were released.

#### Runs by host

Every line runs in `fleet/` with `GOWORK=off`, on the final tree unless it says otherwise. The packages changed are
`hfsc` and `hfsc/wire`; the fleet root package carries `TestImportBoundaries` (L3) and `TestNoImportSideEffects` (L1).

| Gate | Host | Result |
| :--- | :--- | :--- |
| `gofmt -l hfsc`; `go vet ./hfsc/... .` (darwin), `GOOS=windows go vet ./hfsc/...`, `GOOS=linux CGO_ENABLED=0 go vet ./hfsc/...` | this macOS machine | empty; exit 0 each (a first linux vet without `CGO_ENABLED=0` failed in `runtime/cgo` on the host C toolchain, as in P2) |
| `GOFLAGS=-mod=readonly go test -count=1 ./hfsc ./hfsc/wire` | this macOS machine | exit 0 (before and after the rename below) |
| `run-on-host --host <the second Windows laptop> -- env -C fleet GOOS=<os> CGO_ENABLED=0 GOWORK=off golangci-lint run -c ../.golangci.yml ./hfsc/... .`, darwin, linux, windows | the second Windows laptop (the shared macOS queue was held by other streams' long jobs) | first darwin run: exit 1, `hfsc/wire/decode.go:50:6: confusing-naming: Method 'decode' differs only by capitalization to function 'Decode' in the same source file (revive)`; fixed by renaming the helper `decodeInto` (no behaviour change; the G16 plant's anchor follows it). Then darwin, linux, windows: exit 0 each |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 . ./hfsc/...` | the Linux machine | exit 0: the root package, `hfsc`, `hfsc/wire` ok |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 . ./hfsc/...` | the second Windows laptop, native | exit 0 (before the rename), and exit 0 again on the final tree |
| the plants, above | the second Windows laptop, native | exit 0, 7/7 caught |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0, 12 ok |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0; no issue in either 0044 record (the run exits 1 on two issues in the untracked 0056 PLAN, another stream's file) |

Not run, and why: T13 natively on each host (its test belongs to the spool work, open case 2); the race repeat (this
pass adds no goroutine or timer test); K4 (no `_windows.go` file added; the native Windows run above covers the changed
packages).

#### Open cases (the pass stopped here; for the owner)

The PLAN's P3 steps rest on four things neither record decides and P3's file list cannot supply. Building around them
would redraw section 4 or section 7, so the pass stopped before writing `broker` or `remote`.

1. **The broker cannot reach its instance directory.** Section 7 puts the socket at `<instance>/run/broker.sock` and the
   fallback record at `<instance>/run/endpoint`, which the janitor reads (row S14, `fleet/hfsc/janitor.go:107`), and
   `ipc.Listen` takes that directory as `Config.Dir` (`fleet/internal/ipc/listen_unix.go:52`). `hfsc.Store` keeps it in
   the unexported `instDir` (`fleet/hfsc/store.go:63,316`) and section 3 exports no accessor, so `broker.ListenAndServe`
   cannot bind where the janitor looks, and S14's live-shutdown case cannot be built.
2. **The engine has no spool upload.** Section 7's spool profile needs a staging file created `O_CREATE|O_EXCL|O_RDWR`
   with the broker keeping the descriptor, a copy into the store while hashing from that descriptor (T2, T3, T18), and
   twice the size reserved until staging is released (T14). The engine's staging file is opened write-only inside its
   `os.Root` (`fleet/hfsc/upload.go:185`), the staging reservation is internal (`upload.go:181`), and section 4 confines
   every file operation to that `os.Root`. Neither package of P3 can create, reserve or copy the spool file within
   section 4's rules.
3. **How the producer reports an unusable spool path (T13) is unspecified.** Section 6 says the producer "says so before
   writing any byte" and the upload falls back under the same operation key, but no method or `AbortParams.reason`
   carries it, and section 8's `begin` row makes a retry with a changed `profile` an `operation_conflict`.
4. **Section 7's aggregate memory reservation has no number.** Post-auth frames are "checked against an aggregate
   memory reservation before the body is allocated"; neither record gives the bound, nor what a frame over it gets
   (wait, close, or `busy`), and `frame.Codec.Read` allocates right after the ceiling check
   (`fleet/internal/frame/frame.go:93`).

Nothing staged or committed; no push.

### Phase P3, pass 2 (2026-12-22)

Owner rulings this pass executes, 2026-12-22, verbatim: "Export Store.RunDir() (Recommended)", "Engine spool API
(Recommended)", "Abort, then begin again (Recommended)" and "Configurable, no default", on pass 1's open cases 1 to 4.
Tree at start: `main` at `4893ba3` with pass 1's uncommitted work (fleet/hfsc, the 0044 records, the P3 plants file and
the `hfsctest` fixtures) and other streams' work beside it (the 0046 PLAN, `docs/README.md`, the untracked 0056 and
0057 records); none of the other streams' files was edited. `fleet/internal/handshake` was not changed (CSSA CS2 will
extend it).

#### Step 1: re-ground

At `4893ba3` with pass 1's tree: `fleet/hfsc/store.go:63,316` keep the instance directory in the unexported `instDir`;
`fleet/internal/ipc/listen_unix.go:52` joins `Config.Dir` with `run`; `fleet/hfsc/upload.go:185` opens the staging file
`O_WRONLY` and `:181` keeps the staging reservation internal; `fleet/internal/frame/frame.go:93` allocates the body right
after the ceiling check. Each holds as pass 1's open cases cite it. `fleet/hfsc/broker` and `fleet/hfsc/remote` do not
exist.

#### Step 2: the rulings, records first

MADR record pass 13 adds rows G18 to G21 (decided), amends section 3 (`RunDir`, `CreateSpool`, `Spool`), section 6's
fallback sentence, section 7 (where `ListenAndServe` binds, `FrameMemory`, the spool profile on the engine API) and
annotates T13; this PLAN's map, P3's rows and P3's files carry them (the amendment at the top, the dated note in P3's
Files). Then tests, each seen red before its code:

| Rows | Tests | Red |
| :--- | :--- | :--- |
| G18, G19, T2, T3, T14, T18 | `TestRunDir` (`fleet/hfsc/rundir_test.go`); `TestCreateSpoolConfined`, `TestSpoolCopyVerifies`, `TestSpoolLateWriteIgnored`, `TestSpoolDoubleReservation`, `TestSpoolPathSwapIgnored` (`fleet/hfsc/spool_test.go`) | build failure on the pass-1 tree: `hfsc/spool_test.go:80:15: s.CreateSpool undefined (type *Store has no field or method CreateSpool)`, `hfsc/spool_test.go:85:42: s.RunDir undefined` |
| T1, T4 to T7, T9 (`TestNewestSessionWins`), T16, W5, W6, A3, A4, A12, G2, A13, A14, A16, G15 (broker half), G20, G21, S14 (live) | `fleet/hfsc/broker/broker_test.go`, `grant_state_test.go`, `listen_unix_test.go` | build failure on a scratch copy without pass 2's broker sources: `hfsc/broker/helpers_test.go:84:9: undefined: Server`, `hfsc/broker/broker_test.go:26:22: undefined: plan` |
| T9 (`TestUncertainBrokerAliveAndRestarted`, `TestClientFailureMapping`), T10, T13 | `fleet/hfsc/remote/remote_test.go`, `spool_test.go` | build failure on the same scratch copy: `no non-test Go files in …/fleet/hfsc/broker` |

Built: `(*Store).RunDir` (`store.go`); `CreateSpool` and `Spool` (new `spool.go`; `upload.go` gains `admitTimes`,
`writeLocked` and the spool's clean-up on every abort path); `broker` (`New`, `Serve`, `ListenAndServe`, `Shutdown`,
`Close`, `ErrServerClosed`, `Endpoint`; `Mint`, `RevokeGrant`, `GrantSpec`, `Grant`; the A.6 handshake on
`fleet/internal/handshake`'s `Machine`, the session count moved only in `authenticate` after a verified proof, newest
session wins; section 8's method table with `attach` and `route` `-32601`; the frame plan; the five idempotency scopes;
`FrameMemory`); `remote` (`Dial`, `Client` implementing `hfsc.Ingester`, `hfsc.Opener` and `io.Closer`, T13's fallback in
`Create`). Green on this macOS machine: `GOWORK=off go test -count=1 . ./hfsc/...`, exit 0.

#### Builder's calls (no row decides them; for the owner to confirm or overrule)

1. **G21, a frame that does not fit** (marked in G21's cell): longer than `FrameMemory` itself, the connection closes
   before any body byte is read; fitting but short of free memory, it waits for a release, bounded by section 7's
   30-second no-progress deadline and by shutdown, then the connection closes.
2. **A4's other grant limits:** a `begin` whose class is not among the grant's classes is `media_type`; one past the
   grant's `MaxObjects` is `quota_exceeded`; the byte ceiling counts the declared size at `begin` and counted bytes past
   it at `write`, and an aborted allocation gives its charge back.
3. **Broker API beyond section 7's names:** `Options` holds `Namespace`, `Policies` (nil means `hfsc.DefaultPolicies()`;
   the host passes the overrides it gave the Store), `FrameMemory`, `Link` (sets the receipt's URI and `ReadMax`, P5's
   job), `OnListen`, `Logger` and `Clock`; `Endpoint()` returns the bound address for `MCP_HFSC_ENDPOINT`.
4. **Wire details:** a receipt's `uploadId` is the broker's (the one `begin` returned), not the engine's; a malformed
   post-authentication envelope closes the connection (no `-32700`); a `spool` profile request the plan does not send
   to spool gets `jsonrpc` with no `spoolPath`.
5. **`remote`:** one request at a time per session (no pipelining under `window`); `IngestFrom` with a `SourceKey` makes
   its own transfer (single-flight is the engine's); `Ingest` refuses a `SourceKey` as the engine does.

*Owner rulings, 2026-12-22 (record pass 14), verbatim: calls 1 "Confirm as built (Recommended)"; calls 2 to 5 "Confirm all
(Recommended)". Recorded in the MADR as G21 (confirmed in its cell) and G22 to G25. Pinning tests, as the MADR's rows
state: calls 1 and 2's byte ceiling are pinned; `media_type`, `quota_exceeded`, the receipt's `uploadId`, the malformed
envelope, `Policies`, `Link`, `Endpoint()` and `remote`'s ordering have no pinning test yet (open for the owner).*

#### Deviations (2026-12-22)

1. **T3's plant.** The map's plant, "the broker copies from the path after commit, not from its own descriptor",
   cannot change a committed byte: any copy made at commit precedes a late write. The plant built breaks T3's outcome
   directly: the copy skipped, so the object is the spool file's own inode (commit links the spool file); a late write
   through the producer's kept handle then changes the object. It runs on Linux and macOS (Windows has no kept-handle
   leg; the path is gone after commit). T18's plant covers "copies from the path".
2. **T5's plant.** "Different bytes at an accepted offset overwrite it" cannot be planted against an append-only
   staging file; the plant accepts the changed part in place of `integrity_failure`.
3. **T13's plant.** Built as its "under a new operation key" half; "after the first byte" cannot happen when the
   producer cannot open the path, which is the case T13 is.
4. **`fleet/boundary_test.go` not edited.** L3's scope is `fleet/hfsc/...` by prefix (`fleet/boundary_test.go:232-239`),
   so `broker` and `remote` are covered as they stand; P3's Files line is annotated.
5. **`TestSpoolPathSwapIgnored` on Windows.** The first native run failed at the test's own swap step:
   `rename … .spool: Access is denied` (Windows refuses a rename over a file the engine holds open). The Windows leg now
   swaps by removing the path and creating a new file there; it fails, never skips, if either step is refused. Rerun
   natively: PASS.

6. **`TestUncertainBrokerAliveAndRestarted` under the race repeat.** One of 50 runs failed: `Status &{State:receiving … NextOffset:5000 …}, want the committed receipt`. The test's connection wrapper closed the connection once the commit frame had been read, not handled; when the reconnect's `status` won, the new session fenced the old one and the late commit was refused as stale, which is section 7's rule, not a fault. The wrapper now reads and discards the broker's reply before closing, so the row's case, a commit done and its reply lost, holds every time. No product code changed. The race repeat and the three `remote` plants were rerun on it (above).

#### Plants (`scripts/plants/0044-p3.json`, 39 cases)

Pass 1's 7 and 32 new: one per plant of T1, T2, T3, T4, T5, T6, T7, T9 (two), T10, T13, T14, T16, T18, W5, W6, A3 (two),
A4, A12 (two), G2, A13, A14, A16, G15's broker half, G18, G19, G20, G21 (two) and S14's live case. S14's and T3's carry
`goos` Linux and macOS. `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0044-p3.json` on
the Linux machine: exit 0, `39/39 plants caught`, each case printing `CAUGHT … --- FAIL: <its test>`.

#### Runs by host

Every line runs in `fleet/` with `GOWORK=off`. Packages changed: `hfsc`, `hfsc/broker`, `hfsc/remote`; the fleet root
package carries L1's and L3's gates.

| Gate | Host | Result |
| :--- | :--- | :--- |
| `gofmt -l hfsc`; `go vet ./hfsc/... .` for darwin, `GOOS=windows`, `GOOS=linux CGO_ENABLED=0` | this macOS machine | empty; exit 0 each |
| `golangci-lint run -c ../.golangci.yml ./hfsc/... .` for darwin, linux, windows | this macOS machine | first run: 25 findings (errcheck on `_ =` clean-ups, one errorlint, two goconst, one revive confusing-naming, two unused test helpers, one staticcheck); fixed with a `discard` helper per package as `hfsc` has, `errors.Is`, constants, `transfer` for `ingest`; final tree: exit 0, `0 issues.` each |
| `go test -count=1 . ./hfsc/...` | this macOS machine | exit 0 (T13 native here) |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v . ./hfsc/...` (K4) | the second Windows laptop, native | fleet, `broker`, `remote` (T13 PASS), `wire` ok; `hfsc` FAIL on `TestSpoolPathSwapIgnored`'s swap step (deviation 5); after the test fix, `go -C fleet test -count=1 -v ./hfsc` there: exit 0 |
| the plants, above | the Linux machine | exit 0, 39/39 caught |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 . ./hfsc/...` | the Linux machine | exit 0: the root package, `hfsc`, `broker`, `remote` (T13 native here), `wire` ok; no race reported |
| the race repeat for new concurrency: `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 ./hfsc/broker ./hfsc/remote` | the Linux machine | `broker` ok; `remote` FAIL 1 of 50, `TestUncertainBrokerAliveAndRestarted` (deviation 6); after the test fix, `-race -count=50 ./hfsc/remote` with `GOMAXPROCS=2`: exit 0 |
| the three `remote` plants again, on the fixed test (`python3 scripts/plant.py` on a subset file) | this macOS machine | exit 0, 3/3 caught |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0, 12 ok |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0 each; markdownlint: no issue in either 0044 record (the run exits 1 on the untracked 0056 PLAN only, another stream's file) |

Not run, and why: a full-module suite on every host (the coordinator's pre-push run). Not built (follow-ups): section
7's 30-second no-progress read deadline on an idle post-authentication session (no P3 row tests it; G21's wait uses the
same bound); per-grant `Limits.maxPartBytes` below 1 MiB.

Nothing staged or committed; no push.

### Phase P3, pass 3 (2026-12-22): stopped at a mismatch, no code edits

#### Deviation entry: a third pass on P3 (2026-12-22)

Found: after record pass 14, several of rows G22 to G25's confirmed behaviours have no pinning test (the rows' cells say
so). A third build pass on one phase is a deviation. Owner ruling, 2026-12-22, verbatim: "Pass 3: add the tests
(Recommended)": one test, and one plant on a scratch copy, for each untested behaviour: G22's `media_type` refusal,
`quota_exceeded` refusal and charge given back on abort; G23's `Policies` nil default, `Link` and `Endpoint()`; G24's
receipt `uploadId` and malformed envelope; G25's one request at a time and `IngestFrom` with a `SourceKey`. Each test is
written against the behaviour as built and confirmed; a test that shows the built behaviour differs from its confirmed
row stops the pass. No product code is in this pass's scope. No file is added to P3's Files by the ruling beyond new
`_test.go` files in `fleet/hfsc/broker` and `fleet/hfsc/remote`.

#### What ran

The tests were drafted and run first in a scratch copy of `fleet/` (the pass 3 scratch directory `hfsc-p3c/`), `GOWORK=off
go test` on this macOS machine; the tree was not written. Drafted, and passing against the built code: G22
`TestGrantClassAndObjectLimits`, `TestAbortReturnsCharge`; G23 `TestDefaultPolicies` (nil `Policies` gives each default
class's deadline to `Mint` and `begin`; a given list is used), `TestLinkSetsReceipt`, `TestEndpointReportsBinding`; G24
`TestReceiptCarriesBrokerUploadID` (both profiles), `TestMalformedEnvelopeCloses` (nine malformed envelopes); G25
`TestOneRequestAtATime`. No plant was run and nothing went to another host: the pass stopped first.

#### Stopped: two results for the owner

1. **G23, the policies the host passes (mismatch with the confirmed row).** The confirmed call reads "`Policies` (nil
   means `hfsc.DefaultPolicies()`; the host passes the overrides it gave the Store)". `hfsc.Options.Policies` are
   overrides that `mergePolicies` lays over the defaults (`fleet/hfsc/policy.go:61`, `fleet/hfsc/types.go:225-226`), but
   `broker.New` uses a non-nil list as the whole set (`fleet/hfsc/broker/server.go:83-92`), and the Store exposes no
   merged list. A scratch probe gave the Store and the broker the same one override (image, deadline 3 minutes): the
   image grant's expiry was 3 minutes, and `Mint` for `ClassText`, a class the override leaves at its default, failed
   `hfsc: invalid argument: grant class`; `text/plain` is not in the broker's type map, so its `begin` would be
   `media_type`. Not pre-existing in any committed code (the broker is P3 pass 2's, uncommitted).
2. **Row S6 under concurrency (an engine finding, outside P3's rows).** Two uploads of the same bytes committed at once
   on one Store: one commit fails `integrity_failure`, 20 of 20 rounds straight on the engine and 10 of 10 through the
   broker and `remote`. `place` links the staging file to the object path, then writes the digest's `.parts` record
   (`fleet/hfsc/upload.go:720-746`); a second committer whose link meets the existing object goes to `sameObject`
   (`:757-771`), which reads a `.parts` record not yet written and refuses. S6 ("same digest committed twice in one
   instance: one object file, two publications") is pinned by `TestDedupTwoPublications`, which commits one after the
   other. It surfaced in G25's `IngestFrom` test, where two calls with one `SourceKey` read the same bytes at once.
   Pre-existing: `place` and `sameObject` are P1's, unchanged at HEAD (line numbers above are the working tree's).

Nothing staged or committed; no push.

### Phase P3, pass 4 (2026-12-22)

#### Deviation entry: a fourth pass on P3 (2026-12-22)

Found: pass 3 stopped on two results (above): G23's confirmed `Policies` call does not match the code, and row S6
fails under concurrency in P1's engine. A fourth build pass on one phase is a deviation; the owner ruled it one.
Owner rulings, 2026-12-22, verbatim:

1. On G23: "Broker reads the Store's policies (Recommended)". The engine gains `(*Store).Policies()`, the merged policy
   set; the broker reads it, and `broker.Options.Policies` is dropped. G23 and MADR section 3 are amended (MADR record
   pass 15).
2. On S6 under concurrency: "Fix in the engine (Recommended)". The fix is in P1's code, so it is recorded as a dated P1
   amendment (MADR row S18, added; the P1 note in Phase P1), with a concurrent test directly on the engine and one
   through `broker` and `remote`, a plant that restores the race, and the race repeat (`GOMAXPROCS=2 -race -count=50`)
   on the Linux machine.

Then pass 3's drafted tests land in the tree with their plants: G22 `TestGrantClassAndObjectLimits`,
`TestAbortReturnsCharge`; G23 `TestDefaultPolicies` (as amended for ruling 1), `TestLinkSetsReceipt`,
`TestEndpointReportsBinding`; G24 `TestReceiptCarriesBrokerUploadID`, `TestMalformedEnvelopeCloses`; G25
`TestOneRequestAtATime`, `TestIngestFromSourceKeyOwnTransfer` (same bytes, now that the engine is fixed). Files added
to the phase's scope by the rulings: `fleet/hfsc/store.go` (`Policies`, the per-digest place lock and its seams),
`fleet/hfsc/upload.go` (`place`), a new engine test file, `fleet/hfsc/broker/server.go`, and
`scripts/plants/0044-p1.json` (the engine plant).

#### Step 1: records

MADR record pass 15 (section 3's `Policies`; G23's outcome amended; G22 to G25's test cells; S6 annotated; S18 added;
the dated amendment with its P1 amendment); this PLAN's record pass 15 amendment, the map rows S18 and G22 to G25,
Phase P1's dated amendment, and P3's rows and file note. Written before any code.

#### Step 2: S18, the engine fix

Choice: **serialize `place` per digest**, not "`.parts` readable before the link". Writing `.parts` first would rewrite
the `.parts` of an object that already exists and may be under read (a deduplicating commit), and a crash between the
two writes would leave a `.parts` with no object, a state row S7's recovery does not name; the lock keeps step 4's
order and every on-disk state S7 and S15 pin, and commits of other digests never wait on it (the reasons are in S18's
cell). Built: `placeLock` and `(*Store).lockPlace` in `fleet/hfsc/upload.go`, taken at the top of `place` and released
after the directory sync; `Store.placeMu` and `placing` in `fleet/hfsc/store.go`; seams `hooks.placeLinked` (after the
link decision, before `.parts`) and `hooks.placeWait` (a committer about to wait for its digest's lock).

| Test | Red (scratch copy, the lock removed: the pre-fix `place`) | Green (tree) |
| :--- | :--- | :--- |
| `TestDedupConcurrentCommits` (`fleet/hfsc/place_test.go`) | exit 1: `place_test.go:66: second Commit of the same bytes, made while the first was placing: hfsc: commit: code 2005: hfsc: integrity failure` | PASS |
| `TestConcurrentSameBytesOverBroker` (`fleet/hfsc/remote/dedup_test.go`) | exit 1: `dedup_test.go:56: round 0: commit 1 of the same bytes at once: hfsc: hfsc.commit: code 2005: hfsc wire: code 2005: integrity_failure` | PASS, 10 rounds |

`TestDedupTwoPublications` (S6) still passes. Pass 3's probes are the same red on the unmodified engine: 20 of 20
rounds directly, 10 of 10 through the broker (`hfsc-p3c/probe-engine-same.log`, `probe-ingestfrom-x10.log`).

#### Step 3: G23, the Store's policies

`(*Store).Policies()` (`fleet/hfsc/store.go`) returns copies of the merged set in `DefaultPolicies()`'s class order;
`broker.New` ranges over `store.Policies()`; `broker.Options.Policies` is deleted (no other caller in `fleet/`).
`TestDefaultPolicies` is pass 3's draft amended per the ruling: a Store with no overrides, every default class and
type at its default deadline; a Store given one image override (deadline 3 minutes), the image class at 3 minutes and
every other class, text included, accepted at its default. A helper `newEnvWith` (`broker/helpers_test.go`) passes
Store options. Red: the plant restoring the whole-set behaviour (the broker sees only the overridden classes), below.

#### Step 4: pass 3's tests landed

`fleet/hfsc/broker/confirmed_test.go` (G22 `TestGrantClassAndObjectLimits`, `TestAbortReturnsCharge`; G23
`TestDefaultPolicies` as amended, `TestLinkSetsReceipt`, `TestEndpointReportsBinding`; G24
`TestReceiptCarriesBrokerUploadID`, `TestMalformedEnvelopeCloses`) and `fleet/hfsc/remote/confirmed_test.go` (G25
`TestOneRequestAtATime`, `TestIngestFromSourceKeyOwnTransfer`, same bytes in both calls), copied from pass 3's scratch;
only `TestDefaultPolicies` changed. Green on this macOS machine: `GOWORK=off go test -count=1 ./hfsc/...`, exit 0, each
new test `--- PASS`.

#### Plants

13 new cases: `scripts/plants/0044-p1.json` gains one (S18 direct; 60 cases), `scripts/plants/0044-p3.json` twelve (S18
through broker and remote; G22 ×3; G23 ×4; G24 ×2; G25 ×2; 51 cases), as the map lists. Each was first run alone on
the Linux machine (`run-on-host --need linux --no-wsl --extra <subset> -- sh -c 'python3 scripts/plant.py
"$DEV_HOST_EXTRAS/p3d-new.json"'`): exit 0, `13/13 plants caught`, each `CAUGHT … --- FAIL: <its test>`.

#### Runs by host

Every line runs in `fleet/` with `GOWORK=off` on the final tree. Packages changed: `hfsc`, `hfsc/broker`, `hfsc/remote`.

| Gate | Host | Result |
| :--- | :--- | :--- |
| `gofmt -l hfsc boundary_test.go`; `go vet ./hfsc/... .` for darwin, `GOOS=windows`, `GOOS=linux CGO_ENABLED=0` | this macOS machine | empty; exit 0 each |
| `CGO_ENABLED=0 golangci-lint run -c ../.golangci.yml ./hfsc/... .` for darwin, linux, windows | this macOS machine | exit 0, `0 issues.` each |
| `go test -count=1 ./hfsc/...` | this macOS machine | exit 0 |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v . ./hfsc/...` | the first Windows laptop, native | exit 0: fleet, `hfsc`, `broker`, `remote`, `wire` ok; the eleven new tests `--- PASS` |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 . ./hfsc/...` | the Linux machine | exit 0: all five packages ok; no race reported |
| race repeat: `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestDedupConcurrentCommits\|TestDedupTwoPublications\|TestConcurrentSameBytesOverBroker\|TestIngestFromSourceKeyOwnTransfer\|TestOneRequestAtATime\|TestEndpointReportsBinding\|TestMalformedEnvelopeCloses)$' ./hfsc ./hfsc/broker ./hfsc/remote` | the Linux machine | exit 0, 51 s: `hfsc`, `broker`, `remote` ok |
| `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0044-p1.json` | the Linux machine | exit 0, `57/57 plants caught, 3 skipped (goos)` (the three L5 Windows cases) |
| the three L5 cases (`goos` windows) of `0044-p1.json`, as a subset: `run-on-host --need windows --extra <subset> -- sh -c 'python scripts/plant.py …'` | the second Windows laptop, native | exit 0, `3/3 plants caught` (`--- FAIL: TestWindowsNative`) |
| `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0044-p3.json` | the Linux machine | exit 0, `51/51 plants caught` (S14's and T3's `goos` Linux and macOS run here) |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0, 12 ok |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0; no issue in either 0044 record (the run exits 1 on two issues in the untracked 0056 PLAN, another stream's file) |

A first P1 plant run queued on this macOS machine behind another stream's long job was stopped while still queued,
before it ran (its ticket left the queue), and the run went to the Linux machine instead.

Not run, and why: a full-module suite on every host (the coordinator's pre-push run); the Mac half of the repeat-race
rule (the brief put the race repeat on the Linux machine). `docs/README.md`: its two 0044 rows are given as a patch
against `HEAD` in the pass 4 scratch directory, not applied to the working-tree file.

Nothing staged or committed; no push.

### Phase P3, pass 5 (2026-12-22)

#### Deviation entry: a fifth pass on P3 (2026-12-22)

Found: the full code review of P3 passes 1 to 4 returned FIX REQUIRED. Three bugs against decided rows, each shown by a
scratch probe (the review's scratch directory, `probe1.log` to `probe3.log`): (1) critical, row A4: a spool upload of
unknown size is never charged against the grant's `MaxBytes`; 5,000 bytes committed under a 1,000-byte grant
(`fleet/hfsc/broker/methods.go:210,218,366-367`); (2) a `remote` upload that fails on the producer's side never sends
`hfsc.abort`, so the broker keeps its staging reservation (200,000,000 bytes per unknown-size upload in the probe), its
upload slot and its operation key until the grant is revoked (`fleet/hfsc/remote/upload.go:104-115,236,270`); (3)
after authentication the broker clears the read deadline and never re-arms it, so a peer stalled mid-body holds frame
memory and, with `FrameMemory` set, starves every other session (`fleet/hfsc/broker/conn.go:95,198-202`; section 7's
"No progress: 30 seconds"). Two minor issues against rows: (4) on Windows, `drop` ignores the spool file's remove
error, so a file a producer still holds without `FILE_SHARE_DELETE` stays in `staging/`, uncounted
(`fleet/hfsc/spool.go:77-84`); (5) the spool copy ignores its context and runs under the grant's mutex, so
`RevokeGrant` and `Shutdown` wait behind it (`fleet/hfsc/spool.go:125-145`, `fleet/hfsc/broker/methods.go:366`). And two
open questions: (6) T3's Windows leg has no plant (its plant is `goos` Linux and macOS); (7) `remote`'s `Status`
reconnects only when its connection is already known lost (`fleet/hfsc/remote/client.go:264-285`). None is
pre-existing in committed code: every cited file is P3's, uncommitted, except `spool.go`'s callers in P1's engine. A
fifth build pass on one phase is a deviation; the owner ruled it one. Owner rulings, 2026-12-22, verbatim:

1. On (1) to (5): "Pass 5: all five (Recommended)".
2. On (6) and (7): "Windows plant + reconnect (Recommended)".

Recorded as MADR record pass 16: rows G26 (1), G27 (2), G28 (3), G29 (4), G30 (5) and G31 (7) added, decided; rows A4,
T3 (6) and T9 annotated; section 3 and section 7 notes. Each row names its test and plant. Files added to the phase's
scope by the rulings: `fleet/hfsc/store.go` and `fleet/hfsc/persist.go` (G29's count and its sweep retry, P1's
files), `fleet/hfsc/spool.go` (G29, G30), the new `fleet/hfsc/spool_windows_test.go` (G29), `fleet/hfsc/spool_test.go`
(G30), `fleet/hfsc/broker/{conn,methods,server}.go`, `fleet/hfsc/broker/broker_test.go` (G26's leg of
`TestGrantCeiling`), the new `fleet/hfsc/broker/review_test.go` (G28, G30),
`fleet/hfsc/remote/{upload,client}.go`, the new `fleet/hfsc/remote/review_test.go` (G27, G31), and
`scripts/plants/0044-p3.json`.

#### Step 1: records

MADR record pass 16 (rows G26 to G31; A4, T3 and T9 annotated; notes in sections 3 and 7; the dated amendment;
`consulted`); this PLAN's record pass 16 amendment, the map rows G26 to G31 with A4, T3 and T9 annotated, P3's rows
and its file note, and the deviation entry above. Written before any code. The cited lines were re-grounded first in
P3's working tree: `broker/methods.go:210` (the ceiling at `begin`), `:218` (`charged: size`), `:366-367` (the spool
commit with `context.Background()`); `broker/conn.go:95` (the deadline cleared) and `:198-202` (the body read);
`remote/upload.go:104-115` (`fail`), `:236` (`Abort` returning when not receiving), `:270` (`transfer`'s abort);
`remote/client.go:264-285` (`Status`); `spool.go:77-84` (`drop`) and `:125-145` (`copyLocked`). Each matched the review.

#### Step 2: the fixes, each test seen red first

The tests were written first and run against the unfixed tree on this macOS machine (`GOWORK=off go test -count=1 -v`;
the seams `noProgress` and `spoolCommitting` were added first, with no behaviour, so the tests compiled); G29's test
is Windows-only, so its red is its plant on the Windows laptop.

| Row | Test | Red | Fix | Green |
| :--- | :--- | :--- | :--- | :--- |
| G26 | `TestGrantCeiling`, spool leg | `broker_test.go:300: spool: 5,000 bytes under a 1,000-byte grant: error <nil>, want code 2010` | `commit` charges `size` past the allocation's charge before `Spool.Commit`; over the ceiling, `dropLocked` and `too_large` (`broker/methods.go`) | PASS |
| G27 | `TestFailedIngestAbortsAtBroker` | `review_test.go:44: application/octet-stream: after the failed Ingest the broker still holds staging 200000000, uploads 1` (and `text/plain`: 400000000, 2) | `upload.open`, true from `begin` until a commit succeeds or `hfsc.abort` is sent; `Abort` sends it once whatever the local state; after a local failure its reply is not returned (`remote/upload.go`) | PASS |
| G28 | `TestStalledBodyClosed` | `review_test.go:33: a request behind the stalled frame: error hfsc wire: code -1: connection closed, want code 2003` (10.02 s) | `readFrame` sets a `noProgress` read deadline after the reservation and clears it after the body (`broker/conn.go`); `Server.noProgress` set to the 30 s constant by `New` (`broker/server.go`) | PASS, 0.84 s |
| G29 | `TestSpoolHeldByProducerCounted` (Windows) | its plant (the pre-fix `drop`), native Windows: `spool_windows_test.go:56: after Abort: staging = 0, want the held file's 5000 bytes counted`; the file was still present, so the producer's handle did block the remove | `drop` reads the size through the engine's descriptor and calls `removeSpool`, which counts a file it cannot delete in `staging` under `Store.spoolsLeft`; `sweep` calls `retrySpools` (`spool.go`, `store.go`, `persist.go`) | PASS, native Windows |
| G30 | `TestSpoolCommitHonoursContext` | `spool_test.go:226: Commit with its context cancelled during the copy = hfsc: commit: code 2008: hfsc: outcome uncertain, want context.Canceled` (the copy ran to the end and committed) | `copyLocked(ctx)` checks the context before each read (`spool.go`) | PASS |
| G30 | `TestRevokeDuringSpoolCommit` | `review_test.go:76: RevokeGrant did not return while a spool commit was in progress`; `review_test.go:58: the spool commit's context was not cancelled by RevokeGrant` | `conn.ctx`, cancelled by `close`; `commit` passes it to `Spool.Commit` (`broker/conn.go`, `broker/methods.go`) | PASS |
| G31 | `TestStatusReconnectsAfterBrokerClose` | `review_test.go:81: Status after the broker closed the session = hfsc: status: code 2003: hfsc: unavailable, want it resolved after one reconnect` | `Status` reconnects once (`Client.reconnect`, T9's `commitSent` rule) and resends when `status` meets a lost connection it did not reconnect for, unless the context has ended (`remote/client.go`) | PASS |

T3's Windows plant (ruling 2) needed no code: the case is in `scripts/plants/0044-p3.json`, below.

#### Builder's calls inside the rulings (each recorded in its row, with the reason)

1. G26: the charge is the commit's `size`, taken before `Spool.Commit` is called. `Spool.Commit` refuses unless the
   bytes it counts (`u.n`) equal `size`, so whenever a receipt can result the charge is `u.n`; charging first means a
   commit over the ceiling copies nothing. No engine API change.
2. G28: one deadline per body, set after the reservation and cleared after the body, rather than re-armed on each
   read; the wait for a frame's first byte stays unbounded.
3. G29: of the ruling's two choices, count and leave, with the remove retried by every sweep (reason in the row).
4. G30: of the ruling's two choices, the copy honours its context (reason in the row).
5. G31: the retry is skipped when the context has already ended, so a cancelled `Status` is not turned into a
   reconnect.

#### Deviations inside the pass (2026-12-22)

1. **G21's existing plant re-anchored.** The full P3 plant run reported `FAIL G21 the frame-memory reservation taken
   after the body is read: anchor occurs 0 times in fleet/hfsc/broker/conn.go`: G28's deadline lines now sit between
   the reservation and the body read. The case's anchor was widened to cover them; its replacement, and so its defect,
   is unchanged. Replayed in a scratch copy it FAILs as before (`broker_test.go:542: the broker read 65537 body bytes
   of a frame over the reservation`), and the rerun caught it.
2. **`TestStatusReconnectsAfterBrokerClose` failed its cleanup on native Windows** (first run): its assertions passed,
   then `TempDir RemoveAll cleanup: unlinkat …\staging\<id>.spool: The process cannot access the file because it is
   being used by another process`. A `text/plain` upload of unknown size takes the spool profile, and the test never
   closed it, so the client's own spool handle kept the file (row G29's case, in the test). The test now closes the
   upload before its temporary directory is removed; it asserts nothing less. Rerun green on Windows.
3. **`nilerr` on G27's branch.** `golangci-lint` flagged `return nil` under `if u.err != nil` in `Abort`; the branch
   now discards the abort's reply and returns `err` set to nil, with the reason in a comment, the outcome G27 decides.

#### Plants

Ten new cases in `scripts/plants/0044-p3.json` (61 cases): G26; G27; G28 ×2 (the body deadline not set; the deadline
set before the length read and never cleared); G29 (`goos` windows); G30 ×3 (the copy ignoring its context, once per
test; the broker passing `context.Background()`); G31; T3's Windows leg (`goos` windows: the spool file left at its
path). Each was replayed in a scratch copy to see its failure (`hfsc-p3e/plants-shape-mac.log`,
`plants-shape-windows.log`), every one on its own assertion: G28's second plant fails `a request after an idle wait`,
G30's broker plants fail on `Objects:1 Publications:1`, T3's Windows plant on `the spool path still opened after
Commit`. The new subset alone on the Linux machine: exit 0, `8/8 plants caught, 2 skipped (goos)`.

#### Runs by host

Every line runs in `fleet/` with `GOWORK=off` on the final tree. Packages changed: `hfsc`, `hfsc/broker`, `hfsc/remote`.

| Gate | Host | Result |
| :--- | :--- | :--- |
| `gofmt -l hfsc boundary_test.go`; `go vet ./hfsc/... .` for `GOOS` darwin, linux, windows (`CGO_ENABLED=0`) | this macOS machine | empty; exit 0 each |
| `CGO_ENABLED=0 golangci-lint run -c ../.golangci.yml ./hfsc/... .` for darwin, linux, windows | this macOS machine | exit 0, `0 issues.` each |
| `go test -count=1 ./hfsc/...` | this macOS machine | exit 0: `hfsc`, `broker`, `remote`, `wire` ok |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v . ./hfsc/...` | the first Windows laptop, native | exit 0: fleet, `hfsc`, `broker`, `remote`, `wire` ok; the seven pass 5 tests and `TestSpoolLateWriteIgnored` `--- PASS` (first run: exit 1, deviation 2) |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 . ./hfsc/...` | the Linux machine | exit 0: all five packages ok; no race reported |
| race repeat: `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestStalledBodyClosed\|TestRevokeDuringSpoolCommit\|TestStatusReconnectsAfterBrokerClose\|TestFailedIngestAbortsAtBroker\|TestSpoolCommitHonoursContext\|TestGrantCeiling\|TestFrameMemoryReservation\|TestNewestSessionWins\|TestGrantRevokedAtCallEnd\|TestUncertainBrokerAliveAndRestarted)$' ./hfsc ./hfsc/broker ./hfsc/remote` | the Linux machine | exit 0, 80 s: `hfsc`, `broker`, `remote` ok; after deviation 2's test edit, `TestStatusReconnectsAfterBrokerClose` and `TestFailedIngestAbortsAtBroker` repeated again at `-count=50`: exit 0 |
| `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0044-p1.json` | the Linux machine | exit 0, `57/57 plants caught, 3 skipped (goos)` |
| `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0044-p3.json` | the Linux machine | exit 0, `59/59 plants caught, 2 skipped (goos)` (first run: `58/59`, deviation 1) |
| the `goos` windows cases of both files (P1's three L5, P3's G29 and T3), as one subset: `run-on-host --need windows --extra <subset> -- sh -c 'python scripts/plant.py …'` | the first Windows laptop, native | exit 0, `5/5 plants caught` |
| `python3 scripts/plant.py <file> --union <Linux log> <Windows log>` for each file | this macOS machine | exit 0: `60/60 plants caught across 2 logs` (P1), `61/61 plants caught across 2 logs` (P3) |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0, 12 ok |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0; no issue in either 0044 record (the run exits 1 on two issues in the untracked 0056 PLAN, another stream's file) |

Not run, and why: a full-module suite on every host (the coordinator's pre-push run); the macOS half of the
repeat-race rule (the brief put the race repeat on the Linux machine); T13's native run on every host (no T13 code
changed; `TestSpoolFallbackBeforeFirstByte` passed in the Windows and macOS package runs above). `docs/README.md`: its
two 0044 rows are given as a patch against `HEAD` in the pass 5 scratch directory, not applied to the working-tree
file.

Nothing staged or committed; no push.

### Phase P3, pass 6 (2026-12-22)

#### Deviation entry: a sixth pass on P3 (2026-12-22)

Found: the delta review of pass 5 returned FIX REQUIRED on a critical bug that pass 5 itself introduced. To make the
spool copy stop on cancellation (row G30), pass 5 passes the session's context through the whole of `Spool.Commit`
(`fleet/hfsc/broker/methods.go:383`). When that context ends after the copy, the engine still runs the commit as one
unit and, the context having ended, returns `ErrUncertain` (row T17) with the object published. The broker's error
branch (`fleet/hfsc/broker/methods.go:394-399`, `if !errors.Is(err, hfsc.ErrInvalid) { g.dropLocked(a) }`) treats that
as an abort: `dropLocked` (`fleet/hfsc/broker/grant.go:201-210`) refunds the charge and frees the key, and the
publication never joins the grant's publications. The review's scratch probe, which ended the session at the engine's
`linked` step by authenticating a second session of the grant: two objects, 2,000 bytes, committed under a 1,000-byte
grant, and `status` of the first key answered `unavailable`. One minor finding with it: `Client.reconnect`
(`fleet/hfsc/remote/client.go:300-307`, pass 5's) does not check whether another caller has already restored `c.nc`, so a
concurrent caller's fresh session can be replaced. Neither is pre-existing in committed code: both cited files are P3's,
uncommitted. A sixth build pass on one phase is a deviation; the owner ruled it one. Owner ruling, 2026-12-22,
verbatim: "Pass 6: fix it (Recommended)".

Recorded as MADR record pass 17: rows G32 (the uncertain spool commit) and G33 (`reconnect`'s re-check) added, decided;
rows T17 and G30 annotated. Each row names its test and plant. Files added to the phase's scope by the ruling: none
new; `fleet/hfsc/broker/methods.go`, `fleet/hfsc/broker/review_test.go`, `fleet/hfsc/remote/client.go`,
`fleet/hfsc/remote/review_test.go` and `scripts/plants/0044-p3.json` are pass 5's files, edited again.

#### Step 1: records

MADR record pass 17 (rows G32 and G33; T17 and G30 annotated; the state table's dated note; the dated amendment;
`consulted`); this PLAN's record pass 17 amendment, the map rows G32 and G33 with T17 and G30 annotated, P3's rows and
its file note, and the deviation entry above. Written before any code. The cited lines were re-grounded first in P3's
working tree: `broker/methods.go:383` (`a.sp.Commit(c.ctx, …)`), `:394-399` (the error branch's `dropLocked`);
`broker/grant.go:201-210` (`dropLocked`: `g.used -= a.charged`, the key deleted); `remote/client.go:300-307`
(`reconnect`); `spool.go:158-165` (`Spool.Commit` returning `ErrUncertain` once `commit` succeeded with its context
ended). Each matched the review.

#### Step 2: the fixes, each test seen red first

The tests were written first and run against the unfixed tree on this macOS machine (`GOWORK=off go test -count=1 -v`;
G33's seam, `Client.reconnecting`, was added first with no behaviour, so the test compiled).

| Row | Test | Red | Fix | Green |
| :--- | :--- | :--- | :--- | :--- |
| G32 | `TestUncertainSpoolCommitKeepsCharge` | `review_test.go:170: after the uncertain commit the grant is charged 0 bytes, want 1000`; `review_test.go:172: status of the first key: hfsc wire: code 2003: unavailable` (the probe's finding) | on `ErrUncertain` from the commit, no `dropLocked`: `Store.Status` under the operation key with `context.Background()`; when `committed` with a receipt, `committedLocked` records it as a returned receipt would be (`Link`, the broker's upload ID, the publication made the grant's); the call returns the engine's error (`broker/methods.go`) | PASS |
| G33 | `TestConcurrentStatusReconnectsOnce` | `review_test.go:153: the client dialled 2 times after the broker closed its session, want 1` | `reconnect` returns at once when `c.nc` is no longer nil under the lock (`remote/client.go`) | PASS |

The test's first draft read `Usage` as soon as the first session's commit returned and failed on
`Objects:0 … Uploads:1`: the client saw its connection close at once, before the broker's commit had finished. The
test now asks `status` first, which takes the grant's lock and so is answered only after the broker's commit has
returned; the assertions are unchanged. The red above is that version's.

#### Builder's calls inside the ruling (each recorded in its row, with the reason)

1. G32: how the `commit` call answers. T17's text, "the caller gets `ErrUncertain`, and `Status` resolves it": the
   broker returns the engine's `ErrUncertain` (`state_conflict` on the wire) even when it has resolved the receipt,
   and `status` and a retried `commit` return the receipt. The session has ended in every case that reaches this
   branch, so no client reads the answer; it resolves through T9.
2. G32: a resolution that is not `committed` with a receipt keeps the allocation unchanged (charge and key held)
   rather than dropping it; a retried commit then meets the engine's own state. The ceiling never counts low.
3. G32's seam: the engine's public `Options.Validator`, called inside the commit after the copy, not the `linked`
   step the brief and the review's probe named. The engine's step seam (`hooks.step`) is unexported, and exporting it
   for a broker test adds production API. Both end the session after the copy and reach the same branch: the engine's
   commit done, its context ended.
4. G33: the seam is an unexported `Client` field, nil in production, as `openSpool` is.

#### Deviations inside the pass (2026-12-22)

1. **G31's plant re-anchored.** G33's seam call sits inside the block G31's plant removes, so its anchor occurred 0
   times (`add_plants.py check`: `FAIL 0044-p3.json: G31 Status without the reconnect retry: anchor occurs 0 times in
   fleet/hfsc/remote/client.go`). The anchor now covers the seam's three lines; the replacement, and so the defect
   (no retry), is unchanged. Replayed in a scratch copy it FAILs as before (`review_test.go:88: Status after the
   broker closed the session = hfsc: status: code 2003: hfsc: unavailable, want it resolved after one reconnect`).

#### Plants

Two new cases in `scripts/plants/0044-p3.json` (63 cases): G32 (`dropLocked` restored on `ErrUncertain`, the pre-fix
code) and G33 (`reconnect` without the re-check, the pre-fix code); G31's anchor widened (deviation 1). Every anchor of
`0044-p1.json` and `0044-p3.json` was checked to occur exactly once in the final tree. Each new or changed case was
replayed in a scratch copy of `fleet/` to see its failure (`hfsc-p3f/plants-shape-mac.log`), each on its own
assertion: G32 on `review_test.go:170: after the uncertain commit the grant is charged 0 bytes, want 1000` and
`review_test.go:172: status of the first key: hfsc wire: code 2003: unavailable`; G33 on `review_test.go:153: the
client dialled 2 times after the broker closed its session, want 1`; G31 as in deviation 1. The three alone through
`plant.py` on this macOS machine: exit 0, `3/3 plants caught`.

#### Runs by host

Every line runs in `fleet/` with `GOWORK=off` on the final tree. Packages changed: `hfsc/broker`, `hfsc/remote`.

| Gate | Host | Result |
| :--- | :--- | :--- |
| `gofmt -l hfsc boundary_test.go`; `go vet ./hfsc/... .` for `GOOS` darwin, linux, windows (`CGO_ENABLED=0`) | this macOS machine | empty; exit 0 each |
| `CGO_ENABLED=0 golangci-lint run -c ../.golangci.yml ./hfsc/... .` for darwin, linux, windows | this macOS machine | exit 0, `0 issues.` each |
| `run-heavy -- go test -count=1 . ./hfsc/...` | this macOS machine | exit 0: fleet, `hfsc`, `broker`, `remote`, `wire` ok |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v . ./hfsc/...` | the first Windows laptop, native | exit 0: fleet, `hfsc`, `broker`, `remote`, `wire` ok; `TestUncertainSpoolCommitKeepsCharge`, `TestConcurrentStatusReconnectsOnce`, `TestStatusReconnectsAfterBrokerClose`, `TestSpoolHeldByProducerCounted` and `TestSpoolLateWriteIgnored` `--- PASS` |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 . ./hfsc/...` | the Linux machine | exit 0: all five packages ok; no race reported |
| race repeat: `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestUncertainSpoolCommitKeepsCharge\|TestConcurrentStatusReconnectsOnce\|TestStatusReconnectsAfterBrokerClose\|TestRevokeDuringSpoolCommit\|TestGrantCeiling)$' ./hfsc/broker ./hfsc/remote` | the Linux machine | exit 0: `broker`, `remote` ok |
| race repeat: `run-heavy -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go test -race -count=50 -run '^(TestUncertainSpoolCommitKeepsCharge\|TestConcurrentStatusReconnectsOnce)$' ./hfsc/broker ./hfsc/remote` | this macOS machine | exit 0: `broker`, `remote` ok |
| `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0044-p3.json` | the Linux machine | exit 0, `61/61 plants caught, 2 skipped (goos)` |
| the `goos` windows cases of both files (P1's three L5, P3's G29 and T3), as one subset: `run-on-host --need windows --extra <subset> -- sh -c 'python scripts/plant.py …'` | the second Windows laptop, native | exit 0, `5/5 plants caught` |
| `python3 scripts/plant.py scripts/plants/0044-p3.json --union <Linux log> <Windows log>` | this macOS machine | exit 0: `63/63 plants caught across 2 logs` |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0, 12 ok |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0; no issue in either 0044 record (the run exits 1 on two issues in the untracked 0056 PLAN, another stream's file) |

Not run, and why: `0044-p1.json`'s full plant run (pass 6 changes no file its cases plant, and every one of its anchors
still occurs once; pass 5's Linux run, `57/57 plants caught, 3 skipped (goos)`, and this pass's Windows subset, which
holds its three `goos` windows cases, stand); a full-module suite on every host (the coordinator's pre-push run).
`docs/README.md`: its two 0044 rows are given as a patch against `HEAD` in the pass 6 scratch directory, not applied
to the working-tree file.

Nothing staged or committed; no push.

### Phase P3, pass 7 (2026-12-22)

#### Deviation entry: a seventh pass on P3 (2026-12-22)

Found: the delta review of pass 6 passed, with one open question. G32's fallback
(`fleet/hfsc/broker/methods.go:401-405` at `7055a84`) keeps an allocation `receiving`, charge and key held, when
`Store.Status` says not committed or fails after an `ErrUncertain` spool commit. At the class deadline `expiredLocked`
(`:261-264`) called `dropLocked` and refunded it without asking the engine again. The review showed the fallback is
unreachable today: `Spool.Commit` returns `ErrUncertain` only after the engine's commit succeeded. Both lines are in
the committed P3 (`c5d832d`), so the finding is pre-existing in committed code. A seventh build pass on one phase is a
deviation. Owner ruling, 2026-12-22, verbatim: "Re-check at expiry".

Recorded as MADR record pass 19: row G43 added, decided; rows G32 and T17 annotated. Files added to the phase's scope:
the new `fleet/hfsc/broker/uncertain_expiry_test.go`; `fleet/hfsc/broker/methods.go`, `fleet/hfsc/broker/server.go`
and `scripts/plants/0044-p3.json` are edited again.

Order of work, stated as it happened: the code and test were written before the record text, which the brief put
first; the records (MADR record pass 19, this amendment, the map, P3's rows and file note, and this entry) were written
before any gate ran, and no commit or stage was made in between.

#### The fix, red then green

The fix: an `alloc` that came from an uncertain commit, not resolved as committed, carries the commit's declaration
(`alloc.uncertain`). `expiredLocked` asks the engine once more (`Server.engineStatus`, `Store.Status` under the
operation key with `context.Background()`) before refunding it. Committed with a receipt: `committedLocked` records
it and the charge stays, and the call goes on as for a committed upload. Any other state: dropped and refunded as
before, the call answering `expired`. `Status` fails: the allocation is kept, charge and key held, and the call
answers `ErrUncertain` (`state_conflict`), asking again at the next call. The seam is `Server.statusSeam`
(`broker/server.go`), unexported and nil in production; `engineStatus` is the one function both the commit's
resolution and the expiry's go through, so the seam forces the fallback at the commit and then answers the re-check.

`Status` failing is the builder's call, taken from the text and cited in G43: T17, "the caller gets `ErrUncertain`,
and `Status` resolves it"; G32, "keeps the allocation as it was, charge and key held", "so the ceiling counts every
byte a receipt can name". An error says nothing about whether a receipt exists, so a refund on it could uncount an
object the engine holds.

| Row | Test | Red | Green |
| :--- | :--- | :--- | :--- |
| G43 | `TestUncertainExpiryRechecksEngine` (four cases) | the pre-fix behaviour is plant 1 below, replayed in a scratch copy: `uncertain_expiry_test.go:145: status past the deadline: hfsc wire: code 2009: expired`; `:175: commit retry past the deadline: ... code 2009: expired`; `:207: status past the deadline, engine cannot say: error ... code 2009: expired, want code 2008` | PASS, four cases |

The test moves the clock to just past the binary class deadline: the grant lives as long as its longest class, so the
grant (and its sessions) are still valid. A first version advanced the clock a long way and the connection closed
(the grant had expired), which is why the test mints the grant with all three classes.

A builder's reorder, tried and withdrawn: calling `expiredLocked` before `commit`'s committed check was written, then a
plant restoring the old order passed (the retried commit reaches `Spool.Commit`, which returns the engine's receipt),
so the reorder was not pinned by any behaviour and was reverted; `commit` is unchanged but for the seam call.

#### Plants

Three new cases in `scripts/plants/0044-p3.json` (66 cases): G43 the engine not asked again at expiry (`if
a.uncertain != nil` made `if false`); G43 a failed status at expiry refunds the allocation; G43 a committed answer at
expiry not recorded. Replayed in a scratch copy (`hfsc-p3g/plants-shape-mac.log`), each on its own assertions: the
first on `:145`, `:175`, `:207` as above (three of four cases); the second on `:207` alone (`status ... engine cannot
say: error ... code 2009: expired, want code 2008`); the third on `:145`, `:175` and `:217` (`status after the engine
can say: ... code 2009: expired`). Every anchor of `0044-p1.json` and `0044-p3.json` was checked to occur exactly once.

#### Runs by host

Every line runs in `fleet/` with `GOWORK=off` on the final tree.

| Gate | Host | Result |
| :--- | :--- | :--- |
| `gofmt -l hfsc boundary_test.go`; `go vet ./hfsc/... .` and `golangci-lint run -c ../.golangci.yml ./hfsc/... .` for `GOOS` darwin, linux, windows (`CGO_ENABLED=0`) | this macOS machine | empty; exit 0 each (six runs) |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 . ./hfsc/...` | the Linux machine | exit 0: all five packages ok; no race reported |
| `run-on-host --need linux --no-wsl -- env GOWORK=off go -C fleet test -count=1 . ./hfsc/...` | the Linux machine | exit 0: all five packages ok |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v ./hfsc/broker` | the Windows laptop, native | exit 0: `broker` ok; `TestUncertainSpoolCommitKeepsCharge` and `TestUncertainExpiryRechecksEngine` `--- PASS` |
| race repeat: `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestUncertainExpiryRechecksEngine\|TestUncertainSpoolCommitKeepsCharge)$' ./hfsc/broker` | the Linux machine | exit 0: `broker` ok |
| `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0044-p3.json` | the Linux machine | exit 0, `64/64 plants caught, 2 skipped (goos)` |
| the five `goos` windows cases of both plant files, as one subset (`plant.py` and the subset shipped as extras) | the Windows laptop, native | exit 0, `5/5 plants caught` |
| `python3 scripts/plant.py scripts/plants/0044-p3.json --union <Linux log> <Windows log>` | this macOS machine | exit 0: `66/66 plants caught across 2 logs` |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0 |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0; no issue in either 0044 record (the run exits 1 on two issues in the untracked 0056 PLAN, another stream's file) |

Not run, and why: the macOS race repeat and the macOS full suite. Both were queued behind other streams' runs on this
machine for over ten minutes and were cancelled before they started; the Linux race repeat (50 runs, `GOMAXPROCS=2`)
and the Linux race suite stand, and the new tests passed on this machine in the red-and-green and plant runs above.
`0044-p1.json`'s full plant run (pass 7 changes no file its cases plant; its anchors each occur once; pass 5's Linux run
`57/57 plants caught, 3 skipped (goos)` stands). A full-module suite on every host (the coordinator's pre-push run).
`docs/README.md`: its two 0044 rows are given as a patch against `HEAD` in the pass 7 scratch directory, not applied to
the working-tree file.

Nothing staged or committed; no push.

### Phase P3, pass 8 (2026-12-22)

#### Deviation entry: an eighth pass on P3 (2026-12-22)

Found: the delta review of pass 7 found a Critical bug in pass 7's own code. `commit`
(`fleet/hfsc/broker/methods.go:384-392`) ran the T7 comparison (`a.state == hfsc.StateCommitted`) before
`expiredLocked`. When the G43 expiry re-check commits the allocation, `expiredLocked` returns nil and the call fell
through to `Spool.Commit`, which returns the receipt whatever was declared (`fleet/hfsc/spool.go:138-139`). Past the
deadline with the engine answering committed: (a) the same size with another digest got a receipt instead of
`operation_conflict`, and `a.commit` was overwritten; (b) size 1,001 hit the grant's ceiling, `dropLocked` ran on the
committed allocation and answered `too_large`, the grant was charged 0 and the next `status` answered `unavailable`.
The finding is in pass 7's uncommitted code, not in a commit. An eighth build pass on one phase is a deviation. Owner
ruling, 2026-12-22, verbatim: "Pass 8: fix and commit (Recommended)".

Recorded as MADR record pass 20: an amendment applying T7 to the case G43 created; row G43's two cells annotated. Files
added to the phase's scope: none (`methods.go`, `uncertain_expiry_test.go` and `scripts/plants/0044-p3.json` are
edited again).

Order of work: the records (this entry and MADR record pass 20) were written before any code.

#### The fix, red then green

The decision between the two routes: the T7 block moves after the expiry check. `expiredLocked` returns nil unless the
allocation is `receiving` and past its deadline, so a retry that finds the allocation already committed behaves as
before, and one that finds it committed by the re-check is compared too (the MADR's section 8 `hfsc.commit` row: "A
retry returns the retained receipt; a different declaration is a conflict", 2006 `operation_conflict`; T7 for the
same-receipt retry; no carve-out for size; G43). The delta check found an earlier draft quoting a code comment as T7;
corrected 2026-12-22. A second comparison after the check was rejected: the first would
be dead code for the same states. For (b) T7 decides the answer: size 1,001 is another declaration, so
`operation_conflict`, not `too_large`.

The fix: in `commit` (`fleet/hfsc/broker/methods.go`), the `expiredLocked` call now precedes the `a.state ==
hfsc.StateCommitted` comparison; the comparison is unchanged. No other code changed.

| Row | Test | Red (pass 7's code) | Green |
| :--- | :--- | :--- | :--- |
| G43, T7 (a) | `TestUncertainExpiryCommittedRetryHoldsT7/same_size,_another_digest` | `uncertain_expiry_test.go:264: mismatched commit retry past the deadline: error <nil>, want code 2006` (a receipt) | PASS |
| G43, T7 (b) | `TestUncertainExpiryCommittedRetryHoldsT7/oversized` | `:264: ... error hfsc wire: code 2010: too_large, want code 2006` | PASS: `operation_conflict`; charge 1,000 kept; `a.commit` unchanged; `status` still `committed`; a matching retry returns the receipt |
| G43 (plain) | `TestPlainExpiryNeverAsksEngine` | passes on pass 7's code (it pins what was already true); its plant below is its red | PASS: `expired`, the status seam called 0 times |

#### Plants

Two new cases in `scripts/plants/0044-p3.json` (68 cases): G43 with T7 the expiry check restored after the committed
comparison (pass 7's order), caught by both `TestUncertainExpiryCommittedRetryHoldsT7` cases; G43 a plain expiry asking
the engine's status (`if a.uncertain != nil` made `if true`), caught by `TestPlainExpiryNeverAsksEngine`. The new cases
are `pass 8` entries in the file's `record` note. Each anchor occurs once in `methods.go`.

#### Runs by host

Every line runs in `fleet/` with `GOWORK=off` on the final tree. Logs are in the pass 8 scratch directory.

| Gate | Host | Result |
| :--- | :--- | :--- |
| `gofmt -l hfsc boundary_test.go`; `go vet ./hfsc/... .` and `golangci-lint run -c ../.golangci.yml ./hfsc/... .` for `GOOS` darwin, linux, windows (`CGO_ENABLED=0`) | this macOS machine | empty; exit 0 each (six runs) |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 . ./hfsc/...` | the Linux machine | exit 0: all five packages ok; no race reported |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v ./hfsc/broker` | the Windows laptop, native | exit 0: `broker` ok; both new tests and `TestUncertainExpiryRechecksEngine` `--- PASS` |
| race repeat: `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestUncertainExpiryRechecksEngine\|TestUncertainSpoolCommitKeepsCharge\|TestUncertainExpiryCommittedRetryHoldsT7\|TestPlainExpiryNeverAsksEngine)$' ./hfsc/broker` | the Linux machine | exit 0: `broker` ok |
| `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0044-p3.json` | the Linux machine | exit 0, `66/66 plants caught, 2 skipped (goos)` |
| `run-on-host --need windows -- python3 scripts/plant.py scripts/plants/0044-p3.json` | the Windows laptop, native | exit 0, `66/66 plants caught, 2 skipped (goos)` |
| `python3 scripts/plant.py scripts/plants/0044-p3.json --union <Linux log> <Windows log>` | this macOS machine | exit 0: `68/68 plants caught across 2 logs` |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0 |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0; no issue in either 0044 record (the run exits 1 on two issues in the untracked 0056 PLAN, another stream's file) |

Not run, and why: the macOS race repeat and the macOS full suite (the local queue is deep; the Linux race repeat and the
Linux and Windows runs stand); `0044-p1.json`'s full plant run (pass 8 changes no file its cases plant; pass 5's
Linux run `57/57 plants caught, 3 skipped (goos)` stands); a full-module suite on every host (the coordinator's
pre-push run). Optional minor from the review, pinned: `TestPlainExpiryNeverAsksEngine`.
`docs/README.md`: its two 0044 rows are given as a patch against `HEAD` in the pass 8 scratch directory, not applied to
the working-tree file.

Nothing staged or committed by this pass; no push.

### Phase P4, pass 1 (2026-12-22)

Stopped at the dependency step, before any code. The tree's code is unchanged; only this record and the MADR changed.

#### Step 1: records

The owner's two rulings of 2026-12-22 are recorded as MADR record pass 23: row G48 ("Committed snapshot
(Recommended)": the IANA generator reads only committed, dated snapshots) and row G49 ("Adopters' test, named
(Recommended)": `TestFetchRestartRetriedOnce`, owed by the first adopter that fetches URLs, P5 or P6). Both are mapped
above; section 12's open question and the P4 amendment's open bullet are struck through and closed.

The two registry files were fetched once, by a plain HTTPS GET with no identifying header, from the URLs row G48 names,
on 2026-12-22, into the pass's scratch directory only (not the tree): `iana-ipv4-special-registry-1.csv`, 2,478 bytes,
26 lines, SHA-256 `eb6a86019369dfaa928ce6122a9ffa64a60478654ea3122efd146892695d955b`; and
`iana-ipv6-special-registry-1.csv`, 2,300 bytes, 26 lines, SHA-256
`bf56772aef97fbf9b4a27c98b8511f2bb1ba96da4b9ccc12ab203a2496faba66`. The pass that commits the snapshot records its own
fetch date and digests; a later fetch whose digests differ is reviewed as a refresh.

#### Step 2: the dependency (stopped)

F2 and this phase's text take `x/image` "at its latest release, recorded". At this pass the latest release is
`v0.49.0` (2026-12-09, `go list -m -json golang.org/x/image@latest`), whose `go.mod` requires `golang.org/x/sys
v0.51.0` and `golang.org/x/text v0.45.0`, one minor above the root's `v0.50.0` and `v0.44.0` (`go.mod:30,32`). In a
scratch copy of the repository (root `go.mod` and `fleet/`, with a one-file `fleet/hfsc/media` importing
`golang.org/x/image/webp`), `go get golang.org/x/image@v0.49.0` upgraded `x/sys` to `v0.51.0` and `x/text` to `v0.45.0`;
after `go mod tidy`, `go test -run 'TestRequirementsNotAboveRoot$' .` exits 1:

```text
--- FAIL: TestRequirementsNotAboveRoot (0.00s)
    boundary_test.go:178: golang.org/x/sys v0.51.0 (direct) is above the root's v0.50.0
    boundary_test.go:178: golang.org/x/text v0.45.0 (direct) is above the root's v0.44.0
```

Control, in a second scratch copy: `v0.48.0` (the review's version) leaves `x/sys v0.50.0` and `x/text v0.44.0`, and
the same test exits 0. The brief names a version that raises either module and fails `TestRequirementsNotAboveRoot`
as a stop, so the pass stopped here: taking `v0.48.0` departs from "latest release", and taking `v0.49.0` breaks F2.
The decision is the owner's (the hand-back carries three options).

#### Not run, and why

Every later step of P4 (the engine's G45 to G47, `media`, `httpsrc`, the plants and the gates) waits on that ruling.
No gate ran; no plant file was written.

Nothing staged or committed by this pass; no push.

### Phase P4, pass 2 (2026-12-22)

Stopped at the root raise, before any code. The tree's code, `go.mod` and `go.sum` files are unchanged; only this
entry was written. The pass resumed after the owner's hold of 2026-12-22 ("HFSC hold up a sec"); the builder that
started it before the hold read and wrote nothing.

#### Deviation entry: the owner's P4 rulings (2026-12-22)

- **`x/image`.** The owner first ruled ~~"Pin v0.48.0 (Recommended)"~~ (*struck 2026-12-22: the owner replaced it the
  same day*), then, verbatim: "for HFSC x/image, i want to raise root the the current version, and pin both the root
  and hfsc to it". The second ruling stands. As briefed: the root module's `x/sys` rises to `v0.51.0` and `x/text` to
  `v0.45.0`; `fleet/go.mod` pins the same two plus `x/image v0.49.0`; both `go.mod` files carry matching requirements,
  with no range drift. That departs from F2 ("at a version no higher than the root's" holds; the root itself moves) and
  from P4's file list, which gains the root `go.mod` and `go.sum`. The brief made one condition a stop: a raise that
  drags any other root requirement up. Step 2 met it.
- **Views after a restart**, verbatim: "Persist the pool (Recommended)". A derived view is charged to its source's
  pool; recovery rebuilt pools from each publication's own class, so after a restart the view moved pools. The pool
  is persisted with the publication. `fleet/hfsc/persist.go` joins P4's files.
- **Shared ingest**, verbatim: "Store type on the object (Recommended)". The fix for the pre-existing defect below
  (step 3): the validated media type and probe are kept on the object, in its `.parts` record, so a single-flight
  waiter's publication carries them.

Recorded here only. F2's dated note waits on the owner's answer to step 2. The rows for the second and third rulings,
their tests and plants, and P4's file additions are written by the pass that resumes, before its code.

#### Step 1: versions, re-verified

`go list -m -versions` on 2026-12-22: the latest releases are `golang.org/x/image v0.49.0`, `golang.org/x/sys v0.51.0`
and `golang.org/x/text v0.45.0`. `x/image v0.49.0`'s `go.mod` requires `x/sys v0.51.0` and `x/text v0.45.0`. As the
brief stated.

#### Step 2: the root raise (stopped)

In a scratch copy (`git archive HEAD`), at the root, `GOWORK=off go get golang.org/x/sys@v0.51.0
golang.org/x/text@v0.45.0` exits 0 and prints:

```text
go: upgraded golang.org/x/mod v0.42.0 => v0.43.0
go: upgraded golang.org/x/sys v0.50.0 => v0.51.0
go: upgraded golang.org/x/text v0.44.0 => v0.45.0
```

`go mod tidy` then exits 0 and keeps it: the root `go.mod`'s `golang.org/x/mod v0.42.0 // indirect` becomes
`v0.43.0`. The cause is `x/text v0.45.0`'s own `go.mod`, which requires `x/mod v0.43.0` and `x/tools v0.53.0`
(`v0.44.0` required `v0.42.0` and `v0.52.0`). `go list -m all` before and after differs in four modules: `x/mod`
`v0.42.0` to `v0.43.0`, `x/sys`, `x/text`, and `x/tools` `v0.52.0` to `v0.53.0`. `x/net`, `x/crypto` and every other
module are unchanged. `go mod why -m`: `x/mod` is built into the binary (`cmd/mcp-server-magictools` through
`go-selfupdate-lib/selfupdate` to `golang.org/x/mod/semver`); `x/tools` is reached only through a dependency's test
(`go-sdk/mcp.test` to `x/tools/txtar`).

Fleet side, in the same scratch copy with a one-file `fleet/hfsc/media` importing `golang.org/x/image/webp`: `go get
golang.org/x/image@v0.49.0 golang.org/x/sys@v0.51.0 golang.org/x/text@v0.45.0` and `go mod tidy` exit 0;
`fleet/go.mod` gains `x/image v0.49.0` and moves `x/sys` and `x/text` to the root's new versions, with no other line
changed (`x/mod` and `x/tools` move in fleet's graph only). `go test -run 'TestRequirementsNotAboveRoot$' .` exits 0.
`TestImportBoundaries` fails, as expected before L3's allowlist names `x/image` for `media`.

The raise drags one more root requirement, `x/mod`, so the pass stopped. The hand-back carries three options.

#### Step 3: the shared-ingest probe, on its own instance

The earlier probe reopened with `reopen(t, env, "")`, which makes `newStore` create a new, empty instance
(`fleet/hfsc/helpers_test.go:88-90`, `store.go:293-305`), so its `2003` after the restart was the probe's fault. Rerun
at `fb8a3a2`'s `fleet/hfsc` with `reopen(t, env, s.instID)`: the publication is found after the restart, still with no
media type (`MediaType="" Charset=""`). No second defect. The three legs fail as before: A (a fresh digest through the
shared path) has no type or probe, before and after the restart; B (a digest already stored as `text/plain`) gives the
`text/markdown` waiter `text/plain`; C (an image) has width 0 and is offered for `image` export although the validator
said download-only.

#### Re-grounded at `fb8a3a2` (P4's step 0, read only)

`fleet/hfsc/api.go:61-71`, `upload.go:453-458` and `:658-673`, `policy.go:24`, `store.go:134` and `:643`,
`name.go:70-74` (the doc comment opens at `:70`, one line below the cite), `types.go:229-232` and
`broker/review_test.go:93` hold what the MADR says. The resume notes' reading holds: `publishFor` (`upload.go:361-376`)
calls `newPublication`, which takes the type and probe from `anyPubOf` (`store.go:636-641`), and a shared transfer
commits with `noPub`, so a fresh digest has no publication to copy from; `rebuildIndex` charges each object to
`poolOf(p.Class)` (`persist.go:275`); the staging file is opened write-only (`upload.go:194`).

#### Not run, and why

The engine's G45 to G47, the shared-ingest and pool fixes, `media`, `httpsrc`, the plants and the gates wait on the
owner's answer. Runs: light ones only, on this macOS machine, in scratch copies (`go list`, `go get`, `go mod tidy`,
two single-package `go test` runs); no heavy run, no `run-on-host`.

Nothing staged or committed by this pass; no push.

### Phase P4, pass 3 (2026-12-22)

#### Deviation entry: a third pass on P4 (2026-12-22)

Found: passes 1 and 2 stopped on dependency questions before any code. Pass 1: `x/image`'s latest release, `v0.49.0`,
requires `x/sys` and `x/text` one minor above the root's. Pass 2: raising the root to them also raises `x/mod`, which
is built into the root binary. A third build pass on one phase is a deviation; the owner ruled this pass. Owner rulings,
2026-12-22, verbatim: "for HFSC x/image, i want to raise root the the current version, and pin both the root and hfsc
to it", then "Accept x/mod v0.43.0 too (Recommended)"; "Persist the pool (Recommended)"; "Store type on the object
(Recommended)".

Recorded, before any code, as MADR record pass 24: rows G50 (the root and fleet pins), G51 (the publication's `Pool`)
and G52 (the media type and probe on the object, the shared-ingest defect present since P1), each decided with its
tests and plants; row N5 annotated with G52's test; F2's dated note; section 2's and section 12's notes. In this PLAN:
the P4 amendment's two new bullets (files and CS2's merge order) and the rows-to-tests map. Files added to P4's scope:
the root `go.mod` and `go.sum`, `fleet/hfsc/persist.go`, the new `fleet/hfsc/shared_type_test.go`, and
`scripts/plants/0044-p1.json` (its G1/F2 plant anchors the old `x/text v0.44.0` line of `fleet/go.mod`, which the
raise removes; re-anchored to the new pin with the same meaning, one minor above the root's). `0044-ps.json`'s F2 case
anchors the old `x/sys v0.50.0` line too; that file's F1 case already anchors a `require` block `fleet/go.mod` no
longer has, so that file does not run clean at `fb8a3a2` either; this pass neither edits nor re-runs it.

0046's CS2, on hold until HFSC lands, on resume rebases onto P4's `go.mod`, `go.sum`, `fleet/go.mod` and
`fleet/go.sum`, re-tidies `fleet/go.mod` with `GOWORK=off`, and re-runs `TestRequirementsNotAboveRoot` and
`TestImportBoundaries` on these versions (the P4 amendment's last bullet).

Order of work: this entry and MADR record pass 24 were written, and `check_records` passed, before any code.

#### Step 0: re-ground

Pass 2's re-ground at `fb8a3a2` holds (HEAD unchanged): `api.go:61-71`, `upload.go:453-458` and `:658-673`,
`policy.go:24`, `store.go:134` and `:643`, `name.go:70-74`, `types.go:229-232`, `broker/review_test.go:93`, and the
cites of G50 to G52 (`go.mod:30,32,124`, `upload.go:311,361-376,593-595,614`, `store.go:636-641`, `persist.go:275`).

#### Step 1: the versions (G50)

Root, `GOWORK=off go get golang.org/x/sys@v0.51.0 golang.org/x/text@v0.45.0`, exit 0: `x/mod v0.42.0 => v0.43.0`,
`x/sys v0.50.0 => v0.51.0`, `x/text v0.44.0 => v0.45.0`; `go mod tidy` exit 0. `go list -m all` before and after
differs in exactly four lines: `x/mod`, `x/sys`, `x/text` and `x/tools` (`v0.52.0` to `v0.53.0`). The root `go.mod`
changes in three lines (`x/sys`, `x/text`, `x/mod // indirect`). Fleet, after `media`'s first file, `go get
golang.org/x/image@v0.49.0 golang.org/x/sys@v0.51.0 golang.org/x/text@v0.45.0` and `go mod tidy`, exit 0:
`fleet/go.mod` gains `x/image v0.49.0` and moves `x/sys` and `x/text`; its `go list -m all` gains `x/image` and moves
`x/mod`, `x/sys`, `x/text` and `x/tools`, nothing else. `TestRequirementsNotAboveRoot` exit 0. `TestImportBoundaries`
was red before L3's allowlist named `x/image` (`hfsc/media imports golang.org/x/image/draw: not a direct dependency
MADR section 2 names for this package`, and `webp`); `fleet/boundary_test.go` now admits `golang.org/x/image/webp`
and `golang.org/x/image/draw` for `hfsc/media` only; green.

The root bump, green, in a scratch copy (`git archive HEAD` plus this pass's paths only):

| Run | Host | Result |
| :--- | :--- | :--- |
| `run-on-host --need linux --no-wsl -- env GOWORK=off go test -count=1 ./...` (root module) | the Linux machine | exit 0, 24 packages ok |
| `run-on-host --need windows -- env GOWORK=off CGO_ENABLED=0 go test -count=1 ./...` (root module) | the Windows laptop, native | exit 0, 24 packages ok |
| `go build ./...` and `go vet ./...`, `GOOS` darwin, linux, windows, `CGO_ENABLED=0` (root) | this macOS machine | exit 0 each |
| `golangci-lint run -c .golangci.yml ./...`, three `GOOS` (root); `gofmt -l .` | this macOS machine | exit 0 each; empty |

#### Step 2: the engine, each test red first

| Row | Test | Red | Green |
| :--- | :--- | :--- | :--- |
| G47 | `TestNameSanitized` through `NameFromOrigin` | `undefined: NameFromOrigin` (build) | PASS; `nameFromOrigin` exported unchanged, its caller `store.go` renamed |
| G45 | `TestValidatorSeesStagedObject` (upload and spool legs), `TestValidatorNotMediaCode` | the test validators do not implement the `[]byte` signature (build); semantic reds are the plants | PASS: byte 5,000 and the last byte read, `ReadAt(size)` is `io.EOF`; `ErrNotMedia` is `not_media` |
| G52 | `TestSharedIngestType` A, B, C; `TestSharedIngestTypeAfterRestart`; `TestObjectTypeMigration` | A: `media type "", charset ""`; B: `publication says "text/plain"`; C: `type "", 0x0, exports [image]`; after restart `""/""`; migration took `text/markdown` (not the earliest) and a deduplicating commit left `""` | PASS |
| G46 | `TestStoreDerive` | at `fb8a3a2` `s.Derive undefined` (build) | PASS: cache, second preset, `ErrInvalid`, `ErrBusy`, source pool, two `EventDerived` |
| G51 | `TestDerivedViewKeepsPoolAfterReopen` | with `Derive` built and no `Pool`: `pools: video 14, image 21; want 35, 0` after reopen | PASS |

The engine changes: `Validator.Validate` takes `staged io.ReaderAt`; the staging file opens `O_RDWR` and the validator
gets `io.NewSectionReader(u.f, 0, u.n)`; `headBytes` and the head buffer are gone; an error wrapping `ErrNotMedia` is
`CodeNotMedia`. `(*Store).Derive` is new (`derive.go`), with `Options.Derivers` kept, an in-memory (digest, preset)
cache, one derivation at a time, and the view admitted and reserved through a pool override (`admitPool`, used by
`transfer`; `admitTimes` and `spool.go` unchanged). `pubRec.Pool` is set on every publication; recovery charges it,
falling back to the class's pool when it is absent or names no pool. `objRec` and `.parts` carry the type and probe;
`newPublication` reads the object's, or the flight's for a single-flight waiter (read from the shared commit's journal
record); a deduplicating commit types an untyped object; recovery migrates an untyped `.parts` from the earliest
typed publication. P1's and P3's tests re-run green (the hfsc packages on Linux under `-race`, and on Windows).

#### Step 3: `media`

`fleet/hfsc/media`: `Validator` (section 11's table; the declared essence on `p.AllowTypes`; HTML is `ErrNotMedia`
for every declared type; the pixel bound from `DecodeConfig` before any decode; probes: image size, ISO-BMFF and EBML
duration, size and codec in a 1 MiB head, PDF pages from the first and last MiB, `utf-8` charset, `DownloadOnly` for
AVIF, HEIC and `application/octet-stream`), `ImageDeriver` (~~presets `thumb-256` and `view-1568`;~~ *struck 2026-12-22 (pass 4; MADR row G53):* presets `fit-512`, `fit-1024` and `fit-1568`; EXIF Orientation;
Catmull-Rom; JPEG 85 or PNG with alpha; GIF's first frame; the 8-bytes-a-pixel bound as `hfsc.ErrTooLarge`; animated
WebP refused), `VideoPresets` and `CheckVideoDeriver` (the video contract), and `Default()`. Red: the package does not
exist at `fb8a3a2`; each row's semantic red is its plant below. Tests: `TestAllowlist` (X1), `TestSniffCompatibilityTable`
(X2, 46 cases) and `FuzzSniffTable`, `TestPixelBomb` (X4), `TestOriginalUnchanged` (X5), `TestSVGRejected` (X6),
`TestDerivationCached` (X7), `TestExifOrientationApplied` (X8), `TestDerivationBounds` (X9), `TestProbeFailureNonFatal`
(X11), `TestVideoDeriverContract` (P7), and `TestProbes` (no row; it pins the probes).

#### Step 4: `httpsrc`

Built in a scratch copy by a delegated worker, then reviewed and copied into the tree unchanged; it wrote nowhere else.
`fleet/hfsc/httpsrc`: `New(Options) *Fetcher`, `Open`, `Response{Body, MediaType, Name, Length}`, `ErrRestart`;
`Options{Ports []uint16, Policies []hfsc.Policy, Logger *slog.Logger}`; the four unexported seams. Red runs, one per
test, against stubs that did not implement the rule, all FAIL (for example `TestDialGuardPrefixes`: `the guard on
0.0.0.0 (in 0.0.0.0/8) = <nil>; want errDialRefused`; `TestFetchedNameSanitized`: `Name = "../../ev\x00il.png"`;
`TestTLSVerificationAlwaysOn` on its second stub: `untrusted certificate: err = nil`); then green. Rows: N1
(`TestDialGuardPrefixes`, one case per prefix of the generated table; `TestRebinding`), N2, N3, N4 (`TestResumeRules`,
its `200` case through an `hfsc.Store`), N6, N9 to N18, G47 (`TestFetchedNameSanitized`), G48
(`TestSpecialTableMatchesSnapshot`) and P7 (`TestVideoDirectMediaOnly`).

G48's snapshots, committed under `fleet/hfsc/httpsrc/testdata`: fetched 2026-12-22 (pass 1's fetch), as served with CRLF
line ends, `iana-ipv4-special-registry-1.csv` 2,478 bytes SHA-256
`eb6a86019369dfaa928ce6122a9ffa64a60478654ea3122efd146892695d955b` and `iana-ipv6-special-registry-1.csv` 2,300 bytes
`bf56772aef97fbf9b4a27c98b8511f2bb1ba96da4b9ccc12ab203a2496faba66`. The repository's `eol=lf` attribute stores them with
LF: 2,452 bytes `4e8ee6e7e6fcd32764b3571cce80e1beeeb15318a21fd8246b21310d15501cbb` and 2,274 bytes
`51ec705aea0c1d69a3d60cc12ea602f25cb5608669a546e7b52fc914065593e6`. The generator reads either form. The refresh step is
documented at the head of `special_gen_test.go`.

#### Builder's calls inside the rulings (each for the owner to confirm or overrule)

- `media`: ~~the image presets `thumb-256` and `view-1568` (section 11 names none; 1,568 is the image class's inline edge);~~ *struck 2026-12-22 (pass 4; MADR row G53):* section 10's `hfsc_export` row and A.5 name the presets, `fit-512`, `fit-1024` and `fit-1568`, and "a `view` makes a derived object"; this call was wrong;
  the ISO-BMFF compatible-brand list (`isom`, `iso2` to `iso6`, `iso8`, `mp41`, `mp42`, `mp71`, `avc1`, `dash`, `M4V`,
  `M4A`, `M4B`, `M4P`, `f4v`, `f4a` (each padded with one space to four characters), `3gp4` to `3gp6`, `3g2a`); the JSON scan allows duplicate names; the HTML row
  is checked before every other row, JSON's included; the PDF page count is the largest `/Count` near a `/Type /Pages`
  in the first and last MiB.
- `Derive`: `EventDerived` carries the source's class; an unknown preset is checked before the one-at-a-time limit.
- `httpsrc`: the guard's table holds every block of both registries, whatever their flags, plus three prefixes section
  12 names that the registries no longer list (`::/96`, `::ffff:0:0:0/96`, `fec0::/10`); refusals no row names a
  sentinel for are unexported errors (dial guard, lookup, redirect count and downgrade, encoding, status, TLS, resume,
  stall), and N3's mismatch wraps `hfsc.ErrIntegrity`; `TestFetchTimeouts` allows a stall up to twice its 50 ms bound
  plus 400 ms of scheduling slack.

#### Deviations inside the pass (2026-12-22)

- Three plants in older plant files anchored lines this pass changed; each was re-anchored with its meaning unchanged,
  and its file's `record` note says so: `0044-p1.json`'s G1/F2 (`x/text v0.45.0` to `v0.46.0`), N5 and N8 (the shared
  transfer's call gained the pool argument); `0044-p3.json`'s T2 (the `.parts` write gained the type). File added to
  P4's scope: `scripts/plants/0044-p3.json`.
- `plant.py` on the Windows laptop crashed on non-UTF-8 decoding of a test's output (`UnicodeDecodeError`, then
  `TypeError` in `judge_expect`), a defect present before this pass; the Windows plant runs use `PYTHONUTF8=1`.

#### Plants (`scripts/plants/0044-p4.json`, 56 cases)

| Run | Host | Result |
| :--- | :--- | :--- |
| `run-on-host --need linux --no-wsl -- python3 scripts/plant.py scripts/plants/0044-p4.json` | the Linux machine | exit 0, `56/56 plants caught` |
| `run-on-host --need windows -- env PYTHONUTF8=1 python3 scripts/plant.py scripts/plants/0044-p4.json` | the Windows laptop, native | exit 0, `56/56 plants caught` |
| `0044-p1.json`, the same two runs, then `--union` | Linux; Windows; this macOS machine | `57/57, 3 skipped`; `55/55, 5 skipped`; union exit 0, `60/60 plants caught across 2 logs` |
| `0044-p3.json`, the same two runs, T2 re-run alone after its re-anchor, then `--union` | Linux; Windows; this macOS machine | `65/66` each (T2's old anchor); T2 `1/1`; union exit 0, `68/68 plants caught across 3 logs` |

#### Runs by host

Every fleet line runs in `fleet/` with `GOWORK=off`, in the scratch copy.

| Gate | Host | Result |
| :--- | :--- | :--- |
| `gofmt -l .`; `go vet ./...` and `golangci-lint run -c ../.golangci.yml ./...` for `GOOS` darwin, linux, windows (`CGO_ENABLED=0`) | this macOS machine | empty; exit 0 each (six runs) |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0, every case ok |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 . ./hfsc/...` | the Linux machine | exit 0: seven packages ok, no race |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 . ./hfsc ./hfsc/media ./hfsc/httpsrc ./hfsc/broker` | the Windows laptop, native | exit 0: five packages ok |
| race repeat: `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestStoreDerive\|TestSharedIngestType\|TestSharedIngestTypeAfterRestart\|TestDerivationCached\|TestFetchTimeouts\|TestResumeRules)$' ./hfsc ./hfsc/media ./hfsc/httpsrc` | the Linux machine | exit 0: three packages ok |
| `run-heavy -- env GOWORK=off go test -run '^$' -fuzz '^FuzzSniffTable$' -fuzztime=60s ./hfsc/media` | this macOS machine | exit 0: 4,067,552 executions, no failure |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0; no issue in either 0044 record (the run exits 1 on two issues in the untracked 0056 PLAN, another stream's file) |

Not run, and why: the macOS race repeat (the brief routes it to Linux); a full-module fleet suite on every host (the
coordinator's pre-push run). `docs/README.md`: its two 0044 rows are a patch against `HEAD` in the pass's scratch
directory, not applied to the working-tree file.

Nothing staged or committed by this pass; no push.

### Phase P4, pass 4 (2026-12-22)

#### Deviation entry: a fourth pass on P4 (2026-12-22)

Found: P4's full code review, in two parts (the engine and `media`; `httpsrc`), returned FIX REQUIRED with five findings and three open cases (MADR record pass 25's amendment lists them). A fourth build pass on one phase is a deviation; the owner ruled this pass. Owner rulings, 2026-12-22, verbatim: "Pass 4: all five (Recommended)"; "Fail closed: download-only (Recommended)"; "Recover + fuzz Derive (Recommended)"; "Export classes; pause timer while unread (Recommended)".

Recorded, before any code, as MADR record pass 25: rows G53 (the presets), G54 (a view released when its publication fails), G55 (`httpsrc`'s `MaxSize` overflow; `New` refuses a non-positive `MaxSize` or `Deadline`), G56 (an unreadable image header is download-only), G57 (a decoder panic in `Derive` is `not_media`; `FuzzDerive`), G58 (the exported refusal classes) and G59 (the no-progress timer runs only while a read waits), each decided with its test and plants; rows G51 (its admission test), N12, N16, X4, X11 and O1 annotated; sections 11 and 12 noted, `New`'s signature struck and replaced. In this PLAN: the P4 amendment's pass-25 bullet, the rows-to-tests map, and the struck builder's call on the presets. File added to P4's scope: `fleet/hfsc/httpsrc/classes_test.go`.

Order of work: this entry and MADR record pass 25 were written, and `check_records` passed, before any code.

#### Step 0: re-ground

The review's cites hold in P4's working tree at `fb8a3a2`: `fleet/hfsc/media/derive.go:24-25` (the two invented
presets), `fleet/hfsc/upload.go:229` (`pool := u.pool` in `admitLocked`), `fleet/hfsc/derive.go:70` (the view's
`newPublication`), `fleet/hfsc/httpsrc/fetcher.go:120-122` (`New` installs any policy) and `:198` (`get`'s scrub),
`guard.go:129` (the `*url.Error` unwrap), `body.go:61,86-92,110` (the timer and the room), `fleet/hfsc/policy.go:70`
(`mergePolicies`), MADR section 10's `hfsc_export` row and A.5 (`fit-512`, `fit-1024`, `fit-1568`), and this PLAN's
struck builder's call.

#### Step 1: each fix, red then green

| Row | Test | Red (before the code) | Green |
| :--- | :--- | :--- | :--- |
| G51 (admission) | `TestDeriveAdmitsInSourcePool` | passes on the tree (the fix exists; the gap was the test); its red is the review's mutant, planted below: CAUGHT | PASS |
| G53 | `TestImagePresets` | `image presets [thumb-256 view-1568]; want [fit-512 fit-1024 fit-1568]` | PASS: 512×256, 1,024×512, 1,568×784; 600×300 kept; `thumb-256` `ErrInvalid` |
| G54 | `TestDeriveSourceRevokedMidway` | `pools: video 0, image 23; want 0, 9` | PASS: `unavailable`, one object, no cached view, before any sweep |
| G55 | `TestPolicyBounds` | `panic: runtime error: slice bounds out of range [:-9223372036854775808]`; `New`'s half: build (`New` returned one value) | PASS |
| G56 | `TestUnreadableHeaderDownloadOnly` | each of SOF1 12-bit, SOF3, SOF9 and the corrupt-CRC PNG: `Validate = <nil>, probe {... DownloadOnly:false}` | PASS: download-only, no size, no `Exports`, `Derive` `media_type` |
| G57 | `TestDerivePanicRecovered`; `FuzzDerive` | build: `undefined: PresetFit512` (the seam and presets did not exist); semantic reds are its three plants | PASS |
| G58 | `TestRefusalClasses` | build: `undefined: ErrBlocked` | PASS: six classes, each only its own, no canary |
| G59 | `TestStallTimerPausedWhileUnread` | `err = httpsrc: body: body stalled: no progress, 1024 of 65536 bytes; want the whole body` | PASS; `TestFetchTimeouts` still PASS |
| N16 | `TestErrorsAndLogsCarryNoURL`, two new cases | both not `hfsc.ErrInvalid`; the error and the debug record carry `canarypath`, `canaryquery`, `canaryhost` (`failed to parse Location header "..."`) | PASS |

The code: `media`'s presets are `PresetFit512`, `PresetFit1024`, `PresetFit1568` (`PresetThumb` and `PresetView`
removed; the P4 tests that named them now name the new presets, with `TestDerivationCached`'s first view 512×256);
`ImageDeriver` gains the unexported `decode` seam and recovers any panic in `Derive` as `errDecoderPanic` wrapping
`hfsc.ErrNotMedia`; `checkPixels` sets `DownloadOnly` when `DecodeConfig` fails. The engine's `Derive` refuses a
download-only source with `media_type` before choosing a deriver, maps a deriver's `ErrNotMedia` to `not_media` with
one `Warn` record (class, preset, digest), and calls the new `dropView` when the view's publication fails (`removeObject`
when no publication, commit or live lease holds the object). `httpsrc`: `New(Options) (*Fetcher, error)`; the six
sentinels exported (the unexported names renamed throughout; `errLookup`, `errRedirectCount`, `errResume`, `errClosed`
stay); `scrubErr` turns `failed to parse Location header` into `invalid("redirect", "location")`; the body's room and
count compare against `max-off`; the timer is created stopped, armed by each network read and stopped when it returns,
and no longer re-armed by a resume. Test helpers: `mustNew`, and `testFetcher(t, ...)`.

#### Builder's calls inside the rulings (each for the owner to confirm or overrule)

- *Confirmed 2026-12-22 (owner ruling, verbatim: "All four types (Recommended)").* G56 applies to all four still types (`image/jpeg`, `image/png`, `image/gif`, `image/webp`), not only JPEG: one
  `checkPixels` serves them, and a PNG, GIF or WebP whose header does not read fails the same guard open. The
  corrupt-CRC PNG of X11's test is now download-only; X11's test still passes (stored, size absent).
- G56's refusal in `Derive` is `media_type` (2008), wrapping `hfsc.ErrMediaType`.
- G57's warning record is the engine's (`hfsc`), not `media`'s, which has no logger; it fires for any deriver error
  wrapping `ErrNotMedia`. ~~The digest in it is O1's one exception, as the brief states the ruling; MADR record pass
  25 annotates O1.~~ *Overruled 2026-12-22 (owner ruling, verbatim: "Class and preset only (Recommended)"):* the record carries the
  class and the preset only; O1 has no exception.
- G58 exports `ErrEncoding` and `ErrStatus` as well as the four the ruling names; `ErrTLS` covers certificate
  verification only (a TLS version refusal stays unclassified).
- G57: `FuzzDerive` treats a recovered decoder panic as a failure, so the fuzz still finds panics the recover hides,
  and skips inputs over one megapixel (X9's bound has its own test).

#### Deviations inside the pass (2026-12-22)

- Plants re-anchored, meaning unchanged, and the plant file's `record` note says so: N12's first (`body.go`'s timer
  lines changed: now the timer armed once at the headers and never re-armed); N1's resolved-name plant's replacement
  names `ErrBlocked` (it named `errDialRefused`, which G58 renamed; its first Windows run failed to build, so it was
  fixed and every P4 plant re-run). X11's anchor is unchanged after the lint fix restored `checkPixels`' last line.
- golangci-lint's first run found three issues in this pass's code (`makezero` in the G59 test, `nilerr` in
  `checkPixels`, `revive` confusing-naming on a `derive` helper): fixed before any recorded run; the first plant runs,
  begun before the fix, were stopped (Linux) or discarded (Windows) and re-run on the fixed copy.
- One rename used `sed -i` in place on `fleet/hfsc/media/derive_test.go` (`PresetThumb` to `PresetFit512`), against
  the native-tool rule; the result was read back and corrected by hand (one message).

#### Plants (`scripts/plants/0044-p4.json`, 75 cases: 56, plus 19 new; two re-anchored)

| Run | Host | Result |
| :--- | :--- | :--- |
| `run-on-host --need windows -- env PYTHONUTF8=1 python3 scripts/plant.py scripts/plants/0044-p4.json` | the Windows laptop, native | exit 0, `75/75 plants caught` |
| `run-on-host --need darwin -- python3 scripts/plant.py scripts/plants/0044-p4.json` | this macOS machine | exit 0, `75/75 plants caught`; `--union` of both, `75/75 plants caught across 2 logs` |
| `0044-p1.json`, the same two runs, then `--union` | the Windows laptop; this macOS machine | `55/55, 5 skipped`; `57/57, 3 skipped`; union exit 0, `60/60 plants caught across 2 logs` |
| `0044-p3.json`, the same two runs, then `--union` | the Windows laptop; this macOS machine | `66/66, 2 skipped`; `66/66, 2 skipped`; union exit 0, `68/68 plants caught across 2 logs` |

The Linux machine's queue was held by other streams' runs; it took the race runs, and the plants went to the Windows
laptop and this macOS machine.

#### Runs by host

Every fleet line runs in `fleet/` with `GOWORK=off`, in the scratch copy (`git archive HEAD` plus this phase's paths;
0046 CS2's files at `HEAD`).

| Gate | Host | Result |
| :--- | :--- | :--- |
| `gofmt -l .`; `go build`, `go vet` and `golangci-lint run` for `GOOS` darwin, linux, windows (`CGO_ENABLED=0`), root and fleet | this macOS machine | empty; exit 0 each (seventeen runs) |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0, every case ok |
| `go mod tidy`, root and fleet | this macOS machine | exit 0; `go.mod` and `go.sum` unchanged in both (the check seen to fail on a scratch module with an unused requirement) |
| `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 go -C fleet test -race -count=1 . ./hfsc/...` | the Linux machine | exit 0: seven packages ok, no race |
| race repeat: `run-on-host --need linux --no-wsl --race -- env GOWORK=off CGO_ENABLED=1 GOMAXPROCS=2 go -C fleet test -race -count=50 -run '^(TestStallTimerPausedWhileUnread\|TestFetchTimeouts\|TestRefusalClasses\|TestDeriveSourceRevokedMidway\|TestDeriveAdmitsInSourcePool\|TestStoreDerive\|TestDerivePanicRecovered)$' ./hfsc ./hfsc/media ./hfsc/httpsrc` | the Linux machine | exit 0: three packages ok |
| `run-on-host --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 . ./hfsc ./hfsc/media ./hfsc/httpsrc ./hfsc/broker` | the Windows laptop, native | exit 0: five packages ok |
| `run-on-host --need any --no-wsl -- env GOWORK=off go -C fleet test -run '^$' -fuzz '^FuzzDerive$' -fuzztime=60s ./hfsc/media` | the Windows laptop | exit 0: 3,290,049 executions, no failure |
| the same for `FuzzSniffTable` | the Windows laptop | exit 0: 4,892,947 executions, no failure |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0; no issue in either 0044 record (the run exits 1 on two issues in the untracked 0056 PLAN, another stream's file) |

Not run, and why: a full-module fleet suite on every host (the coordinator's pre-push run); the macOS race repeat (the
brief routes it to Linux). `docs/README.md`: its two 0044 rows stay a patch against `HEAD` in the scratch directory.

#### Follow-up: the owner's rulings on the hand-back (2026-12-22)

Owner rulings, 2026-12-22, verbatim: "Class and preset only (Recommended)" and "All four types (Recommended)". The first corrects the coordinator's brief,
which had asked G57's record to carry the input digest against row O1; the second confirms G56's builder's call.
Order: the test change (red) and the one-line code change came before these record edits, which were written after
the runs below; the rulings themselves are the owner's, quoted in the coordinator's follow-up. Recorded: MADR O1's exception struck with a dated note, G57's outcome, test and plants amended, G56 marked
confirmed, the amendment's O1 bullet struck and a follow-up bullet added, the state table's follow-up note; in this
PLAN, the O1 and G57 map lines and the two builder's calls.

The change, red first: `TestDerivePanicRecovered` now asserts a warning record with `class=image` and
`preset=fit-512`, and no digest, no run of 64 hex digits and no canary. Red against the pass's code: `the log carries a
digest, a hex run or the panic value`. Then `fleet/hfsc/derive.go`'s `Warn` dropped its `digest` attribute: green.
Plants (`scripts/plants/0044-p4.json`, now 76): "G57 the warning record dropped" re-anchored to the new line, and
"G57 the source's digest put back in the warning record (O1)" added.

| Run | Host | Result |
| :--- | :--- | :--- |
| `go test ./hfsc/media -count=1` (the tree) | this macOS machine | exit 0 |
| `run-on-host --need any --no-wsl -- python3 scripts/plant.py` over the 20 `0044-p4.json` cases that run `./hfsc/media`, the new one included | the Linux machine | exit 0, `20/20 plants caught` |
| `gofmt -l hfsc`; `go vet` and `golangci-lint run` on `./hfsc/media ./hfsc` for `GOOS` darwin, linux, windows | this macOS machine | empty; exit 0 each (six runs) |
| `run-on-host --need any --no-wsl -- env GOWORK=off go -C fleet test -run '^$' -fuzz '^FuzzDerive$' -fuzztime=30s ./hfsc/media` | the Windows laptop | exit 0: 1,910,541 executions, no failure |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0; no issue in either 0044 record |

#### Follow-up: the pass 4 delta review (2026-12-22)

The delta review found one Important gap and one Minor. Important (G56; owner ruling, verbatim: "All four types
(Recommended)"): `TestUnreadableHeaderDownloadOnly` covered JPEG and PNG only, so a rule narrowed to those two passed.
Added: a GIF whose logical screen descriptor is cut off (`GIF89a` and two bytes) and a lossless WebP without its
signature byte (`VP8L` chunk), each sniffed as declared and accepted, download-only, without `Exports`, and refused by
`Derive` with `media_type`; MADR G56's test cell amended, dated. A first WebP candidate (a lossy `VP8` chunk of filler
bytes) was rejected by the test's own guard, because `DecodeConfig` read it. Plant added: "G56 the download-only rule
narrowed to JPEG and PNG" (`scripts/plants/0044-p4.json`, now 77). Minor: step 3's preset mention in pass 3 struck,
as its builder's call is.

| Run | Host | Result |
| :--- | :--- | :--- |
| `go test ./hfsc/media -count=1` (the tree) | this macOS machine | exit 0 |
| `run-on-host --need any --no-wsl -- python3 scripts/plant.py` over the 21 `0044-p4.json` cases that run `./hfsc/media`, the new one included | the Linux machine | exit 0, `21/21 plants caught` |
| `gofmt -l hfsc`; `go vet` and `golangci-lint run` on `./hfsc/media ./hfsc` for `GOOS` darwin, linux, windows | this macOS machine | empty; exit 0 each (six runs) |
| `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` on both 0044 records | this macOS machine | exit 0; no issue in either 0044 record |

Nothing staged or committed by this pass; no push.

### Phase P5, pass 1 (2026-12-22): stopped at step 2, before any code

The owner's word, as the coordinator quoted it: "start HFSC P5". A fresh agent, from `HEAD` `8d9cf57` (P4 pushed, CI
run 51241702844 green). The tree holds 0046 CS2 part (a)'s uncommitted files; this pass read none of them and wrote none.

P5's stop rule, quoted from the phase: "Exit: as above, plus F6's and K2's evidence for the pushed tag. Stop rule: as
above; a failed resolution of the tag through the proxy after 0048's one wait is a stop." "As above" is
[Stop rules](#stop-rules): "A check that fails twice on the same step, an unexpected tree state, or a finding outside
the phase's rows stops the phase." The coordinator's brief adds: a missing case is a stop, put to the owner with three
options. This pass stopped on that rule at step 2.

#### Gate R (go-mcp-lib `v0.2.0`)

Recorded by the coordinator on 2026-12-22:

- `git ls-remote`: `b9aa0de6c5dfeb7f9e3ec9b2941fd542f42f49e6 refs/tags/v0.2.0` and
  `bc047aad5ce7efa338e896bd5b908258537a378e refs/tags/v0.2.0^{}`.
- `go list -m github.com/maccavelli/go-mcp-lib@v0.2.0` resolves: Time `2026-12-21T19:13:22Z`, GoVersion `1.27.5`.
- In `v0.2.0`: `(*Server).RedactMeta` at `mcp/redact_meta.go:36`, `RedactedMeta` at `:78`, `ResourceError` at
  `mcp/resource_error.go:24`.

Read by this pass in the `v0.2.0` tree (the module cache, read only), the four checks this section assigns:

| Check | What the tree says | Result |
| :--- | :--- | :--- |
| The hook runs before the `Observation`, `Authorize` and `Admission` layers (G8) | `mcp/dispatch.go:115-121` calls `stripMeta` with the registered keys before `observationMiddleware` is applied (`:180-181`) and before `snapshot.wrap` (`:163`), whose chain is ingress, authorization, admission and user links (`mcp/middleware.go:16-25`); the removed values are attached only at the innermost dispatch (`:153-154`) | holds |
| `mcp.ResourceError(uri)` emits `-32602` with `data` exactly `{"uri"}` (G5) | `mcp/resource_error.go:24-33` builds `jsonrpc.Error{Code: CodeInvalidParams, Data: {"uri": uri}}`; `resourceErrorReply` (`:38-57`) sends that `Data` unchanged | holds |
| The codec bound is the frame, on encode and decode (G4) | `transport/transport.go:56-59`: "FrameBytes bounds each message in both directions, and in-process encoding and decoding follow it up to the 64 MiB hard cap"; `codec/codec.go:17,25,39` (4 MiB default, 64 MiB cap); `internal/validation/bounds.go:10-12` (the in-process 64 MiB ceiling) | holds; O5 (a) as recorded, so the stop rule does not fire |
| `v0.2.0` has four new names in total, as H26 states | `go doc -all` of `mcp`, `protocol`, `transport` and `codec` compared by a scratch Python script against 0024's Phase 0 base `23c8bca` (the module cache's `v0.1.1-0.20261215203904-23c8bca31709`): exactly four added, none removed (`mcp.ResourceError`, `transport.StdioWithLimits`, `(*mcp.Server).RedactMeta`, `mcp.RedactedMeta`), as 0025's H23 counts them. Against `v0.1.0` the same script finds six, the other two being `ImageResult` and `ResourceLinkResult`, on `main` since `2773211`, before that base | holds |

No difference: Gate R does not stop P5. The go list's `Origin.Hash` is `bc047aad…`, the peeled tag commit.

#### Step 0: re-ground

At `8d9cf57` the lines P5 cites hold: `fleet/diagnostics/tool.go:87` (`RegisterTool(server *mcp.Server, ...)`),
`fleet/orchestrator/orchestrator.go:25` (`EnvOwned`) and `:32` (`Owned`), `Makefile:69` (the race line), go-mcp-lib
`v0.2.0`'s `protocol/owned.go:873` (`ContentBlockFromAudioContent`), `scripts/fleet_boundary_check.py:9` and `:426`
(`requires-core-tag`; no `changelog-unreleased` case, so CS3 has not added it). `fleet/hfsc/hfsctest/` holds only
`testdata/`; `fleet/hfsc/hfscmcp/` does not exist.

#### Step 1: the entry (F7), in a scratch clone only

In a `git clone` of `HEAD` in the scratch directory, `fleet/`: `go get github.com/maccavelli/go-mcp-lib@v0.2.0`, then
`go mod tidy` (both `GOWORK=off`).

| Check | Host | Result |
| :--- | :--- | :--- |
| `git diff --stat` | this macOS machine | `fleet/go.mod` one line (`v0.1.0` to `v0.2.0`), `fleet/go.sum` two lines; nothing else moves |
| `go mod tidy -diff` | this macOS machine | exit 0, empty |
| `python3 scripts/fleet_boundary_check.py` | this macOS machine | exit 0; all 12 cases `ok`, `requires-core-tag` among them |
| `go list -m -json github.com/maccavelli/go-mcp-lib@v0.2.0` (`GOFLAGS=-mod=readonly`) | this macOS machine | exit 0; `Origin.Ref` `refs/tags/v0.2.0` |
| `go build ./...` (`CGO_ENABLED=0`), `go vet ./...` | this macOS machine | exit 0 each |
| `govulncheck ./...` | this macOS machine | exit 0, "No vulnerabilities found." |
| `run-on-host --host <linux-host> --need linux --no-wsl -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...` | the Linux machine | exit 0: 27 packages ok, one with no test files |
| `run-on-host --host <windows-host> --need windows -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 ./...` | the Windows laptop, native | exit 0: 27 packages ok, one with no test files (the scratch clone is `HEAD`, so CSSA's committed packages ran too) |

The tree's `fleet/go.mod` and `fleet/go.sum` were not changed: the move alone is no deliverable while step 2 is open,
and CSSA's in-flight checks read the same two files. The checked pair is kept as a patch in the pass's scratch
directory for the next pass.

#### Step 2: stopped on four open cases (for the owner)

Each case blocks code the phase's rows need. Options are recommended first, with their cost.

1. **How a producer configures `hfscmcp`.** Section 10 names `Deliver(ctx, req, src, spec, d)` and `IngesterFor(ctx)` as
   package functions (MADR:1529, :1704) and `Options.Authority`, `BrokerEndpoint` and `FrameBytes` (MADR:1146, :1556,
   :1608), but the only call that takes `Options` is `RegisterTools(server, opener, opts)` (MADR:1683), which M16 makes
   refuse under an endpoint (MADR:2463). G8 registers the grant key with `RedactMeta` "when it registers its tools"
   (MADR:2546). So a child under a broker, the one process that receives grants, has no call that registers the key or
   gives `Deliver` and `IngesterFor` its endpoint, `Store` or frame, and L1 forbids package state (MADR:486-489).
   - (a) *Recommended:* one setup call, `hfscmcp.Install(server, opts) error`, made once by every producer: it calls
     `RedactMeta("io.github.maccavelli/hfscGrant")` and installs one user link (`UseMiddleware`, never `Observation`)
     that puts the options in each request's context, where `Deliver` and `IngesterFor` read them; `Options` gains
     `Store *hfsc.Store`; `RegisterTools` calls `Install` and still refuses under `BrokerEndpoint`. Cost: one exported
     function and one field; section 10, G8 and M16 amended; two tests (`Deliver` without `Install` is an error; a second
     `Install` is refused).
   - (b) An adapter value, `hfscmcp.New(server, opts) (*Adapter, error)`, which registers the key; `Deliver`,
     `IngesterFor` and `RegisterTools` become its methods. Cost: section 10's calls change shape; no context plumbing.
   - (c) `Options` passed to every call (`Deliver(..., opts)`, `IngesterFor(ctx, opts)`), with the key registered by a
     separate exported call the host must make. Cost: G8's redaction then depends on each host remembering that call.
2. **A6's audience check has no input.** A read succeeds only when the request's principal matches the publication's
   audience (MADR:1502-1505; A6, MADR:2429). `RegisterTools` takes an `hfsc.Opener` (MADR:1683), whose `Stat` and `Open`
   return a `Descriptor` or `Object` with no audience (`fleet/hfsc/api.go:33-36`; A.2's `Descriptor`, MADR:2806); the
   Store checks none on either (`fleet/hfsc/store.go:576`, `fleet/hfsc/object.go:37`), and `Publication.Audience` is
   reachable only through `Store.All`, a full snapshot (`store.go:759`). No option names the reader's principal (the
   stdio trust scope, or an HTTP principal).
   - (a) *Recommended:* `hfsc.Descriptor` gains a documented optional `Audience`, filled by the Store's `Stat` and `Open`
     (section 3 allows a documented optional field); `hfscmcp.Options` gains `Principal func(context.Context) string`,
     nil meaning a fixed `Options.Audience` (the stdio trust scope); a mismatch is refused with `mcp.ResourceError` on a
     read and `isError` on a tool. Cost: one engine field (`fleet/hfsc/types.go`, `store.go`, `object.go` join P5's
     files); A.2 and section 10 amended.
   - (b) `RegisterTools` takes `*hfsc.Store`, and the engine exports `(*Store).Publication(ctx, id)`; the principal as
     in (a). Cost: a new engine method and a signature change; a remote `Opener` can no longer serve reads.
   - (c) A6 amended: a serving process reads only for its own stdio host, so v1 checks no per-request principal until
     HTTP serving exists. Cost: weakens a decided row; M9's "foreign" case has nothing to test.
3. **`TestDuckDuckGoConsumerContract` and L3.** Step 3 (PLAN:1175) and P2 (MADR:2503) put the test in `hfsctest` with a
   fake producer. Driving `Deliver` under a grant needs a go-mcp-lib server and client, since `RedactedMeta` returns
   values only inside go-mcp-lib's dispatch (`mcp/redact_meta.go:58-66`). MADR:402 says "Only `hfscmcp` imports
   go-mcp-lib", and `TestImportBoundaries` holds test files to it (`fleet/boundary_test.go:97-105`, `:254-296`).
   - (a) *Recommended:* L3 allows go-mcp-lib in `fleet/hfsc/hfsctest`'s `_test.go` files only; its package code (the
     fake producer, fault readers, fixtures) imports none. Cost: section 2 and L3 amended; the boundary rule and a plant
     (a go-mcp-lib import in `hfsctest`'s package code FAILs).
   - (b) `hfsctest`'s package code may import go-mcp-lib, as an in-memory MCP harness for adopters, like `httptest`.
     Cost: a second runtime package in L3's scope.
   - (c) The test moves to `hfscmcp`'s external tests, and the fake producer with it. Cost: P2's location changes in both
     records; `hfsctest` keeps only the non-MCP kit.
4. **A read whose bytes fail their part digest.** Section 10's table (MADR:1675-1681) sends a part only once verified
   against `.parts`, and lists `-32602` only for an unknown, expired, foreign or out-of-range read; the outcome of a
   failed verification (`ErrIntegrity`, `fleet/hfsc/object.go:156-160`) is not stated, and M5's plant ("the part digest
   not verified before sending") needs one.
   - (a) *Recommended:* the read fails with go-mcp-lib's internal error (`-32603`) and sends no byte; a tool answers
     `isError`. Cost: one decided row and its test case.
   - (b) `-32602` through `mcp.ResourceError(uri)`, uniform with "not found". Cost: corruption reads as absence.
   - (c) The catalog's `integrity_failure` code (2005) as the JSON-RPC error. Cost: an HFSC code on the MCP surface.

Found while reading, not open: `hfscmcp` fetches no URL (`Deliver` takes an `io.Reader`), so G49's
`TestFetchRestartRetriedOnce` is owed by P6, as G49's map row allows.

#### Not done, and why

Steps 2 to 6 were not started: no `hfscmcp` or `hfsctest` code, no `scripts/plants/0044-p5.json`, no change to
`scripts/fleet_consumer_smoke.py`, `scripts/fleet_boundary_check.py`, their tests, `fleet/boundary_test.go` or
`fleet/CHANGELOG.md`, no fuzz and no race run (no new test exists). `docs/README.md`: the 0044 PLAN row's note is a
patch against `HEAD` in the scratch directory. Nothing staged or committed by this pass; no push.

### Phase P5: deviation entry, the owner's rulings on pass 1's open cases (2026-12-22, MADR record pass 26)

A record pass only: no source, test or script changed, and nothing staged.

* **Found.** P5 pass 1 stopped at step 2 on four open cases (above), before any code.
* **Owner rulings, 2026-12-22, verbatim, recorded as MADR rows.** Case 1, "Name it hfscmcp.Live": row G60 (`hfscmcp.Live`, pass 1's
  option (a) under that name). Case 2, "Descriptor.Audience + Options.Principal (Recommended)": row G61. Case 3, "hfsctest _test.go files only (Recommended)": row G62. Case 4, "-32603, no bytes (Recommended)": row G63. MADR rows G8,
  M16, A6, M5, L3, P2 and G49 are annotated; sections 2, 9 and 10 and Appendix A.2 are amended.
* **Mapped into P5.** G60 to G63 in the rows-to-tests map and in P5's Rows; P5's steps 2 and 3 annotated.
* **Files added to P5.** `fleet/hfsc/types.go`, `fleet/hfsc/persist.go` and `fleet/hfsc/audience_test.go` (G61);
  `fleet/boundary_test.go`'s change widened to G62's case and `TestImportRefusedGoMCPLib`.
* **Plants added** (for `scripts/plants/0044-p5.json` when P5 builds): G60's four, G61's two, G62's three with its
  control, G63's three, and G64's one.
* **G49.** `hfscmcp` fetches no URL (`Deliver` takes an `io.Reader`), so `TestFetchRestartRetriedOnce` is owed by P6;
  its map row says so.
* ~~**Open, for the owner.** How G60's second `Live` on one server is refused without package state (MADR record pass
  26). P5's next pass builds the rest of G60 and stops before that check until it is ruled.~~
* **Ruled, 2026-12-22 (owner, verbatim: "Fail the request (Recommended)").** MADR row G64, mapped into P5: `TestLiveTwiceFailsRequest`
  and one plant. Nothing is open.
* **README.** The 0044 rows' note is a patch against `HEAD` in the scratch directory; `docs/README.md` is not edited.

### Phase P5, pass 2 (2026-12-22)

The owner's word, as the coordinator quoted it: "start HFSC P5", with the rulings of MADR record pass 26 on pass 1's
open cases (rows G60 to G64, committed at `d9a2463`). A fresh agent, from `HEAD` `8c00030` (the `fleet/recall`
deletion). Every gate ran in a scratch clone of `8c00030` holding only this pass's paths; the tree's uncommitted 0046
CS2 files (CSSA's pass 4) were not read, written or depended on. Nothing staged or committed; no push; no tag.

P5's stop rule, quoted from the phase: "Exit: as above, plus F6's and K2's evidence for the pushed tag. Stop rule: as
above; a failed resolution of the tag through the proxy after 0048's one wait is a stop." "As above" is
[Stop rules](#stop-rules). Steps 1 to 6 were done; step 7, the tag, is the owner's.

#### Step 0: re-ground

At `8c00030` the lines P5 cites hold as pass 1 read them at `8d9cf57`: `fleet/diagnostics/tool.go:87`,
`fleet/orchestrator/orchestrator.go:25` and `:32`, `Makefile:69`, `scripts/fleet_boundary_check.py:9` and `:426`. G61's
`fleet/hfsc/persist.go:43-57`, `store.go:589` and `object.go:66` hold, as does G64's go-mcp-lib `v0.2.0`
`mcp/redact_meta.go:33-34`. The recall deletion moved none of them.

#### Step 1: the entry (F7)

Pass 1's candidate re-checked against `8c00030` in the scratch clone: `go get github.com/maccavelli/go-mcp-lib@v0.2.0`
and `go mod tidy` in `fleet/` give `fleet/go.mod` and `fleet/go.sum` byte for byte equal to the candidate (`git diff
--no-index`, empty), so the recall deletion changed no requirement. After `hfscmcp`'s imports, `go mod tidy -diff` in
`fleet/` is still empty: the change is the one `go.mod` line and two `go.sum` lines.

#### Step 2: `hfscmcp`, each test red first

The package was first written as a stub with section 10's exported names (`Live`, `RegisterTools`, `Deliver`,
`IngesterFor`, `Link`, `Options`, `DeliveryPolicy`) and no behaviour; the tests were written against it and run:
28 of the 31 tests failed (`--- FAIL` for each), the red of rows G60, G64, M16, G8, A1, A20, A11, M1, M8, M12, M13,
M14, P5, P6, M2, M3, M4, M5, M9, G5, A6, G63, M15, M6, M11, M7, G4 and G7. Three passed against the stub and were seen
failing on their plants instead: `TestDeliverWithoutLiveFails` (G60; the stub's error is the rule's),
`TestNoInlineFallbackOnAuthFailure` (A8; the stub's error became the test tool's `isError`) and
`TestDurabilityDocumentedMeaning` (S17; the tree holds no survival claim). `FuzzManifestParse`'s seeds pass against any
parser that refuses them. Then the package was written, and the first green run left four tests failing on their own
fixtures, each corrected before any was green and none asserting less than its row: the raw reader of the 16 MiB case
now runs over the sender's 16 MiB transport (`TestReaderFrameNotBelowSender`); the double-`Live` server registers a
probe template, because go-mcp-lib refuses a read that matches no registration before any user link runs
(`TestLiveTwiceFailsRequest`); builder's calls 8 and 10 below (`TestResourceNotFoundUniform`, `TestReadCacheFields`).

In `fleet/hfsc` (G61): `Descriptor.Audience` was added first, and `TestDescriptorCarriesAudience` failed (eight
`FAIL` lines: the receipt, `Stat`, `Open(...).Descriptor()` and `All`, for two audiences); `descriptor()` then fills
it, and the package is green.

Files: `fleet/hfsc/hfscmcp/{doc,options,grant,uri,manifest,link,deliver,resources,tools,quiet}.go` and their tests
`{helpers,live,deliver,resources,tools,budget}_test.go`; `fleet/hfsc/types.go`, `persist.go`, `audience_test.go`.

| Row | Test | Red | Green |
| :--- | :--- | :--- | :--- |
| G60 | `TestLiveConfiguresChild`, `TestDeliverWithoutLiveFails`, `TestGrantHiddenFromEveryLayer` (two legs) | stub; plants | yes |
| G61 | `TestDescriptorCarriesAudience`, `TestForeignAudienceUnavailable` | field unfilled; stub | yes |
| G62 | `TestImportRefusedGoMCPLib`, `TestImportBoundaries` | four allowed cases refused; 28 refusals of `hfscmcp`'s go-mcp-lib imports | yes |
| G63 | `TestCorruptPartReadFails` | stub | yes |
| G64 | `TestLiveTwiceFailsRequest` | stub | yes |
| G8, A1, A20 | `TestGrantHiddenFromEveryLayer`, `TestGrantRoundTripParamsMeta`, `TestChildHandlerCannotSeeGrant` | stub | yes |
| A6, G5, M9 | `TestForeignAudienceUnavailable`, `TestResourceNotFoundUniform` | stub | yes |
| A8, A11 | `TestNoInlineFallbackOnAuthFailure`, `TestGrantIgnoredWithoutEndpoint` | plant; stub | yes |
| M1, F7 | `TestLinkShape` (`mcp.ResourceLinkResult`) | stub | yes |
| M2 | `TestBlobReadExact`, `TestTextReadEscapingBudget` | stub | yes |
| M3, M4, M5 | `TestOversizeReadReturnsManifest`, `TestManifestShape`, `FuzzManifestParse`, `TestPartsConcatenate` | stub | yes |
| M6, M7, M11 | `TestReadToolEncodedBound`, `TestExportOversizeNamesViews`, `TestFindBounds` | stub | yes |
| M8, F7 | `TestDeliverAutoThresholds` (`mcp.ImageResult`) | stub | yes |
| M12, M13, M14 | `TestDeliverSendsProgress`, `TestHostCancelAbortsUpload`, `TestOwnedNoGrantNoLocalLink` | stub | yes |
| M15, M16 | `TestReadCacheFields`, `TestNoChildHFSCTools` | stub | yes |
| P5, P6 | `TestStandaloneDeliverLinksAboveInlineMax`, `TestPublicationURIOpaque` | stub | yes |
| G4, G7 | `TestBudgetsFollowFrameBytes` (pipes and HTTP), `TestReaderFrameNotBelowSender` | stub | yes |
| S17 | `TestDurabilityDocumentedMeaning` | plant only (no claim in the tree) | yes |
| L1 | `TestNoImportSideEffects` (covers `hfscmcp` and `hfsctest` as written) | plants | yes |

#### Step 3: the contract test (P2) and `hfsctest`

`fleet/hfsc/hfsctest` gains package code (`doc.go`, `producer.go`: `Producer.Plan`, the fake producer, which imports
neither go-mcp-lib nor `hfscmcp`) and two test files that may import go-mcp-lib (G62):
`TestDuckDuckGoConsumerContract` (under a real broker on its endpoint: an image within `InlineMax` under a grant
links; a video's begin reserves twice its size in the broker's staging, spool's mark, row T14; a watch page answers
`not_media`; standalone, a small image inlines and one above `InlineMax` links to the own store, which serves it) and
`TestDefaultsMatchRecord` (P3, builder's call 14). `fleet/boundary_test.go`'s `importRefused` gained the go-mcp-lib
case after `TestImportRefusedGoMCPLib` was seen red. P2's and P3's tests passed when first run against the built code;
their red is their plants (Auto under a grant; row 3's window 8). G62's control holds in the tree itself: the two
`hfsctest` test files import go-mcp-lib and `TestImportBoundaries` passes.

#### Step 4: F4

`scripts/fleet_consumer_smoke_test.py` first: the stand-in names every package, and a new test,
`packages-include-hfsc`, wants the eight HFSC packages in the smoke's `PACKAGES`. Red: `build-package-missing`,
`tagged-package-missing` and `packages-include-hfsc` FAIL. Then `scripts/fleet_consumer_smoke.py`'s `PACKAGES` gains
`hfsc`, `hfsc/wire`, `hfsc/broker`, `hfsc/remote`, `hfsc/media`, `hfsc/httpsrc`, `hfsc/hfscmcp` and `hfsc/hfsctest`;
green, 17 `ok`. `python3 scripts/fleet_consumer_smoke.py` over the change: `ok consumer-build`.

#### Step 5: K2

Eleven tests first in `scripts/fleet_boundary_check_test.py` (`unreleased-*`, both engines, the missing, unknown and
malformed options, a missing heading, the empty-list control and the default run): all eleven red (exit 2, the
option unknown). Then the case `changelog-unreleased` in `scripts/fleet_boundary_check.py`, with `--version` and
`--engine` and the fixed table `hfsc` → `fleet/hfsc`, `cssa` → `fleet/cssa`; green, 48 `ok` under `python3` and under
`/usr/bin/python3` (3.9.6). Run here: `python3 scripts/fleet_boundary_check.py --case changelog-unreleased --version
fleet/v0.3.0 --engine hfsc` → `ok changelog-unreleased`, with `ok changelog-source` and `ok no-old-path`. CS3 had not
added the case (pass 1's step 0), so P5 adds it under the pinned name and options.

#### Step 6: the CHANGELOG

`fleet/CHANGELOG.md` gains the `## v0.3.0` entry (`<tag>` = `fleet/v0.3.0`; no `fleet/v*` tag after `fleet/v0.2.0`
exists): the eight HFSC packages and the three shared internal ones, the new direct requirements (F2), the
`fleet/recall` removal, AF7's mention of AF5 and AF6, and the fourteen `fleet/cssa` package directories present at
`8c00030` as "unstable, unreleased" (builder's call 16). The `changelog-source` phrase is not repeated.

#### Builder's calls inside the rulings (each for the owner to confirm or overrule)

1. **Mode names.** Section 10's modes `Auto`, `Link` and `Inline` are `ModeAuto`, `ModeLink` and `ModeInline`:
   `Link` is already the function that builds a link, and one package cannot hold both. `ModeAuto` is the zero value,
   so `DeliveryPolicy{}` is Auto.
2. **`IngesterFor`'s shape.** `IngesterFor(ctx) (hfsc.Ingester, func() error, error)`: the second value releases what
   the call opened (the broker session; a no-op for the own store). Section 10 names the call, not its results.
3. **Owned with no grant (M14).** `hfscmcp` reads no environment (L1) and L3 refuses `fleet/orchestrator` in its scope,
   so it cannot call `Owned()`. A child under an endpoint that gets no grant has no link: it inlines within the class
   `InlineMax` through its own `Store` when it has one (never reading more of the source than `InlineMax` and one
   byte), else answers `isError`. A host that runs `Owned()` without an endpoint passes no `Store`, which G60 states
   ("nil means none, row M14"): every delivery is then an `isError`. `TestOwnedNoGrantNoLocalLink` covers both.
4. **The own store's audience.** A delivery to the own store with an empty `IngestSpec.Audience` takes the request's
   reader principal (`Principal(ctx)`, else `Options.Audience`), so its link reads back under A6. Under a grant the
   broker sets the audience. Seen failing on its plant (the fill removed, `TestStandaloneDeliverLinksAboveInlineMax`).
5. **Option checks.** `Live` refuses a `FrameBytes` outside 0 to 16 MiB, or one whose part is under 64 KiB, and an
   `Authority` that is not a lowercase host name; `RegisterTools` also needs an `Authority`. They come before
   `RedactMeta`, whose and `UseMiddleware`'s errors `Live` returns unchanged.
6. **Auto on an image.** An image whose dimensions the validator did not report (0), or one that is download-only (no
   `image` export), links: it cannot be shown to be within the long-edge limit. Video and audio link in every mode;
   `Inline` on a class with no inline form (document, binary) is an `isError`.
7. **Failures.** `Deliver` returns an error only for `ErrNotLive`; any other failure is an `isError` naming the catalog
   name (`wire.FromError`), never the engine's text, which may name a path.
8. **Unmatched URIs.** A read of a URI that none of the three templates matches never reaches `hfscmcp`: go-mcp-lib
   refuses it with `-32602`, data exactly `{"uri"}`, and its own message, "Resource not found".
   `TestResourceNotFoundUniform` checks code and data for those, and message identity among the template-matched
   (publication) cases, which `hfscmcp` answers through `mcp.ResourceError`.
9. **A corrupt object.** The engine marks an object corrupt at its first failed part digest (S13), after which every
   read of it is unavailable (`-32602`, M9); `TestCorruptPartReadFails` therefore corrupts one object per read kind.
10. **Result `_meta`.** go-mcp-lib puts `io.modelcontextprotocol/serverInfo` in every result's `_meta`;
    `TestReadCacheFields` allows that member only.
11. **`hfsc_find`.** It scans the whole object through RE2's reader API (linear time, constant memory), stops at
    `max_matches` with `truncated` and `scanned_bytes` at the next match's start, refuses a pattern over 256 bytes in
    the handler too (the schema's `maxLength` counts characters), and answers an `isError` when its result would pass
    `FrameBytes − envelope` (section 10's tool-result check).
12. **`hfsc_read`.** An offset inside a rune moves forward to the next rune start, which the result's `offset` reports.
13. **Views.** `hfsc_export`'s views need `Options.Store` (`Derive` is a `Store` method); `Preview` is made only for an
    own-store link, and a failed preview leaves the link with a text block naming why. No row maps `Preview`.
14. **P3's test.** `TestDefaultsMatchRecord` lives in `hfsctest` (P5's files name no `broker` test file). It reads
    section 6's frame plan from the begin results a broker sends a `remote.Client` through a tap endpoint
    (`fleet/internal/ipc`), and section 7's exported values (frame ceilings, slots, timers); the broker's unexported
    no-progress and frame-write bounds stay pinned by T10 and G28 in `broker`.
15. **K2's default run.** With no `--case` and neither option, `fleet_boundary_check.py` prints `skip
    changelog-unreleased` and does not fail, so CI's unchanged boundary step stays green; named with `--case`, a
    missing or unknown option is a `FAIL` naming it.
16. **The CHANGELOG.** The `## Unreleased` entry (the `fleet/recall` removal) is folded into the `## v0.3.0` entry,
    since `fleet/v0.3.0` will carry it; its sentence "`go.mod` and `go.sum` are unchanged" reads "The removal changed
    no requirement", since `v0.3.0`'s `go.mod` does change. The CSSA list is the packages at `8c00030`; a CSSA package
    added before the tag (CS2's `fleet/cssa/export`, in flight) must join it, and K2's case at the tag step fails
    until it does.
17. **The fake producer.** `hfsctest`'s package code declares its own `Kind` and `Mode` strings and imports neither
    go-mcp-lib nor `hfscmcp`, so it carries no go-mcp-lib dependency even indirectly; the test maps `Mode` to
    `hfscmcp`'s.
18. **M9's -32002 plant.** go-mcp-lib `v0.2.0` gives a resource handler no way to send `-32002`; the plant is a
    `-32602` without the uniform data (go-mcp-lib's `TypedError`), which the test catches on the data.

#### Deviations inside the pass (2026-12-22)

* **Python 3.9.** P5's hosts line runs the two Python test files under `/usr/bin/python3` (3.9). Both failed to load
  there at `8c00030`, before this pass (`TypeError: unsupported operand type(s) for |` at
  `scripts/fleet_consumer_smoke_test.py:112` and `scripts/fleet_boundary_check_test.py:150`, the module-level
  `Test = Callable[[Path], str | None]`). Both lines now quote the annotation (`"str | None"`); nothing else changes.
  Both files are in P5's files; for the owner to confirm.
* **Lint.** The first `make lint` (three `GOOS`, this macOS machine) found 23 issues in `hfscmcp`, all fixed before the
  final runs without a behaviour change: errors discarded with `_ =` now go through a `discard` helper (`quiet.go`, the
  `broker` and `hfsc` pattern), two `jsonv2.Marshal` errors and one content-block error are handled, three goconst
  constants, two De Morgan rewrites and one bound rewritten, one test helper's unused method removed and one test
  variable's ineffectual assignment dropped. M8's plant was re-anchored to the constant; its meaning is unchanged.
* **Markdown.** `markdownlint` (MD004) wants dash bullets: `fleet/CHANGELOG.md`'s lists use `-`, which K2's case
  reads as it reads `*`. K2's two entry plants were re-anchored to the dashes and the four K2 cases re-run on this
  macOS machine after the change: 4/4 CAUGHT.

#### Plants (`scripts/plants/0044-p5.json`, 59 cases)

One case per plant of P5's rows in the rows-to-tests map, record pass 26's twelve (G60's four, G61's two, G62's
three, G63's three) and G64's one, plus builder's call 4's. The controls are not plants: G62's (a go-mcp-lib import
in an `hfsctest` test file) holds in the tree, whose two `hfsctest` test files import it while `TestImportBoundaries`
passes; K2's (no package of the other engine, an empty list) is `unreleased-control-empty` in
`scripts/fleet_boundary_check_test.py`.

| Host | File | Result |
| :--- | :--- | :--- |
| The Linux machine (`run-on-host --need linux --no-wsl`) | 59 cases, before the lint fixes | 59/59 CAUGHT |
| The Windows laptop, native (`run-on-host --need windows`) | 58 cases (before builder's call 4's) | 58/58 CAUGHT |
| The Windows laptop, native | the final 59 cases, on the final code | 59/59 CAUGHT |

#### Runs by host

| Run | Host | Result |
| :--- | :--- | :--- |
| `go test` of `fleet/hfsc`, `hfsc/hfscmcp`, `hfsc/hfsctest`, the fleet root package (single packages) | this macOS machine | exit 0 |
| `FuzzManifestParse`, `run-heavy -- env GOWORK=off go -C fleet test -run '^$' -fuzz '^FuzzManifestParse$' -fuzztime 10m ./hfsc/hfscmcp` | this macOS machine | exit 0: 34,346,885 executions, 653 interesting inputs, no failure |
| Native CI steps (build, vet and test of both modules, consumer smoke) | this macOS machine | each exit 0 |
| `make lint` under `GOOS` linux, windows and darwin, final code | this macOS machine | exit 0 each, `0 issues.` for both modules |
| `python3` and `/usr/bin/python3` (3.9.6): `fleet_boundary_check_test.py`, `fleet_consumer_smoke_test.py` | this macOS machine | 48 and 17 `ok`, exit 0, each interpreter |
| `release_install_check_test.py`; `install_ps1_test.py --shell pwsh` (pwsh is not on the Linux machine) | this macOS machine | 7 passed; exit 0 |
| `go test ./...` in `fleet/` | the Windows laptop, native | exit 0, every package ok (one with no test files) |
| Native CI steps (build, vet and test of both modules, consumer smoke, the PowerShell 7 and 5.1 harnesses) | the Windows laptop, native | each exit 0 |
| Linux CI steps (`run-on-host --need linux --no-wsl --race --with-git`): Go pin, `gofmt`, `go mod tidy -diff` root and fleet, vet and test of both modules, consumer smoke, the POSIX installer checks, the workflow contract and its tests, the fleet boundary check (12 cases ok, `changelog-unreleased` skipped without options) and its tests, the fault scan's tests, its static check and its strace run, `govulncheck ./...` in both modules | the Linux machine | each exit 0 |
| Linux CI `make lint` ×3 | the Linux machine | exit 2, the 23 issues above, on the code before the lint fixes |
| `make race` (twice: in the CI run, then alone) | the Linux machine | **exit 2 both times**: `TestBudgetsFollowFrameBytes` FAILs, `budget_test.go:76: transport.IO object of readMax bytes: read: mcp: cancelled: operation cancelled` after 66.30 s; `hfscmcp` 365 s under `-race`; every other package ok |
| `GOMAXPROCS=2 go test -race -count=50` of `hfscmcp` and `hfsctest` | this macOS machine | cancelled after 50 min with no package finished: at about 365 s a pass under `-race`, 50 passes cannot fit the 2-hour cap |

#### Stopped: the race run (for the owner)

The same step failed twice: `make race` on the Linux machine, both times `TestBudgetsFollowFrameBytes` (row G4). Under
`-race` its 12,533,760-byte read over `transport.IO` takes longer than the 60 s the test's context allows
(`deadline(t)` in `helpers_test.go`, a hang detector, not a timing measure), so the context ends the read and the test
fails; it passes in every plain run (this macOS machine, the Linux machine, the Windows laptop). It is new in this
pass, not pre-existing. Options, recommended first:

1. *Recommended:* the G4 and G7 transfers above 4 MiB run under the test's own context (`t.Context()`), bounded only
   by `go test -timeout`, and the 60 s context stays on every other call. No assertion changes. Cost: a hung transfer
   there is reported at the suite's timeout rather than at 60 s; the 50-run race repeat also needs the large-transfer
   tests counted apart (`-run` without them at 50, with them at the count the cap allows).
2. A progress watchdog in place of the fixed bound: the test fails when the transfer makes no progress for a set
   time. Cost: go-mcp-lib exposes no transfer progress to a reader, so the watchdog would wrap the pipes; more test
   code to review.
3. Keep the 60 s bound and run `make race` on a host fast enough to meet it. Cost: the test's result depends on the
   host, which the record's "no wall-clock deadline decides" rule forbids; not a real option, listed for completeness.

Doing nothing leaves `make race` red on Linux, so CI's race job fails and P5 cannot exit.

#### Not done, and why

The code is kept as a patch against `8c00030` in the pass's scratch directory (32 files, 6,525 insertions and 24
deletions); the working tree holds only this entry, because `fleet/go.mod` and `fleet/go.sum` are read by CSSA's
in-flight checks and P5 has not exited. The race repeat at 50 runs was not completed (above). Linux plants were not
re-run after the lint fixes (the Windows laptop ran the final file on the final code). Step 7, the tag, is the
owner's. Nothing staged or committed; no push.

### Phase P5: deviation entry, pass 2's race failure (2026-12-23)

* **Found.** `make race` on the Linux machine failed twice in pass 2 on the same step: `TestBudgetsFollowFrameBytes`
  (row G4) moves a 12,533,760-byte object (12.5 MB) over `transport.IO`, which takes about 66 s under `-race` there,
  and the test's 60 s context (`deadline(t)` in `helpers_test.go`, meant only to catch a hang) ended the read, so the
  context, not the row, decided the result. The failure was new in pass 2; it is not pre-existing.
* **Owner ruling, 2026-12-23, verbatim:** "Bound large transfers by go test -timeout (Recommended)". The option read:
  "Pass 3: run the G4/G7 transfers above 4 MiB under t.Context(), with no assertion changes, so no wall-clock deadline
  decides the result. The 50-run race repeat targets the new goroutine tests only, at a count that fits the cap."
  Pass 2's option 1 above is the one chosen.
* **What changes.** Test plumbing only, in `fleet/hfsc/hfscmcp/budget_test.go`: each G4 and G7 client-session call
  that moves more than 4 MiB takes `t.Context()`, so it is bounded only by `go test -timeout`; every other call keeps
  the 60 s `deadline(t)`. No assertion, row, MADR decision or file list changes, so the MADR is not amended.
* **This is P5's third build pass**, which the owner allowed in the ruling above.

### Phase P5, pass 3 (2026-12-23)

The owner's word, as the coordinator quoted it: "Bound large transfers by go test -timeout (Recommended)" (the
deviation entry above). A fresh agent, from `HEAD` `8c00030`. Pass 2's code (32 files) was applied to the working tree
from its patch (`git apply --check`, then `git apply`, both clean); every gate ran in a scratch clone of `8c00030`
holding only P5's paths. CSSA's uncommitted files were not read, written or depended on. Nothing staged or committed;
no push; no tag.

#### The change

`fleet/hfsc/hfscmcp/budget_test.go` only. The transfers above 4 MiB in G4 and G7 run under `t.Context()`, bounded
only by `go test -timeout`: `readOver` (G4's two 12,533,760-byte reads and two 8,388,608-byte part reads, over
`transport.IO` and HTTP; G7's 5 MiB read with both peers at 16 MiB) and G7's 5 MiB `ReadResource` to the default-frame
reader. Unchanged, under the 60 s `deadline(t)`: the HTTP `Connect`, `connect`'s handshakes, and G7's `small.Wait`
(waiting for the session to end, not a transfer). G7's `raw` reads had no context bound before and have none now. No
assertion changed. `gofmt -l` is empty and `go vet ./hfsc/hfscmcp` is clean. This changes plumbing, not a check, so it
has no red of its own. Its red is pass 2's failure, and the two plants that run these tests were run again (below).

#### Results

| Run | Host | Result |
| :--- | :--- | :--- |
| `go test -count=1 ./hfsc/hfscmcp ./hfsc/hfsctest` | this macOS machine | exit 0 |
| `go test -race -count=1 -v -run '^(TestBudgetsFollowFrameBytes\|TestReaderFrameNotBelowSender)$' ./hfsc/hfscmcp` (`run-on-host --no-wsl --race`) | the Linux machine | **exit 1**: `--- PASS: TestBudgetsFollowFrameBytes (417.63s)`, then `panic: test timed out after 10m0s` with `TestReaderFrameNotBelowSender (3m2s)` still running; `FAIL ... hfscmcp 600.180s` |
| G4's and G7's plants (`plant.py`, the two cases from `0044-p5.json`) | this macOS machine | 2/2 CAUGHT |
| `plant.py scripts/plants/0044-p5.json`, the final code | the Windows laptop, native | 59/59 CAUGHT |
| Native CI steps (build, vet and test of both modules, consumer smoke) | this macOS machine | each `ok` |
| Native CI steps, plus the PowerShell 7 and 5.1 harnesses | the Windows laptop, native | each `ok` (9 steps) |
| `make lint` under `GOOS` linux, windows and darwin; `install_ps1_test.py --shell pwsh`; `release_install_check_test.py` | this macOS machine | each `ok`; `0 issues.` for both modules under each `GOOS` |
| `make check-records`; `markdownlint-cli2` on this PLAN and `fleet/CHANGELOG.md` | this macOS machine | exit 0 each |

#### The race repeat: which tests, and N

The new tests whose own code starts a goroutine, a timer or a callback that runs on another goroutine: in
`hfscmcp`, `TestLinkShape`, `TestLiveConfiguresChild`, `TestGrantHiddenFromEveryLayer` and
`TestNoInlineFallbackOnAuthFailure` (`startBroker`: a serving goroutine and a 30 s hang timer),
`TestHostCancelAbortsUpload` (a goroutine and `context.AfterFunc`) and `TestDeliverSendsProgress` (a progress
callback); in `hfsctest`, `TestDuckDuckGoConsumerContract` (`startBroker` and a goroutine) and
`TestDefaultsMatchRecord` (`startBroker` and the tap endpoint's relay goroutines). The other new tests start none.
G4 and G7 are left out of the repeat, as the ruling says.

One `GOMAXPROCS=2 -race -count=1` pass of the eight on this macOS machine took 8.4 s of test time (hfscmcp 7.2 s and
hfsctest 4.6 s as packages). Fifty passes fit the 2-hour cap with a wide margin, so N = 50.

| Run | Host | Result |
| :--- | :--- | :--- |
| `GOMAXPROCS=2 go test -race -count=50` of the eight (`run-heavy`) | this macOS machine | exit 0: hfscmcp 242.0 s, hfsctest 124.8 s; no `FAIL`, no `DATA RACE` |
| The same, with `-timeout 110m` so the 2-hour cap is the bound (`run-on-host --no-wsl --race`) | the Linux machine | exit 0: hfscmcp 539.2 s, hfsctest 257.3 s; no `FAIL`, no `DATA RACE` |

#### Stopped: `go test`'s default timeout decides the race run (for the owner)

The ruling bounds the large transfers by `go test -timeout`. `make race` (`Makefile:69`) passes no `-timeout`, so
that bound is `go test`'s default of 10 minutes for each test binary. On the Linux machine, under `-race` (its probe
reported three Go jobs on the host when the run was claimed), G4 alone took 417.63 s, and G7 had run 3 min 2 s when
the 10-minute default stopped the binary. Those two tests alone passed 600 s, before the 28 other `hfscmcp` tests (and
one fuzz seed corpus) that `make race` runs in the same binary. In pass 2 the whole package took 365 s, with G4 cut
off at 66 s. The 60 s context no longer decides the result, but the 10-minute default does, and how long G4 and G7
take under `-race` depends on the host's load. That is the "no wall-clock deadline decides" rule again, one level up.
Not pre-existing: G4 and G7 are new in P5. `make race` was not run, because this run already shows the binary going
past the default. The Linux CI list, which includes `make race`, was therefore not run either. Options, recommended
first:

1. *Recommended:* give the fleet line of `make race` (`Makefile:69`) an explicit `-timeout` sized from a measured
   `-timeout 0` run of `hfscmcp` under `-race` on the Linux machine (twice the measured time, for example), and add
   `Makefile` to P5's files. CI's race job runs `make race`, so it picks up the same bound. Cost: one Makefile line
   and one measuring run. A hang in any fleet package is then reported at that bound, not at 10 minutes. This is the
   ruling's own mechanism ("bounded by go test -timeout") made explicit. The PLAN's stop rules list "a widened
   timeout" as a workaround, so the owner decides whether this counts as one.
2. Give `hfscmcp` its own `make race` line with the explicit `-timeout`, and keep the 10-minute default on every
   other fleet package (`./...` minus `hfscmcp` is listed with `go list`). Cost: a longer Makefile target that must
   be kept in step with the package list. A hang anywhere else is still reported at 10 minutes.
3. Pass 2's option 2, the progress watchdog, does not help on its own: `go test`'s default still stops the binary at
   10 minutes, so option 1 or 2 is needed anyway. It is listed only to rule it out.

Doing nothing leaves `make race` red on a loaded Linux host (and, with the same 10-minute default, possibly on CI's
runner), so P5 cannot exit.

#### Not done, and why

`make race` and the Linux CI list (above). The plants were not run again on the Linux machine; the Windows laptop ran
all 59 on the final code. The second Windows laptop did not answer ssh, so the plants ran on the first. Step 7, the
tag, is the owner's. The README row's note is a patch against `HEAD` in the scratch directory; `docs/README.md` is not
edited. Nothing staged or committed; no push.

### Phase P5: deviation entry, the race lines' timeout (2026-12-23)

* **Found (pass 3, above).** The ruling of 2026-12-23 bounds G4's and G7's large transfers by `go test -timeout`, and
  `make race` (`Makefile:69`) sets none, so the bound is `go test`'s default of 10 minutes per test binary. Under
  `-race` on the Linux machine G4 alone took 417.63 s and the `hfscmcp` binary hit the default. Not pre-existing: G4
  and G7 are new in P5.
* **Owner ruling 1, 2026-12-23, verbatim:** "Explicit -timeout on the fleet race line". This is pass 3's option 1:
  an explicit `-timeout` on `make race`'s fleet line, sized from a measured `-timeout 0` run on the Linux machine, with
  `Makefile` added to P5's files. [Stop rules](#stop-rules) list "a widened timeout" among the workarounds that are never
  offered. Pass 3 put that to the owner, and the owner chose it knowing this. It is recorded here as the owner's
  decision, not as a workaround taken by a builder.
* **Pass 4 (2026-12-23): stopped before writing anything.** A fresh agent found that 0048's row G20 ("`makefile-modules`
  (the five lines, exactly)") and section 11's "Fleet legs" table require each `Makefile` fleet line to be "the root
  line, run in `fleet/` with `GOWORK=off`". A `-timeout` on the fleet line alone fails `fleet_boundary_check.py`. In a
  scratch clone of `b885a26` with P5's paths and `-timeout 30m` on the fleet line only, `makefile-modules` printed
  `FAIL makefile-modules: race: no fleet line 'cd fleet && CGO_ENABLED=1 GOWORK=off go test -race -count=1 -tags
  magictoolstestseam ./...' after the root line` and `FAIL makefile-modules: race: another fleet line [...]`. The same
  line is pinned in 0048's MADR (section 11, rows G5 and G20), in two of `scripts/plants/0048-fleet-move.json`'s plants
  and in the `MAKEFILE` fixture of `scripts/fleet_boundary_check_test.py`. CI reaches the line only through `make race`
  (`ci.yml`, the `race` job; `ci_contract_check.py` CC7), so no workflow change is needed either way.
* **Owner ruling 2, 2026-12-23, verbatim:** "Same -timeout on both race lines (Recommended)". The option read: "The
  root and fleet race lines (Makefile:68 and :69) both get the measured -timeout, so the fleet line stays 'the root
  line run in fleet/'. Dated amendment to 0048's G5/G20 and section 11; update the check's table, its fixture and two
  0048 plant anchors. The root race run's bound changes too."
* **What changes.** `Makefile:68` and `:69` carry one `-timeout`, taken from a measured `-timeout 0` run of both lines
  on the Linux machine (pass 5 below). `MAKEFILE_LEGS` in `scripts/fleet_boundary_check.py` and the `MAKEFILE` fixture
  of `scripts/fleet_boundary_check_test.py` carry the same lines, and so does the G5 plant's anchor in
  `scripts/plants/0048-fleet-move.json`. 0048's MADR gets a dated amendment to section 11's table and rows G5 and G20.
  No assertion is loosened: `makefile-modules` still wants each fleet line to be its root line run in `fleet/`.
* **Files added to P5.** `Makefile`, `docs/decisions/0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md`
  and `scripts/plants/0048-fleet-move.json`. `scripts/fleet_boundary_check.py` and its test were already P5's.
* **Passes.** Passes 4 and 5 are P5's fourth and fifth build passes. The owner allowed them in the rulings above.

### Phase P5, pass 5 (2026-12-23): stopped at the measurement, a hang in `TestLinkShape`

The owner's word, as the coordinator quoted it: the two rulings in the deviation entry above. A fresh agent started
from `HEAD` `b885a26`. The 33 paths of passes 2 and 3 were copied from the working tree into a scratch clone of
`b885a26`, and every run used that clone (`git status` there lists exactly those paths). CSSA's uncommitted files
were not read, written or depended on. Nothing staged or committed; no push; no tag.

#### Step 1: records

Done before any run: the deviation entry above, P5's files annotated, and a dated amendment to
`0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md`. That amendment adds section 16, annotates
section 11's "Fleet legs" `race` row and rows G5 and G20, and adds a closing note. It records `<T>` as not yet set,
because step 2 stopped. 0048's PLAN cites `make race` and "the `race` fleet line" but never the line's text (its map
row G5 and Phase 2's step list), so it gets no note.

#### Step 2: the measurement (stopped)

| Run | Host | Result |
| :--- | :--- | :--- |
| `run-on-host --host <the Linux machine> --no-wsl --race -- env CGO_ENABLED=1 GOWORK=off go -C fleet test -race -count=1 -timeout 0 -tags magictoolstestseam ./...` | the Linux machine | **no result**: 27 packages `ok` and one with no test files; `hfscmcp` stopped making progress. See below. |

Every other fleet package passed: `hfsctest` 6.876 s, `hfsc` 7.027 s, `media` 11.900 s, `cssa/redact` 40.290 s, and
every other package under 10 s. `hfscmcp`'s test binary ran for 1,954 s. Its CPU time stayed at 644 s across two
reads 94 s apart. Its state was `Sl` in `futex_do_wait`, and the host's load average was 0.05. So it had stopped, and
was not just slow. A `SIGQUIT`, sent only to that binary of this run, printed its goroutines.
`hfscmcp` then reported `FAIL ... 1965.870s`, and the run exited 1 after 2,071 s.

* `TestLinkShape` (`deliver_test.go:145`) called `startBroker`, which reached `t.Fatalf("broker did not listen: %v",
  err)` at `helpers_test.go:475`, so `ListenAndServe` had returned before it listened. The `FailNow` then ran the
  cleanup that `startBroker` registered. That cleanup blocked for 22 minutes in `<-done` at `helpers_test.go:467`.
* That is a defect in the test helper. `done` is a one-slot channel that `ListenAndServe`'s goroutine writes once.
  The `select` at `:474` has already taken that one value, so the cleanup's second receive at `:467` can never
  return. A broker that fails to listen therefore hangs the test binary instead of failing it. Under `go test`'s
  default the binary would time out after 10 minutes, and under any `-timeout <T>` it would time out at `<T>`.
* The listen error itself is not in the log. Without `-v`, `t.Fatalf`'s text is buffered until the test ends, and the
  test never ended. A `-v -run '^TestLinkShape$'` diagnostic was queued on the Linux machine (15 jobs deep) and
  withdrawn before it ran.
* Not seen before: `TestLinkShape` passed in pass 2's `make race` on the Linux machine and in pass 3's `-race
  -count=50` repeat there. The failure is intermittent or depends on the host's state, and its trigger is not known.
  The helper defect is in P5's code, new in pass 2, and not pre-existing.
* For the timeout, as a rough bound only: `goroutine 1` had waited 22 minutes on `TestLinkShape` when the dump was
  taken, so the tests before it in `hfscmcp` (G4 and G7 in `budget_test.go` among them) took about 10 minutes there.
  That is not a measurement and does not size `<T>`.

The run held the Linux machine's queue for about 20 minutes while the binary sat idle.

#### Stopped (for the owner)

The step failed on an unexpected state, not on the timeout it set out to measure. `<T>` cannot be measured while
`hfscmcp` can hang. Options, recommended first:

1. *Recommended:* a sixth P5 pass fixes `startBroker` so that a broker that fails to listen is a `FAIL` naming its
   error, never a hang. The cleanup must not receive `done` a second time once the `select` has taken its value. The
   fix is seen red first on a plant that makes `ListenAndServe` fail. Then `TestLinkShape` runs under `-race -v` on
   the Linux machine to surface the listen error, which is fixed under its row or put to the owner, and pass 5's
   steps 2 to 5 resume. Cost: a test-helper change in `fleet/hfsc/hfscmcp/helpers_test.go` (P5's files), one plant,
   the `hfscmcp` plants re-run, and a Linux measuring run of about 35 minutes or more.
2. A diagnostic first, with no code change: one `-race -v` run of `hfscmcp` on the Linux machine, with a bounded
   `-timeout`, to read the listen error before choosing the fix. Cost: one queued Linux run. The hang stays until a
   later pass, and that pass is still needed.
3. Measure anyway with `TestLinkShape` left out (`-skip`). This is a workaround (a skipped test). It is listed only to
   rule it out.

Doing nothing leaves `make race` able to hang `hfscmcp` until the binary's timeout, so the race job can fail at any
bound, and P5 cannot exit.

#### Not done, and why

Everything after step 2: the root race measurement, `<T>`, the `Makefile` lines, `MAKEFILE_LEGS`, the test fixture,
the G5 plant anchor, the boundary check and its planted mismatch, the 0048 `Makefile` plants, `ci_contract_check.py`,
`make race`, the Linux CI list, and the PowerShell steps. By the owner's ruling of 2026-12-23, those steps run on a
Windows laptop, not on this macOS machine. The 59 P5 plants were not re-run, since no file they touch changed. The
README row's note is a patch against `HEAD` in the scratch directory, and `docs/README.md` is not edited. Nothing
staged or committed; no push.

### Phase P5: deviation entry, the record review's rulings (2026-12-23, MADR record pass 27)

* **Found.** Pass 5 stopped on a hung `TestLinkShape`. The owner stopped P5 for a record review, verbatim: "Stop P5 for
  a record review". The review (session scratch, not committed) traced three of P5's five stops to G4 and G7 moving
  12.5 MB-scale payloads under `-race`, and two to record gaps found only at run time. It found the `startBroker` hang
  in both helpers, three more waits that hang instead of failing, a Linux socket-path off-by-one in
  `fleet/internal/ipc`, and two missing cases (G63's tool legs; an empty audience).
* **Owner rulings, 2026-12-23, verbatim, on the review's four questions.**
  1. "Fix all of them (Recommended)". Each site below is fixed, and each fix is seen failing first on a plant (a hang
     on the old code, a `FAIL` naming the cause on the new). Errors print as `%v (%T)`.
     - `fleet/hfsc/hfscmcp/helpers_test.go:445-480`, `startBroker`: its cleanup received `ListenAndServe`'s one result
       a second time. Plant: `ListenAndServe` failing before it listens.
     - `fleet/hfsc/hfsctest/consumer_contract_test.go:60-88`, `startBroker`: the same defect, the same plant.
     - `fleet/hfsc/hfsctest/consumer_contract_test.go:286-306`: the video goroutine calls `decode`, whose `t.Fatal`
       ends only that goroutine, so `<-videoDone` at `:305` waits forever. The goroutine now sends the raw result,
       decoded on the test goroutine.
     - `fleet/hfsc/hfscmcp/deliver_test.go:322-331`, M13: `<-cancelled` and `<-returned` had no bound; each is now a
       30 s hang detector that FAILs, releasing the source first.
     - `fleet/hfsc/hfscmcp/helpers_test.go:219`, `rawServerLimits`: both pipe ends are closed, and `Shutdown` runs
       under a 30 s context whose error is reported.
     - `fleet/hfsc/hfsctest/defaults_test.go:44-81`, `startTap`: the cleanup closes the connections it relays before
       it waits for the relays.
  2. "Print it, fix it, include ipc (Recommended)". The broker's listen error is printed and its cause fixed wherever
     it lies, `fleet/internal/ipc` and `fleet/hfsc/broker` included. The Linux socket-path limit in
     `fleet/internal/ipc/listen_unix.go:41-47` and `:58-59` becomes 107 (MADR row G66).
  3. "Trim G7 and G4 (Recommended)". G7's frame loop (`budget_test.go:100-114`) runs frames 0 and 1 MiB only; G4 reads
     its 8 MiB part over `transport.IO` only. The properties tested do not change. The `-timeout` stays, sized on the
     smaller run.
  4. "Empty audience = public, test G63 tools (Recommended)". MADR row G65 (an empty audience restricts no reader,
     remote descriptors included) and G63's two tool tests, each with its plants.
* **Pre-ruled for this pass (the review's six record problems).**
  1. *Files.* `fleet/internal/ipc/**` and `fleet/hfsc/broker/**` join P5's files for the listen fix, by ruling 2 (the
     phase's Files paragraph is annotated).
  2. *`make race`'s length.* `make race` runs both lines, each binary bounded by `-timeout <T>`. The run goes through
     `run-on-host --host <the Linux machine> --timeout <S>`, where `<S>` is at least twice the two measured lines'
     sum, and `--timeout` is passed whenever that is above `run-heavy`'s 7,200 s cap.
  3. *Measuring `<T>`.* Both lines are measured with `-timeout 0` under `-race` on the Linux machine, each when its
     queue is empty or nearly so. The queue depth and the host's load are recorded with the timing. `<T>` is one value
     for both lines, with clear headroom over the slowest test binary measured, since `go test -timeout` bounds each
     binary.
  4. *The `hfsctest` sites.* They are named above: `consumer_contract_test.go:60-88` and `:286-306`, and
     `defaults_test.go:44-81`.
  5. *Exit.* P5 exits only after the owner's commit, push and tag (F6, K2). This pass ends at "ready for the owner's
     commit"; that is not an unfinished pass.
  6. *Pass count.* This is P5's sixth build pass, past the third-pass stop, by the owner's word above ("Stop P5 for a
     record review", then the four rulings).
* **Recorded.** MADR record pass 27: rows G65 and G66, decided; rows A6, G4, G7 and G63 annotated; the grounding
  table's and section 7's Linux limit corrected to 107; 233 rows, 229 decided, 4 out of scope. This PLAN: G65 and G66
  in the map and in P5's Rows; G4's, G7's, G63's and A6's map lines annotated; P5's Files annotated.
* **Not a row.** A broker that fails to listen is a `FAIL` naming its error, not a hang. That is test plumbing, as are
  the other hang fixes, and this entry carries it.
* **0048.** Ruling 2 of 2026-12-23 ("Same -timeout on both race lines (Recommended)") names "two 0048 plant anchors".
  Pass 5's 0048 section 16 kept the G17 anchor unchanged as a prefix. This pass updates both anchors, G5's and G17's,
  as the ruling's words say. Section 16 is annotated.

### Phase P5, pass 6 (2026-12-23)

The owner's word, as the coordinator quoted it: the four rulings in the deviation entry above. A fresh agent, from
`HEAD` `b885a26`. The records came first (the entry above; MADR record pass 27), then the code. Every gate ran in a
scratch clone of `b885a26` holding only P5's paths (39 after this pass). CSSA's uncommitted files were not read,
written or depended on. Nothing staged or committed; no push; no tag. This pass ends at "ready for the owner's commit".

#### The listen error and its cause

Printed by the fixed helper (`%v (%T)`), in a diagnostic of 300 runs of `TestLinkShape` and `TestDefaultsMatchRecord`
on the Linux machine with the pass 5 `ipc` code: 8 of the 300 `TestLinkShape` runs FAILed, each in about 0.1 s, none
hung, each with `broker did not listen: listen unix <tmp>/TestLinkShape<8 digits>/002/root/instances/<32 hex>/run/broker.sock:
bind: invalid argument (*net.OpError)`; `TestDefaultsMatchRecord` passed all 300. The reviewer's own reproduction on
that machine printed the same error. Each such path is 108 bytes: the test's temporary directory there makes the
socket path 100 bytes plus the digits of `t.TempDir()`'s random suffix, so an 8-digit suffix (about 2 % of runs) gives
108, which `pathLimit`'s 108 let through to `bind`, and Go refuses with `EINVAL` (`syscall/syscall_linux.go:559-561`).
That is the intermittent failure of pass 5. The fix is row G66: `fleet/internal/ipc/listen_unix.go`'s Linux limit is
107, so a 108-byte path takes the temp fallback. No `broker` file changed.

| Test | Red | Green |
| :--- | :--- | :--- |
| `TestSocketPathAtPlatformLimit` (G66, new `listen_unix_test.go`) | the Linux machine, the pass 5 `ipc`: the 107-byte path binds; the 108-byte path FAILs, `listen unix <tmp>/g66-<n>/<pad>/run/broker.sock: bind: invalid argument (*net.OpError)` | this macOS machine (103 and 104 bytes) and the Linux machine (107 and 108), after the fix |

#### The hang sites, each red on a plant first

Each plant was run on the pass 5 code (`-timeout 60s`) and on this pass's code, on this macOS machine. On the pass 5
code each of H1 to H4 hung until `panic: test timed out after 1m0s`; on this pass's code each is a `FAIL` naming its
cause within seconds (H4 within its 30 s detector). H1 to H4 joined `scripts/plants/0044-p5.json`.

| Site | Plant | Pass 5 code | This pass |
| :--- | :--- | :--- | :--- |
| H1 `hfscmcp` `startBroker` (now `serveBroker`) | `ListenAndServe` returns an `*fs.PathError` before it listens | timed out | `broker did not listen: listen planted: permission denied (*fs.PathError)` |
| H2 `hfsctest` `startBroker`, the contract test | the same | timed out | the same line |
| H2b `hfsctest` `startBroker`, `TestDefaultsMatchRecord` | the same | timed out | the same line |
| H3 the contract test's video goroutine | decoding the video result fails (`t.Fatal` in `decode`) | timed out | `planted decode failure on the video result`, on the test goroutine |
| H4 M13's waits | the host's cancel never reaches the handler (the test's `cancel()` not called) | timed out | `FAIL the host's cancel did not reach the tool handler within 30 s` |
| H5 `rawServerLimits`' cleanup | a planted 1 ns `Shutdown` bound | passes silently (the error was discarded) | `server session Shutdown: mcp: cancelled: operation cancelled (*mcp.TypedError)` |
| H6 `startTap`'s cleanup | the test's tapped client left open, dialled with no deadline | passes | passes |

Two of the review's six sites could not hang, a fact this pass found:

* H5: go-mcp-lib `v0.2.0`'s `(*ServerSession).Shutdown` returns at the earlier of the caller's deadline and five
  seconds (`mcp/subscriptions.go:365-367`). A response left unread at cleanup (a duplicated request frame) passed in
  0.4 s on the old cleanup. The ruled fix is made (both pipe ends closed; a 30 s bound; the error reported), and the
  report is what H5 shows. H5 is a timing plant and stays scratch evidence, not a case in the plants file.
* H6: no plant made the old `startTap` cleanup hang; the connections it relays end before it waits. The ruled fix
  (the cleanup closes them first) is made anyway, defensively.

#### Ruling 3: the trim

`TestReaderFrameNotBelowSender` (G7) loops over frames 0 and 1 MiB; `TestBudgetsFollowFrameBytes` (G4) reads its
`readMax` object over both transports and its 8 MiB part over `transport.IO` only. No assertion is weakened: each test
still checks what its row decides, and G4's and G7's plants are caught on every host below.

#### Ruling 4: the new rows' tests

| Row | Test | Red | Green |
| :--- | :--- | :--- | :--- |
| G65 | `TestEmptyAudienceUnrestricted` | 17 `FAIL` lines on the pass 5 code: every read form and tool refused for `Options.Audience` `a` and for `Principal` `b`, and the remote object `-32602` for principal `z` | yes |
| G63 | `TestCorruptPartFindFails`, `TestCorruptPartExportFails` | the code already met them; red on their plants (below) | yes |

#### Deviations inside the pass (2026-12-23)

* **Builder's call 4's test.** The plant "the own store's publication made without the reader's principal as its
  audience" was no longer caught on the Windows laptop's first run (67 of 68). Under G65 an empty audience reads for
  every principal, so `TestStandaloneDeliverLinksAboveInlineMax`'s read-back no longer told the two apart. The test
  now also reads the publication's audience from the store, and must find the reader's principal. That adds an
  assertion; nothing is loosened. The plant is caught again (this macOS machine, 11 of 11 `deliver.go` plants). For
  the owner to confirm.
* **The 0048 G17 anchor.** Updated with G5's, as the deviation entry above records.

#### `<T>`: the measurement

`run-on-host --host <the Linux machine> --no-wsl --race --timeout 10800 -- python3 p5ci/measure.py`, a scratch
script that runs `make race`'s two commands with `-timeout 0`, one after the other, in one queue turn. The job waited
2,011 s for its turn. When it started, the host's load averages were 5.90, 4.20 and 3.39 (4 CPUs). A probe during
the run counted queue depth 4, this job included. The load and depth were the other streams', and no other queued job
ran beside this one.

| Line | Exit | Wall | Slowest test binary |
| :--- | :--- | :--- | :--- |
| root, `-timeout 0` | 0 | 122.5 s | `internal/db`, 53.8 s |
| fleet, `-timeout 0` | 0 | 616.5 s | `fleet/hfsc/hfscmcp`, 558.2 s (then `cssa/redact` 41.6 s) |

`go test -timeout` bounds each test binary, so `<T>` is sized on the slowest binary: **`-timeout 30m`**, about 3.2
times `hfscmcp`'s 558.2 s. Both lines together stay far inside `run-heavy`'s 7,200 s limit, so `make race` needs no
larger `--timeout`. Set on `Makefile:68` and `:69`, `MAKEFILE_LEGS`, the test fixture, the 0048 G5 and G17 plant
anchors, and 0048's section 16, rows G5 and G20 and its closing note.

#### Checks

| Run | Host | Result |
| :--- | :--- | :--- |
| `run-on-host --host <the Linux machine> --no-wsl --race --timeout 7200 -- make race` | the Linux machine | **exit 0** in 700 s: `fleet/hfsc/hfscmcp` 540.6 s, the root's `internal/db` 44.6 s; no `FAIL`, no `DATA RACE` |
| The Linux CI list (`run-on-host --host <the Linux machine> --no-wsl --with-git`): Go pin, `gofmt`, `go mod tidy -diff` root and fleet, vet and test of both modules, consumer smoke, `make lint` ×3, the POSIX installer checks, the workflow contract and its tests, the fleet boundary check and its tests, the fault scan's tests, its static check and its strace run, `govulncheck` in both modules | the Linux machine | each exit 0 (24 steps), but `release_install_check_test.py`: 3 passed, 4 FAIL `pwsh is not on PATH`. Those four need PowerShell, which by the owner's ruling runs on a Windows laptop. `make race` is the row above, not run twice |
| `release_install_check_test.py` | the second Windows laptop, native (`run-on-host --host <it>`; the first laptop's queue was busy, so its ticket was cancelled before it ran) | exit 0, 4 passed: the four PowerShell cases |
| Native CI steps: build, vet and test of both modules, consumer smoke, the PowerShell 7 and 5.1 installer harnesses | the Windows laptop, native | each `ok` (9 steps) |
| `GOMAXPROCS=2 go test -race -count=50` of the eleven goroutine and timer tests this pass adds or changes (`TestLinkShape`, `TestLiveConfiguresChild`, `TestGrantHiddenFromEveryLayer`, `TestNoInlineFallbackOnAuthFailure`, `TestHostCancelAbortsUpload`, `TestDeliverSendsProgress`, `TestEmptyAudienceUnrestricted`, `TestCorruptPartFindFails`, `TestCorruptPartExportFails`, `TestDuckDuckGoConsumerContract`, `TestDefaultsMatchRecord`) | this macOS machine (`run-heavy`) | exit 0: `hfscmcp` 470.8 s, `hfsctest` 124.3 s; no `FAIL`, no `DATA RACE` |
| The same | the Linux machine | exit 0: `hfscmcp` 976.2 s, `hfsctest` 230.1 s; no `FAIL`, no `DATA RACE` |
| `make lint` under `GOOS` linux, windows and darwin | this macOS machine (`run-heavy`) | each `ok`, `0 issues.` for both modules |
| `go test` of `hfsc/hfscmcp`, `hfsc/hfsctest`, `internal/ipc`, `hfsc` and the fleet root package; `go vet` of the first three; `gofmt -l` | this macOS machine | exit 0; `gofmt -l` empty |
| `fleet_boundary_check.py` (every case) and `fleet_boundary_check_test.py` under `python3` and `/usr/bin/python3` (3.9.6); `ci_contract_check.py` and its tests | this macOS machine | every case `ok` (`changelog-unreleased` skipped without options); 48 `ok` under each interpreter; exit 0 |
| Planted mismatches (scratch): the fleet `race` line at `-timeout 20m`, the root line at `20m`, the fleet line without its `-timeout` | this macOS machine | 3/3 CAUGHT, each `FAIL makefile-modules` naming the line it wanted |
| `scripts/plants/0048-fleet-move.json`'s four `Makefile` plants (G4, G5, G17, G10) | this macOS machine | 4/4 CAUGHT |
| `scripts/plants/0044-p5.json`, 69 cases (59 and 10 new: H1, H2, H2b, H3, H4, G65 ×2, G63 ×2, G66) | the Windows laptop, native | 68/68 CAUGHT, G66 skipped (`goos` linux) |
| G66's plant, the one Linux-only case (the coordinator moved the other 68 off the Linux machine; they are platform-neutral, and no PLAN line names Linux for them) | the Linux machine | 1/1 CAUGHT: `--- FAIL: TestSocketPathAtPlatformLimit` |
| `deliver.go`'s 11 plants, after builder's call 4's test change | this macOS machine | 11/11 CAUGHT |
| `make check-records`; `markdownlint-cli2` on the three changed records and the patched README | this macOS machine | exit 0; 0 issues |

#### Not done, and why

Step 7, the tag, is the owner's (F6, K2); P5 exits only after the owner's commit, push and tag. The README row's note
is a patch against `HEAD` in the scratch directory; `docs/README.md` is not edited. Nothing staged or committed; no
push.

### Phase P5: deviation entry, the code review's and record review 2's rulings (2026-12-23, MADR record pass 28)

* **Found.** P5 pass 6 ended green. Its code review found a crash: `hfsc_export` with a `view` overwrote the object
  variable with nil when the view's open failed, and the deferred close then closed nil (`tools.go:444`, `:424`); the
  reviewer reproduced it with one image published for audiences `a` and `b`, and a busy lease triggers it too. The
  same review found that a derived view takes the audience of the latest publication of its bytes, not the one asked
  for (`fleet/hfsc/store.go:642`); that the fleet `v0.3.0` CHANGELOG must list `fleet/cssa/export` if CSSA's CS2 lands
  before the tag, while the changelog check reads the working tree (`engine_packages` walks it with `os.walk`); and
  that FreeBSD's socket path limit is 104 bytes while `fleet/internal/ipc/listen_unix.go` allows 107 on every Unix. The
  owner stopped P5 for a second record review, which measured coverage (`hfscmcp` 79.3 %, `hfsctest` 81.8 %) and
  classed every uncovered block: the view's expiry has the audience's flaw; Preview has no row and no test; `Inline`
  and `Auto`'s fall-back to a link have no test; a malformed grant under an endpoint takes the inline path;
  `hfsc_find` restarts its regular expression at each match; 14 decided lines have no test; about 40 blocks are
  defensive.
* **Owner rulings, 2026-12-23, verbatim.**
  1. On the crash: "Stop for a record review".
  2. On the view's audience: "Inherit the requested publication's (Recommended)". MADR row G67; an engine test in
     `fleet/hfsc` on both `Derive` paths, with a plant that restores `latestOf`.
  3. On the CHANGELOG, the check and FreeBSD: "Fix all in pass 7". Row K2 amended: the check reads the tagged commit;
     the CS2 rule (step 6 annotated); row G72, the BSD limit.
  4. On record review 2's view expiry and Preview: "Inherit expiry; new Preview row (Recommended)". Row G67 takes the
     expiry too; row G68 decides Preview, pinned by `TestDeliverPreview`.
  5. On `hfsc_find`: "Single-scan semantics (Recommended)". Row G70, with anchor and multi-byte tests and plants.
  6. On the 14 lines: "All 14 rows; defensive noted (Recommended)". Each line's test and plant are on its row's map
     line; the defensive blocks are listed below.
  7. On `Inline` and grants: "Extend M8; malformed grant = A8 error (Recommended)". Row M8 amended
     (`TestDeliverInline`); row G69 (`TestMalformedGrantRefused`).
  8. Earlier the same day, on pass 6's change to `TestStandaloneDeliverLinksAboveInlineMax`: "Accept the added
     assertion (Recommended)". Pass 6's builder's call 4 is confirmed.
* **The crash fix, as briefed.** Row G71: the view opens into its own variable, and the source closes only after that
  open succeeds; `TestExportView` covers success, a foreign view (now a success, by G67), a busy lease on the view's
  open, a `Derive` failure, `Store` nil and a non-image object, on a store with a stub deriver, since `newStore`
  (`helpers_test.go:95-108`) has none.
* **Also briefed.** `scripts/fleet_boundary_check_test.py`'s module docstring said the real fleet module requires
  go-mcp-lib `v0.1.0`; it requires `v0.2.0` since this phase.
* **Files.** P5's Files paragraph is annotated: `fleet/hfsc/store.go` and `fleet/hfsc/derive.go` join it (G67), and
  `fleet/internal/ipc/listen_unix.go`, its test, `scripts/fleet_boundary_check.py` and its test change again.
* **Defensive blocks, untested by design** (owner ruling 6; record review 2, class (c), lines at `b885a26` with pass
  6's tree): `tools.go:49,55,61,73,160,165,174` (registration errors of fixed registrations);
  `:210-214,221,245,249,295,391,395` (marshal of fixed types); `:309` (`trimRune`'s fourth step);
  `:330,337,344` (the input schema refuses first: `TestFindBounds` gets its `isError` from the schema); `:409`
  (`snippet`'s read, after `find`'s own read succeeded); `deliver.go:114,129,147,190-191,234,347,351,365-366,383-384`;
  `options.go:137-144`; `quiet.go:7` (`discard` is a no-op); `resources.go:80,134,162`; `uri.go:34` (`RegisterTools`
  requires an authority), `:53` (15 digits fit an int64); `hfsctest/producer.go:62,70`. Pass 7 adds three it found
  unreachable: `tools.go:469`, review 2's "no content form" (go-mcp-lib `v0.2.0`'s content-block constructors refuse
  no input, `protocol/owned.go:857-865`, which also makes `deliver.go:383` unreachable; a scratch probe with empty
  data and an empty media type returned no error),
  `deliver.go:334` (a read that returns fewer bytes and no error), and `link.go:90,94` (the marshal of a fixed type
  and `NewNumber` of a formatted integer). Line numbers move with pass 7's edits; the blocks are named by what they do.
* **Open, for the owner (not a row).** Row G68 decides that the broker route makes no preview. The brief says the
  skip is "dropped with a logged reason", but `hfscmcp` has no logger: go-mcp-lib `v0.2.0` gives a library none, and
  `Options` carries none. Logging it needs a new `Options` member or another channel, an API decision the rulings do
  not make. Until ruled the skip stays silent, as before, and `TestDeliverPreview` pins only the outcome. *Ruled 2026-12-23, pass 8's deviation entry: row G73.*
* **Pass count.** This is P5's seventh build pass, past the third-pass stop, by the owner's word above ("Stop for a
  record review", then the rulings).
* **Recorded.** MADR record pass 28: rows G67 to G72 added, decided; rows M8 and K2 amended; rows A8, G60, M14, M12,
  M9, A6, M6, M11, M7, M1, M4 and G4 annotated; sections 5, 7 and 10 annotated; 239 rows, 235 decided, 4 out of scope.
  This PLAN: G67 to G72 in the map and in P5's Rows; the map lines of the amended and annotated rows; P5's Files and
  step 6 annotated; 235 of 235 decided rows mapped.

### Phase P5, pass 7 (2026-12-23)

The owner's word, as the coordinator quoted it: the rulings in the deviation entry above. A fresh agent, from `HEAD`
`b885a26` with P5's 39 uncommitted paths. The records came first (that entry; MADR record pass 28), then the code.
Every gate ran in a scratch clone of `b885a26` holding only P5's paths (43 after this pass); each new test was first
run against pass 6's code, in a second scratch tree of `b885a26` plus pass 6's paths. CSSA's uncommitted files were
not read, written or depended on. Nothing staged or committed; no push; no tag. This pass ends at "ready for the
owner's commit", with the one open question below.

#### Each ruling, red then green

| Row | Test | Red (pass 6's code) | Green |
| :--- | :--- | :--- | :--- |
| G67 | `TestDerivedViewTakesRequestedPublication` | 6 `FAIL` lines: from A, the derive path and the cached path, the view's audience `aud-b`, its `ExpiresAt` 13:05 after A's 12:10, its `MaxExpiry` after A's | `fleet/hfsc` ok |
| G71 | `TestExportView` | the foreign leg `isError` "tool handler panicked", the crash; the busy leg a success | ok |
| G69 | `TestMalformedGrantRefused` | each malformed grant inlined the text (`isError` false); the unparseable expiry dialled and the broker accepted it; one object in each store | ok |
| G70 | `TestFindSingleScan` | 7 of 9 cases: `^a` over `aaa\n` gave `[[0 1] [1 2] [2 3]]` for Go's `[[0 1]]`; `x*` over `éé` gave 5 matches for Go's 3; `a*` reported `[4 4]` | ok |
| G72 | `TestPathLimitPerGOOS` | on pass 6's limits (refactored into `pathLimitFor` unchanged): `FAIL` for freebsd, netbsd, openbsd, dragonfly and ios, each 107 over Go's 103 | ok on this macOS machine and the Linux machine |
| K2 | `unreleased-reads-tagged-changelog`, `unreleased-ignores-untagged-package`, `unreleased-tag-absent` | each `FAIL` on pass 6's check: the working tree's entry read, the working tree's `fleet/cssa/export` counted, an absent tag passed | 51 ok under `python3` and `/usr/bin/python3` (3.9.6) |
| G68 | `TestDeliverPreview` | passes on pass 6's code (its stricter raw check kept every result within the frame); red on its three plants | ok |
| M8 | `TestDeliverInline` | passes on pass 6's code; red on its six plants | ok |

The crash fix opens the view into its own variable and closes the source only after that open succeeds (G71). The
engine gives a view the audience and the expiry of the publication asked for, on both `Derive` paths, through
`newPublicationFrom`; `Publish` with `DerivedFrom` keeps the latest publication's (G67). `hfsc_find` runs
`regexp.FindAllIndex`'s loop over the stream, each restart reading the rune before it through `(?s:.)(pattern)` (G70).
A grant present but malformed under an endpoint is `isError` "unavailable", and `remoteGrant` returns an expiry's
parse error instead of the zero time (G69). Preview's view is checked against `readMax` before it is read and the
whole result against the frame after (G68). `pathLimitFor` gives 103 to the BSDs (G72). `changelog-unreleased` reads
the tag with `git rev-parse`, `git show` and `git ls-tree` (K2).

#### The 14 lines' tests

`TestIngesterForRoutes`, `TestDeliverNoAuthority`, `TestRegisterToolsNeedsAuthority` (G60); `TestOwnedNoGrantEdgeOver`,
`TestNoGrantInlineClassChoice` (M14); `TestDeliverProgressTotalAndIntegerToken` (M12); `TestToolTargetsAndBusyOpen`
(M9, A6); `TestURIParseRejects` (M9); `TestReadToolEdges` (M6); `TestFindEdges` (M11); `TestExportRefusals` (M7, G56);
`TestLinkTitles` (M1); `TestParseManifestRejects` (M4); `TestOptionsValidate` (G4, G7). Each passes on pass 6's code,
which already met its row, and is red on each of its plants (33). Review 2's "no content form" leg of M7 is not
reachable (the deviation entry's defensive list).

#### Coverage

| Package | Before (record review 2) | After |
| :--- | :--- | :--- |
| `hfscmcp` | 79.3 % | 91.9 % |
| `hfsctest` | 81.8 % | 81.8 % (unchanged; no file of it changed) |

#### Deviations inside the pass (2026-12-23)

* **Builder's calls inside the rulings (each for the owner to confirm or overrule).** (1) G72 gives 103 to every BSD,
  not FreeBSD only: they share `syscall_bsd.go` and a 104-byte `sun_path`. (2) G67 leaves `Publish` with `DerivedFrom`
  on the latest publication, since it names none. (3) G71's fix holds the source's lease until the view opens, so an
  export of a view needs two of the audience's leases where pass 6's code needed one; the busy leg pins that. (4) G69
  counts an `expiresAt` that does not parse as malformed, so it never reaches the broker (the broker accepted the zero
  time, as the red run shows). (5) M8: under `Inline`, video and audio still link (section 10's "always link"). (6) The
  docstring of `scripts/fleet_boundary_check_test.py` now says the stand-in requires `v0.1.0`, a released tag, while
  the real module has required `v0.2.0` since P5; the stand-in itself still requires `v0.1.0`, so writing `v0.2.0`
  there would have made it false.
* **Plants re-anchored.** The two K2 plants that edited the working tree's `fleet/CHANGELOG.md` are vacuous once the
  check reads the tag (with no `fleet/v0.3.0` tag every run FAILs for that reason), so they now plant an omission and
  an inverted engine filter in the check, caught by `unreleased-hfsc-omits-cssa` and `unreleased-cssa-omits-hfsc`. The
  G63 `hfsc_find` plant is re-anchored onto the single scan. Two G70 plants were wrong on the first run and were
  re-anchored: "an empty match advancing one byte" alone is masked, since each restart re-reads the rune before it,
  so the plant also restarts without context; "an empty match at the previous match's end reported" left a variable
  unused and did not build. After the lint fixes below, G60's `IngesterFor` plant and G69's zero-time plant follow the
  changed lines.
* **Lint.** The first Linux CI run's `make lint` found three issues in pass 7's code: `errcheck` on `remoteGrant`'s
  ignored parse error and `goconst` on a third `"deliver"`. `remoteGrant` now returns the error (`choose` answers it as
  G69's failure) and the three sites use `opDeliver`. The changed packages' tests, the three moved plants and the lint
  were re-run, and the Linux runs below are of the fixed tree.
* **Found, outside the rows (follow-ups, not fixed).** (1) `fleet/internal/ipc` builds only for Linux and Darwin:
  `peerCredsFD` has no file for another Unix, so `GOOS=freebsd go vet ./internal/ipc` fails `undefined: peerCredsFD`, as
  at `b885a26`; G72's limit takes effect when such a file exists. (2) Four plants anchor on `fleet/go.mod` lines that
  P5's and P4's requirement changes removed: `scripts/plants/0048-fleet-move.json`'s M3 and B2, and
  `scripts/plants/0044-ps.json`'s F1 and F2. They were not run in this pass. (3) The PowerShell 7 installer harness
  fails its `prev-running` case on the second Windows laptop (below); `scripts/install.ps1` and its test are `HEAD`'s.

#### Checks

| Run | Host | Result |
| :--- | :--- | :--- |
| `scripts/plants/0044-p5.json`, 126 cases (69, 57 new; two K2 and the G63 find plant re-anchored) | this macOS machine (`run-heavy`) | 123 CAUGHT, G66 skipped (`goos` linux), 2 G70 plants not usable (above); the two re-anchored: 2/2 CAUGHT; so 125/125 |
| G66's plant | the Linux machine | 1/1 CAUGHT: `--- FAIL: TestSocketPathAtPlatformLimit` |
| The plants moved by the lint fix (G60's `IngesterFor`, G69's two) | this macOS machine | 3/3 CAUGHT |
| `GOMAXPROCS=2 go test -race -count=50` of pass 7's 19 `hfscmcp` tests, and of `TestDerivedViewTakesRequestedPublication` | this macOS machine (`run-heavy`) | exit 0: `hfscmcp` 1,208.7 s, `hfsc` 14.1 s; no `FAIL`, no `DATA RACE` |
| The same | the Linux machine | exit 0: `hfscmcp` 2,424.9 s, `hfsc` 4.7 s; no `FAIL`, no `DATA RACE` |
| After the lint fix, the same of the grant path's six tests (`TestMalformedGrantRefused`, `TestIngesterForRoutes`, `TestLiveConfiguresChild`, `TestNoInlineFallbackOnAuthFailure`, `TestGrantIgnoredWithoutEndpoint`, `TestDeliverPreview`) | this macOS machine; the Linux machine | exit 0: 320.8 s; 614.8 s; no `FAIL`, no `DATA RACE` |
| `run-on-host --host <the Linux machine> --no-wsl --race --with-git -- make race` (with the fixed tree) | the Linux machine | exit 0 in 744 s: `fleet/hfsc/hfscmcp` 590.9 s; no `FAIL`, no `DATA RACE` (the first run, before the lint fix: exit 0 in 805 s) |
| The Linux CI list (as pass 6's, `make race` above) | the Linux machine | each exit 0 but `make lint` ×3 (the three issues above, fixed; re-run: each `0 issues.`), the PowerShell installer case and `release_install_check_test.py`'s four PowerShell cases (`pwsh is not on PATH`; the Windows laptop runs them) |
| Native CI steps: build, vet and test of both modules, consumer smoke, the PowerShell 5.1 harness, `release_install_check_test.py` | the second Windows laptop, native | each `ok`; after the lint fix, the fleet's build, vet and test again `ok` |
| The PowerShell 7 harness (`install_ps1_test.py --shell pwsh`) | the second Windows laptop, native | twice `FAIL prev-running: R12: output lacks 'service stop'`, 37 passed, 1 failed; `scripts/install.ps1` and its test are `HEAD`'s, untouched by P5 |
| `go test` of `hfsc/hfscmcp`, `hfsc/hfsctest`, `hfsc`, `internal/ipc` and the fleet root package; `go vet`; `gofmt -l`; `golangci-lint` over `fleet/hfsc/...` and `fleet/internal/...` | this macOS machine | exit 0; `gofmt -l` empty; `0 issues.` |
| `fleet_boundary_check_test.py` under `python3` and `/usr/bin/python3` (3.9.6) | this macOS machine | 51 ok each |
| `check_records.py --check-all`; `markdownlint-cli2` on the two records and the patched README | this macOS machine | exit 0; 0 issues |

#### Not done, and why

Step 7, the tag, is the owner's (F6, K2). The README rows' notes are a patch against `HEAD` in the scratch directory;
`docs/README.md` is not edited. Nothing staged or committed; no push. Open for the owner: whether G68's broker-route
skip is logged (the deviation entry). *Ruled 2026-12-23: row G73 (pass 8).*

### Phase P5: deviation entry, the owner's rulings on pass 7 (2026-12-23, MADR record pass 29)

* **Found.** P5 pass 7 ended green with one open case and four builder's calls (the pass 7 entry's "Deviations inside the
  pass", calls 1 to 3 and 5; calls 4 and 6 were not put to the owner). The open case: row G68 decides that the broker
  route makes no preview, the brief says the skip is "dropped with a logged reason", and `hfscmcp` had no logger.
* **Owner rulings, 2026-12-23, verbatim.**
  1. On the open case: "Add Options.Logger (Recommended)". A nil-safe `Options.Logger` (`*slog.Logger`, after
     `fleet/hfsc`'s `Options.Logger`); Preview's skip on the broker route logs one record with no URI or digest; a nil
     logger logs nothing. Row G73, pinned by `TestPreviewSkipLogged`. It is a small public-API addition before the fleet
     tag, named in the MADR's section 10 and A.2.
  2. On the four builder's calls: "Confirm all four (Recommended)". The 103-byte limit applies to every BSD (row G74, G72's
     test); `Publish` with `DerivedFrom` takes the latest publication's audience and expiry (row G75); exporting a view
     holds two of the audience's leases while the view opens (row G76, G71's busy leg); in `Inline` mode video and audio
     still link (row G77, M8's test).
* **Tests the rows lacked.** Rows G75 and G77's audio case had no test at pass 7 (`TestExportView`'s busy leg and
  `TestPathLimitPerGOOS` pin G76 and G74). Pass 8 adds `TestPublishDerivedFromTakesLatest` and an audio leg of
  `TestDeliverInline`, each passing on pass 7's code (the behaviour was built) and caught by a plant.
* **Files.** P5's Files paragraph is annotated (above).
* **Pass count.** This is P5's eighth build pass, past the third-pass stop, by the owner's word above.
* **Recorded.** MADR record pass 29: rows G73 to G77 added, decided; G68's open question ruled; 244 rows, 240 decided,
  4 out of scope. This PLAN: G73 to G77 in the map and in P5's Rows; 240 of 240 decided rows mapped.

### Phase P5, pass 8 (2026-12-23)

The owner's word, as the coordinator quoted it: the rulings in the deviation entry above ("Add Options.Logger
(Recommended)"; "Confirm all four (Recommended)"). A fresh agent, from `HEAD` `fb6eba4` with P5's 43 uncommitted
paths of pass 7, never reverted. The records came first (that entry; MADR record pass 29), then the code. Every gate
ran in a scratch clone of `fb6eba4` holding only P5's paths (44 after this pass). CSSA's files, 0057, `docs/README.md`
and the PowerShell line-wrap record's files were not touched. Nothing staged or committed; no push; no tag. No
nested agents.

#### Each ruling, red then green

| Row | Test | Red | Green |
| :--- | :--- | :--- | :--- |
| G73 | `TestPreviewSkipLogged` (`hfscmcp`, new, `logger_test.go`) | with `Options.Logger` declared and nothing logged: `FAIL with a logger: 1 records (""); want exactly one` | ok: one record with a logger, naming the preview and no `mcp://`, link URI, 32-hex run or `sha256`; with a nil logger the result is the link and its summary, no panic, and a captured `slog.Default` is empty |
| G74 | `TestPathLimitPerGOOS` | pass 7's, unchanged | ok (pass 7's run) |
| G75 | `TestPublishDerivedFromTakesLatest` (`fleet/hfsc`, new) | no red on pass 7's code (the behaviour was built and untested); red on its plant | ok |
| G76 | `TestExportView`'s busy leg | pass 7's, unchanged | ok |
| G77 | `TestDeliverInline`, an audio leg added | no red on pass 7's code; red on its plant | ok |

`Options.Logger` is `*slog.Logger`, after `fleet/hfsc`'s own `Options.Logger`; it is the one public-API addition, named
in the MADR's section 10 and A.2. `linkResult` logs one Info record, `hfscmcp: preview skipped: the delivery goes
through the broker`, with no attribute, when `Preview` is asked for an image on the broker route; the preview branch
itself is unchanged. `logSkip` writes nothing for a nil `Logger` and never falls back to `slog.Default`.

#### Plants (`scripts/plants/0044-p5.json`, 126 cases at pass 7, 131 now)

Five new: G73's three (the record carrying the link URI; the skip not logged; a nil `Logger` falling back to the
default logger), G75's one (`latestOf` choosing the earliest-expiring publication) and G77's one (the class check naming
only video). Each FAILs its test as `--- FAIL: <name>`. Two G68 plants (the whole-result check removed; the own-store
condition removed) had anchors on lines G73 moved (`anchor occurs 0 times`); they are re-anchored onto the new code, not
loosened, and 3 of 3 G68 plants are caught.

#### Checks

| Run | Host | Result |
| :--- | :--- | :--- |
| `go test -count=1` of `fleet/hfsc/hfscmcp`, `fleet/hfsc`, `fleet/internal/ipc` | this macOS machine (`run-heavy`) | exit 0: `hfscmcp` 24.4 s, `hfsc` 15.3 s, `ipc` 0.7 s |
| the same | the Linux machine (`run-on-host`, bare Linux) | exit 0: `hfscmcp` 32.0 s, `hfsc` 5.3 s, `ipc` 0.1 s |
| `GOMAXPROCS=2 go test -race -count=20` of `TestPreviewSkipLogged`, `TestPublishDerivedFromTakesLatest`, `TestDeliverPreview` | this macOS machine | exit 0: `hfscmcp` 72.9 s, `hfsc` 5.4 s; no `FAIL`, no `DATA RACE` |
| plants touching `deliver.go` or `options.go`, and G73, G75 and G77 (46 of 131) | this macOS machine | 44 CAUGHT, the 2 G68 plants above failed on their anchors; re-anchored and re-run with G68's third: 3/3 CAUGHT; so 46/46 |
| `make lint`, native, `GOOS=windows CGO_ENABLED=0`, `GOOS=darwin CGO_ENABLED=0` (the CI list) | the Linux machine | each exit 0, `0 issues.` |
| `gofmt -l` over `fleet/hfsc`; `go vet ./...` in `fleet` | this macOS machine; the Linux machine | empty; exit 0 on both |
| `make race` | not run | no production goroutine in `hfscmcp` changed (a log call and a field); the new test starts none of its own |
| API surface check | not run | the repository has none (no Makefile target or script; `make api` is `acp-go-sdk2`'s) |
| `check_records.py --check-all`; `markdownlint-cli2` on the two records and the patched README | this macOS machine | exit 0; `0 issues` (139 files) |

#### Not done, and why

Step 7, the tag, is the owner's (F6, K2). The README rows' notes are a patch against `HEAD` in the scratch directory
(`p8-readme.patch`); `docs/README.md` is not edited. Pass 7's follow-ups (the BSD `peerCredsFD` gap; four plants
anchored on `fleet/go.mod` lines; the PowerShell 7 `prev-running` case) are unchanged and not this pass's. Nothing
staged or committed; no push.

#### Pass 8 follow-up, dated 2026-12-23 (the pass 7-8 code review; row G70)

* **Found.** `tools.go`'s restart wrapper, ``(?s:.)(`` + the pattern + ``)``, was built from the raw pattern text, so a
  valid RE2 pattern with an unterminated `\Q` (`\Qa`, `b\Qa)`) swallowed the wrapper's closing parenthesis and was
  refused as "not a valid RE2 expression", where `regexp` and pass 6 accept it. A regression of G70's single-scan
  rewrite, outside no row: it is G70's own.
* **Red then green.** `TestFindSingleScan` gained `\Qa` over `aaa` and `b\Qa)` over `ba)xba)`: both `isError true
  "hfsc: pattern is not a valid RE2 expression"` on the code as it stood; green after the fix. The wrapper is now built
  from `syntax.Parse(pattern, syntax.Perl).String()`, which never emits `\Q`.
* **Plant.** One new case in `scripts/plants/0044-p5.json` (132 cases): the wrapper from the raw pattern again; caught.
* **Follow-ups, not fixed, pre-existing in the engine (the same review), for the owner to schedule.** (1) `Extend` on a
  view (`fleet/hfsc/store.go:763`) can push the view's expiry past its source's current `ExpiresAt`, up to the
  source's `MaxExpiry`. (2) `Revoke` of a source leaves its views readable. `hfscmcp` exposes neither.
  *Recorded 2026-12-24 (MADR record pass 32):* MADR rows G81 to G83, open, and Phase P9 (proposed).

### Phase PS: amendment 2, the endpoint name setting (2026-12-24, MADR record pass 30)

* **Found.** 0046's CS2 part (b) pass 1 stopped at step 0 (0046's PLAN, "Phase CS2, part (b), pass 1", stop 4): `fleet/internal/ipc` names every endpoint for HFSC (`listen_unix.go:66`, `:69`, `:76`; `listen_windows.go:54`) and `Config` (`ipc.go:56-65`) has no member for the name; re-grounded at `042e3da`, unchanged in meaning.
* **Owner ruling, 2026-12-24, verbatim.** "Build lock; add ipc name setting (Recommended)".
* **Decided.** MADR rows G78 to G80: `Config.EndpointName`, empty keeping HFSC's names byte for byte; the path limits of G66 and G72 checked on the named path; a name outside `^[a-z][a-z0-9]{0,15}$` refused with `ErrEndpointName` before anything is made.
* **Files added to scope.** PS's Files gain the PS amendment 2 list (above), built in 0046's CS2 part (b), not in a pass of this PLAN.
* **Recorded.** MADR record pass 30: rows G78 to G80 added, decided; 247 rows, 243 decided, 4 out of scope. This PLAN: G78 to G80 in the map; 243 of 243 decided rows mapped. No code is written by this entry.

### Phase PS: amendment 2, record pass 31 (2026-12-24)

* **Found.** 0046's missing-case review of its CS2 part (b), minor item M3: `hfsc` and `broker` pass G80's pattern and would give a named listener HFSC's names.
* **Owner rulings, 2026-12-24, verbatim.** "All as recommended (Recommended)" and "Confirm, count runs in the cap".
* **Decided.** MADR row G80 amended: `hfsc` and `broker` refused with `ErrEndpointName`, before anything is made.
* **Files added to scope.** None: the check is in `fleet/internal/ipc/ipc.go` and `TestEndpointNameRefused`, already in PS amendment 2's list.
* **Recorded.** MADR record pass 31: G80 amended; 247 rows, 243 decided, 4 out of scope. This PLAN: G80's map row amended; 243 of 243 decided rows mapped. No code is written by this entry.

### Phase P9: entry, the view-lifecycle rows (2026-12-24, MADR record pass 32)

* **Found.** The two engine follow-ups of P5's pass 8 code review (Phase P5, pass 8 follow-up, above), re-grounded at `87ea0b7`: `Extend` checks only a view's own record and caps it at its own `MaxExpiry` (`fleet/hfsc/store.go:758`, `:763`), so a view can outlive its source's current `ExpiresAt` up to the source's `MaxExpiry`; `Revoke` flags the source alone (`:722-745`), and every read path checks the view's own record (`:563-573`, `fs.go:80`). Neither is reachable through `hfscmcp`.
* **Decided.** Nothing. No MADR row decides either case, so neither is a bug against a row; G67's `MaxExpiry` cap and section 5's "expires no later than its source" support two readings. MADR rows G81 to G83 are added, open, each with three outcomes, the recommended one first.
* **Files added to scope.** Phase P9's list (above), for a phase that is proposed, not approved.
* **Recorded.** MADR record pass 32: G81 to G83 added, open; 250 rows, 243 decided, 4 out of scope, 3 open; the MADR's status is `proposed` until the owner rules. This PLAN: the P9 scope row, Phase P9, a completion criterion and this entry. The map is unchanged: 243 of 243 decided rows mapped; G81 to G83 are mapped when ruled. No code is written by this entry.

### Phase P9: entry, the owner's rulings on G81 to G83 (2026-12-24, MADR record pass 33)

* **Owner rulings, 2026-12-24, verbatim.** G81: "Cap at the source (Recommended)". G82: "View refuses reads (Recommended)". G83: "Persist the source ID (Recommended)".
* **Decided.** MADR rows G81 to G83 rewritten as decided, each the (a) outcome Phase P9's steps were written for; the outcomes not chosen kept as one-line notes. The MADR returns to `accepted`.
* **Files added to scope.** None beyond Phase P9's list. Step 2 also re-runs `TestTTLClampAndExtend` (R5) and `TestDerivedViewTakesRequestedPublication` (G67); the `-race -count=50` line for G82 (b) is struck, since (b) was not chosen.
* **Recorded.** MADR record pass 33: 250 rows, 246 decided, 4 out of scope, 0 open. This PLAN: G81 to G83 added to the map under P9 (246 of 246 decided rows mapped); the P9 scope row counts 3. P9 stays **proposed** until the owner says `do phase P9`. No code is written by this entry.

### Phase P9, pass 1 (2026-12-24)

Owner's word, verbatim: "Build HFSC P9 (view lifecycle)". The phase is **in progress**. HEAD `24d79e3`. The pass built
G81 to G83, each red then green, and **stopped at step 6**: the plant "a record with no source read as allowed" (G83)
is not caught, in two runs, because it exposes a defect in this pass's own `Extend` cap (below). Nothing was changed
after the second failure.

#### Step 1: re-ground

`git diff --stat 87ea0b7 24d79e3 -- fleet/hfsc` is empty, so every line the rows cite is unchanged: `store.go:563-573`
(`availableLocked`), `:629-700` (`newPublicationFrom`, `sourceOf`), `:722-778` (`Revoke`, `Extend`), `:780-809`
(`All`); `derive.go:27-87`; `persist.go:22-47`; `object.go:37-50`; `fs.go:80`. No open row.

#### Each row, red then green

| Row | Test | Red, on `24d79e3` | Green |
| :--- | :--- | :--- | :--- |
| G83 | `TestDerivedRecordCarriesSource` (`persist_test.go`, new) | `FAIL the record of <view> on disk: source "", want "<source>"`, the same for the G75 publication and for both after the reopen | ok |
| G83 | `TestLegacyDerivedRecordFailsClosed` (`persist_test.go`, new) | `FAIL Open of a legacy derived record = <nil>, want ErrUnavailable`; the same for `Stat` and `Extend`; `FAIL the legacy record was rewritten` | ok |
| G82 | `TestViewUnreadableAfterSourceRevoked` (`audience_test.go`, new) | `FAIL Open`, `Stat` and `FS().Open` of the view and of the view of the view `= <nil>`; `FAIL Derive from the view of A ... = <nil>`; `FAIL ReadDir lists a view of the revoked A`; `FAIL All reports <id> listed true, revoked false` | ok |
| G81 | `TestExtendViewCappedAtSource` (`retention_test.go`, new) | `FAIL Extend(view, +3 h) = 15:00:00, want the source's 12:10:00`; the same after the source's `Extend`; `FAIL Extend(view) after the source's Revoke = <nil>`; `FAIL Extend(G75 publication, +3 h) = 15:00:00, want its source's 12:10:00` | ok |
| R5, G67, G75 | `TestTTLClampAndExtend`, `TestDerivedViewTakesRequestedPublication`, `TestPublishDerivedFromTakesLatest` | unchanged | ok |

The code: `pubRec` gains `Source PublicationID` (JSON `source`, `omitempty`); `newPublicationFrom` sets it to the
publication `sourceOf` returned, on `Derive` and on `Publish` with `DerivedFrom`. One helper, `readableLocked`, called
under `s.mu` by `availableLocked` (so `Open`, `Stat`, `Extend`, `Derive`), by `dirFile` (the `FS` listing) and by
`All` (which reports `Revoked` as its negation), refuses a publication that is absent, revoked or expired, and a derived
one whose recorded `Source` is empty or, followed to the root, refused. `Extend` caps `until` at
`s.pubs[p.Source].ExpiresAt` for a derived publication. Builder's calls, within the rows: a chain longer than the index
(only a cycle in records edited on disk) fails closed; `sourceOf` and `latestOf` are unchanged (see the follow-up).

#### Plants (`scripts/plants/0044-p9.json`, 10 cases, new)

The seven the rows name, and three more: G82's source resolved by the digest's latest publication, and `All` left
reporting the view's own flag; G83's `source` never set. On this macOS machine, the clean run
(`plants-darwin-final.log`): **9 of 10 CAUGHT**.

* **G82 "the check made by digest".** Not caught in the first run: `Open`'s lazy sweep removes the revoked source from
  the index before the second-audience leg ran, so no revoked publication of the digest was left to match. The test now
  checks `ReadDir`, `All` and the second audience's `Stat` right after the revoke, before any sweep, and again after
  `Open`'s sweep (with a guard that the sweep did remove the source). The assertions were added to; none was loosened.
  Caught in the second run.
* **G83 "a record with no source read as allowed": NOT CAUGHT, twice.** With the plant, `readableLocked` lets the
  legacy record through and `Extend` dereferences `s.pubs[""]`, nil, at `store.go:792` while holding `s.mu`. The test
  panics; its cleanup's `Close` waits on the held lock, so the binary runs to `go test`'s 10-minute limit: `the command
  exited 1 without a line matching '--- FAIL: TestLegacyDerivedRecordFailsClosed'`, `FAIL ... 600.428s`. The defect is
  in this pass's code: the cap relies on `readableLocked`'s invariant rather than failing closed, so any later break of
  that invariant would deadlock the store instead of returning `ErrUnavailable`.

#### Checks

| Run | Host | Result |
| :--- | :--- | :--- |
| `go test -count=1 ./hfsc/...` (fleet, `GOWORK=off`) | this macOS machine (`run-heavy`) | exit 0: 8 packages `ok`, `hfsc` 20.6 s, `hfscmcp` 25.4 s |
| the same | the Linux machine (`run-on-host`, bare Linux) | exit 0: 8 packages `ok`, `hfsc` 5.8 s, `hfscmcp` 31.7 s |
| the same | the Windows laptop, native (`run-on-host`) | exit 0: 8 packages `ok`, `hfsc` 14.6 s, `hfscmcp` 36.3 s |
| `GOMAXPROCS=2 go test -race -count=50` of the four new tests | this macOS machine (`run-heavy`) | exit 0, 45.5 s; no `DATA RACE` |
| the same | the Linux machine (`run-on-host --race`) | exit 0, 16.7 s; no `DATA RACE` |
| `golangci-lint run ./hfsc/...` (fleet, the repository's `.golangci.yml`), native, `GOOS=linux`, `GOOS=windows` | this macOS machine | each `0 issues.` |
| `go mod tidy -diff`, fleet and root | this macOS machine | exit 0, both empty |
| `fleet_boundary_check.py` | this macOS machine | exit 0: 12 `ok`, `changelog-unreleased` skipped (the tag step's) |
| `gofmt -l fleet/hfsc`; `go vet ./hfsc` | this macOS machine | empty; exit 0 |
| Persistence golden or vector tests | none exist for the publication record | the on-disk record has no golden file; `wire`'s schema tests (in `./hfsc/...`, green) cover the wire descriptor, which `source` does not touch |
| `check_records.py --check-all`; `markdownlint-cli2` | this macOS machine | exit 0; `0 issues` (142 files) |

#### Not done, and why

The plant gate is not met (9 of 10), so the exit criterion is not; the fix, re-run plants and re-run suites wait on the
owner's choice. `fleet/CHANGELOG.md` has its `Unreleased` entry (step 7); the tag is the owner's. The README row is a
patch against `HEAD` in the scratch directory; `docs/README.md` is not edited. The MADR is unchanged: no decision or
asserted fact changed. Nothing staged or committed.

#### Follow-up, not fixed (outside G81 to G83)

`sourceOf` with no `from` (`latestOf`, row G75) and with `from` check only the candidate's own record, not its chain: a
`Publish` with `DerivedFrom` can record as source a view whose own source is revoked, and the new publication is then
refused at once (fail closed, never readable in error). Whether `latestOf` should skip such a view is not decided by
any row.

### Phase P9: deviation 1, the source lookup in `Extend` (2026-12-24)

* **Found.** Pass 1's stop (above): `Extend` capped a derived publication at `s.pubs[p.Source].ExpiresAt`
  (`fleet/hfsc/store.go:792` in pass 1's tree), a second lookup that relied on `readableLocked` having found the source.
  With G83's legacy plant it dereferenced nil while holding `s.mu`, and the store deadlocked.
* **Owner ruling, 2026-12-24, verbatim.** "Reuse readableLocked's lookup". The option read: "readableLocked returns the
  source it found and Extend caps from that; a slightly larger refactor, same re-runs." (Not the recommended option, a
  nil check in `Extend`.)
* **Decided.** `readableLocked` returns the publication's own recorded source with its verdict, non-nil exactly when the
  publication is derived and readable; `Extend` caps from that result and makes no lookup of its own. A legacy record
  with no `source` fails closed inside `readableLocked`; every error path of `Extend` unlocks before it returns.
* **Files added to scope.** None: `store.go`, `fs.go` and `scripts/plants/0044-p9.json` are P9's.
* **MADR.** Unchanged. G81's outcome names the source G83 records and a read under the store lock, not how it is looked
  up; G83 names the field and the fail-closed rule. No decision or asserted fact changes.
* **Follow-up recorded, not built.** Pass 1's: `sourceOf` and `latestOf` check a candidate's own record, not its chain,
  so a `Publish` with `DerivedFrom` can record a view whose own source is revoked (the result fails closed). No row
  decides whether `latestOf` should skip it; for the owner to schedule.

### Phase P9, pass 2 (2026-12-24)

Under deviation 1. The tree is pass 1's working tree, unstaged.

#### The change

`availableSourceLocked(id, op)` returns the publication, the source `readableLocked` resolved, and the object;
`availableLocked` wraps it for `Open`, `Stat` and `Derive`. `readableLocked(p, now)` returns `(*pubRec, bool)`: on its
first hop it keeps the source it read from the index and returns it with `true` when the chain reaches a publication
that is not derived. `Extend` caps with `if src != nil { until = minTime(until, src.ExpiresAt) }`. `dirFile` and `All`
use the boolean. The tests are pass 1's, unchanged.

#### Plants (`scripts/plants/0044-p9.json`, 10 cases)

The plants on the changed lines are re-anchored onto them, their meaning unchanged, and each command gains
`-timeout 120s`, a bound for any future hang (no assertion changes). The first run of pass 2 (`plants-darwin-p2.log`)
caught 9 of 10. The miss was not a code defect: the re-anchored "G82 the source check removed" replacement dropped the
`next` variable, so the build failed (`undefined: next`). The replacement was corrected to keep it. The second run
(`plants-darwin-p2b.log`), on this macOS machine: **10 of 10 CAUGHT**. G83's legacy plant now ends in a named failure
in 0.27 s: `--- FAIL: TestLegacyDerivedRecordFailsClosed` (pass 1: a 600 s timeout).

#### Checks

| Run | Host | Result |
| :--- | :--- | :--- |
| the seven named tests (G81 to G83's four; R5, G67, G75) | this macOS machine | exit 0, each `--- PASS` |
| `go test -count=1 ./hfsc/...` (fleet, `GOWORK=off`) | this macOS machine (`run-heavy`) | exit 0: 8 packages `ok`, `hfsc` 22.0 s, `hfscmcp` 26.4 s |
| the same | the Linux machine (`run-on-host`, bare Linux) | exit 0: 8 packages `ok`, `hfsc` 6.8 s, `hfscmcp` 39.0 s |
| the same | the Windows laptop, native (`run-on-host`) | exit 0: 8 packages `ok`, `hfsc` 14.0 s, `hfscmcp` 36.1 s |
| `GOMAXPROCS=2 go test -race -count=50` of the four new tests | this macOS machine (`run-heavy`) | exit 0, 50.7 s; no `DATA RACE` |
| the same | the Linux machine (`run-on-host --race`) | exit 0, 18.8 s; no `DATA RACE` |
| `golangci-lint run ./hfsc/...` with `GOOS` darwin, linux, windows (`CGO_ENABLED=0`) | this macOS machine | each `0 issues.` |
| `go mod tidy -diff`, fleet and root; `gofmt -l fleet/hfsc` | this macOS machine | exit 0, empty; empty |
| `fleet_boundary_check.py` | this macOS machine | exit 0: 12 `ok`, `changelog-unreleased` skipped (the tag step's) |
| `check_records.py --check-all`; `markdownlint-cli2` | this macOS machine | exit 0; `0 issues` |

#### Exit

No blocker; G81 to G83 each tested red (pass 1) then green; 10 of 10 plants caught; lint, tidy, the boundary check and
the records checks pass. Phase P9's code is complete and ready for the owner's review and commit. The PLAN's front
matter is unchanged (it covers every phase). The README row is a patch against `HEAD` in the scratch directory. The tag
is the owner's. Nothing is staged or committed.

### Phase P9: deviation 2, the source chosen for a derived publication (2026-12-24)

* **Found.** The P9 code review (passes 1 and 2, committed at `52ef90c`), by probe: `sourceOf` (`fleet/hfsc/store.go:736`) and `latestOf` (`:746`) check only a candidate's own flags. After a view V's source was revoked, a `Publish` with `DerivedFrom` of V's digest chose V over a readable publication of the same digest, took V's audience, and its `Stat` was `ErrUnavailable`; `Derive` has the same gap when a view's root is revoked while `deriveView` runs. Reads fail closed, so nothing leaks. This is the follow-up deviation 1 recorded.
* **Owner ruling, 2026-12-24, verbatim.** "Pass 3: check the chain (Recommended)". The option read: "A row (G84): sourceOf/latestOf skip candidates whose source chain isn't readable, using readableLocked; a probe-based test and a plant. Small; P9 pass 3."
* **Decided.** MADR row G84 (record pass 34): both choose only a candidate for which `readableLocked` holds; with none, the existing `ErrUnavailable`. `Derive` is not changed: it reaches `sourceOf` under `s.mu` in `newPublicationFrom` after the deriver ran, so that check is its re-check.
* **Files added to scope.** `fleet/hfsc/chain_test.go` (new). `store.go`, `scripts/plants/0044-p9.json` and `fleet/CHANGELOG.md` are P9's.
* **MADR.** Record pass 34: row G84 added, decided; 251 rows, 247 decided, 4 out of scope, 0 open.

### Phase P9, pass 3 (2026-12-24)

Under deviation 2, on `52ef90c`. The tree is unstaged.

#### The change

`sourceOf` returns the publication named only when its digest matches and `readableLocked` holds; `latestOf` takes the latest-expiring publication of the digest for which `readableLocked` holds. `Derive`, `newPublicationFrom` and `readableLocked` are unchanged.

#### Red, then green

`TestSourceChoiceSkipsUnreadableChain` (`chain_test.go`, new; legs `publish_latest` and `derive_midway`; it is the probe made a test). Red on `52ef90c`'s `store.go` (`red-p3.log`, exit 1): `FAIL the new publication's audience = "aud-s", want "aud-p"`; `FAIL Stat(new publication) = ... unavailable`; `FAIL the new publication's source = <view>, want the readable publication <P>`; `FAIL Publish with DerivedFrom with no readable publication of D = <nil>`; `FAIL Derive from a view whose source was revoked midway = <nil>`; `FAIL after the refused derive: 3 objects, 2 cached views`. Green after the change; G75, G67, G54, G81 to G83 tests unchanged and green.

#### Plants (`scripts/plants/0044-p9.json`, 12 cases)

Two added: `latestOf` left at the own-flags check (`FAIL` in `publish_latest`) and `sourceOf` left at the own-flags check (`FAIL` in `derive_midway`). On this macOS machine (`plants-darwin-p3.log`): **12 of 12 CAUGHT**, each G84 plant `--- FAIL: TestSourceChoiceSkipsUnreadableChain`.

#### Checks

| Run | Host | Result |
| :--- | :--- | :--- |
| `go test -count=1 ./hfsc/...` (fleet, `GOWORK=off`) | this macOS machine (`run-heavy`) | exit 0: 8 packages `ok`, `hfsc` 20.9 s |
| the same | the Windows laptop, native (`run-on-host`) | exit 0: 8 packages `ok`, `hfsc` 15.4 s |
| the same | the Linux machine (`run-on-host`) | **not run**: after 22 minutes queued behind other sessions, refused with exit 75, free space below the floor (9.7 GiB free, floor 10 GiB); nothing ran |
| `GOMAXPROCS=2 go test -race -count=50` of `TestSourceChoiceSkipsUnreadableChain` | this macOS machine (`run-heavy`) | exit 0, 29 s; no `DATA RACE` |
| the same | the Linux machine | **not run**, as above |
| `golangci-lint run ./hfsc/...` with `GOOS` darwin, linux, windows (`CGO_ENABLED=0`) | this macOS machine | each `0 issues.` |
| `go mod tidy -diff`, fleet and root; `gofmt -l fleet/hfsc` | this macOS machine | exit 0, empty; empty |
| `fleet_boundary_check.py`; `check_records.py --check-all`; `markdownlint-cli2` | this macOS machine | exit 0 (`changelog-unreleased` skipped, the tag step's); exit 0; `0 issues` |

#### Exit

No blocker in the code; G84 tested red then green; 12 of 12 plants caught. **Open: the two Linux runs** (the package suite and the `-race -count=50` repeat) did not run, the Linux machine being below its free-space floor; they wait for it, for the coordinator's pre-push run, or for the owner's word. The README rows are a patch against `HEAD` in the scratch directory. Nothing is staged or committed.

*Note, 2026-12-30 (added at the `fleet/v0.4.0` pre-tag step).* The package suite has since run on Linux over this
change. CI run 51695778012 on `4ee8615`, which contains `289b3c1`, passed its Linux job (`go test ./...` in `fleet/`)
and its Linux race job (`make race`, both modules); 0056's PLAN ("Phase 5, deviation 16" and its passes) records
`make race` exit 0 on the Linux machine. **Still unrecorded:** the Linux `-race -count=50` repeat of
`TestSourceChoiceSkipsUnreadableChain`; no record or commit shows it.

*Amendment, 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* G81 to G84 get no tag of
their own. They ship with CSSA in `fleet/v0.4.0` (0046's row K6, amended).
