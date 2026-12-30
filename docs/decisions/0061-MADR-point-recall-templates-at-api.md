---
status: "superseded by 0062-MADR-remove-recall-from-magictools.md"
date: 2026-12-27
decision-makers: owner
---

# Point the recall URL in the servers templates at /api

> Superseded 2026-12-27 by
> [0062-MADR-remove-recall-from-magictools.md](0062-MADR-remove-recall-from-magictools.md)
> (owner ruling, 2026-12-27: "Supersede 0061"). MagicTools removes all Recall
> functionality: its own client, the template entries and commented
> `MCP_REC_URL` lines this record would have changed, the boot warning of M9,
> and the service-env copy of M11. Nothing of this record was built. The
> status before supersession was `accepted` (2026-12-25, M9 ruled); the text
> below is kept as history. mcp-server-recall
> `0018-MADR-serve-http-endpoints-on-api.md` is another repository's record;
> its tag stays the owner's call.

## Context and Problem Statement

mcp-server-recall is renaming its HTTP endpoints: `/mcp` becomes `/api` and
`/mcp/internal` becomes `/api/internal`, with no alias (recall
`0018-MADR-serve-http-endpoints-on-api.md`, owner ruling of 2026-12-25: "Cut
over at once"). From that recall release, a client that connects to
`http://localhost:47669/mcp` gets no MCP session.

magictools reaches recall through `MCP_REC_URL`:

* its own process reads it (`internal/config/config.go:32–39`) and hands it to
  `mcplib.NewRecallClient` (`cmd/mcp-server-magictools/main.go:387–390`).
  `mcplib` v1.4.1 uses the URL verbatim (`recall_client.go:48–51`, `:116`),
  and `Start` retries with backoff from 1 s to 30 s
  (`main.go:1366–1369`);
* its service definitions copy the installing shell's value into the launchd
  environment (`service_definition.go:37–39`), the systemd unit
  (`service.go:271–272`, `:325–332`) and the Windows task's
  `--service-env MCP_REC_URL=` argument (`service_task_definition.go:75–76`);
* sub-servers get it from `servers.yaml`, `servers[].env.MCP_REC_URL`.

The `servers.yaml` templates carry it as a commented example, six times, all
`# MCP_REC_URL: http://localhost:47669/mcp`, in `internal/config/templates.go`
at HEAD `6c5da47`:

| Template | Server entry | Line |
|---|---|---|
| `defaultServersTemplate` | `brainstorm` | 413 |
| `defaultServersTemplate` | `go-modernizer` | 550 |
| `defaultServersTemplate` | `recall` | 588 |
| `defaultServersTemplateWindows` | `brainstorm` | 741 |
| `defaultServersTemplateWindows` | `go-modernizer` | 880 |
| `defaultServersTemplateWindows` | `recall` | 918 |

Every other mention of recall's URL or `MCP_REC_URL` in the tree at that HEAD:

* `docs/guides/configuration.md:206`: the `MCP_REC_URL` row, "Recall HTTP MCP
  endpoint", no path.
* `templates.go:361`, `:691`: the `env` key description, no path.
* `cmd/mcp-server-magictools/service_task_definition_test.go:277`, `:294`: a
  realistic recall URL, `http://localhost:47669/mcp`, as service-env fixtures.
* `service_task_definition_test.go:157` and
  `service_task_phase3_test.go:283–336`: escaping and expansion fixtures with
  made-up ports or `%VAR%` segments; they test argument handling, not recall's
  path.
* `main.go:1352–1355`, `serve.go:46`, `service.go:666–670`,
  `service_definition.go:37–38`, `service_task_definition.go:48`, `:75–76`:
  the key name only.
* Records `0005-PLAN-…`, `0026-MADR-…`, `0026-PLAN-…`, `0049-MADR-…`: history.
* `main.go:693`, `:702`, `proxy.go:391`, `operations-and-security.md:53`,
  `repository-assessment.md:129`, `services-and-transports.md:127`, `:137`:
  magictools' own `/mcp` routes, not recall's.

## Decision Drivers

* Templates and docs must not name a recall path that no released recall
  serves.
* magictools never rewrites an existing user configuration or service
  definition by itself (owner's brief; magictools
  `0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md`).
* The live hosts change by an operator step, with the exact keys named.

## Considered Options

* Change the six template lines and the doc row after recall's `/api` release; leave existing configs to the operator.
* Change them now, before recall's release.
* Migrate existing `servers.yaml` and service definitions automatically.

## Decision Outcome

Chosen option: "Change the six template lines and the doc row after recall's
`/api` release; leave existing configs to the operator", because it keeps the
templates true to a released recall at every point and changes no user file.

### State table

| ID | Input or state | Resolution | Verification |
|---|---|---|---|
| M1 | The six commented `MCP_REC_URL` lines | Decided: each becomes `# MCP_REC_URL: http://localhost:47669/api`; nothing else on those lines or around them changes | `TestServersTemplatesRecallURL` (both templates: six `47669/api` lines, no `47669/mcp`) |
| M2 | `# MCP_SOC_URL: http://localhost:47779/mcp` lines | Out of scope: socratic's endpoint, not recall's | none |
| M3 | The `MCP_REC_URL` key description at `templates.go:361`, `:691` | Decided: unchanged; it names no path | M1's test covers the file |
| M4 | `docs/guides/configuration.md:206` | Decided: the row reads "Recall HTTP endpoint, for example `http://localhost:47669/api` (recall's `/api` since its cut-over release)" | docs gate (PLAN) |
| M5 | Test fixtures naming recall's URL | Decided: `service_task_definition_test.go:277`, `:294` move to `/api` (they model a real recall URL); `:157` and `service_task_phase3_test.go:283–336` stay (argument-escaping fixtures) | the two tests stay green with the new value |
| M6 | Records naming `/mcp` | Decided: history, not edited | none |
| M7 | magictools' own `/mcp` routes (IDE listener, IPC mux) | Out of scope: magictools' endpoints, unrelated to recall's rename | none |
| M8 | Existing `servers.yaml` files and installed service definitions | Decided: not rewritten. The templates seed new files only; `configure` keeps other keys byte for byte (0058). The live values change by the operator step (M11) | none new; 0058's tests stay green |
| M9 | A stale `MCP_REC_URL` at boot (path `/mcp`) | **Decided (owner, 2026-12-25: "Warn at boot (Recommended)").** At boot, one `Warn` for magictools' own `MCP_REC_URL` and for each `servers[].env.MCP_REC_URL` whose URL path is exactly `/mcp`: "recall serves /api since its cut-over release; update MCP_REC_URL", naming the server entry. No value is changed; an unparsable URL is left to today's handling | `TestWarnsOnLegacyRecallPath` (own env `/mcp`: one line; one server entry `/mcp`: one line naming it; `/api` and unset: silent) |
| M10 | Order against recall's release | Decided: recall's `/api` release is tagged first; this change lands after it, in the next magictools release. Before it lands, the commented examples still say `/mcp`, which a user would have to uncomment and which recall then answers per its A3 row | PLAN prerequisite |
| M11 | The live hosts | Decided: operator step, per host, at the recall upgrade: set `MCP_REC_URL` to `http://localhost:47669/api` (same port if overridden) in `servers.yaml` `servers[].env.MCP_REC_URL` for each entry that sets it, and in the magictools service environment (key `MCP_REC_URL`: launchd `EnvironmentVariables`, systemd `Environment=`, Windows task `--service-env MCP_REC_URL=`) by exporting the new value and running `mcp-server-magictools service reinstall`; then restart magictools | PLAN operator checklist, ticked by the owner |
| M12 | magictools running with a stale URL after recall upgrades | Decided (fact, unchanged): the recall client keeps retrying with backoff and logging; magictools serves its other tools; recall-backed handlers see no client session | none new |

### Ruled row M9 (2026-12-25)

The options as put to the owner; **ruled (a)**.

(a) Recommended: at boot, log one `Warn` for magictools' own `MCP_REC_URL` and
for each `servers[].env.MCP_REC_URL` whose URL path is exactly `/mcp`:
"recall serves /api since its cut-over release; update MCP_REC_URL". No value is
changed. Cost: one URL parse per value at boot. Test
`TestWarnsOnLegacyRecallPath` (own env, one server entry, a `/api` value that
stays silent).
(b) No detection; the recall release note and recall's A3 response carry it.
Cost: none; the operator finds it from connection errors. Test: none.
(c) Report it from `service doctor` instead of at boot. Cost: seen only when
someone runs `doctor`. Test `TestDoctorFlagsLegacyRecallPath`.

### Confirmation

M1's and M9's tests, each seen to fail on its plant; the docs gate;
the operator checklist completed per host. Plan:
[0061-PLAN-point-recall-templates-at-api.md](0061-PLAN-point-recall-templates-at-api.md).

## Consequences

* Good, because new `servers.yaml` files show a URL the released recall
  serves.
* Good, because no user file is touched by magictools.
* Bad, because every existing host needs the manual edit; until it is made,
  recall-backed tools in magictools and in sub-servers fail.
* Neutral, because the change waits on recall's tag.

## Pros and Cons of the Options

### Change the six template lines and the doc row after recall's `/api` release; leave existing configs to the operator

* Good, because the templates are never ahead of a release.
* Bad, because there is a window where the commented example is stale.

### Change them now, before recall's release

* Good, because one less step later.
* Bad, because the templates would name a path no released recall serves.

### Migrate existing `servers.yaml` and service definitions automatically

* Good, because no manual step.
* Bad, because magictools must not rewrite user configuration silently, and
  a migration must also guess which URLs are recall's.

## More Information

Read at `6c5da47` on 2026-12-25 in a clone of `main`. No live configuration,
service, or binary was read. Accepted 2026-12-25 with M9 ruled the same day.
Recall's pair:
`mcp-server-recall` `0018-MADR-serve-http-endpoints-on-api.md` /
`0018-PLAN-serve-http-endpoints-on-api.md`.
