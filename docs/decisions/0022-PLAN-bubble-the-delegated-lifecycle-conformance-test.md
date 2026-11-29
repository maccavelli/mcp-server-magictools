---
status: implemented
date: 2026-11-29
associated-madr: "0022-MADR-bubble-the-delegated-lifecycle-conformance-test.md"
---
# Implement the synctest bubble for the delegated-lifecycle conformance test

Associated MADR: [0022-MADR-bubble-the-delegated-lifecycle-conformance-test.md](0022-MADR-bubble-the-delegated-lifecycle-conformance-test.md)

## Grounding Reference

* Failing check: go-selfupdate-lib
  `selfupdate/service/servicetest/lifecycle.go:431-467`
  (`cancelDuringStop`, 10 ms real-clock poll of a 20 ms window).
* Test: `cmd/mcp-server-magictools/service_adoption_test.go:174-186`.
* Library pattern: go-selfupdate-lib
  `selfupdate/service/taskscheduler/conformance_test.go:111`
  (`synctest.Test` around `VerifyLifecycle`).
* CI evidence: run 46265627112, commit `3d30026` — windows failure,
  rerun success.

## Prerequisites

* Owner asked to find and fix the Windows flake (2026-11-29).
* No built binary of this module is run on this machine; verification
  is tests only, on the dev-host fleet for cross-GOOS runs.

## Goal

`TestDelegatedLifecycleConforms` runs in a `testing/synctest` bubble
and passes deterministically on all three CI platforms.

## Scope

One test file: `cmd/mcp-server-magictools/service_adoption_test.go`.
No production changes, no dependency changes, no sibling-repository
changes.

## Implementation Steps

1. Wrap the test body in `synctest.Test(t, func(t *testing.T) { ... })`;
   add the `testing/synctest` import. Keep the fake's bounds and the
   `LifecycleCase` exactly as they are.
2. Verify locally: `go test -count=20 -run TestDelegatedLifecycleConforms ./cmd/mcp-server-magictools`.
3. Verify on the Windows dev host (the flaking platform) and a Linux
   target via `run-on-host`, same repeated run.
4. Full suite + vet + lint + record checks; record results below.

## Rollback

Revert the single commit; the test returns to the real clock (and its
flake). Nothing else is touched.

## Completion Criteria

* Repeated runs green on windows/amd64, darwin/arm64, linux/amd64.
* Full suite and checks green.
* Execution record complete.

## Execution record

### Pass 1 — 2026-11-29, bubble and verify

* `service_adoption_test.go`: test body wrapped in `synctest.Test`;
  `testing/synctest` import added; bounds and LifecycleCase unchanged.
  Comment names the mechanism and MADR 0022.
* Repeated runs (`-count=20 -run TestDelegatedLifecycleConforms`):
  * darwin/arm64 (session host): ok 0.770s.
  * windows/amd64 (dev host, run-on-host): ok **0.031s** — the whole
    20-run suite now costs less wall time than one real-clock run used
    to; the 200ms bounds are bubble time.
  * linux/amd64 (WSL Ubuntu-24.04, run-on-host): ok.
* Full suite (session host, run-heavy): all packages ok, 36s.
* `gofmt` clean; `go vet` clean; `make lint` 0 issues.
* Plan status → implemented.
