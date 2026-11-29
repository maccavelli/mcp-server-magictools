---
status: implemented
date: 2026-11-29
associated-madr: "0023-MADR-adopt-encoding-json-v2-and-jsontext-withindent.md"
---
# Implement the encoding/json/v2 adoption and jsontext.WithIndent conversion

Associated MADR: [0023-MADR-adopt-encoding-json-v2-and-jsontext-withindent.md](0023-MADR-adopt-encoding-json-v2-and-jsontext-withindent.md)

## Grounding Reference

* MADR fact tables: toolchain probe (jsonv2 stable in go1.27.txt,
  baseline-on), one-file goccy usage, 12 MarshalIndent call sites in
  9 files, probed behavior differences incl. the HTML-escaping gap in
  the hand-picked option set and DefaultOptionsV1 byte-equality.
  Read at HEAD `f82ea37`, 2026-11-29.
* `go doc encoding/json/v2`, `go doc encoding/json/jsontext`,
  `$GOROOT/src/encoding/json/v2_options.go:200-233` (the 23-option
  v1 set) on go1.27.4.

## Prerequisites

* Owner ruled "wire moves to v2" (2026-11-29): strict defaults, no
  tolerance options. MADR accepted.
* Owner directed "optimize for jsonv2, stay v1 backwards compatible"
  (2026-11-29): the indent helper uses `json.DefaultOptionsV1()` +
  `jsontext.WithIndent`, probed byte-identical to v1 incl. HTML
  escaping.
* No built binary of this module is run on this machine.

## Goal

goccy/go-json gone; proxy.go on jsonv2/jsontext with **strict v2
defaults** (owner ruling 2026-11-29); all 12 indented-output sites on
a shared helper using `json.DefaultOptionsV1()` +
`jsontext.WithIndent` (v1 byte shape, v2 engine); everything else on
v1.

## Scope

`cmd/mcp-server-magictools/proxy.go`; the 9 files holding the 12
MarshalIndent call sites; one shared indent helper in `internal/util`;
`go.mod`/`go.sum`; tests. No changes to the 60 v1 files' other call
sites, no jsonschema change, no sibling-repository change.

## Implementation Steps

### Phase J0 — Capture v1 golden output (writes: tests only)

1. Add `internal/util/jsonindent_test.go` capturing v1
   `json.MarshalIndent` output for: sorted map, nested map/slice,
   empty map/slice, nil map, nil slice, struct with
   `omitempty,omitzero` tags, **a string containing `<`, `>`, `&`
   (HTML escaping), and a type with a custom `MarshalJSON` method**.
   These are the byte-comparison fixtures.
2. Baseline: `go test -count=1 ./cmd/mcp-server-magictools ./internal/handler ./internal/vector ./internal/util`.

Exit gate: fixtures captured, baseline green.

### Phase J1 — Shared indent helper + 14-site conversion

Files:

* add `internal/util/jsonindent.go`:
  `MarshalIndent(v any) ([]byte, error)` wrapping
  `jsonv2.Marshal(v, json.DefaultOptionsV1(), jsontext.WithIndent("  "))`
  (imports: v1 `encoding/json` for the option set, `encoding/json/v2`,
  `encoding/json/jsontext`);
* convert the 12 call sites (MADR lists each file:line) to the
  helper, keeping each site's error handling exactly as it is;
* add `TestMarshalIndentV2_ByteIdentical` comparing the helper against
  the J0 fixtures.

Verification:

```bash
go test -count=1 ./internal/util ./internal/handler ./internal/vector ./cmd/mcp-server-magictools
go vet ./internal/util ./internal/handler ./internal/vector ./cmd/mcp-server-magictools
make lint
git diff --check
```

Exit gate: byte-identical test green (incl. HTML and marshaler
fixtures); every converted site's package tests green.

### Phase J2 — proxy.go to jsonv2/jsontext

Files:

* modify `cmd/mcp-server-magictools/proxy.go`:
  * import `encoding/json/v2` and `encoding/json/jsontext`, drop
    goccy;
  * InboundMapping fallback / OutboundFilter:
    `jsonv2.Unmarshal(...)` and `jsonv2.Marshal(payload)` with **no
    tolerance options** — duplicate names and invalid UTF-8 error
    through the existing failure path (telemetry, truncated-raw log,
    cancel/restart). Map output order is irrelevant on the wire; the
    fast path is untouched;
  * stdin reader: `jsontext.NewDecoder(os.Stdin)` reading
    `jsontext.Value`; EOF and error handling unchanged;
* add `TestProxyJSONv2_DuplicateNamesRejected`,
  `TestProxyJSONv2_InvalidUTF8Rejected`,
  `TestProxyJSONv2_DuplicateIDNoSilentRewrite`,
  `TestProxyJSONv2_IDRoundTrip`;
* `go mod tidy` — goccy leaves go.mod/go.sum.

Verification:

```bash
go test -count=1 ./cmd/mcp-server-magictools
go test -race -count=1 ./cmd/mcp-server-magictools
go vet ./cmd/mcp-server-magictools
make lint
git diff --check
```

Exit gate: proxy tests green incl. the new strict-rejection tests;
grep proves zero goccy references; tidy clean.

### Phase J3 — Full verification and close-out

```bash
go test -count=1 ./...
go vet ./...
make lint
make check-records
make markdownlint
git diff --check
```

Cross-platform: full suite on the Windows and Linux dev hosts via
run-on-host (the proxy's CRLF path is Windows-sensitive).

Exit gate: all green on three platforms; execution record complete;
plan status → implemented.

## Rollback

Revert the phase commits in reverse order; goccy returns to go.mod.
No data or config is touched. Indented files written by the new code
are byte-identical to the old, so rollback has no artifact drift.

## Completion Criteria

* Every decided MADR state row has its named test passing.
* Zero goccy references; 12 sites on the helper; proxy on strict v2
  defaults with rejection tests.
* Full suite and checks green on three platforms.

## Execution record

### J0 — Capture v1 golden output (2026-11-29)

* Added `internal/util/jsonindent_test.go`: 8 fixtures (sorted map,
  nested, empty collections, nil map, nil slice, struct omitzero,
  HTML-sensitive string, custom marshaler), each pinned by
  `TestV1IndentGoldens` against the v1 encoder itself.
* Deviation from plan: the custom-marshaler fixture uses
  `strconv.Itoa` rather than a hand-rolled integer formatter — same
  bytes, less code.
* Verification: `go test -count=1 ./internal/util
  ./cmd/mcp-server-magictools ./internal/handler ./internal/vector`
  all ok; `go vet ./internal/util` clean; gofmt clean; record checks
  green.
* Exit gate met: fixtures captured, baseline green.

### J1 — Shared indent helper + 12-site conversion (2026-11-29)

* Added `internal/util/jsonindent.go`: `MarshalIndent(v any)` wrapping
  `jsonv2.Marshal(v, json.DefaultOptionsV1(), jsontext.WithIndent("  "))`.
* Converted all 12 call sites in 9 files; each site's error handling
  unchanged. `cmd/.../io_helpers.go` dropped its now-unused
  `encoding/json` import; `diagnostic_handlers.go`,
  `vector/init_helpers.go`, `vector/store.go` gained the util import.
* `TestMarshalIndentV2_ByteIdentical` green against all 8 J0 goldens
  (incl. HTML escaping and custom marshaler).
* Verification: `go build ./...` clean; `go test -count=1` green for
  util/handler/vector/cmd; `go vet` clean; `make lint` 0 issues;
  `git diff --check` clean. grep proves zero remaining
  `json.MarshalIndent(` call sites outside the helper's doc comment.
* Exit gate met.

### J2 — proxy.go to jsonv2/jsontext (2026-11-29)

* `proxy.go`: goccy import replaced by `encoding/json/v2` +
  `encoding/json/jsontext`; fallback Unmarshal/Marshal and
  OutboundFilter on strict jsonv2 (no tolerance options); stdin
  reader is `jsontext.NewDecoder(os.Stdin)` + `ReadValue`, with the
  returned bytes copied before relay (ReadValue's buffer is only
  valid until the next read). Fast path untouched. The comment
  block's literal `\u2014` escape became a real em dash.
* `go mod tidy`: goccy gone from go.mod and go.sum (grep zero).
* Added `proxy_jsonv2_test.go`: DuplicateNamesRejected,
  InvalidUTF8Rejected, DuplicateIDNoSilentRewrite, IDRoundTrip
  (numeric/string/large-int), CRLFTolerated.
* Deviation D1: the large-int round-trip test initially expected the
  decimal string; probed reality is `%v` formats the float64 as
  `9.007199254740992e+15` under **both** v1 and v2 (verified with a
  v1 probe). The test pins the actual, unchanged behavior and says
  so; the MADR fact table's precision-loss row stands.
* Verification: `go test -count=1` and `-race` green for cmd;
  `go vet` clean; `make lint` 0 issues; `git diff --check` clean.
* Exit gate met.

### J3 — Full verification and close-out (2026-11-29)

* Local full suite via run-heavy: all packages ok (35s).
* `go vet ./...` clean; `make lint` 0 issues; `make check-records`
  and `make markdownlint` green; `git diff --check` clean.
* Windows (mac420-laptop, native): full suite status 0 (33s).
* Linux (mac420-laptop WSL Ubuntu-24.04): full suite status 0 (31s).
* All decided MADR state rows have their named tests passing:
  rejection tests, duplicate-id no-silent-rewrite, ID round-trip,
  CRLF tolerance, byte-identical indent (8 goldens incl. HTML and
  custom marshaler).
* Exit gate met: three platforms green; plan status → implemented.
