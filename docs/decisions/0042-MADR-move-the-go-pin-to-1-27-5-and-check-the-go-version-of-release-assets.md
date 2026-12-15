---
status: accepted
date: 2026-12-15
decision-makers: repository owner
consulted: "govulncheck v1.9.0 (database updated 2026-12-11 21:51 UTC) under go1.27.4, go1.27.5, go1.26.11 and go1.26.12 on scratch copies of HEAD; govulncheck -mode=binary on binaries built into a scratch directory and never run; actions/setup-go v7.0.0 README at the pinned commit; the reusable publish workflow this repository calls, at its pinned commit; the coordinator's fleet measurements of 2026-12-11; a scratch trial of the hnsw fold (a `git archive` copy of HEAD, offline `go mod tidy`, `go build`, `go vet`, golangci-lint v2.15.0) and a prototype of the Go-version sweep on scratch copies, 2026-12-11; the delta review of 2026-12-11 and the owner's rulings of that day"
informed: "the owner, whose live service runs an installed build of this server; the fleet coordinator"
---

# Move the Go pin to `go 1.27.5`, fold the hnsw fork into the main module, and check the Go version of release assets before they replace a live binary

## Context and Problem Statement

The owner, 2026-12-11, on the fleet: "i had to update the go version and toolkits to 1.27.5 due to a CVE vulnerability that
just came out. i want the environment assessed, documentation updated, and stable before we resume real coding work."
Then, on this repository: "add the mcp-server-magictools repo to this work". The standing ruling applies: "There is no
need for backwards compatibility engineering".

This repository is an application. Its installed builds run as the owner's live service on this macOS machine and on the
Linux machine (installed v1.6.0, built with go1.27.4). Per the coordinator's measurement of 2026-12-11,
`govulncheck -mode=binary` on that build reaches GO-2026-7037, -7038, -7039, -7049, -7051 and -7052 (standard library
`net/http`, `net/http/httputil`, `net/http/internal/http2`, `mime/multipart`, `encoding/json`), each fixed in go1.27.5,
with `golang.org/x/net v0.62.0`. The owner ruled that installed binaries are fixed by patch releases after the pins land;
tags and releases are the owner's.

The owner's standards for the sibling repositories, set here as this repository's own rows where they apply (quoted by
label, only as labels): "Number by content (Recommended)"; "raise the floor to 1.26.12 anywhere relevant"; the one-off
verification scripts become committed Python under `scripts/` with their plants as tests.

The owner's rulings for this repository, 2026-12-11, each recorded as a decided row below: on the fork, "Fold it in now"
(S5, S29 to S41); on the go-selfupdate-lib requirement, "Leave v1.26.3 (Recommended)" (S8); on the release timing, "After
the smokes (Recommended)" (S14); on the fold's test dependency and lint findings (QC and QD), "Std-lib tests, fix all 14
(Recommended)" (S33, S36); on doc-statement checks (QA), "Gates check pins only (Recommended)" (S24).

**Evidence index.** Read or observed on 2026-12-11 at HEAD `945e410` (tree clean; two commits ahead of origin). Scratch
copies were `git archive` extractions of the tree; the proxy was used on one scratch copy for the `x/net` trial only.

- **E1, the pins [read].** `go.mod:3` is `go 1.27.4`; there is no `toolchain` line (`git log -S'toolchain go1.27.4' --
  go.mod` names `73684c6`, 2026-11-29, which removed it; record 0006 added it on 2026-11-18). `internal/forks/hnsw/go.mod:3`
  is `go 1.26.11`. `go.mod:131` is `replace github.com/coder/hnsw v0.6.1 => ./internal/forks/hnsw`. There is no `go.work`.
  The tree holds two `go.mod` files; after the fold it holds one (S5, S29).
- **E2, how CI chooses Go [read, and the action's documentation].** Four `actions/setup-go` steps, each pinned by commit
  to v7.0.0 with `go-version-file: go.mod`: `ci.yml:54` (`go`), `:195` (`race`), `:224` (`go-native`, a macOS and a Windows
  leg), `:298` (`release`). No step sets `go-version`, and no workflow, Makefile or script sets `GOTOOLCHAIN`
  (`git grep` over `.github`, `Makefile`, `scripts`: none). The action's README at the pinned commit, line 25: "Supports
  both `go` and `toolchain` directives in `go.mod`. If the `toolchain` directive is present, its version is used;
  otherwise, the action falls back to the `go` directive." So with no `toolchain` line, CI builds with the `go` line.
  Record 0006's E3 read the same sentence.
- **E3, what consumers inherit.** This module is an application; no sibling `go.mod` requires it (0006 E9, not
  re-observed). The general rule (a dependency's `toolchain` line is ignored, its `go` line is a floor) is cited from
  go-tui-lib's 0033 E2 (the Go documentation) and go-llmprovider-sdk's 0101 F7 (the experiment), not re-read here.
- **E4, the baseline [observed on a scratch copy of HEAD].** `govulncheck ./...` under go1.27.4 (the module-cache
  toolchain, run with `GOTOOLCHAIN=local` from `$(go env GOMODCACHE)/golang.org/toolchain@v0.0.1-go1.27.4.darwin-arm64/bin`;
  `GOTOOLCHAIN=go1.27.4` fails here only because an empty `golang.org/dl` wrapper at `~/go/bin/go1.27.4` shadows the
  cached toolchain) exits 3 with six vulnerabilities, all standard library, GO-2026-7052, -7051, -7049, -7039, -7038,
  -7037, each "Fixed in" go1.27.5. Traces include `internal/vector/client.go:338` (`http.Client.Do`),
  `internal/llm/pool.go:420` and `cmd/mcp-server-magictools/main.go:733` and `:1060` (`http.Server.Serve` and `Shutdown`).
  Under go1.27.5 the same command exits 0, "No vulnerabilities found." The nested fork under go1.26.11 and go1.26.12:
  exit 0, "affected by 0 vulnerabilities".
- **E5, `x/net` [observed].** `go list -m all`: `golang.org/x/net v0.62.0`, `golang.org/x/crypto v0.58.0` (graph only),
  `golang.org/x/sys v0.49.0`, `golang.org/x/text v0.43.0`. `go mod why -m golang.org/x/net` says it is needed through
  `internal/db` to `github.com/dgraph-io/badger/v4` to `golang.org/x/net/trace`; `go.mod:126` is `// indirect`. For
  `x/crypto` it says "main module does not need module golang.org/x/crypto" and `go.mod` does not list it. GO-2026-7051 and
  -7052 name "Fixed in: golang.org/x/net@v0.64.0".
- **E6, the bump trial [observed on a scratch copy, proxy used there only].** `go get golang.org/x/net@v0.64.0` then
  `go mod tidy` under go1.27.5 moved `go.mod`: `x/net` v0.62.0 to v0.64.0, `x/sync` v0.24.0 to v0.25.0, `x/sys` v0.49.0 to
  v0.50.0, `x/term` v0.47.0 to v0.48.0, `x/text` v0.43.0 to v0.44.0; `go.sum` also moves `x/tools` v0.51.0 to v0.52.0
  (not in `go.mod`). The `go` line did not move; no `toolchain` line appeared; no module was added or removed;
  `x/crypto` is still absent. `govulncheck ./...` exit 0.
- **E7, binary mode [observed; binaries built into a scratch directory, read with `go version -m` and
  `govulncheck -mode=binary`, never run].** HEAD's tree built with go1.27.5: `go version -m` prints go1.27.5, govulncheck
  exit 0. The bumped tree with go1.27.5: exit 0. The bumped tree with go1.27.4: exit 3, the same six standard-library
  advisories and no `x/net` finding. So under go1.27.5 the module-level `x/net` advisories are not reached in this
  repository with or without the bump. The bump follows the owner's standard (the advisory's "Fixed in" version, with what
  tidy resolves), not a measured need; the record says so.
- **E8, the release path [read].** The release binaries are built by this repository's own `go` job (`ci.yml:120-170`,
  `make build-all`), checked for `CGO_ENABLED=0` with `go version -m` (`ci.yml:143-150`), uploaded, re-checked and staged by
  the `release` job (`ci.yml:322-329`), installed with the shipped installers by `installer-check` (`ci.yml:362-395`,
  `scripts/release_install_check.py`, which "never runs the binaries" and compares SHA-256 only), then published by
  `ci.yml:402-415` through `maccavelli/mcplib`'s `publish-selfupdate-release.yml` at commit `8d4d89f` (tag v1.4.1). I read
  that file whole at that commit (160 lines): it has no `setup-go` step, no `go` command and no `GOTOOLCHAIN`; it runs
  `gh`, `actions/checkout`, two shell scripts and `actions/attest-build-provenance`. So the publish path takes no Go
  version from any `go.mod`. **No step anywhere compares the Go version a release asset was built with to the pin.**
  Today's checks would pass a go1.27.4 asset.
- **E9, the library requirements [read].** `go.mod:19` requires `go-selfupdate-lib v1.26.3`, `:20` `mcplib v1.4.1`, both as
  imported code (`internal/client/sync_save_helpers.go:19` imports mcplib; the self-update path is
  `go-selfupdate-lib`'s, `docs/guides/platform-installation.md:112`). mcplib at v1.4.1 has `go 1.26.6` and no `toolchain`
  line. `govulncheck ./...` is clean under go1.27.5 with both. go-selfupdate-lib's v1.26.4 is the owner's to tag; this
  repository does not call go-selfupdate-lib's reusable workflows, so the sibling ruling that moves those workflow pins
  does not apply here.
- **E10, mentions of the old pins outside `docs/decisions/` and `docs/reports/` [`git grep -n -E '1\.27\.4|1\.26\.11'`].**
  Current state, must change: `Makefile:22` (`MOD_VERSION := 1.27.4`, defined, used nowhere), `README.md:160-161`,
  `docs/guides/platform-installation.md:178`, `go.mod:3`. History, stays: `internal/util/jsonindent_test.go:32` ("captured at
  HEAD f82ea37 on go1.27.4"). Test data, stays: `internal/handler/go_binary_test.go:18,19,41,50,96,122` (`go1.27.4`) and
  `:18,35,58,97` (`go1.26.11`), version names in a temporary SDK directory that exercise newest-wins ordering and say nothing
  about the pin. The fork's `go.mod:3` goes with that file when the fork is folded (S5, S29). This pattern named only
  the two old pins; the Go-version sweep of E16 also finds two code comments naming older Go versions.
- **E11, lint [read].** `ci.yml:89` installs `golangci-lint@v2.15.0` with `go install` under the job's Go, and `ci.yml:90-93`
  runs `make lint` for linux, windows and darwin. `Makefile:74` still prints `@latest` as the install hint (0006 left it).
- **E12, no changelog [read].** The repository has no `CHANGELOG*` (0006 said so; `ls` at HEAD agrees). Release notes come
  from `gh release create --generate-notes` in the publish workflow.
- **E13, the live-service rule [read, `CLAUDE.md`, "A built binary beside the live service"].** No built binary of this
  module runs on this macOS machine or the Linux machine, and the live service is never started, stopped or signalled.
  Tests may run there (`docs/guides/testing-and-process-safety.md`, record 0010). Sites that run or install a built binary:
  `Makefile:79` (`run`), `:83` (`install`, which replaces `~/.local/bin`'s binary), `:91` (`version`),
  `docs/guides/platform-installation.md` (the "Build current source" `--version` call), `scripts/magictools_smoke/`
  (owner-run), and `ci.yml:137`, `:277`, `:332` (hosted CI runners, where no live service exists). An ignored built binary
  sits in the tree root and `dist/`; both are the owner's and untouched.
- **E14, the release number [observed].** `git describe --tags --abbrev=0` is `v1.6.0` (2026-12-05); 57 commits sit above
  it, 9 of them `feat`.
- **E15, the fold [read at HEAD, and a scratch trial].** The fork is 11 tracked files (`git ls-files internal/forks`):
  `LICENSE` (CC0 1.0 Universal, line 3), the upstream `README.md`, `distance.go`, `encode.go`, `graph.go`,
  `graph_e_test.go`, `graph_idx_test.go`, `heap/heap.go`, `heap/heap_test.go`, `go.mod` (module `github.com/coder/hnsw`)
  and `go.sum`. The root names it at `go.mod:11` (`require github.com/coder/hnsw v0.6.1`) and `go.mod:131` (the
  `replace`); the root `go.sum` has no `coder/hnsw` line. Imports of the old path: `internal/vector/store.go:18`,
  `internal/vector/init_helpers.go:12`, and the fork's own `graph.go:11` (`github.com/coder/hnsw/heap`). Comments the fold
  makes false: `store.go:594` ("The `github.com/coder/hnsw` library has a critical native fault") and `encode.go:322-324`
  ("would orphan the natefinch/atomic dependency and require a go.mod change"). The fork's non-test imports outside the
  standard library are `github.com/viterin/vek/vek32` (`distance.go:7`), `github.com/natefinch/atomic` (`encode.go:13`)
  and `golang.org/x/exp/maps` (`graph.go:12`), all three already `// indirect` in the root (`go.mod:113`, `:97`,
  `:124`). `heap/heap_test.go:8` imports `github.com/stretchr/testify/require` (six `require.` calls, lines 24, 49, 50, 53,
  54, 62); no other Go file of the tree imports testify and the root `go.mod` does not require it. The fork's local fixes
  carry tags in comments and have regression tests: HNW-2, HNW-3, HNW-4, HNW-12 (`graph_e_test.go`), IDX-4
  (`graph_idx_test.go`), IDX-1 (`heap_test.go`), and IDX-7, IDX-10 in code. No workflow, Makefile target or guide names
  the fork; `docs/architecture.md:140-141` and `.markdownlint-cli2.jsonc:124` (`!**/internal/forks/**`) do. **Trial**, on a
  `git archive` copy of HEAD, `GOPROXY=off`, under go1.27.5: delete the fork's `go.mod` and `go.sum`, rewrite the three
  imports to `github.com/maccavelli/mcp-server-magictools/internal/forks/hnsw[/heap]`, remove `go.mod:11` and `:131`, set
  `go 1.27.5`, remove `heap/heap_test.go` (standing in for its rewrite, which adds no import), then `go get
  golang.org/x/net@v0.64.0` and one `go mod tidy`: both exit 0, offline. The `go.mod` diff is exactly: `go 1.27.4` to
  `go 1.27.5`; `coder/hnsw v0.6.1` and the `replace` removed; `natefinch/atomic v1.0.1`, `viterin/vek v0.4.2` and
  `golang.org/x/exp v0.0.0-20260410095643-746e56fc9e2f` moved from `// indirect` to the direct block at the same
  versions; E6's `x/net`, `x/sync`, `x/sys`, `x/term`, `x/text` moves. `chewxy/math32` and `viterin/partial` stay
  indirect. The `go.sum` diff is only E6's hashes (`x/net`, `x/sync`, `x/sys`, `x/term`, `x/text`, `x/tools`); no module
  is added. Then `go mod tidy -diff`, `go build ./...` and `go vet ./...` exit 0. `golangci-lint run -c .golangci.yml
  ./internal/forks/...` (v2.15.0) exits 1 with 14 findings, the same lines the review listed: errcheck `encode.go:342`,
  `heap/heap.go:30`, `:70`, `:96`; gosec `encode.go:338` (G304), `graph.go:253` (G404); revive `distance.go:21`,
  `graph.go:291`, `:296` (builtin `max`), `:312`, `:324`, `:337` (receiver naming); unparam `encode.go:125`, `:137`.
  Over `./...` it reports the same 14 plus E17's one.
- **E16, the Go-version sweep [a scratch prototype, not committed].** The PLAN's first `stray-version` pattern,
  `1\.2[67]\.N`, also matches module versions: `go.mod:19` and `go.sum:174-175` (`go-selfupdate-lib v1.26.3`, kept by
  S8), so it fails by construction. A pattern for Go versions only, `(?i)(?<![A-Za-z0-9])go ?1\.2[67]\.[0-9]+` (forms
  `go1.X.Y`, `go 1.X.Y`, `Go 1.X.Y`; not `vX.Y.Z`, not `MOD_VERSION`), over tracked files outside `docs/decisions/` and
  `docs/reports/` at HEAD finds `README.md:160-161`, `docs/guides/platform-installation.md:178`, `go.mod:3`, the fork's
  `go.mod:3`, `internal/client/cloexec_unix.go:13` ("Go 1.26.5 idiom"), `internal/handler/go_binary.go:12` ("go1.26.5 and
  go1.26.1"), `internal/handler/go_binary_test.go` (fixtures) and `internal/util/jsonindent_test.go:32`. Prototype runs on
  scratch copies: HEAD fails (exit 1); the folded trial tree of E15 with the S16 edits passes (exit 0) with `go.mod:19` and
  `go.sum:174-175` still at v1.26.3; each plant fails (exit 1): a stray `go1.27.4` appended to `docs/architecture.md`, a
  second `Go 1.26.5` line in `cloexec_unix.go`, the allowed `go_binary.go` line edited to `go1.26.6`, the fork's `go.mod`
  restored, the `replace` re-added, one old import restored in `store.go` (the last three by the fold's checks, S35). 8
  of 8 runs as expected.
- **E17, a pre-existing format finding [observed].** `gofmt -l` lists `internal/client/server_entity.go` at HEAD (struct
  field alignment at lines 57-77, last changed by `ed4d34b`, 2026-12-10). It is not this change's; it makes
  `gofmt -l cmd internal` and `make lint` (golangci-lint's `gofmt` formatter) non-empty with or without this change.
- **E18, the go-llmprovider-sdk requirement [read].** `go.mod:18` requires `go-llmprovider-sdk v1.35.0` and `:87`
  `go-llmprovider-sdk/authcontract v0.1.0 // indirect`; both modules' `go.mod` files at those versions (module cache) say
  `go 1.27.4` and carry no `toolchain` line. `73684c6` raised this root from `go 1.26.11` to `go 1.27.4` for that
  migration. go-llmprovider-sdk's record `0101-MADR-go-1-27-5-for-the-december-2026-standard-library-advisories.md`
  raises its `go` line to 1.27.5 in both modules with no tag now ("no library tags now"); its next tag's `go 1.27.5`
  is met by this root's `go 1.27.5`.

The question: how should this repository move to go1.27.5, and what keeps a release built with an older Go from reaching a
live binary?

## Decision Drivers

- The owner's words above; a release fixes the installed binaries.
- No compatibility-only rows (the owner's standing ruling).
- One statement of the version; every current statement agrees with `go.mod`, enforced by a committed script.
- The live service is never touched: no step runs a built binary here.
- Every verification script is committed Python with its plants as tests; a check is unused until seen to fail.
- Heavy runs queue (`run-heavy` here, `run-on-host --race` for race), never WSL for `-race`.
- The owner's fold ruling: the fork's code becomes first-party code of the one module, under its tests, lint and
  vulnerability scan, with no new dependency (CLAUDE.md, "Dependencies").

## Considered Options

- **A. `go 1.27.5` in `go.mod`, `x/net` v0.64.0 with what tidy resolves, the hnsw fork folded into the main module, a
  committed pin-agreement script, a Go-version check on release assets in CI and a documented owner-side check before
  install, and a patch-numbered-by-content release the owner tags.**
- **B. Move only `go.mod` and the docs.** Smaller; leaves E8's gap, so a go1.27.4 asset still passes every release check.
- **C. Do nothing now.** The installed binaries keep six reachable advisories.

## Decision Outcome

Chosen option: **A**, because it clears the advisories (E4, E7), closes the release-path gap (E8) and carries the
owner's rulings of 2026-12-11 (S5 and the fold rows S29 to S41, S8, S14, S24, S33, S36). No row is open.

### State table

| ID | Condition | Outcome | Check or test |
| :--- | :--- | :--- | :--- |
| S1 | root `go.mod:3` | decided: `go 1.27.5`, no `toolchain` line (the form since `73684c6`; 0006's two-line form is history) | the script's `go-line` and `no-toolchain` cases; `go list -m -f '{{.GoVersion}}'` prints 1.27.5; `git grep -n '^toolchain' -- '*go.mod'` empty; `go mod tidy -diff` exit 0 |
| S2 | how each CI job and each OS leg chooses Go | decided: unchanged. The four setup-go steps (`ci.yml:54`, `:195`, `:224`, `:298`; Linux, the race job, the macOS and Windows legs, the release job) read `go` from `go.mod` once `go.mod` says 1.27.5 (E2). No `go-version` or `GOTOOLCHAIN` is added | the script's `ci-go-source` case counts the four steps and refuses a `go-version:` literal or a `GOTOOLCHAIN`; CI on the owner's push (S27) |
| S3 | CI picking a different Go than `go.mod` | decided: the `go` job, which builds the release binaries, runs the script's `--toolchain` mode, which compares `go env GOVERSION` with `go.mod`'s `go` line. The `release` job builds nothing; it runs only the `--assets` mode on the downloaded binaries (S11), which reads the Go version each asset was built with | the script's `toolchain-mismatch` plant (a stub `go` reporting go1.27.4); the `go` job's step is red in CI if setup-go picks another Go; S11's checks for the `release` job |
| S4 | a floor job | out of scope: none exists, the `go` line is the one version CI builds; 0006's open question (a floor job) is not decided here | none |
| S5 | the nested fork `internal/forks/hnsw/go.mod:3` (`go 1.26.11`) | decided. The owner, 2026-12-11: "Fold it in now": the fork becomes an ordinary internal package of the main module within this change; its `go.mod`, `go.sum`, `require` and `replace` lines go, the import path changes, its tests move with it, its upstream licence and attribution are kept. So the fork has no `go` line of its own after the build; it builds under the root's `go 1.27.5` (S1). What the fold carries is S29 to S41; 0006's D5 gets a dated note (S39) | the script's `one-go-mod` case; `git ls-files '*go.mod'` prints only `go.mod`; S29 to S41's checks |
| S6 | `golang.org/x/net` and what tidy resolves with it | decided: `x/net` v0.64.0 and the changes `go mod tidy` makes (E6: `x/sync` v0.25.0, `x/sys` v0.50.0, `x/term` v0.48.0, `x/text` v0.44.0 in `go.mod`; `x/tools` v0.52.0 in `go.sum`). The record states honestly that go1.27.5 clears the binary scan without the bump (E7); the bump follows the advisory's "Fixed in" and the owner's standard. One `go mod tidy` runs after both the fold (S29 to S33) and the bump, so the `go.mod` diff is E15's: the `go` line, the fold's removals and its three indirect-to-direct moves (S32), and these lines | the `go.mod` diff holds exactly E15's lines and `go.sum` only E6's hashes; `go mod tidy -diff` exit 0; `govulncheck ./...` exit 0 under go1.27.5 and, red-first, six standard-library findings and exit 3 under go1.27.4 |
| S7 | `golang.org/x/crypto` | out of scope: not in `go.mod`, "main module does not need" it (E5); magic-cli-remote's GO-2026-5932 is not reachable here | `go mod why -m golang.org/x/crypto` says so; `go.mod` still has no `x/crypto` after tidy |
| S8 | `go.mod:19` `go-selfupdate-lib v1.26.3` (an imported library) | decided. The owner, 2026-12-11: "Leave v1.26.3 (Recommended)" (option 1 below): the requirement stays v1.26.3 and this change waits on no library tag. Its `go` line is below ours, its `toolchain` line is ignored here (E3), `govulncheck` is clean with it (E9), and no reusable workflow of it is called (S9) | `go.mod:19` and `go.sum:174-175` unchanged in the diff; the `stray-version` sweep matches Go versions only, so these module versions pass it (E16) |
| S9 | the publish workflow pin `ci.yml:410` (mcplib v1.4.1) | decided: no edit. The workflow has no Go step (E8), so no Go version reaches it and the sibling move to go-selfupdate-lib v1.26.4 does not apply | the PLAN's Phase 0 re-reads the pinned file for `setup-go`, `go run`, `GOTOOLCHAIN` (none) |
| S10 | `go.mod:20` `mcplib v1.4.1` as a library | out of scope: its `go 1.26.6` is below the pin and it adds no finding (E9) | `govulncheck ./...` exit 0 |
| S11 | the Go version a release asset was built with | decided: a new check in the `release` job's existing asset loop (`ci.yml:322-329`) runs the script's `--assets` mode on `go-bin/`: for each platform asset (linux-amd64, darwin-arm64, windows-amd64.exe) `go version -m <file>` must print `go<go.mod's go line>`; a missing, unreadable or older asset fails. It reads the file; it never runs it. Publish needs `release` (`ci.yml:405`), so a wrong-Go asset cannot publish | the script's `asset-go-version`, `asset-unreadable`, `asset-missing` and `asset-never-run` plants; red-first on the real scratch builds of E7 (go1.27.4 asset fails, go1.27.5 asset passes) |
| S12 | the owner's update path replacing a live binary | decided: `docs/guides/platform-installation.md`, "Upgrade or remove", gains a pre-install step: run the script's `--assets` mode (or `go version -m <file>` and `govulncheck -mode=binary <file>`) on the downloaded asset, and replace the live binary only if it prints go1.27.5 and govulncheck exits 0. Neither command runs the asset. The install, the `service reinstall` and the restart stay the owner's | the guide edit and `make markdownlint`; the PLAN's Phase 4 (owner-run, after the tag) |
| S13 | the release number | decided: by content, v1.7.0, owner-tagged. The owner's standard, label only: "Number by content (Recommended)". Nine `feat` commits sit above v1.6.0 (E14) | `git log --format=%s v1.6.0..HEAD` count of `feat` at the time of tagging; the tag is the owner's |
| S14 | what v1.7.0 ships and when | decided. The owner, 2026-12-11: "After the smokes (Recommended)" (option 1 below): v1.7.0 is tagged from main after the owner's record-0001 WP10 manual smokes and this change's gates. This confirms S13's number | the PLAN's Phase 4 step 1: before the tag, the smoke results are recorded in `0001-PLAN-make-configure-updates-lossless.md` and cited by full filename and line; the tag is the owner's |
| S15 | a changelog | out of scope: none exists (E12); the pin commit message and generated release notes carry it | none |
| S16 | current-state mentions: `Makefile:22`, `README.md:160-161`, `docs/guides/platform-installation.md:178` | decided: each says go1.27.5 (README: "Go 1.27.5 or later ... (CI builds with Go 1.27.5)"; guide: "currently `go 1.27.5`, built and tested with Go 1.27.5") | the script's `makefile-version`, `readme-version`, `guide-version` and `stray-version` plants |
| S17 | the lint pin and its install hint | decided: `ci.yml:89` `@v2.15.0` stays (the owner's "standardize on golangci-lint v2.15.0", recorded in 0006); `Makefile:74`'s hint becomes `@v2.15.0` so it matches CI | the script's `lint-pin` plant (hint `@latest` fails); `make lint` with a v2.15.0 binary exit 0 under go1.27.5 |
| S18 | history mentions | decided: stay (`jsonindent_test.go:32`; the code comments `internal/client/cloexec_unix.go:13`, "Go 1.26.5 idiom", and `internal/handler/go_binary.go:12`, "go1.26.5 and go1.26.1", found by E16's sweep; every record in `docs/decisions/` and `docs/reports/`). The `stray-version` sweep matches Go versions only (`go1.X.Y`, `go 1.X.Y`, `Go 1.X.Y` for 1.26 and 1.27, case-insensitive, not preceded by a letter or digit; E16), never module versions such as `go.mod:19`'s `v1.26.3`; a Go version other than the pin fails unless its file is allowlisted whole (`go_binary_test.go`, S19) or its exact line text is | the script's allowlist names each file and its exact line text; plants: a stray `go1.27.4` in `docs/architecture.md`, a second `Go 1.26.5` line in `cloexec_unix.go`, the allowed `go_binary.go` line edited to another version, each FAIL; the unchanged `go.mod:19` and `go.sum:174-175` pass (E16) |
| S19 | test data naming old versions | decided: stays (`go_binary_test.go`, E10); they are fixtures with no tie to the pin | the allowlist; `go test ./internal/handler/ -run TestResolveGoBinary` exit 0 |
| S20 | files that are not this change's: the ignored built binary in the tree root and `dist/` | out of scope: the owner's, untouched, never run (E13). Their go1.27.4 build is read with `go version -m` only if useful | `git status --porcelain` shows no file this change did not name |
| S21 | gates that run a built binary | decided: none runs here. Builds go to a scratch output directory with `go build -o`, never `make build` (it writes `dist/`), `make run`, `make install` or `make version`. Binaries are read with `go version -m` and `govulncheck -mode=binary` only. `ci.yml:137`, `:277` and `:332` run on hosted runners and are untouched | the script never executes an asset (S11's `asset-never-run` plant: fixtures that write a marker file if run); the PLAN lists every command |
| S22 | host for each heavy run | decided: the whole-module test (CI's form, `CGO_ENABLED=0 go test -count=1 ./...`) on this macOS machine through `run-heavy` (tests are permitted beside the live service, E13); `make race` on the Linux machine through `run-on-host --need linux --race -- make race` (the word `race` is detected, `--race` is still explicit), never WSL; the Windows leg is CI's, plus `run-on-host --need windows -- go test -count=1 ./...` when a Windows host is available. One heavy run per host at a time | the PLAN's gate table names each command, host and exit status |
| S23 | red-first with the old toolchain | decided: the module-cache go1.27.4 (path in E4) is the red toolchain for `govulncheck` and for the asset check; no download, `GOTOOLCHAIN=local` | the gate table's before-and-after rows |
| S24 | verification scripts | decided: `scripts/go_pin_check.py` and `scripts/go_pin_check_test.py` committed, Python 3 standard library, plants in `scripts/plants/0042-phase-1.json` for the repository's `scripts/plant.py`; no bash. The owner's ruling, label only: "one-off verification scripts become committed Python under `scripts/` with plants as tests". The owner, 2026-12-11 (QA): "Gates check pins only (Recommended)": CI runs only the `--toolchain` and `--assets` modes (S3, S11), which read `go.mod`, the running Go and the assets; the default mode, which also reads prose (`readme-version`, `guide-version`, `stray-version`), is run by path in this PLAN and in later pin records' PLANs, never wired into CI, a make target or `check-records` | the test file seen to fail on every plant; `ci.yml` names no default-mode run; `python3 scripts/plant.py` over the case file reports CAUGHT for each |
| S25 | the staging rule | decided: the tree is clean (owner's commit of 2026-12-11); the build stages its files by path and does not commit | `git diff --cached --name-only` equals the PLAN's file list |
| S26 | rollback | decided: before a commit, the owner reverts the named files (the agent does not); after, a revert commit. Nothing is released, installed, restarted or tagged by this change; installed v1.6.0 is untouched | `git status`; the PLAN's rollback section |
| S27 | the final check, and what if CI picks another Go | decided: CI on the owner's push. Each job builds with go1.27.5 because `go.mod` says so (S2); S3's step is the proof. If a job reports another Go, stop: record it and re-ground against the pinned setup-go (E2), do not edit the pin to match | the `go` job's toolchain step and the `release` job's asset step, read in the run log |
| S28 | `go.mod:18` `go-llmprovider-sdk v1.35.0` and `:87` `authcontract v0.1.0` (imported libraries) | decided: no change in this record. Both say `go 1.27.4` with no `toolchain` line, below this root's `go 1.27.5` (E18). go-llmprovider-sdk's `0101-MADR-go-1-27-5-for-the-december-2026-standard-library-advisories.md` raises its `go` line to 1.27.5 with no tag now, so nothing changes here until its next release; that release's `go 1.27.5` is met by this root, and taking it is a later change with its own record | `go.mod:18` and `:87` unchanged in the diff; `govulncheck ./...` exit 0 under go1.27.5 (S6) |
| S29 | the fork's files and directory (E15) | decided: `internal/forks/hnsw/go.mod` and `go.sum` are deleted; the Go files stay where they are, as packages `hnsw` and `hnsw/heap` of the root module; the directory `internal/forks/hnsw` is kept (it keeps S40's exclusion true and moves no file) | the script's `one-go-mod` case (plant: the fork's `go.mod` restored, FAIL; E16); `git ls-files internal/forks` lists the nine kept files plus S41's `doc.go` and S36's new test |
| S30 | the root's `require` and `replace` of the fork (`go.mod:11`, `:131`) | decided: both removed; the root `go.sum` has no `coder/hnsw` line to remove (E15) | the script's `no-replace` case (plant: the `replace` re-added, FAIL; E16); `no-old-import` also refuses `github.com/coder/hnsw` in `go.mod` |
| S31 | imports of the old path (`internal/vector/store.go:18`, `internal/vector/init_helpers.go:12`, the fork's `graph.go:11`) | decided: `github.com/coder/hnsw` becomes `github.com/maccavelli/mcp-server-magictools/internal/forks/hnsw` and `github.com/coder/hnsw/heap` becomes `.../internal/forks/hnsw/heap` | the script's `no-old-import` case (plant: one old import restored in `store.go`, FAIL; E16); `go build ./...` and `go vet ./...` exit 0 |
| S32 | the dependencies the fold moves (E15) | decided: no module is added or removed. `github.com/natefinch/atomic v1.0.1`, `github.com/viterin/vek v0.4.2` and `golang.org/x/exp v0.0.0-20260410095643-746e56fc9e2f` move from `// indirect` to direct at the same versions; `chewxy/math32` and `viterin/partial` stay indirect; the fork's own older pins (its `x/exp`, `x/sys v0.11.0`, testify) leave with its `go.mod`. This record names these three as direct requirements of the module (CLAUDE.md, "Dependencies") | the `go.mod` diff equals E15's lines exactly (S6); `go mod tidy -diff` exit 0; `go.mod` has no `stretchr/testify` line |
| S33 | `heap/heap_test.go` imports testify (QC) | decided. The owner, 2026-12-11: "Std-lib tests, fix all 14 (Recommended)": the six `require.` assertions are rewritten with the standard `testing` package; no testify requirement. The rewrite comes before the one `go mod tidy`, so tidy never adds testify | `go test -count=1 ./internal/forks/hnsw/heap/` exit 0; plants through `scripts/plant.py`, each CAUGHT by `TestHeap_MaxAndPopLast`: `Max` returning `data[len-1]` (the pre-IDX-1 bug), `PopLast` removing index `len-1`; no Go file imports `github.com/stretchr/testify` |
| S34 | the fork's tests as tests of the main module | decided: `graph_e_test.go`, `graph_idx_test.go` and the rewritten heap test keep the fork's fixes under test (HNW-2, -3, -4, -12, IDX-4, IDX-1; E15) and now run in `CGO_ENABLED=0 go test ./...`, `make race` and CI's `go`, `race` and `go-native` jobs, where before they ran in no CI job; `govulncheck ./...` now covers the package. The PLAN's separate fork gate goes | `go test -count=1 ./internal/forks/hnsw/... ./internal/vector/...` exit 0; the whole-module run (S22) lists `internal/forks/hnsw` and `internal/forks/hnsw/heap` `ok` |
| S35 | the script's fork cases | decided: `go_pin_check.py` gains `one-go-mod` (no `go.mod` but the root's), `no-replace` (no `replace` directive in `go.mod`) and `no-old-import` (no `"github.com/coder/hnsw..."` import in a Go file and no `github.com/coder/hnsw` in `go.mod`); the former `fork-not-above-root` case and the allowlist entry "the fork's own line" are dropped; `no-toolchain` then covers one `go.mod` | each case FAIL on HEAD before the fold (seen in E16's prototype) and on its plant, and `ok` after the fold |
| S36 | golangci-lint over the folded code (QD) | decided. The owner, 2026-12-11: "Std-lib tests, fix all 14 (Recommended)": all 14 findings of E15 are fixed in the build. errcheck `encode.go:342`: the `Close` error is returned when nothing failed before it; errcheck `heap/heap.go:30`, `:70`, `:96`: comma-ok type assertions that panic with a message on a mismatch (today's outcome, made explicit); revive `distance.go:21`: `var sum float32`; revive `graph.go:291`, `:296`: the local `max` renamed; revive `graph.go:312`, `:324`, `:337`: receiver `g` renamed `h`; unparam `encode.go:125`, `:137`: the unused `int` result dropped from `multiBinaryWrite` and `multiBinaryRead` and their callers (`encode.go:159`, `:190`, `:221`, `:269`, `graph_e_test.go:67`); gosec `encode.go:338` (G304, the caller's own graph path) and `graph.go:253` (G404, the HNSW level sampler, not a security use): the repository's reasoned `//nolint:gosec // G304: ...` / `// G404: ...` form, as in `internal/vector/init_helpers.go:90`, the review's "reasoned `#nosec` ... if the fix is not a real change". A new `internal/forks/hnsw/encode_saved_test.go` tests `LoadSavedGraph` and `Save`, the only code the errcheck fix changes that no test reaches | `make lint` on the folded, unfixed tree reports exactly E15's 14 findings (red); after the fixes, none under `internal/forks/hnsw`, also with `GOOS=windows` and `GOOS=darwin` as `ci.yml:90-93`; the fork's and `internal/vector`'s tests pass; plant: `LoadSavedGraph` skipping its `Import`, CAUGHT by the new test. E17's pre-existing finding is not this row's (PLAN Phase 0) |
| S37 | comments the fold makes false (`store.go:594`, `encode.go:322-324`) | decided: `store.go:594` names the in-tree package and its HNW-4 fix (the guard stays as defence); `encode.go:322-324` drops "require a go.mod change" | each line read back; by path (not in a gate, QA): `coder/hnsw` outside `docs/decisions/` and `docs/reports/` appears only in the upstream `README.md`, `doc.go` (S41), `docs/architecture.md` (S38) and the rewritten `store.go` comment |
| S38 | `docs/architecture.md:140-141` ("a vendored copy of `github.com/coder/hnsw`") | decided: rewritten: an internal package of this module derived from `github.com/coder/hnsw` v0.6.1 (CC0 1.0) with local fixes and their regression tests, linted and tested with the module; its upstream README is excluded from markdownlint | read back; `make markdownlint` and `make check-records` exit 0 |
| S39 | 0006's D5 and E8 (the fork's `go` line "matches the repository's floor") | decided: a dated note appended to `0006-MADR-move-go-pins-to-1-26-11-and-1-27-4-and-bump-klauspost-compress.md`: this record folded the fork, so `internal/forks/hnsw/go.mod` and its `go` line no longer exist and D5 and E8 describe a removed file; the earlier text stays | `git diff` of that file shows appended lines only; `make check-records` and `make markdownlint` exit 0 |
| S40 | the markdownlint exclusion `.markdownlint-cli2.jsonc:124` (`!**/internal/forks/**`) | decided: unchanged; the directory is kept (S29), so it still keeps the upstream `README.md` out of lint | `make markdownlint` exit 0 |
| S41 | the upstream licence and attribution | decided: `LICENSE` (CC0 1.0 Universal) and the upstream `README.md` stay beside the code unchanged. A new `internal/forks/hnsw/doc.go` carries the package comment: derived from `github.com/coder/hnsw` v0.6.1 under CC0 1.0 (see `LICENSE`), folded into this module with local fixes; `README.md` (its `go get` line and badges) describes upstream, not this package | `go doc ./internal/forks/hnsw` prints the attribution; the diff shows no change to `LICENSE` or `README.md` |
| S42 | CI and the Makefile | decided: no edit for the fold; no workflow or Makefile target names `internal/forks` or `coder/hnsw` (E15). The existing commands now cover the package (S34, S36) | Phase 0 re-reads `.github` and `Makefile` for both strings (none); CI on the owner's push (S27) |

**S5, the fork's `go` line.** The first draft of this record put three values for the fork's `go` line to the owner.
The owner ruled "Fold it in now" instead, which removes the fork's `go.mod` and with it the line (S5, S29 to S41). The
first draft's options are withdrawn; its option 1 also misquoted the floor ruling, whose words are "raise the floor to
1.26.12 anywhere relevant".

**S8, the `go-selfupdate-lib` requirement** (as put to the owner, recommended first; option 1 ruled):

1. **Leave v1.26.3.** The library's own `go` line (floor) is below ours and its toolchain line is ignored by this module
   (E3), `govulncheck` is clean with it (E9), and no reusable workflow of it is called (S9). Cost: the requirement trails the
   library's newest tag, which will carry only a floor and CI change.
2. **Move to v1.26.4 after the owner tags it,** in this same change, with `go mod tidy`. Cost: the change waits for the tag;
   a dependency line moves for no code difference; CLAUDE.md's dependency rule needs this record to name it (it does).
3. **Move to v1.26.4 in a later patch.** Cost: a second change and a second release for the same pointer.

**S14, what v1.7.0 ships and when** (as put to the owner, recommended first; option 1 ruled):

1. **Release from HEAD after the owner's pending manual smokes (record 0001's WP10, owner-run) and this change's gates.**
   Cost: the fix waits for those smokes. HEAD holds nine `feat` commits since v1.6.0, among them the configuration work of record 0001
   whose manual smokes the owner has not yet recorded (0001's PLAN, WP10, records them as owner-run and pending-owner).
2. **Branch at v1.6.0 and release v1.6.1 carrying only the pins.** Cost: a release branch, the gates run twice, two sets of
   notes, and a record for the branch workflow; S13's number changes to v1.6.1.
3. **Release HEAD now, unreviewed by the owner's smokes.** Cost: unsmoked configuration and wizard changes in a security
   release on a live service.

## Consequences

- Good, because the installed service can be replaced by a build that `govulncheck` reports clean (E4, E7).
- Good, because a release asset built with an older Go cannot be published (S11) or installed unnoticed (S12).
- Good, because the pin, the docs, the lint hint and the CI sources are checked by one committed script (S24), and the
  tree has one `go.mod` and one `go` line (S5, S35).
- Good, because the hnsw code and its fix regressions now run in CI's tests, race job, lint and vulnerability scan
  (S34, S36), where before no CI job reached them.
- Bad, because the `x/net` bump moves five `go.mod` lines for no measured reachability change (E7).
- Bad, because the folded package now differs further from upstream (14 lint fixes, a rewritten heap test), so a later
  upstream change is ported by hand.
- Bad, because the owner's own update (install, `service reinstall`, restart) is outside this change; until it runs, the
  live service stays on v1.6.0.
- Neutral, because no tag, release, install or restart happens here (S26).

### Confirmation

- **Before (red):** `govulncheck ./...` under go1.27.4 exits 3 with the six advisories (E4); `go_pin_check.py` run on the
  unchanged tree with `go.mod`'s expected version 1.27.5 fails its `go-line`, `makefile-version`, `readme-version` and
  `guide-version` cases, and `one-go-mod`, `no-replace` and `no-old-import` (E16); a go1.27.4 scratch build fails
  `--assets`; `make lint` on the folded, unfixed tree reports E15's 14 findings.
- **After:** `go mod tidy -diff` exit 0 in the root, the only module; `govulncheck ./...` exit 0 under
  go1.27.5; a scratch build for each of the three release platforms prints go1.27.5 and passes `--assets` and
  `govulncheck -mode=binary`; the pin script's tests pass and every plant is caught, the heap and `LoadSavedGraph` plants
  included; `make lint` with v2.15.0 is clean;
  `CGO_ENABLED=0 go test -count=1 ./...` and `make race` pass on their hosts (S22); `make check-records` and
  `make markdownlint` exit 0; `actionlint` on `ci.yml` exit 0.

## Pros and Cons of the Options

### A. The full change (chosen)

- Good, because it fixes the toolchain, closes the release-path gap and leaves a tested check behind.
- Bad, because it edits `ci.yml` (two steps), adds a script and its tests, and folds a nine-file package into the module
  in a pin change.

### B. `go.mod` and docs only

- Good, because the diff is small.
- Bad, because nothing stops a stale-Go asset reaching a live binary (E8).

### C. Do nothing

- Good, because nothing changes.
- Bad, because the service stays on six reachable advisories.

## More Information

### Not verified

- That CI's setup-go installs go1.27.5 on a runner: documentation only (E2); no push, no run.
- Windows behaviour of the script: it is Python over `go version -m` and runs in CI's Linux `go` and `release` jobs only
  (S2, S3, S11); a Windows run of its tests is not claimed.
- What the installed v1.6.0 on the Linux machine contains beyond the coordinator's measurement.
- Whether `gh release create --generate-notes` output is adequate release notes (E12): not examined.
- The fold trial (E15) ran no test and removed the heap test instead of rewriting it; the rewritten test, the lint
  fixes and their tests are the build's, and the race run of the folded package is `make race`'s (S22).

### Links

- [actions/setup-go v7.0.0 README at the pinned commit](https://github.com/actions/setup-go/blob/b7ad1dad31e06c5925ef5d2fc7ad053ef454303e/README.md).
- [GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051) and [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052).
- Earlier Go-pin record: [0006-MADR-move-go-pins-to-1-26-11-and-1-27-4-and-bump-klauspost-compress.md](0006-MADR-move-go-pins-to-1-26-11-and-1-27-4-and-bump-klauspost-compress.md).
- Release-path record: [0027-MADR-make-the-installers-honour-the-canonical-release-contract.md](0027-MADR-make-the-installers-honour-the-canonical-release-contract.md).
- Live-service rule: [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md).

### Amendment A1 (2026-12-11): record 0045 replaces S12's owner check and S14's manual smokes

The owner, 2026-12-11: "why am I having to run go version, govulncheck manually after the damn release is built? are we
not validating releases in CI for magictools project?", then "New record: automate both (Recommended)". Under
[0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md)
(rows V1, X3 and S1), two rows of this record change; their text in the state table stays as written and is read through
this amendment.

- **S12.** The owner's pre-install step (`go version -m` and `govulncheck -mode=binary` on each downloaded asset) is
  withdrawn. The `release` job runs both before anything can publish: `go_pin_check.py --assets` (S11) and record
  0045's `asset_vulncheck.py`. The post-install scan of the installed binary (this record's PLAN, Phase 4 step 3) is
  withdrawn with it. The guide paragraph S12 added is rewritten in record 0045's build.
- **S14.** "After the smokes (Recommended)" now means after record 0045's CI `smoke` job, not the owner's record-0001
  WP10 manual smokes: v1.7.0 is tagged only after record 0045's build is pushed and green in CI (0045 S1). S13's number,
  v1.7.0, is unchanged.

Because v1.7.0 waits for record 0045's build, no release reaches the withdrawn steps.

### Amendment A2 (2026-12-15): record 0048 adds the nested fleet module's `go.mod`

Under [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
(rows R3, M4 and G14), the fleet helper module moves into `fleet/` as a nested module with its own `go.mod`. Four rows
of this record change; their text in the state table stays as written and is read through this amendment.

- **S5, S29, S35.** "No `go.mod` but the root's" becomes "no `go.mod` but the root's and `fleet/go.mod`". The script's
  `one-go-mod` case allows exactly `fleet/go.mod` besides the root's and still fails on any other, the fork's restored
  `go.mod` included.
- **S1.** The `go-line` and `no-toolchain` cases also read `fleet/go.mod` when it exists: its `go` line must be the
  pin, `go 1.27.5`, and it has no `toolchain` line. The `--toolchain` mode CI runs stays root-only; in CI,
  `fleet/go.mod`'s `go` line is held equal to the root's by 0048's boundary case `fleet-go-line`.

S2's four setup-go steps are unchanged: the fleet steps run inside the existing jobs. S18 is unchanged: no file under
`fleet/` gets a `stray-version` allowance.

### Amendment A3 (2026-12-15; accepted): the root `no-toolchain` case reads an indented `toolchain` line

**Status of this amendment: `accepted`.** The decision of 2026-12-11 and Amendments A1 and A2 stay `accepted`; rows S43
to S51 below were accepted by the owner on 2026-12-15 ("Accept all; I commit (Recommended)"), and the PLAN's Phase 5 is
approved and waits for the owner's `do phase 5`.

The owner, 2026-12-15, on the follow-ups of the 0048 build: "scope and spec these". One of them is this record's: the
root half of the indented-`toolchain` check. Records only: nothing was built, staged or committed for this amendment.

The owner's ruling on S51, 2026-12-15: "Accept as fail-closed (Recommended)". The missing-case review of the same day
found one blocker, B1 (E25), and its correction is written into S43 to S46, S47 and Phase 5; no row is open.

**Evidence, read at HEAD `c3bb6b2` on 2026-12-15.**

- **E19, the root line [read].** `scripts/go_pin_check.py:167`, in `check_no_toolchain`, is
  `bad = [line for line in tree.lines("go.mod") if re.match(r"^toolchain\b", line)]`, so only a `toolchain` line that
  starts in column 0 is found. Its fleet half at `:171-172` already reads `^\s*toolchain\b`
  (`0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md` row G14, its PLAN's Phase 1 pass 2, fix 3),
  and `:169-170` says the root form "is a 0048 PLAN follow-up". `check_no_replace` at `:183` already reads
  `^\s*replace\b`.
- **E20, what Go accepts [observed].** Four scratch modules under the session's scratch directory, each `go 1.27.5`,
  read with `GOTOOLCHAIN=local go mod edit -json` under go1.27.5 darwin/arm64: `toolchain go1.27.6` indented by two spaces and a
  tab-indented `toolchain go1.27.6` both print `"Toolchain": "go1.27.6"`, exit 0; `// toolchain go1.27.6` prints no
  `Toolchain` key, exit 0; a block `toolchain (` / `go1.27.6` / `)` exits 1 with `unknown block type: toolchain`. So Go
  reads an indented line as a `toolchain` directive, and the root check passes a `go.mod` that Go reads as pinning
  another toolchain.
- **E21, the plant [read].** `scripts/plants/0042-phase-1.json:5`, "toolchain line check disabled", anchors on the
  exact text of `:167` and replaces it with `bad = []` at the same indent; its command is `go_pin_check_test.py --case no-toolchain`.
  Changing `:167` without re-pointing that anchor leaves the plant unable to apply. The fleet-half plants are
  `scripts/plants/0048-fleet-move.json:68-71`; they anchor on `:172`, which this amendment does not change.
- **E22, the tests [read].** `go_pin_check_test.py:279`, case `no-toolchain`, writes a column-0 `toolchain go1.27.5`
  into the root `go.mod` and expects `{"no-toolchain"}`; `:285`, `fleet-toolchain-indented`, is the fleet form. No
  root case writes an indented, tab-indented, commented or block `toolchain` line.
- **E23, the `go` line [read].** `GO_LINE` (`:47`) is `^go[ \t]+(\S+)[ \t]*$`, so an indented `go` line is not read;
  `go-line` then reports "go.mod has 0 go lines" and fails. That fails closed (a FAIL, never a silent pass).
- **E24, an `ignore` block [observed].** The owner's review of 2026-12-15, under go1.27.5 with
  `GOTOOLCHAIN=local go mod edit -json`: a `go.mod` holding `ignore (`, a tab, `toolchain`, `)` exits 0 and prints
  `"Ignore":[{"Path":"toolchain"}]`. Go accepts a line `toolchain` there as an ignored path, not a directive, so
  `^\s*toolchain\b` (S43) flags it. Neither `go.mod` of this repository (root, `fleet/`) has an `ignore` directive.
- **E25, why the fixtures write the pin's own version [read; review B1].** `ALLOWED_FILES` (`go_pin_check.py:53`)
  does not hold `go.mod`, and `verdict_tree` (`go_pin_check_test.py:167`) compares the failed set exactly. A fixture
  `go.mod` holding `toolchain go1.27.6` also trips `stray-version` (any `go1.26`/`go1.27` text other than the pin
  matches `GO_VERSION`), so the verdict is `{no-toolchain, stray-version}`, not `{no-toolchain}`. The existing cases
  at `go_pin_check_test.py:279` and `:251` write `go{PIN}` (`go1.27.5`) for that reason. Every new fixture does the
  same; E20's probes keep `go1.27.6`, which is what Go was asked to read, not a fixture.

| ID | Condition | Outcome | Check or test |
| :--- | :--- | :--- | :--- |
| S43 | an indented `toolchain` line in the root `go.mod` (spaces or a tab; E20) | decided: `check_no_toolchain`'s root line reads `^\s*toolchain\b`, the fleet half's pattern, so an indented line FAILs `no-toolchain`; its message names the line stripped (`go.mod has a toolchain line: toolchain go1.27.5`), as the fleet half's does. The fleet line at `:171-172` is not changed. The comment at `:169-170` loses "its indented form is a 0048 PLAN follow-up" and cites this row | new test cases `root-toolchain-indented` (two spaces) and `root-toolchain-tab` (a tab), each writing `toolchain go{PIN}` (E25, so `stray-version` does not also fail) and expecting `{"no-toolchain"}`; red first: both FAIL on the unchanged script (`failed [], want ['no-toolchain']`); plant: the root pattern back to `^toolchain\b`, both cases FAIL |
| S44 | the column-0 form, and a `toolchain` line with a trailing comment | decided: still FAIL `no-toolchain` | the existing case `no-toolchain` unchanged; new case `root-toolchain-comment` (`toolchain go{PIN} // local`, E25) expecting `{"no-toolchain"}`; plant: the root pattern `^\s*toolchain\s+go\S+\s*$` (a line with a trailing comment missed), `root-toolchain-comment` FAIL |
| S45 | a comment line that names a toolchain (`// toolchain go{PIN}`; E20 probed it with `go1.27.6`), which Go ignores (E20) | decided: not a `toolchain` line; `no-toolchain` stays `ok` | new case `root-toolchain-commented-out` expecting no failed case; plant: the root test loosened to `re.search(r"toolchain\b", line)`, the case FAIL |
| S46 | a `toolchain (` block, which Go refuses (E20) | decided: FAIL `no-toolchain`; the check fails closed on a form Go cannot read | new case `root-toolchain-block` expecting `{"no-toolchain"}`; plant: the root pattern `^\s*toolchain\s+go`, the case FAIL |
| S47 | the plant that anchors on `:167` (E21) | decided: `scripts/plants/0042-phase-1.json`'s "toolchain line check disabled" re-points its anchor to the new root line, text for text, with the same replacement (`bad = []`) and the same command; S43 to S46's and S51's plants are added to that file as five cases in its existing form. The anchor occurs once in `go_pin_check.py` (the fleet line names `FLEET_GO_MOD`, not `"go.mod"`) | `plant.py scripts/plants/0042-phase-1.json` reports every case CAUGHT (29 before, 34 after); the re-pointed case is seen CAUGHT, not `anchor not found`; a read shows each anchor occurs exactly once |
| S48 | the fleet half and its plants (0048 G14) | decided: unchanged. `:171-172` keeps its text, so `0048-fleet-move.json:68-71` still apply | `go_pin_check_test.py` cases `fleet-toolchain` and `fleet-toolchain-indented` still `ok`; a read shows the two `:172` anchors occur exactly once after the edit |
| S49 | an indented `go` line (E23) | out of scope: it already fails closed (`go-line`: "0 go lines"); reading it would change S1's case for a form no tool writes. Recorded, not changed | none |
| S50 | CI | decided: no change. S24's ruling stands: the default mode, where `no-toolchain` lives, runs by path in a pin record's PLAN, never in CI. In CI a root `toolchain` line is expected to surface through S3's `--toolchain` step, since setup-go and Go's default `GOTOOLCHAIN=auto` would select the newer toolchain; that is not verified (no run) and this amendment claims nothing from it | `ci.yml` unchanged in the Phase 5 diff |
| S51 | a line `toolchain` inside an `ignore ( … )` block (E24), which Go accepts as an ignored path | decided. The owner, 2026-12-15: "Accept as fail-closed (Recommended)". `^\s*toolchain\b` flags the line and `no-toolchain` FAILs, though Go reads no directive there. The same holds for the fleet half (`go_pin_check.py:172`) and for `fleet_boundary_check.py`'s `TOOLCHAIN_LINE`, neither changed. Neither `go.mod` has an `ignore` directive; a later `ignore toolchain…` forces a change of the check at that time, by an amendment here | new case `root-toolchain-ignore-block` (`ignore (`, a tab, `toolchain`, `)`, written after the `go` line, no version text) expecting `{"no-toolchain"}`; red first: the line is indented, so on the unchanged script it prints `FAIL … failed [], want ['no-toolchain']`; plant: the root pattern `^\s*toolchain\s+\S` (a bare `toolchain` line missed), the case FAIL while `root-toolchain-block` still passes |

Consequences of the amendment: Good, because a `go.mod` that Go reads as pinning a toolchain no longer passes
`go_pin_check.py`, at the root as in `fleet/`. Bad, because a fifth `no-toolchain` form (the block) now fails on a
file Go itself refuses, which only matters to someone editing `go.mod` by hand. Bad, because a line `toolchain` in an `ignore` block also
FAILs (S51): recorded as fail-closed, and a future `ignore toolchain…` directive changes the check. Neutral: no CI, `Makefile` or `go.mod`
change.
