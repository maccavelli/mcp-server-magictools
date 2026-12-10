---
status: "superseded by 0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md"
date: 2026-12-10
consulted: "this repository at 33472f9; mcp-server-duckduckgo at 335ef55; go-mcp-lib v0.1.0 protocol types; mcplib hfsc/dispatch.go as read 2026-12-10"
informed: "callers of fetch_image through magictools, and the harnesses agy, gobble, kilo, opencode, grok, and codex"
---

# Make HFSC idempotent and return a resource link instead of a file path

Superseded by [0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md](0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md). The rulings in this record are carried there. Do not implement from this file.

## Context and Problem Statement

`fetch_image` in mcp-server-duckduckgo, recorded in that repository's
`docs/decisions/0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md`,
fetches a full image when the server runs behind magictools. The owner directed
that delivery to use the HFSC channel as a private backplane, so the image
bytes stay out of the model transcript, and to return a resource link a
harness can read. The same tool, run without magictools, returns the image
directly to the calling harness.

The channel that is running does not do that. It is not idempotent, and the
result it gives the session is a `file://` path under this process's cache
directory.

This record does not adopt mcplib
`docs/decisions/0019-MADR-modernize-hfsc-backplane-transfers.md`. That proposal
keeps transfer bytes out of the model session and is not implemented. The
channel here is the logging intercept already in this repository. The image
use is a token and session optimizer on that channel, not a new private
protocol.

### What the running channel does

`NewRegistry` is called with `config.DefaultCacheDir()`
(`internal/client/manager.go:140`). On macOS that directory is
`~/Library/Caches/mcp-server-magictools`
(`internal/config/config.go:190-201`). The registry joins `artifacts`
(`internal/hfsc/registry.go:48-52`). `Register` creates
`<sessionID>_<filename>.part` there (`registry.go:66-72`). `FinalizeStream`
renames it to `<sessionID>_<filename>` (`registry.go:177-183`).

`interceptTier2HFSC` waits for that rename, then returns text containing
`file://` plus that absolute path, and `Meta` `hfsc_delivered` and
`artifact_path` (`internal/handler/proxy_handlers.go:721-741`). The session
does not receive an MCP `ResourceLink` and does not receive the bytes.

The only hardcoded Antigravity path found in this repository is not on that
channel. `auditFanoutArtifact` writes
`~/.gemini/antigravity/brain/<sessionID>/walkthrough.md`
(`internal/handler/audit_report_helpers.go:232-246`). HFSC does not call it.
A search of `*.go` in this repository found no scratch directory for gobble,
kilo, opencode, grok, or codex. Those paths are not invented here.

### Why a repeat is not safe

* `Register` rejects a session id that is already present
  (`registry.go:59`).
* `AccumulateChunk` decodes the chunk, appends it, and increments `Received`.
  The index is not compared to `Received` (`registry.go:116-128`). A replayed
  chunk is written twice and counted twice.
* `FinalizeStream` uses `LoadAndDelete` (`registry.go:142-144`). A second
  `HFSC_FINALIZE` for the same id returns "not found". It does not return the
  path already written.
* The sender mints a new random id per stream (`mcplib/hfsc/dispatch.go:54-61`,
  `119-122`). The same image fetched twice becomes two files. The registry has
  no digest key.
* `cleanStaleArtifacts` deletes `.part` files older than 10 minutes
  (`registry.go:254-276`). A finalized file is kept with no expiry in that
  function.

### What a harness can already read

`go-mcp-lib` `protocol/owned.go` defines `ResourceLink` with `type`, `uri`,
`name`, `mimeType`, and `size` (`:3725-3736`), and `ImageContent` with `type`,
`data`, and `mimeType` (`:1728-1735`). `BlobResourceContents` carries a `blob`
(`:49-52`). This repository's only resource template is
`mcp://magictools/raw/{id}`, and its handler returns `Text: string(data)`
(`internal/handler/resource_handlers.go:12-29`). That store is text. Putting
an image through it would corrupt the bytes.

The proxy refuses to forward a tool result above `MaxResponseBytes`, 24,000
(`internal/config/constants.go:12`, `internal/handler/proxy_service.go:468`).
A 10 MiB file is 10,485,760 bytes. Its base64 form is 13,981,016 characters
(`4 * ceil(10485760 / 3)`). A 10 MB decimal file is 10,000,000 bytes and
13,333,336 base64 characters. Neither fits in 24,000 bytes. No tokenizer rate
was measured. If one token were four characters, 13,981,016 characters would
be about 3.5 million tokens. That rate is arithmetic, not a measurement.
Vision-token cost of a later read was not measured.

The log channel still base64-encodes 3,000-byte chunks between the sub-server
and this process (`mcplib/hfsc/dispatch.go:37-39`). That cost is IPC. It is
not model tokens, provided the session result stays a short link.

mcp-server-duckduckgo at `335ef55` does not emit `HFSC_STREAM`. Its module is
`go-mcp-lib` v0.1.0. The receiver in this repository already parses the v2
wire (`internal/hfsc/registry.go:211-234`,
`internal/client/lifecycle.go:292-304`).

## Decision Drivers

* Orchestrator mode must not put a full image into the model transcript.
* A repeat of the same transfer must return the same result and must not
  append bytes or fail as "not found".
* The session result must be an MCP resource link, not a `file://` path and
  not a directory named for one harness.
* No harness scratch path was found for agy, gobble, kilo, opencode, grok, or
  codex. A hardcoded directory cannot be compatible with all of them.
* Standalone mode has no broker. The image goes back to the calling harness
  as an image content block.
* Above 10 MB the benefit of the backplane is that the transcript stays a
  link. The bytes still move on the log channel. They must not move again as
  one unbounded resource read.

## Considered Options

* Idempotent HFSC, a blob resource link, and a direct image block when not orchestrated
* Keep the `file://` cache path and add one directory per harness
* Inline every image as base64 in the tool result, including above 10 MB

## Decision Outcome

Chosen option: "Idempotent HFSC, a blob resource link, and a direct image block when not orchestrated", because the running intercept already keeps the bytes off the transcript and the defect is the path it returns, the replay behaviour, and the text-only resource handler. This record is proposed. The owner directed the outcome. Rows that depend on a harness scratch directory stay open because that directory was not found.

Orchestrator mode, meaning `MCP_ORCHESTRATOR_OWNED` is set and this process is
the broker: `fetch_image` uses HFSC. The session result is a `ResourceLink`,
`type` `resource_link`, `uri` `mcp://magictools/hfsc/{id}`, `mimeType` from
the image response, `size` the decoded byte count, `name` the filename. The
result text may name that URI. It does not contain `file://`, `artifact_path`,
or a harness directory. The bytes are not a field of the tool result.

The file is written under `os.TempDir()` joined with `mcp-server-magictools`
and `hfsc`. It is not written under `DefaultCacheDir()/artifacts` for this
use, and it is not written under `~/.gemini/antigravity`. `auditFanoutArtifact`
is unchanged. It is not the image path, and this record does not copy its
heuristic. No code in the two repositories named a scratch directory for the
six harnesses. A later ruling can pass a directory in. This record does not
hardcode one.

`resources/read` of `mcp://magictools/hfsc/{id}` returns
`BlobResourceContents`, not `Text`. A read above 10 MB is not one blob of the
whole file. It is out of the single-read budget. The tool result remains the
link. How a read above 10 MB is split is open. It is not the current `raw`
handler.

A completed digest is the idempotency key. A second stream of the same SHA-256,
or a second `HFSC_FINALIZE` with the same id, count, and hash, returns the
existing link and does not write a second file. A chunk whose index was
already accepted with the same bytes is a no-op. The same index with different
bytes fails and does not append. `Register` of an id that already completed
returns the existing link.

Standalone mode, the duckduckgo process speaking to the harness with no
magictools broker: `fetch_image` returns `ImageContent` (`type` `image`,
`data` base64, `mimeType`). It does not call HFSC, does not write a cache
artifact, and does not return `file://`. The transcript then holds the
base64. Above 10 MB that is the cost named above. The owner said standalone
returns directly. A refuse-above-10-MB rule was not stated.

Images at or under 10 MB in orchestrator mode still cannot ride the 24,000-byte
proxy cap. They use the same resource link. They do not need the chunked log
stream unless the single frame that would carry them exceeds what the
sub-server can return. The 10 MB line is the point where the backplane is the
optimizer rather than a convenience. Below that line a link is still required
once the payload exceeds 24,000 bytes. Above that line the transcript stays
the link, and a single `resources/read` of the whole blob is not the delivery.

## Decision Outcome (revision)

The heading above is the outcome. The first draft of duckduckgo 0017 said the
session receives `file://` and that standalone is a tool error. Those two
sentences are withdrawn by the owner direction recorded here.

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| H1 | First `HFSC_FINALIZE` with matching count and hash | decided — one file under the temp hfsc directory, one `ResourceLink`, no `file://` | `TestHFSCFinalizeReturnsResourceLink` | return `file://` and `artifact_path` |
| H2 | Same chunk index replayed with the same bytes | decided — no-op, `Received` unchanged, file unchanged | `TestHFSCChunkReplayIsNop` | append and increment `Received` |
| H3 | Same chunk index with different bytes | decided — error, file not appended | `TestHFSCChunkConflict` | write the second body |
| H4 | Second `HFSC_FINALIZE` with the same id, count, and hash | decided — the same link, no second file, not "not found" | `TestHFSCFinalizeRetry` | `LoadAndDelete` and return the not-found error |
| H5 | A later stream whose SHA-256 matches a completed object | decided — the existing link, no second file | `TestHFSCDigestReuse` | mint a new file per random id |
| H6 | `Register` of an id that already completed | decided — the existing link | `TestHFSCRegisterAfterComplete` | return "already registered" |
| H7 | Image delivery in orchestrator mode | decided — `ResourceLink` `mcp://magictools/hfsc/{id}`, bytes absent from the tool result | `TestFetchImageOrchestratorLink` | put base64 in the tool result |
| H8 | `resources/read` of that URI, file at or under 10 MB | decided — `BlobResourceContents`, not text | `TestHFSCReadBlob` | `Text: string(data)` |
| H9 | `resources/read` of a file over 10 MB | open — not one blob of the whole file. The split is not ruled. The tool result is still the link | — | — |
| H10 | Write directory | decided — `os.TempDir()/mcp-server-magictools/hfsc`. Not `DefaultCacheDir()/artifacts`. Not `~/.gemini/antigravity` | `TestHFSCWriteDirIsTemp` | join `.gemini/antigravity` or the cache artifacts dir |
| H11 | Harness scratch directory for agy, gobble, kilo, opencode, grok, or codex | open — none was found in the two repositories. Do not hardcode one. A directory may be used only when the harness passes it in | — | — |
| H12 | `fetch_image` with no orchestrator | decided — `ImageContent` to the calling harness. No HFSC, no `file://` | `TestFetchImageStandaloneImageContent` | tool error, or the standalone text dump |
| H13 | Standalone image over 10 MB | decided — still `ImageContent`, because direct return was ruled. The base64 cost is the harness's. A refuse cap was not ruled | `TestFetchImageStandaloneOver10MB` | switch to HFSC with no broker |
| H14 | Orchestrator image over 10 MB | decided — link in the transcript, bytes on the backplane, not one unbounded read | `TestOrchestratorOver10MBStaysALink` | inline the base64 |
| H15 | `auditFanoutArtifact` walkthrough path | out of scope — not the image channel. Do not copy it | — | — |
| H16 | mcplib 0019 private backplane | out of scope — not implemented, and it does not deliver to the session | — | — |

### Confirmation

No test named above exists. H2 and H4 fail on `33472f9` by inspection:
`AccumulateChunk` appends, and `FinalizeStream` deletes the session before
returning. H7 fails because `interceptTier2HFSC` returns `file://`. H10 fails
because `NewRegistry` uses `DefaultCacheDir()`. H11 stays open, and this
record stays `proposed` while it is open.

## Consequences

* Good, because a replayed finalize no longer looks like a lost transfer.
* Good, because agy, gobble, kilo, opencode, grok, and codex are not given a directory none of them was shown to share.
* Good, because an image over 10 MB does not add about 14 million base64 characters to the orchestrator transcript. The saving is the transcript. It is not a measured saving of vision tokens.
* Neutral, because the log channel still base64-encodes the bytes between processes. That cost remains.
* Bad, because a standalone image over 10 MB puts those characters into the harness transcript. That was the direct-return ruling.
* Bad, because `mcp://magictools/raw/{id}` cannot carry the image, so a second resource template is required.

## Pros and Cons of the Options

### Idempotent HFSC, a blob resource link, and a direct image block when not orchestrated

* Good, because `ResourceLink` and `BlobResourceContents` already exist in go-mcp-lib, and every listed harness speaks MCP.
* Good, because the 24,000-byte proxy cap already forbids inlining the probed 138,217-byte file, let alone 10 MB.
* Bad, because a harness that only follows `file://` and does not call `resources/read` will not see the bytes until it does.

### Keep the `file://` cache path and add one directory per harness

* Good, because the current intercept already returns a path.
* Bad, because the path is this machine's cache directory, and the only harness directory in the code is `~/.gemini/antigravity/brain`, used by a different function.
* Bad, because a second finalize already fails, so a retry cannot return that path.

### Inline every image as base64 in the tool result, including above 10 MB

* Good, because standalone already has this shape in `ImageContent`.
* Bad, because 10 MiB becomes 13,981,016 base64 characters, and the orchestrator proxy stops at 24,000 bytes.

## More Information

The workspace this session started in is dotfiles. The write path is in this
repository, so the record is here. Duckduckgo 0017 remains the consumer
ruling for the thumbnail summary and for the existence of `fetch_image`.
Where 0017 says the session receives `file://`, this record replaces that
delivery.

H11 is the open row. Name a scratch directory only with a path observed for
that harness. A PLAN is not part of this draft.
