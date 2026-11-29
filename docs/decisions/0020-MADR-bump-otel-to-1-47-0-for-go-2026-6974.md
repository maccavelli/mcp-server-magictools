---
status: accepted
date: 2026-11-29
decision-makers: MagicTools owner
---
# Bump the OpenTelemetry modules to v1.47.0 for GO-2026-6974 before the v1.4.0 tag

## Context and Problem Statement

A pre-release `govulncheck` run on 2026-11-29 at HEAD `73684c6` (exit 3)
reports one called vulnerability:

* **GO-2026-6974** — AttributeValueLengthLimit bypass via U+FFFD runes in
  `go.opentelemetry.io/otel/sdk`. Found in
  `go.opentelemetry.io/otel/trace@v1.43.0`, fixed in `v1.47.0`. Called
  trace: `internal/db/gc_helpers.go:39` → `badger.DB.RunValueLogGC` →
  `trace.autoSpan.SetAttributes`.

`go.mod` pins `otel`, `otel/metric`, `otel/trace` at `v1.43.0` (all
indirect, pulled through Badger). The released v1.3.0 carries the same
pin, so the finding is inherited, not introduced by the SDK adoption
([0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md](0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md)).
The repository has no vuln gate in CI or the Makefile; nothing
mechanically blocks a tag.

The owner was offered "tag now, fix later" versus "bump first" and chose
**bump now** (2026-11-29), before tagging v1.4.0.

## Decision Drivers

* A called vulnerability with a published fix should not ship in a new
  release when the fix is a minor-version bump of an indirect dependency.
* Dependency changes require a naming MADR (repository rule).
* The bump must not disturb the SDK adoption's verified state.

## Considered Options

* Bump the otel modules to v1.47.0 now, verify, then tag
* Tag v1.4.0 with the inherited finding and bump in a follow-up
* Suppress or ignore the finding

## Decision Outcome

Chosen option: "Bump the otel modules to v1.47.0 now, verify, then tag",
because the owner chose it and the fix is a contained indirect-dependency
bump: `go get go.opentelemetry.io/otel@v1.47.0
go.opentelemetry.io/otel/metric@v1.47.0
go.opentelemetry.io/otel/trace@v1.47.0`, `go mod tidy`, then the full
verification suite and a clean `govulncheck` before the tag.

## Consequences

* Good, because v1.4.0 ships with no called vulnerability.
* Good, because the bump is three indirect pins; no MagicTools source
  changes are expected.
* Bad, because the release waits one verification cycle.
* Neutral, because Badger's own otel requirement is satisfied by MVS
  upward selection; no replace or fork is involved.

## Confirmation

* `govulncheck ./...` exits 0 (no called vulnerabilities) after the bump.
* `go build ./...`, `go test -count=1 ./...`, `go vet ./...`,
  `make lint`, `make check-records`, `make markdownlint` all green.
* `go.mod` shows the three otel modules at v1.47.0; tidy is clean.

## More Information

* Advisory: https://pkg.go.dev/vuln/GO-2026-6974
* The scan also reports 2 uncalled vulnerabilities in imported packages
  and 15 in required modules; none is called by this module's code.
  They are out of scope here and remain visible to future scans.
* Implementation: [0020-PLAN-bump-otel-to-1-47-0-for-go-2026-6974.md](0020-PLAN-bump-otel-to-1-47-0-for-go-2026-6974.md).
