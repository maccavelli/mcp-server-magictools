---
status: implemented
date: 2026-11-29
associated-madr: "0020-MADR-bump-otel-to-1-47-0-for-go-2026-6974.md"
---
# Implement the otel v1.47.0 bump for GO-2026-6974

Associated MADR: [0020-MADR-bump-otel-to-1-47-0-for-go-2026-6974.md](0020-MADR-bump-otel-to-1-47-0-for-go-2026-6974.md)

## Grounding Reference

* `govulncheck` run 2026-11-29 at HEAD `73684c6`: GO-2026-6974 called
  via `internal/db/gc_helpers.go:39` → `badger.DB.RunValueLogGC` →
  `trace.autoSpan.SetAttributes`; found v1.43.0, fixed v1.47.0.
* `go.mod:120-122`: otel, otel/metric, otel/trace at v1.43.0, indirect.
* `go list -m go.opentelemetry.io/otel/sdk@v1.47.0` resolves.

## Prerequisites

* Owner chose "bump now" before the v1.4.0 tag (2026-11-29).
* No built binary of this module is run on this machine.

## Goal

The three otel modules at v1.47.0, govulncheck clean of called
vulnerabilities, full suite green, ready to tag.

## Scope

`go.mod`/`go.sum` only, plus this record pair and the docs index. No
source changes expected; any compile or test failure caused by the bump
stops the phase and is recorded before a fix is chosen.

## Implementation Steps

1. `go get go.opentelemetry.io/otel@v1.47.0
   go.opentelemetry.io/otel/metric@v1.47.0
   go.opentelemetry.io/otel/trace@v1.47.0`; `go mod tidy`.
2. Verify: `go build ./...`; `go test -count=1 ./...` (queued per the
   dev-hosts skill); `go vet ./...`; `make lint`;
   `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` exits 0 for
   called vulnerabilities.
3. Record results below; commit with the records; the tag decision
   returns to the owner.

## Rollback

Revert the bump commit; `go.mod` returns to v1.43.0. No data or config
is touched.

## Completion Criteria

* govulncheck reports no called vulnerability.
* Full suite, vet, lint, record and markdown checks green.
* Execution record complete.

## Execution record

### Pass 1 — 2026-11-29, bump and verify

* `go get` upgraded otel/metric/trace v1.43.0 → v1.47.0, added
  `otel/log v1.47.0` (new indirect), and MVS moved
  `go.yaml.in/yaml/v3 v3.0.4 → v3.0.5`. Tidy clean. No source changes.
* `go build ./...` exit 0.
* `govulncheck ./...`: "Your code is affected by 0 vulnerabilities"
  (15 uncalled module-level findings remain, out of scope per the MADR).
* Full suite (session host, run-heavy): all packages ok, 36s.
* `go vet ./...` exit 0; `make lint` 0 issues; `make check-records`
  clean; `git diff --check` clean.
* Plan status → implemented. Tag decision returns to the owner.
