---
status: accepted
date: 2026-12-05
decision-makers: repository owner
consulted: "this repository at 7f7d955; spf13/viper v1.21.0 and go-viper/mapstructure v2.4.0 module source"
informed: "operators who edit config.yaml or call update_config"
---

# Replace `squeezeLevel` with an explicit `maxResponseTokens` setting

## Context and Problem Statement

GitHub issue #2 of this repository, finding M7: the generated config template
describes `squeezeLevel` as "the maximum concurrent sub-server requests made
during Socratic DAG pipeline generation" (`internal/config/templates.go:62-66`).
The code instead maps it to `MaxResponseTokens`, which `transformToHybrid` uses
only as the inline budget for the `json:data` block: `maxTokens × 4` characters
(`internal/handler/proxy_handlers.go:434-455`; callers at
`proxy_service.go:529,559`). It has nothing to do with concurrency.

Re-verification at `7f7d955` found more contradictions:

| Finding | Evidence |
| :--- | :--- |
| The level-to-budget mapping exists twice | runtime `UpdateConfigValue` (`internal/config/config.go:952-982`) and boot `LoadFromViper` (`:1284-1302`) |
| Level 0 differs between boot and runtime | boot sets `MaxResponseTokens = 0` (`:1297-1299`), then `Load` turns 0 into 800 (`:619-622`); runtime sets 0 (`:964-966`), and `transformToHybrid` turns 0 into 1000 (`proxy_handlers.go:435-438`). Both set `NoOptimize`, which turns off description minification at sync (`internal/client/sync_helpers.go:130`), not the response stage |
| The default is stated three ways | viper default level 3 (`config.go:572`); omitted gives 800 (`:1303-1306`); the comment says "Level 3 (800 tokens)" (`:619`), while level 3 maps to 1400 (`:1291-1292`) |
| Two knobs for one value | `maxResponseTokens` is already a config key (`config.go:288`), read by the JSON overlay (`:1091-1093`), but the `squeezeLevel` presets overwrite it. `update_config` cannot set it: it is missing from the supported keys (`:1064`) and from the schema enum (`internal/handler/inventory.go:271`) |

The owner ruled on 2026-12-05 to replace the preset knob with the explicit
setting, and gave the standing rule "we do not need to design for backwards
compatibility. always be forward-thinking and consider future-proof
solutions."

### How the loaders treat unknown keys today

Both config sources drop unknown keys silently:

* `LoadFromViper` decodes `config.yaml` with `v.Unmarshal(&ide)` and no options
  (`config.go:1075`). viper v1.21.0 builds that decoder with only
  `WeaklyTypedInput` and a decode hook (`viper.go:986-990`), so mapstructure's
  `ErrorUnused` stays false. mapstructure v2.4.0 reports unused keys only when
  `ErrorUnused` is set (`mapstructure.go:1601`), but it records them in
  `Metadata.Unused` (`mapstructure.go:327-339`) whenever the caller passes a
  `Metadata`. viper accepts such an option (`DecoderConfigOption`,
  `viper.go:92`). viper lowercases keys, so the names it reports are lowercase.
* The IDE `mcp_config.json` overlay decodes with `encoding/json` (`config.go:6`,
  `:1087-1096`), which ignores unknown fields and has no report of them. The
  overlay reads only `mcpServers` and the `configuration` object (`:1090-1102`).
* Every viper default under `configuration.*` (`config.go:572-596`) has a matching
  `ConfigurationBlock` field (checked on 2026-12-05: 25 defaults, 0 without a
  field), so defaults cannot appear as unknown keys.
* `SaveConfiguration` re-reads the file as a `yaml.Node` tree and sets only the
  keys it knows (`config.go:693-730`). Once the `squeezeLevel` lines at
  `:723-726` are deleted, a stale `squeezeLevel:` line stays in the file.

### Unset versus zero

`MaxResponseTokens` is a plain `int` with `omitempty` (`config.go:288`). The
overlay copies it only when it is non-zero (`:1091`), and `Load` replaces 0 with
800 (`:620-622`). Today an absent key and an explicit `0` are the same value. The
owner's T7 ruling makes the field an optional integer so the two differ, as
`SqueezeLevel *int` (`:289`) already does.

## Decision Drivers

* One knob, named for what it sets, with the same meaning at boot, at runtime and in the docs.
* No backward-compatibility engineering: no alias, no migration, no tolerance
  code for the old key (owner ruling).
* An invalid value is rejected the same way wherever it enters, with an error
  that names the limit.
* A key the gateway does not read is reported, not silently dropped.

## Considered Options

* Truthful docs and one mapping function, keeping `squeezeLevel`
* Replace `squeezeLevel` with an explicit `maxResponseTokens` setting
* Correct the documentation text only
* For unset versus off (T7): an optional integer; a separate boolean key; a `-1` sentinel
* For values above the cap: reject; accept and document; clamp to the cap
* For unknown keys: load and warn; fail the load; ignore silently (today)

## Decision Outcome

Chosen option: "Replace `squeezeLevel` with an explicit `maxResponseTokens`
setting", by owner ruling on 2026-12-05. This was not the option the draft
recommended. It removes the second knob outright and makes the budget a number
an operator sets directly. The owner also ruled on unset versus off, the
default, the cap and unknown keys on the same date. Each ruling is a row below.

`maxResponseTokens` is an optional integer:

* Absent: 5000 tokens.
* `0`: optimisation off, at boot and at runtime alike. That means no rendering
  (every call treated as bypass) and description minification off.
* `1`–`6000`: the inline `json:data` budget in tokens (× 4 characters).
* Anything else: rejected with an error naming the key and, above the cap, the
  6000-token / 24,000-byte cap.

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| T1 | owner ruling MT-M7 | decided 2026-12-05, decision-maker: owner — "Replace it with an explicit maxResponseTokens setting" | rows T2, T4–T6, T8–T10 | — |
| T2 | `squeezeLevel` anywhere in code or schema | decided — removed: the struct field (`config.go:289`), `SqueezeLevelState` (`:390`), the viper default (`:572`), both preset mappings (`:952-982`, `:1284-1302`), save (`:723-726`), the runtime patch (`internal/config/patch.go:83`, `patch_yaml.go:29`, `internal/handler/diagnostic_handlers.go:284-288`), the watcher (`internal/config/watcher.go:203`), the store (`internal/config/store.go:129`), the `update_config` enum and description (`inventory.go:271,287`), and the template (`templates.go:62-66`) | `TestUpdateConfigRejectsSqueezeLevel` (unsupported-key error); `TestUpdateConfigSchemaHasNoSqueezeLevel` | keep `squeezeLevel` in the enum |
| T3 | `config.yaml` still carries `squeezeLevel` | decided — no alias, no migration; the value is not read. It is an unknown key like any other, so U1 applies (warned once, listed in `self_check`), and the line stays in the file | `TestUnknownYAMLKeyWarnedOnce` (fixture with `squeezeLevel: 3`) | read it as an alias |
| T4 | `maxResponseTokens` absent (owner ruling) | decided 2026-12-05, decision-maker: owner — "change the default from 1400 to 5000". An absent key gives 5000, from one `ResolveMaxResponseTokens` used at boot and at runtime; the 800 at `:620-622` and `:1305`, and the `:619` comment, go | `TestMaxResponseTokensDefault` (absent → 5000, through the viper path and through the JSON overlay) | 1400 |
| T5 | `maxResponseTokens` set to an integer N, 1 ≤ N ≤ 6000 | decided — the inline `json:data` budget is N tokens (N × 4 characters), the same at boot and through `update_config`; saved by `SaveConfiguration` | `TestMaxResponseTokensBootEqualsRuntime`, `TestMaxResponseTokensSaved` | runtime stores the value without applying it |
| T6 | negative, fractional or non-numeric value | decided — rejected at boot and at runtime with the same message naming the key | `TestMaxResponseTokensInvalid` (cases -1, 2.5, "abc", at boot and runtime) | accept and clamp |
| T7 | unset versus off (owner ruling) | decided 2026-12-05, decision-maker: owner — "Make it an optional integer: absent gets the default, 0 means off (Recommended)". The field becomes `*int`; the overlay copies it when present (replacing the `!= 0` test at `:1091`); explicit `0` sets `NoOptimize` and makes the response stage treat every call as bypass, at boot and at runtime; `transformToHybrid`'s 0-to-1000 fallback (`proxy_handlers.go:435-438`) goes | `TestOptimisationOffSameAtBootAndRuntime`, `TestAbsentDiffersFromZero` | keep the field a plain `int` |
| T8 | value above 6000 (owner ruling) | decided 2026-12-05, decision-maker: owner — "Reject them at boot and runtime, with an error naming the cap (Recommended)". 6000 tokens × 4 = the 24,000-byte `MaxResponseBytes` cap (`internal/config/constants.go:12`); the message names both | `TestMaxResponseTokensAboveCapRejected` (6001 at boot and runtime; 6000 accepted) | accept 6001 |
| T9 | `update_config` | decided — exposes `maxResponseTokens` in its enum and description, with `minimum: 0` and `maximum: 6000`; `UpdateConfigValue` handles it and lists it among the supported keys (`:1064`). There is no unset through `update_config`: setting 5000 equals the default | `TestUpdateConfigMaxResponseTokens` | omit the case |
| T10 | template, `update_config` description, `docs/guides/configuration.md` | decided — state the mechanism (the inline `json:data` budget for tools the gateway renders), the 5000 default, `0` as off, the 6000 cap, the unknown-key warning, and that tools declaring a `format` enum are exempt (0030 SC ruling) | `TestTemplateDescribesMaxResponseTokens` | the concurrency text |
| T11 | owner ruling MT-Q0 | decided 2026-12-05, decision-maker: owner — "Level 0 means optimisation off, the same at boot and runtime (Recommended)". Carried onto `maxResponseTokens` as `0` by T7 | T7's tests | — |
| U0 | unknown keys (owner ruling) | decided 2026-12-05, decision-maker: owner — "Load anyway, but warn once per unknown key and list them in self_check (Recommended)". Rows U1–U4 implement it | U1–U4's tests | — |
| U1 | unknown key in `config.yaml` (viper path), including a stale `squeezeLevel` | decided — the load succeeds; the key comes from `Metadata.Unused` on `v.Unmarshal`; one `slog.Warn` per key per process names the key (lowercase, as viper reports it) and the file | `TestUnknownYAMLKeyWarnedOnce` | drop the `Metadata` option |
| U2 | unknown key inside the IDE overlay's `configuration` object (JSON path) | decided — the load succeeds; keys are found by decoding that object as a map and comparing case-insensitively with `ConfigurationBlock`'s JSON names, as `encoding/json` matches; one warning per key per process. Top-level keys of the IDE file belong to the IDE and are not scanned, nor are `mcpServers` entries | `TestUnknownOverlayKeyWarnedOnce` | skip the overlay scan |
| U3 | the same unknown key seen again (repeated load, watcher reload) | decided — no second warning for the same key and source in one process; a key that first appears after a reload warns once | `TestUnknownKeyWarnsOncePerProcess` (two loads, one warning) | warn on every load |
| U4 | `self_check` | decided — the payload gains `config.unknown_keys`, a list of `{key, source}` (source is `config.yaml` or `ide_overlay`) from the latest load; empty list when there are none | `TestSelfCheckListsUnknownKeys` | omit the field |

### Confirmation

Tests are written first and run red on a scratch clone at HEAD; plants run on a
scratch copy.

## Consequences

* Good, because the operator sets the budget directly, under a name that says what it sets.
* Good, because boot, runtime, save and docs agree, and `0` means off everywhere.
* Good, because a key the gateway ignores is now visible, in the log and in `self_check`.
* Bad, because a config file with `squeezeLevel` loses its setting and falls back
  to the 5000 default; it is warned about, not migrated.
* Bad, because more files change than a docs fix would touch (T2, U1–U4).

## Pros and Cons of the Options

### Truthful docs and one mapping, keeping `squeezeLevel`

* Good, because it is small and removes every contradiction.
* Bad, because two knobs remain for one value.

### Replace with an explicit `maxResponseTokens` setting (chosen)

* Good, because one knob is set directly in tokens.
* Bad, because it touches the config schema, the patcher, the watcher, the
  store, save and the `update_config` schema.

### Documentation text only

* Good, because it is the cheapest.
* Bad, because the duplicated mapping and the level-0 and default contradictions stay.

### Unset versus off: a separate boolean key (considered for T7, not chosen)

* Good, because each key means one thing.
* Bad, because two keys describe one budget.

### Unset versus off: a `-1` sentinel (considered for T7, not chosen)

* Good, because the field type does not change.
* Bad, because it is a magic negative number.

### Above the cap: accept and document (considered for T8, not chosen)

* Good, because no configuration is refused.
* Bad, because the value has no effect beyond the 24,000-byte cap, and the
  operator is not told.

### Above the cap: clamp to 6000 (considered for T8, not chosen)

* Good, because the result is always usable.
* Bad, because the stored value and the applied value differ silently.

### Unknown keys: fail the load (considered for U0, not chosen)

* Good, because no typo goes unnoticed.
* Bad, because one stale key stops the gateway from starting.

### Unknown keys: ignore silently (today's behaviour, not chosen)

* Good, because it costs nothing.
* Bad, because a stale or mistyped key changes nothing and nobody is told.

## More Information

### Owner rulings, 2026-12-05

Decision-maker: owner. The options not chosen are under Considered Options and
Pros and Cons.

* **MT-M7** (T1): "Replace it with an explicit maxResponseTokens setting". Not
  the draft's recommendation; given under the standing rule "we do not need to
  design for backwards compatibility. always be forward-thinking and consider
  future-proof solutions."
* **MT-Q0** (T11): "Level 0 means optimisation off, the same at boot and
  runtime (Recommended)", given while `squeezeLevel` still existed.
* **T7**: "Make it an optional integer: absent gets the default, 0 means off
  (Recommended)".
* **Default** (T4): "change the default from 1400 to 5000". This replaces the
  1400 the draft decided without a ruling.
* **Above the cap** (T8): "Reject them at boot and runtime, with an error naming
  the cap (Recommended)".
* **Unknown keys** (U0): "Load anyway, but warn once per unknown key and list
  them in self_check (Recommended)".

Issue: GitHub issue #2 of this repository. Related:
[0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md](0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md).
