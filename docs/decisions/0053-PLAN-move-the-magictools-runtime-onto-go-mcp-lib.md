---
status: proposed
date: 2026-12-30
associated-madr: "0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md"
---

# Implement: move MagicTools' MCP runtime onto go-mcp-lib

Associated MADR: [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md)
(~~`proposed`~~ `accepted`, 2026-12-30). Row IDs are that record's. 0044's P6 is cited, not copied. Its steps stay in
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

## Goal

- No root Go file imports `github.com/modelcontextprotocol/go-sdk` or `github.com/maccavelli/mcplib` (R1, R2).
- The root `go.mod` requires the published fleet tag and replaces it with `./fleet`, and requires the same go-mcp-lib tag `fleet/go.mod` requires (R3, R14). *(Record pass 3, 2026-12-30: that tag is `v0.3.0`; `fleet/go.mod` moves to it in this change, and the fleet tag is cut after that move.)*
- go-sdk stays indirect through that tag (R4).
- The log filter and the JSON-RPC firewall still drop a non-JSON child line (R6).
- ~~Recall,~~ The log buffer, stdio mode and the optional-field predicate no longer use mcplib (R7 to R11). *(2026-12-23: Recall struck; R8 is out of scope by the owner's ruling "Keep mcplib's RecallClient, drop R8 (Recommended)", Deviation 1, so Recall keeps mcplib's client.)*
- 0044's P6 has landed in the same change, including the one deletion of `LoggingMessageHandler` (R5).
- 0048's `root-not-requiring-fleet` case asserts R3, and F5's release check exists.

## Scope

In scope: the root module's MCP runtime, `go.mod`, `go.sum`, the boundary case B3, the release check, and the files 0044's P6 already names, executed here in 0044's order. *Record pass 4, 2026-12-30:* also the service-mode HTTP muxes and `proxy.go` (R20), the initialized hook's body (R21), the deletion of `McpLogHandler`'s client routing (R22), `DecoderConnection` and its repairs and traces (R23, R26), error classification in `internal/client` (R24), `connector.go`'s close bound (R25), the boot list-changed signal (R27), and MagicTools' in-process CSSA engine with `logs.Handler` and `get_internal_logs` through `cssamcp` (R18). *Record pass 3, 2026-12-30 (R14):* also `fleet/go.mod` and `fleet/go.sum` (go-mcp-lib `v0.2.0` to `v0.3.0`, go-sdk `v1.8.0` to `v1.9.1` indirect), the `fleet/CHANGELOG.md` entry for that bump, and the fleet tag cut after it (its version follows the fleet CHANGELOG, 0044 F6 and 0046 Y6 and K6; the tag needs the owner's word in that turn).

Out of scope:

- 0044's PS and P1 to P5, and the go-mcp-lib records that cut ~~`v0.2.0`~~ *(record pass 3)* `v0.2.0` and `v0.3.0` (go-mcp-lib's 0029 and 0035, among others). This repository does not edit go-mcp-lib.
- *Record pass 3:* rows R16 to R19 until the owner rules them. A ruling adds their steps by amendment. *(Record pass 4, 2026-12-30: R16 to R19 are ruled and their steps added; R28 and R29 are out until ruled.)*
- 0046's CS0 to CS6, except that this change must leave `diagnostic_handlers.go` in the state 0046's CS4 expects to rebase onto: ~~`fleet/diagnostics.RegisterTool`, not `cssamcp`~~ *(record pass 4, R18:* `cssamcp.RegisterInternalLogsTool` over MagicTools' in-process engine; 0046 CS4 rebases onto that, and what else of CS4 moves here is R29). *(Record pass 5: R29 moves only `analyze_system_logs`' read through that engine.)*
- 0047, 0025, 0049, 0050, and duckduckgo.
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
| G1 | This MADR `accepted`, and this PLAN approved | S1 | not yet. W1 is ruled. *Record pass 5:* the MADR is `accepted`; this PLAN is not approved |
| G2 | The owner says `proceed` or `do phase S0` | S0 | not yet |
| G3 | ~~0044's P5 has landed, `fleet/go.mod` requires the go-mcp-lib tag that carries 0024 and 0025, and that tag is pushed (0044 F7, G8; MADR R14)~~ *Record pass 3, 2026-12-30 (R14, "v0.3.0 (Recommended)"):* go-mcp-lib `v0.3.0` tagged and pushed, after go-mcp-lib's `0035-MADR-add-a-root-licence.md` and its `0029-PLAN-fix-stream-large-frame-throughput-and-bounded-session-close.md` Phases 4 and 5 | S1 | ~~not met. 0024 and 0025 are `accepted` and untagged~~ *Record pass 3:* not met. `v0.2.0` and `v0.2.1` are tagged (0044 P5's gate is met: `fleet/go.mod` requires `v0.2.0`); `v0.3.0` is not; 0029's PLAN is `in-progress` with no Phase 4 or 5 pass, and 0035's PLAN is `in-progress`. *Record pass 4, 2026-12-30 (R14, "New record, inside v0.3.0 (Recommended)"):* `v0.3.0` must also carry go-mcp-lib's `0036-MADR-add-stdio-streams-initialized-hook-and-notify-tools-changed.md` (`transport.StdioStreams`, `ServerOptions.Initialized`, `Server.NotifyToolsChanged`); by its row X7, 0029 Phase 4 finishes, 0036 builds, 0029 Phase 4's API check, CHANGELOG and release preparation re-run, then 0029 Phase 5 tags. Not met: 0036 is `proposed`, in go-mcp-lib's working tree |
| G4 | 0044's PLAN is `accepted` | S3, which runs P6 | met |
| G5 | 0049's build, for a Windows primary-bind test that does not skip | such a test, if S3 adds one | 0049's execution record is "Not started". Tests skip, naming 0049 (R13) |
| G6 | *Record pass 3, 2026-12-30.* The landing order: 0057's Phase 3 on `main`, then [0062-PLAN-remove-recall-from-magictools.md](0062-PLAN-remove-recall-from-magictools.md) on `main`, then this change's code phases, then a re-ground | S0's final run, and S1 | not met. 0057 Phase 3 is on a scratch branch; 0062 is `proposed` |
| G7 | *Record pass 3, 2026-12-30.* The owner's rulings on R16 to R19 *(record pass 4: and on R28 and R29)* | S1 | ~~not met. Proposed and open~~ *Record pass 4, 2026-12-30:* R16 to R19 met (ruled 2026-12-30); R28 and R29 not met (open). *Record pass 5:* R28 and R29 met (ruled 2026-12-30) |

S0 does not wait on G3. S1 does. A tree where `fleet/go.mod` still requires `v0.1.0` is not a tree S1 may edit. *(Record pass 3: S1 waits on G3, G6 and G7. Until G3, S0 records `transport.IO` at go-mcp-lib's HEAD and says it is not the tag's.)*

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

Rows R1, R2, R6, R7, R8, R9, R10, R11. Not R3: the root does not require fleet until S2, so this phase's scratch module uses a `replace` only in the test module, not in the root `go.mod`. *Record pass 4, 2026-12-30:* also R16 to R27. R18 imports `fleet/cssa` the way R9 imported `fleet/diagnostics`, through the same test-module `replace` until S2. ~~R28 and R29 are not built until ruled.~~ *Record pass 5:* also R28 and R29.

1. Write `TestNoDirectGoSDKImports` and `TestNoMcplibImports` in `internal/testsafety`. See them fail on this tree.
2. Write `TestChildStdoutFirewallStillDropsBleed`, *(record pass 2)* `TestChildIOCloseUnblocksRead`, `TestChildIOClosedOnHandshakeFailure`, `TestStdioModeUsesTransportStdio`, ~~`TestRecallCallsUseFleetClient`~~ *(struck 2026-12-22, deviation 1)*, ~~`TestDiagnosticToolUsesFleetBuffer`~~ *(record pass 4: struck, R9 superseded by R18)*, `TestOptionalTelemetryFieldsUnchanged` and `TestStringValueLocalOrAbsent`. See each fail on its plant, in a scratch copy.
   *Record pass 4, 2026-12-30:* also `TestStdioModeRepliesOnRealStdout` (R7), `TestPromptsCapabilityAdvertised` ported (R16), `TestTeardownDoesNotLeakTransportGoroutines` ported (R17), `TestServiceIDEHandlerSessionTimeout`, `TestServiceIPCHandlerJSONLongTimeout`, `TestServiceOuterLayersWrapHTTPHandler` and `TestProxyReinitializesOn404` (R20), `TestStdioBootStartsOnFirstHandshake`, `TestSessionCacheCreatedAndReaped` and `TestModernHTTPCallRunsWithoutSessionCache` (R21), `TestNoClientLogNotifications` (R22), `TestNonConformingChildReported` and `TestChildFramesCarryJSONRPC` (R23), `TestChildErrorClassification` and `TestNoErrorTextMatching` (R24), `TestHostCloseBoundAboveLibraryDrain` (R25), `TestWireTapRedactsArguments` (R26) and `TestBootSignalsToolsChanged` (R27). *Record pass 5:* `TestWireTapRedactsArguments` is struck; write `TestNoStdioWireTap` (R28), `TestAnalyzeSystemLogsReadsCSSA` and `TestNoGlobalLogBuffer` (R29). Each runs over an in-process pipe pair, an `httptest` server or a child the test starts itself (0010), with an injected boot function, dialer or clock where it waits; no test decides by elapsed time. R17's, R21's and R27's tests repeat under `GOMAXPROCS=2 go test -race -count=50` on this macOS machine through `~/.agents/skills/available-dev-hosts/scripts/run-heavy` before the commit, and on the Linux machine in the pre-push run.
3. Port production files off go-sdk and mcplib until those tests pass:
   - the server at `main.go:407` becomes `go-mcp-lib/mcp.NewServer`;
   - ~~child sessions use `transport.Command` only if the firewall and the log filter still sit on the child's stdout (R6). If the tagged constructor has no such place, stop. Do not delete `newJsonRPCFirewall`;~~ *record pass 2:* the host keeps spawning the child (`lifecycle.go:540-578`); `DecoderTransport` is replaced by `transport.IO(firewall, stdin, &limits)`, with the log filter and `newJsonRPCFirewall` kept on the child's stdout, the firewall's `Close` closing the stdout pipe, and the failure paths closing the pair once and reaping the child (R6). Do not delete `newJsonRPCFirewall`;
   - stdio mode uses `transport.Stdio` (R7);
   - ~~Recall call sites use `fleet/recall` (R8);~~ *(struck 2026-12-22, deviation 1)*
   - ~~`GlobalLogBuffer` becomes `diagnostics.NewBuffer`, and `get_internal_logs` becomes `diagnostics.RegisterTool` (R9);~~ *record pass 4 (R18):* MagicTools constructs its in-process `cssa.Engine`, puts `logs.NewHandler` on the slog chain, and registers `get_internal_logs` with `cssamcp.RegisterInternalLogsTool` over `query.NewReader`; ~~`GlobalLogBuffer` and `analyze_system_logs` wait for R29's ruling;~~ *record pass 5 (R29):* the engine is the smallest the `query.Reader` needs, `analyze_system_logs` reads through that reader instead of tailing the file, and `GlobalLogBuffer`, its slog handler (`logging.go:111-112`) and `internal/logging/buffer.go` are deleted;
   - *record pass 4:* stdio mode serves over `transport.StdioStreams(realStdin, realStdout, &limits)` and the mcplib pipeline and its flush goroutine are deleted (R7; ~~the wire tap's place waits for R28~~ *record pass 5 (R28):* `WireTapReader`, `WireTapWriter` and the tap at `main.go:505-517` are deleted, with nothing in their place); `newServerOptions` sets `DeclarePrompts: true` (R16); the `InitializedHandler` body moves to `ServerOptions.Initialized`, boot started in a goroutine (R21); `McpLogHandler`, its per-session routing and its reaper are deleted (R22); `DecoderConnection`, its repairs, its raw-frame traces and 0040 S12's fix are deleted, with a dated note on 0040's row S12 (R17, R23, R26); error classification moves to `errors.Is` (R24); the host close bound follows S0's reading (R25); the dummy tool becomes `NotifyToolsChanged` (R27);
   - *record pass 4:* both service-mode muxes serve `Server.HTTPHandler` inside the kept auth, readiness and rate-limit layers, with R20's timeouts; the event store is deleted; `proxy.go` re-initializes once on a 404 (R20);
   - the four optional-field names move to `internal/client` (R10);
   - `StringValue` becomes local, or is absent if `generate_audit_report.go` is already gone (R11).
4. Port the test files in the same change. A test that needs a live path sets K3's fourteen variables (R15).

Files: the 38 production and 54 test files S0 counted, plus `internal/logging/buffer.go`, `internal/util/io_test.go`, and the new tests. S0's count is the list. A file outside that list which still imports go-sdk or mcplib is in scope; the exit test is the import scan, not the count.

Exit: R1, R2 and R6 to R11 green, plants caught. *(Record pass 5: also R28 and R29.)* *(Record pass 4: and R16 to R27, each test seen failing on its plant; the repeat-race runs pass.)* ~~R6's stop, if it fires, is a deviation. S2 does not start on a stopped R6.~~ *Record pass 2:* R6 has no stop; a `transport.IO` at the tag that differs from the MADR's grounding (parameters or close contract) stops the phase as a changed fact.

### Phase S2: the module graph and the boundary case

Rows R3, R4, R14.

1a. *Record pass 3, 2026-12-30 (R14):* in `fleet/`, move the go-mcp-lib requirement from `v0.2.0` to `v0.3.0` and run `go mod tidy` there; record the go-sdk edge it brings (`v1.9.1` indirect). Add the bump to `fleet/CHANGELOG.md` under its unreleased heading. Run the fleet module's tests through `~/.agents/skills/available-dev-hosts/scripts/run-on-host` (a heavy run), output to a file and the exit status captured before any filter. A fleet test that fails on `v0.3.0` and passed on `v0.2.0` stops the phase as a deviation.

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
| R14 | G3's prerequisite check, including the three 0036 names at the tag | S0, S1 |
| R15 | 0044's `TestTestsIsolateFromLiveService`, extended to this change's tests | S3 |
| R16 | `TestPromptsCapabilityAdvertised` (ported) | S1 |
| R17 | `TestTeardownDoesNotLeakTransportGoroutines` (ported; repeat-race) | S1 |
| R18 | `TestInternalLogsToolIsCSSA`; the lint run with no SA1019 | S1 |
| R20 | `TestServiceIDEHandlerSessionTimeout`, `TestServiceIPCHandlerJSONLongTimeout`, `TestServiceOuterLayersWrapHTTPHandler`, `TestProxyReinitializesOn404` | S1 |
| R21 | `TestStdioBootStartsOnFirstHandshake`, `TestSessionCacheCreatedAndReaped`, `TestModernHTTPCallRunsWithoutSessionCache` (repeat-race) | S1 |
| R22 | `TestNoClientLogNotifications` | S1 |
| R23 | `TestNonConformingChildReported`; `TestChildFramesCarryJSONRPC` | S1 |
| R24 | `TestChildErrorClassification`; `TestNoErrorTextMatching` | S1 |
| R25 | `TestHostCloseBoundAboveLibraryDrain` (R17's test is the behaviour leg) | S1 |
| R26 | ~~`TestWireTapRedactsArguments`~~ *(record pass 5: R28's `TestNoStdioWireTap`)* | S1 |
| R27 | `TestBootSignalsToolsChanged` (repeat-race) | S1 |
| R28 | `TestNoStdioWireTap` (static and behaviour legs; plants: tap types re-added, a middleware tap added) | S1 |
| R29 | `TestAnalyzeSystemLogsReadsCSSA`; `TestNoGlobalLogBuffer` (plants: file tail restored, a filter dropped, `GlobalLogBuffer` re-added) | S1 |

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
