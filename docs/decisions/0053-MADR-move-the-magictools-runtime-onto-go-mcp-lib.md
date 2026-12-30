---
status: proposed
date: 2026-12-30
decision-makers: repository owner
consulted: "0043-REPORT D2, D3, D4, D6 and D7 item 4, re-read 2026-12-17; 0044-MADR rows K1, F5, F7, L8, P12, I4 and G7; 0046-MADR rows K1 and Y5; 0048-MADR row B3 and scripts/fleet_boundary_check.py; this repository at 753abd4; go-mcp-lib at 573ac17 (0024 and 0025 accepted, untagged); mcplib v1.4.1 as required by go.mod; record pass 2 (2026-12-18): the owner's ruling of 2026-12-18 on row R6 (quoted in More Information), go-mcp-lib at its tag v0.1.0 and at ee7a367 (transport/transport.go, internal/transporthandle/io.go, mcp/resource_error.go, its 0024 PLAN's execution record), and this repository at 753abd4 (internal/client/lifecycle.go:311-321,540-578); record pass 3 (2026-12-30): the owner's ruling of 2026-12-30 on R14 (quoted in More Information), the PLAN's re-ground of 2026-12-30 at 0b8e7c0, go-mcp-lib's tags v0.2.0 and v0.2.1 and its records 0029-MADR-fix-stream-large-frame-throughput-and-bounded-session-close.md, 0032-MADR-move-the-go-sdk-pin-to-1-9-1.md and 0035-MADR-add-a-root-licence.md, 0056-MADR row D37 and 0040-MADR row S12"
informed: "0044 and 0046, whose P6, CS4 and CS5 wait on this pair; 0048, whose boundary case B3 this record amends when it lands"
---

# Move MagicTools' MCP runtime onto go-mcp-lib in the change that requires fleet

## Context and Problem Statement

MagicTools still speaks MCP through `github.com/modelcontextprotocol/go-sdk`
v1.6.1 and `github.com/maccavelli/mcplib` v1.4.1. The fleet module that is
meant to replace the mcplib helpers already lives in this repository, and
the root module does not require it. HFSC still arrives as log notifications
on the go-sdk handler. go-mcp-lib has no such handler, by owner ruling, so a
runtime move that landed alone would drop HFSC on the floor.

[0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
named this stage S4 and kept it a separate record pair from the fleet move
(D7 item 4). The owner has since ruled the landing, in
[0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
row K1, verbatim: "One S4 change carries the runtime move, the root require,
HFSC P6 and the shared handler deletion; then CSSA CS4, then CS5." This
record is that pair. It does not re-decide K1, F5, P12 or 0046's cutover.
It specifies the runtime move those rows left unnamed.

### Grounding facts

Read at this repository's `753abd4` unless another revision is named.
`git diff --stat 8418c2a..753abd4` outside `docs/` is `CLAUDE.md` only.

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| Runtime | The root requires `github.com/maccavelli/mcplib v1.4.1` and `github.com/modelcontextprotocol/go-sdk v1.6.1`. It does not require go-mcp-lib or the fleet module | `go.mod:19-20` |
| Fleet module | `github.com/maccavelli/mcp-server-magictools/fleet` is published as `fleet/v0.2.0` (peeled `f26781a`). It requires go-mcp-lib `v0.1.0`. It has no `hfsc/` and no `cssa/` | `fleet/go.mod:1,5`; `git rev-parse 'fleet/v0.2.0^{commit}'` |
| go-sdk files | 38 production Go files and 54 test Go files under this module import go-sdk, excluding `internal/forks`. The same counts 0043 D2 recorded | a walk of `*.go` at `753abd4` |
| mcplib files | 7 production Go files and 2 test Go files import mcplib. 0043 D2 counted symbols, not files, and named one test file; `internal/provider/imports_test.go` is the second | the same walk |
| Server | The process builds a go-sdk server | `cmd/mcp-server-magictools/main.go:407-410` |
| Child transport | A log filter and a JSON-RPC firewall wrap the child's stdout, then a `DecoderTransport` is connected. Restart policy is the host's | `internal/client/lifecycle.go:311-330`; `internal/client/transport.go:23-32` |
| Log handler | `LoggingMessageHandler` routes `HFSC_LLM_TRACE\|` and `HFSC_STREAM\|` / `HFSC_FINALIZE\|` | `internal/client/lifecycle.go:292-308` |
| Boot order | `startBackgroundWorkers` and `executeBootSequence` run before `ipc.ListenPrimary` | `cmd/mcp-server-magictools/main.go:528-534` |
| Boundary | `root-not-requiring-fleet` fails if the root `go.mod` names the fleet module or the root build lists a fleet package. 0048 row B3 says the S4 record amends that case | `scripts/fleet_boundary_check.py:183-194`; 0048-MADR row B3 |
| Publish pin | The `publish` job calls mcplib's reusable workflow at commit `8d4d89ff34ff79c1ed65f223cc3d83b3ec0550aa`, commented as mcplib v1.4.1. 0043 D2 cited this pin at `ci.yml:410`; it is now `:530` | `.github/workflows/ci.yml:516-530` |
| go-mcp-lib tag | Tags are `v0.1.0` and `fleet/v0.1.0` only. 0024 and 0025 are `accepted`. ~~Phase 1 of 0024 has not started.~~ `v0.2.0` is not tagged. `transport.Command` and `transport.Stdio` exist. ~~`transport.StdioWithLimits` does not~~. *Record pass 2, 2026-12-18:* the struck words are stale. At go-mcp-lib's `main` `ee7a367` (equal to `origin/main`, in no tag), 0024's execution record has Phases 0 to 2 done and Phase 3 not exited; `transport.StdioWithLimits(*Limits) (Handle, error)` exists and ships when `v0.2.0` is tagged; `mcp.ResourceError` exists too. The tags are unchanged | go-mcp-lib at `573ac17`; `transport/transport.go:25,95`. *Record pass 2:* at `ee7a367`, `transport/transport.go:33`; `mcp/resource_error.go:24`; 0024 PLAN `:849-863`; `git tag --contains ee7a367` empty |
| Command's shape | `transport.Command` takes `*exec.Cmd` and `*Limits`. It does not take an `io.Reader`. It does not restart a child | `transport/transport.go:91-95` at `573ac17`; *record pass 2:* `:107` at `ee7a367`, "The transport never restarts a child" (`:105`) |
| IO's shape (record pass 2) | `transport.IO(reader io.ReadCloser, writer io.WriteCloser, options *Limits) (Handle, error)` exists since `v0.1.0`. It "transfers closure of reader/writer to a newline-framed SDK connection. Their Close methods must unblock pending IO; processes remain caller-owned." It returns an error, without taking the pair, for a nil reader or writer or invalid limits | go-mcp-lib `transport/transport.go:44-46` at `v0.1.0`, `:69-71` at `ee7a367`; `internal/transporthandle/io.go:37-45` at `ee7a367` |
| Child spawn today (record pass 2) | The host starts each child itself: `cmd.StdinPipe`, `cmd.StdoutPipe`, `cmd.Start`, and a goroutine that calls `cmd.Wait`. The firewall reads the filtered stdout; `DecoderTransport` takes the firewall as `Reader` and stdin as `Writer` | `internal/client/lifecycle.go:540-578`; `:311-321` |
| Recall calls | This repository calls `Close`, `RecallEnabled`, `Start`, `SaveToRecallWithNamespace`, `CallDatabaseToolE`, `GetOperationalProfile`, `ListSessionsByFilter` and `AggregateSessionFromRecall` | `cmd/mcp-server-magictools/main.go:354,1214-1215,1328,1369,1656,1665,1688`; `internal/intelligence/hydrator_recall_helpers.go:125,206` |
| fleet/recall | `New`, `Run`, `Ready`, `WaitReady`, `Close`, `Call`, `Get`, `List`, `Search`, `Metrics`, `Save`. No method is named `SaveToRecallWithNamespace`, `CallDatabaseToolE`, `GetOperationalProfile`, `ListSessionsByFilter` or `AggregateSessionFromRecall` | `fleet/recall/recall.go:165,190,306,315,338,364,437-471` |
| Log buffer | `GlobalLogBuffer` is `mcplib.NewLogBuffer()`. The slog handler writes it. `RegisterDiagnosticTool` serves it | `internal/logging/buffer.go:6`; `internal/logging/logging.go:111`; `internal/handler/diagnostic_handlers.go:22` |
| fleet/diagnostics | `NewBuffer` is an `io.Writer`. `RegisterTool` takes a go-mcp-lib `*mcp.Server`. 0046's CS4 replaces that registration with `cssamcp` | `fleet/diagnostics/buffer.go:4-9`; `fleet/diagnostics/tool.go:87` |
| Stdio | `mcplib.NewStdioPipeline` flushes on shutdown. `fleet/stdio` says `transport.Stdio` replaces that pipeline, and classifies shutdown itself | `cmd/mcp-server-magictools/main.go:474`; `fleet/stdio/stdio.go:6-16` |
| Optional fields | `mcplib.IsOptionalTelemetryField` is true for `session_id`, `project_id`, `artifact_path` and `context`. go-mcp-lib has no counterpart | mcplib v1.4.1 `input.go:13-24`; `internal/client/sync_save_helpers.go:114` |
| String helper | `mcplib.StringValue` is used once, in `generate_audit_report.go`. 0050-REPORT would delete that file and has not | `internal/handler/generate_audit_report.go:33` |
| Deprecated test helpers | `internal/util/io_test.go` calls `NewEOFDetector`, `NewAutoFlusher`, `NopReadCloser` and `NopWriteCloser`, each marked deprecated. `fleet/stdio` says those four have no counterpart | `internal/util/io_test.go:90-138`; `fleet/stdio/stdio.go:9` |

## Decision Drivers

* K1 already requires one change. A runtime move that lands first drops HFSC, because go-mcp-lib has no log-notification handler (0043 D3; go-mcp-lib 0016 FA14).
* F5 already requires `replace github.com/maccavelli/mcp-server-magictools/fleet => ./fleet` and a `require` of a published `fleet/vX.Y.Z` tag, with a release check that the tag's `fleet/` tree equals `fleet/` at the release commit. A pseudo-version is refused.
* P12, as amended, keeps go-sdk in the binary as `// indirect` through go-mcp-lib. The gate is no direct import, not an empty graph.
* The root and `fleet/go.mod` must require one go-mcp-lib tag. Two versions in one binary is a second runtime, which this move exists to end.
* The JSON-RPC firewall is load-bearing. `transport.Command` does not offer a reader to wrap. Deleting the firewall to make the port compile is not a shortcut. *Record pass 2, 2026-12-18:* `transport.IO` takes the reader, so the firewall stays without a go-mcp-lib change (R6).
* No new module. mcplib helpers that have a fleet or standard-library replacement use it. A four-name predicate with no counterpart is copied into this module.
* 0046's CS4 and CS5 follow this change. They are not in it. 0044's P6 is in it, and stays specified by 0044.

## Considered Options

* One change: go-mcp-lib runtime, fleet `require` and `replace`, 0044's P6, and one deletion of the go-sdk log handler
* Runtime first, HFSC in a later change
* A go-sdk shim that keeps the log handler until HFSC's broker exists
* Keep mcplib for Recall, logs and stdio, and move only the MCP server

## Decision Outcome

Chosen option: "One change: go-mcp-lib runtime, fleet `require` and `replace`, 0044's P6, and one deletion of the go-sdk log handler", because that is the owner's K1 ruling, and the other three drop HFSC, ship a raise on its own, or leave mcplib in the binary this move exists to remove.

This record is `proposed`. Row W1 is decided (owner, 2026-12-17, option 1). *Record pass 2, 2026-12-18:* row R6 is re-decided by the owner ("Amend R6 to use transport.IO (Recommended)"). ~~No row is open.~~ *Record pass 3, 2026-12-30:* row R14 is re-decided by the owner ("v0.3.0 (Recommended)"); rows R16 to R19 are proposed from the PLAN's re-ground and are open. Nothing here is built until the owner accepts this record and approves its PLAN.

~~The change does not start until 0044's P5 has moved `fleet/go.mod` to the go-mcp-lib tag that carries 0024 and 0025, and that tag is pushed. That is `v0.2.0`, or `v0.3.0` if 0025's build stops and 0024 tags alone (0044 row G8, go-mcp-lib 0025 row H26).~~ *Record pass 3, 2026-12-30 (owner ruling on R14, "v0.3.0 (Recommended)"):* 0044's P5 has moved `fleet/go.mod` to `v0.2.0`, which carries 0024 and 0025 and is pushed; that gate is met. The change's code phases now start only after go-mcp-lib `v0.3.0` is tagged and pushed (go-mcp-lib's 0035 licence and its 0029 Phases 4 and 5 come first). This change itself moves `fleet/go.mod` to `v0.3.0` and cuts the fleet tag the root then requires (R3, R14). The root `require`s that same tag. It does not require `v0.1.0` beside it.

What this record decides:

* The serving process is a `github.com/maccavelli/go-mcp-lib/mcp` server. No file in the root module imports `github.com/modelcontextprotocol/go-sdk` or `github.com/maccavelli/mcplib`. go-sdk remains an indirect requirement of go-mcp-lib (0044 P12, amended). The expected `go mod graph` edge is recorded in the change, as 0044 section 2 already requires P6 to record.
* The root `go.mod` gains `require github.com/maccavelli/mcp-server-magictools/fleet <published tag>` and `replace github.com/maccavelli/mcp-server-magictools/fleet => ./fleet`. This record amends `scripts/fleet_boundary_check.py` case `root-not-requiring-fleet` (0048 B3) to assert that pair, and adds the release check 0044 F5 names. 0048's MADR is not rewritten; the case's comment cites this record.
* ~~Child processes are started with `transport.Command`. The host keeps restart policy. The log filter and the JSON-RPC firewall stay in the host. `transport.Command` takes `*exec.Cmd` and no reader, so the phase that would delete `DecoderTransport` stops if the tagged go-mcp-lib still has no place to insert those two readers. Deleting them to finish the port is a deviation, not this decision.~~ *Record pass 2, 2026-12-18 (owner ruling on R6, "Amend R6 to use transport.IO (Recommended)"):* the host keeps starting each child, as it does today: the `exec.Cmd`, its stdin and stdout pipes, `Wait`, stderr handling, shutdown and restart policy stay the host's. The child's stdout passes through the log filter and then the JSON-RPC firewall, and the firewall (as the reader) and the child's stdin (as the writer) are handed to go-mcp-lib's `transport.IO` with the configured `*Limits`. That replaces `DecoderTransport`. `transport.Command` is not used for children, and go-mcp-lib is not asked for a reader hook. The firewall is not deleted to finish the port.
* Stdio mode uses `transport.Stdio`. If 0044's P6, in this same change, sets a non-default frame, it uses the `*Limits` constructor 0024 ships (`StdioWithLimits`, 0044 G7; *record pass 2:* on go-mcp-lib's `main` `ee7a367`, untagged, so it ships in `v0.2.0`).
* *Record pass 2:* 0044 G7's "each Command client's `Limits`" reads, under R6, as each child's `transport.IO` handle's `Limits`. 0044 is not amended by this `proposed` record; the wording follows when this record is accepted. `fleet/stdio.ExpectedShutdown` classifies the error. `NewEOFDetector`, `NewAutoFlusher` and the Nop closers are not reimplemented; `internal/util/io_test.go` drops those four calls.
* ~~Recall calls move to `fleet/recall`. `Start` becomes `Run` plus `WaitReady`. `RecallEnabled` becomes `Ready`. `CallDatabaseToolE` becomes `Call` with the same tool name. `SaveToRecallWithNamespace`, `GetOperationalProfile`, `ListSessionsByFilter` and `AggregateSessionFromRecall` become `Save`, `Call`, `Search` or `List` with the arguments the call site already sends. A call site whose tool has no expression on `fleet/recall` stops the phase. mcplib's `RecallClient` is not wrapped.~~ *Superseded 2026-12-22 by the owner's ruling on R8: magictools keeps calling Recall through mcplib's existing client; this change does not rewrite the eight call sites.*
* `GlobalLogBuffer` becomes a `fleet/diagnostics.Buffer`, written by the slog handler as an `io.Writer`. Until 0046's CS4, `get_internal_logs` is `fleet/diagnostics.RegisterTool`. CS4 replaces that registration, as 0046's shared-file row already says. This change does not import `fleet/cssa`.
* `IsOptionalTelemetryField`'s four names move to a function in `internal/client`, with the same results. No module is added. `StringValue` becomes a local function in `generate_audit_report.go` if that file still exists, and is absent if 0050's removal has landed first. Either starting tree is valid (0044 I4).
* 0044's P6 runs inside this change, after the root module builds against go-mcp-lib and before the change is committed. Its steps, tests and plants stay 0044's. This record does not restate them. The shared go-sdk log handler is deleted once, here, with `handleHFSCChunk` and `handleLLMTrace`, as K1 says. The rest of the trace path is 0046's CS4.
* CSSA's CS4 and CS5, 0047's LV2 and LV3, 0025's phases, 0049's pipe override, 0050's removal, and duckduckgo are not in this change.

### State table

| ID | Input or state | Outcome | Test |
| :--- | :--- | :--- | :--- |
| R1 | A root Go file imports go-sdk | decided — after the change, none do, production or test, any build tag | `TestNoDirectGoSDKImports`. Plant: a scratch `//go:build magictoolstestseam` test importing `go-sdk/mcp` fails |
| R2 | A root Go file imports mcplib | decided — after the change, none do | `TestNoMcplibImports`. Plant: `internal/logging/buffer.go` importing mcplib fails |
| R3 | The root `go.mod` and fleet | decided — `require` of a published `fleet/vX.Y.Z` and `replace => ./fleet`, the same tag `fleet/go.mod` requires of go-mcp-lib. 0048's `root-not-requiring-fleet` is amended to assert that (0044 F5, L8) | the amended `fleet_boundary_check.py` case. Plants: no `require`; a `require` with no `replace`; a pseudo-version; a `require` of a tag other than `fleet/go.mod`'s go-mcp-lib tag. Each fails |
| R4 | go-sdk in the module graph | decided — indirect, through go-mcp-lib, at the version that tag requires. Not deleted (0044 P12, amended) | the `go mod graph` record taken in the change. Plant: the indirect edge absent fails the comparison |
| R5 | The go-sdk `LoggingMessageHandler` | decided — deleted once in this change, with its only callees `handleHFSCChunk` and `handleLLMTrace` (0044 K1). The rest of the trace path waits for 0046 CS4 | 0044's `TestNoLegacyCarrier`. *Verified by* [0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md) |
| R6 | Child stdout; closing a child's session; a failed handshake or a failed `transport.IO` call | ~~decided — the log filter and the JSON-RPC firewall stay in the host. If the tagged `transport.Command` still takes only `*exec.Cmd` and `*Limits`, the phase stops. The firewall is not deleted to finish the port~~ *Record pass 2:* decided (owner ruling, 2026-12-18, verbatim: "Amend R6 to use transport.IO (Recommended)") — the host starts the child and keeps its process: `exec.Cmd`, its pipes, `Wait`, stderr, shutdown and restart policy, as at `internal/client/lifecycle.go:540-578`. The log filter and then the JSON-RPC firewall wrap the child's stdout, as at `:311-316`, and the firewall and the child's stdin go to `transport.IO(reader, writer, *Limits)` (go-mcp-lib since `v0.1.0`; "processes remain caller-owned"), with the one configured frame value (0044 G7). `transport.Command` is not used for children. IO's contract holds: closing the session closes the firewall, and that close unblocks a read pending on the child's stdout. On a failed handshake, or a failed `IO` call (which returns without taking the pair), the reader and the writer are closed exactly once and the child is reaped. The firewall is not deleted to finish the port | `TestChildStdoutFirewallStillDropsBleed`: a non-JSON line on a child's stdout is dropped and the session still reads the next frame. *Record pass 2:* the session is a `transport.IO` handle over the firewall. `TestChildIOCloseUnblocksRead`: closing the session returns a read blocked on a child stdout that sends nothing. `TestChildIOClosedOnHandshakeFailure`: a handshake that fails, and an `IO` call that fails, each leave the reader and the writer closed once and the child reaped. Each test runs over an in-process pipe pair or a child the test starts itself (0010). Plants: the firewall removed, so the line reaches the decoder, fails the first; *record pass 2:* the firewall's `Close` not closing the child's stdout, so the read stays blocked, fails the second; the failure path skipping the close fails the third |
| R7 | Stdio mode | decided — `transport.Stdio`, or `StdioWithLimits` when this change's P6 sets a non-default frame (*record pass 2:* on go-mcp-lib's `main` `ee7a367`, untagged; it ships in `v0.2.0`). `fleet/stdio.ExpectedShutdown` classifies. The four deprecated mcplib helpers are not reimplemented | `TestStdioModeUsesTransportStdio`. Plant: `NewStdioPipeline` restored fails `TestNoMcplibImports` |
| R8 | A Recall call site | out of scope — superseded 2026-12-22. ~~decided — rewritten onto `fleet/recall` as specified above. A tool with no expression stops the phase. No mcplib wrapper~~ `fleet/recall` was deleted (0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md, "Slice acceptance: D18"). Owner ruling, 2026-12-22, verbatim: "Keep mcplib's RecallClient, drop R8 (Recommended)", which read: "magictools keeps calling Recall through mcplib's existing client; 0053 no longer rewrites those eight call sites. Smallest change to 0053." The grounding row for `fleet/recall` above is history | ~~`TestRecallCallsUseFleetClient`, one case per call site listed in the grounding. Plant: `SaveToRecallWithNamespace` left in `main.go` fails~~ no test; the eight call sites stay as they are |
| R9 | `GlobalLogBuffer` and `get_internal_logs` | decided — a `fleet/diagnostics.Buffer` and `RegisterTool`, until 0046 CS4 replaces the registration. This change does not import `fleet/cssa` | `TestDiagnosticToolUsesFleetBuffer`. Plant: `mcplib.RegisterDiagnosticTool` restored fails `TestNoMcplibImports` |
| R10 | `IsOptionalTelemetryField` | decided — a function in `internal/client` with the same four names and the same results. No new module | `TestOptionalTelemetryFieldsUnchanged`. Plant: `artifact_path` removed from the set fails |
| R11 | `generate_audit_report.go` present, or already deleted by 0050 | decided — if present, `StringValue` is local to that file; if absent, no helper is added. 0050's removal is not this record's job (0044 I4) | `TestStringValueLocalOrAbsent`. Plant: an mcplib import added to the file, if the file exists, fails `TestNoMcplibImports` |
| R12 | The `publish` job's mcplib workflow pin | decided (owner, 2026-12-17, option 1) — this change does not edit `.github/workflows/ci.yml:530`. The pin stays `8d4d89ff34ff79c1ed65f223cc3d83b3ec0550aa`. Where the publisher lives after that is [0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md](0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md) (0054 is superseded), and that change is not this one | `TestPublishPinUnchanged`: the `uses:` line is still that SHA. Plant: the line retargeted in a scratch copy of this change fails |
| R13 | 0049 not landed | decided — Windows tests that bind the primary pipe skip, naming 0049, as 0044 K3 already says. This record does not implement 0049 | the skip names 0049. Plant: a Windows primary-bind test that runs against the default pipe name fails 0044's K3 gate |
| R14 | go-mcp-lib ~~`v0.2.0`~~ *(record pass 3)* `v0.3.0` not tagged | ~~decided — this change does not start. P5 and the tag are the gate (0044 F7, G8)~~ *Record pass 3:* decided (owner ruling, 2026-12-30, verbatim: "v0.3.0 (Recommended)") — this change's code phases (S1 to S3) do not start until go-mcp-lib `v0.3.0` is tagged and pushed; go-mcp-lib's `0035-MADR-add-a-root-licence.md` and its `0029-PLAN-fix-stream-large-frame-throughput-and-bounded-session-close.md` Phases 4 and 5 come first. `v0.3.0` gives R6's close tests the bounded `ClientSession.Close` they need (a 5 s drain that returns `ErrCancelled`, go-mcp-lib 0029) and pins go-sdk `v1.9.1` (go-mcp-lib `0032-MADR-move-the-go-sdk-pin-to-1-9-1.md`), so R4's recorded edge reads go-sdk `v1.9.1`. The change moves `fleet/go.mod` from `v0.2.0` to `v0.3.0` and cuts a new fleet tag after that move, which the root requires (R3); S0 records `v0.2.0` and `v0.2.1` as the tags that exist and are not used. Phase S0 is read-only and may run before the tag | the PLAN's prerequisite check (G3). Plants: a root `require` of `v0.2.1` while `fleet/go.mod` requires `v0.3.0` fails R3; a `fleet/go.mod` still on `v0.2.0` beside a root `require` of `v0.3.0` fails R3 |
| R15 | A test resolves the live cache, the primary socket, or the default store root | decided — it sets 0044 K3's fourteen variables with `t.Setenv` before the call. No built binary of this module runs except through the smoke gate | 0044's `TestTestsIsolateFromLiveService`, extended to this change's tests. *Verified by* 0044's PLAN for the gate; this PLAN adds the new tests to its scan |
| R16 | The `prompts` capability with no local prompt (record pass 3, from the PLAN's re-ground of 2026-12-30). 0056 D37 left `newServerOptions` (`cmd/mcp-server-magictools/main.go:472-481` at `0b8e7c0`) setting go-sdk's deprecated `HasPrompts: true` under `//nolint:staticcheck`, with the comment "revisit when 0053 moves the runtime onto go-mcp-lib (0056 D37)"; `PromptsMiddleware` lists and routes the downstream prompts | **open (proposed 2026-12-30)** — proposed: after the change the server still advertises `prompts` in its `initialize` result with no local prompt, through whatever go-mcp-lib `v0.3.0` offers for it, and keeps the default `logging` capability. Question for the owner: if `v0.3.0` has no way to advertise `prompts` with none registered, is that a go-mcp-lib request (that repository's record) or a stop | proposed: 0056's `TestPromptsCapabilityAdvertised` (`removal0056_test.go`, D43), ported to the go-mcp-lib server and kept with its two legs and plants |
| R17 | 0040's teardown leak fix after `DecoderTransport` goes (record pass 3, from the re-ground). 0040 row S12 added `defer close(c.resChan)` to `DecoderConnection.readLoop` (`internal/client/transport.go:94-100` at `0b8e7c0`), pinned by `TestTeardownDoesNotLeakTransportGoroutines` in `internal/client/transport_leak_test.go`, over the filter, firewall, `DecoderTransport` and go-sdk client stack. R6 replaces `DecoderTransport` with `transport.IO` | **open (proposed 2026-12-30)** — proposed: the leak test is ported to the `transport.IO` handle's close (200 sessions torn down at once, no `session close timed out` line, goroutines back at baseline, under `-race -count=50` with `GOMAXPROCS=2`), and S12's fix is deleted with `DecoderConnection`, with a dated note in 0040. Alternative for the owner: retire the test with that note | proposed: `TestTeardownDoesNotLeakTransportGoroutines` over `transport.IO`. Plant: the firewall's `Close` not closing the child's stdout (R6's second plant) also fails it |
| R18 | R9's call of the deprecated `fleet/diagnostics.RegisterTool` (record pass 3, from the re-ground). Since CS3, `fleet/diagnostics/tool.go:93` is marked `Deprecated:` in favour of `cssamcp.RegisterInternalLogsTool` (0046 O5, Y10), and golangci-lint's staticcheck reports SA1019 on a root call of it | **open (proposed 2026-12-30)** — question for the owner: (a) keep R9 and suppress SA1019 at the one call with its reason (0046 CS4 replaces it); (b) move `get_internal_logs` to `cssamcp` in this change, which pulls part of 0046 CS4 into S4 and reverses R9's "does not import `fleet/cssa`" | proposed: R9's `TestDiagnosticToolUsesFleetBuffer`, and a lint run over the changed packages with no unexplained SA1019 |
| R19 | R11's branch at `0b8e7c0` (record pass 3, from the re-ground) | **open (proposed 2026-12-30)** — proposed: `internal/handler/generate_audit_report.go` is gone (0056), so R11 takes its "absent" branch: no `StringValue` helper is added, and `TestStringValueLocalOrAbsent` asserts the absent case only. To be confirmed at S0 | proposed: `TestStringValueLocalOrAbsent`, absent leg. Plant: a `StringValue` helper added anywhere in the root fails it |

## Consequences

* Good, because the binary has one MCP runtime, and HFSC does not stop in the gap between the runtime move and P6.
* Good, because the fleet requirement uses the mechanism the owner already ruled, and the boundary check stops matching a tree the change has left behind.
* Bad, because the change is large: 38 production files and 54 test files import go-sdk today, and it cannot be split into a releasable prefix without dropping HFSC or shipping the go-sdk raise alone.
* ~~Bad, because `transport.Command` may not accept the firewall. R6 stops the phase rather than deleting the check. That can send a request back to go-mcp-lib, which this repository does not edit.~~ *Record pass 2, 2026-12-18:* Neutral, because R6 now uses `transport.IO`, which takes the firewall as its reader, so no go-mcp-lib change is needed. The host keeps the child's process lifecycle it owns today; go-mcp-lib `Command`'s shutdown sequence and stderr hook are not used, and the host's own are kept.
* Neutral, because CSSA, log-level control, 0025, 0049 and 0050 stay on their own records. This change does not make them smaller.
* *Record pass 3, 2026-12-30:* Bad, because S4's code phases now wait for go-mcp-lib `v0.3.0` (its 0035 licence and 0029 Phases 4 and 5), and the change grows by a `fleet/go.mod` bump and a fleet tag. Good, because R6's close tests are written once against the bounded close and the go-sdk version the change ships with.

### Confirmation

* Row W1 is ruled (owner, 2026-12-17, option 1). *Record pass 2:* row R6 is ruled (owner, 2026-12-18, "Amend R6 to use transport.IO (Recommended)"). This record stays `proposed` until the owner accepts the runtime decision. ~~No row is open.~~ *Record pass 3, 2026-12-30:* R14 is re-ruled ("v0.3.0 (Recommended)"); R16 to R19 are open until the owner rules them.
* The PLAN's Phase 0 re-grounds every cited line at the head it starts from, and re-counts the go-sdk and mcplib files. A count other than 38 and 54, or 7 and 2, is recorded. It does not by itself reopen a row: R1 and R2 assert zero, not those counts (0044 I4).
* `TestNoDirectGoSDKImports` and `TestNoMcplibImports` are seen failing on today's tree and passing on the changed tree.
* 0044's P6 tests are seen failing and then passing inside the same change, under 0044's PLAN. This record does not copy them.
* `python3 scripts/fleet_boundary_check.py` exits 0 with the amended B3 case. A scratch root `go.mod` without the `replace` fails that case.

## Pros and Cons of the Options

### One change: go-mcp-lib runtime, fleet `require` and `replace`, 0044's P6, and one deletion of the go-sdk log handler

The owner's K1 ruling. This record.

* Good, because HFSC's receive path and the runtime that cannot carry it leave in the same change.
* Good, because the fleet requirement cannot ship before the runtime move, which is the rule P12 was amended to keep.
* Bad, because the change touches the server, the child transport, Recall, logging and the module graph together, and a revert is the whole change.

### Runtime first, HFSC in a later change

* Good, because the go-sdk port could land and be tested before HFSC's broker exists.
* Bad, because go-mcp-lib drops log notifications on purpose, so HFSC would stop until P6. 0043 D3 already rules this out.

### A go-sdk shim that keeps the log handler until HFSC's broker exists

* Good, because the receive path would keep working through the port.
* Bad, because it is an interim go-sdk binding, which 0044 P12 forbids, and it keeps the dependency this move removes.

### Keep mcplib for Recall, logs and stdio, and move only the MCP server

* Good, because ~~`fleet/recall` is not a drop-in for eight call sites, and~~ the log buffer's type changes. *(2026-12-22: the `fleet/recall` clause is struck; the package is deleted and R8 is superseded.)*
* Bad, because mcplib stays in the binary, and its go-sdk types would still cross the boundary the port is cutting.

## More Information

**Row W1, decided 2026-12-17.** The owner chose option 1: this change does not edit the pin. The three options, and why the other two lost:

* Keep the pin in this change. Chosen. The job is not a Go import. GitHub resolves `uses:` from the mcplib commit, not from `go.mod`. A commit of the runtime move does not run the job (`ci.yml:522-524`, `refs/tags/v` only).
* Copy the workflow into this change. Rejected. That is a publisher decision, and it would change the attestation signer inside the runtime change.
* Stop this change until a publisher is named. Rejected. The publisher is named by [0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md](0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md). Blocking K1 on a tag-only job was the coupling option 1 exists to avoid.

**Relationships.**

* This is 0043's stage S4. The fleet move it was kept separate from is done,
  under [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md).
* 0044's P6 is inside this change and stays specified there. 0046's CS4
  follows it. Neither record is amended by a landing of this one except for
  the citations that used to say this pair was unwritten.
* go-mcp-lib is not edited here. ~~A missing reader hook (R6) or~~ A tag that
  does not carry 0024 and 0025 (R14) is that repository's record, or a stop.
  *Record pass 2, 2026-12-18:* R6 needs no reader hook (`transport.IO`).

**Record pass 2, 2026-12-18 (owner ruling on R6; stale facts).** The status
stays `proposed`.

* **Ruling, verbatim.** "Amend R6 to use transport.IO (Recommended)". The
  owner chose to rewrite R6 around go-mcp-lib's `transport.IO`, which takes
  a reader and leaves the process with the caller, keeping the firewall,
  over asking go-mcp-lib for a `Command` reader hook folded into `v0.2.0`
  (which would lengthen 0044's Gate R) and over accepting R6 as written
  (S1 would likely have stopped on it).
* **Facts re-read.** `transport.IO` at go-mcp-lib `v0.1.0`
  (`transport/transport.go:44-46`) and at `ee7a367` (`:69-71`);
  `transport.StdioWithLimits` at `ee7a367` (`:33`), which the first draft
  said did not exist (at `573ac17` it did not); `mcp.ResourceError` at
  `ee7a367` (`mcp/resource_error.go:24`). `ee7a367` is go-mcp-lib's
  `origin/main` and in no tag; 0024's Phase 3 has not exited there. The
  host's own spawn at `internal/client/lifecycle.go:540-578` and its
  firewall at `:311-321`, at `753abd4`.
* **Changed.** Frontmatter `date` and `consulted`; the grounding table (the
  go-mcp-lib row; two rows added: IO's shape and the host's spawn); the
  firewall driver; Decision Outcome (the child-transport bullet; the Stdio
  bullet; a note on 0044 G7's wording); rows R6 and R7; Consequences;
  Confirmation; Relationships.
* **Unchanged.** Every other row; W1; the gate on `v0.2.0` (R14).

**Note, 2026-12-27 (record 0062).** The question raised against this record
on 2026-12-27, that R2 ("no root file imports mcplib") and R4 (go-sdk only
indirectly, through go-mcp-lib) cannot hold while the 2026-12-22 ruling on R8
keeps mcplib's `RecallClient`, is resolved by
[0062-MADR-remove-recall-from-magictools.md](0062-MADR-remove-recall-from-magictools.md)
(owner ruling, 2026-12-27: "New record 0062, before S4 (Recommended)"). 0062
lands before this change and removes MagicTools' Recall client, so the root's
remaining mcplib importers are this record's R7, R9 and R10 and the
`io_test.go` helpers, and R2 and R4 hold as written, with no allowlist. 0062's
interim gate `TestMcplibOnlyInS4Files` is replaced by R2's
`TestNoMcplibImports` when this change lands. The R8 note of 2026-12-22 and
the PLAN's deviation 1 are superseded by 0062; this record's own record pass
reconciles their text. Nothing else in this record is changed by this note.

**Note, 2026-12-30 (record 0063).** The owner ruled on 2026-12-30 that
dashboards are refactored to read CSSA telemetry channels directly, with no
backwards compatibility for dashboards, and that the UDP dashboard stack goes
([0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md),
`proposed`, open rows O1 to O11). For this record: this change does not
rebuild the dashboard. Phase S3 runs 0044's P6, whose dashboard steps remove
the HFSC cards with no interim card (0044 U3; 0063 DB6). The PLAN's Scope line
on `diagnostic_handlers.go` is unaffected: `get_internal_logs` is an MCP tool,
not a dashboard (0063 "Not a dashboard source"). Whether the dashboard rewrite
lands before, inside or after this change is 0063's open row O7; until it is
ruled, this record's scope and rows are unchanged.

**Record pass 3, 2026-12-30 (owner ruling on R14; the re-ground's open obligations; landing order).** The status
stays `proposed`.

* **Ruling, verbatim.** "v0.3.0 (Recommended)". The option read: amend R14 so that S4's code phases start after
  go-mcp-lib `v0.3.0` is tagged (go-mcp-lib's 0035 licence and its 0029 Phases 4 and 5 first); S4 gets the bounded
  close its tests need; this adds a fleet bump and re-tag to S4. The evidence put to the owner is the PLAN's
  "Re-ground, 2026-12-30", "The go-mcp-lib gate (R14, G3)".
* **Facts re-read.** go-mcp-lib's tags are `v0.1.0`, `v0.2.0` and `v0.2.1`; `v0.3.0` is not tagged. `fleet/go.mod`
  requires go-mcp-lib `v0.2.0` and go-sdk `v1.8.0` indirect (`fleet/go.mod:8`, `:20`). go-mcp-lib's
  `0035-MADR-add-a-root-licence.md` is `accepted` and its PLAN `in-progress`; its
  `0029-PLAN-fix-stream-large-frame-throughput-and-bounded-session-close.md` is `in-progress`, with Phase 4
  (benchmarks, API check, CHANGELOG) and Phase 5 (three-OS preflight, the owner's `v0.3.0` tag, push) still to run.
* **The fleet bump and re-tag.** R3 already needed a new fleet tag: `fleet/` at `0b8e7c0` differs from `fleet/v0.3.0`
  in 154 files (the re-ground). Moving `fleet/go.mod` to `v0.3.0` is now part of this change, and the fleet tag the
  root requires is cut after that move. The tag's version follows the fleet CHANGELOG at that time (0044 F6; 0046 Y6
  and K6); it is not chosen here, and the tag needs the owner's word in its turn.
* **Proposed rows, not decided.** R16 (0056 D37's `HasPrompts`), R17 (0040 S12's `DecoderConnection` close and
  `transport_leak_test.go`), R18 (R9's deprecated `fleet/diagnostics.RegisterTool`, SA1019) and R19 (R11's "absent"
  branch). Each is open until the owner rules it. The re-ground's other proposals (R2 parsing imports; the corrected
  counts and lines) stay in the PLAN's re-ground entry for S0.
* **Landing order, recorded 2026-12-30.** 0057's Phase 3 lands on `main` first, then
  [0062-MADR-remove-recall-from-magictools.md](0062-MADR-remove-recall-from-magictools.md), then this change's code
  phases, then a re-ground. Phase S0 also re-grounds at the head the code phases start from, after 0057 Phase 3 and
  0062 have landed.
* **Changed.** Frontmatter `date` and `consulted`; Decision Outcome (the status paragraph and the gate paragraph); row
  R14; rows R16 to R19 added; Consequences; Confirmation.
* **Unchanged.** Every other decided row; W1; R6's `transport.IO` design.

**Not decided here.** DuckDuckGo's adoption, 0025's phases, 0049's pipe
name, 0050's removal, and any CSSA package. 0044's P7 stays dropped.
