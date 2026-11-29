---
status: accepted
date: 2026-11-29
decision-makers: MagicTools owner
---
# Bump x/net to v0.62.0 and x/text to v0.41.0 to clear the remaining scan findings before the v1.4.0 tag

## Context and Problem Statement

After the otel bump
([0020-MADR-bump-otel-to-1-47-0-for-go-2026-6974.md](0020-MADR-bump-otel-to-1-47-0-for-go-2026-6974.md))
cleared the one called vulnerability, `govulncheck -show verbose` on
2026-11-29 still reports **15 module-level findings, none called** by
this module's code:

* **golang.org/x/net v0.54.0 — 14 findings.** HTTP/2 server issues
  (GO-2026-6617 HPACK race, -6612 flow-control refund, -6611 window-change
  CPU, -6610 framing headers, -6603 Trailer memory; fixed v0.60.0);
  html parsing issues (GO-2026-6866 namespace transitions, -6860
  quadratic coalescing; fixed v0.62.0; GO-2026-5030 duplicate-attribute
  XSS, -5029 DOCTYPE references, -5028 parse DoS, -5027/-5025 foreign
  content; fixed v0.55.0); dnsmessage panic (GO-2026-5942, fixed
  v0.56.0); idna Punycode (GO-2026-5026, fixed v0.57.0).
* **golang.org/x/text v0.39.0 — 1 finding.** GO-2026-6629, panic
  parsing crafted input in secure/precis; fixed v0.41.0.

`go.mod` carries `x/text v0.39.0` as a direct require (line 30) and
`x/net v0.54.0` as indirect (line 127). Two bumps clear all 15:
`x/net v0.62.0` (the highest fix version) and `x/text v0.41.0`. Both
resolve via `go list -m` (verified 2026-11-29).

"Uncalled" is a static-analysis claim about today's code, not a
guarantee: the otel finding fixed by record 0020 sat in this same
bucket when v1.3.0 shipped. The owner, asked whether to clear these
before tagging, chose **bump both** (2026-11-29).

## Decision Drivers

* Ship v1.4.0 with a completely clean govulncheck scan.
* The fixes are contained minor-version bumps; no source change is
  expected.
* Dependency changes require a naming MADR (repository rule).

## Considered Options

* Bump both modules now, verify, then tag
* Tag with the 15 uncalled findings and bump later
* Bump only the HTTP/2 cluster's fix version (v0.60.0)

## Decision Outcome

Chosen option: "Bump both modules now, verify, then tag", because the
owner chose it, the highest fix version (v0.62.0) clears every x/net
finding in one step, and a clean scan is a simpler release statement
than a list of exceptions.

`go get golang.org/x/net@v0.62.0 golang.org/x/text@v0.43.0`,
`go mod tidy`, full verification, govulncheck clean, then the tag
decision returns to the owner.

**Deviation D1 (2026-11-29, execution):** the first `go get` attempt
with x/text v0.41.0 was refused by MVS — x/net v0.62.0 requires
x/text v0.43.0. The pin moves to v0.43.0 (≥ the v0.41.0 fix, so the
finding stays cleared); nothing else changes.

## Consequences

* Good, because the release scan reports zero findings at every level
  this module can act on.
* Good, because x/net's HTTP/2 and html fixes land before any future
  code path could call them.
* Bad, because the release waits one more verification cycle.
* Neutral, because MVS may move related x/ modules; the tidy diff is
  reviewed before commit.

## Confirmation

* `govulncheck ./...` reports no vulnerabilities at module, package or
  symbol level for x/net and x/text.
* `go build ./...`, `go test -count=1 ./...`, `go vet ./...`,
  `make lint`, `make check-records`, `make markdownlint` all green.
* `go.mod` shows x/net v0.62.0 and x/text v0.43.0 (D1); tidy clean.

## More Information

* Advisory index: https://pkg.go.dev/vuln/ (IDs listed above).
* Implementation: [0021-PLAN-bump-x-net-and-x-text-to-clear-the-scan.md](0021-PLAN-bump-x-net-and-x-text-to-clear-the-scan.md).
