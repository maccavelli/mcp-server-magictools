---
status: superseded by 0019-PLAN-adopt-go-llmprovider-sdk-for-the-provider-surface.md
date: 2026-11-29
associated-madr: "0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md"
---
# Implement the replacement of mcplib with the focused fleet libraries

> Superseded 2026-11-29 by
> [0019-PLAN-adopt-go-llmprovider-sdk-for-the-provider-surface.md](0019-PLAN-adopt-go-llmprovider-sdk-for-the-provider-surface.md).
> No phase of this plan was executed. Execute 0019's plan instead.

Associated MADR: [0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md](0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md)

## Grounding Reference

* MADR: [0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md](0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md)
  — its Context section lists the file:line evidence, read at HEAD
  `40ecd45` on 2026-11-29. Phase P0 re-reads every cited line before any
  write.
* Sibling checkouts: `../go-llmprovider-sdk`, `../go-mcp-lib`,
  `../go-selfupdate-lib`, `../mcplib`.

## Prerequisites

* The owner has accepted the MADR and approved this plan explicitly.
* Phase P0 has pinned a resolvable released `go-llmprovider-sdk` tag.
* Baselines are green or their failures are recorded and understood.
* No built binary of this module is run on this machine (repository
  rule); verification is tests and cross-compile only.

## Goal

Remove MagicTools' dependence on mcplib's provider, wizard, and logging
packages by consuming `go-llmprovider-sdk` at a released tag, confirm
`go-selfupdate-lib` as the already-sole service-lifecycle source, and
stage — but do not execute — the MCP-runtime move to `go-mcp-lib` behind
the MADR's open gates.

## Scope

In scope (Phases P0–P4, executable on approval):

* `go.mod`/`go.sum`: add `github.com/maccavelli/go-llmprovider-sdk` at a
  pinned released tag; keep `mcplib v1.4.1` while root imports remain.
* `internal/redact`: MagicTools-owned copy of mcplib `logging`'s
  `MaskSecret`/`RedactString` (and their sanitize support), with
  attribution and ported tests.
* `internal/llm`, `internal/provider`, `internal/intelligence`,
  `cmd/mcp-server-magictools` wizard adapter: migrate to the SDK's
  registry/construction/discovery/retry/capabilities API.
* Source-scan gate test forbidding `mcplib/llmprovider`, `mcplib/wizard`,
  `mcplib/logging` imports.
* Docs: architecture and configuration guides updated where they name
  mcplib provider packages.

Out of scope (gate M0, not executable under this plan as written):

* Replacing root `mcplib` (`RecallClient`, `LogBuffer`,
  `RegisterDiagnosticTool`, `NewStdioPipeline`,
  `IsOptionalTelemetryField`, `StringValue`, IO helpers).
* Rewriting the host onto `go-mcp-lib/mcp` or bumping the official SDK
  from v1.6.1 to v1.8.0.
* Removing the `mcplib` requirement from `go.mod`.
* Any change to sibling repositories. If the SDK lacks an API MagicTools
  needs, stop and amend; do not patch the SDK from here.

## Implementation Steps

Each phase ends with its verification gate green and one commit. Do not
combine phases in a commit. Never run a built binary of this module on
this machine (repository rule); verification is tests and cross-compile
only.

### Phase P0 — Re-ground and pin

Writes: none.

1. Re-read every file:line cited in the MADR at HEAD; record drift in the
   execution log below before proceeding.
2. Confirm `git status --short` shows no unrelated staged work; record
   the pre-existing `CLAUDE.md` modification and leave it untouched.
3. Choose the exact `go-llmprovider-sdk` release tag (local inventory
   ends at `v1.9.0`; HEAD describes as `v1.35.0`-line — resolve the tag
   list with `git -C ../go-llmprovider-sdk tag --sort=v:refname | tail`
   and verify `go list -m github.com/maccavelli/go-llmprovider-sdk@<tag>`
   resolves). Record the chosen tag and its commit here. If no released
   tag contains the wizard and registry APIs this plan uses, stop and
   amend.
4. Baseline, no writes:

   ```bash
   go test -count=1 ./internal/llm ./internal/provider ./internal/intelligence ./internal/logging ./cmd/mcp-server-magictools
   go vet ./...
   make lint
   ```

   Record any baseline failure and stop rather than normalizing it.

Exit gate: tag pinned and resolvable, baselines green or understood,
approval recorded.

### Phase P1 — Own the redaction helpers

Files:

* add `internal/redact/mask.go`, `internal/redact/redact.go`,
  `internal/redact/sanitize.go` (ported from mcplib `logging/` with an
  attribution comment naming the source repository and package);
* add `internal/redact/mask_test.go`, `internal/redact/redact_test.go`
  (ported tests plus sentinel-secret cases);
* modify `internal/logging/logging.go` (`mcplogging.RedactString` →
  `internal/redact`);
* modify `cmd/mcp-server-magictools/config.go`,
  `cmd/mcp-server-magictools/config_extra_test.go`
  (`logging.MaskSecret` → `internal/redact`).

Verification:

```bash
go test -count=1 ./internal/redact ./internal/logging ./cmd/mcp-server-magictools
go vet ./internal/redact ./internal/logging ./cmd/mcp-server-magictools
make lint
git diff --check
```

Exit gate: no file imports `mcplib/logging`; ported tests pass with
identical masking behavior on the ported corpus.

### Phase P2 — Migrate provider consumers to the SDK

Files:

* modify `go.mod`, `go.sum` (`go get
  github.com/maccavelli/go-llmprovider-sdk@<P0 tag>`; no `replace`);
* modify `internal/llm/pool.go`, `internal/llm/provider.go` (+ tests):
  * `llmprovider.NewProvider(name, key, model, opts...)` →
    `providers.New(ProviderID, opts...)` with credential/base-URL options
    per the SDK's `options.go` and token API;
  * `ProviderOption` → `Option`; `WithHTTPClient`/`WithBaseURL` re-checked
    against the SDK signatures;
  * `ThinkingProvider` assertion → `Capabilities().Reasoning` support
    check; `GenerateWithRetry` → `WithRetry(p, RetryPolicy)`;
  * sentinel errors (`ErrRateLimited`, `ErrAuthFailure`,
    `ErrProviderUnavailable`) re-verified against the SDK's error tree
    (`errors.Is` semantics).
* modify `internal/provider/catalog.go` (+ contract tests):
  `Descriptors()`/`DescriptorFor` → SDK `Registry` equivalents;
  `ProviderDescriptor` → `Descriptor` field mapping;
* modify `internal/intelligence/hydrator.go`: descriptor capability
  checks against the new registry;
* modify `internal/llm/llm_test.go`, `internal/llm/provider_test.go`,
  `internal/provider/catalog_test.go`,
  `internal/provider/contract_test.go`.

If a constructor option or capability the pool needs does not exist in
the SDK (for example a Thinking-specific interface), stop, record the
gap, and amend the MADR/plan before substituting a different contract.

Verification:

```bash
go test -count=1 ./internal/llm ./internal/provider ./internal/intelligence
go test -race -count=1 ./internal/llm ./internal/provider
go vet ./internal/llm ./internal/provider ./internal/intelligence
make lint
git diff --check
```

Exit gate: every advertised provider/tier constructs through the real
consumers against the SDK; no production import of `mcplib/llmprovider`.

### Phase P3 — Migrate the wizard adapter

Files:

* modify `cmd/mcp-server-magictools/config.go`,
  `cmd/mcp-server-magictools/pterm_prompter.go` (+ tests): import
  `go-llmprovider-sdk/wizard`; re-baseline `Result`/`Options` field usage
  and the `Prompter` implementation against the SDK declarations;
* re-run and where necessary rewrite scripted wizard tests for the SDK
  wizard's evolved flow (OAuth sign-in prompts, base-URL step);
* one PTY smoke test of rendered selection and exit.

Verification:

```bash
go test -count=1 ./cmd/mcp-server-magictools
go test -race -count=1 ./cmd/mcp-server-magictools
go vet ./cmd/mcp-server-magictools
make lint
git diff --check
```

Exit gate: no production import of `mcplib/wizard`; no skipped wizard
test; cancel/error paths still exit non-zero without success text.

### Phase P4 — Gate test, docs, and provider-phase close-out

Files:

* add `internal/provider/imports_test.go` (or extend an existing scan
  test): fails if any non-test Go file under `cmd/` or `internal/`
  imports `mcplib/llmprovider`, `mcplib/wizard`, or `mcplib/logging`;
* modify `docs/architecture.md` and guides that name the mcplib provider
  packages;
* update this plan's execution record and the MADR state table rows the
  phase proved.

Verification (full suite; run per the available-dev-hosts skill):

```bash
go test -count=1 ./...
go vet ./...
make lint
make check-records
git diff --check
```

Exit gate: scan test green; `go.mod` shows both `mcplib v1.4.1` (root
helpers only) and the pinned SDK tag; docs consistent; execution record
complete.

### Gate M0 — MCP-runtime phase (NOT executable; requires amendment)

Before any root-mcplib replacement work:

1. go-mcp-lib has a published release tag (none exists at this writing).
2. The MADR's open state-table row is ruled: fleet canonical surface
   (mcplib 0018 proposed vs go-mcp-lib 0002) settled, or the owner
   explicitly chooses go-mcp-lib for MagicTools regardless.
3. A home is decided for each missing helper: `RecallClient`,
   `LogBuffer`, `RegisterDiagnosticTool`, `NewStdioPipeline`,
   `IsOptionalTelemetryField`, `StringValue`, deprecated IO helpers
   (port into MagicTools vs. upstream into go-mcp-lib).
4. The official-SDK v1.6.1 → v1.8.0 bump and host rewrite are scoped as
   their own phases with their own state tables.
5. The pair is amended and re-approved. Only then does `mcplib` leave
   `go.mod`.

## Verification

The provider phase (P0–P4) is confirmed when:

* the import-scan test passes and `grep -rn "mcplib/llmprovider\|mcplib/wizard\|mcplib/logging" cmd internal --include='*.go'`
  returns nothing;
* `go.mod` requires the SDK at the exact P0 tag with no `replace`;
* every MADR state-table row marked decided has a named passing test;
* full suite, race, vet, lint, and record checks are green on the
  required hosts.

## Rollback

* Rollout: normal releases; no config-format change. Provider IDs and
  YAML keys are unchanged. Wizard UX may change (SDK flow); release notes
  say so.
* Rollback: revert the phase commits in reverse order. `go.mod` returns
  to mcplib-only providers; no user data is touched. `internal/redact`
  may stay even after rollback (it is inert if unused).
* The MCP phase, when eventually approved, gets its own rollout/rollback
  section in the amendment; nothing here authorizes it.

## Completion Criteria

The provider phase (P0–P4) is complete when:

* the import-scan test passes and no file under `cmd/` or `internal/`
  imports `mcplib/llmprovider`, `mcplib/wizard`, or `mcplib/logging`;
* `go.mod` requires the SDK at the exact P0 tag with no `replace`;
* every MADR state-table row marked decided has a named passing test;
* full suite, race, vet, lint, and record checks are green on the
  required hosts;
* the execution record below names every phase pass and deviation.

The overall decision is complete only when a later approved amendment
also removes the root `mcplib` requirement (gate M0).

## Execution record

(Empty. Each phase pass is numbered and dated here when executed, with
verification output and any deviation.)
