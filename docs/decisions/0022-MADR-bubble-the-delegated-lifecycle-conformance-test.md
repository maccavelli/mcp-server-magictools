---
status: accepted
date: 2026-11-29
decision-makers: MagicTools owner
---
# Run the delegated-lifecycle conformance test in a synctest bubble so Windows timer granularity cannot fail it

## Context and Problem Statement

CI run 46265627112 (commit `3d30026`, 2026-11-29) failed on
windows/amd64 with exactly one test:

```text
--- FAIL: TestDelegatedLifecycleConforms (0.62s)
    service_adoption_test.go:184: servicetest: cancel during stop: the lab never saw the stop under way
```

The rerun of the same job passed on the same commit — a timing flake,
not a regression. The owner asked to find and fix it.

### Root cause (read in the code, 2026-11-29)

`TestDelegatedLifecycleConforms`
(`cmd/mcp-server-magictools/service_adoption_test.go:174-186`) runs
`servicetest.VerifyLifecycle` over `updateLifecycle` delegating to
`servicetest.FakeService` with **20 ms StopLatency, 5 ms Interval,
200 ms bounds, on the real clock**.

The failing check, `cancelDuringStop`
(go-selfupdate-lib `selfupdate/service/servicetest/lifecycle.go:431-467`):

1. arranges `SlowStop`, starts `Stop` in a goroutine;
2. polls `Observe()` every **10 ms** waiting for `Stopping == true`;
3. gives up after `StopBound` (200 ms) with "the lab never saw the stop
   under way".

The fake sets `stopping = true` when the stop is issued and clears it
`StopLatency` (20 ms) later (`fake.go:150-156`, `advance` at `:87-92`).
So the observation window is **20 ms wide**, sampled every 10 ms — two
samples on a precise clock.

On Windows, Go's timer/scheduler granularity is ~15.6 ms by default.
A 10 ms `time.Sleep` can take ~15.6 ms, and goroutine scheduling under
CI load adds more. Two consecutive late samples can straddle the whole
20 ms window: the poll sees `stopping=false` before the stop is issued,
then `stopping=false` again after the service has gone. The check then
keeps polling a window that already closed and fails at the bound.
Linux and darwin schedule at ~1 ms granularity, which is why only
Windows flakes.

### The library's own answer

go-selfupdate-lib already decided this class of problem: its record
`docs/decisions/0038-PLAN-pinned-plans-lifecycle-conformance-and-bubble-tests.md`
(sibling repository, cited by name) puts every fake-driven timed test
in a `testing/synctest` bubble, and its own
`taskscheduler/conformance_test.go:111` runs `VerifyLifecycle` inside
`synctest.Test`. `FakeService` is documented as bubble-ready
(`fake.go:47-52`: "in a testing/synctest bubble its bounds cost no wall
time"). The `servicetest` example's comment says the same: "in a test,
run it in a testing/synctest bubble".

MagicTools' adoption test (record
[0012-PLAN-make-the-per-user-launchagent-lifecycle-correct-restartable-and-verifiable.md](0012-PLAN-make-the-per-user-launchagent-lifecycle-correct-restartable-and-verifiable.md),
P11) was written on the real clock and never moved into a bubble.

### Facts that make the bubble safe here

* The test's whole world is in-memory: `FakeService` (mutex + time
  package), `updateLifecycle` with `job` and `installedFn` set (no
  platform calls — `serviceJob()` returns `l.job` directly,
  `update_service.go:172-175`). No real process, file wait, network or
  `httptest` — the 0038 bubble rules are satisfiable.
* `synctest.Test` is stable in Go 1.25+; this module's floor is 1.27.4.
* The library's own conformance test proves `VerifyLifecycle` runs
  correctly inside a bubble.

## Decision Drivers

* A conformance test must fail on contract violations, not on the host
  scheduler's granularity.
* The fix should follow the library's established pattern, not invent
  a local one (bigger sleeps, retry loops, platform skips).
* No production behavior changes; this is test-only.

## Considered Options

* Move the test into a `testing/synctest` bubble, matching the library's own conformance tests
* Widen the timings (e.g. StopLatency 200 ms, Interval 50 ms) on the real clock
* Skip or retry the test on Windows

## Decision Outcome

Chosen option: "Move the test into a `testing/synctest` bubble",
because it removes the wall-clock dependency entirely — fake time
advances only when every goroutine is blocked, so the 20 ms window is
observed deterministically on every OS — and it is the pattern
go-selfupdate-lib itself mandates and demonstrates.

The test body wraps in `synctest.Test(t, func(t *testing.T) { ... })`;
the fake's bounds stay as they are (they are bubble time now, costing
no wall time). No production file changes.

## Consequences

* Good, because the flake's mechanism (real-clock sampling of a 20 ms
  window) no longer exists; the test also becomes near-instant.
* Good, because MagicTools' conformance test now matches the library's
  documented testing contract.
* Bad, because a future edit that adds a real-world wait (file, process,
  network) inside the bubble will deadlock the test — the 0038 rules
  forbid exactly that, and the failure is loud, not silent.
* Neutral, because the 0012 P11 execution record's "200 ms bounds"
  wording stays true; the bounds are unchanged, only the clock differs.

## Confirmation

* `TestDelegatedLifecycleConforms` passes on windows/amd64, darwin/arm64
  and linux/amd64, repeated runs (`-count=20`), with no real-time waits.
* The test still fails when the contract is broken (the library's own
  broken-lifecycle tests prove the verifier's checks; this test's
  delegation path is unchanged).
* Full suite, vet, lint, record checks green.

## More Information

* go-selfupdate-lib
  `docs/decisions/0038-PLAN-pinned-plans-lifecycle-conformance-and-bubble-tests.md`
  and `selfupdate/service/taskscheduler/conformance_test.go` (sibling
  repository `../go-selfupdate-lib`).
* CI evidence: run 46265627112 first attempt failed, rerun passed,
  same commit `3d30026`.
* Implementation:
  [0022-PLAN-bubble-the-delegated-lifecycle-conformance-test.md](0022-PLAN-bubble-the-delegated-lifecycle-conformance-test.md).
