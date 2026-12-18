---
status: accepted
date: 2026-12-17
decision-makers: repository owner
consulted: "the owner's request of 2026-12-17 to adopt a publisher better than mcplib's, assessed against magic-cli-remote at its build and publish jobs (ci.yml:791-824) and 0205-MADR, and prepare-commit-msg at ci.yml:105-139 and selfupdate-release.json; go-selfupdate-lib v1.26.3 (peeled 1dffdc9dee24a7534513dc51c9039408be37c09b) and v1.26.4 (peeled 70358cb2fdef26c66c2e7fb1d16d0829f44c409b), docs/guides/building-releases.md sections 4, 5, 7 and 13; this repository's ci.yml:132-219, :437-535, cmd/mcp-server-magictools/update.go, scripts/install.sh and scripts/install.ps1; 0042-MADR S8; 0027-MADR; 0053-MADR R12; 0054-MADR, superseded here before it was built"
informed: "fleet consumers that will ship their own binaries; 0053, which must not carry this edit"
---

# Adopt go-selfupdate-lib's release pipeline, and retire the hand-rolled publisher

Supersedes [0054-MADR-retarget-the-release-publisher-to-go-selfupdate-lib.md](0054-MADR-retarget-the-release-publisher-to-go-selfupdate-lib.md). That record's one-line retarget was accepted and not built. This record replaces it.

## Context and Problem Statement

MagicTools still builds, checksums, stages and publishes a release by hand, then calls mcplib's frozen publish workflow. The product already imports `go-selfupdate-lib v1.26.3` for the update command and the service lifecycle. The owner asked for the publisher those two sibling products actually run, and for the hand-rolled pieces to go.

The two references do not do what the request named. Neither signs a release. Neither ships archives.

| Fact | magic-cli-remote | prepare-commit-msg | this repository |
| :--- | :--- | :--- | :--- |
| Module | `go-selfupdate-lib v1.26.4` (`go.mod:14`) | `v1.26.3` (`go.mod:7`) | `v1.26.3` (`go.mod:18`) |
| Build workflow | `build-selfupdate-release.yml@70358cb` (`ci.yml:797`) | `@1dffdc9` (`ci.yml:118`) | none. The `go` job cross-builds, writes `SHA256SUMS` (`ci.yml:210-219`) and stages `install.sh` |
| Publish workflow | `publish-selfupdate-release.yml@70358cb`, inputs from `needs.build.outputs` (`ci.yml:818-824`) | `@1dffdc9`, same shape (`ci.yml:133-139`) | mcplib `@8d4d89ff`, inputs written in the job (`ci.yml:530-535`) |
| Spec | `internal/updateclient/selfupdate-release.json`, `"packaging": "binary"` | `selfupdate-release.json`, `"packaging": "binary"` | none. Platforms are a Go slice in `update.go:24-28` |
| `sign:` | absent | absent | absent |
| Signing decision | 0205-MADR, option N2: do not sign while releases stay immutable; restrict `v*` tags | no `sign` input | none |
| Rehearsal | build runs on a tag or `workflow_dispatch` only, because an APK extra is staged with it | build has no `if`; publish runs only when `rehearsal == 'false'` | no rehearsal |

`git diff --stat v1.26.3 v1.26.4` over the two workflow files is empty. The pin difference is the module version, not the publisher.

go-selfupdate-lib can sign `SHA256SUMS` as `SHA256SUMS.note` (`building-releases.md` section 13) and can pack each platform as an archive (section 7). Both are opt-in. magic-cli-remote's 0205-MADR records why a single-owner repository that already requires immutable releases does not sign: a stolen tag-push account can change the workflow and read the signing secret. Archives change the asset names the updater selects. Neither reference has taken that change.

This repository's updater is already the library (`update.go:38-77`), but the platform list and the asset selector are handwritten beside the CI JSON. The installers are handwritten (`scripts/install.sh`, 263 lines; `scripts/install.ps1`, 345 lines) and carry [0027-MADR-make-the-installers-honour-the-canonical-release-contract.md](0027-MADR-make-the-installers-honour-the-canonical-release-contract.md). The library generates installers from a spec, with `--verify-attestation` opt-in (its 0014-MADR).

`fleet/` is a library module. It ships no binary, imports no `go-selfupdate-lib`, and its tags are `fleet/vX.Y.Z` module tags, not product releases. HFSC and CSSA, when they exist, are packages in that module. A server that later ships a binary adopts this product pattern in its own repository. This record does not add a publisher to `fleet/`.

## Decision Drivers

* One spec should name the product, the platforms and the installer. CI and `update` should read it, not each keep a copy.
* The build recipe should be rehearsed before a tag, and the publish job should take its inputs from that build's outputs.
* The publish job should be the library's, which waits for immutability, attests, refuses `--clobber`, and refuses a tag that already has a release.
* 0042 S8 left the Go module at `v1.26.3`. The workflow files do not differ at `v1.26.4`. The pin follows the module, as prepare-commit-msg does.
* Signing and archives are real library features. The references that were named as the model do not use them, and the threat signing covers is not one this repository has measured beyond what 0205 already wrote.
* 0027's installer contract is not dropped in order to delete two scripts.
* 0053 does not carry this edit (its R12).
* `fleet/` does not become a product.

## Considered Options

* The reference pipeline: a release spec, the library build workflow, the library publish workflow fed from build outputs, generated installers once they meet 0027, and the updater reading the spec. No note signing. No archives. Pin `v1.26.3`.
* That pipeline, plus `sign: true` and `"packaging": "archive"`
* Keep the hand-rolled build and only retarget the publish `uses:` line (0054)

## Decision Outcome

Chosen option: "The reference pipeline: a release spec, the library build workflow, the library publish workflow fed from build outputs, generated installers once they meet 0027, and the updater reading the spec. No note signing. No archives. Pin `v1.26.3`.", because that is what both named products run, the workflow files at `v1.26.4` are the same, and signing or archives would be a second product decision the references refused. The owner asked, 2026-12-17, for that publisher and for the hand-rolled path to go. No row is open.

What is adopted, for the MagicTools binary only:

* A `selfupdate-release.json` with one product, `mcp-server-magictools`, package `./cmd/mcp-server-magictools`, the three platforms already in `update.go:24-28`, `"packaging": "binary"`, and an installer block whose hooks call the existing service setup and uninstall commands. The exact hook arguments are read from those commands in the PLAN's first step. A hook that does not exist is not invented.
* CI calls `build-selfupdate-release.yml` and `publish-selfupdate-release.yml` at `1dffdc9dee24a7534513dc51c9039408be37c09b`, commented `v1.26.3`. Publish `with:` is only the build job's outputs, as both references write it. Publish runs only when `rehearsal` is `false`. The build job has no tag-only `if`, so a branch push rehearses it. That is prepare-commit-msg's shape. magic-cli-remote's tag-only build exists because of an APK extra this repository does not have.
* The hand-rolled cross-build, `SHA256SUMS` script, staging copies and the mcplib `uses:` line leave in that change. `go.mod` is not bumped.
* `update.go` stops keeping its own platform slice and `NewExactAssetSelector` once the spec's selector is what the library's spec API returns. The managed installer and the service lifecycle stay. They are already the library.
* Generated `install.sh` and `install.ps1` replace `scripts/install.sh` and `scripts/install.ps1` only when a parity test shows 0027's decided refusal rows still refuse. If a row would start succeeding, the scripts stay as extras and the phase stops. Deleting them to finish the port is not allowed.
* Note signing is not adopted. Revisit when this repository serves releases from a host that is not an immutable GitHub release, or when a tag ruleset is not in force and a stolen token is the threat being closed. That is magic-cli-remote 0205's condition, applied here. Archives are not adopted. `"packaging": "binary"` matches every release this updater can select today. An archive release is a later record, because it changes asset names.
* Before the first tag on this pipeline, immutable releases are on for this repository, and a tag ruleset limits `v*` creation to the owner. Those are repository settings. The publish job fails closed if the release is not immutable within 120 seconds. This record cannot flip the setting from the tree.
* `fleet/` gains no workflow, no spec and no `go-selfupdate-lib` requirement. A later server that ships a binary copies this pattern in its own repository. It does not import a publisher from `fleet/`.

### State table

| ID | Input or state | Outcome | Test |
| :--- | :--- | :--- | :--- |
| A1 | The publish `uses:` line | decided — go-selfupdate-lib at `1dffdc9dee24a7534513dc51c9039408be37c09b`, comment `v1.26.3`. The mcplib SHA is absent | `TestPublishWorkflowPin`. Plant: the mcplib SHA restored fails |
| A2 | Publish inputs | decided — taken from `needs.build.outputs`, not a literal JSON copy. No `sign`, no `bridge-release` | `TestPublishInputsFromBuild`. Plant: a literal `products-json` fails |
| A3 | The build job | decided — `build-selfupdate-release.yml` at the same SHA, `spec-path` pointing at the spec, no tag-only `if` | `TestBuildWorkflowRehearses`. Plant: `if: github.ref_type == 'tag'` on that job fails |
| A4 | `go.mod` | decided — stays `go-selfupdate-lib v1.26.3` (0042 S8). The workflow pin matches that tag's peeled commit | `git diff --exit-code -- go.mod go.sum` except if tidy moves nothing. Plant: a require of `v1.26.4` fails |
| A5 | Signing | decided — not set. No `selfupdate-signing` environment is created by this change | `TestPublishInputsFromBuild` rejects `sign:`. Plant: `sign: true` fails |
| A6 | Packaging | decided — `"packaging": "binary"`. No `format` on a platform | `TestReleaseSpecIsBinary`. Plant: `"packaging": "archive"` fails |
| A7 | Platforms | decided — linux/amd64, darwin/arm64, windows/amd64, the set `update.go:24-28` already freezes. The updater reads them from the spec | `TestUpdaterPlatformsMatchSpec`. Plant: a fourth platform in the Go slice fails |
| A8 | Hand-rolled installers | decided — replaced only if 0027's refusal rows still refuse on the generated scripts. Otherwise they stay, named as extras, and the phase stops | `TestInstallerParity0027`. Plant: a generated script that accepts an ambiguous `SHA256SUMS` fails |
| A9 | A release already published | decided — not republished. Its signer stays the mcplib workflow (0027 F9) | no `gh release` command in the change. The PLAN records that |
| A10 | Immutable releases off | decided — the first tag's publish job fails closed. The setting is turned on before that tag, by the owner, not by this commit | the tag run's log, recorded when the owner pushes it. Not a gate of the commit |
| A11 | `fleet/` | out of scope — a library module. No publisher, no new requirement | `fleet/go.mod` unchanged. Plant: a `go-selfupdate-lib` require added there fails the fleet boundary check's expectation that this change does not edit it |
| A12 | 0053's change | decided — does not contain this edit | 0053's `TestPublishPinUnchanged` on 0053's tree |
| A13 | Signing later, or archives later | out of scope — a later record, under A5 and A6's revisit conditions | — |

## Consequences

* Good, because the recipe that publishes is the recipe a branch push already rehearsed, and the publish inputs cannot drift from the spec.
* Good, because the frozen mcplib workflow, including its shell interpolation of the tag, leaves the publish path.
* Bad, because the first proof that GitHub accepted the called workflow is a real tag, and that tag also proves the immutable-releases setting.
* Bad, because 0027's scripts may not be deletable in the same change. The parity gate can stop that half without stopping the pipeline.
* Neutral, because note signing and archives remain available and unused, which is the references' state, not a missing feature this record forgot.

### Confirmation

* `TestPublishWorkflowPin`, `TestPublishInputsFromBuild`, `TestBuildWorkflowRehearses`, `TestReleaseSpecIsBinary` and `TestUpdaterPlatformsMatchSpec` fail on today's tree and pass on the change.
* `TestInstallerParity0027` either passes and the handwritten scripts are gone, or it fails, the scripts remain, and the execution record says which 0027 row the generated script missed. It does not pass by deleting the assertion.
* `go.mod` still requires `v1.26.3`. `fleet/go.mod` is untouched.
* The next root `v*` tag's publish job exits 0 and the release is immutable. Until that tag, the PLAN is not `complete`.

## Pros and Cons of the Options

### The reference pipeline

* Good, because both products named as the model run it, and the module pin does not have to move to get the same workflow bytes.
* Good, because a rehearsal catches a bad spec before a tag, and publish cannot invent its own platform list.
* Bad, because installer replacement can stop on 0027, and the live check is a tag.

### That pipeline, plus signing and archives

* Good, because a signed note and an archive unpack are stronger checks than a checksum over a bare binary, on paper.
* Bad, because neither reference does it. Signing needs keys, an environment and a trust-on-upgrade hop, and magic-cli-remote's 0205-MADR found it does not cover a stolen tag-push account. Archives change the asset names every current updater selects. Both are reversible later. Neither belongs in the change that removes the frozen publisher.

### Keep the hand-rolled build and only retarget the publish line

That is 0054, superseded before it was built.

* Good, because the diff is one line.
* Bad, because the build, the checksum, the staging and the platform list stay handwritten, which is the publisher the owner asked to leave.

## More Information

0042 S8 is not reopened. 0054's accepted text is history. Implement from this record.

The service lifecycle in `cmd/mcp-server-magictools/service_*.go` is already `go-selfupdate-lib`. This record does not move it again.
