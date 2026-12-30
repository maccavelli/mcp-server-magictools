---
status: "superseded by 0062-PLAN-remove-recall-from-magictools.md"
date: 2026-12-27
associated-madr: "0061-MADR-point-recall-templates-at-api.md"
---

# Implement: Point the recall URL in the servers templates at /api

> Superseded 2026-12-27 by
> [0062-PLAN-remove-recall-from-magictools.md](0062-PLAN-remove-recall-from-magictools.md)
> (owner ruling, 2026-12-27: "Supersede 0061"). No phase of this plan was
> executed, and its operator step (M11) is not to be run. Execute 0062's plan
> instead. The status before supersession was `proposed`.

Associated MADR: [0061-MADR-point-recall-templates-at-api.md](0061-MADR-point-recall-templates-at-api.md)

## Goal

Change the six commented `MCP_REC_URL` examples and the configuration guide row
to recall's `/api`, after recall's cut-over release, and record the operator
step that changes each host's live value.

## Grounding Reference

Read at `6c5da47` (2026-12-25). Step 1 re-reads each at HEAD.

| Fact | Where |
|---|---|
| Six template lines | `internal/config/templates.go:413`, `:550`, `:588`, `:741`, `:880`, `:918` |
| Key descriptions (unchanged) | `templates.go:361`, `:691` |
| Guide row | `docs/guides/configuration.md:206` |
| Fixtures to move | `cmd/mcp-server-magictools/service_task_definition_test.go:277`, `:294` |
| Service env copy | `service_definition.go:37–39`, `service.go:271–272`, `service_task_definition.go:75–76` |
| Recall client | `main.go:387–390`, `:1353–1371` |

## Prerequisites

* MADR `accepted` (2026-12-25, M9 ruled); this plan approved; owner's `proceed`.
* mcp-server-recall's `/api` release is tagged (M10).
* The working tree's 0056 branch is not touched; build on a branch from
  `main` as the owner directs.

## Implementation Steps

### Phase 1: templates, guide, fixtures

1. **Re-ground** every line above at HEAD; a moved line is corrected here with
   the date.
2. **Templates.** In `templates.go`, replace `47669/mcp` with `47669/api` on
   the six `# MCP_REC_URL:` lines only. Assert by a Python stdlib check that
   exactly six lines changed and each now ends `47669/api`.
3. **Guide.** `configuration.md:206` per M4.
4. **Fixtures.** `service_task_definition_test.go:277`, `:294` per M5.
5. **M9.** At boot, after config load, parse magictools' own `MCP_REC_URL`
   and each `servers[].env.MCP_REC_URL`; for a URL whose path is exactly
   `/mcp`, log one `Warn` (`recall serves /api since its cut-over release;
   update MCP_REC_URL`, with `server` set to the entry name or `magictools`).
   Change no value.
6. **Test.** Add `TestServersTemplatesRecallURL` in
   `internal/config/templates_test.go` (or the existing templates test file):
   for `DefaultServersTemplate()` and the Windows template, count lines
   matching `MCP_REC_URL: http://localhost:47669/api` (three each) and assert
   none match `47669/mcp`.
7. **Index.** This pair's rows in `docs/README.md`.

### Tests

| Row | Test | Asserts |
|---|---|---|
| M1 | `TestServersTemplatesRecallURL` | three `/api` lines per template; no `47669/mcp` |
| M5 | existing tests at `service_task_definition_test.go:277`, `:294` | green with the new value |
| M9 | `TestWarnsOnLegacyRecallPath` | own env `/mcp`: one `Warn`; a server entry `/mcp`: one `Warn` naming it; `/api` and unset: none |

### Plants

In a scratch clone only. Leave one template line at `/mcp`:
`TestServersTemplatesRecallURL` must fail naming that template. Match the
M9 check on `/mcp/` instead of `/mcp`: `TestWarnsOnLegacyRecallPath` must
fail. Paste each failure into the execution record.

### Verification

1. Pre-add: the repository's pre-add wrapper (gofmt and golangci-lint over the
   touched packages).
2. `go test ./internal/config ./cmd/mcp-server-magictools` (single packages,
   session host; the second is large, so if it is a heavy run here, use
   `run-on-host`).
3. `make check-records` and `make markdownlint`.
4. `go mod tidy`; `go.mod` and `go.sum` unchanged.
5. Before any push (owner's word): the repository's CI matrix by OS via
   `run-on-host`, one heavy run per host at a time.

### Operator step (M11)

Per host, at the recall upgrade, by the owner:

- [ ] `servers.yaml`: each `servers[].env.MCP_REC_URL` set to
  `http://localhost:47669/api` (keep an overridden port).
- [ ] magictools service env, key `MCP_REC_URL`: export the new value, run
  `mcp-server-magictools service reinstall` in that shell (launchd
  `EnvironmentVariables`, systemd `Environment=`, or the Windows task's
  `--service-env MCP_REC_URL=` argument is re-rendered from it).
- [ ] Any shell profile or MCP client config that exports `MCP_REC_URL`.
- [ ] Restart magictools; its log shows the recall client connected to an
  `/api` URL.

## Rollback

Revert the commit. If recall is rolled back to a `/mcp` release, the operator
sets each `MCP_REC_URL` back to `…/mcp` by the same checklist.

## Completion Criteria

* MADR accepted with M9 ruled; no blocker; M1's and M9's tests exist, pass,
  and failed on their plants; Verification 1–4 exit 0.
* The operator checklist is ticked per host by the owner.

## Execution record

Not started.
