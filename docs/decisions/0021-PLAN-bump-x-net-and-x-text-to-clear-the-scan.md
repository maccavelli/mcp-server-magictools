---
status: implemented
date: 2026-11-29
associated-madr: "0021-MADR-bump-x-net-and-x-text-to-clear-the-scan.md"
---
# Implement the x/net and x/text bumps to clear the scan

Associated MADR: [0021-MADR-bump-x-net-and-x-text-to-clear-the-scan.md](0021-MADR-bump-x-net-and-x-text-to-clear-the-scan.md)

## Grounding Reference

* `govulncheck -show verbose` 2026-11-29 (post-0020): 15 module-level
  findings, 0 called — 14 in x/net v0.54.0, 1 in x/text v0.39.0.
* `go.mod:30` x/text v0.39.0 direct; `go.mod:127` x/net v0.54.0 indirect.
* `go list -m golang.org/x/net@v0.62.0 golang.org/x/text@v0.41.0`
  resolves (verified 2026-11-29).

## Prerequisites

* Owner chose "bump both" before the v1.4.0 tag (2026-11-29).
* No built binary of this module is run on this machine.

## Goal

x/net v0.62.0 and x/text v0.43.0 pinned (D1: MVS requires v0.43.0,
not v0.41.0); govulncheck reports zero findings; full suite green;
ready to tag.

## Scope

`go.mod`/`go.sum`, this record pair, the docs index. No source changes
expected; a bump-induced failure stops the phase and is recorded
before a fix is chosen.

## Implementation Steps

1. `go get golang.org/x/net@v0.62.0 golang.org/x/text@v0.43.0`
   (D1: v0.41.0 was refused — x/net v0.62.0 requires x/text v0.43.0);
   `go mod tidy`; review the full go.mod diff for MVS side effects.
2. Verify: `go build ./...`; `go test -count=1 ./...` (queued per the
   dev-hosts skill); `go vet ./...`; `make lint`;
   `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`.
3. Record results below; commit with the records; the tag decision
   returns to the owner.

## Rollback

Revert the bump commit; the pins return to v0.54.0/v0.39.0. No data or
config is touched.

## Completion Criteria

* govulncheck reports zero findings.
* Full suite, vet, lint, record and markdown checks green.
* Execution record complete.

## Execution record

### Pass 1 — 2026-11-29, bump and verify

* **Deviation D1:** the first `go get` with x/text v0.41.0 was refused
  by MVS — x/net v0.62.0 requires x/text v0.43.0. Re-ran with v0.43.0
  (≥ the fix version, finding stays cleared); MADR and plan amended
  before continuing.
* `go get` upgraded x/net v0.54.0 → v0.62.0, x/text v0.39.0 → v0.43.0;
  MVS also moved x/sync v0.21.0 → v0.24.0. Tidy clean. No source
  changes.
* `go build ./...` exit 0.
* `govulncheck ./...`: **"No vulnerabilities found."** — zero at
  module, package and symbol level.
* Full suite (session host, run-heavy): all packages ok, 34s.
* `go vet ./...` exit 0; `make lint` 0 issues; `git diff --check`
  clean.
* Plan status → implemented. Tag decision returns to the owner.
