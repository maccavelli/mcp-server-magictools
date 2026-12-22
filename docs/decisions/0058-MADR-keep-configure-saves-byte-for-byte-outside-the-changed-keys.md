---
status: accepted
date: 2026-12-22
decision-makers: repository owner
consulted: "the v1.7.0 tag run (CI run 50961565408) and CI run 49149837542, their smoke logs read with read-only `gh` in the session's scratch; `internal/config/store.go`, `internal/config/patch_yaml.go`, `internal/config/config.go`, `cmd/mcp-server-magictools/config.go` and `internal/handler/diagnostic_handlers.go` at HEAD `12cb783`; gopkg.in/yaml.v3 v3.0.1 in the module cache; a scratch round-trip probe outside the tree; 0045's pass 7 (rows F1a and P7); the missing-case review of this record (2026-12-21) and its scratch yaml.v3/viper probe"
informed: "the owner, whose live service reads the file this writer rewrites; the fleet coordinator"
---

# Keep a configure save byte-for-byte outside the keys it changes

## Context and Problem Statement

`0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md`, pass 7 (rows F1a and P7), classed four of
the configure smokes' failures (`smoke3-fast`, `smoke3-thinking`, `smoke3-embedding`, `smoke4`) as a product defect: a
configure save rewrites the whole configuration file. Its row F1 and its PLAN's Phase 12 step 5 send a product defect to
a record of its own; this is that record. The owner's ruling of 2026-12-21, "Fix smokes, re-cut as v1.7.1
(Recommended)", makes it a prerequisite of `v1.7.1` (0045 RC1).

`0001-MADR-make-configure-updates-lossless.md` names as a driver: "Preserve every setting, comment, credential reference,
and formatting choice outside the field set the user explicitly changes". 0045's R3 asserts that after a tier save
"every other line, comments included, is unchanged". The writer keeps the keys and the comment text, but not the bytes.

**Facts, read or observed at HEAD `12cb783` on 2026-12-21.**

- **F1, the writer [read].** `ConfigStore.Apply` (`internal/config/store.go:34-111`) reads the file, parses it into a
  `yaml.Node` (`:57-61`), applies the patch to that tree (`applyPatchToAST`, `:74`; `internal/config/patch_yaml.go:11-97`,
  helpers `findOrCreateMapping`, `setNodeValue`, `removeNodeKey`, `setNodeSequence` at
  `internal/config/config.go:841-915`), and writes `yaml.Marshal(&doc)` (`:79`) atomically (`:100`) after validating it
  (`:95`). Its callers: the configure wizard (`cmd/mcp-server-magictools/config.go:42`) and the diagnostic handler
  behind `update_config` (`internal/handler/diagnostic_handlers.go:307-308`).
- **F2, what the round trip does [observed: a scratch Go program outside the tree, gopkg.in/yaml.v3 v3.0.1].** Parsing
  the smoke fixture (`scripts/magictools_smoke/fixtures/config.yaml`, rendered) and marshalling it back unchanged gives
  44 lines for 48: every nested line re-indented from two spaces to four, every blank line dropped, and the spaces
  before each column-aligned inline comment collapsed to one. A real save adds its own change on top.
- **F3, the smokes [read: CI runs 49149837542 and 50961565408].** The four cases report exactly the fixture's keys with
  an inline comment as changed outside the tier ("keys outside the tier changed"), on Linux and macOS, on every run.
- **F4, other writers [read].** `Config.SaveConfiguration` (`internal/config/config.go:681-814`) and
  `SaveManagedServersAt` (`:1468-1533`) also marshal a whole tree; neither is a configure save, and no smoke row asserts
  their bytes. Added 2026-12-21 by the review: a search of the whole repository finds no production caller of either;
  only tests call them (`config_test.go`, `max_response_tokens_test.go`, `registry_load_test.go`).
- **F5, the file is YAML [read; observed: the review's scratch probe].** The configure file is parsed as YAML
  (`store.go:57-61`), not JSON or JSONC. yaml.v3 gives each node a start `Line` and a 1-based `Column` that counts
  characters, not bytes (a value after the key `é` is at character column 6, byte 7); a tagged value's column points at
  its tag. An empty value's column is the character after the colon. A block sequence's column is its first `-`. A
  byte-order mark is not counted.
- **F6, how today's writer renders a string [observed: the review's probe].** `setNodeValue` writes
  `fmt.Sprintf("%v")` with an empty tag (`config.go:867-884`), so a string `"true"` is read back as a bool, `"null"` and
  `"~"` as null, `"123"`, `"0123"` and `"0x1F"` as ints, `"1e3"` as a float, and `""` as null. A newline in a value is
  rendered as a `|-` block with four-space indentation; invalid UTF-8 as `!!binary`. A float `1.0` renders `1`, and
  viper's decoder accepts that for a float field; `1e-7` renders `1e-07`.
- **F7, an existing golden [read].** `internal/config/store_test.go:179-188`
  (`TestPatch_UnknownKeysAndCommentsPreserved`, 0001 row CL1a) pins today's four-space re-indentation as its golden.
- **F8, a save to the current value [read].** Today a save always re-marshals, so a patch that sets every value to its
  current value still reports `Changed=true` on a file not already in yaml.v3's own layout, and the wizard prints
  "Configuration saved successfully!" (`cmd/mcp-server-magictools/config.go:171-175`).

## Decision Drivers

- 0001's lossless driver and 0045's R3: outside the changed keys, the file's bytes do not change.
- The owner's live configuration is rewritten by every save today; a fix must not risk it further.
- The save stays atomic and locked, and the candidate is still validated before it replaces the file (F1).
- Fail closed: when the writer cannot place a change without touching other bytes, it refuses with an error and the
  file is unchanged.
- No new dependency (owner ruling D1).

## Considered Options

- **A. Splice the changed values into the original bytes.** Keep the parsed tree to find each changed key's position
  (`yaml.Node.Line` and `Column`), and write the original text with only those spans replaced: a scalar's value token,
  a removed key's lines, a new key appended after its mapping's last entry at that mapping's indentation, a sequence
  rewritten in the form it had. Validate the result by parsing it and comparing the tree with the patched tree.
- **B. Marshal with the file's own indentation.** `yaml.NewEncoder` with `SetIndent` set to the indentation read from
  the file. Fixes F2's indentation only: blank lines and comment alignment are still lost.
- **C. Marshal, then restore the untouched lines.** Diff the marshalled output against the original and copy back each
  line whose key did not change. Line matching over a re-emitted document is heuristic.

## Decision Outcome

~~Proposed:~~ Chosen option: **"A. Splice the changed values into the original bytes"**, because it is the only option
whose untouched bytes are the original bytes by construction, and the parse-and-compare check makes any wrong splice a
refused save rather than a corrupted file. ~~Not yet ruled; the open rows below go to the owner after the missing-case
review.~~ Ruled 2026-12-21: the missing-case review (N1 to N15) ran, and the owner ruled every row, quoted on the rows
and in the amendments below. No row is open.

### State table

Owner rulings of 2026-12-21, quoted: "Review and build 0058 first (Recommended)" (0058 blocks `v1.7.1`) and "Apply all
recommended (Recommended)" (rows N1 to N15 as the review proposes them, S8 option A, S12 option A, and no new
dependency, D1). The rows that were "decided (proposed)" before the review are decided by the second ruling as written,
except where a row says it was amended. Tests are in `internal/config/splice_test.go` unless the row names another file.

Owner rulings of 2026-12-22 on the code review of build pass 1, quoted: "Bugs plus the three minors (Recommended)"
(rows N2, N8 and N16 for the two bugs; S4, N15 and S8 for the three minor issues) and "Refuse, naming the merge
(Recommended)" (row N17). Each is recorded below as a dated amendment of its row or a new row.

| ID | Condition | Outcome | Check or test |
| :--- | :--- | :--- | :--- |
| S1 | an existing scalar set to a new value | decided 2026-12-21: only the value token's bytes change; an inline comment, its spacing and the line's indentation stay. Unknown keys, top-level and nested, are outside every span and keep their bytes (the fixture's lines 5 and 12) | `TestApplyKeepsBytesScalar`: the smoke fixture, values set, the result equals the original with those tokens replaced |
| S2 | a scalar that needs quoting (a colon, a leading `*`, `#`, an empty string) | decided 2026-12-21, amended by N1 and N9: ~~the new token is the scalar as yaml.v3 renders it alone~~ the new token is the value rendered as a `!!str` node (N1) in the old token's style where that style can hold it (N9); the line's other bytes stay | `TestApplyQuotesScalar` over the four shapes, each re-parsed to the value set |
| S3 | a key removed | decided 2026-12-21: its whole entry is removed, the key's line through its value's last line; a comment line above it stays; a blank line is not added or removed. A key that is absent is left absent and changes no byte | `TestApplyRemovesEntry` (scalar and block sequence values) |
| S4 | a key added to an existing mapping | decided 2026-12-21: one line appended after the mapping's last entry (after its last value line), at the indentation of the mapping's other keys. Amended 2026-12-22 (code review finding 3, owner "Bugs plus the three minors (Recommended)"): the mapping's last value line is found by measuring the last sibling's text without the S8 checks, because S8 refuses a shape only on the changed node or its mapping. A last sibling the patch does not touch never blocks the append, whatever its shape: an anchor, an alias, a tag, a block scalar (clip, strip or keep chomping; with keep, its trailing blank lines stay inside it), a multi-line plain or quoted scalar, a nested collection | `TestApplyAppendsKey` (mapping with and without a trailing blank line and comment); `TestApplyAppendsAfterAnyLastSibling`, one leg per sibling shape, each asserting the exact bytes |
| S5 | `configuration` or `intelligence` absent | decided 2026-12-21: the mapping is appended at the end of its parent, its keys one indentation step in from it, as the file's indentation shows (two spaces when the file shows none). A mapping is created only when the patch sets a key in it; a patch that only removes keys from an absent mapping changes no byte | `TestApplyCreatesMapping` |
| S6 | a sequence set (`fallback_models`, the runtime lists) | decided 2026-12-21: a flow sequence stays flow (`[a, b]`), a block sequence stays block at its items' indentation; an empty list is written `[]` | `TestApplySequenceForms` |
| S7 | `intelligence` emptied by the patch | decided 2026-12-21: removed as S3 removes an entry (its span: N7) | `TestApplyRemovesEmptyMapping` |
| S8 | a shape the splice cannot place: a flow mapping holding the key (`{}` included, N4), an anchor or alias on a changed node or its mapping, a multi-line or block scalar as the old value, a key duplicated in a mapping the patch edits, an explicit tag on the changed node (N2), a kind change between scalar and list (N5) | ~~open: refuse with an error naming the key and leave the file unchanged, or fall back to today's marshal~~ decided 2026-12-21, owner, option A: refused. The error names the key's path and the shape; the file is unchanged; the wizard prints the error ("Your changes were NOT saved", `cmd/mcp-server-magictools/config.go:168`). Added 2026-12-21 in the build, under the same ruling: three more shapes the splice cannot place are refused the same way, a list where a mapping is expected, a mapping where a value is expected, and a key not at the start of its line (an explicit `?` key). Amended 2026-12-22 (code review finding 5, owner "Bugs plus the three minors (Recommended)"): each refused shape has its own accurate name. ~~"a multi-line or block scalar"~~ is split into "a block scalar" (`\|` or `>`) and "a multi-line scalar" (a plain or quoted scalar over more than one line, a quoted flow item included); a non-specific tag (`! INFO`, which yaml.v3 does not mark as tagged) is "an explicit tag"; a null token on the line below its key (N4) is "a value on the line after its key" | `TestApplyRefusesUnplaceableShapes`, one leg per shape, each asserting the key, the shape and the unchanged bytes; legs added 2026-12-22 for the non-specific tag, a multi-line quoted flow item, and a null on the line after its key |
| S9 | the spliced text does not re-parse to the patched values | decided 2026-12-21, amended by N1: the save is refused, the file is unchanged, the error names the first differing path. The comparison is of decoded values with their types (a string is not equal to a bool, int, float or null); an int and a float are equal when numerically equal (N11) | `TestApplyRefusesMismatch` with a fault-injected splice |
| S10 | CRLF line endings, a byte-order mark, no final newline | decided 2026-12-21: kept as found; a new line uses the file's line ending (N10 for the detail) | `TestApplyKeepsLineEndings` |
| S11 | the lock, the atomic write and `DecodeConfiguration` (F1) | decided 2026-12-21: unchanged. ~~the existing `store_test.go` cases~~ The existing `store_test.go` cases stay, except the CL1a golden that N14 amends | `TestStore_SetAndRemove`, `TestStore_NoOpDoesNotTouchFile`, `TestStore_ConcurrentWriters`, `TestPatch_NoOpDoesNotWrite`, `TestStore_RenameFailurePreservesTarget` (`store_test.go`) |
| S12 | `SaveConfiguration` and `SaveManagedServersAt` (F4) | ~~open: in scope here, or a follow-up~~ out of scope, owner 2026-12-21, option A: neither has a production caller (F4). Logged as a follow-up: delete the two dead writers, or route them through the splice | none here; the follow-up in the PLAN |
| S13 | the smokes | decided 2026-12-21: `smoke3-fast`, `smoke3-thinking`, `smoke3-embedding` and `smoke4` pass with no change to their expectations | ~~the smoke runs of 0045 RC1~~ the owner's PT1 `workflow_dispatch` smoke run before the `v1.7.1` tag (0045 pass 7, PT1; 0045 RC1) |
| N1 | a string value whose plain text resolves to another YAML type (`true`, `null`, `~`, `123`, `0123`, `0x1F`, `1e3`, the empty string; `no` stays a string) | decided 2026-12-21: a string field renders as a `!!str` node, quoted whenever its plain form would resolve to another type; int, bool and float fields render plain. S9 compares decoded values with their types | `TestApplyKeepsStringType` over the nine shapes, and an int, a bool and a float leg |
| N2 | finding the old token's span | decided 2026-12-21: the character column is converted to a byte offset. A plain scalar ends at a `#` that follows a blank, or the end of the line, trailing blanks trimmed; a quoted scalar ends at its closing quote, honouring `\"` and `''`; a flow sequence ends at its matching `]`. A tag or anchor on the changed node is an S8 shape. Amended 2026-12-22 (code review finding 1, owner "Bugs plus the three minors (Recommended)"): inside a flow collection a quote opens a quoted scalar only at a token start, as the `#` rule needs a blank before it: after `[`, `{` or `,`, after a `:` or `?` indicator followed by a blank (or a `:` right after a quoted key), or after an anchor or tag, with blanks, line ends and comments between. A quote inside a plain item is plain text: `[it's] # owner's ]` set to `[x]` keeps its comment `# owner's ]`, and `[it's, b]` is saved, not refused | `TestApplyFindsTokenSpan`: `"a\"b # c"  # x`, `'it''s' # x`, a tab separator, and a non-ASCII character before the column; `TestApplyFlowQuoteInPlainItem` (the review's two cases, and a quoted item with `]` and `#` inside) |
| N3 | the bytes outside the edit spans | decided 2026-12-21: before the write, the code checks that every byte outside the edit spans equals the original, and refuses the save when one does not | `TestApplyRefusesBytesOutsideSpans` with a splice that drops one blank line |
| N4 | `configuration` or `intelligence` present but not a block mapping | decided 2026-12-21: a null or empty value (`key:`, `key: ~`, `key: null`) gets a block mapping begun on the next line, at the file's indentation, and a `~` or `null` token is removed; a scalar value is refused (S8 error, shape "a scalar where a mapping is expected"); `{}` is the S8 flow-mapping shape | `TestApplyFillsNullParent`; the scalar and `{}` legs in `TestApplyRefusesUnplaceableShapes` |
| N5 | sequence edge cases | decided 2026-12-21: a sequence key added while absent takes the flow form `[a, b]`; a null old value is replaced by the flow form; a kind change between a scalar (not null) and a list is refused (S8) | legs of `TestApplySequenceForms`; the kind-change legs of `TestApplyRefusesUnplaceableShapes` |
| N6 | `configuration` emptied by removals | decided 2026-12-21: a space and `{}` are written after the key's colon, so the empty mapping reads back as an empty mapping, as today's marshal writes it | `TestApplyEmptiesConfiguration` |
| N7 | S7's span | decided 2026-12-21: the span runs from the `intelligence:` key line to the last line of its last value, so comment lines inside the block go with it; the head comment above `intelligence:` stays | the golden of `TestApplyRemovesEmptyMapping` |
| N8 | a new string value that would render on more than one line | decided 2026-12-21: a value with a line break is rendered double-quoted with escapes, on one line; invalid UTF-8 is refused (error naming the key) and the file is unchanged. Amended 2026-12-22 (code review finding 2, owner "Bugs plus the three minors (Recommended)"): a line break is every break yaml.v3 reads as one: LF, CR, NEL (U+0085), LS (U+2028) and PS (U+2029). A value or a list item holding any of them is rendered double-quoted, which yaml.v3 writes with `\n`, `\r`, `\N`, `\L`, `\P`; a rendered token still holding a raw break is refused, naming the key, and the file is unchanged. A value saved with such a character does not lock later saves out (N16) | `TestApplyMultilineValue` (legs added 2026-12-22 for NEL, LS and PS, a list item with LS, and the second save after an LS value) |
| N9 | the old value's quote style | decided 2026-12-21: for a string field, the old style (plain, single-quoted, double-quoted) is kept when it can represent the new value on one line; otherwise the N1 rendering is used (N8 for a line break) | the `TestApplyQuotesScalar` legs for `logFormat: "json"` and a single-quoted value |
| N10 | line endings, in detail | decided 2026-12-21: in a file with mixed endings, a new line uses the ending of the line it follows; when an append lands after a last line with no final newline, that line's ending (the file's, else `\n`) is inserted first, and the file still ends without one | legs of `TestApplyKeepsLineEndings` |
| N11 | number tokens | decided 2026-12-21: numbers render as yaml.v3 renders the typed Go value; an integral float is written as an integer token (`1`), which the decoder accepts for a float field; `1e-7` is written `1e-07` | `TestApplyNumberTokens` (a `scoreThreshold` 1.0 leg) |
| N12 | key order | decided 2026-12-21: existing keys keep their place; new keys are appended in the patch's field order (the order of `patch_yaml.go`) | the two-key leg of `TestApplyAppendsKey` |
| N13a | the file is absent | decided-unchanged: configure refuses (`cmd/mcp-server-magictools/config.go:59-81`) and `Apply` returns its read error; nothing is created | `TestConfigureAbsentPathWritesNothing` (`cmd/mcp-server-magictools/init_test.go`); the absent leg of `TestApplyEdgeFiles` |
| N13b | the file is empty or holds only comments | decided-unchanged: refused, "not a valid YAML mapping" (`store.go:62`); file unchanged | the empty and comments-only legs of `TestApplyEdgeFiles` |
| N13c | the file is malformed, or indented with tabs | decided-unchanged: parse error; file unchanged | the malformed and tab-indent legs of `TestApplyEdgeFiles` |
| N13d | duplicate keys | decided 2026-12-21: a duplicate in a mapping the patch edits is an S8 shape; a duplicate elsewhere is refused by validation (viper: `mapping key "logLevel" already defined`); file unchanged either way. Amended 2026-12-22 by N17: a no-change save on such a file is refused too, by S9's decode (yaml.v3: `already defined`) | the duplicate leg of `TestApplyRefusesUnplaceableShapes`; the duplicate-elsewhere leg of `TestApplyEdgeFiles` |
| N13e | several YAML documents in the file | decided 2026-12-21: the splice edits the first document and keeps the later documents' bytes, which today's marshal drops | the multi-document leg of `TestApplyEdgeFiles` |
| N13f | the file's mode, inode and owner | decided-unchanged: the atomic write forces mode 0600 and replaces the inode and owner (`atomic_write.go:33,52`) | the mode leg of `TestApplyEdgeFiles` (not on Windows) |
| N13g | a symlinked path | decided-unchanged: configure refuses a symlink (`cmd/mcp-server-magictools/config.go:67`); `update_config` replacing the link with a regular file is a follow-up | `TestConfigureSymlinkWritesNothing` (`cmd/mcp-server-magictools/init_test.go`) |
| N13h | Windows: a rename onto a file another process holds open | decided-unchanged | no pin |
| N13i | a very large file | out of scope: no size limit, as today | none |
| N14 | the CL1a golden (F7) | decided 2026-12-21: the golden becomes the input bytes with `INFO` replaced by `DEBUG`; 0001's CL1a gets a dated note citing this record | `TestPatch_UnknownKeysAndCommentsPreserved` (`store_test.go`) |
| N15 | a patch whose every value equals the current one, or that only removes absent keys | decided 2026-12-21: the spliced bytes equal the original, so no write and `Changed=false` (extends 0001's CL1b); the wizard prints "No configuration changes were detected." None of the four smokes saves such a patch: each sets a tier to a model and an endpoint the fixture does not hold (`scripts/magictools_smoke/ci_smokes.py:805-900`). Amended 2026-12-22 (code review finding 4, owner "Bugs plus the three minors (Recommended)"): "equals the current one" means the new typed value, not its rendered token: the new typed value equals the old decoded value, types compared as S9 compares them (a string is not a bool, int, float or null; an int and a float are equal when numerically equal). Such a key keeps its old bytes untouched: `scoreThreshold: 0.50` set to 0.5 stays `0.50`, and a list set to the items it holds keeps its form and its item comments. A patch whose every key is equal therefore writes nothing and reports `Changed=false`; in a patch that changes other keys (the wizard re-sends whole tiers, `cmd/mcp-server-magictools/config.go:215-224`), the equal keys keep their bytes | `TestApplySameValueNoWrite` (legs added 2026-12-22: `0.50` set to 0.5, an int token set to the equal float, a block list with item comments, a flow list; and a mixed leg where one key changes and the equal keys keep their bytes) |
| N16 | the original file holds a line break other than LF or CRLF (a lone CR, NEL, LS or PS), in a quoted value, a comment or at a line end | decided 2026-12-22 (code review finding 2, owner "Bugs plus the three minors (Recommended)"): the splice counts lines as yaml.v3 counts them, at LF, CRLF, a lone CR, NEL, LS and PS, so every node position maps to the right bytes and such a file saves. Chosen over refusing such files because S10 keeps line endings "as found" and N10 makes "a new line use the ending of the line it follows", which treat the file's breaks as data to keep, and N8 names the same set as line breaks. A new line after a line that ends in one of these breaks takes that break (N10 as written). A value whose quoted text spans such a break is a multi-line scalar (S8) when the patch changes it | `TestApplyCountsYAMLLineBreaks`: a lone CR, NEL and LS inside a quoted value above the changed key, and an append after a line ending in LS |
| N17 | a key the patch sets or removes whose decoded value comes from a YAML merge key (`<<: *anchor`) in its mapping, so the splice leaves the decoded value other than the patched one (removing such a key edits no byte today and reports `Changed=false` while the key keeps taking effect) | decided 2026-12-22 (code review open question, owner "Refuse, naming the merge (Recommended)"): S9's typed-value check runs before the no-change exit, so the save is refused, the error names the key's path and the shape "a value inherited through a merge key (<<)", and the file is unchanged. A set that the appended explicit key satisfies is not refused (the explicit key overrides the merge). Because the check now runs on a no-change save too, a no-change save on a file yaml.v3 cannot decode (a duplicate key elsewhere, N13d) is refused with the file unchanged | `TestApplyRefusesMergedKey` (a merged key removed; a merged key set and saved); the duplicate-elsewhere no-change leg of `TestApplyEdgeFiles` |
| D1 | dependencies | decided 2026-12-21, owner: no new dependency. yaml.v3 (already a direct requirement) supplies the parse, the start positions and the single-value rendering; the span finding and the edits are a small standard-library scanner, kept safe by S9 and N3; `go.mod` and `go.sum` do not change | `TestSpliceImportsNoNewDependency` (the splice imports only the standard library and yaml.v3) |

## Consequences

- Good, because a save changes only what the user changed, as 0001 promised, and the four smokes can pass unchanged.
- Good, because a splice that would corrupt the file is refused, not written (S9, N3).
- Good, because a string value keeps its type on save (N1), which today's writer does not.
- Bad, because the writer becomes text-aware code beside the YAML parser, with its own edge cases (S8).
- Bad, because a hand-written shape S8 lists (a flow mapping, an anchor, a block scalar, a tag) must be edited by hand
  before configure can save a change to that key. This includes `configuration: {}`, which N6 itself writes when every
  key is removed; a later save that sets a key there is refused until the file is edited.
- Neutral, because files already reformatted by earlier saves stay as they are; the fix stops further rewriting.
- Neutral, because a save that sets every value to its current one now reports no change (N15).

### Confirmation

Every decided row with a test is tested; each test is seen failing at the base commit for its row's reason or, for a
decided-unchanged row, seen failing on a plant; every row's plant is caught on a scratch copy. The four smokes pass in
the owner's PT1 `workflow_dispatch` run before the `v1.7.1` tag (S13).

## More Information

- The finding: [0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md),
  pass 7, rows F1a, P7, PT1 and RC1.
- The driver: [0001-MADR-make-configure-updates-lossless.md](0001-MADR-make-configure-updates-lossless.md); its CL1a row
  carries a dated note for N14.
- Plan: [0058-PLAN-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md](0058-PLAN-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md).
- ~~Not yet done: the missing-case review of this record (before any code), and the owner's rulings on S8 and S12.~~
  Done 2026-12-21: see the amendments.

### Amendments

- 2026-12-21, the missing-case review. A read-only review of this record against the code at HEAD `12cb783`, with a
  scratch yaml.v3/viper probe outside the tree, returned NOT READY: two high-severity gaps (N1, string type; N14, the
  CL1a golden), seven medium (N2, N3, N4, N8, N15, and the PLAN's plants and gate scope), S8 and S12 open. Facts F5 to F8
  are its observations. Rows N1 to N15 and D1 are its proposals.
- 2026-12-21, owner rulings, quoted: "Review and build 0058 first (Recommended)" and "Apply all recommended
  (Recommended)". Every proposed row is decided as the review proposed it; S8 is option A (refuse, naming the key and
  the shape, file unchanged); S12 is option A (out of scope, a follow-up); D1 records no new dependency. Rows S2, S9,
  S11 and S13 are amended in place, with the replaced text struck through. Status `accepted`; no row is open.
- 2026-12-22, the code review of build pass 1. It found two bugs against decided rows: a quote inside a plain flow
  item started a quoted scan (`splice.go:792-797`, used by the append's end search at `:820`), so
  `[it's] # owner's ]` set to `[x]` deleted the comment and `[it's, b]` was refused (N2); and the splice counted lines
  at LF and CR only (`splice.go:76-98`, `:882`) where yaml.v3 also breaks at NEL, LS and PS, so a value written with a
  raw LS locked later saves out and old files with a raw NEL or a lone CR in a quoted value were refused with a wrong
  error (N8). It found three minor issues: an append ran the S8 checks on the mapping's unrelated last sibling
  (`splice.go:808-813`, S4); a same-value save rewrote `0.50` as `0.5` and dropped a list's item comments while
  reporting a change (N15); two different shapes were both named "a multi-line or block scalar" (S8). It raised one
  open question: removing a key inherited through `<<: *b` returned `Changed=false` with no error while the key kept
  taking effect, because the equal-bytes exit (`store.go:83`) ran before S9 (`:97`). Owner rulings, quoted:
  "Bugs plus the three minors (Recommended)" and "Refuse, naming the merge (Recommended)". Rows N2, N8, N13d, N15, S4
  and S8 are amended with dated text; rows N16 and N17 are new. Status stays `accepted`; no row is open.
