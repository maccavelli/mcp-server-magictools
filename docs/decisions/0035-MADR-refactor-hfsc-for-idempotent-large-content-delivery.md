---
status: "superseded by 0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md"
date: 2026-12-10
consulted: "this repository at 33472f9; mcp-server-duckduckgo at 335ef55; go-mcp-lib v0.1.0 protocol types; mcplib hfsc/dispatch.go as read 2026-12-10"
informed: "mcp-server-duckduckgo fetch_image, and the harnesses agy, gobble, kilo, opencode, grok, and codex"
---

# Refactor HFSC for idempotent large-content delivery

## Context and Problem Statement

HFSC is the broker path for a full image, and for any other payload that
must not enter the model transcript. The running channel is not idempotent,
returns a `file://` path, and moves bytes in 3,000-byte base64 log frames.
This record is the refactor. It supersedes
[0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md](0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md).
The facts below were re-read at `33472f9`. The consumer contract is
mcp-server-duckduckgo
`docs/decisions/0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md`.

mcplib `docs/decisions/0019-MADR-modernize-hfsc-backplane-transfers.md` is a
proposed private backplane that keeps bytes out of the session and is not
what this channel calls. It is not adopted here.

### The running path

`NewRegistry(config.DefaultCacheDir())` is the store
(`internal/client/manager.go:140`). On macOS `DefaultCacheDir` is
`~/Library/Caches/mcp-server-magictools` (`internal/config/config.go:190-201`).
The registry joins `artifacts` (`internal/hfsc/registry.go:48-52`), writes
`<sessionID>_<filename>.part`, and renames it on finalize
(`registry.go:66-72`, `177-183`).

`interceptTier2HFSC` holds the proxy call until `HFSC_FINALIZE`, or until
`Tier2Timeout` of 6 minutes (`internal/config/constants.go:15`,
`internal/handler/proxy_handlers.go:702-719`). It then returns text with
`file://` and `Meta` `hfsc_delivered` plus `artifact_path`
(`proxy_handlers.go:721-741`).

`Register` rejects a live id (`registry.go:59`). `AccumulateChunk` appends
and increments `Received` without comparing the index (`registry.go:116-128`).
`FinalizeStream` uses `LoadAndDelete` (`registry.go:142-144`), so a second
finalize is "not found". The sender mints a new random id per stream
(`mcplib/hfsc/dispatch.go:54-61`). The same bytes fetched twice are two files.
`cleanStaleArtifacts` deletes `.part` files older than 10 minutes
(`registry.go:254-276`). Finalized files are not swept.

The only hardcoded Antigravity path in this repository is
`auditFanoutArtifact`, which writes
`~/.gemini/antigravity/brain/<sessionID>/walkthrough.md`
(`internal/handler/audit_report_helpers.go:232-246`). HFSC does not call it.
A search of `*.go` found no scratch directory for gobble, kilo, opencode,
grok, or codex.

The only resource template is `mcp://magictools/raw/{id}`, and the handler
sets `Text: string(data)` (`internal/handler/resource_handlers.go:12-29`).
That store is text. An image through it is corrupted. `go-mcp-lib` already
has `ResourceLink` (`protocol/owned.go:3725-3736`) and `BlobResourceContents`
(`:49-52`).

`WithAutoIntercept` json-marshals the whole output before streaming and
refuses above 64 MiB (`mcplib/hfsc/dispatch.go:32-35`, `227-247`). The
comment there says it is not a true bypass. The sender `streamTimeout` is
10 minutes (`dispatch.go:28-30`). The proxy gives up at 6 minutes. A late
finalize can arrive after the tool call has already returned an error.

The proxy cap is 24,000 bytes (`internal/config/constants.go:12`). A 10 MiB
file is 10,485,760 bytes and 13,981,016 base64 characters
(`4 * ceil(10485760 / 3)`). A 10 MB decimal file is 10,000,000 bytes and
13,333,336 base64 characters. The threshold in this record is 10 MiB.
No tokenizer rate was measured. Vision-token cost of a later read was not
measured. The log channel still base64-encodes every chunk. That cost is
IPC, not model tokens, if the session result stays a short link.

Duckduckgo `MaxBodyBytes` is the same 10,485,760 (`internal/config/config.go:18`
in that repository). Using it as the HFSC cap would make the over-10-MiB
path impossible. This record does not use that constant.

## Decision Drivers

* A repeat of the same bytes returns the same link and does not append or return "not found".
* The session result is a `ResourceLink`. It is not a `file://` path and not a harness directory.
* Above 10 MiB the transcript stays the link. A single blob read of the whole file is the same 14 million character frame the tool result was forbidden to carry.
* At or under 10 MiB, and over 24,000 bytes, a link with one blob read is enough. 3,496 log frames are not.
* The sender and the proxy share one deadline.
* Image types are not compressed. JPEG, WebP, and PNG are already compressed.
* No harness scratch path was found. None is hardcoded.

## Considered Options

* Idempotent digest store, a blob resource link, 256 KiB chunks, and a size tier
* Keep 3,000-byte log frames and the `file://` cache path
* Adopt the unimplemented mcplib 0019 private backplane for this delivery

## Decision Outcome

Chosen option: "Idempotent digest store, a blob resource link, 256 KiB chunks, and a size tier", because the transcript saving is already the short result, and the running transfer spends it on framing, replay, and a path only this machine can open. This record is proposed. The numeric cap and the over-10-MiB read split stay open.

Carried forward from 0034, which this record supersedes:

* The file is written under `os.TempDir()/mcp-server-magictools/hfsc`, not `DefaultCacheDir()/artifacts`, and not `~/.gemini/antigravity`.
* The session result is a `ResourceLink`, `uri` `mcp://magictools/hfsc/{id}`, `mimeType`, `size`, `name`. No `file://`. No `artifact_path`.
* A completed SHA-256 is the key. A second stream of the same digest, or a second finalize with the same id, count, and hash, returns that link and does not write another file.
* A chunk index already accepted with the same bytes is a no-op. The same index with different bytes fails and does not append.
* `auditFanoutArtifact` is unchanged and is not the image path.

Added by this record:

* The sender chunk is 262,144 decoded bytes. The v2 wire has no chunk-length field. The receiver concatenates. A 10 MiB object is 40 chunks. The 3,000-byte constant is retired for this delivery. Duckduckgo 0018 F5 is the consumer side of this number.
* `Tier2Timeout` and the sender deadline are both 6 minutes. The 10 minute `streamTimeout` is not used for this path. A finalize that arrives after the proxy has returned an error still resolves to the same link if the digest matches. It does not create a second file.
* The receiver counts decoded bytes and stops at the cap. `Content-Length` above the cap is rejected before `Register`. The cap is not 10 MiB and not unlimited. The number is open. mcplib 0019 proposed 50,000,000 decoded bytes. That proposal is not adopted by citing it.
* `resources/read` of `mcp://magictools/hfsc/{id}` returns `BlobResourceContents` when the object is at or under 10 MiB. Over 10 MiB it does not return one blob of the whole file. The tool result is still the link. The part shape is open.
* An image `Content-Type` (`image/jpeg`, `image/png`, `image/webp`, `image/gif`) is stored as received. It is not gzip-wrapped. Other large content may be compressed only if the stored `mimeType` still describes the bytes the harness reads, which means the resource `mimeType` is the uncompressed type and compression is a store detail. This record does not add compression.
* `WithAutoIntercept` is not the image path. The consumer streams `resp.Body`. This process does not json-marshal the image in order to discover that it is large.
* A finalized object expires. The 10 minute `.part` sweep remains for abandoned parts. Completed objects follow the same temp directory and are removed after 1 hour. A read of an expired id is not found. One hour matches the `raw:` TTL described for pipeline artifacts in 0005. It is not a new retention invention. A read during that hour returns the same link's bytes.

The id in the URI is the hex SHA-256 once the object is committed. The
in-flight stream id may differ. The link returned to the session is the
digest id, so a later fetch of the same bytes is the same URI.

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| H1 | First successful finalize | decided in 0034, carried — one temp file, one `ResourceLink`, no `file://` | `TestHFSCFinalizeReturnsResourceLink` | return `file://` and `artifact_path` |
| H2 | Same chunk index, same bytes | decided in 0034, carried — no-op | `TestHFSCChunkReplayIsNop` | append and increment `Received` |
| H3 | Same chunk index, different bytes | decided in 0034, carried — error, no append | `TestHFSCChunkConflict` | write the second body |
| H4 | Second finalize, same id, count, and hash | decided in 0034, carried — same link, not "not found" | `TestHFSCFinalizeRetry` | `LoadAndDelete` then the not-found error |
| H5 | Later stream, same SHA-256 | decided in 0034, carried — existing link, no second file. The URI id is that digest | `TestHFSCDigestReuse` | mint a new file per random id |
| H6 | Write directory | decided in 0034, carried — `os.TempDir()/mcp-server-magictools/hfsc` | `TestHFSCWriteDirIsTemp` | `DefaultCacheDir()/artifacts` or `.gemini/antigravity` |
| H7 | Orchestrator image, any size over 24,000 bytes | decided — `ResourceLink`, bytes absent from the tool result | `TestOrchestratorImageIsALink` | inline base64 |
| H8 | Read of a committed object at or under 10 MiB | decided — `BlobResourceContents`, not text | `TestHFSCReadBlob` | `Text: string(data)` |
| H9 | Read of a committed object over 10 MiB | open — not one blob of the whole file. The part shape is not ruled. The tool result is still the link | — | — |
| H10 | Sender chunk size for this delivery | decided — 262,144 decoded bytes. 3,000 is retired | `TestHFSCChunkSize` | emit 3,000-byte chunks |
| H11 | Proxy wait and sender deadline | decided — both 6 minutes. A late matching finalize does not create a second file | `TestHFSCDeadlineAligned` | leave `streamTimeout` at 10 minutes |
| H12 | `Content-Length` or counted bytes above the cap | decided — reject before or at the first excess byte, no link. The number is H17 | `TestHFSCCapRejects` | write until the disk fills |
| H13 | Image `Content-Type` | decided — stored unchanged, not gzip-wrapped | `TestHFSCDoesNotCompressImage` | gzip a JPEG |
| H14 | Completed object age | decided — removed 1 hour after commit. A later read is not found | `TestHFSCExpiry` | keep the cache artifacts file with no sweep |
| H15 | Harness scratch directory | open — none found for agy, gobble, kilo, opencode, grok, or codex. Do not hardcode one. Use one only when the harness passes it in | — | — |
| H16 | `auditFanoutArtifact` and mcplib 0019 | out of scope | — | — |
| H17 | Numeric cap in decoded bytes | open — not 10,485,760 and not unlimited. 50,000,000 was proposed elsewhere and is not adopted here | — | — |
| H18 | Payload at or under 24,000 bytes | decided — not an HFSC stream. The ordinary tool result carries it | `TestSmallPayloadSkipsHFSC` | open a stream for a 1 KiB image |

### Confirmation

H2 and H4 fail on `33472f9` by inspection of `AccumulateChunk` and
`FinalizeStream`. H1 fails because the intercept returns `file://`. H10 fails
because `ReadSize` is 3,000. H11 fails because `streamTimeout` is 10 minutes
and `Tier2Timeout` is 6. H9, H15, and H17 stay open. This record stays
`proposed` while any of those three is open.

## Consequences

* Good, because a second fetch of the same image does not move the bytes again.
* Good, because a 10 MiB transfer is 40 notifications instead of 3,496, and the transcript is still a link.
* Good, because the 6 minute proxy wait is no longer shorter than the sender's life.
* Neutral, because the log channel still base64-encodes the bytes between processes. That IPC cost remains.
* Bad, because over 10 MiB the harness cannot read the file in one `resources/read` until H9 is ruled.
* Bad, because duckduckgo cannot emit the wire until go-mcp-lib grows a logging notify. This record does not add that method.

## Pros and Cons of the Options

### Idempotent digest store, a blob resource link, 256 KiB chunks, and a size tier

* Good, because the parser already accepts a chunk that is not 3,000 bytes.
* Good, because `ResourceLink` and `BlobResourceContents` already exist, and `mcp://magictools/raw/{id}` is the wrong store for an image.
* Bad, because a harness that only follows `file://` will not see the bytes until it calls `resources/read`.

### Keep 3,000-byte log frames and the `file://` cache path

* Good, because it is what `33472f9` does.
* Bad, because a replayed finalize is an error, the path is this machine's cache directory, and a 10 MiB image is 3,496 logging notifications before the harness receives a path it may not be able to open.

### Adopt the unimplemented mcplib 0019 private backplane for this delivery

* Good, because that proposal already names 256 KiB parts, a digest, and a cap.
* Bad, because it is proposed, it is a different protocol, and it does not deliver a resource link to the agent session. This use needs the session to receive a link.

## More Information

0034's owner rulings are carried, not reopened. Its status is superseded by
this record. Duckduckgo 0018 owns the emitter, the 15 second timeout it must
not use, and the missing `ServerSession` logging method.

H17 is the open number. Do not copy `MaxBodyBytes` from duckduckgo into this
cap. A PLAN is not part of this draft.
