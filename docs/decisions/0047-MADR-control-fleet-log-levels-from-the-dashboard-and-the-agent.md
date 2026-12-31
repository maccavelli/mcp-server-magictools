---
status: accepted
date: 2026-12-30
decision-makers: repository owner
consulted: "0046-MADR (CSSA; its owner rulings Q3, Q10 G3, Q13, Q15, Q16, Q18 and Q20, its cryptographic review K1-K17, and its second delta re-check, 2026-12-12); 0038-REPORT C5 (remote log-level dial); the fresh full review of this record, 2026-12-12 (G1-G30); owner rulings of 2026-12-13 (G6, G7, G9, G18); the first delta check of this record (2026-12-13, E-1 to E-6) and the owner's rulings on it (U15 here, Q28 in 0046); this repository at 2f795ed; record pass 2 (2026-12-15): the owner's request and scope ruling of 2026-12-15 (quoted in Context), this repository re-read at f7aa23c (the label 2f795ed above is the first pass's), 0046-MADR after its own record pass 2 of the same day, 0044-MADR after its record pass 2, 0048-MADR (accepted) and its PLAN (implemented), and 0050-REPORT as context only; record pass 3 (2026-12-15): the owner's rulings of 2026-12-15 on 0046's row J1 and 0044's rows F5, F7, U3 and U6, and on a missing-case review of 0044 and 0046 (items M1, M2 and M4; quoted in Context), that review's items M5 and M6 decided under standing rules (this repository's CLAUDE.md, 0010, and 0048's PLAN row H1), 0044-MADR and 0046-MADR after their record passes 3 of the same day, 0049-MADR (accepted) and its PLAN (in progress), and internal/handler/inventory.go at 69f0985 for row Y2; record pass 5 (2026-12-18): a missing-case review of this record and its PLAN at 753abd4 (rows R1-R16, defects 1-9; review IDs, not rows), the owner's rulings of 2026-12-18 on it (quoted in Context), internal/config/config.go, internal/handler/diagnostic_handlers.go and fleet/diagnostics/redact.go read at a5da3f2, and 0046-MADR and its PLAN after their record pass 7; record pass 6 (2026-12-19): the owner's rulings of 2026-12-18 and 2026-12-19 on A.4's design (D1-D6, quoted in Context), a read-only design study of A.4 (2026-12-19), 0046-MADR after its record pass 9, 0033-MADR (U9-U11), JSON Schema 2020-12 core and validation (sections 6.4, 7.1, 7.2, 10.2), Understanding JSON Schema's regular-expression subset, OpenAPI 3.1's discriminator object, and github.com/google/jsonschema-go v0.4.3 read in the module cache (jsonschema/validate.go, resolve.go, schema.go); record pass 6's delta check (2026-12-19): the owner's rulings of 2026-12-19 on V43, V48 and V51 (quoted in Context), internal/client/lifecycle.go and internal/client/snapshot_helpers.go read in the working tree, and jsonschema-go v0.4.3 with its bundled 2020-12 meta-schema run on a scratch copy of A.4; record pass 7 (2026-12-19): the owner's ruling of 2026-12-19 on item O4 (quoted in Context), JSON-RPC 2.0 section 5 (the response object), 0046-MADR's section 3, row S23, section 6's profile and A.5 in the working tree, and the delta check's tools re-run on a scratch copy of A.4; record pass 8 (2026-12-19): the owner's rulings of 2026-12-19 on V60 and on 0046's tag cap (quoted in Context), JSON-RPC 2.0 sections 5 and 5.1, 0046-MADR's section 6 (parsing), rows W1, S18 and A10, and A.5 in the working tree, and record pass 7's tools re-run on a scratch copy of A.4; record pass 9 (2026-12-19): the owner's ruling of 2026-12-19 on V63 (quoted in Context), 0046-MADR's A.5 in the working tree, and record pass 8's tools re-run on a scratch copy of A.4; record pass 10 (2026-12-20): the owner's rulings of 2026-12-20 (quoted in Context), 0046's CS0 finding 4, the MCP 2026-07-28 changelog, SEP-2575 and the 2026-07-28 and 2025-11-25 logging pages (read 2026-12-20), go-sdk v1.6.1 and v1.8.0 in the module cache, 0046-MADR's sections 6 and 14 and row L13 and 0046's PLAN Phase CS5, and this repository's working tree on 83b75e4"
informed: "every fleet MCP server that forwards logs to MagicTools over the CSSA log channel; the MagicTools dashboard"
---

# Control fleet log levels from the dashboard and the agent

## Context and Problem Statement

[0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
builds CSSA, the fleet's telemetry and logging engine. Sub-server logs reach
MagicTools on a dedicated CSSA log channel (0046 section 6, "Log channel").
0046 also decided how log levels are changed across the fleet: a dashboard
dial, an agent dial, `update_config`'s level keys, and an audit event.

**Why this record exists.** 0046 failed its second and last delta re-check on
2026-12-12. Each fold fixed the last findings and added new ones, mostly in
log-level control. The owner ruled on 2026-12-12: "Split out log-level
control". This record takes the dial, the agent's dial, `update_config`'s
level keys and the audit out of 0046, carries the owner's rulings on them as
state-table rows, and folds the re-check's findings that concern them. 0046
keeps the transport, the handshake, the control role and its credential, the
log channel, and the spawn-time initial level. Each record then gets one
fresh full review. This record's fresh full review (2026-12-12, findings
G1–G30) and the owner's rulings on its four questions (2026-12-13) are folded
here (More Information, "Fresh full review, folded"), and so are its first
delta check and the owner's two rulings on it (2026-12-13; More Information,
"Delta check, folded").

**What 0046 keeps, and this record builds on.**

* The `cssa/1` transport, the handshake (0046 Appendix A.9), and the
  method table (0046 section 6), whose rows for `cssa.control.setLevel` and
  `cssa.logs.setLevel` point here for their semantics.
* The control role and its credential: `<instance>/run/control.json`, at
  most 2 concurrent sessions, and `cssa.control.setLevel` as its only method
  (0046 section 7, Appendix A.9). Who may hold it, and the gate that keeps it
  from MCP tools, are 0046's (row A15 there); this record carries the ruling
  as row U2.
* The log session that carries `cssa.logs.setLevel` from the collector to a
  producer (0046 section 6).
* Which servers forward logs, and what "cut over" means (0046 rulings Q23
  and Q28): every orchestrated (`ORCHESTRATOR_ENABLED`) server is spawned
  with the CSSA variables, its credential having `logsAllowed`, and with the
  legacy log variables until the last cutover; a server that speaks CSSA
  forwards its logs and ignores the legacy variables. Section 1 carries the
  term.
* `MCP_CSSA_LOG_LEVEL`, the level a forwarding child starts at, and its
  format (0046 row L15). This record decides which level MagicTools puts in
  it (section 1).
* The pressure policy (0046 section 8): above the high-water mark it first
  lowers DEBUG admission and emits `cssa.policy.changed`. 0046 owns the
  policy; this record states its effect on dials (row V33).
* The `get_internal_logs` `source` member (0046 Appendix A.11).
* The error catalog (0046 Appendix A.5). This record uses 3001, 3004, 3005
  and 3010 from it. 3001 `busy` gains this case: "a fleet-log sink that did
  not write a log-level audit by its write deadline, or a log-level target
  still held by another request at the end of the lock wait". 3004 `conflict`
  reads: "a level dial or restore that a dashboard dial in force takes
  precedence over". Appendix A.5 holds the wording that 0046 A.5 mirrors.

**Owner rulings carried here.** Each is a state-table row (U1–U16). The first
six were recorded in 0046 and keep that attribution:

* Q3 and Q10 option G3 (0046): the full log-level dial is in v1, with TTL,
  audit and automatic revert, as 0038 C5 proposed. Q10 G3 superseded Q3's
  deferral.
* Q13 (0046): only the dashboard process, an operator surface a person
  drives, holds the control credential. No MCP tool reads `control.json` or
  calls `cssa.control.setLevel`.
* Q15 (0046): the fleet log file is the audit event's durable copy. The ring
  copy is ordinary, and 0038 H3's error partition is unchanged.
* Q16 (0046): a dial may target MagicTools' own source, applied in process.
* Q18 (0046). The owner's words: "i need to be able to toggle subserver log
  levels via the magictools tool, both per specific sub server, and also
  across all sub servers for troubleshooting purposes ... the agent should
  be able to change both the magictools log level, as well as specific sub
  servers or all sub servers log levels to debug. trace should be gated to
  the dashboard dial." Ruled: `analyze_system_logs` sets levels on all
  sub-servers (none named) or listed ones, MagicTools itself included, with a
  TTL that reverts on its own (900 s by default, 3600 s at most, renewable).
  It may only raise or restore: `DEBUG`; `INFO` only where the configured
  level is quieter; or restore. `TRACE` comes only from the dashboard dial or
  a person editing the config file, and every tool refuses it. Accepted risk:
  an agent can read up to an hour of twice-redacted `DEBUG` output.
* Q20 (0046): `update_config`'s `logLevel` and `mcpLogLevel` keys follow the
  agent's rules (raise or restore, the default TTL) and never write the
  config file. A persistent level comes only from a person editing the
  config file.
* New, 2026-12-12: the dashboard dial may raise, `TRACE` included, or
  restore. It is never quieter than the configured level, as 0038 C5 says
  "raise"; a person quiets every sub-server by editing `mcpLogLevel` (ruling
  U14), and MagicTools itself by editing `logLevel`. Per-server quieting is
  not available; a dial can still raise one server. This removes 0046's
  "raise or lower" wording.
* New, 2026-12-12: restore reaches the producer through an explicit member.
  `cssa.logs.setLevel` gains `restore: true`, which ends any dial in force
  and returns the producer to its configured level. The producer replies
  with the level now in force.
* New, 2026-12-12, "Fold gap fills now": each re-check follow-up listed
  here that fills a gap without departing from 0038,
  [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
  or an owner ruling is a decided row, and any other is an open row (More
  Information, "Follow-ups").
* New, 2026-12-12 (row U10): a stalled fleet-log sink makes the collector
  wait for the audit write up to the sink's own write deadline, then refuse
  with 3001 `busy` (row V23); a relay that fails after the audit is written
  is audited a second time as `relay_failed`, answered with 3010, and the
  dial is dropped from the collector's table (row V24).
* New, 2026-12-13 (row U11): a configured change refused with 3001 is
  retried by the collector itself after `retryAfterMs` until its audit is
  written; the audit is never skipped. The change is late, never lost.
* New, 2026-12-13 (row U12): an agent dial for "all" also reaches servers
  spawned during its TTL: at the new log session's open the collector relays
  the dial with its remaining TTL, audited. A server not yet cut over has no
  log channel: it is listed in the result as `unavailable`, reason
  `not_cut_over`, audited.
* New, 2026-12-13 (row U13): pressure wins over a dial while it lasts. The
  effective floor is the quieter of the dial floor and the pressure floor;
  the dial stays recorded; `LogsSetLevelResult` gains `admissionFloor`, the
  floor in force, beside `minSeverity`, the dial floor; recovery returns to
  the dial or configured floor then in force. The audit's `toSeverity` is the
  dial floor.
* New, 2026-12-13, re-ruled the same day (row U14): the sub-server level is
  fleet-wide ("Fleet-wide wording"). One configured sub-server level,
  `mcpLogLevel`, else `logLevel`, else `INFO`, passed at spawn in
  `MCP_CSSA_LOG_LEVEL`. The per-entry `logLevel` stays unread, as today.
  This supersedes the same-day answer "honour the per-server level", which
  the owner withdrew on 2026-12-13 after it emerged that managed servers come
  from `servers.yaml`, whose entries have no log-level member, while
  `IDEServerEntry` is the config file's `mcpServers` entry that the IDE
  overlay replaces. Per-server quieting is not available; a dial can still
  raise one server.
* New, 2026-12-13 (row U15): a fleet-wide dial reaching a server whose log
  session opens with under 60 s left is rounded up to 60 s. The collector
  relays it with max(remaining TTL, 60) s, audited like any relay at a log
  session's open, so that server may stay raised up to 60 s past the dial's
  end.
* New, 2026-12-13 (row U16): under an agent dial for "all", a server with
  no running instance is reported by its last known state: `deferred`,
  `not_running` if its last instance had opened a CSSA session, and
  `unavailable`, `not_cut_over` otherwise. The collector keeps that fact per
  managed server, across sleeps and respawns, until the process ends. Either
  way the server gets the dial if it starts within the TTL and opens a log
  session, rounded up as U15 says.

**Owner request, 2026-12-15 (record pass 2).** Quoted: "hold the duckduckgo
work, we need to focus on the CSSA and HFSC refactoring now that /fleet is
migrated to magictools." Scope ruling: "0044, 0046 and 0047 (Recommended)".
This pass follows 0046's record pass 2 of the same day. It re-grounds this
record at `f7aa23c` after the fleet move
([0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md),
implemented 2026-12-15), closes the four places where the move touches it,
and adds rows Y1 to Y3: every 0046 dependency checked after 0046's pass 2,
the owner's
[0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md](../reports/0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md)
(context only), and where this record's code ships. No owner ruling changes,
and no row is open. The pass is summarised in More Information, "Amendment
2026-12-15: record pass 2".

**Owner rulings, 2026-12-15 (record pass 3).** The owner ruled 0044's and
0046's open rows and three items of a missing-case review of those two
records. None changes a ruling of this record. Those that touch it, verbatim
and dated:

* Review item M1, 2026-12-15: "S4+P6, then CS4, CS5 (Recommended)". The
  ruling's text: "One S4 change carries the runtime move, the root require,
  HFSC P6 and the shared handler deletion; then CSSA CS4, then CS5. 0046
  reworded to 'with or after P6'." This record's MagicTools side lands in
  0046's CS5, so after that S4 change and after CS4.
* Review item M4, 2026-12-15: "Split the cutover (Recommended)" (0046 row
  Y10). MagicTools' internal legacy goes at 0046's CS5; the legacy that
  faces sub-servers, `ORCHESTRATOR_LOG_LEVEL` and `MCP_LOG_FILE` among it,
  waits for the sub-server adoptions. Row Y1 checks this record's
  dependencies against it.

Review items M5 (live-service isolation) and M6 (hosts) are decided here
under standing rules, rows K3 and K4. Row Y2's citation is corrected. No
row is open. The pass is summarised in More Information, "Amendment
2026-12-15: record pass 3".

**Owner rulings, 2026-12-18 (record pass 5).** A missing-case review of
this record and its PLAN (2026-12-18, at `753abd4`) found sixteen conditions
no row decided (review items R1–R16, review IDs, not rows) and nine record
defects. The owner ruled each item on 2026-12-18. The option labels,
verbatim, are below; each is a state-table row, U17 to U37, and the rows
that carry them. Four rulings take an option the review did not recommend,
and each adds scope: R2, R6, and R14's G22 and G25.

* R1, a dial on a secondary instance: "Local dial (Recommended)" (U17).
* R2, `update_config` and the in-memory level: "Mutate, but expire with
  the dial" (U18; not the recommendation).
* R3, a fleet-wide dial relayed at a log-session open: "Enter it as an
  agent dial (Recommended)" (U19).
* R4, a refused configured-level send at open: "Audit, keep session,
  re-send next open (Recommended)" (U20).
* R5, `cssa.control.setLevel` with no host function: "JSON-RPC error 3010,
  no audit (Recommended)" (U21).
* R6, A.4 in 0046's restricted profile: "Add `pattern` to 0046's profile"
  (U22; not the recommendation). 0046's row S13 is amended by its record
  pass 8, which needs the owner's re-approval.
* R7, a half-written config read: "Act only on a stable re-read
  (Recommended)" (U23).
* R8, a restore under a fleet-wide dial: "Exclude the target until the dial
  ends (Recommended)" (U24).
* R9, an agent `RESTORE` for "all" on a `deferred` target: "Report
  deferred; restore at next open (Recommended)" (U25).
* R10, a 3004 or 3005 refusal under a stalled sink: "Wait 2 s, return the
  refusal (Recommended)" (U26).
* R11, the lock wait: "9 s wait; release between retries (Recommended)"
  (U27).
* R12, input edges: "One V row with these rules (Recommended)" (U28).
* R13, a managed server named `magictools` added later: "V5's outcome on
  that path (Recommended)" (U29).
* R14, item by item: G21 "readOnly false, idempotent false (Recommended)"
  (U30); G22 "Generate the inventory from Go types" (U31; not the
  recommendation); G25 "Audit 'shutdown' (a new kind)" (U32; not the
  recommendation); G26 "At the reply (Recommended)" (U33); G29 "In parallel
  per target (Recommended)" (U34); G30 "No dial left; audit relay_failed
  (Recommended)" (U35).
* R15, LV2 committed without LV3: "LV2 and LV3 in one push (Recommended)"
  (U36).
* R16, U16's last-known state across an in-process restart: "Add a V20
  case (Recommended)" (U37).

The nine defects are fixed in this record and its PLAN (More Information,
"Amendment 2026-12-18: record pass 5"). Four rows are open, each a case one
of the non-recommended rulings creates (V43, V48, V51, V52), so the record
returns to `proposed` until the owner rules them and approves this pass.

**Owner rulings, 2026-12-18 and 2026-12-19 (record pass 6).** Open row V52
asked how A.4 states its "exactly when" rules. On it the owner said,
verbatim: "assess the limitations and constraints of the A.4 rules. work out
a better design, more extensible and flexible to resolve this, not bandaids
and workarounds. … i want something better, more schema-adherent, and best
practices aligned." A design study followed (2026-12-19), with six
questions, D1 to D6. The owner's labels, verbatim, each a row:

* D1, the form of catalog schemas: "The standard 2020-12 subset
  (Recommended)" (U41).
* D2, an explicit outcome: "Add an explicit outcome member (Recommended)"
  (U42).
* D3, A.4's rule "on a refusal, `toSeverity` equals `fromSeverity`": "A.4
  has a rule 'on a refusal, toSeverity equals fromSeverity'. violates schema
  adherence best practices. this means it violates my mandates regarding
  aligning, as much as possible, to schema driven, standards and best
  practices adherent, idiomatic design practices. A.4 seems to have a lot of
  contradictions. focus on A.4 and let's get that sorted out so i stop
  getting prompted to death about it, and it's contradictions. it needs
  re-addressed in full, and re-designed, at least in part." Every option
  that keeps a cross-field rule is rejected (U43).
* D4, the validator: "Add jsonschema-go to fleet" (U44; not the study's
  recommendation). 0046's record pass 9 admits the module.
* D5, four cells the study could not fill: "Go through them one by one"
  (U45). This pass fills each from the record's own rules (rows V55 to
  V58), so none goes back to the owner.
* D6, change after CSSA's tag: "Additive only; else a new event name
  (Recommended)" (U46).

This pass re-addresses A.4 in full (Appendix A.4, rewritten; the record
pass 5 text is kept below it, marked superseded). It decides V52 and adds
V55 to V58. ~~The rulings on V43, V48 and V51 (2026-12-19) are not recorded
here; those rows stay open in this text (More Information, "Open rows").~~
The pass is summarised in More Information, "Amendment 2026-12-19: record
pass 6".

*Record pass 6, delta check (2026-12-19).* The owner's rulings of
2026-12-19 on the three rows record pass 5 left open, verbatim, each a row:

* V43, a legacy child spawned while an agent's level dial is in force:
  "The file value; no restart (Recommended)" (U38).
* V48, the `shutdown` audits in 0046's shutdown order: "One batch, one 2 s
  wait (Recommended)" (U39).
* V51, the inventory generator: "fleet/presentation with a stdlib generator
  (Recommended)" (U40).

With them no row is open. The same check fixed eight defects in record pass
6's text, in this record, its PLAN and 0046; they are listed in the
amendment's "Delta check" bullet.

*Record pass 7 (2026-12-19).* The delta check left item O4 for the owner:
on `producer_refused`, `toSeverity` and `configuredSeverity` were to appear
together or not at all, keyed on the producer's reply kind, which no tag
carried. The owner's label, verbatim: "Add a replyKind enum member"; the
option read "A new audit member, floors or error, and the variants split on
it. Explicit, but adds a field. Same cost." (U47). The missing-case
question it raised leaves one row open, V60 (More Information, "Open
rows").

*Record pass 8 (2026-12-19).* The owner's rulings of 2026-12-19, verbatim:

* V60, a producer reply that fits neither `replyKind`: "Add replyKind
  malformed". The option read: "A third enum value and two more effect
  variants, for a case only a broken producer reaches. Wider schema." The
  rejected options were "Treat as no reply" and "Classify it as an error"
  (U48).
* 0046's facet tag cap, raised from four to five by record pass 7 as a
  writer's choice: "Keep the cap at 5 (Recommended)". The option read:
  "Ratify the raise as recorded… you re-accept 0046 with it." It is
  recorded in 0046 (row S23 and section 3); here it annotates U47.
* *Record pass 9, 2026-12-19:* the code a malformed producer reply gives
  (row V63): "3010 unavailable (Recommended)". The option read: "Same code as a mismatched floor or a lost relay; the audit's replyKind malformed tells them apart. Cost: a dated note on 0046 A.5's meaning of 3010."
  It is row U49; the dated note is in 0046 A.5 and here in A.5.

The option the owner read for V60 named the enum value and the variants,
not the code or the session that this record's option (c) had named, so
row V60 settles the classification, the members and the session from
earlier rules, ~~and the code is one new open row, V63 (More Information,
"Open rows").~~ *Record pass 9, 2026-12-19:* and the code is row V63, ruled by
the owner (U49, quoted below): 3010.

*Record pass 10 (2026-12-20).* 0046's phase CS0 (2026-12-20, its finding 4)
re-read MCP's 2026-07-28 revision and found that SEP-2575 *removes*
`logging/setLevel` and sets the log level per request through the `_meta`
key `io.modelcontextprotocol/logLevel`; neither 0046 nor this record named
it. The owner's ruling of 2026-12-20, verbatim: "Record pass now, in
parallel"; the option read: "Start the 0047 record pass now, beside CS1 and
P1." The same day the owner ruled on 0044's go-sdk question "Keep root
v1.6.1, exempt go-sdk (Recommended)" (0044 row G14), so MagicTools' root
negotiates MCP 2025-11-25 today. This pass re-read the published pages and
this record (grounding added in record pass 10). The finding does not reach
the dial: this record never sends MCP `logging/setLevel`. Its relay is
`cssa.logs.setLevel`, a CSSA method on the producer's CSSA log session, a
Unix-domain socket or named pipe under `cssa/1` (0046 section 6), and no
MCP revision governs that session. Sub-server logs reach MagicTools only on
that channel, and no CSSA sink sends `notifications/message` (0046 Q10,
L13). Rows SL1 to SL7 record the states the revision creates, each decided
from those rules; none is open, no earlier row or ruling changes, and the
status stays `accepted` (More Information, "Amendment 2026-12-20: record
pass 10").

### Grounding facts

Read on 2026-12-12 at HEAD `2f795ed`; the rows marked (G) were read on
2026-12-13, at the same HEAD, to fold the fresh full review.

*Record pass 2, 2026-12-15:* every row below was re-read at `f7aa23c` and
held, each line range unchanged; of this record's 21 citations, 20 held and
one changed, the `consulted` label, which now names `f7aa23c`. No file this
table cites moved with the fleet module. 0050-REPORT's removal, if it lands,
moves lines in `main.go` and `handlers.go` and edits `inventory.go` only
after line 400, so the ranges cited here for the two tools this record
changes are untouched by it (row Y2).

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| Configured levels | `LogLevel` is MagicTools' own level and `MCPLogLevel` the sub-server level; the defaults are `DEBUG` and `INFO` | `internal/config/config.go:382-383,569-570` |
| Sub-server level fallback | `GetMCPLogLevel` returns `LogLevel` when `MCPLogLevel` is empty. The two defaults are set only when the config file is missing, so an existing file without `mcpLogLevel` reads it empty and takes the fallback | `internal/config/config.go:442-448,556-570` |
| Per-server level field | `IDEServerEntry` has a `logLevel` member that no runtime code reads. It is the entry type of the `mcpServers` map, decoded from the config file and replaced by the IDE `mcp_config.json` overlay when that file is found | `internal/config/config.go:323-330,1048,1063-1071`; 0046 second re-check, follow-up 10 |
| (G) Managed-server registry | Managed servers come from `servers.yaml`, whose entry type (`serverEntry`) has no log-level member; `ServerConfig` carries none either | `internal/config/config.go:1386-1397,1438-1452,1103`; `internal/config/config.go:333-344` |
| (G) Registry watcher | A `servers.yaml` change whose `ServerConfig.Hash` differs for a server calls `OnServerUpdated`, which restarts that server | `internal/config/watcher.go:259-329`; `internal/config/config.go:347-353`; `internal/handler/sync_handlers.go:326-331` |
| (G) Config reload triggers | A file event, a 30 s poll and SIGHUP each run `handleChange`. It reads the file only to hash it, and returns when the hash is the last one seen. The values come from viper's cached copy (`LoadFromViper(w.v)`, which decodes with `v.Unmarshal`), and `handleChange` never re-reads the file into viper. Two paths refresh that copy: viper's own file watch (`WatchConfig`), before it runs `handleChange` for a file event, and `Config.Reload` (`c.v.ReadInConfig()`), which `WarmRegistry.SyncEcosystem` calls on the same viper, because the registry's `Config` is `app.cfg` and the watcher holds `app.cfg.Viper()`. So an edit first seen by the poll or SIGHUP uses up its hash and is parsed stale, unless a sync re-read the file in between. `update_config` for any key writes the file through `ConfigStore`, which triggers a reload | `internal/config/watcher.go:67-71,88-102,109-114,174-190`; `internal/config/config.go:1046-1048,1349-1351,1368-1369`; `internal/config/unknown_keys.go:44-50`; `internal/client/sync_manager.go:52`; `cmd/mcp-server-magictools/main.go:285,402`; `internal/handler/diagnostic_handlers.go:306-312` |
| (G) `OnConfigReloaded` | Sets MagicTools' `LevelVar` to the file's `logLevel` on every reload whose parsed `logLevel` is non-empty and differs from the running level | `internal/handler/handlers.go:161-169` |
| (G) `OnMCPLogLevelChanged` | Restarts every sub-server: it calls `ReloadServers` with an empty request | `internal/handler/handlers.go:179-184`; `internal/handler/io_helpers.go:180-186` |
| (G) Transient-empty filter | `OnMCPLogLevelChanged` fires only when old and new `mcpLogLevel` are both non-empty and differ; a set-to-empty change is filtered as a transient read, and empty-to-set fires nothing | `internal/config/watcher.go:244-255` |
| `update_config` today | Writes persistent changes; its description lists `ERROR`, `WARN`, `INFO`, `DEBUG`, `TRACE` for `logLevel` and `mcpLogLevel`, but (G) it stores any string, upper-cased, for both keys, and sets MagicTools' `LevelVar` in process for `logLevel`. Its result is one sentence; `idempotentHint: true` | `internal/handler/inventory.go:251-289`; `internal/config/config.go:932-937`; `internal/handler/diagnostic_handlers.go:314-321` |
| (G) Level parsing | `ParseLogLevel` is case-insensitive, reads `WARNING` as `WARN`, and maps any other unknown value to `DEBUG` | `internal/logging/logging.go:143-157` |
| (G) MagicTools' start-up level | `--debug` (`TRACE`), then `--log-level`, then `logLevel`, then `DEBUG` when `logLevel` is empty | `cmd/mcp-server-magictools/main.go:227-237` |
| (G) Legacy spawn level | A child gets `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL` from `GetMCPLogLevel` | `internal/client/lifecycle.go:~~767-779~~ 772-784` *(LV0 re-ground, 2026-12-22)* |
| `analyze_system_logs` today | Annotated read-only. (G) Input `server_id` narrows the analysis. The result is one text block holding a JSON `metadata` envelope and the log lines; a missing log file or a failed tail returns a tool error | `internal/handler/inventory.go:135-170`; `internal/handler/diagnostic_handlers.go:194-200,229-250` |
| The name `magictools` | MagicTools registers itself as a synthetic server named `magictools` for routing, beside the managed servers | `internal/config/config.go:27` (`SelfName`); `internal/client/sync_manager.go:31-32,68` |
| Severity numbers | `severityNumber = clamp(level + 9, 1, 24)`: `TRACE` 1, `DEBUG` 5, `INFO` 9, `WARN` 13, `ERROR` 17 | 0046 section 3, row L11 there |

*Grounding added in record pass 5* (2026-12-18, read at `a5da3f2`, for rows
V42 and V43 and 0046's row S13):

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| Whole-block config writer | `SaveConfiguration` writes `logLevel` and `mcpLogLevel` from the in-memory `Config` into the file's `configuration` block; no non-test caller in `internal/` or `cmd/` today | `internal/config/config.go:681-712` |
| `update_config`'s patch | `update_config` mutates the in-memory value first, then writes a one-key `RuntimeConfigPatch` through `ConfigStore`, and undoes the in-memory change if the write fails | `internal/handler/diagnostic_handlers.go:270-312` |
| Readers of the in-memory sub-server level | The legacy spawn's `ORCHESTRATOR_LOG_LEVEL` and the snapshot's `mcp_log_level` both read `GetMCPLogLevel` | `internal/client/lifecycle.go:~~776~~ 781` *(LV0 re-ground, 2026-12-22)*; `internal/client/snapshot_helpers.go:138` |
| Redaction and 32 hex | None of `fleet/diagnostics.Redact`'s patterns matches a bare 32-character hex string | `fleet/diagnostics/redact.go:14-35` |

*Grounding added in record pass 6* (2026-12-19, this repository's working
tree on `a5da3f2`, and the Go module cache):

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| `jsonschema-go` in the graph | `github.com/google/jsonschema-go v0.4.3` is ~~`// indirect`~~ *direct* in the fleet module (*LV0 re-ground, 2026-12-22*), and `// indirect` in the root module; go-mcp-lib requires it directly at `v0.4.3` | `fleet/go.mod:~~12~~ 7` *(LV0 re-ground, 2026-12-22)*; `go.mod:82`; go-mcp-lib `go.mod:~~6~~ 8` *(LV0 re-ground, 2026-12-22, under v0.1.0)* |
| What `jsonschema-go` validates | `$schema` empty, draft-07 or 2020-12; `const`, `enum`, `allOf`, `oneOf`, `not` and boolean subschemas (`false` is stored as `{"not": {}}`); `pattern` compiled by Go `regexp` and matched unanchored (`MatchString`); `required`, `additionalProperties`, `maxItems`, `uniqueItems`; no `format` assertion; unknown keywords kept in `Schema.Extra` | `jsonschema/validate.go:22-31,149-153,187-204,256-294,394-405,490-520,564`; `jsonschema/resolve.go:344-358`; `jsonschema/schema.go:131-132,146-147,380-390` |
| `format` in 2020-12 | Collected as an annotation; assertion "MUST be disabled by default" | JSON Schema 2020-12 validation, sections 7.1, 7.2.1, 7.2.2 |
| `pattern` in 2020-12 | ECMA-262 syntax, never taken as anchored (core section 6.4); Understanding JSON Schema recommends a token subset (literals, `^`, `$`, groups, alternation, bracket classes, greedy and lazy quantifiers, lookahead) | json-schema.org, core section 6.4; "Understanding JSON Schema", regular expressions |
| Tagged unions in OpenAPI 3.1 | `discriminator` is a hint over `oneOf`, `anyOf` or `allOf`; the payload must still match exactly one schema by validation | OpenAPI 3.1.0, Discriminator Object |

*Grounding added in record pass 10* (2026-12-20; this repository's
working tree on `83b75e4`, the Go module cache, and the published MCP pages, each read on
2026-12-20):

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| MCP 2026-07-28: `logging/setLevel` | Removed, not deprecated with a fallback: "Remove `ping`, `logging/setLevel`, and `notifications/roots/list_changed`. Log level is now set per-request via `io.modelcontextprotocol/logLevel` in `_meta`; servers MUST NOT emit `notifications/message` for requests that did not include this field" (major change 5). SEP-2575: "`logging/setLevel`: Removed. … There is no replacement RPC" | <https://modelcontextprotocol.io/specification/2026-07-28/changelog>; <https://modelcontextprotocol.io/seps/2575-stateless-mcp> (status Final; PR #2575, merged 2026-05-11) |
| MCP 2026-07-28: the `_meta` key | Optional, per request, no persistence: "the desired log level for this request. Optional. If absent, the server MUST NOT send any log notifications for this request"; messages go "at or above the requested level on the response stream of that request, before the final response", never on `subscriptions/listen` or another stream; servers "MUST NOT infer capabilities from prior requests"; an unrecognised value SHOULD be refused with −32602 | <https://modelcontextprotocol.io/specification/2026-07-28/server/utilities/logging>; SEP-2575, "Per-Request Metadata Schema" |
| MCP: how a server signals logging | "Servers that emit log message notifications MUST declare the `logging` capability" (`"logging": {}`), in both revisions; at 2026-07-28 capabilities travel in the `server/discover` result, at 2025-11-25 in the `initialize` result | the 2026-07-28 and 2025-11-25 logging pages; SEP-2575, "`server/discover` RPC" |
| MCP: Logging deprecated | Logging (with Roots and Sampling) is Deprecated at 2026-07-28 (SEP-2577), kept "for at least twelve months"; "existing implementations SHOULD migrate to logging to `stderr` … or to OpenTelemetry" | the 2026-07-28 logging page and changelog, "Deprecated" item 1 |
| MCP 2025-11-25: what a session keeps | `logging/setLevel` "MAY" be sent; it sets the minimum level for the session until the next call. SEP-2575: a server "MAY" keep `initialize` for legacy clients, and a STDIO client that speaks both "SHOULD probe with `server/discover` first", falling back to `initialize` on −32601 or `UnsupportedProtocolVersion` | <https://modelcontextprotocol.io/specification/2025-11-25/server/utilities/logging>; SEP-2575, "Backward Compatibility" |
| go-sdk v1.8.0, a server | Refuses `logging/setLevel` (with `initialize`, `ping`, `resources/subscribe`) on a request carrying the new protocol's `_meta`, −32601 "is not supported in the new protocol"; `ServerSession.Log` uses the request's `logLevel`, else the session level `setLevel` set, else sends nothing | go-sdk v1.8.0 `mcp/server.go:1969-1976`, `:1817-1830`, `:2012` |
| go-sdk v1.6.1, a server | `ServerSession.Log` sends nothing until the client has called `setLevel` | go-sdk v1.6.1 `mcp/server.go:1310-1322` |
| MagicTools sends no MCP log level | No file under `cmd/`, `internal/` or `fleet/` calls `SetLoggingLevel` or names `logging/setLevel` or `io.modelcontextprotocol/logLevel`; neither does mcplib v1.4.1; go-mcp-lib v0.1.0 names the key only in its generated protocol types and schema. MagicTools' client connects to every sub-server with nil options | `internal/client/lifecycle.go:330`; a scan of `cmd/`, `internal/` and `fleet/` in the working tree on `83b75e4`, test files included (0 hits; control: the same scan finds `LoggingMessageHandler` at `lifecycle.go:292`); go-mcp-lib v0.1.0 `protocol/owned.go:3689` |
| MagicTools' MCP log bridge | MagicTools sends its own records to its MCP client as `notifications/message`, gated by go-sdk's session level; 0046's CS5 retires it in step 2 (row L13), before 0047's LV2 and LV3 in step 3 | `internal/logging/logging.go:399-424`; 0046's PLAN, Phase CS5, steps 2 and 3 |
| The CSSA log session | `cssa.logs.setLevel` is a CSSA request on the log session over `fleet/internal/ipc` (Unix-domain socket or `go-winio` named pipe), JSON-RPC 2.0 with `RejectUnknownMembers`; CSSA codes 3001–3014 are "disjoint … from MCP's negative range" | 0046 section 6, "Transport", "Profile", "Methods", "Errors" |

## Decision Drivers

* **Troubleshooting from the agent.** An agent working on MagicTools must
  be able to raise MagicTools', one sub-server's, or every sub-server's level
  to `DEBUG` (Q18).
* **A person keeps the dangerous settings.** `TRACE`, quieting a level, and
  any persistent level stay with a person (Q18, Q20, the dashboard ruling).
* **Nothing sticks by accident.** Every dial ends on its own, even when the
  collector is gone or a wall clock steps (0038 C5; 0046 crypto review K7).
* **Every change is accounted for.** Every dial, restore, refusal, configured
  change and expiry is audited, with a durable copy (0038 C5; Q15).
* **One function, two surfaces.** The dashboard and the agent reach the same
  collector function, so one rule set holds for both.

## Considered Options

* A — One collector dial function with two surfaces: the dashboard's
  raise-or-restore dial over the control role, and a capped in-process agent
  dial through `analyze_system_logs` and `update_config`'s level keys; TTL,
  audit and automatic revert on both
* B — The dashboard dial only; the agent has no level control
* C — Agent tools write persistent levels, as `update_config` does today
* D — No dial in v1

## Decision Outcome

Chosen option: "A — one collector dial function with two surfaces", because
the owner ruled each part of it (U1–U8): the full dial in v1 (Q3, Q10 G3),
the dashboard as the only credential holder (Q13), the agent's capped dial
(Q18), `update_config` as an agent dial (Q20), and the dashboard's raise or
restore. B was K5's option A before Q18 widened it; the owner withdrew the
narrower answer. C lets a model persist `DEBUG` with no TTL or quiet a server
to `ERROR`, which Q20 rules out. D was Q3's first ruling, superseded by Q10
G3.

The specification follows. Its section numbers are cited by the state table.
Appendix A is normative.

### 1. Terms

* **Target.** What a dial changes: one managed server's log admission
  floor, or MagicTools' own. MagicTools' own target is named `magictools`
  (section 3).
* **Cut over.** As 0046 defines it (owner ruling Q28 there): a managed
  server is cut over when its current instance has opened a CSSA session.
  The gateway observes it, and no configuration states it. A running server
  that is not cut over has no log channel; it takes its level from the
  legacy `ORCHESTRATOR_LOG_LEVEL` (0046 row L15), which every spawn gets
  until the last cutover deletes it. A server with no running instance has
  no current instance to observe, so it is not cut over. The collector keeps,
  per managed server, whether its last instance opened a CSSA session,
  across sleeps and respawns, until the MagicTools process ends; under a
  dial for "all", section 3 reports a server with no running instance by
  that last known state (owner ruling U16).
* **Configured level.** A target's level from MagicTools' configuration,
  resolved by one rule that the collector, spawn (`MCP_CSSA_LOG_LEVEL`) and
  MagicTools' own handler all use (rows V21, V22):
  * For a managed server (owner ruling U14, a fleet-wide level): the one
    sub-server level, `mcpLogLevel`; else `logLevel`; else `INFO`. Every
    managed server has the same configured level. MagicTools passes it at
    spawn in `MCP_CSSA_LOG_LEVEL`, whose format 0046 row L15 owns. The
    per-entry `logLevel` of `IDEServerEntry` stays unread, as today (row
    V22).
  * For `magictools`: `--debug` (`TRACE`), else `--log-level`, else
    `logLevel`, else `DEBUG`, as start-up reads it today (grounding). A
    start-up flag outranks the file for the life of the process.
  * Each value is read case-insensitively; `WARNING` is `WARN`; an empty
    value falls through to the next source; any other value is `INFO`, and
    MagicTools logs one warning naming the key at each reload that reads it,
    matching 0046 row L15. MagicTools passes a child only the five level
    names. For MagicTools' own level this changes the reading of an unknown
    value from `DEBUG` (`ParseLogLevel` today) to `INFO`.
* **Dial.** A temporary floor for one target, with a TTL. A dial is
  **louder** than the configured level when its severity number is lower,
  and **quieter** when it is higher.
* **Dial floor.** The louder of a target's dial in force and its configured
  level; with no dial, the configured level. A dial never makes a target
  quieter than its configured level (U7, Q18; row V16).
* **Admission floor.** The floor actually applied: the quieter of the dial
  floor and the floor 0046's pressure policy sets while it is active (owner
  ruling U13; row V33). With no pressure it equals the dial floor.
* **Fleet-wide dial.** The sub-server part of an agent request for "all"
  sub-servers: `analyze_system_logs` naming no target, or `update_config`'s
  `mcpLogLevel`. The collector records it once, beside the per-target dials,
  so that it also reaches servers spawned during its TTL (owner ruling U12;
  section 7; row V32).
* **Surface.** The path a request took: `dashboard` (a control session),
  `tool` (an in-process call from `analyze_system_logs` or `update_config`),
  or `config` (a person's edit of a configuration file). The collector
  assigns it from the path. No request carries it.
* **Restore.** The end of a dial in force: the target returns to its
  configured level.

### 2. The configured level

* Only a person editing configuration sets a persistent level, and may set
  any level, `TRACE` included (Q18, Q20): every managed server's through
  `mcpLogLevel` (U14; one fleet-wide level, no per-server level), and
  MagicTools' own through `logLevel` (section 1).
* **Detection.** MagicTools makes these changes to today's code paths at
  the landing step (More Information, "Relationships"; rows V25–V27):
  * **One read per reload.** Every reload, whatever its trigger (a file
    event, the 30 s poll, SIGHUP, or `update_config` writing another key),
    reads the config file once, hashes those bytes, and loads the same
    bytes into viper before `LoadFromViper` decodes them. Today the poll and
    SIGHUP hash a fresh read but decode viper's cached copy (grounding), so
    this is a change. A zero-byte read is skipped as transient, on that same
    read, and the next trigger reads the file again (row V26).
  * *Record pass 5 (owner ruling U23):* **a stable re-read.** A read whose
    resolved levels differ from the last applied ones is acted on only if a
    second read, after a settle of 500 ms on the collector's clock, returns
    the same bytes. Different bytes drop that reload, and the next trigger
    reads again. A read that does not parse is no change: nothing is
    audited, relayed or restarted, and the levels in force are kept (row
    V26).
  * *Record pass 5 (owner ruling U18):* **the file snapshot.** The
    before-and-after comparison uses the levels decoded from the file, kept
    beside the in-memory `LogLevel` and `MCPLogLevel`, never those two
    fields, which `update_config` may mutate while its dial is in force
    (section 6, row V42).
  * On every reload of a file that carries a configured level, MagicTools
    resolves the fleet-wide sub-server level and `magictools`' level
    (section 1) before and after the reload.
    A change in either resolved level is a **configured change**, for every
    managed server or for `magictools`. Nothing else is one: a reload that
    changes no resolved level changes no floor and writes no audit (row
    V25).
  * The transient-empty filter (`watcher.go:244-255`) is replaced by this
    comparison. Adding `mcpLogLevel`, deleting it, or changing `logLevel`
    while it is empty is a configured change for exactly the targets whose
    resolved level moved (every managed server, `magictools`, or both; row
    V26).
  * `OnConfigReloaded` stops setting MagicTools' `LevelVar`
    (`handlers.go:161-169`). A change of `magictools`' resolved level goes
    through the collector's dial function as a configured change, like any
    target, so an in-process `magictools` dial survives a reload (row V16).
    `update_config` stops setting it too (section 6).
  * The restart in `OnMCPLogLevelChanged` (`handlers.go:179-184`) remains
    only for servers that are not cut over, with a new trigger and scope.
    Today it fires only when `mcpLogLevel` changes from one non-empty value
    to another, and restarts every sub-server (grounding). It now fires when
    the value of the legacy `ORCHESTRATOR_LOG_LEVEL` (`GetMCPLogLevel`)
    changes, which also covers a change of `logLevel` while `mcpLogLevel` is
    empty and adding or deleting `mcpLogLevel`, and it restarts only the
    running servers that are not cut over. Only the restart mechanism is
    today's. It is deleted with the last cutover. A cut-over server is never
    restarted for a configured change (row V27).
  * A change to one entry's `logLevel` is no change: the per-entry field is
    unread, so the resolved level does not move and nothing is relayed,
    audited or restarted (U14, row V22).
* **Apply.** For each target with a configured change, the collector audits
  `cause: config` and `surface: config` (section 10), then:
  * relays `{minSeverity}`, with no TTL, on a cut-over server's live log
    session (section 9);
  * applies it in process for `magictools`;
  * for a cut-over server with no live log session, delivers it at that
    server's next log-session open (section 9; row V30); a new spawn also
    takes it from `MCP_CSSA_LOG_LEVEL`;
  * for a running server that is not cut over, the legacy restart above.
    That includes a child that speaks CSSA but has not opened a session when
    the change is detected: it is not cut over (0046 row Q28), so it is
    restarted, and its new spawn takes the change from `MCP_CSSA_LOG_LEVEL`.
    Each running server takes exactly one of these paths for one configured
    change, so no child is both restarted and relayed for it.
  * *Record pass 6 (owner ruling U45; row V55):* **the audit's outcome per
    path.** `outcome` is the collector's verdict when it writes the event,
    before any relay (section 10): `applied` when the change takes effect
    now, `deferred` when it waits for the target's next log-session open or
    spawn. So a relay on a live log session, an in-process apply for
    `magictools` and the legacy restart are `applied`; a cut-over server
    with no live log session is `deferred` with `targetState:
    no_log_session`; a managed server with no running instance, which the
    list above did not name, takes the change from `MCP_CSSA_LOG_LEVEL` at
    its next spawn and is `deferred` with `targetState: not_running`. For the
    legacy restart, `fromSeverity` and `toSeverity` are the old and the new
    configured level: no dial reaches a child that is not cut over, so its
    floor is its configured level.
* **A dial in force.** A configured change does not cancel a dial in force;
  the target's dial floor is the louder of the two (section 1; row V16):
  * a new configured level louder than the dial takes effect at once; the
    dial stays in the table until its TTL and has no effect while it is
    quieter;
  * a new configured level quieter than the dial leaves the dial's floor in
    force until its TTL ends, and the target then takes the new configured
    level.
* **Refused with 3001.** A configured change whose audit the fleet-log sink
  does not write by its deadline is retried by the collector itself after
  `retryAfterMs`, until its audit is written (owner ruling U11; row V31).
  Each attempt resolves the configured level current at that attempt, so the
  latest edit is the one audited and relayed.

### 3. Targets

* A dashboard dial names exactly one target per call.
* The agent's paths may name several: `analyze_system_logs` with a list of
  targets or with none (section 5), and `update_config`'s `mcpLogLevel`, which
  targets every managed sub-server (section 6). Each target is evaluated,
  applied or refused, and audited on its own, so one target's refusal never
  stops the others.
* `*` is refused with 3005. The agent says "all" by naming no target.
* A named target that is unknown, a managed server with no running
  instance, a running server that is not cut over (section 1), or a
  cut-over server with no live log session is refused with 3010, audited,
  and nothing is relayed. The audit and the result name the reason in
  `targetState` (`unknown`, `not_running`, `not_cut_over`,
  `no_log_session`; Appendix A.3, A.4).
* "All" lists every managed sub-server in the result (owner ruling U12; row
  V32):
  * a cut-over server with a live log session is evaluated as a named
    target;
  * a running server that is not cut over is `unavailable`, code 3010,
    `targetState` `not_cut_over`, audited;
  * a server with no running instance (sleeping or not yet started) is
    reported by its last known state (owner ruling U16; section 1, "Cut
    over"): `deferred`, `targetState` `not_running`, if its last instance had
    opened a CSSA session; otherwise, a server never started in this process
    included, `unavailable`, code 3010, `targetState` `not_cut_over`; each
    audited;
  * a cut-over server whose log session is not live is `deferred`,
    `targetState` `no_log_session`, audited (gap fill).
  * A listed server that was not evaluated still gets the fleet-wide dial
    if its log session opens while the dial is in force, an `unavailable`
    one included, rounded up as U15 says (section 9).
* Names are at most 128 bytes, in every request and result.
* *Record pass 5 (owner ruling U28; row V44):* **input edges.** A name
  listed twice is one target, with one entry at its first position. An
  empty name, or one over 128 bytes, is refused with 3005 for that target,
  audited. A list longer than the managed servers plus one, counted before
  duplicates collapse, is a malformed request: 3005, no target evaluated,
  audited as a refusal of `*` is. Level names are read case-insensitively
  in both tools, as section 1 reads configured values; any string that is
  not `DEBUG`, `INFO` or `RESTORE` in some case, `WARNING` included, is
  refused with 3005. `RESTORE` with `ttlSeconds`, a `ttlSeconds` that is not
  a JSON integer, an agent `reason` over 256 bytes, and a dashboard
  `reason` that is empty or over 256 bytes are each refused with 3005.
* *Record pass 6 (owner ruling U45; rows V57, V58):* **rejected, not
  refused.** A request that fails section 7's first check, its form, is
  `rejected`: no target rule ran, so its audit and its `levelChanges` entry
  carry no floor and no `targetState`. That covers a target of `*`, the
  over-long list, an empty name or one over 128 bytes, a level string that
  is none of `TRACE`, `DEBUG`, `INFO`, `WARN`, `ERROR` and `RESTORE` in some
  case (`WARNING` included), a dashboard `minSeverity` outside 1–24,
  `RESTORE` with `ttlSeconds`, a `ttlSeconds` that
  is not a JSON integer, a dashboard request missing `ttlSeconds` or
  `reason`, or carrying both a dial and `restore: true` (A.1's "any other
  combination"), and a `reason` that is empty (dashboard) or over 256 bytes.
  A request that passes its form and then breaks a level or TTL rule (an
  agent `TRACE`, `WARN` or `ERROR`; a TTL outside 60–3600) or precedence is
  `refused`, as before. A whole-request rejection (the over-long list) is
  one event and one entry with `target` `*`, which stands for the request
  as a whole, as for a target of `*`. A name or a `reason` over its bound is
  recorded cut to the bound on a UTF-8 boundary, and the event's
  `truncated` member names the member cut (0046 section 5's structured
  truncation); an empty `reason` is recorded absent.
* *Record pass 5 (owner ruling U34; row V49):* **targets in parallel.**
  The targets of one request are evaluated, audited and relayed
  concurrently, each under its own per-target lock (section 7), so a call
  waits at most one lock wait, not one per target. `levelChanges` lists the
  entries in request order; for "all", `magictools` first, then the managed
  servers in name order.
* *Record pass 5 (owner ruling U17; row V41):* **a secondary instance.**
  A MagicTools instance that is not the primary, a stdio-mode instance
  included, runs no collector and has no fleet log file (0046 row A23,
  ruling Q24). It runs the dial function locally: `magictools` is applied
  in process with the same TTL, precedence, audit and revert; every managed
  sub-server, named or under "all", is `unavailable`, code 3010,
  `targetState: not_cut_over`, audited, because a secondary's children get
  no CSSA, so no child of a secondary opens a log session and a fleet-wide
  dial reaches none. The audit's durable copy is the instance log
  `<name>.<id>.log` (0046 row L14), with the same 2 s write deadline and
  3001 rules (section 10). A configured change applies to `magictools` in
  process and restarts the running sub-servers through the legacy path
  (section 2). No control session exists on a secondary, so the dashboard
  dial does not reach it. This extends Q15 (U3) to secondary instances.
* `magictools` names MagicTools' own source (Q16). A dial of it is applied in
  process to MagicTools' own `logs.Handler`, with the same TTL, precedence,
  audit and revert as any other target.
* **`magictools` is reserved.** No managed server may be called
  `magictools`, because that name already denotes MagicTools itself in its
  routing (grounding). MagicTools does not manage a configured server of that
  name: it logs one error naming the entry, and the other servers load.

### 4. The dashboard dial

* The dashboard process alone holds the control credential (U2; 0046
  section 7). It calls `cssa.control.setLevel` over its control session
  (Appendix A.1).
* It may **raise**: any level at or louder than the target's configured
  level, `TRACE` included, with `ttlSeconds` 60–3600, required. A level
  quieter than the configured one is refused with 3005 (U7).
* It may **restore** any dial in force, a dashboard dial or an agent dial
  (`restore: true`).
* `reason` is required.

### 5. The agent's dial: `analyze_system_logs`

* The agent calls the collector's dial function in process, with no socket
  session and no control credential (Q13, Q18). Its `setLevel` input is in
  Appendix A.3.
* **Targets.** `magictools`, listed managed servers, or, when it lists none,
  `magictools` and every managed sub-server as a fleet-wide dial (section 3).
* The existing `server_id` input filters the analysis only and never selects
  dial targets; the tool's declared description says so (row V6).
* **Levels.** Per target:
  * `DEBUG`, where the configured level is `DEBUG` or quieter;
  * `INFO`, only where the configured level is quieter than `INFO`;
  * `RESTORE` (section 7).

  Any other request is refused with 3005: `TRACE` always; `WARN` and `ERROR`
  always, because they are not among the agent's levels; `DEBUG` where the
  configured level is `TRACE`; and `INFO` where the configured level is
  `INFO` or louder. So the agent can neither reach `TRACE` nor hide errors.
* **TTL.** `ttlSeconds` defaults to 900 and is 60–3600. Outside that range it
  is refused with 3005. A dial is renewable: a new agent dial for the same
  target replaces the old one with a fresh TTL (section 7).
* The tool's annotations no longer say read-only. *Record pass 5 (owner
  ruling U30; row V45):* `analyze_system_logs` and `update_config` both
  declare `readOnlyHint: false` and `idempotentHint: false`; their other
  annotations are unchanged.

### 6. `update_config`'s level keys

* `logLevel` and `mcpLogLevel` stop writing the config file. Each becomes an
  agent dial with the rules of section 5 and the default TTL of 900 s (Q20):
  * `logLevel` targets `magictools`;
  * `mcpLogLevel` targets every managed sub-server, as a fleet-wide dial
    (section 3).
* `update_config` no longer sets MagicTools' `LevelVar` itself
  (`diagnostic_handlers.go:314-319`); the dial function does.
* *Record pass 5 (owner ruling U18, "Mutate, but expire with the dial";
  row V42).* While a dial that `update_config` made is in force, the
  in-memory `LogLevel` (for `logLevel`, once `magictools` is applied) or
  `MCPLogLevel` (for `mcpLogLevel`, once the fleet-wide dial is recorded)
  holds the dialed level. The mutation lives exactly as long as that dial:
  * it is undone when the dial ends, whichever way: its estimated end
    (`expired`), a restore from either surface, its replacement by a
    dashboard dial or by an `analyze_system_logs` dial of the same target
    or for "all", or its removal after `relay_failed` or
    `producer_refused`. The undo sets the field to the current file value
    (the snapshot of section 2) and writes no audit of its own: the dial's
    end is already audited. A renewal by `update_config` keeps the mutation,
    with the fresh TTL;
  * a reload during the dial updates the snapshot; a change of the file's
    level is a configured change as section 2 says, judged on the snapshot,
    so the mutation alone never raises `cause: config`; the mutated value
    is applied again over the reloaded one while the dial is in force, and
    the undo then restores the latest file value;
  * a crash or a process restart ends it: nothing is persisted, and the
    next start reads the file (row V20);
  * no write path persists it (Q20): the level keys build no patch; an
    `update_config` of another key, and `SaveConfiguration` (grounding),
    write `logLevel` and `mcpLogLevel` from the snapshot, never from the
    mutated fields;
  * the configured level of section 1, and so `MCP_CSSA_LOG_LEVEL`, resolve
    from the snapshot, never from the mutated value.

  ~~Whether the mutated `MCPLogLevel` reaches a legacy child through
  `ORCHESTRATOR_LOG_LEVEL` (`GetMCPLogLevel`, grounding) is open, row V43.~~
  *Record pass 6, delta check (owner ruling U38; row V43):* a legacy child
  spawned, or restarted by the legacy path, while the mutation is in force
  gets the configured (file) value in `ORCHESTRATOR_LOG_LEVEL`, read from
  the snapshot at the spawn (`internal/client/lifecycle.go:~~776~~ 781` *(LV0 re-ground, 2026-12-22)*, which
  today calls `GetMCPLogLevel`); nothing is restarted when the dial ends.
* Each accepts `DEBUG`, `INFO` and `RESTORE` under section 5's per-target
  rules. `TRACE`, `WARN` and `ERROR` are refused with 3005 for every target.
* The result reports one entry per target, in the shape of Appendix A.3.
  The list is empty only when there is no managed server (row V12).
* The other `update_config` keys are unchanged.
* *Record pass 5 (owner ruling U30; row V45):* `update_config`'s declared
  description no longer says it "Writes persistent configuration changes"
  (`inventory.go:253`): it says that `logLevel` and `mcpLogLevel` set a
  temporary agent dial (`DEBUG`, `INFO` or `RESTORE`, 900 s), never written
  to the config file, and that the other keys are written. Its annotations
  are those of section 5.
* Until the dial function lands (0046 section 14, step 3), `update_config`
  keeps today's behaviour for both keys (More Information,
  "Relationships").

### 7. Precedence and restore

The collector keeps one dial table: at most one dial in force per target,
with its surface and its estimated end, and at most one fleet-wide dial.
Every request is checked against it:

| In force for the target | Request | Outcome |
| :--- | :--- | :--- |
| Nothing | A dial from either surface | Applied |
| An agent dial | A dashboard dial | Applied; it replaces the agent dial |
| An agent dial | An agent dial | Applied; it replaces the old dial with a fresh TTL (renewal) |
| A dashboard dial | A dashboard dial | Applied; the latest dial wins |
| A dashboard dial | An agent dial | Refused with 3004; the dashboard dial is kept |
| Any dial | A dashboard restore | Applied; the dial ends |
| An agent dial | An agent restore | Applied; the dial ends |
| A dashboard dial | An agent restore | Refused with 3004; the dashboard dial is kept |
| Nothing | A restore from either surface | Applied; relayed, and the floor stays at the configured level |

Every row is audited, refusals included. A renewal is audited as a new event.
An agent can therefore never undo or override what a person set at the
dashboard.

* **Order of checks** (row V37). A request's checks run in this order, and
  the first that fails gives the code: a malformed request or a target of
  `*` (3005); the target's existence and availability (3010); the level and
  TTL rules (3005); precedence (3004).
* **One request per target at a time** (row V28). The dial function holds
  a per-target lock from the table check through the audit, the relay and
  the table update. A second request for the same target waits for it, in
  arrival order, and is checked and audited against the table the first one
  left. A request still waiting when the lock wait ends (~~the fleet-log sink
  write deadline plus the relay reply deadline, 7 s~~ *record pass 5, owner
  ruling U27:* 9 s, a holder's worst case of the 2 s audit, the 5 s relay
  and the 2 s second audit; section 10) gets 3001
  `busy` with `retryAfterMs`, is not audited, and relays nothing. A
  configured change waits for the lock with no bound, because it has no
  caller and is never dropped (U11). *Record pass 5 (U27):* a configured
  change refused with 3001 releases the lock before it waits
  `retryAfterMs`, and takes it again, in arrival order, for each retry.
* **The fleet-wide dial** (owner ruling U12; row V32). An agent request for
  "all" applies to each listed target as above and records the fleet-wide
  dial with its level, tool and estimated end. A later agent request for
  "all" replaces it with a fresh TTL; an agent `RESTORE` for "all" ends it.
  A request naming one target, from either surface, does not change it. At
  a log session's open, the collector relays it only to a target with no
  dial in force in the table (section 9). *Record pass 5:*
  * (owner ruling U24) a restore of one target, from either surface, while
    the fleet-wide dial is in force excludes that target from it until it
    ends, so its next log-session open relays nothing of it, and an agent
    cannot undo a dashboard restore that way. A later agent request for
    "all" is a new dial, applied to each listed target under the table
    above, and starts with no exclusion;
  * (owner ruling U19) a relay of the fleet-wide dial at a log-session open
    enters the per-target table as an agent dial, with the fleet-wide dial's
    tool and an estimated end of the reply time plus the relayed TTL, so
    this table's precedence and the `expired` audit apply to it;
  * (owner ruling U25) an agent `RESTORE` for "all" reports a `deferred`
    target as `deferred`, audited, and records a pending restore for it,
    delivered as `{restore: true}` at its next log-session open while the
    ended dial's TTL would still run, and dropped after that, or as soon as
    a later dial of that target or a later request for "all" is applied.

### 8. TTL and lifecycle

* A dial's TTL is relative: a number of seconds, never an absolute time
  (0046 crypto review K7).
* The producer starts the TTL on its own monotonic clock when the request
  arrives, and reverts to its configured level at expiry without being told.
  A lost collector or a wall-clock step cannot leave a server stuck at
  `DEBUG`.
* The producer holds a dial in its own state, so a log-session reconnect
  keeps it.
* A respawned child starts from `MCP_CSSA_LOG_LEVEL` (0046 row L15): the dial
  ended with the old instance. A fleet-wide dial still in force reaches the
  new instance at its log session's open (section 9).
* The producer's dial floor is the louder of its dial and its configured
  floor (section 1). A new configured floor never cancels its dial (section
  2).
* **Pressure** (owner ruling U13; row V33). While 0046's pressure policy
  holds a floor quieter than the dial floor, the admission floor is the
  pressure floor; the dial stays recorded, with its TTL running. When the
  policy recovers, the admission floor returns to the dial floor then in
  force: the dial's, if it has not ended, else the configured level. 0046
  owns when pressure starts and stops. *Record pass 11, 2026-12-22 (0046
  record pass 25; owner ruling, verbatim: "Floor in logs.Handler"):* the
  producer's admission floor lives in `logs.Handler`, which reads an
  engine-held `core.AdmissionFloor` (0046 rows P9, P10). LV1 writes the
  configured floor and the dial into that state; the pressure floor is
  0046's. The rule above is unchanged.
* The collector audits `cause: expired` when its estimate of a dial's end
  passes or the dialed instance exits, whichever comes first, and removes the
  dial from its table. *Record pass 5 (owner ruling U33; row V14):* the
  estimate starts when the producer's reply arrives, so it is the reply
  time plus the TTL; for `magictools`, the time it is applied in process.
* *Record pass 5 (owner ruling U32; row V47):* **graceful shutdown.** At a
  graceful shutdown of MagicTools the collector writes one
  `cssa.control.audit` event, `cause: shutdown` (Appendix A.4), for each
  dial in force in its table, a relayed fleet-wide dial's per-target
  entries included (section 7), with the ended dial's surface, then empties
  the table. A crash writes none. An in-process collector restart is not a
  shutdown and writes none (row V20). ~~Where these events sit in 0046's
  shutdown order, and how long the shutdown waits for them, is open, row
  V48.~~ *Record pass 6, delta check (owner ruling U39; row V48):* the
  events are one batch, emitted by a dependent flusher MagicTools registers
  with 0046's `Engine.OnShutdown`, so they are written in step 1 of 0046's
  section 12 order (row X2), while admission is still open and before the
  sinks close; the flusher waits once, up to 2 s (step 1's per-flusher
  deadline, the smaller of 2 s and the time left in the shutdown context),
  for the fleet-log sink (on a secondary instance, the instance log's sink,
  row V41) to write the batch. An event not written by then is lost, not
  retried. X2's order is unchanged.
* An in-process restart of the collector keeps the dial table, as it keeps
  the credential table (0046 row D5): each dial, and the fleet-wide dial,
  keeps its surface and its estimated end, so section 7's precedence and the
  `expired` audit carry on. A process restart ends the children, and with
  them every dial (row V20). *Record pass 5 (owner ruling U37):* the
  restart also keeps U16's last known state per managed server, so a server
  with no running instance is still reported by it.
* A dial changes what is admitted, never what is redacted (0038 C5).

### 9. Relay to the producer

The collector relays each applied dial or restore of a managed server as
`cssa.logs.setLevel` on that server's log session (Appendix A.2), after the
audit is written (section 10):

* a dial: `{minSeverity, ttlSeconds}`;
* a restore: `{restore: true}`. The producer ends any dial in force and
  returns to its configured level (U8). It does not check which surface set
  the dial; the collector already did (section 7);
* a configured change: `{minSeverity}`, with no TTL (section 2).

*Record pass 10 (2026-12-20; rows SL1 to SL7):* the relay is a CSSA request
on the CSSA log session (0046 section 6), never MCP's `logging/setLevel`,
which MCP 2026-07-28 removes (SEP-2575), and never MCP's per-request `_meta`
key `io.modelcontextprotocol/logLevel`. The MCP revision a producer's MCP
session negotiated, 2025-11-25 or 2026-07-28, changes nothing in this
section, in A.2 or in the audit.

The producer replies with its dial floor, its admission floor and its
configured floor (Appendix A.2). A request it cannot accept is refused with
3005, and its floor is kept. The collector waits for the reply up to the
**relay reply deadline, 5 s**; at expiry it closes that log session, as 0038
H4 does for every write, and treats the relay as failed (row V34).

**At every log-session open** (rows V30, V32), before any other request, the
collector sends:

1. `{minSeverity: <the target's configured level>}`, which is harmless to a
   dial the producer kept across a reconnect (row V13);
2. then, if a fleet-wide dial is in force and the target has no dial in
   force in the table, `{minSeverity, ttlSeconds}` with `ttlSeconds` =
   max(remaining TTL, 60), audited `cause: dial` with the fleet-wide dial's
   surface and tool, like any relay at a log session's open (owner ruling
   U15). A.2 accepts only 60–3600, so a session that opens with under 60 s
   left is relayed 60 s, and that server may stay raised up to 60 s past
   the fleet-wide dial's end.

The configured-level send is audited only when it delivers a configured
change whose last relay to that target failed (`cause: config`); otherwise
the reload's audit already covers it.

*Record pass 5*, at a log-session open:

* (owner ruling U20; row V30) the producer refuses step 1's send, or
  reports a configured floor other than the one sent: the collector audits
  `producer_refused` with `surface: config`, keeps the session, still runs
  step 2, and sends the configured level again at that target's next
  log-session open. 0046's `collect` keeps the session whatever the hook
  returns (row LP3);
* (owner ruling U19; row V32) step 2's relay enters the table as an agent
  dial (section 7). If it fails, or the producer refuses it, the collector
  audits `relay_failed` or `producer_refused` with `surface: tool` and the
  fleet-wide dial's tool, enters nothing or removes the entry, answers no
  caller, and does not retry it;
* (owner ruling U25) a pending restore for that target (section 7) is
  sent as `{restore: true}` after step 1, audited `cause: restore` with the
  surface and tool of the `RESTORE` that recorded it. Step 2 cannot also
  apply: a later request for "all" drops the pending restore (section 7).

**When the producer refuses, or reports another floor** (row V29). The
producer answers a relayed dial or restore with an error, or with a dial
floor other than the expected one (the louder of the requested level and
its configured floor; its configured floor after a restore):

* The collector writes a second `cssa.control.audit` event with
  `cause: producer_refused`, the producer's code (3010 for a mismatched
  floor) and the floor it reports (Appendix A.4).
* It returns the producer's code to the caller, or 3010 for a mismatched
  floor.
* It does not enter the dial in its table, or removes it.
* *Record pass 6 (row V29, as amended; Appendix A.4):* the event records
  only what the producer's reply establishes. For a reply that reports
  floors, `toSeverity` is the reported `minSeverity` (the dial floor, never
  `admissionFloor`) and `configuredSeverity` the reported configured floor.
  An error reply reports no floor, so the event carries neither member: the
  floor the producer kept is the one before the relayed request, which the
  first event already records. Record pass 5's A.4 phrase "or its kept
  floor after an error" no longer holds. At a log-session open, the refused send of step 1
  is audited by no event of its own unless it delivers a configured change
  whose last relay failed, so its `producer_refused` event carries
  `priorAuditId` only when that audit exists (row V30).
* *Record pass 7 (owner ruling U47; rows V29, V59 to V62):* the event names
  the reply's kind in `replyKind`: `floors` for a result whose floor is not
  the one expected, with both floors and 3010; `error` for a JSON-RPC
  error, with neither floor and the producer's code. A result whose floors
  match is no refusal and writes no such event (row V59). A reply that is
  neither is row V60, ~~open~~ *(record pass 8: decided, U48)*.
* *Record pass 8 (owner ruling U48; rows V60, V63 to V65):* a reply that
  passes 0046 row W1 and is neither an A.5 error alone nor an A.2 result
  alone (both members, neither, an error outside A.5, a result missing a
  floor or with one outside 1–24) is `replyKind: malformed`, with neither
  floor, the session kept and the rest of this paragraph's outcomes; a
  frame W1 closes is a failed relay (row V24). ~~The code it gives the
  caller and the event is row V63, open.~~ *Record pass 9 (owner ruling
  U49, row V63):* the code is 3010: `refusedCode` 3010 in the event, the
  error 3010 to the caller, and `unavailable` in the `levelChanges` entry.
  The audit's `replyKind: malformed` tells it from a mismatched floor and a
  lost relay, which give the caller 3010 too.

**When the relay fails after the audit is written** (the log session drops,
or no reply comes by the relay reply deadline; row V24):

* The collector writes a second `cssa.control.audit` event with
  `cause: relay_failed` (Appendix A.4).
* For a dial or restore, it returns 3010 `unavailable` to the caller and
  removes the dial from its table.
* For a configured change, which has no caller and no dial, the event
  carries `surface: config`, and the change is sent again at that target's
  next log-session open (row V30).
* The producer may still hold the level, if it received the request, until
  its TTL ends (section 8). The collector no longer tracks it, so no
  `expired` audit follows.
* *Record pass 5 (owner ruling U35; row V24):* when the failed relay is a
  dashboard dial that replaced an agent dial, no dial is left in the table
  for that target: the agent dial it replaced is not restored. The event is
  `relay_failed`, as above.

### 10. Audit

* Every dial, restore, refusal, configured change and expiry writes a
  `cssa.control.audit` event (Appendix A.4; 0046 crypto review K6).
* It names the actor: the collector-assigned `surface`; for `tool`, which
  tool; for `dashboard`, the `sessionId` and the diagnostic `peerPid`. For
  `expired`, the surface is that of the dial that ended.
* **Durability** (Q15). The fleet log file is the durable copy: the event is
  written there before the relay. The ring copy is an ordinary event, trimmed
  like any other. 0038 H3's error partition is unchanged. 0046's sinks are
  bounded workers that never block, but a dial, restore or configured change
  does wait for its audit (row V23): the collector waits for the write up to
  the **fleet-log sink write deadline, 2 s** (row V34; 0046's Sizes table
  points here for it). If the event is not written by then, the change
  is refused with 3001 `busy` and `retryAfterMs` (always 2000 ms, the sink
  deadline), nothing is relayed, and the dial table is unchanged. The audit
  is never skipped to keep the relay moving, so Q15's durable copy is kept.
  A configured change refused this way is retried by the collector (U11;
  row V31).
* **A late audit** (row V35). At the deadline the collector withdraws an
  event that the sink has not started to write. An event already started
  that lands after the deadline is followed, when the sink recovers, by a
  second event, `cause: abandoned`, naming the first in `priorAuditId`:
  the durable log then shows that the change was refused and never relayed.
* **Relay failure** (row V24). A second event, `cause: relay_failed`, records
  a relay that failed after the first audit was written (section 9).
* **Producer refusal** (row V29). A second event, `cause: producer_refused`,
  records a producer that refused a relayed request or reported another
  floor (section 9).
* A 3001 `busy` is not a refusal of the request, and it writes no audit of
  its own. At the end of the lock wait no target rule was evaluated. At the
  fleet-log sink write deadline the rules were evaluated, but their outcome
  was neither written by the deadline nor relayed; a late write is followed
  by `cause: abandoned` (row V35).
* *Record pass 5 (owner ruling U26; row V23):* **a refusal under a stalled
  sink.** A 3004 or 3005 refusal waits for its audit up to the same 2 s
  deadline, then returns the refusal's own code, never 3001; an event not
  started by then is withdrawn, and one that lands late is followed by
  `cause: abandoned`, as row V35 says. Nothing is relayed either way.
* *Record pass 5 (owner ruling U32; row V47):* **shutdown.** A dial in force
  at a graceful shutdown is audited `cause: shutdown` (section 8).
* *Record pass 5 (owner ruling U17; row V41):* on a secondary instance the
  durable copy is the instance log `<name>.<id>.log` (0046 row L14) in
  place of the fleet log file (section 3).
* *Record pass 6 (owner rulings U41 to U46; row V52):* **the event's shape
  is its schema.** Every presence and value rule of the audit event is a
  keyword of one JSON Schema 2020-12 document in 0046's catalog dialect
  (Appendix A.4). The emitter builds each event through one constructor
  per variant *(record pass 12, 2026-12-27, row U50: one per live variant
  combination, 41, generated in LV1 over CS1's `ControlAudit`; record pass
  13, 2026-12-27: its optional members pointers tagged `omitzero`)*, and `Emit`
  validates it against that document before
  redaction, so an event outside the schema is never written. What no
  schema can state, the meaning of a value and the relation between two
  events, is listed in A.4, "Outside the schema", each with the test that
  pins it. An event records the facts known when it is written: it is
  written before the relay, so it carries no end estimate (A.4's
  `expiresAt` is removed; the results of A.1 and A.3, written after the
  reply, keep theirs, row V14).

### 11. Accepted risk

An agent, or a prompt-injected model, can raise a target to `DEBUG` for up
to an hour per dial, renewable without limit, each renewal audited, and read
the twice-redacted output through `get_internal_logs` or
`analyze_system_logs` (Q18). This states what Q18's "renewable" already
allows; a cap on renewals would be a new ruling. `TRACE`, quieting a level,
and persistent levels stay with a person.

*Record pass 5 (row V53, follow-up G20):* the `config` surface records an
edit of the config file, not who made it. An agent with write access to
that file is recorded as `surface: config`, as a person would be; telling
the two apart is out of scope, because the collector sees only the file.

### State table

Every decided row names its test, except the ruling rows U1–U16, which name
the rows that carry them; U2 names 0046's row A15, because the credential and
its gate are 0046's. Each test must first fail on a planted defect in a
scratch copy. Row IDs here are this record's own: V for behaviour, U for
owner rulings. "Q" numbers are 0046's ruling numbers. The rows moved from
0046 are mapped in More Information, "Split from 0046". Rows V23 and V24 are
decided by owner ruling U10, V31 by U11, V32 by U12, U15 and U16, V12 by U12
and U16, V33 by U13, and V21 and V22 by U14 (the fleet-wide level). Rows
V38–V40, which the same-day per-server answer added, were withdrawn with it
and are not reused. No row is open. The fresh full review and the first delta check are folded (More
Information); ~~the record stays `proposed` until the owner accepts it~~ the owner accepted it on 2026-12-15.
*Record pass 2 (2026-12-15):* rows Y1–Y3 are added, a letter new to this
table; each names its plant in the test cell. No earlier row changes. No row
is open.
*Record pass 3 (2026-12-15):* rows Y1 and Y2 are annotated; rows K3 and K4
are added, carrying a missing-case review's items M5 and M6 (review IDs).
They keep the IDs 0044 and 0046 give the same rulings; K1 and K2 are those
records' only. No V or U row changes. No row is open.
*Record pass 5 (2026-12-18):* the owner's rulings on the missing-case review
are rows U17–U37, each with its outcome and the test that pins it, through
the V or LP row that carries it. New rows: LP1–LP5, the collector-side
plumbing LV1 builds (their tests were the PLAN's alone, defect 1); V41,
V42, V44–V47, V49 and V50, decided; V43, V48, V51 and V52, **open**, each a
case a non-recommended ruling creates; V53 and V54, **out of scope**,
follow-ups G20 and G24. Rows V5, V13, V14, V15, V20, V23, V24, V26, V28,
V30, V31, V32 and V34 gain cases, and U3 and U12 are annotated; their
earlier text is kept, struck where it no longer holds. IDs V38–V40 stay
unused. The record returns to `proposed` until the owner rules the open rows
and approves this pass.
*Record pass 6 (2026-12-19):* the owner's rulings D1 to D6 on A.4 are rows
U41 to U46. V52 is decided. New rows V55 to V58 fill the four cells of D5
from the record's own rules. Rows V2, V4, V14, V18, V29, V30, V35, V36, V44,
V47 and U22 are amended, their earlier text kept and struck where it no
longer holds. Structural audit rules leave V18 for V52's generated vectors;
V18 keeps the value rules. ~~V43, V48 and V51 stay open in this text: the
owner ruled them on 2026-12-19, and the pass that records them is not this
one; IDs U38 to U40 are kept for those three rulings.~~ The record stays
`proposed`.
*Record pass 6, delta check (2026-12-19):* the owner's rulings on V43, V48
and V51 are rows U38 to U40, and the three rows are decided, each with its
test. Rows V18, V35, V52 and V57 gain dated notes for defects the check
found, and U18, U31, U32 and V46 are annotated. No row is open: 111 rows,
109 decided, 2 out of scope (V53, V54). The record stays `proposed` until
the owner approves record pass 6 with this check.
*Record pass 7 (2026-12-19):* the owner's ruling on item O4, "Add a
replyKind enum member", is row U47. Rows V18, V29, V30 and V52 are
amended, their earlier text kept and struck where it no longer holds. The
missing-case question on `replyKind` adds V59, V61 and V62, decided from
earlier rows and rulings, and V60, **open**, a reply that fits neither
kind. 116 rows: 113 decided, 2 out of scope (V53, V54), 1 open (V60). The
record stays `proposed`.
*Record pass 8 (2026-12-19):* the owner's ruling on V60, "Add replyKind
malformed", is row U48, and V60 is decided. Rows V18, V29, V30, V52, V61
and V62 are amended, their earlier text kept and struck where it no longer
holds. The code a malformed reply gives is row V63, **open**: the option
the owner read did not name it and no earlier rule does. The missing-case
question on `malformed` adds V64 and V65, decided from earlier rows. 120
rows: 117 decided, 2 out of scope (V53, V54), 1 open (V63). The record
stays `proposed`.
*Record pass 9 (2026-12-19):* the owner's ruling on V63, "3010 unavailable
(Recommended)", is row U49, and V63 is decided: a malformed reply gives
3010 in the event, to the caller and in the `levelChanges` entry (`unavailable`). Rows
V60 and V62 and the A.1, A.3, A.4 and A.5 text are annotated, their earlier
text kept and struck where it no longer holds. 121 rows: 119 decided, 2 out
of scope (V53, V54), 0 open. The record stays `proposed`; 0046's A.5 gains a
dated note, and 0046 stays `proposed` too.
*Record pass 10 (2026-12-20):* MCP 2026-07-28's removal of
`logging/setLevel` (SEP-2575) adds rows SL1 to SL7, a letter new to this
table, each decided from earlier rows and rulings (section 9, A.2, 0046
section 6 and rows Q10 and L13, 0046 section 14's "After S4"); no new owner
ruling is needed and none is recorded. No earlier row changes. 128 rows: 126
decided, 2 out of scope (V53, V54), 0 open. The record stays `accepted`.

| ID | Condition | Outcome | Test |
| :--- | :--- | :--- | :--- |
| V1 | `cssa.control.setLevel` from a control session with `minSeverity` at or louder than the target's configured level, `TRACE` included, and `ttlSeconds` 60–3600 | decided (owner rulings, 2026-12-12, U1 and U7) — audited in the fleet log file, then relayed as `{minSeverity, ttlSeconds}`; the result carries the `auditId`, the dial floor, the admission floor and the estimated end | `TestDashboardDialRaises` |
| V2 | A dashboard dial quieter than the target's configured level; `ttlSeconds` absent, or outside 60–3600, at the collector | decided (owner ruling, 2026-12-12, U7; crypto review K7) — refused with 3005, audited, nothing relayed, the floor kept; *record pass 6 (U42, V57):* the quieter dial and a TTL outside 60–3600 are audited `outcome: refused`; an absent `ttlSeconds` breaks A.1's form and is audited `outcome: rejected`, still 3005 | `TestDashboardDialNeverQuieter`, `TestDialTTLRange` |
| V3 | A dashboard restore with an agent dial, a dashboard dial, or no dial in force | decided (owner rulings, 2026-12-12, U7 and U8) — audited `cause: restore`, relayed `{restore: true}`; the dial in force ends; the producer reports its configured floor | `TestDashboardRestore` |
| V4 | Target `*`; an unknown name; a named managed server with no running instance, running and not cut over (0046 row Q28), or cut over with no live log session; `magictools` | decided (owner ruling, 2026-12-12, U4; crypto review K14; G12 fold) — 3005, audited with no `fromSeverity`, `toSeverity` or `targetState`; 3010, audited with `targetState: unknown`, nothing relayed; 3010, audited with `targetState` `not_running`, `not_cut_over` or `no_log_session`, nothing relayed; applied in process to MagicTools' own `logs.Handler`, with the same TTL, precedence, audit and revert; *record pass 6 (U42):* the four audits are, in order, `outcome: rejected` (A.4 variant `rejected`), `unavailable` with `targetState: unknown` (variant `unavailable-unknown`), `unavailable` with that `targetState` (variant `unavailable`), and `applied` | `TestDialTargets` |
| V5 | A configured managed server named `magictools`; *record pass 5 (U29):* one added later through the `servers.yaml` watcher (`watcher.go:308-311`) | decided — not managed; one error log names the entry; the other servers load; *record pass 5 (owner ruling U29):* the same on the watcher's path: the entry is not added, one error log names it, and the running servers are untouched | `TestMagictoolsNameReserved`; *record pass 5:* its watcher case; plant: the watcher adds the entry as a managed server |
| V6 | `analyze_system_logs` with `setLevel` and no targets; with listed targets, `magictools` among them; with an unknown name among them; with `server_id` and `setLevel` both given | decided (owner rulings, 2026-12-12, U5, and 2026-12-13, U12; G15 fold) — `magictools` and every managed sub-server, each listed as row V32 says; those targets; 3010 for that target, the others evaluated on their own; `server_id` filters the analysis only and the targets are those of `setLevel.servers`, as the declared description says; one `levelChanges` entry per target, placed before the analysis | `TestAnalyzeSystemLogsSetLevelTargets` |
| V7 | An agent dial of `DEBUG` where the configured level is `DEBUG` or quieter, and where it is `TRACE`; `INFO` where the configured level is quieter, and where it is `INFO` or louder; `TRACE`; `WARN`; `ERROR` | decided (owner ruling, 2026-12-12, U5) — applied, and 3005; applied, and 3005; 3005; 3005; 3005; every refusal audited | `TestAgentDialRaiseOrRestoreOnly` |
| V8 | An agent dial with `ttlSeconds` absent, 60–3600, or outside | decided (owner ruling, 2026-12-12, U5) — 900 s; as given; 3005 | `TestAgentDialTTL` |
| V9 | An agent `RESTORE` with an agent dial in force; with a dashboard dial in force; with no dial | decided (owner rulings, 2026-12-12, U5 and U8) — applied, relayed `{restore: true}`, the dial ends; 3004, the dashboard dial kept, nothing relayed; applied and relayed, the floor stays configured | `TestAgentRestore` |
| V10 | An agent dial while a dashboard dial is in force; an agent dial while an agent dial is in force; a dashboard dial while any dial is in force | decided — 3004, the dashboard dial kept; the newer agent dial replaces the older with a fresh TTL; the dashboard dial replaces it; each audited as a new event | `TestDialPrecedence` |
| V11 | `update_config` sets `logLevel` or `mcpLogLevel` to `DEBUG`; to `INFO` where the configured level is quieter, and where it is not; to `RESTORE`; to `TRACE`, `WARN` or `ERROR` | decided (owner rulings, 2026-12-12, U6, and 2026-12-13, U12) — an agent dial of `magictools` (`logLevel`) or a fleet-wide dial of every managed sub-server (`mcpLogLevel`, row V32), with the 900 s TTL, audited `surface: tool`, never written to the config file, and MagicTools' `LevelVar` set only through the dial function; applied, and 3005; as V9 per target; 3005; *record pass 5:* the in-memory field follows row V42 (owner ruling U18) | `TestUpdateConfigLevelIsAgentDial` |
| V12 | `update_config` `mcpLogLevel` when there is no managed server; when no managed server is cut over, some running and some not, among those not running one whose last instance had opened a CSSA session and one whose last instance had not | decided (owner rulings, 2026-12-13, U12 and U16) — an empty `levelChanges` list, nothing relayed or audited; one entry per server, each audited, nothing relayed: `unavailable`, code 3010, `targetState: not_cut_over` for each running server; for each one not running, by its last known state, `deferred`, `targetState: not_running` if its last instance had opened a CSSA session, else `unavailable`, code 3010, `targetState: not_cut_over` (row V32) | `TestUpdateConfigLevelNoTargets` |
| V13 | The producer receives `cssa.logs.setLevel` with `minSeverity` and `ttlSeconds` 60–3600; with `ttlSeconds` outside 60–3600; with `minSeverity` alone; with `restore: true` alone, a dial in force or not; with `restore: true` and any other member | decided (owner ruling, 2026-12-12, U8; G2 fold) — the dial is set, and the dial floor is the louder of it and the configured floor; 3005, the floor kept; the configured floor is set, and a dial in force stays, the dial floor being the louder of the two; any dial ends and the reply reports the configured floor; 3005, the floor kept; every reply carries `minSeverity`, `admissionFloor` and `configuredSeverity`; *record pass 5 (owner ruling U28, its LV1 case):* a `minSeverity` outside 1–24, in either form, is 3005 and the floor is kept | `TestProducerSetLevel`; *record pass 5:* its `minSeverity` 0 and 25 cases; plant: `minSeverity` 25 accepted |
| V14 | A wall-clock step on the producer during a dial; expiry with the collector gone; the collector's estimate of the end passes; the dialed instance exits | decided (crypto review K7) — the monotonic TTL is unaffected; the producer reverts on its own; the collector audits `expired` with the ended dial's surface; the same; *record pass 5 (owner ruling U33):* the collector's estimate, and so `expiresAt` and the `expired` audit, start at the producer's reply (for `magictools`, at the in-process apply); *record pass 6 (U41, V52):* that `expiresAt` is the one in `SetLevelResult` and in a `levelChanges` entry, both written after the reply; the audit event, written before the relay (section 10), carries no `expiresAt` | `TestDialLifecycle`; *record pass 5:* its estimate case, with the reply delayed 3 s on the fake clock; plant: the estimate started at the request |
| V15 | A log-session reconnect during a dial; a respawn during a dial | decided — the dial is kept; the dial ends and the child starts from `MCP_CSSA_LOG_LEVEL`, a fleet-wide dial in force reaching it as row V32 says | `TestDialLifecycle`; *record pass 5 (defect 3):* the reconnect case has a producer half in `fleet/` (LV1: the producer keeps its dial and TTL across a log-session reconnect; plant: the producer resets to its configured floor on reconnect) and a collector half (LV2) |
| V16 | A person changes a target's configured level: with no dial in force; with a dial in force quieter than the new configured level; with a dial louder than it; for `magictools` with an in-process dial in force | decided (G1 and G2 folds) — relayed with no TTL (applied in process through the dial function for `magictools`), audited `cause: config`, `surface: config`; the configured level is in force at once, and the dial stays in the table until its TTL with no effect while it is quieter; the dial's floor stays until its TTL, then the new configured floor applies; the dial survives, because `OnConfigReloaded` no longer sets the `LevelVar` | `TestConfiguredLevelChange` |
| V17 | Any dial, restore, refusal, configured change or expiry | decided (owner ruling, 2026-12-12, U3; crypto review K6) — one `cssa.control.audit` event per target, written to the fleet log file before any relay; the ring copy is ordinary; 0038 H3's error partition unchanged | `TestControlAuditDurable` |
| V18 | Audit members for a refusal of `*`; a refusal with 3010; a refusal with 3004 or 3005; a `deferred` target; a configured change; an expiry; a tool dial; a dashboard dial; a `relay_failed`, `producer_refused` or `abandoned` event | decided (G12 fold) — `target` `*`, no `fromSeverity`, `toSeverity`, `configuredSeverity` or `targetState`; `targetState` set, no `fromSeverity` or `toSeverity`, `configuredSeverity` absent only for `unknown`; ~~`toSeverity` equals `fromSeverity`~~; `targetState` set and no `refusedCode`, with `ttlSeconds` ~~and `expiresAt`~~; no `reason` or `requestedSeverity`; the ended dial's surface; `tool` named; `sessionId` and `reason` present, `peerPid` when known; `priorAuditId` and the first event's `surface`, `tool`, `target`, `sessionId`, `peerPid` and `reason`, with the per-cause rules of Appendix A.4; `surface` always assigned by the collector. *Record pass 6 (owner rulings U41 to U43; row V52):* every presence and value-range rule above is now a keyword of A.4's schema and is tested by V52's generated vectors, so a missed rule cannot be a missed case; a refusal carries `fromSeverity` and no `toSeverity` (it sets no floor), so the struck equality is gone; the audit carries no `expiresAt`. This row keeps the rules no schema can state, A.4's list "Outside the schema", items O1 to O13: for each scenario, the variant it yields and the values it carries (the dial floor and never the pressure floor, the ended dial's surface, max(remaining, 60), the last known state, the producer's reported floors, the cut name, the first event's actor repeated, `priorAuditId` naming an earlier event). *Record pass 6, delta check (2026-12-19), two unstruck clauses above read against A.4:* "a dashboard dial … `reason` present" holds for every dashboard request but a `rejected` one, whose `reason` is present only when non-empty (actor variant `dashboard-rejected`, row V57); "a `deferred` target … with `ttlSeconds`" holds for a deferred dial only (terms variant `dial-in-force`), and a deferred restore (U25) or configured change (V55) carries none (`no-terms`). *Record pass 7 (2026-12-19, owner ruling U47):* on a `producer_refused` event the presence of `toSeverity` and `configuredSeverity` is no longer a rule outside the schema: `replyKind` selects a `floors` variant (both required) or an `error` variant (both forbidden), and V52's vectors test it. Item O4 keeps only the value rules: `replyKind` matches the reply the producer sent, and on `floors` the floors are the reported `minSeverity` (never `admissionFloor`) and configured floor. *Record pass 8 (2026-12-19, owner ruling U48):* a `replyKind: malformed` event carries neither floor (variants `producer-refused-malformed` and `producer-refused-at-open-malformed`, a schema rule V52's vectors test), and item O4's value rule gains row V60's classification, pinned by V60's test | `TestControlAuditMembers`; *record pass 6:* one case per item O1 to O13, each asserting the variant and the values; plants: an expiry audited with `toSeverity` the pressure floor (O1); ~~a `producer_refused` after an error reply carrying a `toSeverity` (O4)~~ *(record pass 7: a schema breach now, caught by V52's generated vectors, `add-forbidden producer-refused-error … toSeverity`)*; a follow-up whose `sessionId` differs from its first event's (O12); *delta check:* O12's `truncated` case, an `abandoned` event after a rejected event whose `target` was cut; plant: that `abandoned` event without `truncated`; *record pass 7:* O4's cases, an error reply and a mismatched-floor reply, each asserting `replyKind` and, on `floors`, that `toSeverity` is the reported `minSeverity` with a pressure floor making `admissionFloor` differ; plants: a mismatched-floor reply audited `replyKind: error` (schema-valid, so only this test catches it); `toSeverity` filled from `admissionFloor`; *record pass 8:* O4's malformed case is V60's (`TestProducerReplyClassification`) |
| V19 | A dial in force while records are redacted | decided — redaction unchanged; only admission changes (0038 C5) | `TestDialNeverChangesRedaction` |
| V20 | An in-process collector restart with a dashboard dial, an agent dial and a fleet-wide dial in force; a collector process restart (0046 row D5; second re-check follow-up 5) | decided (gap fill, owner ruling U9) — the dial table is kept with each dial's surface and estimated end, so an agent dial is still refused with 3004 against the kept dashboard dial and each dial is audited `expired` at its end; every dial ends with the children and the process, and each child starts from `MCP_CSSA_LOG_LEVEL`; *record pass 5 (owner ruling U37):* U16's last known state per managed server is kept across the in-process restart, so a sleeping server whose last instance opened a CSSA session is still `deferred`, `not_running` under a later dial for "all" | `TestDialTableSurvivesCollectorRestart`; *record pass 5:* its last-known-state case; plant: the restart clears the last known state, so that server is reported `unavailable`, `not_cut_over` |
| V21 | The fleet-wide configured sub-server level with `mcpLogLevel` set; with only `logLevel` set; with none set; a value in lower case, `WARNING`, or any other string; `magictools`' configured level with `--debug`, with `--log-level`, with `logLevel` only, with none (second re-check follow-up 8; G13 fold) | decided (gap fill, owner ruling U9; restored by the re-ruling of owner ruling U14, 2026-12-13) — `mcpLogLevel`; `logLevel`, as `GetMCPLogLevel` reads it today; `INFO`, matching 0046 row L15; read case-insensitively, `WARN`, `INFO` with one warning naming the key, the same rule for the collector, for `MCP_CSSA_LOG_LEVEL` and for MagicTools' own handler; `TRACE`, the flag's value, `logLevel`, `DEBUG` | `TestConfiguredLevelResolution` |
| V22 | A config entry carries its own `logLevel`; a person changes, adds or removes one (second re-check follow-up 10; 0047 G18 re-ruling) | decided (gap fill, owner ruling U9; restored by the re-ruling of owner ruling U14, 2026-12-13, which withdrew the same-day "honour the per-server level") — unread: no per-server level exists, so the configured level, `MCP_CSSA_LOG_LEVEL` at spawn and every rule here stay row V21's; a change to such a field is no configured change, so nothing is relayed, audited or restarted; a dial can still raise one server | `TestPerEntryLogLevelUnread` |
| V23 | The fleet-log sink is stalled or failing when a dial, restore or configured change must write its audit before the relay (second re-check follow-up 7) | decided (owner ruling, 2026-12-12, U10) — wait, then refuse busy: the collector waits for the audit write up to the fleet-log sink's own write deadline; if it is not written by then, the change is refused with 3001 `busy` and `retryAfterMs`, nothing is relayed, and the dial table is unchanged; the values are row V34's, a configured change is retried as row V31 says, and a late audit is handled as row V35 says; *record pass 5 (owner ruling U26):* a 3004 or 3005 refusal whose audit meets the stalled sink waits the same 2 s, then returns its own code, never 3001; its event is withdrawn, or followed by `cause: abandoned` when it lands late, as row V35 says; nothing is relayed | `TestDialWaitsForDurableAudit`; *record pass 5:* its refusal cases (an agent `TRACE`, 3005; an agent dial against a dashboard dial, 3004); plants: the refusal returned as 3001; the refusal returned before the 2 s wait |
| V24 | The relay fails after the audit is written: the log session drops, or the producer sends no reply (found in the split) | decided (owner ruling, 2026-12-12, U10) — second audit, drop the dial: the collector writes a second `cssa.control.audit` with `cause: relay_failed`, returns 3010 `unavailable` to the caller, and removes the dial from its table; the producer may still hold the level, if it received it, until its TTL ends; a configured change's failed relay is row V30's; *record pass 5 (owner ruling U35):* when the failed relay is a dashboard dial that replaced an agent dial, no dial is left in the table and the agent dial is not restored; the event is `relay_failed` | `TestRelayFailureAudited`; *record pass 5:* its replaced-agent-dial case; plant: the replaced agent dial put back in the table |
| V25 | A config reload that changes no target's resolved configured level (for example `update_config trustServers`), with a `magictools` dial or a sub-server dial in force (G1 fold) | decided — the dial is kept; nothing is relayed or audited; MagicTools' `LevelVar` is untouched | `TestReloadWithoutLevelChangeKeepsDial` |
| V26 | `mcpLogLevel` changed from one level to another, added, or deleted; `logLevel` changed while `mcpLogLevel` is empty, and while it is set; `logLevel` changed while `--debug` or `--log-level` is in force; a zero-byte read of the config file; an edit first seen by the 30 s poll or SIGHUP (G1 and G13 folds; delta check E-5) | decided — a configured change for every managed server (three cases); for `magictools` and every managed server, and for `magictools` alone; none for `magictools`, whose flag outranks the file, and the sub-servers as resolved; skipped as transient on that same read, nothing audited, the next trigger reading the file again; detected, because every reload decodes the bytes it hashed; *record pass 5 (owner ruling U23), for a half-written non-empty read with `mcpLogLevel` missing, a read whose second read after the 500 ms settle differs, a stable read, and a read that does not parse:* not acted on while the write goes on, because the second read differs and that reload is dropped; that reload dropped and the next trigger reading again; acted on as above; no change, nothing audited, relayed or restarted, the levels in force kept | `TestConfiguredChangeDetection`; *record pass 5:* its four re-read cases on the fake clock; plants: a half-written read acted on, restarting the legacy children; a parse error audited as a configured change |
| V27 | A configured change for a cut-over server; a change of the legacy level (`GetMCPLogLevel`), `logLevel` changed while `mcpLogLevel` is empty included, while some running servers are not cut over (G1 fold; delta check E-5) | decided — relayed `{minSeverity}`, never a restart; only the running servers that are not cut over are restarted, through `OnMCPLogLevelChanged`'s restart mechanism with the new trigger and scope of section 2, the cut-over servers untouched; each target audited `cause: config` | `TestConfiguredChangeRestartsOnlyLegacy` |
| V28 | Two requests for one target in flight at once, from any surfaces, a configured change included; a second request still waiting when the lock wait ends (G3 fold) | decided — handled one after the other in arrival order, each checked and audited against the table the previous one left; 3001 `busy` with `retryAfterMs`, not audited, nothing relayed; a configured change waits with no bound; *record pass 5 (owner ruling U27):* the lock wait is 9 s (row V34), and a configured change refused with 3001 releases the lock while it waits `retryAfterMs`, so a request arriving meanwhile is handled in between | `TestDialSerialisedPerTarget`; *record pass 5:* its retry case; plant: the configured change holds the lock across its retries, so the waiting request gets 3001 |
| V29 | The producer answers a relayed dial or restore with an error; with a dial floor other than the expected one (G4 fold) | decided — a second audit `cause: producer_refused`, `refusedCode` the producer's code, ~~`toSeverity` its kept floor~~ *record pass 6:* no `toSeverity` or `configuredSeverity`, because an error reply reports no floor; the producer's code returned to the caller; the dial not entered in the table; for a mismatched floor the same with `refusedCode` 3010, `toSeverity` the reported floor (*record pass 6:* the reported `minSeverity`, never `admissionFloor`, and `configuredSeverity` the reported configured floor), and 3010 to the caller, the dial removed from the table; *record pass 7 (owner ruling U47):* the error reply's event carries `replyKind: error` (A.4 variant `producer-refused-error`), the mismatched floor's `replyKind: floors` with both floors and `refusedCode` 3010 (`producer-refused-floors`); `replyKind` is the collector's reading of the reply's JSON-RPC form (an `error` member, or a `result` whose floor is not the one expected), never a member the producer sends (row V61); *record pass 8 (owner ruling U48; row V60):* a reply that passes 0046 row W1 and fits neither is `replyKind: malformed` (A.4 variant `producer-refused-malformed`), with no floor and the code of row V63 (open), the producer's reply establishing none; the dial is not entered, or is removed, as above | `TestProducerRefusalAudited`; *record pass 6:* plant: the error-reply event carrying the first event's `fromSeverity` as `toSeverity` (*record pass 7:* that event now fails A.4's schema at `Emit`, so the plant is caught by V52's vectors and by this test's `ErrInvalid`); *record pass 7:* its `replyKind` cases, one per reply kind on each of `surface` `dashboard` and `tool`; plants: the mismatched floor audited `replyKind: error` with no floors; an error reply audited `replyKind: floors` with the first event's floors copied in; *record pass 8:* its malformed cases, on `dashboard` and `tool` (row V60's) |
| V30 | A cut-over child (its current instance has opened a CSSA session) spawned before a configured change, whose log session opens after it; a child that speaks CSSA but has opened no session when the change is detected (second delta check); a child whose log session is reconnecting when the change happens, an in-process collector restart included; a configured-change relay that fails (G5 fold) | decided — at every log-session open the collector first sends `{minSeverity}` with the configured level, so the change reaches it when that cut-over server's log session opens; not cut over (0046 row Q28), so restarted by the legacy path of row V27 and never also relayed for that change, its new spawn taking the change from `MCP_CSSA_LOG_LEVEL`; the same as the first case; audited `relay_failed` with `surface: config`, no caller, and sent again at the next log-session open, where its delivery is audited `cause: config`; *record pass 5 (owner ruling U20), for the producer refusing the configured-level send at a log-session open, and reporting another configured floor:* audited `producer_refused` with `surface: config`, the session kept, step 2 still run, and the configured level sent again at that target's next open; the same; *record pass 6 (A.4 variant `producer-refused-at-open`, item O5):* the event carries `priorAuditId` only when the refused send delivered a configured change audited at that open; a routine step-1 send has no audit of its own, so its refusal carries none; *record pass 7 (U47):* that variant is split, `producer-refused-at-open-error` for a refusal (no floors, the producer's code) and `producer-refused-at-open-floors` for another configured floor (both floors, 3010), with `priorAuditId` under item O5 in both; *record pass 8 (U48; row V60):* a malformed reply at an open is a third, `producer-refused-at-open-malformed` (no floors, the code of row V63, `priorAuditId` under item O5), with U20's outcome above: the session kept, step 2 still run, the configured level sent again at the next open | `TestConfiguredLevelReachesLateSessions`; *record pass 7:* its two refusal cases assert `replyKind` `error` and `floors`; plant: the other-configured-floor case audited with `toSeverity` alone; *record pass 8:* its malformed-at-open case; plant: the session closed on the malformed reply; *record pass 6:* its routine-send and re-send refusal cases; plant: a routine-send refusal given the target's last `cause: config` audit as `priorAuditId`; *record pass 5:* its two refusal cases; plants: the session closed on the refusal; step 2 skipped after it; no re-send at the next open |
| V31 | A configured change refused with 3001 by a stalled fleet-log sink; the configured level changes again before a retry succeeds (G6) | decided (owner ruling, 2026-12-13, U11; the second case a gap fill) — the collector retries it itself after `retryAfterMs` until its audit is written, then relays it; the audit is never skipped, and the change is late, never lost; each attempt resolves the configured level current at that attempt, so the latest edit is audited and relayed; *record pass 5 (delta E-6 residue; gap fill under U9, from rows V25 and this row's second case):* when an A to B to A edit leaves the level a retry resolves equal to the last one applied, the retry stops: no configured change, nothing audited or relayed | `TestConfiguredChangeRetriedUntilAudited`; *record pass 5:* its A-B-A case; plant: the retry audits and relays A again |
| V32 | An agent dial for "all": a cut-over server with a live log session; a running server that is not cut over (0046 row Q28); a server with no running instance (sleeping or not yet started) whose last instance had opened a CSSA session, and one whose last instance had not or that never started in this process; a cut-over server whose log session is not live; a server whose log session opens during the dial's TTL with at least 60 s left, and with less, any of the above included; an agent `RESTORE` for "all"; a later agent dial for "all" (G7) | decided (owner rulings, 2026-12-13, U12, U15 and U16; the `no_log_session` outcome is a gap fill) — evaluated and applied as a named target; `unavailable`, code 3010, `targetState: not_cut_over`, audited; `deferred`, `targetState: not_running`, and `unavailable`, code 3010, `targetState: not_cut_over`, respectively, by last known state, audited; `deferred`, `targetState: no_log_session`, audited; after the configured level, relayed with `ttlSeconds` max(remaining TTL, 60) if the target has no dial in force, audited `cause: dial`, so with less than 60 s left it is relayed 60 s and may stay raised up to 60 s past the dial's end; the fleet-wide dial ends and each listed target is restored under section 7; it replaces the fleet-wide dial with a fresh TTL; *record pass 5, for (owner ruling U19) a relay at a log-session open that succeeds, that fails, and that the producer refuses; (U24) a per-target restore, from the dashboard and from the agent, while the fleet-wide dial is in force, then that target's next open; (U25) an agent `RESTORE` for "all" with a `deferred` target, whose next open comes before the ended dial's TTL would end, and after:* entered in the table as an agent dial with the fleet-wide dial's tool and an end of the reply time plus the relayed TTL, audited `expired` at that end; audited `relay_failed` or `producer_refused` with `surface: tool`, nothing entered, no caller, no retry; the target excluded from the fleet-wide dial until it ends, so nothing of it is relayed at that open; reported `deferred`, audited, and `{restore: true}` delivered at that open, audited `cause: restore`; nothing delivered | `TestFleetWideDialReachesLateServers`; *record pass 5:* its seven cases; plants: the relay at open not entered, so no `expired` audit; a failed relay at open retried; a dashboard restore undone at the next open; the pending restore not delivered, or delivered after the old TTL |
| V33 | A dial applied while the pressure policy holds a quieter floor; pressure starting while a dial is in force; pressure recovering with the dial in force, and after it ended (G9) | decided (owner ruling, 2026-12-13, U13) — the admission floor is the quieter of the dial floor and the pressure floor, the dial stays recorded with its TTL running, the result carries `minSeverity` the dial floor and `admissionFloor` the floor in force, and the audit's `toSeverity` is the dial floor; the same; the admission floor returns to the dial floor; it returns to the configured level | `TestPressureOutranksDial` |
| V34 | The fleet-log sink write deadline; the relay reply deadline; `retryAfterMs` (G10 fold) | decided — 2 s; 5 s, after which the collector closes that log session (0038 H4) and treats the relay as failed (row V24); always 2000 ms; ~~the per-target lock wait is the sum of the two deadlines, 7 s~~ *record pass 5 (owner ruling U27):* the per-target lock wait is 9 s, a holder's worst case of the 2 s audit, the 5 s relay and the 2 s second audit | `TestDialDeadlines`; *record pass 5:* plant: the lock wait 7 s, so a waiter behind a holder that writes a second audit gets 3001 |
| V35 | An audit queued to a stalled sink that has not started when the deadline passes; one already started that lands after the deadline; the `levelChanges` entry for a 3001 (G11 fold) | decided — withdrawn, never written; followed, when the sink recovers, by a second event `cause: abandoned` naming it in `priorAuditId`, nothing relayed; outcome `busy`, `code` 3001, `retryAfterMs`, no `auditId`; *record pass 6:* the `abandoned` event carries no floor, code or terms (A.4 variant `abandoned`), and follows a late event of ~~any cause and~~ *(delta check, 2026-12-19:)* any cause but `expired` and `shutdown`, and of any surface, a configured change's included (row V56). *Delta check:* section 10 withdraws an event at the sink deadline a change waits for; an `expired` event has no waiter and no such deadline, and the `shutdown` batch is lost, not retried, at its one 2 s wait (row V48), so neither is followed by `abandoned`. "Any cause" would also have let an `abandoned` event follow a dashboard `expired` or `shutdown` event, which carries no `sessionId`, while actor variant `dashboard-abandoned` requires one and item O12 makes it repeat the first event's | `TestLateAuditAbandoned`; *delta check:* its expiry case; plant: an `expired` audit followed by `abandoned` |
| V36 | Where `levelChanges` appears; an `analyze_system_logs` call whose analysis fails after its targets were evaluated (log file missing, tail failed); `isError` (G14 fold) | decided — a top-level member of the JSON envelope in the result text, beside `metadata` and before the analysis in `analyze_system_logs`, and in a JSON code block after the sentence in `update_config`; a result, not a tool error, with `levelChanges` first and `analysisError` in the envelope; `isError` is true exactly when `levelChanges` is non-empty and no entry is `applied` or `deferred`; *record pass 6 (U42, V57):* a `levelChanges` entry's `outcome` gains `rejected` (code 3005), the same five request outcomes A.4 uses plus `busy`, so the result and the audit share one vocabulary | `TestLevelChangesResultShape`; *record pass 6:* its rejected-entry case; plant: a rejected target reported `refused` |
| V37 | A request that breaks several rules: an agent `TRACE` for an unknown name; an agent `RESTORE` against a dashboard dial on a target with no live log session; a dashboard dial with a bad TTL against an agent dial (G16 fold) | decided — checks in section 7's order, the first failure's code returned: 3010; 3010; 3005 | `TestDialCheckOrder` |
| V41 | On a secondary instance (not the primary; a stdio-mode instance included; 0046 row A23, ruling Q24): an agent dial of `magictools`; of a named managed server; for "all"; `update_config` `logLevel` and `mcpLogLevel`; a configured change of `magictools`' level and of the sub-server level; the instance log's sink stalled (record pass 5, review R1) | decided (owner ruling, 2026-12-18, U17) — applied in process with the same TTL, precedence, audit and revert, the audit's durable copy the instance log `<name>.<id>.log` (0046 row L14); 3010 `unavailable`, `targetState: not_cut_over`, audited, nothing relayed; `magictools` applied and every managed sub-server listed `unavailable`, `not_cut_over`, each audited; the same, by target; applied in process and audited `cause: config` to the instance log, and the running sub-servers restarted through the legacy path (row V27); 3001 `busy` as row V23; nothing is written to any fleet log file | `TestSecondaryInstanceLocalDial` (LV2), with its tool cases in `TestAnalyzeSystemLogsSetLevelTargets` and `TestUpdateConfigLevelIsAgentDial` (LV3); plants: a sub-server on a secondary reported `deferred` or relayed; the audit written to the ring only, or to a fleet log path; `magictools` refused on a secondary |
| V42 | `update_config` `logLevel` `DEBUG` applied, and `mcpLogLevel` `DEBUG` with the fleet-wide dial recorded; that dial ending by its estimated end, by a restore from either surface, by its replacement with a dashboard dial or an `analyze_system_logs` dial, or by `relay_failed` or `producer_refused`; a renewal by `update_config`; a reload during the dial with the file's level unchanged, and changed; a crash or process restart during the dial; an `update_config` of another key, and `SaveConfiguration`, during the dial; a spawn during the dial (record pass 5, review R2) | decided (owner ruling, 2026-12-18, U18) — the in-memory `LogLevel` or `MCPLogLevel` holds `DEBUG`, the config file untouched; at that end the field is set to the current file value (the snapshot of section 2), with no audit beyond the end's own; kept, with the fresh TTL; no configured change, the field still `DEBUG`; a configured change judged on the snapshot, the field set to `DEBUG` again over the reloaded value, and the undo then restores the new file value; nothing persisted, and the next start reads the file (row V20); the file's `logLevel` and `mcpLogLevel` unchanged, written from the snapshot; `MCP_CSSA_LOG_LEVEL` and the configured level resolved from the snapshot, never from the mutated field | `TestUpdateConfigMutationExpiresWithDial` (LV2 for the snapshot and the undo; LV3 for `update_config`'s wiring); plants: the field left `DEBUG` after the dial's end; the undo restoring the pre-dial value after a reload changed the file; the mutation alone raising `cause: config` at a reload; `SaveConfiguration` writing `DEBUG`; `MCP_CSSA_LOG_LEVEL` read from the mutated field |
| V43 | A legacy child (not cut over) spawned, or restarted by the legacy path, while the mutated `MCPLogLevel` of row V42 is in force: its `ORCHESTRATOR_LOG_LEVEL` reads `GetMCPLogLevel` (`lifecycle.go:776`) and has no TTL; and whether the mutation or its undo restarts running legacy children (record pass 5; created by U18) | ~~**open** — (a, recommended) legacy spawns read the snapshot, so the mutation reaches no child and neither it nor its undo restarts one; cost: the mutation is then seen only by in-process readers such as the snapshot's `mcp_log_level`. (b) Legacy spawns read the mutated value, and the undo restarts, through the legacy path, the legacy children spawned during the dial; cost: an agent action causes restarts, which row V27 otherwise ties to a person's edit. (c) Legacy spawns read the mutated value and keep it until their next respawn; cost: a level that outlives the TTL, against "Nothing sticks by accident"~~ *Record pass 6, delta check:* decided (owner ruling, 2026-12-19, "The file value; no restart (Recommended)", U38; option (a)) — a legacy child spawned, or restarted by the legacy path, while an agent's level dial is in force gets the configured (file) value: its `ORCHESTRATOR_LOG_LEVEL` is resolved from the snapshot of section 2 at the spawn (`internal/client/lifecycle.go:~~776~~ 781` *(LV0 re-ground, 2026-12-22)*, which today reads `GetMCPLogLevel`, the mutated field), never from the mutated `MCPLogLevel`; nothing restarts when the dial ends, by expiry, restore, replacement or failure; in-process readers, the snapshot's `mcp_log_level` (`internal/client/snapshot_helpers.go:138`), still read the mutated field, as row V42 says. The cost stated in (a) is accepted | ~~none until ruled; LV2~~ `TestLegacySpawnReadsFileLevel` (LV2): with `update_config` `mcpLogLevel` `DEBUG` in force over a file value of `WARN`, a legacy spawn and a legacy-path restart each get `ORCHESTRATOR_LOG_LEVEL=WARN`; the dial's end by expiry and by restore restarts no child (the fake managed servers count no restart); the snapshot's `mcp_log_level` reads `DEBUG` during the dial; plants: the spawn reading `GetMCPLogLevel`, so the child gets `DEBUG`; the dial's end restarting the legacy children |
| V44 | Input edges (review R12, G27): a name listed twice; an empty name; a name over 128 bytes; a list longer than the managed servers plus one; a lower-case level (`debug`, `restore`); `WARNING` or another string; `RESTORE` with `ttlSeconds`; a `ttlSeconds` that is not a JSON integer; an agent `reason` over 256 bytes; a dashboard `reason` empty or over 256 bytes; a `minSeverity` outside 1–24 in `SetLevelParams` (record pass 5) | decided (owner ruling, 2026-12-18, U28) — one target, one entry at its first position; 3005 for that target, audited; the same; a malformed request: 3005, no target evaluated, audited as a refusal of `*`; read case-insensitively, as `DEBUG` and `RESTORE`; 3005; 3005; 3005; 3005; 3005; 3005 at the collector (the producer's case is row V13's); *record pass 6 (U42, U45; rows V57, V58):* each 3005 here is `outcome: rejected` in the audit and in its `levelChanges` entry, the over-long list one event and one entry with `target` `*`; a name over 128 bytes and a `reason` over 256 are recorded cut, with `truncated` | `TestDialInputEdges` (LV3 for the tools; its `SetLevelParams` cases in LV2 at the collector); plants: a duplicate giving two entries; `debug` refused; `WARNING` applied as `WARN`; `RESTORE` with `ttlSeconds` accepted; `ttlSeconds` 900.5 accepted; an empty dashboard `reason` accepted; a 200-name list evaluated name by name |
| V45 | The declared annotations of `analyze_system_logs` and `update_config`; `update_config`'s declared description (review R14, G21; `inventory.go:253,258`) | decided (owner ruling, 2026-12-18, U30) — `readOnlyHint: false` and `idempotentHint: false` on both, their other annotations unchanged; the description of section 6: the level keys set a temporary agent dial, never written to the config file, and the other keys are written | `TestLevelToolAnnotations`, beside `inventory_annotations_test.go` (0015) (LV3); plants: `update_config` keeping `idempotentHint: true`; the description still saying "Writes persistent configuration changes" |
| V46 | MagicTools' tool inventory, a static embedded JSON (`internal/handler/inventory.go`), against A.3's "declared from Go types" (0033) (review R14, G22) | decided (owner ruling, 2026-12-18, U31) — a generator derives the inventory from Go types; the committed inventory is its output; a test fails when the committed inventory differs from a fresh generation; the generator has its own tests. ~~Its scope and its mechanism are open, row V51~~ *Record pass 6, delta check (U40):* its mechanism is row V51's, `fleet/presentation`'s standard-library generator | `TestInventoryMatchesGenerated` and the generator's own tests (LV3); plants: a hand edit of the committed inventory fails the match; a Go input field renamed without regenerating fails it |
| V47 | A graceful shutdown with a dashboard dial, an agent dial, a relayed fleet-wide entry and a `magictools` dial in force; a crash; an in-process collector restart; a secondary instance's graceful shutdown (review R14, G25) | decided (owner ruling, 2026-12-18, U32) — one `cssa.control.audit` event per dial, `cause: shutdown`, with the ended dial's `surface` (and `tool`), `fromSeverity` the dial floor, `toSeverity` and `configuredSeverity` the configured level, and no `ttlSeconds`, `expiresAt`, `reason`, `requestedSeverity`, `refusedCode` or `priorAuditId` (*record pass 6:* A.4 variants `ended`, `dashboard-dial-ended` or `tool-dial-ended`, and `no-terms`; `toSeverity` is the floor the target returns to and `configuredSeverity` the target's configured level, two meanings whose values coincide here, with no rule tying the members, item O2); none; none (row V20); the same, to the instance log (row V41). A.4's `cause` enum gains `shutdown` in LV1, under 0046's S8, before CSSA's tag | `TestShutdownAudit` (LV2); A.4's enum in `TestSchemasMatchAppendixA` (LV1); plants: no event at a graceful shutdown; an event at an in-process restart; `shutdown` missing from A.4's enum, which fails S8 |
| V48 | Where the `shutdown` events of row V47 sit in 0046's shutdown order (0046 ~~section 9~~ section 12, *delta check: corrected, the order is section 12's*, row X2), and how long a graceful shutdown waits for them (record pass 5; created by U32) | ~~**open** — (a, recommended) one batch, written to the fleet-log sink before 0046's order closes it, with one 2 s wait for the batch; an event not written by then is lost, not retried, and the shutdown is never delayed more than 2 s; cost: a note against 0046's X2 order. (b) Each event waits its own 2 s in turn; cost: a shutdown delayed up to 2 s per dial. (c) No wait, best effort; cost: every event may be lost, against Q15's durable copy~~ *Record pass 6, delta check:* decided (owner ruling, 2026-12-19, "One batch, one 2 s wait (Recommended)", U39; option (a)) — the `shutdown` events of row V47 are one batch, emitted by one dependent flusher that MagicTools registers with 0046's `Engine.OnShutdown`; it runs in step 1 of 0046's section 12 shutdown order (row X2), where admission is still open, so its `Emit` calls are accepted, and before step 2 stops admission and step 4 closes the sinks. It waits once for the fleet-log sink (on a secondary instance, the instance log's sink, row V41) to write the whole batch, up to 2 s, which is step 1's own per-flusher deadline (the smaller of 2 s and the time left in the shutdown context). An event not written by then is lost and not retried; it is never withdrawn and never followed by `abandoned` (row V35). The shutdown waits at most that one deadline for the batch. X2's order needs no change: the batch is a step 1 flusher, the kind that step already runs | ~~none until ruled; LV2~~ `TestShutdownAudit` (LV2), its batch cases on the fake clock: four dials in force give one flusher that emits four events before admission stops, and the shutdown waits for them once; with the sink stalled, the shutdown returns after 2 s with the events counted as lost and no retry or `abandoned` event; with 0.5 s left in the shutdown context, the wait ends at 0.5 s; plants: one 2 s wait per event, so four dials delay the shutdown 8 s; the events emitted after admission stops, so `Emit` returns `ErrClosed`; a lost event retried |
| V49 | A request with several targets, each slow (a stalled sink, a slow producer); the order of `levelChanges` (review R14, G29) | decided (owner ruling, 2026-12-18, U34) — the targets are evaluated, audited and relayed concurrently, each under its own per-target lock, so the call waits for its slowest target, not the sum; entries in request order, and for "all" `magictools` first, then the managed servers in name order; the order of audit events across targets is not specified | `TestDialTargetsInParallel` (LV2); plants: targets handled one after another, so three slow targets take three times one target's wait; entries in completion order |
| V50 | LV2 committed and LV3 not, or LV3 reverted alone (review R15; PLAN rollback) | decided (owner ruling, 2026-12-18, U36) — LV2 and LV3 reach `main` in one push; a rollback reverts LV3's commit and LV2's together, in one push | A Python read, before the push that carries LV2's commit, that the outgoing range also holds LV3's commit, recorded in the PLAN's execution record at LV3's exit; plant: a scratch range holding LV2's commit alone fails the read |
| V51 | The generator of row V46: which tools it covers, and how it derives schemas from Go types (record pass 5; created by U31) | ~~**open** — (a, recommended) every tool in the inventory, from Go input structs, by a standard-library `reflect` generator in this repository run by `go generate`, checked by `TestInventoryMatchesGenerated`; no new module and no direct go-sdk import; cost: every tool's schema regenerated, overlapping 0044's P6 inventory tests and 0050-REPORT's removal. (b) Only the two tools this record changes, the rest static; cost: two sources of truth in one inventory. (c) Through 0033's `fleet/presentation`; cost: LV3 waits for an unbuilt package that has no PLAN~~ *Record pass 6, delta check:* decided (owner ruling, 2026-12-19, "fleet/presentation with a stdlib generator (Recommended)", U40) — the generator is 0033's `presentation` package at the home 0048 names, `fleet/presentation`, built under a new record of its own (not yet written; its number is not taken here), whose first content is a standard-library `reflect` generator of tool schemas from Go input structs together with 0033's vocabulary. It covers every tool in MagicTools' inventory, as row V46's committed inventory is its whole output. LV3's inventory is generated through it, so LV3 waits until that record is accepted and its generator has landed in `fleet/`; since LV2 and LV3 reach `main` in one push (U36, V50), LV2's push waits with it. The costs of (a) (every tool's schema regenerated) and (c) (LV3 waits for a package not yet built) are both accepted. No direct go-sdk import, as 0048's `no-direct-go-sdk` gate already requires in `fleet/`. **Open question for the `fleet/presentation` record, not decided here:** whether its generator infers schemas with jsonschema-go (`jsonschema.For`, the inference go-sdk uses), now that 0046's record pass 9 makes jsonschema-go a `fleet` dependency (0046 Q31; X3 confines it to `fleet/cssa/internal/schema` inside `fleet/cssa/...` only), or stays with standard-library reflection as ruled here; that record decides it and states which rule it changes | ~~none until ruled; LV3~~ `TestInventoryMatchesGenerated` (LV3), as row V46 says, run through `fleet/presentation`'s generator, and its import case: a `go list -deps` read that the inventory generator MagicTools runs is `fleet/presentation`'s and no root-module copy; plants: a root-module `reflect` generator substituted for `fleet/presentation`'s fails the import case; an inventory with one tool left static fails the match. Entry check, recorded in LV3's execution entry: the `fleet/presentation` record's status `accepted` and its generator's file and line at LV3's tree |
| V52 | A.4's "exactly when" presence rules, which 0046's restricted profile cannot state even with `pattern`: it has only `Required bool` (record pass 5; follow-up G23; left by U22) | ~~**open** — (a, recommended) A.4's schema marks the always-present members `req` and the conditional ones optional; the emitter enforces the conditional rules under row V18; S8 goldens that schema; cost: a one-line A.4 preamble. (b) Extend 0046's profile with conditional presence; cost: a second S13 amendment and a wider validator, re-approved before CS1. (c) One schema per `cause`; cost: eight schemas and a wider S8~~ *record pass 6:* decided (owner rulings, 2026-12-19, U41 to U46; the options above were superseded by the design study's D1) — A.4 is one JSON Schema 2020-12 document in 0046's catalog dialect (0046 section 3, rows S13 and S23): every member typed once at the root, `additionalProperties: false`, and three facets, `effect`, `actor` and `terms`, each a `oneOf` of variants keyed by explicit tag members (`cause`, `outcome`, `targetState`, `surface`), every member a facet owns marked required, optional or `false` in each of its variants. The schema states every presence and value-range rule; jsonschema-go validates it at `Emit`, before redaction, and the collector validates it at ingress without `pattern` (0046 S22). Only A.4's "Outside the schema" items O1 to O13 stay outside, each pinned by V18 or the row it names. *Record pass 7 (2026-12-19, owner ruling U47):* a fifth tag, `replyKind`, keys the effect facet's four `producer_refused` variants, so item O4's co-presence of `toSeverity` and `configuredSeverity` is a keyword, and O4 keeps only its value rules. *Record pass 8 (2026-12-19, owner ruling U48):* `replyKind` gains `malformed` and the effect facet two variants, 15 in all, still five tags; a `malformed` event's absence of floors is a keyword, and its `refusedCode` cell waits for row V63 | `TestControlAuditSchemaVectors` (LV1, fleet): the committed document passes 0046's `ParseSchema` (dialect and S23 rules); for every live combination of variants, one minimal valid instance, then one plant each per required member removed, per forbidden member added, per narrowed bound and pattern broken by one, per tag value outside its variant, and per undeclared member; every valid instance passes jsonschema-go and every plant fails, each failure printed as `FAIL <case>` and the run going on; the document's members and facet tables equal this Appendix A.4 (0046's `scripts/check_catalog_schemas.py`); the Go payload type's JSON members equal the document's properties. Plants (scratch copy): `toSeverity` made optional in variant `refused`; `targetState` dropped from variant `deferred`'s `required`; the `auditId` pattern written unanchored, ~~so a 33-hex value passes~~ *(delta check, 2026-12-19: which `ParseSchema` refuses by 0046 S13's anchoring rule; no vector can catch it, because with `maxLength` 32 a 33-hex value fails `maxLength` and a 32-byte value matches a 32-hex pattern only as a whole, seen on a scratch copy with jsonschema-go v0.4.3: the unanchored copy passed all 1,548 generated vectors, and only with `maxLength` raised to 64 did the 33-hex vectors pass and fail the run)*; a cell of A.4's effect table flipped from ✗ to O, which the Python read fails. *Record pass 7 (U47), seen on a scratch copy with jsonschema-go v0.4.3:* the document from the edited tables is valid against the 2020-12 meta-schema and gives 3,042 generated vectors (51 live variant combinations), every verdict equal to the oracle's; the record pass 6 document accepts both plants the record names, a `producer_refused` event after an error reply carrying a `toSeverity` and a mismatched-floor event with `configuredSeverity` missing, and the edited one refuses both (generated cases `add-forbidden producer-refused-error … toSeverity` and `drop-required producer-refused-floors … configuredSeverity`). Plants: `toSeverity` made `true` in variant `producer-refused-error`; `configuredSeverity` dropped from variant `producer-refused-floors`' `required`; `configuredSeverity` made `true` in `producer-refused-at-open-error`; `refusedCode` widened to 3001–3014 in `producer-refused-floors`; each fails the run (2, 2, 1 and 4 FAIL lines); a facet with one tag over 0046's cap, which `ParseSchema` refuses (seen on the scratch copy as the five-tag effect facet failing the dialect check at the old cap of four). *Record pass 8 (U48), seen on a scratch copy with jsonschema-go v0.4.3, once for each of row V63's three options:* the document valid against the 2020-12 meta-schema; 3,816 generated vectors under options (a) and (b) and 3,810 under (c), 54 live combinations each, every verdict equal to the oracle's; the record pass 7 document refusing the four malformed controls. Plants: `toSeverity` made `true` in `producer-refused-malformed`; `configuredSeverity` made `true` in `producer-refused-at-open-malformed`; `priorAuditId` dropped from `producer-refused-malformed`'s `required`; under options (a) and (b), `refusedCode` dropped from it; each fails the run (2, 1, 2 and 2 FAIL lines) |
| V53 | An agent with write access to the config file edits it (follow-up G20) | out of scope — recorded `surface: config`, as a person's edit is (section 11); the collector sees only the file and cannot tell who wrote it, and no ruling asks it to | none |
| V54 | A surface that lists the dials in force (follow-up G24) | out of scope — no surface lists them in v1; each dial is in its result, its audit events and the dashboard's view of its own call; a listing surface would be a new decision, and no ruling asks for one | none |
| V55 | A configured change audited per target: a cut-over server with a live log session; `magictools`; a running server not cut over (legacy restart); a cut-over server with no live log session; a managed server with no running instance (record pass 6; design study D5 cell 1) | decided (owner ruling, 2026-12-19, U45, filled from section 2's paths and A.4's one definition of `outcome`) — `applied` with `fromSeverity`, `toSeverity` and `configuredSeverity`; the same, applied in process; `applied`, `fromSeverity` and `toSeverity` the old and the new configured level (no dial reaches a child that is not cut over); `deferred`, `targetState: no_log_session`, `configuredSeverity` only, delivered at the next open as section 9 says; `deferred`, `targetState: not_running`, `configuredSeverity` only, taken from `MCP_CSSA_LOG_LEVEL` at the next spawn. Each with `surface: config` and no `tool`, `sessionId`, `peerPid`, `reason` or terms | `TestConfiguredLevelChange` (LV2), its five outcome cases; plants: the no-session case audited `applied`; the not-running server given no event; the legacy restart audited with no floors |
| V56 | A configured change's audit started late, landing after the sink deadline (record pass 6; design study D5 cell 2) | decided (owner ruling, 2026-12-19, U45, filled from row V35, which names no cause, and owner ruling U11) — the collector retries the change with a new audit (V31), and the late first event is followed, when the sink recovers, by `cause: abandoned`, `surface: config`, `priorAuditId` naming it, with no other member (A.4 variants `abandoned` and `config`) | `TestLateAuditAbandoned` (LV2), its configured-change case; plant: the late configured-change event followed by nothing |
| V57 | A request that fails section 7's first check (its form): a target of `*`; the over-long list; an empty name; an unparseable level; `RESTORE` with `ttlSeconds`; a non-integer `ttlSeconds`; a dashboard request missing `ttlSeconds` or `reason`, or carrying both a dial and `restore: true`; an empty dashboard `reason`; a `reason` over 256 bytes; and the shape of its `levelChanges` entry (record pass 6; design study D5 cell 3) | decided (owner rulings, 2026-12-19, U42 and U45, filled from section 7's order of checks) — `outcome: rejected`, `refusedCode` 3005, no `fromSeverity`, `toSeverity`, `configuredSeverity`, `targetState` or TTL; `requestedSeverity` present exactly when the requested level is one of the five level names (item O10) *(delta check, 2026-12-19: that rule is the agent's, which names levels; a dashboard request carries a number, so on the dashboard `requestedSeverity` is present exactly when its `minSeverity` is an integer 1–24, the one fact the event can record; item O10 amended)*; `cause` `restore` exactly when a restore was asked (item O9); the over-long list one event with `target` `*`; on the dashboard, `reason` optional, absent when empty; the `levelChanges` entry `outcome: rejected`, `code` 3005, with an `auditId`. A request that passes its form and breaks a level, TTL or precedence rule stays `refused` (A.4 variant `refused`) | `TestDialInputEdges` (LV2 audit cases; LV3 entry cases); plants: a `*` audit carrying `configuredSeverity`; `WARNING` audited with a `requestedSeverity`; an empty dashboard `reason` recorded as `""`; a rejected entry reported `refused`; *delta check:* its dashboard cases, a dial with `minSeverity` 5 and an empty `reason` audited with `requestedSeverity` 5, and one with `minSeverity` 25 audited with none; plant: the first audited without `requestedSeverity` |
| V58 | A target name over 128 bytes; a `reason` over 256 bytes (record pass 6; design study D5 cell 4) | decided (owner ruling, 2026-12-19, U45, filled from 0046 section 5's structured truncation: a bounded string is cut on a UTF-8 boundary and the cut is recorded) — `rejected` as V57 says, and recorded with the value cut to its bound on a UTF-8 boundary before redaction, and `truncated` listing `target`, `reason` or both; the `levelChanges` entry's `target` is cut the same way and carries the same `truncated` (A.3) | `TestDialInputEdges`, its two cut cases, with a name whose 128th byte falls inside a four-byte character; plants: the name cut mid-character; the cut recorded with no `truncated` |
| V59 | A producer's `result` reply whose floors match: to a relayed dial or restore, the dial floor expected, with `admissionFloor` quieter under pressure or not; to a send at a log-session open, the configured floor sent, with `minSeverity` louder because the producer kept a dial across a reconnect (record pass 7; missing-case question on `replyKind`) | decided (from section 9's "a dial floor other than the expected one", U20's "a configured floor other than the one sent", U13 and rows V13 and V15; no new ruling) — no `producer_refused` event and no `replyKind`: a match is no refusal. A relayed dial or restore is entered (or ended) as applied and its result carries the reported floors (A.1, A.3); `admissionFloor` is never compared, because pressure may make it quieter (U13); at a log-session open the routine send is audited by no event of its own (section 9), and the kept dial stays (V13, V15). A `floors` event therefore always records a mismatch, and its `refusedCode` is always 3010 | `TestProducerRefusalAudited`, its matched-reply cases (a dial with a pressure floor quieter than the dial floor; a restore) and `TestConfiguredLevelReachesLateSessions`, its reconnect-with-kept-dial case; plants: a matched reply audited `producer_refused` `replyKind: floors`; a reply whose `admissionFloor` differs from the dial floor treated as a mismatch; the kept dial's louder `minSeverity` at an open treated as a mismatch |
| V60 | A producer reply that is neither a JSON-RPC error with 0046 A.5's `data` nor a `result` that matches A.2's `LogsSetLevelResult`, and that no 0046 row W1 rule closes: a response holding both `result` and `error` (JSON-RPC 2.0, section 5, says it must not); an `error` whose `data` carries floor members; a `result` with a floor missing or outside 1–24 (record pass 7; missing-case question on `replyKind`) *(record pass 8: the second example, floor members in an error's `data`, is a frame W1 closes, as the outcome below says; it is row V24's)* | ~~**open** — (a, recommended) treat it as no reply: the collector closes that log session, as at the relay reply deadline (0038 H4, row V34), and audits `relay_failed` (row V24): 3010 to the caller, the dial removed, a configured change sent again at the next open; cost: a broken producer reads as a lost relay in the audit, and `collect`'s per-session request (LP2) checks the reply against A.2 and A.5, one case each, in LV1. (b) Classify it by its `error` member: any reply with `error` is `replyKind: error` with the producer's code and any floors in `data` ignored, and a `result` that fails A.2 is `replyKind: error` with `refusedCode` 3005; the session kept; cost: the audit records a 3005 the producer never sent, and `error` stops meaning "the producer sent an error". (c) A third `replyKind` value, `malformed`, with two more effect variants (no floors, `refusedCode` 3010), the session kept; cost: a wider enum and two variants for a case only a broken producer reaches, and the caller gets 3010 as for a mismatch~~ *Record pass 8:* decided (owner ruling, 2026-12-19, "Add replyKind malformed", U48; the option read: "A third enum value and two more effect variants, for a case only a broken producer reaches. Wider schema."; option (c) above, less its code and session clauses, which the option the owner read did not carry: the session is settled below from earlier rules, and the code is row V63, ~~open~~ *(record pass 9: decided, U49)*) — **Classification**, by the collector, from the reply as LP2 returns it, in this order, so each reply has one verdict: (1) a frame 0046 row W1 closes is no reply: 0046 section 6 parses with `RejectUnknownMembers`, so a member outside the JSON-RPC response, the error object, A.5's `data` (`reason`, `path`, `retryAfterMs`, `retryable`) or A.2's `LogsSetLevelResult` closes the session before dispatch, and the relay fails as row V24 says (`relay_failed`, no `replyKind`); floor members in an error's `data` are this case; (2) a response holding both `result` and `error`, or neither (JSON-RPC 2.0, section 5), is `malformed`, whatever either member holds; (3) an `error` alone is `error` when its `code` is an integer 3001–3014 (A.5's catalog, the `error` variants' range, U47), its `message` a string (JSON-RPC 2.0, section 5.1) and its `data` absent or holding `reason`, and is otherwise `malformed`, a standard JSON-RPC code such as −32603 included; (4) a `result` alone is `malformed` unless it holds A.2's three floors, each a JSON integer 1–24 (V13, U28); (5) a valid result is `floors` when its floor is not the one expected (item O4) and writes no event when it is (V59). **The event** (A.4 variants `producer-refused-malformed`, `surface` `dashboard` or `tool`, and `producer-refused-at-open-malformed`, `surface: config`): `cause: producer_refused`, `replyKind: malformed`, no `fromSeverity`, `toSeverity` or `configuredSeverity`, because the event records only what the reply establishes (rule 2; V29's record pass 6 note) and a reply that fails A.2 establishes no reported floor (a floor outside 1–24 cannot be carried, and one floor alone would break U47's pairing); `priorAuditId` required on `dashboard` and `tool` and optional at an open (item O5), as in the `floors` and `error` pairs; `refusedCode` row V63's, *(record pass 9, U49:)* 3010. **What follows** is any `producer_refused`'s: the dial not entered in the table, or removed (section 9, V29); at a log-session open, U20's outcome (the session kept, step 2 still run, the configured level sent again at the next open); for a fleet-wide dial relayed at an open, U19's (no caller, no retry). **The session is kept**: a reply that passed W1 arrived before the 5 s deadline, and only W1 and that deadline close a log session (LP2, V34, 0038 H4); U20 and LP3 keep it at an open, and V29 closes none after a refusal | ~~none until ruled; LV2 (and LV1's LP2 under option (a))~~ *Record pass 8:* `TestProducerReplyClassification` (LV2): one case per shape above (each W1 shape; both members; neither; an error with code −32603 or 3015, with no `message`, or with `data` lacking `reason`; a result missing a floor; a floor 0, 25 or not an integer; a matched and a mismatched result), each asserting the verdict and, for `malformed`, the variant and that no floor is carried; `TestProducerRefusalAudited`, its malformed cases on `dashboard` and `tool` (the dial not entered, the session kept); `TestConfiguredLevelReachesLateSessions`, its malformed-at-open case (V30); LP2's test (LV1), its raw-reply case: a reply holding both members is returned to the host with both; plants: a reply holding both `result` and `error` labelled `error` (the `error` member read before the both-or-neither check); a floor of 25 classified `floors`; floor members in an error's `data` classified `malformed` instead of closed by W1; a malformed event carrying the reply's `minSeverity` as `toSeverity`; the session closed on a malformed reply; LP2 dropping `error` when `result` is present |
| V61 | A producer, or a reader of the audit, that predates `replyKind` (record pass 7; missing-case question on `replyKind`) | decided (from rows Y3 and U46 and 0046 row S24; no new ruling) — `replyKind` is a member of the audit event only, written by the collector from the reply's JSON-RPC form (an `error` member, or a `result` with a mismatched floor; *record pass 8:* or neither, `malformed`, by row V60's classification); A.2 is unchanged, so no producer sends it or needs to know it, and the producer handling with its three reported floors ships in the same tag as A.4 (Y3), so no fleet producer answers `cssa.logs.setLevel` without them. A.4 is frozen first in CSSA's tag (Y3, U46) and `replyKind` is added before it, so no tagged reader or stored event predates it; after the tag, S24's reader rule (an event shown through its root-required members when its tags are unknown) governs any later addition | `TestProducerRefusalAudited`, its derivation cases (the producer's reply DTO has no `replyKind`; the event's value follows the reply's form); 0046's `TestSchemasMatchAppendixA` (S8) over A.2, unchanged; plants: `replyKind` read from a member of the reply, so a reply without it yields an event the schema refuses; a `replyKind` member added to A.2's `LogsSetLevelResult`, which fails S8 |
| V62 | The dashboard's rendering of each `producer_refused` variant, and of the call that caused it (record pass 7; missing-case question on `replyKind`) | decided (from A.1, row V54 and 0046 section 11; no new ruling) — the dashboard's view of its own call shows the JSON-RPC error A.1 returns: the producer's code after an `error` reply, 3010 after a `floors` reply; it renders no audit variant of its own (no surface lists dials or their events in v1, V54). An audit event shown in any log view is a fleet event under 0046 section 11: text escaped, and absent data never shown as a zero, so an `error` event shows no floor and a `floors` event shows the two it carries; `replyKind` is shown as the value it holds. No per-variant renderer is built by this record. *Record pass 8 (U48; dashboard text for `malformed`, missing-case question):* after a `malformed` reply the call returns the code row V63 gives, ~~(open)~~ *(record pass 9, U49:)* 3010; a `malformed` event in a log view shows no floor and `replyKind` `malformed`, under the same section 11 rules; still no per-variant renderer and no text of its own | `TestProducerRefusalAudited`, its dashboard cases: the control call returns the producer's code after an error reply and 3010 after a mismatched floor, with one event each; plants: 3010 returned after an error reply; the producer's code returned after a mismatched floor; *record pass 8:* its malformed dashboard case, the call's error and one event; plant: a malformed event shown with floors read from the reply |
| V63 | The code a malformed reply (row V60) gives: the event's `refusedCode` in A.4 variants `producer-refused-malformed` and `producer-refused-at-open-malformed`; the JSON-RPC error the caller gets (A.1); the `levelChanges` entry's `outcome` and `code` (A.3). The producer sent no usable code, and no rule names one: section 9, A.1 and A.3 name the producer's code after an error reply and 3010 after a mismatched floor or a failed relay, and 0046 A.5's 3010 lists no malformed reply (record pass 8; created by U48) | ~~**open** — (a, recommended) 3010 `unavailable`, assigned by the collector: the caller gets 3010, the entry is `unavailable` with `code` 3010, and both variants require `refusedCode` narrowed to 3010, as the `floors` and `relay-failed` variants do; 0046 A.5's 3010, and A.1, A.3 and A.5 here, gain "a producer whose reply fit neither A.2 nor A.5" by dated note; cost: the caller cannot tell a broken producer from a mismatched floor or a lost relay without the audit's `replyKind`, and 0046 A.5 is amended. (b) 3005 `invalid_record`, assigned by the collector, with `data.path` naming the reply member that failed: the entry `refused` with `code` 3005, `refusedCode` narrowed to 3005; cost: 3005 tells a caller its own request broke a rule (sections 3–6, A.5), so a producer defect reads as the caller's, and such an entry matches V7's refusals in `levelChanges`. (c) No code in the event: `refusedCode` forbidden in both variants, the caller and the entry getting 3010 as in (a); cost: the one follow-up with an outcome for a caller whose event does not record the code the caller got (`relay-failed`, `floors` and `error` all do), so `refusedCode`'s meaning, "the error the request or the producer got", gains an exception, and 0046 A.5 is amended as in (a)~~ *Record pass 9:* decided (owner ruling, 2026-12-19, "3010 unavailable (Recommended)", U49; the option read: "Same code as a mismatched floor or a lost relay; the audit's replyKind malformed tells them apart. Cost: a dated note on 0046 A.5's meaning of 3010."; the rejected options were (b), 3005 `invalid_record`, and (c), no code in the event) — a malformed reply gives `refusedCode` 3010 in the event (A.4 variants `producer-refused-malformed` and `producer-refused-at-open-malformed` require it, narrowed to 3010, as `producer-refused-floors` does), the JSON-RPC error 3010 to the caller (A.1) and a `levelChanges` entry `outcome: unavailable` with `code` 3010 (A.3). The collector assigns the code: the producer sent none. The audit's `replyKind: malformed` tells a malformed reply from a mismatched floor (`floors`) and from a lost relay (`relay_failed`, no `replyKind`); the caller sees 3010 for all three. 0046 A.5's 3010 and this record's A.5 gain the case by dated note (record pass 9) | ~~none until ruled; LV2, in V60's tests; each option's A.4 document generated and checked on a scratch copy (record pass 8 amendment)~~ *Record pass 9:* `TestProducerRefusalAudited`, its malformed cases on `dashboard` and `tool`: the caller's error is 3010, the event's `refusedCode` 3010 and the `levelChanges` entry `unavailable` with `code` 3010, one event each; `TestConfiguredLevelReachesLateSessions`, its malformed-at-open case (the event's `refusedCode` 3010); V52's malformed vectors (LV1): a malformed event without `refusedCode`, or with another code (3001), refused; plants: a malformed reply returned to the caller as 3005; its `levelChanges` entry `refused` with `code` 3005; the event written with no `refusedCode`; `refusedCode` dropped from `producer-refused-malformed`'s `required` (seen: 2 FAIL lines) |
| V64 | A producer that answers every `cssa.logs.setLevel` with a malformed reply, repeatedly (record pass 8; missing-case question on `malformed`) | decided (from rows V28, V29, U19, U20 and V60, and 0046 row A10; no new ruling) — each relayed dial or restore gives one `producer_refused` event `replyKind: malformed` and one error to its caller, and each log-session open one event for its step-1 send, with no retry: V29 and U19 retry nothing, and U20 sends again only at the next open. The session is kept (V60), so malformed replies cause no reconnect; the events are bounded by the requests callers make, one at a time per target (V28), and by the target's session opens, which 0046 row A10's reconnect limit bounds. No dial is left in the table for the target, so nothing stays raised. No quarantine, health flag or alert is added: none is ruled, and a surface that lists producer faults would be a new decision, as row V54 says of dials | `TestProducerRefusalAudited`, its repeat case: ten dials against a producer whose every reply is malformed give ten events and ten caller errors, no dial in the table and no session closed; `TestConfiguredLevelReachesLateSessions`, its repeated-open case: three opens give three events and three sends, none between opens; plants: a malformed reply retried, so one dial gives two events; the session closed on it, so the producer reconnects |
| V65 | Metric label cardinality for `replyKind` and its new value (record pass 8; missing-case question on `malformed`) | decided (from 0046 row S18 and ~~section 6's "Manifests"~~ 0046 section 11's "Manifests" *(LV0 re-ground, 2026-12-22: the citation was wrong; the content still supports this row)*, and A.4; no new ruling) — none arises: `replyKind` is a member of an event payload, and an event carries no attributes (0046 S18), so it labels no series; no descriptor in 0046 or this record counts `cssa.control.audit` events by a tag, and a manifest's `groupBy` dimensions come from a metric descriptor only. Its values are A.4's closed enum, three, and a value outside it fails the schema at `Emit` and at ingress | V52's vectors: a `replyKind` outside the enum refused (record pass 8's scratch case `garbled`); 0046's S18 test, unchanged; plant: a scratch document whose root enum and variant `producer-refused-malformed` both admit a fourth value accepts that vector, failing the case (seen with jsonschema-go v0.4.3: one FAIL line, the out-of-enum case) |
| LP1 | `cssa.control.setLevel` reaching `fleet/cssa/collect`: from a control session with the host function set; the function returning an error; from a log-role session; with no host function supplied (LR4 item 1; record pass 5, defect 1 and review R5) | decided (owner ruling, 2026-12-16, LR4; the last case owner ruling, 2026-12-18, U21) — the function gets the decoded params and its `SetLevelResult` is returned; a JSON-RPC error with that code; refused by role before the function runs (0046 A.9 step 6); a JSON-RPC error 3010, nothing audited | `TestControlSetLevelDispatch` (LV1, fleet); plants: the function's error returned as a success with an empty result; the role check removed so the function runs; the no-function call answered method-not-found |
| LP2 | The per-session `cssa.logs.setLevel` request: a reply before 5 s; no reply at 5 s (LR4 item 2; rows V24, V34) | decided (owner ruling, 2026-12-16, LR4) — the reply is returned; the relay fails and that log session is closed, once only | `TestLogSessionRelayDeadline` (LV1, fleet, fake clock); plants: the session left open at expiry; the deadline read as 50 s |
| LP3 | The hook at log-session open: a request arriving at the same instant; the hook returning an error (LR4 item 3; rows V30, V32; record pass 5, review R4) | decided (owner rulings, 2026-12-16, LR4, and 2026-12-18, U20) — the hook runs before any other request on that session; `collect` keeps the session open and serves the next requests, whatever the hook returns: the hook is the host's, and MagicTools audits its own failure (row V30) | `TestLogSessionOpenHookRunsFirst` (LV1, fleet); plants: the hook run after the first request; the session closed on the hook's error |
| LP4 | Per managed server, whether its current and its last instance opened a CSSA session: an instance opens one; a new instance that has opened none; that instance ends with no session; an in-process collector restart (LR4 item 4; rows V32, U16; record pass 5, defect 2) | decided (owner rulings, 2026-12-16, LR4, and 2026-12-13, U16; the restart case 2026-12-18, U37) — current and last both report it; current none, last still set; current none, last kept; both kept. If 0046's per-source status already exposes this, the test reads that status and LV1 adds no state | `TestCutoverState` (LV1, fleet); plants: the last-instance bit dropped when the instance ends, so U16 would report `not_cut_over`; the current state reported from the last instance's bit |
| LP5 | The public control-session client: holding the control credential; holding a log-role credential (LR4 item 5) | decided (owner ruling, 2026-12-16, LR4) — it opens a control session and its `SetLevel` call reaches LP1's function; refused | `TestControlClientSetLevel` (LV1, fleet); plant: the client accepting a log-role credential |
| U1 | The remote log-level dial in v1 (`cssa.control.setLevel`) | decided (owner ruling, 2026-12-12, recorded in 0046 as Q3, re-ruled by Q10 option G3) — the full dial is in v1, with TTL, audit and automatic revert (0038 C5) | V1, V3, V14, V17 |
| U2 | Who holds the control credential (0046 crypto review K5) | decided (owner ruling, 2026-12-12, recorded in 0046 as Q13) — the dashboard process only, an operator surface a person drives; no MCP tool reads `control.json` or calls `cssa.control.setLevel` | A15 (0046) |
| U3 | Where the audit event is durable (0046 crypto review K6) | decided (owner ruling, 2026-12-12, recorded in 0046 as Q15) — the fleet log file; the ring copy is ordinary; 0038 H3 unchanged; *record pass 5:* on a secondary instance, the instance log `<name>.<id>.log`, by owner ruling U17 | V17; *record pass 5:* V41 |
| U4 | A dial targeting MagicTools' own source (0046 crypto review K14) | decided (owner ruling, 2026-12-12, recorded in 0046 as Q16) — allowed, applied in process, as 0038 C5 | V4 |
| U5 | Agent control of log levels | decided (owner ruling, 2026-12-12, recorded in 0046 as Q18) — `analyze_system_logs` sets `magictools`', listed or all sub-servers' levels; `DEBUG`, `INFO` only where the configured level is quieter, or restore; TTL 900 s by default, 3600 s at most, renewable, reverting on its own; `TRACE` only from the dashboard dial or the config file; every tool refuses `TRACE`; the risk is accepted | V6–V9 |
| U6 | `update_config`'s `logLevel` and `mcpLogLevel` keys | decided (owner ruling, 2026-12-12, recorded in 0046 as Q20) — the agent dial's rules: raise or restore, the default TTL, no write to the config file; persistent levels only from a person editing the config file | V11 |
| U7 | The dashboard dial's direction | decided (owner ruling, 2026-12-12) — raise, `TRACE` included, or restore; never quieter than the configured level; a person quiets every sub-server by editing `mcpLogLevel` (U14); per-server quieting is not available, and a dial can still raise one server | V1, V2, V3, V16 |
| U8 | How restore reaches a producer | decided (owner ruling, 2026-12-12) — `cssa.logs.setLevel` gains `restore: true`, which ends any dial in force and returns to the configured level; the producer replies with the level now in force | V3, V9, V13 |
| U9 | The second re-check's follow-ups listed here (More Information, "Follow-ups") | decided (owner ruling, 2026-12-12, "Fold gap fills now") — each gap fill is a decided row; a follow-up that would depart, or that has two reasonable answers the record cannot pick between, is an open row | V20, V21, V22 (V21 and V22 restored by U14's re-ruling of 2026-12-13); V23 and V24 were open and are ruled by U10 |
| U10 | A stalled fleet-log sink, and a relay that fails after the audit (rows V23, V24; second re-check follow-up 7 and the follow-up found in the split) | decided (owner ruling, 2026-12-12) — the collector waits for the audit write up to the sink's own write deadline, then refuses with 3001 `busy` and `retryAfterMs`, relaying nothing and leaving the dial table unchanged; a relay failure after the audit writes a second audit `cause: relay_failed`, returns 3010 and drops the dial, the producer holding the level at most until its TTL | V23, V24 |
| U11 | A configured change refused with 3001 (full review G6) | decided (owner ruling, 2026-12-13) — the collector retries it itself after `retryAfterMs` until its audit is written; the audit is never skipped; the change is late, never lost | V31 |
| U12 | An agent dial for "all" and servers with no live log session (full review G7) | decided (owner ruling, 2026-12-13) — the dial also reaches servers spawned during its TTL: at the new log session's open the collector relays it with its remaining TTL, audited; a server not yet cut over is listed as `unavailable`, reason `not_cut_over`, audited; *record pass 5 (confirmation follow-up 4):* refined by U15 (the 60 s round-up) and U16 (a server with no running instance reported by its last known state), and by U19 (a relay at open enters the table) | V6, V11, V12, V32 |
| U13 | The pressure policy and the dial (full review G9) | decided (owner ruling, 2026-12-13) — pressure wins while it lasts: the effective floor is the quieter of the dial floor and the pressure floor; the dial stays recorded; `LogsSetLevelResult` gains `admissionFloor` beside `minSeverity`; recovery returns to the dial or configured floor then in force; 0046 owns the pressure policy; the audit's `toSeverity` is the dial floor | V13, V33 |
| U14 | The sub-server configured level (full review G18) | decided (owner re-ruling, 2026-12-13, "Fleet-wide wording"; supersedes the same-day answer "honour the per-server level", which the owner withdrew after it emerged that managed servers come from `servers.yaml`, whose entries have no log-level member, while `IDEServerEntry` is the config file's `mcpServers` entry that the IDE overlay replaces) — one fleet-wide sub-server level, `mcpLogLevel`, else `logLevel`, else `INFO`, passed at spawn in `MCP_CSSA_LOG_LEVEL` (0046 row L15 owns the variable); the per-entry `logLevel` stays unread, as today; per-server quieting is not available, and a dial can still raise one server | V21, V22 |
| U15 | A fleet-wide dial reaching a server whose log session opens with under 60 s left (delta check E-6) | decided (owner ruling, 2026-12-13) — round up to 60 s: the collector relays the dial with max(remaining TTL, 60) s; the server may stay raised up to 60 s past the dial's end; audited like any relay at a log session's open | V32 |
| U16 | A sleeping or not yet started server under an agent dial for "all", which Q28 makes not cut over (second delta check, fill 5b) | decided (owner ruling, 2026-12-13) — reported by last known state: `deferred`, `targetState: not_running` if its last instance had opened a CSSA session, `unavailable`, `targetState: not_cut_over` otherwise; the collector keeps, per managed server, whether its last instance opened a CSSA session, across sleeps and respawns, until the process ends; either way the server gets the dial if it starts within the TTL and opens a log session, rounded up as U15 says | V12, V32 |
| U17 | An agent dial or a configured change on a secondary instance, which runs no collector and has no fleet log file (review R1; 0046 A23, Q24) | decided (owner ruling, 2026-12-18, "Local dial (Recommended)") — a local dial function: `magictools` applied in process; every managed sub-server `unavailable`, `not_cut_over`; the audit's durable copy the instance log `<name>.<id>.log` (0046 L14); this extends Q15's scope (U3) to secondary instances | V41: `TestSecondaryInstanceLocalDial`, and its tool cases in `TestAnalyzeSystemLogsSetLevelTargets` and `TestUpdateConfigLevelIsAgentDial` |
| U18 | `update_config`'s level keys and the in-memory `LogLevel` and `MCPLogLevel` (review R2; `config.go:932-937`) | decided (owner ruling, 2026-12-18, "Mutate, but expire with the dial"; not the review's recommendation) — the level keys may change the in-memory values; the change is undone when the dial ends; a reload during the dial, a crash and Q20 as row V42 says; the legacy spawn is ~~open,~~ *(delta check: ruled by U38)* row V43 | V42: `TestUpdateConfigMutationExpiresWithDial` |
| U19 | A fleet-wide dial relayed at a log-session open (review R3) | decided (owner ruling, 2026-12-18, "Enter it as an agent dial (Recommended)") — entered in the table as an agent dial with the fleet-wide dial's tool, ending at the reply time plus the relayed TTL, audited `expired` then; a failure or refusal audited `relay_failed` or `producer_refused` with `surface: tool`, no caller, no retry | V32: `TestFleetWideDialReachesLateServers`, its three relay-at-open cases |
| U20 | The producer refusing the configured-level send at a log-session open, or reporting another floor (review R4) | decided (owner ruling, 2026-12-18, "Audit, keep session, re-send next open (Recommended)") — audited `producer_refused`, `surface: config`; the session kept; step 2 still run; the configured level sent again at the next open; LP3's outcome follows | V30: `TestConfiguredLevelReachesLateSessions`, its refusal cases; LP3: `TestLogSessionOpenHookRunsFirst` |
| U21 | `cssa.control.setLevel` reaching `collect` when the host supplied no function (review R5) | decided (owner ruling, 2026-12-18, "JSON-RPC error 3010, no audit (Recommended)") — a JSON-RPC error 3010, nothing audited | LP1: `TestControlSetLevelDispatch`, its no-function case |
| U22 | A.4 against 0046's restricted schema profile, which had no `pattern` (review R6; 0046 S13 and A.7 `Schema`) | decided (owner ruling, 2026-12-18, "Add `pattern` to 0046's profile"; not the review's recommendation) — 0046's profile allows `pattern` on string fields, by 0046's record pass 8 (row S13 amended), which needs the owner's re-approval before 0046's CS1 builds S13; A.4 declares `auditId`, `priorAuditId` and `sessionId` with the pattern `[0-9a-f]{32}`; the conditional presence rules are open, row V52. *Record pass 6 (U41, U44; 0046 record pass 9):* the profile is now 0046's 2020-12 catalog dialect, where a `pattern` keeps its standard unanchored meaning and must carry its own anchors, so the pattern is spelled `^[0-9a-f]{32}$`; pass 8's "as if wrapped in `^(?:` and `)$`" no longer holds; V52 is decided | 0046 S13: `TestRestrictedSchemaProfile`, its `pattern` cases; A.4 in 0046's `TestSchemasMatchAppendixA` (S8), whose plant here is a 31-hex `auditId` accepted |
| U23 | A half-written, non-empty config read, or one that does not parse (review R7; delta follow-up 1) | decided (owner ruling, 2026-12-18, "Act only on a stable re-read (Recommended)") — acted on only when a second read after a 500 ms settle returns the same bytes; a parse error is no change, nothing audited, the levels kept | V26: `TestConfiguredChangeDetection`, its re-read cases |
| U24 | A per-target restore while a fleet-wide dial is in force (review R8; delta follow-up 3) | decided (owner ruling, 2026-12-18, "Exclude the target until the dial ends (Recommended)") — the target is excluded from the fleet-wide dial until it ends; section 7's "an agent can never undo ... what a person set at the dashboard" stands | V32: `TestFleetWideDialReachesLateServers`, its restore cases |
| U25 | An agent `RESTORE` for "all" on a `deferred` target (review R9; delta follow-up 4) | decided (owner ruling, 2026-12-18, "Report deferred; restore at next open (Recommended)") — reported `deferred`, audited; `{restore: true}` delivered at its next open while the old TTL would still run | V32: `TestFleetWideDialReachesLateServers`, its pending-restore cases |
| U26 | A 3004 or 3005 refusal whose audit meets a stalled sink (review R10; delta follow-up 5) | decided (owner ruling, 2026-12-18, "Wait 2 s, return the refusal (Recommended)") — wait 2 s, return the refusal's code, the audit withdrawn or abandoned as row V35 says | V23: `TestDialWaitsForDurableAudit`, its refusal cases |
| U27 | The lock wait against a holder's worst case, and a configured change across its retries (review R11; delta follow-up 6) | decided (owner ruling, 2026-12-18, "9 s wait; release between retries (Recommended)") — the lock wait is 9 s; a configured change releases the lock between U11 retries (rows V28, V34 amended) | V34: `TestDialDeadlines`; V28: `TestDialSerialisedPerTarget`, its retry case |
| U28 | Input edges (review R12; follow-up G27) | decided (owner ruling, 2026-12-18, "One V row with these rules (Recommended)") — duplicates collapsed; bad names 3005 per target; the list capped at managed servers plus one; `RESTORE` with a TTL 3005; level names case-insensitive, anything else 3005; the producer's `minSeverity` outside 1–24 3005 | V44: `TestDialInputEdges`; V13: `TestProducerSetLevel`, its `minSeverity` cases |
| U29 | A managed server named `magictools` added later through the `servers.yaml` watcher (review R13; follow-up G28) | decided (owner ruling, 2026-12-18, "V5's outcome on that path (Recommended)") — not managed; one error log names the entry; the other servers untouched | V5: `TestMagictoolsNameReserved`, its watcher case |
| U30 | The two tools' annotations and `update_config`'s description (review R14, follow-up G21) | decided (owner ruling, 2026-12-18, "readOnly false, idempotent false (Recommended)") — `readOnlyHint: false` and `idempotentHint: false` on both; `update_config`'s description rewritten (section 6) | V45: `TestLevelToolAnnotations` |
| U31 | A.3's "declared from Go types" against the static inventory (review R14, follow-up G22) | decided (owner ruling, 2026-12-18, "Generate the inventory from Go types"; not the review's recommendation) — a generator of the tool inventory from Go types, with its tests, and a check that the committed inventory matches; its scope and mechanism are ~~open,~~ *(delta check: ruled by U40)* row V51 | V46: `TestInventoryMatchesGenerated` and the generator's tests |
| U32 | Dials in force at a graceful shutdown (review R14, follow-up G25) | decided (owner ruling, 2026-12-18, "Audit 'shutdown' (a new kind)"; not the review's recommendation) — a new audit `cause`, `shutdown`, in A.4's wire format, written for each dial in force at a graceful shutdown; its place in 0046's shutdown order is ~~open,~~ *(delta check: ruled by U39)* row V48 | V47: `TestShutdownAudit`; A.4's enum in S8 |
| U33 | When the collector's estimate of a dial's end starts (review R14, follow-up G26) | decided (owner ruling, 2026-12-18, "At the reply (Recommended)") — at the producer's reply; for `magictools`, at the in-process apply | V14: `TestDialLifecycle`, its estimate case |
| U34 | Many targets in one request (review R14, follow-up G29) | decided (owner ruling, 2026-12-18, "In parallel per target (Recommended)") — concurrently, each under its own lock | V49: `TestDialTargetsInParallel` |
| U35 | The earlier agent dial when a dashboard dial that replaced it fails to relay (review R14, follow-up G30) | decided (owner ruling, 2026-12-18, "No dial left; audit relay_failed (Recommended)") — no dial left in the table; audited `relay_failed` | V24: `TestRelayFailureAudited`, its replaced-agent-dial case |
| U36 | LV2 committed without LV3, or LV3 reverted alone (review R15) | decided (owner ruling, 2026-12-18, "LV2 and LV3 in one push (Recommended)") — one push carries both; a rollback reverts both | V50: the outgoing-range read |
| U37 | U16's last known state across an in-process collector restart (review R16) | decided (owner ruling, 2026-12-18, "Add a V20 case (Recommended)") — kept | V20: `TestDialTableSurvivesCollectorRestart`, its last-known-state case; LP4: `TestCutoverState`, its restart case |
| U38 | A legacy child spawned, or restarted by the legacy path, while an agent's level dial (and so U18's mutated `MCPLogLevel`) is in force; the dial's end (row V43; record pass 6, delta check) | decided (owner ruling, 2026-12-19, "The file value; no restart (Recommended)") — the child reads the configured (file) value, resolved from section 2's snapshot at the spawn; nothing restarts when the dial ends | V43: `TestLegacySpawnReadsFileLevel` |
| U39 | Where the graceful-shutdown `shutdown` audits of U32 are written, and how long the shutdown waits for them (row V48; record pass 6, delta check) | decided (owner ruling, 2026-12-19, "One batch, one 2 s wait (Recommended)") — one batch from one dependent flusher registered with 0046's `Engine.OnShutdown`, in step 1 of 0046's section 12 order (row X2), with one wait of at most 2 s; an event not written by then is lost, not retried | V48: `TestShutdownAudit`, its batch cases |
| U40 | The inventory generator of U31: its mechanism and home (row V51; record pass 6, delta check) | decided (owner ruling, 2026-12-19, "fleet/presentation with a stdlib generator (Recommended)") — a new `fleet/presentation` record, not yet written, whose first content is a standard-library `reflect` generator and 0033's vocabulary; LV3's inventory uses it, so LV3 waits for that record; whether that generator should use jsonschema-go's inference instead is that record's open question | V51: `TestInventoryMatchesGenerated`, its import case, and LV3's entry check |
| U41 | The form of A.4's schema, and of every catalog schema (record pass 6; design study D1) | decided (owner ruling, 2026-12-19, "The standard 2020-12 subset (Recommended)") — A.4 is a JSON Schema 2020-12 document in 0046's catalog dialect, a restricted standard subset with faceted discriminated unions (0046 row Q30) | V52: `TestControlAuditSchemaVectors`; 0046 S13 and S23 |
| U42 | An explicit outcome in A.4 (record pass 6; design study D2) | decided (owner ruling, 2026-12-19, "Add an explicit outcome member (Recommended)") — `outcome`, one of `applied`, `deferred`, `refused`, `unavailable`, `rejected`, present exactly for `cause` `dial`, `restore` and `config`; presence is keyed on it, never inferred from other members; `levelChanges` shares the vocabulary | V52, V57, V36 |
| U43 | A.4's "on a refusal, `toSeverity` equals `fromSeverity`" (record pass 6; design study D3) | decided (owner ruling, 2026-12-19, quoted in Context: every option keeping a cross-field rule rejected) — designed out: a refusal sets no floor, so it carries `fromSeverity`, the floor in force, and no `toSeverity`; no rule of A.4 compares two members of one event | V52: `TestControlAuditSchemaVectors`, its variant `refused` (the plant: `toSeverity` made optional); V18 |
| U44 | Which validator checks A.4 (record pass 6; design study D4) | decided (owner ruling, 2026-12-19, "Add jsonschema-go to fleet"; not the study's recommendation) — `github.com/google/jsonschema-go v0.4.3` validates catalog schemas in fleet, admitted by 0046's record pass 9 (0046 rows Q31 and X3); it replaces the study's standard-library validator and its santhosh-tekuri oracle | 0046 Q31: X3's `TestCSSAImportBoundaries`; V52 |
| U45 | Four cells the design study left open (record pass 6; design study D5) | decided (owner ruling, 2026-12-19, "Go through them one by one") — each filled from the record's own rules, so none is left for the owner: a configured change with no live session (V55); `abandoned` with surface `config` (V56); the shape of a rejected request (V57); a name over 128 bytes (V58) | V55, V56, V57, V58 |
| U46 | Changing A.4 after CSSA's tag (record pass 6; design study D6) | decided (owner ruling, 2026-12-19, "Additive only; else a new event name (Recommended)") — 0046 row S24's rule for every catalog schema: only additive changes keep the name `cssa.control.audit`; any other change is a new event name | 0046 S24: `TestCatalogSchemasAdditiveSinceLastTag` |
| U47 | Item O4: on `producer_refused`, `toSeverity` and `configuredSeverity` present together after a reply that reported floors and absent after an error reply, a co-presence no tag carried, against A.4's rule 1 (record pass 7; record pass 6's delta check) | decided (owner ruling, 2026-12-19, "Add a replyKind enum member"; *record pass 8: widened by U48, `malformed`*; the option read: "A new audit member, floors or error, and the variants split on it. Explicit, but adds a field. Same cost.") — A.4 gains the tag member `replyKind`, enum `floors` and `error`, present exactly on `cause: producer_refused`; effect variants `producer-refused` and `producer-refused-at-open` are each split into a `floors` variant (both floors required, `refusedCode` 3010) and an `error` variant (both floors forbidden, the producer's code 3001–3014); the effect facet has five tags, and 0046 section 3's tag cap is raised from four to five to admit it *(record pass 8: the raise is ratified by the owner's ruling of 2026-12-19, "Keep the cap at 5 (Recommended)", recorded in 0046's row S23 and section 3; it is no longer a writer's choice)*; item O4 keeps only the value rules | V52: `TestControlAuditSchemaVectors`, its `producer_refused` vectors; V29: `TestProducerRefusalAudited`, its `replyKind` cases; V30: its two refusal cases |
| U48 | Row V60: a producer reply that fits neither `replyKind` value (record pass 7's missing-case question; record pass 8) | decided (owner ruling, 2026-12-19, "Add replyKind malformed"; the option read: "A third enum value and two more effect variants, for a case only a broken producer reaches. Wider schema."; the rejected options were "Treat as no reply" and "Classify it as an error") — `replyKind` gains `malformed`, and the effect facet gains `producer-refused-malformed` (`dashboard`, `tool`) and `producer-refused-at-open-malformed` (`config`); the classification, the members and the session are row V60's, from earlier rules; the code is row V63's, ~~open~~ *(record pass 9: decided, U49)*. The effect facet keeps five tags, within 0046's cap | V60: `TestProducerReplyClassification`; V52: its malformed vectors; V29 and V30: their malformed cases |
| U49 | Row V63: the code a malformed producer reply gives (record pass 9) | decided (owner ruling, 2026-12-19, "3010 unavailable (Recommended)"; the option read: "Same code as a mismatched floor or a lost relay; the audit's replyKind malformed tells them apart. Cost: a dated note on 0046 A.5's meaning of 3010."; the rejected options were 3005 `invalid_record` and no code in the event) — a malformed reply (row V60) gives `refusedCode` 3010 in the event, the caller's error 3010 and a `levelChanges` entry `unavailable` with `code` 3010; A.4's two malformed variants require `refusedCode`, narrowed to 3010; 0046 A.5's 3010 and this record's A.5 carry a dated note | V63: `TestProducerRefusalAudited`, its malformed cases; V52: its malformed vectors; V29 and V30: their malformed cases |
| U50 | A.4's payload constructors, and how many there are: the PLAN's LV1 step 3 asks for `ControlAudit` with pointer members and `omitzero` and one constructor per live variant combination; 0046's CS1 built the type with `omitempty` members and no constructors (the PLAN's "Phase LV1, pass 1", deviation 1); the counts cited for the combinations disagree, 54 (record pass 8's scratch tools) and 45 (`TestControlAuditSchemaVectors`' log) (record pass 12) | decided (owner ruling, 2026-12-27, verbatim: "Write both now"; deviation 1's option (b), "build them now, 45 constructors over CS1's type"; options (a), in LV2, and (c), pointers, rejected) — one constructor per live A.4 variant combination, built in LV1's follow-on in `fleet/cssa/wire` over CS1's `ControlAudit`, ~~its fields unchanged~~ *(amendment 2026-12-27 below: its optional members pointers)*: a tag the combination pins to one value is set by the constructor; every other member the combination admits is a parameter, in the type's field order, required or optional ~~(an optional one's zero value is absent)~~ *(amendment 2026-12-27: a required one a value, an optional one the member's pointer, nil absent)*; a member the combination forbids has no parameter. The constructors and a table of calls are generated, by a standard-library generator in a test file, from the committed A.4 document and 0046's `schema.Vectors` (the repository's pattern, `fleet/hfsc/httpsrc/special_gen_test.go`, row G48 of 0044), and a test fails on any difference. ~~Step 3's pointer form is not built.~~ *(Amendment 2026-12-27: built; see the end of this cell.)* **The count: 41.** The committed document has 41 live variant combinations: `schema.Vectors` builds one minimal valid instance (`…/valid`) per combination it admits, 41; an independent read of the document (every effect × actor × terms triple, 480, every tag value, each member's presence and range) finds the same 41 satisfiable, and requiring only every pair of variants to be satisfiable also gives 41, so 0046 row S23's pairwise live rule admits no dead combination here. 45 counts vectors, not combinations: `TestControlAuditSchemaVectors` counts every vector built valid, the 41 minimal instances and 4 `tag-outside` vectors whose `cause`, swapped outside the label's combination, lands the instance in a sibling live combination, which the model then judges valid (`rejected` + `dashboard-rejected` + `dial-rejected` with `cause: restore` is a valid instance of `rejected` + `dashboard-rejected` + `no-terms`, and the same for the other three `rejected` pairs). 54 was record pass 8's count, by its own scratch tools, over that pass's drafts of the document (3,816 vectors); neither the tools nor the drafts were kept, it is not reproducible, and no count of the committed document gives it (per combination 41, per combination and `cause` value 43, per full tag assignment 79). So the ruling's 45 constructors are 41, one per live combination; the 4 extra valid vectors each meet a combination that has its constructor. *Amendment 2026-12-27 (record pass 13; owner ruling, verbatim: "Pointer members + omitzero", the PLAN's "Phase LV1, pass 2" option (b); its options (a), CS1's seven integer tags changed to `omitzero` alone, and (c), U50 held, not chosen):* the constructors could not be built over CS1's type as it stood, since its seven `omitempty` integer members (`requestedSeverity`, `fromSeverity`, `toSeverity`, `configuredSeverity`, `ttlSeconds`, `refusedCode`, `peerPid`) are written as 0 when unset under encoding/json/v2, and A.4's minimums refuse 0. `ControlAudit`'s optional members (the fifteen A.4's root does not require) become pointers tagged `omitzero` (`truncated` a slice tagged `omitzero`), so an absent member is never encoded; its required members stay plain values (0046 row S8's amendment of the same day). A constructor takes a value for each member its combination requires and sets the pointer to it; an optional member's parameter is the member's own pointer (or slice), nil absent. Step 3's pointer form is built | `TestAuditConstructorsGenerated` (`fleet/cssa/wire`: the committed constructors and table equal the generator's output, naming the first differing line); `TestAuditConstructors` (`fleet/cssa/wire`: every generated call, with optional members set and zero, builds an event jsonschema-go accepts that meets exactly its named combination with the tag values passed; with optional members zero, no member set can be removed keeping that combination valid; with them set, no absent member can be added, at any value the document names, keeping it valid; the constructors' combinations equal `schema.Vectors`' live ones; every valid vector, 45, meets a combination with a constructor); each failure a FAIL line and the run going on. Plants: a constructor emitting a wrong variant; a constructor dropping an optional member; an optional member set when not given; a live combination left without a constructor. *Amendment 2026-12-27:* "with optional members zero" reads "nil"; 0046's `TestControlAuditOptionalMembers` (`fleet/cssa/wire`) pins the pointer form; plants: the generated file edited by hand (`TestAuditConstructorsGenerated`); an absent optional member encoded as 0 (`ttlSeconds` a plain `int` tagged `omitempty` again), caught by `TestControlAuditOptionalMembers` and by `TestAuditConstructors`; an optional pointer member tagged `omitempty` in place of `omitzero` |
| Y1 | Every 0046 section and row this record builds on, after 0046's record pass 2 of 2026-12-15 (record pass 2) | decided — each still exists with the content cited, and only one changed: 0046 section 3 and row L11 (severity); section 5 and rows L2, L7, L9, L14, L19, L20, with A.11 (redaction, the fleet log file, `get_internal_logs`' `source`); section 6, its method rows for `cssa.logs.setLevel` and `cssa.control.setLevel`, "Log channel" with rows W6, W10, W14, A14, A17, and "Signaling" with rows L15, Q23, Q28 (transport, log session, cut over, `MCP_CSSA_LOG_LEVEL`); section 7 and rows A6, A15, A20–A23, Q24, with A.9 steps 5 and 6 (the control role and credential, the primary); section 8 and rows P2, Q26, with A.8's `cssa.policy.changed` (pressure, `admissionFloor`); section 9, row D5 and the Sizes rows pointing to V34 here (in-process restart); A.4's level DTO rows, A.5's 3001, 3004, 3005 and 3010, A.8's `cssa.control.audit` pointer, and rows S8, S13, S17, S18 (golden test, restricted profile, events); section 14 step 3 (landing). The change: step 3's prerequisites, now after step 2 with S4 and 0044's F5 (0046 rows Y5, J1), which this record's "Landing" follows; 0046's new rows Y1–Y9, I1–I4 and J1–J2 change no row cited here. *Record pass 3, 2026-12-15:* checked again after 0046's pass 3. Changed: L20 and Q28 (and O3, O5, not cited here) are amended by 0046's new row Y10, so the last cutover, which deletes `ORCHESTRATOR_LOG_LEVEL`, `MCP_LOG_FILE` and the legacy file's tail, waits for the sub-server adoptions and falls outside 0046's PLAN; and section 14's step 3 (CS5) now follows step 2 (CS4), which lands with or after 0044's P6, after the one S4 change (0046 K1). Each dependency here still holds: every rule this record states "until the last cutover" (the legacy `ORCHESTRATOR_LOG_LEVEL` in section 1, the legacy restart of section 2 and row V27, which "is deleted with the last cutover") stays true and simply stays in force through 0046's PLAN; this record's landing follows step 3 wherever it falls ("Landing"). 0046's J1, Y10 and K1–K4 change no section, row or appendix entry this row lists otherwise. *Record pass 5, 2026-12-18:* this record now also builds on 0046 rows L14 (the instance log, V41), X2 (the shutdown order, V48), S19 (redaction of schema strings) and A.7's `Schema` row, and on 0046's record pass 8, which amends S13 and adds S22 for U22; the read below lists them | Phase LV0 of this record's PLAN: a Python read of 0046's headings and state table that every section, appendix entry and row ID listed here exists, failing with the missing name; `python3 scripts/check_records.py --check-all` (every relative link resolves); plant: a scratch copy of 0046 with row A15 renamed makes the read fail naming A15 |
| Y2 | 0050-REPORT's removal against this record's two tools and grounding (record pass 2) | decided — no dependence: the removal keeps `analyze_system_logs` and `update_config` (it deletes four other tools, ~~`inventory.go:401,450,483,513`~~ `inventory.go:401,450,483,512`, *record pass 3:* `generate_audit_report`'s name is at `:512`, its title at `:513`), edits `inventory.go` only after line 400, below this record's entries at `:135-170,251-289`, and moves lines in `main.go` and `handlers.go` above the ranges cited; phase LV0 re-grounds them at its HEAD | `TestAnalyzeSystemLogsSetLevelTargets` (V6) and `TestUpdateConfigLevelIsAgentDial` (V11) on a tree with the removal and on one without; plant: a scratch inventory without `analyze_system_logs` fails V6's test |
| Y3 | Where this record's code lands and ships, after the move (record pass 2) | decided — its fleet side, the A.1, A.2 and A.4 DTOs in `fleet/cssa/wire` and the producer's `cssa.logs.setLevel` handling with its monotonic TTL and its floors, lands in 0046's phase CS3 and ships in 0046's tag (0046 row Y6), held to 0046's golden test (S8) *(2026-12-16 amendment, owner ruling on the PLAN's LR4, "In LV1, inside CS3 (Recommended)": the fleet side also carries the collector-side plumbing in `fleet/cssa/collect`, namely the `cssa.control.setLevel` dispatch to a host-supplied function, the per-session `cssa.logs.setLevel` request with the 5 s deadline that closes the session at expiry, the hook at log-session open before any other request, per-server cut-over state where 0046's source status lacks it, and a public control-session client; it lands in CS3 and ships in the same tag; the row stays decided and the record stays accepted)* *(record pass 5, 2026-12-18: the plumbing's outcomes are rows LP1–LP5; A.4's `cause` enum carries `shutdown` (V47) and its 32-hex members a `pattern` (U22); both are in the tag; 0046's CHANGELOG entry names the plumbing's public `collect` API, 0046 row Y6 as amended by its record pass 8)*; its MagicTools side, the dial function and table, the per-target lock, the audit, the relay, configured-change detection, the two tools, the reserved name and the dashboard dial, lands in 0046's phase CS5 (section 14 step 3), after S4 *(amendment 2026-12-30, the owner's ruling on 0063 row O17, verbatim: "Move the UI to the redesign (Recommended)": the dashboard dial's view lands in 0063's dashboard redesign, 0063-PLAN-redesign-the-dashboards-on-cssa-channels.md, after CS5; the collector's handling of `cssa.control.setLevel` from a control session, and every other part named here, land in CS5 as before; the row stays decided)*; this record cuts no tag and adds no root requirement (0046 row Y5) | 0046's `TestSchemasMatchAppendixA` (S8) over these DTOs and `TestProducerSetLevel` (V13), both in `fleet/` at 0046's tag; `fleet_consumer_smoke.py` case `consumer-tagged` at that tag; plant: an A.2 member renamed in a scratch copy fails S8 |
| K3 | Tests in phase LV2 that could reach the live service: a test that binds the primary endpoint or resolves the default cache or store root, as the collector's dial function, audit and relay tests do through 0046's collector (missing-case review item M5; record pass 3) | decided (standing rules: this repository's CLAUDE.md, "A built binary beside the live service", and [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md); as 0044 and 0046 row K3) — every LV2 test that reaches `ipc.ListenPrimary` (`internal/ipc/ipc_unix.go:13-31`), `ipc.AuthFilePath` (`internal/ipc/ipc.go:29` reads `XDG_RUNTIME_DIR`; added in record pass 3), `config.DefaultCacheDir` or `hfsc.DefaultRoot` (or 0046's CSSA root, its sibling) (*record pass 4, 2026-12-15:* or `config.DefaultConfigDir`, `config.DefaultDataPath`, `config.DiscoverIDEConfig`, or a helper on 0044 K3's list) sets ~~`TMPDIR`, `HOME`, `XDG_CACHE_HOME` and `XDG_RUNTIME_DIR`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`,~~ *record pass 4:* ~~`TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `TMP` and `TEMP`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`, eight in all~~ *record pass 4, standing rule (follow-up P4-1 closed):* ~~`TMPDIR`, `HOME`, `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `TMP` and `TEMP`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`, nine in all,~~ *record pass 4, 2026-12-15, standing rule:* `TMPDIR`, `HOME`, `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_CONFIG_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `APPDATA`, `TMP` and `TEMP`; 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`; and `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_DB_PATH` and `MCP_MAGIC_TOOLS_CONFIG` (a file path under a `t.TempDir()` directory), fourteen in all, on every OS, to `t.TempDir()` values with `t.Setenv` before the call. LV3 runs inside 0046's CS5, so its tests fall under CS5's rule. Windows primary-bind tests wait for 0049's build (its PLAN is in progress) and skip, naming it, until then. No test runs a built binary; the fleet log file and the config file a test writes are its own, under `t.TempDir()`. *Record pass 4, 2026-12-15 (standing rules: this repository's `CLAUDE.md`, "A built binary beside the live service", and [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md); 0044 row G3):* on Windows `os.UserCacheDir` reads `LOCALAPPDATA`, and `os.TempDir` (`GetTempPath`) reads `TMP` and then `TEMP`, so with ~~the first five alone~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` alone `config.DefaultCacheDir` (`internal/config/config.go:193-202`) still resolved to the live `%LocalAppData%\mcp-server-magictools` and the gate still passed; ~~the three are added~~ *record pass 4, 2026-12-15:* the four (`LOCALAPPDATA`, `TMP`, `TEMP` and `USERPROFILE`) are added, set on every OS. *Record pass 4, 2026-12-15, second set (same standing rules; 0044 rows K3 and G3):* `config.DefaultConfigDir` (`internal/config/config.go:175-188`) and `config.DefaultDataPath` (BadgerDB, `:214-216`) resolve through `os.UserConfigDir`, which reads `APPDATA` on Windows and `XDG_CONFIG_HOME` on Linux, and the three `MCP_MAGIC_TOOLS_*` path overrides are inherited too, so `APPDATA`, `XDG_CONFIG_HOME` and the three overrides are added; 0044 K3 lists the gate's seven functions and nine helpers. This record's status stays `accepted`; this row is the pass's only change (*record pass 4, 2026-12-15:* with the phase outline's LV2 annotation) | 0044's `TestTestsIsolateFromLiveService`, extended in LV2 to this record's tests (*record pass 4:* checking all ~~eight~~ ~~nine~~ fourteen variables, *record pass 4, 2026-12-15*); plant: a scratch LV2 test calling `ListenPrimary` without the pipe override fails the gate, naming the test; *record pass 4:* a scratch LV2 test that sets ~~the first five~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` but not `LOCALAPPDATA` fails the gate, naming the test and the variable; *record pass 4, standing rule:* a scratch LV2 test that sets every variable except `USERPROFILE` fails the gate, naming the test and the variable; *record pass 4, 2026-12-15:* a scratch LV2 test that sets every variable except `APPDATA` fails the gate, naming the test and the variable |
| K4 | Hosts for this record's native and race runs (missing-case review item M6; record pass 3) | decided (standing rules: 0048's PLAN row H1, and local first, CI last; as 0044 and 0046 row K4) — each LV phase that adds `_windows.go` code passes natively on the Windows laptop (`run-on-host --need windows`) before its push; Linux runs go to the Linux host (`--need linux`, with `--race` for a race run), never WSL and never `--distro`; native runs happen per phase, so nothing of this record waits for 0046's CS6 or 0044's P8 | The PLAN's execution record: for each LV phase that adds a `_windows.go` file, a `--need windows` run of its packages, exit 0, before the push; 0048 PLAN H1's read that every `run-on-host` line names `--need` and none `--distro`; plants: a scratch execution-record line with `--distro` fails the read; a scratch LV phase that adds a `_windows.go` file with no `--need windows` run fails it |
| SL1 | A producer whose MCP session with MagicTools negotiated 2025-11-25, as every session does today (MagicTools' client on go-sdk v1.6.1 connects with nil options, `internal/client/lifecycle.go:330`; owner ruling 2026-12-20, 0044 row G14), during any dial, restore or configured change (record pass 10) | decided (from section 9, A.2, 0046 section 6 and rows Q10 and L13; no new ruling) — no effect: the dial reaches a producer only as `cssa.logs.setLevel` on its CSSA log session, never as MCP `logging/setLevel`; MagicTools sends no MCP `logging/setLevel` today (grounding added in record pass 10) and this record adds none, so the producer's go-sdk session level stays unset (go-sdk v1.6.1 then sends no `notifications/message`, `server.go:1310-1322`), and it is never the dial floor, the admission floor or the configured floor | `TestNoMCPLogLevelControl` (LV2): a Go AST read of every non-test `.go` file in the root module and in `fleet/` (`testdata/` trees excluded, as the Go tool ignores them) fails, naming file and line, on a call of a method named `SetLoggingLevel`, a use of the identifier `SetLoggingLevelParams` or `IoModelcontextprotocolLogLevel`, or a string literal `"logging/setLevel"` or `"io.modelcontextprotocol/logLevel"`; every failure printed as `FAIL <file>:<line> <name>` and the scan going on; plants (scratch copy): `internal/loglevel`'s relay also calling `session.SetLoggingLevel` fails naming it; a request `_meta` map holding the key `"io.modelcontextprotocol/logLevel"` fails naming it; a server middleware matching `req.Method == "logging/setLevel"` fails naming it |
| SL2 | A producer whose MCP session negotiated 2026-07-28 (a sub-server on go-sdk v1.8.0, which go-mcp-lib v0.1.0 brings, reached by a client that sends `server/discover`: MagicTools after a go-sdk raise, or after S4 if its runtime then defaults to 2026-07-28), and what "a target's floor" means there (record pass 10) | decided (from section 1's "Dial floor" and "Admission floor", section 9, A.2, 0046 sections 6 and 8 and rows Q10 and L13; no new ruling) — as SL1: a target's floor is the producer's CSSA admission floor, set only by `cssa.logs.setLevel` on its log session, and its meaning does not depend on the MCP revision; MCP's per-request `io.modelcontextprotocol/logLevel` decides only whether a server may send `notifications/message` on that request's response stream (SEP-2575), which no fleet server sends to MagicTools (0046 L13; go-mcp-lib 0016 FA43); the dial neither sends the key nor reads it | `TestNoMCPLogLevelControl` (SL1's), with SL1's plants |
| SL3 | A mixed fleet: some producers' MCP sessions at 2025-11-25 and some at 2026-07-28, under a dial for "all", a per-target dial, a restore or a configured change (record pass 10) | decided (from SL1, SL2, rows V4, V32 and V52; no new ruling) — each target's outcome depends only on its CSSA state (cut over, a live log session; V4, V32) and its reply to `cssa.logs.setLevel` (V29, V59, V60); the MCP revision appears in no outcome, no `levelChanges` member and no audit member, and A.4's `additionalProperties: false` refuses an event that would carry one | `TestNoMCPLogLevelControl` (SL1's); V52's `TestControlAuditSchemaVectors`, its undeclared-member vectors (LV1); plant: a scratch A.4 document with `additionalProperties` set to `true` accepts an event carrying `protocolVersion`, so the undeclared-member vectors fail the run |
| SL4 | A producer that refuses an MCP `logging/setLevel` because the request carries 2026-07-28 metadata: go-sdk v1.8.0 answers −32601, "is not supported in the new protocol" (`server.go:1969-1976`) (record pass 10) | decided (from SL1, A.2, rows V60 and V63 and 0046 section 6; no new ruling) — unreachable for the dial: the collector sends no MCP `logging/setLevel` (SL1), and `cssa.logs.setLevel` carries A.2's members only, no MCP `_meta` (0046 section 6 parses with `RejectUnknownMembers`); a refusal of `cssa.logs.setLevel` is rows V29, V60 and V63, unchanged, so a −32601 answer on the log session is an error outside A.5, `replyKind: malformed`, 3010 (V60 rule 3, V63) | `TestNoMCPLogLevelControl` (SL1's); `TestProducerReplyClassification` (V60, LV2), its standard-code case extended with −32601; plant: a −32601 reply classified `error` |
| SL5 | Whether MagicTools ever sends `io.modelcontextprotocol/logLevel`, or `logging/setLevel`, to a sub-server: while its root stays on go-sdk v1.6.1 (owner ruling 2026-12-20, 0044 row G14, "Keep root v1.6.1, exempt go-sdk (Recommended)"), and after S4 (record pass 10) | decided (from 0046 rows Q10 and L13, 0046 section 14's "After S4", go-mcp-lib 0016 FA14 and FA44, row Y3 and 0046 row K1's landing order; no new ruling) — never: the key only opts one request in to `notifications/message` on its own response stream (SEP-2575), sub-server logs reach MagicTools only on the CSSA log channel (Q10), and this record's MagicTools side lands after S4 (Y3), when MagicTools' client has no `notifications/message` handler (0046 section 14; FA14, FA44), so a level sent over MCP would set nothing MagicTools reads. Root's go-sdk version changes nothing here: no MCP revision governs CSSA | `TestNoMCPLogLevelControl` (SL1's), with SL1's plants |
| SL6 | An MCP client of MagicTools itself (the IDE) that sends `logging/setLevel` (2025-11-25) or a request carrying `io.modelcontextprotocol/logLevel` (2026-07-28), a call of `analyze_system_logs` or `update_config` included (record pass 10) | decided (from section 1's "Surface", rows U2, U5 and U6, and 0046 row L13; no new ruling) — not a dial and not a surface: it sets no target's floor, MagicTools' `LevelVar` included, and writes no audit; the surfaces stay `dashboard`, `tool` and `config`. MagicTools' MCP log bridge (`internal/logging/logging.go:399-424`), its only sender of `notifications/message`, is retired by 0046's CS5 step 2 (L13), before LV2 (CS5 step 3), so on LV2's tree such a request yields no log notification. Checking the key's value (the 2026-07-28 logging page: an unrecognised level SHOULD be −32602) is the MCP runtime's, not this record's | `TestNoMCPLogLevelControl` (SL1's; its third plant is this row's); 0046's `TestMagicToolsLegacyLogSinksRetired` (L13), green on LV2's tree |
| SL7 | `replyKind`, the audit causes, A.2 and A.4 under MCP 2026-07-28 (record pass 10) | decided (from SL1 to SL5, row U46 and 0046 row S24; no new ruling) — unchanged: no `replyKind` value, `cause`, `outcome`, `targetState` or member is added or removed, so U46's additive-only rule is not met; A.2 keeps its three forms and `cssa.logs.setLevel` its name, a CSSA method that shares only a word with MCP's removed `logging/setLevel` | 0046's `TestSchemasMatchAppendixA` (S8) over A.2 and A.4 and V52's `TestControlAuditSchemaVectors`, unchanged; plant: none new (S8's, an A.2 member renamed in a scratch copy, still fails) |

## Consequences

* Good, because an agent troubleshooting MagicTools can raise MagicTools'
  level, one sub-server's, or every sub-server's to `DEBUG` through
  `analyze_system_logs` or `update_config`'s level keys, and the change
  reverts on its own (Q18, Q20). A dial for "all" also reaches servers that
  spawn during its TTL, and the result names every server it could not
  reach (U12).
* Good, because no tool can reach `TRACE`, quiet a level, persist a level,
  or override a person's dashboard dial.
* Good, because a person can quiet or raise every sub-server persistently
  through `mcpLogLevel` (U14), and no configured change restarts a cut-over
  server.
* Bad, because per-server quieting is not available (U14): the configured
  sub-server level is fleet-wide, and a dial can raise one server only.
* Good, because every change, refusal and expiry is audited, with the fleet
  log file as the durable copy (Q15), and a configured change is late, never
  lost, when that copy stalls (U11).
* Good, because restore is an explicit wire member, so a sub-server's dial
  can end before its TTL.
* Bad, because an agent, or a prompt-injected model, can read up to an hour
  per dial of twice-redacted `DEBUG` output, renewable without limit, an
  accepted risk (Q18).
* Bad, because `update_config`'s level keys change meaning: a caller that
  expected a persistent write now gets a dial that ends.
* Bad, because one target's requests are serialised, so a tool call for
  many targets can wait up to ~~7 s per target~~ *(record pass 5, U27 and
  U34: the 9 s lock wait plus that target's own work, for its slowest
  target, the targets running in parallel)* under a stalled sink or a slow
  producer.
* Bad, because (*record pass 5, U18*) `update_config`'s level keys mutate
  in-memory configuration for the dial's life, so every reader of those
  fields must take the file snapshot where it needs the configured value
  (row V42), and whether a legacy child sees the mutation is ~~open~~
  *(delta check: ruled by U38, it does not: the spawn reads the file value)*
  (V43).
* Bad, because (*record pass 5, U22 and U31*) 0046's schema profile gains
  `pattern`, and MagicTools' inventory gains a generator, each new code
  outside this record's own packages.
* Good, because (*record pass 6, U41 to U46*) the audit event's whole shape
  is one standard JSON Schema 2020-12 document: any 2020-12 validator gives
  the same verdict, the collector re-checks it at ingress, a faulty
  producer's event is refused rather than stored, and a new `cause` cannot
  ship without its variants (0046 S23's coverage rule).
* Good, because (*record pass 6*) no rule of A.4 compares two members of one
  event, and the structural tests are generated from the schema, so a missed
  rule cannot be a missed case.
* Bad, because (*record pass 6*) the event gains two members, `outcome` and
  `truncated`, loses `expiresAt`, and its schema is three decision tables
  that a change must keep disjoint and covering; `levelChanges` gains the
  outcome `rejected`; the fleet module gains a runtime dependency on
  jsonschema-go (0046's record pass 9).
* Neutral, because pressure outranks a dial while it lasts (U13), so a
  dialed `DEBUG` can be cut by 0046's pressure policy; both floors are
  reported.
* Neutral, because the dial table lives in the collector, and the dial state
  lives in each producer; the two agree through the relay and the TTL rule.

### Confirmation

* Every decided V row is a test, first seen to fail on a planted defect.
* `TestControlAuditDurable` plants a fleet-log sink that fails and checks
  that no relay happens before the audit is written.
* The fresh full review of this record and its first delta check are
  folded; `accepted` is the owner's decision. Rows V23 and V24 are ruled by
  the owner (U10), V31 by U11, V32 by U12, U15 and U16, V12 by U12 and U16,
  V33 by U13, V21 and V22 by U14, and the gap-fill follow-ups are rows by
  ruling U9.
* The second delta check failed on four narrow defects. On 2026-12-13 the
  owner authorised one confirmation limited to this fold, beyond the
  two-pass budget.
* *Record pass 2 (2026-12-15):* rows Y1–Y3 are decided; no row is open. 0046
  carries one open row, J1, which concerns 0025's PLAN and no row here.
* *Record pass 3 (2026-12-15):* rows K3 and K4 are decided; no row is open
  here, and ~~0046 carries one open row~~ 0046's J1 is ruled, so neither
  0044 nor 0046 carries an open row.
* *Record pass 5 (2026-12-18):* rows U17–U37, V41, V42, V44–V47, V49, V50
  and LP1–LP5 are decided; V43, V48, V51 and V52 are open; V53 and V54 are
  out of scope. The record is `proposed` until the owner rules the four open
  rows and approves the pass, and 0046's record pass 8 (S13, S22) needs the
  owner's re-approval.
* *Record pass 6 (2026-12-19):* V52 is decided; U41 to U46 and V55 to V58
  are decided. Three rows stay open in this text, V43, V48 and V51, which
  the owner ruled on 2026-12-19 and a later pass records. The record stays
  `proposed` until those are recorded and the owner approves passes 5 and
  6; 0046's record passes 8 and 9 need the owner's re-approval before 0046's
  CS1. *Delta check (2026-12-19):* V43, V48 and V51 are recorded as decided
  (U38 to U40); no row is open. LV3 also waits for the `fleet/presentation`
  record (U40).
* *Record pass 10 (2026-12-20):* rows SL1 to SL7 are decided from earlier
  rows and rulings; no row is open. One new test, `TestNoMCPLogLevelControl`
  (LV2), pins that MagicTools never drives an MCP log level; SL4 adds one
  case to V60's test.

## Pros and Cons of the Options

### A — One collector dial function with two surfaces

* Good, because the agent can troubleshoot, and a person keeps `TRACE`,
  quieting, and persistence.
* Good, because one rule set, one audit and one TTL path serve both
  surfaces.
* Bad, because it adds an in-process dial path beside the control role, and
  an accepted risk of agent-readable `DEBUG`.

### B — The dashboard dial only

* Good, because no model-callable tool changes a level.
* Bad, because an agent working on a fault cannot raise a level, which the
  owner requires (Q18).

### C — Persistent levels through `update_config`

* Good, because it is what exists today.
* Bad, because a model can persist `DEBUG` with no TTL, reach `TRACE`, or
  quiet a server to `ERROR` (Q20).

### D — No dial in v1

* Good, because it is the least work.
* Bad, because it loses the fleet operations tool that 0038 C5 describes,
  and the owner re-ruled it into v1 (Q10 G3).

## Appendix A — Normative contracts

These DTOs are held to 0046's golden test (0046 row S8) like 0046's own
Appendix A. Members are lowerCamelCase. Severity numbers follow 0046
section 3.

### A.1 `cssa.control.setLevel` (control session to collector)

| Type | Members |
| :--- | :--- |
| `SetLevelParams` | `source` req: one managed-server name, or `magictools`, ≤ 128 bytes; `reason` req, ≤ 256 bytes; and exactly one of: `minSeverity` 1–24 with `ttlSeconds` 60–3600 (a dial), or `restore: true` (a restore). Any other combination is 3005. *Record pass 5 (V44):* an empty `reason`, a `minSeverity` outside 1–24 and a `ttlSeconds` that is not a JSON integer are 3005 |
| `SetLevelResult` | `auditId` (32 hex); `minSeverity` 1–24, the dial floor, as the producer reported it, or as applied in process for `magictools`; `admissionFloor` 1–24, the floor in force under 0046's pressure policy (U13); `expiresAt?`, the collector's estimate of the dial's end, for display only, absent after a restore |

A refusal is a JSON-RPC error with 3004, 3005 or 3010, and the refusal is
audited; checks run in section 7's order. Three further errors are not
refusals of the request: 3001 `busy` with `retryAfterMs` when the fleet-log
sink did not write the audit by its deadline or the target's lock wait ended
(nothing relayed, dial table unchanged; sections 7 and 10); 3010 when the
relay failed after the audit (a second audit, `cause: relay_failed`); and the
producer's code, or 3010, when the producer refused or reported another floor
(a second audit, `cause: producer_refused`; section 9). The request carries
no surface: the collector assigns `dashboard`. *Record pass 8 (U48, rows
V60 and V63):* after a malformed reply the error is ~~the code row V63
gives, open~~ *(record pass 9, U49:)* 3010.

### A.2 `cssa.logs.setLevel` (collector to producer, log session only)

| Type | Members |
| :--- | :--- |
| `LogsSetLevelParams` | Exactly one form: `{minSeverity 1–24, ttlSeconds 60–3600}`, a dial; `{minSeverity 1–24}`, a new configured floor; or `{restore: true}`, the end of any dial in force. Any other combination, or a `ttlSeconds` outside 60–3600, is 3005 and the floor is kept |
| `LogsSetLevelResult` | `{minSeverity, admissionFloor, configuredSeverity}`, each 1–24: the dial floor (the louder of the dial in force and the configured floor), the floor in force (the quieter of the dial floor and the pressure floor, U13), and the configured floor |

The producer runs a dial's TTL on its monotonic clock from receipt
(section 8). `admissionFloor` is a severity number; 0046's
`cssa.policy.changed` names the same floor as a level enum.

### A.3 Gateway tool members

Members of MagicTools' own MCP tools, declared from Go types as
[0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md)
requires. Level names are upper case in both tools, as MagicTools'
configuration and `update_config` already spell them. *(Record pass 2: 0048
names the home of 0033's proposed `presentation` package as this repository's
`fleet/presentation`; it is not built, MagicTools' tool schemas are still its
static embedded inventory (`internal/handler/inventory.go`, follow-up G22),
and these members depend on neither.)* *(Record pass 5, owner ruling U31:
the inventory is generated from Go types and checked against the committed
copy, row V46; the generator's scope and mechanism are open, row V51. Level
names are read case-insensitively (row V44); the upper-case spelling is the
declared one. Both tools declare `readOnlyHint: false` and
`idempotentHint: false`, row V45.)* *(Record pass 6, delta check, owner
ruling U40: the generator's scope and mechanism are no longer open; it is
`fleet/presentation`'s standard-library generator, under a record not yet
written, and it generates every tool of the inventory, row V51.)*

| Tool | Members |
| :--- | :--- |
| `analyze_system_logs` | Input `setLevel?`, an object: `level` (`DEBUG`, `INFO` or `RESTORE`) req; `servers?`, a list of managed-server names, each ≤ 128 bytes, where `magictools` names MagicTools itself, and an absent or empty list means `magictools` and every managed sub-server (a fleet-wide dial); `ttlSeconds?` 60–3600, default 900; `reason?` ≤ 256 bytes. The existing `server_id` filters the analysis only, never the targets, and its declared description says so. The result's JSON envelope gains `levelChanges`, beside `metadata` and before the analysis, and `analysisError?` when the analysis fails after targets were evaluated; the tool then returns a result, not an error |
| `update_config` | For `key` `logLevel` or `mcpLogLevel`, `value` is `DEBUG`, `INFO` or `RESTORE`; the TTL is 900 s; the result text is one sentence followed by a JSON code block holding `levelChanges`. Nothing is written to the config file. Other keys are unchanged |
| `levelChanges` entry | `target` (a name as requested, ≤ 128 bytes); `outcome` (`applied`, `deferred`, `refused`, `busy`, `unavailable`); `code?` (3004 or 3005 with `refused`; 3001 with `busy`; 3010 with `unavailable`, which includes a failed relay and a producer that reported another floor *(record pass 9, U49: and a producer's malformed reply, row V60)*; the producer's code with `refused` when it refused); `targetState?` (`unknown`, `not_cut_over`, `not_running`, `no_log_session`), with `unavailable` for those reasons and with `deferred`; under a dial for "all", a server with no running instance is `deferred` with `not_running` or `unavailable` with `not_cut_over` by its last known state (U16; section 3); `retryAfterMs?`, exactly with `busy`; `auditId?`, absent exactly with `busy`; `minSeverity?`, the dial floor; `admissionFloor?`, the floor in force; `expiresAt?`. *Record pass 6 (U42, rows V36, V57, V58):* `outcome` gains `rejected` (`code` 3005; a request that failed its form, section 3), so it uses A.4's request outcomes plus `busy`; a name over 128 bytes is reported cut to 128 on a UTF-8 boundary, and `truncated?`, a list holding `target`, says so. *Record pass 8 (U48):* after a malformed reply (row V60), the entry's `outcome` and `code` are ~~row V63's, open~~ *(record pass 9, U49:)* `unavailable` and 3010 |
| `isError` | True exactly when `levelChanges` is non-empty and no entry is `applied` or `deferred` |

### A.4 `cssa.control.audit` event

*Record pass 6, 2026-12-19 (owner rulings U41 to U46; row V52).* Rewritten
in full. The record pass 5 text is kept at the end of this section, under
"Record pass 5 text (superseded)".

*Record pass 7, 2026-12-19 (owner ruling U47; row V29).* A fifth tag
member, `replyKind` (`floors` or `error`), is present exactly on `cause:
producer_refused`, and effect variants `producer-refused` and
`producer-refused-at-open` are each split on it, so the co-presence of
`toSeverity` and `configuredSeverity` that item O4 left to the emitter is a
keyword of the schema. Each change below is marked in place.

*Record pass 8, 2026-12-19 (owner ruling U48; rows V60, V63).* `replyKind`
gains a third value, `malformed`, for a reply that fits neither kind, and
the effect facet two variants, `producer-refused-malformed` and
`producer-refused-at-open-malformed`, each with no floor. Their
~~`refusedCode` cell names row V63, open; the document is complete when V63
is ruled.~~ *Record pass 9, 2026-12-19 (owner ruling U49, row V63):*
`refusedCode` is required in both, narrowed to 3010 (`R 3010–3010`), as in
`producer-refused-floors`; the document is complete. The facet keeps five tags. Each change below is marked in place.

A fleet event (0046 A.8) whose payload schema is one JSON Schema 2020-12
document in 0046's catalog dialect (0046 section 3; rows S13, S23). The
committed document is normative; this section describes it, and 0046's S8
read holds the two equal (row V52). The design rests on five rules, each
from the sources in the grounding added by this pass:

1. **Explicit tags.** Presence is keyed only on enum members that state a
   fact: `cause` (what happened), `outcome` (the verdict on a request),
   `targetState` (why a target cannot take the change now) and `surface`
   (who acted); *record pass 7 (U47):* and `replyKind` (what a producer's
   reply to a relayed send reported; *record pass 8, U48:* or that it fit
   neither kind). No rule is keyed on whether another member is present. This
   is the tagged-union idiom of 2020-12 (`oneOf` over variants that pin
   their tags with `const` or `enum`) and of OpenAPI's discriminator.
2. **One fact, one member.** A member is present exactly when the event
   establishes its fact, so no member is ever required to equal another. A
   refusal sets no floor, so it carries `fromSeverity` and no `toSeverity`.
   A follow-up event (`relay_failed`, `producer_refused`, `abandoned`)
   carries only what it adds, plus its actor and target so it reads on its
   own (item O12).
3. **Facets.** Presence depends on three independent concerns, each a facet
   of the root `allOf`: `effect` (floors, codes, the reference to a first
   event), `actor` (who acted) and `terms` (what a dial asked). Each owned
   member is decided by exactly one facet, so the facets never conflict.
4. **Closed for producers, tolerant for readers.** The object is closed
   (`additionalProperties: false`); a reader that meets a tag value it does
   not know shows the event through `auditId`, `cause`, `surface` and
   `target` and never rejects it (0046 S24).
5. **Facts known when written.** The event is written before the relay
   (section 10), so it carries no end estimate.

**Members.** Every member is declared once, at the root. `auditId`,
`cause`, `surface` and `target` are required at the root; the facets decide
every other member.

| Member | Root schema | Meaning |
| :--- | :--- | :--- |
| `auditId` | string, `maxLength` 32, `pattern` `^[0-9a-f]{32}$` | This event's identity, unique (item O13) |
| `cause` | enum `dial`, `restore`, `config`, `expired`, `shutdown`, `relay_failed`, `producer_refused`, `abandoned` | What happened: a request (`dial`, `restore`), a configured change, a dial's end (`expired`, `shutdown`), or a follow-up to an earlier event |
| `outcome` | enum `applied`, `deferred`, `refused`, `unavailable`, `rejected` | The collector's verdict on a request when it writes the event: taken now; accepted and waiting for the target's next log-session open or spawn; refused by a level, TTL or precedence rule (3004, 3005); not reachable now (3010); malformed, no target rule run (3005, section 3) |
| `surface` | enum `dashboard`, `tool`, `config` | The path the request took, assigned by the collector (item O8) |
| `tool` | enum `analyze_system_logs`, `update_config` | The agent tool, for `surface: tool` |
| `target` | string, `maxLength` 128 | The name as requested, after redaction; `*` for a target of `*` or a whole-request rejection; cut to 128 bytes when longer (item O11) |
| `targetState` | enum `unknown`, `not_cut_over`, `not_running`, `no_log_session` | Why the target cannot take the change now |
| `replyKind` | enum `floors`, `error`, `malformed` (*record pass 8, U48:* `malformed` added) | *Record pass 7 (U47):* on `cause: producer_refused` only, what the producer's reply reported: `floors`, a result whose floor is not the one expected (a mismatched floor, 3010); `error`, a JSON-RPC error, which reports no floor (item O4); *record pass 8 (U48):* `malformed`, a reply that passed 0046 row W1 and is neither an A.5 error alone nor an A.2 result alone, which reports no floor (row V60) |
| `requestedSeverity` | integer 1–24 | The severity a dial asked for |
| `fromSeverity` | integer 1–24 | The target's dial floor in force before the event (item O1) |
| `toSeverity` | integer 1–24 | The target's dial floor after the event, when the event sets or reports one (items O1 to O4; *record pass 7:* on `producer_refused`, exactly with `replyKind: floors`) |
| `configuredSeverity` | integer 1–24 | The target's configured level after the event |
| `ttlSeconds` | integer 60–3600 | The TTL a dial carries (item O6) |
| `refusedCode` | integer 3001–3014 | The error the request or the producer got |
| `priorAuditId` | string, `maxLength` 32, `pattern` `^[0-9a-f]{32}$` | The `auditId` of the event this one follows (item O13) |
| `reason` | string, `minLength` 1, `maxLength` 256 | The caller's reason, when given (item O10) |
| `sessionId` | string, `maxLength` 32, `pattern` `^[0-9a-f]{32}$` | The dashboard's control session |
| `peerPid` | integer 1–4294967295 | The dashboard process, diagnostic, when known (item O10) |
| `truncated` | array of enum `target`, `reason`; `minItems` 1, `maxItems` 2, `uniqueItems` | The members recorded cut to their bound (item O11) |

**The document's root** (the facets' variants are in the tables below):

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://github.com/maccavelli/mcp-server-magictools/fleet/cssa/schema/1/events/cssa.control.audit.json",
  "title": "cssa.control.audit",
  "type": "object",
  "additionalProperties": false,
  "required": ["auditId", "cause", "surface", "target"],
  "properties": {
    "auditId":            {"type": "string", "maxLength": 32, "pattern": "^[0-9a-f]{32}$"},
    "cause":              {"type": "string", "enum": ["dial", "restore", "config", "expired", "shutdown", "relay_failed", "producer_refused", "abandoned"]},
    "outcome":            {"type": "string", "enum": ["applied", "deferred", "refused", "unavailable", "rejected"]},
    "surface":            {"type": "string", "enum": ["dashboard", "tool", "config"]},
    "tool":               {"type": "string", "enum": ["analyze_system_logs", "update_config"]},
    "target":             {"type": "string", "maxLength": 128},
    "targetState":        {"type": "string", "enum": ["unknown", "not_cut_over", "not_running", "no_log_session"]},
    "replyKind":          {"type": "string", "enum": ["floors", "error", "malformed"]},
    "requestedSeverity":  {"type": "integer", "minimum": 1, "maximum": 24},
    "fromSeverity":       {"type": "integer", "minimum": 1, "maximum": 24},
    "toSeverity":         {"type": "integer", "minimum": 1, "maximum": 24},
    "configuredSeverity": {"type": "integer", "minimum": 1, "maximum": 24},
    "ttlSeconds":         {"type": "integer", "minimum": 60, "maximum": 3600},
    "refusedCode":        {"type": "integer", "minimum": 3001, "maximum": 3014},
    "priorAuditId":       {"type": "string", "maxLength": 32, "pattern": "^[0-9a-f]{32}$"},
    "reason":             {"type": "string", "minLength": 1, "maxLength": 256},
    "sessionId":          {"type": "string", "maxLength": 32, "pattern": "^[0-9a-f]{32}$"},
    "peerPid":            {"type": "integer", "minimum": 1, "maximum": 4294967295},
    "truncated":          {"type": "array", "items": {"type": "string", "enum": ["target", "reason"]}, "minItems": 1, "maxItems": 2, "uniqueItems": true}
  },
  "allOf": [
    {"title": "effect", "oneOf": ["the 15 variants of the effect table"]},
    {"title": "actor",  "oneOf": ["the 8 variants of the actor table"]},
    {"title": "terms",  "oneOf": ["the 4 variants of the terms table"]}
  ]
}
```

*Record pass 7 (U47):* the root gains `replyKind`, and the effect facet
has 13 variants where it had 11. *Record pass 8 (U48):* `replyKind`'s enum
gains `malformed`, and the effect facet has 15 variants.

**Notation of the facet tables.** Each row is one variant, its `title` in
the first column. A tag cell lists the values the variant admits: the
variant writes `{"const": v}` or `{"enum": [...]}` and lists the tag in its
`required` unless the root already requires it; ∅ is `false` (absent);
"any" is `true`. An owned-member cell is R (required: in `required`, with
`true` or a narrowing), O (optional: `true`, not required) or ✗ (`false`).
A number after R is a narrowing, `{"minimum": a, "maximum": b}`.
~~*Record pass 8:* a cell holding a row ID (V63) is that open row's; each of
its options names the cell it would write.~~ *Record pass 9:* no cell holds
a row ID: V63 is ruled (U49) and its two cells read R 3010–3010.

**Facet `effect`.** Tags `cause`, `outcome`, `targetState`, `surface`
(*record pass 7, U47:* and `replyKind`). Owns
`fromSeverity`, `toSeverity`, `configuredSeverity`, `refusedCode`,
`priorAuditId`, `truncated`.

| Variant | `cause` | `outcome` | `targetState` | `surface` | `replyKind` | from | to | configured | `refusedCode` | `priorAuditId` | `truncated` |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `applied` | dial, restore, config | applied | ∅ | any | ∅ | R | R | R | ✗ | ✗ | ✗ |
| `deferred` | dial, restore, config | deferred | not_running, no_log_session | any | ∅ | ✗ | ✗ | R | ✗ | ✗ | ✗ |
| `refused` | dial, restore | refused | ∅ | any | ∅ | R | ✗ | R | R 3004–3005 | ✗ | ✗ |
| `unavailable` | dial, restore | unavailable | not_cut_over, not_running, no_log_session | any | ∅ | ✗ | ✗ | R | R 3010–3010 | ✗ | ✗ |
| `unavailable-unknown` | dial, restore | unavailable | unknown | any | ∅ | ✗ | ✗ | ✗ | R 3010–3010 | ✗ | ✗ |
| `rejected` | dial, restore | rejected | ∅ | any | ∅ | ✗ | ✗ | ✗ | R 3005–3005 | ✗ | O |
| `ended` | expired, shutdown | ∅ | ∅ | any | ∅ | R | R | R | ✗ | ✗ | ✗ |
| `relay-failed` | relay_failed | ∅ | ∅ | any | ∅ | ✗ | ✗ | ✗ | R 3010–3010 | R | ✗ |
| `producer-refused-floors` | producer_refused | ∅ | ∅ | dashboard, tool | floors | ✗ | R | R | R 3010–3010 | R | ✗ |
| `producer-refused-error` | producer_refused | ∅ | ∅ | dashboard, tool | error | ✗ | ✗ | ✗ | R 3001–3014 | R | ✗ |
| `producer-refused-at-open-floors` | producer_refused | ∅ | ∅ | config | floors | ✗ | R | R | R 3010–3010 | O | ✗ |
| `producer-refused-at-open-error` | producer_refused | ∅ | ∅ | config | error | ✗ | ✗ | ✗ | R 3001–3014 | O | ✗ |
| `producer-refused-malformed` | producer_refused | ∅ | ∅ | dashboard, tool | malformed | ✗ | ✗ | ✗ | R 3010–3010 | R | ✗ |
| `producer-refused-at-open-malformed` | producer_refused | ∅ | ∅ | config | malformed | ✗ | ✗ | ✗ | R 3010–3010 | O | ✗ |
| `abandoned` | abandoned | ∅ | ∅ | any | ∅ | ✗ | ✗ | ✗ | ✗ | R | O |

*Record pass 7, 2026-12-19 (owner ruling U47, "Add a replyKind enum
member"):* the column `replyKind` is added, ∅ in every variant but the four
`producer_refused` ones, and these two rows, as record pass 6 wrote them,
are replaced by the four above:

* `producer-refused` | producer_refused | ∅ | ∅ | dashboard, tool | ✗ | O | O | R 3001–3014 | R | ✗
* `producer-refused-at-open` | producer_refused | ∅ | ∅ | config | ✗ | O | O | R 3001–3014 | O | ✗

With `toSeverity` and `configuredSeverity` each O, the schema admitted one
floor without the other, and a floor after an error reply; item O4 held
the rule outside the schema, keyed on no tag, against rule 1. Each
`floors` variant now requires both floors and narrows `refusedCode` to
3010, the code section 9 gives a mismatched floor (U20's "another
configured floor" at a log-session open included, A.5); each `error`
variant forbids both and keeps the producer's code, 3001–3014. `surface`
still separates the at-open pair, whose `priorAuditId` stays O (item O5).
The facet checks hold: the four variants are disjoint from each other on
`surface` or `replyKind` and from the rest on `cause`; "absent" is admitted
for `replyKind` by every other variant, and each value by two; each joins
actor `dashboard-follow-up`, `tool` or `config` and terms `no-terms`. The
facet now has five tags, one over the four 0046 section 3 allowed; 0046's
cap is raised to five with a dated note there ~~(0046's record pass 9 lists
the cap among its writer's choices, not its owner's rulings)~~ *(record
pass 8, 2026-12-19: the owner ratified the raise, "Keep the cap at 5
(Recommended)"; 0046's row S23 records the ruling)*.

*Record pass 8, 2026-12-19 (owner ruling U48, "Add replyKind
malformed"):* two rows are added, `producer-refused-malformed` and
`producer-refused-at-open-malformed`, keyed `replyKind: malformed` and
split on `surface` as the other pairs are. Both forbid the three floors
(row V60: a reply that fails A.2 establishes none) and keep
`priorAuditId` as their pair does (R; O at an open, item O5). Their
~~`refusedCode` cell is row V63's, open: (a) R 3010–3010, (b) R 3005–3005,
(c) ✗.~~ `refusedCode` cell, row V63's (U49, record pass 9), is R 3010–3010.
The facet checks hold under it: the two are disjoint from the
other four `producer_refused` variants on `replyKind` and from each other
on `surface`; each `replyKind` value is now admitted by two variants and
"absent" by every other; each joins actor `dashboard-follow-up`, `tool` or
`config` and terms `no-terms`. `malformed` is a value, not a tag, so the
facet keeps five tags, within 0046's cap of five; no facet passes it.

*Delta check, 2026-12-19:* variant `abandoned`'s `truncated` cell was ✗ and
is O. An `abandoned` event can follow a late `rejected` event whose `target`
or `reason` was cut (row V58); item O12 makes it repeat that `target` and
`reason`, and item O11 requires `truncated` to name every member recorded
cut, so a forbidden `truncated` contradicted both. `truncated` is added to
O12's repeated members. The change is a widening and adds no tag value, so
the facet checks (disjoint, covering, live) are unchanged.

**Facet `actor`.** Tags `cause`, `surface`, `outcome`. Owns `tool`,
`sessionId`, `peerPid`, `reason`.

| Variant | `cause` | `surface` | `outcome` | `tool` | `sessionId` | `peerPid` | `reason` |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `dashboard-request` | dial, restore | dashboard | applied, refused, unavailable | ✗ | R | O | R |
| `dashboard-rejected` | dial, restore | dashboard | rejected | ✗ | R | O | O |
| `dashboard-follow-up` | relay_failed, producer_refused | dashboard | ∅ | ✗ | R | O | R |
| `dashboard-abandoned` | abandoned | dashboard | ∅ | ✗ | R | O | O |
| `tool` | dial, restore, relay_failed, producer_refused, abandoned | tool | any | R | ✗ | ✗ | O |
| `config` | config, relay_failed, producer_refused, abandoned | config | any | ✗ | ✗ | ✗ | ✗ |
| `dashboard-dial-ended` | expired, shutdown | dashboard | ∅ | ✗ | ✗ | ✗ | ✗ |
| `tool-dial-ended` | expired, shutdown | tool | ∅ | R | ✗ | ✗ | ✗ |

**Facet `terms`.** Tags `cause`, `outcome`. Owns `requestedSeverity`,
`ttlSeconds`.

| Variant | `cause` | `outcome` | `requestedSeverity` | `ttlSeconds` |
| :--- | :--- | :--- | :--- | :--- |
| `dial-in-force` | dial | applied, deferred | R | R |
| `dial-not-applied` | dial | refused, unavailable | R | ✗ |
| `dial-rejected` | dial | rejected | O | ✗ |
| `no-terms` | restore, config, expired, shutdown, relay_failed, producer_refused, abandoned | any | ✗ | ✗ |

**One variant written out**, `effect`'s `refused`:

```json
{
  "title": "refused",
  "required": ["outcome", "fromSeverity", "configuredSeverity", "refusedCode"],
  "properties": {
    "cause": {"enum": ["dial", "restore"]},
    "outcome": {"const": "refused"},
    "targetState": false,
    "surface": true,
    "fromSeverity": true,
    "toSeverity": false,
    "configuredSeverity": true,
    "refusedCode": {"minimum": 3004, "maximum": 3005},
    "priorAuditId": false,
    "truncated": false
  }
}
```

**What the tables decide, that record pass 5 left to prose or to the
emitter.** A combination no variant admits is invalid: `cause: config` with
`surface: dashboard`; a dashboard request `deferred` (a dashboard dial names
one target, and only "all" defers); an `expired` event with `surface:
config`; a refusal carrying `toSeverity`; a deferred dial with a code
(*record pass 7:* and a `producer_refused` event with no `replyKind`, with
one floor and not the other, or with a floor after an error reply; a
`replyKind` on any other cause; *record pass 8:* and a `malformed` event
carrying any floor or, on `dashboard` and `tool`, no `priorAuditId`). The
variants of each facet are disjoint on their tags, and every tag value is
admitted by some variant of each facet that tags it, both checked at
`catalog.put` (0046 S23), so adding a `cause` without deciding its variants
is refused.

**Outside the schema.** Only rules about a value's meaning, or about two
events, stay outside; no single-document schema language states them. Each
is pinned by the row named.

| Item | Rule | Pinned by |
| :--- | :--- | :--- |
| O1 | `fromSeverity` and `toSeverity` are dial floors, never the pressure floor (U13) | V18, V33 |
| O2 | On `expired` and `shutdown`, `toSeverity` is the floor the target returns to, its configured level; `configuredSeverity` is the configured level by its own definition. The values coincide; no rule ties the members | V14, V47 |
| O3 | For a configured change applied by the legacy restart, `fromSeverity` and `toSeverity` are the old and the new configured level | V55 |
| O4 | ~~On `producer_refused`, `toSeverity` and `configuredSeverity` are the producer's reported `minSeverity` and configured floor, present exactly when its reply reported floors (a mismatched floor), absent after an error reply~~ *Record pass 7 (U47):* presence is now the schema's (the `floors` and `error` variants). What stays outside: on `producer_refused`, `replyKind` is `error` exactly when the producer's reply was a JSON-RPC error, and `floors` exactly when it was a result whose floor is not the one expected (the dial floor for a relayed dial or restore, section 9; the configured floor for a send at a log-session open, U20); on `floors`, `toSeverity` is the reported `minSeverity`, never `admissionFloor`, and `configuredSeverity` the reported configured floor. *Record pass 8 (U48):* `error`, `floors` and `malformed` follow row V60's classification, in its order: a frame 0046 row W1 closes is no reply (V24); both members or neither is `malformed`; an `error` alone is `error` only with an A.5 code 3001–3014, a string `message` and `data` absent or holding `reason`; a `result` alone is `floors` only when it holds A.2's three floors, each 1–24, and its floor is not the one expected; anything else that passed W1 is `malformed` | V29, V30, V59; *record pass 8:* V60 |
| O5 | On `producer_refused` at a log-session open, `priorAuditId` is present exactly when the refused send had an audit of its own | V30 |
| O6 | `ttlSeconds` of a relay at a log-session open is max(remaining TTL, 60) (U15) | V32 |
| O7 | `targetState` under a dial for "all" for a server with no running instance comes from its last known state (U16) | V32, V12 |
| O8 | `surface` is assigned by the collector from the path; on `expired` and `shutdown` it is the ended dial's | V18, V14, V47 |
| O9 | `cause` is `restore` exactly when the request asked a restore (`restore: true`, or the level `RESTORE`), else `dial` | V57 |
| O10 | `reason` is present exactly when the caller gave a non-empty one; `peerPid` when the dashboard's process id is known; on a rejected dial, `requestedSeverity` exactly when the requested level is one of `TRACE`, `DEBUG`, `INFO`, `WARN`, `ERROR` (*delta check, 2026-12-19:* for the agent, which names a level; for the dashboard, which sends a number, exactly when `minSeverity` is an integer 1–24) | V18, V57 |
| O11 | `target` and `reason` are cut to their bound on a UTF-8 boundary before redaction, and `truncated` names each member cut; a whole-request rejection is recorded with `target` `*` | V58, V57 |
| O12 | A follow-up repeats its first event's `surface`, `tool`, `target`, `sessionId`, `peerPid` and `reason` (*delta check, 2026-12-19:* and `truncated`, which only an `abandoned` event after a `rejected` one can carry) | V18, V24, V29, V35 |
| O13 | `auditId` is unique; `priorAuditId` names an earlier event's `auditId`; a follow-up or an end comes after the event it follows | V18, V35 |

**Validation.** `Emit` validates the payload against the whole document
with jsonschema-go, then redacts (0046 S19); the collector validates it at
ingress against the same document without its `pattern` keywords, then
re-redacts (0046 S22). An invalid event is `ErrInvalid` at `Emit` and
`invalid_record` at ingress, and the error names the facet, the variant the
tags select, and the member (0046 S23).

**Change after CSSA's tag** (owner ruling U46; 0046 S24). The document is
frozen in CSSA's tag (Y3). After it, a change that keeps the name
`cssa.control.audit` is additive only: a new tag value with its variants in
every facet that tags it, a new member declared at the root and optional in
every variant of the one facet that owns it, or a widened variant. Any
other change (a removed or retyped member, a narrowed bound or enum, a
member made required or forbidden where it was allowed) is a new event
name.

#### Record pass 5 text (superseded)

*Superseded 2026-12-19 by record pass 6, above. Kept as written; its member
rules no longer hold, and its contradictions are listed in the amendment of
record pass 6.*

A fleet event in 0046's restricted schema profile (0046 section 3). "enum"
lists every value. *Record pass 5 (owner rulings U22 and U32):* the 32-hex
members carry the profile's `pattern`, `[0-9a-f]{32}` (0046 row S13 as
amended by its record pass 8), and `cause` gains `shutdown`. How the
schema states the "exactly when" rules below is open, row V52.

| Member | Type | Rule |
| :--- | :--- | :--- |
| `auditId` | string, 32 hex (*record pass 5:* `pattern` `[0-9a-f]{32}`) | req |
| `cause` | enum (`dial`, `restore`, `config`, `expired`, `relay_failed`, `producer_refused`, `abandoned`; *record pass 5, U32:* `shutdown`) | req. *Record pass 5:* `shutdown` carries the ended dial's `surface` and `tool`, `fromSeverity`, `toSeverity` (the configured level) and `configuredSeverity`, and none of `ttlSeconds`, `expiresAt`, `reason`, `requestedSeverity`, `refusedCode`, `priorAuditId` (row V47). `relay_failed`, `producer_refused` and `abandoned` follow a first event of the same request (sections 9 and 10); each carries that event's `surface`, `tool`, `target`, `sessionId`, `peerPid` and `reason` again, with its own `auditId` and the first in `priorAuditId` |
| `surface` | enum (`dashboard`, `tool`, `config`) | req; assigned by the collector from the path (section 1). For `expired`, the surface of the dial that ended; for `config`, `config` |
| `tool` | enum (`analyze_system_logs`, `update_config`) | exactly when `surface` is `tool` |
| `target` | string ≤ 128 | req; the name as requested, after 0046's redaction, so `*` and an unknown name are recorded as given |
| `targetState` | enum (`unknown`, `not_cut_over`, `not_running`, `no_log_session`) | exactly when the target was refused with 3010 for that reason (with `refusedCode`) or deferred (without `refusedCode`; section 3); for a server with no running instance under a dial for "all", `not_running` (deferred) or `not_cut_over` (3010) by its last known state (U16) |
| `requestedSeverity` | int 1–24 | exactly when `cause` is `dial` |
| `fromSeverity`, `toSeverity` | int 1–24 | the dial floor before the event and the dial floor it sets, never the pressure floor (U13); for a refusal, `toSeverity` equals `fromSeverity`; for `producer_refused`, `toSeverity` is the floor the producer reports, or its kept floor after an error. Both absent for a refusal of `*`, with `targetState`, and with `relay_failed` and `abandoned` |
| `configuredSeverity` | int 1–24 | the target's configured level after the event; absent for a refusal of `*` and with `targetState: unknown` |
| `ttlSeconds` | int 60–3600 | exactly when `cause` is `dial` and the dial was applied or deferred; for a relay at a log session's open, max(remaining TTL, 60) (U15) |
| `expiresAt` | timestamp | the collector's estimate; exactly when `ttlSeconds` is present |
| `refusedCode` | int | exactly when the request was refused (3004, 3005, 3010); with `relay_failed`, where it is 3010; with `producer_refused`, the producer's code, or 3010 for a mismatched floor *(record pass 9, U49: or for a malformed reply)* |
| `priorAuditId` | string, 32 hex (*record pass 5:* `pattern` `[0-9a-f]{32}`) | exactly with `relay_failed`, `producer_refused` and `abandoned` |
| `reason` | string ≤ 256 | when the caller gave one: always for a dashboard request, optional for the agent; absent for `config` and `expired` |
| `sessionId` | string, 32 hex (*record pass 5:* `pattern` `[0-9a-f]{32}`) | exactly when `surface` is `dashboard` and `cause` is `dial`, `restore`, `relay_failed`, `producer_refused` or `abandoned` |
| `peerPid` | int | optional, diagnostic, with `sessionId` |

### A.5 Refusal codes

From 0046 Appendix A.5, which carries the same wording for 3001 and 3004.
This record uses four:

| Code | When |
| :--- | :--- |
| 3001 `busy` | A fleet-log sink that did not write a log-level audit by its write deadline, or a log-level target still held by another request at the end of the lock wait (sections 7 and 10); carries `retryAfterMs`; nothing is relayed and the dial table is unchanged |
| 3004 `conflict` | A level dial or restore that a dashboard dial in force takes precedence over (section 7) |
| 3005 `invalid_record` | A level or TTL the rules refuse (sections 4–6), a target of `*`, or a malformed request; a producer's refusal of a relayed request is passed to the caller (section 9) |
| 3010 `unavailable` | An unknown target; a managed server not yet cut over, not running, or with no live log session; a relay that failed after the audit; or a producer that reported a floor other than the one relayed (section 9) *(record pass 9, U49: or whose reply was malformed, row V60; the audit's `replyKind` tells the cases apart)*. *Record pass 5:* also every managed sub-server on a secondary instance (U17), and `cssa.control.setLevel` at a `collect` whose host supplied no function, unaudited (U21) |

## More Information

**Relationships.**

* Split from
  [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
  on 2026-12-12, by owner ruling. It depends on 0046's transport, handshake,
  control role and credential, log channel, pressure policy and error
  catalog.
* Carries out
  [0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md](../reports/0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md)
  C5.
* Changes two of MagicTools' own tools, declared as
  [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md)
  requires.
* **Landing** (full review G8). Everything here, the tool changes included,
  lands with 0046's MagicTools collector step (0046 section 14, step 3),
  which brings the dial function, its audit and the fleet log file. Until
  then `update_config` keeps today's behaviour for `logLevel` and
  `mcpLogLevel`, and `analyze_system_logs` gains no `setLevel`. 0046's
  section 14 carries the same order. *Record pass 2, 2026-12-15 (rows Y1,
  Y3):* 0046's step 3 now sits after its step 2, which lands with S4,
  MagicTools' runtime migration, for which no record exists yet, by the root
  consumption mechanism 0044's row F5 leaves to the owner (0046 row Y5); it
  is phase CS5 of 0046's outline. This record's fleet side ships earlier, in
  0046's phase CS3 and its tag (0046 row Y6). The move changed none of this
  order; it only made S4 and F5 the remaining gates. *Record pass 3,
  2026-12-15:* F5 is ruled. 0046's step 2 (CS4) now lands with or after
  0044's P6, after the one S4 change that carries MagicTools' runtime
  migration, the root `require` and `replace`, P6 and the go-sdk log
  handler's deletion (0046 row K1); step 3 (CS5), and with it this record's
  MagicTools side, follows CS4. Through 0044's P5 that chain also waits for
  go-mcp-lib's core `v0.2.0` record (0044 F7), not yet written. The fleet
  side still ships in 0046's CS3 and its tag. *Record pass 5, 2026-12-18:*
  before CSSA's tag (LV1, and 0046's CS1 for S13): LP1–LP5, U21, A.4's
  `pattern` members (U22) and `shutdown` value (U32), V13's `minSeverity`
  cases, V15's producer half, and the open row V52. After the tag (LV2 and
  LV3, inside CS5): U17, U18 with V42 and the open V43, U19, U20's collector
  half, U23–U27, U29, U30, U31 with V46 and the open V51, U32's emission
  with the open V48, U33–U37. LV2 and LV3 reach `main` in one push (U36).
  *Record pass 6, 2026-12-19:* before CSSA's tag, A.4's document and its
  generated vectors (V52; LV1), on 0046's catalog dialect, jsonschema-go
  validation and S23 checks, which 0046's CS1 builds once the owner
  re-approves 0046's record passes 8 and 9. After the tag, the emitter's
  per-variant constructors *(record pass 12, U50: the constructors move
  before the tag, into LV1; the emitter that calls them stays in LV2)* and
  the value rules (V18, V55 to V58; LV2) and
  the `rejected` entry (V36, V57, V58; LV3). *Delta check, 2026-12-19:* the
  open rows above are ruled: V43 (U38) and V48 (U39) in LV2, V51 (U40) in
  LV3, which also waits for the `fleet/presentation` record U40 creates.

**Departures from 0038 C5**, so that nothing changes silently. C5: "The
control channel can temporarily raise one source's log level ... under a
control-scoped credential, with a mandatory TTL, an audit event, and
automatic reversion."

| Topic | 0038 C5 | Here | Status |
| :--- | :--- | :--- | :--- |
| Dashboard dial | Temporarily raise one source's level, control-scoped credential, TTL, audit, revert | Raise, `TRACE` included, or restore; never quieter; one target per call | owner rulings Q10 G3 and 2026-12-12 (U1, U7): kept as 0038 proposed, restore added |
| Credential holder | A control-scoped credential | The dashboard process only | owner ruling Q13 (U2) |
| Agent path | None | In process, no credential, through `analyze_system_logs` and `update_config`'s level keys; `DEBUG`, `INFO` where quieter, or restore; several targets | owner rulings Q18 and Q20 (U5, U6): amended |
| "All" sub-servers | One source | Every managed sub-server listed; a fleet-wide dial reaches servers spawned during its TTL; servers not yet cut over listed as `unavailable`; a server with no running instance by its last known state | owner rulings 2026-12-13 (U12, U16): amended |
| MagicTools' own source | One source's level | `magictools` included, applied in process | owner ruling Q16 (U4): kept, as 0038 proposed |
| Audit durability | An audit event | The fleet log file is the durable copy | owner ruling Q15 (U3) |
| Restore | Automatic reversion | Automatic reversion, plus an explicit `restore: true` | owner ruling 2026-12-12 (U8): amended |
| Pressure (0038 C4) and the dial | Not addressed | Pressure outranks a dial while it lasts; both floors reported | owner ruling 2026-12-13 (U13): amended |

**Split from 0046** (2026-12-12). The rows and text that moved:

| 0046 | Here |
| :--- | :--- |
| Row L16 | V1, V2, V4, V13–V17, V19; its "from another role" case stays in 0046 row A6 |
| Row L17 | V6–V10 |
| Row L18 | V11 |
| Row A15, its agent-dial case | V7; A15 keeps the credential gate |
| Rows Q3 and Q10 (option G3 part) | U1 |
| Row Q13 | U2 |
| Row Q15 | U3 |
| Row Q16 | U4 |
| Row Q18 | U5 |
| Row Q20 | U6 |
| Section 6 "Signaling", after the spawn-time bullet | Sections 1–11 |
| Sizes rows "Agent dial" and "Dial TTL" | Sections 4 and 5 |
| A.4 `LogsSetLevelParams` and `SetLevelParams` | A.1, A.2 |
| A.8 `cssa.control.audit` | A.4 |
| A.11 `analyze_system_logs` | A.3 |

**Second delta re-check of 0046, the findings folded here** (2026-12-12).

| Finding | Disposition |
| :--- | :--- |
| P-3.1 `restore` cannot reach a producer | Owner ruling U8: `restore: true` on `cssa.logs.setLevel`; sections 7 and 9, A.2; V3, V9, V13 |
| P-3.2 "only the agent's tool may name several" excludes `mcpLogLevel` | Section 3 names both agent paths |
| P-4(b).1 `surface` a free claim and an enum | The collector assigns `surface`; the wire member is dropped; sections 1 and 10, A.1, A.4 |
| P-4(b).2 refusals with no code | 3004 for precedence refusals; 3005 for `WARN` and `ERROR` from any agent path; sections 5–7, A.5; V7, V9, V10, V11 |
| P-4(b).3 required audit members with no value | Presence rules per cause and outcome, `cause: restore`, `tool`; A.4; V18 |
| P-5.6 `magictools` unspelled; a server of that name; `update_config` contract; `RESTORE` and `restore` | `magictools` in sections 1, 3, A.1, A.3, and reserved (V5); `update_config` in section 6 and A.3; `RESTORE` in both tools |
| P-6 the dashboard may lower a level | Owner ruling U7: raise or restore, never quieter; section 4; V2 |
| Follow-ups 3, 5, 7, 8, 10 | Listed below, each with its disposition (owner ruling U9) |

**Fresh full review, folded** (review of 2026-12-12; rulings of 2026-12-13).
G1 and every should-fix finding is folded with the review's recommended fix,
except where an owner ruling decided otherwise. The notes G20–G30 are not
folded; they are listed under "Follow-ups for the next review".

| Finding | Disposition |
| :--- | :--- |
| G1 blocker: how a configured change is detected is undefined, and today's code contradicts section 2 | Section 2 "Detection": resolved-level comparison before and after each reload; `OnConfigReloaded` and `update_config` stop setting the `LevelVar`; the restart kept only for servers not yet cut over; the transient-empty filter replaced, a zero-byte read skipped (gap fill); grounding rows; V16, V25–V27 |
| G2 a dial can be quieter than the configured level | Dial floor is the louder of the two; sections 1, 2, 8, A.2; V13, V16 |
| G3 concurrent requests not serialised | Per-target lock, 3001 at the end of the lock wait; section 7; V28 |
| G4 producer error or other floor after the audit | `cause: producer_refused`, `priorAuditId`; section 9, A.1, A.3, A.4, A.5; V29 |
| G5 a configured change misses a session not live at that moment | Configured level sent first at every log-session open; failed configured relay re-sent; section 9; V24, V30 |
| G6 owner question: a refused configured change | Owner ruling U11: retried by the collector until audited; section 2, 10; V31 (re-resolving at each attempt is a gap fill) |
| G7 owner question: "all" means "those with a live log session" | Owner ruling U12: fleet-wide dial reaches later spawns; `unavailable` `not_cut_over`; gap fills: `deferred` for sleeping, unstarted or pre-session cut-over servers (recast to 0046's definition of cut over, row Q28 there, on 2026-12-13; section 3; for sleeping and unstarted servers replaced by owner ruling U16, 2026-12-13: last known state), and no relay with less than 60 s left (replaced by owner ruling U15, 2026-12-13: rounded up to 60 s); sections 1, 3, 7, 9; V6, V11, V12, V32; departures row |
| G8 landing order | Lands at 0046 section 14 step 3, today's `update_config` behaviour until then; section 6; "Relationships" |
| G9 owner question: pressure and the dial | Owner ruling U13: pressure wins while it lasts, `admissionFloor` reported (also in A.1 and A.3 results, a gap fill), `toSeverity` the dial floor; sections 1, 8, A.1–A.4; V13, V33; departures row |
| G10 three values never given | Sink write deadline 2 s, relay reply deadline 5 s closing the session, `retryAfterMs` 2000 ms; sections 9, 10; V34 |
| G11 the 3001 path | Withdrawn audit, `cause: abandoned`, outcome `busy`, `auditId?`; section 10, A.3, A.4; V35 |
| G12 A.4 member rules | `target` as requested and redacted, `targetState`, presence keyed on the cause of refusal, per-cause rules, 128-byte names; sections 3, A.1, A.3, A.4; V4, V18 |
| G13 resolving real config values; a wrong grounding fact | One resolution rule, `magictools` flags and default; grounding corrected and extended; section 1; V21, V26 |
| G14 where `levelChanges` goes; analysis failure | JSON envelope member; result, not error; `isError` rule; A.3; V36 |
| G15 two server selectors | `server_id` filters the analysis only, stated in the description; section 5, A.3; V6 |
| G16 order of checks | Section 7 "Order of checks"; V37 |
| G17 "up to an hour" understates renewal | Section 11 and Consequences: per dial, renewable without limit, each renewal audited |
| G18 owner question: per-server level | Owner ruling U14, re-ruled 2026-12-13 ("Fleet-wide wording"): one fleet-wide sub-server level, `mcpLogLevel`, else `logLevel`, else `INFO`; the per-entry `logLevel` stays unread; the same-day "honour the per-server level" answer is withdrawn; sections 1, 2; V21, V22; U7's carried text; rows V38–V40, which the withdrawn answer added (V39 open, V40 out of scope), are moot, removed and not reused |
| G19 0046's catalog lacks 0047's codes | A.5 and Context carry the 3001 and 3004 wording that 0046 A.5 mirrors |

**Delta check, folded** (2026-12-13). The first delta check of this record,
and the owner's two rulings on it:

| Finding | Disposition |
| :--- | :--- |
| E-4 (1) 0046's 3010 lacked two of this record's cases | 0046 A.5's 3010 now carries A.5's wording here for log-level control |
| E-4 (2), E-5 (4) false claim about 0046's Sizes table | 0046's Sizes table points to row V34 here; section 10 says so |
| E-5 (1), (2) the poll and SIGHUP decode viper's stale copy; the zero-byte check ran on another read | Section 2 "One read per reload", a change at the landing step; grounding corrected; V26 |
| E-5 (3) "as today" for the legacy restart | Section 2 states today's trigger and scope and the new ones; grounding; V27 |
| E-5 (5) "no target rule was evaluated" false for the sink-deadline 3001 | Section 10 separates the two 3001 cases |
| E-6 no relay with under 60 s left narrowed U12 | Owner ruling U15: rounded up to 60 s; section 9, A.4; V32 |
| 0046's question on how a server is known to be cut over | Owner ruling Q28 in 0046: observed, both sets sent; Context, sections 1, 2, 3; V4, V12, V27, V30, V32 |
| Follow-up 2 stale "until its fresh full review" | State-table preamble and Confirmation corrected |
| Follow-up 7 V38 missing from the G18 disposition | G18 disposition names V38–V40 |

**Open rows.**

*Record pass 5, 2026-12-18:* four, each for the owner: V43 (a legacy child
and the mutated `MCPLogLevel`), V48 (the `shutdown` events in 0046's
shutdown order), V51 (the inventory generator's scope and mechanism) and
V52 (A.4's conditional presence rules). Each names its options,
recommended first, with costs.

*Record pass 6, 2026-12-19:* V52 is decided. V43, V48 and V51 stay open in
this text. The owner ruled them on 2026-12-19, as the coordinator reports:
V43 "The file value; no restart (Recommended)", V48 "One batch, one 2 s
wait (Recommended)", V51 "fleet/presentation with a stdlib generator
(Recommended)". This pass does not record them: its scope is A.4. Recording
V43 also moves `internal/client/lifecycle.go` into LV2's file list, a PLAN
change, and V51 makes LV3 wait for a `fleet/presentation` record not yet
written. IDs U38 to U40 are kept for the three rulings.

*Record pass 6, delta check (2026-12-19):* none. The three rulings are rows
U38 to U40, and V43, V48 and V51 are decided, each with its test. Recording
V43 moved `internal/client/lifecycle.go` into LV2's file list (its spawn
reads the level at `:776`); V51 makes LV3 wait for the `fleet/presentation`
record, whose open question (jsonschema-go's inference or standard-library
reflection) is that record's, as row V51 says.

*Record pass 7 (2026-12-19):* one, V60: a producer reply that is neither a
JSON-RPC error with 0046 A.5's `data` nor a `result` matching A.2 (both
members; floors in an error's `data`; a floor missing or out of range). It
names three options, recommended first, with costs. It stops LV2's relay
step, and LV1's LP2 if option (a) is ruled.

*Record pass 8 (2026-12-19):* one, V63: the code a malformed reply gives
the caller, the `levelChanges` entry and the event's `refusedCode`. The
owner ruled V60 (U48) with an option that named the enum value and the
variants only, and no earlier rule names a code for a reply the producer
sent none in. It names three options, recommended first, with costs. It
stops LV1's step 3 (the committed A.4 document carries its cell) and so
CSSA's tag, and LV2's relay-reply step.

*Record pass 9 (2026-12-19):* none. The owner ruled V63, "3010 unavailable
(Recommended)" (U49), so ~~V63 is open and its stop rule stands~~ no stop
rule stands: LV1's step 3 and LV2's relay-reply step are free. 121 rows, 119
decided, 2 out of scope (V53, V54), 0 open.

*Record pass 10 (2026-12-20):* none. SL1 to SL7 are decided from earlier
rows and rulings (state table). 128 rows, 126 decided, 2 out of scope (V53,
V54), 0 open.

~~None.~~ *(Record pass 4 and before.)* The former row V39 (which entry carries a managed server's own
`logLevel`) is moot: the owner's re-ruling of 2026-12-13 (U14) keeps one
fleet-wide sub-server level and leaves the per-entry `logLevel` unread, so no
per-server level exists to place (row V22, `TestPerEntryLogLevelUnread`). The
same re-ruling removed row V40.

**Follow-ups** from 0046's second delta re-check, and one found in the
split. The owner ruled on 2026-12-12, "Fold gap fills now" (row U9): a
follow-up that fills a gap without departing from 0038,
[0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md) or an owner
ruling is a decided row, and any other is an open row.

1. Re-check follow-up 3: 0046's departures row for the dial and its K5
   disposition named only `analyze_system_logs` as the agent path.
   **Folded** as text, 2026-12-12: 0046's departures row points here, its
   K5 disposition names both paths, and this record's departures table
   names both, as Q20 ruled. Every passage of both records that names
   `analyze_system_logs` was read again: each that describes the agent's
   dial path names both paths or points to sections 5 and 6, except Q18's
   own ruling text (the rulings list, row U5, and 0046's ruling summary),
   which Q20 (row U6) extends. No row: it changes no behaviour.
2. Re-check follow-up 5: whether the collector's dial table survives an
   in-process collector restart (0046 row D5). **Folded:** row V20;
   section 8.
3. Re-check follow-up 7: whether a stalled fleet-log sink delays the relay,
   refuses the dial, or neither, given that the audit is written before the
   relay and 0046's sinks never block. **Ruled**, row V23 and owner ruling
   U10: the collector waits for the audit up to the sink's write deadline,
   then refuses with 3001 `busy`; the audit is never skipped, so Q15's
   durable copy holds.
4. Re-check follow-up 8: `GetMCPLogLevel` falls back to `logLevel` when
   `mcpLogLevel` is empty. **Folded:** row V21; sections 1 and 2. The
   fallback stays, as MagicTools reads it today.
5. Re-check follow-up 10: `IDEServerEntry`'s per-server `logLevel`, which
   no runtime code reads. **Folded:** row V22; section 1. Per-server
   configured levels did not exist; honouring that member needed an
   amendment. Answered "honour" on 2026-12-13, then **re-ruled** the same
   day by owner ruling U14 ("Fleet-wide wording"): the member stays unread
   and the level is fleet-wide (rows V21, V22).
6. Found in the split: when the relay of an audited dial fails, whether a
   second audit records the failure. **Ruled**, row V24 and owner ruling
   U10: a second audit `cause: relay_failed`, 3010 to the caller, and the
   dial dropped from the table.

**Follow-ups for the next review** (the full review's notes, and the delta
check's follow-ups not settled above, not folded). *Record pass 5,
2026-12-18: each is now a row, so the PLAN no longer leaves an input the
code meets undecided (defect 6):* G20 row V53 (out of scope); G21 U30, V45;
G22 U31, V46, V51 (open; *record pass 6, delta check:* decided, U40); G23 U22 and 0046's S13, V52 (open; *record pass 6:* decided, U41 to U46); G24 row V54
(out of scope); G25 U32, V47, V48 (open; *record pass 6, delta check:* decided, U39); G26 U33, V14; G27 U28, V44; G28
U29, V5; G29 U34, V49; G30 U35, V24; delta follow-up 1 U23, V26; 3 U24,
V32; 4 U25, V32; 5 U26, V23; 6 U27, V28, V34; the E-6 residue V31 (a gap
fill under U9); confirmation follow-up 4 U12's annotation.

* G20 — the `config` surface cannot tell a person from an agent with file-write access; state it in section 11 or as an assumption.
* G21 — state the annotation values for `analyze_system_logs` and name `update_config`'s description and `idempotentHint` changes.
* G22 — "declared from Go types as 0033 requires" against MagicTools' static JSON inventory.
* G23 — the restricted schema profile cannot express the hex pattern or the conditional presence rules of A.4.
* G24 — no surface can list the dials in force.
* G25 — dial ends at a collector process restart or graceful shutdown are not audited.
* G26 — the collector's end estimate should start when the producer's reply arrives.
* G27 — A.3 input edge cases: duplicate, empty or `*` names, list length, `RESTORE` with `ttlSeconds`, agent `reason` length, `ttlSeconds` type, lower-case level names.
* G28 — V5's treatment of a managed server named `magictools` added later through the registry watcher.
* G29 — latency and parallelism for many targets.
* G30 — the fate of an earlier agent dial when the relay of a dashboard dial that replaced it fails.
* Delta follow-up 1 — a half-written, non-empty config read with `mcpLogLevel` missing raises a spurious configured change and its reversal.
* Delta follow-up 3 — a per-target restore under a fleet-wide dial is undone by that target's next log-session open.
* Delta follow-up 4 — the outcome of an agent `RESTORE` for "all" on a `deferred` target.
* Delta follow-up 5 — whether a 3004 or 3005 refusal waits for its audit under a stalled sink, and which code the caller gets.
* Delta follow-up 6 — the 7 s lock wait against a holder's worst case (2 s + 5 s + 2 s), and a configured change holding the lock across U11 retries.
* Delta E-6 residue — a U11 retry after an A to B to A edit resolves to no change, and stops with nothing audited or relayed; unstated.
* Confirmation follow-up 4 (2026-12-13) — U12 does not point to its refinement by U16.

**Amendment 2026-12-15: record pass 2 (owner request; post-move
re-grounding).**

* **Trigger.** The owner's request and scope ruling of 2026-12-15, quoted in
  Context, after 0044's and 0046's record passes 2 of the same day.
* **Grounding.** Re-read at `f7aa23c`: of 21 citations, 20 held and one
  changed (the `consulted` label); none moved, because this record names no
  fleet path, module, tag or `go.mod`.
* **Changed, by section.** Frontmatter (`date`, `consulted`); Context (the
  2026-12-15 request); grounding (header); State table (preamble, rows
  Y1–Y3); Confirmation; Appendix A.3 (the 0033 note); More Information,
  "Landing" and this amendment.
* **Unchanged.** Every owner ruling U1–U16, every V row, Appendix A.1, A.2,
  A.4 and A.5.

**Move impact, closed.** The four places where the move touches this record:

| # | Assumption | Closed by |
| :--- | :--- | :--- |
| N1 | `consulted`: "this repository at 2f795ed" | Frontmatter and grounding header name `f7aa23c`; the old label kept as the first pass's |
| N2 | Everything lands with 0046's section 14 step 3 | "Landing" annotated: step 3 now waits for S4 and 0044's F5 through 0046's step 2; the fleet side ships earlier, in 0046's tag (Y3) |
| N3 | Tool inputs "declared from Go types as 0033 requires" | A.3 annotated: 0033's `presentation` package has its home named in this repository's `fleet/` by 0048 and is not built; follow-up G22 stands |
| N4 | The transport, control role, log channel, error catalog and pressure policy inherited from 0046 | Row Y1: each checked after 0046's pass 2, by section and row; one change, step 3's prerequisites |

**Amendment 2026-12-15: record pass 3 (owner rulings on 0044 and 0046;
missing-case review).**

Accepted by the owner on 2026-12-15 ("Accept all; draft PLANs
(Recommended)"). Its PLAN is to be written next; no code before the PLAN is
approved and the owner says `do phase N`.

* **Trigger.** The owner's rulings of 2026-12-15 on 0044's and 0046's open
  rows and on a missing-case review's items M1, M2 and M4, quoted in
  Context where they touch this record; the review's items M5 and M6
  decided under standing rules.
* **Changed.** Frontmatter `consulted`; Context (the rulings); State table
  (preamble; Y1 re-checked against 0046's pass 3; Y2's citation corrected
  to `inventory.go:512`; K3 and K4 added); Confirmation; "Landing"; this
  amendment and the outline.
* **Unchanged.** Every owner ruling U1–U16, every V row, Appendix A.
* **Dependencies.** 0046's Y10 amends L20 and Q28 so the last cutover falls
  outside 0046's PLAN; this record's "until the last cutover" rules stay in
  force through it (row Y1). Nothing else here depends on a row 0046's
  pass 3 changed.

**Amendment 2026-12-18: record pass 5 (owner rulings on a missing-case
review).**

The status returns from `accepted` to `proposed`: this pass adds behaviour
and four open rows, and the owner approves it. Earlier text is kept, struck
where it no longer holds.

* **Trigger.** A read-only missing-case review of this record and its PLAN
  (2026-12-18, at `753abd4`): sixteen undecided conditions (R1–R16) and nine
  record defects. The owner ruled R1–R16 on 2026-12-18; the labels are
  quoted in Context.
* **Rulings.** Rows U17–U37. Four take an option the review did not
  recommend, each adding scope: U18 (R2; row V42, and the open V43), U22
  (R6; 0046's record pass 8, and the open V52), U31 (G22; row V46, and the
  open V51) and U32 (G25; row V47, and the open V48).
* **Defects fixed.** (1) The PLAN's LP1–LP5 now test rows LP1–LP5 here,
  each with its outcome. (2) LP4 tests the current and the last instance's
  state, with a plant that drops the last. (3) V15's producer half is a
  case of `TestDialLifecycle` in LV1. (4) The PLAN's repeat-race list holds
  LP1–LP5 and the new timer tests. (5) LV1's entry needs 0046 CS3's step 5
  (`cssatest`, the fake clock). (6) Every follow-up is a row (above, "Follow-ups
  for the next review"). (7) The PLAN's rollback reverts LV2 and LV3 together
  (U36, V50). (8) 0046's CS3 step 9 and row Y6 name the plumbing's public
  `collect` API in the CHANGELOG entry, and Y6's read checks it (0046's
  record pass 8). (9) A.3's note and V45, V46 give the annotation values and
  the generator.
* **Changed.** Frontmatter (`status`, `date`, `consulted`); Context (the
  rulings); grounding (four facts added); sections 2, 3, 5, 6, 7, 8, 9, 10
  and 11 (annotated bullets); the state table (preamble; new rows; cases
  added to V5, V13, V14, V15, V20, V23, V24, V26, V28, V30, V31, V32 and
  V34; U3, U12, Y1 and Y3 annotated); Consequences; Confirmation; A.1, A.3,
  A.4 and A.5; "Landing"; the follow-up list; this amendment; the outline.
* **Unchanged.** Owner rulings U1–U16, and every decided outcome not named
  above.
* **Values this pass chose** (gap fills, not rulings; the owner may change
  them): the 500 ms settle of U23; the lower-case `[0-9a-f]{32}` spelling of
  "32 hex"; an over-long target list audited as a refusal of `*` is (V44);
  the `levelChanges` order of V49.

**Amendment 2026-12-19: record pass 6 (A.4 re-addressed in full).**

The status stays `proposed`. Earlier text is kept, struck or annotated where
it no longer holds; A.4's record pass 5 text is kept whole under its own
heading, marked superseded.

* **Trigger.** Open row V52 and the owner's words of 2026-12-18 and
  2026-12-19 (Context): A.4's contradictions designed out, schema-driven
  and standards-aligned, with as few owner prompts as possible.
* **Rulings.** U41 to U46 (D1 to D6). D4 is not the study's
  recommendation; it adds scope in 0046 (a runtime dependency, X3).
* **Contradictions removed.** Line numbers are this file's before this
  pass (working tree on `a5da3f2`):
  1. `:1169`: "for a refusal, `toSeverity` equals `fromSeverity`", yet
     "both absent … with `targetState`", and a 3010 refusal is both. Removed
     by rule 2: a refusal sets no floor, so it has no `toSeverity` (U43).
  2. `:1154` against `:1165-1177`: A.4 claimed 0046's profile, which can
     state none of its "exactly when" rules (V52, `:948`). Removed: the rules
     are keywords of a 2020-12 document in 0046's dialect (U41).
  3. `:1162`, `:1174`, `:1176`: the 32-hex `pattern`, matched "as if
     wrapped" by 0046's pass 8 (0046 `:704-713`), means a substring match
     to every standard validator (2020-12 core section 6.4). Removed: the
     pattern carries its anchors, `^[0-9a-f]{32}$` (U22 annotated).
  4. `:1167`, `:1169`, `:1171`, `:1173`: presence keyed on an outcome
     (refused, deferred, applied) that the event did not carry, so it was
     inferred from which members were present. Removed: `outcome` (U42).
  5. `:1171-1172` with V18 (`:917`): a deferred dial carries `expiresAt`,
     but the estimate starts at the producer's reply (U33, `:703-705`), a
     deferred target never replies, and every audit is written before its
     relay (`:814-816`). Removed: the audit carries no `expiresAt` (rule 5).
  6. V29 (`:928`) and `:1169`: `toSeverity` "its kept floor" after an
     error reply, which reports no floor (A.2, `:1122`); the member could
     only be filled by copying the first event's floor. Removed: absent
     after an error (item O4).
  7. `:1174` against U20 and V30 (`:929`) and section 9 (`:755-757`): a
     `producer_refused` "exactly with `priorAuditId`", but a refused routine
     send at a log-session open has no audit to name. Removed: variant
     `producer-refused-at-open` (item O5).
  8. `:1168` against V44 (`:940`): `requestedSeverity` "exactly when
     `cause` is `dial`", but a dial whose level is `WARNING` or any other
     string has no severity. Removed: optional in `dial-rejected` (item O10).
  9. `:1166` and `:1175` against V44 (`:940`): `target` ≤ 128 and `reason`
     ≤ 256 "as requested", yet a name over 128 bytes and a `reason` over
     256 are audited. Removed: cut, with `truncated` (V58).
  10. `:1170`: `configuredSeverity` present except for `*` and `unknown`,
      so present for an empty name, a malformed request and an `abandoned`
      event after a `*` refusal (U26), none of which names a target with a
      level. Removed: forbidden in `rejected` and in every follow-up that
      does not establish it.
  11. `:1163` and V47 (`:943`): `shutdown`'s "`toSeverity` (the configured
      level)" read as an equality between two members. Removed: each member
      keeps its own meaning (item O2).
  12. Section 2 (`:426-434`): a configured change for a managed server with
      no running instance had no path, and one for a server with no live log
      session was delivered later but audited like any other. Removed: V55
      (`deferred` with `not_running` or `no_log_session`).
  13. V35 (`:934`) names no cause, while A.4's per-cause rules (`:1163`)
      left `abandoned` with `surface: config` unstated. Removed: V56.
  14. A.3 (`:1149`) had no outcome for a malformed request, which A.4 now
      calls `rejected`; changing A.4 alone would split one vocabulary.
      Removed: `levelChanges` gains `rejected` (V36).
* **Changed.** Frontmatter (`date`, `consulted`); Context (the rulings);
  grounding (five facts); sections 2, 3, 9 and 10 (annotated bullets); the
  state table (preamble; V2, V4, V14, V18, V29, V30, V35, V36, V44, V47,
  V52 and U22 amended; V55 to V58 and U41 to U46 added); Consequences;
  Confirmation; A.3; A.4 (rewritten; the old text kept); "Landing"; "Open
  rows"; the follow-up list; this amendment; the outline.
* **Unchanged.** Owner rulings U1 to U37; every other decided outcome;
  A.1, A.2, A.5.
* **Decided here by standard or by the record's own rules** (not owner
  rulings; the owner may change them): the facet construct and its four
  tags (2020-12 `oneOf` with `const`, OpenAPI's discriminator); `outcome`
  absent on follow-ups and ends (a tagged union keys it on `cause`);
  `expiresAt` removed (an event records the facts known when written); the
  follow-up events' minimal effect members (one fact, one member);
  `truncated` (0046 section 5's structured truncation); `deferred` for a
  configured change that waits (A.4's one definition of `outcome`); the
  `rejected` set (section 7's first check); `levelChanges` sharing A.4's
  vocabulary.
* ~~**Not recorded here.** The owner's rulings on V43, V48 and V51 ("Open
  rows").~~
* **Delta check (2026-12-19), read-only first, then these record fixes**,
  each a dated note in place, inside this pass:
  1. Row V35's "a late event of any cause" let an `abandoned` event follow
     a dashboard `expired` or `shutdown` event, which carries no
     `sessionId`, while actor variant `dashboard-abandoned` requires one and
     item O12 repeats the first event's. `expired` and `shutdown` events are
     never withdrawn or abandoned (no waiter; V48's batch is lost, not
     retried).
  2. Effect variant `abandoned` forbade `truncated`, yet item O12 repeats a
     cut `target` or `reason` and item O11 requires `truncated` to name
     every cut member. The cell is O, and O12 lists `truncated`.
  3. Item O10 and row V57 gave `requestedSeverity` on a rejected dial by
     level name only; a dashboard request sends a number. On the dashboard
     it is present exactly when `minSeverity` is an integer 1–24.
  4. Row V18 kept two unstruck clauses A.4 no longer bears out (a dashboard
     `reason` always present; a deferred target always with `ttlSeconds`);
     each is qualified.
  5. Row V52's plant "the `auditId` pattern written unanchored, so a 33-hex
     value passes": with `maxLength` 32 no instance tells an anchored 32-hex
     pattern from an unanchored one, so the plant is caught by
     `ParseSchema`'s anchoring rule, not by a vector (shown with
     jsonschema-go v0.4.3 on a scratch copy). The PLAN's V52 and U22 rows,
     and 0046's S13 plant, carry the same note.
  6. Row V48 cited 0046's shutdown order as section 9; it is section 12.
  7. In 0046 (its record pass 9, the same check): the catalog dialect
     required `maxLength` on every string, which every `enum` member of
     A.4 (and of 0046's A.8) lacks; the rule now reads "on a string without
     `enum`", as A.8's mapping already writes it.
  8. In the PLAN: row V36's rejected-entry case and plant, which this
     record names, were missing from the map.

  The same check recorded the owner's rulings on V43, V48 and V51 as rows
  U38 to U40, each decided with its test (section 6, section 8, A.3, the
  state table, "Open rows"). Checked and found clean: the facet tables by
  the writer's `check_facets.py` (0 FAIL; a planted overlap caught), the
  full document built from them against the 2020-12 meta-schema and 1,548
  generated vectors with jsonschema-go v0.4.3 in a scratch module (0 FAIL;
  a planted meta-schema breach and an unanchored pattern under `maxLength`
  64 each caught), and the restricted subset (no `$ref`, anchored
  patterns, closed object). Left for the owner, not fixed: item O4 makes
  `toSeverity` and `configuredSeverity` on `producer_refused` present
  together or not at all, keyed on the producer's reply kind, which no tag
  carries; the schema admits one without the other. That is a co-presence
  rule outside rule 1 ("presence keyed only on enum members"); closing it
  needs a tag or a variant split, a design choice. *(Record pass 7,
  2026-12-19: closed by owner ruling U47, a `replyKind` tag.)*

**Amendment 2026-12-19: record pass 7 (`replyKind`, owner ruling U47).**

The status stays `proposed`. Earlier text is kept, struck or annotated in
place; the two replaced effect rows are quoted under the effect table.

* **Trigger.** Item O4, left for the owner by record pass 6's delta check.
* **Ruling.** U47, "Add a replyKind enum member" (Context).
* **Changed.** Frontmatter (`consulted`); Context; A.4 (the pass note, rule
  1, the member table and the root, the effect facet's tags, column and
  four `producer_refused` variants in place of two, "What the tables
  decide", item O4 reduced to its value rules); the state table (preamble;
  V18, V29, V30 and V52 amended; V59 to V62 and U47 added); "Open rows";
  the phase outline; this amendment. In 0046: section 3's tag cap, four to
  five, with row S23 and its record pass 9 list annotated, and its PLAN's
  S23 row; in this record's PLAN: the map, the counts and the stop rules.
* **Unchanged.** Every other owner ruling and decided outcome; A.1, A.2,
  A.3, A.5; the actor and terms facets; items O1 to O3 and O5 to O13.
* **Decided here by the record's own rules** (not owner rulings): the
  variant names; `refusedCode` 3010 in both `floors` variants (section 9
  and A.5 give a mismatched floor 3010, at a log-session open included);
  the producer's code range 3001–3014 kept in both `error` variants; the
  tag cap of five in 0046 (its record pass 9 lists the cap among the
  writer's choices) *(record pass 8, 2026-12-19: ratified by the owner,
  "Keep the cap at 5 (Recommended)", and recorded in 0046's row S23; no
  longer this pass's own choice)*; rows V59, V61 and V62, each filled from the rows and
  rulings it names.
* **Missing-case question, asked once.** Does `replyKind` create a state
  with no row? A reply with floors and no mismatch: V59, no event. A reply
  that is both an error and reports floors, or a result that breaks A.2:
  V60, open. A producer or reader that predates `replyKind`: V61, none can.
  The dashboard's rendering of each variant: V62, its own call's error and
  0046 section 11's rules; no per-variant renderer.
* **Checked, on a scratch copy** (the delta check's tools, copied and
  extended with `replyKind` and a tag-cap check): the document from the
  edited tables against the 2020-12 meta-schema, valid; 3,042 generated
  vectors through jsonschema-go v0.4.3, 0 FAIL (51 live combinations); the
  facet checks (disjoint, covering, live, 29 scenarios), 0 FAIL at a cap of
  five and one FAIL at four; the record pass 6 document accepting both O4
  plants; four planted copies of the edited document each failing the
  vectors (V52).

**Amendment 2026-12-19: record pass 8 (`malformed`, owner ruling U48; the
tag cap ratified).**

The status stays `proposed`. Earlier text is kept, struck or annotated in
place.

* **Trigger.** Row V60, left open by record pass 7; and record pass 7's
  raise of 0046's tag cap, a writer's choice.
* **Rulings.** U48, "Add replyKind malformed"; and, in 0046, "Keep the cap
  at 5 (Recommended)" (both quoted in Context).
* **Changed.** Frontmatter (`consulted`); Context; section 9 (the
  producer-refusal bullet); A.1 and A.3 (a pointer to V63 each); A.4 (the
  pass note, rule 1, the member table and the root, the variant count,
  the notation, the effect facet's two `malformed` rows and their note,
  record pass 7's cap note annotated, "What the tables decide", item O4);
  the state table (preamble; V18, V29, V30, V52, V60, V61 and V62 amended,
  V60 decided; U47 annotated; U48, V63, V64 and V65 added); "Open rows";
  record pass 7's amendment (the cap annotated); the phase outline; this
  amendment. In 0046: section 3's cap note, row S23, the record pass 9
  list and the record pass 7 bullet name the owner's ratification; in its
  PLAN, the S23 row. In this record's PLAN: the map, the counts, the stop
  rules, LV1's entry, step 3 and step 5, LV2's rows.
* **Unchanged.** Every other owner ruling and decided outcome; A.2 and A.5;
  the actor and terms facets; items O1 to O3 and O5 to O13; the other
  thirteen effect variants.
* **Decided here by the record's own rules** (not owner rulings): the two
  variant names; row V60's classification, its order (W1, then
  both-or-neither, then each member's form) and its members (no floor,
  `priorAuditId` as the pair's), from 0046 section 6, W1 and A.5, JSON-RPC
  2.0 sections 5 and 5.1, A.2, rule 2 and item O5; the session kept, from
  U20, LP2, LP3, V29 and V34; rows V64 and V65, each filled from the rows
  it names. Reading 0046's W1 and `RejectUnknownMembers` against V60's
  condition moved one of its four examples, floor members in an error's
  `data`, to row V24 (a frame W1 closes); the condition carries a dated
  note.
* ~~**Left for the owner.** V63, the code (Open rows).~~ *(Record pass 9: ruled, U49.)*
* **Missing-case question, asked once.** Does `malformed` leave a state
  with no row? The dashboard's text for it: V62, amended (the call's code
  from V63; no floor shown; no renderer of its own). Metric label
  cardinality: V65, none, because an event labels no series. A producer
  that sends malformed replies repeatedly: V64, one event per request or
  open, no retry, no reconnect, no quarantine. An error with a code outside
  A.5, a response with neither member, and a result whose floor is not an
  integer: inside V60's classification, `malformed`. The code itself: V63,
  open.
* **Checked, on a scratch copy** (record pass 7's tools, copied and
  extended with `malformed`, a `V63` cell filled per option, the malformed
  vectors and plants, and a reference model of V60's classification): for
  each of V63's three options, the document from the edited tables valid
  against the 2020-12 meta-schema and its generated vectors through
  jsonschema-go v0.4.3 with 0 FAIL (3,816, 3,816 and 3,810; 54 live
  combinations); the facet checks (disjoint, covering, live, 35 scenarios)
  0 FAIL at a cap of five, the effect facet still five tags, and one FAIL
  at four; a planted overlap of the two malformed variants caught (5 FAIL
  lines); the malformed plants of V52 caught; the record pass 7 document
  refusing the malformed controls; the classification model's 23 cases
  passing, and its plants caught (a reply with both members labelled
  `error`, 2 FAIL lines; no range check, 2; no W1, 4); 117 decided rows
  each mapped once in the PLAN.

**Amendment 2026-12-19: record pass 9 (V63, owner ruling U49).**

The status stays `proposed`. Earlier text is kept, struck or annotated in
place.

* **Trigger.** Row V63, left open by record pass 8.
* **Ruling.** U49, "3010 unavailable (Recommended)" (Context).
* **Changed.** Frontmatter (`consulted`); Context; section 9 (the record
  pass 8 bullet); A.1 and A.3 (the pointers resolved); A.4 (the pass note,
  the notation, the two malformed variants' `refusedCode` cell, the note
  under the effect facet, the `refusedCode` member row); A.5 (3010); the
  state table (preamble; V60, V62 and U48 annotated; V63 decided; U49
  added); "Open rows"; the phase outline; this amendment. In 0046: A.5's
  3010 and a bullet in its More Information. In this record's PLAN: the map
  (V63 and U49 added), the counts, the stop rules struck.
* **Unchanged.** Every other owner ruling and decided outcome; A.2; the
  actor and terms facets; the effect facet's tags and variants (only the
  two malformed variants' `refusedCode` cell moves from open to
  `R 3010–3010`).
* **Decided here by the record's own rules** (not owner rulings): none.
* **Missing-case question, asked once.** Does 3010 leave a state with no
  row? A caller cannot tell a malformed reply from a mismatched floor or a
  lost relay by the code: the owner accepted that with the option, and the
  audit's `replyKind` tells them apart (rows V60, V63). The dashboard's text
  and the entry's `outcome` follow the code (V62, V63); a repeated
  malformed producer (V64) gives 3010 each time and nothing else changes.
  No further case arises.
* **Checked, on a scratch copy** (record pass 8's tools, copied; the V63
  cell now written in the table, so the generator needs no option): the
  document from the edited tables valid against the 2020-12 meta-schema and
  its generated vectors through jsonschema-go v0.4.3 with 0 FAIL; the facet
  checks 0 FAIL at a cap of five and one FAIL at four; the malformed plants
  caught, `refusedCode` dropped from `required` (2 FAIL lines) and a
  malformed event with another code refused; the classification model's 23
  cases and its three plants; 119 decided rows each mapped once in the PLAN;
  0 open rows. A copy of record pass 8's document with the V63 cell left
  open fails the generator (exit 1).

**Amendment 2026-12-20: record pass 10 (MCP 2026-07-28, SEP-2575).**

The status stays `accepted`: no row is open and no owner ruling changes.
Earlier text is kept; nothing in it is superseded, so nothing is struck.

* **Trigger.** 0046's CS0 finding 4 (2026-12-20): MCP 2026-07-28 removes
  `logging/setLevel` and sets the level per request through `_meta`
  `io.modelcontextprotocol/logLevel`. The owner's ruling: "Record pass now,
  in parallel" (Context).
* **Read.** The published 2026-07-28 changelog, SEP-2575, the 2026-07-28 and
  2025-11-25 logging pages (URLs in the grounding added in record pass 10,
  read 2026-12-20); go-sdk v1.6.1 and v1.8.0 `mcp/server.go` and
  `mcp/client.go` in the module cache; this repository's `cmd/`,
  `internal/` and `fleet/`; 0046's section 6, section 14 and row L13, and
  0046's PLAN, Phase CS5.
* **Where this record names a set-level call.** Every one is CSSA's
  `cssa.logs.setLevel` (collector to producer, log session only) or
  `cssa.control.setLevel` (control session to collector): Context (what
  0046 keeps; the restore ruling U8); section 9 (the relay, the sends at a
  log-session open, the refusal and failure paths); A.1; A.2; rows V13,
  V24, V29, V30, V59 to V64, LP1, LP2, U8 and Y3; and in the PLAN, LV1's
  steps 4 and 5 and their map rows. The producer reply kinds (`replyKind`
  `floors`, `error`, `malformed`) classify CSSA replies, and the audit
  causes (`relay_failed`, `producer_refused`) name CSSA relays. None
  assumes MCP's `logging/setLevel` or `notifications/message`.
* **Added.** Rows SL1 to SL7 (state table), each decided from earlier rows
  and rulings; the grounding added in record pass 10; a note in section 9.
* **Changed.** Frontmatter (`consulted`); Context; section 9 (the note);
  the state table (preamble; SL1 to SL7 added); Confirmation; "Open rows";
  the phase outline; this amendment. In this record's PLAN: an amendment,
  the map (SL1 to SL7), LV0's re-ground list, LV1's and LV2's rows, and
  LV2's steps (its files already hold `internal/loglevel/**`, where the new
  test lives).
  0046 is not edited by this pass (its own annotation pass runs in
  parallel); the note this pass proposes for 0046 goes to the coordinator.
* **Unchanged.** Every owner ruling and decided outcome; A.1 to A.5; the
  dial's design.
* **Decided here by the record's own rules** (not owner rulings): SL1 to
  SL7. Each rests on rules already decided: CSSA carries the dial (section
  9, A.2, 0046 section 6), sub-server logs travel only on the CSSA log
  channel (0046 Q10, L13), MagicTools' client has no `notifications/message`
  handler after S4 (0046 section 14; go-mcp-lib FA14, FA44), the surfaces
  are three (section 1), and A.4 changes only additively (U46).
* **Deeper change.** None is needed. The dial's design does not depend on
  MCP's logging feature, so neither SEP-2575's removal of
  `logging/setLevel` nor SEP-2577's deprecation of Logging reaches it.
  0046 already chose CSSA over MCP logging for that reason (0046 Q10,
  SEP-2577).
* **Missing-case question, asked once.** Does the revision leave a state
  with no row? Considered and found covered: MagicTools' own MCP server
  negotiating 2026-07-28 with an IDE after S4 (SL6; the tools' results are
  ordinary tool results, A.3 unchanged); a producer still on go-sdk v1.6.1
  beside go-sdk v1.8.0 ones (SL3); HFSC's use of `notifications/message`
  for `HFSC_STREAM` frames, which 2026-07-28 also forbids without the key,
  is 0044's and 0046's (0046 section 14, "After S4"; go-mcp-lib 0016,
  "HFSC today and the resource-link alternative"), not a state of the dial.
* **Checked, on a scratch copy:** `python3 scripts/check_records.py
  --check-all` and markdownlint over this record and its PLAN (results in
  the PLAN's amendment).

**Phase outline the PLAN will take** (noted, not written: the PLAN follows
this record's and 0046's acceptance). Phase names are this record's own,
`LV0` to `LV3`, placed against 0046's `CS` phases and 0044's `P` phases.
*Record pass 3:* every phase follows K4 for hosts, and LV2 and LV3 follow K3:

1. **LV0**, with 0046's CS0 and beside 0044's P0: re-ground every cited line
   at the PLAN's HEAD; row Y1's read of 0046; whether 0050-REPORT's removal
   has landed (Y2).
2. **LV1**, inside 0046's CS3, so after 0044's PS and before 0046's tag
   (`fleet/v0.4.0` after 0044's P5 and its `fleet/v0.3.0`, or `fleet/v0.3.0`
   before it; 0046 row Y6): the A.1, A.2 and A.4 DTOs under 0046's golden
   test, and the producer's `cssa.logs.setLevel` handling. Rows V13, V14
   (producer half), V19, V33 (producer half), Y3.
3. **LV2**, inside 0046's CS5, after S4 (~~beside or after 0044's P6~~
   *record pass 3:* after the one S4 change that carries 0044's P6, and
   after 0046's CS4, 0046 K1; beside
   its P7; *record pass 4, 2026-12-15:* 0044's P7 was dropped on
   2026-12-15, 0044 row G2, so nothing of 0044 sits beside LV2; the owner's
   order in 0044's More Information governs): the collector's dial function and table, the per-target lock,
   the audit and its durability, the relay, configured-change detection and
   the legacy restart. Rows V1–V5, V10, V14–V35, V37; *record pass 3:* K3.
4. **LV3**, inside 0046's CS5: `analyze_system_logs`' `setLevel`,
   `update_config`'s level keys~~, and the dashboard dial over the control
   session~~. Rows V6–V9, V11, V12, V36, Y2. *Amendment 2026-12-30 (0063
   O17):* the dashboard dial's view moves to 0063's redesign.

*Record pass 5, 2026-12-18:* the PLAN, not this outline, places the new
rows: LV1 gains LP1–LP5, V15's producer half, U21 and U22, with V52 open;
LV2 gains V41, V42, V47, V49 and the cases of record pass 5, with V43 and
V48 open; LV3 gains V44, V45, V46 and V50, with V51 open; LV2 and LV3 reach
`main` in one push (U36). *Record pass 6, 2026-12-19:* LV1 gains V52, U41,
U44 and U46; LV2 gains V55 to V58, U42, U43 and U45, with V57's and V58's
`levelChanges` cases in LV3. *Delta check, 2026-12-19:* LV2 gains V43, V48,
U38 and U39, and `internal/client/lifecycle.go`; LV3 gains V51 and U40, and
waits for the `fleet/presentation` record. *Record pass 7, 2026-12-19:*
LV2 gains U47, V59, V61 and V62, with V60 open; V52's new vectors are LV1's.
*Record pass 8, 2026-12-19:* LV2 gains V60, U48 and V64; LV1 gains V65 and
V60's LP2 case; ~~V63 is open and stops LV1's step 3 and LV2's relay-reply
step.~~ *Record pass 9, 2026-12-19:* LV2 gains V63 and U49, and V63 stops
nothing: no row is open. *Record pass 10, 2026-12-20:* LV0 re-reads the
grounding added in record pass 10; LV2 gains SL1 to SL7 (SL3's vector case
runs in LV1 with V52's); no row is open.

~~Native runs of these tests ride 0046's CS6 and 0044's P8.~~ *Record pass
3 (K4):* native runs happen in each phase that adds `_windows.go` code,
before its push. Each phase's exit:
no blocker, every decided row it owns tested, every plant caught in a scratch
copy.

**PLAN.** A PLAN is not part of this record. It follows once this record and
0046 are accepted, starting with LV0.

*Accepted 2026-12-19 (owner: "Accept 0047; re-accept 0046 (Recommended)"), at record pass 9: 121 rows, 119 decided, 2 out of scope, 0 open.*

*Record pass 10, 2026-12-20: rows SL1 to SL7 added, each decided from earlier rows and rulings; 128 rows, 126 decided, 2 out of scope, 0 open; status still `accepted`.*

*LV0 re-ground, 2026-12-22:* PLAN Phase LV0's read of the cited lines at the PLAN's HEAD (`reground.json`, the moved and changed entries). The moved citations are corrected in place: `internal/client/lifecycle.go` 767-779 is now 772-784 (the "(G) Legacy spawn level" row); `internal/client/lifecycle.go` 776 is now 781 (the "Readers of the in-memory sub-server level" row, the citation at the spawn in section 2, and row V43's body); go-mcp-lib `go.mod` 6 is now 8 under v0.1.0 (the "`jsonschema-go` in the graph" row). Two findings were ruled on by the owner, 2026-12-22, quoted: "One dated MADR note (Recommended)". F1: `fleet/go.mod:12` is now `:7`, and `jsonschema-go` is a direct requirement there, not indirect; this is the end state row U44 intended (direct since CS1), and the grounding row above is annotated. F2: row V65's "section 6's Manifests" is 0046 section 11 (0046 MADR, line ~2030); the content still supports the row, and the citation is annotated. No decided row was rewritten. Re-acceptance of this record rides the next approval; status stays `accepted` until then.

*Re-accepted 2026-12-22 (owner: "Re-accept now (Recommended)"): the re-acceptance of LV0's note above, the dated "LV0 re-ground, 2026-12-22" entry with the F1 and F2 corrections, is recorded; no row's outcome changes and status stays `accepted`.*

*Record pass 11, 2026-12-22 (0046's record pass 25).* The owner ruled on 0046's CS2 part (a) pass 3, verbatim, "Floor
in logs.Handler": 0046's pressure floor is applied in `logs.Handler`, where records are made, so a floored record takes
no `seq`. 0046 row P9 puts the floor in force in `logs.Handler`, read from an engine-held `core.AdmissionFloor`, with
no public signature change. Row P10 moves into 0046's CS2 the part of this record's U13 rule that needs no dial: the
quieter of a level floor and the pressure floor, with the handler's own `Level` as the level floor. This record's
LV1 keeps the configured floor from `LogExportOptions.InitialFloor`, the dial, `cssa.logs.setLevel` and its replies'
`admissionFloor`, the TTL, and `TestPressureComposesWithDial`. LV1 writes the configured floor and the dial into the
same `core.AdmissionFloor`. Section 8's "Pressure" bullet gains a dated note, and the PLAN's LV1 steps 1 and 4 and its
Files are annotated. No row is added and no row's outcome changes: 128 rows, 126 decided, 2 out of scope, 0 open.
Status stays `accepted`. Re-acceptance rides 0046's record pass 25 approval.

*Record pass 12, 2026-12-27 (the PLAN's LV1 pass 1, deviation 1).* The owner ruled, verbatim, "Write both now": A.4's
constructors are built now, before CSSA's tag, over 0046 CS1's `ControlAudit`, one per live variant combination. Row
U50 records the ruling and settles the count with evidence: the committed document has 41 live combinations; the 45 in
`TestControlAuditSchemaVectors`' log counts valid vectors (41 minimal instances and 4 `tag-outside` vectors that land in
a sibling combination); record pass 8's 54 counted that pass's drafts with tools not kept. Section 10's audit bullet and
the landing paragraph gain dated notes; the PLAN's LV1 step 3 is annotated (the pointer form struck). One row added:
129 rows, 127 decided, 2 out of scope, 0 open. Status stays `accepted`; re-acceptance rides the owner's ruling quoted
here.

*Record pass 13, 2026-12-27 (the PLAN's "Phase LV1, pass 2", its stop).* U50's constructors could not be built over
CS1's `ControlAudit`: its seven `omitempty` integer members are written as 0 when unset under encoding/json/v2, which
A.4's minimums refuse. The owner ruled, verbatim, "Pointer members + omitzero" (that pass's option (b)), and authorized
the pass that builds it, "CS3 pass 4 (Recommended)". Row U50 gains a dated amendment: `ControlAudit`'s fifteen optional
members are pointers tagged `omitzero` (`truncated` a slice tagged `omitzero`), a constructor takes a value for each
member its combination requires and the member's pointer for each optional one, nil absent; "its fields unchanged"
and "Step 3's pointer form is not built" are struck. 0046's row S8 carries the type rule and its test
(`TestControlAuditOptionalMembers`). The PLAN's LV1 step 3 is annotated (the pointer form restored). No row is added
and no row's outcome other than U50's changes: 129 rows, 127 decided, 2 out of scope, 0 open. Status stays
`accepted`; re-acceptance rides the owner's ruling quoted here.

**Note, 2026-12-30 (record 0063; a dated note, not a re-decision).** The owner ruled on 2026-12-30 that dashboards are
refactored to read CSSA telemetry channels directly, with no backwards compatibility for dashboards, that the UDP
dashboard stack goes, and that CSSA may gain a native dashboard channel
([0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md),
`proposed`, open rows O1 to O11). For this record:

* **LV2** writes no dashboard file; its rows are unchanged. Its place after CS4 and inside CS5 may move if 0063 O7
  moves the dashboard rewrite.
* **LV3**'s dashboard dial is unchanged in behaviour (section 4; 0063 DB10). The PLAN's shared-file line "LV3 rebases
  onto CS4's tree, without HFSC cards and on the read API" reads as "onto the refactored dashboard", with no old view
  kept to host the dial (0063 DB8).
* **Rows that assume today's wire**: section 4 and Appendix A.1 (`cssa.control.setLevel` over a control session), U2
  (the dashboard process alone holds the control credential) and V1. None assumes UDP. If 0063's native dashboard
  channel (O8 to O10) carries the dial, these are re-read then.

No row's outcome changes; the status stays `accepted`.

**Amendment, 2026-12-30 (record 0063, record pass 5; the owner's ruling on 0063 row O17, verbatim: "Move the UI to the
redesign (Recommended)").** The owner's dashboard direction of 2026-12-30 (quoted in 0063's Context) makes the
dashboard redesign a separate effort that starts after 0046's CS5 and the CSSA channels (0063 O15). For this record:

* **Row Y3** is amended in place: the dashboard dial's view lands in 0063's redesign
  ([0063-PLAN-redesign-the-dashboards-on-cssa-channels.md](0063-PLAN-redesign-the-dashboards-on-cssa-channels.md),
  phase RD4), not in CS5. Every other part Y3 names lands in CS5 as before.
* **Section 4** is unchanged: the dial's behaviour, its limits, and U2's rule that the dashboard process alone holds
  the control credential. The redesign builds the view to it, over LV1's control client (LP5); its test is 0063's
  `TestDashboardLevelDial`.
* **LV2** is unchanged: the dial function handles a control session's `cssa.control.setLevel`, and V1 to V3 are tested
  from a control session there. **LV3** keeps the two agent tools; its dashboard step and dashboard files move out.
  LV2 and LV3 still reach `main` in one push (U36).
* Cost, accepted by the ruling: no dashboard dial exists from CS5 until the redesign lands. The agent tools set levels
  in that time.
* The phase outline's LV3 item is annotated. No row is added; no outcome other than Y3's landing place changes. The
  status stays `accepted`; re-acceptance rides the owner's ruling quoted here.
