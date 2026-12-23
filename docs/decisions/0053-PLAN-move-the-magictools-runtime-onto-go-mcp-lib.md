---
status: proposed
date: 2026-12-18
associated-madr: "0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md"
---

# Implement: move MagicTools' MCP runtime onto go-mcp-lib

Associated MADR: [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md)
(`proposed`). Row IDs are that record's. 0044's P6 is cited, not copied. Its steps stay in
[0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md).

Nothing here runs until the MADR is `accepted` and the owner says `proceed` or `do phase N`. Row W1 is ruled (2026-12-17, option 1): this change does not edit the publish pin.
Phases S1 to S4 are one change. They are not separately releasable. Phase S0 is read-only and may run before that.

**Record pass 2, 2026-12-18.** Follows the MADR's record pass 2: row R6 is re-decided by the owner, verbatim "Amend
R6 to use transport.IO (Recommended)". Children stay started by the host and their filtered, firewalled stdout goes
to `transport.IO`; R6's stop is gone. `transport.StdioWithLimits` exists on go-mcp-lib's `main` `ee7a367` (untagged).
Replaced text is struck through, not deleted. The status stays `proposed`.

## Goal

- No root Go file imports `github.com/modelcontextprotocol/go-sdk` or `github.com/maccavelli/mcplib` (R1, R2).
- The root `go.mod` requires the published fleet tag and replaces it with `./fleet`, and requires the same go-mcp-lib tag `fleet/go.mod` requires (R3, R14).
- go-sdk stays indirect through that tag (R4).
- The log filter and the JSON-RPC firewall still drop a non-JSON child line (R6).
- ~~Recall,~~ The log buffer, stdio mode and the optional-field predicate no longer use mcplib (R7 to R11). *(2026-12-23: Recall struck; R8 is out of scope by the owner's ruling "Keep mcplib's RecallClient, drop R8 (Recommended)", Deviation 1, so Recall keeps mcplib's client.)*
- 0044's P6 has landed in the same change, including the one deletion of `LoggingMessageHandler` (R5).
- 0048's `root-not-requiring-fleet` case asserts R3, and F5's release check exists.

## Scope

In scope: the root module's MCP runtime, `go.mod`, `go.sum`, the boundary case B3, the release check, and the files 0044's P6 already names, executed here in 0044's order.

Out of scope:

- 0044's PS and P1 to P5, and the go-mcp-lib records that cut `v0.2.0`. This repository does not edit go-mcp-lib.
- 0046's CS0 to CS6, except that this change must leave `diagnostic_handlers.go` in the state 0046's CS4 expects to rebase onto: `fleet/diagnostics.RegisterTool`, not `cssamcp`.
- 0047, 0025, 0049, 0050, and duckduckgo.
- The `publish` job. W1 is ruled: S0 records the pin, and no phase edits it. The publisher change is [0055-PLAN-adopt-go-selfupdate-lib-release-pipeline.md](0055-PLAN-adopt-go-selfupdate-lib-release-pipeline.md), not this change. 0054 is superseded.

## Grounding Reference

Drafted on 2026-12-17 against this repository at `753abd4` and go-mcp-lib at `573ac17`. The MADR's grounding table is the citation list. Phase S0 re-reads every cited line and re-counts the import files. A moved line is annotated in the execution record. A changed fact that contradicts a decided row stops the phase.

Facts this PLAN rests on, read at `753abd4`:

- 38 production and 54 test Go files import go-sdk. 7 production and 2 test Go files import mcplib.
- `cmd/mcp-server-magictools/main.go:407` builds a go-sdk server. `internal/client/lifecycle.go:311-330` builds the firewall and `DecoderTransport`. `internal/client/lifecycle.go:292-308` is the log handler 0044 K1 deletes once.
- `transport.Command` at go-mcp-lib `573ac17` takes `*exec.Cmd` and `*Limits` (`transport/transport.go:95`). `transport.Stdio` exists (`:25`). `StdioWithLimits` does not. *Record pass 2, 2026-12-18:* at go-mcp-lib's `main` `ee7a367` (in no tag) `StdioWithLimits` exists (`:33`); `transport.IO(reader, writer, *Limits)` exists there (`:71`), at `573ac17` (`:59`) and at `v0.1.0` (`:46`).
- *Record pass 2:* the host starts each child itself (`internal/client/lifecycle.go:540-578`) and wraps its stdout with the log filter and the firewall (`:311-316`).
- `fleet/go.mod` requires go-mcp-lib `v0.1.0`. `v0.2.0` is not tagged.
- `scripts/fleet_boundary_check.py:183-194` is the case this change amends.
- `.github/workflows/ci.yml:530` is the pin row W1 asks about.

## Prerequisites

| ID | Prerequisite | Needed before | State at drafting |
| :--- | :--- | :--- | :--- |
| G1 | This MADR `accepted`, and this PLAN approved | S1 | not yet. W1 is ruled |
| G2 | The owner says `proceed` or `do phase S0` | S0 | not yet |
| G3 | 0044's P5 has landed, `fleet/go.mod` requires the go-mcp-lib tag that carries 0024 and 0025, and that tag is pushed (0044 F7, G8; MADR R14) | S1 | not met. 0024 and 0025 are `accepted` and untagged |
| G4 | 0044's PLAN is `accepted` | S3, which runs P6 | met |
| G5 | 0049's build, for a Windows primary-bind test that does not skip | such a test, if S3 adds one | 0049's execution record is "Not started". Tests skip, naming 0049 (R13) |

S0 does not wait on G3. S1 does. A tree where `fleet/go.mod` still requires `v0.1.0` is not a tree S1 may edit.

## Implementation Steps

### Phase S0: re-ground (read-only)

1. `git rev-parse --short HEAD` and `git status --short --branch` in this repository and in go-mcp-lib.
2. Re-read every line the MADR cites. Record HELD, MOVED or CHANGED.
3. Re-count Go files importing go-sdk and mcplib, excluding `internal/forks`. Record the counts beside 38, 54, 7 and 2.
4. Confirm ~~`transport.Command`'s parameters~~ *(record pass 2)* `transport.IO`'s parameters and its close contract ("Their Close methods must unblock pending IO; processes remain caller-owned") at the commit 0024 will tag, once that commit exists. Until G3, record them at go-mcp-lib's HEAD and do not treat them as the tag's.
5. ~~List the eight Recall call sites and the `fleet/recall` method each will use. A site with no expression is reported. It does not get a shim.~~ *Struck 2026-12-22 (deviation 1).*
6. Record `.github/workflows/ci.yml:530` and whether W1 has been ruled.

Files: none in the tree, other than this execution record.

Exit: the citation table is in the execution record, and no decided row was contradicted. A contradiction stops S0 and goes to the owner.

### Phase S1: the runtime port, tests first

Rows R1, R2, R6, R7, R8, R9, R10, R11. Not R3: the root does not require fleet until S2, so this phase's scratch module uses a `replace` only in the test module, not in the root `go.mod`.

1. Write `TestNoDirectGoSDKImports` and `TestNoMcplibImports` in `internal/testsafety`. See them fail on this tree.
2. Write `TestChildStdoutFirewallStillDropsBleed`, *(record pass 2)* `TestChildIOCloseUnblocksRead`, `TestChildIOClosedOnHandshakeFailure`, `TestStdioModeUsesTransportStdio`, ~~`TestRecallCallsUseFleetClient`~~ *(struck 2026-12-22, deviation 1)*, `TestDiagnosticToolUsesFleetBuffer`, `TestOptionalTelemetryFieldsUnchanged` and `TestStringValueLocalOrAbsent`. See each fail on its plant, in a scratch copy.
3. Port production files off go-sdk and mcplib until those tests pass:
   - the server at `main.go:407` becomes `go-mcp-lib/mcp.NewServer`;
   - ~~child sessions use `transport.Command` only if the firewall and the log filter still sit on the child's stdout (R6). If the tagged constructor has no such place, stop. Do not delete `newJsonRPCFirewall`;~~ *record pass 2:* the host keeps spawning the child (`lifecycle.go:540-578`); `DecoderTransport` is replaced by `transport.IO(firewall, stdin, &limits)`, with the log filter and `newJsonRPCFirewall` kept on the child's stdout, the firewall's `Close` closing the stdout pipe, and the failure paths closing the pair once and reaping the child (R6). Do not delete `newJsonRPCFirewall`;
   - stdio mode uses `transport.Stdio` (R7);
   - ~~Recall call sites use `fleet/recall` (R8);~~ *(struck 2026-12-22, deviation 1)*
   - `GlobalLogBuffer` becomes `diagnostics.NewBuffer`, and `get_internal_logs` becomes `diagnostics.RegisterTool` (R9);
   - the four optional-field names move to `internal/client` (R10);
   - `StringValue` becomes local, or is absent if `generate_audit_report.go` is already gone (R11).
4. Port the test files in the same change. A test that needs a live path sets K3's fourteen variables (R15).

Files: the 38 production and 54 test files S0 counted, plus `internal/logging/buffer.go`, `internal/util/io_test.go`, and the new tests. S0's count is the list. A file outside that list which still imports go-sdk or mcplib is in scope; the exit test is the import scan, not the count.

Exit: R1, R2 and R6 to R11 green, plants caught. ~~R6's stop, if it fires, is a deviation. S2 does not start on a stopped R6.~~ *Record pass 2:* R6 has no stop; a `transport.IO` at the tag that differs from the MADR's grounding (parameters or close contract) stops the phase as a changed fact.

### Phase S2: the module graph and the boundary case

Rows R3, R4, R14.

1. `require` the published fleet tag and `replace` it with `./fleet`. `require` go-mcp-lib at the tag `fleet/go.mod` requires. `go mod tidy`.
2. Amend `scripts/fleet_boundary_check.py` case `root-not-requiring-fleet` so it fails unless both lines are present and the go-mcp-lib tags match. Add F5's release check: the required fleet tag's tree equals `fleet/` at the release commit. Name the case in the script's header comment, citing this record.
3. Record `go mod graph` before and after. The after graph has go-sdk `// indirect` through go-mcp-lib, and the fleet module's direct requirements 0044 section 2 listed. A module that list does not name stops the phase.
4. See the amended case fail on a scratch `go.mod` with no `replace`, and on one with a pseudo-version.

Files: `go.mod`, `go.sum`, `scripts/fleet_boundary_check.py`, `scripts/fleet_boundary_check_test.py`.

Exit: R3 and R4 green. `python3 scripts/fleet_boundary_check.py` exits 0.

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

## Verification

- `go test ./...` on this macOS machine, the Linux machine (`--need linux --no-wsl`), and the Windows laptop (`--need windows`), for the packages S1 and S3 touched. Linux also runs `-race` on `internal/client` and `internal/handler`.
- `python3 scripts/fleet_boundary_check.py` exits 0.
- `TestNoDirectGoSDKImports` and `TestNoMcplibImports` pass, and each was seen failing on the pre-change tree.
- 0044's P6 tests pass, under 0044's plants.
- No built binary of this module runs, except through `make smoke-gate` if a later push of this change needs it. S0 to S4 do not run the gate themselves. A push of this change is not a push of `.md` files only, so the repository's smoke-gate rule applies when the owner pushes it.

## Rollout

The change lands on `main` only when the owner asks for the commit. It is not split. There is no flag that runs the old runtime beside the new one. A partial port does not build, and is not committed.

0046's CS4 rebases onto this change. It does not start until this change is on `main`.

## Rollback

Revert the change. The previous commit still builds with go-sdk and mcplib, and the root still does not require fleet. Do not revert 0044's P5 or the fleet tag. Those are not this change.

A revert after 0046's CS4 has landed is not this plan's rollback. CS4's own plan owns that.

## Completion Criteria

- W1 holds: this change's diff does not touch `.github/workflows/ci.yml:530`.
- G3 holds: the go-mcp-lib tag is pushed, and both `go.mod` files require it.
- Every decided row is green, and each plant was caught.
- ~~R6 did not fire, or it fired, was ruled, and the MADR was amended before S1 continued.~~ *Record pass 2:* R6's three tests are green, each plant caught, and the firewall is still on every child's stdout.
- 0044's P6 exit holds on this tree.
- The status moves to `complete` only when all of the above hold.

## Execution record

*Note, 2026-12-22:* Prerequisite step 5 ("the `fleet/recall` method each will use") and the "Recall call sites use `fleet/recall` (R8)" bullet have no target: `fleet/recall` was deleted by the "D18 slice" of `0056-PLAN-remove-the-execute-pipeline-and-dag-orchestration.md`. The MADR's R8 note held the open question.

**Deviation 1 (2026-12-22).** Found: the Recall rewrite targets a deleted package. Decision (owner, verbatim): "Keep mcplib's RecallClient, drop R8 (Recommended)". Effect: prerequisite step 5, the `TestRecallCallsUseFleetClient` test and the "Recall call sites use `fleet/recall` (R8)" bullet are struck; the eight Recall call sites are not touched by this PLAN, and the Goal line that lists Recall among what stops using mcplib is read without Recall. The PLAN's status is unchanged (`proposed`).

Passes are numbered as they run: `Phase <name>, pass <n> (<date>)`, each with the commands, exit codes and output that verify it, the plants' `CAUGHT` lines, and a dated deviation entry for every departure from this PLAN.
