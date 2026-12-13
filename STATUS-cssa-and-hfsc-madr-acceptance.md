# Status: CSSA and HFSC decision records, awaiting acceptance

As of 2026-12-13, at commit `7196cf1`. This is a working note, not a record; it decides nothing.

## Where each record stands

| Record | Subject | Status | Plan | State table |
| --- | --- | --- | --- | --- |
| [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](docs/decisions/0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md) | HFSC, the large-content engine | `proposed` | none yet | 124 rows, none open |
| [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](docs/decisions/0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md) | CSSA, the telemetry and logging engine | `proposed` | none yet | 165 rows: 164 decided, 1 out of scope, none open |
| [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](docs/decisions/0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md) | Log-level control from the dashboard and the agent | `proposed` | none of its own: folds into 0046's plan | 53 rows, none open |

- 0044, 0046 and 0047 have each had a full review and their delta checks. Every owner ruling is folded in as a row.
- Each of 0044, 0046 and 0047 carries delta follow-ups and confirmation follow-ups for re-grounding. One CSSA
  gap-report item among them may be a real defect.

## What has to happen first

The `/fleet` module moves from go-mcp-lib into this repository before any HFSC or CSSA work starts. The move's
pair is drafted but not committed or approved:

- [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](docs/decisions/0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md), `proposed`
- [0048-PLAN-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](docs/decisions/0048-PLAN-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md), `proposed`

Evidence for the move is in
[0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](docs/reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md).

## After the move lands

For each of 0044, 0046 and 0047, in this order:

1. **Re-ground** the record at the new HEAD. Re-check every cited path, line and package against the moved
   `fleet/` tree, and work through the record's follow-up lists.
2. **Accept**: the owner sets `status: accepted`.
3. **Draft the plans**:
   - 0044-PLAN for HFSC. Its first phase, PS, builds the shared packages `fleet/internal/{ipc,frame,handshake}`.
   - 0046-PLAN for CSSA, which also carries 0047's work.
   - Each plan cites 0043-REPORT for the move. Its first step re-grounds its MADR's cited lines at HEAD.

Two ordering constraints carry over from the records:

- HFSC's phase PS lands before any CSSA phase that uses the shared packages.
- Every MagicTools step that imports `fleet` lands with or after the go-sdk removal (0044 row P12).
