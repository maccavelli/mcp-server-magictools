---
status: in-progress
date: 2026-12-31
associated-madr: "0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md"
---

# Implement: move MagicTools' MCP runtime onto go-mcp-lib

Associated MADR: [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md)
(~~`proposed`~~ `accepted`, 2026-12-30; ~~`proposed` again in record pass 6~~ `accepted` again, 2026-12-31, record pass 7; ~~`proposed` again, 2026-12-31, record pass 8, while R44 is open~~ `accepted` again, 2026-12-31, record pass 9). Row IDs are that record's. 0044's P6 is cited, not copied. Its steps stay in
[0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md).

Nothing here runs until the MADR is `accepted` and the owner says `proceed` or `do phase N`. Row W1 is ruled (2026-12-17, option 1): this change does not edit the publish pin.
Phases S1 to S4 are one change. They are not separately releasable. Phase S0 is read-only and may run before that.

**Record pass 2, 2026-12-18.** Follows the MADR's record pass 2: row R6 is re-decided by the owner, verbatim "Amend
R6 to use transport.IO (Recommended)". Children stay started by the host and their filtered, firewalled stdout goes
to `transport.IO`; R6's stop is gone. `transport.StdioWithLimits` exists on go-mcp-lib's `main` `ee7a367` (untagged).
Replaced text is struck through, not deleted. The status stays `proposed`.

**Record pass 3, 2026-12-30.** Follows the MADR's record pass 3: row R14 is re-decided by the owner, verbatim
"v0.3.0 (Recommended)". The code phases (S1 to S3) wait for go-mcp-lib `v0.3.0` to be tagged and pushed (G3), and
this change gains a `fleet/go.mod` bump to `v0.3.0` and a fleet tag cut after it (Phase S2, steps 1a and 5). Rows R16
to R19 are proposed and open; no step builds them until they are ruled. The landing order is recorded in
Prerequisites (G6). Replaced text is struck through. The status stays `proposed`.

**Record pass 4, 2026-12-30.** Follows the MADR's record pass 4: the owner ruled R16 to R19 and the record review's
cases C53-1 to C53-9 (rows R20 to R27; R7, R9 and R14 amended). Rows R28 (the stdio wire tap under `StdioStreams`) and
R29 (how much of 0046 CS4 moves into S4) are open; no step builds them until they are ruled (G7). G3 now also needs
go-mcp-lib's 0036 inside `v0.3.0`. Phase S0 gains the checks the new rows name; Phase S1 gains their tests and ports;
the Row-to-test map below lists one test per decided row. Replaced text is struck through. The status stays
`proposed`.

**Record pass 5, 2026-12-30.** Follows the MADR's record pass 5: R28, verbatim "Drop the stdio tap", and R29, verbatim
"Minimum engine; delete GlobalLogBuffer (Recommended)". The MADR is `accepted`. This PLAN stays `proposed`: the owner
has not approved its execution, and the code phases wait for go-mcp-lib `v0.3.0` with 0036 inside (G3).

**Record pass 6, 2026-12-31.** Follows the MADR's record pass 6, on Phase S0 pass 1's findings: C2, verbatim "Ship
v0.3.0, accessor in v0.3.1 (Recommended)" (R30); C1, verbatim "Widen R24, port all 3 in S4" (R31, R24 widened); the
four open cases, verbatim "Record pass: 4 new rows (Recommended)" (R32 to R35). A new prerequisite, G8 (go-mcp-lib
~~`v0.3.1`~~ `v0.4.0`, record pass 7), gates only the steps that read a peer's JSON-RPC code. S1 gains R30, R31 and R33 to R35, the three ports
and S0's R25 reading. R32 is open, so the MADR is `proposed` again and G1 and G7 wait on its ruling. The PLAN stays
`in-progress`.

**Record pass 7, 2026-12-31.** Follows the MADR's record pass 7: R32, verbatim "Serve both eras (Recommended)", with
rows R36 (every relayed request gets a reply) and R37 (an SSE failure keeps the proxy's exit) added for it; the owner's
eight rulings on R31's error classes, one by one (`mcp.ErrOverload` moves to `SERVER_UNAVAILABLE`; a caller's cancel is
no learning sample, row R38; `EPIPE` moves to the taxonomy's `PipeError`). go-mcp-lib's accessor is `v0.4.0`'s
`mcp.WireCode(err error) (code int64, ok bool)`, with exported code constants (go-mcp-lib
`0037-MADR-add-a-json-rpc-error-code-accessor.md`), so every non-verbatim `v0.3.1` here is struck and reads `v0.4.0`.
The MADR is `accepted`; G1 and G7 are met. S1 gains R32's and R36 to R38's tests and ports. The PLAN stays
`in-progress`; G3 and G8 are not met.

**Record pass 8, 2026-12-31.** Follows the MADR's record pass 8: R37, verbatim "Reply, keep the proxy running" (the
SSE failure exception is rejected: each request pending on a failed stream gets a -32603 reply and the proxy keeps
serving), and R38's reach, verbatim "Keep as recorded (Recommended)". Rows R39 to R43 (the pending table, a late
reply, a failed stream's notifications, the upstream's recovery, two streams failing at once) are decided and mapped
to S1; R44 (a modern `subscriptions/listen` under the 10 min request timeout) is open, so the MADR is `proposed` and
G1 and G7 wait on its ruling. The PLAN stays `in-progress`; G3 and G8 are not met.

**Record pass 9, 2026-12-31.** Follows the MADR's record pass 9: R44, verbatim "No timeout for listens (Recommended)".
A modern `subscriptions/listen` is posted through a second `http.Client` with no overall `Timeout`; every other
request keeps 10 min. The MADR is `accepted`; G1 and G7 are met. S1 gains R44's two tests, port step and plants.
The PLAN stays `in-progress`; G3 and G8 are not met.

## Goal

- No root Go file imports `github.com/modelcontextprotocol/go-sdk` or `github.com/maccavelli/mcplib` (R1, R2).
- The root `go.mod` requires the published fleet tag and replaces it with `./fleet`, and requires the same go-mcp-lib tag `fleet/go.mod` requires (R3, R14). *(Record pass 3, 2026-12-30: that tag is `v0.3.0`; `fleet/go.mod` moves to it in this change, and the fleet tag is cut after that move.)*
- go-sdk stays indirect through that tag (R4).
- The log filter and the JSON-RPC firewall still drop a non-JSON child line (R6).
- ~~Recall,~~ The log buffer, stdio mode and the optional-field predicate no longer use mcplib (R7 to R11). *(2026-12-23: Recall struck; R8 is out of scope by the owner's ruling "Keep mcplib's RecallClient, drop R8 (Recommended)", Deviation 1, so Recall keeps mcplib's client.)*
- 0044's P6 has landed in the same change, including the one deletion of `LoggingMessageHandler` (R5).
- 0048's `root-not-requiring-fleet` case asserts R3, and F5's release check exists.
- *Record pass 6, 2026-12-31:* no root file classifies an error by its message, and a peer's JSON-RPC code is read through go-mcp-lib ~~`v0.3.1`'s accessor~~ `v0.4.0`'s `mcp.WireCode` *(record pass 7)* (R24, R30, R31).
- *Record pass 7, 2026-12-31:* the stdio proxy serves IDE clients of both protocol eras and answers every request it relays (R32, R36, R37); a caller's cancel writes no tool-error class and is no learning sample (R38).
- *Record pass 8, 2026-12-31:* a failed SSE stream is answered with one -32603 per pending request and the proxy keeps serving, with no duplicate or late reply reaching the IDE (R37, R39 to R43).

## Scope

In scope: the root module's MCP runtime, `go.mod`, `go.sum`, the boundary case B3, the release check, and the files 0044's P6 already names, executed here in 0044's order. *Record pass 4, 2026-12-30:* also the service-mode HTTP muxes and `proxy.go` (R20), the initialized hook's body (R21), the deletion of `McpLogHandler`'s client routing (R22), `DecoderConnection` and its repairs and traces (R23, R26), error classification in `internal/client` (R24), `connector.go`'s close bound (R25), the boot list-changed signal (R27), and MagicTools' in-process CSSA engine with `logs.Handler` and `get_internal_logs` through `cssamcp` (R18). *Record pass 3, 2026-12-30 (R14):* also `fleet/go.mod` and `fleet/go.sum` (go-mcp-lib `v0.2.0` to `v0.3.0`, go-sdk `v1.8.0` to `v1.9.1` indirect), the `fleet/CHANGELOG.md` entry for that bump, and the fleet tag cut after it (its version follows the fleet CHANGELOG, 0044 F6 and 0046 Y6 and K6; the tag needs the owner's word in that turn). *Record pass 6, 2026-12-31:* also `internal/intelligence/self_correct.go`, `internal/prompt_registry/cache.go` and `internal/telemetry/error_taxonomy.go` with the producers R31's sentinels wrap (R31), the peer-code reads at `internal/client/lifecycle.go:339` (R30), `align_tools`' cache store (`internal/handler/align_tools_helpers.go:305-315`, R34), the muxes' `Limits` (R33), and `connector.go`'s close timers with `ping_restart_test.go:289-309` (R25). The go-mcp-lib move is to ~~`v0.3.1`~~ `v0.4.0` *(record pass 7)* at the commit (R30), in `fleet/go.mod` and the root alike. ~~`proxy.go`'s handling of a modern-era client waits on R32.~~ *Record pass 7, 2026-12-31:* also `cmd/mcp-server-magictools/proxy.go`'s relay for both protocol eras and its replies to failed requests (R32, R36; ~~R37 keeps its SSE failure path~~ *record pass 8:* R37's failed streams answered, with the pending table and recovery of R39 to R43), and `internal/handler/proxy_dispatch_helpers.go`'s `dispatchFailurePersist`, which skips `RecordToolError` on a caller's cancel (R38).

Out of scope:

- 0044's PS and P1 to P5, and the go-mcp-lib records that cut ~~`v0.2.0`~~ *(record pass 3)* `v0.2.0` and `v0.3.0` (go-mcp-lib's 0029 and 0035, among others). This repository does not edit go-mcp-lib.
- *Record pass 3:* rows R16 to R19 until the owner rules them. A ruling adds their steps by amendment. *(Record pass 4, 2026-12-30: R16 to R19 are ruled and their steps added; R28 and R29 are out until ruled.)*
- 0046's CS0 to CS6, except that this change must leave `diagnostic_handlers.go` in the state 0046's CS4 expects to rebase onto: ~~`fleet/diagnostics.RegisterTool`, not `cssamcp`~~ *(record pass 4, R18:* `cssamcp.RegisterInternalLogsTool` over MagicTools' in-process engine; 0046 CS4 rebases onto that, and what else of CS4 moves here is R29). *(Record pass 5: R29 moves only `analyze_system_logs`' read through that engine.)*
- 0047, 0025, 0049, 0050, and duckduckgo.
- *Record pass 6, 2026-12-31:* go-mcp-lib's record and release for the ~~`v0.3.1`~~ `v0.4.0` *(record pass 7: go-mcp-lib `0037-MADR-add-a-json-rpc-error-code-accessor.md`)* accessor (R30). This repository does not write it.
- *Record pass 7, 2026-12-31:* 0057's learning event recorder, which is 0057's to build; this change only makes `ClassifyError` return the empty class for a caller's cancel, which that recorder skips (R38, 0057 D8).
- The `publish` job. W1 is ruled: S0 records the pin, and no phase edits it. The publisher change is [0055-PLAN-adopt-go-selfupdate-lib-release-pipeline.md](0055-PLAN-adopt-go-selfupdate-lib-release-pipeline.md), not this change. 0054 is superseded.

## Grounding Reference

Drafted on 2026-12-17 against this repository at `753abd4` and go-mcp-lib at `573ac17`. The MADR's grounding table is the citation list. Phase S0 re-reads every cited line and re-counts the import files. A moved line is annotated in the execution record. A changed fact that contradicts a decided row stops the phase.

Facts this PLAN rests on, read at `753abd4`:

- 38 production and 54 test Go files import go-sdk. 7 production and 2 test Go files import mcplib.
- `cmd/mcp-server-magictools/main.go:407` builds a go-sdk server. `internal/client/lifecycle.go:311-330` builds the firewall and `DecoderTransport`. `internal/client/lifecycle.go:292-308` is the log handler 0044 K1 deletes once.
- `transport.Command` at go-mcp-lib `573ac17` takes `*exec.Cmd` and `*Limits` (`transport/transport.go:95`). `transport.Stdio` exists (`:25`). `StdioWithLimits` does not. *Record pass 2, 2026-12-18:* at go-mcp-lib's `main` `ee7a367` (in no tag) `StdioWithLimits` exists (`:33`); `transport.IO(reader, writer, *Limits)` exists there (`:71`), at `573ac17` (`:59`) and at `v0.1.0` (`:46`).
- *Record pass 2:* the host starts each child itself (`internal/client/lifecycle.go:540-578`) and wraps its stdout with the log filter and the firewall (`:311-316`).
- `fleet/go.mod` requires go-mcp-lib `v0.1.0`. `v0.2.0` is not tagged. *(Record pass 3, 2026-12-30, at `0b8e7c0`: `fleet/go.mod` requires `v0.2.0` (`:8`) and go-sdk `v1.8.0` indirect (`:20`); go-mcp-lib's tags are `v0.1.0`, `v0.2.0` and `v0.2.1`; `v0.3.0` is not tagged.)*
- `scripts/fleet_boundary_check.py:183-194` is the case this change amends.
- `.github/workflows/ci.yml:530` is the pin row W1 asks about.

## Prerequisites

| ID | Prerequisite | Needed before | State at drafting |
| :--- | :--- | :--- | :--- |
| G1 | This MADR `accepted`, and this PLAN approved | S1 | ~~not yet. W1 is ruled. *Record pass 5:* the MADR is `accepted`; this PLAN is not approved~~ *2026-12-31:* met. The owner, verbatim: "s4 plan approved". *Record pass 6, 2026-12-31:* the PLAN's approval stands; the MADR is `proposed` again while R32 is open (G7). *Record pass 7, 2026-12-31:* met. The MADR is `accepted` again; the approval stands. *Record pass 8, 2026-12-31:* not met. The approval stands; the MADR is `proposed` while R44 is open (G7) *Record pass 9, 2026-12-31:* met. The MADR is `accepted`; the approval stands |
| G2 | The owner says `proceed` or `do phase S0` | S0 | ~~not yet~~ *2026-12-31:* met. The owner, verbatim: "Proceed" |
| G3 | ~~0044's P5 has landed, `fleet/go.mod` requires the go-mcp-lib tag that carries 0024 and 0025, and that tag is pushed (0044 F7, G8; MADR R14)~~ *Record pass 3, 2026-12-30 (R14, "v0.3.0 (Recommended)"):* go-mcp-lib `v0.3.0` tagged and pushed, after go-mcp-lib's `0035-MADR-add-a-root-licence.md` and its `0029-PLAN-fix-stream-large-frame-throughput-and-bounded-session-close.md` Phases 4 and 5 | S1 | ~~not met. 0024 and 0025 are `accepted` and untagged~~ *Record pass 3:* not met. `v0.2.0` and `v0.2.1` are tagged (0044 P5's gate is met: `fleet/go.mod` requires `v0.2.0`); `v0.3.0` is not; 0029's PLAN is `in-progress` with no Phase 4 or 5 pass, and 0035's PLAN is `in-progress`. *Record pass 4, 2026-12-30 (R14, "New record, inside v0.3.0 (Recommended)"):* `v0.3.0` must also carry go-mcp-lib's `0036-MADR-add-stdio-streams-initialized-hook-and-notify-tools-changed.md` (`transport.StdioStreams`, `ServerOptions.Initialized`, `Server.NotifyToolsChanged`); by its row X7, 0029 Phase 4 finishes, 0036 builds, 0029 Phase 4's API check, CHANGELOG and release preparation re-run, then 0029 Phase 5 tags. Not met: 0036 is `proposed`, in go-mcp-lib's working tree |
| G4 | 0044's PLAN is `accepted` | S3, which runs P6 | met |
| G5 | 0049's build, for a Windows primary-bind test that does not skip | such a test, if S3 adds one | 0049's execution record is "Not started". Tests skip, naming 0049 (R13) |
| G6 | *Record pass 3, 2026-12-30.* The landing order: 0057's Phase 3 on `main`, then [0062-PLAN-remove-recall-from-magictools.md](0062-PLAN-remove-recall-from-magictools.md) on `main`, then this change's code phases, then a re-ground | S0's final run, and S1 | ~~not met. 0057 Phase 3 is on a scratch branch; 0062 is `proposed`~~ *2026-12-31:* met. 0057's Phases 2 and 3 (recorded at `2f188db`) and then 0062 (`9aa9532`) are on `main`, which equals `origin/main` at `5d8f693` |
| G7 | *Record pass 3, 2026-12-30.* The owner's rulings on R16 to R19 *(record pass 4: and on R28 and R29)* | S1 | ~~not met. Proposed and open~~ *Record pass 4, 2026-12-30:* R16 to R19 met (ruled 2026-12-30); R28 and R29 not met (open). *Record pass 5:* R28 and R29 met (ruled 2026-12-30). *Record pass 6, 2026-12-31:* R30, R31, R33, R34 and R35 met (ruled or decided 2026-12-31); ~~**R32 not met (open)**~~ *Record pass 7:* R32 met (ruled 2026-12-31, "Serve both eras (Recommended)"), with R36 to R38 decided and each of R31's classes ruled. ~~G7 is met~~ *Record pass 8, 2026-12-31:* R37 re-ruled ("Reply, keep the proxy running") and R38's reach confirmed ("Keep as recorded (Recommended)"), R39 to R43 decided; ~~**R44 not met (open)**~~ *Record pass 9, 2026-12-31:* R44 met (ruled 2026-12-31, "No timeout for listens (Recommended)"). G7 is met |
| G8 | *Record pass 6, 2026-12-31 (MADR R30, "Ship v0.3.0, accessor in v0.3.1 (Recommended)").* go-mcp-lib ~~`v0.3.1`~~ `v0.4.0` tagged and pushed, carrying a public accessor for a peer error's JSON-RPC code ~~(working name `mcp.WireCode(err) (int64, bool)`; the name is go-mcp-lib's record's)~~ *(record pass 7, 2026-12-31: go-mcp-lib `0037-MADR-add-a-json-rpc-error-code-accessor.md` ruled `func WireCode(err error) (code int64, ok bool)` in package `mcp`, with exported named constants for the standard JSON-RPC and MCP codes, in `v0.4.0`)*, read with `go doc` at the tag: `mcp.WireCode` with that signature, and the constants for -32602, -32601 and -32603 that S1 uses *(record pass 8: and -32600, R39's refusal of an id already in flight)* | S1 step 3a only (the steps that read a peer's code), and the change's commit | not met. ~~go-mcp-lib's record for the accessor is not written~~ *Record pass 7:* go-mcp-lib's 0037 is ruled and `v0.4.0` is not tagged; `v0.3.0` is not tagged yet (G3) |

S0 does not wait on G3. S1 does. A tree where `fleet/go.mod` still requires `v0.1.0` is not a tree S1 may edit. *(Record pass 3: S1 waits on G3, G6 and G7. Until G3, S0 records `transport.IO` at go-mcp-lib's HEAD and says it is not the tag's.)* *(Record pass 6, 2026-12-31: S1 starts on `v0.3.0` once G3, G6 and G7 are met. Only step 3a waits on G8 as well; every other S1 step runs on `v0.3.0`. S1 exits, and the change is committed, only after step 3a, so the commit requires go-mcp-lib ~~`v0.3.1`~~ `v0.4.0` (record pass 7) in both `go.mod` files.)*

## Implementation Steps

### Phase S0: re-ground (read-only)

1. `git rev-parse --short HEAD` and `git status --short --branch` in this repository and in go-mcp-lib.
2. Re-read every line the MADR cites. Record HELD, MOVED or CHANGED.
3. Re-count Go files importing go-sdk and mcplib, excluding `internal/forks`. Record the counts beside 38, 54, 7 and 2.
4. Confirm ~~`transport.Command`'s parameters~~ *(record pass 2)* `transport.IO`'s parameters and its close contract ("Their Close methods must unblock pending IO; processes remain caller-owned") at the commit 0024 will tag, once that commit exists. Until G3, record them at go-mcp-lib's HEAD and do not treat them as the tag's. *(Record pass 3, 2026-12-30: the tag is `v0.3.0`; also record `ClientSession.Close`'s bounded drain (5 s, `ErrCancelled`, go-mcp-lib 0029) and the go-sdk version `v0.3.0` pins, which R4's edge and R6's close tests rest on.)*
5. ~~List the eight Recall call sites and the `fleet/recall` method each will use. A site with no expression is reported. It does not get a shim.~~ *Struck 2026-12-22 (deviation 1).*
6. Record `.github/workflows/ci.yml:530` and whether W1 has been ruled.
7. *Record pass 4, 2026-12-30.* At go-mcp-lib's `v0.3.0` (until G3, at its HEAD, marked as not the tag's): `go doc`
   of `transport.StdioStreams`, `ServerOptions.Initialized`, `Server.NotifyToolsChanged` and `ServerOptions.DeclarePrompts`,
   and `Server.HTTPHandler`'s options with the range `LegacySessionTimeout` accepts (R7, R14, R16, R20, R21, R27).
8. *Record pass 4.* In this repository at the start head: every lookup of `ActiveSessions` and whether it tolerates a
   miss (R21); `connector.go`'s close timer and whether a backstop is needed, recorded as a dated note on MADR R25; the
   configured children (templates, and the owner's hosts' `servers.yaml` read-only) that depend on `DecoderConnection`'s
   repairs, and what `v0.3.0`'s wire policy does with an unknown message type (R23); the error-text matches in
   `internal/client` (R24); `generate_audit_report.go` still absent (R19); the IPC handler's long timeout value chosen
   (R20). A finding that contradicts a decided row stops S0 for the owner.

Files: none in the tree, other than this execution record.

Exit: the citation table is in the execution record, and no decided row was contradicted. A contradiction stops S0 and goes to the owner.

### Phase S1: the runtime port, tests first

Rows R1, R2, R6, R7, R8, R9, R10, R11. Not R3: the root does not require fleet until S2, so this phase's scratch module uses a `replace` only in the test module, not in the root `go.mod`. *Record pass 4, 2026-12-30:* also R16 to R27. R18 imports `fleet/cssa` the way R9 imported `fleet/diagnostics`, through the same test-module `replace` until S2. ~~R28 and R29 are not built until ruled.~~ *Record pass 5:* also R28 and R29. *Record pass 6, 2026-12-31:* also R30, R31, R33, R34 and R35; ~~R32 is not built until ruled~~. *Record pass 7, 2026-12-31:* also R32 as ruled, R36, R37 and R38. *Record pass 8, 2026-12-31:* R37 as re-ruled, and R39 to R43; ~~R44 is not built until ruled~~. *Record pass 9:* also R44 as ruled.

1. Write `TestNoDirectGoSDKImports` and `TestNoMcplibImports` in `internal/testsafety`. See them fail on this tree.
2. Write `TestChildStdoutFirewallStillDropsBleed`, *(record pass 2)* `TestChildIOCloseUnblocksRead`, `TestChildIOClosedOnHandshakeFailure`, `TestStdioModeUsesTransportStdio`, ~~`TestRecallCallsUseFleetClient`~~ *(struck 2026-12-22, deviation 1)*, ~~`TestDiagnosticToolUsesFleetBuffer`~~ *(record pass 4: struck, R9 superseded by R18)*, `TestOptionalTelemetryFieldsUnchanged` and `TestStringValueLocalOrAbsent`. See each fail on its plant, in a scratch copy.
   *Record pass 4, 2026-12-30:* also `TestStdioModeRepliesOnRealStdout` (R7), `TestPromptsCapabilityAdvertised` ported (R16), `TestTeardownDoesNotLeakTransportGoroutines` ported (R17), `TestServiceIDEHandlerSessionTimeout`, `TestServiceIPCHandlerJSONLongTimeout`, `TestServiceOuterLayersWrapHTTPHandler` and `TestProxyReinitializesOn404` (R20), `TestStdioBootStartsOnFirstHandshake`, `TestSessionCacheCreatedAndReaped` and `TestModernHTTPCallRunsWithoutSessionCache` (R21), `TestNoClientLogNotifications` (R22), `TestNonConformingChildReported` and `TestChildFramesCarryJSONRPC` (R23), `TestChildErrorClassification` and `TestNoErrorTextMatching` (R24), `TestHostCloseBoundAboveLibraryDrain` (R25), `TestWireTapRedactsArguments` (R26) and `TestBootSignalsToolsChanged` (R27). *Record pass 5:* `TestWireTapRedactsArguments` is struck; write `TestNoStdioWireTap` (R28), `TestAnalyzeSystemLogsReadsCSSA` and `TestNoGlobalLogBuffer` (R29). *Record pass 6, 2026-12-31:* also `TestNoErrorTextMatching` widened to every root package, `TestClassifyErrorTypedOnly`, `TestPromptRefreshQuietOnMethodNotFound` and `TestErrorTaxonomyTyped` (R31), `TestServiceMuxLimitsFollowConfiguredFrame` and `TestServiceHTTPServerTimeoutsUnchanged` (R33), `TestAlignToolsMissStoresNoCacheEntry` and the `align_tools` leg of `TestModernHTTPCallRunsWithoutSessionCache` (R34), the `mcp.ErrProtocol` case of `TestChildErrorClassification` and the connect-deadline leg of `TestNonConformingChildReported` (R35), and `TestHostCloseBoundAboveLibraryDrain` in its no-timer form with both plants (R25). The code legs of R30 are written in step 3a. *Record pass 7, 2026-12-31:* also `TestProxyModernClientAnswered` and `TestProxyModernNoReinitializeOn404` (R32), `TestProxyRequestAlwaysAnswered` (R36), ~~`TestProxySSEFailureCancels` (R37)~~ *(record pass 8: struck; see below)*, `TestCancelledCallWritesNoToolErrorClass` (R38), and `TestClassifyErrorTypedOnly` and `TestErrorTaxonomyTyped` with one case per ruling of R31's record pass 7 note (`mcp.ErrOverload` as `SERVER_UNAVAILABLE`; the two cancel cases with no class; the deadline under `mcp.ErrCancelled` as `TIMEOUT`; `syscall.EPIPE` as `PipeError`), each seen failing on its MADR plant. *Record pass 8, 2026-12-31:* also `TestProxySSEFailureAnswersPending` (R37, R41), `TestProxySSEFailureKeepsServing` (R37, R42) and `TestProxyStdoutEPIPECancels` (R37), `TestProxyPendingTableDrains` and `TestProxyDuplicateInflightIDRefused` (R39), `TestProxyLateFrameAfterAnswerDropped` and the no-reply-to-the-proxy's-`initialize` check in `TestProxyReinitializesOn404` (R40), `TestProxyConcurrentSSEFailures` (R43), and the counters leg of `TestCancelledCallWritesNoToolErrorClass` (R38), each in both eras where the row says so and each seen failing on its MADR plant; `TestProxyConcurrentSSEFailures` joins the repeat-race runs below. *Record pass 9:* also `TestProxyListenNotCutByTimeout` and `TestProxyOrdinaryRequestKeepsTimeout` (R44), with the ordinary client's timeout injected short and each seen failing on its MADR plant. Each runs over an in-process pipe pair, an `httptest` server or a child the test starts itself (0010), with an injected boot function, dialer or clock where it waits; no test decides by elapsed time. R17's, R21's and R27's tests repeat under `GOMAXPROCS=2 go test -race -count=50` on this macOS machine through `~/.agents/skills/available-dev-hosts/scripts/run-heavy` before the commit, and on the Linux machine in the pre-push run.
3. Port production files off go-sdk and mcplib until those tests pass:
   - the server at `main.go:407` becomes `go-mcp-lib/mcp.NewServer`;
   - ~~child sessions use `transport.Command` only if the firewall and the log filter still sit on the child's stdout (R6). If the tagged constructor has no such place, stop. Do not delete `newJsonRPCFirewall`;~~ *record pass 2:* the host keeps spawning the child (`lifecycle.go:540-578`); `DecoderTransport` is replaced by `transport.IO(firewall, stdin, &limits)`, with the log filter and `newJsonRPCFirewall` kept on the child's stdout, the firewall's `Close` closing the stdout pipe, and the failure paths closing the pair once and reaping the child (R6). Do not delete `newJsonRPCFirewall`;
   - stdio mode uses `transport.Stdio` (R7);
   - ~~Recall call sites use `fleet/recall` (R8);~~ *(struck 2026-12-22, deviation 1)*
   - ~~`GlobalLogBuffer` becomes `diagnostics.NewBuffer`, and `get_internal_logs` becomes `diagnostics.RegisterTool` (R9);~~ *record pass 4 (R18):* MagicTools constructs its in-process `cssa.Engine`, puts `logs.NewHandler` on the slog chain, and registers `get_internal_logs` with `cssamcp.RegisterInternalLogsTool` over `query.NewReader`; ~~`GlobalLogBuffer` and `analyze_system_logs` wait for R29's ruling;~~ *record pass 5 (R29):* the engine is the smallest the `query.Reader` needs, `analyze_system_logs` reads through that reader instead of tailing the file, and `GlobalLogBuffer`, its slog handler (`logging.go:111-112`) and `internal/logging/buffer.go` are deleted;
   - *record pass 4:* stdio mode serves over `transport.StdioStreams(realStdin, realStdout, &limits)` and the mcplib pipeline and its flush goroutine are deleted (R7; ~~the wire tap's place waits for R28~~ *record pass 5 (R28):* `WireTapReader`, `WireTapWriter` and the tap at `main.go:505-517` are deleted, with nothing in their place); `newServerOptions` sets `DeclarePrompts: true` (R16); the `InitializedHandler` body moves to `ServerOptions.Initialized`, boot started in a goroutine (R21); `McpLogHandler`, its per-session routing and its reaper are deleted (R22); `DecoderConnection`, its repairs, its raw-frame traces and 0040 S12's fix are deleted, with a dated note on 0040's row S12 (R17, R23, R26); error classification moves to `errors.Is` (R24); the host close bound follows S0's reading (R25); the dummy tool becomes `NotifyToolsChanged` (R27);
   - *record pass 6, 2026-12-31:* S0's R25 reading: both host close timers in `connector.go` (the 5 s bound and the 500 ms exited-child bound, `:63-72`) are deleted, `ping_restart_test.go:289-309` is retired, and 0040's row S7 gets a dated note (R25);
   - *record pass 6:* `ClassifyError` loses its word-bounded message match and classes by typed errors only, with R31's mapping; `mcp.ErrProtocol` joins R24's list as the protocol-violation fault, not retried (R35); the error taxonomy fills its buckets from typed checks and root sentinels, wrapped with `%w` at their producers, and the execution record lists each bucket's producers on the dispatch-failure path (R31); the prompt registry's text match goes (its code check is step 3a); `TestClassifyWordBoundary` is retired, as 0057 D38's amendment says (R31);
   - *record pass 6:* `align_tools` stores no cache entry on a miss (R34); both muxes' `HTTPServerOptions.Limits` come from the one configured frame value, with `EventBytes` raised with it, and the listeners' `http.Server` timeouts stay (R33); the IPC handler's `LegacySessionTimeout` is 24 h by default, with its override recorded here (R20);
   - *record pass 7, 2026-12-31:* `proxy.go`'s relay reads each frame's `method` and `params._meta` protocol version; a modern frame carries `MCP-Protocol-Version` and `Mcp-Method` and no `Mcp-Session-Id`, does not store a session id from its reply, and takes no 404 re-initialize (R32); every failure path of the relay for a request relays a JSON-RPC error body or builds a -32603 error, both through `OutboundFilter`, and a notification gets none (R36); ~~the SSE reader's cancel stays (R37)~~ *record pass 8:* the SSE reader no longer calls `p.cancel()`: on a read error, a refused event, a panic, or an end with a request still pending, it closes the body and builds a -32603 for each request of its relay still pending, and the run loop keeps serving (R37, R41, R42); `writeLine`'s `EPIPE` and retry cancels stay (R37);
   - *record pass 8:* one pending table for all relays, under its own lock: each request of a posted frame (batch members included, `subscriptions/listen` included, a null id excluded) enters under its posted id; a routed response or a built reply removes it by one check-and-remove, and only the remover writes; every relay exit, a panic included, settles its entries; a request whose id is in flight is answered with -32600 and not posted (R39); a response whose id is not in the table is dropped and logged with its id, and the proxy's own `initialize` reply under R20 is never routed (R40); no separate cap (R39); two readers never write one id (R43); the execution record names which requests the IPC mux, with `JSONResponse` set, answers with a stream, a modern `subscriptions/listen` among those checked (R37, R44);
   - *record pass 9:* `proxy.go` holds two `http.Client` values on one transport: the ordinary one keeps the 10 min `Timeout` (`:388-391`), the listen one has none; only a single modern `subscriptions/listen` is posted through the listen client (R44);
   - *record pass 7:* `ClassifyError` follows R31's record pass 7 rulings: `mcp.ErrOverload` is `SERVER_UNAVAILABLE`, and after the deadline check a caller's cancel returns the empty class; `dispatchFailurePersist` skips `RecordToolError` on the empty class (R38); the taxonomy counts `syscall.EPIPE` as `PipeError` and `mcp.ErrCancelled` with no deadline as `ContextCancelled`; the execution record lists `RecordToolError`'s changed labels (0057 D38) with `mcp.ErrOverload`'s among them;
   - *record pass 4:* both service-mode muxes serve `Server.HTTPHandler` inside the kept auth, readiness and rate-limit layers, with R20's timeouts; the event store is deleted; `proxy.go` re-initializes once on a 404 (R20);
   - the four optional-field names move to `internal/client` (R10);
   - `StringValue` becomes local, or is absent if `generate_audit_report.go` is already gone (R11).

   **Step 3a.** *Record pass 6, 2026-12-31 (R30; waits on G8, go-mcp-lib ~~`v0.3.1`~~ `v0.4.0`).* The ports that read a peer's
   JSON-RPC code, through go-mcp-lib's accessor, with the root's go-mcp-lib `require` moved to ~~`v0.3.1`~~ `v0.4.0`. Until G8
   holds, the rest of S1 runs on `v0.3.0` and these files keep their go-sdk reads, so R1's scan is not yet green; S1
   does not exit, and the change is not committed, before this step. *Record pass 7, 2026-12-31:* the accessor is
   `mcp.WireCode(err error) (code int64, ok bool)`, and each code is compared with go-mcp-lib's exported constant,
   never a literal; the proxy's built -32603 (R36) moves to its constant in this step. *Record pass 8:* so do R37's
   built -32603 and R39's -32600.
   - `ClassifyError`'s code leg: -32602 is `SCHEMA_MISMATCH` (0057 D38; `self_correct.go:182-184` loses `*jsonrpc.Error`);
   - the prompt registry returns quietly on -32601 (`cache.go:104`, R31);
   - the taxonomy's `Validation` bucket counts a peer's -32602 (R31);
   - `lifecycle.go:339`'s log line reads the code through the accessor;
   - the tests that named go-sdk's type are ported: `TestClassifyTypedErrorsFirst`'s code leg,
     `internal/handler/classify0057_test.go:56`, `internal/intelligence/self_correct_test.go:142`, `:202-203`, each
     seen failing on R30's plant.
4. Port the test files in the same change. A test that needs a live path sets K3's fourteen variables (R15).

Files: the 38 production and 54 test files S0 counted, plus `internal/logging/buffer.go`, `internal/util/io_test.go`, and the new tests. S0's count is the list. A file outside that list which still imports go-sdk or mcplib is in scope; the exit test is the import scan, not the count.

Exit: R1, R2 and R6 to R11 green, plants caught. *(Record pass 5: also R28 and R29.)* *(Record pass 6, 2026-12-31: also R30, R31, R33, R34 and R35, with step 3a done on ~~`v0.3.1`~~ `v0.4.0`; and R32 as ruled.)* *(Record pass 7, 2026-12-31: also R32, R36, R37 and R38, and R31's per-ruling cases.)* *(Record pass 8, 2026-12-31: also R37 as re-ruled and R39 to R43, with `TestProxyConcurrentSSEFailures`' repeat-race runs passing; ~~R44 once ruled~~.)* *(Record pass 9: also R44.)* *(Record pass 4: and R16 to R27, each test seen failing on its plant; the repeat-race runs pass.)* ~~R6's stop, if it fires, is a deviation. S2 does not start on a stopped R6.~~ *Record pass 2:* R6 has no stop; a `transport.IO` at the tag that differs from the MADR's grounding (parameters or close contract) stops the phase as a changed fact.

### Phase S2: the module graph and the boundary case

Rows R3, R4, R14.

1a. *Record pass 3, 2026-12-30 (R14):* in `fleet/`, move the go-mcp-lib requirement from `v0.2.0` to `v0.3.0` and run `go mod tidy` there; record the go-sdk edge it brings (`v1.9.1` indirect). Add the bump to `fleet/CHANGELOG.md` under its unreleased heading. Run the fleet module's tests through `~/.agents/skills/available-dev-hosts/scripts/run-on-host` (a heavy run), output to a file and the exit status captured before any filter. A fleet test that fails on `v0.3.0` and passed on `v0.2.0` stops the phase as a deviation. *(Record pass 6, 2026-12-31, R30: the tag at the commit is ~~`v0.3.1`~~ `v0.4.0` (record pass 7), the one the root requires after S1 step 3a; once G8 holds, this step moves `fleet/go.mod` to ~~`v0.3.1`~~ `v0.4.0`, records the go-sdk edge that tag pins, and runs the fleet tests on it.)*

1. `require` the published fleet tag and `replace` it with `./fleet`. `require` go-mcp-lib at the tag `fleet/go.mod` requires. `go mod tidy`.
2. Amend `scripts/fleet_boundary_check.py` case `root-not-requiring-fleet` so it fails unless both lines are present and the go-mcp-lib tags match. Add F5's release check: the required fleet tag's tree equals `fleet/` at the release commit. Name the case in the script's header comment, citing this record.
3. Record `go mod graph` before and after. The after graph has go-sdk `// indirect` through go-mcp-lib, and the fleet module's direct requirements 0044 section 2 listed. A module that list does not name stops the phase.
4. See the amended case fail on a scratch `go.mod` with no `replace`, and on one with a pseudo-version.
5. *Record pass 3, 2026-12-30 (R3, R14):* the fleet tag. The root's `require` names the fleet tag that will be cut from this change, at the version the fleet CHANGELOG's next heading gives (0044 F6; 0046 Y6 and K6), resolved locally through the `replace` until it exists. The tag is cut on the commit that carries this change, after its commit gates pass, and only with the owner's word in that turn; F5's release check then compares the tag's `fleet/` tree with `fleet/` at the release commit. Pushing it is the owner's word too.

Files: `go.mod`, `go.sum`, `scripts/fleet_boundary_check.py`, `scripts/fleet_boundary_check_test.py`. *Record pass 3:* also `fleet/go.mod`, `fleet/go.sum`, `fleet/CHANGELOG.md`.

Exit: R3 and R4 green. `python3 scripts/fleet_boundary_check.py` exits 0. *Record pass 3:* `fleet/go.mod` and the root both require go-mcp-lib `v0.3.0`; the fleet module's tests pass on it; the fleet tag waits for the owner's word (step 5).

### Phase S3: 0044's P6, inside this change

Rows R5, R13, R15, and every 0044 P6 row. The steps are 0044's PLAN phase P6, run here, not rewritten here.

1. Re-read 0044's P6 file list at this phase's HEAD. 0044 named `internal/client/lifecycle.go:292-308` and `cmd/mcp-server-magictools/main.go:520-536` at `8418c2a`. S0 will have said whether they moved.
2. Run 0044's P6 steps, including the one deletion of the log handler and the boot reorder.
3. Tests that bind the primary pipe on Windows skip until 0049 has landed, and the skip names 0049 (R13).
4. Add this change's new tests to 0044's K3 scan. Do not remove a variable from that list.

Exit: 0044's P6 exit, plus R5. A P6 stop is a stop here.

### Phase S4: close-out

1. `make check-records` and `make markdownlint` exit 0.
2. The execution record has each phase's commands, exit codes, and the plants' `CAUGHT` lines.
3. `docs/README.md` says this PLAN is `complete` only when the completion criteria below hold. They do not hold at the end of S3 alone if a plant was not caught.
4. Re-read `.github/workflows/ci.yml:530`. It is still the mcplib SHA. A diff of that line in this change fails R12.

## Row-to-test map

*Record pass 4, 2026-12-30.* One test or gate per decided MADR row; plants are the MADR's, run in a scratch copy, each
seen to fail before its phase exits.

| Row | Test or gate | Phase |
| :--- | :--- | :--- |
| R1 | `TestNoDirectGoSDKImports` | S1 |
| R2 | `TestNoMcplibImports` (parses import declarations, re-ground item 4) | S1 |
| R3 | the amended `root-not-requiring-fleet` case in `scripts/fleet_boundary_check.py` | S2 |
| R4 | the `go mod graph` record, before and after | S2 |
| R5 | 0044's `TestNoLegacyCarrier`, under 0044's PLAN | S3 |
| R6 | `TestChildStdoutFirewallStillDropsBleed`, `TestChildIOCloseUnblocksRead`, `TestChildIOClosedOnHandshakeFailure` | S1 |
| R7 | `TestStdioModeUsesTransportStdio`; `TestStdioModeRepliesOnRealStdout` | S1 |
| R8 | none (out of scope, superseded) | — |
| R9 | superseded for `get_internal_logs` by R18; `GlobalLogBuffer` is R29's | — |
| R10 | `TestOptionalTelemetryFieldsUnchanged` | S1 |
| R11, R19 | `TestStringValueLocalOrAbsent` (absent leg only) | S1 |
| R12 | `TestPublishPinUnchanged` | S4 |
| R13 | the Windows skip names 0049 (0044 K3's gate) | S3 |
| R14 | G3's prerequisite check, including the three 0036 names at the tag; *(record pass 6)* G8 for ~~`v0.3.1`~~ `v0.4.0` *(record pass 7)* | S0, S1 |
| R15 | 0044's `TestTestsIsolateFromLiveService`, extended to this change's tests | S3 |
| R16 | `TestPromptsCapabilityAdvertised` (ported) | S1 |
| R17 | `TestTeardownDoesNotLeakTransportGoroutines` (ported; repeat-race) | S1 |
| R18 | `TestInternalLogsToolIsCSSA`; the lint run with no SA1019 | S1 |
| R20 | `TestServiceIDEHandlerSessionTimeout`, `TestServiceIPCHandlerJSONLongTimeout` (*record pass 6:* 24 h by default, the override when set), `TestServiceOuterLayersWrapHTTPHandler`, `TestProxyReinitializesOn404` | S1 |
| R21 | `TestStdioBootStartsOnFirstHandshake`, `TestSessionCacheCreatedAndReaped`, `TestModernHTTPCallRunsWithoutSessionCache` (repeat-race) | S1 |
| R22 | `TestNoClientLogNotifications` | S1 |
| R23 | `TestNonConformingChildReported`; `TestChildFramesCarryJSONRPC` | S1 |
| R24 | `TestChildErrorClassification`; `TestNoErrorTextMatching` (*record pass 6:* every root package, R31) | S1 |
| R25 | `TestHostCloseBoundAboveLibraryDrain` (R17's test is the behaviour leg; *record pass 6:* no host timer; plants: the 5 s and the 500 ms bounds restored) | S1 |
| R26 | ~~`TestWireTapRedactsArguments`~~ *(record pass 5: R28's `TestNoStdioWireTap`)* | S1 |
| R27 | `TestBootSignalsToolsChanged` (repeat-race) | S1 |
| R28 | `TestNoStdioWireTap` (static and behaviour legs; plants: tap types re-added, a middleware tap added) | S1 |
| R29 | `TestAnalyzeSystemLogsReadsCSSA`; `TestNoGlobalLogBuffer` (plants: file tail restored, a filter dropped, `GlobalLogBuffer` re-added) | S1 |
| R30 | G8's check (`go doc` of ~~the accessor at `v0.3.1`~~ `mcp.WireCode` and the code constants at `v0.4.0`, record pass 7); `TestClassifyTypedErrorsFirst`'s code leg (plants: the code leg removed; a go-sdk `jsonrpc` import restored fails R1; a root ~~`v0.3.1`~~ `v0.4.0` beside a `fleet/go.mod` `v0.3.0` fails R3) | S1 step 3a, S2 |
| R31 | `TestNoErrorTextMatching` (widened), `TestClassifyErrorTypedOnly`, `TestPromptRefreshQuietOnMethodNotFound`, `TestErrorTaxonomyTyped` (plants: the word match restored; `"Method not found"` matched by text; a bucket fed by `strings.Contains`). *Record pass 7:* `TestClassifyErrorTypedOnly` has one case per ruling (1 to 6, and the peer -32602 in step 3a), `mcp.ErrOverload` and the two cancel cases among them; `TestErrorTaxonomyTyped` one case per bucket source, `syscall.EPIPE` as `PipeError` and `mcp.ErrCancelled` with no deadline as `ContextCancelled` among them (plants: `mcp.ErrOverload` left to `TOOL_ERROR`; `EPIPE` counted as `ConnectionRefused`; the cancel checked before the deadline) | S1 (code legs in step 3a) |
| R32 | ~~open: follows the ruling (`TestProxyModernClientAnswered` for option (a), `TestProxyRejectionAnswered` for (b), none for (c))~~ *Record pass 7 ("Serve both eras (Recommended)"):* `TestProxyModernClientAnswered` (header, legacy and in-process legs), `TestProxyModernNoReinitializeOn404` (plants: no `MCP-Protocol-Version`; no `Mcp-Method`; a session id on a modern frame; the re-initialize on a modern 404) | S1 |
| R33 | `TestServiceMuxLimitsFollowConfiguredFrame`; `TestServiceHTTPServerTimeoutsUnchanged` (plants: the IPC mux on default `Limits` with a frame configured; a non-zero `WriteTimeout`) | S1 |
| R34 | `TestAlignToolsMissStoresNoCacheEntry`; the `align_tools` leg of `TestModernHTTPCallRunsWithoutSessionCache` (plant: the store on a miss restored) | S1 |
| R35 | `TestChildErrorClassification`'s `mcp.ErrProtocol` case; `TestNonConformingChildReported`'s connect-deadline leg (plants: `mcp.ErrProtocol` to the generic path; the sync connect retrying it) | S1 |
| R36 | `TestProxyRequestAlwaysAnswered`, both eras (plants: the built reply removed; the rewritten id bypassing `OutboundFilter`; a reply built for a notification) | S1 (the -32603 constant in step 3a) |
| R37 | ~~`TestProxySSEFailureCancels` (plant: the cancel removed)~~ *Record pass 8 ("Reply, keep the proxy running"):* `TestProxySSEFailureAnswersPending` (both eras; cut, clean end, refused event, timeout, panic, batch and listen legs), `TestProxySSEFailureKeepsServing`, `TestProxyStdoutEPIPECancels` (plants: the built replies removed; the panic path not settling; a reply built for an answered batch call; `p.cancel()` restored in the SSE reader; the `EPIPE` cancel removed) | S1 (the -32603 constant in step 3a) |
| R38 | `TestClassifyErrorTypedOnly`'s cancel cases (R31); `TestCancelledCallWritesNoToolErrorClass` (plants: `RecordToolError` called on the empty class; the cancel checked before the deadline); 0057's recorder leg when that recorder is built. *Record pass 8 ("Keep as recorded (Recommended)"):* the counters leg (plant: the skip widened to one of the dispatch-failure counters) | S1 |
| R39 | `TestProxyPendingTableDrains`, `TestProxyDuplicateInflightIDRefused` (plants: the panic exit not settling; the duplicate check removed) | S1 (the -32600 constant in step 3a) |
| R40 | `TestProxyLateFrameAfterAnswerDropped`; `TestProxyReinitializesOn404`'s check that the proxy's own `initialize` reply never reaches the IDE (plant: the table check removed from the routing path) | S1 |
| R41 | `TestProxySSEFailureAnswersPending`'s stream-content leg, both eras (plant: a reply built for every id seen on the stream) | S1 |
| R42 | `TestProxySSEFailureKeepsServing`'s legacy, modern and down legs (plants: `p.cancel()` restored in the SSE reader; the run loop returning on a relay error) | S1 |
| R43 | `TestProxyConcurrentSSEFailures` (repeat-race; plant: the table used without its lock) | S1 |
| R44 | ~~**open**: follows the ruling (`TestProxyListenHasNoRequestTimeout` for option (a); a listen leg in R37's timeout case for (b); `TestProxyReopensCutListen` for (c))~~ *Record pass 9 ("No timeout for listens (Recommended)"):* `TestProxyListenNotCutByTimeout` (plant: the listen posted through the timed client); `TestProxyOrdinaryRequestKeepsTimeout` (plant: an ordinary request posted through the untimed client) | S1 |

## Verification

- `go test ./...` on this macOS machine, the Linux machine (`--need linux --no-wsl`), and the Windows laptop (`--need windows`), for the packages S1 and S3 touched. Linux also runs `-race` on `internal/client` and `internal/handler`.
- `python3 scripts/fleet_boundary_check.py` exits 0.
- *Record pass 3, 2026-12-30:* the fleet module's tests on go-mcp-lib `v0.3.0` (Phase S2 step 1a), through `run-on-host`, on the same three hosts before the push.
- `TestNoDirectGoSDKImports` and `TestNoMcplibImports` pass, and each was seen failing on the pre-change tree.
- 0044's P6 tests pass, under 0044's plants.
- No built binary of this module runs, except through `make smoke-gate` if a later push of this change needs it. S0 to S4 do not run the gate themselves. A push of this change is not a push of `.md` files only, so the repository's smoke-gate rule applies when the owner pushes it.

## Rollout

The change lands on `main` only when the owner asks for the commit. It is not split. There is no flag that runs the old runtime beside the new one. A partial port does not build, and is not committed.

0046's CS4 rebases onto this change. It does not start until this change is on `main`.

## Rollback

Revert the change. The previous commit still builds with go-sdk and mcplib, and the root still does not require fleet. Do not revert 0044's P5 or the fleet tag. Those are not this change. *(Record pass 3, 2026-12-30: the `fleet/go.mod` bump to go-mcp-lib `v0.3.0` is now this change's, and a revert takes `fleet/go.mod` back to `v0.2.0`. A fleet tag already cut from this change is not deleted; a later fleet tag supersedes it.)*

A revert after 0046's CS4 has landed is not this plan's rollback. CS4's own plan owns that.

## Completion Criteria

- W1 holds: this change's diff does not touch `.github/workflows/ci.yml:530`.
- G3 holds: the go-mcp-lib tag is pushed, and both `go.mod` files require it. *(Record pass 3, 2026-12-30: the tag is `v0.3.0`; the fleet tag cut after the bump exists, and the root requires it.)*
- Every decided row is green, and each plant was caught.
- ~~R6 did not fire, or it fired, was ruled, and the MADR was amended before S1 continued.~~ *Record pass 2:* R6's three tests are green, each plant caught, and the firewall is still on every child's stdout.
- 0044's P6 exit holds on this tree.
- *Record pass 4, 2026-12-30:* R28 and R29 are built (ruled, record pass 5); `v0.3.0` carries go-mcp-lib's 0036; every row in the Row-to-test map is green.
- *Record pass 6, 2026-12-31:* G8 holds and both `go.mod` files require go-mcp-lib ~~`v0.3.1`~~ `v0.4.0` (record pass 7); R32 is ruled and built as ruled, with R36 to R38 green and each plant caught (record pass 7); R30, R31 and R33 to R35 are green with each plant caught; 0040's row S7 and 0057's D38 carry their dated notes.
- *Record pass 8, 2026-12-31:* R44 is ruled and built as ruled; R37 as re-ruled and R39 to R43 are green with each plant caught, and `TestProxyConcurrentSSEFailures` passed its repeat-race runs.
- *Record pass 9, 2026-12-31:* R44 is built as ruled, and `TestProxyListenNotCutByTimeout` and `TestProxyOrdinaryRequestKeepsTimeout` are green with each plant caught.
- The status moves to `complete` only when all of the above hold.

## Execution record

*Note, 2026-12-22:* Prerequisite step 5 ("the `fleet/recall` method each will use") and the "Recall call sites use `fleet/recall` (R8)" bullet have no target: `fleet/recall` was deleted by the "D18 slice" of `0056-PLAN-remove-the-execute-pipeline-and-dag-orchestration.md`. The MADR's R8 note held the open question.

**Deviation 1 (2026-12-22).** Found: the Recall rewrite targets a deleted package. Decision (owner, verbatim): "Keep mcplib's RecallClient, drop R8 (Recommended)". Effect: prerequisite step 5, the `TestRecallCallsUseFleetClient` test and the "Recall call sites use `fleet/recall` (R8)" bullet are struck; the eight Recall call sites are not touched by this PLAN, and the Goal line that lists Recall among what stops using mcplib is read without Recall. The PLAN's status is unchanged (`proposed`).

Passes are numbered as they run: `Phase <name>, pass <n> (<date>)`, each with the commands, exit codes and output that verify it, the plants' `CAUGHT` lines, and a dated deviation entry for every departure from this PLAN.

### Re-ground, 2026-12-30 (read-only; not Phase S0)

The owner's word "Start s4." (2026-12-30) started the records work. This entry re-reads the MADR's citations at
`main` `0b8e7c0` against `753abd4`. It runs no phase, changes no decided row, and proposes amendments for the owner.
Landed since `753abd4`: 0056 (the pipeline and DAG removal, with the `fleet/recall` D18 slice), 0057 Phases 1 and 2,
CSSA CS2 and CS3 with 0047 LV1, HFSC P9, 0040's S12 and S14, and go-mcp-lib `v0.2.0` and `v0.2.1`.

**Method.** Each cited range was mapped from `753abd4` to `HEAD` by a line-level diff of the file
(`git show <rev>:<path>`, Python `difflib`), a scratch tool checked first against five known answers and seen failing
on a planted copy. Import counts: `git grep -l -F` for the two module paths over `*.go`, `fleet/` and `internal/forks`
excluded, at each commit. go-mcp-lib: its tags, `git show v0.2.1:transport/transport.go` and its 0024, 0025 and 0029
records.

| Old citation (`753abd4`) | At `0b8e7c0` | Effect |
| :--- | :--- | :--- |
| `go.mod:19-20` (mcplib `v1.4.1`, go-sdk `v1.6.1`) | held | none |
| `fleet/go.mod:5` (go-mcp-lib `v0.1.0`) | changed: go-mcp-lib `v0.2.0`, go-sdk `v1.8.0` indirect | G3 and R14 are met as written: `v0.2.0` is tagged and carries 0024 and 0025 (both PLANs `implemented` in go-mcp-lib) |
| Fleet tag `fleet/v0.2.0` (grounding) | `fleet/v0.3.0` exists at `1177d96` and requires go-mcp-lib `v0.2.0`; `fleet/` at `HEAD` differs from it in 154 files (CS2, CS3, LV1, HFSC) | R3 and 0044 F5 need a published fleet tag whose tree equals `fleet/` at the release commit: no current tag does. The next fleet tags wait on 0044's `## v0.4.0` (CS3's CHANGELOG, 0046 K6's `fleet/v0.5.0`). Not listed in Prerequisites |
| 38 production and 54 test files import go-sdk | 34 and 53. No longer importing it: the deleted `execute_pipeline`, pipeline-tool and `generate_audit_report` files, and `internal/client/connector_test.go` and `manager_test.go`, which remain; new importers: `proxy_dispatch_helpers.go`, `internal/intelligence/self_correct.go`, `removal0056_test.go` (two), `ping_park_test.go`, `session_fixture_test.go`, `tool_sync_gate0056_test.go`, `transport_leak_test.go`, `classify0057_test.go`, `proxy_dispatch_helpers_test.go`, `self_correct_test.go` | recorded (MADR Confirmation); R1 asserts zero, so no row reopens |
| 7 production and 2 test files import mcplib | 5 and 2: `generate_audit_report.go` is deleted, and `internal/handler/io_helpers.go` remains but no longer imports mcplib. After 0062, `handlers.go` leaves too, so 4 and 2. `internal/provider/imports_test.go` names mcplib paths as string literals in a forbidden-import list, not as an import | R2's `TestNoMcplibImports` must parse import declarations, not search text, or that test file fails it |
| `main.go:407-410` (go-sdk server) | changed: `:406-407` calls `newServerOptions` (`:471-481`), which sets `HasPrompts: true` with `//nolint:staticcheck` and the comment "revisit when 0053 moves the runtime onto go-mcp-lib (0056 D37)" | a 0056 D37 obligation on this change that no row carries: the prompts capability must stay advertised with no local prompt |
| `main.go:474` (`NewStdioPipeline`) | moved: `:485` | none |
| `main.go:528-534` (boot order) | moved: `:539-545` | none |
| `main.go:520-536` (0044 P6's cite, `8418c2a`) | moved: `:531-547` | S3 step 1 re-reads it |
| `main.go:354`, `:1214-1215`, `:1328`, `:1369`, `:1656`, `:1665`, `:1688` (Recall) | held or moved (`:354`, `:1253-1254`, `:1367`, `:1408`, `:1668`, `:1677`, `:1700`) | all removed by 0062 before this change |
| `internal/intelligence/hydrator_recall_helpers.go:125`, `:206` | gone (0056: `RecallMiner` and its helpers deleted) | the grounding row "Recall calls" is history; six sites remain, all in `main.go` |
| `fleet/recall/recall.go` | gone (0056 D18 slice) | already struck (R8) |
| `internal/client/lifecycle.go:292-308` (log handler) | held | R5 unchanged |
| `lifecycle.go:311-330`, `:311-321`, `:311-316` (filter, firewall) | held | R6 unchanged |
| `lifecycle.go:540-578` (child spawn) | moved: `:545-583` (0040 S14's park reset inserted at `:496-500`) | none |
| `internal/client/transport.go:23-32` (`DecoderTransport`) | held; but `DecoderConnection.readLoop` gained `defer close(c.resChan)` (`:94-100`, 0040 S12), pinned by the new `internal/client/transport_leak_test.go` | replacing `DecoderTransport` with `transport.IO` retires S12's fix and its test's subject; no row says what happens to them |
| `scripts/fleet_boundary_check.py:183-194` (B3) | moved: `:197-208`; meaning held | none |
| `.github/workflows/ci.yml:516-530`, `:530`, `:522-524` | moved: `:533-547`, `:547`, `:539-541`; the SHA is still `8d4d89ff34ff79c1ed65f223cc3d83b3ec0550aa` | W1 and R12 hold; `TestPublishPinUnchanged` reads `:547` |
| `internal/logging/buffer.go:6`; `logging.go:111`; `internal/handler/diagnostic_handlers.go:22` | held | R9 unchanged in the root |
| `fleet/diagnostics/tool.go:87` (`RegisterTool`) | moved: `:93`, now marked `Deprecated:` in favour of `cssamcp.RegisterInternalLogsTool` (CS3; 0046 O5, Y10) | R9's root call of a deprecated function fails golangci-lint's staticcheck SA1019 unless suppressed or replaced |
| `fleet/diagnostics/buffer.go:4-9`; `fleet/stdio/stdio.go:6-16`, `:9` | held | none |
| `internal/client/sync_save_helpers.go:114` | held (`hydrateRoleAndPhase` removed elsewhere in the file) | R10 unchanged |
| `internal/handler/generate_audit_report.go:33` | gone (0056) | R11 resolves to its "absent" branch: no helper is added |
| `internal/util/io_test.go:90-138` | held | R7 unchanged |
| go-mcp-lib `transport.IO` (`transport/transport.go:69-71` at `ee7a367`) | `v0.2.1`: `:81-83`, same signature and close contract ("Their Close methods must unblock pending IO; processes remain caller-owned"); `StdioWithLimits` `:33`; `Command` `:119` | R6 and R7 hold at `v0.2.1` |

**The go-mcp-lib gate (R14, G3): a question for the owner, not a decision.** R14 names `v0.2.0`, and that gate is now
met. Evidence on whether it should move to `v0.3.0`:

* `v0.2.0` and `v0.2.1` are tagged. `v0.2.1` adds a listen-gate fix for subscription acknowledgement (go-mcp-lib
  `54881b5`) and validation-cache work. go-mcp-lib `main` (`8d75a52`) is 12 commits ahead of its remote, with
  uncommitted record edits; `v0.3.0` is not tagged.
* `v0.3.0` (go-mcp-lib `0029-MADR-fix-stream-large-frame-throughput-and-bounded-session-close.md`, `accepted`
  2026-12-30) bounds `ClientSession.Close` at a 5 s drain that returns `ErrCancelled`, delivers replies finished
  inside a server's shutdown window, and drains in-flight calls on an HTTP 404. Each child here is a client session
  over `transport.IO`, so R6's `TestChildIOCloseUnblocksRead` and `TestChildIOClosedOnHandshakeFailure` would run
  against different close semantics at `v0.3.0`. Its IO handle's frame reader also changed (`internal/transporthandle/io.go:51`).
* `v0.3.0` pins go-sdk `v1.9.1` (go-mcp-lib `0032-MADR-move-the-go-sdk-pin-to-1-9-1.md`; `go.mod` at `main`). On
  `v1.9.1`, an `IOTransport` session at protocol `2026-07-28` or later sends no reply to a call the client cancels
  (0029's Facts). R4's recorded `go mod graph` edge would read go-sdk `v1.8.0` at `v0.2.x` and `v1.9.1` at `v0.3.0`.
* R3 requires the root and `fleet/go.mod` to require one go-mcp-lib tag. Moving to `v0.3.0` therefore also moves
  `fleet/go.mod` and needs a fleet tag cut after that move.
* Staying on `v0.2.x`: S4 can start on tags that exist, and a later bump is its own change. Moving: S4 is built once
  against the close semantics and go-sdk it will ship with, and waits for `v0.3.0`.
* 0062's Decision Drivers still say S4 "waits on CS3's fleet tags and go-mcp-lib v0.2.2"; no `v0.2.2` exists.

**Landing order (recorded 2026-12-30).** 0062 lands before this change (owner ruling, 2026-12-27). 0057's Phase 3,
built on a scratch branch (`m0057-p3`, 10 passes, not on `main`), lands on `main` before this change's code phases,
and S0 re-grounds after it. Phase 3 changes `cmd/mcp-server-magictools/main.go`, `proxy.go`,
`internal/handler/handlers.go`, `inventory.go`, `proxy_handlers.go`, `proxy_service.go`, `align_tools_*`,
`internal/vector/*`, `internal/logging/logging.go` (and a new `wiretap.go`), `internal/config/config.go`, `store.go`,
`provider_urls.go`, `internal/telemetry/learning_metrics.go`, and creates the root `CHANGELOG.md`. `logging.go` is
R9's handler chain; `main.go` and `handlers.go` are R1, R2 and R7 files.

**Dashboard ruling (2026-12-30).** [0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md)
(`proposed`) records that dashboards are refactored onto CSSA channels with no compatibility, and that the UDP stack
goes. S3's P6 card removal stands; this change does not rebuild the dashboard; the ordering is 0063's open row O7.

**Proposed amendments (for the owner; none applied).**

1. A row for 0056 D37: after the change, the server still advertises the prompts capability with no local prompt;
   a test asserts the capability in the `initialize` result.
2. A row for 0040 S12 and `transport_leak_test.go`: port the leak test to the `transport.IO` handle's close, or
   retire it with a dated note in 0040.
3. R9: the root's `fleet/diagnostics.RegisterTool` call is deprecated since CS3. Choose a suppression with its reason,
   or move `get_internal_logs` to `cssamcp` here (which pulls part of CS4 into this change and changes R9's "does not
   import `fleet/cssa`").
4. R2's test parses imports, so `internal/provider/imports_test.go`'s string literals do not fail it.
5. R11: record that the file is gone, so the row's "absent" branch is the one built.
6. Prerequisites: add the published fleet tag R3 needs (after CS3's tag, 0044's `## v0.4.0`), and the 0057 Phase 3
   landing; correct the Grounding Reference counts (34, 53, 5, 2) and the cited lines above.
7. R14 and G3: the go-mcp-lib version question above.
8. The grounding row "Recall calls" and the Consequences' "38 production files and 54 test files" read as history.

**Disposition, 2026-12-30 (record pass 3).** The owner ruled R14, verbatim "v0.3.0 (Recommended)" (item 7): the MADR's
R14 is amended, and this PLAN's G3, Scope and Phase S2 (steps 1a and 5) carry the `fleet/go.mod` bump to `v0.3.0` and
the fleet tag (item 6's fleet tag). Items 1, 2, 3 and 5 are the MADR's proposed rows R16, R17, R18 and R19, open until
ruled (G7). The landing order above is G6. Items 4, 6's line and count corrections, and 8 stay for S0. The "go-mcp-lib
v0.2.2" text is corrected in 0062's records.

**Disposition, 2026-12-30 (record pass 4).** The owner ruled R16 to R19 and the record review's nine cases (MADR record
pass 4, verbatim there). Applied here: the record pass 4 note at the top; Scope (in and out); G3 (0036 inside
`v0.3.0`) and G7 (R28 and R29 open); S0 steps 7 and 8; S1's rows, tests and ports; the Row-to-test map; Completion
Criteria. Not applied: R28 and R29, open; no step builds them.

**Disposition, 2026-12-30 (record pass 5).** The owner ruled R28 and R29 (MADR record pass 5, verbatim there). Applied
here: the record pass 5 note; G1 and G7; S1's tests, port steps and exit; the Row-to-test map; Completion Criteria.
No phase has run.

### Phase S0, pass 1 (2026-12-31)

**Result: S0's exit is not met.** The citation table is below, and two decided rows are contradicted (Contradictions 1
and 2). S0 stops there and goes to the owner. The MADR is not amended. No code, test or module file changed.

**Gates.** G1 and G2 are met: the owner, 2026-12-31, verbatim, "s4 plan approved" and "Proceed". G6 is met (Step 1).
G3 is **not** met: go-mcp-lib `v0.3.0` is neither tagged nor pushed. S1 still waits on G3. The MADR's cites predate
0062, 0063 and 0064; a line those moved is MOVED or CHANGED below, not a contradiction.

#### Step 1: the trees

| Repository | HEAD | `git status --short --branch` | Notes |
| :--- | :--- | :--- | :--- |
| mcp-server-magictools | `5d8f693` | `## main...origin/main`, clean | `main` equals `origin/main`. `2f188db` is an ancestor of `9aa9532` |
| go-mcp-lib | `0d57bb1` | `## main...origin/main [ahead 25]`, clean | the `v0.3.0` release candidate. Tags: `v0.1.0`, `v0.2.0`, `v0.2.1`, `fleet/v0.1.0` |

#### Contradiction 1: R24, "No root file classifies an error by its message"

**CONTRADICTION.** Root files classify a child's error by its message, one of them under another decided row:

- `internal/intelligence/self_correct.go:164-205`: `ClassifyError` ends in a word-bounded match over `err.Error()`.
  0057 row D38 decides exactly that ("then the word-bounded string match").
- `internal/prompt_registry/cache.go:104`: `strings.Contains(err.Error(), "Method not found")` on a child's
  `ListPrompts` error.
- `internal/telemetry/error_taxonomy.go:85-101`: `strings.Contains` on the message, on every dispatch failure
  (`internal/handler/proxy_dispatch_helpers.go:91`).

All three were already there at `1237753`, where record pass 4 ruled R24: the review cited `internal/client` only, and
`TestNoErrorTextMatching` scans only that package. Related: at `0d57bb1` a library error's `Error()` is its public text
only (`mcp/errors.go`, `TypedError.Error`), so all three matches stop seeing the child's message unless they walk the
cause chain.

Options for the owner:

1. **Recommended:** scope R24's sentence to `internal/client`, as its test does. The three files above keep matching
   text, read from the cause chain, and S1 gains a test that each still sees a child's message. Cost: text matching
   stays in the root.
2. Extend R24 to the whole root module, port all three to typed checks, and amend 0057 D38. Cost: a larger S1, and an
   error that carries only text loses its class.

#### Contradiction 2: R1 with 0057 D38, a child's JSON-RPC error code

**CONTRADICTION.** R1 says no root file imports go-sdk. 0057 D38 classes by "MCP error codes" first, and the code does
so through go-sdk's type: `internal/intelligence/self_correct.go:182-184` takes a `*jsonrpc.Error` with
`errors.As` and classes code -32602 as `SCHEMA_MISMATCH`. go-mcp-lib at `0d57bb1` exports no accessor for a peer
error's code (`go doc ./mcp`; `mcp/errors.go`: `TypedError` has `Kind`, `Cause`, `Msg`). The tests that pin it name the
go-sdk type: `internal/handler/classify0057_test.go:56`, `internal/intelligence/self_correct_test.go:142,202-203`.
`internal/client/lifecycle.go:339` also reads the code and message for a log line. As the API stands, S1 cannot satisfy
R1 and keep D38's code leg.

Options for the owner:

1. **Recommended:** ask go-mcp-lib for a public way to read a peer error's JSON-RPC code, inside `v0.3.0` before it is
   tagged. Cost: a go-mcp-lib record and change, and its release checks re-run; S1 already waits on that tag.
2. The same in a later go-mcp-lib release. Cost: R14 changes and S4 waits for that tag.
3. Amend 0057 D38 to drop the code leg. Cost: a child's -32602 whose text matches no pattern is classed `TOOL_ERROR`
   (weight -1 under D8) instead of `SCHEMA_MISMATCH` (0).

Doing nothing leaves S1 unable to meet R1 and `TestClassifyTypedErrorsFirst` together.

#### Step 2: citations, magictools

Each range was mapped from the revision it was read at to `5d8f693` by a line-level diff of the file (Python
`difflib`, a scratch tool checked against five answers of the 2026-12-30 re-ground and a removed file, and seen to
report CHANGED on a planted copy). HELD means the same lines, MOVED the same text elsewhere.

| Cite (read at `753abd4`) | Status at `5d8f693` |
| :--- | :--- |
| `go.mod:19-20`; `fleet/go.mod:1` | HELD |
| `fleet/go.mod:5` (go-mcp-lib `v0.1.0`) | CHANGED: `:8` requires `v0.2.0`, as record pass 3 read (`:8`, `:20` HELD) |
| `cmd/mcp-server-magictools/main.go:407-410` (server) | CHANGED: `:398-401`; still a go-sdk server, options now from `newServerOptions` |
| `main.go:474` (stdio pipeline) | MOVED `:477` |
| `main.go:528-534` (boot order) | MOVED `:531-537`; still before `ipc.ListenPrimary` (`:537`) |
| `main.go:354,1214-1215,1328,1369,1656,1665,1688` (Recall) | CHANGED: removed by 0062; no Recall reference is left in root production Go |
| `internal/intelligence/hydrator_recall_helpers.go:125,206`; `fleet/recall/recall.go:165-471` | CHANGED: files gone (0056) |
| `internal/client/lifecycle.go:292-308`, `:311-316`, `:311-321`, `:311-330` | HELD |
| `lifecycle.go:540-578` (child spawn) | MOVED `:545-583` |
| `internal/client/transport.go:23-32` | HELD |
| `internal/logging/buffer.go:6`; `logging.go:111`; `internal/handler/diagnostic_handlers.go:22` | HELD |
| `fleet/diagnostics/buffer.go:4-9`; `fleet/stdio/stdio.go:6-16`, `:9` | HELD |
| `fleet/diagnostics/tool.go:87` | MOVED `:93` (pass 3's `:93` HELD) |
| `internal/client/sync_save_helpers.go:114`; mcplib `v1.4.1` `input.go:13-24` | HELD |
| `internal/handler/generate_audit_report.go:33` | CHANGED: file gone; no `StringValue` in the root (R11, R19: absent branch) |
| `internal/util/io_test.go:90-138` | HELD |
| `scripts/fleet_boundary_check.py:183-194` (B3) | MOVED `:197-208` |
| `.github/workflows/ci.yml:516-530`, `:522-524`, `:530` | MOVED `:533-547`, `:539-541`, `:547`; text unchanged |
| `fleet/v0.2.0` peels to `f26781a` | HELD |

| Cite (read at `0b8e7c0` or `1237753`) | Status at `5d8f693` |
| :--- | :--- |
| `main.go:472-481` (`HasPrompts`) | MOVED `:464-473` |
| `transport.go:94-100` (S12's close) | HELD |
| `cmd/mcp-server-magictools/root.go:21-32`, `:26-32`, `:31` | HELD |
| `main.go:485`; `:487-503`; `:506-507`; `:505-516`, `:505-517` | MOVED `:477`; `:479-495`; `:498-499`; `:497-508`, `:497-509` |
| `main.go:461-465`; `:663-668`; `:676`; `:682-700` | MOVED `:453-457`; `:655-660`; `:668`; `:674-692` |
| `main.go:406-524`; `:447-454`; `:418`; `:423-441`; `:424`; `:443` | MOVED `:398-516`; `:439-446`; `:410`; `:415-433`; `:416`; `:435` |
| `main.go:1228-1232`; `:1608-1621` | MOVED `:1220-1224`; `:1456-1469` |
| `cmd/mcp-server-magictools/proxy.go:477-553` (R20) | CHANGED `:479-556`: the non-200 body is now redacted (0057 D7). Still no re-initialize |
| `internal/logging/logging.go:97-125`, `:307-337`, `:419` | HELD |
| `logging.go:451-478`, `:451-480` (R28's tap) | CHANGED: `:451-467` holds `WireTapWriter`; `WireTapReader` is in `internal/logging/wiretap.go:31-90`, both redacting the user prompt (0057 D7) |
| `internal/util/hfsc/dispatch.go:121`, `:151` | HELD |
| `internal/client/internal_processor.go:30`, `:34`, `:61-88`, `:91`, `:93-96` | HELD (see the R23 fact below) |
| `transport.go:129`, `:182-193`, `:196`; `manager.go:335`, `:355` | HELD |
| `internal/client/sync_manager.go:230` | MOVED `:227` |
| `internal/client/connector.go:59-72`, `:128-157`; `transport_leak_test.go:96`, `:145-148`, `:150-152` | HELD |
| `internal/handler/diagnostic_handlers.go:169-203`, `:188-203` | MOVED `:111-145`, `:130-145`; same behaviour |
| `lifecycle.go:527-528`, `:772-776` | HELD |
| `fleet/cssa/cssamcp/logs_tool.go:104`; `fleet/cssa/query/query.go:22`, `:57`; `fleet/cssa/logs/logs.go:61` | HELD |

#### Step 2: citations, go-mcp-lib (at the `v0.3.0` candidate `0d57bb1`, not the tag)

| Cite (revision) | Status at `0d57bb1` |
| :--- | :--- |
| `transport/transport.go:25`, `:95` (`573ac17`); `:33`, `:105`, `:107` (`ee7a367`) | MOVED `:26`, `:154`; `:34`, `:152`, `:154` |
| `transport.go:91-95` (`573ac17`) | MOVED `:150-154` |
| `transport.go:44-46` (`v0.1.0`), `:69-71` (`ee7a367`) (`IO`) | MOVED `:116-118`; same signature and close contract |
| `transport.go:41-66`, `:69-79`, `:75-76` (`v0.2.1`) | MOVED `:76-101`, `:104-114`, `:110-111` |
| `internal/transporthandle/io.go:37-45` (`ee7a367`); `:51` (`v0.2.1`) | HELD; CHANGED (the same line also sets `frames.carrier`) |
| `internal/transporthandle/stdio.go:22-26` (`v0.2.1`) | CHANGED `:27-38` (`StdioStreams` added); `Stdio` still reads `os.Stdout` at connect |
| `mcp/resource_error.go:24`; `mcp/transport_lifecycle.go:17`, `:28-42` | HELD |
| `internal/transporthandle/http_server.go:21-35`, `:95-100`, `:129-145` | HELD |
| `mcp/server.go:67-73`, `:199-200`, `:195-216` | MOVED `:69-75`, `:237-238`, `:233-254`; still no `Logging` capability |
| `mcp/server.go:33-79` (`ServerOptions`, "no such hook") | CHANGED `:35-109`: `Initialized` is there now (0036) |
| `mcp/tools.go:229-240` | MOVED `:234-245` |

#### Step 2: asserted facts that changed

- **R23's input is wrong about today's behaviour.** It says unknown message types are skipped
  (`internal_processor.go:93-96`). The error is built as `unknown message type: ...` (`:31`) and matched as `Unknown
  message type` (`:93`), case-sensitive, so the skip never runs: a decode failure ends the read loop
  (`transport.go:133-136`). Only `internal_processor_test.go:50` reaches the branch. The row's outcome ("no host code
  skips it") does not rest on the claim.
- **Test files importing mcplib.** The grounding says 2. By import declarations it is 1 (`internal/util/io_test.go`);
  `internal/provider/imports_test.go` and `internal/handler/recall_removal_test.go` only name the path in strings.
- **Fleet tags.** `fleet/v0.4.0` now exists (`885fb72`, go-mcp-lib `v0.2.0`, go-sdk `v1.8.0`); `fleet/` at `5d8f693`
  differs from it in one test file. R3 still needs a new tag after S2 step 1a. The root `go.mod` still requires mcplib
  `v1.4.1` and go-sdk `v1.6.1` and no fleet module.

#### Step 3: import counts

By import declarations, `fleet/` and `internal/forks` excluded; the scratch counter gave the MADR's 38 and 54 at
`753abd4`.

| Imports | Drafted | Re-ground `0b8e7c0` | `5d8f693` |
| :--- | :--- | :--- | :--- |
| go-sdk, production | 38 | 34 | **33** |
| go-sdk, test | 54 | 53 | **59** |
| mcplib, production | 7 | 5 | **4** |
| mcplib, test | 2 (1 by declarations) | 1 | **1** |

The four mcplib production files are `cmd/mcp-server-magictools/main.go` (R7), `internal/client/sync_save_helpers.go`
(R10), `internal/handler/diagnostic_handlers.go` (R18) and `internal/logging/buffer.go` (R29), as 0062's note said.

#### Steps 4 and 7: go-mcp-lib at the `v0.3.0` candidate, not the tag

`go doc` at `0d57bb1`:

- `transport.IO(reader io.ReadCloser, writer io.WriteCloser, options *Limits) (Handle, error)`: "Their Close methods
  must unblock pending IO; processes remain caller-owned."
- `ClientSession.Close`: the drain is bounded at 5 s; then the carrier is aborted and the call returns `ErrCancelled`
  wrapping `context.DeadlineExceeded`. Once the carrier's own close has started, `Close` waits for it without a bound.
- go-sdk pin: `v1.9.1` (`go.mod:7`).
- `transport.StdioStreams(in, out *os.File, limits *Limits)`, `ServerOptions.Initialized func(context.Context,
  *ServerSession)`, `Server.NotifyToolsChanged()` and `ServerOptions.DeclarePrompts` are all present, with the
  behaviour R7, R16, R21 and R27 state.
- `Server.HTTPHandler(*HTTPServerOptions)`: `JSONResponse`, `Limits`, `TrustedOrigins`, `Middleware`,
  `LegacySessionTimeout`. The timeout: zero selects 30 min, a negative value is refused, any positive value is taken
  (`http_server.go:188-196`).

#### Steps 5 and 6

Step 5 is struck (deviation 1). Step 6: the `publish` job's `uses:` line is `.github/workflows/ci.yml:547`, still
mcplib's workflow at `8d4d89ff34ff79c1ed65f223cc3d83b3ec0550aa`. W1 is ruled (option 1).

#### Step 8

**`ActiveSessions` (R21).** Two production lookups, both tolerate a miss, so R21's stop does not fire.
`internal/handler/list_tools_handler.go:119` returns the tools unchanged. `internal/handler/align_tools_helpers.go:310`
creates a cache and **stores** it, under `active-session` when the request has no session id (`:305-315`). So a
sessionless `align_tools` call leaves a shared entry that no session close reaps (open case 3).

**Close bound (R25).** Determination: **no host backstop is needed.** The library bounds the drain; what runs after the
carrier's close starts is the firewall and filter close (log sink flush and close, pipe close) and the stdin close,
none of which waits on the child. So S1 removes the host timer, both values: the 5 s and the 500 ms for an exited child
(`connector.go:63-72`, 0040 S7), which would undercut the drain. `ping_restart_test.go:289-309` pins those values and
is retired with it. Cost: a hung log flush would hold teardown before the process kill. R25 asks for this as a dated
note on the MADR row; this pass did not edit the MADR, so that note is owed.

**Configured children (R23).** None is known to depend on the repairs; none was run.

- Templates (`internal/config/templates.go`): eight Go servers; `git` (the Python `mcp_server_git` module), `github`
  (the Node `@modelcontextprotocol/server-github` package) and `glab` (a custom Python wrapper), the last three
  `disabled: true`. The wrapper's conformance cannot be read from the configuration.
- This macOS machine's `servers.yaml`, read only: `duckduckgo` (disabled; built on go-mcp-lib `v0.2.0`, go-sdk
  `v1.8.0`), `recall`, `seq-thinking`, `socratic-thinker` (go-sdk `v1.6.1`), by `go version -m`. SDK-built servers
  send `protocolVersion`, `capabilities`, `serverInfo` and `jsonrpc`.
- Other hosts' `servers.yaml`: not read: on another host.
- The outbound `jsonrpc` repair is covered by the SDK's encoder, which always writes the member.

**Unknown message types at `0d57bb1` (R23).** A frame that is not a JSON-RPC 2.0 request, notification or response
fails the connection (`mcp.ErrProtocol`); nothing is skipped (`internal/transporthandle/era.go:215-228`,
`stream.go`). The host firewall drops most such frames first. These pass the firewall's checks or lie outside them and
end a `v0.3.0` session: `"error": null` beside a `result`; `"result": null`; a `result` or `params` that is not an
object (the first three checked with a scratch decode of the library's envelope type); input strict JSON refuses; a
frame over 4 MiB (`mcp.ErrResourceLimit`).

**Error-text matches in `internal/client` (R24).** `manager.go:335` (`"timeout"`), `manager.go:355` (`"EOF"`),
`sync_manager.go:227` (`"connection refused"`, `"EOF"`), `internal_processor.go:93` and `transport.go:109` (the last
two go with `DecoderConnection`). For matches outside that package see Contradiction 1. The error names R24 cites exist
at `0d57bb1`: `mcp.ErrCancelled`, `mcp.ErrResourceLimit`, `transport.ErrInterrupted`, `transport.ErrExec`.

**`generate_audit_report.go` (R19).** Absent.

**IPC handler's long timeout (R20).** Chosen: `LegacySessionTimeout` = **24 h**. It stands in for today's "never"; it
is far above the proxy's 10 min request timeout; an expiry costs one re-initialize; go-sdk `v1.9.1` pauses the idle
timer while a POST is in flight (`mcp/streamable.go:98-135`).

#### Open cases no row covers (for the owner, not built)

1. **A 2026-07-28 client behind the stdio proxy (R20).** The proxy sends neither `MCP-Protocol-Version` nor
   `Mcp-Method`. The library routes a POST whose `_meta` names a protocol version to the modern path and answers HTTP
   400, "missing MCP-Protocol-Version header" (`internal/transporthandle/era_http.go:41-57`, `:109-112`); the proxy
   returns an error on a non-200 and writes no reply to the IDE. Read in the code, not run.
2. **The muxes' `Limits` (R20).** No row says what they are. The 4 MiB default bounds request bodies (413) and replies
   (a larger result is replaced by an error).
3. **A sessionless `align_tools` call (R21).** It stores a cache entry, where R21 and
   `TestModernHTTPCallRunsWithoutSessionCache` expect none.
4. **A wire rejection's class (R23, R24).** A non-conforming child surfaces as `mcp.ErrProtocol`, which R24's list does
   not name. A child with no `jsonrpc` member never reaches the library: the firewall drops its frames, so it fails by
   the connect deadline.

#### Notes for S1

- A `v0.3.0` client probes `server/discover` before `initialize` (5 s, then `initialize`, when a child stays silent).
- A failed `Connect` closes the claimed transport (`mcp/client.go`, `ConnectWithOptions`), so the host's
  `firewall.Close()` at `lifecycle.go:334` would close the pair a second time; R6 says exactly once.
- Deleting the flush goroutine (R7) also deletes its `exitFunc(2)` (`main.go:494`).
- R28: `RedactUserPrompt` has other callers (`proxy.go`, `proxy_handlers.go`, `proxy_service.go`) and stays.
  `internal/logging/wiretap_test.go` and `internal/handler/wire0057_test.go` test the tap and go with it; 0057 D7 then
  wants a dated note.
- `TestNoMcplibImports` replaces 0062's `TestMcplibOnlyInS4Files`
  (`internal/handler/recall_removal_test.go:153`) and must parse import declarations.

#### Commands and exits

Work ran in a scratch clone at `5d8f693`; the two live repositories were only read (`git` and `go doc`). The three
scratch tools (mapper, import counter, server-list reader) and their self-tests exited 0. In the clone,
`make check-records` exited 0 and `make markdownlint` exited 0 (154 files, 0 issues); the commit is gated on the same
two checks of the staged tree. No test suite ran.

### Disposition, 2026-12-31 (record pass 6)

The owner ruled S0 pass 1's findings (MADR record pass 6, verbatim there). Records only; no code, test or module file
changed, and no phase ran.

| S0 finding | Ruling or source | Row | Applied here |
| :--- | :--- | :--- | :--- |
| Contradiction 2 (a peer's JSON-RPC code) | "Ship v0.3.0, accessor in v0.3.1 (Recommended)" | R30 (new), R14 note | G8; S1 step 3a; S2 step 1a note; Row-to-test map; Completion Criteria |
| Contradiction 1 (message matching outside `internal/client`) | "Widen R24, port all 3 in S4" | R31 (new), R24 note; 0057 D38 and D8 amended | Scope; S1 steps 2 and 3; Row-to-test map |
| Open case 1 (a 2026-07-28 client behind the stdio proxy) | "Record pass: 4 new rows (Recommended)"; no record settles the outcome | R32, **open** | G7; S1 rows; Row-to-test map |
| Open case 2 (the muxes' limits) | the same; 0044 G7 governs it | R33 (new) | S1 steps 2 and 3; Row-to-test map |
| Open case 3 (a sessionless `align_tools` call) | the same; R21 governs it | R34 (new) | S1 steps 2 and 3; Row-to-test map |
| Open case 4 (`mcp.ErrProtocol`'s class) | the same; R23 and R24 govern it | R35 (new), R24's list | S1 steps 2 and 3; Row-to-test map |
| Step 8, close bound | S0's reading, owed as a note | R25 note | S1 steps 2 and 3; Row-to-test map |
| Step 2, the unknown-message-type claim | fact correction | R23 note | none |
| Step 8, the IPC timeout | S0's chosen 24 h, overridable | R20 note | S1 step 3; Row-to-test map |

Not applied: R32's build, which waits on its ruling. G3 (go-mcp-lib `v0.3.0`) and G8 (~~`v0.3.1`~~ `v0.4.0`, record pass 7) are not met. S0's
exit stands as recorded: its contradictions are now ruled, and S1 starts once G3, G6 and G7 hold.

### Disposition, 2026-12-31 (record pass 7)

The owner ruled R32 and each error class of R31 (MADR record pass 7, verbatim there). Records only; no code, test or
module file changed, and no phase ran.

| Ruling | Verbatim | Row | Applied here |
| :--- | :--- | :--- | :--- |
| R32, a 2026-07-28 client behind the stdio proxy | "Serve both eras (Recommended)" | R32 decided; R36 (every relayed request answered) and R37 (SSE failure keeps the proxy's exit) added | G7; Scope; Goal; S1 rows, step 2 tests and step 3 port; Row-to-test map |
| 1. `mcp.ErrProtocol` | "SERVER_UNAVAILABLE (Recommended)" | R31 | S1 step 2 (`TestClassifyErrorTypedOnly`) |
| 2. Transport kinds | "All SERVER_UNAVAILABLE (Recommended)" | R31 | the same |
| 3. `mcp.ErrResourceLimit` | "CONTEXT_OVERFLOW (Recommended)" | R31 | the same |
| 4. Fallback | "TOOL_ERROR (Recommended)" | R31 | the same |
| 5. `mcp.ErrOverload` | "SERVER_UNAVAILABLE (Recommended)" | R31; 0057 D8 and D38 notes | S1 steps 2 and 3; Row-to-test map |
| 6. Caller cancelled | "No learning sample (Recommended)" | R31; R38 added; 0057 D8 note | Scope (in and out); S1 steps 2 and 3; Row-to-test map |
| 7. Taxonomy `PipeError`, `ConnectionRefused` | "As the record pass says (Recommended)" | R31 | S1 steps 2 and 3 (`TestErrorTaxonomyTyped`) |
| 8. Taxonomy sentinels | "Accept (Recommended)" | R31 | S1 step 3 (the execution record names any unreachable bucket) |
| go-mcp-lib accessor release | go-mcp-lib 0037 as ruled: `v0.4.0`, `func WireCode(err error) (code int64, ok bool)`, exported constants | R30, R14 | G8; Goal; Scope; S1 step 3a; S2 step 1a; Row-to-test map; Completion Criteria |

Not applied: every phase; G3 (go-mcp-lib `v0.3.0`) and G8 (`v0.4.0`) are not met. G1 and G7 are met.

### Disposition, 2026-12-31 (record pass 8)

The owner ruled R37 and R38's reach (MADR record pass 8, verbatim there). Records only; no code, test or module file
changed, and no phase ran.

| Ruling or finding | Verbatim or source | Row | Applied here |
| :--- | :--- | :--- | :--- |
| R37, a failure after the server's SSE stream has started | "Reply, keep the proxy running" (the exception rejected) | R37 re-decided; R36 note | Scope; Goal; S1 rows, step 2 tests, step 3 port, step 3a; Row-to-test map |
| R38, how far the cancel's skip reaches | "Keep as recorded (Recommended)" | R38 note and counters leg | S1 step 2; Row-to-test map |
| What R37's ruling needs, from the code | `proxy.go` at `806c19c`; go-mcp-lib at `0d57bb1` | R39 to R43 (new) | S1 rows, steps 2, 3 and 3a; G8 note; Row-to-test map; Completion Criteria |
| A listen under the 10 min request timeout | found while writing R37 down; no ruling settles it | R44, **open** | G1; G7; Row-to-test map |

Not applied: every phase; R44's build, which waits on its ruling. G1 and G7 are not met while R44 is open; G3 and G8
are not met.

### Disposition, 2026-12-31 (record pass 9)

The owner ruled R44 (MADR record pass 9). Records only; no code, test or module file changed, and no phase ran.

| Ruling or finding | Verbatim or source | Row | Applied here |
| :--- | :--- | :--- | :--- |
| A listen under the 10 min request timeout | "No timeout for listens (Recommended)" | R44 decided; R39 note | G1; G7; S1 rows, step 2 tests, step 3 port, exit; Row-to-test map; Completion Criteria |

Not applied: every phase. G1 and G7 are met; G3 and G8 are not met.
