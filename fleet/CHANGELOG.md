# Changelog

All notable changes to the module `github.com/maccavelli/mcp-server-magictools/fleet`. The module is pre-1.0: a
minor version may break its API. Each tag `fleet/vX.Y.Z` has an entry here.

## Unreleased

`fleet/hfsc`: the view lifecycle (0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md, rows G81 to G84).

- A derived publication's record on disk gains `source`, the ID of the publication it came from: the one `Derive` was
  asked for, or the one chosen for a `Publish` with `DerivedFrom`. The field is additive (`omitempty`). A derived
  record written at `fleet/v0.3.0`, which has no `source`, now fails closed: `Open`, `Stat`, `Extend` and `Derive` on
  it are `ErrUnavailable`.
- A derived publication is readable only while its source is: once the source is revoked, expired or gone, a new
  `Open`, `Stat`, `Derive` or `FS` open of the view is `ErrUnavailable` (`fs.ErrNotExist` through `FS`), `ReadDir`
  omits it and `All` reports it revoked. A view of a view follows its chain to the root. A read already open runs to
  the end of its lease.
- `Extend` on a derived publication is capped at its source's current expiry, and is `ErrUnavailable` when the source
  cannot be read; a publication that is not derived is extended as before.
- The source chosen for a derived publication is one whose own source chain is readable too (row G84). A `Publish`
  with `DerivedFrom` no longer takes a view whose source was revoked in place of a readable publication of the same
  content, and a `Derive` from a view whose source is revoked while it runs is `ErrUnavailable`; with no readable
  candidate the result is `ErrUnavailable`, as before.

## v0.3.0

Adds HFSC, the fleet's large-content engine
(0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md), as eight public packages:

- `fleet/hfsc`: the engine, a content-addressed, TTL-bounded object store with publications.
- `fleet/hfsc/wire`: the `hfsc/1` wire messages, error catalog and JSON Schemas.
- `fleet/hfsc/broker`: a server that serves a store to producers over a local endpoint, under per-call grants.
- `fleet/hfsc/remote`: a producer's client of a broker.
- `fleet/hfsc/media`: media validation, and the image views.
- `fleet/hfsc/httpsrc`: a safe, resumable, streaming HTTP source.
- `fleet/hfsc/hfscmcp`: the go-mcp-lib adapter: links, the resource templates, the four `hfsc_` tools, `Live` and
  `Deliver`.
- `fleet/hfsc/hfsctest`: the test kit: a fake producer and the wire fixtures.

It also adds the internal packages `fleet/internal/ipc`, `fleet/internal/frame` and `fleet/internal/handshake`, which
HFSC and CSSA share.

New direct requirements: `golang.org/x/sys v0.51.0`, `github.com/Microsoft/go-winio v0.6.4` (Windows only),
`golang.org/x/sync v0.25.0`, `golang.org/x/text v0.45.0`, `golang.org/x/image v0.49.0`,
`github.com/google/jsonschema-go v0.4.3` (the schema generator's tests only), and, for CSSA's runtime metrics,
`github.com/shirou/gopsutil/v4 v4.26.3`. `github.com/maccavelli/go-mcp-lib` moves from `v0.1.0` to `v0.2.0`.

Removed the package `fleet/recall`, the client for mcp-server-recall, which `fleet/v0.2.0` carries
(0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md, row D18). It had no importer in this repository. A
consumer that imports it stays on `fleet/v0.2.0` or drops the import. The removal changed no requirement.

Comment-only fixes since `fleet/v0.2.0`: the comments that cited go-mcp-lib's record 0016 by number now name it by
repository and full filename (0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md, rows AF5 and
AF6).

The packages of the other engine, CSSA (0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md),
that are present at this tag promise nothing about their API, which may change in any version. They are
unstable, unreleased:

- `fleet/cssa`
- `fleet/cssa/dashboard`
- `fleet/cssa/internal/core`
- `fleet/cssa/internal/ring`
- `fleet/cssa/internal/schema`
- `fleet/cssa/internal/state`
- `fleet/cssa/internal/window`
- `fleet/cssa/logs`
- `fleet/cssa/metric`
- `fleet/cssa/query`
- `fleet/cssa/redact`
- `fleet/cssa/runtimemetrics`
- `fleet/cssa/runtimemetrics/hostcpu`
- `fleet/cssa/wire`

## v0.2.0

The first version at this path: moved from go-mcp-lib's fleet module at commit ce43c6728f33e2293aef3927bf221a194060f0b0, which is
`fleet/v0.1.0` with no API change and the six lint fixes of the repository's lint configuration (diagnostics
`Buffer.init`, the `type` schema key, and recall's session `Close` and `Wait` calls and one test helper).
