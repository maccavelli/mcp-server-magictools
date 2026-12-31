---
status: accepted
date: 2026-12-30
decision-makers: repository owner
consulted: "the owner's request of 2026-12-11 (quoted in Context); 0034-MADR and 0035-MADR (HFSC drafts); 0039-REPORT (HFSC redesign, with its web research and adversarial amendments); 0043-REPORT (fleet relocation, owner direction 2026-12-11); 0038-REPORT (CSSA boundary); go-mcp-lib 0016-MADR FA13, FA14, FA21, FA29, FA39-FA45 and its source at 53010eb (mcp/, protocol/owned.go, protocol/schema.json, MCP revision 2026-07-28); mcp-server-duckduckgo 0018-MADR draft and internal/engine at 320409b; this repository at 95927a7; the Go 1.27.5 standard library read through go doc and GOROOT sources; an independent strongest-tier design review of the first draft (57 findings) and an independent cryptographic review of the grant handshake (15 findings), with dispositions in More Information; a read-only consistency check of this record against 0046-MADR, 0047-MADR, 0043-REPORT and 0035-MADR at 2f795ed (2026-12-13), and the owner rulings of 2026-12-13 on its two questions; record pass 2 (2026-12-15): the owner's request and scope ruling of 2026-12-15 (quoted in Context), this repository re-read at f7aa23c (the labels 95927a7 and 53010eb above are the first pass's), go-mcp-lib at 23c8bca, the fleet module as published at fleet/v0.2.0 (f26781a), 0048-MADR (accepted) and its PLAN (implemented), scripts/fleet_boundary_check.py, and 0050-REPORT as context only; record pass 3 (2026-12-15): the owner's rulings of 2026-12-15 on rows F5, F7, U3 and U6, on 0046's row J1 and on a missing-case review's items M1, M2 and M4 (quoted in Context), that review's items M5 and M6 decided under standing rules (this repository's CLAUDE.md, 0010, and 0048's PLAN row H1), 0025-MADR (accepted) and its PLAN (proposed, not executed), 0049-MADR (accepted) and its PLAN (in progress), and this repository at 69f0985 for the lines rows K1 and K3 cite; record pass 4 (2026-12-15): the owner's rulings of 2026-12-15 on a review of this record's draft PLAN (items G1 and G2) and on go-mcp-lib's 0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md (its O2 and O3), quoted in Context, that review's item G3 decided under the standing live-service rule (this repository's CLAUDE.md and 0010), this repository at 36010d3 (root go.mod:32, fleet/go.mod:17, internal/config/config.go:193-202), go-mcp-lib at 23c8bca (mcp/session.go:32,48-49), and go doc os.TempDir, os.UserCacheDir and os.UserHomeDir (go1.27.5); record pass 4, 2026-12-15, second set: go-mcp-lib 0024's further rulings of 2026-12-15 (O5 (a), O6 (a)) and its rows V47, V52, V53 and V54 (0024 being amended), go doc os.UserConfigDir (go1.27.5), and this repository at 36010d3 for internal/config/config.go, paths.go and discovery.go, internal/ipc and fleet/ (row K3's search); record pass 5 (2026-12-15): the owner's ruling of 2026-12-15 on where the grant is stripped (quoted in Context), the PLAN's Phase P0 pass 1 finding 1, and go-mcp-lib at its tag v0.1.0 and at 23c8bca (mcp/middleware.go, the Observation slot); record pass 5, second set (2026-12-15): go-mcp-lib's docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md and the owner's rulings of 2026-12-15 on its rows H02, H26 and H12 (quoted in Context), and go-sdk v1.8.0 mcp/shared.go:349 (its invalid-params reply); record pass 7 (2026-12-18): the owner's rulings of 2026-12-18 on the PLAN's Phase PS deviations 2 and 3, on plant L6 and on the commit split (quoted in the record pass 7 amendment), the PLAN's Phase PS passes 1 and 2, this repository at 753abd4 with PS's uncommitted working tree (fleet/internal/ipc/ipc.go:23-33,98-100), 0046-MADR section 9 and rows Q14 and A19, and go-mcp-lib at ee7a367 (mcp/resource_error.go:24; transport/transport.go:33; its 0024 PLAN's execution record); record pass 8 (2026-12-19): the owner's rulings of 2026-12-19 on the PLAN's Phase PS pass 7 deviation 1, on fleet's golang.org/x/sync and on the root module's coverage (quoted in the record pass 8 amendment), the coordinator's read-only go-winio diagnostic of 2026-12-19, go-winio upstream at v0.6.2, v0.6.3 and v0.6.4 (pipe.go; fix 7e8af9b), and this repository at a5da3f2 with PS's uncommitted working tree (internal/ipc/ipc_windows.go:22-39, cmd/mcp-server-magictools/main.go:534,746, fleet/boundary_test.go:130-147,228-231); record pass 9 (2026-12-20): the owner's rulings of 2026-12-20 on the PLAN's Phase P1 pass 1 deviations (quoted in the record pass 9 amendment) and the Go 1.27.5 standard library's internal/syscall/windows/at_windows.go:156,213,366-378; record pass 10 (2026-12-20): the owner's rulings of 2026-12-20 on the PLAN's Phase P1 code review (quoted in the record pass 10 amendment) and that review's scratch scenarios A, B and C; record pass 11 (2026-12-20): the owner's ruling of 2026-12-20 on the P1 review's follow-up (a), `process` durability (quoted in the record pass 11 amendment); record pass 12 (2026-12-22): the owner's rulings of 2026-12-22 on the PLAN's Phase P3 follow-ups (quoted in the record pass 12 amendment), and this repository at c43562c (fleet/hfsc/name.go:14, fleet/hfsc/wire/decode.go:39, fleet/hfsc/wire/validate.go:230,369); record pass 13 (2026-12-22): the owner's rulings of 2026-12-22 on the PLAN's Phase P3 pass 1 open cases (quoted in the record pass 13 amendment), and this repository at 4893ba3 with pass 1's working tree (fleet/hfsc/store.go:63,316, fleet/hfsc/upload.go:181,185, fleet/internal/ipc/listen_unix.go:52, fleet/internal/frame/frame.go:93); record pass 15 (2026-12-22): the owner's rulings of 2026-12-22 on the PLAN's Phase P3 pass 3 (quoted in the record pass 15 amendment), pass 3's scratch probes, and this repository's P3 working tree (fleet/hfsc/broker/server.go:83-92, fleet/hfsc/policy.go:61, fleet/hfsc/upload.go:720-746,757-771); record pass 16 (2026-12-22): the owner's rulings of 2026-12-22 on the P3 code review (quoted in the record pass 16 amendment), that review's scratch probes, and this repository's P3 working tree (fleet/hfsc/broker/methods.go:210,218,366-367, fleet/hfsc/broker/conn.go:95,198-202, fleet/hfsc/remote/upload.go:104-115,236,270, fleet/hfsc/remote/client.go:264-285, fleet/hfsc/spool.go:77-84,125-145); record pass 17 (2026-12-22): the owner's ruling of 2026-12-22 on the pass 5 delta review (quoted in the record pass 17 amendment), that review's scratch probe, and this repository's P3 working tree (fleet/hfsc/broker/methods.go:383,394-399, fleet/hfsc/broker/grant.go:201-210, fleet/hfsc/remote/client.go:300-307, fleet/hfsc/spool.go:133-167); record pass 18 (2026-12-22): the owner's rulings of 2026-12-22 on 0046's CS2 part (a) pass 1 (quoted in A.6.1 and the record pass 18 amendment), that pass's scratch probe, this repository at c5d832d (fleet/internal/handshake/types.go:46-72,116-121, transcript.go:47-97, client.go:40, machine.go:111-117,173,181,188-221,267-270,285-297; fleet/hfsc/broker/conn.go:142,146-151; fleet/hfsc/wire/schema/ and fleet/cssa/wire/schema/1/), and two derivations of the vectors, a Python script and a scratch Go test through the committed Transcript and MAC; record pass 19 (2026-12-22): the owner's ruling of 2026-12-22 on the pass 6 delta review's open question (quoted in the record pass 19 amendment), that review's scratch probes, and this repository at 7055a84 (fleet/hfsc/broker/methods.go:261-264,401-405, fleet/hfsc/spool.go Commit); record pass 21 (2026-12-22): the owner's ruling of 2026-12-22 on the independent review of the shared handshake contract (0046's row A27; quoted in the record pass 21 amendment), that review's scratch evidence (rederive.out, injectivity.out, probe.out) and this repository at 8b7b590 (fleet/internal/handshake/types.go:45-121); record pass 22 (2026-12-22): the owner's rulings of 2026-12-22 on the review of the PLAN's Phase P4 (quoted in the record pass 22 amendment), that review's re-ground of 27 citations at 7055a84, and this repository at 8b7b590 (fleet/hfsc/api.go:61-71,89,106, fleet/hfsc/upload.go:453-458,659-673, fleet/hfsc/policy.go:24, fleet/hfsc/store.go:134,643, fleet/hfsc/name.go:69-74, fleet/hfsc/types.go:187-232, fleet/hfsc/broker/review_test.go:93); record pass 24 (2026-12-22): the owner's rulings of 2026-12-22 on the PLAN's Phase P4 passes 1 and 2 (quoted in the record pass 24 amendment), pass 2's scratch evidence (the root raise's `go list -m all` diff and `go mod why -m`, and the shared-ingest probe rerun on its own instance), and this repository at fb8a3a2 (go.mod:30,32,124, fleet/hfsc/upload.go:311,361-376,593-595,614, fleet/hfsc/store.go:636-641, fleet/hfsc/persist.go:275); record pass 25 (2026-12-22): the owner's rulings of 2026-12-22 on the PLAN's Phase P4 full code review (quoted in the record pass 25 amendment), that review's scratch probes (the admission mutant, the source revoked mid-derive, the SOF1, SOF3 and SOF9 headers, the unparsable redirect Location, the MaxSize overflow), and this repository at fb8a3a2 with P4's uncommitted working tree (fleet/hfsc/media/derive.go:24-25, fleet/hfsc/upload.go:229, fleet/hfsc/derive.go:70, fleet/hfsc/httpsrc/fetcher.go:120-122,198, fleet/hfsc/httpsrc/guard.go:129, fleet/hfsc/httpsrc/body.go:61,86-92,110, fleet/hfsc/policy.go:70); record pass 26 (2026-12-22): the owner's rulings of 2026-12-22 on the PLAN's Phase P5 pass 1 open cases (quoted in the record pass 26 amendment), go-mcp-lib at v0.2.0 (mcp/redact_meta.go:36,78, mcp/middleware.go:127), and this repository at 8d9cf57 (fleet/hfsc/api.go:33-36, fleet/hfsc/types.go:91-107, fleet/hfsc/persist.go:43-57, fleet/hfsc/store.go:576-590,759, fleet/hfsc/object.go:37,66,156-160, fleet/boundary_test.go:97-105,254-296); record pass 27 (2026-12-23): the owner's rulings of 2026-12-23 on the P5 record review (quoted in the record pass 27 amendment), that review (session scratch, not committed), go-mcp-lib at v0.2.0 (mcp/subscriptions.go:365-367, Shutdown's five-second limit), the Go 1.27.5 standard library's syscall/syscall_linux.go:547-561, and this repository at b885a26 with P5's uncommitted working tree (fleet/internal/ipc/listen_unix.go:41-47,58-59, fleet/hfsc/hfscmcp/resources.go:43, fleet/hfsc/hfscmcp/budget_test.go:79-88,100-114); record pass 28 (2026-12-23): the owner's rulings of 2026-12-23 on the P5 code review and on record review 2 (quoted in the record pass 28 amendment), both reviews (session scratch, not committed), the Go 1.27.5 standard library's syscall/syscall_bsd.go:188-191 and ztypes_freebsd_amd64.go (RawSockaddrUnix.Path is [104]int8), go-mcp-lib at v0.2.0 (mcp/results.go:62-75, protocol/owned.go:857-865), and this repository at b885a26 with P5's uncommitted working tree (fleet/hfsc/store.go:616-688, fleet/hfsc/derive.go:58-84, fleet/hfsc/hfscmcp/tools.go:360-388,419-447, fleet/hfsc/hfscmcp/deliver.go:259-275,290-393, fleet/hfsc/hfscmcp/grant.go:24-44, fleet/internal/ipc/listen_unix.go:41-47, scripts/fleet_boundary_check.py:413-466); record pass 29 (2026-12-23): the owner's rulings of 2026-12-23 on P5 pass 7's open case and builder's calls (quoted in the record pass 29 amendment) and this repository at fb6eba4 with P5's uncommitted working tree (fleet/hfsc/hfscmcp/deliver.go:353-375, options.go, fleet/hfsc/store.go:616-700); record pass 30 (2026-12-24): the owner's ruling of 2026-12-24 on 0046's CS2 part (b) pass 1, stop 4 (quoted in the record pass 30 amendment), that pass's entry in 0046's PLAN, and this repository at 042e3da (fleet/internal/ipc/ipc.go, listen_unix.go, listen_windows.go); record pass 31 (2026-12-24): the owner's rulings of 2026-12-24 on 0046's missing-case review of its CS2 part (b), its minor item M3 and the name rule (quoted in the record pass 31 amendment), and this repository at 042e3da (fleet/internal/ipc/listen_unix.go:66,69,76, listen_windows.go:54); record pass 32 (2026-12-24): the two engine follow-ups of the P5 pass 7-8 code review (the PLAN's Phase P5 pass 8 follow-up), and this repository at 87ea0b7 (fleet/hfsc/store.go:563-573,629-700,722-778, fleet/hfsc/derive.go:27-87, fleet/hfsc/persist.go:22-47, fleet/hfsc/object.go:37-50, fleet/hfsc/fs.go:80, fleet/hfsc/upload.go:624, fleet/hfsc/hfscmcp/tools.go:513-532, fleet/hfsc/hfscmcp/deliver.go:394-413); record pass 33 (2026-12-24): the owner's rulings of 2026-12-24 on rows G81 to G83 (quoted in the record pass 33 amendment)"
informed: "every fleet MCP server that will import github.com/maccavelli/mcp-server-magictools/fleet; mcp-server-duckduckgo as the first adopter (its adoption held by the owner, 2026-12-15; row F8); the go-mcp-lib session for the runtime seams named in rows M10 and M12, and for the core release of row F7"
---

# Build HFSC into fleet as the large-content engine, delivered by resource link

## Context and Problem Statement

HFSC exists to move content too large for a tool result between MCP servers.
That means full images, video, audio, documents, and large text or JSON. HFSC
then makes that content available to a language model **on demand**, through a
standard MCP `ResourceLink`, so the initial transcript stays small.

The running implementation is a logging tunnel inside MagicTools. Two decision
drafts tried to repair it:
[0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md](0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md)
(superseded) and
[0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md](0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md)
(superseded by this record).
[0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md](../reports/0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md)
then assessed a ground-up redesign and listed the owner rulings a MADR must
take.

Two owner statements on 2026-12-11 set the direction:

* **Fleet direction.** Recorded in
  [0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md),
  "Owner direction 2026-12-11":
  * the relocated `/fleet` will be adopted by the owner's other MCP servers;
  * MagicTools replaces mcplib with go-mcp-lib and adopts the fleet surface;
  * `/fleet` houses the CSSA and HFSC transport redesign.
* **This record's request.** The owner's request, quoted:

  > "consolidate and expand on the hfsc 0035 madr and 0039 report into a fully
  > scoped and spec'd madr covering the full scope of intended work … this
  > functionality/featureset will be built into the /fleet extensions package and
  > its api surfaced there. this will allow other mcp servers to build hfsc
  > support into themselves depending on use case and relevance … ensure its
  > design is as idiomatic, standards adherent, best practices aligned, extensible
  > and flexible as possible … api tooling and surface is aligned with go
  > standards … as feature rich as possible. the first adopter will be the
  > duckduckgo search mcp server for handling large image and video content, but
  > it will be used for any large content data that needs to be available to LLMs
  > on demand, provided by a standard resource link, the downloads directory
  > location standardized across windows, linux, and macos using osCacheDir
  > standards, that a TTL is imposed on data residing in the download/artifacts
  > dir to prevent it from unbounded growth, flexible capacity for optimizing
  > frames depending on the type of data and the size, and schema/contract
  > definitions fully defined, designed, and engineered."

This record consolidates 0035 and 0039 into one decision and **supersedes
0035**. 0035's rows are mapped below: carried, amended, or retired. Every
departure from 0039, and from earlier owner rulings, is listed in the
amendment table in More Information. The record covers the whole intended
scope; its PLAN, which comes later, stages the work.

**Owner request, 2026-12-15 (record pass 2).** Quoted: "hold the duckduckgo
work, we need to focus on the CSSA and HFSC refactoring now that /fleet is
migrated to magictools." Scope ruling: "0044, 0046 and 0047 (Recommended)".
This pass amends this record only; 0046 and 0047 are amended after it, and
0046's Appendix A.9 extends A.6 here, so A.6 and the handshake parameters of
section 7 are left unchanged. The pass re-grounds the record after the fleet
move
([0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md),
implemented 2026-12-15), rewrites sections 2, 10, 14 and 15 for it, and adds
rows F1 to F8, U1 to U7 and I1 to I5. The owner's
[0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md](../reports/0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md)
is context only: a report decides nothing, so no row here depends on its
removal landing (rows I1 to I5). The pass is summarised in More Information,
"Amendment 2026-12-15: record pass 2".

**Owner rulings, 2026-12-15 (record pass 3).** The owner ruled this record's
open rows, 0046's open row J1, and three items of a missing-case review of
0044 and 0046 together (review items M1 to M6; review IDs, not state-table
rows). Each chosen option, verbatim and dated, is a decided row:

* Row F5, 2026-12-15: "Root replace + tag gate (Recommended)".
* Row F7, 2026-12-15: "go-mcp-lib v0.2.0 first".
* Row U3, 2026-12-15: "Remove cards, drop 7's HFSC (Recommended)"; it adds
  row U8 (0025's Phase 7).
* Row U6, 2026-12-15: "Remove it (Recommended)".
* 0046 row J1, 2026-12-15: "Split: 0025 keeps 6-8 (Recommended)"; this
  record's U8 carries its Phase 7 part.
* Review item M1, 2026-12-15: "S4+P6, then CS4, CS5 (Recommended)". The
  ruling's text: "One S4 change carries the runtime move, the root require,
  HFSC P6 and the shared handler deletion; then CSSA CS4, then CS5. 0046
  reworded to 'with or after P6'." Row K1.
* Review item M2, 2026-12-15: "Label unfinished packages (Recommended)".
  Row K2.
* Review item M4 is 0046's (its row Y10); nothing here depends on it.

Row U5 was not put to the owner: the owner's ruling A24 (2026-12-13) and the
2026-12-11 request ("any large content data that needs to be available to
LLMs on demand, provided by a standard resource link") already decide it, as
option (a). Review items M5 (live-service isolation) and M6 (hosts) are
decided under standing rules, rows K3 and K4. The pass is summarised in More
Information, "Amendment 2026-12-15: record pass 3".

**Owner rulings, 2026-12-15 (record pass 4).** A review of this record's
draft PLAN raised items G1 to G3 (review IDs, which name state-table rows G1
to G3 added in this pass), and go-mcp-lib's
`docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md`,
the core `v0.2.0` record of row F7, took two rulings this record depends on
(its IDs O2 and O3; this table's row O1 is unrelated). Each chosen option,
verbatim and dated, is a decided row:

* Review item G1, 2026-12-15: "Name x/text (Recommended)". Row G1.
* Review item G2, 2026-12-15: "Defer to its own pair (Recommended)". Rows
  G2 and G6.
* go-mcp-lib 0024 ruling O2, 2026-12-15: "Lift the bound". Row G4.
* go-mcp-lib 0024 ruling O3, 2026-12-15: "Add mcp.ResourceError(uri)
  (Recommended)". Row G5.

Review item G3 (on Windows, `os.UserCacheDir` reads `LOCALAPPDATA` and
`os.TempDir` reads `TMP` and `TEMP`, so K3's variables did not isolate a
Windows test from the live cache) was not put to the owner: this
repository's `CLAUDE.md`, "A built binary beside the live service", and
[0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md)
already decide it. Rows G3 and K3 (which also set `USERPROFILE`, ~~nine
variables in all~~: follow-up P4-1 closed). *Record pass 4, 2026-12-15,
second set (same standing rules):* `config.DefaultConfigDir` and
`config.DefaultDataPath` (BadgerDB) resolve through `os.UserConfigDir`,
which reads `APPDATA` on Windows and `XDG_CONFIG_HOME` on Linux, and three
`MCP_MAGIC_TOOLS_*` path overrides are inherited too, so K3 also sets
`APPDATA`, `XDG_CONFIG_HOME` and the three overrides, fourteen variables in
all, and its gate lists seven functions and nine helpers.
go-mcp-lib 0024's further rulings of 2026-12-15 (O5 (a), the frame governs
with a fixed 64 MiB construction ceiling; O6 (a), an inbound frame of more
than 2,097,152 JSON values is refused) and its rows V47 (a message over the
receiver's frame ends the receiver's session), V52 (`transport.InMemory`
stays at 4 MiB), V53 (a new Stdio constructor taking `*Limits`) and V54
(over-frame requests and notifications return `ErrResourceLimit`) are facts
this record uses in section 10 and rows G4 and G7; go-mcp-lib has no
`FrameBytes` getter. The pass is summarised in More
Information, "Amendment 2026-12-15: record pass 4".

**Owner ruling, 2026-12-15 (record pass 5).** The PLAN's Phase P0 (pass 1,
2026-12-15, finding 1) found that go-mcp-lib's `Observation`, `Authorize`
and `Admission` layers run before the tool handler and see the per-call
grant in the request `_meta`, and that the server takes one `Observation`
layer only (`mcp/middleware.go:144,154` at `v0.1.0`; `:145,155` at
`23c8bca`). The chosen option, verbatim and dated, is a decided row:

* P0 finding 1, 2026-12-15: "Ask go-mcp-lib for a hook". Row G8.

~~go-mcp-lib's own record for that hook (a pre-observation hook, or several
`Observation` layers) is being drafted; its file name is not fixed, so this
record calls it "go-mcp-lib's pre-observation hook record". Which core
release carries it, `v0.2.0` or a later tag, is that record's open question.~~
*Record pass 5, second set, 2026-12-15:* go-mcp-lib's record for that hook
is `docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md` (in
go-mcp-lib, not this repository's 0025), and the owner ruled its three open
rows on 2026-12-15. Each chosen option, verbatim and dated, is quoted where
a row here uses it:

* Its H02, 2026-12-15: "Declarative RedactMeta (Recommended)". go-mcp-lib
  adds `(*Server).RedactMeta(keys ...string) error`; registered `_meta` keys
  are stripped before every layer (`Observation`, `Authorize`, `Admission`)
  and before logs, and a handler reads them through `RedactedMeta(ctx, key)
  (jsontext.Value, bool)`. Row G8.
* Its H26, 2026-12-15: "Fold into v0.2.0 (Recommended)". The hook ships in
  go-mcp-lib `v0.2.0` together with 0024, so `v0.2.0` has four new names in
  total. Fallback: if 0025's build stops, 0024 tags alone and the hook moves
  to `v0.3.0`. Row G8 and the PLAN's Gate R.
* Its H12, 2026-12-15: "Broker scrubs by value (Recommended)". go-sdk's
  refusal of params it cannot decode quotes the raw params, grant included;
  that is this record's to fix. Row G9.

The pass is summarised in More Information, "Amendment 2026-12-15: record
pass 5".

### Grounding facts

These were re-read on 2026-12-11. Lines are at this repository's HEAD
`95927a7` unless another revision is named.

*Record pass 2, 2026-12-15:* re-read at this repository's HEAD `f7aa23c` and
go-mcp-lib `23c8bca`. `git diff --stat 95927a7 f7aa23c` over every code path
cited below (`internal/hfsc`, `internal/util/hfsc`, `proxy_handlers.go`,
`proxy_postprocess_helpers.go`, `resource_handlers.go`, `lifecycle.go`,
`transport.go`, `internal/ipc`, `constants.go`, `config.go`, `logging.go`,
`cmd/mcp-server-magictools/main.go`) shows `go.mod` only, and go-mcp-lib's
`mcp/{operations,server,tools,resources,request,results}.go`,
`protocol/owned.go` and `protocol/schema.json` are unchanged from `53010eb`,
so every line cited below still holds at `f7aa23c` except where a cell is
annotated. The labels `95927a7` and `53010eb` are the first pass's. Facts the
move added or changed are in the second table, "Grounding added in record
pass 2".

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| Current carrier | HFSC bytes travel as `HFSC_STREAM\|v2\|…` and `HFSC_FINALIZE\|…` MCP log notifications, intercepted in the go-sdk logging handler | `internal/client/lifecycle.go:302`; parser `internal/hfsc/registry.go:219-226`; sender copy `internal/util/hfsc/dispatch.go:110,139` |
| Current receiver | `Register`, `AccumulateChunk` (appends on replay), and `FinalizeStream` (`LoadAndDelete` before validation) | `internal/hfsc/registry.go:57,99,141`; defects per 0039 F2–F3 |
| Current proxy path | `interceptTier2HFSC` waits up to `Proxy.Tier2Timeout` (6 minutes), then returns a `file://` path | `internal/handler/proxy_handlers.go:666`; `internal/config/constants.go:15` |
| Text cap | `Proxy.MaxResponseBytes` is 24,000, applied per TextContent block. Structured content above it is diverted | `internal/config/constants.go:12`; `internal/handler/proxy_postprocess_helpers.go:185`; `proxy_handlers.go:594-620` (*record pass 2:* the structured block is `:593-631`, which contains `:594-620`; a second diversion is at `proxy_service.go:468-477`, row U6) |
| Bulk text detour | Large results go into the CSSA ring and are replaced with unresolvable prose | `interceptTier1Native`, `internal/handler/proxy_handlers.go:587`, call site `:431` (0039 F7) |
| Text-only resource | `mcp://magictools/raw/{id}` serves `Text: string(data)` | `internal/handler/resource_handlers.go:13-17` |
| Cache convention | `DefaultCacheDir()` is `os.UserCacheDir()/mcp-server-magictools`; on error, `~/.cache/…`; then `os.TempDir()/…` | ~~`internal/config/config.go:189-201`~~ `internal/config/config.go:193-202` (record pass 2: the cite was one line off when written; comment at `:190`) |
| Several instances | MagicTools has a primary and secondaries. On Unix, `ListenPrimary` probes the socket and fails with "another instance is already listening"; on Windows, `go-winio` `ListenPipe` fails when the pipe name is taken (`FILE_CREATE`). This is a fact, not a definition; section 14 defines "primary" | `internal/ipc/ipc_unix.go:17-27`; `internal/ipc/ipc_windows.go:38` |
| Primary role and spawning (at `2f795ed`) | Service mode runs `startBackgroundWorkers` and `executeBootSequence`, which spawns the managed servers, **before** `ipc.ListenPrimary`; any `ListenPrimary` error is only logged with `slog.Warn`. Stdio mode boots on the first handshake and never calls `ListenPrimary`, whose only call site is line 534 | `cmd/mcp-server-magictools/main.go:449-456,528-536,1374` (held at `f7aa23c`; `startHTTPMode` is `:520`) |
| Runtime direction | go-mcp-lib has no server logging sender and no client log handler, by owner ruling | go-mcp-lib 0016 FA13, FA14, FA43, FA44 |
| Runtime large-payload path | A `ResourceLink` plus bounded part reads. Consumers own the URI scheme. The default frame is 4 MiB (4,194,304 bytes), explicit up to 16 MiB, with a 64 MiB hard cap. An oversized outbound result is a per-request error | go-mcp-lib 0016 FA21, FA40–FA42 |
| Protocol revision | go-mcp-lib binds MCP `2026-07-28`. `InvalidParamsError` is `-32602`; the schema defines no `-32002`. Per the fetched 2026-07-28 resources page, a missing resource **MUST** be `-32602`, and clients SHOULD also accept the older `-32002` | go-mcp-lib `protocol/schema.json:1385-1392`; review R1 |
| Client request `_meta` | `ClientSession.CallToolWithParams` takes `*CallToolRequestParams`, whose `Meta` (a `RequestMetaObject`) has an `Additional` map and a `ProgressToken` | go-mcp-lib `mcp/operations.go:155`; `protocol/owned.go:151-158,3684-3692` (record pass 2: the struct is `:3686-3693`, comment `:3685`) |
| Tool and server declarations | `ToolRegistration` has no `Meta`. Server capabilities declare only tools, prompts and resources, with no `extensions` or `experimental` | go-mcp-lib `mcp/tools.go:26-33`; `mcp/server.go:191-200` |
| Resource cache fields | go-mcp-lib forces `ttlMs: 0` and `cacheScope: "private"` on every result | go-mcp-lib `mcp/server.go:202-205` |
| Resource registration | `mcp.AddResourceTemplate` registers a template whose handler returns `ReadResourceResult`; `ResourceLink` has `uri`, `name`, `title`, `description`, `mimeType`, `size`, `annotations`, `icons`, `_meta` | go-mcp-lib `mcp/resources.go:164-187`; `mcp/request.go:187`; `protocol/owned.go:3726-3738` |
| Runtime helpers | `mcp.ImageResult` and `mcp.ResourceLinkResult` exist at HEAD, added in `2773211`, **after** the `v0.1.0` tag (`e63626a`, which `fleet/v0.1.0` also names). *Record pass 2:* still true at `23c8bca` (`mcp/results.go:45,57`); go-mcp-lib has no tag after `v0.1.0`. `fleet/v0.1.0` is go-mcp-lib's tag of the old module path and stays there; this repository's fleet line starts at `fleet/v0.2.0` (peeled `f26781a`), so two `fleet/` tag lines exist, one per repository and path | 0043-REPORT D4; go-mcp-lib `git rev-list -n 1 v0.1.0`; record pass 2: go-mcp-lib `git tag --list` prints `fleet/v0.1.0` and `v0.1.0` only |
| Cache directory | `os.UserCacheDir`: `$XDG_CACHE_HOME` or `$HOME/.cache` on Unix, `$HOME/Library/Caches` on Darwin, `%LocalAppData%` on Windows; error when undeterminable | `go doc os.UserCacheDir` (go1.27.5) |
| Traversal-safe I/O | `os.Root` confines operations to one directory: `OpenFile`, `Rename`, `Link`, `MkdirAll`, `RemoveAll`, `Lstat`, `FS`. It **follows** symbolic links that stay inside the root | `go doc os.Root` (go1.27.5) |
| Sniffing | `DetectContentType` recognizes JPEG, PNG, GIF, WebP, BMP, `video/mp4`, `video/webm`, `video/avi`, `audio/mpeg` (ID3 prefix only), `audio/wave`, `audio/aiff`, `application/ogg` (not `audio/ogg`), and `application/pdf`. JSON, Markdown and CSV all sniff as `text/plain; charset=utf-8` | `net/http/internal/sniff.go:138,144,303` (go1.27.5) |
| Base64 | `Encoding.Strict()` rejects non-zero padding bits, but "CR and LF are still ignored" | `go doc encoding/base64.Encoding.Strict` |
| JSON v2 | `jsontext` has no depth-limit option (`WithDepthLimit`: "no symbol"). `encoding/json/v2` is on by default at go1.27 but sits behind `goexperiment.jsonv2` | `go doc`; `internal/buildcfg/exp.go:87` (review R35) |
| Local sockets (Linux, macOS) | Go's `net` provides Unix-domain sockets. The Darwin path limit is 103 bytes (`n >= len(Path)`); ~~Linux allows 108 (`n > len(Path)`)~~ *record pass 27, 2026-12-23 (row G66):* Linux allows 107 for a path name: `n > len(Path)` refuses 109 bytes and more, and `n == len(Path)` refuses 108 unless the address is abstract (`syscall/syscall_linux.go:550-561`). Section 4's layout gives a 116-byte socket path on macOS for an 8-character account name (`/Users/<8>/Library/Caches/mcp-server-magictools/hfsc/instances/<32 hex>/run/broker.sock`; also 116 for `mcp-server-duckduckgo`), so the temp fallback in 7 is the normal path there. On Linux the same layout is 107 bytes and overflows at an account name of ~~10~~ *(record pass 27)* 9 characters or more | `net/unixsock_posix.go`; `syscall/syscall_bsd.go:191`; `syscall/syscall_linux.go:550` (go1.27.5) |
| Named pipes (Windows) | MagicTools already serves its primary endpoint on a named pipe through `go-winio`, with a security descriptor that is a DACL only, granting the current user's SID (`D:(A;;GA;;;<sid>)`, no `O:` owner component). `go-winio` creates the first pipe instance with `FILE_CREATE`, so it fails if the name is taken, and sets `FILE_PIPE_REJECT_REMOTE_CLIENTS` on every instance. `x/sys/windows` provides `GetNamedPipeClientProcessId`. All of it is pure Go, with no cgo | `internal/ipc/ipc_windows.go:28-38`; `go-winio@v0.6.2/pipe.go:373,378-381`; `x/sys@v0.50.0/windows/zsyscall_windows.go:2539` |
| Inherited files | `exec.Cmd.ExtraFiles` "is not supported on Windows" | `go doc os/exec.Cmd.ExtraFiles` |
| Fake time | `testing/synctest` fakes time in a bubble. Network I/O is not "durably blocking" there, and its clock cannot go backwards | `go doc testing/synctest` |
| First adopter | DuckDuckGo has no `fetch_image` emitter. Its text fetch has a 15-second client timeout and a 10 MiB cap. Its video results are watch-page or embed URLs, not media files. Its 0018 draft (`proposed`) decides orchestrated HFSC and standalone `ImageContent` (F8) | 0039 F9; DuckDuckGo `internal/engine/video.go:62-84`; `docs/decisions/0018-MADR-…` F4–F10 |

#### Grounding added in record pass 2 (2026-12-15, at `f7aa23c`)

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| The fleet move | Done. 0048's MADR is `accepted` and its PLAN `implemented` (2026-12-15). The annotated tag `fleet/v0.2.0` peels to `f26781a`, and is the only `fleet/*` tag here. `fleet/` holds `diagnostics`, `orchestrator`, `recall`, `stdio`, `doc.go`, `CHANGELOG.md`, `go.mod`, `go.sum`: no `hfsc/` and no `internal/`. go-mcp-lib removed its own `fleet/` in `23c8bca` | 0048 frontmatter; 0048-PLAN frontmatter; `git rev-parse fleet/v0.2.0^{commit}`; `git tag --list 'fleet/*'` |
| `fleet/go.mod` | `module github.com/maccavelli/mcp-server-magictools/fleet`; `go 1.27.5`; the only direct requirement is `github.com/maccavelli/go-mcp-lib v0.1.0`, with no `replace`. `golang.org/x/sys v0.41.0`, `golang.org/x/sync v0.20.0`, `github.com/google/jsonschema-go v0.4.3` and `go-sdk v1.8.0` are `// indirect`; `go-winio` and `golang.org/x/image` are absent. The root has `go-winio v0.6.2`, `x/sync v0.25.0`, `x/sys v0.50.0` | `fleet/go.mod:1,3,5,8-18`; root `go.mod:6,29,30` |
| The boundary check | `scripts/fleet_boundary_check.py` runs 12 cases in CI step "Fleet boundary check". It binds the fleet module's requirements only through `requires-core-tag` (go-mcp-lib once, at a released `vX.Y.Z`) and `no-replace`; it has **no allowlist of other requirements**. `no-host-import` refuses any root-module package, `no-direct-go-sdk` any direct go-sdk import under three GOOS with the tags `magictoolstestseam`, `debuglive` and `launchdlive`, and any `//go:build` tag outside that set, the GOOS and GOARCH names, and `unix`. `root-not-requiring-fleet` (B3) fails if the root names the fleet module, until the S4 record amends it | `scripts/fleet_boundary_check.py:8-23,139-157,171-194,273-336`; `.github/workflows/ci.yml:162`; 0048 section 3, rows B1 to B5 |
| Fleet CI and Makefile legs | Fleet steps run `./...` in `fleet/` inside the existing jobs, with no new job or setup-go step: `go` job steps at `ci.yml:84,106,112`, `go-native` at `:292,298,304`, `release` govulncheck at `:421`; `Makefile` fleet lines `:65` (test), `:69` (race), `:73`, `:77`, `:86`. `scripts/fleet_consumer_smoke.py` imports exactly four packages (`PACKAGES`, `:40`) | 0048 G9, G18, G20 |
| The fleet CHANGELOG | One entry, `v0.2.0`; "Each tag `fleet/vX.Y.Z` has an entry here". 0048 AF7: the next `fleet/v*` tag is cut by the record that next changes the module (0044 or 0046), whose entry may mention the comment fixes of AF5 and AF6. `changelog-source` requires the phrase "moved from go-mcp-lib's fleet module at commit" exactly once in the file | `fleet/CHANGELOG.md:3-4,6-10`; 0048 AF7; `fleet_boundary_check.py:371-392` |
| go-mcp-lib core API at `v0.1.0` | Present at `v0.1.0`: `AddResourceTemplate` (`mcp/resources.go:187`), `ErrorResult` (`mcp/results.go:35`), `ServerSession.NotifyProgress` (`mcp/session.go:32`), `ClientSession.CallToolWithParams`, and `protocol.ContentBlockFromImageContent`, `ContentBlockFromAudioContent` and `ContentBlockFromResourceLink` (`protocol/owned.go:857,873,889`; `owned.go` unchanged since `v0.1.0`). Absent at `v0.1.0`, present at `23c8bca`: `ImageResult`, `ResourceLinkResult` (`mcp/results.go:45,57`). No `AudioResult` exists at any revision. A tool handler gets `Params` as an "independently decoded parameter snapshot" | `git -C <go-mcp-lib> grep … v0.1.0`; `git diff v0.1.0 23c8bca -- mcp protocol`; `mcp/request.go:12-15` |
| Tier-1 gate | `interceptTier1Native` runs only when `proxyIsRingBufferTarget(urn)` matches the configured `ringBufferTargets` (no default is set in `internal/config`), the tool is not in the squeeze-bypass list and does not own its presentation. Every other oversize text block is centre-truncated to 24,000 bytes by `applyResponseByteCap` | `proxy_handlers.go:430`; `proxy_pipeline_helpers.go:95-102`; `internal/config/config.go:299,462`; `proxy_postprocess_helpers.go:185-199` |
| Second structured diversion | For a presentation-owned tool, structured content over 24,000 bytes is cached in the raw store, `StructuredContent` set to nil, and a `[Full raw output available: mcp://magictools/raw/<id>]` text block appended | `internal/handler/proxy_service.go:468-477` |
| Legacy loose ends | `StartCleanupSweep` is called only by a test, so the 10-minute `.part` sweep never runs and finalized files are never removed. `HFSCReassemblyFails` and `HFSCSweptStale` have no writer; only `registry.go:88,146,185` write the other two counters. `orphan_stream_ttl_minutes` (`Intelligence.OrphanStreamTTL`) is written by the wizard, the patcher and the template but drives no sweep. Config decoding is not strict (no `KnownFields`, `ErrorUnused` or `DisallowUnknownFields` in `internal/config` or `cmd`) | `internal/hfsc/registry.go:238`; `registry_test.go:206`; `internal/telemetry/optimization_metrics.go:12-15`; `internal/config/config.go:275,789-790`; `templates.go:301`; `patch.go:75`; `cmd/mcp-server-magictools/config.go:557-571,631` |
| LLM trace on the HFSC prefix | `HFSC_LLM_TRACE\|` log notifications are LLM-usage telemetry, not content transfer: `handleLLMTrace`, a 50-entry ring, and `hfsc_trace` documents (`HFSCTraceDocument`, `FlushHFSCTrace`, a Bleve mapping). 0046 retires the receiver at S4 (its rows O3, O7) | `internal/client/lifecycle.go:297-298,821-854`; `manager.go:44,82,114`; `internal/db/index.go:146-159,520`; `historical.go:86` |
| Dashboard HFSC cards | Cards "CSSA & HFSC Backplane", "HFSC Fragmenter Sat" and tab 3's "HFSC Fragmenter" read the snapshot keys `hfsc_success`, `hfsc_fail`, `hfsc_swept`, `hfsc_active`, `hfsc_saturation_pct`, fed only by the legacy registry | `cmd/mcp-server-magictools/dashboard_views_ext.go:14-35,63-65,127,147,340,360`; `dashboard_views_mid.go:27-32`; `internal/client/snapshot_helpers.go:95-98,273-281` |
| 0050-REPORT | `status: complete`, a report that decides nothing. Its option (b) keeps tab 3's Squeeze/HFSC/CSSA cards; it keeps `hfsc_trace` and would narrow `pruneSyntheticDocs` to it; it deletes `pipeline_session_store_test.go` and `execute_pipeline_contract_test.go` (two of the three `magictoolstestseam` go-sdk files named in More Information) and keeps the tag; it edits `main.go:77,462,1581-1635`; it takes the native tools from 18 to 14 | 0050-REPORT sections 2, 3, 4.6, 4.7, 6, 8 |
| go-sdk direct importers | 38 production and 54 test files, none under `fleet/` | files naming `"github.com/modelcontextprotocol/go-sdk` in the tree at `f7aa23c`, split by `_test.go` |

### What the redesign must fix

0039 F1–F9 established these by source reading:

* There is no typed protocol, admission, acknowledgement, or authorization.
* Registration races the first chunk.
* Replay appends.
* A failed finalize loses state.
* Untrusted identifiers become paths.
* There is no durable receipt, no running reaper, and no expiry of finalized files.
* A sender copy finalizes a truncated prefix.
* The result is a host-local `file://` path.
* The resource store is text-only.
* Bulk text is parked in CSSA rings.
* The carrier depends on a logging channel the target runtime removed.

## Decision Drivers

* **The owner's request of 2026-12-11.** HFSC goes in `/fleet`, with its API
  surfaced there and adoptable by any server. DuckDuckGo images and video come
  first. Delivery is by standard resource link. The store lives in the OS
  cache directory, with a TTL. Frames adapt to the type and size of the data.
  Contracts are fully defined. The design is idiomatic Go, standards-based,
  extensible, and feature-rich.
* **Small transcripts.** Bytes reach a model only through a link the model
  chooses to follow, or through an explicit export.
* **Byte-exact integrity.** A link exists only after a verified commit of the
  exact size and SHA-256.
* **Bounded everything.** Frames, memory, disk, object counts, concurrency,
  time, and retention all have limits, with per-class pools so that one kind
  of content cannot starve the rest.
* **Runtime independence.** The engine imports no MCP runtime. One adapter
  package binds it to go-mcp-lib.
* **Three operating systems,** qualified on real Windows, macOS, and Linux
  hosts.
* **Standards first.** MCP `2026-07-28`, JSON-RPC 2.0, JSON Schema 2020-12,
  I-JSON (RFC 7493), OCI descriptors, RFC 6838, RFC 9110, RFC 9530, WHATWG MIME
  sniffing, XDG and the OS cache conventions.
* **Idiomatic Go.** `io` interfaces, `context`, `errors.Is` and `errors.As`,
  `fs.FS`, `iter.Seq2`, `os.Root`, `log/slog`, the `http.Server` lifecycle,
  no `init` side effects, and the standard library first.
* **Honest claims.** No exactly-once delivery, zero-copy JSON, power-loss
  durability, throughput, or hostile-local-process protection is claimed
  without qualification.

## Considered Options

* A — Fleet `hfsc` engine: an embeddable content-addressed store with
  resource-link publication, a local JSON-RPC broker over Unix-domain sockets
  (named pipes on Windows)
  with per-call grants, and negotiated transfer profiles
* B — 0035 as written: repair the logging tunnel in MagicTools
* C — Custom JSON-RPC methods over each server's existing MCP stdio
* D — Shared-filesystem handoff only
* E — Keep HFSC private to MagicTools, with no fleet API

## Decision Outcome

Chosen option: "A — Fleet `hfsc` engine", because it is the only option that:

* survives the go-mcp-lib migration (FA13 and FA14 forbid B's carrier);
* gives every fleet server one embeddable store and adapter (the owner's
  request; E contradicts it);
* delivers only standard links into the transcript;
* bounds every resource;
* keeps a byte-efficient same-host path for video inside an authorized
  protocol (D has no admission or authorization; C couples bulk bytes to the
  MCP pipe).

The specification follows. Its section numbers are cited by the state table and
by the PLAN. Appendix A, the normative contract tables, is part of the decision.

### 1. Scope and threat model

**In scope.** The engine, store, retention, and quotas. The wire protocol and
its profiles. The broker and producer client. Authorization by per-call
grant. MCP publication: links, resources, parts, and tools. Media validation
and derivations. A safe HTTP source. Observability hooks. MagicTools as broker
(including the Tier-1 replacement and legacy retirement). The adoption
contract for DuckDuckGo and for other servers.

**Out of scope.**

* WAN and cross-host transfer; a peer mesh; atomic commits across processes.
* General filesystem access; archive extraction.
* Video transcoding inside the engine (it is an extension point; see 11).
* Retiring `auditFanoutArtifact` (0039 F8 recommends a separate record).
* The `mcp://magictools/raw/{id}` store, beyond the Tier-1 replacement in 14.
* The MCP tasks extension and asynchronous "pending" publications (row M13).

**Threat model.**

* Every producer, broker, and store on a host runs as **the same user**, and
  same-user processes are trusted. That user can read and change the store
  directly. Grants protect against:
  * confused deputies;
  * a model- or caller-supplied steering of where content goes;
  * accidental cross-server use.

  They do **not** protect against a hostile process of the same user. Bytes
  are integrity-checked when committed and when read (part digests, 4), which
  detects accidental corruption, not deliberate tampering.
* **What the handshake buys** (crypto review C8). The handshake authenticates
  the two endpoints and never discloses the grant secret to the socket. A
  stale or misdirected endpoint, or an impostor listener on the path,
  therefore obtains nothing usable. It does **not** authenticate or encrypt
  the byte stream after authentication. A same-user process that can listen
  on or relay the endpoint path, or read the stdio pipe, process memory or
  logs, can act with the grant. That is the stated trust boundary, and
  `hfsc/1` authentication is valid only over a same-host transport that cannot
  be reached remotely (7).
* **Model-visible text** is treated as untrusted input to a model. This covers
  `name`, `title`, and `description` in links. Origin-controlled strings are
  sanitized and bounded (Appendix A.1). Generated text never quotes origin
  data beyond the sanitized display name.

### 2. Module, packages, and dependency rules

HFSC lives in the nested module
`github.com/maccavelli/mcp-server-magictools/fleet` (0043-REPORT D1, option N1),
in this repository's `fleet/` directory ~~once the move (section 15,
"Prerequisites") is done. No HFSC work happens in go-mcp-lib's `fleet`
directory,~~ and this repository does not edit go-mcp-lib (0043-REPORT D7
item 10).

*Record pass 2, 2026-12-15 (row F1):* the move is done. 0048 relocated the
module (row M1 there), published it as `fleet/v0.2.0`, and go-mcp-lib removed
its own `fleet/` (`23c8bca`), so there is no other `fleet` directory to keep
work out of. HFSC is new packages beside the four moved ones (`diagnostics`,
`orchestrator`, `recall`, `stdio`), which it does not change except where a
row names it. Only MagicTools' own wiring (P6) sits outside `fleet/`:

```text
fleet/
  hfsc/                 engine: Store, Upload, Object, Descriptor, Policy, Validator/Deriver interfaces, errors
    wire/               JSON-RPC DTOs, error catalog, embedded JSON Schemas
    broker/             server: serves a Store over local sockets (http.Server-style lifecycle)
    remote/             client: hfsc.Ingester/Opener backed by a broker connection
    media/              implements hfsc.Validator and hfsc.Deriver: sniffing, image/video/audio probes, image views
    httpsrc/            SSRF-safe streaming HTTP source with resume and digest checks
    hfscmcp/            go-mcp-lib adapter: links, resource templates, tools, grant extraction, Deliver
    hfsctest/           test kit: fake broker, fault readers, wire fixtures (like net/http/httptest)
  internal/ipc/         Unix-socket and named-pipe listener and dialer, peer checks, pre-auth admission (shared with CSSA)
  internal/frame/       4-byte big-endian length-prefixed JSON-RPC frame codec, per-listener ceilings (shared with CSSA)
  internal/handshake/   A.6 mutual-HMAC handshake, parameterised per protocol (shared with CSSA)
```

The three `internal/` packages are built first, in phase PS (15), with HFSC's
parameters and the A.6 vectors V1 and V2 (owner ruling, 2026-12-13, row P9).
CSSA uses them under
[0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
with its own settings (7).

Rules (gate test L3):

* **No import cycle.** `hfsc` declares the small interfaces `Validator` and
  `Deriver` (3). `media` imports `hfsc` and implements them, and `hfsc` never
  imports `media`. The host wires them through `hfsc.Options`;
  `media.Default()` returns both.
* **Runtime isolation, scoped to `fleet/hfsc/...` and
  `fleet/internal/{ipc,frame,handshake}`.** Only `hfscmcp` imports go-mcp-lib (*record pass 26, 2026-12-22, row G62:* and the `_test.go` files of `hfsctest`, never its package code). No package in that scope imports
  go-sdk, mcplib, or `github.com/maccavelli/mcp-server-magictools/internal/...`.
  The compiler does not stop the last of these (0043-REPORT E5b).
  *Record pass 2:* two of these already fail CI for the whole fleet module,
  from 0048's boundary check: a root-module import (`no-host-import`, B2)
  and a direct go-sdk import, build-tagged files included (`no-direct-go-sdk`,
  B5). L3 keeps the rest: import cycles, the runtime import outside
  `hfscmcp`, mcplib, and unnamed dependencies.
* **No new build tag** (*record pass 2*, row F3). `no-direct-go-sdk` refuses a
  `//go:build` tag under `fleet/` outside `magictoolstestseam`, `debuglive`,
  `launchdlive`, the GOOS and GOARCH names and `unix`. HFSC's native tests
  (S2, S5, S14, L5, L6, A18, T13) select their platform by file suffix and
  skip at run time when their host precondition is missing; none adds a tag.
* **No go-sdk adapter in fleet, and no interim binding.** MagicTools' HFSC
  surface lands with S4 (row P12), so it binds through go-mcp-lib only, and
  no interim go-sdk binding is built (0043-REPORT D3 allowed one).
* **Direct dependencies, named here; any other needs an amendment:**
  * the standard library;
  * `github.com/maccavelli/go-mcp-lib`, at a tag newer than `v0.1.0`
    (0043 S2), in `hfscmcp` only (*record pass 2:* which core tag P5 needs,
    and in what order, ~~is row F7, **open**~~ is row F7; `fleet/go.mod`
    requires it at a released tag with no `replace` either way, 0048 B1;
    *record pass 3, 2026-12-15:* ruled, core `v0.2.0`, cut by go-mcp-lib's
    own record before P5 and a hard prerequisite of it, row F7);
  * `golang.org/x/sys`, for file locks and peer credentials (`hfsc`,
    `internal/ipc`);
  * `github.com/Microsoft/go-winio`, for Windows named pipes. It is used only
    in `internal/ipc`, in files built only for Windows. It is pure Go, and it
    is ~~already a root-module dependency~~ a root-module requirement
    (`go.mod:6`), not a fleet one (*record pass 2*);
  * `golang.org/x/image`, for `webp` and `draw` (`media` only);
  * `golang.org/x/sync`, for `singleflight` (`hfsc`, at ingest; see 12);
  * *record pass 4, 2026-12-15 (row G1; owner ruling "Name x/text
    (Recommended)"):* `golang.org/x/text`, for `golang.org/x/text/unicode/norm`
    only, in `hfsc` only, to NFC-normalize display names derived from the
    origin (`norm.NFC.String`) and to check names the host supplies
    (`norm.NFC.IsNormalString`) (A.1, row X10). It is a direct requirement of
    `fleet/go.mod` from P1, at the root module's version (`v0.44.0`, root
    `go.mod:32`, at `36010d3`), never above it; `fleet/go.mod:17` lists it
    today as `v0.14.0 // indirect`;
  * `github.com/google/jsonschema-go`, in the schema generator and golden
    test only. Patterns and bounds that it cannot infer from tags are
    post-processed from Appendix A; that step is checked in P0.

  *Record pass 2, 2026-12-15 (row F2).* These are requirements of the nested
  module's own `fleet/go.mod`, which today requires go-mcp-lib alone and
  lists `x/sys v0.41.0`, `x/sync v0.20.0` and `jsonschema-go v0.4.3` only as
  `// indirect`, with no `go-winio` or `x/image`. Each becomes a direct
  requirement in the phase whose package first imports it (`x/sys` and
  `go-winio` in PS, `x/sync` in P1, `x/image` in P4, `jsonschema-go` in P2),
  with `go mod tidy` in `fleet/` and its `fleet/go.sum` lines in the same
  change. Versions: `x/sys`, `x/sync` and `go-winio` at the root module's
  version at that phase (`v0.50.0`, `v0.25.0`, `v0.6.2` at `f7aa23c`), never
  above it, so the root's later requirement on fleet (F5) raises none of
  them; `x/image` at its latest release at P4, recorded in the phase entry;
  `jsonschema-go` at the version tidy selects. This record is the one the
  repository's "Dependencies" rule requires to name them. 0048's sentence
  "any other module or version change needs an amendment" (its section 1)
  governs the move's own `go.mod`; 0048's binding rules still hold here:
  go-mcp-lib once at a released tag (`requires-core-tag`), no `replace`
  (`no-replace`), no `go.work` (`no-go-work`, G17). `fleet_boundary_check.py`
  has no allowlist of other requirements, so it admits these without a
  change; the allowlist that refuses an unnamed one is L3's.
  *Record pass 4, 2026-12-15 (row G1):* `x/text` joins this list, a direct
  requirement in P1 at the root's version, never above it, like `x/sys`,
  `x/sync` and `go-winio`; L3's allowlist names it for `hfsc` only, and
  `TestRequirementsNotAboveRoot` (F2) covers it.
  *Record pass 8, 2026-12-19 (rows G11 to G13; owner rulings "actually do
  both, tag v0.6.4 in both the root and /fleet" and "Match root at
  v0.25.0"):* `go-winio` is at `v0.6.4` in both modules, not `v0.6.2`,
  because v0.6.2's listener `Close` can hang with an `Accept` in flight
  (G11, G12). go-winio v0.6.4's own `go.mod` requires `x/sync v0.23.0`, so
  PS also raises fleet's `x/sync` from `v0.20.0 // indirect` to the root's
  `v0.25.0`, still `// indirect`. "`x/sync` in P1" above therefore means
  that P1 makes the existing requirement direct, not that P1 adds it. Both
  moves raise requirements the modules already had; neither adds a module.
  *Record pass 24, 2026-12-22 (row G50; owner rulings "for HFSC x/image, i
  want to raise root the the current version, and pin both the root and hfsc
  to it" and "Accept x/mod v0.43.0 too (Recommended)"):* `x/image` lands at
  `v0.49.0`, its latest release, which requires `x/sys v0.51.0` and
  `x/text v0.45.0`. The root module rises to those two, and with them
  `x/mod` to `v0.43.0` (`// indirect`) and `x/tools` to `v0.53.0` in its
  graph; fleet pins the same `x/sys` and `x/text`. "Never above the root's"
  holds because the root moved first, in the same change.
* **No side effects at import.** No `init` work, global state, unowned
  goroutines, or environment reads. The single exception is
  `hfsc.DefaultRoot`, which calls `os.UserCacheDir` and `os.TempDir`, and only
  when the host calls it.
* **Go and JSON v2.** The module's `go` directive is `1.27.5`, as moved:
  ~~go-mcp-lib's `fleet/go.mod:3` already declares it~~ this repository's
  `fleet/go.mod:3` declares it (*record pass 2:* go-mcp-lib's file is gone,
  `23c8bca`), as does this
  repository's root `go.mod:3` (under
  [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md)).
  ~~The move sets it (0043-REPORT D7 item 6, the toolchain line)~~ The move
  set it (0048 row M4), and 0048's boundary case `fleet-go-line` (G21) holds
  it equal to the root's line in CI, with no `toolchain` line
  (*record pass 2*); HFSC needs at
  least go1.27 for `encoding/json/v2`. `encoding/json/v2` requires the default
  `goexperiment.jsonv2`, so a `GOEXPERIMENT=nojsonv2` build is unsupported.
  This is documented.
* **The root module's requirement on fleet** (row L8). Today the root module
  does not require the fleet module, and the move's boundary test asserts that
  it does not "until an adoption record says so" (0043-REPORT, "New boundary
  test", assertion 3). **The requirement lands in the same change as 0043
  S4, MagicTools' runtime migration** (owner ruling, 2026-12-13, row P12).
  Requiring fleet raises the root's go-sdk to v1.8.0 (below), and S4 removes
  go-sdk from the binary, so landing them together means no go-sdk raise
  ever ships on its own and none is qualified separately. P6, the first
  phase in which MagicTools imports `fleet/hfsc` and `fleet/hfsc/broker`,
  therefore lands together with S4. The record that decides S4 owns adding
  `require github.com/maccavelli/mcp-server-magictools/fleet` to the root
  `go.mod` (~~at a tag or through an in-repository `replace`, as the move's own
  record decides~~ *record pass 2:* 0048 did not decide the mechanism; row F5,
  ~~**open**~~ *record pass 3:* ruled 2026-12-15, a root-only `replace` with a
  tag gate at release) and amending ~~assertion 3~~ 0048's boundary case
  `root-not-requiring-fleet` (B3); P6 checks it. 0046's MagicTools
  steps that import fleet follow the same rule.

  *Record pass 3, 2026-12-15 (rows F5, K1).* The owner ruled "Root replace +
  tag gate (Recommended)". The root `go.mod` carries
  `replace github.com/maccavelli/mcp-server-magictools/fleet => ./fleet`,
  and its `require` names a published `fleet/vX.Y.Z` tag. A release check
  fails unless that tag's `fleet/` tree equals `fleet/` at the release
  commit. Both land in the one S4 change of row K1, which also amends 0048's
  boundary case B3 (`root-not-requiring-fleet`) into this rule and adds the
  release check: that amendment is the S4 change's job, and this record does
  not edit 0048. The `go mod graph` record below is taken with the `replace`
  in place.

  *Record pass 2, 2026-12-15 (row F5).* 0048 fixed only the fleet side: no
  `replace` in `fleet/go.mod` (B1), no `go.work` and `GOWORK=off` on every
  fleet command (G17), and the root requirement deferred to the S4 record
  (its section 1). The root-side mechanism, a published `fleet/v*` tag, a
  root-only in-repository `replace`, or a pseudo-version, is a real choice
  with different release costs; row F5 puts it to the owner with three
  options. Whichever is ruled, the S4 record applies it and amends B3 to
  assert it, and the `go mod graph` record below is taken at it. *(Record
  pass 3: ruled; see the note above.)*
  What the requirement brings
  into the root module's graph:
  * the fleet module's direct dependencies named above. `go-winio`, `x/sys`
    and `x/sync` are already root requirements (`go.mod:6,29,30`), and F2
    keeps fleet's versions of them at or below the root's;
    `golang.org/x/image` is new to the root graph;
  * go-mcp-lib core at the tag fleet requires (0043-REPORT S2; *record
    pass 2:* row F7), with its own
    requirements. At go-mcp-lib `8df5892` its `go.mod` requires
    `github.com/modelcontextprotocol/go-sdk v1.8.0`, above the root's
    `v1.6.1` (`go.mod:20`), so minimum version selection would raise the
    root's go-sdk if go-sdk were still in the binary; S4 removes it in the
    same change (row P12). `github.com/santhosh-tekuri/jsonschema/v6` is new to the
    root graph (the root requires `v5`, `go.mod:23`);
    `github.com/google/jsonschema-go` and `github.com/yosida95/uritemplate/v3`
    are already indirect root requirements (`go.mod:82,115`).

  P6 records `go mod graph` before and after, at the chosen tag, and any
  module or version change not listed here needs an amendment before it
  lands.

  **Amended 2026-12-13 (go-sdk premise; More Information).** "S4 removes
  go-sdk from the binary" and "if go-sdk were still in the binary" above rest
  on a premise the owner has corrected. S4 removes MagicTools' *direct* go-sdk
  imports; go-sdk stays in the binary through go-mcp-lib, which keeps it
  permanently. At S4 the root's go-sdk therefore moves to the version
  go-mcp-lib's tag requires (v1.8.0 at `8df5892`), as `// indirect`, and the
  S4 record qualifies it with the rest of the runtime migration. It still
  never ships on its own before S4. The gate is P12's, as amended.

### 3. Go API

These names, shapes, and semantics are normative. The PLAN may add unexported
helpers and documented optional fields, but not change these without an
amendment.

```go
package hfsc

// Store is a content-addressed, TTL-bounded object store with publications.
// Safe for concurrent use. Create one with New.
type Store struct{ /* unexported */ }

// New validates opts, resolves and locks this instance's directory, recovers
// state, and returns a ready Store. It starts no goroutine.
func New(ctx context.Context, opts Options) (*Store, error)

// DefaultRoot returns <os.UserCacheDir()>/<namespace>/hfsc, falling back as in 4.
// It is the only function in the module that reads the environment.
func DefaultRoot(namespace string) (root string, d Durability, err error)

// Run sweeps until ctx ends or Close is called. A second concurrent Run
// returns ErrRunning. Without Run, operations still sweep lazily (5).
func (s *Store) Run(ctx context.Context) error

// Shutdown stops accepting work, aborts uncommitted uploads, waits for read
// leases until ctx is done, then releases the instance lock (net/http.Server idiom).
func (s *Store) Shutdown(ctx context.Context) error

// Close is Shutdown with an already-expired context. It implements io.Closer,
// is safe to call more than once, and returns nil after the first call.
func (s *Store) Close() error

// Ingester is what a producer needs. *Store and *remote.Client implement it.
type Ingester interface {
    Create(ctx context.Context, spec IngestSpec) (Upload, error)
    // Record pass 10, 2026-12-20: Ingest reads r to EOF and never closes it;
    // a spec with a SourceKey is refused (a shared transfer needs IngestFrom).
    Ingest(ctx context.Context, r io.Reader, spec IngestSpec) (*Receipt, error)
    // Record pass 10, 2026-12-20: IngestFrom opens the source itself, owns the
    // reader and closes it; a SourceKey shares one transfer (12, rows N5, N8).
    IngestFrom(ctx context.Context, open Source, spec IngestSpec) (*Receipt, error)
    Status(ctx context.Context, op OperationKey) (*Status, error) // resolves ErrUncertain
}

// Source opens the bytes of one ingest (record pass 10, 2026-12-20). A
// transfer calls it at most once, reads the reader through ContextReader
// under the transfer's context, and closes it before the transfer ends. A
// shared transfer calls only the Source of the waiter that started it, under
// the flight's context.
type Source func(ctx context.Context) (io.ReadCloser, error)

// Opener is what a reader needs. *Store and *remote.Client implement it.
type Opener interface {
    Stat(ctx context.Context, id PublicationID) (Descriptor, error)
    Open(ctx context.Context, id PublicationID) (Object, error)
}

// Upload implements io.Writer and io.ReaderFrom, so io.Copy needs no extra buffer.
// Close without a successful Commit aborts; Close after Commit is a no-op.
type Upload interface {
    io.Writer
    io.ReaderFrom
    Commit(ctx context.Context) (*Receipt, error)
    Abort(ctx context.Context) error // never deletes a committed object
    Close() error                    // abort-if-uncommitted; idempotent
}

// Object is a leased, immutable read handle. Reads verify the per-part digests
// recorded at commit; a mismatch returns ErrIntegrity. Close releases the lease.
type Object interface {
    io.Reader
    io.ReaderAt
    io.Seeker
    io.WriterTo
    io.Closer
    Descriptor() Descriptor
}

// Validator inspects a bounded head of the content and returns the effective
// media type and extra descriptor fields (dimensions, duration, pages).
// Record pass 22, 2026-12-22: SUPERSEDED; head becomes staged io.ReaderAt
// over the whole staged object (the amendment below, row G45).
type Validator interface {
    Validate(ctx context.Context, p Policy, declared string, head []byte, size int64) (Probe, error)
}

// Deriver produces a new object from an existing one (views, keyframes, pages).
type Deriver interface {
    Presets(class MediaClass) []string
    Derive(ctx context.Context, src Object, preset string) (io.ReadCloser, IngestSpec, error)
}

func (s *Store) Publish(ctx context.Context, d Digest, spec PublishSpec) (Publication, error)
func (s *Store) Revoke(ctx context.Context, id PublicationID) error
func (s *Store) Extend(ctx context.Context, id PublicationID, until time.Time) (Publication, error) // bounded by MaxTTL; never shortens
func (s *Store) All(ctx context.Context) iter.Seq2[Publication, error] // in-process admin view, every audience, snapshot order
func (s *Store) FS() fs.FS                                             // read-only view keyed by PublicationID (4)
func (s *Store) Usage() Usage

// ContextReader closes rc when ctx ends, so a blocked Read returns.
// Ingest never closes the reader it is given; sources that can block must be
// wrapped with this (httpsrc bodies already are). IngestFrom wraps the reader
// its Source returns itself (record pass 10).
func ContextReader(ctx context.Context, rc io.ReadCloser) io.ReadCloser
```

*Amendment 2026-12-20, record pass 10 (owner ruling on the PLAN's Phase P1 code review, finding I3, verbatim: "Source
factory with a SourceKey (Recommended)"; the option: "Ingest with a SourceKey takes a function that opens the source,
so the flight owns the reader it reads. No hidden lifetime rule for callers; a section 3 amendment and an API change
before P2."):* ~~a spec with a `SourceKey` passed to `Ingest` with the caller's own reader shares one transfer~~. Under
that contract the shared transfer kept reading the first waiter's reader after that waiter's `Ingest` had returned, so a
caller that closed its reader on return (`defer resp.Body.Close()`), or wrapped it in `ContextReader(callerCtx)` as
section 12 prescribes, failed every other waiter: row N5's failure. Now a single-flight ingest is
`IngestFrom(ctx, open, spec)` with a `SourceKey`: the flight calls the starting waiter's `open` under the flight's own
context, reads through `ContextReader`, and closes the reader before the transfer ends; the other waiters' `open` is
never called. `Ingest` refuses a `SourceKey` with the invalid-argument error, before any byte. `IngestFrom` without a
`SourceKey` is an ordinary ingest that owns and closes its source. `Ingester` gains `IngestFrom`, so P3's
`remote.Client` implements it (open, stream, close). Row N8.

`OperationKey`, `PublicationID`, `UploadID`, `Digest`, `MediaClass`,
`IngestSpec`, `PublishSpec`, `Descriptor`, `Probe`, `Publication`, `Receipt`,
`Status`, `Policy`, `Quota`, `Usage`, `Event`, and `Options` are specified
field by field in Appendix A.2. Notable rules:

* `IngestSpec.Size` is a declared size, where **0 means unknown**. Zero-byte
  objects ingest with an unknown size, and the counted length decides.
* `Receipt` carries the **broker-issued** `URI` and `ReadMax` (10). A
  producer never builds its own link for a brokered object.
* `Options.Clock` (a `func() time.Time`, nil meaning `time.Now`) lets tests
  move time backwards and drive socket deadlines, which `synctest` cannot
  (review R39).
* `Options.Observer` is called synchronously and must not block. The engine
  drops events rather than wait on it.

**Errors** follow the standard-library pattern:

* Sentinels: `ErrUnavailable`, `ErrExpired`, `ErrTooLarge`, `ErrQuota`,
  `ErrBusy`, `ErrIntegrity`, `ErrConflict`, `ErrMediaType`, `ErrClosed`,
  `ErrRunning`, `ErrUncertain`, and `ErrNotMedia` (a URL that is not a media
  file, such as a watch page).
* `*Error{Op string; Code Code; Err error}` implements `Unwrap`.
* `Code` maps one-to-one to the wire catalog (8).
* `ErrUnavailable` is uniform for absent, foreign, and unauthorized
  references, so it is not an existence oracle.

*Amendment 2026-12-22, record pass 12 (row G15; owner ruling, verbatim: "Export ErrInvalid (Recommended)"):* the
sentinels also include `ErrInvalid`, an invalid argument: a host-supplied name that is not NFC or breaks A.1, an
operation key, size, digest, annotation or audience that breaks A.1, a `SourceKey` given to `Ingest`, a nil `Source`,
an unusable root or part size. Every such refusal of the engine wraps `ErrInvalid` (it was the unexported `errInvalid`,
`fleet/hfsc/name.go:14` at `c43562c`), so a caller matches it with `errors.Is`. It has no catalog code: `wire.FromError`
returns false for it, and the P3 broker answers a request whose engine call fails with it with JSON-RPC `-32602`.

*Amendment 2026-12-22, record pass 13 (rows G18 and G19; owner rulings, verbatim: "Export Store.RunDir()
(Recommended)" and "Engine spool API (Recommended)"):* the engine gains two exported names, so the broker can bind
where the janitor looks and serve the spool profile of 7 without any file operation outside the instance's `os.Root`:

```go
// RunDir returns the absolute path of this instance's run/ directory, created
// 0700 by New, where a broker puts broker.sock and endpoint (4, 7, row S14).
// It is the only path of the instance directory the engine exports.
func (s *Store) RunDir() string

// CreateSpool admits an upload as Create does, reserving twice its size in
// the staging pool, and creates its staging file, inside the instance's
// os.Root, O_CREATE|O_EXCL|O_RDWR with mode 0600, keeping that descriptor
// (7, the spool profile; rows T2, T3, T14, T18).
func (s *Store) CreateSpool(ctx context.Context, spec IngestSpec) (Spool, error)

// Spool is an upload whose bytes a producer writes to a file the engine
// created. Commit copies from the engine's own descriptor, never re-opening
// the path. Close without a successful Commit aborts.
type Spool interface {
    Path() string // absolute; inside the instance directory
    Commit(ctx context.Context, size int64, digest Digest) (*Receipt, error)
    Abort(ctx context.Context) error
    Close() error
}
```

`CreateSpool` reserves twice the size (the declared size, or the class `MaxSize` when it is unknown), because staging
and object coexist during the copy (T14); every other admission rule is `Create`'s. `Commit` reads the spool file
through its own descriptor from offset 0 to its end and writes those bytes through the upload's counting, hashing and
part-digest path into the ordinary staging file, then runs the commit protocol of 4; the counted size must equal `size`
(else `state_conflict`) and the SHA-256 must equal `digest` (else `integrity_failure`). The spool descriptor is closed
and the spool file removed once the copy is done, and the doubled reservation is released at step 6. `Abort` and `Close`
close the descriptor, remove the file and release the reservation. Only the broker hands `Path()` to anyone (7).

*Amendment 2026-12-22, record pass 16 (rows G29 and G30; owner ruling, verbatim: "Pass 5: all five (Recommended)"):*
`Commit`'s copy checks its context before each read; a context ended during the copy aborts the upload and `Commit`
returns the context's error, and once the copy is done the commit protocol runs as one unit (T17). A spool file whose
remove fails for any reason but absence (on Windows, a producer still holding it without `FILE_SHARE_DELETE`) is kept,
counted in the staging pool at its size, and removed by a later sweep, or by `New`'s recovery after a restart.

*Amendment 2026-12-22, record pass 15 (row G23; owner ruling, verbatim: "Broker reads the Store's policies
(Recommended)"):* `Options.Policies` are overrides that the engine lays over `DefaultPolicies()` (Appendix A.2), but
the P3 broker took its own `Options.Policies` as the whole set, so a host that passed it the Store's one override lost
every other class (the PLAN's Phase P3, pass 3). The engine now exports the merged set, and the broker reads it from
the Store it serves; `broker.Options` has no `Policies` field:

```go
// Policies returns the policy set this Store enforces: DefaultPolicies()
// with Options.Policies laid over it, one entry per class, in the class order
// of DefaultPolicies(). The slice and each AllowTypes are copies.
func (s *Store) Policies() []Policy
```

*Amendment 2026-12-22, record pass 22 (rows G45, G46 and G47; owner ruling on the P4 record review, verbatim: "Accept
all eight (Recommended)"):* three changes P4 needs, found by that review at `7055a84` and re-read at `8b7b590`.

1. **The validator sees the whole staged object.** Section 11's text and JSON rows check "the whole object at commit",
   but `Validate` received only the first 4,096 bytes (`headBytes`, `fleet/hfsc/policy.go:24`; `upload.go:453-458`,
   `:662`). ~~`Validate(ctx context.Context, p Policy, declared string, head []byte, size int64) (Probe, error)`~~
   becomes the signature below. The engine passes a reader over the staging file's bytes `[0, size)`, after the last
   write and before step 4's link. Any validator error still maps to `media_type`, except one that wraps `ErrNotMedia`,
   which maps to `CodeNotMedia` (`not_media`) with `ErrNotMedia`. Before this pass every error became `CodeMediaType`
   (`upload.go:664`). Row G45.
2. **Derivation has an owner.** `Options.Derivers` (`types.go:232`) was accepted and never read: `newStore` keeps the
   validator only (`store.go:134`). Section 5's "Derivations: 1 at a time" and section 11's cache had no code behind
   them. `(*Store).Derive` owns them. Row G46.
3. **Origin names are exported.** `httpsrc` names an object from its URL or `Content-Disposition`. The sanitizer of
   X10 and G1 was the unexported `nameFromOrigin` (`name.go:74`). It is exported unchanged as `NameFromOrigin`, and
   its one caller (`store.go:643`) uses the new name. Row G47.

```go
// Validator inspects the staged content and returns the effective media type
// and extra descriptor fields. staged reads the bytes being committed,
// [0, size); it is valid only during the call. An error wrapping ErrNotMedia
// is reported as not_media; any other error as media_type (rows X2, G45).
type Validator interface {
    Validate(ctx context.Context, p Policy, declared string, staged io.ReaderAt, size int64) (Probe, error)
}

// Derive makes the view preset of the publication id through the first
// Options.Derivers entry whose Presets(class) lists preset, and publishes it
// under spec with DerivedFrom set to the source's digest. A view already made
// for (source digest, preset) is published again without deriving. One
// derivation runs per Store at a time; another gets ErrBusy (section 5). The
// view's bytes are charged to the source's class pool (section 11). An
// unknown preset is ErrInvalid; a view over the pixel bound is ErrTooLarge
// (rows X7, X9, G46).
func (s *Store) Derive(ctx context.Context, id PublicationID, preset string, spec PublishSpec) (Publication, error)

// NameFromOrigin derives a display name from an origin-controlled string (a
// URL path or a Content-Disposition file name): the final path segment,
// NFC-normalized, then sanitized per Appendix A.1; an empty result becomes
// <class>.<ext> (rows X10, G1, G47).
func NameFromOrigin(raw string, class MediaClass, mediaType string) string
```

### 4. Storage

**Root resolution** (`DefaultRoot`, called by the host):

1. `filepath.Join(os.UserCacheDir(), namespace, "hfsc")`:
   * macOS: `~/Library/Caches/<namespace>/hfsc`;
   * Linux: `$XDG_CACHE_HOME/<namespace>/hfsc`, or
     `~/.cache/<namespace>/hfsc`;
   * Windows: `%LocalAppData%\<namespace>\hfsc`.
2. If `os.UserCacheDir` fails: `~/.cache/<namespace>/hfsc`, as MagicTools'
   `DefaultCacheDir` does.
3. If the home directory is also unknown:
   `os.TempDir()/<namespace>-<userTag>/hfsc`, where `userTag` is the first 12
   hex characters of SHA-256 of `os/user.Current().Uid`. That is a numeric uid
   on Unix and a SID on Windows. Durability is then `ephemeral`.

If the resolved directory exists but is not writable, the next fallback is
used, and the first one that passes a write probe wins (row S9).
`Options.Root` overrides all of this. `namespace` matches
`^[a-z0-9][a-z0-9-]{0,62}$`: MagicTools uses `mcp-server-magictools`, and
DuckDuckGo `mcp-server-duckduckgo`.

**Instances.** A host may run several processes of one server: MagicTools'
primary and secondaries (defined in 14; each opens its own `Store`, and only
the primary serves it through a broker), or one DuckDuckGo per harness. Each
`Store` therefore owns one **instance directory**, and the namespace root
holds many:

```text
<root>/                       namespace root, 0700
  VERSION                     layout version "1"; New refuses a newer or unknown version
  janitor.lock                held briefly by whichever instance reclaims dead instances
  instances/<instance-id>/    instance-id = 32 hex, crypto/rand, new per New()
    LOCK                      exclusive advisory lock held for the Store's life (x/sys flock / LockFileEx)
    staging/<upload-id>.part  exclusive create (O_EXCL), 0600
    objects/sha256/ab/<64hex>       immutable bytes; 0400 on Unix (Windows: read-only attribute cleared before removal)
    objects/sha256/ab/<64hex>.parts part digests at the resource part size (10), written at commit
    pubs/<publication-id>.json      publication record, atomic write
    journal/<operation-key>.json    COMMITTING and terminal records, atomic write
    run/broker.sock           broker endpoint on Linux and macOS when this instance is served and the path fits (7); Windows uses a named pipe, not a file
    run/endpoint              absolute path of the temp-fallback socket directory, when 7's fallback is used; atomic write, 0600
```

* A link resolves only through the process that issued it, which is already
  true of any MCP resource. Deduplication is per instance.
* An instance whose `LOCK` is free is **dead**, for example after a crash.
  Any live instance's janitor (holding `janitor.lock`) removes a dead instance
  directory once it is older than its longest TTL plus 10 minutes, or at once
  if it holds no unexpired publication. A locked instance is never touched,
  and its socket is never unlinked. On Linux and macOS, a stale `run/broker.sock` is removed only
  by the instance that holds that directory's `LOCK` (0039).
* **A dead instance's temp-fallback socket directory** (row S14). Before it
  removes a dead instance directory, the janitor reads that instance's
  `run/endpoint`, if present, through the instance's `os.Root` (a regular
  file of at most 4 KiB). It acts on the recorded path only if it is a direct
  child of `os.TempDir()` whose name matches the fallback pattern in 7, and an
  `Lstat` shows a directory (not a symbolic link) owned by the janitor's own
  UID with mode `0700`. It then removes the `broker.sock` socket in it (after
  an `Lstat` that shows a socket) and the then-empty directory, and nothing
  else. A recorded path that fails any check, or a directory that is not
  empty afterwards, is left in place and counted. A live instance removes its
  own fallback directory at `broker.Server` shutdown.
* The legacy tree `<cache>/mcp-server-magictools/artifacts` (the old
  registry) is not HFSC's. It is removed once, by the phase P6 migration, with
  its size reported (section 14).

**Confinement.**

* Every file operation goes through one `os.Root` on the instance directory.
  The one exception is the temp-fallback socket directory of 7, which lies
  outside it; its creation, its socket and its removal (above) follow the
  `Lstat` owner and mode checks stated there.
* Because `os.Root` follows symbolic links inside the root, every open of a
  staging file, object, record, or socket first `Lstat`s the leaf and refuses
  anything that is not a regular file (or a socket, for `run/`).
* Peer-supplied identifiers are matched against fixed patterns (Appendix A.1)
  before they become path elements.
* Unix permissions are directories `0700` and files `0600`. Windows inherits
  the user-private `%LocalAppData%` ACL, and native tests check that no other
  principal has access.

**Commit protocol** (0039's protocol, with its journal restored):

1. Stop accepting writes. Check the counted size against the declared size,
   and the rolling SHA-256 against the declared digest.
2. Reserve the committed bytes in the class pool (5). The staging reservation
   is held until step 6, so the peak of both is charged.
3. `File.Sync` the staging file and close it. Write and sync
   `journal/<op>.json` with state `committing`, the digest, the size, the
   audience, and the candidate publication ID.
4. Publish without replacing: `Root.Link(staging, object)`. Hard links are
   atomic and fail on an existing target.
   * If the target exists, the object is already present: compare its size
     and its `.parts` digests, then report `Deduplicated`.
   * Where hard links are unsupported, `Root.Rename`, serialized in-process
     per digest.

   Then write `.parts`, set the object read-only, and remove the staging file.
5. Write the publication record, then the journal entry with state
   `committed` and the receipt. Each write is temp, `Sync`, `Rename`, then a
   directory sync on Unix.
6. Release the staging reservation and return the `Receipt`.

**Recovery** at `New` (row S7 covers each crash point):

* A journal entry in state `committing` is completed if its object is present
  and verified, and rolled back otherwise.
* Staging files without a `committing` entry are deleted. **In-progress
  uploads do not survive a restart**; the client sees `ErrUncertain` or
  `ErrUnavailable` and starts a new operation (review R5).
* The index is rebuilt from `pubs/` and `journal/`, bounded by the quotas.
* *Record pass 11, 2026-12-20:* all of this is crash clean-up, not a durability promise (see **Durability** below):
  it keeps the tree consistent for the sweeper and the janitor, and promises no client that a publication committed
  before a restart is readable after it.

~~**Durability.** The `process` class (cache root) guarantees that a committed
object survives a process restart. The `ephemeral` class (temp fallback) does
not. Power-loss behaviour is not claimed until P8 qualifies it per OS.~~

**Durability** (*record pass 11, 2026-12-20; the struck paragraph contradicted the recovery rules above and row S4:
each process owns its own instance directory, so a restart gets a new one*). The `process` class means the store is
under the cache root, out of reach of OS temp cleaners, and lasts as long as the issuing process, up to the
publication's TTL. It promises nothing across a restart: a committed object is not guaranteed to be readable after the
process that committed it has restarted, and no client may rely on it. The `ephemeral` class (temp fallback) makes the
same promise without the cache root's protection: an OS temp cleaner may remove it while the process runs. Recovery at
`New` only cleans up after a crash (it completes or rolls back a commit, deletes orphaned staging, and rebuilds the
index so the tree is consistent); it is not a promise that a recovered object is served. Power-loss behaviour is not
claimed until P8 qualifies it per OS.

**`FS()`.** Names are publication IDs. `Open` acquires a read lease;
`fs.File.Close` releases it. `ReadDir(".")` lists the unexpired publications
as of a snapshot taken at the call. An expired name is `fs.ErrNotExist`.
`fstest.TestFS` runs against a frozen store.

### 5. Retention, quotas, and sweeping

**TTL.**

* Every publication has `ExpiresAt = commit + TTL`. The TTL is the class
  default, clamped to [1 minute, `MaxTTL`]; the default `MaxTTL` is 24 hours.
* Reads never renew it. `Extend` may push it out, never past
  `commit + MaxTTL`, and is a host decision: no tool exposes it by default.
* An expired publication is `ErrUnavailable` to every new `Open`, `Stat`, and
  read.
* A read lease, which lasts at most five minutes and cannot be renewed, lets
  a read already in progress finish (0039 A3). Revoking a publication behaves
  the same: new opens are refused, and live leases run to their end.
* A publication **derived** from another inherits its audience, and expires
  no later than its source. *Record pass 28, 2026-12-23 (row G67):* the source is the
  publication the view was asked for, not the latest publication of the same bytes: the view
  takes that publication's audience, and its `ExpiresAt` and `MaxExpiry` are at most that
  publication's. *Record pass 32, 2026-12-24 (rows G81 to G83, open):* that bound is set when
  the view is made. Whether it still holds after `Extend` on the view, and whether a view stays
  readable once its source is revoked, are not decided. *Record pass 33, 2026-12-24 (rows G81
  to G83, decided):* a derived publication records the publication it came from, is readable only
  while that source is, and `Extend` never takes it past the source's current `ExpiresAt`.

**Sweeper.**

* `Run` sweeps every 60 seconds, deleting at most 256 entries per cycle.
* Every `Create`, `Ingest`, `Publish`, and `Open` also sweeps a lazy batch of
  at most 16 entries, so the TTL holds even if the host never calls `Run`.
* Bytes are deleted when no unexpired publication and no live lease
  references them.
* Orphaned staging files are removed after their lease: the class deadline
  plus 60 seconds.
* Journal records are kept 24 hours.
* Wall-clock rollback never extends an expiry. Persisted expiries are
  absolute, and a lease whose remaining time cannot be established after a
  restart has expired (0039 A12).

**Quotas.** These are per instance and are configurable through `Quota`.
The defaults below are owner-ruled (row P4).

| Pool or limit | Default | At the limit |
| :--- | :--- | :--- |
| Committed bytes, total | 8 GiB (8,589,934,592) | `ErrQuota` for new admissions; live publications are never evicted early |
| Video pool | 4 GiB of the total | Video admissions refused; other classes unaffected |
| Audio pool | 1 GiB | Same |
| Image pool | 2 GiB | Same |
| Everything else | 1 GiB | Same |
| Per audience | ≤ 50 % of each pool | One caller cannot exhaust a pool (review R20) |
| Staging bytes | 4 GiB, reserved at admission (declared size, or the class `MaxSize` when unknown) | `ErrBusy` with `retryAfterMs` |
| Objects, publications, journal records | 10,000 each | `ErrQuota` |
| Free-space floor | max(1 GiB, 5 % of the volume) after the reservation | `ErrQuota` |
| Active uploads | 3 per instance | `ErrBusy` |
| Read leases | 4 per audience, 16 total | `ErrBusy` |
| Derivations | 1 at a time; ≤ 256 MiB of decoded pixels | `ErrBusy` / `ErrTooLarge` |

The cache directory is bounded by construction: pooled byte and count caps,
expiry of every publication, timed and lazy sweeping, and reclamation of dead
instances.

### 6. Media classes, policies, and the frame plan

`hfsc.DefaultPolicies()` returns these defaults. Consumers may tighten them,
never loosen them beyond `Quota`. These values are owner-ruled (row P4).

| Class | Allowed declared types (essence) | `MaxSize` | TTL | Deadline | `InlineMax` | Inline pixels (long edge) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `image` | `image/jpeg`, `image/png`, `image/gif`, `image/webp`; `image/avif` and `image/heic` stored as download-only | 50,000,000 | 1 h | 6 min | 1 MiB | 1,568 |
| `video` | `video/mp4`, `video/webm` | 2,000,000,000 | 1 h | 30 min | 0 (always link) | — |
| `audio` | `audio/mpeg`, `audio/wav` (aliases `audio/wave`, `audio/x-wav`), `audio/ogg`, `audio/mp4` | 200,000,000 | 1 h | 10 min | 0 | — |
| `document` | `application/pdf` | 100,000,000 | 1 h | 6 min | 0 | — |
| `text` | `text/plain`, `text/markdown`, `text/csv` | 100,000,000 | 1 h | 6 min | 16 KiB | — |
| `json` | `application/json`, `application/x-ndjson` | 100,000,000 | 1 h | 6 min | 16 KiB | — |
| `binary` | `application/octet-stream` | 100,000,000 | 1 h | 6 min | 0 | — |

**Frame plan.** It is chosen at `begin` and fixed for the upload. Rows are
evaluated **in order, and the first match wins**. "Size" means the declared
size, or, when that is unknown, the class `MaxSize`.

| # | Condition | Profile | Part size (decoded) | Window |
| :--- | :--- | :--- | :--- | :--- |
| 1 | `spool` negotiated **and** (class `video`, **or** size > 64 MiB) | `spool` | no frames (7) | — |
| 2 | Declared size known and ≤ 256 KiB | `jsonrpc` | one part of exactly that size | 1 |
| 3 | Size > 16 MiB, **or** class `video`, `audio`, or `binary` | `jsonrpc` | 1 MiB | 4 |
| 4 | Otherwise | `jsonrpc` | 256 KiB | 2 |

* A producer may request a **smaller** part size (64 KiB, 256 KiB, or 1 MiB)
  and a smaller window in `begin`, and the broker grants the minimum.
* Without spool, a video of unknown size matches row 3. A 50,000,000-byte
  image matches row 3 (48 parts); a 2 MiB image matches row 4 (8 parts).
* If spool was negotiated but the staging path is not usable, the producer
  says so before writing any byte. The upload falls back to row 3 or 4 under
  the same operation key (row T13). *Record pass 13, 2026-12-22 (row G20; owner ruling, verbatim: "Abort, then begin
  again (Recommended)"):* it says so with `hfsc.abort`, `reason` `cancelled`, then sends `hfsc.begin` again with the
  same operation key and members and `profile` `jsonrpc`. An allocation aborted before its commit frees its key, so
  that `begin` is a new allocation, not an `operation_conflict`. No wire member is added.

Base64 arithmetic, where `C` decoded bytes become `4·⌈C/3⌉` characters:

* a 256 KiB part is 349,528 characters;
* a 1 MiB part is 1,398,104, within the 2 MiB frame ceiling;
* 2,000,000,000 bytes at 1 MiB is 1,908 frames and 2,666,666,668 base64
  characters. That is why video uses spool when it can.

P8 benchmarks may change these defaults, only by amendment.

### 7. Transport: broker, producer client, and profiles

**Endpoint.**

The endpoint depends on the platform. Both implementations sit behind one
`Listener` and `Dialer` interface in `fleet/internal/ipc`, and both are cgo-free.

*Record pass 30, 2026-12-24 (rows G78 to G80; owner ruling, verbatim: "Build lock; add ipc name setting (Recommended)"):* the names below are HFSC's, which an empty `ipc.Config.EndpointName` keeps byte for byte. A listener given a name `n` binds `run/<n>.sock`, falls back to an `<n>-` temp directory, and names its pipe `<namespace>-<n>-<instance-id>-<generation>`; 0046's CSSA collector sets `cssa` (0046 section 6). Every other rule of this section holds for a named listener.

* **Linux and macOS: a Unix-domain socket** at `<instance>/run/broker.sock`.
  * If the path exceeds the platform limit (103 bytes on Darwin, ~~108~~
    *record pass 27, 2026-12-23 (row G66):* 107 on Linux; *record pass 28, 2026-12-23 (row G72):* 103 on
    FreeBSD, NetBSD, OpenBSD and DragonFly, whose `sun_path` is 104 bytes as on Darwin, and 107 on any other
    Unix), the socket goes in a fresh `0700` directory under
    `os.TempDir()`,
    after an ownership check. On macOS this is the **default**, not an
    exception: section 4's layout is 116 bytes there for an 8-character
    account name (grounding, "Local sockets"). On Linux it applies at account
    names of ~~10~~ *(record pass 27)* 9 characters or more.
  * The temp fallback is `os.MkdirTemp(os.TempDir(), "hfsc-")`, so its name is
    unpredictable and short: under a default macOS `$TMPDIR` of 48 bytes the
    socket path is about 76 bytes. A fallback path that still exceeds the
    limit is a broker startup error.
  * The bound directory is recorded in `<instance>/run/endpoint` by atomic
    write before the broker accepts, so the janitor can reclaim it after a
    crash (4, row S14).
  * **Socket directory.** It is created `0700` **before** `bind`, and its
    owner and mode are verified with `Lstat` after `bind`.
  * **Peer UID check** (crypto review C9). On Linux (`unix.GetsockoptUcred`)
    and Darwin (`unix.GetsockoptXucred`), the broker rejects a peer whose
    effective UID differs from its own **before reading any byte**.
* **Windows: a named pipe**, which restores 0039's specification.
  * The name is `\\.\pipe\<namespace>-hfsc-<instance-id>-<generation>`, where
    `<generation>` is 128 random bits per broker start. The name is
    unpredictable and changes every time the broker starts.
  * The pipe is created through `go-winio` `ListenPipe` with a DACL that
    grants access to the current user's SID only (`D:(A;;GA;;;<sid>)`), the
    pattern MagicTools already uses in `internal/ipc/ipc_windows.go:28-38`
    (line 31 builds it; there is no `O:` owner component). An explicit owner
    is not required by this record.
  * `go-winio` creates the first instance with `FILE_CREATE`, so it fails if
    another process already holds the name (squatting), and the broker treats
    that as a startup error. It also sets `FILE_PIPE_REJECT_REMOTE_CLIENTS`,
    so SMB clients are refused (crypto review C12).
  * **Peer PID.** It comes from `windows.GetNamedPipeClientProcessId` on the
    accepted handle.
  * The pipe is not a file. There is nothing to clean up in the cache
    directory, and nothing in `run/` on Windows.
* **Peer PID, every platform.** Where available (`SO_PEERCRED` on Linux,
  `LOCAL_PEERPID` on Darwin, `GetNamedPipeClientProcessId` on Windows), the
  peer PID is recorded for diagnostics only. It is not an authorization input
  for HFSC, because wrappers such as `npx`, `uv` and containers change it.
  CSSA's use of it is decided in
  [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md).
* **Local only** (C12). No `hfsc/1` listener uses TCP. Any further listener
  type needs an amendment with its own review, and must refuse remote clients
  (rows L5, L6).

**Shared packages and per-listener settings** (owner ruling, 2026-12-13,
row P9). The endpoint, framing and handshake code lives in
`fleet/internal/ipc`, `fleet/internal/frame` and `fleet/internal/handshake`
(2), built in phase PS and shared with CSSA. Nothing in them is a package
global; each listener carries its own settings:

* **Frame ceilings** are settings of the `fleet/internal/frame` codec, per
  listener. HFSC's are 4 KiB before authentication and 2 MiB after.
* **Pre-auth admission** (slots, any queue, eviction) is a setting of the
  `fleet/internal/ipc` listener. HFSC's is 8 slots, the oldest pending
  connection evicted at the cap, and no queue. The first-frame and handshake
  timers (2 s and 10 s for HFSC) are `fleet/internal/handshake` settings,
  started when a connection takes a slot. *Record pass 7, 2026-12-18 (row
  G10; owner ruling "Implement the queue in PS now (Recommended)"):* PS
  builds the non-zero queue as well, a queue length and a queue wait in the
  same per-listener setting, so CSSA's 16 slots and queue of 64 run on
  `fleet/internal/ipc` as built. HFSC's queue stays 0.
* **CSSA uses its own values**, stated in section 9 of
  [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md).
  Configuring a CSSA listener in the same process changes nothing on an HFSC
  listener (row P9).
* **The handshake package is parameterised beyond the protocol label.** It
  implements A.6. HFSC's labels and transcript members are fixed by A.6 and
  vectors V1 and V2. Another protocol supplies its own labels, transcript
  extension, `usable` predicate, session policy, and notification rule; CSSA's
  A.9 delta in 0046 changes the transcript, `usable` and the session rules.
  A.6 stays the normative definition here, unchanged by any other protocol's
  parameters. *Record pass 18, 2026-12-22 (owner rulings "CS2 extends it
  additively (Recommended)" and "One contract; CSSA's A.9 conforms
  (Recommended)"; rows G34 to G42):* the parameters another protocol supplies
  are A.6.1's shared contract: the extension point after
  `result.serverNonce`, hello decoding, a pre-lookup refusal, the selection
  setting with the client's matching check, `usable` over the hello and the
  selected profile, and the protocol-shaped auth result or post-proof
  refusal. They are built additively by 0046's CS2, and each defaults to
  HFSC's behaviour.

**The endpoint reaches a producer at spawn, never in `_meta`.** The host that
spawns a child passes the endpoint in the child's environment as
`MCP_HFSC_ENDPOINT`, which is not a secret. The child's `main` reads it and
passes it to `hfscmcp.Options.BrokerEndpoint`; the library itself never reads
the environment. A child started without an endpoint ignores every
`hfscGrant` it receives. That closes the "a caller supplies a grant and steers
the server to its own socket" path (review R13).

**Lifecycle**, in the `http.Server` idiom:

* `broker.New(store, broker.Options) *Server`;
* `(*Server).Serve(ln net.Listener) error`;
* `(*Server).ListenAndServe(ctx) error`;
* `(*Server).Shutdown(ctx) error` and `Close() error`, with `ErrServerClosed`.

*Record pass 13, 2026-12-22 (row G18; owner ruling, verbatim: "Export Store.RunDir() (Recommended)"):*
`ListenAndServe` binds through `fleet/internal/ipc` in the directory `(*Store).RunDir()` names (3): the socket or
its temp-fallback record goes where the janitor reads it (4, row S14), and the instance ID of the Windows pipe name is
that directory's parent's base name.

The producer dials with `remote.Dial(ctx, endpoint, grant)`, which returns a
`*remote.Client` that implements `hfsc.Ingester`, `hfsc.Opener`, and
`io.Closer`.

**One ordered connection per session, one grant per session** (crypto review
C5).

* A session is one socket connection, authenticated once, carrying exactly
  **one grant**: the one named in `hello`.
* `hfsc.attach` is reserved and returns `-32601`, and `BeginParams` carries no
  `grantId`.
* Every method acts only under the session's grant. A producer with
  concurrent calls opens one connection per call; the cost is one local
  socket connect.
* The client has a single writer. Control frames are sent ahead of queued
  data frames, but only between whole frames.
* The broker reads frames in order, and gives each upload one append worker.

This replaces 0039's separate control and data lanes, lane tickets, and
cross-lane commit barrier (0039 A2, A4, A5). Wire order makes "commit after
the last write" true by construction. The worst control delay is one 2 MiB
frame on a local socket.

**Reconnection and failure mapping** (crypto review C6).

* A grant may authenticate at most **4 sessions** over its life, within
  `expiresAt`.
* The count moves only after a **verified** client proof. If the grant
  already holds a live session, the **newest authenticated session wins**: the
  older one is closed and its epoch fenced, so half-open connections cannot
  lock a grant out.
* On reconnect the client calls `status` with the operation key. That is
  scoped to (`grantId`, `operationKey`), and returns a new epoch.
* The broker answers `hello` identically for every grant state: unknown,
  expired, revoked, exhausted, or currently attached (A.6).
* A client that cannot verify `serverProof` closes without sending `auth`.
  It reports `ErrUncertain` if a `commit` for the operation was sent on an
  earlier session, and `ErrUnavailable` otherwise. The tool returns an
  `isError` result and never re-runs the producing call (row T9).
* The broker is the stdio parent of its children, so a broker **process**
  restart normally ends the child too. The live cases are a `Store` or
  `broker.Server` restart inside one process, and a grant revoked at the end
  of its call (9).

**`jsonrpc` profile framing.**

* Each frame is a 4-byte unsigned big-endian length followed by exactly that
  many bytes of UTF-8 JSON, holding one JSON-RPC 2.0 request or response. The
  codec is `fleet/internal/frame`, with HFSC's ceilings below as its listener
  settings.
* Before authentication the frame ceiling is **4 KiB**; the largest valid
  `HelloParams` is under 1 KiB at the A.1 bounds. After authentication it is
  2 MiB, checked against an aggregate memory reservation **before** the body
  is allocated. *Record pass 13, 2026-12-22 (row G21; owner ruling, verbatim: "Configurable, no default"):* the
  reservation is `broker.Options.FrameMemory`, in bytes, shared by every connection of one `broker.Server`. It has no
  default: 0 takes no reservation, so until P8 configures it the broker's post-authentication frame memory is bounded
  only per connection (one 2 MiB body each). Set, the broker reads the 4-byte length, checks the 2 MiB ceiling, and
  reserves that many bytes before it allocates the body, releasing them when the request's handling ends; the rule for
  a frame that does not fit is row G21's.
* Before authentication the only valid sequence is one `hello` request, then
  one `auth` request. Any other method, a notification, a batch, a second
  `hello`, or a frame over the pre-auth ceiling closes the connection. After
  authentication, a further `hello` or `auth` also closes it.
* Reads are exact. A malformed or truncated frame closes the connection.
* `hfsc/1` is a JSON-RPC 2.0 **subset**: batches are rejected with `-32600`,
  and notifications (requests with no `id`) close the connection (W5, W6).
* Pre-authentication connections are capped at 8 per broker. At the cap the
  broker closes the **oldest** pending connection rather than refusing the new
  one, so a stuck client cannot lock the endpoint. The first frame must arrive
  within 2 seconds of accept, and the whole handshake within 10 seconds
  (crypto review C10).

**The `spool` profile**, for large media:

1. `hfsc.begin` with `profile: "spool"` returns the absolute path of a staging
   file. The broker has already created it with `O_CREATE|O_EXCL|O_RDWR`, mode
   `0600`, and **keeps that descriptor open**.
2. The producer opens it write-only without create, writes sequentially,
   closes it, and calls `hfsc.commit` with the size and digest.
3. The broker **copies while hashing from its own descriptor** into the object
   store, never re-opening the path (crypto review C7). It computes the
   `.parts` digests as it goes. A producer that replaced the path with
   something else wrote to a different inode, so the commit fails its size or
   digest check (row T18).

*Record pass 13, 2026-12-22 (row G19; owner ruling, verbatim: "Engine spool API (Recommended)"):* steps 1 and 3 are
the engine's `(*Store).CreateSpool` and `Spool.Commit` (3). The broker creates no file itself: it returns
`Spool.Path()` as `spoolPath`, keeps the `Spool` (and so the engine's descriptor) for the allocation, and calls
`Commit` with the `commit` request's `size` and `digest`. Every file operation stays inside the instance's `os.Root`
(4); the path the producer opens is the only one handed out.

The copy protects committed bytes from a producer that writes late by
accident, not from a hostile one (1).

* Staging and object coexist during the copy, so twice the size is reserved
  (row T14).
* On Windows, Go opens files without `FILE_SHARE_DELETE`, so the broker
  deletes the staging file only after the producer has closed it, which
  `commit` implies. *Record pass 16, 2026-12-22 (row G29):* a producer that
  still holds it (an abort while it writes, or a handle kept past `commit`)
  makes the remove fail; the file is then counted in the staging pool and
  removed by a later sweep once the producer has closed it.
* Spool is negotiated only when both ends run as the same user and can see
  the same filesystem. A producer in a container or sandbox uses `jsonrpc`
  (row T13).

**Deadlines.**

* Whole transfer: the class deadline, capped by the caller's context.
* Handshake: 10 seconds. No progress: 30 seconds. One frame write: 10 seconds.
  *Record pass 16, 2026-12-22 (row G28):* after authentication the no-progress
  bound is a read deadline on each frame body, set once its length is read and
  its memory reserved, and cleared once the body is read; an idle session's
  wait for its next frame is not bounded by it.
* Sender and receiver share the deadline, so there is no detached
  continuation (0035 H11, carried).
* A host that cancels the tool call cancels the upload, which is aborted.
  No link is ever made for a partial upload (row M13).
* While a transfer runs, `hfscmcp.Deliver` sends MCP progress notifications
  when the request carries a `progressToken` (row M12).

**Reserved slots.** These are named so that a later profile needs no breaking
change. `hello` carries an `encodings` offer, which is `["identity"]` in
`hfsc/1`. Transfer compression and the binary side-frame profile `bin`
(0039 A8) are reserved and not implemented.

### 8. Wire protocol (`hfsc/1`)

**Envelope.** JSON-RPC 2.0. Request `id`s are non-empty strings of at most 64
bytes. Every method is a request. Responses carry exactly one of `result` or
`error`.

**Parsing.**

* `encoding/json/v2` with its defaults, which reject duplicate member names
  and invalid UTF-8, plus `RejectUnknownMembers`.
* A token pre-scan with `jsontext.Decoder.StackDepth()` enforces a nesting
  limit of 32, because json/v2 has no depth option.
* Part data is decoded with `base64.StdEncoding.Strict()`, **and** the
  encoded length must equal `EncodedLen(decodedLength)`. That rejects the CR
  and LF characters `Strict` still ignores (W2).
* *Record pass 12, 2026-12-22 (row G16; owner ruling, verbatim: "Decode zeroes the target (Recommended)"):* `Decode`
  sets its target to the zero value before it reads anything, so a reused struct gets replace semantics:
  `encoding/json/v2` alone merges into a non-zero value (`fleet/hfsc/wire/decode.go:39` at `c43562c`), which kept a
  member the new message omits. After a refused `Decode` the target holds the zero value.

**Numbers.** Sizes and offsets are JSON integers bounded by the schema to
`0…9007199254740991` (I-JSON, RFC 7493), the same representation as MCP
`ResourceLink.size` and OCI descriptor `size`. This replaces 0039's
decimal-string proposal; see the amendment table.

**Field names.**

* lowerCamelCase in every HFSC protocol object and in `_meta`, matching MCP
  and OCI. Initialisms are lower after the first letter: `partSha256`,
  `uploadId`, `uri`.
* MCP *tool arguments* stay snake_case, matching the existing fleet tool
  convention.

**Versioning.** The profile is `hfsc/1`, and a breaking change is `hfsc/2`.
Optional features are offered in `hello` and confirmed by the broker. There is
no downgrade to any legacy carrier.

**Methods.** Every method is private to the broker socket. None appears in
`tools/list`, and none is reachable through `call_proxy`. The DTOs are in
Appendix A.3.

| Method | Purpose | Invariant |
| :--- | :--- | :--- |
| `hfsc.hello` | Offer protocols, profiles, and encodings; name a grant; send the client nonce | Before authentication. The reply is computed identically for every grant state, with a per-broker dummy key when the grant is unusable (A.6) |
| `hfsc.auth` | Send the client proof | Mutual proof (A.6). On failure, close with no response |
| `hfsc.attach` | Reserved | `-32601` in `hfsc/1`: one grant per session (7) |
| `hfsc.begin` | Allocate an upload under the session's grant | An identical retry returns the same allocation; changed parameters are `operation_conflict` |
| `hfsc.write` | Append a part | Acknowledged after validation and a full write. A replay of the same bytes is a no-op; changed bytes are `integrity_failure` |
| `hfsc.status` | Get the state for an operation key | Scoped to (`grantId`, `operationKey`); returns a new epoch on a new session |
| `hfsc.commit` | Seal and publish | A retry returns the retained receipt; a different declaration is a conflict |
| `hfsc.abort` | Abandon an upload | Never deletes a committed object |
| `hfsc.stat` | Get a publication's descriptor | Only publications created under this session's grant~~, until P7 read grants (9)~~ (9). *Record pass 4 (rows G2, G6):* read grants are deferred to their own record pair, so this scope holds for `hfsc/1` |
| `hfsc.read` | Read part bytes | Same scope as `stat`; takes or uses a lease; `length` ≤ the session part size |
| `hfsc.release` | Release a lease | Idempotent |
| `hfsc.route` | Route a publication to a sink | ~~Reserved for P7; broker-defined aliases only~~ *Record pass 4 (rows G2, G6):* reserved; `-32601` in `hfsc/1`, as `hfsc.attach`. Its design is a later record pair's |

**State machine.** It is 0039's, carried: `new → receiving → verifying →
committing → committed`, with `aborted` and `expired` as terminal states.
Transport loss after `commit` was sent is `ErrUncertain`, resolved by
`Status`.

**Idempotency.** The five scopes are 0039's, carried: begin, part, commit,
content deduplication (per instance), and publication. The part ledger holds
one receipt per accepted offset for the upload's life, at most
`⌈MaxSize / PartSize⌉` entries.

**Error catalog.** Standard JSON-RPC codes cover malformed traffic. HFSC uses
**positive** application codes, which cannot collide with MCP's negative
allocations:

| Code | Name | Sentinel | Client action |
| :--- | :--- | :--- | :--- |
| 2001 | `busy` | `ErrBusy` | Bounded jittered retry; honour `retryAfterMs` (≤ 30,000) |
| 2002 | `quota_exceeded` | `ErrQuota` | No blind retry |
| 2003 | `unavailable` | `ErrUnavailable` | Uniform for absent, foreign, unauthorized, and expired references |
| 2004 | `offset_conflict` | `ErrConflict` | Stop; call `status`; continue from the authoritative offset |
| 2005 | `integrity_failure` | `ErrIntegrity` | Abort; never retry changed bytes under the same upload |
| 2006 | `operation_conflict` | `ErrConflict` | Caller error |
| 2007 | `stale_epoch` | `ErrConflict` | Stop the old writer and reconcile |
| 2008 | `state_conflict` | `ErrConflict` | Query `status`; a race is not proof of failure |
| 2009 | `expired` | `ErrExpired` | Start a new operation |
| 2010 | `too_large` | `ErrTooLarge` | The class or grant ceiling was exceeded |
| 2011 | `media_type` | `ErrMediaType` | The declared type, the sniffed type, and the allowlist disagree |
| 2012 | `not_media` | `ErrNotMedia` | The source is not a media file (for example an HTML watch page) |

Error `data` is `{reason, retryAfterMs?, limit?}`. It never contains body
bytes, paths, tokens, grants, or the raw input.

**Schemas.** Appendix A is the normative definition.

* A generator produces JSON Schema 2020-12 documents from the `wire` Go DTOs,
  with `$id` `https://github.com/maccavelli/mcp-server-magictools/fleet/hfsc/schema/1/<Type>.json`.
  They are committed under `fleet/hfsc/wire/schema/` and embedded with
  `//go:embed`.
* A golden test fails if either the generated schemas or the DTOs drift from
  Appendix A.
* Shared valid and invalid fixtures live in `hfsctest/testdata/`.
* Runtime checks enforce what a schema cannot: offsets, digests, epochs,
  reservations, and phase.

### 9. Authorization: per-call grants

**Minting.**

* For each tools/call that the broker proxies to an opted-in server, for a
  tool the registry declares as producing (activation below), the broker
  **records** a grant in an in-memory table. Its fields are listed in
  Appendix A.3.
* The broker sends the child only `{grantId, secret, expiresAt}`, in params
  `_meta` under `io.github.maccavelli/hfscGrant`, via `CallToolWithParams`
  and `RequestMetaObject.Additional`.
* Grants are minted only for **stdio children this broker process spawned**,
  never for any network transport (crypto review C11).
* **No inbound `_meta` passes through.** The broker builds outbound
  `Meta.Additional` from an allowlist, never by copying inbound `_meta`, and
  writes the grant key last. Any fleet component that forwards MCP requests
  (a nested gateway, for example) strips `io.github.maccavelli/hfscGrant`, so
  a caller cannot inject one (rows A10, A21).
* The grant is never a business argument. It is redacted from every log and
  frame tap before formatting (13).
* ~~In the child, `hfscmcp` extracts the grant into a context value of an
  unexported type, and **removes the key** from the parameters the tool
  handler receives. P0 confirms that go-mcp-lib allows the removal, or raises
  a runtime request (row A20).~~ *Record pass 5, second set, 2026-12-15
  (row G8; go-mcp-lib 0025's H02, "Declarative RedactMeta (Recommended)"):*
  in the child, `hfscmcp` registers `io.github.maccavelli/hfscGrant` with
  go-mcp-lib's `(*Server).RedactMeta`, so go-mcp-lib **removes the key**
  before every layer and every log, and the delivery path reads the grant
  with `RedactedMeta(ctx, key)`; `hfscmcp` holds it in no context value of
  its own (rows A20, G8).
* *Record pass 5, second set (row G9; go-mcp-lib 0025's H12, "Broker scrubs
  by value (Recommended)"):* a child whose go-sdk cannot decode the
  `tools/call` params answers `-32602` with the raw params, grant included,
  quoted in the error text (go-sdk v1.8.0 `mcp/shared.go:349`). The broker
  removes the call's `secret` and `grantId` by value from every child error
  frame and error text before logging or relaying it. The revocation on a
  JSON-RPC error (Lifetime, below) limits the damage of a leak; it is not the
  fix.
* The grant fields other than the three sent to the child (audience, limits,
  tool, child generation, expiry) live only in the broker's table, and only
  the broker enforces them. Nothing the child sends can change them
  (review R13).
* **Lifetime** (crypto review C3). A grant lives exactly as long as its
  `tools/call`:
  * `expiresAt` = mint time + min(the call's timeout, the longest class
    deadline among the tool's declared classes).
  * The broker **revokes** the grant when the call completes for any reason:
    a result (including an input-required result), a JSON-RPC error,
    cancellation, timeout, or the child exiting.
  * Revocation deletes the table entry, closes every session the grant
    authenticated, aborts its uncommitted uploads, and clears the key bytes
    (best effort; see A.6).
  * Committed publications are unaffected. A re-sent `tools/call` gets a new
    grant.
  * Expiry uses the injected clock, with monotonic comparison in production
    (rows A13, A14).

**Handshake.** It is specified to the byte in Appendix A.6, the normative
definition, with test vector V1, and implemented by
`fleet/internal/handshake` with HFSC's parameters (7). In outline:

```text
client → hello{protocols, profiles, encodings, grantId, clientNonce(256-bit)}
server → {protocol, profiles, encodings, serverNonce(256-bit),
          serverProof = HMAC-SHA-256(K, LP("hfsc/1 server proof") ‖ T)}
client verifies serverProof, then → auth{clientProof = HMAC-SHA-256(K, LP("hfsc/1 client proof") ‖ T)}
server verifies clientProof, then → {sessionId, limits}
```

* **Transcript.** `T` covers exactly the fields of `hello` and of its result,
  except `serverProof`. That includes the **offered** lists and the
  **selected** ones, so a stripped offer is detected.
* **Limits are not in `T`** (crypto review C1). The client cannot know them
  when it computes its proof. Putting them in the hello result would let an
  invented reply for an unknown grant be told apart from a real one. Limits
  are broker-side state, returned in `AuthResult` for information only, and
  enforced by the broker from its own table.
* **Key.** `K` is the 32 bytes decoded from the secret with
  `base64.RawURLEncoding.Strict()`. Anything other than exactly 43 characters
  decoding to exactly 32 bytes is treated as no grant.
* **Unknown grants.** A grant that is unknown or unusable goes through **the
  same code**, keyed with a per-broker dummy key of 32 random bytes that is
  drawn at start and never disclosed. Profile and encoding selection depend
  only on the offer and the broker configuration, never on the grant. A
  failed `auth` produces identical bytes and close behaviour in every case
  (crypto review C15).
* **Comparison.** Proofs travel as 64 lowercase hex characters. They are
  decoded to 32 bytes and compared only with `hmac.Equal`, never as strings
  or with `bytes.Equal`.
* **Randomness.** Nonces, grant IDs, secrets, session IDs, and the dummy key
  come from `crypto/rand.Read` into fixed-size arrays. In go1.27.5 that call
  never returns an error, and the runtime aborts instead, so there is no
  fallback source; 0039's "entropy failure" case is retired. Tests that need
  fixed values inject them through an unexported seam, or use
  `testing/cryptotest.SetGlobalRandom` in non-parallel tests (crypto review
  C14).
* **Why a bespoke exchange.** This is a three-pass MAC challenge-response with
  server-first proof. The established constructions were compared and none
  fits better here (crypto review §4):
  * `crypto/tls` has no external-PSK API;
  * Noise would need a dependency the record does not name;
  * SCRAM is built for passwords, and has the client prove first;
  * a macaroon is a bearer token, so presenting one over the socket would
    disclose it.

**Why grants replace 0039's per-process enrollment.** There is no long-lived
child secret, and no bootstrap pipe, which `exec.Cmd.ExtraFiles` cannot
provide on Windows. Authority is least-privilege for each call, and the stdio
pipe is already the private channel between parent and child. 0039 A1 already
put its invocation grant on this `_meta` seam.

**Read authorization.**

* MCP reads are authorized **per request** (MCP 2026-07-28). A read succeeds
  when the request's principal matches the publication's audience: an
  authenticated HTTP principal, or the host's configured local stdio trust
  scope. *Record pass 26, 2026-12-22 (row G61):* `hfscmcp` compares `hfsc.Descriptor.Audience`,
  which the Store fills, with the reader's principal: `Options.Principal(ctx)`, or the
  fixed `Options.Audience` when `Principal` is nil. *Record pass 27, 2026-12-23 (row G65):* an empty
  audience restricts no reader; a `remote.Client`'s descriptors carry none.
* Broker-socket `stat` and `read` serve only publications created under the
  session's own grant.
* Reading another server's publication from a sub-server needs a
  broker-minted read grant ~~(P7)~~. *Record pass 4, 2026-12-15 (rows G2,
  G6; owner ruling "Defer to its own pair (Recommended)"):* read grants are
  not built under this record. Until a later greenfield record pair designs
  them, a sub-server cannot read another server's publication over the
  broker socket.
* Knowing an ID or a digest grants nothing.

**Activation.**

* The broker mints grants only for a server whose registry entry opts in with
  `ORCHESTRATOR_ENABLED: "1"`, and only for tools that entry lists:
  `hfsc: {produces: {<tool>: [classes]}}` in `servers.yaml`.
* That registry entry is the **v1 declaration mechanism**. It replaces tool
  `_meta` and server capabilities, which go-mcp-lib does not expose
  (row M10).
* `MCP_ORCHESTRATOR_OWNED` alone activates nothing.
* The opt-in parser is new MagicTools code in P6 (0036 F4).

**Standalone and degraded modes** (row M14):

* With no grant and no endpoint, `hfscmcp.IngesterFor(ctx)` returns the
  server's own `*hfsc.Store`, or `ErrUnavailable` if the server configured
  none. *Record pass 26 (row G60):* that store is `Options.Store`, read from the
  request context `hfscmcp.Live` set.
* A server running under an orchestrator (`orchestrator.Owned()`; *record
  pass 2:* now `fleet/orchestrator/orchestrator.go:32` in this repository,
  reading `EnvOwned`, `MCP_ORCHESTRATOR_OWNED`, `:25`) that
  receives **no** grant never emits a link to its own store, because the
  client could not reach it through the proxy. It uses the inline path within
  `InlineMax`, or returns a typed `isError` result.
* A failed orchestrated authorization never falls back to inline bytes.

**Review.** An independent cryptographic review was run on 2026-12-11 (row A9).
Its verdict was "accept with required changes", and its findings C1–C15 are
folded into sections 1, 7, 8, 9, 13 and Appendix A (More Information).

### 10. MCP surface (package `hfscmcp`, go-mcp-lib)

**URIs.** The server owns its scheme (FA42). The defaults continue the existing
`mcp://magictools/raw/{id}` convention:

* object: `mcp://{authority}/hfsc/{publication}`;
* manifest: `mcp://{authority}/hfsc/{publication}/manifest`;
* one part: `mcp://{authority}/hfsc/{publication}/parts/{index}`.

`{publication}` is the opaque `PublicationID`, not the digest (owner ruling,
row P6).

* `authority` is `hfscmcp.Options.Authority` **of the process that will serve
  the read**. For a brokered object, that is the broker, and the URI comes
  back in `Receipt.URI`.
* `hfscmcp.Link(receipt)` always uses the receipt's URI and `ReadMax`, so it
  never builds a URI from local settings for a remote receipt (review R3).

**The link.** `hfscmcp.Link` returns a go-mcp-lib `ResourceLink`, used with
`mcp.ResourceLinkResult` (FA40). Its `_meta` schema is Appendix A.4. The URI,
digest, and times below are placeholders.

*Record pass 2, 2026-12-15:* `mcp.ResourceLinkResult` and `mcp.ImageResult`
exist only after go-mcp-lib `v0.1.0` (`mcp/results.go:45,57`, commit
`2773211`), and `v0.1.0` is the newest core tag. Which core release `hfscmcp`
builds on is row F7 ~~(**open**); under its option (b) `hfscmcp` builds the same
blocks with `protocol.ContentBlockFromResourceLink` and
`ContentBlockFromImageContent`, which `v0.1.0` has~~. *Record pass 3,
2026-12-15:* ruled "go-mcp-lib v0.2.0 first": go-mcp-lib's own record ships
`ImageResult` and `ResourceLinkResult` in core `v0.2.0` before P5, and
`hfscmcp` uses `mcp.ResourceLinkResult` and `mcp.ImageResult` as written
above. The JSON shape below is unchanged:

```json
{
  "type": "resource_link",
  "uri": "mcp://magictools/hfsc/00000000000000000000000000000000",
  "name": "image.png",
  "title": "Image",
  "mimeType": "image/png",
  "size": 138217,
  "description": "Image, 138,217 bytes, available until 2026-12-11T19:00:00Z. Read it, or call hfsc_export to view it.",
  "annotations": {"audience": ["user", "assistant"], "priority": 0.5, "lastModified": "2026-12-11T18:00:00Z"},
  "_meta": {
    "io.github.maccavelli/hfsc": {
      "digest": "sha256:0000000000000000000000000000000000000000000000000000000000000000",
      "class": "image",
      "expiresAt": "2026-12-11T19:00:00Z",
      "readMax": 3096576,
      "partSize": 2097152,
      "manifest": "mcp://magictools/hfsc/00000000000000000000000000000000/manifest",
      "exports": ["image"]
    }
  }
}
```

* `name` is the sanitized display name (Appendix A.1). `title` is fixed per
  class. `description` is generated: no origin text other than the sanitized
  name, and no `file://` or path.

**Budgets.** These are computed by the serving process from its go-mcp-lib
`FrameBytes`; the defaults shown are for 4 MiB. *Record pass 4, 2026-12-15
(row G7):* go-mcp-lib has no `FrameBytes` getter, so the value is the one
the serving process configures and passes in `hfscmcp`'s options; MagicTools
configures it for itself, and a sub-server for itself (G7):

* `envelope` = 65,536 bytes, reserved for JSON-RPC and result overhead.
* `readMax` = `⌊(FrameBytes − envelope) · 3/4⌋` = 3,096,576 decoded bytes,
  for base64 blobs.
* `partSize` = the largest power of two ≤ `readMax` = 2,097,152 (2,796,204
  base64 characters).
* A **text** read is served as `TextResourceContents` only if the object is
  valid UTF-8 **and** its JSON-escaped length is ≤ `FrameBytes − envelope`.
  The escaped length is computed by a scan, because ~~control characters escape
  to 6 bytes and quotes to 2~~ *record pass 4, 2026-12-15 (rows M2, M6):*
  control characters count 6 bytes, `"` and `\` count 2, and `<`, `>`, `&`,
  U+2028 and U+2029 count 6 (Go's encoder writes them as `\u003c`,
  `\u003e`, `\u0026`, `\u2028` and `\u2029`; U+2028 and U+2029 are 3 bytes
  raw); each is counted at that length whatever the encoder does, so the
  scan is an upper bound. The same scan measures `hfsc_read`'s slice (row
  M6). Otherwise the read is a blob, or follows the
  over-budget rule (review R9).
* Each tool result is checked by its **encoded** size, ≤
  `FrameBytes − envelope`, never against `readMax` (review R33).

This amends 0035 H8 (10 MiB) and 0039's 5 MiB / 8 MiB export budget, neither
of which fits the default frame (FA21).

*Record pass 4, 2026-12-15 (row G4; go-mcp-lib 0024's ruling O2, "Lift the
bound").* These budgets follow `FrameBytes` above the 4 MiB default, up to
the 16 MiB explicit frame (FA21), only because go-mcp-lib 0024 lifts its
4 MiB codec bound on whole results and resource reads, on encode and
decode, so that the frame size governs; that lift ships in core `v0.2.0`.
The `readMax` formula above, `partSize`, the text rule, the tool-result
check, and rows M2, M3, M5, M7, M8, F7 and P3 depend on it. If 0024's final
design differs from what they assume (a bound other than the frame, or one
that differs between encode and decode, results and reads), P5 stops until
this record is amended (15, prerequisite 6).

*Record pass 4, 2026-12-15, second set (go-mcp-lib 0024 O5 (a), O6 (a),
V47, V52, V53, V54; row G7):*

* **Both peers.** A message over the receiver's frame ends the receiver's
  session (0024 V47), so these budgets hold above 4 MiB only when the
  reader's `FrameBytes`, and on HTTP server-sent events its `EventBytes`,
  are raised on both peers of the session to at least the sender's. The
  reader is the host for resource reads and tool results, and MagicTools'
  Command client for a child's inline results. HFSC never configures a
  reader frame smaller than the sender's (row G7).
* **Where `FrameBytes` comes from.** go-mcp-lib has no getter. MagicTools
  configures one value and passes it to its server transport's `Limits`,
  to each Command client's `Limits` and to `hfscmcp`'s options; the default
  is 4 MiB. A sub-server raises its frame through 0024's new Stdio
  constructor, which takes `*Limits` (V53), and passes the same value to
  `hfscmcp`. `transport.InMemory` takes no `Limits` and stays at 4 MiB
  (V52).
* **Over the frame.** A result over the sender's frame fails that request
  and the session survives; an over-frame request or notification returns
  `ErrResourceLimit` (V54). The tool-result check above keeps results under
  the frame.
* **The stop rule does not fire on O5 (a) or O6 (a).** 0024 lets the frame
  govern with a fixed 64 MiB construction ceiling (O5 (a)), above the 16 MiB
  explicit frame these budgets reach, and refuses an inbound frame of more
  than 2,097,152 JSON values (O6 (a)); an HFSC read, result or manifest
  carries a few dozen values (a blob or text read is one string). Both meet
  the assumption above, that the frame is the bound on encode and decode.

**Resources**, registered with `mcp.AddResourceTemplate` (FA41). go-mcp-lib
fixes `cacheScope: "private"` and `ttlMs: 0` (row M15).

| Read of | Returns |
| :--- | :--- |
| Object, within budget | One `BlobResourceContents` with the exact bytes and the true `mimeType`; or `TextResourceContents` under the text rule above |
| Object, over budget | **Not an error:** `contents` holds one `TextResourceContents` whose `uri` is the **manifest** URI, with the manifest media type. The object URI is never given a different `mimeType`, and nothing is truncated (review R1 option) |
| `…/manifest` | `TextResourceContents`, `application/vnd.maccavelli.hfsc.manifest+json` (Appendix A.4). It never lists parts one by one |
| `…/parts/{index}` | One `BlobResourceContents`, `application/octet-stream`, with `_meta` `{index, offset, length, sha256}`, verified against `.parts` before it is sent |
| Unknown, expired, foreign, or out-of-range part | JSON-RPC `-32602` with `data: {"uri": <requested uri>}`, identical in every case (MCP 2026-07-28). *Record pass 4 (row G5; go-mcp-lib 0024's ruling O3):* built only with `mcp.ResourceError(uri)`, which go-mcp-lib adds in core `v0.2.0` and which emits `-32602` with `data: {"uri"}` |
| A part, or an object within budget, whose bytes fail their digest check against `.parts` (*record pass 26, 2026-12-22, row G63*) | JSON-RPC `-32603` (go-mcp-lib's internal error) and no byte of the object; never `-32602`, because corruption is not absence. A tool that meets it answers `isError` |

**Setup** (*record pass 26, 2026-12-22, row G60; owner ruling, verbatim: "Name it hfscmcp.Live"*).
`hfscmcp.Live(server *mcp.Server, opts Options) error` is the one setup call a producer makes, once per server:

* It calls `server.RedactMeta("io.github.maccavelli/hfscGrant")` (G8) and adds one user link with
  `server.UseMiddleware` (never `Observation`, `Authorize` or `Admission`) that puts `opts` in each request's context.
* `Deliver` and `IngesterFor` read `BrokerEndpoint`, `Store`, `Authority` and `FrameBytes` from that context, so
  `hfscmcp` keeps no package state (L1). On a request with no `Live` options, each returns an error.
* `Options` gains `Store *hfsc.Store` (the server's own store; nil means none, row M14), and, for A6,
  `Principal func(context.Context) string` and `Audience string` (row G61). *Record pass 29, 2026-12-23 (row G73):*
  and `Logger *slog.Logger` (nil logs nothing), which receives one record when a `Preview` is skipped on the
  broker route.
* `RegisterTools` calls `Live` and still refuses under `BrokerEndpoint` (M16). The broker and a standalone server call
  `RegisterTools`; a child under a broker calls `Live` only.

**Tools.** Registered with `hfscmcp.RegisterTools(server, opener, opts)`, in
the `fleet/diagnostics.RegisterTool` pattern (*record pass 2:* now
`fleet/diagnostics/tool.go:87` in this repository).

* They are registered **only by the process that serves the store's reads**:
  the broker, or a standalone server. A child under a broker does not register
  them (row M16).
* Each tool has a typed input and a declared output schema (0033;
  Appendix A.5).
* Failures are `isError` results built with `mcp.ErrorResult`. A JSON-RPC
  error is used only for a malformed `CallToolRequest` (MCP 2026-07-28
  `InvalidParamsError`).

| Tool | Input (snake_case) | Result |
| :--- | :--- | :--- |
| `hfsc_describe` | `uri` | Structured descriptor and budgets; never bytes |
| `hfsc_read` | `uri`, `offset` (default 0), `length` (default 16,384; max 20,000) | `text` and `json` objects only. The content is **the raw text slice itself**, cut at UTF-8 boundaries, and shortened until its JSON-escaped form is ≤ 20,000 bytes. `structuredContent` carries only `{offset, length, next_offset, size, eof}`, so the slice is never duplicated into a structured block. The whole encoded result stays under MagicTools' 24,000-byte text cap (review R10) |
| `hfsc_find` | `uri`, `pattern` (RE2, ≤ 256 bytes), `max_matches` (default 20; max 100), `context_bytes` (default 120; max 400) | Match offsets and bounded snippets over `text` and `json`, in structured form; RE2 runs in linear time. *Record pass 28, 2026-12-23 (row G70):* the matches are those of one scan of the whole object, as `regexp.FindAllIndex` gives |
| `hfsc_export` | `uri`, `mode` (`image` or `audio`), `view` (`original`, `fit-512`, `fit-1024`, `fit-1568`; images only) | `ImageContent` or `AudioContent` plus a small descriptor within budget. Above the budget, `isError` names the available views. A `view` makes a derived object (11). Video gives an `isError` "no MCP video content type; use the link, or a keyframe view if a video deriver is registered" |

**Delivery.**
`hfscmcp.Deliver(ctx, req, src io.Reader, spec hfsc.IngestSpec, d DeliveryPolicy) (*protocol.CallToolResult, error)`
is the one call a tool makes:

* It picks the `Ingester`: the broker from the call's grant, or the local
  store (9).
* It streams `src`, sends progress notifications when `req` carries a
  `progressToken`, and returns a link or inline content.
* `DeliveryPolicy.Mode` is one of:
  * `Auto`: inline the original only if it is ≤ the class `InlineMax`
    **and**, for images, its long edge is ≤ the class inline pixel limit;
    otherwise link;
  * `Link`;
  * `Inline`: errors if over budget. *Record pass 28, 2026-12-23 (row M8):* within `readMax` it
    inlines a text, JSON or image object whatever the class `InlineMax`; over it, with no inline form, or
    when its read-back fails, it is `isError` and never a link.
* `DeliveryPolicy.Preview` (images only, off by default) adds an inline
  `fit-512` view next to the link. *Record pass 28, 2026-12-23 (row G68):* from the own store only;
  a failure is a text note, never `isError`, and the whole result fits the frame.
* Video and audio always link. Orchestrated `fetch_image` and `fetch_video`
  use `Link` (amends 0035 H18).

**Declaration.** A server's HFSC support is declared in the **host registry**
for v1 (9). When go-mcp-lib exposes MCP 2026-07-28 server `extensions`, the
server will also advertise `extensions["io.github.maccavelli/hfsc"] =
{"protocols": ["hfsc/1"], "profiles": [...]}`, as an addition (row M10).

**What `hfscmcp` needs from go-mcp-lib** (*record pass 2, 2026-12-15*; rows F7,
A1, A20, M12). Already at `v0.1.0`: `AddResourceTemplate`, `ErrorResult`,
`ServerSession.NotifyProgress`, the request `_meta` with `ProgressToken`, and
the protocol content-block constructors. After `v0.1.0` only: `ImageResult`
and `ResourceLinkResult`. At no revision: an audio helper, so `hfsc_export`'s
`audio` mode builds its `AudioContent` block with
`protocol.ContentBlockFromAudioContent` (`protocol/owned.go:873`) under every
option of F7. Unverified until P0: removing the grant key from the handler's
`Params` (A20). Any go-mcp-lib change, and any core tag, is made under
go-mcp-lib's own record (0043 S2), never by this repository (0043 D7
item 10); F7 decides the order (*record pass 3:* `v0.2.0` first, before
P5; a fix P0 finds for A1, A20 or M12 goes into that go-mcp-lib record
before its tag). Within HFSC's scope the adapter is the only
package that imports go-mcp-lib (L3), so the core version gates P5 and P6
only; a bump of `fleet/go.mod`'s core requirement also rebuilds the four
moved packages, which import go-mcp-lib, so it runs the whole fleet leg of CI
(row F4). *Record pass 4, 2026-12-15 (rows G4, G5):* `v0.2.0` also carries
go-mcp-lib 0024's lifted codec bound (its O2) and `mcp.ResourceError` (its
O3); `hfscmcp` needs both, at that tag. *Record pass 5, 2026-12-15 (row
G8):* P0 confirmed the removal for the handler and for later user links,
but go-mcp-lib's `Observation`, `Authorize` and `Admission` layers run
before both and still see the key, and the one `Observation` slot is an
adopter's. `hfscmcp` therefore also needs go-mcp-lib's pre-observation hook
record (a pre-observation hook, or several `Observation` layers), at the
release that record tags. *Record pass 5, second set, 2026-12-15:* that
record is go-mcp-lib's
`docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md`; by its H02
and H26 rulings `hfscmcp` calls `(*Server).RedactMeta` and reads
`RedactedMeta`, both in core `v0.2.0` beside 0024's helpers (or in `v0.3.0`
under H26's fallback).

### 11. Media handling and derivations (package `media`)

**Validation** (`media.Validator`, rows X1–X2): the declared essence (any
parameters such as `; charset=` stripped) must be on the class allowlist. Then
the sniff must be compatible with it under this table. *Record pass 22,
2026-12-22 (row G45):* the validator reads the whole staged object through
`staged io.ReaderAt` (section 3), so the "whole object" rows below are
checkable; the sniff still looks at the first 512 bytes, and the MPEG
frame-sync search at the first 4 KiB. An HTML sniff returns an error wrapping
`ErrNotMedia`, which the engine reports as `not_media`:

| Declared essence | Accepted evidence |
| :--- | :--- |
| `image/jpeg`, `image/png`, `image/gif`, `image/webp` | `DetectContentType` returns the same essence |
| `image/avif`, `image/heic` | ISO-BMFF `ftyp` brand check (`avif`, `avis`, `heic`, `heix`, `mif1`); stored download-only, no exports |
| `video/mp4`, `audio/mp4` | `DetectContentType` returns `video/mp4`, or an ISO-BMFF `ftyp` brand in the compatible-brand list |
| `video/webm` | `video/webm` from the sniffer, or an EBML header with DocType `webm` |
| `audio/mpeg` | `audio/mpeg` (ID3 prefix), **or** a valid MPEG audio frame-sync header (11 set bits, valid version, layer, and bitrate) in the first 4 KiB |
| `audio/wav` and aliases | `audio/wave` |
| `audio/ogg` | `application/ogg` |
| `application/pdf` | `application/pdf` |
| `text/plain`, `text/markdown`, `text/csv` | `text/plain` from the sniffer, plus valid UTF-8 across the whole object at commit |
| `application/json`, `application/x-ndjson` | A bounded `jsontext` token scan of the whole object at commit (depth ≤ 64), plus valid UTF-8. The sniff is not consulted |
| `application/octet-stream` | Any; never exportable to a model |
| Any declared type, sniffed as `text/html` | `ErrNotMedia` (a page was fetched, not a file) |

**Probes** fill `Descriptor`, using only the standard library and `x/image`:

* images: `image.DecodeConfig` gives width and height;
* ISO-BMFF and EBML: duration, width, height, and codec four-character codes,
  bounded to a 1 MiB head read;
* PDF: the page count from the trailer, bounded;
* text: charset UTF-8.

A probe failure is never fatal for storage. It leaves the field absent.

**Images.**

* Above 40 megapixels or 16,384 pixels on a side, the image is rejected
  before any decode.
* *Record pass 25, 2026-12-22 (row G56):* an image whose header
  `DecodeConfig` cannot read (a 12-bit, lossless or arithmetic-coded JPEG,
  for one) is stored download-only: no size, no exports, no views.
* The original bytes are never recompressed or stripped (0035 H13, carried).
* There is no transfer compression in `hfsc/1`.

**Derivations** go through `hfsc.Deriver`:

* The built-in **image deriver** uses stdlib decoders, `x/image/webp` (still
  images; an animated WebP view is unsupported, `isError`), and `x/image/draw`
  with Catmull-Rom scaling.
* JPEG EXIF Orientation (tag 0x0112) is read with a small bounded parser and
  applied, so views are upright.
* Output is JPEG at quality 85, or PNG when there is alpha. A GIF gives its
  first frame.
* A derivation is refused if width × height × 8 bytes exceeds 256 MiB.
* Results are cached by (digest, preset), charged to the source's class pool,
  and published with `DerivedFrom` set (0039 A6).
* *Record pass 22, 2026-12-22 (row G46):* `(*Store).Derive` (section 3) runs
  every derivation and owns the cache, the one-at-a-time limit of section 5,
  the pool charge and `EventDerived`. `media` supplies the image deriver
  through `Options.Derivers`; it neither caches nor publishes.
* *Record pass 24, 2026-12-22 (row G51):* the pool a view is charged to is
  persisted with each publication, so a restart keeps a view in its source's
  pool.
* *Record pass 25, 2026-12-22 (rows G53, G54, G56, G57):* the image
  deriver's presets are `fit-512`, `fit-1024` and `fit-1568`, the views
  `hfsc_export` names (section 10). A view whose publication fails is
  removed at once. A download-only source is never derived. A panic in the
  image deriver is recovered as `not_media`, and `FuzzDerive` fuzzes it.

**Video, extensible** (owner ruling, row P7):

* The engine stores, probes, links, and part-serves video.
* MCP has no video content type, so a model consumes video only through a
  **registered video deriver**. Its contract is: presets `keyframes-4`,
  `keyframes-9`, and `contact-sheet`; the output is images; and it is an
  opt-in external process under
  [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md).
* `media` ships the interface and a contract test, not an implementation.
* Without a deriver, a video is stored and linked for the host or the user,
  and the model sees its descriptor (duration, dimensions, codec).

### 12. Safe HTTP source (package `httpsrc`)

~~`httpsrc.New(httpsrc.Options) *Fetcher`~~ *record pass 25, 2026-12-22 (row
G55):* `httpsrc.New(httpsrc.Options) (*Fetcher, error)`, then
`(*Fetcher).Open(ctx, rawURL string, accept hfsc.MediaClass) (*Response, error)`.
The `Response` body is already wrapped in `hfsc.ContextReader`.

| Concern | Mechanism |
| :--- | :--- |
| SSRF and DNS rebinding | `net.Dialer.ControlContext` checks the **actual** dialed IP: `addr.Unmap()`, then `IsGlobalUnicast() && !IsPrivate()`, then not in a table generated from the IANA IPv4 and IPv6 special-purpose registries. That table includes 0.0.0.0/8, 100.64.0.0/10, 192.0.0.0/24, 198.18.0.0/15, 240.0.0.0/4, the documentation ranges, `::/96`, `64:ff9b::/96`, `64:ff9b:1::/48`, `100::/64`, `2001::/32` (Teredo), `2002::/16` (6to4), `fec0::/10`, and the embedded-IPv4 forms. Each prefix has a test |
| Schemes and ports | `http`/`https` only, no userinfo, ports 80 and 443 unless configured; URL ≤ 4 KiB; headers ≤ 64 KiB |
| Redirects | `CheckRedirect`: at most 5, each revalidated, no `https`→`http` downgrade |
| Proxies and credentials | `Transport.Proxy = nil`; no cookie jar |
| Timeouts | From the class deadline: dial 10 s, TLS 10 s, headers 30 s, no-progress 30 s. No shorter `http.Client.Timeout` (0039 F9) |
| Not media | A `text/html` response or sniff gives `ErrNotMedia`, so a DuckDuckGo watch page fails cleanly (review R15) |
| Size | A `Content-Length` above `MaxSize` is rejected before `begin`. Bytes are counted regardless, and byte `MaxSize+1` aborts |
| Encoding | `Accept-Encoding: identity`; an unexpected `Content-Encoding` is rejected |
| Integrity | The request sends `Want-Repr-Digest: sha-256=10`. A `Repr-Digest` (RFC 9530) is verified against the whole object at EOF. `Content-Digest` is checked per response only, and never treated as a whole-object proof on a resumed response |
| Resume | One resume after a mid-body failure, only with a **strong** `ETag`, via `Range` plus `If-Range`. A `206` must have a `Content-Range` whose start equals the offset and whose complete length is unchanged. ~~A `200` reply discards the prefix and restarts once, within the deadline.~~ *Record pass 22, 2026-12-22 (row N4):* a `200` reply to the resume fails the body read with an error wrapping `httpsrc.ErrRestart`; the bytes already given to the upload cannot be taken back, so the upload aborts, and the caller retries the whole fetch and ingest once, with a new operation key, inside the same class deadline. Otherwise abort, with no append onto an old prefix (0039) |

*Record pass 22, 2026-12-22 (owner ruling on the P4 record review, verbatim: "Accept all eight (Recommended)"; rows N4
and N9 to N18):* every line of the table above has a row and a test. N9 to N15 pin schemes, ports, userinfo and the URL
and header bounds; redirect targets; proxies and cookies; the four timeouts; `Content-Length` over `MaxSize`;
`Content-Encoding`; and TLS. N16 keeps every URL out of `httpsrc`'s errors and logs, because a signed URL's query is a
credential. N17 fixes that no option admits a private or special-purpose address (L1 already forbids an environment read). N18
refuses an image or video fetch whose response declares `application/octet-stream` or no type, with `media_type`.
*Record pass 25, 2026-12-22 (the P4 full code review; owner rulings, verbatim: "Pass 4: all five (Recommended)" and "Export classes; pause timer while unread (Recommended)"; rows G55, G58, G59, N16):* `New` refuses a policy whose `MaxSize` or `Deadline` is zero or less, and the body's size bound cannot overflow. `ErrBlocked`, `ErrTLS`, `ErrStalled`, `ErrDowngrade`, `ErrEncoding` and `ErrStatus` are exported, so an adopter can tell a refusal no retry can fix from a network failure. The no-progress timer runs only while a read waits. A redirect whose `Location` does not parse is refused with `hfsc.ErrInvalid`, and its value is never quoted.
TLS verification is always on. The fetcher has four test seams, all unexported fields of `Fetcher`, set only from
`_test.go` files of package `httpsrc` and nil (production behaviour) otherwise:

| Seam | Production value | Used by |
| :--- | :--- | :--- |
| `lookup`, the DNS resolver: `func(ctx context.Context, host string) ([]netip.Addr, error)` | `net.DefaultResolver.LookupNetIP(ctx, "ip", host)` | `TestRebinding` (a name whose lookup answers `127.0.0.1`, or `::ffff:10.0.0.1`: refused at the dial, before any connection); N10's redirect cases. The dial guard still checks the dialed address, never the name |
| `dialGuard`, the loopback exemption of PLAN P4 | nil: the guard of N1 applies to every dial | Tests that need an `httptest` server on loopback; `TestDialGuardPrefixes`, `TestRebinding` and N17's test run with it nil |
| `rootCAs`, a `*x509.CertPool` | nil: the system roots | N15: an `httptest` TLS server's certificate trusted in tests only |
| `timeouts`, the dial, TLS, headers and no-progress durations | 10 s, 10 s, 30 s, 30 s | N12, as G28's broker seam: no test waits 30 s |

~~**Open (for the owner; record pass 22).** The text says the table is "generated from the IANA IPv4 and IPv6
special-purpose registries", and the PLAN puts "the generator and its generated table" under `fleet/hfsc/httpsrc/**`.
Neither says whether the generator reads a committed snapshot of the registries or fetches them. P4's generator step
waits for that ruling; every other P4 step does not.~~ *Closed, record pass 23, 2026-12-22 (owner ruling, verbatim:
"Committed snapshot (Recommended)"; row G48):* the generator reads only dated snapshots of the two registries' CSV
files, committed under `fleet/hfsc/httpsrc/testdata`; it never fetches. A test regenerates the table from the
snapshots and fails on any difference from the committed table. Refreshing the snapshots is a documented manual step.

**Single-flight at ingest.** `hfsc.Store` collapses concurrent identical
ingests, keyed by (source key, policy), with `x/sync/singleflight`:

* One transfer runs, under a context detached from any single waiter and
  bounded by ~~the longest waiter deadline~~ *record pass 10, 2026-12-20:* the
  class `Policy.Deadline`, counted from the flight's start. The key includes
  the policy, so every waiter shares that deadline; a waiter's own context
  bounds only its wait. (The P1 code review found the built code used the
  class deadline; the record is amended to match, because a deadline that
  grows as waiters join would let one waiter extend a transfer the others
  share.)
* Every waiter gets the shared digest and its **own** `Publish`. *Record
  pass 24, 2026-12-22 (row G52):* that publication carries the media type
  and probe the flight validated, which are the waiter's own declared type
  because the key includes it; the object keeps its type and probe in
  `.parts`, so no publication copies them from another.
* One waiter's cancellation releases only that waiter. A failing leader gives
  every waiter the typed error, with no retry storm (0039 A9, row N5).
* *Record pass 10, 2026-12-20:* the transfer is started through `IngestFrom`
  (section 3, row N8): the flight opens and owns the reader. When the last
  waiter leaves, the flight is cancelled and forgotten; a waiter that arrives
  later starts a new flight with its own singleflight key and never joins a
  call bound to the cancelled context (row N7).

### 13. Observability and privacy

* **Events.** `Options.Observer` receives `Event` values
  (`Event.Kind` enum in Appendix A.2), plus `slog` debug records for state
  transitions. A CSSA adapter (0038) consumes `Observer` later.
* **Counters** cover logical, fetched, transferred, and physically written
  bytes; deduplication and single-flight hits; refusals; expiries; the sweeper
  backlog; dead-instance reclaims; uncertain outcomes; and export bytes.
* **No identifiers in telemetry.** No digest, URI, name, path, grant, or byte
  ever appears in a metric label, log value, error string, or CSSA record.
  Broker sockets never pass through MagicTools' raw frame logging.
* **Grant redaction on the stdio path** (crypto review C4). The grant crosses
  the **stdio** pipe inside `tools/call`, not the broker socket. Today
  `internal/client/transport.go:190` logs every outgoing raw frame at trace
  level. `internal/logging/logging.go:111-118` fans the default logger out to
  `GlobalLogBuffer`, which feeds the model-callable `get_internal_logs`, and
  to the MCP log bridge. Therefore:
  * The grant is inserted at the last step before the outbound request is
    encoded, and held in no structure that outlives the send.
  * Every frame tap **redacts before formatting**. The value of
    `_meta["io.github.maccavelli/hfscGrant"]` becomes `"[REDACTED]"`, in both
    directions and at every level, including error-level decode remnants. A
    frame that cannot be parsed for redaction is not logged; only its length
    and method are. *Record pass 5, second set, 2026-12-15 (row G9):* this
    redaction is by key, so it does not cover a grant quoted inside an error
    text, such as go-sdk's invalid-params reply (v1.8.0
    `mcp/shared.go:349`), which carries no `_meta` key. That case is G9's
    scrub by value.
  * Before forwarding a child result upstream, the broker removes any
    `io.github.maccavelli/hfscGrant` member from its `_meta`, and refuses with
    an `isError` any result whose encoded bytes contain the call's secret
    string (one `bytes.Contains`).
  * The secret is held in an unexported type whose `String`, `GoString`,
    `Format`, `LogValue` and JSON marshalling all produce `[REDACTED]`. Only
    the broker's send path encodes the real value.
* **Canaries.** Unique byte and grant canaries are asserted absent from
  logs, events, errors, proxy history, caches, and CSSA.

### 14. MagicTools as broker; legacy retirement

* **Primary and secondary** (owner ruling, 2026-12-13, row P10). The
  **primary** is the MagicTools instance whose primary-endpoint bind
  (`internal/ipc` `ListenPrimary`: the Unix socket, or the named pipe that
  `go-winio` creates with `FILE_CREATE`) succeeds. The role is decided
  **before the first child spawn** and does not change for the life of the
  process. Every other instance is a **secondary**: one whose bind fails for
  any reason, a second instance that finds the endpoint taken, and any
  stdio-mode instance, which never binds it. There is **no promotion**: when
  the primary exits, a running secondary stays a secondary, and so do the
  children it spawns afterwards (row A23).
* **Boot order** (row L7). At HEAD, service mode spawns its children before
  it binds the primary endpoint, and a bind failure is only logged
  (grounding, "Primary role and spawning"). Phase P6 moves `ipc.ListenPrimary`
  ahead of `startBackgroundWorkers` and `executeBootSequence` in
  `startHTTPMode`, so the role is known when the first child is spawned. On
  the primary, the `hfsc.Store` is opened and the broker listener bound after
  the primary bind and before that first spawn, so the first child can be
  given `MCP_HFSC_ENDPOINT`. A bind failure still lets the instance run, as a
  secondary. *Record pass 2, 2026-12-15 (row I3):* the lines P6 edits in
  `main.go` (`startHTTPMode` `:520`, `:528-536`, and the spawn environment)
  are not the lines 0050-REPORT names for its removal (`:77`, `:462`,
  `:1581-1635`). P6 re-grounds `main.go` when it starts, whether or not that
  removal has landed, and never edits it while another change to it is in
  flight.
* **Broker.** The primary opens one `hfsc.Store` (namespace
  `mcp-server-magictools`) and serves it with `broker.Server`. It passes
  `MCP_HFSC_ENDPOINT` to the children it spawns, and mints grants per
  section 9. It registers the resource templates and tools under authority
  `magictools`. If its `Store` or broker fails to start, it stays primary
  in degraded mode: it keeps the primary endpoint, runs no broker, its
  children get no HFSC endpoint, the failure is logged and counted, and
  without a `Store` an oversize text block becomes an `isError` naming the
  24,000-byte limit (owner ruling, 2026-12-13; row A24).
* **Secondaries** (row A22). A secondary opens its own `hfsc.Store` in its own
  instance directory (4), for its Tier-1 replacement below, and serves its own
  links, resources and tools under authority `magictools`. It runs no broker
  and mints no grants, and its children get no endpoint (degraded mode, 9).
  A stdio-mode MagicTools is always a secondary, so its children never get
  grants.
* **No pre-S4 binding.** MagicTools' HFSC phase P6 lands together with the
  runtime migration (0043 S4; row P12), so its URIs and tools are registered
  through go-mcp-lib from the start.
* **Tier-1 replacement.** This replaces `interceptTier1Native` (review R19):
  * The trigger is a TextContent block over `Proxy.MaxResponseBytes`
    (24,000).
  * That oversize **text block** is ingested as a `text` or `json` object
    and replaced by a link plus a summary of at most 2,000 bytes.
  * `structuredContent` and its declared `outputSchema` are **never**
    replaced, truncated, or diverted.
  * A structured result too large for the frame fails per request (FA21) as
    an `isError` that names a link to the full text, if one was made.
  * No bulk content enters CSSA.
  * *Record pass 2, 2026-12-15.* Two live facts the first pass did not name
    bound this replacement. (1) `interceptTier1Native` runs today only for
    tools matching the configured `ringBufferTargets` (`proxyIsRingBufferTarget`,
    `proxy_pipeline_helpers.go:95`; no default is set); every other oversize
    text block is centre-truncated by `applyResponseByteCap`. Which tools the
    replacement covers, and what becomes of `ringBufferTargets`, is row U5
    ~~(**open**)~~. (2) A second diversion, for presentation-owned tools, replaces
    structured content over 24,000 bytes with a raw-store pointer
    (`proxy_service.go:468-477`), against the rule above that structured
    content is never diverted. Whether P6 removes it is row U6 ~~(**open**)~~.
  * *Record pass 3, 2026-12-15 (rows U5, U6).* U5 is decided, option (a),
    by the owner's ruling A24 and the 2026-12-11 request: the replacement
    covers every proxied tool that is neither squeeze-bypassed nor
    presentation-owned, `ringBufferTargets` and `proxyIsRingBufferTarget` are
    retired (a key still in a config file is ignored on load), and without a
    `Store` A24's `isError` applies. U6 is decided by the owner, "Remove it
    (Recommended)": P6 removes the diversion at `proxy_service.go:468-477`,
    so structured content is never altered, as this section and a declared
    `outputSchema` require; a structured result too large for the frame
    fails per FA21 as an `isError`. The cost: a presentation-owned result
    between 24,000 bytes and the frame reaches the transcript whole. The
    owner-accepted follow-up: if structured results grow large, those tools
    get a link-returning companion tool or schema; structured output is
    never stripped.
  * *Record pass 2 (row I5):* the four HFSC tools are added to the native
    tool inventory of a serving process (M16) at whatever count exists when
    P6 lands: 18 at `f7aa23c`, 14 if 0050-REPORT's removal lands first. The
    inventory lock and title and annotation tests gain the four rows.
* **Retired** after the replacement tests pass:
  * `internal/hfsc` and `internal/util/hfsc`;
  * the `HFSC_STREAM`/`HFSC_FINALIZE` branch in `lifecycle.go`;
  * `interceptTier2HFSC` and the `hfsc_stream` metadata trap;
  * `Proxy.Tier2Timeout`;
  * any `mcplib/hfsc` use;
  * the legacy `artifacts` directory (4);
  * *record pass 2 (rows U4, U7):* the `orphan_stream_ttl_minutes` setting
    (`Intelligence.OrphanStreamTTL`, its patch field, YAML writer, restart
    notice, template line and wizard prompt), which drives nothing; and the
    never-started `StartCleanupSweep`. The telemetry counters
    `HFSCReassemblySuccesses`, `HFSCReassemblyFails`, `HFSCSweptStale` and
    `HFSCActiveStreams`, which only the legacy registry writes (two of them
    nothing writes), lose their writer with it; whether they are deleted or
    replaced, and what the dashboard shows, is row U3 ~~(**open**)~~;
  * *record pass 3, 2026-12-15 (rows U3, U8):* those four counters, the
    `hfsc_*` snapshot keys and the dashboard's HFSC cards and rows, removed
    (owner ruling, "Remove cards, drop 7's HFSC (Recommended)"). 0046's
    `hfsccssa` metrics (`artifact.transfer.*`) replace them when CSSA cuts
    MagicTools over (0046 step 2, phase CS4). 0025's Phase 7 no longer wires
    `HFSCReassemblyFails` or `HFSCSweptStale` or starts the sweep; P6's
    deletion of the registry discharges 0025's row E2.

  *Record pass 2 (rows U1, U2):* `HFSC_LLM_TRACE`, `handleLLMTrace` and the
  `hfsc_trace` documents are not retired here. They carry LLM-usage
  telemetry on the same prefix, not content, and 0046 retires them (its rows
  O3, O7; *record pass 3:* and Y9, which owns them, the `hfsc_trace` prune
  entry included). P1's search gate matches only the content carrier.
  *Record pass 3 (row K1):* the go-sdk log handler that routes both
  prefixes (`lifecycle.go:292-308`) is deleted once, in the S4 change that
  carries P6, so the HFSC branch and the call into `handleLLMTrace` go
  together; 0046 row Y9 says what of the trace path goes with it.

  A child that still sets `Meta.hfsc_stream` gets an `isError` result:
  "legacy HFSC is unsupported; upgrade the server" (row P8). A census of
  mcplib HFSC emitters across the fleet's repositories is a P0 step
  (0039:1423). There is no interim release with both carriers.

### 15. Adoption and sequencing

**Prerequisites** (owner direction, 2026-12-13, row P11). The owner directed:
"the /fleet extensions need to be migrated to mcp-server-magictools before
having work done in it." The move comes first:

1. **The fleet move**, stage S1 of
   [0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md),
   is the HFSC PLAN's first prerequisite. ~~No record pair for the move exists
   yet; by owner ruling the PLAN cites that report until the move's own MADR
   and PLAN are written, and then cites them.~~ 0043 decides nothing, and its
   D7 item 4 keeps the move and the runtime migration as separate record
   pairs. *Record pass 2, 2026-12-15:* **satisfied.** The move's pair is
   [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
   (`accepted`) and its PLAN (`implemented`, 2026-12-15); `fleet/v0.2.0` is
   published (peeled `f26781a`), and go-mcp-lib removed its copy
   (`23c8bca`). The PLAN cites 0048, not 0043.
2. **No HFSC phase starts until the move is done**, P0 included: P0
   re-grounds the cited lines ~~at the relocated paths~~ in this repository.
   *Record pass 2:* nothing this record cites under `internal/` or `cmd/`
   moved; the relocated citations are `fleet/go.mod:3`,
   `fleet/diagnostics/tool.go:87` and `fleet/orchestrator/orchestrator.go:32`.
3. **Phases PS and P1–P4 need the move only.** P5 (`hfscmcp`) also waits for
   the new go-mcp-lib core tag, S2 (0043-REPORT D4; D6 "S1; S2 for the
   adapters"). *Record pass 2:* PS and P1–P4 are unblocked. Whether P5 waits
   for a core tag, and in what order, is row F7 ~~(**open**)~~: `v0.1.0` already
   has every runtime call `hfscmcp` needs except the two result helpers.
   *Record pass 3, 2026-12-15:* P5 waits. Row F7 is ruled "go-mcp-lib v0.2.0
   first" (item 5).
4. *Record pass 2:* **Rulings before acceptance.** ~~Rows F5, F7, U3, U5 and
   U6 are open; the record stays `proposed` until the owner rules them, and
   the PLAN is written after.~~ *Record pass 3, 2026-12-15:* all five are
   decided (F5, F7, U3 and U6 by the owner, U5 by A24 and the 2026-12-11
   request). No row is open; the owner accepted the record on 2026-12-15
   (see "Amendment 2026-12-15: record pass 3"), and the PLAN is written next.
5. *Record pass 3, 2026-12-15 (row F7):* **go-mcp-lib core `v0.2.0` is a
   hard prerequisite of P5.** A go-mcp-lib record, go-mcp-lib's own and
   **not yet written**, ships `ImageResult` and `ResourceLinkResult` (on
   go-mcp-lib's `main` since `2773211`) and cuts core `v0.2.0`. It lifts the
   hub's go-mcp-lib pause for that purpose only. P5 does not start until
   that record is accepted and `v0.2.0` is tagged and pushed; P5's first
   step moves `fleet/go.mod` to it. PS and P1–P4 do not wait for it.
   *Record pass 4, 2026-12-15:* that record is go-mcp-lib's
   `docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md`,
    being amended with its rulings O2 and O3 (rows G4, G5). The gate stands:
    0024 accepted, `v0.2.0` tagged and pushed, before P5.
    *Record pass 6, 2026-12-17:* 0024 is `accepted`. Its PLAN's Phase 0 has
    run; ~~Phase 1 has not. go-mcp-lib's commits since `23c8bca` are
    documentation only, and~~ `v0.2.0` is not tagged. The gate is unchanged.
    *Record pass 7, 2026-12-18:* the struck words are stale. At go-mcp-lib's
    `main` `ee7a367` (equal to `origin/main`, in no tag), 0024's execution
    record has Phases 0 to 2 done and Phase 3 not exited, and
    `mcp.ResourceError` (`mcp/resource_error.go:24`) and
    `transport.StdioWithLimits` (`transport/transport.go:33`) exist. `v0.2.0`
    is still not tagged. The gate is unchanged.
6. *Record pass 4, 2026-12-15 (rows G4, G5):* **stop rule on 0024's final
   design.** Rows M2, M3, M5, M7, M8, F7 and P3 and the `readMax` formula
   (10) assume that 0024 lifts its 4 MiB codec bound on whole results and
   resource reads, on encode and decode, so that the frame size governs
   (O2); rows A6 and M9, the `-32602` resource error (10) and A.4's resource
   error `data` assume `mcp.ResourceError(uri)` emitting `-32602` with
   `data: {"uri"}` (O3). If 0024 as accepted and tagged differs from either,
   P5 stops until this record is amended. *Record pass 4, 2026-12-15,
   second set:* 0024's O5 (a), the frame governing with a fixed 64 MiB
   construction ceiling, and O6 (a), the 2,097,152-value inbound cap, meet
   this assumption, so the rule does not fire on them (10, "The stop rule
   does not fire on O5 (a) or O6 (a)").
7. *Record pass 4, 2026-12-15 (rows G2, G6):* **P7 is dropped** from this
   record and its PLAN (owner ruling "Defer to its own pair
   (Recommended)"). Read grants and `hfsc.route` stay reserved, `route`
   returns `-32601`, and a later greenfield MADR and PLAN design them when
   they are needed. P8 does not depend on P7.
8. *Record pass 5, 2026-12-15 (row G8):* **go-mcp-lib's pre-observation
   hook record is a hard prerequisite of P5**, beside item 5. P5 does not
   start until that record is accepted and the release that carries the
   hook is tagged and pushed; ~~whether that release is `v0.2.0` or a later
   tag is that record's open question, and~~ P5's first step moves
   `fleet/go.mod` to whichever tag carries both item 5's helpers and the
   hook. PS and P1–P4 do not wait for it. *Record pass 5, second set,
   2026-12-15:* the record is go-mcp-lib's
   `docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md`, and its
   H26 ruling, "Fold into v0.2.0 (Recommended)", puts the hook in `v0.2.0`
   with 0024, so items 5 and 8 wait for the same tag. Under H26's fallback
   (0025's build stops, 0024 tags alone), `v0.2.0` meets item 5 only, and
   G8 needs `v0.3.0`.

**Order.** It follows 0043-REPORT D6: S1 relocate fleet, S2 a new go-mcp-lib
core tag, S3 the CSSA and HFSC engines (this record covers HFSC and, in phase
PS, the shared packages; CSSA is 0046), S4 MagicTools' runtime migration, S5
sub-server adoption. HFSC's engine phases (PS, P1–P5) land before S4; its
MagicTools phase P6 lands together with S4 (owner ruling, 2026-12-13, row
P12; 0043 D3 allowed either).
0046's foundation step cites phase PS rather than building the shared
packages itself (owner ruling, 2026-12-13, row P9).

*Record pass 2, 2026-12-15 (state of the order).* S1 is done (0048). S2, a
new go-mcp-lib core tag, has not happened: go-mcp-lib's tags are `v0.1.0` and
`fleet/v0.1.0` only, and it is go-mcp-lib's own record (row F7). S3 is
unblocked for PS and P1–P4. S4, MagicTools' runtime migration, has no record
yet; P6 lands with it (P12) ~~and needs rows F5, U3, U5 and U6 ruled~~. S5,
sub-server adoption, starts with duckduckgo, whose work the owner has held
(row F8). The next `fleet/v*` tag is this record's after P5, unless a 0046
change tags first (row F6).

*Record pass 3, 2026-12-15 (state of the order; rows F5, F7, K1).* Rows F5,
U3, U5 and U6 are decided. S2 is now named: go-mcp-lib's own record cuts
core `v0.2.0`, a hard prerequisite of P5 (F7), and that record is not yet
written. *Record pass 6, 2026-12-17:* the record is written and
`accepted` (go-mcp-lib's 0024); it is ~~not built past Phase 0 and~~ not
tagged, so S2 is still not done and P5 still waits. *Record pass 7,
2026-12-18:* 0024 is built through Phase 2 and stopped in Phase 3 at
go-mcp-lib's `ee7a367`, still untagged; S2 is still not done. S4 is one change (K1) carrying the runtime move, the root
`require` and `replace` (F5), P6, and the one deletion of the go-sdk log
handler; it therefore waits for P5, and so for `v0.2.0`. 0046's CS4 and then
CS5 follow it. 0025's PLAN keeps Phases 6 to 8 and runs soon, with Phase 7's
HFSC half dropped (0046 row J1; row U8 here); its Phase 6 is done before
0046's CS4 (0046 row J2).

PLAN phases:

| Phase | Content |
| :--- | :--- |
| P0 | Re-ground every cited line at HEAD. In go-mcp-lib, confirm the `CallToolWithParams` `_meta` round trip, progress sending, and removal of a `_meta` key from the handler's parameters; raise requests for anything missing (rows A1, A20, M10, M12). Run the mcplib HFSC emitter census. Check jsonschema-go post-processing. Check that MagicTools' log level can reach trace in production configurations (A5). *Record pass 2, 2026-12-15:* the checks, each at the core version F7's ruling names (`v0.1.0` or the new tag), in a scratch module outside the tree with `GOWORK=off` and no `replace`: **A1**, an in-memory client and server pair, `CallToolWithParams` with `Meta.Additional["io.github.maccavelli/hfscGrant"]`, and the server handler reads the same value; **A20**, a wrapper around the tool handler deletes that key from `RequestContext.Params` (the owned snapshot, `mcp/request.go:12-15`) before the inner handler runs, and neither the inner handler's `Params` nor a middleware's `Parameters()` view shows it; **M12**, a handler sends `ServerSession.NotifyProgress` with the request's `ProgressToken` and the client receives it; and which of `ImageResult`, `ResourceLinkResult` and the protocol constructors exist at that version (F7). A failed A1, A20 or M12 check reopens that row and goes to the owner before PS ends; a go-mcp-lib change it needs is go-mcp-lib's own record. Also: `python3 scripts/fleet_boundary_check.py` exits 0 at P0's HEAD; whether 0049 has changed `internal/ipc/ipc_windows.go` (cited in 7 and L5); whether 0050-REPORT's removal has landed (rows I1 to I5 hold either way). *Record pass 3, 2026-12-15 (F7):* the checks run at go-mcp-lib's `main` commit that the `v0.2.0` record will tag; a fix they need goes into that record before its tag. P0 also records whether 0049's build has landed, because Windows primary-bind tests wait for it (K3) |
| PS | The first build phase, after the move: `fleet/internal/ipc` (Unix socket with the `0700` directory, peer UID check, temp fallback and `run/endpoint`; `go-winio` named pipe with the DACL-only descriptor; pre-auth admission as a listener setting), `fleet/internal/frame` (the length-prefixed codec, ceilings checked before allocation, fuzzed), and `fleet/internal/handshake` (A.6 with HFSC's labels and transcript, vectors V1 and V2, the injectivity plant). Built with HFSC's settings (4 KiB / 2 MiB, 8 slots evicting the oldest, no queue). Rows W3, W7, A15, A17, P9, P11, and the socket side of S14; L5, L6 and A18 natively in P8. Covered by gate L3. 0046 cites this phase. *Record pass 2:* opens with 0048's `module-path` case, not a new test (P11); adds `x/sys` and `go-winio` to `fleet/go.mod` (F2); copies no HFSC source unchanged, because the sender `internal/util/hfsc/dispatch.go` imports go-sdk (`:22`) and `no-direct-go-sdk` fails any fleet package that does (0048 B5). *Record pass 7, 2026-12-18 (G10):* also builds the non-zero admission queue as a listener setting, with its tests and plants, so 0046's CS2 configures CSSA's values without editing `fleet/internal/`; HFSC keeps no queue |
| P1 | `hfsc` engine: instances, store, journal, retention, pools, `FS`, clock |
| P2 | `wire`: DTOs per Appendix A, schemas, golden fixtures, fuzzed params (the frame codec is PS's) |
| P3 | `broker` and `remote` on the PS packages: `jsonrpc` and `spool`, grants, reconnect |
| P4 | `media` (validator, probes, image deriver) and `httpsrc` |
| P5 | `hfscmcp`: links, resources, parts, the four tools, `Deliver`, progress. *Record pass 2:* at the core version of row F7; ends with the `fleet/v0.3.0` tag and its CHANGELOG entry (F6) and the consumer smoke extended to the HFSC packages (F4). *Record pass 3:* starts only after go-mcp-lib's `v0.2.0` record is accepted and the tag pushed (F7), and its first step moves `fleet/go.mod` to `v0.2.0`; the tag is `fleet/v0.3.0`, or `fleet/v0.4.0` if 0046's tag is cut first, and its entry lists any CSSA package present as "unstable, unreleased" (K2). *Record pass 5, 2026-12-15 (G8):* also waits for go-mcp-lib's pre-observation hook record, accepted, with the release carrying the hook tagged and pushed (prerequisite 8); `hfscmcp` strips the grant through that hook. *Record pass 5, second set, 2026-12-15:* that is go-mcp-lib's `v0.2.0` (H26), or `v0.3.0` under H26's fallback; `hfscmcp` registers the grant key with `RedactMeta` and reads it with `RedactedMeta` (G8) |
| P6 | MagicTools broker, registry opt-in, Tier-1 replacement, legacy retirement. Moves `ipc.ListenPrimary` ahead of the boot sequence that spawns children, and gives secondaries their own `Store` (14; rows A22, A23, L7, P10). Adds the root module's requirement on the fleet module and records the `go mod graph` change (2; row L8). *Record pass 2:* by row F5's mechanism, with S4; applies rows U3 to U7 and I1 to I5. *Record pass 3:* inside the one S4 change of row K1, with the root `require` and `replace` and B3's amendment (F5); applies U8, deletes the go-sdk log handler once (K1), adds `MCP_HFSC_ENDPOINT` to the spawn environment (K1), and builds K3's isolation gate. *Record pass 5, second set, 2026-12-15:* the broker's scrub by value of child error frames and error texts (G9) |
| ~~P7~~ | ~~Read grants and routing between sub-servers (`hfsc.route`)~~ *Record pass 4, 2026-12-15 (rows G2, G6):* dropped by owner ruling, "Defer to its own pair (Recommended)". Read grants and `hfsc.route` stay reserved (`route` is `-32601`, built and tested in P3); a later greenfield record pair designs them |
| P8 | Benchmarks and native qualification on all three OSes; defaults amended here if needed. *Record pass 3 (K4):* each earlier phase already passed natively where it added `_windows.go` code, so P8 adds only the second-account runs (A18, L5) and the benchmarks. *Record pass 4 (G2):* P8 follows P6 and does not wait on P7, which is dropped |
| P9 | *Record pass 32, 2026-12-24:* view lifecycle in `fleet/hfsc`: `Extend` and `Revoke` as they meet derived publications (rows G81 to G83; *record pass 33, 2026-12-24:* decided). It starts only after the owner approves the PLAN's Phase P9; it depends on no other phase of this record, and its code reaches adopters through a fleet tag after `fleet/v0.3.0`, cut on the owner's word |

*Record pass 3, 2026-12-15:* every phase follows row K4 for hosts (a phase
that adds `_windows.go` code passes natively on the Windows laptop before
its push; Linux runs go to the Linux host, never WSL) and row K3 for any test
that reaches `ipc.ListenPrimary`, `DefaultCacheDir` or `DefaultRoot` (*record
pass 4, 2026-12-15:* or any other function or helper on K3's list).

**The DuckDuckGo contract**, informed here and ruled in that repository.
*Record pass 2, 2026-12-15 (row F8):* the owner has held the duckduckgo work
("hold the duckduckgo work, we need to focus on the CSSA and HFSC refactoring
now that /fleet is migrated to magictools"). The contract below stays the
specification for when the hold lifts, and this repository still pins it with
a fake producer (P2); nothing here waits on duckduckgo, and no duckduckgo
change is part of this record's PLAN. duckduckgo still imports the old path
`github.com/maccavelli/go-mcp-lib/fleet v0.1.0` (its `go.mod:12`), requires
core `v0.1.0`, and declares `go 1.27.0` with `toolchain go1.27.4`, below the
fleet module's `go 1.27.5`; its 0018 draft is untracked and `proposed`.

* `fetch_image` and `fetch_video` accept **direct media URLs**. A watch page
  is `ErrNotMedia`.
* Both fetch through `httpsrc` and call `hfscmcp.Deliver`. When orchestrated
  with a grant, the mode is `Link`, and video uses spool when it is offered.
* Standalone, it uses its own store under
  `os.UserCacheDir()/mcp-server-duckduckgo/hfsc`. It links above
  `InlineMax` and registers the HFSC resources and tools itself (row P5).
* DuckDuckGo's 0018 F4, F5, F8, and F10 need amending in that repository
  (*record pass 2:* and its F12, which still points at 0035, now superseded
  by this record).
* This repository pins the contract with `TestDuckDuckGoConsumerContract` in
  `hfsctest` (row P2), which drives a fake producer through each bullet
  above; DuckDuckGo's own tests are ruled in its repository.

**Other servers** adopt by importing `fleet/hfsc` and `fleet/hfsc/hfscmcp`,
choosing a namespace, calling `Deliver`, and calling `RegisterTools` when
they serve their own store. *Record pass 2:* they require a published
`fleet/v*` tag that contains HFSC (`fleet/v0.3.0` or later, row F6), never a
`replace` or a workspace, and their `go` line must be at least the fleet
module's (`go 1.27.5`).

### Mapping of 0035's rows

| 0035 row | Disposition here |
| :--- | :--- |
| H1 link, not `file://` | Carried (M1) |
| H2 same index, same bytes is a no-op | Carried as the part scope (T4) |
| H3 same index, different bytes fails | Carried (T5) |
| H4 finalize retry gives the same link | Carried as the commit scope (T7) |
| H5 same SHA-256 means the same link | **Amended by owner ruling (row P6)**: deduplication shares the bytes, while each producing call gets its own publication and URI |
| H6 directory `os.TempDir()` | **Amended by the owner's 2026-12-11 request**: `os.UserCacheDir()`; temp is the last fallback (S2–S3) |
| H7 orchestrated image as a link | Carried (M1) |
| H8 blob at ≤ 10 MiB | **Amended**: within budgets derived from `FrameBytes`, over budget redirects to the manifest (M2–M3) |
| H9 shape over the threshold (open) | **Decided**: manifest and parts (M4–M5) |
| H10 262,144-byte chunks | **Amended**: the frame plan, plus spool (T1–T2) |
| H11 6-minute aligned deadlines | Carried for images; per-class deadlines added (T10) |
| H12 cap rejection | Carried per class (X3) |
| H13 images not compressed | Carried (X5) |
| H14 1-hour expiry | Carried as the default TTL, with pools and sweeping (R1–R4) |
| H15 harness scratch directory (open) | **Retired**: no harness paths, links only |
| H16 audit fan-out, mcplib 0019 | Out of scope (1) |
| H17 numeric cap (open) | **Decided** per class (6); the numbers are owner-ruled (P4) |
| H18 ≤ 24,000 bytes skips HFSC | **Amended**: `DeliveryPolicy` (M8) |

### State table

Every decided row names its test. The PLAN must first see each test fail on a
planted defect (scratch copy, never the tree).

*Record pass 3, 2026-12-15:* rows F5, F7, U3, U5 and U6 are decided, each
keeping its former options struck in its outcome cell; row U8 is new; rows
K1 to K4, a letter new to this table, carry a missing-case review's items
M1, M2, M5 and M6 (review IDs; this table's M rows are unrelated). A test
cell that says "verified by" names the record whose change runs the check,
so the PLAN can map it; "the S4 record" is not yet written. No row is open.

*Record pass 4, 2026-12-15:* rows G1 to G6, a letter new to this table, are
added at its end: G1 to G5 decided (G1, G2, G4 and G5 by owner ruling, G3
under the standing live-service rule), G6 out of scope. G1 to G3 carry a
PLAN review's items of the same IDs; G4 and G5 carry go-mcp-lib 0024's
rulings O2 and O3 (its IDs; this table's O1 is unrelated). Rows X10, A6,
A12, M2, M3, M5, M7, M8, M9, F2, F7, L3, P3 and K3 are annotated, each with
the G row that changes it. No row is open. *Record pass 4, 2026-12-15,
second set:* row G7 (a reader frame smaller than the sender's, go-mcp-lib
0024 V47) is added, decided; rows M2 and M6 (the escaping scan), G4 (its
test transport), and K3 and G3 (fourteen variables; seven functions and nine
helpers) are annotated. No row is open.

*Record pass 5, 2026-12-15:* row G8 (where `hfscmcp` strips the grant,
owner ruling "Ask go-mcp-lib for a hook") is added at the table's end,
decided; rows A1 and A20 are annotated with it. No row is open.
*Record pass 5, second set, 2026-12-15:* G8 is rewritten for go-mcp-lib
0025's rulings H02 and H26 (`RedactMeta`, `RedactedMeta`, `v0.2.0`); row G9
(go-sdk's invalid-params reply quoting the grant, go-mcp-lib 0025's ruling
H12; its ID, not this record's 0035 mapping's H12) is added, decided; rows
A5 and A20 are annotated with them. 158 rows, 154 decided, 4 out of scope.
No row is open.

*Record pass 7, 2026-12-18:* row G10 (a non-zero pre-auth admission queue
in PS, owner ruling "Implement the queue in PS now (Recommended)") is added
at the table's end, decided; rows W7 and P9 are annotated with it, and row
L6 carries the owner's ruling on its plant ("Write the plant as mapped
(Recommended)"). 159 rows, 155 decided, 4 out of scope. No row is open.

*Record pass 8, 2026-12-19:* rows G11 (fleet's listener `Close` with an
`Accept` in flight), G12 (the same in the root module, through a test seam)
and G13 (fleet's `x/sync` raised to the root's version) are added at the
table's end, decided by the owner's rulings on the PLAN's Phase PS pass 7
deviation 1 and pass 8's first attempt. 162 rows, 158 decided, 4 out of
scope. No row is open.

*Record pass 12, 2026-12-22:* rows G15 (`ErrInvalid` exported), G16
(`wire.Decode` replaces its target) and G17 (a zero-length `ReadResult` only
with `eof`) are added at the table's end, decided by the owner's rulings on
the PLAN's "Follow-ups P3 must decide". The counts above are not recomputed
(record pass 11's note). No row is open.

*Record pass 13, 2026-12-22:* rows G18 (`Store.RunDir`), G19 (the engine's spool API), G20 (T13's fallback: abort,
then begin again) and G21 (the broker's frame-memory reservation) are added at the table's end, decided by the owner's
rulings on the PLAN's Phase P3 pass 1 open cases 1 to 4; row T13 is annotated with G20. G21 carries one builder's call
the ruling did not cover, marked in its cell for the owner to confirm. No row is open.

*Record pass 14, 2026-12-22:* the owner confirmed the P3 pass 2 builder's calls, verbatim: "Confirm as built (Recommended)" (G21's frame handling, now confirmed in its cell) and "Confirm all (Recommended)" (the other calls). They are recorded as rows G22 (grant limits: `media_type`, `quota_exceeded`, the byte ceiling), G23 (the broker's `Options` and `Endpoint()`), G24 (receipt `uploadId`, malformed envelope, no `spoolPath` on `jsonrpc`) and G25 (`remote`'s request ordering and `SourceKey` handling). Each row names the test that pins it where one exists; where none does, the row says so, and that gap is open for the owner's direction, not written here.

*Record pass 15, 2026-12-22:* the owner's rulings on the PLAN's Phase P3 pass 3 (verbatim: "Pass 3: add the tests
(Recommended)" on G22 to G25's untested behaviours; "Broker reads the Store's policies (Recommended)" on G23's
mismatch; "Fix in the engine (Recommended)" on row S6 under concurrency). Row S18 (two commits of one digest at once)
is added after S17, decided; S6 is annotated with it. G23's outcome is amended (`broker.Options.Policies` dropped; the
broker reads `(*Store).Policies()`). G22 to G25's test cells name the pinning tests and plants that replace their
"no pinning test yet" notes. No row is open.

*Record pass 16, 2026-12-22:* the owner's rulings on the P3 code review (the PLAN's Phase P3 pass 5; verbatim: "Pass 5:
all five (Recommended)" and "Windows plant + reconnect (Recommended)"). Rows G26 (a spool upload charged against the
grant ceiling), G27 (`remote` aborts at the broker after a local failure), G28 (the no-progress bound on a frame body),
G29 (a Windows spool file its producer still holds), G30 (the spool copy honours its context) and G31 (`Status`
reconnects once) are added at the table's end, decided; rows A4, T3 (its Windows plant) and T9 are annotated. No row is
open.

*Record pass 17, 2026-12-22:* the owner's ruling on the pass 5 delta review (the PLAN's Phase P3 pass 6; verbatim: "Pass
6: fix it (Recommended)"). Rows G32 (the broker resolves an uncertain spool commit and keeps its charge, key and
publication) and G33 (`reconnect` re-checks a session another caller restored) are added at the table's end, decided;
rows T17 and G30 are annotated. No row is open.

*Record pass 19, 2026-12-22:* the owner's ruling on the pass 6 delta review's open question (the PLAN's Phase P3 pass 7; verbatim: "Re-check at expiry"). Row G43 (an uncertain spool commit left unresolved is asked of the engine again at its class deadline) is added at the table's end, decided; rows G32 and T17 are annotated. No row is open.

*Record pass 21, 2026-12-22:* the owner's ruling on the independent review of the shared handshake contract (0046's row
A27; verbatim: "Accept all seven (Recommended)"). Row G44 (a panic in a protocol hook) is added at the table's end,
decided. Rows G35 (the label rule), G37 (`usable` is `found && UsableHello`), G38 (echo closes on an unlisted or
repeated entry), G41 (a protocol's `Authorize` re-reads its table) and G42 (null, and the schema against the decoder)
are amended, each with its test and plant. The other three cases are 0046's rows A28, A29 and A24. No row is open.

*Record pass 22, 2026-12-22:* the owner's rulings on the P4 record review (verbatim: "Accept all eight (Recommended)"
and "start HFSC P4 alongside CS2"). Rows G45 (the validator reads the staged object; `not_media`), G46
(`(*Store).Derive`) and G47 (`NameFromOrigin`) are added at the table's end, and rows N9 to N18 after N8, all
decided; row N4 is amended (`httpsrc.ErrRestart`). No row is open. One question that is not a row is open for the
owner: whether the IANA table's generator reads a committed snapshot (section 12).

*Record pass 23, 2026-12-22:* the owner's two rulings on the questions the recording of pass 22 left (verbatim:
"Committed snapshot (Recommended)" and "Adopters' test, named (Recommended)"). Row G48 (the IANA generator reads only
a committed, dated snapshot) closes section 12's open question; row G49 names N4's caller-retry test and the adopter
that owes it. Both are added at the table's end, decided. No row is open.

*Record pass 24, 2026-12-22:* the owner's rulings on the PLAN's Phase P4 passes 1 and 2 (verbatim: "for HFSC x/image,
i want to raise root the the current version, and pin both the root and hfsc to it", then "Accept x/mod v0.43.0 too
(Recommended)"; "Persist the pool (Recommended)"; "Store type on the object (Recommended)"). Rows G50 (the root and
fleet pins), G51 (a view's pool persisted with its publication) and G52 (the media type and probe kept on the object, a
defect present since P1) are added at the table's end, decided; rows N5 and F2 are annotated. No row is open.

*Record pass 25, 2026-12-22:* the owner's rulings on the PLAN's Phase P4 full code review (verbatim: "Pass 4: all five (Recommended)", "Fail closed: download-only (Recommended)", "Recover + fuzz Derive (Recommended)" and "Export classes; pause timer while unread (Recommended)"). Rows G53 (the image presets are section 10's), G54 (a view whose publication fails is released at once), G55 (`httpsrc`'s `MaxSize` overflow and `New`'s policy check), G56 (an image whose header does not read is download-only), G57 (a decoder panic in `Derive` is `not_media`; `FuzzDerive`), G58 (`httpsrc`'s exported refusal classes) and G59 (the no-progress timer runs only while a read waits) are added at the table's end, decided; rows G51 (its admission test), N12, N16 (an unparsable redirect `Location`), X4, X11 and O1 are annotated. No row is open.

*Record pass 25, follow-up, 2026-12-22 (owner rulings, verbatim: "Class and preset only (Recommended)" and "All four types (Recommended)"):* O1's exception is withdrawn and G57's record carries the class and the preset only; G56's four types are confirmed.

*Record pass 26, 2026-12-22:* the owner's rulings on the PLAN's Phase P5 pass 1 open cases (verbatim: "Name it hfscmcp.Live", "Descriptor.Audience + Options.Principal (Recommended)", "hfsctest _test.go files only (Recommended)" and "-32603, no bytes (Recommended)"). Rows G60 (`hfscmcp.Live`, the producer's setup call), G61 (`Descriptor.Audience` and `Options.Principal`), G62 (go-mcp-lib in `hfsctest`'s `_test.go` files only) and G63 (a part that fails its digest: `-32603`, no bytes) are added at the table's end, decided; rows G8, M16, A6, M5, L3, P2 and G49 (owed by P6) are annotated. Recounted at this pass, with G64: 231 rows, 227 decided, 4 out of scope. No row is open. ~~One question that is not a row is open for the owner: how a second `Live` on one server is refused (G60).~~ *Ruled the same day (owner, verbatim: "Fail the request (Recommended)"):* row G64 (a second `Live` fails each request with `-32603`) is added after G63, decided.

*Record pass 27, 2026-12-23:* the owner's rulings on the P5 record review (verbatim: "Stop P5 for a record review"; then, on the review's four questions, "Fix all of them (Recommended)", "Print it, fix it, include ipc (Recommended)", "Trim G7 and G4 (Recommended)" and "Empty audience = public, test G63 tools (Recommended)"). Rows G65 (an empty audience restricts no reader) and G66 (a Linux socket path of 108 bytes takes the temp fallback) are added at the table's end, decided; rows A6, G4, G7 and G63 are annotated (G63's two tool tests; G4's and G7's transfers trimmed, their properties unchanged). Recounted at this pass: 233 rows, 229 decided, 4 out of scope. No row is open.

*Record pass 28, 2026-12-23:* the owner's rulings on the P5 code review and on record review 2 (verbatim: "Stop for a record review"; "Inherit the requested publication's (Recommended)"; "Fix all in pass 7"; "Inherit expiry; new Preview row (Recommended)"; "Single-scan semantics (Recommended)"; "All 14 rows; defensive noted (Recommended)"; "Extend M8; malformed grant = A8 error (Recommended)"). Rows G67 (a view takes the requested publication's audience and expiry), G68 (Preview), G69 (a malformed grant under an endpoint), G70 (`hfsc_find`'s single scan), G71 (`hfsc_export`'s view path) and G72 (the BSD socket path limit) are added at the table's end, decided; rows M8 and K2 are amended; rows A8, G60, M14, M12, M9, A6, M6, M11, M7, M1, M4 and G4 are annotated with the tests of the 14 decided lines no test reached. Recounted at this pass: 239 rows, 235 decided, 4 out of scope. No row is open; G68's one open question (whether the broker route's skip is logged) is not a row, as record pass 26's was not.

*Record pass 29, 2026-12-23:* the owner's rulings on P5 pass 7's open case and builder's calls (verbatim: "Add Options.Logger (Recommended)"; "Confirm all four (Recommended)"). Row G73 (`Options.Logger`, and the broker route's logged skip) and rows G74 to G77 (pass 7's four confirmed calls: the BSD limit, `Publish` with `DerivedFrom`, the export view's two leases, `Inline` with video and audio) are added at the table's end, decided; G68's open question is ruled. Recounted at this pass: 244 rows, 240 decided, 4 out of scope. No row is open.

*Record pass 30, 2026-12-24:* the owner's ruling on 0046's CS2 part (b) pass 1, stop 4 (verbatim: "Build lock; add ipc name setting (Recommended)"). Rows G78 (the additive endpoint name, HFSC's names kept when it is empty), G79 (the platform path limits checked on the named path) and G80 (a name that is not one path or pipe component refused) are added at the table's end, decided. Recounted at this pass: 247 rows, 243 decided, 4 out of scope. No row is open.

*Record pass 31, 2026-12-24:* the owner's rulings on 0046's missing-case review of its CS2 part (b): its minor item M3 (verbatim: "All as recommended (Recommended)") and the name rule's confirmation (verbatim: "Confirm, count runs in the cap"). Row G80 is amended: `hfsc` and `broker` are reserved. No row is added. Recounted at this pass: 247 rows, 243 decided, 4 out of scope. No row is open.

*Record pass 32, 2026-12-24:* the two engine follow-ups of the P5 pass 7-8 code review (the PLAN's Phase P5 pass 8 follow-up): `Extend` on a view, and `Revoke` of a view's source. No row decides either, so rows G81 (`Extend` on a derived publication), G82 (a derived publication once its source is revoked) and G83 (the source link both need) are added at the table's end, **open**, each with three outcomes, the recommended one first. No owner ruling is recorded in this pass. Recounted at this pass: 250 rows, 243 decided, 4 out of scope, 3 open. With a row open, this record's status is `proposed` until the owner rules on G81 to G83.

*Record pass 33, 2026-12-24:* the owner's rulings on G81 to G83 (verbatim: "Cap at the source (Recommended)"; "View refuses reads (Recommended)"; "Persist the source ID (Recommended)"). The three rows are rewritten as decided, each with its test and plants; the outcomes not chosen stay as one-line notes. Recounted at this pass: 250 rows, 246 decided, 4 out of scope. No row is open; the status returns to `accepted`.

*Record pass 34, 2026-12-24:* the owner's ruling on the P9 code review's follow-up (verbatim: "Pass 3: check the chain (Recommended)"). Row G84 is added, decided, with its test and plants. Recounted at this pass: 251 rows, 247 decided, 4 out of scope, 0 open; the status stays `accepted`.

| ID | Condition | Outcome | Test |
| :--- | :--- | :--- | :--- |
| S1 | `Options.Root` set | decided — used after an ownership and permission check | `TestNewExplicitRoot` |
| S2 | Default root on each OS | decided — `<UserCacheDir>/<namespace>/hfsc` | `TestDefaultRootPerOS` (native ×3) |
| S3 | `UserCacheDir` fails; then home unknown | decided — `~/.cache/…`, then temp with `userTag`, durability `ephemeral`. *Record pass 11, 2026-12-20:* the labels are unchanged; their meaning is section 4's amended **Durability** (row S17): `process` is the cache root, `ephemeral` the temp fallback an OS cleaner may empty | `TestRootFallbackChain` (unchanged; it already pins the label to the root class) |
| S4 | Two processes on one namespace | decided — separate instance directories; neither blocks the other | `TestTwoInstancesOneNamespace` |
| S5 | Symlink or reparse point, escaping **or** inside the root | decided — escape refused by `os.Root`; leaf `Lstat` refuses non-regular files | `TestRootEscapeRefused`, `TestInRootSymlinkRefused` |
| S6 | Same digest committed twice in one instance | decided — one object file (hard link, no replace), two publications. *Record pass 15, 2026-12-22:* the two commits at once are row S18 | `TestDedupTwoPublications` |
| S7 | Crash before step 3, between 3–4, 4–5, and 5–6 | decided — before 3: staging deleted, uncertain; 3–4: rolled back; 4–5: completed from the journal; 5–6: receipt served. *Record pass 11, 2026-12-20:* these are crash clean-up outcomes that keep the tree consistent; they are not a promise that a client can read a recovered object after a restart (row S17). The row and its test stand | `TestRecoveryAtEachCommitStep` (fault-injected; unchanged, it asserts tree state, not client reads) |
| S8 | Free space under the floor | decided — `ErrQuota` before any byte | `TestFreeSpaceFloor` |
| S9 | Resolved root exists but is read-only or unwritable | decided — next fallback; the write probe decides | `TestUnwritableRootFallsBack` |
| S10 | ENOSPC during write, commit, or journal write | decided — upload aborted; no publication; reservations released | `TestENOSPCMidTransfer` (fault-injected FS) |
| S11 | `VERSION` newer or unknown | decided — `New` fails without touching the tree; a missing `VERSION` on an empty root is written | `TestLayoutVersionGate` |
| S12 | Dead instance directory (lock free) | decided — reclaimed per the rules in 4; a locked one is never touched | `TestDeadInstanceReclaimed` |
| S13 | Corrupted object (part digest mismatch on read) | decided — `ErrIntegrity`; the publication is marked unavailable | `TestReadVerifiesParts` |
| S14 | Dead instance whose socket is in the temp fallback (the macOS default, 7); its recorded path is outside `os.TempDir()`, does not match the `hfsc-` pattern, is a symbolic link, has another owner or a mode other than `0700`, or holds more than the socket | decided — the directory recorded in `run/endpoint` is removed after the `Lstat` owner and mode checks in 4 (the socket, then the empty directory); a path or directory that fails any check is left in place and counted; a live instance removes its own at broker shutdown | `TestDeadInstanceTempSocketReclaimed` |
| S15 | A commit of a digest whose object a sweep has marked for removal and is deleting (record pass 10, 2026-12-20; the P1 code review's blocker 1, scenarios A and B) | decided (owner ruling, 2026-12-20, verbatim: "Fix pass 3 (Recommended)"; the option: "removeObject only deletes the record it marked, reserveCommit returns busy while removing") — the commit's reservation returns `ErrBusy` with a retry hint: no new record and no reference is taken while the marked record is `removing`; the sweep then removes the object and returns that record's own charge, and a retry commits it afresh. After retaking the lock, the removal drops the index entry only if it is still the record it marked, and removes the `.parts` file only then | `TestSweepVersusDedupCommit` (scenario A: an `Ingest` from inside `beforeRemove` neither loses a committed object nor leaks the charge), `TestHeldReservationVersusRemove` (scenario B: no nil dereference in `finishCommit`), `TestRemoveKeepsAReplacedRecord`; *test cell annotated 2026-12-20 (P2 step 0, no change to the decision):* also `TestRetriedIngestAfterSweepUnlock` |
| S16 | The janitor runs while another process's new instance is between creating its `LOCK` and locking it (record pass 10; the review's finding 3) | decided (owner ruling, 2026-12-20, as S15: "the janitor race") — a new instance creates its lock file under a temporary name (`LOCK.new`), locks it, and only then renames it to `LOCK`, so the janitor never finds an unlocked `LOCK` in a starting instance; a reopened instance locks its existing `LOCK` as before. A directory left without a `LOCK` (a crash before the rename) is never reclaimed, as before this row (a follow-up in the PLAN) | `TestJanitorSparesAStartingInstance` |
| S17 | What the `process` durability class promises (record pass 11, 2026-12-20; the PLAN's follow-up (a): section 4's statements contradicted each other) | decided (owner ruling, 2026-12-20, verbatim: "Redefine `process` honestly (Recommended)") — `process` means stored under the cache root, out of reach of OS temp cleaners, and lasting as long as the issuing process (up to the TTL); it promises nothing across a restart, and start-up recovery only cleans up after a crash. ~~A committed object survives a process restart.~~ `ephemeral` is the same without the cache root's protection from temp cleaners. No API, wire field or enum value changes: `Receipt.Durability` and `WireReceipt.durability` carry `process` or `ephemeral` with this meaning | No P1 test changes (none asserts survival across a restart). New (P5, with `hfscmcp`, or a follow-up beside P2): `TestDurabilityDocumentedMeaning` pins the doc comments and tool descriptions to the amended wording (no "survives a restart" claim); P6 checks the same on the four tool descriptions and the dashboard text |
| S18 | Same digest committed by two uploads at once in one instance (row S6 under concurrency; record pass 15, 2026-12-22; the PLAN's Phase P3 pass 3, result 2: `place` links the staging file to the object path and only then writes the digest's `.parts`, `fleet/hfsc/upload.go:720-746` in P3's working tree, so a second committer whose link meets the new object reads `.parts` in `sameObject`, `:757-771`, before it exists and fails `integrity_failure`; 20 of 20 rounds on the engine, 10 of 10 through `broker` and `remote`) | decided (owner ruling, 2026-12-22, verbatim: "Fix in the engine (Recommended)") — both commits succeed: one object file, two publications, the second reported deduplicated, as S6. Step 4 (`place`) is serialized per digest: a committer takes its digest's place lock before the link and releases it after the staging file is removed and the directory synced, so a second committer's link, or its `Lstat` on the rename path, sees either no object or an object whose `.parts` is written. Commits of different digests do not wait on each other. Chosen over writing `.parts` before the link, because that order would rewrite the `.parts` of an object that already exists and may be under read (a deduplicating commit), and a crash between the two writes would leave a `.parts` with no object, a state section 4's recovery (row S7) does not name; serializing keeps step 4's order and every on-disk state S7 and S15 pin | `TestDedupConcurrentCommits` (`fleet/hfsc`): through two test seams, the first committer stops between its link and its `.parts` write and starts the second commit, and goes on only once the second waits on the digest's place lock (no wall-clock wait decides); both receipts, one deduplicated, the same digest, one object file, `Usage` 1 object and 2 publications. `TestConcurrentSameBytesOverBroker` (`remote`): ten rounds, each two `remote.Client`s committing the same bytes at once through one broker, every commit succeeding with one object. Plants, in scratch copies: the place lock removed (`TestDedupConcurrentCommits` and, separately, `TestConcurrentSameBytesOverBroker`) |
| R1 | Publication past `ExpiresAt` | decided — every new open, stat, and read is unavailable (uniform) | `TestExpiredUnavailable` (synctest) |
| R2 | Read in progress at expiry or revocation | decided — finishes within its lease, then closes | `TestLeaseOutlivesExpiryAndRevoke` |
| R3 | Host never calls `Run` | decided — lazy batches still enforce the TTL and quotas | `TestLazySweepWithoutRun` |
| R4 | A pool is full | decided — admissions to that pool refused; other pools unaffected; no early eviction | `TestPoolIsolation` |
| R5 | TTL outside [1 min, MaxTTL]; `Extend` past `MaxTTL` | decided — clamped; the descriptor shows the effective expiry | `TestTTLClampAndExtend` |
| R6 | Wall clock moved backwards after a restart | decided — expiries never extend (injected clock) | `TestClockRollbackNoExtension` |
| R7 | One audience fills a pool | decided — capped at 50 %; others still admitted | `TestPerAudienceShare` |
| R8 | `Extend` copies a publication record, then `Revoke` sets its revoked flag before the `Extend` writes (record pass 10, 2026-12-20; the review's minor finding) | decided (owner ruling, 2026-12-20, as S15: "record writes under the lock") — `Revoke` and `Extend` write the publication record while holding the store lock, so an older copy can never overwrite the revoked flag on disk | `TestExtendCannotUndoRevoke` |
| R9 | An object delete fails with an error other than absence and other than a Windows sharing violation (EACCES, for example) (record pass 10; the review's minor finding) | decided (owner ruling, 2026-12-20, as S15: "the EACCES quota leak") — the index entry and its quota charge are kept, the read-only attribute is restored, and a later sweep retries the delete; ~~the entry and its charge were dropped while the file stayed on disk~~. A sharing violation is also kept, and counted pending (row L5) | `TestRemoveErrorKeepsCharge` (Linux and macOS) |
| T1 | Frame plan | decided — first match in the table in 6; a producer may lower the part size or window | `TestFramePlanTable` |
| T2 | Spool chosen | decided — copy while hashing, `.parts` written | `TestSpoolCopyVerifies` |
| T3 | Spool producer writes after commit | decided — committed bytes unaffected | `TestSpoolLateWriteIgnored`. *Record pass 16, 2026-12-22 (owner ruling, verbatim: "Windows plant + reconnect (Recommended)"):* its Windows leg (the producer closes before `commit`; the path must not open after it) gets its own plant, `goos` windows: the spool file left at its path after the copy (`drop` closing the engine's descriptor without removing the file); T3's Linux and macOS plant is unchanged |
| T4 | Part replay, same bytes | decided — no-op; no I/O or quota change | `TestPartReplayNoop` |
| T5 | Part replay, different bytes | decided — `integrity_failure`, nothing appended | `TestPartConflict` |
| T6 | Wrong offset or stale epoch | decided — `offset_conflict` or `stale_epoch`; no mutation | `TestOffsetAndEpochFencing` |
| T7 | Commit retried after a lost response | decided — same receipt | `TestCommitRetrySameReceipt` |
| T8 | Source returns n>0 and a non-EOF error | decided — abort; no receipt, no link | `TestSourceErrorNeverCommits` |
| T9 | Connection lost after commit was sent: broker alive, or the grant gone (revoked, or a store restart in process) | decided — alive: reconnect, the newest session wins, `Status` resolves. Gone: the server proof fails to verify; `ErrUncertain` if a commit was sent, `ErrUnavailable` otherwise; an `isError` result, no re-run. *Record pass 16, 2026-12-22 (G31):* `Status` also reconnects once when the broker closed the session underneath it | `TestUncertainBrokerAliveAndRestarted`, `TestClientFailureMapping`, `TestNewestSessionWins`; *record pass 16:* `TestStatusReconnectsAfterBrokerClose` (G31) |
| T10 | Class deadlines | decided — 6, 10, and 30 minutes, shared by both ends (injected clock and `net.Pipe`) | `TestClassDeadlines` |
| T11 | Fourth concurrent upload | decided — `busy` with `retryAfterMs`; no waiting goroutine | `TestFourthUploadBusy` |
| T12 | Zero-byte object | decided — no writes; empty digest; valid publication | `TestZeroByteObject` |
| T13 | Spool negotiated but the path is unusable (container, sandbox, other user) | decided — the producer reports it before any byte; same operation falls back to `jsonrpc`. *Record pass 13, 2026-12-22 (G20):* it reports it with `hfsc.abort`, `reason` `cancelled`, then `hfsc.begin` with the same operation key and `profile` `jsonrpc`; the aborted allocation freed the key | `TestSpoolFallbackBeforeFirstByte` (native on the three hosts) |
| T14 | Spool copy space | decided — twice the size is reserved until staging is released | `TestSpoolDoubleReservation` |
| T15 | Context cancelled while the source `Read` blocks | decided — `ContextReader` closes the source, and the upload aborts within 1 s of cancellation; a bare reader is documented to block until its own I/O returns | `TestBlockedSourceCancels` |
| T16 | Concurrent identical `begin` | decided — one allocation, one reservation | `TestConcurrentBegin` |
| T17 | Context cancelled during commit | decided — commit completes or rolls back as one unit; the caller gets `ErrUncertain`, and `Status` resolves it. *Record pass 17, 2026-12-22 (G32):* the broker, the caller of a spool commit, resolves an `ErrUncertain` from the engine through `Status` and never treats it as an abort. *Record pass 19, 2026-12-22 (G43):* an allocation left unresolved is asked of the engine again at its class deadline before it is refunded | `TestCancelDuringCommit`; *record pass 17:* `TestUncertainSpoolCommitKeepsCharge` (`broker`, G32); *record pass 19:* `TestUncertainExpiryRechecksEngine` (`broker`, G43) |
| T18 | Spool producer swaps the staging path, for example for a symlink to another object | decided — the broker reads only from its own descriptor; the commit fails its size or digest check; no bytes cross audiences | `TestSpoolPathSwapIgnored` |
| W1 | Duplicate member, invalid UTF-8, unknown member, depth > 32 | decided — rejected before dispatch | `TestWireRejectsMalformed`, `FuzzFrameDecode` |
| W2 | Non-zero padding bits, or embedded CR or LF in part data | decided — rejected (`Strict` plus the exact-length check) | `TestStrictBase64CRLF` |
| W3 | Length prefix above the ceiling | decided — connection closed before allocation | `TestFrameCeilingBeforeAlloc` |
| W4 | Generated schemas or DTOs differ from Appendix A | decided — golden test fails | `TestSchemasMatchAppendixA` |
| W5 | JSON-RPC batch | decided — `-32600` | `TestBatchRejected` |
| W6 | Notification (no `id`) | decided — connection closed | `TestNotificationClosesConnection` |
| W7 | Pre-auth connection flood, or any deviation from hello-then-auth (another method, a notification, a batch, a second hello, a frame over 4 KiB, no first frame within 2 s) | decided — at most 8 pending, with the oldest evicted; each deviation closes the connection; 10 s to authenticate. *Record pass 7, 2026-12-18:* this is HFSC's queue-0 setting; a listener with a non-zero queue is G10 | `TestPreAuthStateMachine`, `TestPreAuthEvictOldest`, `FuzzHello`, `FuzzAuth` |
| A1 | Grant sent in params `_meta` and received | decided — `CallToolWithParams` with `RequestMetaObject.Additional`; P0 proves the round trip, and the row reopens if it fails (*record pass 2:* P0's check is specified in 15, at the core version of F7). *Record pass 5, 2026-12-15 (G8):* the grant still reaches `hfscmcp` and the tool's delivery path when go-mcp-lib's pre-observation hook strips it from every layer's view (*record pass 5, second set:* through `RedactedMeta`, G8) | `TestGrantRoundTripParamsMeta` |
| A2 | Forged server proof | decided — the client refuses before sending its proof | `TestClientVerifiesServerFirst` |
| A3 | Unknown, replayed, expired, revoked, exhausted, or currently attached grant | decided — the hello response is computed by the same code (dummy key) and has the same shape, selection and lengths; a failed auth closes identically with no response; no allocation | `TestGrantUnknownIndistinguishable`, `TestUnknownGrantSameCodePath` |
| A4 | Grant ceiling exceeded | decided — `too_large` at begin or at the first excess byte. *Record pass 16, 2026-12-22 (G26):* for a spool upload, at `commit`, before `Spool.Commit` is called | `TestGrantCeiling` (*record pass 16:* with a spool leg, G26) |
| A5 | Grant appears in a log, event, error, frame tap, or result, with the log level at **trace**; a child echoes its request `_meta` into its result and stderr | decided — never. Taps redact before formatting; the echoed key is removed and a result containing the secret is refused. The canary is checked in the log file, Badger, `GlobalLogBuffer`, the ring buffer, the MCP log bridge, `get_internal_logs` output, proxy history, and results. *Record pass 5, second set, 2026-12-15 (G9):* the key-based tap redaction does not reach a grant quoted inside a child's error text; the broker's scrub by value does (G9) | `TestGrantCanaryAbsent` (trace level; *record pass 5, second set:* with G9's decode-failure case) |
| A6 | Reader principal is not the audience | decided — `-32602` with the uniform `data`. *Record pass 4 (G5):* built with `mcp.ResourceError(uri)` (go-mcp-lib 0024 O3, core `v0.2.0`). *Record pass 26, 2026-12-22 (G61):* the audience is `hfsc.Descriptor.Audience`; the principal is `hfscmcp.Options.Principal(ctx)`, or `Options.Audience` when `Principal` is nil. *Record pass 27, 2026-12-23 (G65):* a publication whose audience is empty is read by every principal | `TestForeignAudienceUnavailable` (*record pass 26:* with G61's cases; *record pass 27:* G65's are `TestEmptyAudienceUnrestricted`) *Record pass 28, 2026-12-23 (owner ruling, verbatim: "All 14 rows; defensive noted (Recommended)"):* `TestToolTargetsAndBusyOpen` (a tool whose open fails other than by absence, a busy lease, is `isError` naming `busy`, not "unavailable"). Plant: every open failure answered "unavailable" |
| A7 | Server not opted in, or tool not listed in the registry | decided — no grant minted (the parser is P6 work, 0036 F4) | `TestNoGrantWithoutOptIn` |
| A8 | Orchestrated authorization fails | decided — `isError`; never an inline fallback | `TestNoInlineFallbackOnAuthFailure` *Record pass 28 (G69):* a malformed grant under an endpoint is this row's failure; `TestMalformedGrantRefused` |
| A9 | Cryptographic review of the grant handshake | decided — independent strongest-tier review on 2026-12-11 (owner-requested). Verdict: accept with required changes. All 15 findings (C1–C15) are folded in, and test vector V1 was reproduced independently from the A.6 text | `TestHandshakeVectors`, `TestTranscriptInjective`, `TestProofLabelsDistinct`, `TestReplayAcrossSessions` |
| A10 | A caller's request carries `io.github.maccavelli/hfscGrant` | decided — the broker strips it before forwarding | `TestInboundGrantStripped` |
| A11 | Child without `MCP_HFSC_ENDPOINT` receives a grant | decided — ignored; standalone behaviour applies | `TestGrantIgnoredWithoutEndpoint` |
| A12 | Broker-socket `begin`, `status`, `stat`, or `read` outside the session's grant; `hfsc.attach` | decided — `unavailable` ~~(read grants come in P7)~~; `attach` is `-32601`. *Record pass 4 (G2, G6):* read grants are deferred to their own record pair, so `unavailable` holds for `hfsc/1`; `hfsc.route` is also `-32601` | `TestSessionGrantScope` (*record pass 4:* with a `route` case, G2) |
| A13 | Grant used after its `tools/call` completed (result, error, input-required, cancellation, timeout, child exit) | decided — revoked: hello behaves as for an unknown grant, sessions are closed, uncommitted uploads aborted; committed publications kept | `TestGrantRevokedAtCallEnd` |
| A14 | Grant expiry bound | decided — `expiresAt` ≤ mint + min(the call's timeout, the tool's longest class deadline) | `TestGrantExpiryBound` |
| A15 | Transcript encoding | decided — A.6 exactly; injective for list boundaries, empty lists, and order; offered and selected lists both bound | `TestHandshakeVectors`, `TestTranscriptInjective` |
| A16 | Wrong guesses of a grant's proof | decided — the session count moves only after a verified proof; ten wrong proofs leave the grant usable | `TestAttachCountAfterVerifiedProof` |
| A17 | Proof comparison | decided — `hmac.Equal` on decoded bytes only; a source scan finds no string or `bytes.Equal` comparison of proofs | `TestProofCompareConstantTime` |
| A18 | Peer that is a different user | decided — Linux and Darwin: closed by the peer UID check before any byte is read. Windows: refused by the pipe's current-user-SID DACL before a connection exists. Both checked natively in P8 with a second account | `TestPeerUIDMismatchRefused`, `TestNamedPipeSecondAccountRefused` (native) |
| A19 | Secret of 42 or 44 characters, padded, in the standard alphabet, or with non-zero trailing bits | decided — treated as no grant | `TestSecretFormat` |
| A20 | Child tool handler inspects its request `_meta` | decided — the grant key is absent; P0 confirms go-mcp-lib allows the removal, and the row reopens if it does not (*record pass 2:* unverified at `23c8bca`; the handler's `Params` is an owned snapshot, `mcp/request.go:12-15`, so a wrapper deleting the key before the inner handler is P0's check, 15; a go-mcp-lib change it needs is go-mcp-lib's record and gates P5 under F7). *Record pass 5, 2026-12-15 (G8):* P0 (pass 1, finding 1) confirmed the removal for the handler and later user links, but go-mcp-lib's `Observation`, `Authorize` and `Admission` layers run first and still see the key, and the server takes one `Observation` layer (`mcp/middleware.go:144,154` at `v0.1.0`); the removal is made through go-mcp-lib's pre-observation hook (row G8), which gates P5 (15, prerequisite 8). *Record pass 5, second set, 2026-12-15:* G8 governs this row: the key is registered with go-mcp-lib's `RedactMeta` and the delivery path reads it with `RedactedMeta`; no wrapper of `hfscmcp`'s deletes it from `RequestContext.Params`, so a plant that disables such a wrapper no longer applies | `TestChildHandlerCannotSeeGrant` (*record pass 5, second set:* the handler's `Params` has no key while `RedactedMeta` returns the grant; G8's test covers the layers) |
| A21 | Outbound `_meta` | decided — built from an allowlist; inbound `_meta` is never copied | `TestOutboundMetaAllowlist` |
| A22 | A second MagicTools instance, an instance whose primary bind failed, or a stdio-mode instance spawns children (14) | decided (owner ruling, 2026-12-13, P10) — it is a secondary: it opens its own `hfsc.Store` for its Tier-1 replacement and serves its own links, resources and tools; it runs no broker and mints no grants; its children get no `MCP_HFSC_ENDPOINT` | `TestSecondaryInstanceNoBroker` |
| A23 | The primary exits while a secondary runs; the secondary then spawns a child | decided (owner ruling, 2026-12-13, P10) — no promotion: the secondary stays a secondary, starts no broker, and the new child gets no endpoint | `TestNoPromotionWhenPrimaryExits` |
| A24 | The primary's `hfsc.Store` or `broker.Server` fails to start (unwritable root, socket or pipe bind failure, a temp-fallback path still over the limit) | decided (owner ruling, 2026-12-13) — it stays primary in degraded mode: it keeps the primary endpoint, runs no broker, and its children get no HFSC endpoint; the failure is logged and counted; without a `Store` an oversize text block becomes an `isError` naming the 24,000-byte limit; HFSC stays unavailable until the process restarts | `TestPrimaryDegradedWhenBrokerFails` |
| M1 | Initial result | decided — `ResourceLink` per 10, with the receipt's URI; no `file://` or bytes | `TestLinkShape` *Record pass 28, 2026-12-23 (owner ruling, verbatim: "All 14 rows; defensive noted (Recommended)"):* `TestLinkTitles` (a document's link title is "Document", a JSON object's "JSON"). Plants: each title changed |
| M2 | Object read within budget | decided — exact blob, or text under the escaping rule. *Record pass 4 (G4):* the budget follows `FrameBytes` above 4 MiB because 0024 lifts its codec bound (O2, `v0.2.0`). *Record pass 4, 2026-12-15:* the escaping scan counts `<`, `>`, `&`, U+2028 and U+2029 at 6 bytes (10) | `TestBlobReadExact`, `TestTextReadEscapingBudget` (*record pass 4, 2026-12-15:* with a case per character class: a valid UTF-8 object of `<`, of `&`, and of U+2028, each within the budget raw and over it escaped, is not served as text; plant: a scratch scan that counts `<`, `>`, `&`, U+2028 and U+2029 at their raw length fails it) |
| M3 | Object read over budget | decided — contents give the manifest under its own URI; no error. *Record pass 4 (G4):* "over budget" is measured against the frame, which governs once 0024 lifts its codec bound (O2, `v0.2.0`) | `TestOversizeReadReturnsManifest` |
| M4 | Manifest read | decided — Appendix A.4 shape; parts never listed | `TestManifestShape` *Record pass 28, 2026-12-23 (owner ruling, verbatim: "All 14 rows; defensive noted (Recommended)"):* `TestParseManifestRejects` (a part size that is not a power of two from 64 KiB to 8 MiB, a size outside 0 to 2^53, a wrong part template, a time that is not RFC 3339 UTC, an empty media type and a digest without `sha256:` are each refused; `manifestURI` refuses a URI that is not `mcp://`). Plants: each check removed |
| M5 | All parts read and concatenated | decided — equals the object; part digests verified. *Record pass 4 (G4):* `partSize` follows `readMax`, so parts above 4 MiB of base64 depend on 0024's lifted bound (O2, `v0.2.0`). *Record pass 26, 2026-12-22 (G63):* a part that fails its digest is never sent; the read is `-32603` with no bytes | `TestPartsConcatenate`; *record pass 26:* M5's plant is also caught by `TestCorruptPartReadFails` (G63) |
| M6 | `hfsc_read` on text with quote-heavy or control-character-heavy content (*record pass 4, 2026-12-15:* or content heavy in `<`, `>`, `&`, U+2028 or U+2029) | decided — the raw slice is shortened until escaped ≤ 20,000 bytes; the whole encoded result < 24,000. *Record pass 4, 2026-12-15:* "escaped" is section 10's scan, which counts `<`, `>`, `&`, U+2028 and U+2029 at 6 bytes | `TestReadToolEncodedBound` (*record pass 4, 2026-12-15:* with cases reading 20,000 bytes from an object of `<` and from one of U+2028, each returning a slice whose encoded form is ≤ 20,000 bytes in a result < 24,000; plant: a scratch scan that counts those characters at their raw length fails it) *Record pass 28, 2026-12-23 (owner ruling, verbatim: "All 14 rows; defensive noted (Recommended)"):* `TestReadToolEdges` (an image is `isError`; an offset inside a rune starts the slice at the next rune; an object that is not valid UTF-8 at the offset is `isError`). Plants: the class check removed; the rune skip removed; the UTF-8 check removed |
| M7 | `hfsc_export` over budget without a view | decided — `isError` naming the views. *Record pass 4 (G4):* the export budget is `FrameBytes − envelope`, which holds above 4 MiB only with 0024's lifted bound (O2, `v0.2.0`) | `TestExportOversizeNamesViews` *Record pass 28, 2026-12-23 (owner ruling, verbatim: "All 14 rows; defensive noted (Recommended)"):* `TestExportRefusals` (mode `audio` on an image; a download-only image, G56; an image of exactly `readMax` bytes, whose encoded result is over the frame: each `isError`). Plants: each of the three checks removed. The "no content form" branch (`tools.go:469`) is not reachable: go-mcp-lib `v0.2.0`'s `ContentBlockFromImageContent` and `ContentBlockFromAudioContent` refuse no input (`protocol/owned.go:857-865`; a scratch probe with empty data and an empty media type returned no error), so the PLAN lists it as defensive. *Record pass 28 (G71):* the view path is G71's |
| M8 | `Deliver` `Auto` at the byte and pixel thresholds | decided — inline only if within both; video and audio always link. *Record pass 4 (G4):* the inline `mcp.ImageResult` is checked against the frame, which governs once 0024 lifts its codec bound (O2, `v0.2.0`) *Record pass 28, 2026-12-23 (owner ruling, verbatim: "Extend M8; malformed grant = A8 error (Recommended)"):* `Inline` inlines a text, JSON or image object whose bytes are within `readMax`, whatever the class `InlineMax`; over `readMax`, for a document or binary object (no inline form), for a text that is not valid UTF-8 or escapes over the frame, for an image `mcp.ImageResult` refuses (an empty one), or when its read-back fails, it is `isError` and never a link. Video and audio link under every mode (10). Under `Auto`, an object within both thresholds whose read-back or inline form fails is delivered as a link instead, never `isError` for that; a child with no grant answers that failure (M14) | `TestDeliverAutoThresholds` *Record pass 28:* `TestDeliverInline` (`Inline`: a 2 MiB image over `InlineMax` and a text, each inlined; an object over `readMax`, a document, a binary, a text that is not valid UTF-8 and an empty image, each `isError` with no link; a video linked; a read-back refused by a busy lease `isError` "busy". `Auto`: a text within `InlineMax` that is not valid UTF-8, and one whose read-back is refused by a busy lease, each linked). Plants: `Inline` falling through to `Auto`'s rule; an `Inline` failure turned into a link; an `Auto` read-back failure returned as `isError`; the `readMax` check removed; the no-inline-form check removed; the UTF-8 check removed |
| M9 | Unknown, expired, foreign URI, or out-of-range part | decided — `-32602`, identical `data`. *Record pass 4 (G5):* built with `mcp.ResourceError(uri)` (go-mcp-lib 0024 O3, core `v0.2.0`) | `TestResourceNotFoundUniform` *Record pass 28, 2026-12-23 (owner ruling, verbatim: "All 14 rows; defensive noted (Recommended)"):* `TestToolTargetsAndBusyOpen` (a tool given a manifest or a part URI is `isError` "unavailable") and `TestURIParseRejects` (an unknown tail and an uppercase publication ID do not parse, and an uppercase ID's resource read is `-32602` with the uniform `data`). Plants: an unknown tail read as the object; uppercase hexadecimal accepted |
| M10 | Protocol-level declaration (tool `_meta`, server `extensions`) | out of scope for v1 — go-mcp-lib exposes neither (`mcp/tools.go:26-33`, `mcp/server.go:191-200`). The registry declaration (9) is used. Advertising follows a go-mcp-lib change, requested in P0 | — |
| M11 | `hfsc_find` with a pathological pattern | decided — RE2 linear time; pattern and match bounds | `TestFindBounds` *Record pass 28, 2026-12-23 (owner ruling, verbatim: "All 14 rows; defensive noted (Recommended)"):* `TestFindEdges` (an image is `isError`; a call whose context ends after the open is `isError` "cancelled"; a snippet whose window starts inside a rune starts at the next rune and is valid UTF-8; matches over the result budget at a small `FrameBytes` are `isError` "too_large"). Plants: the class check removed; the context check removed; the snippet's rune trims removed; the result check removed. *Record pass 28 (G70):* the scan semantics are G70's |
| M12 | Progress during a transfer | decided — progress notifications when `progressToken` is present; P0 confirms go-mcp-lib can send them, and the row reopens if it cannot (*record pass 2:* `ServerSession.NotifyProgress` exists at `v0.1.0`, `mcp/session.go:32`; P0 proves delivery end to end, 15) | `TestDeliverSendsProgress` *Record pass 28, 2026-12-23 (owner ruling, verbatim: "All 14 rows; defensive noted (Recommended)"):* `TestDeliverProgressTotalAndIntegerToken` (a known `spec.Size` is each notification's `total`; an integer `progressToken` is carried as that integer). Plants: `total` never set; an integer token dropped |
| M13 | Host deadline shorter than the class deadline | decided — the call is cancelled and the upload aborted; no partial link. Asynchronous delivery (the tasks extension) is out of scope for v1 | `TestHostCancelAbortsUpload` |
| M14 | Orchestrated child (`Owned()`) with no grant | decided — inline within `InlineMax`, or `isError`; never a link to its own store | `TestOwnedNoGrantNoLocalLink` *Record pass 28, 2026-12-23 (owner ruling, verbatim: "All 14 rows; defensive noted (Recommended)"):* `TestIngesterForRoutes` (under an endpoint with no grant `IngesterFor` is `ErrUnavailable`; with a grant it returns a broker client whose ingest lands in the broker's store), `TestOwnedNoGrantEdgeOver` (no grant, `Auto`, an image within `InlineMax` but over the inline edge: `isError`, no link) and `TestNoGrantInlineClassChoice` (the class `spec.Class` names, and a media type's essence before its parameters, choose the inline limit). Plants: `linkResult`'s linkable check removed; `classOfType` ignoring `spec.Class`; `essence` keeping the parameters |
| M15 | Resource caching fields | decided — `cacheScope: private`, `ttlMs: 0` (go-mcp-lib fixed); no per-result override | `TestReadCacheFields` |
| M16 | Child under a broker calls `RegisterTools` | decided — `RegisterTools` refuses when an endpoint is configured, and returns an error. *Record pass 26, 2026-12-22 (G60):* unchanged; such a child calls `hfscmcp.Live`, which registers the grant key and configures `Deliver` and `IngesterFor` under the endpoint, and registers no tool or resource | `TestNoChildHFSCTools` (*record pass 26:* and, after the child's `Live`, its server lists no `hfsc_` tool or resource template) |
| X1 | Declared essence not allowed for the class | decided — `media_type` before begin | `TestAllowlist` |
| X2 | Sniff compatibility, one case per table row in 11 | decided — accepted or `media_type` per the table | `TestSniffCompatibilityTable` |
| X3 | Counted bytes exceed `MaxSize` | decided — abort at byte `MaxSize+1` | `TestClassCap` |
| X4 | Image above 40 MP or 16,384 px | decided — rejected from `DecodeConfig`. *Record pass 25, 2026-12-22 (row G56):* a header `DecodeConfig` cannot read fails closed: the image is stored download-only | `TestPixelBomb` |
| X5 | Original image bytes | decided — unchanged | `TestOriginalUnchanged` |
| X6 | SVG declared as an image | decided — rejected | `TestSVGRejected` |
| X7 | Derived view requested twice | decided — cached; new digest; `DerivedFrom` set | `TestDerivationCached` |
| X8 | JPEG with EXIF Orientation 6 | decided — the view is upright | `TestExifOrientationApplied` |
| X9 | Derivation over 256 MiB of pixels, or an animated WebP | decided — `isError`; the original is still linkable | `TestDerivationBounds` |
| X10 | Origin-controlled name with control characters, separators, ADS syntax, or over 255 bytes | decided — sanitized per Appendix A.1 before any model-visible field. *Record pass 4 (G1):* a name derived from the origin is NFC-normalized with `golang.org/x/text/unicode/norm`; a name the host supplies is checked with `norm.NFC.IsNormalString` | `TestNameSanitized` (*record pass 4:* with G1's NFC cases) |
| X11 | Probe failure | decided — the field is absent; storage succeeds. *Record pass 25, 2026-12-22 (row G56):* an image's size that does not read also makes the image download-only | `TestProbeFailureNonFatal` |
| N1 | Any IANA special-purpose or private address, including by rebinding or embedded IPv4 | decided — refused at dial time; one test per prefix | `TestDialGuardPrefixes`, `TestRebinding` |
| N2 | More than 5 redirects, or a downgrade | decided — refused | `TestRedirectPolicy` |
| N3 | `Repr-Digest` mismatch | decided — abort, no link | `TestReprDigestMismatch` |
| N4 | Resume: strong ETag, weak ETag, wrong `Content-Range`, or `200` to a Range request | decided — per 12. *Record pass 22, 2026-12-22 (owner ruling, verbatim: "Accept all eight (Recommended)"; the P4 record review's Q5):* a `200` to the Range request cannot restart in place, because the prefix is already in the upload. The body read fails with an error wrapping the exported sentinel `httpsrc.ErrRestart`, the upload aborts, and nothing is committed. The caller retries the fetch and the ingest once, with a new operation key, inside the same class deadline; a second `ErrRestart` is final. `ErrRestart`'s doc comment states that contract. No caller in this repository fetches URLs (the adopters, row F8, fetch and retry), so the retry's own test is the adopter's. *Record pass 23, 2026-12-22:* that test is named, and its owner fixed, by row G49 | `TestResumeRules`. *Record pass 22:* its `200` case asserts `errors.Is(err, httpsrc.ErrRestart)`, and, through an `hfsc.Store` in the test, that the aborted upload left no object, charge or publication. Plants: a weak `ETag` accepted (as mapped); the `200` body appended after the old prefix; `ErrRestart` replaced by an unwrapped error |
| N5 | Concurrent identical ingests, with one waiter cancelling | decided — one transfer; separate publications; a cancelling waiter leaves the others unaffected. *Record pass 10, 2026-12-20:* through `IngestFrom` (row N8). *Record pass 24, 2026-12-22 (row G52):* each waiter's publication carries the media type and probe the flight validated for the declared type every waiter of that flight shares (the flight key includes it, `fleet/hfsc/upload.go:311`), not those of another publication of the digest | `TestSingleflightIngest`; *record pass 24:* `TestSharedIngestType` (G52) |
| N6 | URL is an HTML page (a watch page) | decided — `ErrNotMedia` | `TestWatchPageNotMedia` |
| N7 | Every waiter of a flight has left, the flight is cancelled, and a new waiter arrives while the old transfer is still running (record pass 10, 2026-12-20; the review's blocker 2, scenario C) | decided (owner ruling, 2026-12-20, as S15: "DoChan keyed per flight") — each flight has its own singleflight key (the source key, policy and a flight sequence number), so the new, never-cancelled waiter starts its own transfer and never receives the old call's `context canceled`; the old transfer aborts under its cancelled context and closes the reader it opened | `TestJoinAfterCancelledFlight` |
| N8 | Who opens and closes a shared transfer's source (record pass 10; the review's finding I3) | decided (owner ruling, 2026-12-20, verbatim: "Source factory with a SourceKey (Recommended)") — section 3 as amended: `IngestFrom` with a `SourceKey`; the flight calls the starting waiter's `Source` once, under the flight's context, and closes the reader once, after the transfer; the leader's return or cancellation closes nothing the others read; other waiters' `Source` is never called; `Ingest` with a `SourceKey` is refused | `TestSharedSourceOwnedByFlight` (and `TestSingleflightIngest`, amended) |
| N9 | A URL `httpsrc` is asked to open: a scheme other than `http` and `https` (`file`, `ftp`, `data`); userinfo (`user@`, `user:pass@`); a port other than 80 and 443 that `Options` does not list; a URL over 4 KiB; a response whose headers exceed 64 KiB (the P4 record review's Q4; record pass 22, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Accept all eight (Recommended)") — each URL case is refused by `Open` before any lookup or dial, with an error wrapping `hfsc.ErrInvalid`; a port `Options` lists is allowed; headers over 64 KiB (`Transport.MaxResponseHeaderBytes`) fail the fetch, and no `Response` is returned | `TestURLRules` (`httpsrc`; the `lookup` and dial seams count 0 calls for each refused URL; a listed port reaches the test server). Plants: the userinfo check removed; the port check removed; `MaxResponseHeaderBytes` left at Go's default |
| N10 | A redirect whose target breaks N9 (`file:///…`, `ftp://…`, userinfo, an unlisted port) or N1 (a name or literal that resolves to a refused address) (Q4; record pass 22) | decided (the same ruling) — `CheckRedirect` applies N9's rules to every target, with N9's error, and the dial guard applies N1's at the target's dial. The fetch fails, no request reaches the target, and no `Response` is returned. The count and the downgrade stay N2's | `TestRedirectTargetsRevalidated` (`httpsrc`; one case per target; the target's listener counts 0 connections; `errors.Is(err, hfsc.ErrInvalid)` for each N9 case). Plant: `CheckRedirect` checking only N2's count and downgrade |
| N11 | Proxy settings in the environment (`HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY`); a `Set-Cookie` on a response that redirects (Q4; record pass 22) | decided (the same ruling) — `Transport.Proxy` is nil, so no proxy is used whatever the environment holds; the client has no cookie jar, so no `Cookie` header is ever sent | `TestNoProxyNoCookies` (`httpsrc`; `t.Setenv` points the three variables at a counting listener, which sees 0 connections; a redirect that sets a cookie is followed by a request with no `Cookie` header). Plants: `Transport.Proxy` set to `http.ProxyFromEnvironment`; a cookie jar on the client |
| N12 | The time bounds: a TLS handshake that does not finish, headers that do not arrive, a body that stops; a slow body that keeps making progress for longer than the headers bound (Q4; record pass 22) | decided (the same ruling) — dial 10 s, TLS 10 s, headers 30 s and no progress 30 s, from the `timeouts` seam (section 12), which `New` sets to those values; each stall fails the fetch at its own bound. The no-progress timer restarts on every read that returns bytes, so a slow, progressing body runs to the class deadline. No `http.Client.Timeout` is set (0039 F9). *Record pass 25, 2026-12-22 (row G59):* the no-progress timer runs only while a read waits on the network; time the caller spends between reads does not count | `TestFetchTimeouts` (`httpsrc`; `New`'s four values equal the record's; with the seam at 50 ms each, the three stalls each fail within twice their bound, and a body sending one byte every 30 ms for 300 ms completes). Plants: the no-progress timer not restarted on progress (*record pass 25:* re-anchored for G59: the timer armed once at the headers and never re-armed); `http.Client.Timeout` set to the headers bound |
| N13 | A response whose `Content-Length` exceeds the class `MaxSize`; one with no `Content-Length` that sends more than `MaxSize` (Q4; record pass 22) | decided (the same ruling) — the first: `Open` returns an error wrapping `hfsc.ErrTooLarge` after the headers, before any body byte is read, and no `Response`, so the caller never begins an upload. The second: the bytes are counted, and byte `MaxSize+1` aborts (X3) | `TestContentLengthOverMax` (`httpsrc`; a length of `MaxSize+1` refused at `Open` with no body read; `MaxSize` exactly accepted; a chunked body of `MaxSize+1` aborted at that byte). Plant: the length check removed, so `Open` returns a `Response` |
| N14 | A response with a `Content-Encoding` other than `identity` (`gzip`, `br`, `gzip, identity`); Go's transparent decompression (Q4; record pass 22) | decided (the same ruling) — every request sends `Accept-Encoding: identity` and `Transport.DisableCompression` is true, so no body is ever decoded; `Open` refuses any other `Content-Encoding` with an error and no `Response` | `TestContentEncodingRefused` (`httpsrc`; the request header is `identity`; the three encodings refused; an absent header and `identity` accepted). Plants: compression left on with no `Accept-Encoding` header, so a `gzip` body is decoded and accepted; the `Content-Encoding` check removed |
| N15 | TLS: a certificate that does not verify (self-signed, wrong name); a server offering only TLS 1.1; any way to turn verification off (Q4; record pass 22) | decided (the same ruling) — verification is always on: `InsecureSkipVerify` is never set, and no `Options` field carries a `*tls.Config`, a `*x509.CertPool` or a verification switch (N17's check); `MinVersion` is TLS 1.2; a failed verification fails the fetch before any request is written. Tests trust an `httptest` certificate only through the unexported `rootCAs` seam (section 12) | `TestTLSVerificationAlwaysOn` (`httpsrc`; with `rootCAs` nil an `httptest` TLS server is refused; with the seam set to its certificate it is reached; a server limited to TLS 1.1 is refused). Plants: `InsecureSkipVerify` set; `MinVersion` lowered to TLS 1.0 |
| N16 | A URL that carries a credential: userinfo, or a signed query (`?token=…`, `X-Amz-Signature=…`), in the request or in a redirect's `Location`; any error or log record of `httpsrc` (the P4 record review's Q6; record pass 22) | decided (the same ruling) — no error string and no log record of `httpsrc` contains a URL, or the host, path or query of one. Errors name the step and the rule (for example "redirect refused: scheme"); a `*url.Error` from `net/http` is unwrapped to its `Err` before `httpsrc` wraps it. A caller that needs the URL already holds it. *Record pass 25, 2026-12-22 (the P4 full code review's finding 4; owner ruling, verbatim: "Pass 4: all five (Recommended)"):* a redirect whose `Location` does not parse gave `net/http`'s `failed to parse Location header`, which quotes the whole value, query included, into the error and the debug log, and did not wrap `hfsc.ErrInvalid` (`fleet/hfsc/httpsrc/fetcher.go:198`, `guard.go:129`); it is replaced by the refusal `redirect refused: location`, wrapping `hfsc.ErrInvalid` | `TestErrorsAndLogsCarryNoURL` (`httpsrc`; canaries in the userinfo, the query and a redirect's query; every refusal of N1, N9, N10, N12 to N15 and N18, `ErrNotMedia` and `ErrRestart`; `err.Error()`, `fmt.Sprintf("%+v", err)` and every record of a capturing `slog` handler contain no canary). Plant: the `*url.Error` returned as `http.Client.Do` gives it. *Record pass 25:* two cases added, redirects to `/canarypath%zz?token=canaryquery` and `http://[canaryhost/p?token=canaryquery`, each `hfsc.ErrInvalid`. Plant: the `Location` case removed from `scrubErr` |
| N17 | A caller that wants to fetch from a private, loopback, link-local or other special-purpose address (the P4 record review's Q7; record pass 22) | decided (the same ruling) — no override exists, now or by a later option: `Options` has no field that changes the dial guard, the resolver, the transport, the dialer or TLS; the `dialGuard`, `lookup` and `rootCAs` seams are unexported and nil in production | `TestNoPrivateRangeOverride` (`httpsrc`; `Options`'s exported fields, read by reflection, equal the list the test holds, and any other field fails, naming it; a fetch of a loopback URL with every exported option set is refused at the dial). Plant: an exported `Options.AllowPrivate` that the guard honours |
| N18 | A fetch for the `image` or `video` class whose response declares `application/octet-stream`, or no `Content-Type` (the P4 record review's Q8; record pass 22) | decided (the same ruling) — refused at `Open` with an error wrapping `hfsc.ErrMediaType` (`media_type`), before any body byte, whatever the bytes would sniff as. The `binary` class still accepts `application/octet-stream` (section 11) | `TestMisdeclaredMediaTypeRefused` (`httpsrc`; image and video, each with `application/octet-stream` and with no header, refused although the body is a valid PNG or MP4; `binary` with `application/octet-stream` accepted). Plant: an image fetch falling back to the sniff when the type is `application/octet-stream` or absent |
| L1 | Import of any `fleet/hfsc/...` package | decided — no goroutines, globals, or environment reads (only `DefaultRoot` reads, when called) | `TestNoImportSideEffects` |
| L2 | `Shutdown` or `Close` concurrent with uploads and reads; a second `Run` | decided — uploads aborted; leases drained to the deadline; `Close` idempotent; `ErrRunning` | `TestShutdownDrains` (race) |
| L3 | Import cycle, runtime import in the engine, host `internal` import, unnamed dependency, in any package under `fleet/hfsc/...` or `fleet/internal/{ipc,frame,handshake}` | decided — the gate fails; it covers all three shared packages (owner ruling, 2026-12-13, P9). *Record pass 4 (G1):* the allowlist names `golang.org/x/text/unicode/norm`, for `hfsc` only. *Record pass 26, 2026-12-22 (G62):* go-mcp-lib is allowed in `hfscmcp` and in `hfsctest`'s `_test.go` files only | `TestImportBoundaries` (*record pass 26:* and `TestImportRefusedGoMCPLib`, G62) |
| L4 | Observer blocks | decided — events dropped; counted; the engine is unaffected | `TestObserverNonBlocking` |
| L5 | Windows: named-pipe endpoint, read-only attribute on objects, ~~sharing violation on delete~~ *record pass 9, 2026-12-20: delete of an object while a lease's handle is open* | decided — the pipe is created with a current-user-SID DACL (`D:(A;;GA;;;<sid>)`) and a per-generation random name; a second local account is refused by the DACL; a pre-existing pipe name fails startup (`FILE_CREATE`); native tests. *Record pass 9, 2026-12-20 (owner ruling, verbatim: "Amend L5 to Windows' real behaviour (Recommended)"; the option: "L5 asserts that an object is never removed while a live lease holds it, and that after the lease ends removal succeeds even with a handle open. The retry path stays tested through the hook. A MADR/PLAN amendment, no code risk."):* ~~a delete of an object whose lease handle is open fails with a sharing violation, and the sweep retries it~~ Go 1.27.5's `os.Root` opens files with `FILE_SHARE_DELETE` (`internal/syscall/windows/at_windows.go:156,213`) and deletes with POSIX semantics (`:366-378`), and section 4 requires `os.Root`, so a delete succeeds with a lease's handle open. The rule is therefore: an object is never removed while a live lease holds it (R2's rule, natively); once the lease has ended, removal succeeds even with its handle open; a delete that meets a real sharing violation (a foreign handle opened without `FILE_SHARE_DELETE`, set up in `TestWindowsNative` through the `beforeRemove` hook) is kept for a later sweep and removed after the handle closes; the read-only attribute is cleared before removal | `TestWindowsNative`, `TestNamedPipeSecondAccountRefused`, `TestNamedPipeSquatFailsStartup` (native). *Record pass 9:* plants, native on the Windows laptop: the read-only attribute not cleared; removal ignoring a live lease; a sharing violation not treated as retryable. Each fails `TestWindowsNative` |
| L6 | Remote client on Windows; a listener type other than a Unix socket or a named pipe | decided — remote clients refused (`FILE_PIPE_REJECT_REMOTE_CLIENTS`, set by `go-winio`); any other listener type needs an amendment; never TCP. *Record pass 7, 2026-12-18 (owner ruling, verbatim: "Write the plant as mapped (Recommended)"):* the plant is the PLAN map's, built exactly as described there: the pipe created with `windows.CreateNamedPipe` without `FILE_PIPE_REJECT_REMOTE_CLIENTS`, so the SMB loopback dial connects and the test fails; a plant that fails at startup before any dial does not prove this row | `TestNamedPipeRejectsRemote` (native) |
| L7 | Service-mode boot order: the primary bind against the first child spawn | decided (owner ruling, 2026-12-13, P10) — `ipc.ListenPrimary` runs before `startBackgroundWorkers` and `executeBootSequence`; on the primary the `Store` and broker listener are up before the first spawn, so every child it spawns gets the endpoint; a bind failure leaves a running secondary | `TestPrimaryBoundBeforeFirstSpawn` |
| L8 | The root module requires the fleet module | decided — added in the same change as 0043 S4, by the record that decides S4, and checked by P6, which lands with it (row P12); never earlier, whichever engine's MagicTools step comes first; the `go mod graph` change matches the list in 2; the move's boundary assertion 3 is amended to expect it. **Amended 2026-12-13 (go-sdk premise; More Information):** the requirement brings no go-sdk removal with it; go-sdk stays in the graph as `// indirect`, through go-mcp-lib, which keeps it permanently, and that edge is part of the expected `go mod graph` change. The move's boundary assertion 3 is `root-not-requiring-fleet` in 0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md. **Record pass 2, 2026-12-15:** the mechanism (a tag, a root-only `replace`, or a pseudo-version) is row F5, ~~open~~; the requirement is asserted by amending 0048's Python case B3 in `scripts/fleet_boundary_check.py`, which runs in CI, not by a separate Go test. **Record pass 3, 2026-12-15:** F5 is ruled (a root-only `replace => ./fleet` and a tag gate at release); the requirement lands in the one S4 change of row K1 | ~~`TestRootModuleFleetRequirement`~~ 0048's `root-not-requiring-fleet` case (B3), amended by the S4 record to assert F5's mechanism (record pass 2); plants: a root `go.mod` without the requirement, and one using a mechanism F5 did not choose, each FAIL. *Verified by the S4 record* (not yet written; record pass 3; *record pass 7, 2026-12-18:* written as [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md), its row R3, `proposed`) |
| O1 | Event and log contents | decided — no digest, URI, name, path, grant, or bytes. ~~*Record pass 25, 2026-12-22 (row G57; owner ruling, verbatim: "Recover + fuzz Derive (Recommended)"):* one exception: the warning record of a derivation that failed `not_media` names the source's digest, never its bytes~~ *Note 2026-12-22 (owner ruling, verbatim: "Class and preset only (Recommended)"):* withdrawn; there is no exception. The coordinator's brief, not the owner, had asked for the digest; O1 stands as decided, and G57's warning record carries the class and the preset only | `TestObserverRedaction` |
| P1 | Legacy carrier remains after P6 | decided — removed; a search gate finds no `HFSC_STREAM` | `TestNoLegacyCarrier` |
| P2 | DuckDuckGo image and video | decided here as the consumer contract (15); DuckDuckGo's own implementation is ruled in that repository. A fake producer in `hfsctest`: under a grant the mode is `Link`; video uses spool when it is offered; a watch page gives `not_media`; standalone, it links above `InlineMax`. *Record pass 26, 2026-12-22 (G62):* the test is a `_test.go` file of `hfsctest`, which may import go-mcp-lib; the fake producer is package code and does not | `TestDuckDuckGoConsumerContract` |
| P3 | Default numbers (frames, windows, timeouts, budgets) | decided as defaults — the frame plan, windows, timeouts and budgets equal the tables and values in 6, 7 and 10; planted by changing one default. P8's `BenchmarkTransfer*` runs, with a recorded baseline, are evidence for amending them by amendment, not the test. *Record pass 4 (G4):* the budgets in 10 are computed from `FrameBytes` above 4 MiB only with 0024's lifted codec bound (O2, `v0.2.0`) | `TestDefaultsMatchRecord` |
| P4 | Size, deadline, and quota numbers | decided (owner, 2026-12-11: "Record defaults") — the tables in 5 and 6 as written: video `MaxSize` 2,000,000,000 and 30 min; audio 200,000,000; images 50,000,000; committed 8 GiB in pools (video 4, image 2, audio 1, other 1 GiB; each audience ≤ 50 % of a pool); staging 4 GiB; TTL 1 h, at most 24 h. 0039's 1,000,000,000 / 300,000,000 were not adopted | `TestDefaultPoliciesAndQuotas` |
| P5 | Standalone delivery | decided (owner, 2026-12-11: "Own store + link") — a standalone server inlines within `InlineMax` and the inline pixel limit, and links above them to its own cache-dir store, registering the HFSC resources and tools itself. This amends DuckDuckGo 0018 F8 and 0039's 5 MiB inline proposal | `TestStandaloneDeliverLinksAboveInlineMax` |
| P6 | URI identity | decided (owner, 2026-12-11: "Opaque ID per call") — each publication has an opaque random ID, and the digest is carried in `_meta` only. Two fetches of the same bytes get two URIs over one stored object. This supersedes the digest URI from 0034 and 0035 (H5) | `TestPublicationURIOpaque` |
| P7 | Video scope | decided (owner, 2026-12-11: "Media + optional deriver") — direct media URLs only: stored, probed, linked, and part-served. A model sees video only through an opt-in external keyframe deriver under 0010. Watch pages fail with `not_media` | `TestVideoDirectMediaOnly`, `TestVideoDeriverContract` |
| P8 | Legacy child sets `Meta.hfsc_stream` after retirement | decided — `isError` "legacy HFSC is unsupported; upgrade the server" | `TestLegacyChildRejected` |
| P9 | Who builds `fleet/internal/{ipc,frame,handshake}`, and when (OQ-1) | decided (owner ruling, 2026-12-13: option A) — this record's PLAN builds them in phase PS, the first build phase after the fleet move, with HFSC's parameters and vectors V1 and V2; 0046 cites PS. Frame ceilings and pre-auth admission are per-listener settings (HFSC: 4 KiB / 2 MiB, 8 slots evicting the oldest, no queue; CSSA: its own values per 0046); the handshake is parameterised beyond the label (7). A.6 is unchanged. A second listener with other settings in the same process leaves HFSC's frame, admission and vector tests passing unchanged. *Record pass 7, 2026-12-18 (G10):* PS also builds the non-zero queue, so CSSA's own values (16 slots, a queue of 64) are settings of the same listener type; the second listener in the test has a non-zero queue. *Record pass 18, 2026-12-22 (G34 to G42):* the handshake's parameters are A.6.1's shared contract, added by 0046's CS2 under the PS amendment; A.6 is still unchanged, and HFSC's settings are the defaults | `TestHandshakeVectors`, `TestListenerSettingsIndependent` |
| P10 | What decides "primary", and what a secondary does (OQ-2) | decided (owner ruling, 2026-12-13: option A) — the primary is the instance whose primary-endpoint bind succeeds, decided before the first child spawn; every other instance (a failed bind, a second instance, stdio mode) is a secondary with its own `Store`, links, resources and tools, no broker, no grants, and children without an endpoint; no promotion (14) | `TestSecondaryInstanceNoBroker`, `TestPrimaryBoundBeforeFirstSpawn`, `TestNoPromotionWhenPrimaryExits` |
| P11 | HFSC work before the fleet move | decided (owner direction, 2026-12-13: "the /fleet extensions need to be migrated to mcp-server-magictools before having work done in it") — the move (0043-REPORT S1) is the PLAN's first prerequisite; no HFSC phase starts before it, and no HFSC work happens in go-mcp-lib's `fleet` (15). PS opens with a check that `fleet/go.mod` in this repository declares `github.com/maccavelli/mcp-server-magictools/fleet`, planted by pointing a scratch copy at go-mcp-lib's module path. **Record pass 2, 2026-12-15:** the prerequisite is met (0048 implemented; `fleet/v0.2.0` at `f26781a`). The check already exists as 0048's `module-path` case (row M1 there), run in CI's "Fleet boundary check" step (`ci.yml:162`), so PS runs that case rather than adding a Go duplicate | ~~`TestFleetModuleRelocated`~~ `python3 scripts/fleet_boundary_check.py --case module-path` (record pass 2); plant: 0048's, go-mcp-lib's module path restored in a scratch `fleet/go.mod` (`scripts/plants/0048-fleet-move.json`), `FAIL module-path` |
| P12 | Who qualifies the go-sdk v1.6.1 → v1.8.0 raise that requiring fleet brings into the MagicTools binary (0043-REPORT "SDK consequence") | decided (owner ruling, 2026-12-13, "Land with the SDK removal") — the root module's requirement on fleet lands in the same change as 0043 S4, which removes go-sdk from the binary, so no raise ships or is qualified on its own; P6 lands together with S4, and no interim go-sdk binding is built. A gate fails if the root `go.mod` requires fleet while it still requires go-sdk. **Amended 2026-12-13 (owner statement on go-sdk; More Information):** S4 does not remove go-sdk from the binary. It removes MagicTools' direct go-sdk imports; go-sdk arrives through go-mcp-lib, which keeps it permanently, so the root `go.mod` keeps go-sdk as `// indirect` and the gate above could never pass. The ruling stands otherwise: the requirement on fleet lands with S4, no raise ships before it, and no interim go-sdk binding is built. The gate becomes: no package of this repository's root or fleet module imports go-sdk directly, checked with `go list -deps -test` filtered to direct imports; enabled by the S4 record in the same change | ~~`TestFleetRequirementOnlyWithoutGoSDK`~~ `TestNoDirectGoSDKImports` (amended 2026-12-13; build tags, three GOOS and the fleet half from S1 per the record-pass-2 amendment, More Information). *Record pass 3:* the fleet half runs today (`no-direct-go-sdk`); the root half is *verified by the S4 record* (not yet written), which enables it in the S4 change of row K1 |
| F1 | Where HFSC's code lives after the move (record pass 2) | decided — `fleet/hfsc/...` and `fleet/internal/{ipc,frame,handshake}` in the nested module `github.com/maccavelli/mcp-server-magictools/fleet` (0048 M1), beside the four moved packages; only P6's MagicTools wiring is outside `fleet/`; no fleet package imports a root-module package | `fleet_boundary_check.py` `module-path` and `no-host-import`; `TestImportBoundaries` (L3); plants: a scratch `fleet/hfsc` file importing `github.com/maccavelli/mcp-server-magictools/internal/config` gives `FAIL no-host-import`; 0048's `module-path` plant |
| F2 | New direct requirements of `fleet/go.mod` (record pass 2) | decided — exactly those named in 2: `x/sys` and `go-winio` (PS), `x/sync` (P1), `jsonschema-go` (P2), `x/image` (P4), with go-mcp-lib at a released tag (F7); each lands with the first package that imports it, tidied, and, where the root also requires the module, at a version no higher than the root's; `fleet_boundary_check.py` admits them unchanged. *Record pass 4 (G1):* `x/text` (P1, `hfsc` only, at the root's version) joins the list. *Note 2026-12-20 (record pass 9, owner ruling "Accept with a dated note (Recommended)"; graph-only, see G1):* making `x/text` direct also moves `x/mod` (v0.42.0) and `x/tools` (v0.52.0) in the module graph and `fleet/go.sum`, from `x/text v0.44.0`'s own `go.mod`; neither is built into fleet on any GOOS. *Note 2026-12-22 (record pass 24, row G50; owner rulings, verbatim: "for HFSC x/image, i want to raise root the the current version, and pin both the root and hfsc to it" and "Accept x/mod v0.43.0 too (Recommended)"):* `x/image v0.49.0`, its latest release, requires `x/sys v0.51.0` and `x/text v0.45.0`, one minor above the root's; the root itself rises to them, and with them `x/mod` to `v0.43.0` (`// indirect`, built into the root binary through go-selfupdate-lib's semver check) and `x/tools` to `v0.53.0` (graph only). Fleet pins the same `x/sys` and `x/text`, plus `x/image v0.49.0`. "No higher than the root's" holds: the root moved | `TestImportBoundaries` (L3: an unnamed dependency fails) and `TestRequirementsNotAboveRoot` (reads `../go.mod` when present, skips in a module cache); 0048's `fleet-tidy` CI step (G2); plants: a scratch fleet package importing an unnamed module fails L3; a scratch `fleet/go.mod` requiring `x/sys v0.51.0` against the root's `v0.50.0` fails `TestRequirementsNotAboveRoot`; *record pass 4 (G1):* G1's `x/text` plants |
| F3 | A native or host-specific HFSC test needs a build constraint (record pass 2) | decided — no new build tag under `fleet/`: the platform is chosen by file suffix or a GOOS `//go:build` line, and a host precondition (a second account, a real Windows host) is checked at run time with `t.Skip` naming what is missing; P8's execution record shows each native test ran, not skipped, on its host | `fleet_boundary_check.py` `no-direct-go-sdk` (its build-tag rule); plant: a scratch `//go:build hfscnative` test under `fleet/hfsc` gives `FAIL no-direct-go-sdk` naming the tag |
| F4 | CI and `Makefile` coverage of the new packages (record pass 2) | decided — no new job, step or setup-go step (0048 G9, G18, G20): the fleet legs run `./...` in `fleet/`, so vet, the cgo-free test, three-GOOS lint, `make race` (`Makefile:69`, which covers `hfsc`, `broker` and `remote`), `go-native` on darwin/arm64 and windows/amd64, and the release `govulncheck` reach every new package. The phase that cuts F6's tag adds the public HFSC packages (`hfsc`, `hfsc/wire`, `hfsc/broker`, `hfsc/remote`, `hfsc/media`, `hfsc/httpsrc`, `hfsc/hfscmcp`, `hfsc/hfsctest`) to `fleet_consumer_smoke.py`'s `PACKAGES` | `ci_contract_check.py` exit 0 with its fleet cases unchanged; `fleet_consumer_smoke.py` case `consumer-build`; plants: one HFSC package dropped from the consumer's imports fails `consumer-build` (0048 G7's plant, extended); `working-directory: fleet` removed from a fleet step fails its contract case (0048 G11) |
| F5 | How the root module consumes the fleet packages (record pass 2; rows L8, P6, P12) | **decided** (owner ruling, 2026-12-15, verbatim: "Root replace + tag gate (Recommended)"; record pass 3) — the root `go.mod` carries `replace github.com/maccavelli/mcp-server-magictools/fleet => ./fleet`, and its `require` names a published `fleet/vX.Y.Z` tag (never a pseudo-version); at release, a check fails unless the required tag's `fleet/` tree equals `fleet/` at the release commit, so a release never ships fleet code that no tag holds. Both land in the one S4 change of row K1, which amends 0048's B3 (`root-not-requiring-fleet`) into "the root requires the fleet module at a published tag through exactly that `replace`" and adds the release check; that is the S4 change's job, and this record does not edit 0048. The fleet side is unchanged: no `replace` in `fleet/go.mod` (B1), no `go.work` (G17). Costs, from option (b): `go install …@version` refuses a module whose `go.mod` has a `replace` (not a documented install path today), and a fleet change on `main` reaches a release only after its tag. *Pass 2, open, its options kept (the ruling is option (b) with a tag gate added; (a) and (c) rejected):* ~~0048 forbids `go.work` (G17) and a fleet-side `replace` (B1), and leaves the root side to the S4 record. Options, recommended first: (a) **a published tag**: the root requires `fleet/vX.Y.Z`, no `replace`; B3 becomes "requires the fleet module at a released tag". Cost: every fleet change MagicTools needs is tagged first (green CI, annotated tag, the owner's push, proxy resolution: 0048 P1, P2, P8, G19) and required in a second change, so a fleet fix reaches the binary in two pushes; the binary and the adopters build the same published code. (b) **a root-only in-repository `replace`**: `require …/fleet` at the last tag plus `replace github.com/maccavelli/mcp-server-magictools/fleet => ./fleet` in the root `go.mod` only; B3 becomes "requires fleet through exactly that `replace`". Cost: one commit changes fleet and MagicTools together with no tag between, but a release can ship fleet code no tag holds, the root `go.mod` no longer says which fleet version a release contains, and `go install …@version` refuses a module whose `go.mod` has a `replace` (not a documented install path today). (c) **a pseudo-version**: the root requires a pushed commit's pseudo-version, no tag and no `replace`; B3 accepts a pseudo-version. Cost: a push before every root bump, as in (a), with no tag or CHANGELOG entry for what ships, and a released binary built from unreleased library versions~~ | B3 as the S4 change amends it, and the S4 change's release check (a case of `scripts/fleet_boundary_check.py` run before release assets are built, its name the S4 change's); plants: a root `go.mod` requiring fleet with no `replace`, one with the `replace` and a pseudo-version `require`, and one requiring fleet before S4 (B3 as today), each FAIL; a scratch release commit whose `fleet/` tree differs from the required tag's (one fleet file edited after the tag) fails the release check. *Verified by the S4 record* (not yet written) |
| F6 | Who cuts the next fleet tag, and its CHANGELOG entry (record pass 2; 0048 AF7) | decided — this record's PLAN cuts `fleet/v0.3.0` (a minor version: new packages, pre-1.0) when P5 has landed and that commit's `main` CI run is green: an annotated tag on that commit, pushed only on the owner's explicit ask (0048 P1, P8, G19), and never moved (0048 P7). `fleet/CHANGELOG.md` gains a `v0.3.0` entry in P5's last commit naming the HFSC packages, the new direct requirements (F2) and AF7's comment-only fixes (0048 AF5, AF6), without repeating the phrase `changelog-source` counts. PS to P4 cut no tag. If a 0046 change is tagged first, its entry carries AF7's mention and this record's tag is the next minor version. *Record pass 3 (K2):* the entry also lists every CSSA package present at the tagged commit as "unstable, unreleased" | ~~0048 section 7's P2 evidence for `fleet/v0.3.0` (two `ls-remote` lines; the proxy's `go list -m`; `fleet_consumer_smoke.py --version fleet/v0.3.0`, `consumer-tagged` ok); a Python read that `fleet/CHANGELOG.md` has a `v0.3.0` heading naming AF5 and AF6;~~ *record pass 3 (K2): the tag is a parameter, `<tag>` = `fleet/v0.3.0`, or `fleet/v0.4.0` if 0046's tag is cut first:* 0048 section 7's P2 evidence for `<tag>` (two `ls-remote` lines; the proxy's `go list -m`; `fleet_consumer_smoke.py --version <tag>`, `consumer-tagged` ok); a Python read that `fleet/CHANGELOG.md` has a heading for `<tag>` naming AF5 and AF6 when it is the first tag after `fleet/v0.2.0`; K2's check; `changelog-source` ok; plants: `--version fleet/v0.9.9` fails in resolution (0048's); a scratch CHANGELOG with no ~~`v0.3.0`~~ heading for `<tag>` fails the read; a scratch entry repeating the phrase gives `FAIL changelog-source` |
| F7 | The go-mcp-lib release P5 needs, and the order (record pass 2) | **decided** (owner ruling, 2026-12-15, verbatim: "go-mcp-lib v0.2.0 first"; record pass 3) — a go-mcp-lib record, go-mcp-lib's own and not yet written, ships `ImageResult` and `ResourceLinkResult` (on its `main` since `2773211`) and cuts core `v0.2.0` before P5. That record lifts the hub's go-mcp-lib pause for this purpose only. Its acceptance, its tag and the tag's push are a hard prerequisite of P5: P5 does not start before them, and its first step moves `fleet/go.mod` to `v0.2.0` (go-mcp-lib once, at a released tag, no `replace`: 0048 B1). `hfscmcp` then uses `mcp.ResourceLinkResult` and `mcp.ImageResult`, and builds audio with `protocol.ContentBlockFromAudioContent`. *Record pass 4 (G4, G5):* `v0.2.0` also carries 0024's lifted codec bound (O2), on which the inline `mcp.ImageResult` above 4 MiB depends, and `mcp.ResourceError` (O3); if 0024 as tagged differs, P5 stops until this record is amended (15, prerequisite 6). P0's go-mcp-lib checks (A1, A20, M12) run at the `main` commit that record will tag, and a fix they need goes into that record before the tag. PS and P1–P4 do not wait. This is option (a) below. *Pass 2, open, its options kept ((b) and (c) rejected):* ~~at `v0.1.0` go-mcp-lib already has every runtime call `hfscmcp` uses (`AddResourceTemplate`, `ErrorResult`, `NotifyProgress`, request `_meta`, the `protocol` content-block constructors); only `ImageResult` and `ResourceLinkResult` are newer, no audio helper exists anywhere, and A20 is unverified (10). A go-mcp-lib change or tag is go-mcp-lib's own record (0043 S2), never this repository's; 0048 B1 forbids a pseudo-version or `replace` in `fleet/go.mod`. Options, recommended first: (a) **a core tag before P5**: P0's go-mcp-lib checks (A1, A20, M12), then go-mcp-lib's own record cuts core `v0.2.0` at or after `2773211` with any fix P0 found, then `fleet/go.mod` moves to it as P5's first step, then P5 and F6's tag; PS and P1–P4 proceed meanwhile. Cost: P5 and the first HFSC tag wait on go-mcp-lib, whose work is paused except under its own records, so the owner opens one for S2; the S4 record can reuse the tag. (b) **P5 on `v0.1.0`**: `hfscmcp` builds link, image and audio blocks with the `protocol` constructors; the core bump waits for S2 on its own timeline. Cost: `hfscmcp` carries its own copy of two upstream helpers (10's "used with `mcp.ResourceLinkResult`" becomes the constructor), and a failed A20 check still makes P5 wait for a go-mcp-lib change. (c) **hold P5 and P6 until the S4 record moves the core**. Cost: no server can adopt HFSC, and no HFSC tag is cut, until MagicTools' runtime migration is decided and built~~ | P5's entry check: `fleet/go.mod` requires `github.com/maccavelli/go-mcp-lib v0.2.0`, `fleet_boundary_check.py` `requires-core-tag` ok, and `go list -m github.com/maccavelli/go-mcp-lib@v0.2.0` resolves through the proxy; `TestLinkShape` (M1) and `TestDeliverAutoThresholds` (M8, whose inline image is an `mcp.ImageResult`) built on those helpers; plants: a scratch `fleet/go.mod` left at `v0.1.0` with `hfscmcp` calling `mcp.ResourceLinkResult` fails the fleet build; a scratch `fleet/go.mod` naming a go-mcp-lib pseudo-version gives `FAIL requires-core-tag`. *Record pass 6, 2026-12-17:* the record is go-mcp-lib's 0024, `accepted`; its Phase 1 has not started and `v0.2.0` is not tagged. The gate is unchanged |
| F8 | duckduckgo's adoption of the fleet module and of HFSC (record pass 2) | out of scope — held by the owner, 2026-12-15 ("hold the duckduckgo work, we need to focus on the CSSA and HFSC refactoring now that /fleet is migrated to magictools"). Its import-path move (0048 P4), its `go` line, its 0018 amendments (F4, F5, F8, F10, F12) and its HFSC adoption are its own records once the hold lifts. The consumer contract (15) stays here, pinned by a fake producer (P2) | — |
| U1 | `HFSC_LLM_TRACE` messages, `handleLLMTrace`, the 50-entry trace ring, and the `hfsc_trace` documents (`HFSCTraceDocument`, `FlushHFSCTrace`, the Bleve mapping) (record pass 2) | out of scope — LLM-usage telemetry that shares the prefix, not content transfer. 0046 retires the receiver at S4 (its rows O3, O7), and ~~the `hfsc_trace` pruning 0050-REPORT would narrow belongs to that removal's own record~~ *record pass 3, aligned with 0046 row Y9:* 0046 owns the `hfsc_trace` documents with their prune entry, and retires them; if 0050-REPORT's removal narrows `pruneSyntheticDocs` first, Y9 checks what is left. This record neither keeps nor retires them; U2 keeps its gate off them. *Record pass 3 (K1):* the go-sdk log handler that calls `handleLLMTrace` is deleted once, in the S4 change that carries P6 | — |
| U2 | P1's legacy-carrier search gate meets the `HFSC_LLM_TRACE` prefix (record pass 2) | decided — `TestNoLegacyCarrier` matches only `HFSC_STREAM\|`, `HFSC_FINALIZE\|`, the `hfsc_stream` meta key, and the identifiers retired in 14 (`interceptTier2HFSC`, `Tier2Timeout`, `StartCleanupSweep`, the `internal/hfsc` and `internal/util/hfsc` import paths); `HFSC_LLM_TRACE`, `hfsc_trace` and `HFSCTraceDocument` do not trip it | `TestNoLegacyCarrier`; plant: a scratch file holding `HFSC_FINALIZE\|` fails, naming it; control: a scratch file holding only `HFSC_LLM_TRACE\|` passes |
| U3 | Dashboard HFSC cards and the `hfsc_*` snapshot keys after P6 retires the legacy registry (record pass 2) | **decided** (owner ruling, 2026-12-15, verbatim: "Remove cards, drop 7's HFSC (Recommended)"; record pass 3) — P6 deletes the four legacy counters (`HFSCReassemblySuccesses`, `HFSCReassemblyFails`, `HFSCSweptStale`, `HFSCActiveStreams`), the snapshot keys `hfsc_success`, `hfsc_fail`, `hfsc_swept`, `hfsc_active` and `hfsc_saturation_pct`, and the HFSC cards and rows of every renderer that reads them (`dashboard_views_ext.go` always; tab 3 of `dashboard_views_mid.go` if it still exists, I1); the "CSSA & HFSC Backplane" card loses its HFSC half. 0046's `hfsccssa` metrics (`artifact.transfer.*`, its row T4) replace them when CSSA cuts MagicTools over (0046 step 2, phase CS4). 0025's Phase 7 is cut to match (row U8). Cost: no HFSC figure on the dashboard from the S4 change until CS4. This is option (b) below. *Pass 2, open, its options kept ((a) and (c) rejected):* ~~the cards read counters only the legacy registry writes, so after P6 nothing writes them. Options, recommended first: (a) **re-point**: P6 replaces the four legacy counters with counters fed by the broker `Store`'s `Observer` (13), namely active uploads, commits, refusals, expiries and sweeper reclaims, under new snapshot keys, and the cards show those. Cost: P6 adds an observer-to-telemetry bridge and dashboard edits, and 0046's CSSA adapter (13) must read the same `Observer`. (b) **remove**: P6 deletes the legacy counters, the `hfsc_*` keys and the HFSC rows of each card; HFSC reaches the dashboard only through CSSA under 0046. Cost: no HFSC figures on the dashboard from P6 until 0046 lands. (c) **leave**: the cards and keys stay, reading counters with no writer. Cost: the dashboard shows zeros as if live until a later record~~ | `TestHFSCLegacyCountersRemoved`: no non-test Go file names the four counters or the five `hfsc_*` keys; ~~`TestDashboardHFSCKeysProduced` (I1) passes with no renderer reading an `hfsc_*` key;~~ plants: `HFSCSweptStale` restored with its snapshot key in a scratch copy fails the first~~; a scratch renderer reading `hfsc_success` fails the second~~. *Note 2026-12-30 (0063 row O16, owner ruling, verbatim: "Drop them (Recommended)"):* `TestDashboardHFSCKeysProduced` and its plant are dropped; the deletion stays shown by `TestHFSCLegacyCountersRemoved`. Known gap: no test catches a renderer left reading an `hfsc_*` key, which then shows an absent key; the owner's dashboard direction accepts it |
| U4 | `orphan_stream_ttl_minutes` (`Intelligence.OrphanStreamTTL`) (record pass 2) | decided — retired in P6 with `internal/hfsc` (14): the field, its patch field, YAML writer, restart-notice comparison, template line and wizard prompt go; it drives nothing today. Config decoding is not strict, so a file still holding the key loads and ignores it. HFSC's TTLs are the policy defaults of 5 and P4, not a setting | `TestOrphanStreamTTLRetired`: a config file holding `orphan_stream_ttl_minutes: 5` loads without error; the template and the wizard's summary omit it; no Go file names `OrphanStreamTTL`; plants: the template line restored in a scratch copy fails; a strict YAML decoder in a scratch copy fails the load |
| U5 | Which tools the Tier-1 replacement covers, and `ringBufferTargets` (record pass 2) | **decided** (record pass 3, 2026-12-15; not put to the owner, because already decided by the owner's ruling A24 of 2026-12-13 and the owner's request of 2026-12-11: "any large content data that needs to be available to LLMs on demand, provided by a standard resource link") — option (a), **every proxied tool**: any text block over `Proxy.MaxResponseBytes` from a tool neither squeeze-bypassed nor presentation-owned becomes a link plus a summary of at most 2,000 bytes; `ringBufferTargets` and `proxyIsRingBufferTarget` are retired, and a config file still holding the key loads and ignores it (decoding is not strict); without a `Store`, A24's `isError` naming the 24,000-byte limit applies. Cost, as option (a) states: a visible change for every tool, a store write per oversize result, and in A24's degraded mode an `isError` where today's text is truncated. Option (c) is dropped, not rejected on its merits: it would reopen A24. *Pass 2, open, its options kept:* ~~today only `ringBufferTargets` tools (none by default) are diverted, and every other oversize text block is centre-truncated, losing its middle. Options, recommended first: (a) **every proxied tool**: any text block over `Proxy.MaxResponseBytes` from a tool neither squeeze-bypassed nor presentation-owned becomes a link plus a summary of at most 2,000 bytes; `ringBufferTargets` is retired (a key still present is ignored on load); without a `Store`, A24's `isError` applies. Cost: a visible change for every tool (a link replaces a truncated block), a store write per oversize result, and A24's degraded mode turns a truncation into an `isError`. (b) **opt-in, as today**: `ringBufferTargets` keeps choosing which tools get a link; all others keep centre-truncation. Cost: truncation stays the default, and the key keeps a name about a ring that no longer takes bulk content. (c) **every proxied tool, truncation when degraded**: as (a), but without a `Store` the block is centre-truncated instead of A24's `isError`. Cost: reopens owner-ruled A24 on this path~~ | `TestTier1ReplacementEveryProxiedTool`: an oversize text block from a tool named in no `ringBufferTargets` becomes a link plus a summary of at most 2,000 bytes; a squeeze-bypassed and a presentation-owned tool keep today's handling; a config file holding `ringBufferTargets` loads without error; no non-test Go file names `ringBufferTargets` or `proxyIsRingBufferTarget`; `TestPrimaryDegradedWhenBrokerFails` (A24) for the no-`Store` case; plants: the replacement gated on `proxyIsRingBufferTarget` again in a scratch copy fails; centre-truncation restored for a non-target tool fails |
| U6 | Presentation-owned structured content over 24,000 bytes (`proxy_service.go:468-477`) (record pass 2) | **decided** (owner ruling, 2026-12-15, verbatim: "Remove it (Recommended)"; record pass 3) — P6 removes the diversion at `internal/handler/proxy_service.go:468-477`. Structured content is never altered, as section 14 and a declared `outputSchema` require: it passes unaltered up to the frame, and a result over the frame fails per request (FA21) as an `isError`. Cost: presentation-owned results between 24,000 bytes and the frame reach the transcript whole. Owner-accepted follow-up: if structured results grow large, those tools get a link-returning companion tool or schema, rather than having their structured output stripped. This is option (a) below. *Pass 2, open, its options kept ((b) and (c) rejected):* ~~today it goes to the raw store, `StructuredContent` is set to nil and a raw-store pointer appended, against 14's rule and a declared `outputSchema`; the raw store is otherwise out of scope (1). Options, recommended first: (a) **apply 14's rule**: P6 removes the diversion; structured content passes unaltered up to the frame, and over it the call fails per request (FA21) as an `isError`. Cost: presentation-owned results between 24,000 bytes and the frame reach the transcript whole. (b) **leave it**, out of scope with the raw store. Cost: 14's "never diverted" holds only on the Tier-1 path, and these tools keep losing their structured content. (c) **a link instead of the raw store**: the structured JSON is ingested as a `json` object and linked; `StructuredContent` is still removed. Cost: still breaks the declared `outputSchema`, and adds a store write on this path~~ | `TestStructuredContentNeverDiverted`: a presentation-owned result whose structured content encodes to 30,000 bytes arrives with `StructuredContent` unchanged and no `mcp://magictools/raw/` pointer; one whose encoded result exceeds the frame is an `isError` per FA21; plant: the diversion at `proxy_service.go:468-477` restored in a scratch copy fails the first case |
| U7 | The legacy sweep is never started, and two of its counters are never written (record pass 2) | decided — no interim repair: `StartCleanupSweep` stays unstarted until P6 deletes it with `internal/hfsc`; the files finalized meanwhile into the legacy `artifacts` directory are removed once by P6's migration, with their size reported (4); the counters follow U3 | `TestLegacyArtifactsRemovedOnce`: a scratch cache directory with legacy `artifacts` files is emptied and removed on the first start, its size reported, and a second start does nothing; `TestNoLegacyCarrier` (U2) finds no `StartCleanupSweep`; plants: the migration step skipped in a scratch copy leaves the files and fails; `StartCleanupSweep` restored fails U2's gate |
| I1 | 0050-REPORT's tab-3 choice (keep the Squeeze/HFSC/CSSA cards, or delete the tab) meets U3 (record pass 2) | decided — U3's ruling is applied to every renderer that reads an `hfsc_*` key when P6 lands (`dashboard_views_ext.go` always; `dashboard_views_mid.go:27-32` only if tab 3 still exists), whichever option 0050's removal took or whether it has landed. *Note 2026-12-30 (0063 row O16, owner ruling, verbatim: "Drop them (Recommended)"):* the outcome stands; its renderer check is dropped, and the redesign of 0063 replaces those renderers | ~~`TestDashboardHFSCKeysProduced`: every `hfsc_*` key a renderer reads is produced by the snapshot; plant: a scratch renderer reading a key the snapshot no longer produces fails~~ *Note 2026-12-30 (0063 O16):* dropped; U3's `TestHFSCLegacyCountersRemoved` shows the keys deleted. Known gap: no test catches a renderer left reading a deleted key |
| I2 | `hfsc_trace` documents and 0050-REPORT (record pass 2) | decided — no dependence: this record neither keeps nor removes them (U1); if 0050's removal narrows `pruneSyntheticDocs` to `hfsc_trace`, or 0046 retires the producer, first, nothing here changes | `TestNoLegacyCarrier` with U2's control; plant: U2's |
| I3 | `cmd/mcp-server-magictools/main.go`, edited by both P6 and 0050-REPORT's removal (record pass 2) | decided — no shared lines (P6: `:520`, `:528-536`, the spawn environment; 0050: `:77`, `:462`, `:1581-1635`); P6 re-grounds `main.go` when it starts and lands after any in-flight change to it, whichever lands first; L7 holds either way | `TestPrimaryBoundBeforeFirstSpawn` (L7), on whichever `main.go` P6 starts from; plant: `ipc.ListenPrimary` moved back after `executeBootSequence` in a scratch copy fails |
| I4 | The go-sdk counts (38 production, 54 test files) and the three `magictoolstestseam` files named in More Information, if 0050-REPORT's removal lands first (record pass 2) | decided — a snapshot, not an input: `TestNoDirectGoSDKImports` asserts zero direct imports at S4 from any starting count. If the removal lands first, at least 5 production and 6 test files leave the count, two of the three files (`pipeline_session_store_test.go`, `execute_pipeline_contract_test.go`) are deleted, `annotations_wire_test.go` stays, and so does the `magictoolstestseam` tag (0050-REPORT 4.7), so the gate's tag set is unchanged | `TestNoDirectGoSDKImports` (root half, enabled by the S4 record) and `no-direct-go-sdk` (fleet half); plant: a scratch `//go:build magictoolstestseam` root test importing `go-sdk/mcp` fails |
| I5 | The native tool count when P6 adds the four HFSC tools (record pass 2) | decided — the four tools are added on a serving process (M16) to whatever count exists then: 18 at `f7aa23c`, 14 if 0050-REPORT's removal lands first; the inventory tests gain the four rows | `register_inventory_lock_test.go`, `inventory_titles_test.go`, `inventory_annotations_test.go` with the four rows; plant: one HFSC tool's registration removed in a scratch copy fails the inventory lock |
| U8 | 0025's PLAN Phase 7 (0025 rows E1 and E2) against P6's retirement of the legacy registry (record pass 3) | decided (owner rulings, 2026-12-15: U3, "Remove cards, drop 7's HFSC (Recommended)", and 0046 J1, "Split: 0025 keeps 6-8 (Recommended)") — 0025's Phase 7 keeps its E1, E4/E5 and E6 work and drops its HFSC half: it wires neither `HFSCReassemblyFails` nor `HFSCSweptStale`, starts no sweep, and leaves `internal/hfsc/registry.go` alone. 0025's row E2 is discharged when P6 deletes the registry with those counters (U3, U7). Until then 0025's `TestDeclaredCounterHasWriterAndReader` carries the two writerless counters on its explicit allow-list (0025 Confirmation item 4), and the S4 change that carries P6 removes the entry. Cost: `hfsc_fail` and `hfsc_swept` read zero until that change. 0025's MADR and PLAN carry the matching amendment, dated 2026-12-15, re-approved by the owner on 2026-12-15 ("Accept all; draft PLANs (Recommended)") | 0025's `TestLifecycleAndHFSCCountersWired`, narrowed to E1 by that amendment; `TestHFSCLegacyCountersRemoved` (U3) and `TestNoLegacyCarrier` (U2) after P6; plant: in a scratch copy of the S4 tree, `HFSCSweptStale` restored and written by a started `StartCleanupSweep` fails both. The 0025 half is *verified by* 0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md |
| K1 | S4 landing and shared files (missing-case review item M1; record pass 3) | decided (owner ruling, 2026-12-15, verbatim: "S4+P6, then CS4, CS5 (Recommended)"; the ruling's text: "One S4 change carries the runtime move, the root require, HFSC P6 and the shared handler deletion; then CSSA CS4, then CS5. 0046 reworded to 'with or after P6'.") — one S4 change carries MagicTools' runtime migration (0043 S4), the root `require` and `replace` with B3's amendment and the release check (F5), P6, and the one deletion of the shared go-sdk log handler; then 0046's CS4, then its CS5. The shared lines, in that order: `internal/client/lifecycle.go:292-308`, the go-sdk `LoggingMessageHandler` that routes `HFSC_LLM_TRACE\|` and `HFSC_STREAM\|`/`HFSC_FINALIZE\|`, deleted once in the S4 change, and with it `handleHFSCChunk` and `handleLLMTrace`, whose only caller it is (`lifecycle.go:298,303`), so no unexported function is left without a caller for `golangci-lint`'s `unused` (`.golangci.yml:26`); the rest of the trace path is 0046's Y9 in CS4. `internal/client/lifecycle.go:767-789`, the spawn environment: P6 adds `MCP_HFSC_ENDPOINT`; CS5 adds `MCP_CSSA_ENDPOINT`, `MCP_CSSA_CREDENTIAL`, `MCP_CSSA_LOG_LEVEL` and the per-spawn `MCP_LLM_TOKEN`, keeping P6's. `cmd/mcp-server-magictools/main.go:520-536`, the boot order (L7): P6 moves `ipc.ListenPrimary` ahead of `startBackgroundWorkers` and `executeBootSequence`. CS5's primary-only collector (0046 Q24) depends on that reorder: the role must be known before the first spawn | `TestPrimaryBoundBeforeFirstSpawn` (L7) and `TestNoLegacyCarrier` (U2) on the S4 change's tree; 0046's `TestSecondaryInstanceHasNoCollector` (its A23) and `TestSpawnLogSignal` (its L15, which also asserts that `MCP_HFSC_ENDPOINT` is kept) in CS5; plants, each in a scratch copy: `ipc.ListenPrimary` moved back after `executeBootSequence` fails L7; the go-sdk handler restored fails U2 (it names `HFSC_STREAM\|`); a CS5 spawn environment built without `MCP_HFSC_ENDPOINT` fails 0046's L15 |
| K2 | What a fleet tag says about the other engine's packages in its tree, and how tag tests name the tag (missing-case review item M2; record pass 3; rows F6, 0046 Y6) | decided (owner ruling, 2026-12-15, verbatim: "Label unfinished packages (Recommended)") — each `fleet/v*` tag's CHANGELOG entry lists the other engine's packages present at the tagged commit as "unstable, unreleased": this record's tag lists any `fleet/cssa/...` package, and 0046's lists any `fleet/hfsc/...` package. A check reads it. Tag tests take the tag as a parameter (F6's test cell; 0046 Y6), because either record may cut `fleet/v0.3.0` *Record pass 28, 2026-12-23 (owner ruling, verbatim: "Fix all in pass 7"):* the check reads the tagged commit, never the working tree: the entry from the tag's `fleet/CHANGELOG.md` and the other engine's package directories from the tag's tree; a tag that does not resolve is a FAIL naming it. If 0046's CS2 is committed before this record's tag, its `fleet/cssa/export` is in the tag's tree, so the `v0.3.0` entry lists it as unstable, unreleased in the same commit, and the check refuses the tag otherwise; while CS2 is uncommitted the entry does not list it | A CHANGELOG check run in the tag phase with `--version <tag>` (a case of `scripts/fleet_boundary_check.py`, its name the PLAN's): every package directory of the other engine present in the tag's tree is named in the entry's "unstable, unreleased" list; plants: a scratch entry omitting one present `fleet/cssa` package fails; control: a scratch tree with no package of the other engine and an empty list passes *Record pass 28:* `fleet_boundary_check_test.py`'s `unreleased-*` cases run over a committed and tagged stand-in; new: `unreleased-reads-tagged-changelog` (the tag's entry omits a package the working tree's entry lists: FAIL), `unreleased-ignores-untagged-package` (a package present only in the working tree: ok) and `unreleased-tag-absent` (FAIL naming the tag). Plants: the entry read from the working tree; the packages walked from the working tree; an absent tag read as the working tree; an omission not reported; the engine filter inverted |
| K3 | Tests that could reach the live service: a test that binds the primary endpoint or resolves the default cache or store root, and the first-start migrations (missing-case review item M5; record pass 3) | decided (standing rules: this repository's CLAUDE.md, "A built binary beside the live service", and [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md)) — every test in P6 (and in 0046's CS4 and CS5 and 0047's LV2) that reaches `ipc.ListenPrimary` (`internal/ipc/ipc_unix.go:13-31`: the socket is `os.TempDir()/magictools.sock`, and a stale one there is removed), `ipc.AuthFilePath` (`internal/ipc/ipc.go:29` reads `XDG_RUNTIME_DIR`; added in record pass 3), `config.DefaultCacheDir` or `hfsc.DefaultRoot` (*record pass 4, 2026-12-15:* or `config.DefaultConfigDir`, `config.DefaultDataPath` or `config.DiscoverIDEConfig`, below) sets ~~`TMPDIR`, `HOME`, `XDG_CACHE_HOME` and `XDG_RUNTIME_DIR`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`,~~ *record pass 4 (G3):* ~~`TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `TMP` and `TEMP`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`, eight in all~~ *record pass 4, standing rule (follow-up P4-1 closed):* ~~`TMPDIR`, `HOME`, `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `TMP` and `TEMP`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`, nine in all,~~ *record pass 4, 2026-12-15, standing rule:* `TMPDIR`, `HOME`, `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_CONFIG_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `APPDATA`, `TMP` and `TEMP`; 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`; and `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_DB_PATH` and `MCP_MAGIC_TOOLS_CONFIG`, fourteen in all, on every OS, to `t.TempDir()` values with `t.Setenv` before the call (`MCP_MAGIC_TOOLS_CONFIG` to a file path under a `t.TempDir()` directory, because `config.ResolvePaths` refuses a directory, `internal/config/paths.go:43-46`). Windows primary-bind tests wait for 0049's build (its PLAN is in progress) and skip, naming it, until then (F3). The first-start migrations, U7's legacy `artifacts` removal and 0046 Y9's `hfsc_trace` deletion, run in a built binary only inside 0045's smoke gate; their tests run under `go test` on scratch directories. *Record pass 4, 2026-12-15 (row G3; standing rules: this repository's `CLAUDE.md`, "A built binary beside the live service", and 0010):* on Windows `os.UserCacheDir` reads `LOCALAPPDATA`, and `os.TempDir` (`GetTempPath`) reads `TMP` and then `TEMP`, so with ~~the first five alone~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` alone `config.DefaultCacheDir` (`internal/config/config.go:193-202`) still resolved to the live `%LocalAppData%\mcp-server-magictools` while the gate passed; ~~the three are added~~ *record pass 4, 2026-12-15:* the four (`LOCALAPPDATA`, `TMP`, `TEMP` and `USERPROFILE`) are added and set on every OS, so one rule holds everywhere. *Record pass 4, 2026-12-15, second set (standing rules as above):* `config.DefaultConfigDir` (`internal/config/config.go:175-188`) reads `MCP_MAGIC_TOOLS_CONFIG_DIR`, then `os.UserConfigDir`, which reads `APPDATA` on Windows, `XDG_CONFIG_HOME` then `HOME` on Linux and `HOME` on macOS (`go doc`, go1.27.5); `config.DefaultDataPath` (`:214-216`) is BadgerDB under it; `config.DiscoverIDEConfig` (`internal/config/discovery.go:12-49`) reads `os.UserHomeDir` and `os.UserConfigDir` and ignores the override. The gate's list is seven functions: `ipc.ListenPrimary`, `ipc.AuthFilePath`, `config.DefaultCacheDir`, `hfsc.DefaultRoot`, `config.DefaultConfigDir`, `config.DefaultDataPath` and `config.DiscoverIDEConfig`; and nine helpers that call them or resolve the same live state, found by a search of every `os.User*Dir`, `os.TempDir` and path `os.Getenv` in `internal/config`, `internal/ipc` and `fleet/` at `36010d3`: `ipc.SocketPath` (`internal/ipc/ipc_unix.go:13-15`), `ipc.PipePath` (`ipc_windows.go:13-20`), `ipc.DialPrimary` (`ipc_unix.go:50-52`, `ipc_windows.go:41-43`; dials the live service), `ipc.WriteAuthFileAtomic` (`ipc.go:49-74`; replaces the live auth file), `ipc.ReadAuthFile` (`ipc.go:76-84`), `ipc.DialTCPFallback` (`ipc.go:115-140`; dials the port the live auth file names), `config.DefaultLogPath` (`config.go:207-209`), `config.ResolvePaths` (`paths.go:27-85`; reads `MCP_MAGIC_TOOLS_CONFIG`) and `config.New` (from `config.go:525`; reads `MCP_MAGIC_TOOLS_DB_PATH` at `:526`, moves a legacy `~/.mcp_magictools` found through `os.UserHomeDir` into `DefaultDataPath` at `:530-536`, and calls `ResolvePaths` at `:539`). `fleet/` resolves no live state at `36010d3`: its one environment read is the `Owned` flag (`fleet/orchestrator/orchestrator.go:33`) | `TestTestsIsolateFromLiveService`, a source gate built in P6 and extended by 0046's CS4 and CS5 and 0047's LV2: every test function, in the root module and in `fleet/`, that calls one of those ~~four~~ *record pass 4, 2026-12-15:* seven functions, directly or through a helper on the gate's list, sets ~~the five variables~~ *record pass 4:* ~~the eight variables first~~ *record pass 4, standing rule (follow-up P4-1 closed):* ~~the nine variables first~~ *record pass 4, 2026-12-15:* the fourteen variables first; plants: a scratch test calling `ListenPrimary` without the pipe override, and one calling `AuthFilePath` without `XDG_RUNTIME_DIR`, each fail the gate, naming the test; *record pass 4 (G3):* a scratch test that sets ~~the first five~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` but not `LOCALAPPDATA` fails the gate, naming the test and the variable; *record pass 4, standing rule:* a scratch test that sets every variable except `USERPROFILE` fails the gate, naming the test and the variable; *record pass 4, 2026-12-15:* a scratch test calling `config.DiscoverIDEConfig` that sets every variable except `APPDATA` fails the gate, naming the test and the variable; a scratch test calling the helper `ipc.WriteAuthFileAtomic` that sets every variable except `XDG_RUNTIME_DIR` fails it, naming the test and the variable; control: the `APPDATA` test with all fourteen set passes; *record pass 4, 2026-12-15, owner ruling on follow-up P4-2, "Allow explicit empty override (Recommended)":* the gate accepts an `MCP_MAGIC_TOOLS_CONFIG`, `MCP_MAGIC_TOOLS_CONFIG_DIR` or `MCP_MAGIC_TOOLS_DB_PATH` override set to `""`, but only when every OS variable of the fourteen (the ten OS variables above) is set to `t.TempDir()` values in the same test, so the default then resolves inside the temporary directory; existing tests such as `internal/config/paths_test.go:45` stay as they are; plant: a scratch test that sets an override to `""` and leaves one OS variable (for example `APPDATA`) unset fails the gate, naming the test and the variable |
| K4 | Hosts for each phase's native and race runs (missing-case review item M6; record pass 3) | decided (standing rules: 0048's PLAN row H1, and local first, CI last) — each phase that adds `_windows.go` code passes natively on the Windows laptop (`run-on-host --need windows`) before its push; Linux runs go to the Linux host (`--need linux`, with `--race` for a race run), never WSL and never `--distro`; native runs therefore happen per phase, and P8 adds only the second-account runs (A18, L5) and the benchmarks | The PLAN's execution record: for each phase that adds a `_windows.go` file, a `--need windows` run of its packages, exit 0, before the push; 0048 PLAN H1's read that every `run-on-host` line names `--need` and none `--distro`; plants: a scratch execution-record line with `--distro` fails the read; a scratch phase that adds a `_windows.go` file with no `--need windows` run fails it |
| G1 | A.1's NFC rule for display names, and the module that provides it (PLAN review item G1; record pass 4) | decided (owner ruling, 2026-12-15, verbatim: "Name x/text (Recommended)") — `golang.org/x/text/unicode/norm` is named in section 2 and row F2: a direct requirement of `fleet/go.mod` from P1, at the root's version (`v0.44.0`, root `go.mod:32`, at `36010d3`; `fleet/go.mod:17` has `v0.14.0 // indirect`), never above it, imported by `hfsc` only; L3's allowlist and `TestRequirementsNotAboveRoot` cover it. A name derived from the origin is reduced to its final segment, NFC-normalized (`norm.NFC.String`) and then sanitized per A.1. A name the host supplies (`IngestSpec.Name`, `PublishSpec.Name`, `BeginParams.name`) is checked with `norm.NFC.IsNormalString` and, when not NFC, refused like any other A.1 violation of a supplied field (in process, an error from `Create`, `Ingest` or `Publish` before any byte; on the wire, `-32602` at `begin`); it is never rewritten. *Note 2026-12-20 (record pass 9, owner ruling, verbatim: "Accept with a dated note (Recommended)"; graph-only, like G11's note):* P1 made `x/text` direct at `v0.44.0` and changed `fleet/go.mod` only in `x/sync` and `x/text`; `x/text v0.44.0`'s own `go.mod` also moves `golang.org/x/mod` v0.41.0 → v0.42.0 (the root's version) and `golang.org/x/tools` v0.50.0 → v0.52.0 in `fleet/go.sum` and the module graph only. `go list -deps -test ./...` under GOOS linux, darwin and windows builds no package of either into fleet | `TestNameSanitized` (X10) with NFC cases: an origin-derived `e` + U+0301 name becomes U+00E9; a host-supplied NFD name is refused; a host-supplied NFC name passes unchanged. `TestImportBoundaries` (L3) and `TestRequirementsNotAboveRoot` (F2). Plants, each in a scratch copy: the normalization removed, so the origin-derived NFD name passes through, fails `TestNameSanitized`; the `IsNormalString` check removed fails it; a scratch `fleet/go.mod` requiring `x/text` one minor above the root's fails `TestRequirementsNotAboveRoot`; a scratch `fleet/hfsc/wire` file importing `x/text/unicode/norm` fails `TestImportBoundaries` (outside `hfsc`) |
| G2 | P7: read grants between sub-servers and `hfsc.route` (PLAN review item G2; record pass 4) | decided (owner ruling, 2026-12-15, verbatim: "Defer to its own pair (Recommended)") — P7 is dropped from this record and its PLAN. An `hfsc/1` broker answers `hfsc.route`, like `hfsc.attach`, with `-32601` and changes no state; broker-socket `stat` and `read` serve only publications created under the session's own grant (A12). P8 does not depend on P7. Their design is row G6 | `TestSessionGrantScope` (A12) with a `route` case: after authentication, `hfsc.route` returns `-32601`, and the session and its uploads are unchanged. Plant: a scratch broker that dispatches `hfsc.route` to a handler (a result, or `-32602`) fails the `route` case |
| G3 | Windows tests and the variables K3 sets (PLAN review item G3; record pass 4) | decided (standing rules: this repository's `CLAUDE.md`, "A built binary beside the live service", and 0010; not put to the owner) — on Windows `os.UserCacheDir` reads `LOCALAPPDATA`, and `os.TempDir` (`GetTempPath`) reads `TMP` and then `TEMP` (`go doc`, go1.27.5), so K3's ~~first five~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` did not keep `config.DefaultCacheDir` (`internal/config/config.go:193-202`) off the live `%LocalAppData%\mcp-server-magictools`. K3, in this record, 0046 and 0047, adds `LOCALAPPDATA`, `TMP` and `TEMP`, set on every OS: ~~eight variables in all with 0049's pipe override~~ *record pass 4, standing rule (follow-up P4-1 closed):* on Windows `os.UserHomeDir` reads `USERPROFILE`, not `HOME`, so K3 also sets `USERPROFILE` on every OS: ~~nine variables in all with 0049's pipe override~~ *record pass 4, 2026-12-15, standing rule:* and `config.DefaultConfigDir` and `config.DefaultDataPath` resolve through `os.UserConfigDir` (`APPDATA` on Windows, `XDG_CONFIG_HOME` on Linux), and the `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_DB_PATH` and `MCP_MAGIC_TOOLS_CONFIG` overrides are inherited too, so K3 also sets `APPDATA`, `XDG_CONFIG_HOME` and the three overrides: fourteen variables in all with 0049's pipe override (K3 lists them) | `TestTestsIsolateFromLiveService` (K3), checking all ~~eight~~ ~~nine~~ fourteen (*record pass 4, 2026-12-15*). Plant: a scratch test that sets ~~the first five~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` but not `LOCALAPPDATA` fails the gate, naming the test and the variable; *record pass 4, standing rule:* a scratch test that sets every variable except `USERPROFILE` fails the gate, naming the test and the variable; *record pass 4, 2026-12-15:* a scratch test that sets every variable except `APPDATA` fails the gate, naming the test and the variable; control: the same test with all ~~eight~~ ~~nine~~ fourteen set passes; *record pass 4, 2026-12-15, follow-up P4-2 closed:* an explicit `""` for one of the three overrides passes only with the ten OS variables set to `t.TempDir()` values (K3's rule); a test that sets the override to `""` and leaves `APPDATA` unset fails the gate |
| G4 | go-mcp-lib's 4 MiB codec bound against this record's frame-derived budgets (go-mcp-lib 0024's ruling O2; record pass 4) | decided (owner ruling, 2026-12-15, verbatim: "Lift the bound") — go-mcp-lib's 0024 lifts its 4 MiB codec bound on whole results and resource reads, on encode and decode, so that the frame size governs; the lift ships in core `v0.2.0` (F7). `readMax`, `partSize`, the text rule and the tool-result check (10) therefore follow `FrameBytes` up to the 16 MiB explicit frame, and rows M2, M3, M5, M7, M8, F7 and P3 depend on that. Gate R stays (F7). If 0024 as accepted and tagged differs from this, P5 stops until this record is amended (15, prerequisite 6) | `TestBudgetsFollowFrameBytes` (P5): with `FrameBytes` 16 MiB, `readMax` is 12,533,760 and `partSize` 8,388,608; an object of `readMax` bytes reads as one blob, and one 8 MiB part reads exactly, ~~through an in-memory go-mcp-lib `v0.2.0` client and server~~ *record pass 4, 2026-12-15 (go-mcp-lib 0024 V52, V47):* through go-mcp-lib `v0.2.0`'s `transport.IO` over pipes with `FrameBytes` 16 MiB on both peers, and through its HTTP pair with `FrameBytes` and `EventBytes` 16 MiB on both peers (`transport.InMemory` takes no `Limits` and stays at 4 MiB, V52). *Record pass 27, 2026-12-23 (owner ruling, verbatim: "Trim G7 and G4 (Recommended)"):* the object of `readMax` bytes reads over both transports, and the one 8 MiB part over `transport.IO` only; the property is unchanged, since the part's size is below the object read's on both. Plant: a scratch `hfscmcp` that clamps `readMax` to the 4 MiB default frame's 3,096,576 fails it *Record pass 28, 2026-12-23 (owner ruling, verbatim: "All 14 rows; defensive noted (Recommended)"):* `TestOptionsValidate` (`FrameBytes` below 0 or above 16 MiB, a frame whose part is below 64 KiB, and an `Authority` that is not a lowercase host name are each refused by `Live`; G7's option bound). Plants: each check removed |
| G5 | The `-32602` resource error and its `data` (go-mcp-lib 0024's ruling O3; record pass 4) | decided (owner ruling, 2026-12-15, verbatim: "Add mcp.ResourceError(uri) (Recommended)") — go-mcp-lib adds `mcp.ResourceError(uri)` in core `v0.2.0`, which emits `-32602` with `data: {"uri"}`. Rows A6 and M9, section 10's resource error and A.4's resource error `data` hold as written, and `hfscmcp` builds every resource-read refusal with it, so no package here needs go-sdk's error type (P12). The stop rule of G4 applies | `TestResourceNotFoundUniform` (M9) and `TestForeignAudienceUnavailable` (A6) assert, over an in-memory client, that the wire error is `-32602` with `data` exactly `{"uri": <requested uri>}`. Plant: a scratch `hfscmcp` that returns a plain Go error for an expired publication (no `data`) fails `TestResourceNotFoundUniform` |
| G6 | Read grants, `hfsc.route` routing and the reserved `attach` beyond `hfsc/1` (PLAN review item G2; record pass 4) | out of scope — deferred by the owner, 2026-12-15 ("Defer to its own pair (Recommended)"), to a later greenfield MADR and PLAN, written when needed. Reserved here until then, at the lines of record pass 3 (`36010d3`): section 8's `hfsc.stat`, `hfsc.read`, `hfsc.release` and `hfsc.route` rows (MADR:1051-1054); section 9's read-grant sentence (MADR:1205-1206); row A12 (MADR:1852); A.3's `RouteParams` / `RouteResult` (MADR:2152); the one-grant-per-session rule and `hfsc.attach` reserved (MADR:900, 1045; the cryptographic review's C5, MADR:2379), with A.6's reserved attach construction and vector V2 | — |
| G7 | A reader whose frame is smaller than the sender's (go-mcp-lib 0024 V47; record pass 4, 2026-12-15) | decided (go-mcp-lib 0024's rows V47 and V53 and its rulings O5 (a) and O2, as recorded there on 2026-12-15; this record's section 10) — a message over the receiver's frame ends the receiver's session with `ErrResourceLimit` (0024 V47), so HFSC never configures a reader frame smaller than the sender's. The serving process computes its budgets (10) from the one `FrameBytes` value it configures and passes in `hfscmcp`'s options (go-mcp-lib has no getter; `0` means the 4 MiB default). MagicTools passes that value to its server transport's `Limits`, to each Command client's `Limits` and to `hfscmcp`, and raises HTTP `EventBytes` with it. A sub-server raises its frame only through 0024's new Stdio constructor taking `*Limits` (V53), passes the same value to `hfscmcp`, and never sets it above the frame of MagicTools' Command client that reads it. A value above 4 MiB is configured only when the reader (the host for resource reads and tool results; MagicTools' Command client for a child's inline results) reads at least that much | `TestReaderFrameNotBelowSender` (P5; extended in P6): (1) `hfscmcp` computes `readMax` and `partSize` from its `FrameBytes` option alone, and `0` gives the 4 MiB defaults; (2) over `transport.IO` pipes, with the sender at 16 MiB and the reader at the default, a 5 MiB read ends the reader's session with `ErrResourceLimit`, and with both at 16 MiB it is delivered (0024 V47, pinned so a go-mcp-lib change is noticed). *Record pass 27, 2026-12-23 (owner ruling, verbatim: "Trim G7 and G4 (Recommended)"):* (1) is shown through reads at `FrameBytes` 0 and 1 MiB; the 16 MiB budgets are G4's, so the 16 MiB transfer of (1) is not repeated; (3) P6: MagicTools' server `Limits`, each Command client's `Limits` and `hfscmcp`'s option are built from the one configured value, with `EventBytes` raised with it. Plants, each in a scratch copy: `hfscmcp` taking its frame from a package constant instead of its option fails (1); MagicTools' wiring with the Command client on default `Limits` while the server's frame is 16 MiB fails (3) |
| G8 | The per-call grant in a child's request `_meta`, seen by go-mcp-lib's layers that run before the tool handler: the one `Observation` layer, `Authorize` and `Admission` (PLAN Phase P0 pass 1, finding 1; record pass 5, 2026-12-15) | decided (owner ruling, 2026-12-15, verbatim: "Ask go-mcp-lib for a hook") — ~~`hfscmcp` strips the grant from every layer's view through go-mcp-lib's pre-observation hook (a pre-observation hook, or several `Observation` layers, as that go-mcp-lib record decides), and the tool's delivery path still receives the grant (A1), carried in an unexported context value. No layer and no log, at any level including trace, ever sees the grant (A5, A20), and `hfscmcp` does not occupy an adopter's `Observation` slot. The hook is go-mcp-lib's own record, not this repository's (0043 S2); P5 waits for it to be accepted and for the release carrying it to be tagged and pushed (15, prerequisite 8; the PLAN's Gate R); whether that release is `v0.2.0` or later is that record's open question.~~ *Record pass 5, second set, 2026-12-15 (go-mcp-lib's `docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md`; the owner's rulings of 2026-12-15 on its H02, verbatim: "Declarative RedactMeta (Recommended)", and its H26, verbatim: "Fold into v0.2.0 (Recommended)"):* `hfscmcp` registers `io.github.maccavelli/hfscGrant` with go-mcp-lib's `(*Server).RedactMeta(keys ...string) error` when it registers its tools, so go-mcp-lib strips the key before every layer (`Observation`, `Authorize`, `Admission`, user links) and before logs. The tool's delivery path reads the grant with `RedactedMeta(ctx, key) (jsontext.Value, bool)` (A1); `hfscmcp` does not extract it into a context value of its own. No layer and no log, at any level including trace, ever sees the grant (A5, A20), and `hfscmcp` does not occupy an adopter's `Observation` slot. The grant is the object `{grantId, secret, expiresAt}` (A.3), not a token string: `grantId` is 32 lowercase hex characters, `secret` is 43 base64url characters and `expiresAt` an RFC 3339 UTC timestamp (A.1). go-mcp-lib's `_meta` projection sorts the object's members and drops whitespace; the three values, strings holding no `<`, `>` or `&`, arrive byte for byte. The hook is go-mcp-lib's own record, not this repository's (0043 S2). By H26 it ships in go-mcp-lib `v0.2.0` with 0024, which gives `v0.2.0` four new names in total; P5 waits for `v0.2.0`, carrying both records, to be tagged and pushed (15, prerequisites 5 and 8; the PLAN's Gate R). Fallback (H26): if 0025's build stops, 0024 tags `v0.2.0` alone and the hook moves to `v0.3.0`; Gate R then needs `v0.3.0` for this row. If the hook as tagged cannot hide the grant from a layer, P5 stops and this row reopens. *Record pass 26, 2026-12-22 (G60):* "when it registers its tools" is now `hfscmcp.Live`, which `RegisterTools` calls and which a child under a broker calls alone; the registration is the same call | `TestGrantHiddenFromEveryLayer` (P5), over a go-mcp-lib client and server at the tag carrying the hook (*record pass 5, second set:* `v0.2.0`, or `v0.3.0` under H26's fallback), with the grant in `Meta.Additional`: an adopter's `Observation` layer, an `Authorize` layer, an `Admission` layer, a user link and a log capture at trace level each see no grant key or value, and the tool's delivery path receives the grant (*record pass 5, second set:* through `RedactedMeta`, its `grantId`, `secret` and `expiresAt` equal to the values sent); plants, each in a scratch copy: ~~the strip moved from the hook to the first user link, so the grant leaks to the `Observation` layer, FAILs naming that layer; the hook not installed FAILs naming every layer and the log capture~~ *record pass 5, second set:* the `RedactMeta` registration replaced by a deletion in the first user link, so the grant leaks to the `Observation` layer, FAILs naming that layer; the `RedactMeta` call removed FAILs naming every layer and the log capture |
| G9 | A child's go-sdk cannot decode the proxied `tools/call` params and answers `-32602` with the raw params, grant included, quoted in the error text (go-sdk v1.8.0 `mcp/shared.go:349`); the reply reaches the broker before any go-mcp-lib layer of the child ran, so `RedactMeta` cannot help (go-mcp-lib 0025's row H12, its ID; record pass 5, second set, 2026-12-15) | decided (owner ruling, 2026-12-15, on go-mcp-lib 0025's H12, verbatim: "Broker scrubs by value (Recommended)") — the broker removes the call's `secret` and `grantId` **by value** from every child error frame and from every error text before logging or relaying it: the frame taps of section 13, `GlobalLogBuffer` and so `get_internal_logs`, the MCP log bridge, proxy history, and the error relayed upstream to the caller. Value matching is exact, because hex, base64url and RFC 3339 contain no characters that JSON escapes, so the values stay byte for byte inside go-sdk's `%q` quoting and the JSON string around it. Section 13's key-based frame-tap redaction (the `_meta` member's value set to `"[REDACTED]"`) does not cover this reply, whose grant sits inside an error string, not under the `_meta` key. Limit on the damage, not the fix: section 9 revokes the grant on any JSON-RPC error, so a grant that leaked this way is already revoked | `TestGrantCanaryAbsent` (A5), case `child-decode-failure` (P6): a test child answers the proxied `tools/call` with go-sdk v1.8.0's invalid-params reply (`mcp/shared.go:349`'s form, the params with the grant canary quoted in its message); the canary's `secret` and `grantId` reach no log (the log file, Badger, `GlobalLogBuffer`, the ring buffer, the MCP log bridge), no `get_internal_logs` result and no relayed error, while the relayed error keeps its code `-32602`. Plant, in a scratch copy: the scrub disabled, so the canary appears in the trace log and the relayed error, FAILs naming each sink |
| G10 | A listener whose pre-auth admission names a non-zero queue (0046's CSSA listener: 16 slots and a queue of 64, its Q14 and A19); the queue full; a connection queued past its wait; a slot freed while connections wait; a negative queue, or a non-zero queue with no positive wait (the PLAN's Phase PS pass 1, deviation 3; record pass 7, 2026-12-18) | decided (owner ruling, 2026-12-18, verbatim: "Implement the queue in PS now (Recommended)") — PS supports a non-zero queue before it exits. `fleet/internal/ipc`'s admission setting is per listener and holds the slot count, the queue length and the queue wait, never a package global (P9). Queue 0 is HFSC's setting and behaves as W7, unchanged: at the slot cap the oldest pending connection is evicted. With a non-zero queue, a connection that arrives when every slot is taken waits in accept order; when the queue is full, the oldest queued connection is closed to admit the new one; a queued connection is closed when it has waited the queue wait without a slot; a freed slot goes to the oldest queued connection; the first-frame and handshake timers start when the connection takes a slot, not at accept. The peer check stays at accept, before a connection is queued or given a slot (A.6 step 0; A18), and no byte is read from a queued connection. `Listen` refuses a negative queue, and a non-zero queue with a wait of zero or less, with an error and binds nothing, as it already refuses a slot count of zero or less (~~`fleet/internal/ipc/ipc.go:101-103`~~ *PLAN Phase PS, pass 6, 2026-12-19 (review finding m4):* `fleet/internal/ipc/ipc.go:154-156` in PS's working tree; decided under that rule, not put to the owner). Pass 1's `ErrQueue`, which refused any non-zero queue, is removed with its test. CSSA's values (16, 64, 10 s) are 0046's and are set in its CS2, which edits nothing under `fleet/internal/` | `TestPreAuthQueue` (PS), on a listener with a non-zero queue and short settings, no wall-clock deadline deciding the outcome: (1) slots and queue full, a new connection closes the oldest queued one and is queued; (2) a queued connection is closed at the queue wait; (3) a freed slot goes to the oldest queued connection; (4) the first-frame timer of a queued connection starts at its slot, so one queued longer than the first-frame time is not closed for that while queued; (5) no byte is read from a queued connection; (6) a negative queue, and a non-zero queue with a wait of zero or less, each fail `Listen` and bind nothing. `TestListenerSettingsIndependent` (P9) runs a queued listener beside HFSC's, whose admission is unchanged. Plants, each in a scratch copy: the newest connection refused instead of the oldest queued closed fails (1); the queue wait removed fails (2); the slot given to the newest queued connection fails (3); the timers started at accept fail (4); a queued connection's first frame read before its slot fails (5); a negative queue accepted fails (6); the queue length held in a package variable that HFSC's settings overwrite fails `TestListenerSettingsIndependent` |
| G11 | Fleet's `ipc.Listener.Close` on Windows while an `Accept` is in flight. After the first `Accept`, the listener's accept loop always has a go-winio `Accept` outstanding (`fleet/internal/ipc/ipc.go:268-292`). go-winio v0.6.2's `Close` hands its one close signal to `makeConnectedServerPipe` (`pipe.go:447`), which maps only `nil` and `ErrFileClosed` to closed (`:452-453`). A synchronous `ERROR_OPERATION_ABORTED` (995) from `ConnectNamedPipe` is returned unmapped, `listenerRoutine` stays open, and `Close` waits forever on `doneCh` (`:578`). Observed once in 91 such closes on the Windows laptop (the PLAN's Phase PS pass 7, deviation 1; record pass 8, 2026-12-19) | decided (owner ruling, 2026-12-19, verbatim: "fleet to v0.6.4 now; root separately (Recommended)", superseded by the owner's own message, verbatim: "actually do both, tag v0.6.4 in both the root and /fleet") — `fleet/go.mod` requires `github.com/Microsoft/go-winio v0.6.4`, which carries upstream fix 7e8af9b ("Resolves race in makeConnectedServerPipe / Close (#388)", first tagged v0.6.3): the close branch drains the connect result and always reports the listener closed, and `closeCh` is closed once, as a broadcast. `Listener.Close` returns, and a pending `Accept` returns an error. go-winio v0.6.4 still sets `FILE_PIPE_REJECT_REMOTE_CLIENTS` (`pipe.go:374`) and creates the first instance with `FILE_CREATE` (`:382`), so L5 and L6 hold. The move raises an existing requirement; it adds no module *(note 2026-12-20, delta review: true of `go.mod`; the module graph also moves `golang.org/x/mod` v0.8.0 → v0.41.0 and `golang.org/x/tools` v0.42.0 → v0.50.0, both from go-winio v0.6.4's own `go.mod`; `go list -deps -test` with GOOS=windows builds neither into fleet)* | `TestCloseWithAcceptInFlight` (`fleet/internal/ipc`, Windows only, PS): ~~500 cycles of `Listen`, one connection dialled and accepted and closed, a second `Accept` pending, then `Close`~~ *PLAN Phase PS pass 8, 2026-12-19 (that design did not hang on v0.6.2 in 500 cycles, so its plant was not caught):* 2,000 cycles of `Listen`, an `Accept` started, a delay of `(cycle mod 100) × 40` cheap steps that moves `Close` across the accept loop's go-winio `Accept`, then `Close`. Each `Close`, and the pending `Accept`'s return, has a 10 s bound that detects a hang and never measures timing; a hang FAILs naming the cycle. Plant, in a scratch copy on the Windows laptop: fleet pinned back to go-winio v0.6.2 FAILs with a hang |
| G12 | The root module's primary listener on Windows: `ListenPrimary` returns go-winio's listener directly (`internal/ipc/ipc_windows.go:22-39`), `cmd/mcp-server-magictools/main.go:746` serves it with `http.Server.Serve` (an `Accept` always pending), and the server's shutdown closes it, so G11's hang reaches the root too. A test that binds the live pipe name is barred by K3 until 0049 (record pass 8, 2026-12-19) | decided (owner rulings, 2026-12-19, verbatim: "actually do both, tag v0.6.4 in both the root and /fleet"; and on coverage, "Root test on a test pipe name", whose option read: "Add a root test that builds the listener on a test-only pipe name through a small seam in ListenPrimary. Cost: a production seam added under 0044, ahead of 0049.") — the root `go.mod` requires go-winio `v0.6.4`. `internal/ipc/ipc_windows.go` gains the unexported `listenPrimaryOn(name string) (net.Listener, error)`, which builds the same DACL-only descriptor (`D:(A;;GA;;;<user SID>)`) and pipe settings and binds `name`; `ListenPrimary` calls it with `PipePath()`. The live name and its security descriptor are unchanged. 0049's override builds on this seam rather than adding a second one (a dated pointer in 0049's pair). The test calls neither `ListenPrimary` nor `PipePath`, so K3's gate has nothing to check in it | `TestCloseWithAcceptInFlight` (`internal/ipc`, root module, Windows only, PS): ~~500~~ *PLAN Phase PS pass 8, 2026-12-19:* 4,000 cycles of `listenPrimaryOn` on a unique test pipe name (`\\.\pipe\magictools-closetest-<pid>-<random>-<cycle>`); each listener's address must equal that test name before anything else runs; then ~~one connection dialled, accepted and closed, a second `Accept` pending, and `Close`~~ an `Accept` started, G11's swept delay, and `Close`, each bounded at 10 s as a hang detector, never a timing measure; a hang FAILs naming the cycle. Plants, in scratch copies on the Windows laptop: the root pinned back to go-winio v0.6.2 FAILs with a hang; `listenPrimaryOn` binding `PipePath()` in place of its argument FAILs on the address check; and, on this macOS machine, the root back at v0.6.2 under fleet's v0.6.4 FAILs `TestRequirementsNotAboveRoot` (F2) *(note 2026-12-20, delta review: true of `go.mod`; the module graph also moves `github.com/sirupsen/logrus` v1.9.3 → v1.10.2, from go-winio v0.6.4's own `go.mod`; `go list -deps -test` with GOOS=windows does not build it into the root module)* |
| G13 | go-winio v0.6.4's own `go.mod` requires `golang.org/x/sync v0.23.0`, so minimum version selection raises fleet's `x/sync` from `v0.20.0 // indirect`; `x/sync/errgroup` is compiled into fleet; the root requires `x/sync v0.25.0` (the PLAN's Phase PS pass 8, first attempt; record pass 8, 2026-12-19) | decided (owner ruling, 2026-12-19, verbatim: "Match root at v0.25.0") — fleet requires `golang.org/x/sync v0.25.0 // indirect`, the root's version, in the same change as G11. Section 2's "`x/sync` in P1" now means that P1 makes this requirement direct, not that it adds it (section 2's dated note). The move raises an existing requirement; it adds no module | `go mod tidy` in `fleet/` leaves `fleet/go.mod` and `fleet/go.sum` unchanged (0048's `fleet-tidy` CI step) and `go mod verify` passes, in PS; `TestRequirementsNotAboveRoot` (F2) from P1, when `x/sync` is direct. ~~That test drops `// indirect` lines (`fleet/boundary_test.go:228-231`), so while `x/sync` is indirect it does not hold the matched version; the PLAN's Phase PS pass 8 puts that to the owner~~ *PLAN Phase PS pass 10, 2026-12-20 (owner ruling, 2026-12-19, verbatim: "Fix both small items (Recommended)"):* `TestRequirementsNotAboveRoot` now compares `// indirect` requirements too (every module both files require, except row G14's exemption), so fleet's `x/sync` is held at or below the root's `v0.25.0` while it is indirect; plant, in a scratch copy: fleet's `x/sync` at `v0.26.0 // indirect` FAILs it, naming `golang.org/x/sync` |
| G14 | The indirect comparison of G13's test meets `github.com/modelcontextprotocol/go-sdk`: fleet carries `v1.8.0 // indirect` (`fleet/go.mod:13`) because go-mcp-lib `v0.1.0` requires it (`go mod graph`), and the root requires `v1.6.1` directly (`go.mod:20`). This predates PS. Fleet cannot go lower. Raising the root to `v1.8.0` was ruled, then stopped: v1.8.0's default protocol is `2026-07-28`, and the root's client connects to every sub-server with default options (`internal/client/lifecycle.go:330`), so it would send `server/discover` and switch go-sdk v1.8.0 servers to the stateless protocol (no `initialize`; list-change notifications need `subscriptions/listen`), and the root's HTTP handlers would answer `-32022` (the PLAN's Phase PS pass 9; evidence in the pass 9 scratch report) (record pass 9, 2026-12-20) | decided (owner ruling, 2026-12-20, verbatim: "Keep root v1.6.1, exempt go-sdk (Recommended)", its option reading: "The indirect check covers every module except go-sdk, through a named exemption (a new 0044 row) that ends when root moves onto go-mcp-lib. x/sync is still held, and a plant proves the exemption names go-sdk only. Reverses your raise ruling; the live server is untouched.") — the root stays at go-sdk `v1.6.1`. `TestRequirementsNotAboveRoot` skips exactly one module, `github.com/modelcontextprotocol/go-sdk`, through the named list `indirectExempt`, matched by exact path (never a prefix), commented with this row's ID. Every other shared requirement, direct or indirect, stays at or below the root's. The exemption ends when the root moves onto go-mcp-lib, so that its go-sdk requirement follows go-mcp-lib's: magictools 0053 ([0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md)) is the record that does it, and its change deletes `indirectExempt` and `TestIndirectExemptionIsGoSDKOnly`. Supersedes the 2026-12-19 ruling "Raise root go-sdk to v1.8.0", which was never applied | `TestRequirementsNotAboveRoot` (F2) passes on the working tree; `TestIndirectExemptionIsGoSDKOnly` (PS) asserts `indirectExempt` is exactly `[go-sdk]` and that `exemptIndirect` is true for that path and false for `go-sdk/v2`, `go-sdk/mcp`, `go-sdkx`, a truncated path, `golang.org/x/sync`, `golang.org/x/sys`, go-winio, go-mcp-lib and `""`. Plants, each in a scratch copy: a second module (`golang.org/x/sync`) added to the list FAILs `TestIndirectExemptionIsGoSDKOnly`; the match widened to `strings.HasPrefix` FAILs it, naming the first non-exact path; a match that also accepts any path containing `go-sdk` FAILs it; the list replaced by the prefix `golang.org/x/` FAILs both tests; control: the unplanted tree passes both |
| G15 | An invalid argument the engine refuses (a host-supplied name that is not NFC, an operation key, size, digest, annotation or audience that breaks A.1, a `SourceKey` given to `Ingest`, a nil `Source`, an unusable root or part size), seen by the broker: the refusals wrap the unexported `errInvalid` (`fleet/hfsc/name.go:14` at `c43562c`), so `wire.FromError` returns false and the broker cannot recognise them (the PLAN's Phase P3 "Follow-ups P3 must decide" (e); record pass 12, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Export ErrInvalid (Recommended)") — `errInvalid` is renamed to the exported sentinel `hfsc.ErrInvalid` (section 3, amended). Every invalid-argument refusal of the engine wraps it, so a caller matches it with `errors.Is`; it carries no catalog code, and `wire.FromError` still returns false for it. The P3 broker answers a request whose engine call fails with an error that wraps `ErrInvalid` with JSON-RPC `-32602`, `data.reason` `invalid_value`, and a message that quotes nothing of the input or the engine's text | `TestErrInvalidExported` (P3, package `hfsc_test`): each public refusal path (`Create` with a name that is not NFC, an operation key that is not 32 hex, a negative size, a malformed digest, a bad annotation key; `Ingest` with a `SourceKey`; `IngestFrom` with a nil `Source`; `Publish` with an audience over 256 bytes; `New` with a part size that is not a power of two) returns an error that `errors.Is` `hfsc.ErrInvalid` and is not an `*hfsc.Error`. The broker half, `TestInvalidArgumentIsInvalidParams` (P3, `broker`): a `begin` whose name is NFD is answered `-32602` with reason `invalid_value`. Plants, each in a scratch copy: the NFC refusal built with `errors.New` instead of wrapping `ErrInvalid`; the operation-key refusal returned as a catalog `*hfsc.Error`; each FAILs `TestErrInvalidExported`. Broker half: the broker answering an `ErrInvalid` refusal with `-32603` FAILs `TestInvalidArgumentIsInvalidParams` |
| G16 | `wire.Decode` into a struct that already holds a message (a reused target): `encoding/json/v2` merges into it (`fleet/hfsc/wire/decode.go:39` at `c43562c`), so a member the new message omits keeps its old value (the PLAN's "Follow-ups P3 must decide"; record pass 12, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Decode zeroes the target (Recommended)") — `Decode` sets the target to its zero value before it reads anything (section 8, amended), so a reused struct gets replace semantics: after a successful `Decode` it holds exactly the new message, and after a refused one it holds the zero value, never a stale member | `TestDecodeReplacesTarget` (P3, `fleet/hfsc/wire`): a `BeginParams` decoded with `size`, `digest`, `ttlSeconds`, `partBytes` and `window`, then a message without them into the same value, holds none of them; a `StatusResult` with a `receipt`, then one without, has a nil `Receipt`; a `WriteParams` whose second `Decode` is refused holds the zero value and a nil `Payload()`. Plant, in a scratch copy: the zeroing removed FAILs it |
| G17 | `ReadResult.length` of 0: a read at the very end of an object returns 0 bytes, while the wire refuses a `length` below 1 (`fleet/hfsc/wire/validate.go:230`, reached through `:369`, at `c43562c`) (the PLAN's "Follow-ups P3 must decide"; record pass 12, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Allow 0 only with eof (Recommended)") — `ReadResult` gains the optional member `eof`, a boolean present only as `true` (A.1: a present optional member is never empty), marking that `offset + length` is the end of the object. A `ReadResult` `length` of 0 is valid only with `eof: true` (`data` is then `""` and `partSha256` the SHA-256 of the empty input); without it, 0 is refused with `-32602`. `eof: true` may accompany any `length`. `WriteParams.length` and `ReadParams.length` stay at least 1. The schema says the same: `ReadResult.length` has minimum 0, `eof` is `{"type":"boolean","const":true}`, and an `if` `length` is 0 `then` `eof` is required (Appendix A.3, amended) | `TestReadResultZeroLengthOnlyAtEOF` (P3, `fleet/hfsc/wire`): length 0 with `eof: true` decodes, encodes and decodes again; length 0 without `eof`, and `eof: false`, are refused `-32602`; length 5 with `eof: true` decodes; `WriteParams` and `ReadParams` with length 0 are refused; `Encode` refuses a length-0 `ReadResult` without `EOF`. `TestSchemasMatchAppendixA` (W4) with the amended transcription, and `TestWireFixtures` with a valid and two invalid `ReadResult` fixtures. Plants, each in a scratch copy: length 0 accepted without `eof`; `ReadResult` kept at a lower bound of 1 (length 0 with `eof` refused); `WriteParams` given the read rule (length 0 accepted); each FAILs `TestReadResultZeroLengthOnlyAtEOF`; the `if`/`then` dropped from the generator's post-processing FAILs `TestSchemasMatchAppendixA` |
| G18 | The broker must bind its socket and write `run/endpoint` where the janitor reads them, but `hfsc.Store` keeps the instance directory unexported (`fleet/hfsc/store.go:63,316` at `4893ba3`) while `ipc.Listen` takes it as `Config.Dir` (`fleet/internal/ipc/listen_unix.go:52`) (the PLAN's Phase P3 pass 1, open case 1; record pass 13, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Export Store.RunDir() (Recommended)") — section 3 gains `(*Store).RunDir() string`: the absolute path of the instance's `run/` directory, created `0700` by `New`, where `broker.sock` and `endpoint` live (section 4, row S14); it is the one path of the instance directory the engine exports. `broker.ListenAndServe` calls `ipc.Listen` with `Config.Dir` set to `RunDir()`'s parent (the instance directory, which `ipc` joins with `run`) and `Config.Instance` to that parent's base name (section 7, amended) | `TestRunDir` (P3, `fleet/hfsc`, package `hfsc_test`): `RunDir()` is absolute, ends in `instances/<32 hex>/run` under the root, is a directory (mode `0700` on Unix), and differs between two Stores on one root. `TestDeadInstanceTempSocketReclaimed`'s live case (S14, `broker`, Unix): `ListenAndServe` writes `RunDir()/endpoint` naming its temp-fallback directory, and `Shutdown` removes that directory. Plant, in a scratch copy: `RunDir` returning `<root>/run` (the namespace root's) FAILs `TestRunDir` |
| G19 | Section 7's spool profile needs a staging file created `O_CREATE\|O_EXCL\|O_RDWR` whose descriptor is kept, a copy into the store hashing from that descriptor (T2, T3, T18) and twice the size reserved (T14); the engine's staging file is write-only (`fleet/hfsc/upload.go:185` at `4893ba3`), its reservation internal (`:181`), and section 4 confines every file operation to the instance's `os.Root` (the PLAN's Phase P3 pass 1, open case 2; record pass 13, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Engine spool API (Recommended)") — section 3 gains `(*Store).CreateSpool(ctx, IngestSpec) (Spool, error)` and `Spool` (`Path`, `Commit(ctx, size, digest)`, `Abort`, `Close`). `CreateSpool` admits as `Create` does but reserves twice the size (declared, or the class `MaxSize` when unknown) in the staging pool, and creates `staging/<upload-id>.spool` through the instance's `os.Root`, `O_CREATE\|O_EXCL\|O_RDWR`, `0600`, keeping the descriptor; `Path` is its absolute path. `Commit` reads only through that descriptor (`ReadAt` from 0 to its end), never re-opening the path, writing through the upload's counting, hashing and part-digest path into the ordinary staging file, then runs section 4's commit protocol; the counted size must equal `size` (else `state_conflict`) and the SHA-256 `digest` (else `integrity_failure`); the descriptor is closed and the spool file removed after the copy; the doubled reservation is released at step 6. `Abort` and `Close` close the descriptor, remove the file and release the reservation. Nothing outside the `os.Root` is opened (sections 3 and 7, amended) | `TestSpoolCopyVerifies` (T2), `TestSpoolLateWriteIgnored` (T3), `TestSpoolDoubleReservation` (T14) and `TestSpoolPathSwapIgnored` (T18), in `fleet/hfsc` through this API; `TestCreateSpoolConfined` (`fleet/hfsc`): the path is the instance's `staging/<id>.spool`, exists before any producer write (mode `0600` on Unix), cannot be created again, and `Abort` removes it and frees the operation key. Plants, in scratch copies: T2's, T3's, T14's and T18's (the PLAN's map); the spool file opened `O_WRONLY`, so `Commit` cannot read its own descriptor, FAILs `TestSpoolCopyVerifies` |
| G20 | T13's producer must report an unusable spool path before any byte and fall back under the same operation key, but no method or `AbortParams.reason` names that report, and section 8's `begin` row makes a retry with another `profile` an `operation_conflict` (the PLAN's Phase P3 pass 1, open case 3; record pass 13, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Abort, then begin again (Recommended)") — no wire change. The producer sends `hfsc.abort`, `reason` `cancelled`, for the spool allocation before writing any byte, then `hfsc.begin` with the same `operationKey` and members and `profile` `jsonrpc`. An allocation aborted before its commit frees its operation key: the broker drops its `begin` entry and the engine's upload is aborted, so that `begin` is a new allocation (a new `uploadId`), not `operation_conflict`, and the spool file is removed. A committed allocation's key is never freed: `abort` returns its receipt (section 6 and row T13, annotated) | `TestSpoolFallbackBeforeFirstByte` (T13; native on the three hosts, over `ListenAndServe` and `remote.Dial`); `TestAbortedAllocationFreesKey` (`broker`): `begin` with `spool`, `abort` with `cancelled`, then `begin` with the same key and `jsonrpc` is a new allocation that commits; after that commit, `abort` returns the receipt and a `begin` with a changed member is `operation_conflict`. Plants, in scratch copies: the broker keeping its `begin` entry after an abort FAILs `TestAbortedAllocationFreesKey`; T13's (the PLAN's map) |
| G21 | Section 7's broker-wide aggregate memory reservation for post-authentication frames has no number and no rule for a frame over it, and `frame.Codec.Read` allocates right after its ceiling check (`fleet/internal/frame/frame.go:93` at `4893ba3`) (the PLAN's Phase P3 pass 1, open case 4; record pass 13, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Configurable, no default") — `broker.Options.FrameMemory` (bytes) bounds the post-authentication frame bodies one `broker.Server` holds at once, across its connections. No default: 0 takes no reservation. Set, the broker reads the 4-byte length, checks the 2 MiB ceiling, and reserves that many bytes before the body is allocated, releasing them when the request's handling ends (section 7, amended). P8 sets it. **Risk accepted by the ruling:** until P8 configures it, the broker's post-authentication frame memory is unbounded in aggregate: each authenticated connection may hold one 2 MiB body, and authenticated connections are bounded only by the grants minted (one live session each). *Confirmed by the owner, 2026-12-22 (record pass 14), verbatim: "Confirm as built (Recommended)". The ruling named no rule for a frame that does not fit; the rule below is the builder's call, P3 pass 2:* a frame longer than `FrameMemory` itself closes the connection before any body byte is read; a frame that fits but finds too little free waits for a release, bounded by section 7's 30-second no-progress deadline and by shutdown, then closes the connection | `TestFrameMemoryReservation` (`broker`): unset, a 1 MiB frame is read and answered; set to N, a frame of length N+1 closes the connection with no body byte read (a counting reader); a frame that fits waits while another connection holds the reservation, and is read and answered once that is released. Plants, in scratch copies: the reservation taken after the body is read FAILs it; `FrameMemory` ignored FAILs it |
| G22 | A `begin` outside the grant's limits, beyond row A4's byte ceiling: a class not among the grant's classes; one past the grant's `MaxObjects`; the byte ceiling counted at `begin` and at `write`, with an aborted allocation's charge given back (P3 pass 2, builder's call 2; record pass 14, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Confirm all (Recommended)") — a `begin` whose class is not among the grant's classes is refused `media_type`; one past the grant's `MaxObjects` is refused `quota_exceeded`; the byte ceiling counts the declared size at `begin` and counted bytes past it at `write`, and an aborted allocation gives its charge back | the byte ceiling is pinned by `TestGrantCeiling` (`broker`): a declared size over the ceiling and the first excess byte are both `too_large`. ~~**No pinning test yet** for the `media_type` refusal, the `quota_exceeded` refusal or the charge given back on abort (hand-back, record pass 14)~~ *Record pass 15, 2026-12-22 (owner ruling on the gap, verbatim: "Pass 3: add the tests (Recommended)"; landed in P3 pass 4):* `TestGrantClassAndObjectLimits` (`broker`): an image `begin` under a text-only grant is `media_type` and allocates nothing; with `MaxObjects` 2, one committed and one pending, a third `begin` is `quota_exceeded`. `TestAbortReturnsCharge` (`broker`): under a 1,000-byte ceiling, a declared 600 and then 600 counted bytes each refuse a second 600 as `too_large` until aborted, after which a 1,000-byte `begin` is accepted. Plants, in scratch copies: the class check removed; the object count not checked; the charge kept on abort |
| G23 | The broker's surface beyond section 7's names (P3 pass 2, builder's call 3; record pass 14, 2026-12-22): `Options` holds `Namespace`, ~~`Policies` (nil means `hfsc.DefaultPolicies()`),~~ `FrameMemory`, `Link` (sets the receipt's URI and `ReadMax`), `OnListen`, `Logger` and `Clock`; `Endpoint()` returns the bound address for `MCP_HFSC_ENDPOINT`. *Record pass 15, 2026-12-22:* the confirmed `Policies` call ("the host passes the overrides it gave the Store") did not match the code, which took a non-nil list as the whole set (the PLAN's Phase P3 pass 3, result 1) | decided (owner ruling, 2026-12-22, verbatim: "Confirm all (Recommended)") — as the pass 2 entry lists. *Amended, record pass 15 (owner ruling, 2026-12-22, verbatim: "Broker reads the Store's policies (Recommended)"):* `broker.Options` has no `Policies`; `broker.New` reads the class policies, for the frame plan, the type-to-class map, grant classes and class deadlines, from `store.Policies()`, the Store's merged set (section 3, amended), so every class the Store accepts the broker accepts, under the Store's overrides | `OnListen` is used by `TestDeadInstanceTempSocketReclaimed` (`broker`, `listen_unix_test.go`) and by `remote`'s spool test (`spool_test.go`, `OnListen` on `broker.New`), `Clock` by `remote`'s `TestClassDeadlines`, `FrameMemory` by `TestFrameMemoryReservation` (G21). ~~**No pinning test yet** for `Policies` nil meaning `DefaultPolicies()`, for `Link`, or for `Endpoint()` as such (hand-back, record pass 14)~~ *Record pass 15, 2026-12-22 (owner ruling on the gap, verbatim: "Pass 3: add the tests (Recommended)"; landed in P3 pass 4):* `TestDefaultPolicies` (`broker`): over a Store with no overrides, each default class's grant and each allowed type's `begin` expire after its default deadline; over a Store given one image override (deadline 3 minutes), the image grant and an `image/png` `begin` expire after 3 minutes, and `Mint` for `ClassText` succeeds and a `text/plain` `begin` is accepted, both at the text default. `TestLinkSetsReceipt` (`broker`): `Link`'s URI and `ReadMax` on the commit, commit-retry and status receipts. `TestEndpointReportsBinding` (`broker`): `Endpoint()` is empty before `ListenAndServe`, then the address `OnListen` got, and a client dialling it authenticates. Plants, in scratch copies: the broker given only the overridden classes (the pre-ruling whole-set behaviour) and the broker ignoring the Store's overrides FAIL `TestDefaultPolicies`; `Link` not applied on status FAILs `TestLinkSetsReceipt`; `Endpoint()` left empty FAILs `TestEndpointReportsBinding` |
| G24 | The wire details of the broker's answers (P3 pass 2, builder's call 4; record pass 14, 2026-12-22): a receipt's `uploadId` is the broker's, the one `begin` returned; a malformed post-authentication envelope closes the connection, with no `-32700`; a `begin` the plan does not send to spool, under `spool`'s offer or not, gets `jsonrpc` with no `spoolPath` | decided (owner ruling, 2026-12-22, verbatim: "Confirm all (Recommended)") — as the pass 2 entry lists | the no-`spoolPath` case is pinned by `TestAbortedAllocationFreesKey` (`broker`, `broker_test.go`: the `jsonrpc` begin's `SpoolPath` must be empty). ~~**No pinning test yet** for the receipt's `uploadId` (`TestCommitRetrySameReceipt` compares two receipts with each other, not with the `begin`) or for the malformed envelope closing the connection (hand-back, record pass 14)~~ *Record pass 15, 2026-12-22 (owner ruling on the gap, verbatim: "Pass 3: add the tests (Recommended)"; landed in P3 pass 4):* `TestReceiptCarriesBrokerUploadID` (`broker`): for `jsonrpc` and `spool`, the commit, status and abort-after-commit receipts carry the `uploadId` `begin` returned. `TestMalformedEnvelopeCloses` (`broker`): nine malformed post-authentication envelopes (not JSON, not an object, `jsonrpc` 1.0, a numeric id, an empty id, no method, array params, an unknown member, trailing content) each close the connection with no response. Plants, in scratch copies: the engine's upload ID in the receipt; a malformed envelope answered `-32700` |
| G25 | `remote`'s client behaviour beyond the engine's names (P3 pass 2, builder's call 5; record pass 14, 2026-12-22): one request at a time per session, with no pipelining under `window`; `IngestFrom` with a `SourceKey` makes its own transfer, single-flight being the engine's; `Ingest` refuses a `SourceKey` as the engine does | decided (owner ruling, 2026-12-22, verbatim: "Confirm all (Recommended)") — as the pass 2 entry lists | `Ingest` refusing a `SourceKey` is pinned at the engine by `TestSharedSourceOwnedByFlight` (`fleet/hfsc/concurrency_test.go`, the refusal of `Ingest` with a `SourceKey`) and `TestErrInvalidExported` (`errinvalid_test.go`). ~~**No pinning test yet** for `remote`'s one-request-at-a-time rule or for `IngestFrom` with a `SourceKey` making its own transfer (hand-back, record pass 14)~~ *Record pass 15, 2026-12-22 (owner ruling on the gap, verbatim: "Pass 3: add the tests (Recommended)"; landed in P3 pass 4):* `TestOneRequestAtATime` (`remote`): while one request's reply is held unread, eight more calls from other goroutines send nothing, the session lock is held, and all nine are answered in turn with no request sent while an earlier reply was outstanding. `TestIngestFromSourceKeyOwnTransfer` (`remote`): two concurrent `IngestFrom` calls with one `SourceKey`, one `Client` each, each open their own source and commit under their own upload ID, with the same digest; it carries the same bytes at once, which needs row S18's fix. Plants, in scratch copies: `Client.call` without the session lock FAILs `TestOneRequestAtATime`; `IngestFrom` refusing a `SourceKey` FAILs `TestIngestFromSourceKeyOwnTransfer` |
| G26 | A spool upload under a grant with `MaxBytes`: `begin` charges the declared size (0 when unknown), and a spool upload sends no `write`, so nothing charges the bytes it commits; 5,000 bytes committed under a 1,000-byte grant (`fleet/hfsc/broker/methods.go:210,218,366-367` in P3's working tree; the P3 code review's probe; the PLAN's Phase P3 pass 5; record pass 16, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Pass 5: all five (Recommended)") — row A4's ceiling holds for spool. In `commit`, before `Spool.Commit` is called, and so before it can return a receipt, the broker charges the bytes past the allocation's charge against the grant: the commit's `size`, which `Spool.Commit` requires to equal the bytes it counted (`u.n`, row G19) before it publishes, so the charge is `u.n` whenever a receipt can result. Over the ceiling, the allocation is dropped (the engine's spool aborted, the charge given back, the key freed) and the commit is refused `too_large`, with nothing copied. A commit whose `size` differs from the bytes in the file is refused `state_conflict` by `Spool.Commit` (G19), and the allocation's drop gives its charge back | `TestGrantCeiling` (`broker`), its spool leg: under a 1,000-byte grant, a spool `begin` of unknown size with 5,000 bytes in the file commits `too_large` and leaves no object, publication, upload or staging; a spool commit declaring 500 bytes with 5,000 in the file is refused and commits nothing; a 1,000-byte spool upload commits, and a further spool upload's 1 byte is then `too_large`. Plant, in a scratch copy: the spool commit's charge removed (the pre-fix code) |
| G27 | A `remote` upload that fails on the producer's side (a source read error, a refused `write`, a spool write error, a refused `commit`): `fail` marks it aborted locally, so `Abort` and `Close` return without sending `hfsc.abort`, and the broker keeps the allocation's staging reservation (the class `MaxSize` when the size is unknown), its upload slot and its operation key until the grant is revoked (`fleet/hfsc/remote/upload.go:104-115,236,270`; the review's probe: 200,000,000, then 400,000,000 bytes of staging held after two failed `Ingest` calls; record pass 16, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Pass 5: all five (Recommended)") — the client sends `hfsc.abort` whenever the broker side may still be receiving: from `begin` until a commit succeeds or an `hfsc.abort` has been sent, whatever the local state. `Abort` and `Close` send it at most once. A lost session is not an error (revocation or shutdown aborts at the broker, as before); after a local failure the abort's own reply is not returned, since the upload's failure already was. A committed upload's `Abort` sends nothing | `TestFailedIngestAbortsAtBroker` (`remote`): `Ingest` of `application/octet-stream` and of `text/plain` from a source that fails after 300 KiB returns the source error, and the Store's `Usage` then shows no staging and no upload. Plant, in a scratch copy: `Abort` returning before `hfsc.abort` once the upload has failed locally (the pre-fix code) |
| G28 | An authenticated peer that sends a frame's 4-byte length and then stalls mid-body: the read deadline cleared after authentication is never re-armed, so the peer holds its reserved frame memory until it goes, and with `FrameMemory` set every other session's frames wait behind it (`fleet/hfsc/broker/conn.go:95,198-202`; the review's probe: another session answered only when its own client gave up, after 10 s; record pass 16, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Pass 5: all five (Recommended)") — section 7's "No progress: 30 seconds" bounds every post-authentication frame body: once the length has been read and its memory reserved, the broker sets a 30-second read deadline for the body and clears it once the body is read. A body not complete by then closes the connection and releases its reservation, and the other sessions proceed. The wait for a frame's first byte is not bounded by it: an idle session stays open (its grant's expiry, its revocation and a newer session end it). The bound is a `broker` test seam, an unexported field set to the 30-second constant by `New`, so no test waits 30 seconds | `TestStalledBodyClosed` (`broker`): `FrameMemory` 1 MiB and the bound shortened through the seam; one session sends a 1 MiB frame's length and one body byte and stalls; another session's `status` is answered (`unavailable`, an unknown key) and the stalled session is closed; after an idle wait of three bounds, the answered session still serves a request. Plants, in scratch copies: the body deadline not set (the pre-fix code); the deadline set before the length is read and never cleared, so an idle session is closed |
| G29 | Windows: a spool file its producer still holds when the engine drops it (an abort while the producer writes, or a producer that keeps its handle past `commit`). Go's `os.OpenFile` opens without `FILE_SHARE_DELETE`, so the remove fails with a sharing violation, and `drop` discarded that error: the file stayed in `staging/`, uncounted, until the next `New` (`fleet/hfsc/spool.go:77-84`; record pass 16, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Pass 5: all five (Recommended)"; of the ruling's two choices, the file is counted and left, and the remove is retried by the sweep) — section 7 deletes the staging file only after the producer has closed it, and the engine cannot know when that is. A spool file whose remove fails for any reason but absence is kept: its size, read through the engine's descriptor before that is closed, is counted in the staging pool, so admission sees it; every sweep (the lazy sweep at admission and open, and `Run`'s) retries the remove and releases the count once the file is gone; `New`'s recovery removes any left at a restart (row S7). Each kept file is reported by a debug log line naming its class and size, as an object delete kept for a later sweep is (row R9). Chosen over a retry inside `drop`, because `drop` runs under the upload's lock, so a retry there waits on the producer for as long as it holds the handle, and a bounded retry still leaves the file uncounted when the producer outlasts it | `TestSpoolHeldByProducerCounted` (`fleet/hfsc`, native Windows): a producer handle opened without `FILE_SHARE_DELETE` (`CreateFile`, share read and write) writes 5,000 bytes; after `Abort` the file is still there and `Usage().Staging` is 5,000; a sweep with the handle open keeps both; once the handle is closed, a sweep removes the file and `Staging` is 0. Plant, in a scratch copy, `goos` windows: `drop` discarding the remove's error (the pre-fix code) |
| G30 | The spool copy in `Spool.Commit` ignores its context, and the broker runs it with `context.Background()` under the grant's mutex, so `RevokeGrant` and `Shutdown`, which take that mutex to abort, wait behind a copy of up to the class `MaxSize` (`fleet/hfsc/spool.go:125-145`, `fleet/hfsc/broker/methods.go:366`; record pass 16, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Pass 5: all five (Recommended)"; of the ruling's two choices, the copy honours the context) — the copy checks its context before each 32 KiB read; a context ended during the copy aborts the upload (staging file, spool file and reservation released, as G19's `Abort`) and `Commit` returns the context's error, with nothing committed. Once the copy is done, the commit protocol runs as one unit, as before (row T17). The broker calls `Spool.Commit` with a context that closing the session cancels, and `RevokeGrant` and `Shutdown` close the session before they take the grant's mutex. Chosen over copying outside the grant's mutex, because the engine holds the upload's own lock across the copy, so `RevokeGrant`'s abort would still wait for the whole copy on that lock; only a copy that stops when cancelled bounds the wait, and the grant's state machine stays under one lock with no new state. *Record pass 17, 2026-12-22 (G32):* a session context that ends after the copy is T17's uncertain commit; the broker resolves it from the engine and keeps the charge, the key and the publication | `TestSpoolCommitHonoursContext` (`fleet/hfsc`): a context cancelled at the copy's first staging write (the `write` seam) stops the copy before the file's end; `Commit` returns `context.Canceled`; no object, publication or staging remains and the spool file is removed. `TestRevokeDuringSpoolCommit` (`broker`): through a seam called just before `Spool.Commit`, `RevokeGrant` runs while the commit is in progress; the commit's context is cancelled, `RevokeGrant` returns, and nothing is committed. Plants, in scratch copies: the copy ignoring its context (FAILs each test, one case each); the broker passing `context.Background()` (FAILs `TestRevokeDuringSpoolCommit`) |
| G31 | `remote.Client.Status` reconnects only when its connection is already known lost (`c.nc` nil); when the broker has closed the session underneath it (a newer session of the grant, row G28's bound, a shutdown), the first `Status` meets the closed connection and returns `ErrUnavailable` without reconnecting (`fleet/hfsc/remote/client.go:264-285`; record pass 16, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Windows plant + reconnect (Recommended)") — when the `status` request fails on a lost connection and `Status` did not reconnect before sending it, it reconnects once, as row T9's reconnect (the newest session wins; the same `commitSent` rule), and sends `status` once more. A refused reconnect, or a second lost connection, maps as T9: `ErrUncertain` after a commit was sent, `ErrUnavailable` otherwise. A context already ended is not retried | `TestStatusReconnectsAfterBrokerClose` (`remote`): a client with a receiving upload; a second client of the same grant authenticates, so the broker closes the first's session; the first client's `Status` returns the upload `receiving` under a new epoch. Plant, in a scratch copy: `Status` without the retry (the pre-fix code) |
| G32 | A spool commit whose session context ends after the copy: G30 passes the session's context through all of `Spool.Commit`, so the engine runs the commit as one unit and, the context having ended, returns `ErrUncertain` with the object published (T17); the broker's error branch dropped the allocation as an abort, refunding its charge, freeing its key and leaving the publication out of the grant's (`fleet/hfsc/broker/methods.go:383,394-399`, `fleet/hfsc/broker/grant.go:201-210` in P3's working tree; the pass 5 delta review's probe: 2,000 bytes committed under a 1,000-byte grant, and `status` of the first key `unavailable`; the PLAN's Phase P3 pass 6; record pass 17, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Pass 6: fix it (Recommended)") — an `ErrUncertain` from the engine's commit is not an abort: the broker does not drop the allocation, and its charge and operation key stay. It resolves the operation from the engine (`Store.Status` under the operation key, with a context of its own, since the session's has ended). When the engine reports it `committed` with a receipt, the allocation becomes committed with that receipt as if `Spool.Commit` had returned it: `Link` applied, the broker's upload ID, the publication added to the grant's. Row T7's retry then returns that receipt, row T9's `status` reports `committed` with it, and A12's `stat` and `read` find the publication. Any other resolution keeps the allocation as it was, charge and key held; a commit retry then meets the engine's own state, and a rolled-back upload is refused and dropped (G20). The `commit` call itself answers as T17 says, "the caller gets `ErrUncertain`, and `Status` resolves it": the engine's error, `state_conflict` on the wire. Its session has ended, so a client sees a lost connection after its commit was sent and resolves the operation through T9. G26's charge, taken before `Spool.Commit`, is kept, so the ceiling counts every byte a receipt can name. The test ends the session from the engine's public `Options.Validator`, which the commit calls after the copy and the spool file's drop, inside the unit T17 runs whole; the review's probe ended it at the `linked` step through a scratch export of the engine's unexported step seam. Both reach the same branch (the engine's commit done, its context ended), and exporting a step seam from `hfsc` for a test would add production API | `TestUncertainSpoolCommitKeepsCharge` (`broker`): a 1,000-byte grant; the Store's `Validator`, on its first call, authenticates a second session of the grant, so the broker closes the first session and the first commit's context ends after the copy. The first session's commit gets no receipt. The grant stays charged 1,000 bytes. The second session's `status` of the first key answers `committed` with the engine's receipt (its publication, the broker's upload ID). A commit retry under the new epoch returns the same receipt. `stat` of the publication answers. A second spool upload's 1,000 bytes are refused `too_large`, and the Store holds one object. Plant, in a scratch copy: `dropLocked` restored on `ErrUncertain` (the pre-fix code). *Record pass 19, 2026-12-22 (G43):* the "keeps the allocation as it was" fallback is re-checked against the engine when the allocation's class deadline passes, before any refund. |
| G33 | `Client.reconnect` (G31) dials a new session whenever it is called, without checking whether another caller has restored the connection since this caller's request found it lost. Two `Status` calls that meet one lost session each reconnect, and the later replaces the earlier's fresh session, spending one more of the grant's four sessions (C6) (`fleet/hfsc/remote/client.go:300-307` in P3's working tree; the pass 5 delta review; record pass 17, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Pass 6: fix it (Recommended)") — `reconnect` re-checks the connection under the Client's lock. When another caller has already restored it, `reconnect` dials nothing and the caller's retry uses the restored session. It reconnects only when the connection is still lost. A closed Client is still not reconnected, and the retry's outcome mapping is G31's, unchanged | `TestConcurrentStatusReconnectsOnce` (`remote`): a test seam in `Status`, an unexported Client field that is nil in production, is called between a `status` request found lost and the reconnect. There, a second `Status` of the same Client runs on another goroutine to completion and reconnects the lost session itself; then the first resumes. Both return the upload `receiving`, and the client dialled once after the broker closed its session. Plant, in a scratch copy: `reconnect` without the re-check (the pre-fix code) |
| G34 | HFSC's handshake after A.6.1's additions: every new `Protocol` field at its zero value, as `HFSCProtocol()` returns it; `Hello.Ext` and `Grant.Ext` nil (0046's CS2 part (a) pass 1 stopped on the package as PS built it; record pass 18, 2026-12-22) | decided (owner rulings, 2026-12-22, verbatim: "CS2 extends it additively (Recommended)"; "One contract; CSSA's A.9 conforms (Recommended)") — `Machine`, `Client` and `Transcript` behave as at `c5d832d`. V1 and V2, HFSC's wire messages and the bytes of every HFSC reply do not change. HFSC's existing tests run unchanged and pass: the list is in A.6.1. A hello offering encodings `["identity","x"]` still gets `["identity"]` (intersection) | The A.6.1 list, unchanged; `TestProtocolDefaultsAreHFSC` (`fleet/internal/handshake`, `extension_test.go`): each new field of `HFSCProtocol()` is zero, and that hello's result encodings are `["identity"]`. Plants, in a scratch copy: `HFSCProtocol()` sets `SelectEcho`; `Hello.Ext` encoded under a JSON name, so `TestPreAuthStateMachine`'s bodies change |
| G35 | Where a protocol's own members enter T; their order and encoding; an element over 4096 bytes; an `Extend` error (record pass 18) | decided (the same rulings) — `T = T_A6 ‖ X` after `result.serverNonce` (A.6.1). X is the protocol's members, each through `AppendLP`, in its declared order; LP("") stands for an absent member. An element over 4096 bytes is `ErrTranscript`. That error, or any `Extend` error, closes the hello with no response, and the `Client` returns it without sending auth. *Record pass 21, 2026-12-22 (owner ruling, verbatim: "Accept all seven (Recommended)"; the A27 review's case 7):* a protocol's labels are non-empty, each begins with the protocol's name (`Protocols[0]`) and one space, and no label of one protocol equals any label of another; `HFSCLabels()` and CSSA's labels (0046 A1) meet the rule | `TestExtensionAppendedAfterServerNonce` (a two-member `Extend` gives exactly T_A6 ‖ LP(a) ‖ LP(b)); `TestExtensionElementBound` (4097 bytes closes, and the client sends nothing). Plants: `Extend` spliced in before the result's members; `AppendLP` without its bound. *Record pass 21:* `TestHandshakeLabelsDistinct` (`fleet/cssa/wire`, which holds CSSA's labels and imports this package's `HFSCLabels()`): every label non-empty and prefixed `hfsc/1` or `cssa/1` and a space, all eight distinct. Plants: a CSSA label set to `"hfsc/1 server proof"`; a CSSA label left empty |
| G36 | A protocol's hello: its own members, unknown, duplicate, missing or malformed members (record pass 18) | decided (the same rulings) — `Protocol.DecodeHello` decodes it, and nil keeps HFSC's decode. A decode error closes with no response, before the lookup, the same for every credential. The decoded `Hello.Ext` reaches `Extend`, `PreLookup`, `UsableHello` and `Authorize` | `TestProtocolDecodesHello` (a test protocol's member reaches each hook; an unknown member closes with no lookup call). Plant: `onHello` decoding `Hello` whatever `DecodeHello` holds |
| G37 | `usable` that needs the hello and the selected profile; an unknown credential (record pass 18) | decided (the same rulings) — `Protocol.UsableHello(found, g, h, r, now)` is called once per decoded hello after the lookup and the selection, before the proof, with `found` false for an unknown credential. Its false result selects the dummy key, with the same reply shape and lengths as A3. *Record pass 21, 2026-12-22 (owner ruling, verbatim: "Accept all seven (Recommended)"; the A27 review's case 5):* the `Machine` computes `usable := found && UsableHello(found, g, h, r, now)`. The hook is still called for an unknown credential, and its true answer for one never selects a key | `TestUsableSeesHelloAndProfile` (called once for a known and once for an unknown credential, with the hello's `Ext` and the selected profiles). Plants: the call skipped when the lookup finds nothing; the profiles passed before selection. *Record pass 21:* `TestUnknownCredentialNeverUsable` (an `UsableHello` that always answers true, called once; an unknown credential gets the reply shape and lengths of an unusable known one, and its auth gets no reply). Plant: `found &&` removed |
| G38 | The profile rule: a protocol whose result must echo its offer (record pass 18) | decided (the same rulings) — `Protocol.Selection`: `SelectIntersect`, the zero value and HFSC's, or `SelectEcho`, which copies the offer's profiles and encodings and takes the first offered protocol the settings list (none listed: close). Both depend on the offer and the settings only, are made before the lookup, and never depend on the credential. *Record pass 21, 2026-12-22 (owner ruling, verbatim: "Accept all seven (Recommended)"; the A27 review's case 6):* under `SelectEcho`, a hello whose `profiles` or `encodings` holds an entry the settings do not list, or the same entry twice, closes with no response, before the lookup, the same for every credential | `TestSelectEchoesOffer` (echo returns the offer for a known, an unknown and an unusable credential alike; the result does not alias the hello). Plant: echo mode intersecting with the settings. *Record pass 21:* `TestSelectEchoRefusesUnlistedOrRepeated` (an unlisted profile, an unlisted encoding, a repeated profile and a repeated encoding, each with a known and an unknown credential: no reply, `closeConn` true, no lookup call). Plants: the offer echoed without the listed check; the repeat check removed |
| G39 | The client under `SelectEcho` given `result.profiles` unequal to its offer: empty, reordered, a subset (0046 CS2 part (a) pass 1: `Client.verify`, `client.go:40`, accepted `[]` for an offer of `["default"]`; record pass 18) | decided (the same rulings) — the client refuses with no auth (`ErrUnavailable`, or `ErrUncertain` after a commit), as A.6 step 3. The comparison is element by element, with no helper that A17's scan forbids. Under `SelectIntersect` the subset check is unchanged | `TestClientRequiresEchoedProfiles`; `TestProofCompareConstantTime` unchanged over the new code. Plants: the subset check kept under echo; the loop replaced by `slices.Equal`, which A17's scan reports |
| G40 | A refusal before the lookup (0046's 3002): the protocol rejects the hello from its own members (record pass 18) | decided (the same rulings) — `Protocol.PreLookup` runs after decoding and before selection, the lookup, `usable` and any proof. A refusal is a JSON-RPC error reply with the hello's `id`, then a close. The lookup is never called, so every credential, known or not, gets the same bytes | `TestPreLookupRefusalBeforeLookup` (a counting lookup sees no call; the reply carries the hello's `id` and the refusal's code; `closeConn` true). Plants: `PreLookup` after the lookup; the reply dropped |
| G41 | The auth result a protocol shapes (0046's `generation`); a refusal after the proof (0046's 3001 `busy`); a refusal or `Authorize` error when the proof failed (record pass 18) | decided (the same rulings) — `Protocol.Authorize` is called once, only after `Verify` succeeds and `usable` is true. Its `Admission.Result` is sent as the auth result. Its `Admission.Refusal` is sent as a JSON-RPC error reply with the auth's `id`, then a close. An error closes with no response. A failed proof or an unusable credential closes with no response and never calls `Authorize`. Nil keeps `{sessionId, limits}`. *Record pass 21, 2026-12-22 (owner ruling, verbatim: "Accept all seven (Recommended)"; the A27 review's case 4):* the `Grant` in `AuthContext` is the hello's lookup, and a credential can change before the auth arrives. A protocol whose credentials change while connections are open re-reads its own table in `Authorize`, under its own lock, and returns an error (a close with no response) when the credential is revoked or no longer usable; its cap check and its increment are one critical section. The `Machine` is unchanged by this: it calls `Authorize` once, after `Verify` and `usable`. CSSA's side is 0046 row A29 | `TestAuthorizeShapesResultAfterProof`; `TestRefusalOnlyAfterProof` (a wrong proof with `Authorize` refusing everything gets no reply). Plants: `Authorize` called before `Verify`; called when `usable` is false. *Record pass 21:* CSSA's re-read and single critical section are pinned by 0046 A29's `TestRevokedBetweenHelloAndAuth` and `TestConcurrentAuthsAtCap` |
| G42 | One JSON schema for the shared messages; a protocol schema looser than it, missing a member or left open (record pass 18) | decided (the same rulings) — `fleet/internal/handshake/schema.json` (A.6.1) holds them. HFSC's and CSSA's committed `HelloParams`, `HelloResult`, `AuthParams` and `AuthResult` conform. At `c5d832d` both protocols' files pass all 24 checks, so neither protocol's schema files change. *Record pass 21, 2026-12-22 (owner ruling, verbatim: "Accept all seven (Recommended)"; the A27 review's case 3):* JSON `null` for any shared member fails the schema, because no member's type admits it, and a protocol's `DecodeHello` refuses it too; `encoding/json/v2` decodes `null` into a value field as absent (the review's probe), so the decoder checks for it. A protocol's decoder refuses everything its schema refuses. The one documented divergence is the integer literal form: JSON Schema's `integer` admits `10.0` and `1e1`, which the decoder refuses (0046 A24). HFSC's default decode is unchanged (G34) | `TestProtocolSchemasConform` (`fleet/internal/handshake`, `schema_test.go`, which reads both protocols' committed files by path and imports neither package). Plants: CSSA's `clientNonce` pattern widened; HFSC's `profiles` `maxItems` 9; CSSA's `sessionId` not required; CSSA's `HelloResult` left open. *Record pass 21:* CSSA's decoder against its schema is 0046 A24's `TestCSSAHelloSchemaDecoderAgree` |
| G43 | The fallback in G32: an `ErrUncertain` from a spool commit whose resolution through `Status` is not `committed` with a receipt, or fails, keeps the allocation `receiving` with its charge and key. When the class deadline then passes, `expiredLocked` dropped and refunded it without asking the engine again, so an object the engine had in fact committed would leave the grant uncharged and unpublished (`fleet/hfsc/broker/methods.go:401-405` and `:261-264` at `7055a84`; the pass 6 delta review, which showed the branch cannot be reached today, because `Spool.Commit` returns `ErrUncertain` only after the engine's commit succeeded; record pass 19, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Re-check at expiry") — before an allocation that came from an uncertain commit is refunded at its class deadline, the broker asks the engine once more (`Store.Status` under the operation key, a context of its own). **Committed with a receipt:** the allocation is recorded as G32 says, through `committedLocked` (`Link`, the broker's upload ID, the publication made the grant's), and the charge stays; the call that met the deadline goes on as for a committed upload (`status` reports `committed` with the receipt; a retried `commit` returns it). *Record pass 20, 2026-12-22:* a retried `commit` that meets the deadline and finds the allocation committed through this re-check is held to T7 exactly as one that met it already committed: the same size and digest returns the receipt; any other declaration, of any size, is `operation_conflict`, with the committed allocation's charge, key and receipt untouched (the T7 comparison runs after the expiry check, so it sees the state the check leaves). **Any other state:** dropped and refunded as T10 says, the call answering `expired`. **`Status` fails:** the allocation is kept, charge and key held, and the call answers T17's `ErrUncertain` (`state_conflict` on the wire); the next call that meets the deadline asks again. The builder's call, from the text: T17 says "the caller gets `ErrUncertain`, and `Status` resolves it", and G32 says any resolution that is not `committed` "keeps the allocation as it was, charge and key held", "so the ceiling counts every byte a receipt can name"; an error says nothing about whether a receipt exists, so refunding on it could uncount an object the engine holds, and keeping holds a charge only until the engine can answer or the grant ends. A call at the first deadline never turns an unresolved allocation into a drop. The broker routes both resolutions (G32's, at the commit, and this one) through one unexported function; a test-only seam, nil in production, replaces it so the engine's unreachable answer can be forced, which exporting an engine seam would not need | `TestUncertainExpiryRechecksEngine` (`broker`; the commit made uncertain through G32's `Validator` technique, the seam answering "not committed" at the commit, and the clock then moved past the binary class deadline while the grant, which lives as long as its longest class, is still valid): four cases. Committed at expiry: `status` answers `committed` with the engine's receipt, the grant stays charged 1,000 bytes, the engine was asked twice in all, `stat` finds the publication, and a commit retry returns the receipt. The same, found by a commit retry. Not committed at expiry: `status` answers `expired`, the grant is charged 0, and a second `status` answers `unavailable`. `Status` fails at expiry: `status` answers `state_conflict`, the charge stays 1,000, and when the engine then answers committed the next `status` returns the receipt. Plants, in scratch copies: the re-check removed (the pre-fix code); a failed `Status` dropping the allocation; a committed answer not recorded. *Record pass 20:* `TestUncertainExpiryCommittedRetryHoldsT7` (`broker`): past the deadline with the engine answering committed, a commit retry with the same size and another digest answers `operation_conflict` and the retained `commit` declaration is unchanged; a retry of size 1,001 answers `operation_conflict` (not `too_large`), the grant stays charged 1,000, the key is held and `status` still answers `committed`; and `TestPlainExpiryNeverAsksEngine`: an allocation not from an uncertain commit, past its deadline, answers `expired` with the status seam called 0 times. Plants: the T7 block restored before the expiry check (both retry cases) |
| G44 | A protocol hook that panics: `DecodeHello`, `PreLookup`, `UsableHello`, `Extend` or `Authorize`, called by the `Machine` (the independent review of the shared contract, 0046 row A27, case 1; record pass 21, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Accept all seven (Recommended)") — the `Machine` recovers a panic in any hook it calls and closes with no response, as for a hook error. The reply and the close are the same for every credential, known or not | `TestHookPanicClosesSilently` (`fleet/internal/handshake`, `extension_test.go`): five cases, one per hook, each with a known and an unknown credential: `Frame` returns no reply and `closeConn` true, and the test process does not crash. Plants: the `recover` removed (the test binary panics, a FAIL); a recover that sends a JSON-RPC error reply |
| G45 | What `Validator.Validate` sees: section 11's whole-object checks (UTF-8 across a text object, the JSON token scan), when the validator was given the first 4,096 bytes only (`fleet/hfsc/upload.go:453-458,662`, `policy.go:24`); a validator error that wraps `ErrNotMedia`, reported as `media_type` (`upload.go:664`) (the P4 record review's Q1; record pass 22, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Accept all eight (Recommended)") — section 3 as amended: `Validate` gets `staged io.ReaderAt` over the staging file's bytes `[0, size)`, after the last write and before the link, valid only during the call. An error wrapping `ErrNotMedia` is `CodeNotMedia` with `ErrNotMedia`; any other error stays `CodeMediaType` | `TestValidatorSeesStagedObject` (`fleet/hfsc`, the new `validator_test.go`: a test validator reads byte 5,000 and the last byte of a 6,000-byte object, and its `ReadAt` at `size` returns `io.EOF`); `TestValidatorNotMediaCode` (an error wrapping `ErrNotMedia` gives `errors.Is(err, ErrNotMedia)` and `CodeNotMedia`; another error gives `CodeMediaType`). The existing `fleet/hfsc` and `broker` tests re-run, changed only in the `pausingValidator` signature (`broker/review_test.go:93`). Plants: `staged` limited to the first 4,096 bytes; `ErrNotMedia` mapped to `CodeMediaType` (the pre-ruling line) |
| G46 | Who derives a view: `Options.Derivers` accepted and never read (`store.go:134`), and section 5's "1 at a time" and section 11's (digest, preset) cache with no code behind them (the P4 record review's Q2; record pass 22) | decided (the same ruling) — section 3 as amended: `(*Store).Derive(ctx, id, preset, spec)` resolves the source publication and picks the first `Options.Derivers` entry whose `Presets(class)` lists `preset` (none: `ErrInvalid`). It ingests the deriver's output under the deriver's `IngestSpec`, charges its bytes to the source's class pool, publishes it under `spec` with `DerivedFrom` set to the source digest, and emits `EventDerived`. A second `Derive` while one runs gets `ErrBusy`. A (source digest, preset) pair whose view is still stored is published again without calling the deriver; the cache is in memory, so after a restart the next `Derive` derives again and the commit deduplicates (S6). A deriver error or the pixel bound (X9, `ErrTooLarge`) fails the call and leaves the source linkable | `TestStoreDerive` (`fleet/hfsc`, the new `derive_test.go`, with a counting test deriver): the first call derives and publishes with `DerivedFrom`; a second call for the same preset makes no deriver call and publishes the same digest again; an unlisted preset is `ErrInvalid`; a call while a derivation is held inside the deriver is `ErrBusy`; the source's class pool is charged the view's bytes; one `EventDerived` per derivation. Plants: the cache keyed by digest without the preset; the one-at-a-time limit removed; the view charged to the `image` pool |
| G47 | `httpsrc` names an object from its URL path or `Content-Disposition`, and the sanitizer of X10 and G1 is unexported (`nameFromOrigin`, `fleet/hfsc/name.go:74`; its only caller `store.go:643`) (the P4 record review's Q3; record pass 22) | decided (the same ruling) — section 3 as amended: exported unchanged as `hfsc.NameFromOrigin`, and its caller renamed. `httpsrc` takes the name from `Content-Disposition`'s `filename*` or `filename` (`mime.ParseMediaType`), else the URL path's last segment, percent-decoded, and passes it through `NameFromOrigin`, never raw | `TestNameSanitized` (X10; its table unchanged, now through `NameFromOrigin`); `TestFetchedNameSanitized` (`httpsrc`: a `Content-Disposition` file name with `../` and a NUL, an NFD name, a 300-byte name, and a URL path ending `%2e%2e%2fx.png`, each giving `NameFromOrigin`'s result). Plant: `httpsrc` returning the raw `Content-Disposition` file name |
| G48 | Where the generator of N1's special-purpose table gets the IANA IPv4 and IPv6 registries: a fetch at generation time, or a committed snapshot (section 12's open question; record pass 23, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Committed snapshot (Recommended)") — dated snapshots of the two registries' CSV files are committed under `fleet/hfsc/httpsrc/testdata`, fetched once by a plain HTTPS GET with no identifying header from `https://www.iana.org/assignments/iana-ipv4-special-registry/iana-ipv4-special-registry-1.csv` and `https://www.iana.org/assignments/iana-ipv6-special-registry/iana-ipv6-special-registry-1.csv`; the fetch date and each file's SHA-256 are recorded in the PLAN's execution record of the pass that commits them. The generator (standard-library Go, or Python 3.12 standard library) reads only those files and never touches the network. Refreshing the snapshots is a manual step documented beside the generator: fetch both files the same way, regenerate, review the table's diff, and record the new date | `TestSpecialTableMatchesSnapshot` (`httpsrc`): regenerates the table from the committed snapshots and fails on any difference from the committed generated file, naming the first differing line. Plants: one prefix removed from the committed generated table; one row of a scratch snapshot changed; each FAILs |
| G49 | N4's caller retry: who tests that a caller given `httpsrc.ErrRestart` retries the fetch and the ingest once, with a new operation key, inside the class deadline, and that a second `ErrRestart` is final, when no caller in this repository fetches URLs (the recording of pass 22; record pass 23, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Adopters' test, named (Recommended)") — the retry's test is owed by the first adopter that fetches URLs through `httpsrc`, and lands in the same change as that adopter's fetch: `hfscmcp` in P5 if it fetches, otherwise MagicTools in P6, otherwise the first adopter of row F8 once its hold lifts. P4 builds and tests only `httpsrc`'s side (N4's `TestResumeRules`). *Record pass 26, 2026-12-22:* `hfscmcp` fetches no URL (`Deliver` takes an `io.Reader`), so the test is owed by P6 | `TestFetchRestartRetriedOnce` (the adopter's package): a resume answered `200` gives `ErrRestart`, the caller retries once with a new operation key, and the second attempt's receipt is returned; a second `ErrRestart` is returned to its caller with no third attempt; the retry never outlives the class deadline. Plants: the retry removed; the retry reusing the first operation key; a third attempt made. Owed by P5 or P6 (PLAN map) |
| G50 | The versions `x/image` brings: its latest release, `v0.49.0`, requires `golang.org/x/sys v0.51.0` and `golang.org/x/text v0.45.0`, one minor above the root's `v0.50.0` and `v0.44.0` (`go.mod:30,32` at `fb8a3a2`), which F2's "no higher than the root's" refuses; raising the root's `x/text` also raises `golang.org/x/mod` (`go.mod:124`, `v0.42.0 // indirect`, built into the root binary through go-selfupdate-lib's `semver`) and `golang.org/x/tools` (graph only, through a dependency's test), because `x/text v0.45.0`'s own `go.mod` requires `x/mod v0.43.0` and `x/tools v0.53.0` (the PLAN's Phase P4 passes 1 and 2; record pass 24, 2026-12-22) | decided (owner rulings, 2026-12-22, verbatim: "for HFSC x/image, i want to raise root the the current version, and pin both the root and hfsc to it", then "Accept x/mod v0.43.0 too (Recommended)") — the root `go.mod` requires `x/sys v0.51.0`, `x/text v0.45.0` and `x/mod v0.43.0 // indirect`, and its graph carries `x/tools v0.53.0`; `fleet/go.mod` requires `x/image v0.49.0`, `x/sys v0.51.0` and `x/text v0.45.0`. Every module both files require is at the same version in each. The root's `go list -m all` before and after differs in exactly those four modules (`x/mod`, `x/sys`, `x/text`, `x/tools`); any other module moving is a stop. 0046's CS2, on resume, rebases onto these files, re-tidies `fleet/go.mod` with `GOWORK=off` and re-runs `TestRequirementsNotAboveRoot` | `TestRequirementsNotAboveRoot`; the root's `go list -m all` diff, the root module's `go test ./...` on the Linux machine and the Windows laptop (native), its build and `go vet` for `GOOS` darwin, linux and windows, and its lint, each recorded in the PLAN's Phase P4 execution record. Plants: fleet's `x/sys` one minor above the raised root (`v0.52.0`); the root's `x/text` left at `v0.44.0` under fleet's `v0.45.0`; P1's G1/F2 `x/text` plant re-anchored to the new pin |
| G51 | Where a derived view's bytes are charged after a restart: `Derive` charges a view to its source's class pool (G46; a keyframe view of a video is charged to `video`), but recovery rebuilds every object's charge from its publication's own class (`poolOf(p.Class)`, `fleet/hfsc/persist.go:275` at `fb8a3a2`), so after a restart the view moves to `image`; a publication record written before this row, with no pool (the PLAN's Phase P4 pass 2; record pass 24, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Persist the pool (Recommended)") — the publication record gains `Pool` (JSON `pool`), set on every publication (a commit, a deduplicating commit, `Publish`, a single-flight waiter's, `Derive`'s) to the pool its object is charged to. Recovery charges an object to its publication's `Pool`, and falls back to `poolOf(Class)` when the field is absent or names no pool of section 5. `Derive` charges the view through a pool override that admission and step 2 (`reserveCommit`) both check, so a view that does not fit its source's pool is refused there | `TestDerivedViewKeepsPoolAfterReopen` (`fleet/hfsc`, `derive_test.go`: a test deriver makes an image view of a video; the `video` pool holds the source's and the view's bytes and `image` none, before and after `Close` and `reopen(t, env, s.instID)`; a plain image publication whose record has its `pool` removed is charged to `image` after a reopen). Plants: recovery charging `poolOf(p.Class)` whatever `Pool` says; the view's publication written with no `Pool`; the fallback for an absent `Pool` removed. *Record pass 25, 2026-12-22 (the P4 full code review's finding 2; owner ruling, verbatim: "Pass 4: all five (Recommended)"):* the admission half had no test (a mutant admitting against `poolOf(u.pol.Class)` passed): `TestDeriveAdmitsInSourcePool` (`derive_test.go`: the `image` pool full, a further image ingest refused with `quota_exceeded`, and a view of a video admitted and charged to `video`). Plant: admission checking `poolOf(u.pol.Class)` |
| G52 | A single-flight waiter's publication: `publishFor` (`fleet/hfsc/upload.go:361-376` at `fb8a3a2`) calls `newPublication`, which takes the media type and probe from any other publication of the digest (`anyPubOf`, `store.go:636-641`); the shared transfer commits with no publication (`noPub`). So (A) a fresh digest ingested through the shared path is published with no media type and no probe, before and after a restart; (B) a digest already stored as `text/plain` gives a waiter that declared `text/markdown` `text/plain`; (C) an image loses its width and height and its `DownloadOnly`, and is offered for `image` export although the validator said download-only. Present since P1; found in P4's review, probed in the PLAN's Phase P4 pass 2 (record pass 24, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Store type on the object (Recommended)") — the validated media type and probe are kept on the object, in memory and in its `.parts` record (`mediaType`, `probe`), written by step 4 for a new object and by recovery's completion of a committing journal entry. `newPublication` takes them from the object, never from another publication. `publishFor` passes the flight's own validated type and probe, read from the shared commit's journal record: the flight key includes the declared type (`upload.go:311`), so they are this waiter's declared type, validated (X1, X2; section 12, "its own Publish"). A deduplicating commit's own publication keeps its own validated type, as before; when the object has no type yet, that commit's type and probe are written to it and to `.parts`. Migration at recovery: an object whose `.parts` has no type takes the type and probe of its earliest-created publication that has one, written back to `.parts`; with none it stays untyped until the next deduplicating commit fills it in. A `.parts` that cannot be read is left as it is | `TestSharedIngestType` (`fleet/hfsc`, `shared_type_test.go`; legs A, B and C, each red at `fb8a3a2`); `TestSharedIngestTypeAfterRestart` (A's object, reopened with `reopen(t, env, s.instID)`: the waiter's publication and a new `Publish` of the digest both carry the type and probe); `TestObjectTypeMigration` (a `.parts` with its type removed takes the earliest typed publication's, not a later one's, and `.parts` is rewritten; with no typed publication the object stays untyped and the next deduplicating commit types it). Plants: `newPublication` reading `anyPubOf` again; `publishFor` not passing the flight's type; `.parts` written without the type; the migration taking the latest publication; the migration not writing back; a deduplicating commit not typing an untyped object |
| G53 | The image deriver's preset names: `media` named `thumb-256` and `view-1568` (`fleet/hfsc/media/derive.go:24-25` in P4's working tree), but `hfsc_export`'s `view` takes `fit-512`, `fit-1024` and `fit-1568` (section 10 and A.5), and "a `view` makes a derived object", so P5's export would find no deriver for any of its three views (the P4 full code review's finding 1; record pass 25, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Pass 4: all five (Recommended)") — `ImageDeriver.Presets(ClassImage)` is exactly `fit-512`, `fit-1024` and `fit-1568`, in that order; each makes a view whose longer side is at most 512, 1,024 or 1,568 pixels, never enlarged; any other preset is `ErrInvalid`. `original` is no preset: it exports the stored object | `TestImagePresets` (`media`, `derive_test.go`: the list is the three names; a 2,000×1,000 source gives 512×256, 1,024×512 and 1,568×784; a 600×300 source stays 600×300 under `fit-1024`; `thumb-256` is `ErrInvalid`). Plants: `fit-1024` renamed `thumb-256`; the `fit-512` edge set to 256 |
| G54 | A source revoked, or otherwise unavailable, while its view is derived: the view commits unpublished (`noPub`), then `newPublication` fails with `unavailable` (2003, `fleet/hfsc/derive.go:70`), and the view's object stays charged until its one-minute `keepUntil` and a sweep (the review's probe: the `image` pool held 9 bytes before and 23 after, with two objects) (the P4 full code review's finding 3; record pass 25, 2026-12-22) | decided (the same ruling) — when `Derive`'s publication of a view it has just derived fails, for any reason, the view's object is removed at once and its charge returned, as a failed commit's rollback does, provided nothing else references it (no publication, no commit in progress, no live lease); the error is returned unchanged and nothing is cached | `TestDeriveSourceRevokedMidway` (`fleet/hfsc`, `derive_test.go`: the source is revoked while the deriver holds; `Derive` returns `unavailable`; before any sweep the `image` pool holds only the source's bytes and the view's object is gone). Plant: the removal call deleted |
| G55 | `httpsrc`'s bounds: a `MaxSize` of `math.MaxInt64` overflows the body's room computation (`fleet/hfsc/httpsrc/body.go:110`) and panics on the first read; `New` installs a policy whose `MaxSize` or `Deadline` is zero or less (`fetcher.go:120-122`), which `hfsc` itself refuses (`fleet/hfsc/policy.go:70`) (the P4 full code review's finding 5; record pass 25, 2026-12-22) | decided (the same ruling) — the body compares without overflow (`int64(len(p))-1 > max-off` for the room, a read's count against `max-off`), so a `MaxSize` of `math.MaxInt64` fetches normally; section 12's constructor becomes `New(Options) (*Fetcher, error)`, and a policy whose `MaxSize` or `Deadline` is zero or less is refused with an error wrapping `hfsc.ErrInvalid` and no `Fetcher` | `TestPolicyBounds` (`httpsrc`, `transfer_test.go`: `MaxSize` `math.MaxInt64` fetches a PNG whole; `New` with `MaxSize` 0 or -1, or `Deadline` 0 or -1, returns `hfsc.ErrInvalid` and nil). Plants: the room computed as `max-off+1` again; `New`'s check removed |
| G56 | An image whose header the standard library and `x/image` cannot read: a 12-bit (SOF1), lossless (SOF3) or arithmetic-coded (SOF9) JPEG declaring 60,000×60,000 passes `Validate` with no size, because `DecodeConfig` fails, so X4's pixel guard fails open and the image is offered for `image` export (the review's probe; record pass 25, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Fail closed: download-only (Recommended)") — an image declared `image/jpeg`, `image/png`, `image/gif` or `image/webp` whose sniff matches but whose header `DecodeConfig` cannot read is stored with `DownloadOnly` set and no size: it has no `Exports` (never exported to a model), and `Derive` refuses it with `media_type` before any deriver runs (never derived). X4 and X11 are unchanged for every header that reads. *Confirmed 2026-12-22 (owner ruling, verbatim: "All four types (Recommended)"):* the four still types, not the JPEG variants alone | `TestUnreadableHeaderDownloadOnly` (`media`, `validate_test.go`: SOF1 12-bit, SOF3 and SOF9 JPEG headers at 60,000×60,000, and a PNG whose header CRC is corrupt: each validated without error, `DownloadOnly`, no size; each stored with no `Exports`; `Derive` with `fit-512` is `media_type`). Plants: `DownloadOnly` not set for a header that does not read; `Derive`'s download-only check removed. *Amended 2026-12-22 (the pass 4 delta review; owner ruling, verbatim: "All four types (Recommended)"):* the test also covers a GIF whose logical screen descriptor is cut off and a lossless WebP without its signature byte, each download-only, without `Exports`, and refused by `Derive`. Plant: the rule narrowed to JPEG and PNG |
| G57 | A decoder that panics inside `Derive` (the standard image decoders, `x/image/webp`, `x/image/draw`): nothing recovers it, so one crafted image crashes the process; only validation is fuzzed (`FuzzSniffTable`) (the P4 full code review's open case; record pass 25, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Recover + fuzz Derive (Recommended)") — `ImageDeriver.Derive` recovers a panic anywhere in its decode, orient, scale and encode path and returns an error wrapping `hfsc.ErrNotMedia` that carries neither the panic value nor any byte; the engine reports a deriver's `ErrNotMedia` as `not_media` (2012) and writes one warning record naming ~~the class, the preset and the source's digest, never its bytes (O1's one exception)~~ *(note 2026-12-22, owner ruling, verbatim: "Class and preset only (Recommended)")* the class and the preset only: no digest, byte or panic value (O1). `FuzzDerive` fuzzes the image deriver over the four still types, and its smoke run is a P4 gate beside `FuzzSniffTable`'s | `TestDerivePanicRecovered` (`media`, `derive_test.go`: an image deriver whose decode seam, an unexported field nil in production, panics with a canary value, through a `Store`: `Derive` returns `not_media`, the process survives, and the captured log holds ~~the source's digest and no canary~~ *(2026-12-22)* a warning record with `class=image` and `preset=fit-512`, and neither the digest, nor any run of 64 hex digits, nor the canary); `FuzzDerive` (`media`, 60 s smoke). Plants: the `recover` removed (the test binary panics, a FAIL); `ErrNotMedia` not mapped to `not_media` by the engine; the warning record dropped; *(2026-12-22)* the source's digest put back in the warning record |
| G58 | `httpsrc`'s refusals that no row named a sentinel for are unexported, so an adopter cannot tell an SSRF refusal from a network failure when deciding whether to retry (the P4 full code review's open case (a); record pass 25, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Export classes; pause timer while unread (Recommended)") — six exported sentinels, each matched with `errors.Is`: `ErrBlocked` (the dial guard refused the address: N1, N10, N17), `ErrTLS` (the certificate did not verify: N15), `ErrStalled` (no progress while a read waited: N12, G59), `ErrDowngrade` (an `https` to `http` redirect: N2), `ErrEncoding` (a `Content-Encoding` other than `identity`: N14) and `ErrStatus` (a status other than `200`). Their messages carry no URL (N16). The lookup, redirect-count, resume and close refusals stay unexported | `TestRefusalClasses` (`httpsrc`, `classes_test.go`: one case per class; each error is its own sentinel under `errors.Is` and none of the other five, and carries no canary of its URL). Plants: each class's refusal returned as an unexported error, one plant per class (six) |
| G59 | The no-progress timer counted time the caller spent not reading: it ran from the headers and restarted only on bytes (`fleet/hfsc/httpsrc/body.go:61,86-92`), so a consumer slowed by backpressure got a stall (the P4 full code review's open case (b); record pass 25, 2026-12-22) | decided (the same ruling) — the 30 s no-progress bound runs only while a `Read` waits on the network: armed when a read of the network starts and stopped when it returns. Time between reads, and between `Open` and the first read, does not count. A read that waits longer than the bound still fails with `ErrStalled` (N12) | `TestStallTimerPausedWhileUnread` (`httpsrc`, `transfer_test.go`: with the bound at 50 ms the caller reads the first bytes, waits 250 ms, and reads the rest whole); `TestFetchTimeouts`'s body stall still fails at its bound; both under `-race -count=50` with `GOMAXPROCS=2` on the Linux machine. Plants: the timer left running after a read returns; N12's first plant re-anchored |
| G60 | How a producer configures `hfscmcp`: a child under a broker, the one process that receives grants, may not call `RegisterTools` (M16), the only call that took `Options`, so nothing registered the grant key (G8) or gave `Deliver` and `IngesterFor` their endpoint, `Store`, authority or frame, and section 2 forbids package state (L1) (the PLAN's Phase P5 pass 1, open case 1; record pass 26, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Name it hfscmcp.Live"; the design of pass 1's recommended option, `hfscmcp.Install(server, opts)`, under the name `Live`) — `hfscmcp.Live(server *mcp.Server, opts Options) error` is the one setup call: it calls `server.RedactMeta("io.github.maccavelli/hfscGrant")` and adds one link with `server.UseMiddleware` (never `Observation`, `Authorize` or `Admission`) that puts `opts` in each request's context. `Options` gains `Store *hfsc.Store`. `Deliver` and `IngesterFor` read `BrokerEndpoint`, `Store`, `Authority` and `FrameBytes` from that context; on a request that carries no `Live` options each returns an error, and nothing is ingested. `RegisterTools` calls `Live` and still refuses under `BrokerEndpoint` (M16): the broker and a standalone server call `RegisterTools`; a child under a broker calls `Live` only. `Live` returns `RedactMeta`'s or `UseMiddleware`'s error unchanged. ~~A second `Live` on one server is refused (the ruled option's second test); how, without package state, is open for the owner (record pass 26)~~ *Ruled 2026-12-22 (owner, verbatim: "Fail the request (Recommended)"):* a second `Live` on one server is row G64 | `TestLiveConfiguresChild` (`hfscmcp`: over a go-mcp-lib `v0.2.0` client and server with `BrokerEndpoint` set and `Live` called, no `RegisterTools`: the server lists no `hfsc_` tool or resource template, and a tool's `Deliver` under a grant reaches the test broker at that endpoint); `TestDeliverWithoutLiveFails` (`Deliver` and `IngesterFor` on a server with no `Live` each return an error, and the test store holds no object); `TestGrantHiddenFromEveryLayer` (G8) run once through `RegisterTools` and once through `Live` alone. Plants: `Live`'s `RedactMeta` call removed (G8's layers FAIL); the context link not added (`TestLiveConfiguresChild` FAILs); `Deliver` falling back to a zero `Options` when the context has none (`TestDeliverWithoutLiveFails` FAILs); `RegisterTools` not calling `Live` (the `RegisterTools` leg of G8's test FAILs) *Record pass 28, 2026-12-23 (owner ruling, verbatim: "All 14 rows; defensive noted (Recommended)"):* `TestIngesterForRoutes` (with no endpoint `IngesterFor` returns the `Store`; with `Store` nil it is `ErrUnavailable`), `TestDeliverNoAuthority` (`Live` with a `Store` and no `Authority`: `Deliver` is `isError`, no link) and `TestRegisterToolsNeedsAuthority`. Plants: `IngesterFor`'s linkable check removed; `Deliver`'s authority check removed; `RegisterTools`' authority check removed |
| G61 | A6's audience check had nothing to read: `hfsc.Opener`'s `Stat` and `Open` return a `Descriptor` or `Object` with no audience (`fleet/hfsc/api.go:33-36`, `fleet/hfsc/types.go:91-107`), `Publication.Audience` is reachable only through `Store.All` (`fleet/hfsc/store.go:759`), and no option named the reader's principal (the PLAN's Phase P5 pass 1, open case 2; record pass 26, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Descriptor.Audience + Options.Principal (Recommended)") — `hfsc.Descriptor` gains a documented optional field, `Audience string`: the publication's audience, which the Store's `Stat` and `Open` fill through `(*pubRec).descriptor()` (`fleet/hfsc/persist.go:43-57`; `store.go:589` and `object.go:66` already call it). `wire.WireDescriptor` is unchanged, so a `remote.Client`'s descriptor carries no audience. `hfscmcp.Options` gains `Principal func(context.Context) string` and `Audience string`: a read's principal is `Principal(ctx)`, or `Options.Audience` (the stdio trust scope) when `Principal` is nil. A6 compares the two strings for equality; a mismatch is refused with `mcp.ResourceError(uri)` on a read (G5) and an `isError` result on a tool, identical to an unknown publication (M9) | `TestDescriptorCarriesAudience` (`fleet/hfsc`, `audience_test.go`: `Stat`, `Open(...).Descriptor()` and `All` carry the audience the publication was made with); `TestForeignAudienceUnavailable` (A6, `hfscmcp`: with `Principal` nil and `Options.Audience` `a`, a publication for `b` is `-32602` with `data` exactly `{"uri"}` on each of the object, manifest and part reads and `isError` on each tool, and one for `a` reads; with `Principal` set, its answer decides and `Options.Audience` is ignored). Plants: `descriptor()` not filling `Audience` (`TestDescriptorCarriesAudience` FAILs); `Options.Audience` compared when `Principal` is set; A6's own, the audience check skipped on a resource read |
| G62 | `TestDuckDuckGoConsumerContract` lives in `hfsctest` (P2) but drives `Deliver` under a grant, which needs a go-mcp-lib server and client because `RedactedMeta` returns values only inside go-mcp-lib's dispatch, while section 2 let only `hfscmcp` import go-mcp-lib and `TestImportBoundaries` holds test files to it (`fleet/boundary_test.go:97-105`; `importRefused`, `:254-296`, has no go-mcp-lib case, so any import fails) (the PLAN's Phase P5 pass 1, open case 3; record pass 26, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "hfsctest _test.go files only (Recommended)") — go-mcp-lib (`github.com/maccavelli/go-mcp-lib` and its packages) is allowed in `fleet/hfsc/hfscmcp` and in the `_test.go` files of `fleet/hfsc/hfsctest`, and nowhere else in L3's scope; `hfsctest`'s package code (the fake producer, fault readers, fixtures) imports none. `importRefused` gains that case, beside jsonschema-go's test-only case (`:289-293`) | `TestImportBoundaries` (L3) with the case, and `TestImportRefusedGoMCPLib` (`fleet/boundary_test.go`: `importRefused` refuses go-mcp-lib for `hfsc/hfsctest` package code and for `hfsc/media` test code, and allows it for `hfsc/hfscmcp` and for `hfsc/hfsctest` test code). Plants, each in a scratch copy: a go-mcp-lib import in a non-test file of `hfsctest` FAILs `TestImportBoundaries`, naming the file; one in a `_test.go` file of `fleet/hfsc/media` FAILs it; the case written without its `testOnly` condition FAILs `TestImportRefusedGoMCPLib`. Control: a go-mcp-lib import in an `hfsctest` `_test.go` file passes |
| G63 | A resource read whose part fails its digest check against `.parts` (`ErrIntegrity`, `fleet/hfsc/object.go:156-160`, which also marks the object corrupt): section 10's table named no outcome, and M5's plant needs one (the PLAN's Phase P5 pass 1, open case 4; record pass 26, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "-32603, no bytes (Recommended)") — the read fails with go-mcp-lib's internal error, JSON-RPC `-32603`, and carries no byte of the object: no `contents`, no partial blob. This holds for a part read and for an object read within budget. A tool call that meets it (`hfsc_read`, `hfsc_find`, `hfsc_export`) answers an `isError` result with no byte. It is not `-32602`: corruption is not reported as absence (M9 unchanged) | `TestCorruptPartReadFails` (`hfscmcp`: one part of a stored object overwritten in the test store; its part read and the object read are each `-32603` with no `contents`; `hfsc_read` over that part is `isError` with no slice; a sound object still reads). *Record pass 27, 2026-12-23 (owner ruling, verbatim: "Empty audience = public, test G63 tools (Recommended)"):* `TestCorruptPartFindFails` (`hfsc_find` over a text object with a corrupt part is `isError` with no structured content and no byte of the object) and `TestCorruptPartExportFails` (`hfsc_export` over an image object with a corrupt part is `isError` with no image block), with one plant each: `hfsc_find` ignoring its read error, and `hfsc_export` sending the bytes read before the failure. `TestPartsConcatenate` (M5) unchanged. Plants: the part digest not verified before sending (M5's plant: the corrupt bytes reach the client); the integrity failure mapped to `mcp.ResourceError(uri)` (`-32602`); a result returned with the parts read before the failure |
| G64 | `hfscmcp.Live` called twice on one server (G60): `RedactMeta` accepts a repeated key silently (go-mcp-lib `v0.2.0`, `mcp/redact_meta.go:33-34`), go-mcp-lib keeps no per-server value `hfscmcp` can read, and section 2 forbids global state, so `Live` cannot see the earlier call at setup (record pass 26's open question, 2026-12-22) | decided (owner ruling, 2026-12-22, verbatim: "Fail the request (Recommended)") — each `Live` link, before it adds its options to a request's context, checks for `Live` options already there; a link that finds them (the second `Live`'s, inner to the first) fails that request with go-mcp-lib's internal error, `-32603`, and calls no later link or handler. Every request to such a server fails, so the mistake shows at the first request, not at setup; `Live` itself returns nil both times. `RegisterTools` after `Live` on one server is the same mistake (G60: `RegisterTools` calls `Live`) | `TestLiveTwiceFailsRequest` (`hfscmcp`: a server on which `Live` is called twice answers a `tools/call` and a `resources/read` each with `-32603`, and the tool handler's call count stays 0; `Live` then `RegisterTools` gives the same; a server with one `Live` serves both). Plant: the second link replacing the context's options instead of failing the request (the requests succeed; the test FAILs) |
| G65 | A publication whose audience is empty (`IngestSpec.Audience` left empty, or any descriptor of a `remote.Client`, since `wire.WireDescriptor` carries no audience, G61): A6 compared the two strings with plain inequality, and no row said whether an empty audience is a principal or no restriction (the P5 record review, Q4; record pass 27, 2026-12-23) | decided (owner ruling, 2026-12-23, verbatim: "Empty audience = public, test G63 tools (Recommended)") — an empty audience means no restriction: every reader principal, the empty one included, reads such a publication through every read form and tool. A non-empty audience is unchanged (A6): it reads only for an equal principal, so an empty principal reads no publication whose audience is set. Before this row the zero `Options` read an empty-audience publication and a non-empty principal did not; the second case changes | `TestEmptyAudienceUnrestricted` (`hfscmcp`: a publication with an empty audience reads on every read form and tool for `Options.Audience` `a`, for `Principal` answering `b` and for the zero options; a publication for `b` is refused to the empty principal; through a `remote.Client` to a test broker, whose descriptor's audience is empty, an object made under a grant for `a` reads for `Options.Audience` `z`). Plants: the comparison back to plain inequality (the `b` and remote legs FAIL); the exemption widened to an empty principal (the empty-principal leg FAILs) |
| G66 | A Linux Unix-socket path of exactly 108 bytes: `fleet/internal/ipc/listen_unix.go`'s `pathLimit` gave 108 and the fallback ran only above it, but Go refuses a 108-byte path name with `EINVAL` (`syscall/syscall_linux.go:559-561`), so such a path failed to bind (the P5 record review, Q2; record pass 27, 2026-12-23) | decided (owner ruling, 2026-12-23, verbatim: "Print it, fix it, include ipc (Recommended)") — the Linux limit is 107 bytes; a longer path takes section 7's temp fallback. Darwin's 103 is unchanged | `TestSocketPathAtPlatformLimit` (`fleet/internal/ipc`, Linux and macOS: with the instance directory sized so the socket path is the platform's limit, then the limit plus one, `Listen` binds both, the first at `run/broker.sock` and the second in the temp fallback). Plant: `pathLimit` back to 108 on Linux (the limit-plus-one leg FAILs with `bind: invalid argument`, on Linux) |
| G67 | A derived view's audience and expiry when its source's bytes have several publications: `newPublication` took both from `latestOf(derived)`, the digest's latest-expiring publication (`fleet/hfsc/store.go:637-645` at `b885a26`), on the derive path and the cached-view path alike (`fleet/hfsc/derive.go:63-68`, `:74`), so a view asked for under publication A could carry publication B's audience and outlive A (the P5 code review; record review 2; record pass 28, 2026-12-23) | decided (owner rulings, 2026-12-23, verbatim: "Inherit the requested publication's (Recommended)" and "Inherit expiry; new Preview row (Recommended)") — a view made by `Derive(ctx, id, preset, spec)` takes the audience of publication `id`, and its `ExpiresAt` and `MaxExpiry` are at most `id`'s, on both paths; `id` revoked or expired by then is `ErrUnavailable`. `Publish` with `DerivedFrom` set, which names no publication, is unchanged (the latest publication's), and section 5's "inherits its audience, and expires no later than its source" now reads: the source is the publication asked for | `TestDerivedViewTakesRequestedPublication` (`fleet/hfsc`, `audience_test.go`: the same bytes published for `aud-a` for 10 minutes and, 5 minutes later, for `aud-b` for 3 hours; a view derived from A (the derive path), then from B and from A again (the cached path): each view's audience, `ExpiresAt` and `MaxExpiry` are its requested publication's). The `hfscmcp` leg is G71's foreign-view case. Plants: `newPublication` taking the digest's latest publication again (every leg FAILs); the times clamped to the latest publication while the audience is the requested one's (the expiry legs FAIL) |
| G68 | `DeliveryPolicy.Preview`: section 10 said only that it "adds an inline `fit-512` view next to the link"; on the broker route it was dropped with no word; each failure became a text block; the size check compared the raw view with `readMax − envelope`, and the whole result was never checked (`fleet/hfsc/hfscmcp/deliver.go:353-393` at `b885a26`; record review 2; record pass 28, 2026-12-23) | decided (owner ruling, 2026-12-23, verbatim: "Inherit expiry; new Preview row (Recommended)") — Preview applies to an image delivered as a link from this process's own store. The view is the own `Store`'s `fit-512` derivation of the delivered publication (G67 gives it that publication's audience and expiry); success adds one image block after the link and its summary. A failure (no deriver lists the preset, `ErrBusy` while another derivation runs, a view whose result would not fit, any other) adds one text block `preview unavailable: <catalog reason>`, never `isError`, and the link stands. The whole result, preview included, fits `FrameBytes − envelope` (10's tool-result check); a preview that would not is replaced by `preview unavailable: too_large`. On the broker route no preview is made, and the result is the link and its summary. ~~Whether that skip is logged, and where, is open for the owner (record pass 28's amendment): `hfscmcp` has no logger~~ *Ruled 2026-12-23 (record pass 29; owner, verbatim: "Add Options.Logger (Recommended)"):* the skip is logged, through `Options.Logger`, by row G73 | `TestDeliverPreview` (`hfscmcp`, an own store with a stub deriver: success; no deriver; `ErrBusy` while a held derivation runs; a view of exactly `readMax` bytes, over the frame once encoded; the broker route, with an own `Store` set). Plants: a preview failure answered `isError`; the whole-result check removed (the too-large leg FAILs); the own-store condition removed (the broker leg FAILs). *Record pass 29, 2026-12-23:* the broker leg's log record is G73's, pinned by `TestPreviewSkipLogged` |
| G69 | A grant present under a broker endpoint but malformed (not a JSON object; a member missing, empty or not a string; an `expiresAt` that is not RFC 3339): `grantFrom` read it as no grant, so the call took M14's inline path, and an unparseable `expiresAt` was sent as the zero time (`fleet/hfsc/hfscmcp/grant.go:30-31`, `:41` at `b885a26`; record review 2; record pass 28, 2026-12-23) | decided (owner ruling, 2026-12-23, verbatim: "Extend M8; malformed grant = A8 error (Recommended)") — under a broker endpoint a present but malformed grant is A8's failure: `Deliver` answers `isError` "unavailable", dials nothing, inlines nothing and ingests nothing in the own store; `IngesterFor` returns `ErrUnavailable`. With no endpoint a malformed grant is ignored like any grant (A11) | `TestMalformedGrantRefused` (`hfscmcp`: under an endpoint, with an own `Store`, a grant whose `secret` is a number, one with no `grantId`, and a broker-minted grant whose `expiresAt` does not parse, each with `Auto` and a 100-byte text: `isError`, no content but the error text, nothing stored in the own store or the broker's; `IngesterFor` errors; with no endpoint the same grants are ignored and the own store links). Plants: a malformed grant read as no grant again (the inline legs FAIL); an unparseable `expiresAt` dialled as the zero time (the expiry leg FAILs: the broker accepts the grant) |
| G70 | `hfsc_find`'s scan: it restarted `FindReaderIndex` on a fresh reader at each match's end, so `^`, `\A` and `\b` saw each restart as the start of the text (`^a` over `aaa\n` gave 3 matches where Go's `regexp` gives 1), and an empty match advanced one byte, into a rune (`fleet/hfsc/hfscmcp/tools.go:365-387` at `b885a26`; record review 2; record pass 28, 2026-12-23) | decided (owner ruling, 2026-12-23, verbatim: "Single-scan semantics (Recommended)") — the matches are those of one leftmost-first scan of the whole object, as `regexp.FindAllIndex` gives over its bytes: anchors and `\b` see the real preceding text, an empty match advances one whole rune, and an empty match at the previous match's end is not reported. The scan stays a streaming reader scan, linear in the object (M11): each restart re-reads the one rune before it as context | `TestFindSingleScan` (`hfscmcp`: for `^a`, `\Aa`, `(?m)^a`, `\ba`, `\bwörld\b`, `x*` and `a*` over ASCII and multi-byte texts, the offsets and lengths equal `regexp.FindAllIndex`'s over the same bytes). Plants: each restart without context (the anchor and `\b` cases FAIL); an empty match advancing one byte with its restart not re-aligned to a rune (the multi-byte case FAILs; the one-byte step alone is masked, since a restart re-reads the rune before it); an empty match at the previous match's end reported (the `a*` case FAILs). *Record pass 29, 2026-12-23 (the pass 7-8 code review):* the restart's wrapper `(?s:.)(<pattern>)` was built from the raw text, so a valid RE2 pattern with an unterminated `\Q` (`\Qa`, `b\Qa)`) swallowed its closing parenthesis and was refused as invalid, though `regexp` and pass 6 accept it; the wrapper is now built from `syntax.Parse(pattern, syntax.Perl).String()`, which never emits `\Q`. `TestFindSingleScan` gains `\Qa` over `aaa` and `b\Qa)` over `ba)xba)`. Plant: the wrapper from the raw pattern again |
| G71 | `hfsc_export` with a `view` (`fleet/hfsc/hfscmcp/tools.go:434-447` at `b885a26`): an open of the view that failed overwrote the object variable with nil, which the deferred close then closed, so the tool panicked (the P5 code review, with an image published for audiences `a` and `b`; a busy lease too); no test made a view, since the test store had no deriver (`helpers_test.go:95-108`) (record pass 28, 2026-12-23) | decided (owner ruling on the code review, 2026-12-23, verbatim: "Stop for a record review"; the coordinator's pass 7 brief puts the fix in scope) — the view is opened into its own variable; the source stays open until that open succeeds and is closed after; any failure is `isError` naming its catalog reason, never a panic. An image's view in the serving store returns the view's image block and its descriptor (`derivedFrom` set); a view asked for under one audience's publication while another audience's publication of the same bytes expires later succeeds (G67); a view whose open is refused (a busy lease) is `isError` "busy"; a `Derive` failure is `isError` with its reason; with no serving `Store`, or for a non-image object, `isError` "views are made only for images in the serving store" | `TestExportView` (`hfscmcp`, a store with a stub deriver listing the three image presets: the six legs above). Plants: the pre-fix code, the view opened into the source's variable with the latest publication's audience (the foreign leg FAILs, the handler panicking); `Derive`'s error ignored; the `Store`-nil check removed; the busy view open reported as success (the source closed before the view opens) |
| G72 | The Unix socket path limit on the BSDs: `fleet/internal/ipc/listen_unix.go` builds for every Unix and gave 107 bytes to all but Darwin, but `sun_path` is 104 bytes on FreeBSD, as on Darwin, NetBSD, OpenBSD and DragonFly (`ztypes_*_amd64.go`), and Go refuses a name of 104 bytes or more there (`syscall/syscall_bsd.go:188-191`), so a path of 104 to 107 bytes failed to bind (the P5 code review; record pass 28, 2026-12-23) | decided (owner ruling, 2026-12-23, verbatim: "Fix all in pass 7") — the limit is 103 bytes on Darwin, iOS, FreeBSD, NetBSD, OpenBSD and DragonFly, and 107 on every other Unix: Linux and Android (G66), Solaris and illumos (`sun_path` 108, a name of 108 refused), and AIX, whose real limit is higher, so 107 only moves its fallback earlier and never fails a bind | `TestPathLimitPerGOOS` (`fleet/internal/ipc`, `listen_unix_test.go`: `pathLimitFor` for every Unix `GOOS` against a table written from Go's `syscall` sources, run on Linux and macOS); `TestSocketPathAtPlatformLimit` (G66) unchanged. Fact found at pass 7: `fleet/internal/ipc` builds today only for Linux and Darwin, since `peerCredsFD` has no file for another Unix (`creds_linux.go`, `creds_darwin.go`; `GOOS=freebsd go vet ./internal/ipc` fails `undefined: peerCredsFD`, as at `b885a26`), so the BSD limit takes effect when such a file exists; that gap is a follow-up, not this row. Plant: FreeBSD's limit back to 107 (`TestPathLimitPerGOOS` FAILs on any host) |
| G73 | Whether the broker route's skipped `Preview` (G68) is reported, and where: `hfscmcp` had no logger (go-mcp-lib `v0.2.0` gives a library none) and `Options` carried none (P5 pass 7's open case; record pass 29, 2026-12-23) | decided (owner ruling, 2026-12-23, verbatim: "Add Options.Logger (Recommended)") — `hfscmcp.Options` gains `Logger *slog.Logger`, nil-safe, after `fleet/hfsc`'s `Options.Logger` (A.2). A `Preview` asked for an image delivered on the broker route logs exactly one record at Info, `hfscmcp: preview skipped: the delivery goes through the broker`, with no attribute: no URI, digest, publication, name or grant. A nil `Logger` logs nothing, and does not fall back to `slog.Default`. The result is unchanged (G68: the link and its summary). `Logger` is read from the `Live` options in each request's context, like every other option (G60). This is a public-API addition to a package untagged until `fleet/v0.3.0` | `TestPreviewSkipLogged` (`hfscmcp`: a child with its own `Store` and a grant, `Preview` on, over a test broker: with a logger, one record naming the preview and carrying no `mcp://`, no link URI, no 32-hex run and no `sha256`; with a nil `Logger`, the result is the link and its summary, no panic, and a captured `slog.Default` gets nothing). Plants: the record carrying the link's URI; the skip not logged; a nil `Logger` falling back to `slog.Default` |
| G74 | The BSD socket path limit (G72, pass 7's builder's call 1): 103 bytes applies to every BSD, not FreeBSD only, because they share Go's `syscall_bsd.go` and a 104-byte `sun_path` (record pass 29, 2026-12-23) | decided (owner ruling, 2026-12-23, verbatim: "Confirm all four (Recommended)") — as G72 states: Darwin, iOS, FreeBSD, NetBSD, OpenBSD and DragonFly are 103 | `TestPathLimitPerGOOS` (G72). Plant: FreeBSD's limit back to 107 (G72's) |
| G75 | `Publish` with `DerivedFrom` set (pass 7's builder's call 2): it names no publication, so it takes the audience and the expiry bound of the latest-expiring readable publication of the derived digest, as before G67 (record pass 29, 2026-12-23) | decided (owner ruling, 2026-12-23, verbatim: "Confirm all four (Recommended)") — unchanged by G67, which governs `Derive` only; the caller's own `Audience` is replaced by that publication's, and the new publication expires no later than it | `TestPublishDerivedFromTakesLatest` (`fleet/hfsc`, `audience_test.go`, added at pass 8: no test pinned this before; the same bytes published for `aud-a` for 10 minutes and, 5 minutes later, for `aud-b` for 3 hours, then a `Publish` of other bytes with `DerivedFrom` that digest: the audience is `aud-b` and the expiry is no later than B's). Plant: `latestOf` choosing the earliest-expiring publication |
| G76 | `hfsc_export` with a `view` (G71, pass 7's builder's call 3): the tool holds the source's lease until the view has opened, so exporting a view needs two of the audience's leases where pass 6's code needed one; with one lease free it is `isError` "busy" (record pass 29, 2026-12-23) | decided (owner ruling, 2026-12-23, verbatim: "Confirm all four (Recommended)") — as G71 states | `TestExportView` (G71; its busy leg, on a store with two leases, holds one and finds the view's open refused). Plant: the source closed before the view opens (G71's) |
| G77 | `Inline` mode with a video or an audio object (pass 7's builder's call 5; section 10's "always link"): it links, never `isError` (record pass 29, 2026-12-23) | decided (owner ruling, 2026-12-23, verbatim: "Confirm all four (Recommended)") — M8's rule: video and audio link under every mode | `TestDeliverInline` (M8; its video leg, and, added at pass 8, an audio leg, since only the video was tested). Plant: the class check naming only video (the audio leg FAILs on an `isError`) |
| G78 | The listener's endpoint names: `fleet/internal/ipc` names every endpoint for HFSC (`run/broker.sock`, `listen_unix.go:66` and `:76`; the `hfsc-` temp fallback, `:69`; the pipe infix `-hfsc-`, `listen_windows.go:54`; all at `042e3da`), and `Config` (`ipc.go:56-65`) has no member for them, so 0046's CSSA listener cannot bind its section 6 names (0046's PLAN, CS2 part (b) pass 1, stop 4; record pass 30, 2026-12-24) | decided (owner ruling, 2026-12-24, verbatim: "Build lock; add ipc name setting (Recommended)") — `Config` gains `EndpointName string`, additively. Empty, as `HFSC()` leaves it, keeps HFSC's names byte for byte: `run/broker.sock`, an `hfsc-` temp directory holding `broker.sock`, and `\\.\pipe\<namespace>-hfsc-<instance>-<generation>`. A name `n` gives `run/<n>.sock`, an `<n>-` temp directory holding `<n>.sock`, and `\\.\pipe\<namespace>-<n>-<instance>-<generation>`; 0046's collector sets `cssa`. `run/endpoint`, the directory modes, the peer check, admission and the pipe's DACL are unchanged | `TestEndpointNameDefaultsAreHFSC` (`fleet/internal/ipc`: `HFSC()`'s config has an empty name; a listener from it binds `run/broker.sock`, and its temp fallback is an `hfsc-` directory holding `broker.sock`; on Windows, `pipeName` with an empty name equals the literal PS built); `TestEndpointNamed` (the same legs with `cssa`: `run/cssa.sock`, a `cssa-` directory holding `cssa.sock`, the `-cssa-` pipe). The pipe legs run natively on the Windows laptop; the A.6.1 list and PS's `fleet/internal/ipc` tests run unchanged. Plants: the empty name mapped to `run/.sock`; a named listener's temp directory still `hfsc-`; the pipe infix left `-hfsc-` for a named listener |
| G79 | A named endpoint at the platform's socket path limit: 107 bytes on Linux (G66), 103 on Darwin and the BSDs (G72); `cssa.sock` is two bytes shorter than `broker.sock` (record pass 30, 2026-12-24) | decided (owner ruling, 2026-12-24, verbatim: "Build lock; add ipc name setting (Recommended)") — the limit is checked on the path the name gives, never on `broker.sock`'s: a `run/<n>.sock` path at the limit binds in `run/`; one byte over takes the `<n>-` temp fallback; a fallback path still over the limit fails `Listen`, as today | `TestSocketPathAtPlatformLimit` (G66) gains a `cssa` leg, on Linux and macOS: an instance directory sized so `run/cssa.sock` is exactly the limit binds there; at the limit plus one, in a `cssa-` temp directory. Plants: the length checked on `broker.sock`'s path for every name (the `cssa` leg at the limit takes the fallback); the fallback's socket named `broker.sock` |
| G80 | An endpoint name that is not one path or pipe component: one holding `/` or `\`, `.` or `..`, upper case, or longer than 16 bytes (record pass 30, 2026-12-24) | decided (owner ruling, 2026-12-24, verbatim: "Build lock; add ipc name setting (Recommended)") — a non-empty name must match `^[a-z][a-z0-9]{0,15}$`. Any other is refused by `Listen` with `ipc.ErrEndpointName`, before any directory is made and before anything binds, on every OS. *Record pass 31, 2026-12-24 (0046's missing-case review of its CS2 part (b), minor item M3; owner rulings, verbatim: "All as recommended (Recommended)", and "Confirm, count runs in the cap", which confirms the pattern with these two reserved):* `hfsc` and `broker` match the pattern and are refused the same way, since `hfsc` gives HFSC's pipe form `<namespace>-hfsc-<instance>-<generation>` and its `hfsc-` temp prefix, and `broker` gives `run/broker.sock` | `TestEndpointNameRefused` (`fleet/internal/ipc`: `a/b`, `a\b`, `.`, `..`, `Cssa` and a 17-byte name, each `ErrEndpointName`, with no `run/` directory made under the instance directory). Plant: the check removed (`run/` is made, and the error is not `ErrEndpointName`). *Record pass 31:* `hfsc` and `broker` added to the refused names, each `ErrEndpointName` with no `run/` made. Plant: the reserved names left out of the check (`hfsc` binds) |
| G81 | `Extend` on a derived publication: a view made by `Derive`, or a `Publish` with `DerivedFrom` (G75). `Extend` checks only the derived publication's own record (`availableLocked`, `fleet/hfsc/store.go:758`) and caps `until` at that record's `MaxExpiry` (`:763`), which G67 caps at the source's `MaxExpiry` when the view is made (`:653`; `MaxExpiry` is read nowhere but `:763`). It never reads the source, so a view's `ExpiresAt` can pass its source's current `ExpiresAt`, up to the source's `MaxExpiry` (23 hours later at the default 1-hour TTL and 24-hour `MaxTTL`), and a view whose source is revoked or expired is still extended. Section 5 says a derived publication "expires no later than its source"; G67 and R5 decide the bound when the view is made and the `MaxTTL` clamp, not `Extend` on a view; no test pins it (all at `87ea0b7`). `hfscmcp` never calls `Extend` (P5 pass 7-8 code review, follow-up 1; record pass 32, 2026-12-24) | decided (owner ruling, 2026-12-24, verbatim: "Cap at the source (Recommended)"; record pass 33) — `Extend` on a derived publication caps `until` at the lesser of its own `MaxExpiry` and its source publication's `ExpiresAt` at the call (the source G83 records), read under the store lock; a source that is absent, revoked or expired (G82's helper) is `ErrUnavailable` and nothing is written; it never shortens (R5); a publication that is not derived is unchanged (R5). Section 5's "expires no later than its source" now holds at all times. *Not chosen:* refusing `Extend` on every derived publication with `ErrInvalid`; allowing it up to the source's `MaxExpiry`, documented | `TestExtendViewCappedAtSource` (`fleet/hfsc`, `retention_test.go`: a source with a 10-minute TTL and its view; `Extend(view, +3 h)` returns the source's `ExpiresAt`; the source extended by 1 hour, then the view by 3 hours, returns the source's new expiry; the source revoked, then `Extend(view)` is `ErrUnavailable` and the view's record on disk is unchanged; a G75 publication capped by its recorded source). Plants: the cap left at the view's own `MaxExpiry` (the first leg FAILs); the source's revoked check removed (the revoked leg FAILs) |
| G82 | A derived publication once its source publication is revoked: `Revoke` sets only the source's flag (`fleet/hfsc/store.go:722-745`), and every read path checks the view's own record (`availableLocked`, `:563-573`, for `Open`, `object.go:37-50`, `Stat` and `Extend`; `FS`'s listing, `fs.go:80`), so a view made before the revoke stays readable and listed until its own `ExpiresAt` (at most the source's at that time, G67; later after G81's `Extend`). Section 5 and R2 decide the revoked publication itself (new opens refused, live leases run out); G54 decides a revoke while a view is derived; G67 refuses a derive from a revoked source; none decides a view made before (all at `87ea0b7`). `hfscmcp` derives views (`tools.go:518`, `deliver.go:396`) but returns no view's publication ID, lists no publication and never calls `Revoke` (P5 pass 7-8 code review, follow-up 2; record pass 32, 2026-12-24) | decided (owner ruling, 2026-12-24, verbatim: "View refuses reads (Recommended)"; record pass 33) — a derived publication is readable only while its source publication is: one helper, called under the store lock by `availableLocked` (so `Open`, `Stat`, `Extend` and `Derive`) and by `FS`'s listing, refuses a derived publication whose recorded source (G83) is absent, revoked or expired, following a view of a view to its root; a live lease on the view runs to its end (R2); no record is rewritten; `All` reports such a view with `Revoked` true. Race-free, since the helper and `Revoke` take the same lock. *Not chosen:* `Revoke` cascading a written flag to each view; views left readable to their own expiry, documented | `TestViewUnreadableAfterSourceRevoked` (`fleet/hfsc`, `audience_test.go`: a view opened, then its source revoked; the open view reads to the end; a new `Open`, `Stat` and `FS().Open` of the view are `ErrUnavailable` or `fs.ErrNotExist`; `ReadDir` omits it; `All` reports it revoked; a view of that view is refused; the same bytes published for a second audience keep their own view readable). Plants: the source check removed (FAILs); the check made by digest, not by the recorded publication (the second-audience leg FAILs); `ReadDir` left unchecked (its leg FAILs) |
| G83 | The link G81 and G82 need to find a derived publication's source: a derived record holds `DerivedFrom`, the source's digest (`fleet/hfsc/persist.go:35`), not its publication, and one digest can have several publications with different audiences and expiries (G67); records written at `fleet/v0.3.0` hold no link (all at `87ea0b7`; record pass 32, 2026-12-24) | decided (owner ruling, 2026-12-24, verbatim: "Persist the source ID (Recommended)"; record pass 33) — the publication record gains `source` (a `PublicationID`, JSON `source`, `omitempty`), set by `newPublicationFrom` to `from` on `Derive` and to the publication `sourceOf` chose on `Publish` with `DerivedFrom` (G75); a derived record with no `source` (written before, at `fleet/v0.3.0`) fails closed: reads and `Extend` are `ErrUnavailable`. No adopter holds such records yet (F8). The on-disk addition is additive; the fleet tag after it is a minor one, cut on the owner's word. *Not chosen:* the same field with older records left as today; no field, resolving the source by digest and audience | `TestDerivedRecordCarriesSource` (`fleet/hfsc`, `persist_test.go`: a view's and a G75 publication's `source` persisted and kept across a reopen) and `TestLegacyDerivedRecordFailsClosed` (a hand-written `v0.3.0` derived record with no `source`: `Open` and `Extend` `ErrUnavailable`). Plants: `source` not persisted (the reopen leg FAILs); a record with no `source` read as allowed (the legacy leg FAILs) |
| G84 | Choosing a derived publication's source: `sourceOf` (the publication `Derive` names) and `latestOf` (the latest publication of the digest, for a `Publish` with `DerivedFrom`, G75) check only the candidate's own flags, `!p.Revoked && now.Before(p.ExpiresAt)` (`fleet/hfsc/store.go:736`, `:746` at `52ef90c`), not its source chain. After a view V's source is revoked, a `Publish` with `DerivedFrom` of V's digest D can choose V over a readable publication P of D that expires sooner, and the new publication takes V's audience and records V as its source, so it is created unreadable (`Stat` is `ErrUnavailable`; reads fail closed, so nothing leaks). `Derive` from a view whose own source is revoked while `deriveView` runs has the same gap: the new publication records the unreadable view as its source and `Derive` returns it. G82 decides reads of a view and G75 the choice by latest expiry; neither decides a candidate whose chain is unreadable (P9 code review, 2026-12-24; record pass 34, 2026-12-24) | decided (owner ruling, 2026-12-24, verbatim: "Pass 3: check the chain (Recommended)") — `sourceOf` and `latestOf` choose only a candidate for which `readableLocked` (G82) holds, its whole source chain readable, under the store lock; `latestOf` takes the latest-expiring of those. With none, the existing outcome applies: `newPublicationFrom` returns `ErrUnavailable` (`unavailable("publish")`). `Derive` needs no check of its own: it reaches `sourceOf` under `s.mu` in `newPublicationFrom`, after the deriver ran, so a source or a view's root revoked meanwhile is refused there, and the view's object is dropped (G54). A revoke after that check is G82's: the new publication reads `ErrUnavailable` from then. *Not chosen:* leaving the own-flags check, documented | `TestSourceChoiceSkipsUnreadableChain` (`fleet/hfsc`, `chain_test.go`: leg 1, a view V (an hour) and a publication P of V's digest (five minutes, another audience), V's source revoked, then a `Publish` with `DerivedFrom` of that digest takes P's audience and records P as its source, and its `Stat` succeeds; with P revoked too, `ErrUnavailable`; leg 2, a `Derive` from a view whose source is revoked while the deriver runs is `ErrUnavailable` and the new view's object is dropped, leaving the source, the first view and one cached view). Plants: `latestOf` left at the own-flags check (leg 1 FAILs); `sourceOf` left at the own-flags check (leg 2 FAILs) |

## Consequences

* Good, because every fleet server gets one embeddable HFSC that behaves the
  same standalone and brokered. A tool calls `Deliver` and never sees the
  transport.
* Good, because the transcript holds only standard `ResourceLink`s, and bytes
  reach a model only through an explicit read, page, find, or export.
* Good, because the cache directory is bounded on every operating system's
  standard location: pooled quotas, a TTL on everything, timed and lazy
  sweeping, and reclamation of dead instances.
* Good, because video avoids base64 entirely through spool, and `jsonrpc`
  stays the portable baseline.
* Good, because large text results become pageable, searchable objects, and
  stop being parked in CSSA. Structured results are never altered.
* Good, because per-call grants remove long-lived child secrets and the
  Windows-incompatible bootstrap pipe. Grant fields live only on the broker.
* Bad, because it is a large build (P0–P8). The engine is new code.
* Bad, because a link resolves only through the process that issued it, and
  deduplication is per instance. Several instances store duplicates.
* Bad, because a broker restart makes in-flight uploads uncertain, and the
  tool returns an error rather than retrying.
* Bad, because only the primary brokers (P10): children of a secondary,
  including every child of a stdio-mode MagicTools, never get grants, and a
  secondary's own store counts against its own per-instance quotas. Service
  mode's boot order changes so the role is known before the first spawn.
* Bad, because HFSC now owns building the shared `fleet/internal` packages
  (P9), so CSSA's foundation step waits for phase PS.
* Bad, because same-user processes are trusted. A hostile local process can
  read or alter the store, and part digests detect only accidents.
* Bad, because a model cannot view video without an optional external
  deriver.
* Neutral, because power-loss durability, throughput, and memory figures stay
  unclaimed until P8.
* Bad, because (*record pass 2*) the adapter depends on a go-mcp-lib release
  this repository cannot make (F7), and every fleet change MagicTools takes
  goes through the fleet module's release discipline (F5, F6).
* Good, because (*record pass 2*) the move put HFSC under gates that already
  run in CI for the whole fleet module (0048's boundary check and fleet
  legs), so HFSC adds tests, not CI jobs (F1 to F4).
* Bad, because (*record pass 3*) P5 waits for a go-mcp-lib record that is not
  yet written and for its `v0.2.0` tag (F7), and the S4 change, which carries
  P6, waits for P5 (K1).
* Bad, because (*record pass 3*) the root `replace` (F5) makes
  `go install …@version` refuse this module, and a fleet change reaches a
  release only after its tag; the release check stops a release that ships
  fleet code no tag holds.
* Bad, because (*record pass 3*) every proxied tool's oversize text becomes
  a link (U5), and in A24's degraded mode an `isError`; presentation-owned
  structured results between 24,000 bytes and the frame reach the transcript
  whole (U6); and the dashboard shows no HFSC figure from the S4 change until
  0046's CS4 (U3).
* Good, because (*record pass 3*) structured content is never altered on any
  path (U6), a large text result from any tool becomes a link rather than a
  truncation (U5), and tests cannot reach the live service's socket, pipe or
  cache (K3).
* Good, because (*record pass 4*) display names are NFC through one named
  module, used in `hfsc` only (G1); Windows tests are kept off the live
  cache and temp directories by the same ~~eight~~ ~~nine~~ fourteen variables (`USERPROFILE` added, follow-up P4-1 closed; *record pass 4, 2026-12-15:* `APPDATA`, `XDG_CONFIG_HOME` and the three `MCP_MAGIC_TOOLS_*` path overrides added, so the config directory and BadgerDB are covered too) as every other OS
  (G3, K3); and resource errors and frame-sized budgets come from go-mcp-lib's
  own `v0.2.0` API, with no go-sdk type in this repository (G4, G5).
* Bad, because (*record pass 4*) a sub-server still cannot read another
  server's publication, and `hfsc.route` stays `-32601`, until a later record
  pair designs read grants and routing (G2, G6); and P5 now depends on two
  more go-mcp-lib `v0.2.0` changes, the lifted codec bound and
  `mcp.ResourceError`, and stops if 0024 ships them otherwise (G4, G5).
* Bad, because (*record pass 4, 2026-12-15*) budgets above 4 MiB need the
  reader's frame raised as well, on both peers (G7): MagicTools cannot read
  the host's frame, so a `FrameBytes` above the 4 MiB default is a
  configuration set only when the host is known to read that much, and a
  sub-server that raises its frame needs 0024's new Stdio constructor.

### Confirmation

* Every decided row is a test. Each test is first seen to fail on a planted
  defect in a scratch copy. That evidence goes in the PLAN's execution record.
* Fuzzing: `FuzzFrameDecode`, `FuzzWireParams`, `FuzzManifestParse`,
  `FuzzSniffTable`.
* The race detector runs on `hfsc`, `broker`, and `remote`.
* Time-based rows use `testing/synctest` where nothing waits on I/O, and the
  injected `Options.Clock` with `net.Pipe` where something does.
* `fstest.TestFS` runs over `Store.FS()`.
* Native qualification on darwin/arm64, linux/amd64, and windows/amd64 hosts
  covers rows S2, S5, S14, L5, T13, and the socket, lock, rename, and link
  rows. *Record pass 2 (F3, F4):* in CI these run in 0048's existing fleet
  legs (the `go` job on Linux, `go-native` on darwin/arm64 and windows/amd64,
  and `make race`, whose fleet line covers `hfsc`, `broker` and `remote`);
  the second-account and real-host rows run on the owner's hosts in P8,
  whose record shows each ran rather than skipped.
* Golden schemas and fixtures are published with the module tag. Adopters
  qualify against the tag, never a local `replace` (*record pass 2:*
  `fleet_consumer_smoke.py --version`, extended to the HFSC packages, F4, F6).
* ~~No row is open.~~ *Record pass 2, 2026-12-15:* ~~rows F5, F7, U3, U5 and
  U6 are **open**, each with three options for the owner; the record stays
  `proposed` until they are ruled.~~ *Record pass 3, 2026-12-15:* no row is
  open. F5, F7, U3 and U6 were ruled by the owner on 2026-12-15, U5 is
  decided by A24 and the 2026-12-11 request, and U8 and K1 to K4 are new
  decided rows. Rows whose check another record's change runs say "verified
  by" that record: L8, F5 and P12's root half by the S4 record, U8's 0025
  half by 0025's PLAN. Out of scope: M10, F8, U1. *Record pass 4,
  2026-12-15:* no row is open. G1, G2, G4 and G5 were ruled by the owner on
  2026-12-15, G3 is decided under the standing live-service rule, and G6 is
  out of scope (deferred to its own record pair), so the out-of-scope rows
  are M10, F8, U1 and G6. *Record pass 4, 2026-12-15, second set:* G7 is
  added, decided on go-mcp-lib 0024's V47 and V53; no row is open. *Record
  pass 5, 2026-12-15:* G8 (owner ruling "Ask go-mcp-lib for a hook") and,
  in its second set, G9 (owner ruling on go-mcp-lib 0025's H12, "Broker
  scrubs by value (Recommended)") are added, decided; no row is open.
  *Record pass 7, 2026-12-18:* G10 (owner ruling "Implement the queue in PS
  now (Recommended)") is added, decided, and L6 carries the ruling on its
  plant; no row is open.
* *Record pass 3:* **a prerequisite still to be written.** go-mcp-lib's own
  record that ships `ImageResult` and `ResourceLinkResult` in core `v0.2.0`
   (F7) is not yet written. Its acceptance, its tag and the tag's push come
   before P5. *(Record pass 4: it is now go-mcp-lib's
   `docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md`,
   being amended with its rulings O2 and O3; rows G4 and G5.)* *Record pass 6,
   2026-12-17:* 0024 and go-mcp-lib's
   `docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md` are both
   `accepted`. Neither release is ~~built or~~ tagged. ~~`mcp.ResourceError` and~~
   `RedactMeta` ~~are~~ *is* absent from go-mcp-lib's tree; `ImageResult` is present
   and untagged. The gates stand. *Record pass 7, 2026-12-18:* the struck
   words are stale. At go-mcp-lib's `main` `ee7a367` (equal to `origin/main`,
   in no tag), 0024 is built through its Phase 2 and stopped in Phase 3, and
   `mcp.ResourceError` exists (`mcp/resource_error.go:24`, added in
   `478b2e5`); it ships only with `v0.2.0`. `RedactMeta` is still absent.
   The gates stand. A24, the primary
  whose `Store` or broker fails to start,
  was ruled by the owner on 2026-12-13 (degraded mode). A9 was closed by the cryptographic review, and P4–P7 were ruled by the
  owner, both on 2026-12-11; P9–P11 were ruled by the owner on 2026-12-13.
  A1, A20 and M12 are decided subject to P0's go-mcp-lib checks, and reopen
  if those checks fail (*record pass 2:* the checks are specified in 15's P0
  row). The status moves to `accepted` when the owner
  accepts the record.

## Pros and Cons of the Options

### A — Fleet `hfsc` engine with a broker, grants, and negotiated profiles

* Good, because it meets every requirement in the owner's request in one
  design.
* Good, because a stdlib-first, runtime-independent engine outlives runtime
  churn.
* Good, because standard Go interfaces (`io`, `fs.FS`, `iter.Seq2`) compose
  with existing code.
* Neutral, because `jsonrpc` still pays for base64, bounded by the frame plan.
* Bad, because it is the largest option to build and qualify.

### B — 0035 as written (repair the logging tunnel)

* Good, because it is the smallest code change.
* Bad, because go-mcp-lib forbids both ends of the carrier (FA13, FA14, FA43,
  FA44).
* Bad, because it is host-private and has no authorization model.

### C — Custom JSON-RPC methods over each server's MCP stdio

* Good, because the pipe and process generation already exist.
* Bad, because bulk bytes share framing, taps, limits, and head-of-line
  blocking with MCP, and it needs runtime extension APIs that go-mcp-lib does
  not offer.

### D — Shared-filesystem handoff only

* Good, because it is the fastest same-host path.
* Bad, because it has no admission, quotas, authorization, or idempotency.
  Option A keeps its speed as the spool profile, inside the protocol.

### E — Keep HFSC private to MagicTools

* Good, because it keeps one owner.
* Bad, because it contradicts the owner's request that other servers build
  HFSC into themselves.

## Appendix A — Normative contracts

These tables are the definition the generator and the golden test (W4) are
held to. "Req" means required. Types are JSON types. Go types are given where
they differ.

### A.1 Identifiers and strings

| Name | Pattern or bound |
| :--- | :--- |
| `PublicationID`, `UploadID`, `OperationKey`, `grantId`, instance ID | `^[0-9a-f]{32}$` (128 bits, `crypto/rand`) |
| `Epoch` | `^[0-9a-f]{32}$` |
| `Digest` | `^[a-z0-9]+(?:[+._-][a-z0-9]+)*:[a-zA-Z0-9=_-]+$` (OCI grammar); `hfsc/1` accepts only `sha256:` + `^[0-9a-f]{64}$` |
| Part digest (`partSha256`, part `_meta.sha256`) | `^[0-9a-f]{64}$` |
| Grant `secret` | `base64.RawURLEncoding.Strict()`: exactly 43 characters decoding to exactly 32 bytes, which are the HMAC key `K`. Anything else is treated as no grant. Held in a self-redacting unexported type (13) |
| Hello lists (`protocols`, `profiles`, `encodings`) | 1–8 entries each; each entry 1–32 bytes |
| Nonces | `^[0-9a-f]{64}$` |
| Display `name` | 1–255 UTF-8 bytes. No C0 or C1 controls, `/`, `\`, `:`, or NUL. Not `.` or `..`. Not a Windows reserved device name. NFC-normalized. Origin-derived names are reduced to their final path segment and sanitized; an empty result becomes `<class>.<ext>`. *Record pass 4 (G1):* NFC through `golang.org/x/text/unicode/norm`; an origin-derived name is normalized (`norm.NFC.String`), and a name the host supplies is checked with `norm.NFC.IsNormalString` and refused when it is not NFC |
| `mediaType` | RFC 6838 essence, ≤ 127 bytes, lowercase, no parameters |
| Annotation key | Reverse-domain `^[a-z0-9]+(\.[a-z0-9-]+)+(/[a-zA-Z0-9._-]+)?$`, ≤ 128 bytes; ≤ 16 keys; ≤ 4 KiB in total |
| Error `message` | ≤ 512 UTF-8 bytes |
| Sizes and offsets | integer, 0…9007199254740991 |
| Timestamps | RFC 3339 UTC with a `Z` suffix, second precision |
| `null` | Rejected unless a field below says otherwise; an absent optional field means "not provided" |

### A.2 Go types (package `hfsc`)

| Type | Fields (Go) |
| :--- | :--- |
| `MediaClass` | `string` enum: `image`, `video`, `audio`, `document`, `text`, `json`, `binary` |
| `Durability` | `string` enum: `process`, `ephemeral` (*record pass 11, 2026-12-20:* `process` is the cache root, lasting as long as the issuing process up to the TTL; neither value promises survival of a restart; section 4, row S17) |
| `IngestSpec` | `Name string`; `MediaType string`; `Size int64` (0 means unknown); `Digest Digest` (optional, known in advance); `Class MediaClass` (optional; must match `MediaType`); `TTL time.Duration` (0 means the class default); `OperationKey OperationKey` (required); `Audience string` (opaque, ≤ 256 bytes, from the grant or the host); `SourceKey string` (optional, for single-flight; e.g. normalized URL plus policy; *record pass 10, 2026-12-20:* honoured by `IngestFrom` only, refused by `Ingest`); `Annotations map[string]string` |
| `Source` | *Record pass 10, 2026-12-20:* `func(ctx context.Context) (io.ReadCloser, error)`; called by `IngestFrom` at most once per transfer, which owns and closes the reader (section 3, row N8) |
| `PublishSpec` | `Name string`; `TTL time.Duration`; `Audience string`; `DerivedFrom Digest` (optional) |
| `Descriptor` | `MediaType string`; `Digest Digest`; `Size int64`; `Name string`; `Class MediaClass`; `CreatedAt, ExpiresAt time.Time`; `Width, Height int` (0 means unknown); `Duration time.Duration`; `Pages int`; `Codec string`; `Charset string`; `DerivedFrom Digest`; `Exports []string` (`image`, `audio`); `Annotations map[string]string`. *Record pass 26, 2026-12-22 (row G61):* `Audience string` (documented optional: the publication's audience, filled by the Store's `Stat` and `Open`; empty from a `remote.Client`, because `WireDescriptor` carries none) |
| `Probe` | `MediaType string` (effective essence); `Width, Height int`; `Duration time.Duration`; `Pages int`; `Codec string`; `Charset string`; `DownloadOnly bool` |
| `Publication` | `ID PublicationID`; `Descriptor Descriptor`; `Audience string`; `ExpiresAt time.Time`; `Revoked bool` |
| `Receipt` | `Publication Publication`; `UploadID UploadID`; `Committed time.Time`; `Durability Durability`; `Deduplicated bool`; `URI string` (set by the serving process's adapter); `ReadMax int64`; `PartSize int64` |
| `State` | `string` enum: `new`, `receiving`, `verifying`, `committing`, `committed`, `aborted`, `expired` |
| `Status` | `State State`; `Epoch string`; `NextOffset int64`; `ExpiresAt time.Time`; `Receipt *Receipt` |
| `Policy` | `Class MediaClass`; `AllowTypes []string`; `MaxSize int64`; `TTL, MaxTTL, Deadline time.Duration`; `InlineMax int64`; `InlineMaxEdge int` |
| `Quota` | `Total, Video, Audio, Image, Other, Staging int64`; `PerAudiencePercent int`; `Objects, Publications, Journal int`; `FreeFloorBytes int64`; `FreeFloorPercent int`; `ActiveUploads, LeasesPerAudience, LeasesTotal int` |
| `Usage` | `Committed, Staging int64`; per-pool `map[MediaClass]int64`; `Objects, Publications, Leases, Uploads int` |
| `Event` | `Kind EventKind`; `Class MediaClass`; `Bytes int64`; `Duration time.Duration`; `Code Code` |
| `EventKind` | `string` enum: `admitted`, `refused`, `committed`, `deduplicated`, `aborted`, `uncertain`, `expired`, `revoked`, `read`, `exported`, `derived`, `swept`, `instance_reclaimed` |
| `Options` | `Root string`; `Namespace string`; `Policies []Policy` (overrides); `Quota *Quota` (nil means defaults); `Validator Validator` (required in production; nil means declared-type-only, logged as a warning); `Derivers []Deriver`; `Logger *slog.Logger` (nil discards); `Observer func(Event)`; `Clock func() time.Time` (nil means `time.Now`) |
| `hfscmcp.Options` (*record pass 29, 2026-12-23*) | `Authority string`; `BrokerEndpoint string`; `FrameBytes int64`; `Store *hfsc.Store`; `Principal func(context.Context) string`; `Audience string`; `Logger *slog.Logger` (nil logs nothing; row G73) |
| `Code` | `int` enum matching section 8 (2001–2012) |

### A.3 Wire DTOs (package `wire`; JSON names shown)

| Type | Members (req = required) |
| :--- | :--- |
| `HelloParams` | `protocols` [string] req (`hfsc/1`); `profiles` [string] req ⊆ {`jsonrpc`, `spool`}; `encodings` [string] req (`identity`); `grantId` req; `clientNonce` req |
| `HelloResult` | `protocol` req; `profiles` req; `encodings` req; `serverNonce` req; `serverProof` (64 hex) req |
| `AuthParams` | `clientProof` (64 hex) req |
| `AuthResult` | `sessionId` (32 hex, `crypto/rand`, never reused while the broker lives) req; `limits` `Limits` req. The limits are informational; the broker enforces its own copy |
| `AttachParams` / `AttachResult` | Reserved. `hfsc.attach` returns `-32601` in `hfsc/1`. The reserved proof construction is in A.6 |
| `Limits` | `maxFrameBytes` int req; `maxPartBytes` int req; `maxWindow` int req (1–4); `classes` [MediaClass] req; `maxBytes` int req; `maxObjects` int req; `expiresAt` timestamp req |
| `BeginParams` | `operationKey` req; `name` req; `mediaType` req; `size` int (absent means unknown); `digest` (optional); `ttlSeconds` int (optional, 60–86,400); `profile` req; `partBytes` int (optional, ≤ the plan); `window` int (optional, ≤ the plan) |
| `BeginResult` | `uploadId` req; `epoch` req; `partBytes` int req; `window` int req; `nextOffset` int req; `expiresAt` req; `spoolPath` string (only when the profile is `spool`) |
| `WriteParams` | `uploadId` req; `epoch` req; `offset` int req; `length` int req (≥ 1, ≤ `partBytes`); `partSha256` req; `data` string req (`contentEncoding: base64`, length = `EncodedLen(length)`) |
| `WriteResult` | `nextOffset` int req |
| `StatusParams` | `operationKey` req |
| `StatusResult` | `state` `State` req; `epoch` req; `nextOffset` int req; `expiresAt` req; `receipt` `WireReceipt` (only when committed) |
| `CommitParams` | `uploadId` req; `epoch` req; `size` int req; `digest` req |
| `CommitResult` | `receipt` `WireReceipt` req |
| `AbortParams` | `uploadId` req; `epoch` req; `reason` req, enum {`cancelled`, `source_error`, `too_large`, `media_type`, `deadline`, `shutdown`} |
| `AbortResult` | `state` req; `receipt` `WireReceipt` (only if it was already committed) |
| `StatParams` / `ReleaseParams` | `publication` (32 hex) req |
| `StatResult` | `descriptor` `WireDescriptor` req |
| `ReadParams` | `publication` req; `offset` int req; `length` int req (1…`maxPartBytes`) |
| `ReadResult` | `offset` int req; `length` int req; `partSha256` req; `data` req (base64). *Record pass 12, 2026-12-22 (row G17):* `eof` bool (optional; present only as `true`, marking that `offset + length` is the end of the object); `length` is ≥ 1, or 0 only with `eof` (then `data` is `""`) |
| `ReleaseResult` | empty object |
| `RouteParams` / `RouteResult` | Reserved ~~for P7~~; not accepted by `hfsc/1` brokers (`-32601`). *Record pass 4 (G2, G6):* P7 is dropped; a later record pair defines them |
| `WireDescriptor` | `mediaType` req; `digest` req; `size` int req; `name` req; `class` req; `createdAt` req; `expiresAt` req; optional `width`, `height`, `durationMs`, `pages`, `codec`, `charset`, `derivedFrom`, `exports`, `annotations` |
| `WireReceipt` | `publication` (32 hex) req; `descriptor` req; `uploadId` req; `committed` req; `durability` req; `deduplicated` bool req; `uri` req; `readMax` int req; `partSize` int req |
| Broker grant record (in memory, never on the wire) | `grantId`; `key` (32 bytes); `audience`; `server`; `childGeneration`; `tool`; `callId` (the `tools/call` it belongs to); `limits`; `expiresAt`; `sessions` (count of verified sessions, ≤ 4); `liveSession`; `revoked` |
| `_meta` `io.github.maccavelli/hfscGrant` (broker → child, tools/call params) | `grantId` req; `secret` req; `expiresAt` req |

### A.4 Link `_meta` and the manifest

| Object | Members |
| :--- | :--- |
| Link `_meta["io.github.maccavelli/hfsc"]` | `digest` req; `class` req; `expiresAt` req; `readMax` int req; `partSize` int req; `manifest` (URI) req; `exports` [string] req; optional `width`, `height`, `durationMs`, `pages`, `codec` |
| Manifest (`application/vnd.maccavelli.hfsc.manifest+json`) | `manifestVersion` = 1 req; `uri` (object) req; `descriptor` `WireDescriptor` req; `partSize` int req; `partCount` int req; `partTemplate` req (`mcp://{authority}/hfsc/{publication}/parts/{index}`, RFC 6570 level 1); `expiresAt` req |
| Part `_meta["io.github.maccavelli/hfsc"]` | `index` int req; `offset` int req; `length` int req; `sha256` req |
| Resource error `data` (`-32602`) | `uri` req; nothing else. *Record pass 4 (G5):* emitted by go-mcp-lib's `mcp.ResourceError(uri)` (its 0024 O3, core `v0.2.0`) |

### A.5 Tool schemas

| Tool | Input | Output (`structuredContent`) |
| :--- | :--- | :--- |
| `hfsc_describe` | `uri` string req | `descriptor` `WireDescriptor`; `read_max`; `part_size`; `part_count`; `manifest` |
| `hfsc_read` | `uri` req; `offset` int ≥ 0; `length` int 1–20,000 | `offset`; `length`; `next_offset`; `size`; `eof` bool. The text is in `content[0]` only |
| `hfsc_find` | `uri` req; `pattern` string 1–256 bytes req; `max_matches` 1–100; `context_bytes` 0–400 | `matches` [{`offset`, `length`, `snippet` (≤ 2·context + match)}]; `truncated` bool; `scanned_bytes` |
| `hfsc_export` | `uri` req; `mode` enum {`image`, `audio`} req; `view` enum {`original`, `fit-512`, `fit-1024`, `fit-1568`} | `descriptor` of what was exported (original or derived); the media is in `content` |

Tool argument and output member names are snake_case (section 8). A malformed
argument is an `isError` tool result naming the field.

### A.6 Handshake (normative)

This was adopted from the independent cryptographic review of 2026-12-11.
Vector V1 was recomputed independently from this text and matched byte for
byte.

```text
Notation
  LP(x)    = uint32 big-endian byte length of x ‖ x            (x a byte string; len(x) ≤ 4096)
  LIST(v)  = uint32 big-endian element count ‖ LP(v[0]) ‖ … ‖ LP(v[n-1])   (wire order preserved)
  str(s)   = the UTF-8 bytes of the JSON string value s after schema validation (A.1 makes hex
             lowercase, so wire strings are canonical; nothing is re-encoded)
  K        = base64.RawURLEncoding.Strict() decode of the grant secret: exactly 43 chars → 32 bytes
  HMAC     = HMAC-SHA-256 (crypto/hmac, crypto/sha256)

Labels (ASCII, each always framed by LP)
  "hfsc/1 transcript"  "hfsc/1 server proof"  "hfsc/1 client proof"
  reserved: "hfsc/1 attach proof"  "hfsc/1 session key"

Transcript
  T = LP("hfsc/1 transcript")
    ‖ LIST(hello.protocols)  ‖ LIST(hello.profiles)  ‖ LIST(hello.encodings)
    ‖ LP(str(hello.grantId)) ‖ LP(str(hello.clientNonce))
    ‖ LP(str(result.protocol)) ‖ LIST(result.profiles) ‖ LIST(result.encodings)
    ‖ LP(str(result.serverNonce))
  TH = SHA-256(T)      (reserved for a future attach or session-key derivation)

Flow (one grant per connection; hfsc.attach reserved, -32601)
  0. Broker, on accept: peer UID check (Linux, Darwin; the pipe DACL on Windows); pre-auth slot (8; evict oldest);
     first frame ≤ 2 s; handshake ≤ 10 s; pre-auth frame ≤ 4 KiB.
  1. C → B  hfsc.hello {protocols, profiles, encodings, grantId, clientNonce}
            clientNonce = hex(32 bytes from crypto/rand.Read)
  2. B: validate schema (else close). usable := grant exists ∧ ¬revoked ∧ now < expiresAt
        ∧ sessions < 4.  key := usable ? K : dummyKey.
        protocol/profiles/encodings := select(offer, broker config)   — never grant-dependent.
        serverNonce := hex(32 bytes from crypto/rand.Read).
        serverProof := HMAC(key, LP("hfsc/1 server proof") ‖ T)
     B → C  {protocol, profiles, encodings, serverNonce, serverProof = hex(serverProof)}
  3. C: check protocol ∈ offered, profiles ⊆ offered, encodings ⊆ offered; compute T;
        hmac.Equal(hexdecode(serverProof), HMAC(K, LP("hfsc/1 server proof") ‖ T)).
        On failure: close without sending; ErrUncertain if a commit was sent earlier, else ErrUnavailable.
  4. C → B  hfsc.auth {clientProof = hex(HMAC(K, LP("hfsc/1 client proof") ‖ T))}
  5. B: ok := hmac.Equal(hexdecode(clientProof), HMAC(key, LP("hfsc/1 client proof") ‖ T)) ∧ usable.
        ¬ok: close, no response (identical in every case).
        ok (atomically, re-checking usable): close any older live session of this grant and fence its
        epoch; sessions++; sessionId := hex(16 bytes crypto/rand), never reused.
     B → C  {sessionId, limits}   — limits are informational; the broker enforces its own copy.
  6. Post-auth: hello/auth again, notifications, batches → close. Every method acts only under the
     session's grant; status is scoped to (grantId, operationKey).

Grant lifecycle
  mint at dispatch to a stdio child this broker spawned (opted in, listed tool):
     grantId = hex(16 bytes), secret = RawURLEncoding(32 bytes),
     expiresAt = now + min(call timeout, max class deadline of the tool's classes)
  revoke when the tools/call completes for any reason or the child exits; clear(key) best effort
  (Go may have copied it; strings cannot be cleared; runtime/secret is GOEXPERIMENT-only and not used).

Reserved (not in hfsc/1): attach
  attachProof = HMAC(K₂, LP("hfsc/1 attach proof") ‖ LP(str(sessionId)) ‖ LP(str(grantId₂)) ‖ LP(TH₁))
  with matching server and childGeneration, count after verification, per-session grant scoping.
```

Vector V1 (`TestHandshakeVectors`). The Go implementation must reproduce
every value:

```text
K            = 00 01 02 … 1f                     (32 bytes)
secret       = AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8
hello        = protocols ["hfsc/1"], profiles ["jsonrpc","spool"], encodings ["identity"],
               grantId "00112233445566778899aabbccddeeff", clientNonce "aa"×32
result       = protocol "hfsc/1", profiles ["jsonrpc","spool"], encodings ["identity"], serverNonce "bb"×32
len(T)       = 297
TH           = f09c4d67b0d38355907092c16ed793ec6b4b77527fce3fe55e7ae2df349dd7dc
serverProof  = 9cc6446b450c561afa0e31c6a3475b33130c68a4ae495604b752cbdef38bf3d9
clientProof  = 79a9a836d3b6aaba43403eb577fd6e1237d1f0da638ab61e6b4e9117dc7f7ef9
```

Vector V2, for the reserved attach construction only: `K₂ = 20 21 … 3f`,
`sessionId = 0123456789abcdef0123456789abcdef`,
`grantId₂ = ffeeddccbbaa99887766554433221100`, `TH₁` = V1's `TH`, giving
`attachProof = e23f737d8cd42c57b82bc511a9d96daa629dc3a6d04ab71f0cf639d3c9dc6c4e`.
*Clarified 2026-12-22 (record pass 21; the independent review of the shared contract, 0046 row A27):* in
`LP(TH₁)`, `TH₁` is the raw 32-byte SHA-256 digest, so `LP(TH₁)` is 36 bytes; it is not the 64-character hex. The
review reproduced V2's `attachProof` with the raw digest and got `0fa27b10…edb57f` with the hex
(`<scratch>/a27-review/rederive.out`, lines 5 and 6). The construction and the value do not change.

`TestTranscriptInjective` must also show that an encoding which prefixes a
list once but not its elements collides, `["ab","c"]` against `["a","bc"]`.
That is its planted defect, and it was reproduced on 2026-12-11.

### A.6.1 The shared handshake contract (record pass 18, 2026-12-22)

*Owner rulings, 2026-12-22, verbatim:* "CS2 extends it additively (Recommended)"; then, asked "for the handshake,
why are we not using a schema and contract shared by both cssa and hfsc for that compatibility?", "One contract;
CSSA's A.9 conforms (Recommended)". This section is that one contract: one extension point, one schema, one profile
rule with two settings, and one set of vectors. Both protocols run it on `fleet/internal/handshake`. HFSC runs it as
A.6 with every setting below at its default. CSSA runs it as
[0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
Appendix A.9, which cites this section and does not restate it. A.6 above is unchanged. With every setting at its
default, the package behaves as at `c5d832d`, so V1, V2, HFSC's wire and HFSC's tests do not change (row G34).
0046's CS2 builds the additions under this record's PS amendment (the PLAN's Phase PS); 0044's review covers them.

```text
Transcript
  T  = T_A6 ‖ X
  T_A6 = A.6's T, built with the protocol's labels. A.6's grantId position is the protocol's credential slot,
         LP(str(credential id)): grantId for HFSC, credentialId for CSSA.
  X  = LP(m1) ‖ LP(m2) ‖ … ‖ LP(mn)
       The protocol's own members, in an order it declares once, appended after LP(str(result.serverNonce)).
       This is where handshake.Transcript appends Protocol.Extend today. Each mi is str() of a hello or result
       member. dec(n) gives an integer member (0046 A.9). LP("") stands for an absent member, and only for a
       member whose schema forbids the empty string. Every element is ≤ 4096 bytes. X is built only from the
       package's LP and LIST encoders. HFSC: n = 0, X is empty.
  TH and the proofs are A.6's, over the whole T.
```

| Item | The contract | HFSC (default) | CSSA (0046 A.9) | Row |
| :--- | :--- | :--- | :--- | :--- |
| Extension point | `T = T_A6 ‖ X`, as above. `Protocol.Extend` returns X, and the exported `AppendLP` and `AppendList` (the package's `lp` and `list`) build it. `Transcript`'s body is unchanged | Already satisfied: `Transcript` appends `Extend` after `serverNonce` (`fleet/internal/handshake/transcript.go:90-96` at `c5d832d`); `Extend` nil, so X is empty | X = `LP(schemaHash) ‖ LP(instanceId) ‖ LP(dec(expectedIntervalSeconds))` | G35 |
| Hello decoding | `Protocol.DecodeHello(params []byte) (Hello, error)` decodes the hello against the protocol's schema. A missing, unknown, duplicate or malformed member fails. A.6's common members go in `Hello`, the credential ID in `Hello.GrantID`, and the protocol's own members in the new `Hello.Ext` (`json:"-"`, so HFSC's encoding of `Hello` is unchanged). An error closes with no response, the same for every credential | Additive hook, nil. Nil keeps today's decode: `Hello`, unknown members refused, then `validateHello` (`machine.go:111-117`) | Decodes A.4's `HelloParams` | G36 |
| Pre-lookup step | `Protocol.PreLookup(Hello) *Refusal` runs after decoding. It runs before selection, the lookup, `usable` and any proof. A refusal is sent as a JSON-RPC error reply: the hello's `id`, and the `code`, `message` and `data` the refusal holds. Then the connection closes | Additive hook, nil: no step | `schemaHash` outside {current, previous} gives 3002 `schema_mismatch`, before any lookup (A.9 step 2b) | G40 |
| Selection | `Protocol.Selection` is `SelectIntersect` (the zero value) or `SelectEcho`. Intersect is today's `selectOffer` (`machine.go:285-297`). Echo sets `result.protocol` to the first offered protocol the settings list, and closes when none is listed. It sets `result.profiles` to `hello.profiles` and `result.encodings` to `hello.encodings`, as copies. Either way the result depends on the offer and the settings alone. It is made before the lookup and never depends on the credential | Default, intersect. Every hello HFSC's `remote` sends offers `["jsonrpc","spool"]` and `["identity"]`, so the intersection equals the offer | Echo (A.9 step 2c) | G38 |
| The client's profile check | Under `SelectEcho`, `Client` refuses unless `result.profiles` equals `hello.profiles`: the same length and the same elements in the same order. A refusal sends no auth and returns `ErrUnavailable`, or `ErrUncertain` after a commit, as A.6 step 3. The comparison is a loop over the elements; `TestProofCompareConstantTime` (A17) scans the package and forbids `slices.Equal` and `bytes.Equal`. The protocol and encodings checks stay as they are | Default: today's subset check (`client.go:40`) | Equality (A.9 step 3) | G39 |
| `usable(role, hello, profile)` | `Protocol.UsableHello(found bool, g Grant, h Hello, r Result, now time.Time) bool` is called exactly once per decoded hello. It runs after the lookup and the selection, before the proof, and also when the lookup found nothing (`found` false, `g` zero). The new `Grant.Ext` carries the protocol's table entry. False selects the dummy key, as A.6. When set, it replaces `Usable` and the HFSC rule | Additive hook, nil. Nil keeps `ok && usable(grant, now)` (`machine.go:202`; `types.go:116-121`) | A.9 step 2d: `fits(role, hello)`, `allowed(role, profile)`, `logsAllowed`, no early return | G37 |
| Protocol-shaped auth result | `Protocol.Authorize(AuthContext) (Admission, error)` is called once. It runs only after the client proof verifies and `usable` is true (`machine.go:173`). `AuthContext` holds the grant, the hello, the result and the session ID the Machine drew. `Admission.Result` is the auth result object, sent as given | Additive hook, nil. Nil keeps `{sessionId, limits}` (`machine.go:181`, `:267-270`) | `{sessionId, generation, limits}` (A.4) | G41 |
| Busy replies after the proof | The same call returns `Admission.Refusal` instead, sent as a JSON-RPC error reply with the auth's `id`; then the connection closes. A failed proof, or `usable` false, still closes with no response and never reaches `Authorize`. So no refusal answers a client that has not proven the key. An error from `Authorize` closes with no response | Additive hook, nil. HFSC's own session step stays outside the Machine: `authenticate` closes silently (`fleet/hfsc/broker/conn.go:146-151`; rows A3, A16) | 3001 `busy` with `retryAfterMs` (A.9 step 5; rows A10, A11, A21) | G41 |
| One schema | `fleet/internal/handshake/schema.json`, one JSON Schema 2020-12 document. Its `$defs` hold the shared messages: `HelloParams` (the five common members; the credential slot named by `x-credential`), `HelloResult`, `AuthParams`, `AuthResult` (`sessionId`) and `Refusal` (the JSON-RPC error object). Each protocol's committed schema for these messages conforms. Every shared required member is required there, under the same name (the credential slot under the protocol's name), with the same type and constraints at least as strict. The protocol's object is closed | Already satisfied: `fleet/hfsc/wire/schema/{HelloParams,HelloResult,AuthParams,AuthResult}.json` conform at `c5d832d` | Already satisfied: `fleet/cssa/wire/schema/1/` conforms, so no CSSA schema file and no `schemaHash` changes | G42 |

**The frame rule.** `Machine.Frame` returns a reply together with `closeConn` true only for a refusal: the caller
sends the reply, then closes. A nil reply with `closeConn` still means "close with no response". HFSC never gets a
refusal, because its hooks are nil. Its broker's `handshake` (`fleet/hfsc/broker/conn.go:142`) closes on `closeConn` without
writing, unchanged.

**One set of vectors.** All vectors come through this T. HFSC's are V1 and V2 above, with X empty, pinned by
`TestHandshakeVectors`. CSSA's are C1 to C3 in 0046 A.9, with X of three members, pinned by
`TestCSSAHandshakeVectors`, which reproduces V1 as its control.

**Record pass 21, 2026-12-22: the independent review's seven cases.** An independent review of this contract (0046 row
A27) re-derived every vector value from the record text alone, rebuilt 200,000 random transcripts exactly (the
encoding is injective), and found no proof replayable across HFSC and CSSA (`<scratch>/a27-review/`). It found seven
missing cases in the hooks and the decoders, not in the transcript. Owner ruling, 2026-12-22, verbatim: "Accept all
seven (Recommended)". The contract gains:

1. A panic in any hook the `Machine` calls closes with no response (row G44).
2. CSSA's `Protocol` comes from one constructor that sets every hook and `SelectEcho`, and the collector refuses to
   start otherwise (0046 row A28). HFSC's nil hooks are its defaults (G34).
3. `null` for any member fails the shared schema and the protocol's decoder alike; a protocol's decoder refuses all its
   schema refuses, but for the integer literal form (G42; 0046 A24).
4. `Authorize` re-reads the protocol's own table and admits under one critical section (G41; 0046 A29).
5. `usable := found && UsableHello(…)` (G37).
6. Under `SelectEcho`, an unlisted or repeated profile or encoding closes before the lookup (G38).
7. Labels are non-empty, prefixed with the protocol's name and a space, and distinct across protocols (G35).

**What 0046's CS2 changes in `fleet/internal/handshake`.**

* Changed: `types.go` (the new `Protocol` fields, `Hello.Ext`, `Grant.Ext`, and the `Refusal`, `AuthContext`,
  `Admission` and `Selection` types); `machine.go` (`onHello`: decode, pre-lookup, selection, `UsableHello`; `onAuth`:
  `Authorize`; the refusal reply); `client.go` (equality under `SelectEcho`); `transcript.go` (`AppendLP` and
  `AppendList` only); `doc.go` (the package comment names this section).
* Added: `schema.json`; `extension_test.go` (rows G34 to G41; *record pass 21:* and G44, with G37's and G38's new
  tests); `schema_test.go` (row G42).
* Unchanged: `proof.go`, `handshake_test.go`, `fuzz_test.go`.

**HFSC's tests that prove V1, V2 and HFSC's wire unchanged.** These run unchanged and pass at CS2's exit:
`TestHandshakeVectors`, `TestTranscriptInjective`, `TestProofLabelsDistinct`, `TestReplayAcrossSessions`,
`TestClientVerifiesServerFirst`, `TestProofCompareConstantTime`, `TestSecretFormat`, `TestPreAuthStateMachine`,
`TestDummyKeyOracle`, `FuzzHello` and `FuzzAuth` (`fleet/internal/handshake`). Also `TestGrantUnknownIndistinguishable`,
`TestUnknownGrantSameCodePath`, `TestNewestSessionWins` and `TestAttachCountAfterVerifiedProof` (`fleet/hfsc/broker`),
`TestClientFailureMapping` (`fleet/hfsc/remote`), and `TestSchemasMatchAppendixA` (`fleet/hfsc/wire`, HFSC's A.3
wire). Each passed at `c5d832d` in a scratch copy from `git archive`, on 2026-12-22 (row G34).

## More Information

**Relationships.**

* Supersedes
  [0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md](0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md),
  which superseded
  [0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md](0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md).
  0035's status records this; its rationale is unchanged.
* Consolidates
  [0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md](../reports/0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md),
  with the amendments listed below.
* Depends on the fleet move, cited as
  [0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
  S1 until the move's own record pair exists (owner direction, 2026-12-13;
  row P11). PS and P1–P4 need S1 only; P5 also needs S2 (15).
  *Record pass 2, 2026-12-15:* the pair exists and is done:
  [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
  (`accepted`) and its PLAN (`implemented`). This record now cites 0048 for
  the module, its boundary check, its CI legs and its tag rules; P5's need
  for S2 is row F7.
* *Record pass 3, 2026-12-15:* **prerequisite of P5, still to be written:**
  go-mcp-lib's own record that ships `ImageResult` and `ResourceLinkResult`
  and cuts core `v0.2.0` (row F7). It lifts the hub's go-mcp-lib pause for
  that purpose only; its acceptance, tag and push come before P5.
  *Record pass 4, 2026-12-15:* that record is go-mcp-lib's
  `docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md`
   (cited by repository and filename; a relative link cannot reach it). Its
   rulings O2, "Lift the bound", and O3, "Add mcp.ResourceError(uri)
   (Recommended)", are rows G4 and G5 here, and P5 stops if it ships them
   otherwise (15, prerequisite 6). *Record pass 6, 2026-12-17:* both 0024
   and 0025 are `accepted` and ~~unbuilt~~ *(record pass 7, 2026-12-18: 0024
   is built through Phase 2 at go-mcp-lib's `ee7a367`, untagged; 0025 is
   unbuilt)*; `v0.2.0` is not tagged. Code
   citations in this repository were re-read at `753abd4`: `git diff --stat
   8418c2a..753abd4` outside `docs/` is `CLAUDE.md` only, and that diff
   starts at line 131, so the smoke-gate cites at `CLAUDE.md:30-48` still
   hold. Sampled production lines named in the grounding tables still match.
   No decided row changes. `fleet/doc.go` still lists only the four moved
   packages; the PLAN's P1 extends that comment when `fleet/hfsc` exists.
* *Record pass 4:* read grants between sub-servers and `hfsc.route` are
  deferred to a later greenfield record pair (rows G2, G6); this record and
  its PLAN no longer carry P7.
* *Record pass 3:* the S4 record, not yet written, carries the one S4 change
   *2026-12-17:* that pair is [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md) and its PLAN, both `proposed`. Row W1 is open. The gate is unchanged.
  of row K1 and amends 0048's B3 into F5's rule; 0048 itself is not edited
  here.
* *Record pass 3:* coordinates with
  [0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md)
  and its PLAN: Phase 7's HFSC half is dropped and 0025's E2 discharged by
  P6 (row U8), under 0025's amendment of 2026-12-15.
* *Record pass 3:* tests that reach the primary endpoint follow
  [0049-MADR-make-the-windows-ipc-pipe-name-overridable.md](0049-MADR-make-the-windows-ipc-pipe-name-overridable.md)'s
  pipe override, and Windows primary-bind tests wait for its build (K3).
* *Record pass 2:* context, not a dependency:
  [0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md](../reports/0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md)
  (rows I1 to I5 hold whether or not its removal lands, and in either order).
* Shares `fleet/internal/{ipc,frame,handshake}` with
  [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md),
  built here in phase PS (P9). 0046's Appendix A.9 is CSSA's delta on A.6,
  applied as handshake parameters; it does not change A.6.
* Log-level control for the fleet, including when trace is reachable, is
  [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md)
  (see follow-up 3 below).
* CSSA boundary:
  [0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md](../reports/0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md).
* Declared schemas:
  [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md).
* Process safety:
  [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md).
  Broker, producer, and video-deriver tests start only their own children, and
  any new process site joins its inventory.

**Amendments to 0039 and to earlier owner rulings.** Each is listed so that
nothing changes silently.

| Topic | 0039 or earlier ruling | Here | Status |
| :--- | :--- | :--- | :--- |
| Lanes | Separate control and data lanes, lane tickets, cross-lane barrier (A2, A4, A5) | One ordered connection per session | decided (7) |
| Producer authentication | Per-process enrollment secret over an inherited bootstrap pipe (0039:1005-1021) | Per-call grants in params `_meta`, one grant per session, revoked at the end of the call; the endpoint at spawn; the A.6 handshake | decided (9, A.6); crypto review A9 closed |
| Numbers | Decimal strings for sizes and offsets | I-JSON integers | decided (8) |
| Export budget | 5 MiB decoded / 8 MiB encoded | Derived from `FrameBytes` (3,096,576 at the default) | decided (10) |
| URI identity | 0034/0035: the digest is the URI ID; the same bytes give the same link (owner ruling) | An opaque publication ID per call | owner ruling 2026-12-11 (P6) |
| Standalone | DuckDuckGo 0018 F8: `ImageContent`; 0039: a new ruling, 5 MiB inline | Own store plus a link above `InlineMax`; inline below | owner ruling 2026-12-11 (P5) |
| Storage directory | 0034/0035 H6: `os.TempDir()` (owner ruling) | `os.UserCacheDir()`, from the owner's 2026-12-11 request | decided (4) |
| Source ownership | `Ingest` owns and closes its source (0039:393) | `Ingest` takes an `io.Reader` and never closes it; `ContextReader` is the cancellation mechanism, pinned by T15. *Record pass 10, 2026-12-20:* `IngestFrom` takes a `Source`, owns the reader it opens and closes it; a single-flight ingest goes only through `IngestFrom` (N8) | decided (3) |
| Windows transport | Named pipes with SID ACLs (0039:443) | **0039 restored** (owner ruling 2026-12-11): named pipes through `go-winio` on Windows; Unix sockets on Linux and macOS. The first draft of this record switched to `AF_UNIX` everywhere without an owner ruling; that change is withdrawn | decided (7, L5, L6) |
| Field case | snake_case wire fields (0039 fixtures) | lowerCamelCase protocol; snake_case tool arguments | decided (8) |
| Quotas | Staging 300,000,000; committed 1,000,000,000; 10,000 objects | Pooled 8 GiB, staging 4 GiB | owner ruling 2026-12-11 (P4) |
| Buffer budget | 96 MiB engine buffer budget (0039:793) | Enforced by the 2 MiB frame ceiling × window × 3 uploads, plus per-connection reservation; the 96 MiB figure is a P8 measurement target, not a configured cap | decided (7, P3) |
| Rate limits | Per-principal rate limits (0039:980) | Per-audience lease and pool caps; request-rate limiting is a P8 follow-up if measurements need it | decided (5) |
| Receipt after expiry | A historical receipt plus a current-availability field (0039:922) | `Status` returns the historical receipt; the publication's own expiry gives availability | decided (8) |
| Durable resume | `persisted_offset` and resume after a receiver restart | In-progress uploads do not survive a restart; resume only within a live broker | decided (4) |
| Not-found code | 0039: resource reads unspecified; first draft of this record: `-32002` | `-32602` (MCP 2026-07-28) | decided (10) |

**Independent review.** The first draft (same day) was reviewed by a fresh
strongest-tier agent, read-only, against the sources above. It made 57
findings: 3 blockers, 17 major, 37 minor.

* All findings were checked against source before being folded in.
* One claim was **partly refuted**: R2's "the client cannot set params
  `_meta`". go-mcp-lib's exported `CallToolWithParams` carries
  `RequestMetaObject.Additional` (`mcp/operations.go:155`,
  `protocol/owned.go:152`). The tool-`_meta` and server-capability parts were
  confirmed, and led to the registry declaration (9, M10).
* Every other finding is reflected in this text. The rows S4, S7, S9–S13,
  R7, T9, T13–T17, W2, W6–W7, A3, A10–A12, M2–M3, M6, M9–M10, M12–M16, X2,
  X8–X11, N1, N4–N6, L4, L5, and P4–P8 came from it.
* The review report is session scratch, not a committed record. A finding
  not reflected here is a defect in this record.

**Cryptographic review (row A9).** The owner requested an independent review
of the grant handshake. It was run on 2026-12-11 by a fresh strongest-tier
agent, read-only.

* **Verdict:** accept with required changes. **Findings:** 2 blockers, 4
  majors, 9 minors.
* **Checked before folding in:**
  * C4's logging path (`internal/client/transport.go:190`;
    `internal/logging/logging.go:111-118`;
    `internal/handler/diagnostic_handlers.go:22`);
  * C14's `crypto/rand.Read` contract (`go doc`);
  * C13's `runtime/secret` build tag;
  * vectors V1 and V2, recomputed from the A.6 text with the Python standard
    library. The planted naive list encoding collided as predicted.
* **Disposition**, each finding with where it now lives:

  | Finding | Change | Where |
  | :--- | :--- | :--- |
  | C1 (blocker) | Limits removed from `T` | 9, A.6 |
  | C2 (blocker) | Byte-exact transcript with vectors | A.6; A15 |
  | C3 | Grant lifetime bounded by its call, and revoked when the call ends | 9; A13, A14 |
  | C4 | Redaction before formatting, echo stripping, trace-level canary | 13; A5 |
  | C5 | One grant per session (the reviewer's preferred option); `attach` reserved | 7, 8; A12 |
  | C6 | Failure mapping; the newest session wins; the pre-auth state machine | 7; T9, W7 |
  | C7 | The spool commit reads the broker's own descriptor | 7; T18 |
  | C8 | The threat model states what the handshake buys | 1 |
  | C9 | Mandatory peer UID check; `0700` before `bind` | 7; A18 |
  | C10 | First frame within 2 s; 4 KiB pre-auth frames; evict the oldest | 7; W7 |
  | C11 | Outbound `_meta` allowlist; spawned stdio children only; key hidden from the handler | 9; A20, A21 |
  | C12 | Local-only listeners | 7; L6 |
  | C13 | Key decoding, a self-redacting type, best-effort clearing | 9, 13, A.1, A.6; A19 |
  | C14 | `crypto/rand` never fails; deterministic tests | 9 |
  | C15 | One code path with a dummy key; `hmac.Equal` only | 8, 9, A.6; A3, A17 |
* **Remaining unverified items**, handled as P0 or P8 checks:
  * Windows endpoint access control, now settled by the named-pipe DACL
    (L5);
  * whether go-mcp-lib lets an adapter remove a `_meta` key from the handler's
    view (A20);
  * whether production MagicTools can log at trace level.

**Amendment 2026-12-11: Windows transport restored to named pipes (owner
ruling).**

* The first draft of this record replaced 0039's Windows named pipes with
  Unix-domain sockets on all three operating systems, for code uniformity.
  It recorded that as a decided amendment **without putting it to the
  owner**, and 0046 then copied it.
* The owner ruled on 2026-12-11 to revert it: "revert transport back to named
  pipes on windows".
* Reasons, all checked in source:
  * MagicTools already serves its primary endpoint on a `go-winio` named pipe
    with a current-user SID descriptor.
  * `go-winio` refuses remote clients and pipe-name squatting by itself.
  * `GetNamedPipeClientProcessId` is a supported peer-PID call, whereas a
    Windows Unix socket would need an unwrapped `SIO_AF_UNIX_GETPEERPID`
    ioctl.
  * Whether Windows applies the socket file's ACL on connect was unverified.
* Neither option needs cgo. A Unix-socket echo probe was built and run on a
  Windows host with `CGO_ENABLED=0`; the probe was scratch only and is not
  part of the design.
* Changed: section 7 "Endpoint", the section 2 dependencies (`go-winio`),
  the section 4 layout note, rows A18, L5 and L6, the A.6 accept step, and the
  amendment table.

**Amendment 2026-12-13: consistency check and owner rulings.**

* A read-only check of this record against 0046, 0047, 0043-REPORT and 0035
  at `2f795ed` failed six questions (H-1 to H-6). Its fixes that name this
  record are folded in; fixes that name only 0046 or 0047 are made there.
* Owner rulings of 2026-12-13: OQ-1 option A (row P9) and OQ-2 option A
  (row P10), with the owner's direction that the fleet move comes first
  (row P11).
* Changed, by check item:
  * H-1 (shared primitives): section 2 tree and L3 scope name
    `fleet/internal/{frame,handshake}`; section 7 states the per-listener
    settings and the handshake parameters; the macOS temp fallback is stated
    as the default, recorded in `run/endpoint`, and reclaimed by the janitor
    (4, 7; row S14).
  * H-2 (primary and secondary): section 14 defines the roles and the boot
    order; section 4 is reconciled with it; rows A22, A23, L7, and A24
    (ruled 2026-12-13: degraded mode).
  * H-3 (sequencing): section 15 "Prerequisites" and phase PS; section 2 and
    row L8 name the root module's requirement on fleet.
  * H-4 (facts): the `go` directive is `1.27.5`; the `v0.1.0` tag is
    `e63626a` and the helpers' commit `2773211`; the Windows descriptor is a
    DACL only.
  * H-5 (citations): 0046 and 0047 are cited by full filename; 0035 is
    marked superseded by this record.
  * H-6 (rows): P2 names `TestDuckDuckGoConsumerContract`; P3 names
    `TestDefaultsMatchRecord`, with the benchmarks kept as P8 evidence.
* A.6 (construction, transcript, labels, flow, vectors) is unchanged.

**Follow-ups** from the check, not folded here:

1. 0046's grounding says `interceptTier1Native` parks results over 8 KB; the
   code compares against `Proxy.MaxResponseBytes` (24,000). Fix in 0046.
2. A21 and section 9 never enumerate the outbound `_meta` allowlist, which
   0046 extends with `traceparent` and `tracestate`; list its members here, or
   name where the shared allowlist is owned.
3. The remaining unverified item "whether production MagicTools can log at
   trace" (P0) is now governed by 0047; P0 could cite it and narrow the check.
4. 0043-REPORT records only the 2026-12-11 direction; the move's own record
   should carry the 2026-12-13 direction. *Closed (record pass 2):* 0048's
   Context carries it.
5. Number 0046 is used by both a MADR and
   `docs/reports/0046-REPORT-research-the-ledger-signals-and-the-sub-server-log-channel.md`;
   confirm that a research report may share its MADR's number.
6. This record's frontmatter and grounding header name `95927a7`; every cited
   line still holds at `2f795ed`, so only the label is stale. P0 re-grounds.
   *Closed (record pass 2):* re-grounded at `f7aa23c`; the frontmatter and
   the grounding header name it.

**Follow-ups** from the delta check of that amendment (2026-12-13), not
folded here:

1. Section 7's list of what CSSA's A.9 changes omits the notification rule
   (A.9 step 6); 0046 section 2 omits it too.
2. Section 4's janitor matches "the fallback pattern in 7", but section 7
   gives only the `hfsc-` prefix; state the full pattern (`hfsc-` plus
   `os.MkdirTemp`'s random suffix, nothing else).
3. A live instance removes its fallback directory at shutdown, but nothing
   says it removes `run/endpoint` first.
4. A secondary whose own `Store` fails to open has no rule; A24 covers the
   primary only.
5. A24 with a working `Store` and a failed broker: Tier-1 replacement from
   the `Store` is implied, not stated.
6. "Within 2 seconds of accept" and "started when a connection takes a slot"
   agree for HFSC only because it has no queue; say so.
7. P4's quotas are per `Store`, so N secondaries can hold N times the
   committed and staging quotas; no aggregate bound is stated.

**Amendment 2026-12-13: the go-sdk premise (owner statement).**

* Section 2 ("The root module's requirement on fleet"), row L8 and row P12
  said that S4, MagicTools' runtime migration, "removes go-sdk from the
  binary", and P12 decided a gate, `TestFleetRequirementOnlyWithoutGoSDK`,
  that fails while the root `go.mod` requires both fleet and go-sdk. That
  premise is false, and the gate could never pass: go-mcp-lib's root
  `go.mod:7` requires `github.com/modelcontextprotocol/go-sdk v1.8.0`, and
  `go list -deps ./mcp` in go-mcp-lib lists 10 go-sdk packages, because
  go-mcp-lib composes the SDK (read-only assessment of 2026-12-13, at
  go-mcp-lib `8df5892`). Requiring fleet keeps go-sdk in the root graph as
  `// indirect`.
* The owner, 2026-12-13, quoted: "hell no, we will not be removing mcp go-sdk
  from go-mcp-lib, it will continue to exist to provide the sdk with enhanced
  and expanded functionality and optimizations. removing the go-sdk from
  go-mcp-lib should never, ever have been in scope. infact,
  mcp-server-magictools will migrate from mcplib to go-mcp-lib to support its
  mcp protocol functionality as part of its own refactoring, and
  mcp-server-magictools will not import the go-sdk directly, rather, leverage
  go-mcp-lib."
* The premise becomes: **no direct go-sdk imports in MagicTools; go-sdk
  arrives through go-mcp-lib, which keeps it permanently.** The 2026-12-13
  ruling "Land with the SDK removal" keeps its effect under that reading: the
  root's requirement on fleet lands in the same change as S4, no go-sdk raise
  ships before S4, and no interim go-sdk binding is built.
* The gate is reworded to a check that can pass, and renamed
  `TestNoDirectGoSDKImports`: run `go list -deps -test` in the root module and
  in `fleet/`; for every listed package whose module is the root module or
  `github.com/maccavelli/mcp-server-magictools/fleet`, its `Imports`,
  `TestImports` and `XTestImports` name no path under
  `github.com/modelcontextprotocol/go-sdk`. go-sdk packages reached only
  through go-mcp-lib pass. Test data that is not a package (the legacy recall
  fixture's `.txt` files) is outside the check; 0048's row C7 puts that
  fixture to the owner. Plants: a scratch root package importing
  `go-sdk/mcp` fails; a scratch fleet test importing `go-sdk/jsonrpc` fails;
  the unchanged go-mcp-lib → go-sdk edge passes. Today 38 production and 54
  test files import go-sdk directly (0043-REPORT D2), so the check fails
  until S4; the record that decides S4 enables it in the same change.
* Annotated, not rewritten: section 2's paragraph (a dated note after it),
  rows L8 and P12 (a dated note in each, and P12's test name struck through
  and replaced).
* The move's own record pair now exists, `proposed`:
  [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
  and its PLAN. Section 15 and row P11 cite 0043-REPORT S1 "until the move's
  own MADR and PLAN are written"; from here they mean 0048. *Record pass 2,
  2026-12-15:* 0048's MADR is now `accepted` and its PLAN `implemented`;
  section 15 and row P11 say so.

**Amendment 2026-12-13 (record pass 2 of 0048): the gate's scope, and the
legacy fixture.**

* Build tags and platforms (missing-case review X2). A plain `go list -deps
  -test` skips files behind build constraints, and three test files that
  import go-sdk sit behind `//go:build magictoolstestseam`:
  `internal/handler/pipeline_session_store_test.go`,
  `internal/handler/execute_pipeline_contract_test.go` and
  `internal/handler/annotations_wire_test.go` (line 1 of each). The
  repository's custom tags are `magictoolstestseam`, `debuglive` and
  `launchdlive` (the last with `darwin`). `TestNoDirectGoSDKImports` therefore
  runs `go list -deps -test -tags magictoolstestseam,debuglive,launchdlive
  -json ./...` in the root module and in `fleet/`, once each under `GOOS`
  linux, darwin and windows, and also fails when a `//go:build` line in either
  module names a tag outside that set and the standard GOOS, GOARCH and `unix`
  names, so a new tag cannot hide an import. Added plants: a scratch
  `//go:build magictoolstestseam` root test importing `go-sdk/mcp` fails; a
  scratch `//go:build somenewtag` file fails.
* The fleet half from S1 (review X3). Phase PS and 0046 step 1 build inside
  `fleet/` before S4, and the HFSC source that PS copies imports go-sdk
  (`internal/util/hfsc/dispatch.go`). The fleet module's half of this check
  is therefore enforced from S1 by 0048's boundary case `no-direct-go-sdk`
  (0048 row B5), with the same tags and platforms; S4's record enables only
  the root half. Code copied into `fleet/` is rebased onto go-mcp-lib before it
  lands, or the case fails. *Record pass 2, 2026-12-15:* confirmed wired:
  `scripts/fleet_boundary_check.py:19,302-336`, run in CI's "Fleet boundary
  check" step; the fleet module imports no go-sdk package at `f7aa23c`. The
  three files named in the first bullet are a snapshot; if 0050-REPORT's
  removal lands first, two of them are deleted and the tag stays (row I4).
* The legacy recall fixture. The go-sdk amendment above said "0048's row C7
  puts that fixture to the owner". The owner ruled the work greenfield
  (2026-12-13, quoted in 0048 section 9): the fixture and its two tests are
  not carried into `fleet/`, so no file of the fleet module names go-sdk
  except as an `// indirect` requirement in `fleet/go.mod` and its
  `fleet/go.sum` lines.
* Annotated, not rewritten: row P12 and the go-sdk amendment above keep their
  text; this note governs where they differ.

**Amendment 2026-12-15: record pass 2 (owner request; post-move
re-grounding).**

This is this record's own second pass. The heading "record pass 2 of 0048"
above names 0048's pass, not this one; where this record says "record pass
2" without "of 0048", it means this amendment.

* **Trigger.** The owner's request and scope ruling of 2026-12-15, quoted in
  Context. The duckduckgo work is held (F8).
* **Grounding.** Re-read at this repository's `f7aa23c` and go-mcp-lib's
  `23c8bca`. Of 90 citations checked, 81 held, 2 moved
  (`fleet/diagnostics.RegisterTool`, `orchestrator.Owned`), 5 changed (the
  two revision labels, the move's status in 2 and 15, and 0048's status in
  the go-sdk amendment) and 2 are gone (go-mcp-lib's `fleet/go.mod:3` and its
  `fleet/` directory). Each is fixed in place, struck or annotated.
* **Changed, by section.** Context (the 2026-12-15 request); grounding (header,
  four cells, and the table "Grounding added in record pass 2"); 2 (where
  HFSC lives, the boundary check's share of L3, the build-tag rule, the
  fleet module's requirements, the `go` line, the root requirement); 9 and 10
  (relocated citations; what `hfscmcp` needs from go-mcp-lib); 14 (the
  `main.go` overlap, the Tier-1 gate and the second structured diversion,
  the tool count, the retired items, the trace prefix); 15 (prerequisites
  met, the state of the order, P0's checks, PS, P5, P6, duckduckgo held,
  other adopters); rows A1, A20, M12, L8 and P11 annotated; rows F1 to F8, U1
  to U7 and I1 to I5 added; Consequences; Confirmation; Relationships;
  follow-ups 4 and 6 closed.
* **Unchanged.** A.6 (construction, transcript, labels, flow, vectors V1 and
  V2) and section 7's handshake parameters, which 0046's A.9 extends; every
  owner ruling of 2026-12-11 and 2026-12-13; every decided row other than
  those annotated.

**Move impact, closed.** Each place where this record assumed the fleet
module still lived in go-mcp-lib, or named a path, tag, CI leg or order the
move changed:

| # | Assumption | Closed by |
| :--- | :--- | :--- |
| MI1 | Grounded at `95927a7` and go-mcp-lib `53010eb` | Frontmatter and grounding header name `f7aa23c` and `23c8bca`; follow-up 6 closed |
| MI2 | HFSC goes in `fleet/` "once the move is done"; no work in go-mcp-lib's `fleet` | 2, first paragraph struck and re-stated; row F1 |
| MI3 | go-mcp-lib's `fleet/go.mod:3` declares `go 1.27.5` | 2, "Go and JSON v2": this repository's `fleet/go.mod:3`, held by 0048 `fleet-go-line` |
| MI4 | `hfscmcp` needs a core tag newer than `v0.1.0` | Row F7 ~~(open)~~ (*record pass 3:* decided, `v0.2.0` before P5), with the facts in grounding and 10 |
| MI5 | go-winio "already a root-module dependency"; the dependency list read as the root's | 2, dependencies: `fleet/go.mod`'s own requirements, phase by phase; row F2 |
| MI6 | Root requirement "at a tag or through an in-repository `replace`, as the move's own record decides" | 2, root requirement; row F5 ~~(open)~~ (*record pass 3:* decided, root `replace` and tag gate) |
| MI7 | `v0.1.0` "which `fleet/v0.1.0` also names" | Grounding "Runtime helpers" cell: two `fleet/` tag lines, one per repository |
| MI8 | `orchestrator.Owned()`, `fleet/diagnostics.RegisterTool` | 9 and 10 cite `fleet/orchestrator/orchestrator.go:32` and `fleet/diagnostics/tool.go:87` |
| MI9 | 15 "Prerequisites": no record pair; P0 at "relocated paths" | 15 items 1 and 2 struck and annotated: satisfied by 0048; the relocated citations listed |
| MI10 | Order S1 to S5 as future | 15, "state of the order" |
| MI11 | PS copies HFSC source that imports go-sdk | PS row: nothing copied unchanged; 0048 B5 refuses it |
| MI12 | P6 adds a root `require`; who tags | Rows F5 and F6 |
| MI13 | duckduckgo will import `fleet/hfsc` | Row F8 (out of scope, held); 15's contract annotated |
| MI14 | duckduckgo 0018 F4, F5, F8, F10 need amending | 15 adds F12; row F8 leaves all of them to that repository |
| MI15 | L8's test `TestRootModuleFleetRequirement` | L8 re-pointed to 0048's B3 case as the S4 record amends it |
| MI16 | P11's `TestFleetModuleRelocated` | P11 re-pointed to 0048's `module-path` case |
| MI17 | Native qualification and race targets | Row F4; Confirmation annotated |
| MI18 | Relationships cite 0043 until the pair exists | Relationships cite 0048 |
| MI19 | Follow-up 4 | Closed: 0048 carries the 2026-12-13 direction |
| MI20 | The fleet half of `TestNoDirectGoSDKImports` from S1 | Confirmed wired; the go-sdk scope amendment annotated |

**Amendment 2026-12-15: record pass 3 (owner rulings; missing-case
review).**

Accepted by the owner on 2026-12-15 ("Accept all; draft PLANs
(Recommended)"). Its PLAN is to be written next; no code before the PLAN is
approved and the owner says `do phase N`.

* **Trigger.** The owner's rulings of 2026-12-15 on rows F5, F7, U3 and U6,
  on 0046's row J1, and on a missing-case review's items M1, M2 and M4, each
  quoted in Context. The review's items M5 and M6 are decided under standing
  rules; U5 under A24 and the 2026-12-11 request.
* **Changed.** Frontmatter `consulted`; Context (the rulings); section 2
  (the core tag, F5's mechanism, B3's amendment as the S4 change's job);
  section 10 (`v0.2.0`; the helpers used as written); section 14 (U5, U6,
  U3 and U8, the handler deletion, U1's alignment with 0046 Y9); section 15
  (prerequisites 3 to 5, the state of the order, phases P0, P5, P6, P8, and
  the note on K3 and K4); state table (preamble; F5, F7, U3, U5 and U6
  decided with their options struck; F6's test cell; L8 and P12 marked
  "verified by"; U1 aligned; U8 and K1 to K4 added); Consequences;
  Confirmation; Relationships; this outline.
* **Unchanged.** A.6 and section 7's handshake parameters; every owner
  ruling before 2026-12-15; every decided row other than those listed.
* **0048 follow-on, not made here.** The S4 change amends 0048's B3
  (`root-not-requiring-fleet`) into F5's rule and adds the release check
  (row F5). This record does not edit 0048.
* **0025.** Its MADR and PLAN carry a dated amendment (2026-12-15) for
  0046's J1 and this record's U8: Phases 12 and 13 superseded by 0046,
  Phase 7's HFSC half dropped. The amendment was re-approved by the owner
  on 2026-12-15 ("Accept all; draft PLANs (Recommended)").

**Follow-ups from record pass 3** (not folded; for the owner or the next
review):

* P3-1 — U5's option (a) leaves a squeeze-bypassed or presentation-owned
  tool's oversize *text* block on today's handling, centre-truncation, which
  sits uneasily with the 2026-12-11 request ("any large content … provided by
  a standard resource link"). Whether those blocks also become links is not
  ruled.
* P3-2 (closed in record pass 3: `XDG_RUNTIME_DIR` and `ipc.AuthFilePath` added to K3) — K3's list of variables comes from the review. `ipc.AuthFilePath`
  also reads `XDG_RUNTIME_DIR` first (`internal/ipc/ipc.go:28-39`), and the
  service writes the auth file after binding (`main.go:640` at 0049's
  grounding); a test that writes it may need `XDG_RUNTIME_DIR` set as well.

**Amendment 2026-12-15: record pass 4 (owner rulings on the PLAN review and
on go-mcp-lib 0024; the standing-rule fix to K3).**

The status stays `accepted`. Record pass 4 records the owner's rulings of
2026-12-15 and one fix under a standing rule; it reopens no row.

* **Trigger.** A review of this record's draft PLAN raised items G1 to G3,
  and go-mcp-lib's
  `docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md`
  took rulings O2 and O3, on which P5 depends. Each is quoted in Context.
* **Owner rulings, 2026-12-15, as rows.** G1, "Name x/text (Recommended)";
  G2, "Defer to its own pair (Recommended)", with G6 out of scope; G4,
  go-mcp-lib 0024 O2, "Lift the bound"; G5, go-mcp-lib 0024 O3, "Add
  mcp.ResourceError(uri) (Recommended)". Gate R is unchanged: 0024 accepted,
  `v0.2.0` tagged and pushed, before P5.
* **Standing-rule fix.** G3: K3 adds `LOCALAPPDATA`, `TMP` and `TEMP`, set
  on every OS, ~~eight variables in all with the pipe override~~ *(record
  pass 4, standing rule, follow-up P4-1 closed: `USERPROFILE` is added too,
  ~~nine variables in all with the pipe override~~)* *(record pass 4,
  2026-12-15, second set: `APPDATA`, `XDG_CONFIG_HOME` and the
  `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_DB_PATH` and
  `MCP_MAGIC_TOOLS_CONFIG` overrides are added too, fourteen variables in
  all with the pipe override; the gate lists seven functions and nine
  helpers)*, under this
  repository's `CLAUDE.md` ("A built binary beside the live service") and
  0010. 0046's and 0047's K3 rows carry the same change, each as its own
  record pass 4.
* **Second set, 2026-12-15 (record pass 4).** Section 10's budgets: the
  reader's frame and `EventBytes` raised on both peers (0024 V47), where
  `FrameBytes` comes from (MagicTools configures it; no getter), sub-servers
  on 0024's new Stdio constructor (V53), over-frame failures (V54), and the
  stop rule not firing on 0024's O5 (a) or O6 (a); prerequisite 6
  annotated; the text-escaping scan counting `<`, `>`, `&`, U+2028 and
  U+2029 at 6 bytes (rows M2, M6); G4's test moved off `transport.InMemory`
  (V52); row G7 added; K3 and G3 at fourteen variables, seven functions and
  nine helpers, with the `APPDATA` plant and the wording fixes ("the three
  are added" is four; "the first five" named); section 15's K3 note,
  Consequences, Confirmation and Context annotated. 0046's and 0047's K3
  rows match, and their phase outlines' "beside 0044's P7" is annotated.
* **Changed.** Frontmatter `consulted`; Context (the rulings); section 2
  (`x/text` in the dependency list and F2's paragraph); section 8 (`stat`
  and `route` rows); section 9 (read authorization); section 10 (the
  budgets' dependency on 0024 O2, the `-32602` row, what `hfscmcp` needs);
  section 15 (prerequisite 5 annotated, prerequisites 6 and 7 added, the
  P7 row struck, P8 annotated); the state table (preamble; rows X10, A6,
  A12, M2, M3, M5, M7, M8, M9, F2, F7, L3, P3 and K3 annotated; rows G1 to
  G6 added); Consequences; Confirmation; Relationships; A.1's display name;
  A.3's `RouteParams`; A.4's resource error `data`; the phase outline and
  the combined order.
* **Unchanged.** A.6 and section 7's handshake parameters; every owner
  ruling before this pass; every decided row other than those listed.

**Follow-up from record pass 4** (not folded; for the owner or the next
review):

* P4-1 — On Windows, `os.UserHomeDir` reads `USERPROFILE`, not `HOME`
  (`go doc os.UserHomeDir`, go1.27.5), and `os.TempDir` falls back to
  `USERPROFILE` when `TMP` and `TEMP` are empty. With K3's ~~eight~~ variables
  as they stood then set, `config.DefaultCacheDir` and `DefaultRoot` never reach it; a test
  that clears `LOCALAPPDATA` to drive the fallback chain (row S3's
  `TestRootFallbackChain`) would reach the live user's `%USERPROFILE%\.cache`.
  ~~Whether K3 also sets `USERPROFILE` is not decided here.~~ **Closed**
  (record pass 4, standing rule: this repository's `CLAUDE.md`, "A built
  binary beside the live service", and
  [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md)):
  K3 sets `USERPROFILE` on every OS ~~, nine variables in all with the pipe
  override~~; K3 now lists fourteen variables (record pass 4, 2026-12-15). Its plant: a scratch test that sets every variable except
  `USERPROFILE` fails the gate. *(Record pass 4, 2026-12-15, second set:
  fourteen variables in all; see K3.)*
* P4-2 (record pass 4, 2026-12-15, second set) — existing tests that K3's
  gate will meet when P6 builds it: `internal/config/paths_test.go:45` sets
  `MCP_MAGIC_TOOLS_CONFIG` to `""` to exercise the default directory;
  `internal/config/main_test.go:26-72` isolates its package through
  `TestMain` with `os.Setenv` of `MCP_MAGIC_TOOLS_CONFIG_DIR` only, so its
  tests that call a function or helper on K3's list (`config_test.go`,
  `paths_test.go`, `registry_load_test.go`, `store_test.go` there) do not
  set the fourteen per test function.
  ~~Whether the gate accepts an explicit empty override in a precedence test
  (which resolves inside `t.TempDir()` once the other variables point
  there) or such tests are rewritten is not decided here; P6 meets it, and
  it goes to the owner before P6.~~ **Closed** (owner ruling, 2026-12-15,
  "Allow explicit empty override (Recommended)"): the gate accepts an
  `MCP_MAGIC_TOOLS_CONFIG`, `MCP_MAGIC_TOOLS_CONFIG_DIR` or
  `MCP_MAGIC_TOOLS_DB_PATH` set to `""` only when every OS variable of K3 is
  set to `t.TempDir()` values in the same test; existing tests such as
  `internal/config/paths_test.go:45` stay as they are. K3 and G3 carry the
  rule and its plant (an override `""` with `APPDATA` unset fails the gate).

**Acceptance of record pass 4 and its PLAN, 2026-12-15.** The owner
accepted pass 4 and its PLAN: "Accept both (Recommended)". This record's
status stays `accepted`; the PLAN's status is `accepted`.

**Amendment 2026-12-15: record pass 5 (owner ruling on the PLAN's P0
finding 1).**

The status stays `accepted`. Record pass 5 records one owner ruling as a
decided row; it reopens no row.

* **Trigger.** The PLAN's Phase P0, pass 1 (2026-12-15), finding 1:
  go-mcp-lib's `Observation`, `Authorize` and `Admission` layers run before
  the tool handler and see the grant in request `_meta`; only one
  `Observation` layer is allowed (`mcp/middleware.go:144,154` at `v0.1.0`).
* **Owner ruling, 2026-12-15, as a row.** G8, "Ask go-mcp-lib for a hook":
  `hfscmcp` strips the grant from every layer's view through go-mcp-lib's
  pre-observation hook record (being drafted in go-mcp-lib; its file name is
  not fixed), and the tool's delivery path still receives it (A1).
* **Changed.** Frontmatter `consulted`; Context (the ruling); section 10
  ("What `hfscmcp` needs from go-mcp-lib"); section 15 (prerequisite 8
  added; the P5 row annotated); the state table (preamble; rows A1 and A20
  annotated; row G8 added); the phase outline's item 4.
* **Gate R.** The PLAN's Gate R is extended: P5 also waits for go-mcp-lib's
  pre-observation hook record to be accepted and its release tagged and
  pushed. Whether that release is `v0.2.0` or later is that record's open
  question. The PLAN carries the matching amendment, which waits for the
  owner's re-approval.
* **Unchanged.** A.6 and section 7's handshake parameters; every owner
  ruling before this pass; every decided row other than those listed.

*Record pass 5, second set (2026-12-15).* go-mcp-lib's record for the hook
is now named, `docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md`
(in go-mcp-lib), and the owner ruled its rows H02 ("Declarative RedactMeta
(Recommended)"), H26 ("Fold into v0.2.0 (Recommended)") and H12 ("Broker
scrubs by value (Recommended)") on 2026-12-15.

* **Changed.** Frontmatter `consulted`; Context (the three rulings); section
  9 (the child's grant through `RedactMeta` and `RedactedMeta`; the scrub by
  value); section 10's pass-5 note; section 13 (the key-based redaction's
  reach); section 15 (prerequisite 8 named and its fallback; the P5 and P6
  rows annotated); the state table (preamble; G8 rewritten; G9 added; A1, A5
  and A20 annotated); Confirmation; the phase outline's item 4.
* **G8.** `hfscmcp` registers the grant key with `RedactMeta` and the
  delivery path reads it with `RedactedMeta`, not from a context value of
  its own. The grant is the object `{grantId, secret, expiresAt}` (A.3,
  A.1), not a token string; go-mcp-lib's `_meta` projection sorts its
  members and drops whitespace, and the values arrive byte for byte. Gate R:
  P5 waits for go-mcp-lib `v0.2.0`, carrying 0024 and 0025, tagged and
  pushed; under H26's fallback G8 needs `v0.3.0`. A20's wrapper plant no
  longer applies; A20 points at G8.
* **G9.** The broker removes the call's `secret` and `grantId` by value from
  child error frames and error texts before logging or relaying them; A5's
  test gains the go-sdk decode-failure case. Revocation on a JSON-RPC error
  (section 9) limits the damage and is not the fix.
* **Reported, not edited here.** go-mcp-lib's 0025 MADR, in its H12 option
  (a) and its More Information, "Facts for magictools' 0044" (its lines
  231-236 and 340-345 as read on 2026-12-15), describes the grant as an
  ASCII JSON string and says this record's frame-tap redaction covers
  go-sdk's invalid-params reply under H12 (a). Neither holds: the grant is an object (G8), and the key-based
  redaction does not reach a value inside an error text (G9). This
  repository does not edit go-mcp-lib (0043 D7 item 10); the coordinator
  carries it there.
* **Unchanged.** A.6 and section 7's handshake parameters; every owner
  ruling before this pass; every decided row other than those listed.

**Acceptance of record pass 5, 2026-12-15.** The owner accepted record pass
5 with both of its sets and the PLAN's amendment: "Accept all, commit
(Recommended)", subject to the coordinator's final delta check. This
record's status stays `accepted`.

**Amendment 2026-12-18: record pass 7 (owner rulings on Phase PS's
deviations).**

The status stays `accepted`. Record pass 7 records the owner's rulings of
2026-12-18 on the PLAN's Phase PS (passes 1 and 2) and fixes stale pass-6
lines; it reopens no row.

* **Trigger.** Phase PS, passes 1 and 2 (2026-12-18), stopped short of its
  exit with three deviations in the PLAN's execution record: the fuzz time
  (deviation 2), `Listen` refusing a non-zero admission queue (deviation 3),
  and L6's plant not being the mapped one. Deviation 3 collides with 0046's
  CS2, which needs a queue of 64 (0046 Q14, A19) and may not edit
  `fleet/internal/`.
* **Owner rulings, 2026-12-18, verbatim.** Fuzz: "On the Linux machine"
  (PLAN only; no row changes). Queue: "Implement the queue in PS now
  (Recommended)": row G10. L6: "Write the plant as mapped (Recommended)":
  row L6 annotated. Commits: "Records first, PS code when PS passes
  (Recommended)" (PLAN only).
* **Changed.** Frontmatter `date` and `consulted`; section 7 ("Pre-auth
  admission"); section 15 (the PS row; prerequisite 5's and the state of
  the order's pass-6 notes, now stale); the state table (preamble; G10
  added; W7, P9 and L6 annotated; L8's "not yet written" annotated);
  Confirmation; More Information's pass-6 note; the phase outline's item 2.
* **Stale lines fixed.** Pass 6 said `mcp.ResourceError` was absent and
  that 0024 had not been built past Phase 0. At go-mcp-lib's `main`
  `ee7a367` (equal to `origin/main`, in no tag), `mcp.ResourceError` exists
  (`mcp/resource_error.go:24`) and 0024's Phase 3 has not exited. Gate R is
  unchanged: P5 still waits for `v0.2.0` tagged and pushed, carrying 0024
  and 0025, and `RedactMeta` is still absent.
* **Unchanged.** A.6 and HFSC's admission values (8 slots, evict the oldest,
  queue 0); 0046's CSSA values; every owner ruling before this pass; every
  decided row other than those listed.

**Amendment 2026-12-19: record pass 8 (go-winio v0.6.4 in both modules).**

The status stays `accepted`. Record pass 8 records the owner's rulings of
2026-12-19 on the PLAN's Phase PS pass 7 deviation 1 and on pass 8's first
attempt; it reopens no row.

* **Trigger.** Phase PS pass 7 (2026-12-19) saw fleet's `Listener.Close`
  hang once on the Windows laptop inside go-winio v0.6.2. A read-only
  diagnostic the same day traced it to go-winio dropping an unmapped
  `ERROR_OPERATION_ABORTED` in the close branch (`pipe.go:447-453`), fixed
  upstream by 7e8af9b, first tagged v0.6.3 and kept in v0.6.4. Pass 8's
  first attempt found that go-winio v0.6.4 raises fleet's `x/sync`, and
  that the root serves the same listener directly.
* **Owner rulings, 2026-12-19, verbatim.** go-winio: "fleet to v0.6.4 now;
  root separately (Recommended)", superseded by "actually do both, tag
  v0.6.4 in both the root and /fleet": rows G11 and G12. x/sync: "Match
  root at v0.25.0": row G13. Root coverage: "Root test on a test pipe
  name" (the option: "Add a root test that builds the listener on a
  test-only pipe name through a small seam in ListenPrimary. Cost: a
  production seam added under 0044, ahead of 0049."): row G12.
* **Changed.** Frontmatter `date` and `consulted`; section 2 (a dated note:
  go-winio `v0.6.4` in both modules, fleet's `x/sync` at `v0.25.0`, and
  "`x/sync` in P1" now meaning "made direct"); the state table (preamble;
  G11, G12 and G13 added).
* **Unchanged.** Every decided row other than those added; the grounding
  table's go-winio facts, read at v0.6.2 and still true at v0.6.4
  (`FILE_PIPE_REJECT_REMOTE_CLIENTS` at `pipe.go:374`, `FILE_CREATE` at
  `:382`); K3, whose gate the root test does not reach; 0049's decisions,
  which the seam serves without changing.

**Amendment 2026-12-20: record pass 9 (Phase P1 pass 1 findings: L5, plants by host, x/text's module graph).**

The status stays `accepted`. Record pass 9 records the owner's rulings of 2026-12-20 on the PLAN's Phase P1 pass 1
deviations; it reopens no other row.

* **Trigger.** P1 pass 1 (2026-12-20): `TestWindowsNative` failed on the Windows laptop because a delete of an object
  whose lease handle is open succeeds (evidence in row L5); no one host runs every P1 test; `x/text v0.44.0` moves two
  module-graph versions.
* **Owner rulings, 2026-12-20, verbatim.** L5: "Amend L5 to Windows' real behaviour (Recommended)". Plants by host:
  "Per-case goos key in plant.py (Recommended)", the option being "Add an optional per-case `goos` key to
  scripts/plant.py, with its own test (a script change outside P1's file list), and require the union across hosts to
  be caught. Reusable for every later phase." x/text's graph: "Accept with a dated note (Recommended)".
* **Changed.** Frontmatter `date`; the state table (row L5 amended, strike-through kept; notes on rows G1 and F2).
  `scripts/plant.py` gains an optional per-case `goos` key and a `--union` check of several hosts' runs; each phase
  with host-limited tests uses them.
* **Unchanged.** Every other row; section 4's `os.Root` requirement; R2 (a live lease runs to its end).

**Amendment 2026-12-20: record pass 10 (Phase P1 code review: the sweep race, single-flight, source ownership).**

The status stays `accepted`. Record pass 10 records the owner's rulings of 2026-12-20 on the Phase P1 code review; it
reopens no other row.

* **Trigger.** The P1 code review (2026-12-20) said FIX REQUIRED and proved both blockers with scratch tests: a sweep
  removing an object can race a deduplicated commit of the same digest (the committed object is lost, the removed
  record's charge leaks, and one ordering panics in `finishCommit`); single-flight keeps a call bound to a cancelled
  context, so a never-cancelled waiter gets `context canceled` (row N5's failure). Its findings also named a shared
  transfer reading the first waiter's reader after that waiter returned (I3), the janitor deleting a starting instance
  (LOCK created before it is locked), and minors: section 12's deadline wording, publication record writes outside the
  lock, a non-retryable delete error dropping the index entry and charge, the PLAN's L5 map row, and `plant.py`
  accepting duplicate case names.
* **Owner rulings, 2026-12-20, verbatim.** "Fix pass 3 (Recommended)", the option being "One fresh builder fixes both
  blockers (removeObject only deletes the record it marked, reserveCommit returns busy while removing; DoChan keyed per
  flight), the janitor race, and the minors (PLAN L5 map row, the deadline wording, record writes under the lock, the
  EACCES quota leak, plant.py duplicate names), each with a test and a plant, then a delta review and the P1 commit."
  I3: "Source factory with a SourceKey (Recommended)", the option being "Ingest with a SourceKey takes a function that
  opens the source, so the flight owns the reader it reads. No hidden lifetime rule for callers; a section 3 amendment
  and an API change before P2."
* **Changed.** Frontmatter `consulted`; section 3 (`Ingester.IngestFrom`, the `Source` type, `Ingest` refusing a
  `SourceKey`, a dated amendment); section 12 (the shared transfer's deadline is the class deadline from the flight's
  start, struck text kept: the record is amended to match the code; each flight has its own key; the flight owns its
  source); the state table (rows S15, S16, R8, R9, N7 and N8 added; notes on N5); Appendix A.2 (`SourceKey` note, `Source`
  row); the disposition table's source-ownership row.
* **Unchanged.** Every other row; T15 (`Ingest` never closes its reader; `ContextReader` remains the cancellation
  mechanism for a caller's own reader); R2; section 4's layout, except that a new instance's lock file briefly exists
  as `LOCK.new` before its rename (S16).
* ~~**Open for the owner before P5 or P6** (the review's follow-up (a), recorded in the PLAN): section 4's statements on
  `process` durability contradict each other.~~ Closed by record pass 11 below.

**Amendment 2026-12-20: record pass 11 (the meaning of `process` durability).**

The status stays `accepted`. Record pass 11 records the owner's ruling of 2026-12-20 on the P1 review's follow-up (a);
it reopens no other row.

* **Trigger.** Section 4 said both that a `process`-class committed object "survives a process restart" and that
  in-progress uploads do not survive a restart, that recovery only completes or rolls back (S7), and, by row S4, that
  each process gets its own instance directory. The first statement could not hold.
* **Owner ruling, 2026-12-20, verbatim.** "Redefine `process` honestly (Recommended)". Meaning: `process` durability
  means stored under the cache root, out of reach of OS temp cleaners, and lasting as long as the issuing process (up
  to the TTL). It promises nothing across a restart; recovery at start-up only cleans up after a crash.
* **Changed.** Section 4's **Durability** paragraph (old text struck, new text added) and a note on its Recovery list;
  rows S3 and S7 (annotated, outcomes and tests unchanged); row S17 added (decided); Appendix A.2's `Durability` row.
  The row counts in the table's preamble were last written in record pass 8 and are not recounted here.
* **Tests.** No P1 test changes: `TestRootFallbackChain` pins the labels to the root class and `TestRecoveryAtEachCommitStep`
  asserts tree state; no P1 test asserts survival across a restart. New work, not done here: S17's
  `TestDurabilityDocumentedMeaning` (P5 with `hfscmcp`, or a follow-up beside P2), P6's check of the tool descriptions
  and dashboard text, and the `fleet/hfsc/types.go:36` doc comment ("what survives") reworded when next touched.
* **Unchanged.** Every other row; the API, the wire format and the `Durability` values; "Power-loss behaviour is not
  claimed until P8".

**Amendment 2026-12-22: record pass 12 (the follow-ups Phase P3 must decide).**

The status stays `accepted`. Record pass 12 records the owner's rulings of 2026-12-22 on the three follow-ups the PLAN
gave Phase P3 to decide (from the P2 code review, 2026-12-20); it reopens no other row.

* **Trigger.** The PLAN's Phase P3, "Follow-ups P3 must decide": (e) the engine's invalid-argument refusals wrap an
  unexported sentinel the broker cannot match; `wire.Decode` merges into a reused struct; a read at the end of an
  object returns 0 bytes while the wire refuses a `ReadResult` `length` below 1. Re-grounded at `c43562c`:
  `fleet/hfsc/name.go:14`, `fleet/hfsc/wire/decode.go:39`, `fleet/hfsc/wire/validate.go:230` and `:369` hold.
* **Owner rulings, 2026-12-22, verbatim.** "Export ErrInvalid (Recommended)"; "Decode zeroes the target
  (Recommended)"; "Allow 0 only with eof (Recommended)". With them, the owner's "do phase P3".
* **Changed.** Frontmatter `date` and `consulted`; section 3 (`ErrInvalid` among the sentinels, a dated note); section
  8's Parsing list (`Decode` replaces its target); Appendix A.3's `ReadResult` row (`eof`); the state table (rows G15,
  G16 and G17 added, decided).
* **Unchanged.** Every other row; the catalog of section 8 (`ErrInvalid` has no catalog code); `WriteParams.length`
  and `ReadParams.length` (at least 1).

**Amendment 2026-12-22: record pass 13 (Phase P3's four open cases).**

The status stays `accepted`. Record pass 13 records the owner's rulings of 2026-12-22 on the four open cases at which
the PLAN's Phase P3 pass 1 stopped, before `broker` and `remote` were written; it reopens no other row.

* **Trigger.** Re-grounded at `4893ba3` with pass 1's working tree: the instance directory is the unexported
  `instDir` (`fleet/hfsc/store.go:63,316`) while `ipc.Listen` joins `Config.Dir` with `run`
  (`fleet/internal/ipc/listen_unix.go:52`); the engine's staging file is opened `O_WRONLY` (`fleet/hfsc/upload.go:185`)
  and its reservation is internal (`:181`); no method or abort reason reports an unusable spool path; and
  `frame.Codec.Read` allocates right after its ceiling check (`fleet/internal/frame/frame.go:93`).
* **Owner rulings, 2026-12-22, verbatim.** "Export Store.RunDir() (Recommended)"; "Engine spool API (Recommended)";
  "Abort, then begin again (Recommended)"; "Configurable, no default".
* **Changed.** Frontmatter `consulted`; section 3 (`RunDir`, `CreateSpool` and `Spool`, a dated note); section 6's
  fallback sentence; section 7's lifecycle (where `ListenAndServe` binds), its `jsonrpc` framing (`FrameMemory`) and
  its spool profile (the engine API); row T13 annotated; rows G18 to G21 added, decided. G21's cell carries the risk the
  ruling accepts (aggregate frame memory unbounded until P8) and one builder's call for the owner to confirm: what a
  frame that does not fit the reservation gets.
* **Unchanged.** Every other row; the wire format (no member, method or abort reason is added); section 4's
  confinement (the spool file is created and read inside the instance's `os.Root`).

**Amendment 2026-12-22: record pass 15 (Phase P3 pass 3's two results, and a P1 amendment).**

The status stays `accepted`. Record pass 15 records the owner's rulings of 2026-12-22 on the two results at which the
PLAN's Phase P3 pass 3 stopped, and on the untested behaviours of rows G22 to G25; it reopens no other row.

* **Trigger.** Pass 3 drafted the pinning tests the record pass 14 rows lacked and found (1) G23's confirmed call,
  "the host passes the overrides it gave the Store", did not match the code: `broker.New` took a non-nil
  `Options.Policies` as the whole set (`fleet/hfsc/broker/server.go:83-92`), while `hfsc.Options.Policies` are
  overrides `mergePolicies` lays over the defaults (`fleet/hfsc/policy.go:61`); a Store and a broker given one image
  override refused `Mint` for `ClassText`. (2) Row S6 fails under concurrency, in P1's code: `place` links the object
  and then writes `.parts` (`fleet/hfsc/upload.go:720-746`, P3's working tree), and a second committer's `sameObject`
  (`:757-771`) reads `.parts` before it exists; one of two concurrent commits of the same bytes failed
  `integrity_failure` in 20 of 20 rounds on the engine and 10 of 10 through `broker` and `remote`.
* **Owner rulings, 2026-12-22, verbatim.** "Pass 3: add the tests (Recommended)"; "Broker reads the Store's policies
  (Recommended)"; "Fix in the engine (Recommended)".
* **Changed.** Frontmatter `consulted`; section 3 (`(*Store).Policies()`, a dated note); row G23's outcome
  (`broker.Options.Policies` struck; the broker reads the Store's merged set); rows G22 to G25's test cells (the
  pinning tests and plants); row S6 annotated; row S18 added, decided.
* **P1 amendment (2026-12-22).** S18's fix is in P1's engine code (`fleet/hfsc/upload.go` `place`, and
  `fleet/hfsc/store.go` for the per-digest lock and its two test seams). P1's rows gain S18; its outcome is S6's
  ("one object file, two publications") for commits made at once. The choice between writing `.parts` before the link
  and serializing `place` per digest, and why serializing, is in S18's cell.
* **Unchanged.** Every other row; the wire format; section 4's commit protocol and its on-disk states (step 4's
  order is kept; only its concurrency changes); `hfsc.Options.Policies` (still overrides).

**Amendment 2026-12-22: record pass 16 (the P3 code review's findings).**

The status stays `accepted`. Record pass 16 records the owner's rulings of 2026-12-22 on the full code review of the
PLAN's Phase P3 passes 1 to 4, which returned FIX REQUIRED; it reopens no other row.

* **Trigger.** The review's scratch probes showed three bugs against decided rows: a spool upload of unknown size is
  not charged against the grant's `MaxBytes` (A4; `fleet/hfsc/broker/methods.go:210,218,366-367`); a `remote` upload
  that fails locally never sends `hfsc.abort`, so the broker keeps its reservation, slot and key
  (`fleet/hfsc/remote/upload.go:104-115,236,270`); the broker never re-arms its read deadline after authentication, so
  a peer stalled mid-body holds frame memory (section 7's no-progress bound; `fleet/hfsc/broker/conn.go:95,198-202`).
  And two minor ones: a Windows spool file a producer still holds stays in `staging/`, uncounted
  (`fleet/hfsc/spool.go:77-84`); the spool copy ignores its context under the grant's mutex
  (`fleet/hfsc/spool.go:125-145`, `fleet/hfsc/broker/methods.go:366`). Two open questions: T3's Windows leg had no
  plant, and `Status` did not reconnect when the broker had closed the session (`fleet/hfsc/remote/client.go:264-285`).
* **Owner rulings, 2026-12-22, verbatim.** "Pass 5: all five (Recommended)"; "Windows plant + reconnect
  (Recommended)".
* **Changed.** Frontmatter `consulted`; section 3 (a dated note on `Spool.Commit`'s context and a kept spool file);
  section 7 (dated notes on Windows spool deletion and on the no-progress bound); rows G26 to G31 added, decided; rows
  A4, T3 and T9 annotated. Two choices the rulings left to the builder are made in their rows, with the reason: G29
  counts a held spool file and retries its remove at each sweep, and G30 makes the copy honour its context rather than
  copying outside the grant's mutex.
* **Unchanged.** Every other row; the wire format (no member, method, code or abort reason is added); section 4's
  commit protocol and confinement.

**Amendment 2026-12-22: record pass 17 (the pass 5 delta review's findings).**

The status stays `accepted`. Record pass 17 records the owner's ruling of 2026-12-22 on the delta review of the PLAN's
Phase P3 pass 5, which returned FIX REQUIRED; it reopens no other row.

* **Trigger.** Pass 5's G30 fix passes the session's context through all of `Spool.Commit`
  (`fleet/hfsc/broker/methods.go:383`). When the session ends after the copy, the engine commits and returns
  `ErrUncertain` (T17), and the broker's error branch (`:394-399`) drops the allocation as an abort
  (`fleet/hfsc/broker/grant.go:201-210`): the charge refunded, the key freed, the publication not the grant's. The
  review's probe committed 2,000 bytes under a 1,000-byte grant, and `status` of the first key answered `unavailable`.
  A minor finding with it: `Client.reconnect` can replace a session another caller has just restored
  (`fleet/hfsc/remote/client.go:300-307`).
* **Owner ruling, 2026-12-22, verbatim.** "Pass 6: fix it (Recommended)".
* **Changed.** Frontmatter `consulted`; rows G32 and G33 added, decided; rows T17 and G30 annotated. How the `commit`
  call answers its client is taken from T17's text and stated in G32.
* **Unchanged.** Every other row; the wire format; section 4's commit protocol; the engine (no `hfsc` code changes).

**Amendment 2026-12-22: record pass 18 (one handshake contract for HFSC and CSSA).**

The status stays `accepted`. Record pass 18 records the owner's rulings of 2026-12-22 on 0046's CS2 part (a) pass 1,
which stopped at its step 1. It reopens no row.

* **Trigger.** `fleet/internal/handshake` as PS built it (unchanged from `83b75e4` to `c5d832d`) cannot run 0046's
  Appendix A.9. A.9 put its three members between the hello's and the result's. `Transcript` appends
  `Protocol.Extend` after `serverNonce` (`transcript.go:90-96`). The client checks profiles by subset
  (`client.go:40`). `Machine.onHello` decodes HFSC's `Hello` and closes on unknown members (`machine.go:111-117`).
  `Usable` sees no hello or profile (`types.go:61`). `selectOffer` intersects (`machine.go:285-297`). There is no
  pre-lookup step. The auth result has no protocol member (`machine.go:267-270`). Evidence:
  [0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md),
  "Phase CS2, part (a), pass 1".
* **Owner rulings, 2026-12-22, verbatim.** "CS2 extends it additively (Recommended)": CS2 extends
  `fleet/internal/handshake` additively, and HFSC's V1, V2 and tests stay unchanged. Then, asked "for the handshake,
  why are we not using a schema and contract shared by both cssa and hfsc for that compatibility?": "One contract;
  CSSA's A.9 conforms (Recommended)". The contract keeps HFSC's transcript order, so V1 and V2 do not change, and A.9
  moves its members to the shared extension point and recomputes C1 to C3.
* **Changed.** Frontmatter `consulted`. Appendix A.6.1 added as the contract's one home; 0046 cites it and does not
  restate it. Section 7's handshake bullet and row P9 annotated. Rows G34 to G42 added, decided. **PS amendment
  (2026-12-22):** PS's `fleet/internal/handshake` gains A.6.1's additions. 0046's CS2 builds them under this record's
  rows and 0044's review, in the files A.6.1 lists. HFSC's tests run unchanged.
* **Verified for this pass (scratch copies, never the tree).** A Python 3.12 standard-library script reproduced V1
  (`len(T)` 297, TH, both proofs) and V2 from A.6's text, equal to the committed values. A scratch Go test in a copy
  of `fleet/` from `git archive c5d832d` derived V1 and V2 through the committed `Transcript`, `MAC`, `TH` and
  `AttachProof`, and its T and values matched the script byte for byte. The A.6.1 list of HFSC's tests passed at
  `c5d832d`. Both protocols' committed handshake schemas passed the 24 conformance checks; four planted
  non-conformances each failed.
* **Unchanged.** A.6 and its vectors; the wire format; every HFSC setting, reply and test; every other row.

**Amendment 2026-12-22: record pass 19 (the pass 6 delta review's open question).**

The status stays `accepted`. Record pass 19 records the owner's ruling of 2026-12-22 on one open question from the
delta review of the PLAN's Phase P3 pass 6, which passed; it reopens no other row.

* **Trigger.** G32's fallback (`fleet/hfsc/broker/methods.go:401-405` at `7055a84`) keeps an allocation `receiving`,
  charge and key held, when `Store.Status` says not committed or fails after an `ErrUncertain` spool commit. At the
  class deadline `expiredLocked` (`:261-264`) dropped and refunded it without asking the engine again. The review
  showed the branch cannot be reached today: `Spool.Commit` returns `ErrUncertain` only after the engine's commit
  succeeded (`fleet/hfsc/spool.go`).
* **Owner ruling, 2026-12-22, verbatim.** "Re-check at expiry".
* **Changed.** Frontmatter `consulted`; row G43 added, decided; rows G32 and T17 annotated; the state table's dated
  note. What the broker does when the engine cannot answer at the re-check is the builder's call, taken from T17 and
  G32 and stated in G43: keep, never refund.
* **Unchanged.** Every other row; the wire format; the engine (no `hfsc` code changes); a commit that is resolved at
  the commit itself.

**Amendment 2026-12-22: record pass 20 (the pass 7 delta review's critical finding, against row G43).**

The status stays `accepted`. Record pass 20 amends row G43 and, through it, applies row T7 to the case G43 created; it
reopens no other row.

* **Trigger.** The delta review of the PLAN's Phase P3 pass 7 found, in pass 7's own code, that `commit`
  (`fleet/hfsc/broker/methods.go:384-392`) compared a retry with the retained declaration (T7) before it ran
  `expiredLocked`. When the expiry re-check (G43) is what commits the allocation, `expiredLocked` returns nil and the
  call fell through to `Spool.Commit`, which returns the receipt whatever was declared (`fleet/hfsc/spool.go:138-139`).
  Two failures followed, past the deadline with the engine answering committed: (a) the same size with another digest got
  a receipt instead of `operation_conflict`, and `a.commit` was overwritten; (b) size 1,001 raised the charge past the
  grant's ceiling and `dropLocked` ran on the committed allocation, answering `too_large`, refunding its charge and
  freeing its key, so the next `status` answered `unavailable`, the loss G43 exists to prevent.
* **Owner ruling, 2026-12-22, verbatim.** "Pass 8: fix and commit (Recommended)".
* **Decided (the builder's call, from the text).** Section 8's `hfsc.commit` row says "A retry returns the retained
  receipt; a different declaration is a conflict" (2006 `operation_conflict`), with T7 deciding the same-receipt retry
  and no carve-out for the size or for how the allocation came to be committed. (Quotation corrected 2026-12-22 after
  the pass 8 delta check: an earlier draft quoted a code comment as T7.) The T7 comparison moves after the expiry
  check: `expiredLocked` returns nil for a non-`receiving` allocation, so a retry that finds the allocation committed
  already is unchanged, and one that finds it committed by the re-check is now compared too. The alternative, a second
  comparison after the check, would leave the first one dead code for the same states.
* **Changed.** Row G43's outcome and test cells (dated notes); this amendment.
* **Unchanged.** Every other row; the wire format; the engine; T7's outcomes.

**Amendment 2026-12-22: record pass 21 (the independent review of the shared handshake contract).**

The status stays `accepted`. Record pass 21 records the owner's ruling on the review that 0046's row A27 asked for; it
reopens no row.

* **Trigger.** 0046's record pass 22 moved CSSA's members to A.6.1's extension point and left row A27 open: whether
  the moved transcript needed a review of its own. An independent review, from the record text alone, re-derived the 29
  recorded values of V1, V2, and C1 to C3 old and new, and each matched; a 30th computation, V2 with `TH₁` in hex, did
  not, which shows that `LP(TH₁)` takes the raw digest. It rebuilt 200,000 random transcripts exactly, and
  found the HFSC and CSSA proofs not replayable across protocols (`<scratch>/a27-review/rederive.out`,
  `injectivity.out`, each "FAILURES: none"). It found seven missing cases in the hooks and the decoders, and its
  `encoding/json/v2` probe showed `null` decoded as an absent member (`probe.out`, line 1).
* **Owner ruling, 2026-12-22, verbatim.** "Accept all seven (Recommended)".
* **Changed.** Frontmatter `consulted`; A.6 (a dated clarification after V2: `LP(TH₁)` is over the raw digest);
  A.6.1 (a dated list of the seven cases; the CS2 file note); row G44 added, decided; rows G35, G37, G38, G41 and G42
  amended, each with its test and plant; the state table's dated note. 0046's record pass 23 closes A27 and adds A28
  and A29.
* **Unchanged.** A.6's construction, labels and vectors; every value of V1, V2 and C1 to C3; HFSC's settings, wire and
  tests (G34); the PS amendment's file list, but for the new tests in `extension_test.go`.

**Amendment 2026-12-22: record pass 22 (the P4 record review).**

The status stays `accepted`. Record pass 22 records the owner's rulings on the review of the PLAN's Phase P4 before
its build. It reopens no row; one question that is not a row is open (section 12).

* **Trigger.** The review re-grounded P4's 27 citations at `7055a84` (all hold) and found eight missing cases: (Q1) the
  validator saw a 4 KiB head where section 11 needs the whole object, and `ErrNotMedia` was reported as `media_type`;
  (Q2) nothing owned derivation, its cache or its one-at-a-time limit; (Q3) `httpsrc` could not reach the name
  sanitizer; (Q4) section 12's schemes, ports, userinfo, redirect targets, proxies and cookies, timeouts,
  `Content-Length`, `Content-Encoding` and TLS had no row or test; (Q5) a `200` to a resume could not restart in place;
  (Q6) a signed URL could leak through an error or a log; (Q7) nothing fixed that no private-address override exists;
  (Q8) an image or video served as `application/octet-stream` or with no type was not decided.
* **Owner rulings, 2026-12-22, verbatim.** "Accept all eight (Recommended)"; and "start HFSC P4 alongside CS2".
* **Changed.** Frontmatter `consulted`; section 3 (a dated amendment: `Validate`'s `staged io.ReaderAt`,
  `(*Store).Derive`, `NameFromOrigin`; the superseded `Validator` comment); section 11 (dated notes on validation and
  derivation); section 12 (the resume cell struck and replaced; a dated note on N9 to N18; the four seams; the open
  generator question); rows G45 to G47 and N9 to N18 added, decided; row N4 amended; the state table's dated note.
* **Open, for the owner.** Whether the IANA special-purpose table's generator reads a committed snapshot of the
  registries. The text does not say (section 12; the PLAN's Phase P4).
* **Unchanged.** The wire format; every other row; HFSC's broker, `remote` and wire packages (but the one test
  validator's signature); the handshake.

**Amendment 2026-12-22: record pass 25 (the P4 full code review).**

The status stays `accepted`. Record pass 25 records the owner's rulings on the two-part full code review of the PLAN's Phase P4 (engine and `media`; `httpsrc`), which returned FIX REQUIRED.

* **Trigger.** Five findings: (1) the image presets were invented (`thumb-256`, `view-1568`) where section 10 names `fit-512`, `fit-1024` and `fit-1568`; (2) G51's admission-side pool check had no test; (3) a source revoked mid-derive left the view charged until a sweep; (4) an unparsable redirect `Location` leaked the whole URL, token included, into the error and the debug log; (5) a `MaxSize` of `math.MaxInt64` panicked, and `New` took a policy `hfsc` refuses. Three open cases: an image whose header Go cannot read passed the pixel guard open; nothing recovered a decoder panic in `Derive`, and `Derive` was not fuzzed; `httpsrc`'s refusal classes were unexported, and its stall timer counted time the caller spent not reading.
* **Owner rulings, 2026-12-22, verbatim.** "Pass 4: all five (Recommended)"; "Fail closed: download-only (Recommended)"; "Recover + fuzz Derive (Recommended)"; "Export classes; pause timer while unread (Recommended)".
* **Changed.** Frontmatter `consulted`; section 11 (two dated notes); section 12 (`New`'s signature struck and replaced; a dated note); rows G53 to G59 added, decided; rows G51, N12, N16, X4, X11 and O1 annotated; the state table's dated note.
* ~~**O1.** G57's warning record carries the source's digest by the owner's ruling, as briefed; it is O1's one exception, and O1 says so.~~
* **Follow-up, 2026-12-22 (owner rulings on the pass 4 hand-back, verbatim: "Class and preset only (Recommended)" and "All four types (Recommended)").** The digest in G57's record came from the coordinator's brief, not from the owner's ruling; O1 stands as decided, the exception is withdrawn, and the record carries the class and the preset only. G56's scope, all four still types, is confirmed.
* **Unchanged.** The wire format; every other row; the broker, `remote` and wire packages.

**Amendment 2026-12-22: record pass 26 (the P5 pass 1 open cases).**

The status stays `accepted`. Record pass 26 records the owner's rulings on the four open cases at which the PLAN's
Phase P5 pass 1 stopped, before any code. Every row it adds is decided, and each comes from an owner ruling quoted
verbatim; no row is open.

* **Trigger.** P5 pass 1 (Gate R passed with no difference) stopped at step 2 on four missing cases: (1) a child under
  a broker had no call that registers the grant key or configures `Deliver` and `IngesterFor`, because M16 makes
  `RegisterTools` refuse under an endpoint; (2) A6's audience check had no input; (3) the contract test in `hfsctest`
  needs go-mcp-lib, which section 2 and L3 forbade outside `hfscmcp`, test files included; (4) a read whose part fails
  its digest check had no outcome.
* **Owner rulings, 2026-12-22, verbatim.** "Name it hfscmcp.Live" (case 1: the recommended design, `hfscmcp.Install(server, opts)`,
  under the name `Live`); "Descriptor.Audience + Options.Principal (Recommended)"; "hfsctest _test.go files only (Recommended)"; "-32603, no bytes (Recommended)".
* **Changed.** Frontmatter `consulted`; section 2 (the runtime-isolation rule: `hfsctest`'s `_test.go` files); section 9
  (the audience and principal `hfscmcp` compares; `IngesterFor`'s store from `Live`); section 10 (a **Setup**
  paragraph for `Live`; a resources-table row for a failed digest); Appendix A.2 (`Descriptor.Audience`); rows G60 to
  G63 added, decided; rows G8, M16, A6, M5, L3, P2 and G49 annotated; the state table's dated note, with the rows
  recounted.
* **Fact recorded.** `hfscmcp` fetches no URL (`Deliver` takes an `io.Reader`), so G49's `TestFetchRestartRetriedOnce`
  is owed by P6, as G49's own order allows.
* **Re-grounded at `8d9cf57`.** `fleet/hfsc/api.go:33-36` (`Opener`); `fleet/hfsc/types.go:91-107` (`Descriptor`, no
  audience); `fleet/hfsc/persist.go:43-57` (`descriptor()`); `fleet/hfsc/store.go:576-590` (`Stat`) and `:759`
  (`All`); `fleet/hfsc/object.go:37,66` (`Open`, `desc: p.descriptor()`) and `:156-160` (`ErrIntegrity` on a part
  digest); `fleet/boundary_test.go:97-105,254-296` (`testOnly`; `importRefused`, with no go-mcp-lib case). go-mcp-lib
  `v0.2.0`: `mcp/redact_meta.go:36` (`RedactMeta`; a key registered twice is accepted once), `:78` (`RedactedMeta`),
  `mcp/middleware.go:127` (`UseMiddleware`); its `Server` exposes no per-server value another package can store or
  read.
* ~~**Open, for the owner (not a row).** G60's ruled design refuses a second `Live` on one server, but `RedactMeta`
  accepts a repeated key silently, go-mcp-lib `v0.2.0` keeps no per-server value `hfscmcp` can read, and section 2's
  "No side effects at import" forbids global state. The PLAN's P5 builds the rest of G60 and stops before the
  duplicate check until this is ruled.~~
* **Ruled, 2026-12-22 (owner, verbatim: "Fail the request (Recommended)").** Row G64, added, decided: the second `Live` link sees
  `Live`'s options already in the request context and fails that request with `-32603`; the mistake shows at
  the first request, not at setup. No row and no question is open.
* **Unchanged.** The wire format (`WireDescriptor` carries no audience); the engine's behaviour, but for the one
  descriptor field; every other row.

**Amendment 2026-12-23: record pass 27 (the P5 record review).**

The status stays `accepted`. Record pass 27 records the owner's rulings on the record review that stopped P5 after its fifth pass. Every row it adds is decided, from an owner ruling quoted verbatim; no row is open.

* **Trigger.** P5 pass 5's measuring run found `TestLinkShape` hung: its `startBroker` helper received the broker's one result twice, so a broker that failed to listen hung the test binary, and the listen error was never printed. The review found the same helper in `hfsctest`, three more waits that hang instead of failing, a Linux socket-path off-by-one in `fleet/internal/ipc`, G4 and G7 moving about 25 MB more under `-race` than their properties need, and two missing cases: G63's tool legs untested, and no rule for an empty audience.
* **Owner rulings, 2026-12-23, verbatim.** "Stop P5 for a record review"; then, on the review's four questions, "Fix all of them (Recommended)", "Print it, fix it, include ipc (Recommended)", "Trim G7 and G4 (Recommended)" and "Empty audience = public, test G63 tools (Recommended)".
* **Changed.** Frontmatter `date` and `consulted`; the grounding table's "Local sockets" row and section 7's endpoint rule (Linux's limit is 107 bytes, not 108); section 9's read authorization (G65); rows G65 and G66 added, decided; rows A6, G4, G7 and G63 annotated; the state table's dated note, with the rows recounted.
* **Facts recorded.** Go 1.27.5 refuses a non-abstract Unix socket name of `len(sun_path)` bytes on Linux (`syscall/syscall_linux.go:559-561`), so the largest path is 107 bytes. go-mcp-lib `v0.2.0`'s `(*ServerSession).Shutdown` already returns at the earlier of the caller's deadline and five seconds (`mcp/subscriptions.go:365-367`), so the review's "Shutdown with no time limit" could not hang; the ruled fix (both pipe ends closed, the error reported) is made anyway.
* **Not rows.** The hang fixes in the test helpers (`startBroker` in `hfscmcp` and `hfsctest`, the contract test's video goroutine, M13's waits, `rawServerLimits`' cleanup, `startTap`'s cleanup) are test plumbing: the PLAN's P5 pass 6 deviation entry carries them, each seen failing first on a plant.
* **Unchanged.** The wire format; every other row; the 0048 amendment's `-timeout` rulings, which 0048's section 16 records.

**Amendment 2026-12-23: record pass 28 (the P5 code review and record review 2).**

The status stays `accepted`. Record pass 28 records the owner's rulings on the P5 code review, which found a crash in `hfsc_export`, and on record review 2, which read P5's untested paths. Every row it adds is decided, from an owner ruling quoted verbatim.

* **Trigger.** The code review: `hfsc_export` panicked when a view's open failed (the object variable overwritten with nil, then closed); a derived view took the audience of the latest publication of its source's bytes, not the one asked for (`store.go:642`); the fleet `v0.3.0` CHANGELOG must list `fleet/cssa/export` if CSSA's CS2 lands first, and the changelog check read the working tree, not the tag; FreeBSD's `sun_path` is 104 bytes while the code allowed 107. Record review 2 (coverage: `hfscmcp` 79.3 %, `hfsctest` 81.8 %): the view's expiry had the audience's flaw; Preview had no row and no test; `ModeInline` and `Auto`'s fall-back had no test; a malformed grant under an endpoint took the inline path; `hfsc_find` re-anchored at each match; 14 decided lines had no test; about 40 blocks are defensive.
* **Owner rulings, 2026-12-23, verbatim.** On the crash: "Stop for a record review". On the view's audience: "Inherit the requested publication's (Recommended)". On the CHANGELOG, the check and FreeBSD: "Fix all in pass 7". On record review 2: "Inherit expiry; new Preview row (Recommended)"; "Single-scan semantics (Recommended)"; "All 14 rows; defensive noted (Recommended)"; "Extend M8; malformed grant = A8 error (Recommended)". Earlier the same day, on pass 6's test change: "Accept the added assertion (Recommended)".
* **Changed.** Frontmatter `consulted`; section 5 (a derived publication's source is the one asked for, G67); section 7's endpoint rule (the BSD limit, G72); section 10's `Inline` and `Preview` bullets (M8, G68) and its `hfsc_find` row (G70); rows G67 to G72 added, decided; rows M8 and K2 amended; rows A8, G60, M14, M12, M9, A6, M6, M11, M7, M1, M4 and G4 annotated with the tests of record review 2's 14 lines; the state table's dated note, with the rows recounted.
* **Facts recorded.** Go 1.27.5 refuses a Unix socket name of `len(sun_path)` bytes or more on the BSDs (`syscall/syscall_bsd.go:188-191`), and `sun_path` is 104 bytes on FreeBSD, NetBSD, OpenBSD and DragonFly (`ztypes_*_amd64.go`). go-mcp-lib `v0.2.0` gives a library no logger (no logging API in `mcp/`; `Diagnostics` is the library's own sink), and `ContentBlockFromImageContent` refuses no input. The store refuses a media type with parameters at ingest, so `essence` matters only to M14's inline pre-check.
* **Open, for the owner (not a row).** G68 decides that the broker route makes no preview. The brief for pass 7 says the skip is "dropped with a logged reason", but `hfscmcp` has no logger and `Options` carries none, so logging it needs a new option or another channel. Until ruled, the skip is silent, as before, and G68's test pins only the outcome. *Ruled 2026-12-23 (record pass 29): row G73.*
* **Unchanged.** The wire format; every other row; `Publish` with `DerivedFrom` (no publication is asked for there).

**Amendment 2026-12-23: record pass 29 (P5 pass 7's open case and builder's calls).**

The status stays `accepted`. Every row this pass adds is decided, from an owner ruling quoted verbatim.

* **Trigger.** P5 pass 7 ended green with one open case and four builder's calls for the owner to confirm.
* **Owner rulings, 2026-12-23, verbatim.** On the broker route's skipped preview: "Add Options.Logger (Recommended)". On pass 7's four builder's calls (the 103-byte limit on every BSD; `Publish` with `DerivedFrom` taking the latest publication's audience and expiry; exporting a view holding two of the audience's leases while the view opens; `Inline` mode linking video and audio): "Confirm all four (Recommended)".
* **Changed.** Frontmatter `consulted`; section 10's `Live` options bullet and A.2 (`hfscmcp.Options.Logger`, the one public-API addition: nil-safe, `*slog.Logger`, after `hfsc.Options.Logger`); row G68 (the open question ruled; its test cell cross-refers); rows G73 to G77 added, decided; the state table's dated note, with the rows recounted: 244 rows, 240 decided, 4 out of scope.
* **Facts recorded.** The skip's record names nothing of the delivery: the call site holds the receipt and the link, and the message is a constant. Rows G75 and G77's audio leg had no test at pass 7 (the engine's `Publish` with `DerivedFrom` and `Inline` with an audio object); pass 8 adds `TestPublishDerivedFromTakesLatest` and an audio leg of `TestDeliverInline`, each with a plant.
* **Unchanged.** The wire format; every other row; G68's outcome (the link and its summary on the broker route).

**Amendment 2026-12-24: record pass 30 (the endpoint name setting for 0046's CSSA listener).**

The status stays `accepted`. Every row this pass adds is decided, from an owner ruling quoted verbatim.

* **Trigger.** 0046's CS2 part (b) pass 1 stopped at step 0 (0046's PLAN, "Phase CS2, part (b), pass 1", stop 4): 0046 section 6 names CSSA's endpoint `run/cssa.sock` and `\\.\pipe\<namespace>-cssa-<instance-id>-<endpoint-nonce>`, but `ipc.Listen` binds `run/broker.sock` (`fleet/internal/ipc/listen_unix.go:66`, `:76`), falls back to an `hfsc-` temp directory (`:69`) and names the pipe `<namespace>-hfsc-<instance>-<generation>` (`listen_windows.go:54`), and `Config` (`ipc.go:56-65`) has no member for any of them; all at `042e3da`. A change to `fleet/internal/ipc` beyond A.6.1 stopped that phase.
* **Owner ruling, 2026-12-24, verbatim.** "Build lock; add ipc name setting (Recommended)". The option, as the stop put it: an additive `ipc.Config` name setting (the socket file, the temp prefix and the pipe infix), zero meaning HFSC's names, under a dated amendment of this record's PS, with HFSC's defaults pinned, as A.6.1 was done. The same ruling has 0046's CS2 build CSSA's instance lock (0046 rows A31 to A35), which changes nothing here.
* **Changed.** Frontmatter `consulted`; section 7 (a dated note on the endpoint's names); rows G78 to G80 added, decided; the state table's dated note, with the rows recounted: 247 rows, 243 decided, 4 out of scope. **PS amendment 2 (2026-12-24):** PS's `fleet/internal/ipc` gains `Config.EndpointName` and `ErrEndpointName`. 0046's CS2 part (b) builds them under rows G78 to G80 and this record's review, in the files the PLAN's PS amendment 2 lists. Row G10's "CS2 ... edits nothing under `fleet/internal/`" already gave way to A.6.1 (record pass 18); it now also gives way to this setting, and to nothing else.
* **Unchanged.** Every HFSC name, setting, reply and test; `HFSC()`'s values; the path limits of G66 and G72; `run/endpoint`; the pipe's DACL; every other row.

**Amendment 2026-12-24: record pass 31 (the endpoint names `hfsc` and `broker` reserved).**

The status stays `accepted`. No row is added; G80 is amended from owner rulings quoted verbatim.

* **Trigger.** 0046's missing-case review of its CS2 part (b), after record pass 30, minor item M3: `hfsc` and `broker` each match G80's pattern; `hfsc` gives HFSC's pipe form `<namespace>-hfsc-<instance>-<generation>` and its `hfsc-` temp prefix, and `broker` gives `run/broker.sock`, so a named listener could take HFSC's names.
* **Owner rulings, 2026-12-24, verbatim.** "All as recommended (Recommended)" (M3: refuse both with `ErrEndpointName`). "Confirm, count runs in the cap" (among record pass 30's choices, the pattern `^[a-z][a-z0-9]{0,15}$` with `hfsc` and `broker` reserved).
* **Changed.** Frontmatter `consulted`; the state table's dated note; row G80 amended (its outcome, test and plant). Recounted: 247 rows, 243 decided, 4 out of scope.
* **Unchanged.** HFSC's names when `EndpointName` is empty (G78); G79; every other row.

**Amendment 2026-12-24: record pass 32 (view lifecycle: `Extend` and `Revoke` meet derived publications).**

The status moves from `accepted` to `proposed`: this pass adds three open rows and records no owner ruling. It returns to `accepted` when the owner rules on G81 to G83. Every row decided before this pass stands, and `fleet/v0.3.0` is unchanged.

* **Trigger.** The P5 pass 7-8 code review left two engine follow-ups for the owner to schedule (the PLAN's Phase P5 pass 8 follow-up): (1) `Extend` on a view can push its expiry past its source's current `ExpiresAt`, up to the source's `MaxExpiry`; (2) `Revoke` of a source leaves its views readable.
* **Re-grounded at `87ea0b7`.** G67's cites (`store.go:637-645` and `derive.go:63-68`, `:74`, at `b885a26`) are now `store.go:629-700` (`newPublicationFrom`, with the source cap at `:646-654` and `sourceOf` at `:691-700`) and `derive.go:63-77`, unchanged in meaning. G71's (`hfscmcp/tools.go:434-447` at `b885a26`) is now `tools.go:513-532`, unchanged in meaning. M8 cites no line. The review's `store.go:763` holds: `Extend` is `:749-778`, `Revoke` `:722-745`, `availableLocked` `:563-573`.
* **Current behaviour.** Case 1: `Extend` checks only the view's own record and caps at its `MaxExpiry` (`store.go:758`, `:763`); G67's `MaxExpiry` cap (`:653`) is the only bound on a view, and `MaxExpiry` has no other reader (it is set at `store.go:644`, `:653` and `upload.go:624`). Case 2: `Revoke` flags the source alone, and every read path (`Open`, `Stat`, `Extend`, `FS`'s listing at `fs.go:80`) checks the view's own record.
* **Bug or gap.** Neither is a bug against a row. No row decides `Extend` on a view or a view after its source's revoke. G67's `MaxExpiry` cap, whose only reader is `Extend`, reads as a bound on extending a view, which the code meets; section 5's "expires no later than its source" reads as a bound at all times, which `Extend` breaks. The record supports both readings, so the case is open, not a defect. A view's record holds the source's digest, not its publication (`persist.go:35`), so a check against the source needs a link (G83).
* **Reach.** Engine API only, at `87ea0b7`: `hfscmcp` derives views (`tools.go:518`, `deliver.go:396`), but returns no view's publication ID (a `Descriptor` carries none, `persist.go:43-47`), lists no publication, and calls neither `Extend` nor `Revoke`.
* **Changed.** Frontmatter `status`, `date` and `consulted`; section 5 (a dated note that the bound is set when the view is made); section 15's phase table (P9, view lifecycle, waiting on G81 to G83); rows G81 to G83 added, open; the state table's dated note, with the rows recounted: 250 rows, 243 decided, 4 out of scope, 3 open.
* **Open, for the owner.** G81: (a) cap at the source's current expiry, *recommended*; (b) refuse `Extend` on a derived publication; (c) allowed and documented. G82: (a) a view refuses reads once its source is revoked, *recommended*; (b) `Revoke` cascades to views; (c) allowed and documented. G83: (a) a persisted `source` link, with older records failing closed, *recommended*; (b) the link, with older records left as today; (c) no link, resolved by digest and audience. *Ruled 2026-12-24 (record pass 33): (a) for each.*
* **Unchanged.** The wire format; `hfscmcp`; `Publish` with `DerivedFrom` (G75); every decided row.

**Amendment 2026-12-24: record pass 33 (the owner's rulings on G81 to G83).**

The status returns from `proposed` to `accepted`. Every row this pass changes is decided, from an owner ruling quoted verbatim.

* **Trigger.** Record pass 32 left G81 to G83 open, each with three outcomes.
* **Owner rulings, 2026-12-24, verbatim.** G81: "Cap at the source (Recommended)". G82: "View refuses reads (Recommended)". G83: "Persist the source ID (Recommended)".
* **Decided.** A derived publication's record carries `source`, the publication it was made from (`Derive`'s `id`, or the one `Publish` with `DerivedFrom` chose); a derived record with no `source` fails closed. One helper, under the store lock, refuses a derived publication whose source is absent, revoked or expired on every read path and in `FS`'s listing, following a chain to its root; live leases run out (R2). `Extend` on a derived publication caps at its source's current `ExpiresAt`, and is `ErrUnavailable` when the helper refuses the source.
* **Changed.** Frontmatter `status`; section 5's note; section 15's P9 row; rows G81 to G83 rewritten as decided, the outcomes not chosen kept as one-line notes; the state table's dated note, with the rows recounted: 250 rows, 246 decided, 4 out of scope, 0 open.
* **Unchanged.** The wire format; `hfscmcp`; G67's bound when a view is made; G75; every other row. Nothing is built by this pass: the PLAN's Phase P9 builds it after the owner approves that phase.

**Amendment 2026-12-24: record pass 34 (P9's code review: the source chosen for a derived publication).**

The status stays `accepted`. The row it adds is decided, from an owner ruling quoted verbatim.

* **Trigger.** The code review of P9 (passes 1 and 2, committed at `52ef90c`) confirmed, with a probe, a follow-up the PLAN's deviation 1 had recorded: `sourceOf` and `latestOf` check a candidate's own flags, not its source chain.
* **Re-grounded at `52ef90c`.** `fleet/hfsc/store.go:736` (`sourceOf`) and `:746` (`latestOf`) check `!p.Revoked && now.Before(p.ExpiresAt)`; `readableLocked` (`:593`) is the chain check G82 decides, used by `availableLocked`, `dirFile` and `All`. The probe: with V's source revoked and a readable P of V's digest expiring sooner, a `Publish` with `DerivedFrom` chose V, took V's audience, and its result was `ErrUnavailable` on `Stat`.
* **Current behaviour.** The result is a publication that can never be read (reads fail closed by G82), while a readable publication of the same content existed. `Derive` has the same gap when the source's root is revoked while `deriveView` runs.
* **Bug or gap.** A gap against G82's intent that a derived publication has a readable source, not a leak; no row decided the choice.
* **Owner ruling, 2026-12-24, verbatim.** "Pass 3: check the chain (Recommended)". The option read: "A row (G84): sourceOf/latestOf skip candidates whose source chain isn't readable, using readableLocked; a probe-based test and a plant. Small; P9 pass 3."
* **Decided.** Row G84 as ruled. Derive's window: closed by the same check, since `newPublicationFrom` calls `sourceOf` under `s.mu` after the deriver ran; no separate re-check is added.
* **Changed.** The state table's dated note (record pass 34) and row G84 added, decided: 251 rows, 247 decided, 4 out of scope, 0 open.
* **Unchanged.** The wire format; `hfscmcp`; G67, G75, G81 to G83 and every other row.

**Phase outline the PLAN will take** (noted, not written: the PLAN follows
~~the owner's rulings on F5, F7, U3, U5 and U6, and~~ this record's
acceptance; *record pass 3:* those rows are decided, and the order below
follows rows F7 and K1):

1. **P0**: re-ground at the PLAN's HEAD; the go-mcp-lib checks of 15's P0
   row (A1, A20, M12, and which helpers exist); the mcplib emitter census
   (read-only, duckduckgo included); jsonschema-go post-processing; the trace
   level under 0047; `fleet_boundary_check.py` exit 0; whether 0049 and
   0050-REPORT's removal have landed.
2. **PS**: `fleet/internal/{ipc,frame,handshake}` with A.6 vectors; opens with
   0048's `module-path` case (P11); adds `x/sys` and `go-winio` (F2).
   *Record pass 7, 2026-12-18 (G10):* and the non-zero admission queue.
3. **P1**, **P2**, **P3**, **P4** as in 15, each adding its own requirements
   (F2) and native-test files without new tags (F3).
4. **The core release gate** of F7, ~~if the ruling is option (a)~~ *record
   pass 3:* ruled, a hard prerequisite of P5: go-mcp-lib's
   own record (not yet written) and its `v0.2.0` tag, accepted, tagged and
   pushed, outside this PLAN; this PLAN records the tag and moves
   `fleet/go.mod` to it as P5's first step. *Record pass 5, 2026-12-15
   (G8):* the gate also holds go-mcp-lib's pre-observation hook record,
   accepted, with the release carrying the hook tagged and pushed
   (`v0.2.0` or later; 15, prerequisite 8). *Record pass 5, second set,
   2026-12-15:* that record is go-mcp-lib's
   `docs/decisions/0025-MADR-add-a-pre-observation-request-hook.md`, folded
   into `v0.2.0` by its H26; under H26's fallback the gate needs `v0.3.0`
   for G8.
5. **P5**: `hfscmcp`; then the `fleet/v0.3.0` tag (*record pass 3:* or
   `fleet/v0.4.0` if 0046's tag is first, K2), its CHANGELOG entry and the
   consumer-smoke extension (F4, F6, K2).
6. **P6**, with the S4 record: the root requirement by F5's mechanism and B3
   amended; the broker, boot order and secondaries; the Tier-1 replacement
   as U5 and U6 rule; legacy retirement (14, U4, U7); the dashboard as U3
   rules (I1); `main.go` re-grounded (I3); the inventory rows (I5).
   *Record pass 3 (K1):* all of it inside the one S4 change, which also
   carries MagicTools' runtime migration, the root `require` and `replace`
   with B3's amendment and the release check (F5), and the one deletion of
   the go-sdk log handler; U8's allow-list entry removed; K3's isolation gate
   built. Then 0046's CS4, then its CS5.
7. ~~**P7** and~~ **P8** as in 15; P8 records each native test as run, not
   skipped (F3). *Record pass 4 (G2):* P7 is dropped, and P8 follows P6
   without it. *Record pass 3 (K4):* P8 adds only the second-account runs
   and the benchmarks; every earlier phase ran natively where it added
   `_windows.go` code.

*Record pass 3:* the combined order across 0025, 0044, 0046 and 0047: 0025's
Phases 6 to 8 soon (its own PLAN); P0 with 0046's CS0 and 0047's LV0; PS, and
P1 to P4 with 0046's CS1 beside them; 0046's CS2 after PS and its CS3 (with
0047's LV1) after CS2 and P1; go-mcp-lib's `v0.2.0` record; P5 and its tag;
the S4 change (runtime migration, root `require` and `replace`, P6, the
handler deletion); 0046's CS4; 0046's CS5 with 0047's LV2 and LV3~~, beside
P7~~; P8 with 0046's CS6. *Record pass 4, 2026-12-15 (G2):* P7 is dropped,
so CS5 has no 0044 phase beside it; where 0046's and 0047's outlines say
"beside 0044's P7", this order governs (*record pass 4, 2026-12-15:* both
outlines are now annotated so).

Each phase's exit: no blocker, every decided row it owns tested, every plant
caught in a scratch copy.

**PLAN.** A PLAN is not part of this record. It follows once this record is
accepted, starting with P0, then PS.

**Note, 2026-12-30 (record 0063; a dated note, not a re-decision).** The owner
ruled on 2026-12-30 that dashboards are refactored to read CSSA telemetry
channels directly, with no backwards compatibility for dashboards, and that the
UDP dashboard stack goes
([0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md),
`proposed`, open rows O1 to O11). For this record: rows U3 and I1 stand as
decided, and P6's dashboard steps (the PLAN's P6 retirement bullet: the four
legacy counters, the five `hfsc_*` keys and the dashboard HFSC cards; its
Files entry for `dashboard_views_ext.go` and `dashboard_views_mid.go`) remove
the cards with no interim card, re-pointed counter or placeholder (0063 DB6).
U3's "`hfsccssa` metrics replace them when CSSA cuts MagicTools over" reads as
"a refactored dashboard reads `artifact.transfer.*` from CSSA"; which view
shows them is 0063's open row O2, and in which phase the dashboard is rewritten
is O7. "The 'CSSA & HFSC Backplane' card loses its HFSC half" keeps no promise
that the card's other half survives the refactor (0063 DB8). Nothing else in
this record changes.

**Note, 2026-12-30 (record 0063, record pass 5; the owner's ruling on 0063
row O16, verbatim: "Drop them (Recommended)").** The owner's dashboard
direction of 2026-12-30 (quoted in 0063's Context) replaces today's views in a
separate redesign, so tests on today's renderers are dropped. For this record:
`TestDashboardHFSCKeysProduced` is struck from rows U3 and I1, with its plant.
U3's and I1's outcomes stand, and `TestHFSCLegacyCountersRemoved` still shows
the counters and the five `hfsc_*` keys deleted. Known gap, accepted by the
ruling: no test catches a renderer left reading an `hfsc_*` key; it shows an
absent key until the redesign replaces it. The PLAN's map is annotated to
match. Status stays `accepted`.
