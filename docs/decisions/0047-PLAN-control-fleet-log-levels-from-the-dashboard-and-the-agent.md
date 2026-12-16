---
status: proposed
date: 2026-12-16
associated-madr: "0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md"
---

# Implement: control fleet log levels from the dashboard and the agent

Associated MADR: [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md)
(`accepted` 2026-12-15, "Accept all; draft PLANs (Recommended)"; amended by its record passes 2, 3 and 4, status still
`accepted`, no row open). Row IDs (V, U, Y, K) and section numbers are that record's. Phase names LV0 to LV3 are the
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

## Goal

- The A.1, A.2 and A.4 DTOs of the MADR exist in `fleet/cssa/wire`, held to 0046's golden test (0046 row S8), and the
  producer handles `cssa.logs.setLevel` with its monotonic TTL and its three floors (sections 8 and 9, Appendix A.2).
  Both land in 0046's CS3, before CSSA's tag, and ship in that tag (row Y3). So does the collector-side plumbing in
  `fleet/cssa/collect` (LR4, ruled 2026-12-16; Y3's amendment of the same day).
- MagicTools' side exists inside 0046's CS5: the collector's dial function and table, the per-target lock, the audit
  and its durability, the relay, configured-change detection with the legacy restart's new trigger and scope, the
  reserved name `magictools`, `analyze_system_logs`' `setLevel`, `update_config`'s level keys as agent dials, and the
  dashboard dial over the control session (sections 1 to 10, Appendix A.3).
- The MADR's state table has 58 rows, **58 decided** (V1 to V37, U1 to U16, Y1 to Y3, K3, K4), none out of scope,
  none open. Every one appears in [Rows-to-tests map](#rows-to-tests-map), each test first seen to fail on a planted
  defect in a scratch copy.

## Scope

In scope, by phase (each phase's file list is in its section):

| Phase | Content | Decided rows whose test it first writes |
| :--- | :--- | :--- |
| LV0 | With 0046's CS0: re-ground every cited line; row Y1's read of 0046; whether 0050-REPORT's removal has landed (Y2); the state of the collector plumbing ([LR4](#lr4-ruled-the-collector-side-plumbing)) | 1 (Y1) |
| LV1 | Inside 0046's CS3, before CSSA's tag: the A.1, A.2 and A.4 DTOs under 0046's golden test; the producer's `cssa.logs.setLevel` handling; the collector-side plumbing in `fleet/cssa/collect` (LR4, ruled 2026-12-16; tests LP1 to LP5, [below](#lv1-plumbing-tests-lp1-to-lp5)) | 6 (V13, V14, V19, V33, Y3; U13) |
| LV2 | Inside 0046's CS5, after the S4 change and CS4: the dial function and table, the per-target lock, the audit, the relay, configured-change detection, the legacy restart, the reserved name; K3's gate extended | 36 (27 V and K rows; U1, U3, U4, U7, U9, U10, U11, U14, U15) |
| LV3 | Inside 0046's CS5, after LV2: `analyze_system_logs`' `setLevel`, `update_config`'s level keys, the dashboard dial | 14 (V6 to V9, V11, V12, V36, Y2; U2, U5, U6, U8, U12, U16) |
| Every phase | K4, read over the execution record at each phase's exit | 1 |

The counts add to 58. A row split across phases (V14, V19 and V33, producer half in LV1 and collector half in LV2) is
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

Out of scope:

- 0046's and 0044's own phases and rows, including 0046's P2 (its dial cases are written with LV1, under 0046's map),
  0046's A15 (verified by 0046's CS5; LV3 only re-runs its test), and 0046's L15 (the spawn variable
  `MCP_CSSA_LOG_LEVEL`, written by CS5; LV2 supplies the resolution rule it reads).
- The last cutover. Every rule the MADR states "until the last cutover" (the legacy `ORCHESTRATOR_LOG_LEVEL` of section
  1, the legacy restart of section 2 and row V27) stays in force through this PLAN; the deletion waits for the
  sub-server adoptions (0046 row Y10; MADR row Y1).
- The MADR's "Follow-ups for the next review" (G20 to G30, the delta follow-ups and the confirmation follow-up): no row
  decides them, so no phase builds or tests them.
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
  Outcome cells.

## Prerequisites

| ID | Prerequisite | Needed before | State at drafting |
| :--- | :--- | :--- | :--- |
| LR1 | This PLAN approved, and the owner says `proceed` or `do phase LV0` | LV0 | not yet |
| LR2 | 0046's PLAN accepted, and its CS0 run with LV0 | LV0 | PLAN accepted 2026-12-15; CS0 not yet run |
| LR3 | 0046's CS1 and CS2 landed (`fleet/cssa/wire`, the log exporter, `collect`), and CS3 started after CS2 and 0044's P1 (0046 PR5, PR6) | LV1 | not yet |
| LR4 | The collector-side plumbing landed in LV1, inside CS3, before CSSA's tag (ruled 2026-12-16, "In LV1, inside CS3 (Recommended)"; see [LR4, ruled](#lr4-ruled-the-collector-side-plumbing)) | LV2 (landed); LV1's plumbing step builds it | ruled 2026-12-16; not yet built |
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

The five items are not MADR state-table rows (the MADR's table stays at 58 rows, all decided); they are LV1's tests for
the plumbing, each written red first, then green, then seen to fail on its plant in a scratch copy, as the
[Rows-to-tests map](#rows-to-tests-map) rules. They run in `fleet/` against a fake host function and the fake clock
(`cssatest`). The test names are LV1's to refine when it writes them red; the cases and plants are fixed here. Each
serves the rows named, whose own tests (V1, V24, V29 to V32, V34) are LV2's, over MagicTools' side.

| Item | LV | Test (fleet, red first) | Plant (scratch copy; the test must FAIL) |
| :--- | :--- | :--- | :--- |
| LP1 (item 1: `cssa.control.setLevel` dispatch) | LV1 | `TestControlSetLevelDispatch`: a control session's call reaches the host-supplied function with the decoded params and returns its `SetLevelResult`; the function returning an error becomes a JSON-RPC error with that code; a log-role session's call is refused by role before the function runs (0046 A.9 step 6) | the function's error returned as a success with an empty result; or the role check removed so the function runs |
| LP2 (item 2: the per-session `cssa.logs.setLevel` request) | LV1 | `TestLogSessionRelayDeadline`: a reply before 5 s on the fake clock is returned; no reply at 5 s fails the relay and closes that log session; the session is closed once only (V34, V24) | the session left open at expiry; or the deadline read as 50 s |
| LP3 (item 3: the hook at log-session open) | LV1 | `TestLogSessionOpenHookRunsFirst`: the hook runs before any other request on that session, a request sent at the same instant included; a hook that fails leaves the session as the caller decides, never silently skipped (V30, V32) | the hook run after the first request; or its error dropped |
| LP4 (item 4: per-server cut-over state) | LV1 | `TestCutoverState`: after a server's instance opens a CSSA session the state reports it; a new instance that has opened none reports none; if 0046's per-source status already exposes this, the test reads that status and LV1 adds no state (step 1 records which) (V32) | the state kept after the instance ends with no new session |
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
| `fleet/CHANGELOG.md` | 0044's P5 and 0046's CS3, in whichever order the tags are cut | 0046's CS3 step 9 writes 0047's fleet-side entry; LV1 does not write the file |
| `scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py` | 0044's P5 and 0046's CS3 | Row Y3's `consumer-tagged` run is CS3's tag step; LV1 does not write the files |
| `scripts/fleet_boundary_check.py`, `scripts/fleet_boundary_check_test.py` | 0044's P5 and 0046's CS3, and the S4 change | No LV phase writes them |
| `cmd/mcp-server-magictools/dashboard_views_ext.go`, `cmd/mcp-server-magictools/dashboard_views_mid.go` | 0025's Phase 6, then P6, CS4, 0047's LV3 inside CS5 (the level dial) | LV3 rebases onto CS4's tree, without HFSC cards and on the read API |
| `internal/client/lifecycle.go` | P6, CS4, CS5 | No LV phase writes it. V21's spawn case is asserted through CS5's spawn environment builder; an edit LV2 would need there stops the phase |
| `cmd/mcp-server-magictools/main.go` | P6 (the boot reorder), CS4, CS5, 0047's LV2 and LV3 inside CS5 | LV2: MagicTools' own start-up level through the resolver (section 1), the dial function wired into CS5's collector; LV3: the dashboard dial's wiring. Both keep the reorder (`TestPrimaryBoundBeforeFirstSpawn`) |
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
| `internal/config/config.go`, `internal/config/watcher.go` | 0044's P6 (its file list names `internal/config/*`) | LV2: the reserved name (V5), the resolution rule (V21), one read per reload and the transient-empty filter replaced (V26), the legacy trigger (V27) |
| `internal/handler/inventory.go` and its tests (`register_inventory_lock_test.go`, `inventory_titles_test.go`, `inventory_annotations_test.go` as P6 names them) | 0044's P6 ("the inventory files"; its I5 tests) | LV3: `setLevel`'s input, `server_id`'s description, the annotations of `analyze_system_logs`, `update_config`'s description (section 5, A.3) |
| `fleet/cssa/wire/**` (the A.1, A.2 and A.4 DTOs, the golden data, the schema bundle and hash) | 0046's CS1 and CS2 | LV1, inside CS3 |
| `fleet/cssa/internal/export/**` (the log exporter's method dispatch) and the package holding the admission floor | 0046's CS1 and CS2 | LV1, inside CS3 |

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
  `TestFleetWideDialReachesLateServers`, `TestDialDeadlines` and `TestLateAuditAbandoned`; LV3's dashboard dial test if
  it starts a goroutine. No wall-clock deadline decides a test: the TTL, the 2 s and 5 s deadlines, the 7 s lock wait
  and the U11 retry run on the fake clock (0046's `Options.Clock` and `cssatest`'s fake clock, built in CS3).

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
- **Python.** No phase is expected to add a script. A script change, or a plant case runner change, is Python 3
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
- Before asking the owner to push, the global pre-push disclosure guard is run over the outgoing commits, fed its ref
  line from a Python file.

### Delegation

- Each phase, and each pass of a phase, is a fresh agent with a self-contained brief naming its rows, files, tests,
  plants, hosts and stop rule. A resumed agent is used only for a short follow-up on what it just handed back.
- Priced per call: LV0 `worker-standard`; LV1 and LV2 `worker-strong` (the producer's floors and TTL, the dial
  function's ordering, lock, audit and relay invariants); LV3 `worker-standard` (the tool contracts and the dashboard
  view, from a decided specification); plant runs and gate runners `worker-light`.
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
- An LV2 or LV3 edit to a file whose writers do not include that phase (for example `internal/client/lifecycle.go` or
  `internal/logging/*`) stops the phase.
- LV1's plumbing step not landed when CS3 reaches its tag step stops CS3's tag step (LR4, 0046 PR8); LV2 does not start
  without it.

## Rows-to-tests map

One line per state-table row, grouped by the phase that first writes its test. Every test is written first, seen to
fail against the tree as it is (red), then made to pass, and then seen to fail on its plant in a scratch copy
(CAUGHT). Where the MADR's row names a plant, that plant is used; otherwise the plant is the negation of the row's
outcome, as the MADR's state-table preamble says. "Verified by" names the record whose change runs the check. Owner
rulings follow the phase rows; no row is out of scope.

| Row | Phase | Test (red first) | Plant (scratch copy; the test must FAIL) |
| :--- | :--- | :--- | :--- |
| Y1 | LV0 | A scratch Python read of 0046's MADR headings and state table: every section, appendix entry and row ID row Y1 lists exists, failing with the missing name; `python3 scripts/check_records.py --check-all` (every relative link resolves) | a scratch copy of 0046's MADR with row A15 renamed makes the read fail naming A15 (the MADR's plant) |
| V13 | LV1 | `TestProducerSetLevel` (fleet): `{minSeverity, ttlSeconds}` with 60 and 3600; `ttlSeconds` 59 and 3601; `{minSeverity}` alone with a dial in force; `{restore: true}` with a dial and with none; `{restore: true, minSeverity}`; every reply's three members | `{restore: true, minSeverity}` accepted; `ttlSeconds` 30 accepted; `{minSeverity}` alone cancels the dial in force; the reply omits `configuredSeverity` |
| V14 | LV1 (producer half); LV2 (collector half) | `TestDialLifecycle`: (LV1, fleet) a wall-clock step on the fake clock during a dial leaves the monotonic TTL unaffected; expiry with the collector gone reverts on its own; (LV2, root) the collector audits `expired` with the ended dial's surface when its estimate passes, and when the dialed instance exits | (LV1) the TTL measured on the wall clock, so a step ends the dial early; the revert run only on a collector message; (LV2) no `expired` audit on the instance's exit; `expired` audited with `surface: config` |
| V19 | LV1 (producer half); LV2 (collector half) | `TestDialNeverChangesRedaction`: (LV1) a `DEBUG` dial on a producer whose records carry a planted secret per pattern; (LV2) the same at the collector's ingress re-redaction | a dial that switches the redaction policy off at `DEBUG`, on the producer (LV1) and at ingress (LV2) |
| V33 | LV1 (producer half); LV2 (collector half) | `TestPressureOutranksDial`: (LV1) the producer's admission floor is the quieter of the dial floor and the pressure floor, the dial stays with its TTL running, recovery returns to the dial floor or, after the dial ended, the configured floor, the reply carries both floors; (LV2) the dial's result carries `minSeverity` the dial floor and `admissionFloor` the floor in force, and the audit's `toSeverity` is the dial floor | (LV1) the dial floor wins under pressure; recovery leaves the pressure floor in place; (LV2) the audit's `toSeverity` set to the pressure floor |
| Y3 | LV1 (tag evidence at 0046's CS3 tag step) | 0046's `TestSchemasMatchAppendixA` (S8) over the A.1, A.2 and A.4 DTOs, and `TestProducerSetLevel` (V13), both in `fleet/` at 0046's tag; `fleet_consumer_smoke.py` case `consumer-tagged` at that tag | an A.2 member renamed in a scratch copy fails S8 (the MADR's plant) |
| V1 | LV2 | `TestDashboardDialRaises`: from a control session, a dial at the configured level, louder, and `TRACE`, with `ttlSeconds` 60 and 3600 | the relay sent before the audit is written; `TRACE` refused from the dashboard; the result without `auditId` or `admissionFloor` |
| V2 | LV2 | `TestDashboardDialNeverQuieter`, `TestDialTTLRange` | a dashboard dial of `WARN` over a configured `INFO` applied; `ttlSeconds` absent defaulted to 900 for the dashboard; 59 accepted |
| V3 | LV2 | `TestDashboardRestore`: with an agent dial, a dashboard dial and no dial in force | the restore relayed as `{minSeverity}` instead of `{restore: true}`; audited `cause: dial`; a restore with no dial refused |
| V4 | LV2 | `TestDialTargets`: `*`; an unknown name; a managed server with no running instance, running and not cut over, cut over with no live log session; `magictools` | `*` treated as every target; an unknown name refused with 3005; a `not_cut_over` target relayed; the `*` audit carrying `fromSeverity`; a `magictools` dial relayed over a session instead of applied in process |
| V5 | LV2 | `TestMagictoolsNameReserved`: a registry with a managed server named `magictools` and two others | the entry loaded as a managed server; the whole registry refused, so the two others do not load; no error log naming the entry |
| V10 | LV2 | `TestDialPrecedence` | an agent dial replaces a dashboard dial; a renewal not audited as a new event |
| V15 | LV2 | `TestDialLifecycle`: a log-session reconnect during a dial; a respawn during a dial, with a fleet-wide dial in force | the dial dropped from the table on a reconnect; the respawned child given the old instance's dial; the fleet-wide dial not delivered at the new session's open |
| V16 | LV2 | `TestConfiguredLevelChange`: no dial; a dial quieter than the new configured level; a dial louder; `magictools` with an in-process dial | `OnConfigReloaded` still sets the `LevelVar`, so the `magictools` dial ends at a reload; a configured change removes the dial from the table |
| V17 | LV2 | `TestControlAuditDurable` | a failing fleet-log sink, and the relay happens before the audit is written (the MADR's Confirmation plant); the audit written to the ring only |
| V18 | LV2 | `TestControlAuditMembers`: each case the row lists | `fromSeverity` present on a `*` refusal; `surface` taken from a request member; `priorAuditId` missing on `relay_failed`; `reason` present on `expired` |
| V20 | LV2 | `TestDialTableSurvivesCollectorRestart` | the in-process restart clears the dial table, so a later agent dial overrides the kept dashboard dial and no `expired` audit follows |
| V21 | LV2 | `TestConfiguredLevelResolution`: each case the row lists, for the collector, for `MCP_CSSA_LOG_LEVEL` through CS5's spawn environment builder, and for MagicTools' own handler | an unknown value resolved to `DEBUG` (today's `ParseLogLevel`) instead of `INFO`; no warning naming the key; an empty `mcpLogLevel` not falling back to `logLevel` |
| V22 | LV2 | `TestPerEntryLogLevelUnread` | the per-entry `logLevel` read into the spawn level; a change to it raising a configured change or a restart |
| V23 | LV2 | `TestDialWaitsForDurableAudit` | the audit skipped on a stalled sink and the relay sent; 3001 without `retryAfterMs`; the dial table changed on a 3001 |
| V24 | LV2 | `TestRelayFailureAudited`: the log session drops; no reply by the deadline | the dial kept in the table after a failed relay; no second audit; 3005 returned instead of 3010 |
| V25 | LV2 | `TestReloadWithoutLevelChangeKeepsDial` | every reload audited as a configured change; the `LevelVar` reset on a reload that changes no level |
| V26 | LV2 | `TestConfiguredChangeDetection`: each case the row lists | the poll and SIGHUP paths decode viper's cached copy, so an edit first seen by the poll is parsed stale; a zero-byte read audited; the transient-empty filter kept, so deleting `mcpLogLevel` is no change |
| V27 | LV2 | `TestConfiguredChangeRestartsOnlyLegacy` | `ReloadServers` with an empty request, so every sub-server restarts; a cut-over server restarted; the trigger left at "both non-empty and different" |
| V28 | LV2 | `TestDialSerialisedPerTarget` | the per-target lock removed, so two requests interleave and the second is checked against a stale table; a lock-wait 3001 audited; a configured change dropped at the lock wait |
| V29 | LV2 | `TestProducerRefusalAudited` | the dial entered in the table after a producer error; a mismatched floor accepted with no `producer_refused` audit |
| V30 | LV2 | `TestConfiguredLevelReachesLateSessions` | the configured-level send at log-session open removed; a child that speaks CSSA with no session both restarted and relayed; a failed configured relay not re-sent at the next open |
| V31 | LV2 | `TestConfiguredChangeRetriedUntilAudited` | a configured change refused with 3001 dropped; the retry relays the level its first attempt resolved instead of the current one |
| V32 | LV2 | `TestFleetWideDialReachesLateServers`: each case the row lists | a late session relayed with the remaining TTL below 60 s; a not-running server whose last instance opened a session reported `unavailable`; the fleet-wide dial relayed over a target's own dial in force; a later "all" dial not replacing the fleet-wide one |
| V34 | LV2 | `TestDialDeadlines` | the relay reply deadline set to 30 s; the log session left open at the deadline; `retryAfterMs` 1000; the lock wait 5 s |
| V35 | LV2 | `TestLateAuditAbandoned` | an unstarted audit written after the deadline; a late-landing audit with no `abandoned` event; a `busy` entry carrying an `auditId` |
| V37 | LV2 | `TestDialCheckOrder` | the level rule checked before existence, so an agent `TRACE` for an unknown name gets 3005; precedence checked before availability |
| K3 | LV2; the gate built by 0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md (P6) | 0044's `TestTestsIsolateFromLiveService`, extended in LV2 to this record's tests, checking the fourteen variables | a scratch LV2 test calling `ListenPrimary` without the pipe override fails the gate, naming the test; a scratch LV2 test that sets `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` but not `LOCALAPPDATA` fails, naming the test and the variable; one that sets every variable except `USERPROFILE`; one that sets every variable except `APPDATA`; each fails naming the test and the variable (the MADR's plants) |
| V6 | LV3 | `TestAnalyzeSystemLogsSetLevelTargets`: no targets; listed targets with `magictools`; an unknown name among them; `server_id` and `setLevel` both given | `server_id` used as the dial target; one unknown target stops the others; `levelChanges` placed after the analysis; the declared description silent on `server_id` |
| V7 | LV3 | `TestAgentDialRaiseOrRestoreOnly` | an agent `TRACE` applied; `DEBUG` applied where the configured level is `TRACE`; `INFO` applied where it is `INFO`; a refusal not audited |
| V8 | LV3 | `TestAgentDialTTL` | the default TTL 3600; `ttlSeconds` 3601 accepted |
| V9 | LV3 | `TestAgentRestore` | an agent `RESTORE` ends a dashboard dial; a restore with no dial refused |
| V11 | LV3 | `TestUpdateConfigLevelIsAgentDial` | `update_config` `logLevel` written to the config file; the `LevelVar` set by `update_config` itself; `mcpLogLevel` `TRACE` accepted; the TTL left unset |
| V12 | LV3 | `TestUpdateConfigLevelNoTargets` | the no-server case audited or returned as an error; a not-running server whose last instance opened a session reported `unavailable` instead of `deferred`; a not-cut-over server relayed |
| V36 | LV3 | `TestLevelChangesResultShape` | an analysis failure returned as a tool error; `isError` true with one `deferred` entry; `levelChanges` after the analysis; `update_config`'s JSON block before the sentence |
| Y2 | LV3 | `TestAnalyzeSystemLogsSetLevelTargets` (V6) and `TestUpdateConfigLevelIsAgentDial` (V11) on the tree LV3 starts from and on a scratch copy of it in the other state of 0050-REPORT's removal (the four tools' entries after `inventory.go` line 400 removed if the removal has not landed; restored from the removal's parent if it has) | a scratch inventory without `analyze_system_logs` fails V6's test (the MADR's plant) |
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

Coverage: 58 of 58 decided rows mapped. One row (U2) is verified wholly by 0046's row A15, re-run here; two (Y3, K3)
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
   which step 2 reads; 0044's K3 and G3; 0048's H1; 0049's state; 0050-REPORT). Output: a table in the execution entry
   with each citation as `held`, `moved to <line>` or `changed`. A `changed` citation stops the phase.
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
with it, under 0046's map; K4 at exit.

Entry: LV0's exit met; LR3 (CS3 started, after CS2 and 0044's P1); before CS3's tag step (0046 PR8). LR4 is ruled
(2026-12-16): step 5 runs.

Steps:

1. Re-ground, at CS3's tree, the packages CS1 and CS2 built that LV1 extends: `fleet/cssa/wire` (the DTOs, the schema
   bundle and hash, S8's standard-library generator), the log exporter in `fleet/cssa/internal/export` (the log
   session's method dispatch, W6, W10), the producer's admission floor (where CS1 put it: `logs.Handler` or the
   engine) and 0046's pressure policy (P2). Record each file and its line ranges. A parameter LV1 needs that those
   packages do not provide stops the phase.
2. Write LV1's tests from the map, red: `TestProducerSetLevel`; the producer cases of `TestDialLifecycle`,
   `TestDialNeverChangesRedaction` and `TestPressureOutranksDial`; S8's `TestSchemasMatchAppendixA` extended to
   `SetLevelParams`, `SetLevelResult`, `LogsSetLevelParams`, `LogsSetLevelResult` and the `cssa.control.audit` event.
3. The DTOs in `fleet/cssa/wire`: A.1 and A.2 with their bounds and "exactly one form" rules; A.4's event in 0046's
   restricted schema profile (0046 S13), its enums as listed; the schema bundle and hash regenerated by S8's generator.
4. The producer's handling, on the log session only: the three forms of A.2; any other combination, or `ttlSeconds`
   outside 60 to 3600, refused with 3005 and the floor kept; the dial's TTL on the monotonic clock from receipt
   (`Options.Clock`), reverting at expiry without a message; the dial held across a log-session reconnect; the dial
   floor the louder of the dial and the configured floor; the admission floor the quieter of the dial floor and the
   pressure floor; every reply carrying `minSeverity`, `admissionFloor` and `configuredSeverity`; a dial never changing
   redaction. 0046's P2 dial cases (`TestPressureComposesWithDial`) written here, as 0046's map says.
5. The collector-side plumbing (LR4, ruled 2026-12-16) in `fleet/cssa/collect`: the `cssa.control.setLevel` dispatch
   to a host-supplied function, the per-session `cssa.logs.setLevel` request with the 5 s deadline and the session
   closed at expiry, the hook at log-session open before any other request, per-server cut-over state where 0046's
   source status lacks it, and the public control-session client. Tests LP1 to LP5
   ([above](#lv1-plumbing-tests-lp1-to-lp5)) written red first, against a fake host function, each seen to fail on
   its plant. The step runs inside CS3 and finishes before CS3's tag step; a plumbing parameter that CS2's `collect`
   does not provide and that needs a change to a package outside the files below stops the phase.
6. The race and repeat runs of LV1's timer tests on the Linux machine and this macOS machine.

Files: `fleet/cssa/wire/**` (the level DTOs, the golden data, the regenerated bundle); `fleet/cssa/internal/export/**`
(the setLevel handling); the file of `fleet/cssa` or `fleet/cssa/logs` holding the admission floor, as step 1 records
it; tests beside each; `fleet/cssa/collect/**` (the plumbing, step 5; shared with 0046's CS2); `scripts/plants/0047-lv1.json`. Not
`fleet/CHANGELOG.md` (CS3's step 9 writes 0047's entry), not `fleet/go.mod`, not `fleet/internal/**`.

Hosts: the three hosts, fleet test lines; race on Linux for `./cssa/...`; the timer tests at `-race -count=50` with
`GOMAXPROCS=2` on the Linux machine and this macOS machine; a `_windows.go` file, if one is added, natively on the
Windows laptop before any push (K4).

Exit: as above, with 0046's `TestSchemasMatchAppendixA` green over these DTOs and `fleet_boundary_check.py` exit 0,
before CS3's tag step. Row Y3's tag evidence (`consumer-tagged` at the tag, S8 and V13 green at the tag) is recorded
in this PLAN's execution record when 0046's CS3 tag step runs.

Stop rule: as above; LV1 not exited when CS3 reaches its tag step stops CS3's tag step (0046 PR8).

### Phase LV2: the dial function, audit, relay and configured changes (inside 0046's CS5)

Rows: V1 to V5, V10, V15 to V18, V20 to V32, V34, V35, V37, K3 (27); the LV2 halves of V14, V19 and V33; U1, U3, U4,
U7, U9, U10, U11, U14, U15; K4 at exit.

Entry: LR4 ruled and its plumbing landed; LR5 (the S4 change, then CS4); LR6 (CS5's step 2 on CS5's tree).

Steps:

1. Re-ground, at CS5's tree, every line LV0 recorded for LV2's files (`internal/config/config.go`,
   `internal/config/watcher.go`, `internal/config/unknown_keys.go`, `internal/handler/handlers.go`,
   `internal/handler/io_helpers.go`, `internal/client/sync_manager.go`, `internal/client/lifecycle.go` (read only),
   `internal/logging/logging.go` (read only), `cmd/mcp-server-magictools/main.go`), the collector and fleet log sink
   CS5 built, and LR4's plumbing; record each as held, moved or changed.
2. Write LV2's tests from the map, red, each test setting the fourteen variables where K3 says.
3. A new package `internal/loglevel`: the resolution rule of section 1 (V21) for the fleet-wide sub-server level and
   for `magictools`; the dial table with each dial's surface and estimated end, and the fleet-wide dial; the last
   known state per managed server (U16); the order of checks (V37); the precedence table of section 7 (V10); the
   per-target lock with the 7 s wait and arrival order (V28); the audit through the fleet-log sink with the 2 s
   deadline, the withdrawn and `abandoned` events (V23, V35); the relay with the 5 s deadline and its failure and
   refusal events (V24, V29, V34); the configured change with its retry (V31); the in-process `magictools` target on
   MagicTools' own `logs.Handler` (V4); the table kept across an in-process collector restart (V20).
4. Configured-change detection (section 2): every reload reads the file once, hashes those bytes and loads the same
   bytes into viper before decoding; a zero-byte read skipped on that read; the transient-empty filter replaced by the
   resolved-level comparison; `OnConfigReloaded` stops setting the `LevelVar`; `OnMCPLogLevelChanged` fires when the
   legacy level changes and restarts only the running servers that are not cut over (V25 to V27, V30).
5. The reserved name in the registry load (V5).
6. `main.go`: MagicTools' own start-up level through the resolver (`--debug`, `--log-level`, `logLevel`, `DEBUG`, an
   unknown value `INFO`); the dial function given to CS5's collector as LR4's control handler and log-session-open
   hook.
7. K3: `TestTestsIsolateFromLiveService`'s lists extended to LV2's tests and `internal/loglevel`.
8. The race and repeat runs of LV2's timer tests.

Files: `internal/loglevel/**` (new); `internal/config/config.go`, `internal/config/watcher.go` (shared with 0044's P6,
[Files shared outside 0046's table](#files-shared-outside-0046s-table)); `internal/handler/handlers.go`,
`internal/handler/io_helpers.go` (the restart's scope); `cmd/mcp-server-magictools/main.go`;
`internal/testsafety/live_service_isolation_test.go`; tests beside each; `scripts/plants/0047-lv2.json`. Not
`internal/client/lifecycle.go`, `internal/logging/*` or `internal/handler/diagnostic_handlers.go`.

Hosts: the root and fleet lines on the three hosts; race on Linux with `make race`; the timer tests at
`-race -count=50` with `GOMAXPROCS=2` on the Linux machine and this macOS machine; `make lint` under three GOOS;
Windows primary-bind tests run once 0049's build has landed, else they skip naming 0049 (LR7). The 0045 smoke gate
runs before a push if `CLAUDE.md` then requires it, through the three host lines and under the stop rules of
[The live service (K3)](#the-live-service-k3).

Exit: as above, on CS5's tree, with 0044's `TestPrimaryBoundBeforeFirstSpawn` and 0046's CS5 tests green on the same
tree.

Stop rule: as above; LR4's plumbing missing or different from the ruling stops the phase.

### Phase LV3: the two tools and the dashboard dial (inside 0046's CS5)

Rows: V6, V7, V8, V9, V11, V12, V36, Y2 (8); U2, U5, U6, U8, U12, U16; K4 at exit.

Entry: LR8 (LV2's exit met), on LV2's tree inside CS5.

Steps:

1. Re-ground, at LV2's tree, `internal/handler/inventory.go` (the two tools' entries and the four entries after line
   400), `internal/handler/diagnostic_handlers.go` (`AnalyzeSystemLogs`, `UpdateConfig`, the lines the MADR cites at
   `:194-200,229-250,306-321`, and CS5's `source` filter and fleet-view tail), the dashboard files and LR4's control
   client; record each as held, moved or changed; record 0050-REPORT's state for Y2.
2. Write LV3's tests from the map, red.
3. `analyze_system_logs`: the `setLevel` input of A.3, calling LV2's dial function in process with surface `tool`;
   `server_id`'s description saying it filters the analysis only; the annotations no longer read-only; `levelChanges`
   in the JSON envelope before the analysis; `analysisError` and a result, not a tool error, when the analysis fails
   after targets were evaluated; `isError` by A.3's rule.
4. `update_config`: `logLevel` and `mcpLogLevel` as agent dials (`DEBUG`, `INFO`, `RESTORE`; the 900 s TTL); nothing
   written to the config file; the `LevelVar` set only through the dial function; the result one sentence and a JSON
   code block holding `levelChanges`; the other keys unchanged.
5. The dashboard dial, in the dashboard process: one target per call, a level at or louder than the configured level,
   `TRACE` included, `ttlSeconds` 60 to 3600 required, `reason` required, or restore; through LR4's control client;
   the result's floors and `expiresAt` shown; in `dashboard_views_ext.go`, `dashboard_views_mid.go` and a new
   `cmd/mcp-server-magictools/dashboard_level_dial.go`, wired in `main.go`.
6. U2: 0046's `TestControlCredentialNotReachableFromTools` run over the handlers this phase changes, with its plant.
7. Y2: V6's and V11's tests on both trees.

Files: `internal/handler/diagnostic_handlers.go`; `internal/handler/inventory.go` and the inventory tests (shared with
0044's P6, [Files shared outside 0046's table](#files-shared-outside-0046s-table));
`cmd/mcp-server-magictools/dashboard_views_ext.go`, `dashboard_views_mid.go`, `main.go`, and the new
`dashboard_level_dial.go`; tests beside each; `scripts/plants/0047-lv3.json`. Not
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
- LV2 and LV3: LV3 is reverted before LV2. Reverting LV3 restores today's `update_config` writes and drops
  `setLevel`, as section 6 states for the time before the dial function lands. 0046's Rollback reverts CS5 "as one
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
- The MADR's follow-ups for the next review are recorded as not executed, with "no decided row" as the reason.
- The status moves to `implemented` only when all of the above hold.

## Follow-ups for review

Not decided by this PLAN; for the owner or the PLAN's review.

1. **Shared files missing from 0046's and 0044's ownership tables.** `internal/config/config.go` and
   `internal/config/watcher.go` (0044's P6 file list names `internal/config/*`; LV2 writes both);
   `internal/handler/inventory.go` and its inventory tests (0044's P6 "the inventory files" and I5; LV3 writes them);
   `fleet/cssa/wire/**` and `fleet/cssa/internal/export/**` (0046's CS1 and CS2; LV1 writes them, inside CS3). Listed
   here in [Files shared outside 0046's table](#files-shared-outside-0046s-table); neither accepted PLAN is edited.
2. ~~**LR4**, the collector-side plumbing.~~ **Closed** 2026-12-16 by the owner's ruling "In LV1, inside CS3
   (Recommended)" ([LR4, ruled](#lr4-ruled-the-collector-side-plumbing)).
3. **Rollback granularity.** 0046's PLAN reverts CS5 "as one commit"; this PLAN's LV2 and LV3 are phases the owner
   commits at their ends, inside CS5. Either CS5's rollback reads "as one unit, its LV commits included", or LV2 and
   LV3 are staged into CS5's one commit. This PLAN assumes the first.

## Execution record

Passes are numbered as they run: `Phase <name>, pass <n> (<date>)`, each with the commands, exit codes and output that
verify it, the plants' `CAUGHT` lines, and a dated deviation entry for every departure from this PLAN.
