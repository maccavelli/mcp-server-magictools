---
status: "superseded by 0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md"
date: 2026-12-17
decision-makers: repository owner
consulted: "the owner's instruction of 2026-12-17 to resolve the publisher after choosing option 1 on 0053 row W1; 0053-MADR row R12; 0042-MADR rows S8 and S9; 0027-MADR F9; go-selfupdate-lib docs/guides/migrating-from-mcplib-selfupdate.md section 3, read 2026-12-17; mcplib publish-selfupdate-release.yml at 8d4d89ff (v1.4.1); go-selfupdate-lib publish-selfupdate-release.yml at v1.26.4 (peeled 70358cb2fdef26c66c2e7fb1d16d0829f44c409b)"
informed: "0053, which must not carry this edit; mcp-server-recall and mcp-server-socratic-thinker, which still call the same mcplib pin and are not in this decision"
---

# Retarget the release publisher from mcplib's workflow to go-selfupdate-lib's

Superseded by [0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md](0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md). The one-line retarget below was accepted and not built. Do not implement from this file.

## Context and Problem Statement

MagicTools publishes a tag by calling mcplib's reusable workflow at a frozen
commit. That call is not a Go import. [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md)
row R12, ruled 2026-12-17, keeps the pin out of the runtime change. This
record decides where the publisher lives after that.

The called file is
`maccavelli/mcplib/.github/workflows/publish-selfupdate-release.yml` at
`8d4d89ff34ff79c1ed65f223cc3d83b3ec0550aa`, commented as mcplib v1.4.1
(`.github/workflows/ci.yml:530`). That commit is the workflow's last change
(`git log` of the file ends there). Tags `v1.4.1`, `v1.5.0` and `v1.6.0`
all contain it. The file is 160 lines. It has no `setup-go`, no `go`
command and no `GOTOOLCHAIN`. It interpolates `${{ github.ref_name }}` into
the shell before the tag check (line 45 of that file). It uploads with an
unquoted `$(find staging -type f -print | sort)`. It publishes with
`gh release edit --draft=false` and no latest-flag rule.

go-selfupdate-lib rehomed that workflow. Its
`docs/guides/migrating-from-mcplib-selfupdate.md` section 3 says the caller
changes the `uses:` line, deletes `bridge-release` if present, and keeps
the four inputs. This repository's job already passes only those four, and
does not pass `bridge-release` (`ci.yml:531-535`):

* `artifact-name: magictools-release-${{ github.ref_name }}`
* `products-json: '["mcp-server-magictools"]'`
* `platforms-json` with `os` and `arch` only, three objects, no `format`
* `extra-assets-json: '["install.sh","install.ps1"]'`

The guide's stricter name rule accepts both extra assets. `sha256sum`
output, which `ci.yml:217` writes, satisfies the checksum parse. A platform
object without `format` is a bare binary, which is what this job stages.
`sign` defaults to false, so no signing secret is required.

The successor pin the guide names is
`maccavelli/go-selfupdate-lib/.github/workflows/publish-selfupdate-release.yml`
at `70358cb2fdef26c66c2e7fb1d16d0829f44c409b`, the peeled commit of tag
`v1.26.4`. At that tag the workflow passes the tag in `TAG`, not by shell
interpolation (`:240`), uploads with a null-delimited `find` (`:360` area),
and asks `scripts/release-latest-flag.sh` before a stable tag becomes
latest. Those are the fixes in its 0003-MADR D5 and D8 and its 0010-MADR D9.

[0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md)
row S9 decided "no edit" of this pin for the Go-pin change, because the
workflow has no Go step. Row S8 left the Go module
`go-selfupdate-lib v1.26.3`. Neither row chose a publisher. This record
does not bump `go.mod`. Calling a workflow at `v1.26.4` is not requiring
that module at `v1.26.4`.

[0027-MADR-make-the-installers-honour-the-canonical-release-contract.md](0027-MADR-make-the-installers-honour-the-canonical-release-contract.md)
F9 records that `gh attestation verify` on the v1.5.0 binary passes only
with `--signer-repo maccavelli/mcplib`. A search of `scripts/` finds no
`signer-repo`, `signer-workflow` or `verify-provenance`. The installers do
not check the signer. Releases already published keep the old signer.
Releases published after the retarget are signed by the go-selfupdate-lib
workflow.

`mcp-server-recall` and `mcp-server-socratic-thinker` call the same mcplib
SHA. They are not this repository's change.

## Decision Drivers

* The pin in force has defects the successor already fixed, and mcplib has not shipped a newer copy of the file.
* The call this repository already makes is the call the successor's migration guide accepts without new inputs.
* The attestation signer changes. Old tags do not. The installers do not check it.
* 0053 must not carry this edit. A tag-only job does not belong in the runtime change.
* `go.mod`'s `go-selfupdate-lib v1.26.3` stays. 0042 S8 is not reopened.
* This repository does not fork the release scripts. The successor keeps them so a copy cannot drift.

## Considered Options

* Retarget the `uses:` line to go-selfupdate-lib `v1.26.4`'s peeled commit, in its own change, not in 0053
* Keep the mcplib `v1.4.1` pin permanently
* Copy the workflow and its scripts into this repository

## Decision Outcome

Chosen option: "Retarget the `uses:` line to go-selfupdate-lib `v1.26.4`'s peeled commit, in its own change, not in 0053", because the successor is the maintained publisher, this job's inputs already match it, and the frozen pin still has the injection, upload and latest-flag defects that successor fixed. The owner instructed, 2026-12-17, that the publisher question be resolved after option 1 on 0053. No row is open.

The `publish` job's `uses:` line becomes:

```text
maccavelli/go-selfupdate-lib/.github/workflows/publish-selfupdate-release.yml@70358cb2fdef26c66c2e7fb1d16d0829f44c409b # v1.26.4
```

The `with:` block is unchanged. `bridge-release` is not added. `sign` is not set. `go.mod` and `go.sum` are not edited. 0053's change does not contain this line. The first root `v*` tag after the retarget is the live check. It cannot be run before that tag.

A verify command for a release published after the retarget uses `--signer-repo maccavelli/go-selfupdate-lib`. A release published before it keeps `--signer-repo maccavelli/mcplib`, as 0027 F9 recorded for v1.5.0. The installers gain no provenance check in this decision.

### State table

| ID | Input or state | Outcome | Test |
| :--- | :--- | :--- | :--- |
| P1 | The `publish` job's `uses:` line | decided — the go-selfupdate-lib SHA above, commented `v1.26.4`. The mcplib SHA is absent from `.github/workflows/` | `TestPublishWorkflowPin`. Plant: the mcplib SHA restored fails |
| P2 | `with:` inputs | decided — the four inputs at `ci.yml:531-535`, unchanged. No `bridge-release`, no `sign`, no `prerelease-channels-json` | `TestPublishInputsUnchanged`. Plant: `bridge-release: false` added fails |
| P3 | `go.mod` / `go.sum` | decided — no edit. `go-selfupdate-lib` stays `v1.26.3` (0042 S8) | `git diff --exit-code -- go.mod go.sum` on the retarget commit. Plant: a `require` of `v1.26.4` fails |
| P4 | A release already published | decided — not republished, not re-attested. Its signer stays mcplib's workflow | out of scope for a test that would mutate a release. The PLAN records that no `gh release` command runs |
| P5 | The next root `v*` tag | decided — that tag's publish job is the live check. A tag-only job cannot be proven before the tag | the execution record of that tag run, when the owner pushes the tag. Not a gate of the commit |
| P6 | 0053's change | decided — does not contain this edit (0053 R12) | 0053's `TestPublishPinUnchanged`, on 0053's tree. This record's commit is a different change |
| P7 | recall and socratic-thinker | out of scope — their pins are their repositories' | — |
| P8 | Provenance flags on the installers | decided — not added. `scripts/` has none today. A user who verifies a new release uses the go-selfupdate-lib signer; 0027's recorded command remains the command for tags published before this change | `git grep` of `scripts/` for `signer-repo` stays empty. Plant: a `--signer-repo` line added to `install.sh` fails |

## Consequences

* Good, because the publisher that still receives fixes is the one this job calls, and the four inputs do not have to be redesigned to get there.
* Good, because a tag name is no longer pasted into the shell of the called workflow, and a backport tag is not marked latest by accident.
* Bad, because a release published after the retarget fails 0027 F9's verify command as written. The command for those releases names go-selfupdate-lib. The installers do not run either command.
* Bad, because the live check is a tag push. The commit can prove the pin and the inputs. It cannot prove GitHub accepted the called workflow.
* Neutral, because `go.mod` does not move, and 0053 does not grow a CI edit.

### Confirmation

* `TestPublishWorkflowPin` and `TestPublishInputsUnchanged` fail on today's tree and pass on the retarget.
* `go.mod` and `go.sum` are unchanged in that commit.
* The next root `v*` tag's publish job exits 0. Until that tag exists, this record's PLAN is not `complete`.
* 0053's diff, when it lands, still has the mcplib SHA if it lands first, or this record's SHA if this record lands first. Each record's test matches the tree it is written against. They do not land in one commit.

## Pros and Cons of the Options

### Retarget the `uses:` line to go-selfupdate-lib `v1.26.4`'s peeled commit, in its own change, not in 0053

* Good, because the migration guide describes this call, and the defects in the frozen file are fixed at that commit.
* Good, because the signer change is one line, reviewed on its own, and old releases are left alone.
* Bad, because verify instructions for new releases differ from 0027 F9, and the first proof is a real tag.

### Keep the mcplib `v1.4.1` pin permanently

* Good, because nothing in the publish path changes, and 0027 F9's command stays true for every future tag.
* Bad, because the file will not receive the injection fix, the upload fix, or the latest-flag fix. mcplib's later tags did not change it. Those defects sit on the only job that publishes a release.

### Copy the workflow and its scripts into this repository

* Good, because a grep for `mcplib` in `.github/` would then be empty, and the signer would be this repository.
* Bad, because the scripts exist in the called repository so a copy cannot drift, and this repository would then maintain a publisher go-selfupdate-lib already maintains. The signer change is larger than a retarget, and 0027's command matches neither old nor new without a third update.

## More Information

0042 S9 is not superseded as a Go-pin ruling. It decided not to edit this line while moving the Go version. This record is the publisher decision that ruling did not take.

The retarget does not adopt go-selfupdate-lib's `build-selfupdate-release.yml`. This repository already builds and stages its own release. Only the publish call moves.
