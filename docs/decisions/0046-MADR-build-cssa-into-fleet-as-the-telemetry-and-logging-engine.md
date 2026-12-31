---
status: accepted
date: 2026-12-31
decision-makers: repository owner
consulted: "a fresh full review of this record as split (2026-12-12, findings F1-F39 and owner questions OQ1-OQ5; F1-F24 folded 2026-12-13 with the owner's rulings Q23-Q27, F25-F39 kept as follow-ups); a delta check of that fold (2026-12-13, D-1 to D-6, folded with the owner's ruling Q28, its other follow-ups kept); 0038-REPORT (CSSA redesign, its web research W1-W11 and review amendments G1-G6, H1-H5, C1-C7); 0025-MADR and 0025-PLAN (observability truthfulness; dead-dispatcher deletion; the owner's B6 token-ledger ruling); 0033-MADR (declared schemas); 0043-REPORT (fleet relocation and owner direction 2026-12-11); 0044-MADR (HFSC, its handshake Appendix A.6 and its cryptographic review); an independent review of this record's first draft (2026-12-11, findings R1-R49, folded 2026-12-12); a focused cryptographic review of Appendix A.9 (2026-12-12, findings K1-K17, folded); a delta-only re-check (2026-12-12, folded with its 11 follow-ups); a second, confirming delta re-check (2026-12-12, failed; log-level control split into 0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md by owner ruling, the rest folded); 0046-REPORT (Q6 and Q10 research); MCP 2026-07-28 and SEP-2577 (Logging deprecated); MCP SEP-414; this repository at 2508239; go-mcp-lib at 9695072; the Go 1.27.5 standard library (log/slog, testing/slogtest, hash/crc32, encoding/json/v2, net, os) read through go doc and a build probe; golang.org/x/sys v0.50.0; record pass 2 (2026-12-15): the owner's request and scope ruling of 2026-12-15 (quoted in Context), this repository re-read at f7aa23c (the labels 2508239, 2f795ed, 9695072 and 8df5892 above and below are the first pass's), go-mcp-lib at 23c8bca and at its tag v0.1.0, the fleet module as published at fleet/v0.2.0 (f26781a), 0048-MADR (accepted) and its PLAN (implemented), scripts/fleet_boundary_check.py and scripts/fleet_consumer_smoke.py, golang.org/x/sys v0.41.0 (the fleet module's) beside v0.50.0 (the root's), 0044-MADR after its own record pass 2 (2026-12-15), 0025-PLAN (proposed, not executed), and 0050-REPORT as context only; record pass 3 (2026-12-15): the owner's rulings of 2026-12-15 on this record's row J1, on 0044's rows F5, F7, U3 and U6, and on a missing-case review's items M1, M2 and M4 (quoted in Context), that review's items M5 and M6 decided under standing rules (this repository's CLAUDE.md, 0010, and 0048's PLAN row H1), 0044-MADR after its record pass 3 of the same day, 0025-MADR (accepted) and its PLAN (proposed, not executed), 0049-MADR (accepted) and its PLAN (in progress), and this repository at 69f0985 for the lines rows K1 and K3 cite; record pass 5 (2026-12-15): the owner's rulings of 2026-12-15 on the PLAN's schema-generator item PR7 and on get_internal_logs' members and output bound (quoted in Context), this repository at 4544c76 (fleet/diagnostics/tool.go, internal/handler/diagnostic_handlers.go), mcplib v1.4.1 diagnostic.go in the module cache, and go-mcp-lib's 0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md, its row V48; record pass 7 (2026-12-18): the owner's ruling of 2026-12-18 on 0044's Phase PS deviation 3 (quoted in the record pass 7 amendment), 0044-MADR after its record pass 7 (row G10), 0044-PLAN's Phase PS passes 1 and 2, PS's uncommitted working tree (fleet/internal/ipc/ipc.go:23-33,98-100), and the untracked 0053-MADR and 0053-PLAN; record pass 8 (2026-12-18): the owner's ruling of 2026-12-18 on 0047's missing-case review item R6 (quoted in Context), 0047-MADR after its record pass 5, and fleet/diagnostics/redact.go at a5da3f2; record pass 9 (2026-12-19): the owner's rulings of 2026-12-18 and 2026-12-19 on row S22, on this record's status and on 0047's A.4 design study (D1, D4, D6; quoted in Context), 0047-MADR after its record pass 6, JSON Schema 2020-12 core and validation (sections 6.4, 7.1, 7.2, 10.2), Understanding JSON Schema's regular-expression subset, OpenAPI 3.1's discriminator object, fleet/go.mod, go.mod and go-mcp-lib's go.mod in the working tree, and github.com/google/jsonschema-go v0.4.3 in the module cache; record pass 22 (2026-12-22): the owner's rulings of 2026-12-22 on the PLAN's CS2 part (a) pass 1 (quoted in the record pass 22 amendment), 0044-MADR's Appendix A.6.1 (its record pass 18), this repository at c5d832d (fleet/internal/handshake, fleet/cssa/wire/schema/1/), encoding/json/v2's decoding of non-integer literals into an int (scratch probe), and C1 to C3 derived two ways, a Python script and a scratch Go test through the committed handshake.Transcript, Extend and MAC; record pass 23 (2026-12-22): the independent review of the shared handshake contract that row A27 asked for (its scratch evidence: rederive.out, injectivity.out, probe.out), the owner's rulings of 2026-12-22 on it and on starting CS2 (quoted in the record pass 23 amendment), and 0044-MADR's record pass 21 (rows G35, G37, G38, G41, G42 and G44); record pass 24 (2026-12-22): the owner's ruling of 2026-12-22 on the import cycle the PLAN's CS2 part (a) pass 2 found (quoted in the record pass 24 amendment), and that pass's scratch probe of the cycle; record pass 25 (2026-12-22): the owner's rulings of 2026-12-22 on the PLAN's CS2 part (a) pass 3 (quoted in the record pass 25 amendment), that pass's PLAN entry and Gates table, this repository at 8d9cf57 (fleet/cssa/logs/logs.go, fleet/cssa/engine.go), and pass 3's uncommitted tree (fleet/cssa/export/lane.go and export.go, fleet/cssa/credential.go, fleet/cssa/internal/core/core.go); record pass 26 (2026-12-23): the owner's rulings of 2026-12-23 on the PLAN's CS2 part (a) pass 4 (quoted in the record pass 26 amendment), that pass's entry and Gates table, this repository at b885a26 (fleet/cssa/wire/schema.go) and pass 4's uncommitted tree (fleet/cssa/engine.go, catalog.go, fleet/cssa/export/export.go and lane.go, fleet/cssa/logs/logs.go and its tests); record pass 27 (2026-12-23): a code review of the PLAN's CS2 part (a) pass 5 (FIX REQUIRED; its probes of the lanes' loop and of the drain), the owner's rulings of 2026-12-23 on it (quoted in the record pass 27 amendment), and pass 5's uncommitted tree (fleet/cssa/engine.go, fleet/cssa/export/lane.go, conn.go and export.go); record pass 28 (2026-12-23): the owner's rulings of 2026-12-23 on the PLAN's CS2 part (a) pass 6 (quoted in the record pass 28 amendment), that pass's entry and its scratch probe of the lanes' loop with a session up (probe-connected.out), and pass 6's uncommitted tree (fleet/cssa/engine.go, fleet/cssa/export/lane.go and export.go); record pass 30 (2026-12-24): the owner's rulings of 2026-12-24 on the PLAN's CS2 part (b) pass 1 (quoted in the record pass 30 amendment), that pass's entry and scratch evidence (rows1.txt, rows2.txt, openrows.py), this repository at 042e3da (fleet/cssa/engine.go, catalog.go, internal/core/core.go, internal/ring/ring.go, wire/protocol.go; fleet/internal/ipc; fleet/hfsc/sys_unix.go, sys_windows.go, store.go, janitor.go), and 0044-MADR's record pass 30 (rows G78 to G80); record pass 31 (2026-12-24): the owner's rulings of 2026-12-24 on the missing-case review of CS2 part (b) after record pass 30 (quoted in the record pass 31 amendment), that review (session scratch, not committed), and this repository at 042e3da (fleet/cssa/engine.go:221-246,278,310,336-338,447,656,661, fleet/cssa/catalog.go:265-275, fleet/cssa/internal/core/core.go:105-128, fleet/cssa/internal/ring/ring.go:93-95,182-191,253-287,312-317, fleet/cssa/query/query.go:57,61, fleet/cssa/query/series.go:95-99,158,214-217; fleet/hfsc/store.go:27-32,379-380, fleet/hfsc/sys_windows.go:62, fleet/hfsc/janitor.go:63); record pass 32 (2026-12-24): the owner's rulings of 2026-12-24 on CS2 part (b) pass 2's stop (quoted in the record pass 32 amendment) and that pass's entry in the PLAN; record pass 33 (2026-12-24): the owner's rulings of 2026-12-24 on CS2 part (b) pass 3's two stop items (quoted in the record pass 33 amendment), that pass's entry in the PLAN, and this repository at 87ea0b7 with pass 3's uncommitted tree (fleet/cssa/query/gateway.go:207, fleet/cssa/catalog.go:189,362-369, fleet/cssa/ingress.go, fleet/cssa/internal/core/core.go, fleet/cssa/internal/lock/lock_test.go:142); record pass 34 (2026-12-24): the owner's rulings of 2026-12-24 on the code review of CS2 part (b) pass 3 (quoted in the record pass 34 amendment), that review (session scratch, not committed), and this repository at 87ea0b7 with pass 3's uncommitted tree (fleet/cssa/collect/conn.go:104-110,134,198,336, fleet/cssa/collect/collect.go:366-385, fleet/cssa/collect/credentials.go:164-166,267-268, fleet/cssa/collect/runfiles_windows.go:52, fleet/cssa/collect/runfiles_windows_test.go:53, fleet/cssa/collect/session_test.go:175-187, fleet/cssa/ingress.go:184-200, fleet/cssa/engine.go:727-740, fleet/cssa/catalog.go:444, fleet/cssa/runtimemetrics/hostcpu/hostcpu.go:54); record pass 35 (2026-12-24): the owner's ruling of 2026-12-24 on the build's A39 choice (quoted in the record pass 35 amendment), and fleet/cssa/wire/dto.go:291 and fleet/cssa/wire/schema/1/bundle.sha256 in the same tree; record pass 36 (2026-12-24): the owner's rulings of 2026-12-24 on CS2 part (b) pass 4's seven stop items and on K4, and the order "Record pass, then pass 5 (Recommended)" (quoted in the record pass 36 amendment), that pass's entry and its review's fixes in the PLAN, and this repository at 41b0958 (fleet/cssa/ingress.go:33-54,84-91,137-148, fleet/cssa/internal/ring/ring.go:29-30,55-70, fleet/cssa/internal/window/window.go:221,282, fleet/cssa/templates.go:109, fleet/cssa/query/snapshot.go:28-62,113-141, fleet/cssa/query/gateway.go:153-157, fleet/cssa/wire/dto.go:165-166, fleet/cssa/validate.go:388, fleet/cssa/internal/state/state.go:102, fleet/cssa/collect/ingest.go:534,538, fleet/cssa/collect/discover.go:70-77); record pass 37 (2026-12-24): the owner's rulings of 2026-12-24 on the PLAN's CS2 part (b) pass 5 finding and on its code review's findings (quoted in the record pass 37 amendment), that review (session scratch, not committed), and this repository at 4ee8615 (fleet/cssa/collect/capacity.go:26,42, fleet/cssa/collect/ingest.go:355-414,438, fleet/cssa/collect/reader.go:31-43, fleet/cssa/collect/credentials.go:355-370, fleet/cssa/collect/pass5_test.go:383-387, fleet/cssa/ingress.go:119,141,206-241,345,454, fleet/cssa/internal/window/window.go:262-271, scripts/plants/0046-cs2.json); CS3 re-ground (2026-12-25): the owner's rulings of 2026-12-25 on rows K5 to K11 (quoted in the CS3 re-ground amendment), this repository at 79f01b8 and 0056's branch at 16da459"
informed: "every fleet MCP server that will import github.com/maccavelli/mcp-server-magictools/fleet; mcp-server-duckduckgo as the first downstream adopter, under its own record (row Q29, owner ruling 2026-12-13, which removed mcp-server-recall, mcp-server-socratic-thinker and mcp-server-magicdev as following adopters of this work)"
---

# Build CSSA into fleet as the telemetry and logging engine

## Context and Problem Statement

CSSA is the fleet's observability path: logs, metrics, execution signals,
spans, health, and dashboard state, both inside each MCP server and between
each server and MagicTools.
[0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md](../reports/0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md)
assessed a ground-up redesign and listed the owner decisions a MADR must take.

**Owner direction.** The owner has selected these (0038 "Owner decisions
needed"):

* the goal;
* CSSA ownership of telemetry and logs;
* JSON-RPC 2.0 with JSON;
* a public `/fleet` surface;
* MagicTools first, then DuckDuckGo;
* HFSC as a separate effort.

On 2026-12-11 the owner also directed that `/fleet` house the CSSA redesign
and be adopted by the other servers
([0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md),
"Owner direction 2026-12-11"). The owner then asked to "move [CSSA] forward".
*(Record pass 2, 2026-12-15: that move, 0043's stage S1, is done under
[0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md),
`accepted`, with its PLAN `implemented`; `fleet/v0.2.0` is published.)*
This record turns the report into a decision, in the same shape as the HFSC
record,
[0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md),
whose transport and authentication primitives it reuses.

**Review, 2026-12-12.** An independent review of the first draft found 3
blockers, 21 major and 25 minor findings (R1–R49). Each was checked against
the source before it was folded. "Review disposition" in More Information
records where each one went. Two rules governed the fold:

* A finding that fixes a defect or fills a gap, and stays within what 0038,
  0044 or the owner specified, is applied and gets a decided row.
* A finding, or an earlier draft choice, that departs from what 0038, 0044,
  0025 or the owner specified was **not** decided by the fold. It became an
  owner question, Q5–Q12. This includes four amendments to 0038 that the
  first draft had recorded as decided.

**Owner rulings, 2026-12-12.** The owner ruled Q1–Q12 and the clock-skew
refinement in one prompt. Each ruling is a state-table row, and the text
below is written to it. In short:

* Q1: the credential is delivered by an environment variable that the server
  unsets after reading.
* Q2: long-term history comes from a later history-adapter record.
* Q3: the log-level dial is deferred to a later record. **Superseded** by
  the Q10 re-ruling below: the full dial is in v1.
* Q4: after DuckDuckGo, adoption runs Recall, then Socratic Thinker, then
  MagicDev.
* Q5: the collector accepts the current and previous schema hashes.
* Q6: the text parse of `token_spend` and the orchestrator signal stays as a
  business-ledger input. **Withdrawn**; see the re-ruling below.
* Q7: the peer PID is diagnostic only.
* Q8: trace context uses unprefixed `traceparent` and `tracestate`, per MCP
  SEP-414.
* Q9: CSSA names stay; duration buckets go to 300 s; severity uses an offset
  mapping.
* Q10: the Badger log sink and the MCP log bridge are retired, and
  `get_internal_logs` shows the serving process's own logs only. **Withdrawn**
  in part; see the re-ruling below.
* Q11: all four wire amendments to 0038 are accepted.
* Q12: there is no loopback fallback.
* Skew: compared using the batch's `sentAt`.

**Reopened, 2026-12-12.** The owner then reopened Q6 and Q10 for research:
Q6 to be "better designed, and optimized, with improved standards and best
practices adherence, and better protocol efficiency"; Q10 to keep sub-server
log forwarding to MagicTools, over CSSA, "a dedicated channel, optimized for
json log traffic frames", with a schema. The research and options are in
[0046-REPORT-research-the-ledger-signals-and-the-sub-server-log-channel.md](../reports/0046-REPORT-research-the-ledger-signals-and-the-sub-server-log-channel.md).

**Re-ruled, 2026-12-12**, on that report's options:

* Q6, ledger: the LLM pool is the one synchronous ledger behind
  `TokenSpendThresh`, and the `token_spend` carrier is retired (option L1).
* Q6, attribution: per-spawn LLM credentials; the pool attributes spend from
  its credential table (option A1). The owner first chose MCP input
  requests (A3). The option text had wrongly called them the successor to
  sampling, when they carry `sampling/createMessage`, which MCP 2026-07-28
  deprecates ("New implementations SHOULD NOT adopt it"). Re-asked with the
  correction, the owner chose A1.
* Q6, outcome: a typed `_meta` signal, version 2, is the only tool-outcome
  input; result content is never parsed or rewritten (option O1).
* Q10, channel: sub-server logs travel on a second CSSA connection per
  producer, `profiles: ["logs"]` (option C1).
* Q10, flow: pipelined `cssa.logs.append` requests, at most 4 in flight
  (option F1).
* Q10, signaling: the full log-level dial is in v1, with TTL, audit and a
  control role (option G3). That supersedes Q3's deferral.
* Q10, readers: the fleet log view is kept. The dashboard and
  `analyze_system_logs` see every source; `get_internal_logs` gains a
  `source` filter that defaults to the serving process (option V1).

**Cryptographic review, 2026-12-12.** A focused, independent review of
Appendix A.9 found the construction sound with fixes: one blocker (K1, the
profile selection revealed a credential's role before any proof), seven
should-fix findings and nine notes. Its own derivation reproduced the vectors
C1–C3 and 0044's V1 and V2. The owner ruled K5, who may hold the control
credential: the dashboard process only (option A). Every finding is folded;
the disposition is in More Information.

**Delta re-check, 2026-12-12.** A delta-only re-check confirmed that every
review and cryptographic fix landed, and found contradictions, three silent
departures, and eleven follow-ups outside its questions. The owner ruled:

* Q13: the dashboard alone holds the control credential (K5 option A, kept).
* Q14: pre-auth admission is 16 slots and a queue of 64, and when the queue
  is full the oldest queued connection is closed, keeping 0044's protection
  against a stuck client.
* Q15: the fleet log file is the audit event's durable copy; the ring copy
  is ordinary, and 0038 H3's error partition is unchanged.
* Q16: the dial may target MagicTools' own source, as 0038 C5 proposed.
* Q17: the per-spawn LLM credential travels in the existing `MCP_LLM_TOKEN`.
* Q18: the agent may set log levels for troubleshooting through
  `analyze_system_logs`, for MagicTools itself, listed sub-servers, or all of
  them. It may only raise to `DEBUG` (or `INFO`) or restore, with a TTL that
  reverts on its own. `TRACE` comes only from the dashboard dial or a person
  editing the config file, and every tool refuses it. This replaces the same
  day's narrower answer, a tool floor of `INFO`, which the owner withdrew
  ("when magictools is troubleshooting issues the agent should be able to
  change both the magictools log level, as well as specific sub servers or
  all sub servers log levels to debug. trace should be gated to the
  dashboard dial").
* Q19: all eleven follow-ups are folded now.
* Q20: `update_config`'s `logLevel` and `mcpLogLevel` keys follow the same
  rules as the agent's dial (raise or restore, with a TTL), and a persistent
  level comes only from a person editing the config file.

**Second delta re-check and split, 2026-12-12.** A confirming delta re-check
of that fold failed: each fold had fixed the last findings and added new
ones, mostly in log-level control. The owner ruled "Split out log-level
control". The dashboard dial, the agent's dial, `update_config`'s level keys,
the `cssa.control.audit` event, and the rulings that govern them (Q3 as
re-ruled by Q10 G3, Q13, Q15, Q16, Q18 and Q20, plus two new rulings on the
dashboard dial's direction and on restore) moved to
[0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md).
The ruling summaries above are history; 0047 is normative for them. This
record keeps the transport, the handshake, the control role and its
credential, the log channel, and the level a child starts at. The owner also
ruled that events are bounded by construction (section 5). The re-check's
other findings are folded here, and More Information, "Second delta re-check
disposition", says where each went.

**Owner rulings after the split, 2026-12-12.** Three, each a state-table row:

* Events carry no free attributes. Anything an event needs is a field of
  its schema-declared payload, so the construction bound is complete and
  nothing is cut or dropped (row S18). Logs, metrics, spans and state keep
  their attributes.
* "Fold gap fills now": each re-check follow-up that fills a gap without
  departing from 0038, 0044 or an owner ruling is a decided row; any other
  is an open row (row Q21; More Information, "Follow-ups").
* Trailing log loss is made visible by a gaps-only `cssa.logs.append`: when
  the log exporter has shed records and has nothing else to send, it sends
  one with no records and only a `gaps` list, on the 200 ms flush timer
  (rows W15 and Q22).

**Fresh full review, 2026-12-12, and owner rulings, 2026-12-13.** A fresh
full review of this record as split found one blocker (F1: cursors and gap
ranges used a per-instance `seq` inside rings that outlive instances), 23
should-fix findings (F2–F24), 15 notes (F25–F39) and five owner questions
(OQ1–OQ5). The blocker and every should-fix finding are folded; the notes are
follow-ups for the next review (More Information, "Full review disposition"
and "Full review follow-ups"). The owner ruled the five questions, each a
state-table row:

* Q23 (OQ1): log forwarding is implied by orchestration. Every server with
  `ORCHESTRATOR_ENABLED: "1"` forwards logs once it is cut over, and there is
  no per-server opt-out short of disabling orchestration.
* Q24 (OQ2): only the primary MagicTools runs the collector and writes
  `current.json`, as 0044 section 14 has only the primary broker. A secondary
  runs a local engine only, and its children get no CSSA variables.
* Q25 (OQ3): the auth file's shared LLM token is retired. The pool accepts
  only per-spawn credentials, and the auth file keeps the port for
  diagnostics only.
* Q26 (OQ4): pressure wins while it lasts. The admission floor in force is
  the quieter of the dial's floor and the pressure floor.
* Q27 (OQ5): the version 2 change to `fleet/orchestrator` is built in this
  repository after 0043's move, never in go-mcp-lib ("the /fleet extensions
  need to be migrated to mcp-server-magictools before having work done in
  it"). Until a server adopts version 2, the gateway keeps parsing its text
  form.

**Delta check, 2026-12-13.** A delta check of that fold found defects, folded
here, and asked how the gateway knows that a server is cut over. The owner
ruled, as row Q28: observed, with both sets of variables sent. Every
orchestrated server is spawned with the CSSA variables and the legacy log
variables until the last cutover, and a server that speaks CSSA uses CSSA
and ignores the legacy ones. "Cut over" means that the server's current
instance has opened a CSSA session (section 6, "Signaling"). More
Information, "Delta check disposition", says where each finding went.

**Owner request, 2026-12-15 (record pass 2).** Quoted: "hold the duckduckgo
work, we need to focus on the CSSA and HFSC refactoring now that /fleet is
migrated to magictools." Scope ruling: "0044, 0046 and 0047 (Recommended)".
This pass follows 0044's own record pass 2 of the same day, which left 0044's
Appendix A.6 and its section 7 handshake parameters unchanged, so Appendix
A.9 here still extends a stable contract. It re-grounds this record at
`f7aa23c` after the fleet move (0048, implemented 2026-12-15), rewrites
sections 2 and 14 for it, fixes the citations that moved or changed, and adds
rows Y1 to Y9 (the move, the tag, the duckduckgo hold and the LLM-trace
ownership 0044 hands here), I1 to I4 (0050-REPORT) and J1 to J2 (0025's
PLAN). Where CSSA needs the root module's consumption mechanism or a tag
order, it references 0044's rows F5 and F6 instead of deciding them again.
The owner's
[0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md](../reports/0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md)
is context only: a report decides nothing, so every I row holds whether or
not its removal lands first. ~~One row is open, J1.~~ *(Record pass 3: J1
was ruled on 2026-12-15, below.)* The pass is summarised in
More Information, "Amendment 2026-12-15: record pass 2".

**Owner rulings, 2026-12-15 (record pass 3).** The owner ruled this record's
open row J1, 0044's open rows, and three items of a missing-case review of
0044 and this record (review items M1 to M6; review IDs, not state-table
rows). Those that bind this record, verbatim and dated, each a decided row:

* Row J1, 2026-12-15: "Split: 0025 keeps 6-8 (Recommended)". 0025 keeps
  Phases 6, 7 and 8, the live-defect fixes, with Phase 7's HFSC half dropped
  (0044 rows U3 and U8), and runs soon; this record supersedes 0025's Phases
  12 and 13.
* Review item M1, 2026-12-15: "S4+P6, then CS4, CS5 (Recommended)". The
  ruling's text: "One S4 change carries the runtime move, the root require,
  HFSC P6 and the shared handler deletion; then CSSA CS4, then CS5. 0046
  reworded to 'with or after P6'." Row K1.
* Review item M2, 2026-12-15: "Label unfinished packages (Recommended)".
  Row K2.
* Review item M4, 2026-12-15: "Split the cutover (Recommended)". Row Y10.
* 0044's rows F5 ("Root replace + tag gate (Recommended)") and F7
  ("go-mcp-lib v0.2.0 first"), both 2026-12-15, settle what rows Y5 and Y7
  referenced as open.

Review items M5 (live-service isolation) and M6 (hosts) are decided under
standing rules, rows K3 and K4. No row is open. The pass is summarised in
More Information, "Amendment 2026-12-15: record pass 3".

**Owner rulings, 2026-12-15 (record pass 5).** A review of this record's
draft PLAN put two items to the owner. Verbatim and dated:

* The PLAN's item PR7, the schema generator's dependency, 2026-12-15:
  "Stdlib generator". Row S8's generator uses the standard library only.
  The review found that this needs no amendment here, so no row changes;
  section 2 is annotated for later readers.
* `get_internal_logs`' members and output bound, 2026-12-15: "Keep args,
  cap at 256 KiB (Recommended)". Row L21.

No row is open. The pass is summarised in More Information, "Amendment
2026-12-15: record pass 5".

**Owner ruling, 2026-12-18 (record pass 8; pending re-approval).** A
missing-case review of 0047 asked how 0047's A.4 audit event states "32
hex" in this record's restricted schema profile, which had no `pattern`
(review item R6). The owner ruled, verbatim, "Add `pattern` to 0046's
profile", not the review's recommendation. Row S13 is amended and row S22
added (open). This pass changes a decided row of an accepted record, so it
binds only once the owner re-approves it; until then the profile stays as
section 3 states it before this pass, and phase CS1 does not build
`pattern`. The pass is summarised in More Information, "Amendment
2026-12-18: record pass 8".

**Owner rulings, 2026-12-18 and 2026-12-19 (record pass 9).** 0047's open
row V52 asked how 0047's A.4 states its presence rules, which this record's
profile could not. A design study of A.4 (2026-12-19) put six questions;
three bind this record. Verbatim:

* 0047's D1, the form of catalog schemas: "The standard 2020-12 subset
  (Recommended)". Row Q30: event and state schemas become JSON Schema
  2020-12 documents in a restricted dialect with faceted discriminated
  unions (section 3).
* 0047's D4, the validator: "Add jsonschema-go to fleet" (not the study's
  recommendation, a standard-library validator with an oracle test). Row
  Q31: `github.com/google/jsonschema-go v0.4.3` is admitted, in one
  internal package (section 2, row X3).
* 0047's D6, change after the tag: "Additive only; else a new event name
  (Recommended)". Row S24.
* Row S22, how a `pattern` meets redaction: "Check the pattern before
  redaction (Recommended)".
* This record's status: "Set proposed until you re-approve (Recommended)".
  The record is `proposed` until the owner re-approves record passes 8 and
  9, which must happen before phase CS1, the phase that builds them.

Row S13 is amended again, and new rows S23 (the union rules) and S24 are
added. The pass is summarised in More Information, "Amendment 2026-12-19:
record pass 9".

### Grounding facts

These were re-read on 2026-12-11 at HEAD `2508239`. The report's findings
are cited by their IDs (F1–F6), with line numbers as recorded there.

*Record pass 2, 2026-12-15:* re-read at this repository's HEAD `f7aa23c` and
go-mcp-lib's `23c8bca`. Of 50 citations in this table and in the numbered
sections and More Information, 36 held, 2 moved (`fleet/diagnostics` and
`fleet/orchestrator`, now in this repository), 7 changed (the two revision
labels, the `go` directive in section 2, the x/sys version below, the
"re-encodes every text block" claim of section 13, and the move's status in
section 14 and in the go-sdk amendment), none is gone, and 5 are unverified
(listed after the second table, with what would verify each). Each moved or
changed one is fixed in place, struck or annotated. The labels `2508239`,
`2f795ed`, `9695072` and `8df5892` are the first pass's. Facts the move added
are in the second table, "Grounding added in record pass 2".

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| Dead dispatcher | `CSSAPacket`, eight channels of 2,048, `cssaWorker` executes `_ = packet`; `CSSASyncOperations` has no writer but is read into `cssa_sync` and shown on two dashboard views | `internal/telemetry/telemetry.go:33,47,54-57`; `optimization_metrics.go:17`; `internal/client/snapshot_helpers.go:100`; `cmd/mcp-server-magictools/dashboard_views_mid.go:36`, `dashboard_views_ext.go:31` |
| Accepted deletion | 0025 E3 (accepted) deletes the dispatcher and `cssa_sync`; its PLAN Phase 6 ("Delete the CSSA dispatcher") is ~~`proposed`~~ `accepted` and not executed (*record pass 6, 2026-12-17:* frontmatter `accepted`; the execution record is still empty; `cssaWorker` is still `internal/telemetry/telemetry.go:54-57`) | `0025-MADR-…:104`; `0025-PLAN-…:241` (*record pass 2:* held at `f7aa23c`; the PLAN's "Execution record" at `:456` is still empty; rows J1, J2) *Record pass 10, 2026-12-20 (CS0 pass 1, rows 53 and 58; moved, not wrong):* Phase 6 is at `0025-PLAN-…:252` (~~`:241`~~) and the "Execution record" at `:471-474` (~~`:456`~~), still empty |
| Ring | 128 MiB mmap, 64 KiB gauge header, a process-local mutex; no per-record length, checksum, sequence, or cursor; the reader copies the whole region | `internal/telemetry/ringbuffer.go:18-20`; 0038 F2 |
| Ring log records | A 2-byte tool-ID prefix before JSON, newline-split by the reader. `WithAttrs` and `WithGroup` are lost to the ring. Attributes can overwrite `time`, `level`, `msg`. The ring bypasses sink redactors | 0038 F3; `internal/telemetry/ringbuffer_handler.go` |
| LLM trace | `HFSC_LLM_TRACE\|` log notifications decoded by `handleLLMTrace`; no producer found in sibling sources | `internal/client/lifecycle.go:297-298,821`; 0038 F4 (*record pass 2:* the code held at `f7aa23c`, and `handleLLMTrace` is also the only writer of `hfsc_trace` documents, `lifecycle.go:854` calling `db.FlushHFSCTrace`; the "no producer" claim is unverified, because no sibling source was searched in this pass; row Y9) |
| Signals in results | The proxy parses text JSON for `token_spend` and `__orchestrator_signal`; the `_meta` signal from `fleet/orchestrator` is not read | `internal/handler/proxy_postprocess_helpers.go:17-64`; 0038 F5 |
| Dashboard transport | UDP loopback ports 49166–49170, every 500 ms, `BudgetBytes` 8,192 that the trim does not enforce; direct Recall `get_metrics` pulls | `internal/telemetry/udp_server.go:18,22,143`; `internal/client/snapshot_helpers.go:48-63`; 0038 F6 |
| Sibling telemetry | Recall, Socratic Thinker and MagicDev each run their own UDP payload, units, and history. Socratic sums cumulative samples into a 30-day total (a source-proven arithmetic bug). DuckDuckGo has no dashboard transport | 0038 "Cross-repository telemetry inventory" |
| Runtime split | go-mcp-lib has no server logging sender and no client log handler (FA13, FA14, FA43, FA44); CSSA must not reopen them | go-mcp-lib 0016 |
| HFSC primitives | 0044 decides `fleet/internal/ipc` (Unix-domain sockets on Linux and macOS, `go-winio` named pipes on Windows, with a per-generation random name, a current-user SID descriptor, and remote clients and name squatting refused), a 4-byte length-prefixed JSON-RPC frame codec, the `os.UserCacheDir` root and instance layout, and the A.6 mutual-HMAC handshake, reviewed cryptographically | 0044 sections 4, 7, Appendix A.6 |
| Standard library | `testing/slogtest` tests `slog.Handler` implementations; `hash/crc32` provides Castagnoli | `go doc testing/slogtest`; `go doc hash/crc32.Castagnoli` |
| slogtest groups | The conformance cases use groups named `G`, `H` and `I` and expect each group as its own nested map | `$GOROOT/src/testing/slogtest/slogtest.go:134,148,163,178` |
| JSON v2 | `encoding/json/v2` builds with `GOEXPERIMENT` unset at go1.27.5 (a scratch probe built with and without `jsonv2`); 0044 records that a `nojsonv2` build is unsupported | build probe 2026-12-12; 0044 section 2 |
| Token breaker | `proxyCheckTokenBudget` refuses tool calls when `telemetry.GetTotalTokens()` reaches `TokenSpendThresh`. Its input is the `token_spend` member parsed from result text. The owner ruled on 2026-12-10 that one ledger feeds the breaker and that it includes backplane spend | `internal/handler/proxy_pipeline_helpers.go:194-206`; `proxy_postprocess_helpers.go:33-43`; 0025-MADR row B6 and its owner amendment |
| Tool-metric signal | `__orchestrator_signal.success` feeds `Store.UpdateToolMetrics`, and the member is stripped from the forwarded text | `internal/handler/proxy_postprocess_helpers.go:45-61` |
| MagicTools runtime | go-sdk v1.6.1 and mcplib v1.4.1; `get_internal_logs` is `mcplib.RegisterDiagnosticTool` over `logging.GlobalLogBuffer` | `go.mod:19-20`; `internal/handler/diagnostic_handlers.go:22` |
| MagicTools log sinks | File, stderr, a Badger sink with a 4 h TTL, `GlobalLogBuffer`, the MCP log bridge, all wrapped by the ring handler. The Badger log store's reader, `Store.GetLogs`, has no production caller, so that sink is written and never read | `internal/logging/logging.go:97-122`; `internal/db/badger.go:2360,2371` (search of non-test Go files, 2026-12-12) |
| Proxy processes | Each harness runs a `proxy` process that bridges its stdio to the service over IPC; the service does not spawn it. 0025 PLAN Phase 8 adds relay samples in it | `cmd/mcp-server-magictools/proxy.go:297-330`; 0025-PLAN Phase 8 |
| Bulk text detour | `interceptTier1Native` parks results over 8 KB in `GlobalRingBuffer` | `internal/handler/proxy_handlers.go:584-587` |
| Other "CSSA" names | `cssa_offload` counts raw-response cache bytes; `cssa_hash` is a DAG node field | `internal/handler/proxy_service.go:578`; `internal/telemetry/dag_metrics.go:233` (*record pass 2:* both held; 0050-REPORT would delete `dag_metrics.go`, and the dashboard also labels it "CSSA Matrix Hash" at `dashboard_views_mid.go:80`; rows I1, I3) |
| go-mcp-lib observation slot | `Server.Observation` installs one observation layer around every operation; a second install is an error | go-mcp-lib `mcp/middleware.go:142-159` |
| ~~go-mcp-lib diagnostics~~ Fleet diagnostics (*record pass 2*) | `diagnostics.RegisterTool(server, buffer *Buffer, domain, options)` is public; `Redact` matches the PEM header line only | ~~go-mcp-lib `fleet/diagnostics/tool.go:84`; `redact.go:33`~~ this repository's `fleet/diagnostics/tool.go:87`; `fleet/diagnostics/redact.go:33` (*record pass 2:* moved by 0048; go-mcp-lib removed its copy in `23c8bca`, where the function sat at `:84`) |
| Peer credentials and samplers | ~~x/sys v0.50.0~~ x/sys, at both v0.41.0 and v0.50.0 (*record pass 2*), has `LOCAL_PEERPID` on Darwin and `GetProcessTimes` on Windows. It has no `task_info`, `host_statistics`, `GetProcessMemoryInfo` or `GetSystemTimes` | module cache search, with `GetProcessTimes` as the control (*record pass 2:* v0.50.0 is the root module's, `go.mod:30`; the fleet module resolves v0.41.0, `// indirect` through go-mcp-lib, `fleet/go.mod:16`. At v0.41.0, `windows/zsyscall_windows.go:2500,2604` define `GetNamedPipeClientProcessId` and `GetProcessTimes`, `unix/zerrors_darwin_arm64.go` defines `LOCAL_PEERPID`, and the four absent names are absent. The version CSSA requires is row Y2's) |
| Trace keys in `_meta` | MCP SEP-414 (status Final) documents unprefixed `traceparent`, `tracestate` and `baggage` in `_meta`, as an exception to the prefix convention. It says a namespaced `traceparent` "will break traces and log correlation" | <https://modelcontextprotocol.io/seps/414-request-meta>, read 2026-12-12 |
| Spawn environment | Every child gets `MCP_LOG_FILE` set to MagicTools' own log path, and `ORCHESTRATOR_LOG_LEVEL` from `GetMCPLogLevel`; `MCP_LLM_ADDR` and `MCP_LLM_TOKEN` only while the backplane is enabled | `internal/client/lifecycle.go:767-789` (read at `2f795ed`, 2026-12-13; *record pass 2:* held at `f7aa23c`) |
| Shared LLM token | One process-wide `llmToken` is minted at start, enforced by `llmAuthMiddleware`, published in the auth file as `llm_token` beside `llm_port`, and given to every child | `cmd/mcp-server-magictools/main.go:548,585,619-625`; `internal/ipc/ipc.go:13-19` (read at `2f795ed`; *record pass 2:* held at `f7aa23c`) |
| Registry level member | A config `mcpServers` entry has a `logLevel` member that no runtime code reads and that stays unread (0047 U14); the configuration has `logLevel` and `mcpLogLevel` | `internal/config/config.go:290-291,329` (read at `2f795ed`; *record pass 2:* held at `f7aa23c`) |
| ~~go-mcp-lib's~~ The fleet module's (*record pass 2*) version 1 signal | `orchestrator.Middleware` writes `{success, confidence, intent_context, category}` into result `_meta` under `io.github.maccavelli/orchestratorSignal`, with no `v` member, and never changes content | ~~go-mcp-lib `fleet/orchestrator/orchestrator.go:28,40-45,77-120` (read at `8df5892`, 2026-12-13)~~ this repository's `fleet/orchestrator/orchestrator.go:28` (`MetaKey`), `:38-43` (`Signal`), `:77-94` (`Inject`), `:104-126` (`Middleware`) (*record pass 2:* the same code, moved by 0048; go-mcp-lib's copy is gone, `23c8bca`) |
| Several instances | MagicTools has a primary and secondaries; 0044 section 14 has only the primary broker, and a secondary's children get no endpoint | 0044 grounding "Several instances" and section 14 |

#### Grounding added in record pass 2 (2026-12-15, at `f7aa23c`)

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| The fleet move | Done. 0048's MADR is `accepted` and its PLAN `implemented` (2026-12-15). The annotated tag `fleet/v0.2.0` peels to `f26781a` and is the only `fleet/*` tag here. `fleet/` holds `diagnostics`, `orchestrator`, `recall` and `stdio`: no `cssa/`, no `hfsc/`, ~~no `internal/`~~ *record pass 10, 2026-12-20, read at `83b75e4` (CS0 pass 1, row 62):* `fleet/internal/{ipc,frame,handshake}`, `boundary_test.go` and `doc.go` now exist (0044's PS); still no `cssa/`, and `fleet/hfsc/` is 0044 P1's uncommitted work, not a landed package. No decided row's outcome changes: PS is 0044's landed phase, which this record's grounding anticipated as work to land. go-mcp-lib removed its own `fleet/` in `23c8bca` and keeps its old tag `fleet/v0.1.0` | 0048 frontmatter; 0048-PLAN frontmatter; `git rev-parse 'fleet/v0.2.0^{commit}'`; `git tag --list 'fleet/*'` |
| `fleet/go.mod` | `module github.com/maccavelli/mcp-server-magictools/fleet`; `go 1.27.5`, no `toolchain`; ~~the only direct requirement is `github.com/maccavelli/go-mcp-lib v0.1.0`, with no `replace`; `golang.org/x/sys v0.41.0` and `go-sdk v1.8.0` are `// indirect`; `go-winio` is absent. The root module requires `go-winio v0.6.2` and `x/sys v0.50.0`, and does not require the fleet module~~ *Record pass 10, 2026-12-20, read at `83b75e4` (CS0 pass 1, rows 21 and 45):* there are three direct requirements, `go-winio v0.6.4`, `go-mcp-lib v0.1.0` and `x/sys v0.50.0` (0044's PS raised the first and last, as row Y2 decided), with no `replace`; `go-sdk v1.8.0` and `jsonschema-go v0.4.3` stay `// indirect`. The root module requires `go-winio v0.6.4` (~~`v0.6.2`~~) and `x/sys v0.50.0`, and does not require the fleet module. No decided row's outcome changes: Y2's rule (the fleet at the root's version, never above) holds on the new numbers | ~~`fleet/go.mod:1,3,5,7-18`; root `go.mod:6,30`~~ *record pass 10:* `fleet/go.mod:1,3,5-9,11-22` (go-mcp-lib at `:7`); root `go.mod:6,30` (line held, version changed) |
| The boundary check | `scripts/fleet_boundary_check.py` runs 12 cases in CI. `no-host-import` refuses any root-module import under `fleet/`; `no-direct-go-sdk` refuses a direct go-sdk import and any `//go:build` tag outside `magictoolstestseam`, `debuglive`, `launchdlive`, the GOOS and GOARCH names and `unix`; `requires-core-tag` and `no-replace` bind go-mcp-lib to a released tag with no `replace`; `root-not-requiring-fleet` (0048 B3) fails while the root names the fleet module, until the S4 record amends it. It has no allowlist of other requirements | `scripts/fleet_boundary_check.py:421-433` *record pass 10, 2026-12-20 (CS0 pass 1, row 47; moved, still 12 cases):* `:424-437` (~~`:421-433`~~); 0048 section 3, rows B1 to B5; 0044 grounding "The boundary check" |
| Fleet CI and consumer smoke | The fleet legs run `./...` in `fleet/` inside the existing jobs: vet, the cgo-free test, three-GOOS lint, `make race` (`Makefile:69`, with `-tags magictoolstestseam`), `go-native` on darwin/arm64 and windows/amd64, and the release `govulncheck`. `scripts/fleet_consumer_smoke.py` imports exactly `diagnostics`, `orchestrator`, `recall` and `stdio` (`PACKAGES`, `:40`) | 0048 G9, G18, G20; 0044 row F4 |
| The fleet CHANGELOG | One entry, `v0.2.0`. 0048 AF7: the next `fleet/v*` tag is cut by the record that next changes the module, 0044 or this one, and its entry may mention AF5's and AF6's comment fixes | `fleet/CHANGELOG.md:6`; 0048 AF7; 0044 row F6 |
| go-mcp-lib core at `v0.1.0` | `Server.Observation` exists at the tag, with the "observation already installed" error (`mcp/middleware.go:144,154` at `v0.1.0`); 0044's grounding finds `CallToolWithParams` and `RequestMetaObject.Additional` there too. go-mcp-lib has no tag after `v0.1.0` | `git -C <go-mcp-lib> grep … v0.1.0 -- mcp/middleware.go`; 0044 grounding "go-mcp-lib core API at `v0.1.0`" |
| FA17's home | go-mcp-lib 0016's move table hands FA17 to this repository: "unchanged and moved … now magictools", citing 0048 | go-mcp-lib `docs/decisions/0016-MADR-…:591` |
| HFSC record | 0044 is `proposed` after its record pass 2 (2026-12-15), with no PLAN. Its phase PS, which builds `fleet/internal/{ipc,frame,handshake}`, has not started. Its rows F5 (root consumption) and F7 (go-mcp-lib release order) are ~~open~~ (*record pass 3:* ruled 2026-12-15 in 0044's record pass 3); F6 cuts `fleet/v0.3.0` after its P5; U1 hands `HFSC_LLM_TRACE` and `hfsc_trace` to this record | 0044 section 15 and rows F1 to F8, U1 |
| S4 and duckduckgo | No record decides S4, MagicTools' runtime migration. ~~duckduckgo still requires `github.com/maccavelli/go-mcp-lib/fleet v0.1.0` (the old path) and declares `go 1.27.0` with `toolchain go1.27.4`; the owner has held its work (2026-12-15)~~ *Record pass 10, 2026-12-20, read at `83b75e4` and duckduckgo `709b1a6` (CS0 pass 1, row 63):* duckduckgo requires the magictools fleet module at `v0.2.0` and declares `go 1.27.5` (its `go.mod:3`); no record decides S4 still. No decided row's outcome changes: row Y8 anticipated the move and S4 stays undecided | `docs/decisions/` listing; 0044 grounding and row F8 |
| 0025's PLAN | ~~`proposed`~~ `accepted` (*record pass 6, 2026-12-17*), with an empty execution record. Phase 6 deletes the dispatcher; Phases 7 and 8 wire the E1–E8 counters, boot spans, relay samples and the reconciler; Phase 9 keeps "the in-memory LLM trace ring"; Phase 12's test makes downstream `token_spend` and backplane spend move one ledger; Phase 13 fixes the ring prefix, the Logging tab, the gauge overflow and the UDP trim; Phases 1 and 11 name `execute_pipeline.go` and `pipeline_swarm_helpers.go` | `0025-PLAN-…:2,241,260,282,301-303,366-379,385-399,456-458` *Record pass 10, 2026-12-20 (CS0 pass 1, rows 52 to 58; moved, not wrong):* `:2` held; the rest are re-pointed to Phase 6 `:252` (~~`:241`~~), Phase 7 `:271` (~~`:260`~~), Phase 8 `:293` (~~`:282`~~), Phase 9 `:312-314` (~~`:301-303`~~), Phase 12 `:377-397` (~~`:366-379`~~), Phase 13 `:398-419` (~~`:385-399`~~) and the "Execution record" `:471-474` (~~`:456-458`~~) |
| The outcome-signal parse | `stripOrchestratorSignals` JSON-decodes every text block, and re-encodes a block only when it carried `__orchestrator_signal` | `internal/handler/proxy_postprocess_helpers.go:28-32,45-61` |
| 0050-REPORT | `status: complete`, a report that decides nothing. It would delete `internal/telemetry/dag_metrics.go` (the `cssa_hash` source) and `generate_audit_report` (its "CSSA Formal Audit" strings), drop `dag_status` from the snapshot (`snapshot_helpers.go:84`), keep or delete dashboard tab 3 (`dashboard_views_mid.go`, which renders `cssa_sync` at `:36` and `cssa_hash` at `:80`), and edit `main.go`, `handlers.go` and `inventory.go` above the lines this record cites. It does not touch the token breaker, the outcome-signal parse, the ring, UDP, the logging pipeline, `get_internal_logs`, the LLM pool or the spans | 0050-REPORT sections 2, 4.1, 6, 8 |

*Unverified in record pass 2*, each kept as the first pass wrote it:

* "No producer found in sibling sources" for `HFSC_LLM_TRACE` (grounding
  "LLM trace"; 0038 F4). Verified by a read-only search of the sibling
  repositories' sources for the prefix, run in this record's PLAN phase CS0
  beside 0044 P0's mcplib emitter census (row Y9).
* The sibling telemetry row (Recall, Socratic Thinker and MagicDev UDP
  payloads, Socratic's summation bug; 0038's inventory) and section 14's
  "Recall, Socratic Thinker and MagicDev run go-sdk with mcplib". Verified by
  reading those repositories; after row Q29 neither decides anything here.
* MCP SEP-414 (`traceparent` and `tracestate` in `_meta`) and MCP 2026-07-28
  with SEP-2577 (Logging deprecated). Verified by re-reading the published
  pages; rows T1 and L13 rest on them.
* Appendix A.9's vectors C1–C3 and 0044's V1 and V2. Verified by re-running
  the derivation; `TestCSSAHandshakeVectors` does so in phase CS2.

The duckduckgo half of the sibling telemetry row held: no UDP or telemetry
transport was found, and it imports only `fleet/diagnostics`, `orchestrator`
and `stdio` from the old path (~~`cmd/mcp-server-duckduckgo/serve.go:13-15`~~). *Record pass 10, 2026-12-20, read at duckduckgo `709b1a6` (CS0 pass 1, row 61):* those three imports are now at `cmd/mcp-server-duckduckgo/serve.go:14-16` and name the magictools fleet path, not the old one; the finding (no UDP or telemetry transport) is unchanged, and no decided row's outcome changes.

#### Grounding added in record pass 9 (2026-12-19, working tree on `a5da3f2`)

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| `jsonschema-go` in the graph | `github.com/google/jsonschema-go v0.4.3` is `// indirect` in `fleet/go.mod` (through go-mcp-lib `v0.1.0`) and in the root `go.mod`; go-mcp-lib's own `go.mod` requires it directly at `v0.4.3`. 0044 row F2's set already names it (0044's P2, for HFSC's generator) | `fleet/go.mod:12`; `go.mod:82`; go-mcp-lib `go.mod:6`; this record's PLAN, "Schema generator dependency, ruled" |
| What `jsonschema-go` v0.4.3 validates | `$schema` empty, draft-07 or 2020-12, any other refused; `const`, `enum`, `allOf`, `oneOf`, `not`, boolean subschemas (`false` stored as `{"not": {}}`); `pattern` compiled by Go `regexp` (RE2, linear time) and matched unanchored; `required`, `additionalProperties`, `minItems`, `maxItems`, `uniqueItems`; `format` never asserted; unknown keywords kept in `Schema.Extra`; remote `$ref` needs a loader | `jsonschema/validate.go:22-31,149-153,187-204,256-294,394-405,490-520,564`; `jsonschema/resolve.go:126-152,344-358`; `jsonschema/schema.go:131-132,146-147,380-390` |
| The root module's validator | The root requires `santhosh-tekuri/jsonschema/v5 v5.3.1` directly for sub-server tool arguments and `outputSchema`; this record does not touch it | `go.mod:23` |
| 2020-12 `format` and `pattern` | `format` is an annotation, its assertion "MUST be disabled by default" (validation sections 7.1, 7.2.1, 7.2.2); `pattern` is ECMA-262 and never taken as anchored (core section 6.4); Understanding JSON Schema recommends a token subset for portability | json-schema.org 2020-12; "Understanding JSON Schema", regular expressions |

### Requirements

0038's thirteen requirements are carried, in 0038's order. 0038 numbers
them R1–R13; this record does not use those IDs, so an `R` ID here is a
state-table row or a review finding (State table preamble):

* the same schema and engine for local and upstream use;
* JSON-native JSON-RPC 2.0 with bounded frames;
* distinct signal kinds;
* stable descriptors;
* authenticated source and boot identity;
* one writer per ring;
* bounded pressure;
* side-effect-free reads;
* declarative dashboards;
* redaction before fan-out;
* an independent core;
* an explicit loss contract;
* no artifact bytes in telemetry.

## Decision Drivers

* **Owner direction.** CSSA owns telemetry and logs, using JSON-RPC 2.0 and
  JSON, in public `/fleet`, adopted by MagicTools, then DuckDuckGo, then the
  other servers, and kept separate from HFSC.
* **Telemetry never changes business behaviour.** Losing it must not alter
  tool results, quotas, or approvals.
* **Truthful numbers.** Units, types, temporality, and presence are declared.
  Missing is never zero, and cumulative samples are never summed.
* **Bounded.** Frames, queues, series, entities, rings, readers, and work per
  request are all bounded, and loss is visible.
* **Shared primitives.** It uses the same IPC, framing, root layout, and
  handshake as HFSC. The fleet does not grow two of each.
* **Idiomatic Go.** A conformant `slog.Handler`, `context`, `io`, `iter`,
  errors as values, no `init` side effects, and stdlib first.
* **Standards alignment.** OpenTelemetry data-model semantics (resource,
  scope, severity, temporality, exemplars), Prometheus naming discipline,
  W3C Trace Context, JSON-RPC 2.0, and JSON Schema 2020-12. It does **not**
  claim OTLP wire compatibility.

## Considered Options

* A — A small OpenTelemetry-aligned CSSA profile in `fleet/cssa`: one engine
  per server, a MagicTools collector built on the same engine, JSON-RPC over
  the shared fleet IPC, per-source rings, and declarative dashboards
* B — The full OpenTelemetry SDK with OTLP and a Collector in every server
* C — Standardize the existing per-server UDP snapshot maps
* D — Prometheus scraping, plus a separate log transport

## Decision Outcome

Chosen option: "A — OpenTelemetry-aligned CSSA profile in `fleet/cssa`",
because it is the only option that:

* meets the owner's JSON-RPC requirement with one engine for local and
  upstream use;
* keeps the dependency closure small enough for every server;
* covers dashboard state and manifests, which neither OTLP nor Prometheus
  defines.

It still borrows OpenTelemetry's semantics, so exporters to OTLP or
Prometheus remain possible later. B adds a large dependency and operations
footprint and still needs a dashboard contract. C keeps the semantic defects
that 0038 documents. D splits observability into two primary planes.

The specification follows. Its section numbers are cited by the state table
and the PLAN. Appendix A is normative.

### 1. Scope and threat model

**In scope.**

* The engine; the signal model and descriptors; the slog handler and
  redaction; runtime and domain collectors.
* The wire protocol and authentication; the producer exporter and the
  gateway collector.
* Rings, latest state, and metric windows; the read API.
* Declarative dashboards; trace propagation; the pressure and loss policy.
* MagicTools self-adoption and ingress; the DuckDuckGo pilot; the adoption
  contract for Recall, Socratic Thinker, and MagicDev; legacy retirement.

**Out of scope.**

* Remote or networked telemetry; browser dashboards.
* An OTLP or Prometheus exporter: a later record, which the descriptors allow.
* Durable exactly-once delivery.
* Artifact bytes, which belong to HFSC: CSSA only reports transfer
  statistics.
* A dashboard plugin or scripting language.

**Threat model.** It is the same as HFSC's (0044 section 1):

* Every producer, collector, and dashboard on a host runs as the same user,
  and same-user processes are trusted.
* Authentication binds a connection to a **spawn identity**, so one server
  cannot speak as another by accident or confusion.
* It does not defend against a hostile process of that user.
* Log and telemetry content is untrusted input to whatever renders it. It is
  sanitized before any sink and escaped at presentation (11).

### 2. Module, packages, and dependency rules

CSSA lives in the nested module
`github.com/maccavelli/mcp-server-magictools/fleet`:

```text
fleet/
  cssa/                 Engine, Record, Descriptor, Catalog, Source, Options, Sink, errors; imports only redact and its internal stores
    wire/               JSON-RPC DTOs, method catalog, error codes, embedded JSON Schemas
    logs/               slog.Handler (normalize → redact → bound → identity → engine)
    redact/             the fleet redaction policy (one implementation for every sink and for ingress)
    metric/             Meter and instruments, synchronous and observable; descriptor templates
    query/              read API: Reader, snapshots, cursor pages, derived series
    collect/            gateway collector: ingress auth, source binding, re-redaction, dedup, per-source stores
    dashboard/          manifest DTOs and validation (no rendering)
    runtimemetrics/     shared Go runtime and process sampler
    hfsccssa/           adapter from hfsc.Options.Observer events to CSSA (imports hfsc; nothing else does)
    cssamcp/            go-mcp-lib adapter: observation middleware, trace propagation, get_internal_logs
    cssatest/           test kit: fake collector, fault peers, record and replay harness, fake clock
    internal/ring/      bounded per-source record ring: cursors, gaps, error partition
    internal/window/    metric windows: reset-aware differences, histogram merges, retention
    internal/state/     latest-state store: entities, revisions, expiry, tombstones
    internal/export/    producer exporter: outbox, coalescing, acknowledgements, reconnect   (record pass 24: moved to export/)
    export/             record pass 24: the producer exporter, public; imports cssa and wire; cssa never imports it
  internal/ipc/         shared with HFSC (0044): Unix sockets (Linux, macOS), go-winio pipes (Windows), peer checks
  internal/frame/       shared 4-byte length-prefixed JSON frame codec, ceiling set per listener (Q11)
  internal/handshake/   shared A.6 mutual-HMAC handshake; labels, transcript, usable and session rules per protocol
```

*Record pass 20, 2026-12-22 (rows C7, X8; owner ruling "Opt-in host CPU sub-package (Recommended)").*
`runtimemetrics/hostcpu/` is added under `runtimemetrics/`: the host CPU sampler, which a host registers explicitly
beside `runtimemetrics.Register`, and the only CSSA package that imports gopsutil.

*Record pass 2, 2026-12-15 (row Y1).* The module is in this repository's
`fleet/` directory, as moved by 0048 (row M1 there) and published as
`fleet/v0.2.0`. `fleet/cssa/...` is new packages beside the four moved ones
(`diagnostics`, `orchestrator`, `recall`, `stdio`) and beside 0044's
`fleet/hfsc/...`; it changes a moved package only where a row names it
(`fleet/orchestrator`, Appendix A.10; `fleet/diagnostics.RegisterTool`'s
deprecation, row O5). The three `fleet/internal/` packages are 0044's (row F1
there), built in its phase PS, which has not started. Only MagicTools' own
wiring, section 14's steps 2 and 3, sits outside `fleet/`, in the root module.
No fleet package imports a root-module package; 0048's `no-host-import` case
already fails CI on one.

**No import cycle** (review R1; row X5). `cssa` holds the types, the
`Engine`, and small interfaces. Sub-packages that need those types import
`cssa` and take an `*cssa.Engine` in their constructors (`metric.NewMeter`,
`logs.NewHandler`, `query.NewReader`, `collect.New`). This is the same
pattern as 0044's `hfsc.Validator` and `Deriver`. `cssa` itself imports only
packages that never import `cssa`:

* `redact`, which works on strings and bytes;
* the stores ~~and the exporter~~ in `cssa/internal/...`, which hold no `cssa`
  type: the ring holds encoded records with their header fields, windows hold
  numeric points by series key, ~~and~~ state holds encoded payloads by entity~~,
  and the exporter sends encoded batches~~;
  *record pass 24, 2026-12-22 (owner ruling, verbatim: "Public cssa/export package (Recommended)"; row X5):* the
  exporter is not among them. It needs `cssa/wire` (`CSSAProtocol()`, row A28; the schema hash; A.4's DTOs), and
  `wire` imports `cssa`, so `cssa` importing it is a cycle (`import cycle not allowed`, the PLAN's CS2 part (a) pass
  2 probe). It is the public package `fleet/cssa/export`, which imports `cssa` and `wire` and which `cssa` never
  imports. A host's `main` builds it from `cssa.ExporterOptionsFromEnv`'s options and an engine; it attaches itself
  to that engine through `(*Engine).AttachExporter`, gated by `core.Key` as `AddCollector` is, so the engine starts it
  at `Run`, drains it at section 12's step 3 and reports it in `Health.Upstream`;
* *record pass 9:* `cssa/internal/schema`, new beside the stores, which
  parses and checks catalog schema documents and validates payloads as
  bytes and decoded JSON values, holds no `cssa` type, and is the only
  importer of jsonschema-go.

Manifests reach `dashboard` validation through a `cssa.ManifestValidator`
interface that `dashboard` implements. The X5 gate fails if any package that
`cssa` imports, directly or not, imports `cssa`.

**Public surface** (review R38). Stores ~~and the exporter~~ are internal until
an external consumer needs them, so they are not semver commitments.
`collect` stays public, because MagicTools' root module constructs the
collector and Go's `internal` rule would refuse that import. *Record pass 24, 2026-12-22 (the same ruling):* `export`
is public for the same reason, a host's `main` constructs it; its exported names are a semver commitment from CSSA's
tag (A.7).
*(Record pass 2: the root module does not require the fleet module yet, and
0048's `root-not-requiring-fleet` case fails CI if it does; the requirement,
and its mechanism, are row Y5's.)*

**Go floor.** The module's `go` directive is ~~`1.27`~~ `1.27.5`, as
moved (*record pass 2:* `fleet/go.mod:3`, no `toolchain` line; 0048's
boundary case `fleet-go-line` holds it equal to the root module's `go` line in
CI). Parsing uses
`encoding/json/v2` with its defaults, as in 0044, and a `GOEXPERIMENT=nojsonv2`
build is unsupported (grounding "JSON v2").

Rules (gate test X3):

*Note, 2026-12-30 (0064 row OC40, owner ruling, verbatim: "Public fleet/otlp package (Recommended)"):* `fleet/cssa/export` and `fleet/cssa/collect` may
import ~~`fleet/otlp`, the public standard-library OTLP codec outside `fleet/cssa`~~ *(superseded by the note below)*
([0064-MADR-encode-otlp-channels-with-a-stdlib-codec.md](0064-MADR-encode-otlp-channels-with-a-stdlib-codec.md), OC34).
No other `fleet/cssa` package may. Row X3's gate is amended for these two packages when 0064's codec is built; until
then it stands unchanged.

*Note, 2026-12-31 (0064 record pass 5, owner ruling, verbatim: "Option a"; it supersedes the note above):* the OTLP
codec is go-schemagen's nested standard-library-only module `otlp`, which the fleet module requires, not `fleet/otlp`
(0064 OC34, OC35). `fleet/cssa/export` and `fleet/cssa/collect` may import that module, a dependency this section names
from the day the dependency MADR naming it, owed in this repository, is accepted. No other `fleet/cssa` package may.
Row X3's gate is amended for these two packages by that MADR; until it is accepted, the gate stands unchanged and
refuses the import.

* **Runtime isolation.** Only `cssamcp` imports go-mcp-lib, and only
  `hfsccssa` imports `fleet/hfsc` (review R37). No package in
  `fleet/cssa/...` imports go-sdk, mcplib, Badger, Bleve, Bubble Tea, a
  provider SDK, or `github.com/maccavelli/mcp-server-magictools/internal/...`.
  *Record pass 2 (rows Y1, Y3):* X3 is scoped to `fleet/cssa/...`; the
  other fleet packages already import go-mcp-lib (~~`fleet/go.mod:5`~~ *record pass 10, 2026-12-20:* `fleet/go.mod:7` at `83b75e4`, which also has `go-winio` and `x/sys` as direct requirements; no decided row's outcome changes). Two of
  these refusals already fail CI for the whole fleet module, from 0048's
  boundary check: a root-module import (`no-host-import`) and a direct go-sdk
  import (`no-direct-go-sdk`), build-tagged files included. X3 keeps the
  rest: go-mcp-lib outside `cssamcp`, `fleet/hfsc` outside `hfsccssa`,
  mcplib, Badger, Bleve, Bubble Tea, a provider SDK, and an unnamed
  dependency. No CSSA file adds a `//go:build` tag outside the set
  `no-direct-go-sdk` allows (0044 row F3). *Record pass 9 (owner ruling
  Q31):* `github.com/google/jsonschema-go` is imported by
  `fleet/cssa/internal/schema` and its tests, and by no other
  `fleet/cssa/...` package or test file.
* **Shared primitives.** `fleet/internal/ipc`, `fleet/internal/frame`, and
  `fleet/internal/handshake` are shared with HFSC, and each is reviewed once.
  HFSC's PLAN builds all three in phase PS, its first build phase after the
  fleet move (0044 section 15), with HFSC's parameters and the A.6 vectors; this record builds
  none of them. The frame ceiling and pre-auth admission are per-listener
  settings, and HFSC's and CSSA's values differ (CSSA's are in section 9,
  "Sizes"). The handshake package is parameterised by more than the protocol
  label: CSSA supplies its own labels, transcript members, `usable` predicate
  and session rules (Appendix A.9). Row S9 pins that CSSA's parameters leave
  HFSC's unchanged. *(Record pass 2: the move PS waited for is done; PS
   itself is not started, and ~~0044, still `proposed`, has no PLAN~~ 0044 is
   `accepted` and its PLAN is `accepted`, with P0 done and PS not started
   (*record pass 6, 2026-12-17*). 0049, `in
   progress`, changes the root's `internal/ipc/ipc_windows.go`, not the fleet
   package PS builds. Its execution record is still "Not started.")*
* **Direct dependencies:**
  * the standard library;
  * `golang.org/x/sys`, for peer credentials, via `internal/ipc`;
  * `github.com/Microsoft/go-winio`, for Windows named pipes, via
    `internal/ipc` only (0044);
  * `github.com/maccavelli/go-mcp-lib`, in `cssamcp` only;
  * the dependencies `fleet/hfsc` already declares in 0044, reached in
    `hfsccssa` only;
  * *record pass 9 (owner ruling Q31):* `github.com/google/jsonschema-go`,
    in `cssa/internal/schema` only (below);
  * *record pass 20, 2026-12-22 (owner ruling "Use gopsutil in fleet
    (Recommended)"; rows Y2, X3):* `github.com/shirou/gopsutil/v4`, in
    `cssa/runtimemetrics/hostcpu` and its tests only, at the root module's
    version.

  *Record pass 2, 2026-12-15 (row Y2).* These are requirements of the
  nested module's own `fleet/go.mod`, which today requires go-mcp-lib alone
  and lists `x/sys v0.41.0` only as `// indirect`. CSSA adds no direct
  requirement beyond the set 0044 row F2 names: `x/sys` and `go-winio` become
  direct in 0044's phase PS, through `internal/ipc`, at the root module's
  version (`v0.50.0` and `v0.6.2` at `f7aa23c`), never above it; a CSSA
  package that imports `x/sys` itself (`runtimemetrics`, for
  `GetProcessTimes` on Windows, unless it uses `syscall`'s) uses that same
  requirement. go-mcp-lib stays required once, at a released tag (0048's
  `requires-core-tag` and `no-replace`); `cssamcp` needs nothing newer than
  `v0.1.0` (row Y7), so the core version is the one 0044's row F7 sets
  (*record pass 3:* ruled, core `v0.2.0`, which `fleet/go.mod` moves to as
  0044's P5 starts; until then `v0.1.0`).
  This record names these for the repository's "Dependencies" rule, as 0044
  does for its own.

  Schema generation is test-only, as in 0044. ~~Peer-declared event and state
  schemas are validated by fleet code against a restricted schema profile
  (section 3), so no runtime JSON Schema validator is a dependency (review
  R9).~~ *Record pass 9, 2026-12-19 (owner rulings Q30, Q31):* peer-declared
  event and state schemas are JSON Schema 2020-12 documents in the catalog
  dialect of section 3. Fleet code checks the dialect and its union rules
  (rows S13, S23), and `github.com/google/jsonschema-go`, at `v0.4.3` today
  (the version the fleet module's graph selects, never raised by CSSA
  alone), validates payloads against them at `Emit` and at ingress. It is
  CSSA's one runtime dependency beyond the list above, imported only by
  `fleet/cssa/internal/schema`, so no exported fleet API names a
  jsonschema-go type and swapping the validator touches one package (row
  X3). It is already in 0044 row F2's set, so row Y2's "no direct
  requirement beyond F2's set" holds: whichever of 0044's P2 and this
  PLAN's CS1 lands first moves it from `// indirect` to direct. It replaces
  the standard-library validator and the santhosh-tekuri oracle test that
  0047's design study proposed; it does not replace S8's standard-library
  generator of the wire DTOs' schemas (PR7), nor the root module's own
  santhosh-tekuri validator. Anything else needs an amendment.

  *Record pass 5, 2026-12-15 (annotation only; owner ruling on the PLAN's
  PR7, "Stdlib generator"):* row S8's schema generator, in `cssa/wire`'s
  tests, uses the standard library only (reflection over the DTOs) and
  does not import `jsonschema-go`. "As in 0044" means test-only, not 0044's
  generator module, and the list above is unchanged.
* **No side effects at import.** No `init` work, no global logger
  replacement, no listener or goroutine started without an explicit call.
  Environment reads are confined to the host helpers of section 7 and A.7,
  `cssa.CredentialFromEnv` and `cssa.ExporterOptionsFromEnv`, which a host's
  `main` calls explicitly (full review F19). *Record pass 20, 2026-12-22
  (row X1):* `runtimemetrics/hostcpu` is the one exception: importing it
  links gopsutil's `cpu` package, whose `init` reads the host's CPU times
  twice at program start (`Times(false)` and `Times(true)`; and on Linux the
  `HOST_PROC` variable), and on macOS also links purego's stand-in cgo
  runtime, as row X1 states. A host that does not import `hostcpu` links none
  of it (row X8).

### 3. Signal model

The model is an OpenTelemetry-aligned profile. Every record has:

| Member | Meaning |
| :--- | :--- |
| `source` | `{serviceName, serviceVersion, instanceId}`. `instanceId` is 128 random bits per process boot. The collector binds the **managed server** separately (9) and never trusts the claim alone |
| `scope` | `{name, version}`: the instrumentation component. `version` is at most 64 bytes, like `serviceVersion` (full review F13) |
| `seq` | Per instance **and channel**, assigned before local fan-out: log records take the log channel's sequence, every other kind the default channel's (section 6). Strictly increasing within its channel, with gaps reported. A JSON integer `0…9007199254740991`. It identifies a record for dedup and producer gaps; it is **not** a ring position, because a ring outlives instances (section 9; full review F1) |
| `time` | RFC 3339 UTC with nanoseconds: the event time, or a sample's end time. Required, except on a log record whose slog `Record.Time` is zero, where it is absent (full review F15) |
| `kind` | `log`, `event`, `metric`, `span`, or `state`: a closed enum, with exactly one matching body |
| `traceId`, `spanId`, `parentSpanId` | Optional W3C Trace Context identities: 32 or 16 lowercase hex, not all zeros. `spanId` requires `traceId` |
| `sessionId`, `operationId` | Optional bounded opaque correlation. Never authentication, never metric dimensions |
| `attributes` | Bounded typed scalars: string, bool, integer, double (Appendix A.1). A log record's attributes may also hold slog groups as nested objects (section 5). An event record carries none (owner ruling, 2026-12-12; row S18) |

**Numeric policy.** Integers are plain JSON integers bounded by I-JSON
(RFC 7493), as in HFSC. This amends 0038's decimal strings and its
`{"int": …}` / `{"double": …}` union, by owner ruling **Q11** (2026-12-12).

* Integers are bounded to `0…9007199254740991`, or `±` that bound for signed
  descriptors. A cumulative counter that would exceed the bound **resets**
  with a new `startTime` (OpenTelemetry reset semantics).
  The increment between the last exported value and the bound is lost, and
  the reset is counted (review R32).
* A reset whose start is unknown is exported with `startTime` equal to
  `time`, as OpenTelemetry does, and the window treats it as a new baseline.
* Doubles are finite JSON numbers.
* The descriptor declares the value type, and a value of the wrong type is
  rejected. Nothing is guessed from a string.
* A monotonic sum whose value decreases with an unchanged `startTime` is
  rejected (0038: "a counter decrease without a declared reset is invalid";
  row S10).
* Zero and false are values. **Absence is distinct**: an unavailable sample
  carries `status: "unavailable"` and a bounded reason, never `-1`, `"-"`, or
  a zero. Durations are in seconds. The one exception is `retryAfterMs` in
  error data, inherited from HFSC's error shape (review R48).

**Field names** are lowerCamelCase in every CSSA protocol object, matching
OTLP/JSON, MCP and HFSC. This amends 0038's snake_case, by owner ruling
**Q11**.

**Kinds.**

* **Log.** `severityNumber` (OpenTelemetry 1–24), `severityText` (the source
  spelling), `body` (a string, bounded so the encoded record fits its cap),
  `attributes`, and an optional bounded `error` `{type, message}`. The slog
  mapping is `severityNumber = clamp(level + 9, 1, 24)`. That gives TRACE→1,
  DEBUG→5, INFO→9, WARN→13, ERROR→17, FATAL→21, as 0038 G6 lists, and keeps a
  custom level's offset: `slog.LevelInfo+2` maps to 11. This replaces G6's
  "nearest range floor" for custom levels, by owner ruling **Q9**.
  * slog has no TRACE or FATAL level, so `logs` defines
    `LevelTrace = slog.Level(-8)` and `LevelFatal = slog.Level(12)`.
* **Event.** A stable `name` from the catalog, matching the descriptor-ID
  pattern of Appendix A.1 (full review F13), plus a payload validated
  against that event's declared schema, and **no free attributes** (owner
  ruling, 2026-12-12; row S18). Anything an event needs is a field of its
  payload. The v1 fleet events are in Appendix A.8.
* **Metric.** `descriptorId`, `attributes` (a dimension allowlist from the
  descriptor), `startTime` for sums and histograms, and a value:
  * a gauge: `{value, status?}`;
  * a sum: `{value}`, cumulative;
  * a histogram: `{count, sum?, bounds, bucketCounts, min?, max?, exemplars?}`.

  `bucketCounts` holds counts per interval (not cumulative `le` counts), its
  length is the number of bounds plus one, and it sums to `count`.
* **Span.** A **completed** span: `name`, `spanKind` (`internal`, `server`,
  `client`), `start`, `end`, `durationSeconds` (monotonic), `status`
  (`unset`, `ok`, or `error`), an optional `statusMessage` valid only with
  `error`, the trace and parent identities, `traceFlags`, and attributes. The
  record's `time` equals `end`, and `end − start` agrees with
  `durationSeconds` to within 1 ms (review R33). An in-progress operation is a
  `state` record.
* **State.** `entity` (a bounded key), `schemaId`, a declared typed
  `payload`, `revision` (an integer, increasing per entity), and `expiresAt`.
  A tombstone is `payload: null` with `tombstone: true`. The v1 fleet state
  schemas are in Appendix A.8. The update rules (full review F14; row S21):
  * Updates of one entity faster than 1 per second are coalesced by the
    producer before sending, as the pressure policy replaces a queued older
    revision (section 8). The collector rejects a revision whose `time` is
    within 1 s of the stored revision's `time` with 3005; it compares record
    times, not receive times, so a replayed outbox is not refused.
  * A payload over 4 KiB encoded is refused by `Emit` with `ErrTooLarge` and
    by the collector with 3008.
  * A `revision` not greater than the stored one is 3005.
  * An `expiresAt` already past is stored as expired: readers see the
    entity's last state with its expiry, as for any expired entity.

**Restricted schema profile** (review R9; 0038 "State and domain
extensions"). *Record pass 9, 2026-12-19: superseded by the catalog schema
dialect below (owner ruling Q30), except the last bullet, on state-entity
updates, which stands. The text is kept as written.* Event and state schemas declared in a catalog are not general
JSON Schema. They are a closed DTO that fleet code validates:

* a closed object of at most 32 fields, with no nested objects: every field
  is a scalar or an array of scalars (full review F13; the first draft's
  "depth at most 2" named a depth no field type could reach);
* field types, the closed `FieldType` enumeration: `string` (with
  `maxLength` ≤ 1,024), `bool`, `int`, `double`, `enum` (at most 64
  values, each ≤ 64 bytes), `timestamp`, and `array` of one of those scalars,
  of at most 64 items;
* required and optional fields, and numeric bounds;
* no `$ref`, no remote fetch, ~~no `pattern`,~~ no `format` beyond `timestamp`,
  and no `additionalProperties`;
* *record pass 8, 2026-12-18 (owner ruling on 0047's R6; pending
  re-approval; row S13):* a `string` field may carry a `pattern`: Go
  `regexp` (RE2) syntax, so matching is linear in the input and needs no new
  dependency; at most 256 bytes; compiled at `catalog.put`; matched against
  the whole value, as if wrapped in `^(?:` and `)$`. A `pattern` that does
  not compile, is over 256 bytes, or sits on a field that is not a `string`
  is rejected at `catalog.put` with the path. A payload string that does not
  match is rejected: `Emit` returns `ErrInvalid`, and the collector rejects
  the record as `invalid_record`, not retryable, as row S20 does. How a
  `pattern` meets redaction (row S19) is open, row S22;
* a state entity's updates are limited to 1 per second, and its payload to
  4 KiB encoded, with the outcomes listed under **State** above (row S21).

**Catalog schema dialect** (record pass 9, 2026-12-19; owner rulings Q30,
Q31; rows S13, S22, S23, S24). An event or state schema in a catalog is a
JSON Schema 2020-12 document in a restricted subset: every document fleet
accepts means the same thing to any 2020-12 validator. Fleet checks the
subset at `catalog.put` (`ParseSchema`, A.7) and validates payloads with
jsonschema-go. The subset is closed: a keyword not listed here is refused,
including one jsonschema-go would keep in `Schema.Extra`.

* **Root.** `$schema`, required, exactly
  `https://json-schema.org/draft/2020-12/schema` (a custom dialect URI
  would make MCP clients and generic validators refuse it); `$id`,
  required, an absolute URI ≤ 256 bytes; `title?` and `description?`, each
  ≤ 1,024 bytes; `type: "object"`, required; `properties`, required, at
  most 32 members; `required?`; `additionalProperties: false`, required;
  `allOf?`, at most 4 facets. Every member is declared once, here, with its
  type, so `additionalProperties` closes the object and
  `unevaluatedProperties` is never needed.
* **Member schemas**, one per property, with these keywords only:
  * `type`, one of `string`, `integer`, `number`, `boolean`, `array`;
  * `enum` on a string, 1 to 64 distinct values, each ≤ 64 bytes;
  * `maxLength`, required on a string, ≤ 1,024; `minLength?`, only `1`
    (redaction never empties a non-empty string, row S19); *(record pass 9,
    delta check, 2026-12-19: required on a string without `enum`; an `enum`
    bounds its own length, each value ≤ 64 bytes, as the old `enum` field
    type and A.8's mapping, "`enum` a string with `enum`", already have it.
    As first written, the rule refused every `enum` member of A.8's
    documents and of 0047's A.4)*
  * `pattern?` on a string without `enum`, under the portability rule
    below;
  * `format?`, only `date-time`, and only beside A.1's timestamp pattern
    `^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}([.][0-9]{1,9})?Z$`
    with `maxLength` 30: 2020-12 makes `format` an annotation, so the
    pattern is what asserts the value;
  * `minimum` and `maximum` on `integer` and `number`, within the I-JSON
    bound (A.1);
  * `items` on an array, a member schema of a scalar type, with `maxItems`
    ≤ 64 required, and `minItems?` and `uniqueItems?`;
  * `title?` and `description?`, each ≤ 1,024 bytes.

  The old field types map one to one: `string`, `bool` (`boolean`), `int`
  (`integer`), `double` (`number`), `enum` (a string with `enum`),
  `timestamp` (a string with `format`, the pattern and `maxLength` 30) and
  `array`.
* **`pattern` portability.** At most 256 bytes of printable ASCII. It
  starts with `^` and ends with `$` and has no top-level alternation, so it
  is anchored under 2020-12's unanchored matching. Its tokens are those
  both Go's RE2 and ECMA-262 read the same way, a subset of Understanding
  JSON Schema's recommended list: literals; bracket classes with ASCII
  ranges, ~~negated or not~~ *(2026-12-22, record pass 18, row S29; owner
  ruling "Record refuses them (Recommended)": not negated; a negated class
  `[^…]` is refused at `<member>/pattern` with 3005, because Go stores it as
  its complement up to U+10FFFF, outside ASCII, and RE2 and non-`u` ECMA-262
  can disagree on non-ASCII text)*; groups `(…)` and `(?:…)`; alternation inside a
  group; greedy `?`, `*`, `+`, `{m}`, `{m,}` and `{m,n}` with n ≤ 1,000; and
  a backslash only before a syntax character. Refused: `.` (line terminators
  differ), lookahead (RE2 has none), lazy quantifiers, `\d`, `\w`, `\s`,
  `\b`, flags, named groups, and POSIX or Unicode classes. Checked on the
  `regexp/syntax` parse tree and on the source text. This replaces record
  pass 8's "matched against the whole value, as if wrapped in `^(?:` and
  `)$`", which gave a document a meaning no standard validator shares.
  *(2026-12-21, record pass 17, row S28; owner ruling "Refuse inner ^ or \$
  (Recommended)": the only anchors are the leading `^` and the trailing `$`.
  An unescaped `^` or `$` outside a bracket class anywhere else is refused at
  `<member>/pattern` with 3005. `\^` and `\$` are literals, by the rule
  above that a backslash goes only before a syntax character; a `^` or `$`
  inside a bracket class is a literal, and a class's leading `^` is its
  negation. None of these is refused by row S28; ~~a class's leading `^` is
  its negation~~ a negated class is itself refused, by row S29.)*
  *(2026-12-22, record pass 19, row S30; owner ruling "Fix the code
  (Recommended)": a backslash escapes the character after it, so a final `$`
  is the end anchor unless an odd number of backslashes precedes it. `^a\\$`,
  a literal backslash then the anchor, is accepted; `^a\$` and `^a\\\$` are
  refused.)*
* **Facets** (row S23). An `allOf` entry is exactly
  `{"title": <name>, "oneOf": [<variants>]}`: a faceted discriminated
  union. A variant holds only `title` (required, unique in its facet,
  `^[a-z][a-z0-9-]{0,63}$`), `required?` and `properties`, whose values are
  only `true` (allowed), `false` (absent), `{"const": v}` or
  `{"enum": [...]}` on a root `enum` member (a subset of its values), and
  `{"minimum": a, "maximum": b}` on a root `integer` or `number` member
  (inside its declared bounds). A facet's **tags** are the root `enum`
  members that appear with `const` or `enum` in at least one of its
  variants, ~~at most 4~~ at most 5 *(2026-12-19, for 0047's record pass 7:
  the owner's ruling U47 there, "Add a replyKind enum member", gives 0047
  A.4's `effect` facet a fifth tag, `replyKind`; ~~the cap was this record's
  own choice, listed as such in record pass 9's amendment, and is raised by
  one to admit it~~; 2026-12-19, for 0047's record pass 8: the cap of 5
  is an owner ruling, "Keep the cap at 5 (Recommended)", which ratified the
  raise, row S23)*. Every other member a facet mentions is **owned** by
  it.
* **Refused**, at any depth: `$ref`, `$defs`, `$anchor`, `$dynamicRef`,
  `$comment`, `if`, `then`, `else`, `not`, `anyOf`, `dependentRequired`,
  `dependentSchemas`, `unevaluatedProperties`, `unevaluatedItems`,
  `patternProperties`, `propertyNames`, `prefixItems`, `contains`,
  `default`, `examples`, nested objects, and any keyword not listed. These
  express subsets of what variants express, or open the object, or are
  annotations a peer could fill with free text; variants state every rule
  with one construct whose overlap and coverage fleet can check.
* **Validation.** `Emit` validates the payload against the whole document,
  then redacts (row S19). The collector validates it at ingress against the
  same document with every `pattern` keyword removed (row S22, as the owner
  ruled), then re-redacts. Presence, tags, enums and numeric bounds survive
  redaction: redaction rewrites string contents only, never lengthens one
  (S19), and S23 refuses an `enum` value the policy would rewrite. An
  invalid payload is `ErrInvalid` at `Emit` and `invalid_record`, not
  retryable, at ingress; the error names the facet, the variant the tags
  select (unique, by S23) and the member.
* Tool `inputSchema`s are out of this dialect's scope: some LLM providers
  refuse `oneOf` at a tool input's root, and catalogs carry no tool
  schemas.

**Descriptors** (catalog):

* Fields: `id`, `name`, `description`, `instrument` (`gauge`, `sum`, or
  `histogram`), `unit` (UCUM, e.g. `s`, `By`, `1`), `valueType` (`int` or
  `double`), `monotonic`, `temporality` (`cumulative`), `dimensions` (an
  allowlist of at most 8 names, with optional value enumerations), `owner`,
  and `buckets` (histograms).
* **Cumulative is the only temporality in v1.** Delta is reserved.
* **Bucket templates.** A histogram descriptor that omits `buckets` inherits
  its unit-class template:
  * duration (`s`): 0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5,
    1, 2.5, 5, 10, 30, 60, 120, 300. 0038 G2 said "roughly 1 ms to 60 s";
    the owner extended it to 300 s, as OpenTelemetry's MCP conventions do, so
    multi-minute tool and LLM calls do not collapse into the overflow bucket
    (ruling **Q9**);
  * size (`By`): 1 KiB × 4ⁿ for n = 0 to 10, i.e. 1 KiB to 1 GiB;
  * count (unit `1` or an annotation such as `{token}`): 1, 2, 5, 10, 25, 50,
    100, 250, 500, 1,000, 2,500, 5,000, 10,000, 25,000, 50,000, 100,000
    (review R30).

  Upper bounds are inclusive, except the overflow bucket, as in
  OpenTelemetry (review R29). Custom bounds merge only with identical bounds
  (0038 G2).
* A type, unit, or temporality conflict against a registered descriptor is
  **rejected**, never overwritten.
* **Catalog scope** (review R19). A source's descriptors, schemas and
  manifests are scoped to that source. The `cssa/metric` templates
  (Appendix A.3) are a fleet-global namespace that no source can redefine. A
  cross-source merge, such as a fleet latency histogram, requires the same
  descriptor ID **and** the same descriptor hash. Otherwise the views stay
  separate and say so (row S11).

**Exemplars.** A histogram may carry up to 4 exemplars per point, each
`{value, time, traceId, spanId}`. They are redacted like any record and are
never dimensions (0038 C1). Sums carry no exemplars in v1 (review R31).

**Shared vocabulary.** The 0038 table becomes the v1 catalog of the
`cssa/metric` templates. Each entry fixes its counting moment, reset boundary,
allowed dimensions, and freshness interval, and the full list is
Appendix A.3. The physical LLM caller owns token usage, a cache hit is not a
server execution, and gateway retries count attempts separately (0038 "Initial
shared vocabulary").

0038 states that these are CSSA names, not OpenTelemetry semantic
conventions, and that an exporter maps them. The review found that published
OpenTelemetry conventions now exist for some of them (MCP operation
durations, GenAI token usage) and that the count units would read `{request}`
rather than `1` in OpenTelemetry practice. The owner ruled (**Q9**) that the
0038 names and units stand, and that a future OTLP or Prometheus exporter
carries the mapping table.

### 4. Go API

These names, shapes, and semantics are normative.

```go
package cssa // imports only redact and cssa/internal/..., none of which imports cssa (row X5)

// Engine is one server's telemetry engine. Safe for concurrent use. New starts nothing.
type Engine struct{ /* unexported */ }

func New(opts Options) (*Engine, error)
func (e *Engine) Run(ctx context.Context) error       // blocks until ctx ends or Shutdown completes, like http.Server.Serve; see "Lifecycle" below
func (e *Engine) Shutdown(ctx context.Context) error  // ordered drain (section 12); idempotent; later calls return the first result
func (e *Engine) Close() error                        // Shutdown with Options.CloseTimeout (default 5 s); io.Closer
func (e *Engine) OnShutdown(name string, f func(context.Context) error) // dependent flusher; run LIFO, each under its own deadline (section 12)

func (e *Engine) Register(ctx context.Context, c Catalog) error // descriptors, event and state schemas, manifests; atomic, validated with a dry-run record per kind (0038 H5)
func (e *Engine) Emit(ctx context.Context, r Record) error      // never blocks beyond the admission check; ErrShed when the pressure policy sheds
func (e *Engine) Health() Health                                // queue depths, drops, export state, last success
```

```go
package logs

// Handler is a complete slog.Handler: Enabled, WithAttrs, WithGroup, LogValuer
// resolution, immutable bound state, reserved-field protection. It passes testing/slogtest.
func NewHandler(e *cssa.Engine, scope cssa.Scope, opts HandlerOptions) *Handler
func NewLogger(e *cssa.Engine, scope cssa.Scope, opts HandlerOptions) *slog.Logger // slog.New(NewHandler(...))

const (
    LevelTrace = slog.Level(-8)
    LevelFatal = slog.Level(12)
)
```

```go
package metric

func NewMeter(e *cssa.Engine, scope cssa.Scope) *Meter

// Synchronous instruments. Each method fails with cssa.ErrUnknownDescriptor or
// cssa.ErrConflict when the descriptor is missing or of another instrument or value type.
func (m *Meter) Int64Counter(d cssa.DescriptorID) (*Int64Counter, error)          // monotonic cumulative sum
func (m *Meter) Float64Counter(d cssa.DescriptorID) (*Float64Counter, error)      // e.g. process.cpu.time in s
func (m *Meter) Int64UpDownCounter(d cssa.DescriptorID) (*Int64UpDownCounter, error)
func (m *Meter) Gauge(d cssa.DescriptorID) (*Gauge, error)
func (m *Meter) Histogram(d cssa.DescriptorID) (*Histogram, error)

// Observable instruments: the callback runs on the engine's sampler, never on a reader.
func (m *Meter) ObservableCounter(d cssa.DescriptorID, f func(context.Context, Observer) error) (Registration, error)
func (m *Meter) ObservableUpDownCounter(d cssa.DescriptorID, f func(context.Context, Observer) error) (Registration, error)
func (m *Meter) ObservableGauge(d cssa.DescriptorID, f func(context.Context, Observer) error) (Registration, error)

// A negative n is ignored and counted in cssa.records{reason="negative_add"} (review R20).
func (c *Int64Counter) Add(ctx context.Context, n int64, attrs ...cssa.Attribute)
// ctx carries the trace context that a histogram exemplar records.
func (h *Histogram) Record(ctx context.Context, v float64, attrs ...cssa.Attribute)
```

```go
package query

func NewReader(e *cssa.Engine) Reader // the local read API (section 9)

type Reader interface {
    Snapshot(ctx context.Context, q SnapshotQuery) (*Snapshot, error)  // immutable; watermark, asOf, freshness, gaps
    Records(ctx context.Context, q RecordsQuery) (*Page, error)        // one ring per read; bounded page; ErrCursorExpired, ErrGenerationChanged
    Series(ctx context.Context, q SeriesQuery) (*SeriesResult, error)  // windowed metrics or a derived series, with reset-aware derivations
    Sources(ctx context.Context) ([]SourceStatus, error)               // live, stale, stopped, unavailable, not-adopted (review R43)
}
```

The Go read types carry the wire filters of Appendix A.4 (full review F19;
row R13). A records read names **one ring**, a source and a channel, so one
cursor always suffices; a dashboard that shows several sources or both
channels runs one read per ring. A series read names its source and either a
descriptor or a derived series (A.6), so a derived series is read from the
engine that computes it.

**Lifecycle** (review R7; row X4).

* `Emit` before `Run` is accepted into the bounded queues, so start-up logs
  are not lost. Nothing leaves the process until `Run` starts the workers.
* `Run` returns `nil` after a completed `Shutdown`, `ErrRunning` on a second
  concurrent call, and `ErrClosed` when called after `Shutdown`.
* Cancelling `Run`'s context starts `Shutdown` with `Options.CloseTimeout`.

Errors are sentinels with a `*Error{Op, Code, Err}` wrapper that implements
`Unwrap`. The sentinels are `ErrClosed`, `ErrRunning`, `ErrShed`,
`ErrInvalid`, `ErrConflict`, `ErrUnknownDescriptor`, `ErrTooLarge`,
`ErrUnavailable`, `ErrCursorExpired`, `ErrGenerationChanged`,
`ErrCorruptRecord`, and `ErrUnsupported`. `Options`, the other Go types and
every DTO are specified in Appendix A (A.7 for Go types).

### 5. Logging (package `logs` and `redact`)

The pipeline, for every log record:

```text
slog / runtime / domain events
  → logs.Handler: normalize → redact → bound → assign identity (source, channel, seq) → Emit
  → engine fan-out (independent bounded sinks):
      ├─ local ring              (local dashboards, get_internal_logs)
      ├─ file sink (optional)    (rotating, bounded)
      ├─ stderr sink (optional)  (sanitized)
      ├─ exporter: telemetry     (metrics, events, spans, state → collector, profile "default")
      ├─ exporter: logs          (log records → collector, profile "logs", section 6 "Log channel")
      └─ host sinks (optional)   (cssa.Sink)
```

**Sub-server logs reach MagicTools over CSSA** (owner ruling **Q10**).

* A server that MagicTools spawns, whose registry entry has
  `ORCHESTRATOR_ENABLED: "1"`, and whose current instance has opened a CSSA
  session, so that it is cut over (owner ruling **Q28**; section 6,
  "Signaling"), sends every log record to the collector on its
  dedicated log channel. Log forwarding is
  implied by orchestration, with no per-server opt-out short of disabling
  orchestration (owner ruling **Q23**, 2026-12-13; section 6, "Signaling").
* This replaces two spawn-time variables:
  * `MCP_LOG_FILE`, which made every child append to MagicTools' own log
    file;
  * the fixed `ORCHESTRATOR_LOG_LEVEL`.
* MCP itself now points here: MCP 2026-07-28 deprecates its Logging feature
  and tells implementations to migrate "to OpenTelemetry for structured
  observability" (SEP-2577; report S1).
* MagicTools' Badger log sink (written, never read) and its MCP log bridge
  (deprecated by SEP-2577, and forbidden by go-mcp-lib FA43 after the runtime
  move) are retired at MagicTools' self-adoption. No CSSA sink sends
  `notifications/message`.
* **The fleet log file has one writer.** The collector writes the merged
  fleet log as JSON Lines to MagicTools' configured log path, rotating and
  bounded. `analyze_system_logs` keeps tailing that path, so it keeps its
  fleet view (row L14). It holds three inputs (full review F7):
  * the records producers send on their log sessions;
  * MagicTools' own records, in the process that runs the collector (the
    primary, from section 14 step 3). That process installs a host
    `cssa.Sink` on its own engine that hands each record to the collector,
    which stores it as source `magictools` and writes it to the fleet log
    file. The file sink of that engine is off, so the collector's writer is
    the only one;
  * the child stderr lines the gateway captures ("Child stderr" below).
* **MagicTools with no collector** (delta check D-5; row L14). From step 3,
  a secondary (section 7, "Primary and secondary") keeps its own engine's
  file sink on. It writes its own **instance log file**, `<name>.<id>.log` beside the
  configured `<name>.log`, where `<id>` is its CSSA instance directory
  (section 9), and never the fleet log file. Before step 3 no instance runs
  a collector and there is no fleet log file: MagicTools' file sink writes
  the configured log path, as today.
* **The legacy file** (full review F8; owner ruling Q28; row L20). From
  section 14 step 3, when the collector starts writing the fleet log file,
  `MCP_LOG_FILE`, which every spawn gets until the last cutover (section 6,
  "Legacy"), points at a separate **legacy file** in the same directory as
  the configured log path: for a log path `<name>.log`, `<name>.legacy.log`.
  A child that does not speak CSSA appends to it as it appends to
  MagicTools' file today, and a child that speaks CSSA ignores it, so no
  child ever opens the file the collector rotates. `analyze_system_logs`
  tails the legacy file as well until the last cutover, which removes
  `MCP_LOG_FILE` from every spawn and stops that tail. *(Record pass 3, row
  Y10: that removal faces sub-servers, so it waits for their adoptions and
  is outside this record's PLAN while duckduckgo is held.)*
* A server run standalone keeps its own local file sink.

* **One redaction point per process, repeated at ingress.** `redact.Policy`
  runs before **every** sink, so a sink never sees unredacted bytes. The
  collector runs the same policy again over every received record (0038
  "Handler contract": "repeat defense at gateway ingestion"; review R18), so
  a producer built against an older policy, or a faulty one, cannot write a
  secret into gateway rings or readers.
  * It applies to every string-bearing member of every kind: log bodies,
    attribute values, error types and messages, event and state payload
    strings, span names and status messages, and exemplar fields.
  * It is seeded by copying the patterns of `fleet/diagnostics.Redact` and of
    MagicTools' `internal/redact`, never by importing them. It covers bearer,
    basic, and token authorization; key=value secrets; DSN credentials; JWTs;
    cloud, GitHub, Slack, and Stripe key formats; and Google API keys.
    *Record pass 14, 2026-12-21 (row L2):* a secret word's unquoted value
    ends where `fleet/diagnostics.Redact`'s does (whitespace, a quote, `,` or
    `}`), not at `&`, `;` or `\` as `internal/redact`'s does, so the policy
    redacts every span `fleet/diagnostics.Redact` redacts, but for
    `internal/redact`'s three reviewed exceptions.
  * PEM private-key blocks are redacted header, body **and** footer. That is
    a new multi-line pattern: `fleet/diagnostics.Redact` matches only the
    header line (grounding; review R45).
  * Each pattern is a tested case with a planted secret.
  * Attributes on a default-deny list are dropped: paths, tokens, secrets,
    passwords, queries, request and response bodies, prompts, and cookies.
    A key matches when its last dot-separated segment, compared
    case-insensitively, equals a list entry or ends with `_` and the entry
    (`auth_token` matches `token`). Descriptor dimensions are exempt, because
    they are allowlisted by name, so `llm.tokens`' `direction` survives.
  * The counts of dropped, redacted, and truncated fields are kept, never
    the original value.
  * **Schema-bound strings** (full review F12; row S19). An event or state
    payload is validated against its schema first, then redacted, at the
    producer and again at collector ingress. In those payload strings a
    redaction never lengthens the string: a match of 10 bytes or more is
    replaced by `[REDACTED]`, and a shorter match by `*` repeated to the
    match's length. So a payload valid before redaction is still valid after
    it, the construction bound (S17) holds, and nothing is cut or dropped.
    ~~Log, span and metric strings keep the `[REDACTED]` marker, because a log
    record is bounded after redaction.~~ *Record pass 14, 2026-12-21 (row L2;
    the struck sentence let a span's `statusMessage` and the capped envelope
    and log members grow past their A.1 and A.2 caps, since only the log body,
    a log's attributes and `error.message` are bounded after redaction):*
    every member A.1 or A.2 caps takes the same non-lengthening replacement;
    the log body, a log's attributes and `error.message` keep `[REDACTED]`.
* **Bounding** (review R14). The encoded log or event record is at most
  16 KiB (0038 budget). A log record is bounded in a fixed order: attributes (at most
  32, string values ≤ 256 bytes), then the error message (≤ 2 KiB), then the
  body, which is cut so that the whole encoded record fits. Truncation is
  structured, with `truncated: true` and the original length, and never cuts
  through a UTF-8 sequence or JSON.
  * **The last step** (full review F11; row L3). The caps above are in
    source bytes, and the 16 KiB cap is on the encoded record: 32
    attributes of 256 control characters each encode to about 49 KiB as
    `\u00XX` escapes. If the record still exceeds the cap with an empty body,
    attributes are dropped from the last one backwards, each counted in
    `droppedAttributes`, and then the error message is cut, structured as
    the body is.
  * **An event is bounded by construction** (owner ruling, 2026-12-12; row
    S17). Its payload is never cut, because a cut payload would fail its
    schema. `cssa.catalog.put` computes each event schema's maximum encoded
    size: every field present at its cap, each string at its `maxLength` in
    bytes with every byte at JSON's worst-case six-byte `\u00XX` escape, each
    array at 64 items, plus the largest record envelope the A.1 and A.2 caps
    allow (`scope.version` and the event `name` are capped there; full
    review F13). Payloads have no nested objects (section 3), and a
    redaction never lengthens a payload string (above), so the computation
    is complete. A schema whose maximum
    exceeds 16 KiB is refused with 3005 and the field path, as row S13
    refuses a schema outside the profile. *Record pass 9:* the computation
    runs over the document's root `properties`, every member present at its
    cap, which bounds every variant of every facet (section 3, "Catalog
    schema dialect").
  * **An event carries no free attributes** (owner ruling, 2026-12-12; row
    S18). Anything it needs is a field of its payload, so the bound above
    covers the whole encoded record. `Emit` refuses an event record with
    attributes with `ErrInvalid`, and the collector rejects one as
    `invalid_record`, never retryable.
    So no valid event can be oversized, and nothing is cut or dropped.
* **Groups and reserved fields** (review R6). Attributes cannot overwrite
  envelope fields. slog groups are preserved as nested objects in a log
  record's `attributes`, at most 4 levels deep, never flattened, so the
  `testing/slogtest` cases pass. A group or key name is any UTF-8 string of
  at most 64 bytes, escaped at presentation; the strict key pattern of
  Appendix A.1 applies to metric dimensions and to non-log kinds.
* **slog value kinds.** `KindString`, `KindBool`, `KindFloat64` and
  `KindInt64` map to their JSON types. A `KindInt64` or `KindUint64` value
  outside the I-JSON bound becomes its decimal string, so its digits are
  kept and its type is not. `KindDuration` becomes seconds as a double.
  `KindTime` becomes an RFC 3339 string. `KindGroup` becomes a nested object.
  `KindLogValuer` is resolved first. `KindAny` becomes the value's `error`
  text for an error, and otherwise its `fmt` `%v` text, bounded and redacted.
* **No synchronous network or file I/O in `Handle`.** Each sink is a bounded
  worker with its own deadline, and a stalled sink never blocks another sink
  or the caller.
* **Emergency path.** Before `cssa.New` returns, and after the engine fails,
  a minimal sanitized stderr writer is used. It is not a second observability
  system. Between `New` and `Run`, records queue (section 4, "Lifecycle").
* **Child stderr** (0038 "Handler contract"; full review F6; row L8). The
  gateway captures each child's stderr and panic output through a bounded
  line adapter, stamps it with the trusted managed-server source, and stores
  each line as a log record:
  * in that managed server's `logs` ring, at a ring position the ring's
    writer assigns (section 9), with scope `stderr` and the spawn's **child
    generation**, the child process generation that the credential table
    binds (section 7), which the gateway holds for every spawn it starts;
  * with the child's `instanceId` only once a hello of that child has bound
    one (section 7; delta check D-5). A line written before that hello, or
    by a child with no CSSA engine, has no `instanceId`;
  * with no `seq`: captured lines sit outside the producer's sequence and
    dedup, so they never collide with the child's own log records. A line
    the adapter drops, or that an eviction removes, is counted, with no gap
    range;
  * redacted once, by the same policy, and written to the fleet log file.
  * A child that forwards logs (its engine opened the `logs` profile,
    section 6) keeps its optional stderr sink off, so no record reaches the gateway
    twice. Its stderr then carries only the emergency path's lines, panics,
    and output that bypasses its engine, and the adapter takes every line as
    a body, never parsing it.
* **Log volume as a metric.** `cssa.log.records{severity}` is incremented by
  the handler with no producer code, so silence is as visible as a storm
  (0038 C3).
* **Stdout** stays reserved for the business protocol and is never a log
  sink.
* **`get_internal_logs`** (review R46). `cssamcp.RegisterInternalLogsTool(server,
  reader, domain, opts)` registers the tool over the redacted ring. The tool
  name and its text output are unchanged for existing callers.
  *Record pass 5, 2026-12-15 (row L21; owner ruling "Keep args, cap at 256
  KiB (Recommended)"):* "unchanged" holds for its input too. Today's tool,
  mcplib's `RegisterDiagnosticTool`, takes `max_lines` and `session_id`
  (mcplib v1.4.1 `diagnostic.go:14-15`, default 25 and cap 1000 at
  `:19-20`); the moved fleet copy has the same members and defaults and a
  256 KiB text cap (`fleet/diagnostics/tool.go:19-21`, the cap at `:21`).
  The CSSA tool keeps `max_lines` (default 25, cap 1000) and `session_id`,
  beside Q10's `source`, and caps its text at 256 KiB: it keeps the newest
  whole records and, when it leaves any out, adds one truncation line,
  because 1000 records of up to
  16 KiB each (L3) exceed go-mcp-lib's default 4 MiB frame (its 0024 row
  V48). `InternalLogsOptions` gains `MaxLines` and `MaxOutputBytes` (A.7);
  A.11 lists the members.
  `fleet/diagnostics.RegisterTool(server, buffer, …)`, whose signature takes a
  `*Buffer`, keeps working and is marked deprecated. Each adopter moves at its
  cutover, and the last cutover deletes it (*record pass 3, row Y10:* a
  deletion that faces sub-servers, so it waits for their adoptions, outside
  this record's PLAN while duckduckgo is held).
  *Record pass 2, 2026-12-15:* two `get_internal_logs` registrations exist
  today and do not meet. MagicTools' own is mcplib's
  `RegisterDiagnosticTool` (`internal/handler/diagnostic_handlers.go:22`),
  which stays until S4 and is replaced at section 14's step 2 by
  `cssamcp.RegisterInternalLogsTool`, never by `fleet/diagnostics`. The
  moved `fleet/diagnostics.RegisterTool` (`fleet/diagnostics/tool.go:87`, tool
  name at `:15`) has no caller in this repository; its one adopter,
  duckduckgo, imports it from go-mcp-lib's old path and is held (row Y8). The
  deprecation (row O5) ships in this record's tag (row Y6).
* **Who reads fleet logs** (owner ruling **Q10**, option V1).
  * The dashboard and `analyze_system_logs` see every source, as the shared
    file gave them before.
  * The gateway's `get_internal_logs` gains an optional `source` member: a
    managed-server name, `magictools` for MagicTools' own source (a name
    0047 reserves), or `*`. It defaults to the serving process's
    own source, so existing callers see what they saw. A child's copy of the
    tool has only its own ring. It declares the same input schema (A.11):
    no `source` and `*` both read that ring, and any name, `magictools`
    included, is a tool error naming it, because a child's reader holds no
    other source (row L19).
  * Every record from a producer process has been redacted twice, in the
    producer and at collector ingress. MagicTools' own records and the
    captured child stderr are redacted once, by the same policy, because they
    never cross ingress (full review F7).

### 6. Wire protocol (`cssa/1`)

**Transport.** It uses two shared fleet packages:

* `fleet/internal/ipc`, from 0044 section 7:
  * **Linux and macOS:** a Unix-domain socket, `0700` before `bind`, with the
    peer UID check.
  * **Windows:** a `go-winio` named pipe with a current-user SID descriptor
    and a random name drawn once per collector process (the endpoint nonce
    below). Remote clients and squatting are refused.
  * Local-only on every platform, and cgo-free.
  * There is no loopback fallback. 0038's recommended binding listed "an
    optional authenticated loopback fallback"; the owner dropped it (ruling
    **Q12**), because sockets and named pipes work on every supported OS.
* `fleet/internal/frame`: a 4-byte big-endian length prefix, JSON-RPC 2.0,
  and the ceiling checked before allocation, shared with HFSC. This amends
  0038's newline-delimited frames, by owner ruling **Q11**: both fleet
  protocols use one codec and one "bound before allocate" rule.

* The endpoint is `<cssa-root>/instances/<id>/run/cssa.sock` on Linux and
  macOS, and `\\.\pipe\<namespace>-cssa-<instance-id>-<endpoint-nonce>` on
  Windows. It is separate from HFSC's endpoint and has its own capacity (0038,
  0039: a CSSA outage must not affect HFSC, and a transfer must not delay
  telemetry). *Record pass 30, 2026-12-24 (owner ruling, verbatim: "Build lock; add ipc name setting (Recommended)"):* PS's
  listener binds these names through 0044's additive `ipc.Config.EndpointName`,
  set to `cssa` (0044 rows G78 to G80); at `042e3da` it named every endpoint
  for HFSC (`fleet/internal/ipc/listen_unix.go:66`, `:69`, `:76`;
  `listen_windows.go:54`).
* **The endpoint lives as long as the collector process** (full review F10;
  row D5). `<endpoint-nonce>` is 128 random bits drawn once per collector
  process, the rule 0044 section 7 gives HFSC's per-start pipe token, named
  differently here so it is not mistaken for the receiver generation. An
  in-process collector restart keeps the listener and the endpoint on every
  platform, so a child's `MCP_CSSA_ENDPOINT` stays valid and only the
  receiver generation changes.
* **Two things are called a generation here**, and this record keeps them
  apart: the **receiver generation** (A.1, A.4; "generation" alone means
  this), which changes at every collector restart, and A.9's
  `childGeneration`, the spawn a producer credential is bound to. The
  Windows pipe token, which 0044 calls a generation for HFSC, is the endpoint
  nonce above and neither of them.
* **Socket path length** (review R35). On macOS the default socket path is
  about 114 bytes for an 8-character account name, over Darwin's 103-byte
  limit, so 0044's short-path fallback is the normal path there. The gateway
  passes the endpoint it actually bound to each child in `MCP_CSSA_ENDPOINT`,
  so no child derives it. Named pipes have no such limit.

**Profile.** JSON-RPC 2.0, with these rules:

* No batches (`-32600`).
* **Notifications.** The collector processes exactly one client
  notification, `cssa.heartbeat` on a producer's default session, and closes
  the connection on any other that a client sends (crypto review K9). The
  collector itself sends `cssa.changed` to reader sessions and `cssa.closing`
  to a session it is about to close. This replaces A.6 step 6's
  "notifications → close" for CSSA (Appendix A.9).
* Request IDs are non-empty strings of at most 64 bytes (review R44).
* Parsing uses `encoding/json/v2` (duplicate names and invalid UTF-8
  rejected), `RejectUnknownMembers`, and a nesting pre-scan limit of 32.

**Methods.** Their DTOs are in Appendix A.4.

| Method | Form | Role and invariant |
| :--- | :--- | :--- |
| `cssa.hello` | request | Handshake step 1 (7). Offers `protocols` (`cssa/1`), exactly one profile (`default` or `logs`), the `credentialId`, the schema hash, the producer's `instanceId` and `expectedIntervalSeconds`, all inside the transcript (Appendix A.9). The role comes from the credential, never from hello |
| `cssa.auth` | request | Handshake step 2. Returns `sessionId`, the receiver generation, and the negotiated limits (frame, batch, dedup window, maximum outbox) |
| `cssa.catalog.put` | request | Atomically registers descriptors, event and state schemas, and manifests. Idempotent by content hash. A conflict is rejected with the conflicting ID. Precedes any export of records that use it |
| `cssa.export` | request | One bounded batch from the session's source. Returns compressed dispositions: accepted `seq` ranges, duplicates, and rejections with reason and retryability, plus a cursor and `durability: "volatile"` |
| `cssa.heartbeat` | notification | Liveness when the producer is idle. Never an acknowledgement |
| `cssa.snapshot.get` | request | Reader role. An immutable view with watermark, `asOf`, freshness, and gaps |
| `cssa.records.read` | request | Reader role. A bounded cursor page; an expired cursor or a generation change is an explicit error (3011, 3012) |
| `cssa.series.read` | request | Reader role. Windowed metrics with reset-aware derivations |
| `cssa.subscribe` / `cssa.unsubscribe` | request | Reader role. Bounded change subscription |
| `cssa.changed` | notification | Collector to reader: a wakeup hint carrying a watermark, never data |
| `cssa.closing` | notification | Collector to any session, just before the collector closes it: `reason` `superseded`, `revoked` or `shutdown`, optional `retryAfterMs`. The client backs off and never answers (crypto review K4). *Record pass 35, 2026-12-24 (owner ruling, verbatim: "Add 'idle' to the wire now (Recommended)"; the option read: "Add an 'idle' closing reason to the wire schema and send it before closing; the schema hash changes before any release, so no compatibility cost yet. A row amendment, a test and a plant."):* a fourth reason, `idle`, sent to a reader session closed by A39 |
| `cssa.logs.append` | request | Producer, log session only. One log batch (section 6, "Log channel"). Returns the same compressed dispositions as `cssa.export` |
| `cssa.logs.setLevel` | request | **Collector to producer**, log session only. Changes the producer's admission floor: a dial with a relative TTL, a new configured floor, or a restore. The producer replies with the dial's floor (`minSeverity`) and the floor in force (`admissionFloor`), which pressure may make quieter (section 8; owner ruling Q26). Semantics and DTOs: 0047 section 9 and Appendix A.2 |
| `cssa.control.setLevel` | request | Control role only (section 7). The dashboard asks the collector to dial or restore one target's level. Semantics, audit and DTOs: 0047 sections 4, 7 and 10 and Appendix A.1 |

**Errors.** Standard JSON-RPC codes cover malformed traffic. CSSA uses
positive application codes 3001–3014 (Appendix A.5), disjoint from HFSC's
2001–2012 and from MCP's negative range.

**Log channel** (owner ruling **Q10**; report options C1 and F1).

* **A dedicated connection.** A producer that forwards logs opens a second
  connection to the same endpoint, offering `profiles: ["logs"]` in hello.
  Its first connection offers `profiles: ["default"]`. Both authenticate with
  the same credential, and A.9 allows one live session per credential **and
  profile**.
  * Only a server that forwards logs may open a log session: the credential
    table's `logsAllowed` is part of A.9's `usable`, so any other credential
    offering `logs` gets the dummy key (crypto review K12). `logsAllowed` is
    set for every orchestrated server (owner rulings Q23 and Q28): whether a
    server is cut over is observed after its spawn, never known at minting.
    In v1 the gateway mints a producer credential only for an orchestrated
    server, so every producer credential has it, and the table keeps it as
    the gate.
  * The collector serves each log session with its own reader goroutine,
    ingress budget and ring.
  * A log burst therefore never queues ahead of a heartbeat, a metric batch,
    or a catalog call on the default connection. One byte stream cannot give
    that guarantee, whatever its application-level priorities.
  * A log session accepts only `cssa.logs.append` from the producer, and
    `cssa.logs.setLevel` and `cssa.closing` from the collector. A default
    session accepts no log records.
* **The record schema** maps one-to-one onto the OTLP Logs Data Model
  (Appendix A.2, `log`):
  * OTLP's Timestamp, SeverityNumber and SeverityText, Body, Attributes,
    TraceId, SpanId and TraceFlags, and EventName map to CSSA members of
    the same meaning. Timestamp is optional in both: a log record whose slog
    time is zero has no `time` (full review F15).
  * The correlation members every record may carry, `parentSpanId`,
    `sessionId` and `operationId` (section 3), are `LogEntry` members too,
    so a forwarded record keeps them (full review F16; row W16).
  * ObservedTimestamp is `observedTime`, which the collector stamps.
  * Resource is never sent on the log channel. The collector stamps the
    managed-server name from its credential table and the `instanceId`
    bound at the log session's hello (crypto review K11; row W12).
  * InstrumentationScope is a per-batch `scopes` table that records
    reference by index, as OTLP groups ScopeLogs.
* **The frame.**
  * `cssa.logs.append {sentAt, firstSeq, scopes[], records[], gaps?}`.
    Record *i* has `seq = firstSeq + i`, so no record carries its own
    sequence number (Appendix A.4).
  * The log channel's sequence is separate from the default channel's, and
    dedup, gaps and dispositions work per instance and channel (section 8). A
    batch carries a contiguous run of the log sequence: a record shed before
    sending ends the batch, and the next batch reports its `seq` in `gaps`
    with reason `shed` (section 8; row W13).
  * **Trailing loss** (row W15). When the log exporter has shed records and
    has nothing else to send, it sends a `cssa.logs.append` with no records
    and only a `gaps` list, on the 200 ms flush timer. `records` may be
    empty only when `gaps` is present; both empty is 3005 `invalid_record`
    (Appendix A.4). In a gaps-only append, `firstSeq` is the `seq` the next
    log batch will start at, the producer's next unsent `seq`, and it bounds
    the append's ranges (section 8, "Gap report edges").
  * A batch is flushed at 256 records, 64 KiB encoded, or 200 ms, whichever
    comes first. 200 ms is the OpenTelemetry Collector's default batch
    timeout. An ERROR or FATAL record flushes the batch at once.
  * There is no compression in v1: local IPC bandwidth is not the
    bottleneck, and `compress/flate` would cost CPU on every batch. Hello's
    `encodings` keeps `deflate` reserved.
* **Flow.** Requests are pipelined: at most 4 `cssa.logs.append` requests are
  in flight per log session, each answered with dispositions.
  * A rejected record is named with its reason and, as in OTLP's partial
    success, never retried.
  * A retryable error (`busy`, a dropped connection) replays the unacknowledged
    batches unchanged (section 8).
  * When the window is full, the log exporter's queue absorbs the excess,
    under the section 8 pressure policy, and never blocks the caller.
* **Signaling** (owner ruling **Q10**, option G3; supersedes Q3's deferral).
  * **Who gets what at spawn** (owner rulings **Q23** and **Q28**,
    2026-12-13; full review F18; row L15). The registry signal is the
    existing `ORCHESTRATOR_ENABLED: "1"` in the server's registry entry, a
    key that 0038 and 0044 introduce and no Go source reads yet. A spawn by
    the primary MagicTools (section 7, "Primary and secondary") of an
    orchestrated server gets the CSSA variables `MCP_CSSA_ENDPOINT`,
    `MCP_CSSA_CREDENTIAL` and `MCP_CSSA_LOG_LEVEL`, and its credential has
    `logsAllowed`. Until the last cutover it also gets the legacy log
    variables ("Legacy" below). A server that speaks CSSA uses CSSA and
    ignores the legacy variables. A server that does not has no CSSA engine
    and no log channel, and uses the legacy variables. Any other spawn gets
    no CSSA variable: a server that is not orchestrated exports nothing
    upstream (section 7, "Activation"), and a secondary's children get none
    (row A23).
  * **Cut over** (owner ruling **Q28**, 2026-12-13). A managed server is cut
    over when its current instance has opened a CSSA session. The gateway
    observes it; no configuration states it, and nothing at spawn decides
    it. A new instance is not cut over until it opens one. 0047 reports a
    running server that is not cut over as `not_cut_over`.
  * **The child-side signal.** A child opens the `logs` profile whenever
    `MCP_CSSA_LOG_LEVEL` is present. `cssa.ExporterOptionsFromEnv` (A.7)
    reads the three variables and sets `ExporterOptions.Logs` from the
    third, so no child carries a separate switch.
  * `MCP_CSSA_LOG_LEVEL` is the child's initial admission floor: the
    fleet-wide **configured level**, resolved as 0047 decides (`mcpLogLevel`,
    else `logLevel`, else `INFO`; the per-entry `logLevel` stays unread).
    The gateway always passes the resolved value,
    so the variable always names a level. It holds `TRACE`, `DEBUG`, `INFO`,
    `WARN` or `ERROR`, as MagicTools' configuration does, mapped by section
    5's severity rule. A present value that is not one of those names means
    `INFO`, and the producer logs one warning (re-check follow-up 8). A
    missing value with `MCP_CSSA_ENDPOINT` present opens no log session, and
    the producer logs one warning. With no CSSA variable at all (a server run
    standalone, or a spawn that gets none) there is no warning and no log
    channel (delta check D-5).
  * Every later change of a producer's level, by the configured level, the
    dashboard dial or the agent's dial, is decided in
    [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md):
    targets, TTL, precedence, restore, lifecycle, relay and audit. It
    reaches a producer as `cssa.logs.setLevel` on the log session.
* **Legacy** (owner ruling Q28). `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL`
  go to every spawn until the last cutover, which deletes them; a server
  that speaks CSSA ignores them. From section 14 step 3, `MCP_LOG_FILE`
  names the legacy file, never the fleet log file (section 5; row L20).
  *Record pass 3 (row Y10):* the last cutover's deletion of these variables
  faces sub-servers, so it waits for their adoptions and is outside this
  record's PLAN while duckduckgo is held.

**Schema identity.** Go DTOs in `cssa/wire` and `cssa` are the single source
of truth.

* Generated JSON Schema 2020-12 documents, with `$id`
  `https://github.com/maccavelli/mcp-server-magictools/fleet/cssa/schema/1/<Type>.json`,
  are committed and embedded.
* The **schema bundle** is one JSON object whose members are the schema
  documents keyed by their `$id`. The **schema hash** is SHA-256 over the
  canonical form of that bundle, published with the artifacts and negotiated
  in `hello`. `catalogHash` and the dedup content hash (section 8) use the
  same canonical form (review R39).
* The canonical form is RFC 8785 (JCS), implemented by
  `encoding/json/jsontext.Value.Canonicalize`, and pinned by a committed test
  vector. This amends 0038 G6's sorted-keys form with decimal-string
  integers, by owner ruling **Q11**.
* **Compatibility across releases** (owner ruling **Q5**; review R15). The
  collector accepts a declared set of exact schema hashes: the current
  release's and the previous release's. That is 0038's "exact accepted schema
  identities". So one additive change does not force a lockstep release of
  every adopted server. A hash outside the set fails `hello` with 3002
  `schema_mismatch`, with no aliasing or coercion. The check uses the hello
  alone, before the credential lookup, and is the same for every credential
  state and role, readers and control sessions included, so 3002 never says
  whether a credential exists (crypto review K3). Records from an N−1 source
  are validated against the N−1 DTOs and stored under their own descriptors.
* A golden test pins the DTOs to Appendix A.
* *Record pass 9 (owner ruling Q30; rows S8, S24):* the wire DTOs' schemas
  above stay generated from Go types. A catalog's event and state schemas
  are not wire DTOs: each fleet one (A.8, and 0047's A.4) is a committed
  2020-12 document in the dialect of section 3, under
  `fleet/cssa/wire/schema/1/events/` and `.../states/`, embedded, and is its
  own source of truth: its union cannot be derived from a Go struct. S8
  holds it to Appendix A's tables, and its Go payload type to it. After
  CSSA's tag a document changes only additively under its name (row S24).

### 7. Authentication and source binding

**The handshake is 0044 Appendix A.6's construction** (HMAC-SHA-256 over a
length-prefixed transcript, mutual proofs, a dummy key for unknown
credentials), run by `fleet/internal/handshake` with protocol labels
`"cssa/1 transcript"`, `"cssa/1 server proof"`, and `"cssa/1 client proof"`.
The first draft said "unchanged". The review showed that A.6's grant model
does not fit CSSA (review R2):

* A.6 caps a grant at 4 sessions over its life, and the newest session closes
  the older one. That locks a producer out after 4 reconnects, and makes a
  second dashboard close the first.
* A.6 needs `grantId` and `expiresAt`, which the CSSA credential did not
  define.
* `role`, `schemaHash` and `expectedIntervalSeconds` sat outside A.6's
  transcript, so they were unauthenticated.
* A.6 step 6 closes a connection on any notification, which would close
  every heartbeating producer.

**Appendix A.9** therefore specifies the CSSA delta to A.6. HFSC's A.6 is not
changed. The delta is:

* a credential ID;
* the role, bound in the credential table and never taken from hello;
* the extra hello members added to the transcript under new labels;
* a lifetime predicate with a reconnect rate limit instead of a session cap;
* profile selection from the offer alone, with each role's allowed profiles
  inside the `usable` predicate;
* concurrent reader sessions, and a control role;
* the CSSA notification allowlist.

*Record pass 22, 2026-12-22 (owner ruling "One contract; CSSA's A.9 conforms (Recommended)"; rows A1, A12, A14, A16,
A24 to A27):* HFSC and CSSA share one handshake contract,
[0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
Appendix A.6.1, and A.9 is CSSA's use of it. The extra hello members enter the transcript at A.6.1's extension
point, after the result's members. Each delta above is one of A.6.1's settings, set by CSSA. *Record pass 23,
2026-12-22 (owner ruling, verbatim: "Accept all seven (Recommended)"):* row A27 is decided: an independent review
re-derived the moved transcript. Its seven cases are rows A28 and A29, row A24's `null` case and its agreement test,
and 0044's rows G35, G37, G38, G41, G42 and G44.

The 0044 cryptographic review covered short-lived, per-call grants. The A.9
delta (long-lived credentials, many sessions, a shared reader credential,
profiles, a control role, and extra transcript members) had its own focused
cryptographic review on 2026-12-12. It found the construction sound with
fixes, and every finding is folded (More Information, "Cryptographic review
disposition").

* **Producer credential.** It is **per spawn**: a `credentialId` (32 hex) and
  a 32-byte secret, minted by the gateway when it spawns a child, and bound in
  the collector's table to (managed server name, child process generation,
  PID, role `producer`, and `logsAllowed`: set for an orchestrated server,
  Q23, Q28).
  It is valid for the child's life and revoked when the child exits. It has
  no `expiresAt` (A.9; crypto review K8).
  * It reaches the child as one environment value,
    `MCP_CSSA_CREDENTIAL=<credentialId>.<secret>`, beside `MCP_CSSA_ENDPOINT`
    (owner ruling **Q1**). The host's `main` reads it once through
    `cssa.CredentialFromEnv()`, which parses it, calls `os.Unsetenv`, and
    returns a self-redacting `Credential`. A malformed value is an error and
    is never logged.
  * Under the same-user threat model, the environment exposes no more than
    the stdio pipe does. It works on Windows, where `exec.Cmd.ExtraFiles` does
    not.
  * Unsetting covers the Go process's own children only. A launch wrapper
    such as `npx` or `uv` that starts the Go server has already passed the
    value to any other child it starts (review R47). Under the same-user
    threat model that exposes nothing new, and source binding still ties the
    session to one spawn.
* **Source binding.** On a verified producer session, the collector:
  * stamps every record with the **managed server** name from its own table;
  * keeps the producer's `source.serviceName` as a claim only;
  * binds the session's `instanceId` at `hello`, inside the transcript, and
    rejects any record or heartbeat with another (review R41);
  * records the peer PID: `SO_PEERCRED` on Linux, `LOCAL_PEERPID` on Darwin,
    and `GetNamedPipeClientProcessId` on Windows.
* **The peer PID is diagnostic only** (owner ruling **Q7**; review R4). It
  is recorded and shown in source status and diagnostics, and the per-spawn
  credential is the gate, as in 0044 section 7. This replaces 0038 H1's
  refusal of a peer whose PID is not a live spawned child: wrappers such as
  npx and uv make the connecting process a grandchild, and containers hide it.
  The first draft's "or one of its descendants" is withdrawn.
* **Reader and control credentials.** Each is a `credentialId` and a 32-byte
  secret, stored together as JSON in `<instance>/run/reader.json` or
  `<instance>/run/control.json`.
  * Each file is created with mode `0600` at open (`O_CREAT|O_EXCL`, never a
    `chmod` after the write) inside the `0700` run directory, with a
    user-private DACL on Windows. It is written atomically before the
    endpoint accepts connections (crypto review K13; row A20).
  * Both are minted per collector process and revoked when that process
    ends. An in-process collector restart keeps them, as it keeps the
    producer credentials (row D5; crypto review K8).
  * A reader credential admits up to 8 concurrent sessions. There is no
    newest-wins rule, so several dashboards read at once (row A11).
  * Reader sessions may only read, and producer sessions may only export.
    A method outside the session's role is refused with 3009 `forbidden`
    (review R27).
  * Per 0038, the read scope is "assigned scope": the local reader sees
    every source in its collector.
  * A control credential admits up to 2 concurrent sessions, one per open
    dashboard process, and may call only `cssa.control.setLevel`. A third
    dashboard process gets 3001 `busy` for a control session and still
    reads (row A21). Only the dashboard process holds it (owner ruling Q13, carried in
    0047 as row U2): no MCP tool reads `control.json`, and gate A15 fails on
    any path from a tool handler to it. The agent's dial (0047) runs in
    process and needs no session (K15).
* **Primary and secondary** (owner ruling **Q24**, 2026-12-13; full review
  F9; row A23). "Primary" and "secondary" are defined in 0044 section 14:
  an instance whose primary-endpoint bind succeeds, decided before its first
  child spawn, is the primary; every other instance, a stdio-mode one
  included, is a secondary, and no secondary is ever promoted. Only the
  primary runs the collector, mints CSSA credentials, opens the CSSA
  endpoint and writes `current.json`. A secondary keeps its own local engine
  but runs no collector, and its children get no CSSA variables, as 0044's
  secondaries keep their own store but run no broker and pass no HFSC
  endpoint (degraded mode). So two instances never write `current.json`, and a
  secondary's children are absent from the fleet view.
  *Amendment, 2026-12-30 (0063 row O24, owner ruling, verbatim: "Own collector
  per server (Recommended)"):* this rule governs MagicTools' instances. A
  server run standalone, outside MagicTools' orchestration, also runs fleet's
  collector for itself, under a CSSA root of its own, so it has one socket or
  pipe and one `current.json` of its own, and its dashboard reads over a
  reader session exactly as MagicTools' `dash` does. The collector already
  takes its root from its engine and its endpoint from that root's instance
  directory (`fleet/cssa/collect/collect.go:173`, `:367-378`;
  `fleet/cssa/collect/discover.go:41-59`, `:102`). Which instance of a server
  runs its collector when several run at once is 0063's open row O25.
  *Amendment, 2026-12-30 (0063 row O25, owner ruling, verbatim: "First
  instance owns it (Recommended)"):* ruled. This rule applies per CSSA root:
  the first instance of a server to bind that server's primary endpoint runs
  its collector and writes that root's `current.json`; every later instance
  under the root is a secondary, runs a local engine only, and is never
  promoted. A MagicTools secondary's child gets no CSSA variables, so it is
  treated as any standalone instance: it runs its server's collector only as
  the first instance under that server's root. Where the per-root election
  runs ~~is 0063's open row O26~~ is ruled below.
  *Amendment, 2026-12-30 (0063 row O26, owner ruling, verbatim: "Lock inside collect.Start (Recommended)"):* fleet's collector elects per root.
  `collect.Start` takes a lock at the CSSA root, beside `current.json`, through `fleet/cssa/internal/lock`, before it
  binds, and holds it until `Shutdown`; the end of the process frees it too, and so does a `Start` that fails. A
  second `Start` under the same root returns the new exported error `collect.ErrRootOwned`, binds nothing, writes no
  run file and leaves `current.json` unchanged; its caller runs a local engine only. MagicTools' primary takes the
  lock uncontested. The test is `TestCollectStartRefusesSecondInstance` (0063's redesign PLAN, RD5 step 4), and the change and the new error are named
  in `fleet/CHANGELOG.md`.
* **Dashboard discovery** (review R17). The primary collector writes
  `<cssa-root>/current.json`, atomically (temporary file, sync, rename),
  holding `{instanceId, endpoint, readerCredentialPath,
  controlCredentialPath}`. A dashboard of the same user reads that pointer
  and then the credentials (re-check follow-up 7; row A22). A pointer whose
  instance is dead is ignored, and the dashboard reports the collector as
  unavailable.
* **Never a fallback.** An authentication or schema failure never falls back
  to UDP, MCP notifications, HFSC, tool-result telemetry, or an
  unauthenticated socket. The producer keeps local collection and reports
  `upstream: unavailable` (8).
* **Activation.**
  * Upstream export needs `ORCHESTRATOR_ENABLED: "1"` in the server's
    registry entry **and** a provisioned credential. Log forwarding follows
    from the same two for a server that speaks CSSA (owner rulings Q23 and
    Q28); it is never configured apart from them.
  * Local CSSA (the engine, ring, and local dashboard) is enabled by the
    server's own configuration, independently.
  * `MCP_ORCHESTRATOR_OWNED` authorizes nothing.

### 8. Delivery, ordering, and pressure

**The guarantee** is bounded best-effort delivery: acknowledged, with
duplicate suppression within one receiver generation. It is **not** durable
and not exactly-once.

* An acknowledgement means the batch was validated, appended, and applied to
  the materialized views. It does not mean `fsync`.
* A collector restart changes its generation and makes the boundary visible.

**Exporter** (`cssa/export`):

* It keeps a bounded outbox of unacknowledged batches, with deadlines,
  jittered exponential backoff (100 ms doubling to 30 s), and explicit
  retryable errors.
* It never re-sends accepted items because a different item was rejected.
* **A sent batch is immutable** until it is acknowledged or dropped (review
  R11). Immutability covers `records`, `firstSeq`, `gaps` and `catalogHash`:
  a replay carries the same records, with the same `seq` and content.
  `sentAt` is not covered. It is re-stamped on every send, as A.1 defines
  it, so a replay after a backoff is not read as skew (full review F3; rows
  D7, D10).
* A batch holds at most 256 records **and** at most the negotiated frame
  size minus a 4 KiB envelope reserve, whichever limit is reached first. The
  exporter closes a batch at either limit (review R49).
* **Invariant:** the outbox record count is at most the negotiated dedup
  window, checked at `auth`. A producer that cannot satisfy it shrinks its
  outbox (0038 G4). The outbox also has its own byte cap (Sizes).
* Order is per producer. Descriptors are published before samples.
* A catalog replay on reconnect is idempotent.

**Collector dedup.**

* The collector keeps, per **(managed server, `instanceId`, channel)**
  within a receiver generation, `seq → SHA-256(canonical record)` for the
  last 8,192 sequence numbers (full review F5; row D15). A respawned child
  has a new `instanceId`, so its `seq`, which restarts, lands in a new window
  and is never `too_old` or a conflict against the old instance's. An
  instance's windows are freed when its credential is revoked. The window is
  bounded by count only, about 0.5 MiB per instance and channel, and never
  stores record content (review R14).
* The hash is over each record, never over the frame: the RFC 8785 form of
  the wire record as received, after ingress redaction and before the
  collector stamps the stored members (A.2). A replay with a re-stamped
  `sentAt` therefore hashes the same.
* A replayed `seq` with an identical hash is a duplicate; the same `seq` with
  a different hash is rejected as invalid.
* Records below the window's low watermark are rejected as `too_old`, never
  re-accepted blindly.
* Gaps are reported, never read as delivery. Each gap carries a reason:
  `superseded` (coalesced before sending, below), `shed`, `rejected`,
  `evicted` (section 9), or `unknown`. Only `unknown` is presented as
  possible loss.
* **Who reports a gap's reason** (row W13). Only the producer knows why it
  never sent a `seq`, so it reports `superseded` and `shed` ranges in the
  `gaps` member of its next `cssa.export` or `cssa.logs.append` on that
  channel (Appendix A.4), once per range. The collector stores each range
  with that reason. It adds `rejected` and `evicted` itself. A missing `seq`
  that nobody reported is `unknown`. On the log channel, a shed with no later
  batch to carry it is reported by a gaps-only `cssa.logs.append` (section 6;
  row W15).
* **Gap report edges** (full review F23; delta check D-1; row W17).
  * A reported range must lie wholly below the batch's bound and must not
    include any `seq` carried in the same batch. The bound is the highest
    `seq` the batch carries; in a gaps-only `cssa.logs.append`, which carries
    none, it is the batch's `firstSeq`, the producer's next unsent `seq`. A
    range that reaches the bound or lies above it, or that includes a `seq`
    of the same batch, is 3005. So a default-channel batch may report a
    coalesced `seq` that lies between its own records (row D10), and on the
    log channel, whose batches are contiguous, every range ends below
    `firstSeq`.
  * Numbers in a range that the collector already accepted in an earlier
    batch keep their records; the report is ignored for those numbers and
    counted, never refused.
  * A range reported again is ignored.
  * A batch dropped from the outbox after it was sent may have been
    accepted. The producer reports as `shed` only the numbers never
    acknowledged; for any of those the collector accepted after all, the
    rule above keeps the records.
  * A range the collector first marked `unknown` (for example from a
    heartbeat's `seqHighWater`) is re-labelled with the reason of a later
    report that names it.

**Liveness** (0038 G3; review R21).

* `hello` declares `expectedIntervalSeconds`, from 2 to 30.
* When idle, the exporter heartbeats at the declared interval on its
  default session, so an idle source never goes stale. A log session never
  heartbeats: its `heartbeatSeconds` is 0, and a heartbeat on it closes the
  connection (A.9 step 6; full review F4; row W14). Its export cadence (1 s) may be shorter than the
  interval, never longer. *Record pass 28, 2026-12-23 (row D22):* idle means no request in flight; while
  one is, the exporter neither heartbeats nor waits for the heartbeat's time, and a heartbeat already
  due when the reply comes is sent then.
* A source is **stale** after three missed intervals. Its last-known state is
  kept with a badge, never turned into a zero.

**Clock skew** (0038 G6; review R10). Every `cssa.export` and
`cssa.heartbeat` carries the producer's `sentAt`. The collector compares
`sentAt` with its receive time. Beyond 5 seconds, every record of that batch
is flagged as skewed (the stored member `skewed`, Appendix A.2) and placed by receive time, and the original timestamps
are kept untouched, as 0038 G6 specifies. Other records are placed by their
own `time`. The one refinement of G6 is the comparison point: G6 compares each
record's `time`, and this compares the batch's `sentAt`. That stops a
replayed outbox, whose records are old by design, from being misread as skew.
The owner accepted the refinement on 2026-12-12.

The per-record `skewed` member is fixed when the record is stored. A
source's status also carries `Skewed` (A.7, `query.SourceStatus`): `true`
while the latest `cssa.export`, `cssa.logs.append` or `cssa.heartbeat`
received from that source, on either channel, had a `sentAt` more than 5 s
from its receive time, and `false` once a later one is within 5 s. It
reports the source's clock now, and never changes a stored record (row
D14).

**Late samples** (0038 G4). A metric sample whose `time` falls in a window
bucket closed more than one bucket width ago is not placed. It is counted in
`cssa.late_samples` and the bucket stays closed. For cumulative sums and
histograms the next accepted sample still carries the total, so a late
sample costs resolution, never the total. Logs, events and spans go to the
ring, not to windows, and are never late.

**Pressure policy**, in order (0038 C4):

| Condition | Treatment |
| :--- | :--- |
| Cumulative metric pending per series | Coalesce, before sending only: the latest total replaces queued ones, and the replaced `seq` numbers are reported as `superseded`. A sent batch is never rewritten |
| Latest entity state | Replace the queued older revision, before sending only, with the same `superseded` report |
| Logs, events, spans | A bounded queue with reservations. ERROR and FATAL have a reserved share. Drops are counted per kind and severity |
| Control and catalog traffic | A separate small budget, so a log storm cannot starve recovery |
| Above the high-water mark | First lower DEBUG admission, then lower the export frequency, then shed. Each step emits a `cssa.policy.changed` event, and the policy is restored after recovery. How the DEBUG step composes with a log-level dial is below (Q26). *Record pass 25, 2026-12-22 (owner ruling, verbatim: "Floor in logs.Handler"; rows P9 to P12):* the DEBUG step is applied in `logs.Handler`, where log records are made, so a record it drops never takes a `seq` and needs no gap reason (P9); the exporter sets it from its log lane's queue (P9). ~~The high-water mark and the recovery point (P11) and the export-frequency step (P12) are open~~ *Same day (owner ruling, verbatim: "75% high water, recover below 50% (Recommended)"):* each lane's high water is 75 % of its 4,096-record queue and its recovery below 50 % (P11); the log lane raises the floor to INFO, the default lane doubles its 1 s export cadence up to 30 s (P12), and shedding stays the queue's own. *Record pass 26, 2026-12-23 (owner ruling, verbatim: "export.New registers it (Recommended)"; rows P11, P13):* `export.New` registers the event's schema; before 0047's LV1 its `admissionFloor` is `info`; `shedding` means the lane's queue is full; its `exportIntervalSeconds` is the default lane's. *Record pass 28, 2026-12-23 (owner ruling, verbatim: "No reserve on the default lane (Recommended)"; row P14):* in the exporter, the reserved share for ERROR and FATAL is the log lane's only, the one lane that carries them; the default lane's queue has no reserve and sheds only when full (4,096) |
| One noisy source (collector) | Per-source byte, record, series, and entity budgets, with fair round-robin ingress |
| Slow reader | Bounded pages. A lagging subscription is told to re-snapshot, and producers never block |
| Collector unavailable | Local collection continues; bounded retry; `upstream: unavailable` and the last-success time are exposed |

**Pressure and the log-level dial** (owner ruling **Q26**, 2026-12-13; full
review F22; row P2). Both set a producer's log admission floor. Pressure
wins while it lasts:

* The floor in force is the quieter of the level floor and the pressure
  floor. The level floor is the dial's floor while a dial is in force, and
  the configured floor otherwise (0047). The pressure floor exists only
  while the "lower DEBUG admission" step holds, and is `INFO`.
* The dial stays recorded under pressure: its level and its TTL are
  unchanged, and its TTL keeps running.
* Each `cssa.policy.changed` event reports the floor in force in its
  `admissionFloor` (A.8).
* On recovery the pressure floor is removed, and the floor in force returns
  to whatever dial or configured floor is in force then. A dial that ended
  during the pressure is not brought back.
* The producer's reply to `cssa.logs.setLevel` carries `admissionFloor`, the
  floor in force, beside `minSeverity`, the dial's floor. That DTO is
  0047's (Appendix A.2).
* *Record pass 25, 2026-12-22 (owner ruling, verbatim: "Floor in logs.Handler"; rows P9, P10):* the floor in force is
  computed in `logs.Handler`. The pressure floor is held by the engine (`core.AdmissionFloor`, one per engine) and set
  by the exporter; the handler reads it on every record. Until 0047's LV1, the level floor is the handler's own
  `HandlerOptions.Level`; LV1 adds the configured floor (`LogExportOptions.InitialFloor`) and the dial to the same
  engine-held state (P10).

**Accounting ownership** (0038 F5).

* CSSA is never the authoritative path for quotas, approvals, or tool
  success. Existing synchronous ledgers stay authoritative, and CSSA exports
  their measurements (0038).
* Dropped telemetry never changes application behaviour (row D9).
* **The token breaker reads the LLM pool's ledger** (owner ruling **Q6**,
  option L1; review R3).
  * The pool is the physical caller for shared LLM spend, and it meters each
    call synchronously, per server and in total (report F3). The breaker
    reads the pool's total, including the persisted quota. That is the owner's
    2026-12-10 ruling, 0025 B6: one ledger, including backplane spend.
  * The `token_spend` text carrier is retired. No producer has ever sent a
    non-zero value (report F1), so the breaker counted nothing downstream.
  * A sub-server's calls to its own provider keys, outside the pool, are not
    the shared budget. They are CSSA telemetry, `llm.tokens` with
    `provenance`, never a breaker input.
  * Because the breaker no longer depends on anything a child reports,
    telemetry loss cannot change it (row D9).

### 9. Storage and the read API

**Root.** It is `hfsc.DefaultRoot`'s sibling: `<UserCacheDir>/<namespace>/cssa/instances/<id>/`,
with the same instance, lock, `VERSION`, and dead-instance rules as 0044
section 4. Each process owns its instance, and only that process writes its
stores. *Record pass 30, 2026-12-24 (owner ruling, verbatim: "Build lock; add ipc name setting (Recommended)"):* at
`042e3da` the engine made the instance directory and `VERSION` with no lock
(`fleet/cssa/engine.go:257-263`). CS2 part (b) builds the `LOCK` (rows A31 to
A34), in `fleet/cssa/internal/lock`; the janitor is CS3's (row A35).

**Three stores per engine** (0038):

1. **Record rings,** one per source **and channel** (`default` and `logs`,
   section 6). Locally that is the server's own pair; at the gateway, every
   source has its own pair (0038 C6; row W6). The two channels' `seq` ranges
   overlap, so they never share a ring.
   * **Ring position** (full review F1; row R12). Each ring has its own
     logical position, assigned by the ring's single writer at append,
     strictly increasing, and never reset within a receiver generation. A
     respawn, a new `instanceId`, or a captured stderr line takes the next
     position like any other record. `seq` stays a record member, with
     `instanceId`, for dedup and producer gaps only, and is never a
     position.
   * Records are kept in memory. Each ring record carries a format version,
     a length, its ring position, its `instanceId` (on a captured stderr
     line, only once known, section 5), its `seq` (never on a captured
     stderr line), a captured stderr line's child generation, the kind, the
     generation, and a
     **CRC32C** (`hash/crc32.Castagnoli`, corruption detection only), as
     0038 G6 specifies. The review questioned a checksum on a heap ring
     (R34). It is kept: it is 0038's choice, it catches encoder and
     slice-reuse defects, and it carries over unchanged if a mapped ring
     ever returns. Its test plants corruption through a test-only hook.
   * Wraps are explicit.
     *Record pass 14, 2026-12-21 (row R14):* a record larger than the
     partition it belongs to is refused at `Emit` with `ErrTooLarge` and
     takes no `seq`, so no sequence number goes missing without a gap.
   * Readers use **logical cursors**, never byte offsets. A cursor is opaque
     to callers: `<generation>.<ring>.<position>`, base64url-encoded, where
     `<ring>` names the source and the channel and `<position>` is the ring
     position above. A cursor taken before an instance boundary resumes
     after it, with no record repeated and the boundary reported (row R12).
     An overwritten cursor is `cursor_expired`, a restart is
     `generation_changed`, a bad checksum is `corrupt_record`, a record of a
     newer format is `unsupported`, and a ring that does not exist is
     `unavailable`. Each is one error code (Appendix A.5), never also a
     result flag (review R28).
   * **Reader gaps are in `(instanceId, seq)` terms** (full review F1).
     Every gap reason (`superseded`, `shed`, `rejected`, `evicted`,
     `unknown`) names producer sequence numbers of one instance, so a reader
     gap is `{instanceId, from, to, reason}`. An eviction across an instance
     boundary is reported as one gap per instance. Captured stderr lines
     have no `seq`, so their loss is counted, never a gap (section 5).
   * Each ring has an **error partition**, 10 % of its bytes, that only ERROR
     and FATAL records and panic captures may occupy (0038 H3).
2. **Latest state and catalog:** descriptors, manifests, current
   gauge and cumulative values, entity revisions, and last-seen times.
   * Entities expire, or are tombstoned.
   * *Record pass 14, 2026-12-21 (owner ruling "Key by (schemaId, entity)
     (Recommended)"; row S25):* an entity is keyed by its schema and its
     `entity` value together, so two schemas' entities of one value never
     meet.
   * At most 500 entities and 2,000 live series per source. Excess is
     rejected, and the overflow is counted.
     *Record pass 11, 2026-12-20 (owner ruling "Evict expired/tombstoned
     first (Recommended)"; row P8):* a new entity at the cap first evicts an
     expired or tombstoned entity, the oldest first; a live entity is never
     evicted; only with none to evict is the new one rejected and counted.
3. **Metric windows:** bounded time buckets (10 s buckets for 1 hour, then
   1 min buckets for 24 hours) holding reset-aware differences and merged
   histograms.
   * Rate needs two compatible samples and a positive interval; otherwise
     the result is "insufficient data", not zero.
   * Percentiles are never averaged, and cumulative samples are never summed.
   * **Memory is budgeted** (review R13). At the series cap, 1,800 buckets
     per series would need about 58 MB of sums, or about 547 MB of
     histograms, per source. So windows have their own byte budget: 16 MiB
     per source and 256 MiB in total at the gateway. A series gets a window
     only while the budget allows. Beyond it, the series keeps its latest
     value and its window reports `status: "unavailable"` with reason
     `window_budget`, counted. Histograms are charged at their real bucket
     size, so a source with many histogram series exhausts its budget sooner.
   * Quantiles are interpolated linearly within the bucket that holds the
     rank, as Prometheus' `histogram_quantile` does. A rank in the overflow
     bucket returns the last finite bound with `status: "lower_bound"`.

**Source lifecycle at the gateway** (review R12).

* Rings (with the channel) and source status are keyed by **managed
  server**, so a respawn
  continues the same ring and the same dashboard. Each new `instanceId` is
  marked in the ring as an instance boundary. Ring positions continue
  across the boundary, so cursors stay monotonic (full review F1).
* Series keys include the instance (0038 "Metrics and descriptors"). The
  series of an exited instance stay readable for one hour, then are evicted.
  Under budget pressure, exited instances' series are evicted first.
* A child stopped on purpose (idle sleep, `reload_servers`) is `stopped`, not
  `stale`. A child that exits without being stopped is `unavailable`.
* When the gateway's total ring cap is reached, the largest ring above its
  per-source share is trimmed first, oldest records first, and the trim is
  reported as a gap with reason `evicted`. The error partition is never
  trimmed for another source.
* **Collector restart.** MagicTools' `serve` process is the stdio parent of
  its children, so a collector **process** restart ends the children too.
  Then the children are respawned with new credentials, and there is nothing
  to replay. The replay case is an **in-process** restart of the collector
  (for example after a collector fault), which keeps the credential table,
  the listener and the endpoint (section 6), and starts a new receiver
  generation. Producers re-authenticate at the same endpoint, on Windows as
  on Linux and macOS, and replay their outbox, and readers see the generation
  boundary (row D5).

**Persistence** (review R22).

* Rings, state and windows are **volatile** in v1. The first draft also wrote
  a cold snapshot at `Shutdown` and loaded it at `Run`. That is withdrawn:
  each process has a new instance directory (0044 section 4), so the next
  process could not find the snapshot, and 0044's janitor deletes dead
  instance directories. 0038 named a cold snapshot only as an optional
  mechanism.
* Long-term history (for example Socratic's 30-day view) is a separate,
  bounded, schema-aware **history adapter**, specified in its own later
  record (owner ruling **Q2**). That record lands before Socratic Thinker's
  legacy history is removed, so the 30-day feature is never lost at cutover.

**Readers.**

* Local readers call `query.NewReader(engine)` in process.
* Out-of-process dashboards use `cssa.snapshot.get`, `cssa.records.read`,
  and `cssa.series.read` with the reader credential.
* No reader copies a whole ring.
* Snapshots are immutable and carry a watermark, the generation, `asOf`, a
  missing-source list, and per-source freshness.

**Sizes** (defaults, configurable):

| Item | Default |
| :--- | :--- |
| Local rings | 16 MiB per process, split evenly between its two channel rings |
| Gateway rings per source | 8 MiB per source, split evenly between its two channel rings, with a 128 MiB total cap |
| Error partition | 10 % of each ring |
| Wire frame | 256 KiB |
| Envelope reserve in a frame | 4 KiB |
| Export batch | 256 records or the frame minus the reserve, whichever comes first |
| Log or event record (encoded) | 16 KiB |
| Catalog put | 64 KiB per item; the frame minus the reserve in total |
| Producer outbox | 2 MiB and 4,096 records |
| Dedup window | 8,192 sequence numbers per instance and channel, stored as hashes; freed when the instance's credential is revoked |
| Live series per source | 2,000 |
| Window budget | 16 MiB per source; 256 MiB in total at the gateway |
| Entities per source | 500 |
| Exited instance's series | Kept 1 hour |
| Latest records (*record pass 36*, row S35) | 2 MiB per source; 32 MiB in total at the gateway, counted in the 128 MiB ring total |
| Idle session (rows A39, A40) | Reader 30 s; control 60 s (*record pass 36*) |
| Reader sessions per reader credential | 8 |
| Subscriptions per reader session | 16 |
| Concurrent handshakes at the collector | 16 pre-auth slots, then a queue of 64 in accept order; when the queue is full, the oldest queued connection is closed to admit the new one, so a stuck client cannot lock the endpoint; a queued connection is closed after 10 s without a slot (0038 H2 with 0044's evict-oldest; owner ruling Q14; crypto review K10) |
| Producer reconnects | 10 admitted sessions per credential in a sliding 60 s window across both profiles, then `busy` with `retryAfterMs`; a refused attempt is not counted and evicts nothing (crypto review K4) |
| Runtime sampler | 2 s |
| Export cadence | 1 s |
| Idle heartbeat | Every `expectedIntervalSeconds` (default 10 s) |
| Log batch | 256 records, 64 KiB encoded, or 200 ms, whichever comes first; ERROR and FATAL flush at once |
| Log appends in flight | 4 per log session |
| Control sessions | 2 per control credential, held by dashboard processes only (owner ruling Q13; K15) |
| Dial levels and TTLs | Decided in 0047 sections 4–6 |
| Fleet-log sink write deadline, relay reply deadline | Decided in 0047 sections 9 and 10 (row V34 there) |
| Outcome signal | 1 KiB encoded |
| Expensive collectors | 15 s, cached, with last success and error |

These are the 0038 candidates, fixed as defaults. P8 benchmarks may amend
them, but only by amendment.

### 10. Collection rules

* **One sampler per engine.** `runtimemetrics` samples heap, resident
  memory, goroutines, GC, and process CPU time on its own schedule, through
  observable instruments. The number of dashboards never changes collection.
  Heap, RSS, host CPU, and process CPU are separate descriptors (0038
  inventory). *Record pass 13, 2026-12-20 (row C5; owner ruling
  "ObserveUnavailable, gauges only (Recommended)"):* an unsupported or not-yet-ready figure
  is observed with `ObserveUnavailable`; a second `Register` on one engine is
  `ErrConflict`. Each descriptor is its own observable instrument on one
  meter of scope `cssa.runtime`, so one figure's failure is that figure's
  `collector_error` alone (row C2).
* **What each OS can supply** (review R36; 0038: "unsupported RSS stays
  unavailable"). With the standard library and x/sys only:
  * Linux reads resident memory and host CPU from `/proc`;
  * macOS has no `task_info` or `host_statistics` in x/sys, so
    `process.memory.resident` and `host.cpu.utilization` report
    `status: "unavailable"`, reason `unsupported_os`;
  * Windows has `GetProcessTimes` but no `GetProcessMemoryInfo` or
    `GetSystemTimes` in x/sys, so the same two report unavailable there;
  * process CPU time comes from `syscall.Getrusage` on Linux and macOS and
    `GetProcessTimes` on Windows.

  Supplying the missing two needs a later amendment that names a dependency
  or a small `syscall` binding.

  *Record pass 20, 2026-12-22 (rows C3, C6, C7, C8; owner rulings "Use
  gopsutil in fleet (Recommended)", "Opt-in host CPU sub-package
  (Recommended)", "Rewrite with runtime/metrics" and "Turn it on
  everywhere"): the list above is superseded.* `runtimemetrics` reads no
  `/proc` file. Its memory figure is `runtime.go.memory.used`, from
  `runtime/metrics`, on every OS; "RSS" in the first bullet is now that
  figure, which is not the resident set size. Host CPU moves to the opt-in
  `runtimemetrics/hostcpu`, which reads it through gopsutil on Linux, macOS
  and Windows and reports it `unavailable`, `unsupported_os`, on any other
  GOOS. Process CPU time is unchanged.
* **Expensive collectors are cached** (storage size, document counts, TTL
  horizons). They report their last success time and error, and reads are
  side-effect-free.
* **No business database reads from rendering.** A dashboard reads the
  engine's projections, never a copy of the business database (0038
  MagicDev finding).

### 11. Dashboards

**Standard panels.** Every adopted source gets them from its descriptors:
process and runtime; requests, errors, and latency; connections; logs; and
CSSA health.

**Manifests.** A server's catalog may include **manifests** (Appendix A.6):

* a dashboard ID, a title, and panels with stable IDs;
* each panel is a discriminated union of view and query: `timeseries`
  (`rate`, `increase`, or `value` over descriptor windows), `stat`,
  `histogram` (with merged quantiles), `stateTable`, and `logs` (a severity
  floor and a limit);
* allowlisted filters and `groupBy` dimensions from the descriptor;
* bounded windows (10 s to 24 h);
* **derived series** (an error rate, availability, a success ratio), defined
  once from standard descriptors and computed by the engine (0038 C2). Their
  exact expressions are in Appendix A.8.

**Validation and safety.**

* Each manifest is validated at `catalog.put`: references, compatible
  transforms (`rate` on a gauge or on state is rejected), dimension
  combinations, and result cardinality.
* A manifest's scope is its authenticated source. It cannot read another
  source, run scripts, templates, SQL, or PromQL, load plugins, fetch URLs,
  or render HTML.
* All text is escaped at the presentation layer, including terminal control
  sequences.
* Stale, partial, unavailable, and "not adopted" are explicit badges. Absent
  data is never a green zero.

**Renderers** live outside `fleet/cssa`. MagicTools' TUI dashboard is the
first, reading through the read API. It replaces the mmap and UDP readers
(13).

*Note, 2026-12-30 (0063 row O21, owner ruling, verbatim: "we will build a
shared package based on the go-tui-lib work"; its home, verbatim: "In the
fleet module (Recommended)"):* one exception to "Renderers live outside
`fleet/cssa`". A shared public terminal-UI package under `fleet/cssa`, built
on go-tui-lib by
[0063-PLAN-redesign-the-dashboards-on-cssa-channels.md](0063-PLAN-redesign-the-dashboards-on-cssa-channels.md)
(phase RT), renders manifests and standard panels for MagicTools' `dash` and
for every standalone server's dashboard. Every other renderer stays outside
`fleet/cssa`, and `fleet/cssa/dashboard` itself still renders nothing; its
`doc.go:11-12` sentence is updated when RT lands. go-tui-lib enters the fleet
module only through a MADR naming it, which amends row X3's gate for that
package alone (0063 O21).

### 12. Lifecycle and shutdown ordering

`Run` starts the samplers, the sweepers, and the exporter (*record pass 24, 2026-12-22:* the one a host attached
through `export.New`, section 2; an engine with none exports nothing). `Shutdown(ctx)` is
**engine-owned and ordered**, with a deadline at each step (0038 "Shutdown
ordering invariant"):

1. Run the registered **dependent flushers**, such as the HFSC observer
   adapter and the Recall client, registered with `Engine.OnShutdown`.
   Admission stays **open** during this step, so their teardown telemetry is
   captured (0038 "Shutdown ordering invariant"; review R7). They run in
   LIFO order, each under its own deadline: the smaller of 2 s and the time
   left in `ctx`. A flusher that times out is reported and skipped.
2. Stop admission for callers. Late `Emit` calls return `ErrClosed` and are
   counted. CSSA's own diagnostics (the exporters', the sinks' and the
   engine's records about themselves) bypass this gate until step 3
   completes, each counted, as 0038's invariant requires of "exporter
   drains" (full review F2; row X2).
3. Drain and close both exporters, the log channel last so that the
   telemetry exporter's own shutdown logs are sent, reporting the unsent
   counts. The log exporter's own drain records reach the local sinks only,
   because nothing remains to send them upstream.
4. Close the sinks: file, stderr, and host sinks.
5. Join every worker.

A test fails if a dependent component logs after its sink has closed, or if
a flusher's log is rejected. `Close` is idempotent, and `Close` uses
`Options.CloseTimeout`, so flushers get time.

### 13. Trace propagation, tool-call signals, and HFSC

* **Trace context across MCP** (0038 G1; review R5).
  * The gateway writes W3C Trace Context into the outbound tools/call
    **params `_meta`**, using go-mcp-lib's `CallToolWithParams` and
    `RequestMetaObject.Additional`, the same seam as HFSC grants (0044 A1),
    built from 0044's outbound allowlist.
  * **The keys are unprefixed `traceparent` and `tracestate`**, as MCP
    SEP-414 (Final) documents (owner ruling **Q8**). This replaces 0038 G1's
    "prefixed CSSA key" and the first draft's
    `io.github.maccavelli/traceparent`: SEP-414 warns that a namespaced
    `traceparent` "will break traces and log correlation" with other MCP
    tooling. 0044's outbound `_meta` allowlist gains these two keys.
    `baggage` is not sent in v1.
  * `tracestate` travels with `traceparent`, and the trace flags are kept
    (`traceFlags`, 2 hex, in Appendix A.2).
  * **Inbound continuation.** When the upstream client's own tools/call
    carries a valid `traceparent`, the gateway continues that trace, and its
    server span's parent is the upstream span. Otherwise it starts a new
    trace.
  * `cssamcp` extracts and validates the context. An invalid value starts a
    new trace and never fails the call.
  * Spans carry `spanKind`: the gateway's inbound span is `server`, its
    proxied call is `client`, and the sub-server's tool span is `server`.
  * Records emitted under that context carry the trace. Session and operation
    IDs stay separate fields.
* **Tool-call signals** (review R24).
  * `cssamcp` installs its middleware with go-mcp-lib's `Server.Observation`,
    which "surrounds every user-visible operation" (its doc comment). The
    review reports that this includes rejections by the gate,
    authentication and admission, which `UseMiddleware` never sees; P0
    confirms it, because `protocol_error` outcomes depend on it. A host that already uses that slot composes with
    `cssamcp.Wrap(e, next)`, which records into the engine `e`. `cssamcp.Install` never replaces an
    installed observer: it returns go-mcp-lib's error.
  * It records `rpc.server.requests`, the `rpc.server.duration` histogram,
    and a completed `server` span per tool call, with a bounded outcome
    (`ok`, `tool_error`, `protocol_error`, or `cancelled`).
  * The gateway records the `rpc.client.*` equivalents itself from the
    result it received.
  * **The tool-outcome signal is typed `_meta`, version 2** (owner ruling
    **Q6**, option O1; Appendix A.10).
    * The gateway reads one result `_meta` member, the FA17 key
      `io.github.maccavelli/orchestratorSignal`, and decodes it into a closed
      struct with `encoding/json/v2`.
    * It **never parses or rewrites result content**. Today it JSON-decodes
      ~~and re-encodes every text block of every proxied result~~ every text
      block of every proxied result, and re-encodes the blocks that carried
      `__orchestrator_signal` (report F5; *record pass 2:* corrected,
      `proxy_postprocess_helpers.go:28-32,54-60`; follow-up F29 closed).
    * The value is `{v: 2, outcome, reason?, category?, inferred?}`:
      * `outcome` is `ok`, `empty`, `partial` or `degraded`;
      * `isError` stays the only failure bit, as MCP defines it (report S3);
      * a tool declares its outcome with `orchestrator.SetOutcome`;
      * the phrase heuristic of `orchestrator.Classify` remains only as the
        producer's default when a tool declares nothing, and its value then
        carries `inferred: true`.
    * The decoded value feeds `Store.UpdateToolMetrics` and the `outcome`
      dimension of the gateway's `rpc.client.*` metrics, so routing
      intelligence and telemetry read one typed source.
    * CSSA stays non-authoritative: routing reads the decoded value, not a
      CSSA record.
    * An absent signal means `ok` when `isError` is false. An unknown `v`,
      a value over 1 KiB, or a malformed one is ignored and counted, never
      fatal.
    * **Servers that have not adopted version 2** (owner ruling **Q27**,
      2026-12-13; full review F21; rows T7, T9). Two kinds exist today. A
      server still on mcplib emits the text form and no `_meta`. A server
      already on go-mcp-lib emits version 1 in `_meta`, the
      `{success, confidence, intent_context, category}` value that
      go-mcp-lib's `orchestrator.Middleware` writes with no `v` member, and
      no text form (grounding). The gateway keeps the text parse for every
      server that has not adopted version 2, exactly as for servers not yet
      moved, and stops it at that server's adoption; the parse code is
      deleted with the last one. That is 0038 step 7's removal of
      content-signal aggregation, done per server. A version 1 `_meta` value
      is ignored and counted. A server that sends only version 1 `_meta`
      and no text therefore loses its soft-failure signal until it adopts
      version 2, the cost the owner's chosen option states (row Q27).
    * `orchestrator.Owned` stays.
* **LLM usage.** `HFSC_LLM_TRACE` is retired. The physical caller records
  `llm.requests`, `llm.request.duration`, and `llm.tokens` with
  `{provider, model, outcome, direction, provenance: reported|estimated}`.
  A sub-server calling MagicTools' shared pool records a client span, not a
  second token charge.
  * **Attribution** (owner ruling **Q6**, option A1). When the gateway spawns
    a child, it mints a per-spawn LLM credential beside the CSSA producer
    credential. It travels in the existing `MCP_LLM_TOKEN`, beside
    `MCP_LLM_ADDR` (owner ruling **Q17**): the variable keeps its name and
    is now minted per spawn and revoked when the child exits, so a
    sub-server reads it as it does today. As today, a child gets it only
    while the backplane is enabled. The process-wide token is retired (owner
    ruling **Q25**, 2026-12-13; full review F20; row T10): the pool accepts
    only per-spawn credentials, and the auth file keeps `llm_port` for
    diagnostics and no longer carries `llm_token`. No non-test Go code in
    this repository reads the auth file's `llm_token` (search of non-test Go
    files at `2f795ed`, 2026-12-13).
    The pool attributes spend, and
    enforces its
    per-server threshold, by the managed server bound to the credential,
    never by the request's `server_name`, which becomes a claim. The pool
    API is MagicTools' own (`internal/llm`), so the change lands in
    MagicTools alone.
  * MCP sampling, including sampling carried by multi-round-trip input
    requests, is not used. MCP 2026-07-28 deprecates it and tells
    implementations to integrate with provider APIs directly, which is what
    the pool does.
  * Dimension values are bounded (review R42). `model` keeps the first 32
    distinct values per source and maps the rest to `other`, counted.
    `attempt` is `1` to `5`, or `6+`.
* **HFSC.** HFSC's `hfsc.Options.Observer` events (0044 section 13) map to
  CSSA through `fleet/cssa/hfsccssa` (`artifact.transfer.*` metrics and
  events). No digest, URI, name, or byte becomes a CSSA value. CSSA never
  carries artifact bytes, and a log body over its cap is truncated, never
  turned into an artifact automatically.

### 14. Adoption and cutover

**Prerequisites** (review R16).

* `cssamcp` imports go-mcp-lib only. MagicTools runs go-sdk v1.6.1 and
  mcplib v1.4.1 today, and Recall, Socratic Thinker and MagicDev run go-sdk
  with mcplib. So each step that uses `cssamcp` waits for that server's move
  to go-mcp-lib: 0043 S2 and S4 for MagicTools, and each sibling's own
  runtime record for the others. *(Amended 2026-12-13, Q29: Recall,
  Socratic Thinker and MagicDev are not adopters of this work; their runtime
  records are their own.)*
  *Record pass 2, 2026-12-15 (rows Y5, Y7):* S2, a new go-mcp-lib core tag,
  is go-mcp-lib's own record, and whether HFSC waits for it is 0044's row F7
  ~~(open)~~ (*record pass 3:* ruled, HFSC's P5 waits for core `v0.2.0`).
  `cssamcp` does not: everything it calls exists at `v0.1.0`
  (`Server.Observation`, `UseMiddleware`, result `_meta`), so it builds on
  whatever core tag `fleet/go.mod` requires. S4, MagicTools' runtime
  migration, has no record yet; steps 2 and 3 wait for it. *Record pass 3
  (row K1):* S4 is one change that also carries 0044's P6, so steps 2 and 3
  wait for P6, for 0044's P5 before it, and so for go-mcp-lib's `v0.2.0`
  record (0044 F7), which is not yet written.
* Step 1 builds inside the fleet module and can land before S4. Every
  MagicTools step that imports fleet (the engine part of step 2, step 3's
  collector, and the rest) lands together with or after S4: the root
  module's requirement on fleet lands in the same change as S4, which
  removes go-sdk from the binary, so requiring fleet never raises go-sdk on
  its own (owner ruling, 2026-12-13; 0044 row P12).
  **Amended 2026-12-13 (go-sdk premise; More Information):** S4 does not
  remove go-sdk from the binary. It removes MagicTools' direct go-sdk
  imports; go-sdk arrives through go-mcp-lib, which keeps it permanently.
  The order above stands: requiring fleet still lands with S4, so no go-sdk
  raise ships on its own. The gate is 0044 P12's, as amended there
  (`TestNoDirectGoSDKImports`).
  *Record pass 2, 2026-12-15 (row Y5):* how the root module requires the
  fleet module, a published tag, a root-only `replace => ./fleet`, or a
  pseudo-version, is 0044's row F5, ~~open~~ (*record pass 3:* ruled
  2026-12-15, the root-only `replace` with a tag gate at release). This
  record does not decide it again: whichever is ruled, the S4 record applies it once, and amends 0048's
  case `root-not-requiring-fleet` (B3) to assert it, whichever engine's
  MagicTools step comes first. The fleet half of the go-sdk gate already runs
  (`no-direct-go-sdk`); the root half waits for S4 (0044 row I4). *Record
  pass 3 (row K1):* HFSC's comes first: the S4 change carries 0044's P6
  with the root `require` and `replace`, and this record's step 2 (CS4)
  follows it.
* After S4, MagicTools' client has no `notifications/message` handler (go-mcp-lib
  0016 FA14, FA44). The `HFSC_LLM_TRACE` receiver therefore ends at
  MagicTools' S4, not at each sibling's cutover, and any sibling still
  emitting it must cut over first or lose that signal. FA43 likewise forbids
  a server `notifications/message` sender, so sub-server logs travel only on
  the CSSA log channel (Q10). *Record pass 2, 2026-12-15 (row Y9):* this
  record owns the receiver, its 50-entry ring and the `hfsc_trace` documents
  it writes, as 0044's row U1 says; all of them end in the step that lands
  with S4. After Q29 and the duckduckgo hold no sibling's cutover is in this
  record's PLAN, so O7's ordering clause is met by checking, in phase CS0,
  that no sibling emits the prefix. *Record pass 3 (rows K1, Y9):* step 2
  no longer lands inside the S4 change but after it. The S4 change deletes
  the go-sdk log handler (`lifecycle.go:292-308`) once, and with it
  `handleLLMTrace` (`:824`), its only caller gone, which was the ring's only
  writer and the only call of `db.FlushHFSCTrace` (`:854`). The ring and its
  `self_check` view, `FlushHFSCTrace`, the document type, its mapping and
  prune entry, and the stored documents go in step 2 (CS4); between the two
  the ring has no writer and reads empty.
* The typed outcome signal (Q6, O1) needs a change to `fleet/orchestrator`:
  `SetOutcome`, the version 2 value, and a coordinated note on go-mcp-lib
  0016 FA17. It is built in this repository after 0043 moves `fleet` here,
  and never in go-mcp-lib (owner ruling **Q27**, 2026-12-13: "the /fleet
  extensions need to be migrated to mcp-server-magictools before having
  work done in it"). *Record pass 2, 2026-12-15:* the precondition is met
  (0048). The change edits `fleet/orchestrator/orchestrator.go` (`Inject`
  `:77-94`, `Middleware` `:104-126`) and ships in this record's tag (row Y6),
  whose CHANGELOG entry states that `Middleware` now writes version 2. The
  coordinated note is no longer a go-mcp-lib edit: go-mcp-lib 0016's move
  table already hands FA17 to this repository (`0016-MADR-…:591`), so
  Appendix A.10 here is FA17's home; whether 0016 also points at A.10 is
  go-mcp-lib's own choice.
* Per-spawn LLM credentials (Q6, A1) change MagicTools' `internal/llm` pool
  and its spawn code only. Sub-servers keep reading `MCP_LLM_TOKEN` (Q17),
  so every child spawned while the backplane is enabled gets a per-spawn
  token at once, with no per-server step; the process-wide token is retired
  at the same step (Q25).
* MagicTools' tool changes for log-level control (`analyze_system_logs`'
  `setLevel`, and `update_config`'s level keys as agent dials) are 0047's,
  and land with the collector's dial function at step 3, which they call
  (full review F24). Until then `update_config` keeps today's behaviour.
* Every adopter needs Go 1.27 (section 2). *(Record pass 2: its `go` line
  must be at least the fleet module's, `go 1.27.5`; duckduckgo's is
  `1.27.0`.)*

**Order.**

1. **Fleet foundation:** ~~0043 S1, then phase PS of HFSC's PLAN~~ phase PS
   of HFSC's PLAN (*record pass 2:* S1 is done, 0048), its first
   build phase after the fleet move, which builds the shared `internal/ipc`, `frame`, and
   `handshake` packages (0044 section 15; section 2, "Shared primitives").
   This record's steps wait for that phase and build none of the three.
   *Record pass 2:* only the parts of this record that open a connection
   wait for PS (the exporter and the collector, phase CS2 of the outline in
   More Information); the engine, its stores, `logs`, `redact`, `metric`,
   `query` and `dashboard` need the move only, and may be built beside PS
   and 0044's P1 to P4. All of it ships in this record's tag (row Y6).
2. **MagicTools self-adoption** (*record pass 2:* ~~lands with S4~~, by 0044
   row F5's mechanism, row Y5; 0025's Phase 6 as row J1 rules, J2; the
   inventory as rows I1 to I3 say; the `HFSC_LLM_TRACE` receiver and the
   `hfsc_trace` documents retired, row Y9; *record pass 3, row K1:* lands
   with or after P6, that is after the one S4 change that carries 0044's P6;
   J1 is ruled, so 0025's PLAN runs Phase 6 and this step verifies it, J2;
   MagicTools wires `hfsccssa` onto its `hfsc.Store`'s `Observer`, so the
   CSSA dashboard shows `artifact.transfer.*` where 0044 U3 removed the HFSC
   cards):
   * all host logging through `logs.Handler`;
   * instruments and spans;
   * *record pass 20, 2026-12-22 (row O8):* the runtime sampler, through both
     `runtimemetrics.Register` and `hostcpu.Register`, so the engine keeps
     `host.cpu.utilization`;
   * the read API and the TUI dashboard on the engine;
   * 0025 PLAN Phase 6 executes (the dispatcher and `cssa_sync` are deleted,
     not revived);
   * a **measurement inventory** (review R17; row O4). Every field of the
     snapshot and of `self_check`, including the counters and series that
     0025 PLAN Phases 7 and 8 wire (E1–E8), maps to a CSSA descriptor or
     to a deliberate, recorded retirement. `cssa_offload` and `cssa_hash`
     are renamed or retired there, so "CSSA" names only this engine (review
     R26);
   * the `proxy` processes: each runs a local engine with no exporter in
     v1, because the service does not spawn them and so mints them no
     credential. Their relay samples (0025 Phase 8) stay on their current
     path until a later amendment gives proxy processes a credential, and
     the inventory records that.
3. **MagicTools collector** (*record pass 2:* after step 2, so after S4;
   0047's PLAN lands here, and the breaker change of Q6 meets 0025's Phase 12
   as row J1 rules; *record pass 3:* J1 ruled, this record supersedes 0025's
   Phases 12 and 13, so the breaker change is Q6 L1's here, T5; the
   collector's primary-only rule, Q24, depends on 0044's boot reorder, L7,
   K1; the internal legacy goes here, Y10):
   * CSSA and LLM credentials minted at spawn, and the pool attributing by
     credential (Q6);
   * the breaker reading the pool's ledger (Q6);
   * ingress on both profiles, the log channel and the single-writer fleet
     log file (Q10), with legacy children moved to the legacy file (row
     L20); the dial and its audit, and 0047's tool changes that call the dial
     (0047; full review F24);
   * the collector on the primary instance only (Q24);
   * the gateway reading the typed outcome signal from `_meta`, with the text
     parse kept for every server that has not adopted version 2 (Q6, Q27);
   * per-source stores;
   * source dashboards;
   * an isolated test producer, never the live service.
4. **DuckDuckGo pilot** (*record pass 2, 2026-12-15, row Y8:* **held** by
   the owner, "hold the duckduckgo work"; out of this record's PLAN while the
   hold stands, and specified here for when it lifts. "The released module"
   below is now `github.com/maccavelli/mcp-server-magictools/fleet` at this
   record's tag or later, never go-mcp-lib's `fleet/v0.1.0`):
   * its logging goes through `logs.Handler`;
   * `cssamcp` middleware is added in the observation slot, and its tools
     declare their outcome through the version 2 `_meta` signal (Q6);
   * its logs move to the log channel (Q10);
   * runtime, search, and provider collectors, plus one manifest (0038
     "Pilot profile");
   * qualified standalone and orchestrated, against the released module.
5. ~~**Recall, then Socratic Thinker, then MagicDev** (owner ruling **Q4**),
   each under its own record pair in its own repository, with equivalence
   evidence before its legacy collector is removed.~~
   *(Struck 2026-12-13, owner ruling Q29: these three leave this record's
   adopter list; each adopts go-mcp-lib and fleet in its own record on its
   own timeline. The order of this record ends at step 4.)*
   * ~~Recall proves store and cold metrics.~~
   * ~~Socratic Thinker proves session state, and its turn waits for the
     history-adapter record (Q2). Its cumulative-summation bug is fixed by
     construction (cumulative sums are never summed) and pinned by a fixture.~~
   * ~~MagicDev proves the richest workflow and LLM panels.~~

*Record pass 2, 2026-12-15 (state of the order).* S1 is done (0048). PS has
not started; 0044 is `proposed` with no PLAN. S2 has not happened, and
`cssamcp` does not need it (row Y7). S4 has no record; steps 2 and 3 wait for
it ~~and for the owner's ruling on 0044's F5 (row Y5)~~. Step 4 is held (row Y8),
so this record's PLAN ends at step 3. Where each step falls against 0044's
phases is the outline in More Information, "Amendment 2026-12-15: record
pass 2".

*Record pass 3, 2026-12-15 (state of the order; rows K1, Y5, Y10).* 0044's
F5 is ruled. Steps 2 and 3 wait for the one S4 change (K1), which carries
0044's P6; so they also wait on 0044's P5 and P6, and through P5 on 0044's
F7, go-mcp-lib's core `v0.2.0` record, which is not yet written. Step 2 (CS4)
lands with or after P6, then step 3 (CS5). 0025's PLAN keeps Phases 6 to 8
and runs soon (J1); its Phase 6 is done before step 2 (J2). Step 3 deletes
the legacy internal to MagicTools; the legacy that faces sub-servers waits
for their adoptions (Y10).

*Record pass 6, 2026-12-17 (state of the order, re-read at `753abd4`).* No
row changes. go-mcp-lib's 0024 and 0025 are `accepted` and ~~unbuilt~~
*(record pass 7, 2026-12-18: 0024 is built through its Phase 2 and stopped
in Phase 3 at go-mcp-lib's `ee7a367`, untagged; 0025 is unbuilt)*; `v0.2.0`
is not tagged, so P5 and therefore steps 2 and 3 still wait. 0025's PLAN here
is `accepted`, and its execution record is still empty, so Phase 6 has not
run. 0044's P0 has run; ~~PS has not~~ *(record pass 7, 2026-12-18: PS
has run passes 1 and 2 on 2026-12-18 and has not exited; its code is
uncommitted)*. This record's PLAN is `accepted` and its
execution record is empty, so CS0 has not run. 0047's PLAN exists and is
`proposed`, not approved. ~~The S4 record is still unwritten.~~ *(Record
pass 7: the S4 record is written,
[0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md)
and its PLAN, both `proposed`, as rows Y5 and More Information already
say.)* Code citations
sampled at `753abd4` still match (`telemetry.go:54-57`, `lifecycle.go:292-308`,
`:771`, `:821-854`, `fleet/orchestrator/orchestrator.go:28,38-43,77-94,104-126`,
`fleet/diagnostics/tool.go:87`). `git diff --stat 8418c2a..753abd4` outside
`docs/` is `CLAUDE.md` only, from line 131.

**Tag** (*record pass 2*, row Y6). This record's fleet-side work, the
`fleet/cssa/...` packages, the `fleet/orchestrator` version 2 change and the
`fleet/diagnostics.RegisterTool` deprecation, together with 0047's fleet-side
DTOs and producer handling (*record pass 8:* and its public `collect` API,
row Y6), ships in one `fleet/v*` minor tag of its own,
never shared with 0044's: `fleet/v0.4.0` when 0044's `fleet/v0.3.0` (its row
F6) is already cut, otherwise `fleet/v0.3.0` (*K6, 2026-12-25:* ~~now `fleet/v0.5.0`, after 0044's `fleet/v0.4.0`~~) (*Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* one tag, `fleet/v0.4.0`, carries HFSC's G81 to G84 and CSSA; this amends K6 and "never shared with 0044's"), with 0048 AF7's mention, and
0044's tag becomes the next minor version, as F6 already allows. *Record
pass 3 (row K2):* its CHANGELOG entry lists any `fleet/hfsc/...` package in
the tagged tree as "unstable, unreleased", a check reads it, and the tag
tests take the tag as a parameter.

**Cutover** (0038 G5).

* Per server, finite: a server is on exactly one ingestion path at any time.
* The gateway keeps the legacy telemetry paths (UDP snapshots, `get_metrics`
  pulls, and `HFSC_LLM_TRACE` parsing until MagicTools' S4) only for servers
  not yet cut over. Each path is deleted in that server's cutover step.
  `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL` (Q10) are the exception: they
  go to every spawn until the last cutover, which deletes them (owner ruling
  Q28; section 6, "Legacy"). The content-signal parse (Q6) is kept per
  server until that server adopts version 2 of the `_meta` signal (Q27).
* An unmigrated server shows a "not adopted" badge.
* ~~The last cutover deletes the UDP server, the mmap ring, and the ring slog
  handler.~~ *Record pass 3 (owner ruling M4, row Y10):* step 3 (CS5)
  deletes the UDP server, the mmap ring, and the ring slog handler, the
  legacy internal to MagicTools, once its dashboard reads the read API (step
  2). The mmap ring also holds the bulk text that `interceptTier1Native`
  parks (grounding), so its deletion waits for 0044's P6 replacement of that
  path (review R17), which the S4 change has landed by then (K1).
* *Record pass 2, 2026-12-15:* with Recall, Socratic Thinker and MagicDev
  outside this record (Q29) and duckduckgo held (Y8), no orchestrated server
  other than MagicTools cuts over within this record's PLAN, so "the last
  cutover" (rows O3, O5, L20 and Q28's deletion of the legacy variables) is
  not reached by it. That is recorded, not decided: when the hold lifts, the
  amendment that restores step 4 also says where the last cutover lands
  (More Information, follow-up P2-1). *Record pass 3, 2026-12-15 (owner
  ruling M4, "Split the cutover (Recommended)"; row Y10):* decided. The
  legacy internal to MagicTools is deleted at step 3 (CS5), under O3's gate
  over that list: the UDP server, the ring slog handler, and the mmap ring.
  The legacy that faces sub-servers waits for the sub-server adoptions:
  `MCP_LOG_FILE`, `ORCHESTRATOR_LOG_LEVEL`, the
  `fleet/diagnostics.RegisterTool` deletion and Q28's legacy variables. That
  work is outside this PLAN while duckduckgo is held. Follow-up P2-1 is
  closed.

### State table

Every decided row names its test, except Q4, an ordering ruling that the
PLAN's phase order carries. The PLAN must first see each test fail on a
planted defect, in a scratch copy. Rows marked "review" were added or changed
by the 2026-12-12 fold. State-table IDs are separate from review finding IDs
(R1–R49, K1–K17) and vector names (C1–C3), and 0038's requirement numbers
are not used here: the record says "row" when it means a state-table row.

**Rows moved to 0047** (2026-12-12, owner ruling "Split out log-level
control"). Rows L16, L17, L18, Q3, Q13, Q15, Q16, Q18 and Q20, and row A15's
agent-dial case, are now in
[0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md):
L16 → V1, V2, V4, V13–V17, V19; L17 → V6–V10; L18 → V11; A15's agent-dial
case → V7; Q3 with Q10's option G3 → U1; Q13 → U2; Q15 → U3; Q16 → U4; Q18 →
U5; Q20 → U6. L16's "from another role" case is now in row A6. No other row
was renumbered, and the moved IDs are not reused: the next log row is L19.

**After the split** (2026-12-12). Row S18 is decided by owner ruling. The
gap fills among the re-check's follow-ups are rows A21, A22, W14, D14 and
L19 (owner ruling Q21). Row W15 is decided by owner ruling Q22.

**After the full review** (2026-12-12, folded 2026-12-13). New rows S19–S21,
W16, W17, A23, D15, R12, R13, L20 and T10, and amended rows S13, W12, W14,
A17, A22, D5, D10, P2, L1, L3, L7, L8, L14, L15, X2, T7 and T9, fold the
blocker F1 and the should-fix findings F2–F24. Rows Q23–Q27 record the
owner's rulings on OQ1–OQ5. Review finding IDs F1–F39 are separate from
state-table IDs.

**After the delta check** (2026-12-13). Amended rows W17, A17, L8, L14, L15,
L20, Q23 and Q27 fold its findings D-1, D-5 and D-6. Row Q28 records the
owner's ruling on how the gateway knows that a server is cut over. The delta
check's IDs D-1 to D-6 are separate from state-table IDs.

**Record pass 2** (2026-12-15). New rows Y1–Y9 (the fleet move, the tag, the
duckduckgo hold, the LLM-trace ownership), I1–I4 (0050-REPORT) and J1–J2
(0025's PLAN); the letters are new to this table and name rows only. Rows
X3, O2, O3, O5, O7 and Q29 are annotated, not rewritten. J1 is ~~**open**~~ (*record pass 3:* ruled); the
owner accepted the record on 2026-12-15. Each new decided row names
its plant in the test cell, as 0044's record pass 2 does; the earlier rows
keep the preamble's rule, that the PLAN first sees each test fail on a
planted defect, the defect being the negation of the row's outcome.

**Record pass 3** (2026-12-15). Row J1 is decided by the owner, its former
options struck in its cell. Rows O3, O5, L20 and Q28 are amended by row
Y10 (owner ruling M4); rows Y5, Y6, Y7, Y9, I3, T4, O2 and J2 are annotated.
New rows: Y10, and K1 to K4, a letter new to this table, carrying a
missing-case review's items M1, M2, M5 and M6 (review IDs, not rows). A test
cell that says "verified by" names the record whose change runs the check,
so the PLAN can map it; "the S4 record" is not yet written. No row is open.

**Record pass 5** (2026-12-15). New row L21 (`get_internal_logs`' members
and output bound, owner ruling "Keep args, cap at 256 KiB (Recommended)"),
placed after L20; the moved IDs L16 to L18 stay unused. It closes the
PLAN's follow-up 1. The owner's ruling on the PLAN's PR7 ("Stdlib
generator") changes no row; section 2 is annotated. No row is open.

**Record pass 7** (2026-12-18). No row is added. Row A19 is annotated: its
queue runs on 0044's PS packages, which build a non-zero queue by the
owner's ruling of 2026-12-18 (0044 row G10). No row is open.

**Record pass 8** (2026-12-18; pending the owner's re-approval). Row S13 is
amended by the owner's ruling on 0047's R6, "Add `pattern` to 0046's
profile": its earlier text is kept, struck where it no longer holds. New row
S22, **open**: how a `pattern` meets redaction. Row Y6 is amended (0047's
`collect` API in the CHANGELOG entry, and the read that checks it). The
amended S13 and Y6 and the open S22 bind once the owner re-approves this
pass; the rest of the record stays `accepted`.

**Record pass 9** (2026-12-19; the record is `proposed` until the owner
re-approves passes 8 and 9, before CS1). The owner's rulings on 0047's A.4
design study are rows Q30 (D1), Q31 (D4) and S24 (D6, with Q32). Row S22 is
decided by the owner. Row S13 is amended again, for the catalog dialect;
new row S23 holds the union rules. Rows S8, S17, X3 and Y6 are annotated.
Earlier text is kept, struck where it no longer holds.
*Record pass 9, delta check (2026-12-19), with 0047's:* row S13 gains dated
notes. Section 3's `maxLength` rule now exempts a string with `enum`, which
every `enum` member of A.8 and of 0047's A.4 lacked; S13 gains the case. Its
record pass 8 plant "a `pattern` matched as a substring" is struck, since
pass 9 makes substring matching the standard meaning, and its pass 9 plant
on `^[0-9a-f]{32}` says the member must allow more than 32 bytes, or no
value tells the patterns apart. No row changes status: 193 rows, 191
decided, 2 out of scope.

**Record pass 11** (2026-12-20; CS1's code review and pass 2). New row P8,
decided by the owner ("Evict expired/tombstoned first (Recommended)"): the
entity cap evicts expired and tombstoned entities before it refuses a new
one. Rows L2 and X2 are annotated with the cases the review found (state
entities and `scope.version` redacted; a sink abandoned at the `Shutdown`
deadline). A.7 gains a dated list of the exported names kept beyond it. 194
rows, 192 decided, 2 out of scope; no row is open.

**Record pass 13** (2026-12-20; CS1 pass 3, the three parallel units and their integration). New row C5,
decided by the owner ("ObserveUnavailable, gauges only (Recommended)"): an observable gauge reports a figure the platform cannot
supply, or has not computed yet, through `metric.Observer.ObserveUnavailable`, and a second
`runtimemetrics.Register` on one engine is `ErrConflict`. Row C3's test cell gains C5's plants. A.7 gains a dated
list of the units' exported names. 195 rows, 193 decided, 2 out of scope; no row is open.

**Record pass 14** (2026-12-21; CS1 pass 4, the CS1 code review's findings). Owner rulings "Blockers, seq, real bugs
(Recommended)" and "Key by (schemaId, entity) (Recommended)". New rows S25 (state keyed by schema and entity), R14 (a
record its ring cannot hold), X6 (a manifest validator that calls the engine) and X7 (a handler made after
`Shutdown`, from the second CS1 review, whose in-row findings also annotate S23 and L5). Rows S4, S8 and L2 are annotated:
duplicate schemas in one catalog and identical re-registration (S4); the stored record's optional `seq` and
`childGeneration` (S8); the non-lengthening replacement for every capped member, and parity with
`fleet/diagnostics.Redact` (L2). The owner's rulings on the second review's held items add rows L22 (typed
scope for `logs` handlers), B5 (`groupBy` only on declared dimensions) and B6 (`rate` and `increase` only over
monotonic sums), and a dated note on S23's pairwise live rule. 202 rows, 200 decided, 2 out of scope; no row is
open. A metric dimension value
that a descriptor's value enumeration allows and that redaction rewrites is not decided by this record; it is
pending the owner (the PLAN's "Phase CS1, pass 4" entry), not a row (decided by record pass 15, row L23).

**Record pass 15** (2026-12-21; CS1 pass 5). Two owner rulings on the items CS1 pass 4 left pending. "Parse refuses it
(Recommended)": new row S26 and a dated note on S13, a string member whose `pattern`'s shortest match is longer than its
`maxLength` is refused at `catalog.put`, with the bounded constructs listed in the row. "Map to a reserved \"redacted\"
value (Recommended)": new row L23 and a dated note on L2, a redacted value of a dimension that declares its values is stored
as `[REDACTED]`, which every allowlist implicitly accepts. 204 rows, 202 decided, 2 out of scope; no row is open.

**Record pass 16** (2026-12-21; CS1 pass 6). The owner's ruling "Fix it, then fuzz 1 hour (Recommended)" on the defect
CS1 pass 5's `FuzzCatalog` run found. Row S23's own text decides it: absent is a tag value (disjoint) that some variant
must admit for a tag the root does not require (covering), so the failing document is valid and the generator's plant
was wrong. New row S27 and a dated note on S23's test cell: removing such a tag is a tag-value vector judged by the
variant the tags select. 205 rows, 203 decided, 2 out of scope; no row is open.

**Record pass 17** (2026-12-21; CS1 pass 7). The owner's ruling "Refuse inner ^ or \$ (Recommended)" on the defect CS1
pass 6's `FuzzCatalog` hour found: `^$0$`, which no string matches. New row S28, and dated notes on S26 and on section
3's token list: `Parse` refuses an unescaped `^` or `$` outside a bracket class anywhere but the pattern's first and last
character, at `<member>/pattern` with 3005; escaped and in-class `^` and `$` stay literals. 206 rows, 204 decided, 2 out
of scope; no row is open.

**Record pass 18** (2026-12-22; CS1 pass 7's deviation 2). The owner's ruling "Record refuses them (Recommended)" on
the contradiction between section 3 and `Parse`. New row S29, and a dated note on section 3's token list and on its
row-S28 note: a negated bracket class is refused at `<member>/pattern` with 3005, as the code already does. 207 rows,
205 decided, 2 out of scope; no row is open.

**Record pass 20** (2026-12-22; 0010's guard failure in CS1's committed `runtimemetrics` and `boundary_test.go`). Five
owner rulings, quoted in the amendment at the end of this record. New rows C6 (the memory figure becomes
`runtime.go.memory.used`, from `runtime/metrics`), C7 (`runtimemetrics/hostcpu` and its `Register`), C8 (a host CPU
reading through gopsutil), X8 (no CSSA package but `hostcpu` links gopsutil, per GOOS) and O8 (MagicTools registers
`hostcpu` at section 14 step 2). Dated notes on C3, X1, X3, Y2 and Y4. 213 rows, 211 decided, 2 out of scope; no row is
open.

**Record pass 21** (2026-12-22; the review of record pass 20). New row C9 (owner ruling "Skip that sample
(Recommended)": a host CPU reading whose idle time went backwards while the total grew is `not_ready` and becomes the
baseline). Corrections: row X1's exception and `hostcpu`'s `doc.go` now state what `hostcpu` links on macOS (purego's
`fakecgo`, or `runtime/cgo` with `CGO_ENABLED=1`), which the `CGO_ENABLED=1` init survey missed, and that gopsutil's
`init` reads the CPU times twice, not once; C3's plant list gains the `errUnsupported` mapping. 214 rows, 212 decided, 2
out of scope; no row is open.

**Record pass 23** (2026-12-22; the independent review of the shared handshake contract that row A27 asked for). Owner
ruling, verbatim: "Accept all seven (Recommended)". Row A27 is decided ("independently re-derived"). New rows A28 (CSSA's
`Protocol` from one constructor; the collector refuses to start without every hook) and A29 (a credential that changes
between the hello and the auth; the cap admitted in one critical section). Row A24 gains `null` and a test that runs the
same hellos through the schema and the decoder; row A1 gains the label rule. The other cases are 0044's rows G37, G38
and G44 (its record pass 21). Record pass 22 left 218 rows: 215 decided, 2 out of scope, 1 open (A27). Now 220 rows:
218 decided, 2 out of scope; no row is open.

**Record pass 24** (2026-12-22; the import cycle the PLAN's CS2 part (a) pass 2 found). Owner ruling, verbatim: "Public
cssa/export package (Recommended)". Row X5 gains a dated note: the exporter is the public `fleet/cssa/export`, which
imports `cssa` and `wire`, and reaches the engine through the gated `(*Engine).AttachExporter`; section 2, section 12
and A.7 are amended to match. No row's outcome changes and no row is added: 220 rows, 218 decided, 2 out of scope; no
row is open.

**Record pass 25** (2026-12-22; the PLAN's CS2 part (a) pass 3 stopped on P2). Owner rulings, verbatim: "Floor in
logs.Handler" (P2's DEBUG step) and "Make them rows + tests (Recommended)" (three behaviours pass 3 built without a
row). New rows: P9 (the admission floor applied in `logs.Handler`, decided), P10 (the 0047 work that moves into CS2,
decided), P11 (the high-water mark and the recovery point, **open**), P12 (the export-frequency step, **open**), D16
(`Health.Upstream` is the default session's state, F34, decided), D17 (a non-integer `ExpectedInterval`, F39,
decided), D18 (`Health.LastExportSuccess` while only the log session acknowledges, **open**) and A30 (only one of the
endpoint and the credential, delta follow-up 4, decided). P2 gains a dated note. ~~228 rows: 223 decided, 2 out of
scope, 3 open (P11, P12, D18).~~ *Same day:* the owner ruled the three open rows, verbatim: "75% high water, recover
below 50% (Recommended)" (P11, P12) and "Default session only (Recommended)" (D18). 228 rows: 226 decided, 2 out of
scope; no row is open.

**Record pass 26** (2026-12-23; the PLAN's CS2 part (a) pass 4 stopped on P2, P11 and P12). Owner rulings, verbatim: "export.New registers it (Recommended)" (the missing case), "Fix the test (Recommended)" (W15's test) and "Handle checks both" (P9's wording; not the recommended option). New row: P13 (`export.New` registers `cssa.policy.changed`, decided). Amended: P11 (the event's fields), P2 (a dated note), P9 (a dated note; one test case and one plant added), L11 (its test changes) and W15 (a dated note on the test). 229 rows: 227 decided, 2 out of scope; no row is open.

**Record pass 27** (2026-12-23; a code review of the PLAN's CS2 part (a) pass 5 returned FIX REQUIRED). Owner rulings, verbatim: "Pass 6: fix both + tests (Recommended)" and "Pass error class through" (not the recommended option). New rows: D19 (no busy wait while a lane has no session, with the review's open question on the default lane's pressure while its session is down; decided), D20 (a catalog put bounded by the request deadline; decided), D21 (`connecting` set only for an installed session; decided), X9 (`Shutdown` returns by its context while a lane's sender is blocked; decided) and P14 (the default lane's full queue; **open**: the shedding ruling's premise does not hold, see the row). Amended: P11 and P12 (dated notes). 234 rows: 231 decided, 2 out of scope, 1 open (P14).

**Record pass 28** (2026-12-23; the PLAN's CS2 part (a) pass 6 stopped on P14 and found two more busy loops with a session up). Owner rulings, verbatim: "No reserve on the default lane (Recommended)" (P14) and "Rows + loop-count tests (Recommended)" (the two loops). P14 is decided: the default lane keeps no reserve and admits to 4,096, so P11's `shedding` means its queue is truly full; the earlier ruling "Pass error class through" is superseded for the default lane, because no default-channel record is error class. New rows: D22 (the heartbeat's wake with a request in flight; decided) and D23 (the log flush's wake with no outbox room; decided). Amended: P1, W13 and P11 (dated notes). 236 rows: 234 decided, 2 out of scope; no row is open.

**Record pass 29** (2026-12-23; the PLAN's CS2 part (a) pass 7's probe found a stall). Owner ruling, verbatim: "Shed it, counting the scope (Recommended)". New row: D24 (a log record that fits a batch alone but not with its scope is shed with a gap; decided). 237 rows: 235 decided, 2 out of scope; no row is open.

**Record pass 30** (2026-12-24; the PLAN's CS2 part (b) pass 1 stopped at step 0 on six cases). Owner rulings, verbatim: "Gated ingress method in cssa (Recommended)" (stop 1), "Build lock; add ipc name setting (Recommended)" (stops 3 and 4), "All three as recommended (Recommended)" (stops 2, 5 and 6) and "Record pass, then build all (Recommended)" (the order). New rows: S31 (the gated ingress, one code path with `Emit`), A31 to A34 (the instance `LOCK`: absent, held, stale, concurrent), A35 (the janitor, built in CS3) and D25 (the eviction run list bounded), all decided. Amended: S11 (the `*` series read), W3 (the test seam; its previous-release half vacuous until the second tag), A13 (dead means a free or absent `LOCK`) and D13 (`(*Ring).Trim`). The endpoint's names are 0044's rows G78 to G80. 244 rows: 242 decided, 2 out of scope; no row is open.

**Record pass 31** (2026-12-24; the missing-case review of CS2 part (b) after record pass 30 found three blockers, G1 to G3, five undecided cases, G4 to G8, a plant no probe loop catches reliably (A34's), four minor items and four choices left unconfirmed). Owner rulings, verbatim: "All three as recommended (Recommended)" (G1 to G3), "All three as recommended (Recommended)" (G4 to G6), "All as recommended (Recommended)" (G7, G8, A34's plant and the minor items) and "Confirm, count runs in the cap" (the choices). New rows: S32 (`(*Ingress).Stores` and the gateway reader), S33 (a `Checked` bound to its `Ingress`, stored once), A36 (`collect` waits for the `LOCK`), A37 (a failed probe open is live; a refused Windows remove left to the janitor), D26 (a source's stores kept an hour after `Close`; a respawn's new descriptor hash replaces the old) and D27 (run lists counted in the 128 MiB total), all decided. Amended: S11 (`value` under `*`; each source's current instance), S31 (gated on `callersClosed`; `*` and over-long names refused; 3008; safe for concurrent use), A31 (it waits, A36), A34 (Windows; the step hook), A35 (confirmed in CS3; the Windows leftover), D13 (D25's one exception; D27) and D25 (the cap evicts both partitions up to the dropped run). 0044's G80 reserves `hfsc` and `broker`. 250 rows: 248 decided, 2 out of scope; no row is open.

**Record pass 32** (2026-12-24; the owner's rulings on CS2 part (b) pass 2's stop, which built eleven units and left the collector unbuilt). Owner rulings, verbatim: "Two passes split by rows (Recommended)", "Add Stores.Manifests (Recommended)", "Accept both; amend the record (Recommended)" and "Code review, then commit (Recommended)". New row: S34 (`core.Stores.Manifests`; the gateway's named-source derived series read in place of 3010), decided. Amended: A31 (the lock is spelled with `syscall`, not x/sys; X3 unchanged). The remaining collector rows are placed in passes 3 and 4 (the PLAN's Deviation 9). 251 rows: 249 decided, 2 out of scope; no row is open.

**Record pass 33** (2026-12-24; the owner's rulings on CS2 part (b) pass 3's two stop items). Owner rulings, verbatim: "Read each group with its own descriptor (Recommended)" (gap b: the descriptor an old hash's group is read with) and "Fix the test; add the file (Recommended)" (pass 2's lock test on Windows; `fleet/cssa/query/derived.go` outside the Files list). Amended: D26 (a replaced descriptor kept under its hash while series of that hash are held; `core.Stores.DescriptorAt`), S11 (each hash group checked and transformed against its own hash's descriptor; a hash with no descriptor left out) and A34 (the 50-cycle leg waits for its prober before each remove). No row is added. 251 rows: 249 decided, 2 out of scope; no row is open.

**Record pass 34** (2026-12-24; the owner's rulings on the code review of CS2 part (b) pass 3, which returned FIX REQUIRED). Owner rulings, verbatim: "Parallel, bounded by ctx (Recommended)" (a slow peer stalling `Shutdown`, `Revoke` and newest-wins), "Idle timeout from heartbeat (Recommended)" (a hung reader holding a reader slot) and "Prune only unheld hashes atomically (Recommended)" (a store in flight across a put's prune). New rows: A38, A39 and D28, decided. Amended with no ruling needed (the review's straight fixes): W1 (the `jsonrpc` member's cases; `FuzzCSSAFrame`'s property), A20 (what "not private" means for an existing run directory on Windows), D26 (a leg for the prune of a kept descriptor whose hash is current again; the missing-descriptor path D28 closes), and A7 and A10 (notes pointing at A38). 254 rows: 252 decided, 2 out of scope; no row is open.

**Record pass 35** (2026-12-24; the owner's ruling on the build's A39 choice, which sent no `cssa.closing`). Owner ruling, verbatim: "Add 'idle' to the wire now (Recommended)". Amended: A39 (`cssa.closing` with reason `idle` before the close), section 6's method table and A.4's `ClosingParams` (`idle` added; the schema bundle and its hash change). No row is added. 254 rows: 252 decided, 2 out of scope; no row is open.

**Record pass 36** (2026-12-24; the owner's rulings on CS2 part (b) pass 4's seven stop items and on K4). Owner rulings, verbatim: "Flag + receive-time placement (Recommended)" (D7), "Decide 'closed' + refuse (Recommended)" (D8), "Add an expiry sweep (Recommended)" (D12), "Store full A.2 records" (the snapshot's elements; not the recommended option), "control timeout 60s" (a silent control session; the owner's own answer), "Same rule as '*' (Recommended)" (the named-source read) and "Plant both; amend K4 (Recommended)" (S21's plant; K4). New rows: S35 (the stores keep each entity's and series' newest A.2 stored record; `cssa.snapshot.get` answers), S36 (the named-source read against each series' stored hash), A40 (a control session idle 60 s is closed) and W18 (`firstSeq` over the `seq` bound, under A.1 and S3), decided. Amended: D7, D8, D12, S21 and K4; pointer notes on A39, P4, D26 and D27. 258 rows: 256 decided, 2 out of scope; no row is open.

**Record pass 37** (2026-12-24; the owner's rulings on CS2 part (b) pass 5's finding that `trimRings` has no caller, and on that pass's code review). Owner rulings, verbatim: "Record pass, then a fix pass (Recommended)" (the gateway's 128 MiB total, never enforced at run time) and "Fix with the trimRings work (Recommended)" (the review's three test gaps). New row: D29 (where, under which lock and how often the gateway's trim runs), decided. Amended: D12 (a test of the sweep's 10 s limit; the expiry leg checks the window's bytes come back), and pointer notes on D13, D27 and S35. *Its delta review, same day:* "Accept D29 as built (Recommended)" and "Recompute share each pass (Recommended)" amend D13, D27 and D29 (the trim's share recomputed over the rings still trimmable). 259 rows: 257 decided, 2 out of scope; no row is open.

| ID | Condition | Outcome | Test |
| :--- | :--- | :--- | :--- |
| S1 | Record with two bodies, or a body that does not match `kind` | decided — rejected | `TestRecordUnion` |
| S2 | Absent versus zero versus false; unavailable sample | decided — distinct on the wire and in storage; unavailable carries a status, never a number | `TestPresenceSemantics` |
| S3 | Integer outside the I-JSON bound; non-finite double; wrong value type for the descriptor | decided — rejected; a cumulative counter resets with a new `startTime` before exceeding the bound (I-JSON by Q11) | `TestNumericPolicy` |
| S4 | Descriptor conflict (type, unit, temporality); *record pass 14, 2026-12-21 (CS1 review, `catalog.go:203-218`):* one event or state schema ID twice in one `Register` call, with the same document or another; a re-registration identical to what is registered | decided — rejected with the conflicting ID; never overwritten. *Record pass 14 (owner ruling "Blockers, seq, real bugs (Recommended)"):* within one call, the same document twice is one schema and another document is 3004 `conflict` naming the ID, nothing stored (as a descriptor declared twice); an identical re-registration of a descriptor, schema or manifest is a no-op that changes neither the catalog nor `Catalog`'s lists | `TestDescriptorConflict`; *record pass 14:* `TestCatalogDuplicates`; plants: the second document of one ID in one call stored over the first; an identical re-registration appended to the public lists |
| S5 | Histogram bounds unsorted, non-finite, or bucket counts not summing to `count` | decided — rejected | `TestHistogramInvariants` |
| S6 | Histogram without bounds, including unit `1` and `{token}`; a duration over 60 s | decided — inherits the unit-class template (duration to 300 s by Q9, size, or count); merges only with identical bounds | `TestBucketTemplates` |
| S7 | Trace or span ID malformed, all zeros, or a span without a trace | decided — rejected at emit; a propagated invalid `traceparent` starts a new trace | `TestTraceIdentity` |
| S8 | Generated schemas or DTOs differ from Appendix A; schema-hash drift; *record pass 9:* a committed catalog document (A.8, 0047 A.4) that differs from Appendix A's tables, or whose Go payload type's JSON members differ from its properties; *amendment 2026-12-27 (CS3 pass 4):* an optional member of `ControlAudit` (0047 A.4) left unset | decided — golden test fails; *record pass 9:* the same; *amendment 2026-12-27 (owner ruling, verbatim: "Pointer members + omitzero"; 0047's PLAN, "Phase LV1, pass 2", option (b)):* every member A.4's root leaves optional is a pointer tagged `omitzero` (`truncated`, an array, a slice tagged `omitzero`), so nil is absent and never encoded; every required member is a plain value. CS1's `omitempty` integer members (`requestedSeverity`, `fromSeverity`, `toSeverity`, `configuredSeverity`, `ttlSeconds`, `refusedCode`, `peerPid`) were written as 0 when unset, since encoding/json/v2 (0023) omits only an empty JSON value under `omitempty`, so no `ControlAudit` could carry a valid event; the comment "a severity of 0 is absent" held only under encoding/json v1 and is struck with the type change | `TestSchemasMatchAppendixA`; *record pass 9:* its catalog-document cases, and `scripts/check_catalog_schemas.py`, a Python read of Appendix A's event and state tables (and 0047's A.4 tables) against the committed documents; plants: a member's `maxLength` changed in a scratch document; a payload type field renamed; *record pass 14, 2026-12-21 (CS1 review; owner ruling "Blockers, seq, real bugs (Recommended)"):* `TestStoredRecordOptionalMembers`: a stored record with no `seq` (a captured stderr line, A.2, row L8) encodes no `seq` and is valid under `StoredRecord.json`, whose `seq` is optional while `Record.json`'s stays required; a stored line of child generation 0 encodes `childGeneration: 0`, and a producer's stored record encodes none; plants: `seq` required on the stored record; `childGeneration` a plain integer again, so every stored record, a producer's included, carries one; *amendment 2026-12-27 (CS3 pass 4):* `TestControlAuditOptionalMembers` (`fleet/cssa/wire`: each optional member a pointer or slice tagged `omitzero` and not `omitempty`, each required one a plain value; an event with only its required members set encodes exactly those; each optional member set to its type's zero value encoded at that value), with 0047's `TestAuditConstructors`; plants: `ttlSeconds` a plain `int` tagged `omitempty` again (an absent member encoded as 0), caught by both tests; `refusedCode` tagged `omitempty` in place of `omitzero` |
| S9 | CSSA's per-listener parameters (frame ceiling, pre-auth admission, handshake labels, transcript, `usable` and session rules) change HFSC behaviour in the shared `internal/frame`, `internal/ipc` or `internal/handshake` | decided — CSSA's parameters do not change HFSC's vectors or frame tests: HFSC's A.6 vectors, frame tests and pre-auth admission tests pass unchanged with CSSA's listener configured beside HFSC's. *Record pass 22, 2026-12-22:* CS2 also extends `fleet/internal/handshake` additively (0044 A.6.1, rows G34 to G42). 0044's G34 pins that HFSC's settings are the defaults, and the A.6.1 list of HFSC tests runs unchanged | `TestSharedPrimitivesKeepHFSCVectors` |
| S10 | Monotonic sum decreases with an unchanged `startTime` (review R20) | decided — rejected as `invalid_record` | `TestMonotonicDecreaseRejected` |
| S11 | Cross-source merge where descriptor hashes differ (review R19). *Record pass 30, 2026-12-24 (the PLAN's CS2 part (b) pass 1, stop 2):* no read merged across sources, and no result member could say that views were kept apart (A.4's `SeriesReadParams` named one `source`) | decided — views stay separate and say so. *Record pass 30 (owner ruling, verbatim: "All three as recommended (Recommended)"; A.4):* the merge is the series read with `source` `*`: one descriptor's series (`descriptorId`; `derived` with `*` is 3005) across every source that registered it, grouped by that descriptor's hash. Within a group, series with equal dimensions are merged; each `series[]` element names its `descriptorHash` and `sources`. When the sources' hashes differ, the result holds one group per hash, side by side and never combined, and carries `notMerged: true`. A named source returns neither member. A local engine's reader answers `*` with its own source, one group. *Record pass 31, 2026-12-24 (owner ruling, verbatim: "All as recommended (Recommended)"; the missing-case review's G8: `groupPoints` refuses `value` over more than one series, `fleet/cssa/query/series.go:214-217`, and `groups()` reads only the store's own instance, `:99`, at `042e3da`):* under `*`, `value` over a group of more than one series keeps today's rule, 3005, unless `groupBy` separates them; `rate`, `increase` and `quantile` merge as `groupPoints` does. Each source counts its current instance, the last whose records its stores took (the store's `InstanceID`), as a named read of that source does. *Record pass 33, 2026-12-24 (owner ruling, verbatim: "Read each group with its own descriptor (Recommended)"; D26):* each hash group is checked (its `groupBy` and `filters` against the dimensions), transformed and computed against its own hash's descriptor, from `core.Stores.DescriptorAt`, never against the source's current descriptor. A series whose hash names no descriptor the source's catalog holds is left out of the read and the result carries `insufficientData: true`; the other groups are read, and `notMerged` counts only the groups read | `TestCrossSourceMergeNeedsSameHash`; *record pass 30:* through the `*` read (`fleet/cssa/collect`, the gateway reader and the wire read): two sources of one hash give one group naming both, with no `notMerged`; a third source of another hash gives two groups and `notMerged: true`; `derived` with `*` is 3005; `TestSchemasMatchAppendixA` (S8) over the changed DTOs and the new schema hash. Plants: the merge keyed by descriptor ID alone; `notMerged` left unset when the groups differ; `*` accepted with `derived`. *Record pass 31:* a `*` `value` read over two sources with equal dimensions is 3005, and answers with `groupBy` naming the dimension that separates them; `rate` over the same two merges; a source's earlier instance is not read beside its current one. Plants: `value` merged under `*` (no 3005); a source's earlier instance read. *Record pass 33:* D26's legs and `TestGatewayHashWithoutDescriptor` pin the descriptor each group is read with; their plants are D26's |
| S12 | A source's catalog redefines a fleet template (review R19) | decided — rejected with 3004 `conflict` | `TestFleetTemplatesNotRedefinable` |
| S13 | Event or state schema outside the restricted profile: `$ref`, ~~`pattern`,~~ a nested object field, a field type outside `FieldType`, too many fields (review R9; full review F13); *record pass 8 (owner ruling, 2026-12-18, on 0047's R6, "Add `pattern` to 0046's profile"; pending re-approval):* a `pattern` on a `string` field; one that does not compile; one over 256 bytes; one on a field that is not a `string`; a payload string that does not match its field's `pattern`, at `Emit` and at collector ingress | decided — rejected at `catalog.put` with the path; *record pass 8:* accepted, compiled once, ~~matched against the whole value~~ (*record pass 9:* matched with 2020-12's unanchored semantics, and refused unless it carries its own `^` and `$`); rejected at `catalog.put` with the path (three cases); `Emit` returns `ErrInvalid` and the collector rejects the record as `invalid_record`, not retryable. *Record pass 9 (owner rulings Q30, Q31), for a document outside section 3's catalog dialect: a `$schema` other than 2020-12's; a missing `$id`, `type` or `additionalProperties: false`; a keyword off the allowlist at any depth (`$ref`, `if`, `not`, `anyOf`, `dependentRequired`, `unevaluatedProperties`, `$comment`, an unknown keyword); a nested object; a string without `maxLength` (*delta check, 2026-12-19:* and without `enum`, section 3); `format` other than `date-time`, or without A.1's timestamp pattern; a `pattern` not anchored, with top-level alternation, with `.`, `\d`, lookahead, a lazy quantifier or a non-ASCII byte; a payload at `Emit` that breaks the document:* each rejected at `catalog.put` with 3005 and the JSON pointer of the offence; the payload `ErrInvalid`, naming the facet, variant and member | `TestRestrictedSchemaProfile`; *record pass 8:* its `pattern` cases, and `TestSchemaPatternMatch` for the payload cases; plants: a `pattern` rejected; ~~a `pattern` matched as a substring, so `[0-9a-f]{32}` accepts a 33-character value;~~ *(record pass 9, delta check, 2026-12-19: struck; under pass 9 a `pattern` is matched as a substring by design, and `[0-9a-f]{32}` is refused at `catalog.put` as unanchored, which the pass 9 plant below covers)* a non-compiling `pattern` accepted; a non-matching payload stored; *record pass 9:* one case per dialect rule; plants: `$ref` accepted; a document with `$schema` draft-07 accepted; `^[0-9a-f]{32}` (no `$`) accepted, so a 33-hex value passes jsonschema-go (*delta check, 2026-12-19:* on a scratch member with `maxLength` 64; under `maxLength` 32 a 33-hex value fails `maxLength` and no value tells the two patterns apart, so the plant shows only as `ParseSchema` accepting the document); *delta check:* an `enum` member without `maxLength` refused; `.` accepted in a pattern; a `format: date-time` member with no pattern accepted *Record pass 15, 2026-12-21 (owner ruling "Parse refuses it (Recommended)"):* one more dialect rule, a string member whose `pattern`'s shortest match is longer than its `maxLength` is refused at `<member>/pattern`; the decision is row S26. |
| S14 | Histogram value equal to a bound (review R29) | decided — counted in the bucket that bound closes | `TestBucketUpperBoundInclusive` |
| S15 | Counter reaches the bound; reset with an unknown start (review R32) | decided — reset counted; `startTime` = `time` starts a new baseline | `TestResetAtBoundAndUnknownStart` |
| S16 | Span whose `end − start` disagrees with `durationSeconds` by over 1 ms, or `statusMessage` without `error` (review R33) | decided — rejected | `TestSpanTimeInvariants` |
| S17 | Event schema whose maximum encoded size, computed per section 5, exceeds 16 KiB; one exactly at the bound | decided (owner ruling, 2026-12-12) — refused at `catalog.put` with 3005 and the field path; accepted, and an event at every cap fits the record bound without being cut | `TestEventSchemaBoundedByConstruction` |
| S18 | An event record with an `attributes` member, at `Emit` and at collector ingress; an event whose payload is at every cap of its schema | decided (owner ruling, 2026-12-12) — events carry no free attributes: `Emit` returns `ErrInvalid`, and the collector rejects the record as `invalid_record`, not retryable; the record fits 16 KiB, so nothing is cut or dropped. Logs, metrics, spans and state keep their attributes | `TestEventCarriesNoAttributes` |
| S19 | An event or state payload string at its `maxLength` that holds a secret, at the producer and at ingress; a match shorter than 10 bytes; a match of 10 bytes or more (full review F12) | decided — validated first, then redacted; the redacted string is never longer than the original, so the payload stays valid and nothing is cut or dropped; `*` repeated to the match's length; `[REDACTED]` | `TestSchemaStringRedactionNeverLengthens` |
| S20 | `scope.version` over 64 bytes; an event `name` outside the descriptor-ID pattern (full review F13) | decided — rejected: `Emit` returns `ErrInvalid`, the collector rejects the record as `invalid_record`, not retryable | `TestEnvelopeCaps` |
| S21 | A second state revision for one entity within 1 s of the stored one's `time`; at the producer, two updates within 1 s; a payload over 4 KiB encoded; a `revision` not greater than the stored one; an `expiresAt` already past (full review F14) | decided — 3005; coalesced before sending, only the latest sent; `ErrTooLarge` at `Emit`, 3008 at the collector; 3005; stored as expired | `TestStateUpdateRules`. *Record pass 36, 2026-12-24 (owner ruling, verbatim: "Plant both; amend K4 (Recommended)"; CS2 part (b) pass 4's stop 7: the collector's "4 KiB + 1" plant loosened only the state store's bound, `fleet/cssa/internal/state/state.go:102`, while `checkState`'s, `fleet/cssa/validate.go:388`, refused first, so it was not caught twice and was withdrawn):* the collector's plant "a payload of 4 KiB + 1 accepted" is one case whose mutation loosens both bounds, `validate.go:388` and `state.go:102`, against the test's payload of exactly 4,097 bytes; 0046-cs1's S21 case is checked the same way (its test sends exactly 4,097 bytes and its mutation loosens both bounds). The outcome does not change |
| S22 | A `pattern`-constrained payload string that redaction rewrites (row S19): the producer validates, then redacts, so the value the collector receives may no longer match its `pattern` at ingress, where row S13 rejects it (record pass 8; created by the owner's ruling on 0047's R6; pending re-approval) | ~~**open** — (a, recommended) the `pattern` is checked once, before redaction, at `Emit`; at ingress the collector checks the other profile rules, re-redacts, and does not check `pattern` again; cost: ingress trusts a producer's `pattern` check, so a value from a faulty producer is stored unchecked. (b) A `pattern` field is exempt from redaction; cost: a catalog can declare `.*` and carry a secret past both redaction passes. (c) Ingress rejects it as row S13 says; cost: a record is lost whenever redaction touches such a field, with no error at the producer.~~ *Record pass 9:* decided (owner ruling, 2026-12-19, "Check the pattern before redaction (Recommended)", option (a)) — `Emit` validates the whole document, `pattern` included, then redacts; at ingress the collector validates against the same document with every `pattern` keyword removed (resolved once at `catalog.put`), then re-redacts; the cost stated in (a) is accepted. None of `fleet/diagnostics.Redact`'s patterns matches a bare 32-hex value, so 0047's A.4 members are not affected today (`fleet/diagnostics/redact.go:14-35`) | ~~none until ruled; CS1, with S13's `pattern` cases~~ *record pass 9:* `TestSchemaPatternBeforeRedaction` (CS1 for `Emit`; its ingress case in CS2); plants: a payload whose patterned member redaction rewrites, rejected at ingress; a non-matching payload accepted at `Emit` |
| S23 | A catalog document whose facets break the union rules: two variants of one facet that a payload can match at once; a tag value, or "absent" for a tag the root does not require, that no variant of a facet tagging it admits; a member owned by two facets; an owned member missing from one variant of its facet; a variant no combination with the other facets can satisfy; a root-required member made `false` in a variant; an `enum` value the redaction policy rewrites; more than ~~4~~ 5 tags in a facet (*2026-12-19, for 0047's record pass 7, U47: the cap raised from 4 to 5, section 3*; *for 0047's record pass 8: ratified by the owner, as the outcome says*); a variant naming a member outside the root (record pass 9; owner rulings Q30, Q31) | decided — *(2026-12-19, for 0047's record pass 8: the tag cap of 5 is an owner ruling, "Keep the cap at 5 (Recommended)"; the option read: "Ratify the raise as recorded… you re-accept 0046 with it." It replaces record pass 7's "this record's own choice"; the cap's case, a facet of 5 tags accepted and one of 6 refused, is in the PLAN's S23 row)* each rejected at `catalog.put` with 3005 and the JSON pointer: **disjoint** (for each pair of variants of a facet, some tag's value sets, absent counted as a value, do not meet, using 2020-12's meaning of `const`, `enum`, `true`, `false` and `required`, so jsonschema-go's `oneOf` verdict and the variant the tags select always agree); **covering** (no dead tag value); **owned once**; **total mention** (every owned member is required, `true` or `false` in each variant of its facet); **live** (each variant joins some variant of every other facet with every shared tag's value sets meeting); **base kept**; **redaction-safe**. A valid document lets fleet name the one variant a payload's tags select in every error | `TestCatalogUnionRules`, one case per rule; `TestCatalogUnionVectors`, a generator that, for a document, builds one minimal valid instance per live variant combination and one plant per required member removed, forbidden member added, narrowed bound and pattern broken by one, tag value outside its variant, and undeclared member, each run through jsonschema-go, printing `FAIL <case>` and going on; plants: two overlapping variants accepted; a new `cause`-like enum value no variant admits accepted; a member owned by two facets accepted; a dead variant accepted; *record pass 14, 2026-12-21 (the second CS1 review; owner ruling "Second reviewer now, in parallel (Recommended)"):* the redaction-safe rule covers an array member's `items.enum` as it does a member's `enum`, refused at `.../items/enum/<i>`: `TestCatalogUnionRules`' items case; plant: `items.enum` not checked. *Record pass 14, 2026-12-21 (the second CS1 review; owner ruling "Follow-up, not now (Recommended)"):* the **live** rule is checked pairwise between facets, as its wording says; with three or more facets a variant can pass every pair while no full combination is satisfiable. The rule stays as written; strengthening it is the PLAN's follow-up 9, for CS2. *Record pass 16, 2026-12-21 (the owner's ruling "Fix it, then fuzz 1 hour (Recommended)"):* a tag the root does not require, removed from an instance, is a tag value (absent) outside its variant, judged by the variant the tags then select, not a "required member removed" plant; the decision is row S27 |
| S24 | A catalog document changed after CSSA's tag under the same event or state name (record pass 9; 0047's design study D6) | decided (owner ruling, 2026-12-19, "Additive only; else a new event name (Recommended)"; row Q32) — allowed under the name only if additive: a new tag value with its variants in every facet that tags it; a new member declared at the root and `true` in every variant of the one facet that owns it; a variant widened (a value added to its `enum`, a narrowing loosened). Anything else (a member removed or retyped, a bound, `maxLength`, `pattern` or `enum` narrowed, a member made required or `false` where it was allowed) needs a new name. Readers keep N−1 records under their own document (Q5) and show an event whose tags they do not know through its root-required members, never rejecting it | `TestCatalogSchemasAdditiveSinceLastTag`: each committed document against its copy at the previous fleet tag that held it (none before CSSA's first tag, so the test is vacuous until the second), by the structural rules above, and every valid vector of the old document valid under the new; plants (a scratch pair of documents): an `enum` value removed; a member made `false` in a variant; a `maxLength` lowered |
| S25 | Two state schemas report the same `entity` value; a tombstone, a revision or an expiry of one of them; the entity cap and row P8's eviction with both held (record pass 14, 2026-12-21; the CS1 review's design question) | decided (owner ruling, 2026-12-21, "Key by (schemaId, entity) (Recommended)") — the state store keys an entity by `(schemaId, entity)`: the two are separate entities, each with its own revision, expiry and tombstone, and neither overwrites, refuses or tombstones the other; each counts once toward the cap; row P8's "lower key" on a tie compares `schemaId`, then `entity`; a snapshot lists state sorted by `schemaId`, then `entity` | `TestStateKeyedBySchemaAndEntity` (`cssa`, through `Emit` and a snapshot) and `TestStoreKeysBySchema` (`internal/state`); plants: the store keyed by `entity` alone; P8's tie-break comparing `entity` alone |
| S26 | A string member whose `pattern`'s shortest match is longer than its `maxLength` (record pass 15, 2026-12-21; `FuzzCatalog`'s 10-minute run in CS1 pass 4 found `maxLength` 0 with `^0000000$` required by a variant: `Parse` accepted it and the vector generator built an impossible "valid" instance) | decided (owner ruling, 2026-12-21, "Parse refuses it (Recommended)") — `Parse` refuses it at `<member>/pattern` with 3005 and a message naming both numbers, as the other dialect errors do. The shortest match is read from the `regexp/syntax` parse tree: a literal counts its characters, a class one, a concatenation the sum, an alternation the least, `*` and `?` zero, `+` one copy, `{n,m}` n copies, a group its body. **Bounded constructs:** an empty-width assertion (`^`, `$`) and a branch that can never match count as zero, so the figure is a lower bound there: a pattern that can never match at all is not refused by this rule *(2026-12-21, record pass 17: a pattern that can never match because of an inner anchor, such as `^$0$`, is refused by row S28 before this rule runs; the lower bound stands for every other construct)* (the dialect's ASCII-only rule makes characters equal bytes, and Go's parser caps nested repeats at 1000, so the sum cannot overflow). The failing document is a regression case and a committed fuzz seed | `TestSatisfiableStringMember` (the regression first, then one-over, group repeat, `+` with a literal, every alternative too long; accepted: exactly `maxLength`, `*` and `?` under `maxLength` 0, one alternative that fits), `TestPatternShortestMatch` (the bound per construct), the committed seed `testdata/fuzz/FuzzCatalog/s26-unsatisfiable-string-member`, and a 10-minute `FuzzCatalog` run; plants: the rule removed; `+` counted as zero; an alternation counted by its longest branch |
| S27 | A tag member that the root does not require, removed from a variant combination's minimal valid instance whose variant requires it, while another variant of the same facet admits that tag absent (record pass 16, 2026-12-21; `FuzzCatalog`'s 10-minute run in CS1 pass 5 found facet `00000`, whose variant `a0000` admits `phase` absent and whose variant `a00` requires `phase` = `end`: the generator planted `{"kind":"a","x":0}` as "required member removed" and jsonschema-go accepted it) | decided (record pass 16, from row S23's own text; the owner's ruling of 2026-12-21, "Fix it, then fuzz 1 hour (Recommended)", ordered the fix) — the document is valid and `Parse` keeps accepting it. Row S23's **disjoint** rule counts absent as a value of a tag, and its **covering** rule requires that the absence of a tag the root does not require be admitted by some variant; a facet in which one variant admits the tag absent and another requires it is the shape those rules ask for, and the payload's tags select one variant (S23: "A valid document lets fleet name the one variant a payload's tags select"). Removing such a tag is therefore a tag-value change, S23's "tag value outside its variant" vector with the value absent, not a "required member removed" plant: the generator names it `<combination>/tag-absent/<member>` and takes its verdict from the reference model's selection, as its other tag-value vectors do, so it stays a plant when the variant the tags then select refuses the rest of the instance. A member that is a tag of no facet, or that the root requires, keeps its "required member removed" plant | `TestCatalogVectorsOptionalTagRemoved` (the fuzz regression, built valid; the test document's `a+end` without `phase`, still a plant because `end` requires `w`, which `start` forbids), `TestCatalogUnionVectors` unchanged, the committed seed `testdata/fuzz/FuzzCatalog/s27-optional-tag-removed`, and a 60-minute `FuzzCatalog` run; plants: an optional tag's removal planted as "required member removed" again; the tag-absent vector built valid whatever the model says; the committed seed with the fix removed |
| S28 | A string member's `pattern` holding an unescaped `^` or `$` outside a bracket class at any position but the first character (`^`) and the last (`$`) (record pass 17, 2026-12-21; `FuzzCatalog`'s hour in CS1 pass 6 found `^$0$` at 33m45s: no string matches it, `Parse` accepted it, row S26 does not refuse it, and the vector generator built `{"kind":"b","y":"0"}` valid, which jsonschema-go refused) | decided (owner ruling, 2026-12-21, "Refuse inner ^ or \$ (Recommended)") — `Parse` refuses it at `<member>/pattern` with 3005, as the other dialect errors, the reason naming the first and last character and the row. Read from the source text by section 3's scan: `\^` and `\$` (a backslash before a syntax character) and a `^` or `$` inside a bracket class are literals, and a class's leading `^` is its negation, so this row refuses none of them (section 3 gains a dated note). The failing document is a regression case and a committed fuzz seed | `TestPatternInnerAnchor` (the regression first, then an inner `^`, an inner `$`, a doubled leading `^`, a doubled trailing `$`, a `^` opening a group, a `$` as an alternative; accepted: escaped `\^` and `\$`, `^` and `$` inside a class, `^$`, an alternation in a group; `^[^a]$` not refused by this row), the committed seed `testdata/fuzz/FuzzCatalog/s28-inner-anchor`, and a 60-minute `FuzzCatalog` run; plants: the rule removed; an inner `^` not checked; an inner `$` not checked; a `^` or `$` inside a bracket class taken as an anchor; the committed seed with the rule removed |
| S29 | A string member's `pattern` holding a negated bracket class, `[^…]` (record pass 18, 2026-12-22; section 3 admitted "negated or not", but `Parse` refused `^[^a]$` with "bracket classes hold ASCII ranges only" because Go stores a negated class as its complement up to U+10FFFF and `walkPattern`'s ASCII check catches it; CS1 pass 7 found the contradiction) | decided (owner ruling, 2026-12-22, "Record refuses them (Recommended)") — `Parse` refuses it at `<member>/pattern` with 3005, the reason "bracket classes hold ASCII ranges only", as the code already does. The record changes to match the code: section 3 no longer admits negated classes. The reason is portability: a negated class matches every character outside its set, and RE2 and non-`u` ECMA-262 can disagree on non-ASCII text. A non-negated class, and a `^` that is not first in a class, stay admitted. The code is unchanged; the test passes at HEAD because the code already refuses | `TestPatternNegatedClassRefused` (`^[^a]$`, `^[^a-z0-9]$`, a negated class in a group and with a quantifier, each refused with 3005 at `/properties/a/pattern`; accepted: `^[a-z0-9]$`, `^[a^]$`); `TestPatternInnerAnchor` keeps pinning only that row S28 is not the reason `^[^a]$` is refused; plant: the ASCII range check disabled, so a negated class is accepted |
| S30 | A string member's `pattern` ending in a backslash run and then `$`, such as `^a\\$` (record pass 19, 2026-12-22; the CS1 delta review found that `checkPatternShape` refused any pattern whose last two characters are `\` and `$`, so `^a\\$`, a literal backslash then the end anchor, was refused with "a pattern starts with ^ and ends with $" although section 3 allows "a backslash only before a syntax character" and `\` is one) | decided (owner ruling, 2026-12-22, "Fix the code (Recommended)") — the final `$` is escaped, and so is no end anchor, only when an odd number of backslashes immediately precedes it; an even number, zero included, leaves it the anchor. `Parse` accepts `^a\\$` and `^\\\\$` and still refuses `^a\$` and `^a\\\$` (odd runs) with 3005 at `<member>/pattern` and the reason "a pattern starts with ^ and ends with $". Section 3's scan already pairs each backslash with the character it escapes, so rows S28 and S30 now agree on what is escaped. The code changes, the record's text does not | `TestPatternEscapedEnd` (accepted: `^a\\$`, `^\\\\$`, `^\\$`, `^a$`; refused with 3005: `^a\$`, `^a\\\$`, `^\$`), the committed seed `testdata/fuzz/FuzzCatalog/s30-escaped-end`, all 79 committed patterns still parsing, and a 15-minute `FuzzCatalog` run; plant: the end-anchor check reverted to the suffix test `strings.HasSuffix(p, "\\$")` |
| S31 | The collector's ingress of a producer's catalog and records: each `catalog.put`, and each exported or appended record, checked against that source's own catalog by the code `Emit` uses; a call to that ingress from outside `fleet/cssa` (record pass 30, 2026-12-24; the PLAN's CS2 part (b) pass 1, stop 1: `validate`, `ingest`, `prepareCatalog`, `parseSchemas` and `registerCatalog` were unexported and bound to the engine's one catalog, `fleet/cssa/engine.go:558`, `:615`, `fleet/cssa/catalog.go:178`, `:231`, `:315` at `042e3da`) | decided (owner ruling, 2026-12-24, verbatim: "Gated ingress method in cssa (Recommended)") — `(*Engine).OpenIngress(k core.Key, managed string) (*Ingress, error)` (A.7) is gated as `AttachExporter` is: a Key that is not valid, or an empty `managed`, opens nothing and returns `ErrInvalid`; a second open for one managed server while the first is open is `ErrConflict`; once `Shutdown` has begun, `ErrClosed`. An `Ingress` holds one source's catalog, beside the fleet templates (S12). `PutCatalog` runs `Register`'s steps (`prepareCatalog`, `parseSchemas`, `checkCatalog`, `registerCatalog`) against it, and also resolves each schema with its `pattern` keywords removed (S22). `Check` runs `Emit`'s `validate` against that catalog's pattern-less documents, then the same redaction (L2), and returns an opaque `Checked` whose `Hash` is D15's content hash. `Store` runs `ingest`'s tail (series, state with S21's rules, the source's ring, the sinks) with the collector's `Stamp`. So for every catalog and record, ingress and `Emit` give the same verdict, `Code` and stored body, except `pattern`, which only `Emit` checks (S22). A zero `Ingress` or `Checked`, or an `Ingress` after `Close`, does nothing and returns `ErrInvalid`; after `Shutdown` has begun, `ErrClosed`. *Record pass 31, 2026-12-24 (owner rulings, verbatim: "All three as recommended (Recommended)" for the missing-case review's G3, and "All as recommended (Recommended)" for its minor items M1 and M2; G3: `Shutdown` sets `lc` first, `fleet/cssa/engine.go:278`, while `Emit` closes at step 2, `callersClosed`, `:310`, after the flushers, the collector's among them, at `042e3da`):* `PutCatalog`, `Check` and `Store` are gated on `callersClosed`, as `Emit` is (`:447`): open through `Shutdown`'s step 1, so the collector's flusher stores its last appends, and `ErrClosed` from step 2. `OpenIngress` stays gated on `lc`, and also refuses a `managed` of `*` (S11's wildcard) or one longer than 128 bytes (A.3's `managedServer`) with `ErrInvalid`; 128 bytes opens. `Store` can return 3008, a record its source's ring partition cannot hold (R14; `:656`). One `Ingress` is safe for concurrent use. What `Close` keeps is D26's; a `Checked`'s binding is S33's | `TestIngressMatchesEmit` (`fleet/cssa`: one table of catalogs and records, each valid and each rejection of A.1, A.2, S18, S20, S21 and S23, and a planted secret per L2 pattern, through `Emit` on one engine and through `OpenIngress` on another: the same verdicts, codes and stored bodies; S22's case, a patterned member that does not match, refused at `Emit` and accepted at ingress); `TestIngressGate` (`fleet/cssa`: the three `OpenIngress` refusals; a zero `Ingress` and a zero `Checked`; use after `Close` and after `Shutdown`); `TestStoresGateUnforgeable` extended with a generic forger of `OpenIngress`. Plants: `Check` through a copy of `validate` that skips S18's attributes check; `PutCatalog` without the pattern-less documents (S22's case refused at ingress); `OpenIngress` without its `Valid` guard (the forger opens one); `Store` accepting a zero `Checked`. *Record pass 31:* `TestIngressGate` gains a leg during a blocking flusher (after `Shutdown` has begun and before step 2, `Check` and `Store` succeed and `OpenIngress` is `ErrClosed`; from step 2, all three are `ErrClosed`) and the names (`*` and a 129-byte name `ErrInvalid`; a 128-byte name opens); `TestIngressMatchesEmit` gains R14's case (a record over the source's ring partition: 3008 from `Store`, as from `Emit`); `TestIngressConcurrent` (`fleet/cssa`: `Check` and `Store` from 8 goroutines on one `Ingress` under `-race -count=50`, each record stored once). Plants: `Check` and `Store` gated on `lc` (the flusher leg fails); `OpenIngress` accepting `*`; the `Ingress`'s lock removed (`-race` reports) |
| S32 | The gateway's reads of a source's stores: `collect` and its reader need each source's rings, series, state, catalog and descriptor hashes, and no exported or gated member hands them out of an `Ingress`; a forged Key (record pass 31, 2026-12-24; the missing-case review's G2: `query.NewReader` reads only the engine's own stores and catalog, `e.Stores(core.Mint())` and `e.Descriptor`, `fleet/cssa/query/query.go:57`, `:61`, `fleet/cssa/query/series.go:158`, at `042e3da`) | decided (owner ruling, 2026-12-24, verbatim: "All three as recommended (Recommended)") — `func (in *Ingress) Stores(k core.Key) *core.Stores`, gated as `(*Engine).Stores` is: a Key that is not valid, a zero `Ingress`, or one whose stores were released (D26) gets nil. The stores are that source's rings, windows and state, with two members added to `core.Stores` (`fleet/cssa/internal/core/core.go:105-128`): `Source string`, the managed server, and `Descriptor func(id string) (d any, hash string, ok bool)`, the source catalog's descriptor (a `cssa.Descriptor`, held as `any` as `Clock` is, row X5) with its descriptor hash. `query.NewGatewayReader(k core.Key, sources func() []*core.Stores) Reader` reads over a set of them, gated the same way (a Key that is not valid gives nil): a named `source` reads that source's stores, as `NewReader` reads the engine's, and `*` reads every source whose catalog has the descriptor (S11); a source with no stores answers as a missing ring does (A.4). `collect` gives the gateway this reader over its open and kept ingresses (D26) | `TestIngressStoresGate` (`fleet/cssa`: a valid Key gets the source's stores, whose `Descriptor` returns the put descriptor and its hash; a forged Key, a zero `Ingress` and a released one get nil); `TestGatewayReaderSources` (`fleet/cssa/query`: two sources' stores, each named read answered from its own, `*` spanning both, a forged Key given nil); `TestStoresGateUnforgeable` extended with generic forgers of `(*Ingress).Stores` and `NewGatewayReader`. Plants: `(*Ingress).Stores` without its `Valid` guard (the forger gets the stores); the gateway reader answering every named source from the first store; `Descriptor` returning the engine catalog's hash, not the source's |
| S33 | A `Checked` given to the `Store` of an `Ingress` other than the one whose `Check` made it; one `Checked`, or a copy of it, given to `Store` a second time (record pass 31, 2026-12-24; the missing-case review's G5: `Store` refused only a zero `Checked`, and `ingest`'s tail looks the descriptor up in the storing engine's catalog and discards the result, `fleet/cssa/engine.go:661` at `042e3da`, so a foreign `Checked` could land in another source's windows) | decided (owner ruling, 2026-12-24, verbatim: "All three as recommended (Recommended)") — a `Checked` carries the `Ingress` that made it and one use mark that its copies share. `Store` refuses with `ErrInvalid` a `Checked` made by another `Ingress`, and one given to `Store` before, whatever that call returned, and stores nothing for either: no ring position, series, state or sink write. A new `Check` of the same record makes a new `Checked` | `TestIngressGate` gains two legs: a `Checked` from source A given to source B's `Store` (`ErrInvalid`; B's ring `Next`, series and state unchanged); one `Checked` stored, then stored again, then a copy of it stored (the second and third `ErrInvalid`; one record stored). Plants: `Store` without the owner check (A's record lands in B's ring); the use mark held per copy (the copy stores a duplicate) |
| S34 | The gateway's derived series of a named source: `derived` with a named `source` through `query.NewGatewayReader` (record pass 32, 2026-12-24; CS2 part (b) pass 2's finding 4: `NewReader` reads the manifests from the engine's catalog, `Catalog.Manifests` through `findDerived`, `fleet/cssa/query/derived.go:60`, and `core.Stores` with S32's members carries no catalog or manifests, so the built gateway reader answered 3010 for it) | decided (owner ruling, 2026-12-24, verbatim: "Add Stores.Manifests (Recommended)") — `core.Stores` gains `Manifests func() []jsontext.Value`: a copy of the manifests of the stores' source catalog, in the order put, empty for a source that put none. `(*Ingress).Stores` sets it from that source's catalog (D26's replacement included), and the engine's own `Stores` from the engine's catalog, as `Descriptor` is set. The gateway reader's named-source `derived` read finds the definition in those manifests and computes it as `NewReader` does, from that source's stores, in place of the 3010 answer; every refusal of the local read holds (an ID no manifest defines is 3005, one defined twice differently is the conflict code, a transform other than `value` is 3005). `derived` with `*` stays 3005 (S11). A source with no stores, or one released (D26), answers as a missing ring does (A.4). `core` holds no `cssa` type (X5: `jsontext.Value` is the standard library's) | `TestGatewayDerivedSeries` (`fleet/cssa/query`: two sources that put different manifests defining one derived ID, each named read computed from its own source's manifests and stores; a source that put none answers 3005; two definitions of one ID in one source's manifests give the conflict code; `derived` with `*` is 3005; a source with no stores answers as a missing ring); `TestIngressStoresGate` extended (`fleet/cssa`: the source's `Manifests` returns the put manifests, a copy that a caller's change does not reach, and the replaced catalog's after a respawn's `PutCatalog`). Plants: `Manifests` returning the engine's catalog's manifests, not the source's; the gateway's derived read answering 3010 again; `Manifests` returning the catalog's own slice (a caller's change reaches the catalog) |
| S35 | `cssa.snapshot.get`'s `state[]` and `latest[]`: A.4 and `wire.SnapshotGetResult` give them as A.2 stored records (`fleet/cssa/wire/dto.go:165-166`), while the stores keep no scope, `seq`, position or record for an entity's latest state or a series' latest sample (`fleet/cssa/query/snapshot.go:28-62,113-141`), so the wire method answered 3010 (record pass 36, 2026-12-24; CS2 part (b) pass 4's stop 4) | decided (owner ruling, 2026-12-24, verbatim: "Store full A.2 records"; not the recommended option, which amended A.4 to `StateEntry` and `LatestPoint`) — each source's stores keep, beside its state and windows, the newest stored record of each entity and of each series, as its ring stored it: the ring header's stored members (`skewed` included, D7) and the encoded wire record. **Where:** a latest-record table per source (a new package, `fleet/cssa/internal/latest`), held by the gateway's `source` (`fleet/cssa/ingress.go`) and by the local engine for its own source (`fleet/cssa/engine.go`), and handed to readers through `core.Stores` as the state and windows are. **What it holds:** for an entity (keyed as the state store keys it, by schema and entity, S25), the state record the state store last accepted (S21), a tombstone included, replaced at each accepted revision and dropped when the state store drops the entity (P8's eviction; an expired entity stays while the state store keeps it); for a series (keyed by its series key, instance included), the metric record whose sample is the series' newest by placement time (its `time`, or the receive time when skewed, D7), so a sample D8 refuses never replaces it; a series with no window (the window budget) still keeps its record. A record is put in the same `Store` that appends it to the ring, after the append gives its position. **Reads:** `cssa.snapshot.get`'s `state[]` and `latest[]` are these records, each as `cssa.records.read` returns the record at that position, filtered by `kinds` (`state`, `metric`) and `sources`; the method answers in place of 3010. The Go `query.Snapshot` carries the same elements (A.7). An element whose record its ring has since evicted still answers from the kept copy (D6: last state kept). **Bound:** each kept record is charged as its ring charges it (64 bytes, its body and its instance ID, `fleet/cssa/internal/ring/ring.go:29-30`). A source's kept records are bounded by its caps, 500 entities and 2,000 series (P4), and by a budget of 2 MiB a source and 32 MiB in total at the gateway. A new entity or series whose record would take its source over 2 MiB, or the gateway over 32 MiB, is rejected and counted as P4 rejects a key over its count cap; a replacement for a key already kept always replaces it, its old record's charge freed first. At the gateway the kept records count in D27's 128 MiB total, as a ring's run lists do (`LatestBytes`, beside `MainBytes`, `ErrorBytes` and `RunBytes`), so a total reached through them trims rings as D13 does; a ring's trim never drops a kept record, and the 32 MiB budget leaves the rings at least 96 MiB, less the residual below. A local engine's kept records are bounded by the 2 MiB a source and lie outside its 16 MiB of rings. **Expiry:** a series' record leaves with its series, at D12's sweep (an exited instance's series, an hour after its last record) or at the stores' release (D26); an entity's leaves with its entity. **Memory cost:** at most 2 MiB a source and 32 MiB at the gateway, a quarter of D27's 128 MiB, taken from ring capacity only when the rings are full. A gauge or sum record encodes to about 0.3 to 0.5 KiB, so a source's 2,000 series cost about 0.6 to 1 MiB; a state record is at most about 15 KiB (a 4 KiB payload and 32 attributes of 64-byte keys and 256-byte values, A.1), so 500 large entities reach the 2 MiB budget before the 500 cap. The residual: a replacement that grows a kept record is kept even past the budget, so a source can sit over 2 MiB by its replaced records' growth until they shrink or leave; that excess still counts in D27's total and trims rings. A snapshot's copies are transient, at most the selected sources' kept bytes. *Record pass 37, 2026-12-24 (D29):* "a total reached through them trims rings as D13 does" holds at run time once D29's trim runs; at `4ee8615` nothing called the trim, and the count of `LatestBytes` had no caller | `TestSnapshotStoredRecords` (`fleet/cssa/collect`, the wire, the engine's fake clock): a source stores two revisions of one entity and three gauge samples of one series; `cssa.snapshot.get` returns one `state[]` element (the second revision) and one `latest[]` element (the newest sample), each equal to `cssa.records.read`'s record at its position (scope, `seq`, `observedTime`, `channel`, `position` and `managedServer` included); `kinds` `["state"]` returns no `latest[]`; after the ring has evicted both records the snapshot still returns them; a late sample (D8) leaves `latest[]` unchanged; a skewed batch's element reads `skewed: true` (D7); an exited instance's series' element is gone after D12's sweep; a tombstoned entity's element is the tombstone. `TestLatestRecordBudget` (`fleet/cssa`, the budgets set small through an unexported setting, as D27's test sets the total): a new series over the source's budget is rejected and counted; a replacement over it is kept; the gateway total counts `LatestBytes`, so D13's trim runs. `TestSnapshotLocal` (`fleet/cssa/query`): the local reader's `Snapshot` returns the same elements for the engine's own source. `TestSchemasMatchAppendixA` (S8) passes with the schema hash unchanged. Plants: the wire snapshot answering 3010 again; an element built from the state store with no stored members (position 0, no `seq`); a refused late sample replacing the series' record; `LatestBytes` left out of D27's total; a new key over the budget accepted |
| S36 | A named-source series read (`source` a managed server, not `*`) between a respawn's `PutCatalog` that replaces a descriptor and the new instance's first record: the read takes the source's current instance's series, stored under the replaced hash, and reads them with the source's current descriptor (`seriesOf(st, &d, &q)`, `fleet/cssa/query/gateway.go:153-157` at `41b0958`; record pass 33's follow-up; record pass 36, 2026-12-24, CS2 part (b) pass 4's stop 6) | decided (owner ruling, 2026-12-24, verbatim: "Same rule as '*' (Recommended)") — the named read reads each series against its stored hash's descriptor, as S11's `*` read does: checked (its `groupBy` and `filters` against that descriptor's dimensions), transformed and computed against `core.Stores.DescriptorAt(id, hash)`, never against the source's current descriptor. A series whose hash names no descriptor the source's catalog holds is left out, and the result carries `insufficientData: true`. The read still counts only the current instance (S11); an instance stores under one hash (its own changed hash is 3004, S4 and D26), so the series a named read takes share one descriptor. The result's other members are unchanged. The local reader's read is unchanged: `Register` never replaces (D26) | `TestGatewayNamedReadStoredHash` (`fleet/cssa/query`): instance 1 stores a gauge `svc.level` (hash h1) at two times; instance 2 replaces it with a sum of the same ID (h2) and stores nothing; a named `value` read of the source gives instance 1's series under h1 with the gauge's points over the window (read under h2's sum it gives one point, the latest); a source's stores whose `DescriptorAt` holds no descriptor for the current instance's hash give no series and `insufficientData`. A wire leg in `fleet/cssa/collect` (`cssa.series.read` naming the source) gives the same. Plants: the named read with the source's current descriptor (as at `41b0958`); a hash with no descriptor read under the current descriptor |
| W1 | Malformed frame: duplicate keys, invalid UTF-8, unknown member, depth > 32, over the ceiling; *record pass 34, 2026-12-24 (the code review of CS2 part (b) pass 3: no test pinned the envelope's version, and a mutant dropping `version != jsonrpcVersion`, `fleet/cssa/collect/conn.go:336` in pass 3's uncommitted tree on `87ea0b7`, passed every test):* a post-authentication frame whose `jsonrpc` is not `"2.0"` (`"1.0"`), or that has no `jsonrpc` | decided — closed before dispatch; ceiling checked before allocation. *Record pass 34 (no ruling needed; section 6's profile as written):* a `jsonrpc` other than `"2.0"`, or none, is closed before dispatch, as any other envelope that breaks the profile | `FuzzCSSAFrame`, `TestCSSAFrameRejects`; *record pass 34:* `TestCSSAFrameRejects` gains the `"1.0"` and missing-`jsonrpc` cases; `FuzzCSSAFrame`'s property gains the envelope: a frame `parseRequest` accepts is an object whose members are `jsonrpc` (`"2.0"`), `method`, `params` and an optional `id`, and no other; and the fuzz decodes an accepted frame's params with `decodeParams` into its method's params type (`cssa.catalog.put`, `cssa.export`, `cssa.heartbeat`): params it accepts name only that type's members. Plant: the version check dropped |
| W2 | After auth: a client notification; a batch (crypto review K9) | decided — only `cssa.heartbeat` on a producer default session is processed; any other client notification, `cssa.changed` and `cssa.closing` included, closes the connection; batch `-32600` | `TestNotificationProfile` |
| W3 | Schema hash at hello is the current release's, the previous release's, or neither | decided (owner ruling, 2026-12-12) Q5 — the first two are accepted and validated against their own DTOs; any other fails with 3002 `schema_mismatch`, no aliasing; checked from the hello alone, before the credential lookup, identically for unknown, revoked, producer, reader and control credentials (crypto review K3). *Record pass 22, 2026-12-22:* the check is 0044 A.6.1's `PreLookup` (its G40). The reply and the close after it are row A26 | `TestSchemaHashWindow`, `TestSchemaHashMismatch`. *Record pass 30, 2026-12-24 (owner ruling, verbatim: "All three as recommended (Recommended)"; the PLAN's CS2 part (b) pass 1, stop 6):* CSSA has no previous release, and `CSSAProtocol()` accepts the current hash only (`fleet/cssa/wire/protocol.go:74` at `042e3da`), so the plant could not be caught. `TestSchemaHashWindow` runs over a protocol built by `wire`'s unexported `cssaProtocol(accepted []string)`, which `CSSAProtocol()` calls with the current hash only, given the current hash and a synthetic previous one: both pass `PreLookup`; a third is 3002. Validation of the previous release's records against its own DTOs is vacuous until CSSA's second tag, as S24's comparison is. Plant: `preLookup` comparing the first accepted hash only, so the previous hash is refused |
| W4 | Empty request ID (review R44) | decided — `-32600` | `TestRequestIDNonEmpty` |
| W5 | Batch reaches 256 records or the frame minus the reserve (review R49) | decided — the exporter closes the batch at whichever comes first; the collector rejects a batch over either limit inside a well-formed frame with 3008; a frame over the ceiling is closed (W1) | `TestBatchSplitsAtEitherLimit` |
| W6 | Producer opens the log connection; a second log session for the same credential | decided (Q10 C1) — `profiles: ["logs"]` gets its own session, reader, budget and ring; one live session per credential and profile, the older sent `cssa.closing` `superseded` and closed | `TestLogProfileSeparateSession` |
| W7 | Log batch reaches 256 records, 64 KiB encoded, or 200 ms; an ERROR record is queued | decided (Q10) — flushed at whichever comes first; ERROR and FATAL flush at once; record *i* has `seq = firstSeq + i` | `TestLogBatchFlush` |
| W8 | Four `cssa.logs.append` requests in flight; the log queue fills | decided (Q10 F1) — no fifth is sent; the queue absorbs under the pressure policy; `Emit` never blocks | `TestLogPipelineWindow` |
| W9 | Collector rejects some records of an append | decided (Q10 F1) — named with reasons, never retried; the rest accepted; a retryable error replays the unacknowledged batches unchanged | `TestLogPartialRejectionNotRetried` |
| W10 | Log records sent on a default session; `cssa.export` or `cssa.catalog.put` on a log session | decided — 3009 `forbidden` | `TestProfileMethodScoping` |
| W11 | A burst of 10,000 log records while metrics and heartbeats flow | decided (Q10 C1) — the default session's heartbeats and exports keep their cadence; the source never goes stale because of logs | `TestLogBurstDoesNotDelayTelemetry` |
| W12 | A log batch or record carrying a resource, `source`, `instanceId`, `managedServer`, `observedTime`, `channel` or `skewed` member (crypto review K11; re-check Q-E); a `cssa.export` record carrying `managedServer`, `observedTime`, `channel`, `skewed` or `position` (full review F17) | decided — rejected by the schema of the wire record, which holds no stored member; the collector stamps the stored members (A.2) from its table and the hello-bound `instanceId` | `TestLogResourceStampedByCollector`, `TestExportRefusesStoredMembers` |
| W13 | A producer coalesces or sheds records before sending, on either channel; a `seq` goes missing that no batch reports (second re-check P-4(c)) | decided — the next batch on that channel reports the ranges in `gaps` with `superseded` or `shed`, once each; readers see those reasons; an unreported missing `seq` is `unknown`. *Record pass 28, 2026-12-23 (row P14):* the default lane sheds only at 4,096, its queue full, so the test's burst is 4,200 gauge records (pass 6's 4,000 passed the 3,687 the reserve left); its assertions do not change | `TestProducerReportsGapReasons` |
| W14 | `AuthResult.limits.heartbeatSeconds` for a producer default session; for a producer log session; for a reader or control session (second re-check follow-up 1; full review F4) | decided (gap fill, owner ruling Q21) — equals the `expectedIntervalSeconds` accepted at hello, and the idle producer heartbeats at it on that session; 0, and the log session never heartbeats (a heartbeat there closes it, A.9 step 6); 0 | `TestAuthLimitsHeartbeatSeconds` |
| W15 | The log channel's last records are shed and no later log batch follows, so no `gaps` report reaches the collector; `HeartbeatParams.seqHighWater` covers the default channel only (second re-check follow-up 4) | decided (owner ruling, 2026-12-12, Q22) — a gaps-only `cssa.logs.append`: with records shed and nothing else to send, the log exporter sends one with no records and only a `gaps` list, on the 200 ms flush timer; `records` is 0–256 and may be empty only when `gaps` is present; both empty is 3005 `invalid_record`; `HeartbeatParams.seqHighWater` stays default-channel only. *Record pass 26, 2026-12-23 (owner ruling, verbatim: "Fix the test (Recommended)"):* the test was intermittent, 3 of 300 runs on pass 3's code and 5 of 300 on pass 4's: its last wait could return before the log lane started the 200 ms gaps-only timer (`gapsSince`, `lane.go:395-396` in pass 4's tree), so no gaps-only append had been sent when it read the appends. The exporter's behaviour is unchanged | `TestLogGapsOnlyAppend` (*record pass 26:* before its final advance it waits until the log lane has started the gaps-only timer; its assertions are unchanged; its fix is checked by a `-count=300` repeat in the PLAN's pass 5; *CS2 part (a) pass 5, 2026-12-23:* the wait also ends when no shed range is pending, because the timer can already have fired and sent the report: the `gapsSince` wait alone hung 8 of 300 runs; see the PLAN's pass 5 entry) |
| W16 | A forwarded log record carrying `parentSpanId`, `sessionId` or `operationId` (full review F16) | decided — carried as `LogEntry` members (≤ 128 bytes for the two IDs) and stored; never dropped or rejected | `TestLogEntryCorrelationMembers` |
| W17 | A producer gap range that includes a `seq` carried in the same batch; one that reaches or lies above the batch's bound (its highest `seq`; in a gaps-only `cssa.logs.append`, its `firstSeq`, the producer's next unsent `seq`), and a gaps-only append's range ending at `firstSeq` − 1 (second delta check); a default-channel range naming a coalesced `seq` that lies between the batch's own records (delta check D-1); that overlaps numbers accepted in an earlier batch; reported twice; for a batch dropped from the outbox after it was sent; naming a range the collector marked `unknown` (full review F23) | decided — 3005; 3005, and the range ending at `firstSeq` − 1 accepted; the batch accepted and the range stored as `superseded`; ignored for the accepted numbers, which keep their records, and counted, never refused; ignored; `shed` reported only for numbers never acknowledged, accepted ones kept; re-labelled with the reported reason | `TestProducerGapEdges` |
| W18 | A `cssa.logs.append` whose `firstSeq` plus its record count, less one, is over A.1's `seq` bound (9,007,199,254,740,991), including a sum that wraps the unsigned 64-bit range: the collector computes each record's `seq` and the batch's highest unchecked, `p.FirstSeq+uint64(i)` and `p.FirstSeq+uint64(len(p.Records))-1` (`fleet/cssa/collect/ingest.go:534,538` at `41b0958`), so a `firstSeq` near 2^64-1 stores records at seq 0 upward (record pass 36, 2026-12-24; pass 4's delta review; the overflow class of W13's fix) | decided (A.1's `seq` bound and S3's rule; no ruling needed) — 3005 `invalid_record` (pointer `/firstSeq`) and nothing stored, checked before any sum is formed: a non-empty append whose last record's `seq` would be over the bound, and a gaps-only append whose `firstSeq` is over the bound. An append whose last record's `seq` is exactly the bound is accepted | `TestLogsAppendSeqBound` (`fleet/cssa/collect`): `firstSeq` 9,007,199,254,740,991 with one record is accepted; with two records, 3005; `firstSeq` 2^64-1 with two records, 3005 and no record stored (none at seq 0); a gaps-only append with `firstSeq` 2^53, 3005. Plants: the bound check removed (the 2^64-1 batch stores at seq 0); the check off by one (the one-record batch at the bound refused) |
| A1 | Handshake | decided — 0044 A.6 construction with the A.9 CSSA delta and `cssa/1` labels; re-derived vectors committed; cryptographically reviewed 2026-12-12. *Record pass 22, 2026-12-22 (owner ruling, verbatim: "One contract; CSSA's A.9 conforms (Recommended)"):* the construction is 0044 A.6.1's shared contract with CSSA's settings. A.9's three members sit at its extension point after `result.serverNonce`, and C1 to C3 are recomputed (A.9, "Vectors, record pass 22"), ~~C1's TH `f3786f25…ca66d`~~ now `4843afe8…db942`. They were derived two ways and matched byte for byte. The 2026-12-12 review covered the earlier order; row A27 is open. *Record pass 23, 2026-12-22 (owner ruling, verbatim: "Accept all seven (Recommended)"):* A27 is decided, the moved transcript independently re-derived. CSSA's labels follow 0044 G35's rule: non-empty, each prefixed `cssa/1` and a space, none equal to an HFSC label | `TestCSSAHandshakeVectors`: C1 to C3 through the committed `handshake.Transcript`, CSSA's `Protocol.Extend` and `handshake.MAC`, with 0044's V1 reproduced through the same calls as the control. Plants: one byte of `"cssa/1 server proof"` changed; `expectedIntervalSeconds` left out of X; X spliced in before the result's members, A.9's superseded order, so C1's TH is `f3786f25…` again. *Record pass 23:* `TestHandshakeLabelsDistinct` (`fleet/cssa/wire`; 0044 G35's test and plants) |
| A2 | Producer credential delivery; a malformed value | decided (owner ruling, 2026-12-12) Q1 — `MCP_CSSA_CREDENTIAL=<id>.<secret>`, read once and unset by `CredentialFromEnv`; a malformed value is an error and never logged | `TestCredentialFromEnvUnsets` |
| A3 | Producer claims another server's `serviceName` | decided — kept as a claim only; records are stamped with the collector's managed name | `TestSourceBindingStamp` |
| A4 | Record or heartbeat with an `instanceId` other than the one bound at hello (review R41) | decided — rejected | `TestInstanceIdBoundAtHello` |
| A5 | Peer PID is not the spawned child (a wrapper, a container) | decided (owner ruling, 2026-12-12) Q7 — accepted; the PID is recorded for diagnostics only and the credential is the gate | `TestPeerPIDDiagnosticOnly` |
| A6 | Hello asks for another role; reader credential used to export; producer credential used to read; control session calling a read, export, catalog or log method; a producer or reader session calling `cssa.control.setLevel` (review R2, R27; crypto review K14; from 0046's former row L16) | decided — role comes from the credential table only; a method outside the role gets 3009 `forbidden` | `TestRoleFromCredential`, `TestRoleScoping` |
| A7 | Child exits | decided — its credential is revoked; sessions are closed. *Record pass 34, 2026-12-24 (A38):* `Revoke` takes a context, `Revoke(ctx context.Context, id string) error`; its sessions are notified at once and closed, bounded by the context | `TestCredentialRevokedOnExit`; *record pass 34:* `TestSlowPeerCloseBounded`'s `Revoke` leg (A38) |
| A8 | Authentication or schema failure | decided — no fallback to any other carrier, loopback included (Q12); local collection continues; `upstream: unavailable` | `TestNoFallbackCarrier` |
| A9 | Credential or reader secret in a log, frame tap, or record | decided — never; trace-level canary as in 0044 A5 | `TestCSSACredentialCanaryAbsent` |
| A10 | Producer reconnects more than 4 times; an attempt over the limit; two processes sharing one credential (review R2; crypto review K4) | decided — admitted; the rate is checked before any eviction and counts admitted sessions only, sliding 60 s across both profiles; over 10, `busy` with `retryAfterMs` and the live session is kept; a newest-wins close sends `cssa.closing` `superseded`, and emits `cssa.session.superseded`, with `sameInstance` false when the `instanceId` differs. *Record pass 34, 2026-12-24 (A38):* `Authorize` does not wait for the older session's `cssa.closing` and close, which run on their own goroutine; the event is emitted before `Authorize` returns | `TestProducerReconnectsBeyondFour`, `TestReconnectLimitBeforeEviction`; *record pass 34:* `TestSlowPeerCloseBounded`'s newest-wins leg (A38) |
| A11 | Two or more dashboards read at once (review R2) | decided — up to 8 concurrent sessions per reader credential, no newest-wins; a ninth gets `busy` | `TestConcurrentReaderSessions` |
| A12 | A hello member (`schemaHash`, `instanceId`, `expectedIntervalSeconds`, `credentialId`) altered in transit (review R2) | decided — the proof fails; the connection closes. *Record pass 22, 2026-12-22 (the same ruling):* `credentialId` is in T_A6's credential slot, and the other three are X's members 1 to 3 (0044 A.6.1). The outcome is unchanged | `TestHelloMembersInTranscript`, each of the four altered after the proofs were computed, through `handshake.Transcript` and CSSA's `Extend`. Plants: `schemaHash` changed after the proofs still verifies (A.9's own plant); `Extend` returning X without `instanceId` |
| A13 | Dashboard reads `current.json` naming a dead instance (review R17) | decided — ignored; collector reported unavailable. *Record pass 30, 2026-12-24 (owner ruling, verbatim: "Build lock; add ipc name setting (Recommended)"):* dead means the named instance's `LOCK` is free or absent (rows A31 to A34); a held `LOCK` is followed (A32) | `TestDashboardDiscoveryPointer`; *record pass 30:* with A31 to A34's cases |
| A14 | Hello offering `["logs"]` with an unknown, revoked, producer, reader or control credential; an offer that is not exactly one of `default` or `logs` (crypto review K1) | decided — the selection equals the offer and depends on nothing else; the hello result has the same shape, selection and lengths in every case, and only `serverNonce` and `serverProof` differ; a reader or control credential offering `logs` gets the dummy key; any other offer fails the schema and closes, the same for every credential; the client requires `result.profiles` to equal its offer. *Record pass 22, 2026-12-22 (the same ruling):* the selection is 0044 A.6.1's `SelectEcho` (its G38). The client's equality is A.6.1's check under `SelectEcho` (its G39): the same length and the same elements in the same order, else no auth. The outcome is unchanged | `TestCSSAProfileSelectionCredentialIndependent` (the collector's selection for an unknown, revoked, producer, reader and control credential, `["default"]` and `["logs"]` each; the client given `[]`, `["default","logs"]` and `["logs"]` for an offer of `["default"]`). Plants: the selection depends on the role; the client accepts `[]` for `["default"]`, which the pass 1 probe saw at `c43562c` |
| A15 | A gateway MCP tool, or code reachable from a tool handler, opening `control.json` or calling `cssa.control.setLevel` (crypto review K5) | decided (owner ruling, 2026-12-12, Q13, carried in 0047 as row U2) — the control credential is never reachable from a tool, and a gate fails on any such path. The agent-dial case moved to 0047 row V7 | `TestControlCredentialNotReachableFromTools` |
| A16 | Producer hello with only one of `instanceId` and `expectedIntervalSeconds`; reader or control hello with either; an interval not in its shortest decimal form (crypto review K2) | decided — not usable, dummy key; the interval is encoded as its shortest decimal ASCII; a planted `10.0` changes the vectors. *Record pass 22, 2026-12-22 (the same ruling):* role fit is evaluated in 0044 A.6.1's `UsableHello`, which reads the hello's members from `Hello.Ext`. `dec(n)` is X's member 3; LP("") stands for an absent member. A planted `10.0` changes the recomputed C1 (checked in the derivation script). A `10.0` on the wire never reaches T: the decode refuses it (A24) | `TestHelloRoleFit`, `TestCSSAHandshakeVectors`. Plants: a producer hello with only `instanceId` usable; the interval encoded as `10.0`, and the vectors do not change |
| A17 | Log hello with a producer credential whose `logsAllowed` is false; no v1 spawn mints one, because only an orchestrated server gets a credential, always with `logsAllowed` (crypto review K12; owner rulings Q23 and Q28) | decided — not usable, dummy key; its default session is unaffected | `TestLogsAllowedInUsable` |
| A18 | Unknown credential, revoked credential, role mismatch, profile not allowed, logs not allowed (crypto review K17) | decided — one code path: `usable` is evaluated in full, with no early return, before the proof is computed; identical bytes and close behaviour on failure. *Record pass 22, 2026-12-22:* `usable` is 0044 A.6.1's `UsableHello`, which the Machine calls for an unknown credential too (`found` false; its G37), so an unknown credential takes the same path | `TestUnknownGrantSameCodePath` (CSSA cases) |
| A19 | Pre-auth flood: 16 slots busy and 64 queued; a client holding a slot without sending; a connection queued 10 s (crypto review K10) | decided (owner ruling, 2026-12-12) Q14 — the oldest queued connection is closed to admit the new one; A.6's 2 s first-frame and 10 s handshake timers start at the slot and close the stuck client; a connection queued 10 s is closed. *Record pass 7, 2026-12-18:* the queue mechanism is built in 0044's PS (0044 row G10, owner ruling "Implement the queue in PS now (Recommended)"), so CS2 sets 16 slots, a queue of 64 and the 10 s queue wait on `fleet/internal/ipc` and tests them here, editing nothing under `fleet/internal/` | `TestPreAuthQueueEvictOldest` |
| A20 | `reader.json` or `control.json` pre-exists, or is created by another process first; the run directory is not `0700` (crypto review K13); *record pass 34, 2026-12-24 (the code review of CS2 part (b) pass 3: on Windows an existing run directory was accepted with any DACL, `fleet/cssa/collect/runfiles_windows.go:52` in pass 3's uncommitted tree on `87ea0b7`, and the test's Windows directory leg was empty, `runfiles_windows_test.go:53`):* on Windows, a run directory that exists before the start | decided — creation fails closed with `O_CREAT` and `O_EXCL` at `0600` and the endpoint does not accept; never a `chmod` after the write. *Record pass 34 (no ruling needed; "not private" on Windows, which has no mode bits):* an existing run directory is private when its DACL is protected (it inherits no entry) and holds exactly one entry, an allow entry for the current user's SID: the DACL the collector creates the directory with. Any other existing directory, or one whose DACL cannot be read, fails the start closed: nothing is bound and its DACL is not changed | `TestRunFilesCreatedPrivate`; *record pass 34:* its Windows directory leg (on the Windows laptop): a run directory made before the start with an inherited DACL fails the start closed, nothing is bound, and its security descriptor is unchanged. Plant (Windows): the existing directory's DACL check removed. *Record pass 34, its delta review (2026-12-24; no ruling needed: the inherited-DACL leg is refused by the protected check first, so the entry count and the SID check were untested):* `TestRunDirDACLRefused` (Windows): a protected DACL naming another trustee alone (`D:P(A;OICI;FA;;;BA)`) and a protected two-entry DACL (the current user's entry and a second) are each refused the same way. Plants (Windows): the SID check alone removed; the entry count alone removed |
| A21 | A third dashboard process opens a control session while two are live (section 7; A.9 step 5; second re-check follow-up 1) | decided (gap fill, owner ruling Q21) — after the proof is verified, 3001 `busy` with `retryAfterMs`, and that connection closes; the two live control sessions and the third process's reader session are unaffected | `TestControlSessionCap` |
| A22 | The primary collector (section 7, "Primary and secondary") writes `current.json`; a dashboard of the same user discovers a live collector (section 7; second re-check follow-up 1) | decided (gap fill, owner ruling Q21) — written by the primary only (A23); atomically (temporary file, sync, rename) with `instanceId`, `endpoint`, `readerCredentialPath` and `controlCredentialPath`; the dashboard reads the pointer, then both credential files from the named paths. *Amendment, 2026-12-30 (0063 row O24, owner ruling, verbatim: "Own collector per server (Recommended)"):* "written by the primary only" holds per CSSA root: a standalone server's own collector writes the `current.json` under that server's own root, and MagicTools' primary writes MagicTools'. No pointer names another server's collector. *Amendment, 2026-12-30 (0063 row O26, owner ruling, verbatim: "Lock inside collect.Start (Recommended)"):* `Start` holds a lock at the root while it may write the pointer, so no second collector under that root overwrites it (section 7; `TestCollectStartRefusesSecondInstance`) | `TestDiscoveryPointerContents` |
| A23 | A second MagicTools instance starts while a primary is listening, and spawns children; the primary then exits (full review F9) | decided (owner ruling, 2026-12-13, Q24) — the secondary runs a local engine only: no collector, no CSSA endpoint or credentials, no write to `current.json`, and its children get no CSSA variables (0044 section 14's degraded mode); it is never promoted, so the pointer keeps naming the primary's instance, and once that instance is dead a dashboard ignores it (A13). *Amendment, 2026-12-30 (0063 row O24, owner ruling, verbatim: "Own collector per server (Recommended)"):* unchanged for MagicTools' instances. A server run standalone runs its own collector under its own root (section 7). Whether a child of a MagicTools secondary, which gets no CSSA variables, then counts as standalone, and which instance runs the collector when several instances of one server run, is 0063's open row O25. *Amendment, 2026-12-30 (0063 row O25, owner ruling, verbatim: "First instance owns it (Recommended)"):* ruled: this row's rule applies per server root (section 7). A MagicTools secondary's child is treated as any standalone instance, so it runs its server's collector only as the first instance under that server's root, and it stays outside MagicTools' fleet view. Where the per-root election runs is ~~0063's open row O26~~ ruled. *Amendment, 2026-12-30 (0063 row O26, owner ruling, verbatim: "Lock inside collect.Start (Recommended)"):* in `collect.Start` (section 7; `TestCollectStartRefusesSecondInstance`) | `TestSecondaryInstanceHasNoCollector` |
| A24 | A hello that fails A.4's `HelloParams`: a required member missing (`schemaHash`, `credentialId`, `clientNonce`); a member malformed (a pattern broken, an interval outside 2–30); an unknown member (`grantId`, `role`); a duplicate member; a member over its schema bound; the interval as a non-integer literal (`10.0`, `1e1`, `"10"`) or `-0` (record pass 22, 2026-12-22; 0044 A.6.1's hello decoding). *Record pass 23, 2026-12-22 (the A27 review's case 3):* `null` for any member or list element | decided (A.9 step 2a, unchanged; owner ruling "One contract; CSSA's A.9 conforms (Recommended)") — CSSA's `DecodeHello` refuses it, and the connection closes with no response. This happens before the 3002 check, the lookup and any proof, the same for every credential. The probe of 2026-12-22 showed `encoding/json/v2` refusing `10.0`, `1e1`, `1.0e1`, `10.5` and `"10"` for an int member. `-0` decodes as 0, which the 2–30 range refuses. A frame over 4 KiB is closed earlier, unread (A.9 step 0). *Record pass 23 (owner ruling, verbatim: "Accept all seven (Recommended)"):* `null` is refused too. `encoding/json/v2` decodes `null` into a value field as absent (the review's probe, `<scratch>/a27-review/probe.out` line 1), so `DecodeHello` checks for it. CSSA's decoder refuses every hello its committed `HelloParams.json` refuses. The one documented divergence is the integer literal form: the schema's `integer` admits `10.0`, `1e1` and `1.0e1`, which the decoder refuses (0044 G42) | `TestCSSAHelloDecodeCloses`: one case per input, each with a known credential and an unknown one, no reply either way, and a counting lookup that sees no call. Plants: `DecodeHello` without `RejectUnknownMembers`; the interval decoded as a float. *Record pass 23:* `TestCSSAHelloDecodeCloses` gains a `null` case for each member and for a list element; `TestCSSAHelloSchemaDecoderAgree` (`fleet/cssa/internal/schema`, an external test package, where X3 allows `jsonschema-go`): one table of hellos, valid and invalid, through `HelloParams.json` and through `DecodeHello`; every disagreement is in the documented set, and any other fails, naming the hello. Plants: `null` read as absent (the check removed); the decoder's interval range narrowed to 2–29, so a schema-valid hello is refused outside the set |
| A25 | A wrong client proof, or a credential that is not usable, while that credential's cap is full: a producer over 10 admissions in 60 s, a ninth reader session, a third control session (record pass 22; A.9 step 5, "Busy replies come only after the proof is verified") | decided (A.9 step 5, unchanged; 0044 A.6.1's post-proof refusal, its G41) — the connection closes with no response, never 3001: `Authorize` runs only after the proof verifies and `usable` is true. A proven client at the cap gets 3001 `busy` with `retryAfterMs`, then a close (A10, A11, A21) | `TestBusyOnlyAfterProof` (each role at its cap: a wrong proof gets no reply; the right proof gets 3001). Plant: the cap checked before the proof |
| A26 | `schemaHash` outside {current, previous}: what follows the 3002 reply (record pass 22) | decided (A.9 step 2b, unchanged, with 0044 A.6.1's pre-lookup refusal, its G40) — the reply is a JSON-RPC error with the hello's `id` and code 3002, its `data` per A.5. The connection then closes: no result exists to authenticate against, and a second hello closes anyway. The bytes are the same for every credential, known or not | `TestSchemaHashMismatch` (extended: the reply's `id` and code, then EOF, for a known and an unknown credential; no lookup call). Plant: the connection kept open after the reply |
| A27 | The 2026-12-12 cryptographic review covered A.9's earlier member order. Record pass 22 moves the three members to 0044 A.6.1's extension point and recomputes C1 to C3. The same pass derived them two ways (a Python script; a scratch Go test through the committed package) and both matched; that work is this pass's, not an independent review's (record pass 22) | decided: independently re-derived (record pass 23, 2026-12-22; owner ruling, 2026-12-22, verbatim: "Accept all seven (Recommended)"; record pass 22's outcome, struck: ~~**open** — whether the moved transcript, with A.6.1's extension rule, needs its own review before CS2 resumes, and what kind. The question goes to the owner; CS2 part (a) does not resume until it is ruled~~) — an independent review worked from the record text alone. It re-derived the 29 recorded values of V1, V2 and C1 to C3, old and new (`len(T)`, TH and both proofs), and each matched; V2 with `TH₁` in hex did not, so `LP(TH₁)` takes the raw digest (0044 A.6's clarification). It rebuilt 200,000 random transcripts exactly, with framing bytes inside members and 0 to 3 X members, found 24 (label, T) MAC inputs all distinct, and found no HFSC proof usable as a CSSA proof (`<scratch>/a27-review/rederive.out`, `injectivity.out`, each "FAILURES: none"). Its seven missing cases are rows A28 and A29, A24's `null` case, A1's label rule, and 0044's G37, G38 and G44 | None of its own: the vectors stay pinned by A1's `TestCSSAHandshakeVectors`; the review's evidence is `<scratch>/a27-review/` |
| A28 | A CSSA `Protocol` with a hook left nil (`DecodeHello`, `PreLookup`, `UsableHello`, `Extend`, `Authorize`) or `Selection` left at `SelectIntersect`: the package would fall back to HFSC's decode, `usable` and intersection (the A27 review's case 2; record pass 23, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Accept all seven (Recommended)") — CSSA's settings come from one constructor, `CSSAProtocol()` in `fleet/cssa/wire`, the CSSA package both CS2 parts already import. It sets the labels, `Selection: SelectEcho`, `Extend`, `DecodeHello`, `PreLookup` and `UsableHello`; the collector adds `Authorize`, which needs its credential table, and the exporter's `Client` uses the constructor as it is. The collector refuses to start, with an error naming the missing setting, unless all five hooks are set and `Selection` is `SelectEcho` | `TestCSSAProtocolComplete` (`fleet/cssa/collect`: the protocol the collector builds has every hook set and `SelectEcho`; the collector's start check, given that protocol with each of the five hooks nilled in turn and with `SelectIntersect`, returns an error naming it, and nothing listens). Plants: `PreLookup` left unset in `CSSAProtocol()`; the start check returning nil |
| A29 | A credential that changes between its hello and its auth: revoked (a producer whose child exited) or no longer usable; concurrent auths of one credential at its cap (a ninth reader, a third control session, an eleventh producer admission in 60 s) (the A27 review's case 4; A.9 step 5; record pass 23) | decided (the same ruling) — CSSA's `Authorize` re-reads the credential's table entry under the collector's lock. A credential revoked or no longer usable closes with no response (`Authorize` returns an error; 0044 G41), and no session is counted. The cap check and the increment (A10's rate, A11's eight readers, A21's two control sessions) are one critical section, so concurrent auths never admit past the cap; each refused one gets 3001 `busy` (A25) | `TestRevokedBetweenHelloAndAuth` (`fleet/cssa/collect`: the credential revoked after the hello reply; the right proof gets no reply, then EOF, and no session); `TestConcurrentAuthsAtCap` (race: 16 readers of one credential prove at once, 8 admitted and 8 get 3001; 4 control sessions, 2 and 2; 12 producer auths of one profile within 60 s, 10 admitted and 2 get 3001). Plants: `Authorize` deciding from the `Grant` in `AuthContext`, not the table; the check and the increment in two critical sections with a barrier between them |
| A30 | `ExporterOptionsFromEnv` with `MCP_CSSA_ENDPOINT` set and no `MCP_CSSA_CREDENTIAL`, or the credential and no endpoint (delta follow-up 4; record pass 25) | decided (owner ruling, 2026-12-22, verbatim: "Make them rows + tests (Recommended)") — `ErrInvalid`, naming both variables; nil options and false, so nothing is exported. A lone credential is still unset from the environment first (A2) (built: `fleet/cssa/credential.go:149-160`, at the pass 3 tree) | `TestExporterOptionsFromEnvNeedsBoth` (`fleet/cssa`). Plants: only one present returns `(nil, false, nil)`, silently local; the pair check moved before `CredentialFromEnv`, so a lone credential stays in the environment |
| A31 | The CSSA instance `LOCK` absent: a starting instance before its `LOCK` exists; an instance directory that a clean `Shutdown` removed; a `LOCK` that `Run` cannot create or lock (record pass 30, 2026-12-24; the PLAN's CS2 part (b) pass 1, stop 3: section 9 gives CSSA 0044 section 4's lock rule, and at `042e3da` the engine took no lock, `fleet/cssa/engine.go:257-263`) | decided (owner ruling, 2026-12-24, verbatim: "Build lock; add ipc name setting (Recommended)") — 0044 section 4's mechanism: `Run` makes the instance directory and `VERSION`, creates `LOCK.new` with `O_EXCL`, takes an exclusive advisory lock on it without waiting (~~`unix.Flock` with `LOCK_EX\|LOCK_NB`; `LockFileEx` exclusive and fail-immediately on Windows~~ *record pass 32, 2026-12-24 (owner ruling, verbatim: "Accept both; amend the record (Recommended)"):* `syscall.Flock` with `LOCK_EX\|LOCK_NB` on Unix; `LockFileEx` and `UnlockFileEx` exclusive and fail-immediately on Windows, loaded from kernel32 through `syscall.NewLazyDLL` and resolved at first use, because X3's `TestCSSAImportBoundaries` allows `golang.org/x/sys` in `runtimemetrics` and `collect` only; the mechanism is unchanged and X3 is unchanged), and only then renames it to `LOCK` (0044 row S16). The primitives are in a new `fleet/cssa/internal/lock`, since `fleet/hfsc`'s `lockFile` is unexported (`fleet/hfsc/sys_unix.go:19`, `sys_windows.go:13`). `current.json` is written only after the `LOCK` is held, so A13's read judges a pointer whose instance directory or `LOCK` is absent dead. A `LOCK` that `Run` cannot create or lock is an emergency diagnostic, as the directory error is (`fleet/cssa/engine.go:242-246`), and the engine runs local; `collect` refuses to start on an engine that holds no `LOCK`, with an error naming it, and nothing listens. *Record pass 31, 2026-12-24 (row A36):* the refusal comes once `Run`'s attempt has failed; before the attempt ends, `collect` waits | `TestInstanceLockAbsent` (`fleet/cssa/collect`: a pointer to a removed instance directory, and to one with no `LOCK`, each reported unavailable with no dial; a start on an engine whose `LOCK` was not taken returns the error and binds nothing). Plants: an absent `LOCK` judged live; `collect` starting on an engine with no `LOCK`. *Record pass 31:* the start's leg is an instance directory whose `LOCK` `Run` cannot take, so the attempt has ended (A36 covers the wait) |
| A32 | `current.json` names an instance whose `LOCK` is held (record pass 30, 2026-12-24) | decided (owner ruling, 2026-12-24, verbatim: "Build lock; add ipc name setting (Recommended)") — live: the read follows the pointer and dials its endpoint; a dial that fails is reported unavailable, as A13's outcome. The probe tries the lock without waiting and never blocks | `TestInstanceLockHeld` (`fleet/cssa/collect`: a live collector's pointer followed and its reader reached; a held `LOCK` with no listener reported unavailable after the dial fails). Plant: a held `LOCK` judged dead |
| A33 | `current.json` names an instance whose `LOCK` exists and is free: its process ended without `Shutdown` (record pass 30, 2026-12-24) | decided (owner ruling, 2026-12-24, verbatim: "Build lock; add ipc name setting (Recommended)") — dead: the pointer is ignored, no dial is made, and the collector is reported unavailable (A13). The read removes and unlinks nothing (the janitor is A35), and releases its own probe lock before it returns, as 0044's `probeDead` does (`fleet/hfsc/janitor.go:63`) | `TestInstanceLockStale` (`fleet/cssa/collect`: a pointer to an instance whose `LOCK` exists unlocked, reported unavailable with no dial; the `LOCK` and the directory still present after the read; a second read gives the same answer). Plants: a free `LOCK` judged live by its presence; the probe's lock kept, so the second read finds it held and dials |
| A34 | One `LOCK` met by more than one party at once: a probe while the instance starts; two probes at once; a probe during `Shutdown` (record pass 30, 2026-12-24) | decided (owner ruling, 2026-12-24, verbatim: "Build lock; add ipc name setting (Recommended)") — a starting instance's `LOCK` is locked before it has its name (A31), and `current.json` is written after it is held, so no probe judges a live instance dead. A probe that finds the `LOCK` held by another probe judges it live, and its dial decides (A32). `Shutdown` unlocks and closes the `LOCK` after its flushers (the collector among them) and the workers' join, then removes the instance directory (`fleet/cssa/engine.go:336-338`), so a probe in that window judges it dead, which it is. The owner never locks again, so no probe can block it. *Record pass 31, 2026-12-24 (owner ruling, verbatim: "All as recommended (Recommended)"; the missing-case review's G7, and its finding that this row's first plant is caught by a probe loop only by chance):* on Windows a probe that holds `LOCK` open during `Shutdown`'s remove makes it fail with a sharing violation, and the directory is left for A35's janitor (A37); so on Windows the claim after `Shutdown` returns is that the `LOCK` is free and a probe reports dead, not that the directory is gone. `fleet/cssa/internal/lock` calls an unexported step hook between its steps (`LOCK.new` created, locked, renamed to `LOCK`), as HFSC's `s.h.step` is (`fleet/hfsc/store.go:27-32`, `:379-380`, at `042e3da`), so a test can pause a starting instance at each step | `TestInstanceLockConcurrent` (`fleet/cssa/internal/lock` and `fleet/cssa`: a probe loop beside 50 `Run` and `Shutdown` cycles never finds a free `LOCK` under its final name while the engine runs; two probes of a free `LOCK` at once each answer dead or live, never an error; after `Shutdown` returns, the directory is gone), under `-race -count=50`. Plants: `LOCK` renamed before it is locked; the `LOCK` released before the flushers run. *Record pass 31:* the first plant is caught at the step hook, not by the probe loop: paused after the rename, a probe finds `LOCK` held, and under the plant finds a free `LOCK` under its final name. A Windows leg, run natively on the Windows laptop: a probe holds `LOCK` open across `Shutdown`; once `Shutdown` returns, the `LOCK` is free and a probe reports dead. Plant: on Windows, `Shutdown` leaving the `LOCK` locked when its remove fails (the probe reports live). *Record pass 33, 2026-12-24 (owner ruling, verbatim: "Fix the test; add the file (Recommended)"; the option read: "Fix the test so each cycle waits for the prober to let go, repeat the leg on Windows, and add query/derived.go to the Files list in the same record pass as gap b. Then the code review and commit."; CS2 part (b) pass 3's finding 4: on the Windows laptop the 50-cycle leg's `os.RemoveAll` of an instance directory, `fleet/cssa/internal/lock/lock_test.go:142`, failed with a sharing violation, because the leg's prober could still hold that directory's `LOCK` open in `Dead` after the cycle cleared it):* the outcome is unchanged; the test is fixed. The prober loads the running directory and probes it under a mutex, and each cycle clears the running directory while holding that mutex, before its `Release` and remove, so no probe of that directory is in flight when it is removed (synchronisation, no sleep). The leg repeats at `-count=50` natively on the Windows laptop |
| A35 | Dead CSSA instance directories, and their temp-fallback socket directories, left behind (record pass 30, 2026-12-24; CS1's deviation 1 gave the janitor to CS2, whose steps did not name it) | decided (owner ruling, 2026-12-24, verbatim: "Build lock; add ipc name setting (Recommended)"; the janitor gets a row in a later named phase) — built in CS3, before CSSA's tag: a running engine that takes `<cssa-root>/janitor.lock` without waiting removes each instance directory whose `LOCK` is free, at once (CSSA keeps nothing durable there, so no TTL applies), and the temp-fallback directory its `run/endpoint` names when that is a `cssa-` directory directly under the temp directory, owned by the user. An instance whose `LOCK` is held, or that has no `LOCK` yet (a starting one holds `LOCK.new`), is never touched, as 0044's `probeDead` treats an absent `LOCK`; A31's reader judges absent as dead only because the pointer is written after the lock. Until CS3, dead directories stay, and A13 ignores them (A33). *Record pass 31, 2026-12-24 (owner rulings, verbatim: "Confirm, count runs in the cap", which confirms the janitor in CS3, and "All as recommended (Recommended)" for the missing-case review's G7):* it stays CS3's, before CSSA's tag. A directory that `Shutdown` could not remove on Windows (A37) keeps its `LOCK`, free once the probe closes, so this rule reclaims it. *K8, 2026-12-25 (owner ruling):* the janitor and `Shutdown` remove `LOCK` last, a lockless directory older than 10 minutes is also reclaimed, and the janitor runs once in `Run`, skipping its own directory (row K8). *Note, 2026-12-27 (owner ruling, verbatim: "Split by OS (Recommended)"; CS3 pass 2's finding W1 (i)):* the temp-fallback clause applies off Windows only. On Windows the collector's endpoint is a named pipe, never a socket directory, so the janitor's owner check (`ownedByUser`, `fleet/cssa/janitor_windows.go`) is false there and no `cssa-` temp directory that `run/endpoint` names is ever followed or removed; the instance directory itself is reclaimed as above | `TestDeadInstanceReclaimed` (`fleet/cssa`, CS3). *Note, 2026-12-27:* its temp-fallback case runs off Windows only; on Windows the same case asserts that the `cssa-` temp directory is neither removed nor offered to the remove hook; plant (Windows): `ownedByUser` true on Windows, so the temp directory is followed. Plants: a locked instance removed; an instance with only `LOCK.new` removed; the temp-fallback directory left behind; an `endpoint` naming a directory outside the temp directory followed. *Record pass 31:* a Windows leg on the Windows laptop: a directory left by a refused remove is reclaimed. Plant: a directory left by a refused remove skipped |
| A36 | `collect` started before the engine's `Run` has taken its `LOCK` (a caller runs `go e.Run(ctx)` and then starts `collect`); started on an engine whose `Run` fails to take it; on an engine shut down before `Run` (record pass 31, 2026-12-24; the missing-case review's G6: `Run` blocks, `fleet/cssa/engine.go:221-246` at `042e3da`, so A31's refusal was decided by timing) | decided (owner ruling, 2026-12-24, verbatim: "All three as recommended (Recommended)") — `core.Stores` gains `LockReady <-chan struct{}`, closed once `Run` holds the `LOCK` or its attempt has failed, and `LockErr func() error`, nil once held, else the failure. `collect`'s start waits on `LockReady` under its `ctx`: held, it starts; failed, it refuses with A31's error naming the `LOCK`; a `ctx` that ends first returns `ctx`'s error. A refused start binds nothing. A `Shutdown` before `Run` closes `LockReady`, and `LockErr` returns `ErrClosed` | `TestCollectWaitsForLock` (`fleet/cssa/collect`, with A34's step hook pausing `Run` before the lock: `collect` started during the pause has bound nothing, and starts once the pause is released; a `LOCK` that `Run` cannot take: A31's error; a `ctx` cancelled during the pause: `ctx`'s error, nothing bound; `Shutdown` with no `Run`: `ErrClosed`), under `-race -count=50`. Plants: `collect` reading the lock state once without waiting (the pause leg refuses); `LockReady` closed before the lock is taken (the pause leg starts during the pause) |
| A37 | A probe whose open of `LOCK` fails (`EACCES`; a sharing violation on Windows); on Windows, `Shutdown`'s remove refused because a probe holds `LOCK` open (record pass 31, 2026-12-24; the missing-case review's G7: the drain removes once and writes an emergency line, `fleet/cssa/engine.go:336-338` at `042e3da`, where HFSC retries a refused remove, `fleet/hfsc/sys_windows.go:62`) | decided (owner ruling, 2026-12-24, verbatim: "All as recommended (Recommended)") — a failed open counts as live, as 0044's `probeDead` answers not dead (`fleet/hfsc/janitor.go:63`): the read follows the pointer and its dial decides (A32). `Shutdown` removes once, as today; a refused remove leaves the directory and writes its emergency line, and the leftover, whose `LOCK` is free once the probe closes, is A35's janitor's. A13's read judges it dead (A33) | `TestProbeOpenFailsLive` (`fleet/cssa/collect`: a `LOCK` the probe cannot open, mode 000 on Linux and macOS and held open without sharing on the Windows laptop, judged live and dialed, and with no listener reported unavailable); A34's Windows leg; A35's Windows leg (CS3). Plants: a failed open judged dead (no dial); a failed open returned as an error |
| A38 | A slow peer at a collector-initiated close: `Shutdown`, `Revoke` and newest-wins send `cssa.closing` to a session whose peer does not read, each write bounded only by the 10 s write deadline (record pass 34, 2026-12-24; the code review of CS2 part (b) pass 3: `closeWith` notified one connection at a time on the caller's goroutine, waiting for the auth result's write and then writing `cssa.closing`, `fleet/cssa/collect/conn.go:104-110,198` in pass 3's uncommitted tree on `87ea0b7`; `Shutdown` checked its context only after its loop, `collect.go:366-385`; `Revoke` the same, `credentials.go:164-166`; and `supersede` ran inside `Authorize`, `credentials.go:267-268`, so a new session's auth result waited on the older session's peer) | decided (owner ruling, 2026-12-24, verbatim: "Parallel, bounded by ctx (Recommended)"; the option read: "Notify all connections in parallel; Shutdown/Revoke wait only until their ctx ends, then force-close the rest; supersede inside Authorize doesn't wait on the old session's notify. A row, a slow-peer test and a plant.") — `Shutdown(ctx)` and `Revoke(ctx context.Context, id string) error` send every closing session its `cssa.closing` at once, each on its own goroutine, and wait until every notify-and-close is done or the context ends. At the context's end each connection still open is closed at once, with no `cssa.closing`, and keeps its close reason (`shutdown`, `revoked`); the call returns the context's error. `Shutdown` then closes the ingresses and waits for the connections until the context ends, as before. Newest-wins in `Authorize` hands the older session's notify-and-close to a goroutine the collector's connection group counts and returns without waiting; the older session has already left the credential table under the collector's lock (A10's count unchanged), and `cssa.session.superseded` is emitted before `Authorize` returns. Each notify stays bounded by the 10 s write deadline; a session still before its auth result is closed with no notification, as before (A.9 step 6) | `TestSlowPeerCloseBounded` (`fleet/cssa/collect`, `testing/synctest` over in-memory connections): for `Shutdown` and for `Revoke`, two sessions, one whose peer never reads and one whose peer reads, under a context of 1 s: the call returns the deadline's error at 1 s of the bubble's clock (one at a time, it returns at 10 s), the reading peer has its `cssa.closing`, and the other connection is closed with the call's reason; newest-wins: `supersede` returns at 0 s although the older session's peer never reads, and that connection is closed once its write deadline ends. Plants: `Shutdown`'s notifies sent one at a time on its goroutine (pass 3's loop); `Revoke`'s the same; `supersede` waiting for the older session's notify; the close at the context's end removed |
| A39 | A reader session that sends nothing after its auth: after auth the collector clears the connection's read deadline, `fleet/cssa/collect/conn.go:134` in pass 3's uncommitted tree on `87ea0b7`, so a hung dashboard holds one of A11's 8 reader slots until it is revoked or the collector shuts down (record pass 34, 2026-12-24; the code review of CS2 part (b) pass 3, open question (a)) | decided (owner ruling, 2026-12-24, verbatim: "Idle timeout from heartbeat (Recommended)"; the option read: "A reader that sends nothing for 3 heartbeat intervals is closed with a reason code, freeing its slot. A row, a test on a fake clock and a plant.") — a reader session whose last frame (any frame) is 30 s old on the engine's clock is closed by the collector with the close reason `idle`, and its session leaves the table, freeing its slot. 30 s is 3 heartbeat intervals at section 9's default idle heartbeat of 10 s: a reader declares no interval (A16) and its `heartbeatSeconds` is 0 (W14). ~~The reason code is the collector's close reason (`idle`, beside `read`, `superseded`, `revoked` and `shutdown`), seen in diagnostics; no `cssa.closing` is sent, because the wire's reasons are `superseded`, `revoked` and `shutdown` (A.4's `ClosingParams`), none of which an idle close is, and a fourth would change the schema bundle and its hash, which every record pass since 22 has kept. The client sees its connection close, as after a failed read.~~ *Record pass 35, 2026-12-24 (owner ruling, verbatim: "Add 'idle' to the wire now (Recommended)"; the option read: "Add an 'idle' closing reason to the wire schema and send it before closing; the schema hash changes before any release, so no compatibility cost yet. A row amendment, a test and a plant."):* the session is sent `cssa.closing` with reason `idle`, a fourth reason of A.4's `ClosingParams`, and then closed, its close reason `idle`; the notify is bounded by the 10 s write deadline, and one that fails closes the connection as any failed write does. The schema bundle and its hash change (CSSA has no release yet, so no hash is previous, W3). A reader keeps its session by sending a request at least every 30 s. Producer sessions (D11's heartbeats) and control sessions are not changed by this row (*record pass 36:* a control session idle 60 s is closed, row A40) | `TestIdleReaderClosed` (`fleet/cssa/collect`, the engine's fake clock): eight reader sessions open at 0 s; at 20 s seven of them send a request; at 30 s the silent one is closed with reason `idle` and the seven are kept; a ninth reader is then admitted. Plants: a frame not counted as activity; a reader exactly 30 s idle kept; the idle close removed. *Record pass 35:* the silent reader reads `cssa.closing` with reason `idle`, then the close; `TestSchemasMatchAppendixA` pins the enum and the new hash. Plants: the close sent with no `cssa.closing`; `cssa.closing` sent with reason `shutdown` |
| A40 | A control session that sends nothing after its auth holds one of its credential's 2 control slots (A21) until a revoke or shutdown: A39 closes idle readers only, and a control session may call only `cssa.control.setLevel`, so it has no harmless request to stay active with (record pass 36, 2026-12-24; CS2 part (b) pass 4's stop 5; record pass 34's follow-up) | decided (owner ruling, 2026-12-24, verbatim: "control timeout 60s"; the owner's own answer, not one of the three options) — a control session whose last frame (any frame) is 60 s old on the engine's clock is sent `cssa.closing` with reason `idle` and closed, its close reason `idle`, and its session leaves the table, freeing its slot; the notify is bounded by the 10 s write deadline, as A39's is. A `cssa.control.setLevel` request, answered or refused, is activity. A dashboard opens a control session when it needs one and handshakes again after an idle close; no keep-alive is added. Readers (A39, 30 s) and producer sessions (D11) are unchanged; A.4's `ClosingParams` already holds `idle` (record pass 35), so the wire and the schema hash do not change | `TestIdleControlClosed` (`fleet/cssa/collect`, the engine's fake clock): two control sessions of one credential open at 0 s; at 40 s one sends `cssa.control.setLevel`; at 60 s the silent one reads `cssa.closing` with reason `idle`, then the close, and the other is kept; a third control session is then admitted (before the close it was 3001 `busy`, A21); at 100 s the second is closed the same way. Plants: control sessions exempt from the idle close (as at `41b0958`); a control session exactly 60 s idle kept; a control session closed at the reader's 30 s; the close sent with no `cssa.closing` |
| D1 | Replayed `seq`, same content hash | decided — duplicate; not stored twice | `TestDedupIdentical` |
| D2 | Replayed `seq`, different content hash | decided — rejected as invalid | `TestDedupConflict` |
| D3 | Record below the dedup low watermark | decided — `too_old`; not re-accepted | `TestDedupLowWatermark` |
| D4 | Outbox record count larger than the dedup window | decided — reduced at `auth` to fit | `TestOutboxFitsWindow` |
| D5 | Collector restart (review R12); on Windows, where the pipe name carries a token (full review F10) | decided — in-process: new receiver generation, credential table, listener and endpoint kept, producers re-authenticate at the same `MCP_CSSA_ENDPOINT` and replay their outbox, readers see the boundary, and the reader and control credentials stay valid (crypto review K8); process restart: children respawn with new credentials and nothing is replayed; on Windows the pipe name, with its per-process endpoint nonce, is unchanged by an in-process restart | `TestCollectorRestartGeneration` |
| D6 | Three missed intervals | decided — stale badge; last state kept; never zero | `TestStaleAfterThreeIntervals` |
| D7 | Batch `sentAt` differs from receive time by over 5 s; replayed outbox from a producer with a correct clock (review R10) | decided (owner accepted the G6 refinement, 2026-12-12) — the skewed batch's records are stored with `skewed: true` (A.2) and placed by receive time, originals kept; replayed records are not flagged. *Record pass 36, 2026-12-24 (owner ruling, verbatim: "Flag + receive-time placement (Recommended)"; CS2 part (b) pass 4's stop 1: `Ingress.Store` never read `Stamp.Skewed`, `fleet/cssa/ingress.go:84-91`, and the ring header had no such member, `fleet/cssa/internal/ring/ring.go:55-70`, at `41b0958`):* `ring.Header` gains a skewed flag; `Ingress.Store` sets it from `Stamp.Skewed`, and every read of the record (`cssa.records.read`, the Go `Reader`, a snapshot's element, S35) returns `skewed: true`. "Placed by receive time" means: a skewed metric record's window sample is placed at the receive time (`Stamp.Observed`), in that time's bucket, and D8's late rule and S35's latest record order it by that time; its `time` member is kept as sent. The ring position is the receive order already. A skewed state record is ordered by its `revision` (S21), as any state record is, and S21's 1 s rule reads its `time` as sent. A local engine's `Emit` path has no `sentAt` and is never skewed. A replayed outbox carries a `sentAt` re-stamped at its send (A.1), so a producer with a correct clock is not flagged however old its records' `time`, and its samples are placed by their own `time` (and may be late, D8) | `TestClockSkew`, `TestReplayedOutboxNotSkewed`. *Record pass 36:* `TestClockSkew` (`fleet/cssa/collect`, the engine's fake clock): a batch whose `sentAt` is 10 s ahead of the receive time; each record reads with `skewed: true` and its `time` as sent, and its gauge's point is in the receive time's bucket in a series read; a batch 5 s off exactly is not flagged. `TestReplayedOutboxNotSkewed`: records whose `time` is 2 min old in a batch whose `sentAt` is the receive time are not flagged, and their samples are placed by their own `time`. Plants: the ring header's flag never set (reads lack `skewed`); a skewed sample placed by its own `time`; skew compared on each record's `time`, so a replayed outbox is flagged |
| D8 | Late sample beyond one bucket | decided — counted in `cssa.late_samples`; bucket closed; the next cumulative sample still carries the total. *Record pass 36, 2026-12-24 (owner ruling, verbatim: "Decide 'closed' + refuse (Recommended)"; CS2 part (b) pass 4's stop 2: `window.Store.Observe` placed any sample, inserting into the past, `fleet/cssa/internal/window/window.go:282`, and nothing counted `cssa.late_samples`, `fleet/cssa/templates.go:109`, at `41b0958`):* **closed:** a series' buckets are 10 s wide (the window's fine tier); the bucket holding the series' newest placed sample and the one before it are open, and every earlier bucket is closed. A sample is **late** when its placement time (its `time`, or the receive time when skewed, D7) is before the start of the bucket before the series' newest: with the newest in [100 s, 110 s), a sample at 90 s or later is placed and one at 89.9 s is late. A series' first sample is never late, nor is one at or after its newest. `Observe` refuses a late sample (`window.ErrLate`): the window, the series' previous sample (the base of its next cumulative difference) and its latest record (S35) are unchanged, so the next cumulative sample still carries the total. The record itself is stored in its ring as sent (originals kept) and the export is answered as accepted. The engine whose store refused it counts it in `cssa.late_samples` (the gateway's engine for a collector's source; the local engine for its own `Emit`). A replayed outbox's samples behind their series' newest bucket less one are late by this rule | `TestLateSamples`. *Record pass 36:* `TestLateSamples` (`fleet/cssa/internal/window`, `fleet/cssa`, and the wire in `fleet/cssa/collect`): a cumulative sum at 10 at 100 s, then a late 12 at 85 s, refused, counted (`cssa.late_samples` 1) and stored in the ring, then 20 at 120 s: the increase from 100 s to 120 s is 10 and no bucket before 90 s holds a point; a sample at 95 s (the bucket before the newest) is placed; a series' first sample is placed whatever its time. Plants: the late check removed (a late sample placed into a closed bucket); a refused sample moving the series' previous sample; the count never incremented; the bucket before the newest treated as closed |
| D9 | Telemetry unavailable or saturated during business calls | decided — tool results, quotas and approvals unchanged; emit never blocks beyond admission | `TestBusinessUnaffectedByTelemetry` |
| D10 | Pressure coalesces a queued cumulative or state record (review R11) | decided — only unsent records coalesce; replaced `seq` numbers are reported as `superseded`, not loss; a sent batch is replayed with identical records, `seq` numbers, `gaps` and `catalogHash`, and `sentAt` re-stamped (full review F3) | `TestCoalesceOnlyUnsent` |
| D11 | Idle producer; `expectedIntervalSeconds` below 2 or above 30 (review R21) | decided — heartbeats at its declared interval and stays live; an out-of-range value is rejected at hello | `TestIdleProducerStaysLive` |
| D12 | Child respawn; intentional stop (review R12) | decided — same ring with an instance boundary; old instance's series kept one hour, then evicted; intentional stop is `stopped`, an unexpected exit `unavailable`. *Record pass 36, 2026-12-24 (owner ruling, verbatim: "Add an expiry sweep (Recommended)"; the option read: "a record pass adds `ingress.go` (and the `pruneKept` call): a sweep at `Store` and `OpenIngress` drops each series whose instance is not current and whose last record is an hour old, its window and any kept descriptor no held series names; `TestRespawnContinuity` gains the expiry leg on the fake clock, with plants."; CS2 part (b) pass 4's stop 3: `source.series` was pruned only at the stores' release, `fleet/cssa/ingress.go:137-148` at `41b0958`):* a sweep in `fleet/cssa/ingress.go`, on the engine's clock, drops each series of the source whose instance is not the source's current instance and whose last stored record was received an hour ago or more: its series entry, its window (its bytes back to the window budget), its latest record (S35), and then each kept descriptor (D26) whose hash no held series names, under D28's store lock. The sweep runs at `Store`, at `OpenIngress` and when a reader takes the source's stores (`(*Ingress).Stores` and the kept stores, S32), at most once per 10 s of the engine's clock per source, so a series is gone by its hour plus 10 s whenever its source is stored to or read. A current instance's series are never swept (P4's cap governs them), and a released source's go with its stores (D26) | `TestRespawnContinuity`, `TestSourceStoppedVsUnavailable`. *Record pass 36:* `TestRespawnContinuity` gains the expiry leg (`fleet/cssa/collect`, the engine's fake clock): instance 1 stores a gauge, then instance 2 takes over and stores once; 59 min after instance 1's last record its series still reads and is in the snapshot; at 60 min 10 s a read no longer gives it, its window's bytes are back in the budget, and a kept descriptor of a hash only it named is gone (`DescriptorAt` false); instance 2's series, silent for the same hour, stays. Plants: the sweep never run; a current instance's series swept; the window kept after the sweep (its bytes not returned); the kept descriptor not pruned at the sweep. *Record pass 37, 2026-12-24 (owner ruling, verbatim: "Fix with the trimRings work (Recommended)"; the code review of CS2 part (b) pass 5: the guard at `fleet/cssa/ingress.go:209` replaced with `if false {` passed every test, and the expiry leg, `fleet/cssa/collect/pass5_test.go:383-387`, checked that instance 1's window key was gone but not that its bytes came back to the budget; "the window kept after the sweep" above is caught by the key, so no plant reached the release):* `TestSweepAtMostEvery10s` (`fleet/cssa`, the engine's fake clock, the sweeps counted through a test seam): a source's first `Store` sweeps once; another `Store` and a `Stores` take at the same instant, and a `Store` 9.999 s on, sweep no more; a `Store` exactly 10 s after the first sweep sweeps again; a `Close` and a reattaching `OpenIngress` within the next 10 s do not sweep. The expiry leg also reads the source's window bytes (`window.Store.Used`): at 60 min 10 s they have fallen by exactly instance 1's one gauge window (`window.SeriesCost` of a gauge). Plants: the 10 s guard removed (`if false {`); the guard's bound made inclusive (`<=`, so a store exactly 10 s on does not sweep); `window.Store.Drop` deleting a series without releasing its bytes |
| D13 | Gateway ring total cap reached (review R12) | decided — largest ring above its share trimmed oldest first; gap reason `evicted`; error partitions untouched. *Record pass 30, 2026-12-24 (owner ruling, verbatim: "All three as recommended (Recommended)"; the PLAN's CS2 part (b) pass 1, stop 5: the ring evicted only inside `Append`, `fleet/cssa/internal/ring/ring.go:224` and `:253`, and exported no trim, at `042e3da`):* the trim is `func (r *Ring) Trim(n int) int` in `fleet/cssa/internal/ring`. It evicts the main partition's oldest records until at least `n` bytes are freed or the partition is empty, returns the bytes freed, records each eviction in the run list as `Append`'s eviction does (row D25's cap applies), and never touches the error partition; `n` of 0 or less frees nothing. The ring's capacity is unchanged. *Record pass 31, 2026-12-24 (owner rulings, verbatim: "All three as recommended (Recommended)" and "Confirm, count runs in the cap"):* "error partitions untouched" has one exception, D25's: error-class records at or below a dropped run are evicted with it. `Trim` itself still evicts only the main partition. The gateway total counts each ring's run lists (D27). *Record pass 37, 2026-12-24 (D29):* at `4ee8615` this trim (`trimRings`, `fleet/cssa/collect/capacity.go:42`) had no caller outside its tests, so the cap held only for the function; D29 places the call, after each batch that stored a record, and decides its lock. *Record pass 37, its delta review (2026-12-24; owner ruling, verbatim: "Recompute share each pass (Recommended)"; the review's scratch case: ring A 95,850 bytes, all error partition, ring B 63,900 main bytes, the cap 30,000 below their sum; the trim stopped when A freed nothing, `fleet/cssa/collect/capacity.go:91-93` in the pass's tree, leaving the total 159,750 over 129,750 with B trimmable):* "its share" is recomputed at each pass of the trim: the cap, less the kept latest records (S35), less the bytes of every ring whose `Trim` has freed nothing, over the rings left. A ring that frees nothing is done, and its bytes leave the trimmable pool; the largest ring left above the recomputed share is trimmed next. The trim ends when the total is at or under the cap, or no ring left is above the recomputed share. In the review's case A is done, the share becomes 33,900, and B is trimmed until the total is at or under the cap | `TestGatewayRingCapEviction`; *record pass 30:* `TestRingTrim` (`fleet/cssa/internal/ring`: oldest first; the error partition's bytes unchanged; a read across the trimmed range reports `evicted` gaps with exact `seq`; `n` of 0 and −1 free nothing; `n` above the main partition's bytes empties it and nothing else). Plants: `Trim` evicting the newest; `Trim` evicting from the error partition; `Trim` not recording runs, so the gap loses its `seq` |
| D14 | `query.SourceStatus.Skewed` when the latest export, log append or heartbeat from the source, on either channel, had `sentAt` more than 5 s from its receive time; when a later one is within 5 s (second re-check follow-up 9) | decided (gap fill, owner ruling Q21) — `true`; `false`; stored records keep their own `skewed` (D7) unchanged | `TestSourceStatusSkewed` |
| D15 | Respawn: the new instance's `seq` restarts below the old instance's dedup window; a replay whose `sentAt` was re-stamped (full review F5) | decided — accepted, never `too_old` or a conflict, because the window is keyed by (managed server, `instanceId`, channel); a duplicate, because the hash is over each record after ingress redaction and before stamping, never over the frame | `TestDedupPerInstance` |
| D16 | One `Health.Upstream` for two sessions (full review F34; record pass 25): the default session live while the log session connects, backs off or is lost; the default session down while the log session stays live | decided (owner ruling, 2026-12-22, verbatim: "Make them rows + tests (Recommended)") — `Upstream` is the default session's state. A log session's connect, loss or backoff never sets it, so it reads `live` while the default session is live, and the default session's `connecting` or `unavailable` while it is down, whatever the log session's state (built: each `setState` in `fleet/cssa/export/lane.go:442-480` and `:534` runs only on the default lane, at the pass 3 tree) | `TestUpstreamIsDefaultSession` (`fleet/cssa/export`). Plants: the default-lane guard dropped at connect, so a log session's reconnect reports `connecting` while the default session is live; `Upstream` read from the log lane |
| D17 | `ExporterOptions.ExpectedInterval` not a whole number of seconds (2.5 s; 10 s and 1 ns); zero; a whole number outside 2–30 (full review F39; record pass 25) | decided (the same ruling) — refused, never rounded: `export.New` returns `ErrInvalid` and attaches nothing; zero is the 10 s default (A.7); outside 2–30 is `ErrInvalid`, as D11 refuses it at hello (built: `fleet/cssa/export/export.go:92-97`, at the pass 3 tree) | `TestExpectedIntervalWholeSeconds` (`fleet/cssa/export`): 2.5 s, 10 s and 1 ns, 1 s and 31 s each `ErrInvalid` with no exporter attached (a later `New` with valid options on the same engine succeeds, not `ErrConflict`); zero gives a hello with `expectedIntervalSeconds` 10; 2 s and 30 s accepted. Plants: the interval rounded to whole seconds and accepted; the whole-second check removed |
| D18 | `Health.LastExportSuccess` while the default session is down and the log session's `cssa.logs.append` batches are acknowledged (found writing D16; record pass 25) | decided (owner ruling, 2026-12-22, verbatim: "Default session only (Recommended)"; record pass 25's outcome, struck: ~~**open** — as built, an acknowledged batch on either session sets it (`fleet/cssa/export/lane.go:574`, at the pass 3 tree), so `Upstream` can read `unavailable` beside a recent last success. Section 8's "Collector unavailable" exposes "`upstream: unavailable` and the last-success time" together, and no row says which session's time it is. The question goes to the owner~~) — `LastExportSuccess` is the time of the default session's last acknowledged batch, the session `Upstream` reports (D16). A log session's acknowledged `cssa.logs.append` never sets it. The store at `lane.go:574` (pass 3 tree) runs on the default lane only | `TestLastExportSuccessIsDefaultSession` (`fleet/cssa/export`): the default session down, the log session's batches acknowledged; `LastExportSuccess` unchanged; the default session's next acknowledged batch sets it. Plant: the store at `lane.go:574` on either lane, as built at pass 3 |
| D19 | A lane with no session (the collector down, never reached, or lost; record pass 27, the code review of the PLAN's CS2 part (a) pass 5): records queued with the default lane's export tick passed, or with the log lane's 200 ms flush passed; the default lane at P11's high water with an empty queue; a log lane's gaps-only report pending; the default lane's queue at P11's high water while its session is down (the review's open question 5) | decided (owner ruling, 2026-12-23, verbatim: "Pass 6: fix both + tests (Recommended)"; the option read: "Wake for export ticks only while a session is up; bound catalog requests by the 10 s request deadline and close the lane's connection before waiting on shutdown. Each red first on a planted bug, with a CPU-spin test. Also fix the minor 'connecting' state race.") — with no session, a lane's sender waits for its next connection attempt (`retryAt`, section 8's backoff) and, on the log lane, for its pressure tick (P11), or for a signal (a new record, a lost session, the drain). The export tick, the log flush timer, the gaps-only timer, a request deadline and the heartbeat count only while a session is up, and the loop never passes without a wait. As built at pass 5, `nextWakeLocked` (`lane.go:829-836` and `:843-845` in pass 5's tree) returned `now` once `nextTick` or the oldest record's 200 ms had passed, and `run` looped without waiting until `retryAt` (the review's probe: 388,031 passes in 100 ms on the log lane, `l.mu` taken on each; the backoff reaches 30 s). While the default session is down no export tick runs, so the default lane is neither judged nor stepped: its pressure state and cadence hold, and the first export tick of its next session judges the queue as it finds it (P11, P12; derived from P12's "at each export tick", no new ruling) | `TestNoBusyWaitWithoutSession` (`fleet/cssa/export`). With the engine's clock fixed and dials refused, it counts the lane's loop passes (its `wait` traces) after the lane settles; the bound is a count, at most 2, over a window that ends early once the bound is passed. Cases: the log lane never connected, a record queued 250 ms; the default lane after its session is lost, a record queued and its export tick passed; the default lane filled to 3,072 while its session is down, no `cssa.policy.changed` and the cadence 1 s through three cadences and a failed reconnect, then one `high_water` event at the first export tick after it reconnects. Plants: the export tick counted with no session; the log flush timer counted with no session; the default lane judged at its tick with no session |
| D20 | A `cssa.catalog.put` the collector never answers: at a session's start (`connect`, before the session is installed); at an export tick after the catalog changed (record pass 27, the same review) | decided (the same ruling) — bounded by the 10 s request deadline on the engine's clock, as a batch's request is: unanswered for 10 s, the session is closed, its batches replay on the next, and the next attempt follows section 8's backoff. As built at pass 5, `conn.call` (`conn.go:139-146` in pass 5's tree) waited for the reply with no deadline, so a silent collector held the lane's sender for good | `TestCatalogPutDeadline` (`fleet/cssa/export`): the put held at connect, the clock advanced 10 s, the session closed and a second dialled after the backoff, which connects once puts are answered; the put held at an export tick after a descriptor is registered, the clock advanced 10 s, the session lost and replaced. Plants: the call waits with no deadline; a 20 s deadline |
| D21 | A default session lost before it was installed: the collector closes it during the catalog put at connect, so the connect's failure and the reader's end race (record pass 27, the same review's minor finding) | decided (the same ruling) — only the loss of the installed default session sets `Health.Upstream` to `connecting` (D16); a session never installed leaves the state its failed connect set, `unavailable`. As built at pass 5, `onLost` (`lane.go:638-640` in pass 5's tree) set `connecting` for any session, so the reader's end could overwrite connect's `unavailable` until the next attempt | `TestLostBeforeInstallKeepsUnavailable` (`fleet/cssa/export`): the put held at connect and the session killed, the reader's end made to follow the connect's failure (the test's diagnostic hook waits for the `lost` trace), `Upstream` `unavailable`; an installed session lost, `connecting`. Plant: `onLost` sets `connecting` for any session |
| D22 | A heartbeat falls due on the default session while a request is in flight: an export unanswered past the declared interval, a slow collector (record pass 28; the PLAN's CS2 part (a) pass 6, its probe with a session up) | decided (owner ruling, 2026-12-23, verbatim: "Rows + loop-count tests (Recommended)"; the option read as the PLAN's CS2 part (a) pass 6 put it: one row for each loop, each wake counted only when it can do work, the heartbeat's only with nothing in flight, each with D19's loop-count test and a plant) — the heartbeat's wake counts only while nothing is in flight, as its send does (section 8: an idle producer heartbeats). While a request is in flight the lane waits for its reply (a signal) or its 10 s request deadline; a heartbeat already due when the reply comes is sent at once, and the next falls one interval after it. As built at pass 6, `nextWakeLocked` (`lane.go:896-898` in pass 6's tree) counted `lastSend` plus the interval whatever was in flight, while `pump` (`:830-831`) sends no heartbeat with a request in flight, so the wake returned `now` until the reply or the deadline (pass 6's probe: 337,110 passes in 100 ms, `l.mu` taken on each) | `TestNoBusyWaitWithSession` (`fleet/cssa/export`), its heartbeat case: the interval 2 s and the export at the first tick held past it; with the clock fixed the lane's loop passes (its `wait` traces) are at most 2, D19's count, no heartbeat is sent, and the lane's next wake reads as the export's request deadline (11 s), not the present; the reply released, one heartbeat at once (3 s), and the next wake reads one interval on (5 s). Plants: the heartbeat's wake counted with a request in flight (pass 6's code); the heartbeat's wake never counted |
| D23 | A log record's 200 ms flush falls due while the log outbox has no room for it: the outbox at its record limit, or at its byte limit, behind a slow collector (record pass 28; the same probe) | decided (the same ruling; the flush's wake only with outbox room) — the flush's wake counts only while the outbox has room for the queue's oldest record, in records and in bytes as a batch's first record is counted (`formLogsLocked`). With no room the lane waits for a signal: a reply that frees room, a lost session, a new record. As built at pass 6, `nextWakeLocked` (`lane.go:889-890` in pass 6's tree) counted the oldest record's flush whatever the room, and `formLogsLocked` (`:443-446`) forms nothing without it, so the wake returned `now` until a reply (pass 6's probe: 269,181 passes in 100 ms) | `TestNoBusyWaitWithSession`, its flush cases: the log outbox at its record limit (4) with a fifth record queued past its flush; at its byte limit with records left queued past their flush; in each, with the clock fixed, the lane's loop passes are at most 2 and its next wake reads later than the present, then the replies released and every record appended. Its third case: a record queued with room, the lane's next wake reads as its flush, 200 ms on. Plants: the flush's wake counted with no room (pass 6's code); room counted in records only; the flush's wake never counted |
| D24 | A log record that fits a batch alone but not with its scope's bytes: its size is at most the batch limit less one, and its size plus its scope's bound (`scopeBytes`) plus a separator is over it. Reachable when the collector's `maxFrameBytes` is about 21 KiB or less (the batch limit is the lesser of 64 KiB and the frame less the 4,096-byte reserve, less 512; the floor is 4,096). (record pass 29; the pass 7 probe: with a 5,000-byte frame and a 355-byte record, 65 loop passes after 5 s and no append sent) | decided ("Shed it, counting the scope (Recommended)"; the option: in `formLogsLocked`, shed a record when its size plus scope can't fit even alone; it takes the existing shed-and-gap path) — the record is shed: dropped from the queue with a `shed` gap for its seq, reported by the next append that carries gaps (a gaps-only append at the 200 ms flush when nothing else is sent), as a record over `maxRecordBytes` is. One condition decides it for the batch former and for `logRoomLocked`: `shedsLocked`, over `maxRecordBytes` or `size + scopeBytes(scope) + 1 > batch limit`; a record that will be shed counts as work whatever the outbox's byte room. A record whose size, scope and separator make exactly the limit is sent. As built at pass 7, the shed test omitted the scope (`lane.go:450`) while the batch test counted it (`:470`): an empty batch broke at `:470`, `formLogsLocked` returned with the record queued (`:486`) and `logRoomLocked` (`:503`) still reported work, so the lane spun and sent nothing | `TestLogRecordWithScopeShed`: a 5,000-byte frame (batch limit 392), `maxRecordBytes` 0, three records: seq 0 exactly at the limit with its scope, seq 1 one byte over, seq 2 small; with the clock fixed past their flush, the lane's loop passes are at most 2 (D19's bound), the two sendable records are appended, one `shed` gap at seq 1 is reported, and the queue empties. Plant: the shed test without the scope's bytes (pass 7's condition). `TestLogShedNeedsNoOutboxRoom` (the `shedsLocked` clause in `logRoomLocked`): `maxRecordBytes` 300 and an outbox of 600 bytes, a 290-byte record sent and its reply held so the outbox's bytes leave less room than the next record needs, then a 400-byte record queued; the lane's next wake reads as that record's flush (200 ms on), not the later pressure tick, and with the clock moved past it and no reply the record is shed (queue empty, one shed range held); the lane's loop passes with the clock fixed are at most 2; once the reply comes, the gap at seq 1 is reported. The clause changes when the shed happens (at its flush, not at the next signal or pressure tick), as `nextWakeLocked` (`lane.go:927-929`) counts the flush only when `logRoomLocked` holds. Plant: room ignores the shed (`logRoomLocked` without the clause) |
| D25 | A ring's eviction run list grows: records without contiguous `seq`, from many instances, evicted between prunes (the PLAN's follow-up 4; the run type `fleet/cssa/internal/ring/ring.go:134-138`, appended at `:272`, pruned at `:278`, at `042e3da`; record pass 30, 2026-12-24) | decided (owner ruling, 2026-12-24, verbatim: "All three as recommended (Recommended)") — each partition keeps at most 4,096 runs (`ring.MaxRuns`). When an eviction would add one more, the oldest run is dropped and the ring's expiry floor rises past its last position, so a cursor at or below it is 3011 `cursor_expired` (R1), never a gap with a missing or wrong `seq`; `Stats.RunsDropped` counts each. `Trim` (D13) is bounded the same way. *Record pass 31, 2026-12-24 (owner rulings, verbatim: "All three as recommended (Recommended)" for the missing-case review's G1, and "Confirm, count runs in the cap", which confirms the 4,096 cap with this rule; G1: both partitions take positions from one `r.next`, `prune` drops only runs below `oldestLocked()`, the lowest position either partition holds, and a read with no cursor starts there, `fleet/cssa/internal/ring/ring.go:182-191`, `:278-287`, `:312`, `:317`, at `042e3da`):* there is no separate floor. When either partition's run list would pass 4,096, its oldest run is dropped and counted in `RunsDropped`, and every record of either partition at or below that run's last position is evicted, each recorded as a run of its own partition as `evictOldest` records one, and counted in `Evicted`. `oldestLocked()` then lies above the dropped run, so `prune` drops every run at or below it, the runs this eviction recorded included, and R1's rule applies unchanged: a cursor below the oldest retained record is 3011 (`ring.go:317`), a read with no cursor starts at the oldest retained record, and no page crosses a dropped range without a run. This is D13's one exception: error-class records below a dropped run are evicted with it | `TestEvictionRunsBounded` (`fleet/cssa/internal/ring`: two instances interleaved so every eviction starts a run, past 4,096 runs: the list never passes 4,096; a cursor inside a dropped run's range is 3011; a cursor above it reads exact `evicted` gaps; `RunsDropped` counts). Plants: the cap removed (the list passes 4,096); the floor not raised (a cursor in the dropped range reads a gap with no `seq`). *Record pass 31:* an error-class leg: error-class records written below the main partition's runs, so `oldestLocked()` stays low while the runs pass 4,096; after the cap, the error records at or below the dropped run are gone and `Oldest()` is above it, a cursor in that range is 3011, a read with no cursor starts at the oldest retained record and reads no gap without `seq`, and the error records above it still read. Plant: the error partition left untouched when a run is dropped (the read with no cursor crosses the dropped range with no run) |
| D26 | A source's stores after its `Ingress` is closed; `OpenIngress` again for the same managed server; a respawned instance (a new `instanceId`) that puts a descriptor whose hash differs from the one its source registered (record pass 31, 2026-12-24; the missing-case review's G4: `checkCatalog` answers 3004 to a changed hash for ever, `fleet/cssa/catalog.go:269-275` at `042e3da`, and S31 left `Close`'s effect on the stores and a reopen undecided) | decided (owner ruling, 2026-12-24, verbatim: "All three as recommended (Recommended)") — `Close` keeps the source's stores (its rings, series, state and catalog) for 1 h, D12's hour; while kept, the gateway reader reads them (S32) and the source's status follows D12. An `OpenIngress` for that managed server within the hour reattaches them: the same rings and ring generation, so a cursor stays valid, and a new instance's records follow with D12's instance boundary. After the hour the stores are released: a read naming the source answers as a missing ring does (A.4), and a later open makes new stores, whose rings take a new generation. `PutCatalog` names the putting instance, `PutCatalog(ctx context.Context, instanceID string, c Catalog) error`: a changed hash from the instance that registered the descriptor is 3004 (S4); from another instance it replaces that descriptor for the source, and later checks use it, so no 3004 outlives an upgrade. Series the earlier instance stored keep the hash they were stored under, and a read counts the current instance (S11). Fleet templates stay unredefinable (S12). *Record pass 33, 2026-12-24 (owner ruling, verbatim: "Read each group with its own descriptor (Recommended)"; the option read: "Keep each stored hash's descriptor until its series expire; read each group against its own hash's descriptor. A record pass on D26 and S11, plus a leg and a plant."; CS2 part (b) pass 3's gap b: the `*` read grouped a source's series by the hash each was stored under but gave every group the source's current descriptor, `hashGroupOf(&hgs, sh, d)`, `fleet/cssa/query/gateway.go:207` at `87ea0b7`):* when another instance's `PutCatalog` replaces a descriptor, the source's catalog keeps the replaced descriptor under its hash, beside the current one. A kept descriptor stays while any series of the source's stores was stored under its hash: until that hash's series expire (D12's hour, once pass 4 builds the instance-boundary expiry, which drops a kept descriptor with the last series of its hash) or the source's stores are released (this row's hour after `Close`, which drops the whole catalog). Each later `PutCatalog` at that source that succeeds drops every kept descriptor whose hash no held series names, and any whose hash is current again. `core.Stores` gains `DescriptorAt func(id, hash string) (d any, ok bool)`: the descriptor `id` named under `hash`, the current or a kept one, a `cssa.Descriptor` held as `any` (X5); `ok` is false when the catalog holds neither. The engine's own `Stores` sets it too; `Register` never replaces, so only the current hash answers there. *Missing descriptor:* a series whose hash names no descriptor the catalog holds (reachable only when a record checked under a hash just replaced stores its first series after the next `PutCatalog` has pruned that hash) is left out of the `*` read (S11), never read under another hash's descriptor. *Memory (D27):* a kept descriptor is catalog memory, as the current descriptors are, and is not counted in D27's 128 MiB ring total, which counts ring records and run lists only and is unchanged (trimming a ring cannot free a descriptor). Each is at most 64 KiB (`MaxCatalogItem`, `fleet/cssa/catalog.go:189`), one per distinct hash among the source's held series, and a source holds at most `Sizes.MaxSeries` (2,000) series, so a source's kept descriptors are bounded by its series cap; in practice one per respawn that changed a descriptor within the hour. *Record pass 34, 2026-12-24 (D28):* the missing-descriptor path above, a store that read a hash before a put's prune and recorded its series after it, is closed by D28's store lock; the outcome for a series whose hash has no descriptor stands. *Record pass 36 (D12):* the instance-boundary expiry is D12's sweep, which drops each kept descriptor no held series names once it has swept | `TestIngressCloseKeepsStores` (`fleet/cssa`, a fake clock: after `Close` the source's records and series read; a reopen at 59 min reattaches, with the same ring generation, and an earlier cursor reads on; at 61 min the stores are released, the read answers as a missing ring, and a reopen's rings have a new generation); `TestIngressDescriptorReplacedOnRespawn` (`fleet/cssa`: instance 1 puts `d` with hash h1; instance 1 again with h2 is 3004; instance 2 with h2 succeeds, and a record valid only under h2 is checked under it; a `*` read gives instance 2's series under h2). Plants: `Close` releasing the stores at once; a reopen within the hour making new rings; the replacement accepted from the same instance (S4's 3004 lost); the replacement refused from a new instance (3004 for ever, as at `042e3da`). *Record pass 33:* `TestIngressDescriptorReplacedOnRespawn` gains two legs. Own descriptor: instance 1 stores a gauge `svc.level` (hash h1) at two times, instance 2 replaces it with a sum of the same ID (h2) and stores nothing; the `*` `value` read gives one series under h1 with the gauge's points over the window (read under h2's sum it gives one point, the latest). Kept and dropped: a third instance replaces h2 with h3 while no series names h2; `DescriptorAt` then answers h1 (its series held) and h3, and not h2. `TestGatewayHashWithoutDescriptor` (`fleet/cssa/query`): a source's stores whose `DescriptorAt` holds no descriptor for one stored hash; the `*` read leaves that hash's series out, reads the others, and sets `insufficientData`. Plants: a group read with the source's current descriptor (gap b as built); a kept descriptor never dropped; a hash with no descriptor read under the current descriptor. *Record pass 34 (the code review of CS2 part (b) pass 3: no test reached the prune's second condition, `(ok && cur.hash == h)`, `fleet/cssa/catalog.go:444`):* `TestIngressDescriptorReplacedOnRespawn` gains a leg: instance 1 stores under h1, instance 2 replaces it (h1 kept), instance 3 puts h1's descriptor back, and the kept set (a test seam, `KeptHashes` in `fleet/cssa/export_test.go`) is empty, h1 being current again and h2 unheld, while `DescriptorAt` answers h1. Plant: the second condition removed |
| D27 | The gateway's 128 MiB ring total (section 9's table; D13) with run lists held beside the records: up to 4,096 runs a partition (D25), about 40 bytes each in memory, which the total did not count (record pass 31, 2026-12-24; the missing-case review's note on the 4,096-run cap) | decided (owner ruling, 2026-12-24, verbatim: "Confirm, count runs in the cap") — each ring charges its run lists at `ring.RunCost` bytes a run (a run's in-memory size, a constant), reported in a new `Stats.RunBytes` (`fleet/cssa/internal/ring/ring.go:93-95`), and D13's total is the sum over the gateway's rings of `MainBytes`, `ErrorBytes` and `RunBytes`, so a total reached through run lists is trimmed as one reached through records is. `Trim` returns the bytes it freed less the run bytes it added. The gateway's trim ends when the total is under the cap ~~or a `Trim` frees nothing~~ or no ring left is above its recomputed share (*record pass 37's delta review, 2026-12-24, owner ruling "Recompute share each pass (Recommended)"; see D13*). A ring's partition capacities are unchanged: run bytes count toward the gateway total only. *Record pass 36 (S35):* the total also counts every source's kept latest records (`LatestBytes`); a ring's trim never drops one. *Record pass 37, 2026-12-24 (D29):* the total is enforced at run time by D29's trim, after each batch that stored a record, over every kept source; `latestBytes` (`fleet/cssa/collect/capacity.go:26`) had no caller at `4ee8615` and is D29's count of `LatestBytes` | `TestGatewayCapCountsRuns` (`fleet/cssa/collect`, with the gateway total set small through the unexported setting `TestGatewayRingCapEviction` uses: sources interleaved so every eviction starts a run; the records alone stay under the total and the run bytes take it over, so D13's trim runs; `Stats.RunBytes` equals the runs held times `RunCost`, and falls when `prune` drops runs). Plants: `RunBytes` left out of the total (no trim); `RunBytes` not lowered when runs are pruned |
| D28 | A store in flight across another instance's `PutCatalog`: an ingress's `Store` of a metric record read the source's descriptor and its hash, and before it recorded the series under that hash a new instance's put replaced the descriptor, scanned the source's series, found none of the old hash and pruned it, so the series was stored under a hash with no descriptor and left out of `*` reads (S11) until it expired (record pass 34, 2026-12-24; the code review of CS2 part (b) pass 3, open question (b): the read at `fleet/cssa/engine.go:728` and the record at `:739`, the scan and prune at `fleet/cssa/ingress.go:191-198`, in pass 3's uncommitted tree on `87ea0b7`) | decided (owner ruling, 2026-12-24, verbatim: "Prune only unheld hashes atomically (Recommended)"; the option read: "PutCatalog prunes a kept descriptor only under the same lock Store uses, after checking no series holds its hash, so an in-flight store keeps its descriptor. A row, a race test (synctest) and a plant.") — each source has one store lock. `Store` holds it for a metric record from the descriptor read until the series is recorded under that descriptor's hash; `PutCatalog` holds it from its scan of the hashes the source's series hold through the prune. A store under way when a put replaces its descriptor records its series before the scan, so the replaced descriptor is kept (D26); a store that starts after the prune reads the current descriptor. The replace itself, under the catalog's lock, is unchanged, and stores of one source wait for one another only for a metric record's descriptor read and series record. The lock is a one-slot channel, so a waiter is durably blocked under `testing/synctest` | `TestIngressPruneWaitsForStore` (`fleet/cssa`, `testing/synctest`; a test seam in `Store` between the descriptor read and the series' record): instance 1 stores a gauge, whose store reads h1 and waits at the seam; instance 2's put of a sum of the same ID runs until it blocks (`synctest.Wait`); the store and then the put finish, `DescriptorAt` answers h1, and the `*` read gives the series under h1 with no `insufficientData`. Plant: `PutCatalog` scanning and pruning without the store lock |
| D29 | Where, under which lock and how often the gateway's 128 MiB total (D13, D27, S35) is enforced: at `4ee8615` `trimRings` (`fleet/cssa/collect/capacity.go:42`) had no caller outside its tests and `latestBytes` (`:26`) none at all, so no store at the collector checked the total, and a gateway whose sources' rings (8 MiB each, 16 sources reach 128 MiB) and kept latest records passed it held them all (record pass 37, 2026-12-24; CS2 part (b) pass 5's finding and its code review's finding 1) | decided (owner ruling, 2026-12-24, verbatim: "Record pass, then a fix pass (Recommended)"; the option read: a record row decides where `trimRings` runs and its locking, for example after each store on the ingress path, under the store lock, rate-limited; then a small fix pass with a test that the total stays under 128 MiB, and a plant) — **Call site:** the collector's `ingest` (`fleet/cssa/collect/ingest.go:355-414`), once after a `cssa.export` or `cssa.logs.append` batch in which at least one record was accepted, before its reply. A batch that stored nothing (duplicates, rejections, gaps only) does not trim. `ingest`'s `Ingress.Store` (`:438`) is the only store into the gateway's rings. **What it counts:** every source the collector keeps (`sourceStores`, `fleet/cssa/collect/reader.go:31-43`: each managed server's latest ingress, open or closed while its stores are kept, D26), both channel rings of each charged as D27 counts them (`MainBytes`, `ErrorBytes`, `RunBytes`), plus those sources' kept latest records (`latestBytes`, S35). The gateway's own engine is not a source; its local rings (section 9's 16 MiB) are not in the total. **What it trims, in order:** D13's rule as `trimRings` builds it, unchanged: the rings' share is what the latest records leave of the total, over the number of rings; while the total is over the cap, the largest ring above its share is trimmed, oldest records first, by the excess. Latest records, error partitions and descriptors are never trimmed. The trim ends when the total is at or under the cap ~~or a `Trim` frees nothing~~ or no ring left is above its recomputed share (*delta review, 2026-12-24, owner ruling verbatim: "Recompute share each pass (Recommended)"*: at each pass the share is the cap, less the latest records, less the bytes of every ring whose `Trim` freed nothing, over the rings left; such a ring is done and leaves the trimmable pool; D13's note). Owner ruling on the build, 2026-12-24, verbatim: "Accept D29 as built (Recommended)". Sources are taken in managed-server name order and each source's default ring before its logs ring, so a tie between two rings trims the first. **Locking:** not the store lock. The store lock is one source's (D28) and the total is every source's, and `c.mu` is already taken before `e.mu` and a store lock (`ingressFor` → `OpenIngress` → `sweep`, `fleet/cssa/collect/credentials.go:355-370`, `fleet/cssa/ingress.go:119,141,206-216`; `sourceStores` → `(*Ingress).Stores` → `sweep`, `fleet/cssa/ingress.go:454`), so taking `c.mu` or another source's store lock under one would invert that order. Instead one collector trim lock (`Collector.tmu`, a `sync.Mutex` taken only by the trim) serializes trims, so two batches ending together never both trim the same excess. The order is: the batch's stream lock (`stream.mu`, which `ingest` holds across the batch), then the trim lock, then `c.mu` (held only while `sourceStores` takes the stores), then inside `(*Ingress).Stores` a source's `e.mu`, `src.mu` and store lock, then each ring's own lock (inside `Stats` and `Trim`). Nothing takes the trim lock, `c.mu` or a stream lock while holding a store lock. A ring's `Trim` and `Append` each take the ring's lock, so a trim beside another session's store is safe; a record trimmed between its append and its latest put is still kept by S35's table. **Rate:** once per batch that stored a record (at most 256 records and one frame), not on the engine's clock. A clock limit would let the total pass the cap by everything stored between trims, up to every source's 8 MiB of rings, and under a fixed clock the trim would never run again. A trim costs one stores take, two `Stats` and at most a few `Trim` calls per kept source; the stores take runs D12's sweep, which its own 10 s limit bounds. **Bound:** after a batch's reply the total is at or under the cap, save for bytes stored since by batches still in flight on other sessions (at most a frame each), and for what `Trim` cannot free: error partitions (10 % of each ring), run lists left once a main partition is empty, and latest records (at most 32 MiB, S35) | `TestGatewayTotalTrimmed` (`fleet/cssa/collect`, the wire, the gateway total set to 64 KiB through an unexported collector setting, as D27's test sets it small): two managed servers' producers export batches whose bytes pass the total several times over; after each reply the sum over both sources' rings (`MainBytes`, `ErrorBytes`, `RunBytes`) and their kept latest records is at or under the total, and every series' latest record is still kept; by the end both sources' rings have evicted (`Stats.Evicted`). A concurrent leg: both producers export at once from two goroutines; after both finish the total is at or under it. With the setting unset the total is `GatewayRingTotal`, 128 MiB. Plants: the trim's call removed from `ingest`; `LatestBytes` left out of the trim's total. *Delta review (2026-12-24):* `TestGatewayTrimUntrimmable` (`fleet/cssa/collect`): the review's case, ring A 95,850 bytes all error partition and ring B 63,900 main bytes with the cap 30,000 below their sum, ends at or under the cap with A's error bytes unchanged and B trimmed; two rings holding only error records, with the cap below their sum, end with the trim returned and every byte unchanged. Plants: the trim returning when a ring frees nothing (the early return as built); the share fixed at the first pass |
| P1 | Log storm | decided — ERROR reservation intact; drops counted per kind and severity; control traffic unaffected. *Record pass 28, 2026-12-23 (row P14):* in the exporter the 10 % reservation is the log lane's, because ERROR and FATAL log records, the only error-class records (`engine.go:650-653`), travel only there (`export.go:184-195`); the default lane has none | `TestLogStormReservations`; *record pass 28:* `TestErrorReserveOnLogLaneOnly`'s log-lane case (`fleet/cssa/export`) |
| P2 | Pressure above high water; with a log-level dial of `DEBUG` or `TRACE` in force; recovery after the dial ended; recovery with the dial still in force (full review F22) | decided (owner ruling, 2026-12-13, Q26, for the dial cases) — DEBUG admission lowered, then export frequency, then shed; each step emits `cssa.policy.changed` and reverts; the floor in force is the quieter of the dial's floor and the pressure floor, the dial stays recorded with its TTL running, and `cssa.policy.changed` and the `cssa.logs.setLevel` reply's `admissionFloor` report the floor in force; the configured floor; the dial's floor. *Record pass 25, 2026-12-22 (owner ruling, verbatim: "Floor in logs.Handler"):* "DEBUG admission lowered" is P9's pressure floor, applied in `logs.Handler`, so a record below it takes no `seq` and no gap is reported for it; when the steps start and stop is P11 ~~(open)~~, and the frequency step is P12 ~~(open)~~ (*same day:* both decided); shedding stays the lane queue's own (P1, W13). *Record pass 26, 2026-12-23 (owner ruling, verbatim: "export.New registers it (Recommended)"):* each step's `cssa.policy.changed` is registered by `export.New` (P13), and its fields are P11's | `TestAdaptivePressurePolicy` (*record pass 25:* ~~built once P11 and P12 are ruled~~ ~~built in CS2 part (a) pass 4~~ *record pass 26:* built in CS2 part (a) pass 5, with P11's and P12's cases), `TestPressureComposesWithDial` |
| P3 | One noisy source at the collector | decided — its budgets enforced; other sources unaffected | `TestPerSourceFairness` |
| P4 | Series or entity cardinality over the cap | decided — new keys rejected; overflow counted. *Record pass 36 (S35):* a new key whose latest record would take its source over 2 MiB, or the gateway over 32 MiB, is rejected and counted the same way | `TestCardinalityCaps` |
| P5 | Slow reader or lagging subscription (review R40) | decided — `cssa.changed` carries `resnapshot: true`; producers never block | `TestSlowReader` |
| P6 | Window budget exhausted (review R13) | decided — the series keeps its latest value; its window reports unavailable, reason `window_budget`, counted | `TestWindowBudget` |
| P7 | Over 16 subscriptions on a reader session (review R40) | decided — refused with 3001 `busy` | `TestReaderCaps` |
| P8 | A new entity at the entity cap while expired or tombstoned entities are held; at the cap with every entity live (record pass 11; CS1 review, `state.go:90-97` at pass 1) | decided (owner ruling, 2026-12-20, "Evict expired/tombstoned first (Recommended)") — one expired or tombstoned entity is evicted, the oldest by its record time, the lower key on a tie, and the new entity stored; evictions counted; a live entity is never evicted; with none to evict, P4's refusal (3007) and overflow count. Cost: an evicted tombstone no longer guards its revision, so a later lower revision of that entity is accepted as new | `TestEntityCapEviction`; plants: no eviction at the cap, a live entity evicted, the newest candidate evicted first |
| P9 | Where P2's DEBUG step applies (the PLAN's CS2 part (a) pass 3, missing case 1; record pass 25): a record below the floor in force reaching `logs.Handler` through `Enabled`, and through a direct `Handle`; pressure rising between a logger's `Enabled` and its `Handle`; a record made outside `logs.Handler` and emitted through `Engine.Emit`, CSSA's own diagnostics included; a handler whose `Level` is already at or above the pressure floor | decided (owner ruling, 2026-12-22, verbatim: "Floor in logs.Handler") — the floor applies where log records are made. The engine holds one `core.AdmissionFloor` in `core.Stores` (field `Floor`), with `SetPressure(severity int)` (0 clears it) and `Pressure() int`, read and written atomically. Its only writer is the exporter (`fleet/cssa/export`), through `Stores(core.Mint())`: it sets `cssa.LevelInfoNumber` when P11's high water holds on its log lane's queue of unsent records, the lane that carries what the floor drops (row W6), and 0 at P11's recovery. `logs.Handler` takes the pointer at construction and reads it on every call. `Enabled` reports a level at or above the floor in force, the quieter of the handler's level floor (`HandlerOptions.Level`, default INFO) and the pressure floor. `Handle` makes the same check first; for a record below it, it returns nil, having emitted and counted nothing, so the record takes no `seq`, is not a drop, and needs no gap report. `NewHandler`, `NewLogger` and `HandlerOptions` keep their signatures. `Engine.Emit` is not floored: a record made outside `logs.Handler` keeps its admission, and the lane queue's shed covers it (P1, W13). A handler already at or above the pressure floor is unchanged by it. *Record pass 26, 2026-12-23 (owner ruling, verbatim: "Handle checks both"):* confirmed as written, and this is not the recommended option the question offered. `Handle` makes the same check as `Enabled`, the handler's level floor and the pressure floor, and a record below either returns nil, emitted and counted nowhere. Pass 4 built `Handle` with the pressure floor only (`logs.go:105-108` in pass 4's tree) because L11's `TestSeverityMapping` called `Handle` below the handler's level; that build is reverted, and L11's test changes (row L11) | `TestHandlerPressureFloor` (`fleet/cssa/logs`): the pressure floor at INFO, `Enabled(DEBUG)` false; a direct `Handle` of a DEBUG record emits nothing and leaves `cssa.log.records` unchanged, and the next INFO record's `seq` follows the previous one's; cleared, DEBUG admitted again; a WARN handler stays WARN; a DEBUG record through `Emit` admitted; *record pass 26:* with no pressure floor, a direct `Handle` of a DEBUG record on a default (INFO) handler emits nothing, leaves `cssa.log.records` unchanged and takes no `seq`, and the same record on a handler at DEBUG is admitted. `TestFloorRecordsNeedNoGap` (`fleet/cssa/export`): the floor set through `Stores` during a DEBUG and INFO stream; the log lane's batches are contiguous and carry no gap range. Plants: `Handle` without the floor check; the louder of the two floors taken; the pressure floor copied as a value at construction; a floored record counted in `cssa.log.records`; *record pass 26:* `Handle` without the handler's level check |
| P10 | Which of 0047's work P9 moves into CS2 (the ruling's stated cost: "changes the logs API and pulls 0047 work forward"; record pass 25) | decided (derived from the ruling, 0047 row U13 and 0047's PLAN, LV1 steps 1 and 4; no new ruling) — CS2 builds the engine-held floor and its composition in `logs.Handler` (0047 U13's rule, the quieter of the level floor and the pressure floor), with the handler's own `Level` as the level floor. 0047's LV1 keeps the rest: the configured floor from `LogExportOptions.InitialFloor` and the dial, both written into the same `core.AdmissionFloor`; `cssa.logs.setLevel` and its replies' `admissionFloor`; the TTL; and `TestPressureComposesWithDial`. Until LV1, `InitialFloor` is read and not applied, as at pass 3; no CSSA tag precedes LV1 (PR8, CS3). LV1 step 1's "where CS1 put it" is answered: `logs.Handler` and `core.AdmissionFloor` | P9's tests; 0047's LV1 map unchanged |
| P11 | When P2's steps start and stop: a lane queue's high-water mark, the recovery point, and which lane's queue drives which step (record pass 25) | decided (owner ruling, 2026-12-22, verbatim: "75% high water, recover below 50% (Recommended)"; record pass 25's outcome, struck: ~~**open** — the ruling "Floor in logs.Handler" placed the floor and set no threshold. Pass 3's numbers (high water at 75 % of a lane's queue, recovery below 50 %) belonged to the option not chosen and are not adopted here. The question goes to the owner~~) — each lane is judged on its own queue of unsent records (4,096). It reaches high water when the queue holds 3,072 or more (75 %), and recovers when it falls below 2,048 (50 %). Between the two its state does not change. On the log lane, high water raises P9's pressure floor to INFO; on the default lane it starts P12's step. Shedding stays the queue's own when it is full (P1, W13). Recovery restores the lane at once: the floor cleared, or the cadence back to 1 s. Each change emits one `cssa.policy.changed` (A.8: `trigger` `high_water` or `recovered`, `admissionFloor` the floor in force, `exportIntervalSeconds`, `shedding`). *Record pass 26, 2026-12-23 (owner ruling, verbatim: "export.New registers it (Recommended)"; the option read: "export.New registers the event's schema (a different document under that name returns ErrConflict); the floor reads 'info' until LV1; shedding means the queue is full; the interval is the default lane's"):* the event's fields are: `trigger` `high_water` on entering high water and `recovered` on recovery (`reader_lag` is not emitted by CS2); `admissionFloor` `info` on every CS2 event, because before 0047's LV1 no engine-wide level floor exists, each handler has its own `Level`, and the handler default is INFO (LV1 then reports the configured or dial floor in force, Q26); `shedding` true when the lane's queue of unsent records is full (4,096) at the change, false otherwise; `exportIntervalSeconds` the default lane's cadence at the change, on an event from either lane (the log lane's own never changes). The exporter emits it through `Engine.Emit` with scope name `cssa`, as the engine's own diagnostics are (`engine.go:474` in pass 4's tree), once `export.New` has registered it (P13) | `TestAdaptivePressurePolicy` (`fleet/cssa/export`; with P2's cases; *record pass 26:* each event's four members are checked, with the queue one short of full and at full, and the cadence 4 s on the default lane and 1 s on the log lane when the log lane's event is read): the log lane at 3,071 unfloored, at 3,072 floored at INFO with one `high_water` event; drained to 2,048 still floored, to 2,047 cleared with one `recovered` event; the default lane's queue at high water leaves the floor unset; the same marks on the default lane start and end P12's step. Plants: recovery at the high-water mark (no hysteresis), so a queue at 3,071 clears the floor; high water at 50 %; the floor raised by the default lane's queue; *record pass 26:* `shedding` taken from the high-water mark instead of the full queue; `exportIntervalSeconds` read from the log lane's cadence on a log-lane event. *Record pass 27, 2026-12-23 (owner ruling, verbatim: "Pass error class through"):* the ruling's `shedding`, the lane's queue truly full at 4,096, is this row's as written; ~~whether the default lane can reach it is open at P14, because its error-class premise does not hold there.~~ *Record pass 28, 2026-12-23 (owner ruling, verbatim: "No reserve on the default lane (Recommended)"):* the default lane has no reserve and reaches 4,096 (P14), so its `shedding` is true when its queue is full at the change, as the log lane's is. A lane with no session is judged as D19 says: the log lane at its pressure tick, the default lane only at an export tick of a session |
| P12 | P2's export-frequency step: on which lane, by how much and how often it lowers, and its bound, within A.8's `exportIntervalSeconds` 1–30 (record pass 25) | decided (the same ruling; record pass 25's outcome, struck: ~~**open** — as P11~~) — on the default lane only, while it is at P11's high water. Its export cadence doubles at each export tick (1, 2, 4, 8, 16, then 30 s, capped at A.8's 30), so coalescing (D10) replaces more queued totals and entity states. Each change emits `cssa.policy.changed` with the new `exportIntervalSeconds`. At recovery the cadence returns to 1 s at once. The log lane's cadence never changes, because a longer interval would only delay its records. The step does not change liveness: section 8's heartbeat rule and D11 hold under it, so the source does not go stale because of it (W11) | `TestAdaptivePressurePolicy`, its frequency cases: the default lane held at high water gives intervals 1, 2, 4, 8, 16, 30, 30 s, each with one event; at recovery, 1 s and one `recovered` event; a log lane at high water keeps 1 s; the source stays live through the step. Plants: the cadence doubled on the log lane; no cap (60 s reached); the cadence not reset at recovery; the cadence stepped without the event. *Record pass 27, 2026-12-23:* no export tick runs while the default session is down, so the step neither starts nor advances then and the cadence holds until the next session's first tick (D19's case; derived from this row's "at each export tick", no new ruling) |
| P13 | `cssa.policy.changed` before anything has registered it (the PLAN's CS2 part (a) pass 4, missing case; record pass 26): `export.New` on a fresh engine; on an engine where the same document is already registered; on an engine where another document is registered under that name; a later `Register` of another document after `New`; a second `New`; an engine whose `Shutdown` has begun; an emitted event whose payload breaks the document | decided (owner ruling, 2026-12-23, verbatim: "export.New registers it (Recommended)") — `Engine.Emit` refuses an event with no registered schema (`engine.go:573` in pass 4's tree), and the engine pre-registers only its metric templates, so `export.New` registers the committed `cssa.policy.changed` document (`wire.FleetEventSchemas`, `wire/schema.go:116`; that one document, no other event or state schema) through `Engine.Register` before it attaches the exporter. The same document already registered: a no-op, and `New` goes on. Another document under that name: `New` returns `ErrConflict` (the catalog's row S4 refusal, `catalog.go:285`), attaches nothing, and the engine reports no exporter. A later `Register` of another document under the name is `ErrConflict` the same way. A second `New`: the registration is a no-op and the attach returns `ErrConflict` as before (record pass 24). A closed engine: `ErrClosed` as before. A payload that breaks the document (an `exportIntervalSeconds` of 0 or 31, an unlisted floor) is refused by `Emit` as any event is. The engine does not pre-register CSSA's own events (the option not chosen), so an engine with no exporter refuses the name as unregistered, as today | `TestPolicyEventRegistration` (`fleet/cssa/export`): after `New`, a valid event is admitted and read back, and `interval` 0, 31 and a floor `loud` are refused; the same document registered first, `New` succeeds; another document first, `New` is `ErrConflict` and `Health` shows no exporter; another document registered after `New`, `ErrConflict`; a second `New`, `ErrConflict`; an engine with no exporter refuses the event. Plants: `New` without the registration (the event refused as having no registered schema); a conflicting document ignored (`New` returns nil); the same document treated as a conflict |
| P14 | The default lane's queue full: whether its records can reach 4,096, so that P11's `shedding` is true there (record pass 27; the PLAN's CS2 part (a) pass 5, finding 2) | decided (owner ruling, 2026-12-23, verbatim: "No reserve on the default lane (Recommended)"; the option read as the PLAN's CS2 part (a) pass 6 put it: P1's 10 % reserve is for ERROR and FATAL log records, which only the log lane carries; the default lane admits to 4,096, so its `shedding` means truly full) — the default lane's queue has no reserve: it admits every record until it holds 4,096 and sheds the next, reported `shed` (W13), and a `cssa.policy.changed` judged with it full carries `shedding` true (P11). The log lane keeps P1's 10 % reserve: a record that is not error class is shed once its queue holds 3,687. The ruling of record pass 27, "Pass error class through", is superseded for the default lane, because its premise does not hold there: the engine marks a record error class only when it is a log record at ERROR or above (`engine.go:650-653`), and log records go only to the log lane (`export.go:184-195`), so no default-channel record is error class and passing the flag through (`export.go:204`) would have changed nothing. ~~**open** — the owner ruled, verbatim, "Pass error class through" (not the recommended option); the option read: "Let error-class records use the 10% reserve so the lane can reach 4,096; shedding then means truly full. Behaviour change in export.go." Its premise does not hold. The engine marks a record error class only when it is a log record at ERROR or above (`engine.go:650-653` in pass 5's tree), and log records go only to the log lane (`export.go:184-195`), so no default-channel record is error class. Passing the flag through (`export.go:204`) leaves the default lane shedding every record at 3,687 (`lane.go:269-270`), and its `shedding` stays false. The question goes to the owner (the PLAN's CS2 part (a) pass 6)~~ | `TestErrorReserveOnLogLaneOnly` (`fleet/cssa/export`): the default lane, its outbox given no room, holds 4,095 gauge records and its export tick's `high_water` event carries `shedding` false; it holds 4,096, a 4,097th is shed and pending as `shed`, and the event carries `shedding` true; the log lane, its outbox given no room, holds 3,687 of 4,096 INFO records, then 410 ERROR records fill it to 4,096. Plants: the reserve applied on the default lane (pass 6's `enqueue`); no reserve on the log lane. ~~none until it is ruled~~ |
| R1 | Ring wrap, overwritten cursor | decided — 3011 `cursor_expired`; reads start only at complete records | `TestRingCursorExpired` |
| R2 | Corrupt record (CRC32C mismatch), planted through a test-only hook | decided — `corrupt_record`; skipped and counted | `TestRingCorruption` |
| R3 | Error partition under an INFO storm | decided — ERROR records survive | `TestErrorPartitionSurvives` |
| R4 | Rate with one sample, or a zero interval | decided — "insufficient data", not zero | `TestRateNeedsTwoSamples` |
| R5 | Counter reset (new `startTime`) | decided — reset-aware difference; no negative rate | `TestResetAwareDifference` |
| R6 | Cumulative samples aggregated over a window | decided — differences, never sums; Socratic's 100+100+100 is 0 new activity | `TestNoCumulativeSummation` |
| R7 | Percentiles across sources | decided — merged histograms, never averaged percentiles | `TestMergeNotAverage` |
| R8 | Process restart (review R22) | decided — rings, state and windows start empty in a new generation; nothing is restored or claimed as restored | `TestRestartStartsEmpty` |
| R9 | Long-term history (30-day views) | out of scope (owner ruling, 2026-12-12, Q2) — a later history-adapter record, landed before Socratic Thinker's legacy history is removed | — |
| R10 | Quantile whose rank falls in the overflow bucket (review R8) | decided — linear interpolation within buckets; overflow returns the last finite bound with `lower_bound` | `TestQuantileInterpolation` |
| R11 | Cursor of a newer record format; unknown ring (review R8, R28) | decided — `unsupported`; `unavailable`; each is one error code, never also a result flag | `TestCursorErrorCodes` |
| R12 | Respawn mid-read: a cursor taken before the instance boundary; an eviction that spans the boundary (full review F1) | decided — the read resumes after the cursor's ring position, no record repeated, the boundary reported; cursors stay monotonic in the ring; one `evicted` gap per instance, in `(instanceId, seq)` terms | `TestCursorAcrossInstanceBoundary` |
| R13 | A records read with no cursor; with a cursor whose ring differs from the named source or channel; with `severityMin` on the default channel or `kinds` on the logs channel; a series read of a derived series; of another source (full review F19) | decided — starts at the oldest retained record of the named ring; 3005; 3005; computed by the engine per A.8 and returned like a descriptor series; read with the named `source` | `TestReadQueryShape` |
| R14 | A record its ring cannot hold: its encoded size, with the ring's per-record overhead, is over the partition it belongs to (the error partition for ERROR and FATAL, else the main one), which only a configured `Sizes.LocalRingBytes` small enough can make so (record pass 14, 2026-12-21; CS1 review, `engine.go:638`) | decided (owner ruling, 2026-12-21, "Blockers, seq, real bugs (Recommended)") — `Emit` returns `ErrTooLarge` (3008) before the record touches the state store, the windows, the ring or a sink; it takes no `seq`, so its channel's sequence has no hole and needs no gap; the refusal is counted | `TestRingRefusalTakesNoSeq`; plants: the refusal ignored, so the `seq` is consumed with no ring record; the record handed to the sinks after a refusal |
| L1 | `logs.Handler` conformance; slogtest's "zero-time" case, a record with a zero `Record.Time` (full review F15) | decided — passes `testing/slogtest`, groups `G`, `H`, `I` kept as nested objects; `WithAttrs`, `WithGroup`, `LogValuer`, reserved fields; the record has no `time`, is accepted locally and at the collector, and keeps its ring position | `TestHandlerSlogtest`, `TestReservedFields` |
| L2 | Secret in any string member of any kind, for every redaction pattern, at the producer and at collector ingress (review R18) | decided — redacted before every sink and again at ingress; planted secret per pattern. *Record pass 11, 2026-12-20 (CS1 review C1, C2, I1):* the engine copies a record at `Emit` before redacting it, so a caller that changes its record afterwards reaches no sink; a state entity, `scope.version` and a log's `severityText` are redacted too, with the non-lengthening replacement for the capped members; the policy carries every pattern of MagicTools' `internal/redact`, copied. *Record pass 14, 2026-12-21 (CS1 review, `record.go:70-101`, `seed.go:117-118`; owner ruling "Blockers, seq, real bugs (Recommended)"):* every member A.1 or A.2 caps takes row S19's non-lengthening replacement, so a record within its caps before redaction is within them after it: `sessionId`, `operationId`, `scope.version`, a log's `eventName`, `severityText` and `error.type`, a span's `name` and `statusMessage`, string attribute values of metric, span and state records, metric dimension values and the state entity; the log body, a log's attributes and `error.message`, which row L3 bounds after redaction, keep `[REDACTED]`. A `key=value` assignment whose key is a secret word (`fleet/diagnostics.Redact`'s list: password, passwd, pwd, secret, api key, access key, client secret, token, authorization, and this policy's longer names built on them) ends an unquoted value only at whitespace, a quote, `,` or `}`, as `fleet/diagnostics.Redact` does, so `password=abc&def12345` loses its whole value; on every input of `fleet/diagnostics`' own tests and of a generated set over its keys and separators, the policy redacts each span `fleet/diagnostics.Redact` redacts, except `internal/redact`'s three reviewed exceptions: an ordinary word (letters only, under 20 bytes, no capital after its first letter) after `Bearer`, `Basic` or `Token` with no Authorization label, a plain number after `token` (`token: 128000`), and a snake_case word after `token` | `TestRedactionEverySink`, `TestIngressReRedaction`; *record pass 11:* `TestRedactionEverySink` over log, span, event, state (entity and payload) and metric records, `TestEmitDoesNotAliasCaller` (race), `TestInternalRedactProbes`; *record pass 14:* `TestRedactionKeepsCaps` (each capped member at its cap holding a secret, through a sink), `TestDiagnosticsParity`; plants: each capped member given `[REDACTED]` again; the unquoted secret-word value ending at `&` and `;` again *Record pass 15, 2026-12-21 (owner ruling "Map to a reserved \"redacted\" value (Recommended)"):* a metric dimension value that the descriptor's declared `values` allow and that the policy rewrites is stored as `[REDACTED]`, which every allowlist implicitly accepts; the decision is row L23. |
| L3 | Oversize record (review R14); the worst case, 32 attributes of 256 control characters each, which still exceeds 16 KiB with an empty body (full review F11) | decided — attributes, then error, then body are bounded so the encoded record is ≤ 16 KiB; structured truncation at UTF-8 boundaries; then attributes are dropped from the last, each counted in `droppedAttributes`, and then the error message is cut, so the record always fits | `TestStructuredTruncation` |
| L4 | Stalled sink | decided — other sinks and callers unaffected; drops counted | `TestStalledSinkIsolation` |
| L5 | Terminal escapes and HTML in log text; *record pass 14, 2026-12-21 (the second CS1 review; owner ruling "Second reviewer now, in parallel (Recommended)"):* zero-width and format characters (U+200B to U+200D, U+2060 to U+2064, U+FEFF) and the tag characters (U+E0000 to U+E007F) | decided — escaped at presentation; *record pass 14:* those characters escaped too | `TestPresentationEscaping`; *record pass 14:* its zero-width, format and tag cases; plant: U+200B passed through |
| L6 | Log volume counter | decided — `cssa.log.records{severity}` increments per record | `TestLogVolumeCounter` |
| L7 | `get_internal_logs` with no `source`, a managed-server `source`, or `*`; `analyze_system_logs` (review R46) | decided (owner ruling, 2026-12-12, re-ruled) Q10 V1 — default is the serving process's own source; a named source or `*` reads those rings; `analyze_system_logs` sees every source; records from producer processes redacted twice, MagicTools' own and captured stderr once, by the same policy (full review F7) | `TestGetInternalLogsSources`, `TestAnalyzeSystemLogsFleetView` |
| L8 | Child stderr and panic output, before and after the child's hello, and from a child with no CSSA engine; a line the adapter drops or an eviction removes; a forwarding child (full review F6; delta check D-5) | decided — bounded line adapter; trusted managed-server source; stored in the managed server's `logs` ring at a gateway-assigned ring position, with the spawn's child generation, scope `stderr`, and no `seq`, outside the producer's sequence and dedup; the child's `instanceId` only once its hello has bound one, so none before the hello and none from a child with no CSSA engine; each line a body, never parsed; counted, no gap range; its stderr sink is off, so no record arrives twice | `TestChildStderrCapture` |
| L9 | Attribute named on the deny list, by last segment or `_` suffix; descriptor dimension of the same name (review R18) | decided — dropped and counted; dimensions are exempt | `TestDenyListMatching` |
| L10 | Every `slog.Kind`, an out-of-bound `int64` or `uint64` (review R6) | decided — converted per section 5; an out-of-bound integer becomes its decimal string | `TestSlogKindConversion` |
| L11 | Levels TRACE, FATAL and custom (review R6) | decided (owner ruling, 2026-12-12) Q9 — `clamp(level+9, 1, 24)`; `LevelTrace` −8 → 1, `LevelFatal` 12 → 21, `Info+2` → 11. *Record pass 26, 2026-12-23 (owner ruling on P9, verbatim: "Handle checks both"):* a direct `Handle` is held to the handler's level floor (P9), so the test builds its handler with `HandlerOptions{Level: slog.Level(math.MinInt)}`, the lowest level in its table, and every case still reaches the mapping | `TestSeverityMapping` (*record pass 26:* changed to set that level; its cases and assertions are unchanged, and it still pins the mapping of the extremes) |
| L12 | PEM private-key block across lines (review R45) | decided — header, body and footer redacted | `TestRedactPEMBody` |
| L13 | A configured sub-server's logs; MagicTools' Badger log sink and MCP log bridge | decided (owner ruling, 2026-12-12, re-ruled) Q10 — the logs reach the collector on the log channel; the Badger sink and MCP bridge are deleted; no CSSA sink sends `notifications/message` | `TestSubServerLogsOverLogChannel`, `TestMagicToolsLegacyLogSinksRetired` |
| L14 | Fleet log file, from section 14 step 3; MagicTools' own records in the process that runs the collector; a secondary's own records; captured child stderr (full review F7, F8; delta check D-5) | decided (Q10) — written only by the collector, JSON Lines, rotating and bounded; no child opens it, legacy children included (L20); handed to the collector by that process's host `cssa.Sink`, with the file sink of its own engine off; written by the secondary's own file sink to its instance log file `<name>.<id>.log`, never to the fleet log file; written by the collector | `TestFleetLogSingleWriter` |
| L15 | Spawn by the primary, before the last cutover, of a server that is orchestrated (`ORCHESTRATOR_ENABLED: "1"`), whose child speaks CSSA, and whose child does not; of one not orchestrated; by a secondary; any spawn after the last cutover; any spawn's LLM token, with the backplane enabled and disabled; the resolved configured level; in the child, `MCP_CSSA_LOG_LEVEL` present and not a level name, missing with `MCP_CSSA_ENDPOINT` present, and no CSSA variable at all (Q10, Q17; owner rulings Q23, Q24, Q25, Q28; full review F18, F20; delta check D-5) | decided — `MCP_CSSA_ENDPOINT`, `MCP_CSSA_CREDENTIAL` and `MCP_CSSA_LOG_LEVEL`, `logsAllowed` set, and `MCP_LOG_FILE` (the legacy file from step 3, L20) and `ORCHESTRATOR_LOG_LEVEL`; that child opens the `logs` profile, ignores the legacy variables, and is cut over once its current instance opens a CSSA session; that child uses the legacy variables, has no log channel and is not cut over; the legacy variables, no CSSA variable and no upstream export; the same (A23); no legacy variable; `MCP_LLM_TOKEN` minted per spawn and revoked at exit, and none, as today; `MCP_CSSA_LOG_LEVEL` carries the fleet-wide resolved configured level (`mcpLogLevel`, else `logLevel`, else `INFO`; rule in 0047), always a level name; `INFO` and one warning; no log session and one warning; no warning and no log channel | `TestSpawnLogSignal`, `TestSpawnLLMTokenPerSpawn` |
| L19 | A child's `get_internal_logs`, registered by the same `cssamcp.RegisterInternalLogsTool`, with no `source`; with `*`; with any name, `magictools` included (second re-check follow-up 6) | decided (gap fill, owner ruling Q21) — the same declared input schema as the gateway's (A.11); the child's own ring; the same; a tool error naming it | `TestChildInternalLogsSource` |
| L20 | From section 14 step 3, any spawn before the last cutover, its child speaking CSSA or not; `analyze_system_logs` before the last cutover; the last cutover (full review F8; owner ruling Q28) | decided — `MCP_LOG_FILE` names `<name>.legacy.log` beside the configured `<name>.log`, never the fleet log file; a child that does not speak CSSA appends to it, and one that does ignores it; it tails the fleet log file and the legacy file; `MCP_LOG_FILE` leaves every spawn and the legacy tail stops. *Record pass 3 (row Y10):* that last case faces sub-servers, so it waits for their adoptions and is outside this PLAN while duckduckgo is held; the PLAN tests the first three cases | `TestLegacyChildLogFileSeparate` |
| L21 | `get_internal_logs`, the gateway's or a child's copy, called with `max_lines` absent, zero or negative, within 1 to 1000, or above 1000; with `session_id`, matching or matching nothing; with matching records whose text exceeds 256 KiB, up to 1000 records of 16 KiB each (L3); `InternalLogsOptions.MaxLines` or `MaxOutputBytes` zero, negative or above the ruled bound (PLAN follow-up 1; record pass 5, 2026-12-15) | decided (owner ruling, 2026-12-15, verbatim: "Keep args, cap at 256 KiB (Recommended)") — the tool keeps today's members beside Q10's `source` (L7, L19): `max_lines` asks for the newest records, 25 when absent, zero or negative, at most 1000; `session_id` keeps only records whose rendered line contains it, as today, and the empty-result texts stay `[NO LOGS AVAILABLE]` and `[NO LOGS AVAILABLE FOR SESSION]` (`fleet/diagnostics/tool.go:28-29`). The result text is capped at 256 KiB (262,144 bytes, the fleet copy's cap at `tool.go:21`): the newest whole records that fit are kept, never a part of one, and, when any are ~~left out~~ left out by the byte cap, one truncation line, inside the cap, names how many older matching records were ~~left out~~ left out by the byte cap (none when all fit); a record is at most 16 KiB (L3), so the newest always fits. Without the cap, 1000 records of 16 KiB exceed go-mcp-lib's default 4 MiB frame (its 0024 row V48). `InternalLogsOptions` gains `MaxLines` (zero means 1000) and `MaxOutputBytes` (zero means 262,144); a negative value, `MaxLines` above 1000 or `MaxOutputBytes` above 262,144 is a registration error, so the ruled bounds are ceilings a host may only lower, and the default of 25 is lowered to `MaxLines` when that is smaller (A.7, A.11). *Record pass 5, 2026-12-15 (floor):* `MaxOutputBytes` must be at least one maximum record (16 KiB, 16,384 bytes, L3) plus the truncation line at its longest, the line naming 999 records left out by the byte cap (at most 1000 are asked for and at least one is kept); a lower non-zero value is a registration error, under the same rule as a value above 262,144, so "the newest always fits" holds for every accepted value | `TestInternalLogsOutputBounded`: `max_lines` absent, 0 and −1 return 25 small records with no truncation line, 5000 returns 1000; `session_id` keeps only matching records, and one matching nothing returns `[NO LOGS AVAILABLE FOR SESSION]`; 1000 records of 16 KiB return text of at most 262,144 bytes holding only whole records, the newest kept, and exactly one truncation line naming the count left out by the byte cap; the same on a child's copy (L19); options of −1, `MaxLines` 1001 and `MaxOutputBytes` 262,145 fail registration; *record pass 5 (floor):* `MaxOutputBytes` one byte below the floor fails registration, and at the floor it registers and 1000 records of 16 KiB return the newest record whole and one truncation line naming 999; plant: the cap removed in a scratch copy, so 1000 × 16 KiB exceeds 4 MiB, FAILs; *record pass 5 (floor):* plant: the floor check removed in a scratch copy, so `MaxOutputBytes` 1 registers and the newest record does not fit, FAILs |
| L22 | A `logs` handler made with a scope that carries a version; the handler's options (record pass 14, 2026-12-21; the second CS1 review: section 4 gave `scope cssa.Scope` and `opts HandlerOptions`, A.7 and the code `scope string` and `opts *HandlerOptions`, so a log record lost `scope.version`) | decided (owner ruling, 2026-12-21, "Section 4: typed Scope (Recommended)"; the second CS1 review) — section 4's signatures hold: `NewHandler(e *cssa.Engine, scope cssa.Scope, opts HandlerOptions)` and `NewLogger` likewise; every record the handler emits carries the scope's name and version; A.7's `logs` row is amended to match | `TestHandlerScopeVersion`; plant: the handler emitting the scope's name with no version |
| L23 | A metric dimension value that the descriptor's declared `values` allow and that the redaction policy rewrites, for example a declared value shaped like a credential (record pass 15, 2026-12-21; CS1 pass 4 left it pending) | decided (owner ruling, 2026-12-21, "Map to a reserved \"redacted\" value (Recommended)") — the stored value is the reserved token `[REDACTED]` (`redact.Marker`), the whole value, not a partial rewrite. A.3 and row L2 name no dimension-specific token, so this is the policy's own marker, row S19's replacement for any span of 10 bytes or more; at 10 bytes it is within A.1's 256-byte cap for any value. Every allowlist implicitly accepts `[REDACTED]`: `checkMetric` (at `Emit` and, in CS2, at ingress), so the stored record stays valid and its series shows as redacted. The caller-side check of `metric.Meter` is unchanged: it judges what a caller passes, before redaction. A dimension that declares no values keeps row L2's non-lengthening replacement. A value that is not rewritten, or not in a declared list, is unchanged; an undeclared value is still refused before redaction | `TestDimensionRedactedStaysAllowed` (a declared list holding a credential-shaped value: through `Emit` the series keeps it as `[REDACTED]`; a short one the policy rewrites to asterisks also becomes `[REDACTED]`; `[REDACTED]` emitted directly is accepted; an undeclared value is still refused; a dimension with no list keeps the non-lengthening replacement); plants: the stored value left as the policy's partial rewrite (the series is then dropped as outside the list); `checkMetric` not accepting the marker |
| C1 | Several dashboards reading | decided — collection unchanged; no extra samples | `TestReadsAreSideEffectFree` |
| C2 | Expensive collector failure | decided — last success and error reported; no zeros | `TestCollectorFailureReported` |
| C3 | Resident memory or host CPU on macOS or Windows (review R36) | decided — ~~`unavailable`, reason `unsupported_os`~~ *record pass 20, 2026-12-22 (owner rulings "Turn it on everywhere" and "Rewrite with runtime/metrics"):* host CPU is read through gopsutil on Linux, macOS and Windows, by the opt-in `runtimemetrics/hostcpu` (rows C7, C8); on any other GOOS it stays `unavailable`, reason `unsupported_os`. Resident memory is replaced by `runtime.go.memory.used` (row C6), which `runtime/metrics` supplies on every OS, so `runtimemetrics` itself reports no `unavailable` figure on any OS | ~~`TestRuntimeSamplerUnsupportedOS`~~ *record pass 20:* `TestRuntimeSamplerEveryOS` (renamed from it: every `runtimemetrics` template carries a value on each OS, and `host.cpu.utilization` is not sampled without `hostcpu`), and `TestHostCPUUtilization`, run natively on Linux, macOS and Windows; *record pass 21, 2026-12-22:* plant: `hostcpu`'s `errUnsupported` read error not mapped to `unsupported_os`, caught by `TestHostCPUReading`'s "unsupported OS" case (it replaces the removed C3 plant of that behaviour); *record pass 13, 2026-12-20 (row C5):* the sampler observes through `metric.Observer.ObserveUnavailable`; plants: `ObserveUnavailable` accepted on a sum, and a second `Register` on one engine accepted; *record pass 20:* plants: `runtimemetrics` registering `host.cpu.utilization` again; on macOS, and on Windows, `hostcpu` reading a fixed zero; macOS, and Windows, left out of the gopsutil build |
| C4 | Observable callbacks; negative `Add` (review R20) | decided — callbacks run on the sampler, never on a read; a negative `Add` is ignored and counted | `TestObservableInstrumentsOnSampler`, `TestNegativeAddIgnored` |
| C5 | An observable callback has a figure the platform cannot supply, or one not computed yet; a second `runtimemetrics.Register` on one engine (record pass 13, 2026-12-20; the section 10 review of CS1 pass 3) | decided (owner ruling, 2026-12-20, "ObserveUnavailable, gauges only (Recommended)") — `metric.Observer.ObserveUnavailable(reason string, attrs ...cssa.Attribute)` records a gauge point `status: "unavailable"` with that reason for that attribute set. It is allowed on gauge instruments only, with reason `unsupported_os` or `not_ready`; on a sum or counter, or with any other reason, the observation is dropped and counted (`cssa.records`, `stage` `metric`, `reason` `invalid`). `collector_error` stays the engine's own (row C2: a failed callback); `window_budget` and `overflow_bucket` stay the query layer's. A second `runtimemetrics.Register` on one engine returns `ErrConflict` (`CodeConflict`), and so does any second observable over one descriptor; after `Unregister`, `Register` succeeds again | `TestObserveUnavailable` (metric), `TestRegisterTwiceConflicts` (runtimemetrics); plants: `ObserveUnavailable` accepted on a sum; a reason outside `unsupported_os` and `not_ready` accepted; a second `Register` on one engine accepted |
| C6 | The process memory figure `runtimemetrics` samples (record pass 20, 2026-12-22; `runtimemetrics/runtime_linux.go:60` at `65e97c7` read `/proc/self/statm`, a `procfs` site that 0010's guard refuses, and macOS and Windows had no reader) | decided (owner ruling, 2026-12-22, "Rewrite with runtime/metrics") — the fleet template `process.memory.resident` is replaced by `runtime.go.memory.used`: gauge, unit `By`, value type int, no dimensions. Its value is `runtime/metrics` `/memory/classes/total:bytes` minus `/memory/classes/heap/released:bytes`: the memory the Go runtime has mapped read-write into the process, less the heap memory it has returned to the operating system. It is OpenTelemetry's `go.memory.used`. It excludes memory mapped by cgo or `syscall` code, and it is not the resident set size. It is supplied on every OS and bounded to A.1's integers; a key that is not a uint64, or released bytes above the total, is that instrument's `collector_error` (row C2). No `/proc` read remains in `runtimemetrics` | `TestRuntimeSamplerEveryOS` (a positive value on every OS), `TestGoMemoryUsed` (the subtraction; a key that is not a uint64; released above total), `TestTemplateCatalogDocumented` (metric) with the new ID; plants: the released bytes not subtracted; the template left as `process.memory.resident`; a key that is not a uint64 read as 0 |
| C7 | How a host gets `host.cpu.utilization`, now that `runtimemetrics` no longer registers it (record pass 20, 2026-12-22) | decided (owner ruling, 2026-12-22, "Opt-in host CPU sub-package (Recommended)") — package `fleet/cssa/runtimemetrics/hostcpu` exports `func Register(e *cssa.Engine) (metric.Registration, error)`, the shape of `runtimemetrics.Register` (A.7; section 4's constructors take the `*cssa.Engine`). It adds one observable gauge for `host.cpu.utilization` on a meter of scope `cssa.runtime`. A nil engine is `ErrInvalid`. A second call on one engine is `ErrConflict` (row C5's rule for a second observable over one descriptor); after `Unregister`, `Register` succeeds again. It registers beside `runtimemetrics.Register` on one engine, in either order, without conflict. `runtimemetrics.Register` registers the other five templates only | `TestHostCPURegister`; plants: a second `hostcpu.Register` on one engine accepted; `runtimemetrics` still registering `host.cpu.utilization` |
| C8 | One host CPU reading, and the figure computed from two (record pass 20, 2026-12-22; gopsutil v4.26.3 `cpu/cpu.go:94-99`, `cpu/cpu_linux.go:105-124`) | decided (owner rulings, 2026-12-22, "Use gopsutil in fleet (Recommended)" and "Turn it on everywhere") — on Linux, macOS and Windows a reading is gopsutil `cpu.Times(false)`'s one aggregate entry. Its total is the sum of `User`, `Nice`, `System`, `Idle`, `Iowait`, `Irq`, `Softirq` and `Steal`, and its idle time is `Idle` plus `Iowait`. `Guest` and `GuestNice` are left out: Linux already counts them inside `User` and `Nice`, and the replaced `/proc/stat` reader summed the same eight fields, while gopsutil's `TimesStat.Total` adds the guest fields again. The figure is `1 − Δidle / Δtotal`, clamped to [0, 1]. The first reading, and one whose total has not grown, is `unavailable`, reason `not_ready` (*record pass 21:* and one whose idle time went backwards, row C9). An error, and an empty slice with a nil error (gopsutil's Linux read failure), is that instrument's `collector_error` (row C2). On any other GOOS the figure is `unavailable`, reason `unsupported_os`, and gopsutil is not linked (row X8) | `TestHostCPUUtilization` (native: a value in [0, 1] after two readings on Linux, macOS and Windows), `TestHostCPUReading` (fake readings: `not_ready`, an error, `unsupported_os`, clamping), `TestHostCPUFields` (gopsutil entries: the eight-field sums, guest left out, an empty slice); plants: `Guest` added to the total; `Iowait` left out of idle; an empty slice taken as a zero reading; the first reading reported as a value |
| C9 | A host CPU reading whose idle time (`Idle` plus `Iowait`) is below the previous reading's while its total has grown (record pass 21, 2026-12-22; `Iowait` can go backwards on Linux; at `fd95c63` the sampler clamped this to a figure of 1, where the replaced `/proc/stat` reader gave 0) | decided (owner ruling, 2026-12-22, "Skip that sample (Recommended)") — the sample is `unavailable`, reason `not_ready`, and no figure is given; the reading becomes the baseline, so the next sample is the difference from it. Idle time equal to the previous reading's is not backwards: it is a figure (1 when total grew and idle did not). Row C8's other `not_ready` cases are unchanged | `TestHostCPUReading`, case "idle going backwards while total grows is skipped (row C9)" (red first, quoted: `FAIL idle going backwards while total grows is skipped (row C9), step 2: reason "", want "not_ready"`); the "clamped to [0, 1]" case's third step now holds idle equal, not backwards, and still reads 1; plants: the backwards check removed (the sample clamps again); idle equal to the previous reading skipped; (row C3) a read error of `errUnsupported` not mapped to `unsupported_os`, which `TestHostCPUReading`'s "unsupported OS" case catches |
| B1 | Manifest with an invalid reference, incompatible transform, or cardinality over bound | decided — rejected at `catalog.put` with the field | `TestManifestValidation` |
| B2 | Manifest querying another source | decided — rejected | `TestManifestScope` |
| B3 | Unsupported panel type | decided — bounded explanatory card; fields not reinterpreted | `TestUnsupportedPanel` |
| B4 | Derived series | decided — computed once by the engine per the expressions in A.8; identical for every panel | `TestDerivedSeriesOnce` |
| B5 | A panel's `groupBy` names a dimension whose descriptor declares no values (record pass 14, 2026-12-21) | decided (owner ruling, 2026-12-21, "Refuse undeclared dims (Recommended)"; the second CS1 review) — refused at `catalog.put` with 3005 and the path of that `groupBy` entry, so every accepted grouping is a product of declared value sets and row B1's result bound stays provable | `TestManifestValidation`'s undeclared-dimension case; plant: a dimension with no declared values accepted in `groupBy` |
| B6 | A panel reads `rate` or `increase` over a sum that is not monotonic; a derived series whose numerator or denominator is such a sum (record pass 14, 2026-12-21) | decided (owner ruling, 2026-12-21, "Refuse non-monotonic (Recommended)"; the second CS1 review) — refused at `catalog.put` with 3005 and the path of the `transform`, or of the derived series' `numerator` or `denominator`; `value` over such a sum stays allowed | `TestManifestValidation`'s non-monotonic cases; plants: `rate` over a non-monotonic sum accepted; a derived series over a non-monotonic sum accepted |
| X1 | Import of any `fleet/cssa/...` package | decided — no goroutines, globals, listeners, or environment reads. *Record pass 20, 2026-12-22 (owner ruling "Opt-in host CPU sub-package (Recommended)"):* this holds for every `fleet/cssa/...` package except `runtimemetrics/hostcpu`, and for no other package does an import link gopsutil (row X8). Importing `hostcpu` links `github.com/shirou/gopsutil/v4/cpu`, whose package `init` (v4.26.3 `cpu/cpu.go:62-67`) reads the host's CPU times twice at program start (`Times(false)`, the total, and `Times(true)`, per CPU: `cpu/cpu.go:62-67`, corrected by record pass 21), into a package variable that only `cpu.Percent` reads, which `hostcpu` does not call. On Linux that `init` reads the `HOST_PROC` environment variable and `/proc/stat`; on macOS it opens `/usr/lib/libSystem.B.dylib` through purego and calls `host_statistics`, `host_processor_info` and `vm_deallocate`; on Windows it calls `GetSystemTimes` and `NtQuerySystemInformation`. It starts no goroutine and no listener, and replaces no global of the host's. The other `init` functions `hostcpu` links (`cpu/cpu_linux.go:93` and `cpu/cpu_darwin.go:51`, a `sysconf` constant; purego `dlfcn.go:21`, which binds four function pointers) read nothing outside the process. *Record pass 21, 2026-12-22 (review of pass 20; the survey above was taken with `CGO_ENABLED=1` and missed this):* on macOS, `hostcpu` also links a stand-in cgo runtime. With `CGO_ENABLED=0`, which is how releases are built (`Makefile:54`), that is `github.com/ebitengine/purego/internal/fakecgo`: it sets `runtime.iscgo` through `go:linkname` and replaces the runtime's `_cgo_init`, `_cgo_thread_start` and `_cgo_setenv` hooks (and `_cgo_unsetenv`), so the process starts its threads through `pthread_create` and sets environment variables through libc `setenv`. It has no `init` function; its package variables hold the addresses of trampolines. With `CGO_ENABLED=1` the build links `runtime/cgo` instead. Verified by the coordinator, 2026-12-22: no cgo toolchain is required, because `CGO_ENABLED=0 go build ./cssa/runtimemetrics/hostcpu` succeeds for `darwin`, `linux` and `windows`; and the MagicTools root binary already links the same `purego/internal/fakecgo` today through `gopsutil/v4/cpu` and `gopsutil/v4/process` (`CGO_ENABLED=0 GOOS=darwin go list -deps ./cmd/mcp-server-magictools`), so its release binary gains nothing new. Another fleet server that imports `hostcpu` gains the stand-in runtime on macOS. The `init` survey re-taken with `CGO_ENABLED=0` (`go list -deps` of `hostcpu` for `linux`, `darwin` and `windows`) lists the same gopsutil and purego `init` functions as above; the two further `init` functions it shows (`jsonschema-go` `infer.go:385`, `schema.go:613`) belong to a dependency of `cssa` itself | `TestCSSANoImportSideEffects` (`fleet/cssa`'s own source, `hostcpu` included); *record pass 20:* `TestCSSAGopsutilOnlyInHostCPU` (row X8) |
| X2 | Shutdown ordering (review R7); an exporter's own diagnostic while it drains (full review F2) | decided — flushers run with admission open, then admission stops for callers, then the exporters drain, then sinks close; a flusher's log is kept; a log after sink close fails the test; the diagnostic bypasses the closed gate, is counted, and reaches the sinks (and, for the telemetry exporter's, the log channel) before they close. *Record pass 11, 2026-12-20 (CS1 review I3):* a sink still draining when the `Shutdown` context ends is abandoned: its queue is dropped and counted, its in-flight write's context cancelled, and its worker closes it once that write returns, so no write follows `Close`; `Shutdown` returns `ErrUnavailable` | `TestShutdownOrdering`; *record pass 11:* its stalled-sink case |
| X3 | Package boundaries and dependencies | decided — gate fails on a runtime import outside `cssamcp`, an `hfsc` import outside `hfsccssa`, a host `internal` import, or an unnamed dependency. *Record pass 2:* scoped to `fleet/cssa/...`; the host `internal` import and a direct go-sdk import already fail CI for the whole module through 0048's `no-host-import` and `no-direct-go-sdk`, which X3 does not duplicate (rows Y1, Y3). *Record pass 9 (owner ruling Q31):* `github.com/google/jsonschema-go` is a named dependency, allowed in `fleet/cssa/internal/schema` and its tests only; the gate fails on it anywhere else in `fleet/cssa/...`, test files included, so S8's generator stays standard-library (PR7). *Record pass 20, 2026-12-22 (owner rulings "Use gopsutil in fleet (Recommended)" and "Opt-in host CPU sub-package (Recommended)"):* `github.com/shirou/gopsutil/v4` is a named dependency, allowed in `fleet/cssa/runtimemetrics/hostcpu` and its tests only; the gate fails on it anywhere else in `fleet/cssa/...`, test files included. *Note, 2026-12-30 (0063 row O21, owner ruling, verbatim: "we will build a shared package based on the go-tui-lib work"; "In the fleet module (Recommended)"):* the shared terminal-UI package under `fleet/cssa` (section 11's note) is the one place go-tui-lib may be imported; the gate is amended for that package by the MADR naming go-tui-lib as a fleet dependency, which is owed. Until it is accepted, the gate stands unchanged and refuses go-tui-lib everywhere. *Note, 2026-12-30 (0064 row OC40, owner ruling, verbatim: "Public fleet/otlp package (Recommended)"):* ~~`fleet/cssa/export` and `fleet/cssa/collect` may import `fleet/otlp` (section 2's note); the gate still refuses it in every other `fleet/cssa` package, and is amended when 0064's codec is built, with 0064 OC34's plant (an import of `fleet/otlp` in a scratch `fleet/cssa/query` file)~~ *Note, 2026-12-31 (0064 record pass 5, owner ruling, verbatim: "Option a"; it supersedes the struck note):* the module is go-schemagen's nested `otlp`, not `fleet/otlp`. `fleet/cssa/export` and `fleet/cssa/collect` may import it once the dependency MADR naming it, owed in this repository, is accepted; that MADR amends this gate for those two packages. Until then the gate refuses it everywhere, and after, in every other `fleet/cssa` package, with 0064 OC34's plant (an import of it in a scratch `fleet/cssa/query` file) | `TestCSSAImportBoundaries`; *record pass 9:* its jsonschema-go cases; plants: a scratch `fleet/cssa/wire` test file importing it FAILs naming the package; a scratch `fleet/cssa/internal/schema` file importing it passes; *record pass 20:* plants: a scratch `fleet/cssa/runtimemetrics` file importing `gopsutil/v4/cpu` FAILs naming the package; control: a scratch `hostcpu` test file importing it passes |
| X4 | Second `Run`; `Run` after `Shutdown`; `Emit` before `Run`; concurrent `Close` (review R7) | decided — `ErrRunning`; `ErrClosed`; queued; `Close` idempotent | `TestEngineLifecycle` (race) |
| X5 | A package that `cssa` imports, directly or not, imports `cssa` (review R1). *Record pass 24, 2026-12-22:* the exporter, which needs `cssa/wire`, which imports `cssa` | decided — gate fails; `cssa` imports only `redact` and its internal stores, which hold no `cssa` type. *Record pass 24, 2026-12-22 (owner ruling, verbatim: "Public cssa/export package (Recommended)"):* the exporter is the public `fleet/cssa/export`, which imports `cssa` and `wire`; `cssa` does not import it, and it reaches the engine only through the `core.Key`-gated `(*Engine).AttachExporter` (section 2, A.7). The gate is unchanged | `TestCSSANoImportCycle` (unchanged; `export` is outside `cssa`'s imports, so the case's view of them does not grow) |
| X6 | A `ManifestValidator` that calls the engine (`Descriptor`, `Emit`, `Catalog` or `Register`) from `Validate`, during `Register` (record pass 14, 2026-12-21; CS1 review, `catalog.go:273`) | decided (owner ruling, 2026-12-21, "Blockers, seq, real bugs (Recommended)") — `Register` calls the validator with no engine lock held, so such a call returns; the manifests are validated against a copy of the catalog taken before the call; under the lock again, the descriptors and schemas are re-checked against what is registered by then, and the whole catalog is stored or refused at once, as before (0038 H5). The catalog only grows, so a manifest valid against the copy is valid against what is stored | `TestValidatorMayCallEngine` (each call from inside `Validate`, under a 10 s deadline that fails the test rather than hanging it); plant: the validator called with the catalog lock held |
| X7 | A `logs` handler made (`NewHandler`, `NewLogger`) during or after `Shutdown`; a collector added after it (record pass 14, 2026-12-21; the second CS1 review, `logs/volume.go:34-55`, `engine.go:255-259`) | decided (owner ruling, 2026-12-21, "Second reviewer now, in parallel (Recommended)", which folds in-row findings into this pass) — the log volume counters live with the engine they count, never in a package-level map, so a shut-down engine is not kept reachable by a handler made later; `AddCollector` after `Shutdown` has begun adds nothing and returns nil | `TestHandlerAfterShutdownDoesNotPin` (a `weak` pointer to the engine is cleared after garbage collection); plant: the counters kept in a package-level map keyed by engine |
| X8 | Which `fleet/cssa/...` packages link gopsutil, for each GOOS (record pass 20, 2026-12-22) | decided (owner ruling, 2026-12-22, "Opt-in host CPU sub-package (Recommended)") — for `linux`, `darwin` and `windows`, the dependency graph (`go list -deps`, `GOWORK=off`) of every `fleet/cssa/...` package except `runtimemetrics/hostcpu` holds no `github.com/shirou/gopsutil/...` package, so a host that imports `runtimemetrics`, or any other CSSA package, and not `hostcpu`, links no gopsutil code and runs no gopsutil `init`. `hostcpu`'s graph holds `gopsutil/v4/cpu` on those three, the control that shows the check sees it. On another GOOS (`freebsd` is checked) `hostcpu`'s graph holds no gopsutil package | `TestCSSAGopsutilOnlyInHostCPU`; plants: `runtimemetrics` importing `gopsutil/v4/cpu`; `hostcpu`'s other-GOOS file importing `gopsutil/v4/cpu` |
| X9 | `Shutdown` while a lane's sender is blocked on its session: a `cssa.catalog.put` unanswered at connect, before the session is installed; one unanswered at an export tick of an installed session (record pass 27; the same review's drain probe) | decided (the same ruling) — once its batches are acknowledged or its context ends, a lane's drain ends any dial or handshake in progress, closes the lane's session and any session being opened, and only then waits for its sender, so `Shutdown` returns by its context, with X2's order kept and the unsent records reported. As built at pass 5, `drain` (`lane.go:903-907` in pass 5's tree) closed `stop` and waited for the sender before it closed the session, so a blocked call held `Shutdown` past its context (the probe: still blocked 5 s after a 300 ms context) | `TestShutdownReturnsByItsContext` (`fleet/cssa/export`): in each case `Shutdown` with a context the test has ended returns (the 20 s hang guard decides nothing), its error is `ErrUnavailable`, and `Health.Upstream` reads `unavailable`. Plants: the drain waits for the sender before it closes the session (pass 5's order); the session being opened is not closed by the drain |
| T1 | Trace context round trip through the gateway (review R5) | decided (owner ruling, 2026-12-12) Q8 — unprefixed `traceparent` and `tracestate` in params `_meta`; sub-server records carry the gateway's trace and flags; a valid inbound upstream `traceparent` is continued; P0 confirms the go-mcp-lib seam (shared with 0044 A1) | `TestTraceparentPropagation`, `TestInboundTraceContinued` |
| T2 | Tool-call outcome; a host with an observer already installed (review R24) | decided — server span and metrics from `cssamcp` in the observation slot, `protocol_error` included; an installed observer is never replaced | `TestToolCallSignals`, `TestObservationSlotNotReplaced` |
| T3 | LLM call through the shared pool from a sub-server | decided — one token charge, by the physical caller; the sub-server records a client span | `TestLLMNoDoubleCharge` |
| T4 | HFSC observer events | decided — mapped by `hfsccssa` to `artifact.transfer.*`; no digest, URI, name or bytes. *Record pass 3 (0044 U3):* MagicTools wires `hfsccssa` onto its `hfsc.Store`'s `Observer` in step 2 (CS4), and these metrics replace the dashboard HFSC cards that the S4 change removed | `TestHFSCObserverMapping` |
| T5 | Breaker input before and after a server's cutover; a child sends `token_spend` | decided (owner ruling, 2026-12-12, re-ruled) Q6 L1 — the breaker reads the LLM pool's total, persisted quota included; `token_spend` is ignored after cutover and never feeds the breaker | `TestBreakerReadsPoolLedger` |
| T6 | More than 32 `model` values; `attempt` above 5 (review R42) | decided — `other` and `6+`, counted | `TestLLMDimensionCaps` |
| T7 | Result carrying a version 2 outcome; no signal; unknown `v`; over 1 KiB; malformed; a `_meta` value with no `v`, go-mcp-lib's version 1 (Q6 O1; full review F21) | decided (owner ruling, 2026-12-12, re-ruled; owner ruling, 2026-12-13, Q27, for version 1) — decoded from `_meta` only; absent means `ok` unless `isError`; the others are ignored and counted; result content is never parsed or rewritten for a server on version 2; version 1 is ignored and counted, and the outcome is `ok` unless `isError` | `TestOutcomeSignalFromMetaOnly`, `TestResultContentNeverRewritten` |
| T8 | LLM pool call naming another server; using a revoked or unknown credential (Q6 A1) | decided (owner ruling, 2026-12-12, re-ruled) — spend and threshold attributed to the credential's managed server; the name is a claim; a revoked or unknown credential is refused | `TestPoolAttributesByCredential` |
| T9 | A server that has not adopted version 2 sends the text signal; a server on version 2 returns signal-shaped text (Q6; owner ruling Q27) | decided — the text is parsed for every server that has not adopted version 2, exactly as for servers not yet moved; a version 2 server's content is passed through untouched | `TestTextSignalOnlyBeforeVersion2` |
| T10 | A pool request with the auth file's former process-wide token; the auth file's members (full review F20) | decided (owner ruling, 2026-12-13, Q25) — refused, as an unknown credential: the pool accepts only per-spawn credentials; `llm_port` for diagnostics, and no `llm_token` | `TestAuthFileCarriesNoLLMToken` |
| O1 | A server mid-cutover | decided — exactly one ingestion path; others show "not adopted" | `TestSingleIngestionPath` |
| O2 | Dead dispatcher and `cssa_sync` (review R25) | decided — deleted by 0025 PLAN Phase 6; never revived; dashboards no longer show "CSSA Sync Operations". *Record pass 2:* who runs Phase 6, and when, is row J1 ~~(open)~~; either way the deletion is checked before step 2's CSSA work (J2), in every renderer that exists then (I2). *Record pass 3:* J1 ruled; 0025's PLAN runs Phase 6 | 0025's `TestCSSAWorkerAndCssaSyncDeleted`; *verified by* 0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md, Phase 6 (record pass 3) |
| O3 | Last cutover (review R17) | decided — UDP server, mmap ring (after 0044 P6 moves the bulk-text detour), ring handler and `HFSC_LLM_TRACE` receiver deleted; a search gate finds none. *Record pass 2:* the receiver, its ring and the `hfsc_trace` writer go earlier, with S4 (row Y9), and the gate's search list gains them; the last cutover is not reached by this record's PLAN while step 4 is held (section 14, "Cutover"; follow-up P2-1). *Record pass 3 (owner ruling M4, row Y10):* the condition becomes step 3 (CS5) for the legacy internal to MagicTools: the UDP server, the ring slog handler and the mmap ring (after 0044's P6, which the S4 change has landed) are deleted there, and the gate runs there over that list and Y9's; the legacy that faces sub-servers is not in this gate's list and waits for their adoptions (Y10) | `TestNoLegacyTelemetryPaths`, run at CS5 over Y10's internal list and Y9's (record pass 3) |
| O4 | MagicTools self-adoption (review R17, R26) | decided — every snapshot and `self_check` field maps to a descriptor or a recorded retirement; no field outside CSSA is named "cssa" | `TestMagicToolsMeasurementInventory` |
| O5 | `fleet/diagnostics.RegisterTool` during cutover (review R46) | decided — deprecated, still works on its `*Buffer`; deleted at the last cutover. *Record pass 2:* the function is this repository's `fleet/diagnostics/tool.go:87`, with no caller here; the deprecation ships in this record's tag (Y6). *Record pass 3 (row Y10):* the deletion faces sub-servers, so it waits for their adoptions and is outside this PLAN while duckduckgo is held; the deprecation is this PLAN's | `TestDiagnosticsRegisterToolDeprecated` |
| O6 | A MagicTools `proxy` process (review R17) | decided — local engine, no exporter, no credential in v1 | `TestProxyProcessLocalOnly` |
| O7 | A sibling still emits `HFSC_LLM_TRACE` when MagicTools reaches S4 (review R16) | decided — the PLAN orders that sibling's cutover before S4; a gate fails if a receiver is still needed after S4. *Record pass 2:* no sibling's cutover is in this PLAN (Q29, Y8), so phase CS0 searches the sibling sources for the prefix (read-only); a producer found goes to the owner before S4 (row Y9) | `TestNoLLMTraceDependencyAfterS4` |
| O8 | MagicTools' own host CPU figure, now that `runtimemetrics` no longer registers it (record pass 20, 2026-12-22) | decided (owner ruling, 2026-12-22, "Opt-in host CPU sub-package (Recommended)", whose brief says MagicTools' own host registers `hostcpu`) — section 14 step 2 calls both `runtimemetrics.Register` and `hostcpu.Register` on MagicTools' engine, so its runtime panels keep `host.cpu.utilization`. At `65e97c7` the root module does not import `fleet` (row Y5), so no MagicTools code registers either before step 2, and nothing is wired by this pass | at step 2: `TestMagicToolsMeasurementInventory` (row O4) names `host.cpu.utilization` among the descriptors MagicTools' engine samples; plant at step 2: the `hostcpu.Register` call removed |
| Q1 | Producer credential delivery (A2), with the credential format | decided (owner ruling, 2026-12-12) — environment variable, unset after read | A2 |
| Q2 | Long-term history (row R9) | decided (owner ruling, 2026-12-12) — a later history-adapter record | R9 |
| Q4 | Adoption order after DuckDuckGo | decided (owner ruling, 2026-12-12) — Recall, then Socratic Thinker, then MagicDev. **Amended 2026-12-13 (Q29):** the three are no longer adopters of this work; each adopts in its own record on its own timeline, so this order orders nothing in this record | none: an ordering ruling, carried by the PLAN's phase order (see the preamble); after Q29, no phase |
| Q5 | Schema compatibility across releases (W3; review R15) | decided (owner ruling, 2026-12-12) — current and previous release hashes accepted | W3 |
| Q6 | Breaker ledger, LLM attribution, and the tool-outcome signal (T5, T7–T9; review R3, R24) | decided (owner ruling, 2026-12-12, re-ruled) — pool ledger (L1); per-spawn LLM credential (A1; A3 was chosen first on an incorrect option text and re-asked); typed `_meta` version 2 (O1) | T5, T7, T8, T9 |
| Q7 | Peer PID as an authorization input (A5; review R4) | decided (owner ruling, 2026-12-12) — diagnostic only, as 0044 section 7 | A5 |
| Q8 | Trace-context key in `_meta` (T1; review R5) | decided (owner ruling, 2026-12-12) — unprefixed, per MCP SEP-414 | T1 |
| Q9 | OpenTelemetry alignment: names, count units, 120 and 300 s duration buckets, severity offset mapping (review R6, R23) | decided (owner ruling, 2026-12-12) — 0038 names and units kept; duration buckets to 300 s; offset severity mapping | S6, L11 |
| Q10 | Sub-server log forwarding: channel, flow, signaling, readers (L7, L13–L15, L19, L20, W6–W13, W16) | decided (owner ruling, 2026-12-12, re-ruled) — second connection with profile `logs` (C1); pipelined appends (F1); full dial (G3, carried in 0047 as row U1); fleet view kept (V1) | W6–W13, W16, L7, L13–L15, L19, L20 |
| Q11 | The first draft's amendments to 0038: length-prefixed frames, I-JSON integers, lowerCamelCase, and RFC 8785 canonical form | decided (owner ruling, 2026-12-12) — all four accepted | W1, S3, S8 |
| Q12 | 0038's optional authenticated loopback binding (A8) | decided (owner ruling, 2026-12-12) — dropped | A8 |
| Q14 | Pre-auth admission (crypto review K10; re-check Q-F) | decided (owner ruling, 2026-12-12) — 16 slots and a queue of 64, the oldest queued connection evicted when full | A19 |
| Q17 | The per-spawn LLM credential's variable (re-check Q-C) | decided (owner ruling, 2026-12-12) — the existing `MCP_LLM_TOKEN`, minted per spawn | L15, T8 |
| Q19 | The re-check's eleven follow-ups (re-check) | decided (owner ruling, 2026-12-12) — all folded now | A19, A20, W12, L15; the former L16 and L17 are 0047's V rows |
| Q21 | The second re-check's follow-ups kept in this record (More Information, "Follow-ups") | decided (owner ruling, 2026-12-12, "Fold gap fills now") — each gap fill is a decided row; a follow-up that would depart, or that has two reasonable answers the record cannot pick between, is an open row | A21, A22, W14, D14, L19; W15 was open and is ruled by Q22 |
| Q22 | Trailing log loss (row W15; second re-check follow-up 4) | decided (owner ruling, 2026-12-12) — a gaps-only `cssa.logs.append`, with no records and only `gaps`, sent on the 200 ms flush timer when the log exporter has shed records and has nothing else to send; `LogsAppendParams.records` is 0–256, empty only when `gaps` is present | W15 |
| Q23 | How a server is configured to forward logs (full review F18, OQ1) | decided (owner ruling, 2026-12-13) — implied by orchestration: every server with `ORCHESTRATOR_ENABLED: "1"` forwards logs once it is cut over; the gateway passes `MCP_CSSA_ENDPOINT`, `MCP_CSSA_CREDENTIAL` and `MCP_CSSA_LOG_LEVEL`, and the child opens the `logs` profile whenever `MCP_CSSA_LOG_LEVEL` is present; `logsAllowed` is set for every orchestrated server, because cut over is observed, never known at spawn (owner ruling Q28); no per-server opt-out short of disabling orchestration | L15, A17 |
| Q24 | Primary and secondary MagicTools instances (full review F9, OQ2) | decided (owner ruling, 2026-12-13) — as 0044 section 14: only the primary, as 0044 section 14 defines it, runs the collector and writes `current.json`; a secondary, a stdio-mode instance included, runs a local engine only, is never promoted, and its children get no CSSA variables. *Amendment, 2026-12-30 (0063 row O24, owner ruling, verbatim: "Own collector per server (Recommended)"):* the primary-only rule governs MagicTools' instances. A standalone server also runs fleet's collector for itself, under its own CSSA root, with one socket or pipe and one discovery file of its own (section 7, "Primary and secondary"); its dashboard reads over a reader session as MagicTools' `dash` does. In orchestrator mode a sub-server exports to MagicTools' collector, as before (0063 DB13). Each server's wiring is its own record (Q29); the fleet side's test is 0063's `TestStandaloneDashboardReadsOwnCollector` (redesign PLAN, RD5). *Amendment, 2026-12-30 (0063 row O25, owner ruling, verbatim: "First instance owns it (Recommended)"):* under each server's root, only the first instance runs that collector; later instances run a local engine only and are never promoted (section 7) | A23, A22, L15 |
| Q25 | The auth file's shared LLM token (full review F20, OQ3) | decided (owner ruling, 2026-12-13) — retired: the pool accepts only per-spawn credentials; the auth file keeps the port for diagnostics only; children spawned with the backplane off get no token, as today | T10, L15 |
| Q26 | Pressure versus the log-level dial (full review F22, OQ4) | decided (owner ruling, 2026-12-13) — pressure wins while it lasts: the floor in force is the quieter of the dial's floor and the pressure floor; the dial stays recorded; `cssa.policy.changed` reports the floor in force; recovery returns to whatever dial or configured floor is then in force; the producer's `cssa.logs.setLevel` result gains `admissionFloor` beside `minSeverity`, a DTO 0047 defines | P2 |
| Q27 | The tool-outcome signal from servers that have not adopted version 2 (full review F21, OQ5) | decided (owner ruling, 2026-12-13: "the /fleet extensions need to be migrated to mcp-server-magictools before having work done in it") — the version 2 change to `fleet/orchestrator` is built in this repository after 0043's move, never in go-mcp-lib; until a server adopts version 2 the gateway parses its text form, exactly as for servers not yet moved; a server that sends only version 1 `_meta` and no text loses its soft-failure signal until it adopts version 2, the cost of the option the owner chose for OQ5, "Keep the text parse", which read: "Treat them like unmoved servers and keep parsing the text form for them. Reuses existing code, if they still emit text; otherwise their signal is lost." | T7, T9 |
| Q28 | How the gateway knows that a server is cut over (delta check of 2026-12-13, follow-up 1) | decided (owner ruling, 2026-12-13) — observed, both sets sent: every orchestrated server is spawned with both the CSSA variables (`MCP_CSSA_ENDPOINT`, `MCP_CSSA_CREDENTIAL`, `MCP_CSSA_LOG_LEVEL`) and the legacy log variables until the last cutover; a server that speaks CSSA uses CSSA and ignores the legacy ones; "cut over" means that the server's current instance has opened a CSSA session, observed and never configured; the legacy variables are deleted at the last cutover. *Record pass 3 (owner ruling M4, row Y10):* that deletion faces sub-servers, so it waits for their adoptions and is outside this PLAN while duckduckgo is held | L15, L20, A17 |
| Q29 | The following adopters, Recall, Socratic Thinker and MagicDev (row Q4, step 5 of section 14, frontmatter `informed`), against the standing scope: the coordinator's fleet rulings name mcp-server-magictools and mcp-server-duckduckgo as go-mcp-lib's only first adopters, and treat a record naming another adopter as a question for the owner; every `cssamcp` adopter is a go-mcp-lib adopter (section 14) | **decided** (owner ruling, 2026-12-13, record pass 2 of 0048), verbatim: "consider this greenfield, the other mcp servers (recall, duckduckgo, socratic-thinker, magicdev, etc) are all going to be refactored anyway to adopt go-mcp-lib and the magictools/fleet extensions, with all of the orchestrator mode changes that involves. backwards compatibility effort and development are not required. we will address the mcp sub servers, starting with duckduckgo, in their own records on their own timelines." Recall, Socratic Thinker and MagicDev leave this record's adopter list as adopters of this work: step 5 of section 14 is struck, Q4's order no longer orders anything here, and the frontmatter no longer names them. Each server adopts go-mcp-lib and fleet in its own record on its own timeline, DuckDuckGo first. No backward-compatibility work is planned for them. The PLAN's phase list ends at step 4. *(Pass 1, open:)* ~~(a) *Recommended:* keep Q4's order as the ruling for when those servers are in scope, and mark step 5 as outside this record's build until the owner names each server in scope. Cost: their legacy collectors and UDP snapshots stay until then, so the gateway keeps the legacy paths longer (Cutover). (b) Confirm all three in scope now. Cost: three repositories join the focus list and go-mcp-lib's adoption, beyond the pause's lifting for the fleet move only; the standing ruling needs amending first. (c) Remove the three from this record. Cost: Q4's ruling and step 5's equivalence plan are lost and must be re-decided later~~ | ~~none until ruled; under (a) or (c) the PLAN's phase list ends at step 4~~ the PLAN's phase list ends at step 4 and names no Recall, Socratic Thinker or MagicDev phase; `make check-records`. *Record pass 2:* while the duckduckgo hold stands it ends at step 3 (row Y8) |
| Q30 | The form of a catalog's event and state schemas (record pass 9; 0047's design study D1; 0047 row V52) | decided (owner ruling, 2026-12-19, "The standard 2020-12 subset (Recommended)") — JSON Schema 2020-12 documents in the restricted catalog dialect of section 3, with faceted discriminated unions; the fleet-only `Field` DTO and `FieldType` are retired (A.7) | S13, S23 |
| Q31 | The validator for catalog schemas (record pass 9; 0047's design study D4) | decided (owner ruling, 2026-12-19, "Add jsonschema-go to fleet"; not the study's recommendation) — `github.com/google/jsonschema-go`, `v0.4.3` today, a direct requirement of `fleet/go.mod`, imported by `fleet/cssa/internal/schema` only; it replaces the study's standard-library validator and its santhosh-tekuri oracle; section 2's "no runtime JSON Schema validator" (review R9) no longer holds | X3, S13, S22, S23 |
| Q32 | Changing a catalog document after CSSA's tag (record pass 9; 0047's design study D6) | decided (owner ruling, 2026-12-19, "Additive only; else a new event name (Recommended)") — additive changes only under a name; anything else is a new name | S24 |
| Y1 | Where CSSA's code lives after the move (record pass 2) | decided — `fleet/cssa/...` in the nested module `github.com/maccavelli/mcp-server-magictools/fleet` (0048 M1), beside the four moved packages and 0044's `fleet/hfsc/...`; the shared `fleet/internal/{ipc,frame,handshake}` are 0044's (its row F1), built in its phase PS; only section 14's steps 2 and 3 sit in the root module; no fleet package imports a root-module package | `fleet_boundary_check.py` cases `module-path` and `no-host-import`; X3's `TestCSSAImportBoundaries`; plants: a scratch `fleet/cssa` file importing `github.com/maccavelli/mcp-server-magictools/internal/config` gives `FAIL no-host-import`; 0048's `module-path` plant, go-mcp-lib's module path in a scratch `fleet/go.mod`, gives `FAIL module-path` |
| Y2 | New direct requirements of `fleet/go.mod` for CSSA (record pass 2) | decided — none beyond 0044 row F2's set: `x/sys` and `go-winio` become direct in PS (through `internal/ipc`; `runtimemetrics` may import `x/sys` under the same requirement), at the root module's version and never above it (`v0.50.0` and `v0.6.2` at `f7aa23c`), so the fleet's `x/sys v0.41.0` `// indirect` is raised, not kept; go-mcp-lib once, at a released tag, with no `replace` (0048 `requires-core-tag`, `no-replace`); any other dependency needs an amendment (section 2). *Record pass 9 (owner ruling Q31):* `github.com/google/jsonschema-go`, in F2's set, becomes direct in CS1 unless 0044's P2 has made it direct first, at the version the graph selects (`v0.4.3` today, the root's and go-mcp-lib's) and never above the root's. *Record pass 20, 2026-12-22 (owner ruling "Use gopsutil in fleet (Recommended)"):* `github.com/shirou/gopsutil/v4` `v4.26.3`, the root module's version (root `go.mod:24`), becomes a direct requirement of `fleet/go.mod`, imported by `cssa/runtimemetrics/hostcpu` only (X3). `go mod tidy` with `GOWORK=off` adds these indirect requirements, each at the root module's version: `github.com/ebitengine/purego v0.10.0`, `github.com/go-ole/go-ole v1.2.6`, `github.com/lufia/plan9stats v0.0.0-20211012122336-39d0f177ccd0`, `github.com/power-devops/perfstat v0.0.0-20240221224432-82ca36839d55`, `github.com/tklauser/go-sysconf v0.3.16`, `github.com/tklauser/numcpus v0.11.0` and `github.com/yusufpapurcu/wmi v1.2.4`. `go.sum` also gains the hashes of gopsutil's test requirements (`go-spew`, `go-difflib`, `testify`, `yaml.v3`) and `go.mod` hashes of older versions in the graph (`go-cmp`, two `x/sys` pseudo-versions, `xerrors`). `x/sys` stays `v0.50.0`. The root module's graph is unchanged: it does not require `fleet` (Y5) | X3's `TestCSSAImportBoundaries` (an unnamed dependency fails) and 0044's `TestRequirementsNotAboveRoot`; 0048's fleet tidy CI step; plants: a scratch `fleet/cssa` package importing an unnamed module fails X3; a scratch `fleet/go.mod` requiring `x/sys v0.51.0` against the root's `v0.50.0` fails `TestRequirementsNotAboveRoot`; *record pass 20:* `TestRequirementsNotAboveRoot` over the new requirements; the root module's `go.mod`, `go.sum` and `go list -m all` identical before and after; plant: a scratch root `go.mod` lowered to gopsutil `v4.26.2` against fleet's `v4.26.3` fails `TestRequirementsNotAboveRoot` |
| Y3 | A native or host-specific CSSA test needs a build constraint (record pass 2) | decided — no new build tag under `fleet/` (0044 row F3): the platform comes from the file suffix or a GOOS `//go:build` line, a missing host precondition is a `t.Skip` naming it, and phase CS6's record shows each native test ran, not skipped, on its host | `fleet_boundary_check.py` `no-direct-go-sdk` (its build-tag rule); plant: a scratch `//go:build cssanative` test under `fleet/cssa` gives `FAIL no-direct-go-sdk` naming the tag |
| Y4 | CI, race and native coverage of the CSSA packages, and Confirmation's cross-repository catalog job (record pass 2) | decided — no new job, step or setup-go step (0048 G9, G18, G20): the fleet legs run `./...` in `fleet/`, so vet, the cgo-free test, three-GOOS lint, `make race` (`Makefile:69`, which covers Confirmation's `cssa`, `collect`, `query`, `export` and `ring`), the `go` job on `ubuntu-24.04`, `go-native` on darwin/arm64 and windows/amd64, and the release `govulncheck` reach every new package. The phase that cuts Y6's tag adds the public CSSA packages (`cssa`, `cssa/wire`, `cssa/logs`, `cssa/redact`, `cssa/metric`, `cssa/query`, `cssa/collect`, `cssa/dashboard`, `cssa/runtimemetrics`, `cssa/hfsccssa`, `cssa/cssamcp`, `cssa/cssatest`) to `fleet_consumer_smoke.py`'s `PACKAGES`. This PLAN builds no cross-repository job: MagicTools' catalog is validated in this tree (S8 and `catalog.put`), and each other adopter's validation belongs to its own adoption record (Q29, Y8). *Record pass 20, 2026-12-22 (row C7):* the `PACKAGES` list the tag phase extends also names `cssa/runtimemetrics/hostcpu`. *K7, 2026-12-25 (owner ruling):* the list is generated from the tree, not kept by hand, and holds 14 packages at the tag, `cssa/export` among them (row K7) | `ci_contract_check.py` exit 0 with its fleet cases unchanged; `fleet_consumer_smoke.py` case `consumer-build`; plants: one CSSA package dropped from the consumer's imports fails `consumer-build` (0048 G7's plant, extended); `working-directory: fleet` removed from a fleet step fails its contract case (0048 G11) |
| Y5 | How MagicTools' root module consumes `fleet/cssa` (record pass 2; 0044 rows L8, P12) | decided, by reference — by the mechanism 0044's row F5 rules (~~open there: a published tag, a root-only `replace => ./fleet`, or a pseudo-version~~ *record pass 3:* ruled there 2026-12-15, "Root replace + tag gate (Recommended)": the root carries `replace github.com/maccavelli/mcp-server-magictools/fleet => ./fleet`, its `require` names a published fleet tag, and a release check holds that tag's `fleet/` tree equal to the release commit's), never a second one; added once, by the S4 record, in the change that lands S4, whichever engine's MagicTools step comes first (*record pass 3:* HFSC's, inside the S4 change, K1); steps 2 and 3 import fleet only after it; `collect` stays public for it | 0048's `root-not-requiring-fleet` case (B3), as the S4 record amends it to assert F5's mechanism (0044 L8); plants: 0044 L8's, a root `go.mod` without the requirement, and one using a mechanism F5 did not choose, each FAIL; before S4, a scratch root `go.mod` requiring the fleet module gives `FAIL root-not-requiring-fleet`. *Verified by the S4 record* (not yet written; record pass 3) |
| Y6 | Who cuts the `fleet/v*` tag that first contains CSSA, and its CHANGELOG entry (record pass 2; 0048 AF7; 0044 F6) | decided — this record's PLAN cuts its own minor tag, never one shared with 0044's, ~~so neither PLAN's tag waits on the other's phases~~ (*record pass 3, the claim struck as false:* this tag does wait on 0044's phases, because CS2 waits for 0044's PS and CS3 waits for 0044's P1, which `hfsccssa` imports; it never waits for 0044's P5, its tag, or go-mcp-lib's `v0.2.0`, Y7): when phase CS3 has landed and that commit's `main` CI run is green, an annotated tag on that commit, pushed only on the owner's explicit ask (0048 P1, P8, G19), never moved (0048 P7). It is `fleet/v0.4.0` if 0044's `fleet/v0.3.0` exists then, else `fleet/v0.3.0`, and 0044's becomes the next minor version, as its F6 allows. *K6, 2026-12-25 (owner ruling):* with `fleet/v0.3.0` cut, 0044 tags `fleet/v0.4.0` for G81 to G84 first and this record's tag is `fleet/v0.5.0`. `fleet/CHANGELOG.md` gains the entry in CS3's last commit, naming the CSSA packages; the `fleet/orchestrator` version 2 change (`SetOutcome`, and `Middleware` now writing version 2 instead of version 1, a behaviour change for any reader of version 1); the `RegisterTool` deprecation (O5); 0047's fleet-side DTOs and producer handling; each requirement Y2 made direct; and, when it is the first tag after `fleet/v0.2.0`, AF7's mention of AF5 and AF6, without repeating the phrase `changelog-source` counts. *Record pass 3 (K2):* the entry also lists every `fleet/hfsc/...` package present at the tagged commit as "unstable, unreleased". *Record pass 8 (2026-12-18; 0047's missing-case review, defect 8; pending re-approval):* "0047's fleet-side DTOs and producer handling" reads "0047's fleet-side DTOs, producer handling and public `collect` API (the `cssa.control.setLevel` dispatch to a host function, the per-session `cssa.logs.setLevel` request, the hook at log-session open, the per-server cut-over state and the control-session client; 0047 rows LP1–LP5)", and the entry names the restricted profile's `pattern` (row S13). *Record pass 9 (2026-12-19; pending re-approval):* "the restricted profile's `pattern`" reads "the catalog schema dialect (JSON Schema 2020-12 subset with faceted unions, rows S13, S23, S24) and its validator, `github.com/google/jsonschema-go`, now a direct requirement" | 0048 section 7's P2 evidence for the tag (two `ls-remote` lines; the proxy's `go list -m`; `fleet_consumer_smoke.py --version <tag>`, `consumer-tagged` ok); a Python read that `fleet/CHANGELOG.md` has that tag's heading naming the orchestrator change (*record pass 8:* and 0047's `collect` API; plant: a scratch entry without it fails the read); K2's check with `--version <tag>` (record pass 3: every test here takes the tag as a parameter, `fleet/v0.3.0` or `fleet/v0.4.0`); `changelog-source` ok; plants: `--version fleet/v0.9.9` fails in resolution (0048's); a scratch CHANGELOG with no heading for the tag fails the read; a scratch entry repeating the phrase gives `FAIL changelog-source` *Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* CSSA's tag is `fleet/v0.4.0`, shared with 0044's G81 to G84; no separate HFSC tag is cut and no `fleet/v0.5.0` is named for this record. |
| Y7 | The go-mcp-lib core version `cssamcp` needs (record pass 2; 0044 F7) | decided — `v0.1.0` suffices: `Server.Observation` and its "already installed" error exist there (`mcp/middleware.go:144,154`), as do `UseMiddleware` and result `_meta`; `cssamcp` builds on whatever core tag `fleet/go.mod` requires (0044 F7 decides any bump) and asks for none. T2's claim that the observation slot sees gate, authentication and admission rejections is checked in phase CS0 at that version, and T2 reopens if it fails. *Record pass 3 (0044 F7 ruled, "go-mcp-lib v0.2.0 first"):* `cssamcp` gains nothing from `v0.2.0`, whose additions are `ImageResult` and `ResourceLinkResult`, so this row's outcome is unchanged: CS3 does not wait for go-mcp-lib's `v0.2.0` record, `cssamcp` builds on `v0.1.0` while `fleet/go.mod` requires it, and on `v0.2.0` once 0044's P5 moves it, and its tests run again at that move (0044 F4). Its plant is re-pinned so that it still fails after `v0.2.0` exists | `TestToolCallSignals` and `TestObservationSlotNotReplaced` (T2), run against the core version `fleet/go.mod` requires; *record pass 3:* CS3's pinned build, `cssamcp` built in a scratch copy whose `fleet/go.mod` is set to go-mcp-lib `v0.1.0` (`GOWORK=off`), exits 0; plants: a `cssamcp.Install` that replaces an installed observer fails `TestObservationSlotNotReplaced`; ~~a scratch `cssamcp` file calling a core symbol absent at `v0.1.0` (`mcp.ResourceLinkResult`) fails the fleet build at `v0.1.0`~~ *record pass 3, the plant re-pinned (the old one stops failing once `fleet/go.mod` is at `v0.2.0`):* a scratch `cssamcp` file calling `mcp.ResourceLinkResult` fails the pinned `v0.1.0` build, whatever version `fleet/go.mod` requires |
| Y8 | Step 4, the DuckDuckGo pilot, under the owner's hold of 2026-12-15 (record pass 2) | out of scope — held by the owner ("hold the duckduckgo work, we need to focus on the CSSA and HFSC refactoring now that /fleet is migrated to magictools"), as 0044's row F8. Step 4 stays specified in section 14; duckduckgo's import-path move off go-mcp-lib's `fleet` (7 Go files), its `go` line and its adoption are its own records once the hold lifts, and an amendment here restores step 4 to the PLAN then. Meanwhile the PLAN ends at step 3, and the last cutover is not reached (follow-up P2-1) | — |
| Y9 | `HFSC_LLM_TRACE` messages, `handleLLMTrace`, the 50-entry `llmTraceRing`, and the `hfsc_trace` documents (`FlushHFSCTrace`, `HFSCTraceDocument`, `IndexHFSCTrace`, their Bleve mapping and prune entry), which 0044's row U1 hands here (record pass 2) | decided — **ownership confirmed**: they are LLM-usage telemetry, which section 13 replaces with `llm.*` from the physical caller. All are retired in step 2, which lands with S4, when MagicTools' client loses its `notifications/message` handler: the receiver; the ring and its `self_check` view (the inventory, O4, maps that view to `llm.*` or records its retirement); the only `hfsc_trace` writer (`lifecycle.go:854`); the document type, its mapping and its prune entry. The `hfsc_trace` documents already stored are deleted once, at the first start after that step, their count reported. Before S4, phase CS0 searches the sibling sources for the prefix, read-only; a producer found goes to the owner (O7). A part already removed by 0050's removal, 0025's Phase 9 or another record is checked absent, and nothing else changes. *Record pass 3 (owner ruling M1, row K1):* step 2 now lands after the S4 change, not in it. The S4 change deletes the go-sdk log handler (`lifecycle.go:292-308`) once, and with it `handleLLMTrace` (`:824`), its only caller gone; that was the ring's only writer and the only `FlushHFSCTrace` call (`:854`). The rest, the ring and its `self_check` view, `FlushHFSCTrace`, the document type, mapping and prune entry (this record's, as 0044's U1 now says), and the stored documents, goes in step 2 (CS4); between the two the ring reads empty. `TestLLMTraceRetiredAtS4` runs at CS4 | `TestLLMTraceRetiredAtS4`: no non-test Go file names `HFSC_LLM_TRACE`, `handleLLMTrace`, `llmTraceRing`, `FlushHFSCTrace`, `HFSCTraceDocument`, `IndexHFSCTrace` or the `hfsc_trace` mapping (O3's gate keeps the same list); `TestHFSCTraceDocsRemovedOnce`: a scratch index holding `hfsc_trace` documents loses them at the first start, the count reported, and a second start does nothing; plants: `handleLLMTrace` restored in a scratch copy fails the first; the removal step skipped leaves the documents and fails the second; control: a scratch file holding only `HFSC_FINALIZE\|` passes the first (0044's U2 owns that prefix) |
| I1 | `internal/telemetry/dag_metrics.go` (`cssa_hash`) and the snapshot's `dag_status`, which 0050-REPORT's removal would delete (record pass 2) | decided — the inventory (O4) is taken at the tree step 2 starts from: with the removal landed, `cssa_hash` and `dag_status` are absent and need no descriptor or retirement entry, R26's duty discharged by the deletion; without it, `dag_status` maps to a descriptor or a recorded retirement and `cssa_hash` is renamed or retired, as O4 says. Nothing in this record depends on the DAG tracker | `TestMagicToolsMeasurementInventory` (O4) on whichever tree; plant: a scratch snapshot field `cssa_hash` with no inventory entry fails it, on a tree with the removal and on one without |
| I2 | `cssa_sync`, rendered at `dashboard_views_mid.go:36` (tab 3) and `dashboard_views_ext.go:31`, where 0050-REPORT keeps or deletes tab 3 (record pass 2) | decided — O2's deletion covers every renderer that reads `cssa_sync` when it lands, tab 3 only if it still exists; no renderer reads a `cssa_*` key the snapshot does not produce. *Note 2026-12-30 (0063 row O16, owner ruling, verbatim: "Drop them (Recommended)"):* O2's deletion stands; "no renderer reads a `cssa_*` key the snapshot does not produce" is no longer checked, since 0063's redesign replaces today's renderers | ~~`TestDashboardCSSAKeysProduced`: every `cssa_*` key a renderer reads is produced by the snapshot, and none is once O2 and I1 hold; plant: a scratch renderer reading `cssa_sync` after its deletion fails~~ *Note 2026-12-30 (0063 O16):* dropped. The deletion stays shown by 0025's `TestCSSAWorkerAndCssaSyncDeleted` (O2), which covers the writer and the snapshot and `self_check` fields but no renderer. Known gap, accepted by the ruling: no test catches today's renderer still reading the old `cssa_sync` key; it shows an absent key |
| I3 | Other legacy "CSSA" names outside the engine: the dashboard labels "CSSA Sync Operations" and "CSSA Matrix Hash", the card "CSSA & HFSC Backplane", and `generate_audit_report`'s "CSSA Formal Audit" and "CSSA Session ID", which 0050-REPORT's removal would delete (record pass 2; review R26) | decided — R26's rule, that "CSSA" names only this engine, covers user-visible labels and strings as well as field names: at step 2 each one still present outside `fleet/cssa` and the CSSA renderer is renamed or removed with the field it labels; the card's HFSC half follows 0044's row U3 (*record pass 3:* U3 ruled, so the S4 change removes that half before step 2); what 0050's removal has deleted needs nothing | `TestMagicToolsMeasurementInventory` (O4), extended with a search of non-test Go string literals outside `fleet/cssa` and the CSSA renderer for `CSSA`; plant: a scratch dashboard label "CSSA Legacy Panel" fails it |
| I4 | Code this record builds on that 0050-REPORT's removal edits around: `proxyCheckTokenBudget` (`proxy_pipeline_helpers.go:194-206`), `interceptTier1Native` (`proxy_handlers.go:584-587`), the LLM token lines of `main.go`, and the tool inventory (record pass 2) | decided — no dependence: the removal moves lines and deletes nothing these rest on; phase CS0 re-grounds every cited line at its HEAD, and the rows that pin the behaviour run unchanged with or without the removal | `TestBreakerReadsPoolLedger` (T5) and `TestAuthFileCarriesNoLLMToken` (T10) on either tree; plant: T5's, a breaker still fed by a parsed `token_spend`, fails on both trees |
| J1 | 0025's PLAN (~~`proposed`~~ `accepted`, not executed; *record pass 6, 2026-12-17*) against this record (record pass 2): Phase 6 deletes the dispatcher that step 2 says it "executes"; Phases 7 and 8 wire the E1–E8 counters, boot spans, relay samples and the reconciler that the inventory (O4) maps; Phase 9 keeps the LLM trace ring that Y9 retires; Phase 12's `TestBreakerIncludesBackplaneSpend` has downstream `token_spend` move the one ledger, where Q6 L1 (T5) retires `token_spend` and makes the pool the ledger; Phase 13 fixes the ring prefix, the Logging tab, the gauge overflow and the UDP trim on code O3 deletes; Phases 1 and 11 name files 0050-REPORT would delete | **decided** (owner ruling, 2026-12-15, verbatim: "Split: 0025 keeps 6-8 (Recommended)"; record pass 3) — 0025's PLAN keeps Phases 6, 7 and 8, the live-defect fixes, with Phase 7's HFSC half dropped (0044 rows U3 and U8), and runs soon; step 2 verifies Phase 6 (J2). This record supersedes 0025's Phases 12 and 13. 0025's MADR and PLAN carry a dated amendment (2026-12-15), re-approved by the owner on 2026-12-15 ("Accept all; draft PLANs (Recommended)"): Phases 12 and 13 marked superseded by this record, the rows they carry pointed here, and Phase 7's scope cut. Their still-needed outcomes land here: B6 (Phase 12) as T5 in step 3, the breaker reading the LLM pool's total with its persisted quota, which keeps B6's one ledger including backplane spend, while `token_spend` is retired per Q6 L1 instead of entering the ledger; Phase 12's velocity rule as C1 and O4 (readers never mutate; the inventory maps the gauge) in step 2; F1 and F2 (Phase 13) as step 2's dashboard reading log records through the read API, with their time, severity and body, and step 3's deletion of the ring slog handler and its prefix (Y10); F3 as the read API's bounded snapshots and pages (P5, R13) in step 2 and the mmap gauge slot's deletion in step 3 (Y10); F4 and F5 as the UDP server's deletion in step 3 (Y10), MagicTools' dashboard no longer reading it after step 2. Cost: those defects stay live until steps 2 and 3, which wait for the S4 change (K1), and accepted rows of 0025 (B6, F1–F5) move to this `proposed` record. *Note 2026-12-30 (0063 row O16, owner ruling, verbatim: "Drop them (Recommended)"):* F1 and F2's dashboard half, the log view with each record's time, severity and body, moves from step 2 to 0063's dashboard redesign, which starts after step 3 (0063 O15); step 3's deletions and the rest of this row stand. This mixes options (a) and (b) below. *Pass 2, open, its options kept:* ~~a choice between two records' PLANs. Options, recommended first: (a) **amend 0025's PLAN to fit this record, and run it first**: Phases 6, 7, 8 and 13 stay as written, because their defects are live today and stay live until steps 2 and 3, which wait for S4 (no record) and 0044's F5, and because Phases 7 and 8 give O4's inventory wired counters to map; Phase 12's test is rewritten to the pool ledger, the breaker reading the pool's total with its persisted quota and `token_spend` never becoming a ledger input (owner ruling Q6 L1, which keeps 0025 B6's one ledger including backplane spend); Phase 9's note on the trace ring points at Y9; Phases 1 and 11 re-ground against 0050's removal if it lands first; step 2 then verifies Phase 6 instead of executing it (J2). Cost: an amendment to 0025's PLAN, not its MADR, and its re-approval; Phase 13's ring and UDP work, two tests, is deleted again at the last cutover; Q6 L1's breaker change lands under 0025, before step 3, which then only removes the `token_spend` parse. (b) **this record supersedes 0025's Phases 6, 7, 8, 12 and 13**: 0025's PLAN and MADR are amended to point here, and steps 2 and 3 carry E1–E8, E3, B6 and F1–F5. Cost: the live defects (counters that read zero, a Logging tab that shows no log line, a breaker blind to backplane spend, an oversized UDP payload that disconnects every dashboard) stay until steps 2 and 3, which wait for S4 and F5; rows of an `accepted` MADR move to a `proposed` one. (c) **0025 runs first as written, and this record adapts**. Cost: Phase 12 builds `token_spend` into the ledger, with a test asserting it, that T5 reverses at step 3; Phase 9 keeps a ring Y9 retires; Phases 1 and 11 may meet files 0050's removal deleted and fail their phase recipe~~ | 0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md carries the 2026-12-15 amendment, its Phases 12 and 13 each marked superseded with a link here (`python3 scripts/check_records.py --check-all` resolves the links); `TestBreakerReadsPoolLedger` (T5); ~~`TestDashboardLogsFromReadAPI` (step 2): the dashboard's log view shows each log record's time, severity and body from `query.StoredRecord` and reads neither the mmap ring nor UDP;~~ *(note 2026-12-30, 0063 row O16, owner ruling, verbatim: "Drop them (Recommended)": dropped here; the log view's time, severity and body move to 0063's redesign, `TestDashboardLogsFromCSSA` in 0063-PLAN-redesign-the-dashboards-on-cssa-channels.md)* `TestNoLegacyTelemetryPaths` (O3) at step 3; plants: ~~a scratch log view that reads the mmap ring fails `TestDashboardLogsFromReadAPI`;~~ T5's plant, a breaker fed by a parsed `token_spend`, fails T5. Phases 6 to 8 are *verified by* 0025's PLAN |
| J2 | Step 2 starts with 0025's Phase 6 executed, not executed, or superseded under J1 (record pass 2) | decided — step 2 first reads 0025's PLAN execution record: a Phase 6 already executed is verified by its test, never re-executed; one not executed is executed under whichever PLAN J1's ruling names, before step 2's first CSSA commit; either way the dispatcher is never revived and step 2 adds no writer to `CSSASyncOperations`. *Record pass 3:* J1 names 0025's PLAN; step 2 does not start until its Phase 6 is executed there | 0025's `TestCSSAWorkerAndCssaSyncDeleted` (O2), green before step 2's first CSSA commit; plant: `cssaWorker` restored in a scratch copy fails it. *Verified by* 0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md, Phase 6 (record pass 3) |
| Y10 | Which legacy goes when, now that no orchestrated server but MagicTools cuts over under this PLAN (missing-case review item M4; record pass 3; rows O3, O5, L20, Q28; follow-up P2-1) | decided (owner ruling, 2026-12-15, verbatim: "Split the cutover (Recommended)") — the legacy internal to MagicTools is deleted in step 3 (CS5), with O3's gate over that list: the UDP server, the ring slog handler, and the mmap ring (after 0044's P6, which the S4 change has landed by then, K1); by then MagicTools' dashboard reads the read API (step 2). The legacy that faces sub-servers waits for the sub-server adoptions: `MCP_LOG_FILE`, `ORCHESTRATOR_LOG_LEVEL`, the `fleet/diagnostics.RegisterTool` deletion, and Q28's legacy variables; that work is outside this PLAN while duckduckgo is held (Y8), and the amendment that restores step 4 places it. O3, O5, L20 and Q28 are amended to match; follow-up P2-1 is closed. 0047's dependencies on these rows still hold (0047 row Y1) | `TestNoLegacyTelemetryPaths` (O3), at CS5: no non-test Go file names the UDP server, the ring slog handler or the mmap ring; `TestSpawnLogSignal` (L15) at CS5, every orchestrated spawn still carrying `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL`; plants: `internal/telemetry/udp_server.go` restored in a scratch copy fails the first; a scratch spawn environment without `MCP_LOG_FILE` fails the second |
| K1 | S4 landing and shared files (missing-case review item M1; record pass 3) | decided (owner ruling, 2026-12-15, verbatim: "S4+P6, then CS4, CS5 (Recommended)"; the ruling's text: "One S4 change carries the runtime move, the root require, HFSC P6 and the shared handler deletion; then CSSA CS4, then CS5. 0046 reworded to 'with or after P6'.") — one S4 change carries MagicTools' runtime migration (0043 S4), the root `require` and `replace` with B3's amendment and the release check (0044 F5), 0044's P6, and the one deletion of the shared go-sdk log handler; then this record's step 2 (CS4), with or after P6, then step 3 (CS5). The shared lines, in that order: `internal/client/lifecycle.go:292-308`, the go-sdk `LoggingMessageHandler` that routes `HFSC_LLM_TRACE\|` and `HFSC_STREAM\|`/`HFSC_FINALIZE\|`, deleted once in the S4 change with `handleLLMTrace` and `handleHFSCChunk`, its only callees, so `golangci-lint`'s `unused` finds no orphan (Y9 says what follows in CS4); `internal/client/lifecycle.go:767-789`, the spawn environment: 0044's P6 adds `MCP_HFSC_ENDPOINT`, then CS5 adds `MCP_CSSA_ENDPOINT`, `MCP_CSSA_CREDENTIAL`, `MCP_CSSA_LOG_LEVEL` and the per-spawn `MCP_LLM_TOKEN`, keeping P6's; `cmd/mcp-server-magictools/main.go:520-536`, the boot order, where P6 moves `ipc.ListenPrimary` ahead of the first spawn (0044 L7). CS5's primary-only collector (Q24) depends on that reorder: without it the role is unknown when the first child is spawned | `TestSecondaryInstanceHasNoCollector` (A23) and `TestSpawnLogSignal` (L15, which also asserts that `MCP_HFSC_ENDPOINT` is kept) at CS5; 0044's `TestPrimaryBoundBeforeFirstSpawn` (its L7) on the S4 change's tree; plants, each in a scratch copy: `ipc.ListenPrimary` moved back after `executeBootSequence` fails 0044's L7 and this A23; a CS5 spawn environment built without `MCP_HFSC_ENDPOINT` fails L15 |
| K2 | What this record's fleet tag says about HFSC packages in its tree, and how tag tests name the tag (missing-case review item M2; record pass 3; rows Y6, 0044 F6) | decided (owner ruling, 2026-12-15, verbatim: "Label unfinished packages (Recommended)") — each `fleet/v*` tag's CHANGELOG entry lists the other engine's packages present at the tagged commit as "unstable, unreleased": this record's tag lists any `fleet/hfsc/...` package, and 0044's lists any `fleet/cssa/...` package. A check reads it. Tag tests take the tag as a parameter (Y6; 0044 F6), because either record may cut `fleet/v0.3.0`. *K5, 2026-12-25 (owner ruling):* only packages no earlier `fleet/v*` entry released are demanded in the list (row K5) | The CHANGELOG check run in CS3's tag step with `--version <tag>` (a case of `scripts/fleet_boundary_check.py`, its name the PLAN's): every `fleet/hfsc` package directory in the tag's tree is named in the entry's "unstable, unreleased" list; plants: a scratch entry omitting one present `fleet/hfsc` package fails; control: a scratch tree with no HFSC package and an empty list passes |
| K3 | Tests that could reach the live service: a test that binds the primary endpoint or resolves the default cache or store root, and the first-start migrations (missing-case review item M5; record pass 3) | decided (standing rules: this repository's CLAUDE.md, "A built binary beside the live service", and [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md)) — every test in CS4 and CS5 (as in 0044's P6 and 0047's LV2) that reaches `ipc.ListenPrimary` (`internal/ipc/ipc_unix.go:13-31`: the socket is `os.TempDir()/magictools.sock`, and a stale one there is removed), `ipc.AuthFilePath` (`internal/ipc/ipc.go:29` reads `XDG_RUNTIME_DIR`; added in record pass 3), `config.DefaultCacheDir` or `hfsc.DefaultRoot` (or this record's root, its sibling, section 9) (*record pass 4, 2026-12-15:* or `config.DefaultConfigDir`, `config.DefaultDataPath`, `config.DiscoverIDEConfig`, or a helper on 0044 K3's list) sets ~~`TMPDIR`, `HOME`, `XDG_CACHE_HOME` and `XDG_RUNTIME_DIR`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`,~~ *record pass 4:* ~~`TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `TMP` and `TEMP`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`, eight in all~~ *record pass 4, standing rule (follow-up P4-1 closed):* ~~`TMPDIR`, `HOME`, `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `TMP` and `TEMP`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`, nine in all,~~ *record pass 4, 2026-12-15, standing rule:* `TMPDIR`, `HOME`, `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_CONFIG_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `APPDATA`, `TMP` and `TEMP`; 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`; and `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_DB_PATH` and `MCP_MAGIC_TOOLS_CONFIG` (a file path under a `t.TempDir()` directory), fourteen in all, on every OS, to `t.TempDir()` values with `t.Setenv` before the call. Windows primary-bind tests wait for 0049's build (its PLAN is in progress) and skip, naming it, until then (Y3). Y9's first-start deletion of stored `hfsc_trace` documents runs in a built binary only inside 0045's smoke gate; its test runs under `go test` on a scratch index. *Record pass 4, 2026-12-15 (standing rules: this repository's `CLAUDE.md`, "A built binary beside the live service", and [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md); 0044 row G3):* on Windows `os.UserCacheDir` reads `LOCALAPPDATA`, and `os.TempDir` (`GetTempPath`) reads `TMP` and then `TEMP`, so with ~~the first five alone~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` alone `config.DefaultCacheDir` (`internal/config/config.go:193-202`) still resolved to the live `%LocalAppData%\mcp-server-magictools` and the gate still passed; ~~the three are added~~ *record pass 4, 2026-12-15:* the four (`LOCALAPPDATA`, `TMP`, `TEMP` and `USERPROFILE`) are added, set on every OS. *Record pass 4, 2026-12-15, second set (same standing rules; 0044 rows K3 and G3):* `config.DefaultConfigDir` (`internal/config/config.go:175-188`) and `config.DefaultDataPath` (BadgerDB, `:214-216`) resolve through `os.UserConfigDir`, which reads `APPDATA` on Windows and `XDG_CONFIG_HOME` on Linux, and the three `MCP_MAGIC_TOOLS_*` path overrides are inherited too, so `APPDATA`, `XDG_CONFIG_HOME` and the three overrides are added; 0044 K3 lists the gate's seven functions and nine helpers. This record's status stays `accepted`; this row is the pass's only change (*record pass 4, 2026-12-15:* with the phase outline's CS5 annotation) | 0044's `TestTestsIsolateFromLiveService`, the source gate P6 builds, extended in CS4 and CS5 to this record's tests (*record pass 4:* checking all ~~eight~~ ~~nine~~ fourteen variables, *record pass 4, 2026-12-15*); plant: a scratch test calling `ListenPrimary` without the pipe override fails the gate, naming the test; *record pass 4:* a scratch CS4 or CS5 test that sets ~~the first five~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` but not `LOCALAPPDATA` fails the gate, naming the test and the variable; *record pass 4, standing rule:* a scratch CS4 or CS5 test that sets every variable except `USERPROFILE` fails the gate, naming the test and the variable; *record pass 4, 2026-12-15:* a scratch CS4 or CS5 test that sets every variable except `APPDATA` fails the gate, naming the test and the variable |
| K4 | Hosts for each phase's native and race runs (missing-case review item M6; record pass 3) | decided (standing rules: 0048's PLAN row H1, and local first, CI last) — each phase that adds `_windows.go` code passes natively on the Windows laptop (`run-on-host --need windows`) before its push; Linux runs go to the Linux host (`--need linux`, with `--race` for a race run), never WSL and never `--distro`; native runs therefore happen per phase, and CS6 keeps only the benchmarks and any native run with a host precondition. *Record pass 36, 2026-12-24 (owner ruling, verbatim: "Plant both; amend K4 (Recommended)"; the owner's host-spreading rule, 2026-12-22, verbatim: "you can run on 4 hosts, spread the pre-push across them, do not queue all jobs on 1 server"; CS2 part (b) pass 4's K4 read found 18 of CS2's 30 `run-on-host` mentions naming `--host`, not `--need`):* a `run-on-host` line satisfies K4 when it names `--need` or pins a host with `--host <alias>` (0053-MADR D9's alias pin, which fixes the platform: a run pinned to the Windows laptop's alias counts as a `--need windows` run, one pinned to the Linux host's alias as a `--need linux` run); `--distro` stays excluded, and WSL with it | The PLAN's execution record: for each phase that adds a `_windows.go` file, a `--need windows` run of its packages, exit 0, before the push; 0048 PLAN H1's read that every `run-on-host` line names `--need` and none `--distro`; plants: a scratch execution-record line with `--distro` fails the read; a scratch phase that adds a `_windows.go` file with no `--need windows` run fails it. *Record pass 36:* the read accepts `--need` or `--host <alias>` on each `run-on-host` line and still refuses `--distro`; a Windows-alias `--host` run counts as the native run. Plants: a scratch line with `--distro` fails; a scratch line naming neither `--need` nor `--host` fails |
| K5 | K2's check for CSSA's tag once the other engine is released: `fleet/v0.3.0` (`1177d96`, 2026-12-23) released the eight HFSC packages, yet `changelog-unreleased --engine cssa` (`scripts/fleet_boundary_check.py:473-501` at `79f01b8`) demands every `fleet/hfsc` package directory in the tag's tree in the entry's "unstable, unreleased" list (CS3 re-ground, 2026-12-25) | decided (owner ruling, 2026-12-25, verbatim: "Skip packages an earlier tag released (Recommended)") — K2's case demands, in the `<tag>` entry's "unstable, unreleased" list, only the other engine's package directories that no earlier `fleet/v*` entry in `fleet/CHANGELOG.md` released. The case reads the entries below `<tag>`'s heading, collects every package an earlier entry names as released (any name outside its "unstable, unreleased" list), and drops those from the demand. A package an earlier entry listed only as "unstable, unreleased" stays demanded. At CSSA's tag (K6: `fleet/v0.5.0`) the eight HFSC packages `fleet/v0.3.0` released are not demanded, so the entry lists no HFSC package. One change to the shared case, which 0044's row K2 names too (note for 0044, below) | `test_changelog_unreleased_skips_released` in `scripts/fleet_boundary_check_test.py`: a scratch repository whose earlier entry released `fleet/hfsc` passes `--engine cssa` with an empty list; the same tree with an earlier entry that lists `fleet/hfsc` only as "unstable, unreleased" and a `<tag>` entry omitting it fails; a scratch tree with no earlier entry demands every present package, as K2 decided. Plants: the released filter removed (the first case then fails); the filter dropping unstable-listed packages too (the second case then passes) *Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* CSSA's tag is `fleet/v0.4.0`; the eight HFSC packages are still not demanded. |
| K6 | HFSC's `## Unreleased` entry (0044 rows G81 to G84: a derived record written at `fleet/v0.3.0` now fails closed, `fleet/CHANGELOG.md:6-22` at `79f01b8`) is in the tree CSSA's tag would cut, but Y6 says CSSA cuts "its own minor tag, never one shared with 0044's" (CS3 re-ground, 2026-12-25) | decided (owner ruling, 2026-12-25, verbatim: "HFSC v0.4.0, then CSSA v0.5.0 (Recommended)") — 0044 cuts its own tag for G81 to G84, `fleet/v0.4.0` (a minor version, since it breaks `fleet/v0.3.0`'s derived records), before CS3's tag step; CSSA's tag is the next minor, `fleet/v0.5.0`. Y6's "its own minor tag, never one shared with 0044's" is unchanged and its tag parameter already allows any version. Every place this record names the CS3 tag (section 14 step 4, the Tag paragraph, Y6, the PLAN's Goal, order table, steps 9 and 10) now reads `fleet/v0.5.0`. Note for 0044: its tag step is `fleet/v0.4.0` (below). CS3's `## Unreleased` entry therefore holds no HFSC bullet. *Note, 2026-12-27 (owner ruling, verbatim: "Write both now"; CS3 pass 2's deviation 3):* CSSA's entry is written now, under `fleet/CHANGELOG.md`'s `## Unreleased`, as its own paragraph and list after HFSC's G81 to G84 paragraph, while 0044's tag has not titled that paragraph `## v0.4.0`. The owner's tag steps split it: 0044's step moves HFSC's paragraph under a `## v0.4.0` heading, leaving CSSA's under `## Unreleased`; CS3's step titles CSSA's `## v0.5.0`. CSSA's entry still repeats no HFSC bullet, so the tag-time read above is unchanged | Y6's evidence run with `--version fleet/v0.5.0` (two `ls-remote` lines; the proxy's `go list -m`; `fleet_consumer_smoke.py --version fleet/v0.5.0`, `consumer-tagged` ok; the read that the `fleet/v0.5.0` heading exists). Plant: a scratch CHANGELOG whose CSSA entry repeats HFSC's G81 to G84 bullets fails the read (`FAIL changelog-source`) *Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* this amends K6 (2026-12-25). HFSC's view lifecycle (0044 rows G81 to G84) and CSSA (with 0047's fleet side) both landed on `main`, so they ship together as `fleet/v0.4.0`: HFSC gets no tag of its own first, and `fleet/v0.5.0` is not CSSA's tag. Y6's "never one shared with 0044's" is amended for this one tag. The one `## v0.4.0` entry holds both engines, so the split of `## Unreleased` and the tag-time read and plant that rest on two entries no longer apply. |
| K7 | Y4's and Y6's list of public CSSA packages omits `fleet/cssa/export`, public since record pass 24 (row X5; `fleet/cssa/export/` at `79f01b8`), so `fleet_consumer_smoke.py`'s `consumer-build` would not import it (CS3 re-ground, 2026-12-25) | decided (owner ruling, 2026-12-25, verbatim: "Generate the list from the tree"; not the recommended option) — the CSSA package list is not kept by hand. `scripts/fleet_consumer_smoke.py` gains `tree_packages(fleet_root, engine)`, which returns, sorted, the module-relative path of every directory under `fleet/<engine>/` (and `fleet/<engine>` itself) that holds at least one `.go` file not ending `_test.go`, where no path element is `internal` or `testdata` and none starts with `.` or `_`. A directory of only `_test.go` files is test-only and is left out, as are `internal/` trees and `testdata/`. It walks the tree with `pathlib`, needs no Go toolchain and runs under `/usr/bin/python3` 3.9. `PACKAGES` is the hand list for the moved three and the eight HFSC packages (0044's, unchanged) plus `tree_packages(FLEET, "cssa")`; the same script prints the list with `--list-packages --engine cssa`, one path per line, and Y6's CHANGELOG read requires the `<tag>` entry to name every line that command prints. Today's tree gives 11 (`cssa`, `cssa/collect`, `cssa/dashboard`, `cssa/export`, `cssa/logs`, `cssa/metric`, `cssa/query`, `cssa/redact`, `cssa/runtimemetrics`, `cssa/runtimemetrics/hostcpu`, `cssa/wire`); CS3 adds `cssa/cssamcp`, `cssa/hfsccssa` and `cssa/cssatest`, so 14 at the tag, `cssa/export` included. Cost: the smoke script changes shape for the CSSA list only; HFSC's list stays 0044's | `fleet_consumer_smoke_test.py`: `test_cssa_packages_generated_from_tree` (the real tree: the output holds `cssa/export` and `cssa/runtimemetrics/hostcpu`, and equals the set of non-internal directories holding a non-test `.go` file, so a public package missing from the list fails it; at the tag the count is 14); `test_tree_packages_scratch` (a scratch tree: an added package appears in `PACKAGES` and in the consumer's imports; `internal/`, `testdata/`, a test-only directory and a `_`-prefixed directory do not); `test_changelog_names_every_public_cssa_package` (Y6's read: an entry omitting one listed package fails). `consumer-build` imports each. Plants: the `internal` filter removed (an internal package listed, `FAIL`); the walk stopped at depth one (`hostcpu` missing); the hand list restored without `cssa/export` (the real-tree case fails); a package dropped from the consumer's imports (`FAIL consumer-build`) |
| K8 | A35's janitor when a removal is cut short: a crash mid-janitor or mid-`Shutdown`, or a Windows file a reader holds open, can leave an instance directory whose `LOCK` went first (`os.RemoveAll` order is the directory's), and a crash between `makeInstanceDir` and `lock.Take`'s rename leaves one with only `VERSION` or a free `LOCK.new` (`fleet/cssa/engine.go:284-289`, `fleet/cssa/internal/lock/lock.go:62-87` at `79f01b8`); A35 never touches a directory without `LOCK`, and does not say when the janitor runs or that it skips its own instance (CS3 re-ground, 2026-12-25) | decided (owner ruling, 2026-12-25, verbatim: "LOCK last + reclaim + run once (Recommended)") — the janitor and `Shutdown`'s drain remove every entry of an instance directory except `LOCK`, then `LOCK`, then the directory, in place of `os.RemoveAll`, so a removal cut short by a crash or by a Windows file a reader holds leaves `LOCK`, which A35 already reclaims. A directory with no `LOCK`, whose `LOCK.new` is absent or free and whose newest entry is older than 10 minutes on the engine's clock, is also reclaimed (a crash between `makeInstanceDir` and `lock.Take`'s rename leaves one). The janitor runs once, in `Run`, after the engine's own `LOCK` is held and the janitor lock is taken, and skips its own instance directory. A starting instance (a directory younger than 10 minutes, or one holding a live `LOCK.new`) is never touched | `TestDeadInstanceReclaimed` (extended; Windows leg on the laptop): a lockless directory older than 10 minutes reclaimed and one younger kept; a removal cut short after `LOCK` is the last entry left reclaimed at the next start; the janitor runs once per `Run`; the engine's own directory is kept. Plants: `RemoveAll` restored (the lockless leftover kept); the age guard removed (a starting instance reclaimed); the self-skip removed (the engine reclaims itself) |
| K9 | The Windows pointer rename's bound (PLAN follow-up 10): `renamePointer` retries a refused rename 20 times 25 ms apart (`fleet/cssa/collect/discover.go:70-89` at `79f01b8`), about 0.5 s, so a reader holding `current.json` open longer makes `Start` fail and the collector shut down; CS3's tag publishes this behaviour (CS3 re-ground, 2026-12-25) | decided (owner ruling, 2026-12-25, verbatim: "Open with FILE_SHARE_DELETE (Recommended)") — `Discover`, the fleet's only reader of `current.json`, opens it on Windows with all three share modes (`FILE_SHARE_READ`, `FILE_SHARE_WRITE` and `FILE_SHARE_DELETE`) through a helper in `collect` (`discover_windows.go`; the standard library's `os.Open` shares read and write but not delete, `syscall.Open`'s `sharemode` at `syscall_windows.go:395` in Go 1.27.5), ~~so no fleet reader refuses the pointer rename~~ *(2026-12-27: wrong with a plain rename on the Windows laptop; the POSIX-rename amendment below makes it hold)*. The 20 attempts 25 ms apart (about 0.5 s) bound stays for readers outside the fleet. This closes the PLAN's follow-up 10 (the Windows rename-retry bound); CS3's tag publishes the helper and the retained bound. Other platforms open as before. *K9 POSIX-rename amendment (owner ruling, 2026-12-27, verbatim: "POSIX-semantics rename (Recommended)"; CS3 pass 2's finding W1 (ii)):* the premise above, that a reader opening `current.json` with `FILE_SHARE_DELETE` lets the writer's rename replace it, is wrong on the Windows laptop (Windows, NTFS): with a `Discover` handle held, `os.Rename` (`MoveFileEx` with `MOVEFILE_REPLACE_EXISTING`) failed "Access is denied" on all 20 attempts (CS3 pass 2, `TestPointerRenameRetries` run natively; the share flag lets the file be deleted while open, but a plain rename cannot replace a name an open handle still holds). The pointer is now replaced on Windows by a rename with POSIX semantics: the temporary file is opened for `DELETE` with all three share modes, and `SetFileInformationByHandle` with `FileRenameInfoEx` and a `FILE_RENAME_INFO` whose flags are `FILE_RENAME_FLAG_REPLACE_IF_EXISTS` and `FILE_RENAME_FLAG_POSIX_SEMANTICS` renames it over `current.json`, which a reader holding it open with `FILE_SHARE_DELETE` does not block (`fleet/cssa/collect/runfiles_windows.go`, `replaceFile` and `posixRename`). The calls come from `golang.org/x/sys/windows`, already a direct requirement of the fleet module (`fleet/go.mod:12`, `v0.51.0`) and already imported by `collect` (`runfiles_windows.go`, `discover_windows.go`), so no requirement is added; x/sys names the two flags by their NT equivalents of the same values (`FILE_RENAME_REPLACE_IF_EXISTS`, `FILE_RENAME_POSIX_SEMANTICS`, 0x1 and 0x2), and `FILE_RENAME_INFO` is declared in `collect`, since x/sys has no such type. **Fallback.** When the OS or the file system refuses the POSIX-semantics rename itself, not this rename (`ERROR_INVALID_PARAMETER`, which a Windows without `FileRenameInfoEx` gives; `ERROR_NOT_SUPPORTED` or `ERROR_INVALID_FUNCTION`, which a file system without POSIX semantics such as FAT gives), the same attempt falls back to the plain rename (`os.Rename`), and `renamePointer`'s bounded retry, 20 attempts 25 ms apart, applies to it as before; there a `Discover` reader blocks the writer for at most that bound, as the original premise's failure showed. A sharing violation or access denied from the POSIX rename (a reader without `FILE_SHARE_DELETE`) is not a refusal of POSIX semantics: it is retried within the bound, never sent to the fallback. Other platforms rename with `rename(2)` as before | `TestPointerRenameRetries` (`fleet/cssa/collect`, Windows leg on the laptop; extended): a `Discover` read held open across a pointer write does not refuse the rename; a foreign handle opened without the share flag still retries to the bound. Plant: the share flag dropped (the held `Discover` read refuses the rename, the case fails). *K9 POSIX-rename amendment (2026-12-27):* `TestPointerRenameRetries` must pass natively on the Windows laptop, and with a `Discover` handle held asserts no retry and no fallback; with a foreign handle, the bound reached and no fallback. `TestPointerRenamePosixFallback` (Windows): with an information class the OS refuses (`ERROR_INVALID_PARAMETER`, as a Windows without `FileRenameInfoEx`), the write falls back once and succeeds with no reader, and with a `Discover` handle held falls back and retries to the bound, then fails. Plants (Windows): the POSIX-semantics rename removed (plain rename only); `FILE_RENAME_FLAG_POSIX_SEMANTICS` dropped from the flags; the fallback removed; a foreign handle's refusal taken for a refusal of POSIX semantics; the share flag dropped (now caught against a passing test) |
| K10 | `orchestrator.Inject` (unchanged in CS3 step 3) and `SetOutcome` share `MetaKey` (`fleet/orchestrator/orchestrator.go:28,77-94` at `79f01b8`): a handler that calls `Inject` leaves a version 1 value, so a `Middleware` that writes version 2 "only when the handler set none" ships version 1, which T7 ignores (CS3 re-ground, 2026-12-25) | decided (owner ruling, 2026-12-25, verbatim: "Inject writes version 2"; not the recommended option) — `orchestrator.Inject` keeps its signature `Inject(result, Signal)` and writes the version 2 form `{v: 2, outcome, inferred: true}` under `MetaKey` (A.10), so a handler's `Inject` never suppresses version 2 and `Middleware`'s "only when the handler set none" holds for it. The mapping is from `Signal` as Classify's output is mapped: `Success` true is `ok`; `Success` false is `empty`, except that on an `isError` result the outcome is `ok` (A.10: `isError` governs, and a non-`ok` outcome with `isError` is ignored); `Category` is carried when it matches `^[a-z][a-z0-9_.-]{0,63}$` and omitted otherwise; ~~`Confidence` and `IntentContext` are dropped (A.10 carries neither)~~ (*K10 carry ruling, 2026-12-25, below*); `inferred` is `true`. *K10 carry ruling (owner, 2026-12-25, verbatim: "Carry both, IntentContext never logged (Recommended)"; it replaces the drop):* the outcome mapping above stands. Version 2 gains two optional members, `confidence` (number) and `intent_context` (string), set only by `Inject`; `SetOutcome` and `Middleware` never write them. (1) **Cap.** `intent_context` is cut to at most 256 bytes at the last UTF-8 rune boundary at or below 256 (an input of 256 bytes or fewer is kept whole; invalid UTF-8 bytes are removed first); an empty result omits the member. No existing 0046 or code cap covers a free-text signal member (A.10 caps only `category` at 64 bytes and the whole value at 1 KiB; `fleet/orchestrator/orchestrator.go:38-43` at `79f01b8` caps nothing); 256 bytes is a coordinator proposal, chosen to match A.1's 256-byte string cap and to keep the value well inside A.10's 1 KiB. `confidence` is written when finite and within [0, 1]; otherwise the member is omitted. (2) **Absent members.** A version 2 reader treats an absent `confidence` or `intent_context` as "not supplied": never a default, never an error; the value is still valid and its `outcome` is used. A present one is accepted by A.10's closed-object check (the two names are added to its member list) and is never an input to routing, a dimension, a metric, a record attribute or a log line. (3) **Never logged: enforced at the CSSA redaction point.** `intent_context` joins `denyList` (`fleet/cssa/redact/redact.go:34`, today `path`, token, secret, `password`, `query`, `body`, `prompt`, cookie), which `Policy.Denied` (`fleet/cssa/redact/redact.go:94-110`) applies to every attribute key, whatever its group depth, at `redactAttrs` (`fleet/cssa/record.go:28`), the one pass every log, event and state record takes before the ring, the log file, an exporter or the wire (section 5; the log path is `fleet/cssa/logs/logs.go:112` `Handle`, then `Emit`). A record attribute named `intent_context`, or ending `_intent_context`, is dropped and counted. The deny list stops attributes only, not message text, so the second guard is structural: no code in `fleet/orchestrator` or in the reader of A.10 passes the member to `slog`, `Emit` or any attribute; the decoder reads it into a field the routing code never touches, and discards it before any record is built. `Inject` itself logs nothing. *K10 cap amendment (owner ruling, 2026-12-27, verbatim: "Bound the encoded size (Recommended)"; CS3 pass 1's code review):* the 256-byte cap in (1) bounds raw bytes only, and JSON escaping can grow them past A.10's 1 KiB value cap (256 control bytes encode to 1,687 bytes of value, so T7's reader ignores the whole signal). After the 256-byte cut, `Inject` cuts `intent_context` further, at a UTF-8 rune boundary, to the longest prefix whose whole encoded version 2 value is at most 1,024 bytes (`orchestrator.ValueMax`); text that escaping does not grow is unaffected, and an empty result omits the member as before. The 256-byte cap and every other clause stand Compatibility: this is a behaviour change to `Inject`'s wire shape, stated in the CHANGELOG entry (step 9). A reader of version 1 (a value without `v`, members `success`, `confidence`, `intent_context`, `category`) no longer finds those members from `Inject`. No Go code in this repository reads `MetaKey` (the gateway reads only the text `__orchestrator_signal`, `internal/handler/proxy_postprocess_helpers.go:45-54`), so no in-repository reader is affected until CS5; a reader outside it must move to A.10 or ignore the value, which T7 already does for version 1 | `TestInjectWritesVersion2` (`fleet/orchestrator`: `Inject` output decodes as version 2 under T7's decoder, with every other `_meta` member kept; a table over `Success` x `isError`: true/false and true/true give `ok`, false/false gives `empty`, false/true gives `ok`, each with `inferred` true); `TestOutcomeSignalFromMetaOnly` (extended: a handler calling `Inject` then `Middleware` leaves the handler's value, not an inferred replacement); *K10 carry ruling:* `TestInjectConfidenceIntentMembers` (`fleet/orchestrator`: both members present when set; absent when `IntentContext` is empty or `Confidence` is NaN, infinite or outside [0, 1]; `SetOutcome` and `Middleware` write neither; a decoder given a value without them reads `ok` and no error); `TestInjectIntentContextCap` (256 bytes kept whole, 257 cut to 256, a 3-byte rune straddling byte 256 dropped whole so the result is valid UTF-8 of at most 256 bytes, invalid bytes removed, the whole value under 1 KiB); *K10 cap amendment (2026-12-27):* `TestInjectIntentContextEncodedBound` (`fleet/orchestrator`: 256 control bytes, 256 quotes, 256 backslashes, control bytes mixed with three-byte runes, quotes with four-byte runes, tabs and newlines, each with a 64-byte category and a confidence: the value at most 1,024 bytes, T7's decoder accepts it, `intent_context` a valid rune-boundary prefix of the input, and the longest that fits; plain text kept whole), and `TestInjectIntentContextCap` gains escaped cases; plant: the raw cap restored; `TestIntentContextNeverLogged` (`fleet/cssa`: a canary `intent_context` through `Inject` and `Middleware` with a CSSA log handler live, then an attribute keyed `intent_context`, `x.intent_context` and `x_intent_context` at depth, emitted; the canary is absent from the ring, the log file, every exported batch and the self-metrics, and the drop is counted) with `TestDenyListIntentContext` (`fleet/cssa/redact`: `Denied` true for the three keys, false for `intent`). Plants: `Inject` restored to the version 1 body (`v` absent, the decode case fails); `Middleware` replacing a value that has `v: 2`; *K10 carry:* `Success` false with `isError` true mapped to `empty`; `isError` ignored in the mapping; the 256-byte cap removed or applied by byte slice without a rune boundary (the straddle case yields invalid UTF-8); `Confidence` NaN written (marshal error or non-finite accepted); `SetOutcome` writing `intent_context`; `intent_context` removed from `denyList` (the log-leak case fails); `intent_context` copied into a record attribute or log message by the decoder or `Inject`'s caller (the canary scan fails) |
| K11 | 0057's telemetry (its row D12, on branch `remove/execute-pipeline-dag` at `16da459`): `learning_*` counters and gauges registered in the legacy `internal/telemetry`, a `learning` section in `self_check` and a `get_metrics` row, while CS4's inventory (O4, I1) maps every snapshot and `self_check` field to a descriptor or a recorded retirement; 0057's PLAN is unwritten and its order against CS4 is unset (its D16 orders it after 0056 only) (CS3 re-ground, 2026-12-25) | decided (owner ruling, 2026-12-25, verbatim: "0057 builds on CSSA's API after CS4"; not the recommended option) — ~~0057's `learning_*` counters and gauges register through CSSA's `metric` API (descriptors, with their labels inside T6's caps), not in the legacy `internal/telemetry`, and 0057 builds after this record's CS4. 0057's sequencing gains "after 0046 CS4" (its D16 orders it after 0056 only). CS4's inventory (O4) maps only what the legacy snapshot and `self_check` hold today and gains no `learning_*` entry, since none is ever added to the legacy path. Cross-record note for 0057, to be carried by the coordinator because 0057 lives on another branch: see 0057-MADR-tool-call-learning-intelligence.md (below)~~ *Revisited 2026-12-26 (owner, verbatim: "revisit K11 so 0057 doesn't wait for CS4"; it returns to this row's original recommended option, "Whichever lands later maps them"):* 0057's `learning_*` counters and gauges register through MagicTools' current telemetry (`internal/telemetry`), as 0057's row D12 says; 0057 does not wait for CS4 and gains no "after 0046 CS4" sequencing (its D16 orders it after 0056 only); whichever of 0057 and CS4 lands later maps the learning counters into CS4's measurement inventory (O4): if 0057 has landed when CS4 runs, CS4's inventory lists each `learning_*` field with a descriptor or a recorded retirement; if CS4 has landed when 0057 runs, 0057's PLAN carries a step that adds the inventory entries and runs the inventory test green. Cross-record note for 0057: no CS4 dependency; map the counters if CS4 has landed (the 2026-12-26 amendment at the end of this record) | ~~CS4's `TestMagicToolsMeasurementInventory` is unchanged and holds no `learning_*` field; 0057's own `TestMetricsRegistered` against the engine is 0057's test. Plant (CS4's): a `learning_*` field added to the legacy snapshot with no inventory entry fails the inventory test~~ *2026-12-26:* the mapping duty is pinned from both sides. CS4's `TestMagicToolsMeasurementInventory` lists every `learning_*` field the snapshot and `self_check` hold when 0057 has landed (CS4's step 2 records which case holds); 0057's PLAN, when CS4 has landed, carries a step that adds each `learning_*` field to the inventory and runs the same test green; 0057's own `TestMetricsRegistered` stays 0057's. Plant (either side): a `learning_*` field present in the snapshot with no inventory entry fails the inventory test, on the tree that holds both |

## Consequences

* Good, because every fleet server gets one engine, one schema, and one
  logging pipeline. Its dashboards and MagicTools' views read the same data.
* Good, because numbers become truthful: units, types, temporality,
  presence, reset-aware rates, merged histograms, and no summed cumulative
  totals.
* Good, because one redaction policy runs before every sink, including the
  ring and the model-callable `get_internal_logs`, and again at the
  collector's ingress.
* Good, because CSSA and HFSC share one IPC package, one framing codec, and
  one handshake construction.
* Good, because loss, staleness, skew, and pressure are visible signals, not
  silent gaps.
* Bad, because it is a large build, and every server's telemetry and logging
  is rewritten at its cutover.
* Bad, because v1 storage is volatile. Long-term history depends on Q2.
* Good, because the breaker reads a ledger that meters real spend, routing
  reads a typed `_meta` value, and no proxied result is parsed or rewritten
  to find either (Q6).
* Good, because sub-server logs reach MagicTools on their own channel, with
  a schema, two redactions and one file writer, where MCP itself now points
  (Q10; MCP SEP-2577).
* Bad, because Q6 and Q10 add work outside CSSA: the pool's per-spawn LLM
  credentials, a `fleet/orchestrator` change built in this repository after
  0043's move (Q27), and a control role, whose dial and audit trail 0047
  decides.
* Bad, because a server that sends only go-mcp-lib's version 1 `_meta`
  signal, and no text, reports no soft failure until it adopts version 2
  (Q27), and a secondary MagicTools instance's children are absent from the
  fleet view (Q24).
* Bad, because resident memory and host CPU are unavailable on macOS and
  Windows with the standard library and x/sys alone. *Record pass 20,
  2026-12-22 (rows C6 to C8):* no longer so. Host CPU is read through
  gopsutil on all three by the opt-in `hostcpu`, at the cost of a new
  dependency and of gopsutil's `init` in every host that imports it (row
  X1; *record pass 21:* and, on macOS, of purego's stand-in cgo runtime,
  `fakecgo`, in a release build, which the MagicTools binary already links);
  the resident set size is no longer reported, and
  `runtime.go.memory.used` counts only the Go runtime's own memory.
* Neutral, because the handshake reuse needed its own cryptographic review of
  the CSSA delta (A.9). It was done on 2026-12-12, and its findings are
  folded.
* Neutral, because log-level control, with its consequences for the agent
  and its accepted risk, is decided in 0047, and is reviewed apart from
  this record.
* Good, because a producer now says why it never sent a `seq`, so
  `superseded` and `shed` reach readers instead of reading as possible loss.
* Neutral, because Windows uses a second transport implementation (named
  pipes) behind the shared IPC interface. That costs a native Windows test
  matrix, and in exchange Windows records a peer PID the same way Linux and
  macOS do, for diagnostics (Q7).
* Neutral, because OTLP and Prometheus export are deferred, though the model
  allows them.
* Good, because (*record pass 2*) the move put the CSSA packages under gates
  that already run, the boundary check, the fleet CI legs and the race job,
  so the PLAN adds tests, not jobs (Y1, Y3, Y4).
* Bad, because (*record pass 2*) MagicTools' steps 2 and 3 wait for a record
  that does not exist yet (S4) and for the owner's ruling on 0044's F5, and
  the duckduckgo pilot is held, so no server but MagicTools adopts CSSA under
  this record's PLAN, and the last cutover is not reached by it (Y5, Y8).
* Bad, because (*record pass 3*) steps 2 and 3 now also wait for 0044's P5
  and P6, and through P5 for go-mcp-lib's `v0.2.0` record, which is not yet
  written (K1); 0025's live defects that this record absorbed (B6, F1–F5)
  stay live until then (J1).
* Good, because (*record pass 3*) MagicTools' own legacy transports, the UDP
  server, the ring slog handler and the mmap ring, go at step 3 instead of
  waiting for every sub-server (Y10), and tests cannot reach the live
  service's socket, pipe or cache (K3).
* Neutral, because (*record pass 3*) the legacy that faces sub-servers,
  `MCP_LOG_FILE`, `ORCHESTRATOR_LOG_LEVEL`, `RegisterTool` and Q28's legacy
  variables, stays through this PLAN (Y10).

### Confirmation

* Every decided row is a test, first seen to fail on a planted defect.
* Fuzzing: `FuzzCSSAFrame`, `FuzzRecord`, `FuzzManifest`, `FuzzCatalog`.
* `testing/slogtest` runs over `logs.Handler`. The race detector runs on
  `cssa`, `collect`, `query`, and the internal `export` and `ring` packages.
* A record and replay harness in `cssatest` checks these invariants under
  fault injection (0038 C7):
  * sequences increase monotonically per instance and channel;
  * histogram bucket counts sum to `count`;
  * no record is accepted without its descriptor;
  * cursors are monotonic within their ring, one ring per source and
    channel, across instance boundaries, because a cursor names a ring
    position and never a `seq` (full review F1).
* ~~A cross-repository CI job validates each adopted server's catalog against
  the released schema.~~ *Record pass 2 (row Y4):* MagicTools' catalog is
  validated in this tree; each other adopter's validation belongs to its own
  adoption record, and this PLAN builds no cross-repository job.
* Native qualification runs on darwin/arm64, linux/amd64, and windows/amd64.
  *(Record pass 2, row Y4: through the existing `go` and `go-native` jobs and
  `make race`, which already run `./...` in `fleet/`; no new job.)*
* `accepted` requires:
  * Q1–Q12 ruled, each as a state-table row (done 2026-12-12);
  * a focused cryptographic review of the Appendix A.9 delta, including the
    profile selection and the control role, with its findings folded (done
    2026-12-12: K1–K17, More Information);
  * a delta-only re-check of this record against a fixed question list
    (done 2026-12-12; its findings, rulings Q13–Q20 and eleven follow-ups
    are folded, More Information). Rulings Q3, Q13, Q15, Q16, Q18 and Q20
    are now carried by 0047 (rows U1–U6 there);
  * a confirming delta re-check of that fold, the second and last delta
    pass (done 2026-12-12: failed. The owner split log-level control into
    0047 and the rest is folded here, More Information);
  * a fresh full review of this record as split, with its findings folded
    (done: reviewed 2026-12-12, the blocker F1 and the should-fix findings
    F2–F24 folded 2026-12-13 with the owner's rulings Q23–Q27; the notes
    F25–F39 are follow-ups for the next review, More Information);
  * one confirmation limited to the fold of the second delta check: that
    check failed on four narrow defects, and on 2026-12-13 the owner
    authorised this one confirmation, beyond the two-pass budget;
  * Appendix A.9 changed after its cryptographic review in one line only, a
    citation: "as A.6 and 0044 section 7" became "as 0044 section 9 and A.6
    step 2" (owner ruling, 2026-12-13). The construction, transcript, flow and
    vectors are byte-identical, checked by script;
  * every open row ruled by the owner: none remains (W15 is ruled by Q22,
    S18 was ruled on 2026-12-12, the gap-fill follow-ups are rows by ruling
    Q21, and OQ1–OQ5 are rows Q23–Q27). **Amended 2026-12-13:** row Q29
    is open. **Amended again 2026-12-13 (record pass 2 of 0048):** Q29 is
    ruled; no row is open. **Amended 2026-12-15 (this record's pass 2):**
    row J1 is open. **Amended 2026-12-15 (record pass 3):** J1 is ruled;
    no row is open. **Amended 2026-12-22 (record pass 22):** row A27 is
    open, and record pass 22 is pending re-approval until it is ruled. **Amended 2026-12-22 (record pass 23):** A27 is
    decided (owner ruling, verbatim: "Accept all seven (Recommended)"), A28 and A29 are added, decided, and no row is
    open; record pass 22's pending re-approval ends with this pass (see its amendment). **Amended 2026-12-22 (record
    pass 25):** ~~rows P11, P12 and D18 are open, and record pass 25 is pending re-approval until they are ruled; P2's
    `TestAdaptivePressurePolicy` is not built before then.~~ *Same day:* the owner ruled P11 and P12 ("75% high water,
    recover below 50% (Recommended)") and D18 ("Default session only (Recommended)"); no row is open. Rows whose check
    another record's change runs say
    "verified by" that record: Y5 by the S4 record (~~not yet written~~ *2026-12-17:* [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md), `proposed`); O2,
    J2 and J1's Phases 6 to 8 by 0025's PLAN.

## Pros and Cons of the Options

### A — OpenTelemetry-aligned CSSA profile in `fleet/cssa`

* Good, because it meets the JSON-RPC requirement with one engine and a small
  dependency closure.
* Good, because its semantics map to OTLP and Prometheus later, without a
  rewrite.
* Neutral, because the fleet owns validation, pressure, and adapters itself.
* Bad, because it is the most code to write and qualify.

### B — Full OpenTelemetry SDK, OTLP and Collector everywhere

* Good, because it is mature and interoperable.
* Bad, because it brings large dependencies and an operational footprint
  into every server. OTLP is not the requested JSON-RPC protocol, and
  dashboard state still needs a contract.

### C — Standardize the existing snapshot maps

* Good, because it is the smallest first change.
* Bad, because it keeps the unit, type, and temporality ambiguity, the UI
  coupling, and the duplicated collectors that 0038 documents.

### D — Prometheus scraping plus a separate log transport

* Good, because it gives mature metric querying.
* Bad, because it creates two primary planes and no common state or
  dashboard transport.

## Appendix A — Normative contracts

These tables are the definition that the generator and the golden test (S8)
are held to. Members are lowerCamelCase. "req" means required. The
log-level DTOs, the `cssa.control.audit` event and the log-level tool members
are in 0047's Appendix A, held to the same golden test.

### A.1 Identifiers and values

| Name | Rule |
| :--- | :--- |
| `instanceId`, `sessionId`, generation (the receiver generation), `credentialId`, Windows endpoint nonce | `^[0-9a-f]{32}$` (128 bits, `crypto/rand`) |
| `traceFlags` | `^[0-9a-f]{2}$` (W3C Trace Context) |
| Request ID | Non-empty string, ≤ 64 bytes |
| Ring position | JSON integer `0…9007199254740991`, assigned by the ring's writer at append, strictly increasing, never reset within a receiver generation (section 9) |
| Cursor | Opaque to callers: base64url of `<generation>.<ring>.<position>`, ≤ 128 bytes (full review F1) |
| `sentAt` | RFC 3339 UTC, the producer's clock when the frame was written; re-stamped on every send, replays included (full review F3) |
| `traceId` / `spanId` | `^[0-9a-f]{32}$` / `^[0-9a-f]{16}$`, not all zeros (W3C Trace Context) |
| `seq`, `revision`, integer values | JSON integer `0…9007199254740991` (signed descriptors: `±`) |
| Doubles | Finite JSON numbers |
| `time`, `startTime`, `expiresAt` | RFC 3339 UTC, up to nanoseconds, `Z` suffix |
| `serviceName`, `scope.name` | `^[a-z0-9][a-z0-9._-]{0,63}$` |
| `serviceVersion`, `scope.version` | ≤ 64 bytes (full review F13) |
| Descriptor `id`, metric `name`, event `name` | `^[a-z][a-z0-9_.]{0,127}$` (event `name`: full review F13) |
| Attribute key | Metric, span and state records: `^[a-z][a-z0-9_.]{0,63}$`. Log records: any UTF-8 string of 1–64 bytes, and groups nest as objects to depth 4. Event records carry no attributes (row S18). At most 32 leaf attributes per record; string values ≤ 256 bytes |
| Dimension | A name from the descriptor's allowlist; at most 8 per descriptor |
| `entity` | ≤ 128 bytes, printable UTF-8 |
| Log `body` | Cut so the encoded record is ≤ 16 KiB; `truncated` and `originalLength` when cut |
| Credential secret (producer, reader and control) | 32 bytes, transported as `base64.RawURLEncoding.Strict()` (43 characters), held in a self-redacting type (0044). Always paired with its `credentialId` |
| Gauge or point `status` | `unavailable` or `lower_bound`; with `reason` ∈ `unsupported_os`, `collector_error`, `not_ready`, `window_budget`, `overflow_bucket` |

### A.2 Record

Two DTOs share these members (full review F17; row W12). The **wire
record** (Go `cssa.Record`) is what a producer sends and
what `Emit` takes: the table below, and nothing else, so
`RejectUnknownMembers` refuses a stored member on `cssa.export` and
`cssa.logs.append` alike. The **stored record** (`query.StoredRecord`) is
what every read returns: the wire record plus the stored members listed
after the table.

| Member | Type | Rule |
| :--- | :--- | :--- |
| `seq` | int | req on the wire record; absent only on a stored captured stderr line (section 5) |
| `time` | timestamp | req, except on a log record whose slog `Record.Time` is zero, where it is absent (full review F15) |
| `scope` | `{name, version}` | req |
| `kind` | enum `log`, `event`, `metric`, `span`, `state` | req |
| `traceId`, `spanId`, `parentSpanId`, `traceFlags` | hex | optional; `spanId` requires `traceId`; `traceFlags` requires `traceId` |
| `sessionId`, `operationId` | string ≤ 128 bytes | optional |
| `attributes` | map | optional, bounded per A.1; never with `kind = event` (row S18) |
| `log` | `{severityNumber 1–24, severityText ≤ 16, body, eventName? ≤ 128, error? {type ≤ 128, message ≤ 2 KiB}, truncated?, originalLength?, droppedAttributes?}` | exactly when `kind = log`; `droppedAttributes` is an integer ≥ 1, the number of attributes the deny list, the 32-attribute cap, or the last bounding step dropped (section 5; full review F11), present only when one was dropped |
| `event` | `{name, payload}` (payload validated against the catalog's event schema) | exactly when `kind = event` |
| `metric` | `{descriptorId, attributes?, startTime? (sum, histogram), gauge? {value?, status?, reason?} \| sum {value} \| histogram {count, sum?, bounds[], bucketCounts[], min?, max?, exemplars[≤4]}}` | exactly when `kind = metric` |
| `span` | `{name, spanKind (internal, server, client), start, end, durationSeconds, status (unset, ok, error), statusMessage? ≤ 256}` | exactly when `kind = span`; `traceId` and `spanId` required; `time` = `end`; `statusMessage` only with `error` |
| `state` | `{entity, schemaId, revision, payload \| null, tombstone?, expiresAt}` | exactly when `kind = state` |

The batch envelope is `source` (`{serviceName, serviceVersion ≤ 64, instanceId}`)
plus `sentAt` and `records` (1–256, and at most the frame minus the 4 KiB
envelope reserve, whichever limit is reached first).

**Stored members** (re-check Q-E). The collector adds these to every record
it stores, and every read returns them; a producer never sends them (row
W12): `managedServer` (from its credential table), `instanceId` (the one
bound at the delivering session's hello, section 7; on a captured stderr
line, present only once the child's hello has bound one, section 5),
`childGeneration` (on a captured stderr line only: the spawn's child
generation, section 5), `observedTime` (the receive time), `channel`
(`default` or `logs`), `position` (the ring position, section 9; full
review F1), and `skewed: true` when the batch's `sentAt` was off by more
than 5 s (section 8). A local engine's reads return `channel` and `position`
for its own rings. An event cannot be
over the 16 KiB bound: its schema is bounded by construction (section 5;
row S17), and it carries no attributes (owner ruling, 2026-12-12; row S18).

### A.3 Descriptor and shared vocabulary

A descriptor is `{id, name, description ≤ 512, instrument (gauge, sum,
histogram), unit (UCUM), valueType (int, double), monotonic?, temporality
(cumulative), dimensions [{name, values?}] ≤ 8, owner, buckets?}`.

The v1 template catalog (`cssa/metric`), each with its counting moment and
reset boundary documented in code and pinned by tests:

| Family | Instrument / unit | Dimensions |
| :--- | :--- | :--- |
| `process.memory.heap_alloc`, ~~`process.memory.resident`~~ `runtime.go.memory.used` (*record pass 20, 2026-12-22, row C6*) | gauge / `By` | — |
| `runtime.go.goroutines`; `runtime.go.gc.collections` | gauge / `1`; sum / `1` | — |
| `process.cpu.time`; `host.cpu.utilization` | sum / `s`; gauge / `1` | — |
| `rpc.server.requests`; `rpc.server.duration` | sum / `1`; histogram / `s` | `tool`, `outcome` |
| `rpc.client.requests`; `rpc.client.duration` | sum / `1`; histogram / `s` | `server`, `tool`, `outcome`, `attempt` |
| `cache.requests` | sum / `1` | `cache`, `result` |
| `storage.operations`; `storage.operation.duration`; `storage.size` | sum / `1`; histogram / `s`; gauge / `By` | `operation`, `backend`, `area` |
| `llm.requests`; `llm.request.duration`; `llm.tokens` | sum / `1`; histogram / `s`; sum / `{token}` | `provider`, `model`, `tier`, `outcome`; tokens add `direction`, `provenance` |
| `workflow.stage.duration`; `workflow.stage.completions` | histogram / `s`; sum / `1` | `stage`, `outcome` |
| `search.provider.attempts`; `search.results` | sum / `1`; histogram / `1` | `provider`, `type`, `outcome` |
| `artifact.transfer.bytes`; `artifact.transfer.duration` | sum / `By`; histogram / `s` | `operation`, `outcome`, `class` |
| `cssa.records`, `cssa.bytes`, `cssa.queue.depth`, `cssa.reader.gaps`, `cssa.log.records`, `cssa.late_samples` | sums / `1` or `By`; gauge / `1` | `stage`, `kind`, `reason`, `severity` |

Declared state schemas in v1: `workflow.stage`, `peer.connection`,
`provider.availability`, `storage.index_status`. Each is a closed object with
enum statuses, never formatted strings.

### A.4 Wire DTOs

| Type | Members |
| :--- | :--- |
| `HelloParams` | `protocols` = [`cssa/1`], `profiles`: exactly one element, `default` or `logs`, enforced by the schema (any other offer closes the connection, the same for every credential; a reader or control credential offering `logs` is not usable, A.9), `encodings` = [`identity`], `credentialId`, `clientNonce` (64 hex), `schemaHash` (64 hex); producers send both `instanceId` and `expectedIntervalSeconds` (2–30), readers and control sessions neither (A.9). No `role`: the credential carries it |
| `HelloResult` / `AuthParams` | As in 0044 A.6, with CSSA labels (A.9); `profiles` always equals the offer |
| `AuthResult` | `sessionId`; `generation`; `limits {maxFrameBytes, maxBatchRecords, maxRecordBytes, dedupWindowRecords, maxOutboxRecords, maxOutboxBytes, heartbeatSeconds}`. `heartbeatSeconds` echoes the accepted `expectedIntervalSeconds` on a producer **default** session, and is 0 on a producer log session and on reader and control sessions (full review F4). Every limit binds the session: the producer closes batches at `maxBatchRecords` and the frame (section 8), keeps records within `maxRecordBytes`, keeps its outbox within `dedupWindowRecords`, `maxOutboxRecords` and `maxOutboxBytes`, and heartbeats at `heartbeatSeconds` when it is not 0, never on a session where it is 0; the collector refuses a batch or record over its limit with 3008 (W5) |
| `CatalogPutParams` / `Result` | `{descriptors[], eventSchemas[], stateSchemas[], manifests[]}` (each ≤ 64 KiB; total ≤ the frame minus the reserve) → `{catalogHash}`; conflict error data names the ID. *Record pass 9 (Q30):* each `eventSchemas[]` and `stateSchemas[]` entry is `{id, schema}`: the event or state name and its 2020-12 document in the catalog dialect (section 3), checked by `ParseSchema` (rows S13, S17, S23); an error's `path` is the JSON pointer into that document |
| `ExportParams` / `Result` | `{catalogHash, source, sentAt, records[], gaps?}`, `records` being wire records (A.2) → `{generation, accepted [[from, to]…], duplicates [[from, to]…], rejected [{seq, reason, retryable}] ≤ 256, cursor, durability: "volatile"}`. `cursor` is the collector's ring cursor after this batch, for diagnostics only; the producer never reads with it |
| `gaps` (export and log append) | `[{from, to, reason (superseded, shed)}]`, at most 64 entries: ranges of this channel's `seq` that the producer assigned and will never send, each reported once, in the next batch after the loss (section 8; W13). The bound every range lies below, the ranges that are 3005, overlaps with numbers already accepted, repeated reports and re-labelled `unknown` ranges follow section 8, "Gap report edges" (W17) |
| `HeartbeatParams` | `{instanceId, seqHighWater, sentAt}` (notification) |
| `SnapshotGetParams` / `Result` | `{sources?[], kinds?[]}` → `{snapshotId, generation, watermark, asOf, freshness [{source, lastSeen, status (live, stale, stopped, unavailable, not_adopted)}], missingSources[], state[], latest[]}`. *Record pass 36, 2026-12-24 (row S35):* `state[]` and `latest[]` are A.2 stored records, the newest of each entity and series as its source's stores keep them |
| `RecordsReadParams` / `Result` | `{cursor?, source, channel (default, logs), kinds?, severityMin?, limit 1–500}` → `{records[], nextCursor, gaps [{instanceId, from, to, reason (superseded, shed, rejected, evicted, unknown)}]}`. One read names one ring (full review F1, F19; R12, R13): with no cursor it starts at the oldest retained record of that ring; a cursor whose ring is not the named `source` and `channel` is 3005. `kinds` (`event`, `metric`, `span`, `state`) applies to the default channel and `severityMin` to the logs channel; either on the other channel is 3005. `records` are stored records (A.2); `gaps` are in `(instanceId, seq)` terms, one entry per instance. An expired cursor, a generation change, a corrupt record, a newer format and a missing ring are errors 3011–3014 and 3010, never result flags |
| `SeriesReadParams` / `Result` | `{source, descriptorId \| derived, transform (value, rate, increase, quantile), quantile?, windowSeconds 10–86400, groupBy?[], filters?{}}`, with exactly one of `descriptorId` and `derived` (a derived-series ID from a manifest, A.6; full review F19) → `{series [{dimensions, points [{time, value \| status, reason?}]}], insufficientData?}`. *Record pass 30, 2026-12-24 (row S11; owner ruling, verbatim: "All three as recommended (Recommended)"):* `source` may be `*`, which reads one descriptor's series across every source that registered it, `descriptorId` only (`derived` with `*` is 3005). With `*`, each `series[]` element also carries `descriptorHash` and `sources[]` (the sources merged into it), series of one hash group with equal dimensions are merged, and the result carries `notMerged: true` when the sources' hashes differ, the groups then returned side by side, never combined. A named source returns neither member. The change is a new `schemaHash` (row S8). *Record pass 31, 2026-12-24 (row S11; owner ruling, verbatim: "All as recommended (Recommended)"):* with `*`, `transform` `value` over a group of more than one series is 3005 unless `groupBy` separates them; `rate`, `increase` and `quantile` merge. Each source counts its current instance. No member changes, so the schema hash is record pass 30's |
| `SubscribeParams` / `Result` | `{sources?[], kinds?[]}` → `{subscriptionId}`; `UnsubscribeParams {subscriptionId}` → `{}`; an unknown ID is 3010 |
| `ChangedParams` | `{subscriptionId, watermark, resnapshot?}` (notification); `resnapshot: true` tells a lagging reader to take a new snapshot |
| `ClosingParams` | `{reason (superseded, revoked, shutdown, idle), retryAfterMs?}` (notification, collector to any session, sent just before the collector closes it; *Record pass 35, 2026-12-24 (owner ruling, verbatim: "Add 'idle' to the wire now (Recommended)"; the option read: "Add an 'idle' closing reason to the wire schema and send it before closing; the schema hash changes before any release, so no compatibility cost yet. A row amendment, a test and a plant."):* `idle` added, so the schema bundle and its hash change before CSSA's first release) |
| `LogsAppendParams` / `Result` | `{sentAt, firstSeq, scopes [{name, version}] ≤ 32, records [LogEntry] 0–256, gaps?}` → as `ExportResult`. `records` may be empty only when `gaps` is present (a gaps-only append, row W15); both empty is 3005 `invalid_record`. The batch is ≤ 64 KiB encoded |
| `LogEntry` | `scope` (index into `scopes`) req; `time?` (absent when the slog time is zero, full review F15); `severityNumber` req; `severityText?`; `body` req; `attributes?` (nested groups, A.1); `traceId?`, `spanId?`, `parentSpanId?`, `traceFlags?`; `sessionId?`, `operationId?` ≤ 128 bytes (full review F16; W16); `eventName?` ≤ 128; `error?`; `truncated?`, `originalLength?`, `droppedAttributes?`. The collector adds the stored members (A.2) when it stores the record; on the wire none is sent |
| `LogsSetLevelParams` / `Result` (collector → producer) | Defined in 0047 Appendix A.2, held to this record's golden test (S8) |
| `SetLevelParams` / `Result` (control → collector) | Defined in 0047 Appendix A.1, held to this record's golden test (S8) |

### A.5 Error catalog

| Code | Name | Meaning |
| :--- | :--- | :--- |
| 3001 | `busy` | Admission or reconnect storm; or the audit of a dial, restore or configured change could not be written to the fleet log file by the fleet-log sink's own write deadline, or a log-level target was still held by another request at the end of the lock wait; in both cases nothing is relayed and the dial table is unchanged (0047 sections 7 and 10); `retryAfterMs` |
| 3002 | `schema_mismatch` | `schemaHash` not supported |
| 3003 | `unknown_descriptor` | A record references an unregistered descriptor |
| 3004 | `conflict` | Descriptor or catalog conflict; or an agent dial or agent restore against a dashboard dial in force, which takes precedence (0047 section 7) |
| 3005 | `invalid_record` | Validation failure (field path in `data`); or a level or TTL that 0047's rules refuse, a dial target of `*`, or a malformed level request (0047 sections 3–6) |
| 3006 | `too_old` | Below the dedup low watermark |
| 3007 | `cardinality` | Series or entity cap exceeded |
| 3008 | `too_large` | Batch or record over its limit inside a well-formed frame; a frame over the ceiling is closed instead (W1) |
| 3009 | `forbidden` | Method, or record kind, outside the session's role or profile |
| 3010 | `unavailable` | Source, cursor or subscription unavailable (uniform): an unknown or unreachable source, a missing ring, or an unknown subscription ID; and, for log-level control (0047 Appendix A.5), an unknown target; a managed server not yet cut over, not running, or with no live log session; a relay that failed after the audit; or a producer that reported a floor other than the one relayed (0047 section 9); *(0047's record pass 9, 2026-12-19, owner ruling U49, "3010 unavailable (Recommended)":)* or a producer's reply that fits neither 0047 A.2 nor this A.5 (a malformed reply, 0047 row V60), which the audit's `replyKind: malformed` tells from a mismatched floor and from a lost relay; *record pass 8:* and, by 0047's record pass 5, every managed sub-server on a secondary instance, and `cssa.control.setLevel` at a `collect` whose host supplied no function |
| 3011 | `cursor_expired` | Overwritten cursor |
| 3012 | `generation_changed` | Collector restarted since the cursor |
| 3013 | `corrupt_record` | A ring record failed its checksum; the read resumes after it |
| 3014 | `unsupported` | A record or cursor of a newer format |

`data` is `{reason, path?, retryAfterMs?, retryable?}`. It never contains
record bodies, credentials, or raw input.

### A.6 Manifest

| Member | Rule |
| :--- | :--- |
| `dashboardId`, `title` | `^[a-z][a-z0-9-]{0,63}$`; ≤ 128 bytes |
| `panels` | 1–24, each `{id, title ≤ 128, description? ≤ 512, view, query}` |
| `view` | `timeseries`, `stat`, `histogram`, `stateTable`, `logs` |
| `query` (union by view) | `timeseries`/`stat`: `{metric \| derived, transform (value, rate, increase), windowSeconds, groupBy?, filters?}`; `histogram`: `{metric, quantiles? ≤ 5, windowSeconds}`; `stateTable`: `{schemaId, columns ≤ 12, limit ≤ 200}`; `logs`: `{severityMin, limit ≤ 200}` |
| `derived` | `{id, expression: ratio \| errorRate \| availability, numerator, denominator}` over declared descriptors only; semantics in A.8 |
| Forbidden | Scripts, templates, SQL, PromQL, URLs, HTML, other sources' identifiers |

### A.7 Go types

Added by the fold (review R8). Every type is in package `cssa` unless named.
Field names are Go-exported forms of the wire members.

| Type | Definition |
| :--- | :--- |
| `Options` | `Namespace string` (req); `Service Source` (req); `Root string` (default `<UserCacheDir>/<Namespace>/cssa`); ~~`Exporter *ExporterOptions` (nil = local only);~~ (*record pass 24, 2026-12-22:* no `Exporter` member; an engine is local only until `export.New` attaches an exporter, the row below) `Sizes Sizes` (zero value = the section 9 defaults); `Redact *redact.Policy` (nil = the fleet default); `Sinks []Sink`; `Manifests ManifestValidator`; `Clock Clock` (nil = the real clock; the fake clock seam of 0038 C7); `CloseTimeout time.Duration` (default 5 s); `Logger *slog.Logger` for CSSA's own emergency diagnostics (nil = sanitized stderr) |
| `ExporterOptions` | `Endpoint string`; `Credential Credential`; `ExpectedInterval time.Duration` (2–30 s, default 10 s); `Logs *LogExportOptions` (nil = no log session; full review F19) |
| `export.New` | *Record pass 24, 2026-12-22 (owner ruling, verbatim: "Public cssa/export package (Recommended)"; section 2, row X5):* package `fleet/cssa/export`, `func New(e *cssa.Engine, o *cssa.ExporterOptions) (*Exporter, error)`: builds the producer exporter of section 8 for `e` from `o` (typically `cssa.ExporterOptionsFromEnv`'s) and attaches it through `AttachExporter`; it uses the engine's `Options.Clock`. A nil engine or nil options is `ErrInvalid`; a second exporter on one engine is `ErrConflict`; an engine whose `Shutdown` has begun is `ErrClosed` *Record pass 26, 2026-12-23 (owner ruling, verbatim: "export.New registers it (Recommended)"; row P13):* `New` registers the `cssa.policy.changed` event schema in the engine's catalog before it attaches; another document under that name is `ErrConflict`, and nothing is attached. |
| `(*Engine).AttachExporter(core.Key, core.Exporter[Record]) error` | *Record pass 24, 2026-12-22 (the same ruling):* gated as `Stores`, `AddCollector` and `Catalog` are (a Key that is not valid attaches nothing and returns `ErrInvalid`). The engine hands every admitted record to the attached exporter after its sinks, never blocking (row D9); starts it at `Run`, or at once when `Run` is already active; drains it at section 12's step 3; and reports its state and last success in `Health.Upstream` and `Health.LastExportSuccess`. `core.Exporter` holds no `cssa` type (row X5) |
| `(*Engine).OpenIngress(core.Key, string) (*Ingress, error)` | *Record pass 30, 2026-12-24 (owner ruling, verbatim: "Gated ingress method in cssa (Recommended)"; row S31):* `func (e *Engine) OpenIngress(k core.Key, managed string) (*Ingress, error)`, gated as `AttachExporter` is: a Key that is not valid, or an empty `managed`, opens nothing and returns `ErrInvalid`; a second open for one managed server while the first is open is `ErrConflict`; once `Shutdown` has begun, `ErrClosed`. The collector opens one per managed server, and it holds that source's catalog and stores across its sessions and instances. *Record pass 31, 2026-12-24 (rows S31 and D26):* a `managed` of `*`, or one over 128 bytes, is `ErrInvalid`; after `Close` the source's stores are kept 1 h, and an open within the hour reattaches them |
| `Ingress` | *Record pass 30 (row S31):* `PutCatalog(ctx context.Context, c Catalog) error` (`Register`'s steps against this source's catalog, with S22's pattern-less documents; `Register`'s errors); `Check(r Record) (Checked, error)` (`Emit`'s `validate` and redaction; an `*Error` with `Code` 3003, 3005 or 3008); `Store(c Checked, s Stamp) error` (`ingest`'s tail into this source's stores; 3005 by S21, or 3007); `Close() error`. A zero `Ingress`, or one after `Close`, returns `ErrInvalid`; after `Shutdown` has begun, `ErrClosed`. *Record pass 31, 2026-12-24 (rows S31, S32, S33 and D26):* ~~`PutCatalog(ctx context.Context, c Catalog) error`~~ `PutCatalog(ctx context.Context, instanceID string, c Catalog) error` (D26: a changed hash from another instance replaces the descriptor); `Store` also returns 3008 (R14), and refuses with `ErrInvalid` a `Checked` from another `Ingress` or one given to `Store` before (S33); `Stores(k core.Key) *core.Stores` (S32; nil for a Key that is not valid). `PutCatalog`, `Check` and `Store` return `ErrClosed` from `Shutdown`'s step 2, as `Emit` does, not from its start (S31). An `Ingress` is safe for concurrent use |
| `Checked` | *Record pass 30 (row S31):* opaque, a record that passed `Check`, redacted; `Hash() [32]byte`, D15's content hash (after ingress redaction, before stamping). A zero `Checked` given to `Store` stores nothing and returns `ErrInvalid`. *Record pass 31, 2026-12-24 (row S33):* it carries the `Ingress` that made it and one use mark its copies share; another `Ingress`'s `Store`, or a second `Store`, refuses it with `ErrInvalid` |
| `Stamp` | *Record pass 30 (row S31):* `Channel string` (`default` or `logs`); `InstanceID string`; `Seq uint64`; `Observed time.Time`; `Skewed bool`: the collector's stored members of A.2 for one record |
| `LogExportOptions` | `InitialFloor slog.Level`, the admission floor the producer starts at, from `MCP_CSSA_LOG_LEVEL` (section 6). *Record pass 25, 2026-12-22 (row P10):* applied by 0047's LV1, as the configured floor in `core.AdmissionFloor`; read and not applied before it, and no CSSA tag precedes LV1 |
| `Credential` | `ID string`; `Secret` (self-redacting; `String` and `LogValue` print `[REDACTED]`). `ParseCredential(s string) (Credential, error)` reads `<id>.<secret>`; `CredentialFromEnv() (Credential, bool, error)` reads `MCP_CSSA_CREDENTIAL`, unsets it, and reports whether it was present |
| `ExporterOptionsFromEnv` | `func ExporterOptionsFromEnv() (*ExporterOptions, bool, error)`: reads `MCP_CSSA_ENDPOINT`, reads the credential through `CredentialFromEnv` (so it is unset), and sets `Logs` when `MCP_CSSA_LOG_LEVEL` is present, its floor mapped per section 6 (a present value that is not a level name means `INFO`, with one warning; a missing one with `MCP_CSSA_ENDPOINT` present leaves `Logs` nil, with one warning); reports false, with no warning, when neither the endpoint nor the credential is present; a host's `main` calls it explicitly (section 2; full review F19) |
| `Source` | `ServiceName`, `ServiceVersion`, `InstanceID string` (`InstanceID` is set by `New`; a caller value is rejected) |
| `Scope` | `Name`, `Version string` |
| `DescriptorID`, `SchemaID`, `ManifestID` | `string` types validated per A.1 |
| `Attribute` | `struct{ Key string; Value Value }`; constructors `String`, `Bool`, `Int64`, `Float64`, and `Group(key string, attrs ...Attribute)` (logs only). Never on an event record (row S18) |
| `Value` | A tagged scalar with `Kind() ValueKind` (`KindString`, `KindBool`, `KindInt64`, `KindFloat64`, `KindGroup`) |
| `Record` | The A.2 wire record, with no stored member: common members plus exactly one of `Log *LogBody`, `Event *EventBody`, `Metric *MetricBody`, `Span *SpanBody`, `State *StateBody`. With `Event` set, `Attributes` must be empty: `Emit` returns `ErrInvalid` otherwise (row S18) |
| `Catalog` | `Descriptors []Descriptor`; `EventSchemas`, `StateSchemas []Schema`; `Manifests []json.RawMessage`, validated by `dashboard` through the `ManifestValidator` interface, set in `Options.Manifests` (nil rejects any manifest) |
| `ManifestValidator` | `interface{ Validate(raw json.RawMessage, c *Catalog) error }`; `dashboard.Validator()` returns the fleet implementation. *Record pass 13, 2026-12-20 (CS1 pass 3 integration; no decided row changes):* `Register` hands the validator a copy of the source's catalog merged with the fleet templates (A.3), which a source uses without declaring them, so the validator resolves a reference in what it is given and nowhere else; the code takes `jsontext.Value` for `raw` |
| `Schema` | The restricted profile of section 3: `ID SchemaID`; `Fields []Field`; `Field{Name string; Type FieldType; Required bool; MaxLength int; Enum []string; Min, Max *float64; Items FieldType}` (*record pass 8, pending re-approval:* and `Pattern string`, set only on a `FieldString` field, row S13). `FieldType` is the closed enumeration `FieldString`, `FieldBool`, `FieldInt`, `FieldDouble`, `FieldEnum`, `FieldTimestamp`, `FieldArray`; `Items` is set exactly when `Type` is `FieldArray` and names a scalar type, never `FieldArray`. There is no object type, so a payload has no nested objects (full review F13). *Record pass 9, 2026-12-19 (owner rulings Q30, Q31; pending re-approval): the definition above is superseded.* `Schema` is `{ID SchemaID; Document json.RawMessage}`: the event or state name (A.1's descriptor-ID pattern, as before) and its JSON Schema 2020-12 document in the catalog dialect (section 3). `func ParseSchema(id SchemaID, doc []byte) (Schema, error)` checks the dialect, row S23's union rules and row S17's bound, and returns an `*Error` with `Code` 3005 whose message names the JSON pointer; `Catalog` and `catalog.put` call it. The parsed and resolved forms live in `cssa/internal/schema`, so no exported type names jsonschema-go. `Field`, `FieldType` and their constants are not built |
| `Sink` | `interface{ Name() string; Write(context.Context, []Record) error; Close(context.Context) error }`; each sink runs on its own bounded worker |
| `Clock` | `interface{ Now() time.Time; NewTimer(time.Duration) Timer }` |
| `Health` | `Queues map[string]QueueHealth`; `Dropped map[string]int64` (by kind and severity); `Upstream UpstreamState` (`disabled`, `connecting`, `live`, `unavailable`); `LastExportSuccess time.Time`; `Generation string` |
| `Code` | `type Code int` with constants for 3001–3014; `*Error{Op string; Code Code; Err error}` implements `Error` and `Unwrap` |
| `query.SnapshotQuery` / `query.Snapshot` | The `SnapshotGetParams` and `SnapshotGetResult` members of A.4 |
| `query.Cursor` | `string`, opaque (A.1) |
| `query.RecordsQuery` | The `RecordsReadParams` members of A.4: `Cursor Cursor` (empty = the oldest retained record); `Source string` (empty = the engine's own source, locally only); `Channel string` (`default` or `logs`); `Kinds []string`; `SeverityMin int`; `Limit int` (full review F19) |
| `query.StoredRecord` | The A.2 stored record: `cssa.Record` plus `ManagedServer`, `InstanceID`, `ChildGeneration`, `ObservedTime`, `Channel`, `Position`, `Skewed` (full review F17; delta check D-5). *Record pass 13, 2026-12-20 (CS1 pass 3 integration; no decided row changes):* `query.StoredRecord` is an alias of `wire.StoredRecord`, the DTO the S8 golden test holds to A.2, so the stored record has one Go type; `wire` does not import `query`. `cssa.Record` is embedded and encoded inline; ~~`ChildGeneration` is a `uint64`, a JSON integer in A.1's integer range, as the ring stores it~~ *record pass 14, 2026-12-21 (row S8; CS1 review, `wire/dto.go:185` and `types.go:360`; owner ruling "Blockers, seq, real bugs (Recommended)"; under `encoding/json/v2`, whose `omitempty` omits no number, the struck form encoded `childGeneration` on every stored record, a producer's included, so a captured line's generation 0 could not be told from none (the review read it as dropping 0; the red run of `TestStoredRecordOptionalMembers` showed the member present on a producer's record), and the embedded `seq`, always encoded, could not leave a captured stderr line's `seq` absent):* `ChildGeneration *uint64` (`omitzero`), set on a captured stderr line only, so generation 0 is encoded; and `Seq *uint64` (`omitempty`), a stored member that shadows the embedded record's `seq` in JSON (Go's and `encoding/json/v2`'s shallower-field rule), set on every stored record but a captured stderr line, so `StoredRecord.json`'s `seq` is optional and `Record.json`'s stays required. A local engine's reads set `Seq` from the ring header and leave `ChildGeneration` nil |
| `query.Page` | `Records []StoredRecord`; `Next query.Cursor`; `Gaps []Gap{InstanceID string; From, To uint64; Reason string}`, in `(instanceId, seq)` terms (full review F1) |
| `query.SeriesQuery` / `query.SeriesResult` | The `SeriesReadParams` and `SeriesReadResult` members of A.4, `Source` and exactly one of `DescriptorID` and `Derived` included. *Record pass 30, 2026-12-24 (row S11):* `Source` may be `"*"`; `query.Series` gains `DescriptorHash` and `Sources`, and `query.SeriesResult` gains `NotMerged`. *Record pass 31, 2026-12-24 (rows S32 and A36):* `query.NewGatewayReader(k core.Key, sources func() []*core.Stores) Reader`, the gateway's reader over its sources' stores (a Key that is not valid gives nil). `core.Stores` gains `Source` and `Descriptor` (S32), and `LockReady` and `LockErr` (A36). *Record pass 32, 2026-12-24 (row S34):* `Manifests`. *Record pass 33, 2026-12-24 (rows D26 and S11):* `DescriptorAt func(id, hash string) (d any, ok bool)`, a descriptor by the hash a series was stored under |
| `query.SourceStatus` | `ManagedServer string`; `Source cssa.Source`; `Status` (`live`, `stale`, `stopped`, `unavailable`, `not_adopted`); `LastSeen time.Time`; `Skewed bool`, true while the source's latest batch or heartbeat was skewed (section 8; row D14) |
| `logs.HandlerOptions` | `Level slog.Leveler` (default INFO); `AddSource bool`; `ReplaceAttr` is **not** offered, because redaction and reserved-field protection must not be bypassed. *Record pass 25, 2026-12-22 (owner ruling, verbatim: "Floor in logs.Handler"; row P9):* `Level` is the handler's level floor; the handler admits at the quieter of it and the engine's pressure floor (`core.AdmissionFloor`), in `Enabled` and again in `Handle`. No signature changes |
| `metric.Observer` | `ObserveInt64(v int64, attrs ...cssa.Attribute)`; `ObserveFloat64(v float64, attrs ...cssa.Attribute)`; *record pass 13, 2026-12-20 (row C5; owner ruling "ObserveUnavailable, gauges only (Recommended)"):* `ObserveUnavailable(reason string, attrs ...cssa.Attribute)`, on a gauge instrument only, with reason `unsupported_os` or `not_ready`; on a sum or counter, or with another reason, the observation is dropped and counted `invalid` |
| `metric.Registration` | `interface{ Unregister() error }` |
| `runtimemetrics.Register` | *Record pass 13, 2026-12-20 (row C5):* `func Register(e *cssa.Engine) (metric.Registration, error)`: the section 10 sampler as one observable instrument per runtime template on a meter of scope `cssa.runtime`; a second call on one engine returns `ErrConflict`. *Record pass 20, 2026-12-22 (row C7):* five templates; `host.cpu.utilization` is `hostcpu.Register`'s |
| `hostcpu.Register` | *Record pass 20, 2026-12-22 (row C7):* package `runtimemetrics/hostcpu`, `func Register(e *cssa.Engine) (metric.Registration, error)`: one observable gauge for `host.cpu.utilization` on a meter of scope `cssa.runtime`; a nil engine is `ErrInvalid`; a second call on one engine returns `ErrConflict` |
| `cssamcp.Install` | `func Install(s *mcp.Server, e *cssa.Engine) error`: installs the observation middleware in `Server.Observation`; returns go-mcp-lib's error when an observer is already installed (section 13) |
| `cssamcp.Wrap` | `func Wrap(e *cssa.Engine, next mcp.Middleware) mcp.Middleware`: the same middleware, recording into `e`, composed in front of a host's own observer |
| `cssamcp.RegisterInternalLogsTool` | `func RegisterInternalLogsTool(s *mcp.Server, r query.Reader, domain string, opts InternalLogsOptions) error`; ~~`InternalLogsOptions{DefaultSource string}` (empty means the serving process's own source)~~ *record pass 5, 2026-12-15 (row L21):* `InternalLogsOptions{DefaultSource string; MaxLines int; MaxOutputBytes int}` (`DefaultSource` empty means the serving process's own source; `MaxLines` zero means 1000, `MaxOutputBytes` zero means 262,144; a negative value or one above those bounds is a registration error; *record pass 5, floor:* so is a non-zero `MaxOutputBytes` below one 16 KiB record plus the longest truncation line, row L21); input members in A.11 |

*Record pass 11, 2026-12-20 (owner ruling "Fix pass, then the 3 units (Recommended)"; CS1 review's API verdicts).*
The exported names below are kept beyond the table above; nothing else is exported from `cssa` or `redact` but what
the table, section 4 and Appendix A name:

| Name | Kept as |
| :--- | :--- |
| `(*Engine).Descriptor(id DescriptorID) (Descriptor, bool)` | a registered descriptor, templates included, returned as a deep copy |
| `SeverityText(n int) string`; `LevelTraceNumber`, `LevelDebugNumber`, `LevelInfoNumber`, `LevelWarnNumber`, `LevelErrorNumber`, `LevelFatalNumber` | the slog spelling and severity numbers of row L11 |
| `MaxRecordBytes`, `MaxAttributes`, `MaxAttrString`, `MaxAttrKey`, `MaxGroupDepth`, `MaxErrorMessage`, `MaxErrorType`, `MaxSeverityText`, `MaxEventName`, `MaxCorrelation`, `MaxVersion`, `MaxEntity`, `MaxStatePayload`, `MaxStatusMessage`, `MaxDimensions`, `MaxExemplars`, `MaxCatalogItem`, `IJSONMax` | the A.1, A.2 and section 5 bounds, as constants |
| `(*Engine).Source() Source`, `(*Engine).Root() string` | the engine's source, `InstanceID` included, and its root directory |
| `Health.Samples`, `ClosedEmits`, `DiagnosticBypass`, `Redacted`, `DroppedFields`, `Truncated` | counters beside A.7's `Health` members (rows X2, L2, L3) |
| `Num`, `IntNum`, `DoubleNum`, `(Num).Float` | a metric value, integer or double as the descriptor declares |
| `(Value).Str`, `Int64Value`, `Float64Value`, `BoolValue`, `GroupValue`; `Attributes` | the accessors of A.7's `Value`, and the ordered list that encodes as a JSON object |
| `(*Record).Encode`, `DecodeRecord` | the A.2 encoding; `DecodeRecord` refuses an unknown member, a duplicate member and invalid UTF-8 |
| `TemplateBuckets(unit string) []float64` | a copy of a unit class's bucket template (row S6) |
| `redact.Marker`; `(*redact.Policy).String`, `Bounded`, `Rewrites`, `Denied`, `Rules` | the policy section 5 names: marker and bounded replacement (row S19), the enum rule (row S23), the deny list (row L9), and the pass names that each carry a planted secret (row L2) |
| `redact.Default() *Policy` | *Record pass 14, 2026-12-21 (the second CS1 review's A.7 audit; owner ruling "Keep it, list it in A.7 (Recommended)"):* the fleet default policy, which `Options.Redact` nil means and `cssa` builds its engine policy from (`validate.go:61`); kept exported, no code change |
| `(*Engine).Stores(core.Key)`, `(*Engine).AddCollector(core.Key, core.Collector[Record])`, `(*Engine).Catalog(core.Key)` | gated: ~~`core.Key` is an internal type with an unexported field, so no package outside `fleet/cssa` can call them (`TestStoresGateUnforgeable`)~~ *Record pass 12, 2026-12-20 (CS1 pass 3, step A; the pass 2 delta review's blocker C3; the struck claim was false):* the type alone blocked only composite literals, and a generic forger (`func call[K, R any](f func(K) R) R { var k K; return f(k) }`, then `call(e.Stores)`) compiled from outside `fleet/cssa`. `core.Key` is now `struct{ p *byte }` holding a package-private token; only `core.Mint()` returns a valid one, and `Mint` sits in an `internal` package, so only packages under `fleet/cssa` can call it. `Stores` returns nil, `Catalog` returns the zero `Catalog` and `AddCollector` adds nothing and returns nil for a Key that is not valid (a zero Key from a generic forger or reflection). The gate is an API boundary, not a security boundary. `TestStoresGateUnforgeable` builds and runs generic-forger programs outside `fleet/cssa`; plants: `Valid` always true, and each of the three guards removed |

Unexported or moved by the same pass: `Collector` (now `core.Collector`, behind the gate), `DescriptorHash`, `DropKey`,
`KindOf` (now `core.KindName`), `(*Engine).Now`, `InstanceDir` and `Generation` (read through the gated `core.Stores`),
`FleetTemplates` (read through `Descriptor`, a copy) and the bucket slices `DurationBuckets`, `SizeBuckets` and
`CountBuckets`.

*Record pass 13, 2026-12-20 (CS1 pass 3: the three parallel units, `metric`, `runtimemetrics` and `query`; `logs`
and `dashboard`; `wire`, and their integration).* The exported names below are kept beyond the table above and
section 4. A name here records what was built; a behaviour it carries that no row decides is listed as pending in
the PLAN's execution record, not decided here.

| Package | Names |
| :--- | :--- |
| `metric` | `NewMeter(e *cssa.Engine, scope cssa.Scope) *Meter`; `Meter`'s constructors `Int64Counter`, `Float64Counter`, `Int64UpDownCounter`, `Gauge`, `Histogram`, `ObservableCounter`, `ObservableUpDownCounter`, `ObservableGauge` (section 4); the instrument types `Int64Counter`, `Float64Counter`, `Int64UpDownCounter`, `Gauge`, `Histogram`; `(*Int64Counter).Add(ctx, int64, ...cssa.Attribute)`, `(*Float64Counter).Add(ctx, float64, ...cssa.Attribute)`, `(*Int64UpDownCounter).Add(ctx, int64, ...cssa.Attribute)`, `(*Gauge).Record(ctx, cssa.Num, ...cssa.Attribute)`, `(*Histogram).Record(ctx, float64, ...cssa.Attribute)` |
| `runtimemetrics` | `Register` (the row above) |
| `query` | `NewReader`, `Reader` (`Snapshot`, `Records`, `Series`, `Sources`); `Freshness` (A.4's `freshness[]` element), ~~`StateEntry`, `LatestPoint`, `HistogramValue` (A.4's `state[]` and `latest[]` elements)~~ *(record pass 36, row S35: `query.Snapshot`'s `State` and `Latest` are `[]StoredRecord`, A.4's `state[]` and `latest[]`; `StateEntry`, `LatestPoint` and `HistogramValue` leave the API)*, `Series`, `Point` (A.4's series and points); constants `ChannelDefault`, `ChannelLogs`, `StatusLive`, `MaxPageRecords`, `TransformValue`, `TransformRate`, `TransformIncrease`, `TransformQuantile`, `MinWindowSeconds`, `MaxWindowSeconds`; *record pass 31, 2026-12-24 (row S32):* `NewGatewayReader` |
| `logs` | `LevelTrace`, `LevelFatal`; `HandlerOptions{Level, AddSource}`; `Handler` (`Enabled`, `Handle`, `WithAttrs`, `WithGroup`); ~~`NewHandler(e *cssa.Engine, scope string, opts *HandlerOptions) *Handler`; `NewLogger(e *cssa.Engine, scope string, opts *HandlerOptions) *slog.Logger`~~ *record pass 14, 2026-12-21 (row L22; owner ruling "Section 4: typed Scope (Recommended)"):* `NewHandler(e *cssa.Engine, scope cssa.Scope, opts HandlerOptions) *Handler`; `NewLogger(e *cssa.Engine, scope cssa.Scope, opts HandlerOptions) *slog.Logger`, as section 4 gives them |
| `dashboard` | `Validator`, `Parse(raw jsontext.Value, c *cssa.Catalog) (*Manifest, error)`, `Escape(s string) string`; `Manifest`, `Panel`, `SeriesQuery`, `HistogramQuery`, `StateTableQuery`, `LogsQuery`, `Derived`, `Error{Path, Reason}`; constants `MaxPanels`, `MaxDerived`, `MaxTitle`, `MaxDescription`, `MinWindowSeconds`, `MaxWindowSeconds`, `MaxQuantiles`, `MaxColumns`, `MaxRows`, `MaxGroupBy`, `MaxPanelSeries`, `MaxCard`, `MaxFilterValue`, `ViewTimeseries`, `ViewStat`, `ViewHistogram`, `ViewStateTable`, `ViewLogs`, `TransformValue`, `TransformRate`, `TransformIncrease`, `ExprRatio`, `ExprErrorRate`, `ExprAvailability` |
| `wire` | The A.4 DTOs under their A.4 names (`HelloParams`, `HelloResult`, `AuthParams`, `AuthResult`, `Limits`, `CatalogPutParams`, `CatalogPutResult`, `ExportParams`, `Gap`, `SeqRange`, `ExportResult`, `Rejection`, `HeartbeatParams`, `SnapshotGetParams`, `SnapshotGetResult`, `Freshness`, `StoredRecord`, `RecordsReadParams`, `RecordsReadResult`, `ReadGap`, `SeriesReadParams`, `SeriesReadResult`, `Series`, `Point`, `SubscribeParams`, `SubscribeResult`, `UnsubscribeParams`, `UnsubscribeResult`, `ChangedParams`, `ClosingParams`, `LogsAppendParams`, `LogsAppendResult`, `LogEntry`, `ErrorData`); constants `Protocol`, `ProfileDefault`, `ProfileLogs`, `EncodingIdentity`, `SchemaIDBase` and the method names `MethodHello`, `MethodAuth`, `MethodCatalogPut`, `MethodExport`, `MethodHeartbeat`, `MethodSnapshotGet`, `MethodRecordsRead`, `MethodSeriesRead`, `MethodSubscribe`, `MethodUnsubscribe`, `MethodChanged`, `MethodClosing`, `MethodLogsAppend`, `MethodLogsSetLevel`, `MethodControlSetLevel`; `CodeName(cssa.Code) string`, `Canonical([]byte) ([]byte, error)`, `SchemaBundle() ([]byte, error)`, `SchemaHash() (string, error)`, `FleetEventSchemas() ([]cssa.Schema, error)`, `FleetStateSchemas() ([]cssa.Schema, error)`; the A.8 catalog names `EventPolicyChanged`, `EventToolCompleted`, `EventProviderFallback`, `EventProviderCaptcha`, `EventSourceLifecycle`, `EventControlAudit`, `EventSessionSuperseded`, `StateWorkflowStage`, `StatePeerConnection`, `StateProviderAvailability`, `StateStorageIndexStatus`, and their payload types `PolicyChanged`, `ToolCompleted`, `ProviderFallback`, `ProviderCaptcha`, `SourceLifecycle`, `ControlAudit`, `SessionSuperseded`, `WorkflowStage`, `PeerConnection`, `ProviderAvailability`, `StorageIndexStatus` |

### A.8 v1 events, state schemas, and derived series

Added by the fold (review R8). Each payload follows the restricted schema
profile of section 3. "enum" lists every value. *Record pass 9 (Q30):* each
payload below is a committed 2020-12 document in the catalog dialect, a
flat object with no facets: `string ≤ n` is `{"type": "string",
"maxLength": n}`, `enum` a string with `enum`, `int` an integer, `double` a
number, `bool` a boolean, `timestamp` a string with `format: date-time`,
A.1's timestamp pattern and `maxLength` 30; every member is required unless
marked optional. S8 holds each document to this table.

**Events.**

| Name | Payload |
| :--- | :--- |
| `cssa.policy.changed` | `trigger` enum (`high_water`, `recovered`, `reader_lag`); `admissionFloor` enum (`trace`, `debug`, `info`, `warn`, `error`); `exportIntervalSeconds` int 1–30; `shedding` bool |
| `tool.completed` | `tool` string ≤ 128; `outcome` enum (`ok`, `tool_error`, `protocol_error`, `cancelled`); `durationSeconds` double ≥ 0 |
| `provider.fallback` | `provider` string ≤ 64; `fallbackTo` string ≤ 64; `reason` enum (`error`, `timeout`, `rate_limited`, `captcha`, `empty`) |
| `provider.captcha` | `provider` string ≤ 64; `action` enum (`backoff`, `fallback`, `abandoned`) |
| `source.lifecycle` | `managedServer` string ≤ 128; `state` enum (`started`, `stopped`, `respawned`, `exited`); `exitCode` int, optional |
| `cssa.control.audit` | A v1 fleet event, defined with its durability in 0047 section 10 and Appendix A.4 (*record pass 9:* the one v1 event whose document has facets, three of them) |
| `cssa.session.superseded` | `managedServer` string ≤ 128; `profile` enum (`default`, `logs`); `sameInstance` bool. Emitted on every newest-wins close; `sameInstance: false` means two processes share one credential |

**State schemas.**

| Schema | Payload |
| :--- | :--- |
| `workflow.stage` | `workflow` string ≤ 128; `stage` string ≤ 64; `status` enum (`pending`, `running`, `succeeded`, `failed`, `cancelled`); `startedAt` timestamp; `updatedAt` timestamp |
| `peer.connection` | `peer` string ≤ 128; `status` enum (`connecting`, `connected`, `degraded`, `disconnected`); `since` timestamp; `lastError` string ≤ 256, optional |
| `provider.availability` | `provider` string ≤ 64; `status` enum (`available`, `degraded`, `unavailable`, `rate_limited`); `since` timestamp; `retryAt` timestamp, optional |
| `storage.index_status` | `index` string ≤ 128; `status` enum (`ready`, `building`, `stale`, `failed`); `documents` int ≥ 0, optional; `updatedAt` timestamp |

**Derived series.** All are computed over the window's reset-aware
differences, never over raw cumulative values:

* `ratio(n, d)` = Δn / Δd over the window. If Δd is 0, the result is
  "insufficient data".
* `errorRate(requests)` = Δ(requests where `outcome` ∈ {`tool_error`,
  `protocol_error`}) / Δ(requests). `cancelled` counts in neither the
  numerator nor the denominator.
* `availability(requests)` = 1 − `errorRate(requests)`. It is a success
  ratio over calls, not a fraction of time live. A time-live figure comes
  from source status, not from a derived series.
* A derived series names descriptors of the same source, or fleet templates
  whose descriptor hashes match (section 3, "Catalog scope").

### A.9 CSSA delta to the 0044 A.6 handshake

Added by the fold (review R2). Notation, LP, LIST, str, K and HMAC are as in
0044 A.6. Only what differs is stated. HFSC's A.6 is unchanged.

*Record pass 22, 2026-12-22 (owner ruling, verbatim: "One contract; CSSA's A.9 conforms (Recommended)").* A.9 is
CSSA's use of the shared contract in
[0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
Appendix A.6.1. That section defines the extension point, the hello decoding, the pre-lookup refusal, the selection
setting and the client's check, `usable` over the hello and the profile, the auth result, the post-proof refusal and
the shared schema; A.9 does not restate them. The transcript below moves CSSA's three members to the extension point
after `result.serverNonce`, and C1 to C3 are recomputed. The earlier transcript and vectors are kept, marked
superseded. No member, label, flow step or wire schema changes, so `schemaHash` does not change.

```text
Labels
  "cssa/1 transcript"  "cssa/1 server proof"  "cssa/1 client proof"

Credential (all minted in the gateway process: a producer credential by the gateway at spawn,
  the reader and control credentials by the collector at start. Keys are held in the collector's
  in-memory table; a producer's secret also sits in its child's environment until read, and the
  reader and control secrets in their 0600 files.)
  credentialId = hex(16 bytes crypto/rand); secret = RawURLEncoding(32 bytes)
  table entry  = {credentialId, key K, role (producer | reader | control), managedServer,
                  childGeneration and logsAllowed (producers), revoked, liveSessions per profile}
  no expiresAt. A producer credential is revoked when its child exits. A reader or control
  credential is minted per collector process, kept across in-process generations (D5), and
  revoked when that process ends (K8).
  control credential (Q10 G3; owner ruling Q13, from K5 option A): stored under the reader
  credential's file rules in <instance>/run/control.json, and held only by the dashboard
  process, an operator surface a person drives. No MCP tool, the gateway's own included,
  reads it. It may call cssa.control.setLevel only. The agent's dial (Q18) is an in-process
  call that opens no session and uses no credential.
  The per-spawn LLM credential of Q6 A1 is the pool's, not CSSA's, and never reaches this table.

Transcript (as reviewed 2026-12-12; SUPERSEDED by record pass 22, kept for the record)
  T = LP("cssa/1 transcript")
    ‖ LIST(hello.protocols) ‖ LIST(hello.profiles) ‖ LIST(hello.encodings)
    ‖ LP(str(hello.credentialId)) ‖ LP(str(hello.clientNonce))
    ‖ LP(str(hello.schemaHash))
    ‖ LP(str(hello.instanceId))                 (LP("") when absent: readers, control)
    ‖ LP(dec(hello.expectedIntervalSeconds))    (LP("") when absent: readers, control)
    ‖ LP(str(result.protocol)) ‖ LIST(result.profiles) ‖ LIST(result.encodings)
    ‖ LP(str(result.serverNonce))

Transcript (record pass 22, 2026-12-22: 0044 A.6.1's T = T_A6 ‖ X, credential slot = credentialId)
  T = LP("cssa/1 transcript")
    ‖ LIST(hello.protocols) ‖ LIST(hello.profiles) ‖ LIST(hello.encodings)
    ‖ LP(str(hello.credentialId)) ‖ LP(str(hello.clientNonce))
    ‖ LP(str(result.protocol)) ‖ LIST(result.profiles) ‖ LIST(result.encodings)
    ‖ LP(str(result.serverNonce))
    ‖ LP(str(hello.schemaHash))                                  X, member 1
    ‖ LP(str(hello.instanceId))                 (LP("") when absent: readers, control)   X, member 2
    ‖ LP(dec(hello.expectedIntervalSeconds))    (LP("") when absent: readers, control)   X, member 3
  X is built by CSSA's Protocol.Extend from the decoded hello (Hello.Ext), through the package's AppendLP.

  TH     = SHA-256(T), as A.6, reserved.
  proofs = HMAC(key, LP(label) ‖ T), as A.6, with the CSSA labels.
  dec(n) = the shortest decimal ASCII of the integer n: no sign, no leading zeros ("10") (K2).
  LP("") always means absent. T is injective only because the schema forbids an empty
  instanceId (the A.1 pattern) and expectedIntervalSeconds is an integer 2-30 (K2).

Flow: as A.6 steps 0-6, with these changes
  0. Pre-auth admission is section 9's (owner ruling Q14; K10): 16 slots, then a queue of 64
     in accept order. When the queue is full, the oldest queued connection is closed to admit
     the new one, as A.6 evicts its oldest. A queued connection is closed after 10 s without a
     slot. A.6's 2 s first-frame and 10 s handshake timers start when the connection gets a
     slot. A.6's peer check and 4 KiB pre-auth frame are unchanged.
  2. In this order, from the hello alone and the same for every credential:
     a. Schema validation, including hello.profiles = exactly one of "default" or "logs".
        Failure closes, as A.6.
     b. schemaHash ∉ {current, previous} → 3002 schema_mismatch, before any credential
        lookup, for every role (K3).
     c. Selection from the offer alone (K1): result.protocol := "cssa/1",
        result.profiles := hello.profiles, result.encodings := hello.encodings (the schema
        allows only ["identity"]). Never credential-dependent, as 0044 section 9 and A.6 step 2.
     d. usable := exists ∧ ¬revoked ∧ fits(role, hello) ∧ allowed(role, profile)
                  ∧ (profile ≠ "logs" ∨ logsAllowed)                          (K1, K12)
        fits(producer)         = instanceId and expectedIntervalSeconds both present
        fits(reader | control) = both absent                                  (K2)
        allowed(producer)      = {default, logs}
        allowed(reader)        = allowed(control) = {default}
        usable is evaluated in full, with no early return, before the proof is computed (K17).
        key := usable ? K : dummyKey. No session cap, no expiresAt.
     A credential that is not usable, for any reason, gives the same bytes and close
     behaviour as an unknown credential.
  3. The client checks result.protocol ∈ offered, result.profiles = hello.profiles (equality,
     K1), and result.encodings ⊆ offered, then verifies the server proof as A.6.
  5. After ok, atomically, in this order:
     producer: if this credential has 10 admitted sessions in the sliding last 60 s across
               both profiles, respond 3001 busy {retryAfterMs} and close. The live session is
               kept, and the refused attempt is not counted (K4).
               Else, if this credential has a live session of this profile, send it
               cssa.closing {reason: "superseded"} and close it, and emit
               cssa.session.superseded, with sameInstance false when its bound instanceId
               differs. Then count the admission. One live session per credential and profile, so the default and
               log sessions coexist.
     reader:   if liveSessions = 8, respond 3001 busy {retryAfterMs} and close; else
               liveSessions++. No newest-wins.
     control:  if liveSessions = 2, respond 3001 busy {retryAfterMs} and close; else
               liveSessions++.
     The role and profile in every later check come from the table entry and the selection,
     never from a later wire member. Busy replies come only after the proof is verified.
  6. Post-auth: hello/auth again and JSON-RPC batches → close. The only client notification
     processed is cssa.heartbeat from a producer default session; any other client
     notification → close (K9). The collector sends cssa.changed to reader sessions only,
     cssa.logs.setLevel (a request) to producer log sessions only, and cssa.closing to a
     session it is about to close. A control session may call cssa.control.setLevel only;
     any other method → 3009 forbidden (K14).

Post-auth frames carry no MAC of their own. Their integrity and confidentiality rest on the
IPC access control (section 6). A non-local transport would need a session key derived from
TH, which stays reserved (K16).
```

*Record pass 22, 2026-12-22: how each step runs on `fleet/internal/handshake` (0044 A.6.1; its rows G35 to G42).*

| Step | A.6.1 setting CSSA sets | Row here |
| :--- | :--- | :--- |
| 2a, schema validation | `DecodeHello`: A.4's `HelloParams`; a missing, unknown, duplicate or malformed member, or the interval in a non-integer literal, closes with no response | A24 |
| 2b, 3002 before the lookup | `PreLookup`: the 3002 reply carries the hello's `id`, then the connection closes; the lookup is not called | W3, A26 |
| 2c, selection from the offer | `Selection: SelectEcho` | A14 |
| 2d, `usable` | `UsableHello`, called once per hello, for an unknown credential too (`found` false), with no early return | A16 to A18 |
| 3, the client's check | `Client` under `SelectEcho`: `result.profiles` equal to the offer, in order | A14 |
| 5, after ok | `Authorize`: `{sessionId, generation, limits}`, or 3001 `busy` with `retryAfterMs` and a close; never before the proof | A10, A11, A21, A25 |
| T | `Extend`: X = `LP(schemaHash) ‖ LP(instanceId) ‖ LP(dec(expectedIntervalSeconds))` | A1, A12, A16 |

*Record pass 23, 2026-12-22 (owner ruling, verbatim: "Accept all seven (Recommended)").* Every setting above comes
from one constructor, `CSSAProtocol()` in `fleet/cssa/wire`, and the collector adds `Authorize` and refuses to start
without all five hooks and `SelectEcho` (row A28). Step 2a also refuses `null` (A24). Step 5's "atomically" is
`Authorize` re-reading the credential's table entry under the collector's lock, then checking and counting the cap in
the same critical section; a credential revoked since its hello closes with no response (A29).

~~Vectors (`TestCSSAHandshakeVectors`), computed with K = `00 01 02 … 1f`,~~ *Record pass 22: the vectors in the next
block are SUPERSEDED, kept for the record; they are of the transcript as reviewed 2026-12-12.* Vectors (as reviewed),
computed with K = `00 01 02 … 1f`,
`protocols` [`cssa/1`], `profiles` [`default`], `encodings` [`identity`],
`credentialId` `00112233445566778899aabbccddeeff`, `clientNonce` `aa`×32,
`schemaHash` `cc`×32, and a result of `cssa/1`, [`default`], [`identity`],
`serverNonce` `bb`×32. The same code first reproduced 0044's V1 byte for
byte, as a control:

```text
SUPERSEDED by record pass 22 (the members' old place); kept for the record
C1 producer  instanceId "0123456789abcdef0123456789abcdef", expectedIntervalSeconds 10
  len(T)       = 389
  TH           = f3786f252fa28752c390fb9e4d9a4054826a763bf90c2b4029cd84b2eacca66d
  serverProof  = bf6081675d1707eeea3e9ed29ecb6cb9171709600307a669c03b1d2a899bfdec
  clientProof  = 0ab39ab451f35e8f7fc93ec45f05f90453a5c6aad0b0c0aafd36b4e2f7b8bb82
C2 reader    no instanceId, no expectedIntervalSeconds
  len(T)       = 355
  TH           = 11eff6b68530c7ee3c3daf32a3451907cb98eb83a572f5ec543de0647290d2fc
  serverProof  = fcc673d1d5517d5e8c7f564b7a80acf15b3c7d41001b536cdd6eafa53685dead
  clientProof  = 602e76eee48e8183100c1b1abaf2cab208f486e76ceab66d7851e87f5ce9c379
C3 producer log session   as C1, with hello and result profiles ["logs"]
  len(T)       = 383
  TH           = 8b06094c46c99cd6e677806944451a92ba0d5c305cf4f7d97b8aaafe7de38d7d
  serverProof  = e123cfadfe2d5b6fdf12c298aad96706365788d69f10c7f2334fb0b2606b2e54
  clientProof  = e8f7fa4cbdc65ac08142cc18c2d2fb5b9134aa2a6a068534e2db6a6599edeb52
```

**Vectors, record pass 22 (`TestCSSAHandshakeVectors`).** The same inputs, through the transcript of record pass 22.
`TestCSSAHandshakeVectors` builds them through the committed `handshake.Transcript`, with CSSA's `Protocol.Extend`
and `handshake.MAC`, and reproduces 0044's V1 through the same calls as its control. Each value was derived two ways
on 2026-12-22 and matched byte for byte, T included. One derivation was a Python 3.12 standard-library script; the
other was a scratch Go test in a copy of `fleet/` from `git archive c5d832d`, calling the committed `Transcript`,
`Extend` and `MAC`. The same script reproduced V1 (`len(T)` 297, TH, both proofs) and V2, and the old C1 to C3 above,
equal to the committed values. The move changes no length.

```text
C1 producer  instanceId "0123456789abcdef0123456789abcdef", expectedIntervalSeconds 10
  len(T)       = 389
  TH           = 4843afe8f27dbcba53aabce7ac5c7c8b9f53c6675a9f4910673154f4399db942
  serverProof  = 19a538dda1a2f20230453825e9f68566c4d7a1a4515db04c7648d413f1603552
  clientProof  = cae2eaddec0251098143fbce0b0e6b65108b0eea441a1011c01fae8a127e474d
C2 reader    no instanceId, no expectedIntervalSeconds
  len(T)       = 355
  TH           = 44791795d17459eb13aa0415aba8b5238184936b90687e9e51da8ae0da006477
  serverProof  = adca878c8dce3bc1acdce5dd4ddee90a2f50e80f0d1f15aef6255a309d333525
  clientProof  = 0acb80e30db3dbfe70b9fce6ae0c5f8e23ce671325a4bb3b26bb2f1990f3f391
C3 producer log session   as C1, with hello and result profiles ["logs"]
  len(T)       = 383
  TH           = 8644395d6c38964a722cf94fac5592ab04933ff3413c24735d3ca205fc240418
  serverProof  = 89bbd54a2a98b68d210825b8ccc266ba4d5bca0dfbd88d8eeb5f14c7aaabaaf0
  clientProof  = 3e0168b1a56ab2f0e94d7c7383ccd5dcf9850445c58ed6731f5d6324f4c1ca82
```

A plant that changes `schemaHash` after the proofs were computed must fail
verification (row A12). It did in the derivation script. The fold of the
cryptographic review changes no transcript member for these three cases, so
the vectors stand. *Record pass 22:* the vectors of record pass 22 replace them. In the same script, eight planted
changes to C1 each changed TH and both proofs: `schemaHash`; `instanceId`; the interval as 11, as the literal `10.0`
and as `010`; `credentialId`; the profile `logs`; `instanceId` absent.

This delta, including the profile selection and the control role, had its
focused cryptographic review on 2026-12-12. An independent derivation in that
review reproduced C1–C3 and 0044's V1 and V2 byte for byte, and five planted
member changes (`schemaHash`, `instanceId`, the interval, `credentialId`, the
profile) each changed the proof. Its findings K1–K17 are folded above and
listed in More Information, "Cryptographic review disposition". *Record pass 22, 2026-12-22:* that review covered
the transcript as it was then. Whether the moved transcript needs a review of its own before CS2 resumes is row A27,
open. *Record pass 23, 2026-12-22 (owner ruling, verbatim: "Accept all seven (Recommended)"):* A27 is decided. An
independent review of the moved transcript re-derived C1 to C3, old and new, and V1 and V2 from this text and 0044's
alone, each value equal to the record, and found the encoding injective over 200,000 random transcripts
(`<scratch>/a27-review/`). Its seven cases are rows A28, A29, A24 and A1 here and 0044's G37, G38 and G44.

### A.10 Tool-outcome signal, version 2

Added by owner ruling Q6 (option O1). It is carried in a `tools/call`
result's `_meta` under the go-mcp-lib 0016 FA17 key
`io.github.maccavelli/orchestratorSignal`. It is a business signal for
MagicTools' routing intelligence, not a CSSA record, and it is specified
here because CSSA's `rpc.client.*` outcome dimension reads the same value.

| Member | Type | Rule |
| :--- | :--- | :--- |
| `v` | int | req; `2`. A value without `v` is version 1, the value go-mcp-lib's current `orchestrator.Middleware` writes; servers still on mcplib send no `_meta` signal at all. A version 1 value is ignored and counted. A server that has not adopted version 2 keeps the text parse (section 13; owner ruling Q27; full review F21) |
| `outcome` | enum | req; `ok` (the tool did what was asked), `empty` (it ran and found nothing), `partial` (some of what was asked), `degraded` (a fallback path was used) |
| `reason` | enum | optional; `no_match`, `filtered`, `truncated`, `rate_limited`, `fallback_provider`, `cache_only`, `timeout_partial`, `other` |
| `category` | string | optional; ≤ 64 bytes, `^[a-z][a-z0-9_.-]{0,63}$`; the tool's own bounded label |
| `inferred` | bool | optional; `true` when the producer's phrase heuristic, not the tool, set `outcome` |
| `confidence` | number | optional (K10 carry ruling, 2026-12-25); finite, 0 to 1; written only by `Inject`; absent means not supplied; never an input to routing |
| `intent_context` | string | optional (K10 carry ruling, 2026-12-25); at most 256 bytes, cut on a UTF-8 rune boundary (*2026-12-27, K10 cap amendment:* and cut further, on a rune boundary, until the whole encoded value is at most 1 KiB); written only by `Inject`; never logged, never an attribute (deny list, `fleet/cssa/redact/redact.go:34`) |

Rules:

* The whole encoded value is at most 1 KiB, and it is a closed object:
  unknown members are rejected, and the signal is then ignored and counted.
* `isError: true` is a failure whatever the signal says. An `outcome` other
  than `ok` with `isError: true` is ignored and counted.
* Version 1's `success` is not carried. ~~`confidence` and `intent_context`
  are not carried.~~ *K10 carry ruling, 2026-12-25:* two optional members,
  `confidence` (number, finite, 0 to 1) and `intent_context` (string, at most
  256 bytes), are carried when `Inject` sets them (row K10), and are allowed by
  the closed-object check. Free text never enters routing data: `intent_context`
  is never read by routing, never an attribute, and never logged (the deny list
  at `fleet/cssa/redact/redact.go:34`).
* `fleet/orchestrator` gains `SetOutcome(result, Outcome)`, which writes this
  value and keeps every other `_meta` member, as `Inject` does. Its
  `Middleware` writes `{v: 2, outcome, inferred: true}` from `Classify`
  only when the handler set none. The change is built in this repository's
  `fleet` module after 0043's move, never in go-mcp-lib (owner ruling Q27).
* *K10, 2026-12-25 (owner ruling):* `Inject` writes this version 2 form too (its `Success` mapped to an outcome, row K10), so a handler that calls `Inject` never leaves a version 1 value.

### A.11 Gateway tool inputs

Added by the re-check fold (owner ruling Q10 V1). These are members of
MagicTools' own MCP tools, declared from Go types as
[0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md)
requires.

| Tool | New input and result members |
| :--- | :--- |
| `get_internal_logs` | Input `source?`: a managed-server name, `magictools`, or `*`. Absent means the serving process's own source. An unknown name is a tool error naming it. A child's copy declares the same input; there, absent and `*` read its own ring and every name is unknown (row L19). *Record pass 5, 2026-12-15 (row L21):* today's members are kept: `max_lines?` (integer; absent, zero or negative means 25; at most 1000, or `InternalLogsOptions.MaxLines` when lower) and `session_id?` (string; keeps only records whose rendered line contains it). Result: text only, at most 256 KiB (or `MaxOutputBytes` when lower), the newest whole records, plus one truncation line naming how many were ~~left out~~ left out by the byte cap when any were |
| `analyze_system_logs`, `update_config` | Their log-level members are defined in 0047 Appendix A.3 |

## More Information

**Relationships.**

* Consolidates
  [0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md](../reports/0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md).
* Coordinates with
  [0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md):
  its measurement corrections stand, and its Phase 6 deletion executes.
  *(Record pass 2: how its unexecuted PLAN meets this record is row J1,
  ~~open~~. Record pass 3: J1 ruled 2026-12-15; 0025 keeps Phases 6 to 8,
  this record supersedes its Phases 12 and 13, and 0025's MADR and PLAN
  carry the matching amendment, re-approved by the owner on 2026-12-15.)*
* *Record pass 3:* the S4 record, not yet written, carries the one S4
   *2026-12-17:* that pair is [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md) and its PLAN, both `proposed`.
  change of row K1; go-mcp-lib's own `v0.2.0` record, not yet written, is a
  prerequisite of 0044's P5 and so of steps 2 and 3 (0044 F7).
* Shares primitives with
  [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md).
  *(Record pass 2: also its rows F5 and F6, referenced by Y5 and Y6, and its
  row U1, answered by Y9.)*
* Depends on
  [0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
  S1. *(Record pass 2: S1 is delivered by
  [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md),
  accepted and implemented; this record now cites 0048 for the move.)*
* Keeps business tool schemas independent of
  [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md).
  *(Record pass 2: 0048 names the home of 0033's proposed `presentation`
  package as this repository's `fleet/presentation`; it is not built, and
  nothing here depends on it.)*
* Moves go-mcp-lib 0016 FA17's `_meta` signal to version 2 (Appendix A.10;
  owner ruling Q6), which needs a coordinated note in that record. The code
  change is made in this repository after 0043's move, never in go-mcp-lib
  (owner ruling Q27). *(Record pass 2: go-mcp-lib 0016 already hands FA17 to
  this repository, `0016-MADR-…:591`, so A.10 is its home here; section 14,
  "Prerequisites".)*
* *Record pass 2:* reads
  [0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md](../reports/0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md)
  as context only (rows I1 to I4).
* Keeps the owner's 0025 B6 ruling (one token ledger, including backplane
  spend) intact whatever Q6 decides.
* Log-level control was split out, by owner ruling on 2026-12-12, into
  [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md),
  which builds on this record's control role, credential and log channel.

**Departures from 0038's proposals**, so that nothing changes silently. The
first draft recorded several of these as decided. The fold turned each into
an owner question, and the owner ruled on 2026-12-12:

| Topic | 0038 | Here | Status |
| :--- | :--- | :--- | :--- |
| Frame binding | Newline-delimited JSON; length prefix as an alternative to measure | 4-byte length prefix, shared with HFSC | owner ruling **Q11**: amended |
| Numbers | Decimal strings and an `{"int": …}` / `{"double": …}` union | I-JSON integers with a reset at the bound; type from the descriptor | owner ruling **Q11**: amended |
| Field case | snake_case | lowerCamelCase (OTLP/JSON, MCP, HFSC) | owner ruling **Q11**: amended |
| Canonical hash | Sorted keys, no whitespace, decimal-string integers | RFC 8785 (JCS) | owner ruling **Q11**: amended |
| Local binding | Unix socket or Windows pipe, optional authenticated loopback fallback | No loopback fallback | owner ruling **Q12**: amended |
| MCP presentation sink | Optional, filtered sink for client compatibility | None; MagicTools' MCP log bridge and Badger log sink retired; sub-server logs arrive on the CSSA log channel | owner ruling **Q10**: amended (MCP SEP-2577 deprecates MCP logging) |
| Remote log-level dial | Offer as a scoped, TTL-bounded, audited control capability (C5) | In v1, decided in 0047, which carries its own departures table against C5 | owner ruling **Q10** G3; moved to 0047 on 2026-12-12 |
| Pre-auth admission | 16 concurrent handshakes and a small queue (H2) | 16 slots and a queue of 64; the oldest queued connection is evicted when full, as 0044 evicts its oldest | owner ruling **Q14**: amended (eviction added) |
| Trace key | A prefixed CSSA key in `_meta` (G1) | Unprefixed `traceparent` and `tracestate` (MCP SEP-414) | owner ruling **Q8**: amended |
| Peer binding | Refuse a peer PID that is not a live spawned child (H1) | PID recorded for diagnostics only; the credential is the gate (as 0044) | owner ruling **Q7**: amended |
| Custom severity levels | Nearest range floor (G6) | `clamp(level+9, 1, 24)` | owner ruling **Q9**: amended |
| Duration buckets | Roughly 1 ms to 60 s (G2) | 1 ms to 300 s | owner ruling **Q9**: amended |
| Metric names and units | CSSA names; exporters map them | Same | owner ruling **Q9**: kept |
| Schema evolution | A stated rule is needed; prefer exact accepted identities | Current and previous release hashes accepted | owner ruling **Q5** |
| Orchestrator signal | Undecided between carriers (0036 F6); step 7 removes signal aggregation for adopted servers | Typed `_meta` version 2 only; content-signal parse removed per server when it adopts version 2; `token_spend` retired; the breaker reads the pool | owner ruling **Q6**: step 7 kept, per server; **Q27**: the parse ends at version 2 adoption |
| Clock skew | Compare each record's `time` with receive time (G6) | Compare the batch's `sentAt` | owner accepted the refinement |
| Windows transport | Named pipes | Named pipes, kept (owner ruling 2026-12-11). An earlier draft said `AF_UNIX`, copied from 0044's unratified change; withdrawn | kept |
| Authentication | Scoped tokens, not yet specified | 0044's A.6 construction with the A.9 CSSA delta | decided; A.9 cryptographically reviewed 2026-12-12, findings folded |
| Cold snapshot | An optional cold or offline read mechanism | None in v1 | withdrawn: not findable across instances (section 9) |
| Oversized event | 16 KiB per record, with a structured truncation marker | Bounded by construction at `catalog.put`; events carry no attributes; nothing is cut or dropped | owner rulings 2026-12-12 (S17, S18): amended |

**Review disposition** (2026-12-12). Every finding of the independent review
of the first draft, and where it went. "Fixed" means applied within what
0038, 0044, 0025 or the owner specified, with the rows named.

| Finding | Disposition |
| :--- | :--- |
| R1 import cycle | Fixed: section 2 "No import cycle", section 4; X5 |
| R2 A.6 reuse | Fixed: section 7, Appendix A.9 with vectors; A1, A6, A10–A12. Delivery ruled by Q1; A.9's cryptographic review is done and folded (below) |
| R3 token breaker | Re-ruled: Q6, the breaker reads the LLM pool's ledger (0025 B6); `token_spend` retired; T5, T8 |
| R4 peer PID | Ruled: Q7, diagnostic only; A5 |
| R5 trace key and semantics | Key ruled: Q8, unprefixed. Fixed: `tracestate`, `traceFlags`, `spanKind`, inbound continuation; T1 |
| R6 slog contract | Fixed: nested groups, key rules, kind conversion, `LevelTrace` and `LevelFatal`; L1, L10, L11. Offset mapping ruled by Q9; out-of-bound integers become decimal strings |
| R7 shutdown | Fixed: section 12 order, `OnShutdown`, `Run` semantics, `CloseTimeout`; X2, X4 |
| R8 Appendix A gaps | Fixed: A.7 Go types, A.8 events, states and derived series, quantile method, error codes 3013 and 3014; R10, R11 |
| R9 schema validator | Fixed: restricted schema profile, no new dependency; S13 |
| R10 skew and lateness | Fixed within 0038 G6, by comparing `sentAt`; D7, D8 |
| R11 coalescing | Fixed: unsent only, `superseded` gaps, immutable sent batches; D10 |
| R12 restart and respawn | Fixed: section 9 "Source lifecycle"; D5, D12, D13 |
| R13 window memory | Fixed: window budget; P6 |
| R14 size limits | Fixed: bounding order within 0038's 16 KiB record, envelope reserve, hash-only dedup; L3, W5 |
| R15 schema lockstep | Ruled: Q5, current and previous hashes; W3 |
| R16 prerequisites | Fixed: section 14 "Prerequisites", Go floor, the `HFSC_LLM_TRACE` end at S4; O7 |
| R17 self-adoption | Fixed: measurement inventory, proxy processes, dashboard discovery, mmap deletion after 0044 P6; O3, O4, O6, A13. The Badger sink and MCP bridge are retired, and sub-server logs use the log channel (Q10); L13–L15 (L16 moved to 0047) |
| R18 redaction coverage | Fixed: every kind, ingress re-redaction, the matching rule; L2, L9. Fleet log view kept, with a `source` filter on `get_internal_logs` (Q10); L7 |
| R19 catalog scope | Fixed: per source, fleet templates fixed, merge by hash; S11, S12 |
| R20 instruments | Fixed: observable, float and up-down instruments, negative `Add`, decrease rule; C4, S10 |
| R21 liveness interval | Fixed: heartbeat at the declared interval, 2–30 s; D11 |
| R22 cold snapshot | Fixed: withdrawn; R8 |
| R23 OpenTelemetry naming | Ruled: Q9, names kept, buckets to 300 s |
| R24 `cssamcp` slot | Fixed: `Server.Observation`, `Wrap`, never replace; T2. Soft failure is a declared `outcome` in the version 2 `_meta` signal (Q6); T7 |
| R25 O2 test name | Fixed: `TestCSSAWorkerAndCssaSyncDeleted` |
| R26 other "CSSA" names | Fixed: renamed or retired in the inventory; O4 |
| R27 forbidden code | Fixed: 3009; A6 |
| R28 one carrier | Fixed: error codes only; R11 |
| R29 bucket inclusivity | Fixed: S14 |
| R30 count template | Fixed: S6 |
| R31 sum exemplars | Fixed: histogram-only, as 0038 C1 |
| R32 reset edges | Fixed: S15 |
| R33 span time | Fixed: S16 |
| R34 CRC on a heap ring | Kept, as 0038 G6 specifies; reason in section 9; R2 uses a test hook |
| R35 socket path length | Fixed: section 6 note; `MCP_CSSA_ENDPOINT` carries the bound endpoint |
| R36 OS samplers | Fixed: unavailable per OS; C3 |
| R37 adapter package | Fixed: `hfsccssa`; X3 |
| R38 package count | Fixed: stores and exporter internal; `collect` public |
| R39 hash construction | Fixed: bundle keyed by `$id`, one canonical form for all hashes, a committed vector; JCS by Q11 |
| R40 lag and caps | Fixed: `resnapshot`, reader caps; P5, P7, A11 |
| R41 `instanceId` binding | Fixed: bound at hello in the transcript; A4 |
| R42 dimension caps | Fixed: T6 |
| R43 `Sources` shape | Fixed: a slice and an error |
| R44 request IDs | Fixed: W4 |
| R45 PEM body | Fixed: new pattern, stated as new; L12 |
| R46 `RegisterTool` | Fixed: `cssamcp.RegisterInternalLogsTool`, deprecation; L7, O5 |
| R47 wrapper inheritance | Fixed: noted in section 7 |
| R48 `retryAfterMs` | Fixed: noted as the HFSC exception in section 3 |
| R49 batch limits | Fixed: whichever comes first; W5 |

**Cryptographic review disposition** (2026-12-12). The focused, independent
review of Appendix A.9 found it sound with fixes. Every finding, and where it
went:

| Finding | Severity | Disposition |
| :--- | :--- | :--- |
| K1 profile selection depended on the role, in clear before any proof | blocker | Fixed as 0044 section 9 and A.6 step 2 require: selection from the offer alone, role and profile inside `usable`, the client checks equality; A.9 steps 2 and 3, A.4; A14 |
| K2 role fit named `instanceId` only; absent and empty encode alike | should-fix | Fixed: both producer members or neither, `dec(n)` defined, injectivity dependency stated; A.9; A16 |
| K3 place of the 3002 check unstated | should-fix | Fixed: from the hello alone, before the lookup, for every role; section 6, A.9 step 2b; W3 |
| K4 reconnect limit evicted before it checked; no signal to the superseded session | should-fix | Fixed: rate first, admitted sessions only, sliding window, `cssa.closing`, `cssa.session.superseded`; A.9 step 5, A.4, A.8, section 9; A10 |
| K5 control credential reachable from model-callable gateway tools | should-fix | Owner ruling Q13 (option A): the dashboard process only holds it; no tool does; section 7, A.9; A15. Q18 and Q20 then gave the agent a separate, capped in-process dial through `analyze_system_logs` and `update_config`'s level keys, now in 0047 (rows U2, U5, U6, V7) |
| K6 audit event named no actor and could be trimmed | should-fix | Fixed, then moved to 0047 with the audit event: collector-assigned `surface`, `sessionId`, `peerPid`; the fleet log file is the durable copy (Q15); 0047 section 10, A.4; V17, V18 |
| K7 dial expiry was an absolute time on the producer's wall clock | should-fix | Fixed, then moved to 0047: relative TTL on the producer's monotonic clock, refused outside 60–3600 s; 0047 sections 8 and 9, A.2; V2, V13, V14 |
| K8 credential lifetime contradicted itself | should-fix | Fixed: reader and control per collector process, kept across in-process generations; producer has no `expiresAt`; section 7, A.9; D5 |
| K9 notification allowlist stated two ways | note | Fixed: one client notification processed; section 6, A.9 step 6; W2 |
| K10 pre-auth limits inherited and restated differently | note | Fixed by owner ruling Q14: 16 slots, a queue of 64, the oldest queued evicted when full; A.9 step 0; A19 |
| K11 "Resource sent at hello" with no such member | note | Fixed: Resource stamped by the collector, never sent on the log channel; section 6, A.2; W12 |
| K12 any producer could open a log session | note | Fixed: `logsAllowed` in `usable`; section 6, section 7, A.9; A17 |
| K13 control missing from A.1; loose file creation | note | Fixed: A.1; created with `O_CREAT` and `O_EXCL` at `0600`, atomic, before accept; section 7; A20 |
| K14 control scoping and `source` under-specified | note | Fixed: 3009 for other methods (section 6; A6). The `source` rules (one target, `magictools` by Q16, `*` 3005, unknown or no log session 3010) moved to 0047 section 3; V4 |
| K15 control cap tight for its stated holders | note | Fixed by K5: the gateway holds no control session, so 2 dashboards fit; section 7, section 9 |
| K16 post-auth integrity rests on the IPC ACL, unstated | note | Fixed: stated in A.9; no transport change |
| K17 side channels on the dummy-key path | note | Fixed: `usable` evaluated in full with no early return; A.9 step 2d; A18 |

**Delta re-check disposition** (2026-12-12). The re-check answered a fixed
question list; every review and cryptographic fix had landed. What it found,
and where it went:

| Item | Disposition |
| :--- | :--- |
| Q-B Q4 names no test | The preamble names Q4 as the one ordering ruling the PLAN carries |
| Q-C.2 K5 wording | "The dashboard process" everywhere (Q13) |
| Q-C.3 `cssa.closing` on log sessions | Section 6 lists it |
| Q-C.4 audit in the error partition; `config` and `expired` causes with no emitter | Fleet log file durable (Q15); both causes emitted by the collector; moved to 0047 sections 2, 8 and 10, A.4 |
| Q-C.7 one sequence against two channels; dedup per source | `seq` per instance and channel; dedup per source and channel; contiguous log batches; sections 3, 5, 6, 8, 9 |
| Q-C.8 3008, 3009, 3005 against A.5 | 3008 for batches and records in a well-formed frame; 3009 covers profile and record kind; an unknown source is 3010; A.5, W5, section 6 |
| Q-C.9 no variable for the LLM credential | `MCP_LLM_TOKEN`, minted per spawn (Q17); sections 13 and 14; L15 |
| Q-C.10 `consulted` and the K5 consequence | Metadata and Consequences updated |
| Q-D configured level writable by `update_config` | Owner rulings Q18 and Q20, now carried by 0047 (U5, U6; V6–V11) |
| Q-E superseded event meaning; A.2 log members; skew flag; `get_internal_logs` schema | Emitted on every close; A.2 log and stored members; A.11 |
| Q-F pre-auth eviction; audit partition; MagicTools' own source | Q14 here; Q15 and Q16 now carried by 0047 (U3, U4) |
| Follow-up 1 unrowed K10, K11, K13 | Rows A19, W12, A20 |
| Follow-up 2 "row C1" and ID namespaces | Cited as A11; the preamble separates the namespaces |
| Follow-up 3 Q10 omits W11 | The Q10 row lists W6–W12 |
| Follow-up 4 dial lifecycle | Moved to 0047 sections 8 and 10; V14, V15 |
| Follow-up 5 `heartbeatSeconds` | Echoes the accepted interval, and binds like every limit (second re-check P-5.3); A.4 |
| Follow-up 6 pre-auth timers | Start at the slot; a 10 s queue limit; A.9 step 0, section 9; A19 |
| Follow-up 7 control credential discovery; third dashboard | `controlCredentialPath` in `current.json`; a third dashboard gets `busy` for control and still reads; section 7 |
| Follow-up 8 `MCP_CSSA_LOG_LEVEL` format | A level name; any other present value means `INFO` with one warning (a missing value narrowed by delta check D-5); section 6; L15 |
| Follow-up 9 who mints credentials | All in the gateway process, by kind; A.9 |
| Follow-up 10 `UnsubscribeResult`, `cssamcp` types | A.4, A.7 |
| Follow-up 11 events cannot be cut | First folded as "an event over the bound is rejected with 3008", which departed from 0038's truncation marker. Superseded by the owner's 2026-12-12 rulings: events are bounded by construction and carry no attributes; section 5, A.2; S17, S18 |

**Second delta re-check disposition** (2026-12-12). The confirming re-check
failed, and the owner split log-level control into
[0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md).
Its findings, and where each went:

| Item | Disposition |
| :--- | :--- |
| P-1 Landed | Passed; nothing to fold |
| P-2 the Q10 row's condition cell | Fixed: condition and test cells agree (L7, L13–L15, W6–W13) |
| P-3 restore; "only the agent's tool" | Moved to 0047, with the owner's restore ruling (U8) |
| P-4(a) notification allowlist | Passed; nothing to fold |
| P-4(b) the dial | Moved to 0047 |
| P-4(c).1 "monotonically per instance" | Fixed: per instance and channel; Confirmation |
| P-4(c).2 no carrier for `shed` and `superseded` | Fixed: a `gaps` member on `cssa.export` and `cssa.logs.append`; sections 6 and 8, A.4; W13 |
| P-4(c).3 one ring or two per source | Fixed: one ring per source and channel, sizes split evenly, `<ring>` in the cursor names both; section 9; Confirmation |
| P-4(d) an unknown subscription ID is 3010 | Fixed: 3010's meaning covers it; A.5 |
| P-4(e) spawn variables | Passed; nothing to fold |
| P-4(f) Confirmation omits Q20 | Fixed: Q13–Q20, with the rulings 0047 now carries |
| P-5.1 a pointer to an interface | Fixed: `r query.Reader`; A.7 |
| P-5.2 `Wrap` has no engine | Fixed: `Wrap(e *cssa.Engine, next mcp.Middleware)`; section 13, A.7 |
| P-5.3 "informational" limits | Fixed: every limit binds, and A.4 says how; A.4 |
| P-5.4 stored members omit the instance | Fixed: `instanceId` is a stored member; A.2; W12 |
| P-5.5 `droppedAttributes` untyped | Fixed: an integer ≥ 1, present only when one was dropped; A.2 |
| P-5.6 `magictools` and the `update_config` contract | `get_internal_logs` `source` spells `magictools` (section 5); the reservation and `update_config` moved to 0047 |
| P-6 an event over 16 KiB rejected, not cut | Owner rulings, 2026-12-12: bounded by construction at `catalog.put`, and no free attributes on events; section 5, A.2, A.7; S17, S18 |
| P-6 the dashboard may lower a level | Moved to 0047, with the owner's ruling: raise or restore, never quieter (U7) |
| Follow-ups 1, 2, 4, 6, 9 | Listed below, each with its disposition (owner ruling Q21) |
| Follow-ups 3, 5, 7, 8, 10 | Listed in 0047, each with its disposition |

**Follow-ups** from the second delta re-check. The owner ruled on
2026-12-12, "Fold gap fills now" (row Q21): a follow-up that fills a gap
without departing from 0038, 0044 or an owner ruling is a decided row, and
any other is an open row.

1. Re-check follow-up 1, decided prose with no state-table row or test.
   **Folded:** a third control session gets 3001 (section 7, A.9 step 5),
   row A21; the `heartbeatSeconds` echo (A.4), row W14;
   `controlCredentialPath` in `current.json` (section 7), row A22. The event
   bound named there is row S17, and the attributes case row S18, both by
   owner ruling.
2. Re-check follow-up 2, a third `R` namespace and Q2's "(R9)". **Folded**
   as text: "Requirements" carries 0038's thirteen requirements without
   their R IDs, the State table preamble says so, and Q2 cites "row R9".
   No row: it changes no behaviour.
3. Re-check follow-up 4, no high-water signal on the log channel, so a
   trailing log gap stays invisible until the next batch. **Ruled**, row
   W15 and owner ruling Q22: a gaps-only `cssa.logs.append`, which changes
   one wire DTO in A.4 (`LogsAppendParams.records` is 0–256); A.9 is
   unchanged.
4. Re-check follow-up 6, whether a child's `get_internal_logs` exposes
   `source`. **Folded:** row L19; section 5, A.11.
5. Re-check follow-up 9, the per-source meaning of
   `query.SourceStatus.Skewed`. **Folded:** row D14; section 8, A.7.

**Full review disposition** (reviewed 2026-12-12, folded 2026-12-13). The
blocker and every should-fix finding, and where each went. "Fixed" means
applied with the review's recommended fix, within what 0038, 0044 or an
owner ruling specified.

| Finding | Disposition |
| :--- | :--- |
| F1 cursor and gaps used a per-instance `seq` (blocker) | Fixed: a ring position per ring, assigned at append, never reset within a generation; cursor `<generation>.<ring>.<position>`; `seq` kept for dedup and producer gaps; reader gaps in `(instanceId, seq)` terms; sections 3, 9, A.1, A.2, A.4, A.7, Confirmation; R12 |
| F2 shutdown closed admission before exporter drain logs | Fixed with the review's first option, as 0038's shutdown invariant names exporter drains: CSSA's own diagnostics bypass the gate until step 3 completes, counted; section 12; X2 |
| F3 byte-identical replay kept an old `sentAt` | Fixed: immutability covers `records`, `firstSeq`, `gaps`, `catalogHash`; `sentAt` re-stamped; dedup hash per record; section 8, A.1; D10, D15 |
| F4 a log session told to heartbeat | Fixed: `heartbeatSeconds` is 0 on a log session; section 8, A.4; W14 |
| F5 dedup key did not name the instance | Fixed: keyed by (managed server, `instanceId`, channel); hash after ingress redaction and before stamping; section 8, Sizes; D15 |
| F6 captured stderr had no channel, `seq` or ring | Fixed: the `logs` ring at a gateway-assigned position, scope `stderr`, no `seq`; a forwarding child's stderr sink off; section 5, section 9; L8 |
| F7 MagicTools' own records and "redacted twice" | Fixed: a host `cssa.Sink` hands MagicTools' records to the collector; the gateway engine's file sink off; wording "twice" for producer records, once for the gateway's; section 5; L7, L14 |
| F8 single writer against legacy `MCP_LOG_FILE` | Fixed with the review's first option: a separate legacy file from step 3, also tailed; sections 5, 6, 14; L14, L20 |
| F9 primary collector undefined | Ruled Q24; section 7 "Primary and secondary", section 14; A22, A23 |
| F10 in-process restart and the Windows pipe token | Fixed: listener and endpoint kept per collector process; pipe token renamed `<endpoint-nonce>`; the generations named apart; sections 6, 9, A.1; D5 |
| F11 a log record that cannot fit by cutting the body | Fixed: a last step drops attributes from the last, counted, then cuts the error message; `droppedAttributes` widened; section 5, A.2; L3 |
| F12 redaction lengthening a schema-bound string | Fixed with the review's second option: validate, then redact, and a payload-string redaction is never longer than its match; section 5; S19 |
| F13 depth 2 unreachable; envelope caps missing | Fixed: no nested objects (depth 1), `FieldType` enumerated, `scope.version` ≤ 64, event `name` pattern; sections 3, 5, A.1, A.7; S13, S20 |
| F14 state rules without outcomes | Fixed with the review's outcomes, the 1 s rule compared on record times; section 3; S21 |
| F15 slogtest's zero-time case against a required `time` | Fixed with the review's first option: log `time` optional, absent for a zero slog time; rings order by position; sections 3, 6, A.2, A.4; L1 |
| F16 log channel dropped correlation fields | Fixed: `parentSpanId`, `sessionId`, `operationId` in `LogEntry`; section 6, A.4; W16 |
| F17 stored members not refused on the default channel | Fixed: a wire record and a stored record; A.2, A.4, A.7; W12 |
| F18 no registry member for log forwarding | Ruled Q23; sections 5, 6, 7; L15, A17 |
| F19 Go read API and exporter options against the wire | Fixed: `query.RecordsQuery`, one ring per read, `source` and `derived` on series reads, `query.StoredRecord`, `ExporterOptions.Logs`, `ExporterOptionsFromEnv`, section 2's reference; sections 2, 4, A.4, A.7; R13 |
| F20 the auth file's shared LLM token | Ruled Q25; section 13, section 14; L15, T10 |
| F21 version 1 `_meta` comes from moved servers | Ruled Q27; facts corrected: mcplib servers send text and no `_meta`, go-mcp-lib servers send version 1 `_meta` and no text; sections 13, 14, A.10; T7, T9 |
| F22 pressure and the dial both set the floor | Ruled Q26; section 6, section 8 "Pressure and the log-level dial"; P2 |
| F23 producer gap report edges | Fixed with the review's outcomes; a range that includes a `seq` carried in the same batch is 3005 (as amended by delta check D-1); sections 6, 8, A.4; W17 |
| F24 when 0047's tool changes land | Fixed: with the collector's dial function at step 3; until then `update_config` keeps today's behaviour; section 14 |

**Delta check disposition** (2026-12-13). The delta check of the full-review
fold, and where each finding went:

| Finding | Disposition |
| :--- | :--- |
| D-1 the "below the batch's lowest `seq`" rule refused default-channel batches after coalescing | Fixed: a reported range must not include a `seq` carried in the same batch (3005) nor one already accepted; the review's other outcomes kept; sections 6, 8, A.4; W17. Amended after the second delta check (2026-12-13): a range must also lie wholly below the batch's bound (3005), and "nor one already accepted" is withdrawn: numbers already accepted are ignored and counted, not refused |
| D-4 3010 lacked 0047's cases | Fixed: A.5's 3010 carries 0047 A.5's wording for log-level control |
| D-5 (1) a missing `MCP_CSSA_LOG_LEVEL` warned in every child | Fixed: it warns only with `MCP_CSSA_ENDPOINT` present, and opens no log session; no CSSA variable, no warning; section 6, A.7; L15 |
| D-5 (2) "the `instanceId` of the spawn" undefined | Fixed: a captured stderr line carries the spawn's child generation, and the `instanceId` only once the child's hello bound one; sections 5, 9, A.2, A.7; L8 |
| D-5 (3) the host `cssa.Sink` assumed a collector | Fixed: only in the process that runs the collector; a secondary writes its own instance log file; before step 3, as today; section 5; L14 |
| D-6 the version 1 `_meta` cost read as the writer's | The owner's chosen OQ5 option is quoted in Q27; section 13 cites it |
| Fleet-log sink deadline (0047 delta check, E-4) | 0047 owns the value; the Sizes table points to 0047 row V34 |
| Follow-up 1 "cut over" had no spawn-time source | Ruled Q28: observed, both sets sent; sections 5, 6, 7, 14; L15, L20, A17, Q23 |
| Follow-up 6 the stderr line's `instanceId` and `seq` read as both absent | Settled by the D-5 (2) fix; section 9 |
| Follow-up 8 `not_cut_over` limited to "all" | Settled by Q28's wording in section 6, "Cut over" |

**Full review follow-ups.** The notes of the fresh full review, and the
delta check's follow-ups that are not settled above, are not folded. Each is
a follow-up for the next review, one line each:

* F25 — outbox size per exporter or per producer, and whether the outbox
  invariant applies per channel.
* F26 — the two sessions of one credential may bind different `instanceId`s;
  no row.
* F27 — the DTO version in which the collector answers N−1 readers and
  control sessions.
* F28 — per-record `retryable` against "never retried" on the log channel,
  and an export whose `catalogHash` the collector does not hold.
* F29 — factual: today's proxy re-encodes only text blocks that carry
  `__orchestrator_signal`, not every text block (section 13). *Closed
  (record pass 2):* section 13 corrected.
* F30 — spelling: `not-adopted` in the `Sources` comment against
  `not_adopted` in A.4 and A.7.
* F31 — an empty `MCP_CSSA_LOG_LEVEL` and the warning it causes (the gateway
  now always passes a resolved level name; confirm against 0047).
* F32 — the behaviour change for a configured `text` log format, now that
  the collector writes JSON Lines.
* F33 — whether the 10 % error partition applies to log rings only.
* F34 — one `Upstream` state for two exporters when only one session is
  live. *Record pass 25, 2026-12-22:* row D16 (decided) and row D18 (~~open~~ decided the same day: the default session only).
* F35 — Go types A.7 names but does not define (`Sizes`, the body types,
  `Descriptor`, `QueueHealth`, `UpstreamState`, `Timer`, `ValueKind`).
* F36 — the skew paragraph's first sentence omits `cssa.logs.append`.
* F37 — `maxLength` units: bytes or characters.
* F38 — which engine emits `source.lifecycle`, `cssa.session.superseded` and
  `tool.completed`, and into which source's ring.
* F39 — a non-integer `ExpectedInterval`: rounding or refusal. *Record pass 25, 2026-12-22:* refusal, row D17.
* Delta follow-up 2 — "the boundary reported" (R12) has no member in `RecordsReadResult` or `query.Page`.
* Delta follow-up 3 — S21: the producer's 1 s coalescing against the collector's 1 s revision-time refusal.
* Delta follow-up 4 — `ExporterOptionsFromEnv` with an endpoint and no credential, or the reverse. *Record pass 25,
  2026-12-22:* `ErrInvalid`, row A30.
* Delta follow-up 5 — `<name>.legacy.log`, and now `<name>.<id>.log`, for a log path not ending in `.log`.
* Delta follow-up 7 — the A.2 preamble's refusal on `cssa.logs.append` comes from `LogEntry`'s schema.
* Delta follow-up 9 — shutdown does not order the collector's stop against the host `cssa.Sink`.
* Confirmation follow-up 1 (2026-12-13) — a default-channel export with no records has no defined gap-range bound.
* Confirmation follow-up 2 — a gap reported "in the next batch after the loss" can meet the new bound and be refused with 3005 when that batch is cut by size.
* Confirmation follow-up 3 — the F23 disposition still cites only the same-batch 3005.

**Amendment 2026-12-13: the go-sdk premise, and the adopter list.**

* Section 14 said that S4, MagicTools' runtime migration, "removes go-sdk
  from the binary". That premise is false: go-mcp-lib requires go-sdk v1.8.0
  and composes it, so go-sdk stays in the binary, `// indirect`, once
  MagicTools runs on go-mcp-lib. The owner, 2026-12-13, quoted: "hell no, we
  will not be removing mcp go-sdk from go-mcp-lib, it will continue to exist
  to provide the sdk with enhanced and expanded functionality and
  optimizations. removing the go-sdk from go-mcp-lib should never, ever have
  been in scope. infact, mcp-server-magictools will migrate from mcplib to
  go-mcp-lib to support its mcp protocol functionality as part of its own
  refactoring, and mcp-server-magictools will not import the go-sdk
  directly, rather, leverage go-mcp-lib."
* The premise becomes: **no direct go-sdk imports in MagicTools; go-sdk
  arrives through go-mcp-lib, which keeps it permanently.** The order in
  section 14 is unchanged. The gate is
  [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
  row P12's, reworded there to `TestNoDirectGoSDKImports`, which checks
  direct imports with `go list -deps -test`.
* Annotated, not rewritten: section 14's second "Prerequisites" bullet.
* Row Q29 is added, **open**: Recall, Socratic Thinker and MagicDev are named
  as following adopters (Q4, step 5, `informed`), while the standing scope
  names only MagicTools and DuckDuckGo as go-mcp-lib's first adopters and
  makes any other adopter a question for the owner. The record stays
  `proposed` until Q29 is ruled.
* The fleet move this record depends on (0043-REPORT S1) now has its own
  record pair, ~~`proposed`~~ (*record pass 2:* the MADR `accepted`, the
  PLAN `implemented`, 2026-12-15):
  [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
  and its PLAN.

**Amendment 2026-12-13 (record pass 2 of 0048): Q29 ruled.**

* The owner ruled the following adopters greenfield, verbatim in row Q29.
  Recall, Socratic Thinker and MagicDev leave this record's adopter list as
  adopters of this work. Each server adopts go-mcp-lib and fleet in its own
  record on its own timeline, DuckDuckGo first; no backward-compatibility work
  is planned for them.
* Annotated, not rewritten: row Q4 (its order orders nothing here), step 5 of
  section 14 (struck), the first "Prerequisites" bullet of section 14, the
  frontmatter `informed` line (the three names removed, the ruling cited), and
  the Confirmation's note on open rows. Step 4, the DuckDuckGo pilot, stays in
  this record's order.
* No row of this record is open. ~~Its status stays `proposed` until the owner
  accepts it.~~ The owner accepted it on 2026-12-15.

**Amendment 2026-12-15: record pass 2 (owner request; post-move
re-grounding).**

This is this record's own second pass. The heading "record pass 2 of 0048"
above names 0048's pass; where this record says "record pass 2" without "of
0048", it means this amendment.

* **Trigger.** The owner's request and scope ruling of 2026-12-15, quoted in
  Context, after 0044's own record pass 2 of the same day.
* **Grounding.** Re-read at this repository's `f7aa23c` and go-mcp-lib's
  `23c8bca`: of 50 citations, 36 held, 2 moved, 7 changed, none gone, 5
  unverified (grounding, both tables and the list after them).
* **Changed, by section.** Frontmatter (`date`, `consulted`); Context (the
  0043 S1 sentence, the 2026-12-15 request); grounding (header, seven cells,
  the table "Grounding added in record pass 2", the unverified list); 2 (where
  CSSA lives, `collect`, the `go` line, X3's scope and the build-tag rule,
  the shared primitives' state, the fleet module's requirements); 5 (the two
  `get_internal_logs` registrations); 13 (the re-encoding claim, F29); 14
  (prerequisites, the root requirement, the LLM-trace ownership, the `go`
  line, steps 1 to 4, the state of the order, the tag, the last cutover);
  rows X3, O2, O3, O5, O7 and Q29 annotated; rows Y1–Y9, I1–I4 and J1–J2
  added; Consequences; Confirmation; Relationships; follow-up F29 closed; the
  go-sdk amendment's 0048 status.
* **Unchanged.** Appendix A.9 (construction, transcript, labels, flow,
  vectors C1–C3), which still extends 0044's A.6, left unchanged by 0044's
  pass 2; every owner ruling Q1–Q29; every decided row other than those
  annotated; every section and row that
  [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md)
  cites, except section 14 step 3, whose prerequisites are annotated.
* **Open.** Row J1, to the owner with three options. *(Record pass 3:
  ruled 2026-12-15.)*

**Move impact, closed.** Each place where this record assumed the fleet
module still lived in go-mcp-lib, or named a path, tag, CI leg or order the
move changed:

| # | Assumption | Closed by |
| :--- | :--- | :--- |
| MI1 | Grounded at `2508239`, `2f795ed`, go-mcp-lib `9695072` and `8df5892` | Frontmatter and grounding header name `f7aa23c` and `23c8bca`; the old labels kept as the first pass's |
| MI2 | Direction and "Depends on" cite 0043-REPORT S1 as future | Context annotated; Relationships cite 0048 |
| MI3 | Q27: the `fleet/orchestrator` version 2 change is built "after 0043's move", with a coordinated note on go-mcp-lib 0016 FA17 | Section 14 "Prerequisites": precondition met, lines named, FA17 already handed here; the change ships in this record's tag (Y6) |
| MI4 | go-mcp-lib `fleet/diagnostics/tool.go:84` | Grounding: `fleet/diagnostics/tool.go:87` in this repository |
| MI5 | go-mcp-lib `fleet/orchestrator/orchestrator.go:28,40-45,77-120` | Grounding: `:28,38-43,77-94,104-126` in this repository |
| MI6 | x/sys v0.50.0 | Grounding: the fleet module resolves v0.41.0, the root v0.50.0, the capabilities at both; section 2; Y2 |
| MI7 | The module path | Held; section 2 annotated "as moved" (Y1) |
| MI8 | `collect` public because the root constructs the collector | Section 2 annotated: the root does not require fleet yet; Y5 |
| MI9 | The `go` directive is `1.27` | Section 2: `1.27.5`, held by 0048's `fleet-go-line` |
| MI10 | "Only `cssamcp` imports go-mcp-lib"; X3 over the whole module | Section 2 and X3: scoped to `fleet/cssa/...`, overlap with `no-host-import` and `no-direct-go-sdk` stated (Y1, Y3) |
| MI11 | The shared packages built by 0044's PS "after the fleet move" | Section 2 and step 1: move done, PS not started (*record pass 7, 2026-12-18:* PS has run two passes and has not exited; it now also builds the non-zero queue, 0044 G10), ~~0044 has no PLAN~~ 0044's PLAN is `accepted` and P0 has run (*record pass 6, 2026-12-17*); what does and does not wait for PS; the outline below |
| MI12 | Direct dependencies x/sys, go-winio, go-mcp-lib | Section 2 and Y2: `fleet/go.mod`'s own requirements, 0044 F2's set, root versions |
| MI13 | Prerequisites "0043 S2 and S4 for MagicTools" | Section 14 "Prerequisites": S2 is 0044 F7's question and `cssamcp` does not need it (Y7); S4 has no record |
| MI14 | "The root module's requirement on fleet lands in the same change as S4" | Section 14 and Y5: by 0044 F5's mechanism, once, by the S4 record |
| MI15 | Step 1, "0043 S1, then phase PS" | Step 1 struck and re-stated |
| MI16 | DuckDuckGo "qualified … against the released module" | Step 4 held (Y8); "the released module" re-named |
| MI17 | Race and native qualification; a cross-repository catalog job | Y4; Confirmation annotated |
| MI18 | Relationships: 0025, 0043 S1, 0033 | Relationships annotated (J1, 0048, `fleet/presentation`) |
| MI19 | The go-sdk amendment's "0048 … `proposed`" | Struck: accepted and implemented; the fleet half of the go-sdk gate runs, the root half waits for S4 (section 14) |
| MI20 | `get_internal_logs`: `cssamcp.RegisterInternalLogsTool` replaces `fleet/diagnostics.RegisterTool` | Section 5 annotated: two registrations today, MagicTools moves to `cssamcp` at step 2, the fleet function has no caller here (O5, Y8) |

**Follow-up from record pass 2** (not folded; for the owner or the next
review):

* P2-1 — "the last cutover" (rows O3, O5, L20, and Q28's deletion of
  `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL`) is defined by the last
  orchestrated server cutting over. With Q29 and the duckduckgo hold, no
  server but MagicTools cuts over under this record's PLAN, so those rows are
  not reached by it. The amendment that restores step 4 when the hold lifts
  says where the last cutover lands, and whether MagicTools' own legacy
  readers (the UDP server, the ring slog handler) may go earlier, once its
  dashboard reads the read API. *Closed (record pass 3, 2026-12-15):* the
  owner ruled "Split the cutover (Recommended)", row Y10: MagicTools'
  internal legacy goes at step 3; the legacy that faces sub-servers waits
  for their adoptions.

**Amendment 2026-12-15: record pass 3 (owner rulings; missing-case
review).**

Accepted by the owner on 2026-12-15 ("Accept all; draft PLANs
(Recommended)"). Its PLAN is to be written next; no code before the PLAN is
approved and the owner says `do phase N`.

* **Trigger.** The owner's rulings of 2026-12-15 on row J1, on 0044's rows
  F5, F7, U3 and U6, and on a missing-case review's items M1, M2 and M4,
  each quoted in Context; the review's items M5 and M6 decided under
  standing rules.
* **Changed.** Frontmatter `consulted`; Context (the rulings); section 2
  (the core version); section 5 (the legacy file, `RegisterTool`); section 6
  ("Legacy"); section 14 (prerequisites, the go-sdk handler and the trace
  path, steps 2 and 3, the state of the order, the tag, the cutover); state
  table (preamble; J1 decided with its options struck; O3, O5, L20 and Q28
  amended; Y5, Y6, Y7, Y9, I3, T4, O2 and J2 annotated; Y10 and K1 to K4
  added); Consequences; Confirmation; Relationships; follow-up P2-1 closed;
  this amendment and the outline.
* **Unchanged.** Appendix A.9 and every vector; every owner ruling Q1–Q29;
  every decided row other than those listed.
* **0025.** Its MADR and PLAN carry a dated amendment (2026-12-15) for J1:
  Phases 12 and 13 superseded by this record, with their rows (B6, F1–F5)
  pointed at T5, C1, O4, the step 2 read API and Y10; Phase 7's HFSC half
  dropped (0044 U8). It was re-approved by the owner on 2026-12-15
  ("Accept all; draft PLANs (Recommended)").

**Follow-up from record pass 3** (closed in record pass 3: `XDG_RUNTIME_DIR` and `ipc.AuthFilePath` added to K3): P3-1 — K3's variables come
from the review; `ipc.AuthFilePath` also reads `XDG_RUNTIME_DIR` first
(`internal/ipc/ipc.go:28-39`), so a CS5 test that writes the auth file (T10)
may need it set as well.

**Amendment 2026-12-15: record pass 5 (owner rulings on the PLAN review).**

The status stays `accepted`. Record pass 5 records two owner rulings; it
reopens no row.

* **Trigger.** A review of this record's draft PLAN put to the owner its
  item PR7 (the schema generator's dependency) and its follow-up 1 (no row
  bounded `get_internal_logs`' result under go-mcp-lib's frame, and section
  5's "unchanged for existing callers" did not match A.11, which declared
  only `source?`). Each ruling is quoted in Context.
* **Owner rulings, 2026-12-15.** PR7, "Stdlib generator": S8's generator
  uses the standard library only; the review found this needs no
  amendment, so section 2 is annotated and no row changes.
  `get_internal_logs`, "Keep args, cap at 256 KiB (Recommended)": row L21.
* **Changed.** Frontmatter `consulted`; Context (the rulings); section 2
  (annotation); section 5 (`get_internal_logs`); the state table (preamble;
  row L21 added); A.7 (`InternalLogsOptions`); A.11 (`get_internal_logs`);
  the phase outline's CS3 item. *Floor fix:* row L21 (outcome and test)
  and A.7 again, A.11's wording.
* **Unchanged.** Appendix A.9 and every vector; every owner ruling Q1–Q29;
  every decided row other than L21. The PLAN's follow-up 1 cited go-mcp-lib
  0024's V51 for the default 4 MiB frame; the row that keeps that default
  is V48, which L21 cites.
* **L21's floor (record pass 5, 2026-12-15, a review fix inside the
  ruling).** "The newest always fits" held only for the 256 KiB ceiling: a
  host lowering `MaxOutputBytes` below one record could break it. L21 now
  requires `MaxOutputBytes` to be at least one maximum record (16 KiB) plus
  the truncation line at its longest; a lower non-zero value is a
  registration error, consistent with L21's own registration-error rule.
  L21's test gains the floor case and its plant; A.7 is annotated; "left
  out" in L21 and A.11 reads "left out by the byte cap".

**Acceptance of record pass 5, 2026-12-15.** The owner accepted record pass
5 and this record's PLAN: "Accept all, commit (Recommended)", subject to
the coordinator's final delta check. This record's status stays
`accepted`; the PLAN's status is `accepted`.

**Amendment 2026-12-18: record pass 7 (CS2's queue is met by 0044's PS).**

The status stays `accepted`. Record pass 7 notes one owner ruling made on
0044's record and fixes stale pass-6 lines; it changes no decided row and
reopens none.

* **Trigger.** 0044's Phase PS, pass 1 (2026-12-18), deviation 3: PS's
  `Listen` refused a non-zero admission queue (`ErrQueue`,
  ~~`fleet/internal/ipc/ipc.go:23-26` and `:98-100` in PS's uncommitted
  working tree~~ *record pass 10, 2026-12-20, read at `83b75e4` (CS0 pass 1,
  row 60):* `ErrQueue` is gone; 0044's G10 ruling was implemented, so PS's
  queue replaced the refusal, and the cite is a dated finding that the ruling
  below superseded; `Admission` still holds at `ipc.go:23-33`; no decided
  row's outcome changes). This record's Q14 and A19 need 16 slots and a queue of 64,
  and its PLAN's CS2 may not edit `fleet/internal/` and stops on a parameter
  PS did not provide.
* **Owner ruling, 2026-12-18, verbatim** (on 0044, its row G10): "Implement
  the queue in PS now (Recommended)". PS builds the non-zero queue (accept
  order, the oldest queued closed when full, the queue wait, timers started
  at the slot) before it exits. CS2's need is met by PS: CS2 configures 16,
  64 and 10 s and tests A19 here, and its step-1 stop rule does not fire on
  the queue unless PS as committed lacks it.
* **Changed.** Frontmatter `date` and `consulted`; the state of the order's
  pass-6 paragraph (PS has run; the S4 record is written as 0053, `proposed`;
  0024 built through Phase 2); the state table (preamble; A19 annotated);
  MI11.
* **Unchanged.** Section 9's values and A.9; every owner ruling Q1–Q29;
  every decided row.

**Amendment 2026-12-18: record pass 8 (`pattern` in the restricted
profile; pending the owner's re-approval).**

The status stays `accepted` for everything this pass does not touch. The
amended S13 and Y6 and the open S22 bind only once the owner re-approves
this pass. Until then the profile is section 3's before this pass, and
phase CS1, which builds S13, does not build `pattern`; if CS1 has exited
by the re-approval, 0047's LV1 adds S13's `pattern` cases inside CS3,
still before CSSA's tag (0047-PLAN, LV1 step 3).

* **Trigger.** A missing-case review of 0047 (2026-12-18), item R6: 0047's
  A.4 audit event needs "32 hex" and several "exactly when" presence
  rules, and this profile had no `pattern` and only `Required bool`.
* **Owner ruling, 2026-12-18, verbatim:** "Add `pattern` to 0046's
  profile" (not the review's recommendation, which kept the profile and
  enforced the hex rule in 0047's emitter).
* **Changed.** Frontmatter `consulted`; Context (the ruling); section 3's
  profile (a `pattern` bullet; "no `pattern`" struck); the state table
  (preamble; S13 amended; S22 added, open); A.5's 3010 (0047's two new
  cases, mirrored); A.7's `Schema` (`Pattern string`); Y6 (the CHANGELOG
  entry names 0047's public `collect` API and the profile's `pattern`, and
  its read checks the API: 0047's review, defect 8); this amendment.
* **Values this pass chose** (gap fills, not rulings; the owner may change
  them at re-approval): RE2 syntax through Go's `regexp`, a 256-byte cap,
  whole-value matching, and `string` fields only.
* **Open.** S22, how a `pattern` meets redaction, with three options.
  0047's conditional presence rules stay 0047's open row V52.
* **Unchanged.** Every owner ruling Q1–Q29; every other decided row.

**Amendment 2026-12-19: record pass 9 (the catalog schema dialect and
jsonschema-go; pending the owner's re-approval).**

The status is `proposed`, by the owner's ruling "Set proposed until you
re-approve (Recommended)", until the owner re-approves record passes 8 and
9. Both bind phase CS1, which builds S13, S22, S23 and S24, so CS1 does not
start before that re-approval. Earlier text is kept, struck or annotated.

* **Trigger.** 0047's open row V52 and its design study (2026-12-19). The
  profile of section 3 could state none of 0047 A.4's presence rules; its
  `pattern` rule (pass 8) gave a document a meaning that no standard
  validator shares.
* **Owner rulings, verbatim.** Q30 "The standard 2020-12 subset
  (Recommended)"; Q31 "Add jsonschema-go to fleet" (not the study's
  recommendation); Q32 "Additive only; else a new event name
  (Recommended)"; S22 "Check the pattern before redaction (Recommended)";
  this record's status "Set proposed until you re-approve (Recommended)".
* **Contradictions removed.** Line numbers are this file's before this
  pass (working tree on `a5da3f2`):
  1. Section 3 (`:690-692`, "not general JSON Schema … a closed DTO")
     against "Schema identity" (`:1286`, generated 2020-12 documents): one
     schema had two forms with different meanings. Removed: a catalog schema
     is one 2020-12 document (Q30).
  2. Pass 8's `pattern` "as if wrapped in `^(?:` and `)$`" (`:704-713`)
     against 2020-12's unanchored matching (core section 6.4). Removed:
     anchors are written, and the portability rule refuses an unanchored
     pattern (S13).
  3. The `timestamp` field type against 2020-12, where `format` asserts
     nothing by default and jsonschema-go never asserts it. Removed:
     `format: date-time` only beside A.1's timestamp pattern.
  4. `Required bool` (A.7, `:2808`) means "may be present" and cannot say
     "must be absent", so every "exactly when" rule lost half its meaning.
     Removed: `false` in a variant (S23).
  5. Section 2's "no runtime JSON Schema validator" (`:587-590`) against
     the owner's ruling D4. Removed: struck, Q31.
  6. S22 open while S13 (pass 8) rejected at ingress what S19's redaction
     may produce. Removed: ruled, `pattern` checked at `Emit` only.
* **Changed.** Frontmatter (`status`, `date`, `consulted`); Context (the
  rulings); grounding (a pass 9 table); section 2 (the dependency, the
  internal package, X3's rule; the R9 sentence struck); section 3 (the
  profile superseded, the catalog schema dialect added); section 5 (S17's
  computation); section 6 ("Schema identity"); the state table (preamble;
  S8, S13, S22, X3, Y2 and Y6 amended; S23, S24, Q30, Q31 and Q32 added);
  A.4 (`CatalogPutParams`); A.7 (`Schema`); A.8; this amendment; the
  outline.
* **Decided here by standard or by this record's rules** (not owner
  rulings; the owner may change them at re-approval): the allowlist and its
  limits; `$schema` fixed to 2020-12; the `pattern` token subset, ASCII
  only, explicitly anchored; `minLength` only 1; facet tags derived from
  `const` and `enum`, at most 4 (*2026-12-19: 5, for 0047's record pass 7,
  section 3; for 0047's record pass 8, the cap of 5 is no longer this
  list's: the owner ratified it, "Keep the cap at 5 (Recommended)", row
  S23*); the S23 rules (disjoint, covering, owned
  once, total mention, live, base kept, redaction-safe); jsonschema-go in
  one internal package; the ingress form without `pattern`; documents, not
  Go types, as the source of truth for catalog schemas.
* **Unchanged.** Every owner ruling Q1–Q29; PR7's standard-library
  generator of the wire DTOs' schemas; the root module's validator; every
  other decided row.
* **For the owner, not decided here.** With jsonschema-go now in the fleet
  module, whether a later `fleet/presentation` generator (0047's V51
  ruling, ~~not recorded in 0047 yet~~ *delta check, 2026-12-19: recorded
  as 0047's U40, which lists this question as open for that record*) should infer schemas with
  jsonschema-go, as go-sdk does, or stay standard-library reflection. That
  is that record's decision.
* **Delta check (2026-12-19), with 0047's record pass 6 delta check.**
  Section 3's `maxLength` rule exempts a string with `enum` (it refused
  every `enum` member of A.8 and of 0047's A.4); row S13's stale record
  pass 8 plant is struck and its `^[0-9a-f]{32}` plant names a member wider
  than 32 bytes (with `maxLength` 32 no value tells the anchored and the
  unanchored pattern apart, seen with jsonschema-go v0.4.3 on a scratch
  copy); the note above on `fleet/presentation` points at 0047's U40. Each
  is a dated note in place; the PLAN's S13 row carries the same.
* **0047's record pass 7 (2026-12-19).** The owner's ruling U47 there, "Add
  a replyKind enum member", gives 0047 A.4's `effect` facet a fifth tag. The
  facet tag cap of section 3 and row S23, ~~this record's own choice,~~
  *(0047's record pass 8: then this record's own choice, now an owner
  ruling, below)* is
  raised from 4 to 5, a dated note in place in each; the PLAN's S23 row
  gains the cap's case. No other rule changes, and no owner ruling of this
  record is touched. Seen on a scratch copy: 0047's edited A.4 passes the
  dialect and facet checks at a cap of 5 and fails them at 4, naming the
  `effect` facet's five tags.
* **0047's record pass 8 (2026-12-19).** The owner ruled on the raise
  above: "Keep the cap at 5 (Recommended)"; the option read: "Ratify the
  raise as recorded… you re-accept 0046 with it." The cap of 5 is recorded
  as an owner ruling in row S23's outcome, and section 3's note, the list
  of choices decided here and the bullet above are annotated; this record
  stays `proposed` until the owner re-accepts it. The same pass adds the
  value `malformed` to 0047 A.4's `replyKind` (0047's owner ruling U48): a
  new enum value, not a tag, so the `effect` facet keeps five tags. Seen on
  a scratch copy: 0047's A.4 with `malformed` passes the dialect and facet
  checks at a cap of 5 and fails them at 4, again naming the five tags. No
  other rule of this record changes.
* **0047's record pass 9 (2026-12-19).** The owner ruled on the code a
  malformed producer reply gives (0047 row V63): "3010 unavailable
  (Recommended)". A.5's 3010 gains that case by a dated note in place (it
  already covered a relay that failed and a producer that reported another
  floor); the audit's `replyKind: malformed` tells the three apart. No code
  is added, no facet changes, and no other rule of this record changes; this
  record stays `proposed` until the owner re-accepts it.

**Phase outline the PLAN will take** (~~noted, not written:~~ *record pass 6, 2026-12-17:* the PLAN is written and `accepted`; the outline stays the phase list. The PLAN follows
~~the owner's ruling on J1 and~~ this record's acceptance; ~~it needs 0044's F5
ruled before phase CS4, and the S4 record~~ *record pass 3:* J1 and 0044's
F5 are ruled; it needs the S4 record before phase CS4). Phase names are this record's
own, `CS0` to `CS6`, so they are not read as 0044's `P` phases. *Record pass
3:* every phase follows K4 for hosts and K3 for tests that reach the live
service's paths:

1. **CS0**, beside 0044's P0: re-ground every cited line at the PLAN's HEAD;
   reuse 0044 P0's go-mcp-lib checks (its A1 round trip is T1's `_meta` seam)
   and add T2's observation-slot check at the core version `fleet/go.mod`
   requires (Y7); the read-only `HFSC_LLM_TRACE` producer search in the
   sibling sources, beside 0044's emitter census (Y9, O7); verify the
   unverified list; read 0025's execution record and J1's ruling; record
   whether 0049 and 0050-REPORT's removal have landed (I1 to I4);
   `fleet_boundary_check.py` exits 0. *Record pass 3:* J1 is ruled; CS0
   records which of 0025's Phases 6 to 8 have run, and whether 0049's build
   has landed (K3).
2. **CS1**, beside 0044's PS and P1 to P4, needing the move only: `cssa`,
   `redact`, `logs`, `metric`, `query`, `dashboard`, `runtimemetrics`, the
   `wire` DTOs and schemas, and `internal/{ring,window,state}`. Rows S1–S21,
   L1–L12, R1–R13, C1–C4, B1–B4, P1, P4–P7, X1, X2, X4, X5, Y1–Y3.
   *Record pass 9:* also `internal/schema` (the catalog dialect on
   jsonschema-go) and rows S22, S23 and S24, after the owner re-approves
   record passes 8 and 9.
3. **CS2**, after 0044's PS: `internal/export` and `collect` on PS's
   `fleet/internal/{ipc,frame,handshake}` with CSSA's listener settings, A.9
   with vectors C1–C3. Rows W1–W17, A1–A23, D1–D15, P2, P3, S9.
4. **CS3**, after CS2, and after 0044's P1 for `hfsccssa`: `cssamcp` at the
   core version 0044's F7 sets, `hfsccssa`, the `fleet/orchestrator` version
   2 change (A.10), `cssatest`, and 0047's fleet side. Rows T1, T2, T4, T7,
   T9 (producer half), L19, O5, Y4, Y7. It ends with this record's tag, its
   CHANGELOG entry and the consumer smoke extended (Y4, Y6): `fleet/v0.4.0`
   after 0044's P5 has cut `fleet/v0.3.0`, or `fleet/v0.3.0` if CS3 finishes
   first (*K6, 2026-12-25:* ~~now `fleet/v0.5.0`, after 0044's `fleet/v0.4.0`~~) (*Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* `fleet/v0.4.0`, one tag with 0044's G81 to G84). It does not wait for 0044's core-release gate (Y7). *Record pass
   3:* its entry lists any HFSC package present as "unstable, unreleased",
   and its tag tests take the tag as a parameter (K2); Y7's pinned `v0.1.0`
   build runs here. *Record pass 5, 2026-12-15:* row L21 (`get_internal_logs`'
   members and 256 KiB cap) is tested here, with `cssamcp`.
5. **CS4**, section 14's step 2, ~~with S4, beside or before 0044's P6 (each
   lands with S4, the root requirement added once by F5's mechanism)~~
   *record pass 3 (owner ruling M1, row K1):* with or after P6, that is
   after the one S4 change that carries MagicTools' runtime migration, the
   root `require` and `replace` (0044 F5), 0044's P6 and the go-sdk log
   handler's deletion:
   MagicTools self-adoption, 0025's Phase 6 as J1 rules (*record pass 3:*
   verified, J2), the inventory, the
   LLM-trace retirement (the rest of Y9), `hfsccssa` on MagicTools'
   `Store`, and the dashboard on the read API (J1's F1–F3). Rows O2, O4,
   O6, I1–I3, J1 (its step 2 part), J2, Y5, Y9, X3 (the root half), K3.
6. **CS5**, section 14's step 3, after CS4, beside 0044's P7 (*record pass
   4, 2026-12-15:* 0044's P7 was dropped on 2026-12-15, 0044 row G2, so no
   0044 phase sits beside CS5; the owner's order in 0044's More Information
   governs): the collector,
   credentials, the pool ledger, the log channel and the fleet log file, the
   typed outcome signal, with 0047's MagicTools side landing here. Rows L7,
   L8, L13–L15, L20, T3, T5, T6, T7–T9 (gateway half), T10, A15, O1, I4.
   *Record pass 3:* also the deletion of MagicTools' internal legacy, the
   UDP server, the ring slog handler and the mmap ring, under O3's gate
   (Y10); the collector's primary-only rule rests on 0044's boot reorder
   (K1). Rows O3, Y10, K1, K3 added; L20's last case and Q28's deletion stay
   outside this PLAN (Y10).
7. **CS6**, beside 0044's P8: native qualification on the three OSes and the
   benchmarks; Sizes defaults amended only by amendment. *Record pass 3
   (K4):* native runs are per phase; CS6 keeps only the benchmarks and any
   native run with a host precondition.

*Record pass 3:* the combined order is in 0044's More Information, after
its phase outline.

Step 4 and the last cutover are not in the PLAN (Y8, P2-1). Each phase's exit:
no blocker, every decided row it owns tested, every plant caught in a scratch
copy.

**PLAN.** A PLAN is not part of this record. It follows once this record is
accepted, starting with a P0 that re-grounds every cited line at HEAD and
confirms the go-mcp-lib `_meta` seams shared with 0044. *(Record pass 2: that
P0 is phase CS0 of the outline above, and the PLAN also waits for the
owner's ruling on J1. Record pass 3: J1 is ruled.)*

*Re-accepted 2026-12-19 (owner: "Accept 0047; re-accept 0046 (Recommended)"), with record passes 8 and 9, the tag cap of 5 (row S23) and the A.5 note on 3010 for a malformed producer reply.*

**Amendment 2026-12-20: record pass 10 (CS0's 14 citations, annotations only).**

The status stays `accepted`. Record pass 10 annotates six citations that CS0 pass 1 (the PLAN's execution record,
2026-12-20) found `changed` and re-points eight that it found `moved`. Each `changed` one is a consequence of work that
landed after the record grounded it (0044's PS at `83b75e4`, duckduckgo's move at `709b1a6`); none contradicts a decided
row, so no row, outcome or test changes. Earlier text is kept, struck, with the new fact beside it.

* **Owner ruling, 2026-12-20, verbatim:** "Annotate, then CS1 re-checks first (Recommended)". The option read: "A short
  annotations-only record pass on the 6 changed and 8 moved citations, then CS1 starts with a re-check of those 14 as
  its step 0, with no separate CS0 pass 2."
* **The 6 `changed` citations** (CS0 rows; annotated at the citation):
  1. Row 21: root `go.mod:6`, `go-winio` `v0.6.2` is now `v0.6.4` (the grounding row "`fleet/go.mod`").
  2. Row 45: the grounding "`fleet/go.mod`", three direct requirements now (`go-winio v0.6.4`, `go-mcp-lib v0.1.0`,
     `x/sys v0.50.0`).
  3. Row 60: `fleet/internal/ipc/ipc.go:98-100` and `:23-26`, `ErrQueue` is gone (record pass 7's trigger).
  4. Row 61: duckduckgo `serve.go:13-15` is now `:14-16`, on the magictools fleet path (the sibling-telemetry finding).
  5. Row 62: "no `internal/`" in the grounding "The fleet move".
  6. Row 63: the grounding "S4 and duckduckgo": fleet `v0.2.0`, `go 1.27.5`.
* **The 8 `moved` citations** (line numbers updated, with a dated note): 0025-PLAN Phase 6 `:241` to `:252`, Phase 7
  `:260` to `:271`, Phase 8 `:282` to `:293`, Phase 9 `:301-303` to `:312-314`, Phases 12 and 13 `:366-379,385-399` to
  `:377-397` and `:398-419`, the "Execution record" `:456-458` to `:471-474`; `fleet/go.mod:5` to `:7`; and the
  boundary check's `CASES` `:421-433` to `:424-437` (still 12 cases).
* **CS1's step 0.** CS1 re-checks these 14 at its head, before step 1 (the PLAN, Phase CS1, step 0). A `changed`
  result stops CS1; a `moved` one is re-pointed.
* **Not changed.** No row of the state table, no test, no plant and no phase boundary. CS0's finding 4 (SEP-2575) is
  not part of this pass.

**Amendment 2026-12-20: record pass 11 (CS1's code review and its fix pass).**

The status stays `accepted`. A code review of CS1 pass 1 found three critical and four important defects and a set of
exported names beyond A.7; CS1 pass 2 fixed them (the PLAN, "Phase CS1, pass 2 (2026-12-20)"). This pass records the
two decisions the fix needed and the facts it changed. Earlier text is kept.

* **Owner rulings, 2026-12-20, verbatim:**
  * "Fix pass, then the 3 units (Recommended)". The option read: "One fresh builder fixes all 3 Critical and 4
    Important findings and the lint, applies the reviewer's API verdicts (unexport or gate, or record in A.7 with a
    dated 0046 amendment), with tests and plants for each, then a short delta review. Then the 3 parallel units, run
    as a recorded deviation (pass 3)."
  * "Evict expired/tombstoned first (Recommended)". The option read: "When the cap is reached, drop expired and
    tombstoned entities (oldest first) before refusing a new one. Recorded as a new 0046 row with its test; live
    entities are never evicted."
* **New row P8** (the second ruling): the entity cap evicts one expired or tombstoned entity, oldest by record time,
  before refusing a new entity; a live one is never evicted. Section 9's cap bullet is annotated.
* **A.7** gains a dated list of the exported names kept beyond its table, and of those unexported or moved behind the
  `core.Key` gate (the first ruling's "record in A.7"). `core.Key` now has an unexported field, so an untyped
  `struct{}{}` from another package no longer satisfies it; reflection can still build one, so the gate is an API
  boundary, not a security boundary.
* **Section 5, the seeding** (finding C2). The policy now carries every pattern of MagicTools' `internal/redact`,
  copied into `fleet/cssa/redact` (`seed.go`): camelCase and prefixed key names, quoted values with spaces, escaped
  JSON, `code_verifier` and `device_code`, bare `code` and `key` from 8 characters, Kilo's URL-prefixed token, the
  vendor shapes (`hf_`, `ya29.`, `1//0`, `AQ.Ab`, `api_org_`, xAI, Together, OpenRouter, OpenCode, generic `sk-`
  and `xai-`), Ollama's key beside the word, the long-s and Kelvin-sign folding and the 256 KiB cap. ~~Each of
  `fleet/diagnostics.Redact`'s patterns has an `internal/redact` counterpart;~~ *(record pass 14, 2026-12-21: struck
  as false; the key=value counterpart ended an unquoted value at `&`, `;` and `\`, where
  `fleet/diagnostics.Redact`'s does not, so `password=abc&def12345` kept its value; row L2 now says how the two
  agree)* where the two seeds disagree,
  `internal/redact`'s reviewed exceptions hold (an Authorization value keeps only its label; an unlabelled ordinary
  word after `Bearer`, `Basic` or `Token` is kept; `token: 128000` is kept), and its own probe set runs against the
  copy. The PEM pass still runs first (row L12).
* **Row L2** (findings C1, I1): `Emit` copies the record before redacting it; state entities, `scope.version` and a
  log's `severityText` are redacted, the capped ones with the non-lengthening replacement of row S19. Identifier
  members that A.1's patterns, the catalog or an enumeration constrain carry no free text and are not rewritten.
* **Rows S19 and S21, payload decoding** (finding I2): an event or state payload is decoded strictly (one value,
  unique member names, valid UTF-8, A.1's I-JSON) before it is validated, and a payload the redactor cannot decode is
  refused, never stored as `null` or cut.
* **Row X2** (finding I3): a sink still draining at the `Shutdown` deadline is abandoned, its queue dropped and
  counted, and closed by its own worker after its last write.
* **Not changed.** No other row's outcome, no phase boundary. The instance directory that `Run` makes without 0044
  section 4's lock and janitor, and X5's plant being caught by the compiler, are PLAN deviations, not decisions.

**Amendment 2026-12-20: record pass 13 (CS1 pass 3: the three units, their integration, and row C5).**

The status stays `accepted`. CS1 pass 3 built `metric`, `runtimemetrics`, `query`, `logs`, `dashboard` and `wire`
as three parallel units and integrated them (the PLAN, "Phase CS1, pass 3, units and integration (2026-12-20)").
This pass records the owner's rulings that integration needed, one new row, and the exported names. Earlier text
is kept.

* **Owner rulings, 2026-12-20, verbatim:**
  * "Code follows appendix (Recommended)". Appendix A.2 and A.3 list eight members as required that the `cssa`
    DTO tags made optional (`omitempty`): `scope.version`, `log.severityText`, `log.error.type`,
    `log.error.message`, `histogram.exemplars`, and the descriptor's `description`, `dimensions` and `owner`. The
    appendix stands unchanged; the tags drop `omitempty`, so each member is always encoded (an empty list as `[]`,
    an empty string as `""`), and the committed schemas and their hash are regenerated.
  * "Move S11's test to CS2 (Recommended)". Row S11 (a cross-source merge needs the same descriptor hash) has no
    code path in CS1: the local `Reader` has one source. Its test moves to CS2, where `collect` gives the gateway
    a reader over several sources. Row S11's outcome is unchanged; the PLAN's map carries the move.
  * "ObserveUnavailable, gauges only (Recommended)". The section 10 review found that host code can only use `metric.Observer`, so without
    a status method it could not say "unavailable" or "not computed yet"; that the record collector let a second
    `Register` report a series twice; and that its failures went unlogged. New row C5; section 10, row C3 and A.7
    are annotated.
* **New row C5** (the third ruling): `ObserveUnavailable` on gauges only, reasons `unsupported_os` and
  `not_ready`, anything else dropped and counted `invalid`; a second `runtimemetrics.Register` is `ErrConflict`.
* **A.7** gains a dated list of the units' exported names, and notes on `query.StoredRecord` (one Go type with
  `wire.StoredRecord`) and on `ManifestValidator` (the catalog it is handed holds the fleet templates). Both are
  integration choices that change no decided row.
* **Not changed.** No other row's outcome and no phase boundary. The units' other proposed amendments (section 4's
  drop reasons and `Gauge.Record`'s value type, A.6's manifest grammar members and bounds, B3's accepted unknown
  view, section 6's note on where `cssa`'s DTO bounds live, the cursor's encoding, the resume cursor after 3013
  and 3014) are pending the owner, listed in the PLAN's execution record.

**Amendment 2026-12-21: record pass 14 (CS1 pass 4: the CS1 code review's findings).**

The status stays `accepted`. A code review of CS1 as built by pass 3 found two blockers (redaction lengthening capped
members; the key=value pass letting through values `fleet/diagnostics.Redact` redacts), a stored-record shape A.2
does not allow, and four defects, and asked one design question. CS1 pass 4 fixes them (the PLAN, "Phase CS1, pass 4
(2026-12-21)"). This pass records the owner's rulings and the rows they make. Earlier text is kept, struck where it
no longer holds.

* **Owner rulings, 2026-12-21, verbatim:**
  * "Blockers, seq, real bugs (Recommended)": the blockers, the stored record's `seq`, and the review's real bugs
    (`childGeneration` on every stored record, a refused ring append consuming a `seq`, duplicate and re-registered schemas,
    the manifest validator called under the catalog lock), fixed in one pass with tests and plants.
  * "Key by (schemaId, entity) (Recommended)": the state store keys an entity by `(schemaId, entity)`, not by the
    entity value alone, so two schemas reporting one entity value never overwrite each other.
  * "Second reviewer now, in parallel (Recommended)": a second reviewer checks what the first did not reach; its
    findings that fall in CS1's rows join this pass. No row by itself.
* **New rows:** S25 (state keyed by schema and entity), R14 (a record its ring cannot hold takes no `seq`), X6
  (the manifest validator called with no engine lock held) and X7 (a handler made after `Shutdown` does not
  keep the engine reachable; from the second CS1 review).
* **The second review** (owner ruling "Second reviewer now, in parallel (Recommended)"): its in-row findings
  are folded here: row S23's redaction-safe rule over `items.enum`, row L5's zero-width, format and tag
  characters, and row X7. Its findings that need the owner's ruling (the `NewHandler` and `NewLogger`
  signature between section 4 and A.7, `groupBy` on a dimension with no declared values, `rate` and
  `increase` on a non-monotonic sum, and the pairwise "live" union rule) change nothing here. Its A.7 audit
  item, `redact.Default` exported beyond A.7's lists, has a caller in `cssa` (`validate.go:61`, the policy
  when `Options.Redact` is nil); the owner ruled, 2026-12-21, verbatim, "Keep it, list it in A.7
  (Recommended)", and A.7's record pass 11 list gains it, with no code change.
* **The owner's rulings on the second review's held items, 2026-12-21, verbatim:** "Section 4: typed Scope
  (Recommended)" (new row L22; A.7's `logs` row amended to section 4's signatures); "Refuse undeclared dims
  (Recommended)" (new row B5); "Refuse non-monotonic (Recommended)" (new row B6); "Follow-up, not now
  (Recommended)" (row S23's pairwise live rule unchanged, a dated note on the row, and the PLAN's follow-up 9).
* **Amended rows:** S4 (duplicate schemas in one call; identical re-registration a no-op), S8 (the stored record's
  optional `seq` and `childGeneration`) and L2 (the non-lengthening replacement for every capped member;
  parity with `fleet/diagnostics.Redact`). Section 5's sentence that span and metric strings keep `[REDACTED]` is
  struck, and its seeding bullet and record pass 11's claim of pattern-for-pattern coverage are corrected. Section 9
  gains the keying and the ring refusal. A.7's `query.StoredRecord` row gains the two optional members.
* **Not decided here, pending the owner.** A metric dimension whose descriptor lists allowed values, given a value
  in that list that the redaction policy rewrites: after redaction the stored value is outside the list. No row or
  section decides it (row S23's redaction-safe rule covers catalog documents' `enum` values, not descriptors'
  dimension values). The value's length stays within A.1's cap under row L2 as amended; the allowlist case waits. *Resolved by record pass 15, 2026-12-21: row L23.*
* **Not changed.** No other row's outcome and no phase boundary. 202 rows, 200 decided, 2 out of scope.

**Amendment 2026-12-21: record pass 15 (CS1 pass 5: the two items pass 4 left pending).**

The status stays `accepted`. CS1 pass 4's 10-minute `FuzzCatalog` run found a pre-existing defect, and the
dimension-allowlist case under redaction was undecided. The owner ruled on both (the PLAN, "Phase CS1, pass 5
(2026-12-21)").

* **Owner rulings, 2026-12-21, verbatim:**
  * "Parse refuses it (Recommended)": a string member whose `pattern`'s shortest match is longer than its `maxLength` is
    refused by `Parse` at the pattern, like the other dialect errors. New row S26; row S13 gains a dated note. The
    bounded constructs are listed in the row: an empty-width assertion and a branch that can never match count as zero,
    so the figure is a lower bound there.
  * "Map to a reserved \"redacted\" value (Recommended)": when redaction rewrites a dimension value that the
    descriptor's declared list allows, the stored value is the reserved token `[REDACTED]`, which every list implicitly
    accepts. New row L23; row L2 gains a dated note. A.3 and row L2 named no dimension-specific token, so the token is
    the policy's own marker (`redact.Marker`), the replacement row S19 gives any span of 10 bytes or more.
* **The pending bullet above is resolved:** the allowlist case is row L23.
* **Not changed.** No other row's outcome and no phase boundary. 204 rows, 202 decided, 2 out of scope; no row is open.

**Amendment 2026-12-21: record pass 16 (CS1 pass 6: the defect CS1 pass 5's `FuzzCatalog` run found).**

The status stays `accepted`. CS1 pass 5's 10-minute `FuzzCatalog` run failed after 59 s: in a document whose facet
`00000` has variant `a0000` admitting the tag `phase` absent and variant `a00` requiring `phase` = `end`, the vector
generator planted `{"kind":"a","x":0}` (combination `a+a00` with `phase` removed) as invalid, and jsonschema-go accepted
it, because `a0000` matches it and `a00` does not (the PLAN, "Phase CS1, pass 5", deviation 2).

* **Owner ruling, 2026-12-21, verbatim:** "Fix it, then fuzz 1 hour (Recommended)".
* **Decided from the record's text, not a new choice.** Row S23's **disjoint** rule counts "absent" as a value of a tag;
  its **covering** rule refuses a document in which "'absent' for a tag the root does not require" is admitted by no
  variant; and its outcome says a valid document "lets fleet name the one variant a payload's tags select". So a facet
  with one variant admitting the tag absent and another requiring it is the shape the rules require (refusing it would
  contradict covering), and the document is valid. The generator's plant was wrong: removing such a tag changes its
  value to absent, which is S23's "tag value outside its variant" vector, judged by the variant the tags then select.
  New row S27; row S23's test cell gains a dated note.
* **Not changed.** No other row's outcome, no union rule, and no phase boundary. 205 rows, 203 decided, 2 out of scope;
  no row is open.

**Amendment 2026-12-21: record pass 17 (CS1 pass 7: the defect CS1 pass 6's `FuzzCatalog` hour found).**

The status stays `accepted`. CS1 pass 6's hour of `FuzzCatalog` failed at 33m45s: member `y` with `maxLength` 10 and
`pattern` `^$0$`, a `$` before a literal, so no string matches it. `Parse` accepted it; row S26 counts an assertion as
zero and so does not refuse it; the vector generator built `{"kind":"b","y":"0"}` as valid and jsonschema-go refused it
(the PLAN, "Phase CS1, pass 6", deviation 2). Section 3's token list named no anchor but the leading `^` and trailing
`$`, and no row decided an interior one.

* **Owner ruling, 2026-12-21, verbatim:** "Refuse inner ^ or \$ (Recommended)". `Parse` refuses a `^` or `$` anywhere
  except the pattern's first and last character, at `<member>/pattern`, with 3005. New row S28; row S26 and section 3's
  token list gain dated notes.
* **Decided from the record's text, not a new choice.** Section 3 lets a backslash stand only before a syntax character,
  so `\^` and `\$` are literals; it admits bracket classes "negated or not", so a `^` opening a class is its negation, and
  a `^` or `$` elsewhere inside a class is a literal in both RE2 and ECMA-262. Row S28 refuses none of them.
* **Found, not decided.** Section 3 admits negated bracket classes, but `walkPattern`'s ASCII class check refuses
  `^[^a]$` ("bracket classes hold ASCII ranges only"), because Go's parse tree holds a negated class as its complement up
  to U+10FFFF. This predates row S28 and is outside it; it is the PLAN's "Phase CS1, pass 7" follow-up for the owner.
* **Not changed.** No other row's outcome and no phase boundary. 206 rows, 204 decided, 2 out of scope; no row is open.

**Amendment 2026-12-22: record pass 18 (CS1 pass 7's deviation 2: negated bracket classes).**

The status stays `accepted`. Record pass 17 found, and left for the owner, that section 3 admits negated bracket
classes while `walkPattern`'s ASCII class check refuses `^[^a]$`.

* **Owner ruling, 2026-12-22, verbatim:** "Record refuses them (Recommended)". The record changes, not the code: a
  negated bracket class is refused at `<member>/pattern` with 3005 and the reason "bracket classes hold ASCII ranges
  only". New row S29; section 3's token list strikes "negated or not" and its row-S28 note is annotated. The reason is
  that RE2 and non-`u` ECMA-262 can disagree on non-ASCII text, which a negated class matches.
* **~~Found, not decided.~~ Resolved.** The record pass 17 bullet above, "Found, not decided", is closed by this ruling.
* **Not changed.** No code, no other row's outcome and no phase boundary. 207 rows, 205 decided, 2 out of scope; no
  row is open.

**Amendment 2026-12-22: record pass 19 (the CS1 delta review: a literal backslash before the end anchor).**

The status stays `accepted`. The delta review of CS1 (committed at `60251a5`) found that `checkPatternShape` treats any
pattern ending in a backslash and then `$` as one that ends with an escaped `$`. Section 3 allows "a backslash only
before a syntax character", and `\` is a syntax character, so `^a\\$` (a literal backslash, then the end anchor) is
valid and was refused with "a pattern starts with ^ and ends with $". Row S28's scan already pairs each backslash with
the character it escapes, so it was correct.

* **Owner ruling, 2026-12-22, verbatim:** "Fix the code (Recommended)". The code changes, not the record: the final `$`
  is escaped only when an odd number of backslashes precedes it. New row S30, and a dated note on section 3's row-S28
  note. A new row, not an amendment of S28, because S28 decides which anchors are refused and S30 decides which
  characters the end anchor is.
* **Not changed.** No other row's outcome and no phase boundary. 208 rows, 206 decided, 2 out of scope; no row is
  open.

**Amendment 2026-12-22: record pass 20 (0010's guard: host CPU and memory through gopsutil and `runtime/metrics`).**

The status stays `accepted`. CS1, committed at `60251a5`, made 0010's `TestModuleSafety` fail on two unclassified process
sites (rule B): `fleet/cssa/runtimemetrics/runtime_linux.go:20`, which read `/proc/stat` for host CPU, and
`fleet/cssa/boundary_test.go:415`, which runs the go toolchain. The guard reports the first line per file and primitive,
so a third read was hidden: `runtime_linux.go:60` read `/proc/self/statm` for the resident set size.

* **Owner rulings, 2026-12-22, verbatim.**
  * "Use gopsutil in fleet (Recommended)": `github.com/shirou/gopsutil/v4` `v4.26.3` is a named fleet dependency (rows
    Y2, X3; section 2).
  * On row X1's import side effects, "Opt-in host CPU sub-package (Recommended)": host CPU moves to
    `fleet/cssa/runtimemetrics/hostcpu`, which a host registers explicitly (rows C7, O8). Only an importer of
    `hostcpu` links gopsutil and runs its `init`; X1 holds for every other CSSA package and states the exception
    (rows X1, X8).
  * On `/proc/self/statm`, "Rewrite with runtime/metrics": the memory figure becomes `runtime.go.memory.used` (row C6).
  * On macOS and Windows, "Turn it on everywhere": host CPU is read on Linux, macOS and Windows (rows C3, C8).
  * The toolchain run in `boundary_test.go` is classified in 0010's inventory as a test-only child running the go
    toolchain, and allowlisted (0010's dated note of 2026-12-22).
* **The registration shape (row C7).** `hostcpu.Register(e *cssa.Engine) (metric.Registration, error)` copies
  `runtimemetrics.Register` (A.7): section 4's constructors take the engine (`metric.NewMeter`, `logs.NewHandler`,
  `query.NewReader`), and an observable is undone through `metric.Registration`. The figure keeps its descriptor ID,
  scope `cssa.runtime` and row C5's conflict rule, so a dashboard reading `host.cpu.utilization` reads the same series.
* **The memory key (row C6).** `/memory/classes/total:bytes` alone counts heap memory already returned to the operating
  system, which is mapped but not backed; subtracting `/memory/classes/heap/released:bytes` gives the memory the Go
  runtime holds, which is OpenTelemetry's `go.memory.used` and the closest `runtime/metrics` figure to the resident
  set. It is not the resident set size: it excludes cgo and `syscall` mappings and counts runtime memory not yet
  touched. The old ID is not kept with a new meaning, because a reader of `process.memory.resident` would take the new
  value for the RSS. No CSSA tag has shipped (row Y6), so the template is replaced, not deprecated.
* **Consumers of the old figure, searched at `65e97c7`.** `fleet/cssa/templates.go` (the template),
  `fleet/cssa/metric/templates.go` and `templates_test.go` (its counting moment and its test),
  `fleet/cssa/records_test.go:244` (a test that uses the ID as a sample descriptor), `runtimemetrics` itself, and five
  C3 plants in `scripts/plants/0046-cs1.json`. All are updated in this pass. No committed catalog document,
  dashboard manifest or standard panel names either ID, and no root-module code imports `fleet` (row Y5).
  `docs/reports/0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md` names "RSS" as history and is not changed.
* **Found, not decided.** MagicTools' snapshot reports `memory_rss_mb` (`internal/telemetry/os_metrics.go:20`, gopsutil
  `MemoryInfo`). Row O4's inventory at section 14 step 2 must map it to a descriptor or record its retirement, and
  `process.memory.resident` no longer exists to map it to. That is step 2's decision, for the owner then.
* **Not changed.** No other row's outcome and no phase boundary. 213 rows, 211 decided, 2 out of scope; no row is open.

**Amendment 2026-12-22: record pass 21 (the review of record pass 20).**

The status stays `accepted`. The review of CS1 follow-up 2 found the record incomplete in three places and one open edge case.

* **Owner ruling, 2026-12-22, verbatim.** On a host CPU reading whose idle time goes backwards while the total grows,
  "Skip that sample (Recommended)": the sample is `not_ready` and the reading becomes the baseline (row C9). At
  `fd95c63` the sampler clamped it to a figure of 1; the replaced `/proc/stat` reader gave 0.
* **What `hostcpu` links on macOS (row X1).** The `init` survey of record pass 20 was taken with `CGO_ENABLED=1` and
  missed purego's stand-in cgo runtime. Releases are built with `CGO_ENABLED=0` (`Makefile:54`); then `hostcpu` links
  `github.com/ebitengine/purego/internal/fakecgo`, which sets `runtime.iscgo` and replaces the runtime's `_cgo_init`,
  `_cgo_thread_start` and `_cgo_setenv` hooks, so threads start through `pthread` and `setenv` goes through libc. With
  `CGO_ENABLED=1` it links `runtime/cgo` instead. Coordinator-verified, 2026-12-22: no cgo toolchain is required
  (`CGO_ENABLED=0 go build` of `hostcpu` succeeds for `darwin`, `linux` and `windows`), and the MagicTools root binary
  already links the same `fakecgo` through `gopsutil/v4/cpu` and `gopsutil/v4/process`, so the release binary gains
  nothing new. The survey is re-taken with `CGO_ENABLED=0`.
* **Corrected.** gopsutil's `init` reads the CPU times twice (`Times(false)` and `Times(true)`, `cpu/cpu.go:62-67`), not
  once.
* **Plant restored.** The C3 plant of `errUnsupported` mapping to `unsupported_os`, removed with the old C3 plants, is
  back as a `hostcpu` plant.
* **Not changed.** No other row's outcome and no phase boundary. 214 rows, 212 decided, 2 out of scope; no row is open.

**Amendment 2026-12-22: record pass 22 (one handshake contract; A.9 conforms).**

The front matter stays `accepted`. Record pass 22 is pending re-approval while row A27 is open, as record pass 8 was
(Confirmation, "every open row ruled"). *2026-12-22, record pass 23:* A27 is ruled, and the pending re-approval ends
there; see the record pass 23 amendment below.

* **Trigger.** The PLAN's CS2 part (a) pass 1 stopped at its step 1. `fleet/internal/handshake`, as 0044's PS built
  it, cannot run A.9. A.9 put its members between the hello's and the result's, but `Transcript` appends
  `Protocol.Extend` after `serverNonce`. The client checks profiles by subset. `Machine.onHello` decodes HFSC's `Hello`.
  `Usable` sees no hello or profile. `selectOffer` intersects. There is no 3002 step before the lookup, and the auth
  result has no `generation`. The probe of that pass gave C1 a different TH through `Transcript` and `Extend`
  (`4843afe8…`, not A.9's `f3786f25…`).
* **Owner rulings, 2026-12-22, verbatim.** "CS2 extends it additively (Recommended)": CS2 extends
  `fleet/internal/handshake` additively, and HFSC's V1, V2 and tests stay unchanged. Then, asked "for the handshake,
  why are we not using a schema and contract shared by both cssa and hfsc for that compatibility?": "One contract;
  CSSA's A.9 conforms (Recommended)". The shared contract keeps HFSC's transcript order. A.9's members move to the
  shared extension point, and C1 to C3 are recomputed.
* **Where the contract lives.**
  [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
  Appendix A.6.1 (its record pass 18, rows G34 to G42) is the one home. This record cites it and does not restate it.
* **Changed.** Frontmatter `consulted`. Section 7: a dated note. A.9: a dated note, the transcript of record pass 22
  (the earlier one kept, marked superseded), a table mapping each step to its A.6.1 setting, and the vectors of record
  pass 22 (the earlier ones kept, marked superseded). Rows A1, A12, A14 and A16 amended. Rows W3, A18 and S9
  annotated. Rows A24 to A26 added, decided. Row A27 added, open. Confirmation: A27 named as the open row.
* **C1 to C3, old to new** (`len(T)` unchanged: 389, 355, 383). TH: C1 `f3786f25…ca66d` to `4843afe8…db942`; C2
  `11eff6b6…0d2fc` to `44791795…06477`; C3 `8b06094c…38d7d` to `8644395d…40418`. Both proofs change with TH. Two
  derivations matched byte for byte, T included: a Python 3.12 standard-library script, and a scratch Go test through
  the committed `handshake.Transcript`, `Extend` and `MAC`. The script also reproduced V1, V2 and the old C1 to C3 as
  committed. Each derivation's check was seen to fail on a planted wrong value.
* **Not changed.** No wire member, label, flow step, schema file or `schemaHash`; no other row's outcome; no phase
  boundary. 218 rows: 215 decided, 2 out of scope, 1 open (A27).

**Amendment 2026-12-22: record pass 23 (A27 decided; the review's seven cases).**

The front matter stays `accepted`. No row is open.

* **Trigger.** Row A27 asked whether the moved transcript needed a review of its own. An independent review, working
  from the record text alone, re-derived the 29 recorded values of V1, V2 and C1 to C3, old and new, and each matched;
  V2 with `TH₁` in hex did not, which settles that `LP(TH₁)` is over the raw digest. It rebuilt 200,000 random
  transcripts exactly and found no proof replayable across HFSC and CSSA (`<scratch>/a27-review/rederive.out`,
  `injectivity.out`, each "FAILURES: none"). It found seven missing cases in the hooks and the decoder, not in the
  transcript; its `encoding/json/v2` probe showed `null` decoded as an absent member (`probe.out`, line 1).
* **Owner rulings, 2026-12-22, verbatim.** "Accept all seven (Recommended)". Then, on the next phases: "start HFSC P4
  alongside CS2".
* **Decided.** A27: independently re-derived. The seven cases: (1) a hook panic closes silently, 0044 G44; (2) the
  nil-hook case, A28; (3) `null` and the schema against the decoder, A24 and 0044 G42; (4) a credential that changes
  between hello and auth, A29 and 0044 G41; (5) `found && UsableHello`, 0044 G37; (6) an unlisted or repeated entry
  under echo, 0044 G38; (7) the label rule, A1 and 0044 G35. 0044's side is its record pass 21.
* **Re-approval of record pass 22.** Record pass 22 was pending re-approval while A27 was open, and the PLAN's CS2
  waited for "the owner rules A27, re-approves this PLAN and approves the PS amendment, and gives a new `do phase CS2`".
  The owner ruled A27 ("Accept all seven (Recommended)"), and said "start HFSC P4 alongside CS2". The coordinator reads
  the second as the re-approval and the `do phase CS2`, effective once these rows are recorded and the records check
  passes; that reading is the coordinator's, recorded here as such.
* **Changed.** Frontmatter `consulted`; section 7 (a dated note); A.9 (dated notes after the step table and after the
  review paragraph); rows A1 and A24 amended; A27 decided; A28 and A29 added, decided; Confirmation; the state table's
  dated note. 220 rows: 218 decided, 2 out of scope, 0 open.
* **Not changed.** No wire member, label, flow step, schema file or `schemaHash`; C1 to C3; no phase boundary.

**Amendment 2026-12-22: record pass 24 (the exporter becomes `fleet/cssa/export`).**

The front matter stays `accepted`. No row is open.

* **Trigger.** The PLAN's CS2 part (a) pass 2 stopped before the exporter. Section 2 had `cssa` import
  `cssa/internal/export`, but the exporter needs `cssa/wire`: `CSSAProtocol()` (row A28), the schema hash its hello
  offers, and A.4's DTOs. `wire` imports `cssa`, so `cssa` → `export` → `wire` → `cssa` is a cycle; a scratch probe
  gave `import cycle not allowed`, exit 1 (the PLAN's pass 2 entry).
* **Owner ruling, 2026-12-22, verbatim.** "Public cssa/export package (Recommended)".
* **Decided.** The exporter is the public package `fleet/cssa/export`. It imports `cssa` and `wire`; `cssa` does not
  import it. A host's `main` calls `export.New(engine, options)`, with the options `cssa.ExporterOptionsFromEnv`
  returns. `New` attaches the exporter through `(*Engine).AttachExporter`, gated by `core.Key` as `AddCollector` is,
  so the engine starts it at `Run`, hands it every admitted record without blocking, drains it at section 12's step 3,
  and reports it in `Health.Upstream`. `CSSAProtocol()` stays in `wire`, as row A28 has it.
* **Changed.** Frontmatter `consulted`; section 2 (the tree, the import paragraph, the public surface); section 12's
  first sentence; A.7 (`Options.Exporter` struck; `export.New` and `AttachExporter` added); row X5 (a dated note); the
  state table's dated note. 220 rows: 218 decided, 2 out of scope, 0 open.
* **Not changed.** No row's outcome; no wire member, label, schema file or `schemaHash`; section 8's exporter
  behaviour; no phase boundary.

**Amendment 2026-12-22: record pass 25 (P2's floor in `logs.Handler`; three built behaviours made rows).**

The front matter stays `accepted`. ~~Record pass 25 is pending re-approval while rows P11, P12 and D18 are open, as
record pass 22 was (Confirmation, "every open row ruled").~~ *Same day:* the owner ruled P11, P12 and D18 (below,
"Ruled the same day"); no row is open.

* **Trigger.** The PLAN's CS2 part (a) pass 3 built every part (a) row but P2 and stopped on two missing cases. (1)
  Section 8 names P2's three steps, but no record gave the high-water mark, the recovery point, how far the export
  frequency drops, or where the admission floor applies: an exported log record below it already holds a `seq`, and
  only `superseded` and `shed` are producer gap reasons. (2) Three behaviours were built the strictest way with no row:
  F34, delta follow-up 4 and F39.
* **Owner rulings, 2026-12-22, verbatim.** On (1): "Floor in logs.Handler". The option's stated cost was "changes the
  logs API and pulls 0047 work forward". The recommendation it displaced (high water at 75 % of a lane's queue,
  recovery below 50 %, the floor raised to INFO before queueing and reported as `shed`, the cadence doubling up to
  30 s) is not adopted. On (2): "Make them rows + tests (Recommended)". On the phase: "Allow a fourth pass
  (Recommended)" (the PLAN's deviation entry).
* **Decided.** P9: the floor applies in `logs.Handler`. The engine holds `core.AdmissionFloor`, and the exporter sets it
  from its log lane's queue. A floored record takes no `seq` and needs no gap reason. `Engine.Emit` is not floored, and
  no public signature changes. P10: CS2 builds the engine-held floor and its composition with the handler's own level;
  0047's LV1 keeps the configured floor (`InitialFloor`), the dial and `TestPressureComposesWithDial`. D16:
  `Health.Upstream` is the default session's state. D17: a non-integer `ExpectedInterval` is `ErrInvalid`, never
  rounded. A30: only one of the endpoint and the credential is `ErrInvalid`, and nothing is exported.
* **Open.** P11 (the high-water mark, the recovery point, and which lane drives which step) and P12 (the
  export-frequency step): the ruling set neither, and this pass does not choose them. D18 (`LastExportSuccess` while
  only the log session acknowledges), found while writing D16. All three go to the owner in one prompt.
* **Ruled the same day (2026-12-22), verbatim.** P11 and P12: "75% high water, recover below 50% (Recommended)". Each
  lane's high water is 3,072 of its 4,096 unsent records, and it recovers below 2,048. The log lane raises the floor to
  INFO. The default lane doubles its 1 s cadence at each tick up to 30 s, while coalescing shrinks its queue. Shedding
  stays the queue's own, and recovery restores the lane at once. D18: "Default session only (Recommended)".
  `LastExportSuccess` follows the default session, as `Upstream` does. The three rows are decided, each with its test
  and plants, and built in the PLAN's CS2 part (a) pass 4.
* **Grounding.** At `8d9cf57`: `fleet/cssa/logs/logs.go` (`Enabled` reads only the handler's `Level`; `Handle` emits
  with no level check; neither changed by pass 3) and `fleet/cssa/engine.go`'s `Emit`, where `seq` is given. At pass
  3's uncommitted tree: `fleet/cssa/export/lane.go:442-480`, `:534` and `:574`, `export.go:92-97` and `:229-241`,
  `fleet/cssa/credential.go:149-160` and `fleet/cssa/internal/core/core.go:77-93`.
* **Changed.** Frontmatter `consulted`; section 8 (the high-water row of the pressure table, and a dated bullet under
  "Pressure and the log-level dial"); the state table's dated note; P2 (a dated note); rows P9 to P12, D16 to D18 and
  A30 added; A.7 (`logs.HandlerOptions`, `LogExportOptions`); Confirmation; More Information (F34, F39 and delta
  follow-up 4 annotated). ~~228 rows: 223 decided, 2 out of scope, 3 open (P11, P12, D18).~~ *Same day:* 228 rows,
  226 decided, 2 out of scope, 0 open.
* **Not changed.** No wire member, label, schema file or `schemaHash`; A.8's `cssa.policy.changed` payload; no
  other row's outcome; no phase boundary. 0047's MADR gains a dated note (its own record pass 11) and no row.

**Amendment 2026-12-23: record pass 26 (`cssa.policy.changed` registered by `export.New`; P9's `Handle` checks both; W15's test).**

The front matter stays `accepted`. No row is open. 0047's MADR gains no row and no note: its LV1 reports the floor in
force as 0046 row Q26 has it, and P11's `info` before LV1 is 0046's.

* **Trigger.** The PLAN's CS2 part (a) pass 4 built P9, P10, D16, D17, A30 and D18 and stopped on a missing case in P2,
  P11 and P12: each says a policy change "emits one `cssa.policy.changed`", but `Engine.Emit` refuses an event whose
  schema is not registered, the engine pre-registers only its metric templates, and no row said who registers CSSA's own
  event. Three details went with it: the event's `admissionFloor` before 0047's LV1, what `shedding` reports, and whose
  interval a log-lane event carries. The pass also found `TestLogGapsOnlyAppend` (W15) intermittent, and built P9's
  `Handle` against its wording (pressure floor only) to keep L11's test.
* **Owner rulings, 2026-12-23, verbatim.** On the missing case: "export.New registers it (Recommended)"; the option
  read "export.New registers the event's schema (a different document under that name returns ErrConflict); the floor
  reads 'info' until LV1; shedding means the queue is full; the interval is the default lane's. One record pass, then
  pass 5 with 9 planted bugs." On W15's test: "Fix the test (Recommended)". On P9: "Handle checks both", which is not
  the recommended option. On the phase: the first option named "then pass 5", so a fifth pass of part (a) is allowed
  (the PLAN's Deviation 3).
* **Decided.** P13 (new): `export.New` registers wire's committed `cssa.policy.changed` document before it attaches;
  the same document is a no-op, another document under the name is `ErrConflict` with nothing attached. P11 (amended):
  `admissionFloor` is `info` until LV1, `shedding` is the lane's queue being full, `exportIntervalSeconds` is the default
  lane's cadence, emitted through `Engine.Emit` with scope name `cssa`. P9: confirmed as written, `Handle` checks the
  handler's level floor and the pressure floor, and pass 4's floor-only `Handle` is reverted; L11's `TestSeverityMapping`
  changes to set the handler's level to `slog.Level(math.MinInt)` and keeps every case and assertion. W15: the test waits
  for the gaps-only timer to start; the exporter is unchanged. The engine does not pre-register CSSA's own events.
* **Grounding.** At `b885a26`: `fleet/cssa/wire/schema.go:116` (`FleetEventSchemas`). At pass 4's uncommitted tree (CS2's
  own code): `fleet/cssa/engine.go:473-475` (the engine's own diagnostics, scope name `cssa`) and `:573` (`validate`'s
  refusal), `fleet/cssa/catalog.go:285` (the schema conflict), `fleet/cssa/export/export.go:66-75` (`New`),
  `fleet/cssa/export/lane.go:395-396` (`gapsSince`), `fleet/cssa/logs/logs.go:74`, `:83` and `:105` (`Enabled`, `floored`, `Handle`),
  `fleet/cssa/logs/logs_test.go:139-175` (`TestSeverityMapping`) and `fleet/cssa/export/logs_test.go:215-250`
  (`TestLogGapsOnlyAppend`).
* **Changed.** Frontmatter `consulted`; section 8 (the high-water cell); A.7 (`export.New`); the state table's dated note;
  rows P2, P9, P11, L11 and W15 (dated notes or amended cells); row P13 added. ~~228 rows: 226 decided, 2 out of scope,
  0 open.~~ 229 rows: 227 decided, 2 out of scope, 0 open.
* **Not changed.** No wire member, label, schema file or `schemaHash`; A.8's `cssa.policy.changed` payload; no phase
  boundary; no row of 0047.

**Amendment 2026-12-23: record pass 27 (the code review of CS2 part (a) pass 5: no busy wait without a session, catalog puts under the request deadline, `Shutdown` by its context, `connecting` for an installed session only; the default lane's full queue open).**

The front matter stays `accepted`. One row is open, P14, and nothing builds it until it is ruled, as with record pass 25's open rows. 0047's MADR gains no row and no note.

* **Trigger.** A full code review of the PLAN's CS2 part (a) pass 5 returned FIX REQUIRED. Critical: with no session, both lanes' senders loop without waiting until the next connection attempt (`lane.go:829-836` and `:843-845`, with `pump` at `:719-722`, in pass 5's tree; a probe counted 388,031 passes in 100 ms). Important: a `cssa.catalog.put` has no deadline (`conn.go:139-146`), and the drain waits for the sender before closing the session (`lane.go:903-907`), so `Shutdown` can hang past its context (a probe: still blocked 5 s after a 300 ms context). Also: the default lane's `shedding` is always false, because it sheds at 3,687 and never reaches 4,096; `onLost` sets `connecting` for a session never installed (`lane.go:638-640`); and, open question 5, the default lane is not judged while its session is down.
* **Owner rulings, 2026-12-23, verbatim.** "Pass 6: fix both + tests (Recommended)"; the option read "Wake for export ticks only while a session is up; bound catalog requests by the 10 s request deadline and close the lane's connection before waiting on shutdown. Each red first on a planted bug, with a CPU-spin test. Also fix the minor 'connecting' state race." On shedding: "Pass error class through", which is not the recommended option; the option read "Let error-class records use the 10% reserve so the lane can reach 4,096; shedding then means truly full. Behaviour change in export.go."
* **Decided.** D19 (new): with no session, a lane waits for its next connection attempt and, on the log lane, its pressure tick; the export tick, the log and gaps-only timers, request deadlines and the heartbeat count only while a session is up. Open question 5 is settled by P12's own words: no export tick runs without a session, so the default lane is neither judged nor stepped while its session is down (P11 and P12 notes; no new ruling). D20 (new): a catalog put is bounded by the 10 s request deadline on the engine's clock. X9 (new): a lane's drain ends a dial or handshake in progress, closes its session and any session being opened, then waits for its sender, so `Shutdown` returns by its context. D21 (new): only the installed default session's loss sets `connecting`.
* **Open.** P14 (new): the shedding ruling rests on default-channel records being error class, and none is: the engine marks only log records at ERROR or above (`engine.go:650-653`), which go to the log lane. Passing the flag through changes nothing on the default lane. The question goes to the owner with three options (the PLAN's CS2 part (a) pass 6).
* **Grounding.** Pass 5's uncommitted tree on `b885a26`: `fleet/cssa/export/lane.go:269-270` (the reserve), `:638-640` (`onLost`'s state), `:719-722` (`pump` without a session), `:829-836` and `:843-845` (`nextWakeLocked`), `:881` (`run`'s wait) and `:903-907` (`drain`); `conn.go:139-146` (`call`); `export.go:184-195` and `:204` (`Enqueue`); `fleet/cssa/engine.go:650-653` (error class).
* **Changed.** Frontmatter `consulted`; the state table's dated note; rows P11 and P12 (dated notes); rows D19, D20, D21, X9 and P14 added. ~~229 rows: 227 decided, 2 out of scope, 0 open.~~ 234 rows: 231 decided, 2 out of scope, 1 open (P14).
* **Not changed.** No wire member, label, schema file or `schemaHash`; A.8's `cssa.policy.changed` payload; P1's reserve; no phase boundary; no row of 0047.

**Amendment 2026-12-23: record pass 28 (the PLAN's CS2 part (a) pass 6: no reserve on the default lane; no busy wait for a heartbeat with a request in flight or for a flush with no outbox room).**

The front matter stays `accepted`. No row is open. 0047's MADR gains no row and no note.

* **Trigger.** The PLAN's CS2 part (a) pass 6 stopped on P14: the ruling "Pass error class through" rests on default-channel records being error class, and none is. Its scratch probe of pass 6's code, with a session up and the clock fixed, found two more busy loops: a heartbeat due while a request is in flight (337,110 passes in 100 ms) and a log record past its flush while the outbox is full (269,181 passes in 100 ms).
* **Owner rulings, 2026-12-23, verbatim.** "No reserve on the default lane (Recommended)" (P14; the option, as the PLAN's pass 6 put it: the default lane admits to 4,096, so its `shedding` means truly full, and P1's 10 % reserve stays for ERROR and FATAL log records, which only the log lane carries). "Rows + loop-count tests (Recommended)" (the two loops; the option: a decided row for each, each wake counted only when it can do work, with a test that counts loop passes rather than a clock, each red first on a plant). The owner's choice named a seventh pass of part (a) (the PLAN's Deviation 5).
* **Why the earlier ruling is superseded for the default lane.** Only log records at ERROR or above are error class (`fleet/cssa/engine.go:650-653`), and `Enqueue` sends log records to the log lane only (`fleet/cssa/export/export.go:184-195`). Passing the flag through to the default lane (`export.go:204`) would have left it shedding at 3,687 and its `shedding` false.
* **Decided.** P14 (was open): the default lane has no reserve and admits to 4,096; the log lane keeps P1's 10 % reserve. D22 (new): the heartbeat's wake counts only with nothing in flight. D23 (new): the log flush's wake counts only while the outbox has room for the oldest queued record. P1, W13 and P11 gain dated notes; W13's test emits 4,200 records, past the default lane's 4,096, and keeps its assertions.
* **Grounding.** Pass 6's uncommitted tree on `b885a26`: `fleet/cssa/engine.go:650-653` (error class); `fleet/cssa/export/export.go:184-195` and `:204` (`Enqueue`); `fleet/cssa/export/lane.go:280-281` (the reserve in `enqueue`), `:830-831` (`pump`'s heartbeat, none with a request in flight), `:889-890` (the flush's wake), `:896-898` (the heartbeat's wake) and `:443-446` (`formLogsLocked`, nothing formed without room).
* **Changed.** Frontmatter `consulted`; section 8 (the pressure table's logs row; liveness); the state table's dated note; rows P1, W13 and P11 (dated notes); row P14 decided; rows D22 and D23 added. ~~234 rows: 231 decided, 2 out of scope, 1 open (P14).~~ 236 rows: 234 decided, 2 out of scope, 0 open.
* **Not changed.** No wire member, label, schema file or `schemaHash`; A.8's `cssa.policy.changed` payload; the engine's error class; the queue's 4,096 and P11's marks; no phase boundary; no row of 0047.

**Amendment 2026-12-23: record pass 29 (the PLAN's CS2 part (a) pass 7's probe: a log record that fits a batch alone but not with its scope stalls the log lane).**

The front matter stays `accepted`. No row is open. 0047's MADR gains no row and no note.

* **Trigger.** A scratch probe of pass 7's code with a 5,000-byte collector frame (batch limit 392) and a 355-byte log record: the shed test (`fleet/cssa/export/lane.go:450`) counts the record's size alone, the batch test (`:470`) adds its scope's bound (`scopeBytes`, `:495`), so the record is neither shed nor sent; an empty batch returns at `:486` with it queued, and `logRoomLocked` (`:503`) still reports work. 65 loop passes after 5 s, no append sent. Reachable when `maxFrameBytes` is about 21 KiB or less (the floor is 4,096, `fleet/cssa/export/conn.go:276`); not at the default or 64 KiB frames.
* **Owner ruling, 2026-12-23, verbatim.** "Shed it, counting the scope (Recommended)"; the option: in `formLogsLocked`, shed a record when its size plus scope can't fit even alone; it takes the existing shed-and-gap path; one condition, a row, the probe as a test, and a planted bug. The ruling names an eighth pass of part (a) (the PLAN's Deviation 6).
* **Decided.** D24 (new): such a record is shed with a `shed` gap; one condition (`shedsLocked`) serves the batch former and `logRoomLocked`.
* **Grounding.** Pass 7's uncommitted tree on `fb6eba4`: `fleet/cssa/export/lane.go:437-439` (the batch limit), `:450` (the shed test), `:470` (the batch test), `:486` (the empty batch's return), `:495` (`scopeBytes`) and `:503` (`logRoomLocked`); `fleet/cssa/export/conn.go:276` (the frame floor).
* **Changed.** The state table's dated note; row D24 added. ~~236 rows: 234 decided, 2 out of scope, 0 open.~~ 237 rows: 235 decided, 2 out of scope, 0 open.
* **Not changed.** No wire member, label, schema file or `schemaHash`; the record limit's shed (W-rows); the 4,096-byte reserve and 512 margin; no phase boundary; no row of 0047.

**Amendment 2026-12-24: record pass 30 (the PLAN's CS2 part (b) pass 1: the collector's ingress, the instance lock, the endpoint's names, the cross-source read, the ring's trim and run cap, and W3's window).**

The front matter stays `accepted`. No row is open. 0047's MADR gains no row and no note; 0044's MADR gains rows G78 to G80 (its record pass 30).

* **Trigger.** The PLAN's CS2 part (b) pass 1 stopped at step 0, before any code, on six cases (its entry, "Phase CS2, part (b), pass 1"): (1) the collector could not validate or store a producer's records through `cssa`; (2) S11's merge had no read; (3) A13's dead instance had no lock to read; (4) PS's listener named CSSA's endpoint for HFSC; (5) D13 and follow-up 4 needed `internal/ring`; (6) W3's previous-release window was vacuous.
* **Owner rulings, 2026-12-24, verbatim.** "Gated ingress method in cssa (Recommended)" (1). "Build lock; add ipc name setting (Recommended)" (3 and 4). "All three as recommended (Recommended)" (2, 5 and 6). "Record pass, then build all (Recommended)" (the order: this record pass; then a fresh reviewer's missing-case review of part (b); then part (b)'s pass 2 builds the whole of part (b)).
* **Decided.** S31 (new): `OpenIngress` and `Ingress`, one code path with `Emit`. A31 to A34 (new): the instance `LOCK`, absent, held, stale and concurrent, built in part (b). A35 (new): the janitor, built in CS3. D25 (new): the run list capped at 4,096 runs a partition, a dropped run raising the expiry floor. S11, W3, A13 and D13 amended (the `*` read; the seam, with the N−1 half vacuous as S24's; dead as a free or absent `LOCK`; `Trim`). 0044's G78 to G80: `ipc.Config.EndpointName`, set to `cssa`.
* **Grounding, at `042e3da`.** `fleet/cssa/engine.go`: `Run` `:221`, its directory error `:242-246`, the instance directory and `VERSION` `:257-263`, the directory removed at `Shutdown`'s end `:336-338`, `AttachExporter` `:387`, `Emit` `:446`, `validate` `:558`, `ingest` `:615`; `fleet/cssa/catalog.go`: `prepareCatalog` `:178`, `parseSchemas` `:231`, `checkCatalog` `:265`, `registerCatalog` `:315`; `fleet/cssa/internal/core/core.go`: `Key` `:34`, `Mint` `:38`; `fleet/cssa/internal/ring/ring.go`: `Stats` `:93-97`, the run type `:132-138`, `Append` `:224`, `evictOldest` `:253-274` (the run appended at `:272`), `prune` `:278`; `fleet/cssa/wire/protocol.go`: the accepted hash set `:74`, `preLookup` `:206`; `fleet/internal/ipc`: `Config` `ipc.go:56-65`, `listen_unix.go:66`, `:69`, `:76`, `listen_windows.go:54`; `fleet/hfsc`: `lockFile` `sys_unix.go:19` and `sys_windows.go:13` (unexported), `takeLock` `store.go:342` (the `LOCK.new` rename), `probeDead` `janitor.go:63`. This record's `SeriesReadParams` row (A.4) and section 9's lock sentence hold as the stop cited them.
* **Choices this pass made within the rulings, for the missing-case review.** The names (`OpenIngress`, `Ingress`, `Checked`, `Stamp`; `ipc.Config.EndpointName` and `ErrEndpointName`; `(*Ring).Trim`, `ring.MaxRuns`, `Stats.RunsDropped`); the lock primitives in a new `fleet/cssa/internal/lock`; the cap of 4,096 runs and the expiry floor (D25); the member `notMerged`, and `derived` refused with `*` (S11); the janitor's phase, CS3, before CSSA's tag (A35); an endpoint name of `^[a-z][a-z0-9]{0,15}$` (0044 G80).
* **Changed.** Frontmatter `consulted`; section 6 and section 9 (dated notes); A.4 (`SeriesReadParams` / `Result`); A.7 (`OpenIngress`, `Ingress`, `Checked`, `Stamp`; `query.SeriesQuery`); the state table's dated note; rows S11, W3, A13 and D13 amended; rows S31, A31 to A35 and D25 added. ~~237 rows: 235 decided, 2 out of scope, 0 open.~~ 244 rows: 242 decided, 2 out of scope, 0 open.
* **Not changed.** The handshake, its labels and vectors; every wire member but the series read's; part (a)'s built rows; X5 (`fleet/cssa/internal/lock` holds no `cssa` type); no row of 0047.

**Amendment 2026-12-24: record pass 31 (the missing-case review of CS2 part (b) after record pass 30).**

The front matter stays `accepted`. No row is open. 0047's MADR gains no row and no note; 0044's MADR amends G80 (its record pass 31).

* **Trigger.** Deviation 7's order: a fresh reviewer's missing-case review of CS2 part (b), against this record and 0044's after record pass 30, with no code. Verdict GAPS: blockers G1 (D25's expiry floor against the records the error partition still holds), G2 (no member hands a source's stores, catalog or descriptor hashes to the gateway reader) and G3 (ingress closed when `Shutdown` begins, `Emit` at its step 2); undecided cases G4 (a source's stores after `Close`, a reopen, a respawn's changed descriptor hash), G5 (a foreign or reused `Checked`), G6 (`collect` started before `Run` takes the `LOCK`), G7 (a failed probe open; the Windows remove under a probe) and G8 (`value` under `*`; which instance counts); A34's first plant, which a probe loop catches only by chance; minor items M1 to M4; four choices of record pass 30 left for confirmation.
* **Owner rulings, 2026-12-24, verbatim.** "All three as recommended (Recommended)" (G1, G2 and G3). "All three as recommended (Recommended)" (G4, G5 and G6). "All as recommended (Recommended)" (G7, G8, A34's plant and the minor items M1 to M3). "Confirm, count runs in the cap" (the four choices, and the run lists counted inside the 128 MiB total).
* **Decided.** G1: D25 amended; the cap evicts both partitions' records up to the dropped run, so R1's rule holds with no separate floor; D13's one exception; `TestEvictionRunsBounded` gains an error-class leg and its plant. G2: row S32, `(*Ingress).Stores` and `query.NewGatewayReader`. G3: S31 amended, gated on `callersClosed`. G4: row D26. G5: row S33. G6: row A36, `core.Stores.LockReady`; A31 amended. G7: row A37; A34 and A35 amended for Windows. G8: S11 and A.4 amended. A34's plant: `fleet/cssa/internal/lock`'s step hook (A34 amended). M1 and M2: S31 and A.7 amended. M3: 0044's G80 amended. Run lists in the total: row D27, with D13 amended.
* **Confirmed** ("Confirm, count runs in the cap"). The janitor in CS3 (A35). The 4,096-run cap with G1's rule (D25). The endpoint name rule `^[a-z][a-z0-9]{0,15}$` with `hfsc` and `broker` reserved (0044's G80). The names `OpenIngress`, `Ingress`, `Checked`, `Stamp`, `EndpointName`, `ErrEndpointName`, `Trim`, `MaxRuns` and `RunsDropped`, with G2's `(*Ingress).Stores` and `query.NewGatewayReader` and G5's binding of a `Checked` to its `Ingress` added.
* **Grounding, at `042e3da` (HEAD).** `fleet/cssa/engine.go`: `Run` `:221-246`, `lc = lcShutdown` `:278`, `callersClosed` set at step 2 `:310`, the single `RemoveAll` `:336-338`, `Emit`'s `callersClosed` check `:447`, `Fits` before any store `:656`, the discarded descriptor lookup `:661`; `fleet/cssa/catalog.go`: `checkCatalog`'s 3004 on a changed hash `:265-275`; `fleet/cssa/internal/core/core.go`: `Stores` `:105-128`; `fleet/cssa/internal/ring/ring.go`: `Stats` `:93-95`, `oldestLocked` `:182-191`, `evictOldest` `:253-274`, `prune` `:278-287`, the read with no cursor `:312`, the expiry check `:317`; `fleet/cssa/query/query.go`: `NewReader` `:57`, its one store `:61`; `fleet/cssa/query/series.go`: `groups()` and its instance filter `:95-99`, the engine's catalog `:158`, `groupPoints`'s `value` refusal `:214-217`; `fleet/hfsc/store.go`: `hooks.step` `:27-32`, called at `:379-380`; `fleet/hfsc/sys_windows.go`: `retryableRemove` `:62`; `fleet/hfsc/janitor.go`: `probeDead` `:63`. The review's cites held at HEAD.
* **Choices this pass made within the rulings, for the build's review.** `PutCatalog`'s instance argument (D26); the `core.Stores` members `Source`, `Descriptor` (the descriptor held as `any`), `LockReady` and `LockErr`; `NewGatewayReader` in `query` (the review offered `query` or `collect`); a second `Store` refused whatever the first returned (S33); `Shutdown` before `Run` closing `LockReady` with `ErrClosed` (A36); the cap read for either partition's list (D25); `ring.RunCost`, `Stats.RunBytes`, `Trim`'s net return and the trim's end when a `Trim` frees nothing (D27); a released source answering as a missing ring, and a reopen after the hour taking a new generation (D26); each source's current instance counted (S11); the emergency line kept on a refused Windows remove (A37).
* **Changed.** Frontmatter `consulted`; the state table's dated note; A.4 (`SeriesReadParams` / `Result`); A.7 (`OpenIngress`, `Ingress`, `Checked`, `query.SeriesQuery`; the `query` names); rows S11, S31, A31, A34, A35, D13 and D25 amended; rows S32, S33, A36, A37, D26 and D27 added. ~~244 rows: 242 decided, 2 out of scope, 0 open.~~ 250 rows: 248 decided, 2 out of scope, 0 open.
* **Not changed.** The handshake, its labels and vectors; every wire member and the schema hash of record pass 30; part (a)'s built rows; X5 (`core.Stores` holds the descriptor as `any`, no `cssa` type); no row of 0047.
* **Follow-up, not ruled here.** The review's M4: `Stamp` has no `ChildGeneration` and no flag for a record stored without `seq`, which a captured stderr line needs. No part (b) row stores one; the phase that builds stderr capture amends A.7.

**Amendment 2026-12-24: record pass 32 (the owner's rulings on CS2 part (b) pass 2's stop).**

The front matter stays `accepted`. No row is open. 0044's and 0047's MADRs gain no row and no note.

* **Trigger.** CS2 part (b) pass 2 built eleven units whole (the gated ingress, the ring's trim and caps, the retention of a closed source's stores, the instance lock, `ipc.Config.EndpointName`) and stopped at a clean point: the collector itself, in `fleet/cssa/collect`, outgrew one pass. It reported two spelling choices outside the record and one missing case (a named source's derived series answered 3010 at the gateway, because `core.Stores` carries no manifests).
* **Owner rulings, 2026-12-24, verbatim.** "Two passes split by rows (Recommended)" (how the collector is built), "Add Stores.Manifests (Recommended)" (the derived series at the gateway), "Accept both; amend the record (Recommended)" (the lock's spelling; the test seams) and "Code review, then commit (Recommended)" (the eleven built units).
* **Decided.** Ruling 1: part (b)'s remaining rows are built in two passes, split by rows. Pass 3 builds the listener, the handshake server, credentials and sessions: S9; W1 (with `FuzzCSSAFrame`), W2, W4, W10; A3 to A7, A10, A11, A17 to A21, A24 to A26, A28, A29; S34 (new); the collector halves of A9 (the frame tap), A14, A16, D11, W6 and W14; the unfinished halves of W3 (`TestSchemaHashMismatch`), A31 (`TestInstanceLockAbsent`, the collector's start) and A36 (`TestCollectWaitsForLock`, with its `-race -count=50`). Pass 4 builds the method handlers, dedup, the run files, discovery and restart: W12, W17; A13, A22, A32, A33, A37; D1 to D3, D5 to D8, D12, D14, D15; P3, P5, P7; the collector halves of S18 to S22, L2, P4, W5, W13 and W15 (the cases at the collector's ingress); the unfinished half of S11 (the wire read of `*`). The owner authorised passes 3 and 4; each is a fresh agent, tests red first, plants in `scripts/plants/0046-cs2.json`, the timing tests at `-race -count=50` with `GOMAXPROCS=2` on the macOS machine, and a fifth pass of part (b) (a third after pass 2) is a stop for the owner. Ruling 2: row S34, `core.Stores.Manifests`, built in pass 3 (a member of the gated stores and the gateway reader, with no listener or handler; pass 4's derived read through the wire rests on it). Ruling 3: A31's mechanism is spelled with the standard library's `syscall` (`Flock` with `LOCK_EX|LOCK_NB`; `LockFileEx` and `UnlockFileEx` through kernel32, loaded with `syscall.NewLazyDLL`), not `golang.org/x/sys`, and X3 is unchanged (x/sys stays in `runtimemetrics` and `collect`); and part (b)'s Files list gains `SetStepHookForTest` (the exported setter of `fleet/cssa/internal/lock`'s unexported step hook, importable by `fleet/cssa` packages only), `fleet/cssa/export_test.go` and `fleet/cssa/lock_test.go`. Ruling 4: the eleven built units are reviewed by a fresh code reviewer and then committed; the push waits for the whole phase (K4's hosts and CS2's exit).
* **Not changed.** Every decided outcome of record passes 30 and 31, the wire, the schema hash, the handshake, part (a)'s rows, 0047's rows. The built units' plants and tests stand as pass 2 left them.
* **Changed.** Frontmatter `consulted`; the state table's dated note; rows A31 (the spelling, struck and annotated) and S34 (added). ~~250 rows: 248 decided, 2 out of scope, 0 open.~~ 251 rows: 249 decided, 2 out of scope, 0 open.

**Amendment 2026-12-24: record pass 33 (the owner's rulings on CS2 part (b) pass 3's stop items).**

The front matter stays `accepted`. No row is open. 0044's and 0047's MADRs gain no row and no note.

* **Trigger.** CS2 part (b) pass 3 built its 32 rows and stopped on two items. Gap b: the `*` series read grouped a source's series by the hash each was stored under (D26) but checked, transformed and computed every group against the source's current descriptor (`hashGroupOf(&hgs, sh, d)`, `fleet/cssa/query/gateway.go:207` at `87ea0b7`), so once a respawned instance's `PutCatalog` replaced a descriptor and before it stored, the earlier instance's series were read under the new descriptor; no row decided which descriptor an old hash's group is read with. Finding 4: pass 2's `TestInstanceLockConcurrent` failed on the Windows laptop in its 50-cycle leg's cleanup (`fleet/cssa/internal/lock/lock_test.go:142`, a sharing violation), because its prober could still hold the cycle's `LOCK` open. Finding 1: pass 3 changed `fleet/cssa/query/derived.go`, outside part (b)'s Files list.
* **Owner rulings, 2026-12-24, verbatim.** "Read each group with its own descriptor (Recommended)"; the option read: "Keep each stored hash's descriptor until its series expire; read each group against its own hash's descriptor. A record pass on D26 and S11, plus a leg and a plant." And "Fix the test; add the file (Recommended)"; the option read: "Fix the test so each cycle waits for the prober to let go, repeat the leg on Windows, and add query/derived.go to the Files list in the same record pass as gap b. Then the code review and commit."
* **Decided.** Ruling 1: D26 amended (a replaced descriptor kept under its hash while any held series names that hash; dropped at a later `PutCatalog` that finds no series of its hash, with D12's expiry once pass 4 builds it, and with the source's release; `core.Stores.DescriptorAt`; a hash with no descriptor; the memory, outside D27's ring total and bounded by the source's series cap) and S11 amended (each hash group checked, transformed and computed against its own hash's descriptor; a hash with no descriptor left out with `insufficientData`). Ruling 2: A34's test fixed (the prober probes under a mutex, under which each cycle clears the running directory before its remove), its outcome unchanged; the PLAN's part (b) Files list gains `fleet/cssa/query/derived.go`.
* **Choices this pass made within the rulings, for the build's review.** The member's name and shape, `DescriptorAt func(id, hash string) (d any, ok bool)`, beside S32's `Descriptor`; the prune at each `PutCatalog` of the source (the catalog cannot see the series, so the ingress names the hashes its series hold); a hash with no descriptor left out with `insufficientData`, not an error, so one racing series does not fail a fleet read; `notMerged` counting only the groups read; the kept descriptors outside D27's total.
* **Not changed.** The wire, its members and the schema hash; the handshake; every other decided outcome; the named-source series read, which reads the current instance's series against the source's current descriptor (see the follow-up below).
* **Follow-up, not ruled here.** A named-source series read (`source` a managed server, not `*`) has the same shape as gap b: it reads the source's current instance's series, which may be stored under a hash the catalog has since replaced (the window between a respawn's `PutCatalog` and its first record), against the current descriptor (`seriesOf(st, &d, &q)` in `fleet/cssa/query/gateway.go`). Ruling 1 names the `*` read only; the named read waits for the owner.
* **Changed.** Frontmatter `consulted`; the state table's dated note; rows D26, S11 and A34 (dated notes); A.7 (`query.SeriesQuery` / `query.SeriesResult`'s `core.Stores` note: `Manifests`, `DescriptorAt`). 251 rows: 249 decided, 2 out of scope, 0 open.

**Amendment 2026-12-24: record pass 34 (the owner's rulings on the code review of CS2 part (b) pass 3).**

The front matter stays `accepted`. No row is open. 0044's and 0047's MADRs gain no row and no note.

* **Trigger.** A fresh code review of CS2 part (b) pass 3 and its follow-up (pass 3's uncommitted tree on `87ea0b7`) returned FIX REQUIRED with no critical finding. Three findings needed a decision: a slow peer stalls `Shutdown`, `Revoke` and newest-wins, because `closeWith` notified one connection at a time on the caller's goroutine (`fleet/cssa/collect/conn.go:104-110`) and `Shutdown` checked its context only after its loop (`collect.go:366-385`); a hung reader holds one of the 8 reader slots, because the read deadline is cleared after auth (`conn.go:134`); and an export past `Check` under a hash can race a new instance's `PutCatalog`, whose prune drops that hash before the store records its series (`fleet/cssa/ingress.go:191-198`). The rest were straight fixes inside decided rows: no test of the envelope's `jsonrpc` (`conn.go:336`); the Windows run directory's DACL unchecked (`runfiles_windows.go:52`) with an empty test leg (`runfiles_windows_test.go:53`); no test of the prune's second condition (`fleet/cssa/catalog.go:444`); and three plant anchors of 0046-cs1 that match nothing (C8's "the first reading reported as a value", S4 and S22).
* **Owner rulings, 2026-12-24, verbatim.** "Parallel, bounded by ctx (Recommended)"; the option read: "Notify all connections in parallel; Shutdown/Revoke wait only until their ctx ends, then force-close the rest; supersede inside Authorize doesn't wait on the old session's notify. A row, a slow-peer test and a plant." "Idle timeout from heartbeat (Recommended)"; the option read: "A reader that sends nothing for 3 heartbeat intervals is closed with a reason code, freeing its slot. A row, a test on a fake clock and a plant." "Prune only unheld hashes atomically (Recommended)"; the option read: "PutCatalog prunes a kept descriptor only under the same lock Store uses, after checking no series holds its hash, so an in-flight store keeps its descriptor. A row, a race test (synctest) and a plant."
* **Decided.** Ruling 1: row A38 (the closes in parallel, bounded by the caller's context; `Revoke` takes a context and returns its error; newest-wins does not wait). Ruling 2: row A39 (a reader silent for 30 s on the engine's clock closed with the close reason `idle`, its slot freed). Ruling 3: row D28 (a per-source store lock held by `Store` across a metric record's descriptor read and series record, and by `PutCatalog` across its scan and prune).
* **Choices this pass made within the rulings, for the build's review.** A39's interval: 3 × section 9's default idle heartbeat (10 s), since a reader declares none. A39's reason code: the collector's close reason `idle`, with no `cssa.closing`, since the wire's three reasons do not fit and a fourth changes the schema hash (the brief allowed an existing code or one added through the record). A38: `Revoke(ctx context.Context, id string) error`, the shape of `hfsc.Store.Revoke`; a connection closed at the context's end keeps the call's reason. D28: the lock is a one-slot channel (durably blocking under `testing/synctest`), held only around a metric record's descriptor read and series record.
* **Amended with no ruling needed.** W1 (the `jsonrpc` member's cases and `FuzzCSSAFrame`'s envelope and params property), A20 (an existing Windows run directory is private when its DACL is protected and holds one allow entry, the current user's), D26 (the prune's second condition pinned; D28 closes the missing-descriptor path), A7 and A10 (notes for A38).
* **Not changed.** The wire, its members, the schema bundle and its hash; the handshake; every other decided outcome. The three re-anchored plants of 0046-cs1 keep their mutations (the PLAN's Deviation 11).
* **Follow-up, not ruled here.** A control session that sends nothing holds one of its credential's 2 slots the same way (A21); A39 names readers only.
* **Changed.** Frontmatter `consulted`; the state table's dated note; rows W1, A7, A10, A20 and D26 (dated notes); rows A38, A39 and D28 added. ~~251 rows: 249 decided, 2 out of scope, 0 open.~~ 254 rows: 252 decided, 2 out of scope, 0 open.

**Amendment 2026-12-24: record pass 35 (the owner's ruling on A39's reason code).**

The front matter stays `accepted`. No row is open. 0044's and 0047's MADRs gain no row and no note.

* **Trigger.** The build of record pass 34 closed an idle reader with the collector's close reason `idle` and no `cssa.closing`, a choice it put to the owner, since the wire's reasons were `superseded`, `revoked` and `shutdown` (`fleet/cssa/wire/dto.go:291`) and a fourth changes the schema hash.
* **Owner ruling, 2026-12-24, verbatim.** "Add 'idle' to the wire now (Recommended)"; the option read: "Add an 'idle' closing reason to the wire schema and send it before closing; the schema hash changes before any release, so no compatibility cost yet. A row amendment, a test and a plant."
* **Decided.** A39 amended: the idle reader is sent `cssa.closing` with reason `idle`, then closed. Section 6's method table and A.4's `ClosingParams` gain `idle`. The schema bundle and its hash change, generated by the wire package's own `-update` path; CSSA has no release, so W3 names no previous hash and no client is stranded.
* **Not changed.** Every other reason and member; the handshake's labels and the A.9 vectors, which carry a fixed `schemaHash`, not the bundle's; every other decided outcome.
* **Changed.** Frontmatter `consulted`; the state table's dated note; section 6's method table; A.4's `ClosingParams`; row A39. 254 rows: 252 decided, 2 out of scope, 0 open.

**Amendment 2026-12-24: record pass 36 (the owner's rulings on CS2 part (b) pass 4's seven stop items and on K4).**

The front matter stays `accepted`. No row is open. 0044's and 0047's MADRs gain no row and no note.

* **Trigger.** CS2 part (b) pass 4 and its review's fixes (the PLAN's entries, committed at `41b0958`) built 28 of the pass's 31 rows whole and stopped on seven items: D7 (a skewed batch's records neither flagged nor placed by receive time), D8 (no late-sample rule), D12's one-hour expiry, `cssa.snapshot.get`'s elements (still 3010), a silent control session holding one of its credential's 2 slots, a named-source series read with the replaced descriptor, and S21's collector plant "4 KiB + 1", withdrawn when it was not caught twice. Its exit check also found K4's "names `--need`" unmet by 18 `run-on-host --host` lines. Pass 4's delta review and its fixes left two more: the `firstSeq` sum's wrap (`fleet/cssa/collect/ingest.go:534,538`) and the Windows pointer rename's bound (`fleet/cssa/collect/discover.go:70-77`).
* **Owner rulings, 2026-12-24, verbatim.** "Flag + receive-time placement (Recommended)" (D7). "Decide 'closed' + refuse (Recommended)" (D8). "Add an expiry sweep (Recommended)" (D12). "Store full A.2 records" (the snapshot's elements; not the recommended option, which amended A.4 to `StateEntry` and `LatestPoint`). "control timeout 60s" (the silent control session; the owner's own answer, not one of the three options). "Same rule as '*' (Recommended)" (the named-source read). "Plant both; amend K4 (Recommended)" (S21's plant and K4's wording). And, for the order, "Record pass, then pass 5 (Recommended)".
* **Decided.** D7 amended: a ring header flag marks a skewed record, every read returns `skewed: true`, and a skewed metric sample is placed by receive time. D8 amended: a bucket is closed once the series holds a sample more than one 10 s bucket later; `Observe` refuses a late sample without moving the series' previous sample, and the engine counts it in `cssa.late_samples`. D12 amended: a sweep in `fleet/cssa/ingress.go` drops an exited instance's series an hour after its last record, on the engine's clock, with its window, its latest record and any kept descriptor no held series names. S35 added: the stores keep each entity's and each series' newest A.2 stored record (a new `fleet/cssa/internal/latest` table per source), charged as the ring charges records, bounded at 2 MiB a source and 32 MiB at the gateway inside D27's 128 MiB total, expiring with their entity or series; `cssa.snapshot.get` answers. A40 added: a control session silent for 60 s is sent `cssa.closing` with reason `idle` and closed. S36 added: the named-source read reads each series against its stored hash's descriptor, as S11's `*` read does. S21 amended: its collector plant is one mutation loosening both bounds (`fleet/cssa/validate.go:388`, `fleet/cssa/internal/state/state.go:102`) against an exact 4,097-byte payload, and 0046-cs1's S21 case is checked the same way. K4 amended: `run-on-host --host <alias>` satisfies it, quoting the owner's host-spreading rule; `--distro` stays excluded. W18 added under A.1's bound and S3, with no ruling needed: a `firstSeq` whose batch would pass the `seq` bound is 3005.
* **Choices this pass made within the rulings, for the build's review.** D7: "placed by receive time" read as the window's bucket and the series' latest-record order; a state record stays ordered by its revision. D8: "closed" measured against the series' newest bucket, not the receive time, so a replay after an in-process restart is late only behind its own series; the fine tier's 10 s width at every age. D12: the option's condition (an instance not current and an hour since the series' last record); the sweep's triggers (`Store`, `OpenIngress`, a reader's take of the stores) and its 10 s throttle. S35: the table's package and its `core.Stores` member; the ring's charge; the 2 MiB and 32 MiB budgets and P4's rejection over them; a replacement always kept, with its residual; `query.Snapshot`'s elements as `StoredRecord`, since A.7 names `query.Snapshot` as A.4's members. A40: any frame is activity, as for A39.
* **Memory cost (S35).** At most 2 MiB a source and 32 MiB at the gateway, a quarter of D27's 128 MiB, taken from ring capacity only when the rings are full. A gauge or sum record encodes to about 0.3 to 0.5 KiB, so a source's 2,000 series cost about 0.6 to 1 MiB; a state record is at most about 15 KiB, so 500 large entities reach the budget before the cap. A replacement that grows a kept record is kept past the budget; that residual counts in D27's total and trims rings.
* **Follow-ups.** W18 (the `firstSeq` wrap) is cheap, one check, one test and two plants, and is a pass 5 row. The Windows pointer rename retries 20 times 25 ms apart (about 0.5 s, `fleet/cssa/collect/discover.go:70-77`), so a dashboard that holds `current.json` open longer fails `Start`; its remedy (a longer bound, a pointer write that does not fail `Start`, or readers that open with `FILE_SHARE_DELETE`) is a decision for the owner, so it is a later follow-up (the PLAN's Follow-ups for review, item 10), not a pass 5 row.
* **Not changed.** The wire, its members, the schema bundle and its hash (`wire.SnapshotGetResult` already carries stored records, `fleet/cssa/wire/dto.go:165-166`, and `ClosingParams` already holds `idle`); the handshake; every other decided outcome.
* **Changed.** Frontmatter `consulted`; the state table's dated note; rows D7, D8, D12, S21 and K4 (dated notes); rows A39, P4, D26 and D27 (pointer notes); rows S35, S36, W18 and A40 added; section 9's Sizes; A.4's `SnapshotGetParams` / `Result`; A.7's `query` list. 258 rows: 256 decided, 2 out of scope, 0 open.

**Amendment 2026-12-24: record pass 37 (the owner's rulings on the gateway total's missing trim and on pass 5's code review).**

The front matter stays `accepted`. No row is open. 0044's and 0047's MADRs gain no row and no note.

* **Trigger.** CS2 part (b) pass 5 (the PLAN's entry, committed at `4ee8615`) found that `trimRings` (`fleet/cssa/collect/capacity.go:42`), D13's gateway trim, has no caller outside its tests, so D13's, D27's and S35's 128 MiB total held only for the function. Pass 5's code review confirmed it (`latestBytes`, `:26`, has no caller at all) and found three test gaps: D12's "at most once per 10 s" guard (`fleet/cssa/ingress.go:209`) is untested, since `if false {` in its place passed every test; D12's expiry leg (`fleet/cssa/collect/pass5_test.go:383-387`) checks that the swept window's key is gone but not that its bytes came back to the budget; and the PLAN's plant case "S31 the Ingress's lock removed" sets `CGO_ENABLED=0` beside `-race`, which Linux refuses ("-race requires cgo").
* **Owner rulings, 2026-12-24, verbatim.** "Record pass, then a fix pass (Recommended)" (the trim: a record row decides its call site and locking, then a small fix pass with a test that the total stays under 128 MiB, and a plant). "Fix with the trimRings work (Recommended)" (the three test gaps, in the same pass: drop `CGO_ENABLED` from the S31 case; a plant for the 10 s guard; the bytes-returned check in the expiry test).
* **Decided.** D29 added: the trim runs in the collector's `ingest`, once after each batch that stored a record, over every kept source's rings and latest records, under a collector trim lock taken before `c.mu` and never under a store lock; no clock limit. D12 amended (test only; its outcome is unchanged): `TestSweepAtMostEvery10s` pins the 10 s limit, and the expiry leg checks the window bytes fall by the swept window's cost, each with plants. D13, D27 and S35 gain pointer notes to D29. The S31 case's `env` is a PLAN change (its Deviation 14), not a row change.
* **Choices this pass made within the rulings, for the build's review.** The option's example ("after each store on the ingress path, under the store lock, rate-limited") is read for its intent, and two of its parts are not taken. The trim runs after each stored batch rather than after each record, since a batch is the unit `ingest` stores and a trim per record would take every source's stores up to 256 times a batch. It does not run under the store lock, because that lock is one source's while the total spans every source, and the order `c.mu` before `e.mu` and a store lock already holds in `ingressFor` and `sourceStores`. Its rate is per stored batch, not per interval of the engine's clock, because a clock limit makes 128 MiB a soft figure, exceeded by everything stored between trims. The trim takes the sources in managed-server name order, so its choice on a tie is stable.
* **Not changed.** D13's trim rule, D27's charges, S35's budgets and every other decided outcome; the wire; the 10 s sweep limit and the hour of D12; the window budget's accounting (`window.Store.Used` only reads it).
* **Changed.** Frontmatter `consulted`; the state table's dated note; row D29 added; row D12 (a dated note in its test cell); rows D13, D27 and S35 (pointer notes). 259 rows: 257 decided, 2 out of scope, 0 open.
* **Delta review of the build, same day.** Owner rulings, verbatim: "Accept D29 as built (Recommended)" (D29's lock and rate as built) and "Recompute share each pass (Recommended)". The review found that the trim stopped at the first ring that freed nothing, so an error-only largest ring left a trimmable ring untouched and the total over the cap (its scratch case: 159,750 bytes over a cap of 129,750). D13, D27 and D29 gain dated notes: each pass recomputes the share over the rings still trimmable, a ring that frees nothing leaves the pool, and the trim ends at the cap or when no ring left is above its share. A first framing of the fix, a share fixed at the first pass with done rings skipped, was not taken: the review's ring B (63,900 bytes) sits below that share (64,875), so it would never be trimmed. No row is added; 259 rows: 257 decided, 2 out of scope, 0 open.

**Amendment 2026-12-25: CS3 re-ground (2026-12-25), records only.**

The front matter is `accepted` (2026-12-25): the owner ruled rows K5 to K11 the same day. No code is written until 0056 lands (owner).

* **Trigger.** The owner chose "CSSA CS3 records re-ground": CS3's cites, prerequisites and order re-read at `main`
  `79f01b8` and at 0056's branch head `16da459`, and a missing-case review of CS3's rows (the PLAN's "CS3 re-ground
  (2026-12-25)" holds the cite table).
* **Facts.** `fleet/v0.3.0` exists (`1177d96`), so CSSA's tag was `fleet/v0.4.0` unless K6 moved it, and K6 moved it to `fleet/v0.5.0` (*Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* it is `fleet/v0.4.0`); `fleet/go.mod:8`
  requires go-mcp-lib `v0.2.0`, so Y7's `v0.1.0` branch is past and CS3's T2 tests run at `v0.2.0`, with the pinned
  `v0.1.0` build kept; `fleet/hfsc` is present (PR5 met); `changelog-unreleased` exists, so CS3's step 8 only calls it.
  No Go code in the repository reads `MetaKey`: the gateway still reads only the text `__orchestrator_signal`
  (`internal/handler/proxy_postprocess_helpers.go:45-54`), so a version 2 signal shipped in CSSA's tag has no reader
  until CS5 (T7, T9 unchanged). 0056's branch touches no file under `fleet/` and no `scripts/fleet_*` file; its
  `dag_status` and `dag_metrics.go` deletions meet row I1 (CS4), not CS3.
* **Decided.** Owner rulings, 2026-12-25, verbatim: K5 "Skip packages an earlier tag released (Recommended)"; K6 "HFSC v0.4.0, then CSSA v0.5.0 (Recommended)"; K7 "Generate the list from the tree"; K8 "LOCK last + reclaim + run once (Recommended)"; K9 "Open with FILE_SHARE_DELETE (Recommended)"; K10 "Inject writes version 2"; K11 "0057 builds on CSSA's API after CS4". K7, K10 and K11 are not the recommended options. *Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* K6's ruling above is replaced: one tag, `fleet/v0.4.0`, for both engines.
* **K10 carry ruling (2026-12-25, verbatim: "Carry both, IntentContext never logged (Recommended)").** Row K10 and A.10 amended: `confidence` and `intent_context` are optional version 2 members set only by `Inject`; the 256-byte cap is a coordinator proposal; the never-logged rule is the deny list at `fleet/cssa/redact/redact.go:34`.
* **K10 compatibility.** `Inject` changes wire shape from version 1 to version 2. No Go code in this repository reads `MetaKey` (the gateway reads only the text `__orchestrator_signal`), so no in-repository reader of version 1 is affected; an outside reader that parses `success` from an `Inject` value stops finding it (`confidence` and `intent_context` are still carried, as optional members, by the K10 carry ruling of 2026-12-25), and T7 already ignores version 1. The CHANGELOG entry states it as a behaviour change.
* **Note for 0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md (not edited here).** Its tag step for G81 to G84 is `fleet/v0.4.0`, cut before this record's CS3 tag; its row K2 names the changelog case that K5 here extends (a package an earlier tag released is not demanded). *Amended 2026-12-30 (owner ruling, verbatim: "One tag: fleet/v0.4.0 (Recommended)"):* there is no separate tag step for G81 to G84; they ship in `fleet/v0.4.0` with CSSA.
* **Note for 0057-MADR-tool-call-learning-intelligence.md (not edited here; it lives on branch `remove/execute-pipeline-dag`; the coordinator carries it).** Row K11: its `learning_*` counters and gauges (its row D12) register through CSSA's `metric` API, not the legacy `internal/telemetry`; its sequencing gains "after 0046 CS4" beside D16's "after 0056"; its `self_check` `learning` section and `get_metrics` row are rebuilt on CSSA's descriptors, and CS4's inventory (O4) names none of them.
* **Not changed.** Every decided row's outcome; the wire; the phase boundaries.
* **Changed.** Front matter `status` and `date`; rows K5 to K11 added and decided; Y4, Y6, K2, A35 and A.10 (dated notes); section 14 step 4 and the Tag paragraph (the tag). ~~266 rows: 257 decided, 2 out of scope, 7 open.~~ 266 rows: 264 decided, 2 out of scope, 0 open.

**Amendment 2026-12-26: K11 revisited, records only.**

* **Trigger.** The owner, verbatim: "revisit K11 so 0057 doesn't wait for CS4".
* **Decided.** Row K11's outcome of 2026-12-25 ("0057 builds on CSSA's API after CS4") is struck, not rewritten. The new ruling is K11's original recommended option, "Whichever lands later maps them": 0057's `learning_*` counters register through the current `internal/telemetry` (0057's D12), 0057 does not wait for CS4, and whichever of 0057 and CS4 lands later maps the counters into CS4's inventory (O4).
* **Check.** The test column of row K11 and CS4's step 2 in the PLAN pin the duty: CS4's inventory test must list the `learning_*` fields if 0057 has landed; 0057's PLAN gets a step to map them if CS4 has landed.
* **Note for 0057-MADR-tool-call-learning-intelligence.md (not edited here; it lives on branch `remove/execute-pipeline-dag`; the coordinator carries it).** ~~Row K11: its `learning_*` counters and gauges (its row D12) register through CSSA's `metric` API, not the legacy `internal/telemetry`; its sequencing gains "after 0046 CS4" beside D16's "after 0056"; its `self_check` `learning` section and `get_metrics` row are rebuilt on CSSA's descriptors, and CS4's inventory (O4) names none of them.~~ Now: no CS4 dependency; map the counters if CS4 has landed. Its D12 stands and D16's order (after 0056 only) stands; if CS4 has landed, its PLAN adds a step mapping each `learning_*` field into CS4's inventory and runs `TestMagicToolsMeasurementInventory` green.
* **Not changed.** Every other row; the wire; the phase boundaries. The 2026-12-25 note above for 0057 is superseded by this one and kept as history.

**Amendment 2026-12-27: CS3 pass 3's rulings (W1 and deviation 3).**

* **Trigger.** CS3 pass 2's finding W1 (two pass 1 Windows legs failing natively on the Windows laptop) and its deviation 3 (the CHANGELOG entry's place). The owner, verbatim, 2026-12-27: "Pass 3: lint + W1 + rulings (Recommended)"; on W1 (i), "Split by OS (Recommended)"; on W1 (ii), "POSIX-semantics rename (Recommended)"; on deviation 3, "Write both now".
* **Decided.** Row A35 gains a dated note: the temp-fallback clause applies off Windows only, since the Windows endpoint is a named pipe and `ownedByUser` is false there. Row K9 gains the POSIX-rename amendment: its premise that `FILE_SHARE_DELETE` on the reader lets a plain rename replace `current.json` is struck as wrong on the Windows laptop, with the evidence; the pointer is replaced with `SetFileInformationByHandle`, `FileRenameInfoEx` and POSIX semantics through the existing `golang.org/x/sys/windows` requirement; the plain rename under the 20-attempt bound stays as the fallback when the OS or file system refuses POSIX semantics. Row K6 gains a dated note: CSSA's entry is written under `## Unreleased` beside HFSC's, and the tag steps split it.
* **Not changed.** No row is added and no other row's outcome changes; the wire; the phase boundaries; `fleet/go.mod` (no requirement added).
* **Changed.** Rows A35, K6 and K9 (dated notes and the K9 amendment, struck text kept).

**Amendment 2026-12-27: CS3 pass 4's ruling (`ControlAudit`'s pointer form).**

* **Trigger.** CS3 pass 3 stopped on 0047's U50 (0047's PLAN, "Phase LV1, pass 2"): CS1's `ControlAudit`
  (`fleet/cssa/wire/payload.go`) tagged its seven integer members `omitempty`, which encoding/json/v2 writes as 0 when
  unset, so every constructor's event was refused by A.4's minimums. The owner, verbatim, 2026-12-27: "CS3 pass 4
  (Recommended)", and on the type, "Pointer members + omitzero" (that PLAN's option (b); options (a), the seven tags
  alone, and (c), holding U50, not chosen).
* **Decided.** Row S8 gains a dated amendment: each member A.4's root leaves optional is a pointer tagged `omitzero`
  (`truncated` a slice tagged `omitzero`, since a nil slice is already absent and a pointer to a slice adds no state),
  and each required member a plain value, pinned by `TestControlAuditOptionalMembers` with two plants. The 41
  generated `NewAudit…` constructors over the type are 0047's row U50 (amended there the same day), not this record's
  API table.
* **Not changed.** No row is added and no other row's outcome changes; the A.4 document, the schema bundle and its
  hash (the type is not one of the hashed DTOs); the wire; the phase boundaries; `fleet/go.mod`.
* **Changed.** Row S8 (the dated amendment).

**Note, 2026-12-30 (record 0063; a dated note, not a re-decision).** The owner ruled on 2026-12-30, verbatim: "Also,
dashboards are going to be entirely refactored to read directly from the cssa telemetry channels, both on magictools,
and also on any mcp subserver when they adopt the extensions. Coding backwards compatibility for dashboards is not
necessary." The same day the owner added: "Dashboards reading the telemetry cssa channel directly removes the need for
udp ports and that entire network stack, making the codebases more canonical, cleaner, standards adherent, and removes
the host port availability dependency. It also allows us to optimize the cssa protocol and leverage multiple channel
technologies to provide a native channel for dashboards that could be optimized for open telemetry metrics delivery."
Recorded in [0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md)
(`proposed`; decided rows DB1 to DB8, DB11 and DB12; open rows O1 to O11). What it touches here, without changing any
row's outcome until 0063's open rows are ruled and this record is amended:

* **Step 2 (CS4)**, "the read API and the TUI dashboard on the engine": the TUI dashboard is an entire refactor onto
  CSSA channels, not a port of today's views; no snapshot-key adapter, no fallback, no view kept for compatibility
  (0063 DB1 to DB3, DB8). Row O4's inventory still maps each snapshot field for the non-dashboard readers (0063 DB9).
* **Step 3 (CS5)** and rows O3 and Y10: the UDP server, the mmap ring and the ring slog handler stop being dashboard
  sources; the UDP stack is deleted whole with `MCP_TELEMETRY_UDP_PORTS` (0063 DB11). Whether that deletion stays in
  CS5 or moves to the phase that rewrites the dashboard is 0063 O7.
* **Section 14, "Cutover"**: "the gateway keeps the legacy telemetry paths (UDP snapshots, `get_metrics` pulls ...)
  only for servers not yet cut over" no longer covers dashboards: no dashboard reads a legacy path for a server not
  cut over (0063 DB2, DB7). The non-dashboard exceptions it names are unchanged.
* **The wire, if 0063 O8 to O10 add a native dashboard channel**: section 6 (`cssa/1`, the `default` and `logs`
  profiles) and row A1's labels; section 7's dashboard discovery (A13, A22); section 9's out-of-process readers and
  rows A11, A21, A39, C1 and S35, which assume the dashboard reads over today's reader and control sessions; section 11's
  renderers; the grounding row "Dashboard transport". Section 7's "Never a fallback" to UDP holds as written.

**Note, 2026-12-30 (records 0053 and 0063, the owner's rulings on their missing-case record review; a dated note, not
a re-decision).** No row of this record changes outcome in this note. Where a ruling changes what a phase of this
record's PLAN contains, the PLAN is amended when that phase is next approved.

* **Step 2 (CS4): `get_internal_logs` moves into S4.** The owner ruled on 2026-12-30, verbatim: "Move
  get_internal_logs to cssamcp now" (0053 row R18, not the recommended option). In the S4 change, MagicTools registers
  `get_internal_logs` with `cssamcp.RegisterInternalLogsTool` (section 5; rows L7's MagicTools-own default, L19, L21;
  A.11), not with `fleet/diagnostics.RegisterTool`, so row O5's deprecated function never gains a root caller. Because
  the function reads a `query.Reader` over an engine, S4 also constructs MagicTools' in-process engine and puts
  `logs.Handler` on its slog chain. Whether more of step 2 moves with it (`analyze_system_logs`, L7's `*` reads,
  `GlobalLogBuffer`) is 0053's open row R29; the collector, discovery, the spawn variables, the exporter and
  `hfsccssa` (T4) stay in step 2 unless R29 moves them. Section 5's "replaced at section 14's step 2" reads "replaced
  in the S4 change" for that registration.
* **MagicTools' log notifications to MCP clients.** The owner ruled on 2026-12-30, in the owner's words: "logging
  will be routed to the cssa logs channel." (0053 row R22). S4 deletes MagicTools' server-side `notifications/message`
  log stream and its per-session routing; MagicTools' records go to its engine's log ring, carried by section 6's log
  channel. This matches section 14's prerequisite note that FA43 forbids a server `notifications/message` sender.
* **The wire (0063 O8, O10, O12, O13).** Rulings, verbatim: O12 "One channel per signal, OTLP/protobuf
  (Recommended)"; O10 "Add within cssa/1 (Recommended)"; O8 "Existing socket/pipe for all (Recommended)"; O13 "Keep
  CSSA's log records (Recommended)". Section 6 gains, when 0063's PLAN builds it, two `cssa/1` profiles, one for
  metrics and one for traces, each carrying OTLP/protobuf, each with its own session, budget and ring like the `logs`
  profile (Q10, W6), negotiated in `cssa.hello` with one live session per credential and profile (A.9) and section
  7's authentication and source binding; no protocol version bump, so row A1's labels hold. The `default` profile keeps
  state, catalog and manifests. The `logs` profile keeps A.2's `log` record; a structured JSON `body` and attributes
  pass through without re-encoding. Every channel uses `fleet/internal/ipc`'s socket or pipe. The protobuf library is
  a new fleet dependency and needs a MADR of its own first. These channels carry OTLP from producers into the
  collector; section 1's out-of-scope OTLP exporter (data out of the collector) is not decided by this note.
* **The dashboard's reads (0063 O1, O3, O4, O5, O9).** The `dash` process uses one out-of-process reader session
  (section 9; A11, A21, A39): `cssa.snapshot.get`, `cssa.series.read` with `*` (S11) and `cssa.records.read` once per
  source, merged by collector time in `dash`; driven by `cssa.subscribe` and `cssa.changed`, reconnecting after an idle
  close (A39); every read in A.4's DTOs. It shows explicit badges for an unavailable collector (A13), one not started,
  a secondary instance (A23) and stdio mode, and a refused connection as "permission denied" with no ACL widened. It
  holds the reader credential always and the control credential only while 0047's dial is in use. No wire read is
  added.
* **Row O4's inventory.** ~~0063 O2 ("Rebuild today's ten tabs on CSSA", not the recommended option) maps every field
  today's ten tabs render to a descriptor, so this record's O4 instruments are a dependency of the dashboard's rewrite,
  which runs in a phase of its own after step 2 (0063 O7).~~ *(Superseded by the note below, 2026-12-30.)*

**Note, 2026-12-30 (record 0063 record pass 4, the owner's dashboard direction; a dated note, not a re-decision;
drafted, waiting for the owner's approval).** The owner wrote on 2026-12-30, verbatim: "Im not prioritizing keeping
existing mcp server dashboards working, many of them will go away, eg: magictools DAG and pipeline related dashboards
have no use now. The dashboards refactoring and redesign will be a separate effort once the cssa transport and its
logging/telemetry channels are in place and fully integrated. The high level view is that magictools will have a
dashboard structure with the nav bar listing only active, configured subservers, with relevant dashboards per sub
server, and each subserver will have its own dashboards for observability when running in standalone mode. Since
dashboards will all be consumers of the cssa channels in orchestrator mode the subservers cssa transports will connect
to the cssa endpoint on magic tools and pass the telemetry and log data across the backplane." 0063 records it as row
DB22 and supersedes its O2 ("Rebuild today's ten tabs on CSSA"). For this record:

* **Step 2 (CS4), "the read API and the TUI dashboard on the engine"**, is superseded: step 2 builds no dashboard.
  The redesign is a separate effort once the CSSA transport and its channels are integrated (0063 DB22; its start,
  0063 O15). The PLAN's CS4 bullet is struck with a note. Rows J1 (its `TestDashboardLogsFromReadAPI` leg), I2
  (`TestDashboardCSSAKeysProduced`) and L5 (its dashboard half) are not changed here; whether their dashboard tests are
  dropped or carried to the redesign is 0063's open row O16.
* **Row O4's inventory** no longer depends on any dashboard: no tab is rebuilt, so no field is mapped for a tab's
  sake. O4 maps snapshot and `self_check` fields for this record's own reasons, as before 0063 O2 (0063 DB9).
* **Step 3 (CS5)**: the UDP server, the mmap ring and the ring slog handler are deleted as rows O3 and Y10 decide.
  From then until the redesign lands, today's `dash` has no data source; the direction accepts this. Whether 0063's
  O7 moves to "after integration" is 0063 O15.
* **The channels** this record carries by the earlier notes (the `default`, `logs` and per-signal OTLP/protobuf
  profiles, 0063 O8, O10, O12, O13) are not dashboards and are unchanged; the direction needs them in place before
  the redesign starts.
* No row's outcome changes; the status stays `accepted`.

**Note, 2026-12-30 (record 0063 record pass 5; the owner's rulings on 0063's O15, O16 and O17, verbatim: "After CS5
\+ channels (Recommended)", "Drop them (Recommended)", "Move the UI to the redesign (Recommended)").** For this record:

* **O15.** 0063's dashboard redesign starts after step 3 (CS5) has landed and the per-signal OTLP profiles exist.
  Step 3 keeps the UDP server's deletion (rows O3, Y10). From step 3 until the redesign lands, today's `dash` shows no
  data; the ruling accepts this.
* **O16.** Row I2's `TestDashboardCSSAKeysProduced` and row J1's `TestDashboardLogsFromReadAPI` are dropped, struck in
  the rows and in the PLAN's map. I2's deletion stays shown by 0025's `TestCSSAWorkerAndCssaSyncDeleted`. Known gap:
  no test catches today's renderer still reading the old `cssa_sync` key. J1's log view (time, severity, body) moves to
  0063's redesign. L5's escaping for the dashboard goes with it (0063 O5).
* **O17.** 0047's LV3 inside step 3 builds the two agent tools only; the level dial's view is built by 0063's redesign.
  Step 3 writes no dashboard file for LV3.
* I2's and J1's outcomes are annotated, not re-decided; the status stays `accepted`.

**Note, 2026-12-30 (record 0053, rows R28 and R29; a dated note, not a re-decision).** The owner ruled on 2026-12-30,
verbatim: "Minimum engine; delete GlobalLogBuffer (Recommended)". Moved from step 2 (CS4) into the S4 change: the
smallest in-process engine that `cssamcp.RegisterInternalLogsTool`'s `query.Reader` needs, with `logs.Handler` on the
slog chain (already noted above for `get_internal_logs`); `analyze_system_logs` reading MagicTools' own source through
that reader, which replaces its tail of the log file; and the deletion of `GlobalLogBuffer`, with no backwards
compatibility. Still step 2 and CS5: the collector, discovery, the spawn variables, the exporter, sub-server sources,
row L7's `*` and every-source reads and `hfsccssa`. So until those land, `analyze_system_logs` does not see the lines
sub-servers write to the log file, and this record's "keeps tailing that path" no longer describes it. R28 ("Drop
the stdio tap") moves nothing from this record.

**Amendment, 2026-12-30 (record 0063 record pass 7; the owner's rulings on 0063's O24 and O21).** The owner ruled on
2026-12-30, verbatim: O24, "Own collector per server (Recommended)"; O21, "we will build a shared package based on
the go-tui-lib work", its home "In the fleet module (Recommended)". For this record:

* **Q24 and A23 (O24).** The primary-only collector governs MagicTools' instances, unchanged. A server run standalone
  runs fleet's collector for itself under a CSSA root of its own: one socket or pipe and one `current.json` per
  standalone server (section 7's amendment; rows A22, A23 and Q24). The collector code already takes its root and
  endpoint from its engine (`fleet/cssa/collect/collect.go:173`, `:367-378`; `discover.go:41-59`, `:102`), so no fleet
  API is decided here; the fleet test is 0063's `TestStandaloneDashboardReadsOwnCollector` (redesign PLAN, RD5), and
  each server's wiring is its own record (Q29). What this leaves open, which instance runs the collector when several
  instances of one server run and whether a MagicTools secondary's child counts as standalone, is 0063's row O25.
* **Section 11 and X3 (O21).** The shared terminal-UI package under `fleet/cssa` is the one renderer inside
  `fleet/cssa`; X3's gate allows go-tui-lib in that package only, once the MADR naming go-tui-lib as a fleet
  dependency is accepted (owed).
* The amended rows are decided by the owner's ruling, so the status stays `accepted`. The PLAN's CS5 step and its map
  rows A23 and Q24 carry notes; no step of this PLAN changes, since a standalone server's wiring is not this PLAN's.

**Amendment, 2026-12-30 (record 0063 record pass 8; the owner's ruling on 0063's O25).** The owner ruled on
2026-12-30, verbatim: O25, "First instance owns it (Recommended)". Section 7's primary rule applies per CSSA root: the
first instance of a server to bind that server's primary endpoint runs its collector and writes that root's
`current.json`; later instances under the root run a local engine only and are never promoted; a MagicTools
secondary's child is treated as any standalone instance. Section 7 and rows A23 and Q24 carry the note. Where the
per-root election runs, in the fleet's collector, a fleet helper or each server's code, is 0063's open row O26; until
it is ruled, no fleet API is decided here. The status stays `accepted`, and no step of this PLAN changes.

**Amendment, 2026-12-30 (record 0063 record pass 9 and record 0064 record pass 4).** The owner ruled on 2026-12-30,
verbatim: 0063 O26, "Lock inside collect.Start (Recommended)"; earlier, 0064 OC40, "Public fleet/otlp package (Recommended)".

* **O26.** `collect.Start` takes a lock at the CSSA root, and a second `Start` under it returns the new exported
  `collect.ErrRootOwned` (section 7; rows A22 and A23). Test: `TestCollectStartRefusesSecondInstance`, built by 0063's redesign PLAN (RD5 step 4),
  with a `fleet/CHANGELOG.md` entry naming the change to `Start` and the new error. The PLAN's CS5 collector step
  carries a note.
* **OC40.** Section 2 and row X3 allow `fleet/otlp` in `fleet/cssa/export` and `fleet/cssa/collect` only.
  *(Superseded 2026-12-31 by the amendment below.)*
* Both are the owner's rulings, so the status stays `accepted`.

**Amendment, 2026-12-31 (record 0064 record pass 5).** The owner ruled on 2026-12-31, verbatim: "Option a". 0064's
OTLP codec is go-schemagen's nested standard-library-only module `otlp`, which the fleet module requires, not a
`fleet/otlp` package ([0064-MADR-encode-otlp-channels-with-a-stdlib-codec.md](0064-MADR-encode-otlp-channels-with-a-stdlib-codec.md),
OC34, OC35). Section 2's and row X3's notes now name that module. X3's gate is amended for `fleet/cssa/export` and
`fleet/cssa/collect` by the dependency MADR naming the module, owed in this repository; until it is accepted, the gate
refuses the import. No step of this record's PLAN changes. It is the owner's ruling, so the status stays `accepted`.
