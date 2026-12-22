---
status: in-progress
date: 2026-12-22
associated-madr: "0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md"
---

# Implement: keep a configure save byte-for-byte outside the keys it changes

Associated MADR: [0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md](0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md).
Row ids (S1 to S13, N1 to N15, D1) and fact ids (F1 to F8) are that record's.

## Goal

A configure save, from the wizard or from `update_config`, writes the original file's bytes everywhere except the
spans of the keys it changes, so that 0045's `smoke3-fast`, `smoke3-thinking`, `smoke3-embedding` and `smoke4` pass
with their expectations unchanged (0045 RC1).

## Scope

Files (amended 2026-12-21 after the review; the build changes only these):

- `internal/config/store.go`: `Apply` writes the splice in place of `yaml.Marshal`.
- `internal/config/patch_yaml.go`: the patch becomes an ordered list of key operations (N12 order, the same changed
  paths as today) in place of the in-place tree edit.
- `internal/config/splice.go` (new): the scanner, the edits, the S9 and N3 checks, two test seams.
- `internal/config/splice_test.go` (new): the row tests.
- `internal/config/store_test.go`: the CL1a golden (N14), nothing else.
- `scripts/plants/0058-splice.json` (new): one plant per row with a test.
- Records: this pair; `docs/decisions/0001-MADR-make-configure-updates-lossless.md` (a dated note on CL1a, N14);
  `docs/README.md` rows for this pair (given as a patch; the working copy belongs to other work).

Not in scope: `SaveConfiguration` and `SaveManagedServersAt` (S12, follow-up); the helpers in `config.go`, which those
two still use; the patch types; the lock; the atomic write; the validation; `go.mod` and `go.sum` (D1).

## Grounding Reference

At HEAD `12cb783`, 2026-12-21: `internal/config/store.go:34-111` (Apply; `:57-61` the parse, `:74` the patch, `:79`
the marshal, `:95` the validation, `:100` the atomic write); `internal/config/patch_yaml.go:11-97`;
`internal/config/config.go:681` (`SaveConfiguration`), `:841-915` (the AST helpers), `:1468` (`SaveManagedServersAt`);
`internal/config/store_test.go:179-188` (the CL1a golden, F7); `cmd/mcp-server-magictools/config.go:42` and
`:166-175` (the wizard's save and its messages) and `internal/handler/diagnostic_handlers.go:307-308` (the callers);
the scratch round trip of the rendered smoke fixture (MADR F2) and the review's probe (F5, F6).

## Prerequisites

- Done 2026-12-21: the MADR had its missing-case review; the owner ruled S8, S12 and the review's rows and accepted it
  ("Review and build 0058 first (Recommended)", "Apply all recommended (Recommended)"); this PLAN is approved with it.
- No built binary of this module runs on an owner machine; the Go tests of the three gated packages may.

## Phase 0: re-ground (read only)

Re-read the Grounding Reference at HEAD and repeat the scratch probe outside the tree. A difference stops the phase.

## Phase 1: the splice, tests first

1. Tests first in `internal/config/splice_test.go`, and the N14 golden in `store_test.go`: one test per decided row,
   as the MADR's table names them, over the smoke fixture rendered with a fixed stub address and small hand-made
   files. Run at the base: each new test FAILs, and its failing line is quoted in the execution record. Today's writer
   fails every byte test through re-indentation alone, so each test must also be seen failing for its own reason: that
   is its plant (step 3). A decided-unchanged row's test passes at the base by design; its plant is its proof.
2. The splice: positions from the parsed tree, edits applied from the end of the file backwards, the bytes outside the
   spans checked (N3), the result decoded and compared with the patched values (S9), then the existing equality check,
   validation and atomic write.
3. Plants (`scripts/plant.py` form, `scripts/plants/0058-splice.json`), each on a scratch copy, each CAUGHT by its row's
   test:

   | Row | Plant |
   | :--- | :--- |
   | S1 | a plain token's trailing blanks are not trimmed, so the span eats an inline comment's spacing |
   | S2 | a plain-style string is written as its raw text, unquoted |
   | S3 | a removed entry's span stops at the key's line, leaving a block sequence's items |
   | S4 | ~~an appended key is written at a fixed four-space indent~~ an appended key is written two spaces deeper than its mapping's keys (deviation 2026-12-21) |
   | S5 | a created mapping's keys are indented by a fixed four spaces |
   | S6 | a block sequence is rewritten in the flow form |
   | S7 | an emptied `intelligence` is removed key by key, not as one entry |
   | S8 | the explicit-tag check is skipped |
   | S9 | the decoded-value comparison is skipped |
   | S10 | a new line's ending is forced to LF |
   | S11 | the atomic write is replaced by a direct write |
   | N1 | the rendered string node's tag is left empty (today's `setNodeValue` shape) |
   | N2 | a double-quoted token's scan ignores backslash escapes |
   | N3 | the outside-the-spans check is skipped |
   | N4 | a null parent's `~` token is not removed |
   | N5 | an absent sequence key is appended in the block form |
   | N6 | the `{}` after an emptied `configuration` is not written |
   | N7 | the S7 span starts one line above the key, taking the head comment |
   | N8 | a line break no longer selects the double-quoted rendering |
   | N9 | the old quote style is ignored |
   | N10 | an append after a last line with no final newline does not insert that line's ending first |
   | N11 | ~~a float is written with `strconv.FormatFloat(v, 'f', -1, 64)`~~ a float is written with `fmt`'s `%f` verb (`splice.go` does not import `strconv`) |
   | N12 | ~~appends at one offset are applied in reverse order~~ the lines appended to one mapping are written in reverse order (the splice joins one mapping's appends into one edit) |
   | N13a | `Apply` creates the file when it is absent |
   | N13b | the "not a valid YAML mapping" check is skipped |
   | N13c | ~~a parse error is ignored~~ a parse error is recovered by re-reading the file with its tabs replaced by spaces, so a tab-indented file is saved (pass 2: the first form failed on the N13b check's message, not on a saved file) |
   | N13d | the duplicate-key check is skipped |
   | N13e | the text after the first document is dropped |
   | N13f | the temporary file's mode is 0644 |
   | N14 | ~~`yaml.Marshal` restored as the writer~~ `yaml.Marshal` restored as the writer over the patched tree (the spliced text re-parsed and marshalled), so only the re-indentation differs (pass 2: the first form marshalled the unpatched tree and failed on S9's value check, not on the golden) |
   | N15 | the equal-bytes check is skipped, so an unchanged save writes |
   | D1 | a blank import of a module other than yaml.v3 is added to `splice.go` |

   S12 (out of scope), S13 (the owner's smoke run), N13g (pinned in `cmd`, unchanged code), N13h (no pin) and N13i (out
   of scope) have no plant here.
4. Gates, once each, on one host chosen by `pick-host`
   (`~/.agents/skills/available-dev-hosts/scripts/run-on-host --need any --no-wsl`): `gofmt -l` on the changed Go files,
   `go vet` and `golangci-lint run -c .golangci.yml` over the three packages, and
   `go test -count=1 -tags magictoolstestseam ./internal/config/... ./cmd/mcp-server-magictools ./internal/handler`
   (the callers' tests are in the last two); the plants. No goroutine or timer is planned; if one is added,
   `-race -count=50` with `GOMAXPROCS=2` on the Linux machine.

Exit: no blocker; every decided row tested and seen failing first; every plant CAUGHT.

### Phase 1, pass 2 (2026-12-22): the code review's findings

Added 2026-12-22 after the code review of pass 1 and the owner's rulings ("Bugs plus the three minors
(Recommended)", "Refuse, naming the merge (Recommended)"); the MADR's rows N2, N8, N13d, N15, S4 and S8 are amended and
N16 and N17 are new. The same Files; nothing else changes.

1. Tests first in `splice_test.go`, one per amended or new row as the MADR names them, the review's cases among them
   (`[it's] # owner's ]` keeping its comment; the second save after an LS value). Run on a scratch copy of the pass 1
   tree: each new test or leg FAILs, its failing line quoted in the execution record.
2. The fixes in `splice.go` and `store.go`: the token-start rule for quotes in a flow collection (N2); the yaml.v3
   line breaks in rendering (N8) and in the line split (N16); the append's end found without the S8 checks (S4); the
   equal-value check before a key is edited (N15); one name per shape (S8); S9 before the no-change exit, naming a
   merge (N17).
3. Plants, added to `scripts/plants/0058-splice.json`, each CAUGHT by its row's test on a scratch copy; and the N13c
   and N14 plants re-checked to fail for their own row's reason (tightened in the table above where they did not):

   | Row | Plant |
   | :--- | :--- |
   | N2 (non-ASCII) | the column is converted to a byte offset by counting bytes, not characters (the review's plant) |
   | N2 (quotes) | a quote anywhere in a flow collection opens a quoted scan |
   | N8 (breaks) | only LF and CR select the double-quoted rendering |
   | N16 | the line split counts LF (and CRLF) only |
   | S4 (siblings) | the append's end is found with the S8 checks on the last sibling |
   | N15 (equal values) | the equal-value check is skipped, so an equal key is rewritten |
   | S8 (names) | the non-specific tag check is skipped |
   | N17 | S9 is skipped before the no-change exit |

4. Gates, once each, on one Linux host (`run-on-host --need linux --no-wsl`, as pass 1's deviation): the three
   packages' tests with `-tags magictoolstestseam`, `go vet`, `golangci-lint run -c .golangci.yml`, `gofmt -l`; the
   plants. No goroutine or timer is planned.

Exit: as pass 1; a third pass is a deviation.

## Verification

- The three packages' tests pass on the gate host, with the exit status and the host recorded below.
- `python3 scripts/plant.py scripts/plants/0058-splice.json` reports every case CAUGHT.
- `python3 scripts/check_records.py --check-all` and `npx --yes markdownlint-cli2@0.23.2` over this pair.
- Before the push, the coordinator runs the three-host suite (this record does not; the owner's ruling of 2026-12-20,
  "not every single commit requires that, use that sparingly before pushes").
- S13: the four smokes pass in the owner's PT1 `workflow_dispatch` run of the smoke workflow before the `v1.7.1` tag
  (0045 pass 7, PT1); this record's gate does not run them (they need the release asset, and locally the gate stops the
  live service).

## Rollout

The change ships in `v1.7.1` (0045 RC1), after the coordinator's pre-push three-host run and the owner's PT1 smoke run.
No migration: the splice reads any file today's writer reads, and files already reformatted by earlier saves stay as
they are.

## Rollback

A revert commit restores today's writer; files saved meanwhile stay valid YAML and need no migration.

## Follow-ups

- S12: delete `SaveConfiguration` and `SaveManagedServersAt`, which have no production caller, or route them through
  the splice. Not scheduled.
- N13g: `update_config` on a symlinked path replaces the link with a regular file. Not scheduled.
- The MADR's Consequences: `configuration: {}` (written by N6) is an S8 shape, so a later save into it is refused until
  the file is edited by hand. Not scheduled; raise with the owner if it is met.

## Completion Criteria

| Criterion | Phase | State |
| :--- | :--- | :--- |
| the record reviewed, S8 and S12 ruled, the pair accepted | before Phase 0 | done 2026-12-21 |
| every decided row tested, each seen failing first; every plant CAUGHT | Phase 1 | done 2026-12-21, pass 1; done again 2026-12-22, pass 2 (the code review's rows) |
| the four smokes `ok` with unchanged expectations in the owner's PT1 run (S13) | 0045 Phase 16 step 7 | waiting |

## Execution Record

- 2026-12-21, drafted from 0045's pass 7 (rows F1a and P7). Nothing had run.
- 2026-12-21, record pass 2. The missing-case review's rows recorded as decided rows in the MADR with the owner's
  rulings quoted; this PLAN amended as the owner directed: one plant per row with a test, the gate over
  `./internal/config/...`, `./cmd/mcp-server-magictools` and `./internal/handler`, the `Verification` and `Rollout`
  headings, the three-host pre-push run named as the coordinator's, and S13 named as the owner's PT1 run. MADR
  `accepted`, PLAN `in-progress`.
- 2026-12-21, Phase 0. The Grounding Reference re-read at HEAD `12cb783`: every cited line as stated. A scratch
  yaml.v3 probe outside the tree repeated F5 and F6 (an empty value's column is the character after the colon; a block
  sequence's column is its first `-`; `1.0` renders `1`, `1e-7` renders `1e-07`; a `!!str` node `"true"` renders
  quoted). No difference.
- 2026-12-21, Phase 1, pass 1.
  - Step 1, tests first. `splice_test.go` (new, 20 tests) and the N14 golden in `store_test.go`, run at the base writer
    on a scratch extract of HEAD with a scratch-only compile shim declaring the new names without behaviour
    (`go test ./internal/config -run 'TestApply|TestSplice|TestPatch_|TestStore_'`, exit 1). Red at the base, each with
    its line: S1 `splice_test.go:97: saved bytes differ`; S2 `splice_test.go:114: saved bytes differ`; N9
    `splice_test.go:120` and `:125`, the same; S3 `:173`; S4 and N12 `:182`, `:187`, `:192`, `:200`; S5 `:211`, `:216`,
    and `:225: err=<nil> changed=true file="other: 1\nconfiguration: {}\n"`; S6 and N5 `:234` to `:264`; S7 and N7
    `:286`; S8 `:315: Apply saved; want a refusal` (twelve legs) and `:318: refused with validate candidate failed`
    (the duplicate); S9 `:338: Apply saved; want a refusal. File now: "configuration:\n    logLevel: DEBUG\n"`; S10 and
    N10 `:363` (seven legs); N1 `:378: organization reads back as true (bool), want the string "true"` (and as null,
    int 123, int 83, int 31, float 1000, null), `:384`; N2 `:400`, `:404`, `:410: offset(2, 6) = 0`; N3
    `:421: Apply saved; want a refusal`; N4 `:430`, `:433`, `:436`; N6
    `:444: Apply refused: validate candidate failed: ... could not find expected ':'`; N8 `:457`; N11 `:468`; N13e
    `:512`; N15 `:575: Changed=true for a patch that changes no byte`; D1 `:596: open splice.go: no such file or
    directory`; N14 `store_test.go:183: patched config:`. Green at the base by design (decided-unchanged rows and
    legs, proved by their plants instead): N13a, N13b, N13c, N13f and the duplicate-elsewhere leg of
    `TestApplyEdgeFiles`; N1's `no` leg; N6's intelligence-emptied leg; S11's five existing tests.
  - Step 2, the splice: `splice.go` (new), `patch_yaml.go` (the patch as ordered key operations), `store.go` (the splice
    in place of `yaml.Marshal`; the S9 check after validation). Every row test green.
  - Step 3, plants, `scripts/plants/0058-splice.json`, 32 cases. Run 1 (pick-host chose the Windows laptop, `--need
    any`): 30 of 31 CAUGHT, N13f skipped (POSIX mode, `goos` linux and darwin), S4 FAIL: the plant left `indent` unused
    in `editEntries`, a build error, not a test failure. Deviation 2026-12-21: the S4 plant now writes the appended key
    two spaces deeper than its mapping's keys (table above). Run 2 on the Linux machine, all cases: `32/32 plants
    caught`, exit 0; S4 `splice_test.go:182: Apply refused: ... mapping values are not allowed in this context`, N13f
    `splice_test.go:538: mode after save -rw-r--r--, want 0600`.
  - Step 4, gates, once each, on the Linux machine. Deviation 2026-12-21: `--need linux --no-wsl` in place of
    `--need any`, because `internal/handler` is one of the packages whose tests meet the Go runtime crash on native
    Windows (`0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md`), and run 1 of the plants showed pick-host
    choosing the Windows laptop. `go test -count=1 -tags magictoolstestseam ./internal/config/...
    ./cmd/mcp-server-magictools ./internal/handler`: exit 0 (`ok` for each of the three). `go vet -tags
    magictoolstestseam` over the three: exit 0. `golangci-lint run -c .golangci.yml` (v2.15.0) over the three: exit 0,
    `0 issues.` `gofmt -l` over the five changed Go files: exit 0, no file listed. No goroutine or timer was added, so
    no `-race` run.
  - After the gates: the build met three more shapes the splice cannot place (a list where a mapping is expected, a
    mapping where a value is expected, an explicit `?` key); they were already refused by the code, and three legs were
    added to `TestApplyRefusesUnplaceableShapes` to pin them (MADR S8, dated). The first form of the explicit-key leg
    put the `?` key first, and the refusal named the mapping (`configuration`) whose key indentation could not be
    read, not the key; the leg now puts it second, so it exercises the removal of that key. The final tree was then
    gated again on the Linux machine: the three packages' tests exit 0 (`ok` each), `golangci-lint` exit 0
    (`0 issues.`), `gofmt -l` exit 0 with no file listed, and the plants `32/32 plants caught`, exit 0.
  - HEAD moved during the pass to `906746b` (0045's smoke dispatch commit), which touches no file in this record's
    Scope; the grounding holds. The `docs/README.md` rows for this pair are given as a patch against that HEAD.
  - Not done here: the three-host suite (the coordinator's, before the push) and the four smokes (S13, the owner's PT1
    run). `go.mod` and `go.sum` unchanged (D1). Nothing staged or committed.
- 2026-12-22, a note (records only). Step 4's Linux-only pin (`--need linux --no-wsl`, deviation 2026-12-21) is lifted
  once Amendment 1 of `0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md` lands (Phase 5 of its PLAN):
  the owner ruled on 2026-12-21, "Windows, fix the test then to work around the bug", and that amendment removes the
  hardware faults from the tests that met the runtime crash. From then on this record's three packages
  (`./internal/config/...`, `./cmd/mcp-server-magictools`, `./internal/handler`) run on the Windows laptop too, natively
  through `run-on-host --need windows` (0052 rows W19 and W20). Until it lands, the pin stands.
- 2026-12-22, deviation: Phase 1 pass 2 (2026-12-22). The code review of pass 1 (a read-only review with scratch
  probes outside the tree) found two bugs against decided rows and three minor issues, and raised one open question:
  a quote inside a plain flow item opened a quoted scan (`splice.go:792-797`, also used by the append's end search at
  `:820`), so `[it's] # owner's ]` set to `[x]` saved as `[x]` with the comment deleted and `[it's, b]` was refused
  (N2); the line split and the rendering knew LF and CR only (`splice.go:76-98`, `:882`), so a value saved with a raw
  LS locked later saves out and old files with a raw NEL or a lone CR in a quoted value were refused with "line 4 is
  outside the file" (N8); an append ran the S8 checks on its mapping's unrelated last sibling (`splice.go:808-813`,
  S4); `scoreThreshold: 0.50` set to 0.5 was rewritten `0.5` and a same-items block list lost its item comments while
  reporting a change (N15); `! INFO` and the review's flow case were both named "a multi-line or block scalar" (S8);
  removing a key a `<<` merge supplies returned `Changed=false` with no error (store.go `:83` before `:97`). Owner
  rulings 2026-12-22, quoted: "Bugs plus the three minors (Recommended)" and "Refuse, naming the merge
  (Recommended)". Recorded first as dated amendments of MADR rows N2, N8, N13d, N15, S4 and S8 and new rows N16 and
  N17, with the pass 2 steps and plants above. Files: the same as pass 1's Scope; nothing added.
  - Step 1, tests first. New in `splice_test.go`: `TestShapeNamesAreDistinct`, `TestApplyFlowQuoteInPlainItem`,
    `TestApplyAppendsAfterAnyLastSibling`, `TestApplyCountsYAMLLineBreaks`, `TestApplyRefusesMergedKey`; new legs in
    `TestApplyRefusesUnplaceableShapes`, `TestApplyMultilineValue`, `TestApplyEdgeFiles` and
    `TestApplySameValueNoWrite`. Run on a scratch copy of the pass 1 tree with a scratch-only shim declaring the three
    new shape names (`go test -count=1 -tags magictoolstestseam -run 'TestApply|TestSplice|TestShape|TestPatch_|TestStore_'
    ./internal/config`, exit 1). Red at the base, each with its line: S8 `splice_test.go:327: refused for
    "configuration.logLevel" (a multi-line or block scalar), want ... (a block scalar)` (both block-scalar legs), the
    same line `want ... (an explicit tag)` for `! INFO`, and `want "configuration" (a value on the line after its key)`;
    `:339: block "a block scalar", multi-line "a multi-line or block scalar"`; the non-specific tag on a list (added
    after the first run, red on its own run) `:322: Apply saved; want a refusal. File now:
    "configuration:\n  pinnedServers: [x]\n"`; N2 `:360: saved bytes differ` (the comment deleted), `:364` and `:376:
    Apply refused: ... cannot save configuration.pinnedServers: it is written as a multi-line or block scalar`; S4
    `:399: Apply refused` for all ten sibling legs (anchor, alias, explicit tag, a multi-line or block scalar for the
    other seven, `configuration.servers.args` an anchor); N16 `:414: Apply refused: splice candidate YAML failed: line
    4 is outside the file` (lone CR, NEL, LS, PS) and `:418` (the append after an LS ending); N17 `:428: Apply saved;
    want a refusal. File now: "base: &b\n  logLevel: INFO\nconfiguration:\n  <<: *b\n"` and `:438: Apply refused: ...
    cannot save configuration.<<: it is written as an alias`; N8 `:582: saved bytes differ` (LS, PS), `:587` (the list
    item), `:606: second save: ... cannot save configuration.intelligence.provider: it is written as a multi-line or
    block scalar` (the review's lockout); N17's no-change leg `:661: Apply saved; want a refusal`; N15 `:741:
    Changed=true for a patch that changes no byte` (`0.50`, the block list with item comments, the flow list) and
    `:757: saved bytes differ` (the mixed leg). Green at the base by design, pinning behaviour the fixes must keep:
    S8's multi-line quoted flow item; N2's quoted items with `]` and `#` and the quoted value after a quoted key's
    colon; N8's NEL leg (yaml.v3 already chose double quotes); N15's int token set to the equal float.
  - Step 2, the fixes, in `splice.go` and `store.go` only: `flowEnd` opens a quote only at a token start (N2);
    `lineBreaks` (LF, CR, NEL, LS, PS) selects the double-quoted rendering for values and list items and refuses a
    token still holding a raw break (N8); `newSource` splits lines at every yaml.v3 break through `breakLen` (N16);
    `appendToMapping` finds the end through `mappingEndLine` and `extentEnd`, which measure without the S8 checks (S4);
    `replaceValue` keeps the old bytes when `sameAsOld` (N15); `shapeBlockScalar`, `shapeMultiline` ("a multi-line
    scalar"), `shapeValueNextLine`, and a `!` at the token's start refused as `shapeTag` (S8); in `Apply`, S9 also runs
    before the no-change exit, and `checkSplicedValues` names `shapeMerge` when a mapping on the differing path holds a
    `<<` key (N17). Every row test green on this macOS machine (`internal/config`, 139 PASS lines, no FAIL or SKIP). The
    review's three probe files, rerun on a scratch copy of the fixed tree, now show the comment kept, the second save
    accepted, the sibling appends placed, `0.50` kept with `Changed=false`, and the merge removal refused naming the
    merge.
  - Step 3, plants, `scripts/plants/0058-splice.json`, 40 cases (the pass 1 file amended by a scratch generator that
    checks every anchor occurs once). Re-checked against the pass 1 run: the N14 plant had failed on S9 (`store_test.go:170:
    ... does not match the patch at configuration.logLevel`), and the N13c plant on the N13b check's message (`refusal
    "existing config is not a valid YAML mapping", want "parse existing YAML failed"`), neither for its own row's reason;
    both tightened (table above). Re-anchored for pass 2's code: S8's tag plant also drops the new `!` check (else the
    `!!str` leg is still refused as a tag), S9's anchor includes its comment (the S9 call now occurs twice), and N8's
    two anchors follow `lineBreaks`. Added: N2 (non-ASCII, the review's byte-counting plant), N2 (quotes), N8 (breaks),
    N16, S4 (siblings), N15 (equal values), S8 (names) and N17. Run on the Linux machine: `40/40 plants caught`, exit
    0; N14 now `store_test.go:183: patched config:` (the golden), N13c now `splice_test.go:662: Apply saved; want a
    refusal. File now: "configuration:\n  logLevel: DEBUG\n"` (the tab-indented file saved), N2 non-ASCII
    `splice_test.go:523: offset(2, 6) = 8, <nil>; want byte 9`, N2 quotes `:361: saved bytes differ`, N8 breaks `:583:
    saved bytes differ`, N16 `:415: ... line 4 is outside the file`, S4 `:400: ... configuration.custom: it is written
    as an anchor`, N15 `:742: Changed=true for a patch that changes no byte`, S8 `:328: refused for
    "configuration.logLevel" (a multi-line scalar), want ... (an explicit tag)`, N17 `:429: Apply saved; want a
    refusal`.
  - Step 4, gates on the Linux machine (`run-on-host --need linux --no-wsl`). The first `golangci-lint` run failed,
    exit 1: `internal/config/splice.go:1186:16: Error return value is not checked (errcheck)`, the ignored error of
    `findEntry` in the new `underMerge`; fixed in the code (a duplicated `<<` key also counts as a merge), and the
    final tree was gated once each: `go test -count=1 -tags magictoolstestseam ./internal/config/...
    ./cmd/mcp-server-magictools ./internal/handler` exit 0 (`ok` each); `go vet -tags magictoolstestseam` over the
    three exit 0; `golangci-lint run -c .golangci.yml` over the three exit 0, `0 issues.`; `gofmt -l` over the five
    changed Go files exit 0, no file listed; the plants as above. No goroutine or timer was added, so no `-race` run.
  - Not done here: the three-host suite (the coordinator's, before the push) and the four smokes (S13, the owner's PT1
    run). `go.mod` and `go.sum` unchanged (D1). Nothing staged or committed.
