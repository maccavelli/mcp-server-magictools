---
status: accepted
date: 2026-12-05
decision-makers: repository owner
consulted: "this repository at 7f7d955; mcp-server-duckduckgo at 0c11bc5"
informed: "agents that read schemas through align_tools"
---

# Refresh a sub-server's tool schemas whenever it reconnects or reports a list change

## Context and Problem Statement

GitHub issue #2 of this repository, finding M6: `align_tools` served
duckduckgo's `search_web.format` with the prose `,enum=…` suffix that only
builds older than duckduckgo `738b253` (v1.4.0) emit. The live sub-server
already declared a real `enum`, and the gateway served the old schema until
`sync_servers` was called. The reporter confirmed the symptom and the cure, but
not the code path. It is pinned here, at `7f7d955`:

* Tool records are written only by `indexServer`
  (`internal/client/sync_manager.go:153-261`), which calls `session.ListTools`
  at `:229`. It runs from `SyncEcosystem` (`:50-131`) and from `SyncServer`
  (`:134-151`), which are reached from boot (`cmd/mcp-server-magictools/main.go:1467,1545`)
  and from `sync_servers` / `reload_servers` (`internal/handler/sync_handlers.go:123,281`).
* A sub-server that is respawned (lazy boot through `EnsureServerReady`,
  `internal/handler/proxy_service.go:371-394`, or a restart by the health
  monitor) goes through `WarmRegistry.Connect`. That builds a new session
  (`internal/client/lifecycle.go:242-256`) and never lists tools.
* The client ignores `notifications/tools/list_changed`
  (`lifecycle.go:269-271`: "ignored sub-server tool list_changed notification").
* `CallProxy` resolves the tool record and validates arguments (`proxy_handlers.go:233-264`)
  *before* `EnsureServerReady` (`:313`). So even a refresh on connect would leave
  the first call after a respawn validated against the old record.
* `hashSchema` hashes only name, description and `inputSchema`
  (`internal/client/sync_helpers.go:21-35`). A change confined to
  `outputSchema` would not register; that is handled in 0033.

It also corrects
[0014-REPORT-mcp-tool-schema-and-description-adherence.md](../reports/0014-REPORT-mcp-tool-schema-and-description-adherence.md)
F6, which attributes the prose enum to duckduckgo's struct tags. That defect was
fixed in duckduckgo `738b253`. What remains is this gateway's staleness, and a
dated note in the report says so (a report needs no pair).

## Decision Drivers

* `align_tools` never serves a schema that differs from the live sub-server's.
* A call is validated against the schema of the process that will run it.
* No extra cost on the hot path when nothing changed: the existing composite-hash
  gate (`sync_save_helpers.go:270-292`) already skips unchanged writes.
* No dependence on a sub-server's version string. duckduckgo's `VERSION` file
  reads `3.2.0` while its tag is `v1.4.0`, so versions are not a reliable
  change signal.

## Considered Options

* Re-list tools on every connect, and honour `tools/list_changed`
* Re-list only when `serverInfo.version` changes
* Compare the schema hash at call time

## Decision Outcome

Chosen option: "Re-list tools on every connect, and honour
`tools/list_changed`", because it catches every change (including a rebuild that
keeps its version) for the price of one `tools/list` per spawn, and the hash gate
makes an unchanged list a no-op. The owner accepted this record on 2026-12-05
and ruled MT-M6 (row S11).

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| S1 | sub-server respawned (lazy boot or health-monitor restart) with a changed tool list | decided — after the handshake, `ListTools` runs and changed records are rewritten through the existing `parseAndSaveTools` path | `TestReconnectRefreshesChangedSchema` (in-memory sub-server whose list changes between connects) | skip the refresh |
| S2 | respawned, list unchanged | decided — no write (composite-hash gate) | `TestReconnectUnchangedListNoWrite` (write counter) | bypass the gate |
| S3 | `notifications/tools/list_changed` received | decided — that server is refreshed; concurrent notifications collapse to one refresh (single-flight per server) | `TestListChangedRefreshesOnce` | keep ignoring it |
| S4 | first call after a respawn | decided — when `EnsureServerReady` booted the server, the record is re-resolved and arguments re-validated before dispatch | `TestFirstCallAfterRespawnUsesFreshSchema` | use the pre-boot record |
| S5 | `ListTools` fails after a reconnect | decided — old records kept, warning logged, next connect retries; the call proceeds | `TestRefreshFailureKeepsRecords` | delete records on failure |
| S6 | a tool missing from the new list | decided — its record is purged (existing `scheduleStaleToolPurge`, `sync_save_helpers.go:305-322`) and `align_tools` stops serving it | `TestReconnectPurgesRemovedTool` | skip the purge |
| S7 | schema changed, version string unchanged | decided — refreshed (hash-based, not version-based) | covered by S1's fixture (same version, new schema) | key on the version |
| S8 | a call during a refresh | decided — readers see the old record or the new one, never a partial one (batch save) | S1 under `-race` | — |
| S9 | report 0014 F6 | decided — dated note in the report: the sub-server defect was fixed in duckduckgo `738b253`; gateway staleness is this record | review of the report diff | — |
| S10 | issue acceptance: upgrade a sub-server with the gateway running, without `sync_servers` | decided — owner step on the live service, scripted in the PLAN; agents never run a built binary of this module | execution-record evidence | — |
| S11 | refresh trigger (MT-M6) | decided 2026-12-05, decision-maker: owner — "Re-list on every connect and honour 'tools list changed' notifications (Recommended)" | `TestReconnectRefreshesChangedSchema`, `TestListChangedRefreshesOnce` | refresh only on `sync_servers` |

### Confirmation

Tests are written first and run red on a scratch clone at HEAD. Plants run on a
scratch copy. The live S10 check is the owner's, with its output read back into
the execution record.

## Consequences

* Good, because schemas follow the live process, with no operator action.
* Good, because the first call after a respawn is validated against the right schema.
* Neutral, because each respawn costs one `tools/list`; an unchanged list writes nothing.
* Bad, because a sub-server that floods `list_changed` causes refreshes; the
  single-flight rule bounds this to one refresh at a time per server.

## Pros and Cons of the Options

### Re-list on every connect, and honour `list_changed`

* Good, because it catches every change.
* Bad, because it adds one round trip per spawn.

### Re-list on `serverInfo.version` change

* Good, because it is the cheapest.
* Bad, because it misses rebuilds that keep their version, and duckduckgo's own
  `VERSION` file disagrees with its tag.

### Hash check at call time

* Good, because it is exact per call.
* Bad, because it needs a live `tools/list` on every call.

## More Information

### Owner ruling, 2026-12-05

Decision-maker: owner. **MT-M6** (S11): "Re-list on every connect and honour
'tools list changed' notifications (Recommended)". The options not chosen stay
under Pros and Cons above.

go-mcp-lib FA23 (`ClientOptions.ToolsChanged`) carries S3 over when this
repository migrates; until then, S3 uses go-sdk v1.6.1's
`ToolListChangedHandler`.
