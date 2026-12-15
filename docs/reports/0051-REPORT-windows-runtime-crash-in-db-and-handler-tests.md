---
status: complete
date: 2026-12-15
---

# Windows runtime crash in the db and handler tests: diagnosis

## Purpose and authority

CI run 49569239014, on commit `dcf4d44`, failed in the "Go (windows/amd64)"
job, step "Test". The next two runs passed. The follow-up list recorded it as
"a possibly flaky Windows test on dcf4d44". This report scopes that follow-up.
It decides nothing and authorizes nothing. Any change it points to needs its
own MADR and PLAN.

Everything below comes from reading the failure log, the tree at `c3bb6b2`,
the Go 1.27.5 runtime source and the module cache, and from the Go issue
tracker and Gerrit on 2026-12-15. The bounded reproduction on the Windows
laptop is in section 4. No code was changed. This report and its
`docs/README.md` row are the only files added.

## Verdict up front

- **Cause: a known Go runtime bug on windows/amd64, golang/go#81238. Recent
  Intel hosts in the GitHub windows runner pool expose it. Confidence: high.**
  The failure log matches the reports on that issue in every field that can
  be compared. It shows the same two fatal errors, the same `sigtramp` return offset inside a
  system DLL (`...33436`), and the same 8 KiB goroutine stacks.
- Windows writes its exception frame onto the goroutine stack that faulted.
  The Go runtime reserves 4,096 bytes for it. On hosts with AVX-512, and
  above all on hosts with AMX, the frame is larger: about 11.7 KiB with AMX.
  Up to Go 1.27.4 the extra bytes silently overwrote the heap below the stack.
  Go 1.27.5 carries a check that turns the overwrite into
  `fatal error: exception dispatched below goroutine stack bottom`. That is
  why the failure first appeared after the move to 1.27.5.
- The second error, `unsafe.Slice: len out of range` in
  `runtime.hexdumpWords`, is a separate runtime defect. The traceback printer
  cannot print a frame that lies wholly below the stack, so the useful stack
  trace is lost. It is fixed on master by CL 863961 and has not been
  backported.
- The trigger in this repository is ordinary and legitimate. Both packages
  have tests that dereference a nil pointer on purpose and recover the panic.
  That is a hardware access violation, so Windows dispatches an exception.
  The stale-instance kill logged just before the db crash is a coincidence:
  it ends a child process and cannot touch the parent's memory.
- The Windows laptop cannot reproduce it. Its CPU, an Intel Core i9-14900HX,
  has neither AVX-512 nor AMX, so its frame fits the 4 KiB reserve.
- Upstream has no fix yet. CL 828724, which sizes the reserve from the host,
  is still open, and Go 1.27.6 is not released.

## 1. The evidence

### 1.1 The failing run

- Run 49569239014, job "Go (windows/amd64)", runner image
  `windows-2025-vs2026` 20261207.335.1, Windows Server 2025 10.0.26100, Go
  1.27.5, `CGO_ENABLED=0`, `GOTOOLCHAIN=local`. The step is `go test ./...`
  (`.github/workflows/ci.yml:289`, matrix row `ci.yml:264`). The runner's CPU
  model is not in the log.
- 24 packages passed. Two failed with a runtime fatal error, not a test
  assertion:
  - `internal/db`, after 18.947 s;
  - `internal/handler`, after 3.716 s.
- Both crashes are identical in shape:

  ```text
  fatal error: exception dispatched below goroutine stack bottom
  runtime.sigtrampgo(...)  runtime/signal_windows.go:141
  sigtramp()               runtime/sys_windows_amd64.s:48
  runtime: g N: unexpected return pc for sigtramp called from 0x7ffc52b33436
  stack: frame={sp:..., fp:...} stack=[lo,hi)
  fatal error: unsafe.Slice: len out of range
  panic during panic
  runtime.hexdumpWords(lo, 0xffff..., ...)  runtime/hexdump.go:34
  runtime.tracebackHexdump(...)             runtime/traceback.go:1465
  ...
  stack trace unavailable
  ```

- Measured from the log:

  | Package | goroutine | stack `[lo, hi)` size | `sigtramp` SP below `lo` | hexdump length |
  | --- | --- | --- | --- | --- |
  | `internal/db` | 53010 | 8,192 bytes | 5,032 bytes | -4,512 (wrapped) |
  | `internal/handler` | 506 | 8,192 bytes | 5,672 bytes | -5,152 (wrapped) |

- The return address `0x7ffc52b33436` is the same in two separate test
  processes. The two test binaries are mapped at different bases
  (`0x7ff695…` and `0x7ff638…`). So the address lies in a system DLL, which
  Windows maps at one base per boot for every process. It is the code that
  calls vectored exception handlers, the normal caller of the Go handler. The
  moby report on golang/go#82978 shows the same low bytes, `0x7ff9d2e33436`,
  on another runner.
- Just before the db crash, the log shows
  `WARN Stale instance detected; terminating it pid=2472` and then
  `INFO Stale instance terminated pid=2472`. The handler crash follows that
  package's own log lines from 14:58:10. Nothing in the handler log points to
  process handling.

### 1.2 What changed between the failing and passing runs

Nothing that the tests compile. `dcf4d44` changed only `Makefile`, Python
scripts and one record. A `git diff --stat` over `*.go`, `go.mod`, `go.sum`
and `.github` is empty between `9261832` and `dcf4d44`, and also between
`dcf4d44` and `476af4c`, which passed (run 49578039826). The pathspec was
first checked against `f64863c..f26781a`, where it lists 15 Go files. The
same Go code therefore failed once and passed once on the same runner image.
That rules out a regression in the commit itself.

None of the other recent failed runs failed in the Windows Go job. The three
on 2026-12-13 failed in Smoke (linux, darwin) and in the Linux release-build
test.

## 2. Code paths

### 2.1 The stale-instance kill (db)

- `internal/db/cleanup_windows.go:77-123` `cleanupStaleProcess` reads
  `server.pid` and opens the recorded pid with
  `PROCESS_TERMINATE | SYNCHRONIZE | PROCESS_QUERY_LIMITED_INFORMATION`
  (`:19`, `:135-140`). If that process is alive, is not this process, the
  store lock is free and its executable matches, the function ends it.
- `:151-163` `endStaleProcess` logs "Stale instance detected; terminating
  it", calls `windows.TerminateProcess(h, 1)`, waits up to 3 s with
  `WaitForSingleObject`, then logs "Stale instance terminated".
- The test that drives it is
  `internal/db/cleanup_kill_windows_test.go:91-107`
  `TestCleanupEndsStaleInstance_0029`. It starts this same test binary as a
  child with `CLEANUP_KILL_HELPER=wait` (`:24-32`, `:63-68`), writes the
  child's pid to `server.pid`, and lets the cleanup end it. So pid 2472 was
  the test's own child.
- `TerminateProcess` ends another process. It raises no exception in the
  caller and writes nothing into the caller's memory. Every Windows API call
  here goes through the syscall path, which runs on the thread's system
  stack (g0), and the stack-bottom check skips g0 (`signal_windows.go:140`).
  Nothing in this path can produce the observed fault on an 8 KiB goroutine
  stack. The log line happens to be the last one printed before the crash,
  because later db tests send slog output to a buffer (`captureLog`,
  `cleanup_kill_windows_test.go:80-87`, and its siblings).
- No `unsafe.Slice`, `mmap` or Windows memory-mapping call exists in this
  repository's own code. A search of `*.go` for `unsafe.Slice`, `Mmap`,
  `MapViewOfFile`, `OpenProcess`, `TerminateProcess` and `FindProcess` finds
  only the cleanup above, its tests, the token-privilege test in
  `cmd/mcp-server-magictools/deny_read_windows_test.go:113,134`, and the
  `internal/testsafety` guard lists. The `unsafe.Slice` in the crash text is
  the runtime's own, at `runtime/hexdump.go:34`.

### 2.2 Deliberate hardware faults (the likely trigger)

A nil dereference in Go code is a real access violation. Windows dispatches
it as an exception on the goroutine's own stack before Go turns it into a
panic. Both crashing packages have tests that do this on purpose:

- `internal/db/store_close_recover_test.go:396-399` `derefNil` returns `*p`
  for a nil `p`. `TestPanicOrigin_NamesTheRaisingFunction` (`:412-431`)
  calls it under `recover` (`:401-408`).
- `internal/handler/list_tools_characterization_test.go`:
  - row L20 (`:517-527`) sends a request whose session is a nil
    `*ServerSession` inside a non-nil interface, and `ID()` dereferences it;
  - row L22 (`:549-566`) returns a typed-nil `*mcp.ListToolsResult`.

  Both are recovered by the `tools/list` recover layer at
  `internal/handler/list_tools_handler.go:40-44`.

Production code has the same exposure. Any recovered nil dereference in a
handler counts. Examples are the recover layers in `list_tools_handler.go:41`,
`proxy_handlers.go:104` and `background_pool.go:39`.

### 2.3 Badger and bleve memory maps

- Badger v4.9.1 maps files through `github.com/dgraph-io/ristretto/v2`
  v2.2.0, `z/mmap_windows.go:18-72`. That code calls `CreateFileMapping` and
  `MapViewOfFile` for the whole file, after truncating the file to the mapped
  size. `munmap` (`:74-76`) calls `UnmapViewOfFile`. bleve uses
  `github.com/blevesearch/mmap-go` v1.2.0.
- A read through a mapping after it is unmapped would also be an access
  violation in Go code, and would hit the same runtime bug. Nothing in the
  log points to one. The "store closing" warnings in the db log are the
  store's close gate refusing writes, and are logged, not faulted. This path
  is a possible second trigger only. It is not shown to be the cause.

## 3. The Go runtime findings

| Item | What it says | State on 2026-12-15 |
| --- | --- | --- |
| [golang/go#81238](https://github.com/golang/go/issues/81238) | On windows/amd64, exception dispatch can write below a goroutine stack and corrupt the Go heap. Reproduced on GitHub-hosted Windows Server 2025 runners with Intel Xeon Platinum 8573C and 6973P-C (AMX). Measured frame: 11,567 to 11,696 bytes against a 4,096-byte `stackSystem`. A recovered nil dereference is enough. | Open, Backlog |
| [CL 824724](https://go.dev/cl/824724) (commit `d58290fefd`) | Adds the check in `sigtrampgo` that throws "exception dispatched below goroutine stack bottom". It detects the overwrite and does not prevent it. | Merged on master 2026-08-31 |
| [CL 863173](https://go.dev/cl/863173) | Backport of CL 824724 to release-branch.go1.27. This is the check that fired in our run (`signal_windows.go:137-142` in the local 1.27.5 source). | Merged 2026-11-20, shipped in 1.27.5 |
| [golang/go#82978](https://github.com/golang/go/issues/82978) | 1.27 backport issue for #81238. A moby maintainer reports the same two fatal errors in two packages after moving to Go 1.27.5 on a Windows Server 2025 runner. | Open, milestone Go1.27.6 |
| [CL 828724](https://go.dev/cl/828724) | The fix: size the Windows exception-stack reserve from the host at startup, which gives 16 KiB minimum stacks on AMX hosts. Validated in the thread by two independent A/B runs (stock thousands failed, patched none failed on AMX hosts). Server 2016 is not fully covered. | Open (status NEW, patch set 4; a Code-Review +2 lapsed on 2026-11-26) |
| [CL 863961](https://go.dev/cl/863961) | "runtime: don't hexdump a frame that is not on the stack". It fixes the secondary `unsafe.Slice: len out of range`. A commenter on #81238 names [golang/go#83101](https://github.com/golang/go/issues/83101) as its issue and has asked for backports. | Merged on master 2026-12-01, not backported |
| Go releases | The tags `go1.27.0` to `go1.27.5` exist. There is no `go1.27.6` tag. | No fixed release |

Data from the thread that bears on our runner:

- Size of the frame Windows writes, by host CPU (lEx0, jmrplens):

  | Host CPU | Frame size | Room in a 4,096-byte reserve |
  | --- | --- | --- |
  | AVX2, for example AMD EPYC 7763 | about 2.9 KiB | fits |
  | AVX-512 without AMX | about 4.5 KiB | can reach a few hundred bytes below `lo` |
  | AMX, Xeon 8573C or 6973P-C | about 12.8 KiB deep | can reach about 8.6 KiB below `lo` |

  Our two crashes reached 5,032 and 5,672 bytes below `lo`, which only the
  AMX class reaches.
- On AMX runners the stock runtime failed every run of a fault-heavy
  workload. Other hosts never failed. The pool mixes AMD and Intel hosts, so
  a job lands on an AMX host only some of the time. That explains one failure
  followed by two passes.
- Workaround seen in the wild: one project patches the runner's
  `GOROOT/src/runtime` with CL 828724 in its Windows CI jobs, and the patch
  turns itself off once a toolchain carries the fix (stokaro/ptah PR 5917).

## 4. Reproduction on the Windows laptop

Host: the Windows laptop, Intel Core i9-14900HX (Raptor Lake: AVX2, no
AVX-512, no AMX), Windows 10.0.26300, Go 1.27.5, natively through
`run-on-host --need windows`. WSL was not used, and no built magictools
binary was run.

| Run | Command | Exit | Result |
| --- | --- | --- | --- |
| 1 | `CGO_ENABLED=0 go test -count=20 ./internal/db/ ./internal/handler/` | 0 | `internal/db` ok after 323.4 s, `internal/handler` ok after 251.7 s: 20 passes of each, with no fatal error or exception text. |
| 2 | `CGO_ENABLED=1 go test -race -count=20 ./internal/db/ ./internal/handler/`, with `run-on-host --race` | 1 | `internal/handler` ok after 370.4 s: 20 passes. `internal/db` FAIL after 600.6 s with `panic: test timed out after 10m0s`, during `TestWipeDatabase`. |

Notes on the runs:

- `-race` needs cgo on Windows. The laptop has cgo available: `go env
  CGO_ENABLED` prints 1, and MinGW-w64 gcc 16.2.0 is on its PATH. So the race
  run was possible, and it ran.
- Run 2's db failure is `go test`'s default 10-minute timeout per package
  binary. Twenty race iterations of the db suite take longer than that.
- The db output holds no `fatal error`, no `exception dispatched` text and no
  `DATA RACE` report. How many db iterations finished before the timeout
  cannot be read from the log.
- A repeat with `-timeout 60m` was not run, because the brief called for each
  command once.
- The logs are kept in the session scratch directory and are not committed.

These passes are what the upstream data predicts for this CPU. They do not
count as evidence against the cause above. Only an AMX host can show the
fault, and the fleet's only Windows host has no AMX.

## 5. Classification

| Candidate | Verdict | Evidence |
| --- | --- | --- |
| (a) Go runtime bug on Windows | **Primary cause** | The crash text matches golang/go#81238 and #82978. The check that fired is the 1.27.5 backport of CL 824724. The secondary fatal is the separate `tracebackHexdump` defect fixed by CL 863961. |
| (d) CI runner environment | **Necessary condition** | Only hosts whose exception frame is larger than 4 KiB overflow. GitHub's windows-2025 pool includes AMX Xeons. The same code passed on the next two runs and on the Windows laptop, which has no AVX-512. |
| (b) This repository's code | **Trigger only, not a defect** | Tests recover deliberate nil dereferences (`store_close_recover_test.go:396-418`, `list_tools_characterization_test.go:517-566`). That is valid Go. The stale-instance kill cannot corrupt the parent (§2.1). |
| (c) A dependency (Badger, bleve mmap) | **Not shown** | `z/mmap_windows.go` is a plain `MapViewOfFile`. It is a possible second trigger only if something read a mapping after unmap, and nothing in the log shows that. |

**Proven:**

- The two crashes are the runtime's stack-bottom check firing on 8 KiB
  goroutine stacks, with the exception frame 5,032 and 5,672 bytes below the
  stack.
- The second fatal is the traceback printer's wrapped length. The numbers in
  the log reproduce exactly from `hi = fp + 256` and `lo = stack.lo`.
- The Go code under test was identical in the failing and passing runs.
- The stale-instance path ends a child process only.
- The upstream bug, its detection backport in 1.27.5, and the open state of
  the fix.

**Inferred:**

- That the runner was an AMX host. Its CPU is not in the log, but the
  distance below the stack fits only that class in the published
  measurements.
- That the faulting instruction was one of the deliberate nil dereferences.
  The exception record is never printed, because the check throws first.
- That the db and handler crashes had the same cause in each process. They
  have the same signature, but each was a separate process.
- That earlier Windows runs on Go 1.27.4 or older on an AMX host may have
  corrupted memory silently and still passed. No such run was examined.

## 6. Recommended next steps

Each step needs its own record before any change. The report recommends;
the owner decides.

1. **Add a CI rerun-and-classify policy for this signature, pending an
   upstream fix.** Make the Windows Go job print the runner CPU, for example
   by reading `Win32_Processor.Name` in a step before the tests. When `go
   test` fails, the job retries once only if every failing package died with
   `exception dispatched below goroutine stack bottom`. Any other failure
   still fails at once.
   - Cost: one small record in the 0045 family or a new one, about 30 lines
     of workflow and a Python helper with its test. Some Windows CI minutes on
     AMX hosts.
   - Risk: it hides the bug on AMX runners. Logging the CPU and the retry
     keeps it visible. This is the cheapest step that stops false reds.
2. **Move the Go pin when a fixed release ships, and watch upstream until
   then.** Track golang/go#82978 (Go1.27.6) and CL 828724. Amend
   `0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md`,
   or write its successor, to move to the first 1.27.x release that carries
   CL 828724 and CL 863961's backport. The released binary needs this too: a
   magictools binary built with 1.27.5 on an AMX Windows machine would crash
   the same way on any recovered nil dereference in a handler.
   - Cost: a routine pin move once the release exists, which is low.
     Waiting costs nothing, but the date is unknown and the fix may slip past
     1.27.6.
3. **Optional: patch the CI toolchain with CL 828724 now, as stokaro/ptah PR
   5917 does.** Apply the vendored patch set to the Windows job's
   `GOROOT/src/runtime` before the tests. Assert that the patched reserve
   symbol is present, and turn the patch off once the toolchain has the fix.
   - Cost: a record, a vendored patch, and a Python step with a check that
     fails when the patch did not apply. Tying CI to an unmerged patch set
     carries maintenance risk.
   - It fixes CI only. Release binaries built by the release job would still
     carry the bug unless the release toolchain is patched too, which is a
     much larger decision.

Changing the tests so they make no deliberate nil dereferences is not
recommended. Those tests pin real recover behaviour, and production code can
still fault the same way.
